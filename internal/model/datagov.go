package model

import (
	"errors"
	"strings"
	"time"
)

var (
	_ = errors.New
	_ = strings.TrimSpace
)

// Data asset type constants (Enterprise Data Governance & Privacy)
const (
	DataAssetDatabaseTable = "database_table"
	DataAssetDataLake      = "data_lake"
	DataAssetEventStream   = "event_stream"
	DataAssetMLDataset     = "ml_dataset"
	DataAssetAPIPayload    = "api_payload"
	DataAssetDocumentStore = "document_store"
)

// Data classification sensitivity constants
const (
	DataClassPublic        = "public"
	DataClassInternal      = "internal"
	DataClassConfidential  = "confidential"
	DataClassRestrictedPII = "restricted_pii"
	DataClassRegulatedPHI  = "regulated_phi"
)

// Data asset lifecycle statuses
const (
	DataAssetActive         = "active"
	DataAssetUnderReview    = "under_review"
	DataAssetDeprecated     = "deprecated"
	DataAssetDecommissioned = "decommissioned"
)

func IsValidDataAssetType(at string) bool {
	switch at {
	case DataAssetDatabaseTable, DataAssetDataLake, DataAssetEventStream,
		DataAssetMLDataset, DataAssetAPIPayload, DataAssetDocumentStore:
		return true
	default:
		return false
	}
}

func IsValidDataClassification(c string) bool {
	switch c {
	case DataClassPublic, DataClassInternal, DataClassConfidential, DataClassRestrictedPII, DataClassRegulatedPHI:
		return true
	default:
		return false
	}
}

func IsValidDataAssetStatus(st string) bool {
	switch st {
	case DataAssetActive, DataAssetUnderReview, DataAssetDeprecated, DataAssetDecommissioned:
		return true
	default:
		return false
	}
}

// DataAsset represents a cataloged enterprise dataset, table, stream, or ML feature store
type DataAsset struct {
	ID                string    `json:"id"`
	WorkspaceID       string    `json:"workspace_id"`
	Code              string    `json:"code"`
	Name              string    `json:"name"`
	Description       string    `json:"description,omitempty"`
	AssetType         string    `json:"asset_type"`
	Classification    string    `json:"classification"`
	StewardID         string    `json:"steward_id,omitempty"`
	RetentionDays     int       `json:"retention_days"`
	EncryptionEnabled bool      `json:"encryption_enabled"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
