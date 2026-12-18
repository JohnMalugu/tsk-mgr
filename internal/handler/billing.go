package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// BillingHandler exposes HTTP endpoints for Enterprise Multi-Tenant Billing, Metering & Entitlements
type BillingHandler struct {
	svc service.BillingService
}

// GlobalBillingHandler is the singleton handler instance
var GlobalBillingHandler *BillingHandler

// InitBillingHandler initializes the global BillingHandler singleton
func InitBillingHandler(svc service.BillingService) {
	GlobalBillingHandler = &BillingHandler{svc: svc}
}

func getBillWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeBillJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeBillError(w http.ResponseWriter, status int, msg string) {
	writeBillJSON(w, status, map[string]string{"error": msg})
}

func parseBillPagination(r *http.Request) (int, int) {
	limit := 50
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	return limit, offset
}

// HandleCreatePlan handles POST /v2/billing/plans
func (h *BillingHandler) HandleCreatePlan(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBillingPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBillWorkspaceID(r)
	}
	p, err := h.svc.CreatePlan(req)
	if err != nil {
		writeBillError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeBillJSON(w, http.StatusCreated, p)
}

// HandleListPlans handles GET /v2/billing/plans
func (h *BillingHandler) HandleListPlans(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBillPagination(r)
	filter := model.BillingPlanFilter{
		WorkspaceID: getBillWorkspaceID(r),
		Tier:        r.URL.Query().Get("tier"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	plans, total, err := h.svc.ListPlans(filter)
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, map[string]any{
		"plans":  plans,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetPlan handles GET /v2/billing/plans/{id}
func (h *BillingHandler) HandleGetPlan(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPlan(id)
	if err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, p)
}

// HandleDeletePlan handles DELETE /v2/billing/plans/{id}
func (h *BillingHandler) HandleDeletePlan(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePlan(id); err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
