package activity

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"

	"itatmisis-bot-extended/backend/internal/statefile"
)

var (
	ErrRegistrationRequired = errors.New("registration required")
	ErrAlreadyCheckedIn     = errors.New("attendance already confirmed")
)

type Progress struct {
	RegisteredAt *time.Time `json:"registeredAt,omitempty"`
	CheckedInAt  *time.Time `json:"checkedInAt,omitempty"`
}

type RegistrantIdentity struct {
	Name     string `json:"registrantName,omitempty"`
	Username string `json:"registrantUsername,omitempty"`
}

type progressEntry struct {
	Progress
	RegistrantIdentity
	RemindedFor *time.Time `json:"remindedFor,omitempty"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	users map[int64]map[string]progressEntry
}

func OpenStore(path string) (*Store, error) {
	store := &Store{path: path, users: make(map[int64]map[string]progressEntry)}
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
	return s.users[user][id].Progress
}

func (s *Store) Snapshot(user int64) map[string]Progress {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make(map[string]Progress, len(s.users[user]))
	for id, progress := range s.users[user] {
		result[id] = progress.Progress
	}
	return result
}

func (s *Store) RegistrationCounts() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	counts := make(map[string]int)
	for _, entries := range s.users {
		for id, entry := range entries {
			if entry.RegisteredAt != nil {
				counts[id]++
			}
		}
	}
	return counts
}

func (s *Store) Registrants(id string) map[int64]RegistrantIdentity {
	s.mu.Lock()
	defer s.mu.Unlock()
	users := make(map[int64]RegistrantIdentity)
	for user, entries := range s.users {
		if entry := entries[id]; entry.RegisteredAt != nil {
			users[user] = entry.RegistrantIdentity
		}
	}
	return users
}

func (s *Store) ReminderRecipients(id string, startsAt, cutoff time.Time) []int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recipients []int64
	for user, entries := range s.users {
		if user > 0 && entries[id].needsReminder(startsAt, cutoff) {
			recipients = append(recipients, user)
		}
	}
	return recipients
}

func (s *Store) NeedsReminder(user int64, id string, startsAt, cutoff time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.users[user][id].needsReminder(startsAt, cutoff)
}

func (entry progressEntry) needsReminder(startsAt, cutoff time.Time) bool {
	return entry.RegisteredAt != nil && !entry.RegisteredAt.After(cutoff) &&
		entry.CheckedInAt == nil && (entry.RemindedFor == nil || !entry.RemindedFor.Equal(startsAt))
}

func (s *Store) CompleteReminder(user int64, id string, startsAt, cutoff time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries := s.users[user]
	entry := entries[id]
	if !entry.needsReminder(startsAt, cutoff) {
		return nil
	}
	startsAt = startsAt.UTC()
	entry.RemindedFor = &startsAt
	entries[id] = entry
	// Retain the delivery in memory even if disk persistence fails.
	return statefile.WriteJSON(s.path, s.users)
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

func (s *Store) Record(user int64, id string, now time.Time, checkIn bool, identity RegistrantIdentity) (Progress, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := s.users[user]
	previous := entries[id]
	progress := previous
	now = now.UTC()
	if checkIn {
		if progress.RegisteredAt == nil {
			return progress.Progress, ErrRegistrationRequired
		}
		if progress.CheckedInAt != nil {
			return progress.Progress, nil
		}
		progress.CheckedInAt = &now
	} else {
		if progress.RegisteredAt != nil {
			return progress.Progress, nil
		}
		progress.RegisteredAt = &now
		progress.RegistrantIdentity = identity
	}
	if entries == nil {
		entries = make(map[string]progressEntry)
		s.users[user] = entries
	}
	entries[id] = progress
	if err := statefile.WriteJSON(s.path, s.users); err != nil {
		if previous.RegisteredAt == nil {
			delete(entries, id)
		} else {
			entries[id] = previous
		}
		return previous.Progress, err
	}
	return progress.Progress, nil
}

func (s *Store) SyncRegistrantIdentity(user int64, identity RegistrantIdentity) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.users[user]
	var updated map[string]progressEntry
	for id, entry := range current {
		if entry.RegisteredAt == nil {
			continue
		}
		next := entry.RegistrantIdentity
		if next.Name == "" {
			next.Name = identity.Name
		}
		next.Username = identity.Username
		if next == entry.RegistrantIdentity {
			continue
		}
		if updated == nil {
			updated = maps.Clone(current)
		}
		entry.RegistrantIdentity = next
		updated[id] = entry
	}
	if updated == nil {
		return nil
	}
	s.users[user] = updated
	if err := statefile.WriteJSON(s.path, s.users); err != nil {
		s.users[user] = current
		return err
	}
	return nil
}

func (s *Store) CancelRegistration(user int64, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries := s.users[user]
	progress := entries[id]
	if progress.CheckedInAt != nil {
		return ErrAlreadyCheckedIn
	}
	if progress.RegisteredAt == nil {
		return nil
	}
	delete(entries, id)
	if err := statefile.WriteJSON(s.path, s.users); err != nil {
		entries[id] = progress
		return err
	}
	return nil
}
