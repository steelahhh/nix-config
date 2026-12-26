package queue

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"soularr-go/internal/api"
	"soularr-go/internal/config"
	"soularr-go/internal/importer"
	"soularr-go/internal/match"
	"soularr-go/internal/model"
	"soularr-go/internal/search"
	"soularr-go/internal/state"
)

type eventKind int

const (
	maxQueryAttempts      = 100
	maxFilesPerBatch      = 30
	peerPreflightAttempts = 3
	peerPreflightDelay    = 2 * time.Second
	peerFailureThreshold  = 2
	peerRetryDelay        = 30 * time.Second
)

var pathSeparatorSwap = strings.NewReplacer("\\", "/", "/", "\\")

const (
	eventRetry eventKind = iota
	eventApprove
)

type event struct {
	kind        eventKind
	candidateID string
}

type peerEndpointError struct {
	err error
}

func (e *peerEndpointError) Error() string {
	return e.err.Error()
}

func (e *peerEndpointError) Unwrap() error {
	return e.err
}

type waitOutcome int

const (
	waitComplete waitOutcome = iota
	waitRetry
	waitFailed
	waitContext
)

type Runner struct {
	cfg       config.Config
	lidarr    api.LidarrAPI
	slskd     api.SlskdAPI
	store     *state.Store
	search    *search.Service
	importer  *importer.Importer
	logger    *slog.Logger
	sem       chan struct{}
	batchPoll time.Duration
	mu        sync.Mutex
	workers   map[int]bool
	events    map[int]chan event
	wg        sync.WaitGroup
	now       func() time.Time
}

func NewRunner(cfg config.Config, lidarr api.LidarrAPI, slskd api.SlskdAPI, store *state.Store, logger *slog.Logger) *Runner {
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 5 * time.Minute
	}
	if logger == nil {
		logger = slog.Default()
	}
	policy := match.Policy{
		IgnoredUsers:      cfg.IgnoredUsers,
		AcceptedCountries: cfg.AcceptedCountries,
		AcceptedFormats:   cfg.AcceptedFormats,
		TitleBlacklist:    cfg.TitleBlacklist,
		SearchBlacklist:   cfg.SearchBlacklist,
		AllowedExtensions: cfg.AllowedExtensions,
		MaximumPeerQueue:  cfg.MaximumPeerQueue,
	}
	return &Runner{
		cfg:       cfg,
		lidarr:    lidarr,
		slskd:     slskd,
		store:     store,
		search:    search.NewService(slskd, policy, cfg.QueryInterval, cfg.SearchTimeout),
		importer:  importer.New(lidarr, cfg.DownloadDir),
		logger:    logger,
		sem:       make(chan struct{}, cfg.Concurrency),
		batchPoll: 2 * time.Second,
		workers:   make(map[int]bool),
		events:    make(map[int]chan event),
		now:       time.Now,
	}
}

func (r *Runner) Run(ctx context.Context) {
	r.reconcile(ctx)
	r.refresh(ctx)
	ticker := time.NewTicker(r.cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			r.wg.Wait()
			return
		case <-ticker.C:
			r.refresh(ctx)
		}
	}
}

func (r *Runner) Reconcile(ctx context.Context) {
	r.reconcile(ctx)
}

func (r *Runner) reconcile(ctx context.Context) {
	for _, record := range r.store.Snapshot() {
		album, err := r.lidarr.Album(ctx, record.AlbumID)
		if err != nil {
			continue
		}
		if album.Statistics.Complete() {
			record.State = model.StateImported
			record.NextRetry = nil
			record.LastError = ""
			r.save(&record)
		}
	}
}

func (r *Runner) refresh(ctx context.Context) {
	albums, err := r.lidarr.MissingAlbums(ctx)
	if err != nil {
		r.logger.Warn("could not refresh missing albums", "error", err)
		return
	}
	for _, album := range albums {
		r.startWorker(ctx, album)
	}
}

