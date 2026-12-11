package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/recommendation"
)

func TestProfileSearchFiltersAndProtectsPrivateProfiles(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	const token = "profile-search-test-token"
	profiles, err := profile.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	refs, err := profile.NewReferences("profile-search-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	for id, p := range map[int64]profile.Profile{
		42: {DisplayName: "Сам пользователь", Skills: []string{"Figma"}, Discoverable: true},
		43: {DisplayName: "Семён", Interests: []string{"Дизайн"}, Skills: []string{"Figma"}, Bio: "PRIVATE_BIO", Discoverable: true},
		44: {DisplayName: "Рита", Skills: []string{"Figma"}, AvailableToMentor: true, Discoverable: true},
		45: {DisplayName: "Скрытый ментор", Skills: []string{"Figma"}, AvailableToMentor: true},
	} {
		if err := profiles.Save(id, p); err != nil {
			t.Fatal(err)
		}
	}
	s := &server{
		config: Config{BotToken: token, Profiles: profiles, ProfileReferences: refs},
		now:    func() time.Time { return now },
	}
	handler := s.routes()
	auth := "tma " + testInitData(now, token, 42)
	get := func(path, authorization string, want int) string {
		t.Helper()
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Authorization", authorization)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("got HTTP %d, want %d with no-store: %s", w.Code, want, w.Body)
		}
		return w.Body.String()
	}
	const endpoint = "/api/search/profiles?"
	search := func(query, kind string, names ...string) []recommendation.Person {
		t.Helper()
		path := endpoint + url.Values{"q": {query}, "kind": {kind}}.Encode()
		body := get(path, auth, http.StatusOK)
		var results []recommendation.Person
		if err := json.Unmarshal([]byte(body), &results); err != nil || len(results) != len(names) {
			t.Fatalf("unexpected search results: %s", body)
		}
		for i, name := range names {
			if results[i].DisplayName != name || results[i].ProfileRef == "" {
				t.Fatalf("unexpected profile: %s", body)
			}
		}
		if strings.Contains(body, "PRIVATE_BIO") || strings.Contains(body, "userId") || strings.Contains(body, "username") {
			t.Fatalf("private data in search results: %s", body)
		}
		return results
	}
	get(endpoint+"q=Figma", "", http.StatusUnauthorized)
	get(endpoint+"q=a", auth, http.StatusBadRequest)
	get(endpoint+"q=Figma&kind=bad", auth, http.StatusBadRequest)
	search("Figma", "people", "Рита", "Семён")
	search("дизайн figma", "people", "Семён")
	search("PRIVATE_BIO", "people")
	mentor := search("FIGMA", "mentors", "Рита")[0]
	if !mentor.AvailableToMentor {
		t.Fatal("mentor result omitted mentor status")
	}
	person := search("СЕМЕН", "", "Семён")[0]
	if body := get("/api/profiles/"+person.ProfileRef, auth, http.StatusOK); !strings.Contains(body, "Семён") {
		t.Fatalf("search result cannot open the profile: %s", body)
	}
	search("Старк", "people")
	s.config.RecommendationExamples = true
	search("Старк", "people", "Тони Старк")
	search("Старк", "mentors")
}
