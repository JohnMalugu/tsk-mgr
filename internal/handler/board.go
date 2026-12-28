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

// BoardHandler exposes HTTP endpoints for Kanban boards, WIP-limited columns, swimlanes, cards, and flow metrics
type BoardHandler struct {
	svc service.BoardService
}

// GlobalBoardHandler is the singleton handler instance
var GlobalBoardHandler *BoardHandler

// InitBoardHandler initializes the global BoardHandler singleton
func InitBoardHandler(svc service.BoardService) {
	GlobalBoardHandler = &BoardHandler{svc: svc}
}

func getBoardWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeBoardJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeBoardError(w http.ResponseWriter, status int, msg string) {
	writeBoardJSON(w, status, map[string]string{"error": msg})
}

// writeBoardServiceError maps service errors to HTTP status codes:
// WIP limit breaches and archived boards are 409, missing resources 404, everything else 400.
func writeBoardServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrWIPLimitExceeded), errors.Is(err, model.ErrBoardArchived):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeBoardError(w, status, err.Error())
}

func parseBoardPagination(r *http.Request, defaultLimit int) (int, int) {
	limit := defaultLimit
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

// HandleCreateBoard handles POST /v2/boards
func (h *BoardHandler) HandleCreateBoard(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBoardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getBoardWorkspaceID(r)
	}
	b, err := h.svc.CreateBoard(req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusCreated, b)
}

// HandleListBoards handles GET /v2/boards
func (h *BoardHandler) HandleListBoards(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseBoardPagination(r, 50)
	q := r.URL.Query()
	filter := model.BoardFilter{
		WorkspaceID:     getBoardWorkspaceID(r),
		ProjectID:       q.Get("project_id"),
		Type:            q.Get("type"),
		Search:          q.Get("search"),
		IncludeArchived: q.Get("include_archived") == "true",
		Limit:           limit,
		Offset:          offset,
	}
	items, total, err := h.svc.ListBoards(filter)
	if err != nil {
		writeBoardError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]any{
		"boards": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetBoard handles GET /v2/boards/{id}
func (h *BoardHandler) HandleGetBoard(w http.ResponseWriter, r *http.Request, id string) {
	b, err := h.svc.GetBoard(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, b)
}

// HandleUpdateBoard handles PUT/PATCH /v2/boards/{id}
func (h *BoardHandler) HandleUpdateBoard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBoardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	b, err := h.svc.UpdateBoard(id, req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, b)
}

// HandleDeleteBoard handles DELETE /v2/boards/{id}
func (h *BoardHandler) HandleDeleteBoard(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteBoard(id); err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddColumn handles POST /v2/boards/{id}/columns
func (h *BoardHandler) HandleAddColumn(w http.ResponseWriter, r *http.Request, boardID string) {
	var req model.CreateBoardColumnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	req.BoardID = boardID
	col, err := h.svc.AddColumn(req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusCreated, col)
}

// HandleListColumns handles GET /v2/boards/{id}/columns
func (h *BoardHandler) HandleListColumns(w http.ResponseWriter, r *http.Request, boardID string) {
	items, err := h.svc.ListColumns(boardID)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]any{"columns": items, "total": len(items)})
}

// HandleUpdateColumn handles PUT/PATCH /v2/boards/columns/{id}
func (h *BoardHandler) HandleUpdateColumn(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBoardColumnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	col, err := h.svc.UpdateColumn(id, req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, col)
}

// HandleDeleteColumn handles DELETE /v2/boards/columns/{id}
func (h *BoardHandler) HandleDeleteColumn(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteColumn(id); err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddSwimlane handles POST /v2/boards/{id}/swimlanes
func (h *BoardHandler) HandleAddSwimlane(w http.ResponseWriter, r *http.Request, boardID string) {
	var req model.CreateBoardSwimlaneRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	req.BoardID = boardID
	lane, err := h.svc.AddSwimlane(req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusCreated, lane)
}

// HandleListSwimlanes handles GET /v2/boards/{id}/swimlanes
func (h *BoardHandler) HandleListSwimlanes(w http.ResponseWriter, r *http.Request, boardID string) {
	items, err := h.svc.ListSwimlanes(boardID)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]any{"swimlanes": items, "total": len(items)})
}

// HandleDeleteSwimlane handles DELETE /v2/boards/swimlanes/{id}
func (h *BoardHandler) HandleDeleteSwimlane(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSwimlane(id); err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateCard handles POST /v2/boards/{id}/cards
func (h *BoardHandler) HandleCreateCard(w http.ResponseWriter, r *http.Request, boardID string) {
	var req model.CreateBoardCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	req.BoardID = boardID
	c, err := h.svc.CreateCard(req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusCreated, c)
}

// HandleListCards handles GET /v2/boards/{id}/cards
func (h *BoardHandler) HandleListCards(w http.ResponseWriter, r *http.Request, boardID string) {
	limit, offset := parseBoardPagination(r, 500)
	q := r.URL.Query()
	filter := model.BoardCardFilter{
		BoardID:    boardID,
		ColumnID:   q.Get("column_id"),
		SwimlaneID: q.Get("swimlane_id"),
		Assignee:   q.Get("assignee"),
		Limit:      limit,
		Offset:     offset,
	}
	if b := q.Get("blocked"); b == "true" || b == "false" {
		blocked := b == "true"
		filter.Blocked = &blocked
	}
	items, total, err := h.svc.ListCards(filter)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]any{
		"cards":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetCard handles GET /v2/boards/cards/{id}
func (h *BoardHandler) HandleGetCard(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.GetCard(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, c)
}

// HandleUpdateCard handles PUT/PATCH /v2/boards/cards/{id}
func (h *BoardHandler) HandleUpdateCard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateBoardCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	c, err := h.svc.UpdateCard(id, req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, c)
}

// HandleDeleteCard handles DELETE /v2/boards/cards/{id}
func (h *BoardHandler) HandleDeleteCard(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteCard(id); err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleMoveCard handles POST /v2/boards/cards/{id}/move
func (h *BoardHandler) HandleMoveCard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.MoveBoardCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	c, err := h.svc.MoveCard(id, req)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, c)
}

