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
	ErrSDLCArtifactNotFound     = errors.New("SDLC artifact not found")
	ErrSDLCArtifactCodeConflict = errors.New("SDLC artifact with this code already exists")
)

// SDLCRepository defines persistence operations for ITIL 4 Software Development & Lifecycle Governance
type SDLCRepository interface {
	CreateArtifact(ctx context.Context, a *model.SDLCArtifact) error
	GetArtifactByID(ctx context.Context, id string) (*model.SDLCArtifact, error)
	UpdateArtifact(ctx context.Context, a *model.SDLCArtifact) error
	DeleteArtifact(ctx context.Context, id string) error
	ListArtifacts(ctx context.Context, filter model.SDLCArtifactFilter) ([]model.SDLCArtifact, int, error)
	GetSDLCAnalytics(ctx context.Context, workspaceID string) (*model.SDLCAnalytics, error)
}

type sdlcRepository struct {
	db *sql.DB
}

// NewSDLCRepository creates a SQLite-backed SDLCRepository
func NewSDLCRepository(db *sql.DB) SDLCRepository {
	return &sdlcRepository{db: db}
}

func (r *sdlcRepository) CreateArtifact(ctx context.Context, a *model.SDLCArtifact) error {
	query := `
		INSERT INTO sdlc_artifacts (
			id, workspace_id, code, name, artifact_type, language, repo_url,
			cicd_maturity, test_coverage_pct, tech_debt_score, lead_time_hours,
			owner_id, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.ExecContext(ctx, query,
		a.ID, a.WorkspaceID, a.Code, a.Name, a.ArtifactType, a.Language, a.RepoURL,
		a.CICDMaturity, a.TestCoveragePct, a.TechDebtScore, a.LeadTimeHours,
		a.OwnerID, a.Status, a.CreatedAt, a.UpdatedAt,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			return ErrSDLCArtifactCodeConflict
		}
		return err
	}
	return nil
}

func scanSDLCArtifact(row interface{ Scan(dest ...any) error }) (*model.SDLCArtifact, error) {
	var a model.SDLCArtifact
	var repoURL, owner sql.NullString
	if err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.Code, &a.Name, &a.ArtifactType, &a.Language, &repoURL,
		&a.CICDMaturity, &a.TestCoveragePct, &a.TechDebtScore, &a.LeadTimeHours,
		&owner, &a.Status, &a.CreatedAt, &a.UpdatedAt,
	); err != nil {
		return nil, err
	}
	a.RepoURL = repoURL.String
	a.OwnerID = owner.String
	return &a, nil
}

func (r *sdlcRepository) GetArtifactByID(ctx context.Context, id string) (*model.SDLCArtifact, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT id, workspace_id, code, name, artifact_type, language, repo_url,
		       cicd_maturity, test_coverage_pct, tech_debt_score, lead_time_hours,
		       owner_id, status, created_at, updated_at
		FROM sdlc_artifacts WHERE id = ?
	`, id)
	a, err := scanSDLCArtifact(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrSDLCArtifactNotFound
	}
	return a, err
}

func (r *sdlcRepository) UpdateArtifact(ctx context.Context, a *model.SDLCArtifact) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE sdlc_artifacts
		SET name = ?, cicd_maturity = ?, test_coverage_pct = ?, tech_debt_score = ?,
		    lead_time_hours = ?, owner_id = ?, status = ?, updated_at = ?
		WHERE id = ?
	`, a.Name, a.CICDMaturity, a.TestCoveragePct, a.TechDebtScore,
		a.LeadTimeHours, a.OwnerID, a.Status, a.UpdatedAt, a.ID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrSDLCArtifactNotFound
	}
	return nil
}

func (r *sdlcRepository) DeleteArtifact(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM sdlc_artifacts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return ErrSDLCArtifactNotFound
	}
	return nil
}

func (r *sdlcRepository) ListArtifacts(ctx context.Context, filter model.SDLCArtifactFilter) ([]model.SDLCArtifact, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.WorkspaceID != "" {
		where = append(where, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ArtifactType != "" {
		where = append(where, "artifact_type = ?")
		args = append(args, filter.ArtifactType)
	}
	if filter.Language != "" {
		where = append(where, "LOWER(language) = ?")
		args = append(args, strings.ToLower(filter.Language))
	}
	if filter.CICDMaturity != "" {
		where = append(where, "cicd_maturity = ?")
		args = append(args, filter.CICDMaturity)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		where = append(where, "(LOWER(name) LIKE ? OR LOWER(code) LIKE ?)")
		q := "%" + strings.ToLower(filter.Search) + "%"
		args = append(args, q, q)
	}

	whereSQL := strings.Join(where, " AND ")
	var total int
	if err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM sdlc_artifacts WHERE %s", whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, artifact_type, language, repo_url,
		       cicd_maturity, test_coverage_pct, tech_debt_score, lead_time_hours,
		       owner_id, status, created_at, updated_at
		FROM sdlc_artifacts WHERE %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?
	`, whereSQL)
	queryArgs := append(args, limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	result := make([]model.SDLCArtifact, 0)
	for rows.Next() {
		a, err := scanSDLCArtifact(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, *a)
	}
	return result, total, rows.Err()
}

