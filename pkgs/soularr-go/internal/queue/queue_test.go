package queue

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"soularr-go/internal/api"
	"soularr-go/internal/config"
	"soularr-go/internal/model"
	"soularr-go/internal/state"
)

type fakeLidarr struct {
	mu             sync.Mutex
	albums         map[int]model.Album
	imported       map[int]bool
	importCalls    int
	failImports    int
	nextResourceID int
}

func (f *fakeLidarr) MissingAlbums(context.Context) ([]model.Album, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make([]model.Album, 0, len(f.albums))
	for _, album := range f.albums {
		result = append(result, album)
	}
	return result, nil
}

func (f *fakeLidarr) Tracks(_ context.Context, albumID int) ([]model.Track, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	album, ok := f.albums[albumID]
	if !ok {
		return nil, errors.New("album not found")
	}
	return album.Tracks, nil
}

func (f *fakeLidarr) Album(_ context.Context, albumID int) (model.Album, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	album, ok := f.albums[albumID]
	if !ok {
		return model.Album{}, errors.New("album not found")
	}
	return album, nil
}

func (f *fakeLidarr) ManualImport(_ context.Context, folder string, artistID int) ([]api.ManualImportResource, error) {
	f.mu.Lock()
	var album model.Album
	for _, candidate := range f.albums {
		if candidate.ArtistID == artistID {
			album = candidate
			break
		}
	}
	f.mu.Unlock()
	if album.ID == 0 {
		return nil, errors.New("artist not found")
	}
	resources := make([]api.ManualImportResource, 0)
	err := filepath.WalkDir(folder, func(filePath string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(filePath), ".flac") {
			return nil
		}
		if len(album.Tracks) == 0 {
			return nil
		}
		f.mu.Lock()
		f.nextResourceID++
		resourceID := f.nextResourceID
		f.mu.Unlock()
		track := manualImportTrack(album, filePath, len(resources))
		resources = append(resources, api.ManualImportResource{
			ID:             resourceID,
			Path:           filePath,
			Name:           filepath.Base(filePath),
			Size:           10,
			Artist:         model.Artist{ID: album.ArtistID, ArtistName: album.Artist.ArtistName},
			Album:          model.Album{ID: album.ID, ArtistID: album.ArtistID, Title: album.Title},
			AlbumReleaseID: 8,
			Tracks:         []model.Track{track},
			TrackIDs:       []int{track.ID},
		})
		return nil
	})
	return resources, err
}

func manualImportTrack(album model.Album, filePath string, fallback int) model.Track {
	if len(album.Media) > 1 {
		disc := 1
		parent := strings.ToLower(filepath.Base(filepath.Dir(filePath)))
		if strings.HasPrefix(parent, "cd") {
			_, _ = fmt.Sscanf(parent, "cd%d", &disc)
		}
		number := 0
		_, _ = fmt.Sscanf(filepath.Base(filePath), "%d", &number)
		for _, track := range album.Tracks {
			if track.MediumNumber == disc && track.TrackNumber == strconv.Itoa(number) {
				return track
			}
		}
	}
	return album.Tracks[fallback%len(album.Tracks)]
}

func (f *fakeLidarr) StartManualImport(_ context.Context, files []api.ManualImportFile) (api.CommandResource, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.importCalls++
	if f.failImports > 0 {
		f.failImports--
		return api.CommandResource{}, errors.New("injected import failure")
	}
	for _, file := range files {
		album := f.albums[file.AlbumID]
		album.Statistics.TrackFileCount = len(album.Tracks)
		album.Statistics.TrackCount = len(album.Tracks)
		album.Statistics.TotalTrackCount = len(album.Tracks)
		f.albums[file.AlbumID] = album
		f.imported[file.AlbumID] = true
	}
	return api.CommandResource{ID: f.importCalls, Name: "ManualImport", Status: "completed"}, nil
}

func (f *fakeLidarr) Command(_ context.Context, id int) (api.CommandResource, error) {
	return api.CommandResource{ID: id, Name: "ManualImport", Status: "completed"}, nil
}

