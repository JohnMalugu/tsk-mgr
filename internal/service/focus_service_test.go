package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

// testClock is a manually advanced clock, safe for concurrent reads
type testClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *testClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *testClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func setupFocusTestService(t *testing.T, start time.Time) (*focusService, *testClock) {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	clock := &testClock{t: start}
	return newFocusServiceWithClock(repository.NewFocusRepository(sqliteDB), clock.Now), clock
}

// runFocus starts a session (an empty kind follows the cycle), lets it run, and completes it
func runFocus(t *testing.T, svc *focusService, clock *testClock, kind model.FocusKind, taskID string, d time.Duration) *model.FocusSession {
	t.Helper()
	f, err := svc.Start(model.StartFocusRequest{User: "john", Kind: kind, TaskID: taskID})
	if err != nil {
		t.Fatalf("start %s: %v", kind, err)
	}
	clock.Advance(d)
	done, err := svc.Complete(f.ID, model.EndFocusRequest{})
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	return done
}

func mustSuggest(t *testing.T, svc *focusService) *model.FocusSuggestion {
	t.Helper()
	sug, err := svc.Suggest("", "john")
	if err != nil {
		t.Fatalf("suggest: %v", err)
	}
	return sug
}

func TestFocus_TimerAndPomodoroCycle(t *testing.T) {
	svc, clock := setupFocusTestService(t, time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC))

	if sug := mustSuggest(t, svc); sug.Kind != model.FocusKindFocus || sug.PlannedMinutes != 25 || sug.UntilLongBreak != 4 {
		t.Fatalf("first suggestion = %+v", sug)
	}
	f, err := svc.Start(model.StartFocusRequest{User: "john", TaskID: "task_1", Label: "API docs"})
	if err != nil {
		t.Fatalf("start: %v", err)
	}
	if f.Kind != model.FocusKindFocus || f.PlannedMinutes != 25 || f.RemainingSeconds != 1500 {
		t.Fatalf("started = %+v", f)
	}
	if _, err := svc.Start(model.StartFocusRequest{User: "john", Kind: model.FocusKindFocus}); !errors.Is(err, model.ErrFocusSessionActive) {
		t.Fatalf("second start err = %v", err)
	}
	if sug := mustSuggest(t, svc); sug.ActiveSessionID != f.ID {
		t.Fatalf("suggestion during a session = %+v", sug)
	}

	clock.Advance(10 * time.Minute)
	if _, err := svc.Pause(f.ID); err != nil {
		t.Fatalf("pause: %v", err)
	}
	if _, err := svc.Pause(f.ID); !errors.Is(err, model.ErrFocusSessionNotRunning) {
		t.Fatalf("double pause err = %v", err)
	}
	if _, err := svc.Interrupt(f.ID, model.InterruptFocusRequest{}); !errors.Is(err, model.ErrFocusSessionNotRunning) {
		t.Fatalf("interrupt while paused err = %v", err)
	}
	clock.Advance(5 * time.Minute)
	if a, _ := svc.GetActive("", "john"); a.ElapsedSeconds != 600 || a.Status != model.FocusStatusPaused {
		t.Fatalf("paused timer = %d (%s), want 600", a.ElapsedSeconds, a.Status)
	}
	clock.Advance(5 * time.Minute)
	r, err := svc.Resume(f.ID)
	if err != nil || r.PausedSeconds != 600 || r.PausedAt != nil {
		t.Fatalf("resume = %+v, %v", r, err)
	}
	if _, err := svc.Resume(f.ID); !errors.Is(err, model.ErrFocusSessionNotPaused) {
		t.Fatalf("double resume err = %v", err)
	}
	if _, err := svc.Interrupt(f.ID, model.InterruptFocusRequest{Source: model.InterruptionInternal, Reason: "checked chat"}); err != nil {
		t.Fatalf("interrupt: %v", err)
	}
	if _, err := svc.Interrupt(f.ID, model.InterruptFocusRequest{Source: "aliens"}); err == nil {
		t.Fatal("expected an error for an unknown interruption source")
	}
	clock.Advance(15 * time.Minute)
	if a, _ := svc.GetActive("", "john"); a.ElapsedSeconds != 1500 || a.RemainingSeconds != 0 || a.Overrun {
		t.Fatalf("timer at the bell = %+v", a)
	}
	clock.Advance(time.Minute)
	done, err := svc.Complete(f.ID, model.EndFocusRequest{Note: "drafted the endpoints"})
	if err != nil {
		t.Fatalf("complete: %v", err)
	}
	if done.ActualSeconds != 1560 || !done.Overrun || done.Interruptions != 1 || done.Note != "drafted the endpoints" {
		t.Fatalf("completed = %+v", done)
	}
	if _, err := svc.Pause(f.ID); !errors.Is(err, model.ErrFocusSessionEnded) {
		t.Fatalf("pause after complete err = %v", err)
	}
	if items, _ := svc.ListInterruptions(f.ID); len(items) != 1 || items[0].Reason != "checked chat" {
		t.Fatalf("interruptions = %+v", items)
	}

	// Focus, break, focus, break...: the fourth completed focus earns a long break
	if sug := mustSuggest(t, svc); sug.Kind != model.FocusKindShortBreak || sug.FocusInCycle != 1 || sug.UntilLongBreak != 3 {
		t.Fatalf("after one focus = %+v", sug)
	}
	brk := runFocus(t, svc, clock, "", "task_1", 5*time.Minute)
	if brk.Kind != model.FocusKindShortBreak || brk.TaskID != "" {
		t.Fatalf("break = %+v (breaks never carry a task)", brk)
	}
	for range 3 {
		runFocus(t, svc, clock, "", "", 25*time.Minute)
		if sug := mustSuggest(t, svc); sug.Kind == model.FocusKindLongBreak {
			break
		}
		runFocus(t, svc, clock, "", "", 5*time.Minute)
	}
	sug := mustSuggest(t, svc)
	if sug.Kind != model.FocusKindLongBreak || sug.FocusInCycle != 4 || sug.PlannedMinutes != 15 {
		t.Fatalf("after four focus sessions = %+v", sug)
	}
	runFocus(t, svc, clock, "", "", 15*time.Minute)
	if sug := mustSuggest(t, svc); sug.Kind != model.FocusKindFocus || sug.FocusInCycle != 0 || sug.UntilLongBreak != 4 {
		t.Fatalf("after the long break = %+v", sug)
	}

	// An abandoned focus session does not earn a break
	ab, _ := svc.Start(model.StartFocusRequest{User: "john"})
	clock.Advance(3 * time.Minute)
	if _, err := svc.Abandon(ab.ID, model.EndFocusRequest{Note: "fire drill"}); err != nil {
		t.Fatalf("abandon: %v", err)
	}
	if sug := mustSuggest(t, svc); sug.Kind != model.FocusKindFocus {
		t.Fatalf("after abandoning = %+v", sug)
	}

	// Two focus sessions in, then a long gap: the cycle starts over
	runFocus(t, svc, clock, model.FocusKindFocus, "", 25*time.Minute)
	runFocus(t, svc, clock, model.FocusKindFocus, "", 25*time.Minute)
	clock.Advance(2 * time.Hour)
	if sug := mustSuggest(t, svc); sug.Kind != model.FocusKindFocus || sug.FocusInCycle != 0 {
		t.Fatalf("after a two-hour gap = %+v", sug)
	}
}

