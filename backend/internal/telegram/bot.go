package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"mime/multipart"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Bot struct {
	token      string
	miniAppURL string
	client     *http.Client
}

func NewBot(token, miniAppURL string) *Bot {
	return &Bot{token: token, miniAppURL: miniAppURL, client: &http.Client{
		Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

type update struct {
	ID      int64 `json:"update_id"`
	Message *struct {
		Text string `json:"text"`
		Chat chat   `json:"chat"`
	} `json:"message"`
	CallbackQuery *struct {
		ID      string `json:"id"`
		Data    string `json:"data"`
		Message *struct {
			Chat chat `json:"chat"`
		} `json:"message"`
	} `json:"callback_query"`
}

type chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

const coworkingCallback = "coworking_status"

func (b *Bot) setMenuButton(ctx context.Context, chatID int64) {
	payload := map[string]any{
		"menu_button": map[string]any{
			"type":    "web_app",
			"text":    "ITAM Community",
			"web_app": map[string]string{"url": b.miniAppURL},
		},
	}
	if chatID != 0 {
		payload["chat_id"] = chatID
	}
	menuCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := b.call(menuCtx, "setChatMenuButton", payload, nil); err != nil && ctx.Err() == nil {
		slog.Warn("set Telegram chat menu button", "error", err)
	}
}

func (b *Bot) Run(ctx context.Context) {
	b.setMenuButton(ctx, 0)
	var offset int64
	for ctx.Err() == nil {
		var updates []update
		err := b.call(ctx, "getUpdates", map[string]any{
			"offset": offset, "timeout": 30, "allowed_updates": []string{"message", "callback_query"},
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
	if query := entry.CallbackQuery; query != nil {
		if query.Data != coworkingCallback || query.Message == nil || query.Message.Chat.Type != "private" {
			return nil
		}
		if err := b.call(ctx, "sendMessage", map[string]any{
			"chat_id": query.Message.Chat.ID,
			"text":    "Пока нет данных о статусе коворкинга.",
		}, nil); err != nil {
			return err
		}
		// The message has already been sent, so a failed acknowledgement must not cause another reply.
		_ = b.call(ctx, "answerCallbackQuery", map[string]string{"callback_query_id": query.ID}, nil)
		return nil
	}

	msg := entry.Message
	if msg == nil || msg.Chat.Type != "private" {
		return nil
	}
	fields := strings.Fields(msg.Text)
	if len(fields) == 0 || (fields[0] != "/start" && fields[0] != "/app") {
		return nil
	}

	if err := b.call(ctx, "sendMessage", map[string]any{
		"chat_id": msg.Chat.ID,
		"text":    "Выбери нужный раздел. Афиша и возможности открываются в ITAM Community.",
		"reply_markup": map[string]any{
			"inline_keyboard": [][]map[string]any{
				{{"text": "✨ Открыть ITAM Community", "web_app": map[string]string{"url": b.miniAppURL}}},
				{{"text": "👥 Коворкинг", "callback_data": coworkingCallback}},
			},
		},
	}, nil); err != nil {
		return err
	}
	b.setMenuButton(ctx, msg.Chat.ID)
	return nil
}

type apiError struct {
	method string
	code   int
}

func (e *apiError) Error() string { return fmt.Sprintf("%s: Telegram API status %d", e.method, e.code) }

func (b *Bot) SendDocument(ctx context.Context, chatID int64, filename string, data []byte) error {
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err := form.WriteField("chat_id", strconv.FormatInt(chatID, 10)); err != nil {
		return err
	}
	file, err := form.CreateFormFile("document", filename)
	if err != nil {
		return err
	}
	if _, err := file.Write(data); err != nil {
		return err
	}
	if err := form.Close(); err != nil {
		return err
	}
	return b.callWithBody(ctx, "sendDocument", body.Bytes(), form.FormDataContentType(), nil)
}

func (b *Bot) call(ctx context.Context, method string, payload any, result any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("%s: encode request", method)
	}
	return b.callWithBody(ctx, method, data, "application/json", result)
}

func (b *Bot) callWithBody(ctx context.Context, method string, data []byte, contentType string, result any) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.telegram.org/bot"+b.token+"/"+method, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: create request", method)
	}
	request.Header.Set("Content-Type", contentType)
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
