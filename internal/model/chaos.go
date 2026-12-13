package model

import (
	"errors"
	"strings"
	"time"
)

// ChaosFaultType represents the class of fault injected during a chaos experiment
type ChaosFaultType string

const (
	FaultLatencyInjection    ChaosFaultType = "latency_injection"
	FaultPacketLoss          ChaosFaultType = "packet_loss"
	FaultPodKill             ChaosFaultType = "pod_kill"
	FaultCPUStress           ChaosFaultType = "cpu_stress"
	FaultMemoryPressure      ChaosFaultType = "memory_pressure"
	FaultRegionFailover      ChaosFaultType = "region_failover"
	FaultDependencyBlackhole ChaosFaultType = "dependency_blackhole"
)

// ChaosExperimentStatus represents the lifecycle state of a chaos experiment
type ChaosExperimentStatus string

const (
	ChaosExpDraft   ChaosExperimentStatus = "draft"
	ChaosExpRunning ChaosExperimentStatus = "running"
	ChaosExpPassed  ChaosExperimentStatus = "passed"
	ChaosExpFailed  ChaosExperimentStatus = "failed"
	ChaosExpAborted ChaosExperimentStatus = "aborted"
)

// GameDayStatus represents the lifecycle state of a resilience GameDay exercise
type GameDayStatus string

const (
	GameDayPlanned   GameDayStatus = "planned"
	GameDayActive    GameDayStatus = "active"
	GameDayCompleted GameDayStatus = "completed"
)

// ChaosExperiment represents a controlled fault-injection resilience experiment
type ChaosExperiment struct {
	ID                    string                `json:"id"`
	WorkspaceID           string                `json:"workspace_id"`
	Name                  string                `json:"name"`
	TargetService         string                `json:"target_service"`
	Environment           string                `json:"environment"`
	FaultType             ChaosFaultType        `json:"fault_type"`
	BlastRadiusPct        float64               `json:"blast_radius_pct"`
	SteadyStateHypothesis string                `json:"steady_state_hypothesis"`
	AbortCondition        string                `json:"abort_condition,omitempty"`
	DurationSeconds       int                   `json:"duration_seconds"`
	Status                ChaosExperimentStatus `json:"status"`
	ResilienceScore       float64               `json:"resilience_score"`
	Findings              string                `json:"findings,omitempty"`
	Owner                 string                `json:"owner,omitempty"`
	StartedAt             *time.Time            `json:"started_at,omitempty"`
	CompletedAt           *time.Time            `json:"completed_at,omitempty"`
	CreatedAt             time.Time             `json:"created_at"`
	UpdatedAt             time.Time             `json:"updated_at"`
}

// ChaosGameDay represents a scheduled multi-team resilience simulation exercise
type ChaosGameDay struct {
	ID              string        `json:"id"`
	WorkspaceID     string        `json:"workspace_id"`
	Title           string        `json:"title"`
	Scenario        string        `json:"scenario"`
	Lead            string        `json:"lead"`
	ScheduledFor    time.Time     `json:"scheduled_for"`
	Status          GameDayStatus `json:"status"`
	MTTRMinutes     float64       `json:"mttr_minutes"`
	FindingsSummary string        `json:"findings_summary,omitempty"`
	CompletedAt     *time.Time    `json:"completed_at,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

// CreateChaosExperimentRequest is the payload to create a new chaos experiment
type CreateChaosExperimentRequest struct {
	WorkspaceID           string         `json:"workspace_id"`
	Name                  string         `json:"name"`
	TargetService         string         `json:"target_service"`
	Environment           string         `json:"environment"`
	FaultType             ChaosFaultType `json:"fault_type"`
	BlastRadiusPct        float64        `json:"blast_radius_pct"`
	SteadyStateHypothesis string         `json:"steady_state_hypothesis"`
	AbortCondition        string         `json:"abort_condition,omitempty"`
	DurationSeconds       int            `json:"duration_seconds"`
	Owner                 string         `json:"owner,omitempty"`
}

// Validate checks CreateChaosExperimentRequest fields
func (r *CreateChaosExperimentRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return errors.New("experiment name is required")
	}
	if strings.TrimSpace(r.TargetService) == "" {
		return errors.New("target_service is required")
	}
	if r.BlastRadiusPct < 0 || r.BlastRadiusPct > 100 {
		return errors.New("blast_radius_pct must be between 0 and 100")
	}
	return nil
}

// CompleteChaosExperimentRequest is the payload to record the outcome of a chaos experiment
type CompleteChaosExperimentRequest struct {
	Status          ChaosExperimentStatus `json:"status"`
	ResilienceScore float64               `json:"resilience_score"`
	Findings        string                `json:"findings,omitempty"`
}

// CreateChaosGameDayRequest is the payload to schedule a resilience GameDay
type CreateChaosGameDayRequest struct {
	WorkspaceID  string     `json:"workspace_id"`
	Title        string     `json:"title"`
	Scenario     string     `json:"scenario"`
	Lead         string     `json:"lead"`
	ScheduledFor *time.Time `json:"scheduled_for,omitempty"`
}

// Validate checks CreateChaosGameDayRequest fields
func (r *CreateChaosGameDayRequest) Validate() error {
	if strings.TrimSpace(r.Title) == "" {
		return errors.New("gameday title is required")
	}
	if strings.TrimSpace(r.Scenario) == "" {
		return errors.New("gameday scenario is required")
	}
	return nil
}

// CompleteChaosGameDayRequest is the payload to conclude a GameDay with MTTR and findings
type CompleteChaosGameDayRequest struct {
	MTTRMinutes     float64 `json:"mttr_minutes"`
	FindingsSummary string  `json:"findings_summary,omitempty"`
}

// ChaosExperimentFilter filters chaos experiment queries
type ChaosExperimentFilter struct {
	WorkspaceID   string
	TargetService string
	Environment   string
	FaultType     string
	Status        string
	Limit         int
	Offset        int
}

// ChaosGameDayFilter filters GameDay queries
type ChaosGameDayFilter struct {
	WorkspaceID string
	Status      string
	Limit       int
	Offset      int
}

// ChaosAnalytics summarizes workspace resilience testing and GameDay maturity
type ChaosAnalytics struct {
	WorkspaceID             string         `json:"workspace_id"`
	TotalExperiments        int            `json:"total_experiments"`
	PassedExperiments       int            `json:"passed_experiments"`
	FailedExperiments       int            `json:"failed_experiments"`
	AbortedExperiments      int            `json:"aborted_experiments"`
	PassRatePct             float64        `json:"pass_rate_pct"`
	TotalGameDays           int            `json:"total_gamedays"`
	CompletedGameDays       int            `json:"completed_gamedays"`
	AvgGameDayMTTRMinutes   float64        `json:"avg_gameday_mttr_minutes"`
	FaultTypeBreakdown      map[string]int `json:"fault_type_breakdown"`
	ResilienceMaturityIndex float64        `json:"resilience_maturity_index"`
	EvaluatedAt             time.Time      `json:"evaluated_at"`
}
