package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// APIGatewayHandler exposes HTTP endpoints for Enterprise API Gateway, Rate Limiting & API Key Lifecycle
type APIGatewayHandler struct {
	svc service.APIGatewayService
}

// GlobalAPIGatewayHandler is the singleton handler instance
var GlobalAPIGatewayHandler *APIGatewayHandler

// InitAPIGatewayHandler initializes the global APIGatewayHandler singleton
func InitAPIGatewayHandler(svc service.APIGatewayService) {
	GlobalAPIGatewayHandler = &APIGatewayHandler{svc: svc}
}

func getGWWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeGWJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeGWError(w http.ResponseWriter, status int, msg string) {
	writeGWJSON(w, status, map[string]string{"error": msg})
}

func parseGWPagination(r *http.Request) (int, int) {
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

// HandleCreateRoute handles POST /v2/apigateway/routes
func (h *APIGatewayHandler) HandleCreateRoute(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAPIRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeGWError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getGWWorkspaceID(r)
	}
	rt, err := h.svc.CreateRoute(req)
	if err != nil {
		writeGWError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeGWJSON(w, http.StatusCreated, rt)
}

// HandleListRoutes handles GET /v2/apigateway/routes
func (h *APIGatewayHandler) HandleListRoutes(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseGWPagination(r)
	filter := model.APIRouteFilter{
		WorkspaceID: getGWWorkspaceID(r),
		AuthMode:    r.URL.Query().Get("auth_mode"),
		Status:      r.URL.Query().Get("status"),
		Search:      r.URL.Query().Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	routes, total, err := h.svc.ListRoutes(filter)
	if err != nil {
		writeGWError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, map[string]any{
		"routes": routes,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetRoute handles GET /v2/apigateway/routes/{id}
func (h *APIGatewayHandler) HandleGetRoute(w http.ResponseWriter, r *http.Request, id string) {
	rt, err := h.svc.GetRoute(id)
	if err != nil {
		writeGWError(w, http.StatusNotFound, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, rt)
}

// HandleUpdateRoute handles PUT /v2/apigateway/routes/{id}
func (h *APIGatewayHandler) HandleUpdateRoute(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateAPIRouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeGWError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	rt, err := h.svc.UpdateRoute(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeGWError(w, status, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, rt)
}

// HandleDeleteRoute handles DELETE /v2/apigateway/routes/{id}
func (h *APIGatewayHandler) HandleDeleteRoute(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRoute(id); err != nil {
		writeGWError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleIssueAPIKey handles POST /v2/apigateway/keys
func (h *APIGatewayHandler) HandleIssueAPIKey(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeGWError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getGWWorkspaceID(r)
	}
	key, err := h.svc.IssueAPIKey(req)
	if err != nil {
		writeGWError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeGWJSON(w, http.StatusCreated, key)
}

// HandleListAPIKeys handles GET /v2/apigateway/keys
func (h *APIGatewayHandler) HandleListAPIKeys(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseGWPagination(r)
	filter := model.APIKeyFilter{
		WorkspaceID: getGWWorkspaceID(r),
		Status:      r.URL.Query().Get("status"),
		Owner:       r.URL.Query().Get("owner"),
		Limit:       limit,
		Offset:      offset,
	}
	keys, total, err := h.svc.ListAPIKeys(filter)
	if err != nil {
		writeGWError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, map[string]any{
		"keys":   keys,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetAPIKey handles GET /v2/apigateway/keys/{id}
func (h *APIGatewayHandler) HandleGetAPIKey(w http.ResponseWriter, r *http.Request, id string) {
	key, err := h.svc.GetAPIKey(id)
	if err != nil {
		writeGWError(w, http.StatusNotFound, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, key)
}

// HandleRevokeAPIKey handles POST /v2/apigateway/keys/{id}/revoke
func (h *APIGatewayHandler) HandleRevokeAPIKey(w http.ResponseWriter, r *http.Request, id string) {
	key, err := h.svc.RevokeAPIKey(id)
	if err != nil {
		writeGWError(w, http.StatusNotFound, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, key)
}

// HandleDeleteAPIKey handles DELETE /v2/apigateway/keys/{id}
func (h *APIGatewayHandler) HandleDeleteAPIKey(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAPIKey(id); err != nil {
		writeGWError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleRecordTraffic handles POST /v2/apigateway/traffic
func (h *APIGatewayHandler) HandleRecordTraffic(w http.ResponseWriter, r *http.Request) {
	var req model.RecordGatewayTrafficRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeGWError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getGWWorkspaceID(r)
	}
	ev, err := h.svc.RecordTraffic(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeGWError(w, status, err.Error())
		return
	}
	writeGWJSON(w, http.StatusCreated, ev)
}

// HandleListTraffic handles GET /v2/apigateway/traffic
func (h *APIGatewayHandler) HandleListTraffic(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseGWPagination(r)
	filter := model.GatewayTrafficFilter{
		WorkspaceID: getGWWorkspaceID(r),
		RouteID:     r.URL.Query().Get("route_id"),
		APIKeyID:    r.URL.Query().Get("api_key_id"),
		Limit:       limit,
		Offset:      offset,
	}
	if thStr := r.URL.Query().Get("throttled"); thStr != "" {
		if b, err := strconv.ParseBool(thStr); err == nil {
			filter.Throttled = &b
		}
	}
	events, total, err := h.svc.ListTraffic(filter)
	if err != nil {
		writeGWError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, map[string]any{
		"events": events,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetAnalytics handles GET /v2/apigateway/analytics
func (h *APIGatewayHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getGWWorkspaceID(r))
	if err != nil {
		writeGWError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeGWJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/apigateway/* routes
func (h *APIGatewayHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/apigateway")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/routes":
		switch r.Method {
		case http.MethodGet:
			h.HandleListRoutes(w, r)
		case http.MethodPost:
			h.HandleCreateRoute(w, r)
		default:
			writeGWError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/routes/"):
		id := strings.TrimPrefix(path, "/routes/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetRoute(w, r, id)
		case http.MethodPut:
			h.HandleUpdateRoute(w, r, id)
		case http.MethodDelete:
			h.HandleDeleteRoute(w, r, id)
		default:
			writeGWError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/keys":
		switch r.Method {
		case http.MethodGet:
			h.HandleListAPIKeys(w, r)
		case http.MethodPost:
			h.HandleIssueAPIKey(w, r)
		default:
			writeGWError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/keys/"):
		rest := strings.TrimPrefix(path, "/keys/")
		if strings.HasSuffix(rest, "/revoke") && r.Method == http.MethodPost {
			keyID := strings.TrimSuffix(rest, "/revoke")
			h.HandleRevokeAPIKey(w, r, keyID)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetAPIKey(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteAPIKey(w, r, rest)
		default:
			writeGWError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/traffic":
		switch r.Method {
		case http.MethodGet:
			h.HandleListTraffic(w, r)
		case http.MethodPost:
			h.HandleRecordTraffic(w, r)
		default:
			writeGWError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeGWError(w, http.StatusNotFound, "api gateway route not found")
}
