package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"itatmisis-bot-extended/backend/internal/statefile"
)

type mentorRequest struct {
	ApplicantID   int64
	Recipient     string
	ApplicantName string
	TelegramName  string `json:",omitempty"`
	TelegramNick  string `json:",omitempty"`
	MentorName    string
	Topic         string
	LegacyContact string       `json:"Contact,omitempty"`
	Status        mentorStatus `json:",omitempty"`
	CreatedAt     time.Time
}

type mentorStatus string

const (
	mentorPending   mentorStatus = "pending"
	mentorAccepted  mentorStatus = "accepted"
	mentorRejected  mentorStatus = "rejected"
	mentorWithdrawn mentorStatus = "withdrawn"
)

var (
	errMentorRequestMissing = errors.New("mentor request missing")
	errMentorRequestSettled = errors.New("mentor request already settled")
)

func (r mentorRequest) status() mentorStatus {
	if r.Status == "" {
		return mentorPending
	}
	return r.Status
}

type MentorRequests struct {
	mu      sync.RWMutex
	path    string
	records map[string]mentorRequest
}

func OpenMentorRequests(path string) (*MentorRequests, error) {
	data, err := os.ReadFile(path)
	store := &MentorRequests{path: path, records: make(map[string]mentorRequest)}
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &store.records); err != nil {
		return nil, err
	}
	if store.records == nil {
		return nil, errors.New("invalid mentor requests file")
	}
	return store, nil
}

func (s *MentorRequests) has(user int64, recipient string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, exists := s.records[strconv.FormatInt(user, 10)+"/"+recipient]
	return exists
}

func (s *MentorRequests) save(record mentorRequest) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := strconv.FormatInt(record.ApplicantID, 10) + "/" + record.Recipient
	if _, exists := s.records[key]; exists {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	s.records[key] = record
	if err := statefile.WriteJSON(s.path, s.records); err != nil {
		delete(s.records, key)
		return err
	}
	return nil
}

func (s *MentorRequests) changeStatus(key string, next mentorStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[key]
	if !ok {
		return errMentorRequestMissing
	}
	current := record.status()
	if current == next {
		return nil
	}
	if current != mentorPending && !(current == mentorAccepted && next == mentorWithdrawn) {
		return errMentorRequestSettled
	}
	updated := record
	updated.Status = next
	s.records[key] = updated
	if err := statefile.WriteJSON(s.path, s.records); err != nil {
		s.records[key] = record
		return err
	}
	return nil
}

type mentorRequestView struct {
	Name       string       `json:"name"`
	ProfileRef string       `json:"profileRef,omitempty"`
	Topic      string       `json:"topic"`
	Status     mentorStatus `json:"status"`
	CreatedAt  time.Time    `json:"createdAt"`
}

func mentorRecipient(ref string, owner int64) string {
	if owner > 0 {
		return strconv.FormatInt(owner, 10)
	}
	return ref
}

func (s *server) listMentorRequests(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	store := s.config.MentorRequests
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Заявки временно недоступны.")
		return
	}
	outgoing, incoming := []mentorRequestView{}, []mentorRequestView{}
	owner := strconv.FormatInt(user, 10)
	store.mu.RLock()
	for _, record := range store.records {
		if record.ApplicantID == user {
			recipient, err := strconv.ParseInt(record.Recipient, 10, 64)
			var ref string
			switch {
			case err == nil && recipient > 0 && s.config.ProfileReferences != nil:
				ref = s.config.ProfileReferences.Seal(recipient)
			case strings.HasPrefix(record.Recipient, "mentor-"):
				ref = record.Recipient
			case err != nil || recipient <= 0:
				continue
			}
			outgoing = append(outgoing, mentorRequestView{Name: record.MentorName, ProfileRef: ref, Topic: record.Topic, Status: record.status(), CreatedAt: record.CreatedAt})
		}
		if record.Recipient == owner {
			incoming = append(incoming, mentorRequestView{Name: record.ApplicantName, Topic: record.Topic, Status: record.status(), CreatedAt: record.CreatedAt})
		}
	}
	store.mu.RUnlock()
	for _, list := range [][]mentorRequestView{outgoing, incoming} {
		sort.SliceStable(list, func(i, j int) bool { return list[i].CreatedAt.After(list[j].CreatedAt) })
	}
	reply(w, http.StatusOK, map[string][]mentorRequestView{"outgoing": outgoing, "incoming": incoming})
}

