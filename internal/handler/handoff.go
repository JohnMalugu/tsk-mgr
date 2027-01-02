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

// HandoffHandler exposes HTTP endpoints for task handoffs
type HandoffHandler struct {
	svc service.HandoffService
}

// GlobalHandoffHandler is the singleton handler instance
var GlobalHandoffHandler *HandoffHandler

// InitHandoffHandler initializes the global HandoffHandler singleton
func InitHandoffHandler(svc service.HandoffService) {
	GlobalHandoffHandler = &HandoffHandler{svc: svc}
}

func getHandoffWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeHandoffJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeHandoffError(w http.ResponseWriter, status int, msg string) {
	writeHandoffJSON(w, status, map[string]string{"error": msg})
}

// writeHandoffServiceError maps service errors to HTTP status codes: state conflicts are 409,
// acting on someone else's handoff 403, missing resources 404, and anything else 400.
func writeHandoffServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrHandoffOpenForTask),
		errors.Is(err, model.ErrHandoffWrongStatus),
		errors.Is(err, model.ErrHandoffChecklistIncomplete):
		status = http.StatusConflict
	case errors.Is(err, model.ErrHandoffNotParty):
		status = http.StatusForbidden
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeHandoffError(w, status, err.Error())
}

// decodeHandoffBody decodes a JSON body; an empty body leaves dst at its zero value
func decodeHandoffBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.ContentLength == 0 {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeHandoffError(w, http.StatusBadRequest, "invalid JSON payload")
		return false
	}
	return true
}

// respondHandoff writes a service result or its error
func respondHandoff(w http.ResponseWriter, status int, v any, err error) {
	if err != nil {
		writeHandoffServiceError(w, err)
		return
	}
	writeHandoffJSON(w, status, v)
}

// HandleCreate handles POST /v2/handoffs
func (h *HandoffHandler) HandleCreate(w http.ResponseWriter, r *http.Request) {
	var req model.CreateHandoffRequest
	if !decodeHandoffBody(w, r, &req) {
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getHandoffWorkspaceID(r)
	}
	out, err := h.svc.CreateHandoff(req)
	respondHandoff(w, http.StatusCreated, out, err)
}

