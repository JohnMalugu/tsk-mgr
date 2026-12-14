package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// ObservabilityHandler exposes HTTP endpoints for Enterprise Observability, SLOs & Distributed Telemetry
type ObservabilityHandler struct {
	svc service.ObservabilityService
}

// GlobalObservabilityHandler is the singleton handler instance
var GlobalObservabilityHandler *ObservabilityHandler

// InitObservabilityHandler initializes the global ObservabilityHandler singleton
func InitObservabilityHandler(svc service.ObservabilityService) {
	GlobalObservabilityHandler = &ObservabilityHandler{svc: svc}
}

func getObsWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeObsJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeObsError(w http.ResponseWriter, status int, msg string) {
	writeObsJSON(w, status, map[string]string{"error": msg})
}

func parseObsPagination(r *http.Request) (int, int) {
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

// HandleCreateSLO handles POST /v2/observability/slos
func (h *ObservabilityHandler) HandleCreateSLO(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSLORequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getObsWorkspaceID(r)
	}
	slo, err := h.svc.CreateSLO(req)
	if err != nil {
		writeObsError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeObsJSON(w, http.StatusCreated, slo)
}

// HandleListSLOs handles GET /v2/observability/slos
func (h *ObservabilityHandler) HandleListSLOs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseObsPagination(r)
	filter := model.SLOFilter{
		WorkspaceID: getObsWorkspaceID(r),
		ServiceName: r.URL.Query().Get("service_name"),
		SLIType:     r.URL.Query().Get("sli_type"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	slos, total, err := h.svc.ListSLOs(filter)
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, map[string]any{
		"slos":   slos,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetSLO handles GET /v2/observability/slos/{id}
func (h *ObservabilityHandler) HandleGetSLO(w http.ResponseWriter, r *http.Request, id string) {
	slo, err := h.svc.GetSLO(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, slo)
}

// HandleRecordSLOBurn handles POST /v2/observability/slos/{id}/burn
func (h *ObservabilityHandler) HandleRecordSLOBurn(w http.ResponseWriter, r *http.Request, id string) {
	var req model.RecordSLOBurnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	slo, err := h.svc.RecordSLOBurn(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeObsError(w, status, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, slo)
}

// HandleDeleteSLO handles DELETE /v2/observability/slos/{id}
func (h *ObservabilityHandler) HandleDeleteSLO(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSLO(id); err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreatePipeline handles POST /v2/observability/pipelines
func (h *ObservabilityHandler) HandleCreatePipeline(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTelemetryPipelineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getObsWorkspaceID(r)
	}
	p, err := h.svc.CreatePipeline(req)
	if err != nil {
		writeObsError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeObsJSON(w, http.StatusCreated, p)
}

// HandleListPipelines handles GET /v2/observability/pipelines
func (h *ObservabilityHandler) HandleListPipelines(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseObsPagination(r)
	filter := model.TelemetryPipelineFilter{
		WorkspaceID: getObsWorkspaceID(r),
		SignalType:  r.URL.Query().Get("signal_type"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListPipelines(filter)
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, map[string]any{
		"pipelines": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetPipeline handles GET /v2/observability/pipelines/{id}
func (h *ObservabilityHandler) HandleGetPipeline(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPipeline(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, p)
}

// HandleUpdatePipeline handles PUT /v2/observability/pipelines/{id}
func (h *ObservabilityHandler) HandleUpdatePipeline(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateTelemetryPipelineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	p, err := h.svc.UpdatePipeline(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeObsError(w, status, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, p)
}

// HandleDeletePipeline handles DELETE /v2/observability/pipelines/{id}
func (h *ObservabilityHandler) HandleDeletePipeline(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePipeline(id); err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
