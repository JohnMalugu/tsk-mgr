package service

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/JohnMalugu/tsk-mgr-api/internal/model"
	"github.com/JohnMalugu/tsk-mgr-api/internal/repository"
	"github.com/google/uuid"
)

// SecretsService defines business logic for enterprise secrets vault, rotation, and TLS certificates
type SecretsService interface {
	CreateSecret(req model.CreateSecretRequest) (*model.ManagedSecret, error)
	GetSecret(id string, actor string) (*model.ManagedSecret, error)
	ListSecrets(filter model.ManagedSecretFilter) ([]model.ManagedSecret, int, error)
	UpdateSecret(id string, req model.UpdateSecretRequest) (*model.ManagedSecret, error)
	DeleteSecret(id string) error

	RotateSecret(id string, req model.RotateSecretRequest) (*model.ManagedSecret, error)
	RevokeSecret(id string, actor string) (*model.ManagedSecret, error)
	ListSecretVersions(secretID string) ([]model.SecretVersion, error)
}

type secretsService struct {
	repo repository.SecretsRepository
}

// NewSecretsService creates a new SecretsService
func NewSecretsService(repo repository.SecretsRepository) SecretsService {
	return &secretsService{repo: repo}
}

func sha256Hex(val string) string {
	sum := sha256.Sum256([]byte(val))
	return hex.EncodeToString(sum[:])
}

func (s *secretsService) audit(wsID, resourceID string, action model.SecretAccessAction, actor, detail string) {
	if actor == "" {
		actor = "system"
	}
	_ = s.repo.RecordAccessLog(&model.SecretAccessLog{
		ID:          "slog_" + uuid.New().String(),
		WorkspaceID: wsID,
		ResourceID:  resourceID,
		Action:      action,
		Actor:       actor,
		Detail:      detail,
		OccurredAt:  time.Now().UTC(),
	})
}

func (s *secretsService) CreateSecret(req model.CreateSecretRequest) (*model.ManagedSecret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	ws := req.WorkspaceID
	if ws == "" {
		ws = "ws_1"
	}
	path := strings.TrimSpace(req.Path)
	if path == "" {
		path = "/secrets/" + strings.ToLower(uuid.New().String()[:8])
	}
	secType := req.SecretType
	if secType == "" {
		secType = model.SecretTypeGeneric
	}
	env := strings.TrimSpace(req.Environment)
	if env == "" {
		env = "prod"
	}
	interval := req.RotationIntervalDays
	if interval == 0 {
		interval = 90
	}

	checksum := sha256Hex(req.Value)
	nextRot := now.AddDate(0, 0, interval)

	sec := &model.ManagedSecret{
		ID:                   "sec_" + uuid.New().String(),
		WorkspaceID:          ws,
		Path:                 path,
		Name:                 strings.TrimSpace(req.Name),
		Description:          req.Description,
		SecretType:           secType,
		Environment:          env,
		CurrentVersion:       1,
		ChecksumSHA256:       checksum,
		RotationIntervalDays: interval,
		LastRotatedAt:        &now,
		NextRotationAt:       &nextRot,
		Status:               model.SecretStatusActive,
		Owner:                req.Owner,
		CreatedAt:            now,
		UpdatedAt:            now,
	}

	if err := s.repo.CreateSecret(sec); err != nil {
		return nil, err
	}

	actor := req.Actor
	if actor == "" {
		actor = req.Owner
	}
	_ = s.repo.CreateSecretVersion(&model.SecretVersion{
		ID:             "sver_" + uuid.New().String(),
		WorkspaceID:    ws,
		SecretID:       sec.ID,
		VersionNumber:  1,
		ChecksumSHA256: checksum,
		RotatedBy:      actor,
		ChangeNote:     "initial version",
		CreatedAt:      now,
	})

	s.audit(ws, sec.ID, model.SecretActionCreate, actor, fmt.Sprintf("created secret %s v1", sec.Path))
	return sec, nil
}

