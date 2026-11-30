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
	ErrArchBlueprintNotFound     = errors.New("architecture blueprint not found")
	ErrArchBlueprintCodeConflict = errors.New("architecture blueprint with this code already exists")
	ErrArchDecisionNotFound      = errors.New("architecture decision record not found")
	ErrArchDecisionCodeConflict  = errors.New("architecture decision with this ADR code already exists")
	ErrTechStandardNotFound      = errors.New("technology standard not found")
	ErrTechStandardNameConflict  = errors.New("technology standard with this name already exists")
	ErrArchReviewNotFound        = errors.New("architecture review not found")
)

// ArchitectureRepository defines persistence operations for ITIL 4 Architecture Management
type ArchitectureRepository interface {
	// Blueprints
	CreateBlueprint(ctx context.Context, bp *model.ArchitectureBlueprint) error
	GetBlueprintByID(ctx context.Context, id string) (*model.ArchitectureBlueprint, error)
	GetBlueprintByCode(ctx context.Context, workspaceID, code string) (*model.ArchitectureBlueprint, error)
	UpdateBlueprint(ctx context.Context, bp *model.ArchitectureBlueprint) error
	DeleteBlueprint(ctx context.Context, id string) error
	ListBlueprints(ctx context.Context, filter model.ArchBlueprintFilter) ([]model.ArchitectureBlueprint, int, error)

	// Architecture Decision Records (ADRs)
	CreateDecision(ctx context.Context, adr *model.ArchitectureDecision) error
	GetDecisionByID(ctx context.Context, id string) (*model.ArchitectureDecision, error)
	GetDecisionByCode(ctx context.Context, workspaceID, adrCode string) (*model.ArchitectureDecision, error)
	UpdateDecision(ctx context.Context, adr *model.ArchitectureDecision) error
	DeleteDecision(ctx context.Context, id string) error
	ListDecisions(ctx context.Context, filter model.ArchDecisionFilter) ([]model.ArchitectureDecision, int, error)

	// Technology Radar & Standards
	CreateStandard(ctx context.Context, std *model.TechnologyStandard) error
	GetStandardByID(ctx context.Context, id string) (*model.TechnologyStandard, error)
	UpdateStandard(ctx context.Context, std *model.TechnologyStandard) error
	DeleteStandard(ctx context.Context, id string) error
	ListStandards(ctx context.Context, filter model.TechStandardFilter) ([]model.TechnologyStandard, int, error)

	// Architecture Review Board (ARB) Reviews
	CreateReview(ctx context.Context, rev *model.ArchitectureReview) error
	GetReviewByID(ctx context.Context, id string) (*model.ArchitectureReview, error)
	UpdateReview(ctx context.Context, rev *model.ArchitectureReview) error
	DeleteReview(ctx context.Context, id string) error
	ListReviews(ctx context.Context, filter model.ArchReviewFilter) ([]model.ArchitectureReview, int, error)

	// Analytics
	GetArchitectureAnalytics(ctx context.Context, workspaceID string) (*model.ArchitectureAnalytics, error)
}

type architectureRepository struct {
	db *sql.DB
}

// NewArchitectureRepository creates a SQLite-backed ArchitectureRepository
func NewArchitectureRepository(db *sql.DB) ArchitectureRepository {
	return &architectureRepository{db: db}
}

// CreateBlueprint inserts a new architecture blueprint
func (r *architectureRepository) CreateBlueprint(ctx context.Context, bp *model.ArchitectureBlueprint) error {
	query := `
		INSERT INTO arch_blueprints (
			id, workspace_id, code, name, domain, version, description,
			owner_id, status, next_review_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		bp.ID, bp.WorkspaceID, bp.Code, bp.Name, bp.Domain, bp.Version,
		bp.Description, bp.OwnerID, bp.Status, bp.NextReviewAt, bp.CreatedAt, bp.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrArchBlueprintCodeConflict
		}
		return err
	}
	return nil
}

func scanArchBlueprint(row interface{ Scan(dest ...any) error }) (*model.ArchitectureBlueprint, error) {
	var bp model.ArchitectureBlueprint
	var desc, owner sql.NullString
	var nextReview sql.NullTime
	if err := row.Scan(
		&bp.ID, &bp.WorkspaceID, &bp.Code, &bp.Name, &bp.Domain, &bp.Version,
		&desc, &owner, &bp.Status, &nextReview, &bp.CreatedAt, &bp.UpdatedAt,
	); err != nil {
		return nil, err
	}
	bp.Description = desc.String
	bp.OwnerID = owner.String
	if nextReview.Valid {
		t := nextReview.Time
		bp.NextReviewAt = &t
	}
	return &bp, nil
}

// GetBlueprintByID fetches an architecture blueprint by ID
func (r *architectureRepository) GetBlueprintByID(ctx context.Context, id string) (*model.ArchitectureBlueprint, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, domain, version, description,
		       owner_id, status, next_review_at, created_at, updated_at
		FROM arch_blueprints WHERE id = ?
	`, id)
	bp, err := scanArchBlueprint(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArchBlueprintNotFound
	}
	return bp, err
}

