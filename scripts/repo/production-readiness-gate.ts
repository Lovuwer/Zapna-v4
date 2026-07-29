import { execFile } from "node:child_process";
import { createHash } from "node:crypto";
import { access, lstat, mkdir, readdir, readFile, rename, rm, stat, writeFile } from "node:fs/promises";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import process from "node:process";
import { promisify } from "node:util";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { exactObjectKeys, verifyDetachedEd25519Manifest } from "../../tools/gate-runner/src/trusted-evidence.mjs";
import { validateV2033ImportKindFixtureLedger } from "./observability-gate.ts";
import { REQUIRED_V2_004_VERIFICATION_COMMANDS, REQUIRED_V2_024_VERIFICATION_COMMANDS, REQUIRED_V2_026_VERIFICATION_COMMANDS, REQUIRED_V2_029_VERIFICATION_COMMANDS, REQUIRED_V2_032_VERIFICATION_COMMANDS, REQUIRED_V2_033_COMPATIBILITY_COMMANDS, REQUIRED_V2_033_COMPATIBILITY_PRE_PACKET_COMMANDS, REQUIRED_V2_050_VERIFICATION_COMMANDS, entriesForRequiredCommands, formatEvidenceMarkdown, validateNoV2026SensitiveEvidence, validateVerificationEvidence } from "./production-readiness-evidence.ts";

const execFileAsync = promisify(execFile);

const DEFAULT_REVIEWERS = ["production-readiness-lead", "security-privacy", "sre-release", "api-generated-client", "mobile-release"];
const V2_004_REVIEWERS = ["production-readiness-lead", "security-privacy", "sre-release", "client-platform", "commerce-platform"];
const V2_004_CANDIDATE = "v2-004-staging-candidate-001";
const V2_004_EVIDENCE_DIR = "docs/release/production-readiness/v2-004/evidence";
const V2_004_DASHBOARD_SMOKE_PATH = `${V2_004_EVIDENCE_DIR}/smoke.req_v2_004_dashboard_001.dashboard.json`;
const V2_004_ROLLBACK_SMOKE_PATH = `${V2_004_EVIDENCE_DIR}/smoke.req_v2_004_rollback_001.rollback.json`;
const V2_004_ROLLBACK_DRILL_PATH = `${V2_004_EVIDENCE_DIR}/rollback-drill.${V2_004_CANDIDATE}.json`;
const V2_004_RELEASE_MANIFEST_PATH = `${V2_004_EVIDENCE_DIR}/release-manifest.${V2_004_CANDIDATE}.json`;
const V2_004_ROLLBACK_POINTER_PATH = `${V2_004_EVIDENCE_DIR}/rollback-pointer.${V2_004_CANDIDATE}.json`;
const V2_004_CHECKOUT_STAMP_CARRIER_PATHS = [
  V2_004_EVIDENCE_DIR,
  "docs/release/production-readiness/v2-004/reviewer-packet.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-api-generated-client-review.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-client-platform-review.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-commerce-platform-review.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-production-readiness-lead-review.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md",
  "docs/release/production-readiness/v2-004/reviews/v2-004-sre-release-review.md",
];
const V2_004_REQUIRED_ARTIFACT_COMMAND_MARKERS = [
  "repo:observability",
  "launch:smoke -- --spec V2-004",
  "repo:release-dry-run -- --spec V2-004",
];
const V2_004_REQUIRED_ROLLBACK_CONTROLS = [
  "api.route_registration.enabled_operation_ids",
  "api.generated_client.publication_state",
  "api.openapi.exposure_policy",
  "api.rate_limit_policy_version",
  "api.webhook_dispatch_enabled.razorpay",
];
const V2_004_REQUIRED_PRESERVED_EVIDENCE = [
  "api_audit_log",
  "idempotency_record",
  "api_webhook_receipt",
  "api_rate_limit_policy",
];
const V2_026_REVIEWERS = ["v2-026-independent-production-readiness-review"];
const V2_024_REVIEWERS = ["v2-024-independent-production-readiness-review"];
const V2_024_EVIDENCE_DIR = "docs/release/production-readiness/v2-024/evidence";
const V2_024_REVIEWER_VERDICT_PATH = "docs/release/production-readiness/v2-024/reviews/v2-024-independent-production-readiness-review.md";
const V2_024_CHECKOUT_STAMP_CARRIER_PATHS = [
  "artifacts/security",
  V2_024_EVIDENCE_DIR,
  V2_024_REVIEWER_VERDICT_PATH,
  "docs/release/production-readiness/v2-024/reviewer-packet.md",
  "docs/release/production-readiness/v2-024/reviews",
];
const V2_024_CHECKOUT_STAMP_CONTENT_PATHS = [];
const V2_024_GATE_EVIDENCE = [
  { code: "V2-024-DB-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/db-migration-check.json`, gate: "db:migration:check", command: "corepack pnpm db:migration:check --report json --spec V2-024" },
  { code: "V2-024-API-LINT-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/api-lint.json`, gate: "api:lint", command: "corepack pnpm api:lint --report json --spec V2-024" },
  { code: "V2-024-API-DRIFT-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/api-check-drift.json`, gate: "api:check-drift", command: "corepack pnpm api:check-drift --report json --spec V2-024" },
  { code: "V2-024-API-COMPAT-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/api-compat.json`, gate: "api:compat", command: "corepack pnpm api:compat --report json --spec V2-024" },
  { code: "V2-024-OBSERVABILITY-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/observability-gate.json`, gate: "repo:observability", command: "corepack pnpm repo:observability -- --spec V2-024 --report json" },
  { code: "V2-024-SECURITY-EVIDENCE", path: `${V2_024_EVIDENCE_DIR}/security-gate.json`, gate: "repo:security", command: "corepack pnpm repo:security -- --spec V2-024 --report json" },
];
const V2_024_REQUIRED_GATE_CHECK_CODES = new Map([
  ["db:migration:check", ["DRIFT-DB-V2-024-CATALOG-TABLES", "DRIFT-DB-V2-024-CATALOG-RLS", "DRIFT-DB-V2-024-MONEY-QUANTITY", "DRIFT-DB-V2-024-LISTING-MRP", "DRIFT-DB-V2-024-PUBLISHED-PRICE", "DRIFT-DB-V2-024-PUBLISH-LEDGER", "DRIFT-DB-V2-024-PUBLISH-APPROVAL-EVIDENCE", "DRIFT-DB-V2-024-CATALOG-INDEXES"]],
  ["api:lint", ["API-LINT-V2-024-ROUTES", "API-LINT-V2-024-PROBLEM-CODES", "API-LINT-V2-024-IDEMPOTENCY", "API-LINT-V2-024-PAISE-QUANTITY", "API-LINT-V2-024-GENERATED-CLIENT", "API-LINT-V2-024-GUARD-REGISTRY", "API-LINT-V2-024-LEGACY-GUARD-REFERENCE", "API-LINT-V2-024-FORBIDDEN-SCOPE"]],
  ["api:check-drift", ["DRIFT-OPENAPI-SNAPSHOT", "DRIFT-OPENAPI-LEGACY-ALIAS", "DRIFT-OPENAPI-COMPAT-ALIAS", "DRIFT-API-CLIENT", "DRIFT-API-MANIFEST"]],
  ["api:compat", ["DRIFT-API-COMPAT", "DRIFT-OLD-CLIENT-COMPAT-FIXTURES"]],
  ["repo:observability", [...Array(7).fill("OBS-V2-024-METRIC"), ...Array(7).fill("OBS-V2-024-RUNTIME-METRIC"), "OBS-V2-024-BOUNDED-LABELS"]],
  ["repo:security", Array(10).fill("V2-001-POLICY-SECURITY-SCANNER")],
]);
const V2_024_SECURITY_ARTIFACT_PATHS = [
  "artifacts/security/gitleaks.json",
  "artifacts/security/osv-scanner.json",
  "artifacts/security/pnpm-audit.json",
  "artifacts/security/license-policy.json",
  "artifacts/security/syft.cyclonedx.json",
  "artifacts/security/grype.json",
  "artifacts/security/gosec.json",
  "artifacts/security/actionlint.json",
  "artifacts/security/zizmor.json",
];
const V2_024_SENSITIVE_EVIDENCE_KEY_PATTERN = /(?:^|_)(?:raw(?:_body|_source|_row|_rows)?|source_rows?|object_key|signed_url|prompt|provider_(?:response|payload)|support_(?:note|text)|address|idempotency_key(?!_hash(?:$|_))|payment(?:_data)?)(?:$|_)/i;
const V2_024_SENSITIVE_EVIDENCE_VALUE_PATTERNS = [
  { label: "email address", pattern: /\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b/i },
  { label: "signed URL", pattern: /https?:\/\/\S+[?&](?:X-Amz-Signature|X-Goog-Signature|signature|token|expires)=/i },
  { label: "object storage locator", pattern: /\b(?:s3|gs|azure):\/\/[^\s]+/i },
];
const V2_024_PACKET_PATTERNS = [
  /Phase 1 one-store canonical catalog contract and evidence only/i,
  /catalog\.published_reads\.enabled/,
  /catalog\.publish_apply\.enabled/,
  /catalog\.ordering\.enabled/,
  /catalog\.operator_visibility\.enabled/,
  /catalog\.emergency_pause_new_orders/,
  /publish_test\.go/,
  /snapshot_test\.go/,
  /visibility_test\.go/,
  /read_handlers_test\.go/,
  /BLOCK_NOT_PRODUCTION_READY/,
];
const V2_024_FIXTURE_REQUIREMENTS = [
  {
    path: "services/core/internal/catalog/publish_test.go",
    patterns: [/TestCatalogPublishAppliesRowsLedgerAndSafeAudit/, /repair_required/],
  },
  {
    path: "services/core/internal/catalog/snapshot_test.go",
    patterns: [/TestSnapshotHTTPHandlerReturnsAuthoritativePublishedCatalogSnapshot/, /TestSnapshotHTTPHandlerRejectsUnsafePublishedFacts/],
  },
  {
    path: "services/core/internal/catalog/visibility_test.go",
    patterns: [/TestVisibilityHTTPHandlerAppliesNarrowOverlaysAndWritesSafeAudit/, /TestVisibilityHTTPHandlerRollsBackMutationWhenAuditUnavailable/],
  },
  {
    path: "services/core/internal/catalog/read_handlers_test.go",
    patterns: [/TestCatalogReadListingsUsePublishedRowsPricePaiseStockAndSignedCursor/, /TestCatalogReadListingDetailClassifiesMissesAndReturnsSafeSourceRefs/],
  },
];
const V2_032_REVIEWERS = ["v2-032-independent-production-readiness-review"];
const V2_050_REVIEWERS = ["security-privacy", "sre-release", "api-contract-client", "mobile-platform", "support-admin", "production-readiness-lead"];
const V2_026_CANDIDATE = "v2-026-staging-candidate-001";
const V2_026_EVIDENCE_DIR = "docs/release/production-readiness/v2-026/evidence";
const V2_026_CHECKOUT_STAMP_CARRIER_PATHS = [
  `${V2_026_EVIDENCE_DIR}/verification-commands.json`,
  "docs/release/production-readiness/v2-026/reviewer-packet.md",
  "docs/release/production-readiness/v2-026/reviews/v2-026-independent-production-readiness-review.md",
];
const V2_026_PROVIDER_OUTAGE_COMPONENTS = [
  "otp_provider",
  "number_intelligence",
  "twilio_whatsapp",
  "kratos",
  "audit_writer",
  "redis",
  "kms",
];
const V2_026_ROLLBACK_ACTIONS = [
  "auth.account_delete",
  "auth.payment_method_delete",
  "auth.payout_config_update",
];
const V2_026_AUTH_E2E_SCENARIOS = [
  "customer_login",
  "phone_timing_parity",
  "account_deletion_fresh_proof",
  "payment_method_target_mismatch",
  "payout_config_second_approver",
  "staff_compliance_query",
  "recycled_number_support_review",
  "support_recovery_rollback",
];
const V2_026_RATE_LIMIT_CAPACITY_CODES = [
  "V2-026-RATE-LIMIT-CAPACITY-PROVENANCE",
  "V2-026-RATE-LIMIT-CAPACITY-OTP",
  "V2-026-RATE-LIMIT-CAPACITY-CHALLENGE",
  "V2-026-RATE-LIMIT-CAPACITY-ADAPTER",
];
const V2_026_REQUIRED_SECURITY_CHECK_CODES = [
  "SEC-V2-026-NO-RAW-OTP",
  "SEC-V2-026-NO-RAW-TOKEN",
  "SEC-V2-026-NO-RAW-PHONE",
  "SEC-V2-026-NO-FULL-IP",
  "SEC-V2-026-NO-RAW-KRATOS-SESSION",
  "SEC-V2-026-NO-REFRESH-TOKEN",
  "SEC-V2-026-NO-BEARER-TOKEN",
  "SEC-V2-026-NO-COOKIES",
  "SEC-V2-026-NO-WEBAUTHN-PAYLOAD",
  "SEC-V2-026-NO-TOTP-SECRET",
  "SEC-V2-026-NO-PROVIDER-SECRET",
  "SEC-V2-026-NO-PRIVATE-KEY",
  "SEC-V2-026-NO-FULL-ADDRESS",
  "SEC-V2-026-NO-PROVIDER-PAYLOAD",
  "SEC-V2-026-NO-REQUEST-RESPONSE-BODY",
];
const V2_026_PROVIDER_OUTAGE_QUERIES = new Map([
  ["otp_provider", 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))'],
  ["number_intelligence", 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))'],
  ["twilio_whatsapp", 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))'],
  ["kratos", 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))'],
  ["audit_writer", "sum(increase(auth_audit_write_failure_total[5m]))"],
  ["redis", 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))'],
  ["kms", 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))'],
]);
const V2_026_ROLLBACK_ACTION_KEYS = new Map([
  ["auth.account_delete", "account_delete"],
  ["auth.payment_method_delete", "payment_method_remove"],
  ["auth.payout_config_update", "payout_config_change"],
]);
const V2_050_CANDIDATE = "v2-050-staging-candidate-001";
const V2_050_EVIDENCE_DIR = "docs/release/production-readiness/v2-050/evidence";
const V2_050_REQUIRED_ROLLBACK_CONTROLS = [
  "api.route_deprecation_rollback",
  "api.route_sunset_rollback",
  "api.mobile_policy_rollback",
  "api.force_upgrade_rollback",
  "api.eas_update_revert",
  "api.eas_update_republish",
  "api.eas_rollout_decision_rollback_evidence",
  "api.generated_client_rollback",
];
const V2_050_REQUIRED_PRESERVED_EVIDENCE = [
  "api_route_version",
  "api_audit_log",
  "api_compatibility_observation",
  "eas_rollout_decision",
  "api_generated_client_artifact",
];
const V2_050_REQUIRED_GENERATED_CLIENT_ARTIFACTS = [
  "packages/api-client-ts/openapi-client-manifest.json",
  "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
  "packages/api-client-ts/src/generated/core.ts",
];
const V2_050_REQUIRED_OWNER_SIGNOFFS = ["api_platform_owner", "release_owner"];
const V2_050_REQUIRED_EAS_SURFACES = [
  "customer/android",
  "customer/ios",
  "picker/android",
  "picker/ios",
  "rider/android",
  "rider/ios",
];
const V2_032_EVIDENCE_DIR = "docs/release/production-readiness/v2-032/evidence";
const V2_032_REVIEWER_VERDICT_PATH = "docs/release/production-readiness/v2-032/reviewer-verdict.md";
const V2_032_ROLLBACK_DRILL_PATH = "docs/release/production-readiness/v2-032/rollback-drill.md";
const V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH = "docs/release/production-readiness/v2-032/forbidden-scope-checklist.md";
const V2_032_CHECKOUT_STAMP_CARRIER_PATHS = [
  V2_032_EVIDENCE_DIR,
  V2_032_REVIEWER_VERDICT_PATH,
  V2_032_ROLLBACK_DRILL_PATH,
  V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH,
  "docs/release/production-readiness/v2-032/reviewer-packet.md",
  "docs/release/production-readiness/v2-032/reviews",
];
const V2_032_CHECKOUT_STAMP_CONTENT_PATHS = [
  V2_032_ROLLBACK_DRILL_PATH,
  V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH,
  "docs/release/production-readiness/v2-032/reviews",
];
const V2_032_GATE_EVIDENCE = {
  guardrail: `${V2_032_EVIDENCE_DIR}/source-truth-guardrail.json`,
  flow: `${V2_032_EVIDENCE_DIR}/source-truth-flow.json`,
  forbiddenScope: `${V2_032_EVIDENCE_DIR}/source-truth-forbidden-scope.json`,
  dbMigration: `${V2_032_EVIDENCE_DIR}/db-migration-check.json`,
  apiLint: `${V2_032_EVIDENCE_DIR}/api-lint.json`,
  apiCheckDrift: `${V2_032_EVIDENCE_DIR}/api-check-drift.json`,
  apiCompat: `${V2_032_EVIDENCE_DIR}/api-compat.json`,
  observability: `${V2_032_EVIDENCE_DIR}/observability-gate.json`,
  security: `${V2_032_EVIDENCE_DIR}/security-gate.json`,
};
const V2_032_PACKET_PATTERNS = [
  /source[- ]truth guardrail/i,
  /source_truth\.guardrail_checks\.enabled/,
  /source_truth\.import_emergency_pause/,
  /source_truth\.diagnostics\.enabled/,
  /checkout\/order creation uses V2-024 published records only/i,
  /V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval/i,
  /forbidden-scope-checklist\.md/i,
  /rollback-drill\.md/i,
  /reviewer-verdict\.md/i,
];
const V2_032_ROLLBACK_PATTERNS = [
  /source_truth\.guardrail_checks\.enabled/,
  /source_truth\.diagnostics\.enabled/,
  /existing.*guardrail.*event|guardrail.*event.*history/i,
  /published.*read/i,
  /audit/i,
  /support/i,
  /repair/i,
  /unsafe.*(?:upload|parse|map|approve|apply|import|publish|order)|(?:upload|parse|map|approve|apply|import|publish|order).*unsafe/i,
];
const V2_032_FORBIDDEN_SCOPE_PATTERNS = [
  /live POS\/ERP|live ERP\/POS/i,
  /local-agent/i,
  /Frappe\/ERPNext\/POSNext|Frappe[\s\S]*ERPNext[\s\S]*POSNext/i,
  /connector marketplace/i,
  /POS writeback/i,
  /object-lock/i,
  /AI direct[- ]publish/i,
];

export const REQUIRED_V2_033_VERIFICATION_COMMANDS = [
  "corepack enable",
  "corepack pnpm install --frozen-lockfile",
  'Push-Location services/core; go test ./internal/importparser ./internal/db ./internal/jobs ./internal/api ./internal/httpserver -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
  'node --test --test-name-pattern="current V2-033 manifest inventory and exhaustive reparsing" tools/gate-runner/src/sql-contract/sql-contract.test.mjs',
  "node --test --test-concurrency=1 tools/gate-runner/src/sql-contract/sql-contract.test.mjs",
  'node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-033"',
  "corepack pnpm db:migration:check --report json --spec V2-033",
  'Push-Location services/core; go test -tags=integration ./internal/db -run "TestV2033ImportParser(RLS|Privileges|RawExecutor|Maintenance)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }',
  "corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json",
  "corepack pnpm api:lint --report json --spec V2-033",
  "corepack pnpm api:generate --report json --spec V2-033",
  "corepack pnpm api:check-drift --report json --spec V2-033",
  "corepack pnpm api:compat --report json --spec V2-033",
  "corepack pnpm repo:observability -- --spec V2-033 --report json",
  "corepack pnpm repo:security -- --spec V2-033 --report json",
  "corepack pnpm repo:typecheck --report json",
  "corepack pnpm repo:test:unit --report json",
  "corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001",
  "corepack pnpm production-readiness:pack -- --spec V2-033 --out docs/release/production-readiness/v2-033/reviewer-packet.md",
  "corepack pnpm repo:production-ready -- --spec V2-033 --packet docs/release/production-readiness/v2-033/reviewer-packet.md --report json",
];
export { REQUIRED_V2_033_COMPATIBILITY_COMMANDS };
const V2_033_DIR = "docs/release/production-readiness/v2-033";
const V2_033_EVIDENCE_DIR = `${V2_033_DIR}/evidence`;
const V2_033_REVIEWERS = ["v2-033-independent-production-readiness-review"];
const V2_033_VERIFICATION_PATH = `${V2_033_DIR}/verification-commands.json`;
const V2_033_FINAL_REVIEW_PATH = `${V2_033_DIR}/reviews/21-production-readiness/review.md`;
const V2_033_COMPATIBILITY_FINAL_REVIEW_PATH = `${V2_033_DIR}/reviews/32-import-kind-final/review.md`;
const V2_033_COMPATIBILITY_VERDICT_PATH = `${V2_033_DIR}/reviews/32-import-kind-final/verdict.json`;
const V2_033_FIXTURE_LEDGER_PATH = `${V2_033_DIR}/import-kind-fixture-ledger.json`;
const V2_033_ROLLBACK_DRILL_PATH = `${V2_033_DIR}/rollback-drill.md`;
const V2_033_ROLLBACK_SMOKE_PATH = `${V2_033_EVIDENCE_DIR}/smoke.req_v2_033_rollback_001.parser-rollback.json`;
const V2_033_GATE_EVIDENCE = {
  observability: `${V2_033_EVIDENCE_DIR}/observability-gate.json`,
  security: `${V2_033_EVIDENCE_DIR}/security-gate.json`,
  forbidden: `${V2_033_EVIDENCE_DIR}/source-truth-forbidden-scope.json`,
};
export const V2_033_GATE_PROFILES = {
  observability: {
    gate: "repo:observability",
    owner: "Platform/SRE",
    commandParts: ["observability-gate.ts", "--spec V2-033", "--report json"],
    checkCounts: {
      "OBS-V2-033-ALERT-COVERAGE": 1,
      "OBS-V2-033-ALERT-RUNBOOK": 1,
      "OBS-V2-033-BOUNDED-LABELS": 1,
      "OBS-V2-033-BOUNDED-LABEL-VALUES": 1,
      "OBS-V2-033-DASHBOARD-METRIC": 8,
      "OBS-V2-033-DESCRIPTOR": 8,
      "OBS-V2-033-FIXTURE-LEDGER": 1,
      "OBS-V2-033-IMPORT-KIND": 1,
      "OBS-V2-033-PRIVACY": 1,
      "OBS-V2-033-RAW-INVARIANT-CALLSITE": 1,
      "OBS-V2-033-ROW-RESULTS": 1,
      "OBS-V2-033-RUNBOOK": 1,
      "OBS-V2-033-RUN-LIFECYCLE": 1,
      "OBS-V2-033-RUNTIME-CALLSITE": 8,
    },
  },
  security: {
    gate: "repo:security",
    owner: "Security",
    commandParts: ["security-cli.mjs", "--spec V2-033", "--report json"],
    checkCounts: {
      "V2-001-POLICY-ARTIFACT-SCRUBBER": 1,
      "V2-001-POLICY-SECURITY-CONFIG": 19,
      "V2-001-POLICY-SECURITY-SCANNER": 10,
      "V2-001-POLICY-SUPPRESSION-SCHEMA": 5,
    },
  },
  forbidden: {
    gate: "source-truth:forbidden-scope",
    owner: "Platform/SRE",
    commandParts: ["source-truth-forbidden-scope-gate.ts", "--spec V2-033", "--report json"],
    checkCounts: {
      "SOURCE-TRUTH-V2-033-FORBIDDEN-SCOPE": 74,
      "SOURCE-TRUTH-V2-033-INVALID-FIXTURE": 1,
      "SOURCE-TRUTH-V2-033-SCAN-SURFACE": 1,
    },
  },
};
const V2_033_INTEGRATION_EVIDENCE_PATH = `${V2_033_DIR}/reviews/v2-029-integration/finding-resolution.json`;
const V2_033_HISTORICAL_REQUIRED_SLICE_REVIEWS = [
  `${V2_033_DIR}/reviews/01d-raw-privileges/review.md`,
  `${V2_033_DIR}/reviews/01h-sql-contract/review.md`,
  `${V2_033_DIR}/reviews/02-schema-umbrella/review.md`,
  `${V2_033_DIR}/reviews/02b-current-source-verifier/review.md`,
  `${V2_033_DIR}/reviews/03-domain/review.md`,
  `${V2_033_DIR}/reviews/05-csv/review.md`,
  `${V2_033_DIR}/reviews/07-xlsx/review.md`,
  `${V2_033_DIR}/reviews/09-parse-start/review.md`,
  `${V2_033_DIR}/reviews/11-worker/review.md`,
  `${V2_033_DIR}/reviews/13-read-apis/review.md`,
  `${V2_033_DIR}/reviews/15-handoffs/review.md`,
  `${V2_033_DIR}/reviews/17-contracts/review.md`,
  `${V2_033_DIR}/reviews/19-operations/review.md`,
];
const V2_033_REQUIRED_SLICE_REVIEWS = [
  ...V2_033_HISTORICAL_REQUIRED_SLICE_REVIEWS,
  `${V2_033_DIR}/reviews/23-import-kind-template/review.md`,
  `${V2_033_DIR}/reviews/25-import-kind-persistence/review.md`,
  `${V2_033_DIR}/reviews/26-import-kind-runtime/review.md`,
  `${V2_033_DIR}/reviews/28-import-kind-contracts/review.md`,
  `${V2_033_DIR}/reviews/30-import-kind-evidence/review.md`,
];
const V2_033_HISTORICAL_REVIEW_GROUPS = {
  "RLS-ATOMICITY": [
    `${V2_033_DIR}/reviews/02-schema-umbrella/review.md`,
    `${V2_033_DIR}/reviews/11-worker/review.md`,
  ],
  "XLSX-SAFETY": [
    `${V2_033_DIR}/reviews/07-xlsx/review.md`,
  ],
  "API-CONTRACTS": [
    `${V2_033_DIR}/reviews/17-contracts/review.md`,
  ],
  PRIVACY: [
    `${V2_033_DIR}/reviews/15-handoffs/review.md`,
    `${V2_033_DIR}/reviews/19-operations/review.md`,
  ],
};
const V2_033_REVIEW_GROUPS = {
  "RLS-ATOMICITY": [
    ...V2_033_HISTORICAL_REVIEW_GROUPS["RLS-ATOMICITY"],
    `${V2_033_DIR}/reviews/25-import-kind-persistence/review.md`,
    `${V2_033_DIR}/reviews/26-import-kind-runtime/review.md`,
  ],
  "XLSX-SAFETY": [
    ...V2_033_HISTORICAL_REVIEW_GROUPS["XLSX-SAFETY"],
    `${V2_033_DIR}/reviews/23-import-kind-template/review.md`,
  ],
  "API-CONTRACTS": [
    ...V2_033_HISTORICAL_REVIEW_GROUPS["API-CONTRACTS"],
    `${V2_033_DIR}/reviews/28-import-kind-contracts/review.md`,
  ],
  PRIVACY: [
    ...V2_033_HISTORICAL_REVIEW_GROUPS.PRIVACY,
    `${V2_033_DIR}/reviews/30-import-kind-evidence/review.md`,
  ],
};
const V2_033_COMPATIBILITY_REVIEW_PATHS = [
  `${V2_033_DIR}/reviews/23-import-kind-template/review.md`,
  `${V2_033_DIR}/reviews/25-import-kind-persistence/review.md`,
  `${V2_033_DIR}/reviews/26-import-kind-runtime/review.md`,
  `${V2_033_DIR}/reviews/28-import-kind-contracts/review.md`,
  `${V2_033_DIR}/reviews/30-import-kind-evidence/review.md`,
];
const V2_033_COMPATIBILITY_PRODUCTION_ONLY_CODES = new Set([
  "V2-033-PILOT-CSV",
  "V2-033-PILOT-XLSX",
  "V2-033-V2-029-PRODUCTION-READINESS",
  "V2-033-V2-004-ROLE-PROVISIONING",
  "V2-033-ROLLBACK",
  "V2-033-FINAL-ATTESTATION",
]);
const V2_033_CHECKOUT_STAMP_CARRIER_PATHS = [
  V2_033_EVIDENCE_DIR,
  V2_033_VERIFICATION_PATH,
  V2_033_FINAL_REVIEW_PATH,
  V2_033_ROLLBACK_DRILL_PATH,
  `${V2_033_DIR}/reviewer-packet.md`,
  `${V2_033_DIR}/reviews`,
];

export function evaluateProductionReadiness({ reviews, requiredReviewers = DEFAULT_REVIEWERS }) {
  const blockers = [];
  const reviewByName = new Map(reviews.map((review) => [review.reviewer, review]));
  for (const reviewer of requiredReviewers) {
    const review = reviewByName.get(reviewer);
    if (!review) {
      blockers.push(`${reviewer}: review missing`);
      continue;
    }
    if (review.verdict !== "APPROVE_PRODUCTION_READY") {
      for (const blocker of review.blockers.length > 0 ? review.blockers : ["reviewer blocked production readiness"]) {
        blockers.push(`${reviewer}: ${blocker}`);
      }
    }
  }
  return {
    verdict: blockers.length === 0 ? "APPROVE_PRODUCTION_READY" : "BLOCK_NOT_PRODUCTION_READY",
    blockers,
  };
}

export function buildProductionReadinessChecks(result, { spec = "V2-001", packetPath } = {}) {
  const reviewPath = `docs/release/production-readiness/${spec.toLowerCase()}/reviews`;
  const paths = packetPath ? [reviewPath, packetPath] : [reviewPath];
  if (result.blockers.length === 0) {
    return [
      {
        code: "EVIDENCE-PRODUCTION-READINESS-REVIEW",
        status: "pass",
        message: "All required independent reviewers approved.",
        owner: "Release",
        action: "No action required.",
        paths,
      },
    ];
  }
  return result.blockers.map((blocker) => ({
    code: "EVIDENCE-PRODUCTION-READINESS-REVIEW",
    status: "fail",
    message: blocker,
    owner: "Release",
    action: "Resolve reviewer blocker and rerun affected review.",
    paths,
  }));
}

