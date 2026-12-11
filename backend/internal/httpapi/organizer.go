package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/notification"
)

type organizerResponse struct {
	activity.OrganizerSettings
	CanEdit    bool `json:"canEdit"`
	CanMessage bool `json:"canMessage"`
}

func (s *server) organizerSettings(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 && r.Method == http.MethodPut {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	item, found := s.catalog.Get(r.PathValue("id"))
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
	reply(w, http.StatusOK, organizerResponse{
		OrganizerSettings: settings, CanEdit: canEdit,
		CanMessage: user > 0 && !canEdit && settings.Mode == activity.OrganizerMessages && s.config.Inbox != nil,
	})
}

func (s *server) messageOrganizer(w http.ResponseWriter, r *http.Request) {
	sender, err := s.requestUser(r)
	if err != nil || sender.ID == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	item, found := s.catalog.Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "Активность не найдена.")
		return
	}
	if s.config.Organizers == nil {
		fail(w, http.StatusServiceUnavailable, "Связь с организатором временно недоступна.")
		return
	}
	text, ok := readMessage(w, r)
	if !ok {
		return
	}
	settings, err := s.config.Organizers.Get(item)
	if err != nil {
		slog.Error("load organizer message preferences failed")
		fail(w, http.StatusInternalServerError, "Не удалось загрузить настройки организатора.")
		return
	}
	if item.OrganizerTelegramID == sender.ID || settings.Mode != activity.OrganizerMessages {
		fail(w, http.StatusForbidden, "Организатор этой активности сейчас не принимает сообщения.")
		return
	}
	s.deliverMessage(w, r, sender, item.OrganizerTelegramID, notification.Message{
		Text: text, ActivityID: item.ID, ActivityTitle: item.Title,
	}, false)
}
