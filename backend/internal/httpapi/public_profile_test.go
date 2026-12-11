package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/notification"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/telegram"
)

type profileSenderFunc func(context.Context, int64, string, string, string) error

func (f profileSenderFunc) SendProfileMessage(ctx context.Context, id int64, name, text, ref string) error {
	return f(ctx, id, name, text, ref)
}

func TestPublicProfileVisibilityAndMessageDelivery(t *testing.T) {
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
	inboxDir := t.TempDir()
	inbox, err := notification.OpenStore(inboxDir)
	if err != nil {
		t.Fatal(err)
	}
	sender := profile.Profile{DisplayName: "Sender", Discoverable: true, AllowMessages: true}
	recipient := profile.Profile{DisplayName: "Recipient", Bio: "PRIVATE BIO", Contacts: "@test_contact", Discoverable: true}
	save := func(id int64, p profile.Profile) {
		t.Helper()
		if err := store.Save(id, p); err != nil {
			t.Fatal(err)
		}
	}
	save(42, sender)
	save(43, recipient)
	var calls int
	var deliveryError error
	messenger := profileSenderFunc(func(ctx context.Context, id int64, name, text, ref string) error {
		t.Helper()
		calls++
		expectedName := "Sender"
		if calls == 1 {
			expectedName += " (@signed_sender)"
		}
		replyOwner, valid := refs.Open(ref)
		if id != 43 || name != expectedName || text != "Привет!" || !valid || replyOwner != 42 {
			t.Fatalf("unexpected delivery: id=%d name=%q text=%q reply=%d", id, name, text, replyOwner)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("Telegram request must have a deadline")
		}
		if received, err := inbox.List(id); err != nil || received.Unread != calls {
			t.Fatalf("expected the inbox to be saved before Telegram delivery: %+v, %v", received, err)
		}
		return deliveryError
	})
	s := &server{
		config: Config{BotToken: token, Profiles: store, ProfileReferences: refs, ProfileMessenger: messenger, Inbox: inbox, RecommendationExamples: true},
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
	const message = `{"message":" Привет! "}`
	path := "/api/profiles/" + refs.Seal(43)
	call(http.MethodGet, path, "", "", http.StatusUnauthorized)
	call(http.MethodPost, path+"/messages", "", message, http.StatusUnauthorized)
	call(http.MethodGet, "/api/profiles/43", auth, "", http.StatusNotFound)
	call(http.MethodPost, path+"/messages", auth, message, http.StatusForbidden)
	var card publicProfile
	body := call(http.MethodGet, path, auth, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &card); err != nil || card.DisplayName != "Recipient" || card.Bio != "" || card.Contacts != "" || card.CanMessage {
		t.Fatalf("unexpected public fields: %s", body)
	}
	recipient.ShareBio, recipient.ShareContacts, recipient.AllowMessages = true, true, true
	save(43, recipient)
	body = call(http.MethodGet, path, auth, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &card); err != nil || !card.CanMessage || card.Bio != "PRIVATE BIO" || card.Contacts != "@test_contact" {
		t.Fatalf("expected explicitly shared fields: %s", body)
	}
	call(http.MethodPost, path+"/messages", testInitData(now, token, 43), message, http.StatusForbidden)
	call(http.MethodPost, path+"/messages", testInitData(now, token, 44), message, http.StatusConflict)
	call(http.MethodGet, "/api/profiles/example-tony", auth, "", http.StatusOK)
	call(http.MethodPost, "/api/profiles/example-tony/messages", auth, message, http.StatusForbidden)
	call(http.MethodPost, path+"/messages", auth, `{"message":"  "}`, http.StatusUnprocessableEntity)
	signedUsername := testInitDataForUser(now, token, `{"id":42,"first_name":"Sender","username":"signed_sender"}`)
	call(http.MethodPost, path+"/messages", strings.Replace(signedUsername, "signed_sender", "fake_sender", 1), message, http.StatusUnauthorized)
	call(http.MethodPost, path+"/messages", signedUsername, `{"message":"Привет!","username":"fake_sender"}`, http.StatusBadRequest)
	if body := call(http.MethodPost, path+"/messages", signedUsername, message, http.StatusOK); !strings.Contains(body, `"telegramDelivered":true`) {
		t.Fatalf("unexpected delivery result: %s", body)
	}
	deliveryError = telegram.ErrRecipientUnavailable
	if body := call(http.MethodPost, path+"/messages", auth, message, http.StatusOK); !strings.Contains(body, `"telegramDelivered":false`) {
		t.Fatalf("expected local delivery even when Telegram is unavailable: %s", body)
	}
	call(http.MethodPost, path+"/messages", auth, message, http.StatusTooManyRequests)
	recipient.Discoverable = false
	save(43, recipient)
	call(http.MethodGet, path, auth, "", http.StatusNotFound)
	call(http.MethodPost, path+"/messages", auth, message, http.StatusNotFound)
	if calls != 2 {
		t.Fatalf("unexpected number of delivery attempts: %d", calls)
	}
	const notifications = "/api/notifications"
	ownerAuth := testInitData(now, token, 43)
	call(http.MethodGet, notifications, "", "", http.StatusUnauthorized)
	if body := call(http.MethodGet, notifications, auth, "", http.StatusOK); !strings.Contains(body, `"items":[]`) {
		t.Fatalf("sender can read recipient messages: %s", body)
	}
	s.config.Inbox, err = notification.OpenStore(inboxDir)
	if err != nil {
		t.Fatal(err)
	}
	if body := call(http.MethodGet, notifications+"?summary=1", ownerAuth, "", http.StatusOK); strings.TrimSpace(body) != `{"unread":2}` {
		t.Fatalf("unexpected notification summary: %s", body)
	}
	var received notification.Inbox
	body = call(http.MethodGet, notifications, ownerAuth, "", http.StatusOK)
	if err := json.Unmarshal([]byte(body), &received); err != nil || received.Unread != 2 || len(received.Items) != 2 ||
		received.Items[1].SenderName != "Sender (@signed_sender)" || received.Items[1].Text != "Привет!" {
		t.Fatalf("unexpected inbox after reloading: %s", body)
	}
	readPath := notifications + "/" + received.Items[0].ID + "/read"
	call(http.MethodPut, readPath, auth, "", http.StatusNotFound)
	first := call(http.MethodPut, readPath, ownerAuth, "", http.StatusOK)
	now = now.Add(time.Minute)
	second := call(http.MethodPut, readPath, ownerAuth, "", http.StatusOK)
	if first != second || !strings.Contains(first, `"unread":1`) {
		t.Fatalf("marking the same notification twice changed the result: %s / %s", first, second)
	}
}
