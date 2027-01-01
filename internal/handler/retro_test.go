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

func newTestRetroHandler(t *testing.T) *RetroHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &RetroHandler{svc: service.NewRetroService(repository.NewRetroRepository(sqliteDB))}
}

func doRetroRequest(t *testing.T, h *RetroHandler, method, path, body string, out any) int {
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

func TestRetroHandler_FlowOverHTTP(t *testing.T) {
	h := newTestRetroHandler(t)

	var retro model.Retro
	if code := doRetroRequest(t, h, http.MethodPost, "/v2/retros",
		`{"name":"Sprint 9","facilitator":"fran","format":"four_ls","votes_per_user":2}`, &retro); code != http.StatusCreated {
		t.Fatalf("create = %d", code)
	}
	if len(retro.Columns) != 4 || retro.Columns[3] != "longed_for" {
		t.Fatalf("columns = %v", retro.Columns)
	}
	base := "/v2/retros/" + retro.ID

	var a, b model.RetroCard
	doRetroRequest(t, h, http.MethodPost, base+"/cards", `{"author":"ann","column":"liked","text":"Fast reviews"}`, &a)
	if code := doRetroRequest(t, h, http.MethodPost, base+"/cards", `{"author":"bob","column":"lacked","text":"Test data"}`, &b); code != http.StatusCreated {
		t.Fatalf("add card = %d", code)
	}
	if code := doRetroRequest(t, h, http.MethodPatch, "/v2/retros/cards/"+a.ID, `{"editor":"bob","text":"hijack"}`, nil); code != http.StatusForbidden {
		t.Fatalf("edit someone else's card = %d, want 403", code)
	}
	var blind model.RetroBoard
	doRetroRequest(t, h, http.MethodGet, base+"/board?viewer=ann", "", &blind)
	if c := blind.Columns[2].Cards[0]; !c.Hidden || c.Text != "" {
		t.Fatalf("bob's card seen by ann during collect = %+v", c)
	}

	if code := doRetroRequest(t, h, http.MethodPost, base+"/advance", `{"from":"collect"}`, nil); code != http.StatusOK {
		t.Fatalf("advance to group = %d", code)
	}
	if code := doRetroRequest(t, h, http.MethodPost, base+"/advance", `{"from":"collect"}`, nil); code != http.StatusConflict {
		t.Fatalf("repeated advance = %d, want 409", code)
	}
	if code := doRetroRequest(t, h, http.MethodPost, base+"/cards", `{"author":"cat","column":"liked","text":"late"}`, nil); code != http.StatusConflict {
		t.Fatalf("add card while grouping = %d, want 409", code)
	}
	doRetroRequest(t, h, http.MethodPost, base+"/advance", "", nil)

	var board model.RetroBoard
	if code := doRetroRequest(t, h, http.MethodPost, "/v2/retros/cards/"+b.ID+"/votes", `{"voter":"ann"}`, &board); code != http.StatusOK || board.VotesRemaining != 1 {
		t.Fatalf("vote = %d remaining %d", code, board.VotesRemaining)
	}
	doRetroRequest(t, h, http.MethodPost, "/v2/retros/cards/"+b.ID+"/votes", `{"voter":"ann"}`, nil)
	if code := doRetroRequest(t, h, http.MethodPost, "/v2/retros/cards/"+a.ID+"/votes", `{"voter":"ann"}`, nil); code != http.StatusConflict {
		t.Fatalf("over budget = %d, want 409", code)
	}
	if code := doRetroRequest(t, h, http.MethodDelete, "/v2/retros/cards/"+b.ID+"/votes?voter=ann", "", &board); code != http.StatusOK || board.VotesRemaining != 1 {
		t.Fatalf("unvote = %d remaining %d", code, board.VotesRemaining)
	}
	doRetroRequest(t, h, http.MethodPost, base+"/advance", `{"from":"vote"}`, nil)

	var action model.RetroActionItem
	if code := doRetroRequest(t, h, http.MethodPost, base+"/actions",
		`{"card_id":"`+b.ID+`","title":"Seed realistic test data","owner":"bob","due_date":"2099-01-31"}`, &action); code != http.StatusCreated {
		t.Fatalf("create action = %d", code)
	}
	var sum model.RetroSummary
	doRetroRequest(t, h, http.MethodGet, base+"/summary", "", &sum)
	if sum.TotalVotes != 1 || len(sum.TopTopics) != 1 || sum.TopTopics[0].CardID != b.ID || len(sum.ActionItems) != 1 {
		t.Fatalf("summary = %+v", sum)
	}

	doRetroRequest(t, h, http.MethodPost, base+"/advance", `{"from":"discuss"}`, nil)
	if code := doRetroRequest(t, h, http.MethodPatch, "/v2/retros/actions/"+action.ID, `{"status":"done"}`, &action); code != http.StatusOK || action.CompletedAt == nil {
		t.Fatalf("complete action after close = %d %+v", code, action)
	}
	var actions struct {
		Total int `json:"total"`
	}
	doRetroRequest(t, h, http.MethodGet, "/v2/retros/actions?owner=bob&status=done", "", &actions)
	if actions.Total != 1 {
		t.Fatalf("bob's done actions = %d", actions.Total)
	}
	var list struct {
		Total int `json:"total"`
	}
	doRetroRequest(t, h, http.MethodGet, "/v2/retros?phase=closed", "", &list)
	if list.Total != 1 {
		t.Fatalf("closed retros = %d", list.Total)
	}
	var an model.RetroAnalytics
	if code := doRetroRequest(t, h, http.MethodGet, "/v2/retros/analytics", "", &an); code != http.StatusOK || an.DoneActionItems != 1 || an.FormatBreakdown["four_ls"] != 1 {
		t.Fatalf("analytics = %d %+v", code, an)
	}
}

func TestRetroHandler_Routing(t *testing.T) {
	h := newTestRetroHandler(t)
	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v2/retros/retro_missing", "", http.StatusNotFound},
		{http.MethodGet, "/v2/retros/retro_missing/board", "", http.StatusNotFound},
		{http.MethodPost, "/v2/retros/retro_missing/advance", "", http.StatusNotFound},
		{http.MethodPost, "/v2/retros/cards/rcard_missing/group", `{"into":"x"}`, http.StatusNotFound},
		{http.MethodPatch, "/v2/retros/actions/ract_missing", `{"title":"x"}`, http.StatusNotFound},
		{http.MethodPost, "/v2/retros", `{"name":"x","facilitator":"f","format":"haiku"}`, http.StatusBadRequest},
		{http.MethodPost, "/v2/retros/retro_missing/advance", `{"from":"brainstorm"}`, http.StatusBadRequest},
		{http.MethodPut, "/v2/retros", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/retros/cards/x/votes", "", http.StatusMethodNotAllowed},
		{http.MethodPost, "/v2/retros/x/summary", "", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/retros/cards/x/y/z", "", http.StatusNotFound},
		{http.MethodGet, "/v2/retros/x/unknown", "", http.StatusNotFound},
	}
	for _, c := range cases {
		if code := doRetroRequest(t, h, c.method, c.path, c.body, nil); code != c.want {
			t.Errorf("%s %s = %d, want %d", c.method, c.path, code, c.want)
		}
	}
}
