package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// DRRepository defines persistence operations for multi-region disaster recovery and failover orchestration
type DRRepository interface {
	CreatePlan(p *model.FailoverPlan) error
	GetPlanByID(id string) (*model.FailoverPlan, error)
	ListPlans(filter model.FailoverPlanFilter) ([]model.FailoverPlan, int, error)
	UpdatePlan(p *model.FailoverPlan) error
	TouchPlanLastTested(id string, at time.Time) error
	DeletePlan(id string) error
}

type sqliteDRRepository struct {
	db *sql.DB
}

// NewDRRepository creates a new SQLite-backed DRRepository
func NewDRRepository(db *sql.DB) DRRepository {
	return &sqliteDRRepository{db: db}
}

func scanFailoverPlan(row interface{ Scan(...any) error }) (*model.FailoverPlan, error) {
	var p model.FailoverPlan
	var owner sql.NullString
	var lastTested sql.NullTime
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &p.ServiceName, &p.Tier,
		&p.PrimaryRegion, &p.FailoverRegion, &p.RPOMinutes, &p.RTOMinutes,
		&p.ReplicationMode, &p.Status, &lastTested, &owner, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.Owner = owner.String
	if lastTested.Valid {
		t := lastTested.Time
		p.LastTestedAt = &t
	}
	return &p, nil
}

func (r *sqliteDRRepository) CreatePlan(p *model.FailoverPlan) error {
	query := `
		INSERT INTO dr_failover_plans (
			id, workspace_id, code, name, service_name, tier, primary_region, failover_region,
			rpo_minutes, rto_minutes, replication_mode, status, last_tested_at, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.ServiceName, p.Tier, p.PrimaryRegion, p.FailoverRegion,
		p.RPOMinutes, p.RTOMinutes, p.ReplicationMode, p.Status, p.LastTestedAt, p.Owner, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *sqliteDRRepository) GetPlanByID(id string) (*model.FailoverPlan, error) {
	query := `
		SELECT id, workspace_id, code, name, service_name, tier, primary_region, failover_region,
		       rpo_minutes, rto_minutes, replication_mode, status, last_tested_at, owner, created_at, updated_at
		FROM dr_failover_plans WHERE id = ?
	`
	p, err := scanFailoverPlan(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failover plan not found: %s", id)
	}
	return p, err
}

func (r *sqliteDRRepository) ListPlans(filter model.FailoverPlanFilter) ([]model.FailoverPlan, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Tier != "" {
		conds = append(conds, "tier = ?")
		args = append(args, filter.Tier)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR service_name LIKE ? OR code LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM dr_failover_plans "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, service_name, tier, primary_region, failover_region,
		       rpo_minutes, rto_minutes, replication_mode, status, last_tested_at, owner, created_at, updated_at
		FROM dr_failover_plans %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	plans := make([]model.FailoverPlan, 0)
	for rows.Next() {
		p, err := scanFailoverPlan(rows)
		if err != nil {
			return nil, 0, err
		}
		plans = append(plans, *p)
	}
	return plans, total, rows.Err()
}

func (r *sqliteDRRepository) UpdatePlan(p *model.FailoverPlan) error {
	p.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE dr_failover_plans
		SET rpo_minutes = ?, rto_minutes = ?, replication_mode = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, p.RPOMinutes, p.RTOMinutes, p.ReplicationMode, p.Status, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("failover plan not found: %s", p.ID)
	}
	return nil
}

func (r *sqliteDRRepository) TouchPlanLastTested(id string, at time.Time) error {
	_, err := r.db.Exec(`UPDATE dr_failover_plans SET last_tested_at = ?, updated_at = ? WHERE id = ?`, at, at, id)
	return err
}

func (r *sqliteDRRepository) DeletePlan(id string) error {
	res, err := r.db.Exec("DELETE FROM dr_failover_plans WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("failover plan not found: %s", id)
	}
	return nil
}
