package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

var (
	_ = uuid.New
	_ = fmt.Sprintf
	_ = strings.Join
	_ = time.Now
	_ = errors.New
)

var (
	ErrBRMAccountNotFound     = errors.New("relationship account not found")
	ErrBRMAccountCodeConflict = errors.New("relationship account with this code already exists in workspace")
	ErrBRMStakeholderNotFound = errors.New("relationship stakeholder not found")
	ErrBRMEngagementNotFound  = errors.New("relationship engagement not found")
	ErrBRMCommitmentNotFound  = errors.New("relationship commitment not found")
)

// RelationshipRepository defines data access methods for ITIL Business Relationship Management (BRM)
type RelationshipRepository interface {
	// Accounts
	CreateAccount(ctx context.Context, a *model.RelationshipAccount) error
	GetAccountByID(ctx context.Context, id string) (*model.RelationshipAccount, error)
	GetAccountByCode(ctx context.Context, workspaceID, code string) (*model.RelationshipAccount, error)
	UpdateAccount(ctx context.Context, a *model.RelationshipAccount) error
	DeleteAccount(ctx context.Context, id string) error
	ListAccounts(ctx context.Context, filter model.BRMAccountFilter) ([]model.RelationshipAccount, int, error)

	// Stakeholders
	CreateStakeholder(ctx context.Context, s *model.RelationshipStakeholder) error
	GetStakeholderByID(ctx context.Context, id string) (*model.RelationshipStakeholder, error)
	UpdateStakeholder(ctx context.Context, s *model.RelationshipStakeholder) error
	DeleteStakeholder(ctx context.Context, id string) error
	ListStakeholders(ctx context.Context, filter model.BRMStakeholderFilter) ([]model.RelationshipStakeholder, int, error)

	// Engagements
	CreateEngagement(ctx context.Context, e *model.RelationshipEngagement) error
	GetEngagementByID(ctx context.Context, id string) (*model.RelationshipEngagement, error)
	DeleteEngagement(ctx context.Context, id string) error
	ListEngagements(ctx context.Context, filter model.BRMEngagementFilter) ([]model.RelationshipEngagement, int, error)

	// Commitments
	CreateCommitment(ctx context.Context, c *model.RelationshipCommitment) error
	GetCommitmentByID(ctx context.Context, id string) (*model.RelationshipCommitment, error)
	UpdateCommitment(ctx context.Context, c *model.RelationshipCommitment) error
	DeleteCommitment(ctx context.Context, id string) error
	ListCommitments(ctx context.Context, filter model.BRMCommitmentFilter) ([]model.RelationshipCommitment, int, error)

	// Posture Analytics
	GetRelationshipAnalytics(ctx context.Context, workspaceID string) (*model.RelationshipAnalytics, error)
}

type sqlRelationshipRepository struct {
	db *sql.DB
}

// NewRelationshipRepository initializes a SQLite relationship repository
func NewRelationshipRepository(db *sql.DB) RelationshipRepository {
	return &sqlRelationshipRepository{db: db}
}