func (f *fakeLidarr) completeImport(albumID int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	album := f.albums[albumID]
	album.Statistics.TrackFileCount = len(album.Tracks)
	album.Statistics.TrackCount = len(album.Tracks)
	album.Statistics.TotalTrackCount = len(album.Tracks)
	f.albums[albumID] = album
}

func (f *fakeLidarr) importCallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.importCalls
}

type fakeSlskd struct {
	mu              sync.Mutex
	albums          []model.Album
	downloadDir     string
	searchResponses map[string][]api.Response
	files           map[int][]api.File
	albumResponses  map[int][]api.Response
	batches         map[string]api.Batch
	searchCalls     []string
	enqueueCalls    int
	failEnqueueAt   map[int]bool
	endpointCalls   int
	failEndpointAt  map[int]bool
}

func (f *fakeSlskd) StartSearch(_ context.Context, request api.SearchRequest) (api.Search, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.searchCalls = append(f.searchCalls, request.SearchText)
	id := request.SearchText
	f.searchResponses[id] = f.responsesFor(request.SearchText)
	return api.Search{ID: id, SearchText: id, State: "Searching"}, nil
}

func (f *fakeSlskd) Search(_ context.Context, id string) (api.Search, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return api.Search{ID: id, SearchText: id, State: "Completed", Responses: f.searchResponses[id]}, nil
}

func (f *fakeSlskd) UserEndpoint(_ context.Context, username string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.endpointCalls++
	if f.failEndpointAt[f.endpointCalls] {
		return errors.New("injected endpoint failure")
	}
	return nil
}

func (f *fakeSlskd) EnqueueBatch(_ context.Context, request api.BatchRequest) (api.BatchResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enqueueCalls++
	if f.failEnqueueAt[f.enqueueCalls] {
		return api.BatchResponse{}, errors.New("injected enqueue failure")
	}
	batch := api.Batch{ID: request.ID, Username: request.Username, Options: request.Options}
	for _, file := range request.Files {
		batch.Transfers = append(batch.Transfers, api.Transfer{
			ID:       request.ID + "-" + file.Filename,
			Username: request.Username,
			Filename: file.Filename,
			Size:     file.Size,
			State:    "Queued",
		})
	}
	f.batches[batch.ID] = batch
	return api.BatchResponse{Batch: cloneBatch(batch)}, nil
}

func (f *fakeSlskd) Batch(_ context.Context, id string) (api.Batch, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	batch, ok := f.batches[id]
	if !ok {
		return api.Batch{}, errors.New("batch not found")
	}
	return cloneBatch(batch), nil
}

func cloneBatch(batch api.Batch) api.Batch {
	batch.Transfers = append([]api.Transfer(nil), batch.Transfers...)
	return batch
}

func (f *fakeSlskd) responsesFor(query string) []api.Response {
	for _, album := range f.albums {
		if !strings.Contains(query, album.Title) && !strings.Contains(query, album.Artist.ArtistName) {
			continue
		}
		response := api.Response{Username: "peer-" + strconv.Itoa(album.ID), QueueLength: 1, UploadSpeed: 1024}
		if responses, ok := f.albumResponses[album.ID]; ok {
			return responses
		}
		if files, ok := f.files[album.ID]; ok {
			response.Files = append(response.Files, files...)
			return []api.Response{response}
		}
		for index, track := range album.Tracks {
			filename := album.Artist.ArtistName + "/" + album.Title + "/" + strconv.Itoa(index+1) + " - " + track.Title + ".flac"
			response.Files = append(response.Files, api.File{Filename: filename, Size: 10, Extension: "flac", BitDepth: 16})
		}
		return []api.Response{response}
	}
	return nil
}

func (f *fakeSlskd) completeBatch(id string) error {
	return f.completeBatchExcept(id, "")
}

