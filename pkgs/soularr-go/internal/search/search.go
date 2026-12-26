package search

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"soularr-go/internal/api"
	"soularr-go/internal/match"
	"soularr-go/internal/model"
)

const (
	defaultQueueTimeout = 2 * time.Minute
	defaultTimeoutGrace = 5 * time.Second
)

type Service struct {
	client       api.SlskdAPI
	policy       match.Policy
	interval     time.Duration
	timeout      time.Duration
	queueTimeout time.Duration
	timeoutGrace time.Duration
	mu           sync.Mutex
	last         time.Time
}

type query struct {
	shape           string
	text            string
	allowArtistOnly bool
}

func NewService(client api.SlskdAPI, policy match.Policy, interval, timeout time.Duration) *Service {
	if interval < 0 {
		interval = 0
	}
	if timeout < 5*time.Second {
		timeout = 5 * time.Second
	}
	return &Service{
		client:       client,
		policy:       policy,
		interval:     interval,
		timeout:      timeout,
		queueTimeout: defaultQueueTimeout,
		timeoutGrace: defaultTimeoutGrace,
	}
}

func (s *Service) Find(ctx context.Context, album model.Album) (model.Candidate, []model.QueryAttempt, error) {
	return s.find(ctx, album, s.policy)
}

func (s *Service) FindExcluding(ctx context.Context, album model.Album, excludedUsers []string) (model.Candidate, []model.QueryAttempt, error) {
	policy := s.policy
	policy.IgnoredUsers = append(append([]string(nil), s.policy.IgnoredUsers...), excludedUsers...)
	return s.find(ctx, album, policy)
}

func (s *Service) find(ctx context.Context, album model.Album, policy match.Policy) (model.Candidate, []model.QueryAttempt, error) {
	artist := strings.TrimSpace(album.Artist.ArtistName)
	albumTitle := strings.TrimSpace(album.Title)
	queries := []query{
		{shape: "artist_album", text: strings.TrimSpace(artist + " " + albumTitle)},
		{shape: "album", text: albumTitle},
	}
	var attempts []model.QueryAttempt
	var candidates []model.Candidate
	var errs []error
	for _, q := range queries {
		if q.text == "" {
			continue
		}
		responses, attempt, err := s.run(ctx, q, policy)
		attempts = append(attempts, attempt)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		evaluated := match.Evaluate(album, responses, policy, q.allowArtistOnly)
		attempt.UsableCandidates = usableCount(evaluated)
		attempt.Rejections = rejectionCounts(evaluated)
		attempts[len(attempts)-1] = attempt
		candidates = append(candidates, evaluated...)
	}
	best, ok := bestCandidate(candidates)
	if ok && best.Acceptable && !best.NeedsReview {
		return best, attempts, nil
	}
	if artist != "" {
		q := query{shape: "artist", text: artist, allowArtistOnly: true}
		responses, attempt, err := s.run(ctx, q, policy)
		attempts = append(attempts, attempt)
		if err != nil {
			errs = append(errs, err)
		} else {
			evaluated := match.Evaluate(album, responses, policy, true)
			attempt.UsableCandidates = usableCount(evaluated)
			attempt.Rejections = rejectionCounts(evaluated)
			attempts[len(attempts)-1] = attempt
			candidates = append(candidates, evaluated...)
			best, ok = bestCandidate(candidates)
			if ok && best.Acceptable {
				return best, attempts, nil
			}
		}
	}
	if ok && (best.Acceptable || best.NeedsReview) {
		return best, attempts, nil
	}
	if len(errs) > 0 {
		return model.Candidate{}, attempts, errors.Join(errs...)
	}
	return model.Candidate{}, attempts, fmt.Errorf("no usable candidate for album %d", album.ID)
}

