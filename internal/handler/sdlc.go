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

// SDLCHandler exposes HTTP endpoints for ITIL 4 Software Development & Lifecycle Governance
type SDLCHandler struct {
	svc service.SDLCService
}

// GlobalSDLCHandler is the singleton handler instance
var GlobalSDLCHandler *SDLCHandler

// InitSDLCHandler initializes the global SDLCHandler singleton
func InitSDLCHandler(svc service.SDLCService) {
	GlobalSDLCHandler = &SDLCHandler{svc: svc}
}

func getSDLCWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getSDLCUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeSDLCJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeSDLCError(w http.ResponseWriter, status int, msg string) {
	writeSDLCJSON(w, status, map[string]string{"error": msg})
}

func handleSDLCError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrSDLCArtifactNotFound):
		writeSDLCError(w, http.StatusNotFound, "SDLC artifact not found")
	case errors.Is(err, service.ErrSDLCArtifactCodeConflict):
		writeSDLCError(w, http.StatusConflict, "SDLC artifact with this code already exists in workspace")
	default:
		writeSDLCError(w, http.StatusBadRequest, err.Error())
	}
}

func (h *SDLCHandler) ListArtifacts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.SDLCArtifactFilter{
		WorkspaceID:  getSDLCWorkspaceID(r),
		ArtifactType: q.Get("artifact_type"),
		Language:     q.Get("language"),
		CICDMaturity: q.Get("cicd_maturity"),
		Status:       q.Get("status"),
		Search:       q.Get("search"),
		Limit:        limit,
		Offset:       offset,
	}

	artifacts, total, err := h.svc.ListArtifacts(r.Context(), filter)
	if err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusOK, map[string]interface{}{
		"repositories": artifacts,
		"total":        total,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

func (h *SDLCHandler) CreateArtifact(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSDLCArtifactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSDLCError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getSDLCUser(r)
	}
	a, err := h.svc.CreateArtifact(r.Context(), getSDLCWorkspaceID(r), req)
	if err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusCreated, a)
}

func (h *SDLCHandler) GetArtifactByID(w http.ResponseWriter, r *http.Request, id string) {
	a, err := h.svc.GetArtifactByID(r.Context(), id)
	if err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusOK, a)
}

func (h *SDLCHandler) UpdateArtifact(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSDLCArtifactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSDLCError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	a, err := h.svc.UpdateArtifact(r.Context(), id, req)
	if err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusOK, a)
}

func (h *SDLCHandler) DeleteArtifact(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteArtifact(r.Context(), id); err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusOK, map[string]string{"message": "SDLC artifact deleted"})
}

func (h *SDLCHandler) GetSDLCAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetSDLCAnalytics(r.Context(), getSDLCWorkspaceID(r))
	if err != nil {
		handleSDLCError(w, err)
		return
	}
	writeSDLCJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/sdlc/* HTTP requests
func (h *SDLCHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/sdlc")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetSDLCAnalytics(w, r)
			return
		}
		writeSDLCError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	if parts[0] == "repositories" {
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListArtifacts(w, r)
			case http.MethodPost:
				h.CreateArtifact(w, r)
			default:
				writeSDLCError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetArtifactByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateArtifact(w, r, id)
			case http.MethodDelete:
				h.DeleteArtifact(w, r, id)
			default:
				writeSDLCError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
	}

	writeSDLCError(w, http.StatusNotFound, "route not found")
}
