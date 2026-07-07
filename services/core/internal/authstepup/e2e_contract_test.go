package authstepup_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zapna/core/internal/authstepup/testfixtures"
)

func TestAuthEndpointContractMatrixUsesStableProblemCodes(t *testing.T) {
	root := repoRoot(t)
	fixture := readAuthProblemFixture(t, filepath.Join(root, "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json"))
	stableCodes := map[string]bool{}
	for _, code := range fixture.Codes {
		stableCodes[code.Code] = true
	}
	for _, contract := range testfixtures.ContractCases() {
		if contract.Endpoint == "" || contract.SuccessShape == "" || len(contract.StableProblemCodes) == 0 {
			t.Fatalf("contract row incomplete: %#v", contract)
		}
		for _, code := range contract.StableProblemCodes {
			if !stableCodes[code] {
				t.Fatalf("%s uses problem code %s outside stable fixture", contract.Name, code)
			}
		}
	}
}

func TestAuthEndpointContractsCoverActiveAuthRoutes(t *testing.T) {
	required := map[string]string{
		"POST /v1/auth/otp/send":                                 "otp_send",
		"POST /v1/auth/otp/verify":                               "otp_verify",
		"POST /v1/auth/session/context":                          "session_context",
		"POST /v1/auth/logout":                                   "logout",
		"POST /v1/auth/logout-all":                               "logout_all",
		"POST /v1/auth/step-up/challenges":                       "challenge_create",
		"POST /v1/auth/step-up/challenges/{challenge_id}/verify": "proof_verify",
		"GET /v1/auth/sessions":                                  "session_list_cross_actor",
		"DELETE /v1/auth/sessions/{session_id}":                  "session_revoke_cross_actor",
	}
	seen := map[string]string{}
	for _, contract := range testfixtures.ContractCases() {
		seen[contract.Endpoint] = contract.Name
	}
	for endpoint, name := range required {
		if seen[endpoint] != name {
			t.Fatalf("contract matrix missing %s row %s; saw %q", endpoint, name, seen[endpoint])
		}
	}
}

