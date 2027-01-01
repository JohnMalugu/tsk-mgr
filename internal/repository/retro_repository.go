package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// RetroRepository defines persistence for retrospectives, their cards, votes, and action items
type RetroRepository interface {
	CreateRetro(r *model.Retro) error
	GetRetroByID(id string) (*model.Retro, error)
	ListRetros(filter model.RetroFilter) ([]model.Retro, int, error)
	UpdateRetro(r *model.Retro) error
	AdvanceRetroPhase(r *model.Retro, from model.RetroPhase) (bool, error)
	DeleteRetro(id string) error

	CreateCard(c *model.RetroCard) error
	GetCard(id string) (*model.RetroCard, error)
	ListCards(retroID string) ([]model.RetroCard, error)
	UpdateCard(c *model.RetroCard) error
	DeleteCard(id string) error
	SetCardGroup(cardID, groupID string) error

	AddVote(v *model.RetroVote, budget int) error
	RemoveVote(retroID, cardID, voter string) error
	VoteCounts(retroID, voter string) (map[string]int, error)
	CountVoters(retroID string) (int, error)

	CreateAction(a *model.RetroActionItem) error
	GetAction(id string) (*model.RetroActionItem, error)
	ListActions(filter model.RetroActionFilter) ([]model.RetroActionItem, error)
	UpdateAction(a *model.RetroActionItem) error
	DeleteAction(id string) error

	GetRetroAnalytics(workspaceID, today string) (*model.RetroAnalytics, error)
}

type sqliteRetroRepository struct {
	db *sql.DB
}

// NewRetroRepository creates a new SQLite-backed RetroRepository
func NewRetroRepository(db *sql.DB) RetroRepository {
	return &sqliteRetroRepository{db: db}
}

const retroSelect = `id, workspace_id, name, sprint_id, facilitator, format, phase, votes_per_user, anonymous,
	created_at, updated_at, closed_at`

func scanRetro(row interface{ Scan(...any) error }) (*model.Retro, error) {
	var r model.Retro
	var sprint sql.NullString
	var closed sql.NullTime
	if err := row.Scan(&r.ID, &r.WorkspaceID, &r.Name, &sprint, &r.Facilitator, &r.Format, &r.Phase, &r.VotesPerUser,
		&r.Anonymous, &r.CreatedAt, &r.UpdatedAt, &closed); err != nil {
		return nil, err
	}
	r.SprintID = sprint.String
	if closed.Valid {
		t := closed.Time
		r.ClosedAt = &t
	}
	r.Columns = r.Format.Columns()
	return &r, nil
}

func (s *sqliteRetroRepository) CreateRetro(r *model.Retro) error {
	_, err := s.db.Exec(`INSERT INTO retros (`+retroSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.ID, r.WorkspaceID, r.Name, r.SprintID, r.Facilitator, r.Format, r.Phase, r.VotesPerUser, r.Anonymous,
		r.CreatedAt, r.UpdatedAt, r.ClosedAt)
	return err
}

