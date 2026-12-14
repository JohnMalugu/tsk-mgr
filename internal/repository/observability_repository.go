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

	CreatePipeline(p *model.TelemetryPipeline) error
	GetPipelineByID(id string) (*model.TelemetryPipeline, error)
	ListPipelines(filter model.TelemetryPipelineFilter) ([]model.TelemetryPipeline, int, error)
	UpdatePipeline(p *model.TelemetryPipeline) error
	DeletePipeline(id string) error

	CreateAlertRule(rule *model.ObservabilityAlertRule) error
	GetAlertRuleByID(id string) (*model.ObservabilityAlertRule, error)
	ListAlertRules(filter model.ObsAlertRuleFilter) ([]model.ObservabilityAlertRule, int, error)
	RecordAlertFired(id string, at time.Time) error
	DeleteAlertRule(id string) error

	CreateProbe(probe *model.SyntheticProbe) error
	GetProbeByID(id string) (*model.SyntheticProbe, error)
	ListProbes(filter model.SyntheticProbeFilter) ([]model.SyntheticProbe, int, error)
	UpdateProbe(probe *model.SyntheticProbe) error
	DeleteProbe(id string) error

	CreateAnomaly(anom *model.TraceAnomaly) error
	GetAnomalyByID(id string) (*model.TraceAnomaly, error)
	ListAnomalies(filter model.TraceAnomalyFilter) ([]model.TraceAnomaly, int, error)
	UpdateAnomaly(anom *model.TraceAnomaly) error
	DeleteAnomaly(id string) error

	GetObservabilityAnalytics(workspaceID string) (*model.ObservabilityAnalytics, error)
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

func scanTelemetryPipeline(row interface{ Scan(...any) error }) (*model.TelemetryPipeline, error) {
	var p model.TelemetryPipeline
	var owner sql.NullString
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &p.SignalType, &p.Source, &p.Destination,
		&p.SamplingRatePct, &p.RetentionDays, &p.IngestGBPerDay, &p.Status, &owner,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	p.Owner = owner.String
	return &p, nil
}

func (r *sqliteObservabilityRepository) CreatePipeline(p *model.TelemetryPipeline) error {
	query := `
		INSERT INTO obs_pipelines (
			id, workspace_id, code, name, signal_type, source, destination,
			sampling_rate_pct, retention_days, ingest_gb_per_day, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.SignalType, p.Source, p.Destination,
		p.SamplingRatePct, p.RetentionDays, p.IngestGBPerDay, p.Status, p.Owner, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *sqliteObservabilityRepository) GetPipelineByID(id string) (*model.TelemetryPipeline, error) {
	query := `
		SELECT id, workspace_id, code, name, signal_type, source, destination,
		       sampling_rate_pct, retention_days, ingest_gb_per_day, status, owner, created_at, updated_at
		FROM obs_pipelines WHERE id = ?
	`
	p, err := scanTelemetryPipeline(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("telemetry pipeline not found: %s", id)
	}
	return p, err
}

func (r *sqliteObservabilityRepository) ListPipelines(filter model.TelemetryPipelineFilter) ([]model.TelemetryPipeline, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SignalType != "" {
		conds = append(conds, "signal_type = ?")
		args = append(args, filter.SignalType)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM obs_pipelines "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, signal_type, source, destination,
		       sampling_rate_pct, retention_days, ingest_gb_per_day, status, owner, created_at, updated_at
		FROM obs_pipelines %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.TelemetryPipeline, 0)
	for rows.Next() {
		p, err := scanTelemetryPipeline(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *p)
	}
	return items, total, rows.Err()
}

func (r *sqliteObservabilityRepository) UpdatePipeline(p *model.TelemetryPipeline) error {
	p.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE obs_pipelines
		SET sampling_rate_pct = ?, retention_days = ?, ingest_gb_per_day = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, p.SamplingRatePct, p.RetentionDays, p.IngestGBPerDay, p.Status, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("telemetry pipeline not found: %s", p.ID)
	}
	return nil
}

func (r *sqliteObservabilityRepository) DeletePipeline(id string) error {
	res, err := r.db.Exec("DELETE FROM obs_pipelines WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("telemetry pipeline not found: %s", id)
	}
	return nil
}

func scanObsAlertRule(row interface{ Scan(...any) error }) (*model.ObservabilityAlertRule, error) {
	var ar model.ObservabilityAlertRule
	var sloID, channel sql.NullString
	var enabledInt int
	var lastFired sql.NullTime
	err := row.Scan(
		&ar.ID, &ar.WorkspaceID, &sloID, &ar.Name, &ar.Severity, &ar.ConditionExpr,
		&ar.ForDurationSeconds, &ar.BurnRateThreshold, &channel, &enabledInt,
		&ar.FiringCount, &lastFired, &ar.CreatedAt, &ar.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	ar.SLOID = sloID.String
	ar.RoutingChannel = channel.String
	ar.Enabled = enabledInt != 0
	if lastFired.Valid {
		t := lastFired.Time
		ar.LastFiredAt = &t
	}
	return &ar, nil
}

func (r *sqliteObservabilityRepository) CreateAlertRule(rule *model.ObservabilityAlertRule) error {
	enInt := 0
	if rule.Enabled {
		enInt = 1
	}
	query := `
		INSERT INTO obs_alert_rules (
			id, workspace_id, slo_id, name, severity, condition_expr, for_duration_seconds,
			burn_rate_threshold, routing_channel, enabled, firing_count, last_fired_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		rule.ID, rule.WorkspaceID, rule.SLOID, rule.Name, rule.Severity, rule.ConditionExpr,
		rule.ForDurationSeconds, rule.BurnRateThreshold, rule.RoutingChannel, enInt,
		rule.FiringCount, rule.LastFiredAt, rule.CreatedAt, rule.UpdatedAt,
	)
	return err
}

