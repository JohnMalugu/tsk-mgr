package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	_ = fmt.Sprintf
	_ = math.Round
	_ = strings.Join
	_ = time.Now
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

// Decisions stubs
func (r *architectureRepository) CreateDecision(ctx context.Context, adr *model.ArchitectureDecision) error {
	return nil
}
func (r *architectureRepository) GetDecisionByID(ctx context.Context, id string) (*model.ArchitectureDecision, error) {
	return nil, ErrArchDecisionNotFound
}
func (r *architectureRepository) GetDecisionByCode(ctx context.Context, workspaceID, adrCode string) (*model.ArchitectureDecision, error) {
	return nil, ErrArchDecisionNotFound
}
func (r *architectureRepository) UpdateDecision(ctx context.Context, adr *model.ArchitectureDecision) error {
	return nil
}
func (r *architectureRepository) DeleteDecision(ctx context.Context, id string) error {
	return nil
}
func (r *architectureRepository) ListDecisions(ctx context.Context, filter model.ArchDecisionFilter) ([]model.ArchitectureDecision, int, error) {
	return nil, 0, nil
}

// Standards stubs
func (r *architectureRepository) CreateStandard(ctx context.Context, std *model.TechnologyStandard) error {
	return nil
}
func (r *architectureRepository) GetStandardByID(ctx context.Context, id string) (*model.TechnologyStandard, error) {
	return nil, ErrTechStandardNotFound
}
func (r *architectureRepository) UpdateStandard(ctx context.Context, std *model.TechnologyStandard) error {
	return nil
}
func (r *architectureRepository) DeleteStandard(ctx context.Context, id string) error {
	return nil
}
func (r *architectureRepository) ListStandards(ctx context.Context, filter model.TechStandardFilter) ([]model.TechnologyStandard, int, error) {
	return nil, 0, nil
}

// Reviews stubs
func (r *architectureRepository) CreateReview(ctx context.Context, rev *model.ArchitectureReview) error {
	return nil
}
func (r *architectureRepository) GetReviewByID(ctx context.Context, id string) (*model.ArchitectureReview, error) {
	return nil, ErrArchReviewNotFound
}
func (r *architectureRepository) UpdateReview(ctx context.Context, rev *model.ArchitectureReview) error {
	return nil
}
func (r *architectureRepository) DeleteReview(ctx context.Context, id string) error {
	return nil
}
func (r *architectureRepository) ListReviews(ctx context.Context, filter model.ArchReviewFilter) ([]model.ArchitectureReview, int, error) {
	return nil, 0, nil
}

// Analytics stub
func (r *architectureRepository) GetArchitectureAnalytics(ctx context.Context, workspaceID string) (*model.ArchitectureAnalytics, error) {
	return &model.ArchitectureAnalytics{}, nil
}
