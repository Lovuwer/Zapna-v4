package db

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var ErrAuthSecurityEventRequired = errors.New("auth security event write required")

type AuthActorIdentity struct {
	ActorID   string
	ActorType string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (q *Queries) GetAuthActorIdentityByKratosHash(ctx context.Context, kratosIdentityIDHash []byte) (AuthActorIdentity, error) {
	if err := validateRequiredDigest("kratos_identity_id_hash", kratosIdentityIDHash); err != nil {
		return AuthActorIdentity{}, err
	}

	var row AuthActorIdentity
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT actor_id::text, actor_type, status, created_at, updated_at
		FROM auth_actor_identity
		WHERE kratos_identity_id_hash = $1
	`, kratosIdentityIDHash).Scan(
		&row.ActorID,
		&row.ActorType,
		&row.Status,
		&row.CreatedAt,
		&row.UpdatedAt,
	)
	return row, err
}

type AuthActorCapability struct {
	ActorID    string
	TenantID   NullableUUID
	Capability string
	Source     string
	Status     string
	CaseID     NullableUUID
	GrantedAt  time.Time
	ExpiresAt  sql.NullTime
	RevokedAt  sql.NullTime
}

type ListActiveActorCapabilitiesParams struct {
	ActorID  string
	TenantID sql.NullString
	NowAt    time.Time
}

func (q *Queries) ListActiveActorCapabilities(ctx context.Context, arg ListActiveActorCapabilitiesParams) ([]AuthActorCapability, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT actor_id::text, COALESCE(tenant_id::text, ''), tenant_id IS NOT NULL,
		       capability, source, status, COALESCE(case_id::text, ''), case_id IS NOT NULL,
		       granted_at, expires_at, revoked_at
		FROM auth_actor_capability
		WHERE actor_id = $1
		  AND status = 'active'
		  AND (expires_at IS NULL OR expires_at > $3)
		  AND (
		    ($2::uuid IS NOT NULL AND tenant_id = $2::uuid AND case_id IS NULL)
		    OR ($2::uuid IS NULL AND tenant_id IS NULL AND case_id IS NULL)
		  )
		ORDER BY capability, granted_at DESC
	`, arg.ActorID, nullableStringValue(arg.TenantID), arg.NowAt)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []AuthActorCapability{}
	for rows.Next() {
		var row AuthActorCapability
		if err := rows.Scan(
			&row.ActorID,
			&row.TenantID.String,
			&row.TenantID.Valid,
			&row.Capability,
			&row.Source,
			&row.Status,
			&row.CaseID.String,
			&row.CaseID.Valid,
			&row.GrantedAt,
			&row.ExpiresAt,
			&row.RevokedAt,
		); err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

type HasExactActiveCapabilityParams struct {
	ActorID    string
	Capability string
	TenantID   string
	NowAt      time.Time
}

func (q *Queries) HasExactActiveCapability(ctx context.Context, arg HasExactActiveCapabilityParams) (bool, error) {
	var allowed bool
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM auth_actor_capability
		  WHERE actor_id = $1
		    AND tenant_id = $2::uuid
		    AND case_id IS NULL
		    AND capability = $3
		    AND status = 'active'
		    AND (expires_at IS NULL OR expires_at > $4)
		)::bool
	`, arg.ActorID, arg.TenantID, arg.Capability, arg.NowAt).Scan(&allowed)
	return allowed, err
}

type HasCaseActiveCapabilityParams struct {
	ActorID    string
	Capability string
	CaseID     string
	NowAt      time.Time
}

func (q *Queries) HasCaseActiveCapability(ctx context.Context, arg HasCaseActiveCapabilityParams) (bool, error) {
	var allowed bool
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT EXISTS (
		  SELECT 1
		  FROM auth_actor_capability
		  WHERE actor_id = $1
		    AND tenant_id IS NULL
		    AND case_id = $2::uuid
		    AND source = 'support_case'
		    AND capability = $3
		    AND status = 'active'
		    AND (expires_at IS NULL OR expires_at > $4)
		)::bool
	`, arg.ActorID, arg.CaseID, arg.Capability, arg.NowAt).Scan(&allowed)
	return allowed, err
}

type AuthDeviceBinding struct {
	ID                  string
	ActorID             string
	ClientSurface       string
	BindingSecretHash   []byte
	PublicKeyThumbprint sql.NullString
	AttestationStatus   string
	AppVersion          string
	RuntimeVersion      string
	Status              string
	LastSeenIPHash      []byte
	LastSeenAt          sql.NullTime
}

type GetActiveDeviceBindingParams struct {
	ID       string
	ActorID  string
	TenantID sql.NullString
}

