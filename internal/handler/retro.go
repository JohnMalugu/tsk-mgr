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

// RetroHandler exposes HTTP endpoints for retrospectives, cards, grouping, voting, and action items
type RetroHandler struct {
	svc service.RetroService
}

// GlobalRetroHandler is the singleton handler instance
var GlobalRetroHandler *RetroHandler

// InitRetroHandler initializes the global RetroHandler singleton
func InitRetroHandler(svc service.RetroService) {
	GlobalRetroHandler = &RetroHandler{svc: svc}
}

func getRetroWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeRetroJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeRetroError(w http.ResponseWriter, status int, msg string) {
	writeRetroJSON(w, status, map[string]string{"error": msg})
}

// writeRetroServiceError maps service errors to HTTP status codes: actions the current phase does not
// allow and spent vote budgets are 409, changing someone else's card 403, missing resources 404,
// and anything else 400.
func writeRetroServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrRetroWrongPhase), errors.Is(err, model.ErrRetroVoteBudget):
		status = http.StatusConflict
	case errors.Is(err, model.ErrRetroNotAuthor):
		status = http.StatusForbidden
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeRetroError(w, status, err.Error())
}

// decodeRetroBody decodes a JSON body; an empty body leaves dst at its zero value
func decodeRetroBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	if r.ContentLength == 0 {
		return true
	}
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeRetroError(w, http.StatusBadRequest, "invalid JSON payload")
		return false
	}
	return true
}

// HandleCreateRetro handles POST /v2/retros
func (h *RetroHandler) HandleCreateRetro(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRetroRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getRetroWorkspaceID(r)
	}
	retro, err := h.svc.CreateRetro(req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusCreated, retro)
}

// HandleListRetros handles GET /v2/retros?phase=&sprint_id=
func (h *RetroHandler) HandleListRetros(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 50, 0
	if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 {
		limit = v
	}
	if v, err := strconv.Atoi(q.Get("offset")); err == nil && v >= 0 {
		offset = v
	}
	items, total, err := h.svc.ListRetros(model.RetroFilter{
		WorkspaceID: getRetroWorkspaceID(r), Phase: q.Get("phase"), SprintID: q.Get("sprint_id"), Limit: limit, Offset: offset,
	})
	if err != nil {
		writeRetroError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRetroJSON(w, http.StatusOK, map[string]any{"retros": items, "total": total, "limit": limit, "offset": offset})
}

// HandleGetRetro handles GET /v2/retros/{id}
func (h *RetroHandler) HandleGetRetro(w http.ResponseWriter, r *http.Request, id string) {
	retro, err := h.svc.GetRetro(id)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, retro)
}

// HandleUpdateRetro handles PUT/PATCH /v2/retros/{id}
func (h *RetroHandler) HandleUpdateRetro(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateRetroRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	retro, err := h.svc.UpdateRetro(id, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, retro)
}

// HandleDeleteRetro handles DELETE /v2/retros/{id}
func (h *RetroHandler) HandleDeleteRetro(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteRetro(id); err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAdvance handles POST /v2/retros/{id}/advance with an optional {"from": "<current phase>"}
func (h *RetroHandler) HandleAdvance(w http.ResponseWriter, r *http.Request, id string) {
	var req model.AdvanceRetroRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	retro, err := h.svc.AdvancePhase(id, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, retro)
}

// HandleBoard handles GET /v2/retros/{id}/board?viewer=
func (h *RetroHandler) HandleBoard(w http.ResponseWriter, r *http.Request, id string) {
	board, err := h.svc.Board(id, r.URL.Query().Get("viewer"))
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, board)
}

// HandleSummary handles GET /v2/retros/{id}/summary
func (h *RetroHandler) HandleSummary(w http.ResponseWriter, r *http.Request, id string) {
	sum, err := h.svc.Summary(id)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, sum)
}

// HandleAnalytics handles GET /v2/retros/analytics
func (h *RetroHandler) HandleAnalytics(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetAnalytics(getRetroWorkspaceID(r))
	if err != nil {
		writeRetroError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRetroJSON(w, http.StatusOK, a)
}

// HandleAddCard handles POST /v2/retros/{id}/cards
func (h *RetroHandler) HandleAddCard(w http.ResponseWriter, r *http.Request, retroID string) {
	var req model.AddRetroCardRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	c, err := h.svc.AddCard(retroID, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusCreated, c)
}

// HandleEditCard handles PUT/PATCH /v2/retros/cards/{id}
func (h *RetroHandler) HandleEditCard(w http.ResponseWriter, r *http.Request, cardID string) {
	var req model.EditRetroCardRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	c, err := h.svc.EditCard(cardID, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, c)
}

// HandleDeleteCard handles DELETE /v2/retros/cards/{id}?editor=
func (h *RetroHandler) HandleDeleteCard(w http.ResponseWriter, r *http.Request, cardID string) {
	if err := h.svc.DeleteCard(cardID, r.URL.Query().Get("editor")); err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": cardID})
}

// HandleGroupCard handles POST /v2/retros/cards/{id}/group with {"into": "card id"} (empty ungroups)
func (h *RetroHandler) HandleGroupCard(w http.ResponseWriter, r *http.Request, cardID string) {
	var req model.GroupRetroCardRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	c, err := h.svc.GroupCard(cardID, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, c)
}

// HandleVote handles POST /v2/retros/cards/{id}/votes with {"voter": "..."} and
// DELETE /v2/retros/cards/{id}/votes?voter= to take one vote back
func (h *RetroHandler) HandleVote(w http.ResponseWriter, r *http.Request, cardID string) {
	var (
		board *model.RetroBoard
		err   error
	)
	if r.Method == http.MethodDelete {
		board, err = h.svc.Unvote(cardID, r.URL.Query().Get("voter"))
	} else {
		var req model.RetroVoteRequest
		if !decodeRetroBody(w, r, &req) {
			return
		}
		board, err = h.svc.Vote(cardID, req.Voter)
	}
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, board)
}

