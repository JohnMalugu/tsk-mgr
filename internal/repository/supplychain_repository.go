package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// SupplyChainRepository defines persistence operations for software supply chain security
type SupplyChainRepository interface {
	CreateArtifact(a *model.SupplyChainArtifact) error
	GetArtifactByID(id string) (*model.SupplyChainArtifact, error)
	ListArtifacts(filter model.SupplyChainArtifactFilter) ([]model.SupplyChainArtifact, int, error)
	UpdateArtifact(a *model.SupplyChainArtifact) error
	DeleteArtifact(id string) error

	CreateSBOM(sbom *model.SBOMDocument) error
	ListSBOMs(filter model.SBOMFilter) ([]model.SBOMDocument, int, error)
	DeleteSBOM(id string) error

	CreateAttestation(att *model.ProvenanceAttestation) error
	GetAttestationByID(id string) (*model.ProvenanceAttestation, error)
	ListAttestations(filter model.AttestationFilter) ([]model.ProvenanceAttestation, int, error)
	MarkAttestationVerified(id string, at time.Time) error
	DeleteAttestation(id string) error

	CreatePolicy(p *model.SupplyChainPolicy) error
	ListPolicies(filter model.SupplyChainPolicyFilter) ([]model.SupplyChainPolicy, int, error)
	DeletePolicy(id string) error

	CreateViolation(v *model.SupplyChainViolation) error
	GetViolationByID(id string) (*model.SupplyChainViolation, error)
	ListViolations(filter model.SupplyChainViolationFilter) ([]model.SupplyChainViolation, int, error)
	UpdateViolation(v *model.SupplyChainViolation) error
	DeleteViolation(id string) error

	GetSupplyChainAnalytics(workspaceID string) (*model.SupplyChainAnalytics, error)
}

type sqliteSupplyChainRepository struct {
	db *sql.DB
}

// NewSupplyChainRepository creates a new SQLite-backed SupplyChainRepository
func NewSupplyChainRepository(db *sql.DB) SupplyChainRepository {
	return &sqliteSupplyChainRepository{db: db}
}

func scanSCArtifact(row interface{ Scan(...any) error }) (*model.SupplyChainArtifact, error) {
	var a model.SupplyChainArtifact
	var reg, owner sql.NullString
	var signedInt int
	err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.Code, &a.Name, &a.Version, &a.ArtifactType,
		&a.DigestSHA256, &reg, &signedInt, &a.SLSALevel, &a.Status, &owner,
		&a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	a.RegistryURL = reg.String
	a.Signed = signedInt != 0
	a.Owner = owner.String
	return &a, nil
}

