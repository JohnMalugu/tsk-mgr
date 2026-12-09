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

// DataGovHandler exposes HTTP endpoints for Enterprise Data Governance, Privacy & AI Compliance
type DataGovHandler struct {
	svc service.DataGovService
}

// GlobalDataGovHandler is the singleton handler instance
var GlobalDataGovHandler *DataGovHandler

// InitDataGovHandler initializes the global DataGovHandler singleton
func InitDataGovHandler(svc service.DataGovService) {
	GlobalDataGovHandler = &DataGovHandler{svc: svc}
}

func getDGWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getDGUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeDGJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeDGError(w http.ResponseWriter, status int, msg string) {
	writeDGJSON(w, status, map[string]string{"error": msg})
}

func handleDGError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrDataAssetNotFound):
		writeDGError(w, http.StatusNotFound, "data asset not found")
	case errors.Is(err, service.ErrDataAssetCodeConflict):
		writeDGError(w, http.StatusConflict, "data asset with this code already exists in workspace")
	case errors.Is(err, service.ErrDataPolicyNotFound):
		writeDGError(w, http.StatusNotFound, "data policy not found")
	case errors.Is(err, service.ErrDataPolicyCodeConflict):
		writeDGError(w, http.StatusConflict, "data policy with this code already exists in workspace")
	case errors.Is(err, service.ErrDSARNotFound):
		writeDGError(w, http.StatusNotFound, "data subject request not found")
	case errors.Is(err, service.ErrAIModelNotFound):
		writeDGError(w, http.StatusNotFound, "AI model record not found")
	case errors.Is(err, service.ErrAIModelCodeConflict):
		writeDGError(w, http.StatusConflict, "AI model with this code already exists in workspace")
	case errors.Is(err, service.ErrDQIncidentNotFound):
		writeDGError(w, http.StatusNotFound, "data quality incident not found")
	default:
		writeDGError(w, http.StatusBadRequest, err.Error())
	}
}

func (h *DataGovHandler) ListAssets(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DataAssetFilter{
		WorkspaceID:    getDGWorkspaceID(r),
		AssetType:      q.Get("asset_type"),
		Classification: q.Get("classification"),
		Status:         q.Get("status"),
		Search:         q.Get("search"),
		Limit:          limit,
		Offset:         offset,
	}

	assets, total, err := h.svc.ListAssets(r.Context(), filter)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]interface{}{
		"assets": assets,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *DataGovHandler) CreateAsset(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDataAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.StewardID == "" {
		req.StewardID = getDGUser(r)
	}
	a, err := h.svc.CreateAsset(r.Context(), getDGWorkspaceID(r), req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusCreated, a)
}

func (h *DataGovHandler) GetAssetByID(w http.ResponseWriter, r *http.Request, id string) {
	a, err := h.svc.GetAssetByID(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, a)
}

func (h *DataGovHandler) UpdateAsset(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDataAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	a, err := h.svc.UpdateAsset(r.Context(), id, req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, a)
}

func (h *DataGovHandler) DeleteAsset(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAsset(r.Context(), id); err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]string{"message": "data asset deleted"})
}

func (h *DataGovHandler) ListPolicies(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DataPolicyFilter{
		WorkspaceID: getDGWorkspaceID(r),
		PolicyType:  q.Get("policy_type"),
		Regulation:  q.Get("regulation"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	policies, total, err := h.svc.ListPolicies(r.Context(), filter)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]interface{}{
		"policies": policies,
		"total":    total,
		"limit":    filter.Limit,
		"offset":   filter.Offset,
	})
}

func (h *DataGovHandler) CreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDataPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getDGUser(r)
	}
	p, err := h.svc.CreatePolicy(r.Context(), getDGWorkspaceID(r), req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusCreated, p)
}

func (h *DataGovHandler) GetPolicyByID(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.svc.GetPolicyByID(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, p)
}

func (h *DataGovHandler) UpdatePolicy(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDataPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	p, err := h.svc.UpdatePolicy(r.Context(), id, req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, p)
}

func (h *DataGovHandler) DeletePolicy(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePolicy(r.Context(), id); err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]string{"message": "data policy deleted"})
}

func (h *DataGovHandler) ListDSARs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DSARFilter{
		WorkspaceID: getDGWorkspaceID(r),
		RequestType: q.Get("request_type"),
		Regulation:  q.Get("regulation"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}

	dsars, total, err := h.svc.ListDSARs(r.Context(), filter)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]interface{}{
		"dsars":  dsars,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *DataGovHandler) CreateDSAR(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDSARRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AssignedTo == "" {
		req.AssignedTo = getDGUser(r)
	}
	d, err := h.svc.CreateDSAR(r.Context(), getDGWorkspaceID(r), req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusCreated, d)
}

func (h *DataGovHandler) GetDSARByID(w http.ResponseWriter, r *http.Request, id string) {
	d, err := h.svc.GetDSARByID(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, d)
}

