package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// HandoffRepository defines persistence for task handoffs and their checklists
type HandoffRepository interface {
	CreateHandoff(h *model.Handoff) error
	GetHandoffByID(id string) (*model.Handoff, error)
	ListHandoffs(filter model.HandoffFilter) ([]model.Handoff, int, error)
	UpdateDraft(h *model.Handoff) error
	DeleteHandoff(id string) error

	TransitionHandoff(h *model.Handoff, from model.HandoffStatus) (bool, error)
	ExpireDue(nowUnix int64, updatedAt time.Time) (int, error)

	AddItem(it *model.HandoffCheckItem) error
	GetItem(id string) (*model.HandoffCheckItem, error)
	SetItemDone(it *model.HandoffCheckItem) error
	DeleteItem(id string) error
	ListItems(handoffIDs []string) (map[string][]model.HandoffCheckItem, error)

	GetHandoffAnalytics(workspaceID string, nowUnix int64) (*model.HandoffAnalytics, error)
}

type sqliteHandoffRepository struct {
	db *sql.DB
}

// NewHandoffRepository creates a new SQLite-backed HandoffRepository
func NewHandoffRepository(db *sql.DB) HandoffRepository {
	return &sqliteHandoffRepository{db: db}
}

const handoffSelect = `id, workspace_id, task_id, from_user, to_user, reason, context_note, status, expires_in_hours,
	sent_at, expires_at, responded_at, response_note, created_at, updated_at`

func scanHandoff(row interface{ Scan(...any) error }) (*model.Handoff, error) {
	var h model.Handoff
	var note, response sql.NullString
	var sent, expires, responded sql.NullTime
	if err := row.Scan(&h.ID, &h.WorkspaceID, &h.TaskID, &h.FromUser, &h.ToUser, &h.Reason, &note, &h.Status,
		&h.ExpiresInHours, &sent, &expires, &responded, &response, &h.CreatedAt, &h.UpdatedAt); err != nil {
		return nil, err
	}
	h.ContextNote, h.ResponseNote = note.String, response.String
	for _, p := range []struct {
		src sql.NullTime
		dst **time.Time
	}{{sent, &h.SentAt}, {expires, &h.ExpiresAt}, {responded, &h.RespondedAt}} {
		if p.src.Valid {
			t := p.src.Time
			*p.dst = &t
		}
	}
	h.Checklist = []model.HandoffCheckItem{}
	return &h, nil
}

