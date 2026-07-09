package sourcetruth

import (
	"errors"
	"regexp"
	"strings"
)

type CheckResultKind string

const (
	CheckResultPassed  CheckResultKind = "passed"
	CheckResultWarned  CheckResultKind = "warned"
	CheckResultBlocked CheckResultKind = "blocked"
)

const (
	ProposedActionCheckoutAuthority         = "checkout_authority"
	ProposedActionUploadSourceEvidence      = "upload_source_evidence"
	ProposedActionParseSourceEvidence       = "parse_source_evidence"
	ProposedActionSuggestMapping            = "suggest_mapping"
	ProposedActionApprovePublish            = "approve_publish"
	ProposedActionPublishApply              = "publish_apply"
	ProposedActionPhase2POSWritebackFailure = "phase2_pos_writeback_failure"
	ProposedActionFeatureFlagUpdate         = "feature_flag_update"
)

type CheckRequest struct {
	StoreID        string            `json:"store_id"`
	OutletID       string            `json:"outlet_id"`
	SourceSpec     SourceSpec        `json:"source_spec"`
	CurrentState   AuthorityState    `json:"current_state"`
	ProposedAction string            `json:"proposed_action"`
	SafeRef        string            `json:"safe_ref"`
	RequestContext map[string]string `json:"request_context,omitempty"`
}

type CheckResponse struct {
	GuardrailCode GuardrailCode   `json:"guardrail_code"`
	Result        CheckResultKind `json:"result"`
	SafeRef       string          `json:"safe_ref"`
	Message       string          `json:"message"`
	EvidenceRef   string          `json:"evidence_ref"`
}

type ValidationError struct {
	Field   string
	Message string
}

func (err ValidationError) Error() string {
	if strings.TrimSpace(err.Message) != "" {
		return err.Message
	}
	return "request validation failed"
}

