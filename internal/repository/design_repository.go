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
	ErrDesignPackageNotFound     = errors.New("service design package not found")
	ErrDesignPackageCodeConflict = errors.New("service design package with this code already exists")
	ErrDesignRequirementNotFound = errors.New("design requirement not found")
	ErrORRCheckNotFound          = errors.New("operational readiness check not found")
)

// DesignRepository defines persistence operations for ITIL 4 Service Design
type DesignRepository interface {
	// Service Design Packages (SDPs)
	CreatePackage(ctx context.Context, pkg *model.ServiceDesignPackage) error
	GetPackageByID(ctx context.Context, id string) (*model.ServiceDesignPackage, error)
	GetPackageByCode(ctx context.Context, workspaceID, code string) (*model.ServiceDesignPackage, error)
	UpdatePackage(ctx context.Context, pkg *model.ServiceDesignPackage) error
	DeletePackage(ctx context.Context, id string) error
	ListPackages(ctx context.Context, filter model.DesignPackageFilter) ([]model.ServiceDesignPackage, int, error)

	// Non-Functional Requirements (NFRs)
	CreateRequirement(ctx context.Context, req *model.DesignRequirement) error
	GetRequirementByID(ctx context.Context, id string) (*model.DesignRequirement, error)
	UpdateRequirement(ctx context.Context, req *model.DesignRequirement) error
	DeleteRequirement(ctx context.Context, id string) error
	ListRequirements(ctx context.Context, filter model.DesignRequirementFilter) ([]model.DesignRequirement, int, error)

	// Operational Readiness Checks (ORRs)
	CreateORRCheck(ctx context.Context, chk *model.OperationalReadinessCheck) error
	GetORRCheckByID(ctx context.Context, id string) (*model.OperationalReadinessCheck, error)
	UpdateORRCheck(ctx context.Context, chk *model.OperationalReadinessCheck) error
	DeleteORRCheck(ctx context.Context, id string) error
	ListORRChecks(ctx context.Context, filter model.ORRCheckFilter) ([]model.OperationalReadinessCheck, int, error)

	// Analytics
	GetDesignAnalytics(ctx context.Context, workspaceID string) (*model.DesignAnalytics, error)
}

type designRepository struct {
	db *sql.DB
}

// NewDesignRepository creates a SQLite-backed DesignRepository
func NewDesignRepository(db *sql.DB) DesignRepository {
	return &designRepository{db: db}
}

// CreatePackage inserts a new Service Design Package (SDP)
func (r *designRepository) CreatePackage(ctx context.Context, pkg *model.ServiceDesignPackage) error {
	query := `
		INSERT INTO design_packages (
			id, workspace_id, code, name, description, package_type, service_tier,
			owner_id, status, target_go_live, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		pkg.ID, pkg.WorkspaceID, pkg.Code, pkg.Name, pkg.Description, pkg.PackageType,
		pkg.ServiceTier, pkg.OwnerID, pkg.Status, pkg.TargetGoLive, pkg.CreatedAt, pkg.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrDesignPackageCodeConflict
		}
		return err
	}
	return nil
}

func scanDesignPackage(row interface{ Scan(dest ...any) error }) (*model.ServiceDesignPackage, error) {
	var pkg model.ServiceDesignPackage
	var desc, owner sql.NullString
	var goLive sql.NullTime
	if err := row.Scan(
		&pkg.ID, &pkg.WorkspaceID, &pkg.Code, &pkg.Name, &desc, &pkg.PackageType,
		&pkg.ServiceTier, &owner, &pkg.Status, &goLive, &pkg.CreatedAt, &pkg.UpdatedAt,
	); err != nil {
		return nil, err
	}
	pkg.Description = desc.String
	pkg.OwnerID = owner.String
	if goLive.Valid {
		t := goLive.Time
		pkg.TargetGoLive = &t
	}
	return &pkg, nil
}

// GetPackageByID fetches an SDP by ID
func (r *designRepository) GetPackageByID(ctx context.Context, id string) (*model.ServiceDesignPackage, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, package_type, service_tier,
		       owner_id, status, target_go_live, created_at, updated_at
		FROM design_packages WHERE id = ?
	`, id)
	pkg, err := scanDesignPackage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDesignPackageNotFound
	}
	return pkg, err
}

