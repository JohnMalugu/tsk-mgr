package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// InfraHandler exposes HTTP endpoints for ITIL 4 Infrastructure & Platform Management
type InfraHandler struct {
	svc service.InfraService
}

// GlobalInfraHandler is the singleton handler instance
var GlobalInfraHandler *InfraHandler

// InitInfraHandler initializes the global InfraHandler singleton
func InitInfraHandler(svc service.InfraService) {
	GlobalInfraHandler = &InfraHandler{svc: svc}
}

// NewInfraHandler creates a new InfraHandler instance
func NewInfraHandler(svc service.InfraService) *InfraHandler {
	return &InfraHandler{svc: svc}
}

func getInfraWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getInfraUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	if uid := r.URL.Query().Get("user_id"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeInfraJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeInfraError(w http.ResponseWriter, status int, msg string) {
	writeInfraJSON(w, status, map[string]string{"error": msg})
}

func handleInfraError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInfraClusterNotFound):
		writeInfraError(w, http.StatusNotFound, "infrastructure cluster not found")
	case errors.Is(err, service.ErrInfraClusterCodeConflict):
		writeInfraError(w, http.StatusConflict, "infrastructure cluster with this code already exists in workspace")
	case errors.Is(err, service.ErrMaintWindowNotFound):
		writeInfraError(w, http.StatusNotFound, "maintenance window not found")
	default:
		writeInfraError(w, http.StatusBadRequest, err.Error())
	}
}

func (h *InfraHandler) ListClusters(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.InfraClusterFilter{
		WorkspaceID:  getInfraWorkspaceID(r),
		ClusterType:  q.Get("cluster_type"),
		Provider:     q.Get("provider"),
		Environment:  q.Get("environment"),
		HealthStatus: q.Get("health_status"),
		Search:       q.Get("search"),
		Limit:        limit,
		Offset:       offset,
	}

	clusters, total, err := h.svc.ListClusters(r.Context(), filter)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, map[string]interface{}{
		"clusters": clusters,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

func (h *InfraHandler) CreateCluster(w http.ResponseWriter, r *http.Request) {
	var req model.CreateInfraClusterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeInfraError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getInfraUser(r)
	}
	c, err := h.svc.CreateCluster(r.Context(), getInfraWorkspaceID(r), req)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusCreated, c)
}

func (h *InfraHandler) GetClusterByID(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.GetClusterByID(r.Context(), id)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, c)
}

func (h *InfraHandler) UpdateCluster(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateInfraClusterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeInfraError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	c, err := h.svc.UpdateCluster(r.Context(), id, req)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, c)
}

func (h *InfraHandler) DeleteCluster(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCluster(r.Context(), id); err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, map[string]string{"message": "infrastructure cluster deleted"})
}

func (h *InfraHandler) ListMaintenance(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.MaintenanceWindowFilter{
		WorkspaceID: getInfraWorkspaceID(r),
		ClusterID:   q.Get("cluster_id"),
		MaintType:   q.Get("maint_type"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	windows, total, err := h.svc.ListMaintenance(r.Context(), filter)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, map[string]interface{}{
		"maintenance_windows": windows,
		"total":               total,
		"limit":               filter.Limit,
		"offset":              filter.Offset,
	})
}

func (h *InfraHandler) ScheduleMaintenance(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMaintenanceWindowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeInfraError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getInfraUser(r)
	}
	m, err := h.svc.ScheduleMaintenance(r.Context(), getInfraWorkspaceID(r), req)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusCreated, m)
}

func (h *InfraHandler) GetMaintenanceByID(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.GetMaintenanceByID(r.Context(), id)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, m)
}

func (h *InfraHandler) CompleteMaintenance(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.CompleteMaintenance(r.Context(), id)
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, m)
}

func (h *InfraHandler) DeleteMaintenance(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteMaintenance(r.Context(), id); err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, map[string]string{"message": "maintenance window deleted"})
}

func (h *InfraHandler) GetInfraAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetInfraAnalytics(r.Context(), getInfraWorkspaceID(r))
	if err != nil {
		handleInfraError(w, err)
		return
	}
	writeInfraJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/infrastructure/* HTTP requests
func (h *InfraHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/infrastructure")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetInfraAnalytics(w, r)
			return
		}
		writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "clusters":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListClusters(w, r)
			case http.MethodPost:
				h.CreateCluster(w, r)
			default:
				writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetClusterByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateCluster(w, r, id)
			case http.MethodDelete:
				h.DeleteCluster(w, r, id)
			default:
				writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "maintenance":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListMaintenance(w, r)
			case http.MethodPost:
				h.ScheduleMaintenance(w, r)
			default:
				writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetMaintenanceByID(w, r, id)
			case http.MethodDelete:
				h.DeleteMaintenance(w, r, id)
			default:
				writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "complete" {
			if r.Method == http.MethodPost {
				h.CompleteMaintenance(w, r, parts[1])
				return
			}
			writeInfraError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	writeInfraError(w, http.StatusNotFound, "route not found")
}
