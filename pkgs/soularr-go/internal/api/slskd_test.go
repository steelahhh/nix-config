package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"testing"
)

const slskdTestKey = "slskd-test-key"

func TestSlskdStartSearch(t *testing.T) {
	request := SearchRequest{
		SearchText: "Artist Album", SearchTimeout: 45, MaximumPeerQueueLength: 10,
		MinimumPeerUploadSpeed: 1024, ResponseLimit: 20, FileLimit: 100, FilterResponses: true,
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkSlskdRequest(t, r, http.MethodPost, "/api/v0/searches")
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Errorf("decode search request: %v", err)
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		expected := map[string]any{
			"searchText": "Artist Album", "searchTimeout": float64(45),
			"maximumPeerQueueLength": float64(10), "minimumPeerUploadSpeed": float64(1024),
			"responseLimit": float64(20), "fileLimit": float64(100), "filterResponses": true,
		}
		if !reflect.DeepEqual(payload, expected) {
			t.Errorf("search payload = %#v, want %#v", payload, expected)
		}
		writeSlskdJSON(t, w, http.StatusOK, map[string]any{
			"id": "search-id", "searchText": request.SearchText, "state": "InProgress",
			"responses": []any{map[string]any{
				"username": "peer",
				"files": []any{map[string]any{
					"filename": "\\music\\album\\track.flac", "size": float64(1234), "extension": ".flac",
					"bitRate": float64(320), "bitDepth": float64(16), "sampleRate": float64(44100),
					"isVariableBitRate": true, "isLocked": false,
				}},
				"lockedFiles": []any{map[string]any{
					"filename": "\\music\\album\\locked.flac", "size": float64(99), "extension": ".flac",
					"bitRate": float64(160), "bitDepth": float64(16), "sampleRate": float64(44100),
					"isVariableBitRate": false, "isLocked": true,
				}},
				"queueLength": float64(7), "uploadSpeed": float64(2048), "hasFreeUploadSlot": true,
			}},
		})
	}))
	defer server.Close()

	client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
	search, err := client.StartSearch(context.Background(), request)
	if err != nil {
		t.Fatalf("StartSearch returned an error: %v", err)
	}
	if search.ID != "search-id" || search.State != "InProgress" || len(search.Responses) != 1 {
		t.Fatalf("unexpected search: %+v", search)
	}
	response := search.Responses[0]
	if response.Username != "peer" || response.QueueLength != 7 || response.UploadSpeed != 2048 || !response.HasFreeUploadSlot {
		t.Errorf("response metadata was not decoded: %+v", response)
	}
	if len(response.Files) != 1 || response.Files[0].Filename != "\\music\\album\\track.flac" || response.Files[0].BitRate != 320 {
		t.Errorf("files were not decoded: %+v", response.Files)
	}
	if len(response.LockedFiles) != 1 || !response.LockedFiles[0].IsLocked {
		t.Errorf("locked files were not decoded: %+v", response.LockedFiles)
	}
}

func TestSlskdSearch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkSlskdRequest(t, r, http.MethodGet, "/api/v0/searches/search-id")
		if got := r.URL.Query().Get("includeResponses"); got != "true" {
			t.Errorf("includeResponses = %q, want true", got)
		}
		writeSlskdJSON(t, w, http.StatusOK, map[string]any{
			"id": "search-id", "searchText": "Artist Album", "state": "Completed",
			"responses": []any{map[string]any{
				"username": "peer", "files": []any{}, "lockedFiles": []any{},
				"queueLength": float64(0), "uploadSpeed": float64(0), "hasFreeUploadSlot": false,
			}},
		})
	}))
	defer server.Close()

	client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
	search, err := client.Search(context.Background(), "search-id")
	if err != nil {
		t.Fatalf("Search returned an error: %v", err)
	}
	if search.ID != "search-id" || search.State != "Completed" || len(search.Responses) != 1 {
		t.Errorf("unexpected search: %+v", search)
	}
}