func TestAuthEndpointContractsAreBackedByExecutableTests(t *testing.T) {
	root := repoRoot(t)
	testFunctions := collectAuthStepUpTestFunctions(t, filepath.Join(root, "services/core/internal/authstepup"))
	requirements := map[string][]string{
		"otp_send_success": {
			"TestOTPSendPersistsKnownTenantInDecisionAndAudit",
			"TestOTPSendDoesNotDiscloseKnownUnknownOrBlocklistedPhones",
		},
		"otp_send_stable_errors": {
			"TestOTPSendStableFailuresAndAuditFailClosed",
		},
		"otp_verify_success": {
			"TestOTPVerifyUsesKratosProofHandoffWithoutLocalOTPAuthority",
		},
		"otp_verify_stable_errors": {
			"TestOTPVerifyMapsStableProviderFailures",
		},
		"session_context_success": {
			"TestSessionContextReturnsSafeZapnaPublicContext",
		},
		"session_context_stable_errors": {
			"TestSessionContextMapsDeviceProofFailureToStableProblem",
		},
		"session_context_idempotency": {
			"TestSessionContextReplaysThroughAdapterIdempotencyWithoutDuplicateEvents",
		},
		"logout_success_replay": {
			"TestLogoutRevokesKratosAndLocalStateOnceOnExactReplay",
		},
		"logout_stable_errors": {
			"TestLogoutKratosFailureDoesNotMutateLocalStateAndReplaysProblem",
			"TestLogoutFailsClosedWhenAuditUnavailable",
		},
		"logout_idempotency_conflicts": {
			"TestLogoutIdempotencyConflictTenantSeparationAndConcurrentDuplicates",
		},
		"logout_all_own": {
			"TestLogoutAllOwnActorRequiresStepUpWhenMultipleActiveDevices",
		},
		"logout_all_cross_actor_case": {
			"TestLogoutAllSupportTargetRequiresCaseCapabilityStaffProofAndAudit",
			"TestLogoutAllSupportTargetRequiresCaseTargetAuthorizationBeforeProofAndRevocation",
		},
		"logout_all_idempotency_replay": {
			"TestLogoutAllExactReplayConflictTenantSeparationAndConcurrentDuplicates",
			"TestLogoutAllStepUpReplayDoesNotReverifyProofOrDuplicateRevocation",
		},
		"logout_all_stable_errors": {
			"TestLogoutAllConsumesStepUpBeforeDownstreamFailureAndRejectsTokenReplay",
			"TestLogoutAllPostBeginFailureReplaysProblemWithoutDuplicateRevocation",
		},
		"challenge_create_success_idempotency": {
			"TestStepUpChallengeCreatePersistsNonceAuditAndIdempotencyReplay",
		},
		"challenge_create_stable_errors": {
			"TestStepUpChallengeCreateDenialsBeforeMutation",
		},
		"challenge_create_idempotency_conflicts": {
			"TestStepUpChallengeCreateInProgressIdempotencyHasRetryAfter",
			"TestStepUpChallengeFailureIdempotencyPersistsRetryAfterMeta",
		},
		"proof_verify_success": {
			"TestProofVerifyIssuesDurableNonceBoundTokenAfterFreshProof",
		},
		"proof_verify_stable_errors": {
			"TestProofVerifyDeniesBaseSessionOnlyProof",
			"TestProofVerifyDeniesNonceMismatch",
		},
		"token_consume_success_replay": {
			"TestTokenConsumeIntegrationConsumesDurableChallengeAndRejectsReplay",
		},
		"token_consume_concurrency": {
			"TestTokenConsumeIntegrationConcurrentConsumersAllowExactlyOne",
		},
		"token_consume_bound_state_errors": {
			"TestTokenConsumeIntegrationRejectsBoundStateMismatches",
		},
		"session_list_own": {
			"TestSessionListOwnActorReturnsSafeRowsWithoutStepUpOrRawKratos",
		},
		"session_list_cross_actor_case": {
			"TestSessionListSupportTargetRequiresCaseCapabilityStaffProofAndAudit",
			"TestSessionListSupportTargetRequiresCaseAuthorizedTenant",
		},
		"session_revoke_own": {
			"TestSessionRevokeOwnCurrentLastDeviceRequiresStepUpAndReplays",
		},
		"session_revoke_cross_actor_case": {
			"TestSessionRevokeSupportTargetRequiresCaseCapabilityStaffProofAndAudit",
			"TestSessionRevokeSupportIdempotencyUsesCaseAuthorizedTenant",
		},
		"support_recovery_success": {
			"TestSupportRecoveryHTTPHandlerPopulatesCaseProofAndIdempotency",
		},
		"support_recovery_stable_errors": {
			"TestSupportRecoveryHTTPHandlerFailsClosedWhenServiceUnavailable",
		},
	}
	contractRows := map[string][]string{
		"otp_send":                   {"otp_send_success", "otp_send_stable_errors"},
		"otp_verify":                 {"otp_verify_success", "otp_verify_stable_errors"},
		"session_context":            {"session_context_success", "session_context_stable_errors", "session_context_idempotency"},
		"logout":                     {"logout_success_replay", "logout_stable_errors", "logout_idempotency_conflicts"},
		"logout_all":                 {"logout_all_own", "logout_all_cross_actor_case", "logout_all_idempotency_replay", "logout_all_stable_errors"},
		"challenge_create":           {"challenge_create_success_idempotency", "challenge_create_stable_errors", "challenge_create_idempotency_conflicts"},
		"proof_verify":               {"proof_verify_success", "proof_verify_stable_errors"},
		"session_list_cross_actor":   {"session_list_own", "session_list_cross_actor_case"},
		"session_revoke_cross_actor": {"session_revoke_own", "session_revoke_cross_actor_case"},
	}
	for _, contract := range testfixtures.ContractCases() {
		required, ok := contractRows[contract.Name]
		if !ok {
			t.Fatalf("contract row %s has no executable-test mapping", contract.Name)
		}
		for _, requirement := range required {
			names := requirements[requirement]
			if len(names) == 0 {
				t.Fatalf("contract requirement %s has no test functions mapped", requirement)
			}
			for _, name := range names {
				if _, ok := testFunctions[name]; !ok {
					t.Fatalf("contract %s requires executable test %s for %s, but it was not found", contract.Name, name, requirement)
				}
			}
		}
	}
	for _, requirement := range []string{"token_consume_success_replay", "token_consume_concurrency", "token_consume_bound_state_errors", "support_recovery_success", "support_recovery_stable_errors"} {
		for _, name := range requirements[requirement] {
			if _, ok := testFunctions[name]; !ok {
				t.Fatalf("cross-route requirement %s expects executable test %s, but it was not found", requirement, name)
			}
		}
	}
}

