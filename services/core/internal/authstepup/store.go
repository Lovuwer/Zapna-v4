package authstepup

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

var (
	ErrDeviceBindingNotFound        = errors.New("authstepup device binding not found")
	ErrUnsafeDeviceStatusTransition = errors.New("authstepup unsafe device status transition")
)

const (
	ActorStatusActive        = "active"
	DeviceStatusActive       = "active"
	DeviceStatusRotated      = "rotated"
	DeviceStatusLost         = "lost"
	DeviceStatusRevoked      = "revoked"
	DeviceStatusRiskLocked   = "risk_locked"
	AttestationStatusFailed  = "failed"
	StoreCapabilityVersionV1 = "v2-026-db"
)

type StoreQueries interface {
	GetAuthActorIdentityByKratosHash(context.Context, []byte) (db.AuthActorIdentity, error)
	ListActiveActorCapabilities(context.Context, db.ListActiveActorCapabilitiesParams) ([]db.AuthActorCapability, error)
	HasExactActiveCapability(context.Context, db.HasExactActiveCapabilityParams) (bool, error)
	HasCaseActiveCapability(context.Context, db.HasCaseActiveCapabilityParams) (bool, error)
	GetActiveDeviceBinding(context.Context, db.GetActiveDeviceBindingParams) (db.AuthDeviceBinding, error)
	UpdateDeviceBindingStatus(context.Context, db.UpdateDeviceBindingStatusParams) (int64, error)
	ListAuthStepUpActions(context.Context) ([]db.AuthStepUpAction, error)
	GetAuthStepUpAction(context.Context, string) (db.AuthStepUpAction, error)
	ListAuthStepUpActionsByRoutePattern(context.Context, string) ([]db.AuthStepUpAction, error)
	GetAuthStepUpRegistryVersion(context.Context) (int32, error)
}

type Store struct {
	queries StoreQueries
	now     func() time.Time
}

func NewStore(conn any) *Store {
	return NewStoreWithQueries(db.New(conn))
}

func NewStoreWithQueries(queries StoreQueries) *Store {
	return &Store{queries: queries, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Store) LookupActiveActorByKratosIdentityHash(ctx context.Context, kratosIdentityIDHash []byte) (ActorBinding, AuthorizationDecision, error) {
	if err := validateRequiredDigest("kratos_identity_id_hash", kratosIdentityIDHash); err != nil {
		return ActorBinding{}, denyAuthorization(CodeIdentitySessionInvalid, DenialReasonIdentityUnsafe, AuditEventIdentityAdapterDenied, map[string]any{
			"identity_hash_valid": false,
		}), nil
	}

	row, err := s.queries.GetAuthActorIdentityByKratosHash(ctx, kratosIdentityIDHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return ActorBinding{}, denyAuthorization(CodeIdentitySessionInvalid, DenialReasonIdentityUnsafe, AuditEventIdentityAdapterDenied, map[string]any{
			"actor_mapping": "missing",
		}), nil
	}
	if err != nil {
		return ActorBinding{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventIdentityAdapterDenied, map[string]any{
			"actor_mapping": "unavailable",
		}), err
	}
	if row.Status != ActorStatusActive {
		return ActorBinding{}, denyAuthorization(CodePermissionDenied, DenialReasonIdentityUnsafe, AuditEventIdentityAdapterDenied, map[string]any{
			"actor_status": row.Status,
		}), nil
	}

	actorType := ActorType(row.ActorType)
	if actorType != ActorTypeCustomer && actorType != ActorTypeTenantMember && actorType != ActorTypePlatformMember && actorType != ActorTypeService {
		return ActorBinding{}, denyAuthorization(CodePermissionDenied, DenialReasonIdentityUnsafe, AuditEventIdentityAdapterDenied, map[string]any{
			"actor_type": "unsupported",
		}), nil
	}

	return ActorBinding{ActorID: row.ActorID, ActorType: actorType}, allowAuthorization(AuditEventIdentityAdapterValidated, map[string]any{
		"actor_type": actorType,
	}), nil
}

func (s *Store) CurrentCapabilitySnapshot(ctx context.Context, actor ActorBinding, tenantID string) (CapabilitySnapshot, error) {
	params := db.ListActiveActorCapabilitiesParams{
		ActorID:  actor.ActorID,
		TenantID: sql.NullString{String: tenantID, Valid: tenantID != ""},
		NowAt:    s.now(),
	}
	rows, err := s.queries.ListActiveActorCapabilities(ctx, params)
	if err != nil {
		return CapabilitySnapshot{}, err
	}

	capabilities := make([]string, 0, len(rows))
	var expiresAt time.Time
	for _, row := range rows {
		if row.CaseID.Valid {
			continue
		}
		capabilities = append(capabilities, row.Capability)
		if row.ExpiresAt.Valid && (expiresAt.IsZero() || row.ExpiresAt.Time.Before(expiresAt)) {
			expiresAt = row.ExpiresAt.Time
		}
	}

	return CapabilitySnapshot{
		ActorID:      actor.ActorID,
		ActorType:    actor.ActorType,
		TenantID:     tenantID,
		Version:      StoreCapabilityVersionV1,
		Capabilities: capabilities,
		LoadedAt:     params.NowAt,
		ExpiresAt:    expiresAt,
	}, nil
}

func (s *Store) LookupTenantCapability(ctx context.Context, actor ActorBinding, tenantID string, capability string) (AuthorizationDecision, error) {
	if tenantID == "" || capability == "" {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
			"tenant_id":  tenantID != "",
		}), nil
	}

	allowed, err := s.queries.HasExactActiveCapability(ctx, db.HasExactActiveCapabilityParams{
		ActorID:    actor.ActorID,
		Capability: capability,
		TenantID:   tenantID,
		NowAt:      s.now(),
	})
	if err != nil {
		return denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), err
	}
	if !allowed {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{"capability": capability}), nil
}

