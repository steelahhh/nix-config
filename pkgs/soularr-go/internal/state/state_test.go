package state

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"soularr-go/internal/model"
)

func TestStoreAtomicRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	original := testRecord(1)
	want := testRecord(1)
	if err := store.Put(original); err != nil {
		t.Fatal(err)
	}
	original.Selected.Files[0].Username = "changed"
	original.Attempts[0].Rejections["quality"] = 99
	*original.NextRetry = time.Time{}
	got, ok := store.Get(1)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("stored record changed through input: %#v", got)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded []model.AlbumRecord
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded) != 1 || !reflect.DeepEqual(decoded[0], want) {
		t.Fatalf("persisted record mismatch: %#v", decoded)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "state.json" {
		t.Fatalf("temporary files remain: %#v", entries)
	}
	reopened, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, ok = reopened.Get(1)
	if !ok || !reflect.DeepEqual(got, want) {
		t.Fatalf("round-trip record mismatch: %#v", got)
	}
	if snapshot := reopened.Snapshot(); !reflect.DeepEqual(snapshot, []model.AlbumRecord{want}) {
		t.Fatalf("round-trip snapshot mismatch: %#v", snapshot)
	}
}

func TestOpenQuarantinesCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	corrupt := []byte("{not json")
	if err := os.WriteFile(path, corrupt, 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(path, nil)
	if err != nil {
		t.Fatalf("Open failed on corrupt state: %v", err)
	}
	if snapshot := store.Snapshot(); len(snapshot) != 0 {
		t.Fatalf("snapshot = %#v, want empty", snapshot)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	quarantined := ""
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "state.json.corrupt-") {
			quarantined = filepath.Join(filepath.Dir(path), entry.Name())
		}
	}
	if quarantined == "" {
		t.Fatalf("corrupt state file was not quarantined: %v", entries)
	}
	data, err := os.ReadFile(quarantined)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(corrupt) {
		t.Fatalf("quarantined content mismatch: %q", data)
	}
}

func TestOpenQuarantineNamesAreUnique(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	for i := 0; i < 2; i++ {
		if err := os.WriteFile(path, []byte("{not json"), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Open(path, nil); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatal(err)
	}
	quarantines := 0
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "state.json.corrupt-") {
			quarantines++
		}
	}
	if quarantines != 2 {
		t.Fatalf("quarantine count = %d, want 2", quarantines)
	}
}

func TestOpenMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "state.json")
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot := store.Snapshot(); len(snapshot) != 0 {
		t.Fatalf("snapshot = %#v, want empty", snapshot)
	}
	if _, ok := store.Get(42); ok {
		t.Fatal("Get found a record in an empty store")
	}
	if err := store.Update(42, func(*model.AlbumRecord) {}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Update error = %v, want ErrNotFound", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Open created the missing state file: %v", err)
	}
}

func TestStoreReturnsCopies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := testRecord(7)
	if err := store.Put(want); err != nil {
		t.Fatal(err)
	}
	got, ok := store.Get(7)
	if !ok {
		t.Fatal("Get did not find the record")
	}
	got.Selected.Files[0].RemotePath = "changed"
	got.Selected.Reasons[0] = "changed"
	got.Selected.Rejections[0].Code = "changed"
	got.Attempts[0].Query = "changed"
	got.Attempts[0].Rejections["quality"] = 99
	*got.NextRetry = time.Time{}
	snapshot := store.Snapshot()
	snapshot[0].Selected.Username = "changed"
	snapshot[0].Attempts[0].Rejections["quality"] = 100
	*snapshot[0].NextRetry = time.Time{}
	fresh, ok := store.Get(7)
	if !ok || !reflect.DeepEqual(fresh, want) {
		t.Fatalf("stored record was mutated through a copy: %#v", fresh)
	}
}

func TestStoreConcurrentUpdates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(model.AlbumRecord{AlbumID: 1}); err != nil {
		t.Fatal(err)
	}
	const workers = 8
	const updatesPerWorker = 10
	errors := make(chan error, workers)
	var wait sync.WaitGroup
	for i := 0; i < workers; i++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for j := 0; j < updatesPerWorker; j++ {
				if err := store.Update(1, func(record *model.AlbumRecord) {
					record.ImportAttempts++
				}); err != nil {
					errors <- err
					return
				}
			}
		}()
	}
	wait.Wait()
	close(errors)
	for err := range errors {
		t.Fatal(err)
	}
	want := workers * updatesPerWorker
	got, ok := store.Get(1)
	if !ok || got.ImportAttempts != want {
		t.Fatalf("ImportAttempts = %d, want %d", got.ImportAttempts, want)
	}
	reopened, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	got, ok = reopened.Get(1)
	if !ok || got.ImportAttempts != want {
		t.Fatalf("persisted ImportAttempts = %d, want %d", got.ImportAttempts, want)
	}
}

func TestStoreUpdateCallbackCanReadStore(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	store, err := Open(path, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Put(model.AlbumRecord{AlbumID: 1}); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(1, func(record *model.AlbumRecord) {
		if _, ok := store.Get(1); !ok {
			t.Error("callback could not read the store")
		}
		record.ImportAttempts++
	}); err != nil {
		t.Fatal(err)
	}
	got, ok := store.Get(1)
	if !ok || got.ImportAttempts != 1 {
		t.Fatalf("record = %#v, want one import attempt", got)
	}
}

func testRecord(id int) model.AlbumRecord {
	started := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	completed := started.Add(time.Minute)
	nextRetry := completed.Add(time.Hour)
	return model.AlbumRecord{
		AlbumID:    id,
		ArtistName: "Artist",
		AlbumTitle: "Album",
		State:      model.StateSearching,
		Selected: &model.Candidate{
			ID:         "candidate",
			Username:   "peer",
			Folder:     "folder",
			Files:      []model.FileRef{{Username: "peer", RemotePath: "/music/file.flac", Size: 123}},
			Score:      90,
			Acceptable: true,
			Reasons:    []string{"match"},
			Rejections: []model.Rejection{{Code: "quality", Detail: "detail"}},
		},
		BatchID:     "batch",
		Destination: "/srv/downloads/slskd",
		Attempts: []model.QueryAttempt{{
			Query:            "Artist Album",
			SearchID:         "search",
			RawResults:       2,
			UsableCandidates: 1,
			Rejections:       map[string]int{"quality": 1},
			StartedAt:        started,
			CompletedAt:      completed,
		}},
		NextRetry:      &nextRetry,
		ImportAttempts: 1,
		UpdatedAt:      completed,
	}
}
