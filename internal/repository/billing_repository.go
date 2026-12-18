package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// BillingRepository defines persistence operations for multi-tenant billing, metering, and entitlements
type BillingRepository interface {
	CreatePlan(p *model.BillingPlan) error
	GetPlanByID(id string) (*model.BillingPlan, error)
	ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error)
	DeletePlan(id string) error

	CreateSubscription(sub *model.TenantSubscription) error
	GetSubscriptionByID(id string) (*model.TenantSubscription, error)
	ListSubscriptions(filter model.SubscriptionFilter) ([]model.TenantSubscription, int, error)
	UpdateSubscription(sub *model.TenantSubscription) error
	DeleteSubscription(id string) error

	RecordUsageEvent(ev *model.UsageMeterEvent) error
	ListUsageEvents(filter model.UsageMeterFilter) ([]model.UsageMeterEvent, int, error)

	CreateEntitlement(e *model.TenantEntitlement) error
	GetEntitlementByID(id string) (*model.TenantEntitlement, error)
	ListEntitlements(filter model.EntitlementFilter) ([]model.TenantEntitlement, int, error)
	UpdateEntitlementUsage(id string, usedValue int64) error
	DeleteEntitlement(id string) error

	CreateAdjustment(adj *model.BillingCreditAdjustment) error
	ListAdjustments(filter model.BillingAdjustmentFilter) ([]model.BillingCreditAdjustment, int, error)
	DeleteAdjustment(id string) error

	GetBillingAnalytics(workspaceID string) (*model.BillingAnalytics, error)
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

func scanTenantSubscription(row interface{ Scan(...any) error }) (*model.TenantSubscription, error) {
	var s model.TenantSubscription
	var canceled sql.NullTime
	err := row.Scan(
		&s.ID, &s.WorkspaceID, &s.PlanID, &s.TenantID, &s.BillingCycle,
		&s.SeatsAllocated, &s.Status, &s.CurrentPeriodStart, &s.CurrentPeriodEnd,
		&canceled, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if canceled.Valid {
		t := canceled.Time
		s.CanceledAt = &t
	}
	return &s, nil
}

func (r *sqliteBillingRepository) CreateSubscription(sub *model.TenantSubscription) error {
	query := `
		INSERT INTO billing_subscriptions (
			id, workspace_id, plan_id, tenant_id, billing_cycle, seats_allocated, status,
			current_period_start, current_period_end, canceled_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		sub.ID, sub.WorkspaceID, sub.PlanID, sub.TenantID, sub.BillingCycle, sub.SeatsAllocated,
		sub.Status, sub.CurrentPeriodStart, sub.CurrentPeriodEnd, sub.CanceledAt, sub.CreatedAt, sub.UpdatedAt,
	)
	return err
}

func (r *sqliteBillingRepository) GetSubscriptionByID(id string) (*model.TenantSubscription, error) {
	query := `
		SELECT id, workspace_id, plan_id, tenant_id, billing_cycle, seats_allocated, status,
		       current_period_start, current_period_end, canceled_at, created_at, updated_at
		FROM billing_subscriptions WHERE id = ?
	`
	s, err := scanTenantSubscription(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("subscription not found: %s", id)
	}
	return s, err
}

func (r *sqliteBillingRepository) ListSubscriptions(filter model.SubscriptionFilter) ([]model.TenantSubscription, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PlanID != "" {
		conds = append(conds, "plan_id = ?")
		args = append(args, filter.PlanID)
	}
	if filter.TenantID != "" {
		conds = append(conds, "tenant_id = ?")
		args = append(args, filter.TenantID)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM billing_subscriptions "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, plan_id, tenant_id, billing_cycle, seats_allocated, status,
		       current_period_start, current_period_end, canceled_at, created_at, updated_at
		FROM billing_subscriptions %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	subs := make([]model.TenantSubscription, 0)
	for rows.Next() {
		s, err := scanTenantSubscription(rows)
		if err != nil {
			return nil, 0, err
		}
		subs = append(subs, *s)
	}
	return subs, total, rows.Err()
}

func (r *sqliteBillingRepository) UpdateSubscription(sub *model.TenantSubscription) error {
	sub.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE billing_subscriptions
		SET seats_allocated = ?, status = ?, canceled_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, sub.SeatsAllocated, sub.Status, sub.CanceledAt, sub.UpdatedAt, sub.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("subscription not found: %s", sub.ID)
	}
	return nil
}

func (r *sqliteBillingRepository) DeleteSubscription(id string) error {
	res, err := r.db.Exec("DELETE FROM billing_subscriptions WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("subscription not found: %s", id)
	}
	return nil
}

func (r *sqliteBillingRepository) RecordUsageEvent(ev *model.UsageMeterEvent) error {
	query := `
		INSERT INTO billing_usage_events (
			id, workspace_id, subscription_id, tenant_id, metric_key, quantity,
			unit_price_cents, idempotency_key, recorded_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		ev.ID, ev.WorkspaceID, ev.SubscriptionID, ev.TenantID, ev.MetricKey,
		ev.Quantity, ev.UnitPriceCents, ev.IdempotencyKey, ev.RecordedAt,
	)
	return err
}

func (r *sqliteBillingRepository) ListUsageEvents(filter model.UsageMeterFilter) ([]model.UsageMeterEvent, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SubscriptionID != "" {
		conds = append(conds, "subscription_id = ?")
		args = append(args, filter.SubscriptionID)
	}
	if filter.MetricKey != "" {
		conds = append(conds, "metric_key = ?")
		args = append(args, filter.MetricKey)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM billing_usage_events "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, subscription_id, tenant_id, metric_key, quantity,
		       unit_price_cents, idempotency_key, recorded_at
		FROM billing_usage_events %s
		ORDER BY recorded_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]model.UsageMeterEvent, 0)
	for rows.Next() {
		var ev model.UsageMeterEvent
		if err := rows.Scan(
			&ev.ID, &ev.WorkspaceID, &ev.SubscriptionID, &ev.TenantID, &ev.MetricKey,
			&ev.Quantity, &ev.UnitPriceCents, &ev.IdempotencyKey, &ev.RecordedAt,
		); err != nil {
			return nil, 0, err
		}
		events = append(events, ev)
	}
	return events, total, rows.Err()
}

