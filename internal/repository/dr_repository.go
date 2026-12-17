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

	CreateBackup(b *model.DRBackupSnapshot) error
	GetBackupByID(id string) (*model.DRBackupSnapshot, error)
	ListBackups(filter model.DRBackupFilter) ([]model.DRBackupSnapshot, int, error)
	MarkBackupVerified(id string, at time.Time) error
	DeleteBackup(id string) error

	CreateDrill(d *model.DRFailoverDrill) error
	GetDrillByID(id string) (*model.DRFailoverDrill, error)
	ListDrills(filter model.DRDrillFilter) ([]model.DRFailoverDrill, int, error)
	UpdateDrill(d *model.DRFailoverDrill) error
	DeleteDrill(id string) error

	CreateReplicationAlert(a *model.DRReplicationAlert) error
	GetReplicationAlertByID(id string) (*model.DRReplicationAlert, error)
	ListReplicationAlerts(filter model.DRReplicationAlertFilter) ([]model.DRReplicationAlert, int, error)
	ResolveReplicationAlert(id string, resolution string, at time.Time) error
	DeleteReplicationAlert(id string) error

	GetDRAnalytics(workspaceID string) (*model.DRAnalytics, error)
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

func scanDRBackup(row interface{ Scan(...any) error }) (*model.DRBackupSnapshot, error) {
	var b model.DRBackupSnapshot
	var encInt, immInt int
	var verAt sql.NullTime
	err := row.Scan(
		&b.ID, &b.WorkspaceID, &b.PlanID, &b.StorageVault, &b.BackupType,
		&b.SizeGB, &encInt, &immInt, &b.ChecksumSHA256, &b.Status, &verAt, &b.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	b.Encrypted = encInt != 0
	b.Immutable = immInt != 0
	if verAt.Valid {
		t := verAt.Time
		b.VerifiedAt = &t
	}
	return &b, nil
}

func (r *sqliteDRRepository) CreateBackup(b *model.DRBackupSnapshot) error {
	encInt, immInt := 0, 0
	if b.Encrypted {
		encInt = 1
	}
	if b.Immutable {
		immInt = 1
	}
	query := `
		INSERT INTO dr_backups (
			id, workspace_id, plan_id, storage_vault, backup_type, size_gb,
			encrypted, immutable, checksum_sha256, status, verified_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		b.ID, b.WorkspaceID, b.PlanID, b.StorageVault, b.BackupType, b.SizeGB,
		encInt, immInt, b.ChecksumSHA256, b.Status, b.VerifiedAt, b.CreatedAt,
	)
	return err
}

func (r *sqliteDRRepository) GetBackupByID(id string) (*model.DRBackupSnapshot, error) {
	query := `
		SELECT id, workspace_id, plan_id, storage_vault, backup_type, size_gb,
		       encrypted, immutable, checksum_sha256, status, verified_at, created_at
		FROM dr_backups WHERE id = ?
	`
	b, err := scanDRBackup(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("backup snapshot not found: %s", id)
	}
	return b, err
}

func (r *sqliteDRRepository) ListBackups(filter model.DRBackupFilter) ([]model.DRBackupSnapshot, int, error) {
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
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM dr_backups "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, plan_id, storage_vault, backup_type, size_gb,
		       encrypted, immutable, checksum_sha256, status, verified_at, created_at
		FROM dr_backups %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.DRBackupSnapshot, 0)
	for rows.Next() {
		b, err := scanDRBackup(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *b)
	}
	return items, total, rows.Err()
}

func (r *sqliteDRRepository) MarkBackupVerified(id string, at time.Time) error {
	res, err := r.db.Exec(`UPDATE dr_backups SET status = 'verified', verified_at = ? WHERE id = ?`, at, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("backup snapshot not found: %s", id)
	}
	return nil
}

func (r *sqliteDRRepository) DeleteBackup(id string) error {
	res, err := r.db.Exec("DELETE FROM dr_backups WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("backup snapshot not found: %s", id)
	}
	return nil
}

func scanDRDrill(row interface{ Scan(...any) error }) (*model.DRFailoverDrill, error) {
	var d model.DRFailoverDrill
	var rpoMetInt, rtoMetInt int
	var findings sql.NullString
	var completed sql.NullTime
	err := row.Scan(
		&d.ID, &d.WorkspaceID, &d.PlanID, &d.DrillType, &d.AchievedRPOMinutes,
		&d.AchievedRTOMinutes, &rpoMetInt, &rtoMetInt, &d.Status, &findings,
		&d.StartedAt, &completed, &d.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	d.RPOMet = rpoMetInt != 0
	d.RTOMet = rtoMetInt != 0
	d.Findings = findings.String
	if completed.Valid {
		t := completed.Time
		d.CompletedAt = &t
	}
	return &d, nil
}

func (r *sqliteDRRepository) CreateDrill(d *model.DRFailoverDrill) error {
	rpoInt, rtoInt := 0, 0
	if d.RPOMet {
		rpoInt = 1
	}
	if d.RTOMet {
		rtoInt = 1
	}
	query := `
		INSERT INTO dr_drills (
			id, workspace_id, plan_id, drill_type, achieved_rpo_minutes, achieved_rto_minutes,
			rpo_met, rto_met, status, findings, started_at, completed_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		d.ID, d.WorkspaceID, d.PlanID, d.DrillType, d.AchievedRPOMinutes, d.AchievedRTOMinutes,
		rpoInt, rtoInt, d.Status, d.Findings, d.StartedAt, d.CompletedAt, d.CreatedAt,
	)
	return err
}

func (r *sqliteDRRepository) GetDrillByID(id string) (*model.DRFailoverDrill, error) {
	query := `
		SELECT id, workspace_id, plan_id, drill_type, achieved_rpo_minutes, achieved_rto_minutes,
		       rpo_met, rto_met, status, findings, started_at, completed_at, created_at
		FROM dr_drills WHERE id = ?
	`
	d, err := scanDRDrill(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("failover drill not found: %s", id)
	}
	return d, err
}

func (r *sqliteDRRepository) ListDrills(filter model.DRDrillFilter) ([]model.DRFailoverDrill, int, error) {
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
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM dr_drills "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, plan_id, drill_type, achieved_rpo_minutes, achieved_rto_minutes,
		       rpo_met, rto_met, status, findings, started_at, completed_at, created_at
		FROM dr_drills %s
		ORDER BY started_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	drills := make([]model.DRFailoverDrill, 0)
	for rows.Next() {
		d, err := scanDRDrill(rows)
		if err != nil {
			return nil, 0, err
		}
		drills = append(drills, *d)
	}
	return drills, total, rows.Err()
}

func (r *sqliteDRRepository) UpdateDrill(d *model.DRFailoverDrill) error {
	rpoInt, rtoInt := 0, 0
	if d.RPOMet {
		rpoInt = 1
	}
	if d.RTOMet {
		rtoInt = 1
	}
	query := `
		UPDATE dr_drills
		SET achieved_rpo_minutes = ?, achieved_rto_minutes = ?, rpo_met = ?, rto_met = ?,
		    status = ?, findings = ?, completed_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		d.AchievedRPOMinutes, d.AchievedRTOMinutes, rpoInt, rtoInt, d.Status, d.Findings, d.CompletedAt, d.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("failover drill not found: %s", d.ID)
	}
	return nil
}

func (r *sqliteDRRepository) DeleteDrill(id string) error {
	res, err := r.db.Exec("DELETE FROM dr_drills WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("failover drill not found: %s", id)
	}
	return nil
}

func scanDRReplicationAlert(row interface{ Scan(...any) error }) (*model.DRReplicationAlert, error) {
	var a model.DRReplicationAlert
	var res sql.NullString
	var resolved sql.NullTime
	err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.PlanID, &a.LagSeconds, &a.ThresholdSeconds,
		&a.Severity, &a.Status, &res, &a.DetectedAt, &resolved,
	)
	if err != nil {
		return nil, err
	}
	a.Resolution = res.String
	if resolved.Valid {
		t := resolved.Time
		a.ResolvedAt = &t
	}
	return &a, nil
}

func (r *sqliteDRRepository) CreateReplicationAlert(a *model.DRReplicationAlert) error {
	query := `
		INSERT INTO dr_replication_alerts (
			id, workspace_id, plan_id, lag_seconds, threshold_seconds,
			severity, status, resolution, detected_at, resolved_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		a.ID, a.WorkspaceID, a.PlanID, a.LagSeconds, a.ThresholdSeconds,
		a.Severity, a.Status, a.Resolution, a.DetectedAt, a.ResolvedAt,
	)
	return err
}

func (r *sqliteDRRepository) GetReplicationAlertByID(id string) (*model.DRReplicationAlert, error) {
	query := `
		SELECT id, workspace_id, plan_id, lag_seconds, threshold_seconds,
		       severity, status, resolution, detected_at, resolved_at
		FROM dr_replication_alerts WHERE id = ?
	`
	a, err := scanDRReplicationAlert(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("replication alert not found: %s", id)
	}
	return a, err
}

func (r *sqliteDRRepository) ListReplicationAlerts(filter model.DRReplicationAlertFilter) ([]model.DRReplicationAlert, int, error) {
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
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM dr_replication_alerts "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, plan_id, lag_seconds, threshold_seconds,
		       severity, status, resolution, detected_at, resolved_at
		FROM dr_replication_alerts %s
		ORDER BY detected_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	alerts := make([]model.DRReplicationAlert, 0)
	for rows.Next() {
		a, err := scanDRReplicationAlert(rows)
		if err != nil {
			return nil, 0, err
		}
		alerts = append(alerts, *a)
	}
	return alerts, total, rows.Err()
}

func (r *sqliteDRRepository) ResolveReplicationAlert(id string, resolution string, at time.Time) error {
	res, err := r.db.Exec(
		`UPDATE dr_replication_alerts SET status = 'resolved', resolution = ?, resolved_at = ? WHERE id = ?`,
		resolution, at, id,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("replication alert not found: %s", id)
	}
	return nil
}

func (r *sqliteDRRepository) DeleteReplicationAlert(id string) error {
	res, err := r.db.Exec("DELETE FROM dr_replication_alerts WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("replication alert not found: %s", id)
	}
	return nil
}

func (r *sqliteDRRepository) GetDRAnalytics(workspaceID string) (*model.DRAnalytics, error) {
	a := &model.DRAnalytics{
		WorkspaceID:              workspaceID,
		ReplicationModeBreakdown: make(map[string]int),
		EvaluatedAt:              time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_failover_plans WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPlans)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_failover_plans WHERE workspace_id = ? AND status = 'ready'`, workspaceID).Scan(&a.ReadyPlans)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_failover_plans WHERE workspace_id = ? AND status = 'degraded'`, workspaceID).Scan(&a.DegradedPlans)

	var avgRPO, avgRTO sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(rpo_minutes), AVG(rto_minutes) FROM dr_failover_plans WHERE workspace_id = ?`, workspaceID).Scan(&avgRPO, &avgRTO)
	if avgRPO.Valid {
		a.AvgTargetRPOMinutes = avgRPO.Float64
	}
	if avgRTO.Valid {
		a.AvgTargetRTOMinutes = avgRTO.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_backups WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalBackups)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_backups WHERE workspace_id = ? AND status = 'verified'`, workspaceID).Scan(&a.VerifiedBackups)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_backups WHERE workspace_id = ? AND immutable = 1`, workspaceID).Scan(&a.ImmutableBackups)

	var sumGB sql.NullFloat64
	_ = r.db.QueryRow(`SELECT SUM(size_gb) FROM dr_backups WHERE workspace_id = ?`, workspaceID).Scan(&sumGB)
	if sumGB.Valid {
		a.TotalBackupGB = sumGB.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_drills WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalDrills)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_drills WHERE workspace_id = ? AND status = 'passed'`, workspaceID).Scan(&a.PassedDrills)
	if a.TotalDrills > 0 {
		a.DrillPassRatePct = (float64(a.PassedDrills) / float64(a.TotalDrills)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM dr_replication_alerts WHERE workspace_id = ? AND status = 'open'`, workspaceID).Scan(&a.OpenReplicationAlerts)

	rows, err := r.db.Query(`SELECT replication_mode, COUNT(*) FROM dr_failover_plans WHERE workspace_id = ? GROUP BY replication_mode`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if scanErr := rows.Scan(&k, &v); scanErr == nil {
				a.ReplicationModeBreakdown[k] = v
			}
		}
	}

	// Composite DRReadinessIndex (0-100): ready plans ratio (40%) + verified backup ratio (30%) + drill pass rate (30%) - alert penalty
	readyRatio := 100.0
	if a.TotalPlans > 0 {
		readyRatio = (float64(a.ReadyPlans) / float64(a.TotalPlans)) * 100.0
	}
	backupRatio := 100.0
	if a.TotalBackups > 0 {
		backupRatio = (float64(a.VerifiedBackups) / float64(a.TotalBackups)) * 100.0
	}
	drillScore := a.DrillPassRatePct
	if a.TotalDrills == 0 {
		drillScore = 100.0
	}
	idx := (readyRatio * 0.4) + (backupRatio * 0.3) + (drillScore * 0.3) - float64(a.OpenReplicationAlerts)*10.0
	if idx < 0 {
		idx = 0
	}
	if idx > 100 {
		idx = 100
	}
	a.DRReadinessIndex = idx

	return a, nil
}
