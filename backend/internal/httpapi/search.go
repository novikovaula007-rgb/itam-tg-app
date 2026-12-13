package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/recommendation"
)

func (s *server) searchProfiles(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	params := r.URL.Query()
	query, kind := strings.TrimSpace(params.Get("q")), params.Get("kind")
	skills := params["skill"]
	if kind != "" && kind != "people" && kind != "mentors" {
		fail(w, http.StatusBadRequest, "Укажите категорию поиска.")
		return
	}
	for _, skill := range skills {
		skill = strings.TrimSpace(skill)
		if skill == "" || utf8.RuneCountInString(skill) > 32 {
			fail(w, http.StatusBadRequest, "Укажите корректный навык.")
			return
		}
	}
	queryRequired := params.Has("q") || (kind != "people" && len(skills) == 0)
	if size := utf8.RuneCountInString(query); queryRequired && (size < 2 || size > 100) {
		fail(w, http.StatusBadRequest, "Введите от 2 до 100 символов для поиска профиля.")
		return
	}
	candidates := s.searchCandidates(w, user)
	if candidates == nil {
		return
	}
	items := recommendation.SearchProfiles(query, kind, skills, candidates, s.managedMentors()...)
	s.addProfileReferences(items)
	reply(w, http.StatusOK, items)
}

func (s *server) profileSkills(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != "people" && kind != "mentors" {
		fail(w, http.StatusBadRequest, "Укажите категорию поиска.")
		return
	}
	candidates := s.searchCandidates(w, user)
	if candidates != nil {
		reply(w, http.StatusOK, recommendation.ProfileSkills(kind, candidates, s.managedMentors()...))
	}
}

func (s *server) searchCandidates(w http.ResponseWriter, user int64) map[int64]profile.Profile {
	if s.config.Profiles == nil {
		fail(w, http.StatusServiceUnavailable, "Поиск профилей временно недоступен.")
		return nil
	}
	candidates, err := s.config.Profiles.Discoverable(user)
	if err != nil {
		slog.Error("load profiles for search")
		fail(w, http.StatusInternalServerError, "Не удалось найти профили. Попробуйте ещё раз.")
		return nil
	}
	return candidates
}

func (s *server) addProfileReferences(items []recommendation.Person) {
	if refs := s.config.ProfileReferences; refs != nil {
		for i := range items {
			if items[i].OwnerID > 0 {
				items[i].ProfileRef = refs.Seal(items[i].OwnerID)
			}
		}
	}
}
