package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// PostmortemRepository defines persistence operations for incident postmortems and action items
type PostmortemRepository interface {
	CreatePostmortem(pm *model.Postmortem) error
	GetPostmortemByID(id string) (*model.Postmortem, error)
	ListPostmortems(filter model.PostmortemFilter) ([]model.Postmortem, int, error)
	UpdatePostmortem(pm *model.Postmortem) error
	DeletePostmortem(id string) error

	CreateActionItem(item *model.PostmortemActionItem) error
	GetActionItemByID(id string) (*model.PostmortemActionItem, error)
	ListActionItems(filter model.PostmortemActionFilter) ([]model.PostmortemActionItem, int, error)
	CompleteActionItem(id string, at time.Time) error
	DeleteActionItem(id string) error

	GetPostmortemAnalytics(workspaceID string) (*model.PostmortemAnalytics, error)
}

type sqlitePostmortemRepository struct {
	db *sql.DB
}

// NewPostmortemRepository creates a new SQLite-backed PostmortemRepository
func NewPostmortemRepository(db *sql.DB) PostmortemRepository {
	return &sqlitePostmortemRepository{db: db}
}

func scanPostmortem(row interface{ Scan(...any) error }) (*model.Postmortem, error) {
	var pm model.Postmortem
	var incRef, imp, factors, author sql.NullString
	var pubAt sql.NullTime
	err := row.Scan(
		&pm.ID, &pm.WorkspaceID, &pm.Code, &incRef, &pm.Title, &pm.Severity,
		&imp, &pm.RootCause, &factors, &pm.DetectionMinutes, &pm.MitigationMinutes,
		&pm.CustomerImpactMinutes, &pm.Status, &author, &pubAt, &pm.CreatedAt, &pm.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	pm.IncidentRef = incRef.String
	pm.ImpactSummary = imp.String
	pm.ContributingFactors = factors.String
	pm.Author = author.String
	if pubAt.Valid {
		t := pubAt.Time
		pm.PublishedAt = &t
	}
	return &pm, nil
}

func (r *sqlitePostmortemRepository) CreatePostmortem(pm *model.Postmortem) error {
	query := `
		INSERT INTO postmortems (
			id, workspace_id, code, incident_ref, title, severity, impact_summary, root_cause,
			contributing_factors, detection_minutes, mitigation_minutes, customer_impact_minutes,
			status, author, published_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		pm.ID, pm.WorkspaceID, pm.Code, pm.IncidentRef, pm.Title, pm.Severity, pm.ImpactSummary,
		pm.RootCause, pm.ContributingFactors, pm.DetectionMinutes, pm.MitigationMinutes,
		pm.CustomerImpactMinutes, pm.Status, pm.Author, pm.PublishedAt, pm.CreatedAt, pm.UpdatedAt,
	)
	return err
}

func (r *sqlitePostmortemRepository) GetPostmortemByID(id string) (*model.Postmortem, error) {
	query := `
		SELECT id, workspace_id, code, incident_ref, title, severity, impact_summary, root_cause,
		       contributing_factors, detection_minutes, mitigation_minutes, customer_impact_minutes,
		       status, author, published_at, created_at, updated_at
		FROM postmortems WHERE id = ?
	`
	pm, err := scanPostmortem(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("postmortem not found: %s", id)
	}
	return pm, err
}

func (r *sqlitePostmortemRepository) ListPostmortems(filter model.PostmortemFilter) ([]model.Postmortem, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Severity != "" {
		conds = append(conds, "severity = ?")
		args = append(args, filter.Severity)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(title LIKE ? OR root_cause LIKE ? OR code LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM postmortems "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, incident_ref, title, severity, impact_summary, root_cause,
		       contributing_factors, detection_minutes, mitigation_minutes, customer_impact_minutes,
		       status, author, published_at, created_at, updated_at
		FROM postmortems %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.Postmortem, 0)
	for rows.Next() {
		pm, err := scanPostmortem(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *pm)
	}
	return items, total, rows.Err()
}

func (r *sqlitePostmortemRepository) UpdatePostmortem(pm *model.Postmortem) error {
	pm.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE postmortems
		SET status = ?, published_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, pm.Status, pm.PublishedAt, pm.UpdatedAt, pm.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("postmortem not found: %s", pm.ID)
	}
	return nil
}

func (r *sqlitePostmortemRepository) DeletePostmortem(id string) error {
	res, err := r.db.Exec("DELETE FROM postmortems WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("postmortem not found: %s", id)
	}
	return nil
}

func scanPMAction(row interface{ Scan(...any) error }) (*model.PostmortemActionItem, error) {
	var a model.PostmortemActionItem
	var owner sql.NullString
	var due, comp sql.NullTime
	err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.PostmortemID, &a.Title, &a.Category, &a.Priority,
		&owner, &a.Status, &due, &comp, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.Owner = owner.String
	if due.Valid {
		t := due.Time
		a.DueDate = &t
	}
	if comp.Valid {
		t := comp.Time
		a.CompletedAt = &t
	}
	return &a, nil
}

func (r *sqlitePostmortemRepository) CreateActionItem(item *model.PostmortemActionItem) error {
	query := `
		INSERT INTO postmortem_action_items (
			id, workspace_id, postmortem_id, title, category, priority, owner,
			status, due_date, completed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		item.ID, item.WorkspaceID, item.PostmortemID, item.Title, item.Category, item.Priority,
		item.Owner, item.Status, item.DueDate, item.CompletedAt, item.CreatedAt, item.UpdatedAt,
	)
	return err
}

func (r *sqlitePostmortemRepository) GetActionItemByID(id string) (*model.PostmortemActionItem, error) {
	query := `
		SELECT id, workspace_id, postmortem_id, title, category, priority, owner,
		       status, due_date, completed_at, created_at, updated_at
		FROM postmortem_action_items WHERE id = ?
	`
	a, err := scanPMAction(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("postmortem action item not found: %s", id)
	}
	return a, err
}

func (r *sqlitePostmortemRepository) ListActionItems(filter model.PostmortemActionFilter) ([]model.PostmortemActionItem, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PostmortemID != "" {
		conds = append(conds, "postmortem_id = ?")
		args = append(args, filter.PostmortemID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Priority != "" {
		conds = append(conds, "priority = ?")
		args = append(args, filter.Priority)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM postmortem_action_items "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, postmortem_id, title, category, priority, owner,
		       status, due_date, completed_at, created_at, updated_at
		FROM postmortem_action_items %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.PostmortemActionItem, 0)
	for rows.Next() {
		a, err := scanPMAction(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *a)
	}
	return items, total, rows.Err()
}

func (r *sqlitePostmortemRepository) CompleteActionItem(id string, at time.Time) error {
	res, err := r.db.Exec(
		`UPDATE postmortem_action_items SET status = 'completed', completed_at = ?, updated_at = ? WHERE id = ?`,
		at, at, id,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("postmortem action item not found: %s", id)
	}
	return nil
}

func (r *sqlitePostmortemRepository) DeleteActionItem(id string) error {
	res, err := r.db.Exec("DELETE FROM postmortem_action_items WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("postmortem action item not found: %s", id)
	}
	return nil
}

func (r *sqlitePostmortemRepository) GetPostmortemAnalytics(workspaceID string) (*model.PostmortemAnalytics, error) {
	a := &model.PostmortemAnalytics{
		WorkspaceID:       workspaceID,
		SeverityBreakdown: make(map[string]int),
		EvaluatedAt:       time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM postmortems WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPostmortems)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM postmortems WHERE workspace_id = ? AND status = 'published'`, workspaceID).Scan(&a.PublishedPostmortems)

	var avgDet, avgMit sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(detection_minutes), AVG(mitigation_minutes) FROM postmortems WHERE workspace_id = ?`, workspaceID).Scan(&avgDet, &avgMit)
	if avgDet.Valid {
		a.AvgDetectionMinutes = avgDet.Float64
	}
	if avgMit.Valid {
		a.AvgMitigationMinutes = avgMit.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM postmortem_action_items WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalActionItems)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM postmortem_action_items WHERE workspace_id = ? AND status != 'completed'`, workspaceID).Scan(&a.OpenActionItems)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM postmortem_action_items WHERE workspace_id = ? AND status = 'completed'`, workspaceID).Scan(&a.CompletedActionItems)

	if a.TotalActionItems > 0 {
		a.ActionCompletionPct = (float64(a.CompletedActionItems) / float64(a.TotalActionItems)) * 100.0
	}

	rows, err := r.db.Query(`SELECT severity, COUNT(*) FROM postmortems WHERE workspace_id = ? GROUP BY severity`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if scanErr := rows.Scan(&k, &v); scanErr == nil {
				a.SeverityBreakdown[k] = v
			}
		}
	}

	pubRatio := 100.0
	if a.TotalPostmortems > 0 {
		pubRatio = (float64(a.PublishedPostmortems) / float64(a.TotalPostmortems)) * 100.0
	}
	compRatio := a.ActionCompletionPct
	if a.TotalActionItems == 0 {
		compRatio = 100.0
	}
	a.LearningCultureScore = (pubRatio * 0.4) + (compRatio * 0.6)

	return a, nil
}
