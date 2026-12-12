package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// SecretsRepository defines persistence operations for the enterprise secrets vault
type SecretsRepository interface {
	CreateSecret(sec *model.ManagedSecret) error
	GetSecretByID(id string) (*model.ManagedSecret, error)
	ListSecrets(filter model.ManagedSecretFilter) ([]model.ManagedSecret, int, error)
	UpdateSecret(sec *model.ManagedSecret) error
	DeleteSecret(id string) error

	CreateSecretVersion(v *model.SecretVersion) error
	ListSecretVersions(secretID string) ([]model.SecretVersion, error)
}

type sqliteSecretsRepository struct {
	db *sql.DB
}

// NewSecretsRepository creates a new SQLite-backed SecretsRepository
func NewSecretsRepository(db *sql.DB) SecretsRepository {
	return &sqliteSecretsRepository{db: db}
}

func scanManagedSecret(row interface{ Scan(...any) error }) (*model.ManagedSecret, error) {
	var s model.ManagedSecret
	var desc, owner sql.NullString
	var lastRot, nextRot sql.NullTime
	err := row.Scan(
		&s.ID, &s.WorkspaceID, &s.Path, &s.Name, &desc, &s.SecretType,
		&s.Environment, &s.CurrentVersion, &s.ChecksumSHA256, &s.RotationIntervalDays,
		&lastRot, &nextRot, &s.Status, &owner, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	s.Description = desc.String
	s.Owner = owner.String
	if lastRot.Valid {
		t := lastRot.Time
		s.LastRotatedAt = &t
	}
	if nextRot.Valid {
		t := nextRot.Time
		s.NextRotationAt = &t
	}
	return &s, nil
}

func (r *sqliteSecretsRepository) CreateSecret(sec *model.ManagedSecret) error {
	query := `
		INSERT INTO vault_secrets (
			id, workspace_id, path, name, description, secret_type, environment,
			current_version, checksum_sha256, rotation_interval_days,
			last_rotated_at, next_rotation_at, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		sec.ID, sec.WorkspaceID, sec.Path, sec.Name, sec.Description, sec.SecretType,
		sec.Environment, sec.CurrentVersion, sec.ChecksumSHA256, sec.RotationIntervalDays,
		sec.LastRotatedAt, sec.NextRotationAt, sec.Status, sec.Owner,
		sec.CreatedAt, sec.UpdatedAt,
	)
	return err
}

func (r *sqliteSecretsRepository) GetSecretByID(id string) (*model.ManagedSecret, error) {
	query := `
		SELECT id, workspace_id, path, name, description, secret_type, environment,
		       current_version, checksum_sha256, rotation_interval_days,
		       last_rotated_at, next_rotation_at, status, owner, created_at, updated_at
		FROM vault_secrets WHERE id = ?
	`
	sec, err := scanManagedSecret(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("managed secret not found: %s", id)
	}
	return sec, err
}

func (r *sqliteSecretsRepository) ListSecrets(filter model.ManagedSecretFilter) ([]model.ManagedSecret, int, error) {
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
	if filter.SecretType != "" {
		conds = append(conds, "secret_type = ?")
		args = append(args, filter.SecretType)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR path LIKE ? OR owner LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM vault_secrets "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, path, name, description, secret_type, environment,
		       current_version, checksum_sha256, rotation_interval_days,
		       last_rotated_at, next_rotation_at, status, owner, created_at, updated_at
		FROM vault_secrets %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	secrets := make([]model.ManagedSecret, 0)
	for rows.Next() {
		s, err := scanManagedSecret(rows)
		if err != nil {
			return nil, 0, err
		}
		secrets = append(secrets, *s)
	}
	return secrets, total, rows.Err()
}

func (r *sqliteSecretsRepository) UpdateSecret(sec *model.ManagedSecret) error {
	sec.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE vault_secrets
		SET name = ?, description = ?, environment = ?, current_version = ?,
		    checksum_sha256 = ?, rotation_interval_days = ?, last_rotated_at = ?,
		    next_rotation_at = ?, status = ?, owner = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		sec.Name, sec.Description, sec.Environment, sec.CurrentVersion,
		sec.ChecksumSHA256, sec.RotationIntervalDays, sec.LastRotatedAt,
		sec.NextRotationAt, sec.Status, sec.Owner, sec.UpdatedAt, sec.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("managed secret not found: %s", sec.ID)
	}
	return nil
}

func (r *sqliteSecretsRepository) DeleteSecret(id string) error {
	res, err := r.db.Exec("DELETE FROM vault_secrets WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("managed secret not found: %s", id)
	}
	return nil
}

func (r *sqliteSecretsRepository) CreateSecretVersion(v *model.SecretVersion) error {
	query := `
		INSERT INTO vault_secret_versions (
			id, workspace_id, secret_id, version_number, checksum_sha256, rotated_by, change_note, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		v.ID, v.WorkspaceID, v.SecretID, v.VersionNumber, v.ChecksumSHA256,
		v.RotatedBy, v.ChangeNote, v.CreatedAt,
	)
	return err
}

func (r *sqliteSecretsRepository) ListSecretVersions(secretID string) ([]model.SecretVersion, error) {
	query := `
		SELECT id, workspace_id, secret_id, version_number, checksum_sha256, rotated_by, change_note, created_at
		FROM vault_secret_versions
		WHERE secret_id = ?
		ORDER BY version_number DESC
	`
	rows, err := r.db.Query(query, secretID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	versions := make([]model.SecretVersion, 0)
	for rows.Next() {
		var v model.SecretVersion
		var rotBy, note sql.NullString
		if err := rows.Scan(
			&v.ID, &v.WorkspaceID, &v.SecretID, &v.VersionNumber,
			&v.ChecksumSHA256, &rotBy, &note, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		v.RotatedBy = rotBy.String
		v.ChangeNote = note.String
		versions = append(versions, v)
	}
	return versions, rows.Err()
}