var safeRefPattern = regexp.MustCompile(`^[a-z_]+:[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
var safeContextValuePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}$`)
var phoneLikeRefTokenPattern = regexp.MustCompile(`[0-9]{10,}`)
var phoneLikeDigitsPattern = regexp.MustCompile(`(?:91|0)?[6-9][0-9]{9}`)
var nonDigitPattern = regexp.MustCompile(`[^0-9]+`)
var sourceTruthFlagRefPattern = regexp.MustCompile(`^flag:source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)
var sourceTruthFlagKeyPattern = regexp.MustCompile(`^source_truth\.[A-Za-z0-9][A-Za-z0-9_.-]{0,127}$`)

var sourceSpecs = map[SourceSpec]struct{}{
	SourceSpecV2029: {},
	SourceSpecV2033: {},
	SourceSpecV2035: {},
	SourceSpecV2025: {},
	SourceSpecV2024: {},
}

var authorityStates = map[AuthorityState]struct{}{
	AuthorityStateSourceEvidenceUploaded:  {},
	AuthorityStateSourceEvidenceStaged:    {},
	AuthorityStateMappingSuggested:        {},
	AuthorityStatePublishReviewPending:    {},
	AuthorityStatePublishApprovedNotApply: {},
	AuthorityStateZapnaPublishedAuthority: {},
	AuthorityStateImportPaused:            {},
}

var safeRefPrefixes = map[string]struct{}{
	"upload":      {},
	"parse_run":   {},
	"mapping_run": {},
	"import_run":  {},
	"listing":     {},
	"order":       {},
	"flag":        {},
}

var approvalRefPrefixes = map[string]struct{}{
	"approval": {},
}

var allowedRequestContextKeys = map[string]struct{}{
	"approval_ref":    {},
	"change_intent":   {},
	"effect":          {},
	"flag_key":        {},
	"flag_value":      {},
	"reason_code":     {},
	"requested_value": {},
}

func EvaluateCheck(request CheckRequest) (CheckResponse, error) {
	if err := validateCheckRequest(request); err != nil {
		return CheckResponse{}, err
	}
	return evaluateCheckValidated(request)
}

func evaluateCheckValidated(request CheckRequest) (CheckResponse, error) {
	switch request.ProposedAction {
	case ProposedActionCheckoutAuthority:
		return evaluateCheckoutAuthority(request), nil
	case ProposedActionUploadSourceEvidence, ProposedActionParseSourceEvidence, ProposedActionSuggestMapping, ProposedActionApprovePublish:
		return response(GuardrailPendingImportInvisibleToCustomer, CheckResultPassed, request.SafeRef, "Import assertion is allowed when emergency pause is inactive and downstream V2-025/V2-024 guards remain required."), nil
	case ProposedActionPublishApply:
		return evaluatePublishApply(request), nil
	case ProposedActionPhase2POSWritebackFailure:
		return response(GuardrailPhase2POSNotPhase1Blocker, CheckResultWarned, request.SafeRef, "Phase 2 POS writeback is deferred and cannot block Phase 1 ordering."), nil
	case ProposedActionFeatureFlagUpdate:
		return evaluateFeatureFlagUpdate(request), nil
	default:
		return CheckResponse{}, ValidationError{Field: "proposed_action", Message: "proposed_action is not supported for V2-032 guardrail checks"}
	}
}

func validateCheckRequest(request CheckRequest) error {
	for _, required := range []struct {
		field string
		value string
	}{
		{field: "store_id", value: request.StoreID},
		{field: "outlet_id", value: request.OutletID},
		{field: "source_spec", value: string(request.SourceSpec)},
		{field: "current_state", value: string(request.CurrentState)},
		{field: "proposed_action", value: request.ProposedAction},
		{field: "safe_ref", value: request.SafeRef},
	} {
		if strings.TrimSpace(required.value) == "" {
			return ValidationError{Field: required.field, Message: required.field + " is required"}
		}
	}
	if !uuidPattern.MatchString(strings.TrimSpace(request.StoreID)) {
		return ValidationError{Field: "store_id", Message: "store_id must be a UUID"}
	}
	if !uuidPattern.MatchString(strings.TrimSpace(request.OutletID)) {
		return ValidationError{Field: "outlet_id", Message: "outlet_id must be a UUID"}
	}
	if _, ok := sourceSpecs[request.SourceSpec]; !ok {
		return ValidationError{Field: "source_spec", Message: "source_spec is not registered for V2-032"}
	}
	if _, ok := authorityStates[request.CurrentState]; !ok {
		return ValidationError{Field: "current_state", Message: "current_state is not registered for V2-032"}
	}
	if err := validateSafeRef(request.SafeRef, safeRefPrefixes, "safe_ref"); err != nil {
		return err
	}
	if request.ProposedAction == ProposedActionFeatureFlagUpdate {
		if err := validateSourceTruthFlagRef(request.SafeRef, "safe_ref"); err != nil {
			return err
		}
	}
	if err := validateRequestContext(request.RequestContext); err != nil {
		return err
	}
	if approvalRef := strings.TrimSpace(request.RequestContext["approval_ref"]); approvalRef != "" {
		if err := validateSafeRef(approvalRef, approvalRefPrefixes, "request_context.approval_ref"); err != nil {
			return err
		}
	}
	return nil
}

func validateRequestContext(context map[string]string) error {
	for key, value := range context {
		key = strings.TrimSpace(key)
		if _, allowed := allowedRequestContextKeys[key]; !allowed {
			return ValidationError{Field: "request_context", Message: "request_context contains an unsupported key"}
		}
		value = strings.TrimSpace(value)
		if value == "" {
			return ValidationError{Field: "request_context." + key, Message: "request_context values must be non-empty bounded tokens"}
		}
		if key == "approval_ref" {
			continue
		}
		if !safeContextValuePattern.MatchString(value) {
			return ValidationError{Field: "request_context." + key, Message: "request_context values must be bounded safe tokens"}
		}
		if refTokenLooksSensitive(value) && !requestContextValueIsGuardrailPolicyMarker(value) {
			return ValidationError{Field: "request_context." + key, Message: "request_context values must not contain phone, payment, or provider identifiers"}
		}
		if key == "flag_key" && !sourceTruthFlagKeyPattern.MatchString(value) {
			return ValidationError{Field: "request_context.flag_key", Message: "flag_key must use the source_truth namespace"}
		}
	}
	return nil
}

func validateSafeRef(value string, prefixes map[string]struct{}, field string) error {
	value = strings.TrimSpace(value)
	if !safeRefPattern.MatchString(value) {
		return ValidationError{Field: field, Message: field + " must use an approved opaque reference shape"}
	}
	prefix, refToken, ok := strings.Cut(value, ":")
	if !ok {
		return ValidationError{Field: field, Message: field + " must include an approved opaque reference prefix"}
	}
	if _, allowed := prefixes[prefix]; !allowed {
		return ValidationError{Field: field, Message: field + " must use an approved opaque reference prefix"}
	}
	if prefix != "flag" && strings.Contains(refToken, ".") {
		return ValidationError{Field: field, Message: field + " must not contain filename or object-key markers"}
	}
	if prefix == "flag" {
		return validateSourceTruthFlagRef(value, field)
	}
	if refTokenLooksSensitive(refToken) {
		return ValidationError{Field: field, Message: field + " must not contain phone, payment, or provider identifiers"}
	}
	return nil
}

func refTokenLooksSensitive(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if phoneLikeRefTokenPattern.MatchString(value) {
		return true
	}
	if phoneLikeDigitsPattern.MatchString(nonDigitPattern.ReplaceAllString(value, "")) {
		return true
	}
	normalized := strings.NewReplacer("-", "_", ".", "_", ":", "_").Replace(value)
	for _, marker := range []string{
		"pay", "payment", "pos", "pos_payload", "pospayload", "pi", "card", "upi", "txn", "razorpay", "msg91", "twilio",
		"provider", "provider_payload", "providerpayload", "customer", "raw_row", "rawrow", "raw_stock", "rawstock",
		"prompt", "signed_url", "signedurl", "object_key", "objectkey",
	} {
		if strings.Contains(value, marker) || strings.Contains(normalized, marker) {
			return true
		}
	}
	return false
}

func validateSourceTruthFlagRef(value string, field string) error {
	value = strings.TrimSpace(value)
	if !sourceTruthFlagRefPattern.MatchString(value) {
		return ValidationError{Field: field, Message: field + " must use the canonical source_truth flag namespace"}
	}
	flagToken := strings.TrimPrefix(value, "flag:source_truth.")
	if requestContextValueIsGuardrailPolicyMarker(flagToken) {
		return nil
	}
	if refTokenLooksSensitive(flagToken) {
		return ValidationError{Field: field, Message: field + " must not contain phone, payment, or provider identifiers"}
	}
	return nil
}

func evaluateCheckoutAuthority(request CheckRequest) CheckResponse {
	if request.CurrentState == AuthorityStateZapnaPublishedAuthority && request.SourceSpec == SourceSpecV2024 {
		return response(GuardrailPublishedCatalogRequiredCheckout, CheckResultPassed, request.SafeRef, "Checkout authority is V2-024 Zapna published catalog and stock.")
	}
	switch request.CurrentState {
	case AuthorityStateSourceEvidenceUploaded:
		return response(GuardrailSourceFileNotCheckoutAuthority, CheckResultBlocked, request.SafeRef, "Uploaded source evidence is not checkout authority.")
	case AuthorityStateSourceEvidenceStaged:
		return response(GuardrailStagedRowNotCheckoutAuthority, CheckResultBlocked, request.SafeRef, "Staged source rows are not checkout authority.")
	case AuthorityStateMappingSuggested:
		return response(GuardrailAINotPublishAuthority, CheckResultBlocked, request.SafeRef, "Mapping suggestions cannot become checkout authority.")
	case AuthorityStatePublishReviewPending, AuthorityStatePublishApprovedNotApply:
		return response(GuardrailPendingImportInvisibleToCustomer, CheckResultBlocked, request.SafeRef, "Pending import changes are invisible to customer checkout until approved apply reaches V2-024.")
	default:
		return response(GuardrailPublishedCatalogRequiredCheckout, CheckResultBlocked, request.SafeRef, "Checkout requires V2-024 Zapna published authority.")
	}
}

func evaluatePublishApply(request CheckRequest) CheckResponse {
	if request.SourceSpec == SourceSpecV2035 && strings.TrimSpace(request.RequestContext["approval_ref"]) == "" {
		return response(GuardrailAINotPublishAuthority, CheckResultBlocked, request.SafeRef, "AI and deterministic suggestions require V2-025 approval before apply.")
	}
	if (request.SourceSpec == SourceSpecV2029 || request.SourceSpec == SourceSpecV2033 || request.SourceSpec == SourceSpecV2035) &&
		strings.TrimSpace(request.RequestContext["approval_ref"]) == "" {
		return response(GuardrailApprovalRequiredBeforeApply, CheckResultBlocked, request.SafeRef, "Source evidence requires V2-025 approval evidence before apply.")
	}
	return response(GuardrailApprovalRequiredBeforeApply, CheckResultPassed, request.SafeRef, "V2-025 approval evidence is present before apply.")
}

func evaluateFeatureFlagUpdate(request CheckRequest) CheckResponse {
	if contextWeakensDomainGuards(request.RequestContext) {
		return response(GuardrailDomainGuardCannotWeakenSecurity, CheckResultBlocked, request.SafeRef, "Domain guard flags cannot weaken auth, tenant, audit, idempotency, validation, scan-clean, approval, source-truth, POS, AI, or ERP boundaries.")
	}
	return response(GuardrailDomainGuardCannotWeakenSecurity, CheckResultPassed, request.SafeRef, "Feature flag update preserves V2-032 guardrail boundaries.")
}

func contextWeakensDomainGuards(context map[string]string) bool {
	for key, value := range context {
		joined := canonicalGuardrailMarker(key) + ":" + canonicalGuardrailMarker(value)
		for _, marker := range domainGuardWeakeningMarkers {
			if strings.Contains(joined, marker) {
				return true
			}
		}
	}
	return false
}

func requestContextValueIsGuardrailPolicyMarker(value string) bool {
	value = canonicalGuardrailMarker(value)
	for _, marker := range domainGuardWeakeningMarkers {
		if value == marker {
			return true
		}
	}
	return false
}

func canonicalGuardrailMarker(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer(".", "_", "-", "_").Replace(value)
	for strings.Contains(value, "__") {
		value = strings.ReplaceAll(value, "__", "_")
	}
	return value
}

var domainGuardWeakeningMarkers = []string{
	"auth_bypass",
	"bypass_auth",
	"disable_auth",
	"auth_disabled",
	"rls_bypass",
	"bypass_rls",
	"disable_rls",
	"rls_disabled",
	"audit_bypass",
	"bypass_audit",
	"disable_audit",
	"audit_disabled",
	"idempotency_bypass",
	"bypass_idempotency",
	"disable_idempotency",
	"idempotency_disabled",
	"tenant_bypass",
	"disable_tenant",
	"outlet_bypass",
	"disable_outlet",
	"tenant_outlet_bypass",
	"skip_scan_clean",
	"disable_scan_clean",
	"skip_validation",
	"skip_approval",
	"disable_validation",
	"disable_approval",
	"live_pos_authority",
	"pos_authority",
	"checkout_pos_authority",
	"ai_publish_authority",
	"ai_direct_publish",
	"pos_writeback",
	"direct_erp_access",
	"erp_direct_access",
}

func response(code GuardrailCode, result CheckResultKind, safeRef string, message string) CheckResponse {
	return CheckResponse{
		GuardrailCode: code,
		Result:        result,
		SafeRef:       safeRef,
		Message:       message,
	}
}

func IsValidationError(err error) bool {
	var validation ValidationError
	return errors.As(err, &validation)
}
