package authstepup

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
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

func TestDeviceBindingEnrollmentBootstrapsCustomerFromServerOwnedPilotScope(t *testing.T) {
	now := time.Date(2026, 8, 11, 14, 30, 0, 0, time.UTC)
	hasher, err := NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
	store := &fakeDeviceBindingEnrollmentStore{idempotencyStore: idempotencyStore}
	service := &DeviceBindingEnrollmentService{
		EvidenceResolver:    enrollmentEvidenceResolver{resolved: customerEnrollmentEvidence(now)},
		Store:               store,
		ReferenceHasher:     hasher,
		IdempotencyStore:    idempotencyStore,
		SecurityEventWriter: &audit.MemorySecurityEventWriter{},
		CustomerTenantID:    enrollmentTenantID,
		Now:                 func() time.Time { return now },
		NewEventID:          func() string { return enrollmentEventID },
	}
	request := customerEnrollmentRequest()

	response, err := service.EnrollDevice(context.Background(), request)
	if err != nil {
		t.Fatalf("EnrollDevice customer: %v", err)
	}
	if response.ClientSurface != CustomerAppClientSurface ||
		response.DeviceBindingID != enrollmentBindingID ||
		store.customerCreateCount != 1 {
		t.Fatalf("response/create count = %#v/%d", response, store.customerCreateCount)
	}
	mutation := store.customerMutation
	if mutation.Actor.ActorType != ActorTypeCustomer ||
		mutation.Actor.ActorID == "" ||
		mutation.TenantID != enrollmentTenantID ||
		len(mutation.KratosIdentityDigest) != 32 ||
		len(mutation.SecretDigest) != 32 {
		t.Fatalf("customer mutation = %#v", mutation)
	}
	eventPayload, err := json.Marshal(mutation.Event.Payload)
	if err != nil {
		t.Fatalf("marshal customer event: %v", err)
	}
	if strings.Contains(string(mutation.Completion.Body), enrollmentSecret) ||
		strings.Contains(string(eventPayload), "kratos-customer-identity") {
		t.Fatal("customer enrollment persisted raw secret or identity")
	}
}

func TestDeviceBindingEnrollmentAcceptsPickerAndRiderWithExactReadCapability(t *testing.T) {
	now := time.Date(2026, 8, 11, 18, 15, 0, 0, time.UTC)
	hasher, err := NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("NewReferenceHasher: %v", err)
	}
	for _, test := range []struct {
		name       string
		surface    string
		capability string
	}{
		{name: "picker", surface: "picker_app", capability: "picker.task.read"},
		{name: "rider", surface: "rider_app", capability: "rider.delivery.read"},
	} {
		t.Run(test.name, func(t *testing.T) {
			idempotencyStore := idempotency.NewMemoryStoreWithClock(func() time.Time { return now })
			store := &fakeDeviceBindingEnrollmentStore{
				idempotencyStore: idempotencyStore,
				actor:            ActorBinding{ActorID: enrollmentActorID, ActorType: ActorTypeTenantMember},
				capabilities: CapabilitySnapshot{
					ActorID:      enrollmentActorID,
					TenantID:     enrollmentTenantID,
					Capabilities: []string{test.capability},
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
			request.ClientSurface = test.surface
			request.AppVersion = test.name + "-app-0.0.0"
			request.RuntimeVersion = "expo-android"
			request.IdempotencyKey = test.name + "-device-bind-0001"
			request.Body, _ = json.Marshal(request)

			response, enrollErr := service.EnrollDevice(context.Background(), request)
			if enrollErr != nil {
				t.Fatalf("EnrollDevice %s: %v", test.name, enrollErr)
			}
			if response.ClientSurface != test.surface || store.createCount != 1 {
				t.Fatalf("response/create count = %#v/%d", response, store.createCount)
			}
			if store.mutation.Actor.ActorType != ActorTypeTenantMember ||
				store.mutation.TenantID != enrollmentTenantID ||
				store.mutation.ClientSurface != test.surface {
				t.Fatalf("mutation = %#v", store.mutation)
			}

			store.capabilities.Capabilities = []string{CapabilityInitialOperatorOwner}
			denied := enrollmentRequest()
			denied.ClientSurface = test.surface
			denied.AppVersion = test.name + "-app-0.0.0"
			denied.RuntimeVersion = "expo-android"
			denied.IdempotencyKey = test.name + "-wrong-capability-0001"
			denied.Body, _ = json.Marshal(denied)
			if _, deniedErr := service.EnrollDevice(context.Background(), denied); SessionProblemFromError(deniedErr).Code != CodePermissionDenied {
				t.Fatalf("wrong capability error = %v", deniedErr)
			}
		})
	}
}

func TestTenantMemberDeviceBindingMigrationKeepsSurfacesCapabilityBound(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "202608110025_v2_026_tenant_member_device_binding.sql")
	contents, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	sql := string(contents)
	for _, required := range []string{
		"public.tenant_member_device_bind",
		"'operator_web'",
		"'picker_app'",
		"'rider_app'",
		"'operator.order.read'",
		"'picker.task.read'",
		"'rider.delivery.read'",
		"p_client_surface",
		"binding_secret_hash",
		"GRANT EXECUTE ON FUNCTION public.tenant_member_device_bind",
	} {
		if !strings.Contains(sql, required) {
			t.Fatalf("migration missing %q", required)
		}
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

func customerEnrollmentRequest() DeviceBindingEnrollmentRequest {
	request := enrollmentRequest()
	request.ClientSurface = CustomerAppClientSurface
	request.AppVersion = "customer-app-0.0.0"
	request.RuntimeVersion = "expo-android"
	request.RawSessionEvidence = "ory_session_token_opaque"
	request.IdempotencyKey = "customer-device-bind-0001"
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

func customerEnrollmentEvidence(now time.Time) ResolvedSessionEvidence {
	return ResolvedSessionEvidence{
		Evidence: KratosEvidence{
			KratosIdentityID:   "kratos-customer-identity",
			RawKratosSessionID: "kratos-customer-session",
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
	idempotencyStore    idempotency.Store
	actor               ActorBinding
	capabilities        CapabilitySnapshot
	mutation            DeviceBindingEnrollmentMutation
	createCount         int
	customerMutation    CustomerDeviceBindingEnrollmentMutation
	customerCreateCount int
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

func (s *fakeDeviceBindingEnrollmentStore) CreateCustomerDeviceBinding(_ context.Context, _ audit.SecurityEventTxWriter, mutation CustomerDeviceBindingEnrollmentMutation) error {
	s.customerCreateCount++
	s.customerMutation = mutation
	return s.idempotencyStore.Complete(
		context.Background(),
		mutation.Completion.TenantID,
		mutation.Completion.Scope,
		mutation.Completion.Key,
		mutation.Completion.Status,
		mutation.Completion.Body,
	)
}
