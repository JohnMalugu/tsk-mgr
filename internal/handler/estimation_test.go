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

func newTestEstimationHandler(t *testing.T) *EstimationHandler {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	return &EstimationHandler{svc: service.NewEstimationService(repository.NewEstimationRepository(sqliteDB))}
}

func doEstimationRequest(t *testing.T, h *EstimationHandler, method, path, body string, out any) int {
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

func TestEstimationHandler_FlowOverHTTP(t *testing.T) {
	h := newTestEstimationHandler(t)

	var sess model.EstimationSession
	if code := doEstimationRequest(t, h, http.MethodPost, "/v2/estimations",
		`{"name":"Refinement","facilitator":"fran","scale":"tshirt"}`, &sess); code != http.StatusCreated {
		t.Fatalf("create session = %d", code)
	}
	if sess.Scale != model.EstimationScaleTShirt || sess.Cards[0] != "XS" {
		t.Fatalf("session = %+v", sess)
	}

	var rd model.EstimationRound
	if code := doEstimationRequest(t, h, http.MethodPost, "/v2/estimations/"+sess.ID+"/rounds", `{"task_id":"task_9"}`, &rd); code != http.StatusCreated {
		t.Fatalf("start round = %d", code)
	}
	if code := doEstimationRequest(t, h, http.MethodPost, "/v2/estimations/"+sess.ID+"/rounds", `{"task_id":"task_10"}`, nil); code != http.StatusConflict {
		t.Fatalf("second voting round = %d, want 409", code)
	}

	base := "/v2/estimations/rounds/" + rd.ID
	for _, body := range []string{`{"voter":"alice","value":"m"}`, `{"voter":"bob","value":"L"}`, `{"voter":"carl","value":"?"}`} {
		if code := doEstimationRequest(t, h, http.MethodPost, base+"/votes", body, nil); code != http.StatusOK {
			t.Fatalf("vote %s = %d", body, code)
		}
	}
	if code := doEstimationRequest(t, h, http.MethodPost, base+"/votes", `{"voter":"dan","value":"huge"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("bad card = %d, want 400", code)
	}
	if code := doEstimationRequest(t, h, http.MethodDelete, base+"/votes/carl", "", nil); code != http.StatusOK {
		t.Fatalf("retract = %d", code)
	}

	var hidden model.EstimationRoundView
	doEstimationRequest(t, h, http.MethodGet, base, "", &hidden)
	if len(hidden.Votes) != 2 || hidden.Votes[0].Value != "" || !hidden.Votes[0].Hidden {
		t.Fatalf("votes before reveal = %+v", hidden.Votes)
	}

	if code := doEstimationRequest(t, h, http.MethodPost, base+"/accept", "", nil); code != http.StatusConflict {
		t.Fatalf("accept before reveal = %d, want 409", code)
	}
	var revealed model.EstimationRoundView
	if code := doEstimationRequest(t, h, http.MethodPost, base+"/reveal", "", &revealed); code != http.StatusOK {
		t.Fatalf("reveal = %d", code)
	}
	if revealed.Stats == nil || revealed.Stats.SuggestedValue != "L" || revealed.Round.Consensus {
		t.Fatalf("revealed stats = %+v", revealed.Stats)
	}
	if code := doEstimationRequest(t, h, http.MethodPost, base+"/votes", `{"voter":"eve","value":"S"}`, nil); code != http.StatusConflict {
		t.Fatalf("vote after reveal = %d, want 409", code)
	}

	var next model.EstimationRound
	if code := doEstimationRequest(t, h, http.MethodPost, base+"/revote", "", &next); code != http.StatusCreated {
		t.Fatalf("revote = %d", code)
	}
	nb := "/v2/estimations/rounds/" + next.ID
	doEstimationRequest(t, h, http.MethodPost, nb+"/votes", `{"voter":"alice","value":"L"}`, nil)
	doEstimationRequest(t, h, http.MethodPost, nb+"/votes", `{"voter":"bob","value":"L"}`, nil)
	doEstimationRequest(t, h, http.MethodPost, nb+"/reveal", "", nil)
	var acc model.EstimationRound
	if code := doEstimationRequest(t, h, http.MethodPost, nb+"/accept", "", &acc); code != http.StatusOK {
		t.Fatalf("accept = %d", code)
	}
	if acc.FinalEstimate != "L" || acc.FinalPoints == nil || *acc.FinalPoints != 5 || acc.RoundNumber != 2 {
		t.Fatalf("accepted = %+v", acc)
	}

	var hist struct {
		Rounds []model.EstimationRound `json:"rounds"`
		Total  int                     `json:"total"`
	}
	doEstimationRequest(t, h, http.MethodGet, "/v2/estimations/tasks/task_9/history", "", &hist)
	if hist.Total != 2 {
		t.Fatalf("history total = %d", hist.Total)
	}

	var sum model.EstimationSessionSummary
	doEstimationRequest(t, h, http.MethodGet, "/v2/estimations/"+sess.ID+"/summary", "", &sum)
	if sum.TasksEstimated != 1 || sum.TotalPoints != 5 || sum.AvgRoundsPerTask != 2 || sum.ConsensusRate != 0.5 {
		t.Fatalf("summary = %+v", sum)
	}

	var closed model.EstimationSession
	if code := doEstimationRequest(t, h, http.MethodPost, "/v2/estimations/"+sess.ID+"/close", "", &closed); code != http.StatusOK || closed.Status != model.EstimationSessionClosed {
		t.Fatalf("close = %d %+v", code, closed)
	}
	if code := doEstimationRequest(t, h, http.MethodPatch, "/v2/estimations/"+sess.ID, `{"name":"x"}`, nil); code != http.StatusConflict {
		t.Fatalf("update closed session = %d, want 409", code)
	}

	var list struct {
		Total int `json:"total"`
	}
	doEstimationRequest(t, h, http.MethodGet, "/v2/estimations?status=closed", "", &list)
	if list.Total != 1 {
		t.Fatalf("closed sessions = %d", list.Total)
	}
	var a model.EstimationAnalytics
	if code := doEstimationRequest(t, h, http.MethodGet, "/v2/estimations/analytics", "", &a); code != http.StatusOK || a.TotalRounds != 2 || a.TasksEstimated != 1 {
		t.Fatalf("analytics = %d %+v", code, a)
	}
}

func TestEstimationHandler_Routing(t *testing.T) {
	h := newTestEstimationHandler(t)
	cases := []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/v2/estimations/est_missing", http.StatusNotFound},
		{http.MethodGet, "/v2/estimations/rounds/estr_missing", http.StatusNotFound},
		{http.MethodPost, "/v2/estimations/rounds/estr_missing/reveal", http.StatusNotFound},
		{http.MethodPost, "/v2/estimations/rounds/estr_missing/explode", http.StatusNotFound},
		{http.MethodDelete, "/v2/estimations/analytics", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/estimations/rounds/x/votes", http.StatusMethodNotAllowed},
		{http.MethodPut, "/v2/estimations", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v2/estimations/tasks/t1", http.StatusNotFound},
		{http.MethodGet, "/v2/estimations/a/b/c", http.StatusNotFound},
	}
	for _, c := range cases {
		if code := doEstimationRequest(t, h, c.method, c.path, "", nil); code != c.want {
			t.Errorf("%s %s = %d, want %d", c.method, c.path, code, c.want)
		}
	}
	if code := doEstimationRequest(t, h, http.MethodPost, "/v2/estimations", `{"name":"x","facilitator":"f","scale":"roman"}`, nil); code != http.StatusBadRequest {
		t.Errorf("invalid scale = %d, want 400", code)
	}
}
