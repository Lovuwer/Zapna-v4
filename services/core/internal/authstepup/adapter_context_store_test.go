package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
	"github.com/zapna/core/internal/observability"
)

func TestAdapterContextStoreInterfaceRequiresAtomicDeviceMutation(t *testing.T) {
	interfaceType := reflect.TypeOf((*AdapterContextStore)(nil)).Elem()
	if _, ok := interfaceType.MethodByName("UpdateDeviceStatusWithSecurityEventAndIdempotency"); !ok {
		t.Fatalf("AdapterContextStore must require atomic security-event, device-mutation, and idempotency completion")
	}
	if _, ok := interfaceType.MethodByName("UpdateDeviceStatus"); ok {
		t.Fatalf("AdapterContextStore must not expose non-atomic raw device status mutation")
	}
}

func TestAdapterContextExactReplayDoesNotDuplicateDeviceMutation(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      "11111111-1111-4111-8111-111111111111",
			ActorType:    ActorTypeCustomer,
			Version:      "test",
			Capabilities: []string{"customer.account.read"},
			LoadedAt:     now,
			ExpiresAt:    now.Add(time.Hour),
		},
	}
	writer := &audit.MemorySecurityEventWriter{}
	service := testAdapterContextService(t, store, writer, now)

	first, err := service.ValidateAdapterContext(context.Background(), validAdapterContextRequest(now))
	if err != nil {
		t.Fatalf("first ValidateAdapterContext error = %v", err)
	}
	if !first.Decision.Allowed || first.Replayed {
		t.Fatalf("first result = %#v", first)
	}

	replayReq := validAdapterContextRequest(now)
	replayReq.RequestID = "33333333-3333-4333-8333-333333333334"
	replayReq.CorrelationID = "corr-b"
	replay, err := service.ValidateAdapterContext(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("replay ValidateAdapterContext error = %v", err)
	}
	if !replay.Decision.Allowed || !replay.Replayed {
		t.Fatalf("replay result = %#v", replay)
	}
	if replay.Context.SessionID != first.Context.SessionID {
		t.Fatalf("replay session_id = %q, want %q", replay.Context.SessionID, first.Context.SessionID)
	}
	if got := store.deviceMutations.Load(); got != 0 {
		t.Fatalf("accepted replay created device posture mutations = %d, want 0", got)
	}
	if len(writer.Events) != 2 ||
		writer.Events[0].EventName != string(EventAuthIdentityAdapterAccepted) ||
		writer.Events[1].EventName != string(EventAuthIdentityAdapterReconciled) {
		t.Fatalf("security events = %#v", writer.Events)
	}
}

func TestAdapterContextOperationalLogIncludesSafeKnownContext(t *testing.T) {
	observability.ResetAuthRuntimeTelemetryForTest()
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      "11111111-1111-4111-8111-111111111111",
			ActorType:    ActorTypeCustomer,
			Version:      "test",
			Capabilities: []string{"customer.account.read"},
			LoadedAt:     now,
			ExpiresAt:    now.Add(time.Hour),
		},
	}
	service := testAdapterContextService(t, store, &audit.MemorySecurityEventWriter{}, now)
	request := validAdapterContextRequest(now)
	request.TenantID = "33333333-3333-4333-8333-333333333333"

	if _, err := service.ValidateAdapterContext(context.Background(), request); err != nil {
		t.Fatalf("ValidateAdapterContext error = %v", err)
	}

	logs := observability.RuntimeAuthLogFields()
	if len(logs) == 0 {
		t.Fatalf("expected adapter context operational log")
	}
	log := logs[len(logs)-1]
	for field, prefix := range map[string]string{
		"tenant_id":         "tenant:sha256:",
		"actor_id":          "actor:sha256:",
		"session_id":        "session:sha256:",
		"device_binding_id": "device:sha256:",
	} {
		if !strings.HasPrefix(log[field], prefix) {
			t.Fatalf("log field %s = %q, want safe %s reference in %#v", field, log[field], prefix, log)
		}
	}
}

func TestAdapterContextSameKeyDifferentCanonicalHashReturnsConflict(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:   "11111111-1111-4111-8111-111111111111",
			ActorType: ActorTypeCustomer,
			Version:   "test",
			LoadedAt:  now,
			ExpiresAt: now.Add(time.Hour),
		},
	}
	writer := &audit.MemorySecurityEventWriter{}
	service := testAdapterContextService(t, store, writer, now)

	if _, err := service.ValidateAdapterContext(context.Background(), validAdapterContextRequest(now)); err != nil {
		t.Fatalf("first ValidateAdapterContext error = %v", err)
	}

	conflictReq := validAdapterContextRequest(now)
	conflictReq.Body = []byte(`{"device_binding_id":"22222222-2222-4222-8222-222222222222","client_hint":"different"}`)
	conflict, err := service.ValidateAdapterContext(context.Background(), conflictReq)
	if err != nil {
		t.Fatalf("conflict ValidateAdapterContext error = %v", err)
	}
	if conflict.Decision.Allowed || conflict.Decision.Code != "idempotency.key_reuse" {
		t.Fatalf("conflict result = %#v", conflict)
	}
	if len(writer.Events) != 3 || writer.Events[2].EventName != string(EventAuthIdentityAdapterDenied) {
		t.Fatalf("key reuse conflict events = %#v", writer.Events)
	}
}

