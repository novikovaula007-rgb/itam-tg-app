package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/support"
)

func TestSupportAuthenticatesAndAnswersFromCatalog(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "support-test-token"
	catalog := activity.Demo(now)
	s, err := support.New(catalog, false, support.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	api := &server{config: Config{BotToken: token, Support: s}, catalog: catalog, now: func() time.Time { return now }}
	handler := api.routes()
	call := func(auth, payload string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/api/support", strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		if auth != "" {
			r.Header.Set("Authorization", "tma "+auth)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got HTTP %d, want %d: %s", w.Code, want, w.Body)
		}
		return w
	}
	const question = `{"question":"Когда Хакатон ITAM?"}`
	call("", question, http.StatusUnauthorized)
	call(testInitData(now.Add(-2*time.Hour), token, 42), question, http.StatusUnauthorized)
	auth := testInitData(now, token, 42)
	call(auth, `{"question":"","userId":42}`, http.StatusBadRequest)
	w := call(auth, question, http.StatusOK)
	var answer support.Answer
	if err := json.Unmarshal(w.Body.Bytes(), &answer); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(answer.Text, "Точка кипения") || len(answer.Links) != 1 || answer.Links[0].Path != "#activity/hack-night" {
		t.Fatalf("expected current catalog activity and a link, got %+v", answer)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("support response must not be cached")
	}
}

func TestSupportHistoryPersistsAndIsPrivate(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "support-history-test-token"
	catalog := activity.Demo(now)
	assistant, err := support.New(catalog, false, support.Settings{})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	history, err := support.OpenHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	api := &server{
		config: Config{BotToken: token, Support: assistant, SupportHistory: history},
		now:    func() time.Time { return now },
	}
	handler := api.routes()
	call := func(method, path, auth, payload string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		if auth != "" {
			r.Header.Set("Authorization", "tma "+auth)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("got HTTP %d, want %d with no-store: %s", w.Code, want, w.Body)
		}
		return w.Body.String()
	}
	const path = "/api/support/history"
	owner := testInitData(now, token, 42)
	other := testInitData(now, token, 43)
	call(http.MethodGet, path, "", "", http.StatusUnauthorized)
	if body := call(http.MethodGet, path, owner, "", http.StatusOK); strings.TrimSpace(body) != "[]" {
		t.Fatalf("new history must be empty: %s", body)
	}
	for i := 1; i <= 11; i++ {
		payload := fmt.Sprintf(`{"question":"Как записаться? %d"}`, i)
		body := call(http.MethodPost, "/api/support", owner, payload, http.StatusOK)
		var result supportResponse
		if err := json.Unmarshal([]byte(body), &result); err != nil || len(result.History) != min(i, 10) {
			t.Fatalf("unexpected updated history: %s", body)
		}
	}
	api.config.SupportHistory, err = support.OpenHistory(dir)
	if err != nil {
		t.Fatal(err)
	}
	var saved []support.Turn
	body := call(http.MethodGet, path, owner, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &saved); err != nil || len(saved) != 10 {
		t.Fatalf("history did not survive reloading: %s", body)
	}
	if saved[0].Question != "Как записаться? 2" || saved[9].Question != "Как записаться? 11" ||
		saved[9].Answer.Text == "" || len(saved[9].Answer.Links) == 0 {
		t.Fatalf("history did not retain the last ten complete turns: %s", body)
	}
	if body := call(http.MethodGet, path, other, "", http.StatusOK); strings.TrimSpace(body) != "[]" {
		t.Fatalf("another user can see chat history: %s", body)
	}
}
