package service

import (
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
