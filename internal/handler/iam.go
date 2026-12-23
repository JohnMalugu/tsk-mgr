package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// IAMHandler exposes HTTP endpoints for Enterprise Zero-Trust IAM, Policies, Access Reviews & Privileged Sessions
type IAMHandler struct {
	svc service.IAMService
}

// GlobalIAMHandler is the singleton handler instance
var GlobalIAMHandler *IAMHandler

// InitIAMHandler initializes the global IAMHandler singleton
func InitIAMHandler(svc service.IAMService) {
	GlobalIAMHandler = &IAMHandler{svc: svc}
}

func getIAMWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeIAMJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeIAMError(w http.ResponseWriter, status int, msg string) {
	writeIAMJSON(w, status, map[string]string{"error": msg})
}

func parseIAMPagination(r *http.Request) (int, int) {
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

// HandleCreateRole handles POST /v2/iam/roles
func (h *IAMHandler) HandleCreateRole(w http.ResponseWriter, r *http.Request) {
	var req model.CreateIAMRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIAMWorkspaceID(r)
	}
	role, err := h.svc.CreateRole(req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusCreated, role)
}

// HandleListRoles handles GET /v2/iam/roles
func (h *IAMHandler) HandleListRoles(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIAMPagination(r)
	q := r.URL.Query()
	filter := model.IAMRoleFilter{
		WorkspaceID: getIAMWorkspaceID(r),
		RiskTier:    q.Get("risk_tier"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListRoles(filter)
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]any{
		"roles":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetRole handles GET /v2/iam/roles/{id}
func (h *IAMHandler) HandleGetRole(w http.ResponseWriter, r *http.Request, id string) {
	role, err := h.svc.GetRole(id)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, role)
}

// HandleUpdateRole handles PUT/PATCH /v2/iam/roles/{id}
func (h *IAMHandler) HandleUpdateRole(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateIAMRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	role, err := h.svc.UpdateRole(id, req)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, role)
}

// HandleDeleteRole handles DELETE /v2/iam/roles/{id}
func (h *IAMHandler) HandleDeleteRole(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRole(id); err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddPolicy handles POST /v2/iam/roles/{id}/policies
func (h *IAMHandler) HandleAddPolicy(w http.ResponseWriter, r *http.Request, roleID string) {
	var req model.CreateIAMPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.RoleID == "" {
		req.RoleID = roleID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIAMWorkspaceID(r)
	}
	pol, err := h.svc.AddPolicy(req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusCreated, pol)
}

// HandleListPolicies handles GET /v2/iam/roles/{id}/policies
func (h *IAMHandler) HandleListPolicies(w http.ResponseWriter, r *http.Request, roleID string) {
	items, err := h.svc.ListPolicies(roleID)
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]any{
		"role_id":  roleID,
		"policies": items,
	})
}

// HandleDeletePolicy handles DELETE /v2/iam/policies/{id}
func (h *IAMHandler) HandleDeletePolicy(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePolicy(id); err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGrantAccess handles POST /v2/iam/grants
func (h *IAMHandler) HandleGrantAccess(w http.ResponseWriter, r *http.Request) {
	var req model.GrantAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIAMWorkspaceID(r)
	}
	g, err := h.svc.GrantAccess(req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusCreated, g)
}

