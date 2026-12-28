package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// ReminderRepository defines persistence for task reminders and task watchers
type ReminderRepository interface {
	CreateReminder(r *model.TaskReminder) error
	GetReminderByID(id string) (*model.TaskReminder, error)
	ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error)
	UpdateReminder(r *model.TaskReminder) error
	DeleteReminder(id string) error

	ListDueReminders(nowUnix int64, limit int) ([]model.TaskReminder, error)
	ClaimReminderDispatch(r *model.TaskReminder, expectedDueUnix int64) (bool, error)

	AddWatcher(w *model.TaskWatcher) error
	ListWatchers(workspaceID, taskID, userID string) ([]model.TaskWatcher, error)
	RemoveWatcher(id string) error

	GetReminderAnalytics(workspaceID string, nowUnix int64) (*model.ReminderAnalytics, error)
}

type sqliteReminderRepository struct {
	db *sql.DB
}

// NewReminderRepository creates a new SQLite-backed ReminderRepository
func NewReminderRepository(db *sql.DB) ReminderRepository {
	return &sqliteReminderRepository{db: db}
}

const reminderSelect = `id, workspace_id, task_id, recipient, note, channel, recurrence, notify_watchers,
	remind_at, status, snooze_count, sent_count, last_sent_at, created_by, created_at, updated_at`

func scanReminder(row interface{ Scan(...any) error }) (*model.TaskReminder, error) {
	var r model.TaskReminder
	var note, createdBy sql.NullString
	var lastSent sql.NullTime
	err := row.Scan(
		&r.ID, &r.WorkspaceID, &r.TaskID, &r.Recipient, &note, &r.Channel, &r.Recurrence, &r.NotifyWatchers,
		&r.RemindAt, &r.Status, &r.SnoozeCount, &r.SentCount, &lastSent, &createdBy, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	r.Note = note.String
	r.CreatedBy = createdBy.String
	if lastSent.Valid {
		t := lastSent.Time
		r.LastSentAt = &t
	}
	return &r, nil
}

func reminderLastSentArg(r *model.TaskReminder) any {
	if r.LastSentAt == nil {
		return nil
	}
	return *r.LastSentAt
}

func (s *sqliteReminderRepository) CreateReminder(r *model.TaskReminder) error {
	_, err := s.db.Exec(`
		INSERT INTO task_reminders (`+reminderSelect+`, due_unix)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.WorkspaceID, r.TaskID, r.Recipient, r.Note, r.Channel, r.Recurrence, r.NotifyWatchers,
		r.RemindAt, r.Status, r.SnoozeCount, r.SentCount, reminderLastSentArg(r), r.CreatedBy, r.CreatedAt, r.UpdatedAt,
		r.RemindAt.Unix(),
	)
	return err
}

func (s *sqliteReminderRepository) GetReminderByID(id string) (*model.TaskReminder, error) {
	r, err := scanReminder(s.db.QueryRow(`SELECT `+reminderSelect+` FROM task_reminders WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("reminder not found: %s", id)
		}
		return nil, err
	}
	return r, nil
}

func (s *sqliteReminderRepository) ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.TaskID != "" {
		conds = append(conds, "task_id = ?")
		args = append(args, filter.TaskID)
	}
	if filter.Recipient != "" {
		conds = append(conds, "recipient = ?")
		args = append(args, filter.Recipient)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM task_reminders "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := max(filter.Offset, 0)
	rows, err := s.db.Query(
		"SELECT "+reminderSelect+" FROM task_reminders "+where+" ORDER BY due_unix ASC, created_at ASC LIMIT ? OFFSET ?",
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.TaskReminder{}
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *r)
	}
	return items, total, rows.Err()
}

func (s *sqliteReminderRepository) UpdateReminder(r *model.TaskReminder) error {
	res, err := s.db.Exec(`
		UPDATE task_reminders SET note = ?, channel = ?, recurrence = ?, notify_watchers = ?, remind_at = ?,
			due_unix = ?, status = ?, snooze_count = ?, sent_count = ?, last_sent_at = ?, updated_at = ?
		WHERE id = ?`,
		r.Note, r.Channel, r.Recurrence, r.NotifyWatchers, r.RemindAt,
		r.RemindAt.Unix(), r.Status, r.SnoozeCount, r.SentCount, reminderLastSentArg(r), r.UpdatedAt, r.ID,
	)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "reminder", r.ID)
}

