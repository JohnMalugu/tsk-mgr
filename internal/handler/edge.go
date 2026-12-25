package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// EdgeHandler exposes HTTP endpoints for Enterprise Edge CDN, Cache Rules, WAF Policies, Geo-Routing & Purge Jobs
type EdgeHandler struct {
	svc service.EdgeService
}

// GlobalEdgeHandler is the singleton handler instance
var GlobalEdgeHandler *EdgeHandler

// InitEdgeHandler initializes the global EdgeHandler singleton
func InitEdgeHandler(svc service.EdgeService) {
	GlobalEdgeHandler = &EdgeHandler{svc: svc}
}

func getEdgeWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeEdgeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeEdgeError(w http.ResponseWriter, status int, msg string) {
	writeEdgeJSON(w, status, map[string]string{"error": msg})
}

func parseEdgePagination(r *http.Request) (int, int) {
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

// HandleCreateDistribution handles POST /v2/edge/distributions
func (h *EdgeHandler) HandleCreateDistribution(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEdgeDistributionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEdgeWorkspaceID(r)
	}
	d, err := h.svc.CreateDistribution(req)
	if err != nil {
		writeEdgeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusCreated, d)
}

// HandleListDistributions handles GET /v2/edge/distributions
func (h *EdgeHandler) HandleListDistributions(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseEdgePagination(r)
	q := r.URL.Query()
	filter := model.EdgeDistFilter{
		WorkspaceID: getEdgeWorkspaceID(r),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListDistributions(filter)
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]any{
		"distributions": items,
		"total":         total,
		"limit":         limit,
		"offset":        offset,
	})
}

// HandleGetDistribution handles GET /v2/edge/distributions/{id}
func (h *EdgeHandler) HandleGetDistribution(w http.ResponseWriter, r *http.Request, id string) {
	d, err := h.svc.GetDistribution(id)
	if err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, d)
}

// HandleUpdateDistribution handles PUT/PATCH /v2/edge/distributions/{id}
func (h *EdgeHandler) HandleUpdateDistribution(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateEdgeDistributionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	d, err := h.svc.UpdateDistribution(id, req)
	if err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, d)
}

// HandleDeleteDistribution handles DELETE /v2/edge/distributions/{id}
func (h *EdgeHandler) HandleDeleteDistribution(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDistribution(id); err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddCacheRule handles POST /v2/edge/distributions/{id}/cache-rules
func (h *EdgeHandler) HandleAddCacheRule(w http.ResponseWriter, r *http.Request, distID string) {
	var req model.CreateEdgeCacheRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.DistributionID == "" {
		req.DistributionID = distID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEdgeWorkspaceID(r)
	}
	rule, err := h.svc.AddCacheRule(req)
	if err != nil {
		writeEdgeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusCreated, rule)
}

// HandleListCacheRules handles GET /v2/edge/distributions/{id}/cache-rules
func (h *EdgeHandler) HandleListCacheRules(w http.ResponseWriter, r *http.Request, distID string) {
	items, err := h.svc.ListCacheRules(distID)
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]any{
		"distribution_id": distID,
		"cache_rules":     items,
	})
}

// HandleDeleteCacheRule handles DELETE /v2/edge/cache-rules/{id}
func (h *EdgeHandler) HandleDeleteCacheRule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCacheRule(id); err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateWAFPolicy handles POST /v2/edge/waf
func (h *EdgeHandler) HandleCreateWAFPolicy(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEdgeWAFPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEdgeWorkspaceID(r)
	}
	p, err := h.svc.CreateWAFPolicy(req)
	if err != nil {
		writeEdgeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusCreated, p)
}

// HandleListWAFPolicies handles GET /v2/edge/waf
func (h *EdgeHandler) HandleListWAFPolicies(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListWAFPolicies(getEdgeWorkspaceID(r), r.URL.Query().Get("distribution_id"))
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]any{"waf_policies": items})
}

