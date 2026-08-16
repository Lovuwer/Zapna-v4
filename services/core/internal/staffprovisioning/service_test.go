package staffprovisioning

import (
	"context"
	"errors"
	"testing"

	"github.com/zapna/core/internal/authstepup"
)

const (
	testTenantID  = "10000000-0000-4000-8000-000000000001"
	testStoreID   = "10000000-0000-4000-8000-000000000002"
	testOutletID  = "10000000-0000-4000-8000-000000000003"
	testRequestID = "10000000-0000-4000-8000-000000000004"
	testIdentity  = "10000000-0000-4000-8000-000000000005"
)

func TestStaffProvisioningCreatesInactiveIdentityCommitsSafeBindingThenActivates(t *testing.T) {
	hasher, err := authstepup.NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	identity := &recordingIdentityProvisioner{identityID: testIdentity}
	store := &recordingStore{}
	service := NewService(store, identity, []byte("abcdef0123456789abcdef0123456789"), hasher)

	result, err := service.Provision(context.Background(), Request{
		TenantID:       testTenantID,
		StoreID:        testStoreID,
		OutletID:       testOutletID,
		Name:           "Pilot Picker",
		Phone:          "98765 43210",
		Role:           RolePicker,
		IdempotencyKey: "pilot-picker-provision-0001",
		RequestID:      testRequestID,
	})
	if err != nil {
		t.Fatalf("Provision: %v", err)
	}
	if result.ActorID == "" || result.Role != RolePicker || result.State != StateActive {
		t.Fatalf("result = %#v", result)
	}
	if identity.prepareRequest.PhoneE164 != "+919876543210" ||
		identity.prepareRequest.ActorID != result.ActorID ||
		identity.activateCount != 1 {
		t.Fatalf("identity calls = %#v / %d", identity.prepareRequest, identity.activateCount)
	}
	if store.mutation.ActorID != result.ActorID ||
		len(store.mutation.PhoneHMAC) != 32 ||
		len(store.mutation.KratosIdentityDigest) != 32 ||
		len(store.mutation.IdempotencyKeyHash) != 32 ||
		len(store.mutation.RequestHash) != 32 {
		t.Fatalf("safe mutation = %#v", store.mutation)
	}
}

func TestStaffProvisioningRetriesActivationAfterDurableReplay(t *testing.T) {
	hasher, err := authstepup.NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	identity := &recordingIdentityProvisioner{
		identityID:  testIdentity,
		activateErr: errors.New("kratos temporarily unavailable"),
	}
	store := &recordingStore{}
	service := NewService(store, identity, []byte("abcdef0123456789abcdef0123456789"), hasher)
	request := Request{
		TenantID: testTenantID, StoreID: testStoreID, OutletID: testOutletID,
		Name: "Pilot Rider", Phone: "+919876543211", Role: RoleRider,
		IdempotencyKey: "pilot-rider-provision-0001", RequestID: testRequestID,
	}
	if _, err := service.Provision(context.Background(), request); !errors.Is(err, ErrIdentityUnavailable) {
		t.Fatalf("first error = %v", err)
	}
	if store.callCount != 1 || identity.activateCount != 1 {
		t.Fatalf("first calls = store %d activate %d", store.callCount, identity.activateCount)
	}
	identity.activateErr = nil
	store.replayed = true
	result, err := service.Provision(context.Background(), request)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !result.Replayed || identity.activateCount != 2 {
		t.Fatalf("retry result/calls = %#v / %d", result, identity.activateCount)
	}
}

func TestStaffProvisioningRejectsUnsupportedRoleBeforeIdentityMutation(t *testing.T) {
	hasher, err := authstepup.NewReferenceHasher([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	identity := &recordingIdentityProvisioner{identityID: testIdentity}
	store := &recordingStore{}
	service := NewService(store, identity, []byte("abcdef0123456789abcdef0123456789"), hasher)
	_, err = service.Provision(context.Background(), Request{
		TenantID: testTenantID, StoreID: testStoreID, OutletID: testOutletID,
		Name: "Admin", Phone: "+919876543212", Role: "admin",
		IdempotencyKey: "pilot-admin-provision-0001", RequestID: testRequestID,
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Fatalf("error = %v", err)
	}
	if identity.prepareCount != 0 || store.callCount != 0 {
		t.Fatal("invalid role reached identity or database")
	}
}

type recordingIdentityProvisioner struct {
	identityID     string
	prepareRequest IdentityRequest
	prepareCount   int
	activateCount  int
	activateErr    error
}

func (p *recordingIdentityProvisioner) Prepare(_ context.Context, request IdentityRequest) (Identity, error) {
	p.prepareCount++
	p.prepareRequest = request
	return Identity{KratosIdentityID: p.identityID}, nil
}

func (p *recordingIdentityProvisioner) Activate(context.Context, Identity, IdentityRequest) error {
	p.activateCount++
	return p.activateErr
}

type recordingStore struct {
	mutation  Mutation
	callCount int
	replayed  bool
}

func (s *recordingStore) Provision(_ context.Context, mutation Mutation) (StoreResult, error) {
	s.callCount++
	s.mutation = mutation
	return StoreResult{ActorID: mutation.ActorID, Replayed: s.replayed}, nil
}
