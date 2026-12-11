package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// APIGatewayService defines business logic for API routes, API keys, traffic telemetry, and analytics
type APIGatewayService interface {
	CreateRoute(req model.CreateAPIRouteRequest) (*model.APIRoute, error)
	GetRoute(id string) (*model.APIRoute, error)
	ListRoutes(filter model.APIRouteFilter) ([]model.APIRoute, int, error)
	UpdateRoute(id string, req model.UpdateAPIRouteRequest) (*model.APIRoute, error)
	DeleteRoute(id string) error

	IssueAPIKey(req model.CreateAPIKeyRequest) (*model.APIKey, error)
	GetAPIKey(id string) (*model.APIKey, error)
	ListAPIKeys(filter model.APIKeyFilter) ([]model.APIKey, int, error)
	RevokeAPIKey(id string) (*model.APIKey, error)
	DeleteAPIKey(id string) error

	RecordTraffic(req model.RecordGatewayTrafficRequest) (*model.GatewayTrafficEvent, error)
	ListTraffic(filter model.GatewayTrafficFilter) ([]model.GatewayTrafficEvent, int, error)

	GetAnalytics(workspaceID string) (*model.APIGatewayAnalytics, error)
}

type apiGatewayService struct {
	repo repository.APIGatewayRepository
}

// NewAPIGatewayService creates a new APIGatewayService
func NewAPIGatewayService(repo repository.APIGatewayRepository) APIGatewayService {
	return &apiGatewayService{repo: repo}
}

func (s *apiGatewayService) CreateRoute(req model.CreateAPIRouteRequest) (*model.APIRoute, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	methods := strings.TrimSpace(req.Methods)
	if methods == "" {
		methods = "GET,POST"
	}
	authMode := req.AuthMode
	if authMode == "" {
		authMode = model.GatewayAuthAPIKey
	}
	rpm := req.RateLimitRPM
	if rpm == 0 {
		rpm = 600
	}
	timeoutMS := req.TimeoutMS
	if timeoutMS <= 0 {
		timeoutMS = 5000
	}

	route := &model.APIRoute{
		ID:                    "gwrt_" + uuid.New().String(),
		WorkspaceID:           ws,
		PathPattern:           strings.TrimSpace(req.PathPattern),
		UpstreamURL:           strings.TrimSpace(req.UpstreamURL),
		Methods:               methods,
		AuthMode:              authMode,
		RateLimitRPM:          rpm,
		TimeoutMS:             timeoutMS,
		CircuitBreakerEnabled: req.CircuitBreakerEnabled,
		Status:                model.APIRouteActive,
		Owner:                 req.Owner,
		CreatedAt:             now,
		UpdatedAt:             now,
	}

	if err := s.repo.CreateRoute(route); err != nil {
		return nil, err
	}
	return route, nil
}

func (s *apiGatewayService) GetRoute(id string) (*model.APIRoute, error) {
	return s.repo.GetRouteByID(id)
}

func (s *apiGatewayService) ListRoutes(filter model.APIRouteFilter) ([]model.APIRoute, int, error) {
	return s.repo.ListRoutes(filter)
}

func (s *apiGatewayService) UpdateRoute(id string, req model.UpdateAPIRouteRequest) (*model.APIRoute, error) {
	rt, err := s.repo.GetRouteByID(id)
	if err != nil {
		return nil, err
	}
	if req.UpstreamURL != nil {
		rt.UpstreamURL = strings.TrimSpace(*req.UpstreamURL)
	}
	if req.Methods != nil {
		rt.Methods = strings.TrimSpace(*req.Methods)
	}
	if req.AuthMode != nil {
		rt.AuthMode = *req.AuthMode
	}
	if req.RateLimitRPM != nil {
		if *req.RateLimitRPM < 0 {
			return nil, fmt.Errorf("rate_limit_rpm cannot be negative")
		}
		rt.RateLimitRPM = *req.RateLimitRPM
	}
	if req.TimeoutMS != nil && *req.TimeoutMS > 0 {
		rt.TimeoutMS = *req.TimeoutMS
	}
	if req.CircuitBreakerEnabled != nil {
		rt.CircuitBreakerEnabled = *req.CircuitBreakerEnabled
	}
	if req.Status != nil {
		rt.Status = *req.Status
	}
	if req.Owner != nil {
		rt.Owner = *req.Owner
	}

	if err := s.repo.UpdateRoute(rt); err != nil {
		return nil, err
	}
	return rt, nil
}

