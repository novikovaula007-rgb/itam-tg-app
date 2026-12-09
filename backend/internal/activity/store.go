package activity

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var ErrRegistrationRequired = errors.New("registration required")

type Progress struct {
	RegisteredAt *time.Time `json:"registeredAt,omitempty"`
	CheckedInAt  *time.Time `json:"checkedInAt,omitempty"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	users map[int64]map[string]Progress
}

func OpenStore(path string) (*Store, error) {
	store := &Store{path: path, users: make(map[int64]map[string]Progress)}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, os.MkdirAll(filepath.Dir(path), 0700)
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &store.users); err != nil {
		return nil, err
	}
	if store.users == nil {
		return nil, errors.New("invalid progress file")
	}
	return store, nil
}

func (s *Store) Get(user int64, id string) Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.users[user][id]
}

func (s *Store) Snapshot(user int64) map[string]Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make(map[string]Progress, len(s.users[user]))
	for id, progress := range s.users[user] {
		result[id] = progress
	}
	return result
}

func (s *Store) Record(user int64, id string, now time.Time, checkIn bool) (Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := s.users[user]
	previous := entries[id]
	progress := previous
	now = now.UTC()
	if checkIn {
		if progress.RegisteredAt == nil {
			return progress, ErrRegistrationRequired
		}
		if progress.CheckedInAt != nil {
			return progress, nil
		}
		progress.CheckedInAt = &now
	} else {
		if progress.RegisteredAt != nil {
			return progress, nil
		}
		progress.RegisteredAt = &now
	}
	if entries == nil {
		entries = make(map[string]Progress)
		s.users[user] = entries
	}
	entries[id] = progress
	if err := s.save(); err != nil {
		if previous.RegisteredAt == nil {
			delete(entries, id)
		} else {
			entries[id] = previous
		}
		return previous, err
	}
	return progress, nil
}

// Replace the previous snapshot only after the new file is fully written.
func (s *Store) save() error {
	file, err := os.CreateTemp(filepath.Dir(s.path), ".progress-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := json.NewEncoder(file).Encode(s.users); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), s.path)
}
