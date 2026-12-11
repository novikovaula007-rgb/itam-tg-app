package activity

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/statefile"
)

const (
	OrganizerOff      = "off"
	OrganizerContacts = "contacts"
	OrganizerMessages = "messages"
)

type OrganizerSettings struct {
	Mode     string `json:"mode"`
	Contacts string `json:"contacts,omitempty"`
}

func (s OrganizerSettings) Normalize() (OrganizerSettings, error) {
	switch s.Mode {
	case OrganizerOff, OrganizerMessages:
		s.Contacts = ""
	case OrganizerContacts:
		s.Contacts = strings.TrimSpace(strings.ReplaceAll(s.Contacts, "\r\n", "\n"))
		if s.Contacts == "" || utf8.RuneCountInString(s.Contacts) > 200 || strings.ContainsFunc(s.Contacts, func(r rune) bool {
			return unicode.IsControl(r) && r != '\n' && r != '\t'
		}) {
			return OrganizerSettings{}, errors.New("Укажите контакты длиной от 1 до 200 символов.")
		}
	default:
		return OrganizerSettings{}, errors.New("Выберите способ связи с организатором.")
	}
	return s, nil
}

type organizerRecord struct {
	OwnerID int64 `json:"ownerId"`
	OrganizerSettings
}

type OrganizerStore struct {
	dir string
}

func OpenOrganizerStore(dir string) (*OrganizerStore, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	return &OrganizerStore{dir: dir}, nil
}

func (s *OrganizerStore) Get(item Activity) (OrganizerSettings, error) {
	off := OrganizerSettings{Mode: OrganizerOff}
	if item.OrganizerTelegramID == 0 {
		return off, nil
	}
	data, err := os.ReadFile(filepath.Join(s.dir, item.ID+".json"))
	if errors.Is(err, os.ErrNotExist) {
		return off, nil
	}
	if err != nil {
		return OrganizerSettings{}, err
	}
	var record organizerRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return OrganizerSettings{}, err
	}
	if record.OwnerID != item.OrganizerTelegramID {
		return off, nil
	}
	return record.OrganizerSettings.Normalize()
}

func (s *OrganizerStore) Save(item Activity, settings OrganizerSettings) error {
	return statefile.WriteJSON(filepath.Join(s.dir, item.ID+".json"), organizerRecord{
		OwnerID: item.OrganizerTelegramID, OrganizerSettings: settings,
	})
}
