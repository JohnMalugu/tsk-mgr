package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// IDPRepository defines persistence operations for the Internal Developer Portal
type IDPRepository interface {
	CreateComponent(c *model.SoftwareComponent) error
	GetComponentByID(id string) (*model.SoftwareComponent, error)
	ListComponents(filter model.SoftwareComponentFilter) ([]model.SoftwareComponent, int, error)
	UpdateComponent(c *model.SoftwareComponent) error
	UpdateComponentMaturity(id string, score float64) error
	DeleteComponent(id string) error

	CreateTemplate(t *model.GoldenTemplate) error
	GetTemplateByID(id string) (*model.GoldenTemplate, error)
	ListTemplates(filter model.GoldenTemplateFilter) ([]model.GoldenTemplate, int, error)
	IncrementTemplateUsage(id string) error
	DeleteTemplate(id string) error

	CreateScaffoldRun(run *model.ScaffoldRun) error
	GetScaffoldRunByID(id string) (*model.ScaffoldRun, error)
	ListScaffoldRuns(filter model.ScaffoldRunFilter) ([]model.ScaffoldRun, int, error)
	UpdateScaffoldRun(run *model.ScaffoldRun) error
	DeleteScaffoldRun(id string) error

	CreateTechDoc(doc *model.TechDocSite) error
	GetTechDocByID(id string) (*model.TechDocSite, error)
	ListTechDocs(filter model.TechDocSiteFilter) ([]model.TechDocSite, int, error)
	UpdateTechDoc(doc *model.TechDocSite) error
	DeleteTechDoc(id string) error

	CreateScorecardCheck(sc *model.ScorecardCheck) error
	ListScorecardChecks(filter model.ScorecardCheckFilter) ([]model.ScorecardCheck, int, error)
	GetComponentAvgScorecardScore(componentID string) (float64, error)
	DeleteScorecardCheck(id string) error

	GetIDPAnalytics(workspaceID string) (*model.IDPAnalytics, error)
}

type sqliteIDPRepository struct {
	db *sql.DB
}

// NewIDPRepository creates a new SQLite-backed IDPRepository
func NewIDPRepository(db *sql.DB) IDPRepository {
	return &sqliteIDPRepository{db: db}
}

func scanSoftwareComponent(row interface{ Scan(...any) error }) (*model.SoftwareComponent, error) {
	var c model.SoftwareComponent
	var desc, repoURL, lang sql.NullString
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.Code, &c.Name, &desc, &c.ComponentType,
		&c.Lifecycle, &c.Tier, &c.OwnerTeam, &repoURL, &lang, &c.MaturityScore,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.Description = desc.String
	c.RepoURL = repoURL.String
	c.Language = lang.String
	return &c, nil
}