func TestAdapterContextChangedKratosEvidenceConflictsInsteadOfReplayingAllowedContext(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:   "11111111-1111-4111-8111-111111111111",
			ActorType: ActorTypeCustomer,
			Version:   "test",
			LoadedAt:  now,
			ExpiresAt: now.Add(time.Hour),
		},
	}
	writer := &audit.MemorySecurityEventWriter{}
	service := testAdapterContextService(t, store, writer, now)

	first, err := service.ValidateAdapterContext(context.Background(), validAdapterContextRequest(now))
	if err != nil {
		t.Fatalf("first ValidateAdapterContext error = %v", err)
	}
	if !first.Decision.Allowed {
		t.Fatalf("first result = %#v", first)
	}

	revoked := validAdapterContextRequest(now)
	revoked.RequestID = "33333333-3333-4333-8333-333333333336"
	revoked.Evidence.SessionState = SessionStateRevoked
	result, err := service.ValidateAdapterContext(context.Background(), revoked)
	if err != nil {
		t.Fatalf("revoked ValidateAdapterContext error = %v", err)
	}
	if result.Decision.Allowed || result.Replayed || result.Decision.Code != "idempotency.key_reuse" {
		t.Fatalf("changed Kratos evidence replay result = %#v, want idempotency conflict denial", result)
	}
	if got := store.deviceMutations.Load(); got != 0 {
		t.Fatalf("key-reuse evidence conflict mutated device = %d, want 0", got)
	}
	if len(writer.Events) != 3 || writer.Events[2].EventName != string(EventAuthIdentityAdapterDenied) {
		t.Fatalf("changed evidence conflict events = %#v", writer.Events)
	}
}

func TestAdapterContextConcurrentRevokedEvidenceMutatesDeviceOnce(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
	}
	service := testAdapterContextService(t, store, &audit.MemorySecurityEventWriter{}, now)

	req := validAdapterContextRequest(now)
	req.Evidence.SessionState = SessionStateRevoked

	var wg sync.WaitGroup
	results := make(chan AdapterContextResult, 12)
	for i := 0; i < 12; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := service.ValidateAdapterContext(context.Background(), req)
			if err != nil {
				t.Errorf("ValidateAdapterContext error = %v", err)
				return
			}
			results <- result
		}()
	}
	wg.Wait()
	close(results)

	var denied int
	for result := range results {
		if result.Decision.Code == CodeIdentitySessionInvalid || result.Decision.Code == "idempotency.in_progress" {
			denied++
		}
	}
	if denied != 12 {
		t.Fatalf("denied results = %d, want 12", denied)
	}
	if got := store.deviceMutations.Load(); got != 1 {
		t.Fatalf("device posture mutations = %d, want 1", got)
	}
	if store.lastDeviceStatus.Load() != DeviceStatusRevoked {
		t.Fatalf("device status = %q, want %q", store.lastDeviceStatus.Load(), DeviceStatusRevoked)
	}
}

func TestAdapterContextDeniedAuditDoesNotLeakRawKratosMaterial(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	writer := &audit.MemorySecurityEventWriter{}
	service := testAdapterContextService(t, &fakeAdapterContextStore{}, writer, now)

	req := validAdapterContextRequest(now)
	req.Evidence.SessionState = SessionStateUnavailable
	result, err := service.ValidateAdapterContext(context.Background(), req)
	if err != nil {
		t.Fatalf("ValidateAdapterContext error = %v", err)
	}
	if result.Decision.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("result = %#v", result)
	}
	if len(writer.Events) != 1 || writer.Events[0].EventName != string(EventAuthIdentityAdapterDenied) {
		t.Fatalf("events = %#v", writer.Events)
	}
	body, err := json.Marshal(writer.Events[0])
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	for _, forbidden := range []string{req.Evidence.RawKratosSessionID, req.Evidence.KratosIdentityID, "Bearer", "Set-Cookie"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("security event leaked %q: %s", forbidden, body)
		}
	}
}