func scanEntitlement(row interface{ Scan(...any) error }) (*model.TenantEntitlement, error) {
	var e model.TenantEntitlement
	var enInt int
	err := row.Scan(
		&e.ID, &e.WorkspaceID, &e.SubscriptionID, &e.FeatureKey,
		&e.LimitValue, &e.UsedValue, &enInt, &e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	e.Enabled = enInt != 0
	return &e, nil
}

func (r *sqliteBillingRepository) CreateEntitlement(e *model.TenantEntitlement) error {
	enInt := 0
	if e.Enabled {
		enInt = 1
	}
	query := `
		INSERT INTO billing_entitlements (
			id, workspace_id, subscription_id, feature_key, limit_value, used_value, enabled, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		e.ID, e.WorkspaceID, e.SubscriptionID, e.FeatureKey, e.LimitValue, e.UsedValue, enInt, e.CreatedAt, e.UpdatedAt,
	)
	return err
}

func (r *sqliteBillingRepository) GetEntitlementByID(id string) (*model.TenantEntitlement, error) {
	query := `
		SELECT id, workspace_id, subscription_id, feature_key, limit_value, used_value, enabled, created_at, updated_at
		FROM billing_entitlements WHERE id = ?
	`
	e, err := scanEntitlement(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("entitlement not found: %s", id)
	}
	return e, err
}

func (r *sqliteBillingRepository) ListEntitlements(filter model.EntitlementFilter) ([]model.TenantEntitlement, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SubscriptionID != "" {
		conds = append(conds, "subscription_id = ?")
		args = append(args, filter.SubscriptionID)
	}
	if filter.FeatureKey != "" {
		conds = append(conds, "feature_key = ?")
		args = append(args, filter.FeatureKey)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM billing_entitlements "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, subscription_id, feature_key, limit_value, used_value, enabled, created_at, updated_at
		FROM billing_entitlements %s
		ORDER BY feature_key ASC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.TenantEntitlement, 0)
	for rows.Next() {
		e, err := scanEntitlement(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *e)
	}
	return items, total, rows.Err()
}

func (r *sqliteBillingRepository) UpdateEntitlementUsage(id string, usedValue int64) error {
	res, err := r.db.Exec(`UPDATE billing_entitlements SET used_value = ?, updated_at = ? WHERE id = ?`, usedValue, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("entitlement not found: %s", id)
	}
	return nil
}

func (r *sqliteBillingRepository) DeleteEntitlement(id string) error {
	res, err := r.db.Exec("DELETE FROM billing_entitlements WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("entitlement not found: %s", id)
	}
	return nil
}

func (r *sqliteBillingRepository) CreateAdjustment(adj *model.BillingCreditAdjustment) error {
	query := `
		INSERT INTO billing_adjustments (
			id, workspace_id, subscription_id, adjustment_type, amount_cents, reason, applied_by, applied_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		adj.ID, adj.WorkspaceID, adj.SubscriptionID, adj.AdjustmentType,
		adj.AmountCents, adj.Reason, adj.AppliedBy, adj.AppliedAt,
	)
	return err
}

func (r *sqliteBillingRepository) ListAdjustments(filter model.BillingAdjustmentFilter) ([]model.BillingCreditAdjustment, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SubscriptionID != "" {
		conds = append(conds, "subscription_id = ?")
		args = append(args, filter.SubscriptionID)
	}
	if filter.AdjustmentType != "" {
		conds = append(conds, "adjustment_type = ?")
		args = append(args, filter.AdjustmentType)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM billing_adjustments "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, subscription_id, adjustment_type, amount_cents, reason, applied_by, applied_at
		FROM billing_adjustments %s
		ORDER BY applied_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.BillingCreditAdjustment, 0)
	for rows.Next() {
		var adj model.BillingCreditAdjustment
		var appliedBy sql.NullString
		if err := rows.Scan(
			&adj.ID, &adj.WorkspaceID, &adj.SubscriptionID, &adj.AdjustmentType,
			&adj.AmountCents, &adj.Reason, &appliedBy, &adj.AppliedAt,
		); err != nil {
			return nil, 0, err
		}
		adj.AppliedBy = appliedBy.String
		items = append(items, adj)
	}
	return items, total, rows.Err()
}

func (r *sqliteBillingRepository) DeleteAdjustment(id string) error {
	res, err := r.db.Exec("DELETE FROM billing_adjustments WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("billing adjustment not found: %s", id)
	}
	return nil
}

func (r *sqliteBillingRepository) computeActiveMRRCents(workspaceID string) int64 {
	query := `
		SELECT s.billing_cycle, p.monthly_price_cents, p.annual_price_cents
		FROM billing_subscriptions s
		JOIN billing_plans p ON s.plan_id = p.id
		WHERE s.workspace_id = ? AND s.status = 'active'
	`
	rows, err := r.db.Query(query, workspaceID)
	if err != nil {
		return 0
	}
	defer rows.Close()

	var mrr int64
	for rows.Next() {
		var cycle string
		var monthly, annual int64
		if scanErr := rows.Scan(&cycle, &monthly, &annual); scanErr == nil {
			if cycle == string(model.BillingCycleAnnual) && annual > 0 {
				mrr += annual / 12
			} else {
				mrr += monthly
			}
		}
	}
	return mrr
}

func (r *sqliteBillingRepository) getPlanTierBreakdown(workspaceID string) map[string]int {
	m := make(map[string]int)
	query := `
		SELECT p.tier, COUNT(*)
		FROM billing_subscriptions s
		JOIN billing_plans p ON s.plan_id = p.id
		WHERE s.workspace_id = ?
		GROUP BY p.tier
	`
	rows, err := r.db.Query(query, workspaceID)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var tier string
		var cnt int
		if scanErr := rows.Scan(&tier, &cnt); scanErr == nil {
			m[tier] = cnt
		}
	}
	return m
}

