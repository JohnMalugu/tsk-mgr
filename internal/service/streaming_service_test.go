package service

import (
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupStreamingTestService(t *testing.T) StreamingService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewStreamingRepository(sqliteDB)
	return NewStreamingService(repo)
}

func TestStreaming_TopicsAndConsumerGroups(t *testing.T) {
	svc := setupStreamingTestService(t)

	// 1. Create topic
	topic, err := svc.CreateTopic(model.CreateStreamTopicRequest{
		WorkspaceID:       "ws_str",
		Name:              "orders.events.v1",
		Broker:            model.StreamBrokerKafka,
		Partitions:        12,
		ReplicationFactor: 3,
		RetentionHours:    336,
		Owner:             "orders-platform",
	})
	if err != nil || topic.Code == "" || topic.Partitions != 12 {
		t.Fatalf("CreateTopic failed: err=%v topic=%+v", err, topic)
	}

	// 2. Scale partitions & publish messages
	newParts := 24
	updated, err := svc.UpdateTopic(topic.ID, model.UpdateStreamTopicRequest{Partitions: &newParts})
	if err != nil || updated.Partitions != 24 {
		t.Fatalf("UpdateTopic failed: err=%v topic=%+v", err, updated)
	}
	pub, err := svc.RecordPublishedMessages(topic.ID, 5000)
	if err != nil || pub.MessagesPublished != 5000 {
		t.Fatalf("RecordPublishedMessages failed: err=%v topic=%+v", err, pub)
	}

	// 3. Register consumer group & update lag
	cg, err := svc.RegisterConsumerGroup(model.CreateConsumerGroupRequest{
		TopicID:         topic.ID,
		GroupName:       "billing-projector",
		ActiveMembers:   6,
		CommittedOffset: 4950,
		CurrentLag:      50,
	})
	if err != nil || cg.Status != model.ConsumerStatusStable {
		t.Fatalf("RegisterConsumerGroup failed: err=%v cg=%+v", err, cg)
	}

	highLag := int64(2500)
	lagging, err := svc.UpdateConsumerLag(cg.ID, model.UpdateConsumerLagRequest{CurrentLag: &highLag})
	if err != nil || lagging.Status != model.ConsumerStatusLagging {
		t.Fatalf("expected lagging status, got %+v (err=%v)", lagging, err)
	}

	zeroLag := int64(0)
	recovered, err := svc.UpdateConsumerLag(cg.ID, model.UpdateConsumerLagRequest{CurrentLag: &zeroLag})
	if err != nil || recovered.Status != model.ConsumerStatusStable {
		t.Fatalf("expected stable status after recovery, got %+v (err=%v)", recovered, err)
	}

	if err := svc.DeleteConsumerGroup(cg.ID); err != nil {
		t.Fatalf("DeleteConsumerGroup failed: %v", err)
	}
}
