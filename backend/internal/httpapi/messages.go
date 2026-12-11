package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/notification"
	"itatmisis-bot-extended/backend/internal/telegram"
)

type ProfileMessenger interface {
	SendProfileMessage(ctx context.Context, recipient int64, senderName, message, replyRef string) error
}

func readMessage(w http.ResponseWriter, r *http.Request) (string, bool) {
	var payload struct {
		Message string `json:"message"`
	}
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if mediaType != "application/json" || decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Передайте текст сообщения в формате JSON.")
		return "", false
	}
	text := strings.TrimSpace(strings.ReplaceAll(payload.Message, "\r\n", "\n"))
	if text == "" || utf8.RuneCountInString(text) > 500 || strings.ContainsFunc(text, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) {
		fail(w, http.StatusUnprocessableEntity, "Введите от 1 до 500 символов обычного текста.")
		return "", false
	}
	return text, true
}

func (s *server) deliverMessage(w http.ResponseWriter, r *http.Request, sender telegram.User, owner int64, message notification.Message, telegramCopy bool) {
	if s.config.Profiles == nil || s.config.Inbox == nil {
		fail(w, http.StatusServiceUnavailable, "Сообщения временно недоступны.")
		return
	}
	from, err := s.config.Profiles.Get(sender.ID)
	if err != nil {
		profileLookupError(w, err)
		return
	}
	if from == nil {
		fail(w, http.StatusConflict, "Укажите и сохраните имя или псевдоним в своём профиле.")
		return
	}
	if !s.contact.allow(sender.ID, owner, s.now()) {
		fail(w, http.StatusTooManyRequests, "Слишком много сообщений. Попробуйте через несколько минут.")
		return
	}
	var replyRef string
	if from.Discoverable && from.AllowMessages && s.config.ProfileReferences != nil {
		replyRef = s.config.ProfileReferences.Seal(sender.ID)
	}
	senderName := from.DisplayName
	if sender.Username != "" {
		senderName += " (@" + sender.Username + ")"
	}
	message.SenderName, message.ReplyRef, message.CreatedAt = senderName, replyRef, s.now()
	if err := s.config.Inbox.Add(owner, message); err != nil {
		slog.Error("store incoming message failed")
		fail(w, http.StatusInternalServerError, "Не удалось доставить сообщение в уведомления. Попробуйте ещё раз.")
		return
	}
	delivered := false
	if messenger := s.config.ProfileMessenger; telegramCopy && messenger != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 6*time.Second)
		defer cancel()
		err := messenger.SendProfileMessage(ctx, owner, senderName, message.Text, replyRef)
		delivered = err == nil
		if err != nil && !errors.Is(err, telegram.ErrRecipientUnavailable) {
			slog.Warn("Telegram message delivery failed")
		}
	}
	reply(w, http.StatusOK, map[string]bool{"sent": true, "telegramDelivered": delivered})
}

type contactWindow struct {
	mu       sync.Mutex
	resetAt  time.Time
	sent     map[int64]int
	received map[int64]int
	pairs    map[[2]int64]int
}

func (w *contactWindow) allow(sender, recipient int64, now time.Time) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !now.Before(w.resetAt) {
		w.resetAt = now.Add(10 * time.Minute)
		w.sent = make(map[int64]int)
		w.received = make(map[int64]int)
		w.pairs = make(map[[2]int64]int)
	}
	pair := [2]int64{sender, recipient}
	if w.sent[sender] >= 5 || w.received[recipient] >= 15 || w.pairs[pair] >= 2 {
		return false
	}
	w.sent[sender]++
	w.received[recipient]++
	w.pairs[pair]++
	return true
}
