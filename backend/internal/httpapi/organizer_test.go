package httpapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

func TestOrganizerContactModes(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "organizer-test-token"
	dir := t.TempDir()
	const catalogJSON = `[
		{"id":"meetup","kind":"event","title":"Встреча","description":"Описание","location":"Онлайн","startsAt":"2026-12-12T12:00:00Z","endsAt":"2026-12-12T13:00:00Z","organizerTelegramId":43},
		{"id":"go-course","kind":"course","title":"Курс Go","description":"Описание","location":"Онлайн","startsAt":"2026-12-13T12:00:00Z","organizerTelegramId":44}
	]`
	catalogPath := filepath.Join(dir, "catalog.json")
	if err := os.WriteFile(catalogPath, []byte(catalogJSON), 0600); err != nil {
		t.Fatal(err)
	}
	catalog, err := activity.Load(catalogPath)
	if err != nil {
		t.Fatal(err)
	}
	organizersDir := filepath.Join(dir, "organizers")
	organizers, err := activity.OpenOrganizerStore(organizersDir)
	if err != nil {
		t.Fatal(err)
	}
	progress, err := activity.OpenStore(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	api := &server{
		config: Config{BotToken: token, Organizers: organizers}, catalog: catalog, store: progress, now: func() time.Time { return now },
	}
	handler := api.routes()
	call := func(method, path, session, payload string, want int) string {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		if session != "" {
			r.Header.Set("Authorization", "tma "+session)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s %s: got HTTP %d, want %d with no-store: %s", method, path, w.Code, want, w.Body)
		}
		return w.Body.String()
	}
	sender := testInitData(now, token, 42)
	owner := testInitData(now, token, 43)
	courseOwner := testInitData(now, token, 44)
	const event = "/api/activities/meetup/organizer"
	const course = "/api/activities/go-course/organizer"
	const contacts = `{"mode":"contacts","contacts":"@itam_test"}`
	if body := call(http.MethodGet, "/api/activities", "", "", http.StatusOK); strings.Contains(strings.ToLower(body), "organizer") {
		t.Fatalf("catalog exposed organizer identity: %s", body)
	}
	call(http.MethodPut, event, "", contacts, http.StatusUnauthorized)
	call(http.MethodPut, event, sender, contacts, http.StatusForbidden)
	call(http.MethodPut, course, owner, contacts, http.StatusForbidden)
	call(http.MethodPut, event, owner, `{"mode":"contacts","contacts":" "}`, http.StatusUnprocessableEntity)
	call(http.MethodPut, event, owner, contacts, http.StatusOK)
	if body := call(http.MethodGet, event, "", "", http.StatusOK); !strings.Contains(body, "@itam_test") {
		t.Fatalf("published contacts missing from card: %s", body)
	}
	call(http.MethodPut, course, courseOwner, contacts, http.StatusOK)
	call(http.MethodPut, event, owner, `{"mode":"messages"}`, http.StatusUnprocessableEntity)
	legacyActivity, _ := catalog.Get("meetup")
	if err := organizers.Save(legacyActivity, activity.OrganizerSettings{Mode: activity.OrganizerMessages}); err != nil {
		t.Fatal(err)
	}
	if body := call(http.MethodGet, event, sender, "", http.StatusOK); !strings.Contains(body, `"mode":"off"`) {
		t.Fatalf("legacy message mode should be off: %s", body)
	}
	call(http.MethodPut, event, owner, `{"mode":"off"}`, http.StatusOK)
}
