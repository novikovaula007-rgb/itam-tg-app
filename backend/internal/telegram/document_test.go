package telegram

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSendDocumentUploadsFileToPrivateChat(t *testing.T) {
	bot := NewBot("test", "")
	bot.client.Transport = menuTransport(func(request *http.Request) (*http.Response, error) {
		if request.Method != http.MethodPost || request.URL.Path != "/bottest/sendDocument" {
			t.Fatalf("unexpected Telegram request: %s %s", request.Method, request.URL.Path)
		}
		defer request.Body.Close()
		if err := request.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if chat := request.FormValue("chat_id"); chat != "48" {
			t.Fatalf("unexpected chat: %s", chat)
		}
		file, header, err := request.FormFile("document")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || header.Filename != "participants-course.xlsx" || string(data) != "workbook bytes" {
			t.Fatalf("unexpected upload: %q, read error %v", header.Filename, err)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
	})
	if err := bot.SendDocument(context.Background(), 48, "participants-course.xlsx", []byte("workbook bytes")); err != nil {
		t.Fatal(err)
	}
}
