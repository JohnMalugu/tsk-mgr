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

// MeasurementHandler exposes HTTP endpoints for ITIL 4 Measurement & Reporting
type MeasurementHandler struct {
	svc service.MeasurementService
}

// GlobalMeasurementHandler is the singleton handler instance
var GlobalMeasurementHandler *MeasurementHandler

// InitMeasurementHandler initializes the global MeasurementHandler singleton
func InitMeasurementHandler(svc service.MeasurementService) {
	GlobalMeasurementHandler = &MeasurementHandler{svc: svc}
}

// NewMeasurementHandler creates a new MeasurementHandler instance
func NewMeasurementHandler(svc service.MeasurementService) *MeasurementHandler {
	return &MeasurementHandler{svc: svc}
}

func getMeasWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func getMeasUser(r *http.Request) string {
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

func writeMeasJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeMeasError(w http.ResponseWriter, status int, msg string) {
	writeMeasJSON(w, status, map[string]string{"error": msg})
}

func handleMeasError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrMetricDefNotFound):
		writeMeasError(w, http.StatusNotFound, "metric definition not found")
	case errors.Is(err, service.ErrMetricDefCodeConflict):
		writeMeasError(w, http.StatusConflict, "metric definition with this code already exists in workspace")
	case errors.Is(err, service.ErrMetricDataPointNotFound):
		writeMeasError(w, http.StatusNotFound, "metric data point not found")
	case errors.Is(err, service.ErrDashboardNotFound):
		writeMeasError(w, http.StatusNotFound, "measurement dashboard not found")
	case errors.Is(err, service.ErrScheduledReportNotFound):
		writeMeasError(w, http.StatusNotFound, "scheduled report not found")
	default:
		writeMeasError(w, http.StatusBadRequest, err.Error())
	}
}

// ListMetrics handles GET /v2/measurement/metrics
func (h *MeasurementHandler) ListMetrics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.MetricDefinitionFilter{
		WorkspaceID: getMeasWorkspaceID(r),
		MetricType:  q.Get("metric_type"),
		Category:    q.Get("category"),
		Cadence:     q.Get("cadence"),
		ActiveOnly:  q.Get("active_only") == "true",
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}

	metrics, total, err := h.svc.ListMetrics(r.Context(), filter)
	if err != nil {
		handleMeasError(w, err)
		return
	}

	writeMeasJSON(w, http.StatusOK, map[string]interface{}{
		"metrics": metrics,
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
	})
}

// CreateMetric handles POST /v2/measurement/metrics
func (h *MeasurementHandler) CreateMetric(w http.ResponseWriter, r *http.Request) {
	var req model.CreateMetricDefinitionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getMeasUser(r)
	}

	m, err := h.svc.CreateMetric(r.Context(), getMeasWorkspaceID(r), req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusCreated, m)
}

// GetMetricByID handles GET /v2/measurement/metrics/{id}
func (h *MeasurementHandler) GetMetricByID(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.GetMetricByID(r.Context(), id)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, m)
}

// UpdateMetric handles PUT /v2/measurement/metrics/{id}
func (h *MeasurementHandler) UpdateMetric(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateMetricDefinitionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	m, err := h.svc.UpdateMetric(r.Context(), id, req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, m)
}

// DeleteMetric handles DELETE /v2/measurement/metrics/{id}
func (h *MeasurementHandler) DeleteMetric(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteMetric(r.Context(), id); err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, map[string]string{"message": "metric definition deleted"})
}

// ListDataPoints handles GET /v2/measurement/datapoints
func (h *MeasurementHandler) ListDataPoints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.MetricDataPointFilter{
		WorkspaceID: getMeasWorkspaceID(r),
		MetricID:    q.Get("metric_id"),
		Status:      q.Get("status"),
		Source:      q.Get("source"),
		Limit:       limit,
		Offset:      offset,
	}

	points, total, err := h.svc.ListDataPoints(r.Context(), filter)
	if err != nil {
		handleMeasError(w, err)
		return
	}

	writeMeasJSON(w, http.StatusOK, map[string]interface{}{
		"datapoints": points,
		"total":      total,
		"limit":      filter.Limit,
		"offset":     filter.Offset,
	})
}

// RecordDataPoint handles POST /v2/measurement/datapoints
func (h *MeasurementHandler) RecordDataPoint(w http.ResponseWriter, r *http.Request) {
	var req model.RecordMetricDataPointRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.RecordedBy == "" {
		req.RecordedBy = getMeasUser(r)
	}

	dp, err := h.svc.RecordDataPoint(r.Context(), getMeasWorkspaceID(r), req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusCreated, dp)
}

// GetDataPointByID handles GET /v2/measurement/datapoints/{id}
func (h *MeasurementHandler) GetDataPointByID(w http.ResponseWriter, r *http.Request, id string) {
	dp, err := h.svc.GetDataPointByID(r.Context(), id)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, dp)
}

// DeleteDataPoint handles DELETE /v2/measurement/datapoints/{id}
func (h *MeasurementHandler) DeleteDataPoint(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDataPoint(r.Context(), id); err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, map[string]string{"message": "metric data point deleted"})
}

// ListDashboards handles GET /v2/measurement/dashboards
func (h *MeasurementHandler) ListDashboards(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.MeasurementDashboardFilter{
		WorkspaceID:   getMeasWorkspaceID(r),
		DashboardType: q.Get("dashboard_type"),
		Visibility:    q.Get("visibility"),
		Search:        q.Get("search"),
		Limit:         limit,
		Offset:        offset,
	}

	dashboards, total, err := h.svc.ListDashboards(r.Context(), filter)
	if err != nil {
		handleMeasError(w, err)
		return
	}

	writeMeasJSON(w, http.StatusOK, map[string]interface{}{
		"dashboards": dashboards,
		"total":      total,
		"limit":      filter.Limit,
		"offset":     filter.Offset,
	})
}

