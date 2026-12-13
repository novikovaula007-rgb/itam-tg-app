package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

func TestActivityReminders(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 14, 15, 0, 0, 0, time.UTC)
	due := start.Add(-24 * time.Hour)
	items := []activity.Activity{
		{ID: "meetup", Kind: "event", Title: "Хакатон ITAM"},
		{ID: "go-course", Kind: "course", Title: "Основы Go"},
		{ID: "example", Kind: "event", Title: "Пример", Example: true},
		{ID: "provisional", Kind: "course", Title: "Предварительная дата", Provisional: true},
	}
	for i := range items {
		if items[i].Kind == "event" {
			items[i].Description = "Описание"
			items[i].Location = "Аудитория Б-734"
		}
		items[i].StartsAt = start
	}
	catalog, err := activity.NewCatalog(items)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "progress.json")
	store, err := activity.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		user int64
		id   string
		at   time.Time
	}{
		{11, "meetup", due},
		{12, "go-course", due.Add(-time.Hour)},
		{13, "meetup", due.Add(-time.Hour)}, // Cancelled below.
		{14, "meetup", due.Add(time.Second)},
		{15, "example", due.Add(-time.Hour)},
		{16, "provisional", due.Add(-time.Hour)},
	} {
		if _, err := store.Record(entry.user, entry.id, entry.at, false, activity.RegistrantIdentity{}); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.CancelRegistration(13, "meetup"); err != nil {
		t.Fatal(err)
	}

	type reminderButton struct {
		Text   string `json:"text"`
		WebApp struct {
			URL string `json:"url"`
		} `json:"web_app"`
	}
	type message struct {
		User        int64  `json:"chat_id"`
		Text        string `json:"text"`
		ReplyMarkup struct {
			Buttons [][]reminderButton `json:"inline_keyboard"`
		} `json:"reply_markup"`
	}
	var messages []message
	bot := NewBot("test", "https://itam.example/app?source=bot")
	bot.client.Transport = menuTransport(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path != "/bottest/sendMessage" {
			t.Fatalf("unexpected Telegram API method %s", request.URL.Path)
		}
		var payload message
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			t.Fatal(err)
		}
		messages = append(messages, payload)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})

	bot.sendDueReminders(ctx, due.Add(-time.Second), catalog, store)
	bot.sendDueReminders(ctx, start, catalog, store)
	if len(messages) != 0 {
		t.Fatalf("unexpected messages outside the reminder window: %+v", messages)
	}
	bot.sendDueReminders(ctx, due, catalog, store)
	store, err = activity.OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	bot.sendDueReminders(ctx, due.Add(time.Minute), catalog, store)

	var got []string
	for _, msg := range messages {
		if len(msg.ReplyMarkup.Buttons) != 1 || len(msg.ReplyMarkup.Buttons[0]) != 1 {
			t.Fatalf("unexpected keyboard: %+v", msg.ReplyMarkup)
		}
		button := msg.ReplyMarkup.Buttons[0][0]
		got = append(got, msg.Text+"\n"+button.Text+"\n"+button.WebApp.URL)
	}
	want := []string{
		"⏰ Хакатон ITAM\nНачало: 14.12.2026 18:00 МСК\nМесто: Аудитория Б-734\nОткрыть событие\nhttps://itam.example/app?itam_activity=meetup&source=bot",
		"⏰ Основы Go\nНачало: 14.12.2026 18:00 МСК\nОткрыть курс\nhttps://itam.example/app?itam_activity=go-course&source=bot",
	}
	if !reflect.DeepEqual(got, want) || messages[0].User != 11 || messages[1].User != 12 {
		t.Fatalf("unexpected reminder messages: %+v", messages)
	}
}
