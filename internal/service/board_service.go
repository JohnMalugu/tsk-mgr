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
