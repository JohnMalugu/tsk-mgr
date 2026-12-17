package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// DRHandler exposes HTTP endpoints for Enterprise Multi-Region Disaster Recovery & Failover Orchestration
type DRHandler struct {
	svc service.DRService
}

// GlobalDRHandler is the singleton handler instance
var GlobalDRHandler *DRHandler

// InitDRHandler initializes the global DRHandler singleton
func InitDRHandler(svc service.DRService) {
	GlobalDRHandler = &DRHandler{svc: svc}
}

func getDRWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeDRJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeDRError(w http.ResponseWriter, status int, msg string) {
	writeDRJSON(w, status, map[string]string{"error": msg})
}

func parseDRPagination(r *http.Request) (int, int) {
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

// HandleCreatePlan handles POST /v2/dr/plans
func (h *DRHandler) HandleCreatePlan(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFailoverPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDRWorkspaceID(r)
	}
	p, err := h.svc.CreatePlan(req)
	if err != nil {
		writeDRError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeDRJSON(w, http.StatusCreated, p)
}

// HandleListPlans handles GET /v2/dr/plans
func (h *DRHandler) HandleListPlans(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDRPagination(r)
	filter := model.FailoverPlanFilter{
		WorkspaceID: getDRWorkspaceID(r),
		Tier:        r.URL.Query().Get("tier"),
		Status:      r.URL.Query().Get("status"),
		Search:      r.URL.Query().Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	plans, total, err := h.svc.ListPlans(filter)
	if err != nil {
		writeDRError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, map[string]any{
		"plans":  plans,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetPlan handles GET /v2/dr/plans/{id}
func (h *DRHandler) HandleGetPlan(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPlan(id)
	if err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, p)
}

// HandleUpdatePlan handles PUT /v2/dr/plans/{id}
func (h *DRHandler) HandleUpdatePlan(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateFailoverPlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	p, err := h.svc.UpdatePlan(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeDRError(w, status, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, p)
}

// HandleDeletePlan handles DELETE /v2/dr/plans/{id}
func (h *DRHandler) HandleDeletePlan(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePlan(id); err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateBackup handles POST /v2/dr/backups
func (h *DRHandler) HandleCreateBackup(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDRBackupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDRWorkspaceID(r)
	}
	b, err := h.svc.CreateBackup(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeDRError(w, status, err.Error())
		return
	}
	writeDRJSON(w, http.StatusCreated, b)
}

// HandleListBackups handles GET /v2/dr/backups
func (h *DRHandler) HandleListBackups(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDRPagination(r)
	filter := model.DRBackupFilter{
		WorkspaceID: getDRWorkspaceID(r),
		PlanID:      r.URL.Query().Get("plan_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListBackups(filter)
	if err != nil {
		writeDRError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, map[string]any{
		"backups": items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleVerifyBackup handles POST /v2/dr/backups/{id}/verify
func (h *DRHandler) HandleVerifyBackup(w http.ResponseWriter, r *http.Request, id string) {
	b, err := h.svc.VerifyBackup(id)
	if err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, b)
}

// HandleDeleteBackup handles DELETE /v2/dr/backups/{id}
func (h *DRHandler) HandleDeleteBackup(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteBackup(id); err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleStartDrill handles POST /v2/dr/drills
func (h *DRHandler) HandleStartDrill(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDRDrillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDRWorkspaceID(r)
	}
	d, err := h.svc.StartDrill(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeDRError(w, status, err.Error())
		return
	}
	writeDRJSON(w, http.StatusCreated, d)
}

// HandleListDrills handles GET /v2/dr/drills
func (h *DRHandler) HandleListDrills(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDRPagination(r)
	filter := model.DRDrillFilter{
		WorkspaceID: getDRWorkspaceID(r),
		PlanID:      r.URL.Query().Get("plan_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListDrills(filter)
	if err != nil {
		writeDRError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, map[string]any{
		"drills": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetDrill handles GET /v2/dr/drills/{id}
func (h *DRHandler) HandleGetDrill(w http.ResponseWriter, r *http.Request, id string) {
	d, err := h.svc.GetDrill(id)
	if err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, d)
}

// HandleCompleteDrill handles POST /v2/dr/drills/{id}/complete
func (h *DRHandler) HandleCompleteDrill(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteDRDrillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	d, err := h.svc.CompleteDrill(id, req)
	if err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, d)
}

// HandleDeleteDrill handles DELETE /v2/dr/drills/{id}
func (h *DRHandler) HandleDeleteDrill(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDrill(id); err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateReplicationAlert handles POST /v2/dr/alerts
func (h *DRHandler) HandleCreateReplicationAlert(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDRReplicationAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDRWorkspaceID(r)
	}
	a, err := h.svc.CreateReplicationAlert(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeDRError(w, status, err.Error())
		return
	}
	writeDRJSON(w, http.StatusCreated, a)
}

// HandleListReplicationAlerts handles GET /v2/dr/alerts
func (h *DRHandler) HandleListReplicationAlerts(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDRPagination(r)
	filter := model.DRReplicationAlertFilter{
		WorkspaceID: getDRWorkspaceID(r),
		PlanID:      r.URL.Query().Get("plan_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListReplicationAlerts(filter)
	if err != nil {
		writeDRError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, map[string]any{
		"alerts": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleResolveReplicationAlert handles POST /v2/dr/alerts/{id}/resolve
func (h *DRHandler) HandleResolveReplicationAlert(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ResolveDRReplicationAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDRError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	a, err := h.svc.ResolveReplicationAlert(id, req)
	if err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, a)
}

// HandleDeleteReplicationAlert handles DELETE /v2/dr/alerts/{id}
func (h *DRHandler) HandleDeleteReplicationAlert(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReplicationAlert(id); err != nil {
		writeDRError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/dr/analytics
func (h *DRHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getDRWorkspaceID(r))
	if err != nil {
		writeDRError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDRJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/dr/* routes
func (h *DRHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/dr")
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
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/plans/"):
		id := strings.TrimPrefix(path, "/plans/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPlan(w, r, id)
		case http.MethodPut:
			h.HandleUpdatePlan(w, r, id)
		case http.MethodDelete:
			h.HandleDeletePlan(w, r, id)
		default:
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/backups":
		switch r.Method {
		case http.MethodGet:
			h.HandleListBackups(w, r)
		case http.MethodPost:
			h.HandleCreateBackup(w, r)
		default:
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/backups/"):
		rest := strings.TrimPrefix(path, "/backups/")
		if strings.HasSuffix(rest, "/verify") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/verify")
			h.HandleVerifyBackup(w, r, id)
			return
		}
		if r.Method == http.MethodDelete {
			h.HandleDeleteBackup(w, r, rest)
			return
		}
		writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		return

	case path == "/drills":
		switch r.Method {
		case http.MethodGet:
			h.HandleListDrills(w, r)
		case http.MethodPost:
			h.HandleStartDrill(w, r)
		default:
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/drills/"):
		rest := strings.TrimPrefix(path, "/drills/")
		if strings.HasSuffix(rest, "/complete") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/complete")
			h.HandleCompleteDrill(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetDrill(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteDrill(w, r, rest)
		default:
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/alerts":
		switch r.Method {
		case http.MethodGet:
			h.HandleListReplicationAlerts(w, r)
		case http.MethodPost:
			h.HandleCreateReplicationAlert(w, r)
		default:
			writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/alerts/"):
		rest := strings.TrimPrefix(path, "/alerts/")
		if strings.HasSuffix(rest, "/resolve") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/resolve")
			h.HandleResolveReplicationAlert(w, r, id)
			return
		}
		if r.Method == http.MethodDelete {
			h.HandleDeleteReplicationAlert(w, r, rest)
			return
		}
		writeDRError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writeDRError(w, http.StatusNotFound, "disaster recovery route not found")
}