// GetBlueprintByCode fetches an architecture blueprint by workspace and code
func (r *architectureRepository) GetBlueprintByCode(ctx context.Context, workspaceID, code string) (*model.ArchitectureBlueprint, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, domain, version, description,
		       owner_id, status, next_review_at, created_at, updated_at
		FROM arch_blueprints WHERE workspace_id = ? AND code = ?
	`, workspaceID, code)
	bp, err := scanArchBlueprint(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArchBlueprintNotFound
	}
	return bp, err
}

// UpdateBlueprint updates an existing architecture blueprint
func (r *architectureRepository) UpdateBlueprint(ctx context.Context, bp *model.ArchitectureBlueprint) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE arch_blueprints
		SET name = ?, version = ?, description = ?, owner_id = ?,
		    status = ?, next_review_at = ?, updated_at = ?
		WHERE id = ?
	`, bp.Name, bp.Version, bp.Description, bp.OwnerID, bp.Status, bp.NextReviewAt, bp.UpdatedAt, bp.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchBlueprintNotFound
	}
	return nil
}

// DeleteBlueprint removes an architecture blueprint by ID
func (r *architectureRepository) DeleteBlueprint(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM arch_blueprints WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchBlueprintNotFound
	}
	return nil
}

// ListBlueprints queries blueprints with filtering and pagination
func (r *architectureRepository) ListBlueprints(ctx context.Context, filter model.ArchBlueprintFilter) ([]model.ArchitectureBlueprint, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Domain != "" {
		where = append(where, "domain = ?")
		args = append(args, filter.Domain)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.OwnerID != "" {
		where = append(where, "owner_id = ?")
		args = append(args, filter.OwnerID)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ? OR LOWER(description) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM arch_blueprints WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, domain, version, description,
		       owner_id, status, next_review_at, created_at, updated_at
		FROM arch_blueprints WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ArchitectureBlueprint, 0)
	for rows.Next() {
		bp, err := scanArchBlueprint(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *bp)
	}
	return result, total, rows.Err()
}

// CreateDecision inserts a new Architecture Decision Record (ADR)
func (r *architectureRepository) CreateDecision(ctx context.Context, adr *model.ArchitectureDecision) error {
	query := `
		INSERT INTO arch_decisions (
			id, workspace_id, blueprint_id, adr_code, title, context, decision,
			consequences, status, impact_level, author_id, approver_id, approved_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		adr.ID, adr.WorkspaceID, adr.BlueprintID, adr.ADRCode, adr.Title,
		adr.Context, adr.Decision, adr.Consequences, adr.Status, adr.ImpactLevel,
		adr.AuthorID, adr.ApproverID, adr.ApprovedAt, adr.CreatedAt, adr.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrArchDecisionCodeConflict
		}
		return err
	}
	return nil
}

func scanArchDecision(row interface{ Scan(dest ...any) error }) (*model.ArchitectureDecision, error) {
	var adr model.ArchitectureDecision
	var bpID, cons, author, approver sql.NullString
	var approvedAt sql.NullTime
	if err := row.Scan(
		&adr.ID, &adr.WorkspaceID, &bpID, &adr.ADRCode, &adr.Title,
		&adr.Context, &adr.Decision, &cons, &adr.Status, &adr.ImpactLevel,
		&author, &approver, &approvedAt, &adr.CreatedAt, &adr.UpdatedAt,
	); err != nil {
		return nil, err
	}
	adr.BlueprintID = bpID.String
	adr.Consequences = cons.String
	adr.AuthorID = author.String
	adr.ApproverID = approver.String
	if approvedAt.Valid {
		t := approvedAt.Time
		adr.ApprovedAt = &t
	}
	return &adr, nil
}

// GetDecisionByID fetches an ADR by ID
func (r *architectureRepository) GetDecisionByID(ctx context.Context, id string) (*model.ArchitectureDecision, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, blueprint_id, adr_code, title, context, decision,
		       consequences, status, impact_level, author_id, approver_id, approved_at,
		       created_at, updated_at
		FROM arch_decisions WHERE id = ?
	`, id)
	adr, err := scanArchDecision(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArchDecisionNotFound
	}
	return adr, err
}

