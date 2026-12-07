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

var (
	_ = strings.TrimPrefix
)

// DriftHandler exposes HTTP endpoints for ITIL 4 Configuration Drift Detection
type DriftHandler struct {
	svc service.DriftService
}

// GlobalDriftHandler is the singleton handler instance
var GlobalDriftHandler *DriftHandler

// InitDriftHandler initializes the global DriftHandler singleton
func InitDriftHandler(svc service.DriftService) {
	GlobalDriftHandler = &DriftHandler{svc: svc}
}

func getDriftWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getDriftUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeDriftJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeDriftError(w http.ResponseWriter, status int, msg string) {
	writeDriftJSON(w, status, map[string]string{"error": msg})
}

func handleDriftError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrDriftBaselineNotFound):
		writeDriftError(w, http.StatusNotFound, "configuration baseline not found")
	case errors.Is(err, service.ErrDriftBaselineCodeConflict):
		writeDriftError(w, http.StatusConflict, "configuration baseline with this code already exists in workspace")
	case errors.Is(err, service.ErrDriftFindingNotFound):
		writeDriftError(w, http.StatusNotFound, "drift finding not found")
	default:
		writeDriftError(w, http.StatusBadRequest, err.Error())
	}
}

func (h *DriftHandler) ListBaselines(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ConfigBaselineFilter{
		WorkspaceID:  getDriftWorkspaceID(r),
		BaselineType: q.Get("baseline_type"),
		Environment:  q.Get("environment"),
		Status:       q.Get("status"),
		Search:       q.Get("search"),
		Limit:        limit,
		Offset:       offset,
	}

	baselines, total, err := h.svc.ListBaselines(r.Context(), filter)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, map[string]interface{}{
		"baselines": baselines,
		"total":     total,
		"limit":     filter.Limit,
		"offset":    filter.Offset,
	})
}

func (h *DriftHandler) CreateBaseline(w http.ResponseWriter, r *http.Request) {
	var req model.CreateConfigBaselineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDriftError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getDriftUser(r)
	}
	b, err := h.svc.CreateBaseline(r.Context(), getDriftWorkspaceID(r), req)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusCreated, b)
}

func (h *DriftHandler) GetBaselineByID(w http.ResponseWriter, r *http.Request, id string) {
	b, err := h.svc.GetBaselineByID(r.Context(), id)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, b)
}

func (h *DriftHandler) UpdateBaseline(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateConfigBaselineRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDriftError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	b, err := h.svc.UpdateBaseline(r.Context(), id, req)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, b)
}

func (h *DriftHandler) DeleteBaseline(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteBaseline(r.Context(), id); err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, map[string]string{"message": "configuration baseline deleted"})
}

func (h *DriftHandler) ListFindings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DriftFindingFilter{
		WorkspaceID: getDriftWorkspaceID(r),
		BaselineID:  q.Get("baseline_id"),
		DriftType:   q.Get("drift_type"),
		Severity:    q.Get("severity"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	findings, total, err := h.svc.ListFindings(r.Context(), filter)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, map[string]interface{}{
		"findings": findings,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

func (h *DriftHandler) RecordFinding(w http.ResponseWriter, r *http.Request) {
	var req model.RecordDriftFindingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDriftError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	f, err := h.svc.RecordFinding(r.Context(), getDriftWorkspaceID(r), req)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusCreated, f)
}

func (h *DriftHandler) GetFindingByID(w http.ResponseWriter, r *http.Request, id string) {
	f, err := h.svc.GetFindingByID(r.Context(), id)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, f)
}

func (h *DriftHandler) RemediateFinding(w http.ResponseWriter, r *http.Request, id string) {
	var req model.RemediateDriftRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.RemediatedBy == "" {
		req.RemediatedBy = getDriftUser(r)
	}
	f, err := h.svc.RemediateFinding(r.Context(), id, req)
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, f)
}

func (h *DriftHandler) DeleteFinding(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteFinding(r.Context(), id); err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, map[string]string{"message": "drift finding deleted"})
}

func (h *DriftHandler) GetDriftAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetDriftAnalytics(r.Context(), getDriftWorkspaceID(r))
	if err != nil {
		handleDriftError(w, err)
		return
	}
	writeDriftJSON(w, http.StatusOK, analytics)
}

// ServeHTTP stub
func (h *DriftHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	writeDriftError(w, http.StatusNotFound, "route not found")
}
