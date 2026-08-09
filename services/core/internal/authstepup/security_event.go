package authstepup

import (
	"context"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/db"
)

type SecurityEventName string

const (
	EventAuthOTPRequested              SecurityEventName = "auth.otp.requested"
	EventAuthOTPVerified               SecurityEventName = "auth.otp.verified"
	EventAuthOTPFailed                 SecurityEventName = "auth.otp.failed"
	EventAuthIdentityAdapterAccepted   SecurityEventName = "auth.identity_adapter.accepted"
	EventAuthIdentityAdapterDenied     SecurityEventName = "auth.identity_adapter.denied"
	EventAuthIdentityAdapterReconciled SecurityEventName = "auth.identity_adapter.reconciled"
	EventAuthDeviceBindingEnrolled     SecurityEventName = "auth.device_binding.enrolled"
	EventAuthStepUpChallengeCreated    SecurityEventName = "auth.step_up.challenge_created"
	EventAuthStepUpProofVerified       SecurityEventName = "auth.step_up.proof_verified"
	EventAuthStepUpDenied              SecurityEventName = "auth.step_up.denied"
	EventAuthStepUpConsumed            SecurityEventName = "auth.step_up.consumed"
	EventAuthTwoPersonRequested        SecurityEventName = "auth.two_person.requested"
	EventAuthTwoPersonApproved         SecurityEventName = "auth.two_person.approved"
	EventAuthSupportRecoveryOpened     SecurityEventName = "auth.support_recovery.opened"
	EventAuthSupportRecoveryExecuted   SecurityEventName = "auth.support_recovery.executed"
	EventAuthSupportRecoveryRolledBack SecurityEventName = "auth.support_recovery.rolled_back"
	EventAuthRawPhoneAccessed          SecurityEventName = "auth.raw_phone_accessed"
	EventAuthRegistryChanged           SecurityEventName = "auth.registry.changed"
)

type SecurityEventInput struct {
	EventID                  string
	TenantID                 string
	ActorID                  string
	SessionID                string
	DeviceBindingID          string
	PhoneHMAC                []byte
	IPHash                   []byte
	ActionKey                string
	TargetHash               string
	CaseID                   string
	RequestID                string
	IdempotencyRecordRefHash []byte
	Result                   string
	ReasonCode               string
	RiskLevel                string
	Payload                  map[string]any
	CreatedAt                time.Time
}

type SecurityEventMutation func(context.Context) error
type SecurityEventTxMutation func(context.Context, db.Tx) error

var securityEventRequiredPayload = map[SecurityEventName][]string{
	EventAuthOTPRequested:              {"event_id", "request_id", "purpose", "phone_hmac", "ip_hash", "outcome", "reason_code", "retry_after_seconds"},
	EventAuthOTPVerified:               {"proof_flow_ref_hash_prefix", "purpose", "actor_id", "session_id", "device_binding_id", "outcome", "reason_code"},
	EventAuthOTPFailed:                 {"proof_flow_ref_hash_prefix", "purpose", "actor_id", "session_id", "device_binding_id", "outcome", "reason_code"},
	EventAuthIdentityAdapterAccepted:   {"kratos_identity_id_hash_prefix", "kratos_session_id_hash_prefix", "actor_id", "outcome", "reason_code", "assurance_level", "expires_at"},
	EventAuthIdentityAdapterDenied:     {"kratos_identity_id_hash_prefix", "kratos_session_id_hash_prefix", "actor_id", "outcome", "reason_code", "assurance_level", "expires_at"},
	EventAuthIdentityAdapterReconciled: {"kratos_identity_id_hash_prefix", "kratos_session_id_hash_prefix", "actor_id", "outcome", "reason_code", "assurance_level", "expires_at"},
	EventAuthDeviceBindingEnrolled:     {"actor_id", "device_binding_id", "client_surface", "outcome", "reason_code"},
	EventAuthStepUpChallengeCreated:    {"challenge_id", "action_key", "capability", "target_hash", "case_id", "registry_version", "outcome"},
	EventAuthStepUpProofVerified:       {"challenge_id", "action_key", "reason_code", "nonce_hash_prefix", "proof_method", "outcome"},
	EventAuthStepUpDenied:              {"challenge_id", "action_key", "reason_code", "nonce_hash_prefix", "proof_method", "outcome"},
	EventAuthStepUpConsumed:            {"jti_hash_prefix", "challenge_id", "action_key", "capability", "target_hash", "consuming_request_id"},
	EventAuthTwoPersonRequested:        {"request_id", "action_key", "target_hash", "requester_actor_id", "approver_actor_id", "outcome", "reason_code"},
	EventAuthTwoPersonApproved:         {"request_id", "action_key", "target_hash", "requester_actor_id", "approver_actor_id", "outcome", "reason_code"},
	EventAuthSupportRecoveryOpened:     {"case_id", "phone_hmac", "target_actor_id", "risk_state_before", "risk_state_after", "outcome", "reason_code"},
	EventAuthSupportRecoveryExecuted:   {"case_id", "phone_hmac", "target_actor_id", "risk_state_before", "risk_state_after", "outcome", "reason_code"},
	EventAuthSupportRecoveryRolledBack: {"case_id", "phone_hmac", "target_actor_id", "risk_state_before", "risk_state_after", "outcome", "reason_code"},
	EventAuthRawPhoneAccessed:          {"request_id", "producer", "purpose", "provider", "phone_hmac", "case_id", "outcome"},
	EventAuthRegistryChanged:           {"registry_version", "action_key", "enforcement_mode", "changed_by", "outcome"},
}