func (s *sqliteRetroRepository) GetRetroByID(id string) (*model.Retro, error) {
	r, err := scanRetro(s.db.QueryRow(`SELECT `+retroSelect+` FROM retros WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("retro not found: %s", id)
		}
		return nil, err
	}
	return r, nil
}

func (s *sqliteRetroRepository) ListRetros(filter model.RetroFilter) ([]model.Retro, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Phase != "" {
		conds = append(conds, "phase = ?")
		args = append(args, filter.Phase)
	}
	if filter.SprintID != "" {
		conds = append(conds, "sprint_id = ?")
		args = append(args, filter.SprintID)
	}
	where := "WHERE " + strings.Join(conds, " AND ")
	var total int
	if err := s.db.QueryRow("SELECT COUNT(*) FROM retros "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query("SELECT "+retroSelect+" FROM retros "+where+" ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(args, limit, max(filter.Offset, 0))...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []model.Retro{}
	for rows.Next() {
		r, err := scanRetro(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *r)
	}
	return items, total, rows.Err()
}

func (s *sqliteRetroRepository) UpdateRetro(r *model.Retro) error {
	res, err := s.db.Exec(`UPDATE retros SET name = ?, votes_per_user = ?, updated_at = ? WHERE id = ?`,
		r.Name, r.VotesPerUser, r.UpdatedAt, r.ID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "retro", r.ID)
}

// AdvanceRetroPhase moves the retro to r.Phase only if it is still in from, so two facilitators
// clicking "next" at once advance it one step, not two
func (s *sqliteRetroRepository) AdvanceRetroPhase(r *model.Retro, from model.RetroPhase) (bool, error) {
	res, err := s.db.Exec(`UPDATE retros SET phase = ?, updated_at = ?, closed_at = ? WHERE id = ? AND phase = ?`,
		r.Phase, r.UpdatedAt, r.ClosedAt, r.ID, from)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// DeleteRetro removes a retro with its cards, votes, and action items in one transaction
func (s *sqliteRetroRepository) DeleteRetro(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for _, table := range []string{"retro_votes", "retro_cards", "retro_action_items"} {
		if _, err := tx.Exec(`DELETE FROM `+table+` WHERE retro_id = ?`, id); err != nil {
			return err
		}
	}
	res, err := tx.Exec(`DELETE FROM retros WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "retro", id); err != nil {
		return err
	}
	return tx.Commit()
}

const retroCardSelect = `id, retro_id, column_name, text, author, group_id, created_at, updated_at`

func scanRetroCard(row interface{ Scan(...any) error }) (*model.RetroCard, error) {
	var c model.RetroCard
	var group sql.NullString
	if err := row.Scan(&c.ID, &c.RetroID, &c.Column, &c.Text, &c.Author, &group, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, err
	}
	c.GroupID = group.String
	return &c, nil
}

// nullIfEmpty stores an empty optional reference as NULL
func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func (s *sqliteRetroRepository) CreateCard(c *model.RetroCard) error {
	_, err := s.db.Exec(`INSERT INTO retro_cards (`+retroCardSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.RetroID, c.Column, c.Text, c.Author, nullIfEmpty(c.GroupID), c.CreatedAt, c.UpdatedAt)
	return err
}

func (s *sqliteRetroRepository) GetCard(id string) (*model.RetroCard, error) {
	c, err := scanRetroCard(s.db.QueryRow(`SELECT `+retroCardSelect+` FROM retro_cards WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("retro card not found: %s", id)
		}
		return nil, err
	}
	return c, nil
}

// ListCards returns a retro's cards in the order they were written
func (s *sqliteRetroRepository) ListCards(retroID string) ([]model.RetroCard, error) {
	rows, err := s.db.Query(`SELECT `+retroCardSelect+` FROM retro_cards WHERE retro_id = ? ORDER BY created_at ASC, id ASC`, retroID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.RetroCard{}
	for rows.Next() {
		c, err := scanRetroCard(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *c)
	}
	return items, rows.Err()
}

func (s *sqliteRetroRepository) UpdateCard(c *model.RetroCard) error {
	res, err := s.db.Exec(`UPDATE retro_cards SET column_name = ?, text = ?, updated_at = ? WHERE id = ?`,
		c.Column, c.Text, c.UpdatedAt, c.ID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "retro card", c.ID)
}

// DeleteCard removes a card and its votes; cards grouped under it become top-level again
func (s *sqliteRetroRepository) DeleteCard(id string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM retro_votes WHERE card_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE retro_cards SET group_id = NULL WHERE group_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM retro_cards WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "retro card", id); err != nil {
		return err
	}
	return tx.Commit()
}

// SetCardGroup puts a card under groupID's theme, or ungroups it when groupID is empty. Groups stay one
// level deep: when a card that leads a group is merged into another, its members move along with it.
func (s *sqliteRetroRepository) SetCardGroup(cardID, groupID string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`UPDATE retro_cards SET group_id = ? WHERE id = ?`, nullIfEmpty(groupID), cardID)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "retro card", cardID); err != nil {
		return err
	}
	if groupID != "" {
		if _, err := tx.Exec(`UPDATE retro_cards SET group_id = ? WHERE group_id = ?`, groupID, cardID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// AddVote places a vote only while the retro is in the vote phase and the voter has votes left.
// The budget check and the insert are one statement, so concurrent clicks cannot overspend.
func (s *sqliteRetroRepository) AddVote(v *model.RetroVote, budget int) error {
	res, err := s.db.Exec(`
		INSERT INTO retro_votes (id, retro_id, card_id, voter, created_at)
		SELECT ?, ?, ?, ?, ?
		WHERE EXISTS (SELECT 1 FROM retros WHERE id = ? AND phase = 'vote')
		  AND (SELECT COUNT(*) FROM retro_votes WHERE retro_id = ? AND voter = ?) < ?`,
		v.ID, v.RetroID, v.CardID, v.Voter, v.CreatedAt,
		v.RetroID, v.RetroID, v.Voter, budget)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		var phase string
		if err := s.db.QueryRow(`SELECT phase FROM retros WHERE id = ?`, v.RetroID).Scan(&phase); err == nil && phase != string(model.RetroPhaseVote) {
			return model.ErrRetroWrongPhase
		}
		return model.ErrRetroVoteBudget
	}
	return nil
}

// RemoveVote takes back one of the voter's votes on a card, while voting is still open
func (s *sqliteRetroRepository) RemoveVote(retroID, cardID, voter string) error {
	res, err := s.db.Exec(`
		DELETE FROM retro_votes WHERE id = (
			SELECT id FROM retro_votes WHERE retro_id = ? AND card_id = ? AND voter = ? ORDER BY created_at DESC LIMIT 1)
		AND EXISTS (SELECT 1 FROM retros WHERE id = ? AND phase = 'vote')`,
		retroID, cardID, voter, retroID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "vote", voter+" on "+cardID)
}

// VoteCounts returns votes per card for the retro; with a voter, only that voter's votes
func (s *sqliteRetroRepository) VoteCounts(retroID, voter string) (map[string]int, error) {
	q := `SELECT card_id, COUNT(*) FROM retro_votes WHERE retro_id = ?`
	args := []any{retroID}
	if voter != "" {
		q += ` AND voter = ?`
		args = append(args, voter)
	}
	rows, err := s.db.Query(q+` GROUP BY card_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (s *sqliteRetroRepository) CountVoters(retroID string) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(DISTINCT voter) FROM retro_votes WHERE retro_id = ?`, retroID).Scan(&n)
	return n, err
}

const retroActionSelect = `id, retro_id, workspace_id, card_id, title, owner, due_date, status, created_at, updated_at, completed_at`

func scanRetroAction(row interface{ Scan(...any) error }) (*model.RetroActionItem, error) {
	var a model.RetroActionItem
	var card, owner, due sql.NullString
	var completed sql.NullTime
	if err := row.Scan(&a.ID, &a.RetroID, &a.WorkspaceID, &card, &a.Title, &owner, &due, &a.Status,
		&a.CreatedAt, &a.UpdatedAt, &completed); err != nil {
		return nil, err
	}
	a.CardID, a.Owner, a.DueDate = card.String, owner.String, due.String
	if completed.Valid {
		t := completed.Time
		a.CompletedAt = &t
	}
	return &a, nil
}

func (s *sqliteRetroRepository) CreateAction(a *model.RetroActionItem) error {
	_, err := s.db.Exec(`INSERT INTO retro_action_items (`+retroActionSelect+`) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.RetroID, a.WorkspaceID, nullIfEmpty(a.CardID), a.Title, a.Owner, a.DueDate, a.Status,
		a.CreatedAt, a.UpdatedAt, a.CompletedAt)
	return err
}

func (s *sqliteRetroRepository) GetAction(id string) (*model.RetroActionItem, error) {
	a, err := scanRetroAction(s.db.QueryRow(`SELECT `+retroActionSelect+` FROM retro_action_items WHERE id = ?`, id))
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("action item not found: %s", id)
		}
		return nil, err
	}
	return a, nil
}

