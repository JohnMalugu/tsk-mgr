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

func setupReminderTestService(t *testing.T) ReminderService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return NewReminderService(repository.NewReminderRepository(sqliteDB))
}

func TestReminder_NextOccurrence(t *testing.T) {
	friday := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)
	cases := []struct {
		rec  model.ReminderRecurrence
		now  time.Time
		want time.Time
	}{
		{model.ReminderRecurDaily, friday.Add(time.Second), friday.AddDate(0, 0, 1)},
		{model.ReminderRecurWeekdays, friday.Add(time.Second), time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC)},
		{model.ReminderRecurWeekly, friday.Add(time.Second), friday.AddDate(0, 0, 7)},
		// Catch up past missed slots instead of firing once per missed day
		{model.ReminderRecurDaily, friday.AddDate(0, 0, 3).Add(time.Hour), friday.AddDate(0, 0, 4)},
	}
	for _, c := range cases {
		got, ok := nextOccurrence(friday, c.rec, c.now)
		if !ok || !got.Equal(c.want) {
			t.Fatalf("%s from %v at %v: got %v (ok=%v), want %v", c.rec, friday, c.now, got, ok, c.want)
		}
	}
	if _, ok := nextOccurrence(friday, model.ReminderRecurNone, friday); ok {
		t.Fatal("one-off reminders must not recur")
	}
}

