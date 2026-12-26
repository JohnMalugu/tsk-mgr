package repository

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
)

// StreamingRepository defines persistence operations for distributed event streaming topics, consumer groups, and DLQs
type StreamingRepository interface {
	CreateTopic(t *model.StreamTopic) error
	GetTopicByID(id string) (*model.StreamTopic, error)
	ListTopics(filter model.StreamTopicFilter) ([]model.StreamTopic, int, error)
	UpdateTopic(t *model.StreamTopic) error
	IncrementTopicMessages(id string, count int64) error
	DeleteTopic(id string) error

	CreateConsumerGroup(cg *model.StreamConsumerGroup) error
	GetConsumerGroupByID(id string) (*model.StreamConsumerGroup, error)
	ListConsumerGroups(filter model.StreamConsumerFilter) ([]model.StreamConsumerGroup, int, error)
	UpdateConsumerGroup(cg *model.StreamConsumerGroup) error
	DeleteConsumerGroup(id string) error

	CreateDLQMessage(m *model.StreamDLQMessage) error
	GetDLQMessageByID(id string) (*model.StreamDLQMessage, error)
	ListDLQMessages(filter model.StreamDLQFilter) ([]model.StreamDLQMessage, int, error)
	ReplayDLQMessage(id string, at time.Time) error
	DeleteDLQMessage(id string) error

	GetStreamingAnalytics(workspaceID string) (*model.StreamingAnalytics, error)
}

type sqliteStreamingRepository struct {
	db *sql.DB
}

// NewStreamingRepository creates a new SQLite-backed StreamingRepository
func NewStreamingRepository(db *sql.DB) StreamingRepository {
	return &sqliteStreamingRepository{db: db}
}

func scanStreamTopic(row interface{ Scan(...any) error }) (*model.StreamTopic, error) {
	var t model.StreamTopic
	var owner sql.NullString
	err := row.Scan(
		&t.ID, &t.WorkspaceID, &t.Code, &t.Name, &t.Broker, &t.Partitions,
		&t.ReplicationFactor, &t.RetentionHours, &t.CleanupPolicy,
		&t.MessagesPublished, &owner, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if owner.Valid {
		t.Owner = owner.String
	}
	return &t, nil
}

func (r *sqliteStreamingRepository) CreateTopic(t *model.StreamTopic) error {
	_, err := r.db.Exec(`
		INSERT INTO stream_topics (
			id, workspace_id, code, name, broker, partitions, replication_factor,
			retention_hours, cleanup_policy, messages_published, owner, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		t.ID, t.WorkspaceID, t.Code, t.Name, t.Broker, t.Partitions, t.ReplicationFactor,
		t.RetentionHours, t.CleanupPolicy, t.MessagesPublished, t.Owner, t.CreatedAt, t.UpdatedAt,
	)
	return err
}

func (r *sqliteStreamingRepository) GetTopicByID(id string) (*model.StreamTopic, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, code, name, broker, partitions, replication_factor,
		       retention_hours, cleanup_policy, messages_published, owner, created_at, updated_at
		FROM stream_topics WHERE id = ?`, id)
	t, err := scanStreamTopic(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("stream topic not found: %s", id)
		}
		return nil, err
	}
	return t, nil
}

func (r *sqliteStreamingRepository) ListTopics(filter model.StreamTopicFilter) ([]model.StreamTopic, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.Broker != "" {
		conds = append(conds, "broker = ?")
		args = append(args, filter.Broker)
	}
	if filter.Search != "" {
		conds = append(conds, "(name LIKE ? OR code LIKE ?)")
		q := "%" + filter.Search + "%"
		args = append(args, q, q)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM stream_topics "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, code, name, broker, partitions, replication_factor,
		       retention_hours, cleanup_policy, messages_published, owner, created_at, updated_at
		FROM stream_topics %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.StreamTopic, 0)
	for rows.Next() {
		t, err := scanStreamTopic(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *t)
	}
	return items, total, rows.Err()
}

