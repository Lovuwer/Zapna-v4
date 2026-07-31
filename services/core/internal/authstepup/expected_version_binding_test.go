package authstepup

import (
	"context"
	"strings"
	"testing"

	"github.com/zapna/core/internal/tenantscope"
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
		if _, decision := bindExpectedVersion(action, expectedVersionResourceTarget(actionKey, uint64Pointer(0)), nil); decision.Allowed {
			t.Errorf("action %q allowed a missing expected version", actionKey)
		}
	}
	if (StepUpAction{ActionKey: StepUpActionAccountDelete}).RequiresExpectedVersion() {
		t.Fatal("unrelated protected action unexpectedly requires an expected version")
	}
}

func TestExpectedVersionChangesCanonicalTargetHash(t *testing.T) {
	action := StepUpAction{ActionKey: StepUpActionCatalogImportApprove}
	versionOne := uint64(1)
	versionTwo := uint64(2)

	first, decision := bindExpectedVersion(action, expectedVersionResourceTarget(action.ActionKey, &versionOne), &versionOne)
	if !decision.Allowed {
		t.Fatalf("bind version one decision=%#v", decision)
	}
	second, decision := bindExpectedVersion(action, expectedVersionResourceTarget(action.ActionKey, &versionTwo), &versionTwo)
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
	if _, decision := bindExpectedVersion(ordinary, expectedVersionResourceTarget(ordinary.ActionKey, nil), &version); decision.Allowed {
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

func TestExpectedVersionBindingRequiresAndMatchesAuthoritativeVersion(t *testing.T) {
	t.Parallel()

	action := StepUpAction{ActionKey: StepUpActionCommercialConfigurationActivate}
	zero := uint64(0)
	current := uint64(9)
	stale := uint64(8)

	for _, test := range []struct {
		name          string
		authoritative *uint64
		expected      *uint64
		wantAllowed   bool
		wantCode      string
		wantReason    string
	}{
		{
			name:       "missing caller value wins before missing authority",
			wantCode:   CodeStepUpProofInvalid,
			wantReason: "expected_version_missing",
		},
		{
			name:       "missing authoritative value",
			expected:   &current,
			wantCode:   CodeStepUpUnavailable,
			wantReason: "authoritative_version_unavailable",
		},
		{
			name:          "stale caller value",
			authoritative: &current,
			expected:      &stale,
			wantCode:      CodeStepUpTargetMismatch,
			wantReason:    "expected_version_mismatch",
		},
		{
			name:          "zero matches",
			authoritative: &zero,
			expected:      &zero,
			wantAllowed:   true,
		},
		{
			name:          "current matches",
			authoritative: &current,
			expected:      &current,
			wantAllowed:   true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			target, decision := bindExpectedVersion(
				action,
				expectedVersionResourceTarget(action.ActionKey, test.authoritative),
				test.expected,
			)
			if decision.Allowed != test.wantAllowed || decision.Code != test.wantCode {
				t.Fatalf("decision = %#v, want allowed=%t code=%q", decision, test.wantAllowed, test.wantCode)
			}
			if test.wantAllowed {
				if target.ExpectedVersion == nil || *target.ExpectedVersion != *test.expected {
					t.Fatalf("bound target expected version = %v", target.ExpectedVersion)
				}
				if target.ExpectedVersion == test.expected {
					t.Fatal("bound target retained caller expected-version pointer")
				}
				return
			}
			if got := decision.SafeDiff["step_up_proof"]; got != test.wantReason {
				t.Fatalf("safe reason = %#v, want %q", got, test.wantReason)
			}
			for key, value := range decision.SafeDiff {
				if key != "step_up_proof" && key != "authz_outcome" {
					t.Fatalf("denial leaked unexpected detail %q=%#v", key, value)
				}
			}
		})
	}
}

func TestEveryExpectedVersionActionFailsWithoutAuthoritativeVersion(t *testing.T) {
	t.Parallel()

	expected := uint64(0)
	for _, actionKey := range GeneratedStepUpActionKeys() {
		action := StepUpAction{ActionKey: actionKey}
		if !action.RequiresExpectedVersion() {
			continue
		}
		_, decision := bindExpectedVersion(
			action,
			expectedVersionResourceTarget(action.ActionKey, nil),
			&expected,
		)
		if decision.Allowed || decision.Code != CodeStepUpUnavailable ||
			decision.SafeDiff["step_up_proof"] != "authoritative_version_unavailable" {
			t.Errorf("action %q decision = %#v, want authoritative unavailable", action.ActionKey, decision)
		}
	}
}

func TestAuthoritativeResourceLookupFieldsAreExcludedFromCanonicalTarget(t *testing.T) {
	t.Parallel()

	expected := uint64(4)
	firstAuthority := uint64(4)
	secondAuthority := uint64(99)
	first := expectedVersionResourceTarget(StepUpActionCatalogImportApprove, &firstAuthority)
	second := expectedVersionResourceTarget(StepUpActionCatalogImportApprove, &secondAuthority)
	first.ExpectedVersion = &expected
	second.ExpectedVersion = &expected
	first.resourceScope = tenantscope.Scope{
		TenantID: first.TenantID,
		StoreID:  "44444444-4444-4444-8444-444444444444",
		OutletID: "55555555-5555-4555-8555-555555555555",
	}
	second.resourceScope = tenantscope.Scope{
		TenantID: second.TenantID,
		StoreID:  "66666666-6666-4666-8666-666666666666",
		OutletID: "77777777-7777-4777-8777-777777777777",
	}

	firstJSON, err := CanonicalTargetJSON(first)
	if err != nil {
		t.Fatal(err)
	}
	secondJSON, err := CanonicalTargetJSON(second)
	if err != nil {
		t.Fatal(err)
	}
	if firstJSON != secondJSON {
		t.Fatalf("lookup-only fields changed canonical JSON:\nfirst=%s\nsecond=%s", firstJSON, secondJSON)
	}
	for _, forbidden := range []string{
		"authoritative",
		"resource_scope",
		first.resourceScope.StoreID,
		first.resourceScope.OutletID,
		second.resourceScope.StoreID,
		second.resourceScope.OutletID,
		`"expected_version":99`,
	} {
		if strings.Contains(firstJSON, forbidden) || strings.Contains(secondJSON, forbidden) {
			t.Fatalf("canonical JSON exposed lookup-only value %q: %s / %s", forbidden, firstJSON, secondJSON)
		}
	}
}

func TestNormalizeTargetRejectsLookupAuthorityOnNonResourceAndInconsistentScope(t *testing.T) {
	t.Parallel()

	version := uint64(1)
	nonResource := Target{
		ActionKey:            StepUpActionAccountDelete,
		ActorID:              "11111111-1111-4111-8111-111111111111",
		Binding:              TargetBindingActor,
		OwnerActorID:         "11111111-1111-4111-8111-111111111111",
		TargetID:             "11111111-1111-4111-8111-111111111111",
		TargetType:           "actor",
		authoritativeVersion: &version,
	}
	if _, err := CanonicalTargetJSON(nonResource); err == nil {
		t.Fatal("non-resource target accepted authoritative version lookup state")
	}

	resource := expectedVersionResourceTarget(StepUpActionCatalogImportApprove, &version)
	resource.resourceScope = tenantscope.Scope{
		TenantID: "99999999-9999-4999-8999-999999999999",
		StoreID:  "44444444-4444-4444-8444-444444444444",
		OutletID: "55555555-5555-4555-8555-555555555555",
	}
	if _, err := CanonicalTargetJSON(resource); err == nil {
		t.Fatal("resource target accepted a scope inconsistent with its tenant")
	}
}

func expectedVersionResourceTarget(actionKey string, authoritativeVersion *uint64) Target {
	return Target{
		ActionKey:            actionKey,
		ActorID:              "11111111-1111-4111-8111-111111111111",
		Binding:              TargetBindingResource,
		TargetID:             "33333333-3333-4333-8333-333333333333",
		TargetType:           "catalog_import_run",
		TenantID:             "22222222-2222-4222-8222-222222222222",
		authoritativeVersion: cloneExpectedVersion(authoritativeVersion),
	}
}

func uint64Pointer(value uint64) *uint64 {
	return &value
}
