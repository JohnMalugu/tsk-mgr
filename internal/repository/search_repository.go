package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// SearchRepository defines persistence operations for search indices, aliases, synonyms, reindex jobs, and query profiles
type SearchRepository interface {
	CreateIndex(idx *model.SearchIndex) error
	GetIndexByID(id string) (*model.SearchIndex, error)
	ListIndices(filter model.SearchIndexFilter) ([]model.SearchIndex, int, error)
	UpdateIndex(idx *model.SearchIndex) error
	DeleteIndex(id string) error

	CreateAlias(a *model.SearchAlias) error
	GetAliasByID(id string) (*model.SearchAlias, error)
	ListAliases(workspaceID, indexID string) ([]model.SearchAlias, error)
	SwapAliasTarget(id, targetIndexID string) error
	DeleteAlias(id string) error

	CreateSynonym(s *model.SearchSynonym) error
	ListSynonymsByIndex(indexID string) ([]model.SearchSynonym, error)
	DeleteSynonym(id string) error

	CreateReindexJob(j *model.SearchReindexJob) error
	GetReindexJobByID(id string) (*model.SearchReindexJob, error)
	ListReindexJobs(filter model.SearchReindexFilter) ([]model.SearchReindexJob, int, error)
	UpdateReindexJob(j *model.SearchReindexJob) error
	DeleteReindexJob(id string) error

	CreateQueryProfile(p *model.SearchQueryProfile) error
	ListQueryProfiles(filter model.SearchQueryProfileFilter) ([]model.SearchQueryProfile, int, error)
	DeleteQueryProfile(id string) error

	GetSearchAnalytics(workspaceID string) (*model.SearchAnalytics, error)
}

type sqliteSearchRepository struct {
	db *sql.DB
}

// NewSearchRepository creates a new SQLite-backed SearchRepository
func NewSearchRepository(db *sql.DB) SearchRepository {
	return &sqliteSearchRepository{db: db}
}

func scanSearchIndex(row interface{ Scan(...any) error }) (*model.SearchIndex, error) {
	var idx model.SearchIndex
	var owner sql.NullString
	err := row.Scan(
		&idx.ID, &idx.WorkspaceID, &idx.Code, &idx.Name, &idx.Engine,
		&idx.PrimaryShards, &idx.Replicas, &idx.DocCount, &idx.SizeMB,
		&idx.Status, &owner, &idx.CreatedAt, &idx.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		idx.Owner = owner.String
	}
	return &idx, nil
}

func (r *sqliteSearchRepository) CreateIndex(idx *model.SearchIndex) error {
	_, err := r.db.Exec(`
		INSERT INTO search_indices (
			id, workspace_id, code, name, engine, primary_shards, replicas,
			doc_count, size_mb, status, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		idx.ID, idx.WorkspaceID, idx.Code, idx.Name, idx.Engine, idx.PrimaryShards, idx.Replicas,
		idx.DocCount, idx.SizeMB, idx.Status, idx.Owner, idx.CreatedAt, idx.UpdatedAt,
	)
	return err
}

func (r *sqliteSearchRepository) GetIndexByID(id string) (*model.SearchIndex, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, name, engine, primary_shards, replicas,
		       doc_count, size_mb, status, owner, created_at, updated_at
		FROM search_indices WHERE id = ?`, id)
	idx, err := scanSearchIndex(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("search index not found: %s", id)
		}
		return nil, err
	}
	return idx, nil
}

func (r *sqliteSearchRepository) ListIndices(filter model.SearchIndexFilter) ([]model.SearchIndex, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Engine != "" {
		conds = append(conds, "engine = ?")
		args = append(args, filter.Engine)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM search_indices "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, engine, primary_shards, replicas,
		       doc_count, size_mb, status, owner, created_at, updated_at
		FROM search_indices %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SearchIndex, 0)
	for rows.Next() {
		idx, err := scanSearchIndex(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *idx)
	}
	return items, total, rows.Err()
}

