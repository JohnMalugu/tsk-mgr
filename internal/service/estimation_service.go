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

// EstimationService defines business logic for planning poker sessions, rounds, and votes
type EstimationService interface {
	CreateSession(req model.CreateEstimationSessionRequest) (*model.EstimationSession, error)
	GetSession(id string) (*model.EstimationSession, error)
	ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error)
	UpdateSession(id string, req model.UpdateEstimationSessionRequest) (*model.EstimationSession, error)
	CloseSession(id string) (*model.EstimationSession, error)
	DeleteSession(id string) error

	StartRound(sessionID string, req model.StartEstimationRoundRequest) (*model.EstimationRound, error)
	GetRound(roundID string) (*model.EstimationRoundView, error)
	ListRounds(sessionID, status string) ([]model.EstimationRound, error)
	CastVote(roundID string, req model.CastEstimationVoteRequest) (*model.EstimationVote, error)
	RetractVote(roundID, voter string) error
	RevealRound(roundID string) (*model.EstimationRoundView, error)
	RevoteRound(roundID string) (*model.EstimationRound, error)
	AcceptRound(roundID string, req model.AcceptEstimationRequest) (*model.EstimationRound, error)
	SkipRound(roundID string) (*model.EstimationRound, error)
	TaskEstimateHistory(workspaceID, taskID string) ([]model.EstimationRound, error)

	GetSessionSummary(sessionID string) (*model.EstimationSessionSummary, error)
	GetAnalytics(workspaceID string) (*model.EstimationAnalytics, error)
}

type estimationService struct {
	repo repository.EstimationRepository
	// mu serializes multi-step round changes (start, reveal, decide) so their checks and writes stay consistent
	mu sync.Mutex
}

// NewEstimationService creates a new EstimationService
func NewEstimationService(repo repository.EstimationRepository) EstimationService {
	return &estimationService{repo: repo}
}

