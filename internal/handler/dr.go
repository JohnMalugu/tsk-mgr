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
