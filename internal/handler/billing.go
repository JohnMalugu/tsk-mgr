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

// HandleRecordUsage handles POST /v2/billing/usage
func (h *BillingHandler) HandleRecordUsage(w http.ResponseWriter, r *http.Request) {
	var req model.RecordUsageMeterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBillWorkspaceID(r)
	}
	ev, err := h.svc.RecordUsage(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusCreated, ev)
}

// HandleListUsage handles GET /v2/billing/usage
func (h *BillingHandler) HandleListUsage(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBillPagination(r)
	filter := model.UsageMeterFilter{
		WorkspaceID:    getBillWorkspaceID(r),
		SubscriptionID: r.URL.Query().Get("subscription_id"),
		MetricKey:      r.URL.Query().Get("metric_key"),
		Limit:          limit,
		Offset:         offset,
	}
	events, total, err := h.svc.ListUsage(filter)
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, map[string]any{
		"usage_events": events,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleCreateEntitlement handles POST /v2/billing/entitlements
func (h *BillingHandler) HandleCreateEntitlement(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEntitlementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBillWorkspaceID(r)
	}
	e, err := h.svc.CreateEntitlement(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusCreated, e)
}

// HandleListEntitlements handles GET /v2/billing/entitlements
func (h *BillingHandler) HandleListEntitlements(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBillPagination(r)
	filter := model.EntitlementFilter{
		WorkspaceID:    getBillWorkspaceID(r),
		SubscriptionID: r.URL.Query().Get("subscription_id"),
		FeatureKey:     r.URL.Query().Get("feature_key"),
		Limit:          limit,
		Offset:         offset,
	}
	items, total, err := h.svc.ListEntitlements(filter)
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, map[string]any{
		"entitlements": items,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleConsumeEntitlement handles POST /v2/billing/entitlements/{id}/consume
func (h *BillingHandler) HandleConsumeEntitlement(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ConsumeEntitlementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	e, err := h.svc.ConsumeEntitlement(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(err.Error(), "quota exceeded") {
			status = http.StatusTooManyRequests
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, e)
}

// HandleDeleteEntitlement handles DELETE /v2/billing/entitlements/{id}
func (h *BillingHandler) HandleDeleteEntitlement(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteEntitlement(id); err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateAdjustment handles POST /v2/billing/adjustments
func (h *BillingHandler) HandleCreateAdjustment(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBillingAdjustmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBillError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBillWorkspaceID(r)
	}
	adj, err := h.svc.CreateAdjustment(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeBillError(w, status, err.Error())
		return
	}
	writeBillJSON(w, http.StatusCreated, adj)
}

// HandleListAdjustments handles GET /v2/billing/adjustments
func (h *BillingHandler) HandleListAdjustments(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBillPagination(r)
	filter := model.BillingAdjustmentFilter{
		WorkspaceID:    getBillWorkspaceID(r),
		SubscriptionID: r.URL.Query().Get("subscription_id"),
		AdjustmentType: r.URL.Query().Get("adjustment_type"),
		Limit:          limit,
		Offset:         offset,
	}
	items, total, err := h.svc.ListAdjustments(filter)
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, map[string]any{
		"adjustments": items,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleDeleteAdjustment handles DELETE /v2/billing/adjustments/{id}
func (h *BillingHandler) HandleDeleteAdjustment(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAdjustment(id); err != nil {
		writeBillError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/billing/analytics
func (h *BillingHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getBillWorkspaceID(r))
	if err != nil {
		writeBillError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBillJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/billing/* routes
func (h *BillingHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/billing")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/plans":
		switch r.Method {
		case http.MethodGet:
			h.HandleListPlans(w, r)
		case http.MethodPost:
			h.HandleCreatePlan(w, r)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/plans/"):
		id := strings.TrimPrefix(path, "/plans/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPlan(w, r, id)
		case http.MethodDelete:
			h.HandleDeletePlan(w, r, id)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/subscriptions":
		switch r.Method {
		case http.MethodGet:
			h.HandleListSubscriptions(w, r)
		case http.MethodPost:
			h.HandleCreateSubscription(w, r)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/subscriptions/"):
		rest := strings.TrimPrefix(path, "/subscriptions/")
		if strings.HasSuffix(rest, "/cancel") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/cancel")
			h.HandleCancelSubscription(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetSubscription(w, r, rest)
		case http.MethodPut:
			h.HandleUpdateSubscription(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteSubscription(w, r, rest)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/usage":
		switch r.Method {
		case http.MethodGet:
			h.HandleListUsage(w, r)
		case http.MethodPost:
			h.HandleRecordUsage(w, r)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/entitlements":
		switch r.Method {
		case http.MethodGet:
			h.HandleListEntitlements(w, r)
		case http.MethodPost:
			h.HandleCreateEntitlement(w, r)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/entitlements/"):
		rest := strings.TrimPrefix(path, "/entitlements/")
		if strings.HasSuffix(rest, "/consume") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/consume")
			h.HandleConsumeEntitlement(w, r, id)
			return
		}
		if r.Method == http.MethodDelete {
			h.HandleDeleteEntitlement(w, r, rest)
			return
		}
		writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		return

	case path == "/adjustments":
		switch r.Method {
		case http.MethodGet:
			h.HandleListAdjustments(w, r)
		case http.MethodPost:
			h.HandleCreateAdjustment(w, r)
		default:
			writeBillError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/adjustments/") && r.Method == http.MethodDelete:
		id := strings.TrimPrefix(path, "/adjustments/")
		h.HandleDeleteAdjustment(w, r, id)
		return
	}

	writeBillError(w, http.StatusNotFound, "billing route not found")
}