func (f *fakeSlskd) completeBatchExcept(id, failed string) error {
	f.mu.Lock()
	batch, ok := f.batches[id]
	if !ok {
		f.mu.Unlock()
		return errors.New("batch not found")
	}
	batch = cloneBatch(batch)
	for index := range batch.Transfers {
		if batch.Transfers[index].Filename == failed {
			batch.Transfers[index].State = "Completed, Errored"
			batch.Transfers[index].BytesTransferred = 0
		} else {
			batch.Transfers[index].State = "Completed, Succeeded"
			batch.Transfers[index].BytesTransferred = batch.Transfers[index].Size
		}
	}
	f.batches[id] = batch
	f.mu.Unlock()
	for _, transfer := range batch.Transfers {
		if !strings.Contains(transfer.State, "Succeeded") {
			continue
		}
		filename := path.Base(strings.ReplaceAll(transfer.Filename, "\\", "/"))
		directory := filepath.Join(f.downloadDir, filepath.FromSlash(batch.Options.Destination))
		if err := os.MkdirAll(directory, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(directory, filename), make([]byte, transfer.Size), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (f *fakeSlskd) batchIDs() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	ids := make([]string, 0, len(f.batches))
	for id := range f.batches {
		ids = append(ids, id)
	}
	return ids
}

func (f *fakeSlskd) batchForUsername(username string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for id, batch := range f.batches {
		if batch.Username == username {
			return id, true
		}
	}
	return "", false
}

func (f *fakeSlskd) batchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.batches)
}

func (f *fakeSlskd) searchCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.searchCalls)
}

func TestStalledAlbumDoesNotBlockAnotherImport(t *testing.T) {
	root := t.TempDir()
	alpha := queueFixtureAlbum(1, "Artist A", "Alpha")
	beta := queueFixtureAlbum(2, "Artist B", "Beta")
	lidarr := &fakeLidarr{albums: map[int]model.Album{alpha.ID: alpha, beta.ID: beta}, imported: make(map[int]bool)}
	slskd := &fakeSlskd{albums: []model.Album{alpha, beta}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, alpha)
	runner.startWorker(ctx, beta)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 2 })
	alphaBatch, _ := slskd.batchForUsername("peer-" + strconv.Itoa(alpha.ID))
	betaBatch, _ := slskd.batchForUsername("peer-" + strconv.Itoa(beta.ID))
	if alphaBatch == "" || betaBatch == "" {
		t.Fatal("missing album batches")
	}
	if err := runner.Retry(alpha.ID); err == nil {
		t.Fatal("active album retry was accepted")
	}
	if err := slskd.completeBatch(betaBatch); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(beta.ID)
		return record.State == model.StateImported
	})
	alphaRecord, _ := store.Get(alpha.ID)
	if alphaRecord.State == model.StateImported {
		t.Fatal("stalled album was imported")
	}
	if lidarr.importCallCount() != 1 {
		t.Fatalf("import calls = %d, want 1", lidarr.importCallCount())
	}
}

