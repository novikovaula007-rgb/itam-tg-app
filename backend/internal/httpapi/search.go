package httpapi

import (
	"log/slog"
	"net/http"
	"strings"
	"unicode/utf8"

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
	if kind != "" && kind != "people" && kind != "mentors" {
		fail(w, http.StatusBadRequest, "Укажите категорию поиска.")
		return
	}
	if size := utf8.RuneCountInString(query); size < 2 || size > 100 {
		fail(w, http.StatusBadRequest, "Введите от 2 до 100 символов для поиска профиля.")
		return
	}
	if s.config.Profiles == nil {
		fail(w, http.StatusServiceUnavailable, "Поиск профилей временно недоступен.")
		return
	}
	candidates, err := s.config.Profiles.Discoverable(user)
	if err != nil {
		slog.Error("load profiles for search")
		fail(w, http.StatusInternalServerError, "Не удалось найти профили. Попробуйте ещё раз.")
		return
	}
	items := recommendation.SearchProfiles(query, candidates, kind == "mentors", s.config.RecommendationExamples)
	s.addProfileReferences(items)
	reply(w, http.StatusOK, items)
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
