package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"

	"soularr-go/internal/model"
)

const lidarrTestKey = "lidarr-test-key"

func TestLidarrMissingAlbumsPagination(t *testing.T) {
	var mu sync.Mutex
	var pages []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkLidarrRequest(t, r, http.MethodGet, "/api/v1/wanted/missing")
		query := r.URL.Query()
		if query.Get("includeArtist") != "true" || query.Get("monitored") != "true" {
			t.Errorf("missing wanted filters: %s", r.URL.RawQuery)
		}
		if query.Get("pageSize") == "" {
			t.Error("pageSize is missing")
		}
		page := query.Get("page")
		mu.Lock()
		pages = append(pages, page)
		mu.Unlock()
		switch page {
		case "1":
			writeLidarrJSON(t, w, http.StatusOK, map[string]any{
				"page": 1, "pageSize": 2, "totalRecords": 3,
				"records": []any{
					map[string]any{"id": 1, "title": "First", "artist": map[string]any{"id": 10, "artistName": "Artist"}},
					map[string]any{"id": 2, "title": "Second"},
				},
			})
		case "2":
			writeLidarrJSON(t, w, http.StatusOK, map[string]any{
				"page": 2, "pageSize": 2, "totalRecords": 3,
				"records": []any{
					map[string]any{"id": 3, "title": "Third"},
				},
			})
		default:
			http.Error(w, "unexpected page", http.StatusBadRequest)
		}
	}))
	defer server.Close()

	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	albums, err := client.MissingAlbums(context.Background())
	if err != nil {
		t.Fatalf("MissingAlbums returned an error: %v", err)
	}
	if len(albums) != 3 {
		t.Fatalf("got %d albums, want 3", len(albums))
	}
	if albums[0].Artist.ArtistName != "Artist" {
		t.Errorf("artist was not decoded: %+v", albums[0].Artist)
	}
	mu.Lock()
	gotPages := append([]string(nil), pages...)
	mu.Unlock()
	if !reflect.DeepEqual(gotPages, []string{"1", "2"}) {
		t.Errorf("requested pages %v, want [1 2]", gotPages)
	}
}

func TestLidarrMissingAlbumsNestedPaging(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkLidarrRequest(t, r, http.MethodGet, "/api/v1/wanted/missing")
		writeLidarrJSON(t, w, http.StatusOK, map[string]any{
			"paging": map[string]any{
				"page": 1, "pageSize": 1, "totalRecords": 1,
				"records": []any{map[string]any{"id": 7, "title": "Nested"}},
			},
		})
	}))
	defer server.Close()

	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	albums, err := client.MissingAlbums(context.Background())
	if err != nil {
		t.Fatalf("MissingAlbums returned an error: %v", err)
	}
	if len(albums) != 1 || albums[0].ID != 7 || albums[0].Title != "Nested" {
		t.Errorf("unexpected albums: %+v", albums)
	}
}