// GetDecisionByCode fetches an ADR by workspace and ADR code
func (r *architectureRepository) GetDecisionByCode(ctx context.Context, workspaceID, adrCode string) (*model.ArchitectureDecision, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, blueprint_id, adr_code, title, context, decision,
		       consequences, status, impact_level, author_id, approver_id, approved_at,
		       created_at, updated_at
		FROM arch_decisions WHERE workspace_id = ? AND adr_code = ?
	`, workspaceID, adrCode)
	adr, err := scanArchDecision(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArchDecisionNotFound
	}
	return adr, err
}

// UpdateDecision updates an existing ADR
func (r *architectureRepository) UpdateDecision(ctx context.Context, adr *model.ArchitectureDecision) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE arch_decisions
		SET title = ?, context = ?, decision = ?, consequences = ?,
		    status = ?, impact_level = ?, approver_id = ?, approved_at = ?, updated_at = ?
		WHERE id = ?
	`, adr.Title, adr.Context, adr.Decision, adr.Consequences,
		adr.Status, adr.ImpactLevel, adr.ApproverID, adr.ApprovedAt, adr.UpdatedAt, adr.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchDecisionNotFound
	}
	return nil
}

// DeleteDecision deletes an ADR by ID
func (r *architectureRepository) DeleteDecision(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM arch_decisions WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchDecisionNotFound
	}
	return nil
}

// ListDecisions queries ADRs with filtering and pagination
func (r *architectureRepository) ListDecisions(ctx context.Context, filter model.ArchDecisionFilter) ([]model.ArchitectureDecision, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.BlueprintID != "" {
		where = append(where, "blueprint_id = ?")
		args = append(args, filter.BlueprintID)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.ImpactLevel != "" {
		where = append(where, "impact_level = ?")
		args = append(args, filter.ImpactLevel)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(title) LIKE ? OR LOWER(adr_code) LIKE ? OR LOWER(decision) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM arch_decisions WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, blueprint_id, adr_code, title, context, decision,
		       consequences, status, impact_level, author_id, approver_id, approved_at,
		       created_at, updated_at
		FROM arch_decisions WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ArchitectureDecision, 0)
	for rows.Next() {
		adr, err := scanArchDecision(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *adr)
	}
	return result, total, rows.Err()
}

// CreateStandard inserts a new technology standard on the enterprise Tech Radar
func (r *architectureRepository) CreateStandard(ctx context.Context, std *model.TechnologyStandard) error {
	query := `
		INSERT INTO arch_standards (
			id, workspace_id, name, quadrant, ring, version, rationale,
			owner_id, sunset_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		std.ID, std.WorkspaceID, std.Name, std.Quadrant, std.Ring,
		std.Version, std.Rationale, std.OwnerID, std.SunsetAt, std.CreatedAt, std.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrTechStandardNameConflict
		}
		return err
	}
	return nil
}

func scanTechStandard(row interface{ Scan(dest ...any) error }) (*model.TechnologyStandard, error) {
	var std model.TechnologyStandard
	var version, rationale, owner sql.NullString
	var sunsetAt sql.NullTime
	if err := row.Scan(
		&std.ID, &std.WorkspaceID, &std.Name, &std.Quadrant, &std.Ring,
		&version, &rationale, &owner, &sunsetAt, &std.CreatedAt, &std.UpdatedAt,
	); err != nil {
		return nil, err
	}
	std.Version = version.String
	std.Rationale = rationale.String
	std.OwnerID = owner.String
	if sunsetAt.Valid {
		t := sunsetAt.Time
		std.SunsetAt = &t
	}
	return &std, nil
}

// GetStandardByID fetches a technology standard by ID
func (r *architectureRepository) GetStandardByID(ctx context.Context, id string) (*model.TechnologyStandard, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, name, quadrant, ring, version, rationale,
		       owner_id, sunset_at, created_at, updated_at
		FROM arch_standards WHERE id = ?
	`, id)
	std, err := scanTechStandard(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTechStandardNotFound
	}
	return std, err
}

