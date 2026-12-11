package activity

import "time"

func WithExamples(catalog Catalog, now time.Time) (Catalog, error) {
	items := append([]Activity{}, catalog.Activities...)
	examples := []Activity{
		{ID: "test-product-meetup", Kind: "event", Title: "Встреча продуктового клуба", Description: "Обсудим идеи для студенческих сервисов и выберем задачу для прототипа.", Topics: []string{"Продукт", "Дизайн", "Проекты"}},
		{ID: "test-go-lab", Kind: "event", Title: "Лаборатория Go", Description: "Соберём небольшой HTTP API и разберём, как проверить его тестами.", Topics: []string{"Go", "Бэкенд", "Тестирование"}},
		{ID: "test-data-night", Kind: "event", Title: "Вечер анализа данных", Description: "Потренируемся задавать вопросы к данным и строить графики на учебном наборе.", Topics: []string{"Python", "Анализ данных", "Визуализация"}},
		{ID: "test-portfolio-review", Kind: "event", Title: "Разбор портфолио", Description: "Разберём структуру портфолио и обсудим, как описывать вклад в учебный проект.", Topics: []string{"Дизайн", "Карьера", "Figma"}},
		{ID: "test-robotics-meetup", Kind: "event", Title: "Встреча клуба робототехники", Description: "Обсудим задачи для учебных роботов и распределим роли в команде.", Topics: []string{"Робототехника", "Микроконтроллеры", "Проекты"}},
		{ID: "test-open-source", Kind: "event", Title: "Первый вклад в open source", Description: "Выберем небольшую задачу, разберём изменения и подготовим учебный пул-реквест.", Topics: []string{"Git", "Open Source", "Программирование"}},
		{ID: "test-react-course", Kind: "course", Title: "React для первого проекта", Description: "Разберём компоненты, состояние и формы на примере небольшого веб-приложения.", Topics: []string{"React", "TypeScript", "Фронтенд"}},
		{ID: "test-python-course", Kind: "course", Title: "Анализ данных на Python", Description: "Очистим учебный набор данных, посчитаем показатели и построим графики.", Topics: []string{"Python", "Анализ данных", "Визуализация"}},
		{ID: "test-design-course", Kind: "course", Title: "Прототипирование в Figma", Description: "Соберём интерактивный прототип и подготовим его к проверке сценариев.", Topics: []string{"Figma", "Дизайн", "Интерфейсы"}},
		{ID: "test-sql-course", Kind: "course", Title: "SQL для приложений", Description: "Потренируемся писать запросы и разберём, как устроены индексы.", Topics: []string{"SQL", "Базы данных", "Бэкенд"}},
		{ID: "test-go-course", Kind: "course", Title: "Тестирование сервисов на Go", Description: "Напишем табличные тесты и проверим обработчики учебного API.", Topics: []string{"Go", "Тестирование", "Бэкенд"}},
		{ID: "test-product-course", Kind: "course", Title: "Основы продуктовых исследований", Description: "Сформулируем гипотезу, подготовим план интервью и выделим выводы из учебных наблюдений.", Topics: []string{"Продукт", "Исследования", "Дизайн"}},
	}
	local := now.In(time.FixedZone("MSK", 3*60*60))
	day := time.Date(local.Year(), local.Month(), local.Day(), 18, 30, 0, 0, local.Location())
	for i, item := range examples {
		if _, exists := catalog.Get(item.ID); exists {
			continue
		}
		item.Example = true
		item.Location = "Онлайн · тестовая активность"
		item.StartsAt = day.AddDate(0, 0, i+1)
		item.EndsAt = item.StartsAt.Add(90 * time.Minute)
		items = append(items, item)
	}
	return NewCatalog(items)
}
