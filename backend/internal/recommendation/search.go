package recommendation

import (
	"cmp"
	"slices"
	"strings"

	"itatmisis-bot-extended/backend/internal/profile"
)

func SearchProfiles(query string, profiles map[int64]profile.Profile, mentorsOnly, includeExamples bool) []Person {
	type match struct {
		person Person
		name   string
		score  int
	}
	query = normalize(query)
	terms := strings.Fields(query)
	matches := make([]match, 0)
	if len(terms) == 0 {
		return []Person{}
	}
	consider := func(person Person) {
		name := normalize(person.DisplayName)
		score := 1
		switch {
		case name == query:
			score = 4
		case strings.HasPrefix(name, query):
			score = 3
		case strings.Contains(name, query):
			score = 2
		default:
			fields := name + " " + normalize(strings.Join(person.Interests, " ")) + " " + normalize(strings.Join(person.Skills, " "))
			for _, term := range terms {
				if !strings.Contains(fields, term) {
					return
				}
			}
		}
		matches = append(matches, match{person: person, name: name, score: score})
	}
	for user, p := range profiles {
		if p.Discoverable && (!mentorsOnly || p.AvailableToMentor) {
			consider(personFromProfile(user, p))
		}
	}
	if includeExamples {
		for _, mentor := range []bool{false, true} {
			if mentorsOnly && !mentor {
				continue
			}
			for _, example := range exampleAttendees(mentor) {
				person := example.person()
				person.AvailableToMentor = mentor
				consider(person)
			}
		}
	}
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