// UpdateStandard updates a technology standard
func (r *architectureRepository) UpdateStandard(ctx context.Context, std *model.TechnologyStandard) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE arch_standards
		SET ring = ?, version = ?, rationale = ?, owner_id = ?, sunset_at = ?, updated_at = ?
		WHERE id = ?
	`, std.Ring, std.Version, std.Rationale, std.OwnerID, std.SunsetAt, std.UpdatedAt, std.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrTechStandardNotFound
	}
	return nil
}

// DeleteStandard removes a technology standard by ID
func (r *architectureRepository) DeleteStandard(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM arch_standards WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrTechStandardNotFound
	}
	return nil
}

// ListStandards queries technology standards with filtering and pagination
func (r *architectureRepository) ListStandards(ctx context.Context, filter model.TechStandardFilter) ([]model.TechnologyStandard, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Quadrant != "" {
		where = append(where, "quadrant = ?")
		args = append(args, filter.Quadrant)
	}
	if filter.Ring != "" {
		where = append(where, "ring = ?")
		args = append(args, filter.Ring)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(rationale) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM arch_standards WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, name, quadrant, ring, version, rationale,
		       owner_id, sunset_at, created_at, updated_at
		FROM arch_standards WHERE %s
		ORDER BY name ASC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.TechnologyStandard, 0)
	for rows.Next() {
		std, err := scanTechStandard(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *std)
	}
	return result, total, rows.Err()
}

// CreateReview inserts a new Architecture Review Board (ARB) review
func (r *architectureRepository) CreateReview(ctx context.Context, rev *model.ArchitectureReview) error {
	query := `
		INSERT INTO arch_reviews (
			id, workspace_id, blueprint_id, review_type, title, reviewer_id,
			outcome, risk_score, conditions, reviewed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		rev.ID, rev.WorkspaceID, rev.BlueprintID, rev.ReviewType, rev.Title,
		rev.ReviewerID, rev.Outcome, rev.RiskScore, rev.Conditions, rev.ReviewedAt,
		rev.CreatedAt, rev.UpdatedAt,
	)
	return err
}

func scanArchReview(row interface{ Scan(dest ...any) error }) (*model.ArchitectureReview, error) {
	var rev model.ArchitectureReview
	var bpID, reviewer, conditions sql.NullString
	var reviewedAt sql.NullTime
	if err := row.Scan(
		&rev.ID, &rev.WorkspaceID, &bpID, &rev.ReviewType, &rev.Title,
		&reviewer, &rev.Outcome, &rev.RiskScore, &conditions, &reviewedAt,
		&rev.CreatedAt, &rev.UpdatedAt,
	); err != nil {
		return nil, err
	}
	rev.BlueprintID = bpID.String
	rev.ReviewerID = reviewer.String
	rev.Conditions = conditions.String
	if reviewedAt.Valid {
		t := reviewedAt.Time
		rev.ReviewedAt = &t
	}
	return &rev, nil
}

// GetReviewByID fetches an ARB review by ID
func (r *architectureRepository) GetReviewByID(ctx context.Context, id string) (*model.ArchitectureReview, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, blueprint_id, review_type, title, reviewer_id,
		       outcome, risk_score, conditions, reviewed_at, created_at, updated_at
		FROM arch_reviews WHERE id = ?
	`, id)
	rev, err := scanArchReview(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrArchReviewNotFound
	}
	return rev, err
}

// UpdateReview updates an ARB review
func (r *architectureRepository) UpdateReview(ctx context.Context, rev *model.ArchitectureReview) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE arch_reviews
		SET reviewer_id = ?, outcome = ?, risk_score = ?, conditions = ?,
		    reviewed_at = ?, updated_at = ?
		WHERE id = ?
	`, rev.ReviewerID, rev.Outcome, rev.RiskScore, rev.Conditions, rev.ReviewedAt, rev.UpdatedAt, rev.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchReviewNotFound
	}
	return nil
}

// DeleteReview removes an ARB review by ID
func (r *architectureRepository) DeleteReview(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM arch_reviews WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrArchReviewNotFound
	}
	return nil
}

// ListReviews queries ARB reviews with filtering and pagination
func (r *architectureRepository) ListReviews(ctx context.Context, filter model.ArchReviewFilter) ([]model.ArchitectureReview, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.BlueprintID != "" {
		where = append(where, "blueprint_id = ?")
		args = append(args, filter.BlueprintID)
	}
	if filter.ReviewType != "" {
		where = append(where, "review_type = ?")
		args = append(args, filter.ReviewType)
	}
	if filter.Outcome != "" {
		where = append(where, "outcome = ?")
		args = append(args, filter.Outcome)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM arch_reviews WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, blueprint_id, review_type, title, reviewer_id,
		       outcome, risk_score, conditions, reviewed_at, created_at, updated_at
		FROM arch_reviews WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.ArchitectureReview, 0)
	for rows.Next() {
		rev, err := scanArchReview(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *rev)
	}
	return result, total, rows.Err()
}