// unixOrZero stores an optional time as Unix seconds, 0 meaning unset, for cheap range queries
func unixOrZero(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

// CreateHandoff inserts a draft and its starting checklist in one transaction. The partial unique index
// on open handoffs turns a second open handoff for the same task into ErrHandoffOpenForTask.
func (r *sqliteHandoffRepository) CreateHandoff(h *model.Handoff) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, err = tx.Exec(`INSERT INTO handoffs (`+handoffSelect+`, sent_unix, expires_unix, responded_unix)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		h.ID, h.WorkspaceID, h.TaskID, h.FromUser, h.ToUser, h.Reason, h.ContextNote, h.Status, h.ExpiresInHours,
		h.SentAt, h.ExpiresAt, h.RespondedAt, h.ResponseNote, h.CreatedAt, h.UpdatedAt,
		unixOrZero(h.SentAt), unixOrZero(h.ExpiresAt), unixOrZero(h.RespondedAt))
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return model.ErrHandoffOpenForTask
		}
		return err
	}
	for _, it := range h.Checklist {
		if _, err := tx.Exec(`INSERT INTO handoff_checklist_items (id, handoff_id, text, required, done, done_at, position, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, it.ID, h.ID, it.Text, it.Required, it.Done, it.DoneAt, it.Position, it.CreatedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *sqliteHandoffRepository) GetHandoffByID(id string) (*model.Handoff, error) {
	h, err := scanHandoff(r.db.QueryRow(`SELECT `+handoffSelect+` FROM handoffs WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("handoff not found: %s", id)
		}
		return nil, err
	}
	return h, nil
}

func (r *sqliteHandoffRepository) ListHandoffs(filter model.HandoffFilter) ([]model.Handoff, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	for _, f := range []struct{ col, val string }{
		{"workspace_id", filter.WorkspaceID}, {"task_id", filter.TaskID}, {"from_user", filter.FromUser},
		{"to_user", filter.ToUser}, {"status", filter.Status},
	} {
		if f.val != "" {
			conds = append(conds, f.col+" = ?")
			args = append(args, f.val)
		}
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM handoffs "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.Query("SELECT "+handoffSelect+" FROM handoffs "+where+" ORDER BY created_at DESC, id ASC LIMIT ? OFFSET ?",
		append(args, limit, max(filter.Offset, 0))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []model.Handoff{}
	for rows.Next() {
		h, err := scanHandoff(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *h)
	}
	return items, total, rows.Err()
}

// UpdateDraft saves edits to a handoff that is still a draft
func (r *sqliteHandoffRepository) UpdateDraft(h *model.Handoff) error {
	res, err := r.db.Exec(`UPDATE handoffs SET to_user = ?, reason = ?, context_note = ?, expires_in_hours = ?, updated_at = ?
		WHERE id = ? AND status = 'draft'`, h.ToUser, h.Reason, h.ContextNote, h.ExpiresInHours, h.UpdatedAt, h.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return model.ErrHandoffWrongStatus
	}
	return nil
}

// DeleteHandoff removes a handoff and its checklist in one transaction
func (r *sqliteHandoffRepository) DeleteHandoff(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM handoff_checklist_items WHERE handoff_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM handoffs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "handoff", id); err != nil {
		return err
	}
	return tx.Commit()
}

// TransitionHandoff saves a status change only if the handoff is still in from. It returns false when a
// concurrent request (an accept racing a cancel, say) got there first, so a handoff is decided once.
func (r *sqliteHandoffRepository) TransitionHandoff(h *model.Handoff, from model.HandoffStatus) (bool, error) {
	res, err := r.db.Exec(`UPDATE handoffs SET status = ?, sent_at = ?, expires_at = ?, responded_at = ?, response_note = ?,
			sent_unix = ?, expires_unix = ?, responded_unix = ?, updated_at = ?
		WHERE id = ? AND status = ?`,
		h.Status, h.SentAt, h.ExpiresAt, h.RespondedAt, h.ResponseNote,
		unixOrZero(h.SentAt), unixOrZero(h.ExpiresAt), unixOrZero(h.RespondedAt), h.UpdatedAt,
		h.ID, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// ExpireDue marks every pending handoff whose deadline has passed as expired and returns how many
func (r *sqliteHandoffRepository) ExpireDue(nowUnix int64, updatedAt time.Time) (int, error) {
	res, err := r.db.Exec(`UPDATE handoffs SET status = 'expired', updated_at = ?
		WHERE status = 'pending' AND expires_unix > 0 AND expires_unix <= ?`, updatedAt, nowUnix)
	if err != nil {
		return 0, err
	}
	n, err := res.RowsAffected()
	return int(n), err
}

// requireDraftChange reports ErrHandoffWrongStatus when a draft-only write touched no row
func requireDraftChange(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return model.ErrHandoffWrongStatus
	}
	return nil
}

// AddItem appends a checklist item at the end, only while its handoff is a draft
func (r *sqliteHandoffRepository) AddItem(it *model.HandoffCheckItem) error {
	return requireDraftChange(r.db.Exec(`
		INSERT INTO handoff_checklist_items (id, handoff_id, text, required, done, done_at, position, created_at)
		SELECT ?, ?, ?, ?, 0, NULL,
		       (SELECT COALESCE(MAX(position), 0) + 1 FROM handoff_checklist_items WHERE handoff_id = ?), ?
		WHERE EXISTS (SELECT 1 FROM handoffs WHERE id = ? AND status = 'draft')`,
		it.ID, it.HandoffID, it.Text, it.Required, it.HandoffID, it.CreatedAt, it.HandoffID))
}

const handoffItemSelect = `id, handoff_id, text, required, done, done_at, position, created_at`

func scanHandoffItem(row interface{ Scan(...any) error }) (*model.HandoffCheckItem, error) {
	var it model.HandoffCheckItem
	var doneAt sql.NullTime
	if err := row.Scan(&it.ID, &it.HandoffID, &it.Text, &it.Required, &it.Done, &doneAt, &it.Position, &it.CreatedAt); err != nil {
		return nil, err
	}
	if doneAt.Valid {
		t := doneAt.Time
		it.DoneAt = &t
	}
	return &it, nil
}

func (r *sqliteHandoffRepository) GetItem(id string) (*model.HandoffCheckItem, error) {
	it, err := scanHandoffItem(r.db.QueryRow(`SELECT `+handoffItemSelect+` FROM handoff_checklist_items WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("checklist item not found: %s", id)
		}
		return nil, err
	}
	return it, nil
}

// SetItemDone ticks or unticks an item while its handoff is a draft
func (r *sqliteHandoffRepository) SetItemDone(it *model.HandoffCheckItem) error {
	return requireDraftChange(r.db.Exec(`
		UPDATE handoff_checklist_items SET done = ?, done_at = ?
		WHERE id = ? AND EXISTS (SELECT 1 FROM handoffs WHERE id = handoff_checklist_items.handoff_id AND status = 'draft')`,
		it.Done, it.DoneAt, it.ID))
}

// DeleteItem removes an item while its handoff is a draft
func (r *sqliteHandoffRepository) DeleteItem(id string) error {
	return requireDraftChange(r.db.Exec(`
		DELETE FROM handoff_checklist_items
		WHERE id = ? AND EXISTS (SELECT 1 FROM handoffs WHERE id = handoff_checklist_items.handoff_id AND status = 'draft')`, id))
}

// ListItems loads the checklists of several handoffs in one query, in checklist order
func (r *sqliteHandoffRepository) ListItems(handoffIDs []string) (map[string][]model.HandoffCheckItem, error) {
	out := make(map[string][]model.HandoffCheckItem, len(handoffIDs))
	if len(handoffIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(handoffIDs))
	for i, id := range handoffIDs {
		args[i] = id
	}
	rows, err := r.db.Query(`SELECT `+handoffItemSelect+` FROM handoff_checklist_items
		WHERE handoff_id IN (?`+strings.Repeat(", ?", len(handoffIDs)-1)+`) ORDER BY position ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		it, err := scanHandoffItem(rows)
		if err != nil {
			return nil, err
		}
		out[it.HandoffID] = append(out[it.HandoffID], *it)
	}
	return out, rows.Err()
}

// groupCounts runs a "SELECT key, COUNT(*) ... GROUP BY key" query into a map
func (r *sqliteHandoffRepository) groupCounts(query string, args ...any) (map[string]int, error) {
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

// GetHandoffAnalytics summarises a workspace's handoffs. Acceptance rate counts every handoff the
// receiver had a chance to answer: accepted out of accepted, declined, and expired.
func (r *sqliteHandoffRepository) GetHandoffAnalytics(workspaceID string, nowUnix int64) (*model.HandoffAnalytics, error) {
	a := &model.HandoffAnalytics{WorkspaceID: workspaceID}
	var err error
	if a.ByStatus, err = r.groupCounts(`SELECT status, COUNT(*) FROM handoffs WHERE workspace_id = ? GROUP BY status`, workspaceID); err != nil {
		return nil, err
	}
	if a.ByReason, err = r.groupCounts(`SELECT reason, COUNT(*) FROM handoffs WHERE workspace_id = ? GROUP BY reason`, workspaceID); err != nil {
		return nil, err
	}
	if a.TopReceivers, err = r.groupCounts(`SELECT to_user, COUNT(*) FROM handoffs WHERE workspace_id = ? AND status = 'accepted' GROUP BY to_user`, workspaceID); err != nil {
		return nil, err
	}
	for _, n := range a.ByStatus {
		a.Total += n
	}
	if answered := a.ByStatus["accepted"] + a.ByStatus["declined"] + a.ByStatus["expired"]; answered > 0 {
		a.AcceptanceRate = float64(a.ByStatus["accepted"]) / float64(answered)
	}

	var avgSeconds sql.NullFloat64
	if err := r.db.QueryRow(`
		SELECT AVG(responded_unix - sent_unix),
		       (SELECT COUNT(*) FROM handoffs WHERE workspace_id = ? AND status = 'pending' AND expires_unix > 0 AND expires_unix <= ?)
		FROM handoffs WHERE workspace_id = ? AND status IN ('accepted', 'declined') AND sent_unix > 0 AND responded_unix > 0`,
		workspaceID, nowUnix, workspaceID,
	).Scan(&avgSeconds, &a.PendingOverdue); err != nil {
		return nil, err
	}
	a.AvgResponseMinutes = avgSeconds.Float64 / 60
	return a, nil
}
