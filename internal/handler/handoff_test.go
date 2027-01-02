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

func newTestHandoffHandler(t *testing.T) *HandoffHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &HandoffHandler{svc: service.NewHandoffService(repository.NewHandoffRepository(sqliteDB))}
}

func doHandoffRequest(t *testing.T, h *HandoffHandler, method, path, body string, out any) int {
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

func TestHandoffHandler_FlowOverHTTP(t *testing.T) {
	h := newTestHandoffHandler(t)

	if code := doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs", `{"task_id":"t1","from_user":"ann","to_user":"ann"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("self handoff = %d, want 400", code)
	}
	var ho model.Handoff
	if code := doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs",
		`{"task_id":"t1","from_user":"ann","to_user":"bob","reason":"vacation","checklist":["Write notes"]}`, &ho); code != http.StatusCreated {
		t.Fatalf("create = %d", code)
	}
	if code := doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs", `{"task_id":"t1","from_user":"ann","to_user":"cat"}`, nil); code != http.StatusConflict {
		t.Fatalf("second open handoff = %d, want 409", code)
	}
	base := "/v2/handoffs/" + ho.ID

	if code := doHandoffRequest(t, h, http.MethodPatch, base, `{"actor":"bob","context_note":"x"}`, nil); code != http.StatusForbidden {
		t.Fatalf("receiver editing = %d, want 403", code)
	}
	if code := doHandoffRequest(t, h, http.MethodPost, base+"/send", `{"actor":"ann"}`, nil); code != http.StatusConflict {
		t.Fatalf("send with open checklist = %d, want 409", code)
	}
	if code := doHandoffRequest(t, h, http.MethodPatch, "/v2/handoffs/items/"+ho.Checklist[0].ID, `{"actor":"ann","done":true}`, nil); code != http.StatusOK {
		t.Fatalf("tick item = %d", code)
	}
	var sent model.Handoff
	if code := doHandoffRequest(t, h, http.MethodPost, base+"/send", `{"actor":"ann","note":"All yours"}`, &sent); code != http.StatusOK || sent.Status != model.HandoffPending {
		t.Fatalf("send = %d, %s", code, sent.Status)
	}

	var inbox struct {
		Handoffs []model.Handoff `json:"handoffs"`
		Total    int             `json:"total"`
	}
	if code := doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs/inbox?user=bob", "", &inbox); code != http.StatusOK || inbox.Total != 1 {
		t.Fatalf("inbox = %d, %+v", code, inbox)
	}
	if code := doHandoffRequest(t, h, http.MethodPost, base+"/decline", `{"actor":"bob"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("decline without note = %d, want 400", code)
	}
	var acc model.Handoff
	if code := doHandoffRequest(t, h, http.MethodPost, base+"/accept", `{"actor":"bob"}`, &acc); code != http.StatusOK || acc.Status != model.HandoffAccepted {
		t.Fatalf("accept = %d, %s", code, acc.Status)
	}
	if code := doHandoffRequest(t, h, http.MethodPost, base+"/cancel", `{"actor":"ann"}`, nil); code != http.StatusConflict {
		t.Fatalf("cancel after accept = %d, want 409", code)
	}

	var list struct {
		Total int `json:"total"`
	}
	doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs?status=accepted&to_user=bob", "", &list)
	if list.Total != 1 {
		t.Fatalf("filtered list total = %d", list.Total)
	}
	var a model.HandoffAnalytics
	if code := doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs/analytics", "", &a); code != http.StatusOK || a.AcceptanceRate != 1 {
		t.Fatalf("analytics = %d, %+v", code, a)
	}
	var swept map[string]int
	if code := doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs/expire", "", &swept); code != http.StatusOK || swept["expired"] != 0 {
		t.Fatalf("expire = %d, %v", code, swept)
	}
}

func TestHandoffHandler_Routing(t *testing.T) {
	h := newTestHandoffHandler(t)

	if code := doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs/missing", "", nil); code != http.StatusNotFound {
		t.Fatalf("missing handoff = %d, want 404", code)
	}
	if code := doHandoffRequest(t, h, http.MethodDelete, "/v2/handoffs/inbox", "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("DELETE inbox = %d, want 405", code)
	}
	if code := doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs/items/x/y", "", nil); code != http.StatusNotFound {
		t.Fatalf("deep items path = %d, want 404", code)
	}
	if code := doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs/abc/teleport", "{}", nil); code != http.StatusNotFound {
		t.Fatalf("unknown action = %d, want 404", code)
	}

	var d model.Handoff
	doHandoffRequest(t, h, http.MethodPost, "/v2/handoffs", `{"task_id":"t2","from_user":"ann","to_user":"bob"}`, &d)
	if code := doHandoffRequest(t, h, http.MethodDelete, "/v2/handoffs/"+d.ID+"?actor=bob", "", nil); code != http.StatusForbidden {
		t.Fatalf("receiver deleting = %d, want 403", code)
	}
	if code := doHandoffRequest(t, h, http.MethodDelete, "/v2/handoffs/"+d.ID+"?actor=ann", "", nil); code != http.StatusOK {
		t.Fatalf("delete draft = %d", code)
	}
	if code := doHandoffRequest(t, h, http.MethodGet, "/v2/handoffs/"+d.ID, "", nil); code != http.StatusNotFound {
		t.Fatalf("deleted draft = %d, want 404", code)
	}
}
