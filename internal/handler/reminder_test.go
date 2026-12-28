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

func newTestReminderHandler(t *testing.T) *ReminderHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &ReminderHandler{svc: service.NewReminderService(repository.NewReminderRepository(sqliteDB))}
}

func doReminderRequest(t *testing.T, h *ReminderHandler, method, path, body string, out any) int {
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

func TestReminderHandler_FlowOverHTTP(t *testing.T) {
	h := newTestReminderHandler(t)
	past := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)

	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders/watchers?workspace_id=ws_h",
		`{"task_id":"task-1","user_id":"chen"}`, nil); code != http.StatusCreated {
		t.Fatalf("add watcher: status %d", code)
	}
	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders/watchers?workspace_id=ws_h",
		`{"task_id":"task-1","user_id":"chen"}`, nil); code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate watcher, got %d", code)
	}

	var rem model.TaskReminder
	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders?workspace_id=ws_h",
		`{"task_id":"task-1","recipient":"amina","remind_at":"`+past+`","notify_watchers":true}`, &rem); code != http.StatusCreated || rem.WorkspaceID != "ws_h" {
		t.Fatalf("create reminder: status %d rem %+v", code, rem)
	}
	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders",
		`{"task_id":"task-1","recipient":"amina","remind_at":"tomorrow"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-RFC3339 remind_at, got %d", code)
	}

	var list struct {
		Total int `json:"total"`
	}
	if code := doReminderRequest(t, h, http.MethodGet, "/v2/reminders?workspace_id=ws_h&recipient=amina", "", &list); code != http.StatusOK || list.Total != 1 {
		t.Fatalf("list reminders: status %d list %+v", code, list)
	}

	var dispatched struct {
		Total      int                      `json:"total"`
		Dispatched []model.ReminderDispatch `json:"dispatched"`
	}
	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders/dispatch", "", &dispatched); code != http.StatusOK ||
		dispatched.Total != 1 || len(dispatched.Dispatched[0].Recipients) != 2 {
		t.Fatalf("dispatch: status %d result %+v", code, dispatched)
	}

	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders/"+rem.ID+"/snooze", `{"minutes":30}`, nil); code != http.StatusConflict {
		t.Fatalf("expected 409 snoozing a sent reminder, got %d", code)
	}

	var analytics model.ReminderAnalytics
	if code := doReminderRequest(t, h, http.MethodGet, "/v2/reminders/analytics?workspace_id=ws_h", "", &analytics); code != http.StatusOK ||
		analytics.SentReminders != 1 || analytics.TotalWatchers != 1 {
		t.Fatalf("analytics: status %d analytics %+v", code, analytics)
	}

	// Routing edges
	if code := doReminderRequest(t, h, http.MethodGet, "/v2/reminders/rem_missing", "", nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing reminder, got %d", code)
	}
	if code := doReminderRequest(t, h, http.MethodGet, "/v2/reminders/dispatch", "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET dispatch, got %d", code)
	}
	if code := doReminderRequest(t, h, http.MethodGet, "/v2/reminders/"+rem.ID+"/snooze", "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET snooze, got %d", code)
	}
	if code := doReminderRequest(t, h, http.MethodPost, "/v2/reminders/"+rem.ID+"/nope", "", nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown action, got %d", code)
	}
	if code := doReminderRequest(t, h, http.MethodDelete, "/v2/reminders/"+rem.ID, "", nil); code != http.StatusOK {
		t.Fatalf("delete reminder: status %d", code)
	}
}
