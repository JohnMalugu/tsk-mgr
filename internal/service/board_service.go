package service

import (
	"errors"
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
