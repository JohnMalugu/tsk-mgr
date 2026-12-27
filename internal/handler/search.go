package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// SearchHandler exposes HTTP endpoints for Distributed Search Indices, Aliases, Synonyms, Reindex Jobs & Query Profiles
type SearchHandler struct {
	svc service.SearchService
}

// GlobalSearchHandler is the singleton handler instance
var GlobalSearchHandler *SearchHandler

// InitSearchHandler initializes the global SearchHandler singleton
func InitSearchHandler(svc service.SearchService) {
	GlobalSearchHandler = &SearchHandler{svc: svc}
}

func getSearchWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeSearchJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeSearchError(w http.ResponseWriter, status int, msg string) {
	writeSearchJSON(w, status, map[string]string{"error": msg})
}

func parseSearchPagination(r *http.Request) (int, int) {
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

// HandleCreateIndex handles POST /v2/search/indices
func (h *SearchHandler) HandleCreateIndex(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSearchIndexRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSearchWorkspaceID(r)
	}
	idx, err := h.svc.CreateIndex(req)
	if err != nil {
		writeSearchError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusCreated, idx)
}

// HandleListIndices handles GET /v2/search/indices
func (h *SearchHandler) HandleListIndices(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSearchPagination(r)
	q := r.URL.Query()
	filter := model.SearchIndexFilter{
		WorkspaceID: getSearchWorkspaceID(r),
		Engine:      q.Get("engine"),
		Status:      q.Get("status"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListIndices(filter)
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]any{
		"indices": items,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleGetIndex handles GET /v2/search/indices/{id}
func (h *SearchHandler) HandleGetIndex(w http.ResponseWriter, r *http.Request, id string) {
	idx, err := h.svc.GetIndex(id)
	if err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, idx)
}

// HandleUpdateIndex handles PUT/PATCH /v2/search/indices/{id}
func (h *SearchHandler) HandleUpdateIndex(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateSearchIndexRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	idx, err := h.svc.UpdateIndex(id, req)
	if err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, idx)
}

// HandleDeleteIndex handles DELETE /v2/search/indices/{id}
func (h *SearchHandler) HandleDeleteIndex(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteIndex(id); err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleCreateAlias handles POST /v2/search/aliases
func (h *SearchHandler) HandleCreateAlias(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSearchAliasRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSearchWorkspaceID(r)
	}
	a, err := h.svc.CreateAlias(req)
	if err != nil {
		writeSearchError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusCreated, a)
}

// HandleListAliases handles GET /v2/search/aliases
func (h *SearchHandler) HandleListAliases(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAliases(getSearchWorkspaceID(r), r.URL.Query().Get("index_id"))
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]any{
		"aliases": items,
		"total":   len(items),
	})
}

// HandleSwapAlias handles POST /v2/search/aliases/{id}/swap
func (h *SearchHandler) HandleSwapAlias(w http.ResponseWriter, r *http.Request, id string) {
	var req model.SwapSearchAliasRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.TargetIndexID == "" {
		writeSearchError(w, http.StatusBadRequest, "target_index_id is required")
		return
	}
	a, err := h.svc.SwapAlias(id, req.TargetIndexID)
	if err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, a)
}

// HandleDeleteAlias handles DELETE /v2/search/aliases/{id}
func (h *SearchHandler) HandleDeleteAlias(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteAlias(id); err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleAddSynonym handles POST /v2/search/synonyms
func (h *SearchHandler) HandleAddSynonym(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSearchSynonymRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSearchWorkspaceID(r)
	}
	syn, err := h.svc.AddSynonym(req)
	if err != nil {
		writeSearchError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusCreated, syn)
}

// HandleListSynonyms handles GET /v2/search/synonyms?index_id={id}
func (h *SearchHandler) HandleListSynonyms(w http.ResponseWriter, r *http.Request) {
	indexID := r.URL.Query().Get("index_id")
	if indexID == "" {
		writeSearchError(w, http.StatusBadRequest, "index_id query parameter is required")
		return
	}
	items, err := h.svc.ListSynonyms(indexID)
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]any{
		"synonyms": items,
		"total":    len(items),
	})
}

// HandleDeleteSynonym handles DELETE /v2/search/synonyms/{id}
func (h *SearchHandler) HandleDeleteSynonym(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteSynonym(id); err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleStartReindex handles POST /v2/search/reindex-jobs
func (h *SearchHandler) HandleStartReindex(w http.ResponseWriter, r *http.Request) {
	var req model.StartReindexJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSearchWorkspaceID(r)
	}
	j, err := h.svc.StartReindex(req)
	if err != nil {
		writeSearchError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusCreated, j)
}

