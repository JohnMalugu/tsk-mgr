package service

import (
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// HabitService defines business logic for habits, daily check-ins, streaks, and the year in review
type HabitService interface {
	CreateHabit(req model.CreateHabitRequest) (*model.Habit, error)
	GetHabit(id string) (*model.Habit, error)
	ListHabits(filter model.HabitFilter) ([]model.Habit, error)
	UpdateHabit(id string, req model.UpdateHabitRequest) (*model.Habit, error)
	DeleteHabit(id string) error

	CheckIn(habitID string, req model.CheckInRequest) (*model.HabitCheckIn, error)
	UndoCheckIn(habitID, day string) error
	ListCheckIns(habitID, from, to string) ([]model.HabitCheckIn, error)
	GetStats(habitID string) (*model.HabitStats, error)

	Today(workspaceID, owner string) (*model.HabitToday, error)
	YearInReview(workspaceID, owner string, year int) (*model.HabitYearInReview, error)
}

type habitService struct {
	repo repository.HabitRepository
	now  func() time.Time
}

// NewHabitService creates a new HabitService
func NewHabitService(repo repository.HabitRepository) HabitService {
	return newHabitServiceWithClock(repo, time.Now)
}

// newHabitServiceWithClock lets tests pin "today", which streaks depend on
func newHabitServiceWithClock(repo repository.HabitRepository, now func() time.Time) *habitService {
	return &habitService{repo: repo, now: now}
}

func (s *habitService) CreateHabit(req model.CreateHabitRequest) (*model.Habit, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	cadence := req.Cadence
	if cadence == "" {
		cadence = model.HabitCadenceDaily
	}
	// Only a weekly habit has a target above one: "three times a week"
	target := 1
	if cadence == model.HabitCadenceWeekly && req.TargetPerPeriod > 0 {
		target = req.TargetPerPeriod
	}
	now := s.now().UTC()
	h := &model.Habit{
		ID:              "hab_" + uuid.New().String(),
		WorkspaceID:     ws,
		Owner:           strings.TrimSpace(req.Owner),
		Name:            strings.TrimSpace(req.Name),
		Description:     strings.TrimSpace(req.Description),
		Cadence:         cadence,
		TargetPerPeriod: target,
		Color:           strings.TrimSpace(req.Color),
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := s.repo.CreateHabit(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *habitService) GetHabit(id string) (*model.Habit, error) {
	return s.repo.GetHabitByID(id)
}

func (s *habitService) ListHabits(filter model.HabitFilter) ([]model.Habit, error) {
	return s.repo.ListHabits(filter)
}

// UpdateHabit edits a habit. An archived habit can only be un-archived; its other fields stay frozen.
func (s *habitService) UpdateHabit(id string, req model.UpdateHabitRequest) (*model.Habit, error) {
	h, err := s.repo.GetHabitByID(id)
	if err != nil {
		return nil, err
	}
	unarchiving := req.Archived != nil && !*req.Archived
	if h.Archived && !unarchiving {
		return nil, model.ErrHabitArchived
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		h.Name = name
	}
	if req.Description != nil {
		h.Description = strings.TrimSpace(*req.Description)
	}
	if req.Color != nil {
		h.Color = strings.TrimSpace(*req.Color)
	}
	if req.TargetPerPeriod != nil {
		t := *req.TargetPerPeriod
		if h.Cadence != model.HabitCadenceWeekly {
			return nil, errors.New("target_per_period applies to weekly habits only")
		}
		if t < 1 || t > 7 {
			return nil, errors.New("target_per_period must be between 1 and 7")
		}
		h.TargetPerPeriod = t
	}
	if req.Archived != nil {
		h.Archived = *req.Archived
	}
	h.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateHabit(h); err != nil {
		return nil, err
	}
	return h, nil
}

func (s *habitService) DeleteHabit(id string) error {
	return s.repo.DeleteHabit(id)
}

// resolveCheckInDay defaults to today (UTC) and refuses days after tomorrow; tomorrow is allowed because a
// user ahead of UTC is already living in it.
func (s *habitService) resolveCheckInDay(day string) (string, error) {
	today := model.HabitDate(s.now())
	if strings.TrimSpace(day) == "" {
		return today.Format(model.HabitDayLayout), nil
	}
	d, err := model.ParseHabitDay(strings.TrimSpace(day))
	if err != nil {
		return "", err
	}
	if d.After(today.AddDate(0, 0, 1)) {
		return "", model.ErrHabitFutureDay
	}
	return d.Format(model.HabitDayLayout), nil
}

// CheckIn marks a habit done for a day. Past days can be back-filled; checking in again replaces the day's count.
func (s *habitService) CheckIn(habitID string, req model.CheckInRequest) (*model.HabitCheckIn, error) {
	h, err := s.repo.GetHabitByID(habitID)
	if err != nil {
		return nil, err
	}
	if h.Archived {
		return nil, model.ErrHabitArchived
	}
	day, err := s.resolveCheckInDay(req.Day)
	if err != nil {
		return nil, err
	}
	count := req.Count
	if count == 0 {
		count = 1
	}
	if count < 0 || count > 10000 {
		return nil, errors.New("count must be between 1 and 10000")
	}
	now := s.now().UTC()
	c := &model.HabitCheckIn{
		ID:        "hci_" + uuid.New().String(),
		HabitID:   habitID,
		Day:       day,
		Count:     count,
		Note:      strings.TrimSpace(req.Note),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.UpsertCheckIn(c); err != nil {
		return nil, err
	}
	return s.repo.GetCheckIn(habitID, day)
}

func (s *habitService) UndoCheckIn(habitID, day string) error {
	h, err := s.repo.GetHabitByID(habitID)
	if err != nil {
		return err
	}
	if h.Archived {
		return model.ErrHabitArchived
	}
	d, err := model.ParseHabitDay(strings.TrimSpace(day))
	if err != nil {
		return err
	}
	return s.repo.DeleteCheckIn(habitID, d.Format(model.HabitDayLayout))
}

func (s *habitService) ListCheckIns(habitID, from, to string) ([]model.HabitCheckIn, error) {
	if _, err := s.repo.GetHabitByID(habitID); err != nil {
		return nil, err
	}
	for _, d := range []string{from, to} {
		if d != "" {
			if _, err := model.ParseHabitDay(d); err != nil {
				return nil, err
			}
		}
	}
	return s.repo.ListCheckIns(habitID, from, to)
}

func (s *habitService) GetStats(habitID string) (*model.HabitStats, error) {
	h, err := s.repo.GetHabitByID(habitID)
	if err != nil {
		return nil, err
	}
	checkIns, err := s.repo.ListCheckIns(habitID, "", "")
	if err != nil {
		return nil, err
	}
	stats := model.ComputeHabitStats(*h, checkIns, s.now())
	return &stats, nil
}

// Today lists an owner's active habits with their streaks, at-risk streaks first, then not-yet-done ones
func (s *habitService) Today(workspaceID, owner string) (*model.HabitToday, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return nil, errors.New("owner is required")
	}
	habits, err := s.repo.ListHabits(model.HabitFilter{WorkspaceID: workspaceID, Owner: owner})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(habits))
	for _, h := range habits {
		ids = append(ids, h.ID)
	}
	checkIns, err := s.repo.ListCheckInsForHabits(ids, "", "")
	if err != nil {
		return nil, err
	}

	now := s.now()
	out := &model.HabitToday{Owner: owner, Day: model.HabitDate(now).Format(model.HabitDayLayout), Total: len(habits),
		Items: make([]model.HabitTodayItem, 0, len(habits))}
	for _, h := range habits {
		st := model.ComputeHabitStats(h, checkIns[h.ID], now)
		// Weekly habits are judged by the week, and a weekdays habit has nothing due at the weekend
		due := h.Cadence == model.HabitCadenceDaily ||
			(h.Cadence == model.HabitCadenceWeekdays && !isHabitWeekend(now))
		item := model.HabitTodayItem{Habit: h, Stats: st, AtRisk: due && !st.DoneToday && st.CurrentStreak > 0}
		if st.DoneToday {
			out.Done++
		}
		if item.AtRisk {
			out.AtRisk++
		}
		out.Items = append(out.Items, item)
	}
	out.Remaining = out.Total - out.Done
	rank := func(it model.HabitTodayItem) int {
		switch {
		case it.AtRisk:
			return 0
		case !it.Stats.DoneToday:
			return 1
		}
		return 2
	}
	sort.SliceStable(out.Items, func(i, j int) bool {
		a, b := out.Items[i], out.Items[j]
		if rank(a) != rank(b) {
			return rank(a) < rank(b)
		}
		return a.Stats.CurrentStreak > b.Stats.CurrentStreak
	})
	return out, nil
}

func isHabitWeekend(t time.Time) bool {
	wd := t.UTC().Weekday()
	return wd == time.Saturday || wd == time.Sunday
}

// YearInReview summarises a calendar year across all of an owner's habits, archived ones included,
// because the year happened even if the habit has since been retired.
func (s *habitService) YearInReview(workspaceID, owner string, year int) (*model.HabitYearInReview, error) {
	owner = strings.TrimSpace(owner)
	if owner == "" {
		return nil, errors.New("owner is required")
	}
	now := s.now()
	if year == 0 {
		year = now.UTC().Year()
	}
	if year < 1970 || year > now.UTC().Year() {
		return nil, errors.New("year must be between 1970 and the current year")
	}
	habits, err := s.repo.ListHabits(model.HabitFilter{WorkspaceID: workspaceID, Owner: owner, IncludeArchived: true})
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(habits))
	for _, h := range habits {
		ids = append(ids, h.ID)
	}
	from := time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC).Format(model.HabitDayLayout)
	to := time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).Format(model.HabitDayLayout)
	checkIns, err := s.repo.ListCheckInsForHabits(ids, from, to)
	if err != nil {
		return nil, err
	}
	review := model.BuildHabitYearInReview(workspaceID, owner, year, now, habits, checkIns)
	return &review, nil
}
