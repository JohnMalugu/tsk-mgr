package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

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

	UpsertVote(v *model.EstimationVote) error
	GetVote(roundID, voter string) (*model.EstimationVote, error)
	ListVotes(roundID string) ([]model.EstimationVote, error)
	RetractVote(roundID, voter string) error

	GetEstimationAnalytics(workspaceID string) (*model.EstimationAnalytics, error)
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

const estimationVoteSelect = `id, round_id, voter, value, points, created_at, updated_at`

func scanEstimationVote(row interface{ Scan(...any) error }) (*model.EstimationVote, error) {
	var v model.EstimationVote
	var points sql.NullFloat64
	if err := row.Scan(&v.ID, &v.RoundID, &v.Voter, &v.Value, &points, &v.CreatedAt, &v.UpdatedAt); err != nil {
		return nil, err
	}
	if points.Valid {
		p := points.Float64
		v.Points = &p
	}
	return &v, nil
}

// UpsertVote casts or changes a voter's card, but only while the round is still voting.
// The guard and the write are one statement, so a vote can never land after the reveal.
func (r *sqliteEstimationRepository) UpsertVote(v *model.EstimationVote) error {
	res, err := r.db.Exec(`
		INSERT INTO estimation_votes (`+estimationVoteSelect+`)
		SELECT ?, ?, ?, ?, ?, ?, ?
		WHERE EXISTS (SELECT 1 FROM estimation_rounds WHERE id = ? AND status = 'voting')
		ON CONFLICT (round_id, voter) DO UPDATE SET value = excluded.value, points = excluded.points, updated_at = excluded.updated_at`,
		v.ID, v.RoundID, v.Voter, v.Value, v.Points, v.CreatedAt, v.UpdatedAt,
		v.RoundID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return model.ErrEstimationRoundNotVoting
	}
	return nil
}

func (r *sqliteEstimationRepository) GetVote(roundID, voter string) (*model.EstimationVote, error) {
	v, err := scanEstimationVote(r.db.QueryRow(
		`SELECT `+estimationVoteSelect+` FROM estimation_votes WHERE round_id = ? AND voter = ?`, roundID, voter))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("vote not found: %s in round %s", voter, roundID)
		}
		return nil, err
	}
	return v, nil
}

func (r *sqliteEstimationRepository) ListVotes(roundID string) ([]model.EstimationVote, error) {
	rows, err := r.db.Query(`SELECT `+estimationVoteSelect+` FROM estimation_votes WHERE round_id = ? ORDER BY created_at ASC, voter ASC`, roundID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.EstimationVote{}
	for rows.Next() {
		v, err := scanEstimationVote(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *v)
	}
	return items, rows.Err()
}

// RetractVote removes a voter's card while the round is still voting
func (r *sqliteEstimationRepository) RetractVote(roundID, voter string) error {
	res, err := r.db.Exec(`
		DELETE FROM estimation_votes WHERE round_id = ? AND voter = ?
		AND EXISTS (SELECT 1 FROM estimation_rounds WHERE id = ? AND status = 'voting')`, roundID, voter, roundID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return fmt.Errorf("vote not found: %s in round %s", voter, roundID)
	}
	return nil
}

func (r *sqliteEstimationRepository) GetEstimationAnalytics(workspaceID string) (*model.EstimationAnalytics, error) {
	a := &model.EstimationAnalytics{
		WorkspaceID:    workspaceID,
		ScaleBreakdown: make(map[string]int),
		EvaluatedAt:    time.Now().UTC(),
	}

	rows, err := r.db.Query(`SELECT scale, COUNT(*), COALESCE(SUM(status = 'open'), 0) FROM estimation_sessions
		WHERE workspace_id = ? GROUP BY scale`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var scale string
		var n, open int
		if err := rows.Scan(&scale, &n, &open); err != nil {
			return nil, err
		}
		a.ScaleBreakdown[scale] = n
		a.TotalSessions += n
		a.OpenSessions += open
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var revealed, consensus, tasksTouched int
	var points sql.NullFloat64
	err = r.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(status = 'accepted'), 0),
		       COALESCE(SUM(status = 'skipped'), 0),
		       COALESCE(SUM(revealed_at IS NOT NULL), 0),
		       COALESCE(SUM(consensus AND revealed_at IS NOT NULL), 0),
		       COUNT(DISTINCT task_id),
		       COUNT(DISTINCT CASE WHEN status = 'accepted' THEN task_id END),
		       SUM(CASE WHEN status = 'accepted' THEN final_points END)
		FROM estimation_rounds WHERE workspace_id = ?`, workspaceID,
	).Scan(&a.TotalRounds, &a.AcceptedRounds, &a.SkippedRounds, &revealed, &consensus, &tasksTouched, &a.TasksEstimated, &points)
	if err != nil {
		return nil, err
	}
	a.TotalPoints = points.Float64

	if err := r.db.QueryRow(`
		SELECT COUNT(*), COUNT(DISTINCT v.voter) FROM estimation_votes v
		JOIN estimation_rounds rd ON rd.id = v.round_id WHERE rd.workspace_id = ?`, workspaceID,
	).Scan(&a.TotalVotes, &a.DistinctVoters); err != nil {
		return nil, err
	}

	if revealed > 0 {
		a.ConsensusRate = float64(consensus) / float64(revealed)
	}
	if a.TotalRounds > 0 {
		a.AvgVotesPerRound = float64(a.TotalVotes) / float64(a.TotalRounds)
	}
	if tasksTouched > 0 {
		a.AvgRoundsPerTask = float64(a.TotalRounds) / float64(tasksTouched)
	}
	return a, nil
}