func TestReminder_LifecycleDispatchAndWatchers(t *testing.T) {
	svc := setupReminderTestService(t)
	now := time.Now().UTC()

	// 1. Validation
	if _, err := svc.CreateReminder(model.CreateReminderRequest{TaskID: "t1", Recipient: "amina"}); err == nil {
		t.Fatal("expected error for missing remind_at")
	}
	if _, err := svc.CreateReminder(model.CreateReminderRequest{TaskID: "t1", Recipient: "amina", RemindAt: now, Channel: "fax"}); err == nil {
		t.Fatal("expected error for unknown channel")
	}

	// 2. Watchers, with duplicate protection
	for _, u := range []string{"baraka", "amina", "chen"} {
		if _, err := svc.AddWatcher(model.AddWatcherRequest{WorkspaceID: "ws_rem", TaskID: "task-42", UserID: u}); err != nil {
			t.Fatalf("AddWatcher %s failed: %v", u, err)
		}
	}
	if _, err := svc.AddWatcher(model.AddWatcherRequest{WorkspaceID: "ws_rem", TaskID: "task-42", UserID: "chen"}); err == nil {
		t.Fatal("expected error adding the same watcher twice")
	}

	// 3. Reminders: one-off due (notify watchers), daily due, and one in the future
	oneOff, err := svc.CreateReminder(model.CreateReminderRequest{
		WorkspaceID: "ws_rem", TaskID: "task-42", Recipient: "amina", Note: "Review PR",
		RemindAt: now.Add(-time.Minute), NotifyWatchers: true, Channel: model.ReminderChannelSlack,
	})
	if err != nil || oneOff.Status != model.ReminderStatusPending || oneOff.Recurrence != model.ReminderRecurNone {
		t.Fatalf("CreateReminder failed: err=%v rem=%+v", err, oneOff)
	}
	daily, err := svc.CreateReminder(model.CreateReminderRequest{
		WorkspaceID: "ws_rem", TaskID: "task-7", Recipient: "baraka",
		RemindAt: now.Add(-time.Hour), Recurrence: model.ReminderRecurDaily,
	})
	if err != nil {
		t.Fatalf("CreateReminder daily failed: %v", err)
	}
	future, err := svc.CreateReminder(model.CreateReminderRequest{
		WorkspaceID: "ws_rem", TaskID: "task-7", Recipient: "chen", RemindAt: now.Add(48 * time.Hour),
	})
	if err != nil {
		t.Fatalf("CreateReminder future failed: %v", err)
	}

	// 4. Dispatch fires only due reminders; watchers fan out without duplicating the recipient
	fired, err := svc.DispatchDue(now)
	if err != nil || len(fired) != 2 {
		t.Fatalf("expected 2 dispatched reminders, got %d (err=%v)", len(fired), err)
	}
	byID := map[string]model.ReminderDispatch{}
	for _, f := range fired {
		byID[f.Reminder.ID] = f
	}
	if got := byID[oneOff.ID].Recipients; len(got) != 3 || got[0] != "amina" {
		t.Fatalf("expected amina plus 2 other watchers, got %v", got)
	}
	sent, _ := svc.GetReminder(oneOff.ID)
	if sent.Status != model.ReminderStatusSent || sent.SentCount != 1 || sent.LastSentAt == nil {
		t.Fatalf("one-off reminder not marked sent: %+v", sent)
	}
	rolled, _ := svc.GetReminder(daily.ID)
	if rolled.Status != model.ReminderStatusPending || rolled.SentCount != 1 || !rolled.RemindAt.After(now) ||
		!rolled.RemindAt.Equal(daily.RemindAt.AddDate(0, 0, 1)) {
		t.Fatalf("daily reminder not rolled forward one day: %+v", rolled)
	}
	if again, _ := svc.DispatchDue(now); len(again) != 0 {
		t.Fatalf("expected nothing due on a second dispatch, got %d", len(again))
	}

	// 5. Snooze, reschedule, and closed-reminder protection
	snoozed, err := svc.SnoozeReminder(future.ID, 0)
	if err != nil || snoozed.Status != model.ReminderStatusSnoozed || snoozed.SnoozeCount != 1 {
		t.Fatalf("SnoozeReminder failed: err=%v rem=%+v", err, snoozed)
	}
	if d := snoozed.RemindAt.Sub(now); d < 14*time.Minute || d > 16*time.Minute {
		t.Fatalf("expected default 15 minute snooze, got %v", d)
	}
	if _, err := svc.SnoozeReminder(future.ID, -5); err == nil {
		t.Fatal("expected error for negative snooze")
	}
	if _, err := svc.SnoozeReminder(oneOff.ID, 10); !errors.Is(err, model.ErrReminderClosed) {
		t.Fatalf("expected ErrReminderClosed snoozing a sent reminder, got %v", err)
	}
	later := now.Add(72 * time.Hour)
	moved, err := svc.UpdateReminder(future.ID, model.UpdateReminderRequest{RemindAt: &later})
	if err != nil || moved.Status != model.ReminderStatusPending || !moved.RemindAt.Equal(later.Truncate(time.Second)) {
		t.Fatalf("UpdateReminder reschedule failed: err=%v rem=%+v", err, moved)
	}
	if _, err := svc.CancelReminder(future.ID); err != nil {
		t.Fatalf("CancelReminder failed: %v", err)
	}
	if _, err := svc.CancelReminder(future.ID); !errors.Is(err, model.ErrReminderClosed) {
		t.Fatalf("expected ErrReminderClosed cancelling twice, got %v", err)
	}

	// 6. Analytics
	a, err := svc.GetAnalytics("ws_rem")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if a.TotalReminders != 3 || a.OpenReminders != 1 || a.SentReminders != 1 || a.CancelledCount != 1 ||
		a.RecurringCount != 1 || a.TotalDeliveries != 2 || a.TotalSnoozes != 1 || a.OverdueReminders != 0 {
		t.Fatalf("unexpected reminder analytics: %+v", a)
	}
	if a.TotalWatchers != 3 || a.WatchedTasks != 1 || a.ChannelBreakdown["slack"] != 1 || a.ChannelBreakdown["in_app"] != 2 {
		t.Fatalf("unexpected watcher/channel analytics: %+v", a)
	}

	// 7. Watcher removal
	watchers, _ := svc.ListWatchers("ws_rem", "task-42", "")
	if err := svc.RemoveWatcher(watchers[0].ID); err != nil {
		t.Fatalf("RemoveWatcher failed: %v", err)
	}
	if err := svc.RemoveWatcher(watchers[0].ID); err == nil {
		t.Fatal("expected not-found removing a watcher twice")
	}
}

func TestReminder_ConcurrentDispatchFiresEachReminderOnce(t *testing.T) {
	svc := setupReminderTestService(t)
	now := time.Now().UTC()
	for i := 0; i < 5; i++ {
		if _, err := svc.CreateReminder(model.CreateReminderRequest{
			WorkspaceID: "ws_race", TaskID: "task", Recipient: "ops", RemindAt: now.Add(-time.Duration(i+1) * time.Minute),
		}); err != nil {
			t.Fatalf("CreateReminder failed: %v", err)
		}
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	total := 0
	errCh := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			fired, err := svc.DispatchDue(now)
			if err != nil {
				errCh <- err
				return
			}
			mu.Lock()
			total += len(fired)
			mu.Unlock()
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent dispatch error: %v", err)
	}
	if total != 5 {
		t.Fatalf("expected each of 5 reminders to fire exactly once, got %d deliveries", total)
	}
}
