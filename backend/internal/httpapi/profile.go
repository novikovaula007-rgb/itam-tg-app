package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"unicode"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
)

const currentWelcomeVersion = 2

type profileDetails struct {
	DisplayName       string   `json:"displayName"`
	FullName          string   `json:"fullName,omitempty"`
	StudyGroup        string   `json:"studyGroup,omitempty"`
	About             string   `json:"about,omitempty"`
	Interests         []string `json:"interests"`
	Skills            []string `json:"skills"`
	SeekingMentor     bool     `json:"seekingMentor"`
	AvailableToMentor bool     `json:"availableToMentor"`
	Discoverable      bool     `json:"discoverable"`
}

type profileResponse struct {
	Profile         *profileDetails `json:"profile"`
	NeedsOnboarding bool            `json:"needsOnboarding,omitempty"`
}

func ownProfileDetails(p *profile.Profile) *profileDetails {
	if p == nil {
		return nil
	}
	return &profileDetails{
		DisplayName: p.DisplayName, FullName: p.FullName, StudyGroup: p.StudyGroup, About: p.About,
		Interests: append([]string{}, p.Interests...), Skills: append([]string{}, p.Skills...),
		SeekingMentor: p.SeekingMentor, AvailableToMentor: p.AvailableToMentor, Discoverable: p.Discoverable,
	}
}

func (s *server) ownProfile(w http.ResponseWriter, r *http.Request) {
	user, err := s.requestUser(r)
	if err != nil || user.ID == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	store := s.config.Profiles
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Профиль временно недоступен.")
		return
	}
	var response profileResponse
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		var p *profile.Profile
		p, err = store.Get(user.ID)
		response.Profile = ownProfileDetails(p)
	case http.MethodPut:
		var payload struct {
			profile.Profile
			Discoverable *bool   `json:"discoverable"`
			FullName     *string `json:"fullName"`
			About        *string `json:"about"`
		}
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if mediaType != "application/json" || decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(w, http.StatusBadRequest, "Передайте данные профиля в формате JSON.")
			return
		}
		var validationErr error
		p, err := store.Update(user.ID, func(existing *profile.Profile) (profile.Profile, error) {
			draft := payload.Profile
			draft.WelcomeConfirmed = existing != nil && existing.WelcomeConfirmed
			draft.WelcomeVersion = 0
			draft.MentoringDisabled = existing != nil && existing.MentoringDisabled
			if draft.MentoringDisabled {
				draft.AvailableToMentor = false
			}
			draft.Bio, draft.Contacts = "", ""
			draft.ShareBio = false
			if existing != nil {
				draft.FullName, draft.About = existing.FullName, existing.About
				draft.WelcomeVersion = existing.WelcomeVersion
			}
			if payload.FullName != nil {
				draft.FullName = *payload.FullName
			}
			if payload.About != nil {
				draft.About = *payload.About
			}
			if payload.Discoverable != nil {
				draft.Discoverable = *payload.Discoverable
			} else if existing != nil {
				draft.Discoverable = existing.Discoverable
				draft.ShareTelegramUsername = existing.ShareTelegramUsername
			}
			normalized, issue := draft.Normalize()
			if issue != nil {
				validationErr = issue
				return profile.Profile{}, issue
			}
			normalized.ShareTelegramUsername = normalized.Discoverable && draft.ShareTelegramUsername && user.Username != ""
			normalized.SetTelegramIdentity(user.Username, user.PhotoURL)
			return normalized, nil
		})
		if validationErr != nil {
			fail(w, http.StatusUnprocessableEntity, validationErr.Error())
			return
		}
		if err != nil {
			profileStorageError(w, r.Method, err)
			return
		}
		response.Profile = ownProfileDetails(&p)
	case http.MethodPatch:
		err = store.SyncTelegram(user.ID, user.Username, user.PhotoURL)
		if err == nil && !s.config.Demo && s.store != nil {
			err = s.store.SyncRegistrantIdentity(user.ID, activity.RegistrantIdentity{
				Name: user.DisplayName(), Username: user.Username,
			})
		}
		if err == nil && !s.config.Demo {
			var p *profile.Profile
			p, err = store.Get(user.ID)
			response.Profile = ownProfileDetails(p)
			response.NeedsOnboarding = p == nil || p.WelcomeVersion < currentWelcomeVersion
		}
	case http.MethodDelete:
		err = store.Delete(user.ID)
	}
	if err != nil {
		profileStorageError(w, r.Method, err)
		return
	}
	reply(w, http.StatusOK, response)
}

func (s *server) profileVisibility(w http.ResponseWriter, r *http.Request) {
	user, err := s.requestUser(r)
	if err != nil || user.ID == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	store := s.config.Profiles
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Профиль временно недоступен.")
		return
	}
	var payload struct {
		Discoverable   *bool `json:"discoverable"`
		ConfirmWelcome bool  `json:"confirmWelcome"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF || payload.Discoverable == nil {
		fail(w, http.StatusBadRequest, "Укажите видимость профиля.")
		return
	}
	p, err := store.Update(user.ID, func(existing *profile.Profile) (profile.Profile, error) {
		var p profile.Profile
		if existing != nil {
			p = *existing
		} else {
			name := strings.Map(func(r rune) rune {
				if unicode.IsControl(r) {
					return -1
				}
				return r
			}, user.DisplayName())
			chars := []rune(strings.TrimSpace(name))
			p.DisplayName = strings.TrimSpace(string(chars[:min(len(chars), 60)]))
			if p.DisplayName == "" {
				p.DisplayName = "Участник ITAM"
			}
			p.Interests = []string{}
			p.Skills = []string{}
		}
		p.Discoverable = *payload.Discoverable
		if payload.ConfirmWelcome {
			p.WelcomeConfirmed = true
			p.WelcomeVersion = currentWelcomeVersion
		}
		if !p.Discoverable {
			p.ShareBio, p.ShareContacts, p.ShareGitHub, p.ShareTelegramUsername = false, false, false, false
		}
		p.SetTelegramIdentity(user.Username, user.PhotoURL)
		return p, nil
	})
	if err != nil {
		profileStorageError(w, r.Method, err)
		return
	}
	reply(w, http.StatusOK, profileResponse{Profile: ownProfileDetails(&p)})
}

func profileStorageError(w http.ResponseWriter, method string, err error) {
	slog.Error("profile storage operation failed", "method", method, "error", err)
	fail(w, http.StatusInternalServerError, "Не удалось обработать профиль. Попробуйте ещё раз.")
}
