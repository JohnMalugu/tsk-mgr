package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// APIGatewayRepository defines persistence operations for API routes, API keys, and traffic telemetry
type APIGatewayRepository interface {
	CreateRoute(route *model.APIRoute) error
	GetRouteByID(id string) (*model.APIRoute, error)
	ListRoutes(filter model.APIRouteFilter) ([]model.APIRoute, int, error)
	UpdateRoute(route *model.APIRoute) error
	DeleteRoute(id string) error

	CreateAPIKey(key *model.APIKey) error
	GetAPIKeyByID(id string) (*model.APIKey, error)
	ListAPIKeys(filter model.APIKeyFilter) ([]model.APIKey, int, error)
	UpdateAPIKey(key *model.APIKey) error
	TouchAPIKeyLastUsed(id string, at time.Time) error
	DeleteAPIKey(id string) error

	RecordTrafficEvent(ev *model.GatewayTrafficEvent) error
	ListTrafficEvents(filter model.GatewayTrafficFilter) ([]model.GatewayTrafficEvent, int, error)

	GetGatewayAnalytics(workspaceID string) (*model.APIGatewayAnalytics, error)
}

type sqliteAPIGatewayRepository struct {
	db *sql.DB
}

// NewAPIGatewayRepository creates a new SQLite-backed APIGatewayRepository
func NewAPIGatewayRepository(db *sql.DB) APIGatewayRepository {
	return &sqliteAPIGatewayRepository{db: db}
}

func scanAPIRoute(row interface{ Scan(...any) error }) (*model.APIRoute, error) {
	var rt model.APIRoute
	var cbInt int
	var owner sql.NullString
	err := row.Scan(
		&rt.ID, &rt.WorkspaceID, &rt.PathPattern, &rt.UpstreamURL, &rt.Methods,
		&rt.AuthMode, &rt.RateLimitRPM, &rt.TimeoutMS, &cbInt, &rt.Status,
		&owner, &rt.CreatedAt, &rt.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	rt.CircuitBreakerEnabled = cbInt != 0
	rt.Owner = owner.String
	return &rt, nil
}

func (r *sqliteAPIGatewayRepository) CreateRoute(route *model.APIRoute) error {
	cbInt := 0
	if route.CircuitBreakerEnabled {
		cbInt = 1
	}
	query := `
		INSERT INTO apigw_routes (
			id, workspace_id, path_pattern, upstream_url, methods, auth_mode,
			rate_limit_rpm, timeout_ms, circuit_breaker_enabled, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		route.ID, route.WorkspaceID, route.PathPattern, route.UpstreamURL, route.Methods,
		route.AuthMode, route.RateLimitRPM, route.TimeoutMS, cbInt, route.Status,
		route.Owner, route.CreatedAt, route.UpdatedAt,
	)
	return err
}

func (r *sqliteAPIGatewayRepository) GetRouteByID(id string) (*model.APIRoute, error) {
	query := `
		SELECT id, workspace_id, path_pattern, upstream_url, methods, auth_mode,
		       rate_limit_rpm, timeout_ms, circuit_breaker_enabled, status, owner, created_at, updated_at
		FROM apigw_routes WHERE id = ?
	`
	rt, err := scanAPIRoute(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("api route not found: %s", id)
	}
	return rt, err
}

func (r *sqliteAPIGatewayRepository) ListRoutes(filter model.APIRouteFilter) ([]model.APIRoute, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AuthMode != "" {
		conds = append(conds, "auth_mode = ?")
		args = append(args, filter.AuthMode)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(path_pattern LIKE ? OR upstream_url LIKE ? OR owner LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM apigw_routes "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, path_pattern, upstream_url, methods, auth_mode,
		       rate_limit_rpm, timeout_ms, circuit_breaker_enabled, status, owner, created_at, updated_at
		FROM apigw_routes %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	routes := make([]model.APIRoute, 0)
	for rows.Next() {
		rt, err := scanAPIRoute(rows)
		if err != nil {
			return nil, 0, err
		}
		routes = append(routes, *rt)
	}
	return routes, total, rows.Err()
}

func (r *sqliteAPIGatewayRepository) UpdateRoute(route *model.APIRoute) error {
	route.UpdatedAt = time.Now().UTC()
	cbInt := 0
	if route.CircuitBreakerEnabled {
		cbInt = 1
	}
	query := `
		UPDATE apigw_routes
		SET upstream_url = ?, methods = ?, auth_mode = ?, rate_limit_rpm = ?,
		    timeout_ms = ?, circuit_breaker_enabled = ?, status = ?, owner = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		route.UpstreamURL, route.Methods, route.AuthMode, route.RateLimitRPM,
		route.TimeoutMS, cbInt, route.Status, route.Owner, route.UpdatedAt, route.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("api route not found: %s", route.ID)
	}
	return nil
}

