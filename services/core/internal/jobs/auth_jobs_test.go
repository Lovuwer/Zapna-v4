package jobs

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestAuthBackgroundJobDescriptorsMatchV2026Spec(t *testing.T) {
	descriptors := RequiredV2026AuthJobDescriptors()
	want := map[string]AuthJobDescriptor{
		"auth_proof_dispatcher": {
			Name:            "auth_proof_dispatcher",
			Trigger:         "proof_send_decision_queued",
			Payload:         "proof_send_decision_id",
			Retry:           AuthJobRetryPolicy{Delays: []time.Duration{30 * time.Second, 2 * time.Minute, 5 * time.Minute}, MaxAttempts: 5},
			Idempotency:     "proof_send_decision_id",
			FailBehavior:    "provider_unavailable_no_adapter_context_or_step_up_proof",
			SafePayloadKeys: []string{"proof_send_decision_id"},
		},
		"auth_phone_risk_refresh": {
			Name:            "auth_phone_risk_refresh",
			Trigger:         "scheduled_or_provider_callback",
			Payload:         "phone_hmac_batch_cursor",
			Retry:           AuthJobRetryPolicy{Delays: []time.Duration{5 * time.Minute, 30 * time.Minute}, MaxAttempts: 6},
			Idempotency:     "phone_hmac_provider_timestamp",
			FailBehavior:    "provider_unknown_high_risk_flows_deny",
			SafePayloadKeys: []string{"phone_hmac", "cursor", "provider_timestamp"},
		},
		"auth_identity_adapter_reconcile": {
			Name:            "auth_identity_adapter_reconcile",
			Trigger:         "scheduled_or_kratos_webhook",
			Payload:         "cursor_or_kratos_reference_hash",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "kratos_event_id_hash",
			FailBehavior:    "ambiguous_mapping_denies_protected_actions",
			SafePayloadKeys: []string{"cursor", "kratos_reference_hash", "kratos_event_id_hash"},
		},
		"auth_action_registry_drift_check": {
			Name:            "auth_action_registry_drift_check",
			Trigger:         "ci_and_daily_prod_check",
			Payload:         "route_inventory_hash",
			Retry:           AuthJobRetryPolicy{NoRetryInCI: true},
			Idempotency:     "registry_version",
			FailBehavior:    "block_new_protected_route_enablement",
			SafePayloadKeys: []string{"route_inventory_hash", "registry_version"},
		},
		"auth_security_event_export": {
			Name:            "auth_security_event_export",
			Trigger:         "v2_052_retention_pipeline",
			Payload:         "cursor",
			Retry:           AuthJobRetryPolicy{RetryUntilCursorStable: true},
			Idempotency:     "cursor_window",
			FailBehavior:    "stop_without_source_deletion",
			SafePayloadKeys: []string{"cursor", "window_start", "window_end"},
		},
		"auth_rate_limit_rollup": {
			Name:            "auth_rate_limit_rollup",
			Trigger:         "five_minute_schedule",
			Payload:         "redis_bucket_summaries",
			Retry:           AuthJobRetryPolicy{BestEffort: true},
			Idempotency:     "bucket_window",
			FailBehavior:    "metrics_only",
			SafePayloadKeys: []string{"bucket_id", "window_start", "window_end"},
		},
		"auth_two_person_expiry": {
			Name:            "auth_two_person_expiry",
			Trigger:         "every_minute",
			Payload:         "approval_expiry_cursor",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "request_id",
			FailBehavior:    "expire_pending_prevent_downstream_execution",
			SafePayloadKeys: []string{"request_id", "cursor"},
		},
		"auth_support_recovery_expiry": {
			Name:            "auth_support_recovery_expiry",
			Trigger:         "every_five_minutes",
			Payload:         "recovery_case_cursor",
			Retry:           AuthJobRetryPolicy{MaxAttempts: 3},
			Idempotency:     "case_id",
			FailBehavior:    "expire_stale_keep_risk_locked",
			SafePayloadKeys: []string{"case_id", "cursor"},
		},
	}
	if len(descriptors) != len(want) {
		t.Fatalf("descriptor count = %d, want %d: %#v", len(descriptors), len(want), descriptors)
	}
	for _, descriptor := range descriptors {
		expected, ok := want[descriptor.Name]
		if !ok {
			t.Fatalf("unexpected descriptor %q", descriptor.Name)
		}
		if !reflect.DeepEqual(descriptor, expected) {
			t.Fatalf("descriptor %s = %#v, want %#v", descriptor.Name, descriptor, expected)
		}
	}
}

