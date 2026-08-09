package authstepup

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/zapna/core/internal/audit"
	"github.com/zapna/core/internal/idempotency"
)

const (
	enrollmentActorID   = "10000000-0000-4000-8000-000000000001"
	enrollmentTenantID  = "10000000-0000-4000-8000-000000000002"
	enrollmentBindingID = "10000000-0000-4000-8000-000000000003"
	enrollmentRequestID = "10000000-0000-4000-8000-000000000004"
	enrollmentEventID   = "10000000-0000-4000-8000-000000000005"
	enrollmentSecret    = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE"
)

func TestDeviceBindingEnrollmentCreatesOneHashedOwnerBindingAndReplays(t *testing.T) {
	now := time.Date(2026, 8, 10, 4, 0, 0, 0, time.UTC)
	hasher, err := NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	store := &fakeDeviceBindingEnrollmentStore{
		idempotencyStore: idempotencyStore,
		actor:            ActorBinding{ActorID: enrollmentActorID, ActorType: ActorTypeTenantMember},
		capabilities: CapabilitySnapshot{
			ActorID:      enrollmentActorID,
			TenantID:     enrollmentTenantID,
			Capabilities: []string{CapabilityInitialOperatorOwner},
		},
	}
	service := &DeviceBindingEnrollmentService{
		EvidenceResolver:    enrollmentEvidenceResolver{resolved: enrollmentEvidence(now)},
		Store:               store,
		ReferenceHasher:     hasher,
		IdempotencyStore:    idempotencyStore,
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return enrollmentEventID },
	}
	request := enrollmentRequest()

	first, err := service.EnrollDevice(context.Background(), request)
	if err != nil {
		t.Fatalf("EnrollDevice first: %v", err)
	}
	if first.DeviceBindingID != enrollmentBindingID || first.Replayed {
		t.Fatalf("first response = %#v", first)
	}
	if store.createCount != 1 || len(store.mutation.SecretDigest) != 32 {
		t.Fatalf("create count/digest = %d/%d", store.createCount, len(store.mutation.SecretDigest))
	}
	if store.mutation.Event.EventName != string(EventAuthIdentityAdapterReconciled) ||
		store.mutation.Event.Result != "reconciled" ||
		store.mutation.Event.Payload["operation"] != "device_binding_enrollment" {
		t.Fatalf("device enrollment audit event = %#v", store.mutation.Event)
	}
	safeEvent, err := json.Marshal(store.mutation.Event.Payload)
	if err != nil {
		t.Fatalf("marshal event: %v", err)
	}
	if strings.Contains(string(safeEvent), enrollmentSecret) ||
		strings.Contains(string(store.mutation.Completion.Body), enrollmentSecret) {
		t.Fatal("raw binding secret reached persisted evidence")
	}

	replay, err := service.EnrollDevice(context.Background(), request)
	if err != nil {
		t.Fatalf("EnrollDevice replay: %v", err)
	}
	if !replay.Replayed || replay.DeviceBindingID != enrollmentBindingID {
		t.Fatalf("replay response = %#v", replay)
	}
	if store.createCount != 1 {
		t.Fatalf("create count after replay = %d, want 1", store.createCount)
	}
}

