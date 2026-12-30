package service

import (
	"errors"
	"math"
	"sort"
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

	Pause(id string) (*model.FocusSession, error)
	Resume(id string) (*model.FocusSession, error)
	Complete(id string, req model.EndFocusRequest) (*model.FocusSession, error)
	Abandon(id string, req model.EndFocusRequest) (*model.FocusSession, error)
	Interrupt(id string, req model.InterruptFocusRequest) (*model.FocusInterruption, error)
	ListInterruptions(id string) ([]model.FocusInterruption, error)

	Stats(workspaceID, user, from, to string) (*model.FocusStats, error)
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

// transition loads a session, checks it is in one of the allowed statuses, applies change, and saves it
// guarded on the status it was read in, so a racing request cannot double-pause or double-end it.
func (s *focusService) transition(id string, allowed []model.FocusStatus, wrongStatus error,
	change func(f *model.FocusSession, now time.Time)) (*model.FocusSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	ok := false
	for _, st := range allowed {
		ok = ok || f.Status == st
	}
	if !ok {
		if !f.Status.IsActive() {
			return nil, model.ErrFocusSessionEnded
		}
		return nil, wrongStatus
	}
	from := f.Status
	now := s.now().UTC()
	change(f, now)
	saved, err := s.repo.TransitionSession(f, from)
	if err != nil {
		return nil, err
	}
	if !saved {
		return nil, wrongStatus
	}
	f.ComputeTiming(now)
	return f, nil
}

func (s *focusService) Pause(id string) (*model.FocusSession, error) {
	return s.transition(id, []model.FocusStatus{model.FocusStatusRunning}, model.ErrFocusSessionNotRunning,
		func(f *model.FocusSession, now time.Time) {
			f.Status = model.FocusStatusPaused
			f.PausedAt = &now
		})
}

func (s *focusService) Resume(id string) (*model.FocusSession, error) {
	return s.transition(id, []model.FocusStatus{model.FocusStatusPaused}, model.ErrFocusSessionNotPaused,
		func(f *model.FocusSession, now time.Time) {
			foldPause(f, now)
			f.Status = model.FocusStatusRunning
		})
}

// foldPause adds an in-progress pause to the paused total and clears it
func foldPause(f *model.FocusSession, now time.Time) {
	if f.PausedAt != nil {
		f.PausedSeconds += max(0, int(now.Sub(*f.PausedAt).Seconds()))
		f.PausedAt = nil
	}
}

func (s *focusService) end(id string, status model.FocusStatus, note string) (*model.FocusSession, error) {
	active := []model.FocusStatus{model.FocusStatusRunning, model.FocusStatusPaused}
	return s.transition(id, active, model.ErrFocusSessionEnded, func(f *model.FocusSession, now time.Time) {
		foldPause(f, now)
		f.Status = status
		f.EndedAt = &now
		f.ActualSeconds = f.ElapsedSecondsAt(now)
		if n := strings.TrimSpace(note); n != "" {
			f.Note = n
		}
	})
}

// Complete ends a session as done, recording the time actually on the clock (pauses excluded)
func (s *focusService) Complete(id string, req model.EndFocusRequest) (*model.FocusSession, error) {
	return s.end(id, model.FocusStatusCompleted, req.Note)
}

// Abandon ends a session early; its time is kept but it does not count toward the Pomodoro cycle
func (s *focusService) Abandon(id string, req model.EndFocusRequest) (*model.FocusSession, error) {
	return s.end(id, model.FocusStatusAbandoned, req.Note)
}

// Interrupt logs something that broke concentration during a running session
func (s *focusService) Interrupt(id string, req model.InterruptFocusRequest) (*model.FocusInterruption, error) {
	src := req.Source
	if src == "" {
		src = model.InterruptionExternal
	}
	if src != model.InterruptionInternal && src != model.InterruptionExternal {
		return nil, errors.New("source must be internal or external")
	}
	f, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	if !f.Status.IsActive() {
		return nil, model.ErrFocusSessionEnded
	}
	i := &model.FocusInterruption{
		ID:        "fint_" + uuid.New().String(),
		SessionID: id,
		Source:    src,
		Reason:    strings.TrimSpace(req.Reason),
		At:        s.now().UTC(),
	}
	if err := s.repo.AddInterruption(i); err != nil {
		return nil, err
	}
	return i, nil
}

func (s *focusService) ListInterruptions(id string) ([]model.FocusInterruption, error) {
	if _, err := s.repo.GetSessionByID(id); err != nil {
		return nil, err
	}
	return s.repo.ListInterruptions(id)
}

func roundMinutes(seconds int) float64 {
	return math.Round(float64(seconds)/60*100) / 100
}

// Stats summarises ended sessions that started between from and to (inclusive YYYY-MM-DD days, UTC);
// the default range is the last seven days including today. Abandoned focus time still counts as focus
// time, but only completed sessions count toward the completion rate and the best hour.
func (s *focusService) Stats(workspaceID, user, from, to string) (*model.FocusStats, error) {
	settings, err := s.GetSettings(workspaceID, user)
	if err != nil {
		return nil, err
	}
	today := model.HabitDate(s.now())
	toDay, fromDay := today, today.AddDate(0, 0, -6)
	if to != "" {
		if toDay, err = model.ParseHabitDay(to); err != nil {
			return nil, err
		}
	}
	if from != "" {
		if fromDay, err = model.ParseHabitDay(from); err != nil {
			return nil, err
		}
	} else if to != "" {
		fromDay = toDay.AddDate(0, 0, -6)
	}
	if fromDay.After(toDay) {
		return nil, errors.New("from must not be after to")
	}
	if toDay.Sub(fromDay) > 366*24*time.Hour {
		return nil, errors.New("range cannot exceed 366 days")
	}
	end := toDay.AddDate(0, 0, 1)

	sessions, err := s.repo.ListEndedSessions(settings.WorkspaceID, settings.User, fromDay, end)
	if err != nil {
		return nil, err
	}
	sources, err := s.repo.CountInterruptionsBySource(settings.WorkspaceID, settings.User, fromDay, end)
	if err != nil {
		return nil, err
	}

	st := &model.FocusStats{
		WorkspaceID: settings.WorkspaceID, User: settings.User,
		From: fromDay.Format(model.HabitDayLayout), To: toDay.Format(model.HabitDayLayout),
		InternalInterruptions: sources[model.InterruptionInternal],
		ExternalInterruptions: sources[model.InterruptionExternal],
		Days:                  []model.FocusDayStats{}, Tasks: []model.FocusTaskTime{},
	}
	type acc struct{ focus, brk, completed, abandoned, interruptions int }
	days := map[string]*acc{}
	tasks := map[string]*model.FocusTaskTime{}
	taskSecs := map[string]int{}
	hourSecs := map[int]int{}
	focusSecs, focusSessions := 0, 0

	for _, f := range sessions {
		day := f.StartedAt.UTC().Format(model.HabitDayLayout)
		a := days[day]
		if a == nil {
			a = &acc{}
			days[day] = a
		}
		a.interruptions += f.Interruptions
		st.Interruptions += f.Interruptions
		if f.Kind != model.FocusKindFocus {
			a.brk += f.ActualSeconds
			continue
		}
		focusSecs += f.ActualSeconds
		focusSessions++
		a.focus += f.ActualSeconds
		if f.Status == model.FocusStatusCompleted {
			a.completed++
			st.CompletedFocus++
			hourSecs[f.StartedAt.UTC().Hour()] += f.ActualSeconds
		} else {
			a.abandoned++
			st.AbandonedFocus++
		}
		if f.TaskID != "" {
			t := tasks[f.TaskID]
			if t == nil {
				t = &model.FocusTaskTime{TaskID: f.TaskID}
				tasks[f.TaskID] = t
			}
			t.Sessions++
			taskSecs[f.TaskID] += f.ActualSeconds
		}
	}

	for d := fromDay; !d.After(toDay); d = d.AddDate(0, 0, 1) {
		key := d.Format(model.HabitDayLayout)
		a := days[key]
		if a == nil {
			a = &acc{}
		}
		ds := model.FocusDayStats{
			Day: key, FocusMinutes: roundMinutes(a.focus), BreakMinutes: roundMinutes(a.brk),
			CompletedSessions: a.completed, AbandonedSessions: a.abandoned, Interruptions: a.interruptions,
			GoalMinutes: settings.DailyGoalMinutes,
		}
		if settings.DailyGoalMinutes > 0 {
			ds.GoalProgress = math.Min(1, ds.FocusMinutes/float64(settings.DailyGoalMinutes))
			ds.GoalMet = ds.FocusMinutes >= float64(settings.DailyGoalMinutes)
		}
		if ds.GoalMet {
			st.GoalDaysMet++
		}
		st.Days = append(st.Days, ds)
	}

	for id, t := range tasks {
		t.FocusMinutes = roundMinutes(taskSecs[id])
		st.Tasks = append(st.Tasks, *t)
	}
	sort.Slice(st.Tasks, func(i, j int) bool {
		if st.Tasks[i].FocusMinutes != st.Tasks[j].FocusMinutes {
			return st.Tasks[i].FocusMinutes > st.Tasks[j].FocusMinutes
		}
		return st.Tasks[i].TaskID < st.Tasks[j].TaskID
	})

	best, bestSecs := -1, 0
	for h := range 24 {
		if hourSecs[h] > bestSecs {
			best, bestSecs = h, hourSecs[h]
		}
	}
	if best >= 0 {
		st.BestHour = &best
	}

	st.TotalFocusMinutes = roundMinutes(focusSecs)
	if ended := st.CompletedFocus + st.AbandonedFocus; ended > 0 {
		st.CompletionRate = float64(st.CompletedFocus) / float64(ended)
	}
	if focusSessions > 0 {
		st.AvgFocusMinutes = roundMinutes(focusSecs / focusSessions)
	}
	if focusSecs > 0 {
		st.InterruptionsPerHour = math.Round(float64(st.Interruptions)/(float64(focusSecs)/3600)*100) / 100
	}
	return st, nil
}
