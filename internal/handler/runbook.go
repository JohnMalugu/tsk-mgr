package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// RunbookHandler exposes HTTP endpoints for Enterprise Runbook Automation, Playbooks, Approval Gates & Schedules
type RunbookHandler struct {
	svc service.RunbookService
}

// GlobalRunbookHandler is the singleton handler instance
var GlobalRunbookHandler *RunbookHandler

// InitRunbookHandler initializes the global RunbookHandler singleton
func InitRunbookHandler(svc service.RunbookService) {
	GlobalRunbookHandler = &RunbookHandler{svc: svc}
}

func getRBWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeRBJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeRBError(w http.ResponseWriter, status int, msg string) {
	writeRBJSON(w, status, map[string]string{"error": msg})
}

func parseRBPagination(r *http.Request) (int, int) {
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

// HandleCreatePlaybook handles POST /v2/runbooks/playbooks
func (h *RunbookHandler) HandleCreatePlaybook(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOpsRunbookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRBWorkspaceID(r)
	}
	rb, err := h.svc.CreateRunbook(req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusCreated, rb)
}

// HandleListPlaybooks handles GET /v2/runbooks/playbooks
func (h *RunbookHandler) HandleListPlaybooks(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseRBPagination(r)
	q := r.URL.Query()
	filter := model.RunbookFilter{
		WorkspaceID:     getRBWorkspaceID(r),
		Category:        q.Get("category"),
		ServiceName:     q.Get("service_name"),
		AutomationLevel: q.Get("automation_level"),
		Search:          q.Get("search"),
		Limit:           limit,
		Offset:          offset,
	}
	items, total, err := h.svc.ListRunbooks(filter)
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]any{
		"playbooks": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetPlaybook handles GET /v2/runbooks/playbooks/{id}
func (h *RunbookHandler) HandleGetPlaybook(w http.ResponseWriter, r *http.Request, id string) {
	rb, err := h.svc.GetRunbook(id)
	if err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, rb)
}

// HandleUpdatePlaybook handles PUT/PATCH /v2/runbooks/playbooks/{id}
func (h *RunbookHandler) HandleUpdatePlaybook(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateOpsRunbookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	rb, err := h.svc.UpdateRunbook(id, req)
	if err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, rb)
}

// HandleDeletePlaybook handles DELETE /v2/runbooks/playbooks/{id}
func (h *RunbookHandler) HandleDeletePlaybook(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRunbook(id); err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddStep handles POST /v2/runbooks/playbooks/{id}/steps
func (h *RunbookHandler) HandleAddStep(w http.ResponseWriter, r *http.Request, runbookID string) {
	var req model.CreateOpsRunbookStepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.RunbookID == "" {
		req.RunbookID = runbookID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRBWorkspaceID(r)
	}
	step, err := h.svc.AddStep(req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusCreated, step)
}

// HandleListSteps handles GET /v2/runbooks/playbooks/{id}/steps
func (h *RunbookHandler) HandleListSteps(w http.ResponseWriter, r *http.Request, runbookID string) {
	steps, err := h.svc.ListSteps(runbookID)
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]any{
		"runbook_id": runbookID,
		"steps":      steps,
	})
}

// HandleDeleteStep handles DELETE /v2/runbooks/steps/{id}
func (h *RunbookHandler) HandleDeleteStep(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteStep(id); err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleTriggerExecution handles POST /v2/runbooks/executions
func (h *RunbookHandler) HandleTriggerExecution(w http.ResponseWriter, r *http.Request) {
	var req model.TriggerRunbookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRBWorkspaceID(r)
	}
	ex, err := h.svc.TriggerExecution(req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusCreated, ex)
}

