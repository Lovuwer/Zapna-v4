package api

import (
	"encoding/json"
	"strings"
	"testing"
)

type v2029UploadProblemExpectation struct {
	code      string
	title     string
	status    int
	retryable bool
	detail    string
}

func v2029UploadProblemExpectations() []v2029UploadProblemExpectation {
	return []v2029UploadProblemExpectation{
		{code: "upload.kind_not_allowed", title: "Upload kind not allowed", status: 422, detail: "The upload kind is not allowed."},
		{code: "upload.content_type_not_allowed", title: "Upload content type not allowed", status: 415, detail: "The upload content type is not allowed."},
		{code: "upload.size_limit_exceeded", title: "Upload size limit exceeded", status: 413, detail: "The upload exceeds the allowed size."},
		{code: "upload.checksum_mismatch", title: "Upload checksum mismatch", status: 422, detail: "The upload checksum does not match."},
		{code: "upload.not_finalized", title: "Upload not finalized", status: 409, retryable: true, detail: "The upload has not been finalized."},
		{code: "upload.scan_pending", title: "Upload scan pending", status: 409, retryable: true, detail: "The upload scan is not complete."},
		{code: "upload.quarantined", title: "Upload quarantined", status: 409, detail: "The upload is quarantined."},
		{code: "upload.deleted", title: "Not found", status: 404, detail: "The requested upload was not found."},
		{code: "upload.wrong_store_or_outlet", title: "Not found", status: 404, detail: "The requested upload was not found."},
		{code: "upload.feature_disabled", title: "Upload temporarily unavailable", status: 503, retryable: true, detail: "New upload work is temporarily unavailable."},
	}
}

func TestProblemEnvelopeCoversV2029UploadTaxonomy(t *testing.T) {
	expected := v2029UploadProblemExpectations()
	registered := make(map[string]ProblemCodeSpec, len(expected))
	for _, spec := range ProblemCodeSpecs() {
		if strings.HasPrefix(spec.Code, "upload.") {
			if _, duplicate := registered[spec.Code]; duplicate {
				t.Fatalf("ProblemCodeSpecs contains duplicate upload code %q", spec.Code)
			}
			registered[spec.Code] = spec
		}
	}
	if len(registered) != len(expected) {
		t.Fatalf("ProblemCodeSpecs upload-code count = %d, want %d: %#v", len(registered), len(expected), registered)
	}

	envelopeCodes := make(map[string]int, len(expected))
	for _, value := range ProblemEnvelopeCodeValues() {
		code, ok := value.(string)
		if !ok {
			t.Fatalf("ProblemEnvelopeCodeValues contains non-string %T", value)
		}
		if strings.HasPrefix(code, "upload.") {
			envelopeCodes[code]++
		}
	}

	for _, want := range expected {
		spec, ok := registered[want.code]
		if !ok {
			t.Errorf("ProblemCodeSpecs is missing %q", want.code)
			continue
		}
		if spec.Title != want.title || spec.Status != want.status || spec.Retryable != want.retryable || spec.Detail != want.detail {
			t.Errorf("%s spec = %#v, want title %q status %d retryable %t detail %q", want.code, spec, want.title, want.status, want.retryable, want.detail)
		}
		if len(spec.Detail) > 128 {
			t.Errorf("%s detail length = %d, want at most 128 bytes", want.code, len(spec.Detail))
		}
		if envelopeCodes[want.code] != 1 {
			t.Errorf("ProblemEnvelopeCodeValues occurrence count for %s = %d, want 1", want.code, envelopeCodes[want.code])
		}

		problem := NewProblem(want.code, "11111111-1111-4111-8111-111111111111", nil, nil)
		if problem.Code != want.code || problem.Title != want.title || problem.Status != want.status || problem.Retryable != want.retryable || problem.Detail != want.detail {
			t.Errorf("NewProblem(%q) = %#v", want.code, problem)
		}
	}
}

func TestProblemEnvelopeRejectsUnknownV2029UploadCode(t *testing.T) {
	problem := NewProblem("upload.unregistered_future_code", "11111111-1111-4111-8111-111111111111", nil, nil)
	if problem.Code != "system.internal" || problem.Status != 500 || problem.Retryable {
		t.Fatalf("unknown upload problem = %#v, want non-retryable system.internal", problem)
	}
	if problem.Type != "https://api.zapna.invalid/problems/system.internal" {
		t.Fatalf("unknown upload problem type = %q", problem.Type)
	}
}

