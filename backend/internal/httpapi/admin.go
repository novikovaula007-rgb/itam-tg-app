package httpapi

import (
	"cmp"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/recommendation"
	"itatmisis-bot-extended/backend/internal/statefile"
)

type mentorCard struct {
	PhotoURL         string   `json:"photoUrl,omitempty"`
	SearchAliases    string   `json:"searchAliases,omitempty"`
	LinkedProfile    bool     `json:"linkedProfile,omitempty"`
	ID               string   `json:"id"`
	DisplayName      string   `json:"displayName"`
	Bio              string   `json:"bio"`
	Skills           []string `json:"skills"`
	Interests        []string `json:"interests"`
	TelegramUsername string   `json:"telegramUsername"`
}

type adminData struct {
	MentorsInitialized bool                         `json:"mentorsInitialized,omitempty"`
	Activities         map[string]activity.Activity `json:"activities"`
	Mentors            map[string]mentorCard        `json:"mentors"`
}

type AdminStore struct {
	mu      sync.RWMutex
	path    string
	base    activity.Catalog
	catalog activity.Catalog
	data    adminData
}

func OpenAdminStore(path string, base activity.Catalog) (*AdminStore, error) {
	data := adminData{Activities: map[string]activity.Activity{}, Mentors: map[string]mentorCard{}}
	contents, err := os.ReadFile(path)
	if err == nil {
		if err := json.Unmarshal(contents, &data); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if data.Activities == nil || data.Mentors == nil {
		return nil, errors.New("invalid admin data")
	}
	catalog, err := mergeCatalog(base, data.Activities)
	if err != nil {
		return nil, err
	}
	if !data.MentorsInitialized {
		for _, mentor := range recommendation.ListedMentors() {
			if _, exists := data.Mentors[mentor.ProfileRef]; !exists {
				data.Mentors[mentor.ProfileRef] = mentorCard{
					ID: mentor.ProfileRef, DisplayName: mentor.DisplayName, Skills: mentor.Skills,
					Interests: mentor.Interests, PhotoURL: mentor.PhotoURL, SearchAliases: mentor.SearchAliases,
				}
			}
		}
		data.MentorsInitialized = true
		if err := statefile.WriteJSON(path, data); err != nil {
			return nil, err
		}
	}
	return &AdminStore{path: path, base: base, catalog: catalog, data: data}, nil
}

func mergeCatalog(base activity.Catalog, overrides map[string]activity.Activity) (activity.Catalog, error) {
	items := make([]activity.Activity, 0, len(base.Activities)+len(overrides))
	for _, item := range base.Activities {
		if _, overridden := overrides[item.ID]; !overridden {
			items = append(items, item)
		}
	}
	for id, item := range overrides {
		if item.Example {
			continue
		}
		original, _ := base.Get(id)
		item.OrganizerTelegramID = original.OrganizerTelegramID
		items = append(items, item)
	}
	return activity.NewCatalog(items)
}

func (s *AdminStore) Catalog() activity.Catalog {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.catalog
}

func (s *AdminStore) mentors() []mentorCard {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return sortMentorCards(slices.Collect(maps.Values(s.data.Mentors)))
}

func sortMentorCards(cards []mentorCard) []mentorCard {
	slices.SortFunc(cards, func(a, b mentorCard) int {
		if order := strings.Compare(a.DisplayName, b.DisplayName); order != 0 {
			return order
		}
		return strings.Compare(a.ID, b.ID)
	})
	return cards
}

func (s *server) currentCatalog() activity.Catalog {
	if s.config.AdminStore != nil {
		return s.config.AdminStore.Catalog()
	}
	return s.catalog
}

func (s *server) managedMentors() []recommendation.Person {
	if s.config.AdminStore == nil {
		return recommendation.ListedMentors()
	}
	cards := s.config.AdminStore.mentors()
	items := make([]recommendation.Person, 0, len(cards))
	for _, card := range cards {
		items = append(items, recommendation.Person{
			ProfileRef: card.ID, DisplayName: card.DisplayName, Skills: card.Skills, Interests: card.Interests,
			AvailableToMentor: true, PhotoURL: card.PhotoURL, SearchAliases: card.SearchAliases,
		})
	}
	return items
}

func (s *server) isAdmin(r *http.Request) bool {
	if s.config.Demo || len(s.config.AdminTelegramIDs) == 0 || !strings.HasPrefix(r.Header.Get("Authorization"), "tma ") {
		return false
	}
	user, err := s.requestUser(r)
	return err == nil && slices.Contains(s.config.AdminTelegramIDs, user.ID)
}

func (s *server) adminOnly(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.isAdmin(r) || s.config.AdminStore == nil {
			fail(w, http.StatusForbidden, "У вас нет доступа к админке.")
			return
		}
		handler(w, r)
	}
}

