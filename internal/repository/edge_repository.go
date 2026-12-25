package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// EdgeRepository defines persistence operations for Edge CDN distributions, cache rules, WAF policies, geo rules, and purge jobs
type EdgeRepository interface {
	CreateDistribution(d *model.EdgeDistribution) error
	GetDistributionByID(id string) (*model.EdgeDistribution, error)
	ListDistributions(filter model.EdgeDistFilter) ([]model.EdgeDistribution, int, error)
	UpdateDistribution(d *model.EdgeDistribution) error
	DeleteDistribution(id string) error

	CreateCacheRule(rule *model.EdgeCacheRule) error
	ListCacheRulesByDist(distID string) ([]model.EdgeCacheRule, error)
	DeleteCacheRule(id string) error

	CreateWAFPolicy(p *model.EdgeWAFPolicy) error
	GetWAFPolicyByID(id string) (*model.EdgeWAFPolicy, error)
	ListWAFPolicies(workspaceID, distID string) ([]model.EdgeWAFPolicy, error)
	IncrementWAFBlocks(id string, delta int64) error
	DeleteWAFPolicy(id string) error

	CreateGeoRule(g *model.EdgeGeoRule) error
	ListGeoRulesByDist(distID string) ([]model.EdgeGeoRule, error)
	DeleteGeoRule(id string) error

	CreatePurgeJob(j *model.EdgePurgeJob) error
	GetPurgeJobByID(id string) (*model.EdgePurgeJob, error)
	ListPurgeJobs(filter model.EdgePurgeFilter) ([]model.EdgePurgeJob, int, error)
	CompletePurgeJob(id string, status model.EdgePurgeStatus, pops int, at time.Time) error
	DeletePurgeJob(id string) error

	GetEdgeAnalytics(workspaceID string) (*model.EdgeAnalytics, error)
}

type sqliteEdgeRepository struct {
	db *sql.DB
}

// NewEdgeRepository creates a new SQLite-backed EdgeRepository
func NewEdgeRepository(db *sql.DB) EdgeRepository {
	return &sqliteEdgeRepository{db: db}
}

func scanEdgeDistribution(row interface{ Scan(...any) error }) (*model.EdgeDistribution, error) {
	var d model.EdgeDistribution
	var owner sql.NullString
	err := row.Scan(
		&d.ID, &d.WorkspaceID, &d.Code, &d.Domain, &d.OriginURL,
		&d.MinTLS, &d.HTTP3Enabled, &d.CacheHitRatio, &d.Status,
		&owner, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		d.Owner = owner.String
	}
	return &d, nil
}

func (r *sqliteEdgeRepository) CreateDistribution(d *model.EdgeDistribution) error {
	_, err := r.db.Exec(`
		INSERT INTO edge_distributions (
			id, workspace_id, code, domain, origin_url, min_tls, http3_enabled,
			cache_hit_ratio, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.WorkspaceID, d.Code, d.Domain, d.OriginURL, d.MinTLS, d.HTTP3Enabled,
		d.CacheHitRatio, d.Status, d.Owner, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *sqliteEdgeRepository) GetDistributionByID(id string) (*model.EdgeDistribution, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, domain, origin_url, min_tls, http3_enabled,
		       cache_hit_ratio, status, owner, created_at, updated_at
		FROM edge_distributions WHERE id = ?`, id)
	d, err := scanEdgeDistribution(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("edge distribution not found: %s", id)
		}
		return nil, err
	}
	return d, nil
}

func (r *sqliteEdgeRepository) ListDistributions(filter model.EdgeDistFilter) ([]model.EdgeDistribution, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(domain LIKE ? OR code LIKE ? OR origin_url LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM edge_distributions "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, domain, origin_url, min_tls, http3_enabled,
		       cache_hit_ratio, status, owner, created_at, updated_at
		FROM edge_distributions %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.EdgeDistribution, 0)
	for rows.Next() {
		d, err := scanEdgeDistribution(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *d)
	}
	return items, total, rows.Err()
}

func (r *sqliteEdgeRepository) UpdateDistribution(d *model.EdgeDistribution) error {
	d.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE edge_distributions
		SET min_tls = ?, http3_enabled = ?, cache_hit_ratio = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		d.MinTLS, d.HTTP3Enabled, d.CacheHitRatio, d.Status, d.UpdatedAt, d.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("edge distribution not found: %s", d.ID)
	}
	return nil
}

func (r *sqliteEdgeRepository) DeleteDistribution(id string) error {
	res, err := r.db.Exec("DELETE FROM edge_distributions WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("edge distribution not found: %s", id)
	}
	return nil
}

