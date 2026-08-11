package api

import (
	"fmt"

	"github.com/zapna/core/internal/uploadcontract"
)

const ProblemContentType = "application/problem+json"

type ProblemField struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

type Problem struct {
	Type      string         `json:"type"`
	Title     string         `json:"title"`
	Status    int            `json:"status"`
	Code      string         `json:"code"`
	Detail    string         `json:"detail"`
	RequestID string         `json:"request_id"`
	Retryable bool           `json:"retryable"`
	Fields    []ProblemField `json:"fields"`
	Meta      map[string]any `json:"meta"`
}

func (p Problem) ContentType(string) string {
	return ProblemContentType
}

type ProblemCodeSpec struct {
	Code      string
	Title     string
	Status    int
	Retryable bool
	Detail    string
}

func BaseProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "request.invalid_json", Title: "Invalid JSON", Status: 400, Detail: "The request body is not valid JSON."},
		{Code: "request.body_too_large", Title: "Request body too large", Status: 413, Detail: "The request body exceeds the maximum allowed size."},
		{Code: "request.validation_failed", Title: "Validation failed", Status: 400, Detail: "The request did not pass validation."},
		{Code: "request.precondition_required", Title: "Precondition required", Status: 428, Detail: "A required version precondition is missing."},
		{Code: "tenant.required", Title: "Tenant required", Status: 400, Detail: "A tenant context is required."},
		{Code: "tenant.context_ambiguous", Title: "Tenant context ambiguous", Status: 403, Detail: "The tenant context is ambiguous."},
		{Code: "tenant.scope_mismatch", Title: "Not found", Status: 404, Detail: "The requested object was not found."},
		{Code: "permission.denied", Title: "Permission denied", Status: 403, Detail: "The actor cannot perform this action."},
		{Code: "object.not_found", Title: "Not found", Status: 404, Detail: "The requested object was not found."},
		{Code: "object.version_conflict", Title: "Version conflict", Status: 409, Retryable: true, Detail: "The object version no longer matches."},
		{Code: "api.expected_version_conflict", Title: "Version conflict", Status: 409, Retryable: true, Detail: "The expected_version no longer matches."},
		{Code: "state.invalid_transition", Title: "Invalid transition", Status: 409, Detail: "The requested state transition is invalid."},
		{Code: "idempotency.key_missing", Title: "Idempotency key missing", Status: 400, Detail: "An idempotency key is required."},
		{Code: "idempotency.key_invalid", Title: "Invalid idempotency key", Status: 400, Detail: "The idempotency key must be 8 to 128 printable ASCII characters and must not contain sensitive data."},
		{Code: "idempotency.in_progress", Title: "Idempotency in progress", Status: 409, Retryable: true, Detail: "The same request is still in progress."},
		{Code: "idempotency.key_reuse", Title: "Idempotency key reuse", Status: 409, Detail: "The idempotency key was reused for a different request."},
		{Code: "rate.limit_exceeded", Title: "Rate limit exceeded", Status: 429, Retryable: true, Detail: "The request exceeded its rate limit."},
		{Code: "webhook.signature_invalid", Title: "Invalid webhook signature", Status: 401, Detail: "The webhook signature is invalid."},
		{Code: "webhook.tenant_unresolved", Title: "Webhook tenant unresolved", Status: 202, Retryable: true, Detail: "The webhook was verified but the tenant could not be resolved yet."},
		{Code: "provider.unavailable", Title: "Provider unavailable", Status: 503, Retryable: true, Detail: "A required provider is unavailable."},
		{Code: "system.dependency_unready", Title: "Dependency unready", Status: 503, Retryable: true, Detail: "A required dependency is not ready."},
		{Code: "system.internal", Title: "Internal error", Status: 500, Detail: "An internal system error occurred."},
		{Code: "api.invalid_version_policy_request", Title: "Invalid version policy request", Status: 400, Detail: "The version policy request is invalid."},
		{Code: "api.invalid_blocked_client_support_request", Title: "Invalid blocked-client support request", Status: 400, Detail: "The blocked-client support request is invalid."},
		{Code: "api.invalid_eas_rollout_decision", Title: "Invalid EAS rollout decision", Status: 400, Detail: "The EAS rollout decision request is invalid."},
		{Code: "api.eas_rollout_active_conflict", Title: "EAS rollout conflict", Status: 409, Detail: "Another non-terminal EAS rollout already exists for this app, platform, channel, and runtime."},
		{Code: "api.eas_rollout_missing_evidence", Title: "EAS rollout evidence missing", Status: 422, Detail: "Required EAS rollout decision evidence is missing."},
		{Code: "api.mobile_policy_active_conflict", Title: "Mobile policy conflict", Status: 409, Detail: "An active mobile policy already exists for this app, platform, and environment."},
		{Code: "audit.write_unavailable", Title: "Audit unavailable", Status: 503, Retryable: true, Detail: "The immutable audit write could not be persisted."},
		{Code: "source_truth.diagnostics.disabled", Title: "Source truth diagnostics disabled", Status: 404, Detail: "Source-truth support diagnostics are not enabled for this environment or request context."},
		{Code: "mobile.force_upgrade_required", Title: "Update required", Status: 426, Detail: "This app version is no longer supported."},
		{Code: "mobile.runtime_blocked", Title: "Update required", Status: 426, Detail: "This runtime needs a native app build update."},
		{Code: "mobile.unsupported_api_client", Title: "Update required", Status: 426, Detail: "This bundled API client version is no longer supported."},
		{Code: "mobile.kill_switch_blocked", Title: "Service temporarily unavailable", Status: 503, Detail: "This app surface is temporarily unavailable."},
		{Code: "web.build_stale", Title: "Web build stale", Status: 409, Detail: "Refresh the web app before retrying this action."},
	}
}

