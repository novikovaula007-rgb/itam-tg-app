package httpapi

import (
	"log/slog"
	"net/http"

	"itatmisis-bot-extended/backend/internal/recommendation"
)

type suggestedActivity struct {
	listing
	Reason string `json:"reason"`
}

func (s *server) recommendations(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	feed := r.PathValue("feed")
	if feed != "events" && feed != "courses" && feed != "mentors" && feed != "people" {
		fail(w, http.StatusNotFound, "Лента не найдена.")
		return
	}
	profiles := s.config.Profiles
	if profiles == nil {
		fail(w, http.StatusServiceUnavailable, "Рекомендации временно недоступны.")
		return
	}
	viewer, err := profiles.Get(user)
	if err != nil {
		slog.Error("load viewer profile for recommendations")
		fail(w, http.StatusInternalServerError, "Не удалось загрузить рекомендации. Попробуйте ещё раз.")
		return
	}
	progress := s.store.Snapshot(user)
	if feed == "people" || feed == "mentors" {
		candidates, err := profiles.Discoverable(user)
		if err != nil {
			slog.Error("load discoverable profiles for recommendations")
			fail(w, http.StatusInternalServerError, "Не удалось загрузить рекомендации. Попробуйте ещё раз.")
			return
		}
		mentors := feed == "mentors"
		items := recommendation.People(candidates, viewer, progress, s.store, mentors)
		s.addProfileReferences(items)
		if s.config.RecommendationExamples {
			items = recommendation.WithExamples(items, s.catalog, progress, mentors)
		}
		reply(w, http.StatusOK, items)
		return
	}
	kind := "event"
	if feed == "courses" {
		kind = "course"
	}
	now := s.now()
	items := recommendation.Activities(s.catalog, viewer, progress, kind, now)
	result := make([]suggestedActivity, 0, len(items))
	for _, item := range items {
		result = append(result, suggestedActivity{
			listing: listing{
				Activity: item.Item, Progress: progress[item.Item.ID],
				RegistrationOpen: s.registrationOpen(item.Item, now), CheckInOpen: s.checkInOpen(item.Item, now),
			},
			Reason: item.Reason,
		})
	}
	reply(w, http.StatusOK, result)
}