func TestAdapterContextUnavailableStillEmitsDeniedAudit(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	writer := &audit.MemorySecurityEventWriter{}
	service := testAdapterContextService(t, nil, writer, now)
	service.Store = nil

	result, err := service.ValidateAdapterContext(context.Background(), validAdapterContextRequest(now))
	if err != nil {
		t.Fatalf("ValidateAdapterContext error = %v", err)
	}
	if result.Decision.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("result = %#v", result)
	}
	if len(writer.Events) != 1 || writer.Events[0].EventName != string(EventAuthIdentityAdapterDenied) {
		t.Fatalf("events = %#v", writer.Events)
	}
}

func TestAdapterContextInProgressStillEmitsDeniedAudit(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	writer := &audit.MemorySecurityEventWriter{}
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
	}
	service := testAdapterContextService(t, store, writer, now)
	service.IdempotencyStore = fixedBeginIdempotencyStore{outcome: idempotency.BeginInProgress}

	result, err := service.ValidateAdapterContext(context.Background(), validAdapterContextRequest(now))
	if err != nil {
		t.Fatalf("ValidateAdapterContext error = %v", err)
	}
	if result.Decision.Code != "idempotency.in_progress" || result.IdempotencyOutcome != idempotency.BeginInProgress {
		t.Fatalf("in-progress result = %#v", result)
	}
	if len(writer.Events) != 1 || writer.Events[0].EventName != string(EventAuthIdentityAdapterDenied) {
		t.Fatalf("in-progress events = %#v", writer.Events)
	}
}

func TestAdapterContextDeviceMutationFailsClosedWhenIdempotencyCompletionFails(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
	}
	store.txCompleteErr = errors.New("idempotency complete failed")
	service := testAdapterContextService(t, store, &audit.MemorySecurityEventWriter{}, now)
	service.IdempotencyStore = &completeFailingIdempotencyStore{Store: idempotency.NewMemoryStoreWithClock(func() time.Time { return now }), err: store.txCompleteErr}

	req := validAdapterContextRequest(now)
	req.Evidence.SessionState = SessionStateRevoked
	result, err := service.ValidateAdapterContext(context.Background(), req)
	if !errors.Is(err, store.txCompleteErr) {
		t.Fatalf("ValidateAdapterContext err = %v, want idempotency completion failure; result=%#v", err, result)
	}
	if got := store.deviceMutations.Load(); got != 0 {
		t.Fatalf("device posture mutated despite failed atomic idempotency completion: %d", got)
	}
}

func TestAdapterContextRecordsValidationLatencyP95Evidence(t *testing.T) {
	now := time.Date(2026, 6, 30, 11, 0, 0, 0, time.UTC)
	latency := &AdapterContextLatencyRecorder{}
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: "11111111-1111-4111-8111-111111111111", ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: "22222222-2222-4222-8222-222222222222",
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:   "11111111-1111-4111-8111-111111111111",
			ActorType: ActorTypeCustomer,
			Version:   "test",
			LoadedAt:  now,
		},
	}
	service := testAdapterContextService(t, store, &audit.MemorySecurityEventWriter{}, now)
	service.Metrics = latency

	for i := 0; i < 100; i++ {
		req := validAdapterContextRequest(now)
		req.IdempotencyKey = "adapter-context-key-latency-" + strings.Repeat("a", i%10) + string(rune('A'+i%26))
		if _, err := service.ValidateAdapterContext(context.Background(), req); err != nil {
			t.Fatalf("ValidateAdapterContext error = %v", err)
		}
	}
	if latency.Count() != 100 {
		t.Fatalf("latency count = %d, want 100", latency.Count())
	}
	if p95 := latency.P95(); p95 <= 0 || p95 > 250*time.Millisecond {
		t.Fatalf("adapter context validation p95 = %s, want <= 250ms", p95)
	}
}

func testAdapterContextService(t *testing.T, store *fakeAdapterContextStore, writer audit.SecurityEventWriter, now time.Time) *AdapterContextService {
	t.Helper()

	hasher := testReferenceHasher(t)
	return &AdapterContextService{
		Store:               store,
		IdempotencyStore:    idempotency.NewMemoryStoreWithClock(func() time.Time { return now }),
		SecurityEventWriter: writer,
		ReferenceHasher:     hasher,
		Now: func() time.Time {
			return now
		},
		NewEventID: func() string {
			return "44444444-4444-4444-8444-444444444444"
		},
	}
}

