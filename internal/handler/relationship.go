package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// RelationshipHandler exposes HTTP endpoints for ITIL Business Relationship Management (BRM)
type RelationshipHandler struct {
	svc service.RelationshipService
}

// GlobalRelationshipHandler is the singleton handler instance
var GlobalRelationshipHandler *RelationshipHandler

// InitRelationshipHandler initializes the global RelationshipHandler singleton
func InitRelationshipHandler(svc service.RelationshipService) {
	GlobalRelationshipHandler = &RelationshipHandler{svc: svc}
}

// NewRelationshipHandler creates a new RelationshipHandler instance
func NewRelationshipHandler(svc service.RelationshipService) *RelationshipHandler {
	return &RelationshipHandler{svc: svc}
}

func getBRMWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getBRMUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	if uid := r.URL.Query().Get("user_id"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeBRMJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeBRMError(w http.ResponseWriter, status int, msg string) {
	writeBRMJSON(w, status, map[string]string{"error": msg})
}

func handleBRMError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrBRMAccountNotFound):
		writeBRMError(w, http.StatusNotFound, "relationship account not found")
	case errors.Is(err, service.ErrBRMAccountCodeConflict):
		writeBRMError(w, http.StatusConflict, "relationship account with this code already exists in workspace")
	case errors.Is(err, service.ErrBRMStakeholderNotFound):
		writeBRMError(w, http.StatusNotFound, "relationship stakeholder not found")
	case errors.Is(err, service.ErrBRMEngagementNotFound):
		writeBRMError(w, http.StatusNotFound, "relationship engagement not found")
	case errors.Is(err, service.ErrBRMCommitmentNotFound):
		writeBRMError(w, http.StatusNotFound, "relationship commitment not found")
	default:
		writeBRMError(w, http.StatusBadRequest, err.Error())
	}
}

// ListAccounts handles GET /v2/relationships/accounts
func (h *RelationshipHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.BRMAccountFilter{
		WorkspaceID:  getBRMWorkspaceID(r),
		AccountType:  q.Get("account_type"),
		Tier:         q.Get("tier"),
		HealthStatus: q.Get("health_status"),
		BRMOwnerID:   q.Get("brm_owner_id"),
		Search:       q.Get("search"),
		Limit:        limit,
		Offset:       offset,
	}

	accounts, total, err := h.svc.ListAccounts(r.Context(), filter)
	if err != nil {
		handleBRMError(w, err)
		return
	}

	writeBRMJSON(w, http.StatusOK, map[string]interface{}{
		"accounts": accounts,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

// CreateAccount handles POST /v2/relationships/accounts
func (h *RelationshipHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBRMAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.BRMOwnerID == "" {
		req.BRMOwnerID = getBRMUser(r)
	}

	acc, err := h.svc.CreateAccount(r.Context(), getBRMWorkspaceID(r), req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusCreated, acc)
}

// GetAccountByID handles GET /v2/relationships/accounts/{id}
func (h *RelationshipHandler) GetAccountByID(w http.ResponseWriter, r *http.Request, id string) {
	acc, err := h.svc.GetAccountByID(r.Context(), id)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, acc)
}

// UpdateAccount handles PUT /v2/relationships/accounts/{id}
func (h *RelationshipHandler) UpdateAccount(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBRMAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	acc, err := h.svc.UpdateAccount(r.Context(), id, req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, acc)
}

// DeleteAccount handles DELETE /v2/relationships/accounts/{id}
func (h *RelationshipHandler) DeleteAccount(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAccount(r.Context(), id); err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, map[string]string{"message": "relationship account deleted"})
}

// ListStakeholders handles GET /v2/relationships/stakeholders
func (h *RelationshipHandler) ListStakeholders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.BRMStakeholderFilter{
		WorkspaceID:    getBRMWorkspaceID(r),
		AccountID:      q.Get("account_id"),
		InfluenceLevel: q.Get("influence_level"),
		Sentiment:      q.Get("sentiment"),
		Search:         q.Get("search"),
		Limit:          limit,
		Offset:         offset,
	}

	stakeholders, total, err := h.svc.ListStakeholders(r.Context(), filter)
	if err != nil {
		handleBRMError(w, err)
		return
	}

	writeBRMJSON(w, http.StatusOK, map[string]interface{}{
		"stakeholders": stakeholders,
		"total":        total,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// CreateStakeholder handles POST /v2/relationships/stakeholders
func (h *RelationshipHandler) CreateStakeholder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBRMStakeholderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	st, err := h.svc.CreateStakeholder(r.Context(), getBRMWorkspaceID(r), req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusCreated, st)
}

// GetStakeholderByID handles GET /v2/relationships/stakeholders/{id}
func (h *RelationshipHandler) GetStakeholderByID(w http.ResponseWriter, r *http.Request, id string) {
	st, err := h.svc.GetStakeholderByID(r.Context(), id)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, st)
}

// UpdateStakeholder handles PUT /v2/relationships/stakeholders/{id}
func (h *RelationshipHandler) UpdateStakeholder(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBRMStakeholderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	st, err := h.svc.UpdateStakeholder(r.Context(), id, req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, st)
}

// DeleteStakeholder handles DELETE /v2/relationships/stakeholders/{id}
func (h *RelationshipHandler) DeleteStakeholder(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteStakeholder(r.Context(), id); err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, map[string]string{"message": "relationship stakeholder deleted"})
}

