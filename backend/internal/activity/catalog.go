package activity

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"slices"
	"time"
)

var validID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,29}$`)

func ValidID(id string) bool { return validID.MatchString(id) }

type Activity struct {
	ID                  string    `json:"id"`
	Kind                string    `json:"kind"`
	Title               string    `json:"title"`
	Description         string    `json:"description"`
	Location            string    `json:"location"`
	Topics              []string  `json:"topics,omitempty"`
	Example             bool      `json:"example,omitempty"`
	StartsAt            time.Time `json:"startsAt"`
	EndsAt              time.Time `json:"endsAt"`
	OrganizerTelegramID int64     `json:"-"`
}

type Catalog struct {
	Activities []Activity
	byID       map[string]Activity
}

func Load(path string) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var entries []struct {
		Activity
		OrganizerTelegramID int64 `json:"organizerTelegramId"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return Catalog{}, err
	}
	activities := make([]Activity, 0, len(entries))
	for _, entry := range entries {
		item := entry.Activity
		item.OrganizerTelegramID = entry.OrganizerTelegramID
		activities = append(activities, item)
	}
	return NewCatalog(activities)
}

func NewCatalog(activities []Activity) (Catalog, error) {
	catalog := Catalog{Activities: append([]Activity{}, activities...), byID: make(map[string]Activity)}
	for _, item := range catalog.Activities {
		if !ValidID(item.ID) || (item.Kind != "event" && item.Kind != "course") ||
			item.Title == "" || item.Description == "" || item.Location == "" ||
			item.StartsAt.IsZero() || !item.EndsAt.After(item.StartsAt) || item.OrganizerTelegramID < 0 {
			return Catalog{}, fmt.Errorf("invalid activity %q", item.ID)
		}
		if _, exists := catalog.byID[item.ID]; exists {
			return Catalog{}, fmt.Errorf("duplicate activity %q", item.ID)
		}
		catalog.byID[item.ID] = item
	}
	slices.SortFunc(catalog.Activities, func(a, b Activity) int {
		return a.StartsAt.Compare(b.StartsAt)
	})
	return catalog, nil
}

func (c Catalog) Get(id string) (Activity, bool) {
	item, found := c.byID[id]
	return item, found
}

func Demo(now time.Time) Catalog {
	local := now.In(time.FixedZone("MSK", 3*60*60))
	day := time.Date(local.Year(), local.Month(), local.Day(), 18, 30, 0, 0, local.Location())
	items := []Activity{
		{ID: "hack-night", Kind: "event", Title: "Хакатон ITAM", Location: "МИСИС · Точка кипения", Topics: []string{"Хакатоны", "Программирование", "Проекты"},
			Description: "Соберите команду, выберите задачу и покажите рабочий прототип. Можно прийти со своей командой или найти участников на месте.", StartsAt: day.AddDate(0, 0, 2)},
		{ID: "go-basics", Kind: "course", Title: "Основы Go", Location: "Онлайн", Topics: []string{"Go", "Программирование", "Бэкенд"},
			Description: "Курс для тех, кто хочет начать писать на Go. На первом занятии разберём типы, функции и запустим простой HTTP-сервер.", StartsAt: day.AddDate(0, 0, 5)},
		{ID: "career-meetup", Kind: "event", Title: "Карьера в IT", Location: "МИСИС · Аудитория Б-207", Topics: []string{"Карьера", "Стажировки"},
			Description: "Встреча с выпускниками МИСИС о поиске первой стажировки. Можно задать вопросы о резюме и собеседованиях.", StartsAt: day.AddDate(0, 0, 8)},
		{ID: "design-workshop", Kind: "course", Title: "Интерфейсы в Figma", Location: "МИСИС · Дизайн-студия", Topics: []string{"Дизайн", "Figma", "Интерфейсы"},
			Description: "Практическое занятие по проектированию интерфейсов. Соберём экран мобильного приложения и проверим его на понятность.", StartsAt: day.AddDate(0, 0, 10)},
	}
	for i := range items {
		items[i].EndsAt = items[i].StartsAt.Add(2 * time.Hour)
	}
	catalog, err := NewCatalog(items)
	if err != nil {
		panic(err)
	}
	return catalog
}
