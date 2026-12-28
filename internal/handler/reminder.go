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

// ReminderHandler exposes HTTP endpoints for task reminders, snoozing, dispatch, and task watchers
type ReminderHandler struct {
	svc service.ReminderService
}

// GlobalReminderHandler is the singleton handler instance
var GlobalReminderHandler *ReminderHandler

// InitReminderHandler initializes the global ReminderHandler singleton
func InitReminderHandler(svc service.ReminderService) {
	GlobalReminderHandler = &ReminderHandler{svc: svc}
}

func getReminderWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeReminderJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeReminderError(w http.ResponseWriter, status int, msg string) {
	writeReminderJSON(w, status, map[string]string{"error": msg})
}

// writeReminderServiceError maps service errors to HTTP status codes:
// changes to closed reminders and duplicate watchers are 409, missing resources 404, everything else 400.
func writeReminderServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrReminderClosed), strings.Contains(err.Error(), "already watching"):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeReminderError(w, status, err.Error())
}

// HandleCreateReminder handles POST /v2/reminders
func (h *ReminderHandler) HandleCreateReminder(w http.ResponseWriter, r *http.Request) {
	var req model.CreateReminderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeReminderError(w, http.StatusBadRequest, "invalid JSON payload (remind_at must be RFC 3339)")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getReminderWorkspaceID(r)
	}
	rem, err := h.svc.CreateReminder(req)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusCreated, rem)
}

// HandleListReminders handles GET /v2/reminders
func (h *ReminderHandler) HandleListReminders(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 50, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := h.svc.ListReminders(model.ReminderFilter{
		WorkspaceID: getReminderWorkspaceID(r),
		TaskID:      q.Get("task_id"),
		Recipient:   q.Get("recipient"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	})
	if err != nil {
		writeReminderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeReminderJSON(w, http.StatusOK, map[string]any{
		"reminders": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetReminder handles GET /v2/reminders/{id}
func (h *ReminderHandler) HandleGetReminder(w http.ResponseWriter, r *http.Request, id string) {
	rem, err := h.svc.GetReminder(id)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, rem)
}

// HandleUpdateReminder handles PUT/PATCH /v2/reminders/{id}
func (h *ReminderHandler) HandleUpdateReminder(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateReminderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeReminderError(w, http.StatusBadRequest, "invalid JSON payload (remind_at must be RFC 3339)")
		return
	}
	rem, err := h.svc.UpdateReminder(id, req)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, rem)
}

// HandleDeleteReminder handles DELETE /v2/reminders/{id}
func (h *ReminderHandler) HandleDeleteReminder(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReminder(id); err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleSnoozeReminder handles POST /v2/reminders/{id}/snooze
func (h *ReminderHandler) HandleSnoozeReminder(w http.ResponseWriter, r *http.Request, id string) {
	var req model.SnoozeReminderRequest
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeReminderError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
	}
	rem, err := h.svc.SnoozeReminder(id, req.Minutes)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, rem)
}

// HandleCancelReminder handles POST /v2/reminders/{id}/cancel
func (h *ReminderHandler) HandleCancelReminder(w http.ResponseWriter, r *http.Request, id string) {
	rem, err := h.svc.CancelReminder(id)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, rem)
}

// HandleDispatch handles POST /v2/reminders/dispatch: fires every reminder due now
func (h *ReminderHandler) HandleDispatch(w http.ResponseWriter, r *http.Request) {
	fired, err := h.svc.DispatchDue(time.Now())
	if err != nil {
		writeReminderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeReminderJSON(w, http.StatusOK, map[string]any{"dispatched": fired, "total": len(fired)})
}

// HandleAddWatcher handles POST /v2/reminders/watchers
func (h *ReminderHandler) HandleAddWatcher(w http.ResponseWriter, r *http.Request) {
	var req model.AddWatcherRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeReminderError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getReminderWorkspaceID(r)
	}
	wat, err := h.svc.AddWatcher(req)
	if err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusCreated, wat)
}

// HandleListWatchers handles GET /v2/reminders/watchers?task_id=&user_id=
func (h *ReminderHandler) HandleListWatchers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items, err := h.svc.ListWatchers(getReminderWorkspaceID(r), q.Get("task_id"), q.Get("user_id"))
	if err != nil {
		writeReminderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeReminderJSON(w, http.StatusOK, map[string]any{"watchers": items, "total": len(items)})
}

// HandleRemoveWatcher handles DELETE /v2/reminders/watchers/{id}
func (h *ReminderHandler) HandleRemoveWatcher(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.RemoveWatcher(id); err != nil {
		writeReminderServiceError(w, err)
		return
	}
	writeReminderJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/reminders/analytics
func (h *ReminderHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetAnalytics(getReminderWorkspaceID(r))
	if err != nil {
		writeReminderError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeReminderJSON(w, http.StatusOK, a)
}

func reminderMethodNotAllowed(w http.ResponseWriter) {
	writeReminderError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/reminders/* requests. "dispatch", "analytics", and "watchers" are reserved
// first segments; any other first segment is a reminder id.
func (h *ReminderHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/reminders"), "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateReminder(w, r)
		case http.MethodGet:
			h.HandleListReminders(w, r)
		default:
			reminderMethodNotAllowed(w)
		}

	case path == "dispatch":
		if r.Method == http.MethodPost {
			h.HandleDispatch(w, r)
			return
		}
		reminderMethodNotAllowed(w)

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		reminderMethodNotAllowed(w)

	case path == "watchers":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddWatcher(w, r)
		case http.MethodGet:
			h.HandleListWatchers(w, r)
		default:
			reminderMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[0] == "watchers":
		if r.Method == http.MethodDelete {
			h.HandleRemoveWatcher(w, r, parts[1])
			return
		}
		reminderMethodNotAllowed(w)

	case parts[0] == "dispatch" || parts[0] == "analytics" || parts[0] == "watchers":
		writeReminderError(w, http.StatusNotFound, "reminder endpoint not found")

	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			h.HandleGetReminder(w, r, parts[0])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateReminder(w, r, parts[0])
		case http.MethodDelete:
			h.HandleDeleteReminder(w, r, parts[0])
		default:
			reminderMethodNotAllowed(w)
		}

	case len(parts) == 2 && (parts[1] == "snooze" || parts[1] == "cancel"):
		if r.Method != http.MethodPost {
			reminderMethodNotAllowed(w)
			return
		}
		if parts[1] == "snooze" {
			h.HandleSnoozeReminder(w, r, parts[0])
		} else {
			h.HandleCancelReminder(w, r, parts[0])
		}

	default:
		writeReminderError(w, http.StatusNotFound, "reminder endpoint not found")
	}
}