func (q *Queries) GetActiveDeviceBinding(ctx context.Context, arg GetActiveDeviceBindingParams) (AuthDeviceBinding, error) {
	var row AuthDeviceBinding
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT id::text, actor_id::text, client_surface, binding_secret_hash, public_key_thumbprint,
		       attestation_status, app_version, runtime_version, status, last_seen_ip_hash, last_seen_at
		FROM auth_device_binding
		WHERE id = $1
		  AND auth_device_binding.actor_id = $2
		  AND status = 'active'
		  AND attestation_status IN ('verified', 'unsupported')
		  AND (
		    $3::uuid IS NULL
		    OR EXISTS (
		      SELECT 1
		      FROM auth_actor_capability
		      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
		        AND auth_actor_capability.tenant_id = $3::uuid
		        AND auth_actor_capability.case_id IS NULL
		        AND auth_actor_capability.status = 'active'
		        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
		    )
		  )
	`, arg.ID, arg.ActorID, nullableStringValue(arg.TenantID)).Scan(
		&row.ID,
		&row.ActorID,
		&row.ClientSurface,
		&row.BindingSecretHash,
		&row.PublicKeyThumbprint,
		&row.AttestationStatus,
		&row.AppVersion,
		&row.RuntimeVersion,
		&row.Status,
		&row.LastSeenIPHash,
		&row.LastSeenAt,
	)
	return row, err
}

type UpdateDeviceBindingStatusParams struct {
	ID         string
	ActorID    string
	TenantID   sql.NullString
	Status     string
	LastSeenAt sql.NullTime
}

func (q *Queries) UpdateDeviceBindingStatus(ctx context.Context, arg UpdateDeviceBindingStatusParams) (int64, error) {
	if err := q.requireAuthSecurityEventWrite(ctx); err != nil {
		return 0, err
	}
	defer q.clearAuthSecurityEventWrite(ctx)
	tag, err := execer(q.db).Exec(ctx, `
		UPDATE auth_device_binding
		SET status = $3,
		    last_seen_at = COALESCE($4, last_seen_at)
		WHERE id = $1
		  AND auth_device_binding.actor_id = $2
		  AND status = 'active'
		  AND $3 IN ('rotated', 'lost', 'revoked', 'risk_locked')
		  AND (
		    $5::uuid IS NULL
		    OR EXISTS (
		      SELECT 1
		      FROM auth_actor_capability
		      WHERE auth_actor_capability.actor_id = auth_device_binding.actor_id
		        AND auth_actor_capability.tenant_id = $5::uuid
		        AND auth_actor_capability.case_id IS NULL
		        AND auth_actor_capability.status = 'active'
		        AND (auth_actor_capability.expires_at IS NULL OR auth_actor_capability.expires_at > now())
		    )
		  )
	`, arg.ID, arg.ActorID, arg.Status, nullableTimeValue(arg.LastSeenAt), nullableStringValue(arg.TenantID))
	return tag.RowsAffected(), err
}

type CreateProofSendDecisionParams struct {
	ID                     string
	KratosFlowRefHash      []byte
	TenantID               sql.NullString
	ActorID                sql.NullString
	PhoneHMAC              []byte
	Purpose                string
	Channel                string
	Status                 string
	ProviderMessageRefHash []byte
	RiskDecisionID         string
	CreatedAt              time.Time
	ExpiresAt              time.Time
}

func (q *Queries) CreateProofSendDecision(ctx context.Context, arg CreateProofSendDecisionParams) error {
	if err := validateOptionalDigest("kratos_flow_ref_hash", arg.KratosFlowRefHash); err != nil {
		return err
	}
	if err := validateRequiredDigest("phone_hmac", arg.PhoneHMAC); err != nil {
		return err
	}
	if err := validateOptionalDigest("provider_message_ref_hash", arg.ProviderMessageRefHash); err != nil {
		return err
	}
	if err := q.requireAuthSecurityEventWrite(ctx); err != nil {
		return err
	}
	defer q.clearAuthSecurityEventWrite(ctx)

	_, err := execer(q.db).Exec(ctx, `
		INSERT INTO auth_proof_send_decision (
		  id, kratos_flow_ref_hash, tenant_id, actor_id, phone_hmac, purpose,
		  channel, status, provider_message_ref_hash, risk_decision_id,
		  created_at, expires_at
		)
		VALUES ($1, $2, $3::uuid, $4::uuid, $5, $6, $7, $8, $9, $10::uuid, $11, $12)
	`, arg.ID,
		nullableBytesValue(arg.KratosFlowRefHash),
		nullableStringValue(arg.TenantID),
		nullableStringValue(arg.ActorID),
		arg.PhoneHMAC,
		arg.Purpose,
		arg.Channel,
		arg.Status,
		nullableBytesValue(arg.ProviderMessageRefHash),
		arg.RiskDecisionID,
		arg.CreatedAt,
		arg.ExpiresAt,
	)
	return err
}

type CreateAuthSecurityEventParams struct {
	EventID                  string
	SchemaVersion            string
	EventName                string
	TenantID                 sql.NullString
	ActorID                  sql.NullString
	SessionID                sql.NullString
	DeviceBindingID          sql.NullString
	PhoneHMAC                []byte
	IPHash                   []byte
	ActionKey                sql.NullString
	TargetHash               sql.NullString
	CaseID                   sql.NullString
	RequestID                string
	IdempotencyRecordRefHash []byte
	Result                   string
	ReasonCode               string
	RiskLevel                string
	SafePayload              string
	CreatedAt                time.Time
}

func (q *Queries) CreateAuthSecurityEvent(ctx context.Context, arg CreateAuthSecurityEventParams) error {
	if arg.SchemaVersion != "auth-security-event-v1" {
		return fmt.Errorf("auth security event schema_version is invalid")
	}
	if !validAuthSecurityEventName(arg.EventName) {
		return fmt.Errorf("auth security event name is invalid")
	}
	if !validAuthSecurityResult(arg.Result) {
		return fmt.Errorf("auth security event result is invalid")
	}
	if !validAuthReasonCode(arg.ReasonCode) {
		return fmt.Errorf("auth security event reason_code is invalid")
	}
	if !validAuthSecurityRiskLevel(arg.RiskLevel) {
		return fmt.Errorf("auth security event risk_level is invalid")
	}
	if err := validateOptionalDigest("phone_hmac", arg.PhoneHMAC); err != nil {
		return err
	}
	if err := validateOptionalDigest("ip_hash", arg.IPHash); err != nil {
		return err
	}
	if err := validateOptionalDigest("idempotency_record_ref_hash", arg.IdempotencyRecordRefHash); err != nil {
		return err
	}
	if err := validateAuthSecuritySafePayload(arg.SafePayload); err != nil {
		return err
	}

	_, err := execer(q.db).Exec(ctx, `
		INSERT INTO auth_security_event (
		  event_id, schema_version, event_name, tenant_id, actor_id, session_id,
		  device_binding_id, phone_hmac, ip_hash, action_key, target_hash, case_id,
		  request_id, idempotency_record_ref_hash, result, reason_code, risk_level, safe_payload, created_at
		)
		VALUES (
		  $1, $2, $3, $4::uuid, $5::uuid, $6,
		  $7::uuid, $8, $9, $10, $11, $12::uuid,
		  $13, $14, $15, $16, $17, $18::jsonb, $19
		)
	`, arg.EventID,
		arg.SchemaVersion,
		arg.EventName,
		nullableStringValue(arg.TenantID),
		nullableStringValue(arg.ActorID),
		nullableStringValue(arg.SessionID),
		nullableStringValue(arg.DeviceBindingID),
		nullableBytesValue(arg.PhoneHMAC),
		nullableBytesValue(arg.IPHash),
		nullableStringValue(arg.ActionKey),
		nullableStringValue(arg.TargetHash),
		nullableStringValue(arg.CaseID),
		arg.RequestID,
		nullableBytesValue(arg.IdempotencyRecordRefHash),
		arg.Result,
		arg.ReasonCode,
		arg.RiskLevel,
		safePayloadJSON(arg.SafePayload),
		arg.CreatedAt,
	)
	return err
}

type AuthPhoneRisk struct {
	PhoneHMAC      []byte
	RiskState      string
	RiskReasons    []string
	Source         string
	EffectiveUntil sql.NullTime
	LastCheckedAt  time.Time
}

func (q *Queries) GetPhoneRiskByHMAC(ctx context.Context, phoneHMAC []byte) (AuthPhoneRisk, error) {
	if err := validateRequiredDigest("phone_hmac", phoneHMAC); err != nil {
		return AuthPhoneRisk{}, err
	}

	var row AuthPhoneRisk
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT phone_hmac, risk_state, risk_reasons, source, effective_until, last_checked_at
		FROM auth_phone_risk
		WHERE phone_hmac = $1
	`, phoneHMAC).Scan(
		&row.PhoneHMAC,
		&row.RiskState,
		&row.RiskReasons,
		&row.Source,
		&row.EffectiveUntil,
		&row.LastCheckedAt,
	)
	return row, err
}

