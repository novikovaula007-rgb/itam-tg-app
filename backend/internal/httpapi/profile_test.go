package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
)

func TestOwnProfileLifecycleAndIsolation(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "profile-test-token"
	dir := t.TempDir()
	profilesDir := filepath.Join(dir, "profiles")
	profiles, err := profile.OpenStore(profilesDir)
	if err != nil {
		t.Fatal(err)
	}
	progress, err := activity.OpenStore(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := progress.Record(42, "hack-night", now, false); err != nil {
		t.Fatal(err)
	}
	s := &server{config: Config{BotToken: token, Profiles: profiles}, store: progress, now: func() time.Time { return now }}
	handler := s.routes()
	call := func(method, auth, payload string, want int) *profile.Profile {
		t.Helper()
		r := httptest.NewRequest(method, "/api/profile", strings.NewReader(payload))
		r.Header.Set("Content-Type", "application/json")
		if auth != "" {
			r.Header.Set("Authorization", "tma "+auth)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("%s: got HTTP %d, want %d with no-store: %s", method, w.Code, want, w.Body)
		}
		if want != http.StatusOK {
			return nil
		}
		var result profileResponse
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result.Profile
	}
	const payload = `{"displayName":"  Тест  ","bio":"Описание","interests":["Go"," go ","Дизайн"],"skills":["Figma"],"seekingMentor":true,"availableToMentor":true}`
	owner := testInitData(now, token, 42)
	other := testInitData(now, token, 43)
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		call(method, "", payload, http.StatusUnauthorized)
	}
	call(http.MethodGet, testInitData(now.Add(-2*time.Hour), token, 42), "", http.StatusUnauthorized)
	if p := call(http.MethodGet, owner, "", http.StatusOK); p != nil {
		t.Fatal("an existing Telegram user must start with an empty profile")
	}
	call(http.MethodPut, owner, `{"displayName":" ","userId":43}`, http.StatusBadRequest)
	call(http.MethodPut, owner, `{"displayName":" "}`, http.StatusUnprocessableEntity)
	p := call(http.MethodPut, owner, payload, http.StatusOK)
	if p == nil || p.DisplayName != "Тест" || len(p.Interests) != 2 || !p.SeekingMentor || !p.AvailableToMentor {
		t.Fatalf("unexpected saved profile: %+v", p)
	}
	s.config.Profiles, err = profile.OpenStore(profilesDir)
	if err != nil {
		t.Fatal(err)
	}
	if p := call(http.MethodGet, owner, "", http.StatusOK); p == nil || p.Bio != "Описание" {
		t.Fatal("profile missing after restart")
	}
	if p := call(http.MethodGet, other, "", http.StatusOK); p != nil {
		t.Fatal("profile leaked across Telegram users")
	}
	call(http.MethodDelete, other, "", http.StatusOK)
	if p := call(http.MethodGet, owner, "", http.StatusOK); p == nil {
		t.Fatal("another user deleted the profile")
	}
	call(http.MethodPut, owner, `{"displayName":"Новое имя"}`, http.StatusOK)
	if p := call(http.MethodGet, owner, "", http.StatusOK); p == nil || p.DisplayName != "Новое имя" || p.Bio != "" {
		t.Fatal("profile update did not persist")
	}
	call(http.MethodDelete, owner, "", http.StatusOK)
	if p := call(http.MethodGet, owner, "", http.StatusOK); p != nil || progress.Get(42, "hack-night").RegisteredAt == nil {
		t.Fatal("profile deletion must remove only profile data")
	}
}
