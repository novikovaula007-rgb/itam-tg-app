package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"itatmisis-bot-extended/backend/internal/notification"
)

func (s *server) notifications(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	store := s.config.Inbox
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Уведомления временно недоступны.")
		return
	}
	var inbox notification.Inbox
	if r.Method == http.MethodPut {
		inbox, err = store.MarkRead(user, r.PathValue("id"), s.now())
	} else {
		inbox, err = store.List(user)
	}
	if errors.Is(err, notification.ErrNotFound) {
		fail(w, http.StatusNotFound, "Уведомление не найдено.")
		return
	}
	if err != nil {
		slog.Error("load or update notifications failed", "method", r.Method)
		fail(w, http.StatusInternalServerError, "Не удалось обработать уведомления.")
		return
	}
	if r.Method != http.MethodPut && r.URL.Query().Get("summary") == "1" {
		reply(w, http.StatusOK, map[string]int{"unread": inbox.Unread})
		return
	}
	reply(w, http.StatusOK, inbox)
}