// GetPackageByCode fetches an SDP by workspace and code
func (r *designRepository) GetPackageByCode(ctx context.Context, workspaceID, code string) (*model.ServiceDesignPackage, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, package_type, service_tier,
		       owner_id, status, target_go_live, created_at, updated_at
		FROM design_packages WHERE workspace_id = ? AND code = ?
	`, workspaceID, code)
	pkg, err := scanDesignPackage(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDesignPackageNotFound
	}
	return pkg, err
}

// UpdatePackage updates an existing SDP
func (r *designRepository) UpdatePackage(ctx context.Context, pkg *model.ServiceDesignPackage) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE design_packages
		SET name = ?, description = ?, service_tier = ?, owner_id = ?,
		    status = ?, target_go_live = ?, updated_at = ?
		WHERE id = ?
	`, pkg.Name, pkg.Description, pkg.ServiceTier, pkg.OwnerID, pkg.Status, pkg.TargetGoLive, pkg.UpdatedAt, pkg.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDesignPackageNotFound
	}
	return nil
}

// DeletePackage deletes an SDP by ID
func (r *designRepository) DeletePackage(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM design_packages WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDesignPackageNotFound
	}
	return nil
}

// ListPackages queries SDPs with filtering and pagination
func (r *designRepository) ListPackages(ctx context.Context, filter model.DesignPackageFilter) ([]model.ServiceDesignPackage, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PackageType != "" {
		where = append(where, "package_type = ?")
		args = append(args, filter.PackageType)
	}
	if filter.ServiceTier != "" {
		where = append(where, "service_tier = ?")
		args = append(args, filter.ServiceTier)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM design_packages WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, package_type, service_tier,
		       owner_id, status, target_go_live, created_at, updated_at
		FROM design_packages WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ServiceDesignPackage, 0)
	for rows.Next() {
		pkg, err := scanDesignPackage(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *pkg)
	}
	return result, total, rows.Err()
}

// CreateRequirement inserts a new NFR DesignRequirement
func (r *designRepository) CreateRequirement(ctx context.Context, req *model.DesignRequirement) error {
	query := `
		INSERT INTO design_requirements (
			id, workspace_id, package_id, category, title, acceptance_criteria,
			priority, status, verified_by, verified_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		req.ID, req.WorkspaceID, req.PackageID, req.Category, req.Title, req.AcceptanceCriteria,
		req.Priority, req.Status, req.VerifiedBy, req.VerifiedAt, req.CreatedAt, req.UpdatedAt,
	)
	return err
}

func scanDesignRequirement(row interface{ Scan(dest ...any) error }) (*model.DesignRequirement, error) {
	var req model.DesignRequirement
	var verifiedBy sql.NullString
	var verifiedAt sql.NullTime
	if err := row.Scan(
		&req.ID, &req.WorkspaceID, &req.PackageID, &req.Category, &req.Title, &req.AcceptanceCriteria,
		&req.Priority, &req.Status, &verifiedBy, &verifiedAt, &req.CreatedAt, &req.UpdatedAt,
	); err != nil {
		return nil, err
	}
	req.VerifiedBy = verifiedBy.String
	if verifiedAt.Valid {
		t := verifiedAt.Time
		req.VerifiedAt = &t
	}
	return &req, nil
}

// GetRequirementByID fetches an NFR requirement by ID
func (r *designRepository) GetRequirementByID(ctx context.Context, id string) (*model.DesignRequirement, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, package_id, category, title, acceptance_criteria,
		       priority, status, verified_by, verified_at, created_at, updated_at
		FROM design_requirements WHERE id = ?
	`, id)
	req, err := scanDesignRequirement(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDesignRequirementNotFound
	}
	return req, err
}

