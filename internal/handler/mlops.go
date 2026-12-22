package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// MLOpsHandler exposes HTTP endpoints for Enterprise AI Model Registry, Inference Endpoints & Eval Benchmarks
type MLOpsHandler struct {
	svc service.MLOpsService
}

// GlobalMLOpsHandler is the singleton handler instance
var GlobalMLOpsHandler *MLOpsHandler

// InitMLOpsHandler initializes the global MLOpsHandler singleton
func InitMLOpsHandler(svc service.MLOpsService) {
	GlobalMLOpsHandler = &MLOpsHandler{svc: svc}
}

func getMLWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeMLJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeMLError(w http.ResponseWriter, status int, msg string) {
	writeMLJSON(w, status, map[string]string{"error": msg})
}

func parseMLPagination(r *http.Request) (int, int) {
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

// HandleCreateModel handles POST /v2/mlops/models
func (h *MLOpsHandler) HandleCreateModel(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMLModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMLWorkspaceID(r)
	}
	m, err := h.svc.CreateModel(req)
	if err != nil {
		writeMLError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMLJSON(w, http.StatusCreated, m)
}

// HandleListModels handles GET /v2/mlops/models
func (h *MLOpsHandler) HandleListModels(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMLPagination(r)
	q := r.URL.Query()
	filter := model.MLModelFilter{
		WorkspaceID: getMLWorkspaceID(r),
		Framework:   q.Get("framework"),
		TaskType:    q.Get("task_type"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListModels(filter)
	if err != nil {
		writeMLError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]any{
		"models": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetModel handles GET /v2/mlops/models/{id}
func (h *MLOpsHandler) HandleGetModel(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.GetModel(id)
	if err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, m)
}

// HandleDeleteModel handles DELETE /v2/mlops/models/{id}
func (h *MLOpsHandler) HandleDeleteModel(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteModel(id); err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRegisterVersion handles POST /v2/mlops/models/{id}/versions
func (h *MLOpsHandler) HandleRegisterVersion(w http.ResponseWriter, r *http.Request, modelID string) {
	var req model.CreateMLModelVersionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.ModelID == "" {
		req.ModelID = modelID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMLWorkspaceID(r)
	}
	v, err := h.svc.RegisterVersion(req)
	if err != nil {
		writeMLError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMLJSON(w, http.StatusCreated, v)
}

// HandleListVersions handles GET /v2/mlops/models/{id}/versions
func (h *MLOpsHandler) HandleListVersions(w http.ResponseWriter, r *http.Request, modelID string) {
	items, err := h.svc.ListVersions(modelID)
	if err != nil {
		writeMLError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]any{
		"model_id": modelID,
		"versions": items,
	})
}

// HandlePromoteVersion handles POST /v2/mlops/versions/{id}/promote
func (h *MLOpsHandler) HandlePromoteVersion(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Stage model.MLModelStage `json:"stage"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if err := h.svc.PromoteVersion(id, body.Stage); err != nil {
		writeMLError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]any{"status": "promoted", "id": id, "stage": body.Stage})
}

// HandleDeleteVersion handles DELETE /v2/mlops/versions/{id}
func (h *MLOpsHandler) HandleDeleteVersion(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteVersion(id); err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleDeployEndpoint handles POST /v2/mlops/endpoints
func (h *MLOpsHandler) HandleDeployEndpoint(w http.ResponseWriter, r *http.Request) {
	var req model.DeployEndpointRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMLWorkspaceID(r)
	}
	ep, err := h.svc.DeployEndpoint(req)
	if err != nil {
		writeMLError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMLJSON(w, http.StatusCreated, ep)
}

// HandleListEndpoints handles GET /v2/mlops/endpoints
func (h *MLOpsHandler) HandleListEndpoints(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMLPagination(r)
	q := r.URL.Query()
	filter := model.InferenceEndpointFilter{
		WorkspaceID: getMLWorkspaceID(r),
		ModelID:     q.Get("model_id"),
		Environment: q.Get("environment"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListEndpoints(filter)
	if err != nil {
		writeMLError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]any{
		"endpoints": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetEndpoint handles GET /v2/mlops/endpoints/{id}
func (h *MLOpsHandler) HandleGetEndpoint(w http.ResponseWriter, r *http.Request, id string) {
	ep, err := h.svc.GetEndpoint(id)
	if err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, ep)
}

// HandleUpdateEndpoint handles PUT/PATCH /v2/mlops/endpoints/{id}
func (h *MLOpsHandler) HandleUpdateEndpoint(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateEndpointRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	ep, err := h.svc.UpdateEndpoint(id, req)
	if err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, ep)
}

// HandleDeleteEndpoint handles DELETE /v2/mlops/endpoints/{id}
func (h *MLOpsHandler) HandleDeleteEndpoint(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteEndpoint(id); err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRecordBenchmark handles POST /v2/mlops/benchmarks
func (h *MLOpsHandler) HandleRecordBenchmark(w http.ResponseWriter, r *http.Request) {
	var req model.RecordBenchmarkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMLError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMLWorkspaceID(r)
	}
	b, err := h.svc.RecordBenchmark(req)
	if err != nil {
		writeMLError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMLJSON(w, http.StatusCreated, b)
}

// HandleListBenchmarks handles GET /v2/mlops/benchmarks
func (h *MLOpsHandler) HandleListBenchmarks(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMLPagination(r)
	q := r.URL.Query()
	filter := model.EvalBenchmarkFilter{
		WorkspaceID: getMLWorkspaceID(r),
		ModelID:     q.Get("model_id"),
		SuiteName:   q.Get("suite_name"),
		Limit:       limit,
		Offset:      offset,
	}
	if p := q.Get("passed"); p != "" {
		if b, err := strconv.ParseBool(p); err == nil {
			filter.Passed = &b
		}
	}
	items, total, err := h.svc.ListBenchmarks(filter)
	if err != nil {
		writeMLError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]any{
		"benchmarks": items,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleDeleteBenchmark handles DELETE /v2/mlops/benchmarks/{id}
func (h *MLOpsHandler) HandleDeleteBenchmark(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteBenchmark(id); err != nil {
		writeMLError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/mlops/analytics
func (h *MLOpsHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getMLWorkspaceID(r))
	if err != nil {
		writeMLError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMLJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/mlops/* requests
func (h *MLOpsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/mlops")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "models":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateModel(w, r)
		case http.MethodGet:
			h.HandleListModels(w, r)
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "models":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetModel(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteModel(w, r, parts[1])
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "models" && parts[2] == "versions":
		switch r.Method {
		case http.MethodPost:
			h.HandleRegisterVersion(w, r, parts[1])
		case http.MethodGet:
			h.HandleListVersions(w, r, parts[1])
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "versions" && parts[2] == "promote":
		if r.Method == http.MethodPost {
			h.HandlePromoteVersion(w, r, parts[1])
			return
		}
		writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 2 && parts[0] == "versions":
		if r.Method == http.MethodDelete {
			h.HandleDeleteVersion(w, r, parts[1])
			return
		}
		writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "endpoints":
		switch r.Method {
		case http.MethodPost:
			h.HandleDeployEndpoint(w, r)
		case http.MethodGet:
			h.HandleListEndpoints(w, r)
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "endpoints":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetEndpoint(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateEndpoint(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteEndpoint(w, r, parts[1])
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case path == "benchmarks":
		switch r.Method {
		case http.MethodPost:
			h.HandleRecordBenchmark(w, r)
		case http.MethodGet:
			h.HandleListBenchmarks(w, r)
		default:
			writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "benchmarks":
		if r.Method == http.MethodDelete {
			h.HandleDeleteBenchmark(w, r, parts[1])
			return
		}
		writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeMLError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeMLError(w, http.StatusNotFound, "mlops endpoint not found")
	}
}
