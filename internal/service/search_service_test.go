package service

import (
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
