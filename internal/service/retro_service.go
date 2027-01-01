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

// RetroService defines business logic for retrospectives: cards, grouping, voting, and action items
type RetroService interface {
	CreateRetro(req model.CreateRetroRequest) (*model.Retro, error)
	GetRetro(id string) (*model.Retro, error)
	ListRetros(filter model.RetroFilter) ([]model.Retro, int, error)
	UpdateRetro(id string, req model.UpdateRetroRequest) (*model.Retro, error)
	DeleteRetro(id string) error

	AdvancePhase(id string, req model.AdvanceRetroRequest) (*model.Retro, error)

	AddCard(retroID string, req model.AddRetroCardRequest) (*model.RetroCard, error)
	EditCard(cardID string, req model.EditRetroCardRequest) (*model.RetroCard, error)
	DeleteCard(cardID, editor string) error
	GroupCard(cardID string, req model.GroupRetroCardRequest) (*model.RetroCard, error)

	Vote(cardID, voter string) (*model.RetroBoard, error)
	Unvote(cardID, voter string) (*model.RetroBoard, error)
	Board(retroID, viewer string) (*model.RetroBoard, error)

	CreateAction(retroID string, req model.CreateRetroActionRequest) (*model.RetroActionItem, error)
	ListActions(filter model.RetroActionFilter) ([]model.RetroActionItem, error)
	UpdateAction(id string, req model.UpdateRetroActionRequest) (*model.RetroActionItem, error)
	DeleteAction(id string) error

	Summary(retroID string) (*model.RetroSummary, error)
	GetAnalytics(workspaceID string) (*model.RetroAnalytics, error)
}

// retroTopTopics is how many voted themes a summary lists
const retroTopTopics = 5

func validRetroDueDate(d string) error {
	if d == "" {
		return nil
	}
	if _, err := time.Parse("2006-01-02", d); err != nil {
		return errors.New("due_date must be YYYY-MM-DD")
	}
	return nil
}

const maxRetroCardText = 500

func cleanRetroCardText(text string) (string, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return "", errors.New("text is required")
	}
	if len([]rune(t)) > maxRetroCardText {
		return "", errors.New("text must be at most 500 characters")
	}
	return t, nil
}

type retroService struct {
	repo repository.RetroRepository
	now  func() time.Time
	// groupMu serializes grouping so two concurrent merges (A into B, B into A) cannot form a loop
	groupMu sync.Mutex
}

// NewRetroService creates a new RetroService
func NewRetroService(repo repository.RetroRepository) RetroService {
	return newRetroServiceWithClock(repo, time.Now)
}

// newRetroServiceWithClock lets tests pin "today" for action item due dates
func newRetroServiceWithClock(repo repository.RetroRepository, now func() time.Time) *retroService {
	return &retroService{repo: repo, now: now}
}

