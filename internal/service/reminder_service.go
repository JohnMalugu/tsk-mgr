package service

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// ReminderService defines business logic for task reminders, snoozing, dispatch, and task watchers
type ReminderService interface {
	CreateReminder(req model.CreateReminderRequest) (*model.TaskReminder, error)
	GetReminder(id string) (*model.TaskReminder, error)
	ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error)
	UpdateReminder(id string, req model.UpdateReminderRequest) (*model.TaskReminder, error)
	DeleteReminder(id string) error

	SnoozeReminder(id string, minutes int) (*model.TaskReminder, error)
	CancelReminder(id string) (*model.TaskReminder, error)
	DispatchDue(now time.Time) ([]model.ReminderDispatch, error)

	AddWatcher(req model.AddWatcherRequest) (*model.TaskWatcher, error)
	ListWatchers(workspaceID, taskID, userID string) ([]model.TaskWatcher, error)
	RemoveWatcher(id string) error

	GetAnalytics(workspaceID string) (*model.ReminderAnalytics, error)
}

type reminderService struct {
	repo repository.ReminderRepository
}

// NewReminderService creates a new ReminderService
func NewReminderService(repo repository.ReminderRepository) ReminderService {
	return &reminderService{repo: repo}
}

// normalizeRemindAt stores reminder times in UTC at whole-second precision, matching due_unix
func normalizeRemindAt(t time.Time) time.Time {
	return t.UTC().Truncate(time.Second)
}

func (s *reminderService) CreateReminder(req model.CreateReminderRequest) (*model.TaskReminder, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	channel := req.Channel
	if channel == "" {
		channel = model.ReminderChannelInApp
	}
	recurrence := req.Recurrence
	if recurrence == "" {
		recurrence = model.ReminderRecurNone
	}
	now := time.Now().UTC()

	r := &model.TaskReminder{
		ID:             "rem_" + uuid.New().String(),
		WorkspaceID:    ws,
		TaskID:         strings.TrimSpace(req.TaskID),
		Recipient:      strings.TrimSpace(req.Recipient),
		Note:           strings.TrimSpace(req.Note),
		Channel:        channel,
		Recurrence:     recurrence,
		NotifyWatchers: req.NotifyWatchers,
		RemindAt:       normalizeRemindAt(req.RemindAt),
		Status:         model.ReminderStatusPending,
		CreatedBy:      strings.TrimSpace(req.CreatedBy),
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.repo.CreateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *reminderService) GetReminder(id string) (*model.TaskReminder, error) {
	return s.repo.GetReminderByID(id)
}

func (s *reminderService) ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error) {
	return s.repo.ListReminders(filter)
}

// openReminder loads a reminder and rejects changes to sent or cancelled ones
func (s *reminderService) openReminder(id string) (*model.TaskReminder, error) {
	r, err := s.repo.GetReminderByID(id)
	if err != nil {
		return nil, err
	}
	if !r.Status.IsOpen() {
		return nil, fmt.Errorf("%w: %s is %s", model.ErrReminderClosed, r.ID, r.Status)
	}
	return r, nil
}

func (s *reminderService) UpdateReminder(id string, req model.UpdateReminderRequest) (*model.TaskReminder, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	r, err := s.openReminder(id)
	if err != nil {
		return nil, err
	}
	if req.Note != nil {
		r.Note = strings.TrimSpace(*req.Note)
	}
	if req.Channel != nil {
		r.Channel = *req.Channel
	}
	if req.Recurrence != nil {
		r.Recurrence = *req.Recurrence
	}
	if req.NotifyWatchers != nil {
		r.NotifyWatchers = *req.NotifyWatchers
	}
	if req.RemindAt != nil {
		r.RemindAt = normalizeRemindAt(*req.RemindAt)
		r.Status = model.ReminderStatusPending
	}
	r.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *reminderService) DeleteReminder(id string) error {
	return s.repo.DeleteReminder(id)
}

const (
	defaultSnoozeMinutes = 15
	maxSnoozeMinutes     = 7 * 24 * 60
)

