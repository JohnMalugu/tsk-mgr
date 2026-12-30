package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// FocusRepository defines persistence for focus sessions, their interruptions, and users' Pomodoro settings
type FocusRepository interface {
	GetSettings(workspaceID, user string) (*model.FocusSettings, error)
	SaveSettings(s *model.FocusSettings) error

	CreateSession(f *model.FocusSession) error
	GetSessionByID(id string) (*model.FocusSession, error)
	GetActiveSession(workspaceID, user string) (*model.FocusSession, error)
	ListSessions(filter model.FocusSessionFilter) ([]model.FocusSession, int, error)
	TransitionSession(f *model.FocusSession, from model.FocusStatus) (bool, error)

	AddInterruption(i *model.FocusInterruption) error
	ListInterruptions(sessionID string) ([]model.FocusInterruption, error)

	ListEndedSessions(workspaceID, user string, from, to time.Time) ([]model.FocusSession, error)
	CountInterruptionsBySource(workspaceID, user string, from, to time.Time) (map[model.InterruptionSource]int, error)
}

type sqliteFocusRepository struct {
	db *sql.DB
}

// NewFocusRepository creates a new SQLite-backed FocusRepository
func NewFocusRepository(db *sql.DB) FocusRepository {
	return &sqliteFocusRepository{db: db}
}

// GetSettings returns the user's saved settings, or nil with no error when they have never saved any
func (r *sqliteFocusRepository) GetSettings(workspaceID, user string) (*model.FocusSettings, error) {
	var s model.FocusSettings
	err := r.db.QueryRow(`
		SELECT workspace_id, user, focus_minutes, short_break_minutes, long_break_minutes, long_break_every,
		       daily_goal_minutes, updated_at
		FROM focus_settings WHERE workspace_id = ? AND user = ?`, workspaceID, user,
	).Scan(&s.WorkspaceID, &s.User, &s.FocusMinutes, &s.ShortBreakMinutes, &s.LongBreakMinutes, &s.LongBreakEvery,
		&s.DailyGoalMinutes, &s.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *sqliteFocusRepository) SaveSettings(s *model.FocusSettings) error {
	_, err := r.db.Exec(`
		INSERT INTO focus_settings (workspace_id, user, focus_minutes, short_break_minutes, long_break_minutes,
			long_break_every, daily_goal_minutes, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (workspace_id, user) DO UPDATE SET
			focus_minutes = excluded.focus_minutes, short_break_minutes = excluded.short_break_minutes,
			long_break_minutes = excluded.long_break_minutes, long_break_every = excluded.long_break_every,
			daily_goal_minutes = excluded.daily_goal_minutes, updated_at = excluded.updated_at`,
		s.WorkspaceID, s.User, s.FocusMinutes, s.ShortBreakMinutes, s.LongBreakMinutes, s.LongBreakEvery,
		s.DailyGoalMinutes, s.UpdatedAt)
	return err
}

const focusSessionSelect = `id, workspace_id, user, task_id, label, kind, planned_minutes, status, started_at,
	paused_at, paused_seconds, ended_at, actual_seconds, interruptions, note`

func scanFocusSession(row interface{ Scan(...any) error }) (*model.FocusSession, error) {
	var f model.FocusSession
	var taskID, label, note sql.NullString
	var pausedAt, endedAt sql.NullTime
	if err := row.Scan(&f.ID, &f.WorkspaceID, &f.User, &taskID, &label, &f.Kind, &f.PlannedMinutes, &f.Status,
		&f.StartedAt, &pausedAt, &f.PausedSeconds, &endedAt, &f.ActualSeconds, &f.Interruptions, &note); err != nil {
		return nil, err
	}
	f.TaskID, f.Label, f.Note = taskID.String, label.String, note.String
	if pausedAt.Valid {
		t := pausedAt.Time
		f.PausedAt = &t
	}
	if endedAt.Valid {
		t := endedAt.Time
		f.EndedAt = &t
	}
	return &f, nil
}

// CreateSession inserts a running session. The partial unique index on active sessions makes a second
// concurrent start for the same user fail, which is reported as ErrFocusSessionActive.
func (r *sqliteFocusRepository) CreateSession(f *model.FocusSession) error {
	_, err := r.db.Exec(`INSERT INTO focus_sessions (`+focusSessionSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ID, f.WorkspaceID, f.User, f.TaskID, f.Label, f.Kind, f.PlannedMinutes, f.Status, f.StartedAt,
		f.PausedAt, f.PausedSeconds, f.EndedAt, f.ActualSeconds, f.Interruptions, f.Note)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return model.ErrFocusSessionActive
	}
	return err
}

