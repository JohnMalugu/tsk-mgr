package service

import (
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// FocusService defines business logic for Pomodoro focus sessions, interruptions, and focus stats
type FocusService interface {
	GetSettings(workspaceID, user string) (*model.FocusSettings, error)
	UpdateSettings(workspaceID, user string, req model.UpdateFocusSettingsRequest) (*model.FocusSettings, error)

	Suggest(workspaceID, user string) (*model.FocusSuggestion, error)

	Start(req model.StartFocusRequest) (*model.FocusSession, error)
	GetSession(id string) (*model.FocusSession, error)
	GetActive(workspaceID, user string) (*model.FocusSession, error)
	ListSessions(filter model.FocusSessionFilter) ([]model.FocusSession, int, error)
}

// focusCycleReset is how long a pause between sessions starts a fresh Pomodoro cycle
const focusCycleReset = time.Hour

type focusService struct {
	repo repository.FocusRepository
	now  func() time.Time
	// mu serializes read-modify-write changes to a session (pause, resume, end) so elapsed time stays exact
	mu sync.Mutex
}

// NewFocusService creates a new FocusService
func NewFocusService(repo repository.FocusRepository) FocusService {
	return newFocusServiceWithClock(repo, time.Now)
}

// newFocusServiceWithClock lets tests drive time, which every timer depends on
func newFocusServiceWithClock(repo repository.FocusRepository, now func() time.Time) *focusService {
	return &focusService{repo: repo, now: now}
}

func focusWorkspace(ws string) string {
	if ws == "" {
		return "ws_1"
	}
	return ws
}

// GetSettings returns the user's settings, falling back to the classic Pomodoro defaults
func (s *focusService) GetSettings(workspaceID, user string) (*model.FocusSettings, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, errors.New("user is required")
	}
	ws := focusWorkspace(workspaceID)
	saved, err := s.repo.GetSettings(ws, user)
	if err != nil {
		return nil, err
	}
	if saved != nil {
		return saved, nil
	}
	def := model.DefaultFocusSettings(ws, user)
	return &def, nil
}

func (s *focusService) UpdateSettings(workspaceID, user string, req model.UpdateFocusSettingsRequest) (*model.FocusSettings, error) {
	cur, err := s.GetSettings(workspaceID, user)
	if err != nil {
		return nil, err
	}
	apply := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	apply(&cur.FocusMinutes, req.FocusMinutes)
	apply(&cur.ShortBreakMinutes, req.ShortBreakMinutes)
	apply(&cur.LongBreakMinutes, req.LongBreakMinutes)
	apply(&cur.LongBreakEvery, req.LongBreakEvery)
	apply(&cur.DailyGoalMinutes, req.DailyGoalMinutes)
	if err := cur.Validate(); err != nil {
		return nil, err
	}
	cur.UpdatedAt = s.now().UTC()
	if err := s.repo.SaveSettings(cur); err != nil {
		return nil, err
	}
	return cur, nil
}

