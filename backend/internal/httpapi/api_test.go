package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
)

func TestTelegramRegistrationAndCheckIn(t *testing.T) {
	now := time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)
	const token = "test-token"
	const secret = "local-test-secret-only-for-check-in"
	const id = "meetup"
	catalog, err := activity.NewCatalog([]activity.Activity{
		{ID: id, Kind: "event", Title: "Meetup", Description: "Talks", Location: "Campus",
			StartsAt: now.Add(10 * time.Minute)},
	})
	if err != nil {
		t.Fatal(err)
	}
	stateFile := filepath.Join(t.TempDir(), "progress.json")
	store, err := activity.OpenStore(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	config := Config{BotToken: token, CheckInSecret: secret}
	api := &server{config: config, catalog: catalog, store: store, now: func() time.Time { return now }}
	student := testInitData(now, token, 42)
	other := testInitData(now, token, 43)
	code := checkin.Issue(secret, id, now.Add(15*time.Minute))
	body := func(code string) string { return fmt.Sprintf(`{"code":%q}`, code) }

	handler := api.routes()
	callMethod := func(method, action, auth, payload string, status int) *httptest.ResponseRecorder {
		t.Helper()
		request := httptest.NewRequest(method, "/api/activities/"+id+"/"+action, strings.NewReader(payload))
		if auth != "" {
			request.Header.Set("Authorization", "tma "+auth)
		}
		request.Header.Set("Content-Type", "application/json")
		reply := httptest.NewRecorder()
		handler.ServeHTTP(reply, request)
		if reply.Code != status {
			t.Fatalf("got status %d, want %d, response %s", reply.Code, status, reply.Body.String())
		}
		return reply
	}

	call := func(action, auth, payload string, status int) *httptest.ResponseRecorder {
		t.Helper()
		return callMethod(http.MethodPut, action, auth, payload, status)
	}

	call("registration", "", "", http.StatusUnauthorized)
	call("registration", strings.Replace(student, "42", "99", 1), "", http.StatusUnauthorized)
	call("registration", testInitData(now.Add(-2*time.Hour), token, 42), "", http.StatusUnauthorized)
	call("checkin", student, body(code), http.StatusConflict)

	original := call("registration", student, "", http.StatusOK)
	now = now.Add(time.Minute)
	repeat := call("registration", student, "", http.StatusOK)
	if repeat.Body.String() != original.Body.String() {
		t.Fatal("registration retry changed the timestamp")
	}
	callMethod(http.MethodDelete, "registration", "", "", http.StatusUnauthorized)
	callMethod(http.MethodDelete, "registration", other, "", http.StatusOK)
	if got := api.store.Get(42, id); got.RegisteredAt == nil {
		t.Fatal("cancellation affected a different user")
	}
	canceled := callMethod(http.MethodDelete, "registration", student, "", http.StatusOK)
	if canceled.Body.String() != "{}\n" {
		t.Fatalf("expected empty progress, got %s", canceled.Body)
	}
	callMethod(http.MethodDelete, "registration", student, "", http.StatusOK)
	call("checkin", student, body(code), http.StatusConflict)
	api.store, err = activity.OpenStore(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := api.store.Get(42, id); got.RegisteredAt != nil {
		t.Fatal("registration returned after reopening the store")
	}
	call("registration", student, "", http.StatusOK)

	call("checkin", student, body(code)+` {}`, http.StatusBadRequest)
	call("checkin", student, body(checkin.Issue(secret, "other-event", now.Add(time.Minute))), http.StatusUnprocessableEntity)
	call("checkin", student, body(checkin.Issue(secret, id, now.Add(-time.Minute))), http.StatusUnprocessableEntity)
	call("checkin", other, body(code), http.StatusConflict)
	checked := call("checkin", student, body(code), http.StatusOK)
	var progress activity.Progress
	if err := json.Unmarshal(checked.Body.Bytes(), &progress); err != nil || progress.RegisteredAt == nil || progress.CheckedInAt == nil {
		t.Fatalf("expected registration and check-in timestamps: %s (%v)", checked.Body.String(), err)
	}

	callMethod(http.MethodDelete, "registration", student, "", http.StatusConflict)

	now = now.Add(2 * time.Hour)
	api.store, err = activity.OpenStore(stateFile)
	if err != nil {
		t.Fatal(err)
	}
	reloaded := call("checkin", testInitData(now, token, 42), body(code), http.StatusOK)
	if reloaded.Body.String() != checked.Body.String() {
		t.Fatal("stored check-in changed after reopen and retry")
	}
	call("registration", testInitData(now, token, 43), "", http.StatusConflict)
	if got := api.store.Get(43, id); got.RegisteredAt != nil {
		t.Fatal("progress leaked across users")
	}
}

func TestActivityWindowsDependOnStartTime(t *testing.T) {
	api := &server{}
	start := time.Date(2026, 12, 13, 15, 0, 0, 0, time.UTC)
	item := activity.Activity{StartsAt: start}

	if api.checkInOpen(item, start.Add(-30*time.Minute-time.Second)) ||
		!api.checkInOpen(item, start.Add(-30*time.Minute)) {
		t.Fatal("check-in must open 30 minutes before the start")
	}
	lastMinute := start.Add(89 * time.Minute)
	if !api.registrationOpen(item, lastMinute) || !api.checkInOpen(item, lastMinute) {
		t.Fatal("registration and check-in must be available before the cutoff")
	}
	cutoff := start.Add(90 * time.Minute)
	if api.registrationOpen(item, cutoff) || api.checkInOpen(item, cutoff) {
		t.Fatal("registration and check-in must close 90 minutes from the start")
	}
}

func testInitData(now time.Time, token string, id int64) string {
	return testInitDataForUser(now, token, fmt.Sprintf(`{"id":%d,"first_name":"Student"}`, id))
}

func testInitDataForUser(now time.Time, token, user string) string {
	authDate := fmt.Sprint(now.Unix())
	checkString := "auth_date=" + authDate + "\nquery_id=test\nuser=" + user
	secret := hmac.New(sha256.New, []byte("WebAppData"))
	secret.Write([]byte(token))
	hash := hmac.New(sha256.New, secret.Sum(nil))
	hash.Write([]byte(checkString))
	return url.Values{
		"user": {user}, "auth_date": {authDate}, "query_id": {"test"}, "hash": {hex.EncodeToString(hash.Sum(nil))},
	}.Encode()
}
