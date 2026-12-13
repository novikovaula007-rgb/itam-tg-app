package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/profile"
)

func TestPublicProfileVisibility(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "public-profile-test-token"
	store, err := profile.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	refs, err := profile.NewReferences("public-profile-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	recipient := profile.Profile{DisplayName: "Recipient", FullName: "Private legal name", Bio: "PRIVATE BIO", Contacts: "@test_contact", GitHubURL: "https://github.com/recipient", TelegramUsername: "telegram_recipient", ShareTelegramUsername: true, Discoverable: true}
	save := func(id int64, p profile.Profile) {
		t.Helper()
		if err := store.Save(id, p); err != nil {
			t.Fatal(err)
		}
	}
	save(43, recipient)
	s := &server{
		config: Config{BotToken: token, Profiles: store, ProfileReferences: refs},
		now:    func() time.Time { return now },
	}
	handler := s.routes()
	auth := testInitData(now, token, 42)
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
	path := "/api/profiles/" + refs.Seal(43)
	call(http.MethodGet, path, "", "", http.StatusUnauthorized)
	call(http.MethodGet, "/api/profiles/43", auth, "", http.StatusNotFound)
	var card publicProfile
	body := call(http.MethodGet, path, auth, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &card); err != nil || card.DisplayName != "Recipient" || card.TelegramUsername != "" || strings.Contains(body, recipient.FullName) {
		t.Fatalf("unexpected public fields: %s", body)
	}
	recipient.ShareBio, recipient.ShareContacts, recipient.ShareGitHub = true, true, true
	save(43, recipient)
	signed := testInitDataForUser(now, token, `{"id":43,"first_name":"Demo","username":"signed_recipient","photo_url":"https://t.me/i/userpic/320/sample.svg"}`)
	call(http.MethodPatch, "/api/profile", "", "", http.StatusUnauthorized)
	call(http.MethodPatch, "/api/profile", signed, "", http.StatusOK)
	body = call(http.MethodGet, path, auth, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &card); err != nil || strings.Contains(body, "PRIVATE BIO") || strings.Contains(body, "@test_contact") ||
		card.TelegramUsername != "signed_recipient" || card.PhotoURL != "https://t.me/i/userpic/320/sample.svg" {
		t.Fatalf("expected explicitly shared fields: %s", body)
	}
	if strings.Contains(body, recipient.GitHubURL) || strings.Contains(body, recipient.TelegramUsername) {
		t.Fatalf("public profile exposed retired or stale contact fields: %s", body)
	}
	directory := call(http.MethodGet, "/api/search/profiles?kind=people", auth, "", http.StatusOK)
	if !strings.Contains(directory, card.PhotoURL) || strings.Contains(directory, card.TelegramUsername) || strings.Contains(directory, recipient.FullName) {
		t.Fatalf("expected a photo, but no contact information in the directory: %s", directory)
	}
	call(http.MethodPut, "/api/profile", signed, `{"displayName":"Recipient","discoverable":true,"shareContacts":true,"photoUrl":"https://example.test/forged.svg"}`, http.StatusOK)
	body = call(http.MethodGet, path, auth, "", http.StatusOK)
	if !strings.Contains(body, card.PhotoURL) || !strings.Contains(body, card.TelegramUsername) || strings.Contains(body, "forged.svg") {
		t.Fatalf("expected signed identity without requiring a manual contact field: %s", body)
	}
	call(http.MethodPut, "/api/profile", signed, `{"displayName":"Recipient","discoverable":true,"shareContacts":false}`, http.StatusOK)
	body = call(http.MethodGet, path, auth, "", http.StatusOK)
	if strings.Contains(body, card.TelegramUsername) {
		t.Fatalf("existing username must stay hidden until confirmation: %s", body)
	}
	call(http.MethodPut, "/api/profile/visibility", signed, `{"discoverable":true,"confirmWelcome":true}`, http.StatusOK)
	call(http.MethodPut, "/api/profile", signed, `{"displayName":"Recipient","fullName":"Private legal name","about":"New public bio","bio":"unused bio","contacts":"unused contact"}`, http.StatusOK)
	body = call(http.MethodGet, path, auth, "", http.StatusOK)
	if !strings.Contains(body, card.TelegramUsername) || !strings.Contains(body, card.PhotoURL) ||
		!strings.Contains(body, "New public bio") || strings.Contains(body, "unused bio") || strings.Contains(body, "unused contact") || strings.Contains(body, recipient.FullName) {
		t.Fatalf("only the signed identity should appear with the remaining public profile fields: %s", body)
	}
	call(http.MethodPut, "/api/profile/visibility", signed, `{"discoverable":false}`, http.StatusOK)
	call(http.MethodGet, path, auth, "", http.StatusNotFound)
	call(http.MethodGet, "/api/profiles/example-tony", auth, "", http.StatusNotFound)
}