func legacyV2004AuthProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "auth.missing", Title: "Authentication required", Status: 401, Detail: "Required authentication credentials are missing."},
		{Code: "auth.invalid_token", Title: "Invalid token", Status: 401, Detail: "The authentication token is invalid."},
		{Code: "auth.token_expired", Title: "Token expired", Status: 401, Detail: "The authentication token has expired."},
	}
}

func V2026AuthProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "auth.rate_limited", Title: "Rate limited", Status: 429, Retryable: true, Detail: "Request exceeded one or more configured authentication rate limits."},
		{Code: "auth.provider_unavailable_fail_closed", Title: "Provider unavailable", Status: 503, Retryable: true, Detail: "A required proof or risk provider is unavailable."},
		{Code: "auth.device_risk_locked", Title: "Device risk locked", Status: 403, Detail: "Device or session posture blocks this authentication-sensitive flow."},
		{Code: "auth.invalid_phone_format", Title: "Invalid phone number", Status: 400, Detail: "The phone number cannot be normalized to a supported E.164 form."},
		{Code: "auth.unsupported_client_version", Title: "Unsupported client version", Status: 426, Detail: "The client version is below the supported authentication minimum."},
		{Code: "auth.otp_invalid", Title: "Invalid OTP", Status: 400, Detail: "The proof code is invalid or suppressed."},
		{Code: "auth.otp_expired", Title: "OTP expired", Status: 400, Detail: "The proof flow expired."},
		{Code: "auth.otp_max_attempts", Title: "OTP attempts exhausted", Status: 429, Detail: "The proof flow exhausted allowed attempts."},
		{Code: "auth.otp_risk_denied", Title: "OTP risk denied", Status: 403, Detail: "Phone, device, or session risk denied proof completion."},
		{Code: "auth.device_binding_failed", Title: "Device binding failed", Status: 403, Detail: "Device binding proof failed or mismatched."},
		{Code: "auth.audit_unavailable", Title: "Audit unavailable", Status: 503, Retryable: true, Detail: "A required authentication audit event could not be persisted."},
		{Code: "idempotency.key_reuse", Title: "Idempotency key reuse", Status: 409, Detail: "The idempotency key was reused for a different request."},
		{Code: "auth.identity_session_invalid", Title: "Identity session invalid", Status: 401, Detail: "Identity session evidence is missing, expired, revoked, downgraded, or ambiguous."},
		{Code: "auth.identity_adapter_unavailable", Title: "Identity adapter unavailable", Status: 503, Retryable: true, Detail: "Identity verification is unavailable."},
		{Code: "auth.identity_reauthentication_required", Title: "Reauthentication required", Status: 403, Detail: "The current identity assurance is too old or too weak for this action."},
		{Code: "auth.step_up_required", Title: "Step-up required", Status: 403, Detail: "Additional verification is required."},
		{Code: "auth.step_up_action_not_registered", Title: "Step-up action not registered", Status: 403, Detail: "The protected route is not registered for step-up."},
		{Code: "auth.step_up_action_disabled", Title: "Step-up action disabled", Status: 403, Detail: "The step-up action is disabled or not enforcing."},
		{Code: "auth.capability_denied", Title: "Capability denied", Status: 403, Detail: "The actor lacks the required capability."},
		{Code: "auth.step_up_target_not_owned", Title: "Step-up target not owned", Status: 403, Detail: "The target is not authorized for the actor, tenant, or case."},
		{Code: "auth.step_up_target_mismatch", Title: "Step-up target mismatch", Status: 403, Detail: "The step-up token target does not match the server-loaded target."},
		{Code: "auth.step_up_fresh_proof_required", Title: "Fresh proof required", Status: 403, Detail: "Token issuance requires proof verified after challenge creation."},
		{Code: "auth.step_up_fresh_proof_unavailable", Title: "Fresh proof unavailable", Status: 503, Retryable: true, Detail: "The required fresh proof method cannot be completed safely."},
		{Code: "auth.step_up_nonce_mismatch", Title: "Step-up nonce mismatch", Status: 403, Detail: "The challenge or token nonce does not match."},
		{Code: "auth.step_up_proof_invalid", Title: "Step-up proof invalid", Status: 400, Detail: "The step-up proof failed."},
		{Code: "auth.step_up_token_consumed", Title: "Step-up token consumed", Status: 403, Detail: "The step-up token was already consumed or revoked."},
		{Code: "auth.step_up_token_expired", Title: "Step-up token expired", Status: 403, Detail: "The step-up token expired."},
		{Code: "auth.step_up_unavailable", Title: "Step-up unavailable", Status: 503, Retryable: true, Detail: "A required step-up dependency is unavailable."},
		{Code: "auth.sim_swap_risk", Title: "SIM-swap risk", Status: 403, Detail: "Recent SIM-swap or port-out risk requires alternate handling."},
		{Code: "auth.recycled_number_risk", Title: "Recycled-number risk", Status: 403, Detail: "Recycled-number risk requires support recovery."},
		{Code: "auth.case_required", Title: "Case required", Status: 403, Detail: "A valid support or admin case context is required."},
		{Code: "auth.two_person_required", Title: "Two-person approval required", Status: 403, Detail: "This action requires an independent second approver."},
		{Code: "auth.two_person_same_actor_denied", Title: "Same actor denied", Status: 403, Detail: "Requester and approver must be distinct."},
		{Code: "auth.support_recovery_not_approved", Title: "Support recovery not approved", Status: 403, Detail: "The support recovery case is not approved or has expired."},
	}
}