func (r *sqliteFocusRepository) GetSessionByID(id string) (*model.FocusSession, error) {
	f, err := scanFocusSession(r.db.QueryRow(`SELECT `+focusSessionSelect+` FROM focus_sessions WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("focus session not found: %s", id)
		}
		return nil, err
	}
	return f, nil
}

// GetActiveSession returns the user's running or paused session, or ErrNoActiveFocusSession
func (r *sqliteFocusRepository) GetActiveSession(workspaceID, user string) (*model.FocusSession, error) {
	f, err := scanFocusSession(r.db.QueryRow(`SELECT `+focusSessionSelect+` FROM focus_sessions
		WHERE workspace_id = ? AND user = ? AND status IN ('running', 'paused')`, workspaceID, user))
	if err == sql.ErrNoRows {
		return nil, model.ErrNoActiveFocusSession
	}
	return f, err
}

func (r *sqliteFocusRepository) ListSessions(filter model.FocusSessionFilter) ([]model.FocusSession, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	add := func(cond string, v any) {
		conds = append(conds, cond)
		args = append(args, v)
	}
	if filter.WorkspaceID != "" {
		add("workspace_id = ?", filter.WorkspaceID)
	}
	if filter.User != "" {
		add("user = ?", filter.User)
	}
	if filter.TaskID != "" {
		add("task_id = ?", filter.TaskID)
	}
	if filter.Kind != "" {
		add("kind = ?", filter.Kind)
	}
	if filter.Status != "" {
		add("status = ?", filter.Status)
	}
	if filter.From != nil {
		add("started_at >= ?", *filter.From)
	}
	if filter.To != nil {
		add("started_at < ?", *filter.To)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM focus_sessions "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query("SELECT "+focusSessionSelect+" FROM focus_sessions "+where+" ORDER BY started_at ASC LIMIT ? OFFSET ?",
		append(args, limit, max(filter.Offset, 0))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []model.FocusSession{}
	for rows.Next() {
		f, err := scanFocusSession(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *f)
	}
	return items, total, rows.Err()
}

// TransitionSession saves the session's mutable fields only if it is still in status from.
// It returns false when a concurrent request (say, a pause racing a complete) changed it first.
func (r *sqliteFocusRepository) TransitionSession(f *model.FocusSession, from model.FocusStatus) (bool, error) {
	res, err := r.db.Exec(`
		UPDATE focus_sessions SET status = ?, paused_at = ?, paused_seconds = ?, ended_at = ?, actual_seconds = ?,
			interruptions = ?, note = ?
		WHERE id = ? AND status = ?`,
		f.Status, f.PausedAt, f.PausedSeconds, f.EndedAt, f.ActualSeconds, f.Interruptions, f.Note, f.ID, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// AddInterruption logs an interruption and bumps the session's counter in one transaction,
// only while the session is running.
func (r *sqliteFocusRepository) AddInterruption(i *model.FocusInterruption) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(`UPDATE focus_sessions SET interruptions = interruptions + 1 WHERE id = ? AND status = 'running'`, i.SessionID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return model.ErrFocusSessionNotRunning
	}
	if _, err := tx.Exec(`INSERT INTO focus_interruptions (id, session_id, source, reason, at) VALUES (?, ?, ?, ?, ?)`,
		i.ID, i.SessionID, i.Source, i.Reason, i.At); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *sqliteFocusRepository) ListInterruptions(sessionID string) ([]model.FocusInterruption, error) {
	rows, err := r.db.Query(`SELECT id, session_id, source, reason, at FROM focus_interruptions WHERE session_id = ? ORDER BY at ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.FocusInterruption{}
	for rows.Next() {
		var i model.FocusInterruption
		var reason sql.NullString
		if err := rows.Scan(&i.ID, &i.SessionID, &i.Source, &reason, &i.At); err != nil {
			return nil, err
		}
		i.Reason = reason.String
		items = append(items, i)
	}
	return items, rows.Err()
}

// ListEndedSessions returns the user's completed and abandoned sessions that started in [from, to)
func (r *sqliteFocusRepository) ListEndedSessions(workspaceID, user string, from, to time.Time) ([]model.FocusSession, error) {
	rows, err := r.db.Query(`SELECT `+focusSessionSelect+` FROM focus_sessions
		WHERE workspace_id = ? AND user = ? AND status IN ('completed', 'abandoned') AND started_at >= ? AND started_at < ?
		ORDER BY started_at ASC`, workspaceID, user, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.FocusSession{}
	for rows.Next() {
		f, err := scanFocusSession(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *f)
	}
	return items, rows.Err()
}

// CountInterruptionsBySource tallies interruptions logged in [from, to) on the user's sessions
func (r *sqliteFocusRepository) CountInterruptionsBySource(workspaceID, user string, from, to time.Time) (map[model.InterruptionSource]int, error) {
	rows, err := r.db.Query(`
		SELECT i.source, COUNT(*) FROM focus_interruptions i
		JOIN focus_sessions s ON s.id = i.session_id
		WHERE s.workspace_id = ? AND s.user = ? AND i.at >= ? AND i.at < ?
		GROUP BY i.source`, workspaceID, user, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[model.InterruptionSource]int{}
	for rows.Next() {
		var src model.InterruptionSource
		var n int
		if err := rows.Scan(&src, &n); err != nil {
			return nil, err
		}
		out[src] = n
	}
	return out, rows.Err()
}