type GetLatestActorProofPhoneHMACParams struct {
	ActorID string
	NowAt   time.Time
}

func (q *Queries) GetLatestActorProofPhoneHMAC(ctx context.Context, arg GetLatestActorProofPhoneHMACParams) ([]byte, error) {
	if strings.TrimSpace(arg.ActorID) == "" {
		return nil, fmt.Errorf("actor_id is required")
	}

	var phoneHMAC []byte
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT phone_hmac
		FROM auth_proof_send_decision
		WHERE actor_id = $1::uuid
		  AND status IN ('created', 'queued', 'sent', 'flow_completed')
		  AND expires_at > $2
		ORDER BY created_at DESC
		LIMIT 1
	`, arg.ActorID, arg.NowAt).Scan(&phoneHMAC)
	return phoneHMAC, err
}

type AuthStepUpResourceAuthority struct {
	TargetType    string
	TargetID      string
	TenantID      NullableUUID
	OwnerActorID  NullableUUID
	Status        string
	SoftDeletedAt sql.NullTime
}

type GetAuthStepUpResourceAuthorityParams struct {
	TargetType string
	TargetID   string
}

func (q *Queries) GetAuthStepUpResourceAuthority(ctx context.Context, arg GetAuthStepUpResourceAuthorityParams) (AuthStepUpResourceAuthority, error) {
	if strings.TrimSpace(arg.TargetType) == "" || strings.TrimSpace(arg.TargetID) == "" {
		return AuthStepUpResourceAuthority{}, fmt.Errorf("target_type and target_id are required")
	}

	var row AuthStepUpResourceAuthority
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT target_type, target_id, COALESCE(tenant_id::text, ''), tenant_id IS NOT NULL,
		       COALESCE(owner_actor_id::text, ''), owner_actor_id IS NOT NULL,
		       status, soft_deleted_at
		FROM auth_step_up_resource_authority
		WHERE target_type = $1
		  AND target_id = $2
	`, arg.TargetType, arg.TargetID).Scan(
		&row.TargetType,
		&row.TargetID,
		&row.TenantID.String,
		&row.TenantID.Valid,
		&row.OwnerActorID.String,
		&row.OwnerActorID.Valid,
		&row.Status,
		&row.SoftDeletedAt,
	)
	return row, err
}

