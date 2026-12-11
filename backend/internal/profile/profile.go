package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/statefile"
)

type Profile struct {
	DisplayName       string   `json:"displayName"`
	Bio               string   `json:"bio"`
	Contacts          string   `json:"contacts"`
	Interests         []string `json:"interests"`
	Skills            []string `json:"skills"`
	SeekingMentor     bool     `json:"seekingMentor"`
	AvailableToMentor bool     `json:"availableToMentor"`
	Discoverable      bool     `json:"discoverable"`
	ShareBio          bool     `json:"shareBio"`
	ShareContacts     bool     `json:"shareContacts"`
	AllowMessages     bool     `json:"allowMessages"`
}

func (p Profile) Normalize() (Profile, error) {
	p.DisplayName = strings.Join(strings.Fields(p.DisplayName), " ")
	p.Bio = strings.TrimSpace(strings.ReplaceAll(p.Bio, "\r\n", "\n"))
	p.Contacts = strings.TrimSpace(p.Contacts)
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 60 || hasControl(p.DisplayName, false) {
		return Profile{}, errors.New("Укажите имя или псевдоним длиной от 1 до 60 символов.")
	}
	if utf8.RuneCountInString(p.Bio) > 400 || hasControl(p.Bio, true) {
		return Profile{}, errors.New("В поле «О себе» можно указать до 400 символов обычного текста.")
	}
	if utf8.RuneCountInString(p.Contacts) > 200 || hasControl(p.Contacts, false) {
		return Profile{}, errors.New("В поле «Контакты» можно указать до 200 символов в одну строку.")
	}
	var err error
	p.Interests, err = normalizeTags(p.Interests, "Интересы")
	if err != nil {
		return Profile{}, err
	}
	p.Skills, err = normalizeTags(p.Skills, "Навыки")
	if err != nil {
		return Profile{}, err
	}
	if !p.Discoverable {
		p.ShareBio = false
		p.AllowMessages = false
	}
	if !p.Discoverable || p.Contacts == "" {
		p.ShareContacts = false
	}
	return p, nil
}

func normalizeTags(values []string, field string) ([]string, error) {
	tags := make([]string, 0, len(values))
	seen := make(map[string]bool)
	for _, value := range values {
		value = strings.Join(strings.Fields(value), " ")
		key := strings.ToLower(value)
		if value == "" || seen[key] {
			continue
		}
		if len(tags) == 10 || utf8.RuneCountInString(value) > 32 || hasControl(value, false) || strings.Contains(value, ",") {
			return nil, fmt.Errorf("В поле «%s» можно добавить до 10 пунктов по 32 символа. Разделяйте пункты запятыми.", field)
		}
		tags = append(tags, value)
		seen[key] = true
	}
	return tags, nil
}

func hasControl(value string, multiline bool) bool {
	return strings.ContainsFunc(value, func(r rune) bool {
		return unicode.IsControl(r) && !(multiline && (r == '\n' || r == '\t'))
	})
}

type Store struct {
	dir string
}

func OpenStore(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

func (s *Store) path(user int64) string {
	return filepath.Join(s.dir, strconv.FormatInt(user, 10)+".json")
}

func (s *Store) Get(user int64) (*Profile, error) {
	data, err := os.ReadFile(s.path(user))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var p Profile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) Discoverable(exclude int64) (map[int64]Profile, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	profiles := make(map[int64]Profile)
	for _, entry := range entries {
		name, found := strings.CutSuffix(entry.Name(), ".json")
		if !found || !entry.Type().IsRegular() {
			continue
		}
		user, err := strconv.ParseInt(name, 10, 64)
		if err != nil || user <= 0 || user == exclude || strconv.FormatInt(user, 10) != name {
			continue
		}
		p, err := s.Get(user)
		if err != nil {
			return nil, err
		}
		if p != nil && p.Discoverable {
			profiles[user] = *p
		}
	}
	return profiles, nil
}

func (s *Store) Save(user int64, p Profile) error {
	return statefile.WriteJSON(s.path(user), p)
}

func (s *Store) Delete(user int64) error {
	err := os.Remove(s.path(user))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