// UpdateRequirement updates an existing NFR requirement
func (r *designRepository) UpdateRequirement(ctx context.Context, req *model.DesignRequirement) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE design_requirements
		SET title = ?, acceptance_criteria = ?, priority = ?, status = ?,
		    verified_by = ?, verified_at = ?, updated_at = ?
		WHERE id = ?
	`, req.Title, req.AcceptanceCriteria, req.Priority, req.Status,
		req.VerifiedBy, req.VerifiedAt, req.UpdatedAt, req.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDesignRequirementNotFound
	}
	return nil
}

// DeleteRequirement deletes an NFR requirement by ID
func (r *designRepository) DeleteRequirement(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM design_requirements WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrDesignRequirementNotFound
	}
	return nil
}

// ListRequirements queries NFR requirements with filtering and pagination
func (r *designRepository) ListRequirements(ctx context.Context, filter model.DesignRequirementFilter) ([]model.DesignRequirement, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PackageID != "" {
		where = append(where, "package_id = ?")
		args = append(args, filter.PackageID)
	}
	if filter.Category != "" {
		where = append(where, "category = ?")
		args = append(args, filter.Category)
	}
	if filter.Priority != "" {
		where = append(where, "priority = ?")
		args = append(args, filter.Priority)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM design_requirements WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, package_id, category, title, acceptance_criteria,
		       priority, status, verified_by, verified_at, created_at, updated_at
		FROM design_requirements WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.DesignRequirement, 0)
	for rows.Next() {
		req, err := scanDesignRequirement(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *req)
	}
	return result, total, rows.Err()
}

// CreateORRCheck inserts a new Operational Readiness Review check
func (r *designRepository) CreateORRCheck(ctx context.Context, chk *model.OperationalReadinessCheck) error {
	query := `
		INSERT INTO design_readiness_checks (
			id, workspace_id, package_id, check_area, title, owner_id,
			status, evidence_url, notes, checked_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		chk.ID, chk.WorkspaceID, chk.PackageID, chk.CheckArea, chk.Title, chk.OwnerID,
		chk.Status, chk.EvidenceURL, chk.Notes, chk.CheckedAt, chk.CreatedAt, chk.UpdatedAt,
	)
	return err
}

func scanORRCheck(row interface{ Scan(dest ...any) error }) (*model.OperationalReadinessCheck, error) {
	var chk model.OperationalReadinessCheck
	var owner, evidence, notes sql.NullString
	var checkedAt sql.NullTime
	if err := row.Scan(
		&chk.ID, &chk.WorkspaceID, &chk.PackageID, &chk.CheckArea, &chk.Title, &owner,
		&chk.Status, &evidence, &notes, &checkedAt, &chk.CreatedAt, &chk.UpdatedAt,
	); err != nil {
		return nil, err
	}
	chk.OwnerID = owner.String
	chk.EvidenceURL = evidence.String
	chk.Notes = notes.String
	if checkedAt.Valid {
		t := checkedAt.Time
		chk.CheckedAt = &t
	}
	return &chk, nil
}

// GetORRCheckByID fetches an ORR check by ID
func (r *designRepository) GetORRCheckByID(ctx context.Context, id string) (*model.OperationalReadinessCheck, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, package_id, check_area, title, owner_id,
		       status, evidence_url, notes, checked_at, created_at, updated_at
		FROM design_readiness_checks WHERE id = ?
	`, id)
	chk, err := scanORRCheck(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrORRCheckNotFound
	}
	return chk, err
}

// UpdateORRCheck updates an ORR check
func (r *designRepository) UpdateORRCheck(ctx context.Context, chk *model.OperationalReadinessCheck) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE design_readiness_checks
		SET owner_id = ?, status = ?, evidence_url = ?, notes = ?, checked_at = ?, updated_at = ?
		WHERE id = ?
	`, chk.OwnerID, chk.Status, chk.EvidenceURL, chk.Notes, chk.CheckedAt, chk.UpdatedAt, chk.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrORRCheckNotFound
	}
	return nil
}

// DeleteORRCheck removes an ORR check by ID
func (r *designRepository) DeleteORRCheck(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM design_readiness_checks WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrORRCheckNotFound
	}
	return nil
}

