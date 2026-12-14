package service

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// ObservabilityService defines business logic for SLOs, telemetry pipelines, alert rules, probes, and trace anomalies
type ObservabilityService interface {
	CreateSLO(req model.CreateSLORequest) (*model.SLO, error)
	GetSLO(id string) (*model.SLO, error)
	ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error)
	RecordSLOBurn(id string, req model.RecordSLOBurnRequest) (*model.SLO, error)
	DeleteSLO(id string) error

	CreatePipeline(req model.CreateTelemetryPipelineRequest) (*model.TelemetryPipeline, error)
	GetPipeline(id string) (*model.TelemetryPipeline, error)
	ListPipelines(filter model.TelemetryPipelineFilter) ([]model.TelemetryPipeline, int, error)
	UpdatePipeline(id string, req model.UpdateTelemetryPipelineRequest) (*model.TelemetryPipeline, error)
	DeletePipeline(id string) error

	CreateAlertRule(req model.CreateObsAlertRuleRequest) (*model.ObservabilityAlertRule, error)
	GetAlertRule(id string) (*model.ObservabilityAlertRule, error)
	ListAlertRules(filter model.ObsAlertRuleFilter) ([]model.ObservabilityAlertRule, int, error)
	TriggerAlertRule(id string) (*model.ObservabilityAlertRule, error)
	DeleteAlertRule(id string) error

	CreateProbe(req model.CreateSyntheticProbeRequest) (*model.SyntheticProbe, error)
	GetProbe(id string) (*model.SyntheticProbe, error)
	ListProbes(filter model.SyntheticProbeFilter) ([]model.SyntheticProbe, int, error)
	RecordProbeCheck(id string, req model.RecordProbeCheckRequest) (*model.SyntheticProbe, error)
	DeleteProbe(id string) error

	CreateAnomaly(req model.CreateTraceAnomalyRequest) (*model.TraceAnomaly, error)
	GetAnomaly(id string) (*model.TraceAnomaly, error)
	ListAnomalies(filter model.TraceAnomalyFilter) ([]model.TraceAnomaly, int, error)
	ResolveAnomaly(id string, req model.ResolveTraceAnomalyRequest) (*model.TraceAnomaly, error)
	DeleteAnomaly(id string) error

	GetAnalytics(workspaceID string) (*model.ObservabilityAnalytics, error)
}

type observabilityService struct {
	repo repository.ObservabilityRepository
}

// NewObservabilityService creates a new ObservabilityService
func NewObservabilityService(repo repository.ObservabilityRepository) ObservabilityService {
	return &observabilityService{repo: repo}
}

func computeErrorBudgetMinutes(targetPct float64, windowDays int) float64 {
	totalMinutes := float64(windowDays) * 24.0 * 60.0
	budget := totalMinutes * (1.0 - (targetPct / 100.0))
	return math.Round(budget*100) / 100
}

func (s *observabilityService) CreateSLO(req model.CreateSLORequest) (*model.SLO, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sli := req.SLIType
	if sli == "" {
		sli = model.SLIAvailability
	}
	win := req.WindowDays
	if win <= 0 {
		win = 30
	}

	slo := &model.SLO{
		ID:                      "slo_" + uuid.New().String(),
		WorkspaceID:             ws,
		Code:                    "SLO-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:                    strings.TrimSpace(req.Name),
		ServiceName:             strings.TrimSpace(req.ServiceName),
		SLIType:                 sli,
		TargetPct:               req.TargetPct,
		WindowDays:              win,
		ErrorBudgetTotalMinutes: computeErrorBudgetMinutes(req.TargetPct, win),
		ErrorBudgetRemainingPct: 100.0,
		BurnRate:                0,
		Status:                  model.SLOStatusHealthy,
		Owner:                   req.Owner,
		CreatedAt:               now,
		UpdatedAt:               now,
	}

	if err := s.repo.CreateSLO(slo); err != nil {
		return nil, err
	}
	return slo, nil
}

func (s *observabilityService) GetSLO(id string) (*model.SLO, error) {
	return s.repo.GetSLOByID(id)
}

func (s *observabilityService) ListSLOs(filter model.SLOFilter) ([]model.SLO, int, error) {
	return s.repo.ListSLOs(filter)
}

func (s *observabilityService) DeleteSLO(id string) error {
	return s.repo.DeleteSLO(id)
}