func (r *Runner) startWorker(ctx context.Context, album model.Album) {
	r.mu.Lock()
	if r.workers[album.ID] {
		r.mu.Unlock()
		return
	}
	events := make(chan event, 1)
	r.workers[album.ID] = true
	r.events[album.ID] = events
	r.wg.Add(1)
	r.mu.Unlock()
	go func() {
		defer r.wg.Done()
		defer func() {
			r.mu.Lock()
			delete(r.workers, album.ID)
			delete(r.events, album.ID)
			r.mu.Unlock()
		}()
		r.work(ctx, album, events)
	}()
}

func (r *Runner) work(ctx context.Context, album model.Album, events chan event) {
	for {
		if ctx.Err() != nil {
			return
		}
		record, ok := r.store.Get(album.ID)
		if !ok {
			record = model.AlbumRecord{AlbumID: album.ID, State: model.StateDiscovering}
		}
		record.ArtistName = album.Artist.ArtistName
		record.AlbumTitle = album.Title
		r.save(&record)
		if record.State == model.StateImported {
			current, err := r.lidarr.Album(ctx, album.ID)
			if err == nil && current.Statistics.Complete() {
				return
			}
			record.State = model.StateDiscovering
			record.NextRetry = nil
			r.save(&record)
		}
		if record.NextRetry != nil {
			if !waitForRetry(ctx, *record.NextRetry, events) {
				return
			}
			record, _ = r.store.Get(album.ID)
			record.NextRetry = nil
			r.save(&record)
		}
		if r.canReuse(ctx, &record) {
			record.State = model.StateReadyToImport
			r.save(&record)
			if r.importAlbum(ctx, &record, album) {
				return
			}
			continue
		}
		if record.State == model.StateFailed && len(batchIDs(&record)) > 0 {
			batches, err := r.getBatches(ctx, &record)
			if err == nil {
				failed := false
				for _, batch := range batches {
					if batchFailed(batch) {
						failed = true
						break
					}
				}
				if failed && alternateFailedPaths(&record, batches) {
					r.save(&record)
					if err := r.enqueue(ctx, &record, album); err != nil {
						r.fail(&record, err)
					}
					continue
				}
				switch {
				case shouldFallbackCandidate(&record, batches, failed):
					excludeSelectedPeer(&record)
					clearSelection(&record)
					r.save(&record)
					continue
				case failed:
					if r.restartFailedTransfers(&record) {
						r.save(&record)
						if err := r.enqueue(ctx, &record, album); err != nil {
							r.fail(&record, err)
						}
						continue
					}
					clearSelection(&record)
				case !allBatchesComplete(batches):
					record.State = model.StateDownloading
					r.save(&record)
					continue
				default:
					if r.albumImported(ctx, record.AlbumID) {
						record.State = model.StateImported
						record.NextRetry = nil
						record.LastError = ""
						r.save(&record)
						return
					}
					clearSelection(&record)
				}
			} else {
				clearSelection(&record)
			}
		}
		if record.State == model.StateReview && record.Selected != nil {
			ev, ok := waitEvent(ctx, events)
			if !ok {
				return
			}
			if ev.kind == eventRetry {
				clearSelection(&record)
				r.save(&record)
				continue
			}
			if ev.kind == eventApprove && ev.candidateID == record.Selected.ID {
				candidate := *record.Selected
				record.Selected = &candidate
				record.Destination = destinationFor(album)
				setBatchIDs(&record, nil)
				record.State = model.StateQueued
				r.save(&record)
				if err := r.enqueue(ctx, &record, album); err != nil {
					r.fail(&record, err)
				}
			}
			continue
		}
		if len(batchIDs(&record)) > 0 && record.Selected != nil && (record.State == model.StateQueued || record.State == model.StateDownloading || record.State == model.StateReadyToImport) {
			outcome := r.waitBatch(ctx, &record, events)
			if outcome == waitContext {
				return
			}
			if outcome == waitRetry {
				record.State = model.StateDiscovering
				record.NextRetry = nil
				r.save(&record)
				continue
			}
			if outcome == waitFailed {
				continue
			}
			record.State = model.StateReadyToImport
			r.save(&record)
			if r.importAlbum(ctx, &record, album) {
				return
			}
			continue
		}
		record.State = model.StateSearching
		record.LastError = ""
		record.NextRetry = nil
		clearSelection(&record)
		record.State = model.StateSearching
		r.save(&record)
		tracks, err := r.tracks(ctx, album.ID)
		if err != nil {
			r.fail(&record, err)
			continue
		}
		album.Tracks = tracks
		candidate, attempts, err := r.search.FindExcluding(ctx, album, record.ExcludedUsers)
		record.Attempts = append(record.Attempts, attempts...)
		if len(record.Attempts) > maxQueryAttempts {
			record.Attempts = append([]model.QueryAttempt(nil), record.Attempts[len(record.Attempts)-maxQueryAttempts:]...)
		}
		if err != nil {
			if len(record.ExcludedUsers) > 0 {
				record.ExcludedUsers = nil
				record.TransferFailures = 0
				record.PeerFailures = nil
			}
			r.fail(&record, err)
			continue
		}
		if candidate.NeedsReview {
			record.State = model.StateReview
			record.Selected = &candidate
			r.save(&record)
			continue
		}
		if !candidate.Acceptable {
			r.fail(&record, errors.New("no acceptable release candidate"))
			continue
		}
		record.Selected = &candidate
		record.Destination = destinationFor(album)
		setBatchIDs(&record, nil)
		record.State = model.StateQueued
		r.save(&record)
		if err := r.enqueue(ctx, &record, album); err != nil {
			r.fail(&record, err)
		}
	}
}

