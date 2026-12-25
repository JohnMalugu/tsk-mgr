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
