package jobs

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/zapna/core/internal/idempotency"
)

var (
	ErrAuthJobProviderUnavailable = errors.New("auth job provider unavailable")
	ErrUnsafeAuthJobPayload       = errors.New("auth job payload must use safe hashes or opaque identifiers")

	safeOpaqueUUIDPattern     = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	rawPhoneIdentifierPattern = regexp.MustCompile(`(^|[^0-9])(?:91)?[6-9][0-9]{9}($|[^0-9])`)
)

type AuthJobRetryPolicy struct {
	Delays                 []time.Duration
	MaxAttempts            int
	NoRetryInCI            bool
	RetryUntilCursorStable bool
	BestEffort             bool
}

type AuthJobDescriptor struct {
	Name            string
	Trigger         string
	Payload         string
	Retry           AuthJobRetryPolicy
	Idempotency     string
	FailBehavior    string
	SafePayloadKeys []string
}

type AuthTenantContext struct {
	Resolver         SourceResolver
	Runner           TenantRunner
	IdempotencyStore idempotency.Store
	Options          WorkerRunOptions
}

type AuthProofDispatchInput struct {
	ProofSendDecisionID string
}

type AuthProofDispatchResult struct {
	IdempotencyKey string
	Outcome        string
	FailBehavior   string
	Retry          AuthJobRetryPolicy
}

type AuthProofDispatcherStore interface {
	MarkProofProviderUnavailable(context.Context, string) error
}

type AuthProofSender interface {
	SendAuthProof(context.Context, AuthProofDispatchInput) error
}

type AuthProofSenderFunc func(context.Context, AuthProofDispatchInput) error

func (f AuthProofSenderFunc) SendAuthProof(ctx context.Context, input AuthProofDispatchInput) error {
	return f(ctx, input)
}

type AuthProofDispatcherJob struct {
	Store  AuthProofDispatcherStore
	Sender AuthProofSender
	Tenant AuthTenantContext
}

func (j AuthProofDispatcherJob) Run(ctx context.Context, input AuthProofDispatchInput) (AuthProofDispatchResult, error) {
	descriptor := authJobDescriptorByName("auth_proof_dispatcher")
	if !safeOpaqueIdentifier(input.ProofSendDecisionID) {
		return AuthProofDispatchResult{}, ErrUnsafeAuthJobPayload
	}
	if j.Store == nil || j.Sender == nil {
		return AuthProofDispatchResult{}, errors.New("auth proof dispatcher store and sender are required")
	}
	result := AuthProofDispatchResult{
		IdempotencyKey: input.ProofSendDecisionID,
		FailBehavior:   descriptor.FailBehavior,
		Retry:          descriptor.Retry,
	}
	err := j.Tenant.runResult(ctx, authTenantWorkInput{
		SourceType:       "auth_proof_send_decision",
		SourceID:         input.ProofSendDecisionID,
		IdempotencyScope: "auth.proof_dispatcher.v1",
		IdempotencyKey:   result.IdempotencyKey,
		Reason:           descriptor.Name,
	}, &result, func(unitCtx context.Context) error {
		if err := j.Sender.SendAuthProof(unitCtx, input); err != nil {
			if errors.Is(err, ErrAuthJobProviderUnavailable) {
				if markErr := j.Store.MarkProofProviderUnavailable(unitCtx, input.ProofSendDecisionID); markErr != nil {
					return markErr
				}
				result.Outcome = "provider_unavailable"
				return nil
			}
			return err
		}
		result.Outcome = "sent"
		return nil
	})
	if err != nil {
		return AuthProofDispatchResult{}, err
	}
	return result, nil
}