func TestLidarrTracksAndAlbum(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkLidarrRequest(t, r, http.MethodGet, r.URL.Path)
		switch r.URL.Path {
		case "/api/v1/track":
			if got := r.URL.Query().Get("albumId"); got != "17" {
				t.Errorf("albumId = %q, want 17", got)
			}
			writeLidarrJSON(t, w, http.StatusOK, []model.Track{{
				ID: 101, AlbumID: 17, ArtistID: 10, Title: "Track", TrackNumber: "1", AbsoluteTrackNumber: 1, MediumNumber: 1,
			}})
		case "/api/v1/album":
			if got := r.URL.Query().Get("albumIds"); got != "17" {
				t.Errorf("albumIds = %q, want 17", got)
			}
			writeLidarrJSON(t, w, http.StatusOK, []model.Album{{
				ID: 17, ArtistID: 10, Title: "Album", Artist: model.Artist{ID: 10, ArtistName: "Artist"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	tracks, err := client.Tracks(context.Background(), 17)
	if err != nil {
		t.Fatalf("Tracks returned an error: %v", err)
	}
	if len(tracks) != 1 || tracks[0].Title != "Track" || tracks[0].TrackNumber != "1" {
		t.Errorf("unexpected tracks: %+v", tracks)
	}
	album, err := client.Album(context.Background(), 17)
	if err != nil {
		t.Fatalf("Album returned an error: %v", err)
	}
	if album.ID != 17 || album.Title != "Album" || album.Artist.ArtistName != "Artist" {
		t.Errorf("unexpected album: %+v", album)
	}
}

func TestLidarrManualImport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkLidarrRequest(t, r, http.MethodGet, "/api/v1/manualimport")
		query := r.URL.Query()
		if query.Get("folder") != "/downloads/album" || query.Get("artistId") != "42" {
			t.Errorf("unexpected manual import query: %s", r.URL.RawQuery)
		}
		if query.Get("filterExistingFiles") != "true" || query.Get("replaceExistingFiles") != "true" {
			t.Errorf("unexpected manual import flags: %s", r.URL.RawQuery)
		}
		writeLidarrJSON(t, w, http.StatusOK, []ManualImportResource{{
			ID: 9, Path: "/downloads/album/track.flac", Name: "track.flac", Size: 1234,
			Artist: model.Artist{ID: 42, ArtistName: "Artist"}, Album: model.Album{ID: 17, Title: "Album"},
			AlbumReleaseID: 8, Tracks: []model.Track{{ID: 101, AlbumID: 17, Title: "Track"}}, TrackIDs: []int{101},
			Quality:      QualityModel{Quality: Quality{ID: 6, Name: "FLAC"}, Revision: Revision{Version: 1, Real: 2}},
			ReleaseGroup: "group", IndexerFlags: 3, DownloadID: "download", AdditionalFile: true,
			ReplaceExistingFiles: true, DisableReleaseSwitching: true,
			Rejections: []ManualImportRejection{{Reason: "reason", Type: "permanent"}},
		}})
	}))
	defer server.Close()

	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	resources, err := client.ManualImport(context.Background(), "/downloads/album", 42)
	if err != nil {
		t.Fatalf("ManualImport returned an error: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("got %d resources, want 1", len(resources))
	}
	resource := resources[0]
	if resource.Artist.ID != 42 || resource.Album.ID != 17 || resource.AlbumReleaseID != 8 {
		t.Errorf("identities were not decoded: %+v", resource)
	}
	if len(resource.Tracks) != 1 || !reflect.DeepEqual(resource.TrackIDs, []int{101}) {
		t.Errorf("tracks were not decoded: %+v", resource)
	}
	if resource.Quality.Quality.Name != "FLAC" || resource.Quality.Revision.Real != 2 {
		t.Errorf("quality was not decoded: %+v", resource.Quality)
	}
	if len(resource.Rejections) != 1 || resource.Rejections[0].Reason != "reason" {
		t.Errorf("rejections were not decoded: %+v", resource.Rejections)
	}
}

func TestLidarrStartManualImport(t *testing.T) {
	files := []ManualImportFile{{
		Path: "/downloads/album/track.flac", ArtistID: 42, AlbumID: 17, AlbumReleaseID: 8,
		TrackIDs: []int{101}, Quality: QualityModel{Quality: Quality{ID: 6, Name: "FLAC"}, Revision: Revision{Version: 1, Real: 2}},
		ReleaseGroup: "group", IndexerFlags: 3, DownloadID: "download", DisableReleaseSwitching: true,
	}}
	for _, status := range []int{http.StatusOK, http.StatusCreated, http.StatusAccepted} {
		t.Run(strconv.Itoa(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				checkLidarrRequest(t, r, http.MethodPost, "/api/v1/command")
				var command ManualImportCommand
				if err := json.NewDecoder(r.Body).Decode(&command); err != nil {
					t.Errorf("decode command: %v", err)
				}
				if command.Name != "ManualImport" || command.ImportMode != "copy" || command.ReplaceExistingFiles {
					t.Errorf("unexpected command options: %+v", command)
				}
				if !reflect.DeepEqual(command.Files, files) {
					t.Errorf("command files = %+v, want %+v", command.Files, files)
				}
				writeLidarrJSON(t, w, status, CommandResource{ID: 9, Name: "ManualImport", Status: "queued"})
			}))
			defer server.Close()
			client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
			resource, err := client.StartManualImport(context.Background(), files)
			if err != nil {
				t.Fatalf("StartManualImport returned an error for status %d: %v", status, err)
			}
			if resource.ID != 9 || resource.Status != "queued" {
				t.Errorf("unexpected command resource: %+v", resource)
			}
		})
	}
}

func TestLidarrStartManualImportSendsEmptyFiles(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var command ManualImportCommand
		if err := json.NewDecoder(r.Body).Decode(&command); err != nil {
			t.Errorf("decode command: %v", err)
		}
		if command.Files == nil || len(command.Files) != 0 {
			t.Errorf("files = %#v, want non-nil empty slice", command.Files)
		}
		writeLidarrJSON(t, w, http.StatusAccepted, CommandResource{ID: 9, Status: "queued"})
	}))
	defer server.Close()
	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	if _, err := client.StartManualImport(context.Background(), nil); err != nil {
		t.Fatalf("StartManualImport returned an error: %v", err)
	}
}

func TestLidarrCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		checkLidarrRequest(t, r, http.MethodGet, "/api/v1/command/9")
		writeLidarrJSON(t, w, http.StatusOK, CommandResource{ID: 9, Name: "ManualImport", Status: "completed"})
	}))
	defer server.Close()
	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	resource, err := client.Command(context.Background(), 9)
	if err != nil {
		t.Fatalf("Command returned an error: %v", err)
	}
	if resource.ID != 9 || resource.Status != "completed" {
		t.Errorf("unexpected command resource: %+v", resource)
	}
}

func TestLidarrHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "lidarr unavailable", http.StatusBadGateway)
	}))
	defer server.Close()

	client := NewLidarrClient(server.URL, lidarrTestKey, server.Client())
	_, err := client.Tracks(context.Background(), 17)
	if err == nil {
		t.Fatal("Tracks returned nil error")
	}
	var httpErr *HTTPError
	if !errors.As(err, &httpErr) {
		t.Fatalf("error type = %T, want *HTTPError", err)
	}
	if httpErr.StatusCode != http.StatusBadGateway {
		t.Errorf("unexpected HTTP error: %+v", httpErr)
	}
}

func checkLidarrRequest(t *testing.T, r *http.Request, method, path string) {
	t.Helper()
	if r.Method != method {
		t.Errorf("method = %s, want %s", r.Method, method)
	}
	if r.URL.Path != path {
		t.Errorf("path = %s, want %s", r.URL.Path, path)
	}
	if got := r.Header.Get("X-Api-Key"); got != lidarrTestKey {
		t.Errorf("X-Api-Key = %q", got)
	}
}

func writeLidarrJSON(t *testing.T, w http.ResponseWriter, status int, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode response: %v", err)
	}
}
