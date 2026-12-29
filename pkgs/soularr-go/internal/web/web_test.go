package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"soularr-go/internal/model"
	"soularr-go/internal/state"
)

type fakeController struct {
	retryID     int
	approveID   int
	candidateID string
	notFound    bool
}

func (f *fakeController) Retry(albumID int) error {
	f.retryID = albumID
	if f.notFound {
		return state.ErrNotFound
	}
	return nil
}

func (f *fakeController) Approve(albumID int, candidateID string) error {
	f.approveID = albumID
	f.candidateID = candidateID
	if f.notFound {
		return state.ErrNotFound
	}
	return nil
}

func TestIndexRendersReviewActions(t *testing.T) {
	store, err := state.Open(t.TempDir()+"/state.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(New(store, &fakeController{}))
	defer server.Close()

	response, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	page := string(body)
	for _, want := range []string{
		"/candidates/",
		"'/approve'",
		"candidate.reasons",
		"candidate.username",
		"candidate.folder",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("index page missing %q", want)
		}
	}
}

func TestHealthAlbumsRetryAndApprove(t *testing.T) {
	store, err := state.Open(t.TempDir()+"/state.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(model.AlbumRecord{AlbumID: 7, ArtistName: "Artist", AlbumTitle: "Album", State: model.StateFailed}); err != nil {
		t.Fatal(err)
	}
	controller := &fakeController{}
	server := httptest.NewServer(New(store, controller))
	defer server.Close()

	response, err := http.Get(server.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("health status = %d", response.StatusCode)
	}
	response, err = http.Get(server.URL + "/api/v1/albums")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusOK || !strings.Contains(string(body), `"albumId":7`) {
		t.Fatalf("albums response = %d %s", response.StatusCode, body)
	}
	request, _ := http.NewRequest(http.MethodPost, server.URL+"/api/v1/albums/7/retry", nil)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusAccepted || controller.retryID != 7 {
		t.Fatalf("retry response = %d, id = %d", response.StatusCode, controller.retryID)
	}
	request, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/albums/7/candidates/candidate-1/approve", nil)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusAccepted || controller.approveID != 7 || controller.candidateID != "candidate-1" {
		t.Fatalf("approve response = %d, id = %d, candidate = %q", response.StatusCode, controller.approveID, controller.candidateID)
	}
	controller.notFound = true
	request, _ = http.NewRequest(http.MethodPost, server.URL+"/api/v1/albums/99/retry", nil)
	response, err = http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("missing retry status = %d", response.StatusCode)
	}
}
