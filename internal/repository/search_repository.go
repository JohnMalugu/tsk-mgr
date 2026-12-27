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