func (r *sqliteObservabilityRepository) GetAlertRuleByID(id string) (*model.ObservabilityAlertRule, error) {
	query := `
		SELECT id, workspace_id, slo_id, name, severity, condition_expr, for_duration_seconds,
		       burn_rate_threshold, routing_channel, enabled, firing_count, last_fired_at, created_at, updated_at
		FROM obs_alert_rules WHERE id = ?
	`
	ar, err := scanObsAlertRule(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("alert rule not found: %s", id)
	}
	return ar, err
}

func (r *sqliteObservabilityRepository) ListAlertRules(filter model.ObsAlertRuleFilter) ([]model.ObservabilityAlertRule, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SLOID != "" {
		conds = append(conds, "slo_id = ?")
		args = append(args, filter.SLOID)
	}
	if filter.Severity != "" {
		conds = append(conds, "severity = ?")
		args = append(args, filter.Severity)
	}
	if filter.Enabled != nil {
		if *filter.Enabled {
			conds = append(conds, "enabled = 1")
		} else {
			conds = append(conds, "enabled = 0")
		}
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM obs_alert_rules "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, slo_id, name, severity, condition_expr, for_duration_seconds,
		       burn_rate_threshold, routing_channel, enabled, firing_count, last_fired_at, created_at, updated_at
		FROM obs_alert_rules %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	rules := make([]model.ObservabilityAlertRule, 0)
	for rows.Next() {
		ar, err := scanObsAlertRule(rows)
		if err != nil {
			return nil, 0, err
		}
		rules = append(rules, *ar)
	}
	return rules, total, rows.Err()
}

func (r *sqliteObservabilityRepository) RecordAlertFired(id string, at time.Time) error {
	res, err := r.db.Exec(
		`UPDATE obs_alert_rules SET firing_count = firing_count + 1, last_fired_at = ?, updated_at = ? WHERE id = ?`,
		at, at, id,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("alert rule not found: %s", id)
	}
	return nil
}


func (r *sqliteObservabilityRepository) DeleteAlertRule(id string) error {
	res, err := r.db.Exec("DELETE FROM obs_alert_rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("alert rule not found: %s", id)
	}
	return nil
}

func scanSyntheticProbe(row interface{ Scan(...any) error }) (*model.SyntheticProbe, error) {
	var sp model.SyntheticProbe
	var lastChecked sql.NullTime
	err := row.Scan(
		&sp.ID, &sp.WorkspaceID, &sp.Name, &sp.ProbeType, &sp.TargetURL, &sp.Regions,
		&sp.IntervalSeconds, &sp.TimeoutMS, &sp.UptimePct, &sp.LastLatencyMS,
		&sp.Status, &lastChecked, &sp.CreatedAt, &sp.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if lastChecked.Valid {
		t := lastChecked.Time
		sp.LastCheckedAt = &t
	}
	return &sp, nil
}

func (r *sqliteObservabilityRepository) CreateProbe(probe *model.SyntheticProbe) error {
	query := `
		INSERT INTO obs_synthetic_probes (
			id, workspace_id, name, probe_type, target_url, regions, interval_seconds,
			timeout_ms, uptime_pct, last_latency_ms, status, last_checked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		probe.ID, probe.WorkspaceID, probe.Name, probe.ProbeType, probe.TargetURL, probe.Regions,
		probe.IntervalSeconds, probe.TimeoutMS, probe.UptimePct, probe.LastLatencyMS,
		probe.Status, probe.LastCheckedAt, probe.CreatedAt, probe.UpdatedAt,
	)
	return err
}

func (r *sqliteObservabilityRepository) GetProbeByID(id string) (*model.SyntheticProbe, error) {
	query := `
		SELECT id, workspace_id, name, probe_type, target_url, regions, interval_seconds,
		       timeout_ms, uptime_pct, last_latency_ms, status, last_checked_at, created_at, updated_at
		FROM obs_synthetic_probes WHERE id = ?
	`
	sp, err := scanSyntheticProbe(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("synthetic probe not found: %s", id)
	}
	return sp, err
}

func (r *sqliteObservabilityRepository) ListProbes(filter model.SyntheticProbeFilter) ([]model.SyntheticProbe, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProbeType != "" {
		conds = append(conds, "probe_type = ?")
		args = append(args, filter.ProbeType)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM obs_synthetic_probes "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, name, probe_type, target_url, regions, interval_seconds,
		       timeout_ms, uptime_pct, last_latency_ms, status, last_checked_at, created_at, updated_at
		FROM obs_synthetic_probes %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	probes := make([]model.SyntheticProbe, 0)
	for rows.Next() {
		sp, err := scanSyntheticProbe(rows)
		if err != nil {
			return nil, 0, err
		}
		probes = append(probes, *sp)
	}
	return probes, total, rows.Err()
}

func (r *sqliteObservabilityRepository) UpdateProbe(probe *model.SyntheticProbe) error {
	probe.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE obs_synthetic_probes
		SET uptime_pct = ?, last_latency_ms = ?, status = ?, last_checked_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, probe.UptimePct, probe.LastLatencyMS, probe.Status, probe.LastCheckedAt, probe.UpdatedAt, probe.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("synthetic probe not found: %s", probe.ID)
	}
	return nil
}

func (r *sqliteObservabilityRepository) DeleteProbe(id string) error {
	res, err := r.db.Exec("DELETE FROM obs_synthetic_probes WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("synthetic probe not found: %s", id)
	}
	return nil
}

func scanTraceAnomaly(row interface{ Scan(...any) error }) (*model.TraceAnomaly, error) {
	var ta model.TraceAnomaly
	var traceID, resolution sql.NullString
	var resolved sql.NullTime
	err := row.Scan(
		&ta.ID, &ta.WorkspaceID, &ta.ServiceName, &ta.OperationName, &ta.AnomalyType,
		&ta.P99MS, &ta.BaselineP99MS, &traceID, &ta.Status, &resolution,
		&ta.DetectedAt, &resolved, &ta.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	ta.TraceID = traceID.String
	ta.Resolution = resolution.String
	if resolved.Valid {
		t := resolved.Time
		ta.ResolvedAt = &t
	}
	return &ta, nil
}

func (r *sqliteObservabilityRepository) CreateAnomaly(anom *model.TraceAnomaly) error {
	query := `
		INSERT INTO obs_trace_anomalies (
			id, workspace_id, service_name, operation_name, anomaly_type,
			p99_ms, baseline_p99_ms, trace_id, status, resolution, detected_at, resolved_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		anom.ID, anom.WorkspaceID, anom.ServiceName, anom.OperationName, anom.AnomalyType,
		anom.P99MS, anom.BaselineP99MS, anom.TraceID, anom.Status, anom.Resolution,
		anom.DetectedAt, anom.ResolvedAt, anom.UpdatedAt,
	)
	return err
}

func (r *sqliteObservabilityRepository) GetAnomalyByID(id string) (*model.TraceAnomaly, error) {
	query := `
		SELECT id, workspace_id, service_name, operation_name, anomaly_type,
		       p99_ms, baseline_p99_ms, trace_id, status, resolution, detected_at, resolved_at, updated_at
		FROM obs_trace_anomalies WHERE id = ?
	`
	ta, err := scanTraceAnomaly(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("trace anomaly not found: %s", id)
	}
	return ta, err
}

func (r *sqliteObservabilityRepository) ListAnomalies(filter model.TraceAnomalyFilter) ([]model.TraceAnomaly, int, error) {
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
	if filter.AnomalyType != "" {
		conds = append(conds, "anomaly_type = ?")
		args = append(args, filter.AnomalyType)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM obs_trace_anomalies "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, service_name, operation_name, anomaly_type,
		       p99_ms, baseline_p99_ms, trace_id, status, resolution, detected_at, resolved_at, updated_at
		FROM obs_trace_anomalies %s
		ORDER BY detected_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	anomalies := make([]model.TraceAnomaly, 0)
	for rows.Next() {
		ta, err := scanTraceAnomaly(rows)
		if err != nil {
			return nil, 0, err
		}
		anomalies = append(anomalies, *ta)
	}
	return anomalies, total, rows.Err()
}

func (r *sqliteObservabilityRepository) UpdateAnomaly(anom *model.TraceAnomaly) error {
	anom.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE obs_trace_anomalies
		SET status = ?, resolution = ?, resolved_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, anom.Status, anom.Resolution, anom.ResolvedAt, anom.UpdatedAt, anom.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("trace anomaly not found: %s", anom.ID)
	}
	return nil
}

func (r *sqliteObservabilityRepository) DeleteAnomaly(id string) error {
	res, err := r.db.Exec("DELETE FROM obs_trace_anomalies WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("trace anomaly not found: %s", id)
	}
	return nil
}

func (r *sqliteObservabilityRepository) getSignalBreakdown(workspaceID string) map[string]int {
	breakdown := make(map[string]int)
	rows, err := r.db.Query(`SELECT signal_type, COUNT(*) FROM obs_pipelines WHERE workspace_id = ? GROUP BY signal_type`, workspaceID)
	if err != nil {
		return breakdown
	}
	defer rows.Close()
	for rows.Next() {
		var sig string
		var cnt int
		if scanErr := rows.Scan(&sig, &cnt); scanErr == nil {
			breakdown[sig] = cnt
		}
	}
	return breakdown
}

func (r *sqliteObservabilityRepository) getAnomalyTypeBreakdown(workspaceID string) map[string]int {
	breakdown := make(map[string]int)
	rows, err := r.db.Query(`SELECT anomaly_type, COUNT(*) FROM obs_trace_anomalies WHERE workspace_id = ? GROUP BY anomaly_type`, workspaceID)
	if err != nil {
		return breakdown
	}
	defer rows.Close()
	for rows.Next() {
		var at string
		var cnt int
		if scanErr := rows.Scan(&at, &cnt); scanErr == nil {
			breakdown[at] = cnt
		}
	}
	return breakdown
}

func (r *sqliteObservabilityRepository) GetObservabilityAnalytics(workspaceID string) (*model.ObservabilityAnalytics, error) {
	a := &model.ObservabilityAnalytics{
		WorkspaceID:          workspaceID,
		SignalBreakdown:      r.getSignalBreakdown(workspaceID),
		AnomalyTypeBreakdown: r.getAnomalyTypeBreakdown(workspaceID),
		EvaluatedAt:          time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_slos WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSLOs)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_slos WHERE workspace_id = ? AND status = 'healthy'`, workspaceID).Scan(&a.HealthySLOs)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_slos WHERE workspace_id = ? AND status = 'breached'`, workspaceID).Scan(&a.BreachedSLOs)

	var avgBudget sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(error_budget_remaining_pct) FROM obs_slos WHERE workspace_id = ?`, workspaceID).Scan(&avgBudget)
	if avgBudget.Valid {
		a.AvgErrorBudgetRemainPct = avgBudget.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_pipelines WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActivePipelines)
	var sumIngest sql.NullFloat64
	_ = r.db.QueryRow(`SELECT SUM(ingest_gb_per_day) FROM obs_pipelines WHERE workspace_id = ?`, workspaceID).Scan(&sumIngest)
	if sumIngest.Valid {
		a.TotalIngestGBPerDay = sumIngest.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_alert_rules WHERE workspace_id = ? AND enabled = 1`, workspaceID).Scan(&a.EnabledAlertRules)
	var sumFirings sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(firing_count) FROM obs_alert_rules WHERE workspace_id = ?`, workspaceID).Scan(&sumFirings)
	if sumFirings.Valid {
		a.TotalAlertFirings = int(sumFirings.Int64)
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_synthetic_probes WHERE workspace_id = ? AND status = 'passing'`, workspaceID).Scan(&a.PassingSyntheticProbes)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_synthetic_probes WHERE workspace_id = ? AND status = 'failing'`, workspaceID).Scan(&a.FailingSyntheticProbes)
	var avgUptime sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(uptime_pct) FROM obs_synthetic_probes WHERE workspace_id = ?`, workspaceID).Scan(&avgUptime)
	if avgUptime.Valid {
		a.AvgSyntheticUptimePct = avgUptime.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_trace_anomalies WHERE workspace_id = ? AND status != 'resolved'`, workspaceID).Scan(&a.OpenTraceAnomalies)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM obs_trace_anomalies WHERE workspace_id = ? AND status = 'resolved'`, workspaceID).Scan(&a.ResolvedTraceAnomalies)

	// Composite ObservabilityHealthIndex (0-100)
	score := 100.0
	score -= float64(a.BreachedSLOs) * 15.0
	score -= float64(a.FailingSyntheticProbes) * 10.0
	score -= float64(a.OpenTraceAnomalies) * 5.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.ObservabilityHealthIndex = score

	return a, nil
}
