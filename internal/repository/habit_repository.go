package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// HabitRepository defines persistence for habits and their daily check-ins
type HabitRepository interface {
	CreateHabit(h *model.Habit) error
	GetHabitByID(id string) (*model.Habit, error)
	ListHabits(filter model.HabitFilter) ([]model.Habit, error)
	UpdateHabit(h *model.Habit) error
	DeleteHabit(id string) error

	UpsertCheckIn(c *model.HabitCheckIn) error
	GetCheckIn(habitID, day string) (*model.HabitCheckIn, error)
	DeleteCheckIn(habitID, day string) error
	ListCheckIns(habitID, from, to string) ([]model.HabitCheckIn, error)
	ListCheckInsForHabits(habitIDs []string, from, to string) (map[string][]model.HabitCheckIn, error)
}

type sqliteHabitRepository struct {
	db *sql.DB
}

// NewHabitRepository creates a new SQLite-backed HabitRepository
func NewHabitRepository(db *sql.DB) HabitRepository {
	return &sqliteHabitRepository{db: db}
}

const habitSelect = `id, workspace_id, owner, name, description, cadence, target_per_period, color, archived, created_at, updated_at`

func scanHabit(row interface{ Scan(...any) error }) (*model.Habit, error) {
	var h model.Habit
	var desc, color sql.NullString
	if err := row.Scan(&h.ID, &h.WorkspaceID, &h.Owner, &h.Name, &desc, &h.Cadence, &h.TargetPerPeriod, &color,
		&h.Archived, &h.CreatedAt, &h.UpdatedAt); err != nil {
		return nil, err
	}
	h.Description, h.Color = desc.String, color.String
	return &h, nil
}

func (r *sqliteHabitRepository) CreateHabit(h *model.Habit) error {
	_, err := r.db.Exec(`INSERT INTO habits (`+habitSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.ID, h.WorkspaceID, h.Owner, h.Name, h.Description, h.Cadence, h.TargetPerPeriod, h.Color, h.Archived, h.CreatedAt, h.UpdatedAt)
	return err
}

func (r *sqliteHabitRepository) GetHabitByID(id string) (*model.Habit, error) {
	h, err := scanHabit(r.db.QueryRow(`SELECT `+habitSelect+` FROM habits WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("habit not found: %s", id)
		}
		return nil, err
	}
	return h, nil
}

func (r *sqliteHabitRepository) ListHabits(filter model.HabitFilter) ([]model.Habit, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Owner != "" {
		conds = append(conds, "owner = ?")
		args = append(args, filter.Owner)
	}
	if !filter.IncludeArchived {
		conds = append(conds, "archived = 0")
	}
	rows, err := r.db.Query(`SELECT `+habitSelect+` FROM habits WHERE `+strings.Join(conds, " AND ")+` ORDER BY created_at ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.Habit{}
	for rows.Next() {
		h, err := scanHabit(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *h)
	}
	return items, rows.Err()
}

func (r *sqliteHabitRepository) UpdateHabit(h *model.Habit) error {
	res, err := r.db.Exec(`
		UPDATE habits SET name = ?, description = ?, target_per_period = ?, color = ?, archived = ?, updated_at = ?
		WHERE id = ?`,
		h.Name, h.Description, h.TargetPerPeriod, h.Color, h.Archived, h.UpdatedAt, h.ID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "habit", h.ID)
}

// DeleteHabit removes a habit and all its check-ins in one transaction
func (r *sqliteHabitRepository) DeleteHabit(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM habit_check_ins WHERE habit_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM habits WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "habit", id); err != nil {
		return err
	}
	return tx.Commit()
}

const habitCheckInSelect = `id, habit_id, day, count, note, created_at, updated_at`

func scanHabitCheckIn(row interface{ Scan(...any) error }) (*model.HabitCheckIn, error) {
	var c model.HabitCheckIn
	var note sql.NullString
	if err := row.Scan(&c.ID, &c.HabitID, &c.Day, &c.Count, &note, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	c.Note = note.String
	return &c, nil
}

// UpsertCheckIn records a day's check-in; checking in again for the same day replaces its count and note,
// so retries and offline syncs never double-count a day.
func (r *sqliteHabitRepository) UpsertCheckIn(c *model.HabitCheckIn) error {
	_, err := r.db.Exec(`
		INSERT INTO habit_check_ins (`+habitCheckInSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (habit_id, day) DO UPDATE SET count = excluded.count, note = excluded.note, updated_at = excluded.updated_at`,
		c.ID, c.HabitID, c.Day, c.Count, c.Note, c.CreatedAt, c.UpdatedAt)
	return err
}

func (r *sqliteHabitRepository) GetCheckIn(habitID, day string) (*model.HabitCheckIn, error) {
	c, err := scanHabitCheckIn(r.db.QueryRow(`SELECT `+habitCheckInSelect+` FROM habit_check_ins WHERE habit_id = ? AND day = ?`, habitID, day))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("check-in not found: %s on %s", habitID, day)
		}
		return nil, err
	}
	return c, nil
}

func (r *sqliteHabitRepository) DeleteCheckIn(habitID, day string) error {
	res, err := r.db.Exec(`DELETE FROM habit_check_ins WHERE habit_id = ? AND day = ?`, habitID, day)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "check-in", habitID+" on "+day)
}

// checkInRange adds optional inclusive day bounds; YYYY-MM-DD strings sort in date order
func checkInRange(conds []string, args []any, from, to string) ([]string, []any) {
	if from != "" {
		conds = append(conds, "day >= ?")
		args = append(args, from)
	}
	if to != "" {
		conds = append(conds, "day <= ?")
		args = append(args, to)
	}
	return conds, args
}

func (r *sqliteHabitRepository) ListCheckIns(habitID, from, to string) ([]model.HabitCheckIn, error) {
	byHabit, err := r.ListCheckInsForHabits([]string{habitID}, from, to)
	if err != nil {
		return nil, err
	}
	if items, ok := byHabit[habitID]; ok {
		return items, nil
	}
	return []model.HabitCheckIn{}, nil
}

// ListCheckInsForHabits loads the check-ins of several habits in one query, grouped by habit, oldest day first
func (r *sqliteHabitRepository) ListCheckInsForHabits(habitIDs []string, from, to string) (map[string][]model.HabitCheckIn, error) {
	out := make(map[string][]model.HabitCheckIn, len(habitIDs))
	if len(habitIDs) == 0 {
		return out, nil
	}
	conds := []string{"habit_id IN (?" + strings.Repeat(", ?", len(habitIDs)-1) + ")"}
	args := make([]any, 0, len(habitIDs)+2)
	for _, id := range habitIDs {
		args = append(args, id)
	}
	conds, args = checkInRange(conds, args, from, to)
	rows, err := r.db.Query(`SELECT `+habitCheckInSelect+` FROM habit_check_ins WHERE `+strings.Join(conds, " AND ")+
		` ORDER BY day ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scanHabitCheckIn(rows)
		if err != nil {
			return nil, err
		}
		out[c.HabitID] = append(out[c.HabitID], *c)
	}
	return out, rows.Err()
}