// CreateDashboard handles POST /v2/measurement/dashboards
func (h *MeasurementHandler) CreateDashboard(w http.ResponseWriter, r *http.Request) {
	var req model.CreateDashboardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getMeasUser(r)
	}

	d, err := h.svc.CreateDashboard(r.Context(), getMeasWorkspaceID(r), req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusCreated, d)
}

// GetDashboardByID handles GET /v2/measurement/dashboards/{id}
func (h *MeasurementHandler) GetDashboardByID(w http.ResponseWriter, r *http.Request, id string) {
	d, err := h.svc.GetDashboardByID(r.Context(), id)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, d)
}

// UpdateDashboard handles PUT /v2/measurement/dashboards/{id}
func (h *MeasurementHandler) UpdateDashboard(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateDashboardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	d, err := h.svc.UpdateDashboard(r.Context(), id, req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, d)
}

// DeleteDashboard handles DELETE /v2/measurement/dashboards/{id}
func (h *MeasurementHandler) DeleteDashboard(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDashboard(r.Context(), id); err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, map[string]string{"message": "measurement dashboard deleted"})
}

// ListReports handles GET /v2/measurement/reports
func (h *MeasurementHandler) ListReports(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	offset, _ := strconv.Atoi(q.Get("offset"))

	filter := model.ScheduledReportFilter{
		WorkspaceID: getMeasWorkspaceID(r),
		DashboardID: q.Get("dashboard_id"),
		Schedule:    q.Get("schedule"),
		ActiveOnly:  q.Get("active_only") == "true",
		Limit:       limit,
		Offset:      offset,
	}

	reports, total, err := h.svc.ListReports(r.Context(), filter)
	if err != nil {
		handleMeasError(w, err)
		return
	}

	writeMeasJSON(w, http.StatusOK, map[string]interface{}{
		"reports": reports,
		"total":   total,
		"limit":   filter.Limit,
		"offset":  filter.Offset,
	})
}

// CreateReport handles POST /v2/measurement/reports
func (h *MeasurementHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	var req model.CreateScheduledReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.OwnerID == "" {
		req.OwnerID = getMeasUser(r)
	}

	rep, err := h.svc.CreateReport(r.Context(), getMeasWorkspaceID(r), req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusCreated, rep)
}

// GetReportByID handles GET /v2/measurement/reports/{id}
func (h *MeasurementHandler) GetReportByID(w http.ResponseWriter, r *http.Request, id string) {
	rep, err := h.svc.GetReportByID(r.Context(), id)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, rep)
}

// UpdateReport handles PUT /v2/measurement/reports/{id}
func (h *MeasurementHandler) UpdateReport(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateScheduledReportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeMeasError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	rep, err := h.svc.UpdateReport(r.Context(), id, req)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, rep)
}

// DeleteReport handles DELETE /v2/measurement/reports/{id}
func (h *MeasurementHandler) DeleteReport(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteReport(r.Context(), id); err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, map[string]string{"message": "scheduled report deleted"})
}

// GenerateReport handles POST /v2/measurement/reports/{id}/generate
func (h *MeasurementHandler) GenerateReport(w http.ResponseWriter, r *http.Request, id string) {
	rep, err := h.svc.GenerateReport(r.Context(), id)
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, rep)
}

// GetMeasurementAnalytics handles GET /v2/measurement/analytics
func (h *MeasurementHandler) GetMeasurementAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetMeasurementAnalytics(r.Context(), getMeasWorkspaceID(r))
	if err != nil {
		handleMeasError(w, err)
		return
	}
	writeMeasJSON(w, http.StatusOK, analytics)
}

// ServeHTTP dispatches /v2/measurement/* HTTP requests
func (h *MeasurementHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/v2/measurement")
	path = strings.Trim(path, "/")

	if path == "" || path == "analytics" {
		if r.Method == http.MethodGet {
			h.GetMeasurementAnalytics(w, r)
			return
		}
		writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	parts := strings.Split(path, "/")
	resource := parts[0]

	switch resource {
	case "metrics":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListMetrics(w, r)
			case http.MethodPost:
				h.CreateMetric(w, r)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetMetricByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateMetric(w, r, id)
			case http.MethodDelete:
				h.DeleteMetric(w, r, id)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "datapoints":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListDataPoints(w, r)
			case http.MethodPost:
				h.RecordDataPoint(w, r)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetDataPointByID(w, r, id)
			case http.MethodDelete:
				h.DeleteDataPoint(w, r, id)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "dashboards":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListDashboards(w, r)
			case http.MethodPost:
				h.CreateDashboard(w, r)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetDashboardByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateDashboard(w, r, id)
			case http.MethodDelete:
				h.DeleteDashboard(w, r, id)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}

	case "reports":
		if len(parts) == 1 {
			switch r.Method {
			case http.MethodGet:
				h.ListReports(w, r)
			case http.MethodPost:
				h.CreateReport(w, r)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 2 {
			id := parts[1]
			switch r.Method {
			case http.MethodGet:
				h.GetReportByID(w, r, id)
			case http.MethodPut, http.MethodPatch:
				h.UpdateReport(w, r, id)
			case http.MethodDelete:
				h.DeleteReport(w, r, id)
			default:
				writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			}
			return
		}
		if len(parts) == 3 && parts[2] == "generate" {
			if r.Method == http.MethodPost {
				h.GenerateReport(w, r, parts[1])
				return
			}
			writeMeasError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
	}

	writeMeasError(w, http.StatusNotFound, "route not found")
}
