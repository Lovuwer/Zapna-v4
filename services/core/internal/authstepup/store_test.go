package authstepup

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/zapna/core/internal/db"
)

func TestStoreLookupActiveActorDeniesInactiveStatus(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		identity: db.AuthActorIdentity{
			ActorID:   "11111111-1111-4111-8111-111111111111",
			ActorType: string(ActorTypeTenantMember),
			Status:    "risk_locked",
		},
	})

	actor, decision, err := store.LookupActiveActorByKratosIdentityHash(context.Background(), testDigest("identity-hash"))
	if err != nil {
		t.Fatalf("LookupActiveActorByKratosIdentityHash error = %v", err)
	}
	if decision.Allowed || actor.ActorID != "" {
		t.Fatalf("inactive actor must deny protected flow, actor=%#v decision=%#v", actor, decision)
	}
	if decision.Code != CodePermissionDenied || decision.DenialReason != DenialReasonIdentityUnsafe {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestStoreLookupActiveActorAllowsActiveMappedIdentity(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		identity: db.AuthActorIdentity{
			ActorID:   "11111111-1111-4111-8111-111111111111",
			ActorType: string(ActorTypeTenantMember),
			Status:    ActorStatusActive,
		},
	})

	actor, decision, err := store.LookupActiveActorByKratosIdentityHash(context.Background(), testDigest("identity-hash"))
	if err != nil {
		t.Fatalf("LookupActiveActorByKratosIdentityHash error = %v", err)
	}
	if !decision.Allowed || actor.ActorID != "11111111-1111-4111-8111-111111111111" || actor.ActorType != ActorTypeTenantMember {
		t.Fatalf("actor=%#v decision=%#v", actor, decision)
	}
}

func TestStoreCurrentCapabilitySnapshotUsesActiveDBGrantsOnly(t *testing.T) {
	now := time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	store := testStore(&fakeStoreQueries{
		capabilities: []db.AuthActorCapability{
			{Capability: "tenant.payout.write", ExpiresAt: sql.NullTime{Time: now.Add(time.Hour), Valid: true}},
			{Capability: "tenant.team.manage"},
		},
	})
	store.now = func() time.Time { return now }

	snapshot, err := store.CurrentCapabilitySnapshot(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeTenantMember,
	}, "22222222-2222-4222-8222-222222222222")
	if err != nil {
		t.Fatalf("CurrentCapabilitySnapshot error = %v", err)
	}
	if !snapshot.HasExactCapability("tenant.payout.write") || !snapshot.HasExactCapability("tenant.team.manage") {
		t.Fatalf("snapshot capabilities = %#v", snapshot.Capabilities)
	}
	if snapshot.ExpiresAt.IsZero() || snapshot.Version != StoreCapabilityVersionV1 {
		t.Fatalf("snapshot metadata = %#v", snapshot)
	}
}

func TestStoreCurrentCapabilitySnapshotExcludesCaseScopedGrants(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		capabilities: []db.AuthActorCapability{
			{Capability: "auth.session.read_any", CaseID: db.NullableUUID{String: "33333333-3333-4333-8333-333333333333", Valid: true}},
			{Capability: "platform.audit.read"},
		},
	})

	snapshot, err := store.CurrentCapabilitySnapshot(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypePlatformMember,
	}, "")
	if err != nil {
		t.Fatalf("CurrentCapabilitySnapshot error = %v", err)
	}
	if snapshot.HasExactCapability("auth.session.read_any") {
		t.Fatalf("case-scoped grant leaked into generic snapshot: %#v", snapshot.Capabilities)
	}
	if !snapshot.HasExactCapability("platform.audit.read") {
		t.Fatalf("generic platform capability missing from snapshot: %#v", snapshot.Capabilities)
	}
}

func TestStoreTenantCapabilityDeniesMissingGrant(t *testing.T) {
	store := testStore(&fakeStoreQueries{exactCapability: false})

	decision, err := store.LookupTenantCapability(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeTenantMember,
	}, "22222222-2222-4222-8222-222222222222", "tenant.payout.write")
	if err != nil {
		t.Fatalf("LookupTenantCapability error = %v", err)
	}
	if decision.Allowed || decision.Code != CodePermissionDenied || decision.DenialReason != DenialReasonCapabilityMissing {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestStoreCaseCapabilityRequiresCasePath(t *testing.T) {
	store := testStore(&fakeStoreQueries{caseCapability: true})

	decision, err := store.LookupCaseCapability(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypePlatformMember,
	}, "", "auth.session.read_any")
	if err != nil {
		t.Fatalf("LookupCaseCapability error = %v", err)
	}
	if decision.Allowed || decision.Code != CodeCaseRequired || decision.DenialReason != DenialReasonCaseRequired {
		t.Fatalf("decision = %#v", decision)
	}
}