// ListEngagements handles GET /v2/relationships/engagements
func (h *RelationshipHandler) ListEngagements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.BRMEngagementFilter{
		WorkspaceID:    getBRMWorkspaceID(r),
		AccountID:      q.Get("account_id"),
		EngagementType: q.Get("engagement_type"),
		Limit:          limit,
		Offset:         offset,
	}

	engagements, total, err := h.svc.ListEngagements(r.Context(), filter)
	if err != nil {
		handleBRMError(w, err)
		return
	}

	writeBRMJSON(w, http.StatusOK, map[string]interface{}{
		"engagements": engagements,
		"total":       total,
		"limit":       filter.Limit,
		"offset":      filter.Offset,
	})
}

// LogEngagement handles POST /v2/relationships/engagements
func (h *RelationshipHandler) LogEngagement(w http.ResponseWriter, r *http.Request) {
	var req model.LogBRMEngagementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ConductedBy == "" {
		req.ConductedBy = getBRMUser(r)
	}

	eng, err := h.svc.LogEngagement(r.Context(), getBRMWorkspaceID(r), req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusCreated, eng)
}

// GetEngagementByID handles GET /v2/relationships/engagements/{id}
func (h *RelationshipHandler) GetEngagementByID(w http.ResponseWriter, r *http.Request, id string) {
	eng, err := h.svc.GetEngagementByID(r.Context(), id)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, eng)
}

// DeleteEngagement handles DELETE /v2/relationships/engagements/{id}
func (h *RelationshipHandler) DeleteEngagement(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteEngagement(r.Context(), id); err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, map[string]string{"message": "relationship engagement deleted"})
}

// ListCommitments handles GET /v2/relationships/commitments
func (h *RelationshipHandler) ListCommitments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.BRMCommitmentFilter{
		WorkspaceID:  getBRMWorkspaceID(r),
		AccountID:    q.Get("account_id"),
		EngagementID: q.Get("engagement_id"),
		Priority:     q.Get("priority"),
		Status:       q.Get("status"),
		OwnerID:      q.Get("owner_id"),
		Limit:        limit,
		Offset:       offset,
	}

	commitments, total, err := h.svc.ListCommitments(r.Context(), filter)
	if err != nil {
		handleBRMError(w, err)
		return
	}

	writeBRMJSON(w, http.StatusOK, map[string]interface{}{
		"commitments": commitments,
		"total":       total,
		"limit":       filter.Limit,
		"offset":      filter.Offset,
	})
}

// CreateCommitment handles POST /v2/relationships/commitments
func (h *RelationshipHandler) CreateCommitment(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBRMCommitmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getBRMUser(r)
	}

	cm, err := h.svc.CreateCommitment(r.Context(), getBRMWorkspaceID(r), req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusCreated, cm)
}

// GetCommitmentByID handles GET /v2/relationships/commitments/{id}
func (h *RelationshipHandler) GetCommitmentByID(w http.ResponseWriter, r *http.Request, id string) {
	cm, err := h.svc.GetCommitmentByID(r.Context(), id)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, cm)
}

// UpdateCommitment handles PUT /v2/relationships/commitments/{id}
func (h *RelationshipHandler) UpdateCommitment(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBRMCommitmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBRMError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cm, err := h.svc.UpdateCommitment(r.Context(), id, req)
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, cm)
}

// DeleteCommitment handles DELETE /v2/relationships/commitments/{id}
func (h *RelationshipHandler) DeleteCommitment(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCommitment(r.Context(), id); err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, map[string]string{"message": "relationship commitment deleted"})
}

// GetRelationshipAnalytics handles GET /v2/relationships/analytics
func (h *RelationshipHandler) GetRelationshipAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetRelationshipAnalytics(r.Context(), getBRMWorkspaceID(r))
	if err != nil {
		handleBRMError(w, err)
		return
	}
	writeBRMJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/relationships/* HTTP requests
func (h *RelationshipHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/relationships")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetRelationshipAnalytics(w, r)
			return
		}
		writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "accounts":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListAccounts(w, r)
			case http.MethodPost:
				h.CreateAccount(w, r)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetAccountByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateAccount(w, r, id)
			case http.MethodDelete:
				h.DeleteAccount(w, r, id)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "stakeholders":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListStakeholders(w, r)
			case http.MethodPost:
				h.CreateStakeholder(w, r)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetStakeholderByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateStakeholder(w, r, id)
			case http.MethodDelete:
				h.DeleteStakeholder(w, r, id)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "engagements":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListEngagements(w, r)
			case http.MethodPost:
				h.LogEngagement(w, r)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetEngagementByID(w, r, id)
			case http.MethodDelete:
				h.DeleteEngagement(w, r, id)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "commitments":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListCommitments(w, r)
			case http.MethodPost:
				h.CreateCommitment(w, r)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetCommitmentByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateCommitment(w, r, id)
			case http.MethodDelete:
				h.DeleteCommitment(w, r, id)
			default:
				writeBRMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
	}

	writeBRMError(w, http.StatusNotFound, "route not found")
}
