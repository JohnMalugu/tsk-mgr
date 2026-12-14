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

// HandleCreateAlertRule handles POST /v2/observability/alerts
func (h *ObservabilityHandler) HandleCreateAlertRule(w http.ResponseWriter, r *http.Request) {
	var req model.CreateObsAlertRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getObsWorkspaceID(r)
	}
	rule, err := h.svc.CreateAlertRule(req)
	if err != nil {
		writeObsError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeObsJSON(w, http.StatusCreated, rule)
}

// HandleListAlertRules handles GET /v2/observability/alerts
func (h *ObservabilityHandler) HandleListAlertRules(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseObsPagination(r)
	filter := model.ObsAlertRuleFilter{
		WorkspaceID: getObsWorkspaceID(r),
		SLOID:       r.URL.Query().Get("slo_id"),
		Severity:    r.URL.Query().Get("severity"),
		Limit:       limit,
		Offset:      offset,
	}
	if enStr := r.URL.Query().Get("enabled"); enStr != "" {
		if b, err := strconv.ParseBool(enStr); err == nil {
			filter.Enabled = &b
		}
	}
	rules, total, err := h.svc.ListAlertRules(filter)
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, map[string]any{
		"alerts": rules,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetAlertRule handles GET /v2/observability/alerts/{id}
func (h *ObservabilityHandler) HandleGetAlertRule(w http.ResponseWriter, r *http.Request, id string) {
	rule, err := h.svc.GetAlertRule(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, rule)
}

// HandleTriggerAlertRule handles POST /v2/observability/alerts/{id}/trigger
func (h *ObservabilityHandler) HandleTriggerAlertRule(w http.ResponseWriter, r *http.Request, id string) {
	rule, err := h.svc.TriggerAlertRule(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, rule)
}

// HandleDeleteAlertRule handles DELETE /v2/observability/alerts/{id}
func (h *ObservabilityHandler) HandleDeleteAlertRule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAlertRule(id); err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateProbe handles POST /v2/observability/probes
func (h *ObservabilityHandler) HandleCreateProbe(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSyntheticProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getObsWorkspaceID(r)
	}
	probe, err := h.svc.CreateProbe(req)
	if err != nil {
		writeObsError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeObsJSON(w, http.StatusCreated, probe)
}

// HandleListProbes handles GET /v2/observability/probes
func (h *ObservabilityHandler) HandleListProbes(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseObsPagination(r)
	filter := model.SyntheticProbeFilter{
		WorkspaceID: getObsWorkspaceID(r),
		ProbeType:   r.URL.Query().Get("probe_type"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	probes, total, err := h.svc.ListProbes(filter)
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, map[string]any{
		"probes": probes,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetProbe handles GET /v2/observability/probes/{id}
func (h *ObservabilityHandler) HandleGetProbe(w http.ResponseWriter, r *http.Request, id string) {
	probe, err := h.svc.GetProbe(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, probe)
}

// HandleRecordProbeCheck handles POST /v2/observability/probes/{id}/check
func (h *ObservabilityHandler) HandleRecordProbeCheck(w http.ResponseWriter, r *http.Request, id string) {
	var req model.RecordProbeCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	probe, err := h.svc.RecordProbeCheck(id, req)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, probe)
}

// HandleDeleteProbe handles DELETE /v2/observability/probes/{id}
func (h *ObservabilityHandler) HandleDeleteProbe(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteProbe(id); err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateAnomaly handles POST /v2/observability/anomalies
func (h *ObservabilityHandler) HandleCreateAnomaly(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTraceAnomalyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getObsWorkspaceID(r)
	}
	anom, err := h.svc.CreateAnomaly(req)
	if err != nil {
		writeObsError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeObsJSON(w, http.StatusCreated, anom)
}

// HandleListAnomalies handles GET /v2/observability/anomalies
func (h *ObservabilityHandler) HandleListAnomalies(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseObsPagination(r)
	filter := model.TraceAnomalyFilter{
		WorkspaceID: getObsWorkspaceID(r),
		ServiceName: r.URL.Query().Get("service_name"),
		AnomalyType: r.URL.Query().Get("anomaly_type"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	anomalies, total, err := h.svc.ListAnomalies(filter)
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, map[string]any{
		"anomalies": anomalies,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetAnomaly handles GET /v2/observability/anomalies/{id}
func (h *ObservabilityHandler) HandleGetAnomaly(w http.ResponseWriter, r *http.Request, id string) {
	anom, err := h.svc.GetAnomaly(id)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, anom)
}

// HandleResolveAnomaly handles POST /v2/observability/anomalies/{id}/resolve
func (h *ObservabilityHandler) HandleResolveAnomaly(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ResolveTraceAnomalyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeObsError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	anom, err := h.svc.ResolveAnomaly(id, req)
	if err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, anom)
}

// HandleDeleteAnomaly handles DELETE /v2/observability/anomalies/{id}
func (h *ObservabilityHandler) HandleDeleteAnomaly(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAnomaly(id); err != nil {
		writeObsError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/observability/analytics
func (h *ObservabilityHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getObsWorkspaceID(r))
	if err != nil {
		writeObsError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeObsJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/observability/* routes
func (h *ObservabilityHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/observability")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/slos":
		switch r.Method {
		case http.MethodGet:
			h.HandleListSLOs(w, r)
		case http.MethodPost:
			h.HandleCreateSLO(w, r)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/slos/"):
		rest := strings.TrimPrefix(path, "/slos/")
		if strings.HasSuffix(rest, "/burn") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/burn")
			h.HandleRecordSLOBurn(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetSLO(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteSLO(w, r, rest)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/pipelines":
		switch r.Method {
		case http.MethodGet:
			h.HandleListPipelines(w, r)
		case http.MethodPost:
			h.HandleCreatePipeline(w, r)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/pipelines/"):
		id := strings.TrimPrefix(path, "/pipelines/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPipeline(w, r, id)
		case http.MethodPut:
			h.HandleUpdatePipeline(w, r, id)
		case http.MethodDelete:
			h.HandleDeletePipeline(w, r, id)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/alerts":
		switch r.Method {
		case http.MethodGet:
			h.HandleListAlertRules(w, r)
		case http.MethodPost:
			h.HandleCreateAlertRule(w, r)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/alerts/"):
		rest := strings.TrimPrefix(path, "/alerts/")
		if strings.HasSuffix(rest, "/trigger") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/trigger")
			h.HandleTriggerAlertRule(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetAlertRule(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteAlertRule(w, r, rest)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/probes":
		switch r.Method {
		case http.MethodGet:
			h.HandleListProbes(w, r)
		case http.MethodPost:
			h.HandleCreateProbe(w, r)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/probes/"):
		rest := strings.TrimPrefix(path, "/probes/")
		if strings.HasSuffix(rest, "/check") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/check")
			h.HandleRecordProbeCheck(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetProbe(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteProbe(w, r, rest)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/anomalies":
		switch r.Method {
		case http.MethodGet:
			h.HandleListAnomalies(w, r)
		case http.MethodPost:
			h.HandleCreateAnomaly(w, r)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/anomalies/"):
		rest := strings.TrimPrefix(path, "/anomalies/")
		if strings.HasSuffix(rest, "/resolve") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/resolve")
			h.HandleResolveAnomaly(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetAnomaly(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteAnomaly(w, r, rest)
		default:
			writeObsError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeObsError(w, http.StatusNotFound, "observability route not found")
}