// SnoozeReminder pushes an open reminder to now + minutes (default 15, at most 7 days)
func (s *reminderService) SnoozeReminder(id string, minutes int) (*model.TaskReminder, error) {
	if minutes == 0 {
		minutes = defaultSnoozeMinutes
	}
	if minutes < 0 || minutes > maxSnoozeMinutes {
		return nil, errors.New("snooze minutes must be between 1 and 10080 (7 days)")
	}
	r, err := s.openReminder(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	r.RemindAt = normalizeRemindAt(now.Add(time.Duration(minutes) * time.Minute))
	r.Status = model.ReminderStatusSnoozed
	r.SnoozeCount++
	r.UpdatedAt = now
	if err := s.repo.UpdateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *reminderService) CancelReminder(id string) (*model.TaskReminder, error) {
	r, err := s.openReminder(id)
	if err != nil {
		return nil, err
	}
	r.Status = model.ReminderStatusCancelled
	r.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateReminder(r); err != nil {
		return nil, err
	}
	return r, nil
}

// nextOccurrence returns the first recurrence slot after now, stepping from the reminder's last scheduled time.
// It returns false for one-off reminders.
func nextOccurrence(from time.Time, rec model.ReminderRecurrence, now time.Time) (time.Time, bool) {
	var step func(time.Time) time.Time
	switch rec {
	case model.ReminderRecurDaily:
		step = func(t time.Time) time.Time { return t.AddDate(0, 0, 1) }
	case model.ReminderRecurWeekly:
		step = func(t time.Time) time.Time { return t.AddDate(0, 0, 7) }
	case model.ReminderRecurWeekdays:
		step = func(t time.Time) time.Time {
			t = t.AddDate(0, 0, 1)
			for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
				t = t.AddDate(0, 0, 1)
			}
			return t
		}
	default:
		return time.Time{}, false
	}
	next := step(from)
	for !next.After(now) {
		next = step(next)
	}
	return next, true
}

// DispatchDue fires every open reminder due at or before now. One-off reminders become sent; recurring
// ones roll forward to their next slot. Each fired reminder is claimed atomically, so concurrent
// dispatch runs never fire the same reminder twice. Recipients include task watchers when requested.
func (s *reminderService) DispatchDue(now time.Time) ([]model.ReminderDispatch, error) {
	now = now.UTC()
	due, err := s.repo.ListDueReminders(now.Unix(), 500)
	if err != nil {
		return nil, err
	}

	fired := []model.ReminderDispatch{}
	for i := range due {
		r := due[i]
		expectedDue := r.RemindAt.Unix()
		sentAt := now
		r.SentCount++
		r.LastSentAt = &sentAt
		r.UpdatedAt = now
		if next, ok := nextOccurrence(r.RemindAt, r.Recurrence, now); ok {
			r.RemindAt = normalizeRemindAt(next)
			r.Status = model.ReminderStatusPending
		} else {
			r.Status = model.ReminderStatusSent
		}

		claimed, err := s.repo.ClaimReminderDispatch(&r, expectedDue)
		if err != nil {
			return fired, err
		}
		if !claimed {
			continue
		}
		recipients, err := s.recipientsFor(&r)
		if err != nil {
			return fired, err
		}
		fired = append(fired, model.ReminderDispatch{Reminder: r, Recipients: recipients})
	}
	return fired, nil
}

// recipientsFor returns the reminder's recipient plus, if requested, the task's watchers (deduplicated)
func (s *reminderService) recipientsFor(r *model.TaskReminder) ([]string, error) {
	recipients := []string{r.Recipient}
	if !r.NotifyWatchers {
		return recipients, nil
	}
	watchers, err := s.repo.ListWatchers(r.WorkspaceID, r.TaskID, "")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{r.Recipient: true}
	for _, w := range watchers {
		if !seen[w.UserID] {
			seen[w.UserID] = true
			recipients = append(recipients, w.UserID)
		}
	}
	return recipients, nil
}

func (s *reminderService) AddWatcher(req model.AddWatcherRequest) (*model.TaskWatcher, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	w := &model.TaskWatcher{
		ID:          "wat_" + uuid.New().String(),
		WorkspaceID: ws,
		TaskID:      strings.TrimSpace(req.TaskID),
		UserID:      strings.TrimSpace(req.UserID),
		Reason:      strings.TrimSpace(req.Reason),
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.AddWatcher(w); err != nil {
		return nil, err
	}
	return w, nil
}

func (s *reminderService) ListWatchers(workspaceID, taskID, userID string) ([]model.TaskWatcher, error) {
	return s.repo.ListWatchers(workspaceID, taskID, userID)
}

func (s *reminderService) RemoveWatcher(id string) error {
	return s.repo.RemoveWatcher(id)
}

func (s *reminderService) GetAnalytics(workspaceID string) (*model.ReminderAnalytics, error) {
	if strings.TrimSpace(workspaceID) == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetReminderAnalytics(workspaceID, time.Now().Unix())
}
