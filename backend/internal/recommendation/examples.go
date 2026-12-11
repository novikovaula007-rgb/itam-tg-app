package recommendation

import (
	"slices"

	"itatmisis-bot-extended/backend/internal/activity"
)

type exampleAttendee struct {
	ref        string
	name       string
	interests  []string
	skills     []string
	activities []string
}

func exampleAttendees(mentors bool) []exampleAttendee {
	if mentors {
		return []exampleAttendee{
			{"example-sasha", "Саша", []string{"Бэкенд", "Open Source"}, []string{"Go", "SQL", "Тестирование"}, nil},
			{"example-rita", "Рита", []string{"Дизайн", "Исследования"}, []string{"Figma", "Прототипирование"}, nil},
			{"example-yan", "Ян", []string{"Анализ данных", "Визуализация"}, []string{"Python", "SQL"}, nil},
			{"example-val", "Вал", []string{"Фронтенд", "Проекты"}, []string{"React", "TypeScript"}, nil},
		}
	}
	return []exampleAttendee{
		{"example-tony", "Тони Старк", []string{"Дизайн", "Продукт"}, []string{"Figma", "Прототипирование"}, []string{"test-product-meetup", "test-product-course"}},
		{"example-peter", "Питер Паркер", []string{"Go", "Open Source"}, []string{"Git", "Тестирование"}, []string{"test-go-lab", "test-go-course"}},
		{"example-ulyana", "Ульяна", []string{"Анализ данных", "Визуализация"}, []string{"Python", "SQL"}, []string{"test-data-night", "test-python-course"}},
		{"example-igor", "Игорь", []string{"Робототехника", "Проекты"}, []string{"Микроконтроллеры", "Python"}, []string{"test-robotics-meetup", "test-sql-course"}},
		{"example-liza", "Лиза", []string{"Карьера", "Дизайн"}, []string{"Figma", "Интерфейсы"}, []string{"test-portfolio-review", "test-design-course"}},
	}
}

func (e exampleAttendee) person() Person {
	return Person{ProfileRef: e.ref, DisplayName: e.name, Interests: e.interests, Skills: e.skills, Example: true}
}

func ExampleProfile(ref string) (person Person, mentor bool, found bool) {
	for _, mentor := range []bool{false, true} {
		for _, example := range exampleAttendees(mentor) {
			if example.ref == ref {
				return example.person(), mentor, true
			}
		}
	}
	return Person{}, false, false
}

func WithExamples(items []Person, catalog activity.Catalog, progress map[string]activity.Progress, mentors bool) []Person {
	reason := "Пример участника"
	if mentors {
		reason = "Готов к наставничеству"
	}
	var shared, other []Person
	for _, example := range exampleAttendees(mentors) {
		p := example.person()
		p.Reason = reason
		if slices.ContainsFunc(example.activities, func(id string) bool {
			item, _ := catalog.Get(id)
			return item.Example && progress[id].RegisteredAt != nil
		}) {
			p.Reason = "Общая тестовая активность"
			shared = append(shared, p)
		} else {
			other = append(other, p)
		}
	}
	items = append(items, shared...)
	items = append(items, other...)
	return items[:min(len(items), feedLimit)]
}