export async function evaluateV2029PreReview({ root = process.cwd(), packet, ledger }) {
  const pack = await import("./production-readiness-pack.ts");
  const commandValidation = validateVerificationEvidence(ledger?.verification_commands ?? [], REQUIRED_V2_029_VERIFICATION_COMMANDS);
  if (!commandValidation.ok) {
    const problems = [
      ...commandValidation.missing_commands.map((command) => `missing command: ${command}`),
      ...commandValidation.invalid_entries.flatMap((entry) => entry.problems.map((problem) => `${entry.command}: ${problem}`)),
    ];
    throw new Error(`V2-029 pre-review command evidence failed: ${problems.join("; ")}`);
  }
  if (!ledger?.verification_evidence_source?.path || !ledger?.verification_evidence_source?.sha256 || !ledger?.verification_evidence_source?.verified_commit_sha) {
    throw new Error("V2-029 pre-review requires the exact committed S0 verification evidence source identity.");
  }
  for (const entry of ledger.verification_commands) {
    if (entry.reviewed_implementation_sha !== ledger.verification_evidence_source.verified_commit_sha) {
      throw new Error(`V2-029 pre-review command evidence is stale for reviewed implementation: ${entry.command}`);
    }
  }
  const verified = await pack.verifyV2029ImmutableArtifacts(v2029PackOptions(ledger), { packet, ledger });
  if (!verified.ok) throw new Error(`V2-029 pre-review immutable binding failed: ${verified.errors.join("; ")}`);
  return {
    schema_version: "v2-029-pre-review-output.v1",
    spec_id: "V2-029",
    phase: "pre-review",
    status: "pass",
    target_sha: ledger.target_sha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    packet_sha256: pack.sha256CanonicalJson(packet),
    ledger_sha256: pack.sha256CanonicalJson(ledger),
    checks: [
      { code: "V2-029-EXACT-GIT-TREE-PACKET", status: "pass" },
      { code: "V2-029-COMPLETE-MANIFEST", status: "pass", count: ledger.manifest.length },
      { code: "V2-029-GOVERNING-INPUTS", status: "pass", count: ledger.governing_inputs.length },
      { code: "V2-029-REGISTERED-COMMAND-EVIDENCE", status: "pass", count: ledger.verification_commands.length },
    ],
  };

  function v2029PackOptions(value) {
    return {
      root,
      targetSha: value.target_sha,
      baseSha: value.base_sha,
      reviewedSha: value.reviewed_implementation_sha,
      evidencePath: value.verification_evidence_source?.path,
    };
  }
}

export async function evaluateV2029Final({ root = process.cwd(), packet, ledger, preReview, verdict, evaluationHeadSha, trustedReviewAttestation, trustedReviewMetadata } = {}) {
  const pack = await import("./production-readiness-pack.ts");
  const expectedPreReview = await evaluateV2029PreReview({ root, packet, ledger });
  if (pack.sha256CanonicalJson(preReview) !== pack.sha256CanonicalJson(expectedPreReview)) {
    throw new Error("V2-029 final evaluation pre-review binding is stale or changed.");
  }
  const requiredBindings = {
    schema_version: "v2-029-production-readiness-verdict.v1",
    spec_id: "V2-029",
    target_sha: ledger.target_sha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    packet_sha256: pack.sha256CanonicalJson(packet),
    ledger_sha256: pack.sha256CanonicalJson(ledger),
    pre_review_output_sha256: pack.sha256CanonicalJson(preReview),
  };
  for (const [key, expected] of Object.entries(requiredBindings)) {
    if (verdict?.[key] !== expected) throw new Error(`V2-029 verdict binding mismatch for ${key}.`);
  }
  if (!new Set(["APPROVE_PRODUCTION_READY", "BLOCK_NOT_PRODUCTION_READY"]).has(verdict?.verdict)) {
    throw new Error("V2-029 verdict must use an allowed exact production-readiness verdict.");
  }
  const head = evaluationHeadSha ?? (await v2029Git(root, ["rev-parse", "HEAD"])).trim();
  await v2029RequireLineage(root, ledger.target_sha, ledger.reviewed_implementation_sha, head);
  if (head === ledger.reviewed_implementation_sha) {
    throw new Error("V2-029 final evaluation cannot bypass the S1 review-artifact commit.");
  }
  await v2029RequireDirectParent(root, head, ledger.reviewed_implementation_sha, "S0 -> S1 review-artifact");
  const reviewDelta = await v2029ChangedPaths(root, ledger.reviewed_implementation_sha, head);
  const disallowed = reviewDelta.filter((path) => !v2029ReviewDeltaAllowed(path));
  const requiredReviewPaths = [
    "docs/release/production-readiness/v2-029/reviewer-packet.md",
    "docs/release/production-readiness/v2-029/verification-commands.json",
    "docs/release/production-readiness/v2-029/pre-review-output.json",
    "docs/release/production-readiness/v2-029/independent-review.md",
    "docs/release/production-readiness/v2-029/production-readiness-verdict.json",
    "docs/release/production-readiness/v2-029/plan-09-verification.md",
  ];
  const missing = requiredReviewPaths.filter((path) => !reviewDelta.includes(path));
  if (disallowed.length > 0 || missing.length > 0) {
    throw new Error(`V2-029 S1 review-artifact allowlist failed; disallowed=${disallowed.join(",")} missing=${missing.join(",")}`);
  }
  for (const [path, value] of [
    [requiredReviewPaths[0], packet],
    [requiredReviewPaths[1], ledger],
    [requiredReviewPaths[2], preReview],
    [requiredReviewPaths[4], verdict],
  ]) {
    const committed = JSON.parse(await v2029Git(root, ["show", `${head}:${path}`]));
    if (pack.sha256CanonicalJson(committed) !== pack.sha256CanonicalJson(value)) {
      throw new Error(`V2-029 S1 committed review artifact is stale or changed: ${path}`);
    }
  }
  const independentReviewPath = requiredReviewPaths[3];
  const independentReview = await v2029Git(root, ["show", `${head}:${independentReviewPath}`]);
  const attestation = trustedReviewAttestation;
  const attestationMetadata = trustedReviewMetadata;
  const reviewBindings = new Map(independentReview.split(/\r?\n/).slice(1).map((line) => {
    const separator = line.indexOf(":");
    return separator > 0 ? [line.slice(0, separator).trim(), line.slice(separator + 1).trim()] : [line, ""];
  }));
  const producerApiMetadata = attestationMetadata?.producer_api_metadata;
  const reviewerSubject = v2029GithubSubject(producerApiMetadata?.review?.author);
  const implementationOwnerSubject = v2029GithubSubject(producerApiMetadata?.pull_request?.author);
  const expectedIndependenceAttestation = "independent reviewer separate from implementation owner";
  const expectedReviewBindings = new Map([
    ["Target SHA", ledger.target_sha],
    ["Base SHA", ledger.base_sha],
    ["Reviewed Implementation SHA", ledger.reviewed_implementation_sha],
    ["Packet SHA-256", requiredBindings.packet_sha256],
    ["Ledger SHA-256", requiredBindings.ledger_sha256],
    ["Pre-Review Output SHA-256", requiredBindings.pre_review_output_sha256],
    ["Independence Attestation", expectedIndependenceAttestation],
    ["Scope", "security privacy tenant isolation idempotency ownership failure behavior operations rollback forbidden scope"],
    ["Trusted Review Source", "github-protected-independent-review"],
    ["Reviewer Subject", reviewerSubject],
    ["Implementation Owner Subject", implementationOwnerSubject],
    ["Review Run ID", attestation.review_run_id],
    ["Pull Request Number", String(attestation.pull_request_number)],
    ["GitHub Review ID", String(attestation.review_id)],
  ]);
  const firstLine = independentReview.split(/\r?\n/, 1)[0]?.trim();
  const reviewer = reviewBindings.get("Reviewer");
  if (firstLine !== verdict.verdict || !reviewer || reviewer === "implementation-owner") {
    throw new Error("V2-029 S1 independent review is not substantive or does not carry the exact verdict/reviewer identity.");
  }
  for (const [key, expected] of expectedReviewBindings) {
    if (reviewBindings.get(key) !== expected) throw new Error(`V2-029 S1 independent review binding mismatch for ${key}.`);
  }
  const expectedAttestation = {
    schema_version: "v2-029-trusted-review-attestation.v2",
    source: "github-protected-independent-review",
    repository: "Lovuwer/Zapna-v4",
    repository_id: producerApiMetadata?.repository?.id,
    pull_request_number: producerApiMetadata?.pull_request?.number,
    target_sha: ledger.target_sha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    packet_sha256: requiredBindings.packet_sha256,
    ledger_sha256: requiredBindings.ledger_sha256,
    pre_review_output_sha256: requiredBindings.pre_review_output_sha256,
    verdict: verdict.verdict,
    review_id: producerApiMetadata?.review?.id,
    github_review_body_sha256: producerApiMetadata?.review?.body_sha256,
    independent_review_sha256: pack.sha256CanonicalJson(independentReview),
    reviewer_subject: reviewerSubject,
    implementation_owner_subject: implementationOwnerSubject,
    protected_environment: "v2-029-independent-review",
    workflow_path: ".github/workflows/v2-029-independent-review.yml",
    workflow_ref: producerApiMetadata?.workflow?.ref,
    workflow_sha: producerApiMetadata?.workflow?.sha,
    workflow_blob_oid: producerApiMetadata?.workflow?.blob_oid,
    workflow_content_sha256: producerApiMetadata?.workflow?.content_sha256,
    review_run_id: attestation.review_run_id,
    review_run_attempt: producerApiMetadata?.workflow?.run_attempt,
    artifact_name: `v2-029-independent-review-${ledger.reviewed_implementation_sha}`,
    api_metadata_sha256: pack.sha256CanonicalJson(producerApiMetadata),
  };
  if (!/^\d+$/.test(attestation.review_run_id ?? "")
    || !reviewerSubject || !implementationOwnerSubject
    || reviewer !== reviewerSubject
    || reviewerSubject === implementationOwnerSubject
    || pack.sha256CanonicalJson(attestation) !== pack.sha256CanonicalJson(expectedAttestation)) {
    throw new Error("V2-029 trusted external review attestation is invalid or self-approved.");
  }
  const expectedProducerApiMetadata = {
    schema_version: "v2-029-independent-review-api-metadata.v1",
    source: "github-api-protected-independent-review",
    repository: { id: attestation.repository_id, full_name: "Lovuwer/Zapna-v4" },
    pull_request: {
      number: attestation.pull_request_number,
      url: `https://github.com/Lovuwer/Zapna-v4/pull/${attestation.pull_request_number}`,
      author: producerApiMetadata?.pull_request?.author,
      head_sha: ledger.reviewed_implementation_sha,
      head_repository: "Lovuwer/Zapna-v4",
      base_sha: ledger.target_sha,
      base_ref: "main",
      base_repository: "Lovuwer/Zapna-v4",
      merge_base_sha: ledger.base_sha,
    },
    review: {
      id: attestation.review_id,
      url: `https://github.com/Lovuwer/Zapna-v4/pull/${attestation.pull_request_number}#pullrequestreview-${attestation.review_id}`,
      author: producerApiMetadata?.review?.author,
      commit_id: ledger.reviewed_implementation_sha,
      state: verdict.verdict === "APPROVE_PRODUCTION_READY" ? "APPROVED" : "CHANGES_REQUESTED",
      submitted_at: producerApiMetadata?.review?.submitted_at,
      verdict: verdict.verdict,
      body_sha256: attestation.github_review_body_sha256,
    },
    actor: producerApiMetadata?.review?.author,
    protected_environment: {
      name: "v2-029-independent-review",
      required_reviewer_rule_count: producerApiMetadata?.protected_environment?.required_reviewer_rule_count,
    },
    workflow: {
      path: ".github/workflows/v2-029-independent-review.yml",
      ref: attestation.workflow_ref,
      sha: attestation.workflow_sha,
      blob_oid: attestation.workflow_blob_oid,
      content_sha256: attestation.workflow_content_sha256,
      run_id: attestation.review_run_id,
      run_attempt: attestation.review_run_attempt,
      event_name: "workflow_dispatch",
      artifact_name: attestation.artifact_name,
    },
  };
  if (!validISOTimestamp(producerApiMetadata?.review?.submitted_at)
    || Number(producerApiMetadata?.protected_environment?.required_reviewer_rule_count) < 1
    || attestation.workflow_ref !== "Lovuwer/Zapna-v4/.github/workflows/v2-029-independent-review.yml@refs/heads/main"
    || !/^[a-f0-9]{40}$/.test(attestation.workflow_sha ?? "")
    || !/^[a-f0-9]{40}$/.test(attestation.workflow_blob_oid ?? "")
    || !/^sha256:[a-f0-9]{64}$/.test(attestation.workflow_content_sha256 ?? "")
    || pack.sha256CanonicalJson(producerApiMetadata) !== pack.sha256CanonicalJson(expectedProducerApiMetadata)) {
    throw new Error("V2-029 downloaded GitHub API review/owner/protected-workflow metadata is invalid.");
  }
  const expectedAttestationMetadata = {
    schema_version: "v2-029-trusted-review-metadata.v2",
    verification_source: "github-api-attestation-protected-workflow",
    repository: "Lovuwer/Zapna-v4",
    workflow_path: ".github/workflows/v2-029-independent-review.yml",
    review_run_id: attestation.review_run_id,
    review_run_attempt: attestation.review_run_attempt,
    review_artifact_id: attestationMetadata?.review_artifact_id,
    artifact_name: attestation.artifact_name,
    run_head_sha: attestation.workflow_sha,
    trusted_default_branch: "main",
    trusted_workflow_sha: attestation.workflow_sha,
    trusted_workflow_blob_oid: attestation.workflow_blob_oid,
    trusted_workflow_content_sha256: attestation.workflow_content_sha256,
    pull_request_number: attestation.pull_request_number,
    review_id: attestation.review_id,
    verdict: attestation.verdict,
    producer_api_metadata: producerApiMetadata,
    producer_api_metadata_sha256: pack.sha256CanonicalJson(producerApiMetadata),
    attestation_sha256: pack.sha256CanonicalJson(attestation),
  };
  if (!/^\d+$/.test(attestationMetadata?.review_artifact_id ?? "")
    || pack.sha256CanonicalJson(attestationMetadata) !== pack.sha256CanonicalJson(expectedAttestationMetadata)) {
    throw new Error("V2-029 external review metadata/API/signature/provenance verification is missing or invalid.");
  }
  if (verdict.reviewer !== reviewer || verdict.independence_attestation !== expectedIndependenceAttestation
    || verdict.independent_review_sha256 !== pack.sha256CanonicalJson(independentReview)
    || verdict.trusted_review_attestation_sha256 !== pack.sha256CanonicalJson(attestation)
    || verdict.trusted_review_metadata_sha256 !== pack.sha256CanonicalJson(attestationMetadata)
    || verdict.review_run_id !== attestation.review_run_id || verdict.review_artifact_id !== attestationMetadata.review_artifact_id) {
    throw new Error("V2-029 verdict is not bound to the exact substantive independent review artifact.");
  }
  const s1Plan09Evidence = await v2029Git(root, ["show", `${head}:docs/release/production-readiness/v2-029/plan-09-verification.md`]);
  const s1EvidenceFields = v2029ColonFields(s1Plan09Evidence);
  const expectedS1Fields = new Map([
    ["schema_version", "v2-029-plan-09-verification.v1"],
    ["target_sha", ledger.target_sha], ["base_sha", ledger.base_sha],
    ["reviewed_implementation_sha", ledger.reviewed_implementation_sha],
    ["packet_sha256", requiredBindings.packet_sha256], ["ledger_sha256", requiredBindings.ledger_sha256],
    ["pre_review_output_sha256", requiredBindings.pre_review_output_sha256],
    ["reviewer", verdict.reviewer], ["verdict", verdict.verdict],
    ["independent_review_sha256", pack.sha256CanonicalJson(independentReview)],
    ["trusted_review_attestation_sha256", pack.sha256CanonicalJson(attestation)],
    ["trusted_review_metadata_sha256", pack.sha256CanonicalJson(attestationMetadata)],
    ["review_run_id", attestation.review_run_id], ["review_artifact_id", attestationMetadata.review_artifact_id],
    ["pre_review_command", "repo:production-ready --spec V2-029 --phase pre-review"],
    ["pre_review_exit_code", "0"],
  ]);
  if (!s1Plan09Evidence.split(/\r?\n/).includes("## Independent Review Evidence")
    || s1Plan09Evidence.includes("## Final Evaluation Evidence")) {
    throw new Error("V2-029 S1 Plan09 evidence must contain only the substantive independent-review section.");
  }
  for (const [key, expected] of expectedS1Fields) {
    if (s1EvidenceFields.get(key) !== expected) throw new Error(`V2-029 S1 Plan09 evidence field mismatch for ${key}.`);
  }
  const blockers = s1EvidenceFields.get("blockers");
  if (!blockers || (verdict.verdict === "APPROVE_PRODUCTION_READY" ? blockers !== "none" : blockers === "none")) {
    throw new Error("V2-029 S1 Plan09 evidence blockers do not match the exact verdict.");
  }
  return {
    schema_version: "v2-029-final-evaluation.v1",
    spec_id: "V2-029",
    phase: "final",
    mode: "evaluate",
    status: verdict.verdict === "APPROVE_PRODUCTION_READY" ? "pass" : "fail",
    verdict: verdict.verdict,
    target_sha: ledger.target_sha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    evaluation_head_sha: head,
    packet_sha256: requiredBindings.packet_sha256,
    ledger_sha256: requiredBindings.ledger_sha256,
    pre_review_output_sha256: requiredBindings.pre_review_output_sha256,
    verdict_sha256: pack.sha256CanonicalJson(verdict),
  };
}

export async function validateV2029Final({ root = process.cwd(), packet, ledger, preReview, verdict, evaluation, pairSha, resultSha, eventBaseSha, configuredTargetTipSha, trustedReviewAttestation, trustedReviewMetadata } = {}) {
  const pack = await import("./production-readiness-pack.ts");
  if (!eventBaseSha || eventBaseSha !== ledger.target_sha) throw new Error("V2-029 PR event base SHA drifted from frozen T0.");
  if (!configuredTargetTipSha || configuredTargetTipSha !== ledger.target_sha) throw new Error("V2-029 configured target branch current tip drifted from frozen T0.");
  const expectedEvaluation = await evaluateV2029Final({ root, packet, ledger, preReview, verdict, evaluationHeadSha: pairSha, trustedReviewAttestation, trustedReviewMetadata });
  if (pack.sha256CanonicalJson(evaluation) !== pack.sha256CanonicalJson(expectedEvaluation)) {
    throw new Error("V2-029 final evaluation artifact binding is stale or changed.");
  }
  const head = resultSha ?? (await v2029Git(root, ["rev-parse", "HEAD"])).trim();
  await v2029RequireDirectParent(root, pairSha, ledger.reviewed_implementation_sha, "S0 -> S1 packet-pair");
  await v2029RequireDirectParent(root, head, pairSha, "S1 -> S2 result");
  const reviewDelta = await v2029ChangedPaths(root, ledger.reviewed_implementation_sha, pairSha);
  const disallowedReview = reviewDelta.filter((path) => !v2029ReviewDeltaAllowed(path));
  if (disallowedReview.length > 0) throw new Error(`V2-029 S0 -> S1 review delta violates the allowlist: ${disallowedReview.join(", ")}`);
  const resultDelta = await v2029ChangedPaths(root, pairSha, head);
  const disallowed = resultDelta.filter((path) => !v2029FinalDeltaAllowed(path));
  if (disallowed.length > 0) throw new Error(`V2-029 final result delta violates the allowlist: ${disallowed.join(", ")}`);
  const evaluationPath = "docs/release/production-readiness/v2-029/final-gate-evaluation.json";
  if (!resultDelta.includes(evaluationPath)) throw new Error("V2-029 exact S2 must commit final-gate-evaluation.json.");
  let committedEvaluation;
  try {
    committedEvaluation = JSON.parse(await v2029Git(root, ["show", `${head}:${evaluationPath}`]));
  } catch (error) {
    throw new Error(`V2-029 exact S2 final-gate evaluation is missing or malformed: ${error.message}`);
  }
  if (pack.sha256CanonicalJson(committedEvaluation) !== pack.sha256CanonicalJson(evaluation)) {
    throw new Error("V2-029 exact S2 final-gate evaluation content/hash does not match the evaluated artifact.");
  }
  const plan09EvidencePath = "docs/release/production-readiness/v2-029/plan-09-verification.md";
  if (!resultDelta.includes(plan09EvidencePath)) throw new Error("V2-029 exact S2 must commit substantive plan-09 verification evidence.");
  const plan09Evidence = await v2029Git(root, ["show", `${head}:${plan09EvidencePath}`]);
  const s1Plan09Evidence = await v2029Git(root, ["show", `${pairSha}:${plan09EvidencePath}`]);
  const expectedAppendPrefix = `${s1Plan09Evidence.replace(/\s+$/, "")}\n\n## Final Evaluation Evidence\n`;
  if (!plan09Evidence.replace(/\r\n/g, "\n").startsWith(expectedAppendPrefix.replace(/\r\n/g, "\n"))) {
    throw new Error("V2-029 S2 Plan09 evidence must append final evaluation fields without deleting or replacing S1 review evidence.");
  }
  if (!plan09Evidence.split(/\r?\n/).includes("## Final Evaluation Evidence")) {
    throw new Error("V2-029 S2 plan-09 evidence is missing the required final evaluation section.");
  }
  const evidenceFields = v2029ColonFields(plan09Evidence);
  const expectedEvidenceFields = new Map([
    ["schema_version", "v2-029-plan-09-verification.v1"],
    ["target_sha", ledger.target_sha],
    ["base_sha", ledger.base_sha],
    ["reviewed_implementation_sha", ledger.reviewed_implementation_sha],
    ["review_artifact_sha", pairSha],
    ["packet_sha256", pack.sha256CanonicalJson(packet)],
    ["ledger_sha256", pack.sha256CanonicalJson(ledger)],
    ["pre_review_output_sha256", pack.sha256CanonicalJson(preReview)],
    ["evaluation_sha256", pack.sha256CanonicalJson(evaluation)],
    ["reviewer", verdict.reviewer],
    ["verdict", verdict.verdict],
    ["command", "repo:production-ready --spec V2-029 --phase final --mode evaluate"],
    ["exit_code", evaluation.status === "pass" ? "0" : "1"],
  ]);
  for (const [key, expected] of expectedEvidenceFields) {
    if (evidenceFields.get(key) !== expected) throw new Error(`V2-029 S2 plan-09 evidence field mismatch for ${key}.`);
  }
  for (const statusPath of [
    "docs/plans/V2-029/V2-029-00-plan-index.md",
    "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md",
  ]) {
    if (resultDelta.includes(statusPath)) await v2029RequireCheckboxOnlyDelta(root, pairSha, head, statusPath);
  }
  if (evaluation.evaluation_head_sha !== pairSha) throw new Error("V2-029 evaluation does not bind the exact S1 pair SHA.");
  const planIndex = await v2029Git(root, ["show", `${head}:docs/plans/V2-029/V2-029-00-plan-index.md`]);
  if (!/^- \[ \] V2-029 production ready for the declared scope:/m.test(planIndex)) {
    throw new Error("V2-029 production-ready status must remain unchecked at exact S2 validation.");
  }
  return {
    schema_version: "v2-029-final-validation.v1",
    spec_id: "V2-029",
    phase: "final",
    mode: "validate",
    status: evaluation.status,
    verdict: evaluation.verdict,
    target_sha: ledger.target_sha,
    event_base_sha: eventBaseSha,
    configured_target_tip_sha: configuredTargetTipSha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    pair_sha: pairSha,
    result_sha: head,
    packet_sha256: pack.sha256CanonicalJson(packet),
    ledger_sha256: pack.sha256CanonicalJson(ledger),
    pre_review_output_sha256: pack.sha256CanonicalJson(preReview),
    verdict_sha256: pack.sha256CanonicalJson(verdict),
    evaluation_sha256: pack.sha256CanonicalJson(evaluation),
  };
}

export async function validateV2029StatusConfirmation({ root = process.cwd(), packet, ledger, preReview, verdict, evaluation, pairSha, resultSha, s2Validation, s2CommandMetadata, statusSha, eventBaseSha, configuredTargetTipSha, trustedReviewAttestation, trustedReviewMetadata } = {}) {
  const pack = await import("./production-readiness-pack.ts");
  if (verdict?.verdict !== "APPROVE_PRODUCTION_READY" || evaluation?.status !== "pass") {
    throw new Error("V2-029 S3 status confirmation requires an approving verdict and zero S2 evaluation.");
  }
  const expectedS2 = await validateV2029Final({ root, packet, ledger, preReview, verdict, evaluation, pairSha, resultSha, eventBaseSha, configuredTargetTipSha, trustedReviewAttestation, trustedReviewMetadata });
  if (pack.sha256CanonicalJson(s2Validation) !== pack.sha256CanonicalJson(expectedS2)) {
    throw new Error("V2-029 immutable exact-S2 validation artifact is missing, stale, or changed.");
  }
  const expectedCommandMetadata = {
    schema_version: "v2-029-final-validation-command.v1",
    command: "repo:production-ready --spec V2-029 --phase final --mode validate",
    exit_code: 0,
    target_sha: ledger.target_sha,
    event_base_sha: eventBaseSha,
    configured_target_tip_sha: configuredTargetTipSha,
    result_sha: resultSha,
  };
  if (pack.sha256CanonicalJson(s2CommandMetadata) !== pack.sha256CanonicalJson(expectedCommandMetadata)) {
    throw new Error("V2-029 immutable exact-S2 command/exit metadata is missing, stale, or invalid.");
  }
  const head = statusSha ?? (await v2029Git(root, ["rev-parse", "HEAD"])).trim();
  await v2029RequireDirectParent(root, head, resultSha, "S2 -> S3 status confirmation");
  const delta = await v2029ChangedPaths(root, resultSha, head);
  const indexPath = "docs/plans/V2-029/V2-029-00-plan-index.md";
  if (JSON.stringify(delta) !== JSON.stringify([indexPath])) {
    throw new Error(`V2-029 S2 -> S3 status delta may change only the plan index; found: ${delta.join(", ")}`);
  }
  const before = await v2029Git(root, ["show", `${resultSha}:${indexPath}`]);
  const after = await v2029Git(root, ["show", `${head}:${indexPath}`]);
  const unchecked = /^- \[ \] V2-029 production ready for the declared scope:/m;
  const checked = /^- \[x\] V2-029 production ready for the declared scope:/m;
  const pointer = `- S2 validation artifact: v2-029-final-gate-validation-${resultSha}`;
  if (!unchecked.test(before) || !checked.test(after) || !after.split(/\r?\n/).includes(pointer)) {
    throw new Error("V2-029 S3 must check only the production-ready row and record the exact immutable S2 artifact pointer.");
  }
  const normalizedAfter = after
    .replace(checked, (line) => line.replace("[x]", "[ ]"))
    .split(/\r?\n/)
    .filter((line) => line !== pointer)
    .join("\n")
    .replace(/\n+$/, "\n");
  const normalizedBefore = before.replace(/\r\n/g, "\n").replace(/\n+$/, "\n");
  if (normalizedAfter !== normalizedBefore) {
    throw new Error("V2-029 S2 -> S3 plan-index content exceeds the status checkbox and artifact-pointer allowlist.");
  }
  return {
    schema_version: "v2-029-status-confirmation-validation.v1",
    spec_id: "V2-029",
    phase: "final",
    mode: "validate",
    status: "pass",
    verdict: verdict.verdict,
    target_sha: ledger.target_sha,
    base_sha: ledger.base_sha,
    reviewed_implementation_sha: ledger.reviewed_implementation_sha,
    review_artifact_sha: pairSha,
    result_sha: resultSha,
    status_sha: head,
    s2_validation_sha256: pack.sha256CanonicalJson(s2Validation),
    s2_command_metadata_sha256: pack.sha256CanonicalJson(s2CommandMetadata),
  };
}

async function v2029RequireLineage(root, targetSha, reviewedSha, headSha) {
  const mergeBase = (await v2029Git(root, ["merge-base", targetSha, reviewedSha])).trim();
  if (mergeBase !== targetSha) throw new Error("V2-029 target/base lineage drifted before final evaluation.");
  for (const [ancestor, descendant, label] of [[targetSha, reviewedSha, "T0 -> S0"], [reviewedSha, headSha, "S0 -> current head"]]) {
    try {
      await v2029Git(root, ["merge-base", "--is-ancestor", ancestor, descendant]);
    } catch {
      throw new Error(`V2-029 ${label} lineage is not ancestral.`);
    }
  }
}

async function v2029RequireDirectParent(root, commit, expectedParent, label) {
  const parents = (await v2029Git(root, ["rev-list", "--parents", "-n", "1", commit])).trim().split(/\s+/).slice(1);
  if (parents.length !== 1 || parents[0] !== expectedParent) throw new Error(`V2-029 ${label} must be a direct single-parent lineage.`);
}

async function v2029ChangedPaths(root, fromSha, toSha) {
  const { stdout } = await execFileAsync("git", ["diff", "--name-only", "-z", fromSha, toSha], { cwd: root, encoding: "utf8" });
  return stdout.split("\0").filter(Boolean).map((path) => path.replace(/\\/g, "/")).sort();
}

function v2029FinalDeltaAllowed(path) {
  return path === "docs/release/production-readiness/v2-029/final-gate-evaluation.json"
    || path === "docs/release/production-readiness/v2-029/plan-09-verification.md"
    || path === "docs/plans/V2-029/V2-029-00-plan-index.md"
    || path === "docs/plans/V2-029/V2-029-09-independent-production-readiness-review.md";
}

function v2029ColonFields(content) {
  return new Map(String(content).split(/\r?\n/).map((line) => {
    const separator = line.indexOf(":");
    return separator > 0 ? [line.slice(0, separator).trim(), line.slice(separator + 1).trim()] : [line, ""];
  }));
}

function v2029GithubSubject(user) {
  const login = String(user?.login ?? "").toLowerCase();
  const id = Number(user?.id);
  if (!/^[a-z0-9](?:[a-z0-9-]{0,37}[a-z0-9])?$/.test(login) || !Number.isSafeInteger(id) || id <= 0) {
    return undefined;
  }
  return `github-user:${id}:${login}`;
}

async function v2029RequireCheckboxOnlyDelta(root, beforeSha, afterSha, path) {
  const before = (await v2029Git(root, ["show", `${beforeSha}:${path}`])).replace(/\r\n/g, "\n").split("\n");
  const after = (await v2029Git(root, ["show", `${afterSha}:${path}`])).replace(/\r\n/g, "\n").split("\n");
  if (before.length !== after.length) throw new Error(`V2-029 S2 ${path} status delta is not checkbox-only.`);
  for (let index = 0; index < before.length; index += 1) {
    if (before[index] === after[index]) continue;
    if (!before[index].startsWith("- [ ] ") || after[index] !== before[index].replace("- [ ] ", "- [x] ")) {
      throw new Error(`V2-029 S2 ${path} status delta is not an exact unchecked-to-checked semantic transition.`);
    }
  }
}

function v2029ReviewDeltaAllowed(path) {
  return new Set([
    "docs/release/production-readiness/v2-029/reviewer-packet.md",
    "docs/release/production-readiness/v2-029/verification-commands.json",
    "docs/release/production-readiness/v2-029/pre-review-output.json",
    "docs/release/production-readiness/v2-029/independent-review.md",
    "docs/release/production-readiness/v2-029/production-readiness-verdict.json",
    "docs/release/production-readiness/v2-029/plan-09-verification.md",
  ]).has(path);
}

async function v2029Git(root, args) {
  try {
    const { stdout } = await execFileAsync("git", args, { cwd: root, encoding: "utf8" });
    return stdout;
  } catch (error) {
    throw new Error(`git ${args.join(" ")} failed: ${String(error.stderr ?? error.message).trim()}`);
  }
}