type UpsertPhoneRiskParams struct {
	PhoneHMAC      []byte
	RiskState      string
	RiskReasons    []string
	Source         string
	EffectiveUntil sql.NullTime
	LastCheckedAt  time.Time
}

func (q *Queries) UpsertPhoneRisk(ctx context.Context, arg UpsertPhoneRiskParams) error {
	if err := validateRequiredDigest("phone_hmac", arg.PhoneHMAC); err != nil {
		return err
	}
	for _, reason := range arg.RiskReasons {
		if !validAuthReasonCode(reason) {
			return fmt.Errorf("phone risk reason code is invalid")
		}
	}

	tag, err := execer(q.db).Exec(ctx, `
		INSERT INTO auth_phone_risk (
		  phone_hmac, risk_state, risk_reasons, source, effective_until, last_checked_at
		)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (phone_hmac) DO UPDATE
		SET risk_state = EXCLUDED.risk_state,
		    risk_reasons = EXCLUDED.risk_reasons,
		    source = EXCLUDED.source,
		    effective_until = EXCLUDED.effective_until,
		    last_checked_at = EXCLUDED.last_checked_at
		WHERE auth_phone_risk.risk_state NOT IN ('blocklisted', 'dpdp_phone_lock', 'denied')
		   OR auth_phone_risk.risk_state = EXCLUDED.risk_state
	`, arg.PhoneHMAC,
		arg.RiskState,
		arg.RiskReasons,
		arg.Source,
		nullableTimeValue(arg.EffectiveUntil),
		arg.LastCheckedAt,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("phone risk locked transition denied")
	}
	return nil
}

type AuthPhoneBlocklist struct {
	PhoneHMAC        []byte
	Reason           string
	BlockedByActorID NullableUUID
	CaseID           NullableUUID
	BlockedAt        time.Time
	ExpiresAt        sql.NullTime
}

