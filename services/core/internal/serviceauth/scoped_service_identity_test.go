package serviceauth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
)

func TestScopedServiceIdentityUsesConstantTimeCredentialAndExactScope(t *testing.T) {
	identity, err := NewScopedServiceIdentity(ScopedServiceIdentityConfig{
		ActorID: "service:v2-029-variant-activation", Capability: "upload.variant_origin.activate",
		TokenSHA256: serviceTokenDigest("activation-token"), Scope: testServiceScope(),
	})
	if err != nil {
		t.Fatalf("NewScopedServiceIdentity: %v", err)
	}
	if err := identity.AuthenticateBearer("Bearer activation-token", "upload.variant_origin.activate", testServiceScope()); err != nil {
		t.Fatalf("AuthenticateBearer valid identity: %v", err)
	}

	wrongScope := testServiceScope()
	wrongScope.OutletID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	for _, test := range []struct {
		name       string
		authority  string
		capability string
		scope      tenantscope.Scope
	}{
		{name: "wrong credential", authority: "Bearer wrong", capability: "upload.variant_origin.activate", scope: testServiceScope()},
		{name: "missing bearer", authority: "activation-token", capability: "upload.variant_origin.activate", scope: testServiceScope()},
		{name: "forged capability", authority: "Bearer activation-token", capability: "upload.ready_image.read", scope: testServiceScope()},
		{name: "forged scope", authority: "Bearer activation-token", capability: "upload.variant_origin.activate", scope: wrongScope},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := identity.AuthenticateBearer(test.authority, test.capability, test.scope); !errors.Is(err, ErrScopedServiceDenied) {
				t.Fatalf("AuthenticateBearer error = %v, want denial", err)
			}
		})
	}
}

func TestScopedServiceIdentityRejectsMalformedOrRotatedOutConfiguration(t *testing.T) {
	valid := ScopedServiceIdentityConfig{
		ActorID: "service:v2-029-variant-activation", Capability: "upload.variant_origin.activate",
		TokenSHA256: serviceTokenDigest("activation-token"), Scope: testServiceScope(),
	}
	for _, test := range []struct {
		name   string
		mutate func(*ScopedServiceIdentityConfig)
	}{
		{name: "actor", mutate: func(value *ScopedServiceIdentityConfig) { value.ActorID = "" }},
		{name: "capability", mutate: func(value *ScopedServiceIdentityConfig) { value.Capability = "" }},
		{name: "token hash", mutate: func(value *ScopedServiceIdentityConfig) { value.TokenSHA256 = "not-a-hash" }},
		{name: "scope", mutate: func(value *ScopedServiceIdentityConfig) { value.Scope.StoreID = "" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid
			test.mutate(&candidate)
			if _, err := NewScopedServiceIdentity(candidate); !errors.Is(err, ErrScopedServiceConfiguration) {
				t.Fatalf("NewScopedServiceIdentity error = %v", err)
			}
		})
	}
	rotated, err := NewScopedServiceIdentity(ScopedServiceIdentityConfig{
		ActorID: valid.ActorID, Capability: valid.Capability, Scope: valid.Scope,
		TokenSHA256: serviceTokenDigest("rotated-token"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := rotated.AuthenticateBearer("Bearer activation-token", valid.Capability, valid.Scope); !errors.Is(err, ErrScopedServiceDenied) {
		t.Fatalf("old credential after rotation error = %v", err)
	}
}

func serviceTokenDigest(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func testServiceScope() tenantscope.Scope {
	return tenantscope.Scope{
		TenantID: "11111111-1111-4111-8111-111111111111",
		StoreID: "22222222-2222-4222-8222-222222222222",
		OutletID: "33333333-3333-4333-8333-333333333333",
	}
}
