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

func newTestBoardHandler(t *testing.T) *BoardHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &BoardHandler{svc: service.NewBoardService(repository.NewBoardRepository(sqliteDB))}
}

func doBoardRequest(t *testing.T, h *BoardHandler, method, path, body string, out any) int {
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

func TestBoardHandler_KanbanFlowOverHTTP(t *testing.T) {
	h := newTestBoardHandler(t)

	var board model.Board
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards?workspace_id=ws_http",
		`{"name":"HTTP Board","with_default_columns":true}`, &board); code != http.StatusCreated || board.WorkspaceID != "ws_http" {
		t.Fatalf("create board: status %d board %+v", code, board)
	}

	var cols struct {
		Columns []model.BoardColumn `json:"columns"`
	}
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/"+board.ID+"/columns", "", &cols); code != http.StatusOK || len(cols.Columns) != 5 {
		t.Fatalf("list columns: status %d cols %+v", code, cols)
	}
	review := cols.Columns[3]

	var limited model.BoardColumn
	if code := doBoardRequest(t, h, http.MethodPatch, "/v2/boards/columns/"+review.ID, `{"wip_limit":1}`, &limited); code != http.StatusOK || limited.WIPLimit != 1 {
		t.Fatalf("update column: status %d col %+v", code, limited)
	}

	var c1, c2 model.BoardCard
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/"+board.ID+"/cards", `{"title":"Write spec","priority":"high"}`, &c1); code != http.StatusCreated {
		t.Fatalf("create card: status %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/"+board.ID+"/cards", `{"title":"Ship it"}`, &c2); code != http.StatusCreated {
		t.Fatalf("create card 2: status %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/"+board.ID+"/cards", `{"title":"Bad","priority":"meh"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid priority, got %d", code)
	}

	move := `{"column_id":"` + review.ID + `"}`
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/cards/"+c1.ID+"/move", move, nil); code != http.StatusOK {
		t.Fatalf("move card: status %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/cards/"+c2.ID+"/move", move, nil); code != http.StatusConflict {
		t.Fatalf("expected 409 on WIP breach, got %d", code)
	}

	var blocked model.BoardCard
	if code := doBoardRequest(t, h, http.MethodPost, "/v2/boards/cards/"+c1.ID+"/block", `{"reason":"needs review"}`, &blocked); code != http.StatusOK || !blocked.Blocked {
		t.Fatalf("block card: status %d card %+v", code, blocked)
	}

	var history struct {
		Total int `json:"total"`
	}
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/cards/"+c1.ID+"/transitions", "", &history); code != http.StatusOK || history.Total != 1 {
		t.Fatalf("transitions: status %d history %+v", code, history)
	}

	var view model.BoardView
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/"+board.ID+"/view", "", &view); code != http.StatusOK || len(view.Cards) != 2 {
		t.Fatalf("view: status %d view %+v", code, view)
	}

	var analytics model.BoardAnalytics
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/"+board.ID+"/analytics", "", &analytics); code != http.StatusOK || analytics.BlockedCards != 1 || analytics.ActiveCards != 1 {
		t.Fatalf("analytics: status %d analytics %+v", code, analytics)
	}

	// Errors and routing edges
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/brd_missing", "", nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing board, got %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/cards/"+c1.ID+"/move", "", nil); code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405 for GET move, got %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodGet, "/v2/boards/cards/"+c1.ID+"/nope", "", nil); code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown card action, got %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodDelete, "/v2/boards/columns/"+review.ID, "", nil); code != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting a column that holds cards, got %d", code)
	}
	if code := doBoardRequest(t, h, http.MethodDelete, "/v2/boards/"+board.ID, "", nil); code != http.StatusOK {
		t.Fatalf("delete board: status %d", code)
	}
}
