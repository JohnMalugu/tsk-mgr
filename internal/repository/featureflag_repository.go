package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// FeatureFlagRepository defines persistence operations for feature flags, rules, evaluations, and experiments
type FeatureFlagRepository interface {
	CreateFlag(flag *model.FeatureFlag) error
	GetFlagByID(id string) (*model.FeatureFlag, error)
	ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error)
	UpdateFlag(flag *model.FeatureFlag) error
	DeleteFlag(id string) error
}

type sqliteFeatureFlagRepository struct {
	db *sql.DB
}

// NewFeatureFlagRepository creates a new SQLite-backed FeatureFlagRepository
func NewFeatureFlagRepository(db *sql.DB) FeatureFlagRepository {
	return &sqliteFeatureFlagRepository{db: db}
}

func scanFeatureFlag(row interface{ Scan(...any) error }) (*model.FeatureFlag, error) {
	var f model.FeatureFlag
	var desc, owner, tags sql.NullString
	var enabledInt int
	err := row.Scan(
		&f.ID, &f.WorkspaceID, &f.Key, &f.Name, &desc,
		&f.FlagType, &f.DefaultValue, &enabledInt, &f.Environment,
		&f.RolloutPercentage, &owner, &tags, &f.Status,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	f.Description = desc.String
	f.Enabled = enabledInt != 0
	f.Owner = owner.String
	f.Tags = tags.String
	return &f, nil
}

func (r *sqliteFeatureFlagRepository) CreateFlag(flag *model.FeatureFlag) error {
	enabledInt := 0
	if flag.Enabled {
		enabledInt = 1
	}
	query := `
		INSERT INTO feature_flags (
			id, workspace_id, flag_key, name, description, flag_type, default_value,
			enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		flag.ID, flag.WorkspaceID, flag.Key, flag.Name, flag.Description,
		flag.FlagType, flag.DefaultValue, enabledInt, flag.Environment,
		flag.RolloutPercentage, flag.Owner, flag.Tags, flag.Status,
		flag.CreatedAt, flag.UpdatedAt,
	)
	return err
}

func (r *sqliteFeatureFlagRepository) GetFlagByID(id string) (*model.FeatureFlag, error) {
	query := `
		SELECT id, workspace_id, flag_key, name, description, flag_type, default_value,
		       enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		FROM feature_flags WHERE id = ?
	`
	flag, err := scanFeatureFlag(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("feature flag not found: %s", id)
	}
	return flag, err
}

func (r *sqliteFeatureFlagRepository) ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Environment != "" {
		conds = append(conds, "environment = ?")
		args = append(args, filter.Environment)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Enabled != nil {
		if *filter.Enabled {
			conds = append(conds, "enabled = 1")
		} else {
			conds = append(conds, "enabled = 0")
		}
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR flag_key LIKE ? OR description LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM feature_flags "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, flag_key, name, description, flag_type, default_value,
		       enabled, environment, rollout_percentage, owner, tags, status, created_at, updated_at
		FROM feature_flags %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	flags := make([]model.FeatureFlag, 0)
	for rows.Next() {
		f, err := scanFeatureFlag(rows)
		if err != nil {
			return nil, 0, err
		}
		flags = append(flags, *f)
	}
	return flags, total, rows.Err()
}

func (r *sqliteFeatureFlagRepository) UpdateFlag(flag *model.FeatureFlag) error {
	flag.UpdatedAt = time.Now().UTC()
	enabledInt := 0
	if flag.Enabled {
		enabledInt = 1
	}
	query := `
		UPDATE feature_flags
		SET name = ?, description = ?, default_value = ?, enabled = ?,
		    environment = ?, rollout_percentage = ?, owner = ?, tags = ?,
		    status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		flag.Name, flag.Description, flag.DefaultValue, enabledInt,
		flag.Environment, flag.RolloutPercentage, flag.Owner, flag.Tags,
		flag.Status, flag.UpdatedAt, flag.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("feature flag not found: %s", flag.ID)
	}
	return nil
}

func (r *sqliteFeatureFlagRepository) DeleteFlag(id string) error {
	res, err := r.db.Exec("DELETE FROM feature_flags WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("feature flag not found: %s", id)
	}
	return nil
}
