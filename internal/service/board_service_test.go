package service

import (
	"errors"
	"fmt"
	"sync"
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

func TestBoard_CardsWIPMovesAndAnalytics(t *testing.T) {
	svc := setupBoardTestService(t)

	b, err := svc.CreateBoard(model.CreateBoardRequest{WorkspaceID: "ws_brd2", Name: "Delivery", WithDefaultColumns: true})
	if err != nil {
		t.Fatalf("CreateBoard failed: %v", err)
	}
	cols, _ := svc.ListColumns(b.ID)
	backlog, inProgress, review, done := cols[0], cols[2], cols[3], cols[4]
	wip := 2
	if _, err := svc.UpdateColumn(inProgress.ID, model.UpdateBoardColumnRequest{WIPLimit: &wip}); err != nil {
		t.Fatalf("UpdateColumn failed: %v", err)
	}

	// 1. Cards default to the first column, appended in order
	var cards []*model.BoardCard
	for i := 1; i <= 4; i++ {
		c, err := svc.CreateCard(model.CreateBoardCardRequest{BoardID: b.ID, Title: fmt.Sprintf("Card %d", i), StoryPoints: i})
		if err != nil || c.ColumnID != backlog.ID || c.Position != i || c.Priority != model.CardPriorityMedium || c.StartedAt != nil {
			t.Fatalf("CreateCard %d failed: err=%v card=%+v", i, err, c)
		}
		cards = append(cards, c)
	}

	// 2. Moving into In Progress starts the clock; a third card breaches WIP 2
	for _, c := range cards[:2] {
		moved, err := svc.MoveCard(c.ID, model.MoveBoardCardRequest{ColumnID: inProgress.ID, MovedBy: "amina"})
		if err != nil || moved.StartedAt == nil {
			t.Fatalf("MoveCard failed: err=%v card=%+v", err, moved)
		}
	}
	if _, err := svc.MoveCard(cards[2].ID, model.MoveBoardCardRequest{ColumnID: inProgress.ID}); !errors.Is(err, model.ErrWIPLimitExceeded) {
		t.Fatalf("expected ErrWIPLimitExceeded, got %v", err)
	}
	if _, err := svc.CreateCard(model.CreateBoardCardRequest{BoardID: b.ID, ColumnID: inProgress.ID, Title: "Sneaky"}); !errors.Is(err, model.ErrWIPLimitExceeded) {
		t.Fatalf("expected ErrWIPLimitExceeded on create, got %v", err)
	}
	forced, err := svc.MoveCard(cards[2].ID, model.MoveBoardCardRequest{ColumnID: inProgress.ID, Force: true, MovedBy: "lead"})
	if err != nil || forced.ColumnID != inProgress.ID {
		t.Fatalf("forced MoveCard failed: err=%v card=%+v", err, forced)
	}

	// 3. Backlog positions close up after cards leave; reorder within a column
	left, _, _ := svc.ListCards(model.BoardCardFilter{BoardID: b.ID, ColumnID: backlog.ID})
	if len(left) != 1 || left[0].ID != cards[3].ID || left[0].Position != 1 {
		t.Fatalf("expected backlog compacted to one card at position 1, got %+v", left)
	}
	if _, err := svc.MoveCard(cards[2].ID, model.MoveBoardCardRequest{ColumnID: inProgress.ID, Position: 1}); err != nil {
		t.Fatalf("reorder MoveCard failed: %v", err)
	}
	ip, _, _ := svc.ListCards(model.BoardCardFilter{BoardID: b.ID, ColumnID: inProgress.ID})
	if len(ip) != 3 || ip[0].ID != cards[2].ID || ip[1].ID != cards[0].ID || ip[2].ID != cards[1].ID {
		t.Fatalf("unexpected In Progress order after reorder: %+v", ip)
	}
	for i, c := range ip {
		if c.Position != i+1 {
			t.Fatalf("expected contiguous positions, got %d at index %d", c.Position, i)
		}
	}

	// 4. Block, review, done, and transition history
	if _, err := svc.BlockCard(cards[1].ID, ""); err == nil {
		t.Fatal("expected error blocking without a reason")
	}
	blocked, err := svc.BlockCard(cards[1].ID, "waiting on vendor API keys")
	if err != nil || !blocked.Blocked {
		t.Fatalf("BlockCard failed: err=%v card=%+v", err, blocked)
	}
	if _, err := svc.MoveCard(cards[0].ID, model.MoveBoardCardRequest{ColumnID: review.ID}); err != nil {
		t.Fatalf("MoveCard to review failed: %v", err)
	}
	finished, err := svc.MoveCard(cards[0].ID, model.MoveBoardCardRequest{ColumnID: done.ID})
	if err != nil || finished.CompletedAt == nil || finished.StartedAt == nil {
		t.Fatalf("MoveCard to done failed: err=%v card=%+v", err, finished)
	}
	history, err := svc.ListCardTransitions(cards[0].ID)
	if err != nil || len(history) != 3 || history[0].MovedBy != "amina" || history[2].ToColumnID != done.ID {
		t.Fatalf("unexpected transition history: err=%v history=%+v", err, history)
	}

	// 5. Columns holding cards cannot be deleted
	if err := svc.DeleteColumn(inProgress.ID); err == nil {
		t.Fatal("expected error deleting a column that holds cards")
	}

	// 6. Flow analytics
	a, err := svc.GetAnalytics(b.ID)
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if a.TotalCards != 4 || a.CompletedCards != 1 || a.OpenCards != 3 || a.ActiveCards != 2 || a.BlockedCards != 1 {
		t.Fatalf("unexpected card counts: %+v", a)
	}
	if a.Throughput7d != 1 || a.Throughput30d != 1 || a.WIPOverrides != 1 || a.TotalTransitions != 5 || a.ColumnsOverWIP != 0 {
		t.Fatalf("unexpected flow counts: %+v", a)
	}
	if a.AvgCycleTimeHours < 0 || a.AvgLeadTimeHours < a.AvgCycleTimeHours || a.OldestWIPAgeHours < a.AvgWIPAgeHours {
		t.Fatalf("inconsistent flow timings: %+v", a)
	}
	// 100 - 40*(1 blocked / 3 open) - 5*(1 override)
	if want := 100 - 40.0/3 - 5; a.FlowHealthScore < want-0.001 || a.FlowHealthScore > want+0.001 {
		t.Fatalf("expected FlowHealthScore %.3f, got %.3f", want, a.FlowHealthScore)
	}

	view, err := svc.GetBoardView(b.ID)
	if err != nil || len(view.Columns) != 5 || len(view.Cards) != 4 || view.Cards[0].ColumnID != backlog.ID {
		t.Fatalf("unexpected board view: err=%v view=%+v", err, view)
	}

	// 7. Deleting a card closes the gap in its column
	if err := svc.DeleteCard(cards[2].ID); err != nil {
		t.Fatalf("DeleteCard failed: %v", err)
	}
	ip, _, _ = svc.ListCards(model.BoardCardFilter{BoardID: b.ID, ColumnID: inProgress.ID})
	if len(ip) != 1 || ip[0].Position != 1 {
		t.Fatalf("expected one In Progress card at position 1 after delete, got %+v", ip)
	}
}

func TestBoard_ConcurrentMovesRespectWIPLimit(t *testing.T) {
	svc := setupBoardTestService(t)

	b, err := svc.CreateBoard(model.CreateBoardRequest{WorkspaceID: "ws_brd3", Name: "Race", WithDefaultColumns: true})
	if err != nil {
		t.Fatalf("CreateBoard failed: %v", err)
	}
	cols, _ := svc.ListColumns(b.ID)
	review := cols[3] // WIP limit 3

	const n = 10
	ids := make([]string, n)
	for i := range ids {
		c, err := svc.CreateCard(model.CreateBoardCardRequest{BoardID: b.ID, Title: fmt.Sprintf("Race %d", i)})
		if err != nil {
			t.Fatalf("CreateCard failed: %v", err)
		}
		ids[i] = c.ID
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	moved, rejected := 0, 0
	errCh := make(chan error, n)
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := svc.MoveCard(id, model.MoveBoardCardRequest{ColumnID: review.ID})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				moved++
			case errors.Is(err, model.ErrWIPLimitExceeded):
				rejected++
			default:
				errCh <- err
			}
		}(id)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("unexpected concurrent move error: %v", err)
	}
	if moved != 3 || rejected != n-3 {
		t.Fatalf("expected 3 moves and %d WIP rejections, got %d and %d", n-3, moved, rejected)
	}

	a, err := svc.GetAnalytics(b.ID)
	if err != nil || a.ColumnsOverWIP != 0 || a.ActiveCards != 3 || a.FlowHealthScore != 100 {
		t.Fatalf("unexpected analytics after concurrent moves: err=%v a=%+v", err, a)
	}
}
