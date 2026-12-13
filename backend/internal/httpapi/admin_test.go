package httpapi

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
)

func TestAdminCatalogAndMentors(t *testing.T) {
	const token = "test-token"
	now := time.Date(2026, 12, 12, 17, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	catalog, err := activity.NewCatalog([]activity.Activity{
		{ID: "original", Kind: "event", Title: "Встреча", Description: "Описание", Location: "Онлайн", CoverURL: "/events/meeting.jpg",
			StartsAt: now.Add(time.Hour), OrganizerTelegramID: 47},
	})
	if err != nil {
		t.Fatal(err)
	}
	state, err := activity.OpenStore(filepath.Join(dir, "progress.json"))
	if err != nil {
		t.Fatal(err)
	}
	profiles, err := profile.OpenStore(filepath.Join(dir, "profiles"))
	if err != nil {
		t.Fatal(err)
	}
	adminPath := filepath.Join(dir, "admin.json")
	data, err := OpenAdminStore(adminPath, catalog)
	if err != nil {
		t.Fatal(err)
	}
	api := &server{
		config:  Config{BotToken: token, AdminTelegramIDs: []int64{42, 48}, AdminStore: data, Profiles: profiles},
		catalog: catalog, store: state, now: func() time.Time { return now },
	}
	handler := api.routes()

	admin := testInitData(now, token, 42)
	secondAdmin := testInitData(now, token, 48)
	other := testInitDataForUser(now, token, `{"id":43,"first_name":"Student","username":"stopteIka"}`)
	call := func(method, path, auth, payload string, want int) string {
		t.Helper()
		request := httptest.NewRequest(method, "/api"+path, strings.NewReader(payload))
		request.Header.Set("X-Demo-User", "42")
		request.Header.Set("Content-Type", "application/json")
		if auth != "" {
			request.Header.Set("Authorization", "tma "+auth)
		}
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != want {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, recorder.Code, want, recorder.Body.String())
		}
		return recorder.Body.String()
	}
	call(http.MethodGet, "/admin", "", "", http.StatusForbidden)
	call(http.MethodGet, "/admin", other, "", http.StatusForbidden)
	call(http.MethodGet, "/admin", secondAdmin, "", http.StatusOK)
	call(http.MethodPut, "/admin/activities/original", other, "{}", http.StatusForbidden)
	call(http.MethodPost, "/admin/mentors", other, "{}", http.StatusForbidden)
	call(http.MethodGet, "/admin", admin+"&tampered=1", "", http.StatusForbidden)
	if body := call(http.MethodGet, "/admin/access", other, "", http.StatusOK); !strings.Contains(body, `"allowed":false`) {
		t.Fatalf("admin link exposed to another account: %s", body)
	}
	if body := call(http.MethodGet, "/admin/access", admin, "", http.StatusOK); !strings.Contains(body, `"allowed":true`) {
		t.Fatalf("admin link hidden from its owner: %s", body)
	}

	payload := `{"kind":"course","title":"Новый курс","description":"Детали","location":"Онлайн","startsAt":"2026-12-15T18:00:00+03:00"}`
	var created activity.Activity
	if err := json.Unmarshal([]byte(call(http.MethodPost, "/admin/activities", admin, payload, http.StatusOK)), &created); err != nil {
		t.Fatal(err)
	}
	draft := `{"kind":"course","title":"Курс без описания","provisional":true,"startsAt":"2026-12-01T18:00:00+03:00"}`
	var provisional activity.Activity
	if err := json.Unmarshal([]byte(call(http.MethodPost, "/admin/activities", admin, draft, http.StatusOK)), &provisional); err != nil {
		t.Fatal(err)
	}
	if !provisional.Provisional || provisional.Description != "" || provisional.Location != "" {
		t.Fatalf("unexpected provisional course: %+v", provisional)
	}
	if !api.registrationOpen(provisional, now) || api.checkInOpen(provisional, provisional.StartsAt) {
		t.Fatal("provisional course must accept registrations without opening check-in")
	}
	call(http.MethodPut, "/admin/activities/"+provisional.ID, admin, payload, http.StatusOK)
	if confirmed, ok := api.currentCatalog().Get(provisional.ID); !ok || confirmed.Provisional {
		t.Fatal("admin could not confirm a course date")
	}
	call(http.MethodPut, "/activities/"+created.ID+"/registration", other, "", http.StatusOK)
	if body := call(http.MethodGet, "/admin", admin, "", http.StatusOK); !strings.Contains(body, `"registrations":1`) {
		t.Fatalf("registration missing: %s", body)
	}
	call(http.MethodPut, "/admin/activities/"+created.ID, admin, strings.Replace(payload, "Новый курс", "Обновлённый курс", 1), http.StatusOK)
	eventUpdate := strings.ReplaceAll(strings.Replace(payload, "course", "event", 1), "Онлайн", "Б-734")
	call(http.MethodPut, "/admin/activities/original", admin, eventUpdate, http.StatusOK)
	if body := call(http.MethodGet, "/activities", other, "", http.StatusOK); !strings.Contains(body, "Обновлённый курс") || !strings.Contains(body, "registeredAt") {
		t.Fatalf("activity edit or existing registration lost: %s", body)
	}
	call(http.MethodDelete, "/activities/"+created.ID+"/registration", other, "", http.StatusOK)
	if body := call(http.MethodGet, "/admin", admin, "", http.StatusOK); strings.Contains(body, `"registrations":1`) {
		t.Fatalf("cancelled registration still counted: %s", body)
	}

	rosterPath := "/admin/activities/" + created.ID + "/registrations"
	call(http.MethodGet, rosterPath, other, "", http.StatusForbidden)
	call(http.MethodGet, rosterPath, "", "", http.StatusForbidden)
	call(http.MethodGet, rosterPath+".xlsx", other, "", http.StatusForbidden)
	call(http.MethodGet, rosterPath+".xlsx", "", "", http.StatusForbidden)
	call(http.MethodGet, "/admin/activities/missing/registrations.xlsx", admin, "", http.StatusNotFound)
	call(http.MethodGet, "/admin/activities/missing/registrations", admin, "", http.StatusNotFound)
	if body := call(http.MethodGet, rosterPath, admin, "", http.StatusOK); strings.TrimSpace(body) != "[]" {
		t.Fatalf("cancelled registration appeared in roster: %s", body)
	}
	assertRegistrationWorkbook(t, call(http.MethodGet, rosterPath+".xlsx", admin, "", http.StatusOK),
		"Курс · Обновлённый курс", [][3]string{{"ФИО", "Учебная группа", "Telegram-ник"}})
	for user, p := range map[int64]profile.Profile{
		43: {DisplayName: "Открытый профиль", TelegramUsername: "public_name", Discoverable: true, ShareContacts: true, Contacts: "do not expose"},
		44: {DisplayName: "Только имя", TelegramUsername: "private_nick", Discoverable: true},
		45: {DisplayName: "Скрытое имя", FullName: "Иванова Анна", StudyGroup: "БИВТ-24-1", TelegramUsername: "hidden_nick", ShareContacts: true},
	} {
		if err := profiles.Save(user, p); err != nil {
			t.Fatal(err)
		}
	}
	for _, user := range []int64{43, 44, 47} {
		if _, err := state.Record(user, created.ID, now, false, activity.RegistrantIdentity{}); err != nil {
			t.Fatal(err)
		}
	}
	hidden := testInitDataForUser(now, token, `{"id":45,"first_name":"Student","username":"hidden_nick"}`)
	call(http.MethodPut, "/activities/"+created.ID+"/registration", hidden, "", http.StatusOK)
	telegramOnly := testInitDataForUser(now, token, `{"id":46,"first_name":"Участник","last_name":"Телеграма","username":"unshared_nick"}`)
	registration := call(http.MethodPut, "/activities/"+created.ID+"/registration", telegramOnly, "", http.StatusOK)
	if strings.Contains(registration, "registrantName") || strings.Contains(registration, "unshared_nick") {
		t.Fatalf("registrant details leaked into public progress: %s", registration)
	}
	body := call(http.MethodGet, rosterPath, secondAdmin, "", http.StatusOK)
	if got, want := strings.TrimSpace(body), `[{"displayName":"Открытый профиль","telegramUsername":"public_name"},{"displayName":"Скрытое имя","fullName":"Иванова Анна","studyGroup":"БИВТ-24-1","telegramUsername":"hidden_nick"},{"displayName":"Только имя"},{"displayName":"Участник Телеграма","telegramUsername":"unshared_nick"},{"telegramId":"47"}]`; got != want {
		t.Fatalf("unexpected roster %s", got)
	}
	excel := httptest.NewRecorder()
	export := httptest.NewRequest(http.MethodGet, "/api"+rosterPath+".xlsx", nil)
	export.Header.Set("Authorization", "tma "+secondAdmin)
	handler.ServeHTTP(excel, export)
	if excel.Code != http.StatusOK || excel.Header().Get("Content-Type") != xlsxContentType ||
		excel.Header().Get("Cache-Control") != "no-store" ||
		!strings.Contains(excel.Header().Get("Content-Disposition"), "participants-"+created.ID+".xlsx") {
		t.Fatalf("unexpected Excel response: HTTP %d, headers %v", excel.Code, excel.Header())
	}
	assertRegistrationWorkbook(t, excel.Body.String(), "Курс · Обновлённый курс",
		[][3]string{{"ФИО", "Учебная группа", "Telegram-ник"}, {"", "", "@public_name"}, {"Иванова Анна", "БИВТ-24-1", "@hidden_nick"}, {}, {"", "", "@unshared_nick"}, {}})
	sends := 0
	api.config.SendTelegramDocument = func(_ context.Context, chatID int64, filename string, data []byte) error {
		sends++
		if chatID != 48 || filename != "participants-"+created.ID+".xlsx" || !bytes.Equal(data, excel.Body.Bytes()) {
			t.Fatalf("unexpected Telegram export for chat %d and file %q", chatID, filename)
		}
		return nil
	}
	call(http.MethodPost, rosterPath+".xlsx", other, "", http.StatusForbidden)
	call(http.MethodPost, rosterPath+".xlsx", "", "", http.StatusForbidden)
	call(http.MethodPost, "/admin/activities/missing/registrations.xlsx", secondAdmin, "", http.StatusNotFound)
	call(http.MethodPost, rosterPath+".xlsx", secondAdmin, `{"chat_id":42}`, http.StatusOK)
	if sends != 1 {
		t.Fatalf("expected one Telegram export, got %d", sends)
	}
	if err := profiles.Save(49, profile.Profile{DisplayName: "Пример", FullName: "=Имя & Фамилия", StudyGroup: "001"}); err != nil {
		t.Fatal(err)
	}
	if _, err := state.Record(49, "original", now, false, activity.RegistrantIdentity{}); err != nil {
		t.Fatal(err)
	}
	assertRegistrationWorkbook(t, call(http.MethodGet, "/admin/activities/original/registrations.xlsx", admin, "", http.StatusOK),
		"Событие · Новый курс", [][3]string{{"ФИО", "Учебная группа", "Telegram-ник"}, {"=Имя & Фамилия", "001"}})

	existing := testInitDataForUser(now, token, `{"id":47,"first_name":"Яна","last_name":"Новая","username":"legacy_nick"}`)
	call(http.MethodPatch, "/profile", existing, "", http.StatusOK)
	body = call(http.MethodGet, rosterPath, admin, "", http.StatusOK)
	if !strings.Contains(body, `"displayName":"Яна Новая","telegramUsername":"legacy_nick"`) || strings.Contains(body, "telegramId") {
		t.Fatalf("legacy registration did not recover its Telegram name: %s", body)
	}

	var mentor mentorCard
	if err := json.Unmarshal([]byte(call(http.MethodPost, "/admin/mentors", admin,
		`{"displayName":"Новый ментор","skills":["Kotlin"],"interests":[],"bio":"Backend","telegramUsername":"@mentor_test"}`,
		http.StatusOK)), &mentor); err != nil {
		t.Fatal(err)
	}

	api.config.AdminStore, err = OpenAdminStore(adminPath, catalog)
	if err != nil {
		t.Fatal(err)
	}
	persisted, ok := api.currentCatalog().Get(created.ID)
	if !ok || persisted.Title != "Обновлённый курс" {
		t.Fatal("edited activity was not persisted")
	}
	original, _ := api.currentCatalog().Get("original")
	if original.OrganizerTelegramID != 47 {
		t.Fatal("activity edit changed the organizer")
	}
	if original.Location != "Б-734" || original.CoverURL != "/events/meeting.jpg" {
		t.Fatal("editing the event location did not preserve the cover")
	}
	if body := call(http.MethodGet, "/search/profiles?kind=mentors&skill=Kotlin", other, "", http.StatusOK); !strings.Contains(body, mentor.ID) {
		t.Fatalf("new mentor was not found: %s", body)
	}
	if body := call(http.MethodGet, "/profiles/"+mentor.ID, other, "", http.StatusOK); strings.Contains(body, "mentor_test") || !strings.Contains(body, mentor.DisplayName) {
		t.Fatalf("new mentor card was not published: %s", body)
	}
	const listed = "mentor-alexander-niks"
	if body := call(http.MethodGet, "/search/profiles?kind=mentors&q=golang", other, "", http.StatusOK); !strings.Contains(body, listed) {
		t.Fatalf("existing mentor lost search aliases: %s", body)
	}
	if body := call(http.MethodGet, "/profiles/"+listed, other, "", http.StatusOK); !strings.Contains(body, "/mentors/alexander-niks.png") {
		t.Fatalf("existing mentor lost their photo: %s", body)
	}
	call(http.MethodDelete, "/admin/mentors/"+listed, other, "", http.StatusForbidden)
	call(http.MethodDelete, "/admin/mentors/"+listed, admin, "", http.StatusOK)
	call(http.MethodDelete, "/admin/mentors/"+listed, secondAdmin, "", http.StatusOK)
	call(http.MethodDelete, "/admin/mentors/"+mentor.ID, secondAdmin, "", http.StatusOK)

	call(http.MethodPut, "/profile", other, `{"displayName":"Ментор с профилем","discoverable":true,"availableToMentor":true}`, http.StatusOK)
	if body := call(http.MethodGet, "/admin", admin, "", http.StatusOK); !strings.Contains(body, "profile-43") {
		t.Fatalf("linked mentor is missing from admin overview: %s", body)
	}
	call(http.MethodDelete, "/admin/mentors/profile-43", admin, "", http.StatusOK)
	if body := call(http.MethodPut, "/profile", other, `{"displayName":"Участник с профилем","availableToMentor":true}`, http.StatusOK); !strings.Contains(body, `"availableToMentor":false`) || !strings.Contains(body, `"discoverable":true`) {
		t.Fatalf("stale profile edit restored mentoring or changed visibility: %s", body)
	}

	api.config.AdminStore, err = OpenAdminStore(adminPath, catalog)
	if err != nil {
		t.Fatal(err)
	}
	call(http.MethodGet, "/profiles/"+listed, other, "", http.StatusNotFound)
	call(http.MethodGet, "/profiles/"+mentor.ID, other, "", http.StatusNotFound)
	if body := call(http.MethodGet, "/recommendations/mentors", other, "", http.StatusOK); strings.Contains(body, listed) || strings.Contains(body, mentor.ID) || !strings.Contains(body, "mentor-alexander-shubkin") {
		t.Fatalf("unexpected mentors after deletion and restart: %s", body)
	}
	if body := call(http.MethodGet, "/search/profiles?kind=mentors&q=golang", other, "", http.StatusOK); strings.Contains(body, listed) {
		t.Fatalf("deleted mentor still appears in search: %s", body)
	}
	if body := call(http.MethodGet, "/admin", admin, "", http.StatusOK); strings.Contains(body, "profile-43") {
		t.Fatalf("linked mentor still appears in admin overview: %s", body)
	}

	api.config.Demo = true
	call(http.MethodGet, "/admin", "", "", http.StatusForbidden)
}