func (r *Runner) Retry(albumID int) error {
	record, ok := r.store.Get(albumID)
	if !ok {
		return state.ErrNotFound
	}
	switch record.State {
	case model.StateSearching, model.StateQueued, model.StateDownloading, model.StateReadyToImport, model.StateImporting:
		return fmt.Errorf("album is already active")
	}
	r.mu.Lock()
	events := r.events[albumID]
	r.mu.Unlock()
	if events == nil {
		if _, ok := r.store.Get(albumID); !ok {
			return state.ErrNotFound
		}
		return fmt.Errorf("album worker is not active")
	}
	select {
	case events <- event{kind: eventRetry}:
		return nil
	default:
		return fmt.Errorf("retry already pending")
	}
}

func (r *Runner) Approve(albumID int, candidateID string) error {
	record, ok := r.store.Get(albumID)
	if !ok {
		return state.ErrNotFound
	}
	if record.State != model.StateReview || record.Selected == nil || record.Selected.ID != candidateID {
		return fmt.Errorf("candidate is not awaiting approval")
	}
	r.mu.Lock()
	events := r.events[albumID]
	r.mu.Unlock()
	if events == nil {
		return fmt.Errorf("album worker is not active")
	}
	select {
	case events <- event{kind: eventApprove, candidateID: candidateID}:
		return nil
	default:
		return fmt.Errorf("approval already pending")
	}
}

func (r *Runner) preparePeer(ctx context.Context, username string) error {
	var errs []error
	for attempt := 0; attempt < peerPreflightAttempts; attempt++ {
		if err := r.acquire(ctx); err != nil {
			return err
		}
		err := r.slskd.UserEndpoint(ctx, username)
		r.release()
		if err == nil {
			return nil
		}
		errs = append(errs, err)
		if attempt+1 < peerPreflightAttempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(peerPreflightDelay):
			}
		}
	}
	return &peerEndpointError{err: fmt.Errorf("slskd peer endpoint lookup failed for %s: %w", username, errors.Join(errs...))}
}

