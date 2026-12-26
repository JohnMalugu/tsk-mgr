package service

import (
	"sync"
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

func TestStreaming_DLQReplayAnalyticsAndConcurrency(t *testing.T) {
	svc := setupStreamingTestService(t)

	topic, err := svc.CreateTopic(model.CreateStreamTopicRequest{
		WorkspaceID: "ws_str2",
		Name:        "payments.settled.v2",
		Broker:      model.StreamBrokerRedpanda,
		Partitions:  8,
	})
	if err != nil {
		t.Fatalf("CreateTopic failed: %v", err)
	}

	if _, err := svc.RegisterConsumerGroup(model.CreateConsumerGroupRequest{
		TopicID:       topic.ID,
		GroupName:     "ledger-writer",
		ActiveMembers: 4,
		CurrentLag:    0,
	}); err != nil {
		t.Fatalf("RegisterConsumerGroup failed: %v", err)
	}

	// Concurrent message publishing + DLQ enqueue & replay
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.RecordPublishedMessages(topic.ID, 100); err != nil {
				errCh <- err
				return
			}
			msg, err := svc.EnqueueDLQ(model.EnqueueDLQRequest{
				TopicID:       topic.ID,
				ConsumerGroup: "ledger-writer",
				PartitionKey:  "acct-1",
				ErrorReason:   "downstream timeout",
			})
			if err != nil {
				errCh <- err
				return
			}
			if _, err := svc.ReplayDLQMessage(msg.ID); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent streaming error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_str2")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalTopics != 1 || analytics.TotalPartitions != 8 || analytics.TotalMessagesPub != 500 || analytics.ReplayedDLQMessages != 5 || analytics.PendingDLQMessages != 0 {
		t.Fatalf("unexpected streaming analytics: %+v", analytics)
	}
	if analytics.StreamingHealthScore != 100 {
		t.Fatalf("expected 100 StreamingHealthScore, got %v", analytics.StreamingHealthScore)
	}
}