func TestGeneratedClientPublishesAuthProblemCodeUnion(t *testing.T) {
	root := repoRoot(t)
	fixture := readAuthProblemFixture(t, filepath.Join(root, "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json"))
	clientPath := filepath.Join(root, "packages/api-client-ts/src/auth-step-up-actions.ts")
	clientText, err := os.ReadFile(clientPath)
	if err != nil {
		t.Fatalf("read generated auth client metadata: %v", err)
	}
	text := string(clientText)
	for _, code := range fixture.Codes {
		if !strings.Contains(text, `"`+code.Code+`"`) {
			t.Fatalf("generated client metadata missing auth problem code %s", code.Code)
		}
	}
	for _, required := range []string{"export type ZapnaAuthProblemCode", "isZapnaAuthProblemCode", "ZapnaAuthProblemEnvelope"} {
		if !strings.Contains(text, required) {
			t.Fatalf("generated client metadata missing %s", required)
		}
	}
}

func TestE2ESmokeDefinitionsCoverRequiredAuthScenarios(t *testing.T) {
	root := repoRoot(t)
	smokePath := filepath.Join(root, "scripts/launch/smoke.ts")
	smokeBytes, err := os.ReadFile(smokePath)
	if err != nil {
		t.Fatalf("read smoke harness: %v", err)
	}
	smokeText := string(smokeBytes)
	if !strings.Contains(smokeText, "auth-e2e") || !strings.Contains(smokeText, "v2-026.auth-e2e-smoke.v1") {
		t.Fatalf("smoke harness does not register V2-026 auth-e2e mode")
	}
	for _, scenario := range testfixtures.E2ESmokeCases() {
		if !strings.Contains(smokeText, scenario.Scenario) {
			t.Fatalf("smoke harness missing scenario %s", scenario.Scenario)
		}
		if scenario.RequiredProblemCode != "" && !strings.Contains(smokeText, scenario.RequiredProblemCode) {
			t.Fatalf("smoke harness missing problem code %s for %s", scenario.RequiredProblemCode, scenario.Scenario)
		}
		if scenario.RequiredAuditEvent != "" && !strings.Contains(smokeText, scenario.RequiredAuditEvent) {
			t.Fatalf("smoke harness missing audit event %s for %s", scenario.RequiredAuditEvent, scenario.Scenario)
		}
	}
}

func TestInvalidClientAnalyticsFixtureExercisesRawValueRejection(t *testing.T) {
	root := repoRoot(t)
	path := filepath.Join(root, "packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json")
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read invalid client analytics fixture: %v", err)
	}
	var fixture struct {
		SchemaVersion string `json:"schema_version"`
		SpecID        string `json:"spec_id"`
		InvalidEvents []struct {
			Name           string         `json:"name"`
			AnalyticsEvent string         `json:"analytics_event"`
			Payload        map[string]any `json:"payload"`
			ExpectedError  string         `json:"expected_error"`
		} `json:"invalid_events"`
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatalf("parse invalid client analytics fixture: %v", err)
	}
	if fixture.SchemaVersion != "v2-026-client-analytics.invalid.v1" || fixture.SpecID != "V2-026" {
		t.Fatalf("fixture identity = %s/%s", fixture.SchemaVersion, fixture.SpecID)
	}
	stableCodes := map[string]bool{}
	for _, code := range readAuthProblemFixture(t, filepath.Join(root, "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json")).Codes {
		stableCodes[code.Code] = true
	}
	events := map[string]bool{}
	for _, event := range fixture.InvalidEvents {
		if event.Name == "" || event.AnalyticsEvent == "" || event.ExpectedError == "" || len(event.Payload) == 0 {
			t.Fatalf("invalid analytics event incomplete: %#v", event)
		}
		rejection := rejectInvalidClientAnalyticsPayload(event.Payload, stableCodes)
		if rejection == "" {
			t.Fatalf("%s payload was not rejected: %#v", event.Name, event.Payload)
		}
		if rejection != event.ExpectedError {
			t.Fatalf("%s rejection = %s, want %s", event.Name, rejection, event.ExpectedError)
		}
		events[event.Name] = true
	}
	for _, securityCase := range testfixtures.ClientSecurityCases() {
		if !events[securityCase.Name] {
			t.Fatalf("invalid analytics fixture missing %s", securityCase.Name)
		}
	}
}

