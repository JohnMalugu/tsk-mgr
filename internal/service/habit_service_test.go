package service

import (
	"errors"
	"testing"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupHabitTestService(t *testing.T, now time.Time) *habitService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return newHabitServiceWithClock(repository.NewHabitRepository(sqliteDB), func() time.Time { return now })
}

func habitDay(s string) time.Time {
	d, _ := model.ParseHabitDay(s)
	return d
}

func checkIns(days ...string) []model.HabitCheckIn {
	out := make([]model.HabitCheckIn, 0, len(days))
	for _, d := range days {
		out = append(out, model.HabitCheckIn{Day: d, Count: 1})
	}
	return out
}

func TestHabit_StreaksPerCadence(t *testing.T) {
	wednesday := habitDay("2026-12-30")

	daily := model.Habit{Cadence: model.HabitCadenceDaily, CreatedAt: habitDay("2026-12-20")}
	st := model.ComputeHabitStats(daily, checkIns("2026-12-20", "2026-12-21",
		"2026-12-25", "2026-12-26", "2026-12-27", "2026-12-28", "2026-12-29"), wednesday)
	// Today is not done yet: the streak is still alive, and today neither counts nor breaks it
	if st.CurrentStreak != 5 || st.LongestStreak != 5 || st.DoneToday {
		t.Fatalf("daily current/longest/done = %d/%d/%v", st.CurrentStreak, st.LongestStreak, st.DoneToday)
	}
	if st.PeriodsTotal != 10 || st.PeriodsMet != 7 || st.CompletionRate != 0.7 {
		t.Fatalf("daily completion = %d/%d (%v)", st.PeriodsMet, st.PeriodsTotal, st.CompletionRate)
	}
	broken := model.ComputeHabitStats(daily, checkIns("2026-12-27", "2026-12-28"), wednesday)
	if broken.CurrentStreak != 0 || broken.LongestStreak != 2 {
		t.Fatalf("missed yesterday should break the streak: %+v", broken)
	}

	// Friday, then Monday and Tuesday: the weekend between them is not a gap
	weekdays := model.Habit{Cadence: model.HabitCadenceWeekdays, CreatedAt: habitDay("2026-12-25")}
	st = model.ComputeHabitStats(weekdays, checkIns("2026-12-25", "2026-12-28", "2026-12-29"), wednesday)
	if st.CurrentStreak != 3 || st.StreakUnit != "days" || st.PeriodsTotal != 3 {
		t.Fatalf("weekdays = %+v", st)
	}

	// Three times a week: weeks starting 14 and 21 Dec are met; the current week is still in progress
	weekly := model.Habit{Cadence: model.HabitCadenceWeekly, TargetPerPeriod: 3, CreatedAt: habitDay("2026-12-14")}
	st = model.ComputeHabitStats(weekly, checkIns("2026-12-14", "2026-12-16", "2026-12-18",
		"2026-12-21", "2026-12-22", "2026-12-23", "2026-12-29"), wednesday)
	if st.CurrentStreak != 2 || st.LongestStreak != 2 || st.StreakUnit != "weeks" || st.PeriodsTotal != 2 {
		t.Fatalf("weekly = %+v", st)
	}
	st = model.ComputeHabitStats(weekly, checkIns("2026-12-14", "2026-12-16", "2026-12-18", "2026-12-21"), wednesday)
	if st.CurrentStreak != 0 || st.LongestStreak != 1 {
		t.Fatalf("weekly with a missed week = %+v", st)
	}
}

