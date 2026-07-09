package authstepup

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

func TestSessionContextReturnsSafeZapnaPublicContext(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	service, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read", "customer.order.read"},
		LoadedAt:     now,
		ExpiresAt:    now.Add(5 * time.Minute),
	})

	response, err := service.SessionContext(context.Background(), validSessionContextRequest(now))
	if err != nil {
		t.Fatalf("SessionContext error = %v", err)
	}
	if response.ActorID != testSessionActorID || response.ActorType != ActorTypeCustomer {
		t.Fatalf("session context actor = %#v", response)
	}
	if response.TenantID == nil || *response.TenantID != testSessionTenantID {
		t.Fatalf("tenant_id = %#v, want %s", response.TenantID, testSessionTenantID)
	}
	if response.DeviceBindingID != testSessionDeviceID || response.AssuranceLevel != AssuranceLevel2 {
		t.Fatalf("device/assurance = %#v", response)
	}
	if response.ExpiresAt.IsZero() || !response.ExpiresAt.Equal(now.Add(30*time.Minute)) {
		t.Fatalf("expires_at = %s, want Kratos evidence expiry", response.ExpiresAt)
	}
	if len(response.Capabilities) != 2 || response.Capabilities[0] != "customer.account.read" {
		t.Fatalf("capabilities = %#v", response.Capabilities)
	}

	body, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	for _, forbidden := range []string{"kratos-session-raw-026", "Bearer", "refresh", "cookie", "provider_payload"} {
		if strings.Contains(string(body), forbidden) {
			t.Fatalf("session context leaked forbidden material %q: %s", forbidden, body)
		}
	}
}

func TestRouteAuthContextUsesSessionAdapterForReadRoutes(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	service, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"catalog.read"},
		LoadedAt:     now,
		ExpiresAt:    now.Add(5 * time.Minute),
	})
	securityEvents := &audit.MemorySecurityEventWriter{}
	adapter := concreteAdapterContextForTest(t, service)
	adapter.IdempotencyStore = failingRouteAuthIdempotencyStore{}
	adapter.SecurityEventWriter = securityEvents

	response, err := service.RouteAuthContext(context.Background(), RouteAuthContextRequest{
		Method:             "GET",
		Path:               "/v1/catalog/categories",
		RequestID:          "33333333-3333-4333-8333-333333333333",
		RawSessionEvidence: "Bearer kratos-session-proof",
		Operation:          "catalog_read",
	})
	if err != nil {
		t.Fatalf("RouteAuthContext error = %v", err)
	}
	if response.Context.ActorID != testSessionActorID || response.Context.TenantID != testSessionTenantID {
		t.Fatalf("route auth context = %#v", response.Context)
	}
	if !response.Context.Capabilities.HasExactCapability("catalog.read") {
		t.Fatalf("route auth context missing catalog.read capability: %#v", response.Context.Capabilities)
	}
	if !response.ExpiresAt.Equal(now.Add(30 * time.Minute)) {
		t.Fatalf("expires_at = %s, want Kratos evidence expiry", response.ExpiresAt)
	}
	if len(securityEvents.Events) != 0 {
		t.Fatalf("RouteAuthContext wrote %d security events, want read-only route auth", len(securityEvents.Events))
	}
}

func TestSessionContextMapsDeviceProofFailureToStableProblem(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	service, resolver, _ := testSessionService(t, now, CapabilitySnapshot{})
	resolver.err = SessionProblem("auth.device_binding_failed", errors.New("device proof mismatch"))

	_, err := service.SessionContext(context.Background(), validSessionContextRequest(now))
	if problem := SessionProblemFromError(err); problem.Code != "auth.device_binding_failed" {
		t.Fatalf("problem = %#v, err=%v", problem, err)
	}
}

func TestStepUpChallengeSessionAuthRequiresRawDeviceBindingProof(t *testing.T) {
	service := &SessionService{}

	_, err := service.deviceBindingProofForAdapter("", testSessionDeviceID, "step_up_challenge")
	if problem := SessionProblemFromError(err); problem.Code != "auth.device_binding_failed" {
		t.Fatalf("problem = %#v, err=%v; want auth.device_binding_failed", problem, err)
	}

	proof, err := service.deviceBindingProofForAdapter("", testSessionDeviceID, "logout")
	if err != nil {
		t.Fatalf("logout trusted binding returned error: %v", err)
	}
	if proof.DeviceBindingID != testSessionDeviceID || !proof.AllowMissingSecret {
		t.Fatalf("logout trusted proof = %#v", proof)
	}
}

