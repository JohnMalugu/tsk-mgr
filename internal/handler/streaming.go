package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/service"
)

// StreamingHandler exposes HTTP endpoints for Distributed Event Streaming, Topics, Consumer Groups & DLQs
type StreamingHandler struct {
	svc service.StreamingService
}

// GlobalStreamingHandler is the singleton handler instance
var GlobalStreamingHandler *StreamingHandler

// InitStreamingHandler initializes the global StreamingHandler singleton
func InitStreamingHandler(svc service.StreamingService) {
	GlobalStreamingHandler = &StreamingHandler{svc: svc}
}

func getStreamWorkspaceID(r *http.Request) string {
	if ws := r.URL.Query().Get("workspace_id"); ws != "" {
		return ws
	}
	if ws := r.Header.Get("X-Workspace-ID"); ws != "" {
		return ws
	}
	return "ws_1"
}

func writeStreamJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeStreamError(w http.ResponseWriter, status int, msg string) {
	writeStreamJSON(w, status, map[string]string{"error": msg})
}

func parseStreamPagination(r *http.Request) (int, int) {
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

// HandleCreateTopic handles POST /v2/streaming/topics
func (h *StreamingHandler) HandleCreateTopic(w http.ResponseWriter, r *http.Request) {
	var req model.CreateStreamTopicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStreamError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getStreamWorkspaceID(r)
	}
	t, err := h.svc.CreateTopic(req)
	if err != nil {
		writeStreamError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusCreated, t)
}

// HandleListTopics handles GET /v2/streaming/topics
func (h *StreamingHandler) HandleListTopics(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseStreamPagination(r)
	q := r.URL.Query()
	filter := model.StreamTopicFilter{
		WorkspaceID: getStreamWorkspaceID(r),
		Broker:      q.Get("broker"),
		Search:      q.Get("search"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListTopics(filter)
	if err != nil {
		writeStreamError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]any{
		"topics": items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}

// HandleGetTopic handles GET /v2/streaming/topics/{id}
func (h *StreamingHandler) HandleGetTopic(w http.ResponseWriter, r *http.Request, id string) {
	t, err := h.svc.GetTopic(id)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, t)
}

// HandleUpdateTopic handles PUT/PATCH /v2/streaming/topics/{id}
func (h *StreamingHandler) HandleUpdateTopic(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateStreamTopicRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStreamError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	t, err := h.svc.UpdateTopic(id, req)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, t)
}

// HandlePublishMessages handles POST /v2/streaming/topics/{id}/publish
func (h *StreamingHandler) HandlePublishMessages(w http.ResponseWriter, r *http.Request, id string) {
	var body struct {
		Count int64 `json:"count"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	t, err := h.svc.RecordPublishedMessages(id, body.Count)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, t)
}

// HandleDeleteTopic handles DELETE /v2/streaming/topics/{id}
func (h *StreamingHandler) HandleDeleteTopic(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteTopic(id); err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleRegisterConsumerGroup handles POST /v2/streaming/consumer-groups
func (h *StreamingHandler) HandleRegisterConsumerGroup(w http.ResponseWriter, r *http.Request) {
	var req model.CreateConsumerGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStreamError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getStreamWorkspaceID(r)
	}
	cg, err := h.svc.RegisterConsumerGroup(req)
	if err != nil {
		writeStreamError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusCreated, cg)
}

// HandleListConsumerGroups handles GET /v2/streaming/consumer-groups
func (h *StreamingHandler) HandleListConsumerGroups(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseStreamPagination(r)
	q := r.URL.Query()
	filter := model.StreamConsumerFilter{
		WorkspaceID: getStreamWorkspaceID(r),
		TopicID:     q.Get("topic_id"),
		Status:      q.Get("status"),
		Limit:       limit,
		Offset:      offset,
	}
	items, total, err := h.svc.ListConsumerGroups(filter)
	if err != nil {
		writeStreamError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]any{
		"consumer_groups": items,
		"total":           total,
		"limit":           limit,
		"offset":          offset,
	})
}

// HandleGetConsumerGroup handles GET /v2/streaming/consumer-groups/{id}
func (h *StreamingHandler) HandleGetConsumerGroup(w http.ResponseWriter, r *http.Request, id string) {
	cg, err := h.svc.GetConsumerGroup(id)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, cg)
}

// HandleUpdateConsumerLag handles PUT/PATCH /v2/streaming/consumer-groups/{id}
func (h *StreamingHandler) HandleUpdateConsumerLag(w http.ResponseWriter, r *http.Request, id string) {
	var req model.UpdateConsumerLagRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStreamError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	cg, err := h.svc.UpdateConsumerLag(id, req)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, cg)
}

// HandleDeleteConsumerGroup handles DELETE /v2/streaming/consumer-groups/{id}
func (h *StreamingHandler) HandleDeleteConsumerGroup(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteConsumerGroup(id); err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleEnqueueDLQ handles POST /v2/streaming/dlq
func (h *StreamingHandler) HandleEnqueueDLQ(w http.ResponseWriter, r *http.Request) {
	var req model.EnqueueDLQRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeStreamError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if req.WorkspaceID == "" {
		req.WorkspaceID = getStreamWorkspaceID(r)
	}
	m, err := h.svc.EnqueueDLQ(req)
	if err != nil {
		writeStreamError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusCreated, m)
}

// HandleListDLQ handles GET /v2/streaming/dlq
func (h *StreamingHandler) HandleListDLQ(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseStreamPagination(r)
	q := r.URL.Query()
	filter := model.StreamDLQFilter{
		WorkspaceID:   getStreamWorkspaceID(r),
		TopicID:       q.Get("topic_id"),
		ConsumerGroup: q.Get("consumer_group"),
		Status:        q.Get("status"),
		Limit:         limit,
		Offset:        offset,
	}
	items, total, err := h.svc.ListDLQMessages(filter)
	if err != nil {
		writeStreamError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]any{
		"dlq_messages": items,
		"total":        total,
		"limit":        limit,
		"offset":       offset,
	})
}

// HandleGetDLQ handles GET /v2/streaming/dlq/{id}
func (h *StreamingHandler) HandleGetDLQ(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.GetDLQMessage(id)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, m)
}

// HandleReplayDLQ handles POST /v2/streaming/dlq/{id}/replay
func (h *StreamingHandler) HandleReplayDLQ(w http.ResponseWriter, r *http.Request, id string) {
	m, err := h.svc.ReplayDLQMessage(id)
	if err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, m)
}

// HandleDeleteDLQ handles DELETE /v2/streaming/dlq/{id}
func (h *StreamingHandler) HandleDeleteDLQ(w http.ResponseWriter, r *http.Request, id string) {
	if err := h.svc.DeleteDLQMessage(id); err != nil {
		writeStreamError(w, http.StatusNotFound, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, map[string]string{"status": "deleted", "id": id})
}

// HandleGetAnalytics handles GET /v2/streaming/analytics
func (h *StreamingHandler) HandleGetAnalytics(w http.ResponseWriter, r *http.Request) {
	analytics, err := h.svc.GetAnalytics(getStreamWorkspaceID(r))
	if err != nil {
		writeStreamError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeStreamJSON(w, http.StatusOK, analytics)
}
