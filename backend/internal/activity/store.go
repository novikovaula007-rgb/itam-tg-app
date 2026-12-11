package activity

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"itatmisis-bot-extended/backend/internal/statefile"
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

func (s *Store) SharedRegistrations(user int64, registrations []string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, id := range registrations {
		if s.users[user][id].RegisteredAt != nil {
			count++
		}
	}
	return count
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
	if err := statefile.WriteJSON(s.path, s.users); err != nil {
		if previous.RegisteredAt == nil {
			delete(entries, id)
		} else {
			entries[id] = previous
		}
		return previous, err
	}
	return progress, nil
}
