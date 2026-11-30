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

// ArchitectureHandler exposes HTTP endpoints for ITIL 4 Architecture Management
type ArchitectureHandler struct {
	svc service.ArchitectureService
}

// GlobalArchitectureHandler is the singleton handler instance
var GlobalArchitectureHandler *ArchitectureHandler

// InitArchitectureHandler initializes the global ArchitectureHandler singleton
func InitArchitectureHandler(svc service.ArchitectureService) {
	GlobalArchitectureHandler = &ArchitectureHandler{svc: svc}
}

// NewArchitectureHandler constructs a new ArchitectureHandler instance
func NewArchitectureHandler(svc service.ArchitectureService) *ArchitectureHandler {
	return &ArchitectureHandler{svc: svc}
}

func getArchWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getArchUser(r *http.Request) string {
	if uid, ok := r.Context().Value("userID").(string); ok && uid != "" {
		return uid
	}
	if uid := r.Header.Get("X-User-ID"); uid != "" {
		return uid
	}
	if uid := r.URL.Query().Get("user_id"); uid != "" {
		return uid
	}
	return "user_1"
}

func writeArchJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeArchError(w http.ResponseWriter, status int, msg string) {
	writeArchJSON(w, status, map[string]string{"error": msg})
}

func handleArchError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrArchBlueprintNotFound):
		writeArchError(w, http.StatusNotFound, "architecture blueprint not found")
	case errors.Is(err, service.ErrArchBlueprintCodeConflict):
		writeArchError(w, http.StatusConflict, "architecture blueprint with this code already exists in workspace")
	case errors.Is(err, service.ErrArchDecisionNotFound):
		writeArchError(w, http.StatusNotFound, "architecture decision record not found")
	case errors.Is(err, service.ErrArchDecisionCodeConflict):
		writeArchError(w, http.StatusConflict, "architecture decision with this ADR code already exists in workspace")
	case errors.Is(err, service.ErrTechStandardNotFound):
		writeArchError(w, http.StatusNotFound, "technology standard not found")
	case errors.Is(err, service.ErrTechStandardNameConflict):
		writeArchError(w, http.StatusConflict, "technology standard with this name already exists in workspace")
	case errors.Is(err, service.ErrArchReviewNotFound):
		writeArchError(w, http.StatusNotFound, "architecture review not found")
	default:
		writeArchError(w, http.StatusBadRequest, err.Error())
	}
}

// ListBlueprints handles GET /v2/architecture/blueprints
func (h *ArchitectureHandler) ListBlueprints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ArchBlueprintFilter{
		WorkspaceID: getArchWorkspaceID(r),
		Domain:      q.Get("domain"),
		Status:      q.Get("status"),
		OwnerID:     q.Get("owner_id"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	blueprints, total, err := h.svc.ListBlueprints(r.Context(), filter)
	if err != nil {
		handleArchError(w, err)
		return
	}

	writeArchJSON(w, http.StatusOK, map[string]interface{}{
		"blueprints": blueprints,
		"total":      total,
		"limit":      filter.Limit,
		"offset":     filter.Offset,
	})
}

// CreateBlueprint handles POST /v2/architecture/blueprints
func (h *ArchitectureHandler) CreateBlueprint(w http.ResponseWriter, r *http.Request) {
	var req model.CreateArchBlueprintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getArchUser(r)
	}

	bp, err := h.svc.CreateBlueprint(r.Context(), getArchWorkspaceID(r), req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusCreated, bp)
}

// GetBlueprintByID handles GET /v2/architecture/blueprints/{id}
func (h *ArchitectureHandler) GetBlueprintByID(w http.ResponseWriter, r *http.Request, id string) {
	bp, err := h.svc.GetBlueprintByID(r.Context(), id)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, bp)
}

// UpdateBlueprint handles PUT /v2/architecture/blueprints/{id}
func (h *ArchitectureHandler) UpdateBlueprint(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateArchBlueprintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	bp, err := h.svc.UpdateBlueprint(r.Context(), id, req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, bp)
}

// DeleteBlueprint handles DELETE /v2/architecture/blueprints/{id}
func (h *ArchitectureHandler) DeleteBlueprint(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteBlueprint(r.Context(), id); err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, map[string]string{"message": "architecture blueprint deleted"})
}

// ListDecisions handles GET /v2/architecture/decisions
func (h *ArchitectureHandler) ListDecisions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ArchDecisionFilter{
		WorkspaceID: getArchWorkspaceID(r),
		BlueprintID: q.Get("blueprint_id"),
		Status:      q.Get("status"),
		ImpactLevel: q.Get("impact_level"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	decisions, total, err := h.svc.ListDecisions(r.Context(), filter)
	if err != nil {
		handleArchError(w, err)
		return
	}

	writeArchJSON(w, http.StatusOK, map[string]interface{}{
		"decisions": decisions,
		"total":     total,
		"limit":     filter.Limit,
		"offset":    filter.Offset,
	})
}

// CreateDecision handles POST /v2/architecture/decisions
func (h *ArchitectureHandler) CreateDecision(w http.ResponseWriter, r *http.Request) {
	var req model.CreateArchDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AuthorID == "" {
		req.AuthorID = getArchUser(r)
	}

	adr, err := h.svc.CreateDecision(r.Context(), getArchWorkspaceID(r), req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusCreated, adr)
}

// GetDecisionByID handles GET /v2/architecture/decisions/{id}
func (h *ArchitectureHandler) GetDecisionByID(w http.ResponseWriter, r *http.Request, id string) {
	adr, err := h.svc.GetDecisionByID(r.Context(), id)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, adr)
}