func TestHabit_PerfectYear2026(t *testing.T) {
	newYearsEve := time.Date(2026, 12, 31, 18, 0, 0, 0, time.UTC)
	svc := setupHabitTestService(t, newYearsEve)

	commit, err := svc.CreateHabit(model.CreateHabitRequest{Owner: "john", Name: "Commit code"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	// Back-fill a commit on every single day of 2026
	for d := habitDay("2026-01-01"); !d.After(habitDay("2026-12-31")); d = d.AddDate(0, 0, 1) {
		if _, err := svc.CheckIn(commit.ID, model.CheckInRequest{Day: d.Format(model.HabitDayLayout), Count: d.YearDay()%5 + 1}); err != nil {
			t.Fatalf("check in %s: %v", d.Format(model.HabitDayLayout), err)
		}
	}
	reading, _ := svc.CreateHabit(model.CreateHabitRequest{Owner: "john", Name: "Read docs", Cadence: model.HabitCadenceWeekly, TargetPerPeriod: 2})
	if _, err := svc.CheckIn(reading.ID, model.CheckInRequest{Day: "2026-06-01"}); err != nil {
		t.Fatalf("check in reading: %v", err)
	}
	archived := true
	if _, err := svc.UpdateHabit(reading.ID, model.UpdateHabitRequest{Archived: &archived}); err != nil {
		t.Fatalf("archive: %v", err)
	}

	st, err := svc.GetStats(commit.ID)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.CurrentStreak != 365 || st.LongestStreak != 365 || st.CompletionRate != 1 || !st.DoneToday || st.FirstCheckIn != "2026-01-01" {
		t.Fatalf("stats = %+v", st)
	}

	r, err := svc.YearInReview("ws_1", "john", 0)
	if err != nil {
		t.Fatalf("year in review: %v", err)
	}
	if r.Year != 2026 || r.DaysInYear != 365 || r.DaysElapsed != 365 || r.ActiveDays != 365 || !r.PerfectYear {
		t.Fatalf("review days = %+v", r)
	}
	if r.LongestDayStreak != 365 || r.CurrentDayStreak != 365 || len(r.Heatmap) != 365 || r.TopHabit != "Commit code" {
		t.Fatalf("review streaks = %d/%d heatmap=%d top=%q", r.LongestDayStreak, r.CurrentDayStreak, len(r.Heatmap), r.TopHabit)
	}
	// Archived habits still belong to the year they were practised in
	if len(r.Habits) != 2 || r.BusiestDay == nil || r.BusiestMonth == "" || r.BusiestWeekday == "" {
		t.Fatalf("review highlights = %+v", r)
	}
	for _, cell := range r.Heatmap {
		if cell.Level < 1 || cell.Level > 4 {
			t.Fatalf("every day of a perfect year has activity, %s has level %d", cell.Day, cell.Level)
		}
	}
	if _, err := svc.YearInReview("ws_1", "john", 2027); err == nil {
		t.Fatal("a future year should be rejected")
	}
}

func TestHabit_CheckInRulesAndToday(t *testing.T) {
	wednesday := time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC)
	svc := setupHabitTestService(t, wednesday)

	h, _ := svc.CreateHabit(model.CreateHabitRequest{Owner: "ann", Name: "Review PRs"})
	if h.Cadence != model.HabitCadenceDaily || h.TargetPerPeriod != 1 {
		t.Fatalf("defaults = %+v", h)
	}
	if _, err := svc.CheckIn(h.ID, model.CheckInRequest{Day: "2027-01-01"}); !errors.Is(err, model.ErrHabitFutureDay) {
		t.Fatalf("future day err = %v", err)
	}
	if _, err := svc.CheckIn(h.ID, model.CheckInRequest{Day: "12/29/2026"}); err == nil {
		t.Fatal("expected an error for a badly formatted day")
	}
	if _, err := svc.CheckIn(h.ID, model.CheckInRequest{Day: "2026-12-31"}); err != nil {
		t.Fatalf("tomorrow (timezones ahead of UTC) should be allowed: %v", err)
	}
	if err := svc.UndoCheckIn(h.ID, "2026-12-31"); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if c, _ := svc.CheckIn(h.ID, model.CheckInRequest{Day: "2026-12-29", Count: 2}); c.Count != 2 {
		t.Fatalf("count = %d", c.Count)
	}
	if c, _ := svc.CheckIn(h.ID, model.CheckInRequest{Day: "2026-12-29", Count: 4, Note: "big day"}); c.Count != 4 || c.Note != "big day" {
		t.Fatalf("re-check-in should replace the day: %+v", c)
	}
	if items, _ := svc.ListCheckIns(h.ID, "2026-12-01", "2026-12-31"); len(items) != 1 {
		t.Fatalf("check-ins = %+v", items)
	}

	done, _ := svc.CreateHabit(model.CreateHabitRequest{Owner: "ann", Name: "Stand-up notes"})
	if _, err := svc.CheckIn(done.ID, model.CheckInRequest{}); err != nil {
		t.Fatalf("check in today: %v", err)
	}
	fresh, _ := svc.CreateHabit(model.CreateHabitRequest{Owner: "ann", Name: "Write tests"})

	today, err := svc.Today("ws_1", "ann")
	if err != nil {
		t.Fatalf("today: %v", err)
	}
	if today.Total != 3 || today.Done != 1 || today.Remaining != 2 || today.AtRisk != 1 {
		t.Fatalf("today = %+v", today)
	}
	if today.Items[0].Habit.ID != h.ID || !today.Items[0].AtRisk || today.Items[1].Habit.ID != fresh.ID || today.Items[2].Habit.ID != done.ID {
		t.Fatalf("today order = %s, %s, %s", today.Items[0].Habit.Name, today.Items[1].Habit.Name, today.Items[2].Habit.Name)
	}

	target := 3
	if _, err := svc.UpdateHabit(h.ID, model.UpdateHabitRequest{TargetPerPeriod: &target}); err == nil {
		t.Fatal("a daily habit has no weekly target")
	}
	archived, unarchived := true, false
	if _, err := svc.UpdateHabit(h.ID, model.UpdateHabitRequest{Archived: &archived}); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if _, err := svc.CheckIn(h.ID, model.CheckInRequest{}); !errors.Is(err, model.ErrHabitArchived) {
		t.Fatalf("check in archived err = %v", err)
	}
	name := "x"
	if _, err := svc.UpdateHabit(h.ID, model.UpdateHabitRequest{Name: &name}); !errors.Is(err, model.ErrHabitArchived) {
		t.Fatalf("edit archived err = %v", err)
	}
	if got, err := svc.UpdateHabit(h.ID, model.UpdateHabitRequest{Archived: &unarchived}); err != nil || got.Archived {
		t.Fatalf("unarchive = %+v, %v", got, err)
	}

	if err := svc.DeleteHabit(h.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.GetStats(h.ID); err == nil {
		t.Fatal("stats of a deleted habit should fail")
	}
	if err := svc.UndoCheckIn(done.ID, "2026-12-01"); err == nil {
		t.Fatal("undoing a day with no check-in should fail")
	}
}