func (r *sqliteSearchRepository) UpdateIndex(idx *model.SearchIndex) error {
	idx.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE search_indices
		SET replicas = ?, doc_count = ?, size_mb = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		idx.Replicas, idx.DocCount, idx.SizeMB, idx.Status, idx.UpdatedAt, idx.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("search index not found: %s", idx.ID)
	}
	return nil
}

func (r *sqliteSearchRepository) DeleteIndex(id string) error {
	res, err := r.db.Exec("DELETE FROM search_indices WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("search index not found: %s", id)
	}
	return nil
}

func scanSearchAlias(row interface{ Scan(...any) error }) (*model.SearchAlias, error) {
	var a model.SearchAlias
	var filter sql.NullString
	err := row.Scan(
		&a.ID, &a.WorkspaceID, &a.IndexID, &a.AliasName,
		&a.IsWriteIdx, &filter, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if filter.Valid {
		a.FilterJSON = filter.String
	}
	return &a, nil
}

func (r *sqliteSearchRepository) CreateAlias(a *model.SearchAlias) error {
	_, err := r.db.Exec(`
		INSERT INTO search_aliases (
			id, workspace_id, index_id, alias_name, is_write_index, filter_json, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.WorkspaceID, a.IndexID, a.AliasName, a.IsWriteIdx, a.FilterJSON, a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func (r *sqliteSearchRepository) GetAliasByID(id string) (*model.SearchAlias, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, index_id, alias_name, is_write_index, filter_json, created_at, updated_at
		FROM search_aliases WHERE id = ?`, id)
	a, err := scanSearchAlias(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("search alias not found: %s", id)
		}
		return nil, err
	}
	return a, nil
}

func (r *sqliteSearchRepository) ListAliases(workspaceID, indexID string) ([]model.SearchAlias, error) {
	conds := []string{"1=1"}
	args := []any{}
	if workspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, workspaceID)
	}
	if indexID != "" {
		conds = append(conds, "index_id = ?")
		args = append(args, indexID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	rows, err := r.db.Query(fmt.Sprintf(`
		SELECT id, workspace_id, index_id, alias_name, is_write_index, filter_json, created_at, updated_at
		FROM search_aliases %s ORDER BY created_at DESC`, where), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.SearchAlias, 0)
	for rows.Next() {
		a, err := scanSearchAlias(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *a)
	}
	return items, rows.Err()
}

func (r *sqliteSearchRepository) SwapAliasTarget(id, targetIndexID string) error {
	res, err := r.db.Exec(`
		UPDATE search_aliases SET index_id = ?, updated_at = ? WHERE id = ?`,
		targetIndexID, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("search alias not found: %s", id)
	}
	return nil
}

func (r *sqliteSearchRepository) DeleteAlias(id string) error {
	res, err := r.db.Exec("DELETE FROM search_aliases WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("search alias not found: %s", id)
	}
	return nil
}

func (r *sqliteSearchRepository) CreateSynonym(s *model.SearchSynonym) error {
	_, err := r.db.Exec(`
		INSERT INTO search_synonyms (
			id, workspace_id, index_id, source_term, synonyms, rule_type, enabled, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.WorkspaceID, s.IndexID, s.SourceTerm, s.Synonyms, s.RuleType, s.Enabled, s.CreatedAt,
	)
	return err
}

func (r *sqliteSearchRepository) ListSynonymsByIndex(indexID string) ([]model.SearchSynonym, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, index_id, source_term, synonyms, rule_type, enabled, created_at
		FROM search_synonyms WHERE index_id = ? ORDER BY created_at DESC`, indexID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.SearchSynonym, 0)
	for rows.Next() {
		var s model.SearchSynonym
		if err := rows.Scan(
			&s.ID, &s.WorkspaceID, &s.IndexID, &s.SourceTerm,
			&s.Synonyms, &s.RuleType, &s.Enabled, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, s)
	}
	return items, rows.Err()
}

func (r *sqliteSearchRepository) DeleteSynonym(id string) error {
	res, err := r.db.Exec("DELETE FROM search_synonyms WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("search synonym not found: %s", id)
	}
	return nil
}

func scanSearchReindexJob(row interface{ Scan(...any) error }) (*model.SearchReindexJob, error) {
	var j model.SearchReindexJob
	var errMsg, reqBy sql.NullString
	var compAt sql.NullTime
	err := row.Scan(
		&j.ID, &j.WorkspaceID, &j.SourceIndexID, &j.TargetIndexID,
		&j.DocsMigrated, &j.DurationSeconds, &j.Status,
		&errMsg, &reqBy, &j.StartedAt, &compAt,
	)
	if err != nil {
		return nil, err
	}
	if errMsg.Valid {
		j.ErrorMessage = errMsg.String
	}
	if reqBy.Valid {
		j.RequestedBy = reqBy.String
	}
	if compAt.Valid {
		t := compAt.Time
		j.CompletedAt = &t
	}
	return &j, nil
}

func (r *sqliteSearchRepository) CreateReindexJob(j *model.SearchReindexJob) error {
	_, err := r.db.Exec(`
		INSERT INTO search_reindex_jobs (
			id, workspace_id, source_index_id, target_index_id, docs_migrated,
			duration_seconds, status, error_message, requested_by, started_at, completed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		j.ID, j.WorkspaceID, j.SourceIndexID, j.TargetIndexID, j.DocsMigrated,
		j.DurationSeconds, j.Status, j.ErrorMessage, j.RequestedBy, j.StartedAt, j.CompletedAt,
	)
	return err
}

func (r *sqliteSearchRepository) GetReindexJobByID(id string) (*model.SearchReindexJob, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, source_index_id, target_index_id, docs_migrated,
		       duration_seconds, status, error_message, requested_by, started_at, completed_at
		FROM search_reindex_jobs WHERE id = ?`, id)
	j, err := scanSearchReindexJob(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("reindex job not found: %s", id)
		}
		return nil, err
	}
	return j, nil
}

