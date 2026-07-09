package sourcetruth

import (
	"strings"
	"testing"
)

const (
	testCheckStoreID  = "11111111-1111-4111-8111-111111111111"
	testCheckOutletID = "22222222-2222-4222-8222-222222222222"
)

func TestCheckBlocksNonPublishedCheckoutAuthority(t *testing.T) {
	tests := []struct {
		name          string
		state         AuthorityState
		wantGuardrail GuardrailCode
	}{
		{name: "uploaded file", state: AuthorityStateSourceEvidenceUploaded, wantGuardrail: GuardrailSourceFileNotCheckoutAuthority},
		{name: "staged row", state: AuthorityStateSourceEvidenceStaged, wantGuardrail: GuardrailStagedRowNotCheckoutAuthority},
		{name: "mapping suggestion", state: AuthorityStateMappingSuggested, wantGuardrail: GuardrailAINotPublishAuthority},
		{name: "review pending", state: AuthorityStatePublishReviewPending, wantGuardrail: GuardrailPendingImportInvisibleToCustomer},
		{name: "approved not applied", state: AuthorityStatePublishApprovedNotApply, wantGuardrail: GuardrailPendingImportInvisibleToCustomer},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     SourceSpecV2029,
				CurrentState:   tt.state,
				ProposedAction: ProposedActionCheckoutAuthority,
				SafeRef:        "upload:stock-sheet-001",
			})
			if err != nil {
				t.Fatalf("EvaluateCheck returned error: %v", err)
			}
			if result.Result != CheckResultBlocked || result.GuardrailCode != tt.wantGuardrail {
				t.Fatalf("result = %#v, want blocked %s", result, tt.wantGuardrail)
			}
		})
	}
}

func TestCheckRequiresUUIDStoreAndOutletScope(t *testing.T) {
	for _, request := range []CheckRequest{
		{
			StoreID:        "store_001",
			OutletID:       "22222222-2222-4222-8222-222222222222",
			SourceSpec:     SourceSpecV2024,
			CurrentState:   AuthorityStateZapnaPublishedAuthority,
			ProposedAction: ProposedActionCheckoutAuthority,
			SafeRef:        "listing:listing-001",
		},
		{
			StoreID:        "11111111-1111-4111-8111-111111111111",
			OutletID:       "outlet_001",
			SourceSpec:     SourceSpecV2024,
			CurrentState:   AuthorityStateZapnaPublishedAuthority,
			ProposedAction: ProposedActionCheckoutAuthority,
			SafeRef:        "listing:listing-001",
		},
	} {
		if _, err := EvaluateCheck(request); err == nil {
			t.Fatalf("EvaluateCheck accepted non-UUID scope: %#v", request)
		}
	}
}

func TestCheckPassesCheckoutOnlyForPublishedV2024Authority(t *testing.T) {
	result, err := EvaluateCheck(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2024,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "listing:listing-001",
	})
	if err != nil {
		t.Fatalf("EvaluateCheck returned error: %v", err)
	}
	if result.Result != CheckResultPassed || result.GuardrailCode != GuardrailPublishedCatalogRequiredCheckout {
		t.Fatalf("result = %#v, want passed published catalog guardrail", result)
	}
	if result.EvidenceRef != "" {
		t.Fatalf("evidence_ref = %q, want empty before event persistence", result.EvidenceRef)
	}

	result, err = EvaluateCheck(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2033,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "parse_run:parse-001",
	})
	if err != nil {
		t.Fatalf("EvaluateCheck returned error: %v", err)
	}
	if result.Result != CheckResultBlocked {
		t.Fatalf("published non-V2-024 checkout result = %#v, want blocked", result)
	}
}

func TestCheckRequiresApprovalBeforePublishApply(t *testing.T) {
	for _, sourceSpec := range []SourceSpec{SourceSpecV2029, SourceSpecV2033, SourceSpecV2035} {
		t.Run(string(sourceSpec), func(t *testing.T) {
			result, err := EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     sourceSpec,
				CurrentState:   AuthorityStatePublishReviewPending,
				ProposedAction: ProposedActionPublishApply,
				SafeRef:        "import_run:import-001",
			})
			if err != nil {
				t.Fatalf("EvaluateCheck returned error: %v", err)
			}
			if result.Result != CheckResultBlocked {
				t.Fatalf("publish/apply without approval = %#v, want blocked", result)
			}

			result, err = EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     sourceSpec,
				CurrentState:   AuthorityStatePublishApprovedNotApply,
				ProposedAction: ProposedActionPublishApply,
				SafeRef:        "import_run:import-001",
				RequestContext: map[string]string{"approval_ref": "approval:approval-001"},
			})
			if err != nil {
				t.Fatalf("EvaluateCheck with approval returned error: %v", err)
			}
			if result.Result != CheckResultPassed || result.GuardrailCode != GuardrailApprovalRequiredBeforeApply {
				t.Fatalf("publish/apply with approval = %#v, want passed approval guardrail", result)
			}
		})
	}
}