// HandleListExecutions handles GET /v2/runbooks/executions
func (h *RunbookHandler) HandleListExecutions(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseRBPagination(r)
	q := r.URL.Query()
	filter := model.RunbookExecutionFilter{
		WorkspaceID: getRBWorkspaceID(r),
		RunbookID:   q.Get("runbook_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListExecutions(filter)
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]any{
		"executions": items,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetExecution handles GET /v2/runbooks/executions/{id}
func (h *RunbookHandler) HandleGetExecution(w http.ResponseWriter, r *http.Request, id string) {
	ex, err := h.svc.GetExecution(id)
	if err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, ex)
}

// HandleCompleteExecution handles POST /v2/runbooks/executions/{id}/complete
func (h *RunbookHandler) HandleCompleteExecution(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteRunbookExecutionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	ex, err := h.svc.CompleteExecution(id, req)
	if err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, ex)
}

// HandleDeleteExecution handles DELETE /v2/runbooks/executions/{id}
func (h *RunbookHandler) HandleDeleteExecution(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteExecution(id); err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateSchedule handles POST /v2/runbooks/schedules
func (h *RunbookHandler) HandleCreateSchedule(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOpsRunbookScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRBWorkspaceID(r)
	}
	sc, err := h.svc.CreateSchedule(req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusCreated, sc)
}

// HandleListSchedules handles GET /v2/runbooks/schedules
func (h *RunbookHandler) HandleListSchedules(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseRBPagination(r)
	q := r.URL.Query()
	filter := model.OpsRunbookScheduleFilter{
		WorkspaceID: getRBWorkspaceID(r),
		RunbookID:   q.Get("runbook_id"),
		Limit:       limit,
		Offset:      offset,
	}
	if en := q.Get("enabled"); en != "" {
		if b, err := strconv.ParseBool(en); err == nil {
			filter.Enabled = &b
		}
	}
	items, total, err := h.svc.ListSchedules(filter)
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]any{
		"schedules": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleDeleteSchedule handles DELETE /v2/runbooks/schedules/{id}
func (h *RunbookHandler) HandleDeleteSchedule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSchedule(id); err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRequestApproval handles POST /v2/runbooks/approvals
func (h *RunbookHandler) HandleRequestApproval(w http.ResponseWriter, r *http.Request) {
	var req model.RequestRunbookApprovalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRBWorkspaceID(r)
	}
	app, err := h.svc.RequestApproval(req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusCreated, app)
}

// HandleListApprovals handles GET /v2/runbooks/approvals
func (h *RunbookHandler) HandleListApprovals(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseRBPagination(r)
	q := r.URL.Query()
	filter := model.OpsRunbookApprovalFilter{
		WorkspaceID: getRBWorkspaceID(r),
		ExecutionID: q.Get("execution_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListApprovals(filter)
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]any{
		"approvals": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleDecideApproval handles POST /v2/runbooks/approvals/{id}/decide
func (h *RunbookHandler) HandleDecideApproval(w http.ResponseWriter, r *http.Request, id string) {
	var req model.DecideRunbookApprovalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeRBError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	app, err := h.svc.DecideApproval(id, req)
	if err != nil {
		writeRBError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, app)
}

// HandleDeleteApproval handles DELETE /v2/runbooks/approvals/{id}
func (h *RunbookHandler) HandleDeleteApproval(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteApproval(id); err != nil {
		writeRBError(w, http.StatusNotFound, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/runbooks/analytics
func (h *RunbookHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getRBWorkspaceID(r))
	if err != nil {
		writeRBError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRBJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/runbooks/* requests
func (h *RunbookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/runbooks")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "playbooks":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreatePlaybook(w, r)
		case http.MethodGet:
			h.HandleListPlaybooks(w, r)
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "playbooks":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPlaybook(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdatePlaybook(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeletePlaybook(w, r, parts[1])
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "playbooks" && parts[2] == "steps":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddStep(w, r, parts[1])
		case http.MethodGet:
			h.HandleListSteps(w, r, parts[1])
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "steps":
		if r.Method == http.MethodDelete {
			h.HandleDeleteStep(w, r, parts[1])
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "executions":
		switch r.Method {
		case http.MethodPost:
			h.HandleTriggerExecution(w, r)
		case http.MethodGet:
			h.HandleListExecutions(w, r)
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "executions":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetExecution(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteExecution(w, r, parts[1])
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "executions" && parts[2] == "complete":
		if r.Method == http.MethodPost {
			h.HandleCompleteExecution(w, r, parts[1])
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "schedules":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateSchedule(w, r)
		case http.MethodGet:
			h.HandleListSchedules(w, r)
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "schedules":
		if r.Method == http.MethodDelete {
			h.HandleDeleteSchedule(w, r, parts[1])
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "approvals":
		switch r.Method {
		case http.MethodPost:
			h.HandleRequestApproval(w, r)
		case http.MethodGet:
			h.HandleListApprovals(w, r)
		default:
			writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "approvals":
		if r.Method == http.MethodDelete {
			h.HandleDeleteApproval(w, r, parts[1])
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "approvals" && parts[2] == "decide":
		if r.Method == http.MethodPost {
			h.HandleDecideApproval(w, r, parts[1])
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeRBError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeRBError(w, http.StatusNotFound, "runbook endpoint not found")
	}
}
