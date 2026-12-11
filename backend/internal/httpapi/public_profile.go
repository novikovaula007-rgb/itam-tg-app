package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"itatmisis-bot-extended/backend/internal/notification"
	"itatmisis-bot-extended/backend/internal/recommendation"
)

type publicProfile struct {
	DisplayName       string   `json:"displayName"`
	Bio               string   `json:"bio,omitempty"`
	Contacts          string   `json:"contacts,omitempty"`
	Interests         []string `json:"interests"`
	Skills            []string `json:"skills"`
	AvailableToMentor bool     `json:"availableToMentor"`
	CanMessage        bool     `json:"canMessage"`
	Example           bool     `json:"example,omitempty"`
}

var errProfileUnavailable = errors.New("profile unavailable")

func (s *server) findPublicProfile(ref string, viewer int64) (publicProfile, int64, error) {
	if s.config.RecommendationExamples && strings.HasPrefix(ref, "example-") {
		if p, mentor, found := recommendation.ExampleProfile(ref); found {
			return publicProfile{
				DisplayName: p.DisplayName, Interests: p.Interests, Skills: p.Skills, AvailableToMentor: mentor, Example: true,
			}, 0, nil
		}
	}
	refs, store := s.config.ProfileReferences, s.config.Profiles
	if refs == nil || store == nil {
		return publicProfile{}, 0, errProfileUnavailable
	}
	owner, ok := refs.Open(ref)
	if !ok {
		return publicProfile{}, 0, errProfileUnavailable
	}
	p, err := store.Get(owner)
	if err != nil {
		return publicProfile{}, 0, err
	}
	if p == nil || !p.Discoverable {
		return publicProfile{}, 0, errProfileUnavailable
	}
	result := publicProfile{
		DisplayName: p.DisplayName, Interests: append([]string{}, p.Interests...), Skills: append([]string{}, p.Skills...),
		AvailableToMentor: p.AvailableToMentor,
		CanMessage:        owner != viewer && p.AllowMessages && !s.config.Demo && s.config.Inbox != nil,
	}
	if p.ShareBio {
		result.Bio = p.Bio
	}
	if p.ShareContacts {
		result.Contacts = p.Contacts
	}
	return result, owner, nil
}

func (s *server) publicProfile(w http.ResponseWriter, r *http.Request) {
	viewer, err := s.userID(r)
	if err != nil || viewer == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	p, _, err := s.findPublicProfile(r.PathValue("ref"), viewer)
	if err != nil {
		profileLookupError(w, err)
		return
	}
	reply(w, http.StatusOK, p)
}

func (s *server) messageProfile(w http.ResponseWriter, r *http.Request) {
	sender, err := s.requestUser(r)
	if err != nil || sender.ID == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	text, ok := readMessage(w, r)
	if !ok {
		return
	}
	p, owner, err := s.findPublicProfile(r.PathValue("ref"), sender.ID)
	if err != nil {
		profileLookupError(w, err)
		return
	}
	if !p.CanMessage {
		fail(w, http.StatusForbidden, "Этот профиль не принимает сообщения.")
		return
	}
	s.deliverMessage(w, r, sender, owner, notification.Message{Text: text}, true)
}

func profileLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, errProfileUnavailable) {
		fail(w, http.StatusNotFound, "Профиль закрыт или недоступен.")
		return
	}
	slog.Error("load public profile failed")
	fail(w, http.StatusInternalServerError, "Не удалось загрузить профиль. Попробуйте ещё раз.")
}