func TestSessionContextReplaysThroughAdapterIdempotencyWithoutDuplicateEvents(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	writer := &audit.MemorySecurityEventWriter{}
	store := &fakeAdapterContextStore{
		actor: ActorBinding{ActorID: testSessionActorID, ActorType: ActorTypeCustomer},
		device: DevicePosture{
			DeviceBindingID: testSessionDeviceID,
			Trusted:         true,
		},
		capabilities: CapabilitySnapshot{
			ActorID:      testSessionActorID,
			ActorType:    ActorTypeCustomer,
			TenantID:     testSessionTenantID,
			Version:      "test",
			Capabilities: []string{"customer.account.read"},
			LoadedAt:     now,
		},
	}
	resolver := &fakeSessionEvidenceResolver{resolved: validResolvedSessionEvidence(now)}
	service := &SessionService{
		AdapterContext:      testAdapterContextService(t, store, writer, now),
		EvidenceResolver:    resolver,
		IdempotencyStore:    idempotency.NewMemoryStore(),
		AuditWriter:         &audit.MemoryWriter{},
		KratosRevoker:       &fakeKratosSessionRevoker{},
		LocalSessionStore:   &fakeLocalSessionStore{},
		StepUpProofVerifier: fixedStepUpVerifier{allowed: true},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return "44444444-4444-4444-8444-444444444444" },
	}

	first, err := service.SessionContext(context.Background(), validSessionContextRequest(now))
	if err != nil {
		t.Fatalf("first SessionContext error = %v", err)
	}
	replayReq := validSessionContextRequest(now)
	replayReq.RequestID = "33333333-3333-4333-8333-333333333334"
	replay, err := service.SessionContext(context.Background(), replayReq)
	if err != nil {
		t.Fatalf("replay SessionContext error = %v", err)
	}
	if replay.SessionID != first.SessionID || !replay.Replayed {
		t.Fatalf("replay response = %#v, first=%#v", replay, first)
	}
	if len(writer.Events) != 2 {
		t.Fatalf("adapter exact replay must not duplicate accepted/reconciled events: %#v", writer.Events)
	}
}

func TestSessionContextRequiresIdempotencyKey(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	service, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})
	request := validSessionContextRequest(now)
	request.IdempotencyKey = ""

	_, err := service.SessionContext(context.Background(), request)

	if problem := SessionProblemFromError(err); problem.Code != "idempotency.key_missing" {
		t.Fatalf("problem = %#v, err=%v, want idempotency.key_missing", problem, err)
	}
}

func TestSessionContextIdempotencyRejectsConflictingReuse(t *testing.T) {
	now := time.Date(2026, 6, 30, 12, 0, 0, 0, time.UTC)
	service, _, _ := testSessionService(t, now, CapabilitySnapshot{
		ActorID:      testSessionActorID,
		ActorType:    ActorTypeCustomer,
		TenantID:     testSessionTenantID,
		Version:      "test",
		Capabilities: []string{"customer.account.read"},
		LoadedAt:     now,
	})

	if _, err := service.SessionContext(context.Background(), validSessionContextRequest(now)); err != nil {
		t.Fatalf("first SessionContext error = %v", err)
	}
	conflict := validSessionContextRequest(now)
	conflict.ClientSurface = "staff_console"
	conflict.Body = []byte(`{"client_surface":"staff_console","device_binding_proof":"` + conflict.DeviceBindingProof + `"}`)

	_, err := service.SessionContext(context.Background(), conflict)

	if problem := SessionProblemFromError(err); problem.Code != "idempotency.key_reuse" {
		t.Fatalf("problem = %#v, err=%v, want idempotency.key_reuse", problem, err)
	}
}

func validSessionContextRequest(now time.Time) SessionContextRequest {
	proof := testDeviceBindingProofValue(testSessionDeviceID)
	body := []byte(`{"client_surface":"customer_app","device_binding_proof":"` + proof + `"}`)
	return SessionContextRequest{
		Method:             "POST",
		Path:               "/v1/auth/session/context",
		Body:               body,
		ClientSurface:      "customer_app",
		DeviceBindingProof: proof,
		RequestID:          "33333333-3333-4333-8333-333333333333",
		IdempotencyKey:     "session-context-key-026",
		RawSessionEvidence: "Bearer kratos-session-proof",
		NowHint:            now,
	}
}

func testDeviceBindingProofValue(deviceBindingID string) string {
	return "v1:" + deviceBindingID + ":test-device-secret-026"
}

type failingRouteAuthIdempotencyStore struct{}

func (failingRouteAuthIdempotencyStore) Begin(context.Context, idempotency.Record) (idempotency.BeginResult, error) {
	return idempotency.BeginResult{}, errors.New("route auth context must not begin durable idempotency")
}

func (failingRouteAuthIdempotencyStore) Complete(context.Context, string, string, string, int, []byte) error {
	return errors.New("route auth context must not complete durable idempotency")
}
