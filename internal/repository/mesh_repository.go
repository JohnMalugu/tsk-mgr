package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// MeshRepository defines persistence operations for service mesh nodes, traffic rules, mTLS certs, circuit breakers, and canaries
type MeshRepository interface {
	CreateNode(n *model.MeshNode) error
	GetNodeByID(id string) (*model.MeshNode, error)
	ListNodes(filter model.MeshNodeFilter) ([]model.MeshNode, int, error)
	UpdateNode(n *model.MeshNode) error
	DeleteNode(id string) error

	CreateTrafficRule(rule *model.MeshTrafficRule) error
	ListTrafficRulesByNode(nodeID string) ([]model.MeshTrafficRule, error)
	DeleteTrafficRule(id string) error

	CreateCert(c *model.MeshMTLSCert) error
	GetCertByID(id string) (*model.MeshMTLSCert, error)
	ListCerts(filter model.MeshCertFilter) ([]model.MeshMTLSCert, int, error)
	MarkCertRotated(id string, at time.Time) error
	DeleteCert(id string) error

	CreateCircuitBreaker(cb *model.MeshCircuitBreaker) error
	GetCircuitBreakerByID(id string) (*model.MeshCircuitBreaker, error)
	ListCircuitBreakers(workspaceID, nodeID string) ([]model.MeshCircuitBreaker, error)
	UpdateCircuitBreakerState(id string, state model.CircuitBreakerState, tripDelta int, trippedAt *time.Time) error
	DeleteCircuitBreaker(id string) error

	CreateCanary(c *model.MeshCanaryRollout) error
	GetCanaryByID(id string) (*model.MeshCanaryRollout, error)
	ListCanaries(filter model.MeshCanaryFilter) ([]model.MeshCanaryRollout, int, error)
	UpdateCanary(c *model.MeshCanaryRollout) error
	DeleteCanary(id string) error

	GetMeshAnalytics(workspaceID string) (*model.MeshAnalytics, error)
}

type sqliteMeshRepository struct {
	db *sql.DB
}

// NewMeshRepository creates a new SQLite-backed MeshRepository
func NewMeshRepository(db *sql.DB) MeshRepository {
	return &sqliteMeshRepository{db: db}
}

func scanMeshNode(row interface{ Scan(...any) error }) (*model.MeshNode, error) {
	var n model.MeshNode
	var owner sql.NullString
	err := row.Scan(
		&n.ID, &n.WorkspaceID, &n.Code, &n.ServiceName, &n.Namespace,
		&n.Region, &n.Protocol, &n.MTLSMode, &n.SidecarVer, &n.Healthy,
		&owner, &n.CreatedAt, &n.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		n.Owner = owner.String
	}
	return &n, nil
}

func (r *sqliteMeshRepository) CreateNode(n *model.MeshNode) error {
	_, err := r.db.Exec(`
		INSERT INTO mesh_nodes (
			id, workspace_id, code, service_name, namespace, region, protocol,
			mtls_mode, sidecar_version, healthy, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		n.ID, n.WorkspaceID, n.Code, n.ServiceName, n.Namespace, n.Region, n.Protocol,
		n.MTLSMode, n.SidecarVer, n.Healthy, n.Owner, n.CreatedAt, n.UpdatedAt,
	)
	return err
}

func (r *sqliteMeshRepository) GetNodeByID(id string) (*model.MeshNode, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, service_name, namespace, region, protocol,
		       mtls_mode, sidecar_version, healthy, owner, created_at, updated_at
		FROM mesh_nodes WHERE id = ?`, id)
	n, err := scanMeshNode(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("mesh node not found: %s", id)
		}
		return nil, err
	}
	return n, nil
}