func (q *Queries) GetPhoneBlocklistByHMAC(ctx context.Context, phoneHMAC []byte) (AuthPhoneBlocklist, error) {
	if err := validateRequiredDigest("phone_hmac", phoneHMAC); err != nil {
		return AuthPhoneBlocklist{}, err
	}

	var row AuthPhoneBlocklist
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT phone_hmac, reason, COALESCE(blocked_by_actor_id::text, ''),
		       blocked_by_actor_id IS NOT NULL, COALESCE(case_id::text, ''),
		       case_id IS NOT NULL, blocked_at, expires_at
		FROM auth_phone_blocklist
		WHERE phone_hmac = $1
	`, phoneHMAC).Scan(
		&row.PhoneHMAC,
		&row.Reason,
		&row.BlockedByActorID.String,
		&row.BlockedByActorID.Valid,
		&row.CaseID.String,
		&row.CaseID.Valid,
		&row.BlockedAt,
		&row.ExpiresAt,
	)
	return row, err
}

type AuthStepUpAction struct {
	ActionKey         string
	OwnerSpecID       string
	Capability        string
	AllowedActorTypes []string
	ProofPolicy       string
	TTLSeconds        int32
	TargetBinding     string
	TwoPersonPolicy   string
	RoutePatterns     []string
	AuditEvent        string
	Enabled           bool
	EnforcementMode   string
	RegistryVersion   int32
	DisabledAt        sql.NullTime
	DisabledReason    sql.NullString
	DisabledByActorID NullableUUID
}

func (q *Queries) ListAuthStepUpActions(ctx context.Context) ([]AuthStepUpAction, error) {
	rows, err := queryer(q.db).Query(ctx, `
		SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
		       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
		       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
		       COALESCE(disabled_by_actor_id::text, ''), disabled_by_actor_id IS NOT NULL
		FROM auth_step_up_action
		ORDER BY action_key
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []AuthStepUpAction{}
	for rows.Next() {
		row, err := scanAuthStepUpAction(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) GetAuthStepUpAction(ctx context.Context, actionKey string) (AuthStepUpAction, error) {
	if strings.TrimSpace(actionKey) == "" {
		return AuthStepUpAction{}, fmt.Errorf("auth step-up action_key is required")
	}
	return scanAuthStepUpAction(queryRower(q.db).QueryRow(ctx, `
		SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
		       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
		       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
		       COALESCE(disabled_by_actor_id::text, ''), disabled_by_actor_id IS NOT NULL
		FROM auth_step_up_action
		WHERE action_key = $1
	`, actionKey))
}

func (q *Queries) ListAuthStepUpActionsByRoutePattern(ctx context.Context, routePattern string) ([]AuthStepUpAction, error) {
	if strings.TrimSpace(routePattern) == "" {
		return nil, fmt.Errorf("auth step-up route pattern is required")
	}
	rows, err := queryer(q.db).Query(ctx, `
		SELECT action_key, owner_spec_id, capability, allowed_actor_types, proof_policy,
		       ttl_seconds, target_binding, two_person_policy, route_patterns, audit_event,
		       enabled, enforcement_mode, registry_version, disabled_at, disabled_reason,
		       COALESCE(disabled_by_actor_id::text, ''), disabled_by_actor_id IS NOT NULL
		FROM auth_step_up_action
		WHERE $1 = ANY(route_patterns)
		ORDER BY action_key
	`, routePattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := []AuthStepUpAction{}
	for rows.Next() {
		row, err := scanAuthStepUpAction(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func (q *Queries) GetAuthStepUpRegistryVersion(ctx context.Context) (int32, error) {
	var version int32
	err := queryRower(q.db).QueryRow(ctx, `
		SELECT COALESCE(MAX(registry_version), 0)::int
		FROM auth_step_up_action
	`).Scan(&version)
	return version, err
}

type CreateAuthStepUpChallengeParams struct {
	ID                 string
	ActionKey          string
	Capability         string
	RegistryVersion    int32
	TenantID           sql.NullString
	ActorID            string
	SessionID          string
	DeviceBindingID    sql.NullString
	TargetType         string
	TargetID           string
	TargetHash         string
	CaseID             sql.NullString
	RiskDecisionID     string
	ChallengeNonceHash string
	NonceVersion       string
	ProofMethod        sql.NullString
	Status             string
	CreatedAt          time.Time
	ExpiresAt          time.Time
	ProofVerifiedAt    sql.NullTime
	ProofAttemptCount  int32
}

func (q *Queries) CreateAuthStepUpChallenge(ctx context.Context, arg CreateAuthStepUpChallengeParams) error {
	if err := q.requireAuthSecurityEventWrite(ctx); err != nil {
		return err
	}
	defer q.clearAuthSecurityEventWrite(ctx)
	_, err := execer(q.db).Exec(ctx, `
		INSERT INTO auth_step_up_challenge (
		  id, action_key, capability, registry_version, tenant_id, actor_id,
		  session_id, device_binding_id, target_type, target_id, target_hash,
		  case_id, risk_decision_id, challenge_nonce_hash, nonce_version,
		  proof_method, status, created_at, expires_at, proof_verified_at,
		  proof_attempt_count
		)
		VALUES (
		  $1, $2, $3, $4, $5::uuid, $6::uuid,
		  $7, $8::uuid, $9, $10, $11,
		  $12::uuid, $13::uuid, $14, $15,
		  $16, $17, $18, $19, $20,
		  $21
		)
	`, arg.ID,
		arg.ActionKey,
		arg.Capability,
		arg.RegistryVersion,
		nullableStringValue(arg.TenantID),
		arg.ActorID,
		arg.SessionID,
		nullableStringValue(arg.DeviceBindingID),
		arg.TargetType,
		arg.TargetID,
		arg.TargetHash,
		nullableStringValue(arg.CaseID),
		arg.RiskDecisionID,
		arg.ChallengeNonceHash,
		arg.NonceVersion,
		nullableStringValue(arg.ProofMethod),
		arg.Status,
		arg.CreatedAt,
		arg.ExpiresAt,
		nullableTimeValue(arg.ProofVerifiedAt),
		arg.ProofAttemptCount,
	)
	return err
}

func scanAuthStepUpAction(row scanner) (AuthStepUpAction, error) {
	var action AuthStepUpAction
	err := row.Scan(
		&action.ActionKey,
		&action.OwnerSpecID,
		&action.Capability,
		&action.AllowedActorTypes,
		&action.ProofPolicy,
		&action.TTLSeconds,
		&action.TargetBinding,
		&action.TwoPersonPolicy,
		&action.RoutePatterns,
		&action.AuditEvent,
		&action.Enabled,
		&action.EnforcementMode,
		&action.RegistryVersion,
		&action.DisabledAt,
		&action.DisabledReason,
		&action.DisabledByActorID.String,
		&action.DisabledByActorID.Valid,
	)
	return action, err
}

func nullableStringValue(value sql.NullString) any {
	if !value.Valid {
		return nil
	}
	return value.String
}

func nullableBytesValue(value []byte) any {
	if len(value) == 0 {
		return nil
	}
	return value
}

func safePayloadJSON(value string) string {
	if value == "" {
		return "{}"
	}
	return value
}

var authSecurityUnsafeValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\bbearer\s+[a-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)\bset-cookie\s*:`),
	regexp.MustCompile(`(?i)\bcookie\s*:\s*[^\r\n]*=`),
	regexp.MustCompile(`(?i)\b[a-z0-9_-]+\s*=[^;]+;\s*(path|domain|expires|max-age|secure|httponly|samesite)\b`),
	regexp.MustCompile(`(?i)\botp\b\s*[:=]?\s*\d{4,8}`),
	regexp.MustCompile(`(?i)(?:\+?91[-\s]?)?[6-9]\d{9}\b`),
	regexp.MustCompile(`(?i)\+91[-\s.]*[6-9]\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d[-\s.]*\d\b`),
	regexp.MustCompile(`(?i)\b(?:\d{1,3}\.){3}\d{1,3}\b`),
	regexp.MustCompile(`(?i)\b\d{10}\b`),
	regexp.MustCompile(`(?i)\brazerpay_(payment|order|signature|secret|key)_[a-z0-9]+`),
	regexp.MustCompile(`(?i)-----BEGIN [A-Z ]*PRIVATE KEY-----`),
	regexp.MustCompile(`(?i)\b(address|street|pincode|postal_code)\b\s*[:=]`),
	regexp.MustCompile(`(?i)\b(street|road|lane|apartment|flat|house|bengaluru|bangalore|mumbai|delhi|kolkata|chennai|hyderabad|pune)\b.*\b\d{6}\b`),
	regexp.MustCompile(`(?i)\b(mozilla|applewebkit|chrome|safari|firefox|edg|opr|dalvik|okhttp|cfnetwork)/[0-9]`),
}

var authSecurityUnsafeKeyPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(^|_)(token|raw_token|refresh_token|bearer_token|session_token|client_token|session_cookie|set_cookie|cookies?|cookie_header)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(provider_secret|private_key|provider_payload|provider_request|provider_response|webauthn_payload|totp_secret)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_phone|phone|phone_number|ip_address|raw_ip|full_ip_address)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_user_agent|request_user_agent|user_agent|full_user_agent)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_otp|otp|otp_code|totp_code)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(raw_request|raw_response|request_body|response_body)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(address|address_line|full_address|pincode|pin_code|postal_code|postcode)($|_)`),
	regexp.MustCompile(`(?i)(^|_)(api_key|auth_key|authkey|secret|provider_api_key)($|_)`),
}

var authSecurityUnsafeExactKeys = map[string]struct{}{
	"access_token":             {},
	"apikey":                   {},
	"authkey":                  {},
	"attestation_object":       {},
	"attestationobject":        {},
	"authenticator_data":       {},
	"authenticatordata":        {},
	"bearertoken":              {},
	"client_data_json":         {},
	"clientdatajson":           {},
	"clienttoken":              {},
	"cookieheader":             {},
	"fulladdress":              {},
	"fullipaddress":            {},
	"fulluseragent":            {},
	"full_user_agent":          {},
	"id_token":                 {},
	"idempotencyrecordrefhash": {},
	"ipaddress":                {},
	"kratos_identity_id":       {},
	"kratos_session_id":        {},
	"kratosidentityid":         {},
	"kratossessionid":          {},
	"otpcode":                  {},
	"phonehmac":                {},
	"phonenumber":              {},
	"privatekey":               {},
	"providerapikey":           {},
	"providerpayload":          {},
	"providerrequest":          {},
	"providerresponse":         {},
	"providersecret":           {},
	"raw_kratos_identity_id":   {},
	"raw_kratos_session_id":    {},
	"rawip":                    {},
	"rawkratosidentityid":      {},
	"rawkratossessionid":       {},
	"rawotp":                   {},
	"rawphone":                 {},
	"rawrequest":               {},
	"raw_request_body":         {},
	"rawrequestbody":           {},
	"rawresponse":              {},
	"raw_response_body":        {},
	"rawresponsebody":          {},
	"rawtoken":                 {},
	"rawuseragent":             {},
	"refreshtoken":             {},
	"requestbody":              {},
	"requestuseragent":         {},
	"responsebody":             {},
	"sessioncookie":            {},
	"sessiontoken":             {},
	"set-cookie":               {},
	"setcookie":                {},
	"token":                    {},
	"totp":                     {},
	"totpcode":                 {},
	"totp_uri":                 {},
	"totpuri":                  {},
	"totpsecret":               {},
	"ua":                       {},
	"user-agent":               {},
	"useragent":                {},
	"user_agent":               {},
	"web_authn":                {},
	"webauthn":                 {},
	"webauthnpayload":          {},
	"one_time_password":        {},
	"onetimepassword":          {},
}

var authSecuritySafeDigestExactKeys = map[string]struct{}{
	"idempotency_record_ref_hash": {},
	"ip_hash":                     {},
	"phone_hmac":                  {},
}

var authSecurityHMACPrefixExactKeys = map[string]struct{}{
	"kratos_identity_id_hash_prefix": {},
	"kratos_session_id_hash_prefix":  {},
}

var authSecurityRawCodePattern = regexp.MustCompile(`^\s*\d{4,8}\s*$`)
var authSecurityCodeLikeKeyPattern = regexp.MustCompile(`(?i)(^|_)(code|pin)($|_)`)
var authSecurityHMACPrefixPattern = regexp.MustCompile(`^hmac-sha256:[0-9a-f]{12}$`)
var authSecuritySafeOpaqueValuePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`),
	regexp.MustCompile(`^sha256:[0-9a-f]{64}$`),
	regexp.MustCompile(`^hmac-sha256:[0-9a-f]{12}$`),
	regexp.MustCompile(`^hmac-sha256:[0-9a-f]{64}$`),
	regexp.MustCompile(`^zs_[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}-[0-9a-f]{8}$`),
}
var authSecurityAcronymBoundaryPattern = regexp.MustCompile(`([A-Z]+)([A-Z][a-z])`)
var authSecurityCamelBoundaryPattern = regexp.MustCompile(`([a-z0-9])([A-Z])`)
var authSecurityNonAlnumPattern = regexp.MustCompile(`[^a-z0-9]+`)

func validateAuthSecuritySafePayload(value string) error {
	if value == "" {
		return nil
	}
	var payload map[string]any
	decoder := json.NewDecoder(strings.NewReader(value))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return fmt.Errorf("auth security event safe_payload must be a JSON object")
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return fmt.Errorf("auth security event safe_payload must contain one JSON object")
	}
	if err := validateAuthSecuritySafeMap(payload); err != nil {
		return err
	}
	return nil
}

func validateAuthSecuritySafeMap(values map[string]any) error {
	for key, value := range values {
		if authSecurityUnsafeKey(key) || authSecurityUnsafeValue(key) || authSecurityCodeLikeKeyCarriesRawCode(key, value) {
			return fmt.Errorf("auth security event safe_payload contains unsafe data")
		}
		if authSecurityHashPrefixKeyHasUnsafeValue(key, value) {
			return fmt.Errorf("auth security event safe_payload contains unsafe data")
		}
		if err := validateAuthSecuritySafeValue(value); err != nil {
			return err
		}
	}
	return nil
}

func authSecurityHashPrefixKeyHasUnsafeValue(key string, value any) bool {
	if _, ok := authSecurityHMACPrefixExactKeys[normalizeAuthSecurityKey(key)]; !ok {
		return false
	}
	text, ok := value.(string)
	if !ok {
		return true
	}
	text = strings.TrimSpace(text)
	return text != "unavailable" && !authSecurityHMACPrefixPattern.MatchString(text)
}

func validateAuthSecuritySafeValue(value any) error {
	switch typed := value.(type) {
	case nil, bool:
		return nil
	case json.Number:
		if authSecurityUnsafeValue(typed.String()) {
			return fmt.Errorf("auth security event safe_payload contains unsafe data")
		}
		return nil
	case string:
		if authSecurityUnsafeValue(typed) {
			return fmt.Errorf("auth security event safe_payload contains unsafe data")
		}
	case []any:
		for _, item := range typed {
			if err := validateAuthSecuritySafeValue(item); err != nil {
				return err
			}
		}
	case map[string]any:
		return validateAuthSecuritySafeMap(typed)
	default:
		return fmt.Errorf("auth security event safe_payload contains unsupported data")
	}
	return nil
}

func authSecurityUnsafeValue(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if authSecuritySafeOpaqueValue(value) {
		return false
	}
	for _, pattern := range authSecurityUnsafeValuePatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	if authSecurityLooksLikeFormattedIndianPhone(value) {
		return true
	}
	if strings.Count(value, ":") >= 2 {
		parsed := net.ParseIP(value)
		if parsed != nil && strings.Contains(value, ":") {
			return true
		}
	}
	return false
}

func authSecuritySafeOpaqueValue(value string) bool {
	for _, pattern := range authSecuritySafeOpaqueValuePatterns {
		if pattern.MatchString(value) {
			return true
		}
	}
	return false
}

func authSecurityLooksLikeFormattedIndianPhone(value string) bool {
	candidate := strings.TrimSpace(value)
	if candidate == "" {
		return false
	}
	for _, char := range candidate {
		if !(char == '+' || char == '-' || char == '.' || char == ' ' || char == '(' || char == ')' || char >= '0' && char <= '9') {
			return false
		}
	}
	normalized := strings.NewReplacer(" ", "", "-", "", ".", "", "(", "", ")", "").Replace(candidate)
	normalized = strings.TrimPrefix(normalized, "+")
	if strings.HasPrefix(normalized, "91") && len(normalized) == 12 {
		normalized = strings.TrimPrefix(normalized, "91")
	}
	return len(normalized) == 10 && normalized[0] >= '6' && normalized[0] <= '9'
}

func authSecurityUnsafeKey(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if _, ok := authSecuritySafeDigestExactKeys[value]; ok {
		return false
	}
	normalized := normalizeAuthSecurityKey(value)
	if _, ok := authSecuritySafeDigestExactKeys[normalized]; ok {
		return true
	}
	if _, ok := authSecurityUnsafeExactKeys[normalized]; ok {
		return true
	}
	for _, pattern := range authSecurityUnsafeKeyPatterns {
		if pattern.MatchString(normalized) {
			return true
		}
	}
	return false
}

func normalizeAuthSecurityKey(value string) string {
	value = authSecurityAcronymBoundaryPattern.ReplaceAllString(strings.TrimSpace(value), `${1}_${2}`)
	value = authSecurityCamelBoundaryPattern.ReplaceAllString(value, `${1}_${2}`)
	value = strings.ToLower(value)
	value = authSecurityNonAlnumPattern.ReplaceAllString(value, "_")
	return strings.Trim(value, "_")
}

func authSecurityCodeLikeKeyCarriesRawCode(key string, value any) bool {
	if !authSecurityCodeLikeKey(key) {
		return false
	}
	text, ok := authSecurityRawCodeCandidateText(value)
	return ok && authSecurityRawCodePattern.MatchString(text)
}

func authSecurityCodeLikeKey(key string) bool {
	switch normalizeAuthSecurityKey(key) {
	case "code", "verification_code", "verificationcode", "sms_code", "smscode", "pass_code", "passcode", "pin":
		return true
	default:
		return authSecurityCodeLikeKeyPattern.MatchString(normalizeAuthSecurityKey(key))
	}
}

func authSecurityRawCodeCandidateText(value any) (string, bool) {
	switch typed := value.(type) {
	case string:
		return typed, true
	case json.Number:
		return typed.String(), true
	case int:
		return strconv.FormatInt(int64(typed), 10), true
	case int8:
		return strconv.FormatInt(int64(typed), 10), true
	case int16:
		return strconv.FormatInt(int64(typed), 10), true
	case int32:
		return strconv.FormatInt(int64(typed), 10), true
	case int64:
		return strconv.FormatInt(typed, 10), true
	case uint:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint8:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint16:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint32:
		return strconv.FormatUint(uint64(typed), 10), true
	case uint64:
		return strconv.FormatUint(typed, 10), true
	case float32:
		value := float64(typed)
		if value == math.Trunc(value) {
			return strconv.FormatInt(int64(value), 10), true
		}
	case float64:
		if typed == math.Trunc(typed) {
			return strconv.FormatInt(int64(typed), 10), true
		}
	}
	return "", false
}

func (q *Queries) requireAuthSecurityEventWrite(ctx context.Context) error {
	if q == nil || q.db == nil {
		return ErrAuthSecurityEventRequired
	}
	var marker sql.NullString
	if err := queryRower(q.db).QueryRow(ctx, `
		SELECT NULLIF(current_setting('app.auth_security_event_written', true), '')
	`).Scan(&marker); err != nil {
		return err
	}
	if !marker.Valid || marker.String == "" {
		return ErrAuthSecurityEventRequired
	}
	return nil
}

func (q *Queries) clearAuthSecurityEventWrite(ctx context.Context) {
	if q == nil || q.db == nil {
		return
	}
	_, _ = execer(q.db).Exec(ctx, "SELECT set_config('app.auth_security_event_written', '', true)")
}

func validateRequiredDigest(field string, value []byte) error {
	if len(value) != sha256.Size {
		return fmt.Errorf("%s must be a %d-byte digest", field, sha256.Size)
	}
	if bytes.Equal(value, make([]byte, sha256.Size)) {
		return fmt.Errorf("%s must be a non-zero digest", field)
	}
	return nil
}

func validateOptionalDigest(field string, value []byte) error {
	if len(value) == 0 {
		return nil
	}
	return validateRequiredDigest(field, value)
}

func nullableTimeValue(value sql.NullTime) any {
	if !value.Valid {
		return nil
	}
	return value.Time
}

func validAuthReasonCode(reason string) bool {
	switch reason {
	case "none",
		"rate_limit_phone",
		"rate_limit_ip",
		"rate_limit_device",
		"rate_limit_actor_action",
		"invalid_phone",
		"unsupported_client",
		"provider_timeout",
		"provider_5xx",
		"audit_write_failed",
		"otp_wrong",
		"otp_expired",
		"otp_max_attempts",
		"phone_blocklisted",
		"dpdp_phone_lock",
		"sim_swap_risk",
		"recycled_number_risk",
		"provider_unknown",
		"manual_monitoring",
		"device_binding_failed",
		"session_expired",
		"session_revoked",
		"kratos_unavailable",
		"identity_ambiguous",
		"assurance_downgraded",
		"reauth_required",
		"registry_missing",
		"registry_disabled",
		"capability_denied",
		"case_required",
		"target_not_owned",
		"target_mismatch",
		"nonce_mismatch",
		"token_consumed",
		"token_expired",
		"same_actor_denied",
		"two_person_required",
		"support_recovery_not_approved",
		"redis_unavailable",
		"kms_unavailable":
		return true
	default:
		return false
	}
}

func validAuthSecurityEventName(name string) bool {
	switch name {
	case "auth.otp.requested",
		"auth.otp.verified",
		"auth.otp.failed",
		"auth.identity_adapter.accepted",
		"auth.identity_adapter.denied",
		"auth.identity_adapter.reconciled",
		"auth.step_up.challenge_created",
		"auth.step_up.proof_verified",
		"auth.step_up.denied",
		"auth.step_up.consumed",
		"auth.two_person.requested",
		"auth.two_person.approved",
		"auth.support_recovery.opened",
		"auth.support_recovery.executed",
		"auth.support_recovery.rolled_back",
		"auth.raw_phone_accessed",
		"auth.registry.changed":
		return true
	default:
		return false
	}
}

func validAuthSecurityResult(result string) bool {
	switch result {
	case "requested",
		"accepted",
		"denied",
		"reconciled",
		"created",
		"verified",
		"failed",
		"consumed",
		"approved",
		"opened",
		"executed",
		"rolled_back",
		"changed",
		"suppressed",
		"queued",
		"sent":
		return true
	default:
		return false
	}
}

func validAuthSecurityRiskLevel(level string) bool {
	switch level {
	case "none", "low", "medium", "high", "critical":
		return true
	default:
		return false
	}
}
