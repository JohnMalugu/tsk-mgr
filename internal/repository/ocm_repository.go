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

// CreateAssessment inserts an ADKAR readiness pulse assessment
func (r *ocmRepository) CreateAssessment(ctx context.Context, a *model.OCMAssessment) error {
	query := `
		INSERT INTO ocm_assessments (
			id, workspace_id, program_id, audience_group, awareness, desire,
			knowledge, ability, reinforcement, overall_score, notes,
			assessed_by, assessed_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		a.ID, a.WorkspaceID, a.ProgramID, a.AudienceGroup, a.Awareness, a.Desire,
		a.Knowledge, a.Ability, a.Reinforcement, a.OverallScore, a.Notes,
		a.AssessedBy, a.AssessedAt, a.CreatedAt,
	)
	return err
}

func scanOCMAssessment(row interface{ Scan(dest ...any) error }) (*model.OCMAssessment, error) {
	var a model.OCMAssessment
	var notes, assessedBy sql.NullString
	if err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.ProgramID, &a.AudienceGroup, &a.Awareness, &a.Desire,
		&a.Knowledge, &a.Ability, &a.Reinforcement, &a.OverallScore, &notes,
		&assessedBy, &a.AssessedAt, &a.CreatedAt,
	); err != nil {
		return nil, err
	}
	a.Notes = notes.String
	a.AssessedBy = assessedBy.String
	return &a, nil
}

// GetAssessmentByID fetches an ADKAR assessment by ID
func (r *ocmRepository) GetAssessmentByID(ctx context.Context, id string) (*model.OCMAssessment, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, program_id, audience_group, awareness, desire,
		       knowledge, ability, reinforcement, overall_score, notes,
		       assessed_by, assessed_at, created_at
		FROM ocm_assessments WHERE id = ?
	`, id)
	a, err := scanOCMAssessment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOCMAssessmentNotFound
	}
	return a, err
}

// DeleteAssessment removes an ADKAR assessment by ID
func (r *ocmRepository) DeleteAssessment(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM ocm_assessments WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrOCMAssessmentNotFound
	}
	return nil
}

// ListAssessments queries ADKAR assessments with filtering and pagination
func (r *ocmRepository) ListAssessments(ctx context.Context, filter model.OCMAssessmentFilter) ([]model.OCMAssessment, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProgramID != "" {
		where = append(where, "program_id = ?")
		args = append(args, filter.ProgramID)
	}
	if filter.AudienceGroup != "" {
		where = append(where, "LOWER(audience_group) LIKE ?")
		args = append(args, "%"+strings.ToLower(filter.AudienceGroup)+"%")
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM ocm_assessments WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, program_id, audience_group, awareness, desire,
		       knowledge, ability, reinforcement, overall_score, notes,
		       assessed_by, assessed_at, created_at
		FROM ocm_assessments WHERE %s
		ORDER BY assessed_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.OCMAssessment, 0)
	for rows.Next() {
		a, err := scanOCMAssessment(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *a)
	}
	return result, total, rows.Err()
}

// CreateCommunication inserts a change communication campaign record
func (r *ocmRepository) CreateCommunication(ctx context.Context, c *model.OCMCommunication) error {
	query := `
		INSERT INTO ocm_communications (
			id, workspace_id, program_id, channel, title, audience_group,
			message, owner_id, status, scheduled_at, sent_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.WorkspaceID, c.ProgramID, c.Channel, c.Title, c.AudienceGroup,
		c.Message, c.OwnerID, c.Status, c.ScheduledAt, c.SentAt, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func scanOCMCommunication(row interface{ Scan(dest ...any) error }) (*model.OCMCommunication, error) {
	var c model.OCMCommunication
	var msg, owner sql.NullString
	var schedAt, sentAt sql.NullTime
	if err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.ProgramID, &c.Channel, &c.Title, &c.AudienceGroup,
		&msg, &owner, &c.Status, &schedAt, &sentAt, &c.CreatedAt, &c.UpdatedAt,
	); err != nil {
		return nil, err
	}
	c.Message = msg.String
	c.OwnerID = owner.String
	if schedAt.Valid {
		t := schedAt.Time
		c.ScheduledAt = &t
	}
	if sentAt.Valid {
		t := sentAt.Time
		c.SentAt = &t
	}
	return &c, nil
}

// GetCommunicationByID fetches a change communication by ID
func (r *ocmRepository) GetCommunicationByID(ctx context.Context, id string) (*model.OCMCommunication, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, program_id, channel, title, audience_group,
		       message, owner_id, status, scheduled_at, sent_at, created_at, updated_at
		FROM ocm_communications WHERE id = ?
	`, id)
	c, err := scanOCMCommunication(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrOCMCommNotFound
	}
	return c, err
}

