package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

func newTestFocusHandler(t *testing.T) *FocusHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &FocusHandler{svc: service.NewFocusService(repository.NewFocusRepository(sqliteDB))}
}

func doFocusRequest(t *testing.T, h *FocusHandler, method, path, body string, out any) int {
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

func TestFocusHandler_FlowOverHTTP(t *testing.T) {
	h := newTestFocusHandler(t)

	var settings model.FocusSettings
	if code := doFocusRequest(t, h, http.MethodPatch, "/v2/focus/settings?user=john", `{"focus_minutes":50,"short_break_minutes":10}`, &settings); code != http.StatusOK {
		t.Fatalf("update settings = %d", code)
	}
	if settings.FocusMinutes != 50 || settings.LongBreakMinutes != 15 {
		t.Fatalf("settings = %+v", settings)
	}
	if code := doFocusRequest(t, h, http.MethodPut, "/v2/focus/settings?user=john", `{"long_break_every":0}`, nil); code != http.StatusBadRequest {
		t.Fatalf("invalid settings = %d, want 400", code)
	}

	var sug model.FocusSuggestion
	doFocusRequest(t, h, http.MethodGet, "/v2/focus/next?user=john", "", &sug)
	if sug.Kind != model.FocusKindFocus || sug.PlannedMinutes != 50 {
		t.Fatalf("next = %+v", sug)
	}

	var f model.FocusSession
	if code := doFocusRequest(t, h, http.MethodPost, "/v2/focus/sessions", `{"user":"john","task_id":"task_7"}`, &f); code != http.StatusCreated {
		t.Fatalf("start = %d", code)
	}
	if f.PlannedMinutes != 50 || f.Status != model.FocusStatusRunning || f.TaskID != "task_7" {
		t.Fatalf("session = %+v", f)
	}
	if code := doFocusRequest(t, h, http.MethodPost, "/v2/focus/sessions", `{"user":"john","kind":"focus"}`, nil); code != http.StatusConflict {
		t.Fatalf("second start = %d, want 409", code)
	}

	base := "/v2/focus/sessions/" + f.ID
	var active model.FocusSession
	if code := doFocusRequest(t, h, http.MethodGet, "/v2/focus/sessions/active?user=john", "", &active); code != http.StatusOK || active.ID != f.ID {
		t.Fatalf("active = %d %+v", code, active)
	}
	if code := doFocusRequest(t, h, http.MethodPost, base+"/interruptions", `{"source":"external","reason":"door bell"}`, nil); code != http.StatusCreated {
		t.Fatalf("interrupt = %d", code)
	}
	if code := doFocusRequest(t, h, http.MethodPost, base+"/pause", "", nil); code != http.StatusOK {
		t.Fatalf("pause = %d", code)
	}
	if code := doFocusRequest(t, h, http.MethodPost, base+"/pause", "", nil); code != http.StatusConflict {
		t.Fatalf("double pause = %d, want 409", code)
	}
	if code := doFocusRequest(t, h, http.MethodPost, base+"/resume", "", nil); code != http.StatusOK {
		t.Fatalf("resume = %d", code)
	}
	var done model.FocusSession
	if code := doFocusRequest(t, h, http.MethodPost, base+"/complete", `{"note":"shipped"}`, &done); code != http.StatusOK {
		t.Fatalf("complete = %d", code)
	}
	if done.Status != model.FocusStatusCompleted || done.Interruptions != 1 || done.Note != "shipped" || done.EndedAt == nil {
		t.Fatalf("completed = %+v", done)
	}
	if code := doFocusRequest(t, h, http.MethodPost, base+"/abandon", "", nil); code != http.StatusConflict {
		t.Fatalf("abandon after complete = %d, want 409", code)
	}
	if code := doFocusRequest(t, h, http.MethodGet, "/v2/focus/sessions/active?user=john", "", nil); code != http.StatusNotFound {
		t.Fatalf("no active session = %d, want 404", code)
	}

	var ints struct {
		Total int `json:"total"`
	}
	doFocusRequest(t, h, http.MethodGet, base+"/interruptions", "", &ints)
	if ints.Total != 1 {
		t.Fatalf("interruptions = %d", ints.Total)
	}
	doFocusRequest(t, h, http.MethodGet, "/v2/focus/next?user=john", "", &sug)
	if sug.Kind != model.FocusKindShortBreak || sug.PlannedMinutes != 10 {
		t.Fatalf("next after focus = %+v", sug)
	}

	var list struct {
		Sessions []model.FocusSession `json:"sessions"`
		Total    int                  `json:"total"`
	}
	doFocusRequest(t, h, http.MethodGet, "/v2/focus/sessions?user=john&task_id=task_7&status=completed", "", &list)
	if list.Total != 1 || list.Sessions[0].ID != f.ID {
		t.Fatalf("list = %+v", list)
	}
	var st model.FocusStats
	if code := doFocusRequest(t, h, http.MethodGet, "/v2/focus/stats?user=john", "", &st); code != http.StatusOK {
		t.Fatalf("stats = %d", code)
	}
	if st.CompletedFocus != 1 || st.Interruptions != 1 || st.ExternalInterruptions != 1 || len(st.Days) != 7 {
		t.Fatalf("stats = %+v", st)
	}
}

func TestFocusHandler_Routing(t *testing.T) {
	h := newTestFocusHandler(t)
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v2/focus/sessions/foc_missing", "", http.StatusNotFound},
		{http.MethodPost, "/v2/focus/sessions/foc_missing/pause", "", http.StatusNotFound},
		{http.MethodPost, "/v2/focus/sessions/foc_missing/teleport", "", http.StatusNotFound},
		{http.MethodGet, "/v2/focus/sessions/foc_missing/interruptions", "", http.StatusNotFound},
		{http.MethodGet, "/v2/focus/settings", "", http.StatusBadRequest},
		{http.MethodGet, "/v2/focus/stats?user=john&from=yesterday", "", http.StatusBadRequest},
		{http.MethodGet, "/v2/focus/sessions?from=31-12-2026", "", http.StatusBadRequest},
		{http.MethodPost, "/v2/focus/sessions", `{"user":"john","kind":"nap"}`, http.StatusBadRequest},
		{http.MethodDelete, "/v2/focus/sessions", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/v2/focus/next", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/focus/sessions/x/pause", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/focus", "", http.StatusNotFound},
		{http.MethodGet, "/v2/focus/sessions/active/pause", "", http.StatusNotFound},
	}
	for _, c := range cases {
		if code := doFocusRequest(t, h, c.method, c.path, c.body, nil); code != c.want {
			t.Errorf("%s %s = %d, want %d", c.method, c.path, code, c.want)
		}
	}
}