func (r *sqliteSupplyChainRepository) CreateArtifact(a *model.SupplyChainArtifact) error {
	signedInt := 0
	if a.Signed {
		signedInt = 1
	}
	query := `
		INSERT INTO sc_artifacts (
			id, workspace_id, code, name, version, artifact_type, digest_sha256,
			registry_url, signed, slsa_level, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		a.ID, a.WorkspaceID, a.Code, a.Name, a.Version, a.ArtifactType, a.DigestSHA256,
		a.RegistryURL, signedInt, a.SLSALevel, a.Status, a.Owner, a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *sqliteSupplyChainRepository) GetArtifactByID(id string) (*model.SupplyChainArtifact, error) {
	query := `
		SELECT id, workspace_id, code, name, version, artifact_type, digest_sha256,
		       registry_url, signed, slsa_level, status, owner, created_at, updated_at
		FROM sc_artifacts WHERE id = ?
	`
	a, err := scanSCArtifact(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("supply chain artifact not found: %s", id)
	}
	return a, err
}

func (r *sqliteSupplyChainRepository) ListArtifacts(filter model.SupplyChainArtifactFilter) ([]model.SupplyChainArtifact, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ArtifactType != "" {
		conds = append(conds, "artifact_type = ?")
		args = append(args, filter.ArtifactType)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Signed != nil {
		if *filter.Signed {
			conds = append(conds, "signed = 1")
		} else {
			conds = append(conds, "signed = 0")
		}
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ? OR version LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM sc_artifacts "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, version, artifact_type, digest_sha256,
		       registry_url, signed, slsa_level, status, owner, created_at, updated_at
		FROM sc_artifacts %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SupplyChainArtifact, 0)
	for rows.Next() {
		a, err := scanSCArtifact(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *a)
	}
	return items, total, rows.Err()
}

func (r *sqliteSupplyChainRepository) UpdateArtifact(a *model.SupplyChainArtifact) error {
	a.UpdatedAt = time.Now().UTC()
	signedInt := 0
	if a.Signed {
		signedInt = 1
	}
	query := `
		UPDATE sc_artifacts
		SET signed = ?, slsa_level = ?, status = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, signedInt, a.SLSALevel, a.Status, a.UpdatedAt, a.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supply chain artifact not found: %s", a.ID)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) DeleteArtifact(id string) error {
	res, err := r.db.Exec("DELETE FROM sc_artifacts WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supply chain artifact not found: %s", id)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) CreateSBOM(sbom *model.SBOMDocument) error {
	query := `
		INSERT INTO sc_sboms (
			id, workspace_id, artifact_id, format, spec_version, package_count,
			license_risk_count, generated_by, generated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		sbom.ID, sbom.WorkspaceID, sbom.ArtifactID, sbom.Format, sbom.SpecVersion,
		sbom.PackageCount, sbom.LicenseRiskCount, sbom.GeneratedBy, sbom.GeneratedAt,
	)
	return err
}

func (r *sqliteSupplyChainRepository) ListSBOMs(filter model.SBOMFilter) ([]model.SBOMDocument, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ArtifactID != "" {
		conds = append(conds, "artifact_id = ?")
		args = append(args, filter.ArtifactID)
	}
	if filter.Format != "" {
		conds = append(conds, "format = ?")
		args = append(args, filter.Format)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM sc_sboms "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, artifact_id, format, spec_version, package_count,
		       license_risk_count, generated_by, generated_at
		FROM sc_sboms %s
		ORDER BY generated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	sboms := make([]model.SBOMDocument, 0)
	for rows.Next() {
		var d model.SBOMDocument
		var genBy sql.NullString
		if err := rows.Scan(
			&d.ID, &d.WorkspaceID, &d.ArtifactID, &d.Format, &d.SpecVersion,
			&d.PackageCount, &d.LicenseRiskCount, &genBy, &d.GeneratedAt,
		); err != nil {
			return nil, 0, err
		}
		d.GeneratedBy = genBy.String
		sboms = append(sboms, d)
	}
	return sboms, total, rows.Err()
}

func (r *sqliteSupplyChainRepository) DeleteSBOM(id string) error {
	res, err := r.db.Exec("DELETE FROM sc_sboms WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("SBOM document not found: %s", id)
	}
	return nil
}

func scanSCAttestation(row interface{ Scan(...any) error }) (*model.ProvenanceAttestation, error) {
	var att model.ProvenanceAttestation
	var repo, commit sql.NullString
	var verInt int
	var verAt sql.NullTime
	err := row.Scan(
		&att.ID, &att.WorkspaceID, &att.ArtifactID, &att.BuilderID, &repo, &commit,
		&att.PredicateType, &verInt, &verAt, &att.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	att.SourceRepo = repo.String
	att.SourceCommit = commit.String
	att.Verified = verInt != 0
	if verAt.Valid {
		t := verAt.Time
		att.VerifiedAt = &t
	}
	return &att, nil
}

func (r *sqliteSupplyChainRepository) CreateAttestation(att *model.ProvenanceAttestation) error {
	verInt := 0
	if att.Verified {
		verInt = 1
	}
	query := `
		INSERT INTO sc_attestations (
			id, workspace_id, artifact_id, builder_id, source_repo, source_commit,
			predicate_type, verified, verified_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		att.ID, att.WorkspaceID, att.ArtifactID, att.BuilderID, att.SourceRepo,
		att.SourceCommit, att.PredicateType, verInt, att.VerifiedAt, att.CreatedAt,
	)
	return err
}

func (r *sqliteSupplyChainRepository) GetAttestationByID(id string) (*model.ProvenanceAttestation, error) {
	query := `
		SELECT id, workspace_id, artifact_id, builder_id, source_repo, source_commit,
		       predicate_type, verified, verified_at, created_at
		FROM sc_attestations WHERE id = ?
	`
	att, err := scanSCAttestation(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("provenance attestation not found: %s", id)
	}
	return att, err
}