func TestFailedImportRetriesCompletedFilesWithoutSearching(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool), failImports: 1}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 1 })
	batchID, _ := slskd.batchForUsername("peer-" + strconv.Itoa(album.ID))
	if err := slskd.completeBatch(batchID); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateFailed
	})
	searches := slskd.searchCount()
	if err := runner.Retry(album.ID); err != nil {
		t.Fatalf("Retry returned error: %v", err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
	if lidarr.importCallCount() != 2 {
		t.Fatalf("import calls = %d, want 2", lidarr.importCallCount())
	}
	if slskd.searchCount() != searches {
		t.Fatalf("retry searched again: before=%d after=%d", searches, slskd.searchCount())
	}
}

func TestFailedImportAfterLidarrImportDoesNotReDownload(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool), failImports: 1}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 1 })
	batchID, _ := slskd.batchForUsername("peer-" + strconv.Itoa(album.ID))
	if err := slskd.completeBatch(batchID); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateFailed
	})
	record, _ := store.Get(album.ID)
	for _, file := range record.Selected.Files {
		destination := file.Destination
		if destination == "" {
			destination = record.Destination
		}
		if err := os.Remove(filepath.Join(slskd.downloadDir, filepath.FromSlash(destination), path.Base(file.RemotePath))); err != nil {
			t.Fatal(err)
		}
	}
	lidarr.completeImport(album.ID)
	searches := slskd.searchCount()
	if err := runner.Retry(album.ID); err != nil {
		t.Fatalf("Retry returned error: %v", err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
	if slskd.searchCount() != searches {
		t.Fatalf("retry searched again: before=%d after=%d", searches, slskd.searchCount())
	}
	if slskd.batchCount() != 1 {
		t.Fatalf("re-downloaded after Lidarr import: batches=%d", slskd.batchCount())
	}
	if lidarr.importCallCount() != 1 {
		t.Fatalf("import calls = %d, want 1", lidarr.importCallCount())
	}
}

func TestFailedTransferRetriesOnlyPendingFiles(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool)}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 1 })
	first, _ := slskd.batchForUsername("peer-" + strconv.Itoa(album.ID))
	failedFile := album.Artist.ArtistName + "/" + album.Title + "/1 - One.flac"
	if err := slskd.completeBatchExcept(first, failedFile); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateFailed
	})
	searches := slskd.searchCount()
	if err := runner.Retry(album.ID); err != nil {
		t.Fatalf("Retry returned error: %v", err)
	}
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 2 })
	var second string
	for _, id := range slskd.batchIDs() {
		if id != first {
			second = id
		}
	}
	batch, err := slskd.Batch(context.Background(), second)
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Transfers) != 1 || batch.Transfers[0].Filename != failedFile {
		t.Fatalf("retry enqueued wrong files: %#v", batch.Transfers)
	}
	if err := slskd.completeBatch(second); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
	if slskd.searchCount() != searches {
		t.Fatalf("retry searched again: before=%d after=%d", searches, slskd.searchCount())
	}
	if lidarr.importCallCount() != 1 {
		t.Fatalf("import calls = %d, want 1", lidarr.importCallCount())
	}
}

func TestRepeatedTransferFailureFallsBackToNextPeer(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	bad := queueResponse("bad-peer", "Artist A/Alpha", album)
	good := queueResponse("good-peer", "Artist A/Alpha", album)
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool)}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), albumResponses: map[int][]api.Response{album.ID: {bad, good}}, batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 1 })
	first, _ := slskd.batchForUsername("bad-peer")
	failedFile := "Artist A/Alpha/1 - One.flac"
	if err := slskd.completeBatchExcept(first, failedFile); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateFailed
	})
	if err := runner.Retry(album.ID); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 2 })
	var second string
	for _, id := range slskd.batchIDs() {
		if id == first {
			continue
		}
		batch, _ := slskd.Batch(context.Background(), id)
		if batch.Username == "bad-peer" {
			second = id
		}
	}
	if second == "" {
		t.Fatal("missing pending retry batch")
	}
	if err := slskd.completeBatchExcept(second, failedFile); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateFailed
	})
	if err := runner.Retry(album.ID); err != nil {
		t.Fatal(err)
	}
	var goodID string
	waitForQueueTest(t, func() bool {
		goodID, _ = slskd.batchForUsername("good-peer")
		return goodID != ""
	})
	if err := slskd.completeBatch(goodID); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
	if slskd.batchCount() != 3 {
		t.Fatalf("unexpected batches after fallback: %d", slskd.batchCount())
	}
	record, _ := store.Get(album.ID)
	if len(record.ExcludedUsers) != 1 || record.ExcludedUsers[0] != "bad-peer" {
		t.Fatalf("failed peer was not excluded for the fallback cycle: %#v", record.ExcludedUsers)
	}
}

func TestStalledTransferFallsBackToNextPeer(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	bad := queueResponse("bad-peer", "Artist A/Alpha", album)
	good := queueResponse("good-peer", "Artist A/Alpha", album)
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool)}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), albumResponses: map[int][]api.Response{album.ID: {bad, good}}, batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	runner.cfg.AlbumTimeout = 50 * time.Millisecond
	runner.cfg.RetryBase = 10 * time.Millisecond
	runner.cfg.RetryMax = 20 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 1 })
	var goodID string
	waitForQueueTest(t, func() bool {
		goodID, _ = slskd.batchForUsername("good-peer")
		return goodID != ""
	})
	if err := slskd.completeBatch(goodID); err != nil {
		t.Fatal(err)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
}

