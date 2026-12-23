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

	CreateGrant(g *model.IAMAccessGrant) error
	GetGrantByID(id string) (*model.IAMAccessGrant, error)
	ListGrants(filter model.IAMAccessGrantFilter) ([]model.IAMAccessGrant, int, error)
	RevokeGrant(id string, at time.Time) error
	DeleteGrant(id string) error

	CreateReview(rev *model.IAMAccessReview) error
	GetReviewByID(id string) (*model.IAMAccessReview, error)
	ListReviews(filter model.IAMAccessReviewFilter) ([]model.IAMAccessReview, int, error)
	DecideReview(id string, status model.IAMReviewStatus, notes string, at time.Time) error
	DeleteReview(id string) error

	CreateSession(sess *model.IAMPrivilegedSession) error
	GetSessionByID(id string) (*model.IAMPrivilegedSession, error)
	ListSessions(filter model.IAMPrivilegedSessionFilter) ([]model.IAMPrivilegedSession, int, error)
	TerminateSession(id string, at time.Time) error
	DeleteSession(id string) error

	GetIAMAnalytics(workspaceID string) (*model.IAMAnalytics, error)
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

func scanIAMAccessGrant(row interface{ Scan(...any) error }) (*model.IAMAccessGrant, error) {
	var g model.IAMAccessGrant
	var grantedBy, reason sql.NullString
	var expAt, revAt sql.NullTime
	err := row.Scan(
		&g.ID, &g.WorkspaceID, &g.RoleID, &g.Principal, &grantedBy,
		&reason, &g.Status, &expAt, &g.GrantedAt, &revAt,
	)
	if err != nil {
		return nil, err
	}
	if grantedBy.Valid {
		g.GrantedBy = grantedBy.String
	}
	if reason.Valid {
		g.Reason = reason.String
	}
	if expAt.Valid {
		t := expAt.Time
		g.ExpiresAt = &t
	}
	if revAt.Valid {
		t := revAt.Time
		g.RevokedAt = &t
	}
	return &g, nil
}

func (r *sqliteIAMRepository) CreateGrant(g *model.IAMAccessGrant) error {
	_, err := r.db.Exec(`
		INSERT INTO iam_access_grants (
			id, workspace_id, role_id, principal, granted_by, reason,
			status, expires_at, granted_at, revoked_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.WorkspaceID, g.RoleID, g.Principal, g.GrantedBy, g.Reason,
		g.Status, g.ExpiresAt, g.GrantedAt, g.RevokedAt,
	)
	return err
}

func (r *sqliteIAMRepository) GetGrantByID(id string) (*model.IAMAccessGrant, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, role_id, principal, granted_by, reason,
		       status, expires_at, granted_at, revoked_at
		FROM iam_access_grants WHERE id = ?`, id)
	g, err := scanIAMAccessGrant(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("access grant not found: %s", id)
		}
		return nil, err
	}
	return g, nil
}

func (r *sqliteIAMRepository) ListGrants(filter model.IAMAccessGrantFilter) ([]model.IAMAccessGrant, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RoleID != "" {
		conds = append(conds, "role_id = ?")
		args = append(args, filter.RoleID)
	}
	if filter.Principal != "" {
		conds = append(conds, "principal = ?")
		args = append(args, filter.Principal)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM iam_access_grants "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, role_id, principal, granted_by, reason,
		       status, expires_at, granted_at, revoked_at
		FROM iam_access_grants %s
		ORDER BY granted_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.IAMAccessGrant, 0)
	for rows.Next() {
		g, err := scanIAMAccessGrant(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *g)
	}
	return items, total, rows.Err()
}

