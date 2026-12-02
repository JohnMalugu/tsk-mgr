package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	ErrStrategyPillarNotFound     = errors.New("strategic pillar not found")
	ErrStrategyPillarCodeConflict = errors.New("strategic pillar with this code already exists")
	ErrStrategyObjectiveNotFound  = errors.New("strategic objective not found")
	ErrStrategyObjCodeConflict    = errors.New("strategic objective with this code already exists")
	ErrStrategyInitiativeNotFound = errors.New("strategic initiative not found")
)

// StrategyRepository defines persistence operations for ITIL 4 Strategy Management
type StrategyRepository interface {
	// Pillars
	CreatePillar(ctx context.Context, p *model.StrategicPillar) error
	GetPillarByID(ctx context.Context, id string) (*model.StrategicPillar, error)
	GetPillarByCode(ctx context.Context, workspaceID, code string) (*model.StrategicPillar, error)
	UpdatePillar(ctx context.Context, p *model.StrategicPillar) error
	DeletePillar(ctx context.Context, id string) error
	ListPillars(ctx context.Context, filter model.StrategicPillarFilter) ([]model.StrategicPillar, int, error)

	// Objectives
	CreateObjective(ctx context.Context, o *model.StrategicObjective) error
	GetObjectiveByID(ctx context.Context, id string) (*model.StrategicObjective, error)
	UpdateObjective(ctx context.Context, o *model.StrategicObjective) error
	DeleteObjective(ctx context.Context, id string) error
	ListObjectives(ctx context.Context, filter model.StrategicObjectiveFilter) ([]model.StrategicObjective, int, error)

	// Initiatives
	CreateInitiative(ctx context.Context, init *model.StrategicInitiative) error
	GetInitiativeByID(ctx context.Context, id string) (*model.StrategicInitiative, error)
	UpdateInitiative(ctx context.Context, init *model.StrategicInitiative) error
	DeleteInitiative(ctx context.Context, id string) error
	ListInitiatives(ctx context.Context, filter model.StrategicInitiativeFilter) ([]model.StrategicInitiative, int, error)

	// Analytics
	GetStrategyAnalytics(ctx context.Context, workspaceID string) (*model.StrategyAnalytics, error)
}

type strategyRepository struct {
	db *sql.DB
}

// NewStrategyRepository creates a SQLite-backed StrategyRepository
func NewStrategyRepository(db *sql.DB) StrategyRepository {
	return &strategyRepository{db: db}
}

// CreatePillar inserts a new strategic pillar
func (r *strategyRepository) CreatePillar(ctx context.Context, p *model.StrategicPillar) error {
	query := `
		INSERT INTO strategy_pillars (
			id, workspace_id, code, name, description, category, horizon,
			executive_sponsor, owner_id, budget_allocated, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.Description, p.Category, p.Horizon,
		p.ExecutiveSponsor, p.OwnerID, p.BudgetAllocated, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrStrategyPillarCodeConflict
		}
		return err
	}
	return nil
}

func scanStrategicPillar(row interface{ Scan(dest ...any) error }) (*model.StrategicPillar, error) {
	var p model.StrategicPillar
	var desc, sponsor, owner sql.NullString
	if err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &desc, &p.Category, &p.Horizon,
		&sponsor, &owner, &p.BudgetAllocated, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	p.Description = desc.String
	p.ExecutiveSponsor = sponsor.String
	p.OwnerID = owner.String
	return &p, nil
}

// GetPillarByID fetches a strategic pillar by ID
func (r *strategyRepository) GetPillarByID(ctx context.Context, id string) (*model.StrategicPillar, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, category, horizon,
		       executive_sponsor, owner_id, budget_allocated, status, created_at, updated_at
		FROM strategy_pillars WHERE id = ?
	`, id)
	p, err := scanStrategicPillar(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStrategyPillarNotFound
	}
	return p, err
}

