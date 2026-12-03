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

// OCMHandler exposes HTTP endpoints for ITIL 4 Organizational Change Management
type OCMHandler struct {
	svc service.OCMService
}

// GlobalOCMHandler is the singleton handler instance
var GlobalOCMHandler *OCMHandler

// InitOCMHandler initializes the global OCMHandler singleton
func InitOCMHandler(svc service.OCMService) {
	GlobalOCMHandler = &OCMHandler{svc: svc}
}

// NewOCMHandler creates a new OCMHandler instance
func NewOCMHandler(svc service.OCMService) *OCMHandler {
	return &OCMHandler{svc: svc}
}

func getOCMWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getOCMUser(r *http.Request) string {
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

func writeOCMJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeOCMError(w http.ResponseWriter, status int, msg string) {
	writeOCMJSON(w, status, map[string]string{"error": msg})
}

func handleOCMError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrOCMProgramNotFound):
		writeOCMError(w, http.StatusNotFound, "OCM program not found")
	case errors.Is(err, service.ErrOCMProgramCodeConflict):
		writeOCMError(w, http.StatusConflict, "OCM program with this code already exists in workspace")
	case errors.Is(err, service.ErrOCMAssessmentNotFound):
		writeOCMError(w, http.StatusNotFound, "OCM assessment not found")
	case errors.Is(err, service.ErrOCMCommNotFound):
		writeOCMError(w, http.StatusNotFound, "OCM communication not found")
	default:
		writeOCMError(w, http.StatusBadRequest, err.Error())
	}
}

// Programs
func (h *OCMHandler) ListPrograms(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.OCMProgramFilter{
		WorkspaceID: getOCMWorkspaceID(r),
		ProgramType: q.Get("program_type"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	programs, total, err := h.svc.ListPrograms(r.Context(), filter)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]interface{}{
		"programs": programs,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

func (h *OCMHandler) CreateProgram(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOCMProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeOCMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ChangeLeadID == "" {
		req.ChangeLeadID = getOCMUser(r)
	}
	p, err := h.svc.CreateProgram(r.Context(), getOCMWorkspaceID(r), req)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusCreated, p)
}

func (h *OCMHandler) GetProgramByID(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetProgramByID(r.Context(), id)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, p)
}

func (h *OCMHandler) UpdateProgram(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateOCMProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeOCMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, err := h.svc.UpdateProgram(r.Context(), id, req)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, p)
}

func (h *OCMHandler) DeleteProgram(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteProgram(r.Context(), id); err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]string{"message": "OCM program deleted"})
}

// ADKAR Assessments
func (h *OCMHandler) ListAssessments(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.OCMAssessmentFilter{
		WorkspaceID:   getOCMWorkspaceID(r),
		ProgramID:     q.Get("program_id"),
		AudienceGroup: q.Get("audience_group"),
		Limit:         limit,
		Offset:        offset,
	}

	assessments, total, err := h.svc.ListAssessments(r.Context(), filter)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]interface{}{
		"assessments": assessments,
		"total":       total,
		"limit":       filter.Limit,
		"offset":      filter.Offset,
	})
}

func (h *OCMHandler) RecordAssessment(w http.ResponseWriter, r *http.Request) {
	var req model.RecordOCMAssessmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeOCMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AssessedBy == "" {
		req.AssessedBy = getOCMUser(r)
	}
	a, err := h.svc.RecordAssessment(r.Context(), getOCMWorkspaceID(r), req)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusCreated, a)
}

func (h *OCMHandler) GetAssessmentByID(w http.ResponseWriter, r *http.Request, id string) {
	a, err := h.svc.GetAssessmentByID(r.Context(), id)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, a)
}

func (h *OCMHandler) DeleteAssessment(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAssessment(r.Context(), id); err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]string{"message": "OCM assessment deleted"})
}

// Communications
func (h *OCMHandler) ListCommunications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.OCMCommunicationFilter{
		WorkspaceID: getOCMWorkspaceID(r),
		ProgramID:   q.Get("program_id"),
		Channel:     q.Get("channel"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	comms, total, err := h.svc.ListCommunications(r.Context(), filter)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]interface{}{
		"communications": comms,
		"total":          total,
		"limit":          filter.Limit,
		"offset":         filter.Offset,
	})
}

func (h *OCMHandler) CreateCommunication(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOCMCommunicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeOCMError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getOCMUser(r)
	}
	c, err := h.svc.CreateCommunication(r.Context(), getOCMWorkspaceID(r), req)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusCreated, c)
}

func (h *OCMHandler) GetCommunicationByID(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.GetCommunicationByID(r.Context(), id)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, c)
}

func (h *OCMHandler) SendCommunication(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.SendCommunication(r.Context(), id)
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, c)
}

func (h *OCMHandler) DeleteCommunication(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCommunication(r.Context(), id); err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, map[string]string{"message": "OCM communication deleted"})
}

// Analytics
func (h *OCMHandler) GetOCMAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetOCMAnalytics(r.Context(), getOCMWorkspaceID(r))
	if err != nil {
		handleOCMError(w, err)
		return
	}
	writeOCMJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/ocm/* HTTP requests
func (h *OCMHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/ocm")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetOCMAnalytics(w, r)
			return
		}
		writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "programs":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListPrograms(w, r)
			case http.MethodPost:
				h.CreateProgram(w, r)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetProgramByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateProgram(w, r, id)
			case http.MethodDelete:
				h.DeleteProgram(w, r, id)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "assessments":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListAssessments(w, r)
			case http.MethodPost:
				h.RecordAssessment(w, r)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetAssessmentByID(w, r, id)
			case http.MethodDelete:
				h.DeleteAssessment(w, r, id)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "communications":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListCommunications(w, r)
			case http.MethodPost:
				h.CreateCommunication(w, r)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetCommunicationByID(w, r, id)
			case http.MethodDelete:
				h.DeleteCommunication(w, r, id)
			default:
				writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "send" {
			if r.Method == http.MethodPost {
				h.SendCommunication(w, r, parts[1])
				return
			}
			writeOCMError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	writeOCMError(w, http.StatusNotFound, "route not found")
}
