package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupSupplyChainTestService(t *testing.T) SupplyChainService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewSupplyChainRepository(sqliteDB)
	return NewSupplyChainService(repo)
}

func TestSupplyChain_ArtifactsSBOMsAttestationsViolationsAndAnalytics(t *testing.T) {
	svc := setupSupplyChainTestService(t)

	// 1. Register an unsigned container image artifact (SLSA Level 3)
	art, err := svc.CreateArtifact(model.CreateSupplyChainArtifactRequest{
		WorkspaceID:  "ws_sc",
		Name:         "ghcr.io/org/checkout-api",
		Version:      "v2.4.1",
		ArtifactType: model.SCArtifactContainerImage,
		RegistryURL:  "ghcr.io/org",
		Signed:       false,
		SLSALevel:    3,
		Owner:        "release-eng",
	})
	if err != nil {
		t.Fatalf("CreateArtifact failed: %v", err)
	}
	if art.Signed || art.SLSALevel != 3 {
		t.Fatalf("unexpected artifact: %+v", art)
	}

	// 2. Attach CycloneDX SBOM
	sbom, err := svc.CreateSBOM(model.CreateSBOMDocumentRequest{
		WorkspaceID:      "ws_sc",
		ArtifactID:       art.ID,
		Format:           model.SBOMFormatCycloneDX,
		SpecVersion:      "1.5",
		PackageCount:     142,
		LicenseRiskCount: 0,
		GeneratedBy:      "syft",
	})
	if err != nil || sbom.PackageCount != 142 {
		t.Fatalf("CreateSBOM failed: err=%v sbom=%+v", err, sbom)
	}

	// 3. Attach and verify SLSA v1 provenance attestation -> auto-promotes artifact Signed=true
	att, err := svc.CreateAttestation(model.CreateAttestationRequest{
		WorkspaceID:   "ws_sc",
		ArtifactID:    art.ID,
		BuilderID:     "https://github.com/slsa-framework/slsa-github-generator",
		SourceRepo:    "https://github.com/org/checkout-api",
		SourceCommit:  "abc123def456",
		PredicateType: model.PredicateSLSAV1,
	})
	if err != nil || att.Verified {
		t.Fatalf("CreateAttestation failed: err=%v att=%+v", err, att)
	}

	att, err = svc.VerifyAttestation(att.ID)
	if err != nil || !att.Verified || att.VerifiedAt == nil {
		t.Fatalf("VerifyAttestation failed: err=%v att=%+v", err, att)
	}

	reloadedArt, err := svc.GetArtifact(art.ID)
	if err != nil || !reloadedArt.Signed {
		t.Fatalf("expected artifact Signed=true after attestation verification, got err=%v signed=%v", err, reloadedArt.Signed)
	}

	// 4. Create supply-chain policy, log violation, and remediate it
	pol, err := svc.CreatePolicy(model.CreateSupplyChainPolicyRequest{
		WorkspaceID: "ws_sc",
		Name:        "Block Critical CVEs",
		PolicyType:  model.SCPolicyCVSSThreshold,
		RuleExpr:    "cvss_score >= 9.0",
		Enforcement: model.SCEnforceBlock,
	})
	if err != nil {
		t.Fatalf("CreatePolicy failed: %v", err)
	}

	viol, err := svc.CreateViolation(model.CreateSupplyChainViolationRequest{
		WorkspaceID: "ws_sc",
		ArtifactID:  art.ID,
		PolicyID:    pol.ID,
		Severity:    "critical",
		PackageName: "openssl@3.0.1",
		Description: "CVE-2026-0001 critical buffer overflow",
	})
	if err != nil || viol.Status != model.SCViolationOpen {
		t.Fatalf("CreateViolation failed: err=%v viol=%+v", err, viol)
	}

	viol, err = svc.ResolveViolation(viol.ID, model.ResolveSupplyChainViolationRequest{
		Status:     model.SCViolationRemediated,
		Resolution: "Upgraded base image to distroless with patched openssl",
	})
	if err != nil || viol.Status != model.SCViolationRemediated || viol.ResolvedAt == nil {
		t.Fatalf("ResolveViolation failed: err=%v viol=%+v", err, viol)
	}

	// 5. Verify executive analytics & SupplyChainTrustIndex
	analytics, err := svc.GetAnalytics("ws_sc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalArtifacts != 1 || analytics.SignedCoveragePct != 100 || analytics.TotalTrackedPackages != 142 {
		t.Fatalf("unexpected artifact/SBOM analytics: %+v", analytics)
	}
	if analytics.VerifiedAttestations != 1 || analytics.ActivePolicies != 1 || analytics.OpenViolations != 0 || analytics.RemediatedViolations != 1 {
		t.Fatalf("unexpected attestation/policy/violation analytics: %+v", analytics)
	}
	// 100% signed (50) + SLSA 3/4 (22.5) + 0 open violations (20) = 92.5
	if analytics.SupplyChainTrustIndex != 92.5 {
		t.Fatalf("expected trust index 92.5, got %.2f", analytics.SupplyChainTrustIndex)
	}
}

func TestSupplyChain_Concurrency(t *testing.T) {
	svc := setupSupplyChainTestService(t)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateArtifact(model.CreateSupplyChainArtifactRequest{
				WorkspaceID: "ws_sc_conc",
				Name:        fmt.Sprintf("ghcr.io/org/svc-%d", idx),
				Version:     "v1.0.0",
				Signed:      true,
				SLSALevel:   4,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreatePolicy(model.CreateSupplyChainPolicyRequest{
				WorkspaceID: "ws_sc_conc",
				Name:        fmt.Sprintf("Policy %d", idx),
				RuleExpr:    "slsa_level >= 3",
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent supply chain error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_sc_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalArtifacts != 10 || analytics.ActivePolicies != 10 || analytics.SupplyChainTrustIndex != 100 {
		t.Fatalf("expected 10 artifacts, 10 policies, trust=100; got %+v", analytics)
	}
}