func (r *Runner) enqueue(ctx context.Context, record *model.AlbumRecord, album model.Album) error {
	if record.Selected == nil {
		return errors.New("no selected candidate")
	}
	files := audioFiles(record.Selected.Files)
	if len(files) == 0 {
		return errors.New("selected release has no audio files")
	}
	if record.Destination == "" {
		record.Destination = destinationFor(album)
	}
	groups := make(map[string][]model.FileRef)
	for i := range record.Selected.Files {
		file := &record.Selected.Files[i]
		if file.LocalPath != "" || !isAudio(file.RemotePath) {
			continue
		}
		if file.Destination == "" {
			file.Destination = destinationForFile(album, file.RemotePath)
		}
		groups[file.Destination] = append(groups[file.Destination], *file)
	}
	if len(groups) == 0 {
		return errors.New("selected release has no pending audio files")
	}
	destinations := make([]string, 0, len(groups))
	for destination := range groups {
		destinations = append(destinations, destination)
	}
	sort.Strings(destinations)
	if err := r.preparePeer(ctx, record.Selected.Username); err != nil {
		if ctx.Err() == nil {
			recordPeerFailure(record, record.Selected.Username)
		}
		return err
	}
	recordPeerSuccess(record, record.Selected.Username)
	setBatchIDs(record, nil)
	var errs []error
	for _, destination := range destinations {
		group := groups[destination]
		for start := 0; start < len(group); start += maxFilesPerBatch {
			end := start + maxFilesPerBatch
			if end > len(group) {
				end = len(group)
			}
			chunk := group[start:end]
			request := api.BatchRequest{
				ID:       newID(),
				Username: record.Selected.Username,
				Files:    make([]api.BatchFile, 0, len(chunk)),
				Options: api.BatchOptions{
					Destination: destination,
					ExternalID:  fmt.Sprintf("soularr-go-%d", album.ID),
				},
			}
			for _, file := range chunk {
				request.Files = append(request.Files, api.BatchFile{Filename: file.RemotePath, Size: file.Size})
			}
			if err := r.acquire(ctx); err != nil {
				return err
			}
			response, err := r.slskd.EnqueueBatch(ctx, request)
			r.release()
			if err != nil {
				errs = append(errs, err)
				r.save(record)
				continue
			}
			if response.Batch.ID == "" {
				errs = append(errs, errors.New("slskd returned an empty batch id"))
				continue
			}
			setBatchIDs(record, append(batchIDs(record), response.Batch.ID))
			r.save(record)
			if len(response.Failures) > 0 {
				errs = append(errs, fmt.Errorf("slskd rejected %d download file(s)", len(response.Failures)))
			}
		}
	}
	record.State = model.StateDownloading
	r.save(record)
	return errors.Join(errs...)
}

func (r *Runner) waitBatch(ctx context.Context, record *model.AlbumRecord, events chan event) waitOutcome {
	ticker := time.NewTicker(r.batchPoll)
	defer ticker.Stop()
	timeout := r.cfg.AlbumTimeout
	if timeout <= 0 {
		timeout = time.Hour
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		batches, err := r.getBatches(ctx, record)
		if err != nil {
			if ctx.Err() != nil {
				return waitContext
			}
			r.fail(record, fmt.Errorf("could not poll download batches: %w", err))
			return waitFailed
		}
		failed := false
		for _, batch := range batches {
			r.updateTransfers(record, batch)
			if batchFailed(batch) {
				failed = true
				break
			}
		}
		if failed {
			record.TransferFailures++
			r.fail(record, fmt.Errorf("download failed for %s", record.Selected.Username))
			return waitFailed
		}
		if allBatchesComplete(batches) && r.filesReady(record) {
			return waitComplete
		}
		select {
		case <-ctx.Done():
			return waitContext
		case ev := <-events:
			if ev.kind == eventRetry {
				return waitRetry
			}
		case <-ticker.C:
		case <-timer.C:
			record.TransferFailures++
			r.fail(record, errors.New("album download timed out"))
			return waitFailed
		}
	}
}

func (r *Runner) importAlbum(ctx context.Context, record *model.AlbumRecord, album model.Album) bool {
	if len(album.Tracks) == 0 {
		tracks, err := r.tracks(ctx, album.ID)
		if err != nil {
			r.fail(record, err)
			return false
		}
		album.Tracks = tracks
	}
	if record.Selected == nil {
		r.fail(record, errors.New("no completed release selected"))
		return false
	}
	record.State = model.StateImporting
	record.ImportAttempts++
	record.LastError = ""
	r.save(record)
	if err := r.acquire(ctx); err != nil {
		r.fail(record, err)
		return false
	}
	err := r.importer.Import(ctx, album, *record.Selected, record.Destination)
	r.release()
	if err == nil {
		record.State = model.StateImported
		record.LastError = ""
		record.NextRetry = nil
		r.save(record)
		r.logger.Info("album imported", "album_id", album.ID, "import_attempts", record.ImportAttempts)
		return true
	}
	r.fail(record, err)
	return false
}

