package service

import (
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// FeatureFlagService defines business logic for feature flags, targeting rules, evaluations, and experiments
type FeatureFlagService interface {
	CreateFlag(req model.CreateFeatureFlagRequest) (*model.FeatureFlag, error)
	GetFlag(id string) (*model.FeatureFlag, error)
	ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error)
	UpdateFlag(id string, req model.UpdateFeatureFlagRequest) (*model.FeatureFlag, error)
	DeleteFlag(id string) error

	CreateRule(req model.CreateTargetingRuleRequest) (*model.TargetingRule, error)
	ListRulesByFlag(flagID string) ([]model.TargetingRule, error)
	DeleteRule(id string) error

	EvaluateFlag(flagID string, req model.EvaluateFlagRequest) (*model.FlagEvaluation, error)
	ListEvaluations(filter model.FlagEvaluationFilter) ([]model.FlagEvaluation, int, error)

	CreateExperiment(req model.CreateFlagExperimentRequest) (*model.FlagExperiment, error)
	GetExperiment(id string) (*model.FlagExperiment, error)
	ListExperiments(filter model.FlagExperimentFilter) ([]model.FlagExperiment, int, error)
	StartExperiment(id string) (*model.FlagExperiment, error)
	ConcludeExperiment(id string, req model.ConcludeExperimentRequest) (*model.FlagExperiment, error)
	DeleteExperiment(id string) error

	GetAnalytics(workspaceID string) (*model.FeatureFlagAnalytics, error)
}

type featureFlagService struct {
	repo repository.FeatureFlagRepository
}

// NewFeatureFlagService creates a new FeatureFlagService
func NewFeatureFlagService(repo repository.FeatureFlagRepository) FeatureFlagService {
	return &featureFlagService{repo: repo}
}

func (s *featureFlagService) CreateFlag(req model.CreateFeatureFlagRequest) (*model.FeatureFlag, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	id := "ff_" + uuid.New().String()

	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	key := strings.TrimSpace(req.Key)
	if key == "" {
		key = "ff-" + strings.ToLower(uuid.New().String()[:8])
	}
	flagType := req.FlagType
	if flagType == "" {
		flagType = model.FlagTypeBoolean
	}
	defaultVal := req.DefaultValue
	if defaultVal == "" {
		if flagType == model.FlagTypeBoolean {
			defaultVal = "false"
		} else if flagType == model.FlagTypeNumber {
			defaultVal = "0"
		} else if flagType == model.FlagTypeJSON {
			defaultVal = "{}"
		}
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "prod"
	}

	flag := &model.FeatureFlag{
		ID:                id,
		WorkspaceID:       ws,
		Key:               key,
		Name:              strings.TrimSpace(req.Name),
		Description:       req.Description,
		FlagType:          flagType,
		DefaultValue:      defaultVal,
		Enabled:           req.Enabled,
		Environment:       env,
		RolloutPercentage: req.RolloutPercentage,
		Owner:             req.Owner,
		Tags:              req.Tags,
		Status:            model.FlagStatusActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateFlag(flag); err != nil {
		return nil, err
	}
	return flag, nil
}

func (s *featureFlagService) GetFlag(id string) (*model.FeatureFlag, error) {
	return s.repo.GetFlagByID(id)
}

func (s *featureFlagService) ListFlags(filter model.FeatureFlagFilter) ([]model.FeatureFlag, int, error) {
	return s.repo.ListFlags(filter)
}

func (s *featureFlagService) UpdateFlag(id string, req model.UpdateFeatureFlagRequest) (*model.FeatureFlag, error) {
	flag, err := s.repo.GetFlagByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		flag.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		flag.Description = *req.Description
	}
	if req.DefaultValue != nil {
		flag.DefaultValue = *req.DefaultValue
	}
	if req.Enabled != nil {
		flag.Enabled = *req.Enabled
	}
	if req.Environment != nil {
		flag.Environment = strings.TrimSpace(*req.Environment)
	}
	if req.RolloutPercentage != nil {
		if *req.RolloutPercentage < 0 || *req.RolloutPercentage > 100 {
			return nil, fmt.Errorf("rollout_percentage must be between 0 and 100")
		}
		flag.RolloutPercentage = *req.RolloutPercentage
	}
	if req.Owner != nil {
		flag.Owner = *req.Owner
	}
	if req.Tags != nil {
		flag.Tags = *req.Tags
	}
	if req.Status != nil {
		flag.Status = *req.Status
	}

	if err := s.repo.UpdateFlag(flag); err != nil {
		return nil, err
	}
	return flag, nil
}

