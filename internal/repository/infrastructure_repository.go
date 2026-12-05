package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	_ = math.Round
)

var (
	ErrInfraClusterNotFound     = errors.New("infrastructure cluster not found")
	ErrInfraClusterCodeConflict = errors.New("infrastructure cluster with this code already exists")
	ErrMaintWindowNotFound      = errors.New("maintenance window not found")
)

// InfraRepository defines persistence operations for ITIL 4 Infrastructure & Platform Management
type InfraRepository interface {
	// Clusters
	CreateCluster(ctx context.Context, c *model.InfraCluster) error
	GetClusterByID(ctx context.Context, id string) (*model.InfraCluster, error)
	UpdateCluster(ctx context.Context, c *model.InfraCluster) error
	DeleteCluster(ctx context.Context, id string) error
	ListClusters(ctx context.Context, filter model.InfraClusterFilter) ([]model.InfraCluster, int, error)

	// Maintenance Windows
	CreateMaintenance(ctx context.Context, m *model.MaintenanceWindow) error
	GetMaintenanceByID(ctx context.Context, id string) (*model.MaintenanceWindow, error)
	UpdateMaintenance(ctx context.Context, m *model.MaintenanceWindow) error
	DeleteMaintenance(ctx context.Context, id string) error
	ListMaintenance(ctx context.Context, filter model.MaintenanceWindowFilter) ([]model.MaintenanceWindow, int, error)

	// Analytics
	GetInfraAnalytics(ctx context.Context, workspaceID string) (*model.InfraAnalytics, error)
}

type infraRepository struct {
	db *sql.DB
}

// NewInfraRepository creates a SQLite-backed InfraRepository
func NewInfraRepository(db *sql.DB) InfraRepository {
	return &infraRepository{db: db}
}

func (r *infraRepository) CreateCluster(ctx context.Context, c *model.InfraCluster) error {
	query := `
		INSERT INTO infra_clusters (
			id, workspace_id, code, name, cluster_type, provider, environment,
			region, node_count, utilization_pct, health_status, owner_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.WorkspaceID, c.Code, c.Name, c.ClusterType, c.Provider, c.Environment,
		c.Region, c.NodeCount, c.UtilizationPct, c.HealthStatus, c.OwnerID, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrInfraClusterCodeConflict
		}
		return err
	}
	return nil
}

func scanInfraCluster(row interface{ Scan(dest ...any) error }) (*model.InfraCluster, error) {
	var c model.InfraCluster
	var owner sql.NullString
	if err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.Code, &c.Name, &c.ClusterType, &c.Provider, &c.Environment,
		&c.Region, &c.NodeCount, &c.UtilizationPct, &c.HealthStatus, &owner, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	c.OwnerID = owner.String
	return &c, nil
}

func (r *infraRepository) GetClusterByID(ctx context.Context, id string) (*model.InfraCluster, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, cluster_type, provider, environment,
		       region, node_count, utilization_pct, health_status, owner_id, created_at, updated_at
		FROM infra_clusters WHERE id = ?
	`, id)
	c, err := scanInfraCluster(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInfraClusterNotFound
	}
	return c, err
}

func (r *infraRepository) UpdateCluster(ctx context.Context, c *model.InfraCluster) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE infra_clusters
		SET name = ?, node_count = ?, utilization_pct = ?, health_status = ?, owner_id = ?, updated_at = ?
		WHERE id = ?
	`, c.Name, c.NodeCount, c.UtilizationPct, c.HealthStatus, c.OwnerID, c.UpdatedAt, c.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrInfraClusterNotFound
	}
	return nil
}

func (r *infraRepository) DeleteCluster(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM infra_clusters WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrInfraClusterNotFound
	}
	return nil
}

func (r *infraRepository) ListClusters(ctx context.Context, filter model.InfraClusterFilter) ([]model.InfraCluster, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ClusterType != "" {
		where = append(where, "cluster_type = ?")
		args = append(args, filter.ClusterType)
	}
	if filter.Provider != "" {
		where = append(where, "provider = ?")
		args = append(args, filter.Provider)
	}
	if filter.Environment != "" {
		where = append(where, "environment = ?")
		args = append(args, filter.Environment)
	}
	if filter.HealthStatus != "" {
		where = append(where, "health_status = ?")
		args = append(args, filter.HealthStatus)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(region) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM infra_clusters WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, cluster_type, provider, environment,
		       region, node_count, utilization_pct, health_status, owner_id, created_at, updated_at
		FROM infra_clusters WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.InfraCluster, 0)
	for rows.Next() {
		c, err := scanInfraCluster(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *c)
	}
	return result, total, rows.Err()
}

// Maintenance & Analytics stubs
func (r *infraRepository) CreateMaintenance(ctx context.Context, m *model.MaintenanceWindow) error {
	return nil
}
func (r *infraRepository) GetMaintenanceByID(ctx context.Context, id string) (*model.MaintenanceWindow, error) {
	return nil, ErrMaintWindowNotFound
}
func (r *infraRepository) UpdateMaintenance(ctx context.Context, m *model.MaintenanceWindow) error {
	return nil
}
func (r *infraRepository) DeleteMaintenance(ctx context.Context, id string) error {
	return nil
}
func (r *infraRepository) ListMaintenance(ctx context.Context, filter model.MaintenanceWindowFilter) ([]model.MaintenanceWindow, int, error) {
	return nil, 0, nil
}
func (r *infraRepository) GetInfraAnalytics(ctx context.Context, workspaceID string) (*model.InfraAnalytics, error) {
	return &model.InfraAnalytics{}, nil
}