func TestProblemSpecMergerRejectsDivergentDuplicateDefinitions(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("mergeProblemSpecGroups accepted conflicting definitions")
		}
	}()
	mergeProblemSpecGroups(
		[]ProblemCodeSpec{{Code: "upload.example", Title: "Example", Status: 409}},
		[]ProblemCodeSpec{{Code: "upload.example", Title: "Different", Status: 422}},
	)
}

func TestProblemEnvelopeCoversBaseTaxonomy(t *testing.T) {
	expected := map[string]struct {
		status    int
		retryable bool
	}{
		"request.invalid_json":                       {status: 400},
		"request.body_too_large":                     {status: 413},
		"request.validation_failed":                  {status: 400},
		"request.precondition_required":              {status: 428},
		"tenant.required":                            {status: 400},
		"tenant.context_ambiguous":                   {status: 403},
		"tenant.scope_mismatch":                      {status: 404},
		"permission.denied":                          {status: 403},
		"object.not_found":                           {status: 404},
		"object.version_conflict":                    {status: 409, retryable: true},
		"api.expected_version_conflict":              {status: 409, retryable: true},
		"state.invalid_transition":                   {status: 409},
		"idempotency.key_missing":                    {status: 400},
		"idempotency.key_invalid":                    {status: 400},
		"idempotency.in_progress":                    {status: 409, retryable: true},
		"idempotency.key_reuse":                      {status: 409},
		"rate.limit_exceeded":                        {status: 429, retryable: true},
		"webhook.signature_invalid":                  {status: 401},
		"webhook.tenant_unresolved":                  {status: 202, retryable: true},
		"provider.unavailable":                       {status: 503, retryable: true},
		"system.dependency_unready":                  {status: 503, retryable: true},
		"system.internal":                            {status: 500},
		"api.invalid_version_policy_request":         {status: 400},
		"api.invalid_blocked_client_support_request": {status: 400},
		"api.invalid_eas_rollout_decision":           {status: 400},
		"api.eas_rollout_active_conflict":            {status: 409},
		"api.eas_rollout_missing_evidence":           {status: 422},
		"api.mobile_policy_active_conflict":          {status: 409},
		"audit.write_unavailable":                    {status: 503, retryable: true},
		"source_truth.diagnostics.disabled":          {status: 404},
		"mobile.force_upgrade_required":              {status: 426},
		"mobile.runtime_blocked":                     {status: 426},
		"mobile.unsupported_api_client":              {status: 426},
		"mobile.kill_switch_blocked":                 {status: 503},
		"web.build_stale":                            {status: 409},
	}

	specs := BaseProblemCodeSpecs()
	if len(specs) != len(expected) {
		t.Fatalf("BaseProblemCodeSpecs length = %d, want %d", len(specs), len(expected))
	}

	for _, spec := range specs {
		want, ok := expected[spec.Code]
		if !ok {
			t.Fatalf("unexpected problem code %q", spec.Code)
		}
		if spec.Status != want.status || spec.Retryable != want.retryable {
			t.Fatalf("%s spec = status %d retryable %t, want status %d retryable %t", spec.Code, spec.Status, spec.Retryable, want.status, want.retryable)
		}

		problem := NewProblem(spec.Code, "11111111-1111-4111-8111-111111111111", nil, nil)
		if problem.Type == "" || problem.Title == "" || problem.Detail == "" {
			t.Fatalf("%s problem must include safe type, title, and detail: %#v", spec.Code, problem)
		}
		if problem.Status != spec.Status || problem.Code != spec.Code || problem.Retryable != spec.Retryable {
			t.Fatalf("%s problem fields do not match spec: %#v", spec.Code, problem)
		}
		if problem.RequestID == "" {
			t.Fatalf("%s problem is missing request_id", spec.Code)
		}
		if problem.Fields == nil {
			t.Fatalf("%s problem must include fields array, even when empty", spec.Code)
		}
		if problem.Meta == nil {
			t.Fatalf("%s problem must include meta object, even when empty", spec.Code)
		}
		if got := problem.ContentType("application/json"); got != ProblemContentType {
			t.Fatalf("%s ContentType = %s, want %s", spec.Code, got, ProblemContentType)
		}
	}
}

