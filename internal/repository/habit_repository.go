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