func (r *sqliteIDPRepository) CreateComponent(c *model.SoftwareComponent) error {
	query := `
		INSERT INTO idp_components (
			id, workspace_id, code, name, description, component_type, lifecycle,
			tier, owner_team, repo_url, language, maturity_score, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		c.ID, c.WorkspaceID, c.Code, c.Name, c.Description, c.ComponentType, c.Lifecycle,
		c.Tier, c.OwnerTeam, c.RepoURL, c.Language, c.MaturityScore, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *sqliteIDPRepository) GetComponentByID(id string) (*model.SoftwareComponent, error) {
	query := `
		SELECT id, workspace_id, code, name, description, component_type, lifecycle,
		       tier, owner_team, repo_url, language, maturity_score, created_at, updated_at
		FROM idp_components WHERE id = ?
	`
	c, err := scanSoftwareComponent(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("software component not found: %s", id)
	}
	return c, err
}

func (r *sqliteIDPRepository) ListComponents(filter model.SoftwareComponentFilter) ([]model.SoftwareComponent, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ComponentType != "" {
		conds = append(conds, "component_type = ?")
		args = append(args, filter.ComponentType)
	}
	if filter.Lifecycle != "" {
		conds = append(conds, "lifecycle = ?")
		args = append(args, filter.Lifecycle)
	}
	if filter.Tier != "" {
		conds = append(conds, "tier = ?")
		args = append(args, filter.Tier)
	}
	if filter.OwnerTeam != "" {
		conds = append(conds, "owner_team = ?")
		args = append(args, filter.OwnerTeam)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ? OR owner_team LIKE ?)")
		like := "%" + filter.Search + "%"
		args = append(args, like, like, like)
	}

	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM idp_components "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, description, component_type, lifecycle,
		       tier, owner_team, repo_url, language, maturity_score, created_at, updated_at
		FROM idp_components %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SoftwareComponent, 0)
	for rows.Next() {
		c, err := scanSoftwareComponent(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *c)
	}
	return items, total, rows.Err()
}

func (r *sqliteIDPRepository) UpdateComponent(c *model.SoftwareComponent) error {
	c.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE idp_components
		SET description = ?, lifecycle = ?, tier = ?, owner_team = ?, repo_url = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, c.Description, c.Lifecycle, c.Tier, c.OwnerTeam, c.RepoURL, c.UpdatedAt, c.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("software component not found: %s", c.ID)
	}
	return nil
}

func (r *sqliteIDPRepository) UpdateComponentMaturity(id string, score float64) error {
	_, err := r.db.Exec(`UPDATE idp_components SET maturity_score = ?, updated_at = ? WHERE id = ?`, score, time.Now().UTC(), id)
	return err
}

func (r *sqliteIDPRepository) DeleteComponent(id string) error {
	res, err := r.db.Exec("DELETE FROM idp_components WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("software component not found: %s", id)
	}
	return nil
}

func scanGoldenTemplate(row interface{ Scan(...any) error }) (*model.GoldenTemplate, error) {
	var t model.GoldenTemplate
	var maint sql.NullString
	err := row.Scan(
		&t.ID, &t.WorkspaceID, &t.Code, &t.Name, &t.Category, &t.TechStack,
		&t.Version, &t.UsageCount, &t.Status, &maint, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	t.MaintainerTeam = maint.String
	return &t, nil
}

func (r *sqliteIDPRepository) CreateTemplate(t *model.GoldenTemplate) error {
	query := `
		INSERT INTO idp_templates (
			id, workspace_id, code, name, category, tech_stack, version,
			usage_count, status, maintainer_team, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		t.ID, t.WorkspaceID, t.Code, t.Name, t.Category, t.TechStack, t.Version,
		t.UsageCount, t.Status, t.MaintainerTeam, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *sqliteIDPRepository) GetTemplateByID(id string) (*model.GoldenTemplate, error) {
	query := `
		SELECT id, workspace_id, code, name, category, tech_stack, version,
		       usage_count, status, maintainer_team, created_at, updated_at
		FROM idp_templates WHERE id = ?
	`
	t, err := scanGoldenTemplate(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("golden template not found: %s", id)
	}
	return t, err
}

func (r *sqliteIDPRepository) ListTemplates(filter model.GoldenTemplateFilter) ([]model.GoldenTemplate, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Category != "" {
		conds = append(conds, "category = ?")
		args = append(args, filter.Category)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM idp_templates "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, category, tech_stack, version,
		       usage_count, status, maintainer_team, created_at, updated_at
		FROM idp_templates %s
		ORDER BY usage_count DESC, updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.GoldenTemplate, 0)
	for rows.Next() {
		t, err := scanGoldenTemplate(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *t)
	}
	return items, total, rows.Err()
}

func (r *sqliteIDPRepository) IncrementTemplateUsage(id string) error {
	_, err := r.db.Exec(`UPDATE idp_templates SET usage_count = usage_count + 1, updated_at = ? WHERE id = ?`, time.Now().UTC(), id)
	return err
}

func (r *sqliteIDPRepository) DeleteTemplate(id string) error {
	res, err := r.db.Exec("DELETE FROM idp_templates WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("golden template not found: %s", id)
	}
	return nil
}

func scanScaffoldRun(row interface{ Scan(...any) error }) (*model.ScaffoldRun, error) {
	var sr model.ScaffoldRun
	var reqBy, repo sql.NullString
	var completed sql.NullTime
	err := row.Scan(
		&sr.ID, &sr.WorkspaceID, &sr.TemplateID, &sr.ComponentName, &reqBy,
		&repo, &sr.Status, &sr.DurationSeconds, &completed, &sr.CreatedAt, &sr.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	sr.RequestedBy = reqBy.String
	sr.TargetRepo = repo.String
	if completed.Valid {
		t := completed.Time
		sr.CompletedAt = &t
	}
	return &sr, nil
}

func (r *sqliteIDPRepository) CreateScaffoldRun(run *model.ScaffoldRun) error {
	query := `
		INSERT INTO idp_scaffold_runs (
			id, workspace_id, template_id, component_name, requested_by, target_repo,
			status, duration_seconds, completed_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		run.ID, run.WorkspaceID, run.TemplateID, run.ComponentName, run.RequestedBy,
		run.TargetRepo, run.Status, run.DurationSeconds, run.CompletedAt, run.CreatedAt, run.UpdatedAt,
	)
	return err
}

func (r *sqliteIDPRepository) GetScaffoldRunByID(id string) (*model.ScaffoldRun, error) {
	query := `
		SELECT id, workspace_id, template_id, component_name, requested_by, target_repo,
		       status, duration_seconds, completed_at, created_at, updated_at
		FROM idp_scaffold_runs WHERE id = ?
	`
	sr, err := scanScaffoldRun(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("scaffold run not found: %s", id)
	}
	return sr, err
}

func (r *sqliteIDPRepository) ListScaffoldRuns(filter model.ScaffoldRunFilter) ([]model.ScaffoldRun, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.TemplateID != "" {
		conds = append(conds, "template_id = ?")
		args = append(args, filter.TemplateID)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM idp_scaffold_runs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, template_id, component_name, requested_by, target_repo,
		       status, duration_seconds, completed_at, created_at, updated_at
		FROM idp_scaffold_runs %s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	runs := make([]model.ScaffoldRun, 0)
	for rows.Next() {
		sr, err := scanScaffoldRun(rows)
		if err != nil {
			return nil, 0, err
		}
		runs = append(runs, *sr)
	}
	return runs, total, rows.Err()
}

func (r *sqliteIDPRepository) UpdateScaffoldRun(run *model.ScaffoldRun) error {
	run.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE idp_scaffold_runs
		SET status = ?, duration_seconds = ?, target_repo = ?, completed_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, run.Status, run.DurationSeconds, run.TargetRepo, run.CompletedAt, run.UpdatedAt, run.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("scaffold run not found: %s", run.ID)
	}
	return nil
}

func (r *sqliteIDPRepository) DeleteScaffoldRun(id string) error {
	res, err := r.db.Exec("DELETE FROM idp_scaffold_runs WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("scaffold run not found: %s", id)
	}
	return nil
}

func scanTechDocSite(row interface{ Scan(...any) error }) (*model.TechDocSite, error) {
	var d model.TechDocSite
	var pub sql.NullTime
	err := row.Scan(
		&d.ID, &d.WorkspaceID, &d.ComponentID, &d.Title, &d.RepoPath,
		&d.CoveragePct, &d.Status, &pub, &d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if pub.Valid {
		t := pub.Time
		d.LastPublishedAt = &t
	}
	return &d, nil
}

func (r *sqliteIDPRepository) CreateTechDoc(doc *model.TechDocSite) error {
	query := `
		INSERT INTO idp_techdocs (
			id, workspace_id, component_id, title, repo_path, coverage_pct,
			status, last_published_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		doc.ID, doc.WorkspaceID, doc.ComponentID, doc.Title, doc.RepoPath,
		doc.CoveragePct, doc.Status, doc.LastPublishedAt, doc.CreatedAt, doc.UpdatedAt,
	)
	return err
}

func (r *sqliteIDPRepository) GetTechDocByID(id string) (*model.TechDocSite, error) {
	query := `
		SELECT id, workspace_id, component_id, title, repo_path, coverage_pct,
		       status, last_published_at, created_at, updated_at
		FROM idp_techdocs WHERE id = ?
	`
	d, err := scanTechDocSite(r.db.QueryRow(query, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fmt.Errorf("techdoc site not found: %s", id)
	}
	return d, err
}

func (r *sqliteIDPRepository) ListTechDocs(filter model.TechDocSiteFilter) ([]model.TechDocSite, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ComponentID != "" {
		conds = append(conds, "component_id = ?")
		args = append(args, filter.ComponentID)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM idp_techdocs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, component_id, title, repo_path, coverage_pct,
		       status, last_published_at, created_at, updated_at
		FROM idp_techdocs %s
		ORDER BY updated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	docs := make([]model.TechDocSite, 0)
	for rows.Next() {
		d, err := scanTechDocSite(rows)
		if err != nil {
			return nil, 0, err
		}
		docs = append(docs, *d)
	}
	return docs, total, rows.Err()
}

func (r *sqliteIDPRepository) UpdateTechDoc(doc *model.TechDocSite) error {
	doc.UpdatedAt = time.Now().UTC()
	query := `
		UPDATE idp_techdocs
		SET coverage_pct = ?, status = ?, last_published_at = ?, updated_at = ?
		WHERE id = ?
	`
	res, err := r.db.Exec(query, doc.CoveragePct, doc.Status, doc.LastPublishedAt, doc.UpdatedAt, doc.ID)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("techdoc site not found: %s", doc.ID)
	}
	return nil
}

func (r *sqliteIDPRepository) DeleteTechDoc(id string) error {
	res, err := r.db.Exec("DELETE FROM idp_techdocs WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("techdoc site not found: %s", id)
	}
	return nil
}

func (r *sqliteIDPRepository) CreateScorecardCheck(sc *model.ScorecardCheck) error {
	query := `
		INSERT INTO idp_scorecards (
			id, workspace_id, component_id, category, check_name, score, status, details, evaluated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(
		query,
		sc.ID, sc.WorkspaceID, sc.ComponentID, sc.Category, sc.CheckName,
		sc.Score, sc.Status, sc.Details, sc.EvaluatedAt,
	)
	return err
}

func (r *sqliteIDPRepository) ListScorecardChecks(filter model.ScorecardCheckFilter) ([]model.ScorecardCheck, int, error) {
	var conds []string
	var args []any

	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ComponentID != "" {
		conds = append(conds, "component_id = ?")
		args = append(args, filter.ComponentID)
	}
	if filter.Category != "" {
		conds = append(conds, "category = ?")
		args = append(args, filter.Category)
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
	if err := r.db.QueryRow("SELECT COUNT(*) FROM idp_scorecards "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, component_id, category, check_name, score, status, details, evaluated_at
		FROM idp_scorecards %s
		ORDER BY evaluated_at DESC
		LIMIT ? OFFSET ?
	`, where)

	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	checks := make([]model.ScorecardCheck, 0)
	for rows.Next() {
		var sc model.ScorecardCheck
		var details sql.NullString
		if err := rows.Scan(
			&sc.ID, &sc.WorkspaceID, &sc.ComponentID, &sc.Category, &sc.CheckName,
			&sc.Score, &sc.Status, &details, &sc.EvaluatedAt,
		); err != nil {
			return nil, 0, err
		}
		sc.Details = details.String
		checks = append(checks, sc)
	}
	return checks, total, rows.Err()
}

func (r *sqliteIDPRepository) GetComponentAvgScorecardScore(componentID string) (float64, error) {
	var avg sql.NullFloat64
	if err := r.db.QueryRow(`SELECT AVG(score) FROM idp_scorecards WHERE component_id = ?`, componentID).Scan(&avg); err != nil {
		return 0, err
	}
	if !avg.Valid {
		return 0, nil
	}
	return avg.Float64, nil
}

func (r *sqliteIDPRepository) DeleteScorecardCheck(id string) error {
	res, err := r.db.Exec("DELETE FROM idp_scorecards WHERE id = ?", id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("scorecard check not found: %s", id)
	}
	return nil
}

func (r *sqliteIDPRepository) getIDPComponentTypeBreakdown(workspaceID string) map[string]int {
	m := make(map[string]int)
	rows, err := r.db.Query(`SELECT component_type, COUNT(*) FROM idp_components WHERE workspace_id = ? GROUP BY component_type`, workspaceID)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v int
		if scanErr := rows.Scan(&k, &v); scanErr == nil {
			m[k] = v
		}
	}
	return m
}

func (r *sqliteIDPRepository) getIDPLifecycleBreakdown(workspaceID string) map[string]int {
	m := make(map[string]int)
	rows, err := r.db.Query(`SELECT lifecycle, COUNT(*) FROM idp_components WHERE workspace_id = ? GROUP BY lifecycle`, workspaceID)
	if err != nil {
		return m
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v int
		if scanErr := rows.Scan(&k, &v); scanErr == nil {
			m[k] = v
		}
	}
	return m
}

func (r *sqliteIDPRepository) GetIDPAnalytics(workspaceID string) (*model.IDPAnalytics, error) {
	a := &model.IDPAnalytics{
		WorkspaceID:            workspaceID,
		ComponentTypeBreakdown: r.getIDPComponentTypeBreakdown(workspaceID),
		LifecycleBreakdown:     r.getIDPLifecycleBreakdown(workspaceID),
		EvaluatedAt:            time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_components WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalComponents)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_components WHERE workspace_id = ? AND lifecycle = 'production'`, workspaceID).Scan(&a.ProductionComponents)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_components WHERE workspace_id = ? AND tier = 'tier_1'`, workspaceID).Scan(&a.Tier1Components)

	var avgMat sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(maturity_score) FROM idp_components WHERE workspace_id = ?`, workspaceID).Scan(&avgMat)
	if avgMat.Valid {
		a.AvgMaturityScore = avgMat.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_templates WHERE workspace_id = ? AND status = 'published'`, workspaceID).Scan(&a.PublishedTemplates)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_scaffold_runs WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalScaffoldRuns)

	var succeededRuns int
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_scaffold_runs WHERE workspace_id = ? AND status = 'succeeded'`, workspaceID).Scan(&succeededRuns)
	if a.TotalScaffoldRuns > 0 {
		a.ScaffoldSuccessRatePct = (float64(succeededRuns) / float64(a.TotalScaffoldRuns)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_techdocs WHERE workspace_id = ? AND status = 'fresh'`, workspaceID).Scan(&a.FreshTechDocs)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_techdocs WHERE workspace_id = ? AND status = 'stale'`, workspaceID).Scan(&a.StaleTechDocs)
	var avgDoc sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(coverage_pct) FROM idp_techdocs WHERE workspace_id = ?`, workspaceID).Scan(&avgDoc)
	if avgDoc.Valid {
		a.AvgDocCoveragePct = avgDoc.Float64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_scorecards WHERE workspace_id = ? AND status = 'pass'`, workspaceID).Scan(&a.PassingScorecardChecks)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM idp_scorecards WHERE workspace_id = ? AND status = 'fail'`, workspaceID).Scan(&a.FailingScorecardChecks)

	// Composite DeveloperPlatformIndex (0-100): blend of maturity (50%), doc coverage (25%), and scaffold success (25%)
	idx := (a.AvgMaturityScore * 0.5) + (a.AvgDocCoveragePct * 0.25) + (a.ScaffoldSuccessRatePct * 0.25)
	if idx < 0 {
		idx = 0
	}
	if idx > 100 {
		idx = 100
	}
	a.DeveloperPlatformIndex = idx

	return a, nil
}
