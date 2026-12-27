package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// BoardRepository defines persistence operations for Kanban boards, columns, swimlanes, cards, and flow history
type BoardRepository interface {
	CreateBoard(b *model.Board) error
	GetBoardByID(id string) (*model.Board, error)
	ListBoards(filter model.BoardFilter) ([]model.Board, int, error)
	UpdateBoard(b *model.Board) error
	DeleteBoard(id string) error

	CreateColumn(c *model.BoardColumn) error
	GetColumnByID(id string) (*model.BoardColumn, error)
	ListColumns(boardID string) ([]model.BoardColumn, error)
	UpdateColumn(c *model.BoardColumn) error
	DeleteColumn(id string) error
	NextColumnPosition(boardID string) (int, error)

	CreateSwimlane(s *model.BoardSwimlane) error
	GetSwimlaneByID(id string) (*model.BoardSwimlane, error)
	ListSwimlanes(boardID string) ([]model.BoardSwimlane, error)
	DeleteSwimlane(id string) error
	NextSwimlanePosition(boardID string) (int, error)

	CreateCard(c *model.BoardCard) error
	GetCardByID(id string) (*model.BoardCard, error)
	ListCards(filter model.BoardCardFilter) ([]model.BoardCard, int, error)
	UpdateCard(c *model.BoardCard) error
	DeleteCard(id string) error
	CountCardsInColumn(columnID string) (int, error)

	MoveCard(c *model.BoardCard, fromColumnID string, fromPosition int, t *model.BoardCardTransition) error
	ListTransitions(cardID string) ([]model.BoardCardTransition, error)

	GetBoardAnalytics(boardID string, now time.Time) (*model.BoardAnalytics, error)
}

type sqliteBoardRepository struct {
	db *sql.DB
}

// NewBoardRepository creates a new SQLite-backed BoardRepository
func NewBoardRepository(db *sql.DB) BoardRepository {
	return &sqliteBoardRepository{db: db}
}

const boardSelect = `id, workspace_id, project_id, code, name, description, type, archived, owner, created_at, updated_at`

func scanBoard(row interface{ Scan(...any) error }) (*model.Board, error) {
	var b model.Board
	var projectID, description, owner sql.NullString
	err := row.Scan(
		&b.ID, &b.WorkspaceID, &projectID, &b.Code, &b.Name, &description,
		&b.Type, &b.Archived, &owner, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	b.ProjectID = projectID.String
	b.Description = description.String
	b.Owner = owner.String
	return &b, nil
}

func (r *sqliteBoardRepository) CreateBoard(b *model.Board) error {
	_, err := r.db.Exec(`
		INSERT INTO boards (`+boardSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.WorkspaceID, b.ProjectID, b.Code, b.Name, b.Description,
		b.Type, b.Archived, b.Owner, b.CreatedAt, b.UpdatedAt,
	)
	return err
}

func (r *sqliteBoardRepository) GetBoardByID(id string) (*model.Board, error) {
	row := r.db.QueryRow(`SELECT `+boardSelect+` FROM boards WHERE id = ?`, id)
	b, err := scanBoard(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("board not found: %s", id)
		}
		return nil, err
	}
	return b, nil
}

