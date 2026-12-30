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

func setupEstimationTestService(t *testing.T) EstimationService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return NewEstimationService(repository.NewEstimationRepository(sqliteDB))
}

func mustEstimationSession(t *testing.T, svc EstimationService, scale model.EstimationScale) *model.EstimationSession {
	t.Helper()
	sess, err := svc.CreateSession(model.CreateEstimationSessionRequest{Name: "Sprint 42 refinement", Facilitator: "fran", Scale: scale})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	return sess
}

func mustVote(t *testing.T, svc EstimationService, roundID, voter, value string) {
	t.Helper()
	if _, err := svc.CastVote(roundID, model.CastEstimationVoteRequest{Voter: voter, Value: value}); err != nil {
		t.Fatalf("vote %s=%s: %v", voter, value, err)
	}
}

func TestEstimation_ScaleCardsAndStats(t *testing.T) {
	if got, err := model.EstimationScaleTShirt.NormalizeCard(" m "); err != nil || got != "M" {
		t.Fatalf("tshirt normalize = %q, %v; want M", got, err)
	}
	if got, _ := model.EstimationScaleFibonacci.NormalizeCard("☕"); got != model.EstimationCardCoffee {
		t.Fatalf("coffee normalize = %q", got)
	}
	if _, err := model.EstimationScaleFibonacci.NormalizeCard("7"); err == nil {
		t.Fatal("7 is not a Fibonacci card, expected an error")
	}

	votes := []model.EstimationVote{
		{Voter: "a", Value: "3"}, {Voter: "b", Value: "5"}, {Voter: "c", Value: "5"}, {Voter: "d", Value: "13"}, {Voter: "e", Value: "?"},
	}
	st := model.ComputeEstimationStats(model.EstimationScaleFibonacci, votes)
	if st.VoteCount != 5 || st.NumericVotes != 4 || st.Abstentions != 1 {
		t.Fatalf("counts = %d/%d/%d", st.VoteCount, st.NumericVotes, st.Abstentions)
	}
	if *st.Median != 5 || *st.Mean != 6.5 || *st.Min != 3 || *st.Max != 13 {
		t.Fatalf("median/mean/min/max = %v/%v/%v/%v", *st.Median, *st.Mean, *st.Min, *st.Max)
	}
	if st.Consensus || st.SuggestedValue != "5" {
		t.Fatalf("consensus=%v suggested=%q", st.Consensus, st.SuggestedValue)
	}
	if len(st.Outliers) != 1 || st.Outliers[0] != "d" {
		t.Fatalf("outliers = %v, want [d]", st.Outliers)
	}

	// A median exactly between two cards rounds up to the larger, safer estimate
	tie := model.ComputeEstimationStats(model.EstimationScaleFibonacci, []model.EstimationVote{{Value: "3"}, {Value: "5"}})
	if tie.SuggestedValue != "5" {
		t.Fatalf("tie suggested = %q, want 5", tie.SuggestedValue)
	}
	none := model.ComputeEstimationStats(model.EstimationScaleFibonacci, []model.EstimationVote{{Value: "?"}})
	if none.SuggestedValue != "" || none.Median != nil {
		t.Fatalf("all abstentions should have no suggestion, got %+v", none)
	}
}

