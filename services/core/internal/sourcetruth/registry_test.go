package sourcetruth

import "testing"

func TestRegistrySourceSpecsAreStable(t *testing.T) {
	assertExactStableSet(t, "source specs", sourceSpecStrings(SourceSpecs()), []string{
		"V2-029",
		"V2-033",
		"V2-035",
		"V2-025",
		"V2-024",
	})
}

func TestRegistryAuthorityStatesAreStable(t *testing.T) {
	assertExactStableSet(t, "authority states", authorityStateStrings(AuthorityStates()), []string{
		"source_evidence_uploaded",
		"source_evidence_staged",
		"mapping_suggested",
		"publish_review_pending",
		"publish_approved_not_applied",
		"zapna_published_authority",
		"import_paused",
	})
}

func TestRegistryGuardrailCodesAreStable(t *testing.T) {
	assertExactStableSet(t, "guardrail codes", guardrailCodeStrings(GuardrailCodes()), []string{
		"guardrail.source_file_not_checkout_authority",
		"guardrail.staged_row_not_checkout_authority",
		"guardrail.ai_not_publish_authority",
		"guardrail.approval_required_before_apply",
		"guardrail.published_catalog_required_for_checkout",
		"guardrail.pending_import_invisible_to_customer",
		"guardrail.phase2_pos_not_phase1_blocker",
		"guardrail.domain_guard_cannot_weaken_security",
	})
}

func assertExactStableSet(t *testing.T, label string, got []string, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s count = %d, want %d: %#v", label, len(got), len(want), got)
	}
	seen := map[string]struct{}{}
	for index, value := range got {
		if value == "" {
			t.Fatalf("%s[%d] is empty", label, index)
		}
		if value != want[index] {
			t.Fatalf("%s[%d] = %q, want %q", label, index, value, want[index])
		}
		if _, exists := seen[value]; exists {
			t.Fatalf("%s contains duplicate value %q", label, value)
		}
		seen[value] = struct{}{}
	}
}

func sourceSpecStrings(values []SourceSpec) []string {
	out := make([]string, len(values))
	for index, value := range values {
		out[index] = string(value)
	}
	return out
}

func authorityStateStrings(values []AuthorityState) []string {
	out := make([]string, len(values))
	for index, value := range values {
		out[index] = string(value)
	}
	return out
}

func guardrailCodeStrings(values []GuardrailCode) []string {
	out := make([]string, len(values))
	for index, value := range values {
		out[index] = string(value)
	}
	return out
}
