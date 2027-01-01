package service

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupRetroTestService(t *testing.T) (*retroService, *testClock) {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	clock := &testClock{t: time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)}
	return newRetroServiceWithClock(repository.NewRetroRepository(sqliteDB), clock.Now), clock
}

// addCard writes a card a second after the previous one, so board order is deterministic
func addCard(t *testing.T, svc *retroService, clock *testClock, retroID, author, column, text string) *model.RetroCard {
	t.Helper()
	clock.Advance(time.Second)
	c, err := svc.AddCard(retroID, model.AddRetroCardRequest{Author: author, Column: column, Text: text})
	if err != nil {
		t.Fatalf("add card %q: %v", text, err)
	}
	return c
}

func mustAdvance(t *testing.T, svc *retroService, id string, want model.RetroPhase) {
	t.Helper()
	r, err := svc.AdvancePhase(id, model.AdvanceRetroRequest{})
	if err != nil || r.Phase != want {
		t.Fatalf("advance to %s = %+v, %v", want, r, err)
	}
}

func findCard(cards []model.RetroCard, id string) *model.RetroCard {
	for i := range cards {
		if cards[i].ID == id {
			return &cards[i]
		}
	}
	return nil
}

func TestRetro_FullFlow(t *testing.T) {
	svc, clock := setupRetroTestService(t)
	r, err := svc.CreateRetro(model.CreateRetroRequest{Name: "Sprint 1 retro", Facilitator: "fran", SprintID: "sprint_1"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if r.Format != model.RetroFormatWentWell || len(r.Columns) != 3 || r.VotesPerUser != 3 || r.Phase != model.RetroPhaseCollect {
		t.Fatalf("defaults = %+v", r)
	}
	if _, err := svc.AdvancePhase(r.ID, model.AdvanceRetroRequest{}); err == nil {
		t.Fatal("an empty retro should not leave collect")
	}

	// Collect: cards are written blind
	shipped := addCard(t, svc, clock, r.ID, "ann", "went_well", "Shipped the focus API")
	flaky := addCard(t, svc, clock, r.ID, "bob", "to_improve", "Flaky CI")
	slow := addCard(t, svc, clock, r.ID, "cat", "to_improve", "CI is slow")
	meetings := addCard(t, svc, clock, r.ID, "ann", "to_improve", "Too many meetings")
	if _, err := svc.AddCard(r.ID, model.AddRetroCardRequest{Author: "ann", Column: "lunch", Text: "x"}); err == nil {
		t.Fatal("expected an error for an unknown column")
	}
	if _, err := svc.AddCard(r.ID, model.AddRetroCardRequest{Author: "ann", Column: "went_well", Text: "  "}); err == nil {
		t.Fatal("expected an error for an empty card")
	}
	board, _ := svc.Board(r.ID, "ann")
	if c := findCard(board.Columns[1].Cards, flaky.ID); c == nil || !c.Hidden || c.Text != "" || c.Author != "" {
		t.Fatalf("someone else's card during collect = %+v", c)
	}
	if c := findCard(board.Columns[0].Cards, shipped.ID); c == nil || c.Hidden || c.Text == "" {
		t.Fatalf("own card during collect = %+v", c)
	}
	text := "Shipped the focus and retro APIs"
	if _, err := svc.EditCard(shipped.ID, model.EditRetroCardRequest{Editor: "bob", Text: &text}); !errors.Is(err, model.ErrRetroNotAuthor) {
		t.Fatalf("edit someone else's card err = %v", err)
	}
	if c, err := svc.EditCard(shipped.ID, model.EditRetroCardRequest{Editor: "ann", Text: &text}); err != nil || c.Text != text {
		t.Fatalf("edit own card = %+v, %v", c, err)
	}
	if _, err := svc.GroupCard(slow.ID, model.GroupRetroCardRequest{Into: flaky.ID}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("group during collect err = %v", err)
	}

	// Group: cards are face up, can move columns, and merge into themes
	mustAdvance(t, svc, r.ID, model.RetroPhaseGroup)
	if _, err := svc.AddCard(r.ID, model.AddRetroCardRequest{Author: "dan", Column: "went_well", Text: "late"}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("add card while grouping err = %v", err)
	}
	if _, err := svc.EditCard(shipped.ID, model.EditRetroCardRequest{Editor: "ann", Text: &text}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("reword while grouping err = %v", err)
	}
	if g, err := svc.GroupCard(slow.ID, model.GroupRetroCardRequest{Into: flaky.ID}); err != nil || g.GroupID != flaky.ID {
		t.Fatalf("group = %+v, %v", g, err)
	}
	if _, err := svc.GroupCard(flaky.ID, model.GroupRetroCardRequest{Into: slow.ID}); err == nil {
		t.Fatal("grouping a leader into its own member should be refused")
	}

	// Vote: totals are hidden, budgets are enforced
	mustAdvance(t, svc, r.ID, model.RetroPhaseVote)
	five := 5
	if _, err := svc.UpdateRetro(r.ID, model.UpdateRetroRequest{VotesPerUser: &five}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("change budget while voting err = %v", err)
	}
	if _, err := svc.Vote(slow.ID, "ann"); err == nil {
		t.Fatal("votes on a grouped card should be refused")
	}
	for _, id := range []string{flaky.ID, flaky.ID, meetings.ID} {
		if _, err := svc.Vote(id, "ann"); err != nil {
			t.Fatalf("vote: %v", err)
		}
	}
	if _, err := svc.Vote(shipped.ID, "ann"); !errors.Is(err, model.ErrRetroVoteBudget) {
		t.Fatalf("fourth vote err = %v", err)
	}
	board, _ = svc.Board(r.ID, "ann")
	fc := findCard(board.Columns[1].Cards, flaky.ID)
	if board.VotesRemaining != 0 || board.VotesVisible || fc.Votes != 0 || fc.MyVotes != 2 || len(fc.Children) != 1 {
		t.Fatalf("voting board: remaining=%d visible=%v card=%+v", board.VotesRemaining, board.VotesVisible, fc)
	}
	if _, err := svc.Vote(flaky.ID, "bob"); err != nil {
		t.Fatalf("bob vote: %v", err)
	}
	if b, err := svc.Unvote(meetings.ID, "ann"); err != nil || b.VotesRemaining != 1 {
		t.Fatalf("unvote = %+v, %v", b, err)
	}

	// Discuss: votes revealed, themes ranked, action items recorded
	mustAdvance(t, svc, r.ID, model.RetroPhaseDiscuss)
	board, _ = svc.Board(r.ID, "")
	top := board.Columns[1].Cards[0]
	if !board.VotesVisible || top.ID != flaky.ID || top.Votes != 3 {
		t.Fatalf("discuss board top = %+v", top)
	}
	late, err := svc.CreateAction(r.ID, model.CreateRetroActionRequest{CardID: flaky.ID, Title: "Quarantine flaky tests", Owner: "bob", DueDate: "2026-12-31"})
	if err != nil || !func() bool {
		items, _ := svc.ListActions(model.RetroActionFilter{RetroID: r.ID})
		return items[0].Overdue
	}() {
		t.Fatalf("overdue action = %+v, %v", late, err)
	}
	if _, err := svc.CreateAction(r.ID, model.CreateRetroActionRequest{Title: "Cap meetings at 4h/week", Owner: "fran", DueDate: "2027-01-15"}); err != nil {
		t.Fatalf("second action: %v", err)
	}
	if _, err := svc.CreateAction(r.ID, model.CreateRetroActionRequest{Title: "x", DueDate: "next week"}); err == nil {
		t.Fatal("expected an error for a bad due date")
	}

	sum, err := svc.Summary(r.ID)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if sum.TotalCards != 4 || sum.Themes != 3 || sum.TotalVotes != 3 || sum.Participants != 3 || sum.Voters != 2 ||
		sum.CardsPerColumn["to_improve"] != 3 || len(sum.ActionItems) != 2 {
		t.Fatalf("summary = %+v", sum)
	}
	if len(sum.TopTopics) != 1 || sum.TopTopics[0].CardID != flaky.ID || sum.TopTopics[0].Members != 2 {
		t.Fatalf("top topics = %+v", sum.TopTopics)
	}

	// Closed: read-only, except the follow-through on action items
	mustAdvance(t, svc, r.ID, model.RetroPhaseClosed)
	if _, err := svc.AdvancePhase(r.ID, model.AdvanceRetroRequest{}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("advance past closed err = %v", err)
	}
	if _, err := svc.CreateAction(r.ID, model.CreateRetroActionRequest{Title: "late idea"}); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("action after close err = %v", err)
	}
	done := model.RetroActionDone
	if a, err := svc.UpdateAction(late.ID, model.UpdateRetroActionRequest{Status: &done}); err != nil || a.CompletedAt == nil || a.Overdue {
		t.Fatalf("complete action = %+v, %v", a, err)
	}
	if err := svc.DeleteAction(late.ID); !errors.Is(err, model.ErrRetroWrongPhase) {
		t.Fatalf("delete action after close err = %v", err)
	}

	a, err := svc.GetAnalytics("ws_1")
	if err != nil {
		t.Fatalf("analytics: %v", err)
	}
	if a.TotalRetros != 1 || a.ClosedRetros != 1 || a.AvgCardsPerRetro != 4 || a.AvgParticipants != 3 {
		t.Fatalf("analytics retros = %+v", a)
	}
	if a.TotalActionItems != 2 || a.DoneActionItems != 1 || a.OpenActionItems != 1 || a.OverdueActionItems != 0 ||
		a.FollowThroughRate != 1 || a.TopActionOwners["fran"] != 1 {
		t.Fatalf("analytics actions = %+v", a)
	}

	if err := svc.DeleteRetro(r.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if items, _ := svc.ListActions(model.RetroActionFilter{RetroID: r.ID}); len(items) != 0 {
		t.Fatalf("action items should be deleted with their retro, got %d", len(items))
	}
}

func TestRetro_CarryOverAndAnonymous(t *testing.T) {
	svc, clock := setupRetroTestService(t)
	first, _ := svc.CreateRetro(model.CreateRetroRequest{Name: "Sprint 1", Facilitator: "fran"})
	addCard(t, svc, clock, first.ID, "ann", "to_improve", "Docs are stale")
	for _, p := range []model.RetroPhase{model.RetroPhaseGroup, model.RetroPhaseVote, model.RetroPhaseDiscuss} {
		mustAdvance(t, svc, first.ID, p)
	}
	if _, err := svc.CreateAction(first.ID, model.CreateRetroActionRequest{Title: "Refresh the README", Owner: "ann"}); err != nil {
		t.Fatalf("action: %v", err)
	}

	clock.Advance(14 * 24 * time.Hour)
	second, err := svc.CreateRetro(model.CreateRetroRequest{Name: "Sprint 2", Facilitator: "fran", Format: model.RetroFormatMadSadGlad, Anonymous: true})
	if err != nil {
		t.Fatalf("create second: %v", err)
	}
	card := addCard(t, svc, clock, second.ID, "ann", "sad", "Still on-call every weekend")
	mustAdvance(t, svc, second.ID, model.RetroPhaseGroup)

	board, err := svc.Board(second.ID, "bob")
	if err != nil {
		t.Fatalf("board: %v", err)
	}
	if len(board.CarriedOver) != 1 || board.CarriedOver[0].Title != "Refresh the README" {
		t.Fatalf("carried over = %+v", board.CarriedOver)
	}
	if c := findCard(board.Columns[1].Cards, card.ID); c == nil || c.Author != "" || c.Text == "" {
		t.Fatalf("anonymous card seen by someone else = %+v", c)
	}
	if mine, _ := svc.Board(second.ID, "ann"); findCard(mine.Columns[1].Cards, card.ID).Author != "ann" {
		t.Fatal("authors should still see their own name on anonymous cards")
	}
}

func TestRetro_ConcurrentVotesAndAdvance(t *testing.T) {
	svc, clock := setupRetroTestService(t)
	r, _ := svc.CreateRetro(model.CreateRetroRequest{Name: "Race retro", Facilitator: "fran", Format: model.RetroFormatStartStopContinue})
	card := addCard(t, svc, clock, r.ID, "ann", "start", "Pair programming")
	mustAdvance(t, svc, r.ID, model.RetroPhaseGroup)

	// Five facilitators looking at the group phase click "next" at once: the retro moves exactly one step
	var wg sync.WaitGroup
	var mu sync.Mutex
	advanced := 0
	for range 5 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.AdvancePhase(r.ID, model.AdvanceRetroRequest{From: model.RetroPhaseGroup}); err == nil {
				mu.Lock()
				advanced++
				mu.Unlock()
			} else if !errors.Is(err, model.ErrRetroWrongPhase) {
				t.Errorf("advance err = %v", err)
			}
		}()
	}
	wg.Wait()
	if got, _ := svc.GetRetro(r.ID); advanced != 1 || got.Phase != model.RetroPhaseVote {
		t.Fatalf("advanced %d times to %s, want once to vote", advanced, got.Phase)
	}

	// Ten rapid clicks by one voter with a budget of three: exactly three votes land
	accepted := 0
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.Vote(card.ID, "bob"); err == nil {
				mu.Lock()
				accepted++
				mu.Unlock()
			} else if !errors.Is(err, model.ErrRetroVoteBudget) {
				t.Errorf("vote err = %v", err)
			}
		}()
	}
	wg.Wait()
	board, _ := svc.Board(r.ID, "bob")
	if accepted != 3 || board.VotesUsed != 3 || board.VotesRemaining != 0 {
		t.Fatalf("accepted %d votes, board used %d", accepted, board.VotesUsed)
	}
}