export function selectLatestReviews(reviews) {
  const latestByReviewer = new Map();
  for (const review of reviews) {
    const existing = latestByReviewer.get(review.reviewer);
    if (!existing || (review.mtimeMs ?? 0) >= (existing.mtimeMs ?? 0)) {
      latestByReviewer.set(review.reviewer, review);
    }
  }
  return [...latestByReviewer.values()];
}

export async function loadReviews(root, spec = "V2-001") {
  if (spec === "V2-033") {
    try {
      const path = join(root, V2_033_FINAL_REVIEW_PATH);
      const content = await readFile(path, "utf8");
      const fileStat = await stat(path);
      const reviewer = V2_033_REVIEWERS[0];
      const parsed = parseReviewVerdict(content, { spec, reviewer });
      return [{
        reviewer,
        verdict: parsed.verdict,
        blockers: parsed.blockers,
        file: V2_033_FINAL_REVIEW_PATH,
        mtimeMs: fileStat.mtimeMs,
      }];
    } catch {
      return [];
    }
  }
  if (spec === "V2-032") {
    try {
      const path = join(root, V2_032_REVIEWER_VERDICT_PATH);
      const content = await readFile(path, "utf8");
      const fileStat = await stat(path);
      const reviewer = V2_032_REVIEWERS[0];
      const parsed = parseReviewVerdict(content, { spec, reviewer });
      return [{
        reviewer,
        verdict: parsed.verdict,
        blockers: parsed.blockers,
        file: V2_032_REVIEWER_VERDICT_PATH,
        mtimeMs: fileStat.mtimeMs,
      }];
    } catch {
      return [];
    }
  }
  const reviewDir = join(root, `docs/release/production-readiness/${spec.toLowerCase()}/reviews`);
  let files = [];
  try {
    files = (await readdir(reviewDir)).filter((file) => file.endsWith(".md"));
  } catch {
    return [];
  }
  const reviews = [];
  for (const file of files) {
    const path = join(reviewDir, file);
    const content = await readFile(path, "utf8");
    const fileStat = await stat(path);
    const reviewer = reviewerName(file);
    const parsed = parseReviewVerdict(content, { spec, reviewer });
    const verdict = parsed.verdict;
    const blockers = [
      ...parsed.blockers,
      ...[...content.matchAll(/^- \[P\d+\] (.+)$/gm)].map((match) => match[1]),
    ];
    reviews.push({ reviewer, verdict, blockers, file, mtimeMs: fileStat.mtimeMs });
  }
  return selectLatestReviews(reviews);
}

function parseReviewVerdict(content, { spec = "V2-001", reviewer = "" } = {}) {
  const firstLine = content.split(/\r?\n/, 1)[0]?.trim() ?? "";
  const blockers = [];
  const explicitApprove = firstLine === "APPROVE_PRODUCTION_READY";
  const explicitBlock = firstLine === "BLOCK_NOT_PRODUCTION_READY";
  if (/\bconditional approval\b|\bapproval\s+(?:is|was|remains|would be)\s+conditional\b|\bconditional\s+on\b|\bconditionally approved?\b|\bapproved?\s+if\b|\bapproved?\s+pending\b|\bprovided that\b|\bsubject to\b|\bcontingent on\b/i.test(content)) {
    blockers.push("conditional approval is blocking");
  }
  if (!explicitApprove && !explicitBlock) {
    blockers.push("review verdict must be exact first-line APPROVE_PRODUCTION_READY or BLOCK_NOT_PRODUCTION_READY");
  }
  if (!explicitBlock && content.includes("BLOCK_NOT_PRODUCTION_READY")) {
    blockers.push("review contains blocking verdict token");
  }
  if ((spec === "V2-024" || spec === "V2-032") && (explicitApprove || explicitBlock)) {
    blockers.push(...v2032TrustedReviewAttestationProblems(content, reviewer));
  } else if ((spec === "V2-004" || spec === "V2-026") && explicitApprove) {
    blockers.push(...v2026TrustedReviewAttestationProblems(content, reviewer));
  }
  return {
    verdict: explicitApprove && blockers.length === 0 ? "APPROVE_PRODUCTION_READY" : "BLOCK_NOT_PRODUCTION_READY",
    blockers,
  };
}

function v2026TrustedReviewAttestationProblems(content, reviewer) {
  const problems = [];
  const fields = reviewAttestationFields(content);
  if (fields.get("Reviewer") !== reviewer) {
    problems.push("trusted attestation reviewer must match the review artifact identity");
  }
  if (!nonEmptyString(fields.get("Reviewer Actor"))) {
    problems.push("trusted attestation requires reviewer actor");
  }
  if (!validISOTimestamp(fields.get("Reviewed At"))) {
    problems.push("trusted attestation requires ISO reviewed timestamp");
  }
  if (!/^sha256:[a-f0-9]{64}$/i.test(fields.get("Reviewed Packet SHA256") ?? "")) {
    problems.push("trusted attestation requires reviewed packet SHA-256");
  }
  if (!/^commit_sha=\S+ dirty=(true|false) dirty_paths_sha256=sha256:[a-f0-9]{64} dirty_tree_sha256=sha256:[a-f0-9]{64} dirty_path_count=\d+$/i.test(fields.get("Reviewed Checkout") ?? "")) {
    problems.push("trusted attestation requires reviewed checkout digest");
  }
  const source = fields.get("Review Source") ?? "";
  if (!/^codex_subagent:[0-9a-f-]{36}$/i.test(source) && !/^trusted_independent_review:[A-Za-z0-9._:-]+$/i.test(source)) {
    problems.push("trusted attestation requires trusted independent review source");
  }
  if (!/\bindependent\b/i.test(fields.get("Independence Attestation") ?? "")) {
    problems.push("trusted attestation requires independence attestation");
  }
  return problems;
}

function v2032TrustedReviewAttestationProblems(content, reviewer) {
  const problems = v2026TrustedReviewAttestationProblems(content, reviewer);
  const fields = reviewAttestationFields(content);
  const actor = fields.get("Reviewer Actor") ?? "";
  const packetSha = fields.get("Reviewed Packet SHA256") ?? "";
  const checkout = fields.get("Reviewed Checkout") ?? "";
  const source = fields.get("Review Source") ?? "";
  const attestation = fields.get("Independence Attestation") ?? "";
  if (/\b(?:pending|placeholder|todo|tbd)\b/i.test(actor)) {
    problems.push("trusted attestation reviewer actor cannot be pending or placeholder");
  }
  if (/^sha256:0{64}$/i.test(packetSha)) {
    problems.push("trusted attestation reviewed packet SHA-256 cannot be placeholder");
  }
  if (/\bcommit_sha=local-uncommitted\b/i.test(checkout) || /sha256:0{64}/i.test(checkout)) {
    problems.push("trusted attestation reviewed checkout digest cannot be placeholder");
  }
  if (/\b(?:pending|placeholder|todo|tbd)\b/i.test(source)) {
    problems.push("trusted attestation review source cannot be pending or placeholder");
  }
  if (/\b(?:pending|placeholder|todo|tbd|not yet)\b/i.test(attestation)) {
    problems.push("trusted attestation independence statement cannot be pending or placeholder");
  }
  return problems;
}

function reviewAttestationFields(content) {
  const fields = new Map();
  for (const line of content.split(/\r?\n/)) {
    const match = line.match(/^([A-Z][A-Za-z0-9 ]+):\s*(.+?)\s*$/);
    if (match) {
      fields.set(match[1], match[2]);
    }
  }
  return fields;
}

function reviewerName(file) {
  if (file.includes("api-contract")) return "api-contract-client";
  if (file.includes("mobile-platform")) return "mobile-platform";
  if (file.includes("support-admin")) return "support-admin";
  if (file.includes("security")) return "security-privacy";
  if (file.includes("sre")) return "sre-release";
  if (file.includes("client-platform")) return "client-platform";
  if (file.includes("api")) return "api-generated-client";
  if (file.includes("mobile")) return "mobile-release";
  if (file.includes("commerce")) return "commerce-platform";
  if (file.includes("lead")) return "production-readiness-lead";
  if (file.includes("v2-001-01")) return "production-readiness-lead";
  return file.replace(/\.md$/, "");
}

export function requiredReviewersForSpec(spec) {
  if (spec === "V2-004") return V2_004_REVIEWERS;
  if (spec === "V2-024") return V2_024_REVIEWERS;
  if (spec === "V2-026") return V2_026_REVIEWERS;
  if (spec === "V2-032") return V2_032_REVIEWERS;
  if (spec === "V2-033") return V2_033_REVIEWERS;
  if (spec === "V2-050") return V2_050_REVIEWERS;
  return DEFAULT_REVIEWERS;
}

export async function buildV2004EvidenceChecks(root, {
  packetPath,
  candidate = V2_004_CANDIDATE,
  currentCommit,
  checkoutDirty,
  dirtyPathsHash,
  dirtyTreeHash,
  dirtyPathCount,
} = {}) {
  const verificationPath = `${V2_004_EVIDENCE_DIR}/verification-commands.json`;
  const observabilityGatePath = `${V2_004_EVIDENCE_DIR}/observability-gate.json`;
  const dashboardSmokePath = V2_004_DASHBOARD_SMOKE_PATH;
  const rollbackSmokePath = V2_004_ROLLBACK_SMOKE_PATH;
  const rollbackDrillPath = V2_004_ROLLBACK_DRILL_PATH;
  const manifestPath = V2_004_RELEASE_MANIFEST_PATH;
  const rollbackPointerPath = V2_004_ROLLBACK_POINTER_PATH;

  const verification = await readJsonIfExists(root, verificationPath);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const requiredVerificationEntries = Array.isArray(verificationEntries)
    ? entriesForRequiredCommands(verificationEntries, REQUIRED_V2_004_VERIFICATION_COMMANDS)
    : undefined;
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(requiredVerificationEntries, REQUIRED_V2_004_VERIFICATION_COMMANDS)
    : { ok: false, missing_commands: REQUIRED_V2_004_VERIFICATION_COMMANDS, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const observabilityGate = await readJsonIfExists(root, observabilityGatePath);
  const dashboardSmoke = await readJsonIfExists(root, dashboardSmokePath);
  const rollbackSmoke = await readJsonIfExists(root, rollbackSmokePath);
  const rollbackDrill = await readJsonIfExists(root, rollbackDrillPath);
  const manifest = await readJsonIfExists(root, manifestPath);
  const rollbackPointer = await readJsonIfExists(root, rollbackPointerPath);
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const reviewEvidenceItems = await v2004ReviewEvidenceItems(root);
  const dirtyStatus = await currentGitDirtyStatus(root, V2_004_CHECKOUT_STAMP_CARRIER_PATHS, {
    includeStampCarrierContent: false,
  });
  const checkoutCommit = currentCommit ?? await currentGitCommit(root);
  const effectiveCheckoutDirty = checkoutDirty ?? dirtyStatus.dirty;
  const effectiveDirtyPathsHash = dirtyPathsHash ?? dirtyStatus.hash;
  const effectiveDirtyTreeHash = dirtyTreeHash ?? dirtyStatus.treeHash;
  const effectiveDirtyPathCount = dirtyPathCount ?? dirtyStatus.count;
  const materialEvidenceArtifacts = [
    { path: verificationPath, value: verification },
    { path: observabilityGatePath, value: observabilityGate },
    { path: dashboardSmokePath, value: dashboardSmoke },
    { path: rollbackSmokePath, value: rollbackSmoke },
    { path: rollbackDrillPath, value: rollbackDrill },
    { path: manifestPath, value: manifest },
    { path: rollbackPointerPath, value: rollbackPointer },
  ];
  const rollbackPointerControls = new Set(Array.isArray(rollbackPointer?.controls)
    ? rollbackPointer.controls.map((item) => typeof item === "string" ? item : item.control)
    : []);
  const rollbackDrillControls = new Set(Array.isArray(rollbackDrill?.controls)
    ? rollbackDrill.controls.map((item) => typeof item === "string" ? item : item.control)
    : []);
  const preservedEvidence = new Set([
    ...(Array.isArray(rollbackPointer?.preserved_evidence_tables) ? rollbackPointer.preserved_evidence_tables : []),
    ...(Array.isArray(rollbackDrill?.preserved_evidence_tables) ? rollbackDrill.preserved_evidence_tables : []),
  ]);
  const checkoutEvidenceTrusted = v2004EvidenceMatchesCheckout({
    currentCommit: checkoutCommit,
    checkoutDirty: effectiveCheckoutDirty,
    dirtyPathsHash: effectiveDirtyPathsHash,
    dirtyTreeHash: effectiveDirtyTreeHash,
    dirtyPathCount: effectiveDirtyPathCount,
    verification,
    packetContent,
    materialEvidenceArtifacts,
  });
  const privacyEvidenceItems = [
    ...materialEvidenceArtifacts,
    ...(packetPath ? [{ path: packetPath, value: packetContent }] : []),
    ...reviewEvidenceItems,
  ];
  const privacyProblems = await v2026EvidencePrivacyProblems(root, privacyEvidenceItems, {
    localArtifactPath: v2004LocalEvidenceArtifactPath,
    sensitiveOptions: { allowLoopbackIp: true },
  });
  const commandArtifactsTrusted = v2004VerificationCommandArtifactsTrusted(verificationEntries);
  const dashboardSmokeTrusted = await v2004SmokeTrusted(root, dashboardSmoke, {
    candidate,
    mode: "dashboard",
    requestId: "req_v2_004_dashboard_001",
  });
  const rollbackSmokeTrusted = await v2004SmokeTrusted(root, rollbackSmoke, {
    candidate,
    mode: "rollback",
    requestId: "req_v2_004_rollback_001",
  });
  const rollbackDrillTrusted = await v2004RollbackDrillTrusted(root, rollbackDrill, {
    candidate,
    controls: V2_004_REQUIRED_ROLLBACK_CONTROLS,
  });
  const manifestGatesProduction = v2004ManifestGatesProduction(manifest, candidate);

  const checks = [
    check(checkoutEvidenceTrusted, "V2-004-CURRENT-CHECKOUT-EVIDENCE", "V2-004 evidence is stamped for the reviewed checkout.", "V2-004 evidence must be stamped with the current checkout commit, dirty state, dirty-path hash, dirty-tree hash, and reviewer packet reference.", [packetPath, ...materialEvidenceArtifacts.map((artifact) => artifact.path)].filter(Boolean)),
    check(Array.isArray(verificationEntries) && verificationEntries.length > 0, "V2-004-VERIFICATION-COMMANDS", "V2-004 verification ledger parsed.", "V2-004 verification ledger is missing or invalid.", [verificationPath]),
    check(verificationValidation.ok, "V2-004-VERIFICATION-COMMANDS-COVERAGE", "V2-004 verification ledger covers required commands with passed timestamped entries.", `V2-004 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`, [verificationPath]),
    check(privacyProblems.length === 0, "V2-004-EVIDENCE-PRIVACY", "V2-004 production-readiness evidence contains no raw sensitive values.", `V2-004 production-readiness evidence contains sensitive values: ${privacyProblems.slice(0, 3).join("; ")}`, privacyEvidenceItems.map((item) => item.path).filter(Boolean)),
    check(commandArtifactsTrusted, "V2-004-VERIFICATION-ARTIFACTS", "V2-004 command ledger includes reviewable artifacts for production-readiness gates.", "V2-004 command evidence must include artifact paths for observability, smoke, rollback, release dry-run, and packet commands.", [verificationPath]),
    check(v2004GateEvidencePassed(observabilityGate, "observability-gate"), "V2-004-OBSERVABILITY-GATE", "V2-004 observability gate evidence passed.", "V2-004 observability gate evidence is missing, failed, or contains failed checks.", [observabilityGatePath]),
    check(dashboardSmokeTrusted, "V2-004-STAGING-SMOKE", "V2-004 trusted staging dashboard smoke passed.", "V2-004 trusted staging dashboard smoke proof is missing; fixture/self-attested smoke cannot prove production readiness.", [dashboardSmokePath]),
    check(rollbackSmokeTrusted && rollbackDrillTrusted, "V2-004-ROLLBACK-DRILL", "V2-004 trusted staging rollback drill passed.", "V2-004 rollback drill must be trusted staging evidence with operator, execution, controls, and preserved evidence proof; fixture/self-attested rollback cannot prove production readiness.", [rollbackSmokePath, rollbackDrillPath]),
    check(manifest?.spec_id === "V2-004", "V2-004-RELEASE-MANIFEST", "V2-004 release manifest is present.", "V2-004 release manifest is missing or invalid.", [manifestPath]),
    check(manifestGatesProduction, "V2-004-PRODUCTION-ENABLEMENT-GATED", "V2-004 manifest keeps production enablement gated until real staging proof exists.", "V2-004 manifest must not treat fixture or self-attested evidence as production-ready proof.", [manifestPath]),
    check(rollbackPointer?.spec_id === "V2-004", "V2-004-ROLLBACK-POINTER", "V2-004 rollback pointer is present.", "V2-004 rollback pointer is missing or invalid.", [rollbackPointerPath]),
    check(
      V2_004_REQUIRED_ROLLBACK_CONTROLS.every((control) => rollbackPointerControls.has(control) || rollbackDrillControls.has(control))
        && V2_004_REQUIRED_PRESERVED_EVIDENCE.every((table) => preservedEvidence.has(table)),
      "V2-004-ROLLBACK-PRESERVATION",
      "V2-004 rollback evidence preserves required controls and evidence tables.",
      "V2-004 rollback evidence is missing required controls or preserved evidence tables.",
      [rollbackPointerPath, rollbackDrillPath],
    ),
  ];

  if (packetPath) {
    checks.unshift(check(await pathExists(join(root, packetPath)), "V2-004-REVIEWER-PACKET", "V2-004 reviewer packet exists.", "V2-004 reviewer packet is missing.", [packetPath]));
  }
  return checks;
}

export async function buildV2026EvidenceChecks(root, {
  packetPath,
  candidate = V2_026_CANDIDATE,
  currentCommit,
  checkoutDirty,
  dirtyPathsHash,
  dirtyTreeHash,
  dirtyPathCount,
} = {}) {
  const verificationPath = `${V2_026_EVIDENCE_DIR}/verification-commands.json`;
  const dbGatePath = `${V2_026_EVIDENCE_DIR}/db-gate.json`;
  const apiGatePath = `${V2_026_EVIDENCE_DIR}/api-gate.json`;
  const observabilityGatePath = `${V2_026_EVIDENCE_DIR}/observability-gate.json`;
  const securityGatePath = `${V2_026_EVIDENCE_DIR}/security-gate.json`;
  const authE2EPath = `${V2_026_EVIDENCE_DIR}/auth-e2e.${candidate}.json`;
  const rateLimitCapacityPath = `${V2_026_EVIDENCE_DIR}/rate-limit-capacity.${candidate}.json`;
  const providerOutagePath = `${V2_026_EVIDENCE_DIR}/staging-provider-outage-drill.json`;
  const rollbackDrillPath = `${V2_026_EVIDENCE_DIR}/staging-rollback-drill.json`;

  const verification = await readJsonIfExists(root, verificationPath);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(verificationEntries, REQUIRED_V2_026_VERIFICATION_COMMANDS)
    : { ok: false, missing_commands: REQUIRED_V2_026_VERIFICATION_COMMANDS, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const dbGate = await readJsonIfExists(root, dbGatePath);
  const apiGate = await readJsonIfExists(root, apiGatePath);
  const observabilityGate = await readJsonIfExists(root, observabilityGatePath);
  const securityGate = await readJsonIfExists(root, securityGatePath);
  const authE2E = await readJsonIfExists(root, authE2EPath);
  const rateLimitCapacity = await readJsonIfExists(root, rateLimitCapacityPath);
  const providerOutage = await readJsonIfExists(root, providerOutagePath);
  const rollbackDrill = await readJsonIfExists(root, rollbackDrillPath);
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const dirtyStatus = await currentGitDirtyStatus(root);
  const checkoutCommit = currentCommit ?? await currentGitCommit(root);
  const effectiveCheckoutDirty = checkoutDirty ?? dirtyStatus.dirty;
  const effectiveDirtyPathsHash = dirtyPathsHash ?? dirtyStatus.hash;
  const effectiveDirtyTreeHash = dirtyTreeHash ?? dirtyStatus.treeHash;
  const effectiveDirtyPathCount = dirtyPathCount ?? dirtyStatus.count;
  const materialEvidenceArtifacts = [
    { path: verificationPath, value: verification },
    { path: dbGatePath, value: dbGate },
    { path: apiGatePath, value: apiGate },
    { path: observabilityGatePath, value: observabilityGate },
    { path: securityGatePath, value: securityGate },
    { path: authE2EPath, value: authE2E },
    { path: rateLimitCapacityPath, value: rateLimitCapacity },
    { path: providerOutagePath, value: providerOutage },
    { path: rollbackDrillPath, value: rollbackDrill },
  ];

  const privacyProblems = await v2026EvidencePrivacyProblems(root, materialEvidenceArtifacts);
  const verificationArtifactsTrusted = Array.isArray(verificationEntries)
    ? await v2026VerificationArtifactsConsistent(root, verificationEntries)
    : false;
  const checkoutEvidenceTrusted = v2026EvidenceMatchesCheckout({
    currentCommit: checkoutCommit,
    checkoutDirty: effectiveCheckoutDirty,
    dirtyPathsHash: effectiveDirtyPathsHash,
    dirtyTreeHash: effectiveDirtyTreeHash,
    dirtyPathCount: effectiveDirtyPathCount,
    verification,
    packetContent,
  });
  const authE2ETrusted = v2026AuthE2ESmokePassed(authE2E, candidate);
  const rateLimitCapacityTrusted = v2026RateLimitCapacityPassed(rateLimitCapacity, candidate);
  const providerOutageTrusted = await v2026ProviderOutageDrillPassed(root, providerOutage, candidate);
  const rollbackDrillTrusted = await v2026RollbackDrillPassed(root, rollbackDrill, candidate);
  const checks = [
    check(checkoutEvidenceTrusted, "V2-026-CURRENT-CHECKOUT-EVIDENCE", "V2-026 evidence is stamped for the reviewed checkout.", "V2-026 evidence must be stamped with the current checkout commit, dirty state, dirty-path hash, dirty-tree hash, and reviewer packet reference.", [packetPath, ...materialEvidenceArtifacts.map((artifact) => artifact.path)].filter(Boolean)),
    check(Array.isArray(verificationEntries) && verificationEntries.length > 0, "V2-026-VERIFICATION-COMMANDS", "V2-026 verification ledger parsed.", "V2-026 verification ledger is missing or invalid.", [verificationPath]),
    check(verificationValidation.ok, "V2-026-VERIFICATION-COMMANDS-COVERAGE", "V2-026 verification ledger covers required commands with passed timestamped entries.", `V2-026 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`, [verificationPath]),
    check(verificationArtifactsTrusted, "V2-026-VERIFICATION-ARTIFACTS", "V2-026 verification artifacts are parseable and passed.", "V2-026 verification artifacts must exist and agree with passed ledger entries.", [verificationPath]),
    check(v2026GateEvidencePassed(dbGate, "db-gate"), "V2-026-DB-GATE", "V2-026 DB gate evidence passed.", "V2-026 DB gate evidence is missing, failed, or contains failed checks.", [dbGatePath]),
    check(v2026GateEvidencePassed(apiGate, "api-gate"), "V2-026-API-GATE", "V2-026 API gate evidence passed.", "V2-026 API gate evidence is missing, failed, or contains failed checks.", [apiGatePath]),
    check(v2026GateEvidencePassed(observabilityGate, "observability-gate"), "V2-026-OBSERVABILITY-GATE", "V2-026 observability gate evidence passed.", "V2-026 observability gate evidence is missing, failed, or contains failed checks.", [observabilityGatePath]),
    check(v2026SecurityGateEvidencePassed(securityGate), "V2-026-SECURITY-GATE", "V2-026 security gate evidence passed with required privacy coverage.", "V2-026 security gate evidence is missing, failed, lacks required privacy checks, or contains failed checks.", [securityGatePath]),
    check(privacyProblems.length === 0, "V2-026-EVIDENCE-PRIVACY", "V2-026 release evidence contains no raw sensitive values.", `V2-026 release evidence contains sensitive values: ${privacyProblems.slice(0, 3).join("; ")}`, materialEvidenceArtifacts.map((artifact) => artifact.path)),
    check(authE2ETrusted, "V2-026-AUTH-E2E-SMOKE", "V2-026 auth E2E staging smoke passed.", "V2-026 auth E2E smoke must prove every required auth scenario passed against staging.", [authE2EPath]),
    check(rateLimitCapacityTrusted, "V2-026-RATE-LIMIT-CAPACITY", "V2-026 rate-limit capacity staging drill passed.", "V2-026 rate-limit capacity drill must pass OTP, challenge, and identity-adapter threshold checks.", [rateLimitCapacityPath]),
    check(providerOutageTrusted, "V2-026-PROVIDER-OUTAGE-DRILL", "V2-026 provider outage staging drill passed.", "V2-026 provider outage drill must cover OTP provider, number-intelligence, Twilio WhatsApp, Kratos, audit writer, Redis, and KMS fail-closed behavior with trusted staging artifact content.", [providerOutagePath]),
    check(rollbackDrillTrusted, "V2-026-ROLLBACK-DRILL", "V2-026 rollback staging drill passed.", "V2-026 rollback drill must prove disabled actions fail closed, mutate nothing downstream, write audit/metrics, reach support visibility within five minutes, and require the same re-enable gate with trusted staging artifact content.", [rollbackDrillPath]),
  ];

  if (packetPath) {
    checks.unshift(check(await pathExists(join(root, packetPath)), "V2-026-REVIEWER-PACKET", "V2-026 reviewer packet exists.", "V2-026 reviewer packet is missing.", [packetPath]));
  }
  return checks;
}

export async function buildV2024EvidenceChecks(root, { packetPath, allowMissingPacket = false, currentCheckout } = {}) {
  const verificationPath = `${V2_024_EVIDENCE_DIR}/verification-commands.json`;
  const verification = await readJsonIfExists(root, verificationPath);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const verificationShapeValid = Boolean(verification)
    && typeof verification === "object"
    && !Array.isArray(verification)
    && verification.schema_version === "verification-commands.v1"
    && verification.spec_id === "V2-024"
    && Array.isArray(verificationEntries);
  const packetChecksRequired = !allowMissingPacket;
  const requiredVerificationCommands = packetChecksRequired
    ? REQUIRED_V2_024_VERIFICATION_COMMANDS
    : v2024CommandsBeforePacket();
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(entriesForRequiredCommands(verificationEntries, requiredVerificationCommands), requiredVerificationCommands)
    : { ok: false, missing_commands: requiredVerificationCommands, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const fixtureProblems = [];
  for (const requirement of V2_024_FIXTURE_REQUIREMENTS) {
    const content = await readTextIfExists(root, requirement.path);
    for (const pattern of requirement.patterns) {
      if (!pattern.test(content)) {
        fixtureProblems.push(`${requirement.path} missing ${pattern}`);
      }
    }
  }
  const gateEvidenceArtifacts = await Promise.all(V2_024_GATE_EVIDENCE.map(async (requirement) => ({
    requirement,
    value: await readJsonIfExists(root, requirement.path),
    linked: await v2024EvidenceArtifactLinked(root, verificationEntries, requirement),
  })));
  const gateArtifactsLinked = Array.isArray(verificationEntries)
    && gateEvidenceArtifacts.every(({ linked }) => linked);
  const expectedCheckout = currentCheckout ?? await currentV2024ReviewedCheckout(root);
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const packetLedgerMatches = v2024PacketHasCurrentVerificationLedger(packetContent, verificationEntries);
  const reviewerVerdict = await readTextIfExists(root, V2_024_REVIEWER_VERDICT_PATH);
  const parsedVerdict = parseReviewVerdict(reviewerVerdict, {
    spec: "V2-024",
    reviewer: V2_024_REVIEWERS[0],
  });
  const reviewerVerdictProblems = packetChecksRequired
    ? [
        ...parsedVerdict.blockers,
        ...v2024ReviewerVerdictEvidenceProblems(reviewerVerdict, { verification, packetContent }),
      ]
    : parsedVerdict.blockers;
  const reviewerValid = reviewerVerdict !== ""
    && reviewerVerdictProblems.length === 0
    && (parsedVerdict.verdict === "APPROVE_PRODUCTION_READY" || parsedVerdict.verdict === "BLOCK_NOT_PRODUCTION_READY");
  const privacyProblems = await v2024EvidencePrivacyProblems(root, [
    { path: verificationPath, value: verification },
    ...gateEvidenceArtifacts.map(({ requirement, value }) => ({ path: requirement.path, value })),
    { path: packetPath, value: packetContent },
    { path: V2_024_REVIEWER_VERDICT_PATH, value: reviewerVerdict },
  ]);
  const checks = [
    check(verificationShapeValid && verificationEntries.length > 0, "V2-024-VERIFICATION-COMMANDS", "V2-024 verification ledger has the required V2-024 schema and command array.", "V2-024 verification ledger is missing its V2-024 schema, spec identity, or commands array.", [verificationPath]),
    check(verificationValidation.ok, "V2-024-VERIFICATION-COMMANDS-COVERAGE", "V2-024 verification ledger covers every required pre-packet command with passing timestamped entries.", `V2-024 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`, [verificationPath]),
    check(await v2024CheckoutEvidenceTrusted({ root, verification, packetContent, gateEvidenceArtifacts, expectedCheckout, requirePacket: packetChecksRequired }), "V2-024-CURRENT-CHECKOUT-EVIDENCE", "V2-024 verification ledger and gate artifacts are bound to the reviewed checkout, with the reviewer packet bound when present.", "V2-024 evidence must bind the verification ledger and every gate artifact to the current reviewed checkout, and bind the reviewer packet once generated.", [verificationPath, packetPath, ...gateEvidenceArtifacts.map((artifact) => artifact.requirement.path)].filter(Boolean)),
    check(gateArtifactsLinked, "V2-024-VERIFICATION-ARTIFACT-LINKS", "V2-024 command ledger links each required gate command to its evidence artifact.", "V2-024 verification ledger must link DB, API, observability, and security commands to their required evidence artifacts.", [verificationPath, ...V2_024_GATE_EVIDENCE.map((requirement) => requirement.path)]),
    ...gateEvidenceArtifacts.map(({ requirement, value, linked }) => check(
      v2024GateEvidencePassed(value, requirement.gate) && linked,
      requirement.code,
      `${requirement.gate} evidence exists, matches the gate, and passed.`,
      `${requirement.path} is missing, does not match ${requirement.gate}, failed, or is not linked by the verification ledger.`,
      [requirement.path, verificationPath],
    )),
    check(fixtureProblems.length === 0, "V2-024-CATALOG-FIXTURES", "V2-024 publish, snapshot, visibility, rollback/repair, and non-authority fixtures are present.", `V2-024 catalog fixture evidence is incomplete: ${fixtureProblems.join("; ")}.`, V2_024_FIXTURE_REQUIREMENTS.map((requirement) => requirement.path)),
    check(!packetChecksRequired || V2_024_PACKET_PATTERNS.every((pattern) => pattern.test(packetContent)), "V2-024-REVIEWER-PACKET-CONTENT", "V2-024 packet declares scope, default-off guards, fixture paths, non-authority boundaries, and blocked readiness status.", "V2-024 reviewer packet is missing required scope, guard, fixture, non-authority, or blocked-verdict evidence.", [packetPath].filter(Boolean)),
    check(!packetChecksRequired || packetLedgerMatches, "V2-024-PACKET-VERIFICATION-LEDGER", "V2-024 reviewer packet renders the exact current verification ledger.", "V2-024 reviewer packet verification ledger is missing or differs from the current verification-commands.json entries.", [packetPath, verificationPath].filter(Boolean)),
    check(!packetChecksRequired || reviewerValid, "V2-024-INDEPENDENT-REVIEWER-VERDICT", "V2-024 independent reviewer artifact uses an allowed unconditional verdict with a trusted packet and checkout attestation.", `V2-024 independent reviewer verdict is missing, conditional, malformed, or unattested: ${reviewerVerdictProblems.join("; ") || "review missing"}.`, [V2_024_REVIEWER_VERDICT_PATH]),
    check(privacyProblems.length === 0, "V2-024-EVIDENCE-PRIVACY", "V2-024 verification evidence and reviewer packet contain no raw sensitive values.", `V2-024 verification evidence contains sensitive values: ${privacyProblems.slice(0, 3).join("; ")}.`, [verificationPath, packetPath, V2_024_REVIEWER_VERDICT_PATH, ...V2_024_GATE_EVIDENCE.map((requirement) => requirement.path)].filter(Boolean)),
  ];
  if (packetPath) {
    checks.unshift(check(allowMissingPacket || await pathExists(join(root, packetPath)), "V2-024-REVIEWER-PACKET", "V2-024 reviewer packet exists.", "V2-024 reviewer packet is missing.", [packetPath]));
  }
  return checks;
}

function v2024PacketHasCurrentVerificationLedger(packetContent, verificationEntries) {
  if (typeof packetContent !== "string" || !Array.isArray(verificationEntries)) {
    return false;
  }
  packetContent = v2024CanonicalEvidenceText(packetContent);
  const sectionPrefix = "## Verification Ledger\n\n";
  const sectionStart = packetContent.indexOf(sectionPrefix);
  if (sectionStart === -1) {
    return false;
  }
  const actualStart = sectionStart + sectionPrefix.length;
  const nextSection = packetContent.indexOf("\n\n## ", actualStart);
  const actualLedger = (nextSection === -1 ? packetContent.slice(actualStart) : packetContent.slice(actualStart, nextSection)).trimEnd();
  return actualLedger === formatEvidenceMarkdown(verificationEntries);
}

function v2024CommandsBeforePacket() {
  return REQUIRED_V2_024_VERIFICATION_COMMANDS.filter((command) =>
    !command.includes("production-readiness:pack -- --spec V2-024"));
}

function v2024GateEvidencePassed(evidence, gate) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (evidence.schema_version !== "gate-output.v1" || evidence.spec_id !== "V2-024") {
    return false;
  }
  if (evidence.gate !== gate || evidence.gate_id !== gate.replace(/[^A-Za-z0-9]+/g, "-")) {
    return false;
  }
  if (evidence.status !== "pass" || evidence.result !== "passed" || evidence.exit_code !== 0) {
    return false;
  }
  if (!v2024ValidCheckoutStamp(evidence.reviewed_checkout)
    || evidence.commit_sha !== evidence.reviewed_checkout.commit_sha) {
    return false;
  }
  if (!evidence.summary || typeof evidence.summary !== "object"
    || !Number.isInteger(evidence.summary.passed) || evidence.summary.passed < 1
    || !Number.isInteger(evidence.summary.failed) || evidence.summary.failed !== 0
    || !Number.isInteger(evidence.summary.warnings) || evidence.summary.warnings < 0
    || !Array.isArray(evidence.checks) || evidence.checks.length === 0) {
    return false;
  }
  if (!v2024GateCommandMatches(evidence.command, gate) || !v2024GateTimestampFieldsValid(evidence)) {
    return false;
  }
  const statusCounts = { pass: 0, fail: 0, warning: 0, not_applicable: 0 };
  const checkCodeCounts = new Map();
  for (const item of evidence.checks) {
    if (!item || typeof item !== "object" || !nonEmptyString(item.code) || !Object.hasOwn(statusCounts, item.status)) {
      return false;
    }
    statusCounts[item.status] += 1;
    checkCodeCounts.set(item.code, (checkCodeCounts.get(item.code) ?? 0) + 1);
  }
  if (evidence.summary.passed !== statusCounts.pass
    || evidence.summary.failed !== statusCounts.fail
    || evidence.summary.warnings !== statusCounts.warning) {
    return false;
  }
  const requiredCheckCodes = V2_024_REQUIRED_GATE_CHECK_CODES.get(gate) ?? [];
  const requiredCheckCodeCounts = new Map();
  for (const code of requiredCheckCodes) {
    requiredCheckCodeCounts.set(code, (requiredCheckCodeCounts.get(code) ?? 0) + 1);
  }
  const requiredChecksPassed = [...requiredCheckCodeCounts].every(([code, count]) => {
    const matches = evidence.checks.filter((item) => item.code === code);
    return checkCodeCounts.get(code) === count && matches.every((item) => item.status === "pass");
  });
  if (!requiredChecksPassed
    || !evidence.checks.every((item) => item.status === "pass" || item.status === "not_applicable")) {
    return false;
  }
  if (gate !== "repo:security") {
    return true;
  }
  const securityArtifactPaths = v2024DirectArtifactPaths(evidence);
  const securityArtifactPathSet = new Set(securityArtifactPaths);
  return securityArtifactPaths.length === V2_024_SECURITY_ARTIFACT_PATHS.length
    && securityArtifactPathSet.size === V2_024_SECURITY_ARTIFACT_PATHS.length
    && V2_024_SECURITY_ARTIFACT_PATHS.every((path) => securityArtifactPathSet.has(path));
}

function v2024GateCommandMatches(command, gate) {
  if (!nonEmptyString(command) || !command.includes("--spec V2-024")) {
    return false;
  }
  const commandPatterns = {
    "db:migration:check": /scripts[\\/]repo[\\/]db-gate\.ts\b/,
    "api:lint": /scripts[\\/]repo[\\/]api-gate\.ts\s+lint\b/,
    "api:check-drift": /scripts[\\/]repo[\\/]api-gate\.ts\s+check-drift\b/,
    "api:compat": /scripts[\\/]repo[\\/]api-gate\.ts\s+compat\b/,
    "repo:observability": /scripts[\\/]repo[\\/]observability-gate\.ts\b/,
    "repo:security": /tools[\\/]gate-runner[\\/]src[\\/]security-cli\.mjs\b/,
  };
  return commandPatterns[gate]?.test(command) ?? false;
}

function v2024GateTimestampFieldsValid(evidence) {
  return [evidence.generated_at, evidence.started_at, evidence.ended_at].every((value) =>
    nonEmptyString(value) && !Number.isNaN(Date.parse(value)))
    && Number.isInteger(evidence.duration_ms)
    && evidence.duration_ms >= 0;
}

function v2024DirectArtifactPaths(value) {
  if (!Array.isArray(value?.artifacts)) {
    return [];
  }
  return value.artifacts.flatMap((artifact) => {
    if (typeof artifact === "string") return [artifact];
    if (nonEmptyString(artifact?.path)) return [artifact.path];
    if (nonEmptyString(artifact?.artifact_path)) return [artifact.artifact_path];
    return [];
  });
}

async function v2024EvidenceArtifactLinked(root, entries, requirement) {
  if (!Array.isArray(entries)) {
    return false;
  }
  const entry = entries.find((candidate) => candidate?.command === requirement.command
    && Array.isArray(candidate.artifacts)
    && candidate.artifacts.includes(requirement.path));
  if (!entry || !/^sha256:[a-f0-9]{64}$/i.test(entry.artifact_sha256 ?? "")) {
    return false;
  }
  try {
    const contents = await readFile(join(root, requirement.path));
    const actualDigest = v2024EvidenceArtifactDigest(contents);
    return entry.artifact_sha256.toLowerCase() === actualDigest;
  } catch {
    return false;
  }
}

async function v2024EvidencePrivacyProblems(root, evidenceArtifacts) {
  const problems = validateNoV2026SensitiveEvidence(
    Object.fromEntries(evidenceArtifacts.map(({ path, value }) => [path ?? "unknown", value])),
    "v2-024 evidence",
    { rejectSensitiveKeys: false },
  );
  const pendingArtifactPaths = [];
  for (const artifact of evidenceArtifacts) {
    collectV2024SensitiveEvidenceProblems(artifact.value, artifact.path ?? "unknown", problems);
    collectV2024EvidenceArtifactPaths(artifact.value, artifact.path ?? "unknown", pendingArtifactPaths, problems);
  }
  const scannedArtifactPaths = new Set();
  while (pendingArtifactPaths.length > 0) {
    const artifactPath = pendingArtifactPaths.shift();
    if (!artifactPath || scannedArtifactPaths.has(artifactPath)) {
      continue;
    }
    scannedArtifactPaths.add(artifactPath);
    const artifact = await readArtifactIfExists(root, artifactPath);
    if (artifact === undefined) {
      problems.push(`referenced evidence artifact is missing: ${artifactPath}`);
      continue;
    }
    problems.push(...validateNoV2026SensitiveEvidence(artifact, artifactPath, { rejectSensitiveKeys: false }));
    collectV2024SensitiveEvidenceProblems(artifact, artifactPath, problems);
    collectV2024EvidenceArtifactPaths(artifact, artifactPath, pendingArtifactPaths, problems);
  }
  return [...new Set(problems)];
}

function v2024SafeEvidenceArtifactPath(path) {
  return nonEmptyString(path) && !isAbsolute(path) && !path.split(/[\\/]/).includes("..");
}

function collectV2024EvidenceArtifactPaths(value, sourcePath, pendingArtifactPaths, problems) {
  if (!value || typeof value !== "object") {
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item) => collectV2024EvidenceArtifactPaths(item, sourcePath, pendingArtifactPaths, problems));
    return;
  }
  if (Array.isArray(value.artifacts)) {
    for (const artifact of value.artifacts) {
      const artifactPath = typeof artifact === "string"
        ? artifact
        : typeof artifact?.path === "string"
          ? artifact.path
          : typeof artifact?.artifact_path === "string"
            ? artifact.artifact_path
            : undefined;
      if (!artifactPath) {
        problems.push(`${sourcePath} contains an artifact reference without a path`);
      } else if (!v2024SafeEvidenceArtifactPath(artifactPath)) {
        problems.push(`${sourcePath} contains an unsafe evidence artifact path: ${artifactPath}`);
      } else if (v2024ApprovedExternalSecurityArtifact(sourcePath, value, artifactPath)) {
        // Confidential scanner reports are produced by the security gate and intentionally excluded from Git.
      } else if (v2024SecurityGateArtifactReference(sourcePath, value)) {
        problems.push(`${sourcePath} contains a non-allowlisted security artifact: ${artifactPath}`);
      } else {
        pendingArtifactPaths.push(artifactPath);
      }
      collectV2024EvidenceArtifactPaths(artifact, sourcePath, pendingArtifactPaths, problems);
    }
  }
  for (const [key, child] of Object.entries(value)) {
    if (key !== "artifacts") {
      collectV2024EvidenceArtifactPaths(child, sourcePath, pendingArtifactPaths, problems);
    }
  }
}