func (s *observabilityService) RecordSLOBurn(id string, req model.RecordSLOBurnRequest) (*model.SLO, error) {
	if req.BurnedMinutes < 0 {
		return nil, fmt.Errorf("burned_minutes cannot be negative")
	}
	slo, err := s.repo.GetSLOByID(id)
	if err != nil {
		return nil, err
	}
	if slo.ErrorBudgetTotalMinutes > 0 {
		consumedPct := (req.BurnedMinutes / slo.ErrorBudgetTotalMinutes) * 100.0
		slo.ErrorBudgetRemainingPct -= consumedPct
		if slo.ErrorBudgetRemainingPct < 0 {
			slo.ErrorBudgetRemainingPct = 0
		}
		slo.ErrorBudgetRemainingPct = math.Round(slo.ErrorBudgetRemainingPct*100) / 100
	}
	slo.BurnRate = req.BurnRate

	switch {
	case slo.ErrorBudgetRemainingPct <= 0:
		slo.Status = model.SLOStatusBreached
	case slo.ErrorBudgetRemainingPct <= 25 || slo.BurnRate >= 2.0:
		slo.Status = model.SLOStatusWarning
	default:
		slo.Status = model.SLOStatusHealthy
	}

	if err := s.repo.UpdateSLO(slo); err != nil {
		return nil, err
	}
	return slo, nil
}