func (r *sqliteMeshRepository) ListNodes(filter model.MeshNodeFilter) ([]model.MeshNode, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Region != "" {
		conds = append(conds, "region = ?")
		args = append(args, filter.Region)
	}
	if filter.Protocol != "" {
		conds = append(conds, "protocol = ?")
		args = append(args, filter.Protocol)
	}
	if filter.MTLSMode != "" {
		conds = append(conds, "mtls_mode = ?")
		args = append(args, filter.MTLSMode)
	}
	if filter.Search != "" {
		conds = append(conds, "(service_name LIKE ? OR code LIKE ? OR namespace LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mesh_nodes "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, service_name, namespace, region, protocol,
		       mtls_mode, sidecar_version, healthy, owner, created_at, updated_at
		FROM mesh_nodes %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.MeshNode, 0)
	for rows.Next() {
		n, err := scanMeshNode(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *n)
	}
	return items, total, rows.Err()
}

func (r *sqliteMeshRepository) UpdateNode(n *model.MeshNode) error {
	n.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE mesh_nodes
		SET mtls_mode = ?, sidecar_version = ?, healthy = ?, updated_at = ?
		WHERE id = ?`,
		n.MTLSMode, n.SidecarVer, n.Healthy, n.UpdatedAt, n.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("mesh node not found: %s", n.ID)
	}
	return nil
}

func (r *sqliteMeshRepository) DeleteNode(id string) error {
	res, err := r.db.Exec("DELETE FROM mesh_nodes WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("mesh node not found: %s", id)
	}
	return nil
}

func (r *sqliteMeshRepository) CreateTrafficRule(rule *model.MeshTrafficRule) error {
	_, err := r.db.Exec(`
		INSERT INTO mesh_traffic_rules (
			id, workspace_id, node_id, name, match_prefix, target_subset,
			weight_pct, timeout_ms, retry_attempts, enabled, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		rule.ID, rule.WorkspaceID, rule.NodeID, rule.Name, rule.MatchPrefix, rule.TargetSubset,
		rule.WeightPct, rule.TimeoutMs, rule.RetryAttempts, rule.Enabled, rule.CreatedAt,
	)
	return err
}

func (r *sqliteMeshRepository) ListTrafficRulesByNode(nodeID string) ([]model.MeshTrafficRule, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, node_id, name, match_prefix, target_subset,
		       weight_pct, timeout_ms, retry_attempts, enabled, created_at
		FROM mesh_traffic_rules WHERE node_id = ? ORDER BY created_at DESC`, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MeshTrafficRule, 0)
	for rows.Next() {
		var rule model.MeshTrafficRule
		if err := rows.Scan(
			&rule.ID, &rule.WorkspaceID, &rule.NodeID, &rule.Name, &rule.MatchPrefix, &rule.TargetSubset,
			&rule.WeightPct, &rule.TimeoutMs, &rule.RetryAttempts, &rule.Enabled, &rule.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, rule)
	}
	return items, rows.Err()
}

func (r *sqliteMeshRepository) DeleteTrafficRule(id string) error {
	res, err := r.db.Exec("DELETE FROM mesh_traffic_rules WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("traffic rule not found: %s", id)
	}
	return nil
}

func scanMeshCert(row interface{ Scan(...any) error }) (*model.MeshMTLSCert, error) {
	var c model.MeshMTLSCert
	var rotAt sql.NullTime
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.NodeID, &c.SPIFFEID, &c.SerialNumber,
		&c.Issuer, &c.Status, &c.IssuedAt, &c.ExpiresAt, &rotAt,
	)
	if err != nil {
		return nil, err
	}
	if rotAt.Valid {
		t := rotAt.Time
		c.RotatedAt = &t
	}
	return &c, nil
}

func (r *sqliteMeshRepository) CreateCert(c *model.MeshMTLSCert) error {
	_, err := r.db.Exec(`
		INSERT INTO mesh_mtls_certs (
			id, workspace_id, node_id, spiffe_id, serial_number, issuer,
			status, issued_at, expires_at, rotated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.WorkspaceID, c.NodeID, c.SPIFFEID, c.SerialNumber, c.Issuer,
		c.Status, c.IssuedAt, c.ExpiresAt, c.RotatedAt,
	)
	return err
}

func (r *sqliteMeshRepository) GetCertByID(id string) (*model.MeshMTLSCert, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, node_id, spiffe_id, serial_number, issuer,
		       status, issued_at, expires_at, rotated_at
		FROM mesh_mtls_certs WHERE id = ?`, id)
	c, err := scanMeshCert(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("mTLS certificate not found: %s", id)
		}
		return nil, err
	}
	return c, nil
}

func (r *sqliteMeshRepository) ListCerts(filter model.MeshCertFilter) ([]model.MeshMTLSCert, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.NodeID != "" {
		conds = append(conds, "node_id = ?")
		args = append(args, filter.NodeID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mesh_mtls_certs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, node_id, spiffe_id, serial_number, issuer,
		       status, issued_at, expires_at, rotated_at
		FROM mesh_mtls_certs %s
		ORDER BY issued_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.MeshMTLSCert, 0)
	for rows.Next() {
		c, err := scanMeshCert(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *c)
	}
	return items, total, rows.Err()
}

func (r *sqliteMeshRepository) MarkCertRotated(id string, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE mesh_mtls_certs SET status = ?, rotated_at = ? WHERE id = ?`,
		model.MeshCertRotated, at, id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("mTLS certificate not found: %s", id)
	}
	return nil
}