func TestEstimation_VoteRevealAccept(t *testing.T) {
	svc := setupEstimationTestService(t)
	sess := mustEstimationSession(t, svc, "")
	if sess.Scale != model.EstimationScaleFibonacci || len(sess.Cards) == 0 {
		t.Fatalf("default scale = %q cards=%v", sess.Scale, sess.Cards)
	}

	rd, err := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_1"})
	if err != nil {
		t.Fatalf("start round: %v", err)
	}
	if _, err := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_2"}); !errors.Is(err, model.ErrEstimationRoundInProgress) {
		t.Fatalf("second voting round err = %v, want ErrEstimationRoundInProgress", err)
	}

	mustVote(t, svc, rd.ID, "alice", "5")
	mustVote(t, svc, rd.ID, "bob", "8")
	mustVote(t, svc, rd.ID, "bob", "5") // changing a vote replaces it
	if _, err := svc.CastVote(rd.ID, model.CastEstimationVoteRequest{Voter: "carol", Value: "6"}); err == nil {
		t.Fatal("expected an error for a card that is not on the scale")
	}

	view, err := svc.GetRound(rd.ID)
	if err != nil {
		t.Fatalf("get round: %v", err)
	}
	if len(view.Votes) != 2 || len(view.Voters) != 2 || view.Stats != nil {
		t.Fatalf("voting view = %+v", view)
	}
	for _, v := range view.Votes {
		if !v.Hidden || v.Value != "" || v.Points != nil {
			t.Fatalf("card leaked before reveal: %+v", v)
		}
	}

	revealed, err := svc.RevealRound(rd.ID)
	if err != nil {
		t.Fatalf("reveal: %v", err)
	}
	if !revealed.Round.Consensus || revealed.Stats.SuggestedValue != "5" || revealed.Votes[0].Value != "5" {
		t.Fatalf("revealed = %+v stats=%+v", revealed.Round, revealed.Stats)
	}
	if _, err := svc.CastVote(rd.ID, model.CastEstimationVoteRequest{Voter: "dave", Value: "3"}); !errors.Is(err, model.ErrEstimationRoundNotVoting) {
		t.Fatalf("vote after reveal err = %v", err)
	}
	if _, err := svc.RevealRound(rd.ID); !errors.Is(err, model.ErrEstimationRoundNotVoting) {
		t.Fatalf("double reveal err = %v", err)
	}

	acc, err := svc.AcceptRound(rd.ID, model.AcceptEstimationRequest{})
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	if acc.Status != model.EstimationRoundAccepted || acc.FinalEstimate != "5" || *acc.FinalPoints != 5 {
		t.Fatalf("accepted = %+v", acc)
	}

	sum, err := svc.GetSessionSummary(sess.ID)
	if err != nil {
		t.Fatalf("summary: %v", err)
	}
	if sum.TasksEstimated != 1 || sum.TotalPoints != 5 || sum.ConsensusRate != 1 || len(sum.Estimates) != 1 {
		t.Fatalf("summary = %+v", sum)
	}
}

func TestEstimation_RevoteSkipAndClose(t *testing.T) {
	svc := setupEstimationTestService(t)
	sess := mustEstimationSession(t, svc, model.EstimationScaleFibonacci)

	first, _ := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_2"})
	if _, err := svc.RevealRound(first.ID); !errors.Is(err, model.ErrEstimationNoVotes) {
		t.Fatalf("reveal with no votes err = %v", err)
	}
	mustVote(t, svc, first.ID, "alice", "2")
	mustVote(t, svc, first.ID, "bob", "13")
	if _, err := svc.AcceptRound(first.ID, model.AcceptEstimationRequest{}); !errors.Is(err, model.ErrEstimationRoundNotRevealed) {
		t.Fatalf("accept before reveal err = %v", err)
	}
	view, err := svc.RevealRound(first.ID)
	if err != nil {
		t.Fatalf("reveal: %v", err)
	}
	if view.Round.Consensus || view.Stats.SuggestedValue != "8" || len(view.Stats.Outliers) != 1 || view.Stats.Outliers[0] != "alice" {
		t.Fatalf("split vote stats = %+v", view.Stats)
	}

	second, err := svc.RevoteRound(first.ID)
	if err != nil {
		t.Fatalf("revote: %v", err)
	}
	if second.RoundNumber != 2 || second.TaskID != "task_2" || second.Status != model.EstimationRoundVoting {
		t.Fatalf("revote round = %+v", second)
	}
	if _, err := svc.AcceptRound(first.ID, model.AcceptEstimationRequest{}); !errors.Is(err, model.ErrEstimationRoundNotRevealed) {
		t.Fatalf("accept on re-voted round err = %v", err)
	}
	mustVote(t, svc, second.ID, "alice", "8")
	mustVote(t, svc, second.ID, "bob", "13")
	if _, err := svc.RevealRound(second.ID); err != nil {
		t.Fatalf("reveal second: %v", err)
	}
	if _, err := svc.AcceptRound(second.ID, model.AcceptEstimationRequest{Value: "coffee"}); err == nil {
		t.Fatal("an abstention card must not be accepted as an estimate")
	}
	if acc, err := svc.AcceptRound(second.ID, model.AcceptEstimationRequest{Value: "13"}); err != nil || acc.FinalEstimate != "13" {
		t.Fatalf("accept override = %+v, %v", acc, err)
	}

	hist, err := svc.TaskEstimateHistory("ws_1", "task_2")
	if err != nil || len(hist) != 2 || hist[0].Status != model.EstimationRoundRevoted {
		t.Fatalf("history = %+v, %v", hist, err)
	}

	// Only abstentions: nothing to suggest, so accept needs an explicit value
	third, _ := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_3"})
	mustVote(t, svc, third.ID, "alice", "?")
	if _, err := svc.RevealRound(third.ID); err != nil {
		t.Fatalf("reveal third: %v", err)
	}
	if _, err := svc.AcceptRound(third.ID, model.AcceptEstimationRequest{}); err == nil {
		t.Fatal("expected an error accepting a round with only abstentions")
	}
	if sk, err := svc.SkipRound(third.ID); err != nil || sk.Status != model.EstimationRoundSkipped {
		t.Fatalf("skip = %+v, %v", sk, err)
	}

	open, _ := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_4"})
	closed, err := svc.CloseSession(sess.ID)
	if err != nil || closed.Status != model.EstimationSessionClosed || closed.ClosedAt == nil {
		t.Fatalf("close = %+v, %v", closed, err)
	}
	if v, _ := svc.GetRound(open.ID); v.Round.Status != model.EstimationRoundSkipped {
		t.Fatalf("voting round after close = %s, want skipped", v.Round.Status)
	}
	if _, err := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: "task_5"}); !errors.Is(err, model.ErrEstimationSessionClosed) {
		t.Fatalf("start after close err = %v", err)
	}

	sum, _ := svc.GetSessionSummary(sess.ID)
	if sum.TotalRounds != 4 || sum.TasksEstimated != 1 || sum.TasksSkipped != 2 || sum.TotalPoints != 13 {
		t.Fatalf("summary = %+v", sum)
	}

	a, err := svc.GetAnalytics("ws_1")
	if err != nil {
		t.Fatalf("analytics: %v", err)
	}
	if a.TotalSessions != 1 || a.OpenSessions != 0 || a.TotalRounds != 4 || a.AcceptedRounds != 1 || a.SkippedRounds != 2 {
		t.Fatalf("analytics counts = %+v", a)
	}
	if a.TotalVotes != 5 || a.DistinctVoters != 2 || a.TasksEstimated != 1 || a.TotalPoints != 13 || a.ScaleBreakdown["fibonacci"] != 1 {
		t.Fatalf("analytics totals = %+v", a)
	}
	// None of the three revealed rounds agreed: two were split and one had only abstentions
	if a.ConsensusRate != 0 {
		t.Fatalf("consensus rate = %v, want 0", a.ConsensusRate)
	}

	if err := svc.DeleteSession(sess.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.GetRound(first.ID); err == nil {
		t.Fatal("rounds should be deleted with their session")
	}
}