func (r *sqliteSupplyChainRepository) ListAttestations(filter model.AttestationFilter) ([]model.ProvenanceAttestation, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ArtifactID != "" {
		conds = append(conds, "artifact_id = ?")
		args = append(args, filter.ArtifactID)
	}
	if filter.Verified != nil {
		if *filter.Verified {
			conds = append(conds, "verified = 1")
		} else {
			conds = append(conds, "verified = 0")
		}
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM sc_attestations "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, artifact_id, builder_id, source_repo, source_commit,
		       predicate_type, verified, verified_at, created_at
		FROM sc_attestations %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	atts := make([]model.ProvenanceAttestation, 0)
	for rows.Next() {
		a, err := scanSCAttestation(rows)
		if err != nil {
			return nil, 0, err
		}
		atts = append(atts, *a)
	}
	return atts, total, rows.Err()
}

func (r *sqliteSupplyChainRepository) MarkAttestationVerified(id string, at time.Time) error {
	res, err := r.db.Exec(`UPDATE sc_attestations SET verified = 1, verified_at = ? WHERE id = ?`, at, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("provenance attestation not found: %s", id)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) DeleteAttestation(id string) error {
	res, err := r.db.Exec("DELETE FROM sc_attestations WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("provenance attestation not found: %s", id)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) CreatePolicy(p *model.SupplyChainPolicy) error {
	enInt := 0
	if p.Enabled {
		enInt = 1
	}
	query := `
		INSERT INTO sc_policies (
			id, workspace_id, name, policy_type, rule_expr, enforcement, enabled, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		p.ID, p.WorkspaceID, p.Name, p.PolicyType, p.RuleExpr, p.Enforcement, enInt, p.CreatedAt, p.UpdatedAt,
	)
	return err
}

func (r *sqliteSupplyChainRepository) ListPolicies(filter model.SupplyChainPolicyFilter) ([]model.SupplyChainPolicy, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PolicyType != "" {
		conds = append(conds, "policy_type = ?")
		args = append(args, filter.PolicyType)
	}
	if filter.Enforcement != "" {
		conds = append(conds, "enforcement = ?")
		args = append(args, filter.Enforcement)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM sc_policies "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, name, policy_type, rule_expr, enforcement, enabled, created_at, updated_at
		FROM sc_policies %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	policies := make([]model.SupplyChainPolicy, 0)
	for rows.Next() {
		var p model.SupplyChainPolicy
		var enInt int
		if err := rows.Scan(
			&p.ID, &p.WorkspaceID, &p.Name, &p.PolicyType, &p.RuleExpr, &p.Enforcement,
			&enInt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		p.Enabled = enInt != 0
		policies = append(policies, p)
	}
	return policies, total, rows.Err()
}

func (r *sqliteSupplyChainRepository) DeletePolicy(id string) error {
	res, err := r.db.Exec("DELETE FROM sc_policies WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supply chain policy not found: %s", id)
	}
	return nil
}

func scanSCViolation(row interface{ Scan(...any) error }) (*model.SupplyChainViolation, error) {
	var v model.SupplyChainViolation
	var polID, pkg, res sql.NullString
	var resolved sql.NullTime
	err := row.Scan(
		&v.ID, &v.WorkspaceID, &v.ArtifactID, &polID, &v.Severity, &pkg,
		&v.Description, &v.Status, &res, &v.DetectedAt, &resolved, &v.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	v.PolicyID = polID.String
	v.PackageName = pkg.String
	v.Resolution = res.String
	if resolved.Valid {
		t := resolved.Time
		v.ResolvedAt = &t
	}
	return &v, nil
}

func (r *sqliteSupplyChainRepository) CreateViolation(v *model.SupplyChainViolation) error {
	query := `
		INSERT INTO sc_violations (
			id, workspace_id, artifact_id, policy_id, severity, package_name,
			description, status, resolution, detected_at, resolved_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		v.ID, v.WorkspaceID, v.ArtifactID, v.PolicyID, v.Severity, v.PackageName,
		v.Description, v.Status, v.Resolution, v.DetectedAt, v.ResolvedAt, v.UpdatedAt,
	)
	return err
}

func (r *sqliteSupplyChainRepository) GetViolationByID(id string) (*model.SupplyChainViolation, error) {
	query := `
		SELECT id, workspace_id, artifact_id, policy_id, severity, package_name,
		       description, status, resolution, detected_at, resolved_at, updated_at
		FROM sc_violations WHERE id = ?
	`
	v, err := scanSCViolation(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("supply chain violation not found: %s", id)
	}
	return v, err
}

func (r *sqliteSupplyChainRepository) ListViolations(filter model.SupplyChainViolationFilter) ([]model.SupplyChainViolation, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ArtifactID != "" {
		conds = append(conds, "artifact_id = ?")
		args = append(args, filter.ArtifactID)
	}
	if filter.Severity != "" {
		conds = append(conds, "severity = ?")
		args = append(args, filter.Severity)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM sc_violations "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, artifact_id, policy_id, severity, package_name,
		       description, status, resolution, detected_at, resolved_at, updated_at
		FROM sc_violations %s
		ORDER BY detected_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	viols := make([]model.SupplyChainViolation, 0)
	for rows.Next() {
		v, err := scanSCViolation(rows)
		if err != nil {
			return nil, 0, err
		}
		viols = append(viols, *v)
	}
	return viols, total, rows.Err()
}

func (r *sqliteSupplyChainRepository) UpdateViolation(v *model.SupplyChainViolation) error {
	v.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE sc_violations
		SET status = ?, resolution = ?, resolved_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, v.Status, v.Resolution, v.ResolvedAt, v.UpdatedAt, v.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supply chain violation not found: %s", v.ID)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) DeleteViolation(id string) error {
	res, err := r.db.Exec("DELETE FROM sc_violations WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("supply chain violation not found: %s", id)
	}
	return nil
}

func (r *sqliteSupplyChainRepository) GetSupplyChainAnalytics(workspaceID string) (*model.SupplyChainAnalytics, error) {
	a := &model.SupplyChainAnalytics{
		WorkspaceID:           workspaceID,
		ArtifactTypeBreakdown: make(map[string]int),
		EvaluatedAt:           time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_artifacts WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalArtifacts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_artifacts WHERE workspace_id = ? AND status = 'verified'`, workspaceID).Scan(&a.VerifiedArtifacts)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_artifacts WHERE workspace_id = ? AND status = 'quarantined'`, workspaceID).Scan(&a.QuarantinedArtifacts)

	var signedCnt int
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_artifacts WHERE workspace_id = ? AND signed = 1`, workspaceID).Scan(&signedCnt)
	if a.TotalArtifacts > 0 {
		a.SignedCoveragePct = (float64(signedCnt) / float64(a.TotalArtifacts)) * 100.0
	}

	var avgSLSA sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(slsa_level) FROM sc_artifacts WHERE workspace_id = ?`, workspaceID).Scan(&avgSLSA)
	if avgSLSA.Valid {
		a.AvgSLSALevel = avgSLSA.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_sboms WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSBOMs)
	var sumPkgs sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(package_count) FROM sc_sboms WHERE workspace_id = ?`, workspaceID).Scan(&sumPkgs)
	if sumPkgs.Valid {
		a.TotalTrackedPackages = int(sumPkgs.Int64)
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_attestations WHERE workspace_id = ? AND verified = 1`, workspaceID).Scan(&a.VerifiedAttestations)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_policies WHERE workspace_id = ? AND enabled = 1`, workspaceID).Scan(&a.ActivePolicies)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_violations WHERE workspace_id = ? AND status = 'open'`, workspaceID).Scan(&a.OpenViolations)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM sc_violations WHERE workspace_id = ? AND status = 'remediated'`, workspaceID).Scan(&a.RemediatedViolations)

	rows, err := r.db.Query(`SELECT artifact_type, COUNT(*) FROM sc_artifacts WHERE workspace_id = ? GROUP BY artifact_type`, workspaceID)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var v int
			if scanErr := rows.Scan(&k, &v); scanErr == nil {
				a.ArtifactTypeBreakdown[k] = v
			}
		}
	}

	// Composite SupplyChainTrustIndex (0-100): signed coverage (50%) + SLSA level (30%) + clean violation posture (20%)
	slsaScore := (a.AvgSLSALevel / 4.0) * 100.0
	violPenalty := float64(a.OpenViolations) * 5.0
	cleanScore := 100.0 - violPenalty
	if cleanScore < 0 {
		cleanScore = 0
	}
	trust := (a.SignedCoveragePct * 0.5) + (slsaScore * 0.3) + (cleanScore * 0.2)
	if trust < 0 {
		trust = 0
	}
	if trust > 100 {
		trust = 100
	}
	a.SupplyChainTrustIndex = trust

	return a, nil
}
