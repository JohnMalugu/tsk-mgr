package service

import (
	"fmt"
	"sync"
	"testing"

	"github.com/JohnMalugu/tsk-mgr-api/internal/db"
	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
)

func setupSecretsTestService(t *testing.T) SecretsService {
	t.Helper()
	sqliteDB, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB failed: %v", err)
	}
	sqliteDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqliteDB.Close() })

	repo := repository.NewSecretsRepository(sqliteDB)
	return NewSecretsService(repo)
}

func TestSecrets_LifecycleRotationCertificatesAndAnalytics(t *testing.T) {
	svc := setupSecretsTestService(t)

	// 1. Create a managed secret
	sec, err := svc.CreateSecret(model.CreateSecretRequest{
		WorkspaceID:          "ws_sec",
		Path:                 "/prod/payments/stripe_api_key",
		Name:                 "Stripe Live Secret",
		SecretType:           model.SecretTypeAPICredential,
		Environment:          "prod",
		Value:                "sk_live_initial_value_12345",
		RotationIntervalDays: 60,
		Owner:                "secops",
		Actor:                "alice",
	})
	if err != nil {
		t.Fatalf("CreateSecret failed: %v", err)
	}
	if sec.CurrentVersion != 1 || sec.ChecksumSHA256 == "" {
		t.Fatalf("expected v1 with SHA-256 checksum, got v%d checksum=%s", sec.CurrentVersion, sec.ChecksumSHA256)
	}
	v1Checksum := sec.ChecksumSHA256

	// 2. Rotate secret -> v2 with new checksum and version history
	rotated, err := svc.RotateSecret(sec.ID, model.RotateSecretRequest{
		NewValue:   "sk_live_rotated_value_67890",
		RotatedBy:  "bob",
		ChangeNote: "scheduled 60-day rotation",
	})
	if err != nil {
		t.Fatalf("RotateSecret failed: %v", err)
	}
	if rotated.CurrentVersion != 2 || rotated.ChecksumSHA256 == v1Checksum {
		t.Fatalf("expected v2 with updated checksum, got v%d", rotated.CurrentVersion)
	}

	versions, err := svc.ListSecretVersions(sec.ID)
	if err != nil {
		t.Fatalf("ListSecretVersions failed: %v", err)
	}
	if len(versions) != 2 || versions[0].VersionNumber != 2 {
		t.Fatalf("expected 2 versions with latest v2, got %+v", versions)
	}

	// 3. Register an expiring-soon TLS certificate (15 days) and then renew it (+180 days)
	cert, err := svc.CreateCertificate(model.CreateCertificateRequest{
		WorkspaceID: "ws_sec",
		Domain:      "api.example.com",
		Issuer:      "Let's Encrypt R3",
		KeyAlgo:     "ECDSA-P256",
		AutoRenew:   true,
		ValidDays:   15,
		Owner:       "infra-team",
		Actor:       "alice",
	})
	if err != nil {
		t.Fatalf("CreateCertificate failed: %v", err)
	}
	if cert.Status != model.CertStatusExpiringSoon {
		t.Fatalf("expected expiring_soon for 15-day cert, got %s", cert.Status)
	}

	renewed, err := svc.RenewCertificate(cert.ID, model.RenewCertificateRequest{
		ValidDays: 180,
		Actor:     "certbot",
	})
	if err != nil {
		t.Fatalf("RenewCertificate failed: %v", err)
	}
	if renewed.Status != model.CertStatusActive {
		t.Fatalf("expected active status after 180-day renewal, got %s", renewed.Status)
	}

	// 4. Revoke secret and ensure rotation of revoked secret is blocked
	revoked, err := svc.RevokeSecret(sec.ID, "secops-admin")
	if err != nil {
		t.Fatalf("RevokeSecret failed: %v", err)
	}
	if revoked.Status != model.SecretStatusRevoked {
		t.Fatalf("expected revoked status, got %s", revoked.Status)
	}
	if _, err := svc.RotateSecret(sec.ID, model.RotateSecretRequest{NewValue: "should_fail"}); err == nil {
		t.Fatalf("expected error when rotating a revoked secret")
	}

	// 5. Verify access audit logs and analytics
	logs, totalLogs, err := svc.ListAccessLogs(model.SecretAccessLogFilter{WorkspaceID: "ws_sec"})
	if err != nil {
		t.Fatalf("ListAccessLogs failed: %v", err)
	}
	if totalLogs < 5 || len(logs) < 5 {
		t.Fatalf("expected at least 5 audit events, got %d", totalLogs)
	}

	analytics, err := svc.GetAnalytics("ws_sec")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalSecrets != 1 || analytics.RevokedSecrets != 1 || analytics.TotalCertificates != 1 {
		t.Fatalf("unexpected analytics counts: %+v", analytics)
	}
	if analytics.SecretsHygieneScore != 100 {
		t.Fatalf("expected hygiene score 100 after cert renewal, got %.2f", analytics.SecretsHygieneScore)
	}
}

func TestSecrets_Concurrency(t *testing.T) {
	svc := setupSecretsTestService(t)

	var wg sync.WaitGroup
	errs := make(chan error, 20)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := svc.CreateSecret(model.CreateSecretRequest{
				WorkspaceID: "ws_sec_conc",
				Path:        fmt.Sprintf("/prod/svc_%d/token", idx),
				Name:        fmt.Sprintf("Service Token %d", idx),
				Value:       fmt.Sprintf("tok_secret_%d", idx),
				Owner:       "platform",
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
			_, err := svc.CreateCertificate(model.CreateCertificateRequest{
				WorkspaceID: "ws_sec_conc",
				Domain:      fmt.Sprintf("svc-%d.internal.example.com", idx),
				Issuer:      "Internal Root CA",
				ValidDays:   90,
			})
			if err != nil {
				errs <- err
			}
		}(i)
	}

	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent secrets vault error: %v", err)
	}

	analytics, err := svc.GetAnalytics("ws_sec_conc")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if analytics.TotalSecrets != 10 || analytics.TotalCertificates != 10 {
		t.Fatalf("expected 10 secrets and 10 certs, got %d secrets and %d certs", analytics.TotalSecrets, analytics.TotalCertificates)
	}
}
