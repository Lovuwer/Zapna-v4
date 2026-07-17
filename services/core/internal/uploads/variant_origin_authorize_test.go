package uploads

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
)

type variantOriginAuthorizer interface {
	Authorize(context.Context, VariantOriginRequest) error
}

func TestVariantOriginDeprecatedAuthorizeRouteReusesEligibilityWithoutOpeningStorage(t *testing.T) {
	candidate := variantOriginCandidateForTest([]byte("authorize-only"))
	for _, test := range []struct {
		name    string
		guards  GuardSnapshot
		wantErr error
	}{
		{name: "eligible", guards: fullyEnabledGuards()},
		{name: "guard denied", guards: GuardSnapshot{}, wantErr: ErrVariantOriginDenied},
	} {
		t.Run(test.name, func(t *testing.T) {
			store := &variantOriginMemoryStore{candidates: []variantOriginCandidate{candidate}, guards: test.guards}
			storage := &variantOriginStorageStub{}
			service := mustVariantOriginService(t, store, storage, t.TempDir())
			authorizer, ok := any(service).(variantOriginAuthorizer)
			if !ok {
				t.Fatal("VariantOriginService does not expose deprecated authorize-only eligibility")
			}
			err := authorizer.Authorize(context.Background(), VariantOriginRequest{
				OpaqueRef: candidate.OpaqueReference,
				RequestID: uuid.NewString(),
			})
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("Authorize error = %v, want %v", err, test.wantErr)
			}
			if storage.openCount != 0 {
				t.Fatalf("authorize-only opened provider storage %d times", storage.openCount)
			}
			if test.wantErr == nil && len(store.audits) != 1 {
				t.Fatalf("eligible authorize audit count = %d, want 1", len(store.audits))
			}
			if test.wantErr != nil && len(store.audits) != 0 {
				t.Fatalf("denied authorize persisted audit: %#v", store.audits)
			}
		})
	}
}