func (s *server) adminOverview(w http.ResponseWriter, _ *http.Request) {
	type row struct {
		activity.Activity
		Registrations int `json:"registrations"`
	}
	catalog := s.currentCatalog()
	counts := s.store.RegistrationCounts()
	items := make([]row, 0, len(catalog.Activities))
	for _, item := range catalog.Activities {
		if !item.Example {
			items = append(items, row{Activity: item, Registrations: counts[item.ID]})
		}
	}
	mentors := s.config.AdminStore.mentors()
	if s.config.Profiles != nil {
		profiles, err := s.config.Profiles.Discoverable(0)
		if err != nil {
			slog.Error("load profiles for mentor administration", "error", err)
			fail(w, http.StatusInternalServerError, "Не удалось загрузить список менторов.")
			return
		}
		for user, p := range profiles {
			if p.AvailableToMentor {
				mentors = append(mentors, mentorCard{
					ID: "profile-" + strconv.FormatInt(user, 10), DisplayName: p.DisplayName,
					Skills: append([]string{}, p.Skills...), LinkedProfile: true,
				})
			}
		}
	}
	reply(w, http.StatusOK, map[string]any{"activities": items, "mentors": sortMentorCards(mentors)})
}

type attendee struct {
	DisplayName      string `json:"displayName,omitempty"`
	FullName         string `json:"fullName,omitempty"`
	StudyGroup       string `json:"studyGroup,omitempty"`
	TelegramUsername string `json:"telegramUsername,omitempty"`
	TelegramID       string `json:"telegramId,omitempty"`
}

func (s *server) loadAdminRegistrations(w http.ResponseWriter, id string) (activity.Activity, []attendee, bool) {
	item, found := s.currentCatalog().Get(id)
	if !found || item.Example {
		fail(w, http.StatusNotFound, "Активность не найдена.")
		return activity.Activity{}, nil, false
	}
	users := s.store.Registrants(item.ID)
	attendees := make([]attendee, 0, len(users))
	for user, identity := range users {
		entry := attendee{DisplayName: identity.Name, TelegramUsername: identity.Username}
		if s.config.Profiles != nil {
			p, err := s.config.Profiles.Get(user)
			if err != nil {
				slog.Error("load registrant profile", "error", err)
				fail(w, http.StatusInternalServerError, "Не удалось загрузить список записавшихся.")
				return activity.Activity{}, nil, false
			}
			if p != nil {
				entry.FullName = p.FullName
				entry.StudyGroup = p.StudyGroup
				if p.DisplayName != "" {
					entry.DisplayName = p.DisplayName
				}
				if entry.TelegramUsername == "" && p.Discoverable && (p.WelcomeConfirmed || p.ShareContacts || p.ShareTelegramUsername) {
					entry.TelegramUsername = p.TelegramUsername
				}
			}
		}
		if entry.DisplayName == "" {
			entry.TelegramID = strconv.FormatInt(user, 10)
		}
		attendees = append(attendees, entry)
	}
	slices.SortFunc(attendees, func(a, b attendee) int {
		if (a.DisplayName == "") != (b.DisplayName == "") {
			if a.DisplayName == "" {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(a.DisplayName), strings.ToLower(b.DisplayName)),
			cmp.Compare(a.TelegramUsername, b.TelegramUsername), cmp.Compare(a.TelegramID, b.TelegramID))
	})
	return item, attendees, true
}

func (s *server) adminRegistrations(w http.ResponseWriter, r *http.Request) {
	if _, attendees, ok := s.loadAdminRegistrations(w, r.PathValue("id")); ok {
		reply(w, http.StatusOK, attendees)
	}
}

func readAdminBody(w http.ResponseWriter, r *http.Request, payload any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(payload) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Проверьте поля формы.")
		return false
	}
	return true
}

func adminSaveError(w http.ResponseWriter, err error) {
	slog.Error("save admin data", "error", err)
	fail(w, http.StatusInternalServerError, "Не удалось сохранить изменения.")
}