func (s *observabilityService) CreatePipeline(req model.CreateTelemetryPipelineRequest) (*model.TelemetryPipeline, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sig := req.SignalType
	if sig == "" {
		sig = model.SignalMetrics
	}
	sampling := req.SamplingRatePct
	if sampling == 0 {
		sampling = 100
	}
	ret := req.RetentionDays
	if ret <= 0 {
		ret = 30
	}

	p := &model.TelemetryPipeline{
		ID:              "pipe_" + uuid.New().String(),
		WorkspaceID:     ws,
		Code:            "PIP-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:            strings.TrimSpace(req.Name),
		SignalType:      sig,
		Source:          strings.TrimSpace(req.Source),
		Destination:     strings.TrimSpace(req.Destination),
		SamplingRatePct: sampling,
		RetentionDays:   ret,
		IngestGBPerDay:  req.IngestGBPerDay,
		Status:          model.TelemetryPipelineActive,
		Owner:           req.Owner,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreatePipeline(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *observabilityService) GetPipeline(id string) (*model.TelemetryPipeline, error) {
	return s.repo.GetPipelineByID(id)
}

func (s *observabilityService) ListPipelines(filter model.TelemetryPipelineFilter) ([]model.TelemetryPipeline, int, error) {
	return s.repo.ListPipelines(filter)
}

func (s *observabilityService) UpdatePipeline(id string, req model.UpdateTelemetryPipelineRequest) (*model.TelemetryPipeline, error) {
	p, err := s.repo.GetPipelineByID(id)
	if err != nil {
		return nil, err
	}
	if req.SamplingRatePct != nil {
		if *req.SamplingRatePct < 0 || *req.SamplingRatePct > 100 {
			return nil, fmt.Errorf("sampling_rate_pct must be between 0 and 100")
		}
		p.SamplingRatePct = *req.SamplingRatePct
	}
	if req.RetentionDays != nil && *req.RetentionDays > 0 {
		p.RetentionDays = *req.RetentionDays
	}
	if req.IngestGBPerDay != nil && *req.IngestGBPerDay >= 0 {
		p.IngestGBPerDay = *req.IngestGBPerDay
	}
	if req.Status != nil {
		p.Status = *req.Status
	}
	if err := s.repo.UpdatePipeline(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *observabilityService) DeletePipeline(id string) error {
	return s.repo.DeletePipeline(id)
}

func (s *observabilityService) CreateAlertRule(req model.CreateObsAlertRuleRequest) (*model.ObservabilityAlertRule, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	sev := req.Severity
	if sev == "" {
		sev = model.ObsSeverityWarning
	}
	dur := req.ForDurationSeconds
	if dur <= 0 {
		dur = 300
	}
	br := req.BurnRateThreshold
	if br <= 0 {
		br = 2.0
	}
	en := true
	if req.Enabled != nil {
		en = *req.Enabled
	}

	rule := &model.ObservabilityAlertRule{
		ID:                 "oar_" + uuid.New().String(),
		WorkspaceID:        ws,
		SLOID:              req.SLOID,
		Name:               strings.TrimSpace(req.Name),
		Severity:           sev,
		ConditionExpr:      strings.TrimSpace(req.ConditionExpr),
		ForDurationSeconds: dur,
		BurnRateThreshold:  br,
		RoutingChannel:     req.RoutingChannel,
		Enabled:            en,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.repo.CreateAlertRule(rule); err != nil {
		return nil, err
	}
	return rule, nil
}

func (s *observabilityService) GetAlertRule(id string) (*model.ObservabilityAlertRule, error) {
	return s.repo.GetAlertRuleByID(id)
}

func (s *observabilityService) ListAlertRules(filter model.ObsAlertRuleFilter) ([]model.ObservabilityAlertRule, int, error) {
	return s.repo.ListAlertRules(filter)
}

func (s *observabilityService) TriggerAlertRule(id string) (*model.ObservabilityAlertRule, error) {
	if err := s.repo.RecordAlertFired(id, time.Now().UTC()); err != nil {
		return nil, err
	}
	return s.repo.GetAlertRuleByID(id)
}

func (s *observabilityService) DeleteAlertRule(id string) error {
	return s.repo.DeleteAlertRule(id)
}

func (s *observabilityService) CreateProbe(req model.CreateSyntheticProbeRequest) (*model.SyntheticProbe, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	pt := req.ProbeType
	if pt == "" {
		pt = model.ProbeTypeHTTP
	}
	regions := strings.TrimSpace(req.Regions)
	if regions == "" {
		regions = "us-east-1,eu-west-1"
	}
	interval := req.IntervalSeconds
	if interval <= 0 {
		interval = 60
	}
	timeout := req.TimeoutMS
	if timeout <= 0 {
		timeout = 5000
	}

	probe := &model.SyntheticProbe{
		ID:              "prb_" + uuid.New().String(),
		WorkspaceID:     ws,
		Name:            strings.TrimSpace(req.Name),
		ProbeType:       pt,
		TargetURL:       strings.TrimSpace(req.TargetURL),
		Regions:         regions,
		IntervalSeconds: interval,
		TimeoutMS:       timeout,
		UptimePct:       100.0,
		Status:          model.ProbeStatusPassing,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateProbe(probe); err != nil {
		return nil, err
	}
	return probe, nil
}

func (s *observabilityService) GetProbe(id string) (*model.SyntheticProbe, error) {
	return s.repo.GetProbeByID(id)
}

func (s *observabilityService) ListProbes(filter model.SyntheticProbeFilter) ([]model.SyntheticProbe, int, error) {
	return s.repo.ListProbes(filter)
}

func (s *observabilityService) RecordProbeCheck(id string, req model.RecordProbeCheckRequest) (*model.SyntheticProbe, error) {
	probe, err := s.repo.GetProbeByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	probe.LastLatencyMS = req.LatencyMS
	if req.UptimePct >= 0 && req.UptimePct <= 100 {
		probe.UptimePct = req.UptimePct
	}
	if req.Status != "" {
		probe.Status = req.Status
	}
	probe.LastCheckedAt = &now
	if err := s.repo.UpdateProbe(probe); err != nil {
		return nil, err
	}
	return probe, nil
}

func (s *observabilityService) DeleteProbe(id string) error {
	return s.repo.DeleteProbe(id)
}

func (s *observabilityService) CreateAnomaly(req model.CreateTraceAnomalyRequest) (*model.TraceAnomaly, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	at := req.AnomalyType
	if at == "" {
		at = model.AnomalyLatencySpike
	}

	anom := &model.TraceAnomaly{
		ID:            "tanm_" + uuid.New().String(),
		WorkspaceID:   ws,
		ServiceName:   strings.TrimSpace(req.ServiceName),
		OperationName: strings.TrimSpace(req.OperationName),
		AnomalyType:   at,
		P99MS:         req.P99MS,
		BaselineP99MS: req.BaselineP99MS,
		TraceID:       req.TraceID,
		Status:        model.TraceAnomalyOpen,
		DetectedAt:    now,
		UpdatedAt:     now,
	}

	if err := s.repo.CreateAnomaly(anom); err != nil {
		return nil, err
	}
	return anom, nil
}

func (s *observabilityService) GetAnomaly(id string) (*model.TraceAnomaly, error) {
	return s.repo.GetAnomalyByID(id)
}

func (s *observabilityService) ListAnomalies(filter model.TraceAnomalyFilter) ([]model.TraceAnomaly, int, error) {
	return s.repo.ListAnomalies(filter)
}

func (s *observabilityService) ResolveAnomaly(id string, req model.ResolveTraceAnomalyRequest) (*model.TraceAnomaly, error) {
	anom, err := s.repo.GetAnomalyByID(id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	anom.Status = model.TraceAnomalyResolved
	anom.Resolution = strings.TrimSpace(req.Resolution)
	anom.ResolvedAt = &now
	if err := s.repo.UpdateAnomaly(anom); err != nil {
		return nil, err
	}
	return anom, nil
}

func (s *observabilityService) DeleteAnomaly(id string) error {
	return s.repo.DeleteAnomaly(id)
}

func (s *observabilityService) GetAnalytics(workspaceID string) (*model.ObservabilityAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetObservabilityAnalytics(workspaceID)
}