func TestEstimation_ConcurrentVotesAndStarts(t *testing.T) {
	svc := setupEstimationTestService(t)
	sess := mustEstimationSession(t, svc, model.EstimationScaleFibonacci)

	// Ten facilitators race to start a round: exactly one wins
	var wg sync.WaitGroup
	var mu sync.Mutex
	started := []*model.EstimationRound{}
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			rd, err := svc.StartRound(sess.ID, model.StartEstimationRoundRequest{TaskID: fmt.Sprintf("task_%d", i)})
			if err == nil {
				mu.Lock()
				started = append(started, rd)
				mu.Unlock()
			} else if !errors.Is(err, model.ErrEstimationRoundInProgress) {
				t.Errorf("start err = %v", err)
			}
		}(i)
	}
	wg.Wait()
	if len(started) != 1 {
		t.Fatalf("started %d rounds, want 1", len(started))
	}
	rd := started[0]
	mustVote(t, svc, rd.ID, "facilitator", "3")

	// Twenty voters race the reveal: every accepted vote is in the revealed set, every late one is refused
	accepted := 1
	for i := range 20 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, err := svc.CastVote(rd.ID, model.CastEstimationVoteRequest{Voter: fmt.Sprintf("voter_%d", i), Value: "5"})
			switch {
			case err == nil:
				mu.Lock()
				accepted++
				mu.Unlock()
			case !errors.Is(err, model.ErrEstimationRoundNotVoting):
				t.Errorf("vote err = %v", err)
			}
		}(i)
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		if _, err := svc.RevealRound(rd.ID); err != nil {
			t.Errorf("reveal: %v", err)
		}
	}()
	wg.Wait()

	view, err := svc.GetRound(rd.ID)
	if err != nil {
		t.Fatalf("get round: %v", err)
	}
	if view.Round.Status != model.EstimationRoundRevealed || len(view.Votes) != accepted || view.Stats.VoteCount != accepted {
		t.Fatalf("revealed %d votes (status %s), %d were accepted", len(view.Votes), view.Round.Status, accepted)
	}
}
