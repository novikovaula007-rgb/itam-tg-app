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
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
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
	var activities []Activity
	if err := json.Unmarshal(data, &activities); err != nil {
		return Catalog{}, err
	}
	return NewCatalog(activities)
}

func NewCatalog(activities []Activity) (Catalog, error) {
	catalog := Catalog{Activities: append([]Activity{}, activities...), byID: make(map[string]Activity)}
	for _, item := range catalog.Activities {
		if !ValidID(item.ID) || (item.Kind != "event" && item.Kind != "course") ||
			item.Title == "" || item.Description == "" || item.Location == "" ||
			item.StartsAt.IsZero() || !item.EndsAt.After(item.StartsAt) {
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
		{ID: "hack-night", Kind: "event", Title: "Хакатон ITAM", Location: "МИСИС · Точка кипения",
			Description: "Соберите команду, выберите задачу и покажите рабочий прототип. Можно прийти со своей командой или найти участников на месте.", StartsAt: day.AddDate(0, 0, 2)},
		{ID: "go-basics", Kind: "course", Title: "Основы Go", Location: "Онлайн",
			Description: "Курс для тех, кто хочет начать писать на Go. На первом занятии разберём типы, функции и запустим простой HTTP-сервер.", StartsAt: day.AddDate(0, 0, 5)},
		{ID: "career-meetup", Kind: "event", Title: "Карьера в IT", Location: "МИСИС · Аудитория Б-207",
			Description: "Встреча с выпускниками МИСИС о поиске первой стажировки. Можно задать вопросы о резюме и собеседованиях.", StartsAt: day.AddDate(0, 0, 8)},
		{ID: "design-workshop", Kind: "course", Title: "Интерфейсы в Figma", Location: "МИСИС · Дизайн-студия",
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