func (r *sqliteEdgeRepository) CreateCacheRule(rule *model.EdgeCacheRule) error {
	_, err := r.db.Exec(`
		INSERT INTO edge_cache_rules (
			id, workspace_id, distribution_id, path_pattern, ttl_seconds,
			stale_while_revalidate_sec, brotli_enabled, bypass_on_cookie, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rule.ID, rule.WorkspaceID, rule.DistributionID, rule.PathPattern, rule.TTLSeconds,
		rule.StaleWhileReval, rule.BrotliEnabled, rule.BypassOnCookie, rule.CreatedAt,
	)
	return err
}

func (r *sqliteEdgeRepository) ListCacheRulesByDist(distID string) ([]model.EdgeCacheRule, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, distribution_id, path_pattern, ttl_seconds,
		       stale_while_revalidate_sec, brotli_enabled, bypass_on_cookie, created_at
		FROM edge_cache_rules WHERE distribution_id = ? ORDER BY created_at DESC`, distID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.EdgeCacheRule, 0)
	for rows.Next() {
		var rule model.EdgeCacheRule
		if err := rows.Scan(
			&rule.ID, &rule.WorkspaceID, &rule.DistributionID, &rule.PathPattern, &rule.TTLSeconds,
			&rule.StaleWhileReval, &rule.BrotliEnabled, &rule.BypassOnCookie, &rule.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, rule)
	}
	return items, rows.Err()
}

func (r *sqliteEdgeRepository) DeleteCacheRule(id string) error {
	res, err := r.db.Exec("DELETE FROM edge_cache_rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("edge cache rule not found: %s", id)
	}
	return nil
}

func scanEdgeWAFPolicy(row interface{ Scan(...any) error }) (*model.EdgeWAFPolicy, error) {
	var p model.EdgeWAFPolicy
	err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.DistributionID, &p.Name, &p.RuleExpr,
		&p.Action, &p.Priority, &p.Enabled, &p.BlockedCount, &p.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *sqliteEdgeRepository) CreateWAFPolicy(p *model.EdgeWAFPolicy) error {
	_, err := r.db.Exec(`
		INSERT INTO edge_waf_policies (
			id, workspace_id, distribution_id, name, rule_expr, action,
			priority, enabled, blocked_count, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.WorkspaceID, p.DistributionID, p.Name, p.RuleExpr, p.Action,
		p.Priority, p.Enabled, p.BlockedCount, p.CreatedAt,
	)
	return err
}

func (r *sqliteEdgeRepository) GetWAFPolicyByID(id string) (*model.EdgeWAFPolicy, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, distribution_id, name, rule_expr, action,
		       priority, enabled, blocked_count, created_at
		FROM edge_waf_policies WHERE id = ?`, id)
	p, err := scanEdgeWAFPolicy(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("WAF policy not found: %s", id)
		}
		return nil, err
	}
	return p, nil
}

func (r *sqliteEdgeRepository) ListWAFPolicies(workspaceID, distID string) ([]model.EdgeWAFPolicy, error) {
	conds := []string{"1=1"}
	args := []any{}
	if workspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, workspaceID)
	}
	if distID != "" {
		conds = append(conds, "distribution_id = ?")
		args = append(args, distID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT id, workspace_id, distribution_id, name, rule_expr, action,
		       priority, enabled, blocked_count, created_at
		FROM edge_waf_policies %s ORDER BY priority ASC`, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.EdgeWAFPolicy, 0)
	for rows.Next() {
		p, err := scanEdgeWAFPolicy(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *p)
	}
	return items, rows.Err()
}

func (r *sqliteEdgeRepository) IncrementWAFBlocks(id string, delta int64) error {
	res, err := r.db.Exec(`UPDATE edge_waf_policies SET blocked_count = blocked_count + ? WHERE id = ?`, delta, id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("WAF policy not found: %s", id)
	}
	return nil
}

func (r *sqliteEdgeRepository) DeleteWAFPolicy(id string) error {
	res, err := r.db.Exec("DELETE FROM edge_waf_policies WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("WAF policy not found: %s", id)
	}
	return nil
}

func (r *sqliteEdgeRepository) CreateGeoRule(g *model.EdgeGeoRule) error {
	_, err := r.db.Exec(`
		INSERT INTO edge_geo_rules (
			id, workspace_id, distribution_id, country_codes, target_origin, mode, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.WorkspaceID, g.DistributionID, g.CountryCodes, g.TargetOrigin, g.Mode, g.CreatedAt,
	)
	return err
}

func (r *sqliteEdgeRepository) ListGeoRulesByDist(distID string) ([]model.EdgeGeoRule, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, distribution_id, country_codes, target_origin, mode, created_at
		FROM edge_geo_rules WHERE distribution_id = ? ORDER BY created_at DESC`, distID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.EdgeGeoRule, 0)
	for rows.Next() {
		var g model.EdgeGeoRule
		var target sql.NullString
		if err := rows.Scan(
			&g.ID, &g.WorkspaceID, &g.DistributionID, &g.CountryCodes, &target, &g.Mode, &g.CreatedAt,
		); err != nil {
			return nil, err
		}
		if target.Valid {
			g.TargetOrigin = target.String
		}
		items = append(items, g)
	}
	return items, rows.Err()
}

func (r *sqliteEdgeRepository) DeleteGeoRule(id string) error {
	res, err := r.db.Exec("DELETE FROM edge_geo_rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("geo rule not found: %s", id)
	}
	return nil
}

func scanEdgePurgeJob(row interface{ Scan(...any) error }) (*model.EdgePurgeJob, error) {
	var j model.EdgePurgeJob
	var reqBy sql.NullString
	var compAt sql.NullTime
	err := row.Scan(
		&j.ID, &j.WorkspaceID, &j.DistributionID, &j.PurgePaths, &reqBy,
		&j.Status, &j.PoPsInvalidated, &j.CreatedAt, &compAt,
	)
	if err != nil {
		return nil, err
	}
	if reqBy.Valid {
		j.RequestedBy = reqBy.String
	}
	if compAt.Valid {
		t := compAt.Time
		j.CompletedAt = &t
	}
	return &j, nil
}

func (r *sqliteEdgeRepository) CreatePurgeJob(j *model.EdgePurgeJob) error {
	_, err := r.db.Exec(`
		INSERT INTO edge_purge_jobs (
			id, workspace_id, distribution_id, purge_paths, requested_by,
			status, pops_invalidated, created_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.WorkspaceID, j.DistributionID, j.PurgePaths, j.RequestedBy,
		j.Status, j.PoPsInvalidated, j.CreatedAt, j.CompletedAt,
	)
	return err
}

func (r *sqliteEdgeRepository) GetPurgeJobByID(id string) (*model.EdgePurgeJob, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, distribution_id, purge_paths, requested_by,
		       status, pops_invalidated, created_at, completed_at
		FROM edge_purge_jobs WHERE id = ?`, id)
	j, err := scanEdgePurgeJob(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("purge job not found: %s", id)
		}
		return nil, err
	}
	return j, nil
}

func (r *sqliteEdgeRepository) ListPurgeJobs(filter model.EdgePurgeFilter) ([]model.EdgePurgeJob, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.DistributionID != "" {
		conds = append(conds, "distribution_id = ?")
		args = append(args, filter.DistributionID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM edge_purge_jobs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, distribution_id, purge_paths, requested_by,
		       status, pops_invalidated, created_at, completed_at
		FROM edge_purge_jobs %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.EdgePurgeJob, 0)
	for rows.Next() {
		j, err := scanEdgePurgeJob(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *j)
	}
	return items, total, rows.Err()
}

func (r *sqliteEdgeRepository) CompletePurgeJob(id string, status model.EdgePurgeStatus, pops int, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE edge_purge_jobs
		SET status = ?, pops_invalidated = ?, completed_at = ?
		WHERE id = ?`, status, pops, at, id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("purge job not found: %s", id)
	}
	return nil
}