function v2024ApprovedExternalSecurityArtifact(sourcePath, value, artifactPath) {
  return v2024SecurityGateArtifactReference(sourcePath, value)
    && V2_024_SECURITY_ARTIFACT_PATHS.includes(artifactPath);
}

function v2024SecurityGateArtifactReference(sourcePath, value) {
  return sourcePath === `${V2_024_EVIDENCE_DIR}/security-gate.json`
    && value?.gate === "repo:security";
}

function v2024EvidenceArtifactDigest(contents) {
  return v2024CanonicalTextDigest(contents.toString("utf8"));
}

function v2024CanonicalTextDigest(value) {
  return `sha256:${createHash("sha256").update(v2024CanonicalEvidenceText(value), "utf8").digest("hex")}`;
}

function v2024CanonicalEvidenceText(value) {
  return value.replace(/\r\n?/g, "\n");
}

async function v2024CheckoutEvidenceTrusted({ root, verification, packetContent, gateEvidenceArtifacts, expectedCheckout, requirePacket }) {
  const stamp = verification?.reviewed_checkout;
  if (!v2024ValidCheckoutStamp(stamp)) {
    return false;
  }
  if (v2024ValidCheckoutStamp(expectedCheckout) && !v2024CheckoutStampMatches(stamp, expectedCheckout)) {
    if (!await v2024EvidenceOnlyCommitDescendant(root, stamp, expectedCheckout)) {
      return false;
    }
  }
  if (requirePacket && !packetReferencesV2026Checkout(packetContent ?? "", stamp)) {
    return false;
  }
  return gateEvidenceArtifacts.every(({ value }) => v2024MaterialArtifactMatchesCheckout(value, stamp));
}

async function v2024EvidenceOnlyCommitDescendant(root, stampedCheckout, currentCheckout) {
  if (!root
    || !v2024ValidCheckoutStamp(stampedCheckout)
    || !v2024ValidCheckoutStamp(currentCheckout)
    || !v2024CanonicalCommitSHA(stampedCheckout.commit_sha)
    || !v2024CanonicalCommitSHA(currentCheckout.commit_sha)
    || stampedCheckout.commit_sha === currentCheckout.commit_sha
    || stampedCheckout.dirty !== currentCheckout.dirty
    || stampedCheckout.dirty_paths_sha256 !== currentCheckout.dirty_paths_sha256
    || stampedCheckout.dirty_tree_sha256 !== currentCheckout.dirty_tree_sha256
    || Number(stampedCheckout.dirty_path_count) !== Number(currentCheckout.dirty_path_count)) {
    return false;
  }
  try {
    await execFileAsync("git", ["merge-base", "--is-ancestor", stampedCheckout.commit_sha, currentCheckout.commit_sha], { cwd: root });
    const { stdout } = await execFileAsync("git", ["diff", "--name-only", `${stampedCheckout.commit_sha}..${currentCheckout.commit_sha}`], { cwd: root });
    const changedPaths = stdout.split(/\r?\n/).map((path) => normalizeGitPath(path)).filter(Boolean);
    return changedPaths.length > 0
      && changedPaths.every((path) => checkoutStampCarrierPath(path, V2_024_CHECKOUT_STAMP_CARRIER_PATHS));
  } catch {
    return false;
  }
}

function v2024CanonicalCommitSHA(value) {
  return typeof value === "string" && /^[a-f0-9]{40}$/i.test(value);
}

function v2024MaterialArtifactMatchesCheckout(value, expectedStamp) {
  return Boolean(value && typeof value === "object" && !Array.isArray(value))
    && v2024CheckoutStampMatches(value.reviewed_checkout, expectedStamp)
    && value.commit_sha === expectedStamp.commit_sha;
}

function v2024CheckoutStampMatches(actual, expected) {
  return v2024ValidCheckoutStamp(actual)
    && v2024ValidCheckoutStamp(expected)
    && actual.commit_sha === expected.commit_sha
    && actual.dirty === expected.dirty
    && actual.dirty_paths_sha256 === expected.dirty_paths_sha256
    && actual.dirty_tree_sha256 === expected.dirty_tree_sha256
    && Number(actual.dirty_path_count) === Number(expected.dirty_path_count);
}

function v2024ValidCheckoutStamp(stamp) {
  return Boolean(stamp)
    && typeof stamp === "object"
    && !Array.isArray(stamp)
    && nonEmptyString(stamp.commit_sha)
    && stamp.commit_sha !== "local-uncommitted"
    && typeof stamp.dirty === "boolean"
    && /^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_paths_sha256 ?? "")
    && /^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_tree_sha256 ?? "")
    && Number.isInteger(Number(stamp.dirty_path_count))
    && Number(stamp.dirty_path_count) >= 0
    && (!stamp.dirty || Number(stamp.dirty_path_count) > 0);
}

function v2024CheckoutStampLine(stamp) {
  return `commit_sha=${stamp.commit_sha} dirty=${stamp.dirty} dirty_paths_sha256=${stamp.dirty_paths_sha256} dirty_tree_sha256=${stamp.dirty_tree_sha256} dirty_path_count=${stamp.dirty_path_count}`;
}

function v2024ReviewerVerdictEvidenceProblems(content, { verification, packetContent }) {
  const problems = [];
  const fields = reviewAttestationFields(content ?? "");
  const stamp = verification?.reviewed_checkout;
  if (!v2024ValidCheckoutStamp(stamp)) {
    problems.push("verification ledger reviewed checkout is missing or invalid");
  } else if (fields.get("Reviewed Checkout") !== v2024CheckoutStampLine(stamp)) {
    problems.push("reviewed checkout digest must match verification ledger");
  }
  if (packetContent) {
    const expectedPacketSha = v2024CanonicalTextDigest(packetContent);
    if (fields.get("Reviewed Packet SHA256") !== expectedPacketSha) {
      problems.push("reviewed packet SHA-256 must match reviewer packet content");
    }
  }
  return problems;
}

function collectV2024SensitiveEvidenceProblems(value, path, problems) {
  if (value === null || value === undefined) {
    return;
  }
  if (typeof value === "string") {
    for (const { label, pattern } of V2_024_SENSITIVE_EVIDENCE_VALUE_PATTERNS) {
      if (pattern.test(value)) {
        problems.push(`${path} contains ${label}`);
      }
    }
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectV2024SensitiveEvidenceProblems(item, `${path}[${index}]`, problems));
    return;
  }
  if (typeof value === "object") {
    for (const [key, child] of Object.entries(value)) {
      const childPath = `${path}.${key}`;
      if (V2_024_SENSITIVE_EVIDENCE_KEY_PATTERN.test(key)) {
        problems.push(`${childPath} uses forbidden V2-024 evidence key`);
      }
      collectV2024SensitiveEvidenceProblems(child, childPath, problems);
    }
  }
}