func TestAuthProofDispatcherMarksProviderUnavailableAndUsesDecisionIdempotency(t *testing.T) {
	store := &recordingAuthProofDispatcherStore{}
	tenant, tenantRunner := newRecordingAuthTenantContext()
	job := AuthProofDispatcherJob{
		Store:  store,
		Tenant: tenant,
		Sender: AuthProofSenderFunc(func(context.Context, AuthProofDispatchInput) error {
			return ErrAuthJobProviderUnavailable
		}),
	}
	result, err := job.Run(context.Background(), AuthProofDispatchInput{ProofSendDecisionID: "11111111-1111-4111-8111-111111111111"})
	if err != nil {
		t.Fatalf("proof dispatcher run returned error: %v", err)
	}
	if result.IdempotencyKey != "11111111-1111-4111-8111-111111111111" ||
		result.Outcome != "provider_unavailable" ||
		result.FailBehavior != "provider_unavailable_no_adapter_context_or_step_up_proof" {
		t.Fatalf("proof dispatcher result = %#v", result)
	}
	if store.providerUnavailableDecisionID != result.IdempotencyKey || store.acceptedContextOrProof {
		t.Fatalf("provider unavailable store state = %#v", store)
	}
	if len(tenantRunner.works) != 1 || tenantRunner.works[0].SourceType != "auth_proof_send_decision" || tenantRunner.works[0].IdempotencyKey != result.IdempotencyKey {
		t.Fatalf("tenant-scoped proof dispatch work = %#v", tenantRunner.works)
	}
}

func TestAuthProofDispatcherExactDuplicateReplaysWithoutSendingAgain(t *testing.T) {
	store := &recordingAuthProofDispatcherStore{}
	tenant, _ := newRecordingAuthTenantContext()
	var sends int
	job := AuthProofDispatcherJob{
		Store:  store,
		Tenant: tenant,
		Sender: AuthProofSenderFunc(func(context.Context, AuthProofDispatchInput) error {
			sends++
			return nil
		}),
	}

	first, err := job.Run(context.Background(), AuthProofDispatchInput{ProofSendDecisionID: "55555555-5555-4555-8555-555555555555"})
	if err != nil {
		t.Fatalf("first proof dispatch returned error: %v", err)
	}
	replay, err := job.Run(context.Background(), AuthProofDispatchInput{ProofSendDecisionID: "55555555-5555-4555-8555-555555555555"})
	if err != nil {
		t.Fatalf("replay proof dispatch returned error: %v", err)
	}

	if sends != 1 {
		t.Fatalf("proof sender calls = %d, want durable replay with one send", sends)
	}
	if !reflect.DeepEqual(replay, first) {
		t.Fatalf("replay result = %#v, want exact stored result %#v", replay, first)
	}
}

func TestAuthProofDispatcherIdempotencyIsSeparatedPerTenant(t *testing.T) {
	idempotencyStore := idempotency.NewMemoryStore()
	tenantA, _ := newRecordingAuthTenantContextForTenant("tenant-a", idempotencyStore)
	tenantB, _ := newRecordingAuthTenantContextForTenant("tenant-b", idempotencyStore)
	var sends int
	sender := AuthProofSenderFunc(func(context.Context, AuthProofDispatchInput) error {
		sends++
		return nil
	})
	input := AuthProofDispatchInput{ProofSendDecisionID: "66666666-6666-4666-8666-666666666666"}

	if _, err := (AuthProofDispatcherJob{Store: &recordingAuthProofDispatcherStore{}, Tenant: tenantA, Sender: sender}).Run(context.Background(), input); err != nil {
		t.Fatalf("tenant-a proof dispatch returned error: %v", err)
	}
	if _, err := (AuthProofDispatcherJob{Store: &recordingAuthProofDispatcherStore{}, Tenant: tenantB, Sender: sender}).Run(context.Background(), input); err != nil {
		t.Fatalf("tenant-b proof dispatch returned error: %v", err)
	}

	if sends != 2 {
		t.Fatalf("proof sender calls across tenants = %d, want one execution per tenant", sends)
	}
}