func (s *server) saveAdminActivity(w http.ResponseWriter, r *http.Request) {
	var item activity.Activity
	if !readAdminBody(w, r, &item) {
		return
	}
	item.ID = r.PathValue("id")
	if item.ID == "" {
		item.ID = "activity-" + strings.ToLower(rand.Text()[:18])
	}
	item.Example = false
	item.Title = strings.Join(strings.Fields(item.Title), " ")
	item.Description = strings.TrimSpace(item.Description)
	item.Location = strings.Join(strings.Fields(item.Location), " ")
	if utf8.RuneCountInString(item.Title) > 160 || utf8.RuneCountInString(item.Description) > 3000 ||
		utf8.RuneCountInString(item.Location) > 240 || len(item.Topics) > 10 {
		fail(w, http.StatusUnprocessableEntity, "Проверьте длину названия, места и описания. Можно указать до 10 тем.")
		return
	}
	for _, topic := range item.Topics {
		if utf8.RuneCountInString(topic) > 60 {
			fail(w, http.StatusUnprocessableEntity, "Тема должна содержать не более 60 символов.")
			return
		}
	}

	store := s.config.AdminStore
	store.mu.Lock()
	defer store.mu.Unlock()
	if r.Method == http.MethodPut {
		existing, found := store.catalog.Get(item.ID)
		if !found || existing.Example {
			fail(w, http.StatusNotFound, "Активность не найдена.")
			return
		}
		if item.Kind == "event" {
			item.CoverURL = existing.CoverURL
		}
	}
	data := store.data
	data.Activities = maps.Clone(data.Activities)
	data.Activities[item.ID] = item
	catalog, err := mergeCatalog(store.base, data.Activities)
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, "Укажите название, дату и время начала. Для события укажите описание и место.")
		return
	}
	if err := statefile.WriteJSON(store.path, data); err != nil {
		adminSaveError(w, err)
		return
	}
	store.data, store.catalog = data, catalog
	reply(w, http.StatusOK, item)
}

var mentorUsername = regexp.MustCompile(`^[A-Za-z0-9_]{5,32}$`)

func (s *server) saveAdminMentor(w http.ResponseWriter, r *http.Request) {
	var card mentorCard
	if !readAdminBody(w, r, &card) {
		return
	}
	card.ID = r.PathValue("id")
	if card.ID == "" {
		card.ID = "mentor-" + strings.ToLower(rand.Text()[:18])
	}
	p, err := (profile.Profile{DisplayName: card.DisplayName, Bio: card.Bio, Skills: card.Skills, Interests: card.Interests}).Normalize()
	if err != nil {
		fail(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	card.DisplayName, card.Bio, card.Skills, card.Interests = p.DisplayName, p.Bio, p.Skills, p.Interests
	card.TelegramUsername = strings.TrimPrefix(strings.TrimSpace(card.TelegramUsername), "@")
	if card.TelegramUsername != "" && !mentorUsername.MatchString(card.TelegramUsername) {
		fail(w, http.StatusUnprocessableEntity, "Укажите корректный публичный Telegram username.")
		return
	}

	store := s.config.AdminStore
	store.mu.Lock()
	defer store.mu.Unlock()
	previous, found := store.data.Mentors[card.ID]
	if r.Method == http.MethodPut && !found {
		fail(w, http.StatusNotFound, "Карточка ментора не найдена.")
		return
	}
	data := store.data
	data.Mentors = maps.Clone(data.Mentors)
	card.PhotoURL, card.SearchAliases, card.LinkedProfile = previous.PhotoURL, previous.SearchAliases, false
	data.Mentors[card.ID] = card
	if err := statefile.WriteJSON(store.path, data); err != nil {
		adminSaveError(w, err)
		return
	}
	store.data = data
	reply(w, http.StatusOK, card)
}

func (s *server) removeAdminMentor(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if userID, linked := strings.CutPrefix(id, "profile-"); linked {
		user, err := strconv.ParseInt(userID, 10, 64)
		if err != nil || user <= 0 || s.config.Profiles == nil {
			fail(w, http.StatusNotFound, "Карточка ментора не найдена.")
			return
		}
		_, err = s.config.Profiles.Update(user, func(p *profile.Profile) (profile.Profile, error) {
			if p == nil || (!p.AvailableToMentor && !p.MentoringDisabled) {
				return profile.Profile{}, errProfileUnavailable
			}
			p.AvailableToMentor = false
			p.MentoringDisabled = true
			return *p, nil
		})
		if errors.Is(err, errProfileUnavailable) {
			fail(w, http.StatusNotFound, "Карточка ментора не найдена.")
			return
		}
		if err != nil {
			adminSaveError(w, err)
			return
		}
		reply(w, http.StatusOK, map[string]bool{"removed": true})
		return
	}

	store := s.config.AdminStore
	store.mu.Lock()
	defer store.mu.Unlock()
	if _, found := store.data.Mentors[id]; found {
		data := store.data
		data.Mentors = maps.Clone(data.Mentors)
		delete(data.Mentors, id)
		if err := statefile.WriteJSON(store.path, data); err != nil {
			adminSaveError(w, err)
			return
		}
		store.data = data
	} else if !strings.HasPrefix(id, "mentor-") {
		fail(w, http.StatusNotFound, "Карточка ментора не найдена.")
		return
	}
	reply(w, http.StatusOK, map[string]bool{"removed": true})
}
