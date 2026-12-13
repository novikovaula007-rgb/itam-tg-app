package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"itatmisis-bot-extended/backend/internal/activity"
	"itatmisis-bot-extended/backend/internal/checkin"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/telegram"
)

type Config struct {
	Demo                 bool
	BotToken             string
	CheckInSecret        string
	MentorshipURL        string
	MentorRequests       *MentorRequests
	Profiles             *profile.Store
	ProfileReferences    *profile.References
	Organizers           *activity.OrganizerStore
	AdminTelegramIDs     []int64
	AdminStore           *AdminStore
	SendTelegramDocument func(context.Context, int64, string, []byte) error
}

type server struct {
	config  Config
	catalog activity.Catalog
	store   *activity.Store
	now     func() time.Time
}

func New(config Config, catalog activity.Catalog, store *activity.Store) http.Handler {
	api := &server{config: config, catalog: catalog, store: store, now: time.Now}
	return api.routes()
}

func (api *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/config", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]any{
			"demo": api.config.Demo, "mentorshipUrl": api.config.MentorshipURL,
		})
	})
	mux.HandleFunc("GET /api/profile", api.ownProfile)
	mux.HandleFunc("PUT /api/profile", api.ownProfile)
	mux.HandleFunc("PATCH /api/profile", api.ownProfile)
	mux.HandleFunc("PUT /api/profile/visibility", api.profileVisibility)
	mux.HandleFunc("DELETE /api/profile", api.ownProfile)
	mux.HandleFunc("GET /api/profiles/{ref}", api.publicProfile)
	mux.HandleFunc("GET /api/search/profiles", api.searchProfiles)
	mux.HandleFunc("GET /api/search/profiles/skills", api.profileSkills)
	mux.HandleFunc("GET /api/mentor-requests", api.listMentorRequests)
	mux.HandleFunc("PUT /api/mentor-requests/{ref}", api.createMentorRequest)
	mux.HandleFunc("DELETE /api/mentor-requests/{ref}", api.withdrawMentorRequest)
	mux.HandleFunc("GET /api/recommendations/{feed}", api.recommendations)
	mux.HandleFunc("GET /api/activities", api.list)
	mux.HandleFunc("PUT /api/activities/{id}/registration", api.register)
	mux.HandleFunc("DELETE /api/activities/{id}/registration", api.register)
	mux.HandleFunc("PUT /api/activities/{id}/checkin", api.markAttendance)
	mux.HandleFunc("GET /api/activities/{id}/organizer", api.organizerSettings)
	mux.HandleFunc("PUT /api/activities/{id}/organizer", api.organizerSettings)
	mux.HandleFunc("GET /api/admin/access", func(w http.ResponseWriter, r *http.Request) {
		reply(w, http.StatusOK, map[string]bool{"allowed": api.isAdmin(r) && api.config.AdminStore != nil})
	})
	mux.HandleFunc("GET /api/admin", api.adminOnly(api.adminOverview))
	mux.HandleFunc("GET /api/admin/mentor-requests", api.adminOnly(api.adminMentorRequests))
	mux.HandleFunc("PATCH /api/admin/mentor-requests/{applicant}/{recipient}", api.adminOnly(api.reviewMentorRequest))
	mux.HandleFunc("GET /api/admin/activities/{id}/registrations", api.adminOnly(api.adminRegistrations))
	mux.HandleFunc("GET /api/admin/activities/{id}/registrations.xlsx", api.adminOnly(api.exportAdminRegistrations))
	mux.HandleFunc("POST /api/admin/activities/{id}/registrations.xlsx", api.adminOnly(api.exportAdminRegistrations))
	mux.HandleFunc("POST /api/admin/activities", api.adminOnly(api.saveAdminActivity))
	mux.HandleFunc("PUT /api/admin/activities/{id}", api.adminOnly(api.saveAdminActivity))
	mux.HandleFunc("POST /api/admin/mentors", api.adminOnly(api.saveAdminMentor))
	mux.HandleFunc("PUT /api/admin/mentors/{id}", api.adminOnly(api.saveAdminMentor))
	mux.HandleFunc("DELETE /api/admin/mentors/{id}", api.adminOnly(api.removeAdminMentor))
	return mux
}

type listing struct {
	Activity         activity.Activity `json:"activity"`
	Progress         activity.Progress `json:"progress"`
	RegistrationOpen bool              `json:"registrationOpen"`
	CheckInOpen      bool              `json:"checkInOpen"`
}

func (s *server) list(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil {
		fail(w, http.StatusUnauthorized, "Сеанс истёк. Закройте приложение и откройте его снова в Telegram.")
		return
	}
	progress := s.store.Snapshot(user)
	catalog := s.currentCatalog()
	items := make([]listing, 0, len(catalog.Activities))
	now := s.now()
	for _, item := range catalog.Activities {
		items = append(items, listing{
			Activity: item, Progress: progress[item.ID],
			RegistrationOpen: s.registrationOpen(item, now),
			CheckInOpen:      s.checkInOpen(item, now),
		})
	}
	reply(w, http.StatusOK, items)
}

