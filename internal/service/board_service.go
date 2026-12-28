package service

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// BoardService defines business logic for Kanban boards, WIP-limited columns, swimlanes, cards, and flow metrics
type BoardService interface {
	CreateBoard(req model.CreateBoardRequest) (*model.Board, error)
	GetBoard(id string) (*model.Board, error)
	ListBoards(filter model.BoardFilter) ([]model.Board, int, error)
	UpdateBoard(id string, req model.UpdateBoardRequest) (*model.Board, error)
	DeleteBoard(id string) error

	AddColumn(req model.CreateBoardColumnRequest) (*model.BoardColumn, error)
	ListColumns(boardID string) ([]model.BoardColumn, error)
	UpdateColumn(id string, req model.UpdateBoardColumnRequest) (*model.BoardColumn, error)
	DeleteColumn(id string) error

	AddSwimlane(req model.CreateBoardSwimlaneRequest) (*model.BoardSwimlane, error)
	ListSwimlanes(boardID string) ([]model.BoardSwimlane, error)
	DeleteSwimlane(id string) error

	CreateCard(req model.CreateBoardCardRequest) (*model.BoardCard, error)
	GetCard(id string) (*model.BoardCard, error)
	ListCards(filter model.BoardCardFilter) ([]model.BoardCard, int, error)
	UpdateCard(id string, req model.UpdateBoardCardRequest) (*model.BoardCard, error)
	DeleteCard(id string) error

	MoveCard(id string, req model.MoveBoardCardRequest) (*model.BoardCard, error)
	BlockCard(id string, reason string) (*model.BoardCard, error)
	UnblockCard(id string) (*model.BoardCard, error)
	ListCardTransitions(cardID string) ([]model.BoardCardTransition, error)

	GetBoardView(id string) (*model.BoardView, error)
	GetAnalytics(boardID string) (*model.BoardAnalytics, error)
}

type boardService struct {
	repo repository.BoardRepository
	// mu serializes WIP-limit checks with the card writes that depend on them,
	// so concurrent creates/moves cannot overfill a column.
	mu sync.Mutex
}

// NewBoardService creates a new BoardService
func NewBoardService(repo repository.BoardRepository) BoardService {
	return &boardService{repo: repo}
}

var errBoardNameRequired = errors.New("board name is required")

// defaultBoardColumns is the starter workflow seeded when a board is created with_default_columns
var defaultBoardColumns = []struct {
	Name     string
	Category model.BoardColumnCategory
	WIPLimit int
}{
	{"Backlog", model.ColumnCategoryBacklog, 0},
	{"To Do", model.ColumnCategoryTodo, 0},
	{"In Progress", model.ColumnCategoryInProgress, 5},
	{"Review", model.ColumnCategoryReview, 3},
	{"Done", model.ColumnCategoryDone, 0},
}

func (s *boardService) CreateBoard(req model.CreateBoardRequest) (*model.Board, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	boardType := req.Type
	if boardType == "" {
		boardType = model.BoardTypeKanban
	}

	b := &model.Board{
		ID:          "brd_" + uuid.New().String(),
		WorkspaceID: ws,
		ProjectID:   strings.TrimSpace(req.ProjectID),
		Code:        "BRD-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Type:        boardType,
		Owner:       strings.TrimSpace(req.Owner),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateBoard(b); err != nil {
		return nil, err
	}

	if req.WithDefaultColumns {
		for i, def := range defaultBoardColumns {
			col := &model.BoardColumn{
				ID:          "bcol_" + uuid.New().String(),
				WorkspaceID: ws,
				BoardID:     b.ID,
				Name:        def.Name,
				Category:    def.Category,
				Position:    i + 1,
				WIPLimit:    def.WIPLimit,
				CreatedAt:   now,
				UpdatedAt:   now,
			}
			if err := s.repo.CreateColumn(col); err != nil {
				return nil, err
			}
		}
	}
	return b, nil
}

func (s *boardService) GetBoard(id string) (*model.Board, error) {
	return s.repo.GetBoardByID(id)
}

func (s *boardService) ListBoards(filter model.BoardFilter) ([]model.Board, int, error) {
	return s.repo.ListBoards(filter)
}

func (s *boardService) UpdateBoard(id string, req model.UpdateBoardRequest) (*model.Board, error) {
	b, err := s.repo.GetBoardByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errBoardNameRequired
		}
		b.Name = name
	}
	if req.Description != nil {
		b.Description = strings.TrimSpace(*req.Description)
	}
	if req.Owner != nil {
		b.Owner = strings.TrimSpace(*req.Owner)
	}
	if req.Archived != nil {
		b.Archived = *req.Archived
	}
	b.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateBoard(b); err != nil {
		return nil, err
	}
	return b, nil
}

