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

// StrategyHandler exposes HTTP endpoints for ITIL 4 Strategy Management
type StrategyHandler struct {
	svc service.StrategyService
}

// GlobalStrategyHandler is the singleton handler instance
var GlobalStrategyHandler *StrategyHandler

// InitStrategyHandler initializes the global StrategyHandler singleton
func InitStrategyHandler(svc service.StrategyService) {
	GlobalStrategyHandler = &StrategyHandler{svc: svc}
}

// NewStrategyHandler creates a new StrategyHandler instance
func NewStrategyHandler(svc service.StrategyService) *StrategyHandler {
	return &StrategyHandler{svc: svc}
}

func getStrategyWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getStrategyUser(r *http.Request) string {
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

func writeStrategyJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeStrategyError(w http.ResponseWriter, status int, msg string) {
	writeStrategyJSON(w, status, map[string]string{"error": msg})
}

func handleStrategyError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrStrategyPillarNotFound):
		writeStrategyError(w, http.StatusNotFound, "strategic pillar not found")
	case errors.Is(err, service.ErrStrategyPillarCodeConflict):
		writeStrategyError(w, http.StatusConflict, "strategic pillar with this code already exists in workspace")
	case errors.Is(err, service.ErrStrategyObjectiveNotFound):
		writeStrategyError(w, http.StatusNotFound, "strategic objective not found")
	case errors.Is(err, service.ErrStrategyObjCodeConflict):
		writeStrategyError(w, http.StatusConflict, "strategic objective with this code already exists in workspace")
	case errors.Is(err, service.ErrStrategyInitiativeNotFound):
		writeStrategyError(w, http.StatusNotFound, "strategic initiative not found")
	default:
		writeStrategyError(w, http.StatusBadRequest, err.Error())
	}
}

// ListPillars handles GET /v2/strategy/pillars
func (h *StrategyHandler) ListPillars(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.StrategicPillarFilter{
		WorkspaceID: getStrategyWorkspaceID(r),
		Category:    q.Get("category"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	pillars, total, err := h.svc.ListPillars(r.Context(), filter)
	if err != nil {
		handleStrategyError(w, err)
		return
	}

	writeStrategyJSON(w, http.StatusOK, map[string]interface{}{
		"pillars": pillars,
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
	})
}

// CreatePillar handles POST /v2/strategy/pillars
func (h *StrategyHandler) CreatePillar(w http.ResponseWriter, r *http.Request) {
	var req model.CreateStrategicPillarRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getStrategyUser(r)
	}

	p, err := h.svc.CreatePillar(r.Context(), getStrategyWorkspaceID(r), req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusCreated, p)
}

// GetPillarByID handles GET /v2/strategy/pillars/{id}
func (h *StrategyHandler) GetPillarByID(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPillarByID(r.Context(), id)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, p)
}

// UpdatePillar handles PUT /v2/strategy/pillars/{id}
func (h *StrategyHandler) UpdatePillar(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateStrategicPillarRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p, err := h.svc.UpdatePillar(r.Context(), id, req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, p)
}

// DeletePillar handles DELETE /v2/strategy/pillars/{id}
func (h *StrategyHandler) DeletePillar(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePillar(r.Context(), id); err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, map[string]string{"message": "strategic pillar deleted"})
}

// ListObjectives handles GET /v2/strategy/objectives
func (h *StrategyHandler) ListObjectives(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.StrategicObjectiveFilter{
		WorkspaceID: getStrategyWorkspaceID(r),
		PillarID:    q.Get("pillar_id"),
		Priority:    q.Get("priority"),
		Status:      q.Get("status"),
		OwnerID:     q.Get("owner_id"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	objectives, total, err := h.svc.ListObjectives(r.Context(), filter)
	if err != nil {
		handleStrategyError(w, err)
		return
	}

	writeStrategyJSON(w, http.StatusOK, map[string]interface{}{
		"objectives": objectives,
		"total":      total,
		"limit":      filter.Limit,
		"offset":     filter.Offset,
	})
}

// CreateObjective handles POST /v2/strategy/objectives
func (h *StrategyHandler) CreateObjective(w http.ResponseWriter, r *http.Request) {
	var req model.CreateStrategicObjectiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getStrategyUser(r)
	}

	o, err := h.svc.CreateObjective(r.Context(), getStrategyWorkspaceID(r), req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusCreated, o)
}

// GetObjectiveByID handles GET /v2/strategy/objectives/{id}
func (h *StrategyHandler) GetObjectiveByID(w http.ResponseWriter, r *http.Request, id string) {
	o, err := h.svc.GetObjectiveByID(r.Context(), id)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, o)
}

