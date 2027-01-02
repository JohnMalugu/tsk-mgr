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

func setupHandoffTestService(t *testing.T) (*handoffService, *testClock) {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	clock := &testClock{t: time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)}
	return newHandoffServiceWithClock(repository.NewHandoffRepository(sqliteDB), clock.Now), clock
}

// sentHandoff drafts a handoff with no checklist and sends it
func sentHandoff(t *testing.T, svc *handoffService, task, from, to string, hours int) *model.Handoff {
	t.Helper()
	h, err := svc.CreateHandoff(model.CreateHandoffRequest{TaskID: task, FromUser: from, ToUser: to, ExpiresInHours: hours})
	if err != nil {
		t.Fatalf("create %s: %v", task, err)
	}
	if h, err = svc.Send(h.ID, model.HandoffActionRequest{Actor: from}); err != nil {
		t.Fatalf("send %s: %v", task, err)
	}
	return h
}

func TestHandoff_Lifecycle(t *testing.T) {
	svc, clock := setupHandoffTestService(t)

	if _, err := svc.CreateHandoff(model.CreateHandoffRequest{TaskID: "task_1", FromUser: "ann", ToUser: "ann"}); err == nil {
		t.Fatal("handing a task to yourself should be refused")
	}
	h, err := svc.CreateHandoff(model.CreateHandoffRequest{
		TaskID: "task_1", FromUser: "ann", ToUser: "bob", Reason: model.HandoffReasonVacation,
		ContextNote: "Away until the 20th", ExpiresInHours: 24, Checklist: []string{"Write handover notes", "Push the branch"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if h.Status != model.HandoffDraft || h.ChecklistTotal != 2 || h.ChecklistDone != 0 || !h.Checklist[0].Required {
		t.Fatalf("draft = %+v", h)
	}
	if _, err := svc.CreateHandoff(model.CreateHandoffRequest{TaskID: "task_1", FromUser: "ann", ToUser: "cat"}); !errors.Is(err, model.ErrHandoffOpenForTask) {
		t.Fatalf("second open handoff err = %v", err)
	}

	note := "Away until the 20th; staging creds are in the vault"
	if _, err := svc.UpdateDraft(h.ID, model.UpdateHandoffRequest{Actor: "bob", ContextNote: &note}); !errors.Is(err, model.ErrHandoffNotParty) {
		t.Fatalf("receiver editing the draft err = %v", err)
	}
	if u, err := svc.UpdateDraft(h.ID, model.UpdateHandoffRequest{Actor: "ann", ContextNote: &note}); err != nil || u.ContextNote != note {
		t.Fatalf("update = %+v, %v", u, err)
	}
	optional := false
	if h, err = svc.AddItem(h.ID, model.AddHandoffItemRequest{Actor: "ann", Text: "Record a demo", Required: &optional}); err != nil || h.ChecklistTotal != 3 {
		t.Fatalf("add item = %+v, %v", h, err)
	}

	if _, err := svc.Send(h.ID, model.HandoffActionRequest{Actor: "ann"}); !errors.Is(err, model.ErrHandoffChecklistIncomplete) {
		t.Fatalf("send with open items err = %v", err)
	}
	for _, it := range h.Checklist[:2] {
		if _, err := svc.SetItem(it.ID, model.SetHandoffItemRequest{Actor: "ann", Done: true}); err != nil {
			t.Fatalf("tick: %v", err)
		}
	}
	sent, err := svc.Send(h.ID, model.HandoffActionRequest{Actor: "ann"})
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if sent.Status != model.HandoffPending || sent.ChecklistDone != 2 || !sent.ExpiresAt.Equal(clock.Now().Add(24*time.Hour)) {
		t.Fatalf("sent = %+v", sent)
	}
	if _, err := svc.SetItem(h.Checklist[2].ID, model.SetHandoffItemRequest{Actor: "ann", Done: true}); !errors.Is(err, model.ErrHandoffWrongStatus) {
		t.Fatalf("tick after send err = %v", err)
	}

	if in, _ := svc.Inbox("", "bob"); len(in) != 1 || in[0].ID != h.ID {
		t.Fatalf("bob's inbox = %+v", in)
	}
	if out, _ := svc.Outbox("", "ann"); len(out) != 1 {
		t.Fatalf("ann's outbox = %+v", out)
	}

	if _, err := svc.Accept(h.ID, model.HandoffActionRequest{Actor: "ann"}); !errors.Is(err, model.ErrHandoffNotParty) {
		t.Fatalf("sender accepting err = %v", err)
	}
	if _, err := svc.Decline(h.ID, model.HandoffActionRequest{Actor: "bob"}); err == nil {
		t.Fatal("declining without a note should be refused")
	}
	clock.Advance(2 * time.Hour)
	acc, err := svc.Accept(h.ID, model.HandoffActionRequest{Actor: "bob", Note: "Got it"})
	if err != nil || acc.Status != model.HandoffAccepted || acc.RespondedAt == nil || acc.ResponseNote != "Got it" {
		t.Fatalf("accept = %+v, %v", acc, err)
	}
	if _, err := svc.Cancel(h.ID, model.HandoffActionRequest{Actor: "ann"}); !errors.Is(err, model.ErrHandoffWrongStatus) {
		t.Fatalf("cancel after accept err = %v", err)
	}
	if in, _ := svc.Inbox("", "bob"); len(in) != 0 {
		t.Fatalf("inbox after accepting = %+v", in)
	}

	// The task is free for a new handoff once the last one is settled
	next := sentHandoff(t, svc, "task_1", "bob", "cat", 24)
	if d, err := svc.Decline(next.ID, model.HandoffActionRequest{Actor: "cat", Note: "At capacity this sprint"}); err != nil || d.Status != model.HandoffDeclined {
		t.Fatalf("decline = %+v, %v", d, err)
	}

	a, err := svc.GetAnalytics("")
	if err != nil {
		t.Fatalf("analytics: %v", err)
	}
	if a.Total != 2 || a.ByStatus["accepted"] != 1 || a.ByStatus["declined"] != 1 || a.AcceptanceRate != 0.5 {
		t.Fatalf("analytics = %+v", a)
	}
	if a.AvgResponseMinutes != 60 || a.ByReason["vacation"] != 1 || a.ByReason["reassignment"] != 1 || a.TopReceivers["bob"] != 1 {
		t.Fatalf("analytics detail = %+v", a)
	}
}

func TestHandoff_ExpiryCancelAndDelete(t *testing.T) {
	svc, clock := setupHandoffTestService(t)

	lazy := sentHandoff(t, svc, "task_2", "ann", "bob", 1)
	swept := sentHandoff(t, svc, "task_3", "ann", "cat", 2)
	sentHandoff(t, svc, "task_4", "ann", "cat", 5)
	clock.Advance(61 * time.Minute)

	if h, err := svc.GetHandoff(lazy.ID); err != nil || h.Status != model.HandoffExpired {
		t.Fatalf("read after the deadline = %+v, %v", h, err)
	}
	if _, err := svc.Accept(lazy.ID, model.HandoffActionRequest{Actor: "bob"}); !errors.Is(err, model.ErrHandoffWrongStatus) {
		t.Fatalf("accept after expiry err = %v", err)
	}

	clock.Advance(2 * time.Hour)
	if a, _ := svc.GetAnalytics(""); a.PendingOverdue != 1 {
		t.Fatalf("overdue before the sweep = %d", a.PendingOverdue)
	}
	if n, err := svc.ExpireDue(); err != nil || n != 1 {
		t.Fatalf("sweep expired %d, %v; want 1", n, err)
	}
	if h, _ := svc.GetHandoff(swept.ID); h.Status != model.HandoffExpired {
		t.Fatalf("swept handoff = %s", h.Status)
	}
	if in, _ := svc.Inbox("", "cat"); len(in) != 1 || in[0].TaskID != "task_4" {
		t.Fatalf("cat's inbox = %+v", in)
	}

	draft, _ := svc.CreateHandoff(model.CreateHandoffRequest{TaskID: "task_5", FromUser: "ann", ToUser: "bob"})
	if _, err := svc.Cancel(draft.ID, model.HandoffActionRequest{Actor: "bob"}); !errors.Is(err, model.ErrHandoffNotParty) {
		t.Fatalf("receiver cancelling err = %v", err)
	}
	if c, err := svc.Cancel(draft.ID, model.HandoffActionRequest{Actor: "ann", Note: "Finishing it myself"}); err != nil || c.Status != model.HandoffCancelled {
		t.Fatalf("cancel = %+v, %v", c, err)
	}
	if err := svc.DeleteDraft(draft.ID, "ann"); !errors.Is(err, model.ErrHandoffWrongStatus) {
		t.Fatalf("delete a cancelled handoff err = %v", err)
	}
	scrap, _ := svc.CreateHandoff(model.CreateHandoffRequest{TaskID: "task_6", FromUser: "ann", ToUser: "bob", Checklist: []string{"x"}})
	if err := svc.DeleteDraft(scrap.ID, "ann"); err != nil {
		t.Fatalf("delete draft: %v", err)
	}
	if _, err := svc.GetHandoff(scrap.ID); err == nil {
		t.Fatal("a deleted draft should be gone")
	}

	a, _ := svc.GetAnalytics("")
	if a.ByStatus["expired"] != 2 || a.ByStatus["pending"] != 1 || a.ByStatus["cancelled"] != 1 || a.AcceptanceRate != 0 {
		t.Fatalf("analytics = %+v", a)
	}
}

func TestHandoff_ConcurrentAcceptAndCancel(t *testing.T) {
	svc, _ := setupHandoffTestService(t)
	h := sentHandoff(t, svc, "task_7", "ann", "bob", 24)

	// The receiver accepts while the sender cancels, five times each: exactly one wins
	var wg sync.WaitGroup
	var mu sync.Mutex
	wins := 0
	for i := range 10 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var err error
			if i%2 == 0 {
				_, err = svc.Accept(h.ID, model.HandoffActionRequest{Actor: "bob"})
			} else {
				_, err = svc.Cancel(h.ID, model.HandoffActionRequest{Actor: "ann"})
			}
			switch {
			case err == nil:
				mu.Lock()
				wins++
				mu.Unlock()
			case !errors.Is(err, model.ErrHandoffWrongStatus):
				t.Errorf("unexpected err = %v", err)
			}
		}(i)
	}
	wg.Wait()
	if wins != 1 {
		t.Fatalf("%d requests won, want exactly 1", wins)
	}
	if got, _ := svc.GetHandoff(h.ID); got.Status != model.HandoffAccepted && got.Status != model.HandoffCancelled {
		t.Fatalf("final status = %s", got.Status)
	}
}
