package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// PostmortemHandler exposes HTTP endpoints for Enterprise Incident Postmortems & Retrospectives
type PostmortemHandler struct {
	svc service.PostmortemService
}

// GlobalPostmortemHandler is the singleton handler instance
var GlobalPostmortemHandler *PostmortemHandler

// InitPostmortemHandler initializes the global PostmortemHandler singleton
func InitPostmortemHandler(svc service.PostmortemService) {
	GlobalPostmortemHandler = &PostmortemHandler{svc: svc}
}

func getPMWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writePMJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writePMError(w http.ResponseWriter, status int, msg string) {
	writePMJSON(w, status, map[string]string{"error": msg})
}

func parsePMPagination(r *http.Request) (int, int) {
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

// HandleCreatePostmortem handles POST /v2/postmortems/reports
func (h *PostmortemHandler) HandleCreatePostmortem(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePostmortemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getPMWorkspaceID(r)
	}
	pm, err := h.svc.CreatePostmortem(req)
	if err != nil {
		writePMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writePMJSON(w, http.StatusCreated, pm)
}

// HandleListPostmortems handles GET /v2/postmortems/reports
func (h *PostmortemHandler) HandleListPostmortems(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePMPagination(r)
	filter := model.PostmortemFilter{
		WorkspaceID: getPMWorkspaceID(r),
		Severity:    r.URL.Query().Get("severity"),
		Status:      r.URL.Query().Get("status"),
		Search:      r.URL.Query().Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListPostmortems(filter)
	if err != nil {
		writePMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, map[string]any{
		"postmortems": items,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleGetPostmortem handles GET /v2/postmortems/reports/{id}
func (h *PostmortemHandler) HandleGetPostmortem(w http.ResponseWriter, r *http.Request, id string) {
	pm, err := h.svc.GetPostmortem(id)
	if err != nil {
		writePMError(w, http.StatusNotFound, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, pm)
}

// HandlePublishPostmortem handles POST /v2/postmortems/reports/{id}/publish
func (h *PostmortemHandler) HandlePublishPostmortem(w http.ResponseWriter, r *http.Request, id string) {
	pm, err := h.svc.PublishPostmortem(id)
	if err != nil {
		writePMError(w, http.StatusNotFound, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, pm)
}

// HandleDeletePostmortem handles DELETE /v2/postmortems/reports/{id}
func (h *PostmortemHandler) HandleDeletePostmortem(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePostmortem(id); err != nil {
		writePMError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateActionItem handles POST /v2/postmortems/actions
func (h *PostmortemHandler) HandleCreateActionItem(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePostmortemActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writePMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getPMWorkspaceID(r)
	}
	item, err := h.svc.CreateActionItem(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writePMError(w, status, err.Error())
		return
	}
	writePMJSON(w, http.StatusCreated, item)
}

// HandleListActionItems handles GET /v2/postmortems/actions
func (h *PostmortemHandler) HandleListActionItems(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePMPagination(r)
	filter := model.PostmortemActionFilter{
		WorkspaceID:  getPMWorkspaceID(r),
		PostmortemID: r.URL.Query().Get("postmortem_id"),
		Status:       r.URL.Query().Get("status"),
		Priority:     r.URL.Query().Get("priority"),
		Limit:        limit,
		Offset:       offset,
	}
	items, total, err := h.svc.ListActionItems(filter)
	if err != nil {
		writePMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, map[string]any{
		"actions": items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleCompleteActionItem handles POST /v2/postmortems/actions/{id}/complete
func (h *PostmortemHandler) HandleCompleteActionItem(w http.ResponseWriter, r *http.Request, id string) {
	item, err := h.svc.CompleteActionItem(id)
	if err != nil {
		writePMError(w, http.StatusNotFound, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, item)
}

// HandleDeleteActionItem handles DELETE /v2/postmortems/actions/{id}
func (h *PostmortemHandler) HandleDeleteActionItem(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteActionItem(id); err != nil {
		writePMError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/postmortems/analytics
func (h *PostmortemHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getPMWorkspaceID(r))
	if err != nil {
		writePMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writePMJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/postmortems/* routes
func (h *PostmortemHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/postmortems")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/reports":
		switch r.Method {
		case http.MethodGet:
			h.HandleListPostmortems(w, r)
		case http.MethodPost:
			h.HandleCreatePostmortem(w, r)
		default:
			writePMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/reports/"):
		rest := strings.TrimPrefix(path, "/reports/")
		if strings.HasSuffix(rest, "/publish") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/publish")
			h.HandlePublishPostmortem(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPostmortem(w, r, rest)
		case http.MethodDelete:
			h.HandleDeletePostmortem(w, r, rest)
		default:
			writePMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/actions":
		switch r.Method {
		case http.MethodGet:
			h.HandleListActionItems(w, r)
		case http.MethodPost:
			h.HandleCreateActionItem(w, r)
		default:
			writePMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/actions/"):
		rest := strings.TrimPrefix(path, "/actions/")
		if strings.HasSuffix(rest, "/complete") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/complete")
			h.HandleCompleteActionItem(w, r, id)
			return
		}
		if r.Method == http.MethodDelete {
			h.HandleDeleteActionItem(w, r, rest)
			return
		}
		writePMError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	writePMError(w, http.StatusNotFound, "postmortem route not found")
}