// UpdateObjective handles PUT /v2/strategy/objectives/{id}
func (h *StrategyHandler) UpdateObjective(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateStrategicObjectiveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	o, err := h.svc.UpdateObjective(r.Context(), id, req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, o)
}

// DeleteObjective handles DELETE /v2/strategy/objectives/{id}
func (h *StrategyHandler) DeleteObjective(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteObjective(r.Context(), id); err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, map[string]string{"message": "strategic objective deleted"})
}

// ListInitiatives handles GET /v2/strategy/initiatives
func (h *StrategyHandler) ListInitiatives(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.StrategicInitiativeFilter{
		WorkspaceID: getStrategyWorkspaceID(r),
		ObjectiveID: q.Get("objective_id"),
		Status:      q.Get("status"),
		LeadID:      q.Get("lead_id"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	initiatives, total, err := h.svc.ListInitiatives(r.Context(), filter)
	if err != nil {
		handleStrategyError(w, err)
		return
	}

	writeStrategyJSON(w, http.StatusOK, map[string]interface{}{
		"initiatives": initiatives,
		"total":       total,
		"limit":       filter.Limit,
		"offset":      filter.Offset,
	})
}

// CreateInitiative handles POST /v2/strategy/initiatives
func (h *StrategyHandler) CreateInitiative(w http.ResponseWriter, r *http.Request) {
	var req model.CreateStrategicInitiativeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.LeadID == "" {
		req.LeadID = getStrategyUser(r)
	}

	init, err := h.svc.CreateInitiative(r.Context(), getStrategyWorkspaceID(r), req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusCreated, init)
}

// GetInitiativeByID handles GET /v2/strategy/initiatives/{id}
func (h *StrategyHandler) GetInitiativeByID(w http.ResponseWriter, r *http.Request, id string) {
	init, err := h.svc.GetInitiativeByID(r.Context(), id)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, init)
}

// UpdateInitiative handles PUT /v2/strategy/initiatives/{id}
func (h *StrategyHandler) UpdateInitiative(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateStrategicInitiativeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStrategyError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	init, err := h.svc.UpdateInitiative(r.Context(), id, req)
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, init)
}

// DeleteInitiative handles DELETE /v2/strategy/initiatives/{id}
func (h *StrategyHandler) DeleteInitiative(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteInitiative(r.Context(), id); err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, map[string]string{"message": "strategic initiative deleted"})
}

// GetStrategyAnalytics handles GET /v2/strategy/analytics
func (h *StrategyHandler) GetStrategyAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetStrategyAnalytics(r.Context(), getStrategyWorkspaceID(r))
	if err != nil {
		handleStrategyError(w, err)
		return
	}
	writeStrategyJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/strategy/* HTTP requests
func (h *StrategyHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/strategy")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetStrategyAnalytics(w, r)
			return
		}
		writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "pillars":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListPillars(w, r)
			case http.MethodPost:
				h.CreatePillar(w, r)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetPillarByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdatePillar(w, r, id)
			case http.MethodDelete:
				h.DeletePillar(w, r, id)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "objectives":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListObjectives(w, r)
			case http.MethodPost:
				h.CreateObjective(w, r)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetObjectiveByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateObjective(w, r, id)
			case http.MethodDelete:
				h.DeleteObjective(w, r, id)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "initiatives":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListInitiatives(w, r)
			case http.MethodPost:
				h.CreateInitiative(w, r)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetInitiativeByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateInitiative(w, r, id)
			case http.MethodDelete:
				h.DeleteInitiative(w, r, id)
			default:
				writeStrategyError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
	}

	writeStrategyError(w, http.StatusNotFound, "route not found")
}
