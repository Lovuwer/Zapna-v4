package catalogimport

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/zapna/core/internal/idempotency"
)

type recordingDecisionCoordinateStore struct {
	rejectingWorkflowStore
	coordinate ScopedDecisionCoordinate
	err        error
	calls      int
	scope      Scope
	decisionID string
}

func (store *recordingDecisionCoordinateStore) ResolveScopedDecisionCoordinate(
	_ context.Context,
	scope Scope,
	decisionID string,
) (ScopedDecisionCoordinate, error) {
	store.calls++
	store.scope = scope
	store.decisionID = decisionID
	if store.err != nil {
		return ScopedDecisionCoordinate{}, store.err
	}
	return store.coordinate, nil
}

func TestResolveScopedDecisionCoordinateRequiresCapabilityBeforeLookup(t *testing.T) {
	store := &recordingDecisionCoordinateStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true})

	_, err := service.ResolveScopedDecisionCoordinate(context.Background(), validScope(), "11111111-1111-4111-8111-111111111111")
	if !errors.Is(err, ErrCapabilityRequired) {
		t.Fatalf("error = %v, want capability required", err)
	}
	if store.calls != 0 {
		t.Fatalf("resolver calls = %d, want 0", store.calls)
	}
}

func TestResolveScopedDecisionCoordinateRequiresValidateGuardBeforeLookup(t *testing.T) {
	store := &recordingDecisionCoordinateStore{}
	service := NewService(store, StaticGuards{}, allowingRouteAuthorizer{})

	_, err := service.ResolveScopedDecisionCoordinate(context.Background(), validScope(), "11111111-1111-4111-8111-111111111111")
	assertProblemCode(t, err, ProblemFeatureDisabled)
	if store.calls != 0 {
		t.Fatalf("resolver calls = %d, want 0", store.calls)
	}
}

func TestResolveScopedDecisionCoordinateNormalizesUUIDAndReturnsTypedCoordinate(t *testing.T) {
	store := &recordingDecisionCoordinateStore{coordinate: ScopedDecisionCoordinate{
		DecisionID:  "11111111-1111-4111-8111-111111111111",
		ImportRunID: "22222222-2222-4222-8222-222222222222",
		StagedRowID: "33333333-3333-4333-8333-333333333333",
	}}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	scope := validScope()
	scope.TenantID = strings.ToUpper(scope.TenantID)
	scope.StoreID = strings.ToUpper(scope.StoreID)
	scope.OutletID = strings.ToUpper(scope.OutletID)
	decisionID := strings.ToUpper(store.coordinate.DecisionID)

	got, err := service.ResolveScopedDecisionCoordinate(context.Background(), scope, decisionID)
	if err != nil {
		t.Fatal(err)
	}
	if got != store.coordinate {
		t.Fatalf("coordinate = %#v, want %#v", got, store.coordinate)
	}
	if store.calls != 1 || store.decisionID != store.coordinate.DecisionID {
		t.Fatalf("resolver call = %d/%q, want 1/%q", store.calls, store.decisionID, store.coordinate.DecisionID)
	}
	if store.scope.TenantID != strings.ToLower(scope.TenantID) ||
		store.scope.StoreID != strings.ToLower(scope.StoreID) ||
		store.scope.OutletID != strings.ToLower(scope.OutletID) {
		t.Fatalf("trusted scope = %#v, want normalized UUID scope", store.scope)
	}
}

func TestResolveScopedDecisionCoordinateRejectsInvalidDecisionID(t *testing.T) {
	store := &recordingDecisionCoordinateStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})

	_, err := service.ResolveScopedDecisionCoordinate(context.Background(), validScope(), "not-a-uuid")
	if !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("error = %v, want invalid domain value", err)
	}
	if store.calls != 0 {
		t.Fatalf("resolver calls = %d, want 0", store.calls)
	}
}

func TestResolveScopedDecisionCoordinateReturnsStoreUnavailableWithoutResolver(t *testing.T) {
	service := NewService(rejectingWorkflowStore{}, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})

	_, err := service.ResolveScopedDecisionCoordinate(context.Background(), validScope(), "11111111-1111-4111-8111-111111111111")
	if !errors.Is(err, idempotency.ErrStoreUnavailable) {
		t.Fatalf("error = %v, want store unavailable", err)
	}
}

