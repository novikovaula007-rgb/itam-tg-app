package httpapi

import (
	"encoding/json"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/support"
)

type supportResponse struct {
	support.Answer
	History []support.Turn `json:"history,omitempty"`
}

func (s *server) supportHistory(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	if s.config.SupportHistory == nil {
		fail(w, http.StatusServiceUnavailable, "История чата временно недоступна.")
		return
	}
	turns, err := s.config.SupportHistory.List(user)
	if err != nil {
		slog.Error("load support history failed")
		fail(w, http.StatusInternalServerError, "Не удалось загрузить историю чата.")
		return
	}
	reply(w, http.StatusOK, turns)
}

func (s *server) askSupport(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || (user == 0 && !s.config.Demo) {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	if s.config.Support == nil {
		fail(w, http.StatusServiceUnavailable, "Поддержка временно недоступна.")
		return
	}
	var payload struct {
		Question string `json:"question"`
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if mediaType != "application/json" || decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Передайте только вопрос в формате JSON.")
		return
	}
	question := strings.TrimSpace(payload.Question)
	if question == "" || utf8.RuneCountInString(question) > 500 {
		fail(w, http.StatusBadRequest, "Введите вопрос длиной от 1 до 500 символов.")
		return
	}
	answer := s.config.Support.Ask(r.Context(), question, s.now())
	response := supportResponse{Answer: answer}
	if history := s.config.SupportHistory; user != 0 && history != nil {
		response.History, err = history.Add(user, question, answer, s.now())
		if err != nil {
			slog.Error("save support answer failed")
			fail(w, http.StatusInternalServerError, "Не удалось сохранить ответ. Попробуйте ещё раз.")
			return
		}
	}
	reply(w, http.StatusOK, response)
}