func TestFocus_SettingsAndStats(t *testing.T) {
	svc, clock := setupFocusTestService(t, time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC))

	zero := 0
	if _, err := svc.UpdateSettings("", "john", model.UpdateFocusSettingsRequest{FocusMinutes: &zero}); err == nil {
		t.Fatal("expected an error for zero-minute focus sessions")
	}
	goal := 60
	s, err := svc.UpdateSettings("", "john", model.UpdateFocusSettingsRequest{DailyGoalMinutes: &goal})
	if err != nil || s.DailyGoalMinutes != 60 || s.FocusMinutes != 25 {
		t.Fatalf("settings = %+v, %v", s, err)
	}

	// 30 Dec, from 10:00: focus on task_a with two interruptions, a break, 30 minutes on task_b, then an abandoned try
	a, _ := svc.Start(model.StartFocusRequest{User: "john", Kind: model.FocusKindFocus, TaskID: "task_a"})
	clock.Advance(5 * time.Minute)
	_, _ = svc.Interrupt(a.ID, model.InterruptFocusRequest{Source: model.InterruptionInternal})
	_, _ = svc.Interrupt(a.ID, model.InterruptFocusRequest{Source: model.InterruptionExternal, Reason: "call"})
	clock.Advance(20 * time.Minute)
	_, _ = svc.Complete(a.ID, model.EndFocusRequest{})
	runFocus(t, svc, clock, model.FocusKindShortBreak, "", 5*time.Minute)
	b, _ := svc.Start(model.StartFocusRequest{User: "john", Kind: model.FocusKindFocus, TaskID: "task_b", PlannedMinutes: 30})
	if b.PlannedMinutes != 30 {
		t.Fatalf("planned override = %d", b.PlannedMinutes)
	}
	clock.Advance(30 * time.Minute)
	_, _ = svc.Complete(b.ID, model.EndFocusRequest{})
	c, _ := svc.Start(model.StartFocusRequest{User: "john", Kind: model.FocusKindFocus, TaskID: "task_a"})
	clock.Advance(10 * time.Minute)
	_, _ = svc.Abandon(c.ID, model.EndFocusRequest{})

	// 31 Dec, 14:00: one more on task_a
	clock.Advance(time.Duration(26*60+50) * time.Minute)
	runFocus(t, svc, clock, model.FocusKindFocus, "task_a", 25*time.Minute)

	st, err := svc.Stats("", "john", "2026-12-30", "2026-12-31")
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.TotalFocusMinutes != 90 || st.CompletedFocus != 3 || st.AbandonedFocus != 1 || st.CompletionRate != 0.75 {
		t.Fatalf("totals = %+v", st)
	}
	if st.Interruptions != 2 || st.InternalInterruptions != 1 || st.ExternalInterruptions != 1 || st.InterruptionsPerHour != 1.33 {
		t.Fatalf("interruptions = %d (%d/%d) %.2f/h", st.Interruptions, st.InternalInterruptions, st.ExternalInterruptions, st.InterruptionsPerHour)
	}
	if len(st.Days) != 2 || st.Days[0].FocusMinutes != 65 || st.Days[0].BreakMinutes != 5 || !st.Days[0].GoalMet ||
		st.Days[1].FocusMinutes != 25 || st.Days[1].GoalMet || st.GoalDaysMet != 1 {
		t.Fatalf("days = %+v", st.Days)
	}
	if len(st.Tasks) != 2 || st.Tasks[0].TaskID != "task_a" || st.Tasks[0].FocusMinutes != 60 || st.Tasks[0].Sessions != 3 {
		t.Fatalf("tasks = %+v", st.Tasks)
	}
	if st.BestHour == nil || *st.BestHour != 10 || st.AvgFocusMinutes != 22.5 {
		t.Fatalf("best hour / avg = %v / %v", st.BestHour, st.AvgFocusMinutes)
	}

	week, err := svc.Stats("", "john", "", "")
	if err != nil || len(week.Days) != 7 || week.To != "2026-12-31" || week.From != "2026-12-25" {
		t.Fatalf("default range = %s..%s (%d days), %v", week.From, week.To, len(week.Days), err)
	}
	if _, err := svc.Stats("", "john", "2026-12-31", "2026-12-01"); err == nil {
		t.Fatal("from after to should be rejected")
	}
}

