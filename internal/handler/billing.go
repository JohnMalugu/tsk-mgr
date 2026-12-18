package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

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

// HandleCreateSubscription handles POST /v2/billing/subscriptions
func (h *BillingHandler) HandleCreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBillWorkspaceID(r)
	}
	sub, err := h.svc.CreateSubscription(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusCreated, sub)
}

// HandleListSubscriptions handles GET /v2/billing/subscriptions
func (h *BillingHandler) HandleListSubscriptions(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBillPagination(r)
	filter := model.SubscriptionFilter{
		WorkspaceID: getBillWorkspaceID(r),
		PlanID:      r.URL.Query().Get("plan_id"),
		TenantID:    r.URL.Query().Get("tenant_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	subs, total, err := h.svc.ListSubscriptions(filter)
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, map[string]any{
		"subscriptions": subs,
		"total":         total,
		"limit":         limit,
		"offset":        offset,
	})
}

// HandleGetSubscription handles GET /v2/billing/subscriptions/{id}
func (h *BillingHandler) HandleGetSubscription(w http.ResponseWriter, r *http.Request, id string) {
	sub, err := h.svc.GetSubscription(id)
	if err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, sub)
}

// HandleUpdateSubscription handles PUT /v2/billing/subscriptions/{id}
func (h *BillingHandler) HandleUpdateSubscription(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSubscriptionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	sub, err := h.svc.UpdateSubscription(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, sub)
}

// HandleCancelSubscription handles POST /v2/billing/subscriptions/{id}/cancel
func (h *BillingHandler) HandleCancelSubscription(w http.ResponseWriter, r *http.Request, id string) {
	sub, err := h.svc.CancelSubscription(id)
	if err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, sub)
}

// HandleDeleteSubscription handles DELETE /v2/billing/subscriptions/{id}
func (h *BillingHandler) HandleDeleteSubscription(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSubscription(id); err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
