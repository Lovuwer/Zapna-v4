package catalog

import (
	"reflect"
	"testing"
)

func TestGuardsStableNamesAndDefaultOff(t *testing.T) {
	want := []GuardName{
		GuardPublishedReadsEnabled,
		GuardPublishApplyEnabled,
		GuardOrderingEnabled,
		GuardOperatorVisibilityEnabled,
		GuardEmergencyPauseNewOrders,
	}
	wantStrings := []string{
		"catalog.published_reads.enabled",
		"catalog.publish_apply.enabled",
		"catalog.ordering.enabled",
		"catalog.operator_visibility.enabled",
		"catalog.emergency_pause_new_orders",
	}
	got := GuardNames()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("GuardNames() = %#v, want %#v", got, want)
	}
	for i, name := range got {
		if string(name) != wantStrings[i] {
			t.Fatalf("guard %d = %q, want %q", i, name, wantStrings[i])
		}
	}
	if !DefaultCatalogGuardSnapshot().AllRouteGuardsDisabled() {
		t.Fatalf("default catalog guards must be off")
	}
}

func TestGuardsDisabledRoutesReturnFeatureDisabled(t *testing.T) {
	for _, action := range []GuardedAction{
		GuardedActionPublishedRead,
		GuardedActionPublishApply,
		GuardedActionCheckoutSnapshot,
		GuardedActionOperatorVisibility,
	} {
		decision := EvaluateGuard(action, DefaultCatalogGuardSnapshot())
		if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
			t.Fatalf("EvaluateGuard(%q, default) = %#v, want feature_disabled block", action, decision)
		}
	}
}

func TestGuardsEnabledRoutesAllowOnlyMatchingActions(t *testing.T) {
	guards := CatalogGuardSnapshot{
		SnapshotAvailable:          true,
		PublishedReadsEnabled:      true,
		PublishApplyEnabled:        true,
		OrderingEnabled:            true,
		OperatorVisibilityEnabled:  true,
		EmergencyPauseNewOrders:    false,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
	for _, action := range []GuardedAction{
		GuardedActionPublishedRead,
		GuardedActionPublishApply,
		GuardedActionCheckoutSnapshot,
		GuardedActionOperatorVisibility,
		GuardedActionExistingOrderVisibility,
	} {
		decision := EvaluateGuard(action, guards)
		if !decision.Allowed || decision.ProblemCode != "" {
			t.Fatalf("EvaluateGuard(%q, enabled) = %#v, want allowed", action, decision)
		}
	}
}

func TestGuardsEmergencyPauseBlocksOnlyNewCheckoutSnapshots(t *testing.T) {
	guards := CatalogGuardSnapshot{
		SnapshotAvailable:          true,
		PublishedReadsEnabled:      true,
		PublishApplyEnabled:        true,
		OrderingEnabled:            true,
		OperatorVisibilityEnabled:  true,
		EmergencyPauseNewOrders:    true,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
	blocked := EvaluateGuard(GuardedActionCheckoutSnapshot, guards)
	if blocked.Allowed || blocked.ProblemCode != ProblemFeatureDisabled || blocked.GuardName != GuardEmergencyPauseNewOrders {
		t.Fatalf("checkout snapshot during emergency pause = %#v, want emergency pause block", blocked)
	}
	for _, action := range []GuardedAction{
		GuardedActionPublishedRead,
		GuardedActionExistingOrderVisibility,
		GuardedActionOperatorVisibility,
	} {
		decision := EvaluateGuard(action, guards)
		if !decision.Allowed {
			t.Fatalf("EvaluateGuard(%q, emergency pause) = %#v, want allowed", action, decision)
		}
	}
}

func TestGuardsFailClosedWhenSnapshotUnavailableOrBoundariesWouldWeaken(t *testing.T) {
	guards := CatalogGuardSnapshot{
		SnapshotAvailable:          false,
		PublishedReadsEnabled:      true,
		PublishApplyEnabled:        true,
		OrderingEnabled:            true,
		OperatorVisibilityEnabled:  true,
		SecurityBoundaryInvariant:  true,
		CheckoutRevalidationNeeded: true,
	}
	decision := EvaluateGuard(GuardedActionCheckoutSnapshot, guards)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
		t.Fatalf("missing snapshot decision = %#v, want fail-closed feature_disabled", decision)
	}
	decision = EvaluateGuard(GuardedActionExistingOrderVisibility, guards)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
		t.Fatalf("existing order visibility with missing snapshot = %#v, want fail-closed feature_disabled", decision)
	}

	guards.SnapshotAvailable = true
	guards.SecurityBoundaryInvariant = false
	decision = EvaluateGuard(GuardedActionPublishApply, guards)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
		t.Fatalf("weakened security boundary decision = %#v, want fail-closed feature_disabled", decision)
	}
	decision = EvaluateGuard(GuardedActionExistingOrderVisibility, guards)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
		t.Fatalf("existing order visibility with weakened boundary = %#v, want fail-closed feature_disabled", decision)
	}

	guards.SecurityBoundaryInvariant = true
	guards.CheckoutRevalidationNeeded = false
	decision = EvaluateGuard(GuardedActionCheckoutSnapshot, guards)
	if decision.Allowed || decision.ProblemCode != ProblemFeatureDisabled {
		t.Fatalf("missing checkout revalidation decision = %#v, want fail-closed feature_disabled", decision)
	}
}
