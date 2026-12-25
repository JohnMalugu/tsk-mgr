package model

import (
	"errors"
	"strings"
	"time"
)

// EdgeDistStatus represents the deployment state of an Edge CDN distribution
type EdgeDistStatus string

const (
	EdgeDistDeploying EdgeDistStatus = "deploying"
	EdgeDistDeployed  EdgeDistStatus = "deployed"
	EdgeDistDisabled  EdgeDistStatus = "disabled"
)

// EdgeTLSVersion represents the minimum TLS version enforced at the edge
type EdgeTLSVersion string

const (
	EdgeTLS12 EdgeTLSVersion = "TLSv1.2"
	EdgeTLS13 EdgeTLSVersion = "TLSv1.3"
)

// EdgeDistribution represents a global CDN distribution fronting an origin
type EdgeDistribution struct {
	ID            string         `json:"id"`
	WorkspaceID   string         `json:"workspace_id"`
	Code          string         `json:"code"`
	Domain        string         `json:"domain"`
	OriginURL     string         `json:"origin_url"`
	MinTLS        EdgeTLSVersion `json:"min_tls"`
	HTTP3Enabled  bool           `json:"http3_enabled"`
	CacheHitRatio float64        `json:"cache_hit_ratio"`
	Status        EdgeDistStatus `json:"status"`
	Owner         string         `json:"owner,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// CreateEdgeDistributionRequest provisions a new Edge CDN distribution
type CreateEdgeDistributionRequest struct {
	WorkspaceID   string         `json:"workspace_id"`
	Domain        string         `json:"domain"`
	OriginURL     string         `json:"origin_url"`
	MinTLS        EdgeTLSVersion `json:"min_tls,omitempty"`
	HTTP3Enabled  *bool          `json:"http3_enabled,omitempty"`
	CacheHitRatio float64        `json:"cache_hit_ratio"`
	Owner         string         `json:"owner,omitempty"`
}

// Validate checks CreateEdgeDistributionRequest fields
func (r *CreateEdgeDistributionRequest) Validate() error {
	if strings.TrimSpace(r.Domain) == "" {
		return errors.New("domain is required")
	}
	if strings.TrimSpace(r.OriginURL) == "" {
		return errors.New("origin_url is required")
	}
	return nil
}

// UpdateEdgeDistributionRequest updates an edge distribution's TLS, HTTP/3, hit ratio, or status
type UpdateEdgeDistributionRequest struct {
	MinTLS        *EdgeTLSVersion `json:"min_tls,omitempty"`
	HTTP3Enabled  *bool           `json:"http3_enabled,omitempty"`
	CacheHitRatio *float64        `json:"cache_hit_ratio,omitempty"`
	Status        *EdgeDistStatus `json:"status,omitempty"`
}

// EdgeCacheRule defines path-based TTL, stale-while-revalidate, and compression behavior at the edge
type EdgeCacheRule struct {
	ID              string    `json:"id"`
	WorkspaceID     string    `json:"workspace_id"`
	DistributionID  string    `json:"distribution_id"`
	PathPattern     string    `json:"path_pattern"`
	TTLSeconds      int       `json:"ttl_seconds"`
	StaleWhileReval int       `json:"stale_while_revalidate_sec"`
	BrotliEnabled   bool      `json:"brotli_enabled"`
	BypassOnCookie  bool      `json:"bypass_on_cookie"`
	CreatedAt       time.Time `json:"created_at"`
}

// CreateEdgeCacheRuleRequest attaches a caching behavior rule to an edge distribution
type CreateEdgeCacheRuleRequest struct {
	WorkspaceID     string `json:"workspace_id"`
	DistributionID  string `json:"distribution_id"`
	PathPattern     string `json:"path_pattern"`
	TTLSeconds      int    `json:"ttl_seconds"`
	StaleWhileReval int    `json:"stale_while_revalidate_sec"`
	BrotliEnabled   *bool  `json:"brotli_enabled,omitempty"`
	BypassOnCookie  bool   `json:"bypass_on_cookie"`
}

// Validate checks CreateEdgeCacheRuleRequest fields
func (r *CreateEdgeCacheRuleRequest) Validate() error {
	if strings.TrimSpace(r.DistributionID) == "" {
		return errors.New("distribution_id is required")
	}
	if strings.TrimSpace(r.PathPattern) == "" {
		return errors.New("path_pattern is required")
	}
	return nil
}
