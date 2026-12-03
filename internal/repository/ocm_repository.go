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
	ErrOCMProgramNotFound     = errors.New("OCM program not found")
	ErrOCMProgramCodeConflict = errors.New("OCM program with this code already exists")
	ErrOCMAssessmentNotFound  = errors.New("OCM assessment not found")
	ErrOCMCommNotFound        = errors.New("OCM communication not found")
)

// OCMRepository defines persistence operations for ITIL 4 Organizational Change Management
type OCMRepository interface {
	// Programs
	CreateProgram(ctx context.Context, p *model.OCMProgram) error
	GetProgramByID(ctx context.Context, id string) (*model.OCMProgram, error)
	UpdateProgram(ctx context.Context, p *model.OCMProgram) error
	DeleteProgram(ctx context.Context, id string) error
	ListPrograms(ctx context.Context, filter model.OCMProgramFilter) ([]model.OCMProgram, int, error)
	RefreshProgramReadiness(ctx context.Context, programID string) (float64, error)

	// Assessments
	CreateAssessment(ctx context.Context, a *model.OCMAssessment) error
	GetAssessmentByID(ctx context.Context, id string) (*model.OCMAssessment, error)
	DeleteAssessment(ctx context.Context, id string) error
	ListAssessments(ctx context.Context, filter model.OCMAssessmentFilter) ([]model.OCMAssessment, int, error)

	// Communications
	CreateCommunication(ctx context.Context, c *model.OCMCommunication) error
	GetCommunicationByID(ctx context.Context, id string) (*model.OCMCommunication, error)
	UpdateCommunication(ctx context.Context, c *model.OCMCommunication) error
	DeleteCommunication(ctx context.Context, id string) error
	ListCommunications(ctx context.Context, filter model.OCMCommunicationFilter) ([]model.OCMCommunication, int, error)

	// Analytics
	GetOCMAnalytics(ctx context.Context, workspaceID string) (*model.OCMAnalytics, error)
}

type ocmRepository struct {
	db *sql.DB
}

// NewOCMRepository creates a SQLite-backed OCMRepository
func NewOCMRepository(db *sql.DB) OCMRepository {
	return &ocmRepository{db: db}
}

// CreateProgram inserts a new OCM program
func (r *ocmRepository) CreateProgram(ctx context.Context, p *model.OCMProgram) error {
	query := `
		INSERT INTO ocm_programs (
			id, workspace_id, code, name, description, program_type, sponsor,
			change_lead_id, impacted_headcount, readiness_score, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		p.ID, p.WorkspaceID, p.Code, p.Name, p.Description, p.ProgramType, p.Sponsor,
		p.ChangeLeadID, p.ImpactedHeadcount, p.ReadinessScore, p.Status, p.CreatedAt, p.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrOCMProgramCodeConflict
		}
		return err
	}
	return nil
}

func scanOCMProgram(row interface{ Scan(dest ...any) error }) (*model.OCMProgram, error) {
	var p model.OCMProgram
	var desc, sponsor, lead sql.NullString
	if err := row.Scan(
		&p.ID, &p.WorkspaceID, &p.Code, &p.Name, &desc, &p.ProgramType, &sponsor,
		&lead, &p.ImpactedHeadcount, &p.ReadinessScore, &p.Status, &p.CreatedAt, &p.UpdatedAt,
	); err != nil {
		return nil, err
	}
	p.Description = desc.String
	p.Sponsor = sponsor.String
	p.ChangeLeadID = lead.String
	return &p, nil
}

// GetProgramByID fetches an OCM program by ID
func (r *ocmRepository) GetProgramByID(ctx context.Context, id string) (*model.OCMProgram, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, description, program_type, sponsor,
		       change_lead_id, impacted_headcount, readiness_score, status, created_at, updated_at
		FROM ocm_programs WHERE id = ?
	`, id)
	p, err := scanOCMProgram(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOCMProgramNotFound
	}
	return p, err
}

// UpdateProgram updates an existing OCM program
func (r *ocmRepository) UpdateProgram(ctx context.Context, p *model.OCMProgram) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ocm_programs
		SET name = ?, description = ?, sponsor = ?, change_lead_id = ?,
		    impacted_headcount = ?, readiness_score = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, p.Name, p.Description, p.Sponsor, p.ChangeLeadID,
		p.ImpactedHeadcount, p.ReadinessScore, p.Status, p.UpdatedAt, p.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrOCMProgramNotFound
	}
	return nil
}

// DeleteProgram deletes an OCM program by ID
func (r *ocmRepository) DeleteProgram(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM ocm_programs WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrOCMProgramNotFound
	}
	return nil
}

// ListPrograms queries OCM programs with filtering and pagination
func (r *ocmRepository) ListPrograms(ctx context.Context, filter model.OCMProgramFilter) ([]model.OCMProgram, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProgramType != "" {
		where = append(where, "program_type = ?")
		args = append(args, filter.ProgramType)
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
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM ocm_programs WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, description, program_type, sponsor,
		       change_lead_id, impacted_headcount, readiness_score, status, created_at, updated_at
		FROM ocm_programs WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.OCMProgram, 0)
	for rows.Next() {
		p, err := scanOCMProgram(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *p)
	}
	return result, total, rows.Err()
}

// RefreshProgramReadiness recalculates a program's readiness_score from its ADKAR assessments
func (r *ocmRepository) RefreshProgramReadiness(ctx context.Context, programID string) (float64, error) {
	var avg sql.NullFloat64
	if err := r.db.QueryRowContext(ctx, `SELECT AVG(overall_score) FROM ocm_assessments WHERE program_id = ?`, programID).Scan(&avg); err != nil {
		return 0, err
	}
	score := 0.0
	if avg.Valid {
		score = math.Round(avg.Float64*100) / 100
	}
	_, err := r.db.ExecContext(ctx, `UPDATE ocm_programs SET readiness_score = ? WHERE id = ?`, score, programID)
	return score, err
}

// Assessments & Communications stubs
func (r *ocmRepository) CreateAssessment(ctx context.Context, a *model.OCMAssessment) error {
	return nil
}
func (r *ocmRepository) GetAssessmentByID(ctx context.Context, id string) (*model.OCMAssessment, error) {
	return nil, ErrOCMAssessmentNotFound
}
func (r *ocmRepository) DeleteAssessment(ctx context.Context, id string) error {
	return nil
}
func (r *ocmRepository) ListAssessments(ctx context.Context, filter model.OCMAssessmentFilter) ([]model.OCMAssessment, int, error) {
	return nil, 0, nil
}
func (r *ocmRepository) CreateCommunication(ctx context.Context, c *model.OCMCommunication) error {
	return nil
}
func (r *ocmRepository) GetCommunicationByID(ctx context.Context, id string) (*model.OCMCommunication, error) {
	return nil, ErrOCMCommNotFound
}
func (r *ocmRepository) UpdateCommunication(ctx context.Context, c *model.OCMCommunication) error {
	return nil
}
func (r *ocmRepository) DeleteCommunication(ctx context.Context, id string) error {
	return nil
}
func (r *ocmRepository) ListCommunications(ctx context.Context, filter model.OCMCommunicationFilter) ([]model.OCMCommunication, int, error) {
	return nil, 0, nil
}

// Analytics stub
func (r *ocmRepository) GetOCMAnalytics(ctx context.Context, workspaceID string) (*model.OCMAnalytics, error) {
	return &model.OCMAnalytics{}, nil
}
