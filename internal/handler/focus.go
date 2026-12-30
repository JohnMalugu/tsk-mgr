package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// FocusHandler exposes HTTP endpoints for Pomodoro focus sessions, interruptions, settings, and stats
type FocusHandler struct {
	svc service.FocusService
}

// GlobalFocusHandler is the singleton handler instance
var GlobalFocusHandler *FocusHandler

// InitFocusHandler initializes the global FocusHandler singleton
func InitFocusHandler(svc service.FocusService) {
	GlobalFocusHandler = &FocusHandler{svc: svc}
}

func getFocusWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeFocusJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeFocusError(w http.ResponseWriter, status int, msg string) {
	writeFocusJSON(w, status, map[string]string{"error": msg})
}

// writeFocusServiceError maps service errors to HTTP status codes: requests that conflict with a session's
// state are 409, a missing session (or no active one) 404, and anything else 400.
func writeFocusServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrFocusSessionActive),
		errors.Is(err, model.ErrFocusSessionNotRunning),
		errors.Is(err, model.ErrFocusSessionNotPaused),
		errors.Is(err, model.ErrFocusSessionEnded):
		status = http.StatusConflict
	case errors.Is(err, model.ErrNoActiveFocusSession), strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeFocusError(w, status, err.Error())
}

// decodeFocusBody decodes an optional JSON body; an empty body leaves dst at its zero value
func decodeFocusBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.ContentLength == 0 {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeFocusError(w, http.StatusBadRequest, "invalid JSON payload")
		return false
	}
	return true
}

// HandleGetSettings handles GET /v2/focus/settings?user=
func (h *FocusHandler) HandleGetSettings(w http.ResponseWriter, r *http.Request) {
	s, err := h.svc.GetSettings(getFocusWorkspaceID(r), r.URL.Query().Get("user"))
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, s)
}

// HandleUpdateSettings handles PUT/PATCH /v2/focus/settings?user=
func (h *FocusHandler) HandleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req model.UpdateFocusSettingsRequest
	if !decodeFocusBody(w, r, &req) {
		return
	}
	s, err := h.svc.UpdateSettings(getFocusWorkspaceID(r), r.URL.Query().Get("user"), req)
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, s)
}

// HandleNext handles GET /v2/focus/next?user=
func (h *FocusHandler) HandleNext(w http.ResponseWriter, r *http.Request) {
	sug, err := h.svc.Suggest(getFocusWorkspaceID(r), r.URL.Query().Get("user"))
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, sug)
}

// HandleStart handles POST /v2/focus/sessions
func (h *FocusHandler) HandleStart(w http.ResponseWriter, r *http.Request) {
	var req model.StartFocusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeFocusError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getFocusWorkspaceID(r)
	}
	f, err := h.svc.Start(req)
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusCreated, f)
}

// HandleActive handles GET /v2/focus/sessions/active?user=
func (h *FocusHandler) HandleActive(w http.ResponseWriter, r *http.Request) {
	f, err := h.svc.GetActive(getFocusWorkspaceID(r), r.URL.Query().Get("user"))
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, f)
}

// HandleGetSession handles GET /v2/focus/sessions/{id}
func (h *FocusHandler) HandleGetSession(w http.ResponseWriter, r *http.Request, id string) {
	f, err := h.svc.GetSession(id)
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, f)
}

// parseFocusDay turns an optional YYYY-MM-DD query value into a UTC day; offsetDays shifts it (1 = next day)
func parseFocusDay(v string, offsetDays int) (*time.Time, error) {
	if v == "" {
		return nil, nil
	}
	d, err := model.ParseHabitDay(v)
	if err != nil {
		return nil, err
	}
	d = d.AddDate(0, 0, offsetDays)
	return &d, nil
}

