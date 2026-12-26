package search

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"soularr-go/internal/api"
	"soularr-go/internal/match"
	"soularr-go/internal/model"
)

type fakeSlskd struct {
	mu        sync.Mutex
	responses map[string][]api.Response
	state     string
	states    []string
	polls     int
	calls     []string
	requests  []api.SearchRequest
}

func (f *fakeSlskd) StartSearch(_ context.Context, request api.SearchRequest) (api.Search, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, request.SearchText)
	f.requests = append(f.requests, request)
	return api.Search{ID: request.SearchText, SearchText: request.SearchText, State: "Searching"}, nil
}

func (f *fakeSlskd) Search(_ context.Context, id string) (api.Search, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	state := f.state
	if len(f.states) > 0 {
		index := f.polls
		if index >= len(f.states) {
			index = len(f.states) - 1
		}
		state = f.states[index]
		f.polls++
	} else if state == "" {
		state = "Completed"
	}
	return api.Search{ID: id, SearchText: id, State: state, Responses: f.responses[id]}, nil
}

func (f *fakeSlskd) UserEndpoint(context.Context, string) error {
	return nil
}

func (f *fakeSlskd) EnqueueBatch(context.Context, api.BatchRequest) (api.BatchResponse, error) {
	return api.BatchResponse{}, errors.New("not implemented")
}

func (f *fakeSlskd) Batch(context.Context, string) (api.Batch, error) {
	return api.Batch{}, errors.New("not implemented")
}

func (f *fakeSlskd) callShapes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.calls...)
}

func TestFindFallsBackToAlbumOnly(t *testing.T) {
	album := searchFixtureAlbum()
	fake := &fakeSlskd{responses: map[string][]api.Response{
		"The Sparkle Files": {searchResponse("Enter Shikari/The Sparkle Files", "01 - Skyfalls", "02 - Nothing Is True")},
	}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	candidate, attempts, err := service.Find(context.Background(), album)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}
	if !candidate.Acceptable || candidate.NeedsReview {
		t.Fatalf("expected acceptable candidate: %#v", candidate)
	}
	calls := fake.callShapes()
	if len(calls) != 2 || calls[0] != "Enter Shikari The Sparkle Files" || calls[1] != "The Sparkle Files" {
		t.Fatalf("unexpected queries: %v", calls)
	}
	if len(attempts) != 2 || attempts[0].Shape != "artist_album" || attempts[1].Shape != "album" {
		t.Fatalf("unexpected attempts: %#v", attempts)
	}
}

func TestFindArtistFallbackUsesTrackEvidence(t *testing.T) {
	album := searchFixtureAlbum()
	fake := &fakeSlskd{responses: map[string][]api.Response{
		"Enter Shikari": {searchResponse("Enter Shikari", "Skyfalls", "Nothing Is True")},
	}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	candidate, attempts, err := service.Find(context.Background(), album)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}
	if !candidate.Acceptable {
		t.Fatalf("expected artist-only candidate: %#v", candidate)
	}
	calls := fake.callShapes()
	if len(calls) != 3 || calls[2] != "Enter Shikari" {
		t.Fatalf("artist fallback was not attempted: %v", calls)
	}
	if len(attempts) != 3 || attempts[2].Shape != "artist" {
		t.Fatalf("unexpected attempts: %#v", attempts)
	}
}