func (r *sqliteMeshRepository) DeleteCert(id string) error {
	res, err := r.db.Exec("DELETE FROM mesh_mtls_certs WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("mTLS certificate not found: %s", id)
	}
	return nil
}

func scanMeshCircuitBreaker(row interface{ Scan(...any) error }) (*model.MeshCircuitBreaker, error) {
	var cb model.MeshCircuitBreaker
	var lastTrip sql.NullTime
	err := row.Scan(
		&cb.ID, &cb.WorkspaceID, &cb.NodeID, &cb.MaxConnections, &cb.MaxPendingRequests,
		&cb.Consecutive5xxLimit, &cb.State, &cb.TripCount, &lastTrip, &cb.CreatedAt, &cb.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if lastTrip.Valid {
		t := lastTrip.Time
		cb.LastTrippedAt = &t
	}
	return &cb, nil
}

func (r *sqliteMeshRepository) CreateCircuitBreaker(cb *model.MeshCircuitBreaker) error {
	_, err := r.db.Exec(`
		INSERT INTO mesh_circuit_breakers (
			id, workspace_id, node_id, max_connections, max_pending_requests,
			consecutive_5xx_limit, state, trip_count, last_tripped_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cb.ID, cb.WorkspaceID, cb.NodeID, cb.MaxConnections, cb.MaxPendingRequests,
		cb.Consecutive5xxLimit, cb.State, cb.TripCount, cb.LastTrippedAt, cb.CreatedAt, cb.UpdatedAt,
	)
	return err
}

func (r *sqliteMeshRepository) GetCircuitBreakerByID(id string) (*model.MeshCircuitBreaker, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, node_id, max_connections, max_pending_requests,
		       consecutive_5xx_limit, state, trip_count, last_tripped_at, created_at, updated_at
		FROM mesh_circuit_breakers WHERE id = ?`, id)
	cb, err := scanMeshCircuitBreaker(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("circuit breaker not found: %s", id)
		}
		return nil, err
	}
	return cb, nil
}