func (s *featureFlagService) DeleteFlag(id string) error {
	return s.repo.DeleteFlag(id)
}

func (s *featureFlagService) CreateRule(req model.CreateTargetingRuleRequest) (*model.TargetingRule, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	flag, err := s.repo.GetFlagByID(req.FlagID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = flag.WorkspaceID
	}
	op := req.Operator
	if op == "" {
		op = model.FlagOpEquals
	}
	prio := req.Priority
	if prio <= 0 {
		prio = 1
	}
	rollout := req.RolloutPercentage
	if rollout == 0 {
		rollout = 100
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	rule := &model.TargetingRule{
		ID:                "ffr_" + uuid.New().String(),
		WorkspaceID:       ws,
		FlagID:            flag.ID,
		Priority:          prio,
		Attribute:         strings.TrimSpace(req.Attribute),
		Operator:          op,
		TargetValues:      req.TargetValues,
		ServeValue:        req.ServeValue,
		RolloutPercentage: rollout,
		Enabled:           enabled,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreateRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *featureFlagService) ListRulesByFlag(flagID string) ([]model.TargetingRule, error) {
	return s.repo.ListRulesByFlag(flagID)
}

func (s *featureFlagService) DeleteRule(id string) error {
	return s.repo.DeleteRule(id)
}

// deterministicBucket hashes flagKey+subjectKey to a consistent float in [0, 100)
func deterministicBucket(flagKey, subjectKey string) float64 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(flagKey + ":" + subjectKey))
	return float64(h.Sum32()%10000) / 100.0
}

func matchesTargetingRule(rule model.TargetingRule, attrs map[string]string) bool {
	if attrs == nil {
		return false
	}
	val, ok := attrs[rule.Attribute]
	if !ok {
		return false
	}
	switch rule.Operator {
	case model.FlagOpEquals:
		return val == rule.TargetValues
	case model.FlagOpNotEquals:
		return val != rule.TargetValues
	case model.FlagOpIn:
		for _, candidate := range strings.Split(rule.TargetValues, ",") {
			if strings.TrimSpace(candidate) == val {
				return true
			}
		}
		return false
	case model.FlagOpContains:
		return strings.Contains(val, rule.TargetValues)
	case model.FlagOpGreaterThan:
		lhs, err1 := strconv.ParseFloat(val, 64)
		rhs, err2 := strconv.ParseFloat(rule.TargetValues, 64)
		return err1 == nil && err2 == nil && lhs > rhs
	case model.FlagOpLessThan:
		lhs, err1 := strconv.ParseFloat(val, 64)
		rhs, err2 := strconv.ParseFloat(rule.TargetValues, 64)
		return err1 == nil && err2 == nil && lhs < rhs
	default:
		return false
	}
}

