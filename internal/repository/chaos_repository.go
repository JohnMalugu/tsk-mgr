package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// ChaosRepository defines persistence operations for chaos experiments and resilience GameDays
type ChaosRepository interface {
	CreateExperiment(exp *model.ChaosExperiment) error
	GetExperimentByID(id string) (*model.ChaosExperiment, error)
	ListExperiments(filter model.ChaosExperimentFilter) ([]model.ChaosExperiment, int, error)
	UpdateExperiment(exp *model.ChaosExperiment) error
	DeleteExperiment(id string) error

	CreateGameDay(gd *model.ChaosGameDay) error
	GetGameDayByID(id string) (*model.ChaosGameDay, error)
	ListGameDays(filter model.ChaosGameDayFilter) ([]model.ChaosGameDay, int, error)
	UpdateGameDay(gd *model.ChaosGameDay) error
	DeleteGameDay(id string) error

	GetChaosAnalytics(workspaceID string) (*model.ChaosAnalytics, error)
}

type sqliteChaosRepository struct {
	db *sql.DB
}

// NewChaosRepository creates a new SQLite-backed ChaosRepository
func NewChaosRepository(db *sql.DB) ChaosRepository {
	return &sqliteChaosRepository{db: db}
}

func scanChaosExperiment(row interface{ Scan(...any) error }) (*model.ChaosExperiment, error) {
	var e model.ChaosExperiment
	var hyp, abortCond, findings, owner sql.NullString
	var started, completed sql.NullTime
	err := row.Scan(
		&e.ID, &e.WorkspaceID, &e.Name, &e.TargetService, &e.Environment,
		&e.FaultType, &e.BlastRadiusPct, &hyp, &abortCond, &e.DurationSeconds,
		&e.Status, &e.ResilienceScore, &findings, &owner, &started, &completed,
		&e.CreatedAt, &e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	e.SteadyStateHypothesis = hyp.String
	e.AbortCondition = abortCond.String
	e.Findings = findings.String
	e.Owner = owner.String
	if started.Valid {
		t := started.Time
		e.StartedAt = &t
	}
	if completed.Valid {
		t := completed.Time
		e.CompletedAt = &t
	}
	return &e, nil
}

func (r *sqliteChaosRepository) CreateExperiment(exp *model.ChaosExperiment) error {
	query := `
		INSERT INTO chaos_experiments (
			id, workspace_id, name, target_service, environment, fault_type, blast_radius_pct,
			steady_state_hypothesis, abort_condition, duration_seconds, status, resilience_score,
			findings, owner, started_at, completed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		exp.ID, exp.WorkspaceID, exp.Name, exp.TargetService, exp.Environment,
		exp.FaultType, exp.BlastRadiusPct, exp.SteadyStateHypothesis, exp.AbortCondition,
		exp.DurationSeconds, exp.Status, exp.ResilienceScore, exp.Findings, exp.Owner,
		exp.StartedAt, exp.CompletedAt, exp.CreatedAt, exp.UpdatedAt,
	)
	return err
}

func (r *sqliteChaosRepository) GetExperimentByID(id string) (*model.ChaosExperiment, error) {
	query := `
		SELECT id, workspace_id, name, target_service, environment, fault_type, blast_radius_pct,
		       steady_state_hypothesis, abort_condition, duration_seconds, status, resilience_score,
		       findings, owner, started_at, completed_at, created_at, updated_at
		FROM chaos_experiments WHERE id = ?
	`
	exp, err := scanChaosExperiment(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("chaos experiment not found: %s", id)
	}
	return exp, err
}

func (r *sqliteChaosRepository) ListExperiments(filter model.ChaosExperimentFilter) ([]model.ChaosExperiment, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.TargetService != "" {
		conds = append(conds, "target_service = ?")
		args = append(args, filter.TargetService)
	}
	if filter.Environment != "" {
		conds = append(conds, "environment = ?")
		args = append(args, filter.Environment)
	}
	if filter.FaultType != "" {
		conds = append(conds, "fault_type = ?")
		args = append(args, filter.FaultType)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM chaos_experiments "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, name, target_service, environment, fault_type, blast_radius_pct,
		       steady_state_hypothesis, abort_condition, duration_seconds, status, resilience_score,
		       findings, owner, started_at, completed_at, created_at, updated_at
		FROM chaos_experiments %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	exps := make([]model.ChaosExperiment, 0)
	for rows.Next() {
		e, err := scanChaosExperiment(rows)
		if err != nil {
			return nil, 0, err
		}
		exps = append(exps, *e)
	}
	return exps, total, rows.Err()
}

func (r *sqliteChaosRepository) UpdateExperiment(exp *model.ChaosExperiment) error {
	exp.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE chaos_experiments
		SET status = ?, resilience_score = ?, findings = ?, started_at = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		exp.Status, exp.ResilienceScore, exp.Findings, exp.StartedAt, exp.CompletedAt, exp.UpdatedAt, exp.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("chaos experiment not found: %s", exp.ID)
	}
	return nil
}

func (r *sqliteChaosRepository) DeleteExperiment(id string) error {
	res, err := r.db.Exec("DELETE FROM chaos_experiments WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("chaos experiment not found: %s", id)
	}
	return nil
}

func scanChaosGameDay(row interface{ Scan(...any) error }) (*model.ChaosGameDay, error) {
	var gd model.ChaosGameDay
	var lead, summary sql.NullString
	var completed sql.NullTime
	err := row.Scan(
		&gd.ID, &gd.WorkspaceID, &gd.Title, &gd.Scenario, &lead,
		&gd.ScheduledFor, &gd.Status, &gd.MTTRMinutes, &summary, &completed,
		&gd.CreatedAt, &gd.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	gd.Lead = lead.String
	gd.FindingsSummary = summary.String
	if completed.Valid {
		t := completed.Time
		gd.CompletedAt = &t
	}
	return &gd, nil
}

func (r *sqliteChaosRepository) CreateGameDay(gd *model.ChaosGameDay) error {
	query := `
		INSERT INTO chaos_gamedays (
			id, workspace_id, title, scenario, lead, scheduled_for, status,
			mttr_minutes, findings_summary, completed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		gd.ID, gd.WorkspaceID, gd.Title, gd.Scenario, gd.Lead, gd.ScheduledFor,
		gd.Status, gd.MTTRMinutes, gd.FindingsSummary, gd.CompletedAt, gd.CreatedAt, gd.UpdatedAt,
	)
	return err
}

func (r *sqliteChaosRepository) GetGameDayByID(id string) (*model.ChaosGameDay, error) {
	query := `
		SELECT id, workspace_id, title, scenario, lead, scheduled_for, status,
		       mttr_minutes, findings_summary, completed_at, created_at, updated_at
		FROM chaos_gamedays WHERE id = ?
	`
	gd, err := scanChaosGameDay(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("chaos gameday not found: %s", id)
	}
	return gd, err
}

func (r *sqliteChaosRepository) ListGameDays(filter model.ChaosGameDayFilter) ([]model.ChaosGameDay, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM chaos_gamedays "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, title, scenario, lead, scheduled_for, status,
		       mttr_minutes, findings_summary, completed_at, created_at, updated_at
		FROM chaos_gamedays %s
		ORDER BY scheduled_for DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	gds := make([]model.ChaosGameDay, 0)
	for rows.Next() {
		gd, err := scanChaosGameDay(rows)
		if err != nil {
			return nil, 0, err
		}
		gds = append(gds, *gd)
	}
	return gds, total, rows.Err()
}

func (r *sqliteChaosRepository) UpdateGameDay(gd *model.ChaosGameDay) error {
	gd.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE chaos_gamedays
		SET status = ?, mttr_minutes = ?, findings_summary = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		gd.Status, gd.MTTRMinutes, gd.FindingsSummary, gd.CompletedAt, gd.UpdatedAt, gd.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("chaos gameday not found: %s", gd.ID)
	}
	return nil
}