func (s *boardService) DeleteBoard(id string) error {
	return s.repo.DeleteBoard(id)
}

// writableBoard loads a board and rejects writes to archived boards
func (s *boardService) writableBoard(boardID string) (*model.Board, error) {
	b, err := s.repo.GetBoardByID(boardID)
	if err != nil {
		return nil, err
	}
	if b.Archived {
		return nil, fmt.Errorf("%w: %s", model.ErrBoardArchived, b.Code)
	}
	return b, nil
}

func (s *boardService) AddColumn(req model.CreateBoardColumnRequest) (*model.BoardColumn, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	b, err := s.writableBoard(req.BoardID)
	if err != nil {
		return nil, err
	}
	pos, err := s.repo.NextColumnPosition(b.ID)
	if err != nil {
		return nil, err
	}
	category := req.Category
	if category == "" {
		category = model.ColumnCategoryTodo
	}
	now := time.Now().UTC()

	col := &model.BoardColumn{
		ID:          "bcol_" + uuid.New().String(),
		WorkspaceID: b.WorkspaceID,
		BoardID:     b.ID,
		Name:        strings.TrimSpace(req.Name),
		Category:    category,
		Position:    pos,
		WIPLimit:    req.WIPLimit,
		Policy:      strings.TrimSpace(req.Policy),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateColumn(col); err != nil {
		return nil, err
	}
	return col, nil
}

func (s *boardService) ListColumns(boardID string) ([]model.BoardColumn, error) {
	if _, err := s.repo.GetBoardByID(boardID); err != nil {
		return nil, err
	}
	return s.repo.ListColumns(boardID)
}

func (s *boardService) UpdateColumn(id string, req model.UpdateBoardColumnRequest) (*model.BoardColumn, error) {
	col, err := s.repo.GetColumnByID(id)
	if err != nil {
		return nil, err
	}
	if _, err := s.writableBoard(col.BoardID); err != nil {
		return nil, err
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("column name is required")
		}
		col.Name = name
	}
	if req.Category != nil {
		if !req.Category.IsValid() {
			return nil, errors.New("column category must be backlog, todo, in_progress, review, or done")
		}
		col.Category = *req.Category
	}
	if req.WIPLimit != nil {
		if *req.WIPLimit < 0 {
			return nil, errors.New("wip_limit cannot be negative")
		}
		col.WIPLimit = *req.WIPLimit
	}
	if req.Policy != nil {
		col.Policy = strings.TrimSpace(*req.Policy)
	}
	col.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateColumn(col); err != nil {
		return nil, err
	}
	if req.Position != nil && *req.Position != col.Position {
		if err := s.reorderColumn(col, *req.Position); err != nil {
			return nil, err
		}
	}
	return col, nil
}

// reorderColumn moves col to the 1-based target position and renumbers the board's columns contiguously
func (s *boardService) reorderColumn(col *model.BoardColumn, target int) error {
	cols, err := s.repo.ListColumns(col.BoardID)
	if err != nil {
		return err
	}
	ordered := make([]model.BoardColumn, 0, len(cols))
	for _, c := range cols {
		if c.ID != col.ID {
			ordered = append(ordered, c)
		}
	}
	idx := max(0, min(target-1, len(ordered)))
	ordered = append(ordered[:idx], append([]model.BoardColumn{*col}, ordered[idx:]...)...)

	for i := range ordered {
		if ordered[i].Position == i+1 {
			continue
		}
		ordered[i].Position = i + 1
		if err := s.repo.UpdateColumn(&ordered[i]); err != nil {
			return err
		}
	}
	col.Position = idx + 1
	return nil
}