func (r *Runner) canReuse(ctx context.Context, record *model.AlbumRecord) bool {
	if record.Selected == nil || len(batchIDs(record)) == 0 || record.Destination == "" {
		return false
	}
	batches, err := r.getBatches(ctx, record)
	if err != nil || !allBatchesComplete(batches) {
		return false
	}
	for _, batch := range batches {
		r.updateTransfers(record, batch)
	}
	return r.filesReady(record)
}

func (r *Runner) albumImported(ctx context.Context, albumID int) bool {
	album, err := r.lidarr.Album(ctx, albumID)
	return err == nil && album.Statistics.Complete()
}

func (r *Runner) restartFailedTransfers(record *model.AlbumRecord) bool {
	if record.Selected == nil || record.Destination == "" {
		return false
	}
	pending := false
	for _, file := range audioFiles(record.Selected.Files) {
		if file.LocalPath == "" {
			pending = true
			break
		}
	}
	if !pending {
		return false
	}
	setBatchIDs(record, nil)
	record.State = model.StateQueued
	record.LastError = ""
	return true
}

func shouldFallbackCandidate(record *model.AlbumRecord, batches []api.Batch, failed bool) bool {
	if failed {
		return record.TransferFailures > 1
	}
	return !allBatchesComplete(batches) && record.TransferFailures > 0
}

func recordPeerFailure(record *model.AlbumRecord, username string) {
	if record.PeerFailures == nil {
		record.PeerFailures = make(map[string]int)
	}
	record.PeerFailures[username]++
	if record.PeerFailures[username] >= peerFailureThreshold {
		excludeSelectedPeer(record)
	}
}

func recordPeerSuccess(record *model.AlbumRecord, username string) {
	record.RetryCount = 0
	if record.PeerFailures != nil {
		delete(record.PeerFailures, username)
	}
}

func excludeSelectedPeer(record *model.AlbumRecord) {
	if record.Selected != nil && record.Selected.Username != "" {
		found := false
		for _, username := range record.ExcludedUsers {
			if username == record.Selected.Username {
				found = true
				break
			}
		}
		if !found {
			record.ExcludedUsers = append(record.ExcludedUsers, record.Selected.Username)
		}
	}
	record.TransferFailures = 0
}

func (r *Runner) getBatch(ctx context.Context, id string) (api.Batch, error) {
	if err := r.acquire(ctx); err != nil {
		return api.Batch{}, err
	}
	defer r.release()
	return r.slskd.Batch(ctx, id)
}

func (r *Runner) getBatches(ctx context.Context, record *model.AlbumRecord) ([]api.Batch, error) {
	ids := batchIDs(record)
	if len(ids) == 0 {
		return nil, errors.New("no download batches")
	}
	batches := make([]api.Batch, 0, len(ids))
	for _, id := range ids {
		batch, err := r.getBatch(ctx, id)
		if err != nil {
			return nil, err
		}
		batches = append(batches, batch)
	}
	return batches, nil
}

func allBatchesComplete(batches []api.Batch) bool {
	if len(batches) == 0 {
		return false
	}
	for _, batch := range batches {
		if !batchComplete(batch) {
			return false
		}
	}
	return true
}

func batchIDs(record *model.AlbumRecord) []string {
	if len(record.BatchIDs) > 0 {
		return append([]string(nil), record.BatchIDs...)
	}
	if record.BatchID != "" {
		return []string{record.BatchID}
	}
	return nil
}

func setBatchIDs(record *model.AlbumRecord, ids []string) {
	record.BatchIDs = append([]string(nil), ids...)
	if len(ids) == 0 {
		record.BatchID = ""
		return
	}
	record.BatchID = ids[0]
}

