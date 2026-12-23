package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// MeshHandler exposes HTTP endpoints for Multi-Region Service Mesh, Traffic Rules, mTLS Certs, Circuit Breakers & Canaries
type MeshHandler struct {
	svc service.MeshService
}

// GlobalMeshHandler is the singleton handler instance
var GlobalMeshHandler *MeshHandler

// InitMeshHandler initializes the global MeshHandler singleton
func InitMeshHandler(svc service.MeshService) {
	GlobalMeshHandler = &MeshHandler{svc: svc}
}

func getMeshWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeMeshJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeMeshError(w http.ResponseWriter, status int, msg string) {
	writeMeshJSON(w, status, map[string]string{"error": msg})
}

func parseMeshPagination(r *http.Request) (int, int) {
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

// HandleRegisterNode handles POST /v2/mesh/nodes
func (h *MeshHandler) HandleRegisterNode(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterMeshNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMeshWorkspaceID(r)
	}
	node, err := h.svc.RegisterNode(req)
	if err != nil {
		writeMeshError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusCreated, node)
}

// HandleListNodes handles GET /v2/mesh/nodes
func (h *MeshHandler) HandleListNodes(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMeshPagination(r)
	q := r.URL.Query()
	filter := model.MeshNodeFilter{
		WorkspaceID: getMeshWorkspaceID(r),
		Region:      q.Get("region"),
		Protocol:    q.Get("protocol"),
		MTLSMode:    q.Get("mtls_mode"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListNodes(filter)
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]any{
		"nodes":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetNode handles GET /v2/mesh/nodes/{id}
func (h *MeshHandler) HandleGetNode(w http.ResponseWriter, r *http.Request, id string) {
	node, err := h.svc.GetNode(id)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, node)
}

// HandleUpdateNode handles PUT/PATCH /v2/mesh/nodes/{id}
func (h *MeshHandler) HandleUpdateNode(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateMeshNodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	node, err := h.svc.UpdateNode(id, req)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, node)
}

// HandleDeleteNode handles DELETE /v2/mesh/nodes/{id}
func (h *MeshHandler) HandleDeleteNode(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteNode(id); err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddTrafficRule handles POST /v2/mesh/nodes/{id}/rules
func (h *MeshHandler) HandleAddTrafficRule(w http.ResponseWriter, r *http.Request, nodeID string) {
	var req model.CreateTrafficRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.NodeID == "" {
		req.NodeID = nodeID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMeshWorkspaceID(r)
	}
	rule, err := h.svc.AddTrafficRule(req)
	if err != nil {
		writeMeshError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusCreated, rule)
}

// HandleListTrafficRules handles GET /v2/mesh/nodes/{id}/rules
func (h *MeshHandler) HandleListTrafficRules(w http.ResponseWriter, r *http.Request, nodeID string) {
	items, err := h.svc.ListTrafficRules(nodeID)
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]any{
		"node_id": nodeID,
		"rules":   items,
	})
}

// HandleDeleteTrafficRule handles DELETE /v2/mesh/rules/{id}
func (h *MeshHandler) HandleDeleteTrafficRule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteTrafficRule(id); err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleIssueCert handles POST /v2/mesh/certs
func (h *MeshHandler) HandleIssueCert(w http.ResponseWriter, r *http.Request) {
	var req model.IssueMTLSCertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMeshWorkspaceID(r)
	}
	cert, err := h.svc.IssueCert(req)
	if err != nil {
		writeMeshError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusCreated, cert)
}

// HandleListCerts handles GET /v2/mesh/certs
func (h *MeshHandler) HandleListCerts(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMeshPagination(r)
	q := r.URL.Query()
	filter := model.MeshCertFilter{
		WorkspaceID: getMeshWorkspaceID(r),
		NodeID:      q.Get("node_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListCerts(filter)
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]any{
		"certs":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleRotateCert handles POST /v2/mesh/certs/{id}/rotate
func (h *MeshHandler) HandleRotateCert(w http.ResponseWriter, r *http.Request, id string) {
	cert, err := h.svc.RotateCert(id)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, cert)
}

// HandleDeleteCert handles DELETE /v2/mesh/certs/{id}
func (h *MeshHandler) HandleDeleteCert(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCert(id); err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateCircuitBreaker handles POST /v2/mesh/circuit-breakers
func (h *MeshHandler) HandleCreateCircuitBreaker(w http.ResponseWriter, r *http.Request) {
	var req model.CreateCircuitBreakerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMeshWorkspaceID(r)
	}
	cb, err := h.svc.CreateCircuitBreaker(req)
	if err != nil {
		writeMeshError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusCreated, cb)
}

// HandleListCircuitBreakers handles GET /v2/mesh/circuit-breakers
func (h *MeshHandler) HandleListCircuitBreakers(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListCircuitBreakers(getMeshWorkspaceID(r), r.URL.Query().Get("node_id"))
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]any{"circuit_breakers": items})
}