func (r *sqliteIAMRepository) RevokeGrant(id string, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE iam_access_grants
		SET status = ?, revoked_at = ?
		WHERE id = ?`, model.IAMGrantRevoked, at, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("access grant not found: %s", id)
	}
	return nil
}

func (r *sqliteIAMRepository) DeleteGrant(id string) error {
	res, err := r.db.Exec("DELETE FROM iam_access_grants WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("access grant not found: %s", id)
	}
	return nil
}

func scanIAMAccessReview(row interface{ Scan(...any) error }) (*model.IAMAccessReview, error) {
	var rev model.IAMAccessReview
	var notes sql.NullString
	var revAt sql.NullTime
	err := row.Scan(
		&rev.ID, &rev.WorkspaceID, &rev.GrantID, &rev.Reviewer, &rev.Status,
		&notes, &revAt, &rev.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if notes.Valid {
		rev.Notes = notes.String
	}
	if revAt.Valid {
		t := revAt.Time
		rev.ReviewedAt = &t
	}
	return &rev, nil
}

func (r *sqliteIAMRepository) CreateReview(rev *model.IAMAccessReview) error {
	_, err := r.db.Exec(`
		INSERT INTO iam_access_reviews (
			id, workspace_id, grant_id, reviewer, status, notes, reviewed_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		rev.ID, rev.WorkspaceID, rev.GrantID, rev.Reviewer, rev.Status, rev.Notes, rev.ReviewedAt, rev.CreatedAt,
	)
	return err
}

func (r *sqliteIAMRepository) GetReviewByID(id string) (*model.IAMAccessReview, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, grant_id, reviewer, status, notes, reviewed_at, created_at
		FROM iam_access_reviews WHERE id = ?`, id)
	rev, err := scanIAMAccessReview(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("access review not found: %s", id)
		}
		return nil, err
	}
	return rev, nil
}

func (r *sqliteIAMRepository) ListReviews(filter model.IAMAccessReviewFilter) ([]model.IAMAccessReview, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.GrantID != "" {
		conds = append(conds, "grant_id = ?")
		args = append(args, filter.GrantID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM iam_access_reviews "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, grant_id, reviewer, status, notes, reviewed_at, created_at
		FROM iam_access_reviews %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.IAMAccessReview, 0)
	for rows.Next() {
		rev, err := scanIAMAccessReview(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *rev)
	}
	return items, total, rows.Err()
}

func (r *sqliteIAMRepository) DecideReview(id string, status model.IAMReviewStatus, notes string, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE iam_access_reviews
		SET status = ?, notes = ?, reviewed_at = ?
		WHERE id = ?`, status, notes, at, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("access review not found: %s", id)
	}
	return nil
}

func (r *sqliteIAMRepository) DeleteReview(id string) error {
	res, err := r.db.Exec("DELETE FROM iam_access_reviews WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("access review not found: %s", id)
	}
	return nil
}

func scanIAMPrivilegedSession(row interface{ Scan(...any) error }) (*model.IAMPrivilegedSession, error) {
	var s model.IAMPrivilegedSession
	var ticket sql.NullString
	var endedAt sql.NullTime
	err := row.Scan(
		&s.ID, &s.WorkspaceID, &s.RoleID, &s.Principal, &s.Justification,
		&ticket, &s.MFAVerified, &s.Status, &s.StartedAt, &s.ExpiresAt, &endedAt,
	)
	if err != nil {
		return nil, err
	}
	if ticket.Valid {
		s.TicketRef = ticket.String
	}
	if endedAt.Valid {
		t := endedAt.Time
		s.EndedAt = &t
	}
	return &s, nil
}

func (r *sqliteIAMRepository) CreateSession(s *model.IAMPrivilegedSession) error {
	_, err := r.db.Exec(`
		INSERT INTO iam_privileged_sessions (
			id, workspace_id, role_id, principal, justification, ticket_ref,
			mfa_verified, status, started_at, expires_at, ended_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.WorkspaceID, s.RoleID, s.Principal, s.Justification, s.TicketRef,
		s.MFAVerified, s.Status, s.StartedAt, s.ExpiresAt, s.EndedAt,
	)
	return err
}

func (r *sqliteIAMRepository) GetSessionByID(id string) (*model.IAMPrivilegedSession, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, role_id, principal, justification, ticket_ref,
		       mfa_verified, status, started_at, expires_at, ended_at
		FROM iam_privileged_sessions WHERE id = ?`, id)
	s, err := scanIAMPrivilegedSession(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("privileged session not found: %s", id)
		}
		return nil, err
	}
	return s, nil
}