func TestStoreLookupActiveDeviceDeniesRiskyDevicePosture(t *testing.T) {
	store := testStore(&fakeStoreQueries{deviceErr: pgx.ErrNoRows})

	posture, decision, err := store.LookupActiveDevice(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", testDeviceBindingProof("33333333-3333-4333-8333-333333333333", "device-secret"))
	if err != nil {
		t.Fatalf("LookupActiveDevice error = %v", err)
	}
	if decision.Allowed || !posture.Revoked || decision.Code != CodeDeviceRiskLocked {
		t.Fatalf("posture=%#v decision=%#v", posture, decision)
	}
}

func TestStoreLookupActiveDeviceAllowsVerifiedActiveBinding(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		device: db.AuthDeviceBinding{
			ID:                "33333333-3333-4333-8333-333333333333",
			ActorID:           "11111111-1111-4111-8111-111111111111",
			ClientSurface:     OperatorWebClientSurface,
			BindingSecretHash: testDigest("device-secret"),
			Status:            DeviceStatusActive,
			AttestationStatus: "verified",
		},
	})

	posture, decision, err := store.LookupActiveDevice(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", testDeviceBindingProof("33333333-3333-4333-8333-333333333333", "device-secret"))
	if err != nil {
		t.Fatalf("LookupActiveDevice error = %v", err)
	}
	if !decision.Allowed || !posture.Trusted || posture.Revoked ||
		posture.ClientSurface != OperatorWebClientSurface {
		t.Fatalf("posture=%#v decision=%#v", posture, decision)
	}
}

func TestStoreLookupActiveDeviceRejectsMismatchedBindingSecretProof(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		device: db.AuthDeviceBinding{
			ID:                "33333333-3333-4333-8333-333333333333",
			ActorID:           "11111111-1111-4111-8111-111111111111",
			BindingSecretHash: testDigest("device-secret"),
			Status:            DeviceStatusActive,
			AttestationStatus: "verified",
		},
	})

	posture, decision, err := store.LookupActiveDevice(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", testDeviceBindingProof("33333333-3333-4333-8333-333333333333", "wrong-secret"))
	if err != nil {
		t.Fatalf("LookupActiveDevice error = %v", err)
	}
	if decision.Allowed || !posture.Revoked || decision.Code != CodeDeviceRiskLocked {
		t.Fatalf("posture=%#v decision=%#v", posture, decision)
	}
}

func TestStoreLookupActiveDeviceAllowsTrustedRevocationBindingWithoutSecret(t *testing.T) {
	store := testStore(&fakeStoreQueries{
		device: db.AuthDeviceBinding{
			ID:                "33333333-3333-4333-8333-333333333333",
			ActorID:           "11111111-1111-4111-8111-111111111111",
			BindingSecretHash: testDigest("device-secret"),
			Status:            DeviceStatusActive,
			AttestationStatus: "verified",
		},
	})

	posture, decision, err := store.LookupActiveDevice(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", DeviceBindingProof{
		DeviceBindingID:    "33333333-3333-4333-8333-333333333333",
		AllowMissingSecret: true,
	})
	if err != nil {
		t.Fatalf("LookupActiveDevice error = %v", err)
	}
	if !decision.Allowed || !posture.Trusted || posture.Revoked {
		t.Fatalf("posture=%#v decision=%#v", posture, decision)
	}
}

