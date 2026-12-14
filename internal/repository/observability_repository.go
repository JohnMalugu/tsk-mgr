package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// ObservabilityRepository defines persistence operations for SLOs, pipelines, alerts, probes, and trace anomalies
type ObservabilityRepository interface {
	CreateSLO(slo *model.SLO) error
	GetSLOByID(id string) (*model.SLO, error)
	ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error)
	UpdateSLO(slo *model.SLO) error
	DeleteSLO(id string) error
}

type sqliteObservabilityRepository struct {
	db *sql.DB
}

// NewObservabilityRepository creates a new SQLite-backed ObservabilityRepository
func NewObservabilityRepository(db *sql.DB) ObservabilityRepository {
	return &sqliteObservabilityRepository{db: db}
}

func scanSLO(row interface{ Scan(...any) error }) (*model.SLO, error) {
	var s model.SLO
	var owner sql.NullString
	err := row.Scan(
		&s.ID, &s.WorkspaceID, &s.Code, &s.Name, &s.ServiceName, &s.SLIType,
		&s.TargetPct, &s.WindowDays, &s.ErrorBudgetTotalMinutes, &s.ErrorBudgetRemainingPct,
		&s.BurnRate, &s.Status, &owner, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.Owner = owner.String
	return &s, nil
}

func (r *sqliteObservabilityRepository) CreateSLO(slo *model.SLO) error {
	query := `
		INSERT INTO obs_slos (
			id, workspace_id, code, name, service_name, sli_type, target_pct, window_days,
			error_budget_total_minutes, error_budget_remaining_pct, burn_rate, status,
			owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		slo.ID, slo.WorkspaceID, slo.Code, slo.Name, slo.ServiceName, slo.SLIType,
		slo.TargetPct, slo.WindowDays, slo.ErrorBudgetTotalMinutes, slo.ErrorBudgetRemainingPct,
		slo.BurnRate, slo.Status, slo.Owner, slo.CreatedAt, slo.UpdatedAt,
	)
	return err
}

func (r *sqliteObservabilityRepository) GetSLOByID(id string) (*model.SLO, error) {
	query := `
		SELECT id, workspace_id, code, name, service_name, sli_type, target_pct, window_days,
		       error_budget_total_minutes, error_budget_remaining_pct, burn_rate, status,
		       owner, created_at, updated_at
		FROM obs_slos WHERE id = ?
	`
	slo, err := scanSLO(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("SLO not found: %s", id)
	}
	return slo, err
}

func (r *sqliteObservabilityRepository) ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ServiceName != "" {
		conds = append(conds, "service_name = ?")
		args = append(args, filter.ServiceName)
	}
	if filter.SLIType != "" {
		conds = append(conds, "sli_type = ?")
		args = append(args, filter.SLIType)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM obs_slos "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, service_name, sli_type, target_pct, window_days,
		       error_budget_total_minutes, error_budget_remaining_pct, burn_rate, status,
		       owner, created_at, updated_at
		FROM obs_slos %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	slos := make([]model.SLO, 0)
	for rows.Next() {
		s, err := scanSLO(rows)
		if err != nil {
			return nil, 0, err
		}
		slos = append(slos, *s)
	}
	return slos, total, rows.Err()
}

func (r *sqliteObservabilityRepository) UpdateSLO(slo *model.SLO) error {
	slo.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE obs_slos
		SET error_budget_remaining_pct = ?, burn_rate = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, slo.ErrorBudgetRemainingPct, slo.BurnRate, slo.Status, slo.UpdatedAt, slo.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("SLO not found: %s", slo.ID)
	}
	return nil
}

func (r *sqliteObservabilityRepository) DeleteSLO(id string) error {
	res, err := r.db.Exec("DELETE FROM obs_slos WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("SLO not found: %s", id)
	}
	return nil
}
