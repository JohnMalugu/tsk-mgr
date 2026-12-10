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

// HandleEvaluateFlag handles POST /v2/featureflags/flags/{id}/evaluate
func (h *FeatureFlagHandler) HandleEvaluateFlag(w http.ResponseWriter, r *http.Request, flagID string) {
	var req model.EvaluateFlagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	eval, err := h.svc.EvaluateFlag(flagID, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeFFError(w, status, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, eval)
}

// HandleListEvaluations handles GET /v2/featureflags/evaluations
func (h *FeatureFlagHandler) HandleListEvaluations(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseFFPagination(r)
	filter := model.FlagEvaluationFilter{
		WorkspaceID: getFFWorkspaceID(r),
		FlagID:      r.URL.Query().Get("flag_id"),
		SubjectKey:  r.URL.Query().Get("subject_key"),
		Reason:      r.URL.Query().Get("reason"),
		Limit:       limit,
		Offset:      offset,
	}
	evals, total, err := h.svc.ListEvaluations(filter)
	if err != nil {
		writeFFError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, map[string]any{
		"evaluations": evals,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleCreateExperiment handles POST /v2/featureflags/experiments
func (h *FeatureFlagHandler) HandleCreateExperiment(w http.ResponseWriter, r *http.Request) {
	var req model.CreateFlagExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getFFWorkspaceID(r)
	}
	exp, err := h.svc.CreateExperiment(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeFFError(w, status, err.Error())
		return
	}
	writeFFJSON(w, http.StatusCreated, exp)
}

// HandleListExperiments handles GET /v2/featureflags/experiments
func (h *FeatureFlagHandler) HandleListExperiments(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseFFPagination(r)
	filter := model.FlagExperimentFilter{
		WorkspaceID: getFFWorkspaceID(r),
		FlagID:      r.URL.Query().Get("flag_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	exps, total, err := h.svc.ListExperiments(filter)
	if err != nil {
		writeFFError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, map[string]any{
		"experiments": exps,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleGetExperiment handles GET /v2/featureflags/experiments/{id}
func (h *FeatureFlagHandler) HandleGetExperiment(w http.ResponseWriter, r *http.Request, id string) {
	exp, err := h.svc.GetExperiment(id)
	if err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, exp)
}

// HandleStartExperiment handles POST /v2/featureflags/experiments/{id}/start
func (h *FeatureFlagHandler) HandleStartExperiment(w http.ResponseWriter, r *http.Request, id string) {
	exp, err := h.svc.StartExperiment(id)
	if err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, exp)
}

// HandleConcludeExperiment handles POST /v2/featureflags/experiments/{id}/conclude
func (h *FeatureFlagHandler) HandleConcludeExperiment(w http.ResponseWriter, r *http.Request, id string) {
	var req model.ConcludeExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFFError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	exp, err := h.svc.ConcludeExperiment(id, req)
	if err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, exp)
}

// HandleDeleteExperiment handles DELETE /v2/featureflags/experiments/{id}
func (h *FeatureFlagHandler) HandleDeleteExperiment(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteExperiment(id); err != nil {
		writeFFError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/featureflags/analytics
func (h *FeatureFlagHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getFFWorkspaceID(r))
	if err != nil {
		writeFFError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFFJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/featureflags/* routes
func (h *FeatureFlagHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/featureflags")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/evaluations" && r.Method == http.MethodGet:
		h.HandleListEvaluations(w, r)
		return

	case path == "/flags":
		switch r.Method {
		case http.MethodGet:
			h.HandleListFlags(w, r)
		case http.MethodPost:
			h.HandleCreateFlag(w, r)
		default:
			writeFFError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/flags/"):
		rest := strings.TrimPrefix(path, "/flags/")
		if strings.HasSuffix(rest, "/rules") {
			flagID := strings.TrimSuffix(rest, "/rules")
			switch r.Method {
			case http.MethodGet:
				h.HandleListRules(w, r, flagID)
			case http.MethodPost:
				h.HandleCreateRule(w, r, flagID)
			default:
				writeFFError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if strings.HasSuffix(rest, "/evaluate") && r.Method == http.MethodPost {
			flagID := strings.TrimSuffix(rest, "/evaluate")
			h.HandleEvaluateFlag(w, r, flagID)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetFlag(w, r, rest)
		case http.MethodPut:
			h.HandleUpdateFlag(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteFlag(w, r, rest)
		default:
			writeFFError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/rules/") && r.Method == http.MethodDelete:
		ruleID := strings.TrimPrefix(path, "/rules/")
		h.HandleDeleteRule(w, r, ruleID)
		return

	case path == "/experiments":
		switch r.Method {
		case http.MethodGet:
			h.HandleListExperiments(w, r)
		case http.MethodPost:
			h.HandleCreateExperiment(w, r)
		default:
			writeFFError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/experiments/"):
		rest := strings.TrimPrefix(path, "/experiments/")
		if strings.HasSuffix(rest, "/start") && r.Method == http.MethodPost {
			expID := strings.TrimSuffix(rest, "/start")
			h.HandleStartExperiment(w, r, expID)
			return
		}
		if strings.HasSuffix(rest, "/conclude") && r.Method == http.MethodPost {
			expID := strings.TrimSuffix(rest, "/conclude")
			h.HandleConcludeExperiment(w, r, expID)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetExperiment(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteExperiment(w, r, rest)
		default:
			writeFFError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeFFError(w, http.StatusNotFound, "feature flags route not found")
}