func (s *estimationService) CreateSession(req model.CreateEstimationSessionRequest) (*model.EstimationSession, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	scale := req.Scale
	if scale == "" {
		scale = model.EstimationScaleFibonacci
	}
	now := time.Now().UTC()
	sess := &model.EstimationSession{
		ID:          "est_" + uuid.New().String(),
		WorkspaceID: ws,
		Name:        strings.TrimSpace(req.Name),
		Description: strings.TrimSpace(req.Description),
		Scale:       scale,
		Cards:       scale.Cards(),
		Facilitator: strings.TrimSpace(req.Facilitator),
		Status:      model.EstimationSessionOpen,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.CreateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *estimationService) GetSession(id string) (*model.EstimationSession, error) {
	return s.repo.GetSessionByID(id)
}

func (s *estimationService) ListSessions(filter model.EstimationSessionFilter) ([]model.EstimationSession, int, error) {
	return s.repo.ListSessions(filter)
}

func (s *estimationService) UpdateSession(id string, req model.UpdateEstimationSessionRequest) (*model.EstimationSession, error) {
	sess, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	if sess.Status == model.EstimationSessionClosed {
		return nil, model.ErrEstimationSessionClosed
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" {
			return nil, errors.New("name cannot be empty")
		}
		sess.Name = name
	}
	if req.Description != nil {
		sess.Description = strings.TrimSpace(*req.Description)
	}
	sess.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

// CloseSession ends a session; closing an already closed session is a no-op
func (s *estimationService) CloseSession(id string) (*model.EstimationSession, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sess, err := s.repo.GetSessionByID(id)
	if err != nil {
		return nil, err
	}
	if sess.Status == model.EstimationSessionClosed {
		return sess, nil
	}
	now := time.Now().UTC()
	// Rounds still voting or awaiting a decision cannot finish once the session is closed
	rounds, err := s.repo.ListRounds(id, "")
	if err != nil {
		return nil, err
	}
	for i := range rounds {
		rd := &rounds[i]
		if rd.Status.IsFinal() {
			continue
		}
		from := rd.Status
		rd.Status = model.EstimationRoundSkipped
		rd.DecidedAt = &now
		if _, err := s.repo.TransitionRound(rd, from); err != nil {
			return nil, err
		}
	}
	sess.Status = model.EstimationSessionClosed
	sess.ClosedAt = &now
	sess.UpdatedAt = now
	if err := s.repo.UpdateSession(sess); err != nil {
		return nil, err
	}
	return sess, nil
}

func (s *estimationService) DeleteSession(id string) error {
	return s.repo.DeleteSession(id)
}

// openSessionFor loads the session a round belongs to and refuses changes once it is closed
func (s *estimationService) openSessionFor(sessionID string) (*model.EstimationSession, error) {
	sess, err := s.repo.GetSessionByID(sessionID)
	if err != nil {
		return nil, err
	}
	if sess.Status == model.EstimationSessionClosed {
		return nil, model.ErrEstimationSessionClosed
	}
	return sess, nil
}

func (s *estimationService) StartRound(sessionID string, req model.StartEstimationRoundRequest) (*model.EstimationRound, error) {
	taskID := strings.TrimSpace(req.TaskID)
	if taskID == "" {
		return nil, errors.New("task_id is required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.startRoundLocked(sessionID, taskID)
}

func (s *estimationService) startRoundLocked(sessionID, taskID string) (*model.EstimationRound, error) {
	sess, err := s.openSessionFor(sessionID)
	if err != nil {
		return nil, err
	}
	n, err := s.repo.NextRoundNumber(sessionID, taskID)
	if err != nil {
		return nil, err
	}
	rd := &model.EstimationRound{
		ID:          "estr_" + uuid.New().String(),
		SessionID:   sessionID,
		WorkspaceID: sess.WorkspaceID,
		TaskID:      taskID,
		RoundNumber: n,
		Status:      model.EstimationRoundVoting,
		StartedAt:   time.Now().UTC(),
	}
	if err := s.repo.CreateRound(rd); err != nil {
		return nil, err
	}
	return rd, nil
}

// GetRound returns a round with its votes. While voting, only who has voted is shown, never the cards.
func (s *estimationService) GetRound(roundID string) (*model.EstimationRoundView, error) {
	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return nil, err
	}
	return s.roundView(rd)
}

func (s *estimationService) roundView(rd *model.EstimationRound) (*model.EstimationRoundView, error) {
	votes, err := s.repo.ListVotes(rd.ID)
	if err != nil {
		return nil, err
	}
	view := &model.EstimationRoundView{Round: *rd, Voters: make([]string, 0, len(votes))}
	for i := range votes {
		view.Voters = append(view.Voters, votes[i].Voter)
	}
	if rd.Status == model.EstimationRoundVoting {
		for i := range votes {
			votes[i].Value, votes[i].Points, votes[i].Hidden = "", nil, true
		}
		view.Votes = votes
		return view, nil
	}
	view.Votes = votes
	sess, err := s.repo.GetSessionByID(rd.SessionID)
	if err != nil {
		return nil, err
	}
	stats := model.ComputeEstimationStats(sess.Scale, votes)
	view.Stats = &stats
	return view, nil
}

func (s *estimationService) ListRounds(sessionID, status string) ([]model.EstimationRound, error) {
	if _, err := s.repo.GetSessionByID(sessionID); err != nil {
		return nil, err
	}
	return s.repo.ListRounds(sessionID, status)
}

// CastVote records or changes a voter's card. The repository refuses it atomically if the round was revealed meanwhile.
func (s *estimationService) CastVote(roundID string, req model.CastEstimationVoteRequest) (*model.EstimationVote, error) {
	voter := strings.TrimSpace(req.Voter)
	if voter == "" {
		return nil, errors.New("voter is required")
	}
	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return nil, err
	}
	if rd.Status != model.EstimationRoundVoting {
		return nil, model.ErrEstimationRoundNotVoting
	}
	sess, err := s.openSessionFor(rd.SessionID)
	if err != nil {
		return nil, err
	}
	card, err := sess.Scale.NormalizeCard(req.Value)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	v := &model.EstimationVote{
		ID:        "estv_" + uuid.New().String(),
		RoundID:   roundID,
		Voter:     voter,
		Value:     card,
		Points:    sess.Scale.CardPoints(card),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.UpsertVote(v); err != nil {
		return nil, err
	}
	return s.repo.GetVote(roundID, voter)
}

func (s *estimationService) RetractVote(roundID, voter string) error {
	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return err
	}
	if rd.Status != model.EstimationRoundVoting {
		return model.ErrEstimationRoundNotVoting
	}
	return s.repo.RetractVote(roundID, strings.TrimSpace(voter))
}

// RevealRound closes voting, shows every card, and records whether the team agreed
func (s *estimationService) RevealRound(roundID string) (*model.EstimationRoundView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return nil, err
	}
	if rd.Status != model.EstimationRoundVoting {
		return nil, model.ErrEstimationRoundNotVoting
	}
	sess, err := s.openSessionFor(rd.SessionID)
	if err != nil {
		return nil, err
	}
	early, err := s.repo.ListVotes(roundID)
	if err != nil {
		return nil, err
	}
	if len(early) == 0 {
		return nil, model.ErrEstimationNoVotes
	}
	// Close voting first, then read the votes: votes are not serialized by mu, and once the round has left
	// "voting" the guarded upsert refuses new ones, so the cards read below are exactly the final set.
	now := time.Now().UTC()
	rd.Status = model.EstimationRoundRevealed
	rd.RevealedAt = &now
	ok, err := s.repo.TransitionRound(rd, model.EstimationRoundVoting)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrEstimationRoundNotVoting
	}
	votes, err := s.repo.ListVotes(roundID)
	if err != nil {
		return nil, err
	}
	stats := model.ComputeEstimationStats(sess.Scale, votes)
	if stats.Consensus {
		rd.Consensus = true
		if _, err := s.repo.TransitionRound(rd, model.EstimationRoundRevealed); err != nil {
			return nil, err
		}
	}
	return &model.EstimationRoundView{Round: *rd, Votes: votes, Voters: votersOf(votes), Stats: &stats}, nil
}

func votersOf(votes []model.EstimationVote) []string {
	out := make([]string, 0, len(votes))
	for _, v := range votes {
		out = append(out, v.Voter)
	}
	return out
}

