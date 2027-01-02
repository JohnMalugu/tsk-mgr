package service

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// HandoffService defines business logic for handing tasks from one person to another
type HandoffService interface {
	CreateHandoff(req model.CreateHandoffRequest) (*model.Handoff, error)
	GetHandoff(id string) (*model.Handoff, error)
	ListHandoffs(filter model.HandoffFilter) ([]model.Handoff, int, error)
	UpdateDraft(id string, req model.UpdateHandoffRequest) (*model.Handoff, error)
	DeleteDraft(id, actor string) error

	AddItem(handoffID string, req model.AddHandoffItemRequest) (*model.Handoff, error)
	SetItem(itemID string, req model.SetHandoffItemRequest) (*model.Handoff, error)
	DeleteItem(itemID, actor string) (*model.Handoff, error)

	Send(id string, req model.HandoffActionRequest) (*model.Handoff, error)
	Cancel(id string, req model.HandoffActionRequest) (*model.Handoff, error)
	Accept(id string, req model.HandoffActionRequest) (*model.Handoff, error)
	Decline(id string, req model.HandoffActionRequest) (*model.Handoff, error)
	ExpireDue() (int, error)

	Inbox(workspaceID, user string) ([]model.Handoff, error)
	Outbox(workspaceID, user string) ([]model.Handoff, error)
	GetAnalytics(workspaceID string) (*model.HandoffAnalytics, error)
}

type handoffService struct {
	repo repository.HandoffRepository
	now  func() time.Time
	// mu serializes checklist edits with sending, so a required item cannot be unticked mid-send
	mu sync.Mutex
}

// NewHandoffService creates a new HandoffService
func NewHandoffService(repo repository.HandoffRepository) HandoffService {
	return newHandoffServiceWithClock(repo, time.Now)
}

// newHandoffServiceWithClock lets tests drive time, which expiry depends on
func newHandoffServiceWithClock(repo repository.HandoffRepository, now func() time.Time) *handoffService {
	return &handoffService{repo: repo, now: now}
}