// UpdateCommunication updates a change communication
func (r *ocmRepository) UpdateCommunication(ctx context.Context, c *model.OCMCommunication) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE ocm_communications
		SET title = ?, message = ?, status = ?, scheduled_at = ?, sent_at = ?, updated_at = ?
		WHERE id = ?
	`, c.Title, c.Message, c.Status, c.ScheduledAt, c.SentAt, c.UpdatedAt, c.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrOCMCommNotFound
	}
	return nil
}

// DeleteCommunication removes a change communication by ID
func (r *ocmRepository) DeleteCommunication(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM ocm_communications WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrOCMCommNotFound
	}
	return nil
}

// ListCommunications queries change communications with filtering and pagination
func (r *ocmRepository) ListCommunications(ctx context.Context, filter model.OCMCommunicationFilter) ([]model.OCMCommunication, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProgramID != "" {
		where = append(where, "program_id = ?")
		args = append(args, filter.ProgramID)
	}
	if filter.Channel != "" {
		where = append(where, "channel = ?")
		args = append(args, filter.Channel)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM ocm_communications WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, program_id, channel, title, audience_group,
		       message, owner_id, status, scheduled_at, sent_at, created_at, updated_at
		FROM ocm_communications WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.OCMCommunication, 0)
	for rows.Next() {
		c, err := scanOCMCommunication(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *c)
	}
	return result, total, rows.Err()
}

// GetOCMAnalytics aggregates executive OCM readiness, ADKAR averages, and communication KPIs
func (r *ocmRepository) GetOCMAnalytics(ctx context.Context, workspaceID string) (*model.OCMAnalytics, error) {
	stats := &model.OCMAnalytics{
		StatusDistribution: make(map[string]int),
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ocm_programs WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalPrograms)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ocm_programs WHERE workspace_id = ? AND status IN (?, ?)`, workspaceID, model.OCMStatusActive, model.OCMStatusStabilizing).Scan(&stats.ActivePrograms)

	var totalPeople sql.NullInt64
	var avgReady sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `SELECT SUM(impacted_headcount), AVG(readiness_score) FROM ocm_programs WHERE workspace_id = ?`, workspaceID).Scan(&totalPeople, &avgReady)
	if totalPeople.Valid {
		stats.TotalImpactedPeople = int(totalPeople.Int64)
	}
	if avgReady.Valid {
		stats.AvgReadinessScore = math.Round(avgReady.Float64*100) / 100
	}

	stRows, err := r.db.QueryContext(ctx, `SELECT status, COUNT(*) FROM ocm_programs WHERE workspace_id = ? GROUP BY status`, workspaceID)
	if err == nil {
		defer stRows.Close()
		for stRows.Next() {
			var st string
			var cnt int
			if scanErr := stRows.Scan(&st, &cnt); scanErr == nil {
				stats.StatusDistribution[st] = cnt
			}
		}
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ocm_assessments WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalAssessments)
	var avgA, avgD, avgK, avgAb, avgR sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `
		SELECT AVG(awareness), AVG(desire), AVG(knowledge), AVG(ability), AVG(reinforcement)
		FROM ocm_assessments WHERE workspace_id = ?
	`, workspaceID).Scan(&avgA, &avgD, &avgK, &avgAb, &avgR)
	if avgA.Valid {
		stats.AvgAwareness = math.Round(avgA.Float64*100) / 100
	}
	if avgD.Valid {
		stats.AvgDesire = math.Round(avgD.Float64*100) / 100
	}
	if avgK.Valid {
		stats.AvgKnowledge = math.Round(avgK.Float64*100) / 100
	}
	if avgAb.Valid {
		stats.AvgAbility = math.Round(avgAb.Float64*100) / 100
	}
	if avgR.Valid {
		stats.AvgReinforcement = math.Round(avgR.Float64*100) / 100
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ocm_communications WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalCommunications)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM ocm_communications WHERE workspace_id = ? AND status = ?`, workspaceID, model.OCMCommSent).Scan(&stats.SentCommunications)

	// Composite OCM Readiness Index (0-100)
	// Weighted: 70% average program readiness score, 30% communication execution ratio
	readyPart := stats.AvgReadinessScore
	if stats.TotalPrograms == 0 {
		readyPart = 100.0
	}
	commPart := 100.0
	if stats.TotalCommunications > 0 {
		commPart = (float64(stats.SentCommunications) / float64(stats.TotalCommunications)) * 100.0
	}
	index := 0.70*readyPart + 0.30*commPart
	if index < 0 {
		index = 0
	}
	if index > 100 {
		index = 100
	}
	stats.OCMReadinessIndex = math.Round(index*100) / 100

	return stats, nil
}
