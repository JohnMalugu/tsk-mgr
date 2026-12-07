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

// ValueStreamHandler exposes HTTP endpoints for ITIL 4 Value Stream Mapping
type ValueStreamHandler struct {
	svc service.ValueStreamService
}

// GlobalValueStreamHandler is the singleton handler instance
var GlobalValueStreamHandler *ValueStreamHandler

// InitValueStreamHandler initializes the global ValueStreamHandler singleton
func InitValueStreamHandler(svc service.ValueStreamService) {
	GlobalValueStreamHandler = &ValueStreamHandler{svc: svc}
}

func getVSWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getVSUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeVSJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeVSError(w http.ResponseWriter, status int, msg string) {
	writeVSJSON(w, status, map[string]string{"error": msg})
}

func handleVSError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrVSStageNotFound):
		writeVSError(w, http.StatusNotFound, "value stream stage not found")
	case errors.Is(err, service.ErrVSStageCodeConflict):
		writeVSError(w, http.StatusConflict, "value stream stage with this code already exists in workspace")
	default:
		writeVSError(w, http.StatusBadRequest, err.Error())
	}
}

func (h *ValueStreamHandler) ListStages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ValueStreamStageFilter{
		WorkspaceID:    getVSWorkspaceID(r),
		StreamName:     q.Get("stream_name"),
		StageType:      q.Get("stage_type"),
		Status:         q.Get("status"),
		BottleneckOnly: q.Get("bottleneck_only") == "true",
		Limit:          limit,
		Offset:         offset,
	}

	stages, total, err := h.svc.ListStages(r.Context(), filter)
	if err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusOK, map[string]interface{}{
		"stages": stages,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *ValueStreamHandler) CreateStage(w http.ResponseWriter, r *http.Request) {
	var req model.CreateVSStageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeVSError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getVSUser(r)
	}
	st, err := h.svc.CreateStage(r.Context(), getVSWorkspaceID(r), req)
	if err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusCreated, st)
}

func (h *ValueStreamHandler) GetStageByID(w http.ResponseWriter, r *http.Request, id string) {
	st, err := h.svc.GetStageByID(r.Context(), id)
	if err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusOK, st)
}

func (h *ValueStreamHandler) UpdateStage(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateVSStageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeVSError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	st, err := h.svc.UpdateStage(r.Context(), id, req)
	if err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusOK, st)
}

func (h *ValueStreamHandler) DeleteStage(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteStage(r.Context(), id); err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusOK, map[string]string{"message": "value stream stage deleted"})
}

func (h *ValueStreamHandler) GetValueStreamAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetValueStreamAnalytics(r.Context(), getVSWorkspaceID(r))
	if err != nil {
		handleVSError(w, err)
		return
	}
	writeVSJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/valuestream/* HTTP requests
func (h *ValueStreamHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/valuestream")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetValueStreamAnalytics(w, r)
			return
		}
		writeVSError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	if parts[0] == "stages" {
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListStages(w, r)
			case http.MethodPost:
				h.CreateStage(w, r)
			default:
				writeVSError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetStageByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateStage(w, r, id)
			case http.MethodDelete:
				h.DeleteStage(w, r, id)
			default:
				writeVSError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
	}

	writeVSError(w, http.StatusNotFound, "route not found")
}