func (r *Runner) tracks(ctx context.Context, albumID int) ([]model.Track, error) {
	if err := r.acquire(ctx); err != nil {
		return nil, err
	}
	defer r.release()
	return r.lidarr.Tracks(ctx, albumID)
}

func (r *Runner) acquire(ctx context.Context) error {
	select {
	case r.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (r *Runner) release() {
	<-r.sem
}

func (r *Runner) updateTransfers(record *model.AlbumRecord, batch api.Batch) {
	if record.Selected == nil {
		return
	}
	persist := false
	for i := range record.Selected.Files {
		file := &record.Selected.Files[i]
		for _, transfer := range batch.Transfers {
			if transfer.Username != file.Username || transfer.Filename != file.RemotePath {
				continue
			}
			stateChanged := file.State != transfer.State
			if stateChanged || file.BytesTransferred != transfer.BytesTransferred {
				file.State = transfer.State
				file.BytesTransferred = transfer.BytesTransferred
				if stateChanged {
					persist = true
				}
			}
			if transferSucceeded(transfer) && file.LocalPath == "" {
				local, err := r.localPathForFile(record, *file)
				if err == nil {
					file.LocalPath = local
					persist = true
				}
			}
		}
	}
	if persist {
		r.save(record)
	}
}

func (r *Runner) filesReady(record *model.AlbumRecord) bool {
	if record.Selected == nil {
		return false
	}
	files := audioFiles(record.Selected.Files)
	if len(files) == 0 {
		return false
	}
	for _, file := range files {
		local, err := r.localPathForFile(record, file)
		if err != nil {
			return false
		}
		info, err := os.Stat(local)
		if err != nil || info.IsDir() || info.Size() == 0 {
			return false
		}
		if file.Size > 0 && info.Size() != file.Size {
			return false
		}
	}
	return true
}

func (r *Runner) localPathForFile(record *model.AlbumRecord, file model.FileRef) (string, error) {
	if file.LocalPath != "" {
		return file.LocalPath, nil
	}
	destination := file.Destination
	if destination == "" {
		destination = record.Destination
	}
	return localPath(r.cfg.DownloadDir, destination, file.RemotePath)
}

func (r *Runner) fail(record *model.AlbumRecord, err error) {
	if err == nil {
		err = errors.New("album failed")
	}
	record.State = model.StateFailed
	record.LastError = err.Error()
	var endpointErr *peerEndpointError
	var nextRetry time.Time
	if errors.As(err, &endpointErr) {
		record.RetryCount = 0
		nextRetry = r.now().Add(peerRetryDelay)
	} else {
		record.RetryCount++
		nextRetry = r.now().Add(r.backoff(record.RetryCount))
	}
	record.NextRetry = &nextRetry
	r.save(record)
	r.logger.Warn("album failed", "album_id", record.AlbumID, "error", err, "next_retry", nextRetry)
}

func (r *Runner) backoff(attempt int) time.Duration {
	base := r.cfg.RetryBase
	max := r.cfg.RetryMax
	if base <= 0 {
		base = 5 * time.Minute
	}
	if max <= 0 {
		max = 24 * time.Hour
	}
	delay := base
	for i := 1; i < attempt && delay < max; i++ {
		delay *= 2
	}
	if delay > max {
		return max
	}
	return delay
}

func (r *Runner) save(record *model.AlbumRecord) {
	record.UpdatedAt = r.now()
	if err := r.store.Put(*record); err != nil {
		r.logger.Error("could not save album state", "album_id", record.AlbumID, "error", err)
	}
}

func clearSelection(record *model.AlbumRecord) {
	record.Selected = nil
	record.BatchID = ""
	record.BatchIDs = nil
	record.Destination = ""
	record.State = model.StateDiscovering
}

func waitForRetry(ctx context.Context, until time.Time, events chan event) bool {
	timer := time.NewTimer(time.Until(until))
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return true
		case ev := <-events:
			if ev.kind == eventRetry {
				return true
			}
		}
	}
}