// HandleListReindexJobs handles GET /v2/search/reindex-jobs
func (h *SearchHandler) HandleListReindexJobs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSearchPagination(r)
	q := r.URL.Query()
	filter := model.SearchReindexFilter{
		WorkspaceID:   getSearchWorkspaceID(r),
		SourceIndexID: q.Get("source_index_id"),
		Status:        q.Get("status"),
		Limit:         limit,
		Offset:        offset,
	}
	items, total, err := h.svc.ListReindexJobs(filter)
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]any{
		"reindex_jobs": items,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleGetReindexJob handles GET /v2/search/reindex-jobs/{id}
func (h *SearchHandler) HandleGetReindexJob(w http.ResponseWriter, r *http.Request, id string) {
	j, err := h.svc.GetReindexJob(id)
	if err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, j)
}

// HandleCompleteReindex handles POST /v2/search/reindex-jobs/{id}/complete
func (h *SearchHandler) HandleCompleteReindex(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteReindexJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	j, err := h.svc.CompleteReindex(id, req)
	if err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, j)
}

// HandleDeleteReindexJob handles DELETE /v2/search/reindex-jobs/{id}
func (h *SearchHandler) HandleDeleteReindexJob(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReindexJob(id); err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRecordQueryProfile handles POST /v2/search/query-profiles
func (h *SearchHandler) HandleRecordQueryProfile(w http.ResponseWriter, r *http.Request) {
	var req model.RecordQueryProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeSearchError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getSearchWorkspaceID(r)
	}
	p, err := h.svc.RecordQueryProfile(req)
	if err != nil {
		writeSearchError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusCreated, p)
}

// HandleListQueryProfiles handles GET /v2/search/query-profiles
func (h *SearchHandler) HandleListQueryProfiles(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseSearchPagination(r)
	filter := model.SearchQueryProfileFilter{
		WorkspaceID: getSearchWorkspaceID(r),
		IndexID:     r.URL.Query().Get("index_id"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListQueryProfiles(filter)
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]any{
		"query_profiles": items,
		"total":          total,
		"limit":          limit,
		"offset":         offset,
	})
}

// HandleDeleteQueryProfile handles DELETE /v2/search/query-profiles/{id}
func (h *SearchHandler) HandleDeleteQueryProfile(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteQueryProfile(id); err != nil {
		writeSearchError(w, http.StatusNotFound, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/search/analytics
func (h *SearchHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getSearchWorkspaceID(r))
	if err != nil {
		writeSearchError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSearchJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/search/* requests
func (h *SearchHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/search")
	path = strings.Trim(path, "/")
	parts := strings.Split(path, "/")

	switch {
	case path == "indices":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateIndex(w, r)
		case http.MethodGet:
			h.HandleListIndices(w, r)
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "indices":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetIndex(w, r, parts[1])
		case http.MethodPut, http.MethodPatch:
			h.HandleUpdateIndex(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteIndex(w, r, parts[1])
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case path == "aliases":
		switch r.Method {
		case http.MethodPost:
			h.HandleCreateAlias(w, r)
		case http.MethodGet:
			h.HandleListAliases(w, r)
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "aliases":
		if r.Method == http.MethodDelete {
			h.HandleDeleteAlias(w, r, parts[1])
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	case len(parts) == 3 && parts[0] == "aliases" && parts[2] == "swap":
		if r.Method == http.MethodPost {
			h.HandleSwapAlias(w, r, parts[1])
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "synonyms":
		switch r.Method {
		case http.MethodPost:
			h.HandleAddSynonym(w, r)
		case http.MethodGet:
			h.HandleListSynonyms(w, r)
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "synonyms":
		if r.Method == http.MethodDelete {
			h.HandleDeleteSynonym(w, r, parts[1])
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "reindex-jobs":
		switch r.Method {
		case http.MethodPost:
			h.HandleStartReindex(w, r)
		case http.MethodGet:
			h.HandleListReindexJobs(w, r)
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "reindex-jobs":
		switch r.Method {
		case http.MethodGet:
			h.HandleGetReindexJob(w, r, parts[1])
		case http.MethodDelete:
			h.HandleDeleteReindexJob(w, r, parts[1])
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 3 && parts[0] == "reindex-jobs" && parts[2] == "complete":
		if r.Method == http.MethodPost {
			h.HandleCompleteReindex(w, r, parts[1])
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "query-profiles":
		switch r.Method {
		case http.MethodPost:
			h.HandleRecordQueryProfile(w, r)
		case http.MethodGet:
			h.HandleListQueryProfiles(w, r)
		default:
			writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")
		}

	case len(parts) == 2 && parts[0] == "query-profiles":
		if r.Method == http.MethodDelete {
			h.HandleDeleteQueryProfile(w, r, parts[1])
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	case path == "analytics":
		if r.Method == http.MethodGet {
			h.HandleGetAnalytics(w, r)
			return
		}
		writeSearchError(w, http.StatusMethodNotAllowed, "method not allowed")

	default:
		writeSearchError(w, http.StatusNotFound, "search endpoint not found")
	}
}