func (r *sqliteAPIGatewayRepository) DeleteRoute(id string) error {
	res, err := r.db.Exec("DELETE FROM apigw_routes WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("api route not found: %s", id)
	}
	return nil
}

func scanAPIKey(row interface{ Scan(...any) error }) (*model.APIKey, error) {
	var k model.APIKey
	var owner, scopes sql.NullString
	var expires, lastUsed sql.NullTime
	err := row.Scan(
		&k.ID, &k.WorkspaceID, &k.Name, &k.KeyPrefix, &k.KeyHash,
		&owner, &scopes, &k.RateLimitRPM, &k.Status,
		&expires, &lastUsed, &k.CreatedAt, &k.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	k.Owner = owner.String
	k.Scopes = scopes.String
	if expires.Valid {
		t := expires.Time
		k.ExpiresAt = &t
	}
	if lastUsed.Valid {
		t := lastUsed.Time
		k.LastUsedAt = &t
	}
	return &k, nil
}

func (r *sqliteAPIGatewayRepository) CreateAPIKey(key *model.APIKey) error {
	query := `
		INSERT INTO apigw_api_keys (
			id, workspace_id, name, key_prefix, key_hash, owner, scopes,
			rate_limit_rpm, status, expires_at, last_used_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		key.ID, key.WorkspaceID, key.Name, key.KeyPrefix, key.KeyHash,
		key.Owner, key.Scopes, key.RateLimitRPM, key.Status,
		key.ExpiresAt, key.LastUsedAt, key.CreatedAt, key.UpdatedAt,
	)
	return err
}

func (r *sqliteAPIGatewayRepository) GetAPIKeyByID(id string) (*model.APIKey, error) {
	query := `
		SELECT id, workspace_id, name, key_prefix, key_hash, owner, scopes,
		       rate_limit_rpm, status, expires_at, last_used_at, created_at, updated_at
		FROM apigw_api_keys WHERE id = ?
	`
	k, err := scanAPIKey(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("api key not found: %s", id)
	}
	return k, err
}

func (r *sqliteAPIGatewayRepository) ListAPIKeys(filter model.APIKeyFilter) ([]model.APIKey, int, error) {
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
	if filter.Owner != "" {
		conds = append(conds, "owner = ?")
		args = append(args, filter.Owner)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM apigw_api_keys "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, name, key_prefix, key_hash, owner, scopes,
		       rate_limit_rpm, status, expires_at, last_used_at, created_at, updated_at
		FROM apigw_api_keys %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	keys := make([]model.APIKey, 0)
	for rows.Next() {
		k, err := scanAPIKey(rows)
		if err != nil {
			return nil, 0, err
		}
		keys = append(keys, *k)
	}
	return keys, total, rows.Err()
}

func (r *sqliteAPIGatewayRepository) UpdateAPIKey(key *model.APIKey) error {
	key.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE apigw_api_keys
		SET status = ?, scopes = ?, rate_limit_rpm = ?, expires_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, key.Status, key.Scopes, key.RateLimitRPM, key.ExpiresAt, key.UpdatedAt, key.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("api key not found: %s", key.ID)
	}
	return nil
}

func (r *sqliteAPIGatewayRepository) TouchAPIKeyLastUsed(id string, at time.Time) error {
	_, err := r.db.Exec("UPDATE apigw_api_keys SET last_used_at = ?, updated_at = ? WHERE id = ?", at, at, id)
	return err
}

func (r *sqliteAPIGatewayRepository) DeleteAPIKey(id string) error {
	res, err := r.db.Exec("DELETE FROM apigw_api_keys WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("api key not found: %s", id)
	}
	return nil
}

func (r *sqliteAPIGatewayRepository) RecordTrafficEvent(ev *model.GatewayTrafficEvent) error {
	throttledInt := 0
	if ev.Throttled {
		throttledInt = 1
	}
	query := `
		INSERT INTO apigw_traffic_events (
			id, workspace_id, route_id, api_key_id, status_code, latency_ms, throttled, client_ip, recorded_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		ev.ID, ev.WorkspaceID, ev.RouteID, ev.APIKeyID, ev.StatusCode,
		ev.LatencyMS, throttledInt, ev.ClientIP, ev.RecordedAt,
	)
	return err
}

func (r *sqliteAPIGatewayRepository) ListTrafficEvents(filter model.GatewayTrafficFilter) ([]model.GatewayTrafficEvent, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RouteID != "" {
		conds = append(conds, "route_id = ?")
		args = append(args, filter.RouteID)
	}
	if filter.APIKeyID != "" {
		conds = append(conds, "api_key_id = ?")
		args = append(args, filter.APIKeyID)
	}
	if filter.Throttled != nil {
		if *filter.Throttled {
			conds = append(conds, "throttled = 1")
		} else {
			conds = append(conds, "throttled = 0")
		}
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM apigw_traffic_events "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, route_id, api_key_id, status_code, latency_ms, throttled, client_ip, recorded_at
		FROM apigw_traffic_events %s
		ORDER BY recorded_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	events := make([]model.GatewayTrafficEvent, 0)
	for rows.Next() {
		var ev model.GatewayTrafficEvent
		var keyID, clientIP sql.NullString
		var throttledInt int
		if err := rows.Scan(
			&ev.ID, &ev.WorkspaceID, &ev.RouteID, &keyID, &ev.StatusCode,
			&ev.LatencyMS, &throttledInt, &clientIP, &ev.RecordedAt,
		); err != nil {
			return nil, 0, err
		}
		ev.APIKeyID = keyID.String
		ev.ClientIP = clientIP.String
		ev.Throttled = throttledInt != 0
		events = append(events, ev)
	}
	return events, total, rows.Err()
}

func (r *sqliteAPIGatewayRepository) GetGatewayAnalytics(workspaceID string) (*model.APIGatewayAnalytics, error) {
	a := &model.APIGatewayAnalytics{
		WorkspaceID:       workspaceID,
		AuthModeBreakdown: make(map[string]int),
		EvaluatedAt:       time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_routes WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalRoutes)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_routes WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveRoutes)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_api_keys WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveAPIKeys)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_api_keys WHERE workspace_id = ? AND status = 'revoked'`, workspaceID).Scan(&a.RevokedAPIKeys)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_traffic_events WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalRequests)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_traffic_events WHERE workspace_id = ? AND throttled = 1`, workspaceID).Scan(&a.ThrottledRequests)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM apigw_traffic_events WHERE workspace_id = ? AND status_code >= 500`, workspaceID).Scan(&a.ServerErrorRequests)

	var avgLat sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(latency_ms) FROM apigw_traffic_events WHERE workspace_id = ?`, workspaceID).Scan(&avgLat)
	if avgLat.Valid {
		a.AvgLatencyMS = avgLat.Float64
	}

	if a.TotalRequests > 0 {
		a.ErrorRatePct = (float64(a.ServerErrorRequests) / float64(a.TotalRequests)) * 100.0
	}

	rows, err := r.db.Query(`SELECT auth_mode, COUNT(*) FROM apigw_routes WHERE workspace_id = ? GROUP BY auth_mode`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var mode string
			var cnt int
			if scanErr := rows.Scan(&mode, &cnt); scanErr == nil {
				a.AuthModeBreakdown[mode] = cnt
			}
		}
	}

	// GatewayReliabilityScore (0-100): starts at 100, deducts for 5xx error rate and excessive latency
	score := 100.0 - (a.ErrorRatePct * 2.0)
	if a.AvgLatencyMS > 500 {
		score -= 10.0
	}
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.GatewayReliabilityScore = score

	return a, nil
}