func (r *sqliteEdgeRepository) DeletePurgeJob(id string) error {
	res, err := r.db.Exec("DELETE FROM edge_purge_jobs WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("purge job not found: %s", id)
	}
	return nil
}

func (r *sqliteEdgeRepository) GetEdgeAnalytics(workspaceID string) (*model.EdgeAnalytics, error) {
	a := &model.EdgeAnalytics{
		WorkspaceID:  workspaceID,
		TLSBreakdown: make(map[string]int),
		EvaluatedAt:  time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_distributions WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalDistributions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_distributions WHERE workspace_id = ? AND status = 'deployed'`, workspaceID).Scan(&a.DeployedDists)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_distributions WHERE workspace_id = ? AND http3_enabled = 1`, workspaceID).Scan(&a.HTTP3EnabledDists)

	var avgHit sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(cache_hit_ratio) FROM edge_distributions WHERE workspace_id = ?`, workspaceID).Scan(&avgHit)
	if avgHit.Valid {
		a.AvgCacheHitRatio = avgHit.Float64
	}

	tlsRows, err := r.db.Query(`SELECT min_tls, COUNT(*) FROM edge_distributions WHERE workspace_id = ? GROUP BY min_tls`, workspaceID)
	if err == nil {
		defer tlsRows.Close()
		for tlsRows.Next() {
			var tls string
			var cnt int
			if err := tlsRows.Scan(&tls, &cnt); err == nil {
				a.TLSBreakdown[tls] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_cache_rules WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalCacheRules)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_waf_policies WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalWAFPolicies)
	var sumBlocks sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(blocked_count) FROM edge_waf_policies WHERE workspace_id = ?`, workspaceID).Scan(&sumBlocks)
	if sumBlocks.Valid {
		a.TotalWAFBlocks = sumBlocks.Int64
	}
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_geo_rules WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalGeoRules)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_purge_jobs WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPurgeJobs)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM edge_purge_jobs WHERE workspace_id = ? AND status = 'completed'`, workspaceID).Scan(&a.CompletedPurges)

	// Composite Edge Performance Index (0-100)
	http3Pct := 100.0
	if a.TotalDistributions > 0 {
		http3Pct = (float64(a.HTTP3EnabledDists) / float64(a.TotalDistributions)) * 100.0
	}
	hitPct := a.AvgCacheHitRatio
	if a.TotalDistributions == 0 {
		hitPct = 100.0
	}
	score := 0.6*hitPct + 0.4*http3Pct
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.EdgePerformanceIdx = score
	return a, nil
}