// CreateAccount inserts a new BRM business account
func (r *sqlRelationshipRepository) CreateAccount(ctx context.Context, a *model.RelationshipAccount) error {
	if a.ID == "" {
		a.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	if a.AccountType == "" {
		a.AccountType = model.BRMAccountTypeInternalBU
	}
	if a.Tier == "" {
		a.Tier = model.BRMTierStandard
	}
	if a.HealthStatus == "" {
		a.HealthStatus = model.BRMHealthHealthy
	}

	var count int
	err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_accounts WHERE workspace_id = ? AND account_code = ?", a.WorkspaceID, a.AccountCode).Scan(&count)
	if err == nil && count > 0 {
		return ErrBRMAccountCodeConflict
	}

	query := `
		INSERT INTO brm_accounts (
			id, workspace_id, account_code, name, account_type, tier,
			executive_sponsor, brm_owner_id, health_status, annual_value, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = r.db.ExecContext(ctx, query,
		a.ID, a.WorkspaceID, a.AccountCode, a.Name, a.AccountType, a.Tier,
		a.ExecutiveSponsor, a.BRMOwnerID, a.HealthStatus, a.AnnualValue, a.CreatedAt, a.UpdatedAt,
	)
	return err
}

func scanBRMAccount(scanner interface{ Scan(dest ...interface{}) error }) (*model.RelationshipAccount, error) {
	var a model.RelationshipAccount
	var sponsor, owner sql.NullString
	err := scanner.Scan(
		&a.ID, &a.WorkspaceID, &a.AccountCode, &a.Name, &a.AccountType, &a.Tier,
		&sponsor, &owner, &a.HealthStatus, &a.AnnualValue, &a.CreatedAt, &a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if sponsor.Valid {
		a.ExecutiveSponsor = sponsor.String
	}
	if owner.Valid {
		a.BRMOwnerID = owner.String
	}
	return &a, nil
}

// GetAccountByID retrieves a business account by ID
func (r *sqlRelationshipRepository) GetAccountByID(ctx context.Context, id string) (*model.RelationshipAccount, error) {
	query := `
		SELECT id, workspace_id, account_code, name, account_type, tier,
		       executive_sponsor, brm_owner_id, health_status, annual_value, created_at, updated_at
		FROM brm_accounts
		WHERE id = ?`

	a, err := scanBRMAccount(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBRMAccountNotFound
		}
		return nil, err
	}
	return a, nil
}

// GetAccountByCode retrieves a business account by account_code within a workspace
func (r *sqlRelationshipRepository) GetAccountByCode(ctx context.Context, workspaceID, code string) (*model.RelationshipAccount, error) {
	query := `
		SELECT id, workspace_id, account_code, name, account_type, tier,
		       executive_sponsor, brm_owner_id, health_status, annual_value, created_at, updated_at
		FROM brm_accounts
		WHERE workspace_id = ? AND account_code = ?`

	a, err := scanBRMAccount(r.db.QueryRowContext(ctx, query, workspaceID, code))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBRMAccountNotFound
		}
		return nil, err
	}
	return a, nil
}

// UpdateAccount updates an existing business account
func (r *sqlRelationshipRepository) UpdateAccount(ctx context.Context, a *model.RelationshipAccount) error {
	a.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE brm_accounts
		SET name = ?, tier = ?, executive_sponsor = ?, brm_owner_id = ?,
		    health_status = ?, annual_value = ?, updated_at = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query,
		a.Name, a.Tier, a.ExecutiveSponsor, a.BRMOwnerID,
		a.HealthStatus, a.AnnualValue, a.UpdatedAt, a.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMAccountNotFound
	}
	return nil
}

// DeleteAccount removes a business account
func (r *sqlRelationshipRepository) DeleteAccount(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM brm_accounts WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMAccountNotFound
	}
	return nil
}

// ListAccounts queries business accounts based on filter criteria
func (r *sqlRelationshipRepository) ListAccounts(ctx context.Context, filter model.BRMAccountFilter) ([]model.RelationshipAccount, int, error) {
	var conditions []string
	var args []interface{}

	if filter.WorkspaceID != "" {
		conditions = append(conditions, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AccountType != "" {
		conditions = append(conditions, "account_type = ?")
		args = append(args, filter.AccountType)
	}
	if filter.Tier != "" {
		conditions = append(conditions, "tier = ?")
		args = append(args, filter.Tier)
	}
	if filter.HealthStatus != "" {
		conditions = append(conditions, "health_status = ?")
		args = append(args, filter.HealthStatus)
	}
	if filter.BRMOwnerID != "" {
		conditions = append(conditions, "brm_owner_id = ?")
		args = append(args, filter.BRMOwnerID)
	}
	if filter.Search != "" {
		conditions = append(conditions, "(name LIKE ? OR account_code LIKE ? OR executive_sponsor LIKE ?)")
		s := "%" + filter.Search + "%"
		args = append(args, s, s, s)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM brm_accounts %s", whereClause), args...).Scan(&total)
	if err != nil {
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

	selectQuery := fmt.Sprintf(`
		SELECT id, workspace_id, account_code, name, account_type, tier,
		       executive_sponsor, brm_owner_id, health_status, annual_value, created_at, updated_at
		FROM brm_accounts
		%s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, whereClause)

	rows, err := r.db.QueryContext(ctx, selectQuery, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var accounts []model.RelationshipAccount
	for rows.Next() {
		a, err := scanBRMAccount(rows)
		if err != nil {
			return nil, 0, err
		}
		accounts = append(accounts, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return accounts, total, nil
}

// CreateStakeholder inserts a new stakeholder contact for a business account
func (r *sqlRelationshipRepository) CreateStakeholder(ctx context.Context, s *model.RelationshipStakeholder) error {
	if s.ID == "" {
		s.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if s.CreatedAt.IsZero() {
		s.CreatedAt = now
	}
	s.UpdatedAt = now
	if s.InfluenceLevel == "" {
		s.InfluenceLevel = model.BRMInfluenceInfluencer
	}
	if s.Sentiment == "" {
		s.Sentiment = model.BRMSentimentNeutral
	}

	query := `
		INSERT INTO brm_stakeholders (
			id, workspace_id, account_id, full_name, email, role_title,
			influence_level, sentiment, last_engaged_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query,
		s.ID, s.WorkspaceID, s.AccountID, s.FullName, s.Email, s.RoleTitle,
		s.InfluenceLevel, s.Sentiment, s.LastEngagedAt, s.CreatedAt, s.UpdatedAt,
	)
	return err
}

func scanBRMStakeholder(scanner interface{ Scan(dest ...interface{}) error }) (*model.RelationshipStakeholder, error) {
	var s model.RelationshipStakeholder
	var roleTitle sql.NullString
	var lastEng sql.NullTime
	err := scanner.Scan(
		&s.ID, &s.WorkspaceID, &s.AccountID, &s.FullName, &s.Email, &roleTitle,
		&s.InfluenceLevel, &s.Sentiment, &lastEng, &s.CreatedAt, &s.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if roleTitle.Valid {
		s.RoleTitle = roleTitle.String
	}
	if lastEng.Valid {
		s.LastEngagedAt = &lastEng.Time
	}
	return &s, nil
}

// GetStakeholderByID retrieves a stakeholder by ID
func (r *sqlRelationshipRepository) GetStakeholderByID(ctx context.Context, id string) (*model.RelationshipStakeholder, error) {
	query := `
		SELECT id, workspace_id, account_id, full_name, email, role_title,
		       influence_level, sentiment, last_engaged_at, created_at, updated_at
		FROM brm_stakeholders
		WHERE id = ?`

	s, err := scanBRMStakeholder(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBRMStakeholderNotFound
		}
		return nil, err
	}
	return s, nil
}

// UpdateStakeholder updates role, influence, sentiment, or engagement timestamp for a stakeholder
func (r *sqlRelationshipRepository) UpdateStakeholder(ctx context.Context, s *model.RelationshipStakeholder) error {
	s.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE brm_stakeholders
		SET role_title = ?, influence_level = ?, sentiment = ?, last_engaged_at = ?, updated_at = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query,
		s.RoleTitle, s.InfluenceLevel, s.Sentiment, s.LastEngagedAt, s.UpdatedAt, s.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMStakeholderNotFound
	}
	return nil
}

// DeleteStakeholder removes a stakeholder contact
func (r *sqlRelationshipRepository) DeleteStakeholder(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM brm_stakeholders WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMStakeholderNotFound
	}
	return nil
}

// ListStakeholders queries stakeholders based on filter criteria
func (r *sqlRelationshipRepository) ListStakeholders(ctx context.Context, filter model.BRMStakeholderFilter) ([]model.RelationshipStakeholder, int, error) {
	var conditions []string
	var args []interface{}

	if filter.WorkspaceID != "" {
		conditions = append(conditions, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AccountID != "" {
		conditions = append(conditions, "account_id = ?")
		args = append(args, filter.AccountID)
	}
	if filter.InfluenceLevel != "" {
		conditions = append(conditions, "influence_level = ?")
		args = append(args, filter.InfluenceLevel)
	}
	if filter.Sentiment != "" {
		conditions = append(conditions, "sentiment = ?")
		args = append(args, filter.Sentiment)
	}
	if filter.Search != "" {
		conditions = append(conditions, "(full_name LIKE ? OR email LIKE ? OR role_title LIKE ?)")
		s := "%" + filter.Search + "%"
		args = append(args, s, s, s)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM brm_stakeholders %s", whereClause), args...).Scan(&total)
	if err != nil {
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

	selectQuery := fmt.Sprintf(`
		SELECT id, workspace_id, account_id, full_name, email, role_title,
		       influence_level, sentiment, last_engaged_at, created_at, updated_at
		FROM brm_stakeholders
		%s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, whereClause)

	rows, err := r.db.QueryContext(ctx, selectQuery, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var stakeholders []model.RelationshipStakeholder
	for rows.Next() {
		s, err := scanBRMStakeholder(rows)
		if err != nil {
			return nil, 0, err
		}
		stakeholders = append(stakeholders, *s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return stakeholders, total, nil
}

// CreateEngagement inserts a new QBR or stakeholder engagement record
func (r *sqlRelationshipRepository) CreateEngagement(ctx context.Context, e *model.RelationshipEngagement) error {
	if e.ID == "" {
		e.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if e.ConductedAt.IsZero() {
		e.ConductedAt = now
	}
	if e.CreatedAt.IsZero() {
		e.CreatedAt = now
	}
	if e.EngagementType == "" {
		e.EngagementType = model.BRMEngagementQBR
	}

	query := `
		INSERT INTO brm_engagements (
			id, workspace_id, account_id, engagement_type, title, summary,
			conducted_by, conducted_at, satisfaction_rating, action_items, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query,
		e.ID, e.WorkspaceID, e.AccountID, e.EngagementType, e.Title, e.Summary,
		e.ConductedBy, e.ConductedAt, e.SatisfactionRating, e.ActionItems, e.CreatedAt,
	)
	return err
}

func scanBRMEngagement(scanner interface{ Scan(dest ...interface{}) error }) (*model.RelationshipEngagement, error) {
	var e model.RelationshipEngagement
	var summary, actionItems sql.NullString
	err := scanner.Scan(
		&e.ID, &e.WorkspaceID, &e.AccountID, &e.EngagementType, &e.Title, &summary,
		&e.ConductedBy, &e.ConductedAt, &e.SatisfactionRating, &actionItems, &e.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if summary.Valid {
		e.Summary = summary.String
	}
	if actionItems.Valid {
		e.ActionItems = actionItems.String
	}
	return &e, nil
}

// GetEngagementByID retrieves an engagement record by ID
func (r *sqlRelationshipRepository) GetEngagementByID(ctx context.Context, id string) (*model.RelationshipEngagement, error) {
	query := `
		SELECT id, workspace_id, account_id, engagement_type, title, summary,
		       conducted_by, conducted_at, satisfaction_rating, action_items, created_at
		FROM brm_engagements
		WHERE id = ?`

	e, err := scanBRMEngagement(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBRMEngagementNotFound
		}
		return nil, err
	}
	return e, nil
}

// DeleteEngagement removes an engagement record
func (r *sqlRelationshipRepository) DeleteEngagement(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM brm_engagements WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMEngagementNotFound
	}
	return nil
}

// ListEngagements queries stakeholder engagements based on filter criteria
func (r *sqlRelationshipRepository) ListEngagements(ctx context.Context, filter model.BRMEngagementFilter) ([]model.RelationshipEngagement, int, error) {
	var conditions []string
	var args []interface{}

	if filter.WorkspaceID != "" {
		conditions = append(conditions, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AccountID != "" {
		conditions = append(conditions, "account_id = ?")
		args = append(args, filter.AccountID)
	}
	if filter.EngagementType != "" {
		conditions = append(conditions, "engagement_type = ?")
		args = append(args, filter.EngagementType)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM brm_engagements %s", whereClause), args...).Scan(&total)
	if err != nil {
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

	selectQuery := fmt.Sprintf(`
		SELECT id, workspace_id, account_id, engagement_type, title, summary,
		       conducted_by, conducted_at, satisfaction_rating, action_items, created_at
		FROM brm_engagements
		%s
		ORDER BY conducted_at DESC
		LIMIT ? OFFSET ?`, whereClause)

	rows, err := r.db.QueryContext(ctx, selectQuery, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var engagements []model.RelationshipEngagement
	for rows.Next() {
		e, err := scanBRMEngagement(rows)
		if err != nil {
			return nil, 0, err
		}
		engagements = append(engagements, *e)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return engagements, total, nil
}

// CreateCommitment inserts a new relationship commitment or improvement action
func (r *sqlRelationshipRepository) CreateCommitment(ctx context.Context, c *model.RelationshipCommitment) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	now := time.Now().UTC()
	if c.CreatedAt.IsZero() {
		c.CreatedAt = now
	}
	c.UpdatedAt = now
	if c.Priority == "" {
		c.Priority = model.BRMPriorityMedium
	}
	if c.Status == "" {
		c.Status = model.BRMCommitmentOpen
	}

	query := `
		INSERT INTO brm_commitments (
			id, workspace_id, account_id, engagement_id, title, description,
			owner_id, priority, status, due_date, fulfilled_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.ExecContext(ctx, query,
		c.ID, c.WorkspaceID, c.AccountID, c.EngagementID, c.Title, c.Description,
		c.OwnerID, c.Priority, c.Status, c.DueDate, c.FulfilledAt, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func scanBRMCommitment(scanner interface{ Scan(dest ...interface{}) error }) (*model.RelationshipCommitment, error) {
	var c model.RelationshipCommitment
	var engID, desc, ownerID sql.NullString
	var dueDate, fulfilledAt sql.NullTime
	err := scanner.Scan(
		&c.ID, &c.WorkspaceID, &c.AccountID, &engID, &c.Title, &desc,
		&ownerID, &c.Priority, &c.Status, &dueDate, &fulfilledAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if engID.Valid {
		c.EngagementID = engID.String
	}
	if desc.Valid {
		c.Description = desc.String
	}
	if ownerID.Valid {
		c.OwnerID = ownerID.String
	}
	if dueDate.Valid {
		c.DueDate = &dueDate.Time
	}
	if fulfilledAt.Valid {
		c.FulfilledAt = &fulfilledAt.Time
	}
	return &c, nil
}

// GetCommitmentByID retrieves a relationship commitment by ID
func (r *sqlRelationshipRepository) GetCommitmentByID(ctx context.Context, id string) (*model.RelationshipCommitment, error) {
	query := `
		SELECT id, workspace_id, account_id, engagement_id, title, description,
		       owner_id, priority, status, due_date, fulfilled_at, created_at, updated_at
		FROM brm_commitments
		WHERE id = ?`

	c, err := scanBRMCommitment(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBRMCommitmentNotFound
		}
		return nil, err
	}
	return c, nil
}

// UpdateCommitment updates status, priority, owner, or fulfillment timestamp on a commitment
func (r *sqlRelationshipRepository) UpdateCommitment(ctx context.Context, c *model.RelationshipCommitment) error {
	c.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE brm_commitments
		SET description = ?, owner_id = ?, priority = ?, status = ?,
		    due_date = ?, fulfilled_at = ?, updated_at = ?
		WHERE id = ?`

	res, err := r.db.ExecContext(ctx, query,
		c.Description, c.OwnerID, c.Priority, c.Status,
		c.DueDate, c.FulfilledAt, c.UpdatedAt, c.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMCommitmentNotFound
	}
	return nil
}

// DeleteCommitment removes a relationship commitment
func (r *sqlRelationshipRepository) DeleteCommitment(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM brm_commitments WHERE id = ?", id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrBRMCommitmentNotFound
	}
	return nil
}

// ListCommitments queries relationship commitments based on filter criteria
func (r *sqlRelationshipRepository) ListCommitments(ctx context.Context, filter model.BRMCommitmentFilter) ([]model.RelationshipCommitment, int, error) {
	var conditions []string
	var args []interface{}

	if filter.WorkspaceID != "" {
		conditions = append(conditions, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.AccountID != "" {
		conditions = append(conditions, "account_id = ?")
		args = append(args, filter.AccountID)
	}
	if filter.EngagementID != "" {
		conditions = append(conditions, "engagement_id = ?")
		args = append(args, filter.EngagementID)
	}
	if filter.Priority != "" {
		conditions = append(conditions, "priority = ?")
		args = append(args, filter.Priority)
	}
	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.OwnerID != "" {
		conditions = append(conditions, "owner_id = ?")
		args = append(args, filter.OwnerID)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	var total int
	err := r.db.QueryRowContext(ctx, fmt.Sprintf("SELECT COUNT(*) FROM brm_commitments %s", whereClause), args...).Scan(&total)
	if err != nil {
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

	selectQuery := fmt.Sprintf(`
		SELECT id, workspace_id, account_id, engagement_id, title, description,
		       owner_id, priority, status, due_date, fulfilled_at, created_at, updated_at
		FROM brm_commitments
		%s
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?`, whereClause)

	rows, err := r.db.QueryContext(ctx, selectQuery, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var commitments []model.RelationshipCommitment
	for rows.Next() {
		c, err := scanBRMCommitment(rows)
		if err != nil {
			return nil, 0, err
		}
		commitments = append(commitments, *c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return commitments, total, nil
}

// GetRelationshipAnalytics computes executive BRM posture, stakeholder sentiment, and commitment fulfillment KPIs
func (r *sqlRelationshipRepository) GetRelationshipAnalytics(ctx context.Context, workspaceID string) (*model.RelationshipAnalytics, error) {
	analytics := &model.RelationshipAnalytics{
		TierDistribution:   make(map[string]int),
		HealthDistribution: make(map[string]int),
	}

	// 1. Accounts
	if err := r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_accounts WHERE workspace_id = ?", workspaceID).Scan(&analytics.TotalAccounts); err != nil {
		return nil, err
	}
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_accounts WHERE workspace_id = ? AND tier = 'strategic'", workspaceID).Scan(&analytics.StrategicAccounts)
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_accounts WHERE workspace_id = ? AND health_status = 'at_risk'", workspaceID).Scan(&analytics.AtRiskAccounts)
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_accounts WHERE workspace_id = ? AND health_status = 'critical'", workspaceID).Scan(&analytics.CriticalAccounts)

	// 2. Stakeholders
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_stakeholders WHERE workspace_id = ?", workspaceID).Scan(&analytics.TotalStakeholders)
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_stakeholders WHERE workspace_id = ? AND sentiment = 'promoter'", workspaceID).Scan(&analytics.PromoterStakeholders)
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_stakeholders WHERE workspace_id = ? AND sentiment = 'detractor'", workspaceID).Scan(&analytics.DetractorStakeholders)

	// 3. Engagements & average rating
	var avgRating sql.NullFloat64
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*), AVG(satisfaction_rating) FROM brm_engagements WHERE workspace_id = ?", workspaceID).Scan(&analytics.TotalEngagements, &avgRating)
	if avgRating.Valid {
		analytics.AvgEngagementRating = avgRating.Float64
	}

	// 4. Commitments & fulfillment rate
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_commitments WHERE workspace_id = ? AND status IN ('open', 'in_progress', 'at_risk')", workspaceID).Scan(&analytics.OpenCommitments)
	_ = r.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM brm_commitments WHERE workspace_id = ? AND status = 'fulfilled'", workspaceID).Scan(&analytics.FulfilledCommitments)
	totalActiveCommitments := analytics.OpenCommitments + analytics.FulfilledCommitments
	if totalActiveCommitments > 0 {
		analytics.CommitmentFulfillmentRate = (float64(analytics.FulfilledCommitments) / float64(totalActiveCommitments)) * 100.0
	} else {
		analytics.CommitmentFulfillmentRate = 100.0
	}

	// 5. Account tier distribution
	tierRows, err := r.db.QueryContext(ctx, "SELECT tier, COUNT(*) FROM brm_accounts WHERE workspace_id = ? GROUP BY tier", workspaceID)
	if err == nil {
		defer tierRows.Close()
		for tierRows.Next() {
			var tier string
			var count int
			if err := tierRows.Scan(&tier, &count); err == nil {
				analytics.TierDistribution[tier] = count
			}
		}
	}

	// 6. Account health distribution
	healthRows, err := r.db.QueryContext(ctx, "SELECT health_status, COUNT(*) FROM brm_accounts WHERE workspace_id = ? GROUP BY health_status", workspaceID)
	if err == nil {
		defer healthRows.Close()
		for healthRows.Next() {
			var hs string
			var count int
			if err := healthRows.Scan(&hs, &count); err == nil {
				analytics.HealthDistribution[hs] = count
			}
		}
	}

	// 7. Composite BRM Health Index (0 - 100)
	ratingComponent := 80.0
	if analytics.TotalEngagements > 0 {
		ratingComponent = (analytics.AvgEngagementRating / 5.0) * 100.0
	}
	health := (ratingComponent * 0.5) + (analytics.CommitmentFulfillmentRate * 0.5)
	health -= float64(analytics.CriticalAccounts) * 12.0
	health -= float64(analytics.AtRiskAccounts) * 5.0
	if health < 0.0 {
		health = 0.0
	}
	if health > 100.0 {
		health = 100.0
	}
	analytics.BRMHealthIndex = health

	return analytics, nil
}