func (s *handoffService) CreateHandoff(req model.CreateHandoffRequest) (*model.Handoff, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	reason := req.Reason
	if reason == "" {
		reason = model.HandoffReasonReassignment
	}
	hours := req.ExpiresInHours
	if hours == 0 {
		hours = model.DefaultHandoffExpiryHours
	}
	now := s.now().UTC()
	h := &model.Handoff{
		ID:             "hand_" + uuid.New().String(),
		WorkspaceID:    ws,
		TaskID:         strings.TrimSpace(req.TaskID),
		FromUser:       strings.TrimSpace(req.FromUser),
		ToUser:         strings.TrimSpace(req.ToUser),
		Reason:         reason,
		ContextNote:    strings.TrimSpace(req.ContextNote),
		Status:         model.HandoffDraft,
		ExpiresInHours: hours,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	for i, text := range req.Checklist {
		h.Checklist = append(h.Checklist, model.HandoffCheckItem{
			ID: "hci_" + uuid.New().String(), HandoffID: h.ID, Text: strings.TrimSpace(text),
			Required: true, Position: i + 1, CreatedAt: now,
		})
	}
	if err := s.repo.CreateHandoff(h); err != nil {
		return nil, err
	}
	return s.GetHandoff(h.ID)
}

// expireIfDue marks a pending handoff expired once its deadline passes, without waiting for a sweep
func (s *handoffService) expireIfDue(h *model.Handoff) error {
	now := s.now().UTC()
	if h.Status != model.HandoffPending || h.ExpiresAt == nil || now.Before(*h.ExpiresAt) {
		return nil
	}
	h.Status = model.HandoffExpired
	h.UpdatedAt = now
	if _, err := s.repo.TransitionHandoff(h, model.HandoffPending); err != nil {
		return err
	}
	return nil
}

// attachChecklists loads the checklist of each handoff and fills in its progress counts
func (s *handoffService) attachChecklists(items []model.Handoff) error {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	lists, err := s.repo.ListItems(ids)
	if err != nil {
		return err
	}
	for i := range items {
		h := &items[i]
		h.Checklist = lists[h.ID]
		if h.Checklist == nil {
			h.Checklist = []model.HandoffCheckItem{}
		}
		h.ChecklistTotal, h.ChecklistDone = len(h.Checklist), 0
		for _, it := range h.Checklist {
			if it.Done {
				h.ChecklistDone++
			}
		}
	}
	return nil
}

func (s *handoffService) GetHandoff(id string) (*model.Handoff, error) {
	h, err := s.repo.GetHandoffByID(id)
	if err != nil {
		return nil, err
	}
	if err := s.expireIfDue(h); err != nil {
		return nil, err
	}
	one := []model.Handoff{*h}
	if err := s.attachChecklists(one); err != nil {
		return nil, err
	}
	return &one[0], nil
}

func (s *handoffService) ListHandoffs(filter model.HandoffFilter) ([]model.Handoff, int, error) {
	items, total, err := s.repo.ListHandoffs(filter)
	if err != nil {
		return nil, 0, err
	}
	for i := range items {
		if err := s.expireIfDue(&items[i]); err != nil {
			return nil, 0, err
		}
	}
	if err := s.attachChecklists(items); err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// senderDraft loads a handoff that the actor sent and that is still a draft
func (s *handoffService) senderDraft(id, actor string) (*model.Handoff, error) {
	h, err := s.repo.GetHandoffByID(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(actor) != h.FromUser {
		return nil, model.ErrHandoffNotParty
	}
	if h.Status != model.HandoffDraft {
		return nil, model.ErrHandoffWrongStatus
	}
	return h, nil
}

// UpdateDraft lets the sender change the receiver, reason, context, or expiry before sending
func (s *handoffService) UpdateDraft(id string, req model.UpdateHandoffRequest) (*model.Handoff, error) {
	h, err := s.senderDraft(id, req.Actor)
	if err != nil {
		return nil, err
	}
	if req.ToUser != nil {
		to := strings.TrimSpace(*req.ToUser)
		if to == "" {
			return nil, errors.New("to_user cannot be empty")
		}
		if to == h.FromUser {
			return nil, errors.New("cannot hand a task off to yourself")
		}
		h.ToUser = to
	}
	if req.Reason != nil {
		if !req.Reason.IsValid() {
			return nil, errors.New("invalid reason")
		}
		h.Reason = *req.Reason
	}
	if req.ContextNote != nil {
		h.ContextNote = strings.TrimSpace(*req.ContextNote)
	}
	if req.ExpiresInHours != nil {
		if *req.ExpiresInHours < 1 || *req.ExpiresInHours > model.MaxHandoffExpiryHours {
			return nil, errors.New("expires_in_hours must be between 1 and 336")
		}
		h.ExpiresInHours = *req.ExpiresInHours
	}
	h.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateDraft(h); err != nil {
		return nil, err
	}
	return s.GetHandoff(id)
}

// DeleteDraft throws away a handoff the sender has not sent; sent handoffs are cancelled instead,
// which keeps their history
func (s *handoffService) DeleteDraft(id, actor string) error {
	if _, err := s.senderDraft(id, actor); err != nil {
		return err
	}
	return s.repo.DeleteHandoff(id)
}

// AddItem appends a checklist item to a draft; items are required unless marked otherwise
func (s *handoffService) AddItem(handoffID string, req model.AddHandoffItemRequest) (*model.Handoff, error) {
	text := strings.TrimSpace(req.Text)
	if text == "" {
		return nil, errors.New("text is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.senderDraft(handoffID, req.Actor); err != nil {
		return nil, err
	}
	required := true
	if req.Required != nil {
		required = *req.Required
	}
	it := &model.HandoffCheckItem{
		ID: "hci_" + uuid.New().String(), HandoffID: handoffID, Text: text, Required: required, CreatedAt: s.now().UTC(),
	}
	if err := s.repo.AddItem(it); err != nil {
		return nil, err
	}
	return s.GetHandoff(handoffID)
}

// senderItem loads a checklist item on a draft the actor is sending
func (s *handoffService) senderItem(itemID, actor string) (*model.HandoffCheckItem, error) {
	it, err := s.repo.GetItem(itemID)
	if err != nil {
		return nil, err
	}
	if _, err := s.senderDraft(it.HandoffID, actor); err != nil {
		return nil, err
	}
	return it, nil
}

// SetItem ticks or unticks a checklist item
func (s *handoffService) SetItem(itemID string, req model.SetHandoffItemRequest) (*model.Handoff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, err := s.senderItem(itemID, req.Actor)
	if err != nil {
		return nil, err
	}
	it.Done = req.Done
	it.DoneAt = nil
	if req.Done {
		now := s.now().UTC()
		it.DoneAt = &now
	}
	if err := s.repo.SetItemDone(it); err != nil {
		return nil, err
	}
	return s.GetHandoff(it.HandoffID)
}

// DeleteItem removes a checklist item from a draft
func (s *handoffService) DeleteItem(itemID, actor string) (*model.Handoff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	it, err := s.senderItem(itemID, actor)
	if err != nil {
		return nil, err
	}
	if err := s.repo.DeleteItem(itemID); err != nil {
		return nil, err
	}
	return s.GetHandoff(it.HandoffID)
}

// transition applies change to a handoff read in status from and saves it only if it is still there
func (s *handoffService) transition(h *model.Handoff, change func(h *model.Handoff, now time.Time)) (*model.Handoff, error) {
	from := h.Status
	now := s.now().UTC()
	change(h, now)
	h.UpdatedAt = now
	ok, err := s.repo.TransitionHandoff(h, from)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrHandoffWrongStatus
	}
	return s.GetHandoff(h.ID)
}

// Send hands the draft to the receiver once every required checklist item is done; the receiver then
// has ExpiresInHours to answer
func (s *handoffService) Send(id string, req model.HandoffActionRequest) (*model.Handoff, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	h, err := s.senderDraft(id, req.Actor)
	if err != nil {
		return nil, err
	}
	items, err := s.repo.ListItems([]string{id})
	if err != nil {
		return nil, err
	}
	for _, it := range items[id] {
		if it.Required && !it.Done {
			return nil, model.ErrHandoffChecklistIncomplete
		}
	}
	return s.transition(h, func(h *model.Handoff, now time.Time) {
		expires := now.Add(time.Duration(h.ExpiresInHours) * time.Hour)
		h.Status = model.HandoffPending
		h.SentAt, h.ExpiresAt = &now, &expires
		if note := strings.TrimSpace(req.Note); note != "" {
			h.ContextNote = strings.TrimSpace(h.ContextNote + "\n" + note)
		}
	})
}

// Cancel withdraws a draft or a pending handoff; only the sender can cancel
func (s *handoffService) Cancel(id string, req model.HandoffActionRequest) (*model.Handoff, error) {
	h, err := s.GetHandoff(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Actor) != h.FromUser {
		return nil, model.ErrHandoffNotParty
	}
	if !h.Status.IsOpen() {
		return nil, model.ErrHandoffWrongStatus
	}
	return s.transition(h, func(h *model.Handoff, now time.Time) {
		h.Status = model.HandoffCancelled
		h.ResponseNote = strings.TrimSpace(req.Note)
	})
}

// respond records the receiver's answer to a pending handoff. An expired handoff can no longer be
// answered: GetHandoff expires it first if its deadline has passed.
func (s *handoffService) respond(id string, req model.HandoffActionRequest, status model.HandoffStatus) (*model.Handoff, error) {
	h, err := s.GetHandoff(id)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Actor) != h.ToUser {
		return nil, model.ErrHandoffNotParty
	}
	if h.Status != model.HandoffPending {
		return nil, model.ErrHandoffWrongStatus
	}
	return s.transition(h, func(h *model.Handoff, now time.Time) {
		h.Status = status
		h.RespondedAt = &now
		h.ResponseNote = strings.TrimSpace(req.Note)
	})
}

// Accept takes ownership of the task; only the receiver can accept
func (s *handoffService) Accept(id string, req model.HandoffActionRequest) (*model.Handoff, error) {
	return s.respond(id, req, model.HandoffAccepted)
}

// Decline turns the handoff down, ideally saying why in the note; the task stays with the sender,
// who can then hand it to someone else
func (s *handoffService) Decline(id string, req model.HandoffActionRequest) (*model.Handoff, error) {
	if strings.TrimSpace(req.Note) == "" {
		return nil, errors.New("a note is required when declining, so the sender knows why")
	}
	return s.respond(id, req, model.HandoffDeclined)
}

// ExpireDue expires every pending handoff past its deadline; meant for a periodic job
func (s *handoffService) ExpireDue() (int, error) {
	now := s.now().UTC()
	return s.repo.ExpireDue(now.Unix(), now)
}

// listStatuses gathers a user's handoffs in the given statuses, dropping any that expire on read
func (s *handoffService) listStatuses(base model.HandoffFilter, statuses ...model.HandoffStatus) ([]model.Handoff, error) {
	out := []model.Handoff{}
	for _, st := range statuses {
		f := base
		f.Status, f.Limit = string(st), 500
		items, _, err := s.ListHandoffs(f)
		if err != nil {
			return nil, err
		}
		for _, h := range items {
			if h.Status.IsOpen() {
				out = append(out, h)
			}
		}
	}
	return out, nil
}

// Inbox lists handoffs waiting for the user's answer, the soonest to expire first
func (s *handoffService) Inbox(workspaceID, user string) ([]model.Handoff, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, errors.New("user is required")
	}
	items, err := s.listStatuses(model.HandoffFilter{WorkspaceID: handoffWorkspace(workspaceID), ToUser: user}, model.HandoffPending)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].ExpiresAt.Before(*items[j].ExpiresAt) })
	return items, nil
}

// Outbox lists the user's open handoffs: drafts still being prepared, then those awaiting an answer
func (s *handoffService) Outbox(workspaceID, user string) ([]model.Handoff, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		return nil, errors.New("user is required")
	}
	return s.listStatuses(model.HandoffFilter{WorkspaceID: handoffWorkspace(workspaceID), FromUser: user},
		model.HandoffDraft, model.HandoffPending)
}

func handoffWorkspace(ws string) string {
	if ws == "" {
		return "ws_1"
	}
	return ws
}

func (s *handoffService) GetAnalytics(workspaceID string) (*model.HandoffAnalytics, error) {
	now := s.now().UTC()
	a, err := s.repo.GetHandoffAnalytics(handoffWorkspace(workspaceID), now.Unix())
	if err != nil {
		return nil, err
	}
	a.EvaluatedAt = now
	return a, nil
}