func TestProblemEnvelopeCoversV2026AuthTaxonomy(t *testing.T) {
	expected := []string{
		"auth.rate_limited",
		"auth.provider_unavailable_fail_closed",
		"auth.device_risk_locked",
		"auth.invalid_phone_format",
		"auth.unsupported_client_version",
		"auth.otp_invalid",
		"auth.otp_expired",
		"auth.otp_max_attempts",
		"auth.otp_risk_denied",
		"auth.device_binding_failed",
		"auth.audit_unavailable",
		"idempotency.key_reuse",
		"auth.identity_session_invalid",
		"auth.identity_adapter_unavailable",
		"auth.identity_reauthentication_required",
		"auth.step_up_required",
		"auth.step_up_action_not_registered",
		"auth.step_up_action_disabled",
		"auth.capability_denied",
		"auth.step_up_target_not_owned",
		"auth.step_up_target_mismatch",
		"auth.step_up_fresh_proof_required",
		"auth.step_up_fresh_proof_unavailable",
		"auth.step_up_nonce_mismatch",
		"auth.step_up_proof_invalid",
		"auth.step_up_token_consumed",
		"auth.step_up_token_expired",
		"auth.step_up_unavailable",
		"auth.sim_swap_risk",
		"auth.recycled_number_risk",
		"auth.case_required",
		"auth.two_person_required",
		"auth.two_person_same_actor_denied",
		"auth.support_recovery_not_approved",
	}

	specs := V2026AuthProblemCodeSpecs()
	if len(specs) != len(expected) {
		t.Fatalf("V2026AuthProblemCodeSpecs length = %d, want %d", len(specs), len(expected))
	}
	for index, code := range expected {
		if specs[index].Code != code {
			t.Fatalf("V2026AuthProblemCodeSpecs[%d] = %s, want %s", index, specs[index].Code, code)
		}
		problem := NewProblem(code, "11111111-1111-4111-8111-111111111111", nil, nil)
		if problem.Code != code || problem.Title == "" || problem.Detail == "" {
			t.Fatalf("%s problem spec not wired into NewProblem: %#v", code, problem)
		}
	}
}

func TestProblemEnvelopeCodeValuesPublishOnlyStableV2026AuthCodes(t *testing.T) {
	stableAuthCodes := map[string]struct{}{}
	for _, spec := range V2026AuthProblemCodeSpecs() {
		if strings.HasPrefix(spec.Code, "auth.") {
			stableAuthCodes[spec.Code] = struct{}{}
		}
	}

	for _, value := range ProblemEnvelopeCodeValues() {
		code, ok := value.(string)
		if !ok {
			t.Fatalf("ProblemEnvelopeCodeValues contains non-string %T", value)
		}
		if !strings.HasPrefix(code, "auth.") {
			continue
		}
		if _, ok := stableAuthCodes[code]; !ok {
			t.Fatalf("ProblemEnvelopeCodeValues publishes unregistered auth code %q", code)
		}
	}
}

func TestProblemCodeSpecsRegisterOnlyStableV2026AuthCodes(t *testing.T) {
	stableAuthCodes := map[string]struct{}{}
	for _, spec := range V2026AuthProblemCodeSpecs() {
		if strings.HasPrefix(spec.Code, "auth.") {
			stableAuthCodes[spec.Code] = struct{}{}
		}
	}

	for _, spec := range ProblemCodeSpecs() {
		if !strings.HasPrefix(spec.Code, "auth.") {
			continue
		}
		if _, ok := stableAuthCodes[spec.Code]; !ok {
			t.Fatalf("ProblemCodeSpecs registers unregistered auth code %q", spec.Code)
		}
	}
}

func TestProblemEnvelopeKeepsFieldAndMetaShape(t *testing.T) {
	problem := NewProblem(
		"request.validation_failed",
		"11111111-1111-4111-8111-111111111111",
		[]ProblemField{{Name: "body.quantity", Reason: "must be greater than zero"}},
		map[string]any{"safe_hint": "quantity"},
	)

	data, err := json.Marshal(problem)
	if err != nil {
		t.Fatalf("marshal problem: %v", err)
	}
	var body map[string]any
	if err := json.Unmarshal(data, &body); err != nil {
		t.Fatalf("unmarshal problem: %v", err)
	}

	for _, key := range []string{"type", "title", "status", "code", "detail", "request_id", "retryable", "fields", "meta"} {
		if _, ok := body[key]; !ok {
			t.Fatalf("problem JSON missing %s: %s", key, string(data))
		}
	}
	fields := body["fields"].([]any)
	if len(fields) != 1 {
		t.Fatalf("fields length = %d, want 1", len(fields))
	}
	meta := body["meta"].(map[string]any)
	if meta["safe_hint"] != "quantity" {
		t.Fatalf("meta = %#v, want safe_hint quantity", meta)
	}
}
