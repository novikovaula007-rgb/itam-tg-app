package recommendation

import (
	"cmp"
	"slices"
	"strings"

	"itatmisis-bot-extended/backend/internal/profile"
)

func SearchProfiles(query, kind string, skills []string, profiles map[int64]profile.Profile, managed ...Person) []Person {
	type match struct {
		person Person
		name   string
		score  int
	}
	query = normalize(query)
	selected := topicSet(skills)
	terms := strings.Fields(query)
	matches := make([]match, 0)
	consider := func(person Person) {
		if len(selected) != 0 && !slices.ContainsFunc(person.Skills, func(value string) bool { return selected[normalize(value)] }) {
			return
		}
		name := normalize(person.DisplayName)
		score := 1
		switch {
		case query == "":
		case name == query:
			score = 4
		case strings.HasPrefix(name, query):
			score = 3
		case strings.Contains(name, query):
			score = 2
		default:
			fields := name + " " + normalize(person.StudyGroup) + " " + normalize(strings.Join(person.Interests, " ")) + " " + normalize(strings.Join(person.Skills, " ")) + " " + person.SearchAliases
			for _, term := range terms {
				if !strings.Contains(fields, term) {
					return
				}
			}
		}
		matches = append(matches, match{person: person, name: name, score: score})
	}
	visitSearchProfiles(kind, profiles, managed, consider)
	slices.SortFunc(matches, func(a, b match) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.name, b.name),
			cmp.Compare(a.person.ProfileRef, b.person.ProfileRef), cmp.Compare(a.person.OwnerID, b.person.OwnerID))
	})
	matches = matches[:min(len(matches), feedLimit)]
	items := make([]Person, 0, len(matches))
	for _, candidate := range matches {
		items = append(items, candidate.person)
	}
	return items
}

// ProfileSkills returns the searchable skill labels in order of frequency.
func ProfileSkills(kind string, profiles map[int64]profile.Profile, managed ...Person) []string {
	type option struct {
		label string
		count int
	}
	skills := make(map[string]option)
	visitSearchProfiles(kind, profiles, managed, func(person Person) {
		for _, label := range person.Skills {
			label = strings.TrimSpace(label)
			key := normalize(label)
			if key == "" {
				continue
			}
			current := skills[key]
			if current.label == "" || label < current.label {
				current.label = label
			}
			current.count++
			skills[key] = current
		}
	})
	options := make([]option, 0, len(skills))
	for _, skill := range skills {
		options = append(options, skill)
	}
	slices.SortFunc(options, func(a, b option) int {
		return cmp.Or(cmp.Compare(b.count, a.count), cmp.Compare(normalize(a.label), normalize(b.label)))
	})
	result := make([]string, 0, len(options))
	for _, option := range options {
		result = append(result, option.label)
	}
	return result
}

func visitSearchProfiles(kind string, profiles map[int64]profile.Profile, managed []Person, visit func(Person)) {
	for user, p := range profiles {
		if p.Discoverable && matchesKind(kind, p.AvailableToMentor) {
			visit(personFromProfile(user, p))
		}
	}
	if kind != "people" {
		for _, mentor := range managed {
			visit(mentor)
		}
	}
}

func matchesKind(kind string, mentor bool) bool {
	return kind == "" || (kind == "mentors" && mentor) || (kind == "people" && !mentor)
}
