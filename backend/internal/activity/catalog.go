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
var eventCover = regexp.MustCompile(`^/events/[a-z0-9][a-z0-9-]{0,63}\.(jpg|png|webp)$`)

func ValidID(id string) bool { return validID.MatchString(id) }

type Activity struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	CoverURL    string    `json:"coverUrl,omitempty"`
	Topics      []string  `json:"topics,omitempty"`
	Example     bool      `json:"example,omitempty"`
	Provisional bool      `json:"provisional,omitempty"`
	StartsAt    time.Time `json:"startsAt"`

	OrganizerTelegramID int64 `json:"-"`
}

func (a Activity) RegistrationClosesAt() time.Time {
	return a.StartsAt.Add(90 * time.Minute)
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
		if item.Example {
			continue
		}
		item.OrganizerTelegramID = entry.OrganizerTelegramID
		activities = append(activities, item)
	}
	return NewCatalog(activities)
}

func NewCatalog(activities []Activity) (Catalog, error) {
	catalog := Catalog{Activities: append([]Activity{}, activities...), byID: make(map[string]Activity)}
	for _, item := range catalog.Activities {
		if !ValidID(item.ID) || (item.Kind != "event" && item.Kind != "course") ||
			item.Title == "" || (item.Kind == "event" && (item.Description == "" || item.Location == "")) ||
			(item.CoverURL != "" && (item.Kind != "event" || !eventCover.MatchString(item.CoverURL))) ||
			item.StartsAt.IsZero() || item.OrganizerTelegramID < 0 {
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
