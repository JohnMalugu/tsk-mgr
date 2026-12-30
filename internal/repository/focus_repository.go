package repository

import (
	"database/sql"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// FocusRepository defines persistence for focus sessions, their interruptions, and users' Pomodoro settings
type FocusRepository interface {
	GetSettings(workspaceID, user string) (*model.FocusSettings, error)
	SaveSettings(s *model.FocusSettings) error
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
