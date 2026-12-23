package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// IAMRepository defines persistence operations for Zero-Trust IAM roles, policies, grants, reviews, and sessions
type IAMRepository interface {
	CreateRole(role *model.IAMRole) error
	GetRoleByID(id string) (*model.IAMRole, error)
	ListRoles(filter model.IAMRoleFilter) ([]model.IAMRole, int, error)
	UpdateRole(role *model.IAMRole) error
	IncrementRoleGrants(id string, delta int) error
	DeleteRole(id string) error

	CreatePolicy(pol *model.IAMPolicy) error
	ListPoliciesByRole(roleID string) ([]model.IAMPolicy, error)
	DeletePolicy(id string) error
}

type sqliteIAMRepository struct {
	db *sql.DB
}

// NewIAMRepository creates a new SQLite-backed IAMRepository
func NewIAMRepository(db *sql.DB) IAMRepository {
	return &sqliteIAMRepository{db: db}
}

func scanIAMRole(row interface{ Scan(...any) error }) (*model.IAMRole, error) {
	var r model.IAMRole
	var desc, owner sql.NullString
	err := row.Scan(
		&r.ID, &r.WorkspaceID, &r.Code, &r.Name, &desc, &r.RiskTier,
		&r.RequiresMFA, &r.MaxSessionHr, &owner, &r.GrantCount, &r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if desc.Valid {
		r.Description = desc.String
	}
	if owner.Valid {
		r.Owner = owner.String
	}
	return &r, nil
}

func (r *sqliteIAMRepository) CreateRole(role *model.IAMRole) error {
	_, err := r.db.Exec(`
		INSERT INTO iam_roles (
			id, workspace_id, code, name, description, risk_tier,
			requires_mfa, max_session_hr, owner, grant_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		role.ID, role.WorkspaceID, role.Code, role.Name, role.Description, role.RiskTier,
		role.RequiresMFA, role.MaxSessionHr, role.Owner, role.GrantCount, role.CreatedAt, role.UpdatedAt,
	)
	return err
}

func (r *sqliteIAMRepository) GetRoleByID(id string) (*model.IAMRole, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, name, description, risk_tier,
		       requires_mfa, max_session_hr, owner, grant_count, created_at, updated_at
		FROM iam_roles WHERE id = ?`, id)
	role, err := scanIAMRole(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("IAM role not found: %s", id)
		}
		return nil, err
	}
	return role, nil
}

func (r *sqliteIAMRepository) ListRoles(filter model.IAMRoleFilter) ([]model.IAMRole, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RiskTier != "" {
		conds = append(conds, "risk_tier = ?")
		args = append(args, filter.RiskTier)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ? OR description LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM iam_roles "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, code, name, description, risk_tier,
		       requires_mfa, max_session_hr, owner, grant_count, created_at, updated_at
		FROM iam_roles %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.IAMRole, 0)
	for rows.Next() {
		role, err := scanIAMRole(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *role)
	}
	return items, total, rows.Err()
}

func (r *sqliteIAMRepository) UpdateRole(role *model.IAMRole) error {
	role.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE iam_roles
		SET name = ?, description = ?, risk_tier = ?, requires_mfa = ?, max_session_hr = ?, updated_at = ?
		WHERE id = ?`,
		role.Name, role.Description, role.RiskTier, role.RequiresMFA, role.MaxSessionHr, role.UpdatedAt, role.ID,
	)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("IAM role not found: %s", role.ID)
	}
	return nil
}

func (r *sqliteIAMRepository) IncrementRoleGrants(id string, delta int) error {
	_, err := r.db.Exec(`
		UPDATE iam_roles
		SET grant_count = MAX(0, grant_count + ?), updated_at = ?
		WHERE id = ?`, delta, time.Now().UTC(), id)
	return err
}

func (r *sqliteIAMRepository) DeleteRole(id string) error {
	res, err := r.db.Exec("DELETE FROM iam_roles WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("IAM role not found: %s", id)
	}
	return nil
}

func (r *sqliteIAMRepository) CreatePolicy(pol *model.IAMPolicy) error {
	_, err := r.db.Exec(`
		INSERT INTO iam_policies (
			id, workspace_id, role_id, name, effect, resource, action, condition, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		pol.ID, pol.WorkspaceID, pol.RoleID, pol.Name, pol.Effect,
		pol.Resource, pol.Action, pol.Condition, pol.CreatedAt,
	)
	return err
}

func (r *sqliteIAMRepository) ListPoliciesByRole(roleID string) ([]model.IAMPolicy, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, role_id, name, effect, resource, action, condition, created_at
		FROM iam_policies WHERE role_id = ? ORDER BY created_at DESC`, roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.IAMPolicy, 0)
	for rows.Next() {
		var pol model.IAMPolicy
		var cond sql.NullString
		if err := rows.Scan(
			&pol.ID, &pol.WorkspaceID, &pol.RoleID, &pol.Name, &pol.Effect,
			&pol.Resource, &pol.Action, &cond, &pol.CreatedAt,
		); err != nil {
			return nil, err
		}
		if cond.Valid {
			pol.Condition = cond.String
		}
		items = append(items, pol)
	}
	return items, rows.Err()
}

func (r *sqliteIAMRepository) DeletePolicy(id string) error {
	res, err := r.db.Exec("DELETE FROM iam_policies WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("IAM policy not found: %s", id)
	}
	return nil
}