func (s *boardService) DeleteColumn(id string) error {
	col, err := s.repo.GetColumnByID(id)
	if err != nil {
		return err
	}
	if _, err := s.writableBoard(col.BoardID); err != nil {
		return err
	}
	n, err := s.repo.CountCardsInColumn(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return fmt.Errorf("column %q still holds %d card(s); move them before deleting", col.Name, n)
	}
	return s.repo.DeleteColumn(id)
}

func (s *boardService) AddSwimlane(req model.CreateBoardSwimlaneRequest) (*model.BoardSwimlane, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	b, err := s.writableBoard(req.BoardID)
	if err != nil {
		return nil, err
	}
	pos, err := s.repo.NextSwimlanePosition(b.ID)
	if err != nil {
		return nil, err
	}

	lane := &model.BoardSwimlane{
		ID:          "blane_" + uuid.New().String(),
		WorkspaceID: b.WorkspaceID,
		BoardID:     b.ID,
		Name:        strings.TrimSpace(req.Name),
		Position:    pos,
		Color:       strings.TrimSpace(req.Color),
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateSwimlane(lane); err != nil {
		return nil, err
	}
	return lane, nil
}

func (s *boardService) ListSwimlanes(boardID string) ([]model.BoardSwimlane, error) {
	if _, err := s.repo.GetBoardByID(boardID); err != nil {
		return nil, err
	}
	return s.repo.ListSwimlanes(boardID)
}

func (s *boardService) DeleteSwimlane(id string) error {
	lane, err := s.repo.GetSwimlaneByID(id)
	if err != nil {
		return err
	}
	if _, err := s.writableBoard(lane.BoardID); err != nil {
		return err
	}
	return s.repo.DeleteSwimlane(id)
}

// columnOnBoard loads a column and verifies it belongs to the given board
func (s *boardService) columnOnBoard(boardID, columnID string) (*model.BoardColumn, error) {
	col, err := s.repo.GetColumnByID(columnID)
	if err != nil {
		return nil, err
	}
	if col.BoardID != boardID {
		return nil, fmt.Errorf("column %s does not belong to board %s", columnID, boardID)
	}
	return col, nil
}

// checkSwimlane verifies an optional swimlane belongs to the given board
func (s *boardService) checkSwimlane(boardID, swimlaneID string) error {
	if swimlaneID == "" {
		return nil
	}
	lane, err := s.repo.GetSwimlaneByID(swimlaneID)
	if err != nil {
		return err
	}
	if lane.BoardID != boardID {
		return fmt.Errorf("swimlane %s does not belong to board %s", swimlaneID, boardID)
	}
	return nil
}

// checkWIP reports whether adding one card to col would breach its WIP limit.
// With force, a breach is allowed and reported as an override; without it, ErrWIPLimitExceeded is returned.
func (s *boardService) checkWIP(col *model.BoardColumn, force bool) (bool, error) {
	if col.WIPLimit <= 0 {
		return false, nil
	}
	n, err := s.repo.CountCardsInColumn(col.ID)
	if err != nil {
		return false, err
	}
	if n < col.WIPLimit {
		return false, nil
	}
	if force {
		return true, nil
	}
	return false, fmt.Errorf("%w: %q holds %d/%d cards", model.ErrWIPLimitExceeded, col.Name, n, col.WIPLimit)
}

// applyCategoryTimestamps stamps started/completed times as a card enters a column category.
// StartedAt is set once, on first entry into active or done work; leaving done clears CompletedAt (reopen).
func applyCategoryTimestamps(c *model.BoardCard, cat model.BoardColumnCategory, now time.Time) {
	if (cat.IsActive() || cat == model.ColumnCategoryDone) && c.StartedAt == nil {
		c.StartedAt = &now
	}
	if cat == model.ColumnCategoryDone {
		if c.CompletedAt == nil {
			c.CompletedAt = &now
		}
	} else {
		c.CompletedAt = nil
	}
}

func (s *boardService) CreateCard(req model.CreateBoardCardRequest) (*model.BoardCard, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := s.writableBoard(req.BoardID)
	if err != nil {
		return nil, err
	}
	var col *model.BoardColumn
	if req.ColumnID != "" {
		if col, err = s.columnOnBoard(b.ID, req.ColumnID); err != nil {
			return nil, err
		}
	} else {
		cols, err := s.repo.ListColumns(b.ID)
		if err != nil {
			return nil, err
		}
		if len(cols) == 0 {
			return nil, errors.New("board has no columns; add a column before creating cards")
		}
		col = &cols[0]
	}
	if err := s.checkSwimlane(b.ID, req.SwimlaneID); err != nil {
		return nil, err
	}
	if _, err := s.checkWIP(col, false); err != nil {
		return nil, err
	}
	count, err := s.repo.CountCardsInColumn(col.ID)
	if err != nil {
		return nil, err
	}
	priority := req.Priority
	if priority == "" {
		priority = model.CardPriorityMedium
	}
	now := time.Now().UTC()

	c := &model.BoardCard{
		ID:              "bcard_" + uuid.New().String(),
		WorkspaceID:     b.WorkspaceID,
		BoardID:         b.ID,
		ColumnID:        col.ID,
		SwimlaneID:      req.SwimlaneID,
		TaskID:          strings.TrimSpace(req.TaskID),
		Title:           strings.TrimSpace(req.Title),
		Assignee:        strings.TrimSpace(req.Assignee),
		Priority:        priority,
		StoryPoints:     req.StoryPoints,
		Position:        count + 1,
		EnteredColumnAt: now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	applyCategoryTimestamps(c, col.Category, now)
	if err := s.repo.CreateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *boardService) GetCard(id string) (*model.BoardCard, error) {
	return s.repo.GetCardByID(id)
}

func (s *boardService) ListCards(filter model.BoardCardFilter) ([]model.BoardCard, int, error) {
	if filter.BoardID != "" {
		if _, err := s.repo.GetBoardByID(filter.BoardID); err != nil {
			return nil, 0, err
		}
	}
	return s.repo.ListCards(filter)
}

func (s *boardService) UpdateCard(id string, req model.UpdateBoardCardRequest) (*model.BoardCard, error) {
	c, err := s.repo.GetCardByID(id)
	if err != nil {
		return nil, err
	}
	if _, err := s.writableBoard(c.BoardID); err != nil {
		return nil, err
	}
	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, errors.New("card title is required")
		}
		c.Title = title
	}
	if req.Assignee != nil {
		c.Assignee = strings.TrimSpace(*req.Assignee)
	}
	if req.Priority != nil {
		if !req.Priority.IsValid() {
			return nil, errors.New("priority must be low, medium, high, or urgent")
		}
		c.Priority = *req.Priority
	}
	if req.StoryPoints != nil {
		if *req.StoryPoints < 0 {
			return nil, errors.New("story_points cannot be negative")
		}
		c.StoryPoints = *req.StoryPoints
	}
	if req.TaskID != nil {
		c.TaskID = strings.TrimSpace(*req.TaskID)
	}
	c.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *boardService) DeleteCard(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.repo.GetCardByID(id)
	if err != nil {
		return err
	}
	if _, err := s.writableBoard(c.BoardID); err != nil {
		return err
	}
	return s.repo.DeleteCard(id)
}

