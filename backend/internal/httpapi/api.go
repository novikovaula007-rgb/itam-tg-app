package httpapi

import (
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
	"itatmisis-bot-extended/backend/internal/notification"
	"itatmisis-bot-extended/backend/internal/profile"
	"itatmisis-bot-extended/backend/internal/support"
	"itatmisis-bot-extended/backend/internal/telegram"
)

type Config struct {
	Demo                   bool
	BotToken               string
	CheckInSecret          string
	MentorshipURL          string
	Support                *support.Service
	SupportHistory         *support.History
	SupportPrivacyURL      string
	Profiles               *profile.Store
	ProfileReferences      *profile.References
	ProfileMessenger       ProfileMessenger
	Inbox                  *notification.Store
	Organizers             *activity.OrganizerStore
	RecommendationExamples bool
}

type server struct {
	config  Config
	catalog activity.Catalog
	store   *activity.Store
	now     func() time.Time
	contact contactWindow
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
			"demo": api.config.Demo, "mentorshipUrl": api.config.MentorshipURL, "supportPrivacyUrl": api.config.SupportPrivacyURL,
		})
	})
	mux.HandleFunc("POST /api/support", api.askSupport)
	mux.HandleFunc("GET /api/support/history", api.supportHistory)
	mux.HandleFunc("GET /api/profile", api.ownProfile)
	mux.HandleFunc("PUT /api/profile", api.ownProfile)
	mux.HandleFunc("DELETE /api/profile", api.ownProfile)
	mux.HandleFunc("GET /api/profiles/{ref}", api.publicProfile)
	mux.HandleFunc("POST /api/profiles/{ref}/messages", api.messageProfile)
	mux.HandleFunc("GET /api/notifications", api.notifications)
	mux.HandleFunc("PUT /api/notifications/{id}/read", api.notifications)
	mux.HandleFunc("GET /api/search/profiles", api.searchProfiles)
	mux.HandleFunc("GET /api/recommendations/{feed}", api.recommendations)
	mux.HandleFunc("GET /api/activities", api.list)
	mux.HandleFunc("PUT /api/activities/{id}/registration", api.register)
	mux.HandleFunc("PUT /api/activities/{id}/checkin", api.markAttendance)
	mux.HandleFunc("GET /api/activities/{id}/organizer", api.organizerSettings)
	mux.HandleFunc("PUT /api/activities/{id}/organizer", api.organizerSettings)
	mux.HandleFunc("POST /api/activities/{id}/organizer/messages", api.messageOrganizer)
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
	items := make([]listing, 0, len(s.catalog.Activities))
	now := s.now()
	for _, item := range s.catalog.Activities {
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
	user, err := s.userID(r)
	if err != nil {
		fail(w, http.StatusUnauthorized, "Сеанс истёк. Закройте приложение и откройте его снова в Telegram.")
		return
	}
	if user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение через Telegram.")
		return
	}
	item, found := s.catalog.Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "Активность не найдена.")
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
			fail(w, http.StatusConflict, "Чекин открыт с 30 минут до начала и до окончания активности.")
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

	progress, err = s.store.Record(user, item.ID, now, checkingIn)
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
	return s.config.Demo || now.Before(item.EndsAt)
}

func (s *server) checkInOpen(item activity.Activity, now time.Time) bool {
	return s.config.Demo || (!now.Before(item.StartsAt.Add(-30*time.Minute)) && now.Before(item.EndsAt))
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
