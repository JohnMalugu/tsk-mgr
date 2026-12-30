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

// HabitHandler exposes HTTP endpoints for habits, daily check-ins, streaks, and the year in review
type HabitHandler struct {
	svc service.HabitService
}

// GlobalHabitHandler is the singleton handler instance
var GlobalHabitHandler *HabitHandler

// InitHabitHandler initializes the global HabitHandler singleton
func InitHabitHandler(svc service.HabitService) {
	GlobalHabitHandler = &HabitHandler{svc: svc}
}

func getHabitWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeHabitJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeHabitError(w http.ResponseWriter, status int, msg string) {
	writeHabitJSON(w, status, map[string]string{"error": msg})
}

// writeHabitServiceError maps service errors to HTTP status codes: changes to archived habits are 409,
// missing habits or check-ins 404, and anything else (bad days, counts, fields) 400.
func writeHabitServiceError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch {
	case errors.Is(err, model.ErrHabitArchived):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "not found"):
		status = http.StatusNotFound
	}
	writeHabitError(w, status, err.Error())
}

// HandleCreateHabit handles POST /v2/habits
func (h *HabitHandler) HandleCreateHabit(w http.ResponseWriter, r *http.Request) {
	var req model.CreateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHabitError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getHabitWorkspaceID(r)
	}
	habit, err := h.svc.CreateHabit(req)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusCreated, habit)
}

// HandleListHabits handles GET /v2/habits?owner=&include_archived=true
func (h *HabitHandler) HandleListHabits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	includeArchived, _ := strconv.ParseBool(q.Get("include_archived"))
	items, err := h.svc.ListHabits(model.HabitFilter{
		WorkspaceID:     getHabitWorkspaceID(r),
		Owner:           q.Get("owner"),
		IncludeArchived: includeArchived,
	})
	if err != nil {
		writeHabitError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeHabitJSON(w, http.StatusOK, map[string]any{"habits": items, "total": len(items)})
}

// HandleGetHabit handles GET /v2/habits/{id}
func (h *HabitHandler) HandleGetHabit(w http.ResponseWriter, r *http.Request, id string) {
	habit, err := h.svc.GetHabit(id)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, habit)
}

// HandleUpdateHabit handles PUT/PATCH /v2/habits/{id}
func (h *HabitHandler) HandleUpdateHabit(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateHabitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeHabitError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	habit, err := h.svc.UpdateHabit(id, req)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, habit)
}

// HandleDeleteHabit handles DELETE /v2/habits/{id}
func (h *HabitHandler) HandleDeleteHabit(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteHabit(id); err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCheckIn handles POST /v2/habits/{id}/check-ins; an empty body checks in once for today
func (h *HabitHandler) HandleCheckIn(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CheckInRequest
	if r.ContentLength != 0 {
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeHabitError(w, http.StatusBadRequest, "invalid JSON payload")
			return
		}
	}
	c, err := h.svc.CheckIn(id, req)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, c)
}

// HandleListCheckIns handles GET /v2/habits/{id}/check-ins?from=&to=
func (h *HabitHandler) HandleListCheckIns(w http.ResponseWriter, r *http.Request, id string) {
	q := r.URL.Query()
	items, err := h.svc.ListCheckIns(id, q.Get("from"), q.Get("to"))
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, map[string]any{"check_ins": items, "total": len(items)})
}

// HandleUndoCheckIn handles DELETE /v2/habits/{id}/check-ins/{day}
func (h *HabitHandler) HandleUndoCheckIn(w http.ResponseWriter, r *http.Request, id, day string) {
	if err := h.svc.UndoCheckIn(id, day); err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, map[string]string{"status": "deleted", "habit_id": id, "day": day})
}

// HandleStats handles GET /v2/habits/{id}/stats
func (h *HabitHandler) HandleStats(w http.ResponseWriter, r *http.Request, id string) {
	st, err := h.svc.GetStats(id)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, st)
}

// HandleToday handles GET /v2/habits/today?owner=
func (h *HabitHandler) HandleToday(w http.ResponseWriter, r *http.Request) {
	out, err := h.svc.Today(getHabitWorkspaceID(r), r.URL.Query().Get("owner"))
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, out)
}

// HandleYearInReview handles GET /v2/habits/year-in-review?owner=&year=
func (h *HabitHandler) HandleYearInReview(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	year := 0
	if v := q.Get("year"); v != "" {
		y, err := strconv.Atoi(v)
		if err != nil {
			writeHabitError(w, http.StatusBadRequest, "year must be a number")
			return
		}
		year = y
	}
	out, err := h.svc.YearInReview(getHabitWorkspaceID(r), q.Get("owner"), year)
	if err != nil {
		writeHabitServiceError(w, err)
		return
	}
	writeHabitJSON(w, http.StatusOK, out)
}

func habitMethodNotAllowed(w http.ResponseWriter) {
	writeHabitError(w, http.StatusMethodNotAllowed, "method not allowed")
}

// ServeHTTP dispatches /v2/habits/* requests. "today" and "year-in-review" are reserved first segments;
// any other first segment is a habit id.
func (h *HabitHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(strings.TrimPrefix(r.URL.Path, "/v2/habits"), "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateHabit(w, r)
		case http.MethodGet:
			h.HandleListHabits(w, r)
		default:
			habitMethodNotAllowed(w)
		}

	case path == "today" || path == "year-in-review":
		if r.Method != http.MethodGet {
			habitMethodNotAllowed(w)
			return
		}
		if path == "today" {
			h.HandleToday(w, r)
		} else {
			h.HandleYearInReview(w, r)
		}

	case parts[0] == "today" || parts[0] == "year-in-review":
		writeHabitError(w, http.StatusNotFound, "habit endpoint not found")

	case len(parts) == 1:
		switch r.Method {
		case http.MethodGet:
			h.HandleGetHabit(w, r, parts[0])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateHabit(w, r, parts[0])
		case http.MethodDelete:
			h.HandleDeleteHabit(w, r, parts[0])
		default:
			habitMethodNotAllowed(w)
		}

	case len(parts) == 2 && parts[1] == "check-ins":
		switch r.Method {
		case http.MethodPost:
			h.HandleCheckIn(w, r, parts[0])
		case http.MethodGet:
			h.HandleListCheckIns(w, r, parts[0])
		default:
			habitMethodNotAllowed(w)
		}

	case len(parts) == 3 && parts[1] == "check-ins":
		if r.Method == http.MethodDelete {
			h.HandleUndoCheckIn(w, r, parts[0], parts[2])
			return
		}
		habitMethodNotAllowed(w)

	case len(parts) == 2 && parts[1] == "stats":
		if r.Method == http.MethodGet {
			h.HandleStats(w, r, parts[0])
			return
		}
		habitMethodNotAllowed(w)

	default:
		writeHabitError(w, http.StatusNotFound, "habit endpoint not found")
	}
}