// HandleList handles GET /v2/handoffs?task_id=&from_user=&to_user=&status=
func (h *HandoffHandler) HandleList(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 50, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := h.svc.ListHandoffs(model.HandoffFilter{
		WorkspaceID: getHandoffWorkspaceID(r), TaskID: q.Get("task_id"), FromUser: q.Get("from_user"),
		ToUser: q.Get("to_user"), Status: q.Get("status"), Limit: limit, Offset: offset,
	})
	if err != nil {
		writeHandoffError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeHandoffJSON(w, http.StatusOK, map[string]any{"handoffs": items, "total": total, "limit": limit, "offset": offset})
}

// HandleBox handles GET /v2/handoffs/inbox?user= and GET /v2/handoffs/outbox?user=
func (h *HandoffHandler) HandleBox(w http.ResponseWriter, r *http.Request, box string) {
	ws, user := getHandoffWorkspaceID(r), r.URL.Query().Get("user")
	var (
		items []model.Handoff
		err   error
	)
	if box == "inbox" {
		items, err = h.svc.Inbox(ws, user)
	} else {
		items, err = h.svc.Outbox(ws, user)
	}
	if err != nil {
		writeHandoffServiceError(w, err)
		return
	}
	writeHandoffJSON(w, http.StatusOK, map[string]any{"handoffs": items, "total": len(items)})
}

// HandleExpire handles POST /v2/handoffs/expire, for a periodic job
func (h *HandoffHandler) HandleExpire(w http.ResponseWriter, r *http.Request) {
	n, err := h.svc.ExpireDue()
	if err != nil {
		writeHandoffError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeHandoffJSON(w, http.StatusOK, map[string]int{"expired": n})
}

// HandleAnalytics handles GET /v2/handoffs/analytics
func (h *HandoffHandler) HandleAnalytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetAnalytics(getHandoffWorkspaceID(r))
	if err != nil {
		writeHandoffError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeHandoffJSON(w, http.StatusOK, a)
}

// HandleUpdate handles PUT/PATCH /v2/handoffs/{id} (drafts only)
func (h *HandoffHandler) HandleUpdate(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateHandoffRequest
	if !decodeHandoffBody(w, r, &req) {
		return
	}
	out, err := h.svc.UpdateDraft(id, req)
	respondHandoff(w, http.StatusOK, out, err)
}

// HandleAction handles POST /v2/handoffs/{id}/{send|cancel|accept|decline}
func (h *HandoffHandler) HandleAction(w http.ResponseWriter, r *http.Request, id, action string) {
	var req model.HandoffActionRequest
	if !decodeHandoffBody(w, r, &req) {
		return
	}
	var (
		out *model.Handoff
		err error
	)
	switch action {
	case "send":
		out, err = h.svc.Send(id, req)
	case "cancel":
		out, err = h.svc.Cancel(id, req)
	case "accept":
		out, err = h.svc.Accept(id, req)
	case "decline":
		out, err = h.svc.Decline(id, req)
	default:
		writeHandoffError(w, http.StatusNotFound, "handoff endpoint not found")
		return
	}
	respondHandoff(w, http.StatusOK, out, err)
}

// HandleAddItem handles POST /v2/handoffs/{id}/items
func (h *HandoffHandler) HandleAddItem(w http.ResponseWriter, r *http.Request, id string) {
	var req model.AddHandoffItemRequest
	if !decodeHandoffBody(w, r, &req) {
		return
	}
	out, err := h.svc.AddItem(id, req)
	respondHandoff(w, http.StatusCreated, out, err)
}

// HandleSetItem handles PUT/PATCH /v2/handoffs/items/{id} with {"actor": "...", "done": true}
func (h *HandoffHandler) HandleSetItem(w http.ResponseWriter, r *http.Request, itemID string) {
	var req model.SetHandoffItemRequest
	if !decodeHandoffBody(w, r, &req) {
		return
	}
	out, err := h.svc.SetItem(itemID, req)
	respondHandoff(w, http.StatusOK, out, err)
}

func handoffMethodNotAllowed(w http.ResponseWriter) {
	writeHandoffError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/handoffs/* requests. "inbox", "outbox", "expire", "analytics", and "items"
// are reserved first segments; any other first segment is a handoff id.
func (h *HandoffHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/handoffs"), "/")
	parts := strings.Split(path, "/")
	m := r.Method
	actor := r.URL.Query().Get("actor")

	switch {
	case path == "":
		switch m {
		case http.MethodPost:
			h.HandleCreate(w, r)
		case http.MethodGet:
			h.HandleList(w, r)
		default:
			handoffMethodNotAllowed(w)
		}

	case path == "inbox" || path == "outbox":
		if m == http.MethodGet {
			h.HandleBox(w, r, path)
			return
		}
		handoffMethodNotAllowed(w)

	case path == "expire":
		if m == http.MethodPost {
			h.HandleExpire(w, r)
			return
		}
		handoffMethodNotAllowed(w)

	case path == "analytics":
		if m == http.MethodGet {
			h.HandleAnalytics(w, r)
			return
		}
		handoffMethodNotAllowed(w)

	case len(parts) == 2 && parts[0] == "items":
		switch m {
		case http.MethodPut, http.MethodPatch:
			h.HandleSetItem(w, r, parts[1])
		case http.MethodDelete:
			out, err := h.svc.DeleteItem(parts[1], actor)
			respondHandoff(w, http.StatusOK, out, err)
		default:
			handoffMethodNotAllowed(w)
		}

	case parts[0] == "inbox" || parts[0] == "outbox" || parts[0] == "expire" || parts[0] == "analytics" || parts[0] == "items":
		writeHandoffError(w, http.StatusNotFound, "handoff endpoint not found")

	case len(parts) == 1:
		switch m {
		case http.MethodGet:
			out, err := h.svc.GetHandoff(parts[0])
			respondHandoff(w, http.StatusOK, out, err)
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdate(w, r, parts[0])
		case http.MethodDelete:
			err := h.svc.DeleteDraft(parts[0], actor)
			respondHandoff(w, http.StatusOK, map[string]string{"status": "deleted", "id": parts[0]}, err)
		default:
			handoffMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[1] == "items":
		if m == http.MethodPost {
			h.HandleAddItem(w, r, parts[0])
			return
		}
		handoffMethodNotAllowed(w)

	case len(parts) == 2:
		if m == http.MethodPost {
			h.HandleAction(w, r, parts[0], parts[1])
			return
		}
		handoffMethodNotAllowed(w)

	default:
		writeHandoffError(w, http.StatusNotFound, "handoff endpoint not found")
	}
}
