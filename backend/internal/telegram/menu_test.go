package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

type menuTransport func(*http.Request) (*http.Response, error)

func (send menuTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return send(request)
}

func TestPrivateCommandsSendMainMenu(t *testing.T) {
	const miniAppURL = "https://itam.example/app"
	wantKeyboard := [][]map[string]any{
		{{"text": "✨ Открыть ITAM Community", "web_app": map[string]any{"url": miniAppURL}}},
		{{"text": "👥 Коворкинг", "callback_data": "coworking_status"}},
	}

	for _, command := range []string{"/start", "/app"} {
		t.Run(command, func(t *testing.T) {
			bot := NewBot("test", miniAppURL)
			sent := false
			menuSet := false
			bot.client.Transport = menuTransport(func(request *http.Request) (*http.Response, error) {
				if request.URL.Path == "/bottest/setChatMenuButton" {
					var payload map[string]any
					if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
						t.Fatal(err)
					}
					want := map[string]any{
						"chat_id": float64(42),
						"menu_button": map[string]any{
							"type": "web_app", "text": "ITAM Community", "web_app": map[string]any{"url": miniAppURL},
						},
					}
					if !reflect.DeepEqual(payload, want) {
						t.Fatalf("unexpected chat menu %+v", payload)
					}
					menuSet = true
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
				}
				sent = true
				if request.URL.Path != "/bottest/sendMessage" {
					t.Fatalf("unexpected Telegram API method %s", request.URL.Path)
				}
				var payload struct {
					ChatID      int64 `json:"chat_id"`
					ReplyMarkup struct {
						InlineKeyboard [][]map[string]any `json:"inline_keyboard"`
					} `json:"reply_markup"`
				}
				if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload.ChatID != 42 || !reflect.DeepEqual(payload.ReplyMarkup.InlineKeyboard, wantKeyboard) {
					t.Fatalf("unexpected menu payload %+v", payload)
				}
				return &http.Response{
					StatusCode: http.StatusOK,
					Body:       io.NopCloser(strings.NewReader(`{"ok":true}`)),
				}, nil
			})

			var entry update
			if err := json.Unmarshal([]byte(`{"message":{"text":"`+command+`","chat":{"id":42,"type":"private"}}}`), &entry); err != nil {
				t.Fatal(err)
			}
			if err := bot.handle(context.Background(), entry); err != nil {
				t.Fatal(err)
			}
			if !sent {
				t.Fatal("bot did not send the menu")
			}
			if !menuSet {
				t.Fatal("bot did not set the chat menu button")
			}
		})
	}
}

func TestCoworkingButtonRepliesInChat(t *testing.T) {
	bot := NewBot("test", "https://itam.example/app")
	var calls []string
	bot.client.Transport = menuTransport(func(request *http.Request) (*http.Response, error) {
		method := strings.TrimPrefix(request.URL.Path, "/bottest/")
		calls = append(calls, method)
		var payload map[string]any
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		switch method {
		case "sendMessage":
			if payload["chat_id"] != float64(42) || payload["text"] != "Пока нет данных о статусе коворкинга." {
				t.Fatalf("unexpected coworking reply %+v", payload)
			}
		case "answerCallbackQuery":
			if payload["callback_query_id"] != "click" {
				t.Fatalf("unexpected callback acknowledgement %+v", payload)
			}
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})

	var entry update
	const callback = `{"callback_query":{"id":"click","data":"coworking_status","message":{"chat":{"id":42,"type":"private"}}}}`
	if err := json.Unmarshal([]byte(callback), &entry); err != nil {
		t.Fatal(err)
	}
	if err := bot.handle(context.Background(), entry); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(calls, []string{"sendMessage", "answerCallbackQuery"}) {
		t.Fatalf("unexpected Telegram API calls %v", calls)
	}
}