// ListORRChecks queries ORR checks with filtering and pagination
func (r *designRepository) ListORRChecks(ctx context.Context, filter model.ORRCheckFilter) ([]model.OperationalReadinessCheck, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.PackageID != "" {
		where = append(where, "package_id = ?")
		args = append(args, filter.PackageID)
	}
	if filter.CheckArea != "" {
		where = append(where, "check_area = ?")
		args = append(args, filter.CheckArea)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM design_readiness_checks WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, package_id, check_area, title, owner_id,
		       status, evidence_url, notes, checked_at, created_at, updated_at
		FROM design_readiness_checks WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.OperationalReadinessCheck, 0)
	for rows.Next() {
		chk, err := scanORRCheck(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *chk)
	}
	return result, total, rows.Err()
}

// GetDesignAnalytics aggregates executive Service Design & Operational Readiness posture KPIs
func (r *designRepository) GetDesignAnalytics(ctx context.Context, workspaceID string) (*model.DesignAnalytics, error) {
	stats := &model.DesignAnalytics{
		TierDistribution:        make(map[string]int),
		NFRCategoryDistribution: make(map[string]int),
	}

	// Packages
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_packages WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalPackages)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_packages WHERE workspace_id = ? AND status = ?`, workspaceID, model.DesignStatusApproved).Scan(&stats.ApprovedPackages)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_packages WHERE workspace_id = ? AND status = ?`, workspaceID, model.DesignStatusHandedOver).Scan(&stats.HandedOverPackages)

	tierRows, err := r.db.QueryContext(ctx, `SELECT service_tier, COUNT(*) FROM design_packages WHERE workspace_id = ? GROUP BY service_tier`, workspaceID)
	if err == nil {
		defer tierRows.Close()
		for tierRows.Next() {
			var tier string
			var cnt int
			if scanErr := tierRows.Scan(&tier, &cnt); scanErr == nil {
				stats.TierDistribution[tier] = cnt
			}
		}
	}

	// NFR Requirements
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_requirements WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalRequirements)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_requirements WHERE workspace_id = ? AND status = ?`, workspaceID, model.NFRStatusVerified).Scan(&stats.VerifiedRequirements)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_requirements WHERE workspace_id = ? AND status = ?`, workspaceID, model.NFRStatusFailed).Scan(&stats.FailedRequirements)

	if stats.TotalRequirements > 0 {
		stats.NFRVerificationRate = math.Round((float64(stats.VerifiedRequirements)/float64(stats.TotalRequirements))*10000) / 100
	}

	catRows, err := r.db.QueryContext(ctx, `SELECT category, COUNT(*) FROM design_requirements WHERE workspace_id = ? GROUP BY category`, workspaceID)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var cat string
			var cnt int
			if scanErr := catRows.Scan(&cat, &cnt); scanErr == nil {
				stats.NFRCategoryDistribution[cat] = cnt
			}
		}
	}

	// ORR Checks
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_readiness_checks WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalORRChecks)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_readiness_checks WHERE workspace_id = ? AND status = ?`, workspaceID, model.ORRStatusPassed).Scan(&stats.PassedORRChecks)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM design_readiness_checks WHERE workspace_id = ? AND status = ?`, workspaceID, model.ORRStatusFailed).Scan(&stats.FailedORRChecks)

	if stats.TotalORRChecks > 0 {
		stats.ORRPassRate = math.Round((float64(stats.PassedORRChecks)/float64(stats.TotalORRChecks))*10000) / 100
	}

	// Composite Service Design Readiness Index (0-100)
	// Weighted: 45% NFR verification rate, 45% ORR pass rate, 10% SDP approval/handover maturity
	nfrPart := 100.0
	if stats.TotalRequirements > 0 {
		nfrPart = stats.NFRVerificationRate
	}
	orrPart := 100.0
	if stats.TotalORRChecks > 0 {
		orrPart = stats.ORRPassRate
	}
	pkgPart := 100.0
	if stats.TotalPackages > 0 {
		pkgPart = (float64(stats.ApprovedPackages+stats.HandedOverPackages) / float64(stats.TotalPackages)) * 100.0
	}

	index := 0.45*nfrPart + 0.45*orrPart + 0.10*pkgPart
	if index < 0 {
		index = 0
	}
	if index > 100 {
		index = 100
	}
	stats.ServiceDesignReadinessIndex = math.Round(index*100) / 100

	return stats, nil
}
