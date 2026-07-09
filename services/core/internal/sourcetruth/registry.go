package sourcetruth

type SourceSpec string

const (
	SourceSpecV2029 SourceSpec = "V2-029"
	SourceSpecV2033 SourceSpec = "V2-033"
	SourceSpecV2035 SourceSpec = "V2-035"
	SourceSpecV2025 SourceSpec = "V2-025"
	SourceSpecV2024 SourceSpec = "V2-024"
)

type AuthorityState string

const (
	AuthorityStateSourceEvidenceUploaded  AuthorityState = "source_evidence_uploaded"
	AuthorityStateSourceEvidenceStaged    AuthorityState = "source_evidence_staged"
	AuthorityStateMappingSuggested        AuthorityState = "mapping_suggested"
	AuthorityStatePublishReviewPending    AuthorityState = "publish_review_pending"
	AuthorityStatePublishApprovedNotApply AuthorityState = "publish_approved_not_applied"
	AuthorityStateZapnaPublishedAuthority AuthorityState = "zapna_published_authority"
	AuthorityStateImportPaused            AuthorityState = "import_paused"
)

type GuardrailCode string

const (
	GuardrailSourceFileNotCheckoutAuthority   GuardrailCode = "guardrail.source_file_not_checkout_authority"
	GuardrailStagedRowNotCheckoutAuthority    GuardrailCode = "guardrail.staged_row_not_checkout_authority"
	GuardrailAINotPublishAuthority            GuardrailCode = "guardrail.ai_not_publish_authority"
	GuardrailApprovalRequiredBeforeApply      GuardrailCode = "guardrail.approval_required_before_apply"
	GuardrailPublishedCatalogRequiredCheckout GuardrailCode = "guardrail.published_catalog_required_for_checkout"
	GuardrailPendingImportInvisibleToCustomer GuardrailCode = "guardrail.pending_import_invisible_to_customer"
	GuardrailPhase2POSNotPhase1Blocker        GuardrailCode = "guardrail.phase2_pos_not_phase1_blocker"
	GuardrailDomainGuardCannotWeakenSecurity  GuardrailCode = "guardrail.domain_guard_cannot_weaken_security"
)

func SourceSpecs() []SourceSpec {
	return []SourceSpec{
		SourceSpecV2029,
		SourceSpecV2033,
		SourceSpecV2035,
		SourceSpecV2025,
		SourceSpecV2024,
	}
}

func AuthorityStates() []AuthorityState {
	return []AuthorityState{
		AuthorityStateSourceEvidenceUploaded,
		AuthorityStateSourceEvidenceStaged,
		AuthorityStateMappingSuggested,
		AuthorityStatePublishReviewPending,
		AuthorityStatePublishApprovedNotApply,
		AuthorityStateZapnaPublishedAuthority,
		AuthorityStateImportPaused,
	}
}

func GuardrailCodes() []GuardrailCode {
	return []GuardrailCode{
		GuardrailSourceFileNotCheckoutAuthority,
		GuardrailStagedRowNotCheckoutAuthority,
		GuardrailAINotPublishAuthority,
		GuardrailApprovalRequiredBeforeApply,
		GuardrailPublishedCatalogRequiredCheckout,
		GuardrailPendingImportInvisibleToCustomer,
		GuardrailPhase2POSNotPhase1Blocker,
		GuardrailDomainGuardCannotWeakenSecurity,
	}
}
