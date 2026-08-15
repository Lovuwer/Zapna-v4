package api

// ValidationDiagnostic is the only validation detail that may be added to a
// public problem response. Both values are closed over allowlists below; raw
// rejected values and error strings are never returned.
type ValidationDiagnostic struct {
	Field      string
	ReasonCode string
}

var safeValidationDiagnosticFields = map[string]struct{}{
	"accepted_rows": {}, "address_id": {}, "address_version": {}, "after_source_row_number": {},
	"app_version": {}, "apply": {}, "apply_ledger_id": {}, "approval_end": {},
	"approval_evidence_hash": {}, "approved_candidate": {}, "approved_rows_hash": {},
	"barcode": {}, "body": {}, "brand": {}, "candidate_field": {}, "canonical_field": {},
	"capacity": {}, "catalog_kind": {}, "category_hint": {}, "challenge_nonce": {},
	"client_surface": {}, "create": {}, "decision": {}, "decision_version": {},
	"delivery_radius_meters": {}, "device_binding_proof": {}, "duplicate_candidates": {},
	"effective_from": {}, "effective_to": {}, "expected_row_version": {},
	"expected_run_version": {}, "expected_version": {}, "idempotency_key": {},
	"identity_binding": {}, "identity_selection": {}, "image_readiness": {},
	"image_readiness_hash": {}, "image_upload_id": {}, "import_run_id": {},
	"import_run_version": {}, "issue_code": {}, "item_code": {}, "limit": {},
	"local_start_minute": {}, "mapping_profile": {}, "mapping_profile_version": {},
	"mode": {}, "mrp_paise": {}, "observation": {}, "observation_provenance_hash": {},
	"otp_code": {}, "outlet_id": {}, "pack_size": {}, "parse_run_version": {},
	"phone_e164": {}, "preview_hash": {}, "preview_scope": {}, "primary_image_state": {},
	"product_name": {}, "proof_flow_ref": {}, "quote_id": {}, "quote_version": {},
	"reject_unlisted": {}, "repair": {}, "request": {}, "review_batch": {},
	"row_sha256": {}, "rows": {}, "runtime_version": {}, "scope": {},
	"selections.binding_row_id": {}, "selling_price_paise": {}, "source_observation": {},
	"source_row_number": {}, "source_sheet_name": {}, "staged_row_id": {},
	"stock_mutation_mode": {}, "stock_quantity": {}, "stock_source_fact": {},
	"store_id": {}, "tax_hint": {}, "tenant_id": {}, "totp_code": {},
	"unit_of_measure": {}, "upload_id": {},
}

var safeValidationDiagnosticReasons = map[string]struct{}{
	"accept_uses_preview_candidate": {}, "accepted_stock_requires_provenance": {},
	"approved_stock_requires_provenance": {}, "attester_actor_mismatch": {},
	"binding_row_mismatch": {}, "catalog_only_contains_stock": {},
	"classification_invalid": {}, "committed_receipt_required": {},
	"conflicting_staged_hash": {}, "coordinates_required": {}, "could_not_be_read": {},
	"duplicate_staged_row": {}, "empty_preview": {}, "evidence_and_idempotency_required": {},
	"excluded_decision_cannot_publish": {}, "expected_preview_required": {},
	"expected_versions_required": {}, "field_too_large": {}, "full_candidate_required": {},
	"identity_agreement_required": {}, "idempotency_and_safe_reason_required": {},
	"invalid": {}, "invalid_active_marker": {}, "invalid_binding": {},
	"invalid_catalog_kind": {}, "invalid_compatibility_window": {},
	"invalid_expected_version_or_decision": {}, "invalid_json": {},
	"invalid_parse_version_or_stock_mode": {}, "invalid_primary_image_state": {},
	"invalid_provenance": {}, "invalid_quantity": {}, "invalid_sha256": {},
	"invalid_uuid": {}, "invalid_v2_024_paise": {}, "invalid_v2_033_sheet_name": {},
	"issue_coordinate_mismatch": {}, "must_be_positive": {}, "must_be_true": {},
	"out_of_range": {}, "outside_database_range": {}, "outside_stable_page_range": {},
	"ready_image_evidence_required": {}, "ready_state_required": {},
	"recovery_fact_digest_mismatch": {}, "request_and_actor_required": {}, "required": {},
	"row_count_outside_limit": {}, "row_must_be_one_based": {}, "scope_mismatch": {},
	"self_reference": {}, "stale": {}, "too_many_rows": {},
	"unexpected_committed_facts": {}, "unknown_decision": {}, "unknown_field": {},
	"unknown_issue": {}, "unknown_mode": {}, "unknown_staged_coordinate": {},
	"unsupported": {}, "versions_required": {}, "whole_pack_quantity_required": {},
	"zero_version": {},
}

var legacyValidationReasonCodes = map[string]string{
	"contains invalid template facts": "invalid",
	"could not be read":               "could_not_be_read",
	"is required":                     "required",
	"must be a canonical UUID":        "invalid_uuid",
	"must be between 1 and 100":       "out_of_range",
	"must be delivery or pickup":      "unsupported",
	"must be positive":                "must_be_positive",
	"must be YYYY-MM-DD":              "invalid",
	"must match the template schema":  "invalid",
}

// SafeValidationMeta returns a closed, privacy-safe diagnostic. Unknown inputs
// deliberately collapse to a generic request/invalid pair.
func SafeValidationMeta(diagnostic ValidationDiagnostic) map[string]any {
	if meta, ok := AllowlistedValidationMeta(diagnostic); ok {
		return meta
	}
	return map[string]any{
		"field":       "request",
		"reason_code": "invalid",
	}
}

// AllowlistedValidationMeta returns no metadata unless both diagnostic parts
// are explicitly public-safe.
func AllowlistedValidationMeta(diagnostic ValidationDiagnostic) (map[string]any, bool) {
	if _, ok := safeValidationDiagnosticFields[diagnostic.Field]; !ok {
		return nil, false
	}
	if _, ok := safeValidationDiagnosticReasons[diagnostic.ReasonCode]; !ok {
		return nil, false
	}
	return map[string]any{
		"field":       diagnostic.Field,
		"reason_code": diagnostic.ReasonCode,
	}, true
}

// SafeValidationMetaFromMap lets legacy route writers adopt the same closed
// mapper without forwarding any unrelated metadata.
func SafeValidationMetaFromMap(meta map[string]any) map[string]any {
	var diagnostic ValidationDiagnostic
	if value, ok := meta["field"].(string); ok {
		diagnostic.Field = value
	}
	if value, ok := meta["reason_code"].(string); ok {
		diagnostic.ReasonCode = value
	}
	return SafeValidationMeta(diagnostic)
}

// SafeLegacyValidationMeta converts the small set of fixed, repository-owned
// field messages used by older handlers into stable reason codes. Anything
// else collapses to "invalid".
func SafeLegacyValidationMeta(field, reason string) map[string]any {
	return SafeValidationMeta(ValidationDiagnostic{
		Field:      field,
		ReasonCode: legacyValidationReasonCodes[reason],
	})
}

// NewValidationProblem preserves the stable public problem code while adding
// only the allowlisted diagnostic metadata consumed by the golden runner.
func NewValidationProblem(requestID string, diagnostic ValidationDiagnostic) Problem {
	return NewProblem("request.validation_failed", requestID, nil, SafeValidationMeta(diagnostic))
}