func NewSecurityEvent(name SecurityEventName, input SecurityEventInput) (audit.SecurityEvent, error) {
	if _, ok := securityEventRequiredPayload[name]; !ok {
		return audit.SecurityEvent{}, fmt.Errorf("auth security event name is invalid")
	}
	if !validAuthSecurityResult(input.Result) {
		return audit.SecurityEvent{}, fmt.Errorf("auth security event result is invalid")
	}
	if !validAuthReasonCode(input.ReasonCode) {
		return audit.SecurityEvent{}, fmt.Errorf("auth security event reason_code is invalid")
	}
	if !validAuthSecurityRiskLevel(input.RiskLevel) {
		return audit.SecurityEvent{}, fmt.Errorf("auth security event risk_level is invalid")
	}

	event := audit.SecurityEvent{
		EventID:                  input.EventID,
		SchemaVersion:            audit.AuthSecurityEventSchemaVersion,
		EventName:                string(name),
		TenantID:                 input.TenantID,
		ActorID:                  input.ActorID,
		SessionID:                input.SessionID,
		DeviceBindingID:          input.DeviceBindingID,
		PhoneHMAC:                append([]byte(nil), input.PhoneHMAC...),
		IPHash:                   append([]byte(nil), input.IPHash...),
		ActionKey:                input.ActionKey,
		TargetHash:               input.TargetHash,
		CaseID:                   input.CaseID,
		RequestID:                input.RequestID,
		IdempotencyRecordRefHash: append([]byte(nil), input.IdempotencyRecordRefHash...),
		Result:                   input.Result,
		ReasonCode:               input.ReasonCode,
		RiskLevel:                input.RiskLevel,
		CreatedAt:                input.CreatedAt.UTC(),
	}
	event.Payload = securityEventPayload(event, input.Payload)
	if err := audit.ValidateSecurityEvent(event); err != nil {
		return audit.SecurityEvent{}, err
	}
	for _, key := range securityEventRequiredPayload[name] {
		if _, ok := event.Payload[key]; !ok {
			return audit.SecurityEvent{}, fmt.Errorf("auth security event payload missing %s", key)
		}
	}
	return event, nil
}

func RequireProofDispatchSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireProofDispatchSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireAdapterContextMutationSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireAdapterContextMutationSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireStepUpChallengeCreationSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireStepUpChallengeCreationSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireTokenIssuanceSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireTokenIssuanceSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireTokenConsumptionSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireTokenConsumptionSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireSupportRecoveryExecutionSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireSupportRecoveryExecutionSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func RequireTwoPersonApprovalExecutionSecurityEvent(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	return requireSecurityEventMutation(ctx, writer, event, mutation)
}