// MoveCard moves a card to a column/swimlane/position, enforcing the target column's WIP limit
// (unless forced, which is recorded as an override) and logging a transition for flow metrics.
func (s *boardService) MoveCard(id string, req model.MoveBoardCardRequest) (*model.BoardCard, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	c, err := s.repo.GetCardByID(id)
	if err != nil {
		return nil, err
	}
	if _, err := s.writableBoard(c.BoardID); err != nil {
		return nil, err
	}
	target, err := s.columnOnBoard(c.BoardID, req.ColumnID)
	if err != nil {
		return nil, err
	}
	if req.SwimlaneID != nil {
		if err := s.checkSwimlane(c.BoardID, *req.SwimlaneID); err != nil {
			return nil, err
		}
		c.SwimlaneID = *req.SwimlaneID
	}

	sameColumn := target.ID == c.ColumnID
	override := false
	if !sameColumn {
		if override, err = s.checkWIP(target, req.Force); err != nil {
			return nil, err
		}
	}
	count, err := s.repo.CountCardsInColumn(target.ID)
	if err != nil {
		return nil, err
	}
	maxPos := count + 1
	if sameColumn {
		maxPos = count
	}
	pos := req.Position
	if pos == 0 || pos > maxPos {
		pos = maxPos
	}

	fromColumn, fromPosition := c.ColumnID, c.Position
	now := time.Now().UTC()
	var t *model.BoardCardTransition
	if !sameColumn {
		t = &model.BoardCardTransition{
			ID:             "btrn_" + uuid.New().String(),
			WorkspaceID:    c.WorkspaceID,
			BoardID:        c.BoardID,
			CardID:         c.ID,
			FromColumnID:   fromColumn,
			ToColumnID:     target.ID,
			MovedBy:        strings.TrimSpace(req.MovedBy),
			WIPOverride:    override,
			DwellSeconds:   int64(now.Sub(c.EnteredColumnAt).Seconds()),
			TransitionedAt: now,
		}
		c.EnteredColumnAt = now
		applyCategoryTimestamps(c, target.Category, now)
	}
	c.ColumnID = target.ID
	c.Position = pos
	c.UpdatedAt = now
	if err := s.repo.MoveCard(c, fromColumn, fromPosition, t); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *boardService) setBlocked(id string, blocked bool, reason string) (*model.BoardCard, error) {
	c, err := s.repo.GetCardByID(id)
	if err != nil {
		return nil, err
	}
	if _, err := s.writableBoard(c.BoardID); err != nil {
		return nil, err
	}
	c.Blocked = blocked
	c.BlockedReason = reason
	c.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *boardService) BlockCard(id string, reason string) (*model.BoardCard, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return nil, errors.New("a reason is required to block a card")
	}
	return s.setBlocked(id, true, reason)
}