func TestFocus_ConcurrentStartsAndEnds(t *testing.T) {
	svc, clock := setupFocusTestService(t, time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC))

	var wg sync.WaitGroup
	var mu sync.Mutex
	started := []*model.FocusSession{}
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f, err := svc.Start(model.StartFocusRequest{User: "john", Kind: model.FocusKindFocus})
			if err == nil {
				mu.Lock()
				started = append(started, f)
				mu.Unlock()
			} else if !errors.Is(err, model.ErrFocusSessionActive) {
				t.Errorf("start err = %v", err)
			}
		}()
	}
	wg.Wait()
	if len(started) != 1 {
		t.Fatalf("started %d sessions, want exactly 1", len(started))
	}

	clock.Advance(25 * time.Minute)
	ended := 0
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := svc.Complete(started[0].ID, model.EndFocusRequest{})
			if err == nil {
				mu.Lock()
				ended++
				mu.Unlock()
			} else if !errors.Is(err, model.ErrFocusSessionEnded) {
				t.Errorf("complete err = %v", err)
			}
		}()
	}
	wg.Wait()
	if ended != 1 {
		t.Fatalf("completed %d times, want exactly 1", ended)
	}
	if _, err := svc.GetActive("", "john"); !errors.Is(err, model.ErrNoActiveFocusSession) {
		t.Fatalf("active after completion err = %v", err)
	}
}
