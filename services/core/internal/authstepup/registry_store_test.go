package authstepup

import (
	"context"
	"fmt"
	"reflect"
	"testing"
)

func TestRegistryStoreLoadsMigrationSeedRows(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	store := NewStore(pool)

	rows, err := store.ListStepUpActions(ctx)
	if err != nil {
		t.Fatalf("ListStepUpActions: %v", err)
	}
	if got, want := len(rows), len(expectedStepUpRegistryRows()); got != want {
		t.Fatalf("registry row count = %d, want %d", got, want)
	}

	byKey := map[string]StepUpAction{}
	for _, row := range rows {
		byKey[row.ActionKey] = row
	}
	for _, expected := range expectedStepUpRegistryRows() {
		actual, ok := byKey[expected.ActionKey]
		if !ok {
			t.Fatalf("registry row %s missing", expected.ActionKey)
		}
		if !reflect.DeepEqual(actual, expected) {
			t.Fatalf("registry row %s = %#v, want %#v", expected.ActionKey, actual, expected)
		}
	}

	for _, blocked := range blockedStepUpActionKeys() {
		if _, ok := byKey[blocked]; ok {
			t.Fatalf("blocked registry row %s was seeded", blocked)
		}
	}
}

func TestRegistryStoreFetchesByKeyAndRoutePattern(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	store := NewStore(pool)

	row, decision, err := store.LookupStepUpAction(ctx, StepUpActionPaymentMethodRemove)
	if err != nil {
		t.Fatalf("LookupStepUpAction: %v", err)
	}
	if row.Capability != "customer.payment_method.delete" {
		t.Fatalf("lookup row=%#v decision=%#v", row, decision)
	}
	if decision.Allowed || decision.Code != CodeStepUpActionDisabled {
		t.Fatalf("initial disabled/shadow registry lookup must fail closed, decision=%#v", decision)
	}

	rows, err := store.ListStepUpActionsByRoutePattern(ctx, "DELETE /v1/users/me/payment-methods/{token_id}")
	if err != nil {
		t.Fatalf("ListStepUpActionsByRoutePattern: %v", err)
	}
	if len(rows) != 1 || rows[0].ActionKey != StepUpActionPaymentMethodRemove {
		t.Fatalf("route lookup rows = %#v", rows)
	}

	blockedActionKey := blockedStepUpActionKeys()[0]
	_, missing, err := store.LookupStepUpAction(ctx, blockedActionKey)
	if err != nil {
		t.Fatalf("LookupStepUpAction(%s) error = %v", blockedActionKey, err)
	}
	if missing.Allowed || missing.Code != CodeStepUpActionNotRegistered {
		t.Fatalf("blocked missing action decision = %#v", missing)
	}
}

func TestRegistryStoreReadsCurrentVersion(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	store := NewStore(pool)

	version, err := store.CurrentStepUpRegistryVersion(ctx)
	if err != nil {
		t.Fatalf("CurrentStepUpRegistryVersion: %v", err)
	}
	if version != 1 {
		t.Fatalf("registry version = %d, want 1", version)
	}
}

func TestRegistryStoreSeedRowsCannotAuthorizeProductionMutation(t *testing.T) {
	ctx, pool := authStoreIntegrationPool(t)
	store := NewStore(pool)

	rows, err := store.ListStepUpActions(ctx)
	if err != nil {
		t.Fatalf("ListStepUpActions: %v", err)
	}
	for _, row := range rows {
		t.Run(row.ActionKey, func(t *testing.T) {
			if len(row.RoutePatterns) == 0 {
				t.Fatalf("row route patterns = %#v", row.RoutePatterns)
			}
			for _, routePattern := range row.RoutePatterns {
				decision := row.EvaluateProductionMutation(routePattern)
				if decision.Allowed {
					t.Fatalf("initial row authorized production mutation for %q: %#v", routePattern, decision)
				}
				if decision.Code != CodeStepUpActionDisabled {
					t.Fatalf("initial production decision for %q = %#v", routePattern, decision)
				}
			}
		})
	}
}

func TestRegistryStoreDatabaseErrorsFailClosed(t *testing.T) {
	store := NewStoreWithQueries(&fakeStoreQueries{registryErr: fmt.Errorf("database down")})

	_, decision, err := store.LookupStepUpAction(context.Background(), StepUpActionAccountDelete)
	if err == nil {
		t.Fatalf("expected database error")
	}
	if decision.Allowed || decision.Code != CodeStepUpUnavailable {
		t.Fatalf("database failure decision = %#v", decision)
	}
}