// HandleListSessions handles GET /v2/focus/sessions?user=&task_id=&kind=&status=&from=&to=
func (h *FocusHandler) HandleListSessions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	from, err := parseFocusDay(q.Get("from"), 0)
	if err != nil {
		writeFocusError(w, http.StatusBadRequest, err.Error())
		return
	}
	to, err := parseFocusDay(q.Get("to"), 1) // "to" is inclusive: sessions before the next day
	if err != nil {
		writeFocusError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit, offset := 50, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := h.svc.ListSessions(model.FocusSessionFilter{
		WorkspaceID: getFocusWorkspaceID(r),
		User:        q.Get("user"),
		TaskID:      q.Get("task_id"),
		Kind:        q.Get("kind"),
		Status:      q.Get("status"),
		From:        from,
		To:          to,
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeFocusError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeFocusJSON(w, http.StatusOK, map[string]any{"sessions": items, "total": total, "limit": limit, "offset": offset})
}

// HandleStats handles GET /v2/focus/stats?user=&from=&to=
func (h *FocusHandler) HandleStats(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	st, err := h.svc.Stats(getFocusWorkspaceID(r), q.Get("user"), q.Get("from"), q.Get("to"))
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, st)
}

// HandleSessionAction handles POST /v2/focus/sessions/{id}/{pause|resume|complete|abandon}
func (h *FocusHandler) HandleSessionAction(w http.ResponseWriter, r *http.Request, id, action string) {
	var (
		f   *model.FocusSession
		err error
	)
	switch action {
	case "pause":
		f, err = h.svc.Pause(id)
	case "resume":
		f, err = h.svc.Resume(id)
	case "complete", "abandon":
		var req model.EndFocusRequest
		if !decodeFocusBody(w, r, &req) {
			return
		}
		if action == "complete" {
			f, err = h.svc.Complete(id, req)
		} else {
			f, err = h.svc.Abandon(id, req)
		}
	default:
		writeFocusError(w, http.StatusNotFound, "focus endpoint not found")
		return
	}
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, f)
}

// HandleInterrupt handles POST /v2/focus/sessions/{id}/interruptions
func (h *FocusHandler) HandleInterrupt(w http.ResponseWriter, r *http.Request, id string) {
	var req model.InterruptFocusRequest
	if !decodeFocusBody(w, r, &req) {
		return
	}
	i, err := h.svc.Interrupt(id, req)
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusCreated, i)
}

// HandleListInterruptions handles GET /v2/focus/sessions/{id}/interruptions
func (h *FocusHandler) HandleListInterruptions(w http.ResponseWriter, r *http.Request, id string) {
	items, err := h.svc.ListInterruptions(id)
	if err != nil {
		writeFocusServiceError(w, err)
		return
	}
	writeFocusJSON(w, http.StatusOK, map[string]any{"interruptions": items, "total": len(items)})
}

func focusMethodNotAllowed(w http.ResponseWriter) {
	writeFocusError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/focus/* requests: settings, next, stats, and sessions (where "active" is a
// reserved segment and anything else is a session id).
func (h *FocusHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/focus"), "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "settings":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetSettings(w, r)
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateSettings(w, r)
		default:
			focusMethodNotAllowed(w)
		}

	case path == "next" || path == "stats":
		if r.Method != http.MethodGet {
			focusMethodNotAllowed(w)
			return
		}
		if path == "next" {
			h.HandleNext(w, r)
		} else {
			h.HandleStats(w, r)
		}

	case path == "sessions":
		switch r.Method {
		case http.MethodPost:
			h.HandleStart(w, r)
		case http.MethodGet:
			h.HandleListSessions(w, r)
		default:
			focusMethodNotAllowed(w)
		}

	case path == "sessions/active":
		if r.Method == http.MethodGet {
			h.HandleActive(w, r)
			return
		}
		focusMethodNotAllowed(w)

	case len(parts) == 2 && parts[0] == "sessions":
		if r.Method == http.MethodGet {
			h.HandleGetSession(w, r, parts[1])
			return
		}
		focusMethodNotAllowed(w)

	case len(parts) == 3 && parts[0] == "sessions" && parts[1] != "active" && parts[2] == "interruptions":
		switch r.Method {
		case http.MethodPost:
			h.HandleInterrupt(w, r, parts[1])
		case http.MethodGet:
			h.HandleListInterruptions(w, r, parts[1])
		default:
			focusMethodNotAllowed(w)
		}

	case len(parts) == 3 && parts[0] == "sessions" && parts[1] != "active":
		if r.Method == http.MethodPost {
			h.HandleSessionAction(w, r, parts[1], parts[2])
			return
		}
		focusMethodNotAllowed(w)

	default:
		writeFocusError(w, http.StatusNotFound, "focus endpoint not found")
	}
}