func assertRegistrationWorkbook(t *testing.T, data, title string, expected [][3]string) {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader([]byte(data)), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	sheet, err := reader.Open("xl/worksheets/sheet1.xml")
	if err != nil {
		t.Fatal(err)
	}
	defer sheet.Close()
	var workbook struct {
		Rows []struct {
			Cells []struct {
				Type  string `xml:"t,attr"`
				Value string `xml:"is>t"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := xml.NewDecoder(sheet).Decode(&workbook); err != nil {
		t.Fatal(err)
	}
	if len(workbook.Rows) < 2 || len(workbook.Rows[0].Cells) != 1 ||
		workbook.Rows[0].Cells[0].Type != "inlineStr" || workbook.Rows[0].Cells[0].Value != title {
		t.Fatalf("expected workbook title %q, got rows %+v", title, workbook.Rows)
	}
	rows := make([][3]string, 0, len(workbook.Rows)-1)
	for _, row := range workbook.Rows[1:] {
		if len(row.Cells) != 3 || row.Cells[0].Type != "inlineStr" || row.Cells[1].Type != "inlineStr" || row.Cells[2].Type != "inlineStr" {
			t.Fatalf("expected exactly three text cells: %+v", row.Cells)
		}
		rows = append(rows, [3]string{row.Cells[0].Value, row.Cells[1].Value, row.Cells[2].Value})
	}
	if !reflect.DeepEqual(rows, expected) {
		t.Fatalf("sheet rows = %+v, want %+v", rows, expected)
	}
}