func waitEvent(ctx context.Context, events chan event) (event, bool) {
	select {
	case <-ctx.Done():
		return event{}, false
	case ev := <-events:
		return ev, true
	}
}

func audioFiles(files []model.FileRef) []model.FileRef {
	out := make([]model.FileRef, 0, len(files))
	for _, file := range files {
		if isAudio(file.RemotePath) {
			out = append(out, file)
		}
	}
	return out
}

func isAudio(filename string) bool {
	switch strings.ToLower(path.Ext(strings.ReplaceAll(filename, "\\", "/"))) {
	case ".flac", ".mp3", ".ogg", ".m4a", ".wav", ".aac", ".opus":
		return true
	default:
		return false
	}
}

func localPath(downloadDir, destination, remote string) (string, error) {
	if destination == "" || filepath.IsAbs(destination) {
		return "", errors.New("invalid destination")
	}
	clean := filepath.Clean(destination)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", errors.New("unsafe destination")
	}
	base := path.Base(strings.ReplaceAll(remote, "\\", "/"))
	if base == "." || base == ".." || base == "/" || base == "" {
		return "", errors.New("invalid remote filename")
	}
	local := filepath.Join(downloadDir, clean, base)
	rel, err := filepath.Rel(downloadDir, local)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", errors.New("local path escapes download directory")
	}
	return local, nil
}

func destinationFor(album model.Album) string {
	name := slug(album.Artist.ArtistName + "-" + album.Title)
	if name == "" {
		name = "album"
	}
	return path.Join("soularr-go", fmt.Sprintf("%d-%s", album.ID, name))
}

func destinationForFile(album model.Album, remote string) string {
	base := destinationFor(album)
	parent := path.Dir(strings.ReplaceAll(remote, "\\", "/"))
	if parent == "" || parent == "." || parent == "/" {
		return base
	}
	name := slug(path.Base(parent))
	if name == "" {
		name = "files"
	}
	sum := sha256.Sum256([]byte(parent))
	return path.Join(base, name+"-"+hex.EncodeToString(sum[:4]))
}

func slug(value string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(value) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
		} else if b.Len() > 0 && !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func batchComplete(batch api.Batch) bool {
	if len(batch.Transfers) == 0 {
		return false
	}
	for _, transfer := range batch.Transfers {
		if !transferSucceeded(transfer) {
			return false
		}
	}
	return true
}

func batchFailed(batch api.Batch) bool {
	for _, transfer := range batch.Transfers {
		if transferSucceeded(transfer) {
			continue
		}
		state := strings.ToLower(transfer.State)
		for _, marker := range []string{"cancelled", "timedout", "errored", "rejected", "aborted"} {
			if strings.Contains(state, marker) || transfer.Removed {
				return true
			}
		}
	}
	return false
}

func alternateFailedPaths(record *model.AlbumRecord, batches []api.Batch) bool {
	if record.Selected == nil {
		return false
	}
	failedPaths := make(map[string]bool)
	for _, batch := range batches {
		for _, transfer := range batch.Transfers {
			if strings.Contains(strings.ToLower(transfer.Exception), "file not shared") {
				failedPaths[transfer.Filename] = true
			}
		}
	}
	if len(failedPaths) == 0 {
		return false
	}
	changed := false
	for index := range record.Selected.Files {
		file := &record.Selected.Files[index]
		if file.LocalPath != "" || file.PathAlternate || !failedPaths[file.RemotePath] {
			continue
		}
		alternate := pathSeparatorSwap.Replace(file.RemotePath)
		if alternate == file.RemotePath {
			continue
		}
		file.RemotePath = alternate
		file.PathAlternate = true
		changed = true
	}
	return changed
}

func transferSucceeded(transfer api.Transfer) bool {
	state := strings.ToLower(transfer.State)
	return strings.Contains(state, "completed") && strings.Contains(state, "succeeded")
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	encoded := hex.EncodeToString(b[:])
	return encoded[0:8] + "-" + encoded[8:12] + "-" + encoded[12:16] + "-" + encoded[16:20] + "-" + encoded[20:32]
}
