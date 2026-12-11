package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Bot struct {
	token      string
	miniAppURL string
	client     *http.Client
}

var ErrRecipientUnavailable = errors.New("Telegram recipient unavailable")

func NewBot(token, miniAppURL string) *Bot {
	return &Bot{token: token, miniAppURL: miniAppURL, client: &http.Client{
		Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (b *Bot) SendProfileMessage(ctx context.Context, recipient int64, senderName, message, replyRef string) error {
	payload := map[string]any{
		"chat_id":              recipient,
		"text":                 "Сообщение из ITAM\nОт: " + senderName + "\n\n" + message,
		"link_preview_options": map[string]bool{"is_disabled": true},
	}
	if replyRef != "" {
		target, err := url.Parse(b.miniAppURL)
		if err != nil {
			return errors.New("invalid Mini App URL")
		}
		query := target.Query()
		query.Set("itam_person", replyRef)
		target.RawQuery = query.Encode()
		button := map[string]any{"text": "Ответить в ITAM", "web_app": map[string]string{"url": target.String()}}
		payload["reply_markup"] = map[string]any{"inline_keyboard": [][]map[string]any{{button}}}
	}
	err := b.call(ctx, "sendMessage", payload, nil)
	var apiErr *apiError
	if errors.As(err, &apiErr) && (apiErr.code == http.StatusBadRequest || apiErr.code == http.StatusForbidden) {
		return ErrRecipientUnavailable
	}
	return err
}

type update struct {
	ID      int64 `json:"update_id"`
	Message *struct {
		Text string `json:"text"`
		Chat struct {
			ID   int64  `json:"id"`
			Type string `json:"type"`
		} `json:"chat"`
	} `json:"message"`
}

func (b *Bot) Run(ctx context.Context) {
	var offset int64
	for ctx.Err() == nil {
		var updates []update
		err := b.call(ctx, "getUpdates", map[string]any{
			"offset": offset, "timeout": 30, "allowed_updates": []string{"message"},
		}, &updates)
		if err == nil {
			for _, entry := range updates {
				if err = b.handle(ctx, entry); err != nil {
					var failure *apiError
					if !errors.As(err, &failure) || failure.code < 400 || failure.code >= 500 || failure.code == http.StatusTooManyRequests {
						break
					}
					slog.Warn("skip undeliverable Telegram reply", "error", err)
					err = nil
				}
				offset = entry.ID + 1
			}
		}
		if err != nil && ctx.Err() == nil {
			slog.Warn("Telegram bot", "error", err)
			select {
			case <-ctx.Done():
			case <-time.After(5 * time.Second):
			}
		}
	}
}

func (b *Bot) handle(ctx context.Context, entry update) error {
	msg := entry.Message
	if msg == nil || msg.Chat.Type != "private" {
		return nil
	}
	fields := strings.Fields(msg.Text)
	if len(fields) == 0 || (fields[0] != "/start" && fields[0] != "/app") {
		return nil
	}

	button := map[string]any{"text": "Открыть ITAM", "web_app": map[string]string{"url": b.miniAppURL}}
	return b.call(ctx, "sendMessage", map[string]any{
		"chat_id":      msg.Chat.ID,
		"text":         "В мини-приложении ITAM можно найти мероприятия и курсы, записаться и отметить посещение.",
		"reply_markup": map[string]any{"inline_keyboard": [][]map[string]any{{button}}},
	}, nil)
}

type apiError struct {
	method string
	code   int
}

func (e *apiError) Error() string { return fmt.Sprintf("%s: Telegram API status %d", e.method, e.code) }

func (b *Bot) call(ctx context.Context, method string, payload any, result any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("%s: encode request", method)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+b.token+"/"+method, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: create request", method)
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := b.client.Do(request)
	if err != nil {
		return fmt.Errorf("%s: Telegram API unavailable", method)
	}
	defer response.Body.Close()
	var envelope struct {
		OK        bool            `json:"ok"`
		ErrorCode int             `json:"error_code"`
		Result    json.RawMessage `json:"result"`
	}
	if err := json.NewDecoder(response.Body).Decode(&envelope); err != nil || !envelope.OK {
		code := envelope.ErrorCode
		if code == 0 {
			code = response.StatusCode
		}
		return &apiError{method: method, code: code}
	}
	if result != nil {
		return json.Unmarshal(envelope.Result, result)
	}
	return nil
}
