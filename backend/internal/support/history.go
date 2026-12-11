package support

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

const historyLimit = 10

type Turn struct {
	ID        string    `json:"id"`
	Question  string    `json:"question"`
	Answer    Answer    `json:"answer"`
	CreatedAt time.Time `json:"createdAt"`
}

type History struct {
	dir string
	mu  sync.Mutex
}

func OpenHistory(dir string) (*History, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &History{dir: dir}, nil
}

func (h *History) path(user int64) string {
	return filepath.Join(h.dir, strconv.FormatInt(user, 10)+".json")
}

func (h *History) List(user int64) ([]Turn, error) {
	data, err := os.ReadFile(h.path(user))
	if errors.Is(err, os.ErrNotExist) {
		return []Turn{}, nil
	}
	if err != nil {
		return nil, err
	}
	var turns []Turn
	if err := json.Unmarshal(data, &turns); err != nil {
		return nil, err
	}
	if turns == nil {
		return nil, errors.New("invalid support history file")
	}
	return turns[max(0, len(turns)-historyLimit):], nil
}

func (h *History) Add(user int64, question string, answer Answer, now time.Time) ([]Turn, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	turns, err := h.List(user)
	if err != nil {
		return nil, err
	}
	turns = append(turns, Turn{ID: rand.Text(), Question: question, Answer: answer, CreatedAt: now.UTC()})
	turns = turns[max(0, len(turns)-historyLimit):]
	if err := statefile.WriteJSON(h.path(user), turns); err != nil {
		return nil, err
	}
	return turns, nil
}
