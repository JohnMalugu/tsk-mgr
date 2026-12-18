package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// BillingRepository defines persistence operations for multi-tenant billing, metering, and entitlements
type BillingRepository interface {
	CreatePlan(p *model.BillingPlan) error
	GetPlanByID(id string) (*model.BillingPlan, error)
	ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error)
	DeletePlan(id string) error
}

type sqliteBillingRepository struct {
	db *sql.DB
}

// NewBillingRepository creates a new SQLite-backed BillingRepository
func NewBillingRepository(db *sql.DB) BillingRepository {
	return &sqliteBillingRepository{db: db}
}

func scanBillingPlan(row interface{ Scan(...any) error }) (*model.BillingPlan, error) {
	var p model.BillingPlan
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &p.Tier,
		&p.MonthlyPriceCents, &p.AnnualPriceCents, &p.Currency,
		&p.IncludedSeats, &p.APIQuotaMonthly, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *sqliteBillingRepository) CreatePlan(p *model.BillingPlan) error {
	query := `
		INSERT INTO billing_plans (
			id, workspace_id, code, name, tier, monthly_price_cents, annual_price_cents,
			currency, included_seats, api_quota_monthly, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.Tier, p.MonthlyPriceCents, p.AnnualPriceCents,
		p.Currency, p.IncludedSeats, p.APIQuotaMonthly, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *sqliteBillingRepository) GetPlanByID(id string) (*model.BillingPlan, error) {
	query := `
		SELECT id, workspace_id, code, name, tier, monthly_price_cents, annual_price_cents,
		       currency, included_seats, api_quota_monthly, status, created_at, updated_at
		FROM billing_plans WHERE id = ?
	`
	p, err := scanBillingPlan(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("billing plan not found: %s", id)
	}
	return p, err
}

func (r *sqliteBillingRepository) ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error) {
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

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM billing_plans "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, tier, monthly_price_cents, annual_price_cents,
		       currency, included_seats, api_quota_monthly, status, created_at, updated_at
		FROM billing_plans %s
		ORDER BY monthly_price_cents ASC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	plans := make([]model.BillingPlan, 0)
	for rows.Next() {
		p, err := scanBillingPlan(rows)
		if err != nil {
			return nil, 0, err
		}
		plans = append(plans, *p)
	}
	return plans, total, rows.Err()
}

func (r *sqliteBillingRepository) DeletePlan(id string) error {
	res, err := r.db.Exec("DELETE FROM billing_plans WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("billing plan not found: %s", id)
	}
	return nil
}