// HandleCreateAction handles POST /v2/retros/{id}/actions
func (h *RetroHandler) HandleCreateAction(w http.ResponseWriter, r *http.Request, retroID string) {
	var req model.CreateRetroActionRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	a, err := h.svc.CreateAction(retroID, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusCreated, a)
}

// HandleListActions handles GET /v2/retros/actions?owner=&status=&retro_id= and GET /v2/retros/{id}/actions
func (h *RetroHandler) HandleListActions(w http.ResponseWriter, r *http.Request, retroID string) {
	q := r.URL.Query()
	filter := model.RetroActionFilter{Owner: q.Get("owner"), Status: q.Get("status"), RetroID: q.Get("retro_id")}
	if retroID != "" {
		filter.RetroID = retroID
	} else {
		filter.WorkspaceID = getRetroWorkspaceID(r)
	}
	items, err := h.svc.ListActions(filter)
	if err != nil {
		writeRetroError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeRetroJSON(w, http.StatusOK, map[string]any{"action_items": items, "total": len(items)})
}

// HandleUpdateAction handles PUT/PATCH /v2/retros/actions/{id}
func (h *RetroHandler) HandleUpdateAction(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateRetroActionRequest
	if !decodeRetroBody(w, r, &req) {
		return
	}
	a, err := h.svc.UpdateAction(id, req)
	if err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, a)
}

// HandleDeleteAction handles DELETE /v2/retros/actions/{id}
func (h *RetroHandler) HandleDeleteAction(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAction(id); err != nil {
		writeRetroServiceError(w, err)
		return
	}
	writeRetroJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

func retroMethodNotAllowed(w http.ResponseWriter) {
	writeRetroError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/retros/* requests. "analytics", "actions", and "cards" are reserved first
// segments; any other first segment is a retro id.
func (h *RetroHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/retros"), "/")
	parts := strings.Split(path, "/")
	m := r.Method

	switch {
	case path == "":
		switch m {
		case http.MethodPost:
			h.HandleCreateRetro(w, r)
		case http.MethodGet:
			h.HandleListRetros(w, r)
		default:
			retroMethodNotAllowed(w)
		}

	case path == "analytics":
		if m == http.MethodGet {
			h.HandleAnalytics(w, r)
			return
		}
		retroMethodNotAllowed(w)

	case path == "actions":
		if m == http.MethodGet {
			h.HandleListActions(w, r, "")
			return
		}
		retroMethodNotAllowed(w)

	case len(parts) == 2 && parts[0] == "actions":
		switch m {
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateAction(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteAction(w, r, parts[1])
		default:
			retroMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[0] == "cards":
		switch m {
		case http.MethodPut, http.MethodPatch:
			h.HandleEditCard(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteCard(w, r, parts[1])
		default:
			retroMethodNotAllowed(w)
		}

	case len(parts) == 3 && parts[0] == "cards" && parts[2] == "group":
		if m == http.MethodPost {
			h.HandleGroupCard(w, r, parts[1])
			return
		}
		retroMethodNotAllowed(w)

	case len(parts) == 3 && parts[0] == "cards" && parts[2] == "votes":
		if m == http.MethodPost || m == http.MethodDelete {
			h.HandleVote(w, r, parts[1])
			return
		}
		retroMethodNotAllowed(w)

	case parts[0] == "analytics" || parts[0] == "actions" || parts[0] == "cards":
		writeRetroError(w, http.StatusNotFound, "retro endpoint not found")

	case len(parts) == 1:
		switch m {
		case http.MethodGet:
			h.HandleGetRetro(w, r, parts[0])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateRetro(w, r, parts[0])
		case http.MethodDelete:
			h.HandleDeleteRetro(w, r, parts[0])
		default:
			retroMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[1] == "advance":
		if m == http.MethodPost {
			h.HandleAdvance(w, r, parts[0])
			return
		}
		retroMethodNotAllowed(w)

	case len(parts) == 2 && (parts[1] == "board" || parts[1] == "summary"):
		if m != http.MethodGet {
			retroMethodNotAllowed(w)
			return
		}
		if parts[1] == "board" {
			h.HandleBoard(w, r, parts[0])
		} else {
			h.HandleSummary(w, r, parts[0])
		}

	case len(parts) == 2 && parts[1] == "cards":
		if m == http.MethodPost {
			h.HandleAddCard(w, r, parts[0])
			return
		}
		retroMethodNotAllowed(w)

	case len(parts) == 2 && parts[1] == "actions":
		switch m {
		case http.MethodPost:
			h.HandleCreateAction(w, r, parts[0])
		case http.MethodGet:
			h.HandleListActions(w, r, parts[0])
		default:
			retroMethodNotAllowed(w)
		}

	default:
		writeRetroError(w, http.StatusNotFound, "retro endpoint not found")
	}
}
