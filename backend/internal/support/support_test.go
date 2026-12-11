package support

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOpenRouterOnlyReceivesPreparedFAQ(t *testing.T) {
	const privateText = "test-user@example.invalid"
	const catalogText = "catalog-private-test-sentinel"
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	catalog := activity.Demo(now)
	catalog.Activities[0].Description = catalogText
	s, err := New(catalog, false, Settings{Provider: "openrouter-test", Key: "api-test-key", Model: "test-model"})
	if err != nil {
		t.Fatal(err)
	}
	var body string
	status := http.StatusOK
	s.ai.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		if r.URL.String() != openRouterURL || r.Header.Get("Authorization") != "Bearer api-test-key" {
			t.Fatal("unexpected OpenRouter URL or authorization")
		}
		data, err := io.ReadAll(r.Body)
		body = string(data)
		response := `{"choices":[{"message":{"content":"Ответ модели"},"finish_reason":"stop"}]}`
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(response))}, err
	})
	answer := s.Ask(t.Context(), "Как записаться? Мой адрес: "+privateText, now)
	if !answer.AI || answer.Text != "Ответ модели" || answer.Links[0] != catalogLink {
		t.Fatalf("expected generated answer with a known link, got %+v", answer)
	}
	for _, value := range []string{privateText, catalogText, "Мой адрес"} {
		if strings.Contains(body, value) {
			t.Fatalf("unexpected data in OpenRouter request: %q", value)
		}
	}
	for _, value := range []string{topics[2].prompt, `"data_collection":"deny"`, `"zdr":true`} {
		if !strings.Contains(body, value) {
			t.Fatalf("missing expected field or prompt: %q", value)
		}
	}

	s.ai.nextCall = time.Time{}
	status = http.StatusServiceUnavailable
	answer = s.Ask(t.Context(), "Как записаться?", now)
	if answer.AI || answer.Text != topics[2].answer.Text {
		t.Fatalf("expected fallback when upstream is unavailable, got %+v", answer)
	}
}

func TestSelfHostedUsesCatalogAndQuestion(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	catalog := activity.Demo(now)
	settings := Settings{Provider: "self-hosted", Model: "test-model", LocalURL: "https://model.example.invalid/v1/chat/completions"}
	if _, err := New(catalog, false, settings); err == nil {
		t.Fatal("self-hosted support requires a privacy policy URL")
	}
	settings.PrivacyURL = "https://example.invalid/privacy"
	s, err := New(catalog, false, settings)
	if err != nil {
		t.Fatal(err)
	}
	const question = "Сколько длится Хакатон ITAM?"
	s.ai.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		defer r.Body.Close()
		data, err := io.ReadAll(r.Body)
		if r.URL.String() != settings.LocalURL || !strings.Contains(string(data), question) || !strings.Contains(string(data), "Точка кипения") {
			t.Fatal("request does not include the expected question and catalog context")
		}
		response := `{"choices":[{"message":{"content":"Два часа"},"finish_reason":"stop"}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(response))}, err
	})
	answer := s.Ask(t.Context(), question, now)
	if !answer.AI || answer.Text != "Два часа" || len(answer.Links) != 1 || answer.Links[0].Path != "#activity/hack-night" {
		t.Fatalf("expected a model answer and a link to the activity, got %+v", answer)
	}
}

func TestCurrentMiniAppInstructions(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	s, err := New(activity.Demo(now), false, Settings{Provider: "openrouter-test", Key: "test-key", Model: "test-model"})
	if err != nil {
		t.Fatal(err)
	}
	s.ai.http.Transport = roundTripFunc(func(*http.Request) (*http.Response, error) {
		panic("verified navigation must use the current knowledge base")
	})
	cases := []struct {
		question string
		path     string
		text     string
	}{
		{"Где в Telegram найти ИИ-помощника?", "#support", "центр"},
		{"Как посмотреть историю сообщений помощника?", "#support", "20 сообщений"},
		{"Как открыть Mini App?", "#support", "Открыть ITAM"},
		{"Где официальная менторская программа?", "#services", "верхней панели"},
		{"Где искать наставника?", "#recommendations/mentors", "Могу быть наставником"},
		{"Как найти людей по навыкам?", "#catalog", "двух символов"},
		{"Почему я не вижу свой профиль в ленте рекомендаций?", "#profile", "других участников"},
		{"Как показывать контакты в открытом профиле?", "#profile", "Показывать контакты в открытом профиле"},
		{"Как написать ментору?", "#recommendations/people", "Отправить сообщение"},
		{"Как включить получение сообщений?", "#profile", "Получать сообщения от участников"},
		{"В Telegram не пришла копия сообщения", "#notifications", "колокольчик"},
		{"Почему нельзя написать тестовому профилю?", "#recommendations", "не принимают сообщения"},
		{"Как сканировать QR-код?", "#catalog", "Сканировать QR"},
	}
	for _, tc := range cases {
		t.Run(tc.question, func(t *testing.T) {
			answer := s.Ask(t.Context(), tc.question, now)
			if answer.AI || len(answer.Links) == 0 || answer.Links[0].Path != tc.path || !strings.Contains(answer.Text, tc.text) {
				t.Fatalf("unexpected answer: %+v", answer)
			}
		})
	}
}

func TestScheduleReadsCurrentCatalogAndRespectsDate(t *testing.T) {
	now := time.Date(2026, 12, 11, 22, 0, 0, 0, time.UTC)
	items := []activity.Activity{
		{ID: "ended", Kind: "event", Title: "Прошедшая встреча", Description: "Описание", Location: "Онлайн", StartsAt: now.Add(-time.Hour), EndsAt: now.Add(-time.Minute)},
		{ID: "today", Kind: "event", Title: "Сегодняшняя встреча", Description: "Описание", Location: "Онлайн", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)},
		{ID: "tomorrow", Kind: "event", Title: "Завтрашняя встреча", Description: "Описание", Location: "Онлайн", StartsAt: now.Add(24 * time.Hour), EndsAt: now.Add(25 * time.Hour)},
	}
	catalog, err := activity.NewCatalog(items)
	if err != nil {
		t.Fatal(err)
	}
	s, err := New(catalog, false, Settings{})
	if err != nil {
		t.Fatal(err)
	}
	for question, want := range map[string]string{
		"Какие мероприятия в каталоге сегодня?": "#activity/today",
		"Расписание каталога на завтра":         "#activity/tomorrow",
	} {
		answer := s.Ask(t.Context(), question, now)
		if len(answer.Links) != 1 || answer.Links[0].Path != want || strings.Contains(answer.Text, "Прошедшая встреча") {
			t.Fatalf("%q: unexpected schedule: %+v", question, answer)
		}
	}
}