func TestMultiDiscSameBasenameUsesSeparateBatches(t *testing.T) {
	root := t.TempDir()
	album := queueFixtureAlbum(1, "Artist A", "Alpha")
	album.Tracks = []model.Track{
		{ID: 101, AlbumID: 1, ArtistID: 11, Title: "Intro", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1},
		{ID: 102, AlbumID: 1, ArtistID: 11, Title: "Two", TrackNumber: "2", AbsoluteTrackNumber: 2, MediumNumber: 1},
		{ID: 103, AlbumID: 1, ArtistID: 11, Title: "Intro", TrackNumber: "1", AbsoluteTrackNumber: 3, MediumNumber: 2},
		{ID: 104, AlbumID: 1, ArtistID: 11, Title: "Two", TrackNumber: "2", AbsoluteTrackNumber: 4, MediumNumber: 2},
	}
	album.Media = []model.Medium{{MediumNumber: 1, MediumFormat: "CD"}, {MediumNumber: 2, MediumFormat: "CD"}}
	album.Statistics.TrackCount = len(album.Tracks)
	album.Statistics.TotalTrackCount = len(album.Tracks)
	files := []api.File{
		{Filename: "Artist A/Alpha/CD1/01 - Intro.flac", Size: 10, Extension: "flac", BitDepth: 16},
		{Filename: "Artist A/Alpha/CD1/02 - Two.flac", Size: 10, Extension: "flac", BitDepth: 16},
		{Filename: "Artist A/Alpha/CD2/01 - Intro.flac", Size: 10, Extension: "flac", BitDepth: 16},
		{Filename: "Artist A/Alpha/CD2/02 - Two.flac", Size: 10, Extension: "flac", BitDepth: 16},
	}
	lidarr := &fakeLidarr{albums: map[int]model.Album{album.ID: album}, imported: make(map[int]bool)}
	slskd := &fakeSlskd{albums: []model.Album{album}, downloadDir: filepath.Join(root, "downloads"), searchResponses: make(map[string][]api.Response), files: map[int][]api.File{album.ID: files}, batches: make(map[string]api.Batch)}
	runner, store := newQueueTestRunner(t, root, lidarr, slskd)
	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		runner.wg.Wait()
	}()
	runner.startWorker(ctx, album)
	waitForQueueTest(t, func() bool { return slskd.batchCount() == 2 })
	destinations := make(map[string]bool)
	for _, id := range slskd.batchIDs() {
		batch, err := slskd.Batch(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		destinations[batch.Options.Destination] = true
		if err := slskd.completeBatch(id); err != nil {
			t.Fatal(err)
		}
	}
	if len(destinations) != 2 {
		t.Fatalf("multi-disc batches shared a destination: %v", destinations)
	}
	waitForQueueTest(t, func() bool {
		record, _ := store.Get(album.ID)
		return record.State == model.StateImported
	})
	record, _ := store.Get(album.ID)
	if len(record.BatchIDs) != 2 {
		t.Fatalf("expected two persisted batches: %#v", record.BatchIDs)
	}
	seen := make(map[string]bool)
	for _, file := range record.Selected.Files {
		if file.LocalPath == "" || seen[file.LocalPath] {
			t.Fatalf("multi-disc local paths collided: %#v", record.Selected.Files)
		}
		seen[file.LocalPath] = true
		if _, err := os.Stat(file.LocalPath); err != nil {
			t.Fatal(err)
		}
	}
}

func TestEnqueueSplitsLargeBatches(t *testing.T) {
	root := t.TempDir()
	slskd := &fakeSlskd{batches: make(map[string]api.Batch)}
	runner, _ := newQueueTestRunner(t, root, &fakeLidarr{}, slskd)
	album := queueFixtureAlbum(1, "Artist", "Album")
	files := make([]model.FileRef, 65)
	for i := range files {
		files[i] = model.FileRef{Username: "peer", RemotePath: "Artist/Album/" + strconv.Itoa(i+1) + ".flac", Size: 10}
	}
	record := model.AlbumRecord{AlbumID: album.ID, Selected: &model.Candidate{Username: "peer", Files: files}}
	if err := runner.enqueue(context.Background(), &record, album); err != nil {
		t.Fatal(err)
	}
	if len(slskd.batches) != 3 || len(batchIDs(&record)) != 3 {
		t.Fatalf("batches = %d, recorded = %d; want 3", len(slskd.batches), len(batchIDs(&record)))
	}
	for _, batch := range slskd.batches {
		if len(batch.Transfers) > maxFilesPerBatch {
			t.Fatalf("batch has %d files, max %d", len(batch.Transfers), maxFilesPerBatch)
		}
	}
}