func TestAuthTenantRunRejectsConflictingReplayBeforeTenantWork(t *testing.T) {
	tenant, runner := newRecordingAuthTenantContext()
	var calls int
	first := authTenantWorkInput{
		SourceType:       "auth_proof_send_decision",
		SourceID:         "77777777-7777-4777-8777-777777777777",
		IdempotencyScope: "auth.proof_dispatcher.v1",
		IdempotencyKey:   "proof-dispatch-conflict-key",
		Reason:           "auth_proof_dispatcher",
	}
	if err := tenant.run(context.Background(), first, func(context.Context) error {
		calls++
		return nil
	}); err != nil {
		t.Fatalf("first tenant run returned error: %v", err)
	}

	conflict := first
	conflict.SourceID = "88888888-8888-4888-8888-888888888888"
	if err := tenant.run(context.Background(), conflict, func(context.Context) error {
		calls++
		return nil
	}); !errors.Is(err, ErrAuthJobIdempotencyKeyReuse) {
		t.Fatalf("conflicting tenant run error = %v, want ErrAuthJobIdempotencyKeyReuse", err)
	}
	if calls != 1 || len(runner.works) != 1 {
		t.Fatalf("conflicting replay executed tenant work: calls=%d works=%#v", calls, runner.works)
	}
}

func TestNewDBAuthTenantContextWiresDurableIdempotencyStore(t *testing.T) {
	resolver := SourceResolverFunc(func(context.Context, SourceRef) (ResolvedSource, error) {
		return ResolvedSource{TenantID: "tenant-a"}, nil
	})
	tenant := NewDBAuthTenantContext(resolver, "db-beginner", WorkerRunOptions{Reason: "auth_test"})
	if tenant.Resolver == nil || tenant.Runner == nil || tenant.IdempotencyStore == nil {
		t.Fatalf("db auth tenant context missing concrete wiring: %#v", tenant)
	}
	if _, ok := tenant.Runner.(DBTenantRunner); !ok {
		t.Fatalf("tenant runner type = %T, want DBTenantRunner", tenant.Runner)
	}
	if _, ok := tenant.IdempotencyStore.(*idempotency.PostgresStore); !ok {
		t.Fatalf("idempotency store type = %T, want *idempotency.PostgresStore", tenant.IdempotencyStore)
	}
}