// ListActions returns action items oldest first
func (s *sqliteRetroRepository) ListActions(filter model.RetroActionFilter) ([]model.RetroActionItem, error) {
	conds := []string{"1=1"}
	args := []any{}
	for _, f := range []struct{ col, val string }{
		{"workspace_id", filter.WorkspaceID}, {"retro_id", filter.RetroID}, {"owner", filter.Owner}, {"status", filter.Status},
	} {
		if f.val != "" {
			conds = append(conds, f.col+" = ?")
			args = append(args, f.val)
		}
	}
	rows, err := s.db.Query(`SELECT `+retroActionSelect+` FROM retro_action_items WHERE `+strings.Join(conds, " AND ")+
		` ORDER BY created_at ASC, id ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []model.RetroActionItem{}
	for rows.Next() {
		a, err := scanRetroAction(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *a)
	}
	return items, rows.Err()
}

func (s *sqliteRetroRepository) UpdateAction(a *model.RetroActionItem) error {
	res, err := s.db.Exec(`UPDATE retro_action_items SET title = ?, owner = ?, due_date = ?, status = ?, updated_at = ?, completed_at = ?
		WHERE id = ?`, a.Title, a.Owner, a.DueDate, a.Status, a.UpdatedAt, a.CompletedAt, a.ID)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "action item", a.ID)
}

func (s *sqliteRetroRepository) DeleteAction(id string) error {
	res, err := s.db.Exec(`DELETE FROM retro_action_items WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "action item", id)
}

