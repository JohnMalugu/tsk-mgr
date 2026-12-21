package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// DataPipelineHandler exposes HTTP endpoints for Enterprise Data Pipelines, ETL Runs, Quality Checks & Schema Contracts
type DataPipelineHandler struct {
	svc service.DataPipelineService
}

// GlobalDataPipelineHandler is the singleton handler instance
var GlobalDataPipelineHandler *DataPipelineHandler

// InitDataPipelineHandler initializes the global DataPipelineHandler singleton
func InitDataPipelineHandler(svc service.DataPipelineService) {
	GlobalDataPipelineHandler = &DataPipelineHandler{svc: svc}
}

func getDPWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeDPJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeDPError(w http.ResponseWriter, status int, msg string) {
	writeDPJSON(w, status, map[string]string{"error": msg})
}

func parseDPPagination(r *http.Request) (int, int) {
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

// HandleCreatePipeline handles POST /v2/pipelines/jobs
func (h *DataPipelineHandler) HandleCreatePipeline(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDataPipelineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDPWorkspaceID(r)
	}
	p, err := h.svc.CreatePipeline(req)
	if err != nil {
		writeDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeDPJSON(w, http.StatusCreated, p)
}

// HandleListPipelines handles GET /v2/pipelines/jobs
func (h *DataPipelineHandler) HandleListPipelines(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDPPagination(r)
	q := r.URL.Query()
	filter := model.DataPipelineFilter{
		WorkspaceID: getDPWorkspaceID(r),
		Engine:      q.Get("engine"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListPipelines(filter)
	if err != nil {
		writeDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]any{
		"pipelines": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetPipeline handles GET /v2/pipelines/jobs/{id}
func (h *DataPipelineHandler) HandleGetPipeline(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPipeline(id)
	if err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, p)
}

// HandleUpdatePipeline handles PUT/PATCH /v2/pipelines/jobs/{id}
func (h *DataPipelineHandler) HandleUpdatePipeline(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDataPipelineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	p, err := h.svc.UpdatePipeline(id, req)
	if err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, p)
}

// HandleDeletePipeline handles DELETE /v2/pipelines/jobs/{id}
func (h *DataPipelineHandler) HandleDeletePipeline(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePipeline(id); err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleTriggerRun handles POST /v2/pipelines/runs
func (h *DataPipelineHandler) HandleTriggerRun(w http.ResponseWriter, r *http.Request) {
	var req model.TriggerPipelineRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDPWorkspaceID(r)
	}
	run, err := h.svc.TriggerRun(req)
	if err != nil {
		writeDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeDPJSON(w, http.StatusCreated, run)
}

// HandleListRuns handles GET /v2/pipelines/runs
func (h *DataPipelineHandler) HandleListRuns(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDPPagination(r)
	q := r.URL.Query()
	filter := model.DataPipelineRunFilter{
		WorkspaceID: getDPWorkspaceID(r),
		PipelineID:  q.Get("pipeline_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListRuns(filter)
	if err != nil {
		writeDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]any{
		"runs":   items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetRun handles GET /v2/pipelines/runs/{id}
func (h *DataPipelineHandler) HandleGetRun(w http.ResponseWriter, r *http.Request, id string) {
	run, err := h.svc.GetRun(id)
	if err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, run)
}

// HandleCompleteRun handles POST /v2/pipelines/runs/{id}/complete
func (h *DataPipelineHandler) HandleCompleteRun(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompletePipelineRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	run, err := h.svc.CompleteRun(id, req)
	if err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, run)
}

// HandleDeleteRun handles DELETE /v2/pipelines/runs/{id}
func (h *DataPipelineHandler) HandleDeleteRun(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRun(id); err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRecordQualityCheck handles POST /v2/pipelines/quality-checks
func (h *DataPipelineHandler) HandleRecordQualityCheck(w http.ResponseWriter, r *http.Request) {
	var req model.RecordQualityCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDPWorkspaceID(r)
	}
	qc, err := h.svc.RecordQualityCheck(req)
	if err != nil {
		writeDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeDPJSON(w, http.StatusCreated, qc)
}

// HandleListQualityChecks handles GET /v2/pipelines/quality-checks
func (h *DataPipelineHandler) HandleListQualityChecks(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDPPagination(r)
	q := r.URL.Query()
	filter := model.QualityCheckFilter{
		WorkspaceID: getDPWorkspaceID(r),
		PipelineID:  q.Get("pipeline_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListQualityChecks(filter)
	if err != nil {
		writeDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]any{
		"quality_checks": items,
		"total":          total,
		"limit":          limit,
		"offset":         offset,
	})
}

// HandleDeleteQualityCheck handles DELETE /v2/pipelines/quality-checks/{id}
func (h *DataPipelineHandler) HandleDeleteQualityCheck(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteQualityCheck(id); err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateSchemaContract handles POST /v2/pipelines/contracts
func (h *DataPipelineHandler) HandleCreateSchemaContract(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSchemaContractRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getDPWorkspaceID(r)
	}
	sc, err := h.svc.CreateSchemaContract(req)
	if err != nil {
		writeDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeDPJSON(w, http.StatusCreated, sc)
}

// HandleListSchemaContracts handles GET /v2/pipelines/contracts
func (h *DataPipelineHandler) HandleListSchemaContracts(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseDPPagination(r)
	q := r.URL.Query()
	filter := model.SchemaContractFilter{
		WorkspaceID: getDPWorkspaceID(r),
		PipelineID:  q.Get("pipeline_id"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListSchemaContracts(filter)
	if err != nil {
		writeDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]any{
		"contracts": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleDeleteSchemaContract handles DELETE /v2/pipelines/contracts/{id}
func (h *DataPipelineHandler) HandleDeleteSchemaContract(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSchemaContract(id); err != nil {
		writeDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/pipelines/analytics
func (h *DataPipelineHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getDPWorkspaceID(r))
	if err != nil {
		writeDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeDPJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/pipelines/* requests
func (h *DataPipelineHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/pipelines")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "jobs":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreatePipeline(w, r)
		case http.MethodGet:
			h.HandleListPipelines(w, r)
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "jobs":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPipeline(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdatePipeline(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeletePipeline(w, r, parts[1])
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case path == "runs":
		switch r.Method {
		case http.MethodPost:
			h.HandleTriggerRun(w, r)
		case http.MethodGet:
			h.HandleListRuns(w, r)
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "runs":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetRun(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteRun(w, r, parts[1])
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "runs" && parts[2] == "complete":
		if r.Method == http.MethodPost {
			h.HandleCompleteRun(w, r, parts[1])
			return
		}
		writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "quality-checks":
		switch r.Method {
		case http.MethodPost:
			h.HandleRecordQualityCheck(w, r)
		case http.MethodGet:
			h.HandleListQualityChecks(w, r)
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "quality-checks":
		if r.Method == http.MethodDelete {
			h.HandleDeleteQualityCheck(w, r, parts[1])
			return
		}
		writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "contracts":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateSchemaContract(w, r)
		case http.MethodGet:
			h.HandleListSchemaContracts(w, r)
		default:
			writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "contracts":
		if r.Method == http.MethodDelete {
			h.HandleDeleteSchemaContract(w, r, parts[1])
			return
		}
		writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeDPError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeDPError(w, http.StatusNotFound, "pipeline endpoint not found")
	}
}
