package service

import (
	"errors"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupBoardTestService(t *testing.T) BoardService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return NewBoardService(repository.NewBoardRepository(sqliteDB))
}

func columnNames(cols []model.BoardColumn) []string {
	names := make([]string, len(cols))
	for i, c := range cols {
		names[i] = c.Name
	}
	return names
}

func TestBoard_BoardsColumnsAndSwimlanes(t *testing.T) {
	svc := setupBoardTestService(t)

	// 1. Validation
	if _, err := svc.CreateBoard(model.CreateBoardRequest{}); err == nil {
		t.Fatal("expected validation error for missing board name")
	}
	if _, err := svc.CreateBoard(model.CreateBoardRequest{Name: "x", Type: "waterfall"}); err == nil {
		t.Fatal("expected validation error for unknown board type")
	}

	// 2. Board with default workflow columns
	b, err := svc.CreateBoard(model.CreateBoardRequest{WorkspaceID: "ws_brd", Name: "Platform Team", WithDefaultColumns: true})
	if err != nil || b.Code == "" || b.Type != model.BoardTypeKanban {
		t.Fatalf("CreateBoard failed: err=%v board=%+v", err, b)
	}
	cols, err := svc.ListColumns(b.ID)
	if err != nil || len(cols) != 5 {
		t.Fatalf("expected 5 default columns, got %d (err=%v)", len(cols), err)
	}
	if cols[2].Name != "In Progress" || cols[2].WIPLimit != 5 || cols[4].Category != model.ColumnCategoryDone {
		t.Fatalf("unexpected default columns: %+v", cols)
	}

	// 3. Add and reorder a column
	qa, err := svc.AddColumn(model.CreateBoardColumnRequest{BoardID: b.ID, Name: "QA", Category: model.ColumnCategoryReview, WIPLimit: 2})
	if err != nil || qa.Position != 6 {
		t.Fatalf("AddColumn failed: err=%v col=%+v", err, qa)
	}
	if _, err := svc.AddColumn(model.CreateBoardColumnRequest{BoardID: b.ID, Name: "Bad", WIPLimit: -1}); err == nil {
		t.Fatal("expected error for negative WIP limit")
	}
	pos := 5
	moved, err := svc.UpdateColumn(qa.ID, model.UpdateBoardColumnRequest{Position: &pos})
	if err != nil || moved.Position != 5 {
		t.Fatalf("UpdateColumn reorder failed: err=%v col=%+v", err, moved)
	}
	cols, _ = svc.ListColumns(b.ID)
	want := []string{"Backlog", "To Do", "In Progress", "Review", "QA", "Done"}
	got := columnNames(cols)
	for i := range want {
		if got[i] != want[i] || cols[i].Position != i+1 {
			t.Fatalf("unexpected column order after reorder: %v", got)
		}
	}

	// 4. Swimlanes
	expedite, err := svc.AddSwimlane(model.CreateBoardSwimlaneRequest{BoardID: b.ID, Name: "Expedite", Color: "#d33"})
	if err != nil || expedite.Position != 1 {
		t.Fatalf("AddSwimlane failed: err=%v lane=%+v", err, expedite)
	}
	if _, err := svc.AddSwimlane(model.CreateBoardSwimlaneRequest{BoardID: b.ID, Name: "Standard"}); err != nil {
		t.Fatalf("AddSwimlane failed: %v", err)
	}
	lanes, err := svc.ListSwimlanes(b.ID)
	if err != nil || len(lanes) != 2 || lanes[1].Position != 2 {
		t.Fatalf("ListSwimlanes failed: err=%v lanes=%+v", err, lanes)
	}
	if err := svc.DeleteSwimlane(expedite.ID); err != nil {
		t.Fatalf("DeleteSwimlane failed: %v", err)
	}

	// 5. Archived boards reject writes and drop out of the default listing
	archived := true
	if _, err := svc.UpdateBoard(b.ID, model.UpdateBoardRequest{Archived: &archived}); err != nil {
		t.Fatalf("UpdateBoard archive failed: %v", err)
	}
	if _, err := svc.AddColumn(model.CreateBoardColumnRequest{BoardID: b.ID, Name: "Late"}); !errors.Is(err, model.ErrBoardArchived) {
		t.Fatalf("expected ErrBoardArchived, got %v", err)
	}
	if _, total, _ := svc.ListBoards(model.BoardFilter{WorkspaceID: "ws_brd"}); total != 0 {
		t.Fatalf("expected archived board hidden from listing, got total=%d", total)
	}
	if _, total, _ := svc.ListBoards(model.BoardFilter{WorkspaceID: "ws_brd", IncludeArchived: true}); total != 1 {
		t.Fatalf("expected archived board with include_archived, got total=%d", total)
	}

	// 6. Delete cascades to columns
	if err := svc.DeleteBoard(b.ID); err != nil {
		t.Fatalf("DeleteBoard failed: %v", err)
	}
	if _, err := svc.GetBoard(b.ID); err == nil {
		t.Fatal("expected board to be gone after delete")
	}
	if err := svc.DeleteBoard(b.ID); err == nil {
		t.Fatal("expected not-found deleting a board twice")
	}
}