func ProblemCodeSpecs() []ProblemCodeSpec {
	return mergeProblemSpecGroups(
		BaseProblemCodeSpecs(),
		catalogProblemCodeSpecs(),
		uploadProblemCodeSpecs(),
		importParserProblemCodeSpecs(),
		operatorImportProblemCodeSpecs(),
		ownerOnboardingProblemCodeSpecs(),
		orderRootProblemCodeSpecs(),
		serviceabilityProblemCodeSpecs(),
		V2026AuthProblemCodeSpecs(),
	)
}

func ProblemEnvelopeCodeSpecs() []ProblemCodeSpec {
	return mergeProblemSpecGroups(
		nonV2026AuthProblemSpecs(BaseProblemCodeSpecs()),
		internalAPIProblemCodeSpecs(),
		catalogProblemCodeSpecs(),
		uploadProblemCodeSpecs(),
		importParserProblemCodeSpecs(),
		operatorImportProblemCodeSpecs(),
		ownerOnboardingProblemCodeSpecs(),
		orderRootProblemCodeSpecs(),
		serviceabilityProblemCodeSpecs(),
		V2026AuthProblemCodeSpecs(),
	)
}

func orderRootProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "cart.version_conflict", Title: "Cart changed", Status: 409, Retryable: true, Detail: "The cart version no longer matches."},
		{Code: "cart.catalog_changed", Title: "Product unavailable", Status: 409, Detail: "A selected product is no longer customer-visible or orderable."},
		{Code: "cart.stock_changed", Title: "Stock changed", Status: 409, Detail: "A selected quantity is no longer available."},
		{Code: "order.quote_stale", Title: "Checkout quote changed", Status: 409, Retryable: true, Detail: "The checkout quote is stale and must be refreshed."},
		{Code: "order.insufficient_stock", Title: "Stock changed", Status: 409, Detail: "One or more cart lines no longer have enough stock."},
		{Code: "order.window_unavailable", Title: "Delivery window unavailable", Status: 409, Retryable: true, Detail: "The selected delivery window is no longer available."},
		{Code: "order.cart_changed", Title: "Cart changed", Status: 409, Retryable: true, Detail: "The cart changed after checkout preview."},
		{Code: "order.catalog_changed", Title: "Product changed", Status: 409, Retryable: true, Detail: "A product, price, image, or orderability fact changed after checkout preview."},
		{Code: "order.lifecycle_invalid_transition", Title: "Order state changed", Status: 409, Retryable: true, Detail: "The requested fulfilment action is no longer legal for this order state."},
		{Code: "order.cod_mismatch", Title: "COD amount mismatch", Status: 409, Detail: "The collected cash amount must exactly match the current COD due."},
		{Code: "order.cod_required", Title: "COD collection required", Status: 409, Detail: "Exact COD collection must be recorded before delivery."},
	}
}

func serviceabilityProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "serviceability.policy_unready", Title: "Delivery area unavailable", Status: 503, Retryable: true, Detail: "The pilot outlet delivery area is not configured."},
		{Code: "serviceability.location_provider_unavailable", Title: "Location search unavailable", Status: 503, Retryable: true, Detail: "Google-assisted location search is temporarily unavailable."},
	}
}

func ownerOnboardingProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "onboarding.signup_request_invalid", Title: "Invalid owner signup request", Status: 400, Detail: "The owner signup request is invalid."},
		{Code: "onboarding.invite_unavailable", Title: "Invitation unavailable", Status: 404, Detail: "The invitation is invalid, expired, consumed, revoked, or does not match this owner."},
		{Code: "onboarding.signup_unavailable", Title: "Owner signup unavailable", Status: 503, Retryable: true, Detail: "Owner signup cannot be completed safely right now."},
	}
}

func importParserProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "import_parser.upload_not_ready", Title: "Upload not ready", Status: 409, Retryable: true, Detail: "The stock-sheet upload is not ready for parsing."},
		{Code: "import_parser.unsupported_file_type", Title: "Unsupported file type", Status: 415, Detail: "The stock-sheet file type is not supported."},
		{Code: "import_parser.file_too_large", Title: "File too large", Status: 413, Detail: "The stock-sheet exceeds the parser file-size limit."},
		{Code: "import_parser.too_many_rows", Title: "Too many rows", Status: 422, Detail: "The stock-sheet exceeds the parser row limit."},
		{Code: "import_parser.unsafe_xlsx_features", Title: "Unsafe workbook", Status: 422, Detail: "The workbook contains unsupported or unsafe features."},
		{Code: "import_parser.duplicate_headers", Title: "Duplicate headers", Status: 422, Detail: "The stock-sheet contains duplicate normalized headers."},
		{Code: "import_parser.no_data_rows", Title: "No data rows", Status: 422, Detail: "The stock-sheet contains no data rows."},
		{Code: "import_parser.wrong_store_or_outlet", Title: "Not found", Status: 404, Detail: "The requested upload was not found."},
		{Code: "import_parser.feature_disabled", Title: "Parser temporarily unavailable", Status: 503, Retryable: true, Detail: "New parse work is temporarily unavailable."},
	}
}

func operatorImportProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "mapping.parse_run_not_staged", Title: "Parse run not staged", Status: 409, Detail: "The parse run is not staged for mapping."},
		{Code: "mapping.provider_disabled", Title: "Mapping provider disabled", Status: 503, Retryable: true, Detail: "The mapping provider is not enabled."},
		{Code: "mapping.provider_unavailable", Title: "Mapping provider unavailable", Status: 503, Retryable: true, Detail: "The mapping provider is unavailable."},
		{Code: "mapping.structured_output_invalid", Title: "Invalid mapping output", Status: 422, Detail: "The mapping provider returned an invalid structured result."},
		{Code: "mapping.prompt_injection_detected", Title: "Unsafe mapping input", Status: 422, Detail: "The mapping input was rejected by the safety boundary."},
		{Code: "mapping.target_field_not_allowed", Title: "Mapping target not allowed", Status: 422, Detail: "The mapping target field is not allowed."},
		{Code: "mapping.required_field_missing", Title: "Required mapping field missing", Status: 422, Detail: "A required mapping field is missing."},
		{Code: "mapping.approval_required", Title: "Mapping approval required", Status: 409, Detail: "The mapping profile requires approval before use."},
		{Code: "mapping.feature_disabled", Title: "Mapping temporarily unavailable", Status: 503, Retryable: true, Detail: "Mapping suggestions are temporarily unavailable."},
		{Code: "mapping.stale_version", Title: "Stale mapping version", Status: 409, Retryable: true, Detail: "The mapping version no longer matches."},
		{Code: "catalog_import.parse_run_not_staged", Title: "Parse run not staged", Status: 409, Detail: "The parse run is not staged for catalog import."},
		{Code: "catalog_import.mapping_profile_required", Title: "Mapping profile required", Status: 422, Detail: "A mapping profile is required for this catalog import."},
		{Code: "catalog_import.validation_failed", Title: "Catalog import validation failed", Status: 422, Detail: "The catalog import failed deterministic validation."},
		{Code: "catalog_import.price_above_mrp", Title: "Price above MRP", Status: 422, Detail: "A catalog price exceeds the allowed MRP."},
		{Code: "catalog_import.missing_required_field", Title: "Required catalog field missing", Status: 422, Detail: "A required catalog field is missing."},
		{Code: "catalog_import.duplicate_identity", Title: "Duplicate catalog identity", Status: 409, Detail: "The catalog identity conflicts with another import row."},
		{Code: "catalog_import.unsafe_image", Title: "Unsafe catalog image", Status: 422, Detail: "The catalog image was rejected by the safety boundary."},
		{Code: "catalog_import.preview_stale", Title: "Stale catalog preview", Status: 409, Retryable: true, Detail: "The catalog preview is stale and must be regenerated."},
		{Code: "catalog_import.approval_required", Title: "Catalog import approval required", Status: 409, Detail: "The catalog import requires approval before apply."},
		{Code: "catalog_import.apply_failed", Title: "Catalog import apply failed", Status: 503, Retryable: true, Detail: "The catalog import apply operation failed safely."},
		{Code: "catalog_import.stock_observation_time_required", Title: "Stock observation time required", Status: 422, Detail: "Stock mutation requires an observation time."},
		{Code: "catalog_import.stock_rebase_conflict", Title: "Stock rebase conflict", Status: 409, Retryable: true, Detail: "The stock rebase no longer matches the expected state."},
		{Code: "catalog_import.feature_disabled", Title: "Catalog import temporarily unavailable", Status: 503, Retryable: true, Detail: "Catalog import is temporarily unavailable."},
	}
}

func ProblemEnvelopeCodeValues() []any {
	specs := ProblemEnvelopeCodeSpecs()
	values := make([]any, 0, len(specs))
	for _, spec := range specs {
		values = append(values, spec.Code)
	}
	return values
}

func NewProblem(code string, requestID string, fields []ProblemField, meta map[string]any) Problem {
	spec := problemSpec(code)
	if fields == nil {
		fields = []ProblemField{}
	}
	if meta == nil {
		meta = map[string]any{}
	}
	return Problem{
		Type:      fmt.Sprintf("https://api.zapna.invalid/problems/%s", spec.Code),
		Title:     spec.Title,
		Status:    spec.Status,
		Code:      spec.Code,
		Detail:    spec.Detail,
		RequestID: requestID,
		Retryable: spec.Retryable,
		Fields:    fields,
		Meta:      meta,
	}
}