func TestClientSecurityCasesAreBackedByExecutableRepoGate(t *testing.T) {
	root := repoRoot(t)
	gatePath := filepath.Join(root, "scripts/repo/api-gate.ts")
	gateTestPath := filepath.Join(root, "scripts/repo/api-gate.test.mjs")
	gateText := readText(t, gatePath)
	gateTestText := readText(t, gateTestPath)
	for _, required := range []string{
		"API-LINT-V2-026-CLIENT-ANALYTICS-REJECTION",
		"collectV2026ClientAnalyticsRejectionFindings",
		"rejectV2026ClientAnalyticsPayload",
	} {
		if !strings.Contains(gateText, required) {
			t.Fatalf("repo API gate missing executable client security hook %s", required)
		}
	}
	for _, required := range []string{
		"V2-026 auth surface checks reject invalid client analytics payloads with raw auth values",
		"V2-026 auth surface checks fail when invalid client analytics fixture stops exercising rejection",
	} {
		if !strings.Contains(gateTestText, required) {
			t.Fatalf("repo API gate tests missing executable client security case %q", required)
		}
	}
	expectedErrors := clientSecurityExpectedErrors()
	for _, securityCase := range testfixtures.ClientSecurityCases() {
		expectedError, ok := expectedErrors[securityCase.Name]
		if !ok {
			t.Fatalf("client security case %s has no repo-gate expected rejection", securityCase.Name)
		}
		for _, required := range []string{securityCase.Name, securityCase.RejectedRawField, expectedError} {
			if !strings.Contains(gateText, required) {
				t.Fatalf("repo API gate missing %s for client security case %s", required, securityCase.Name)
			}
		}
	}
}

func rejectInvalidClientAnalyticsPayload(payload map[string]any, stableCodes map[string]bool) string {
	return rejectInvalidClientAnalyticsValue(payload, stableCodes)
}

func rejectInvalidClientAnalyticsValue(value any, stableCodes map[string]bool) string {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			switch key {
			case "step_up_token":
				return "raw_step_up_token_disallowed"
			case "queued_step_up_token":
				return "offline_high_risk_queue_disallowed"
			case "phone_number":
				return "raw_phone_disallowed"
			case "raw_device_secret":
				return "raw_device_secret_disallowed"
			case "raw_otp", "otp", "otp_code", "verification_code":
				return "raw_otp_disallowed"
			case "target_id":
				return "raw_target_id_disallowed"
			case "nonce", "challenge_nonce":
				return "raw_nonce_disallowed"
			case "webauthn_payload":
				return "raw_webauthn_payload_disallowed"
			case "full_ip", "ip_address", "raw_ip":
				return "full_ip_disallowed"
			case "unknown_problem_code":
				code, _ := child.(string)
				if code == "" || !stableCodes[code] {
					return "unknown_auth_problem_code_requires_upgrade"
				}
			}
			if rejection := rejectInvalidClientAnalyticsValue(child, stableCodes); rejection != "" {
				return rejection
			}
		}
	case []any:
		for _, child := range typed {
			if rejection := rejectInvalidClientAnalyticsValue(child, stableCodes); rejection != "" {
				return rejection
			}
		}
	}
	return ""
}

func clientSecurityExpectedErrors() map[string]string {
	return map[string]string{
		"secure_storage_only":                    "raw_step_up_token_disallowed",
		"local_cache_raw_phone_rejection":        "raw_phone_disallowed",
		"old_runtime_typed_upgrade_error":        "unknown_auth_problem_code_requires_upgrade",
		"same_device_continuation_after_restart": "raw_device_secret_disallowed",
		"offline_high_risk_queue_denial":         "offline_high_risk_queue_disallowed",
	}
}

type authProblemFixture struct {
	Codes []struct {
		Code string `json:"code"`
	} `json:"codes"`
}

func readAuthProblemFixture(t *testing.T, path string) authProblemFixture {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read auth problem fixture: %v", err)
	}
	var fixture authProblemFixture
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatalf("parse auth problem fixture: %v", err)
	}
	if len(fixture.Codes) == 0 {
		t.Fatalf("auth problem fixture has no codes")
	}
	return fixture
}

func collectAuthStepUpTestFunctions(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read authstepup test dir: %v", err)
	}
	functions := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			fn, ok := node.(*ast.FuncDecl)
			if !ok || fn.Name == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				return true
			}
			functions[fn.Name.Name] = path
			return true
		})
	}
	if len(functions) == 0 {
		t.Fatalf("no authstepup tests discovered in %s", dir)
	}
	return functions
}

func readText(t *testing.T, path string) string {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(body)
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	for {
		if exists(filepath.Join(wd, "packages/api-contracts")) && exists(filepath.Join(wd, "scripts/launch/smoke.ts")) {
			return wd
		}
		parent := filepath.Dir(wd)
		if parent == wd {
			t.Fatalf("could not locate repository root from %s", wd)
		}
		wd = parent
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