// GetRetroAnalytics summarises a workspace's retros and the follow-through on their action items.
// An open action item is overdue once its YYYY-MM-DD due date is before today.
func (s *sqliteRetroRepository) GetRetroAnalytics(workspaceID, today string) (*model.RetroAnalytics, error) {
	a := &model.RetroAnalytics{
		WorkspaceID:     workspaceID,
		FormatBreakdown: map[string]int{},
		TopActionOwners: map[string]int{},
	}
	rows, err := s.db.Query(`SELECT format, COUNT(*), COALESCE(SUM(phase = 'closed'), 0) FROM retros WHERE workspace_id = ? GROUP BY format`, workspaceID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var f string
		var n, closed int
		if err := rows.Scan(&f, &n, &closed); err != nil {
			rows.Close()
			return nil, err
		}
		a.FormatBreakdown[f] = n
		a.TotalRetros += n
		a.ClosedRetros += closed
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var cards, participants int
	if err := s.db.QueryRow(`
		SELECT COUNT(*), COUNT(DISTINCT c.retro_id || ':' || c.author)
		FROM retro_cards c JOIN retros r ON r.id = c.retro_id WHERE r.workspace_id = ?`, workspaceID,
	).Scan(&cards, &participants); err != nil {
		return nil, err
	}
	if a.TotalRetros > 0 {
		a.AvgCardsPerRetro = float64(cards) / float64(a.TotalRetros)
		a.AvgParticipants = float64(participants) / float64(a.TotalRetros)
	}

	if err := s.db.QueryRow(`
		SELECT COUNT(*),
		       COALESCE(SUM(status = 'open'), 0),
		       COALESCE(SUM(status = 'done'), 0),
		       COALESCE(SUM(status = 'dropped'), 0),
		       COALESCE(SUM(status = 'open' AND due_date != '' AND due_date < ?), 0)
		FROM retro_action_items WHERE workspace_id = ?`, today, workspaceID,
	).Scan(&a.TotalActionItems, &a.OpenActionItems, &a.DoneActionItems, &a.DroppedActionItems, &a.OverdueActionItems); err != nil {
		return nil, err
	}
	// Follow-through counts items whose fate is known: done, dropped, or open past their due date
	if settled := a.DoneActionItems + a.DroppedActionItems + a.OverdueActionItems; settled > 0 {
		a.FollowThroughRate = float64(a.DoneActionItems) / float64(settled)
	}

	owners, err := s.db.Query(`SELECT COALESCE(NULLIF(owner, ''), 'unassigned'), COUNT(*) FROM retro_action_items
		WHERE workspace_id = ? AND status = 'open' GROUP BY 1`, workspaceID)
	if err != nil {
		return nil, err
	}
	defer owners.Close()
	for owners.Next() {
		var o string
		var n int
		if err := owners.Scan(&o, &n); err != nil {
			return nil, err
		}
		a.TopActionOwners[o] = n
	}
	return a, owners.Err()
}
