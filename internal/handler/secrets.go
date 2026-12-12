package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// SecretsHandler exposes HTTP endpoints for Enterprise Secrets Vault, Key Rotation & TLS Certificates
type SecretsHandler struct {
	svc service.SecretsService
}

// GlobalSecretsHandler is the singleton handler instance
var GlobalSecretsHandler *SecretsHandler

// InitSecretsHandler initializes the global SecretsHandler singleton
func InitSecretsHandler(svc service.SecretsService) {
	GlobalSecretsHandler = &SecretsHandler{svc: svc}
}

func getSecWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getSecActor(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeSecJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeSecError(w http.ResponseWriter, status int, msg string) {
	writeSecJSON(w, status, map[string]string{"error": msg})
}

func parseSecPagination(r *http.Request) (int, int) {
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

// HandleCreateSecret handles POST /v2/secrets/items
func (h *SecretsHandler) HandleCreateSecret(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSecError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSecWorkspaceID(r)
	}
	if req.Actor == "" {
		req.Actor = getSecActor(r)
	}
	sec, err := h.svc.CreateSecret(req)
	if err != nil {
		writeSecError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSecJSON(w, http.StatusCreated, sec)
}

// HandleListSecrets handles GET /v2/secrets/items
func (h *SecretsHandler) HandleListSecrets(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSecPagination(r)
	filter := model.ManagedSecretFilter{
		WorkspaceID: getSecWorkspaceID(r),
		Environment: r.URL.Query().Get("environment"),
		SecretType:  r.URL.Query().Get("secret_type"),
		Status:      r.URL.Query().Get("status"),
		Search:      r.URL.Query().Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	secrets, total, err := h.svc.ListSecrets(filter)
	if err != nil {
		writeSecError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, map[string]any{
		"secrets": secrets,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleGetSecret handles GET /v2/secrets/items/{id}
func (h *SecretsHandler) HandleGetSecret(w http.ResponseWriter, r *http.Request, id string) {
	sec, err := h.svc.GetSecret(id, getSecActor(r))
	if err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, sec)
}

// HandleUpdateSecret handles PUT /v2/secrets/items/{id}
func (h *SecretsHandler) HandleUpdateSecret(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSecError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	sec, err := h.svc.UpdateSecret(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSecError(w, status, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, sec)
}

// HandleDeleteSecret handles DELETE /v2/secrets/items/{id}
func (h *SecretsHandler) HandleDeleteSecret(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSecret(id); err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleRotateSecret handles POST /v2/secrets/items/{id}/rotate
func (h *SecretsHandler) HandleRotateSecret(w http.ResponseWriter, r *http.Request, id string) {
	var req model.RotateSecretRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSecError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.RotatedBy == "" {
		req.RotatedBy = getSecActor(r)
	}
	sec, err := h.svc.RotateSecret(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSecError(w, status, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, sec)
}

// HandleRevokeSecret handles POST /v2/secrets/items/{id}/revoke
func (h *SecretsHandler) HandleRevokeSecret(w http.ResponseWriter, r *http.Request, id string) {
	sec, err := h.svc.RevokeSecret(id, getSecActor(r))
	if err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, sec)
}

// HandleListSecretVersions handles GET /v2/secrets/items/{id}/versions
func (h *SecretsHandler) HandleListSecretVersions(w http.ResponseWriter, r *http.Request, id string) {
	versions, err := h.svc.ListSecretVersions(id)
	if err != nil {
		writeSecError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, map[string]any{
		"versions": versions,
		"total":    len(versions),
	})
}

// HandleCreateCertificate handles POST /v2/secrets/certificates
func (h *SecretsHandler) HandleCreateCertificate(w http.ResponseWriter, r *http.Request) {
	var req model.CreateCertificateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSecError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSecWorkspaceID(r)
	}
	if req.Actor == "" {
		req.Actor = getSecActor(r)
	}
	cert, err := h.svc.CreateCertificate(req)
	if err != nil {
		writeSecError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSecJSON(w, http.StatusCreated, cert)
}

// HandleListCertificates handles GET /v2/secrets/certificates
func (h *SecretsHandler) HandleListCertificates(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSecPagination(r)
	filter := model.TLSCertificateFilter{
		WorkspaceID: getSecWorkspaceID(r),
		Status:      r.URL.Query().Get("status"),
		Domain:      r.URL.Query().Get("domain"),
		Limit:       limit,
		Offset:      offset,
	}
	certs, total, err := h.svc.ListCertificates(filter)
	if err != nil {
		writeSecError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, map[string]any{
		"certificates": certs,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleGetCertificate handles GET /v2/secrets/certificates/{id}
func (h *SecretsHandler) HandleGetCertificate(w http.ResponseWriter, r *http.Request, id string) {
	cert, err := h.svc.GetCertificate(id)
	if err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, cert)
}

// HandleRenewCertificate handles POST /v2/secrets/certificates/{id}/renew
func (h *SecretsHandler) HandleRenewCertificate(w http.ResponseWriter, r *http.Request, id string) {
	var req model.RenewCertificateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSecError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.Actor == "" {
		req.Actor = getSecActor(r)
	}
	cert, err := h.svc.RenewCertificate(id, req)
	if err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, cert)
}

// HandleRevokeCertificate handles POST /v2/secrets/certificates/{id}/revoke
func (h *SecretsHandler) HandleRevokeCertificate(w http.ResponseWriter, r *http.Request, id string) {
	cert, err := h.svc.RevokeCertificate(id, getSecActor(r))
	if err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, cert)
}

// HandleDeleteCertificate handles DELETE /v2/secrets/certificates/{id}
func (h *SecretsHandler) HandleDeleteCertificate(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCertificate(id); err != nil {
		writeSecError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleListAccessLogs handles GET /v2/secrets/audit
func (h *SecretsHandler) HandleListAccessLogs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSecPagination(r)
	filter := model.SecretAccessLogFilter{
		WorkspaceID: getSecWorkspaceID(r),
		ResourceID:  r.URL.Query().Get("resource_id"),
		Action:      r.URL.Query().Get("action"),
		Actor:       r.URL.Query().Get("actor"),
		Limit:       limit,
		Offset:      offset,
	}
	logs, total, err := h.svc.ListAccessLogs(filter)
	if err != nil {
		writeSecError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, map[string]any{
		"logs":   logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetAnalytics handles GET /v2/secrets/analytics
func (h *SecretsHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getSecWorkspaceID(r))
	if err != nil {
		writeSecError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSecJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/secrets/* routes
func (h *SecretsHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/secrets")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/audit" && r.Method == http.MethodGet:
		h.HandleListAccessLogs(w, r)
		return

	case path == "/items":
		switch r.Method {
		case http.MethodGet:
			h.HandleListSecrets(w, r)
		case http.MethodPost:
			h.HandleCreateSecret(w, r)
		default:
			writeSecError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/items/"):
		rest := strings.TrimPrefix(path, "/items/")
		if strings.HasSuffix(rest, "/rotate") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/rotate")
			h.HandleRotateSecret(w, r, id)
			return
		}
		if strings.HasSuffix(rest, "/revoke") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/revoke")
			h.HandleRevokeSecret(w, r, id)
			return
		}
		if strings.HasSuffix(rest, "/versions") && r.Method == http.MethodGet {
			id := strings.TrimSuffix(rest, "/versions")
			h.HandleListSecretVersions(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetSecret(w, r, rest)
		case http.MethodPut:
			h.HandleUpdateSecret(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteSecret(w, r, rest)
		default:
			writeSecError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/certificates":
		switch r.Method {
		case http.MethodGet:
			h.HandleListCertificates(w, r)
		case http.MethodPost:
			h.HandleCreateCertificate(w, r)
		default:
			writeSecError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/certificates/"):
		rest := strings.TrimPrefix(path, "/certificates/")
		if strings.HasSuffix(rest, "/renew") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/renew")
			h.HandleRenewCertificate(w, r, id)
			return
		}
		if strings.HasSuffix(rest, "/revoke") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/revoke")
			h.HandleRevokeCertificate(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetCertificate(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteCertificate(w, r, rest)
		default:
			writeSecError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeSecError(w, http.StatusNotFound, "secrets vault route not found")
}