// HandleTripCircuitBreaker handles POST /v2/mesh/circuit-breakers/{id}/trip
func (h *MeshHandler) HandleTripCircuitBreaker(w http.ResponseWriter, r *http.Request, id string) {
	cb, err := h.svc.TripCircuitBreaker(id)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, cb)
}

// HandleResetCircuitBreaker handles POST /v2/mesh/circuit-breakers/{id}/reset
func (h *MeshHandler) HandleResetCircuitBreaker(w http.ResponseWriter, r *http.Request, id string) {
	cb, err := h.svc.ResetCircuitBreaker(id)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, cb)
}

// HandleDeleteCircuitBreaker handles DELETE /v2/mesh/circuit-breakers/{id}
func (h *MeshHandler) HandleDeleteCircuitBreaker(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCircuitBreaker(id); err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleStartCanary handles POST /v2/mesh/canaries
func (h *MeshHandler) HandleStartCanary(w http.ResponseWriter, r *http.Request) {
	var req model.CreateCanaryRolloutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getMeshWorkspaceID(r)
	}
	c, err := h.svc.StartCanary(req)
	if err != nil {
		writeMeshError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusCreated, c)
}

// HandleListCanaries handles GET /v2/mesh/canaries
func (h *MeshHandler) HandleListCanaries(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseMeshPagination(r)
	q := r.URL.Query()
	filter := model.MeshCanaryFilter{
		WorkspaceID: getMeshWorkspaceID(r),
		NodeID:      q.Get("node_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListCanaries(filter)
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]any{
		"canaries": items,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleGetCanary handles GET /v2/mesh/canaries/{id}
func (h *MeshHandler) HandleGetCanary(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.GetCanary(id)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, c)
}

// HandleAdvanceCanary handles POST /v2/mesh/canaries/{id}/advance
func (h *MeshHandler) HandleAdvanceCanary(w http.ResponseWriter, r *http.Request, id string) {
	var req model.AdvanceCanaryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeshError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	c, err := h.svc.AdvanceCanary(id, req)
	if err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, c)
}

// HandleDeleteCanary handles DELETE /v2/mesh/canaries/{id}
func (h *MeshHandler) HandleDeleteCanary(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCanary(id); err != nil {
		writeMeshError(w, http.StatusNotFound, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/mesh/analytics
func (h *MeshHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getMeshWorkspaceID(r))
	if err != nil {
		writeMeshError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeMeshJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/mesh/* requests
func (h *MeshHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/mesh")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "nodes":
		switch r.Method {
		case http.MethodPost:
			h.HandleRegisterNode(w, r)
		case http.MethodGet:
			h.HandleListNodes(w, r)
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "nodes":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetNode(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateNode(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteNode(w, r, parts[1])
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "nodes" && parts[2] == "rules":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddTrafficRule(w, r, parts[1])
		case http.MethodGet:
			h.HandleListTrafficRules(w, r, parts[1])
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "rules":
		if r.Method == http.MethodDelete {
			h.HandleDeleteTrafficRule(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "certs":
		switch r.Method {
		case http.MethodPost:
			h.HandleIssueCert(w, r)
		case http.MethodGet:
			h.HandleListCerts(w, r)
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "certs":
		if r.Method == http.MethodDelete {
			h.HandleDeleteCert(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "certs" && parts[2] == "rotate":
		if r.Method == http.MethodPost {
			h.HandleRotateCert(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "circuit-breakers":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateCircuitBreaker(w, r)
		case http.MethodGet:
			h.HandleListCircuitBreakers(w, r)
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "circuit-breakers":
		if r.Method == http.MethodDelete {
			h.HandleDeleteCircuitBreaker(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "circuit-breakers" && parts[2] == "trip":
		if r.Method == http.MethodPost {
			h.HandleTripCircuitBreaker(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "circuit-breakers" && parts[2] == "reset":
		if r.Method == http.MethodPost {
			h.HandleResetCircuitBreaker(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "canaries":
		switch r.Method {
		case http.MethodPost:
			h.HandleStartCanary(w, r)
		case http.MethodGet:
			h.HandleListCanaries(w, r)
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "canaries":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetCanary(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteCanary(w, r, parts[1])
		default:
			writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "canaries" && parts[2] == "advance":
		if r.Method == http.MethodPost {
			h.HandleAdvanceCanary(w, r, parts[1])
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeMeshError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeMeshError(w, http.StatusNotFound, "service mesh endpoint not found")
	}
}