func RequireTwoPersonApprovalExecutionSecurityEventTx(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	return requireSecurityEventTxMutation(ctx, writer, tx, event, mutation)
}

func requireSecurityEventMutation(ctx context.Context, writer audit.SecurityEventWriter, event audit.SecurityEvent, mutation SecurityEventMutation) error {
	if mutation == nil {
		return fmt.Errorf("auth security event mutation is required")
	}
	recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
	return fmt.Errorf("%w: transactional auth security event helper is required", audit.ErrAuditWriteFailed)
}

func requireSecurityEventTxMutation(ctx context.Context, writer audit.SecurityEventTxWriter, tx db.Tx, event audit.SecurityEvent, mutation SecurityEventTxMutation) error {
	if mutation == nil {
		return fmt.Errorf("auth security event mutation is required")
	}
	if err := audit.RequiredSecurityEventWriteTx(ctx, writer, tx, event); err != nil {
		recordAuthAuditWriteFailureFromContext(ctx, event.EventName)
		return err
	}
	return mutation(ctx, tx)
}

func securityEventPayload(event audit.SecurityEvent, input map[string]any) map[string]any {
	payload := copyPayload(input)
	payload["event_id"] = event.EventID
	payload["request_id"] = event.RequestID
	payload["result"] = event.Result
	payload["outcome"] = event.Result
	payload["reason_code"] = event.ReasonCode
	payload["risk_level"] = event.RiskLevel
	if event.TenantID != "" {
		payload["tenant_id"] = event.TenantID
	}
	if event.ActorID != "" {
		payload["actor_id"] = event.ActorID
	}
	if event.SessionID != "" && !securityEventOmitsEvidencePayload(event.EventName) {
		payload["session_id"] = event.SessionID
	}
	if securityEventOmitsEvidencePayload(event.EventName) {
		delete(payload, "session_id")
		delete(payload, "device_binding_id")
		delete(payload, "device_binding_id_hash_prefix")
	} else if stepUpEventUsesHashedDevicePayload(event.EventName) {
		delete(payload, "device_binding_id")
		if event.DeviceBindingID != "" {
			payload["device_binding_id_hash_prefix"] = safeHashPrefix("device_binding_id", event.DeviceBindingID)
		}
	} else if event.DeviceBindingID != "" {
		payload["device_binding_id"] = event.DeviceBindingID
	}
	if len(event.PhoneHMAC) > 0 {
		payload["phone_hmac"] = digestString(event.PhoneHMAC)
	}
	if len(event.IPHash) > 0 {
		payload["ip_hash"] = digestString(event.IPHash)
	}
	if event.ActionKey != "" {
		payload["action_key"] = event.ActionKey
	}
	if event.TargetHash != "" {
		payload["target_hash"] = event.TargetHash
	}
	if event.CaseID != "" {
		payload["case_id"] = event.CaseID
	}
	if len(event.IdempotencyRecordRefHash) > 0 {
		payload["idempotency_record_ref_hash"] = digestString(event.IdempotencyRecordRefHash)
	}
	return payload
}

func stepUpEventUsesHashedDevicePayload(eventName string) bool {
	switch SecurityEventName(eventName) {
	case EventAuthStepUpDenied, EventAuthStepUpConsumed:
		return true
	default:
		return false
	}
}

func securityEventOmitsEvidencePayload(eventName string) bool {
	switch SecurityEventName(eventName) {
	case EventAuthTwoPersonRequested, EventAuthTwoPersonApproved:
		return true
	default:
		return false
	}
}

func copyPayload(input map[string]any) map[string]any {
	payload := make(map[string]any, len(input)+16)
	for key, value := range input {
		if nested, ok := value.(map[string]any); ok {
			payload[key] = copyPayload(nested)
			continue
		}
		payload[key] = value
	}
	return payload
}

func digestString(value []byte) string {
	return "hmac-sha256:" + hex.EncodeToString(value)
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