func TestCheckWarnsForDeferredPhase2POSWritebackFailure(t *testing.T) {
	result, err := EvaluateCheck(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2024,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionPhase2POSWritebackFailure,
		SafeRef:        "order:order-001",
	})
	if err != nil {
		t.Fatalf("EvaluateCheck returned error: %v", err)
	}
	if result.Result != CheckResultWarned || result.GuardrailCode != GuardrailPhase2POSNotPhase1Blocker {
		t.Fatalf("result = %#v, want warning for deferred POS writeback", result)
	}
}

func TestCheckBlocksFeatureFlagSecurityWeakening(t *testing.T) {
	for _, context := range []map[string]string{
		{"effect": "auth_bypass"},
		{"effect": "disable_auth"},
		{"effect": "rls_bypass"},
		{"effect": "disable_rls"},
		{"effect": "audit_bypass"},
		{"effect": "disable_audit"},
		{"effect": "idempotency_bypass"},
		{"effect": "disable_idempotency"},
		{"effect": "tenant_outlet_bypass"},
		{"effect": "skip_scan_clean"},
		{"effect": "skip_validation"},
		{"effect": "skip_approval"},
		{"effect": "live_pos_authority"},
		{"effect": "live-pos-authority"},
		{"effect": "ai_publish_authority"},
		{"effect": "pos_writeback"},
		{"effect": "pos.writeback"},
		{"effect": "direct_erp_access"},
		{"effect": "direct-erp-access"},
	} {
		result, err := EvaluateCheck(CheckRequest{
			StoreID:        testCheckStoreID,
			OutletID:       testCheckOutletID,
			SourceSpec:     SourceSpecV2035,
			CurrentState:   AuthorityStateMappingSuggested,
			ProposedAction: ProposedActionFeatureFlagUpdate,
			SafeRef:        "flag:source_truth.guardrail_checks.enabled",
			RequestContext: context,
		})
		if err != nil {
			t.Fatalf("EvaluateCheck returned error: %v", err)
		}
		if result.Result != CheckResultBlocked || result.GuardrailCode != GuardrailDomainGuardCannotWeakenSecurity {
			t.Fatalf("context %#v result = %#v, want blocked domain guard", context, result)
		}
	}
}

func TestCheckAllowsCanonicalFeatureFlagPolicyMarkerSafeRefs(t *testing.T) {
	for _, safeRef := range []string{
		"flag:source_truth.pos_writeback",
		"flag:source_truth.live-pos-authority",
	} {
		t.Run(safeRef, func(t *testing.T) {
			result, err := EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     SourceSpecV2035,
				CurrentState:   AuthorityStateMappingSuggested,
				ProposedAction: ProposedActionFeatureFlagUpdate,
				SafeRef:        safeRef,
				RequestContext: map[string]string{"effect": "pos_writeback"},
			})
			if err != nil {
				t.Fatalf("EvaluateCheck rejected canonical flag safe_ref %q: %v", safeRef, err)
			}
			if result.Result != CheckResultBlocked || result.SafeRef != safeRef {
				t.Fatalf("result = %#v, want blocked response preserving canonical flag safe_ref %q", result, safeRef)
			}
		})
	}
}