func TestDeviceBindingEnrollmentRejectsWrongCapabilityAndKeyReuse(t *testing.T) {
	now := time.Date(2026, 8, 10, 4, 0, 0, 0, time.UTC)
	hasher, err := NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	store := &fakeDeviceBindingEnrollmentStore{
		idempotencyStore: idempotencyStore,
		actor:            ActorBinding{ActorID: enrollmentActorID, ActorType: ActorTypeTenantMember},
		capabilities:     CapabilitySnapshot{ActorID: enrollmentActorID, TenantID: enrollmentTenantID},
	}
	service := &DeviceBindingEnrollmentService{
		EvidenceResolver: enrollmentEvidenceResolver{resolved: enrollmentEvidence(now)},
		Store:            store,
		ReferenceHasher:  hasher,
		IdempotencyStore: idempotencyStore,
		Now:              func() time.Time { return now },
		NewEventID:       func() string { return enrollmentEventID },
	}
	if _, err := service.EnrollDevice(context.Background(), enrollmentRequest()); SessionProblemFromError(err).Code != CodePermissionDenied {
		t.Fatalf("missing capability error = %v", err)
	}
	if store.createCount != 0 {
		t.Fatal("unauthorized enrollment mutated a binding")
	}

	store.capabilities.Capabilities = []string{CapabilityInitialOperatorOwner}
	if _, err := service.EnrollDevice(context.Background(), enrollmentRequest()); err != nil {
		t.Fatalf("authorized enrollment: %v", err)
	}
	changed := enrollmentRequest()
	changed.DeviceBindingID = "20000000-0000-4000-8000-000000000003"
	changed.Body, _ = json.Marshal(changed)
	if _, err := service.EnrollDevice(context.Background(), changed); SessionProblemFromError(err).Code != "idempotency.key_reuse" {
		t.Fatalf("key reuse error = %v", err)
	}
}

func enrollmentRequest() DeviceBindingEnrollmentRequest {
	request := DeviceBindingEnrollmentRequest{
		ClientSurface:       OperatorWebClientSurface,
		DeviceBindingID:     enrollmentBindingID,
		DeviceBindingSecret: enrollmentSecret,
		AppVersion:          "operator-dashboard-0.0.0",
		RuntimeVersion:      "browser",
		RawSessionEvidence:  "ory_kratos_session=opaque",
		RequestID:           enrollmentRequestID,
		Method:              "POST",
		Path:                "/v1/auth/session/device-bind",
		IdempotencyKey:      "owner-device-bind-0001",
	}
	request.Body, _ = json.Marshal(request)
	return request
}

func enrollmentEvidence(now time.Time) ResolvedSessionEvidence {
	return ResolvedSessionEvidence{
		TenantID: enrollmentTenantID,
		Evidence: KratosEvidence{
			KratosIdentityID:   "kratos-owner-identity",
			RawKratosSessionID: "kratos-owner-session",
			AssuranceLevel:     AssuranceLevel1,
			AuthTime:           now.Add(-time.Minute),
			AuthenticatedAt:    now.Add(-time.Minute),
			ExpiresAt:          now.Add(time.Hour),
			ActiveMethods:      []ProofMethod{ProofMethodOTP},
			IdentityState:      IdentityStateActive,
			SessionState:       SessionStateActive,
		},
	}
}

type enrollmentEvidenceResolver struct {
	resolved ResolvedSessionEvidence
}

func (r enrollmentEvidenceResolver) ResolveSessionEvidence(context.Context, SessionEvidenceRequest) (ResolvedSessionEvidence, error) {
	return r.resolved, nil
}

type fakeDeviceBindingEnrollmentStore struct {
	idempotencyStore idempotency.Store
	actor            ActorBinding
	capabilities     CapabilitySnapshot
	mutation         DeviceBindingEnrollmentMutation
	createCount      int
}

func (s *fakeDeviceBindingEnrollmentStore) LookupActiveActorByKratosIdentityHash(context.Context, []byte) (ActorBinding, AuthorizationDecision, error) {
	return s.actor, allowAuthorization(AuditEventIdentityAdapterValidated, nil), nil
}

func (s *fakeDeviceBindingEnrollmentStore) CurrentCapabilitySnapshot(context.Context, ActorBinding, string) (CapabilitySnapshot, error) {
	return s.capabilities, nil
}

func (s *fakeDeviceBindingEnrollmentStore) CreateDeviceBinding(_ context.Context, _ audit.SecurityEventTxWriter, mutation DeviceBindingEnrollmentMutation) error {
	s.createCount++
	s.mutation = mutation
	return s.idempotencyStore.Complete(
		context.Background(),
		mutation.Completion.TenantID,
		mutation.Completion.Scope,
		mutation.Completion.Key,
		mutation.Completion.Status,
		mutation.Completion.Body,
	)
}