func TestFindFallsBackWhenResultsAreRejected(t *testing.T) {
	album := searchFixtureAlbum()
	fake := &fakeSlskd{responses: map[string][]api.Response{
		"Enter Shikari The Sparkle Files": {searchResponse("Other Artist/Other Album", "01 - Skyfalls", "02 - Nothing Is True")},
		"Enter Shikari":                   {searchResponse("Enter Shikari", "Skyfalls", "Nothing Is True")},
	}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	candidate, attempts, err := service.Find(context.Background(), album)
	if err != nil {
		t.Fatalf("Find returned error: %v", err)
	}
	if !candidate.Acceptable {
		t.Fatalf("expected fallback candidate: %#v", candidate)
	}
	if len(attempts) != 3 || attempts[0].RawResults == 0 {
		t.Fatalf("rejected raw results were not recorded: %#v", attempts)
	}
}

func TestSearchTerminalStates(t *testing.T) {
	for _, state := range []string{"Complete", "Completed", "TimedOut", "ResponseLimitReached", "FileLimitReached", "Completed, TimedOut", "Completed, ResponseLimitReached", "Completed, FileLimitReached"} {
		t.Run(state, func(t *testing.T) {
			fake := &fakeSlskd{
				state: state,
				responses: map[string][]api.Response{
					"query": {searchResponse("Artist/Album", "01 - One")},
				},
			}
			service := NewService(fake, match.Policy{}, 0, 5*time.Second)
			responses, _, err := service.run(context.Background(), query{text: "query"}, match.Policy{})
			if err != nil {
				t.Fatalf("run returned error for %s: %v", state, err)
			}
			if len(responses) != 1 {
				t.Fatalf("responses = %d, want 1", len(responses))
			}
		})
	}
	for _, state := range []string{"Errored", "Cancelled"} {
		t.Run(state, func(t *testing.T) {
			fake := &fakeSlskd{state: state, responses: map[string][]api.Response{}}
			service := NewService(fake, match.Policy{}, 0, 5*time.Second)
			if _, _, err := service.run(context.Background(), query{text: "query"}, match.Policy{}); err == nil {
				t.Fatalf("run accepted failed search state %s", state)
			}
		})
	}
}

func TestSearchWaitsThroughQueuedState(t *testing.T) {
	fake := &fakeSlskd{
		states: []string{"Queued", "InProgress", "Completed, ResponseLimitReached"},
		responses: map[string][]api.Response{
			"query": {searchResponse("Artist/Album", "01 - One")},
		},
	}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	service.queueTimeout = time.Second
	responses, _, err := service.run(context.Background(), query{text: "query"}, match.Policy{})
	if err != nil {
		t.Fatal(err)
	}
	if len(responses) != 1 || fake.polls != 3 {
		t.Fatalf("responses = %d, polls = %d; want 1 and 3", len(responses), fake.polls)
	}
}

func TestSearchQueuedTimeout(t *testing.T) {
	fake := &fakeSlskd{states: []string{"Queued"}, responses: map[string][]api.Response{}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	service.queueTimeout = -time.Second
	_, _, err := service.run(context.Background(), query{text: "query"}, match.Policy{})
	if err == nil || !strings.Contains(err.Error(), "remained queued") {
		t.Fatalf("error = %v, want queued timeout", err)
	}
}

func TestSearchActiveTimeout(t *testing.T) {
	fake := &fakeSlskd{states: []string{"InProgress"}, responses: map[string][]api.Response{}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	service.timeout = time.Nanosecond
	service.timeoutGrace = 0
	_, _, err := service.run(context.Background(), query{text: "query"}, match.Policy{})
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("error = %v, want active timeout", err)
	}
}

func TestResponsesPending(t *testing.T) {
	if !responsesPending(api.Search{ResponseCount: 1}) {
		t.Fatal("expected response payload to be pending")
	}
	if responsesPending(api.Search{ResponseCount: 1, Responses: []api.Response{{}}}) {
		t.Fatal("response payload is already present")
	}
	if responsesPending(api.Search{}) {
		t.Fatal("empty search does not have pending responses")
	}
}

func TestSearchTimeoutIsSentInMilliseconds(t *testing.T) {
	album := searchFixtureAlbum()
	fake := &fakeSlskd{responses: map[string][]api.Response{}}
	service := NewService(fake, match.Policy{}, 0, 5*time.Second)
	if _, _, err := service.Find(context.Background(), album); err == nil {
		t.Fatalf("expected Find to fail without responses")
	}
	fake.mu.Lock()
	defer fake.mu.Unlock()
	if len(fake.requests) == 0 {
		t.Fatalf("no searches were started")
	}
	for _, request := range fake.requests {
		if request.SearchTimeout != int(5*time.Second/time.Millisecond) {
			t.Fatalf("expected searchTimeout in milliseconds, got %d", request.SearchTimeout)
		}
	}
}

func searchFixtureAlbum() model.Album {
	return model.Album{
		ID:       42,
		ArtistID: 7,
		Title:    "The Sparkle Files",
		Artist:   model.Artist{ID: 7, ArtistName: "Enter Shikari"},
		Tracks: []model.Track{
			{ID: 1, AlbumID: 42, ArtistID: 7, Title: "Skyfalls", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1},
			{ID: 2, AlbumID: 42, ArtistID: 7, Title: "Nothing Is True", TrackNumber: "2", AbsoluteTrackNumber: 2, MediumNumber: 1},
		},
	}
}

func searchResponse(folder string, names ...string) api.Response {
	response := api.Response{Username: "peer", QueueLength: 1, UploadSpeed: 1024}
	for _, name := range names {
		response.Files = append(response.Files, api.File{
			Filename:  folder + "/" + name + ".flac",
			Size:      10 * 1024 * 1024,
			Extension: "flac",
			BitDepth:  16,
		})
	}
	return response
}