func (r *sqliteStreamingRepository) UpdateTopic(t *model.StreamTopic) error {
	t.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE stream_topics
		SET partitions = ?, retention_hours = ?, cleanup_policy = ?, updated_at = ?
		WHERE id = ?`,
		t.Partitions, t.RetentionHours, t.CleanupPolicy, t.UpdatedAt, t.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("stream topic not found: %s", t.ID)
	}
	return nil
}

func (r *sqliteStreamingRepository) IncrementTopicMessages(id string, count int64) error {
	res, err := r.db.Exec(`
		UPDATE stream_topics
		SET messages_published = messages_published + ?, updated_at = ?
		WHERE id = ?`, count, time.Now().UTC(), id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("stream topic not found: %s", id)
	}
	return nil
}

func (r *sqliteStreamingRepository) DeleteTopic(id string) error {
	res, err := r.db.Exec("DELETE FROM stream_topics WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("stream topic not found: %s", id)
	}
	return nil
}

func scanConsumerGroup(row interface{ Scan(...any) error }) (*model.StreamConsumerGroup, error) {
	var cg model.StreamConsumerGroup
	err := row.Scan(
		&cg.ID, &cg.WorkspaceID, &cg.TopicID, &cg.GroupName, &cg.ActiveMembers,
		&cg.CommittedOffset, &cg.CurrentLag, &cg.Status, &cg.CreatedAt, &cg.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &cg, nil
}

func (r *sqliteStreamingRepository) CreateConsumerGroup(cg *model.StreamConsumerGroup) error {
	_, err := r.db.Exec(`
		INSERT INTO stream_consumer_groups (
			id, workspace_id, topic_id, group_name, active_members,
			committed_offset, current_lag, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		cg.ID, cg.WorkspaceID, cg.TopicID, cg.GroupName, cg.ActiveMembers,
		cg.CommittedOffset, cg.CurrentLag, cg.Status, cg.CreatedAt, cg.UpdatedAt,
	)
	return err
}

func (r *sqliteStreamingRepository) GetConsumerGroupByID(id string) (*model.StreamConsumerGroup, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, topic_id, group_name, active_members,
		       committed_offset, current_lag, status, created_at, updated_at
		FROM stream_consumer_groups WHERE id = ?`, id)
	cg, err := scanConsumerGroup(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("consumer group not found: %s", id)
		}
		return nil, err
	}
	return cg, nil
}

func (r *sqliteStreamingRepository) ListConsumerGroups(filter model.StreamConsumerFilter) ([]model.StreamConsumerGroup, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.TopicID != "" {
		conds = append(conds, "topic_id = ?")
		args = append(args, filter.TopicID)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM stream_consumer_groups "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, topic_id, group_name, active_members,
		       committed_offset, current_lag, status, created_at, updated_at
		FROM stream_consumer_groups %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.StreamConsumerGroup, 0)
	for rows.Next() {
		cg, err := scanConsumerGroup(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *cg)
	}
	return items, total, rows.Err()
}

func (r *sqliteStreamingRepository) UpdateConsumerGroup(cg *model.StreamConsumerGroup) error {
	cg.UpdatedAt = time.Now().UTC()
	res, err := r.db.Exec(`
		UPDATE stream_consumer_groups
		SET active_members = ?, committed_offset = ?, current_lag = ?, status = ?, updated_at = ?
		WHERE id = ?`,
		cg.ActiveMembers, cg.CommittedOffset, cg.CurrentLag, cg.Status, cg.UpdatedAt, cg.ID,
	)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("consumer group not found: %s", cg.ID)
	}
	return nil
}

func (r *sqliteStreamingRepository) DeleteConsumerGroup(id string) error {
	res, err := r.db.Exec("DELETE FROM stream_consumer_groups WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("consumer group not found: %s", id)
	}
	return nil
}

func scanDLQMessage(row interface{ Scan(...any) error }) (*model.StreamDLQMessage, error) {
	var m model.StreamDLQMessage
	var pKey sql.NullString
	var repAt sql.NullTime
	err := row.Scan(
		&m.ID, &m.WorkspaceID, &m.TopicID, &m.ConsumerGroup, &pKey,
		&m.ErrorReason, &m.RetryCount, &m.Status, &m.CreatedAt, &repAt,
	)
	if err != nil {
		return nil, err
	}
	if pKey.Valid {
		m.PartitionKey = pKey.String
	}
	if repAt.Valid {
		t := repAt.Time
		m.ReplayedAt = &t
	}
	return &m, nil
}

func (r *sqliteStreamingRepository) CreateDLQMessage(m *model.StreamDLQMessage) error {
	_, err := r.db.Exec(`
		INSERT INTO stream_dlq_messages (
			id, workspace_id, topic_id, consumer_group, partition_key,
			error_reason, retry_count, status, created_at, replayed_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.ID, m.WorkspaceID, m.TopicID, m.ConsumerGroup, m.PartitionKey,
		m.ErrorReason, m.RetryCount, m.Status, m.CreatedAt, m.ReplayedAt,
	)
	return err
}

func (r *sqliteStreamingRepository) GetDLQMessageByID(id string) (*model.StreamDLQMessage, error) {
	row := r.db.QueryRow(`
		SELECT id, workspace_id, topic_id, consumer_group, partition_key,
		       error_reason, retry_count, status, created_at, replayed_at
		FROM stream_dlq_messages WHERE id = ?`, id)
	m, err := scanDLQMessage(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("DLQ message not found: %s", id)
		}
		return nil, err
	}
	return m, nil
}

