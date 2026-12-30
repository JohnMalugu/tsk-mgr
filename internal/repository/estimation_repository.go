package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// EstimationRepository defines persistence for planning poker sessions, rounds, and votes
type EstimationRepository interface {
	CreateSession(s *model.EstimationSession) error
	GetSessionByID(id string) (*model.EstimationSession, error)
	ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error)
	UpdateSession(s *model.EstimationSession) error
	DeleteSession(id string) error
}

type sqliteEstimationRepository struct {
	db *sql.DB
}

// NewEstimationRepository creates a new SQLite-backed EstimationRepository
func NewEstimationRepository(db *sql.DB) EstimationRepository {
	return &sqliteEstimationRepository{db: db}
}

const estimationSessionSelect = `id, workspace_id, name, description, scale, facilitator, status, created_at, updated_at, closed_at`

func scanEstimationSession(row interface{ Scan(...any) error }) (*model.EstimationSession, error) {
	var s model.EstimationSession
	var desc sql.NullString
	var closed sql.NullTime
	if err := row.Scan(&s.ID, &s.WorkspaceID, &s.Name, &desc, &s.Scale, &s.Facilitator, &s.Status,
		&s.CreatedAt, &s.UpdatedAt, &closed); err != nil {
		return nil, err
	}
	s.Description = desc.String
	if closed.Valid {
		t := closed.Time
		s.ClosedAt = &t
	}
	s.Cards = s.Scale.Cards()
	return &s, nil
}

func (r *sqliteEstimationRepository) CreateSession(s *model.EstimationSession) error {
	_, err := r.db.Exec(`
		INSERT INTO estimation_sessions (`+estimationSessionSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.WorkspaceID, s.Name, s.Description, s.Scale, s.Facilitator, s.Status, s.CreatedAt, s.UpdatedAt, s.ClosedAt,
	)
	return err
}

func (r *sqliteEstimationRepository) GetSessionByID(id string) (*model.EstimationSession, error) {
	s, err := scanEstimationSession(r.db.QueryRow(`SELECT `+estimationSessionSelect+` FROM estimation_sessions WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("estimation session not found: %s", id)
		}
		return nil, err
	}
	return s, nil
}

func (r *sqliteEstimationRepository) ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Facilitator != "" {
		conds = append(conds, "facilitator = ?")
		args = append(args, filter.Facilitator)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM estimation_sessions "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := max(filter.Offset, 0)
	rows, err := r.db.Query(
		"SELECT "+estimationSessionSelect+" FROM estimation_sessions "+where+" ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.EstimationSession{}
	for rows.Next() {
		s, err := scanEstimationSession(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *s)
	}
	return items, total, rows.Err()
}

func (r *sqliteEstimationRepository) UpdateSession(s *model.EstimationSession) error {
	res, err := r.db.Exec(`
		UPDATE estimation_sessions SET name = ?, description = ?, status = ?, updated_at = ?, closed_at = ?
		WHERE id = ?`,
		s.Name, s.Description, s.Status, s.UpdatedAt, s.ClosedAt, s.ID,
	)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "estimation session", s.ID)
}

// DeleteSession removes a session with its rounds and votes in one transaction
func (r *sqliteEstimationRepository) DeleteSession(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM estimation_votes WHERE round_id IN (SELECT id FROM estimation_rounds WHERE session_id = ?)`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM estimation_rounds WHERE session_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM estimation_sessions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "estimation session", id); err != nil {
		return err
	}
	return tx.Commit()
}