func (s *featureFlagService) EvaluateFlag(flagID string, req model.EvaluateFlagRequest) (*model.FlagEvaluation, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	flag, err := s.repo.GetFlagByID(flagID)
	if err != nil {
		return nil, err
	}

	env := req.Environment
	if env == "" {
		env = flag.Environment
	}

	eval := &model.FlagEvaluation{
		ID:          "ffe_" + uuid.New().String(),
		WorkspaceID: flag.WorkspaceID,
		FlagID:      flag.ID,
		SubjectKey:  strings.TrimSpace(req.SubjectKey),
		Environment: env,
		ServedValue: flag.DefaultValue,
		Reason:      model.EvalReasonDefault,
		EvaluatedAt: time.Now().UTC(),
	}

	if !flag.Enabled || flag.Status == model.FlagStatusArchived {
		eval.Reason = model.EvalReasonDisabled
		if err := s.repo.RecordEvaluation(eval); err != nil {
			return nil, err
		}
		return eval, nil
	}

	rules, err := s.repo.ListRulesByFlag(flag.ID)
	if err != nil {
		return nil, err
	}

	bucket := deterministicBucket(flag.Key, eval.SubjectKey)
	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}
		if matchesTargetingRule(rule, req.Attributes) {
			if bucket < rule.RolloutPercentage {
				eval.ServedValue = rule.ServeValue
				eval.MatchedRuleID = rule.ID
				eval.Reason = model.EvalReasonRuleMatch
				if err := s.repo.RecordEvaluation(eval); err != nil {
					return nil, err
				}
				return eval, nil
			}
		}
	}

	if flag.RolloutPercentage > 0 && bucket < flag.RolloutPercentage {
		if flag.FlagType == model.FlagTypeBoolean {
			eval.ServedValue = "true"
		}
		eval.Reason = model.EvalReasonPercentageRollout
	}

	if err := s.repo.RecordEvaluation(eval); err != nil {
		return nil, err
	}
	return eval, nil
}

func (s *featureFlagService) ListEvaluations(filter model.FlagEvaluationFilter) ([]model.FlagEvaluation, int, error) {
	return s.repo.ListEvaluations(filter)
}

func (s *featureFlagService) CreateExperiment(req model.CreateFlagExperimentRequest) (*model.FlagExperiment, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	flag, err := s.repo.GetFlagByID(req.FlagID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = flag.WorkspaceID
	}
	control := strings.TrimSpace(req.ControlVariant)
	if control == "" {
		control = "control"
	}
	treatment := strings.TrimSpace(req.TreatmentVariant)
	if treatment == "" {
		treatment = "treatment"
	}

	exp := &model.FlagExperiment{
		ID:               "ffx_" + uuid.New().String(),
		WorkspaceID:      ws,
		FlagID:           flag.ID,
		Name:             strings.TrimSpace(req.Name),
		Hypothesis:       req.Hypothesis,
		ControlVariant:   control,
		TreatmentVariant: treatment,
		MetricName:       strings.TrimSpace(req.MetricName),
		SampleSize:       req.SampleSize,
		Status:           model.ExperimentStatusDraft,
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := s.repo.CreateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *featureFlagService) GetExperiment(id string) (*model.FlagExperiment, error) {
	return s.repo.GetExperimentByID(id)
}

func (s *featureFlagService) ListExperiments(filter model.FlagExperimentFilter) ([]model.FlagExperiment, int, error) {
	return s.repo.ListExperiments(filter)
}

func (s *featureFlagService) StartExperiment(id string) (*model.FlagExperiment, error) {
	exp, err := s.repo.GetExperimentByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	exp.Status = model.ExperimentStatusRunning
	exp.StartedAt = &now
	if err := s.repo.UpdateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *featureFlagService) ConcludeExperiment(id string, req model.ConcludeExperimentRequest) (*model.FlagExperiment, error) {
	exp, err := s.repo.GetExperimentByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	status := req.Status
	if status == "" {
		status = model.ExperimentStatusConcluded
	}
	exp.Status = status
	exp.WinningVariant = strings.TrimSpace(req.WinningVariant)
	exp.ConfidenceLevel = req.ConfidenceLevel
	if req.SampleSize > 0 {
		exp.SampleSize = req.SampleSize
	}
	exp.ConcludedAt = &now
	if err := s.repo.UpdateExperiment(exp); err != nil {
		return nil, err
	}
	return exp, nil
}

func (s *featureFlagService) DeleteExperiment(id string) error {
	return s.repo.DeleteExperiment(id)
}

func (s *featureFlagService) GetAnalytics(workspaceID string) (*model.FeatureFlagAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetFeatureFlagAnalytics(workspaceID)
}