func (r *sqliteBillingRepository) GetBillingAnalytics(workspaceID string) (*model.BillingAnalytics, error) {
	mrr := r.computeActiveMRRCents(workspaceID)
	a := &model.BillingAnalytics{
		WorkspaceID:       workspaceID,
		MRRCents:          mrr,
		ARRCents:          mrr * 12,
		PlanTierBreakdown: r.getPlanTierBreakdown(workspaceID),
		EvaluatedAt:       time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_plans WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPlans)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_subscriptions WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSubscriptions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_subscriptions WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveSubscriptions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_subscriptions WHERE workspace_id = ? AND status = 'trialing'`, workspaceID).Scan(&a.TrialingSubscriptions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_subscriptions WHERE workspace_id = ? AND status = 'past_due'`, workspaceID).Scan(&a.PastDueSubscriptions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_subscriptions WHERE workspace_id = ? AND status = 'canceled'`, workspaceID).Scan(&a.CanceledSubscriptions)

	if a.TotalSubscriptions > 0 {
		a.ChurnRatePct = (float64(a.CanceledSubscriptions) / float64(a.TotalSubscriptions)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM billing_usage_events WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalUsageEvents)
	var meteredRev sql.NullFloat64
	_ = r.db.QueryRow(`SELECT SUM(quantity * unit_price_cents) FROM billing_usage_events WHERE workspace_id = ?`, workspaceID).Scan(&meteredRev)
	if meteredRev.Valid {
		a.MeteredRevenueCents = int64(meteredRev.Float64)
	}

	var credits, overages sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(amount_cents) FROM billing_adjustments WHERE workspace_id = ? AND adjustment_type IN ('promo_credit','sla_credit','refund')`, workspaceID).Scan(&credits)
	if credits.Valid {
		a.TotalCreditsCents = credits.Int64
	}
	_ = r.db.QueryRow(`SELECT SUM(amount_cents) FROM billing_adjustments WHERE workspace_id = ? AND adjustment_type = 'overage_charge'`, workspaceID).Scan(&overages)
	if overages.Valid {
		a.TotalOveragesCents = overages.Int64
	}

	// Composite RevenueHealthIndex (0-100): penalizes churn and past-due ratio
	score := 100.0 - a.ChurnRatePct
	if a.TotalSubscriptions > 0 {
		pastDuePct := (float64(a.PastDueSubscriptions) / float64(a.TotalSubscriptions)) * 100.0
		score -= pastDuePct * 1.5
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.RevenueHealthIndex = score

	return a, nil
}
