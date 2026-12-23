package service

import (
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupIAMTestService(t *testing.T) IAMService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })
	repo := repository.NewIAMRepository(sqliteDB)
	return NewIAMService(repo)
}

func TestIAM_RolesPoliciesAndAccessGrants(t *testing.T) {
	svc := setupIAMTestService(t)

	// 1. Create role
	mfa := true
	role, err := svc.CreateRole(model.CreateIAMRoleRequest{
		WorkspaceID:  "ws_iam",
		Name:         "Production Cluster Admin",
		Description:  "Break-glass admin for prod Kubernetes",
		RiskTier:     model.IAMRiskCritical,
		RequiresMFA:  &mfa,
		MaxSessionHr: 4,
		Owner:        "sec-eng",
	})
	if err != nil || role.Code == "" || !role.RequiresMFA {
		t.Fatalf("CreateRole failed: err=%v role=%+v", err, role)
	}

	// 2. Update role
	newName := "Production K8s Admin"
	updated, err := svc.UpdateRole(role.ID, model.UpdateIAMRoleRequest{Name: &newName})
	if err != nil || updated.Name != newName {
		t.Fatalf("UpdateRole failed: err=%v role=%+v", err, updated)
	}

	// 3. Attach policy
	pol, err := svc.AddPolicy(model.CreateIAMPolicyRequest{
		RoleID:    role.ID,
		Name:      "AllowPodExec",
		Effect:    model.IAMPolicyAllow,
		Resource:  "k8s:prod:pods/*",
		Action:    "pods:exec",
		Condition: "mfa == true",
	})
	if err != nil || pol.Effect != model.IAMPolicyAllow {
		t.Fatalf("AddPolicy failed: err=%v pol=%+v", err, pol)
	}
	policies, err := svc.ListPolicies(role.ID)
	if err != nil || len(policies) != 1 {
		t.Fatalf("ListPolicies unexpected: len=%d err=%v", len(policies), err)
	}

	// 4. Grant & revoke access
	grant, err := svc.GrantAccess(model.GrantAccessRequest{
		RoleID:    role.ID,
		Principal: "alice@corp.io",
		GrantedBy: "sec-lead",
		Reason:    "On-call rotation",
		TTLHours:  24,
	})
	if err != nil || grant.Status != model.IAMGrantActive || grant.ExpiresAt == nil {
		t.Fatalf("GrantAccess failed: err=%v grant=%+v", err, grant)
	}

	fetchedRole, err := svc.GetRole(role.ID)
	if err != nil || fetchedRole.GrantCount != 1 {
		t.Fatalf("expected grant_count=1, got %+v (err=%v)", fetchedRole, err)
	}

	revoked, err := svc.RevokeGrant(grant.ID)
	if err != nil || revoked.Status != model.IAMGrantRevoked || revoked.RevokedAt == nil {
		t.Fatalf("RevokeGrant failed: err=%v grant=%+v", err, revoked)
	}

	fetchedRole, _ = svc.GetRole(role.ID)
	if fetchedRole.GrantCount != 0 {
		t.Fatalf("expected grant_count=0 after revoke, got %d", fetchedRole.GrantCount)
	}

	if err := svc.DeletePolicy(pol.ID); err != nil {
		t.Fatalf("DeletePolicy failed: %v", err)
	}
}

func TestIAM_ReviewsPrivilegedSessionsAnalyticsAndConcurrency(t *testing.T) {
	svc := setupIAMTestService(t)

	mfa := true
	role, err := svc.CreateRole(model.CreateIAMRoleRequest{
		WorkspaceID:  "ws_zt",
		Name:         "DB Break-Glass",
		RiskTier:     model.IAMRiskCritical,
		RequiresMFA:  &mfa,
		MaxSessionHr: 2,
	})
	if err != nil {
		t.Fatalf("CreateRole failed: %v", err)
	}

	grant, err := svc.GrantAccess(model.GrantAccessRequest{
		RoleID:    role.ID,
		Principal: "bob@corp.io",
		GrantedBy: "admin",
	})
	if err != nil {
		t.Fatalf("GrantAccess failed: %v", err)
	}

	// Access review (revoking via review also revokes the underlying grant)
	rev, err := svc.CreateReview(model.CreateAccessReviewRequest{
		GrantID:  grant.ID,
		Reviewer: "ciso@corp.io",
		Notes:    "Q4 access certification",
	})
	if err != nil || rev.Status != model.IAMReviewPending {
		t.Fatalf("CreateReview failed: err=%v rev=%+v", err, rev)
	}
	decided, err := svc.DecideReview(rev.ID, model.DecideAccessReviewRequest{
		Status: model.IAMReviewRevoked,
		Notes:  "No longer needed",
	})
	if err != nil || decided.Status != model.IAMReviewRevoked || decided.ReviewedAt == nil {
		t.Fatalf("DecideReview failed: err=%v rev=%+v", err, decided)
	}
	revokedGrant, _ := svc.GetGrant(grant.ID)
	if revokedGrant.Status != model.IAMGrantRevoked {
		t.Fatalf("expected grant to be auto-revoked, got %s", revokedGrant.Status)
	}

	// MFA enforcement on privileged session
	if _, err := svc.StartSession(model.StartPrivilegedSessionRequest{
		RoleID:        role.ID,
		Principal:     "carol@corp.io",
		Justification: "Emergency fix",
		MFAVerified:   false,
	}); err == nil {
		t.Fatalf("expected MFA error when MFAVerified=false")
	}

	// Concurrent privileged sessions + termination
	var wg sync.WaitGroup
	errCh := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sess, err := svc.StartSession(model.StartPrivilegedSessionRequest{
				RoleID:        role.ID,
				Principal:     "carol@corp.io",
				Justification: "SEV-1 mitigation",
				TicketRef:     "INC-402",
				MFAVerified:   true,
				DurationMins:  30,
			})
			if err != nil {
				errCh <- err
				return
			}
			if _, err := svc.TerminateSession(sess.ID); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent session error: %v", err)
	}

	// Analytics
	analytics, err := svc.GetAnalytics("ws_zt")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalRoles != 1 || analytics.MFACoveragePct != 100 || analytics.CompletedReviews != 1 || analytics.TotalPrivilegedSessions != 5 || analytics.ActivePrivilegedSessions != 0 {
		t.Fatalf("unexpected IAM analytics: %+v", analytics)
	}
	if analytics.ZeroTrustPostureScore != 100 {
		t.Fatalf("expected 100 ZeroTrustPostureScore, got %v", analytics.ZeroTrustPostureScore)
	}

	if err := svc.DeleteReview(rev.ID); err != nil {
		t.Fatalf("DeleteReview failed: %v", err)
	}
}