// GetArchitectureAnalytics aggregates executive Architecture Management & Governance KPIs
func (r *architectureRepository) GetArchitectureAnalytics(ctx context.Context, workspaceID string) (*model.ArchitectureAnalytics, error) {
	stats := &model.ArchitectureAnalytics{
		DomainDistribution: make(map[string]int),
		RingDistribution:   make(map[string]int),
	}

	// Blueprint counts
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_blueprints WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalBlueprints)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_blueprints WHERE workspace_id = ? AND status = ?`, workspaceID, model.ArchBlueprintApproved).Scan(&stats.ApprovedBlueprints)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_blueprints WHERE workspace_id = ? AND status IN (?, ?)`, workspaceID, model.ArchBlueprintDeprecated, model.ArchBlueprintRetired).Scan(&stats.DeprecatedBlueprints)

	// Domain distribution
	domRows, err := r.db.QueryContext(ctx, `SELECT domain, COUNT(*) FROM arch_blueprints WHERE workspace_id = ? GROUP BY domain`, workspaceID)
	if err == nil {
		defer domRows.Close()
		for domRows.Next() {
			var dom string
			var cnt int
			if scanErr := domRows.Scan(&dom, &cnt); scanErr == nil {
				stats.DomainDistribution[dom] = cnt
			}
		}
	}

	// ADR counts
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_decisions WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalDecisions)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_decisions WHERE workspace_id = ? AND status = ?`, workspaceID, model.ADRStatusAccepted).Scan(&stats.AcceptedDecisions)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_decisions WHERE workspace_id = ? AND status = ?`, workspaceID, model.ADRStatusProposed).Scan(&stats.ProposedDecisions)

	// Technology standards counts
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_standards WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalStandards)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_standards WHERE workspace_id = ? AND ring = ?`, workspaceID, model.TechRingAdopt).Scan(&stats.AdoptStandards)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_standards WHERE workspace_id = ? AND ring = ?`, workspaceID, model.TechRingHold).Scan(&stats.HoldStandards)

	// Ring distribution
	ringRows, err := r.db.QueryContext(ctx, `SELECT ring, COUNT(*) FROM arch_standards WHERE workspace_id = ? GROUP BY ring`, workspaceID)
	if err == nil {
		defer ringRows.Close()
		for ringRows.Next() {
			var ring string
			var cnt int
			if scanErr := ringRows.Scan(&ring, &cnt); scanErr == nil {
				stats.RingDistribution[ring] = cnt
			}
		}
	}

	// ARB review counts & risk
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_reviews WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalReviews)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_reviews WHERE workspace_id = ? AND outcome = ?`, workspaceID, model.ArchOutcomePending).Scan(&stats.PendingReviews)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM arch_reviews WHERE workspace_id = ? AND outcome IN (?, ?)`, workspaceID, model.ArchOutcomeApproved, model.ArchOutcomeApprovedWithConditions).Scan(&stats.ApprovedReviews)

	var avgRisk sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `SELECT AVG(risk_score) FROM arch_reviews WHERE workspace_id = ?`, workspaceID).Scan(&avgRisk)
	if avgRisk.Valid {
		stats.AvgReviewRiskScore = math.Round(avgRisk.Float64*100) / 100
	}

	completedReviews := stats.TotalReviews - stats.PendingReviews
	if completedReviews > 0 {
		stats.ReviewApprovalRate = math.Round((float64(stats.ApprovedReviews)/float64(completedReviews))*10000) / 100
	}

	// Composite Architecture Health Index (0-100)
	// Weighted: 30% blueprint approval ratio, 25% ADR acceptance ratio, 25% ARB approval rate, 20% inverse avg risk
	bpScore := 100.0
	if stats.TotalBlueprints > 0 {
		bpScore = (float64(stats.ApprovedBlueprints) / float64(stats.TotalBlueprints)) * 100.0
	}
	adrScore := 100.0
	if stats.TotalDecisions > 0 {
		adrScore = (float64(stats.AcceptedDecisions) / float64(stats.TotalDecisions)) * 100.0
	}
	reviewScore := 100.0
	if completedReviews > 0 {
		reviewScore = stats.ReviewApprovalRate
	}
	riskScore := 100.0 - stats.AvgReviewRiskScore
	if riskScore < 0 {
		riskScore = 0
	}

	health := 0.30*bpScore + 0.25*adrScore + 0.25*reviewScore + 0.20*riskScore
	if stats.HoldStandards > 0 && stats.TotalStandards > 0 {
		holdPenalty := (float64(stats.HoldStandards) / float64(stats.TotalStandards)) * 10.0
		health -= holdPenalty
	}
	if health < 0 {
		health = 0
	}
	if health > 100 {
		health = 100
	}
	stats.ArchitectureHealthIndex = math.Round(health*100) / 100

	return stats, nil
}
