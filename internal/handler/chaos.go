package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// ChaosHandler exposes HTTP endpoints for Enterprise Chaos Engineering & Resilience GameDays
type ChaosHandler struct {
	svc service.ChaosService
}

// GlobalChaosHandler is the singleton handler instance
var GlobalChaosHandler *ChaosHandler

// InitChaosHandler initializes the global ChaosHandler singleton
func InitChaosHandler(svc service.ChaosService) {
	GlobalChaosHandler = &ChaosHandler{svc: svc}
}

func getChaosWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeChaosJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeChaosError(w http.ResponseWriter, status int, msg string) {
	writeChaosJSON(w, status, map[string]string{"error": msg})
}

func parseChaosPagination(r *http.Request) (int, int) {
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

// HandleCreateExperiment handles POST /v2/chaos/experiments
func (h *ChaosHandler) HandleCreateExperiment(w http.ResponseWriter, r *http.Request) {
	var req model.CreateChaosExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeChaosError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getChaosWorkspaceID(r)
	}
	exp, err := h.svc.CreateExperiment(req)
	if err != nil {
		writeChaosError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusCreated, exp)
}

// HandleListExperiments handles GET /v2/chaos/experiments
func (h *ChaosHandler) HandleListExperiments(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseChaosPagination(r)
	filter := model.ChaosExperimentFilter{
		WorkspaceID:   getChaosWorkspaceID(r),
		TargetService: r.URL.Query().Get("target_service"),
		Environment:   r.URL.Query().Get("environment"),
		FaultType:     r.URL.Query().Get("fault_type"),
		Status:        r.URL.Query().Get("status"),
		Limit:         limit,
		Offset:        offset,
	}
	exps, total, err := h.svc.ListExperiments(filter)
	if err != nil {
		writeChaosError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, map[string]any{
		"experiments": exps,
		"total":       total,
		"limit":       limit,
		"offset":      offset,
	})
}

// HandleGetExperiment handles GET /v2/chaos/experiments/{id}
func (h *ChaosHandler) HandleGetExperiment(w http.ResponseWriter, r *http.Request, id string) {
	exp, err := h.svc.GetExperiment(id)
	if err != nil {
		writeChaosError(w, http.StatusNotFound, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, exp)
}

// HandleStartExperiment handles POST /v2/chaos/experiments/{id}/start
func (h *ChaosHandler) HandleStartExperiment(w http.ResponseWriter, r *http.Request, id string) {
	exp, err := h.svc.StartExperiment(id)
	if err != nil {
		writeChaosError(w, http.StatusNotFound, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, exp)
}

// HandleCompleteExperiment handles POST /v2/chaos/experiments/{id}/complete
func (h *ChaosHandler) HandleCompleteExperiment(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteChaosExperimentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeChaosError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	exp, err := h.svc.CompleteExperiment(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeChaosError(w, status, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, exp)
}

// HandleDeleteExperiment handles DELETE /v2/chaos/experiments/{id}
func (h *ChaosHandler) HandleDeleteExperiment(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteExperiment(id); err != nil {
		writeChaosError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateGameDay handles POST /v2/chaos/gamedays
func (h *ChaosHandler) HandleCreateGameDay(w http.ResponseWriter, r *http.Request) {
	var req model.CreateChaosGameDayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeChaosError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getChaosWorkspaceID(r)
	}
	gd, err := h.svc.CreateGameDay(req)
	if err != nil {
		writeChaosError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusCreated, gd)
}

// HandleListGameDays handles GET /v2/chaos/gamedays
func (h *ChaosHandler) HandleListGameDays(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseChaosPagination(r)
	filter := model.ChaosGameDayFilter{
		WorkspaceID: getChaosWorkspaceID(r),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	gds, total, err := h.svc.ListGameDays(filter)
	if err != nil {
		writeChaosError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, map[string]any{
		"gamedays": gds,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleGetGameDay handles GET /v2/chaos/gamedays/{id}
func (h *ChaosHandler) HandleGetGameDay(w http.ResponseWriter, r *http.Request, id string) {
	gd, err := h.svc.GetGameDay(id)
	if err != nil {
		writeChaosError(w, http.StatusNotFound, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, gd)
}

// HandleCompleteGameDay handles POST /v2/chaos/gamedays/{id}/complete
func (h *ChaosHandler) HandleCompleteGameDay(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteChaosGameDayRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeChaosError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	gd, err := h.svc.CompleteGameDay(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeChaosError(w, status, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, gd)
}

// HandleDeleteGameDay handles DELETE /v2/chaos/gamedays/{id}
func (h *ChaosHandler) HandleDeleteGameDay(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteGameDay(id); err != nil {
		writeChaosError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/chaos/analytics
func (h *ChaosHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getChaosWorkspaceID(r))
	if err != nil {
		writeChaosError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeChaosJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/chaos/* routes
func (h *ChaosHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/chaos")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/experiments":
		switch r.Method {
		case http.MethodGet:
			h.HandleListExperiments(w, r)
		case http.MethodPost:
			h.HandleCreateExperiment(w, r)
		default:
			writeChaosError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/experiments/"):
		rest := strings.TrimPrefix(path, "/experiments/")
		if strings.HasSuffix(rest, "/start") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/start")
			h.HandleStartExperiment(w, r, id)
			return
		}
		if strings.HasSuffix(rest, "/complete") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/complete")
			h.HandleCompleteExperiment(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetExperiment(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteExperiment(w, r, rest)
		default:
			writeChaosError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/gamedays":
		switch r.Method {
		case http.MethodGet:
			h.HandleListGameDays(w, r)
		case http.MethodPost:
			h.HandleCreateGameDay(w, r)
		default:
			writeChaosError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/gamedays/"):
		rest := strings.TrimPrefix(path, "/gamedays/")
		if strings.HasSuffix(rest, "/complete") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/complete")
			h.HandleCompleteGameDay(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetGameDay(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteGameDay(w, r, rest)
		default:
			writeChaosError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	writeChaosError(w, http.StatusNotFound, "chaos engineering route not found")
}