func (r *sqliteStreamingRepository) ListDLQMessages(filter model.StreamDLQFilter) ([]model.StreamDLQMessage, int, error) {
	conds := []string{"1=1"}
	args := []any{}
	if filter.WorkspaceID != "" {
		conds = append(conds, "workspace_id = ?")
		args = append(args, filter.WorkspaceID)
	}
	if filter.TopicID != "" {
		conds = append(conds, "topic_id = ?")
		args = append(args, filter.TopicID)
	}
	if filter.ConsumerGroup != "" {
		conds = append(conds, "consumer_group = ?")
		args = append(args, filter.ConsumerGroup)
	}
	if filter.Status != "" {
		conds = append(conds, "status = ?")
		args = append(args, filter.Status)
	}
	where := "WHERE " + strings.Join(conds, " AND ")

	var total int
	if err := r.db.QueryRow("SELECT COUNT(*) FROM stream_dlq_messages "+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := fmt.Sprintf(`
		SELECT id, workspace_id, topic_id, consumer_group, partition_key,
		       error_reason, retry_count, status, created_at, replayed_at
		FROM stream_dlq_messages %s
		ORDER BY created_at DESC LIMIT ? OFFSET ?`, where)
	rows, err := r.db.Query(query, append(args, limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := make([]model.StreamDLQMessage, 0)
	for rows.Next() {
		m, err := scanDLQMessage(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, *m)
	}
	return items, total, rows.Err()
}

func (r *sqliteStreamingRepository) ReplayDLQMessage(id string, at time.Time) error {
	res, err := r.db.Exec(`
		UPDATE stream_dlq_messages
		SET status = ?, retry_count = retry_count + 1, replayed_at = ?
		WHERE id = ?`, model.DLQStatusReplayed, at, id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("DLQ message not found: %s", id)
	}
	return nil
}

func (r *sqliteStreamingRepository) DeleteDLQMessage(id string) error {
	res, err := r.db.Exec("DELETE FROM stream_dlq_messages WHERE id = ?", id)
	if err != nil {
		return err
	}
	if cnt, _ := res.RowsAffected(); cnt == 0 {
		return fmt.Errorf("DLQ message not found: %s", id)
	}
	return nil
}

func (r *sqliteStreamingRepository) GetStreamingAnalytics(workspaceID string) (*model.StreamingAnalytics, error) {
	a := &model.StreamingAnalytics{
		WorkspaceID:     workspaceID,
		BrokerBreakdown: make(map[string]int),
		EvaluatedAt:     time.Now().UTC(),
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM stream_topics WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalTopics)
	var sumParts sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(partitions) FROM stream_topics WHERE workspace_id = ?`, workspaceID).Scan(&sumParts)
	if sumParts.Valid {
		a.TotalPartitions = int(sumParts.Int64)
	}
	var sumMsgs sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(messages_published) FROM stream_topics WHERE workspace_id = ?`, workspaceID).Scan(&sumMsgs)
	if sumMsgs.Valid {
		a.TotalMessagesPub = sumMsgs.Int64
	}

	bRows, err := r.db.Query(`SELECT broker, COUNT(*) FROM stream_topics WHERE workspace_id = ? GROUP BY broker`, workspaceID)
	if err == nil {
		defer bRows.Close()
		for bRows.Next() {
			var br string
			var cnt int
			if err := bRows.Scan(&br, &cnt); err == nil {
				a.BrokerBreakdown[br] = cnt
			}
		}
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM stream_consumer_groups WHERE workspace_id = ?`, workspaceID).Scan(&a.TotalConsumerGroups)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM stream_consumer_groups WHERE workspace_id = ? AND status = 'lagging'`, workspaceID).Scan(&a.LaggingGroups)
	var sumLag sql.NullInt64
	_ = r.db.QueryRow(`SELECT SUM(current_lag) FROM stream_consumer_groups WHERE workspace_id = ?`, workspaceID).Scan(&sumLag)
	if sumLag.Valid {
		a.TotalConsumerLag = sumLag.Int64
	}

	_ = r.db.QueryRow(`SELECT COUNT(*) FROM stream_dlq_messages WHERE workspace_id = ? AND status = 'pending'`, workspaceID).Scan(&a.PendingDLQMessages)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM stream_dlq_messages WHERE workspace_id = ? AND status = 'replayed'`, workspaceID).Scan(&a.ReplayedDLQMessages)

	// Composite Streaming Health Score (0-100)
	score := 100.0
	score -= float64(a.LaggingGroups) * 15.0
	score -= float64(a.PendingDLQMessages) * 2.0
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	a.StreamingHealthScore = score
	return a, nil
}
