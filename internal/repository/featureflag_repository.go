package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// FeatureFlagRepository defines persistence operations for feature flags, rules, evaluations, and experiments
type FeatureFlagRepository interface {
	CreateFlag(flag *model.FeatureFlag) error
	GetFlagByID(id string) (*model.FeatureFlag, error)
	ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error)
	UpdateFlag(flag *model.FeatureFlag) error
	DeleteFlag(id string) error

	CreateRule(rule *model.TargetingRule) error
	ListRulesByFlag(flagID string) ([]model.TargetingRule, error)
	DeleteRule(id string) error

	RecordEvaluation(eval *model.FlagEvaluation) error
	ListEvaluations(filter model.FlagEvaluationFilter) ([]model.FlagEvaluation, int, error)

	CreateExperiment(exp *model.FlagExperiment) error
	GetExperimentByID(id string) (*model.FlagExperiment, error)
	ListExperiments(filter model.FlagExperimentFilter) ([]model.FlagExperiment, int, error)
	UpdateExperiment(exp *model.FlagExperiment) error
	DeleteExperiment(id string) error

	GetFeatureFlagAnalytics(workspaceID string) (*model.FeatureFlagAnalytics, error)
}

type sqliteFeatureFlagRepository struct {
	db *sql.DB
}

// NewFeatureFlagRepository creates a new SQLite-backed FeatureFlagRepository
func NewFeatureFlagRepository(db *sql.DB) FeatureFlagRepository {
	return &sqliteFeatureFlagRepository{db: db}
}