// GetPillarByCode fetches a strategic pillar by workspace and code
func (r *strategyRepository) GetPillarByCode(ctx context.Context, workspaceID, code string) (*model.StrategicPillar, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, category, horizon,
		       executive_sponsor, owner_id, budget_allocated, status, created_at, updated_at
		FROM strategy_pillars WHERE workspace_id = ? AND code = ?
	`, workspaceID, code)
	p, err := scanStrategicPillar(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStrategyPillarNotFound
	}
	return p, err
}

// UpdatePillar updates an existing strategic pillar
func (r *strategyRepository) UpdatePillar(ctx context.Context, p *model.StrategicPillar) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE strategy_pillars
		SET name = ?, description = ?, horizon = ?, executive_sponsor = ?,
		    owner_id = ?, budget_allocated = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, p.Name, p.Description, p.Horizon, p.ExecutiveSponsor, p.OwnerID,
		p.BudgetAllocated, p.Status, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyPillarNotFound
	}
	return nil
}

// DeletePillar removes a strategic pillar by ID
func (r *strategyRepository) DeletePillar(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM strategy_pillars WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyPillarNotFound
	}
	return nil
}

// ListPillars queries strategic pillars with filtering and pagination
func (r *strategyRepository) ListPillars(ctx context.Context, filter model.StrategicPillarFilter) ([]model.StrategicPillar, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Category != "" {
		where = append(where, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM strategy_pillars WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, category, horizon,
		       executive_sponsor, owner_id, budget_allocated, status, created_at, updated_at
		FROM strategy_pillars WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.StrategicPillar, 0)
	for rows.Next() {
		p, err := scanStrategicPillar(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *p)
	}
	return result, total, rows.Err()
}

// CreateObjective inserts a new strategic objective
func (r *strategyRepository) CreateObjective(ctx context.Context, o *model.StrategicObjective) error {
	query := `
		INSERT INTO strategy_objectives (
			id, workspace_id, pillar_id, code, title, description, owner_id,
			timeframe, priority, progress_pct, status, target_date, completed_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		o.ID, o.WorkspaceID, o.PillarID, o.Code, o.Title, o.Description, o.OwnerID,
		o.Timeframe, o.Priority, o.ProgressPct, o.Status, o.TargetDate, o.CompletedAt,
		o.CreatedAt, o.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrStrategyObjCodeConflict
		}
		return err
	}
	return nil
}

func scanStrategicObjective(row interface{ Scan(dest ...any) error }) (*model.StrategicObjective, error) {
	var o model.StrategicObjective
	var desc, owner, timeframe sql.NullString
	var targetDate, completedAt sql.NullTime
	if err := row.Scan(
		&o.ID, &o.WorkspaceID, &o.PillarID, &o.Code, &o.Title, &desc, &owner,
		&timeframe, &o.Priority, &o.ProgressPct, &o.Status, &targetDate, &completedAt,
		&o.CreatedAt, &o.UpdatedAt,
	); err != nil {
		return nil, err
	}
	o.Description = desc.String
	o.OwnerID = owner.String
	o.Timeframe = timeframe.String
	if targetDate.Valid {
		t := targetDate.Time
		o.TargetDate = &t
	}
	if completedAt.Valid {
		t := completedAt.Time
		o.CompletedAt = &t
	}
	return &o, nil
}

// GetObjectiveByID fetches a strategic objective by ID
func (r *strategyRepository) GetObjectiveByID(ctx context.Context, id string) (*model.StrategicObjective, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, pillar_id, code, title, description, owner_id,
		       timeframe, priority, progress_pct, status, target_date, completed_at,
		       created_at, updated_at
		FROM strategy_objectives WHERE id = ?
	`, id)
	o, err := scanStrategicObjective(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStrategyObjectiveNotFound
	}
	return o, err
}

// UpdateObjective updates an existing strategic objective
func (r *strategyRepository) UpdateObjective(ctx context.Context, o *model.StrategicObjective) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE strategy_objectives
		SET title = ?, description = ?, owner_id = ?, timeframe = ?, priority = ?,
		    progress_pct = ?, status = ?, target_date = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`, o.Title, o.Description, o.OwnerID, o.Timeframe, o.Priority,
		o.ProgressPct, o.Status, o.TargetDate, o.CompletedAt, o.UpdatedAt, o.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyObjectiveNotFound
	}
	return nil
}

// DeleteObjective deletes a strategic objective by ID
func (r *strategyRepository) DeleteObjective(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM strategy_objectives WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyObjectiveNotFound
	}
	return nil
}