func TestCheckRejectsSensitiveSafeRefs(t *testing.T) {
	for _, tt := range []struct {
		name    string
		request CheckRequest
	}{
		{name: "phone-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:9876543210"}},
		{name: "embedded phone-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:checkout-9876543210"}},
		{name: "decorated phone-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:customer-98765-43210"}},
		{name: "payment-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:pay_abcd1234"}},
		{name: "embedded payment-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:checkout-pay_abcd1234"}},
		{name: "concatenated payment-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:checkoutpay_abcd1234"}},
		{name: "provider-like order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:msg91_abcdef"}},
		{name: "embedded provider-like listing ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:stock-msg91_abcdef"}},
		{name: "concatenated provider-like listing ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:stockmsg91abcdef"}},
		{name: "customer-labeled order ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "order:customer-abc123"}},
		{name: "concatenated pi listing ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:reviewpiabc"}},
		{name: "pos payload listing ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:pos_payload_export_123"}},
		{name: "raw row listing ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:raw_row_001"}},
		{name: "prompt import ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "import_run:prompt_001"}},
		{name: "payment-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:pay_abcdef12"}}},
		{name: "embedded payment-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:review-pay_abcdef12"}}},
		{name: "concatenated payment-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:reviewpay_abcdef12"}}},
		{name: "provider-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:twilio_abcdef"}}},
		{name: "embedded provider-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:review-twilio_abcdef"}}},
		{name: "concatenated provider-like approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:reviewtwilioabcdef"}}},
		{name: "concatenated pi approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:reviewpiabc"}}},
		{name: "pos payload approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:pos_payload_export_123"}}},
		{name: "non-policy raw flag ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2035, CurrentState: AuthorityStateMappingSuggested, ProposedAction: ProposedActionFeatureFlagUpdate, SafeRef: "flag:source_truth.pos_payload_export_123", RequestContext: map[string]string{"effect": "preserve_guardrails"}}},
		{name: "filename-shaped upload ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStateSourceEvidenceUploaded, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "upload:raw.csv"}},
		{name: "object-key-shaped import ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:bucket.export.2026-07-08", RequestContext: map[string]string{"approval_ref": "approval:approval-001"}}},
		{name: "filename-shaped approval ref", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2029, CurrentState: AuthorityStatePublishApprovedNotApply, ProposedAction: ProposedActionPublishApply, SafeRef: "import_run:import-001", RequestContext: map[string]string{"approval_ref": "approval:scan_clean_report.json"}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := EvaluateCheck(tt.request); err == nil {
				t.Fatalf("EvaluateCheck should reject sensitive ref request %#v", tt.request)
			}
		})
	}
}

func TestCheckRejectsUnsafeRequestContext(t *testing.T) {
	for _, tt := range []struct {
		name    string
		context map[string]string
	}{
		{name: "unknown key", context: map[string]string{"raw_prompt": "mapping prompt"}},
		{name: "raw prompt", context: map[string]string{"reason_code": "map customer@example.com stock row"}},
		{name: "provider payload", context: map[string]string{"reason_code": `{"provider":"pos","row":"raw"}`}},
		{name: "signed url", context: map[string]string{"reason_code": "https://objects.example/raw.csv?sig=secret"}},
		{name: "object key", context: map[string]string{"reason_code": "s3://bucket/raw.csv"}},
		{name: "phone", context: map[string]string{"reason_code": "+919876543210"}},
		{name: "phone-like compact token", context: map[string]string{"reason_code": "9876543210"}},
		{name: "embedded phone-like token", context: map[string]string{"reason_code": "listing-9876543210"}},
		{name: "decorated phone-like token", context: map[string]string{"reason_code": "customer-98765-43210"}},
		{name: "payment-like compact token", context: map[string]string{"reason_code": "pay_abc"}},
		{name: "embedded payment-like token", context: map[string]string{"reason_code": "review-pay_abc"}},
		{name: "concatenated payment-like token", context: map[string]string{"reason_code": "reviewpay_abc"}},
		{name: "provider-like compact token", context: map[string]string{"reason_code": "provider_foo"}},
		{name: "msg91-like compact token", context: map[string]string{"reason_code": "msg91_abc"}},
		{name: "embedded msg91-like token", context: map[string]string{"reason_code": "stock-msg91_abc"}},
		{name: "concatenated provider-like token", context: map[string]string{"reason_code": "stockproviderfoo"}},
		{name: "customer-like token", context: map[string]string{"reason_code": "customer_abc"}},
		{name: "concatenated pi token", context: map[string]string{"reason_code": "reviewpiabc"}},
		{name: "pos payload token", context: map[string]string{"reason_code": "pos_payload_export_123"}},
		{name: "raw row token", context: map[string]string{"reason_code": "raw_row_001"}},
		{name: "prompt token", context: map[string]string{"reason_code": "prompt_001"}},
		{name: "email", context: map[string]string{"reason_code": "customer@example.com"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     SourceSpecV2024,
				CurrentState:   AuthorityStateZapnaPublishedAuthority,
				ProposedAction: ProposedActionCheckoutAuthority,
				SafeRef:        "listing:listing-001",
				RequestContext: tt.context,
			})
			if err == nil {
				t.Fatalf("EvaluateCheck should reject unsafe context %#v", tt.context)
			}
		})
	}
}