// HandleBlockCard handles POST /v2/boards/cards/{id}/block
func (h *BoardHandler) HandleBlockCard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.BlockBoardCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeBoardError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	c, err := h.svc.BlockCard(id, req.Reason)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, c)
}

// HandleUnblockCard handles POST /v2/boards/cards/{id}/unblock
func (h *BoardHandler) HandleUnblockCard(w http.ResponseWriter, r *http.Request, id string) {
	c, err := h.svc.UnblockCard(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, c)
}

// HandleListCardTransitions handles GET /v2/boards/cards/{id}/transitions
func (h *BoardHandler) HandleListCardTransitions(w http.ResponseWriter, r *http.Request, id string) {
	items, err := h.svc.ListCardTransitions(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, map[string]any{"transitions": items, "total": len(items)})
}

// HandleGetBoardView handles GET /v2/boards/{id}/view
func (h *BoardHandler) HandleGetBoardView(w http.ResponseWriter, r *http.Request, id string) {
	v, err := h.svc.GetBoardView(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, v)
}

// HandleGetAnalytics handles GET /v2/boards/{id}/analytics
func (h *BoardHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request, id string) {
	a, err := h.svc.GetAnalytics(id)
	if err != nil {
		writeBoardServiceError(w, err)
		return
	}
	writeBoardJSON(w, http.StatusOK, a)
}

func boardMethodNotAllowed(w http.ResponseWriter) {
	writeBoardError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/boards/* requests. Column, swimlane, and card routes use the reserved
// first segments "columns", "swimlanes", and "cards"; any other first segment is a board id.
func (h *BoardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/boards"), "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateBoard(w, r)
		case http.MethodGet:
			h.HandleListBoards(w, r)
		default:
			boardMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[0] == "columns":
		switch r.Method {
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateColumn(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteColumn(w, r, parts[1])
		default:
			boardMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[0] == "swimlanes":
		if r.Method == http.MethodDelete {
			h.HandleDeleteSwimlane(w, r, parts[1])
			return
		}
		boardMethodNotAllowed(w)

	case len(parts) == 2 && parts[0] == "cards":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetCard(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateCard(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteCard(w, r, parts[1])
		default:
			boardMethodNotAllowed(w)
		}

	case len(parts) == 3 && parts[0] == "cards":
		id := parts[1]
		switch {
		case parts[2] == "move" && r.Method == http.MethodPost:
			h.HandleMoveCard(w, r, id)
		case parts[2] == "block" && r.Method == http.MethodPost:
			h.HandleBlockCard(w, r, id)
		case parts[2] == "unblock" && r.Method == http.MethodPost:
			h.HandleUnblockCard(w, r, id)
		case parts[2] == "transitions" && r.Method == http.MethodGet:
			h.HandleListCardTransitions(w, r, id)
		case parts[2] == "move" || parts[2] == "block" || parts[2] == "unblock" || parts[2] == "transitions":
			boardMethodNotAllowed(w)
		default:
			writeBoardError(w, http.StatusNotFound, "board endpoint not found")
		}

	case parts[0] == "columns" || parts[0] == "swimlanes" || parts[0] == "cards":
		writeBoardError(w, http.StatusNotFound, "board endpoint not found")

	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			h.HandleGetBoard(w, r, parts[0])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateBoard(w, r, parts[0])
		case http.MethodDelete:
			h.HandleDeleteBoard(w, r, parts[0])
		default:
			boardMethodNotAllowed(w)
		}

	case len(parts) == 2:
		id := parts[0]
		switch parts[1] {
		case "columns":
			switch r.Method {
			case http.MethodPost:
				h.HandleAddColumn(w, r, id)
			case http.MethodGet:
				h.HandleListColumns(w, r, id)
			default:
				boardMethodNotAllowed(w)
			}
		case "swimlanes":
			switch r.Method {
			case http.MethodPost:
				h.HandleAddSwimlane(w, r, id)
			case http.MethodGet:
				h.HandleListSwimlanes(w, r, id)
			default:
				boardMethodNotAllowed(w)
			}
		case "cards":
			switch r.Method {
			case http.MethodPost:
				h.HandleCreateCard(w, r, id)
			case http.MethodGet:
				h.HandleListCards(w, r, id)
			default:
				boardMethodNotAllowed(w)
			}
		case "view":
			if r.Method == http.MethodGet {
				h.HandleGetBoardView(w, r, id)
				return
			}
			boardMethodNotAllowed(w)
		case "analytics":
			if r.Method == http.MethodGet {
				h.HandleGetAnalytics(w, r, id)
				return
			}
			boardMethodNotAllowed(w)
		default:
			writeBoardError(w, http.StatusNotFound, "board endpoint not found")
		}

	default:
		writeBoardError(w, http.StatusNotFound, "board endpoint not found")
	}
}
