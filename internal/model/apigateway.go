package model

import (
	"errors"
	"strings"
	"time"
)

// GatewayAuthMode represents the authentication strategy enforced on an API route
type GatewayAuthMode string

const (
	GatewayAuthAPIKey GatewayAuthMode = "api_key"
	GatewayAuthJWT    GatewayAuthMode = "jwt"
	GatewayAuthMTLS   GatewayAuthMode = "mtls"
	GatewayAuthPublic GatewayAuthMode = "public"
)

// APIRouteStatus represents the lifecycle state of a managed gateway route
type APIRouteStatus string

const (
	APIRouteActive     APIRouteStatus = "active"
	APIRouteDeprecated APIRouteStatus = "deprecated"
	APIRouteDisabled   APIRouteStatus = "disabled"
)

// APIKeyStatus represents the lifecycle state of an issued API key
type APIKeyStatus string

const (
	APIKeyActive  APIKeyStatus = "active"
	APIKeyRevoked APIKeyStatus = "revoked"
	APIKeyExpired APIKeyStatus = "expired"
)

// APIRoute represents a managed API gateway route definition
type APIRoute struct {
	ID                    string          `json:"id"`
	WorkspaceID           string          `json:"workspace_id"`
	PathPattern           string          `json:"path_pattern"`
	UpstreamURL           string          `json:"upstream_url"`
	Methods               string          `json:"methods"`
	AuthMode              GatewayAuthMode `json:"auth_mode"`
	RateLimitRPM          int             `json:"rate_limit_rpm"`
	TimeoutMS             int             `json:"timeout_ms"`
	CircuitBreakerEnabled bool            `json:"circuit_breaker_enabled"`
	Status                APIRouteStatus  `json:"status"`
	Owner                 string          `json:"owner,omitempty"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

// APIKey represents a consumer API credential (hashed at rest)
type APIKey struct {
	ID           string       `json:"id"`
	WorkspaceID  string       `json:"workspace_id"`
	Name         string       `json:"name"`
	KeyPrefix    string       `json:"key_prefix"`
	KeyHash      string       `json:"-"`
	RawKey       string       `json:"raw_key,omitempty"`
	Owner        string       `json:"owner"`
	Scopes       string       `json:"scopes,omitempty"`
	RateLimitRPM int          `json:"rate_limit_rpm"`
	Status       APIKeyStatus `json:"status"`
	ExpiresAt    *time.Time   `json:"expires_at,omitempty"`
	LastUsedAt   *time.Time   `json:"last_used_at,omitempty"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
}

// GatewayTrafficEvent records an API gateway request telemetry event
type GatewayTrafficEvent struct {
	ID          string    `json:"id"`
	WorkspaceID string    `json:"workspace_id"`
	RouteID     string    `json:"route_id"`
	APIKeyID    string    `json:"api_key_id,omitempty"`
	StatusCode  int       `json:"status_code"`
	LatencyMS   float64   `json:"latency_ms"`
	Throttled   bool      `json:"throttled"`
	ClientIP    string    `json:"client_ip,omitempty"`
	RecordedAt  time.Time `json:"recorded_at"`
}

// CreateAPIRouteRequest is the payload to register a new API gateway route
type CreateAPIRouteRequest struct {
	WorkspaceID           string          `json:"workspace_id"`
	PathPattern           string          `json:"path_pattern"`
	UpstreamURL           string          `json:"upstream_url"`
	Methods               string          `json:"methods"`
	AuthMode              GatewayAuthMode `json:"auth_mode"`
	RateLimitRPM          int             `json:"rate_limit_rpm"`
	TimeoutMS             int             `json:"timeout_ms"`
	CircuitBreakerEnabled bool            `json:"circuit_breaker_enabled"`
	Owner                 string          `json:"owner,omitempty"`
}

// Validate checks CreateAPIRouteRequest fields
func (r *CreateAPIRouteRequest) Validate() error {
	if strings.TrimSpace(r.PathPattern) == "" {
		return errors.New("path_pattern is required")
	}
	if strings.TrimSpace(r.UpstreamURL) == "" {
		return errors.New("upstream_url is required")
	}
	if r.RateLimitRPM < 0 {
		return errors.New("rate_limit_rpm cannot be negative")
	}
	return nil
}