func (r *sqliteMeshRepository) ListCircuitBreakers(workspaceID, nodeID string) ([]model.MeshCircuitBreaker, error) {
	conds := []string{"1=1"}
	args := []any{}
	if workspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, workspaceID)
	}
	if nodeID != "" {
		conds = append(conds, "node_id = ?")
		args = append(args, nodeID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT id, workspace_id, node_id, max_connections, max_pending_requests,
		       consecutive_5xx_limit, state, trip_count, last_tripped_at, created_at, updated_at
		FROM mesh_circuit_breakers %s ORDER BY created_at DESC`, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MeshCircuitBreaker, 0)
	for rows.Next() {
		cb, err := scanMeshCircuitBreaker(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *cb)
	}
	return items, rows.Err()
}

func (r *sqliteMeshRepository) UpdateCircuitBreakerState(id string, state model.CircuitBreakerState, tripDelta int, trippedAt *time.Time) error {
	now := time.Now().UTC()
	var res sql.Result
	var err error
	if trippedAt != nil {
		res, err = r.db.Exec(`
			UPDATE mesh_circuit_breakers
			SET state = ?, trip_count = trip_count + ?, last_tripped_at = ?, updated_at = ?
			WHERE id = ?`, state, tripDelta, trippedAt, now, id)
	} else {
		res, err = r.db.Exec(`
			UPDATE mesh_circuit_breakers
			SET state = ?, updated_at = ?
			WHERE id = ?`, state, now, id)
	}
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("circuit breaker not found: %s", id)
	}
	return nil
}

func (r *sqliteMeshRepository) DeleteCircuitBreaker(id string) error {
	res, err := r.db.Exec("DELETE FROM mesh_circuit_breakers WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("circuit breaker not found: %s", id)
	}
	return nil
}

func scanMeshCanary(row interface{ Scan(...any) error }) (*model.MeshCanaryRollout, error) {
	var c model.MeshCanaryRollout
	var compAt sql.NullTime
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.NodeID, &c.BaselineVersion, &c.CanaryVersion,
		&c.CanaryWeightPct, &c.ErrorRatePct, &c.Status, &c.StartedAt, &compAt,
	)
	if err != nil {
		return nil, err
	}
	if compAt.Valid {
		t := compAt.Time
		c.CompletedAt = &t
	}
	return &c, nil
}

func (r *sqliteMeshRepository) CreateCanary(c *model.MeshCanaryRollout) error {
	_, err := r.db.Exec(`
		INSERT INTO mesh_canary_rollouts (
			id, workspace_id, node_id, baseline_version, canary_version,
			canary_weight_pct, error_rate_pct, status, started_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.WorkspaceID, c.NodeID, c.BaselineVersion, c.CanaryVersion,
		c.CanaryWeightPct, c.ErrorRatePct, c.Status, c.StartedAt, c.CompletedAt,
	)
	return err
}

func (r *sqliteMeshRepository) GetCanaryByID(id string) (*model.MeshCanaryRollout, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, node_id, baseline_version, canary_version,
		       canary_weight_pct, error_rate_pct, status, started_at, completed_at
		FROM mesh_canary_rollouts WHERE id = ?`, id)
	c, err := scanMeshCanary(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("canary rollout not found: %s", id)
		}
		return nil, err
	}
	return c, nil
}

func (r *sqliteMeshRepository) ListCanaries(filter model.MeshCanaryFilter) ([]model.MeshCanaryRollout, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.NodeID != "" {
		conds = append(conds, "node_id = ?")
		args = append(args, filter.NodeID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM mesh_canary_rollouts "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, node_id, baseline_version, canary_version,
		       canary_weight_pct, error_rate_pct, status, started_at, completed_at
		FROM mesh_canary_rollouts %s
		ORDER BY started_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.MeshCanaryRollout, 0)
	for rows.Next() {
		c, err := scanMeshCanary(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *c)
	}
	return items, total, rows.Err()
}

func (r *sqliteMeshRepository) UpdateCanary(c *model.MeshCanaryRollout) error {
	res, err := r.db.Exec(`
		UPDATE mesh_canary_rollouts
		SET canary_weight_pct = ?, error_rate_pct = ?, status = ?, completed_at = ?
		WHERE id = ?`,
		c.CanaryWeightPct, c.ErrorRatePct, c.Status, c.CompletedAt, c.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("canary rollout not found: %s", c.ID)
	}
	return nil
}

func (r *sqliteMeshRepository) DeleteCanary(id string) error {
	res, err := r.db.Exec("DELETE FROM mesh_canary_rollouts WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("canary rollout not found: %s", id)
	}
	return nil
}

func (r *sqliteMeshRepository) GetMeshAnalytics(workspaceID string) (*model.MeshAnalytics, error) {
	a := &model.MeshAnalytics{
		WorkspaceID:     workspaceID,
		RegionBreakdown: make(map[string]int),
		EvaluatedAt:     time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_nodes WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalNodes)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_nodes WHERE workspace_id = ? AND healthy = 1`, workspaceID).Scan(&a.HealthyNodes)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_nodes WHERE workspace_id = ? AND mtls_mode = 'strict'`, workspaceID).Scan(&a.StrictMTLSNodes)
	if a.TotalNodes > 0 {
		a.MTLSCoveragePct = (float64(a.StrictMTLSNodes) / float64(a.TotalNodes)) * 100.0
	}

	regRows, err := r.db.Query(`SELECT region, COUNT(*) FROM mesh_nodes WHERE workspace_id = ? GROUP BY region`, workspaceID)
	if err == nil {
		defer regRows.Close()
		for regRows.Next() {
			var reg string
			var cnt int
			if err := regRows.Scan(&reg, &cnt); err == nil {
				a.RegionBreakdown[reg] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_traffic_rules WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalTrafficRules)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_mtls_certs WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveCerts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_circuit_breakers WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalCircuitBreakers)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_circuit_breakers WHERE workspace_id = ? AND state = 'open'`, workspaceID).Scan(&a.OpenCircuitBreakers)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_canary_rollouts WHERE workspace_id = ? AND status = 'progressing'`, workspaceID).Scan(&a.ActiveCanaries)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_canary_rollouts WHERE workspace_id = ? AND status = 'promoted'`, workspaceID).Scan(&a.PromotedCanaries)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM mesh_canary_rollouts WHERE workspace_id = ? AND status = 'rolled_back'`, workspaceID).Scan(&a.RolledBackCanaries)

	// Composite Mesh Resilience Score (0-100)
	healthScore := 100.0
	if a.TotalNodes > 0 {
		healthScore = (float64(a.HealthyNodes) / float64(a.TotalNodes)) * 100.0
	}
	mtlsScore := 100.0
	if a.TotalNodes > 0 {
		mtlsScore = a.MTLSCoveragePct
	}
	score := 0.5*healthScore + 0.5*mtlsScore - float64(a.OpenCircuitBreakers)*10.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.MeshResilienceScore = score
	return a, nil
}
