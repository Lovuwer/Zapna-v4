package sourcetruth

import (
	"strings"
	"testing"
)

func TestPauseBlocksUnsafeImportAssertions(t *testing.T) {
	flags := SourceTruthFlags{
		SnapshotAvailable:      true,
		GuardrailChecksEnabled: true,
		ImportEmergencyPause:   true,
	}
	tests := []struct {
		name    string
		action  string
		spec    SourceSpec
		state   AuthorityState
		safeRef string
		context map[string]string
	}{
		{name: "upload", action: ProposedActionUploadSourceEvidence, spec: SourceSpecV2029, state: AuthorityStateSourceEvidenceUploaded, safeRef: "upload:batch-001"},
		{name: "parse", action: ProposedActionParseSourceEvidence, spec: SourceSpecV2033, state: AuthorityStateSourceEvidenceStaged, safeRef: "parse_run:parse-001"},
		{name: "mapping", action: ProposedActionSuggestMapping, spec: SourceSpecV2035, state: AuthorityStateMappingSuggested, safeRef: "mapping_run:map-001"},
		{name: "approve", action: ProposedActionApprovePublish, spec: SourceSpecV2025, state: AuthorityStatePublishReviewPending, safeRef: "import_run:import-001", context: map[string]string{"approval_ref": "approval:approval-001"}},
		{name: "apply", action: ProposedActionPublishApply, spec: SourceSpecV2025, state: AuthorityStatePublishApprovedNotApply, safeRef: "import_run:import-001", context: map[string]string{"approval_ref": "approval:approval-001"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvaluateCheckWithFlags(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     tt.spec,
				CurrentState:   tt.state,
				ProposedAction: tt.action,
				SafeRef:        tt.safeRef,
				RequestContext: tt.context,
			}, flags)
			if err != nil {
				t.Fatalf("EvaluateCheckWithFlags returned error: %v", err)
			}
			if result.Result != CheckResultBlocked || result.GuardrailCode != GuardrailPendingImportInvisibleToCustomer {
				t.Fatalf("result = %#v, want paused import block", result)
			}
			if !strings.Contains(strings.ToLower(result.Message), "pause") {
				t.Fatalf("message = %q, want pause reason", result.Message)
			}
		})
	}
}

func TestPauseKeepsPublishedCheckoutReadable(t *testing.T) {
	result, err := EvaluateCheckWithFlags(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2024,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "listing:listing-001",
	}, SourceTruthFlags{SnapshotAvailable: true, GuardrailChecksEnabled: true, ImportEmergencyPause: true})
	if err != nil {
		t.Fatalf("EvaluateCheckWithFlags returned error: %v", err)
	}
	if result.Result != CheckResultPassed || result.GuardrailCode != GuardrailPublishedCatalogRequiredCheckout {
		t.Fatalf("published checkout during pause = %#v, want pass", result)
	}
}

func TestPauseFailsClosedForUnsafeMutationsWhenFlagSnapshotUnavailable(t *testing.T) {
	result, err := EvaluateCheckWithFlags(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2025,
		CurrentState:   AuthorityStatePublishApprovedNotApply,
		ProposedAction: ProposedActionPublishApply,
		SafeRef:        "import_run:import-001",
		RequestContext: map[string]string{"approval_ref": "approval:approval-001"},
	}, SourceTruthFlags{})
	if err != nil {
		t.Fatalf("EvaluateCheckWithFlags returned error: %v", err)
	}
	if result.Result != CheckResultBlocked || !strings.Contains(strings.ToLower(result.Message), "fail closed") {
		t.Fatalf("result = %#v, want fail-closed block", result)
	}
}

func TestSourceTruthFlagKeysUseCanonicalNamespace(t *testing.T) {
	for _, key := range []string{
		FlagSourceTruthGuardrailChecksEnabled,
		FlagSourceTruthImportEmergencyPause,
		FlagSourceTruthDiagnosticsEnabled,
	} {
		if !strings.HasPrefix(key, "source_truth.") {
			t.Fatalf("flag key %q must use source_truth namespace", key)
		}
		if strings.HasPrefix(key, "byo_erp.") {
			t.Fatalf("flag key %q must not use legacy byo_erp namespace", key)
		}
	}
}
