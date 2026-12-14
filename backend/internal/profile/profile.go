package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/statefile"
)

var githubProfile = regexp.MustCompile(`(?i)^https://github\.com/([a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?)/?$`)

type Profile struct {
	MentoringDisabled     bool     `json:"mentoringDisabled,omitempty"`
	WelcomeConfirmed      bool     `json:"welcomeConfirmed,omitempty"`
	WelcomeVersion        int      `json:"welcomeVersion,omitempty"`
	PhotoURL              string   `json:"photoUrl,omitempty"`
	TelegramUsername      string   `json:"telegramUsername,omitempty"`
	ShareTelegramUsername bool     `json:"shareTelegramUsername,omitempty"`
	DisplayName           string   `json:"displayName"`
	FullName              string   `json:"fullName,omitempty"`
	StudyGroup            string   `json:"studyGroup,omitempty"`
	About                 string   `json:"about,omitempty"`
	Bio                   string   `json:"bio"`
	GitHubURL             string   `json:"githubUrl,omitempty"`
	ShareGitHub           bool     `json:"shareGitHub,omitempty"`
	Contacts              string   `json:"contacts"`
	Interests             []string `json:"interests"`
	Skills                []string `json:"skills"`
	SeekingMentor         bool     `json:"seekingMentor"`
	AvailableToMentor     bool     `json:"availableToMentor"`
	Discoverable          bool     `json:"discoverable"`
	ShareBio              bool     `json:"shareBio"`
	ShareContacts         bool     `json:"shareContacts"`
}

func (p Profile) Normalize() (Profile, error) {
	p.DisplayName = strings.Join(strings.Fields(p.DisplayName), " ")
	p.FullName = strings.TrimSpace(p.FullName)
	p.About = strings.TrimSpace(strings.ReplaceAll(p.About, "\r\n", "\n"))
	p.Bio = strings.TrimSpace(strings.ReplaceAll(p.Bio, "\r\n", "\n"))
	p.Contacts = strings.TrimSpace(p.Contacts)
	p.StudyGroup = strings.TrimSpace(p.StudyGroup)
	if p.DisplayName == "" || utf8.RuneCountInString(p.DisplayName) > 60 || hasControl(p.DisplayName, false) {
		return Profile{}, errors.New("Укажите имя или псевдоним длиной от 1 до 60 символов.")
	}
	if utf8.RuneCountInString(p.StudyGroup) > 40 || hasControl(p.StudyGroup, false) {
		return Profile{}, errors.New("Укажите учебную группу длиной до 40 символов в одну строку.")
	}
	if utf8.RuneCountInString(p.FullName) > 120 || hasControl(p.FullName, false) {
		return Profile{}, errors.New("Укажите ФИО длиной до 120 символов в одну строку.")
	}
	p.FullName = strings.Join(strings.Fields(p.FullName), " ")
	if utf8.RuneCountInString(p.About) > 400 || hasControl(p.About, true) {
		return Profile{}, errors.New("В поле «Коротко о себе» можно указать до 400 символов.")
	}
	if utf8.RuneCountInString(p.Bio) > 400 || hasControl(p.Bio, true) {
		return Profile{}, errors.New("В поле «О себе» можно указать до 400 символов обычного текста.")
	}
	if utf8.RuneCountInString(p.Contacts) > 200 || hasControl(p.Contacts, false) {
		return Profile{}, errors.New("В поле «Контакты» можно указать до 200 символов в одну строку.")
	}
	p.GitHubURL = strings.TrimSpace(p.GitHubURL)
	if p.GitHubURL != "" {
		match := githubProfile.FindStringSubmatch(p.GitHubURL)
		if match == nil {
			return Profile{}, errors.New("Укажите ссылку на профиль GitHub в формате https://github.com/username.")
		}
		p.GitHubURL = "https://github.com/" + match[1]
	}
	p.ShareGitHub = p.Discoverable && p.GitHubURL != "" && p.ShareGitHub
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
		p.ShareContacts = false
	}
	return p, nil
}

// SetTelegramIdentity applies the profile's sharing settings to Telegram-signed data.
func (p *Profile) SetTelegramIdentity(username, photoURL string) {
	p.TelegramUsername, p.PhotoURL = "", ""
	if !p.Discoverable {
		return
	}
	p.PhotoURL = photoURL
	if p.WelcomeConfirmed || p.ShareContacts || p.ShareTelegramUsername {
		p.TelegramUsername = username
	}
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
	mu  sync.Mutex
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
	s.mu.Lock()
	defer s.mu.Unlock()
	return statefile.WriteJSON(s.path(user), p)
}

func (s *Store) Update(user int64, change func(*Profile) (Profile, error)) (Profile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.Get(user)
	if err != nil {
		return Profile{}, err
	}
	p, err := change(current)
	if err != nil {
		return Profile{}, err
	}
	return p, statefile.WriteJSON(s.path(user), p)
}

func (s *Store) SyncTelegram(user int64, username, photoURL string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.Get(user)
	if err != nil || p == nil {
		return err
	}
	previousPhoto, previousUsername := p.PhotoURL, p.TelegramUsername
	p.SetTelegramIdentity(username, photoURL)
	if p.PhotoURL == previousPhoto && p.TelegramUsername == previousUsername {
		return nil
	}
	return statefile.WriteJSON(s.path(user), p)
}

func (s *Store) Delete(user int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	err := os.Remove(s.path(user))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