// UpdateDecision handles PUT /v2/architecture/decisions/{id}
func (h *ArchitectureHandler) UpdateDecision(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateArchDecisionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	adr, err := h.svc.UpdateDecision(r.Context(), id, req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, adr)
}

// DeleteDecision handles DELETE /v2/architecture/decisions/{id}
func (h *ArchitectureHandler) DeleteDecision(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDecision(r.Context(), id); err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, map[string]string{"message": "architecture decision deleted"})
}

// ListStandards handles GET /v2/architecture/standards
func (h *ArchitectureHandler) ListStandards(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.TechStandardFilter{
		WorkspaceID: getArchWorkspaceID(r),
		Quadrant:    q.Get("quadrant"),
		Ring:        q.Get("ring"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	standards, total, err := h.svc.ListStandards(r.Context(), filter)
	if err != nil {
		handleArchError(w, err)
		return
	}

	writeArchJSON(w, http.StatusOK, map[string]interface{}{
		"standards": standards,
		"total":     total,
		"limit":     filter.Limit,
		"offset":    filter.Offset,
	})
}

// CreateStandard handles POST /v2/architecture/standards
func (h *ArchitectureHandler) CreateStandard(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTechStandardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getArchUser(r)
	}

	std, err := h.svc.CreateStandard(r.Context(), getArchWorkspaceID(r), req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusCreated, std)
}

// GetStandardByID handles GET /v2/architecture/standards/{id}
func (h *ArchitectureHandler) GetStandardByID(w http.ResponseWriter, r *http.Request, id string) {
	std, err := h.svc.GetStandardByID(r.Context(), id)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, std)
}

// UpdateStandard handles PUT /v2/architecture/standards/{id}
func (h *ArchitectureHandler) UpdateStandard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateTechStandardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	std, err := h.svc.UpdateStandard(r.Context(), id, req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, std)
}

// DeleteStandard handles DELETE /v2/architecture/standards/{id}
func (h *ArchitectureHandler) DeleteStandard(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteStandard(r.Context(), id); err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, map[string]string{"message": "technology standard deleted"})
}

// ListReviews handles GET /v2/architecture/reviews
func (h *ArchitectureHandler) ListReviews(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ArchReviewFilter{
		WorkspaceID: getArchWorkspaceID(r),
		BlueprintID: q.Get("blueprint_id"),
		ReviewType:  q.Get("review_type"),
		Outcome:     q.Get("outcome"),
		Limit:       limit,
		Offset:      offset,
	}

	reviews, total, err := h.svc.ListReviews(r.Context(), filter)
	if err != nil {
		handleArchError(w, err)
		return
	}

	writeArchJSON(w, http.StatusOK, map[string]interface{}{
		"reviews": reviews,
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
	})
}

// CreateReview handles POST /v2/architecture/reviews
func (h *ArchitectureHandler) CreateReview(w http.ResponseWriter, r *http.Request) {
	var req model.CreateArchReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ReviewerID == "" {
		req.ReviewerID = getArchUser(r)
	}

	rev, err := h.svc.CreateReview(r.Context(), getArchWorkspaceID(r), req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusCreated, rev)
}

// GetReviewByID handles GET /v2/architecture/reviews/{id}
func (h *ArchitectureHandler) GetReviewByID(w http.ResponseWriter, r *http.Request, id string) {
	rev, err := h.svc.GetReviewByID(r.Context(), id)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, rev)
}

// CompleteReview handles POST /v2/architecture/reviews/{id}/complete
func (h *ArchitectureHandler) CompleteReview(w http.ResponseWriter, r *http.Request, id string) {
	var req model.CompleteArchReviewRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeArchError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.ReviewerID == "" {
		req.ReviewerID = getArchUser(r)
	}

	rev, err := h.svc.CompleteReview(r.Context(), id, req)
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, rev)
}

// DeleteReview handles DELETE /v2/architecture/reviews/{id}
func (h *ArchitectureHandler) DeleteReview(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReview(r.Context(), id); err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, map[string]string{"message": "architecture review deleted"})
}

// GetArchitectureAnalytics handles GET /v2/architecture/analytics
func (h *ArchitectureHandler) GetArchitectureAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetArchitectureAnalytics(r.Context(), getArchWorkspaceID(r))
	if err != nil {
		handleArchError(w, err)
		return
	}
	writeArchJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/architecture/* HTTP requests
func (h *ArchitectureHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/architecture")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetArchitectureAnalytics(w, r)
			return
		}
		writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "blueprints":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListBlueprints(w, r)
			case http.MethodPost:
				h.CreateBlueprint(w, r)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetBlueprintByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateBlueprint(w, r, id)
			case http.MethodDelete:
				h.DeleteBlueprint(w, r, id)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "decisions":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListDecisions(w, r)
			case http.MethodPost:
				h.CreateDecision(w, r)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetDecisionByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateDecision(w, r, id)
			case http.MethodDelete:
				h.DeleteDecision(w, r, id)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "standards":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListStandards(w, r)
			case http.MethodPost:
				h.CreateStandard(w, r)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetStandardByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateStandard(w, r, id)
			case http.MethodDelete:
				h.DeleteStandard(w, r, id)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "reviews":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListReviews(w, r)
			case http.MethodPost:
				h.CreateReview(w, r)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetReviewByID(w, r, id)
			case http.MethodDelete:
				h.DeleteReview(w, r, id)
			default:
				writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "complete" {
			if r.Method == http.MethodPost {
				h.CompleteReview(w, r, parts[1])
				return
			}
			writeArchError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	writeArchError(w, http.StatusNotFound, "route not found")
}
