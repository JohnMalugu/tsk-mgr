package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

func newTestHabitHandler(t *testing.T) *HabitHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &HabitHandler{svc: service.NewHabitService(repository.NewHabitRepository(sqliteDB))}
}

func doHabitRequest(t *testing.T, h *HabitHandler, method, path, body string, out any) int {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			t.Fatalf("%s %s: decode response %q: %v", method, path, rec.Body.String(), err)
		}
	}
	return rec.Code
}

func TestHabitHandler_FlowOverHTTP(t *testing.T) {
	h := newTestHabitHandler(t)

	var habit model.Habit
	if code := doHabitRequest(t, h, http.MethodPost, "/v2/habits", `{"owner":"john","name":"Commit code","color":"#2da44e"}`, &habit); code != http.StatusCreated {
		t.Fatalf("create = %d", code)
	}
	base := "/v2/habits/" + habit.ID
	today := time.Now().UTC().Format(model.HabitDayLayout)
	yesterday := time.Now().UTC().AddDate(0, 0, -1).Format(model.HabitDayLayout)

	var c model.HabitCheckIn
	if code := doHabitRequest(t, h, http.MethodPost, base+"/check-ins", "", &c); code != http.StatusOK || c.Day != today || c.Count != 1 {
		t.Fatalf("check in today = %d %+v", code, c)
	}
	if code := doHabitRequest(t, h, http.MethodPost, base+"/check-ins", `{"day":"`+yesterday+`","count":7}`, nil); code != http.StatusOK {
		t.Fatalf("back-fill = %d", code)
	}
	if code := doHabitRequest(t, h, http.MethodPost, base+"/check-ins", `{"day":"2999-01-01"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("future day = %d, want 400", code)
	}

	var st model.HabitStats
	doHabitRequest(t, h, http.MethodGet, base+"/stats", "", &st)
	if st.CurrentStreak != 2 || !st.DoneToday || st.TotalCount != 8 {
		t.Fatalf("stats = %+v", st)
	}

	var list struct {
		CheckIns []model.HabitCheckIn `json:"check_ins"`
		Total    int                  `json:"total"`
	}
	doHabitRequest(t, h, http.MethodGet, base+"/check-ins?from="+yesterday+"&to="+today, "", &list)
	if list.Total != 2 || list.CheckIns[0].Day != yesterday {
		t.Fatalf("check-ins = %+v", list)
	}
	if code := doHabitRequest(t, h, http.MethodDelete, base+"/check-ins/"+yesterday, "", nil); code != http.StatusOK {
		t.Fatalf("undo = %d", code)
	}

	var dash model.HabitToday
	if code := doHabitRequest(t, h, http.MethodGet, "/v2/habits/today?owner=john", "", &dash); code != http.StatusOK || dash.Done != 1 || dash.Total != 1 {
		t.Fatalf("today = %d %+v", code, dash)
	}
	var review model.HabitYearInReview
	if code := doHabitRequest(t, h, http.MethodGet, "/v2/habits/year-in-review?owner=john", "", &review); code != http.StatusOK {
		t.Fatalf("year in review = %d", code)
	}
	if review.Year != time.Now().UTC().Year() || review.ActiveDays != 1 || review.TopHabit != "Commit code" || len(review.Heatmap) != review.DaysInYear {
		t.Fatalf("review = year %d active %d top %q heatmap %d", review.Year, review.ActiveDays, review.TopHabit, len(review.Heatmap))
	}

	if code := doHabitRequest(t, h, http.MethodPatch, base, `{"archived":true}`, nil); code != http.StatusOK {
		t.Fatalf("archive = %d", code)
	}
	if code := doHabitRequest(t, h, http.MethodPost, base+"/check-ins", "", nil); code != http.StatusConflict {
		t.Fatalf("check in archived = %d, want 409", code)
	}
	var habits struct {
		Total int `json:"total"`
	}
	doHabitRequest(t, h, http.MethodGet, "/v2/habits?owner=john", "", &habits)
	if habits.Total != 0 {
		t.Fatalf("archived habits are hidden by default, got %d", habits.Total)
	}
	doHabitRequest(t, h, http.MethodGet, "/v2/habits?owner=john&include_archived=true", "", &habits)
	if habits.Total != 1 {
		t.Fatalf("include_archived = %d", habits.Total)
	}
	if code := doHabitRequest(t, h, http.MethodDelete, base, "", nil); code != http.StatusOK {
		t.Fatalf("delete = %d", code)
	}
}

func TestHabitHandler_Routing(t *testing.T) {
	h := newTestHabitHandler(t)
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v2/habits/hab_missing", "", http.StatusNotFound},
		{http.MethodGet, "/v2/habits/hab_missing/stats", "", http.StatusNotFound},
		{http.MethodPost, "/v2/habits/hab_missing/check-ins", "", http.StatusNotFound},
		{http.MethodGet, "/v2/habits/today", "", http.StatusBadRequest},
		{http.MethodGet, "/v2/habits/year-in-review?owner=john&year=abc", "", http.StatusBadRequest},
		{http.MethodPost, "/v2/habits/today", "", http.StatusMethodNotAllowed},
		{http.MethodPut, "/v2/habits", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/habits/x/check-ins/2026-01-01", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/habits/today/extra", "", http.StatusNotFound},
		{http.MethodGet, "/v2/habits/a/b/c/d", "", http.StatusNotFound},
		{http.MethodPost, "/v2/habits", `{"owner":"j","name":"x","cadence":"hourly"}`, http.StatusBadRequest},
	}
	for _, c := range cases {
		if code := doHabitRequest(t, h, c.method, c.path, c.body, nil); code != c.want {
			t.Errorf("%s %s = %d, want %d", c.method, c.path, code, c.want)
		}
	}
}
