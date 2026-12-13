package recommendation

import (
	"cmp"
	"slices"
	"strings"
	"time"
	"unicode"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
)

const feedLimit = 20

type Activity struct {
	Item   activity.Activity
	Reason string
}

type Person struct {
	SearchAliases     string   `json:"-"`
	OwnerID           int64    `json:"-"`
	ProfileRef        string   `json:"profileRef,omitempty"`
	DisplayName       string   `json:"displayName"`
	StudyGroup        string   `json:"studyGroup,omitempty"`
	PhotoURL          string   `json:"photoUrl,omitempty"`
	Interests         []string `json:"interests"`
	Skills            []string `json:"skills"`
	Reason            string   `json:"reason,omitempty"`
	AvailableToMentor bool     `json:"availableToMentor,omitempty"`
}

func Activities(catalog activity.Catalog, viewer *profile.Profile, progress map[string]activity.Progress, kind string, now time.Time) []Activity {
	type ranked struct {
		Activity
		score int
	}
	preferences := profileTopics(viewer)
	var candidates []ranked
	for _, item := range catalog.Activities {
		if item.Kind != kind || (!item.Provisional && !now.Before(item.RegistrationClosesAt())) || progress[item.ID].RegisteredAt != nil {
			continue
		}
		topics := topicSet(item.Topics)
		title, description := words(item.Title), words(item.Description)
		var score int
		for topic := range preferences {
			phrase := words(topic)
			switch {
			case topics[topic]:
				score += 4
			case phrase != "" && strings.Contains(title, phrase):
				score += 2
			case phrase != "" && strings.Contains(description, phrase):
				score++
			}
		}
		reason := ""
		if score > 0 {
			reason = "Подходит по вашему профилю"
		} else if !item.Provisional {
			reason = "Ближайшее по расписанию"
		}
		candidates = append(candidates, ranked{Activity{Item: item, Reason: reason}, score})
	}
	slices.SortFunc(candidates, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(b.score, a.score), a.Item.StartsAt.Compare(b.Item.StartsAt), cmp.Compare(a.Item.ID, b.Item.ID))
	})
	candidates = candidates[:min(len(candidates), feedLimit)]
	items := make([]Activity, 0, len(candidates))
	for _, candidate := range candidates {
		items = append(items, candidate.Activity)
	}
	return items
}

func People(profiles map[int64]profile.Profile, viewer *profile.Profile, progress map[string]activity.Progress, store *activity.Store, mentors bool, managed ...Person) []Person {
	type ranked struct {
		Person
		user    int64
		shared  int
		overlap int
	}
	preferences := profileTopics(viewer)
	registrations := make([]string, 0, len(progress))
	for id, status := range progress {
		if status.RegisteredAt != nil {
			registrations = append(registrations, id)
		}
	}
	var candidates []ranked
	for user, p := range profiles {
		if !p.Discoverable || mentors && !p.AvailableToMentor {
			continue
		}
		var shared, overlap int
		for topic := range profileTopics(&p) {
			if preferences[topic] {
				overlap++
			}
		}
		if mentors {
			for skill := range topicSet(p.Skills) {
				if preferences[skill] {
					overlap++
				}
			}
		}
		if !mentors && len(registrations) > 0 {
			shared = store.SharedRegistrations(user, registrations)
		}
		if !mentors && shared == 0 && overlap == 0 {
			continue
		}
		reason := "Готов к наставничеству"
		switch {
		case shared > 0:
			reason = "Общие активности"
		case overlap > 0:
			reason = "Общие интересы или навыки"
		}
		person := personFromProfile(user, p)
		person.Reason = reason
		candidates = append(candidates, ranked{Person: person, user: user, shared: shared, overlap: overlap})
	}
	slices.SortFunc(candidates, func(a, b ranked) int {
		return cmp.Or(cmp.Compare(b.shared, a.shared), cmp.Compare(b.overlap, a.overlap),
			cmp.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)), cmp.Compare(a.user, b.user))
	})
	var listed []Person
	if mentors {
		listed = managed
	}
	candidates = candidates[:min(len(candidates), max(0, feedLimit-len(listed)))]
	items := make([]Person, 0, len(candidates)+len(listed))
	for _, candidate := range candidates {
		items = append(items, candidate.Person)
	}
	return append(items, listed...)
}

func personFromProfile(user int64, p profile.Profile) Person {
	return Person{
		OwnerID: user, DisplayName: p.DisplayName, StudyGroup: p.StudyGroup, PhotoURL: p.PhotoURL, Interests: append([]string{}, p.Interests...),
		Skills: append([]string{}, p.Skills...), AvailableToMentor: p.AvailableToMentor,
	}
}

func profileTopics(p *profile.Profile) map[string]bool {
	if p == nil {
		return nil
	}
	topics := topicSet(p.Interests)
	for _, skill := range p.Skills {
		topics[normalize(skill)] = true
	}
	return topics
}

func topicSet(values []string) map[string]bool {
	topics := make(map[string]bool, len(values))
	for _, value := range values {
		if topic := normalize(value); topic != "" {
			topics[topic] = true
		}
	}
	return topics
}

func normalize(value string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(strings.ToLower(value), "ё", "е")), " ")
}

func words(value string) string {
	tokens := strings.FieldsFunc(normalize(value), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("+#", r)
	})
	if len(tokens) == 0 {
		return ""
	}
	return " " + strings.Join(tokens, " ") + " "
}