func TestSlskdEnqueueBatch(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusMultiStatus} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			request := BatchRequest{
				ID: "batch-id", SearchID: "search-id", Username: "peer",
				Files:   []BatchFile{{Filename: "\\music\\album\\track.flac", Size: 1234}},
				Options: BatchOptions{Destination: "album", ExternalID: "external-id"},
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				checkSlskdRequest(t, r, http.MethodPost, "/api/v0/transfers/downloads/batches")
				if got := r.Header.Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q", got)
				}
				var payload map[string]any
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Errorf("decode batch request: %v", err)
					http.Error(w, "bad request", http.StatusBadRequest)
					return
				}
				expected := map[string]any{
					"id": "batch-id", "searchId": "search-id", "username": "peer",
					"files":   []any{map[string]any{"filename": "\\music\\album\\track.flac", "size": float64(1234)}},
					"options": map[string]any{"destination": "album", "externalId": "external-id"},
				}
				if !reflect.DeepEqual(payload, expected) {
					t.Errorf("batch payload = %#v, want %#v", payload, expected)
				}
				writeSlskdJSON(t, w, status, map[string]any{
					"batch": map[string]any{
						"id": "batch-id", "searchId": "search-id", "username": "peer",
						"transfers": []any{map[string]any{
							"id": "transfer-id", "username": "peer", "filename": "\\music\\album\\track.flac",
							"size": float64(1234), "bytesTransferred": float64(500), "state": "Queued",
							"stateDescription": "queued", "exception": "", "removed": false,
						}},
						"options": map[string]any{"destination": "album", "externalId": "external-id"},
					},
					"failures": []any{map[string]any{"filename": "bad.flac", "message": "queue failed"}},
				})
			}))
			defer server.Close()

			client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
			response, err := client.EnqueueBatch(context.Background(), request)
			if err != nil {
				t.Fatalf("EnqueueBatch returned an error for status %d: %v", status, err)
			}
			if response.Batch.ID != "batch-id" || len(response.Batch.Transfers) != 1 {
				t.Fatalf("unexpected batch response: %+v", response)
			}
			transfer := response.Batch.Transfers[0]
			if transfer.ID != "transfer-id" || transfer.State != "Queued" || transfer.BytesTransferred != 500 {
				t.Errorf("transfer was not decoded: %+v", transfer)
			}
			if len(response.Failures) != 1 || response.Failures[0].Message != "queue failed" {
				t.Errorf("failures were not decoded: %+v", response.Failures)
			}
		})
	}
}

func TestSlskdBatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkSlskdRequest(t, r, http.MethodGet, "/api/v0/transfers/downloads/batches/batch-id")
		if r.URL.RawQuery != "" {
			t.Errorf("unexpected query: %s", r.URL.RawQuery)
		}
		writeSlskdJSON(t, w, http.StatusOK, map[string]any{
			"id": "batch-id", "searchId": "search-id", "username": "peer",
			"transfers": []any{map[string]any{
				"id": "transfer-id", "username": "peer", "filename": "\\music\\album\\track.flac",
				"size": float64(1234), "bytesTransferred": float64(1234), "state": "Completed",
				"stateDescription": "completed", "exception": "", "removed": true,
			}},
			"options": map[string]any{"destination": "album", "externalId": "external-id"},
		})
	}))
	defer server.Close()

	client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
	batch, err := client.Batch(context.Background(), "batch-id")
	if err != nil {
		t.Fatalf("Batch returned an error: %v", err)
	}
	if batch.ID != "batch-id" || batch.SearchID != "search-id" || len(batch.Transfers) != 1 {
		t.Fatalf("unexpected batch: %+v", batch)
	}
	transfer := batch.Transfers[0]
	if transfer.State != "Completed" || transfer.StateDescription != "completed" || !transfer.Removed {
		t.Errorf("transfer was not decoded: %+v", transfer)
	}
	if batch.Options.Destination != "album" || batch.Options.ExternalID != "external-id" {
		t.Errorf("options were not decoded: %+v", batch.Options)
	}
}

func TestSlskdUserEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkSlskdRequest(t, r, http.MethodGet, "/api/v0/users/peer/endpoint")
		writeSlskdJSON(t, w, http.StatusOK, map[string]any{"address": "192.0.2.1", "port": 50300})
	}))
	defer server.Close()
	client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
	if err := client.UserEndpoint(context.Background(), "peer"); err != nil {
		t.Fatalf("UserEndpoint returned an error: %v", err)
	}
}

func TestSlskdHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "slskd unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := NewSlskdClient(server.URL, slskdTestKey, server.Client())
	_, err := client.Batch(context.Background(), "batch-id")
	if err == nil {
		t.Fatal("Batch returned nil error")
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T, want *HTTPError", err)
	}
	if httpErr.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("unexpected HTTP error: %+v", httpErr)
	}
}

func checkSlskdRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	if r.Method != method {
		t.Errorf("method = %s, want %s", r.Method, method)
	}
	if r.URL.Path != path {
		t.Errorf("path = %s, want %s", r.URL.Path, path)
	}
	if got := r.Header.Get("X-API-Key"); got != slskdTestKey {
		t.Errorf("X-API-Key = %q", got)
	}
}

func writeSlskdJSON(t *testing.T, w http.ResponseWriter, status int, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