// HandleListGrants handles GET /v2/iam/grants
func (h *IAMHandler) HandleListGrants(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIAMPagination(r)
	q := r.URL.Query()
	filter := model.IAMAccessGrantFilter{
		WorkspaceID: getIAMWorkspaceID(r),
		RoleID:      q.Get("role_id"),
		Principal:   q.Get("principal"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListGrants(filter)
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]any{
		"grants": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetGrant handles GET /v2/iam/grants/{id}
func (h *IAMHandler) HandleGetGrant(w http.ResponseWriter, r *http.Request, id string) {
	g, err := h.svc.GetGrant(id)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, g)
}

// HandleRevokeGrant handles POST /v2/iam/grants/{id}/revoke
func (h *IAMHandler) HandleRevokeGrant(w http.ResponseWriter, r *http.Request, id string) {
	g, err := h.svc.RevokeGrant(id)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, g)
}

// HandleDeleteGrant handles DELETE /v2/iam/grants/{id}
func (h *IAMHandler) HandleDeleteGrant(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteGrant(id); err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateReview handles POST /v2/iam/reviews
func (h *IAMHandler) HandleCreateReview(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAccessReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIAMWorkspaceID(r)
	}
	rev, err := h.svc.CreateReview(req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusCreated, rev)
}

// HandleListReviews handles GET /v2/iam/reviews
func (h *IAMHandler) HandleListReviews(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIAMPagination(r)
	q := r.URL.Query()
	filter := model.IAMAccessReviewFilter{
		WorkspaceID: getIAMWorkspaceID(r),
		GrantID:     q.Get("grant_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListReviews(filter)
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]any{
		"reviews": items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleDecideReview handles POST /v2/iam/reviews/{id}/decide
func (h *IAMHandler) HandleDecideReview(w http.ResponseWriter, r *http.Request, id string) {
	var req model.DecideAccessReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	rev, err := h.svc.DecideReview(id, req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, rev)
}

// HandleDeleteReview handles DELETE /v2/iam/reviews/{id}
func (h *IAMHandler) HandleDeleteReview(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReview(id); err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleStartSession handles POST /v2/iam/sessions
func (h *IAMHandler) HandleStartSession(w http.ResponseWriter, r *http.Request) {
	var req model.StartPrivilegedSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIAMError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIAMWorkspaceID(r)
	}
	sess, err := h.svc.StartSession(req)
	if err != nil {
		writeIAMError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusCreated, sess)
}

// HandleListSessions handles GET /v2/iam/sessions
func (h *IAMHandler) HandleListSessions(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIAMPagination(r)
	q := r.URL.Query()
	filter := model.IAMPrivilegedSessionFilter{
		WorkspaceID: getIAMWorkspaceID(r),
		RoleID:      q.Get("role_id"),
		Principal:   q.Get("principal"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListSessions(filter)
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]any{
		"sessions": items,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleGetSession handles GET /v2/iam/sessions/{id}
func (h *IAMHandler) HandleGetSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, err := h.svc.GetSession(id)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, sess)
}

// HandleTerminateSession handles POST /v2/iam/sessions/{id}/terminate
func (h *IAMHandler) HandleTerminateSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, err := h.svc.TerminateSession(id)
	if err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, sess)
}

// HandleDeleteSession handles DELETE /v2/iam/sessions/{id}
func (h *IAMHandler) HandleDeleteSession(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSession(id); err != nil {
		writeIAMError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/iam/analytics
func (h *IAMHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getIAMWorkspaceID(r))
	if err != nil {
		writeIAMError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIAMJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/iam/* requests
func (h *IAMHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/iam")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "roles":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateRole(w, r)
		case http.MethodGet:
			h.HandleListRoles(w, r)
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "roles":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetRole(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateRole(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteRole(w, r, parts[1])
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "roles" && parts[2] == "policies":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddPolicy(w, r, parts[1])
		case http.MethodGet:
			h.HandleListPolicies(w, r, parts[1])
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "policies":
		if r.Method == http.MethodDelete {
			h.HandleDeletePolicy(w, r, parts[1])
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "grants":
		switch r.Method {
		case http.MethodPost:
			h.HandleGrantAccess(w, r)
		case http.MethodGet:
			h.HandleListGrants(w, r)
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "grants":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetGrant(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteGrant(w, r, parts[1])
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "grants" && parts[2] == "revoke":
		if r.Method == http.MethodPost {
			h.HandleRevokeGrant(w, r, parts[1])
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "reviews":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateReview(w, r)
		case http.MethodGet:
			h.HandleListReviews(w, r)
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "reviews":
		if r.Method == http.MethodDelete {
			h.HandleDeleteReview(w, r, parts[1])
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "reviews" && parts[2] == "decide":
		if r.Method == http.MethodPost {
			h.HandleDecideReview(w, r, parts[1])
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "sessions":
		switch r.Method {
		case http.MethodPost:
			h.HandleStartSession(w, r)
		case http.MethodGet:
			h.HandleListSessions(w, r)
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "sessions":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetSession(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteSession(w, r, parts[1])
		default:
			writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "sessions" && parts[2] == "terminate":
		if r.Method == http.MethodPost {
			h.HandleTerminateSession(w, r, parts[1])
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeIAMError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeIAMError(w, http.StatusNotFound, "IAM endpoint not found")
	}
}
