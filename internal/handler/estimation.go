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

// EstimationHandler exposes HTTP endpoints for planning poker sessions, rounds, and votes
type EstimationHandler struct {
	svc service.EstimationService
}

// GlobalEstimationHandler is the singleton handler instance
var GlobalEstimationHandler *EstimationHandler

// InitEstimationHandler initializes the global EstimationHandler singleton
func InitEstimationHandler(svc service.EstimationService) {
	GlobalEstimationHandler = &EstimationHandler{svc: svc}
}

func getEstimationWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeEstimationJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeEstimationError(w http.ResponseWriter, status int, msg string) {
	writeEstimationJSON(w, status, map[string]string{"error": msg})
}

// writeEstimationServiceError maps service errors to HTTP status codes: a request that conflicts with the
// session or round state is 409, a missing resource 404, and anything else (bad cards, missing fields) 400.
func writeEstimationServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrEstimationSessionClosed),
		errors.Is(err, model.ErrEstimationRoundInProgress),
		errors.Is(err, model.ErrEstimationRoundNotVoting),
		errors.Is(err, model.ErrEstimationRoundNotRevealed),
		errors.Is(err, model.ErrEstimationNoVotes):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeEstimationError(w, status, err.Error())
}

// decodeEstimationBody decodes an optional JSON body; an empty body leaves dst at its zero value
func decodeEstimationBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.ContentLength == 0 {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeEstimationError(w, http.StatusBadRequest, "invalid JSON payload")
		return false
	}
	return true
}

// HandleCreateSession handles POST /v2/estimations
func (h *EstimationHandler) HandleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req model.CreateEstimationSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEstimationError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getEstimationWorkspaceID(r)
	}
	sess, err := h.svc.CreateSession(req)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusCreated, sess)
}

// HandleListSessions handles GET /v2/estimations?status=&facilitator=
func (h *EstimationHandler) HandleListSessions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 50, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := h.svc.ListSessions(model.EstimationSessionFilter{
		WorkspaceID: getEstimationWorkspaceID(r),
		Status:      q.Get("status"),
		Facilitator: q.Get("facilitator"),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeEstimationError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEstimationJSON(w, http.StatusOK, map[string]any{
		"sessions": items,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleGetSession handles GET /v2/estimations/{id}
func (h *EstimationHandler) HandleGetSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, err := h.svc.GetSession(id)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, sess)
}

// HandleUpdateSession handles PUT/PATCH /v2/estimations/{id}
func (h *EstimationHandler) HandleUpdateSession(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateEstimationSessionRequest
	if !decodeEstimationBody(w, r, &req) {
		return
	}
	sess, err := h.svc.UpdateSession(id, req)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, sess)
}

// HandleCloseSession handles POST /v2/estimations/{id}/close
func (h *EstimationHandler) HandleCloseSession(w http.ResponseWriter, r *http.Request, id string) {
	sess, err := h.svc.CloseSession(id)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, sess)
}

// HandleDeleteSession handles DELETE /v2/estimations/{id}
func (h *EstimationHandler) HandleDeleteSession(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSession(id); err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleSessionSummary handles GET /v2/estimations/{id}/summary
func (h *EstimationHandler) HandleSessionSummary(w http.ResponseWriter, r *http.Request, id string) {
	sum, err := h.svc.GetSessionSummary(id)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, sum)
}

// HandleStartRound handles POST /v2/estimations/{id}/rounds
func (h *EstimationHandler) HandleStartRound(w http.ResponseWriter, r *http.Request, sessionID string) {
	var req model.StartEstimationRoundRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeEstimationError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	rd, err := h.svc.StartRound(sessionID, req)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusCreated, rd)
}

// HandleListRounds handles GET /v2/estimations/{id}/rounds?status=
func (h *EstimationHandler) HandleListRounds(w http.ResponseWriter, r *http.Request, sessionID string) {
	items, err := h.svc.ListRounds(sessionID, r.URL.Query().Get("status"))
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, map[string]any{"rounds": items, "total": len(items)})
}

// HandleGetRound handles GET /v2/estimations/rounds/{id}; cards stay hidden until the round is revealed
func (h *EstimationHandler) HandleGetRound(w http.ResponseWriter, r *http.Request, roundID string) {
	view, err := h.svc.GetRound(roundID)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, view)
}

// HandleTaskHistory handles GET /v2/estimations/tasks/{taskId}/history
func (h *EstimationHandler) HandleTaskHistory(w http.ResponseWriter, r *http.Request, taskID string) {
	items, err := h.svc.TaskEstimateHistory(getEstimationWorkspaceID(r), taskID)
	if err != nil {
		writeEstimationServiceError(w, err)
		return
	}
	writeEstimationJSON(w, http.StatusOK, map[string]any{"task_id": taskID, "rounds": items, "total": len(items)})
}

// HandleGetAnalytics handles GET /v2/estimations/analytics
func (h *EstimationHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetAnalytics(getEstimationWorkspaceID(r))
	if err != nil {
		writeEstimationError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeEstimationJSON(w, http.StatusOK, a)
}
