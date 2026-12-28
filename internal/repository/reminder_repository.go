package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// ReminderRepository defines persistence for task reminders and task watchers
type ReminderRepository interface {
	CreateReminder(r *model.TaskReminder) error
	GetReminderByID(id string) (*model.TaskReminder, error)
	ListReminders(filter model.ReminderFilter) ([]model.TaskReminder, int, error)
	UpdateReminder(r *model.TaskReminder) error
	DeleteReminder(id string) error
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