func problemSpec(code string) ProblemCodeSpec {
	switch code {
	case "api.internal_version_unsupported":
		return ProblemCodeSpec{Code: code, Title: "Internal API version unsupported", Status: 426, Detail: "The internal API version is missing or unsupported."}
	case "api.route_sunset":
		return ProblemCodeSpec{Code: code, Title: "Route sunset", Status: 410, Detail: "The requested API route has been sunset."}
	}
	for _, spec := range legacyV2004AuthProblemCodeSpecs() {
		if spec.Code == code {
			return spec
		}
	}
	for _, spec := range ProblemCodeSpecs() {
		if spec.Code == code {
			return spec
		}
	}
	return ProblemCodeSpec{Code: "system.internal", Title: "Internal error", Status: 500, Detail: "An internal system error occurred."}
}

func internalAPIProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "api.internal_version_unsupported", Title: "Internal API version unsupported", Status: 426, Detail: "The internal API version is missing or unsupported."},
		{Code: "api.route_sunset", Title: "Route sunset", Status: 410, Detail: "The requested API route has been sunset."},
	}
}

func catalogProblemCodeSpecs() []ProblemCodeSpec {
	return []ProblemCodeSpec{
		{Code: "catalog.listing_not_found", Title: "Not found", Status: 404, Detail: "The requested catalog listing was not found."},
		{Code: "catalog.listing_not_published", Title: "Not found", Status: 404, Detail: "The requested catalog listing is not published."},
		{Code: "catalog.price_above_mrp", Title: "Invalid catalog price", Status: 409, Detail: "The catalog selling price cannot exceed MRP."},
		{Code: "catalog.stock_unavailable", Title: "Stock unavailable", Status: 409, Detail: "Requested stock is unavailable."},
		{Code: "catalog.stock_unknown", Title: "Stock unknown", Status: 409, Retryable: true, Detail: "Current stock state is unknown."},
		{Code: "catalog.stale_version", Title: "Stale catalog version", Status: 409, Retryable: true, Detail: "The catalog version is stale."},
		{Code: "catalog.wrong_store_or_outlet", Title: "Not found", Status: 404, Detail: "The requested catalog listing is not in this store or outlet scope."},
		{Code: "catalog.publish_not_approved", Title: "Publish not approved", Status: 409, Detail: "Catalog publish approval has not been recorded."},
		{Code: "catalog.feature_disabled", Title: "Not found", Status: 404, Detail: "Published catalog reads are disabled."},
	}
}

func uploadProblemCodeSpecs() []ProblemCodeSpec {
	uploadSpecs := uploadcontract.ProblemSpecs()
	specs := make([]ProblemCodeSpec, 0, len(uploadSpecs))
	for _, spec := range uploadSpecs {
		specs = append(specs, ProblemCodeSpec{
			Code:      string(spec.Code),
			Title:     spec.Title,
			Status:    spec.Status,
			Retryable: spec.Retryable,
			Detail:    spec.Detail,
		})
	}
	return specs
}

func mergeProblemSpecGroups(groups ...[]ProblemCodeSpec) []ProblemCodeSpec {
	total := 0
	for _, group := range groups {
		total += len(group)
	}
	seen := make(map[string]ProblemCodeSpec, total)
	merged := make([]ProblemCodeSpec, 0, total)
	for _, group := range groups {
		for _, spec := range group {
			if existing, exists := seen[spec.Code]; exists {
				if existing != spec {
					panic(fmt.Sprintf("conflicting problem specification for %q", spec.Code))
				}
				continue
			}
			seen[spec.Code] = spec
			merged = append(merged, spec)
		}
	}
	return merged
}

func nonV2026AuthProblemSpecs(specs []ProblemCodeSpec) []ProblemCodeSpec {
	filtered := make([]ProblemCodeSpec, 0, len(specs))
	for _, spec := range specs {
		if len(spec.Code) >= len("auth.") && spec.Code[:len("auth.")] == "auth." {
			continue
		}
		filtered = append(filtered, spec)
	}
	return filtered
}
