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

var (
	_ = strconv.Atoi
	_ = strings.TrimPrefix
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

// Stakeholders & Engagements stubs
func (h *RelationshipHandler) ListStakeholders(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) CreateStakeholder(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) GetStakeholderByID(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) UpdateStakeholder(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) DeleteStakeholder(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) ListEngagements(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) LogEngagement(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) GetEngagementByID(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) DeleteEngagement(w http.ResponseWriter, r *http.Request, id string) {}

// Commitments & Analytics stubs
func (h *RelationshipHandler) ListCommitments(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) CreateCommitment(w http.ResponseWriter, r *http.Request) {}
func (h *RelationshipHandler) GetCommitmentByID(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) UpdateCommitment(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) DeleteCommitment(w http.ResponseWriter, r *http.Request, id string) {}
func (h *RelationshipHandler) GetRelationshipAnalytics(w http.ResponseWriter, r *http.Request) {}

// ServeHTTP stub
func (h *RelationshipHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	writeBRMError(w, http.StatusNotFound, "route not found")
}
