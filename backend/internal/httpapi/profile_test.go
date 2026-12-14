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
	if _, err := progress.Record(42, "hack-night", now, false, activity.RegistrantIdentity{}); err != nil {
		t.Fatal(err)
	}
	s := &server{config: Config{BotToken: token, Profiles: profiles}, store: progress, now: func() time.Time { return now }}
	handler := s.routes()
	call := func(method, auth, payload string, want int) *profileDetails {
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
	call(http.MethodPut, owner, `{"displayName":"Мира","githubUrl":"https://github.com.example/mira"}`, http.StatusUnprocessableEntity)
	p := call(http.MethodPut, owner, payload, http.StatusOK)
	if p == nil || p.DisplayName != "Тест" || len(p.Interests) != 2 || !p.SeekingMentor || !p.AvailableToMentor {
		t.Fatalf("unexpected saved profile: %+v", p)
	}
	s.config.Profiles, err = profile.OpenStore(profilesDir)
	if err != nil {
		t.Fatal(err)
	}
	if p := call(http.MethodGet, owner, "", http.StatusOK); p == nil || p.DisplayName != "Тест" {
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
	if p := call(http.MethodGet, owner, "", http.StatusOK); p == nil || p.DisplayName != "Новое имя" {
		t.Fatal("profile update did not persist")
	}
	signed := testInitDataForUser(now, token, `{"id":42,"first_name":"Demo","username":"signed_user"}`)
	call(http.MethodPut, signed, `{"displayName":"Тест","discoverable":true,"shareTelegramUsername":true,"telegramUsername":"other_user"}`, http.StatusOK)
	if p, err := profiles.Get(42); err != nil || p.TelegramUsername != "signed_user" {
		t.Fatalf("expected username from Telegram: %+v, %v", p, err)
	}
	call(http.MethodDelete, owner, "", http.StatusOK)
	if p := call(http.MethodGet, owner, "", http.StatusOK); p != nil || progress.Get(42, "hack-night").RegisteredAt == nil {
		t.Fatal("profile deletion must remove only profile data")
	}
}

func TestProfileOnboardingVisibilityAndStudyGroup(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	const token = "test-token"
	profiles, err := profile.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := &server{config: Config{BotToken: token, Profiles: profiles}, now: func() time.Time { return now }}
	handler := s.routes()
	user := testInitDataForUser(now, token, `{"id":42,"first_name":"Мира","username":"mira_test"}`)
	other := testInitData(now, token, 43)
	call := func(method, path, auth, body string, status int) string {
		t.Helper()
		r := httptest.NewRequest(method, "/api"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if auth != "" {
			r.Header.Set("Authorization", "tma "+auth)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	if body := call("PATCH", "/profile", user, "", http.StatusOK); !strings.Contains(body, `"needsOnboarding":true`) {
		t.Fatalf("new user did not get onboarding: %s", body)
	}
	if err := profiles.Save(42, profile.Profile{DisplayName: "Сохранённое имя", Discoverable: true, WelcomeConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	if body := call("PATCH", "/profile", user, "", http.StatusOK); !strings.Contains(body, `"needsOnboarding":true`) || !strings.Contains(body, `"discoverable":true`) {
		t.Fatalf("previously confirmed profile should see the new welcome with its visibility preserved: %s", body)
	}
	call("PUT", "/profile", user, `{"displayName":"Сохранённое имя","studyGroup":"БИВТ-24-1"}`, http.StatusOK)
	if body := call("PATCH", "/profile", user, "", http.StatusOK); !strings.Contains(body, `"needsOnboarding":true`) || !strings.Contains(body, "Сохранённое имя") {
		t.Fatalf("an existing profile should get the welcome without losing its data: %s", body)
	}
	call("PUT", "/profile/visibility", "", `{"discoverable":true}`, http.StatusUnauthorized)
	call("PUT", "/profile/visibility", user, `{}`, http.StatusBadRequest)
	call("PUT", "/profile/visibility", user, `{"discoverable":false,"confirmWelcome":true}`, http.StatusOK)
	if body := call("PATCH", "/profile", user, "", http.StatusOK); strings.Contains(body, `"needsOnboarding":true`) {
		t.Fatalf("onboarding repeated after keeping profile closed: %s", body)
	}
	call("PUT", "/profile", user, `{"displayName":"Мира","fullName":"  Иванова  Мира  ","about":"  Делаю игры  ","studyGroup":"  БИВТ-24-1  ","contacts":"private"}`, http.StatusOK)
	query := "/search/profiles?kind=people&q=" + "%D0%91%D0%98%D0%92%D0%A2-24-1"
	if body := call("GET", query, other, "", http.StatusOK); strings.TrimSpace(body) != "[]" {
		t.Fatalf("the private group appeared in search: %s", body)
	}
	call("PUT", "/profile/visibility", user, `{"discoverable":true}`, http.StatusOK)
	if body := call("GET", query, other, "", http.StatusOK); !strings.Contains(body, `"studyGroup":"БИВТ-24-1"`) || strings.Contains(body, "mira_test") {
		t.Fatalf("group or sharing settings missing: %s", body)
	}
	if body := call("PUT", "/profile", user, `{"displayName":"Мира","studyGroup":"БИВТ-24-2"}`, http.StatusOK); !strings.Contains(body, `"discoverable":true`) {
		t.Fatalf("saving the questionnaire changed visibility: %s", body)
	}
	call("PUT", "/profile/visibility", user, `{"discoverable":false}`, http.StatusOK)
	if body := call("GET", "/profile", user, "", http.StatusOK); !strings.Contains(body, `"studyGroup":"БИВТ-24-2"`) || !strings.Contains(body, `"fullName":"Иванова Мира"`) || !strings.Contains(body, `"about":"Делаю игры"`) {
		t.Fatalf("closing the profile erased the group: %s", body)
	}
}