func (h *DataGovHandler) CompleteDSAR(w http.ResponseWriter, r *http.Request, id string) {
	d, err := h.svc.CompleteDSAR(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, d)
}

func (h *DataGovHandler) DeleteDSAR(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDSAR(r.Context(), id); err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]string{"message": "DSAR deleted"})
}

func (h *DataGovHandler) ListAIModels(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.AIModelFilter{
		WorkspaceID:     getDGWorkspaceID(r),
		ModelType:       q.Get("model_type"),
		RiskTier:        q.Get("risk_tier"),
		BiasAuditStatus: q.Get("bias_audit_status"),
		Status:          q.Get("status"),
		Search:          q.Get("search"),
		Limit:           limit,
		Offset:          offset,
	}

	models, total, err := h.svc.ListAIModels(r.Context(), filter)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]interface{}{
		"models": models,
		"total":  total,
		"limit":  filter.Limit,
		"offset": filter.Offset,
	})
}

func (h *DataGovHandler) CreateAIModel(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAIModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getDGUser(r)
	}
	m, err := h.svc.CreateAIModel(r.Context(), getDGWorkspaceID(r), req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusCreated, m)
}

func (h *DataGovHandler) GetAIModelByID(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.GetAIModelByID(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, m)
}

func (h *DataGovHandler) UpdateAIModel(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateAIModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	m, err := h.svc.UpdateAIModel(r.Context(), id, req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, m)
}

func (h *DataGovHandler) DeleteAIModel(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAIModel(r.Context(), id); err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]string{"message": "AI model deleted"})
}

func (h *DataGovHandler) ListDQIncidents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.DQIncidentFilter{
		WorkspaceID:  getDGWorkspaceID(r),
		AssetID:      q.Get("asset_id"),
		IncidentType: q.Get("incident_type"),
		Severity:     q.Get("severity"),
		Status:       q.Get("status"),
		Limit:        limit,
		Offset:       offset,
	}

	incidents, total, err := h.svc.ListDQIncidents(r.Context(), filter)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]interface{}{
		"incidents": incidents,
		"total":     total,
		"limit":     filter.Limit,
		"offset":    filter.Offset,
	})
}

func (h *DataGovHandler) CreateDQIncident(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDQIncidentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeDGError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ReportedBy == "" {
		req.ReportedBy = getDGUser(r)
	}
	inc, err := h.svc.CreateDQIncident(r.Context(), getDGWorkspaceID(r), req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusCreated, inc)
}

func (h *DataGovHandler) GetDQIncidentByID(w http.ResponseWriter, r *http.Request, id string) {
	inc, err := h.svc.GetDQIncidentByID(r.Context(), id)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, inc)
}

func (h *DataGovHandler) ResolveDQIncident(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ResolveDQIncidentRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.ResolvedBy == "" {
		req.ResolvedBy = getDGUser(r)
	}
	inc, err := h.svc.ResolveDQIncident(r.Context(), id, req)
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, inc)
}

func (h *DataGovHandler) DeleteDQIncident(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDQIncident(r.Context(), id); err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, map[string]string{"message": "data quality incident deleted"})
}

func (h *DataGovHandler) GetDataGovAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetDataGovAnalytics(r.Context(), getDGWorkspaceID(r))
	if err != nil {
		handleDGError(w, err)
		return
	}
	writeDGJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/datagov/* HTTP requests
func (h *DataGovHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/datagov")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetDataGovAnalytics(w, r)
			return
		}
		writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "assets":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListAssets(w, r)
			case http.MethodPost:
				h.CreateAsset(w, r)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetAssetByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateAsset(w, r, id)
			case http.MethodDelete:
				h.DeleteAsset(w, r, id)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "policies":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListPolicies(w, r)
			case http.MethodPost:
				h.CreatePolicy(w, r)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetPolicyByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdatePolicy(w, r, id)
			case http.MethodDelete:
				h.DeletePolicy(w, r, id)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "dsars":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListDSARs(w, r)
			case http.MethodPost:
				h.CreateDSAR(w, r)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetDSARByID(w, r, id)
			case http.MethodDelete:
				h.DeleteDSAR(w, r, id)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "complete" {
			if r.Method == http.MethodPost {
				h.CompleteDSAR(w, r, parts[1])
				return
			}
			writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

	case "models":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListAIModels(w, r)
			case http.MethodPost:
				h.CreateAIModel(w, r)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetAIModelByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateAIModel(w, r, id)
			case http.MethodDelete:
				h.DeleteAIModel(w, r, id)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "incidents":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListDQIncidents(w, r)
			case http.MethodPost:
				h.CreateDQIncident(w, r)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetDQIncidentByID(w, r, id)
			case http.MethodDelete:
				h.DeleteDQIncident(w, r, id)
			default:
				writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "resolve" {
			if r.Method == http.MethodPost {
				h.ResolveDQIncident(w, r, parts[1])
				return
			}
			writeDGError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	writeDGError(w, http.StatusNotFound, "route not found")
}
