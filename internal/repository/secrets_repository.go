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

	CreateCertificate(cert *model.TLSCertificate) error
	GetCertificateByID(id string) (*model.TLSCertificate, error)
	ListCertificates(filter model.TLSCertificateFilter) ([]model.TLSCertificate, int, error)
	UpdateCertificate(cert *model.TLSCertificate) error
	DeleteCertificate(id string) error

	RecordAccessLog(log *model.SecretAccessLog) error
	ListAccessLogs(filter model.SecretAccessLogFilter) ([]model.SecretAccessLog, int, error)

	GetSecretsAnalytics(workspaceID string) (*model.SecretsAnalytics, error)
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

func scanTLSCertificate(row interface{ Scan(...any) error }) (*model.TLSCertificate, error) {
	var c model.TLSCertificate
	var autoRenewInt int
	var owner sql.NullString
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.Domain, &c.Issuer, &c.Fingerprint,
		&c.KeyAlgo, &autoRenewInt, &c.NotBefore, &c.NotAfter,
		&c.Status, &owner, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.AutoRenew = autoRenewInt != 0
	c.Owner = owner.String
	return &c, nil
}

func (r *sqliteSecretsRepository) CreateCertificate(cert *model.TLSCertificate) error {
	arInt := 0
	if cert.AutoRenew {
		arInt = 1
	}
	query := `
		INSERT INTO vault_certificates (
			id, workspace_id, domain, issuer, fingerprint, key_algo, auto_renew,
			not_before, not_after, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		cert.ID, cert.WorkspaceID, cert.Domain, cert.Issuer, cert.Fingerprint,
		cert.KeyAlgo, arInt, cert.NotBefore, cert.NotAfter,
		cert.Status, cert.Owner, cert.CreatedAt, cert.UpdatedAt,
	)
	return err
}

func (r *sqliteSecretsRepository) GetCertificateByID(id string) (*model.TLSCertificate, error) {
	query := `
		SELECT id, workspace_id, domain, issuer, fingerprint, key_algo, auto_renew,
		       not_before, not_after, status, owner, created_at, updated_at
		FROM vault_certificates WHERE id = ?
	`
	c, err := scanTLSCertificate(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("certificate not found: %s", id)
	}
	return c, err
}

func (r *sqliteSecretsRepository) ListCertificates(filter model.TLSCertificateFilter) ([]model.TLSCertificate, int, error) {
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
	if filter.Domain != "" {
		conds = append(conds, "domain LIKE ?")
		args = append(args, "%"+filter.Domain+"%")
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM vault_certificates "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, domain, issuer, fingerprint, key_algo, auto_renew,
		       not_before, not_after, status, owner, created_at, updated_at
		FROM vault_certificates %s
		ORDER BY not_after ASC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	certs := make([]model.TLSCertificate, 0)
	for rows.Next() {
		c, err := scanTLSCertificate(rows)
		if err != nil {
			return nil, 0, err
		}
		certs = append(certs, *c)
	}
	return certs, total, rows.Err()
}

func (r *sqliteSecretsRepository) UpdateCertificate(cert *model.TLSCertificate) error {
	cert.UpdatedAt = time.Now().UTC()
	arInt := 0
	if cert.AutoRenew {
		arInt = 1
	}
	query := `
		UPDATE vault_certificates
		SET fingerprint = ?, auto_renew = ?, not_before = ?, not_after = ?, status = ?, owner = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(
		query,
		cert.Fingerprint, arInt, cert.NotBefore, cert.NotAfter, cert.Status, cert.Owner, cert.UpdatedAt, cert.ID,
	)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("certificate not found: %s", cert.ID)
	}
	return nil
}

func (r *sqliteSecretsRepository) DeleteCertificate(id string) error {
	res, err := r.db.Exec("DELETE FROM vault_certificates WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("certificate not found: %s", id)
	}
	return nil
}

func (r *sqliteSecretsRepository) RecordAccessLog(log *model.SecretAccessLog) error {
	query := `
		INSERT INTO vault_access_logs (
			id, workspace_id, resource_id, action, actor, detail, occurred_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		log.ID, log.WorkspaceID, log.ResourceID, log.Action, log.Actor, log.Detail, log.OccurredAt,
	)
	return err
}

func (r *sqliteSecretsRepository) ListAccessLogs(filter model.SecretAccessLogFilter) ([]model.SecretAccessLog, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ResourceID != "" {
		conds = append(conds, "resource_id = ?")
		args = append(args, filter.ResourceID)
	}
	if filter.Action != "" {
		conds = append(conds, "action = ?")
		args = append(args, filter.Action)
	}
	if filter.Actor != "" {
		conds = append(conds, "actor = ?")
		args = append(args, filter.Actor)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM vault_access_logs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, resource_id, action, actor, detail, occurred_at
		FROM vault_access_logs %s
		ORDER BY occurred_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	logs := make([]model.SecretAccessLog, 0)
	for rows.Next() {
		var l model.SecretAccessLog
		var detail sql.NullString
		if err := rows.Scan(
			&l.ID, &l.WorkspaceID, &l.ResourceID, &l.Action, &l.Actor, &detail, &l.OccurredAt,
		); err != nil {
			return nil, 0, err
		}
		l.Detail = detail.String
		logs = append(logs, l)
	}
	return logs, total, rows.Err()
}

func (r *sqliteSecretsRepository) GetSecretsAnalytics(workspaceID string) (*model.SecretsAnalytics, error) {
	now := time.Now().UTC()
	soon := now.AddDate(0, 0, 30)

	a := &model.SecretsAnalytics{
		WorkspaceID:   workspaceID,
		TypeBreakdown: make(map[string]int),
		EvaluatedAt:   now,
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_secrets WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSecrets)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_secrets WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveSecrets)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_secrets WHERE workspace_id = ? AND status = 'revoked'`, workspaceID).Scan(&a.RevokedSecrets)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_secrets WHERE workspace_id = ? AND status = 'active' AND next_rotation_at IS NOT NULL AND next_rotation_at < ?`, workspaceID, now).Scan(&a.RotationOverdueCount)

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_certificates WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalCertificates)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_certificates WHERE workspace_id = ? AND status != 'revoked' AND not_after >= ? AND not_after <= ?`, workspaceID, now, soon).Scan(&a.ExpiringSoonCerts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_certificates WHERE workspace_id = ? AND status != 'revoked' AND not_after < ?`, workspaceID, now).Scan(&a.ExpiredCerts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM vault_access_logs WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalAccessEvents)

	rows, err := r.db.Query(`SELECT secret_type, COUNT(*) FROM vault_secrets WHERE workspace_id = ? GROUP BY secret_type`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st string
			var cnt int
			if scanErr := rows.Scan(&st, &cnt); scanErr == nil {
				a.TypeBreakdown[st] = cnt
			}
		}
	}

	// SecretsHygieneScore (0-100): penalize overdue rotations, expired certs, and expiring-soon certs
	score := 100.0
	score -= float64(a.RotationOverdueCount) * 10.0
	score -= float64(a.ExpiredCerts) * 20.0
	score -= float64(a.ExpiringSoonCerts) * 5.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.SecretsHygieneScore = score

	return a, nil
}