// HandleRecordWAFBlock handles POST /v2/edge/waf/{id}/block
func (h *EdgeHandler) HandleRecordWAFBlock(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Count int64 `json:"count"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	p, err := h.svc.RecordWAFBlock(id, body.Count)
	if err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, p)
}

// HandleDeleteWAFPolicy handles DELETE /v2/edge/waf/{id}
func (h *EdgeHandler) HandleDeleteWAFPolicy(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteWAFPolicy(id); err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateGeoRule handles POST /v2/edge/distributions/{id}/geo-rules
func (h *EdgeHandler) HandleCreateGeoRule(w http.ResponseWriter, r *http.Request, distID string) {
	var req model.CreateEdgeGeoRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.DistributionID == "" {
		req.DistributionID = distID
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEdgeWorkspaceID(r)
	}
	g, err := h.svc.CreateGeoRule(req)
	if err != nil {
		writeEdgeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusCreated, g)
}

// HandleListGeoRules handles GET /v2/edge/distributions/{id}/geo-rules
func (h *EdgeHandler) HandleListGeoRules(w http.ResponseWriter, r *http.Request, distID string) {
	items, err := h.svc.ListGeoRules(distID)
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]any{
		"distribution_id": distID,
		"geo_rules":       items,
	})
}

// HandleDeleteGeoRule handles DELETE /v2/edge/geo-rules/{id}
func (h *EdgeHandler) HandleDeleteGeoRule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteGeoRule(id); err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleSubmitPurge handles POST /v2/edge/purges
func (h *EdgeHandler) HandleSubmitPurge(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEdgePurgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEdgeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEdgeWorkspaceID(r)
	}
	j, err := h.svc.SubmitPurge(req)
	if err != nil {
		writeEdgeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusCreated, j)
}

// HandleListPurgeJobs handles GET /v2/edge/purges
func (h *EdgeHandler) HandleListPurgeJobs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseEdgePagination(r)
	q := r.URL.Query()
	filter := model.EdgePurgeFilter{
		WorkspaceID:    getEdgeWorkspaceID(r),
		DistributionID: q.Get("distribution_id"),
		Status:         q.Get("status"),
		Limit:          limit,
		Offset:         offset,
	}
	items, total, err := h.svc.ListPurgeJobs(filter)
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]any{
		"purges": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetPurgeJob handles GET /v2/edge/purges/{id}
func (h *EdgeHandler) HandleGetPurgeJob(w http.ResponseWriter, r *http.Request, id string) {
	j, err := h.svc.GetPurgeJob(id)
	if err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, j)
}

// HandleCompletePurgeJob handles POST /v2/edge/purges/{id}/complete
func (h *EdgeHandler) HandleCompletePurgeJob(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Status          model.EdgePurgeStatus `json:"status"`
		PoPsInvalidated int                   `json:"pops_invalidated"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	j, err := h.svc.CompletePurgeJob(id, body.Status, body.PoPsInvalidated)
	if err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, j)
}

// HandleDeletePurgeJob handles DELETE /v2/edge/purges/{id}
func (h *EdgeHandler) HandleDeletePurgeJob(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePurgeJob(id); err != nil {
		writeEdgeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/edge/analytics
func (h *EdgeHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getEdgeWorkspaceID(r))
	if err != nil {
		writeEdgeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEdgeJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/edge/* requests
func (h *EdgeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/edge")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "distributions":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateDistribution(w, r)
		case http.MethodGet:
			h.HandleListDistributions(w, r)
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "distributions":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetDistribution(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateDistribution(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteDistribution(w, r, parts[1])
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "distributions" && parts[2] == "cache-rules":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddCacheRule(w, r, parts[1])
		case http.MethodGet:
			h.HandleListCacheRules(w, r, parts[1])
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "cache-rules":
		if r.Method == http.MethodDelete {
			h.HandleDeleteCacheRule(w, r, parts[1])
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "distributions" && parts[2] == "geo-rules":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateGeoRule(w, r, parts[1])
		case http.MethodGet:
			h.HandleListGeoRules(w, r, parts[1])
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "geo-rules":
		if r.Method == http.MethodDelete {
			h.HandleDeleteGeoRule(w, r, parts[1])
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "waf":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateWAFPolicy(w, r)
		case http.MethodGet:
			h.HandleListWAFPolicies(w, r)
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "waf":
		if r.Method == http.MethodDelete {
			h.HandleDeleteWAFPolicy(w, r, parts[1])
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "waf" && parts[2] == "block":
		if r.Method == http.MethodPost {
			h.HandleRecordWAFBlock(w, r, parts[1])
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "purges":
		switch r.Method {
		case http.MethodPost:
			h.HandleSubmitPurge(w, r)
		case http.MethodGet:
			h.HandleListPurgeJobs(w, r)
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "purges":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetPurgeJob(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeletePurgeJob(w, r, parts[1])
		default:
			writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "purges" && parts[2] == "complete":
		if r.Method == http.MethodPost {
			h.HandleCompletePurgeJob(w, r, parts[1])
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeEdgeError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeEdgeError(w, http.StatusNotFound, "edge CDN endpoint not found")
	}
}