// ListObjectives queries strategic objectives with filtering and pagination
func (r *strategyRepository) ListObjectives(ctx context.Context, filter model.StrategicObjectiveFilter) ([]model.StrategicObjective, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PillarID != "" {
		where = append(where, "pillar_id = ?")
		args = append(args, filter.PillarID)
	}
	if filter.Priority != "" {
		where = append(where, "priority = ?")
		args = append(args, filter.Priority)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.OwnerID != "" {
		where = append(where, "owner_id = ?")
		args = append(args, filter.OwnerID)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(title) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM strategy_objectives WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, pillar_id, code, title, description, owner_id,
		       timeframe, priority, progress_pct, status, target_date, completed_at,
		       created_at, updated_at
		FROM strategy_objectives WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.StrategicObjective, 0)
	for rows.Next() {
		o, err := scanStrategicObjective(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *o)
	}
	return result, total, rows.Err()
}

// CreateInitiative inserts a new strategic initiative
func (r *strategyRepository) CreateInitiative(ctx context.Context, init *model.StrategicInitiative) error {
	query := `
		INSERT INTO strategy_initiatives (
			id, workspace_id, objective_id, name, description, lead_id,
			investment_amount, expected_roi_pct, status, start_date, target_date,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		init.ID, init.WorkspaceID, init.ObjectiveID, init.Name, init.Description, init.LeadID,
		init.InvestmentAmount, init.ExpectedROIPct, init.Status, init.StartDate, init.TargetDate,
		init.CreatedAt, init.UpdatedAt,
	)
	return err
}

func scanStrategicInitiative(row interface{ Scan(dest ...any) error }) (*model.StrategicInitiative, error) {
	var init model.StrategicInitiative
	var desc, lead sql.NullString
	var startDate, targetDate sql.NullTime
	if err := row.Scan(
		&init.ID, &init.WorkspaceID, &init.ObjectiveID, &init.Name, &desc, &lead,
		&init.InvestmentAmount, &init.ExpectedROIPct, &init.Status, &startDate, &targetDate,
		&init.CreatedAt, &init.UpdatedAt,
	); err != nil {
		return nil, err
	}
	init.Description = desc.String
	init.LeadID = lead.String
	if startDate.Valid {
		t := startDate.Time
		init.StartDate = &t
	}
	if targetDate.Valid {
		t := targetDate.Time
		init.TargetDate = &t
	}
	return &init, nil
}

// GetInitiativeByID fetches a strategic initiative by ID
func (r *strategyRepository) GetInitiativeByID(ctx context.Context, id string) (*model.StrategicInitiative, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, objective_id, name, description, lead_id,
		       investment_amount, expected_roi_pct, status, start_date, target_date,
		       created_at, updated_at
		FROM strategy_initiatives WHERE id = ?
	`, id)
	init, err := scanStrategicInitiative(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrStrategyInitiativeNotFound
	}
	return init, err
}

