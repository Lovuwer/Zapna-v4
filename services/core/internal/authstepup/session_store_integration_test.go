package authstepup

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSessionStoreIntegrationTenantScopedListAndRevoke(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	runID := time.Now().UTC().UnixNano()
	actorID := integrationUUID(runID, 70)
	deviceID := integrationUUID(runID, 71)

	insertAuthActorIdentity(t, ctx, pool, actorID, testDigest(fmt.Sprintf("session-store-identity-hash-%d", runID)), ActorTypeCustomer, ActorStatusActive)
	insertTenantCapability(t, ctx, pool, storeTestTenantA, actorID, "customer.session.read")
	insertDeviceBinding(t, ctx, pool, actorID, deviceID, DeviceStatusActive, "verified")

	store := NewPostgresLocalSessionStore(pool)
	authContext := AuthContext{
		ActorID:         actorID,
		ActorType:       ActorTypeCustomer,
		TenantID:        storeTestTenantA,
		DeviceBindingID: deviceID,
	}

	sessions, err := store.ListSessions(ctx, SessionListQuery{
		Context:       authContext,
		TargetActorID: actorID,
		TenantID:      storeTestTenantA,
		RequestID:     storeTestRequest,
	})
	if err != nil {
		t.Fatalf("ListSessions tenant A: %v", err)
	}
	if len(sessions) != 1 || sessions[0].DeviceBindingID != deviceID || sessions[0].TenantID != storeTestTenantA {
		t.Fatalf("ListSessions tenant A = %#v, want one tenant-scoped session", sessions)
	}

	crossTenantSessions, err := store.ListSessions(ctx, SessionListQuery{
		Context:       authContext,
		TargetActorID: actorID,
		TenantID:      storeTestTenantB,
		RequestID:     storeTestRequest,
	})
	if err != nil {
		t.Fatalf("ListSessions tenant B: %v", err)
	}
	if len(crossTenantSessions) != 0 {
		t.Fatalf("ListSessions tenant B leaked sessions: %#v", crossTenantSessions)
	}

	_, err = store.RevokeSession(ctx, SessionRevokeMutation{
		Context: authContext,
		Session: SessionRecord{
			SessionID:       zapnaSessionIDFromLocalBinding(deviceID),
			DeviceBindingID: deviceID,
			ActorID:         actorID,
			TenantID:        storeTestTenantA,
			Status:          "active",
		},
		TenantID:  storeTestTenantB,
		RequestID: storeTestRequest,
	})
	if !errors.Is(err, ErrDeviceBindingNotFound) {
		t.Fatalf("cross-tenant RevokeSession err = %v, want ErrDeviceBindingNotFound", err)
	}

	result, err := store.RevokeSession(ctx, SessionRevokeMutation{
		Context: authContext,
		Session: SessionRecord{
			SessionID:       zapnaSessionIDFromLocalBinding(deviceID),
			DeviceBindingID: deviceID,
			ActorID:         actorID,
			TenantID:        storeTestTenantA,
			Status:          "active",
		},
		TenantID:  storeTestTenantA,
		RequestID: storeTestRequest,
		RevokedAt: time.Date(2026, 6, 30, 13, 40, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("RevokeSession tenant A: %v", err)
	}
	if result.SessionID != zapnaSessionIDFromLocalBinding(deviceID) || result.Status != "revoked" || result.AlreadyRevoked {
		t.Fatalf("RevokeSession tenant A result = %#v", result)
	}
}
