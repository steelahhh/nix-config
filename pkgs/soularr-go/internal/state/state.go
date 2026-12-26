package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"soularr-go/internal/model"
)

var ErrNotFound = errors.New("record not found")

type Store struct {
	mu       sync.Mutex
	path     string
	records  map[int]model.AlbumRecord
	revision uint64
}

func Open(path string, logger *slog.Logger) (*Store, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if path == "" {
		return nil, errors.New("state path is required")
	}
	store := &Store{path: path, records: make(map[int]model.AlbumRecord)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	var records []model.AlbumRecord
	if err := json.Unmarshal(data, &records); err != nil {
		quarantine, quarantineErr := quarantineFile(path)
		if quarantineErr != nil {
			return nil, fmt.Errorf("decode state: %w (quarantine failed: %v)", err, quarantineErr)
		}
		logger.Warn("state file was unreadable; quarantined it and starting empty", "path", path, "quarantined", quarantine, "error", err)
		return store, nil
	}
	for _, record := range records {
		store.records[record.AlbumID] = cloneRecord(record)
	}
	return store, nil
}

func (s *Store) Get(id int) (model.AlbumRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[id]
	if !ok {
		return model.AlbumRecord{}, false
	}
	return cloneRecord(record), true
}

func (s *Store) Snapshot() []model.AlbumRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.snapshotLocked()
}

func (s *Store) Put(record model.AlbumRecord) error {
	stored := cloneRecord(record)
	s.mu.Lock()
	defer s.mu.Unlock()
	previous, exists := s.records[record.AlbumID]
	s.records[record.AlbumID] = stored
	committed, err := s.persistLocked()
	if err != nil {
		if !committed {
			if exists {
				s.records[record.AlbumID] = previous
			} else {
				delete(s.records, record.AlbumID)
			}
			return err
		}
		s.revision++
		return err
	}
	s.revision++
	return nil
}

// Update applies fn with optimistic retry; fn must be side-effect-free and must not call Update recursively.
func (s *Store) Update(id int, fn func(*model.AlbumRecord)) error {
	if fn == nil {
		return errors.New("update function is required")
	}
	for {
		s.mu.Lock()
		current, ok := s.records[id]
		if !ok {
			s.mu.Unlock()
			return ErrNotFound
		}
		revision := s.revision
		updated := cloneRecord(current)
		s.mu.Unlock()
		fn(&updated)
		if updated.AlbumID != id {
			return fmt.Errorf("album ID cannot change during update")
		}
		stored := cloneRecord(updated)
		s.mu.Lock()
		if s.revision != revision {
			s.mu.Unlock()
			continue
		}
		previous, exists := s.records[id]
		if !exists {
			s.mu.Unlock()
			return ErrNotFound
		}
		s.records[id] = stored
		committed, err := s.persistLocked()
		if err != nil {
			if !committed {
				s.records[id] = previous
				s.mu.Unlock()
				return err
			}
			s.revision++
			s.mu.Unlock()
			return err
		}
		s.revision++
		s.mu.Unlock()
		return nil
	}
}

func (s *Store) snapshotLocked() []model.AlbumRecord {
	records := make([]model.AlbumRecord, 0, len(s.records))
	for _, record := range s.records {
		records = append(records, cloneRecord(record))
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].AlbumID < records[j].AlbumID
	})
	return records
}

func (s *Store) persistLocked() (bool, error) {
	data, err := json.Marshal(s.snapshotLocked())
	if err != nil {
		return false, err
	}
	data = append(data, '\n')
	return writeFileAtomic(s.path, data)
}

func writeFileAtomic(path string, data []byte) (bool, error) {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return false, err
	}
	temporary, err := os.CreateTemp(directory, "."+filepath.Base(path)+".tmp-")
	if err != nil {
		return false, err
	}
	name := temporary.Name()
	renamed := false
	defer func() {
		_ = temporary.Close()
		if !renamed {
			_ = os.Remove(name)
		}
	}()
	if _, err := temporary.Write(data); err != nil {
		return false, err
	}
	if err := temporary.Sync(); err != nil {
		return false, err
	}
	if err := temporary.Close(); err != nil {
		return false, err
	}
	if err := os.Rename(name, path); err != nil {
		return false, err
	}
	renamed = true
	if err := syncDirectory(directory); err != nil {
		return true, err
	}
	return true, nil
}

func quarantineFile(path string) (string, error) {
	placeholder, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".corrupt-")
	if err != nil {
		return "", err
	}
	name := placeholder.Name()
	if err := placeholder.Close(); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	if err := os.Rename(path, name); err != nil {
		_ = os.Remove(name)
		return "", err
	}
	if err := syncDirectory(filepath.Dir(path)); err != nil {
		return "", err
	}
	return name, nil
}

func syncDirectory(path string) error {
	directory, err := os.Open(path)
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}

func cloneRecord(record model.AlbumRecord) model.AlbumRecord {
	cloned := record
	if record.NextRetry != nil {
		nextRetry := *record.NextRetry
		cloned.NextRetry = &nextRetry
	}
	cloned.BatchIDs = cloneSlice(record.BatchIDs)
	cloned.ExcludedUsers = cloneSlice(record.ExcludedUsers)
	if record.Selected != nil {
		selected := *record.Selected
		selected.Files = cloneSlice(record.Selected.Files)
		selected.Reasons = cloneSlice(record.Selected.Reasons)
		selected.Rejections = cloneSlice(record.Selected.Rejections)
		cloned.Selected = &selected
	}
	if record.Attempts != nil {
		cloned.Attempts = cloneSlice(record.Attempts)
		for i := range cloned.Attempts {
			if record.Attempts[i].Rejections != nil {
				rejections := make(map[string]int, len(record.Attempts[i].Rejections))
				for reason, count := range record.Attempts[i].Rejections {
					rejections[reason] = count
				}
				cloned.Attempts[i].Rejections = rejections
			}
		}
	}
	return cloned
}

func cloneSlice[T any](values []T) []T {
	if values == nil {
		return nil
	}
	cloned := make([]T, len(values))
	copy(cloned, values)
	return cloned
}