func TestStoreUpdateDeviceStatusReturnsNotFoundWhenNoRowsAffected(t *testing.T) {
	store := testStore(&fakeStoreQueries{updateRows: 0})

	err := store.UpdateDeviceStatus(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", "33333333-3333-4333-8333-333333333333", "revoked", time.Now().UTC())
	if !errors.Is(err, ErrDeviceBindingNotFound) {
		t.Fatalf("UpdateDeviceStatus err = %v, want ErrDeviceBindingNotFound", err)
	}
}

func TestStoreUpdateDeviceStatusRejectsReactivationTarget(t *testing.T) {
	store := testStore(&fakeStoreQueries{updateRows: 1})

	err := store.UpdateDeviceStatus(context.Background(), ActorBinding{
		ActorID:   "11111111-1111-4111-8111-111111111111",
		ActorType: ActorTypeCustomer,
	}, "", "33333333-3333-4333-8333-333333333333", DeviceStatusActive, time.Now().UTC())
	if !errors.Is(err, ErrUnsafeDeviceStatusTransition) {
		t.Fatalf("UpdateDeviceStatus err = %v, want ErrUnsafeDeviceStatusTransition", err)
	}
}

func TestStoreLookupActiveActorRejectsUnsafeDigestShape(t *testing.T) {
	store := testStore(&fakeStoreQueries{})

	actor, decision, err := store.LookupActiveActorByKratosIdentityHash(context.Background(), []byte("raw-kratos-identity-id"))
	if err != nil {
		t.Fatalf("LookupActiveActorByKratosIdentityHash error = %v", err)
	}
	if decision.Allowed || actor.ActorID != "" || decision.SafeDiff["identity_hash_valid"] != false {
		t.Fatalf("unsafe digest lookup actor=%#v decision=%#v", actor, decision)
	}
}

func TestStorePropagatesDBUnavailableWithFailClosedDecision(t *testing.T) {
	dbErr := errors.New("database unavailable")
	store := testStore(&fakeStoreQueries{identityErr: dbErr})

	_, decision, err := store.LookupActiveActorByKratosIdentityHash(context.Background(), testDigest("identity-hash"))
	if !errors.Is(err, dbErr) {
		t.Fatalf("err = %v, want database error", err)
	}
	if decision.Allowed || decision.Code != CodeIdentityAdapterUnavailable {
		t.Fatalf("decision = %#v", decision)
	}
}

func testStore(queries *fakeStoreQueries) *Store {
	store := NewStoreWithQueries(queries)
	store.now = func() time.Time {
		return time.Date(2026, 6, 29, 12, 0, 0, 0, time.UTC)
	}
	return store
}

func testDigest(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func testDeviceBindingProof(deviceBindingID string, secret string) DeviceBindingProof {
	return DeviceBindingProof{DeviceBindingID: deviceBindingID, SecretHash: testDigest(secret)}
}

type fakeStoreQueries struct {
	identity           db.AuthActorIdentity
	identityErr        error
	capabilities       []db.AuthActorCapability
	capabilitiesErr    error
	exactCapability    bool
	exactErr           error
	caseCapability     bool
	caseErr            error
	device             db.AuthDeviceBinding
	deviceErr          error
	updateRows         int64
	updateErr          error
	registryRows       []db.AuthStepUpAction
	registryRow        db.AuthStepUpAction
	registryErr        error
	registryVersion    int32
	registryVersionErr error
}

func (f *fakeStoreQueries) GetAuthActorIdentityByKratosHash(context.Context, []byte) (db.AuthActorIdentity, error) {
	return f.identity, f.identityErr
}

func (f *fakeStoreQueries) ListActiveActorCapabilities(context.Context, db.ListActiveActorCapabilitiesParams) ([]db.AuthActorCapability, error) {
	return f.capabilities, f.capabilitiesErr
}

func (f *fakeStoreQueries) HasExactActiveCapability(context.Context, db.HasExactActiveCapabilityParams) (bool, error) {
	return f.exactCapability, f.exactErr
}

func (f *fakeStoreQueries) HasCaseActiveCapability(context.Context, db.HasCaseActiveCapabilityParams) (bool, error) {
	return f.caseCapability, f.caseErr
}

func (f *fakeStoreQueries) GetActiveDeviceBinding(context.Context, db.GetActiveDeviceBindingParams) (db.AuthDeviceBinding, error) {
	return f.device, f.deviceErr
}

func (f *fakeStoreQueries) UpdateDeviceBindingStatus(context.Context, db.UpdateDeviceBindingStatusParams) (int64, error) {
	return f.updateRows, f.updateErr
}

func (f *fakeStoreQueries) ListAuthStepUpActions(context.Context) ([]db.AuthStepUpAction, error) {
	return f.registryRows, f.registryErr
}

func (f *fakeStoreQueries) GetAuthStepUpAction(context.Context, string) (db.AuthStepUpAction, error) {
	return f.registryRow, f.registryErr
}

func (f *fakeStoreQueries) ListAuthStepUpActionsByRoutePattern(context.Context, string) ([]db.AuthStepUpAction, error) {
	return f.registryRows, f.registryErr
}

func (f *fakeStoreQueries) GetAuthStepUpRegistryVersion(context.Context) (int32, error) {
	return f.registryVersion, f.registryVersionErr
}