func (r *sqliteChaosRepository) DeleteGameDay(id string) error {
	res, err := r.db.Exec("DELETE FROM chaos_gamedays WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("chaos gameday not found: %s", id)
	}
	return nil
}

func (r *sqliteChaosRepository) GetChaosAnalytics(workspaceID string) (*model.ChaosAnalytics, error) {
	a := &model.ChaosAnalytics{
		WorkspaceID:        workspaceID,
		FaultTypeBreakdown: make(map[string]int),
		EvaluatedAt:        time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_experiments WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalExperiments)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_experiments WHERE workspace_id = ? AND status = 'passed'`, workspaceID).Scan(&a.PassedExperiments)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_experiments WHERE workspace_id = ? AND status = 'failed'`, workspaceID).Scan(&a.FailedExperiments)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_experiments WHERE workspace_id = ? AND status = 'aborted'`, workspaceID).Scan(&a.AbortedExperiments)

	completed := a.PassedExperiments + a.FailedExperiments + a.AbortedExperiments
	if completed > 0 {
		a.PassRatePct = (float64(a.PassedExperiments) / float64(completed)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_gamedays WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalGameDays)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM chaos_gamedays WHERE workspace_id = ? AND status = 'completed'`, workspaceID).Scan(&a.CompletedGameDays)

	var avgMTTR sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(mttr_minutes) FROM chaos_gamedays WHERE workspace_id = ? AND status = 'completed'`, workspaceID).Scan(&avgMTTR)
	if avgMTTR.Valid {
		a.AvgGameDayMTTRMinutes = avgMTTR.Float64
	}

	rows, err := r.db.Query(`SELECT fault_type, COUNT(*) FROM chaos_experiments WHERE workspace_id = ? GROUP BY fault_type`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var ft string
			var cnt int
			if scanErr := rows.Scan(&ft, &cnt); scanErr == nil {
				a.FaultTypeBreakdown[ft] = cnt
			}
		}
	}

	// ResilienceMaturityIndex (0-100): weighted blend of pass rate (70%) and GameDay execution bonus (30%)
	index := a.PassRatePct * 0.7
	if a.CompletedGameDays > 0 {
		gdBonus := 30.0
		if a.AvgGameDayMTTRMinutes > 60 {
			gdBonus -= 10.0
		}
		index += gdBonus
	}
	if index > 100 {
		index = 100
	}
	a.ResilienceMaturityIndex = index

	return a, nil
}