func (s *Service) run(ctx context.Context, q query, policy match.Policy) ([]match.Response, model.QueryAttempt, error) {
	attempt := model.QueryAttempt{Query: q.text, Shape: q.shape, StartedAt: time.Now(), Rejections: make(map[string]int)}
	if err := s.waitTurn(ctx); err != nil {
		attempt.Error = err.Error()
		attempt.CompletedAt = time.Now()
		return nil, attempt, err
	}
	request := api.SearchRequest{
		SearchText:             q.text,
		SearchTimeout:          int(s.timeout / time.Millisecond),
		MaximumPeerQueueLength: int(policy.MaximumPeerQueue),
		ResponseLimit:          100,
		FileLimit:              10000,
		FilterResponses:        true,
	}
	search, err := s.client.StartSearch(ctx, request)
	attempt.SearchID = search.ID
	if err == nil && search.ID == "" {
		err = fmt.Errorf("slskd returned an empty search id")
	}
	if err != nil {
		attempt.Error = err.Error()
		attempt.CompletedAt = time.Now()
		return nil, attempt, err
	}
	queuedDeadline := time.Now().Add(s.queueTimeout)
	var activeDeadline time.Time
	active := false
poll:
	for {
		search, err = s.client.Search(ctx, search.ID)
		if err != nil {
			attempt.Error = err.Error()
			attempt.CompletedAt = time.Now()
			return nil, attempt, err
		}
		phase, failed := classifySearchState(search.State)
		if failed {
			err := fmt.Errorf("slskd search %s ended in state %s", search.ID, search.State)
			attempt.Error = err.Error()
			attempt.CompletedAt = time.Now()
			return nil, attempt, err
		}
		if phase == searchTerminal && !responsesPending(search) {
			break poll
		}
		now := time.Now()
		if phase == searchQueued && !active && now.After(queuedDeadline) {
			err := fmt.Errorf("slskd search %s remained queued", search.ID)
			attempt.Error = err.Error()
			attempt.CompletedAt = time.Now()
			return nil, attempt, err
		}
		if phase != searchQueued && !active {
			active = true
			activeDeadline = now.Add(s.timeout + s.timeoutGrace)
		}
		if active && now.After(activeDeadline) {
			err := fmt.Errorf("slskd search %s timed out", search.ID)
			attempt.Error = err.Error()
			attempt.CompletedAt = time.Now()
			return nil, attempt, err
		}
		select {
		case <-ctx.Done():
			attempt.Error = ctx.Err().Error()
			attempt.CompletedAt = time.Now()
			return nil, attempt, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	responses := convertResponses(search.Responses)
	attempt.RawResults = countFiles(search.Responses)
	attempt.CompletedAt = time.Now()
	return responses, attempt, nil
}

type searchPhase int

const (
	searchQueued searchPhase = iota
	searchRunning
	searchTerminal
)

func classifySearchState(value string) (searchPhase, bool) {
	state := strings.ToLower(strings.TrimSpace(value))
	if state == "" || hasSearchStateMarker(state, "queued") || hasSearchStateMarker(state, "initializing") {
		return searchQueued, false
	}
	if hasSearchStateMarker(state, "inprogress") || hasSearchStateMarker(state, "searching") {
		return searchRunning, false
	}
	terminal := false
	for _, marker := range []string{"complete", "completed", "timedout", "responselimitreached", "filelimitreached", "errored", "cancelled", "canceled", "aborted", "rejected"} {
		if hasSearchStateMarker(state, marker) {
			terminal = true
			break
		}
	}
	if !terminal {
		return searchQueued, false
	}
	failed := false
	for _, marker := range []string{"error", "errored", "cancelled", "canceled", "aborted", "rejected"} {
		if hasSearchStateMarker(state, marker) {
			failed = true
			break
		}
	}
	return searchTerminal, failed
}

func hasSearchStateMarker(state, marker string) bool {
	for _, part := range strings.Split(state, ",") {
		if strings.TrimSpace(part) == marker {
			return true
		}
	}
	return false
}

func responsesPending(search api.Search) bool {
	return (search.ResponseCount > 0 || search.FileCount > 0) && len(search.Responses) == 0
}

func (s *Service) waitTurn(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	wait := s.interval - time.Since(s.last)
	if wait > 0 {
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
		}
	}
	s.last = time.Now()
	return nil
}

func bestCandidate(candidates []model.Candidate) (model.Candidate, bool) {
	merged := match.Merge(candidates)
	if best, ok := match.Best(merged); ok {
		return best, true
	}
	for _, candidate := range merged {
		if candidate.NeedsReview && len(candidate.Rejections) == 0 {
			return candidate, true
		}
	}
	return model.Candidate{}, false
}

func convertResponses(responses []api.Response) []match.Response {
	out := make([]match.Response, 0, len(responses))
	for _, response := range responses {
		converted := match.Response{
			Username:    response.Username,
			QueueLength: response.QueueLength,
			UploadSpeed: int64(response.UploadSpeed),
		}
		for _, file := range response.Files {
			converted.Files = append(converted.Files, convertFile(file, file.IsLocked))
		}
		for _, file := range response.LockedFiles {
			converted.LockedFiles = append(converted.LockedFiles, convertFile(file, true))
		}
		out = append(out, converted)
	}
	return out
}

func convertFile(file api.File, locked bool) match.File {
	return match.File{
		RemoteFilename: file.Filename,
		Size:           file.Size,
		Extension:      file.Extension,
		BitRate:        file.BitRate,
		BitDepth:       file.BitDepth,
		SampleRate:     file.SampleRate,
		IsLocked:       locked,
	}
}

func countFiles(responses []api.Response) int {
	count := 0
	for _, response := range responses {
		count += len(response.Files) + len(response.LockedFiles)
	}
	return count
}

func usableCount(candidates []model.Candidate) int {
	count := 0
	for _, candidate := range candidates {
		if candidate.Acceptable && !candidate.NeedsReview {
			count++
		}
	}
	return count
}

func rejectionCounts(candidates []model.Candidate) map[string]int {
	counts := make(map[string]int)
	for _, candidate := range candidates {
		for _, rejection := range candidate.Rejections {
			counts[rejection.Code]++
		}
	}
	return counts
}