func (s *Store) LookupCaseCapability(ctx context.Context, actor ActorBinding, caseID string, capability string) (AuthorizationDecision, error) {
	if caseID == "" {
		return denyAuthorization(CodeCaseRequired, DenialReasonCaseRequired, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}
	if capability == "" {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}

	allowed, err := s.queries.HasCaseActiveCapability(ctx, db.HasCaseActiveCapabilityParams{
		ActorID:    actor.ActorID,
		Capability: capability,
		CaseID:     caseID,
		NowAt:      s.now(),
	})
	if err != nil {
		return denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), err
	}
	if !allowed {
		return denyAuthorization(CodePermissionDenied, DenialReasonCapabilityMissing, AuditEventCapabilityDenied, map[string]any{
			"capability": capability,
		}), nil
	}
	return allowAuthorization(AuditEventCapabilityAllowed, map[string]any{"capability": capability}), nil
}

func (s *Store) RequireExactCapability(ctx context.Context, snapshot CapabilitySnapshot, capability string) (AuthorizationDecision, error) {
	return snapshot.RequireExactCapability(capability), nil
}

func (s *Store) LookupActiveDevice(ctx context.Context, actor ActorBinding, tenantID string, proof DeviceBindingProof) (DevicePosture, AuthorizationDecision, error) {
	deviceBindingID := strings.TrimSpace(proof.DeviceBindingID)
	if deviceBindingID == "" {
		return DevicePosture{}, denyDevice("missing"), nil
	}
	if actor.ActorType == ActorTypeTenantMember && tenantID == "" {
		return DevicePosture{DeviceBindingID: deviceBindingID, Revoked: true}, denyDevice("tenant_required"), nil
	}

	row, err := s.queries.GetActiveDeviceBinding(ctx, db.GetActiveDeviceBindingParams{
		ID:       deviceBindingID,
		ActorID:  actor.ActorID,
		TenantID: sql.NullString{String: tenantID, Valid: tenantID != ""},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return DevicePosture{DeviceBindingID: deviceBindingID, Revoked: true}, denyDevice("not_active"), nil
	}
	if err != nil {
		return DevicePosture{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventProtectedActionDenied, map[string]any{
			"device_posture": "unavailable",
		}), err
	}
	if row.Status != DeviceStatusActive || row.AttestationStatus == AttestationStatusFailed {
		return DevicePosture{DeviceBindingID: row.ID, Revoked: true}, denyDevice("risk_locked"), nil
	}
	if !proof.matchesStoredSecretHash(row.BindingSecretHash) {
		return DevicePosture{DeviceBindingID: row.ID, Revoked: true}, denyDevice("proof_mismatch"), nil
	}
	return DevicePosture{
			DeviceBindingID: row.ID,
			ClientSurface:   strings.TrimSpace(row.ClientSurface),
			Trusted:         true,
		}, allowAuthorization(AuditEventProtectedActionAllowed, map[string]any{
			"device_posture": "active",
		}), nil
}

func (s *Store) UpdateDeviceStatus(ctx context.Context, actor ActorBinding, tenantID string, deviceBindingID string, status string, lastSeenAt time.Time) error {
	if !safeDeviceStatusTransitionTarget(status) {
		return ErrUnsafeDeviceStatusTransition
	}
	if actor.ActorType == ActorTypeTenantMember && tenantID == "" {
		return ErrUnsafeDeviceStatusTransition
	}
	rowsAffected, err := s.queries.UpdateDeviceBindingStatus(ctx, db.UpdateDeviceBindingStatusParams{
		ID:       deviceBindingID,
		ActorID:  actor.ActorID,
		TenantID: sql.NullString{String: tenantID, Valid: tenantID != ""},
		Status:   status,
		LastSeenAt: sql.NullTime{
			Time:  lastSeenAt,
			Valid: !lastSeenAt.IsZero(),
		},
	})
	if err != nil {
		return err
	}
	if rowsAffected != 1 {
		return ErrDeviceBindingNotFound
	}
	return nil
}

func (s *Store) ListStepUpActions(ctx context.Context) ([]StepUpAction, error) {
	rows, err := s.queries.ListAuthStepUpActions(ctx)
	if err != nil {
		return nil, err
	}
	actions := make([]StepUpAction, 0, len(rows))
	for _, row := range rows {
		action, err := stepUpActionFromDB(row)
		if err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	return actions, nil
}

func (s *Store) LookupStepUpAction(ctx context.Context, actionKey string) (StepUpAction, AuthorizationDecision, error) {
	row, err := s.queries.GetAuthStepUpAction(ctx, actionKey)
	if errors.Is(err, pgx.ErrNoRows) {
		return StepUpAction{}, registryMissingDecision(actionKey, ""), nil
	}
	if err != nil {
		return StepUpAction{}, registryUnavailableDecision("lookup_failed"), err
	}
	action, err := stepUpActionFromDB(row)
	if err != nil {
		return StepUpAction{}, registryUnavailableDecision("invalid_registry_row"), err
	}
	if !action.Enabled || action.EnforcementMode != EnforcementModeEnforce {
		return action, registryDisabledDecision(action.ActionKey, action.EnforcementMode), nil
	}
	return action, allowAuthorization(AuditEventProtectedActionAllowed, map[string]any{
		"action_key":       action.ActionKey,
		"registry_version": action.RegistryVersion,
	}), nil
}

func (s *Store) ListStepUpActionsByRoutePattern(ctx context.Context, routePattern string) ([]StepUpAction, error) {
	rows, err := s.queries.ListAuthStepUpActionsByRoutePattern(ctx, routePattern)
	if err != nil {
		return nil, err
	}
	actions := make([]StepUpAction, 0, len(rows))
	for _, row := range rows {
		action, err := stepUpActionFromDB(row)
		if err != nil {
			return nil, err
		}
		actions = append(actions, action)
	}
	return actions, nil
}

func (s *Store) CurrentStepUpRegistryVersion(ctx context.Context) (int, error) {
	version, err := s.queries.GetAuthStepUpRegistryVersion(ctx)
	return int(version), err
}

func safeDeviceStatusTransitionTarget(status string) bool {
	switch status {
	case DeviceStatusRotated, DeviceStatusLost, DeviceStatusRevoked, DeviceStatusRiskLocked:
		return true
	default:
		return false
	}
}

func denyDevice(reason string) AuthorizationDecision {
	return denyAuthorization(CodeDeviceRiskLocked, DenialReasonDeviceRiskLocked, AuditEventProtectedActionDenied, map[string]any{
		"device_posture": reason,
	})
}
