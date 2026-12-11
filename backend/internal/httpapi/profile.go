package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"

	"itatmisis-bot-extended/backend/internal/profile"
)

type profileResponse struct {
	Profile *profile.Profile `json:"profile"`
}

func (s *server) ownProfile(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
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
		response.Profile, err = store.Get(user)
	case http.MethodPut:
		var payload profile.Profile
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if mediaType != "application/json" || decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(w, http.StatusBadRequest, "Передайте данные профиля в формате JSON.")
			return
		}
		p, validationErr := payload.Normalize()
		if validationErr != nil {
			fail(w, http.StatusUnprocessableEntity, validationErr.Error())
			return
		}
		err = store.Save(user, p)
		response.Profile = &p
	case http.MethodDelete:
		err = store.Delete(user)
	}
	if err != nil {
		slog.Error("profile storage operation failed", "method", r.Method)
		fail(w, http.StatusInternalServerError, "Не удалось обработать профиль. Попробуйте ещё раз.")
		return
	}
	reply(w, http.StatusOK, response)
}
