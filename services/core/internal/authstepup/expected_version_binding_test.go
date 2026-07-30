package authstepup

import (
	"context"
	"strings"
	"testing"
)

func TestImportControlRoomProtectedActionsRequireExpectedVersion(t *testing.T) {
	required := []string{
		StepUpActionCatalogImportApply,
		StepUpActionCatalogImportApprove,
		StepUpActionCatalogImportRepair,
		StepUpActionCommercialConfigurationActivate,
		StepUpActionMappingProfileActivate,
		StepUpActionMappingProfileRevoke,
	}
	for _, actionKey := range required {
		metadata, ok := GeneratedStepUpActionMetadataByKey(actionKey)
		if !ok {
			t.Fatalf("missing metadata for %q", actionKey)
		}
		action := StepUpAction{ActionKey: actionKey}
		if !metadata.RequiresExpectedVersion || !action.RequiresExpectedVersion() {
			t.Errorf("action %q does not require expected version", actionKey)
		}
		if _, decision := bindExpectedVersion(action, expectedVersionResourceTarget(actionKey), nil); decision.Allowed {
			t.Errorf("action %q allowed a missing expected version", actionKey)
		}
	}
	if (StepUpAction{ActionKey: StepUpActionAccountDelete}).RequiresExpectedVersion() {
		t.Fatal("unrelated protected action unexpectedly requires an expected version")
	}
}

func TestExpectedVersionChangesCanonicalTargetHash(t *testing.T) {
	action := StepUpAction{ActionKey: StepUpActionCatalogImportApprove}
	base := expectedVersionResourceTarget(action.ActionKey)
	versionOne := uint64(1)
	versionTwo := uint64(2)

	first, decision := bindExpectedVersion(action, base, &versionOne)
	if !decision.Allowed {
		t.Fatalf("bind version one decision=%#v", decision)
	}
	second, decision := bindExpectedVersion(action, base, &versionTwo)
	if !decision.Allowed {
		t.Fatalf("bind version two decision=%#v", decision)
	}
	versionOne = 99
	if first.ExpectedVersion == nil || *first.ExpectedVersion != 1 {
		t.Fatal("bound expected version was not cloned")
	}

	firstJSON, err := CanonicalTargetJSON(first)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(firstJSON, `"expected_version":1`) ||
		!strings.Contains(firstJSON, `"v":"`+TargetHashExpectedVersionBindingV2+`"`) {
		t.Fatalf("version-bound canonical target=%s", firstJSON)
	}
	firstHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), first)
	if err != nil {
		t.Fatal(err)
	}
	secondHash, err := ComputeTargetHash(context.Background(), targetHashTestPepperProvider(), second)
	if err != nil {
		t.Fatal(err)
	}
	if firstHash.Value == secondHash.Value {
		t.Fatal("different expected versions produced the same target hash")
	}
}

func TestExpectedVersionBindingRejectsUnexpectedOrNonResourceVersion(t *testing.T) {
	version := uint64(0)
	ordinary := StepUpAction{ActionKey: StepUpActionAccountDelete}
	if _, decision := bindExpectedVersion(ordinary, expectedVersionResourceTarget(ordinary.ActionKey), &version); decision.Allowed {
		t.Fatal("unversioned action accepted an expected version")
	}

	target := Target{
		ActionKey:       StepUpActionCatalogImportApprove,
		ActorID:         "11111111-1111-4111-8111-111111111111",
		Binding:         TargetBindingTenant,
		TargetID:        "22222222-2222-4222-8222-222222222222",
		TargetType:      "tenant",
		TenantID:        "22222222-2222-4222-8222-222222222222",
		ExpectedVersion: &version,
	}
	if _, err := CanonicalTargetJSON(target); err == nil {
		t.Fatal("non-resource target accepted expected version")
	}
}

func expectedVersionResourceTarget(actionKey string) Target {
	return Target{
		ActionKey:  actionKey,
		ActorID:    "11111111-1111-4111-8111-111111111111",
		Binding:    TargetBindingResource,
		TargetID:   "33333333-3333-4333-8333-333333333333",
		TargetType: "catalog_import_run",
		TenantID:   "22222222-2222-4222-8222-222222222222",
	}
}