func TestEnqueueRetainsSuccessfulChunksAfterFailure(t *testing.T) {
	root := t.TempDir()
	slskd := &fakeSlskd{batches: make(map[string]api.Batch), failEnqueueAt: map[int]bool{1: true}}
	runner, _ := newQueueTestRunner(t, root, &fakeLidarr{}, slskd)
	album := queueFixtureAlbum(1, "Artist", "Album")
	files := make([]model.FileRef, 65)
	for i := range files {
		files[i] = model.FileRef{Username: "peer", RemotePath: "Artist/Album/" + strconv.Itoa(i+1) + ".flac", Size: 10}
	}
	record := model.AlbumRecord{AlbumID: album.ID, Selected: &model.Candidate{Username: "peer", Files: files}}
	if err := runner.enqueue(context.Background(), &record, album); err == nil {
		t.Fatal("expected aggregated enqueue error")
	}
	if len(slskd.batches) != 2 || len(batchIDs(&record)) != 2 {
		t.Fatalf("successful batches = %d, recorded = %d; want 2", len(slskd.batches), len(batchIDs(&record)))
	}
}

func TestEnqueueRetriesTransientPeerEndpointFailure(t *testing.T) {
	root := t.TempDir()
	slskd := &fakeSlskd{batches: make(map[string]api.Batch), failEndpointAt: map[int]bool{1: true}}
	runner, _ := newQueueTestRunner(t, root, &fakeLidarr{}, slskd)
	album := queueFixtureAlbum(1, "Artist", "Album")
	record := model.AlbumRecord{AlbumID: album.ID, RetryCount: 4, Selected: &model.Candidate{Username: "peer", Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/1.flac", Size: 10}}}}
	if err := runner.enqueue(context.Background(), &record, album); err != nil {
		t.Fatal(err)
	}
	if record.RetryCount != 0 {
		t.Fatalf("retry count = %d after peer recovery, want 0", record.RetryCount)
	}
	if slskd.endpointCalls != 2 || len(slskd.batches) != 1 {
		t.Fatalf("endpoint calls = %d, batches = %d; want 2 and 1", slskd.endpointCalls, len(slskd.batches))
	}
}

func TestEnqueueExcludesPeerAfterRepeatedEndpointFailure(t *testing.T) {
	root := t.TempDir()
	slskd := &fakeSlskd{batches: make(map[string]api.Batch), failEndpointAt: map[int]bool{1: true, 2: true, 3: true, 4: true, 5: true, 6: true}}
	runner, _ := newQueueTestRunner(t, root, &fakeLidarr{}, slskd)
	album := queueFixtureAlbum(1, "Artist", "Album")
	record := model.AlbumRecord{AlbumID: album.ID, Selected: &model.Candidate{Username: "peer", Files: []model.FileRef{{Username: "peer", RemotePath: "Artist/Album/1.flac", Size: 10}}}}
	for attempt := 0; attempt < 2; attempt++ {
		if err := runner.enqueue(context.Background(), &record, album); err == nil {
			t.Fatal("expected peer endpoint failure")
		}
		if attempt == 0 && len(record.ExcludedUsers) != 0 {
			t.Fatal("peer was excluded after only one logical failure")
		}
	}
	if len(slskd.batches) != 0 || len(record.ExcludedUsers) != 1 || record.ExcludedUsers[0] != "peer" {
		t.Fatalf("batches = %d, excluded = %#v", len(slskd.batches), record.ExcludedUsers)
	}
}

func TestAlternateFailedPaths(t *testing.T) {
	record := model.AlbumRecord{Selected: &model.Candidate{Files: []model.FileRef{
		{RemotePath: "music/Album/01 - One.flac"},
		{RemotePath: "music\\Album\\02 - Two.flac"},
		{RemotePath: "music/Album/03 - Three.flac", LocalPath: "/downloads/03 - Three.flac"},
	}}}
	batches := []api.Batch{{Transfers: []api.Transfer{
		{Filename: "music/Album/01 - One.flac", Exception: "Transfer rejected: File not shared."},
		{Filename: "music\\Album\\02 - Two.flac", Exception: "Transfer rejected: File not shared."},
		{Filename: "music/Album/03 - Three.flac", Exception: "Transfer rejected: File not shared."},
	}}}
	if !alternateFailedPaths(&record, batches) {
		t.Fatal("expected alternate paths")
	}
	if record.Selected.Files[0].RemotePath != "music\\Album\\01 - One.flac" || record.Selected.Files[1].RemotePath != "music/Album/02 - Two.flac" {
		t.Fatalf("unexpected alternate paths: %#v", record.Selected.Files)
	}
	if record.Selected.Files[2].RemotePath != "music/Album/03 - Three.flac" {
		t.Fatal("completed file path was changed")
	}
	if alternateFailedPaths(&record, batches) {
		t.Fatal("alternate path was toggled more than once")
	}
}

func TestPeerEndpointFailureUsesShortRetry(t *testing.T) {
	runner, _ := newQueueTestRunner(t, t.TempDir(), &fakeLidarr{}, &fakeSlskd{})
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	runner.now = func() time.Time { return now }
	record := model.AlbumRecord{AlbumID: 1, RetryCount: 7}
	runner.fail(&record, &peerEndpointError{err: errors.New("timeout")})
	if record.RetryCount != 0 {
		t.Fatalf("retry count = %d, want reset", record.RetryCount)
	}
	if record.NextRetry == nil || !record.NextRetry.Equal(now.Add(peerRetryDelay)) {
		t.Fatalf("next retry = %v, want %v", record.NextRetry, now.Add(peerRetryDelay))
	}
}

func newQueueTestRunner(t *testing.T, root string, lidarr *fakeLidarr, slskd *fakeSlskd) (*Runner, *state.Store) {
	t.Helper()
	cfg := config.Config{
		DownloadDir:       filepath.Join(root, "downloads"),
		StatePath:         filepath.Join(root, "state.json"),
		PollInterval:      time.Hour,
		SearchTimeout:     5 * time.Second,
		AlbumTimeout:      5 * time.Second,
		QueryInterval:     0,
		RetryBase:         time.Hour,
		RetryMax:          time.Hour,
		Concurrency:       4,
		MaximumPeerQueue:  50,
		AllowedExtensions: []string{".flac"},
	}
	store, err := state.Open(cfg.StatePath, nil)
	if err != nil {
		t.Fatal(err)
	}
	runner := NewRunner(cfg, lidarr, slskd, store, nil)
	runner.batchPoll = 10 * time.Millisecond
	return runner, store
}

func queueResponse(username, folder string, album model.Album) api.Response {
	response := api.Response{Username: username, QueueLength: 1, UploadSpeed: 1024}
	for index, track := range album.Tracks {
		response.Files = append(response.Files, api.File{
			Filename:  folder + "/" + strconv.Itoa(index+1) + " - " + track.Title + ".flac",
			Size:      10,
			Extension: "flac",
			BitDepth:  16,
		})
	}
	return response
}

func queueFixtureAlbum(id int, artist, title string) model.Album {
	album := model.Album{
		ID:       id,
		ArtistID: id + 10,
		Title:    title,
		Artist:   model.Artist{ID: id + 10, ArtistName: artist},
		Tracks: []model.Track{
			{ID: id*10 + 1, AlbumID: id, ArtistID: id + 10, Title: "One", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1},
			{ID: id*10 + 2, AlbumID: id, ArtistID: id + 10, Title: "Two", TrackNumber: "2", AbsoluteTrackNumber: 2, MediumNumber: 1},
		},
	}
	album.Statistics.TrackCount = len(album.Tracks)
	album.Statistics.TotalTrackCount = len(album.Tracks)
	return album
}

func waitForQueueTest(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("condition was not met before timeout")
}