func (s *apiGatewayService) DeleteRoute(id string) error {
	return s.repo.DeleteRoute(id)
}

func generateSecureAPIKey() (rawKey, prefix, hash string, err error) {
	buf := make([]byte, 24)
	if _, err = rand.Read(buf); err != nil {
		return "", "", "", err
	}
	secret := hex.EncodeToString(buf)
	rawKey = "ak_live_" + secret
	prefix = rawKey[:14]
	sum := sha256.Sum256([]byte(rawKey))
	hash = hex.EncodeToString(sum[:])
	return rawKey, prefix, hash, nil
}

func (s *apiGatewayService) IssueAPIKey(req model.CreateAPIKeyRequest) (*model.APIKey, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	rawKey, prefix, hash, err := generateSecureAPIKey()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	rpm := req.RateLimitRPM
	if rpm == 0 {
		rpm = 600
	}

	var expiresAt *time.Time
	if req.ExpiresInDay > 0 {
		t := now.AddDate(0, 0, req.ExpiresInDay)
		expiresAt = &t
	}

	key := &model.APIKey{
		ID:           "gwk_" + uuid.New().String(),
		WorkspaceID:  ws,
		Name:         strings.TrimSpace(req.Name),
		KeyPrefix:    prefix,
		KeyHash:      hash,
		RawKey:       rawKey,
		Owner:        req.Owner,
		Scopes:       req.Scopes,
		RateLimitRPM: rpm,
		Status:       model.APIKeyActive,
		ExpiresAt:    expiresAt,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateAPIKey(key); err != nil {
		return nil, err
	}
	return key, nil
}

func (s *apiGatewayService) GetAPIKey(id string) (*model.APIKey, error) {
	return s.repo.GetAPIKeyByID(id)
}

func (s *apiGatewayService) ListAPIKeys(filter model.APIKeyFilter) ([]model.APIKey, int, error) {
	return s.repo.ListAPIKeys(filter)
}

func (s *apiGatewayService) RevokeAPIKey(id string) (*model.APIKey, error) {
	key, err := s.repo.GetAPIKeyByID(id)
	if err != nil {
		return nil, err
	}
	key.Status = model.APIKeyRevoked
	if err := s.repo.UpdateAPIKey(key); err != nil {
		return nil, err
	}
	return key, nil
}

func (s *apiGatewayService) DeleteAPIKey(id string) error {
	return s.repo.DeleteAPIKey(id)
}

func (s *apiGatewayService) RecordTraffic(req model.RecordGatewayTrafficRequest) (*model.GatewayTrafficEvent, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	rt, err := s.repo.GetRouteByID(req.RouteID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = rt.WorkspaceID
	}

	ev := &model.GatewayTrafficEvent{
		ID:          "gwt_" + uuid.New().String(),
		WorkspaceID: ws,
		RouteID:     rt.ID,
		APIKeyID:    req.APIKeyID,
		StatusCode:  req.StatusCode,
		LatencyMS:   req.LatencyMS,
		Throttled:   req.Throttled || req.StatusCode == 429,
		ClientIP:    req.ClientIP,
		RecordedAt:  now,
	}

	if err := s.repo.RecordTrafficEvent(ev); err != nil {
		return nil, err
	}

	if req.APIKeyID != "" {
		_ = s.repo.TouchAPIKeyLastUsed(req.APIKeyID, now)
	}

	return ev, nil
}

func (s *apiGatewayService) ListTraffic(filter model.GatewayTrafficFilter) ([]model.GatewayTrafficEvent, int, error) {
	return s.repo.ListTrafficEvents(filter)
}

func (s *apiGatewayService) GetAnalytics(workspaceID string) (*model.APIGatewayAnalytics, error) {
	if workspaceID == "" {
		workspaceID = "ws_1"
	}
	return s.repo.GetGatewayAnalytics(workspaceID)
}
