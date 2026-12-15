package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// IDPHandler exposes HTTP endpoints for Enterprise Internal Developer Portal & Golden Path Scaffolding
type IDPHandler struct {
	svc service.IDPService
}

// GlobalIDPHandler is the singleton handler instance
var GlobalIDPHandler *IDPHandler

// InitIDPHandler initializes the global IDPHandler singleton
func InitIDPHandler(svc service.IDPService) {
	GlobalIDPHandler = &IDPHandler{svc: svc}
}

func getIDPWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeIDPJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeIDPError(w http.ResponseWriter, status int, msg string) {
	writeIDPJSON(w, status, map[string]string{"error": msg})
}

func parseIDPPagination(r *http.Request) (int, int) {
	limit := 50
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

// HandleCreateComponent handles POST /v2/idp/components
func (h *IDPHandler) HandleCreateComponent(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSoftwareComponentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIDPWorkspaceID(r)
	}
	comp, err := h.svc.CreateComponent(req)
	if err != nil {
		writeIDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusCreated, comp)
}

// HandleListComponents handles GET /v2/idp/components
func (h *IDPHandler) HandleListComponents(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIDPPagination(r)
	filter := model.SoftwareComponentFilter{
		WorkspaceID:   getIDPWorkspaceID(r),
		ComponentType: r.URL.Query().Get("component_type"),
		Lifecycle:     r.URL.Query().Get("lifecycle"),
		Tier:          r.URL.Query().Get("tier"),
		OwnerTeam:     r.URL.Query().Get("owner_team"),
		Search:        r.URL.Query().Get("search"),
		Limit:         limit,
		Offset:        offset,
	}
	items, total, err := h.svc.ListComponents(filter)
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, map[string]any{
		"components": items,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleGetComponent handles GET /v2/idp/components/{id}
func (h *IDPHandler) HandleGetComponent(w http.ResponseWriter, r *http.Request, id string) {
	comp, err := h.svc.GetComponent(id)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, comp)
}

// HandleUpdateComponent handles PUT /v2/idp/components/{id}
func (h *IDPHandler) HandleUpdateComponent(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSoftwareComponentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	comp, err := h.svc.UpdateComponent(id, req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeIDPError(w, status, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, comp)
}

// HandleDeleteComponent handles DELETE /v2/idp/components/{id}
func (h *IDPHandler) HandleDeleteComponent(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteComponent(id); err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateTemplate handles POST /v2/idp/templates
func (h *IDPHandler) HandleCreateTemplate(w http.ResponseWriter, r *http.Request) {
	var req model.CreateGoldenTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIDPWorkspaceID(r)
	}
	tpl, err := h.svc.CreateTemplate(req)
	if err != nil {
		writeIDPError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusCreated, tpl)
}

// HandleListTemplates handles GET /v2/idp/templates
func (h *IDPHandler) HandleListTemplates(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIDPPagination(r)
	filter := model.GoldenTemplateFilter{
		WorkspaceID: getIDPWorkspaceID(r),
		Category:    r.URL.Query().Get("category"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListTemplates(filter)
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, map[string]any{
		"templates": items,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetTemplate handles GET /v2/idp/templates/{id}
func (h *IDPHandler) HandleGetTemplate(w http.ResponseWriter, r *http.Request, id string) {
	tpl, err := h.svc.GetTemplate(id)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, tpl)
}

// HandleDeleteTemplate handles DELETE /v2/idp/templates/{id}
func (h *IDPHandler) HandleDeleteTemplate(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteTemplate(id); err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateScaffoldRun handles POST /v2/idp/scaffolds
func (h *IDPHandler) HandleCreateScaffoldRun(w http.ResponseWriter, r *http.Request) {
	var req model.CreateScaffoldRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIDPWorkspaceID(r)
	}
	run, err := h.svc.CreateScaffoldRun(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeIDPError(w, status, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusCreated, run)
}

// HandleListScaffoldRuns handles GET /v2/idp/scaffolds
func (h *IDPHandler) HandleListScaffoldRuns(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIDPPagination(r)
	filter := model.ScaffoldRunFilter{
		WorkspaceID: getIDPWorkspaceID(r),
		TemplateID:  r.URL.Query().Get("template_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	runs, total, err := h.svc.ListScaffoldRuns(filter)
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, map[string]any{
		"scaffolds": runs,
		"total":     total,
		"limit":     limit,
		"offset":    offset,
	})
}

// HandleGetScaffoldRun handles GET /v2/idp/scaffolds/{id}
func (h *IDPHandler) HandleGetScaffoldRun(w http.ResponseWriter, r *http.Request, id string) {
	run, err := h.svc.GetScaffoldRun(id)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, run)
}

// HandleCompleteScaffoldRun handles POST /v2/idp/scaffolds/{id}/complete
func (h *IDPHandler) HandleCompleteScaffoldRun(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteScaffoldRunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	run, err := h.svc.CompleteScaffoldRun(id, req)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, run)
}

// HandleDeleteScaffoldRun handles DELETE /v2/idp/scaffolds/{id}
func (h *IDPHandler) HandleDeleteScaffoldRun(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteScaffoldRun(id); err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleCreateTechDoc handles POST /v2/idp/techdocs
func (h *IDPHandler) HandleCreateTechDoc(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTechDocSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIDPWorkspaceID(r)
	}
	doc, err := h.svc.CreateTechDoc(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeIDPError(w, status, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusCreated, doc)
}

// HandleListTechDocs handles GET /v2/idp/techdocs
func (h *IDPHandler) HandleListTechDocs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIDPPagination(r)
	filter := model.TechDocSiteFilter{
		WorkspaceID: getIDPWorkspaceID(r),
		ComponentID: r.URL.Query().Get("component_id"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	docs, total, err := h.svc.ListTechDocs(filter)
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, map[string]any{
		"techdocs": docs,
		"total":    total,
		"limit":    limit,
		"offset":   offset,
	})
}

// HandleGetTechDoc handles GET /v2/idp/techdocs/{id}
func (h *IDPHandler) HandleGetTechDoc(w http.ResponseWriter, r *http.Request, id string) {
	doc, err := h.svc.GetTechDoc(id)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, doc)
}

// HandlePublishTechDoc handles POST /v2/idp/techdocs/{id}/publish
func (h *IDPHandler) HandlePublishTechDoc(w http.ResponseWriter, r *http.Request, id string) {
	var req model.PublishTechDocRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	doc, err := h.svc.PublishTechDoc(id, req)
	if err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, doc)
}

// HandleDeleteTechDoc handles DELETE /v2/idp/techdocs/{id}
func (h *IDPHandler) HandleDeleteTechDoc(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteTechDoc(id); err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleRecordScorecardCheck handles POST /v2/idp/scorecards
func (h *IDPHandler) HandleRecordScorecardCheck(w http.ResponseWriter, r *http.Request) {
	var req model.CreateScorecardCheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeIDPError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getIDPWorkspaceID(r)
	}
	sc, err := h.svc.RecordScorecardCheck(req)
	if err != nil {
		status := http.StatusBadRequest
		if strings.Contains(err.Error(), "not found") {
			status = http.StatusNotFound
		}
		writeIDPError(w, status, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusCreated, sc)
}

// HandleListScorecardChecks handles GET /v2/idp/scorecards
func (h *IDPHandler) HandleListScorecardChecks(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseIDPPagination(r)
	filter := model.ScorecardCheckFilter{
		WorkspaceID: getIDPWorkspaceID(r),
		ComponentID: r.URL.Query().Get("component_id"),
		Category:    r.URL.Query().Get("category"),
		Status:      r.URL.Query().Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	checks, total, err := h.svc.ListScorecardChecks(filter)
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, map[string]any{
		"scorecards": checks,
		"total":      total,
		"limit":      limit,
		"offset":     offset,
	})
}

// HandleDeleteScorecardCheck handles DELETE /v2/idp/scorecards/{id}
func (h *IDPHandler) HandleDeleteScorecardCheck(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteScorecardCheck(id); err != nil {
		writeIDPError(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// HandleGetAnalytics handles GET /v2/idp/analytics
func (h *IDPHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getIDPWorkspaceID(r))
	if err != nil {
		writeIDPError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeIDPJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/idp/* routes
func (h *IDPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/idp")
	path = strings.TrimRight(path, "/")

	switch {
	case path == "/analytics" && r.Method == http.MethodGet:
		h.HandleGetAnalytics(w, r)
		return

	case path == "/components":
		switch r.Method {
		case http.MethodGet:
			h.HandleListComponents(w, r)
		case http.MethodPost:
			h.HandleCreateComponent(w, r)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/components/"):
		id := strings.TrimPrefix(path, "/components/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetComponent(w, r, id)
		case http.MethodPut:
			h.HandleUpdateComponent(w, r, id)
		case http.MethodDelete:
			h.HandleDeleteComponent(w, r, id)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/templates":
		switch r.Method {
		case http.MethodGet:
			h.HandleListTemplates(w, r)
		case http.MethodPost:
			h.HandleCreateTemplate(w, r)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/templates/"):
		id := strings.TrimPrefix(path, "/templates/")
		switch r.Method {
		case http.MethodGet:
			h.HandleGetTemplate(w, r, id)
		case http.MethodDelete:
			h.HandleDeleteTemplate(w, r, id)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/scaffolds":
		switch r.Method {
		case http.MethodGet:
			h.HandleListScaffoldRuns(w, r)
		case http.MethodPost:
			h.HandleCreateScaffoldRun(w, r)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/scaffolds/"):
		rest := strings.TrimPrefix(path, "/scaffolds/")
		if strings.HasSuffix(rest, "/complete") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/complete")
			h.HandleCompleteScaffoldRun(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetScaffoldRun(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteScaffoldRun(w, r, rest)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/techdocs":
		switch r.Method {
		case http.MethodGet:
			h.HandleListTechDocs(w, r)
		case http.MethodPost:
			h.HandleCreateTechDoc(w, r)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/techdocs/"):
		rest := strings.TrimPrefix(path, "/techdocs/")
		if strings.HasSuffix(rest, "/publish") && r.Method == http.MethodPost {
			id := strings.TrimSuffix(rest, "/publish")
			h.HandlePublishTechDoc(w, r, id)
			return
		}
		switch r.Method {
		case http.MethodGet:
			h.HandleGetTechDoc(w, r, rest)
		case http.MethodDelete:
			h.HandleDeleteTechDoc(w, r, rest)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case path == "/scorecards":
		switch r.Method {
		case http.MethodGet:
			h.HandleListScorecardChecks(w, r)
		case http.MethodPost:
			h.HandleRecordScorecardCheck(w, r)
		default:
			writeIDPError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return

	case strings.HasPrefix(path, "/scorecards/") && r.Method == http.MethodDelete:
		id := strings.TrimPrefix(path, "/scorecards/")
		h.HandleDeleteScorecardCheck(w, r, id)
		return
	}

	writeIDPError(w, http.StatusNotFound, "IDP route not found")
}