// UpdateAPIRouteRequest is the payload to update an existing API route
type UpdateAPIRouteRequest struct {
	UpstreamURL           *string          `json:"upstream_url,omitempty"`
	Methods               *string          `json:"methods,omitempty"`
	AuthMode              *GatewayAuthMode `json:"auth_mode,omitempty"`
	RateLimitRPM          *int             `json:"rate_limit_rpm,omitempty"`
	TimeoutMS             *int             `json:"timeout_ms,omitempty"`
	CircuitBreakerEnabled *bool            `json:"circuit_breaker_enabled,omitempty"`
	Status                *APIRouteStatus  `json:"status,omitempty"`
	Owner                 *string          `json:"owner,omitempty"`
}

// CreateAPIKeyRequest is the payload to issue a new API key
type CreateAPIKeyRequest struct {
	WorkspaceID  string `json:"workspace_id"`
	Name         string `json:"name"`
	Owner        string `json:"owner"`
	Scopes       string `json:"scopes,omitempty"`
	RateLimitRPM int    `json:"rate_limit_rpm"`
	ExpiresInDay int    `json:"expires_in_days,omitempty"`
}

// Validate checks CreateAPIKeyRequest fields
func (r *CreateAPIKeyRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("api key name is required")
	}
	if r.RateLimitRPM < 0 {
		return errors.New("rate_limit_rpm cannot be negative")
	}
	return nil
}

// RecordGatewayTrafficRequest is the payload to ingest a gateway traffic event
type RecordGatewayTrafficRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	RouteID     string  `json:"route_id"`
	APIKeyID    string  `json:"api_key_id,omitempty"`
	StatusCode  int     `json:"status_code"`
	LatencyMS   float64 `json:"latency_ms"`
	Throttled   bool    `json:"throttled"`
	ClientIP    string  `json:"client_ip,omitempty"`
}

// Validate checks RecordGatewayTrafficRequest fields
func (r *RecordGatewayTrafficRequest) Validate() error {
	if strings.TrimSpace(r.RouteID) == "" {
		return errors.New("route_id is required")
	}
	if r.StatusCode < 100 || r.StatusCode > 599 {
		return errors.New("status_code must be a valid HTTP status code (100-599)")
	}
	if r.LatencyMS < 0 {
		return errors.New("latency_ms cannot be negative")
	}
	return nil
}

// APIRouteFilter filters route listing queries
type APIRouteFilter struct {
	WorkspaceID string
	AuthMode    string
	Status      string
	Search      string
	Limit       int
	Offset      int
}

// APIKeyFilter filters API key listing queries
type APIKeyFilter struct {
	WorkspaceID string
	Status      string
	Owner       string
	Limit       int
	Offset      int
}

// GatewayTrafficFilter filters traffic event queries
type GatewayTrafficFilter struct {
	WorkspaceID string
	RouteID     string
	APIKeyID    string
	Throttled   *bool
	Limit       int
	Offset      int
}

// APIGatewayAnalytics summarizes workspace API gateway posture and reliability
type APIGatewayAnalytics struct {
	WorkspaceID             string         `json:"workspace_id"`
	TotalRoutes             int            `json:"total_routes"`
	ActiveRoutes            int            `json:"active_routes"`
	ActiveAPIKeys           int            `json:"active_api_keys"`
	RevokedAPIKeys          int            `json:"revoked_api_keys"`
	TotalRequests           int            `json:"total_requests"`
	ThrottledRequests       int            `json:"throttled_requests"`
	ServerErrorRequests     int            `json:"server_error_requests"`
	ErrorRatePct            float64        `json:"error_rate_pct"`
	AvgLatencyMS            float64        `json:"avg_latency_ms"`
	AuthModeBreakdown       map[string]int `json:"auth_mode_breakdown"`
	GatewayReliabilityScore float64        `json:"gateway_reliability_score"`
	EvaluatedAt             time.Time      `json:"evaluated_at"`
}