func scanFeatureFlag(row interface{ Scan(...any) error }) (*model.FeatureFlag, error) {
	var f model.FeatureFlag
	var desc, owner, tags sql.NullString
	var enabledInt int
	err := row.Scan(
		&f.ID, &f.WorkspaceID, &f.Key, &f.Name, &desc,
		&f.FlagType, &f.DefaultValue, &enabledInt, &f.Environment,
		&f.RolloutPercentage, &owner, &tags, &f.Status,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	f.Description = desc.String
	f.Enabled = enabledInt != 0
	f.Owner = owner.String
	f.Tags = tags.String
	return &f, nil
}

func (r *sqliteFeatureFlagRepository) CreateFlag(flag *model.FeatureFlag) error {
	enabledInt := 0
	if flag.Enabled {
		enabledInt = 1
	}
	query := `
		INSERT INTO feature_flags (
			id, workspace_id, flag_key, name, description, flag_type, default_value,
			enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		flag.ID, flag.WorkspaceID, flag.Key, flag.Name, flag.Description,
		flag.FlagType, flag.DefaultValue, enabledInt, flag.Environment,
		flag.RolloutPercentage, flag.Owner, flag.Tags, flag.Status,
		flag.CreatedAt, flag.UpdatedAt,
	)
	return err
}

func (r *sqliteFeatureFlagRepository) GetFlagByID(id string) (*model.FeatureFlag, error) {
	query := `
		SELECT id, workspace_id, flag_key, name, description, flag_type, default_value,
		       enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		FROM feature_flags WHERE id = ?
	`
	flag, err := scanFeatureFlag(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("feature flag not found: %s", id)
	}
	return flag, err
}

func (r *sqliteFeatureFlagRepository) ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Environment != "" {
		conds = append(conds, "environment = ?")
		args = append(args, filter.Environment)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Enabled != nil {
		if *filter.Enabled {
			conds = append(conds, "enabled = 1")
		} else {
			conds = append(conds, "enabled = 0")
		}
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR flag_key LIKE ? OR description LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM feature_flags "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, flag_key, name, description, flag_type, default_value,
		       enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		FROM feature_flags %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	flags := make([]model.FeatureFlag, 0)
	for rows.Next() {
		f, err := scanFeatureFlag(rows)
		if err != nil {
			return nil, 0, err
		}
		flags = append(flags, *f)
	}
	return flags, total, rows.Err()
}

func (r *sqliteFeatureFlagRepository) UpdateFlag(flag *model.FeatureFlag) error {
	flag.UpdatedAt = time.Now().UTC()
	enabledInt := 0
	if flag.Enabled {
		enabledInt = 1
	}
	query := `
		UPDATE feature_flags
		SET name = ?, description = ?, default_value = ?, enabled = ?,
		    environment = ?, rollout_percentage = ?, owner = ?, tags = ?,
		    status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		flag.Name, flag.Description, flag.DefaultValue, enabledInt,
		flag.Environment, flag.RolloutPercentage, flag.Owner, flag.Tags,
		flag.Status, flag.UpdatedAt, flag.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("feature flag not found: %s", flag.ID)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) DeleteFlag(id string) error {
	res, err := r.db.Exec("DELETE FROM feature_flags WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("feature flag not found: %s", id)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) CreateRule(rule *model.TargetingRule) error {
	enabledInt := 0
	if rule.Enabled {
		enabledInt = 1
	}
	query := `
		INSERT INTO feature_flag_rules (
			id, workspace_id, flag_id, priority, attribute, operator,
			target_values, serve_value, rollout_percentage, enabled, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		rule.ID, rule.WorkspaceID, rule.FlagID, rule.Priority, rule.Attribute,
		rule.Operator, rule.TargetValues, rule.ServeValue, rule.RolloutPercentage,
		enabledInt, rule.CreatedAt, rule.UpdatedAt,
	)
	return err
}

func (r *sqliteFeatureFlagRepository) ListRulesByFlag(flagID string) ([]model.TargetingRule, error) {
	query := `
		SELECT id, workspace_id, flag_id, priority, attribute, operator,
		       target_values, serve_value, rollout_percentage, enabled, created_at, updated_at
		FROM feature_flag_rules
		WHERE flag_id = ?
		ORDER BY priority ASC, created_at ASC
	`
	rows, err := r.db.Query(query, flagID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	rules := make([]model.TargetingRule, 0)
	for rows.Next() {
		var rl model.TargetingRule
		var enabledInt int
		if err := rows.Scan(
			&rl.ID, &rl.WorkspaceID, &rl.FlagID, &rl.Priority, &rl.Attribute,
			&rl.Operator, &rl.TargetValues, &rl.ServeValue, &rl.RolloutPercentage,
			&enabledInt, &rl.CreatedAt, &rl.UpdatedAt,
		); err != nil {
			return nil, err
		}
		rl.Enabled = enabledInt != 0
		rules = append(rules, rl)
	}
	return rules, rows.Err()
}

func (r *sqliteFeatureFlagRepository) DeleteRule(id string) error {
	res, err := r.db.Exec("DELETE FROM feature_flag_rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("targeting rule not found: %s", id)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) RecordEvaluation(eval *model.FlagEvaluation) error {
	query := `
		INSERT INTO feature_flag_evaluations (
			id, workspace_id, flag_id, subject_key, environment,
			served_value, matched_rule_id, reason, evaluated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		eval.ID, eval.WorkspaceID, eval.FlagID, eval.SubjectKey,
		eval.Environment, eval.ServedValue, eval.MatchedRuleID, eval.Reason, eval.EvaluatedAt,
	)
	return err
}

func (r *sqliteFeatureFlagRepository) ListEvaluations(filter model.FlagEvaluationFilter) ([]model.FlagEvaluation, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.FlagID != "" {
		conds = append(conds, "flag_id = ?")
		args = append(args, filter.FlagID)
	}
	if filter.SubjectKey != "" {
		conds = append(conds, "subject_key = ?")
		args = append(args, filter.SubjectKey)
	}
	if filter.Reason != "" {
		conds = append(conds, "reason = ?")
		args = append(args, filter.Reason)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM feature_flag_evaluations "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, flag_id, subject_key, environment,
		       served_value, matched_rule_id, reason, evaluated_at
		FROM feature_flag_evaluations %s
		ORDER BY evaluated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	evals := make([]model.FlagEvaluation, 0)
	for rows.Next() {
		var ev model.FlagEvaluation
		var matchedRule sql.NullString
		if err := rows.Scan(
			&ev.ID, &ev.WorkspaceID, &ev.FlagID, &ev.SubjectKey,
			&ev.Environment, &ev.ServedValue, &matchedRule, &ev.Reason, &ev.EvaluatedAt,
		); err != nil {
			return nil, 0, err
		}
		ev.MatchedRuleID = matchedRule.String
		evals = append(evals, ev)
	}
	return evals, total, rows.Err()
}

func scanFlagExperiment(row interface{ Scan(...any) error }) (*model.FlagExperiment, error) {
	var exp model.FlagExperiment
	var hyp, winning sql.NullString
	var started, concluded sql.NullTime
	err := row.Scan(
		&exp.ID, &exp.WorkspaceID, &exp.FlagID, &exp.Name, &hyp,
		&exp.ControlVariant, &exp.TreatmentVariant, &exp.MetricName,
		&exp.SampleSize, &exp.Status, &winning, &exp.ConfidenceLevel,
		&started, &concluded, &exp.CreatedAt, &exp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	exp.Hypothesis = hyp.String
	exp.WinningVariant = winning.String
	if started.Valid {
		t := started.Time
		exp.StartedAt = &t
	}
	if concluded.Valid {
		t := concluded.Time
		exp.ConcludedAt = &t
	}
	return &exp, nil
}

func (r *sqliteFeatureFlagRepository) CreateExperiment(exp *model.FlagExperiment) error {
	query := `
		INSERT INTO feature_flag_experiments (
			id, workspace_id, flag_id, name, hypothesis, control_variant, treatment_variant,
			metric_name, sample_size, status, winning_variant, confidence_level,
			started_at, concluded_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		exp.ID, exp.WorkspaceID, exp.FlagID, exp.Name, exp.Hypothesis,
		exp.ControlVariant, exp.TreatmentVariant, exp.MetricName, exp.SampleSize,
		exp.Status, exp.WinningVariant, exp.ConfidenceLevel,
		exp.StartedAt, exp.ConcludedAt, exp.CreatedAt, exp.UpdatedAt,
	)
	return err
}

func (r *sqliteFeatureFlagRepository) GetExperimentByID(id string) (*model.FlagExperiment, error) {
	query := `
		SELECT id, workspace_id, flag_id, name, hypothesis, control_variant, treatment_variant,
		       metric_name, sample_size, status, winning_variant, confidence_level,
		       started_at, concluded_at, created_at, updated_at
		FROM feature_flag_experiments WHERE id = ?
	`
	exp, err := scanFlagExperiment(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("experiment not found: %s", id)
	}
	return exp, err
}

func (r *sqliteFeatureFlagRepository) ListExperiments(filter model.FlagExperimentFilter) ([]model.FlagExperiment, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.FlagID != "" {
		conds = append(conds, "flag_id = ?")
		args = append(args, filter.FlagID)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM feature_flag_experiments "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, flag_id, name, hypothesis, control_variant, treatment_variant,
		       metric_name, sample_size, status, winning_variant, confidence_level,
		       started_at, concluded_at, created_at, updated_at
		FROM feature_flag_experiments %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	exps := make([]model.FlagExperiment, 0)
	for rows.Next() {
		exp, err := scanFlagExperiment(rows)
		if err != nil {
			return nil, 0, err
		}
		exps = append(exps, *exp)
	}
	return exps, total, rows.Err()
}

func (r *sqliteFeatureFlagRepository) UpdateExperiment(exp *model.FlagExperiment) error {
	exp.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE feature_flag_experiments
		SET status = ?, winning_variant = ?, confidence_level = ?, sample_size = ?,
		    started_at = ?, concluded_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		exp.Status, exp.WinningVariant, exp.ConfidenceLevel, exp.SampleSize,
		exp.StartedAt, exp.ConcludedAt, exp.UpdatedAt, exp.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("experiment not found: %s", exp.ID)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) DeleteExperiment(id string) error {
	res, err := r.db.Exec("DELETE FROM feature_flag_experiments WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("experiment not found: %s", id)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) GetFeatureFlagAnalytics(workspaceID string) (*model.FeatureFlagAnalytics, error) {
	a := &model.FeatureFlagAnalytics{
		WorkspaceID:          workspaceID,
		EnvironmentBreakdown: make(map[string]int),
		EvaluatedAt:          time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flags WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalFlags)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flags WHERE workspace_id = ? AND enabled = 1`, workspaceID).Scan(&a.EnabledFlags)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flags WHERE workspace_id = ? AND status = 'stale'`, workspaceID).Scan(&a.StaleFlags)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flags WHERE workspace_id = ? AND status = 'archived'`, workspaceID).Scan(&a.ArchivedFlags)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flag_rules WHERE workspace_id = ? AND enabled = 1`, workspaceID).Scan(&a.ActiveTargetingRules)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flag_evaluations WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalEvaluations)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flag_experiments WHERE workspace_id = ? AND status = 'running'`, workspaceID).Scan(&a.RunningExperiments)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM feature_flag_experiments WHERE workspace_id = ? AND status = 'concluded'`, workspaceID).Scan(&a.ConcludedExperiments)

	rows, err := r.db.Query(`SELECT environment, COUNT(*) FROM feature_flags WHERE workspace_id = ? GROUP BY environment`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var env string
			var cnt int
			if scanErr := rows.Scan(&env, &cnt); scanErr == nil {
				a.EnvironmentBreakdown[env] = cnt
			}
		}
	}

	// Compute FlagHygieneScore (0-100): penalize stale flags, reward clean active/archived hygiene and experiments
	score := 100.0
	if a.TotalFlags > 0 {
		staleRatio := float64(a.StaleFlags) / float64(a.TotalFlags)
		score -= staleRatio * 50.0
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.FlagHygieneScore = score

	return a, nil
}