func TestCheckRejectsNonCanonicalFeatureFlagRefs(t *testing.T) {
	for _, tt := range []struct {
		name    string
		safeRef string
		context map[string]string
	}{
		{name: "legacy safe ref", safeRef: "flag:byo_erp.guardrail_checks.enabled", context: map[string]string{"effect": "preserve_guardrails"}},
		{name: "arbitrary safe ref", safeRef: "flag:checkout.guardrail_checks.enabled", context: map[string]string{"effect": "preserve_guardrails"}},
		{name: "legacy context flag key", safeRef: "flag:source_truth.guardrail_checks.enabled", context: map[string]string{"flag_key": "byo_erp.guardrail_checks.enabled", "effect": "preserve_guardrails"}},
		{name: "empty canonical safe ref suffix", safeRef: "flag:source_truth.", context: map[string]string{"effect": "preserve_guardrails"}},
		{name: "doubled canonical safe ref separator", safeRef: "flag:source_truth..enabled", context: map[string]string{"effect": "preserve_guardrails"}},
		{name: "flag key with unsafe suffix separator", safeRef: "flag:source_truth.guardrail_checks.enabled", context: map[string]string{"flag_key": "source_truth.guardrail_checks.enabled:extra", "effect": "preserve_guardrails"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := EvaluateCheck(CheckRequest{
				StoreID:        testCheckStoreID,
				OutletID:       testCheckOutletID,
				SourceSpec:     SourceSpecV2035,
				CurrentState:   AuthorityStateMappingSuggested,
				ProposedAction: ProposedActionFeatureFlagUpdate,
				SafeRef:        tt.safeRef,
				RequestContext: tt.context,
			})
			if err == nil {
				t.Fatalf("EvaluateCheck should reject non-canonical flag request safe_ref=%q context=%#v", tt.safeRef, tt.context)
			}
		})
	}
}

func TestCheckRejectsMissingRequiredFieldsAndUnsafeRefs(t *testing.T) {
	tests := []struct {
		name    string
		request CheckRequest
	}{
		{name: "missing store", request: CheckRequest{OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:listing-001"}},
		{name: "missing outlet", request: CheckRequest{StoreID: testCheckStoreID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:listing-001"}},
		{name: "missing spec", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "listing:listing-001"}},
		{name: "unsafe url", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "https://objects.example/signed"}},
		{name: "unsafe object key", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "s3://bucket/raw.csv"}},
		{name: "unsafe phone", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "+919876543210"}},
		{name: "unsafe email", request: CheckRequest{StoreID: testCheckStoreID, OutletID: testCheckOutletID, SourceSpec: SourceSpecV2024, CurrentState: AuthorityStateZapnaPublishedAuthority, ProposedAction: ProposedActionCheckoutAuthority, SafeRef: "customer@example.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := EvaluateCheck(tt.request); err == nil {
				t.Fatalf("EvaluateCheck should reject %#v", tt.request)
			}
		})
	}
}

func TestCheckResponseIsPrivacySafe(t *testing.T) {
	result, err := EvaluateCheck(CheckRequest{
		StoreID:        testCheckStoreID,
		OutletID:       testCheckOutletID,
		SourceSpec:     SourceSpecV2024,
		CurrentState:   AuthorityStateZapnaPublishedAuthority,
		ProposedAction: ProposedActionCheckoutAuthority,
		SafeRef:        "listing:listing-001",
		RequestContext: map[string]string{
			"reason_code": "published_catalog_check",
		},
	})
	if err != nil {
		t.Fatalf("EvaluateCheck returned error: %v", err)
	}
	for _, value := range []string{string(result.GuardrailCode), string(result.Result), result.SafeRef, result.Message, result.EvidenceRef} {
		for _, forbidden := range []string{"customer@example.com", "raw_prompt", "https://", "s3://", "+919"} {
			if strings.Contains(value, forbidden) {
				t.Fatalf("response value %q leaked forbidden fragment %q", value, forbidden)
			}
		}
	}
}