// requireRevealed loads a round that must be revealed and still undecided, in an open session
func (s *estimationService) requireRevealed(roundID string) (*model.EstimationRound, *model.EstimationSession, error) {
	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return nil, nil, err
	}
	if rd.Status != model.EstimationRoundRevealed {
		return nil, nil, model.ErrEstimationRoundNotRevealed
	}
	sess, err := s.openSessionFor(rd.SessionID)
	if err != nil {
		return nil, nil, err
	}
	return rd, sess, nil
}

// RevoteRound retires a revealed round and opens the next round on the same task, after the team has discussed
func (s *estimationService) RevoteRound(roundID string) (*model.EstimationRound, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rd, _, err := s.requireRevealed(roundID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	rd.Status = model.EstimationRoundRevoted
	rd.DecidedAt = &now
	ok, err := s.repo.TransitionRound(rd, model.EstimationRoundRevealed)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrEstimationRoundNotRevealed
	}
	return s.startRoundLocked(rd.SessionID, rd.TaskID)
}

// AcceptRound records the agreed estimate. With no value it accepts the card nearest the median vote.
func (s *estimationService) AcceptRound(roundID string, req model.AcceptEstimationRequest) (*model.EstimationRound, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rd, sess, err := s.requireRevealed(roundID)
	if err != nil {
		return nil, err
	}
	card := strings.TrimSpace(req.Value)
	if card == "" {
		votes, err := s.repo.ListVotes(roundID)
		if err != nil {
			return nil, err
		}
		card = model.ComputeEstimationStats(sess.Scale, votes).SuggestedValue
		if card == "" {
			return nil, errors.New("value is required: every vote was an abstention, so there is no suggested estimate")
		}
	}
	card, err = sess.Scale.NormalizeCard(card)
	if err != nil {
		return nil, err
	}
	points := sess.Scale.CardPoints(card)
	if points == nil {
		return nil, fmt.Errorf("%q is an abstention card and cannot be an estimate", card)
	}
	now := time.Now().UTC()
	rd.Status = model.EstimationRoundAccepted
	rd.FinalEstimate = card
	rd.FinalPoints = points
	rd.DecidedAt = &now
	ok, err := s.repo.TransitionRound(rd, model.EstimationRoundRevealed)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrEstimationRoundNotRevealed
	}
	return rd, nil
}

// SkipRound drops a task from the session without an estimate, whether it is voting or revealed
func (s *estimationService) SkipRound(roundID string) (*model.EstimationRound, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rd, err := s.repo.GetRoundByID(roundID)
	if err != nil {
		return nil, err
	}
	if rd.Status.IsFinal() {
		return nil, fmt.Errorf("%w: round is already %s", model.ErrEstimationRoundNotVoting, rd.Status)
	}
	if _, err := s.openSessionFor(rd.SessionID); err != nil {
		return nil, err
	}
	from := rd.Status
	now := time.Now().UTC()
	rd.Status = model.EstimationRoundSkipped
	rd.DecidedAt = &now
	ok, err := s.repo.TransitionRound(rd, from)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, model.ErrEstimationRoundNotVoting
	}
	return rd, nil
}

// TaskEstimateHistory returns every round a task went through, so the team can see how its estimate evolved
func (s *estimationService) TaskEstimateHistory(workspaceID, taskID string) ([]model.EstimationRound, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, errors.New("task_id is required")
	}
	return s.repo.ListTaskRounds(workspaceID, taskID)
}

// GetSessionSummary rolls up a session: accepted estimates, points, how often the team agreed, and re-votes per task
func (s *estimationService) GetSessionSummary(sessionID string) (*model.EstimationSessionSummary, error) {
	sess, err := s.repo.GetSessionByID(sessionID)
	if err != nil {
		return nil, err
	}
	rounds, err := s.repo.ListRounds(sessionID, "")
	if err != nil {
		return nil, err
	}
	sum := &model.EstimationSessionSummary{Session: *sess, TotalRounds: len(rounds), Estimates: []model.EstimationRound{}}
	tasks := map[string]bool{}
	revealed, agreed := 0, 0
	for _, rd := range rounds {
		tasks[rd.TaskID] = true
		if rd.RevealedAt != nil {
			revealed++
			if rd.Consensus {
				agreed++
			}
		}
		switch rd.Status {
		case model.EstimationRoundAccepted:
			sum.TasksEstimated++
			if rd.FinalPoints != nil {
				sum.TotalPoints += *rd.FinalPoints
			}
			sum.Estimates = append(sum.Estimates, rd)
		case model.EstimationRoundSkipped:
			sum.TasksSkipped++
		}
	}
	if revealed > 0 {
		sum.ConsensusRate = float64(agreed) / float64(revealed)
	}
	if len(tasks) > 0 {
		sum.AvgRoundsPerTask = float64(len(rounds)) / float64(len(tasks))
	}
	return sum, nil
}

func (s *estimationService) GetAnalytics(workspaceID string) (*model.EstimationAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetEstimationAnalytics(workspaceID)
}