func (s *sqliteReminderRepository) DeleteReminder(id string) error {
	res, err := s.db.Exec(`DELETE FROM task_reminders WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "reminder", id)
}

// ListDueReminders returns open reminders whose time has come, oldest first
func (s *sqliteReminderRepository) ListDueReminders(nowUnix int64, limit int) ([]model.TaskReminder, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := s.db.Query(`
		SELECT `+reminderSelect+` FROM task_reminders
		WHERE status IN ('pending', 'snoozed') AND due_unix <= ?
		ORDER BY due_unix ASC LIMIT ?`, nowUnix, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.TaskReminder{}
	for rows.Next() {
		r, err := scanReminder(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *r)
	}
	return items, rows.Err()
}

// ClaimReminderDispatch saves a fired reminder only if it is still open and still due at expectedDueUnix.
// It returns false when another dispatcher already claimed it, so a reminder never fires twice.
func (s *sqliteReminderRepository) ClaimReminderDispatch(r *model.TaskReminder, expectedDueUnix int64) (bool, error) {
	res, err := s.db.Exec(`
		UPDATE task_reminders SET remind_at = ?, due_unix = ?, status = ?, sent_count = ?, last_sent_at = ?, updated_at = ?
		WHERE id = ? AND due_unix = ? AND status IN ('pending', 'snoozed')`,
		r.RemindAt, r.RemindAt.Unix(), r.Status, r.SentCount, reminderLastSentArg(r), r.UpdatedAt,
		r.ID, expectedDueUnix,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

func (s *sqliteReminderRepository) AddWatcher(w *model.TaskWatcher) error {
	_, err := s.db.Exec(`
		INSERT INTO task_watchers (id, workspace_id, task_id, user_id, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		w.ID, w.WorkspaceID, w.TaskID, w.UserID, w.Reason, w.CreatedAt,
	)
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return fmt.Errorf("%s is already watching task %s", w.UserID, w.TaskID)
	}
	return err
}

func (s *sqliteReminderRepository) ListWatchers(workspaceID, taskID, userID string) ([]model.TaskWatcher, error) {
	conds := []string{"1=1"}
	args := []any{}
	if workspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, workspaceID)
	}
	if taskID != "" {
		conds = append(conds, "task_id = ?")
		args = append(args, taskID)
	}
	if userID != "" {
		conds = append(conds, "user_id = ?")
		args = append(args, userID)
	}
	rows, err := s.db.Query(`
		SELECT id, workspace_id, task_id, user_id, reason, created_at FROM task_watchers
		WHERE `+strings.Join(conds, " AND ")+` ORDER BY created_at ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.TaskWatcher{}
	for rows.Next() {
		var w model.TaskWatcher
		var reason sql.NullString
		if err := rows.Scan(&w.ID, &w.WorkspaceID, &w.TaskID, &w.UserID, &reason, &w.CreatedAt); err != nil {
			return nil, err
		}
		w.Reason = reason.String
		items = append(items, w)
	}
	return items, rows.Err()
}

func (s *sqliteReminderRepository) RemoveWatcher(id string) error {
	res, err := s.db.Exec(`DELETE FROM task_watchers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "watcher", id)
}

func (s *sqliteReminderRepository) GetReminderAnalytics(workspaceID string, nowUnix int64) (*model.ReminderAnalytics, error) {
	a := &model.ReminderAnalytics{
		WorkspaceID:      workspaceID,
		ChannelBreakdown: make(map[string]int),
		EvaluatedAt:      time.Unix(nowUnix, 0).UTC(),
	}
	var deliveries, snoozes sql.NullInt64
	err := s.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(status IN ('pending', 'snoozed')), 0),
		       COALESCE(SUM(status IN ('pending', 'snoozed') AND due_unix <= ?), 0),
		       COALESCE(SUM(status = 'sent'), 0),
		       COALESCE(SUM(status = 'cancelled'), 0),
		       COALESCE(SUM(recurrence != 'none'), 0),
		       SUM(sent_count), SUM(snooze_count)
		FROM task_reminders WHERE workspace_id = ?`, nowUnix, workspaceID,
	).Scan(&a.TotalReminders, &a.OpenReminders, &a.OverdueReminders, &a.SentReminders,
		&a.CancelledCount, &a.RecurringCount, &deliveries, &snoozes)
	if err != nil {
		return nil, err
	}
	a.TotalDeliveries = int(deliveries.Int64)
	a.TotalSnoozes = int(snoozes.Int64)
	if a.TotalReminders > 0 {
		a.SnoozeRate = float64(a.TotalSnoozes) / float64(a.TotalReminders)
	}

	rows, err := s.db.Query(`SELECT channel, COUNT(*) FROM task_reminders WHERE workspace_id = ? GROUP BY channel`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ch string
		var n int
		if err := rows.Scan(&ch, &n); err != nil {
			return nil, err
		}
		a.ChannelBreakdown[ch] = n
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := s.db.QueryRow(
		`SELECT COUNT(*), COUNT(DISTINCT task_id) FROM task_watchers WHERE workspace_id = ?`, workspaceID,
	).Scan(&a.TotalWatchers, &a.WatchedTasks); err != nil {
		return nil, err
	}
	return a, nil
}