func TestAuthPhoneRiskRefreshMarksProviderUnknownAndRejectsUnsafePayloads(t *testing.T) {
	store := &recordingAuthPhoneRiskRefreshStore{}
	tenant, _ := newRecordingAuthTenantContext()
	job := AuthPhoneRiskRefreshJob{
		Store:  store,
		Tenant: tenant,
		Provider: AuthPhoneRiskProviderFunc(func(context.Context, AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error) {
			return AuthPhoneRiskProviderResult{}, ErrAuthJobProviderUnavailable
		}),
	}
	providerTime := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	result, err := job.Run(context.Background(), AuthPhoneRiskRefreshInput{
		PhoneHMAC:         strings.Repeat("a", 64),
		ProviderTimestamp: providerTime,
	})
	if err != nil {
		t.Fatalf("phone risk refresh run returned error: %v", err)
	}
	if result.IdempotencyKey != strings.Repeat("a", 64)+"@2026-06-30T12:00:00Z" || result.Outcome != "provider_unknown" {
		t.Fatalf("phone risk result = %#v", result)
	}
	if store.state != "provider_unknown" || !store.highRiskFlowsDeny {
		t.Fatalf("phone risk store = %#v", store)
	}
	if _, err := job.Run(context.Background(), AuthPhoneRiskRefreshInput{PhoneHMAC: "+919876543210", ProviderTimestamp: providerTime}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("unsafe phone payload error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if _, err := job.Run(context.Background(), AuthPhoneRiskRefreshInput{PhoneHMAC: strings.Repeat("a", 64), Cursor: "cursor-9876543210", ProviderTimestamp: providerTime}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("unsafe phone cursor payload error = %v, want ErrUnsafeAuthJobPayload", err)
	}
}

func TestAuthPhoneRiskRefreshRejectsProviderResultHMACRetargeting(t *testing.T) {
	store := &recordingAuthPhoneRiskRefreshStore{}
	tenant, _ := newRecordingAuthTenantContext()
	inputHMAC := strings.Repeat("d", 64)
	job := AuthPhoneRiskRefreshJob{
		Store:  store,
		Tenant: tenant,
		Provider: AuthPhoneRiskProviderFunc(func(context.Context, AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error) {
			return AuthPhoneRiskProviderResult{
				PhoneHMAC:         strings.Repeat("e", 64),
				RiskState:         "low",
				ProviderCheckedAt: time.Date(2026, 6, 30, 12, 1, 0, 0, time.UTC),
			}, nil
		}),
	}
	_, err := job.Run(context.Background(), AuthPhoneRiskRefreshInput{
		PhoneHMAC:         inputHMAC,
		ProviderTimestamp: time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("provider HMAC retargeting error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if store.updatedResult.PhoneHMAC != "" {
		t.Fatalf("mismatched provider result must not be persisted: %#v", store.updatedResult)
	}
}

func TestAuthPhoneRiskRefreshRejectsMissingProviderResultHMAC(t *testing.T) {
	store := &recordingAuthPhoneRiskRefreshStore{}
	tenant, _ := newRecordingAuthTenantContext()
	inputHMAC := strings.Repeat("d", 64)
	job := AuthPhoneRiskRefreshJob{
		Store:  store,
		Tenant: tenant,
		Provider: AuthPhoneRiskProviderFunc(func(context.Context, AuthPhoneRiskRefreshInput) (AuthPhoneRiskProviderResult, error) {
			return AuthPhoneRiskProviderResult{
				RiskState:         "low",
				ProviderCheckedAt: time.Date(2026, 6, 30, 12, 1, 0, 0, time.UTC),
			}, nil
		}),
	}
	_, err := job.Run(context.Background(), AuthPhoneRiskRefreshInput{
		PhoneHMAC:         inputHMAC,
		ProviderTimestamp: time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	})
	if !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("missing provider HMAC error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if store.updatedResult.PhoneHMAC != "" {
		t.Fatalf("unbound provider result must not be persisted: %#v", store.updatedResult)
	}
}

func TestAuthIdentityAdapterReconcileDeniesAmbiguousMappings(t *testing.T) {
	store := &recordingAuthIdentityReconcileStore{ambiguous: true}
	tenant, _ := newRecordingAuthTenantContext()
	job := AuthIdentityAdapterReconcileJob{Store: store, Tenant: tenant}
	result, err := job.Run(context.Background(), AuthIdentityAdapterReconcileInput{KratosEventIDHash: strings.Repeat("b", 64)})
	if err != nil {
		t.Fatalf("identity reconcile run returned error: %v", err)
	}
	if result.IdempotencyKey != strings.Repeat("b", 64) || !result.ProtectedActionsDenied {
		t.Fatalf("identity reconcile result = %#v", result)
	}
	if !store.deniedAmbiguous {
		t.Fatalf("ambiguous mapping was not denied: %#v", store)
	}
	referenceOnly, err := job.Run(context.Background(), AuthIdentityAdapterReconcileInput{KratosReferenceHash: strings.Repeat("f", 64)})
	if err != nil {
		t.Fatalf("identity reconcile reference-only run returned error: %v", err)
	}
	if referenceOnly.IdempotencyKey != strings.Repeat("f", 64) {
		t.Fatalf("identity reconcile reference-only idempotency = %#v", referenceOnly)
	}
}

func TestAuthIdentityAdapterReconcileSupportsScheduledCursorPayload(t *testing.T) {
	store := &recordingAuthIdentityReconcileStore{}
	tenant, _ := newRecordingAuthTenantContext()
	result, err := (AuthIdentityAdapterReconcileJob{Store: store, Tenant: tenant}).Run(context.Background(), AuthIdentityAdapterReconcileInput{Cursor: "identity-cursor-001"})
	if err != nil {
		t.Fatalf("identity reconcile cursor run returned error: %v", err)
	}
	if !strings.HasPrefix(result.IdempotencyKey, "cursor:") || result.Outcome != "reconciled" {
		t.Fatalf("identity reconcile cursor result = %#v", result)
	}
}

func TestAuthJobsRejectUnsafeOpaqueCursorPayloads(t *testing.T) {
	unsafeCursor := "cursor-token-+919876543210"
	tenant, _ := newRecordingAuthTenantContext()
	if _, err := (AuthIdentityAdapterReconcileJob{Store: &recordingAuthIdentityReconcileStore{}, Tenant: tenant}).Run(context.Background(), AuthIdentityAdapterReconcileInput{Cursor: unsafeCursor, KratosEventIDHash: strings.Repeat("f", 64)}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("identity reconcile unsafe cursor error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if _, err := (AuthSecurityEventExportJob{Store: &recordingAuthSecurityEventExportStore{}, IdempotencyStore: idempotency.NewMemoryStore()}).Run(context.Background(), AuthSecurityEventExportInput{
		Cursor:      unsafeCursor,
		WindowStart: time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("security export unsafe cursor error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if _, err := (AuthTwoPersonExpiryJob{Store: &recordingAuthTwoPersonExpiryStore{}, Tenant: tenant}).Run(context.Background(), AuthTwoPersonExpiryInput{Cursor: unsafeCursor, RequestID: "11111111-1111-4111-8111-111111111111"}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("two-person expiry unsafe cursor error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	if _, err := (AuthSupportRecoveryExpiryJob{Store: &recordingAuthSupportRecoveryExpiryStore{}, Tenant: tenant}).Run(context.Background(), AuthSupportRecoveryExpiryInput{Cursor: unsafeCursor, CaseID: "22222222-2222-4222-8222-222222222222"}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("support recovery expiry unsafe cursor error = %v, want ErrUnsafeAuthJobPayload", err)
	}
	for _, raw := range []string{"9876543210", "cursor-9876543210", "zs_11111111-22222222-33333333-44444444", "eyJhbGciOi.fake.jwt", "kratos-session-ref-001"} {
		if safeOpaqueIdentifier(raw) {
			t.Fatalf("safeOpaqueIdentifier(%q) = true, want false", raw)
		}
	}
}

func TestAuthRegistryDriftCheckBlocksProtectedRouteEnablement(t *testing.T) {
	store := &recordingAuthRegistryDriftStore{mismatches: []string{"route_missing_action"}}
	result, err := (AuthActionRegistryDriftCheckJob{Store: store, IdempotencyStore: idempotency.NewMemoryStore()}).Run(context.Background(), AuthActionRegistryDriftCheckInput{
		RouteInventoryHash: strings.Repeat("c", 64),
		RegistryVersion:    "v2-026-shadow-1",
		CI:                 true,
	})
	if !errors.Is(err, ErrAuthActionRegistryDrift) {
		t.Fatalf("registry drift check run error = %v, want ErrAuthActionRegistryDrift", err)
	}
	if !result.BlockProtectedRouteEnablement || result.Retry.NoRetryInCI != true || result.IdempotencyKey != "v2-026-shadow-1" {
		t.Fatalf("registry drift result = %#v", result)
	}
}

func TestAuthSecurityEventExportStopsWithoutSourceDeletionOnFailure(t *testing.T) {
	store := &recordingAuthSecurityEventExportStore{exportErr: errors.New("export sink unavailable")}
	_, err := (AuthSecurityEventExportJob{Store: store, IdempotencyStore: idempotency.NewMemoryStore()}).Run(context.Background(), AuthSecurityEventExportInput{
		Cursor:      "cursor-001",
		WindowStart: time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	})
	if err == nil {
		t.Fatal("security event export returned nil error, want export failure")
	}
	if store.deletedSource || store.advancedCursor {
		t.Fatalf("export failure must not delete or advance source rows: %#v", store)
	}
}

func TestAuthSecurityEventExportExactDuplicateReplaysWithoutExportingAgain(t *testing.T) {
	store := &recordingAuthSecurityEventExportStore{}
	idempotencyStore := idempotency.NewMemoryStore()
	job := AuthSecurityEventExportJob{Store: store, IdempotencyStore: idempotencyStore}
	input := AuthSecurityEventExportInput{
		Cursor:      "cursor-001",
		WindowStart: time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
	}

	first, err := job.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("first security event export returned error: %v", err)
	}
	replay, err := job.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("replay security event export returned error: %v", err)
	}

	if store.exports != 1 || store.advanced != 1 {
		t.Fatalf("security export side effects exports=%d advanced=%d, want one each", store.exports, store.advanced)
	}
	if !reflect.DeepEqual(replay, first) {
		t.Fatalf("security export replay result = %#v, want %#v", replay, first)
	}
}

func TestAuthRateLimitRollupIsBestEffortMetricsOnly(t *testing.T) {
	store := &recordingAuthRateLimitRollupStore{err: errors.New("redis unavailable")}
	result, err := (AuthRateLimitRollupJob{Store: store, IdempotencyStore: idempotency.NewMemoryStore()}).Run(context.Background(), AuthRateLimitRollupInput{
		BucketID:    strings.Repeat("a", 64),
		WindowStart: time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 6, 30, 12, 5, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("rate-limit rollup returned error = %v, want best-effort nil", err)
	}
	if !result.BestEffort || result.Outcome != "metrics_unavailable" {
		t.Fatalf("rate-limit rollup result = %#v", result)
	}
	if _, err := (AuthRateLimitRollupJob{Store: store, IdempotencyStore: idempotency.NewMemoryStore()}).Run(context.Background(), AuthRateLimitRollupInput{
		BucketID:    "+919876543210",
		WindowStart: time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC),
		WindowEnd:   time.Date(2026, 6, 30, 12, 5, 0, 0, time.UTC),
	}); !errors.Is(err, ErrUnsafeAuthJobPayload) {
		t.Fatalf("unsafe rate-limit bucket error = %v, want ErrUnsafeAuthJobPayload", err)
	}
}

func TestExpiryJobsExpireRowsAndKeepDownstreamExecutionFailClosed(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	tenant, tenantRunner := newRecordingAuthTenantContext()
	twoPersonStore := &recordingAuthTwoPersonExpiryStore{expired: 2}
	twoPerson, err := (AuthTwoPersonExpiryJob{Store: twoPersonStore, Tenant: tenant, Now: func() time.Time { return now }}).Run(context.Background(), AuthTwoPersonExpiryInput{
		Cursor:    "approval-cursor",
		RequestID: "33333333-3333-4333-8333-333333333333",
	})
	if err != nil {
		t.Fatalf("two-person expiry run returned error: %v", err)
	}
	if twoPerson.IdempotencyKey != "33333333-3333-4333-8333-333333333333" || twoPerson.Cadence != time.Minute || twoPerson.Expired != 2 || !twoPerson.PreventsDownstreamExecution {
		t.Fatalf("two-person expiry result = %#v", twoPerson)
	}

	recoveryStore := &recordingAuthSupportRecoveryExpiryStore{expired: 3}
	recovery, err := (AuthSupportRecoveryExpiryJob{Store: recoveryStore, Tenant: tenant, Now: func() time.Time { return now }}).Run(context.Background(), AuthSupportRecoveryExpiryInput{
		Cursor: "case-cursor",
		CaseID: "44444444-4444-4444-8444-444444444444",
	})
	if err != nil {
		t.Fatalf("support recovery expiry run returned error: %v", err)
	}
	if recovery.IdempotencyKey != "44444444-4444-4444-8444-444444444444" || recovery.Cadence != 5*time.Minute || recovery.Expired != 3 || !recovery.KeepsRiskLocked {
		t.Fatalf("support recovery expiry result = %#v", recovery)
	}
	if len(tenantRunner.works) != 2 ||
		tenantRunner.works[0].SourceType != "auth_two_person_approval" ||
		tenantRunner.works[1].SourceType != "auth_support_recovery_case" {
		t.Fatalf("expiry tenant work = %#v", tenantRunner.works)
	}
}

func TestAuthTenantScopedJobsRequireTenantDerivation(t *testing.T) {
	_, err := (AuthProofDispatcherJob{
		Store: &recordingAuthProofDispatcherStore{},
		Sender: AuthProofSenderFunc(func(context.Context, AuthProofDispatchInput) error {
			return nil
		}),
	}).Run(context.Background(), AuthProofDispatchInput{ProofSendDecisionID: "11111111-1111-4111-8111-111111111111"})
	if !errors.Is(err, ErrInvalidWorkerSource) {
		t.Fatalf("proof dispatcher without tenant derivation error = %v, want ErrInvalidWorkerSource", err)
	}
}

type recordingAuthProofDispatcherStore struct {
	providerUnavailableDecisionID string
	acceptedContextOrProof        bool
}

func (r *recordingAuthProofDispatcherStore) MarkProofProviderUnavailable(_ context.Context, decisionID string) error {
	r.providerUnavailableDecisionID = decisionID
	return nil
}

type recordingAuthPhoneRiskRefreshStore struct {
	state             string
	highRiskFlowsDeny bool
	updatedResult     AuthPhoneRiskProviderResult
}

func (r *recordingAuthPhoneRiskRefreshStore) MarkPhoneRiskProviderUnknown(_ context.Context, phoneHMAC string, _ time.Time) error {
	r.state = "provider_unknown"
	r.highRiskFlowsDeny = phoneHMAC != ""
	return nil
}

func (r *recordingAuthPhoneRiskRefreshStore) UpdatePhoneRiskFromProvider(_ context.Context, result AuthPhoneRiskProviderResult) error {
	r.updatedResult = result
	return nil
}

type recordingAuthIdentityReconcileStore struct {
	ambiguous       bool
	deniedAmbiguous bool
}

func (r *recordingAuthIdentityReconcileStore) ReconcileIdentityAdapter(context.Context, AuthIdentityAdapterReconcileInput) (AuthIdentityAdapterReconcileDecision, error) {
	return AuthIdentityAdapterReconcileDecision{Ambiguous: r.ambiguous}, nil
}

func (r *recordingAuthIdentityReconcileStore) DenyAmbiguousMapping(context.Context, AuthIdentityAdapterReconcileInput) error {
	r.deniedAmbiguous = true
	return nil
}

type recordingAuthRegistryDriftStore struct {
	mismatches []string
}

func (r *recordingAuthRegistryDriftStore) CompareAuthActionRegistry(context.Context, AuthActionRegistryDriftCheckInput) ([]string, error) {
	return r.mismatches, nil
}

type recordingAuthSecurityEventExportStore struct {
	exportErr      error
	deletedSource  bool
	advancedCursor bool
	exports        int
	advanced       int
}

func (r *recordingAuthSecurityEventExportStore) ExportAuthSecurityEvents(context.Context, AuthSecurityEventExportInput) error {
	r.exports++
	return r.exportErr
}

func (r *recordingAuthSecurityEventExportStore) AdvanceAuthSecurityEventCursor(context.Context, AuthSecurityEventExportInput) error {
	r.advancedCursor = true
	r.advanced++
	return nil
}

func (r *recordingAuthSecurityEventExportStore) DeleteExportedAuthSecurityEvents(context.Context, AuthSecurityEventExportInput) error {
	r.deletedSource = true
	return nil
}

type recordingAuthRateLimitRollupStore struct {
	err error
}

func (r *recordingAuthRateLimitRollupStore) RollupAuthRateLimitMetrics(context.Context, AuthRateLimitRollupInput) error {
	return r.err
}

type recordingAuthTwoPersonExpiryStore struct {
	expired int
}

func (r *recordingAuthTwoPersonExpiryStore) ExpireTwoPersonApprovals(context.Context, AuthTwoPersonExpiryInput) (int, error) {
	return r.expired, nil
}

type recordingAuthSupportRecoveryExpiryStore struct {
	expired int
}

func (r *recordingAuthSupportRecoveryExpiryStore) ExpireSupportRecoveryCases(context.Context, AuthSupportRecoveryExpiryInput) (int, error) {
	return r.expired, nil
}

type recordingAuthTenantRunner struct {
	works []TenantWork
}

func newRecordingAuthTenantContext() (AuthTenantContext, *recordingAuthTenantRunner) {
	return newRecordingAuthTenantContextForTenant("tenant-a", idempotency.NewMemoryStore())
}

func newRecordingAuthTenantContextForTenant(tenantID string, idempotencyStore idempotency.Store) (AuthTenantContext, *recordingAuthTenantRunner) {
	runner := &recordingAuthTenantRunner{}
	return AuthTenantContext{
		Resolver: SourceResolverFunc(func(_ context.Context, source SourceRef) (ResolvedSource, error) {
			return ResolvedSource{TenantID: tenantID, ObjectID: source.ID}, nil
		}),
		Runner:           runner,
		IdempotencyStore: idempotencyStore,
		Options: WorkerRunOptions{
			IdempotencyStore: idempotencyStore,
			AuditWriter:      &audit.MemoryWriter{},
		},
	}, runner
}

func (r *recordingAuthTenantRunner) WithTenant(ctx context.Context, work TenantWork, fn func(context.Context) error) error {
	r.works = append(r.works, work)
	return fn(ctx)
}
