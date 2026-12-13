package recommendation

// ListedMentors describes mentors in the directory who do not have a linked Mini App profile.
func ListedMentors() []Person {
	return []Person{
		{
			ProfileRef: "mentor-alexander-niks", DisplayName: "Александр Никс",
			PhotoURL: "/mentors/alexander-niks.png",
			Skills:   []string{"Go"}, Interests: []string{}, AvailableToMentor: true,
			SearchAliases: "golang голанг",
		},
		{
			ProfileRef: "mentor-alexander-shubkin", DisplayName: "Александр Шубкин",
			Skills: []string{"Python"}, Interests: []string{}, AvailableToMentor: true,
			SearchAliases: "питон пайтон",
		},
	}
}