func (s *secretsService) GetSecret(id string, actor string) (*model.ManagedSecret, error) {
	sec, err := s.repo.GetSecretByID(id)
	if err != nil {
		return nil, err
	}
	s.audit(sec.WorkspaceID, sec.ID, model.SecretActionRead, actor, fmt.Sprintf("read metadata for %s v%d", sec.Path, sec.CurrentVersion))
	return sec, nil
}

func (s *secretsService) ListSecrets(filter model.ManagedSecretFilter) ([]model.ManagedSecret, int, error) {
	return s.repo.ListSecrets(filter)
}

func (s *secretsService) UpdateSecret(id string, req model.UpdateSecretRequest) (*model.ManagedSecret, error) {
	sec, err := s.repo.GetSecretByID(id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		sec.Name = strings.TrimSpace(*req.Name)
	}
	if req.Description != nil {
		sec.Description = *req.Description
	}
	if req.Environment != nil {
		sec.Environment = strings.TrimSpace(*req.Environment)
	}
	if req.RotationIntervalDays != nil && *req.RotationIntervalDays > 0 {
		sec.RotationIntervalDays = *req.RotationIntervalDays
		base := sec.CreatedAt
		if sec.LastRotatedAt != nil {
			base = *sec.LastRotatedAt
		}
		next := base.AddDate(0, 0, sec.RotationIntervalDays)
		sec.NextRotationAt = &next
	}
	if req.Status != nil {
		sec.Status = *req.Status
	}
	if req.Owner != nil {
		sec.Owner = *req.Owner
	}

	if err := s.repo.UpdateSecret(sec); err != nil {
		return nil, err
	}
	return sec, nil
}

func (s *secretsService) DeleteSecret(id string) error {
	return s.repo.DeleteSecret(id)
}

func (s *secretsService) RotateSecret(id string, req model.RotateSecretRequest) (*model.ManagedSecret, error) {
	if err := req.Validate(); err != nil {
		return nil, err
	}
	sec, err := s.repo.GetSecretByID(id)
	if err != nil {
		return nil, err
	}
	if sec.Status == model.SecretStatusRevoked {
		return nil, fmt.Errorf("cannot rotate a revoked secret: %s", id)
	}

	now := time.Now().UTC()
	checksum := sha256Hex(req.NewValue)
	sec.CurrentVersion++
	sec.ChecksumSHA256 = checksum
	sec.LastRotatedAt = &now
	interval := sec.RotationIntervalDays
	if interval <= 0 {
		interval = 90
	}
	nextRot := now.AddDate(0, 0, interval)
	sec.NextRotationAt = &nextRot
	sec.Status = model.SecretStatusActive

	if err := s.repo.UpdateSecret(sec); err != nil {
		return nil, err
	}

	actor := req.RotatedBy
	if actor == "" {
		actor = "system"
	}
	_ = s.repo.CreateSecretVersion(&model.SecretVersion{
		ID:             "sver_" + uuid.New().String(),
		WorkspaceID:    sec.WorkspaceID,
		SecretID:       sec.ID,
		VersionNumber:  sec.CurrentVersion,
		ChecksumSHA256: checksum,
		RotatedBy:      actor,
		ChangeNote:     req.ChangeNote,
		CreatedAt:      now,
	})

	s.audit(sec.WorkspaceID, sec.ID, model.SecretActionRotate, actor, fmt.Sprintf("rotated %s to v%d", sec.Path, sec.CurrentVersion))
	return sec, nil
}

func (s *secretsService) RevokeSecret(id string, actor string) (*model.ManagedSecret, error) {
	sec, err := s.repo.GetSecretByID(id)
	if err != nil {
		return nil, err
	}
	sec.Status = model.SecretStatusRevoked
	if err := s.repo.UpdateSecret(sec); err != nil {
		return nil, err
	}
	s.audit(sec.WorkspaceID, sec.ID, model.SecretActionRevoke, actor, fmt.Sprintf("revoked secret %s", sec.Path))
	return sec, nil
}

func (s *secretsService) ListSecretVersions(secretID string) ([]model.SecretVersion, error) {
	return s.repo.ListSecretVersions(secretID)
}