func RequiredV2026AuthJobDescriptors() []AuthJobDescriptor {
	return []AuthJobDescriptor{
		{
			Name:            "auth_proof_dispatcher",
			Trigger:         "proof_send_decision_queued",
			Payload:         "proof_send_decision_id",
			Retry:           AuthJobRetryPolicy{Delays: []time.Duration{30 * time.Second, 2 * time.Minute, 5 * time.Minute}, MaxAttempts: 5},
			Idempotency:     "proof_send_decision_id",
			FailBehavior:    "provider_unavailable_no_adapter_context_or_step_up_proof",
			SafePayloadKeys: []string{"proof_send_decision_id"},
		},
		{
			Name:            "auth_phone_risk_refresh",
			Trigger:         "scheduled_or_provider_callback",
			Payload:         "phone_hmac_batch_cursor",
			Retry:           AuthJobRetryPolicy{Delays: []time.Duration{5 * time.Minute, 30 * time.Minute}, MaxAttempts: 6},
			Idempotency:     "phone_hmac_provider_timestamp",
			FailBehavior:    "provider_unknown_high_risk_flows_deny",
			SafePayloadKeys: []string{"phone_hmac", "cursor", "provider_timestamp"},
		},
		{
			Name:            "auth_identity_adapter_reconcile",
			Trigger:         "scheduled_or_kratos_webhook",
			Payload:         "cursor_or_kratos_reference_hash",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "kratos_event_id_hash",
			FailBehavior:    "ambiguous_mapping_denies_protected_actions",
			SafePayloadKeys: []string{"cursor", "kratos_reference_hash", "kratos_event_id_hash"},
		},
		{
			Name:            "auth_action_registry_drift_check",
			Trigger:         "ci_and_daily_prod_check",
			Payload:         "route_inventory_hash",
			Retry:           AuthJobRetryPolicy{NoRetryInCI: true},
			Idempotency:     "registry_version",
			FailBehavior:    "block_new_protected_route_enablement",
			SafePayloadKeys: []string{"route_inventory_hash", "registry_version"},
		},
		{
			Name:            "auth_security_event_export",
			Trigger:         "v2_052_retention_pipeline",
			Payload:         "cursor",
			Retry:           AuthJobRetryPolicy{RetryUntilCursorStable: true},
			Idempotency:     "cursor_window",
			FailBehavior:    "stop_without_source_deletion",
			SafePayloadKeys: []string{"cursor", "window_start", "window_end"},
		},
		{
			Name:            "auth_rate_limit_rollup",
			Trigger:         "five_minute_schedule",
			Payload:         "redis_bucket_summaries",
			Retry:           AuthJobRetryPolicy{BestEffort: true},
			Idempotency:     "bucket_window",
			FailBehavior:    "metrics_only",
			SafePayloadKeys: []string{"bucket_id", "window_start", "window_end"},
		},
		{
			Name:            "auth_two_person_expiry",
			Trigger:         "every_minute",
			Payload:         "approval_expiry_cursor",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "request_id",
			FailBehavior:    "expire_pending_prevent_downstream_execution",
			SafePayloadKeys: []string{"request_id", "cursor"},
		},
		{
			Name:            "auth_support_recovery_expiry",
			Trigger:         "every_five_minutes",
			Payload:         "recovery_case_cursor",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "case_id",
			FailBehavior:    "expire_stale_keep_risk_locked",
			SafePayloadKeys: []string{"case_id", "cursor"},
		},
	}
}

func authJobDescriptorByName(name string) AuthJobDescriptor {
	for _, descriptor := range RequiredV2026AuthJobDescriptors() {
		if descriptor.Name == name {
			return descriptor
		}
	}
	return AuthJobDescriptor{Name: name}
}

type authTenantWorkInput struct {
	SourceType       string
	SourceID         string
	IdempotencyScope string
	IdempotencyKey   string
	Reason           string
}

func safeOpaqueIdentifier(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if len(value) < 6 || len(value) > 200 {
		return false
	}
	lower := strings.ToLower(value)
	if strings.Contains(lower, "bearer") || strings.Contains(lower, "token") || strings.Contains(lower, "otp") || strings.Contains(lower, "session") || strings.Contains(lower, "kratos") || strings.HasPrefix(lower, "zs_") {
		return false
	}
	if strings.Count(value, ".") >= 2 {
		return false
	}
	if safeOpaqueUUIDPattern.MatchString(value) {
		return true
	}
	if rawPhoneIdentifierPattern.MatchString(value) {
		return false
	}
	allDigits := true
	for _, char := range value {
		switch {
		case char >= '0' && char <= '9':
		case char >= 'a' && char <= 'z':
			allDigits = false
		case char >= 'A' && char <= 'Z':
			allDigits = false
		case char == '-' || char == '_' || char == '.':
			allDigits = false
		default:
			return false
		}
	}
	return !allDigits
}
