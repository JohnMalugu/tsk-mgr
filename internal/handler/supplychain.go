package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// SupplyChainHandler exposes HTTP endpoints for Enterprise Software Supply Chain Security & Provenance
type SupplyChainHandler struct {
	svc service.SupplyChainService
}

// GlobalSupplyChainHandler is the singleton handler instance
var GlobalSupplyChainHandler *SupplyChainHandler

// InitSupplyChainHandler initializes the global SupplyChainHandler singleton
func InitSupplyChainHandler(svc service.SupplyChainService) {
	GlobalSupplyChainHandler = &SupplyChainHandler{svc: svc}
}

func getSCWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeSCJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeSCError(w http.ResponseWriter, status int, msg string) {
	writeSCJSON(w, status, map[string]string{"error": msg})
}

func parseSCPagination(r *http.Request) (int, int) {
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

// HandleCreateArtifact handles POST /v2/supplychain/artifacts
func (h *SupplyChainHandler) HandleCreateArtifact(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSupplyChainArtifactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSCWorkspaceID(r)
	}
	art, err := h.svc.CreateArtifact(req)
	if err != nil {
		writeSCError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSCJSON(w, http.StatusCreated, art)
}

// HandleListArtifacts handles GET /v2/supplychain/artifacts
func (h *SupplyChainHandler) HandleListArtifacts(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSCPagination(r)
	filter := model.SupplyChainArtifactFilter{
		WorkspaceID:  getSCWorkspaceID(r),
		ArtifactType: r.URL.Query().Get("artifact_type"),
		Status:       r.URL.Query().Get("status"),
		Search:       r.URL.Query().Get("search"),
		Limit:        limit,
		Offset:       offset,
	}
	if sStr := r.URL.Query().Get("signed"); sStr != "" {
		if b, err := strconv.ParseBool(sStr); err == nil {
			filter.Signed = &b
		}
	}
	items, total, err := h.svc.ListArtifacts(filter)
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, map[string]any{
		"artifacts": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetArtifact handles GET /v2/supplychain/artifacts/{id}
func (h *SupplyChainHandler) HandleGetArtifact(w http.ResponseWriter, r *http.Request, id string) {
	art, err := h.svc.GetArtifact(id)
	if err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, art)
}

// HandleUpdateArtifact handles PUT /v2/supplychain/artifacts/{id}
func (h *SupplyChainHandler) HandleUpdateArtifact(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSupplyChainArtifactRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	art, err := h.svc.UpdateArtifact(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSCError(w, status, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, art)
}

// HandleDeleteArtifact handles DELETE /v2/supplychain/artifacts/{id}
func (h *SupplyChainHandler) HandleDeleteArtifact(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteArtifact(id); err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateSBOM handles POST /v2/supplychain/sboms
func (h *SupplyChainHandler) HandleCreateSBOM(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSBOMDocumentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSCWorkspaceID(r)
	}
	sbom, err := h.svc.CreateSBOM(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSCError(w, status, err.Error())
		return
	}
	writeSCJSON(w, http.StatusCreated, sbom)
}

// HandleListSBOMs handles GET /v2/supplychain/sboms
func (h *SupplyChainHandler) HandleListSBOMs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSCPagination(r)
	filter := model.SBOMFilter{
		WorkspaceID: getSCWorkspaceID(r),
		ArtifactID:  r.URL.Query().Get("artifact_id"),
		Format:      r.URL.Query().Get("format"),
		Limit:       limit,
		Offset:      offset,
	}
	sboms, total, err := h.svc.ListSBOMs(filter)
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, map[string]any{
		"sboms":  sboms,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleDeleteSBOM handles DELETE /v2/supplychain/sboms/{id}
func (h *SupplyChainHandler) HandleDeleteSBOM(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSBOM(id); err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateAttestation handles POST /v2/supplychain/attestations
func (h *SupplyChainHandler) HandleCreateAttestation(w http.ResponseWriter, r *http.Request) {
	var req model.CreateAttestationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSCWorkspaceID(r)
	}
	att, err := h.svc.CreateAttestation(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSCError(w, status, err.Error())
		return
	}
	writeSCJSON(w, http.StatusCreated, att)
}

// HandleListAttestations handles GET /v2/supplychain/attestations
func (h *SupplyChainHandler) HandleListAttestations(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSCPagination(r)
	filter := model.AttestationFilter{
		WorkspaceID: getSCWorkspaceID(r),
		ArtifactID:  r.URL.Query().Get("artifact_id"),
		Limit:       limit,
		Offset:      offset,
	}
	if vStr := r.URL.Query().Get("verified"); vStr != "" {
		if b, err := strconv.ParseBool(vStr); err == nil {
			filter.Verified = &b
		}
	}
	atts, total, err := h.svc.ListAttestations(filter)
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, map[string]any{
		"attestations": atts,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleVerifyAttestation handles POST /v2/supplychain/attestations/{id}/verify
func (h *SupplyChainHandler) HandleVerifyAttestation(w http.ResponseWriter, r *http.Request, id string) {
	att, err := h.svc.VerifyAttestation(id)
	if err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, att)
}

// HandleDeleteAttestation handles DELETE /v2/supplychain/attestations/{id}
func (h *SupplyChainHandler) HandleDeleteAttestation(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAttestation(id); err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreatePolicy handles POST /v2/supplychain/policies
func (h *SupplyChainHandler) HandleCreatePolicy(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSupplyChainPolicyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSCWorkspaceID(r)
	}
	p, err := h.svc.CreatePolicy(req)
	if err != nil {
		writeSCError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSCJSON(w, http.StatusCreated, p)
}

// HandleListPolicies handles GET /v2/supplychain/policies
func (h *SupplyChainHandler) HandleListPolicies(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSCPagination(r)
	filter := model.SupplyChainPolicyFilter{
		WorkspaceID: getSCWorkspaceID(r),
		PolicyType:  r.URL.Query().Get("policy_type"),
		Enforcement: r.URL.Query().Get("enforcement"),
		Limit:       limit,
		Offset:      offset,
	}
	policies, total, err := h.svc.ListPolicies(filter)
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, map[string]any{
		"policies": policies,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleDeletePolicy handles DELETE /v2/supplychain/policies/{id}
func (h *SupplyChainHandler) HandleDeletePolicy(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeletePolicy(id); err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateViolation handles POST /v2/supplychain/violations
func (h *SupplyChainHandler) HandleCreateViolation(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSupplyChainViolationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSCWorkspaceID(r)
	}
	v, err := h.svc.CreateViolation(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeSCError(w, status, err.Error())
		return
	}
	writeSCJSON(w, http.StatusCreated, v)
}

// HandleListViolations handles GET /v2/supplychain/violations
func (h *SupplyChainHandler) HandleListViolations(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSCPagination(r)
	filter := model.SupplyChainViolationFilter{
		WorkspaceID: getSCWorkspaceID(r),
		ArtifactID:  r.URL.Query().Get("artifact_id"),
		Severity:    r.URL.Query().Get("severity"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	viols, total, err := h.svc.ListViolations(filter)
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, map[string]any{
		"violations": viols,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetViolation handles GET /v2/supplychain/violations/{id}
func (h *SupplyChainHandler) HandleGetViolation(w http.ResponseWriter, r *http.Request, id string) {
	v, err := h.svc.GetViolation(id)
	if err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, v)
}

// HandleResolveViolation handles POST /v2/supplychain/violations/{id}/resolve
func (h *SupplyChainHandler) HandleResolveViolation(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ResolveSupplyChainViolationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSCError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	v, err := h.svc.ResolveViolation(id, req)
	if err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, v)
}

// HandleDeleteViolation handles DELETE /v2/supplychain/violations/{id}
func (h *SupplyChainHandler) HandleDeleteViolation(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteViolation(id); err != nil {
		writeSCError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/supplychain/analytics
func (h *SupplyChainHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getSCWorkspaceID(r))
	if err != nil {
		writeSCError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSCJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/supplychain/* routes
func (h *SupplyChainHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/supplychain")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/artifacts":
		switch r.Method {
		case http.MethodGet:
			h.HandleListArtifacts(w, r)
		case http.MethodPost:
			h.HandleCreateArtifact(w, r)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/artifacts/"):
		id := strings.TrimPrefix(path, "/artifacts/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetArtifact(w, r, id)
		case http.MethodPut:
			h.HandleUpdateArtifact(w, r, id)
		case http.MethodDelete:
			h.HandleDeleteArtifact(w, r, id)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/sboms":
		switch r.Method {
		case http.MethodGet:
			h.HandleListSBOMs(w, r)
		case http.MethodPost:
			h.HandleCreateSBOM(w, r)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/sboms/") && r.Method == http.MethodDelete:
		id := strings.TrimPrefix(path, "/sboms/")
		h.HandleDeleteSBOM(w, r, id)
		return

	case path == "/attestations":
		switch r.Method {
		case http.MethodGet:
			h.HandleListAttestations(w, r)
		case http.MethodPost:
			h.HandleCreateAttestation(w, r)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/attestations/"):
		rest := strings.TrimPrefix(path, "/attestations/")
		if strings.HasSuffix(rest, "/verify") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/verify")
			h.HandleVerifyAttestation(w, r, id)
			return
		}
		if r.Method == http.MethodDelete {
			h.HandleDeleteAttestation(w, r, rest)
			return
		}
		writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		return

	case path == "/policies":
		switch r.Method {
		case http.MethodGet:
			h.HandleListPolicies(w, r)
		case http.MethodPost:
			h.HandleCreatePolicy(w, r)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/policies/") && r.Method == http.MethodDelete:
		id := strings.TrimPrefix(path, "/policies/")
		h.HandleDeletePolicy(w, r, id)
		return

	case path == "/violations":
		switch r.Method {
		case http.MethodGet:
			h.HandleListViolations(w, r)
		case http.MethodPost:
			h.HandleCreateViolation(w, r)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/violations/"):
		rest := strings.TrimPrefix(path, "/violations/")
		if strings.HasSuffix(rest, "/resolve") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/resolve")
			h.HandleResolveViolation(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetViolation(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteViolation(w, r, rest)
		default:
			writeSCError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeSCError(w, http.StatusNotFound, "supply chain route not found")
}
