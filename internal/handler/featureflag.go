package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// FeatureFlagHandler exposes HTTP endpoints for Feature Flagging, Progressive Delivery & Experimentation
type FeatureFlagHandler struct {
	svc service.FeatureFlagService
}

// GlobalFeatureFlagHandler is the singleton handler instance
var GlobalFeatureFlagHandler *FeatureFlagHandler

// InitFeatureFlagHandler initializes the global FeatureFlagHandler singleton
func InitFeatureFlagHandler(svc service.FeatureFlagService) {
	GlobalFeatureFlagHandler = &FeatureFlagHandler{svc: svc}
}

func getFFWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeFFJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeFFError(w http.ResponseWriter, status int, msg string) {
	writeFFJSON(w, status, map[string]string{"error": msg})
}

func parseFFPagination(r *http.Request) (int, int) {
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

// HandleCreateFlag handles POST /v2/featureflags/flags
func (h *FeatureFlagHandler) HandleCreateFlag(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFeatureFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getFFWorkspaceID(r)
	}
	flag, err := h.svc.CreateFlag(req)
	if err != nil {
		writeFFError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeFFJSON(w, http.StatusCreated, flag)
}

// HandleListFlags handles GET /v2/featureflags/flags
func (h *FeatureFlagHandler) HandleListFlags(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseFFPagination(r)
	filter := model.FeatureFlagFilter{
		WorkspaceID: getFFWorkspaceID(r),
		Environment: r.URL.Query().Get("environment"),
		Status:      r.URL.Query().Get("status"),
		Search:      r.URL.Query().Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	if enStr := r.URL.Query().Get("enabled"); enStr != "" {
		if b, err := strconv.ParseBool(enStr); err == nil {
			filter.Enabled = &b
		}
	}
	flags, total, err := h.svc.ListFlags(filter)
	if err != nil {
		writeFFError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, map[string]any{
		"flags":  flags,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetFlag handles GET /v2/featureflags/flags/{id}
func (h *FeatureFlagHandler) HandleGetFlag(w http.ResponseWriter, r *http.Request, id string) {
	flag, err := h.svc.GetFlag(id)
	if err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, flag)
}

// HandleUpdateFlag handles PUT /v2/featureflags/flags/{id}
func (h *FeatureFlagHandler) HandleUpdateFlag(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateFeatureFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	flag, err := h.svc.UpdateFlag(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeFFError(w, status, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, flag)
}

// HandleDeleteFlag handles DELETE /v2/featureflags/flags/{id}
func (h *FeatureFlagHandler) HandleDeleteFlag(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteFlag(id); err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateRule handles POST /v2/featureflags/flags/{id}/rules
func (h *FeatureFlagHandler) HandleCreateRule(w http.ResponseWriter, r *http.Request, flagID string) {
	var req model.CreateTargetingRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	req.FlagID = flagID
	if req.WorkspaceID == "" {
		req.WorkspaceID = getFFWorkspaceID(r)
	}
	rule, err := h.svc.CreateRule(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeFFError(w, status, err.Error())
		return
	}
	writeFFJSON(w, http.StatusCreated, rule)
}

// HandleListRules handles GET /v2/featureflags/flags/{id}/rules
func (h *FeatureFlagHandler) HandleListRules(w http.ResponseWriter, r *http.Request, flagID string) {
	rules, err := h.svc.ListRulesByFlag(flagID)
	if err != nil {
		writeFFError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, map[string]any{
		"rules": rules,
		"total": len(rules),
	})
}

// HandleDeleteRule handles DELETE /v2/featureflags/rules/{id}
func (h *FeatureFlagHandler) HandleDeleteRule(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRule(id); err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