// Suggest works out the next step of the Pomodoro cycle: focus after a break, a short break after focus,
// and a long break after every LongBreakEvery completed focus sessions. Abandoned focus sessions do not
// count toward the cycle, and a gap of an hour or more since the last session starts a fresh cycle.
func (s *focusService) Suggest(workspaceID, user string) (*model.FocusSuggestion, error) {
	settings, err := s.GetSettings(workspaceID, user)
	if err != nil {
		return nil, err
	}
	ws, user := settings.WorkspaceID, settings.User
	now := s.now().UTC()

	if active, err := s.repo.GetActiveSession(ws, user); err == nil {
		return &model.FocusSuggestion{
			Kind: active.Kind, PlannedMinutes: active.PlannedMinutes, ActiveSessionID: active.ID,
			Reason: "finish or end the current session first",
		}, nil
	} else if !errors.Is(err, model.ErrNoActiveFocusSession) {
		return nil, err
	}

	recent, err := s.repo.ListEndedSessions(ws, user, now.Add(-24*time.Hour), now.Add(time.Minute))
	if err != nil {
		return nil, err
	}
	// Keep only the unbroken run of sessions leading up to now
	start := len(recent)
	for i := len(recent) - 1; i >= 0; i-- {
		next := now
		if i+1 < len(recent) {
			next = recent[i+1].StartedAt
		}
		if recent[i].EndedAt == nil || next.Sub(*recent[i].EndedAt) >= focusCycleReset {
			break
		}
		start = i
	}
	run := recent[start:]

	inCycle := 0
	for i := len(run) - 1; i >= 0; i-- {
		if run[i].Kind == model.FocusKindLongBreak {
			break
		}
		if run[i].Kind == model.FocusKindFocus && run[i].Status == model.FocusStatusCompleted {
			inCycle++
		}
	}
	every := settings.LongBreakEvery

	sug := &model.FocusSuggestion{FocusInCycle: inCycle}
	last := len(run) - 1
	switch {
	case last >= 0 && run[last].Kind == model.FocusKindFocus && run[last].Status == model.FocusStatusCompleted && inCycle%every == 0:
		sug.Kind, sug.Reason = model.FocusKindLongBreak, "you finished a full cycle: take a long break"
	case last >= 0 && run[last].Kind == model.FocusKindFocus && run[last].Status == model.FocusStatusCompleted:
		sug.Kind, sug.Reason = model.FocusKindShortBreak, "focus session done: take a short break"
	case last >= 0 && run[last].Kind == model.FocusKindFocus:
		sug.Kind, sug.Reason = model.FocusKindFocus, "the last focus session was abandoned: try again"
	case last >= 0:
		sug.Kind, sug.Reason = model.FocusKindFocus, "break over: back to focus"
	default:
		sug.Kind, sug.Reason = model.FocusKindFocus, "start a new cycle"
	}
	sug.PlannedMinutes = settings.MinutesFor(sug.Kind)
	if sug.Kind != model.FocusKindLongBreak {
		sug.UntilLongBreak = every - inCycle%every
	}
	return sug, nil
}

// Start puts a new session on the clock. With no kind it follows the cycle's suggestion, and with no
// planned length it uses the user's setting for that kind. A user can have only one active session.
func (s *focusService) Start(req model.StartFocusRequest) (*model.FocusSession, error) {
	if req.Kind != "" && !req.Kind.IsValid() {
		return nil, errors.New("invalid kind: use focus, short_break, or long_break")
	}
	if req.PlannedMinutes < 0 || req.PlannedMinutes > 240 {
		return nil, errors.New("planned_minutes must be between 1 and 240")
	}
	settings, err := s.GetSettings(req.WorkspaceID, req.User)
	if err != nil {
		return nil, err
	}
	kind := req.Kind
	if kind == "" {
		sug, err := s.Suggest(settings.WorkspaceID, settings.User)
		if err != nil {
			return nil, err
		}
		if sug.ActiveSessionID != "" {
			return nil, model.ErrFocusSessionActive
		}
		kind = sug.Kind
	}
	planned := req.PlannedMinutes
	if planned == 0 {
		planned = settings.MinutesFor(kind)
	}
	taskID := strings.TrimSpace(req.TaskID)
	if kind != model.FocusKindFocus {
		taskID = "" // breaks are never time spent on a task
	}
	f := &model.FocusSession{
		ID:             "foc_" + uuid.New().String(),
		WorkspaceID:    settings.WorkspaceID,
		User:           settings.User,
		TaskID:         taskID,
		Label:          strings.TrimSpace(req.Label),
		Kind:           kind,
		PlannedMinutes: planned,
		Status:         model.FocusStatusRunning,
		StartedAt:      s.now().UTC(),
	}
	if err := s.repo.CreateSession(f); err != nil {
		return nil, err
	}
	f.ComputeTiming(s.now())
	return f, nil
}

func (s *focusService) GetSession(id string) (*model.FocusSession, error) {
	f, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	f.ComputeTiming(s.now())
	return f, nil
}

// GetActive returns the user's running or paused session with its live elapsed and remaining time
func (s *focusService) GetActive(workspaceID, user string) (*model.FocusSession, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, errors.New("user is required")
	}
	f, err := s.repo.GetActiveSession(focusWorkspace(workspaceID), user)
	if err != nil {
		return nil, err
	}
	f.ComputeTiming(s.now())
	return f, nil
}

func (s *focusService) ListSessions(filter model.FocusSessionFilter) ([]model.FocusSession, int, error) {
	items, total, err := s.repo.ListSessions(filter)
	if err != nil {
		return nil, 0, err
	}
	now := s.now()
	for i := range items {
		items[i].ComputeTiming(now)
	}
	return items, total, nil
}