func (s *boardService) UnblockCard(id string) (*model.BoardCard, error) {
	return s.setBlocked(id, false, "")
}

func (s *boardService) ListCardTransitions(cardID string) ([]model.BoardCardTransition, error) {
	if _, err := s.repo.GetCardByID(cardID); err != nil {
		return nil, err
	}
	return s.repo.ListTransitions(cardID)
}

// GetBoardView returns a board with its ordered columns, swimlanes, and cards in one payload
func (s *boardService) GetBoardView(id string) (*model.BoardView, error) {
	b, err := s.repo.GetBoardByID(id)
	if err != nil {
		return nil, err
	}
	cols, err := s.repo.ListColumns(id)
	if err != nil {
		return nil, err
	}
	lanes, err := s.repo.ListSwimlanes(id)
	if err != nil {
		return nil, err
	}
	cards, _, err := s.repo.ListCards(model.BoardCardFilter{BoardID: id, Limit: 1 << 30})
	if err != nil {
		return nil, err
	}
	return &model.BoardView{Board: *b, Columns: cols, Swimlanes: lanes, Cards: cards}, nil
}

// GetAnalytics returns Kanban flow metrics for a board: WIP load, throughput, cycle/lead time, and aging
func (s *boardService) GetAnalytics(boardID string) (*model.BoardAnalytics, error) {
	return s.repo.GetBoardAnalytics(boardID, time.Now().UTC())
}
