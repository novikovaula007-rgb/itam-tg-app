package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"itatmisis-bot-extended/backend/internal/recommendation"
)

type publicProfile struct {
	CanApply          bool `json:"canApply,omitempty"`
	MentorRequestSent bool `json:"mentorRequestSent,omitempty"`

	PhotoURL          string   `json:"photoUrl,omitempty"`
	TelegramUsername  string   `json:"telegramUsername,omitempty"`
	DisplayName       string   `json:"displayName"`
	StudyGroup        string   `json:"studyGroup,omitempty"`
	About             string   `json:"about,omitempty"`
	MentorBio         string   `json:"mentorBio,omitempty"`
	Interests         []string `json:"interests"`
	Skills            []string `json:"skills"`
	AvailableToMentor bool     `json:"availableToMentor"`
}

var errProfileUnavailable = errors.New("profile unavailable")

func (s *server) findPublicProfile(ref string) (publicProfile, int64, error) {
	if store := s.config.AdminStore; store != nil {
		store.mu.RLock()
		card, found := store.data.Mentors[ref]
		store.mu.RUnlock()
		if found {
			return publicProfile{
				DisplayName: card.DisplayName, MentorBio: card.Bio, Skills: card.Skills, Interests: card.Interests,
				AvailableToMentor: true, PhotoURL: card.PhotoURL,
			}, 0, nil
		}
	} else {
		for _, mentor := range recommendation.ListedMentors() {
			if mentor.ProfileRef == ref {
				return publicProfile{
					DisplayName: mentor.DisplayName, Skills: mentor.Skills, Interests: mentor.Interests,
					AvailableToMentor: mentor.AvailableToMentor, PhotoURL: mentor.PhotoURL,
				}, 0, nil
			}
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
		DisplayName: p.DisplayName, StudyGroup: p.StudyGroup, About: p.About, Interests: append([]string{}, p.Interests...), Skills: append([]string{}, p.Skills...),
		AvailableToMentor: p.AvailableToMentor, PhotoURL: p.PhotoURL,
	}
	if !p.AvailableToMentor && (p.WelcomeConfirmed || p.ShareContacts) {
		result.TelegramUsername = p.TelegramUsername
	}
	return result, owner, nil
}

func (s *server) publicProfile(w http.ResponseWriter, r *http.Request) {
	viewer, err := s.userID(r)
	if err != nil || viewer == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	ref := r.PathValue("ref")
	p, owner, err := s.findPublicProfile(ref)
	if err != nil {
		profileLookupError(w, err)
		return
	}
	if p.AvailableToMentor && owner != viewer && s.config.MentorRequests != nil {
		p.CanApply = true
		p.MentorRequestSent = s.config.MentorRequests.has(viewer, mentorRecipient(ref, owner))
	}
	reply(w, http.StatusOK, p)
}

func profileLookupError(w http.ResponseWriter, err error) {
	if errors.Is(err, errProfileUnavailable) {
		fail(w, http.StatusNotFound, "Профиль закрыт или недоступен.")
		return
	}
	slog.Error("load public profile failed")
	fail(w, http.StatusInternalServerError, "Не удалось загрузить профиль. Попробуйте ещё раз.")
}