func (r *sqliteBoardRepository) ListBoards(filter model.BoardFilter) ([]model.Board, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.ProjectID != "" {
		conds = append(conds, "project_id = ?")
		args = append(args, filter.ProjectID)
	}
	if filter.Type != "" {
		conds = append(conds, "type = ?")
		args = append(args, filter.Type)
	}
	if !filter.IncludeArchived {
		conds = append(conds, "archived = 0")
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM boards "+where, args...).Scan(&total); err != nil {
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
	rows, err := r.db.Query(
		"SELECT "+boardSelect+" FROM boards "+where+" ORDER BY created_at DESC LIMIT ? OFFSET ?",
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.Board{}
	for rows.Next() {
		b, err := scanBoard(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *b)
	}
	return items, total, rows.Err()
}

func (r *sqliteBoardRepository) UpdateBoard(b *model.Board) error {
	res, err := r.db.Exec(`
		UPDATE boards SET name = ?, description = ?, owner = ?, archived = ?, updated_at = ?
		WHERE id = ?`,
		b.Name, b.Description, b.Owner, b.Archived, b.UpdatedAt, b.ID,
	)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "board", b.ID)
}

// DeleteBoard removes a board and all of its columns, swimlanes, cards, and transitions atomically.
// Children are deleted explicitly because SQLite foreign key enforcement is not enabled.
func (r *sqliteBoardRepository) DeleteBoard(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, table := range []string{"board_card_transitions", "board_cards", "board_swimlanes", "board_columns"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE board_id = ?", id); err != nil {
			return err
		}
	}
	res, err := tx.Exec(`DELETE FROM boards WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "board", id); err != nil {
		return err
	}
	return tx.Commit()
}

func requireBoardRowAffected(res sql.Result, entity, id string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%s not found: %s", entity, id)
	}
	return nil
}

const columnSelect = `id, workspace_id, board_id, name, category, position, wip_limit, policy, created_at, updated_at`

func scanBoardColumn(row interface{ Scan(...any) error }) (*model.BoardColumn, error) {
	var c model.BoardColumn
	var policy sql.NullString
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.BoardID, &c.Name, &c.Category,
		&c.Position, &c.WIPLimit, &policy, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.Policy = policy.String
	return &c, nil
}

func (r *sqliteBoardRepository) CreateColumn(c *model.BoardColumn) error {
	_, err := r.db.Exec(`
		INSERT INTO board_columns (`+columnSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.WorkspaceID, c.BoardID, c.Name, c.Category,
		c.Position, c.WIPLimit, c.Policy, c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *sqliteBoardRepository) GetColumnByID(id string) (*model.BoardColumn, error) {
	row := r.db.QueryRow(`SELECT `+columnSelect+` FROM board_columns WHERE id = ?`, id)
	c, err := scanBoardColumn(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("board column not found: %s", id)
		}
		return nil, err
	}
	return c, nil
}

func (r *sqliteBoardRepository) ListColumns(boardID string) ([]model.BoardColumn, error) {
	rows, err := r.db.Query(
		`SELECT `+columnSelect+` FROM board_columns WHERE board_id = ? ORDER BY position ASC, created_at ASC`,
		boardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.BoardColumn{}
	for rows.Next() {
		c, err := scanBoardColumn(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *c)
	}
	return items, rows.Err()
}

func (r *sqliteBoardRepository) UpdateColumn(c *model.BoardColumn) error {
	res, err := r.db.Exec(`
		UPDATE board_columns SET name = ?, category = ?, position = ?, wip_limit = ?, policy = ?, updated_at = ?
		WHERE id = ?`,
		c.Name, c.Category, c.Position, c.WIPLimit, c.Policy, c.UpdatedAt, c.ID,
	)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "board column", c.ID)
}

func (r *sqliteBoardRepository) DeleteColumn(id string) error {
	res, err := r.db.Exec(`DELETE FROM board_columns WHERE id = ?`, id)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "board column", id)
}

func (r *sqliteBoardRepository) NextColumnPosition(boardID string) (int, error) {
	var maxPos sql.NullInt64
	if err := r.db.QueryRow(`SELECT MAX(position) FROM board_columns WHERE board_id = ?`, boardID).Scan(&maxPos); err != nil {
		return 0, err
	}
	return int(maxPos.Int64) + 1, nil
}

const swimlaneSelect = `id, workspace_id, board_id, name, position, color, created_at`

func scanBoardSwimlane(row interface{ Scan(...any) error }) (*model.BoardSwimlane, error) {
	var s model.BoardSwimlane
	var color sql.NullString
	if err := row.Scan(&s.ID, &s.WorkspaceID, &s.BoardID, &s.Name, &s.Position, &color, &s.CreatedAt); err != nil {
		return nil, err
	}
	s.Color = color.String
	return &s, nil
}

func (r *sqliteBoardRepository) CreateSwimlane(s *model.BoardSwimlane) error {
	_, err := r.db.Exec(`
		INSERT INTO board_swimlanes (`+swimlaneSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		s.ID, s.WorkspaceID, s.BoardID, s.Name, s.Position, s.Color, s.CreatedAt,
	)
	return err
}

func (r *sqliteBoardRepository) GetSwimlaneByID(id string) (*model.BoardSwimlane, error) {
	row := r.db.QueryRow(`SELECT `+swimlaneSelect+` FROM board_swimlanes WHERE id = ?`, id)
	s, err := scanBoardSwimlane(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("board swimlane not found: %s", id)
		}
		return nil, err
	}
	return s, nil
}

func (r *sqliteBoardRepository) ListSwimlanes(boardID string) ([]model.BoardSwimlane, error) {
	rows, err := r.db.Query(
		`SELECT `+swimlaneSelect+` FROM board_swimlanes WHERE board_id = ? ORDER BY position ASC, created_at ASC`,
		boardID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.BoardSwimlane{}
	for rows.Next() {
		s, err := scanBoardSwimlane(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *s)
	}
	return items, rows.Err()
}

// DeleteSwimlane removes a swimlane and moves its cards back to the default (unassigned) lane
func (r *sqliteBoardRepository) DeleteSwimlane(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`UPDATE board_cards SET swimlane_id = '' WHERE swimlane_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM board_swimlanes WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "board swimlane", id); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *sqliteBoardRepository) NextSwimlanePosition(boardID string) (int, error) {
	var maxPos sql.NullInt64
	if err := r.db.QueryRow(`SELECT MAX(position) FROM board_swimlanes WHERE board_id = ?`, boardID).Scan(&maxPos); err != nil {
		return 0, err
	}
	return int(maxPos.Int64) + 1, nil
}

const cardSelect = `id, workspace_id, board_id, column_id, swimlane_id, task_id, title, assignee, priority,
	story_points, position, blocked, blocked_reason, entered_column_at, started_at, completed_at, created_at, updated_at`

func scanBoardCard(row interface{ Scan(...any) error }) (*model.BoardCard, error) {
	var c model.BoardCard
	var swimlaneID, taskID, assignee, blockedReason sql.NullString
	var startedAt, completedAt sql.NullTime
	err := row.Scan(
		&c.ID, &c.WorkspaceID, &c.BoardID, &c.ColumnID, &swimlaneID, &taskID, &c.Title, &assignee, &c.Priority,
		&c.StoryPoints, &c.Position, &c.Blocked, &blockedReason, &c.EnteredColumnAt, &startedAt, &completedAt,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	c.SwimlaneID = swimlaneID.String
	c.TaskID = taskID.String
	c.Assignee = assignee.String
	c.BlockedReason = blockedReason.String
	if startedAt.Valid {
		t := startedAt.Time
		c.StartedAt = &t
	}
	if completedAt.Valid {
		t := completedAt.Time
		c.CompletedAt = &t
	}
	return &c, nil
}

// cardTimeArgs converts optional card timestamps into SQL arguments (NULL when unset)
func cardTimeArgs(c *model.BoardCard) (any, any) {
	var started, completed any
	if c.StartedAt != nil {
		started = *c.StartedAt
	}
	if c.CompletedAt != nil {
		completed = *c.CompletedAt
	}
	return started, completed
}

func (r *sqliteBoardRepository) CreateCard(c *model.BoardCard) error {
	started, completed := cardTimeArgs(c)
	_, err := r.db.Exec(`
		INSERT INTO board_cards (`+cardSelect+`)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.WorkspaceID, c.BoardID, c.ColumnID, c.SwimlaneID, c.TaskID, c.Title, c.Assignee, c.Priority,
		c.StoryPoints, c.Position, c.Blocked, c.BlockedReason, c.EnteredColumnAt, started, completed,
		c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *sqliteBoardRepository) GetCardByID(id string) (*model.BoardCard, error) {
	row := r.db.QueryRow(`SELECT `+cardSelect+` FROM board_cards WHERE id = ?`, id)
	c, err := scanBoardCard(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("board card not found: %s", id)
		}
		return nil, err
	}
	return c, nil
}

// ListCards returns cards ordered as they appear on the board: by column position, then card position
func (r *sqliteBoardRepository) ListCards(filter model.BoardCardFilter) ([]model.BoardCard, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.BoardID != "" {
		conds = append(conds, "board_id = ?")
		args = append(args, filter.BoardID)
	}
	if filter.ColumnID != "" {
		conds = append(conds, "column_id = ?")
		args = append(args, filter.ColumnID)
	}
	if filter.SwimlaneID != "" {
		conds = append(conds, "swimlane_id = ?")
		args = append(args, filter.SwimlaneID)
	}
	if filter.Assignee != "" {
		conds = append(conds, "assignee = ?")
		args = append(args, filter.Assignee)
	}
	if filter.Blocked != nil {
		conds = append(conds, "blocked = ?")
		args = append(args, *filter.Blocked)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM board_cards "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 500
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}
	rows, err := r.db.Query(
		"SELECT "+cardSelect+" FROM board_cards "+where+`
		ORDER BY (SELECT position FROM board_columns WHERE board_columns.id = board_cards.column_id) ASC,
		         position ASC, created_at ASC
		LIMIT ? OFFSET ?`,
		append(args, limit, offset)...,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []model.BoardCard{}
	for rows.Next() {
		c, err := scanBoardCard(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *c)
	}
	return items, total, rows.Err()
}

// UpdateCard persists card details and flags; column and position changes go through MoveCard
func (r *sqliteBoardRepository) UpdateCard(c *model.BoardCard) error {
	res, err := r.db.Exec(`
		UPDATE board_cards SET title = ?, assignee = ?, priority = ?, story_points = ?, task_id = ?,
			blocked = ?, blocked_reason = ?, updated_at = ?
		WHERE id = ?`,
		c.Title, c.Assignee, c.Priority, c.StoryPoints, c.TaskID, c.Blocked, c.BlockedReason, c.UpdatedAt, c.ID,
	)
	if err != nil {
		return err
	}
	return requireBoardRowAffected(res, "board card", c.ID)
}

// DeleteCard removes a card and its transitions, and closes the position gap in its column
func (r *sqliteBoardRepository) DeleteCard(id string) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	var columnID string
	var position int
	if err := tx.QueryRow(`SELECT column_id, position FROM board_cards WHERE id = ?`, id).Scan(&columnID, &position); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("board card not found: %s", id)
		}
		return err
	}
	if _, err := tx.Exec(`DELETE FROM board_card_transitions WHERE card_id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM board_cards WHERE id = ?`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE board_cards SET position = position - 1 WHERE column_id = ? AND position > ?`, columnID, position); err != nil {
		return err
	}
	return tx.Commit()
}

func (r *sqliteBoardRepository) CountCardsInColumn(columnID string) (int, error) {
	var n int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM board_cards WHERE column_id = ?`, columnID).Scan(&n)
	return n, err
}

// MoveCard relocates a card to c.ColumnID/c.Position in one transaction: it closes the gap left in the
// source column, opens a slot in the target column, saves the card, and records the transition (if any).
func (r *sqliteBoardRepository) MoveCard(c *model.BoardCard, fromColumnID string, fromPosition int, t *model.BoardCardTransition) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`
		UPDATE board_cards SET position = position - 1
		WHERE column_id = ? AND position > ? AND id != ?`,
		fromColumnID, fromPosition, c.ID,
	); err != nil {
		return err
	}
	if _, err := tx.Exec(`
		UPDATE board_cards SET position = position + 1
		WHERE column_id = ? AND position >= ? AND id != ?`,
		c.ColumnID, c.Position, c.ID,
	); err != nil {
		return err
	}

	started, completed := cardTimeArgs(c)
	res, err := tx.Exec(`
		UPDATE board_cards SET column_id = ?, swimlane_id = ?, position = ?, entered_column_at = ?,
			started_at = ?, completed_at = ?, updated_at = ?
		WHERE id = ?`,
		c.ColumnID, c.SwimlaneID, c.Position, c.EnteredColumnAt, started, completed, c.UpdatedAt, c.ID,
	)
	if err != nil {
		return err
	}
	if err := requireBoardRowAffected(res, "board card", c.ID); err != nil {
		return err
	}

	if t != nil {
		if _, err := tx.Exec(`
			INSERT INTO board_card_transitions (
				id, workspace_id, board_id, card_id, from_column_id, to_column_id,
				moved_by, wip_override, dwell_seconds, transitioned_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			t.ID, t.WorkspaceID, t.BoardID, t.CardID, t.FromColumnID, t.ToColumnID,
			t.MovedBy, t.WIPOverride, t.DwellSeconds, t.TransitionedAt,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *sqliteBoardRepository) ListTransitions(cardID string) ([]model.BoardCardTransition, error) {
	rows, err := r.db.Query(`
		SELECT id, workspace_id, board_id, card_id, from_column_id, to_column_id,
		       moved_by, wip_override, dwell_seconds, transitioned_at
		FROM board_card_transitions WHERE card_id = ? ORDER BY transitioned_at ASC`, cardID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.BoardCardTransition{}
	for rows.Next() {
		var t model.BoardCardTransition
		var fromCol, movedBy sql.NullString
		if err := rows.Scan(
			&t.ID, &t.WorkspaceID, &t.BoardID, &t.CardID, &fromCol, &t.ToColumnID,
			&movedBy, &t.WIPOverride, &t.DwellSeconds, &t.TransitionedAt,
		); err != nil {
			return nil, err
		}
		t.FromColumnID = fromCol.String
		t.MovedBy = movedBy.String
		items = append(items, t)
	}
	return items, rows.Err()
}

// GetBoardAnalytics computes Kanban flow metrics for a board as of now
func (r *sqliteBoardRepository) GetBoardAnalytics(boardID string, now time.Time) (*model.BoardAnalytics, error) {
	board, err := r.GetBoardByID(boardID)
	if err != nil {
		return nil, err
	}
	columns, err := r.ListColumns(boardID)
	if err != nil {
		return nil, err
	}
	cards, _, err := r.ListCards(model.BoardCardFilter{BoardID: boardID, Limit: 1 << 30})
	if err != nil {
		return nil, err
	}

	a := &model.BoardAnalytics{
		BoardID:           boardID,
		WorkspaceID:       board.WorkspaceID,
		TotalCards:        len(cards),
		ColumnLoad:        []model.BoardColumnLoad{},
		PriorityBreakdown: make(map[string]int),
		EvaluatedAt:       now,
	}

	category := make(map[string]model.BoardColumnCategory, len(columns))
	counts := make(map[string]int, len(columns))
	for _, col := range columns {
		category[col.ID] = col.Category
	}

	var cycleSum, leadSum, ageSum float64
	var cycleN, leadN int
	weekAgo, monthAgo := now.AddDate(0, 0, -7), now.AddDate(0, 0, -30)
	for _, c := range cards {
		counts[c.ColumnID]++
		a.PriorityBreakdown[string(c.Priority)]++
		cat := category[c.ColumnID]

		if cat == model.ColumnCategoryDone && c.CompletedAt != nil {
			a.CompletedCards++
			done := *c.CompletedAt
			if !done.Before(weekAgo) {
				a.Throughput7d++
			}
			if !done.Before(monthAgo) {
				a.Throughput30d++
			}
			leadSum += done.Sub(c.CreatedAt).Hours()
			leadN++
			if c.StartedAt != nil {
				cycleSum += done.Sub(*c.StartedAt).Hours()
				cycleN++
			}
			continue
		}

		if c.Blocked {
			a.BlockedCards++
		}
		if cat.IsActive() {
			a.ActiveCards++
			since := c.EnteredColumnAt
			if c.StartedAt != nil {
				since = *c.StartedAt
			}
			age := now.Sub(since).Hours()
			ageSum += age
			if age > a.OldestWIPAgeHours {
				a.OldestWIPAgeHours = age
			}
		}
	}
	a.OpenCards = a.TotalCards - a.CompletedCards
	if cycleN > 0 {
		a.AvgCycleTimeHours = cycleSum / float64(cycleN)
	}
	if leadN > 0 {
		a.AvgLeadTimeHours = leadSum / float64(leadN)
	}
	if a.ActiveCards > 0 {
		a.AvgWIPAgeHours = ageSum / float64(a.ActiveCards)
	}

	for _, col := range columns {
		load := model.BoardColumnLoad{
			ColumnID:  col.ID,
			Name:      col.Name,
			Category:  col.Category,
			WIPLimit:  col.WIPLimit,
			CardCount: counts[col.ID],
			OverLimit: col.WIPLimit > 0 && counts[col.ID] > col.WIPLimit,
		}
		if load.OverLimit {
			a.ColumnsOverWIP++
		}
		a.ColumnLoad = append(a.ColumnLoad, load)
	}

	var overrides sql.NullInt64
	if err := r.db.QueryRow(
		`SELECT COUNT(*), SUM(wip_override) FROM board_card_transitions WHERE board_id = ?`, boardID,
	).Scan(&a.TotalTransitions, &overrides); err != nil {
		return nil, err
	}
	a.WIPOverrides = int(overrides.Int64)

	// Composite Flow Health Score (0-100): penalize columns over WIP, blocked open work, and WIP overrides
	score := 100.0
	score -= 15.0 * float64(a.ColumnsOverWIP)
	if a.OpenCards > 0 {
		score -= 40.0 * float64(a.BlockedCards) / float64(a.OpenCards)
	}
	score -= 5.0 * float64(min(a.WIPOverrides, 4))
	a.FlowHealthScore = max(0, min(100, score))
	return a, nil
}