func (s *server) createMentorRequest(w http.ResponseWriter, r *http.Request) {
	user, err := s.requestUser(r)
	if err != nil || user.ID == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	store := s.config.MentorRequests
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Заявки временно недоступны.")
		return
	}
	ref := r.PathValue("ref")
	mentor, owner, err := s.findPublicProfile(ref)
	if err != nil {
		profileLookupError(w, err)
		return
	}
	if owner == user.ID {
		fail(w, http.StatusForbidden, "Нельзя отправить заявку самому себе.")
		return
	}
	if !mentor.AvailableToMentor {
		fail(w, http.StatusConflict, "Этот участник сейчас не принимает заявки.")
		return
	}
	var payload struct {
		Name          string          `json:"name"`
		Topic         string          `json:"topic"`
		LegacyContact json.RawMessage `json:"contact"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, http.StatusBadRequest, "Не удалось прочитать заявку.")
		return
	}
	payload.Name = strings.TrimSpace(payload.Name)
	payload.Topic = strings.TrimSpace(payload.Topic)
	if payload.Name == "" || payload.Topic == "" || utf8.RuneCountInString(payload.Name) > 60 ||
		utf8.RuneCountInString(payload.Topic) > 500 {
		fail(w, http.StatusUnprocessableEntity, "Укажите имя и тему заявки. Проверьте длину полей.")
		return
	}
	if err := store.save(mentorRequest{ApplicantID: user.ID, Recipient: mentorRecipient(ref, owner), ApplicantName: payload.Name,
		TelegramName: user.DisplayName(), TelegramNick: user.Username,
		MentorName: mentor.DisplayName, Topic: payload.Topic, Status: mentorPending, CreatedAt: s.now()}); err != nil {
		slog.Error("save mentor request", "error", err)
		fail(w, http.StatusInternalServerError, "Не удалось сохранить заявку. Попробуйте ещё раз.")
		return
	}
	reply(w, http.StatusOK, map[string]bool{"submitted": true})
}

func (s *server) withdrawMentorRequest(w http.ResponseWriter, r *http.Request) {
	user, err := s.userID(r)
	if err != nil || user == 0 {
		fail(w, http.StatusUnauthorized, "Откройте мини-приложение заново через Telegram.")
		return
	}
	ref := r.PathValue("ref")
	if !strings.HasPrefix(ref, "mentor-") {
		var ok bool
		var owner int64
		if s.config.ProfileReferences != nil {
			owner, ok = s.config.ProfileReferences.Open(ref)
		}
		if !ok {
			fail(w, http.StatusNotFound, "Заявка не найдена.")
			return
		}
		ref = mentorRecipient(ref, owner)
	}
	s.changeMentorRequestStatus(w, strconv.FormatInt(user, 10)+"/"+ref, mentorWithdrawn)
}

func (s *server) reviewMentorRequest(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Status mentorStatus `json:"status"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF ||
		(payload.Status != mentorAccepted && payload.Status != mentorRejected) {
		fail(w, http.StatusBadRequest, "Выберите, принять или отклонить заявку.")
		return
	}
	recipient := r.PathValue("recipient")
	if strings.HasPrefix(recipient, "example-") {
		fail(w, http.StatusNotFound, "Заявка не найдена.")
		return
	}
	s.changeMentorRequestStatus(w, r.PathValue("applicant")+"/"+recipient, payload.Status)
}

func (s *server) changeMentorRequestStatus(w http.ResponseWriter, key string, status mentorStatus) {
	store := s.config.MentorRequests
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Заявки временно недоступны.")
		return
	}
	err := store.changeStatus(key, status)
	switch {
	case errors.Is(err, errMentorRequestMissing):
		fail(w, http.StatusNotFound, "Заявка не найдена.")
	case errors.Is(err, errMentorRequestSettled):
		fail(w, http.StatusConflict, "Статус заявки уже изменился. Обновите список.")
	case err != nil:
		slog.Error("update mentor request status", "error", err)
		fail(w, http.StatusInternalServerError, "Не удалось изменить статус заявки. Попробуйте ещё раз.")
	default:
		reply(w, http.StatusOK, map[string]mentorStatus{"status": status})
	}
}

type adminMentorRequestView struct {
	ID            string       `json:"id"`
	ApplicantName string       `json:"applicantName"`
	TelegramID    string       `json:"telegramId"`
	TelegramName  string       `json:"telegramName,omitempty"`
	TelegramNick  string       `json:"telegramUsername,omitempty"`
	ProfileName   string       `json:"profileName,omitempty"`
	FullName      string       `json:"fullName,omitempty"`
	StudyGroup    string       `json:"studyGroup,omitempty"`
	About         string       `json:"about,omitempty"`
	Skills        []string     `json:"skills,omitempty"`
	Interests     []string     `json:"interests,omitempty"`
	MentorName    string       `json:"mentorName"`
	Topic         string       `json:"topic"`
	Status        mentorStatus `json:"status"`
	CreatedAt     time.Time    `json:"createdAt"`
}

func (s *server) adminMentorRequests(w http.ResponseWriter, _ *http.Request) {
	store := s.config.MentorRequests
	if store == nil {
		fail(w, http.StatusServiceUnavailable, "Заявки временно недоступны.")
		return
	}
	store.mu.RLock()
	items := make([]adminMentorRequestView, 0, len(store.records))
	for key, record := range store.records {
		if strings.HasPrefix(record.Recipient, "example-") {
			continue
		}
		items = append(items, adminMentorRequestView{
			ID: key, ApplicantName: record.ApplicantName, TelegramID: strconv.FormatInt(record.ApplicantID, 10),
			TelegramName: record.TelegramName, TelegramNick: record.TelegramNick, MentorName: record.MentorName,
			Topic: record.Topic, Status: record.status(), CreatedAt: record.CreatedAt,
		})
	}
	store.mu.RUnlock()
	for i := range items {
		if s.config.Profiles == nil {
			break
		}
		item := &items[i]
		user, _ := strconv.ParseInt(item.TelegramID, 10, 64)
		p, err := s.config.Profiles.Get(user)
		if err != nil {
			slog.Error("load applicant profile", "error", err)
			fail(w, http.StatusInternalServerError, "Не удалось загрузить информацию о заявителях.")
			return
		}
		if p != nil {
			item.ProfileName, item.FullName, item.StudyGroup = p.DisplayName, p.FullName, p.StudyGroup
			item.About, item.Skills, item.Interests = p.About, p.Skills, p.Interests
			if item.TelegramNick == "" {
				item.TelegramNick = p.TelegramUsername
			}
		}
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].CreatedAt.Equal(items[j].CreatedAt) {
			return items[i].ID < items[j].ID
		}
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})
	reply(w, http.StatusOK, items)
}