func (s *server) register(w http.ResponseWriter, r *http.Request) {
	s.writeProgress(w, r, false)
}

func (s *server) markAttendance(w http.ResponseWriter, r *http.Request) {
	s.writeProgress(w, r, true)
}

func (s *server) writeProgress(w http.ResponseWriter, r *http.Request, checkingIn bool) {
	identity, err := s.requestUser(r)
	user := identity.ID
	if err != nil {
		fail(w, http.StatusUnauthorized, "Сеанс истёк. Закройте приложение и откройте его снова в Telegram.")
		return
	}
	if user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение через Telegram.")
		return
	}
	item, found := s.currentCatalog().Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "Активность не найдена.")
		return
	}

	if r.Method == http.MethodDelete {
		err := s.store.CancelRegistration(user, item.ID)
		switch {
		case errors.Is(err, activity.ErrAlreadyCheckedIn):
			fail(w, http.StatusConflict, "Запись нельзя отменить после подтверждения посещения.")
		case err != nil:
			slog.Error("cancel registration", "error", err)
			fail(w, http.StatusInternalServerError, "Не удалось отменить запись. Попробуйте ещё раз.")
		default:
			reply(w, http.StatusOK, activity.Progress{})
		}
		return
	}

	progress := s.store.Get(user, item.ID)
	now := s.now()
	if checkingIn {
		if progress.CheckedInAt != nil {
			reply(w, http.StatusOK, progress)
			return
		}
		if progress.RegisteredAt == nil {
			fail(w, http.StatusConflict, "Сначала запишитесь на активность.")
			return
		}
		if !s.checkInOpen(item, now) {
			fail(w, http.StatusConflict, "Чекин открыт за 30 минут до начала и в течение 90 минут после него.")
			return
		}
		var payload struct {
			Code string `json:"code"`
		}
		mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		r.Body = http.MaxBytesReader(w, r.Body, 2048)
		decoder := json.NewDecoder(r.Body)
		if mediaType != "application/json" || decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
			fail(w, http.StatusBadRequest, "Передайте код чекина.")
			return
		}
		if err := checkin.Validate(s.config.CheckInSecret, strings.TrimSpace(payload.Code), item.ID, now); err != nil {
			fail(w, http.StatusUnprocessableEntity, "Код неверный или истёк. Возьмите актуальный код у организатора.")
			return
		}
	} else if progress.RegisteredAt == nil && !s.registrationOpen(item, now) {
		fail(w, http.StatusConflict, "Регистрация завершена.")
		return
	}

	progress, err = s.store.Record(user, item.ID, now, checkingIn, activity.RegistrantIdentity{
		Name: identity.DisplayName(), Username: identity.Username,
	})
	if errors.Is(err, activity.ErrRegistrationRequired) {
		fail(w, http.StatusConflict, "Сначала запишитесь на активность.")
		return
	}
	if err != nil {
		slog.Error("save progress", "error", err)
		fail(w, http.StatusInternalServerError, "Не удалось сохранить данные. Попробуйте ещё раз.")
		return
	}
	reply(w, http.StatusOK, progress)
}

func (s *server) registrationOpen(item activity.Activity, now time.Time) bool {
	return s.config.Demo || item.Provisional || now.Before(item.RegistrationClosesAt())
}

func (s *server) checkInOpen(item activity.Activity, now time.Time) bool {
	return !item.Provisional && (s.config.Demo || (!now.Before(item.StartsAt.Add(-30*time.Minute)) && now.Before(item.RegistrationClosesAt())))
}

func (s *server) userID(r *http.Request) (int64, error) {
	user, err := s.requestUser(r)
	return user.ID, err
}

func (s *server) requestUser(r *http.Request) (telegram.User, error) {
	if s.config.Demo {
		raw := r.Header.Get("X-Demo-User")
		if raw == "" {
			return telegram.User{}, nil
		}
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return telegram.User{}, errors.New("invalid demo user")
		}
		return telegram.User{ID: id}, nil
	}
	header := r.Header.Get("Authorization")
	if header == "" {
		return telegram.User{}, nil
	}
	value, ok := strings.CutPrefix(header, "tma ")
	if !ok {
		return telegram.User{}, telegram.ErrInitData
	}
	return telegram.Authenticate(value, s.config.BotToken, s.now())
}

func reply(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		slog.Debug("write JSON response", "error", err)
	}
}

func fail(w http.ResponseWriter, status int, message string) {
	reply(w, status, map[string]string{"error": message})
}
