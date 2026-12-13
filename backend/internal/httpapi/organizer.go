package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"itatmisis-bot-extended/backend/internal/activity"
)

type organizerResponse struct {
	activity.OrganizerSettings
	CanEdit bool `json:"canEdit"`
}

func (s *server) organizerSettings(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 && r.Method == http.MethodPut {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	item, found := s.currentCatalog().Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "Активность не найдена.")
		return
	}
	canEdit := user > 0 && user == item.OrganizerTelegramID
	store := s.config.Organizers
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Настройки организатора временно недоступны.")
		return
	}
	var settings activity.OrganizerSettings
	if r.Method == http.MethodPut {
		if !canEdit {
			fail(w, http.StatusForbidden, "Настройки связи может изменить организатор этой активности.")
			return
		}
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if mediaType != "application/json" || decoder.Decode(&settings) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(w, http.StatusBadRequest, "Передайте настройки связи в формате JSON.")
			return
		}
		if settings.Mode == activity.OrganizerMessages {
			fail(w, http.StatusUnprocessableEntity, "Выберите показ контактов или отключите связь.")
			return
		}
		settings, err = settings.Normalize()
		if err != nil {
			fail(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
		err = store.Save(item, settings)
	} else {
		settings, err = store.Get(item)
	}
	if err != nil {
		slog.Error("organizer settings operation failed", "method", r.Method)
		fail(w, http.StatusInternalServerError, "Не удалось обработать настройки организатора. Попробуйте ещё раз.")
		return
	}
	if settings.Mode == activity.OrganizerMessages {
		settings = activity.OrganizerSettings{Mode: activity.OrganizerOff}
	}
	reply(w, http.StatusOK, organizerResponse{
		OrganizerSettings: settings, CanEdit: canEdit,
	})
}
