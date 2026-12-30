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

	CreateRound(rd *model.EstimationRound) error
	GetRoundByID(id string) (*model.EstimationRound, error)
	ListRounds(sessionID string, status string) ([]model.EstimationRound, error)
	ListTaskRounds(workspaceID, taskID string) ([]model.EstimationRound, error)
	NextRoundNumber(sessionID, taskID string) (int, error)
	TransitionRound(rd *model.EstimationRound, from model.EstimationRoundStatus) (bool, error)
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

const estimationRoundSelect = `id, session_id, workspace_id, task_id, round_number, status, final_estimate, final_points,
	consensus, started_at, revealed_at, decided_at`

func scanEstimationRound(row interface{ Scan(...any) error }) (*model.EstimationRound, error) {
	var rd model.EstimationRound
	var final sql.NullString
	var points sql.NullFloat64
	var revealed, decided sql.NullTime
	if err := row.Scan(&rd.ID, &rd.SessionID, &rd.WorkspaceID, &rd.TaskID, &rd.RoundNumber, &rd.Status, &final, &points,
		&rd.Consensus, &rd.StartedAt, &revealed, &decided); err != nil {
		return nil, err
	}
	rd.FinalEstimate = final.String
	if points.Valid {
		p := points.Float64
		rd.FinalPoints = &p
	}
	if revealed.Valid {
		t := revealed.Time
		rd.RevealedAt = &t
	}
	if decided.Valid {
		t := decided.Time
		rd.DecidedAt = &t
	}
	return &rd, nil
}

// CreateRound inserts a voting round only while no other round in the session is voting,
// so two facilitators starting rounds at once cannot open two votes.
func (r *sqliteEstimationRepository) CreateRound(rd *model.EstimationRound) error {
	res, err := r.db.Exec(`
		INSERT INTO estimation_rounds (`+estimationRoundSelect+`)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE NOT EXISTS (SELECT 1 FROM estimation_rounds WHERE session_id = ? AND status = 'voting')`,
		rd.ID, rd.SessionID, rd.WorkspaceID, rd.TaskID, rd.RoundNumber, rd.Status, rd.FinalEstimate, rd.FinalPoints,
		rd.Consensus, rd.StartedAt, rd.RevealedAt, rd.DecidedAt,
		rd.SessionID,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return model.ErrEstimationRoundInProgress
		}
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return model.ErrEstimationRoundInProgress
	}
	return nil
}

func (r *sqliteEstimationRepository) GetRoundByID(id string) (*model.EstimationRound, error) {
	rd, err := scanEstimationRound(r.db.QueryRow(`SELECT `+estimationRoundSelect+` FROM estimation_rounds WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("estimation round not found: %s", id)
		}
		return nil, err
	}
	return rd, nil
}

func (r *sqliteEstimationRepository) queryRounds(query string, args ...any) ([]model.EstimationRound, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.EstimationRound{}
	for rows.Next() {
		rd, err := scanEstimationRound(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *rd)
	}
	return items, rows.Err()
}

// ListRounds returns a session's rounds in the order they were started, optionally only those in one status
func (r *sqliteEstimationRepository) ListRounds(sessionID string, status string) ([]model.EstimationRound, error) {
	if status != "" {
		return r.queryRounds(`SELECT `+estimationRoundSelect+` FROM estimation_rounds
			WHERE session_id = ? AND status = ? ORDER BY started_at ASC, round_number ASC`, sessionID, status)
	}
	return r.queryRounds(`SELECT `+estimationRoundSelect+` FROM estimation_rounds
		WHERE session_id = ? ORDER BY started_at ASC, round_number ASC`, sessionID)
}

// ListTaskRounds returns every round a task has been through, across sessions, oldest first
func (r *sqliteEstimationRepository) ListTaskRounds(workspaceID, taskID string) ([]model.EstimationRound, error) {
	return r.queryRounds(`SELECT `+estimationRoundSelect+` FROM estimation_rounds
		WHERE workspace_id = ? AND task_id = ? ORDER BY started_at ASC, round_number ASC`, workspaceID, taskID)
}

func (r *sqliteEstimationRepository) NextRoundNumber(sessionID, taskID string) (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COALESCE(MAX(round_number), 0) + 1 FROM estimation_rounds WHERE session_id = ? AND task_id = ?`,
		sessionID, taskID).Scan(&n)
	return n, err
}

// TransitionRound saves rd only if the round is still in status from. It returns false when another
// request moved the round first, so a round is never revealed or decided twice.
func (r *sqliteEstimationRepository) TransitionRound(rd *model.EstimationRound, from model.EstimationRoundStatus) (bool, error) {
	res, err := r.db.Exec(`
		UPDATE estimation_rounds SET status = ?, final_estimate = ?, final_points = ?, consensus = ?, revealed_at = ?, decided_at = ?
		WHERE id = ? AND status = ?`,
		rd.Status, rd.FinalEstimate, rd.FinalPoints, rd.Consensus, rd.RevealedAt, rd.DecidedAt, rd.ID, from,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}
