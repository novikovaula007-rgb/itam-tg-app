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
	"itatmisis-bot-extended/backend/internal/recommendation"
)

func TestRecommendationFeedsRankAndRespectVisibility(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "recommendations-test-token"
	dir := t.TempDir()
	profiles, err := profile.OpenStore(filepath.Join(dir, "profiles"))
	if err != nil {
		t.Fatal(err)
	}
	refs, err := profile.NewReferences("recommendations-profile-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	progress, err := activity.OpenStore(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	for id, p := range map[int64]profile.Profile{
		42: {DisplayName: "Self", Interests: []string{"Дизайн", "Go"}, Discoverable: true},
		43: {DisplayName: "Shared", Bio: "PRIVATE_BIO", Discoverable: true},
		44: {DisplayName: "Mentor", Interests: []string{"дизайн"}, Skills: []string{"go"}, AvailableToMentor: true, Discoverable: true},
		45: {DisplayName: "Hidden", Interests: []string{"Дизайн"}, AvailableToMentor: true},
		46: {DisplayName: "Unrelated", Discoverable: true},
	} {
		if err := profiles.Save(id, p); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []int64{42, 43, 45} {
		if _, err := progress.Record(id, "hack-night", now, false, activity.RegistrantIdentity{}); err != nil {
			t.Fatal(err)
		}
	}
	catalog, err := activity.NewCatalog([]activity.Activity{
		{ID: "hack-night", Kind: "event", Title: "Хакатон", Description: "Встреча", Location: "Онлайн",
			StartsAt: now.AddDate(0, 0, 2)},
		{ID: "go-basics", Kind: "course", Title: "Основы Go", Description: "Занятие", Location: "Онлайн",
			Topics: []string{"Go"}, StartsAt: now.AddDate(0, 0, 5)},
		{ID: "career-meetup", Kind: "event", Title: "Карьера", Description: "Встреча", Location: "Онлайн",
			StartsAt: now.AddDate(0, 0, 8)},
		{ID: "design-workshop", Kind: "course", Title: "Дизайн", Description: "Занятие", Location: "Онлайн",
			Topics: []string{"Дизайн"}, StartsAt: now.AddDate(0, 0, 10)},
		{
			ID: "design-event", Kind: "event", Title: "Проекты", Description: "Встреча", Location: "Онлайн",
			Topics: []string{"ДИЗАЙН"}, StartsAt: now.AddDate(0, 0, 20),
		}, {
			ID: "past-course", Kind: "course", Title: "Прошлый курс", Description: "Встреча", Location: "Онлайн",
			Topics: []string{"Дизайн"}, StartsAt: now.Add(-2 * time.Hour),
		}})
	if err != nil {
		t.Fatal(err)
	}
	s := &server{
		config: Config{BotToken: token, Profiles: profiles, ProfileReferences: refs}, catalog: catalog, store: progress,
		now: func() time.Time { return now },
	}
	handler := s.routes()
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
			t.Fatalf("%s: got HTTP %d, want %d with no-store: %s", path, w.Code, want, w.Body)
		}
		return w.Body.String()
	}
	const endpoint = "/api/recommendations/"
	viewer := testInitData(now, token, 42)
	call(http.MethodGet, endpoint+"people", "", "", http.StatusUnauthorized)
	call(http.MethodGet, endpoint+"unknown", viewer, "", http.StatusNotFound)
	for feed, ids := range map[string][]string{
		"events": {"design-event", "career-meetup"}, "courses": {"go-basics", "design-workshop"},
	} {
		var items []suggestedActivity
		body := call(http.MethodGet, endpoint+feed, viewer, "", http.StatusOK)
		if err := json.Unmarshal([]byte(body), &items); err != nil || len(items) != len(ids) {
			t.Fatalf("unexpected %s feed: %s", feed, body)
		}
		for i, id := range ids {
			if items[i].Activity.ID != id || items[i].Reason == "" {
				t.Fatalf("unexpected %s ranking: %s", feed, body)
			}
		}
	}
	peopleFeed := func(feed string, names ...string) {
		t.Helper()
		body := call(http.MethodGet, endpoint+feed, viewer, "", http.StatusOK)
		var people []recommendation.Person
		if err := json.Unmarshal([]byte(body), &people); err != nil || len(people) != len(names) {
			t.Fatalf("unexpected %s feed: %s", feed, body)
		}
		for i, name := range names {
			if people[i].DisplayName != name || people[i].ProfileRef == "" ||
				(people[i].Reason == "" && !strings.HasPrefix(people[i].ProfileRef, "mentor-")) {
				t.Fatalf("unexpected %s ranking: %s", feed, body)
			}
			card := call(http.MethodGet, "/api/profiles/"+people[i].ProfileRef, viewer, "", http.StatusOK)
			if !strings.Contains(card, name) || strings.Contains(card, "PRIVATE_BIO") {
				t.Fatalf("unexpected public profile: %s", card)
			}
		}
		for _, forbidden := range []string{"PRIVATE_BIO", "hack-night", "registeredAt", "checkedInAt", "userId", "Hidden"} {
			if strings.Contains(body, forbidden) {
				t.Fatalf("unexpected private data in %s: %s", feed, body)
			}
		}
	}
	peopleFeed("people", "Shared", "Mentor")
	peopleFeed("mentors", "Mentor", "Александр Никс", "Александр Шубкин")
	call(http.MethodPut, "/api/profile", testInitData(now, token, 43), `{"displayName":"Shared","discoverable":false}`, http.StatusOK)
	peopleFeed("people", "Mentor")
}
