package service

import (
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// BillingService defines business logic for multi-tenant SaaS billing, metering, and entitlements
type BillingService interface {
	CreatePlan(req model.CreateBillingPlanRequest) (*model.BillingPlan, error)
	GetPlan(id string) (*model.BillingPlan, error)
	ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error)
	DeletePlan(id string) error
}

type billingService struct {
	repo repository.BillingRepository
}

// NewBillingService creates a new BillingService
func NewBillingService(repo repository.BillingRepository) BillingService {
	return &billingService{repo: repo}
}

func (s *billingService) CreatePlan(req model.CreateBillingPlanRequest) (*model.BillingPlan, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	tier := req.Tier
	if tier == "" {
		tier = model.BillingTierStarter
	}
	curr := strings.ToUpper(strings.TrimSpace(req.Currency))
	if curr == "" {
		curr = "USD"
	}
	seats := req.IncludedSeats
	if seats == 0 {
		seats = 5
	}
	annual := req.AnnualPriceCents
	if annual == 0 && req.MonthlyPriceCents > 0 {
		annual = req.MonthlyPriceCents * 10
	}

	p := &model.BillingPlan{
		ID:                "bpln_" + uuid.New().String(),
		WorkspaceID:       ws,
		Code:              "PLN-" + strings.ToUpper(uuid.New().String()[:6]),
		Name:              strings.TrimSpace(req.Name),
		Tier:              tier,
		MonthlyPriceCents: req.MonthlyPriceCents,
		AnnualPriceCents:  annual,
		Currency:          curr,
		IncludedSeats:     seats,
		APIQuotaMonthly:   req.APIQuotaMonthly,
		Status:            model.BillingPlanActive,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.repo.CreatePlan(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *billingService) GetPlan(id string) (*model.BillingPlan, error) {
	return s.repo.GetPlanByID(id)
}

func (s *billingService) ListPlans(filter model.BillingPlanFilter) ([]model.BillingPlan, int, error) {
	return s.repo.ListPlans(filter)
}

func (s *billingService) DeletePlan(id string) error {
	return s.repo.DeletePlan(id)
}