func (s *retroService) CreateRetro(req model.CreateRetroRequest) (*model.Retro, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	format := req.Format
	if format == "" {
		format = model.RetroFormatWentWell
	}
	votes := req.VotesPerUser
	if votes == 0 {
		votes = 3
	}
	now := s.now().UTC()
	r := &model.Retro{
		ID:           "retro_" + uuid.New().String(),
		WorkspaceID:  ws,
		Name:         strings.TrimSpace(req.Name),
		SprintID:     strings.TrimSpace(req.SprintID),
		Facilitator:  strings.TrimSpace(req.Facilitator),
		Format:       format,
		Columns:      format.Columns(),
		Phase:        model.RetroPhaseCollect,
		VotesPerUser: votes,
		Anonymous:    req.Anonymous,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateRetro(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *retroService) GetRetro(id string) (*model.Retro, error) {
	return s.repo.GetRetroByID(id)
}

func (s *retroService) ListRetros(filter model.RetroFilter) ([]model.Retro, int, error) {
	return s.repo.ListRetros(filter)
}

// UpdateRetro renames a retro or changes its vote budget; the budget is locked once voting starts
func (s *retroService) UpdateRetro(id string, req model.UpdateRetroRequest) (*model.Retro, error) {
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	if r.Phase == model.RetroPhaseClosed {
		return nil, model.ErrRetroWrongPhase
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		r.Name = name
	}
	if req.VotesPerUser != nil {
		if r.Phase.AtLeast(model.RetroPhaseVote) {
			return nil, model.ErrRetroWrongPhase
		}
		if *req.VotesPerUser < 1 || *req.VotesPerUser > 20 {
			return nil, errors.New("votes_per_user must be between 1 and 20")
		}
		r.VotesPerUser = *req.VotesPerUser
	}
	r.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateRetro(r); err != nil {
		return nil, err
	}
	return r, nil
}

func (s *retroService) DeleteRetro(id string) error {
	return s.repo.DeleteRetro(id)
}

// AdvancePhase moves the retro one phase forward: collect → group → vote → discuss → closed.
// A retro with no cards cannot leave collect, since there would be nothing to group or vote on.
// With req.From set, the retro must still be in that phase, which makes repeated clicks idempotent.
func (s *retroService) AdvancePhase(id string, req model.AdvanceRetroRequest) (*model.Retro, error) {
	if req.From != "" && !req.From.IsValid() {
		return nil, errors.New("from must be a retro phase")
	}
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	if req.From != "" && r.Phase != req.From {
		return nil, model.ErrRetroWrongPhase
	}
	next, ok := r.Phase.Next()
	if !ok {
		return nil, model.ErrRetroWrongPhase
	}
	if r.Phase == model.RetroPhaseCollect {
		cards, err := s.repo.ListCards(id)
		if err != nil {
			return nil, err
		}
		if len(cards) == 0 {
			return nil, errors.New("add at least one card before moving on from collect")
		}
	}
	from := r.Phase
	now := s.now().UTC()
	r.Phase = next
	r.UpdatedAt = now
	if next == model.RetroPhaseClosed {
		r.ClosedAt = &now
	}
	advanced, err := s.repo.AdvanceRetroPhase(r, from)
	if err != nil {
		return nil, err
	}
	if !advanced {
		return nil, model.ErrRetroWrongPhase
	}
	return r, nil
}

// requirePhase loads a retro and checks it is in one of the given phases
func (s *retroService) requirePhase(id string, phases ...model.RetroPhase) (*model.Retro, error) {
	r, err := s.repo.GetRetroByID(id)
	if err != nil {
		return nil, err
	}
	for _, p := range phases {
		if r.Phase == p {
			return r, nil
		}
	}
	return nil, model.ErrRetroWrongPhase
}

// AddCard writes a card during the collect phase
func (s *retroService) AddCard(retroID string, req model.AddRetroCardRequest) (*model.RetroCard, error) {
	author := strings.TrimSpace(req.Author)
	if author == "" {
		return nil, errors.New("author is required")
	}
	text, err := cleanRetroCardText(req.Text)
	if err != nil {
		return nil, err
	}
	r, err := s.requirePhase(retroID, model.RetroPhaseCollect)
	if err != nil {
		return nil, err
	}
	if !r.Format.HasColumn(req.Column) {
		return nil, errors.New("column must be one of: " + strings.Join(r.Columns, ", "))
	}
	now := s.now().UTC()
	c := &model.RetroCard{
		ID:        "rcard_" + uuid.New().String(),
		RetroID:   retroID,
		Column:    req.Column,
		Text:      text,
		Author:    author,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

// ownCard loads a card the editor wrote, along with its retro
func (s *retroService) ownCard(cardID, editor string) (*model.RetroCard, *model.Retro, error) {
	c, err := s.repo.GetCard(cardID)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(editor) != c.Author {
		return nil, nil, model.ErrRetroNotAuthor
	}
	r, err := s.repo.GetRetroByID(c.RetroID)
	if err != nil {
		return nil, nil, err
	}
	return c, r, nil
}

// EditCard lets an author reword a card while collecting, or move it to another column while
// collecting or grouping
func (s *retroService) EditCard(cardID string, req model.EditRetroCardRequest) (*model.RetroCard, error) {
	c, r, err := s.ownCard(cardID, req.Editor)
	if err != nil {
		return nil, err
	}
	if req.Text != nil {
		if r.Phase != model.RetroPhaseCollect {
			return nil, model.ErrRetroWrongPhase
		}
		if c.Text, err = cleanRetroCardText(*req.Text); err != nil {
			return nil, err
		}
	}
	if req.Column != nil {
		if r.Phase != model.RetroPhaseCollect && r.Phase != model.RetroPhaseGroup {
			return nil, model.ErrRetroWrongPhase
		}
		if !r.Format.HasColumn(*req.Column) {
			return nil, errors.New("column must be one of: " + strings.Join(r.Columns, ", "))
		}
		c.Column = *req.Column
	}
	c.UpdatedAt = s.now().UTC()
	if err := s.repo.UpdateCard(c); err != nil {
		return nil, err
	}
	return c, nil
}

// DeleteCard lets an author remove their card before voting starts
func (s *retroService) DeleteCard(cardID, editor string) error {
	_, r, err := s.ownCard(cardID, editor)
	if err != nil {
		return err
	}
	if r.Phase != model.RetroPhaseCollect && r.Phase != model.RetroPhaseGroup {
		return model.ErrRetroWrongPhase
	}
	return s.repo.DeleteCard(cardID)
}

// GroupCard merges a card into another card's theme during the group phase; anyone may group, since
// grouping is a team activity. Grouping into a card that is itself grouped joins that card's leader.
// An empty Into takes the card back out of its group.
func (s *retroService) GroupCard(cardID string, req model.GroupRetroCardRequest) (*model.RetroCard, error) {
	s.groupMu.Lock()
	defer s.groupMu.Unlock()

	c, err := s.repo.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	if _, err := s.requirePhase(c.RetroID, model.RetroPhaseGroup); err != nil {
		return nil, err
	}
	into := strings.TrimSpace(req.Into)
	if into != "" {
		target, err := s.repo.GetCard(into)
		if err != nil {
			return nil, err
		}
		if target.RetroID != c.RetroID {
			return nil, errors.New("cards can only be grouped within the same retro")
		}
		if target.GroupID != "" {
			into = target.GroupID
		}
		if into == c.ID {
			return nil, errors.New("a card cannot be grouped into itself")
		}
	}
	if err := s.repo.SetCardGroup(cardID, into); err != nil {
		return nil, err
	}
	return s.repo.GetCard(cardID)
}

// votableCard loads a card that can take votes: votes go on themes, so a card inside a group is refused
func (s *retroService) votableCard(cardID, voter string) (*model.RetroCard, error) {
	if strings.TrimSpace(voter) == "" {
		return nil, errors.New("voter is required")
	}
	c, err := s.repo.GetCard(cardID)
	if err != nil {
		return nil, err
	}
	if c.GroupID != "" {
		return nil, errors.New("vote on the group's leading card " + c.GroupID + " instead")
	}
	return c, nil
}

// Vote places one of the voter's votes on a card; votes can be stacked up to the retro's budget.
// It returns the voter's board so the caller sees the votes they have left.
func (s *retroService) Vote(cardID, voter string) (*model.RetroBoard, error) {
	c, err := s.votableCard(cardID, voter)
	if err != nil {
		return nil, err
	}
	r, err := s.requirePhase(c.RetroID, model.RetroPhaseVote)
	if err != nil {
		return nil, err
	}
	v := &model.RetroVote{
		ID:        "rvote_" + uuid.New().String(),
		RetroID:   c.RetroID,
		CardID:    cardID,
		Voter:     strings.TrimSpace(voter),
		CreatedAt: s.now().UTC(),
	}
	if err := s.repo.AddVote(v, r.VotesPerUser); err != nil {
		return nil, err
	}
	return s.Board(c.RetroID, voter)
}

// Unvote takes back one of the voter's votes on a card while voting is open
func (s *retroService) Unvote(cardID, voter string) (*model.RetroBoard, error) {
	c, err := s.votableCard(cardID, voter)
	if err != nil {
		return nil, err
	}
	if _, err := s.requirePhase(c.RetroID, model.RetroPhaseVote); err != nil {
		return nil, err
	}
	if err := s.repo.RemoveVote(c.RetroID, cardID, strings.TrimSpace(voter)); err != nil {
		return nil, err
	}
	return s.Board(c.RetroID, voter)
}

// markOverdue flags open action items whose due date has passed
func (s *retroService) markOverdue(items []model.RetroActionItem) []model.RetroActionItem {
	today := s.now().UTC().Format("2006-01-02")
	for i := range items {
		items[i].Overdue = items[i].Status == model.RetroActionOpen && items[i].DueDate != "" && items[i].DueDate < today
	}
	return items
}

// Board returns the retro as viewer sees it:
//   - while collecting, other people's cards are face down (blind writing avoids groupthink)
//   - in an anonymous retro, only the viewer's own cards show an author
//   - vote totals stay hidden until discussion so early votes don't sway later ones; the viewer
//     always sees their own votes
//   - grouped cards are nested under their theme's leading card, and themes are ranked by votes
//     once discussion starts
func (s *retroService) Board(retroID, viewer string) (*model.RetroBoard, error) {
	r, err := s.repo.GetRetroByID(retroID)
	if err != nil {
		return nil, err
	}
	viewer = strings.TrimSpace(viewer)
	cards, err := s.repo.ListCards(retroID)
	if err != nil {
		return nil, err
	}
	totals, err := s.repo.VoteCounts(retroID, "")
	if err != nil {
		return nil, err
	}
	mine := map[string]int{}
	if viewer != "" {
		if mine, err = s.repo.VoteCounts(retroID, viewer); err != nil {
			return nil, err
		}
	}

	board := &model.RetroBoard{Retro: *r, Viewer: viewer, VotesVisible: r.Phase.AtLeast(model.RetroPhaseDiscuss)}
	for _, n := range mine {
		board.VotesUsed += n
	}
	board.VotesRemaining = max(0, r.VotesPerUser-board.VotesUsed)

	shown := make([]model.RetroCard, 0, len(cards))
	for _, c := range cards {
		own := viewer != "" && c.Author == viewer
		if r.Phase == model.RetroPhaseCollect && !own {
			c.Text, c.Hidden = "", true
		}
		if (r.Anonymous || c.Hidden) && !own {
			c.Author = ""
		}
		if board.VotesVisible {
			c.Votes = totals[c.ID]
		}
		c.MyVotes = mine[c.ID]
		shown = append(shown, c)
	}

	children := map[string][]model.RetroCard{}
	for _, c := range shown {
		if c.GroupID != "" {
			children[c.GroupID] = append(children[c.GroupID], c)
		}
	}
	for _, col := range r.Columns {
		view := model.RetroColumnView{Name: col, Cards: []model.RetroCard{}}
		for _, c := range shown {
			if c.GroupID == "" && c.Column == col {
				c.Children = children[c.ID]
				view.Cards = append(view.Cards, c)
			}
		}
		if board.VotesVisible {
			sort.SliceStable(view.Cards, func(i, j int) bool { return view.Cards[i].Votes > view.Cards[j].Votes })
		}
		board.Columns = append(board.Columns, view)
	}

	if board.ActionItems, err = s.repo.ListActions(model.RetroActionFilter{RetroID: retroID}); err != nil {
		return nil, err
	}
	board.ActionItems = s.markOverdue(board.ActionItems)
	open, err := s.repo.ListActions(model.RetroActionFilter{WorkspaceID: r.WorkspaceID, Status: string(model.RetroActionOpen)})
	if err != nil {
		return nil, err
	}
	board.CarriedOver = []model.RetroActionItem{}
	for _, a := range open {
		if a.RetroID != retroID && a.CreatedAt.Before(r.CreatedAt) {
			board.CarriedOver = append(board.CarriedOver, a)
		}
	}
	board.CarriedOver = s.markOverdue(board.CarriedOver)
	return board, nil
}

// CreateAction records a follow-up during discussion, optionally tied to the card that prompted it
func (s *retroService) CreateAction(retroID string, req model.CreateRetroActionRequest) (*model.RetroActionItem, error) {
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, errors.New("title is required")
	}
	due := strings.TrimSpace(req.DueDate)
	if err := validRetroDueDate(due); err != nil {
		return nil, err
	}
	r, err := s.requirePhase(retroID, model.RetroPhaseDiscuss)
	if err != nil {
		return nil, err
	}
	cardID := strings.TrimSpace(req.CardID)
	if cardID != "" {
		c, err := s.repo.GetCard(cardID)
		if err != nil {
			return nil, err
		}
		if c.RetroID != retroID {
			return nil, errors.New("card_id belongs to another retro")
		}
	}
	now := s.now().UTC()
	a := &model.RetroActionItem{
		ID:          "ract_" + uuid.New().String(),
		RetroID:     retroID,
		WorkspaceID: r.WorkspaceID,
		CardID:      cardID,
		Title:       title,
		Owner:       strings.TrimSpace(req.Owner),
		DueDate:     due,
		Status:      model.RetroActionOpen,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateAction(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *retroService) ListActions(filter model.RetroActionFilter) ([]model.RetroActionItem, error) {
	items, err := s.repo.ListActions(filter)
	if err != nil {
		return nil, err
	}
	return s.markOverdue(items), nil
}

// UpdateAction edits an action item at any time, even after its retro closed: that is where the
// follow-through happens. Marking it done stamps the completion time; reopening clears it.
func (s *retroService) UpdateAction(id string, req model.UpdateRetroActionRequest) (*model.RetroActionItem, error) {
	a, err := s.repo.GetAction(id)
	if err != nil {
		return nil, err
	}
	if req.Title != nil {
		t := strings.TrimSpace(*req.Title)
		if t == "" {
			return nil, errors.New("title cannot be empty")
		}
		a.Title = t
	}
	if req.Owner != nil {
		a.Owner = strings.TrimSpace(*req.Owner)
	}
	if req.DueDate != nil {
		d := strings.TrimSpace(*req.DueDate)
		if err := validRetroDueDate(d); err != nil {
			return nil, err
		}
		a.DueDate = d
	}
	now := s.now().UTC()
	if req.Status != nil {
		switch *req.Status {
		case model.RetroActionDone:
			if a.Status != model.RetroActionDone {
				a.CompletedAt = &now
			}
		case model.RetroActionOpen, model.RetroActionDropped:
			a.CompletedAt = nil
		default:
			return nil, errors.New("status must be open, done, or dropped")
		}
		a.Status = *req.Status
	}
	a.UpdatedAt = now
	if err := s.repo.UpdateAction(a); err != nil {
		return nil, err
	}
	return &s.markOverdue([]model.RetroActionItem{*a})[0], nil
}

// DeleteAction removes an action item, but only while its retro is still being discussed;
// afterwards, drop it instead so the follow-through record stays honest
func (s *retroService) DeleteAction(id string) error {
	a, err := s.repo.GetAction(id)
	if err != nil {
		return err
	}
	if _, err := s.requirePhase(a.RetroID, model.RetroPhaseDiscuss); err != nil {
		return err
	}
	return s.repo.DeleteAction(id)
}

// Summary reports what came out of a retro. Top topics are only listed from discussion onwards,
// the same point where the board reveals vote totals.
func (s *retroService) Summary(retroID string) (*model.RetroSummary, error) {
	r, err := s.repo.GetRetroByID(retroID)
	if err != nil {
		return nil, err
	}
	cards, err := s.repo.ListCards(retroID)
	if err != nil {
		return nil, err
	}
	votes, err := s.repo.VoteCounts(retroID, "")
	if err != nil {
		return nil, err
	}
	voters, err := s.repo.CountVoters(retroID)
	if err != nil {
		return nil, err
	}
	actions, err := s.repo.ListActions(model.RetroActionFilter{RetroID: retroID})
	if err != nil {
		return nil, err
	}

	sum := &model.RetroSummary{
		Retro: *r, TotalCards: len(cards), CardsPerColumn: map[string]int{}, Voters: voters,
		TopTopics: []model.RetroTopic{}, ActionItems: s.markOverdue(actions),
	}
	for _, col := range r.Columns {
		sum.CardsPerColumn[col] = 0
	}
	authors := map[string]bool{}
	members := map[string]int{}
	for _, c := range cards {
		sum.CardsPerColumn[c.Column]++
		authors[c.Author] = true
		if c.GroupID != "" {
			members[c.GroupID]++
		}
	}
	sum.Participants = len(authors)
	for _, n := range votes {
		sum.TotalVotes += n
	}
	for _, c := range cards {
		if c.GroupID != "" {
			continue
		}
		sum.Themes++
		if r.Phase.AtLeast(model.RetroPhaseDiscuss) && votes[c.ID] > 0 {
			sum.TopTopics = append(sum.TopTopics, model.RetroTopic{
				CardID: c.ID, Column: c.Column, Text: c.Text, Votes: votes[c.ID], Members: 1 + members[c.ID],
			})
		}
	}
	sort.SliceStable(sum.TopTopics, func(i, j int) bool { return sum.TopTopics[i].Votes > sum.TopTopics[j].Votes })
	if len(sum.TopTopics) > retroTopTopics {
		sum.TopTopics = sum.TopTopics[:retroTopTopics]
	}
	return sum, nil
}

func (s *retroService) GetAnalytics(workspaceID string) (*model.RetroAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	now := s.now().UTC()
	a, err := s.repo.GetRetroAnalytics(workspaceID, now.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	a.EvaluatedAt = now
	return a, nil
}