func (r *sdlcRepository) GetSDLCAnalytics(ctx context.Context, workspaceID string) (*model.SDLCAnalytics, error) {
	stats := &model.SDLCAnalytics{
		MaturityDistribution: make(map[string]int),
		LanguageDistribution: make(map[string]int),
	}

	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sdlc_artifacts WHERE workspace_id = ?`, workspaceID).Scan(&stats.TotalArtifacts)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sdlc_artifacts WHERE workspace_id = ? AND status = ?`, workspaceID, model.SDLCStatusActive).Scan(&stats.ActiveArtifacts)
	_ = r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sdlc_artifacts WHERE workspace_id = ? AND cicd_maturity = ?`, workspaceID, model.CICDCdProduction).Scan(&stats.ProdCDArtifacts)

	var avgCov, avgDebt, avgLead sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, `
		SELECT AVG(test_coverage_pct), AVG(tech_debt_score), AVG(lead_time_hours)
		FROM sdlc_artifacts WHERE workspace_id = ?
	`, workspaceID).Scan(&avgCov, &avgDebt, &avgLead)
	if avgCov.Valid {
		stats.AvgTestCoveragePct = math.Round(avgCov.Float64*100) / 100
	}
	if avgDebt.Valid {
		stats.AvgTechDebtScore = math.Round(avgDebt.Float64*100) / 100
	}
	if avgLead.Valid {
		stats.AvgLeadTimeHours = math.Round(avgLead.Float64*100) / 100
	}

	matRows, err := r.db.QueryContext(ctx, `SELECT cicd_maturity, COUNT(*) FROM sdlc_artifacts WHERE workspace_id = ? GROUP BY cicd_maturity`, workspaceID)
	if err == nil {
		defer matRows.Close()
		for matRows.Next() {
			var mat string
			var cnt int
			if scanErr := matRows.Scan(&mat, &cnt); scanErr == nil {
				stats.MaturityDistribution[mat] = cnt
			}
		}
	}

	langRows, err := r.db.QueryContext(ctx, `SELECT language, COUNT(*) FROM sdlc_artifacts WHERE workspace_id = ? GROUP BY language`, workspaceID)
	if err == nil {
		defer langRows.Close()
		for langRows.Next() {
			var lang string
			var cnt int
			if scanErr := langRows.Scan(&lang, &cnt); scanErr == nil {
				stats.LanguageDistribution[lang] = cnt
			}
		}
	}

	// Composite SDLC Maturity Index (0-100)
	// Weighted: 40% avg test coverage, 30% inverse avg tech debt, 30% production CD adoption ratio
	cdRatio := 100.0
	if stats.TotalArtifacts > 0 {
		cdRatio = (float64(stats.ProdCDArtifacts) / float64(stats.TotalArtifacts)) * 100.0
	}
	debtScore := 100.0 - stats.AvgTechDebtScore
	if debtScore < 0 {
		debtScore = 0
	}
	covScore := stats.AvgTestCoveragePct
	if stats.TotalArtifacts == 0 {
		covScore = 100.0
	}
	index := 0.40*covScore + 0.30*debtScore + 0.30*cdRatio
	if index < 0 {
		index = 0
	}
	if index > 100 {
		index = 100
	}
	stats.SDLCMaturityIndex = math.Round(index*100) / 100

	return stats, nil
}