func (r *sqliteSearchRepository) ListReindexJobs(filter model.SearchReindexFilter) ([]model.SearchReindexJob, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.SourceIndexID != "" {
		conds = append(conds, "source_index_id = ?")
		args = append(args, filter.SourceIndexID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM search_reindex_jobs "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, source_index_id, target_index_id, docs_migrated,
		       duration_seconds, status, error_message, requested_by, started_at, completed_at
		FROM search_reindex_jobs %s
		ORDER BY started_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SearchReindexJob, 0)
	for rows.Next() {
		j, err := scanSearchReindexJob(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *j)
	}
	return items, total, rows.Err()
}

func (r *sqliteSearchRepository) UpdateReindexJob(j *model.SearchReindexJob) error {
	res, err := r.db.Exec(`
		UPDATE search_reindex_jobs
		SET docs_migrated = ?, duration_seconds = ?, status = ?, error_message = ?, completed_at = ?
		WHERE id = ?`,
		j.DocsMigrated, j.DurationSeconds, j.Status, j.ErrorMessage, j.CompletedAt, j.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("reindex job not found: %s", j.ID)
	}
	return nil
}

func (r *sqliteSearchRepository) DeleteReindexJob(id string) error {
	res, err := r.db.Exec("DELETE FROM search_reindex_jobs WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("reindex job not found: %s", id)
	}
	return nil
}

func (r *sqliteSearchRepository) CreateQueryProfile(p *model.SearchQueryProfile) error {
	_, err := r.db.Exec(`
		INSERT INTO search_query_profiles (
			id, workspace_id, index_id, query_pattern, avg_latency_ms, p95_latency_ms,
			zero_result_rate, click_through_rate, sample_count, recorded_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.WorkspaceID, p.IndexID, p.QueryPattern, p.AvgLatencyMs, p.P95LatencyMs,
		p.ZeroResultRate, p.ClickThruRate, p.SampleCount, p.RecordedAt,
	)
	return err
}

func (r *sqliteSearchRepository) ListQueryProfiles(filter model.SearchQueryProfileFilter) ([]model.SearchQueryProfile, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.IndexID != "" {
		conds = append(conds, "index_id = ?")
		args = append(args, filter.IndexID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM search_query_profiles "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, index_id, query_pattern, avg_latency_ms, p95_latency_ms,
		       zero_result_rate, click_through_rate, sample_count, recorded_at
		FROM search_query_profiles %s
		ORDER BY recorded_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.SearchQueryProfile, 0)
	for rows.Next() {
		var p model.SearchQueryProfile
		if err := rows.Scan(
			&p.ID, &p.WorkspaceID, &p.IndexID, &p.QueryPattern, &p.AvgLatencyMs,
			&p.P95LatencyMs, &p.ZeroResultRate, &p.ClickThruRate, &p.SampleCount, &p.RecordedAt,
		); err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	return items, total, rows.Err()
}

func (r *sqliteSearchRepository) DeleteQueryProfile(id string) error {
	res, err := r.db.Exec("DELETE FROM search_query_profiles WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("query profile not found: %s", id)
	}
	return nil
}

func (r *sqliteSearchRepository) GetSearchAnalytics(workspaceID string) (*model.SearchAnalytics, error) {
	a := &model.SearchAnalytics{
		WorkspaceID:     workspaceID,
		EngineBreakdown: make(map[string]int),
		EvaluatedAt:     time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_indices WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalIndices)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_indices WHERE workspace_id = ? AND status = 'green'`, workspaceID).Scan(&a.GreenIndices)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_indices WHERE workspace_id = ? AND status = 'yellow'`, workspaceID).Scan(&a.YellowIndices)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_indices WHERE workspace_id = ? AND status = 'red'`, workspaceID).Scan(&a.RedIndices)

	var sumDocs sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(doc_count) FROM search_indices WHERE workspace_id = ?`, workspaceID).Scan(&sumDocs)
	if sumDocs.Valid {
		a.TotalDocs = sumDocs.Int64
	}
	var sumSize sql.NullFloat64
	_ = r.db.QueryRow(`SELECT SUM(size_mb) FROM search_indices WHERE workspace_id = ?`, workspaceID).Scan(&sumSize)
	if sumSize.Valid {
		a.TotalSizeMB = sumSize.Float64
	}

	engRows, err := r.db.Query(`SELECT engine, COUNT(*) FROM search_indices WHERE workspace_id = ? GROUP BY engine`, workspaceID)
	if err == nil {
		defer engRows.Close()
		for engRows.Next() {
			var eng string
			var cnt int
			if err := engRows.Scan(&eng, &cnt); err == nil {
				a.EngineBreakdown[eng] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_aliases WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalAliases)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_synonyms WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalSynonyms)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_reindex_jobs WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalReindexJobs)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM search_reindex_jobs WHERE workspace_id = ? AND status = 'completed'`, workspaceID).Scan(&a.CompletedReindexes)

	var avgP95, avgZRR, avgCTR sql.NullFloat64
	_ = r.db.QueryRow(`SELECT AVG(p95_latency_ms), AVG(zero_result_rate), AVG(click_through_rate) FROM search_query_profiles WHERE workspace_id = ?`, workspaceID).Scan(&avgP95, &avgZRR, &avgCTR)
	if avgP95.Valid {
		a.AvgQueryP95Ms = avgP95.Float64
	}
	if avgZRR.Valid {
		a.AvgZeroResultRate = avgZRR.Float64
	}
	if avgCTR.Valid {
		a.AvgClickThruRate = avgCTR.Float64
	}

	// Composite Search Health Score (0-100)
	score := 100.0
	if a.TotalIndices > 0 {
		score = (float64(a.GreenIndices) / float64(a.TotalIndices)) * 100.0
	}
	score -= float64(a.RedIndices) * 20.0
	score -= float64(a.YellowIndices) * 5.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.SearchHealthScore = score
	return a, nil
}