func (r *sqliteIAMRepository) ListSessions(filter model.IAMPrivilegedSessionFilter) ([]model.IAMPrivilegedSession, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.RoleID != "" {
		conds = append(conds, "role_id = ?")
		args = append(args, filter.RoleID)
	}
	if filter.Principal != "" {
		conds = append(conds, "principal = ?")
		args = append(args, filter.Principal)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM iam_privileged_sessions "+where, args...).Scan(&total); err != nil {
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
		SELECT id, workspace_id, role_id, principal, justification, ticket_ref,
		       mfa_verified, status, started_at, expires_at, ended_at
		FROM iam_privileged_sessions %s
		ORDER BY started_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.IAMPrivilegedSession, 0)
	for rows.Next() {
		s, err := scanIAMPrivilegedSession(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *s)
	}
	return items, total, rows.Err()
}

func (r *sqliteIAMRepository) TerminateSession(id string, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE iam_privileged_sessions
		SET status = ?, ended_at = ?
		WHERE id = ?`, model.IAMSessionTerminated, at, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("privileged session not found: %s", id)
	}
	return nil
}

func (r *sqliteIAMRepository) DeleteSession(id string) error {
	res, err := r.db.Exec("DELETE FROM iam_privileged_sessions WHERE id = ?", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("privileged session not found: %s", id)
	}
	return nil
}

func (r *sqliteIAMRepository) GetIAMAnalytics(workspaceID string) (*model.IAMAnalytics, error) {
	a := &model.IAMAnalytics{
		WorkspaceID:       workspaceID,
		RiskTierBreakdown: make(map[string]int),
		EvaluatedAt:       time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_roles WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalRoles)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_roles WHERE workspace_id = ? AND requires_mfa = 1`, workspaceID).Scan(&a.MFAEnforcedRoles)
	if a.TotalRoles > 0 {
		a.MFACoveragePct = (float64(a.MFAEnforcedRoles) / float64(a.TotalRoles)) * 100.0
	}

	rtRows, err := r.db.Query(`SELECT risk_tier, COUNT(*) FROM iam_roles WHERE workspace_id = ? GROUP BY risk_tier`, workspaceID)
	if err == nil {
		defer rtRows.Close()
		for rtRows.Next() {
			var rt string
			var cnt int
			if err := rtRows.Scan(&rt, &cnt); err == nil {
				a.RiskTierBreakdown[rt] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_policies WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPolicies)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_access_grants WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActiveGrants)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_access_grants WHERE workspace_id = ? AND status = 'revoked'`, workspaceID).Scan(&a.RevokedGrants)

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_access_reviews WHERE workspace_id = ? AND status = 'pending'`, workspaceID).Scan(&a.PendingReviews)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_access_reviews WHERE workspace_id = ? AND status != 'pending'`, workspaceID).Scan(&a.CompletedReviews)
	totalReviews := a.PendingReviews + a.CompletedReviews
	if totalReviews > 0 {
		a.ReviewCompletionRatePct = (float64(a.CompletedReviews) / float64(totalReviews)) * 100.0
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_privileged_sessions WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalPrivilegedSessions)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM iam_privileged_sessions WHERE workspace_id = ? AND status = 'active'`, workspaceID).Scan(&a.ActivePrivilegedSessions)

	// Composite Zero-Trust Posture Score (0-100)
	mfaScore := 100.0
	if a.TotalRoles > 0 {
		mfaScore = a.MFACoveragePct
	}
	reviewScore := 100.0
	if totalReviews > 0 {
		reviewScore = a.ReviewCompletionRatePct
	}
	score := 0.5*mfaScore + 0.5*reviewScore - float64(a.ActivePrivilegedSessions)*5.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.ZeroTrustPostureScore = score
	return a, nil
}
