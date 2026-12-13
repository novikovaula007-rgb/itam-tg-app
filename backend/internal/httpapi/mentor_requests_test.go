package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
)

func TestMentorRequestPersistenceAndAccess(t *testing.T) {
	now := time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)
	const token = "mentor-test-token"
	profiles, err := profile.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := profiles.Save(43, profile.Profile{DisplayName: "Mentor", Discoverable: true, AvailableToMentor: true,
		TelegramUsername: "mentor_private", WelcomeConfirmed: true}); err != nil {
		t.Fatal(err)
	}
	if err := profiles.Save(42, profile.Profile{DisplayName: "Applicant Profile", FullName: "Private Applicant Name", StudyGroup: "БИВТ-24-1"}); err != nil {
		t.Fatal(err)
	}
	refs, err := profile.NewReferences("mentor-request-test-key")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "requests.json")
	store, err := OpenMentorRequests(path)
	if err != nil {
		t.Fatal(err)
	}
	adminStore, err := OpenAdminStore(filepath.Join(t.TempDir(), "admin.json"), activity.Catalog{})
	if err != nil {
		t.Fatal(err)
	}
	api := &server{
		config: Config{BotToken: token, Profiles: profiles, ProfileReferences: refs, MentorRequests: store,
			AdminTelegramIDs: []int64{45}, AdminStore: adminStore},
		now: func() time.Time { return now },
	}
	handler := api.routes()
	call := func(method, route, payload string, user int64, status int, result any) string {
		t.Helper()
		r := httptest.NewRequest(method, route, strings.NewReader(payload))
		if user == 42 {
			r.Header.Set("Authorization", "tma "+testInitDataForUser(now, token, `{"id":42,"first_name":"Telegram Applicant","username":"signed_applicant"}`))
		} else if user != 0 {
			r.Header.Set("Authorization", "tma "+testInitData(now, token, user))
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, route, w.Code, status, w.Body)
		}
		if result != nil {
			if err := json.Unmarshal(w.Body.Bytes(), result); err != nil {
				t.Fatal(err)
			}
		}
		return w.Body.String()
	}

	const list = "/api/mentor-requests"
	ref := refs.Seal(43)
	const application = `{"name":"Applicant","topic":"Go review","contact":"@applicant"}`
	call(http.MethodPut, list+"/"+ref, application, 0, http.StatusUnauthorized, nil)
	call(http.MethodPut, list+"/"+ref, application, 43, http.StatusForbidden, nil)
	call(http.MethodPut, list+"/"+ref, application, 42, http.StatusOK, nil)
	call(http.MethodPut, list+"/"+refs.Seal(43), `{"name":"Applicant","topic":"Duplicate"}`, 42, http.StatusOK, nil)
	call(http.MethodPut, list+"/example-sasha", application, 42, http.StatusNotFound, nil)
	call(http.MethodPut, list+"/mentor-alexander-niks", application, 42, http.StatusOK, nil)
	if err := store.save(mentorRequest{ApplicantID: 42, Recipient: "example-sasha", MentorName: "Саша", Topic: "Old sample request", CreatedAt: now}); err != nil {
		t.Fatal(err)
	}

	reopened, err := OpenMentorRequests(path)
	if err != nil {
		t.Fatal(err)
	}
	api.config.MentorRequests = reopened
	var outgoing struct{ Incoming, Outgoing []mentorRequestView }
	body := call(http.MethodGet, list, "", 42, http.StatusOK, &outgoing)
	if strings.Contains(body, "@applicant") || strings.Contains(body, `"contact"`) {
		t.Fatalf("retired contact field appeared in requests: %s", body)
	}
	if len(outgoing.Incoming) != 0 || len(outgoing.Outgoing) != 2 {
		t.Fatalf("unexpected sender list: %+v", outgoing)
	}
	linked := slices.IndexFunc(outgoing.Outgoing, func(item mentorRequestView) bool { return item.Name == "Mentor" })
	if linked < 0 {
		t.Fatalf("linked mentor is missing: %+v", outgoing)
	}
	if got := outgoing.Outgoing[linked]; got.Topic != "Go review" || got.Status != mentorPending || got.Name != "Mentor" {
		t.Fatalf("unexpected outgoing request: %+v", got)
	}
	var card publicProfile
	call(http.MethodGet, "/api/profiles/"+outgoing.Outgoing[linked].ProfileRef, "", 42, http.StatusOK, &card)
	if !card.CanApply || !card.MentorRequestSent || card.TelegramUsername != "" {
		t.Fatalf("new profile reference did not retain application status: %+v", card)
	}
	card = publicProfile{}
	call(http.MethodGet, "/api/profiles/mentor-alexander-niks", "", 42, http.StatusOK, &card)
	if !card.CanApply || !card.MentorRequestSent || card.TelegramUsername != "" || !slices.ContainsFunc(outgoing.Outgoing, func(item mentorRequestView) bool {
		return item.ProfileRef == "mentor-alexander-niks" && item.Name == "Александр Никс"
	}) {
		t.Fatalf("managed mentor request did not persist correctly: %+v, %+v", card, outgoing)
	}
	var incoming struct{ Incoming, Outgoing []mentorRequestView }
	call(http.MethodGet, list, "", 43, http.StatusOK, &incoming)
	if len(incoming.Outgoing) != 0 || len(incoming.Incoming) != 1 ||
		incoming.Incoming[0].Status != mentorPending || incoming.Incoming[0].Name != "Applicant" {
		t.Fatalf("unexpected recipient list: %+v", incoming)
	}
	var unrelated struct{ Incoming, Outgoing []mentorRequestView }
	call(http.MethodGet, list, "", 44, http.StatusOK, &unrelated)
	if len(unrelated.Incoming) != 0 || len(unrelated.Outgoing) != 0 {
		t.Fatalf("request exposed to unrelated user: %+v", unrelated)
	}
	const adminRoute = "/api/admin/mentor-requests"
	call(http.MethodGet, adminRoute, "", 42, http.StatusForbidden, nil)
	call(http.MethodGet, adminRoute, "", 43, http.StatusForbidden, nil)
	var adminList []adminMentorRequestView
	call(http.MethodGet, adminRoute, "", 45, http.StatusOK, &adminList)
	if len(adminList) != 2 || adminList[0].TelegramID != "42" || adminList[0].FullName != "Private Applicant Name" ||
		adminList[0].StudyGroup != "БИВТ-24-1" || adminList[0].TelegramNick != "signed_applicant" ||
		adminList[0].TelegramName != "Telegram Applicant" || adminList[0].MentorName == "" {
		t.Fatalf("unexpected admin request list: %+v", adminList)
	}

	linkedRequest, managedRequest := adminRoute+"/42/43", adminRoute+"/42/mentor-alexander-niks"
	call(http.MethodPatch, linkedRequest, `{"status":"accepted"}`, 42, http.StatusForbidden, nil)
	call(http.MethodPatch, linkedRequest, `{"status":"withdrawn"}`, 45, http.StatusBadRequest, nil)
	call(http.MethodPatch, linkedRequest, `{"status":"accepted"}`, 45, http.StatusOK, nil)
	call(http.MethodPatch, managedRequest, `{"status":"rejected"}`, 45, http.StatusOK, nil)
	call(http.MethodPatch, managedRequest, `{"status":"accepted"}`, 45, http.StatusConflict, nil)
	call(http.MethodGet, list, "", 42, http.StatusOK, &outgoing)
	if !slices.ContainsFunc(outgoing.Outgoing, func(item mentorRequestView) bool { return item.Name == "Mentor" && item.Status == mentorAccepted }) ||
		!slices.ContainsFunc(outgoing.Outgoing, func(item mentorRequestView) bool {
			return item.Name == "Александр Никс" && item.Status == mentorRejected
		}) {
		t.Fatalf("admin decisions missing from applicant history: %+v", outgoing)
	}
	call(http.MethodDelete, list+"/"+ref, "", 0, http.StatusUnauthorized, nil)
	call(http.MethodDelete, list+"/"+ref, "", 44, http.StatusNotFound, nil)
	call(http.MethodDelete, list+"/"+refs.Seal(43), "", 42, http.StatusOK, nil)
	call(http.MethodDelete, list+"/"+ref, "", 42, http.StatusOK, nil)
	call(http.MethodDelete, list+"/mentor-alexander-niks", "", 42, http.StatusConflict, nil)
	call(http.MethodPatch, linkedRequest, `{"status":"accepted"}`, 45, http.StatusConflict, nil)

	api.config.MentorRequests, err = OpenMentorRequests(path)
	if err != nil {
		t.Fatal(err)
	}
	call(http.MethodGet, list, "", 42, http.StatusOK, &outgoing)
	call(http.MethodGet, list, "", 43, http.StatusOK, &incoming)
	call(http.MethodGet, adminRoute, "", 45, http.StatusOK, &adminList)
	if len(outgoing.Outgoing) != 2 || !slices.ContainsFunc(outgoing.Outgoing, func(item mentorRequestView) bool { return item.Status == mentorWithdrawn }) ||
		len(incoming.Incoming) != 1 || incoming.Incoming[0].Status != mentorWithdrawn ||
		!slices.ContainsFunc(adminList, func(item adminMentorRequestView) bool { return item.Status == mentorWithdrawn }) {
		t.Fatalf("withdrawn request missing after restart: sender %+v, mentor %+v, admin %+v", outgoing, incoming, adminList)
	}
}
