package service

import (
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupSearchTestService(t *testing.T) SearchService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewSearchRepository(sqliteDB)
	return NewSearchService(repo)
}

func TestSearch_IndicesAliasesAndSynonyms(t *testing.T) {
	svc := setupSearchTestService(t)

	// 1. Validation
	if _, err := svc.CreateIndex(model.CreateSearchIndexRequest{WorkspaceID: "ws_src"}); err == nil {
		t.Fatal("expected validation error for missing index name")
	}

	// 2. Create index with defaults
	v1, err := svc.CreateIndex(model.CreateSearchIndexRequest{
		WorkspaceID: "ws_src",
		Name:        "tasks-v1",
		Owner:       "search-platform",
	})
	if err != nil || v1.Code == "" || v1.Engine != model.SearchEngineOpenSearch || v1.PrimaryShards != 5 || v1.Status != model.SearchIndexGreen {
		t.Fatalf("CreateIndex failed: err=%v idx=%+v", err, v1)
	}

	v2, err := svc.CreateIndex(model.CreateSearchIndexRequest{
		WorkspaceID:   "ws_src",
		Name:          "tasks-v2",
		Engine:        model.SearchEngineElasticsearch,
		PrimaryShards: 10,
		Replicas:      2,
	})
	if err != nil {
		t.Fatalf("CreateIndex v2 failed: %v", err)
	}

	// 3. Update index replicas and status
	replicas := 3
	yellow := model.SearchIndexYellow
	updated, err := svc.UpdateIndex(v1.ID, model.UpdateSearchIndexRequest{Replicas: &replicas, Status: &yellow})
	if err != nil || updated.Replicas != 3 || updated.Status != model.SearchIndexYellow {
		t.Fatalf("UpdateIndex failed: err=%v idx=%+v", err, updated)
	}

	items, total, err := svc.ListIndices(model.SearchIndexFilter{WorkspaceID: "ws_src", Search: "tasks"})
	if err != nil || total != 2 || len(items) != 2 {
		t.Fatalf("ListIndices failed: err=%v total=%d", err, total)
	}

	// 4. Alias create and atomic swap
	alias, err := svc.CreateAlias(model.CreateSearchAliasRequest{IndexID: v1.ID, AliasName: "tasks", IsWriteIdx: true})
	if err != nil || alias.WorkspaceID != "ws_src" || alias.IndexID != v1.ID {
		t.Fatalf("CreateAlias failed: err=%v alias=%+v", err, alias)
	}
	swapped, err := svc.SwapAlias(alias.ID, v2.ID)
	if err != nil || swapped.IndexID != v2.ID {
		t.Fatalf("SwapAlias failed: err=%v alias=%+v", err, swapped)
	}
	if _, err := svc.SwapAlias(alias.ID, "srci_missing"); err == nil {
		t.Fatal("expected error swapping alias to a missing index")
	}

	// 5. Synonyms
	syn, err := svc.AddSynonym(model.CreateSearchSynonymRequest{IndexID: v2.ID, SourceTerm: "bug", Synonyms: "defect,issue"})
	if err != nil || syn.RuleType != "equivalent" || !syn.Enabled {
		t.Fatalf("AddSynonym failed: err=%v syn=%+v", err, syn)
	}
	syns, err := svc.ListSynonyms(v2.ID)
	if err != nil || len(syns) != 1 {
		t.Fatalf("ListSynonyms failed: err=%v syns=%+v", err, syns)
	}
	if err := svc.DeleteSynonym(syn.ID); err != nil {
		t.Fatalf("DeleteSynonym failed: %v", err)
	}
	if err := svc.DeleteAlias(alias.ID); err != nil {
		t.Fatalf("DeleteAlias failed: %v", err)
	}
}

func TestSearch_ReindexProfilesAnalyticsAndConcurrency(t *testing.T) {
	svc := setupSearchTestService(t)

	src, err := svc.CreateIndex(model.CreateSearchIndexRequest{WorkspaceID: "ws_src2", Name: "docs-v1", DocCount: 800, SizeMB: 120})
	if err != nil {
		t.Fatalf("CreateIndex src failed: %v", err)
	}
	dst, err := svc.CreateIndex(model.CreateSearchIndexRequest{WorkspaceID: "ws_src2", Name: "docs-v2", Engine: model.SearchEngineTypesense, SizeMB: 80})
	if err != nil {
		t.Fatalf("CreateIndex dst failed: %v", err)
	}

	// 1. Reindex validation and lifecycle
	if _, err := svc.StartReindex(model.StartReindexJobRequest{SourceIndexID: src.ID, TargetIndexID: src.ID}); err == nil {
		t.Fatal("expected error when source and target indices match")
	}
	job, err := svc.StartReindex(model.StartReindexJobRequest{SourceIndexID: src.ID, TargetIndexID: dst.ID})
	if err != nil || job.Status != model.ReindexStatusRunning || job.WorkspaceID != "ws_src2" || job.RequestedBy != "search-ops" {
		t.Fatalf("StartReindex failed: err=%v job=%+v", err, job)
	}
	done, err := svc.CompleteReindex(job.ID, model.CompleteReindexJobRequest{DocsMigrated: 1000, DurationSeconds: 42})
	if err != nil || done.Status != model.ReindexStatusCompleted || done.CompletedAt == nil {
		t.Fatalf("CompleteReindex failed: err=%v job=%+v", err, done)
	}
	target, err := svc.GetIndex(dst.ID)
	if err != nil || target.DocCount != 1000 {
		t.Fatalf("expected target doc_count 1000 after reindex, got %+v (err=%v)", target, err)
	}

	// 2. Concurrent query profile recording
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.RecordQueryProfile(model.RecordQueryProfileRequest{
				IndexID:        dst.ID,
				QueryPattern:   "title:* AND status:open",
				AvgLatencyMs:   12,
				P95LatencyMs:   40,
				ZeroResultRate: 0.1,
				ClickThruRate:  0.5,
				SampleCount:    200,
			}); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent search profiling error: %v", err)
	}

	profiles, total, err := svc.ListQueryProfiles(model.SearchQueryProfileFilter{WorkspaceID: "ws_src2", IndexID: dst.ID})
	if err != nil || total != 5 || len(profiles) != 5 {
		t.Fatalf("ListQueryProfiles failed: err=%v total=%d", err, total)
	}

	// 3. Analytics with all-green indices
	a, err := svc.GetAnalytics("ws_src2")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if a.TotalIndices != 2 || a.GreenIndices != 2 || a.TotalDocs != 1800 || a.TotalReindexJobs != 1 || a.CompletedReindexes != 1 {
		t.Fatalf("unexpected search analytics: %+v", a)
	}
	if a.AvgQueryP95Ms != 40 || a.EngineBreakdown["typesense"] != 1 || a.SearchHealthScore != 100 {
		t.Fatalf("unexpected search analytics KPIs: %+v", a)
	}

	// 4. A red index drags the health score down
	red := model.SearchIndexRed
	if _, err := svc.UpdateIndex(src.ID, model.UpdateSearchIndexRequest{Status: &red}); err != nil {
		t.Fatalf("UpdateIndex failed: %v", err)
	}
	a, err = svc.GetAnalytics("ws_src2")
	if err != nil || a.RedIndices != 1 || a.SearchHealthScore != 30 {
		t.Fatalf("expected 30 SearchHealthScore with one red index, got %+v (err=%v)", a, err)
	}
}
