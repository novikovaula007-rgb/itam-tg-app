package notification

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"itatmisis-bot-extended/backend/internal/statefile"
)

const inboxLimit = 100

type Message struct {
	ID            string     `json:"id"`
	SenderName    string     `json:"senderName"`
	Text          string     `json:"text"`
	ReplyRef      string     `json:"replyRef,omitempty"`
	ActivityID    string     `json:"activityId,omitempty"`
	ActivityTitle string     `json:"activityTitle,omitempty"`
	CreatedAt     time.Time  `json:"createdAt"`
	ReadAt        *time.Time `json:"readAt,omitempty"`
}

type Inbox struct {
	Items  []Message `json:"items"`
	Unread int       `json:"unread"`
}

type Store struct {
	dir string
	mu  sync.Mutex
}

var ErrNotFound = errors.New("notification not found")

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func (s *Store) path(user int64) string {
	return filepath.Join(s.dir, strconv.FormatInt(user, 10)+".json")
}

func (s *Store) read(user int64) ([]Message, error) {
	data, err := os.ReadFile(s.path(user))
	if errors.Is(err, os.ErrNotExist) {
		return []Message{}, nil
	}
	if err != nil {
		return nil, err
	}
	items := []Message{}
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	if items == nil {
		return nil, errors.New("invalid notification file")
	}
	return items, nil
}

func (s *Store) List(user int64) (Inbox, error) {
	items, err := s.read(user)
	if err != nil {
		return Inbox{}, err
	}
	return inbox(items), nil
}

func (s *Store) Add(user int64, message Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	items, err := s.read(user)
	if err != nil {
		return err
	}
	message.ID = rand.Text()
	message.CreatedAt = message.CreatedAt.UTC()
	items = append([]Message{message}, items...)
	return statefile.WriteJSON(s.path(user), items[:min(len(items), inboxLimit)])
}

func (s *Store) MarkRead(user int64, id string, now time.Time) (Inbox, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	items, err := s.read(user)
	if err != nil {
		return Inbox{}, err
	}
	for i := range items {
		if items[i].ID != id {
			continue
		}
		if items[i].ReadAt == nil {
			readAt := now.UTC()
			items[i].ReadAt = &readAt
			if err := statefile.WriteJSON(s.path(user), items); err != nil {
				return Inbox{}, err
			}
		}
		return inbox(items), nil
	}
	return Inbox{}, ErrNotFound
}

func inbox(items []Message) Inbox {
	result := Inbox{Items: items}
	for _, item := range items {
		if item.ReadAt == nil {
			result.Unread++
		}
	}
	return result
}