func validAdapterContextRequest(now time.Time) AdapterContextRequest {
	return AdapterContextRequest{
		Method:                 "POST",
		Path:                   "/v1/auth/session/context",
		RawQuery:               "b=2&a=1",
		Body:                   []byte(`{"device_binding_id":"22222222-2222-4222-8222-222222222222"}`),
		TenantID:               "",
		DeviceBindingID:        "22222222-2222-4222-8222-222222222222",
		RequestID:              "33333333-3333-4333-8333-333333333333",
		CorrelationID:          "corr-a",
		IdempotencyKey:         "adapter-context-key-026",
		IdempotencyScope:       "auth.session.context.v1",
		RequiredAssuranceLevel: AssuranceLevel2,
		Evidence: KratosEvidence{
			KratosIdentityID:   "kratos-identity-026",
			RawKratosSessionID: "kratos-session-026",
			AssuranceLevel:     AssuranceLevel2,
			AuthTime:           now.Add(-10 * time.Minute),
			AuthenticatedAt:    now.Add(-5 * time.Minute),
			ExpiresAt:          now.Add(10 * time.Minute),
			ActiveMethods:      []ProofMethod{ProofMethodOTP},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		},
	}
}

type fakeAdapterContextStore struct {
	actor            ActorBinding
	actorDecision    AuthorizationDecision
	actorErr         error
	device           DevicePosture
	deviceDecision   AuthorizationDecision
	deviceErr        error
	capabilities     CapabilitySnapshot
	capabilitiesErr  error
	deviceMutations  atomic.Int64
	lastDeviceStatus atomic.Value
	lastDeviceProof  DeviceBindingProof
	txCompleteErr    error
}

func (f *fakeAdapterContextStore) LookupActiveActorByKratosIdentityHash(context.Context, []byte) (ActorBinding, AuthorizationDecision, error) {
	if f.actorErr != nil {
		return ActorBinding{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventIdentityAdapterDenied, nil), f.actorErr
	}
	if f.actor.ActorID == "" {
		return ActorBinding{}, denyAuthorization(CodeIdentitySessionInvalid, DenialReasonIdentityUnsafe, AuditEventIdentityAdapterDenied, nil), nil
	}
	if !f.actorDecision.Allowed && f.actorDecision.Code != "" {
		return ActorBinding{}, f.actorDecision, nil
	}
	return f.actor, allowAuthorization(AuditEventIdentityAdapterValidated, nil), nil
}

func (f *fakeAdapterContextStore) CurrentCapabilitySnapshot(context.Context, ActorBinding, string) (CapabilitySnapshot, error) {
	if f.capabilitiesErr != nil {
		return CapabilitySnapshot{}, f.capabilitiesErr
	}
	return f.capabilities, nil
}

func (f *fakeAdapterContextStore) LookupActiveDevice(_ context.Context, _ ActorBinding, _ string, proof DeviceBindingProof) (DevicePosture, AuthorizationDecision, error) {
	f.lastDeviceProof = proof
	if f.deviceErr != nil {
		return DevicePosture{}, denyAuthorization(CodeIdentityAdapterUnavailable, DenialReasonAdapterUnavailable, AuditEventIdentityAdapterDenied, nil), f.deviceErr
	}
	if !f.deviceDecision.Allowed && f.deviceDecision.Code != "" {
		return DevicePosture{}, f.deviceDecision, nil
	}
	if f.device.DeviceBindingID == "" {
		return DevicePosture{}, denyAuthorization(CodeDeviceRiskLocked, DenialReasonDeviceRiskLocked, AuditEventIdentityAdapterDenied, nil), nil
	}
	return f.device, allowAuthorization(AuditEventIdentityAdapterAccepted, nil), nil
}

func (f *fakeAdapterContextStore) UpdateDeviceStatus(_ context.Context, _ ActorBinding, _ string, _ string, status string, _ time.Time) error {
	if status == "" {
		return errors.New("status required")
	}
	f.deviceMutations.Add(1)
	f.lastDeviceStatus.Store(status)
	return nil
}

func (f *fakeAdapterContextStore) UpdateDeviceStatusWithSecurityEventAndIdempotency(_ context.Context, _ audit.SecurityEventTxWriter, _ audit.SecurityEvent, _ AdapterContextIdempotencyCompletion, _ ActorBinding, _ string, _ string, status string, _ time.Time) error {
	if f.txCompleteErr != nil {
		return f.txCompleteErr
	}
	return f.UpdateDeviceStatus(context.Background(), ActorBinding{}, "", "", status, time.Time{})
}

type completeFailingIdempotencyStore struct {
	idempotency.Store
	err error
}

func (s *completeFailingIdempotencyStore) Complete(context.Context, string, string, string, int, []byte) error {
	return s.err
}

type fixedBeginIdempotencyStore struct {
	outcome string
}

func (s fixedBeginIdempotencyStore) Begin(context.Context, idempotency.Record) (idempotency.BeginResult, error) {
	return idempotency.BeginResult{Outcome: s.outcome}, nil
}

func (s fixedBeginIdempotencyStore) Complete(context.Context, string, string, string, int, []byte) error {
	return errors.New("unexpected idempotency complete")
}