func TestResolveScopedDecisionCoordinateConcealsWrongScope(t *testing.T) {
	const decisionID = "11111111-1111-4111-8111-111111111111"
	tests := []struct {
		name   string
		mutate func(*Scope)
	}{
		{name: "wrong tenant", mutate: func(scope *Scope) { scope.TenantID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa" }},
		{name: "wrong store", mutate: func(scope *Scope) { scope.StoreID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb" }},
		{name: "wrong outlet", mutate: func(scope *Scope) { scope.OutletID = "cccccccc-cccc-4ccc-8ccc-cccccccccccc" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := &recordingDecisionCoordinateStore{err: ErrDecisionCoordinateNotFound}
			service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
			scope := validScope()
			test.mutate(&scope)

			_, err := service.ResolveScopedDecisionCoordinate(context.Background(), scope, decisionID)
			if !errors.Is(err, ErrDecisionCoordinateNotFound) {
				t.Fatalf("error = %v, want concealed not found", err)
			}
			if strings.Contains(err.Error(), scope.TenantID) || strings.Contains(err.Error(), scope.StoreID) || strings.Contains(err.Error(), scope.OutletID) {
				t.Fatalf("error leaks scope: %v", err)
			}
		})
	}
}

func TestDecisionRequestHashBindsPublicDecisionID(t *testing.T) {
	base := DecisionCommand{
		ImportRunID:        "22222222-2222-4222-8222-222222222222",
		StagedRowID:        "33333333-3333-4333-8333-333333333333",
		ExpectedRunVersion: 2,
		ExpectedRowVersion: 3,
		Decision:           DecisionAccept,
		IdempotencyKey:     "decision-hash",
	}
	first, err := decisionRequestHash(validScope(), base)
	if err != nil {
		t.Fatal(err)
	}
	wantPairOnly, err := workflowRequestHash(
		"zapna.catalog-import.decision-request.v1",
		validScope(),
		[]byte(base.ImportRunID),
		[]byte(base.StagedRowID),
		uint64Bytes(base.ExpectedRunVersion),
		uint64Bytes(base.ExpectedRowVersion),
		[]byte(base.Decision),
		[]byte("reopen_revoked_approval=false"),
		[]byte("absent"),
		[]byte("absent"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if first != wantPairOnly {
		t.Fatalf("pair-only request hash = %q, want frozen legacy vector %q", first, wantPairOnly)
	}
	second := base
	second.DecisionID = "11111111-1111-4111-8111-111111111111"
	withPublicID, err := decisionRequestHash(validScope(), second)
	if err != nil {
		t.Fatal(err)
	}
	wantWithPublicID, err := workflowRequestHash(
		"zapna.catalog-import.decision-request.v1",
		validScope(),
		[]byte(second.ImportRunID),
		[]byte(second.StagedRowID),
		uint64Bytes(second.ExpectedRunVersion),
		uint64Bytes(second.ExpectedRowVersion),
		[]byte(second.Decision),
		[]byte("decision_id:"+second.DecisionID),
		[]byte("reopen_revoked_approval=false"),
		[]byte("absent"),
		[]byte("absent"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if withPublicID != wantWithPublicID {
		t.Fatalf("resolver-bound request hash = %q, want frozen resolver vector %q", withPublicID, wantWithPublicID)
	}
	if first == withPublicID {
		t.Fatalf("pair-only and resolver-bound request hashes match: %q", first)
	}
	third := base
	third.DecisionID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	otherPublicID, err := decisionRequestHash(validScope(), third)
	if err != nil {
		t.Fatal(err)
	}
	if withPublicID == otherPublicID {
		t.Fatalf("different public decision IDs share request hash: %q", withPublicID)
	}
	pairOnlyReplay, err := decisionRequestHash(validScope(), base)
	if err != nil {
		t.Fatal(err)
	}
	if first != pairOnlyReplay {
		t.Fatalf("pair-only request hash changed between calls: %q != %q", first, pairOnlyReplay)
	}
}

func TestDecisionCommandRejectsMismatchedPublicIDBeforeStore(t *testing.T) {
	store := &recordingWorkflowStore{}
	service := NewService(store, StaticGuards{ValidateEnabled: true}, allowingRouteAuthorizer{})
	_, err := service.Decide(context.Background(), validScope(), DecisionCommand{
		DecisionID:         "11111111-1111-4111-8111-111111111111",
		ImportRunID:        "22222222-2222-4222-8222-222222222222",
		ExpectedRunVersion: 1,
		Decision:           DecisionAccept,
		IdempotencyKey:     "decision-mismatch",
	})
	if !errors.Is(err, ErrInvalidDomainValue) {
		t.Fatalf("error = %v, want invalid coordinate pair", err)
	}
	if store.decision.ImportRunID != "" {
		t.Fatalf("decision store received incomplete resolver handoff: %#v", store.decision)
	}
}