export async function buildV2033EvidenceChecks(root, {
  packetPath,
  allowMissingPacket = false,
  currentCheckout,
  externalEvidenceAuthority,
  finalReviewAuthority,
} = {}) {
  const verification = await readJsonIfExists(root, V2_033_VERIFICATION_PATH);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const requiredCommands = v2033RequiredCommands(allowMissingPacket);
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(entriesForRequiredCommands(verificationEntries, requiredCommands), requiredCommands)
    : { ok: false, missing_commands: requiredCommands, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const expectedCheckout = currentCheckout ?? await currentV2033ReviewedCheckout(root);
  const stamp = verification?.reviewed_checkout;
  const protectedEvidencePath = "protected:v2-033-external-evidence-manifest";
  const protectedReviewPath = "protected:v2-033-final-review-attestation";
  const externalAuthority = v2033VerifyExternalEvidenceAuthority(
    root,
    externalEvidenceAuthority ?? v2033ExternalEvidenceAuthorityFromEnvironment(),
  );
  const pilotCSV = externalAuthority?.artifacts.get("pilot_csv")?.value;
  const pilotXLSX = externalAuthority?.artifacts.get("pilot_xlsx")?.value;
  const upstream = externalAuthority?.artifacts.get("v2_029_readiness")?.value;
  const roles = externalAuthority?.artifacts.get("v2_004_role_provisioning")?.value;
  const rollbackEvidence = externalAuthority?.artifacts.get("rollback")?.value;
  const observability = await readJsonIfExists(root, V2_033_GATE_EVIDENCE.observability);
  const security = await readJsonIfExists(root, V2_033_GATE_EVIDENCE.security);
  const forbidden = await readJsonIfExists(root, V2_033_GATE_EVIDENCE.forbidden);
  const rollbackSmoke = await readJsonIfExists(root, V2_033_ROLLBACK_SMOKE_PATH);
  const integrationEvidence = await readJsonIfExists(root, V2_033_INTEGRATION_EVIDENCE_PATH);
  const rollbackDrill = await readTextIfExists(root, V2_033_ROLLBACK_DRILL_PATH);
  const finalReview = await readTextIfExists(root, V2_033_FINAL_REVIEW_PATH);
  const reviewAuthority = allowMissingPacket
    ? undefined
    : v2033VerifyFinalReviewAuthority(
      root,
      packetPath,
      finalReviewAuthority ?? v2033FinalReviewAuthorityFromEnvironment(),
    );
  const reviewGroups: Record<string, string[]> = {};
  for (const [group, paths] of Object.entries(V2_033_HISTORICAL_REVIEW_GROUPS)) {
    reviewGroups[group] = await Promise.all(paths.map((path) => readTextIfExists(root, path)));
  }
  const sliceReviews = await Promise.all(V2_033_HISTORICAL_REQUIRED_SLICE_REVIEWS.map((path) => readTextIfExists(root, path)));
  const materialArtifacts = [
    { path: V2_033_VERIFICATION_PATH, value: verification },
    { path: `${protectedEvidencePath}:pilot_csv`, value: pilotCSV },
    { path: `${protectedEvidencePath}:pilot_xlsx`, value: pilotXLSX },
    { path: `${protectedEvidencePath}:v2_029_readiness`, value: upstream },
    { path: `${protectedEvidencePath}:v2_004_role_provisioning`, value: roles },
    { path: `${protectedEvidencePath}:rollback`, value: rollbackEvidence },
    { path: V2_033_GATE_EVIDENCE.observability, value: observability },
    { path: V2_033_GATE_EVIDENCE.security, value: security },
    { path: V2_033_GATE_EVIDENCE.forbidden, value: forbidden },
    { path: V2_033_ROLLBACK_SMOKE_PATH, value: rollbackSmoke },
    { path: V2_033_INTEGRATION_EVIDENCE_PATH, value: integrationEvidence },
    { path: V2_033_ROLLBACK_DRILL_PATH, value: rollbackDrill },
    ...(packetPath ? [{ path: packetPath, value: packetContent }] : []),
    ...(!allowMissingPacket ? [{ path: V2_033_FINAL_REVIEW_PATH, value: finalReview }] : []),
  ];
  const privacyProblems = await v2026EvidencePrivacyProblems(root, materialArtifacts, {
    localArtifactPath: v2033LocalEvidenceArtifactPath,
    sensitiveOptions: { allowLoopbackIp: true },
  });
  const repositoryEvidenceDigestProblems = await v2033RepositoryEvidenceDigestProblems(
    root,
    verificationEntries,
  );
  const observabilityGateProblems = v2033GateEvidenceProblems(observability, V2_033_GATE_PROFILES.observability, stamp);
  const securityGateProblems = v2033GateEvidenceProblems(security, V2_033_GATE_PROFILES.security, stamp);
  const forbiddenGateProblems = v2033GateEvidenceProblems(forbidden, V2_033_GATE_PROFILES.forbidden, stamp);
  const checks = [
    check(Array.isArray(verificationEntries) && verificationEntries.length > 0, "V2-033-VERIFICATION-COMMANDS", "V2-033 verification ledger parsed.", "V2-033 verification ledger is missing or invalid.", [V2_033_VERIFICATION_PATH]),
    check(verificationValidation.ok, "V2-033-VERIFICATION-COMMANDS-COVERAGE", "V2-033 verification ledger covers every required command.", `V2-033 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`, [V2_033_VERIFICATION_PATH]),
    check(v2033CheckoutEvidenceTrusted({ stamp, expectedCheckout, packetContent, materialArtifacts, packetRequired: !allowMissingPacket }), "V2-033-CURRENT-CHECKOUT-EVIDENCE", "V2-033 evidence is bound to the reviewed checkout.", "V2-033 ledger, packet, and material evidence must bind to the current reviewed checkout.", materialArtifacts.map((artifact) => artifact.path)),
    check(Boolean(externalAuthority) && v2033PilotEvidenceTrusted(pilotCSV, "csv", stamp), "V2-033-PILOT-CSV", "Protected signed representative pilot CSV evidence passed.", "Representative pilot CSV evidence requires the protected signed external manifest, exact fixture/oracle digests, and current checkout.", [protectedEvidencePath]),
    check(Boolean(externalAuthority) && v2033PilotEvidenceTrusted(pilotXLSX, "xlsx", stamp), "V2-033-PILOT-XLSX", "Protected signed representative pilot XLSX evidence passed.", "Representative pilot XLSX evidence requires the protected signed external manifest, exact fixture/oracle digests, and current checkout.", [protectedEvidencePath]),
    check(Boolean(externalAuthority) && v2033UpstreamReadinessTrusted(upstream, stamp), "V2-033-V2-029-PRODUCTION-READINESS", "Protected signed V2-029 production-readiness proof is present.", "The stage-use override does not replace protected signed independent V2-029 production-readiness proof.", [protectedEvidencePath]),
    check(Boolean(externalAuthority) && v2033RoleProvisioningTrusted(roles, stamp), "V2-033-V2-004-ROLE-PROVISIONING", "Protected signed V2-004 staging role provisioning is present.", "Protected signed staging evidence must prove the exact three required V2-004 database roles.", [protectedEvidencePath]),
    check(v2033SliceReviewGroupApproved(sliceReviews), "V2-033-PAIRED-REVIEWS", "Every required implementation/review pair approved slice scope.", "One or more required paired slice reviews are missing or do not end in APPROVE_SLICE_SCOPE.", V2_033_HISTORICAL_REQUIRED_SLICE_REVIEWS),
    check(v2033IntegrationEvidenceTrusted(integrationEvidence), "V2-033-INTEGRATION-EVIDENCE", "V2-029 integration findings are resolved.", "V2-029 integration evidence is missing or retains material findings.", [V2_033_INTEGRATION_EVIDENCE_PATH]),
    check(v2033SliceReviewGroupApproved(reviewGroups["RLS-ATOMICITY"]), "V2-033-RLS-ATOMICITY", "RLS and worker atomicity slice reviews approved.", "RLS and worker atomicity slice approval evidence is missing or blocked.", V2_033_HISTORICAL_REVIEW_GROUPS["RLS-ATOMICITY"]),
    check(v2033SliceReviewGroupApproved(reviewGroups["XLSX-SAFETY"]), "V2-033-XLSX-SAFETY", "XLSX safety slice review approved.", "XLSX safety slice approval evidence is missing or blocked.", V2_033_HISTORICAL_REVIEW_GROUPS["XLSX-SAFETY"]),
    check(v2033SliceReviewGroupApproved(reviewGroups["API-CONTRACTS"]), "V2-033-API-CONTRACTS", "API contract slice review approved.", "API contract slice approval evidence is missing or blocked.", V2_033_HISTORICAL_REVIEW_GROUPS["API-CONTRACTS"]),
    check(v2033SliceReviewGroupApproved(reviewGroups.PRIVACY) && observabilityGateProblems.length === 0 && securityGateProblems.length === 0 && privacyProblems.length === 0, "V2-033-PRIVACY", "Privacy, observability, and security evidence passed.", privacyProblems.length > 0 ? `Privacy evidence is unsafe: ${privacyProblems.slice(0, 3).join("; ")}` : `Privacy slice review or gate evidence failed: ${[...observabilityGateProblems, ...securityGateProblems].slice(0, 3).join("; ") || "paired privacy review missing"}.`, [...V2_033_HISTORICAL_REVIEW_GROUPS.PRIVACY, V2_033_GATE_EVIDENCE.observability, V2_033_GATE_EVIDENCE.security]),
    check(repositoryEvidenceDigestProblems.length === 0, "V2-033-REPOSITORY-EVIDENCE-DIGESTS", "Repository gate evidence matches exact verification-ledger SHA-256 bindings.", `Repository gate evidence digest binding failed: ${repositoryEvidenceDigestProblems.join("; ")}`, [V2_033_VERIFICATION_PATH, ...Object.values(V2_033_GATE_EVIDENCE)]),
    check(Boolean(externalAuthority) && v2033RollbackTrusted(rollbackSmoke, rollbackEvidence, rollbackDrill, stamp, externalAuthority), "V2-033-ROLLBACK", "Protected signed staging rollback and controlled recovery evidence passed.", "Rollback requires the protected signed external evidence proving stop, cancellation, no partial handoff, evidence preservation, commerce continuity, and recovery.", [protectedEvidencePath, V2_033_ROLLBACK_SMOKE_PATH, V2_033_ROLLBACK_DRILL_PATH]),
    check(forbiddenGateProblems.length === 0, "V2-033-FORBIDDEN-SCOPE", "V2-033 forbidden-scope gate evidence passed.", `V2-033 forbidden-scope evidence failed: ${forbiddenGateProblems.slice(0, 3).join("; ")}.`, [V2_033_GATE_EVIDENCE.forbidden]),
  ];
  if (packetPath) {
    checks.unshift(check(allowMissingPacket || await pathExists(join(root, packetPath)), "V2-033-REVIEWER-PACKET", "V2-033 reviewer packet exists.", "V2-033 reviewer packet is missing.", [packetPath]));
  }
  if (!allowMissingPacket) {
    checks.push(check(v2033FinalReviewApproved(finalReview, packetContent, stamp, externalAuthority, reviewAuthority), "V2-033-FINAL-REVIEW", "Protected independently signed V2-033 production-readiness review approved.", "Final review requires a separate protected signature bound to the exact review, packet, checkout, reviewer, and implementation owner.", [V2_033_FINAL_REVIEW_PATH, packetPath, protectedReviewPath].filter(Boolean)));
  }
  return checks;
}

export async function buildV2033CompatibilityEvidenceChecks(root, {
  packetPath,
  allowMissingPacket = false,
  allowMissingPacketCommand = false,
  currentCheckout,
  externalEvidenceAuthority,
  finalReviewAuthority,
} = {}) {
  const verification = await readJsonIfExists(root, V2_033_VERIFICATION_PATH);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const requiredCommands = allowMissingPacketCommand
    ? REQUIRED_V2_033_COMPATIBILITY_PRE_PACKET_COMMANDS
    : REQUIRED_V2_033_COMPATIBILITY_COMMANDS;
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(
      entriesForRequiredCommands(verificationEntries, requiredCommands),
      requiredCommands,
    )
    : { ok: false, missing_commands: requiredCommands, invalid_entries: [] };
  const reviews = await Promise.all(V2_033_COMPATIBILITY_REVIEW_PATHS.map((path) => readTextIfExists(root, path)));
  const findingResolutions = await Promise.all(V2_033_COMPATIBILITY_REVIEW_PATHS.map((path) =>
    readJsonIfExists(root, path.replace(/review\.md$/, "finding-resolution.json"))));
  const finalReview = await readTextIfExists(root, V2_033_COMPATIBILITY_FINAL_REVIEW_PATH);
  const verdict = await readJsonIfExists(root, V2_033_COMPATIBILITY_VERDICT_PATH);
  const stamp = verification?.reviewed_checkout;
  const expectedCheckout = currentCheckout ?? await currentV2033ReviewedCheckout(root);
  const compatibilityPacketPath = packetPath ?? `${V2_033_DIR}/reviewer-packet.md`;
  const packetContent = await readTextIfExists(root, compatibilityPacketPath);
  const packetValid = allowMissingPacket || (
    await pathExists(join(root, compatibilityPacketPath))
    && v2032ValidCheckoutStamp(stamp)
    && (!v2032ValidCheckoutStamp(expectedCheckout) || v2032CheckoutStampMatches(stamp, expectedCheckout))
    && packetReferencesV2026Checkout(packetContent, stamp)
    && v2033CompatibilityPacketHasCurrentVerificationLedger(packetContent, verificationEntries)
  );
  const externalAuthority = v2033VerifyExternalEvidenceAuthority(
    root,
    externalEvidenceAuthority ?? v2033ExternalEvidenceAuthorityFromEnvironment(),
  );
  const pilotCSV = externalAuthority?.artifacts.get("pilot_csv")?.value;
  const pilotXLSX = externalAuthority?.artifacts.get("pilot_xlsx")?.value;
  const upstream = externalAuthority?.artifacts.get("v2_029_readiness")?.value;
  const roles = externalAuthority?.artifacts.get("v2_004_role_provisioning")?.value;
  const rollback = externalAuthority?.artifacts.get("rollback")?.value;
  const compatibilityReviewAuthorityConfig = finalReviewAuthority ?? v2033FinalReviewAuthorityFromEnvironment();
  const compatibilityReviewAuthoritySupplied = Boolean(
    compatibilityReviewAuthorityConfig?.manifestPath
    || compatibilityReviewAuthorityConfig?.signaturePath
    || compatibilityReviewAuthorityConfig?.publicKeyBase64,
  );
  const compatibilityReviewAuthority = packetPath
    ? v2033VerifyCompatibilityReviewAuthority(
      root,
      packetPath,
      compatibilityReviewAuthorityConfig,
    )
    : undefined;
  const checks = [
    check(
      packetValid,
      "V2-033-COMPATIBILITY-PACKET",
      "The compatibility reviewer packet exists and binds the current checkout and verification ledger.",
      "The compatibility reviewer packet is missing, stale, or differs from the current checkout or verification ledger.",
      [compatibilityPacketPath, V2_033_VERIFICATION_PATH],
    ),
    check(
      verificationValidation.ok,
      "V2-033-COMPATIBILITY-VERIFICATION",
      "The compatibility ledger covers every required exact Plan 32 repository command.",
      `Compatibility verification is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`,
      [V2_033_VERIFICATION_PATH],
    ),
    check(
      v2032ValidCheckoutStamp(stamp)
        && (!v2032ValidCheckoutStamp(expectedCheckout) || v2032CheckoutStampMatches(stamp, expectedCheckout)),
      "V2-033-COMPATIBILITY-CHECKOUT",
      "Compatibility evidence is bound to the exact reviewed checkout.",
      "Compatibility evidence is missing or stale for the reviewed checkout.",
      [V2_033_VERIFICATION_PATH],
    ),
    check(
      v2033SliceReviewGroupApproved(reviews)
        && findingResolutions.every(v2033FindingResolutionClear),
      "V2-033-COMPATIBILITY-REVIEWS",
      "Plans 23, 25, 27, 29, and 31 are present and free of unresolved P0-P2 findings.",
      "Every exact compatibility review and finding-resolution artifact must approve slice scope with no unresolved P0-P2.",
      V2_033_COMPATIBILITY_REVIEW_PATHS,
    ),
    check(
      await v2033CompatibilityRegistryExact(root),
      "V2-033-COMPATIBILITY-REVIEW-GROUPS",
      "The exact compatibility reviews are registered in their required evidence groups.",
      "Compatibility review registry/group membership drifted from Plans 23, 25, 27, 29, and 31.",
      ["scripts/repo/production-readiness-gate.ts"],
    ),
    check(
      v2033CompatibilityFinalReviewValid(finalReview, verdict, stamp),
      "V2-033-COMPATIBILITY-FINAL-REVIEW",
      "Plan 32 independently approved the bounded compatibility slice.",
      "Plan 32 review/verdict is absent, stale, self-approved, conditional, or retains unresolved P0-P2.",
      [V2_033_COMPATIBILITY_FINAL_REVIEW_PATH, V2_033_COMPATIBILITY_VERDICT_PATH],
    ),
    check(
      await v2033CompatibilityImportKindContractsMatch(root),
      "V2-033-COMPATIBILITY-IMPORT-KIND-CONTRACT",
      "Runtime, service/storefront OpenAPI, and generated client expose one matching closed import-kind enum.",
      "Runtime, OpenAPI, or generated-client import-kind enum is missing, open, or mismatched.",
      [
        "services/core/internal/importparser/types.go",
        "packages/api-contracts/openapi/core-service.v1.openapi.json",
        "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
        "packages/api-client-ts/src/generated/core.ts",
      ],
    ),
    check(
      await v2033CompatibilityFixtureLedgerValid(root),
      "V2-033-COMPATIBILITY-FIXTURE-LEDGER",
      "The compatibility fixture ledger contains exactly stock/fresh-produce by CSV/XLSX with bounded hashes and counts.",
      "The compatibility fixture ledger is missing, unsafe, relabeled, incomplete, or malformed.",
      [V2_033_FIXTURE_LEDGER_PATH],
    ),
    check(Boolean(externalAuthority) && v2033PilotEvidenceTrusted(pilotCSV, "csv", stamp), "V2-033-PILOT-CSV", "Protected stock/fresh CSV pilot evidence passed.", "Protected stock/fresh CSV pilot evidence remains unavailable.", ["protected:v2-033-external-evidence-manifest"]),
    check(Boolean(externalAuthority) && v2033PilotEvidenceTrusted(pilotXLSX, "xlsx", stamp), "V2-033-PILOT-XLSX", "Protected stock/fresh XLSX pilot evidence passed.", "Protected stock/fresh XLSX pilot evidence remains unavailable.", ["protected:v2-033-external-evidence-manifest"]),
    check(Boolean(externalAuthority) && v2033UpstreamReadinessTrusted(upstream, stamp), "V2-033-V2-029-PRODUCTION-READINESS", "Protected V2-029 production-readiness evidence passed.", "Protected V2-029 production-readiness evidence remains unavailable.", ["protected:v2-033-external-evidence-manifest"]),
    check(Boolean(externalAuthority) && v2033RoleProvisioningTrusted(roles, stamp), "V2-033-V2-004-ROLE-PROVISIONING", "Protected V2-004 role evidence passed.", "Protected V2-004 role evidence remains unavailable.", ["protected:v2-033-external-evidence-manifest"]),
    check(Boolean(externalAuthority) && v2033RollbackEvidenceTrusted(rollback, stamp), "V2-033-ROLLBACK", "Protected two-kind staging rollback evidence passed.", "Protected two-kind staging rollback evidence remains unavailable.", ["protected:v2-033-external-evidence-manifest"]),
  ];
  if (compatibilityReviewAuthoritySupplied) {
    checks.push(check(
      v2033CompatibilityReviewAuthorityMatches(compatibilityReviewAuthority, verdict, stamp),
      "V2-033-FINAL-ATTESTATION-INTEGRITY",
      "Detached Plan 32 attestation signature, artifacts, actors, verdicts, and blocker classification agree exactly.",
      "Supplied detached Plan 32 attestation is invalid or contradicts the repository verdict.",
      ["protected:v2-033-final-review-attestation", V2_033_COMPATIBILITY_VERDICT_PATH],
    ));
  } else {
    checks.push(check(
      false,
      "V2-033-FINAL-ATTESTATION",
      "",
      "Detached Plan 32 final-review attestation remains unavailable.",
      ["protected:v2-033-final-review-attestation"],
    ));
  }
  const verdictBlockers = Array.isArray(verdict?.production_only_blockers)
    ? verdict.production_only_blockers
    : [];
  for (const blocker of verdictBlockers.filter((code) => !V2_033_COMPATIBILITY_PRODUCTION_ONLY_CODES.has(code))) {
    checks.push(check(false, blocker, "", `Plan 32 contains non-allowlisted blocker ${blocker}.`, [V2_033_COMPATIBILITY_VERDICT_PATH]));
  }
  return checks;
}

export function classifyV2033CompatibilityChecks(checks) {
  const failingCodes = checks.filter((item) => item.status !== "pass").map((item) => item.code);
  const sliceBlockers = failingCodes.filter((code) => !V2_033_COMPATIBILITY_PRODUCTION_ONLY_CODES.has(code));
  return {
    slice_scope_verdict: sliceBlockers.length === 0 ? "APPROVE_SLICE_SCOPE" : "BLOCK_SLICE_SCOPE",
    production_readiness_verdict: failingCodes.length === 0 ? "APPROVE_PRODUCTION_READY" : "BLOCK_NOT_PRODUCTION_READY",
    slice_blockers: sliceBlockers,
    production_only_blockers: failingCodes.filter((code) => V2_033_COMPATIBILITY_PRODUCTION_ONLY_CODES.has(code)),
  };
}

function v2033CompatibilityPacketHasCurrentVerificationLedger(packetContent, verificationEntries) {
  if (typeof packetContent !== "string" || !Array.isArray(verificationEntries)) {
    return false;
  }
  packetContent = v2024CanonicalEvidenceText(packetContent);
  const sectionPrefix = `- Final bounded review: ${V2_033_COMPATIBILITY_FINAL_REVIEW_PATH}\n\n`;
  const sectionStart = packetContent.indexOf(sectionPrefix);
  if (sectionStart === -1) {
    return false;
  }
  const actualStart = sectionStart + sectionPrefix.length;
  const nextSection = packetContent.indexOf("\n\n## Classification Checks", actualStart);
  if (nextSection === -1) {
    return false;
  }
  return packetContent.slice(actualStart, nextSection).trimEnd() === formatEvidenceMarkdown(verificationEntries);
}

function v2033FindingResolutionClear(value) {
  const unresolved = value?.unresolved_findings;
  return value?.slice_scope_verdict === "APPROVE_SLICE_SCOPE"
    && Number(unresolved?.P0 ?? 0) === 0
    && Number(unresolved?.P1 ?? 0) === 0
    && Number(unresolved?.P2 ?? 0) === 0;
}

async function v2033CompatibilityRegistryExact(root) {
  const source = await readTextIfExists(root, "scripts/repo/production-readiness-gate.ts");
  const requiredReviews = [
    "reviews/23-import-kind-template/review.md",
    "reviews/25-import-kind-persistence/review.md",
    "reviews/26-import-kind-runtime/review.md",
    "reviews/28-import-kind-contracts/review.md",
    "reviews/30-import-kind-evidence/review.md",
  ];
  const registry = source.match(/const V2_033_REVIEW_GROUPS = \{([\s\S]*?)\n\};\nconst V2_033_COMPATIBILITY_REVIEW_PATHS/)?.[1] ?? "";
  const expectedGroups = {
    "RLS-ATOMICITY": [
      "reviews/25-import-kind-persistence/review.md",
      "reviews/26-import-kind-runtime/review.md",
    ],
    "XLSX-SAFETY": ["reviews/23-import-kind-template/review.md"],
    "API-CONTRACTS": ["reviews/28-import-kind-contracts/review.md"],
    PRIVACY: ["reviews/30-import-kind-evidence/review.md"],
  };
  const boundaries = [
    ['"RLS-ATOMICITY"', '"XLSX-SAFETY"'],
    ['"XLSX-SAFETY"', '"API-CONTRACTS"'],
    ['"API-CONTRACTS"', "PRIVACY"],
    ["PRIVACY", undefined],
  ];
  const groupBodies = new Map(boundaries.map(([start, end]) => {
    const startIndex = registry.indexOf(`${start}:`);
    const endIndex = end ? registry.indexOf(`${end}:`, startIndex + start.length) : registry.length;
    return [start.replaceAll('"', ""), startIndex >= 0 && endIndex > startIndex
      ? registry.slice(startIndex, endIndex)
      : ""];
  }));
  return requiredReviews.every((path) => source.includes(path))
    && Object.entries(expectedGroups).every(([group, expected]) => {
      const body = groupBodies.get(group) ?? "";
      const found = requiredReviews.filter((path) => body.includes(path));
      return JSON.stringify(found.sort()) === JSON.stringify([...expected].sort());
    });
}

function v2033CompatibilityFinalReviewValid(content, verdict, stamp) {
  const forensic = verdict?.forensic_reviewer;
  const authority = verdict?.authority_reviewer;
  const owner = verdict?.implementation_owner;
  return /\bAPPROVE_SLICE_SCOPE\b/.test(content)
    && verdict?.schema_version === "v2-033.current-spec-compatibility-verdict.v1"
    && verdict?.spec_id === "V2-033"
    && verdict?.plan_id === "V2-033-32"
    && verdict?.slice_scope_verdict === "APPROVE_SLICE_SCOPE"
    && ["APPROVE_PRODUCTION_READY", "BLOCK_NOT_PRODUCTION_READY"].includes(verdict?.production_readiness_verdict)
    && /^([a-f0-9]{40})$/i.test(verdict?.reviewed_head ?? "")
    && verdict.reviewed_head === stamp?.commit_sha
    && forensic?.model === "codex-auto-review"
    && forensic?.effort === "xhigh"
    && authority?.model === "gpt-5.6-terra"
    && authority?.effort === "xhigh"
    && nonEmptyString(forensic?.actor)
    && nonEmptyString(authority?.actor)
    && nonEmptyString(owner)
    && forensic.actor !== owner
    && authority.actor !== owner
    && forensic.actor !== authority.actor
    && Number(verdict?.unresolved_findings?.P0 ?? 0) === 0
    && Number(verdict?.unresolved_findings?.P1 ?? 0) === 0
    && Number(verdict?.unresolved_findings?.P2 ?? 0) === 0
    && Array.isArray(verdict?.production_only_blockers);
}

function v2033CompatibilityReviewAuthorityMatches(authority, verdict, stamp) {
  const manifest = authority?.manifest;
  return Boolean(authority)
    && v2032CheckoutStampMatches(manifest?.checkout, stamp)
    && manifest?.reviewer_subject === verdict?.authority_reviewer?.actor
    && manifest?.implementation_owner_subject === verdict?.implementation_owner
    && manifest?.forensic_reviewer_model === verdict?.forensic_reviewer?.model
    && manifest?.forensic_reviewer_effort === verdict?.forensic_reviewer?.effort
    && manifest?.authority_reviewer_model === verdict?.authority_reviewer?.model
    && manifest?.authority_reviewer_effort === verdict?.authority_reviewer?.effort
    && manifest?.slice_scope_verdict === verdict?.slice_scope_verdict
    && manifest?.production_readiness_verdict === verdict?.production_readiness_verdict
    && Array.isArray(manifest?.production_only_blockers)
    && JSON.stringify(manifest.production_only_blockers) === JSON.stringify(verdict?.production_only_blockers);
}

async function v2033CompatibilityImportKindContractsMatch(root) {
  const runtime = await readTextIfExists(root, "services/core/internal/importparser/types.go");
  const client = await readTextIfExists(root, "packages/api-client-ts/src/generated/core.ts");
  const service = await readJsonIfExists(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const storefront = await readJsonIfExists(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json");
  const expected = JSON.stringify(["stock_sheet", "fresh_produce_sheet"]);
  const collectImportKindSchemas = (value, found = []) => {
    if (!value || typeof value !== "object") return found;
    for (const [key, child] of Object.entries(value)) {
      if (key === "import_kind" && child && typeof child === "object" && !Array.isArray(child)) {
        found.push(child);
      }
      collectImportKindSchemas(child, found);
    }
    return found;
  };
  const serviceSchemas = collectImportKindSchemas(service);
  const storefrontSchemas = collectImportKindSchemas(storefront);
  return /ImportKindStockSheet\s+ImportKind\s*=\s*"stock_sheet"/.test(runtime)
    && /ImportKindFreshProduceSheet\s+ImportKind\s*=\s*"fresh_produce_sheet"/.test(runtime)
    && serviceSchemas.length === 5
    && storefrontSchemas.length === 3
    && [...serviceSchemas, ...storefrontSchemas].every((schema) =>
      schema.type === "string"
      && schema["x-zapna-enum-mode"] === "closed"
      && JSON.stringify(schema.enum) === expected)
    && (client.match(/import_kind:\s*"stock_sheet"\s*\|\s*"fresh_produce_sheet"/g) ?? []).length === 3;
}

async function v2033CompatibilityFixtureLedgerValid(root) {
  const ledger = await readJsonIfExists(root, V2_033_FIXTURE_LEDGER_PATH);
  if (ledger?.schema_version !== "v2-033.import-kind-fixture-ledger.v1"
    || ledger?.spec_id !== "V2-033"
    || ledger?.evidence_classification !== "repository_synthetic_compatibility"
    || ledger?.pilot_evidence !== false
    || !Array.isArray(ledger?.cases)
    || ledger.cases.length !== 4
    || /(?:raw_(?:value|values|header|headers)|object_key|signed_url|file_path|formula|secret|bearer|customer|phone|email)/i.test(JSON.stringify(ledger))) {
    return false;
  }
  const keys = ledger.cases.map((entry) => `${entry.import_kind}:${entry.source_format}`).sort();
  const expected = ["fresh_produce_sheet:csv", "fresh_produce_sheet:xlsx", "stock_sheet:csv", "stock_sheet:xlsx"];
  return JSON.stringify(keys) === JSON.stringify(expected)
    && ledger.cases.every((entry) =>
      /^sha256:[a-f0-9]{64}$/.test(entry.fixture_sha256 ?? "")
      && Number.isSafeInteger(entry.row_count_physical)
      && Number.isSafeInteger(entry.row_count_staged)
      && Number.isSafeInteger(entry.row_count_error)
      && Array.isArray(entry.expected_safe_codes)
      && Array.isArray(entry.row_oracles))
    && (await validateV2033ImportKindFixtureLedger(root)).length === 0;
}

function v2033VerifyCompatibilityReviewAuthority(root, packetPath, config) {
  if (!packetPath || !config?.manifestPath || !config?.signaturePath || !config?.publicKeyBase64) return undefined;
  try {
    return verifyDetachedEd25519Manifest({
      repoRoot: root,
      manifestPath: config.manifestPath,
      signaturePath: config.signaturePath,
      publicKeyBase64: config.publicKeyBase64,
      schemaVersion: "zapna.trusted-review-attestation.v1",
      specId: "V2-033",
      purpose: "current_spec_compatibility_review",
      artifactKinds: ["review", "verdict", "packet", "verification_ledger", "fixture_ledger"],
      additionalManifestKeys: [
        "reviewer_subject",
        "implementation_owner_subject",
        "forensic_reviewer_model",
        "forensic_reviewer_effort",
        "authority_reviewer_model",
        "authority_reviewer_effort",
        "slice_scope_verdict",
        "production_readiness_verdict",
        "production_only_blockers",
      ],
      artifactsMustBeExternal: false,
      parseArtifactsAsJSON: false,
      expectedArtifactPaths: {
        review: join(root, V2_033_COMPATIBILITY_FINAL_REVIEW_PATH),
        verdict: join(root, V2_033_COMPATIBILITY_VERDICT_PATH),
        packet: join(root, packetPath),
        verification_ledger: join(root, V2_033_VERIFICATION_PATH),
        fixture_ledger: join(root, V2_033_FIXTURE_LEDGER_PATH),
      },
    });
  } catch {
    return undefined;
  }
}

function v2033RequiredCommands(allowMissingPacket) {
  return REQUIRED_V2_033_VERIFICATION_COMMANDS.filter((command) =>
    !command.includes("repo:production-ready -- --spec V2-033")
    && (!allowMissingPacket || !command.includes("production-readiness:pack -- --spec V2-033")));
}

function v2033CheckoutEvidenceTrusted({ stamp, expectedCheckout, packetContent, materialArtifacts, packetRequired }) {
  if (!v2032ValidCheckoutStamp(stamp) || (v2032ValidCheckoutStamp(expectedCheckout) && !v2032CheckoutStampMatches(stamp, expectedCheckout))) {
    return false;
  }
  if (packetRequired && !packetReferencesV2026Checkout(packetContent, stamp)) {
    return false;
  }
  return materialArtifacts
    .filter((artifact) => artifact.value && typeof artifact.value === "object" && !Array.isArray(artifact.value))
    .every((artifact) => !artifact.value.reviewed_checkout || v2032CheckoutStampMatches(artifact.value.reviewed_checkout, stamp));
}

function v2033PilotEvidenceTrusted(value, format, stamp) {
  return exactObjectKeys(value, [
    "schema_version", "spec_id", "format", "status", "evidence_source",
    "import_kinds", "artifact_path", "artifact_sha256",
    "protected_execution_subject", "environment", "fixture_sha256",
    "oracle_sha256", "reviewed_checkout",
  ])
    && value.schema_version === "v2-033.pilot-fixture.v1"
    && value.spec_id === "V2-033"
    && value.format === format
    && value.status === "pass"
    && value.evidence_source === "trusted_pilot_fixture"
    && JSON.stringify(value.import_kinds) === JSON.stringify(["stock_sheet", "fresh_produce_sheet"])
    && /^protected:v2-033\/pilot\/[a-z0-9./_-]+$/.test(value.artifact_path ?? "")
    && v2033NonPlaceholderSHA256(value.artifact_sha256)
    && /^serviceAccount:[a-z0-9-]+$/.test(value.protected_execution_subject ?? "")
    && value.environment === "staging"
    && v2033NonPlaceholderSHA256(value.fixture_sha256)
    && v2033NonPlaceholderSHA256(value.oracle_sha256)
    && v2032CheckoutStampMatches(value.reviewed_checkout, stamp);
}

function v2033UpstreamReadinessTrusted(value, stamp) {
  return exactObjectKeys(value, [
    "schema_version", "spec_id", "verdict", "evidence_source", "commit_sha", "reviewed_checkout",
  ])
    && value.schema_version === "v2-033.upstream-readiness.v1"
    && value.spec_id === "V2-029"
    && value.verdict === "APPROVE_PRODUCTION_READY"
    && value.evidence_source === "trusted_independent_review"
    && nonEmptyString(value.commit_sha)
    && v2032CheckoutStampMatches(value.reviewed_checkout, stamp);
}

function v2033RoleProvisioningTrusted(value, stamp) {
  const roles = new Set(value?.roles ?? []);
  return exactObjectKeys(value, [
    "schema_version", "spec_id", "status", "evidence_source", "roles", "reviewed_checkout",
  ])
    && value.schema_version === "v2-033.role-provisioning.v1"
    && value.spec_id === "V2-004"
    && value.status === "pass"
    && value.evidence_source === "trusted_staging_database_catalog"
    && Array.isArray(value.roles)
    && value.roles.length === 3
    && roles.size === 3
    && ["zapna_core_runtime", "zapna_import_parser_raw_executor", "zapna_import_parser_maintenance"].every((role) => roles.has(role))
    && v2032CheckoutStampMatches(value.reviewed_checkout, stamp);
}

function v2033IntegrationEvidenceTrusted(value) {
  return value?.spec_id === "V2-033"
    && value.plan_id === "V2-029-integration-gate"
    && Number(value.open_p0_p2_finding_count) === 0
    && value.aggregate_status === "REVIEW_FINDINGS_RESOLVED"
    && Array.isArray(value.findings)
    && value.findings.every((finding) => finding.status === "resolved");
}

function v2033SliceReviewGroupApproved(contents) {
  return Array.isArray(contents)
    && contents.length > 0
    && contents.every((content) => {
      const verdicts = [...content.matchAll(/\b(?:APPROVE|BLOCK)_SLICE_SCOPE\b/g)];
      return verdicts.at(-1)?.[0] === "APPROVE_SLICE_SCOPE";
    });
}

function v2033GateEvidenceProblems(value, profile, stamp) {
  const problems = [];
  if (value?.spec_id !== "V2-033") problems.push("spec_id mismatch");
  if (value?.schema_version !== "gate-output.v1") problems.push("schema_version mismatch");
  if (value?.gate !== profile.gate) problems.push("gate mismatch");
  if (value?.gate_id !== profile.gate.replaceAll(":", "-")) problems.push("gate_id mismatch");
  if (value?.status_check_name !== profile.gate.replaceAll(":", "-")) problems.push("status_check_name mismatch");
  if (value?.exit_code !== 0 || value?.result !== "passed" || value?.mode !== "blocking" || value?.status !== "pass") {
    problems.push("gate result is not a blocking pass");
  }
  if (value?.commit_sha !== stamp?.commit_sha) problems.push("gate commit is stale");
  if (value?.owner !== profile.owner) problems.push("gate owner mismatch");
  if (!profile.commandParts.every((part) => String(value?.command ?? "").includes(part))) problems.push("gate command mismatch");
  if (!validISOTimestamp(value?.generated_at) || !validISOTimestamp(value?.started_at) || !validISOTimestamp(value?.ended_at)) {
    problems.push("gate timestamps are invalid");
  }
  if (!Number.isSafeInteger(value?.duration_ms) || value.duration_ms < 0) problems.push("gate duration is invalid");
  if (!Array.isArray(value?.errors) || value.errors.length !== 0) problems.push("gate errors are present");
  if (!Array.isArray(value?.checks) || value.checks.length === 0) {
    problems.push("gate checks are missing");
    return problems;
  }
  const actualCounts = new Map();
  for (const item of value.checks) {
    if (item?.status !== "pass"
      || !nonEmptyString(item.code)
      || !nonEmptyString(item.message)
      || !nonEmptyString(item.owner)
      || !nonEmptyString(item.action)
      || !Array.isArray(item.paths)
      || item.paths.length === 0
      || item.paths.some((path) => !nonEmptyString(path))) {
      problems.push("gate check shape is invalid");
      break;
    }
    actualCounts.set(item.code, (actualCounts.get(item.code) ?? 0) + 1);
  }
  const expectedCounts = Object.entries(profile.checkCounts).sort(([left], [right]) => left.localeCompare(right));
  const observedCounts = [...actualCounts.entries()].sort(([left], [right]) => left.localeCompare(right));
  if (JSON.stringify(observedCounts) !== JSON.stringify(expectedCounts)) problems.push("gate check inventory mismatch");
  if (value.summary?.passed !== value.checks.length || value.summary?.failed !== 0 || value.summary?.warnings !== 0) {
    problems.push("gate summary mismatch");
  }
  return problems;
}

function v2033RollbackTrusted(smoke, evidence, drill, stamp, authority) {
  const required = [
    /new parse starts blocked/i,
    /in-flight workers cancelled at checkpoints/i,
    /partial handoff remains absent/i,
    /staged evidence and audit remain readable/i,
    /published V2-024 reads and existing orders continue/i,
    /controlled recovery was verified/i,
  ];
  const assertions = new Map((evidence?.assertions ?? []).map((item) => [`${item.import_kind}:${item.assertion}`, item]));
  const importKinds = ["stock_sheet", "fresh_produce_sheet"];
  const assertionNames = [
    "new_parse_starts_blocked",
    "in_flight_cancelled_at_checkpoint",
    "partial_handoff_absent",
    "staged_evidence_readable",
    "audit_readable",
    "published_v2_024_reads_available",
    "existing_orders_available",
    "controlled_recovery_verified",
  ];
  return v2033RollbackEvidenceTrusted(evidence, stamp)
    && importKinds.every((importKind) => assertionNames.every((name) => {
      const row = assertions.get(`${importKind}:${name}`);
      return exactObjectKeys(row, ["import_kind", "assertion", "status", "source", "observed_at"])
        && row.import_kind === importKind
        && row.status === "pass"
        && row.source === "staging_database_and_api_probe"
        && validISOTimestamp(row.observed_at);
    }))
    && smoke?.spec_id === "V2-033"
    && smoke.mode === "parser-rollback"
    && smoke.environment === "staging"
    && smoke.result === "passed"
    && smoke.evidence_source === "protected_signed_external_manifest"
    && nonEmptyString(smoke.source_system_id)
    && nonEmptyString(smoke.drill_execution_id)
    && validISOTimestamp(smoke.executed_at)
    && v2032CheckoutStampMatches(smoke.reviewed_checkout, stamp)
    && smoke.external_manifest_sha256 === authority.manifestSHA256
    && smoke.external_rollback_sha256 === authority.artifacts.get("rollback")?.sha256
    && smoke.external_trust_root_sha256 === authority.trustRootSHA256
    && Array.isArray(smoke.checks)
    && smoke.checks.length > 0
    && smoke.checks.every((item) => item.status === "pass")
    && required.every((pattern) => pattern.test(drill));
}

function v2033FinalReviewApproved(content, packetContent, stamp, externalAuthority, reviewAuthority) {
  const reviewer = "v2-033-independent-production-readiness-review";
  const parsed = parseReviewVerdict(content, { spec: "V2-033", reviewer });
  const fields = reviewAttestationFields(content);
  const attestation = reviewAuthority?.manifest;
  const actor = attestation?.reviewer_subject;
  const implementationOwner = attestation?.implementation_owner_subject;
  const expectedPacketSHA = `sha256:${createHash("sha256").update(packetContent).digest("hex")}`;
  return parsed.verdict === "APPROVE_PRODUCTION_READY"
    && Boolean(reviewAuthority)
    && reviewAuthority.trustRootSHA256 !== externalAuthority?.trustRootSHA256
    && attestation.verdict === "APPROVE_PRODUCTION_READY"
    && v2032CheckoutStampMatches(attestation.checkout, stamp)
    && nonEmptyString(actor)
    && nonEmptyString(implementationOwner)
    && actor !== implementationOwner
    && fields.get("Reviewer Actor") === actor
    && fields.get("Implementation Owner") === implementationOwner
    && fields.get("Reviewed Packet SHA256") === expectedPacketSHA
    && fields.get("Reviewed Checkout") === v2032CheckoutStampLine(stamp);
}

function v2033VerifyExternalEvidenceAuthority(root, config) {
  if (!config?.manifestPath || !config?.signaturePath || !config?.publicKeyBase64) return undefined;
  try {
    return verifyDetachedEd25519Manifest({
      repoRoot: root,
      manifestPath: config.manifestPath,
      signaturePath: config.signaturePath,
      publicKeyBase64: config.publicKeyBase64,
      schemaVersion: "zapna.trusted-evidence-manifest.v1",
      specId: "V2-033",
      purpose: "production_evidence",
      artifactKinds: [
        "pilot_csv",
        "pilot_xlsx",
        "v2_029_readiness",
        "v2_004_role_provisioning",
        "rollback",
      ],
    });
  } catch {
    return undefined;
  }
}

function v2033VerifyFinalReviewAuthority(root, packetPath, config) {
  if (!packetPath || !config?.manifestPath || !config?.signaturePath || !config?.publicKeyBase64) {
    return undefined;
  }
  try {
    return verifyDetachedEd25519Manifest({
      repoRoot: root,
      manifestPath: config.manifestPath,
      signaturePath: config.signaturePath,
      publicKeyBase64: config.publicKeyBase64,
      schemaVersion: "zapna.trusted-review-attestation.v1",
      specId: "V2-033",
      purpose: "independent_final_review",
      artifactKinds: [
        "review",
        "packet",
        "verification_ledger",
        "observability_gate",
        "security_gate",
        "forbidden_scope_gate",
      ],
      additionalManifestKeys: [
        "reviewer_subject",
        "implementation_owner_subject",
        "verdict",
      ],
      artifactsMustBeExternal: false,
      parseArtifactsAsJSON: false,
      expectedArtifactPaths: {
        review: join(root, V2_033_FINAL_REVIEW_PATH),
        packet: join(root, packetPath),
        verification_ledger: join(root, V2_033_VERIFICATION_PATH),
        observability_gate: join(root, V2_033_GATE_EVIDENCE.observability),
        security_gate: join(root, V2_033_GATE_EVIDENCE.security),
        forbidden_scope_gate: join(root, V2_033_GATE_EVIDENCE.forbidden),
      },
    });
  } catch {
    return undefined;
  }
}

function v2033ExternalEvidenceAuthorityFromEnvironment() {
  return {
    manifestPath: process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_MANIFEST,
    signaturePath: process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_SIGNATURE,
    publicKeyBase64: process.env.ZAPNA_V2_033_EXTERNAL_EVIDENCE_PUBLIC_KEY,
  };
}

function v2033FinalReviewAuthorityFromEnvironment() {
  return {
    manifestPath: process.env.ZAPNA_V2_033_FINAL_REVIEW_MANIFEST,
    signaturePath: process.env.ZAPNA_V2_033_FINAL_REVIEW_SIGNATURE,
    publicKeyBase64: process.env.ZAPNA_V2_033_FINAL_REVIEW_PUBLIC_KEY,
  };
}

async function v2033RepositoryEvidenceDigestProblems(root, verificationEntries) {
  const bindings = [
    ["corepack pnpm repo:observability -- --spec V2-033 --report json", V2_033_GATE_EVIDENCE.observability],
    ["corepack pnpm repo:security -- --spec V2-033 --report json", V2_033_GATE_EVIDENCE.security],
    ["corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json", V2_033_GATE_EVIDENCE.forbidden],
  ];
  const problems = [];
  for (const [command, path] of bindings) {
    const entry = verificationEntries?.find((candidate) => candidate?.command === command);
    if (!entry
      || !Array.isArray(entry.artifacts)
      || entry.artifacts.length !== 1
      || typeof entry.artifacts[0] !== "string"
      || normalizeGitPath(entry.artifacts[0]) !== path
      || !/^sha256:[a-f0-9]{64}$/.test(entry.artifact_sha256 ?? "")) {
      problems.push(`${path} lacks one exact verification-ledger digest`);
      continue;
    }
    try {
      const actual = `sha256:${createHash("sha256").update(await readFile(join(root, path))).digest("hex")}`;
      if (actual !== entry.artifact_sha256) problems.push(`${path} digest changed`);
    } catch {
      problems.push(`${path} is missing`);
    }
  }
  return problems;
}

function v2033RollbackEvidenceTrusted(value, stamp) {
  return exactObjectKeys(value, [
    "schema_version", "spec_id", "window", "environment", "actor_role",
    "evidence_source", "source_system_id", "protected_execution_subject",
    "drill_execution_id", "executed_at", "import_kinds", "artifact_path",
    "artifact_sha256", "privacy_classification", "reviewed_checkout", "assertions",
  ])
    && value.schema_version === "v2-033.parser-rollback.v1"
    && value.spec_id === "V2-033"
    && value.window === "v2-033-staging-candidate-001"
    && value.environment === "staging"
    && value.actor_role === "role:sre_oncall"
    && value.evidence_source === "trusted_staging_parser_rollback"
    && value.privacy_classification === "internal_operational"
    && nonEmptyString(value.source_system_id)
    && /^serviceAccount:[a-z0-9-]+$/.test(value.protected_execution_subject ?? "")
    && nonEmptyString(value.drill_execution_id)
    && validISOTimestamp(value.executed_at)
    && JSON.stringify(value.import_kinds) === JSON.stringify(["stock_sheet", "fresh_produce_sheet"])
    && /^protected:v2-033\/staging\/[a-z0-9./_-]+$/.test(value.artifact_path ?? "")
    && v2033NonPlaceholderSHA256(value.artifact_sha256)
    && v2032CheckoutStampMatches(value.reviewed_checkout, stamp)
    && Array.isArray(value.assertions)
    && value.assertions.length === 16
    && value.assertions.every((item) => exactObjectKeys(item, [
      "import_kind", "assertion", "status", "source", "observed_at",
    ]));
}

function v2033NonPlaceholderSHA256(value) {
  const match = /^sha256:([a-f0-9]{64})$/i.exec(value ?? "");
  return Boolean(match) && !/^([a-f0-9])\1{63}$/i.test(match[1]);
}

function v2033LocalEvidenceArtifactPath(value) {
  const normalized = normalizeGitPath(String(value ?? ""));
  return normalized.startsWith(`${V2_033_DIR}/`)
    || normalized.startsWith("artifacts/security/");
}

export async function buildV2032EvidenceChecks(root, { packetPath, allowMissingPacket = false, currentCheckout } = {}) {
  const verificationPath = `${V2_032_EVIDENCE_DIR}/verification-commands.json`;
  const verification = await readJsonIfExists(root, verificationPath);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const requiredVerificationCommands = allowMissingPacket
    ? v2032CommandsBeforePacketAndFinalGate()
    : v2032CommandsBeforeFinalGate();
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(entriesForRequiredCommands(verificationEntries, requiredVerificationCommands), requiredVerificationCommands)
    : { ok: false, missing_commands: requiredVerificationCommands, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const guardrailGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.guardrail);
  const flowGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.flow);
  const forbiddenScopeGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.forbiddenScope);
  const dbMigrationGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.dbMigration);
  const apiLintGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.apiLint);
  const apiCheckDriftGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.apiCheckDrift);
  const apiCompatGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.apiCompat);
  const observabilityGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.observability);
  const securityGate = await readJsonIfExists(root, V2_032_GATE_EVIDENCE.security);
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const rollbackDrill = await readTextIfExists(root, V2_032_ROLLBACK_DRILL_PATH);
  const reviewerVerdict = await readTextIfExists(root, V2_032_REVIEWER_VERDICT_PATH);
  const forbiddenScopeChecklist = await readTextIfExists(root, V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH);
  const parsedVerdict = parseReviewVerdict(reviewerVerdict, {
    spec: "V2-032",
    reviewer: V2_032_REVIEWERS[0],
  });
  const packetChecksRequired = !allowMissingPacket;
  const expectedCheckout = packetChecksRequired
    ? currentCheckout ?? await currentV2032ReviewedCheckout(root)
    : undefined;
  const gateEvidenceArtifacts = [
    { path: V2_032_GATE_EVIDENCE.guardrail, value: guardrailGate },
    { path: V2_032_GATE_EVIDENCE.flow, value: flowGate },
    { path: V2_032_GATE_EVIDENCE.forbiddenScope, value: forbiddenScopeGate },
    { path: V2_032_GATE_EVIDENCE.dbMigration, value: dbMigrationGate },
    { path: V2_032_GATE_EVIDENCE.apiLint, value: apiLintGate },
    { path: V2_032_GATE_EVIDENCE.apiCheckDrift, value: apiCheckDriftGate },
    { path: V2_032_GATE_EVIDENCE.apiCompat, value: apiCompatGate },
    { path: V2_032_GATE_EVIDENCE.observability, value: observabilityGate },
    { path: V2_032_GATE_EVIDENCE.security, value: securityGate },
  ];
  const materialEvidenceArtifacts = [
    { path: verificationPath, value: verification },
    ...gateEvidenceArtifacts,
    { path: V2_032_ROLLBACK_DRILL_PATH, value: rollbackDrill },
    { path: V2_032_REVIEWER_VERDICT_PATH, value: reviewerVerdict },
    { path: V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH, value: forbiddenScopeChecklist },
    ...(packetPath ? [{ path: packetPath, value: packetContent }] : []),
  ];
  const privacyProblems = await v2026EvidencePrivacyProblems(root, materialEvidenceArtifacts, {
    localArtifactPath: v2032LocalEvidenceArtifactPath,
    sensitiveOptions: { allowLoopbackIp: true },
  });
  const reviewerVerdictEvidenceProblems = packetChecksRequired
    ? v2032ReviewerVerdictEvidenceProblems(reviewerVerdict, { verification, packetContent })
    : [];
  const reviewerVerdictProblems = packetChecksRequired
    ? [
        ...parsedVerdict.blockers,
        ...reviewerVerdictEvidenceProblems,
      ]
    : [];
  const checklistPathProblems = packetChecksRequired
    ? await v2032ChecklistReleasePathProblems(root, forbiddenScopeChecklist)
    : [];

  const checks = [
    check(Array.isArray(verificationEntries) && verificationEntries.length > 0, "V2-032-VERIFICATION-COMMANDS", "V2-032 verification ledger parsed.", "V2-032 verification ledger is missing or invalid.", [verificationPath]),
    check(verificationValidation.ok, "V2-032-VERIFICATION-COMMANDS-COVERAGE", "V2-032 verification ledger covers required commands with passed timestamped entries.", `V2-032 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length} invalid entries.`, [verificationPath]),
    check(!packetChecksRequired || v2032CheckoutEvidenceTrusted({ verification, packetContent, reviewerVerdict, gateEvidenceArtifacts, expectedCheckout }), "V2-032-CURRENT-CHECKOUT-EVIDENCE", "V2-032 evidence is bound to the reviewed checkout.", "V2-032 evidence must bind the verification ledger, reviewer packet, reviewer verdict, gate artifacts, and current checkout to the same reviewed checkout.", [verificationPath, packetPath, V2_032_REVIEWER_VERDICT_PATH, ...gateEvidenceArtifacts.map((artifact) => artifact.path)].filter(Boolean)),
    check(v2032GateEvidencePassed(guardrailGate, "source-truth:guardrail"), "V2-032-SOURCE-TRUTH-GUARDRAIL", "V2-032 source-truth guardrail gate evidence passed.", "V2-032 source-truth guardrail gate evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.guardrail]),
    check(v2032GateEvidencePassed(flowGate, "source-truth:flow"), "V2-032-SOURCE-TRUTH-FLOW", "V2-032 source-truth flow gate evidence passed.", "V2-032 source-truth flow gate evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.flow]),
    check(v2032GateEvidencePassed(forbiddenScopeGate, "source-truth:forbidden-scope"), "V2-032-FORBIDDEN-SCOPE-GATE", "V2-032 forbidden-scope gate evidence passed.", "V2-032 forbidden-scope gate evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.forbiddenScope]),
    check(v2032GateEvidencePassed(dbMigrationGate, "db:migration:check"), "V2-032-DB-GATE", "V2-032 DB migration gate evidence passed.", "V2-032 DB migration gate evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.dbMigration]),
    check(v2032GateEvidencePassed(apiLintGate, "api:lint"), "V2-032-API-LINT", "V2-032 API lint evidence passed.", "V2-032 API lint evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.apiLint]),
    check(v2032GateEvidencePassed(apiCheckDriftGate, "api:check-drift"), "V2-032-API-DRIFT", "V2-032 API drift evidence passed.", "V2-032 API drift evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.apiCheckDrift]),
    check(v2032GateEvidencePassed(apiCompatGate, "api:compat"), "V2-032-API-COMPAT", "V2-032 API compatibility evidence passed.", "V2-032 API compatibility evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.apiCompat]),
    check(v2032GateEvidencePassed(observabilityGate, "repo:observability"), "V2-032-OBSERVABILITY-GATE", "V2-032 observability evidence passed.", "V2-032 observability evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.observability]),
    check(v2032GateEvidencePassed(securityGate, "repo:security"), "V2-032-SECURITY-GATE", "V2-032 security evidence passed.", "V2-032 security evidence is missing, failed, or contains failed checks.", [V2_032_GATE_EVIDENCE.security]),
    check(!packetChecksRequired || V2_032_PACKET_PATTERNS.every((pattern) => pattern.test(packetContent)), "V2-032-PACKET-SOURCE-TRUTH-EVIDENCE", "V2-032 packet contains source-truth authority, pause, flow, and artifact evidence.", "V2-032 packet is missing source-truth authority, pause, flow, or artifact evidence.", [packetPath].filter(Boolean)),
    check(v2032FlagContractEvidence(packetContent, { allowMissingPacket }), "V2-032-FLAG-CONTRACT", "V2-032 packet proves source_truth.* flags are canonical and legacy byo_erp.* flags are inactive.", "V2-032 packet must prove source_truth.* flags are canonical and legacy byo_erp.* flags are not active guardrails.", [packetPath].filter(Boolean)),
    check(!packetChecksRequired || v2032CheckoutAuthorityEvidence(packetContent), "V2-032-CHECKOUT-AUTHORITY", "V2-032 packet proves checkout/order authority uses V2-024 published records only.", "V2-032 packet must prove checkout/order authority uses V2-024 published records only.", [packetPath].filter(Boolean)),
    check(!packetChecksRequired || v2032PublishApprovalEvidence(packetContent), "V2-032-PUBLISH-APPROVAL-AUTHORITY", "V2-032 packet proves V2-029/V2-033/V2-035 sources require V2-025 approval before publish.", "V2-032 packet must prove uploads, staged rows, and suggestions require V2-025 approval before publish.", [packetPath].filter(Boolean)),
    check(!packetChecksRequired || v2032EmergencyPauseEvidence(packetContent), "V2-032-EMERGENCY-PAUSE", "V2-032 packet proves emergency pause blocks unsafe actions while preserving reads, audit, support, and repair paths.", "V2-032 packet must prove emergency pause preserves safe reads/audit/support/repair while blocking unsafe actions.", [packetPath].filter(Boolean)),
    check(V2_032_ROLLBACK_PATTERNS.every((pattern) => pattern.test(rollbackDrill)), "V2-032-ROLLBACK-DRILL", "V2-032 rollback drill covers flag disablement, evidence preservation, and unsafe-action blocks.", "V2-032 rollback drill is missing flag disablement, evidence preservation, or unsafe-action block coverage.", [V2_032_ROLLBACK_DRILL_PATH]),
    check(checklistPathProblems.length === 0, "V2-032-FORBIDDEN-SCOPE-CHECKLIST-PATHS", "V2-032 forbidden-scope checklist release-evidence paths exist.", `V2-032 forbidden-scope checklist references missing release-evidence paths: ${checklistPathProblems.slice(0, 5).join(", ")}`, [V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH, ...checklistPathProblems]),
    check(V2_032_FORBIDDEN_SCOPE_PATTERNS.every((pattern) => pattern.test(forbiddenScopeChecklist)) && (!packetChecksRequired || v2032ForbiddenScopeEvidence(packetContent)), "V2-032-FORBIDDEN-SCOPE", "V2-032 forbidden-scope evidence covers all out-of-scope runtime surfaces.", "V2-032 forbidden-scope evidence must cover live POS/ERP, local-agent, Frappe/ERPNext/POSNext, connector marketplace, POS writeback, object-lock readiness, and AI direct-publish absence.", [V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH, packetPath].filter(Boolean)),
    check(!packetChecksRequired || (reviewerVerdictProblems.length === 0 && (parsedVerdict.verdict === "APPROVE_PRODUCTION_READY" || parsedVerdict.verdict === "BLOCK_NOT_PRODUCTION_READY")), "V2-032-REVIEWER-VERDICT", "V2-032 independent reviewer verdict artifact uses one allowed verdict with checkout-bound attestation and no conditional approval.", `V2-032 reviewer verdict is missing, conditional, malformed, stale, or has attestation problems: ${reviewerVerdictProblems.join("; ") || "review missing"}`, [V2_032_REVIEWER_VERDICT_PATH]),
    check(privacyProblems.length === 0, "V2-032-EVIDENCE-PRIVACY", "V2-032 release evidence contains no raw sensitive values.", `V2-032 release evidence contains sensitive values: ${privacyProblems.slice(0, 3).join("; ")}`, materialEvidenceArtifacts.map((artifact) => artifact.path).filter(Boolean)),
  ];

  if (packetPath) {
    checks.unshift(check(allowMissingPacket || await pathExists(join(root, packetPath)), "V2-032-REVIEWER-PACKET", "V2-032 reviewer packet exists.", "V2-032 reviewer packet is missing.", [packetPath]));
  }
  return checks;
}

function v2032CommandsBeforePacketAndFinalGate() {
  return REQUIRED_V2_032_VERIFICATION_COMMANDS.filter((command) =>
    !command.includes("production-readiness:pack -- --spec V2-032")
    && !command.includes("repo:production-ready -- --spec V2-032"));
}

function v2032CommandsBeforeFinalGate() {
  return REQUIRED_V2_032_VERIFICATION_COMMANDS.filter((command) =>
    !command.includes("repo:production-ready -- --spec V2-032"));
}

function v2032CheckoutEvidenceTrusted({ verification, packetContent, reviewerVerdict, gateEvidenceArtifacts, expectedCheckout }) {
  const stamp = verification?.reviewed_checkout;
  if (!v2032ValidCheckoutStamp(stamp)) {
    return false;
  }
  if (v2032ValidCheckoutStamp(expectedCheckout) && !v2032CheckoutStampMatches(stamp, expectedCheckout)) {
    return false;
  }
  if (!packetReferencesV2026Checkout(packetContent ?? "", stamp)) {
    return false;
  }
  if (reviewAttestationFields(reviewerVerdict ?? "").get("Reviewed Checkout") !== v2032CheckoutStampLine(stamp)) {
    return false;
  }
  return gateEvidenceArtifacts.every((artifact) => v2032MaterialArtifactMatchesCheckout(artifact.value, stamp));
}

function v2032ReviewerVerdictEvidenceProblems(content, { verification, packetContent }) {
  const problems = [];
  const fields = reviewAttestationFields(content ?? "");
  const stamp = verification?.reviewed_checkout;
  if (!v2032ValidCheckoutStamp(stamp)) {
    problems.push("verification ledger reviewed checkout is missing or invalid");
  } else if (fields.get("Reviewed Checkout") !== v2032CheckoutStampLine(stamp)) {
    problems.push("reviewed checkout digest must match verification ledger");
  }
  if (packetContent) {
    const expectedPacketSha = `sha256:${createHash("sha256").update(packetContent).digest("hex")}`;
    if (fields.get("Reviewed Packet SHA256") !== expectedPacketSha) {
      problems.push("reviewed packet SHA-256 must match reviewer packet content");
    }
  }
  return problems;
}

function v2032MaterialArtifactMatchesCheckout(value, expectedStamp) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    return false;
  }
  return v2032CheckoutStampMatches(value.reviewed_checkout, expectedStamp)
    && (!nonEmptyString(value.commit_sha) || value.commit_sha === expectedStamp.commit_sha);
}

function v2032CheckoutStampMatches(actual, expected) {
  if (!v2032ValidCheckoutStamp(actual) || !v2032ValidCheckoutStamp(expected)) {
    return false;
  }
  return actual.commit_sha === expected.commit_sha
    && actual.dirty === expected.dirty
    && actual.dirty_paths_sha256 === expected.dirty_paths_sha256
    && actual.dirty_tree_sha256 === expected.dirty_tree_sha256
    && Number(actual.dirty_path_count) === Number(expected.dirty_path_count);
}

function v2032ValidCheckoutStamp(stamp) {
  return Boolean(stamp)
    && typeof stamp === "object"
    && !Array.isArray(stamp)
    && nonEmptyString(stamp.commit_sha)
    && stamp.commit_sha !== "local-uncommitted"
    && typeof stamp.dirty === "boolean"
    && /^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_paths_sha256 ?? "")
    && /^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_tree_sha256 ?? "")
    && Number.isInteger(Number(stamp.dirty_path_count))
    && Number(stamp.dirty_path_count) >= 0
    && (!stamp.dirty || Number(stamp.dirty_path_count) > 0);
}

function v2032CheckoutStampLine(stamp) {
  return `commit_sha=${stamp.commit_sha} dirty=${stamp.dirty} dirty_paths_sha256=${stamp.dirty_paths_sha256} dirty_tree_sha256=${stamp.dirty_tree_sha256} dirty_path_count=${stamp.dirty_path_count}`;
}

async function v2032ChecklistReleasePathProblems(root, content) {
  if (!content) {
    return [V2_032_FORBIDDEN_SCOPE_CHECKLIST_PATH];
  }
  const releasePaths = [...content.matchAll(/`([^`]+)`/g)]
    .map((match) => normalizeGitPath(match[1]))
    .filter((path) => path.startsWith("docs/release/production-readiness/v2-032/"));
  const missing = [];
  for (const path of [...new Set(releasePaths)].sort()) {
    if (!await pathExists(join(root, path))) {
      missing.push(path);
    }
  }
  return missing;
}

export async function buildV2050EvidenceChecks(root, { packetPath, candidate = V2_050_CANDIDATE, currentCommit, checkoutDirty } = {}) {
  const manifestPath = `${V2_050_EVIDENCE_DIR}/release-manifest.${candidate}.json`;
  const rollbackPointerPath = `${V2_050_EVIDENCE_DIR}/rollback-pointer.${candidate}.json`;
  const verificationPath = `${V2_050_EVIDENCE_DIR}/verification-commands.json`;
  const stagingSmokePath = `${V2_050_EVIDENCE_DIR}/staging-smoke.${candidate}.json`;
  const rollbackDrillPath = `${V2_050_EVIDENCE_DIR}/rollback-drill.${candidate}.json`;
  const mobileReleasePath = `${V2_050_EVIDENCE_DIR}/mobile-release.fixture.json`;
  const easRolloutPath = `${V2_050_EVIDENCE_DIR}/eas-rollout.fixture.json`;
  const observabilityPath = `${V2_050_EVIDENCE_DIR}/observability-smoke.fixture.json`;
  const sunsetGatePath = `${V2_050_EVIDENCE_DIR}/sunset-gate.fixture.json`;
  const adminApiPath = `${V2_050_EVIDENCE_DIR}/admin-api.fixture.json`;
  const auditPayloadPath = `${V2_050_EVIDENCE_DIR}/audit-payload.fixture.json`;
  const apiPromotionPath = `${V2_050_EVIDENCE_DIR}/api-ci-promotion.json`;

  const verification = await readJsonIfExists(root, verificationPath);
  const verificationEntries = Array.isArray(verification) ? verification : verification?.commands;
  const verificationValidation = Array.isArray(verificationEntries)
    ? validateVerificationEvidence(verificationEntries, REQUIRED_V2_050_VERIFICATION_COMMANDS)
    : { ok: false, missing_commands: REQUIRED_V2_050_VERIFICATION_COMMANDS, invalid_entries: [{ command: "<ledger>", problems: ["commands array missing"] }] };
  const invalidV2050Entries = Array.isArray(verificationEntries)
    ? verificationEntries.filter((entry) => entry.exit_code !== 0 || entry.result !== "passed" || typeof entry.started_at !== "string" || typeof entry.ended_at !== "string")
    : [];
  const stagingSmoke = await readJsonIfExists(root, stagingSmokePath);
  const rollbackDrill = await readJsonIfExists(root, rollbackDrillPath);
  const manifest = await readJsonIfExists(root, manifestPath);
  const rollbackPointer = await readJsonIfExists(root, rollbackPointerPath);
  const mobileRelease = await readJsonIfExists(root, mobileReleasePath);
  const easRollout = await readJsonIfExists(root, easRolloutPath);
  const observability = await readJsonIfExists(root, observabilityPath);
  const sunsetGate = await readJsonIfExists(root, sunsetGatePath);
  const adminApi = await readJsonIfExists(root, adminApiPath);
  const auditPayload = await readJsonIfExists(root, auditPayloadPath);
  const apiPromotion = await readJsonIfExists(root, apiPromotionPath);
  const packetContent = packetPath ? await readTextIfExists(root, packetPath) : "";
  const checkoutCommit = currentCommit ?? await currentGitCommit(root);
  const dirtyCheckout = checkoutDirty ?? await currentGitDirty(root);
  const acceptedEvidenceCommit = acceptedV2050EvidenceCommit(checkoutCommit, manifest);
  const acceptedEvidenceIsImmutable = v2050EvidenceIsImmutableReleaseCandidate(acceptedEvidenceCommit, manifest);
  const ownerApprovalPath = manifest?.owner_approval_evidence?.path
    ?? (manifest?.owner_signoffs ?? []).find((signoff) => nonEmptyString(signoff?.evidence_path))?.evidence_path;
  const ownerApprovalEvidence = ownerApprovalPath ? await readJsonIfExists(root, ownerApprovalPath) : undefined;
  const materialEvidenceArtifacts = [
    { path: manifestPath, value: manifest },
    { path: rollbackPointerPath, value: rollbackPointer },
    { path: verificationPath, value: verification },
    { path: stagingSmokePath, value: stagingSmoke },
    { path: rollbackDrillPath, value: rollbackDrill },
    { path: mobileReleasePath, value: mobileRelease },
    { path: easRolloutPath, value: easRollout },
    { path: observabilityPath, value: observability },
    { path: sunsetGatePath, value: sunsetGate },
    { path: adminApiPath, value: adminApi },
    { path: auditPayloadPath, value: auditPayload },
    { path: apiPromotionPath, value: apiPromotion },
    { path: ownerApprovalPath, value: ownerApprovalEvidence },
  ];

  const rollbackControls = new Set(Array.isArray(rollbackPointer?.controls)
    ? rollbackPointer.controls.map((item) => typeof item === "string" ? item : item.control)
    : []);
  const preservedEvidence = new Set(rollbackPointer?.preserved_evidence_tables ?? []);
  const productionRows = (mobileRelease?.releases ?? []).filter((release) => release.update_channel === "production" && release.status === "production_active" && release.store_url);
  const easDecisions = easRollout?.decisions ?? [];
  const easCoverage = validateV2050EASSurfaceCoverage(easRollout);

  const checks = [
    check(v2050EvidenceMatchesCheckout({
      currentCommit: checkoutCommit,
      checkoutDirty: dirtyCheckout,
      acceptedCommit: acceptedEvidenceCommit,
      acceptedEvidenceIsImmutable,
      materialEvidenceArtifacts,
      packetContent,
    }), "V2-050-CURRENT-CHECKOUT-EVIDENCE", "V2-050 evidence matches the reviewed checkout.", "V2-050 evidence must be generated for the current checkout or an explicit immutable release candidate commit.", [packetPath, ...materialEvidenceArtifacts.map((artifact) => artifact.path)].filter(Boolean)),
    check(Boolean(verificationEntries), "V2-050-VERIFICATION-COMMANDS", "V2-050 verification ledger parsed.", "V2-050 verification ledger is missing or invalid.", [verificationPath]),
    check(verificationValidation.ok && invalidV2050Entries.length === 0, "V2-050-VERIFICATION-COMMANDS-COVERAGE", "V2-050 verification ledger covers required commands with passed timestamped entries.", `V2-050 verification ledger is missing ${verificationValidation.missing_commands.length} commands or has ${verificationValidation.invalid_entries.length + invalidV2050Entries.length} invalid entries.`, [verificationPath]),
    check(stagingSmoke?.spec_id === "V2-050" && stagingSmoke?.result === "passed", "V2-050-STAGING-SMOKE", "V2-050 staging smoke passed.", "V2-050 staging smoke proof is missing or did not pass.", [stagingSmokePath]),
    check(rollbackDrill?.spec_id === "V2-050" && rollbackDrill?.result === "passed", "V2-050-ROLLBACK-DRILL", "V2-050 rollback drill passed.", "V2-050 rollback drill proof is missing or did not pass.", [rollbackDrillPath]),
    check(manifest?.spec_id === "V2-050" && manifest?.release_candidate_id === candidate, "V2-050-RELEASE-MANIFEST", "V2-050 release manifest is present for the candidate.", "V2-050 release manifest is missing or for the wrong candidate.", [manifestPath]),
    check(rollbackPointer?.spec_id === "V2-050", "V2-050-ROLLBACK-POINTER", "V2-050 rollback pointer is present.", "V2-050 rollback pointer is missing or invalid.", [rollbackPointerPath]),
    check(v2050APIPromotionComplete(apiPromotion), "V2-050-API-CI-PROMOTION", "V2-050 API CI promotion evidence supports blocking-mode API gates.", "V2-050 API CI promotion evidence is missing or incomplete.", [apiPromotionPath]),
    check(V2_050_REQUIRED_OWNER_SIGNOFFS.every((role) => validOwnerApproval({
      role,
      ownerApprovalEvidence,
      candidate,
      acceptedCommit: acceptedEvidenceCommit,
    })), "V2-050-OWNER-APPROVALS", "API platform owner and release owner approvals are independently evidenced.", "API platform owner and release owner approvals require independent approval artifacts or validated approval evidence.", [manifestPath, ownerApprovalPath].filter(Boolean)),
    check(manifest?.production_enablement?.status === "gated", "V2-050-PRODUCTION-ENABLEMENT-GATED", "Production enablement remains gated.", "Production enablement must remain gated until post-review criteria pass.", [manifestPath]),
    check(manifest?.production_enablement?.evidence_scope === "dry_run_fixture" && manifest?.production_enablement?.live_eas_device_lab_evidence_required === true, "V2-050-PRODUCTION-LIVE-EVIDENCE-GATED", "Manifest explicitly requires live EAS and device-lab proof before production enablement.", "Manifest must not use dry-run fixtures as live production proof.", [manifestPath]),
    check(V2_050_REQUIRED_ROLLBACK_CONTROLS.every((control) => rollbackControls.has(control)) && V2_050_REQUIRED_PRESERVED_EVIDENCE.every((table) => preservedEvidence.has(table)) && exactGeneratedClientRollbackArtifacts(rollbackPointer), "V2-050-ROLLBACK-PRESERVATION", "Rollback pointer preserves required controls, evidence tables, and generated-client artifacts.", "Rollback pointer is missing required controls, evidence preservation tables, or generated-client artifacts.", [rollbackPointerPath]),
    check(productionRows.length > 0, "V2-050-MOBILE-EVIDENCE", "Mobile production release evidence is present.", "Mobile production release evidence is missing.", [mobileReleasePath]),
    check(easDecisions.length > 0 && easDecisions.some((decision) => decision.approved_by_actor_id === "role:release_owner"), "V2-050-EAS-EVIDENCE", "EAS rollout evidence includes release-owner approved decisions.", "EAS rollout release-owner evidence is missing.", [easRolloutPath]),
    check(easRollout?.evidence_class === "dry_run_fixture" && easRollout?.production_enablement_status === "gated_until_live_eas_device_lab_evidence" && easCoverage.missing.length === 0 && easCoverage.invalid.length === 0, "V2-050-EAS-SURFACE-COVERAGE", "EAS dry-run evidence covers all mobile surfaces and keeps live production proof gated.", "EAS evidence must cover all app/platform surfaces and require live EAS/device-lab proof before production enablement.", [easRolloutPath]),
    check(Boolean(observability) && Boolean(sunsetGate), "V2-050-OBSERVABILITY-EVIDENCE", "Observability and sunset gate evidence are present.", "Observability or sunset gate evidence is missing.", [observabilityPath, sunsetGatePath]),
    check(Boolean(adminApi) && Boolean(auditPayload), "V2-050-ADMIN-AUDIT-EVIDENCE", "Admin API and audit payload evidence are present.", "Admin API or audit payload evidence is missing.", [adminApiPath, auditPayloadPath]),
  ];

  if (packetPath) {
    checks.unshift(check(await pathExists(join(root, packetPath)), "V2-050-REVIEWER-PACKET", "V2-050 reviewer packet exists.", "V2-050 reviewer packet is missing.", [packetPath]));
  }
  return checks;
}

function v2004EvidenceMatchesCheckout({
  currentCommit,
  checkoutDirty,
  dirtyPathsHash,
  dirtyTreeHash,
  dirtyPathCount,
  verification,
  packetContent,
  materialEvidenceArtifacts,
}) {
  if (!v2026EvidenceMatchesCheckout({
    currentCommit,
    checkoutDirty,
    dirtyPathsHash,
    dirtyTreeHash,
    dirtyPathCount,
    verification,
    packetContent,
  })) {
    return false;
  }
  const stamp = verification?.reviewed_checkout;
  if (!stamp || typeof stamp !== "object" || Array.isArray(stamp)) {
    return false;
  }
  return materialEvidenceArtifacts.every((artifact) =>
    v2004MaterialArtifactMatchesCheckoutOrImmutable(artifact.value, stamp));
}

function v2004MaterialArtifactMatchesCheckoutOrImmutable(value, expectedStamp) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    return false;
  }
  if (v2004ArtifactReviewedCheckoutMatches(value, expectedStamp)) {
    return true;
  }
  return v2004ArtifactHasImmutableReleaseCandidateDigest(value, expectedStamp.commit_sha);
}

function v2004ArtifactReviewedCheckoutMatches(value, expectedStamp) {
  const stamp = value.reviewed_checkout;
  if (!stamp || typeof stamp !== "object" || Array.isArray(stamp)) {
    return false;
  }
  return stamp.commit_sha === expectedStamp.commit_sha
    && stamp.dirty === expectedStamp.dirty
    && stamp.dirty_paths_sha256 === expectedStamp.dirty_paths_sha256
    && stamp.dirty_tree_sha256 === expectedStamp.dirty_tree_sha256
    && Number(stamp.dirty_path_count) === Number(expectedStamp.dirty_path_count)
    && (!nonEmptyString(value.commit_sha) || value.commit_sha === expectedStamp.commit_sha);
}

function v2004ArtifactHasImmutableReleaseCandidateDigest(value, expectedCommit) {
  const candidate = value.release_candidate ?? value.immutable_release_candidate;
  if (!candidate || typeof candidate !== "object" || Array.isArray(candidate)) {
    return false;
  }
  const digest = candidate.artifact_digest ?? candidate.digest ?? value.release_candidate_digest;
  return nonEmptyString(expectedCommit)
    && candidate.immutable === true
    && candidate.commit_sha === expectedCommit
    && /^sha256:[a-f0-9]{64}$/i.test(digest ?? "")
    && validISOTimestamp(candidate.sealed_at ?? candidate.created_at);
}

async function v2004ReviewEvidenceItems(root) {
  const reviewDir = "docs/release/production-readiness/v2-004/reviews";
  let files = [];
  try {
    files = (await readdir(join(root, reviewDir))).filter((file) => file.endsWith(".md"));
  } catch {
    return [];
  }
  const items = [];
  for (const file of files) {
    const path = `${reviewDir}/${file}`;
    items.push({ path, value: await readTextIfExists(root, path) });
  }
  return items;
}

function v2004VerificationCommandArtifactsTrusted(entries) {
  if (!Array.isArray(entries) || entries.length === 0) {
    return false;
  }
  return V2_004_REQUIRED_ARTIFACT_COMMAND_MARKERS.every((marker) => {
    const entry = entries.find((item) => typeof item?.command === "string" && item.command.includes(marker));
    return Array.isArray(entry?.artifacts)
      && entry.artifacts.length > 0
      && entry.artifacts.every(v2004SafeArtifactPath);
  });
}

async function v2004SmokeTrusted(root, evidence, { candidate, mode, requestId }) {
  if (!v2004DrillBasePassed(evidence, {
    candidate,
    schemaVersions: ["production-smoke-result.v1"],
  })) {
    return false;
  }
  if (evidence.mode !== mode || evidence.request_id !== requestId) {
    return false;
  }
  const checks = Array.isArray(evidence.checks) ? evidence.checks : [];
  const executionId = evidence.smoke_execution_id ?? evidence.execution_id;
  return checks.length > 0
    && checks.every((item) => item?.status === "pass" || item?.status === "passed")
    && !v2026ReferencesFixtureEvidence(evidence)
    && Array.isArray(evidence.artifacts)
    && evidence.artifacts.length > 0
    && evidence.artifacts.every((artifact) => nonEmptyString(artifact) && !v2026ReferencesFixtureEvidence(artifact))
    && await v2004ReferencedArtifactsCorroborate(root, evidence.artifacts, {
      candidate,
      mode,
      executionId,
      sourceSystemId: evidence.source_system_id,
    });
}

async function v2004RollbackDrillTrusted(root, evidence, { candidate, controls }) {
  if (!v2004DrillBasePassed(evidence, {
    candidate,
    schemaVersions: ["v2-004.rollback-drill.v1", "production-smoke-result.v1"],
  })) {
    return false;
  }
  if (evidence.operator_role !== "role:sre_oncall") {
    return false;
  }
  const rows = Array.isArray(evidence.controls) ? evidence.controls : [];
  const controlNames = new Set(rows.map((item) => item?.control).filter(nonEmptyString));
  const preserved = new Set(Array.isArray(evidence.preserved_evidence_tables) ? evidence.preserved_evidence_tables : []);
  const rowsTrusted = controls.every((control) => controlNames.has(control))
    && V2_004_REQUIRED_PRESERVED_EVIDENCE.every((table) => preserved.has(table))
    && rows.every((row) =>
      row?.status === "pass"
      && row.drill_execution_id === evidence.drill_execution_id
      && (!row.operator_role || row.operator_role === evidence.operator_role)
      && (!row.executed_at || validISOTimestamp(row.executed_at))
      && Array.isArray(row.artifacts)
      && row.artifacts.length > 0
      && row.artifacts.every((artifact) => nonEmptyString(artifact) && !v2026ReferencesFixtureEvidence(artifact)));
  if (!rowsTrusted) {
    return false;
  }
  const artifactResults = await Promise.all(rows.map((row) => v2004ReferencedArtifactsCorroborate(root, row.artifacts, {
      candidate,
      executionId: evidence.drill_execution_id,
      sourceSystemId: evidence.source_system_id,
      operatorRole: evidence.operator_role,
      control: row.control,
    })));
  return artifactResults.every(Boolean);
}

async function v2004ReferencedArtifactsCorroborate(root, artifactPaths, expected) {
  if (!Array.isArray(artifactPaths) || artifactPaths.length === 0) {
    return false;
  }
  for (const artifactPath of artifactPaths) {
    if (!v2004TrustedArtifactPath(artifactPath)) {
      return false;
    }
    const artifact = await readJsonIfExists(root, artifactPath);
    if (!v2004ReferencedArtifactCorroborates(artifact, expected)) {
      return false;
    }
  }
  return true;
}

function v2004TrustedArtifactPath(value) {
  return v2004SafeArtifactPath(value)
    && value.startsWith(`${V2_004_EVIDENCE_DIR}/`)
    && !v2026ReferencesFixtureEvidence(value);
}

function v2004ReferencedArtifactCorroborates(artifact, expected) {
  if (!artifact || typeof artifact !== "object" || Array.isArray(artifact)) {
    return false;
  }
  if (validateNoV2026SensitiveEvidence(artifact, "V2-004 staging evidence").length > 0) {
    return false;
  }
  if (v2026ReferencesFixtureEvidence(artifact) || !v2026TrustedStagingProvenance(artifact)) {
    return false;
  }
  if (artifact.spec_id !== undefined && artifact.spec_id !== "V2-004") {
    return false;
  }
  if (artifact.environment !== undefined && artifact.environment !== "staging") {
    return false;
  }
  if (artifact.window !== undefined && artifact.window !== expected.candidate) {
    return false;
  }
  if (expected.mode && artifact.mode !== undefined && artifact.mode !== expected.mode) {
    return false;
  }
  if (expected.control && artifact.control !== undefined && artifact.control !== expected.control) {
    return false;
  }
  const artifactExecutionId = artifact.execution_id ?? artifact.smoke_execution_id ?? artifact.drill_execution_id ?? artifact.export_id ?? artifact.provenance?.execution_id;
  if (nonEmptyString(expected.executionId) && artifactExecutionId !== expected.executionId) {
    return false;
  }
  const artifactSourceSystemId = artifact.source_system_id ?? artifact.provenance?.source_system_id;
  if (nonEmptyString(expected.sourceSystemId) && artifactSourceSystemId !== expected.sourceSystemId) {
    return false;
  }
  if (expected.operatorRole && artifact.operator_role !== undefined && artifact.operator_role !== expected.operatorRole) {
    return false;
  }
  const artifactStatus = artifact.status ?? artifact.result;
  if (artifactStatus !== undefined && artifactStatus !== "pass" && artifactStatus !== "passed") {
    return false;
  }
  const observedAt = artifact.observed_at ?? artifact.checked_at ?? artifact.executed_at ?? artifact.captured_at;
  return validISOTimestamp(observedAt);
}

function v2004DrillBasePassed(evidence, { candidate, schemaVersions }) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (!schemaVersions.includes(evidence.schema_version)) {
    return false;
  }
  if (evidence.spec_id !== "V2-004") {
    return false;
  }
  if (evidence.window !== candidate || evidence.environment !== "staging") {
    return false;
  }
  if (evidence.result !== "passed" && evidence.result !== "pass") {
    return false;
  }
  if (evidence.privacy_classification !== undefined && evidence.privacy_classification !== "internal_operational") {
    return false;
  }
  if (!v2026TrustedStagingProvenance(evidence)) {
    return false;
  }
  const checkedAt = evidence.checked_at ?? evidence.executed_at ?? evidence.captured_at;
  return validISOTimestamp(checkedAt);
}

function v2004ManifestGatesProduction(manifest, candidate) {
  if (!manifest || typeof manifest !== "object" || Array.isArray(manifest)) {
    return false;
  }
  if (manifest.spec_id !== "V2-004" || manifest.environment !== "staging") {
    return false;
  }
  if (manifest.release_candidate_id === "fixture-v2-004" || v2026ReferencesFixtureEvidence(manifest)) {
    return false;
  }
  if (manifest.release_candidate_id !== candidate) {
    return false;
  }
  const production = manifest.production_enablement ?? {};
  return production.status === "gated"
    && production.trusted_staging_smoke_required === true
    && production.trusted_rollback_drill_required === true
    && production.fixture_evidence_allowed_as_production_ready === false;
}

function v2004GateEvidencePassed(evidence, gate) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (evidence.spec_id !== undefined && evidence.spec_id !== "V2-004") {
    return false;
  }
  const acceptedGates = gate === "observability-gate" ? new Set([gate, "repo:observability"]) : new Set([gate]);
  if (evidence.gate !== undefined && !acceptedGates.has(evidence.gate)) {
    return false;
  }
  const status = evidence.status ?? evidence.result;
  if (status !== "pass" && status !== "passed") {
    return false;
  }
  if (Array.isArray(evidence.checks) && evidence.checks.some((item) => item?.status !== "pass" && item?.status !== "passed")) {
    return false;
  }
  return true;
}

function v2004SafeArtifactPath(value) {
  return nonEmptyString(value)
    && !value.includes("://")
    && !value.startsWith("/")
    && !isAbsolute(value)
    && !value.includes("\\")
    && !value.includes("..")
    && (
      value.startsWith(`${V2_004_EVIDENCE_DIR}/`)
      || value.startsWith("infra/observability/")
      || value.startsWith("ops/runbooks/")
      || value.startsWith("services/core/")
      || value.startsWith("packages/")
      || value.startsWith("scripts/")
      || value.startsWith("docs/release/production-readiness/v2-004/")
    );
}

function v2026AuthE2ESmokePassed(evidence, candidate) {
  if (!v2026DrillBasePassed(evidence, {
    candidate,
    mode: "auth-e2e",
    schemaVersions: ["production-smoke-result.v1"],
  })) {
    return false;
  }
  if (evidence.request_id !== "req_v2_026_e2e_001") {
    return false;
  }
  const checks = Array.isArray(evidence.checks) ? evidence.checks : [];
  const allChecksPassed = checks.length > 0
    && checks.every((item) => item?.status === "pass" || item?.status === "passed");
  const requiredCodesPresent = ["V2-026-AUTH-E2E-PROVENANCE"]
    .every((code) => checks.some((item) => item?.code === code));
  const requiredScenariosPresent = V2_026_AUTH_E2E_SCENARIOS.every((scenario) =>
    checks.some((item) =>
      item?.code === "V2-026-AUTH-E2E-SCENARIO"
      && typeof item.message === "string"
      && item.message.includes(scenario)));
  return allChecksPassed
    && requiredCodesPresent
    && requiredScenariosPresent
    && evidence.artifact_path === `${V2_026_EVIDENCE_DIR}/auth-e2e.${candidate}.json`
    && v2026SmokeArtifactListIncludes(evidence, `${V2_026_EVIDENCE_DIR}/auth-e2e.${candidate}.json`);
}

function v2026RateLimitCapacityPassed(evidence, candidate) {
  if (!v2026DrillBasePassed(evidence, {
    candidate,
    mode: "auth-rate-limit-capacity",
    schemaVersions: ["production-smoke-result.v1"],
  })) {
    return false;
  }
  if (evidence.request_id !== "req_v2_026_rate_limit_capacity_001") {
    return false;
  }
  const checks = Array.isArray(evidence.checks) ? evidence.checks : [];
  const allChecksPassed = checks.length > 0
    && checks.every((item) => item?.status === "pass" || item?.status === "passed");
  const requiredCodesPresent = V2_026_RATE_LIMIT_CAPACITY_CODES
    .every((code) => checks.some((item) => item?.code === code));
  return allChecksPassed
    && requiredCodesPresent
    && evidence.artifact_path === `${V2_026_EVIDENCE_DIR}/rate-limit-capacity.${candidate}.json`
    && v2026SmokeArtifactListIncludes(evidence, `${V2_026_EVIDENCE_DIR}/rate-limit-capacity.${candidate}.json`);
}

function v2026SmokeArtifactListIncludes(evidence, path) {
  return Array.isArray(evidence?.artifacts)
    && evidence.artifacts.includes(path);
}

async function v2026VerificationArtifactsConsistent(root, entries) {
  for (const entry of entries) {
    for (const artifactPath of entry.artifacts ?? []) {
      if (typeof artifactPath !== "string" || !artifactPath.endsWith(".json")) {
        continue;
      }
      const artifact = await readJsonPayloadIfExists(root, artifactPath);
      if (!v2026VerificationArtifactPassed(artifact)) {
        return false;
      }
    }
  }
  return true;
}

function v2026VerificationArtifactPassed(artifact) {
  if (!artifact || typeof artifact !== "object" || Array.isArray(artifact)) {
    return false;
  }
  const status = artifact.status ?? artifact.result;
  if (status !== undefined && status !== "pass" && status !== "passed") {
    return false;
  }
  if (Number(artifact.summary?.failed ?? 0) !== 0) {
    return false;
  }
  if (Array.isArray(artifact.checks) && artifact.checks.some((item) => !v2026NonFailingCheckStatus(item?.status))) {
    return false;
  }
  return true;
}

function v2026NonFailingCheckStatus(status) {
  return status === "pass" || status === "passed" || status === "not_applicable";
}

function v2026EvidenceMatchesCheckout({ currentCommit, checkoutDirty, dirtyPathsHash, dirtyTreeHash, dirtyPathCount, verification, packetContent }) {
  if (!nonEmptyString(currentCommit)) {
    return true;
  }
  const stamp = verification?.reviewed_checkout;
  if (!stamp || typeof stamp !== "object" || Array.isArray(stamp)) {
    return false;
  }
  if (stamp.commit_sha !== currentCommit) {
    return false;
  }
  if (stamp.dirty !== Boolean(checkoutDirty)) {
    return false;
  }
  if (stamp.dirty_paths_sha256 !== dirtyPathsHash || !/^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_paths_sha256 ?? "")) {
    return false;
  }
  if (stamp.dirty_tree_sha256 !== dirtyTreeHash || !/^sha256:[a-f0-9]{64}$/i.test(stamp.dirty_tree_sha256 ?? "")) {
    return false;
  }
  if (Number(stamp.dirty_path_count) !== Number(dirtyPathCount)) {
    return false;
  }
  if (checkoutDirty && Number(stamp.dirty_path_count) <= 0) {
    return false;
  }
  if (packetContent && !packetReferencesCommit(packetContent, currentCommit)) {
    return false;
  }
  if (packetContent && !packetReferencesV2026Checkout(packetContent, stamp)) {
    return false;
  }
  return true;
}

function packetReferencesV2026Checkout(packetContent, stamp) {
  const expected = `Evidence Checkout: commit_sha=${stamp.commit_sha} dirty=${stamp.dirty} dirty_paths_sha256=${stamp.dirty_paths_sha256} dirty_tree_sha256=${stamp.dirty_tree_sha256} dirty_path_count=${stamp.dirty_path_count}`;
  return packetContent.includes(expected);
}

function v2026GateEvidencePassed(evidence, gate) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (evidence.spec_id !== undefined && evidence.spec_id !== "V2-026") {
    return false;
  }
  if (evidence.gate !== undefined && evidence.gate !== gate) {
    return false;
  }
  const status = evidence.status ?? evidence.result;
  if (status !== "pass" && status !== "passed") {
    return false;
  }
  if (Array.isArray(evidence.checks) && evidence.checks.some((item) => item?.status !== "pass" && item?.status !== "passed")) {
    return false;
  }
  return true;
}

function v2032GateEvidencePassed(evidence, gate) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (evidence.spec_id !== undefined && evidence.spec_id !== "V2-032") {
    return false;
  }
  if (evidence.gate !== undefined && evidence.gate !== gate) {
    return false;
  }
  if (evidence.gate_id !== undefined && evidence.gate_id !== gate && evidence.gate_id !== gate.replace(/[^A-Za-z0-9]+/g, "-")) {
    return false;
  }
  const status = evidence.status ?? evidence.result;
  if (status !== "pass" && status !== "passed") {
    return false;
  }
  if (Number(evidence.exit_code ?? 0) !== 0) {
    return false;
  }
  if (Array.isArray(evidence.checks) && evidence.checks.some((item) => item?.status === "fail" || item?.status === "failed")) {
    return false;
  }
  const failed = evidence.summary?.failed;
  if (failed !== undefined && Number(failed) !== 0) {
    return false;
  }
  return true;
}

function v2032FlagContractEvidence(packetContent, { allowMissingPacket = false } = {}) {
  if (allowMissingPacket) {
    return true;
  }
  return /source_truth\.guardrail_checks\.enabled/.test(packetContent)
    && /source_truth\.import_emergency_pause/.test(packetContent)
    && /source_truth\.diagnostics\.enabled/.test(packetContent)
    && /byo_erp\.\*.*not active|legacy\s+byo_erp\.\*.*inactive|legacy\s+byo_erp\.\*.*not active/i.test(packetContent);
}

function v2032CheckoutAuthorityEvidence(packetContent) {
  return /checkout\/order creation uses V2-024 published records only/i.test(packetContent)
    && /upload files?.*staged rows?.*AI suggestions?.*POS files?.*search projections?.*caches?.*support diagnostics/i.test(packetContent);
}

function v2032PublishApprovalEvidence(packetContent) {
  return /V2-029 uploads, V2-033 staged rows, and V2-035 suggestions cannot publish without V2-025 approval/i.test(packetContent);
}

function v2032EmergencyPauseEvidence(packetContent) {
  return /source_truth\.import_emergency_pause/.test(packetContent)
    && /blocks unsafe new .* while preserving existing published reads, audit\/event history, support diagnostics .* repair paths/i.test(packetContent);
}

function v2032ForbiddenScopeEvidence(packetContent) {
  return /forbidden-scope-checklist\.md/i.test(packetContent);
}

function v2026SecurityGateEvidencePassed(evidence) {
  if (!v2026GateEvidencePassed(evidence, "security-gate")) {
    return false;
  }
  const codes = new Set((Array.isArray(evidence.checks) ? evidence.checks : [])
    .map((check) => check?.code)
    .filter(nonEmptyString));
  return V2_026_REQUIRED_SECURITY_CHECK_CODES.every((code) => codes.has(code))
    && validateNoV2026SensitiveEvidence(evidence, "security-gate").length === 0;
}

async function v2026ProviderOutageDrillPassed(root, evidence, candidate) {
  if (!v2026DrillBasePassed(evidence, {
    candidate,
    mode: "auth-provider-outage",
    schemaVersions: ["v2-026.provider-outage-drill.v1", "production-smoke-result.v1"],
  })) {
    return false;
  }
  const scenarios = Array.isArray(evidence.scenarios) ? evidence.scenarios : [];
  for (const component of V2_026_PROVIDER_OUTAGE_COMPONENTS) {
    const scenario = scenarios.find((item) => item?.component === component);
    const trusted = scenario?.status === "pass"
      && scenario.fail_closed === true
      && scenario.no_downstream_mutation === true
      && scenario.audit_written === true
      && scenario.metric_written === true
      && nonEmptyString(scenario.staging_export_id)
      && scenario.dashboard_checked === true
      && scenario.alert_rule_evaluated === true
      && trustedStagingQueryResults(scenario.query_results)
      && queryResultsUseExpectedMetric(scenario.query_results, v2026ProviderOutageMetricQuery(component))
      && nonEmptyString(scenario.problem_code)
      && Array.isArray(scenario.artifacts)
      && v2026TrustedDrillArtifactRefs(scenario.artifacts)
      && await v2026StagingArtifactsTrusted(root, scenario.artifacts, {
        export_id: scenario.staging_export_id,
        source: "staging_provider_outage_drill",
        component,
        query_results: scenario.query_results,
        observed_values: {
          fail_closed: true,
          no_downstream_mutation: true,
          audit_written: true,
          metric_written: true,
          dashboard_checked: true,
          alert_rule_evaluated: true,
        },
      });
    if (!trusted) return false;
  }
  return true;
}

async function v2026RollbackDrillPassed(root, evidence, candidate) {
  if (!v2026DrillBasePassed(evidence, {
    candidate,
    mode: "auth-rollback",
    schemaVersions: ["v2-026.rollback-drill.v1", "production-smoke-result.v1"],
  })) {
    return false;
  }
  const rows = Array.isArray(evidence.disabled_action_behavior) ? evidence.disabled_action_behavior : [];
  for (const action of V2_026_ROLLBACK_ACTIONS) {
    const row = rows.find((item) => item?.action === action);
    const trusted = row?.status === "pass"
      && ["auth.step_up_required", "auth.step_up_action_disabled", "auth.step_up_unavailable"].includes(row.problem_code)
      && row.no_downstream_mutation === true
      && row.audit_written === true
      && row.metric_written === true
      && nonEmptyString(row.staging_export_id)
      && row.dashboard_checked === true
      && row.alert_rule_evaluated === true
      && trustedStagingQueryResults(row.query_results)
      && queryResultsUseExpectedMetric(row.query_results, v2026RollbackMetricQuery(action))
      && Number.isFinite(Number(row.support_dashboard_visible_within_minutes))
      && Number(row.support_dashboard_visible_within_minutes) >= 0
      && Number(row.support_dashboard_visible_within_minutes) <= 5
      && row.reenable_requires_same_approval_gate === true
      && Array.isArray(row.artifacts)
      && v2026TrustedDrillArtifactRefs(row.artifacts)
      && await v2026StagingArtifactsTrusted(root, row.artifacts, {
        export_id: row.staging_export_id,
        source: "staging_auth_rollback_drill",
        action,
        query_results: row.query_results,
        observed_values: {
          no_downstream_mutation: true,
          audit_written: true,
          metric_written: true,
          dashboard_checked: true,
          alert_rule_evaluated: true,
          support_dashboard_visible_within_minutes: Number(row.support_dashboard_visible_within_minutes),
          reenable_requires_same_approval_gate: true,
        },
      });
    if (!trusted) return false;
  }
  return true;
}

function v2026TrustedDrillArtifactRefs(artifacts) {
  const prefix = `${V2_026_EVIDENCE_DIR}/artifacts/`;
  return Array.isArray(artifacts)
    && artifacts.length > 0
    && artifacts.every((artifact) =>
      nonEmptyString(artifact)
      && artifact.startsWith(prefix)
      && artifact.endsWith(".json")
      && !artifact.includes("://")
      && !artifact.startsWith("/")
      && !artifact.includes(".."));
}

async function v2026StagingArtifactsTrusted(root, artifacts, expected) {
  let matched = false;
  for (const artifact of artifacts ?? []) {
    if (!nonEmptyString(artifact) || artifact.includes("://") || artifact.startsWith("/") || artifact.includes("..")) {
      return false;
    }
    const parsed = await readJsonIfExists(root, artifact);
    if (!v2026StagingArtifactTrusted(parsed, expected)) {
      return false;
    }
    matched = true;
  }
  return matched;
}

function v2026StagingArtifactTrusted(artifact, expected) {
  if (validateNoV2026SensitiveEvidence(artifact, "staging artifact").length > 0) return false;
  if (artifact?.schema_version !== "v2-026.staging-export-artifact.v1") return false;
  if (artifact.export_id !== expected.export_id) return false;
  if (artifact.source !== expected.source) return false;
  if (!nonEmptyString(artifact.source_system_id)) return false;
  if (!validISOTimestamp(artifact.captured_at)) return false;
  if (!validISOTimestamp(artifact.query_window?.start) || !validISOTimestamp(artifact.query_window?.end)) return false;
  if (expected.component && artifact.component !== expected.component) return false;
  if (expected.action && artifact.action !== expected.action) return false;
  if (!queryResultsCover(artifact.query_results, expected.query_results)) return false;
  const observed = artifact.observed_values ?? {};
  for (const [key, value] of Object.entries(expected.observed_values ?? {})) {
    if (observed[key] !== value) return false;
  }
  const requiredRecords = {
    ...(expected.observed_values ?? {}),
    audit_events: 1,
    metric_samples: 1,
  };
  return Number(observed.metric_samples) > 0
    && Number(observed.audit_events) > 0
    && stagingEvidenceRecordsCover(artifact.evidence_records, requiredRecords);
}

function queryResultsCover(actual, expected) {
  if (!Array.isArray(actual) || actual.length === 0 || !Array.isArray(expected) || expected.length === 0) {
    return false;
  }
  const actualByID = new Map(actual.map((result) => [result.query_id, result]));
  return expected.every((result) => {
    const match = actualByID.get(result.query_id);
    return Boolean(match)
      && match.query === result.query
      && Number(match.data_points) >= Number(result.data_points)
      && Number(match.data_points) > 0
      && isTrustedStagingEvidenceSource(match.source)
      && nonEmptyString(match.query)
      && validISOTimestamp(match.executed_at);
  });
}

function queryResultsUseExpectedMetric(results, expectedQuery) {
  return nonEmptyString(expectedQuery)
    && Array.isArray(results)
    && results.some((result) => result?.query === expectedQuery);
}

function v2026ProviderOutageMetricQuery(component) {
  return V2_026_PROVIDER_OUTAGE_QUERIES.get(component) ?? "";
}

function v2026RollbackMetricQuery(action) {
  const actionKey = V2_026_ROLLBACK_ACTION_KEYS.get(action);
  if (!actionKey) return "";
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

function trustedStagingQueryResults(results) {
  return Array.isArray(results)
    && results.length > 0
    && results.every((result) =>
      nonEmptyString(result.query_id)
      && Number(result.data_points) > 0
      && isTrustedStagingEvidenceSource(result.source)
      && nonEmptyString(result.query)
      && validISOTimestamp(result.executed_at));
}

function stagingEvidenceRecordsCover(records, expectedValues) {
  if (!Array.isArray(records) || records.length === 0) {
    return false;
  }
  return Object.entries(expectedValues ?? {}).every(([assertion, expected]) =>
    records.some((record) => stagingEvidenceRecordCovers(record, assertion, expected)));
}

function stagingEvidenceRecordCovers(record, assertion, expected) {
  if (record?.assertion !== assertion) return false;
  if (record.status !== "pass") return false;
  if (!isTrustedStagingEvidenceSource(record.source)) return false;
  if (!validISOTimestamp(record.observed_at)) return false;
  if (typeof expected === "boolean") {
    return record.value === expected;
  }
  if (Number.isFinite(Number(expected))) {
    const value = Number(record.value ?? record.count);
    if (!Number.isFinite(value)) return false;
    if (assertion === "support_dashboard_visible_within_minutes") {
      return value >= 0 && value <= Number(expected);
    }
    return value >= Number(expected);
  }
  return record.value === expected;
}

function isTrustedStagingEvidenceSource(source) {
  if (!nonEmptyString(source)) {
    return false;
  }
  return !/(?:fixture|local|repo|placeholder|mock|dry[_-]?run|self[_-]?attested)/i.test(source);
}

function v2026DrillBasePassed(evidence, { candidate, mode, schemaVersions }) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) {
    return false;
  }
  if (validateNoV2026SensitiveEvidence(evidence, "drill evidence").length > 0) {
    return false;
  }
  if (!schemaVersions.includes(evidence.schema_version)) {
    return false;
  }
  if (evidence.spec_id !== "V2-026") {
    return false;
  }
  if (evidence.window !== undefined && evidence.window !== candidate) {
    return false;
  }
  if (evidence.environment !== undefined && evidence.environment !== "staging") {
    return false;
  }
  if (evidence.mode !== undefined && evidence.mode !== mode) {
    return false;
  }
  if (evidence.result !== "passed") {
    return false;
  }
  if (!v2026TrustedStagingProvenance(evidence) || v2026ReferencesFixtureEvidence(evidence)) {
    return false;
  }
  if (evidence.operator_role !== undefined && evidence.operator_role !== "role:sre_oncall") {
    return false;
  }
  if (evidence.privacy_classification !== undefined && evidence.privacy_classification !== "internal_operational") {
    return false;
  }
  const executedAt = evidence.executed_at ?? evidence.checked_at;
  return validISOTimestamp(executedAt);
}

function v2026TrustedStagingProvenance(evidence) {
  const source = evidence.evidence_source ?? evidence.provenance?.source ?? evidence.source;
  const executionID = evidence.execution_id ?? evidence.drill_execution_id ?? evidence.smoke_execution_id ?? evidence.provenance?.execution_id;
  const sourceSystemID = evidence.source_system_id ?? evidence.provenance?.source_system_id;
  return isTrustedStagingEvidenceSource(source)
    && nonEmptyString(executionID)
    && !/(?:fixture|local|repo|placeholder|mock|dry[_-]?run|self[_-]?attested)/i.test(executionID)
    && nonEmptyString(sourceSystemID);
}

function v2026ReferencesFixtureEvidence(value) {
  if (value === null || value === undefined) {
    return false;
  }
  if (typeof value === "string") {
    return /(?:^|[\\/._-])fixture(?:[\\/._-]|$)|local[_-]?fixture|dry[_-]?run|mock/i.test(value);
  }
  if (typeof value !== "object") {
    return false;
  }
  if (Array.isArray(value)) {
    return value.some((item) => v2026ReferencesFixtureEvidence(item));
  }
  return Object.values(value).some((item) => v2026ReferencesFixtureEvidence(item));
}

async function v2026EvidencePrivacyProblems(root, evidenceItems, { localArtifactPath = v2026LocalEvidenceArtifactPath, sensitiveOptions = {} } = {}) {
  const problems = [];
  const scannedArtifactPaths = new Set();
  const pendingArtifactPaths = [];
  for (const item of evidenceItems) {
    if (item.value !== undefined) {
      problems.push(...validateNoV2026SensitiveEvidence(item.value, item.path, sensitiveOptions));
    }
    for (const artifactPath of v2026ArtifactPaths(item.value, { localArtifactPath })) {
      pendingArtifactPaths.push(artifactPath);
    }
  }
  while (pendingArtifactPaths.length > 0) {
    const artifactPath = pendingArtifactPaths.shift();
    if (!artifactPath || scannedArtifactPaths.has(artifactPath)) continue;
    scannedArtifactPaths.add(artifactPath);
    const artifact = await readArtifactIfExists(root, artifactPath);
    if (artifact !== undefined) {
      problems.push(...validateNoV2026SensitiveEvidence(artifact, artifactPath, sensitiveOptions));
      for (const nestedArtifactPath of v2026ArtifactPaths(artifact, { localArtifactPath })) {
        if (!scannedArtifactPaths.has(nestedArtifactPath)) {
          pendingArtifactPaths.push(nestedArtifactPath);
        }
      }
    }
  }
  return problems;
}

function v2026ArtifactPaths(value, { localArtifactPath = v2026LocalEvidenceArtifactPath } = {}) {
  const paths = [];
  collectV2026ArtifactPaths(value, paths, localArtifactPath);
  return paths;
}

function collectV2026ArtifactPaths(value, paths, localArtifactPath) {
  if (!value || typeof value !== "object") {
    return;
  }
  if (Array.isArray(value)) {
    for (const item of value) collectV2026ArtifactPaths(item, paths, localArtifactPath);
    return;
  }
  if (Array.isArray(value.artifacts)) {
    for (const artifact of value.artifacts) {
      if (localArtifactPath(artifact)) {
        paths.push(artifact);
      }
    }
  }
  for (const child of Object.values(value)) {
    collectV2026ArtifactPaths(child, paths, localArtifactPath);
  }
}

function v2004LocalEvidenceArtifactPath(value) {
  return typeof value === "string"
    && !value.includes("://")
    && !value.startsWith("/")
    && !isAbsolute(value)
    && !value.includes("..")
    && (
      value.startsWith(`${V2_004_EVIDENCE_DIR}/`)
      || value.startsWith("artifacts/")
    );
}

function v2026LocalEvidenceArtifactPath(value) {
  return typeof value === "string"
    && !value.includes("://")
    && !value.startsWith("/")
    && !isAbsolute(value)
    && !value.includes("..")
    && (
      value.startsWith(`${V2_026_EVIDENCE_DIR}/`)
      || value.startsWith("artifacts/")
    );
}

function v2032LocalEvidenceArtifactPath(value) {
  return typeof value === "string"
    && !value.includes("://")
    && !value.startsWith("/")
    && !isAbsolute(value)
    && !value.includes("..")
    && (
      value.startsWith(`${V2_032_EVIDENCE_DIR}/`)
      || value.startsWith("artifacts/")
    );
}

function validOwnerApproval({ role, ownerApprovalEvidence, candidate, acceptedCommit }) {
  const artifactApproval = (ownerApprovalEvidence?.approvals ?? []).find((approval) => approval?.role === role);
  if (artifactApproval) {
    return ownerApprovalEvidence?.schema_version === "owner-approval-evidence.v1"
      && ownerApprovalEvidence?.spec_id === "V2-050"
      && ownerApprovalEvidence?.release_candidate_id === candidate
      && (!acceptedCommit || ownerApprovalEvidence?.commit_sha === acceptedCommit)
      && artifactApproval.status === "approved"
      && nonEmptyString(artifactApproval.approval_id)
      && !artifactApproval.approval_id.toLowerCase().includes("dry-run")
      && nonEmptyString(artifactApproval.approved_by_actor_id)
      && validISOTimestamp(artifactApproval.approved_at)
      && artifactApproval.evidence_source === "independent_owner_approval_artifact";
  }
  return false;
}

function acceptedV2050EvidenceCommit(currentCommit, manifest) {
  const manifestCommit = manifest?.commit_sha;
  if (!nonEmptyString(manifestCommit) || manifestCommit === "local-uncommitted") {
    return undefined;
  }
  if (nonEmptyString(currentCommit) && manifestCommit === currentCommit.trim()) {
    return manifestCommit;
  }
  if (v2050EvidenceIsImmutableReleaseCandidate(manifestCommit, manifest)) {
    return manifestCommit;
  }
  return undefined;
}

function v2050EvidenceIsImmutableReleaseCandidate(commit, manifest) {
  const releaseCandidate = manifest?.release_candidate;
  return nonEmptyString(commit)
    && releaseCandidate?.immutable === true
    && releaseCandidate?.commit_sha === commit
    && manifest?.commit_sha === commit
    && validISOTimestamp(releaseCandidate?.sealed_at)
    && /^sha256:[a-f0-9]{64}$/i.test(releaseCandidate?.artifact_digest ?? "");
}

function v2050EvidenceMatchesCheckout({ currentCommit, checkoutDirty, acceptedCommit, acceptedEvidenceIsImmutable, materialEvidenceArtifacts, packetContent }) {
  if (!nonEmptyString(currentCommit)) {
    return true;
  }
  const expected = acceptedCommit;
  if (!nonEmptyString(expected)) {
    return false;
  }
  if (checkoutDirty && !acceptedEvidenceIsImmutable) {
    return false;
  }
  const presentArtifacts = materialEvidenceArtifacts.filter((artifact) => artifact.value !== undefined);
  if (presentArtifacts.length === 0 || presentArtifacts.some((artifact) => !evidenceArtifactMatchesCommit(artifact.value, expected))) {
    return false;
  }
  if (packetContent && !packetReferencesCommit(packetContent, expected)) {
    return false;
  }
  return true;
}

function evidenceArtifactMatchesCommit(value, expected) {
  if (!value || typeof value !== "object" || Array.isArray(value)) {
    return false;
  }
  return value.commit_sha === expected && value.commit_sha !== "local-uncommitted";
}

function packetReferencesCommit(packetContent, expected) {
  return new RegExp(`^Commit SHA:\\s*${escapeRegExp(expected)}\\s*$`, "m").test(packetContent);
}

function exactGeneratedClientRollbackArtifacts(rollbackPointer) {
  const artifacts = rollbackPointer?.generated_client_artifacts;
  if (!Array.isArray(artifacts) || artifacts.length !== V2_050_REQUIRED_GENERATED_CLIENT_ARTIFACTS.length) {
    return false;
  }
  const artifactSet = new Set(artifacts);
  return artifacts.every((artifact) => typeof artifact === "string")
    && V2_050_REQUIRED_GENERATED_CLIENT_ARTIFACTS.every((artifact) => artifactSet.has(artifact));
}

function nonEmptyString(value) {
  return typeof value === "string" && value.trim().length > 0;
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function validISOTimestamp(value) {
  const parsed = Date.parse(value);
  return typeof value === "string" && Number.isFinite(parsed) && value.includes("T");
}

function v2050APIPromotionComplete(evidence) {
  return evidence?.schema_version === "api-ci-promotion.v1"
    && evidence?.spec_id === "V2-050"
    && atLeastDaysBetween(evidence.warning_mode_started_at, evidence.blocking_promoted_at, 7)
    && evidence.signoffs?.api_platform_owner?.approved === true
    && evidence.signoffs?.release_owner?.approved === true
    && Number(evidence.zero_blocking_warnings_business_days) >= 5
    && evidence.generated_client_diff_clean === true
    && evidence.old_client_fixtures_passing === true
    && Number(evidence.non_blocking_flaky_warning_rate) < 0.01
    && evidence.no_request_or_response_bodies === true;
}

function atLeastDaysBetween(start, end, days) {
  const startTime = Date.parse(start);
  const endTime = Date.parse(end);
  return Number.isFinite(startTime) && Number.isFinite(endTime) && endTime - startTime >= days * 24 * 60 * 60 * 1000;
}

function validateV2050EASSurfaceCoverage(easRollout) {
  const rows = Array.isArray(easRollout?.covered_surfaces) ? easRollout.covered_surfaces : [];
  const seen = new Set();
  const invalid = [];
  for (const row of rows) {
    const key = `${row.app}/${row.platform}`;
    seen.add(key);
    for (const field of ["app", "platform", "staging_smoke_id", "production_rollout_evidence_id", "device_lab_evidence_status"]) {
      if (row[field] === undefined || row[field] === null || row[field] === "") {
        invalid.push({ surface_key: key, missing: field });
      }
    }
    if (row.device_lab_evidence_status !== "required_before_production_enablement") {
      invalid.push({ surface_key: key, expected_device_lab_status: "required_before_production_enablement", actual: row.device_lab_evidence_status ?? null });
    }
  }
  return {
    missing: V2_050_REQUIRED_EAS_SURFACES.filter((surface) => !seen.has(surface)),
    invalid,
  };
}

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

async function readJsonIfExists(root, path) {
  try {
    return JSON.parse(await readFile(join(root, path), "utf8"));
  } catch {
    return undefined;
  }
}

async function readJsonPayloadIfExists(root, path) {
  try {
    const content = decodeText(await readFile(join(root, path)));
    try {
      return JSON.parse(content);
    } catch {
      const schemaIndex = content.indexOf("\"schema_version\"");
      const objectStart = schemaIndex >= 0
        ? content.lastIndexOf("{", schemaIndex)
        : content.indexOf("{");
      const objectEnd = content.lastIndexOf("}");
      if (objectStart === -1 || objectEnd < objectStart) {
        return undefined;
      }
      return JSON.parse(content.slice(objectStart, objectEnd + 1));
    }
  } catch {
    return undefined;
  }
}

async function readArtifactIfExists(root, path) {
  try {
    const content = decodeText(await readFile(join(root, path)));
    try {
      return JSON.parse(content);
    } catch {
      return content;
    }
  } catch {
    return undefined;
  }
}

function decodeText(buffer) {
  const sample = buffer.subarray(0, Math.min(buffer.length, 200));
  const nullBytes = [...sample].filter((byte) => byte === 0).length;
  return nullBytes > sample.length / 4 ? buffer.toString("utf16le") : buffer.toString("utf8");
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch {
    return "";
  }
}

export async function currentV2004ReviewedCheckout(root) {
  const commitSha = await currentGitCommit(root);
  const dirtyStatus = await currentGitDirtyStatus(root, V2_004_CHECKOUT_STAMP_CARRIER_PATHS, {
    includeStampCarrierContent: false,
  });
  return {
    commit_sha: commitSha,
    dirty: dirtyStatus.dirty,
    dirty_paths_sha256: dirtyStatus.hash,
    dirty_tree_sha256: dirtyStatus.treeHash,
    dirty_path_count: dirtyStatus.count,
  };
}

export async function currentV2024ReviewedCheckout(root) {
  const commitSha = await currentGitCommit(root);
  const dirtyStatus = await currentGitDirtyStatus(root, V2_024_CHECKOUT_STAMP_CARRIER_PATHS, {
    contentCarrierPaths: V2_024_CHECKOUT_STAMP_CONTENT_PATHS,
    hashStampCarrierContentWhenClean: true,
  });
  return {
    commit_sha: commitSha,
    dirty: dirtyStatus.dirty,
    dirty_paths_sha256: dirtyStatus.hash,
    dirty_tree_sha256: dirtyStatus.treeHash,
    dirty_path_count: dirtyStatus.count,
  };
}

export async function currentV2032ReviewedCheckout(root) {
  const commitSha = await currentGitCommit(root);
  const dirtyStatus = await currentGitDirtyStatus(root, V2_032_CHECKOUT_STAMP_CARRIER_PATHS, {
    contentCarrierPaths: V2_032_CHECKOUT_STAMP_CONTENT_PATHS,
    hashStampCarrierContentWhenClean: true,
  });
  return {
    commit_sha: commitSha,
    dirty: dirtyStatus.dirty,
    dirty_paths_sha256: dirtyStatus.hash,
    dirty_tree_sha256: dirtyStatus.treeHash,
    dirty_path_count: dirtyStatus.count,
  };
}

export async function currentV2033ReviewedCheckout(root) {
  const commitSha = await currentGitCommit(root);
  const dirtyStatus = await currentGitDirtyStatus(root, V2_033_CHECKOUT_STAMP_CARRIER_PATHS, {
    contentCarrierPaths: [V2_033_ROLLBACK_DRILL_PATH, `${V2_033_DIR}/reviews`],
    hashStampCarrierContentWhenClean: true,
  });
  return {
    commit_sha: commitSha,
    dirty: dirtyStatus.dirty,
    dirty_paths_sha256: dirtyStatus.hash,
    dirty_tree_sha256: dirtyStatus.treeHash,
    dirty_path_count: dirtyStatus.count,
  };
}

async function currentGitCommit(root) {
  try {
    const { stdout } = await execFileAsync("git", ["rev-parse", "HEAD"], { cwd: root });
    return stdout.trim();
  } catch {
    return undefined;
  }
}

async function currentGitDirty(root) {
  try {
    const { stdout } = await execFileAsync("git", ["status", "--porcelain"], { cwd: root });
    return stdout.trim().length > 0;
  } catch {
    return false;
  }
}

async function currentGitDirtyStatus(root, stampCarrierPaths = V2_026_CHECKOUT_STAMP_CARRIER_PATHS, options = {}) {
  const normalizedStampCarrierPaths = stampCarrierPaths.map(normalizeGitPath);
  try {
    const { stdout: statusOutput } = await execFileAsync("git", ["status", "--porcelain=v1", "--untracked-files=all"], { cwd: root });
    const diffArgs = ["diff", "--binary", "--no-ext-diff", "--", ".", ...gitExcludePathspecs(normalizedStampCarrierPaths)];
    const cachedDiffArgs = ["diff", "--cached", "--binary", "--no-ext-diff", "--", ".", ...gitExcludePathspecs(normalizedStampCarrierPaths)];
    const { stdout: diffOutput } = await execFileAsync("git", diffArgs, { cwd: root, maxBuffer: 50 * 1024 * 1024 });
    const { stdout: cachedDiffOutput } = await execFileAsync("git", cachedDiffArgs, { cwd: root, maxBuffer: 50 * 1024 * 1024 });
    return await hashDirtyStatus(root, statusOutput, diffOutput, cachedDiffOutput, normalizedStampCarrierPaths, options);
  } catch {
    return await hashDirtyStatus(root, "", "", "", normalizedStampCarrierPaths, options);
  }
}

async function hashDirtyStatus(root, statusOutput = "", diffOutput = "", cachedDiffOutput = "", stampCarrierPaths = V2_026_CHECKOUT_STAMP_CARRIER_PATHS, options = {}) {
  const normalizedStampCarrierPaths = stampCarrierPaths.map(normalizeGitPath);
  const normalizedContentCarrierPaths = (options.contentCarrierPaths ?? normalizedStampCarrierPaths).map(normalizeGitPath);
  const lines = statusOutput
    .split(/\r?\n/)
    .map((line) => line.trimEnd())
    .filter((line) => line.length > 0)
    .filter((line) => !checkoutStampCarrierPath(statusLinePath(line), normalizedStampCarrierPaths))
    .sort();
  const normalized = lines.join("\n");
  const hash = createHash("sha256").update(normalized).digest("hex");
  const untrackedContent = await untrackedContentHashes(root, lines, normalizedStampCarrierPaths);
  const stampCarrierContent = options.includeStampCarrierContent === false
    ? []
    : await stampCarrierContentHashes(root, normalizedContentCarrierPaths);
  const includeCarrierContentInCleanHash = Boolean(options.hashStampCarrierContentWhenClean && stampCarrierContent.length > 0);
  const treeHash = lines.length === 0 && !includeCarrierContentInCleanHash
    ? createHash("sha256").update("").digest("hex")
    : createHash("sha256").update(JSON.stringify({
      status: lines,
      diff: diffOutput,
      cached_diff: cachedDiffOutput,
      stamp_carrier_content: stampCarrierContent,
      untracked_content: untrackedContent,
    })).digest("hex");
  return {
    dirty: lines.length > 0,
    count: lines.length,
    hash: `sha256:${hash}`,
    treeHash: `sha256:${treeHash}`,
  };
}

async function untrackedContentHashes(root, statusLines, stampCarrierPaths = V2_026_CHECKOUT_STAMP_CARRIER_PATHS) {
  const entries = [];
  for (const line of statusLines) {
    const relativePath = untrackedStatusPath(line);
    if (!relativePath || checkoutStampCarrierPath(relativePath, stampCarrierPaths)) {
      continue;
    }
    const absolutePath = join(root, relativePath);
    try {
      const itemStat = await lstat(absolutePath);
      if (!itemStat.isFile()) {
        entries.push({ path: normalizeGitPath(relative(root, absolutePath)), type: itemStat.isDirectory() ? "directory" : "other" });
        continue;
      }
      const content = await readFile(absolutePath);
      entries.push({
        path: normalizeGitPath(relative(root, absolutePath)),
        sha256: `sha256:${createHash("sha256").update(content).digest("hex")}`,
      });
    } catch {
      entries.push({ path: normalizeGitPath(relativePath), missing: true });
    }
  }
  return entries.sort((left, right) => left.path.localeCompare(right.path));
}

async function stampCarrierContentHashes(root, stampCarrierPaths = V2_026_CHECKOUT_STAMP_CARRIER_PATHS) {
  const entries = [];
  for (const relativePath of stampCarrierPaths) {
    await appendStampCarrierContentHash(root, relativePath, entries);
  }
  return entries.sort((left, right) => left.path.localeCompare(right.path));
}

async function appendStampCarrierContentHash(root, relativePath, entries) {
  const normalizedPath = normalizeGitPath(relativePath);
  const absolutePath = join(root, normalizedPath);
  try {
    const itemStat = await lstat(absolutePath);
    if (itemStat.isDirectory()) {
      const children = await readdir(absolutePath);
      if (children.length === 0) {
        entries.push({ path: normalizedPath, type: "directory", empty: true });
      }
      for (const child of children.sort()) {
        await appendStampCarrierContentHash(root, `${normalizedPath}/${child}`, entries);
      }
      return;
    }
    if (!itemStat.isFile()) {
      entries.push({ path: normalizedPath, type: itemStat.isSymbolicLink() ? "symlink" : "other" });
      return;
    }
    const content = await readFile(absolutePath, "utf8");
    entries.push({
      path: normalizedPath,
      sha256: `sha256:${createHash("sha256").update(normalizeCheckoutStampCarrierContent(content)).digest("hex")}`,
    });
  } catch {
    entries.push({ path: normalizedPath, missing: true });
  }
}

function normalizeCheckoutStampCarrierContent(content) {
  return content
    .replace(/("dirty_tree_sha256"\s*:\s*")sha256:[a-f0-9]{64}(")/gi, "$1sha256:<dirty-tree>$2")
    .replace(/dirty_tree_sha256=sha256:[a-f0-9]{64}/gi, "dirty_tree_sha256=sha256:<dirty-tree>")
    .replace(/(Reviewed Checkout:\s*commit_sha=\S+ dirty=(?:true|false) dirty_paths_sha256=sha256:[a-f0-9]{64} dirty_tree_sha256=)sha256:[a-f0-9]{64}( dirty_path_count=\d+)/gi, "$1sha256:<dirty-tree>$2")
    .replace(/(Reviewed Packet SHA256:\s*)sha256:[a-f0-9]{64}/gi, "$1sha256:<packet>");
}

function untrackedStatusPath(line) {
  if (!line.startsWith("?? ")) {
    return undefined;
  }
  return statusLinePath(line);
}

function statusLinePath(line) {
  const rawPath = typeof line === "string" ? line.slice(3).trim() : "";
  if (!rawPath || isAbsolute(rawPath) || rawPath.includes("..")) {
    return undefined;
  }
  const normalized = normalizeGitPath(rawPath.replace(/^"|"$/g, ""));
  return normalized.includes(" -> ") ? normalized.split(" -> ").pop() : normalized;
}

function gitExcludePathspecs(paths) {
  return paths.map((path) => `:(exclude)${normalizeGitPath(path)}`);
}

function checkoutStampCarrierPath(path, stampCarrierPaths = V2_026_CHECKOUT_STAMP_CARRIER_PATHS) {
  const normalized = normalizeGitPath(path);
  return stampCarrierPaths
    .map(normalizeGitPath)
    .some((carrier) => normalized === carrier || normalized.startsWith(`${carrier.replace(/\/$/, "")}/`));
}

function normalizeGitPath(path) {
  return path.replace(/\\/g, "/");
}

function check(condition, code, passMessage, failMessage, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failMessage,
    owner: "Release",
    action: condition ? "No action required." : failMessage,
    paths,
  };
}

async function main() {
  const root = process.cwd();
  const spec = (valueAfter("--spec") ?? "V2-001").toUpperCase();
  if (spec === "V2-029") {
    const phase = valueAfter("--phase");
    const mode = valueAfter("--mode");
    const packetPath = valueAfter("--packet") ?? "docs/release/production-readiness/v2-029/reviewer-packet.md";
    const ledgerPath = valueAfter("--ledger") ?? "docs/release/production-readiness/v2-029/verification-commands.json";
    const outPath = valueAfter("--out");
    if (!outPath) throw new Error("V2-029 phased readiness requires --out.");
    const packet = await v2029ReadJson(root, packetPath);
    const ledger = await v2029ReadJson(root, ledgerPath);
    let result;
    if (phase === "pre-review" && mode === undefined) {
      const supplied = {
        target_sha: valueAfter("--target-sha"),
        base_sha: valueAfter("--base-sha"),
        reviewed_implementation_sha: valueAfter("--reviewed-sha"),
      };
      for (const [key, value] of Object.entries(supplied)) {
        if (!value || value !== ledger[key]) throw new Error(`V2-029 pre-review ${key} must exactly match the immutable ledger.`);
      }
      const head = (await v2029Git(root, ["rev-parse", "HEAD"])).trim();
      if (head !== ledger.reviewed_implementation_sha) throw new Error("V2-029 pre-review must run at exact S0.");
      const dirty = await v2029WorkingTreePaths(root);
      const allowed = [packetPath, ledgerPath].map(v2029NormalizePath).sort();
      if (JSON.stringify(dirty) !== JSON.stringify(allowed)) {
        throw new Error(`V2-029 pre-review permits only the packet and ledger delta; found: ${dirty.join(", ")}`);
      }
      result = await evaluateV2029PreReview({ root, packet, ledger });
    } else if (phase === "final" && mode === "evaluate") {
      const preReview = await v2029ReadJson(root, valueAfter("--pre-review") ?? "docs/release/production-readiness/v2-029/pre-review-output.json");
      const verdict = await v2029ReadJson(root, valueAfter("--verdict") ?? "docs/release/production-readiness/v2-029/production-readiness-verdict.json");
      const trustedReviewAttestation = await v2029ReadJson(root, valueAfter("--trusted-attestation"));
      const trustedReviewMetadata = await v2029ReadJson(root, valueAfter("--trusted-attestation-metadata"));
      result = await evaluateV2029Final({ root, packet, ledger, preReview, verdict, evaluationHeadSha: valueAfter("--pair-sha"), trustedReviewAttestation, trustedReviewMetadata });
    } else if (phase === "final" && mode === "validate") {
      const preReview = await v2029ReadJson(root, valueAfter("--pre-review") ?? "docs/release/production-readiness/v2-029/pre-review-output.json");
      const verdict = await v2029ReadJson(root, valueAfter("--verdict") ?? "docs/release/production-readiness/v2-029/production-readiness-verdict.json");
      const evaluation = await v2029ReadJson(root, valueAfter("--evaluation"));
      const trustedReviewAttestation = await v2029ReadJson(root, valueAfter("--trusted-attestation"));
      const trustedReviewMetadata = await v2029ReadJson(root, valueAfter("--trusted-attestation-metadata"));
      const s2ValidationPath = valueAfter("--s2-validation");
      if (s2ValidationPath) {
        const s2Validation = await v2029ReadJson(root, s2ValidationPath);
        const s2CommandMetadata = await v2029ReadJson(root, valueAfter("--s2-command-metadata"));
        result = await validateV2029StatusConfirmation({
          root, packet, ledger, preReview, verdict, evaluation, s2Validation, s2CommandMetadata, trustedReviewAttestation, trustedReviewMetadata,
          pairSha: evaluation.evaluation_head_sha,
          resultSha: s2Validation.result_sha,
          statusSha: valueAfter("--result-sha"),
          eventBaseSha: valueAfter("--target-sha"),
          configuredTargetTipSha: valueAfter("--configured-target-tip-sha"),
        });
      } else {
        result = await validateV2029Final({
          root, packet, ledger, preReview, verdict, evaluation, trustedReviewAttestation, trustedReviewMetadata,
          pairSha: valueAfter("--pair-sha") ?? evaluation.evaluation_head_sha,
          resultSha: valueAfter("--result-sha"),
          eventBaseSha: valueAfter("--target-sha"),
          configuredTargetTipSha: valueAfter("--configured-target-tip-sha"),
        });
      }
    } else {
      throw new Error("V2-029 requires --phase pre-review or --phase final --mode evaluate|validate.");
    }
    await v2029WriteJsonAtomic(root, outPath, result);
    const output = formatGateOutput("repo:production-ready", [{
      code: `V2-029-${phase === "pre-review" ? "PRE-REVIEW" : `FINAL-${mode.toUpperCase()}`}`,
      status: result.status,
      message: `V2-029 ${phase}${mode ? ` ${mode}` : ""} artifact is bound to the immutable review lineage.`,
      owner: "Release",
      action: result.status === "pass" ? "No action required." : "Keep the PR draft and resolve the independent review blockers.",
      paths: [outPath, packetPath, ledgerPath],
    }], { owner: "Release", artifacts: [{ path: outPath, privacy_classification: "internal_operational" }] });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = result.status === "pass" ? 0 : 1;
    return;
  }
  const packetPath = valueAfter("--packet") ?? `docs/release/production-readiness/${spec.toLowerCase()}/reviewer-packet.md`;
  const scope = valueAfter("--scope");
  if (spec === "V2-033" && scope === "current-spec-compatibility") {
    const evidenceChecks = await buildV2033CompatibilityEvidenceChecks(root, { packetPath });
    const classification = classifyV2033CompatibilityChecks(evidenceChecks);
    const checks = [
      ...evidenceChecks,
      check(
        classification.slice_scope_verdict === "APPROVE_SLICE_SCOPE",
        "V2-033-COMPATIBILITY-SLICE-VERDICT",
        "The bounded current-spec compatibility slice is review-clean.",
        `Bounded compatibility remains blocked by: ${classification.slice_blockers.join(", ") || "unknown slice blocker"}.`,
        [packetPath, V2_033_COMPATIBILITY_VERDICT_PATH],
      ),
      check(
        classification.production_readiness_verdict === "APPROVE_PRODUCTION_READY",
        "V2-033-COMPATIBILITY-PRODUCTION-VERDICT",
        "The independently reviewed full parser scope is production ready.",
        `Production readiness remains blocked by: ${classification.production_only_blockers.join(", ") || classification.slice_blockers.join(", ") || "unknown production blocker"}.`,
        [packetPath, V2_033_COMPATIBILITY_VERDICT_PATH],
      ),
    ];
    const output = formatGateOutput("repo:production-ready", checks, {
      owner: "Release",
      failure_exit_code: 30,
    });
    console.log(JSON.stringify({
      ...output,
      scope,
      slice_scope_verdict: classification.slice_scope_verdict,
      production_readiness_verdict: classification.production_readiness_verdict,
      slice_blockers: classification.slice_blockers,
      production_only_blockers: classification.production_only_blockers,
    }, null, 2));
    process.exitCode = classification.production_readiness_verdict === "APPROVE_PRODUCTION_READY" ? 0 : 1;
    return;
  }
  const reviews = await loadReviews(root, spec);
  const result = evaluateProductionReadiness({ reviews, requiredReviewers: requiredReviewersForSpec(spec) });
  const checks = buildProductionReadinessChecks(result, { spec, packetPath });
  checks.unshift({
    code: "EVIDENCE-PRODUCTION-READINESS-PACKET",
    status: (await pathExists(join(root, packetPath))) ? "pass" : "fail",
    message: (await pathExists(join(root, packetPath))) ? `${packetPath} exists.` : `${packetPath} is missing.`,
    owner: "Release",
    action: (await pathExists(join(root, packetPath))) ? "No action required." : "Generate the reviewer packet before production readiness review.",
    paths: [packetPath],
  });
  if (spec === "V2-004") {
    checks.push(...await buildV2004EvidenceChecks(root, { packetPath }));
  }
  if (spec === "V2-024") {
    checks.push(...await buildV2024EvidenceChecks(root, { packetPath }));
  }
  if (spec === "V2-050") {
    checks.push(...await buildV2050EvidenceChecks(root, { packetPath }));
  }
  if (spec === "V2-026") {
    checks.push(...await buildV2026EvidenceChecks(root, { packetPath }));
  }
  if (spec === "V2-032") {
    checks.push(...await buildV2032EvidenceChecks(root, { packetPath }));
  }
  if (spec === "V2-033") {
    checks.push(...await buildV2033EvidenceChecks(root, { packetPath }));
  }
  const output = formatGateOutput("repo:production-ready", checks, { owner: "Release", failure_exit_code: 30 });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

async function v2029ReadJson(root, path) {
  if (!path) throw new Error("V2-029 phased readiness is missing a required artifact path.");
  return JSON.parse(await readFile(v2029AbsolutePath(root, path), "utf8"));
}

async function v2029WriteJsonAtomic(root, path, value) {
  const absolute = v2029AbsolutePath(root, path);
  const staged = `${absolute}.v2-029-stage-${process.pid}-${Date.now()}`;
  try {
    await mkdir(dirname(absolute), { recursive: true });
    await writeFile(staged, `${JSON.stringify(value, null, 2)}\n`, { flag: "wx" });
    JSON.parse(await readFile(staged, "utf8"));
    await rename(staged, absolute);
  } catch (error) {
    await rm(staged, { force: true });
    throw error;
  }
}

function v2029AbsolutePath(root, path) {
  return isAbsolute(path) ? path : resolve(root, path);
}

async function v2029WorkingTreePaths(root) {
  const { stdout } = await execFileAsync("git", ["status", "--porcelain", "-z", "--untracked-files=all"], { cwd: root, encoding: "utf8" });
  return stdout.split("\0").filter(Boolean).map((entry) => v2029NormalizePath(entry.slice(3))).sort();
}

function v2029NormalizePath(path) {
  return String(path).replace(/\\/g, "/").replace(/^\.\//, "");
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput("repo:production-ready", [
      { code: "EVIDENCE-PRODUCTION-READY-GATE-ERROR", status: "fail", message: error.message, owner: "Release", action: "Fix production readiness gate execution.", paths: ["scripts/repo/production-readiness-gate.ts"] },
    ]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
