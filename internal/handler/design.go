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

// DesignHandler exposes HTTP endpoints for ITIL 4 Service Design & Transition Packages
type DesignHandler struct {
	svc service.DesignService
}

// GlobalDesignHandler is the singleton handler instance
var GlobalDesignHandler *DesignHandler

// InitDesignHandler initializes the global DesignHandler singleton
func InitDesignHandler(svc service.DesignService) {
	GlobalDesignHandler = &DesignHandler{svc: svc}
}

// NewDesignHandler creates a new DesignHandler instance
func NewDesignHandler(svc service.DesignService) *DesignHandler {
	return &DesignHandler{svc: svc}
}

func getDesignWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getDesignUser(r *http.Request) string {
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

func writeDesignJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeDesignError(w http.ResponseWriter, status int, msg string) {
	writeDesignJSON(w, status, map[string]string{"error": msg})
}

func handleDesignError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrDesignPackageNotFound):
		writeDesignError(w, http.StatusNotFound, "service design package not found")
	case errors.Is(err, service.ErrDesignPackageCodeConflict):
		writeDesignError(w, http.StatusConflict, "service design package with this code already exists in workspace")
	case errors.Is(err, service.ErrDesignRequirementNotFound):
		writeDesignError(w, http.StatusNotFound, "design requirement not found")
	case errors.Is(err, service.ErrORRCheckNotFound):
		writeDesignError(w, http.StatusNotFound, "operational readiness check not found")
	default:
		writeDesignError(w, http.StatusBadRequest, err.Error())
	}
}

// ListPackages handles GET /v2/design/packages
func (h *DesignHandler) ListPackages(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DesignPackageFilter{
		WorkspaceID: getDesignWorkspaceID(r),
		PackageType: q.Get("package_type"),
		ServiceTier: q.Get("service_tier"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	packages, total, err := h.svc.ListPackages(r.Context(), filter)
	if err != nil {
		handleDesignError(w, err)
		return
	}

	writeDesignJSON(w, http.StatusOK, map[string]interface{}{
		"packages": packages,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

// CreatePackage handles POST /v2/design/packages
func (h *DesignHandler) CreatePackage(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDesignPackageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getDesignUser(r)
	}

	pkg, err := h.svc.CreatePackage(r.Context(), getDesignWorkspaceID(r), req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusCreated, pkg)
}

// GetPackageByID handles GET /v2/design/packages/{id}
func (h *DesignHandler) GetPackageByID(w http.ResponseWriter, r *http.Request, id string) {
	pkg, err := h.svc.GetPackageByID(r.Context(), id)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, pkg)
}

// UpdatePackage handles PUT /v2/design/packages/{id}
func (h *DesignHandler) UpdatePackage(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDesignPackageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pkg, err := h.svc.UpdatePackage(r.Context(), id, req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, pkg)
}

// DeletePackage handles DELETE /v2/design/packages/{id}
func (h *DesignHandler) DeletePackage(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePackage(r.Context(), id); err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, map[string]string{"message": "service design package deleted"})
}

// ListRequirements handles GET /v2/design/requirements
func (h *DesignHandler) ListRequirements(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DesignRequirementFilter{
		WorkspaceID: getDesignWorkspaceID(r),
		PackageID:   q.Get("package_id"),
		Category:    q.Get("category"),
		Priority:    q.Get("priority"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	reqs, total, err := h.svc.ListRequirements(r.Context(), filter)
	if err != nil {
		handleDesignError(w, err)
		return
	}

	writeDesignJSON(w, http.StatusOK, map[string]interface{}{
		"requirements": reqs,
		"total":        total,
		"limit":        filter.Limit,
		"offset":       filter.Offset,
	})
}

// CreateRequirement handles POST /v2/design/requirements
func (h *DesignHandler) CreateRequirement(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDesignRequirementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	nfr, err := h.svc.CreateRequirement(r.Context(), getDesignWorkspaceID(r), req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusCreated, nfr)
}

// GetRequirementByID handles GET /v2/design/requirements/{id}
func (h *DesignHandler) GetRequirementByID(w http.ResponseWriter, r *http.Request, id string) {
	nfr, err := h.svc.GetRequirementByID(r.Context(), id)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, nfr)
}

// UpdateRequirement handles PUT /v2/design/requirements/{id}
func (h *DesignHandler) UpdateRequirement(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDesignRequirementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	nfr, err := h.svc.UpdateRequirement(r.Context(), id, req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, nfr)
}

// DeleteRequirement handles DELETE /v2/design/requirements/{id}
func (h *DesignHandler) DeleteRequirement(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRequirement(r.Context(), id); err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, map[string]string{"message": "design requirement deleted"})
}

// ListORRChecks handles GET /v2/design/readiness
func (h *DesignHandler) ListORRChecks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ORRCheckFilter{
		WorkspaceID: getDesignWorkspaceID(r),
		PackageID:   q.Get("package_id"),
		CheckArea:   q.Get("check_area"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	checks, total, err := h.svc.ListORRChecks(r.Context(), filter)
	if err != nil {
		handleDesignError(w, err)
		return
	}

	writeDesignJSON(w, http.StatusOK, map[string]interface{}{
		"readiness_checks": checks,
		"total":            total,
		"limit":            filter.Limit,
		"offset":           filter.Offset,
	})
}

// CreateORRCheck handles POST /v2/design/readiness
func (h *DesignHandler) CreateORRCheck(w http.ResponseWriter, r *http.Request) {
	var req model.CreateORRCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getDesignUser(r)
	}

	chk, err := h.svc.CreateORRCheck(r.Context(), getDesignWorkspaceID(r), req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusCreated, chk)
}

// GetORRCheckByID handles GET /v2/design/readiness/{id}
func (h *DesignHandler) GetORRCheckByID(w http.ResponseWriter, r *http.Request, id string) {
	chk, err := h.svc.GetORRCheckByID(r.Context(), id)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, chk)
}

// UpdateORRCheck handles PUT /v2/design/readiness/{id}
func (h *DesignHandler) UpdateORRCheck(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateORRCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDesignError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	chk, err := h.svc.UpdateORRCheck(r.Context(), id, req)
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, chk)
}

// DeleteORRCheck handles DELETE /v2/design/readiness/{id}
func (h *DesignHandler) DeleteORRCheck(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteORRCheck(r.Context(), id); err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, map[string]string{"message": "operational readiness check deleted"})
}

// GetDesignAnalytics handles GET /v2/design/analytics
func (h *DesignHandler) GetDesignAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetDesignAnalytics(r.Context(), getDesignWorkspaceID(r))
	if err != nil {
		handleDesignError(w, err)
		return
	}
	writeDesignJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/design/* HTTP requests
func (h *DesignHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/design")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetDesignAnalytics(w, r)
			return
		}
		writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "packages":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListPackages(w, r)
			case http.MethodPost:
				h.CreatePackage(w, r)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetPackageByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdatePackage(w, r, id)
			case http.MethodDelete:
				h.DeletePackage(w, r, id)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "requirements":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListRequirements(w, r)
			case http.MethodPost:
				h.CreateRequirement(w, r)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetRequirementByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateRequirement(w, r, id)
			case http.MethodDelete:
				h.DeleteRequirement(w, r, id)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "readiness":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListORRChecks(w, r)
			case http.MethodPost:
				h.CreateORRCheck(w, r)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetORRCheckByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateORRCheck(w, r, id)
			case http.MethodDelete:
				h.DeleteORRCheck(w, r, id)
			default:
				writeDesignError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
	}

	writeDesignError(w, http.StatusNotFound, "route not found")
}