// UpdateInitiative updates an existing strategic initiative
func (r *strategyRepository) UpdateInitiative(ctx context.Context, init *model.StrategicInitiative) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE strategy_initiatives
		SET name = ?, description = ?, lead_id = ?, investment_amount = ?,
		    expected_roi_pct = ?, status = ?, target_date = ?, updated_at = ?
		WHERE id = ?
	`, init.Name, init.Description, init.LeadID, init.InvestmentAmount,
		init.ExpectedROIPct, init.Status, init.TargetDate, init.UpdatedAt, init.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyInitiativeNotFound
	}
	return nil
}

// DeleteInitiative deletes a strategic initiative by ID
func (r *strategyRepository) DeleteInitiative(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM strategy_initiatives WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrStrategyInitiativeNotFound
	}
	return nil
}

// ListInitiatives queries strategic initiatives with filtering and pagination
func (r *strategyRepository) ListInitiatives(ctx context.Context, filter model.StrategicInitiativeFilter) ([]model.StrategicInitiative, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ObjectiveID != "" {
		where = append(where, "objective_id = ?")
		args = append(args, filter.ObjectiveID)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.LeadID != "" {
		where = append(where, "lead_id = ?")
		args = append(args, filter.LeadID)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM strategy_initiatives WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, objective_id, name, description, lead_id,
		       investment_amount, expected_roi_pct, status, start_date, target_date,
		       created_at, updated_at
		FROM strategy_initiatives WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.StrategicInitiative, 0)
	for rows.Next() {
		init, err := scanStrategicInitiative(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *init)
	}
	return result, total, rows.Err()
}

// GetStrategyAnalytics aggregates executive Strategy Management execution posture KPIs
func (r *strategyRepository) GetStrategyAnalytics(ctx context.Context, workspaceID string) (*model.StrategyAnalytics, error) {
	stats := &model.StrategyAnalytics{
		CategoryDistribution: make(map[string]int),
		ObjectiveStatusDist:  make(map[string]int),
	}

	// Pillars & budget
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_pillars WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalPillars)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_pillars WHERE workspace_id = ? AND status = ?`, workspaceID, model.StrategyPillarActive).Scan(&stats.ActivePillars)

	var totalBudget sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `SELECT SUM(budget_allocated) FROM strategy_pillars WHERE workspace_id = ?`, workspaceID).Scan(&totalBudget)
	if totalBudget.Valid {
		stats.TotalBudgetAllocated = math.Round(totalBudget.Float64*100) / 100
	}

	catRows, err := r.db.QueryContext(ctx, `SELECT category, COUNT(*) FROM strategy_pillars WHERE workspace_id = ? GROUP BY category`, workspaceID)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var cat string
			var cnt int
			if scanErr := catRows.Scan(&cat, &cnt); scanErr == nil {
				stats.CategoryDistribution[cat] = cnt
			}
		}
	}

	// Objectives
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_objectives WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalObjectives)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_objectives WHERE workspace_id = ? AND status = ?`, workspaceID, model.StrategyObjCompleted).Scan(&stats.CompletedObjectives)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_objectives WHERE workspace_id = ? AND status IN (?, ?)`, workspaceID, model.StrategyObjAtRisk, model.StrategyObjBehind).Scan(&stats.AtRiskObjectives)

	var avgProg sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `SELECT AVG(progress_pct) FROM strategy_objectives WHERE workspace_id = ?`, workspaceID).Scan(&avgProg)
	if avgProg.Valid {
		stats.AvgObjectiveProgress = math.Round(avgProg.Float64*100) / 100
	}

	stRows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM strategy_objectives WHERE workspace_id = ? GROUP BY status`, workspaceID)
	if err == nil {
		defer stRows.Close()
		for stRows.Next() {
			var st string
			var cnt int
			if scanErr := stRows.Scan(&st, &cnt); scanErr == nil {
				stats.ObjectiveStatusDist[st] = cnt
			}
		}
	}

	// Initiatives & ROI
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_initiatives WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalInitiatives)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_initiatives WHERE workspace_id = ? AND status = ?`, workspaceID, model.StrategyInitInProgress).Scan(&stats.InProgressInitiatives)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM strategy_initiatives WHERE workspace_id = ? AND status = ?`, workspaceID, model.StrategyInitCompleted).Scan(&stats.CompletedInitiatives)

	var totalInv, avgROI sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `SELECT SUM(investment_amount), AVG(expected_roi_pct) FROM strategy_initiatives WHERE workspace_id = ?`, workspaceID).Scan(&totalInv, &avgROI)
	if totalInv.Valid {
		stats.TotalInvestment = math.Round(totalInv.Float64*100) / 100
	}
	if avgROI.Valid {
		stats.AvgExpectedROIPct = math.Round(avgROI.Float64*100) / 100
	}

	// Composite Strategy Execution Index (0-100)
	// Weighted: 50% average objective progress, 30% healthy (non-at-risk) objective ratio, 20% initiative execution momentum
	progScore := 100.0
	healthyObjScore := 100.0
	if stats.TotalObjectives > 0 {
		progScore = stats.AvgObjectiveProgress
		healthyObjScore = (float64(stats.TotalObjectives-stats.AtRiskObjectives) / float64(stats.TotalObjectives)) * 100.0
	}
	initScore := 100.0
	if stats.TotalInitiatives > 0 {
		activeOrDone := stats.InProgressInitiatives + stats.CompletedInitiatives
		initScore = (float64(activeOrDone) / float64(stats.TotalInitiatives)) * 100.0
	}

	index := 0.50*progScore + 0.30*healthyObjScore + 0.20*initScore
	if index < 0 {
		index = 0
	}
	if index > 100 {
		index = 100
	}
	stats.StrategyExecutionIndex = math.Round(index*100) / 100

	return stats, nil
}
