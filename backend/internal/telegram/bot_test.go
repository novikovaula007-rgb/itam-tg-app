package telegram

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestProfileMessageTelegramPayload(t *testing.T) {
	bot := NewBot("test-token", "https://miniapp.example/?source=bot")
	apiResponse := `{"ok":true}`
	bot.client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		if r.Method != http.MethodPost || r.URL.String() != "https://api.telegram.org/bottest-token/sendMessage" {
			t.Fatal("unexpected Telegram request")
		}
		var payload struct {
			ChatID    int64  `json:"chat_id"`
			Text      string `json:"text"`
			ParseMode string `json:"parse_mode"`
			Preview   struct {
				Disabled bool `json:"is_disabled"`
			} `json:"link_preview_options"`
			Markup struct {
				Keyboard [][]struct {
					WebApp struct {
						URL string `json:"url"`
					} `json:"web_app"`
				} `json:"inline_keyboard"`
			} `json:"reply_markup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		if payload.ChatID != 123 || payload.Text != "Сообщение из ITAM\nОт: Мира\n\n<Привет>" || payload.ParseMode != "" || !payload.Preview.Disabled {
			t.Fatalf("unexpected message payload: %+v", payload)
		}
		if apiResponse == `{"ok":true}` {
			if len(payload.Markup.Keyboard) != 1 || len(payload.Markup.Keyboard[0]) != 1 {
				t.Fatal("missing reply button")
			}
			link, err := url.Parse(payload.Markup.Keyboard[0][0].WebApp.URL)
			if err != nil || link.Query().Get("itam_person") != "reply-ref" || link.Query().Get("source") != "bot" {
				t.Fatal("reply button points to the wrong profile")
			}
		} else if len(payload.Markup.Keyboard) != 0 {
			t.Fatal("message contains a link to a private sender")
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(apiResponse))}, nil
	})
	if err := bot.SendProfileMessage(t.Context(), 123, "Мира", "<Привет>", "reply-ref"); err != nil {
		t.Fatal(err)
	}
	apiResponse = `{"ok":false,"error_code":403}`
	if err := bot.SendProfileMessage(t.Context(), 123, "Мира", "<Привет>", ""); !errors.Is(err, ErrRecipientUnavailable) {
		t.Fatalf("expected the blocked bot error, got %v", err)
	}
}
