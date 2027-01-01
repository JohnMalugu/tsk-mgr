package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// RetroRepository defines persistence for retrospectives, their cards, votes, and action items
type RetroRepository interface {
	CreateRetro(r *model.Retro) error
	GetRetroByID(id string) (*model.Retro, error)
	ListRetros(filter model.RetroFilter) ([]model.Retro, int, error)
	UpdateRetro(r *model.Retro) error
	AdvanceRetroPhase(r *model.Retro, from model.RetroPhase) (bool, error)
	DeleteRetro(id string) error
}

type sqliteRetroRepository struct {
	db *sql.DB
}

// NewRetroRepository creates a new SQLite-backed RetroRepository
func NewRetroRepository(db *sql.DB) RetroRepository {
	return &sqliteRetroRepository{db: db}
}

const retroSelect = `id, workspace_id, name, sprint_id, facilitator, format, phase, votes_per_user, anonymous,
	created_at, updated_at, closed_at`

func scanRetro(row interface{ Scan(...any) error }) (*model.Retro, error) {
	var r model.Retro
	var sprint sql.NullString
	var closed sql.NullTime
	if err := row.Scan(&r.ID, &r.WorkspaceID, &r.Name, &sprint, &r.Facilitator, &r.Format, &r.Phase, &r.VotesPerUser,
		&r.Anonymous, &r.CreatedAt, &r.UpdatedAt, &closed); err != nil {
		return nil, err
	}
	r.SprintID = sprint.String
	if closed.Valid {
		t := closed.Time
		r.ClosedAt = &t
	}
	r.Columns = r.Format.Columns()
	return &r, nil
}

func (s *sqliteRetroRepository) CreateRetro(r *model.Retro) error {
	_, err := s.db.Exec(`INSERT INTO retros (`+retroSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.WorkspaceID, r.Name, r.SprintID, r.Facilitator, r.Format, r.Phase, r.VotesPerUser, r.Anonymous,
		r.CreatedAt, r.UpdatedAt, r.ClosedAt)
	return err
}

func (s *sqliteRetroRepository) GetRetroByID(id string) (*model.Retro, error) {
	r, err := scanRetro(s.db.QueryRow(`SELECT `+retroSelect+` FROM retros WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("retro not found: %s", id)
		}
		return nil, err
	}
	return r, nil
}

func (s *sqliteRetroRepository) ListRetros(filter model.RetroFilter) ([]model.Retro, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Phase != "" {
		conds = append(conds, "phase = ?")
		args = append(args, filter.Phase)
	}
	if filter.SprintID != "" {
		conds = append(conds, "sprint_id = ?")
		args = append(args, filter.SprintID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM retros "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query("SELECT "+retroSelect+" FROM retros "+where+" ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(args, limit, max(filter.Offset, 0))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []model.Retro{}
	for rows.Next() {
		r, err := scanRetro(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *r)
	}
	return items, total, rows.Err()
}

func (s *sqliteRetroRepository) UpdateRetro(r *model.Retro) error {
	res, err := s.db.Exec(`UPDATE retros SET name = ?, votes_per_user = ?, updated_at = ? WHERE id = ?`,
		r.Name, r.VotesPerUser, r.UpdatedAt, r.ID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "retro", r.ID)
}

// AdvanceRetroPhase moves the retro to r.Phase only if it is still in from, so two facilitators
// clicking "next" at once advance it one step, not two
func (s *sqliteRetroRepository) AdvanceRetroPhase(r *model.Retro, from model.RetroPhase) (bool, error) {
	res, err := s.db.Exec(`UPDATE retros SET phase = ?, updated_at = ?, closed_at = ? WHERE id = ? AND phase = ?`,
		r.Phase, r.UpdatedAt, r.ClosedAt, r.ID, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// DeleteRetro removes a retro with its cards, votes, and action items in one transaction
func (s *sqliteRetroRepository) DeleteRetro(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, table := range []string{"retro_votes", "retro_cards", "retro_action_items"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE retro_id = ?`, id); err != nil {
			return err
		}
	}
	res, err := tx.Exec(`DELETE FROM retros WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "retro", id); err != nil {
		return err
	}
	return tx.Commit()
}
