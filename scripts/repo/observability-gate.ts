import { rmSync } from "node:fs";
import { createHash } from "node:crypto";
import { access, mkdir, mkdtemp, readFile, readdir, writeFile } from "node:fs/promises";
import { execFile } from "node:child_process";
import { tmpdir } from "node:os";
import { dirname, isAbsolute, join } from "node:path";
import process from "node:process";
import { promisify } from "node:util";
import { fileURLToPath } from "node:url";
import { bindGateOutputToGitCommit } from "../../tools/gate-runner/src/git-evidence.mjs";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { currentV2004ReviewedCheckout } from "./production-readiness-gate.ts";

const execFileAsync = promisify(execFile);
const GO_OBSERVABILITY_ANALYZER_PATH = join(dirname(fileURLToPath(import.meta.url)), "go-observability-analyzer", "main.go");
let goObservabilityAnalyzerBinaryPromise;
let goObservabilityAnalyzerTempDir;

process.once("exit", () => {
  if (goObservabilityAnalyzerTempDir) rmSync(goObservabilityAnalyzerTempDir, { recursive: true, force: true });
});

const V2_001_REQUIRED = [
  "infra/observability/repo-release-telemetry.schema.json",
  "infra/observability/repo-release-audit-event.schema.json",
  "infra/observability/mobile-release-dashboard.grafana.json",
  "infra/observability/release-candidates-dashboard.grafana.json",
  "infra/observability/repo-release-dashboard.grafana.json",
  "infra/observability/alerts/repo-release-alerts.yml",
  "docs/runbooks/release/mobile-rollback.md",
  "docs/runbooks/release/emergency-waiver.md",
];

const V2_004_DASHBOARDS = [
  {
    path: "infra/observability/storefront-api-health-dashboard.grafana.json",
    title: "Storefront API Health",
    panels: ["Request rate", "p95 latency", "p99 latency", "Status classes", "Top stable error codes"],
  },
  {
    path: "infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json",
    title: "Storefront API Tenant Isolation",
    panels: ["RLS denials", "Tenant scope mismatches", "Object authorization denials"],
  },
  {
    path: "infra/observability/storefront-api-idempotency-dashboard.grafana.json",
    title: "Storefront API Idempotency",
    panels: ["Replay rate", "In-progress conflicts", "Key reuse conflicts", "Long-running in-progress rows"],
  },
  {
    path: "infra/observability/storefront-api-webhooks-dashboard.grafana.json",
    title: "Storefront API Webhooks",
    panels: ["Receipt rate", "Signature failures", "Unresolved tenant mappings", "DLQ count"],
  },
  {
    path: "infra/observability/storefront-api-audit-dashboard.grafana.json",
    title: "Storefront API Audit",
    panels: ["Audit write latency", "Audit write failures", "High-risk event volume"],
  },
  {
    path: "infra/observability/storefront-api-rate-limits-dashboard.grafana.json",
    title: "Storefront API Rate Limits",
    panels: ["Route policy overages", "Rate-limit dependency health"],
  },
  {
    path: "infra/observability/storefront-api-generated-client-dashboard.grafana.json",
    title: "Storefront API Generated Client Contract",
    panels: ["OpenAPI drift", "Client generation status"],
  },
];

const V2_004_ALERTS = [
  "StorefrontAPIAuditWriteFailuresP0",
  "StorefrontAPIRLSForceDisabledP0",
  "StorefrontAPIGeneratedClientDriftP0",
  "StorefrontAPIHighFiveXXRateP1",
  "StorefrontAPIWebhookUnresolvedOrDLQP1",
  "StorefrontAPIIdempotencyInProgressSlaP1",
  "StorefrontAPIRateLimitDependencyDegradedP2",
];

const V2_004_RUNBOOK_FIELDS = [
  "Owner team",
  "Paging severity",
  "Dashboard",
  "Query",
  "First five triage checks",
  "Rollback/disable decision tree",
  "Preserved evidence tables",
  "Customer/support communication owner",
  "Post-incident audit-retention note",
];

const V2_004_SMOKE_CHECKS = [
  "health",
  "readiness_failure_injection",
  "rls_denial",
  "safe_read",
  "idempotent_mutation_fixture",
  "hidden_object_denial_with_audit",
  "provider_signature_webhook",
  "tenant_unresolved_webhook",
  "rate_limit_429",
  "generated_client_call",
  "openapi_exposure_matrix",
  "dashboard_proof",
  "alert_drill",
  "rollback_drill",
];

const V2_004_ROLLBACK_CONTROLS = [
  "api.route_registration.enabled_operation_ids",
  "api.generated_client.publication_state",
  "api.openapi.exposure_policy",
  "api.rate_limit_policy_version",
  "api.webhook_dispatch_enabled.razorpay",
];

const V2_004_REQUIRED_RUNTIME_METRICS = [
  "storefront_api_http_requests_total",
  "storefront_api_http_request_duration_seconds_bucket",
  "storefront_api_idempotency_replays_total",
  "storefront_api_idempotency_conflicts_total",
  "storefront_api_rls_denials_total",
  "storefront_api_authz_denials_total",
  "storefront_api_rate_limited_total",
  "storefront_api_webhook_receipts_total",
  "storefront_api_webhook_tenant_resolution_seconds_bucket",
  "storefront_api_audit_write_failures_total",
  "storefront_api_generated_client_contract_drift_total",
  "storefront_api_rate_limit_policy_sync_total",
  "storefront_api_openapi_access_total",
  "storefront_api_rls_force_enabled",
  "storefront_api_webhook_receipt_age_seconds",
  "storefront_api_idempotency_in_progress_age_seconds",
  "storefront_api_rate_limit_dependency_up",
  "storefront_api_audit_write_duration_seconds_bucket",
  "storefront_api_audit_events_total",
];

const V2_004_OBSERVABILITY_ARTIFACT_PATHS = [
  ...V2_004_DASHBOARDS.map((dashboard) => dashboard.path),
  "infra/observability/alerts/storefront-api-base.yml",
  "ops/runbooks/storefront-api-base.md",
];

const V2_004_REQUIRED_LOG_FIELDS = [
  "request_id",
  "trace_id",
  "route_pattern",
  "operation_id",
  "tenant_id_hash",
  "actor_id_hash",
  "error_code",
  "latency_ms",
  "idempotency_scope",
  "idempotency_key_hash",
  "rate_limit_policy",
  "audit_event",
];

const V2_004_REQUIRED_TRACE_SPANS = [
  "api.ingress",
  "api.schema_validate",
  "api.authn",
  "api.tenant_context",
  "api.authz",
  "api.idempotency",
  "db.transaction",
  "db.rls_query",
  "api.audit_write",
  "api.response",
  "webhook.receipt",
  "webhook.tenant_map",
  "worker.unit",
];

const V2_050_DASHBOARD = {
  path: "infra/observability/api-versioning-dashboard.grafana.json",
  title: "API Versioning Lifecycle and Mobile Compatibility",
  panels: [
    "Route lifecycle and traffic",
    "Deprecated route migration progress",
    "Mobile active installs and decisions",
    "Force-upgrade decision rate",
    "EAS rollout health",
    "CI contract mismatch and breaking change history",
    "Public meta endpoint latency",
    "Sunset gate query window and suppressed state",
  ],
  metrics: [
    "api_version_route_requests_total",
    "api_version_deprecation_headers_total",
    "api_version_sunset_gate_pass",
    "mobile_active_installs",
    "api_version_active_mobile_telemetry_present",
    "api_client_compatibility_decisions_total",
    "mobile_force_upgrade_responses_total",
    "api_version_eas_rollout_decisions_total",
    "eas_update_rollout_error_rate",
    "version_policy_latency_ms",
    "api_version_route_inventory_latency_ms",
    "api_contract_breaking_change_detected_total",
    "api_version_sunset_gate_query_window_start_timestamp_seconds",
    "api_version_sunset_gate_query_window_end_timestamp_seconds",
    "api_version_sunset_gate_rounded_active_installs",
  ],
};

const V2_050_SUNSET_DASHBOARD_CONTRACT_METRICS = [
  "api_version_sunset_gate_query_window_start_timestamp_seconds",
  "api_version_sunset_gate_query_window_end_timestamp_seconds",
  "api_version_sunset_gate_rounded_active_installs",
];

const V2_050_ALERTS = [
  { name: "APIVersionRegistryMismatchP1", severity: "P1", contains: ["api_version_registry_mismatch_total", "production", "5m", "> 0"] },
  { name: "APIVersionDeprecatedRouteMissingHeadersP1", severity: "P1", contains: ["deprecation_header", "P1"] },
  { name: "APIVersionUnsupportedMobileClientShareP1", severity: "P1", contains: ["> 0.02", "1h"] },
  { name: "APIVersionMobileTelemetryAbsentP1", severity: "P1", contains: ["api_version_active_mobile_telemetry_present", "environment=\"production\"", "30m", "== 0"] },
  { name: "APIVersionForceUpgradeRateP0", severity: "P0", contains: ["> 0.20"] },
  { name: "APIVersionEASRolloutErrorRateP1", severity: "P1", contains: ["eas_update_rollout_error_rate", "10m"] },
  { name: "APIVersionPolicyLatencyP1", severity: "P1", contains: ["version_policy_latency_ms", "> 500", "15m"] },
  { name: "APIVersionRouteInventoryLatencyP1", severity: "P1", contains: ["api_version_route_inventory_latency_ms", "> 300", "15m"] },
  { name: "APIVersionCompatibilityDecisionUnavailableP0", severity: "P0", contains: ["compatibility_decision_service", "5m"] },
];

const V2_050_GO_FILES = [
  "services/core/internal/observability/metrics.go",
  "services/core/internal/observability/logging.go",
  "services/core/internal/observability/tracing.go",
  "services/core/internal/observability/observability_test.go",
  "services/core/internal/apiversioning/telemetry.go",
  "services/core/internal/apiversioning/sunset_gate.go",
  "services/core/internal/jobs/mobile_compatibility_aggregate.go",
  "services/core/internal/jobs/api_route_registry_reconcile.go",
  "services/core/internal/jobs/api_contract_snapshot_generate.go",
  "services/core/internal/jobs/api_deprecation_header_audit.go",
  "services/core/internal/jobs/mobile_policy_deadline_enforcer.go",
];

const V2_050_ROLLBACK_CONTROLS = [
  "api.route_deprecation_rollback",
  "api.route_sunset_rollback",
  "api.mobile_policy_rollback",
  "api.force_upgrade_rollback",
  "api.eas_update_revert",
  "api.eas_update_republish",
  "api.eas_rollout_decision_rollback_evidence",
  "api.generated_client_rollback",
];

const V2_026_EVENT_NAMES = [
  "auth.otp.requested",
  "auth.otp.verified",
  "auth.otp.failed",
  "auth.identity_adapter.accepted",
  "auth.identity_adapter.denied",
  "auth.identity_adapter.reconciled",
  "auth.step_up.challenge_created",
  "auth.step_up.proof_verified",
  "auth.step_up.denied",
  "auth.step_up.consumed",
  "auth.two_person.requested",
  "auth.two_person.approved",
  "auth.support_recovery.opened",
  "auth.support_recovery.executed",
  "auth.support_recovery.rolled_back",
  "auth.raw_phone_accessed",
  "auth.registry.changed",
];

const V2_026_SCHEMA_PATHS = [
  "services/core/migrations/202606290057_v2_026_auth_security_event_audit.sql",
  "services/core/migrations/202606290058_v2_026_auth_security_event_safe_payload_repair.sql",
  "services/core/internal/authstepup/security_event.go",
];
const V2_026_STEP_UP_CHALLENGE_LATENCY_EVIDENCE_PATH = "docs/release/production-readiness/v2-026/evidence/step-up-challenge-latency.v2-026-staging-candidate-001.json";

const V2_026_PLAN22_DASHBOARD = {
  path: "infra/observability/auth-step-up-dashboard.grafana.json",
  title: "Auth Step-Up Hardening",
  panels: [
    "Provider health",
    "Number-intelligence circuit state",
    "Proof send and handoff outcomes",
    "Kratos denials",
    "Assurance downgrades",
    "Ambiguous identity mappings",
    "Step-up challenge funnel",
    "Denial reasons",
    "Device risk locks",
    "Provider fail-closed counts",
    "Exact rate-limit bucket spikes",
    "Redis fallback and fail-closed state",
    "Route drift gate status",
    "Two-person approval aging",
    "Support recovery cases",
    "Support recovery two-person violations",
    "Raw-phone access counts",
    "Client step-up failure reasons",
    "Audit write failures",
  ],
  metrics: [
    "auth_proof_send_total",
    "auth_proof_handoff_total",
    "auth_proof_provider_latency_seconds",
    "auth_number_intelligence_check_total",
    "auth_rate_limit_denied_total",
    "auth_rate_limit_postgres_fallback_active",
    "auth_identity_adapter_context_total",
    "auth_identity_adapter_latency_seconds",
    "auth_kratos_session_evidence_total",
    "auth_step_up_challenge_total",
    "auth_step_up_token_consume_total",
    "auth_step_up_denied_total",
    "auth_step_up_unregistered_route_consume_success_total",
    "auth_device_risk_decision_total",
    "auth_audit_write_failure_total",
    "auth_two_person_approval_total",
    "auth_support_recovery_total",
    "auth_support_recovery_two_person_violation_total",
    "auth_raw_phone_access_total",
    "api_version_registry_mismatch_total",
  ],
};

const V2_026_PLAN22_ALERT_PATH = "infra/observability/alerts/auth-step-up-alerts.yml";
const V2_026_PLAN22_ALERTS = [
  { name: "AuthAuditWriteFailureP0", severity: "P0", contains: ["auth_audit_write_failure_total", "> 0", "1m"] },
  { name: "AuthIdentityAmbiguousP0", severity: "P0", contains: ["auth_identity_adapter_context_total", "identity_ambiguous", "platform_member|admin", "> 0", "5m"] },
  { name: "AuthUnregisteredRouteConsumeSuccessP0", severity: "P0", contains: ["auth_step_up_unregistered_route_consume_success_total", "> 0", "5m"] },
  { name: "AuthSupportRecoveryWithoutTwoPersonP0", severity: "P0", contains: ["auth_support_recovery_two_person_violation_total", "> 0"] },
  { name: "AuthProviderUnavailableRateP1", severity: "P1", contains: ["auth_proof_send_total", "auth_number_intelligence_check_total", "provider_unavailable", "> 0.05", "5m"] },
  { name: "AuthNumberIntelligenceCircuitOpenP1", severity: "P1", contains: ["auth_number_intelligence_check_total", "provider_unknown", "> 0", "10m"] },
  { name: "AuthKratosUnavailableRatioP1", severity: "P1", contains: ["kratos_unavailable", "> 0.01", "5m"] },
  { name: "AuthTargetMismatchSpikeP1", severity: "P1", contains: ["target_mismatch", "3 *", "7d", "10m"] },
  { name: "AuthNonceMismatchP1", severity: "P1", contains: ["nonce_mismatch", "> 5", "10m"] },
  { name: "AuthRedisFallbackFailClosedP1", severity: "P1", contains: ["min_over_time", "auth_rate_limit_postgres_fallback_active", "10m", "bucket=\"fail_closed\"", "> 0.01", "5m"] },
  { name: "AuthOTPRateLimitSpikeP2", severity: "P2", contains: ["auth_rate_limit_denied_total", 'bucket=~"auth\\\\.otp_send\\\\..*|auth\\\\.proof_verify_handoff\\\\..*"', "3 *", "7d", "1h"] },
];

const V2_026_PLAN22_RUNBOOK_PATH = "ops/runbooks/auth-step-up-hardening.md";
const V2_026_PLAN22_RUNBOOK_SECTIONS = [
  "OTP provider outage",
  "Number-intelligence outage",
  "Kratos outage",
  "Assurance downgrade",
  "Ambiguous mapping",
  "Registry drift",
  "Audit writer outage",
  "Phone-risk false positive",
  "Support recovery rollback",
  "Two-person approval expiry",
  "Emergency action disable",
];

const V2_026_PLAN22_RUNBOOK_FIELDS = [
  "Owner team",
  "Dashboard",
  "Alerts",
  "First checks",
  "Rollback",
  "Evidence",
  "Privacy",
];

const V2_026_PLAN22_ROLLOUT_FLAGS_PATH = "docs/release/production-readiness/v2-026/evidence/rollout-flags.fixture.json";
const V2_026_PLAN22_PROVIDER_OUTAGE_SMOKE_PATH = "docs/release/production-readiness/v2-026/evidence/staging-provider-outage-drill.json";
const V2_026_PLAN22_ROLLBACK_SMOKE_PATH = "docs/release/production-readiness/v2-026/evidence/staging-rollback-drill.json";
const V2_026_PLAN22_ROLLOUT_REQUIRED_ARTIFACTS = [
  V2_026_PLAN22_PROVIDER_OUTAGE_SMOKE_PATH,
  V2_026_PLAN22_ROLLBACK_SMOKE_PATH,
  "infra/observability/auth-step-up-dashboard.grafana.json",
];
const V2_026_PLAN22_ROLLOUT_FLAGS = [
  "auth_kratos_identity_adapter_v1",
  "auth_proof_send_policy_v1",
  "auth_number_intelligence_fail_closed_v1",
  "auth_postgres_rate_limit_fallback_v1",
  "auth_route_diff_gates_v1",
  "auth_step_up_shadow_v1",
  "auth_step_up_enforce_staff_v1",
  "auth_support_recovery_case_v1",
  "auth_step_up_enforce_pilot_tenant_v1",
  "auth_step_up_enforce_all_tenants_v1",
];

const V2_026_PLAN22_ROLLBACK_PATH = "docs/release/production-readiness/v2-026/evidence/rollback-drill.fixture.json";
const V2_026_PLAN22_ROLLBACK_ACTIONS = [
  "auth.account_delete",
  "auth.payment_method_delete",
  "auth.payout_config_update",
];

const V2_026_PLAN22_ROLLBACK_ACTION_KEYS = new Map([
  ["auth.account_delete", "account_delete"],
  ["auth.payment_method_delete", "payment_method_remove"],
  ["auth.payout_config_update", "payout_config_change"],
]);

const V2_026_PLAN22_PROVIDER_OUTAGE_COMPONENTS = [
  "otp_provider",
  "number_intelligence",
  "twilio_whatsapp",
  "kratos",
  "audit_writer",
  "redis",
  "kms",
];

const V2_026_PLAN22_PROVIDER_OUTAGE_QUERIES = new Map([
  ["otp_provider", 'sum(rate(auth_proof_send_total{channel="sms",outcome="provider_unavailable"}[5m]))'],
  ["number_intelligence", 'sum(rate(auth_number_intelligence_check_total{outcome="provider_unavailable"}[5m]))'],
  ["twilio_whatsapp", 'sum(rate(auth_proof_send_total{channel="whatsapp",outcome="provider_unavailable"}[5m]))'],
  ["kratos", 'sum(rate(auth_identity_adapter_context_total{reason_code="kratos_unavailable"}[5m]))'],
  ["audit_writer", "sum(increase(auth_audit_write_failure_total[5m]))"],
  ["redis", 'max_over_time(auth_rate_limit_postgres_fallback_active[10m]) or sum(rate(auth_rate_limit_denied_total{bucket="fail_closed"}[5m]))'],
  ["kms", 'sum(rate(auth_step_up_denied_total{reason_code="kms_unavailable"}[5m]))'],
]);

const V2_026_PLAN22_ROLLOUT_PROMOTION_GATES = new Map([
  ["auth_kratos_identity_adapter_v1", ["identity_adapter_context_green", "kratos_unavailable_alert_green", "dashboard_checked"]],
  ["auth_proof_send_policy_v1", ["provider_drill_passed", "proof_send_dashboard_green", "audit_write_green"]],
  ["auth_number_intelligence_fail_closed_v1", ["provider_drill_passed", "number_intelligence_dashboard_green", "fail_closed_alert_green"]],
  ["auth_postgres_rate_limit_fallback_v1", ["redis_fallback_drill_passed", "rate_limit_bucket_dashboard_green", "fail_closed_alert_green"]],
  ["auth_route_diff_gates_v1", ["route_diff_gate_clean_window", "unregistered_route_alert_green", "api_drift_gate_passed"]],
  ["auth_step_up_shadow_v1", ["shadow_denial_rate_reviewed", "token_consume_dashboard_green", "support_ready"]],
  ["auth_step_up_enforce_staff_v1", ["staff_capacity_drill_passed", "two_person_approval_ready", "support_ready"]],
  ["auth_support_recovery_case_v1", ["support_recovery_runbook_drill_passed", "two_person_violation_alert_green", "support_ready"]],
  ["auth_step_up_enforce_pilot_tenant_v1", ["pilot_stability_window_passed", "provider_drill_passed", "rollback_drill_passed"]],
  ["auth_step_up_enforce_all_tenants_v1", ["all_tenant_stability_window_passed", "dashboard_alert_green", "rollback_drill_passed"]],
]);

const V2_026_PLAN22_RUNTIME_FILES = [
  "services/core/internal/observability/auth_runtime.go",
  "services/core/internal/observability/auth_exporter.go",
  "services/core/internal/authstepup/telemetry.go",
  "services/core/internal/authstepup/otp_handlers.go",
  "services/core/internal/authstepup/adapter_context_store.go",
  "services/core/internal/authstepup/rate_limit.go",
  "services/core/internal/authstepup/challenge.go",
  "services/core/internal/authstepup/protected_route_guard.go",
  "services/core/internal/authstepup/proof_verify.go",
  "services/core/internal/authstepup/step_up_proof_verifier.go",
  "services/core/internal/authstepup/two_person_store.go",
  "services/core/internal/authstepup/support_recovery_service.go",
  "services/core/internal/apiversioning/prometheus.go",
];

const V2_026_PLAN22_RUNTIME_SPANS = [
  "auth.otp.send",
  "auth.number_intelligence.check",
  "auth.otp.dispatch.enqueue",
  "auth.otp.verify",
  "auth.identity_adapter.validate",
  "auth.identity_adapter.context",
  "auth.step_up.challenge.create",
  "auth.step_up.proof.verify",
  "auth.step_up.token.issue",
  "auth.step_up.token.consume",
  "auth.audit.write",
];

const PII_PATTERN = /(?:bearer\s+[a-z0-9._~+/=-]{8,}|\+?91[- ]?[6-9][0-9]{9}\b|\botp(?:\s|=|:|-)*[0-9]{4,8}\b|[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b|raw_body|request_body|response_body|webhook_secret|provider_secret|["']?(?:tenant_id|actor_id|target_id|install_id|device_id|account_id|tenant_name|order_id|payment_id)["']?\s*[:=]|pay_[a-z0-9]{8,})/i;
const UNSAFE_LABEL_PATTERN = /\b(?:tenant_id|tenant_name|phone|phone_number|order_id|object_id|actor_id|idempotency_key|raw_body|request_body|response_body|address|bearer_token|payment_id|install_id|device_id|account_id|raw_ip|ip_address)\b/i;
const V2_032_OBSERVABILITY_FIXTURE_PATH = "scripts/repo/fixtures/v2-032/source-truth-observability.prom";
const V2_032_REQUIRED_METRICS = [
  "source_truth_guardrail_check_total",
  "source_truth_guardrail_block_total",
  "source_truth_import_pause_active",
  "source_truth_diagnostics_read_total",
];
const V2_032_ALLOWED_LABELS = new Set(["env", "guardrail_code", "result", "source_spec"]);
const V2_024_OBSERVABILITY_FIXTURE_PATH = "scripts/repo/fixtures/v2-024/catalog-observability.prom";
const V2_024_RUNTIME_DESCRIPTOR_PATH = "services/core/internal/observability/metrics.go";
const V2_024_RUNTIME_RECORDER_PATH = "services/core/internal/observability/storefront_runtime.go";
const V2_024_RUNTIME_SOURCE_ROOTS = [
  "services/core/internal/catalog",
  "services/core/internal/api",
  "services/core/internal/httpserver",
  "services/core/cmd/core",
];
const V2_024_REQUIRED_METRICS = new Map([
  ["catalog_checkout_snapshot_rejections_total", ["reason_code"]],
  ["catalog_import_apply_failures_total", ["reason_code"]],
  ["catalog_mrp_violation_total", ["reason_code"]],
  ["catalog_quantity_precision_rejections_total", ["reason_code"]],
  ["catalog_rls_denied_total", ["reason_code"]],
  ["catalog_visibility_actions_total", ["action", "outcome", "reason_code"]],
  ["catalog_visibility_audit_failures_total", ["reason_code"]],
]);
const V2_024_ALLOWED_REASON_CODES = new Set([
  "none", "other", "audit_write_failed", "feature_disabled", "fixed_scale_required", "invalid_request", "invalid_listing_id", "invalid_reason_code", "expected_listing_version_required", "not_found", "not_published", "price_above_mrp", "publish_not_approved", "request_rejected", "request_scope_mismatch", "rls_denied", "scope_invalid", "stale_version", "stock_unavailable", "stock_unknown", "tenant_context_denied", "updated", "wrong_store_or_outlet", "emergency_pause_new_orders", "guard_disabled", "guard_snapshot_unavailable", "security_boundary_invariant_failed", "checkout_revalidation_required", "ordering_disabled", "snapshot_unavailable", "security_boundary_weakened", "checkout_revalidation_disabled", "invalid_visibility_scope", "path_body_listing_mismatch", "unsupported_action", "idempotency_hash_mismatch", "capability_denied", "datasource_missing", "datasource_error", "unhide_published_dependencies_required",
]);
const V2_024_ALLOWED_ACTIONS = new Set(["hide", "unhide", "pause", "unknown"]);
const V2_024_ALLOWED_OUTCOMES = new Set(["attempted", "success", "denied", "error", "audit_failed"]);
const V2_029_RUNTIME_DESCRIPTOR_PATH = "services/core/internal/observability/metrics.go";
const V2_029_RUNTIME_RECORDER_PATH = "services/core/internal/observability/storefront_runtime.go";
const V2_029_RUNTIME_TEST_PATH = "services/core/internal/observability/observability_test.go";
const V2_029_RUNTIME_SOURCE_ROOT = "services/core";
const V2_029_DASHBOARD_ROOT = "infra/observability";
const V2_029_ALERT_ROOT = "infra/observability/alerts";
const V2_029_REQUIRED_METRICS = new Map([
  ["upload_requests_total", ["kind", "result", "problem_code", "env"]],
  ["upload_finalize_rejections_total", ["kind", "problem_code", "env"]],
  ["upload_scan_transitions_total", ["kind", "state", "result", "env"]],
  ["upload_processing_failures_total", ["kind", "state", "problem_code", "env"]],
  ["upload_ready_checks_total", ["kind", "result", "problem_code", "env"]],
  ["upload_emergency_pause_active", ["env"]],
  ["upload_storage_operations_total", ["kind", "result", "problem_code", "env"]],
  ["upload_scan_queue_oldest_age_seconds", ["kind", "env"]],
  ["upload_scanner_up", ["env"]],
  ["upload_scanner_signature_age_seconds", ["env"]],
  ["upload_scanner_signatures_fresh", ["env"]],
  ["upload_worker_lease_reclaims_total", ["kind", "result", "env"]],
]);
const V2_029_ALLOWED_METRIC_LABELS = new Set(["kind", "state", "result", "problem_code", "env"]);
const V2_029_SIGNATURE_METRICS = new Set([
  "upload_scanner_signature_age_seconds",
  "upload_scanner_signatures_fresh",
]);
const V2_029_GAUGE_METRICS = new Set([
  "upload_emergency_pause_active",
  "upload_scan_queue_oldest_age_seconds",
  "upload_scanner_up",
  ...V2_029_SIGNATURE_METRICS,
]);
const V2_029_ALLOWED_LABEL_VALUES = new Map([
  ["env", new Set(["test", "local", "ci", "staging", "production", "development"])],
  ["kind", new Set(["stock_sheet", "fresh_produce_sheet", "product_image"])],
  ["result", new Set(["accepted", "rejected", "success", "failure", "retry", "ready", "not_ready", "clean", "infected", "limit_exceeded", "reclaimed", "blocked"])],
  ["state", new Set([
    "requested", "uploaded", "finalize_pending", "scan_queued", "scanning", "processing",
    "ready", "cancelled", "failed_validation", "failed_processing", "quarantined", "deleted",
    "not_required", "queued", "clean", "infected", "failed", "not_started", "in_progress",
    "blocked_by_policy", "complete", "scan", "sheet_safety", "image_processing", "variant_policy",
  ])],
  ["problem_code", new Set([
    "none", "upload.kind_not_allowed", "upload.content_type_not_allowed", "upload.size_limit_exceeded",
    "upload.checksum_mismatch", "upload.not_finalized", "upload.scan_pending", "upload.quarantined",
    "upload.deleted", "upload.wrong_store_or_outlet", "upload.feature_disabled", "request.validation_failed",
    "state.invalid_transition", "permission.denied", "object.not_found", "idempotency.key_missing",
    "idempotency.key_reuse", "idempotency.in_progress", "audit.write_unavailable", "system.internal",
    "system.dependency_unready",
  ])],
]);
const V2_033_RUNTIME_DESCRIPTOR_PATH = "services/core/internal/observability/metrics.go";
const V2_033_RUNTIME_SOURCE_ROOT = "services/core/internal/importparser";
const V2_033_OBSERVABILITY_SOURCE_PATH = "services/core/internal/importparser/observability.go";
const V2_033_DASHBOARD_ROOT = "infra/observability";
const V2_033_RUNBOOK_PATH = "ops/runbooks/v2-033-parser-staging.md";
const V2_033_FIXTURE_LEDGER_PATH = "docs/release/production-readiness/v2-033/import-kind-fixture-ledger.json";
const V2_033_REQUIRED_METRICS = new Map([
  ["import_parser_runs_total", ["import_kind", "format", "state", "code", "result"]],
  ["import_parser_duration_seconds_bucket", ["import_kind", "format", "result"]],
  ["import_parser_rows_total", ["import_kind", "result"]],
  ["import_parser_security_events_total", ["code", "result"]],
  ["import_parser_idempotency_total", ["code", "result"]],
  ["import_parser_emergency_cancellations_total", ["code", "result"]],
  ["import_parser_sample_scrubs_total", ["code", "result"]],
  ["import_parser_handoff_denials_total", ["code", "result"]],
]);
const V2_033_ALLOWED_METRIC_LABELS = new Set(["import_kind", "format", "state", "code", "result", "le"]);
const V2_033_ALLOWED_LABEL_VALUES = new Map([
  ["import_kind", new Set(["stock_sheet", "fresh_produce_sheet"])],
  ["format", new Set(["csv", "xlsx", "unknown"])],
  ["state", new Set([
    "created", "upload_verified", "parsing", "staged", "failed_upload_not_ready",
    "failed_unsafe_file", "failed_parser_error", "cancelled", "superseded",
  ])],
  ["code", new Set([
    "none", "parser_failure", "unsafe_file", "rls_denied", "checksum_mismatch", "worker_retry",
    "timeout", "resource_limit", "raw_value_invariant", "scrubber_invariant", "idempotency_replay",
    "idempotency_conflict", "emergency_stop", "sample_scrubbed", "handoff_denied",
  ])],
  ["result", new Set([
    "accepted", "success", "failure", "blocked", "replay", "conflict", "cancelled",
    "physical", "staged", "error", "scrubbed", "denied", "retry",
  ])],
]);
const V2_033_REQUIRED_ALERTS = new Map([
  ["ImportParserSustainedFailures", ["import_parser_runs_total", "failure", "parser_failure"]],
  ["ImportParserUnsafeFileSpike", ["import_parser_security_events_total", "unsafe_file"]],
  ["ImportParserRLSAccessDenied", ["import_parser_security_events_total", "rls_denied"]],
  ["ImportParserChecksumMismatch", ["import_parser_security_events_total", "checksum_mismatch"]],
  ["ImportParserWorkerRetrying", ["import_parser_runs_total", "worker_retry", "retry"]],
  ["ImportParserTimeoutOrResourceLimit", ["import_parser_security_events_total", "timeout", "resource_limit"]],
  ["ImportParserRawValueInvariantFailed", ["import_parser_security_events_total", "raw_value_invariant", "scrubber_invariant"]],
]);
const V2_033_PRIVATE_FIELD_PATTERN = /\b(?:raw_headers?|raw_values?|normalized_product_text|object_keys?|signed_urls?|file_paths?|formulas?|customer_email|phone_number|bearer_token|secret)\b/i;

export async function collectObservabilityChecks(root = process.cwd(), spec = "V2-001") {
  const normalizedSpec = spec.toUpperCase();
  if (normalizedSpec === "V2-032") {
    return collectV2032ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-024") {
    return collectV2024ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-029") {
    return collectV2029ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-033") {
    return collectV2033ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-026") {
    return collectV2026ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-050") {
    return collectV2050ObservabilityChecks(root);
  }
  if (normalizedSpec === "V2-004") {
    return collectV2004ObservabilityChecks(root);
  }
  const checks = [];
  for (const path of V2_001_REQUIRED) {
    const exists = await pathExists(join(root, path));
    checks.push(check(exists, "EVIDENCE-OBSERVABILITY-CONFIG", `${path} exists.`, `${path} is missing.`, [path]));
  }
  checks.push({
    code: "PROVIDER-OBSERVABILITY-BACKEND",
    status: "fail",
    message: "Live observability backend endpoint is pending owner provisioning.",
    owner: "Platform/SRE",
    action: "Provision backend endpoint before making repo:observability blocking.",
    paths: ["infra/observability"],
    report_only: true,
  });
  return checks;
}

export async function collectV2032ObservabilityChecks(root = process.cwd()) {
  const text = await readTextIfExists(root, V2_032_OBSERVABILITY_FIXTURE_PATH);
  if (text === "") {
    return [check(false, "OBS-V2-032-METRIC", `${V2_032_OBSERVABILITY_FIXTURE_PATH} exists.`, `${V2_032_OBSERVABILITY_FIXTURE_PATH} must declare the Slice 05 source-truth runtime metrics.`, [V2_032_OBSERVABILITY_FIXTURE_PATH])];
  }
  const metrics = parsePrometheusMetrics(text);
  const names = new Set(metrics.map((metric) => metric.name));
  const checks = [];
  for (const metric of V2_032_REQUIRED_METRICS) {
    checks.push(check(
      names.has(metric),
      "OBS-V2-032-METRIC",
      `${metric} is declared in the V2-032 source-truth observability fixture.`,
      `${V2_032_OBSERVABILITY_FIXTURE_PATH} must declare ${metric}.`,
      [V2_032_OBSERVABILITY_FIXTURE_PATH],
    ));
  }
  const unsafeMetrics = metrics.filter((metric) =>
    PII_PATTERN.test(metric.raw)
    || [...metric.labels.keys()].some((label) => !V2_032_ALLOWED_LABELS.has(label) || UNSAFE_LABEL_PATTERN.test(label)));
  checks.push(check(
    unsafeMetrics.length === 0,
    "OBS-V2-032-BOUNDED-LABELS",
    "V2-032 source-truth metrics use bounded labels only.",
    `${V2_032_OBSERVABILITY_FIXTURE_PATH} must not use raw IDs, tenant/store/outlet labels, support text, PII, tokens, or provider payload labels.`,
    [V2_032_OBSERVABILITY_FIXTURE_PATH],
  ));
  return checks;
}

export async function collectV2024ObservabilityChecks(root = process.cwd()) {
  const text = await readTextIfExists(root, V2_024_OBSERVABILITY_FIXTURE_PATH);
  if (text === "") {
    return [check(false, "OBS-V2-024-METRIC", `${V2_024_OBSERVABILITY_FIXTURE_PATH} exists.`, `${V2_024_OBSERVABILITY_FIXTURE_PATH} must declare the V2-024 catalog metrics.`, [V2_024_OBSERVABILITY_FIXTURE_PATH])];
  }
  const metrics = parsePrometheusMetrics(text);
  const byName = new Map(metrics.map((metric) => [metric.name, metric]));
  const descriptorSource = await readTextIfExists(root, V2_024_RUNTIME_DESCRIPTOR_PATH);
  const recorderSource = await readTextIfExists(root, V2_024_RUNTIME_RECORDER_PATH);
  const productionRuntimeSource = await v2024ProductionRuntimeSource(root);
  const checks = [];
  for (const [name, labels] of V2_024_REQUIRED_METRICS) {
    const metric = byName.get(name);
    const observedLabels = metric ? [...metric.labels.keys()].sort() : [];
    const expectedLabels = [...labels].sort();
    checks.push(check(
      Boolean(metric) && sameStringSet(observedLabels, expectedLabels),
      "OBS-V2-024-METRIC",
      `${name} declares only its required bounded labels.`,
      `${V2_024_OBSERVABILITY_FIXTURE_PATH} must declare ${name} with labels ${expectedLabels.join(", ")}.`,
      [V2_024_OBSERVABILITY_FIXTURE_PATH],
    ));
    checks.push(check(
      v2024MetricDescriptorDeclared(descriptorSource, name, labels)
        && /func\s+RecordStorefrontMetric/.test(recorderSource)
        && /catalogMetricReasonCodes/.test(recorderSource)
        && new RegExp(`\\bRecordStorefrontMetric\\s*\\(\\s*["']${escapeRegExp(name)}["']`).test(productionRuntimeSource),
      "OBS-V2-024-RUNTIME-METRIC",
      `${name} has a bounded descriptor and non-test production recording callsite.`,
      `${name} must have a bounded Storefront metric descriptor and a non-test V2-024 production recording callsite; fixture-only declarations are insufficient.`,
      [V2_024_RUNTIME_DESCRIPTOR_PATH, V2_024_RUNTIME_RECORDER_PATH, ...V2_024_RUNTIME_SOURCE_ROOTS],
    ));
  }
  const unsafeMetrics = metrics.filter((metric) => !V2_024_REQUIRED_METRICS.has(metric.name)
    || PII_PATTERN.test(metric.raw)
    || [...metric.labels.entries()].some(([key, value]) => !v2024MetricLabelIsSafe(key, value)));
  checks.push(check(
    unsafeMetrics.length === 0,
    "OBS-V2-024-BOUNDED-LABELS",
    "V2-024 catalog metric fixtures use safe bounded labels and values only.",
    `${V2_024_OBSERVABILITY_FIXTURE_PATH} must not use raw IDs, tenant/store/outlet labels, free text, PII, tokens, or unknown reason-code labels.`,
    [V2_024_OBSERVABILITY_FIXTURE_PATH],
  ));
  return checks;
}

function v2024MetricDescriptorDeclared(source, name, labels) {
  return metricDescriptorDeclared(source, name, labels);
}

function metricDescriptorDeclared(source, name, labels, type) {
  return goCompositeEntriesWithField(source, "Name").some((entry) => {
    const observedName = /\bName:\s*"([^"]+)"/.exec(entry)?.[1];
    const observedType = /\bType:\s*"([^"]+)"/.exec(entry)?.[1];
    const labelsBody = /\bLabels:\s*\[\]string\s*\{([^}]*)\}/.exec(entry)?.[1];
    if (observedName !== name || (type && observedType !== type) || labelsBody === undefined) return false;
    const observedLabels = [...labelsBody.matchAll(/"([^"]+)"/g)].map((match) => match[1]);
    return observedLabels.length === labels.length && observedLabels.every((label, index) => label === labels[index]);
  });
}

async function v2024ProductionRuntimeSource(root) {
  const files = [];
  for (const sourceRoot of V2_024_RUNTIME_SOURCE_ROOTS) {
    files.push(...await listFiles(root, sourceRoot));
  }
  const productionFiles = [...new Set(files)].filter((path) => path.endsWith(".go") && !path.endsWith("_test.go"));
  const contents = await Promise.all(productionFiles.map((path) => readTextIfExists(root, path)));
  return contents.join("\n");
}

function v2024MetricLabelIsSafe(key, value) {
  if (UNSAFE_LABEL_PATTERN.test(key) || PII_PATTERN.test(value)) return false;
  if (key === "reason_code") return V2_024_ALLOWED_REASON_CODES.has(value);
  if (key === "action") return V2_024_ALLOWED_ACTIONS.has(value);
  if (key === "outcome") return V2_024_ALLOWED_OUTCOMES.has(value);
  return false;
}

export async function collectV2029ObservabilityChecks(root = process.cwd()) {
  const descriptorSource = await readTextIfExists(root, V2_029_RUNTIME_DESCRIPTOR_PATH);
  const recorderSource = await readTextIfExists(root, V2_029_RUNTIME_RECORDER_PATH);
  const recorderTestSource = await readTextIfExists(root, V2_029_RUNTIME_TEST_PATH);
  const centralRuntimeProof = v2029CentralRuntimeStrong(recorderSource, recorderTestSource);
  const astAnalysis = await v2029AstRecordings(root);
  const productionRecordings = astAnalysis.recordings;
  const recordingAnalyses = productionRecordings.map((recording) =>
    analyzeV2029Recording(recording, centralRuntimeProof));
  const dashboards = await observabilityDashboardSources(root);
  const alertSources = await observabilityAlertSources(root);
  const dashboardMetricExpressions = dashboards
    .flatMap(({ parsed }) => dashboardTargetExpressions(parsed))
    .filter(v2029ExpressionReferencesUploadMetric);
  const dashboardExpressionsText = dashboardMetricExpressions.join("\n");
  const alertExpressions = alertSources
    .flatMap(({ text }) => alertRuleSections(text).map(alertRuleExpression))
    .filter(Boolean);
  const uploadAlertExpressions = alertExpressions.filter(v2029ExpressionReferencesUploadMetric);
  const checks = [check(
    !astAnalysis.error,
    "OBS-V2-029-GO-AST-ANALYZER",
    "Structured Go AST analysis completed for V2-029 runtime callsites.",
    `Structured Go AST analysis failed: ${astAnalysis.error ?? "unknown error"}.`,
    ["scripts/repo/go-observability-analyzer", V2_029_RUNTIME_SOURCE_ROOT],
  )];

  for (const [metric, labels] of V2_029_REQUIRED_METRICS) {
    const metricType = V2_029_GAUGE_METRICS.has(metric) ? "gauge" : "counter";
    const recorder = metricType === "gauge" ? "RecordUploadGauge" : "RecordUploadMetric";
    checks.push(check(
      metricDescriptorDeclared(descriptorSource, metric, labels, metricType),
      "OBS-V2-029-DESCRIPTOR",
      `${metric} has its exact bounded central ${metricType} descriptor.`,
      `${V2_029_RUNTIME_DESCRIPTOR_PATH} must declare ${metric} as a ${metricType} with labels ${labels.join(", ")}.`,
      [V2_029_RUNTIME_DESCRIPTOR_PATH],
    ));
    checks.push(check(
      recordingAnalyses.some((analysis) => analysis.safe && analysis.recording.recorder === recorder && analysis.recording.metric === metric),
      "OBS-V2-029-RUNTIME-CALLSITE",
      `${metric} has a non-test production recording callsite.`,
      `${metric} must be recorded from non-test production code outside internal/observability; descriptor-only telemetry is insufficient.`,
      [V2_029_RUNTIME_SOURCE_ROOT, V2_029_RUNTIME_DESCRIPTOR_PATH],
    ));
    checks.push(check(
      prometheusMetricReferenced(dashboardExpressionsText, metric),
      "OBS-V2-029-DASHBOARD-METRIC",
      `${metric} is queried by an upload dashboard panel.`,
      `A Grafana dashboard under ${V2_029_DASHBOARD_ROOT} must query ${metric}.`,
      dashboards.map(({ path }) => path),
    ));
    checks.push(check(
      uploadAlertExpressions.some((expression) => prometheusMetricReferenced(expression, metric)),
      "OBS-V2-029-ALERT-METRIC",
      `${metric} is queried by an upload alert rule.`,
      `An alert rule under ${V2_029_ALERT_ROOT} must query ${metric}.`,
      alertSources.map(({ path }) => path),
    ));
  }

  const uploadExpressions = [...dashboardMetricExpressions, ...uploadAlertExpressions];
  const unsafeLabels = [...new Set(uploadExpressions
    .flatMap(prometheusExpressionLabels)
    .filter((label) => !V2_029_ALLOWED_METRIC_LABELS.has(label)))].sort();
  checks.push(check(
    unsafeLabels.length === 0,
    "OBS-V2-029-BOUNDED-LABELS",
    "V2-029 upload dashboards and alerts use only bounded kind/state/result/problem_code/env labels.",
    `V2-029 upload metric expressions must reject upload/store/outlet/actor IDs, filenames, checksums, variant/storage/object references, URLs, customer data, and other unbounded labels; found: ${unsafeLabels.join(", ")}.`,
    [...dashboards.map(({ path }) => path), ...alertSources.map(({ path }) => path)],
  ));

  const unsafeQueryValues = uploadExpressions
    .flatMap(prometheusExpressionLabelMatchers)
    .filter(({ label, operator, value }) => !v2029MetricLabelValueAllowed(label, operator, value));
  checks.push(check(
    unsafeQueryValues.length === 0,
    "OBS-V2-029-BOUNDED-LABEL-VALUES",
    "V2-029 upload dashboard and alert label values are finite and private-safe.",
    `V2-029 upload metric query labels must use finite allowlisted values; found: ${formatLabelMatchers(unsafeQueryValues)}.`,
    [...dashboards.map(({ path }) => path), ...alertSources.map(({ path }) => path)],
  ));

  const unsafeRuntimeRecordings = recordingAnalyses.filter((analysis) => !analysis.safe);
  checks.push(check(
    unsafeRuntimeRecordings.length === 0,
    "OBS-V2-029-RUNTIME-LABEL-VALUES",
    "V2-029 runtime recording label maps are locally proven, complete, finite, and private-safe.",
    `V2-029 runtime recording label maps must be inline or same-function immutable local literals with exact labels and safe literal values; found: ${formatRecordingAnalysisFailures(unsafeRuntimeRecordings)}.`,
    [V2_029_RUNTIME_SOURCE_ROOT],
  ));

  const signatureExpressions = uploadExpressions.filter((expression) =>
    [...V2_029_SIGNATURE_METRICS].some((metric) => prometheusMetricReferenced(expression, metric)));
  const unsafeSignatureLabels = [...new Set(signatureExpressions
    .flatMap(prometheusExpressionLabels)
    .filter((label) => label !== "env"))].sort();
  const unsafeSignatureValues = signatureExpressions
    .flatMap(prometheusExpressionLabelMatchers)
    .filter(({ label, operator, value }) => label !== "env" || !v2029MetricLabelValueAllowed(label, operator, value));
  const unsafeSignatureRecordings = recordingAnalyses.filter((analysis) =>
    V2_029_SIGNATURE_METRICS.has(analysis.recording.metric) && !analysis.safe);
  checks.push(check(
    unsafeSignatureLabels.length === 0 && unsafeSignatureValues.length === 0 && unsafeSignatureRecordings.length === 0,
    "OBS-V2-029-SIGNATURE-PRIVACY",
    "V2-029 scanner signature telemetry exposes only age/freshness with an optional env dimension.",
    `V2-029 scanner signature telemetry must never expose raw engine or version strings; found labels: ${unsafeSignatureLabels.join(", ") || "none"}; runtime maps: ${formatRecordingAnalysisFailures(unsafeSignatureRecordings) || "none"}.`,
    [...dashboards.map(({ path }) => path), ...alertSources.map(({ path }) => path), V2_029_RUNTIME_DESCRIPTOR_PATH],
  ));

  return checks;
}

export async function collectV2033ObservabilityChecks(root = process.cwd()) {
  const descriptorSource = await readTextIfExists(root, V2_033_RUNTIME_DESCRIPTOR_PATH);
  const runtimeSource = await v2033ProductionRuntimeSource(root);
  const runtimeBoundarySource = await v2033ProductionRuntimeSource(root, true);
  const observabilitySource = await readTextIfExists(root, V2_033_OBSERVABILITY_SOURCE_PATH);
  const dashboards = await observabilityDashboardSources(root);
  const alertSources = await observabilityAlertSources(root);
  const dashboardExpressions = dashboards
    .flatMap(({ parsed }) => dashboardTargetExpressions(parsed))
    .filter(v2033ExpressionReferencesParserMetric);
  const alertSections = alertSources.flatMap(({ path, text }) =>
    alertRuleSections(text).map((section) => ({ path, section, name: /^\s*-\s*alert:\s*(\S+)/.exec(section)?.[1] ?? "", expression: alertRuleExpression(section) })));
  const parserAlertSections = alertSections.filter(({ name }) => V2_033_REQUIRED_ALERTS.has(name));
  const parserExpressions = parserAlertSections.map(({ expression }) => expression).filter(Boolean);
  const checks = [];

  for (const [metric, labels] of V2_033_REQUIRED_METRICS) {
    const metricType = metric.endsWith("_bucket") ? "histogram" : "counter";
    checks.push(check(
      metricDescriptorDeclared(descriptorSource, metric, labels, metricType),
      "OBS-V2-033-DESCRIPTOR",
      `${metric} has its exact bounded central ${metricType} descriptor.`,
      `${V2_033_RUNTIME_DESCRIPTOR_PATH} must declare ${metric} as a ${metricType} with labels ${labels.join(", ")}.`,
      [V2_033_RUNTIME_DESCRIPTOR_PATH],
    ));
    checks.push(check(
      new RegExp(`\\bRecordStorefront(?:Metric(?:Count)?|Histogram)\\s*\\(\\s*["']${escapeRegExp(metric)}["']`).test(runtimeSource),
      "OBS-V2-033-RUNTIME-CALLSITE",
      `${metric} has a non-test import-parser runtime recording callsite.`,
      `${metric} must be recorded from non-test code under ${V2_033_RUNTIME_SOURCE_ROOT}; descriptor-only telemetry is insufficient.`,
      [V2_033_RUNTIME_SOURCE_ROOT, V2_033_RUNTIME_DESCRIPTOR_PATH],
    ));
    checks.push(check(
      dashboardExpressions.some((expression) => prometheusMetricReferenced(expression, metric)),
      "OBS-V2-033-DASHBOARD-METRIC",
      `${metric} is queried by a parser dashboard panel.`,
      `A Grafana dashboard under ${V2_033_DASHBOARD_ROOT} must query ${metric}.`,
      dashboards.map(({ path }) => path),
    ));
  }

  checks.push(check(
    /\brecordParserSecurityOutcome\s*\(\s*["']raw_value_invariant["']/.test(runtimeBoundarySource),
    "OBS-V2-033-RAW-INVARIANT-CALLSITE",
    "V2-033 emits raw-value invariant telemetry from a production parser boundary.",
    `${V2_033_RUNTIME_SOURCE_ROOT} must emit raw_value_invariant outside the observability wrapper when the production redaction or scrub boundary detects private data.`,
    [V2_033_RUNTIME_SOURCE_ROOT, V2_033_OBSERVABILITY_SOURCE_PATH],
  ));

  const runExpressions = dashboardExpressions.filter((expression) => prometheusMetricReferenced(expression, "import_parser_runs_total"));
  const runStates = v2033PositiveMatcherValues(runExpressions, "state");
  const runResults = v2033PositiveMatcherValues(runExpressions, "result");
  const requiredRunStates = ["created", "staged", "failed_parser_error", "cancelled"];
  const requiredRunResults = ["accepted", "success", "failure", "cancelled"];
  checks.push(check(
    requiredRunStates.every((value) => runStates.has(value)) && requiredRunResults.every((value) => runResults.has(value)),
    "OBS-V2-033-RUN-LIFECYCLE",
    "V2-033 parser dashboards expose bounded parse starts and terminal outcomes.",
    "V2-033 parser dashboards must cover created starts plus staged, failed, and cancelled outcomes with bounded results.",
    dashboards.map(({ path }) => path),
  ));

  const rowResults = v2033PositiveMatcherValues(
    dashboardExpressions.filter((expression) => prometheusMetricReferenced(expression, "import_parser_rows_total")),
    "result",
  );
  checks.push(check(
    ["physical", "staged", "error"].every((value) => rowResults.has(value)),
    "OBS-V2-033-ROW-RESULTS",
    "V2-033 parser dashboards expose physical, staged, and error row counts.",
    "V2-033 parser dashboards must explicitly query physical, staged, and error row results.",
    dashboards.map(({ path }) => path),
  ));

  const kindAwareMetrics = [
    "import_parser_runs_total",
    "import_parser_duration_seconds_bucket",
    "import_parser_rows_total",
  ];
  const kindDimensionMissing = kindAwareMetrics.filter((metric) =>
    !dashboardExpressions.some((expression) =>
      prometheusMetricReferenced(expression, metric)
      && prometheusExpressionLabels(expression).includes("import_kind")));
  checks.push(check(
    kindDimensionMissing.length === 0,
    "OBS-V2-033-IMPORT-KIND",
    "V2-033 parser run, duration, and row dashboards retain the closed import-kind dimension.",
    `V2-033 parser dashboards must aggregate or filter run, duration, and row telemetry by import_kind; missing: ${kindDimensionMissing.join(", ")}.`,
    dashboards.map(({ path }) => path),
  ));

  const missingAlerts = [...V2_033_REQUIRED_ALERTS].filter(([name, tokens]) => {
    const alert = parserAlertSections.find((candidate) => candidate.name === name);
    return !alert || tokens.some((token) => !alert.expression.includes(token));
  }).map(([name]) => name);
  checks.push(check(
    missingAlerts.length === 0,
    "OBS-V2-033-ALERT-COVERAGE",
    "V2-033 parser alerts cover sustained failures, unsafe files, RLS, checksum drift, retries, resource limits, and raw-data invariants.",
    `V2-033 parser alert coverage is missing or incomplete: ${missingAlerts.join(", ")}.`,
    alertSources.map(({ path }) => path),
  ));

  const unlinkedAlerts = parserAlertSections
    .filter(({ section }) => !section.includes(V2_033_RUNBOOK_PATH))
    .map(({ name }) => name);
  checks.push(check(
    unlinkedAlerts.length === 0 && parserAlertSections.length === V2_033_REQUIRED_ALERTS.size,
    "OBS-V2-033-ALERT-RUNBOOK",
    "Every required V2-033 parser alert links the parser staging runbook.",
    `Every V2-033 parser alert must link ${V2_033_RUNBOOK_PATH}; unlinked or missing: ${unlinkedAlerts.join(", ") || missingAlerts.join(", ")}.`,
    [...alertSources.map(({ path }) => path), V2_033_RUNBOOK_PATH],
  ));

  const expressions = [...dashboardExpressions, ...parserExpressions];
  const unsafeLabels = [...new Set(expressions
    .flatMap(prometheusExpressionLabels)
    .filter((label) => !V2_033_ALLOWED_METRIC_LABELS.has(label)))].sort();
  checks.push(check(
    unsafeLabels.length === 0,
    "OBS-V2-033-BOUNDED-LABELS",
    "V2-033 parser queries use only bounded format/state/code/result labels.",
    `V2-033 parser queries must reject tenant/store/outlet/upload/run/row/actor IDs, headers, values, filenames, checksums, sheets, cursors, and other unbounded labels; found: ${unsafeLabels.join(", ")}.`,
    [...dashboards.map(({ path }) => path), ...alertSources.map(({ path }) => path)],
  ));

  const unsafeValues = expressions
    .flatMap(prometheusExpressionLabelMatchers)
    .filter(({ label, operator, value }) => !v2033MetricLabelValueAllowed(label, operator, value));
  checks.push(check(
    unsafeValues.length === 0,
    "OBS-V2-033-BOUNDED-LABEL-VALUES",
    "V2-033 parser query label values are finite and private-safe.",
    `V2-033 parser query labels must use finite allowlisted values; found: ${formatLabelMatchers(unsafeValues)}.`,
    [...dashboards.map(({ path }) => path), ...alertSources.map(({ path }) => path)],
  ));

  checks.push(check(
    !V2_033_PRIVATE_FIELD_PATTERN.test(observabilitySource),
    "OBS-V2-033-PRIVACY",
    "V2-033 parser observability code excludes private content, storage authority, formulas, PII, and secrets.",
    "V2-033 parser observability code must not emit raw headers/values, normalized product text, object keys, signed URLs, paths, formulas, PII, or secrets.",
    [V2_033_OBSERVABILITY_SOURCE_PATH],
  ));

  checks.push(check(
    await pathExists(join(root, V2_033_RUNBOOK_PATH)),
    "OBS-V2-033-RUNBOOK",
    `${V2_033_RUNBOOK_PATH} exists.`,
    `${V2_033_RUNBOOK_PATH} must exist before parser alerts can be operated.`,
    [V2_033_RUNBOOK_PATH],
  ));

  const fixtureLedgerProblems = await validateV2033ImportKindFixtureLedger(root);
  checks.push(check(
    fixtureLedgerProblems.length === 0,
    "OBS-V2-033-FIXTURE-LEDGER",
    "V2-033 fixture ledger binds exactly the four closed-kind CSV/XLSX review cases.",
    `V2-033 fixture ledger validation failed: ${fixtureLedgerProblems.slice(0, 3).join("; ")}.`,
    [
      V2_033_FIXTURE_LEDGER_PATH,
      "services/core/internal/importparser/testdata/csv/manifest.json",
      "services/core/internal/importparser/testdata/xlsx/manifest.json",
    ],
  ));

  return checks;
}

export async function validateV2033ImportKindFixtureLedger(root = process.cwd()) {
  const problems = [];
  const ledger = await readJsonIfExists(root, V2_033_FIXTURE_LEDGER_PATH);
  if (!v2033ExactObjectKeys(ledger, [
    "schema_version", "spec_id", "evidence_classification", "pilot_evidence",
    "manifest_interpretation", "cases",
  ])
    || ledger.schema_version !== "v2-033.import-kind-fixture-ledger.v1"
    || ledger.spec_id !== "V2-033"
    || ledger.evidence_classification !== "repository_synthetic_compatibility"
    || ledger.pilot_evidence !== false
    || typeof ledger.manifest_interpretation !== "string"
    || !ledger.manifest_interpretation.includes("four entries declaring a closed import kind")
    || !Array.isArray(ledger.cases)) {
    return ["ledger schema or repository-only evidence classification is invalid"];
  }
  if (/(?:raw_(?:value|values|row|rows|header|headers)|object_key|signed_url|file_path|formula|secret|bearer|customer|phone|email)/i.test(JSON.stringify(ledger))) {
    problems.push("ledger contains private, storage-authority, or free-form raw evidence");
  }
  const expectedKeys = new Set([
    "stock_sheet:csv",
    "stock_sheet:xlsx",
    "fresh_produce_sheet:csv",
    "fresh_produce_sheet:xlsx",
  ]);
  const observedKeys = new Set();
  for (const entry of ledger.cases) {
    if (!v2033ExactObjectKeys(entry, [
      "import_kind", "source_format", "manifest_path", "fixture_path",
      "fixture_sha256", "parser_version", "row_count_physical",
      "row_count_staged", "row_count_error", "expected_safe_codes", "row_oracles",
    ])) {
      problems.push("fixture ledger case has unknown or missing fields");
      continue;
    }
    const key = `${entry.import_kind}:${entry.source_format}`;
    if (!expectedKeys.has(key) || observedKeys.has(key)) {
      problems.push(`fixture ledger has duplicate or unknown case ${key}`);
      continue;
    }
    observedKeys.add(key);
    const manifestPath = `services/core/internal/importparser/testdata/${entry.source_format}/manifest.json`;
    const fixtureName = entry.import_kind === "stock_sheet"
      ? `stock_kind.${entry.source_format}`
      : `fresh_produce_kind.${entry.source_format}`;
    const fixturePath = `services/core/internal/importparser/testdata/${entry.source_format}/${fixtureName}`;
    if (entry.manifest_path !== manifestPath || entry.fixture_path !== fixturePath
      || v2033UnsafeRepositoryPath(entry.manifest_path) || v2033UnsafeRepositoryPath(entry.fixture_path)) {
      problems.push(`fixture ledger paths do not match the closed case ${key}`);
      continue;
    }
    const manifest = await readJsonIfExists(root, manifestPath);
    const declaredKinds = (manifest?.fixtures ?? []).filter((candidate) => candidate?.kind !== undefined);
    if (declaredKinds.some((candidate) => !["stock_sheet", "fresh_produce_sheet", "generator"].includes(candidate.kind))) {
      problems.push(`${manifestPath} contains an unknown declared kind`);
    }
    const kindEntries = declaredKinds.filter((candidate) => expectedKeys.has(`${candidate.kind}:${entry.source_format}`));
    if (kindEntries.length !== 2) {
      problems.push(`${manifestPath} must contain exactly two closed-kind review cases`);
      continue;
    }
    const manifestEntry = kindEntries.find((candidate) => candidate.kind === entry.import_kind);
    if (!manifestEntry || manifestEntry.file !== fixtureName || manifest?.parser_version !== entry.parser_version) {
      problems.push(`fixture ledger identity does not match ${manifestPath} for ${key}`);
      continue;
    }
    let actualFixtureSHA256;
    try {
      actualFixtureSHA256 = `sha256:${createHash("sha256").update(await readFile(join(root, fixturePath))).digest("hex")}`;
    } catch {
      problems.push(`fixture file is missing for ${key}`);
      continue;
    }
    if (entry.fixture_sha256 !== actualFixtureSHA256
      || manifestEntry.sha256 !== actualFixtureSHA256.slice("sha256:".length)
      || entry.row_count_physical !== manifestEntry.total
      || entry.row_count_staged !== manifestEntry.staged
      || entry.row_count_error !== manifestEntry.errors) {
      problems.push(`fixture checksum or counts drifted for ${key}`);
    }
    const expectedSafeCodes = [...new Set([
      ...(manifestEntry.expected_code ? [manifestEntry.expected_code] : []),
      ...(manifestEntry.rows ?? []).flatMap((row) => row.safe_reasons ?? []),
    ])].sort();
    if (JSON.stringify(entry.expected_safe_codes) !== JSON.stringify(expectedSafeCodes)) {
      problems.push(`fixture safe codes drifted for ${key}`);
    }
    const expectedRows = (manifestEntry.rows ?? []).map((row) => ({
      source_row: row.source_row,
      row_hash: row.row_hash,
      candidate_digest: row.candidate_digest,
      row_state: row.row_state,
      safe_reasons: row.safe_reasons ?? [],
    }));
    if (JSON.stringify(entry.row_oracles) !== JSON.stringify(expectedRows)) {
      problems.push(`fixture row oracle hashes drifted for ${key}`);
    }
  }
  if (ledger.cases.length !== 4 || observedKeys.size !== expectedKeys.size
    || [...expectedKeys].some((key) => !observedKeys.has(key))) {
    problems.push("fixture ledger must contain exactly stock/fresh-produce by CSV/XLSX");
  }
  return [...new Set(problems)];
}

function v2033ExactObjectKeys(value, keys) {
  return Boolean(value)
    && typeof value === "object"
    && !Array.isArray(value)
    && JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...keys].sort());
}

function v2033UnsafeRepositoryPath(value) {
  return typeof value !== "string"
    || value === ""
    || isAbsolute(value)
    || value.split(/[\\/]/).includes("..")
    || value.includes("\\");
}

async function v2033ProductionRuntimeSource(root, excludeObservabilityWrapper = false) {
  const files = (await listFiles(root, V2_033_RUNTIME_SOURCE_ROOT))
    .filter((path) =>
      path.endsWith(".go")
      && !path.endsWith("_test.go")
      && (!excludeObservabilityWrapper || path !== V2_033_OBSERVABILITY_SOURCE_PATH));
  const contents = await Promise.all(files.map((path) => readTextIfExists(root, path)));
  return contents.join("\n");
}

function v2033ExpressionReferencesParserMetric(expression) {
  return [...V2_033_REQUIRED_METRICS.keys()].some((metric) => prometheusMetricReferenced(expression, metric));
}

function v2033MetricLabelValueAllowed(label, operator, value) {
  if (label === "le") return true;
  const allowed = V2_033_ALLOWED_LABEL_VALUES.get(label);
  if (!allowed) return false;
  if (value === `$${label}`) return true;
  const values = operator.includes("~") ? value.split("|") : [value];
  return values.length > 0 && values.every((candidate) => allowed.has(candidate));
}

function v2033PositiveMatcherValues(expressions, label) {
  const values = new Set();
  for (const matcher of expressions.flatMap(prometheusExpressionLabelMatchers)) {
    if (matcher.label !== label || matcher.operator.startsWith("!")) continue;
    for (const value of matcher.operator.includes("~") ? matcher.value.split("|") : [matcher.value]) {
      values.add(value);
    }
  }
  return values;
}

function v2029ExpressionReferencesUploadMetric(expression) {
  return [...V2_029_REQUIRED_METRICS.keys()].some((metric) => prometheusMetricReferenced(expression, metric));
}

async function observabilityDashboardSources(root) {
  const files = (await listFiles(root, V2_029_DASHBOARD_ROOT)).filter((path) => path.endsWith(".grafana.json"));
  const sources = [];
  for (const path of files) {
    const parsed = await readJsonIfExists(root, path);
    if (parsed) sources.push({ path, parsed });
  }
  return sources;
}

async function observabilityAlertSources(root) {
  const files = (await listFiles(root, V2_029_ALERT_ROOT)).filter((path) => /\.ya?ml$/.test(path));
  return Promise.all(files.map(async (path) => ({ path, text: await readTextIfExists(root, path) })));
}

function alertRuleSections(text) {
  return text.split(/\n(?=\s*-\s*alert:\s*)/).filter((section) => /^\s*-\s*alert:\s*/.test(section));
}

function alertRuleExpression(section) {
  const lines = section.split(/\r?\n/);
  for (let index = 0; index < lines.length; index += 1) {
    const match = /^(\s*)expr:\s*(.*?)\s*$/.exec(lines[index]);
    if (!match) continue;
    if (!/^[|>][+-]?$/.test(match[2])) return match[2];
    const baseIndent = match[1].length;
    const expressionLines = [];
    for (let cursor = index + 1; cursor < lines.length; cursor += 1) {
      if (lines[cursor].trim() === "") {
        expressionLines.push("");
        continue;
      }
      const indent = /^\s*/.exec(lines[cursor])?.[0].length ?? 0;
      if (indent <= baseIndent) break;
      expressionLines.push(lines[cursor].trim());
    }
    return expressionLines.join("\n");
  }
  return "";
}

function prometheusExpressionLabels(expression) {
  const labels = prometheusExpressionLabelMatchers(expression).map(({ label }) => label);
  for (const modifier of expression.matchAll(/\b(?:by|without|on|ignoring|group_left|group_right)\s*\(([^)]*)\)/g)) {
    labels.push(...modifier[1].split(",").map((label) => label.trim()).filter(Boolean));
  }
  return labels;
}

function prometheusExpressionLabelMatchers(expression) {
  const matchers = [];
  for (const selector of expression.matchAll(/\{([^}]*)\}/g)) {
    for (const matcher of selector[1].matchAll(/(?:^|,)\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*(=~|!~|!=|=)\s*"((?:\\.|[^"\\])*)"/g)) {
      matchers.push({ label: matcher[1], operator: matcher[2], value: matcher[3] });
    }
  }
  return matchers;
}

function analyzeV2029Recording(recording, centralRuntimeProof) {
  const expectedLabels = V2_029_REQUIRED_METRICS.get(recording.metric);
  if (!expectedLabels) return { recording, safe: false, reason: "unknown metric" };
  if (!recording.canonical) {
    return { recording, safe: false, reason: "noncanonical recorder" };
  }
  if (!recording.resolved) return { recording, safe: false, reason: "unresolved or mutable label map" };
  const observedLabels = recording.entries.map(({ label }) => label);
  const sortedObservedLabels = [...observedLabels].sort();
  const sortedExpectedLabels = [...expectedLabels].sort();
  if (sortedObservedLabels.length !== sortedExpectedLabels.length
    || sortedObservedLabels.some((label, index) => label !== sortedExpectedLabels[index])) {
    return { recording, safe: false, reason: `labels ${observedLabels.join(",") || "<none>"}` };
  }
  const unsafeLiteral = recording.entries.find((entry) =>
    entry.literal && !v2029MetricLabelValueAllowed(entry.label, "=", entry.value));
  if (unsafeLiteral) {
    return { recording, safe: false, reason: `${unsafeLiteral.label}=${JSON.stringify(unsafeLiteral.value)}` };
  }
  const nonliteral = recording.entries.find((entry) => !entry.literal);
  if (nonliteral && !centralRuntimeProof.strong) {
    const missing = Object.entries(centralRuntimeProof.components).filter(([, present]) => !present).map(([name]) => name).join("+");
    return { recording, safe: false, reason: `${nonliteral.label}=<unproven nonliteral${missing ? `; missing ${missing}` : ""}>` };
  }
  return { recording, safe: true, reason: "" };
}

async function v2029AstRecordings(root) {
  try {
    const analyzerBinary = await goObservabilityAnalyzerBinary();
    const { stdout } = await execFileAsync(analyzerBinary, ["--root", root], {
      cwd: dirname(GO_OBSERVABILITY_ANALYZER_PATH),
      env: { ...process.env, GO111MODULE: "off" },
      maxBuffer: 4 * 1024 * 1024,
    });
    const recordings = JSON.parse(stdout);
    return { recordings: Array.isArray(recordings) ? recordings : [], error: Array.isArray(recordings) ? undefined : "analyzer output was not an array" };
  } catch (error) {
    return { recordings: [], error: error instanceof Error ? error.message : String(error) };
  }
}

async function goObservabilityAnalyzerBinary() {
  goObservabilityAnalyzerBinaryPromise ??= (async () => {
    goObservabilityAnalyzerTempDir = await mkdtemp(join(tmpdir(), "zapna-go-observability-analyzer-"));
    const binary = join(goObservabilityAnalyzerTempDir, `analyzer${process.platform === "win32" ? ".exe" : ""}`);
    await execFileAsync("go", ["build", "-o", binary, GO_OBSERVABILITY_ANALYZER_PATH], {
      cwd: dirname(GO_OBSERVABILITY_ANALYZER_PATH),
      env: { ...process.env, GO111MODULE: "off" },
      maxBuffer: 4 * 1024 * 1024,
    });
    return binary;
  })();
  return goObservabilityAnalyzerBinaryPromise;
}

function v2029CentralRuntimeStrong(recorderSource, testSource) {
  const runtimeFunctions = findGoFunctionBodies(recorderSource);
  const testFunctions = findGoFunctionBodies(testSource);
  const metricRecorder = goFunctionSource(recorderSource, runtimeFunctions, "RecordUploadMetric");
  const gaugeRecorder = goFunctionSource(recorderSource, runtimeFunctions, "RecordUploadGauge");
  const validator = goFunctionSource(recorderSource, runtimeFunctions, "safeUploadMetricLabels");
  const valueDispatch = goFunctionSource(recorderSource, runtimeFunctions, "uploadMetricLabelValueAllowed");
  const dispatchSets = new Map([
    ["env", "uploadMetricEnvironments"],
    ["kind", "uploadMetricKinds"],
    ["result", "uploadMetricResults"],
    ["problem_code", "uploadMetricProblemCodes"],
    ["state", "uploadMetricStates"],
  ]);
  const recordersStrong = [metricRecorder, gaugeRecorder].every((body) => {
    const validation = body.indexOf("safeUploadMetricLabels(");
    const storage = body.indexOf("storefrontMetricCounterFor(");
    const emission = body.indexOf("recordStorefrontOTel");
    return validation !== -1
      && storage > validation
      && emission > validation
      && /if\s+err\s*!=\s*nil\s*\{\s*return\s+err\s*\}/.test(body);
  });
  const validatorStrong = /for\s+key\s*,\s*value\s*:=\s*range\s+labels/.test(validator)
    && /forbiddenMetricLabels\s*\[\s*key\s*\]/.test(validator)
    && /!slices\.Contains\s*\(\s*descriptor\.Labels\s*,\s*key\s*\)/.test(validator)
    && /ContainsUnsafeTelemetryValue\s*\(\s*value\s*\)/.test(validator)
    && /for\s+_\s*,\s*label\s*:=\s*range\s+descriptor\.Labels/.test(validator)
    && /value\s*==\s*""/.test(validator)
    && /!uploadMetricLabelValueAllowed\s*\(\s*label\s*,\s*value\s*\)/.test(validator);
  const dispatchStrong = [...dispatchSets].every(([label, setName]) =>
    new RegExp(`case\\s+"${escapeRegExp(label)}"\\s*:[\\s\\S]{0,180}?\\b${escapeRegExp(setName)}\\s*\\[\\s*value\\s*\\]`).test(valueDispatch));
  const finiteSetsStrong = [...dispatchSets].every(([label, setName]) => {
    const observed = goSetOfStringValues(recorderSource, setName);
    const expected = V2_029_ALLOWED_LABEL_VALUES.get(label) ?? new Set();
    return observed.size === expected.size && [...observed].every((value) => expected.has(value));
  });
  const testsStrong = v2029CentralRuntimeTestsStrong(testSource, testFunctions);
  const components = { recorders: recordersStrong, validator: validatorStrong, dispatch: dispatchStrong, finite_sets: finiteSetsStrong, tests: testsStrong };
  return { strong: Object.values(components).every(Boolean), components };
}

function v2029CentralRuntimeTestsStrong(source, functions) {
  const metricTest = goFunctionSource(source, functions, "TestV2029UploadMetricRecorderRejectsUnsafeOrUnboundedLabels");
  const gaugeTest = goFunctionSource(source, functions, "TestV2029UploadGaugeRecorderRejectsInvalidValues");
  const scrubberTest = goFunctionSource(source, functions, "TestV2029UploadTelemetryScrubberRejectsPrivateProviderAndContentData");
  return metricTest.includes("RecordUploadMetric(")
    && metricTest.includes('"upload_id"')
    && metricTest.includes("upload_id label accepted")
    && metricTest.includes("unbounded environment accepted")
    && metricTest.includes("unbounded state accepted")
    && metricTest.includes("unbounded problem code accepted")
    && (metricTest.match(/err\s*==\s*nil/g) ?? []).length >= 4
    && gaugeTest.includes("RecordUploadGauge(")
    && gaugeTest.includes("binary upload gauge accepted value above one")
    && /err\s*==\s*nil/.test(gaugeTest)
    && scrubberTest.includes("scanner reply")
    && /ClamAV\s+\d/.test(scrubberTest)
    && /err\s*==\s*nil/.test(scrubberTest);
}

function goFunctionSource(source, functions, name) {
  const declaration = functions.find((candidate) => candidate.name === name);
  return declaration ? source.slice(declaration.start, declaration.bodyEnd) : "";
}

function goSetOfStringValues(source, variable) {
  const masked = maskGoNonCode(source);
  const match = new RegExp(`\\bvar\\s+${escapeRegExp(variable)}\\s*=\\s*setOf\\s*\\(`).exec(masked);
  if (!match) return new Set();
  const open = match.index + match[0].lastIndexOf("(");
  const end = findGoDelimitedEnd(source, open, "(", ")");
  if (end === -1) return new Set();
  const values = splitGoTopLevel(source.slice(open + 1, end - 1), ",")
    .map((entry) => entry.trim())
    .filter(Boolean)
    .map(parseGoStringLiteral);
  return values.every((value) => value !== undefined) ? new Set(values) : new Set();
}

function parseGoStringLiteral(expression) {
  if (expression.startsWith("`") && expression.endsWith("`")) return expression.slice(1, -1);
  if (!expression.startsWith('"') || !expression.endsWith('"')) return undefined;
  try {
    return JSON.parse(expression);
  } catch {
    return undefined;
  }
}

function splitGoTopLevel(source, separator) {
  const parts = [];
  let start = 0;
  const depths = { "(": 0, "[": 0, "{": 0 };
  const pairs = { ")": "(", "]": "[", "}": "{" };
  for (let index = 0; index < source.length; index += 1) {
    const next = skipGoNonCodeToken(source, index);
    if (next !== index) {
      index = next - 1;
      continue;
    }
    if (Object.hasOwn(depths, source[index])) depths[source[index]] += 1;
    if (Object.hasOwn(pairs, source[index])) depths[pairs[source[index]]] -= 1;
    if (source[index] === separator && Object.values(depths).every((depth) => depth === 0)) {
      parts.push(source.slice(start, index));
      start = index + 1;
    }
  }
  parts.push(source.slice(start));
  return parts;
}

function findGoFunctionBodies(source) {
  const functions = [];
  let index = 0;
  while (index < source.length) {
    const next = skipGoNonCodeToken(source, index);
    if (next !== index) {
      index = next;
      continue;
    }
    if (!source.startsWith("func", index)
      || /[a-zA-Z0-9_]/.test(source[index - 1] ?? "")
      || /[a-zA-Z0-9_]/.test(source[index + 4] ?? "")) {
      index += 1;
      continue;
    }
    const bodyStart = findGoFunctionBodyStart(source, index + 4);
    if (bodyStart === -1) {
      index += 4;
      continue;
    }
    const bodyEnd = findGoDelimitedEnd(source, bodyStart, "{", "}");
    if (bodyEnd === -1) break;
    const header = source.slice(index, bodyStart);
    const name = /^func\s+(?:\([^)]*\)\s*)?([a-zA-Z_][a-zA-Z0-9_]*)\s*\(/.exec(header)?.[1];
    functions.push({ start: index, bodyStart, bodyEnd, name });
    index = bodyEnd;
  }
  return functions;
}

function findGoFunctionBodyStart(source, start) {
  let parentheses = 0;
  let brackets = 0;
  let sawParameters = false;
  for (let index = start; index < source.length; index += 1) {
    const next = skipGoNonCodeToken(source, index);
    if (next !== index) {
      index = next - 1;
      continue;
    }
    if (source[index] === "(") parentheses += 1;
    if (source[index] === ")") {
      parentheses -= 1;
      if (parentheses === 0) sawParameters = true;
    }
    if (source[index] === "[") brackets += 1;
    if (source[index] === "]") brackets -= 1;
    if (source[index] === "{" && parentheses === 0 && brackets === 0 && sawParameters) return index;
    if (source[index] === ";" && parentheses === 0) return -1;
  }
  return -1;
}

function findGoDelimitedEnd(source, open, openCharacter, closeCharacter) {
  let depth = 0;
  let index = open;
  while (index < source.length) {
    const next = skipGoNonCodeToken(source, index);
    if (next !== index) {
      index = next;
      continue;
    }
    if (source[index] === openCharacter) depth += 1;
    if (source[index] === closeCharacter) {
      depth -= 1;
      if (depth === 0) return index + 1;
    }
    index += 1;
  }
  return -1;
}

function goCompositeEntriesWithField(source, field) {
  const entries = [];
  let index = 0;
  const fieldPattern = new RegExp(`^\\{\\s*${escapeRegExp(field)}\\s*:`);
  while (index < source.length) {
    const next = skipGoNonCodeToken(source, index);
    if (next !== index) {
      index = next;
      continue;
    }
    if (source[index] !== "{") {
      index += 1;
      continue;
    }
    const candidate = source.slice(index);
    if (!fieldPattern.test(candidate)) {
      index += 1;
      continue;
    }
    const end = findGoDelimitedEnd(source, index, "{", "}");
    if (end === -1) break;
    entries.push(source.slice(index, end));
    index = end;
  }
  return entries;
}

function skipGoNonCodeToken(source, index) {
  if (source.startsWith("//", index)) {
    const newline = source.indexOf("\n", index + 2);
    return newline === -1 ? source.length : newline + 1;
  }
  if (source.startsWith("/*", index)) {
    const end = source.indexOf("*/", index + 2);
    return end === -1 ? source.length : end + 2;
  }
  const quote = source[index];
  if (quote !== '"' && quote !== "'" && quote !== "`") return index;
  let cursor = index + 1;
  while (cursor < source.length) {
    if (quote !== "`" && source[cursor] === "\\") {
      cursor += 2;
      continue;
    }
    if (source[cursor] === quote) return cursor + 1;
    cursor += 1;
  }
  return source.length;
}

function maskGoNonCode(source) {
  const characters = [...source];
  for (let index = 0; index < source.length;) {
    const next = skipGoNonCodeToken(source, index);
    if (next === index) {
      index += 1;
      continue;
    }
    for (let cursor = index; cursor < next; cursor += 1) {
      if (characters[cursor] !== "\n" && characters[cursor] !== "\r") characters[cursor] = " ";
    }
    index = next;
  }
  return characters.join("");
}

function v2029MetricLabelValueAllowed(label, operator, value) {
  const allowed = V2_029_ALLOWED_LABEL_VALUES.get(label);
  if (!allowed) return false;
  if (value === `$${label}`) return true;
  const values = operator.includes("~") ? value.split("|") : [value];
  return values.length > 0 && values.every((candidate) => allowed.has(candidate));
}

function formatLabelMatchers(matchers) {
  return matchers.map(({ label, value }) => `${label}=${JSON.stringify(value)}`).join(", ");
}

function formatRecordingAnalysisFailures(analyses) {
  return analyses.map(({ recording, reason }) => `${recording.metric}: ${reason}`).join(", ");
}

function prometheusMetricReferenced(expression, metric) {
  return new RegExp(`(?:^|[^a-zA-Z0-9_:])${escapeRegExp(metric)}(?:$|[^a-zA-Z0-9_:])`).test(expression);
}

export async function collectV2004ObservabilityChecks(root = process.cwd()) {
  const checks = [];
  checks.push(...(await checkV2004Dashboards(root)));
  checks.push(...(await checkV2004Alerts(root)));
  checks.push(...(await checkV2004Runbook(root)));
  checks.push(...(await checkV2004DeclaredMetricReferences(root)));
  checks.push(...(await checkV2004Fixtures(root)));
  checks.push(...(await checkV2004GoDescriptors(root)));
  checks.push(...(await checkV2004RuntimeTelemetry(root)));
  return checks;
}

function parsePrometheusMetrics(text) {
  const metrics = [];
  for (const rawLine of text.split(/\r?\n/)) {
    const raw = rawLine.trim();
    if (raw === "" || raw.startsWith("#")) {
      continue;
    }
    const match = /^([a-zA-Z_:][a-zA-Z0-9_:]*)(?:\{([^}]*)\})?\s+[-+]?(?:\d+|\d*\.\d+)(?:[eE][-+]?\d+)?(?:\s+\d+)?$/.exec(raw);
    if (!match) {
      continue;
    }
    metrics.push({ name: match[1], labels: parsePrometheusLabels(match[2] ?? ""), raw });
  }
  return metrics;
}

function parsePrometheusLabels(text) {
  const labels = new Map();
  if (text.trim() === "") {
    return labels;
  }
  for (const part of text.split(",")) {
    const [rawKey, ...rawValueParts] = part.split("=");
    const key = rawKey.trim();
    const value = rawValueParts.join("=").trim().replace(/^"|"$/g, "");
    if (key !== "") {
      labels.set(key, value);
    }
  }
  return labels;
}

function sameStringSet(left, right) {
  return left.length === right.length && left.every((value) => right.includes(value));
}

export async function collectV2050ObservabilityChecks(root = process.cwd()) {
  const checks = [];
  checks.push(...(await checkV2050Dashboard(root)));
  checks.push(...(await checkV2050Alerts(root)));
  checks.push(...(await checkV2050Fixtures(root)));
  checks.push(...(await checkV2050GoFiles(root)));
  return checks;
}

export async function collectV2026ObservabilityChecks(root = process.cwd()) {
  const checks = [];
  for (const path of V2_026_SCHEMA_PATHS) {
    checks.push(check(await pathExists(join(root, path)), "OBS-V2-026-SCHEMA-PATH", `${path} exists.`, `${path} is missing.`, [path]));
  }

  const migrationSQL = [
    await readTextIfExists(root, "services/core/migrations/202606290057_v2_026_auth_security_event_audit.sql"),
    await readTextIfExists(root, "services/core/migrations/202606290058_v2_026_auth_security_event_safe_payload_repair.sql"),
  ].join("\n");
  const eventCode = await readTextIfExists(root, "services/core/internal/authstepup/security_event.go");

  checks.push(check(
    /CREATE\s+TABLE\s+IF\s+NOT\s+EXISTS\s+auth_security_event/i.test(migrationSQL)
      && /schema_version\s+TEXT\s+NOT\s+NULL/i.test(migrationSQL)
      && /auth-security-event-v1/i.test(migrationSQL)
      && /safe_payload\s+JSONB\s+NOT\s+NULL/i.test(migrationSQL)
      && /auth_security_event_safe_payload_safe_check[\s\S]*auth_security_event_safe_payload_is_safe\s*\(\s*safe_payload\s*\)/i.test(migrationSQL),
    "OBS-V2-026-AUTH-SECURITY-EVENT-SCHEMA",
    "auth_security_event schema, version, and safe payload constraint are present.",
    "V2-026 auth_security_event schema must include schema_version, safe_payload, and the DB safe-payload check.",
    V2_026_SCHEMA_PATHS.slice(0, 2),
  ));
  checks.push(check(
    /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+auth_security_event_safe_payload_is_safe/i.test(migrationSQL)
      && /auth_security_event_payload_key_is_safe/i.test(migrationSQL)
      && /auth_security_event_payload_text_is_safe/i.test(migrationSQL)
      && /providerpayload/i.test(migrationSQL)
      && /webauthn/i.test(migrationSQL)
      && /totp/i.test(migrationSQL),
    "OBS-V2-026-AUTH-SECURITY-EVENT-SAFE-PAYLOAD",
    "auth_security_event DB safe-payload enforcement is present.",
    "V2-026 auth_security_event DB safe-payload enforcement must reject provider payloads, WebAuthn/TOTP data, raw tokens, phone values, IPs, bodies, and secrets.",
    V2_026_SCHEMA_PATHS.slice(0, 2),
  ));
  checks.push(check(
    /CREATE\s+TRIGGER\s+auth_security_event_append_only[\s\S]*BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+auth_security_event/i.test(migrationSQL)
      && /ALTER\s+TABLE\s+auth_security_event\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(migrationSQL)
      && /CREATE\s+POLICY\s+auth_security_event_tenant_isolation/i.test(migrationSQL),
    "OBS-V2-026-AUTH-SECURITY-EVENT-FAIL-CLOSED",
    "auth_security_event append-only and forced RLS controls are present.",
    "V2-026 auth_security_event must be append-only and protected by forced tenant RLS.",
    V2_026_SCHEMA_PATHS.slice(0, 2),
  ));
  checks.push(check(
    V2_026_EVENT_NAMES.every((eventName) => migrationSQL.includes(eventName) && eventCode.includes(eventName)),
    "OBS-V2-026-AUTH-SECURITY-EVENT-NAMES",
    "All V2-026 auth security event names are present in schema and Go constants.",
    "V2-026 auth security event names must match the slice-4 plan and spec.",
    V2_026_SCHEMA_PATHS,
  ));

  const challengeLatency = await readJsonIfExists(root, V2_026_STEP_UP_CHALLENGE_LATENCY_EVIDENCE_PATH);
  checks.push(check(
    Boolean(challengeLatency),
    "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-EVIDENCE",
    "Step-up challenge creation latency evidence exists.",
    "V2-026 step-up challenge creation requires staging or production p95 latency evidence.",
    [V2_026_STEP_UP_CHALLENGE_LATENCY_EVIDENCE_PATH],
  ));
  if (challengeLatency) {
    checks.push(check(
      v2026StepUpChallengeLatencyWithin(challengeLatency, 300),
      "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-SLO",
      "Step-up challenge creation p95 latency evidence is within 300 ms.",
      "V2-026 step-up challenge creation p95 latency evidence must be <= 300 ms and exclude proof provider latency.",
      [V2_026_STEP_UP_CHALLENGE_LATENCY_EVIDENCE_PATH],
    ));
    checks.push(check(
      !PII_PATTERN.test(JSON.stringify(challengeLatency)),
      "OBS-V2-026-STEP-UP-CHALLENGE-LATENCY-NO-PII",
      "Step-up challenge latency evidence avoids PII and secrets.",
      "V2-026 step-up challenge latency evidence must not contain PII, tenant IDs, actor IDs, target IDs, phones, tokens, or secrets.",
      [V2_026_STEP_UP_CHALLENGE_LATENCY_EVIDENCE_PATH],
    ));
  }

  checks.push(...(await checkV2026Plan22Dashboard(root)));
  checks.push(...(await checkV2026Plan22RuntimeTelemetry(root)));
  checks.push(...(await checkV2026Plan22Alerts(root)));
  checks.push(...(await checkV2026Plan22Runbook(root)));
  checks.push(...(await checkV2026Plan22RolloutFlags(root)));
  checks.push(...(await checkV2026Plan22Rollback(root)));
  return checks;
}

async function checkV2004Dashboards(root) {
  const checks = [];
  for (const dashboard of V2_004_DASHBOARDS) {
    const fullPath = join(root, dashboard.path);
    if (!(await pathExists(fullPath))) {
      checks.push(check(false, "OBS-V2-004-DASHBOARD", `${dashboard.path} exists.`, `${dashboard.path} is missing.`, [dashboard.path]));
      continue;
    }
    const text = await readFile(fullPath, "utf8");
    const parsed = parseJson(text);
    checks.push(check(Boolean(parsed), "OBS-V2-004-DASHBOARD-JSON", `${dashboard.path} is valid JSON.`, `${dashboard.path} must be valid Grafana JSON.`, [dashboard.path]));
    if (!parsed) continue;
    const panelTitles = new Set((parsed.panels ?? []).map((panel) => panel.title));
    checks.push(check(parsed.title === dashboard.title, "OBS-V2-004-DASHBOARD-TITLE", `${dashboard.title} title is present.`, `${dashboard.path} must use title ${dashboard.title}.`, [dashboard.path]));
    for (const panel of dashboard.panels) {
      checks.push(check(panelTitles.has(panel), "OBS-V2-004-DASHBOARD-PANEL", `${dashboard.title} includes ${panel}.`, `${dashboard.path} must include panel ${panel}.`, [dashboard.path]));
    }
    checks.push(check(!PII_PATTERN.test(text) && !UNSAFE_LABEL_PATTERN.test(dashboardExpressions(parsed)), "OBS-V2-004-NO-PII-LABELS", `${dashboard.path} avoids unsafe labels and raw PII.`, `${dashboard.path} must not contain raw PII, secrets, or unsafe metric labels.`, [dashboard.path]));
  }
  return checks;
}

async function checkV2004Alerts(root) {
  const path = "infra/observability/alerts/storefront-api-base.yml";
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-004-ALERTS", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const checks = [check(!PII_PATTERN.test(text), "OBS-V2-004-ALERTS-NO-PII", "Alert rules avoid raw PII and secrets.", `${path} must avoid raw PII and secrets.`, [path])];
  for (const alert of V2_004_ALERTS) {
    checks.push(check(text.includes(`alert: ${alert}`), "OBS-V2-004-ALERT", `${alert} rule exists.`, `${path} must define ${alert}.`, [path]));
    checks.push(check(text.includes(`alert: ${alert}`) && text.includes("runbook: ops/runbooks/storefront-api-base.md"), "OBS-V2-004-ALERT-RUNBOOK", `${alert} links the Storefront API runbook.`, `${alert} must link ops/runbooks/storefront-api-base.md.`, [path, "ops/runbooks/storefront-api-base.md"]));
  }
  const webhookAlert = alertSection(text, "StorefrontAPIWebhookUnresolvedOrDLQP1");
  checks.push(check(
    v2004WebhookAlertSemantics(webhookAlert),
    "OBS-V2-004-WEBHOOK-ALERT-SEMANTICS",
    "Webhook unresolved alert matches tenant_unresolved/error_code/null-resolved or dead_lettered semantics and excludes duplicates.",
    "Webhook unresolved alert must select tenant_unresolved rows with webhook.tenant_unresolved and null resolved tenant, or dead_lettered rows, while excluding resolved or pure duplicate rows.",
    [path],
  ));
  return checks;
}

async function checkV2004Runbook(root) {
  const path = "ops/runbooks/storefront-api-base.md";
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-004-RUNBOOK", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const checks = [
    check(!PII_PATTERN.test(text), "OBS-V2-004-RUNBOOK-NO-PII", "Runbook avoids raw PII and secrets.", `${path} must avoid raw PII and secrets.`, [path]),
    check(text.includes("Support can search by request_id") && text.includes("Support cannot search by raw bearer token"), "OBS-V2-004-SUPPORT-SEARCH", "Support search allow/deny rules are present.", `${path} must document safe and forbidden support search rules.`, [path]),
  ];
  for (const alert of V2_004_ALERTS) {
    const section = sectionFor(text, alert);
    checks.push(check(section.length > 0, "OBS-V2-004-RUNBOOK-ALERT", `${alert} runbook section exists.`, `${path} must include ${alert}.`, [path]));
    for (const field of V2_004_RUNBOOK_FIELDS) {
      checks.push(check(section.includes(field), "OBS-V2-004-RUNBOOK-FIELD", `${alert} includes ${field}.`, `${alert} must include ${field}.`, [path]));
    }
  }
  return checks;
}

async function checkV2004DeclaredMetricReferences(root) {
  const declared = new Set(V2_004_REQUIRED_RUNTIME_METRICS);
  const checks = [];
  for (const path of V2_004_OBSERVABILITY_ARTIFACT_PATHS) {
    const text = await readTextIfExists(root, path);
    if (!text) continue;
    const referenced = storefrontMetricReferences(text);
    const undeclared = [...referenced].filter((metric) => !declared.has(metric)).sort();
    checks.push(check(
      undeclared.length === 0,
      "OBS-V2-004-DECLARED-METRIC-REFERENCE",
      `${path} references only declared V2-004 Storefront API metrics.`,
      `${path} references undeclared Storefront API metrics: ${undeclared.join(", ")}.`,
      [path, "services/core/internal/observability/metrics.go"],
    ));
  }
  return checks;
}

async function checkV2004Fixtures(root) {
  const checks = [];
  const smokePath = "docs/release/production-readiness/v2-004/evidence/staging-smoke.fixture.json";
  const smoke = await readJsonIfExists(root, smokePath);
  checks.push(check(Boolean(smoke), "OBS-V2-004-SMOKE-FIXTURE", `${smokePath} exists and parses.`, `${smokePath} must be valid JSON.`, [smokePath]));
  if (smoke) {
    const checksByName = new Set((smoke.smoke_checks ?? []).map((item) => item.name));
    for (const name of V2_004_SMOKE_CHECKS) {
      checks.push(check(checksByName.has(name), "OBS-V2-004-SMOKE-CHECK", `${name} smoke proof exists.`, `${smokePath} must include ${name}.`, [smokePath]));
    }
    checks.push(check(!PII_PATTERN.test(JSON.stringify(smoke)), "OBS-V2-004-SMOKE-NO-PII", `${smokePath} avoids raw PII.`, `${smokePath} must not contain raw PII or secrets.`, [smokePath]));
  }

  const rollbackPath = "docs/release/production-readiness/v2-004/evidence/rollback-drill.fixture.json";
  const rollback = await readJsonIfExists(root, rollbackPath);
  checks.push(check(Boolean(rollback), "OBS-V2-004-ROLLBACK-FIXTURE", `${rollbackPath} exists and parses.`, `${rollbackPath} must be valid JSON.`, [rollbackPath]));
  if (rollback) {
    const controls = new Set((rollback.controls ?? []).map((item) => item.control));
    for (const control of V2_004_ROLLBACK_CONTROLS) {
      checks.push(check(controls.has(control), "OBS-V2-004-ROLLBACK-CONTROL", `${control} rollback drill exists.`, `${rollbackPath} must include ${control}.`, [rollbackPath]));
    }
    const tables = new Set(rollback.preserved_evidence_tables ?? []);
    for (const table of ["api_audit_log", "idempotency_record", "api_webhook_receipt", "api_rate_limit_policy"]) {
      checks.push(check(tables.has(table), "OBS-V2-004-ROLLBACK-EVIDENCE", `${table} preservation is recorded.`, `${rollbackPath} must preserve ${table}.`, [rollbackPath]));
    }
    checks.push(check(!PII_PATTERN.test(JSON.stringify(rollback)), "OBS-V2-004-ROLLBACK-NO-PII", `${rollbackPath} avoids raw PII.`, `${rollbackPath} must not contain raw PII or secrets.`, [rollbackPath]));
  }
  return checks;
}

async function checkV2004GoDescriptors(root) {
  const paths = [
    "services/core/internal/observability/logging.go",
    "services/core/internal/observability/metrics.go",
    "services/core/internal/observability/tracing.go",
    "services/core/internal/observability/observability_test.go",
  ];
  const checks = [];
  for (const path of paths) {
    checks.push(check(await pathExists(join(root, path)), "OBS-V2-004-GO-DESCRIPTOR", `${path} exists.`, `${path} is missing.`, [path]));
  }
  return checks;
}

async function checkV2004RuntimeTelemetry(root) {
  const metricsPath = "services/core/internal/observability/metrics.go";
  const loggingPath = "services/core/internal/observability/logging.go";
  const tracingPath = "services/core/internal/observability/tracing.go";
  const testPath = "services/core/internal/observability/observability_test.go";
  const metricsSource = await readTextIfExists(root, metricsPath);
  const loggingSource = await readTextIfExists(root, loggingPath);
  const tracingSource = await readTextIfExists(root, tracingPath);
  const testSource = await readTextIfExists(root, testPath);
  const metricRuntimeSource = [metricsSource, testSource].join("\n");
  const logRuntimeSource = [loggingSource, testSource].join("\n");
  const traceRuntimeSource = [tracingSource, testSource].join("\n");
  const productionSource = await v2004ProductionRuntimeSource(root);
  const trustedRuntimeArtifact = await v2004TrustedRuntimeArtifactExists(root);
  const checks = [];

  const hasStorefrontMetricRuntime = /\bRecordStorefront(?:Metric|Gauge|Histogram)\b|\bStorefrontMetricSamples\b|\bStorefrontPrometheusMetricText\b/i.test(metricRuntimeSource);
  for (const metric of V2_004_REQUIRED_RUNTIME_METRICS) {
    const productionMetricCallsite = new RegExp(`\\bRecordStorefront(?:Metric|Gauge|Histogram)\\s*\\(\\s*["']${escapeRegExp(metric)}["']`).test(productionSource);
    checks.push(check(
      metricRuntimeSource.includes(metric) && hasStorefrontMetricRuntime && productionMetricCallsite,
      "OBS-V2-004-RUNTIME-METRIC",
      `${metric} has concrete runtime recording/export proof.`,
      `${metric} must have concrete Storefront API runtime metric recording/export proof from a non-test production callsite, not only descriptor, dashboard, alert, or test references.`,
      [metricsPath, "services/core/internal"],
    ));
  }

  checks.push(check(
    V2_004_REQUIRED_LOG_FIELDS.every((field) => logRuntimeSource.includes(field))
      && /\bValidateRequestLogFields\b|\bRecordStorefrontLog\b|\bScrubLogFields\b/.test(logRuntimeSource),
    "OBS-V2-004-RUNTIME-LOG",
    "Storefront API runtime log fields are validated and scrubbed.",
    "Storefront API runtime logs must validate required fields and scrub unsafe telemetry, not only list descriptor fields.",
    [loggingPath, testPath],
  ));

  checks.push(check(
    V2_004_REQUIRED_TRACE_SPANS.every((span) => traceRuntimeSource.includes(span))
      && /\bRecordRuntimeTraceSpan\b/.test(traceRuntimeSource)
      && /traceparent/i.test(traceRuntimeSource),
    "OBS-V2-004-RUNTIME-TRACE",
    "Storefront API runtime spans and traceparent propagation are wired.",
    "Storefront API runtime spans must be recorded with traceparent propagation, not only listed as descriptors.",
    [tracingPath, testPath],
  ));

  const productionMetricCallsite = /\bRecordStorefront(?:Metric|Gauge|Histogram)\s*\(/.test(productionSource);
  const productionLogCallsite = /\bRecordStorefrontLog\s*\(/.test(productionSource);
  const productionTraceCallsite = V2_004_REQUIRED_TRACE_SPANS.every((span) =>
    new RegExp(`\\bRecordRuntimeTraceSpan\\s*\\([\\s\\S]{0,400}?["']${escapeRegExp(span)}["']`).test(productionSource));
  checks.push(check(
    trustedRuntimeArtifact || (productionMetricCallsite && productionLogCallsite && productionTraceCallsite),
    "OBS-V2-004-RUNTIME-PRODUCTION-CALLSITE",
    "Storefront API runtime telemetry has production callsite or trusted staging runtime artifact proof.",
    "Storefront API runtime telemetry must be wired from non-test production callsites outside internal/observability, or be proven by trusted non-fixture runtime observability artifacts.",
    ["services/core/internal", "docs/release/production-readiness/v2-004/evidence"],
  ));

  return checks;
}

function v2004WebhookAlertSemantics(section) {
  if (!section) return false;
  const usesReceiptAgeMetric = /storefront_api_webhook_receipt_age_seconds/.test(section);
  const hasUnresolvedState = /tenant_unresolved/.test(section);
  const hasDeadLettered = /dead_lettered/.test(section);
  const hasStableError = /error_code\s*=\s*"webhook\.tenant_unresolved"/.test(section);
  const hasUnresolvedResolutionState = /resolution_state\s*=\s*"unresolved"/.test(section);
  const excludesDuplicates = /duplicate\s*=\s*"false"/.test(section);
  const scopesRouteClass = /route_class\s*=~\s*"money\|support\|provider"/.test(section);
  const usesAgeThreshold = />\s*900/.test(section) || />\s*15\s*\*\s*60/.test(section);
  return usesReceiptAgeMetric
    && hasUnresolvedState
    && hasDeadLettered
    && hasStableError
    && hasUnresolvedResolutionState
    && excludesDuplicates
    && scopesRouteClass
    && usesAgeThreshold;
}

async function v2004ProductionRuntimeSource(root) {
  const files = await listFiles(root, "services/core/internal");
  const productionFiles = files.filter((path) =>
    path.endsWith(".go")
    && !path.endsWith("_test.go")
    && !path.includes("\\internal\\observability\\")
    && !path.includes("/internal/observability/"));
  const chunks = [];
  for (const path of productionFiles) {
    chunks.push(await readTextIfExists(root, path));
  }
  return chunks.join("\n");
}

async function v2004TrustedRuntimeArtifactExists(root) {
  const files = await listFiles(root, "docs/release/production-readiness/v2-004/evidence");
  for (const path of files) {
    if (!/observability/i.test(path) || !path.endsWith(".json")) {
      continue;
    }
    const artifact = await readJsonIfExists(root, path);
    if (v2004TrustedRuntimeArtifact(artifact)) {
      return true;
    }
  }
  return false;
}

function v2004TrustedRuntimeArtifact(artifact) {
  return artifact?.schema_version === "v2-004.runtime-observability.v1"
    && artifact.spec_id === "V2-004"
    && artifact.environment === "staging"
    && artifact.privacy_classification === "internal_operational"
    && isTrustedStagingEvidenceSource(artifact.evidence_source)
    && isNonEmptyString(artifact.export_id)
    && isNonEmptyString(artifact.source_system_id)
    && isValidISODate(artifact.captured_at)
    && !referencesFixtureEvidence(artifact)
    && Number(artifact.metric_samples) > 0
    && Number(artifact.log_events) > 0
    && Number(artifact.trace_spans) > 0;
}

function storefrontMetricReferences(text) {
  return new Set(text.match(/\bstorefront_api_[a-zA-Z0-9_:]+\b/g) ?? []);
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

async function checkV2050Dashboard(root) {
  const path = V2_050_DASHBOARD.path;
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-050-DASHBOARD", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const parsed = parseJson(text);
  const checks = [
    check(Boolean(parsed), "OBS-V2-050-DASHBOARD-JSON", `${path} is valid JSON.`, `${path} must be valid Grafana JSON.`, [path]),
    check(!PII_PATTERN.test(text), "OBS-V2-050-DASHBOARD-NO-PII", `${path} avoids raw PII and secrets.`, `${path} must avoid raw PII and secrets.`, [path]),
  ];
  if (!parsed) return checks;
  checks.push(check(parsed.title === V2_050_DASHBOARD.title, "OBS-V2-050-DASHBOARD-TITLE", "API versioning dashboard title is present.", `${path} must use title ${V2_050_DASHBOARD.title}.`, [path]));
  const panelTitles = new Set((parsed.panels ?? []).map((panel) => panel.title));
  for (const panel of V2_050_DASHBOARD.panels) {
    checks.push(check(panelTitles.has(panel), "OBS-V2-050-DASHBOARD-PANEL", `Dashboard includes ${panel}.`, `${path} must include panel ${panel}.`, [path]));
  }
  const expressions = dashboardExpressions(parsed);
  for (const metric of V2_050_DASHBOARD.metrics) {
    checks.push(check(expressions.includes(metric), "OBS-V2-050-DASHBOARD-METRIC", `Dashboard references ${metric}.`, `${path} must reference ${metric}.`, [path]));
  }
  const sunsetPanelExpressions = dashboardExpressions({ panels: (parsed.panels ?? []).filter((panel) => panel.title === "Sunset gate query window and suppressed state") });
  checks.push(check(
    V2_050_SUNSET_DASHBOARD_CONTRACT_METRICS.every((metric) => sunsetPanelExpressions.includes(metric)),
    "OBS-V2-050-DASHBOARD-SUNSET-CONTRACT",
    "Sunset dashboard panel shows exact query window metrics and privacy-rounded active-install counts.",
    `${path} sunset panel must include query window start/end metrics and api_version_sunset_gate_rounded_active_installs.`,
    [path],
  ));
  checks.push(check(!expressions.includes("api_version_unsupported_route_requests_total"), "OBS-V2-050-DASHBOARD-PRIVACY-SUPPRESSED", `${path} uses privacy-suppressed sunset gates instead of raw unsupported route counters.`, `${path} must not expose api_version_unsupported_route_requests_total directly; use api_version_sunset_gate_pass.`, [path]));
  checks.push(check(!UNSAFE_LABEL_PATTERN.test(expressions), "OBS-V2-050-NO-PII-LABELS", `${path} avoids unsafe labels.`, `${path} must not contain unsafe metric labels or dashboard variables.`, [path]));
  return checks;
}

async function checkV2050Alerts(root) {
  const path = "infra/observability/alerts/api-versioning-alerts.yml";
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-050-ALERTS", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const checks = [
    check(!PII_PATTERN.test(text), "OBS-V2-050-ALERTS-NO-PII", "Alert export avoids raw PII and secrets.", `${path} must avoid raw PII and secrets.`, [path]),
  ];
  for (const alert of V2_050_ALERTS) {
    const section = alertSection(text, alert.name);
    checks.push(check(section.length > 0, "OBS-V2-050-ALERT", `${alert.name} exists.`, `${path} must define ${alert.name}.`, [path]));
    checks.push(check(section.includes(`severity: ${alert.severity}`), "OBS-V2-050-ALERT-SEVERITY", `${alert.name} has ${alert.severity} severity.`, `${alert.name} must have severity ${alert.severity}.`, [path]));
    checks.push(check(section.includes("spec: V2-050"), "OBS-V2-050-ALERT-SPEC", `${alert.name} is tagged with V2-050.`, `${alert.name} must include spec: V2-050.`, [path]));
    checks.push(check(section.includes("api-versioning-dashboard.grafana.json") || text.includes("api-versioning-dashboard.grafana.json"), "OBS-V2-050-ALERT-DASHBOARD", `${alert.name} links the API versioning dashboard.`, `${alert.name} must link the API versioning dashboard.`, [path, V2_050_DASHBOARD.path]));
    for (const expected of alert.contains) {
      checks.push(check(section.includes(expected), "OBS-V2-050-ALERT-THRESHOLD", `${alert.name} includes ${expected}.`, `${alert.name} must include ${expected}.`, [path]));
    }
  }
  return checks;
}

async function checkV2050Fixtures(root) {
  const checks = [];
  const sunsetPath = "docs/release/production-readiness/v2-050/evidence/sunset-gate.fixture.json";
  const sunset = await readJsonIfExists(root, sunsetPath);
  checks.push(check(Boolean(sunset), "OBS-V2-050-SUNSET-FIXTURE", `${sunsetPath} exists and parses.`, `${sunsetPath} must be valid JSON.`, [sunsetPath]));
  if (sunset) {
    checks.push(check(sunset.schema_version === "v2-050.sunset-gate-evidence.v1", "OBS-V2-050-SUNSET-SCHEMA", "Sunset fixture schema is correct.", `${sunsetPath} must use v2-050.sunset-gate-evidence.v1.`, [sunsetPath]));
    checks.push(check(sunset.pass === true && sunset.consecutive_complete_utc_days >= 14 && sunset.privacy_threshold_met === true && sunset.rounded_counts_only === true, "OBS-V2-050-SUNSET-GATE", "Sunset fixture proves 14-day privacy-safe gate pass.", `${sunsetPath} must prove 14 complete UTC days, privacy threshold, and rounded counts.`, [sunsetPath]));
    checks.push(check(!PII_PATTERN.test(JSON.stringify(sunset)), "OBS-V2-050-SUNSET-NO-PII", `${sunsetPath} avoids PII.`, `${sunsetPath} must not contain PII or secrets.`, [sunsetPath]));
  }

  const smokePath = "docs/release/production-readiness/v2-050/evidence/observability-smoke.fixture.json";
  const smoke = await readJsonIfExists(root, smokePath);
  checks.push(check(Boolean(smoke), "OBS-V2-050-SMOKE-FIXTURE", `${smokePath} exists and parses.`, `${smokePath} must be valid JSON.`, [smokePath]));
  if (smoke) {
    const smokeNames = new Set((smoke.smoke_checks ?? []).map((item) => item.name));
    for (const name of ["dashboard_proof", "alert_drill", "sunset_gate_fixture", "version_policy_latency_slo", "route_inventory_latency_slo"]) {
      checks.push(check(smokeNames.has(name), "OBS-V2-050-SMOKE-CHECK", `${name} smoke proof exists.`, `${smokePath} must include ${name}.`, [smokePath]));
    }
    checks.push(check(v2050LatencyProofWithin(smoke, "version_policy_latency_slo", 500), "OBS-V2-050-VERSION-POLICY-LATENCY-SLO", "Version-policy p95 latency evidence is within 500 ms.", `${smokePath} must include version_policy_latency_slo with p95_ms <= 500.`, [smokePath]));
    checks.push(check(v2050LatencyProofWithin(smoke, "route_inventory_latency_slo", 300), "OBS-V2-050-ROUTE-INVENTORY-LATENCY-SLO", "Route inventory p95 latency evidence is within 300 ms.", `${smokePath} must include route_inventory_latency_slo with p95_ms <= 300.`, [smokePath]));
    checks.push(check(v2050StagingSmokeExportValid(smoke), "OBS-V2-050-SMOKE-STAGING-EXPORT", `${smokePath} contains staging export provenance.`, `${smokePath} must include staging export provenance and query result evidence.`, [smokePath]));
    for (const proof of smoke.smoke_checks ?? []) {
      checks.push(check(v2050SmokeProofTrusted(proof), "OBS-V2-050-SMOKE-PROOF", `${proof.name} includes trusted query or drill evidence.`, `${proof.name} must include trusted query or drill evidence.`, [smokePath]));
    }
    checks.push(check(!PII_PATTERN.test(JSON.stringify(smoke)), "OBS-V2-050-SMOKE-NO-PII", `${smokePath} avoids PII.`, `${smokePath} must not contain PII or secrets.`, [smokePath]));
  }

  const rollbackPath = "docs/release/production-readiness/v2-050/evidence/rollback-drill.fixture.json";
  const rollback = await readJsonIfExists(root, rollbackPath);
  checks.push(check(Boolean(rollback), "OBS-V2-050-ROLLBACK-FIXTURE", `${rollbackPath} exists and parses.`, `${rollbackPath} must be valid JSON.`, [rollbackPath]));
  if (rollback) {
    checks.push(check(v2050RollbackExportValid(rollback), "OBS-V2-050-ROLLBACK-EXPORT", `${rollbackPath} contains staging drill provenance.`, `${rollbackPath} must include staging rollback drill execution provenance.`, [rollbackPath]));
    const controls = new Map((rollback.controls ?? []).map((item) => [item.control, item]));
    for (const control of V2_050_ROLLBACK_CONTROLS) {
      checks.push(check(v2050RollbackControlTrusted(controls.get(control), rollback), "OBS-V2-050-ROLLBACK-CONTROL", `${control} rollback proof exists.`, `${rollbackPath} must include ${control} with execution evidence.`, [rollbackPath]));
    }
    const preserved = new Set(rollback.preserved_evidence_tables ?? []);
    for (const table of ["api_route_version", "api_audit_log", "api_compatibility_observation", "eas_rollout_decision"]) {
      checks.push(check(preserved.has(table), "OBS-V2-050-ROLLBACK-EVIDENCE", `${table} preservation is recorded.`, `${rollbackPath} must preserve ${table}.`, [rollbackPath]));
    }
    checks.push(check(!PII_PATTERN.test(JSON.stringify(rollback)), "OBS-V2-050-ROLLBACK-NO-PII", `${rollbackPath} avoids PII.`, `${rollbackPath} must not contain PII or secrets.`, [rollbackPath]));
  }
  return checks;
}

function v2050StagingSmokeExportValid(smoke) {
  return smoke?.schema_version === "v2-050.observability-smoke.v1"
    && smoke.spec_id === "V2-050"
    && smoke.environment === "staging"
    && smoke.window === "v2-050-staging-candidate-001"
    && smoke.privacy_classification === "internal_operational"
    && smoke.evidence_source === "staging_observability_export"
    && isNonEmptyString(smoke.export_id)
    && isValidISODate(smoke.captured_at)
    && (smoke.smoke_checks ?? []).some(v2050SmokeProofTrusted);
}

function v2050SmokeProofTrusted(proof) {
  if (!proof || proof.status !== "pass" || !isNonEmptyString(proof.source)) {
    return false;
  }
  if (proof.name === "rollback_drill") {
    return isNonEmptyString(proof.drill_execution_id) && isValidISODate(proof.executed_at);
  }
  return Array.isArray(proof.query_results)
    && proof.query_results.some((result) => isNonEmptyString(result.query_id) && Number(result.data_points) > 0);
}

function v2050LatencyProofWithin(smoke, name, maxP95Ms) {
  const proof = (smoke?.smoke_checks ?? []).find((item) => item.name === name);
  return Boolean(proof)
    && v2050SmokeProofTrusted(proof)
    && (proof.query_results ?? []).some((result) => Number(result.p95_ms) > 0 && Number(result.p95_ms) <= maxP95Ms);
}

function v2026StepUpChallengeLatencyWithin(evidence, maxP95Ms) {
  return evidence?.schema_version === "v2-026.step-up-challenge-latency.v1"
    && evidence.spec_id === "V2-026"
    && ["staging", "production"].includes(evidence.environment)
    && evidence.metric_name === "auth.step_up.challenge_create.latency_ms"
    && evidence.excludes_proof_provider_latency === true
    && Number(evidence.sample_count) >= 100
    && Number(evidence.p95_ms) > 0
    && Number(evidence.p95_ms) <= maxP95Ms
    && Array.isArray(evidence.query_results)
    && evidence.query_results.some((result) => isNonEmptyString(result.query_id) && Number(result.p95_ms) > 0 && Number(result.p95_ms) <= maxP95Ms);
}

async function checkV2026Plan22Dashboard(root) {
  const path = V2_026_PLAN22_DASHBOARD.path;
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-026-PLAN22-DASHBOARD", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const parsed = parseJson(text);
  const checks = [
    check(Boolean(parsed), "OBS-V2-026-PLAN22-DASHBOARD", `${path} is valid Grafana JSON.`, `${path} must be valid Grafana JSON.`, [path]),
    check(!PII_PATTERN.test(text), "OBS-V2-026-PLAN22-DASHBOARD-NO-PII", `${path} avoids raw PII and secrets.`, `${path} must avoid raw PII, raw IDs, tokens, and secrets.`, [path]),
  ];
  if (!parsed) return checks;

  checks.push(check(parsed.title === V2_026_PLAN22_DASHBOARD.title, "OBS-V2-026-PLAN22-DASHBOARD-TITLE", "Auth step-up dashboard title is present.", `${path} must use title ${V2_026_PLAN22_DASHBOARD.title}.`, [path]));
  const panelTitles = new Set((parsed.panels ?? []).map((panel) => panel.title));
  for (const panel of V2_026_PLAN22_DASHBOARD.panels) {
    checks.push(check(panelTitles.has(panel), "OBS-V2-026-PLAN22-DASHBOARD-PANEL", `Dashboard includes ${panel}.`, `${path} must include panel ${panel}.`, [path]));
  }
  const expressions = dashboardExpressions(parsed);
  for (const metric of V2_026_PLAN22_DASHBOARD.metrics) {
    checks.push(check(expressions.includes(metric), "OBS-V2-026-PLAN22-DASHBOARD-METRIC", `Dashboard references ${metric}.`, `${path} must reference ${metric}.`, [path]));
  }
  checks.push(check(!UNSAFE_LABEL_PATTERN.test(expressions), "OBS-V2-026-PLAN22-DASHBOARD-NO-UNSAFE-LABELS", `${path} avoids unsafe metric labels.`, `${path} must not use unsafe metric labels such as raw IDs, phone, address, token, or payment identifiers.`, [path]));
  return checks;
}

async function checkV2026Plan22RuntimeTelemetry(root) {
  const sourceText = (await Promise.all(V2_026_PLAN22_RUNTIME_FILES.map((path) => readTextIfExists(root, path)))).join("\n");
  const prometheusText = await readTextIfExists(root, "services/core/internal/apiversioning/prometheus.go");
  const checks = [
    check(
      /func\s+RecordAuthMetric/.test(sourceText)
        && /RecordAuthGauge/.test(sourceText)
        && /RecordAuthHistogram/.test(sourceText)
        && /RecordAuthTelemetryEvent/.test(sourceText),
      "OBS-V2-026-PLAN22-RUNTIME-RECORDER",
      "V2-026 auth runtime telemetry recorder and authstepup facade exist.",
      "V2-026 auth telemetry must include counter, gauge, histogram recorders and authstepup facade.",
      V2_026_PLAN22_RUNTIME_FILES,
    ),
    check(
      /AuthOperationalTelemetryExporter/.test(sourceText)
        && /OpenTelemetryAuthOperationalTelemetryExporter/.test(sourceText)
        && /go\.opentelemetry\.io\/otel/.test(sourceText)
        && /exportAuthLog/.test(sourceText)
        && /exportAuthSpan/.test(sourceText)
        && /traceparent/.test(sourceText)
        && /TraceContext\{\}\.Extract/.test(sourceText),
      "OBS-V2-026-PLAN22-RUNTIME-EXPORTER",
      "V2-026 auth logs and spans are exported through an OpenTelemetry-backed operational telemetry sink.",
      "V2-026 auth logs and spans must be exported through an OpenTelemetry-backed operational telemetry sink, not only retained in memory.",
      V2_026_PLAN22_RUNTIME_FILES,
    ),
    check(
      /AuthMetricSamples/.test(prometheusText),
      "OBS-V2-026-PLAN22-PROMETHEUS-EXPORT",
      "Recorded V2-026 auth metrics are exported through PrometheusMetricText.",
      "PrometheusMetricText must export recorded V2-026 auth metric samples.",
      ["services/core/internal/apiversioning/prometheus.go"],
    ),
  ];
  for (const metric of V2_026_PLAN22_DASHBOARD.metrics) {
    if (!metric.startsWith("auth_")) continue;
    checks.push(check(
      sourceText.includes(metric) && /RecordAuthMetric|RecordAuthTelemetryEvent/.test(sourceText),
      "OBS-V2-026-PLAN22-RUNTIME-METRIC",
      `${metric} has runtime telemetry wiring.`,
      `${metric} must have runtime telemetry wiring, not only a descriptor or dashboard reference.`,
      V2_026_PLAN22_RUNTIME_FILES,
    ));
  }
  checks.push(check(
    V2_026_PLAN22_RUNTIME_SPANS.every((span) => sourceText.includes(span)),
    "OBS-V2-026-PLAN22-RUNTIME-SPAN",
    "V2-026 auth runtime spans are wired from auth paths.",
    `V2-026 auth runtime spans must be emitted from auth paths, not only declared as descriptors: ${V2_026_PLAN22_RUNTIME_SPANS.join(", ")}.`,
    V2_026_PLAN22_RUNTIME_FILES,
  ));
  return checks;
}

async function checkV2026Plan22Alerts(root) {
  const path = V2_026_PLAN22_ALERT_PATH;
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-026-PLAN22-ALERT", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const checks = [
    check(!PII_PATTERN.test(text), "OBS-V2-026-PLAN22-ALERTS-NO-PII", "Auth step-up alert rules avoid raw PII and secrets.", `${path} must avoid raw PII, raw IDs, tokens, and secrets.`, [path]),
  ];
  for (const alert of V2_026_PLAN22_ALERTS) {
    const section = alertSection(text, alert.name);
    checks.push(check(section.length > 0, "OBS-V2-026-PLAN22-ALERT", `${alert.name} rule exists.`, `${path} must define ${alert.name}.`, [path]));
    checks.push(check(section.includes(`severity: ${alert.severity}`), "OBS-V2-026-PLAN22-ALERT-SEVERITY", `${alert.name} has ${alert.severity} severity.`, `${alert.name} must have severity ${alert.severity}.`, [path]));
    checks.push(check(section.includes("spec: V2-026"), "OBS-V2-026-PLAN22-ALERT-SPEC", `${alert.name} is tagged with V2-026.`, `${alert.name} must include spec: V2-026.`, [path]));
    checks.push(check(section.includes(V2_026_PLAN22_DASHBOARD.path), "OBS-V2-026-PLAN22-ALERT-DASHBOARD", `${alert.name} links the auth step-up dashboard.`, `${alert.name} must link ${V2_026_PLAN22_DASHBOARD.path}.`, [path, V2_026_PLAN22_DASHBOARD.path]));
    checks.push(check(section.includes(V2_026_PLAN22_RUNBOOK_PATH), "OBS-V2-026-PLAN22-ALERT-RUNBOOK", `${alert.name} links the auth step-up runbook.`, `${alert.name} must link ${V2_026_PLAN22_RUNBOOK_PATH}.`, [path, V2_026_PLAN22_RUNBOOK_PATH]));
    for (const expected of alert.contains) {
      checks.push(check(section.includes(expected), "OBS-V2-026-PLAN22-ALERT-THRESHOLD", `${alert.name} includes ${expected}.`, `${alert.name} must include ${expected}.`, [path]));
    }
    if (alert.name === "AuthSupportRecoveryWithoutTwoPersonP0") {
      checks.push(check(
        section.includes("auth_support_recovery_two_person_violation_total") && !section.includes("reason_code!="),
        "OBS-V2-026-PLAN22-SUPPORT-RECOVERY-ALERT",
        "Support recovery two-person P0 alert keys off an explicit invariant-violation metric.",
        "Support recovery two-person P0 alert must not page on ordinary executions; use an explicit invariant-violation metric.",
        [path],
      ));
    }
    if (alert.name === "AuthUnregisteredRouteConsumeSuccessP0") {
      checks.push(check(
        section.includes("auth_step_up_unregistered_route_consume_success_total")
          && !section.includes("auth_step_up_denied_total{reason_code=\"registry_missing\"")
          && !(section.includes("api_version_registry_mismatch_total") && section.includes("auth_step_up_token_consume_total")),
        "OBS-V2-026-PLAN22-ALERT",
        "Unregistered route P0 alert uses a direct consume-success invariant metric.",
        "AuthUnregisteredRouteConsumeSuccessP0 must alert on auth_step_up_unregistered_route_consume_success_total, not denial telemetry or unrelated registry-mismatch correlation.",
        [path],
      ));
    }
  }
  return checks;
}

async function checkV2026Plan22Runbook(root) {
  const path = V2_026_PLAN22_RUNBOOK_PATH;
  const fullPath = join(root, path);
  if (!(await pathExists(fullPath))) {
    return [check(false, "OBS-V2-026-PLAN22-RUNBOOK-SECTION", `${path} exists.`, `${path} is missing.`, [path])];
  }
  const text = await readFile(fullPath, "utf8");
  const checks = [
    check(!PII_PATTERN.test(text), "OBS-V2-026-PLAN22-RUNBOOK-NO-PII", "Auth step-up runbook avoids raw PII and secrets.", `${path} must avoid raw PII, raw IDs, tokens, and secrets.`, [path]),
  ];
  for (const heading of V2_026_PLAN22_RUNBOOK_SECTIONS) {
    const section = sectionFor(text, heading);
    checks.push(check(section.length > 0, "OBS-V2-026-PLAN22-RUNBOOK-SECTION", `${heading} runbook section exists.`, `${path} must include ${heading}.`, [path]));
    for (const field of V2_026_PLAN22_RUNBOOK_FIELDS) {
      checks.push(check(section.includes(field), "OBS-V2-026-PLAN22-RUNBOOK-FIELD", `${heading} includes ${field}.`, `${heading} must include ${field}.`, [path]));
    }
  }
  return checks;
}

async function checkV2026Plan22RolloutFlags(root) {
  const path = V2_026_PLAN22_ROLLOUT_FLAGS_PATH;
  const fixture = await readJsonIfExists(root, path);
  const registryPath = "specs/_feature_flag_registry.md";
  const registry = await readTextIfExists(root, registryPath);
  const checks = [
    check(Boolean(fixture), "OBS-V2-026-PLAN22-ROLLOUT-FIXTURE", `${path} exists and parses.`, `${path} must be valid JSON.`, [path]),
  ];
  if (!fixture) return checks;
  checks.push(check(
    fixture.schema_version === "v2-026.rollout-flags.v1" && fixture.spec_id === "V2-026" && fixture.environment === "staging",
    "OBS-V2-026-PLAN22-ROLLOUT-SCHEMA",
    "V2-026 rollout flag fixture schema and staging provenance are present.",
    `${path} must use v2-026.rollout-flags.v1 for V2-026 staging evidence.`,
    [path],
  ));
  checks.push(check(!PII_PATTERN.test(JSON.stringify(fixture)), "OBS-V2-026-PLAN22-ROLLOUT-NO-PII", `${path} avoids raw PII and secrets.`, `${path} must avoid raw PII, raw IDs, tokens, and secrets.`, [path]));
  const flags = new Map((fixture.flags ?? []).map((item) => [item.flag_key ?? item.key, item]));
  for (const flag of V2_026_PLAN22_ROLLOUT_FLAGS) {
    checks.push(check(await v2026RolloutFlagTrusted(root, flags.get(flag)), "OBS-V2-026-PLAN22-ROLLOUT-FLAG", `${flag} rollout flag evidence is trusted.`, `${path} must include trusted rollout evidence for ${flag}.`, [path]));
    const row = registryRow(registry, flag);
    checks.push(check(
      row.includes("| V2-026 |") && /(?:default off|disabled until owning rollout evidence passes)/i.test(row) && /no bypass/i.test(row),
      "OBS-V2-026-PLAN22-ROLLOUT-REGISTRY",
      `${flag} is registered as default-off/no-bypass V2-026 rollout flag.`,
      `${registryPath} must include exact V2-026 rollout flag ${flag} with default-off/no-bypass semantics.`,
      [registryPath, path],
    ));
  }
  return checks;
}

async function checkV2026Plan22Rollback(root) {
  const path = V2_026_PLAN22_ROLLBACK_PATH;
  const fixture = await readJsonIfExists(root, path);
  const checks = [
    check(Boolean(fixture), "OBS-V2-026-PLAN22-ROLLBACK-FIXTURE", `${path} exists and parses.`, `${path} must be valid JSON.`, [path]),
  ];
  if (!fixture) return checks;
  checks.push(check(v2026RollbackExportValid(fixture), "OBS-V2-026-PLAN22-ROLLBACK-PROVENANCE", "V2-026 rollback drill provenance is present.", `${path} must include staging rollback drill provenance.`, [path]));
  checks.push(check(!PII_PATTERN.test(JSON.stringify(fixture)), "OBS-V2-026-PLAN22-ROLLBACK-NO-PII", `${path} avoids raw PII and secrets.`, `${path} must avoid raw PII, raw IDs, tokens, and secrets.`, [path]));
  for (const action of V2_026_PLAN22_ROLLBACK_ACTIONS) {
    checks.push(check(await v2026RollbackActionTrusted(root, fixture, action), "OBS-V2-026-PLAN22-ROLLBACK-ACTION", `${action} disabled-action rollback proof is trusted.`, `${path} must include trusted disabled-action rollback proof for ${action}.`, [path]));
  }
  return checks;
}

async function v2026RolloutFlagTrusted(root, flag) {
  const gates = new Set((flag?.promotion_gates ?? []).filter(isNonEmptyString));
  const requiredGates = V2_026_PLAN22_ROLLOUT_PROMOTION_GATES.get(flag?.flag_key ?? flag?.key) ?? [];
  return Boolean(flag)
    && flag.production_default === "off"
    && flag.flag_value === "off"
    && isNonEmptyString(flag.owner_approver)
    && isNonEmptyString(flag.approving_actor)
    && isNonEmptyString(flag.approval_gate)
    && isValidISODate(flag.approved_at)
    && flag.environment === "staging"
    && isNonEmptyString(flag.rollback_command)
    && isNonEmptyString(flag.rollback_behavior)
    && flag.rollback_behavior.toLowerCase().includes("no bypass")
    && flag.bypasses_step_up === false
    && flag.dashboard_checked === true
    && flag.drill_result === "passed"
    && Array.isArray(flag.evidence_artifact_ids)
    && flag.evidence_artifact_ids.length > 0
    && await v2026RolloutArtifactsTrusted(root, flag.evidence_artifact_ids)
    && requiredGates.length > 0
    && requiredGates.every((gate) => gates.has(gate));
}

async function v2026RolloutArtifactsTrusted(root, artifacts) {
  if (!Array.isArray(artifacts) || artifacts.length === 0) {
    return false;
  }
  const seen = new Set();
  const trustedKinds = new Set();
  for (const artifactPath of artifacts) {
    if (!v2026SafeEvidenceArtifactPath(artifactPath) || seen.has(artifactPath)) {
      return false;
    }
    seen.add(artifactPath);
    const parsed = await readJsonIfExists(root, artifactPath);
    const kind = v2026RolloutArtifactKind(artifactPath, parsed);
    if (!kind) {
      return false;
    }
    trustedKinds.add(kind);
  }
  return V2_026_PLAN22_ROLLOUT_REQUIRED_ARTIFACTS.every((artifactPath) => seen.has(artifactPath))
    && trustedKinds.has("provider_outage_smoke")
    && trustedKinds.has("rollback_smoke")
    && trustedKinds.has("dashboard");
}

function v2026RolloutArtifactKind(artifactPath, artifact) {
  if (artifactPath === V2_026_PLAN22_PROVIDER_OUTAGE_SMOKE_PATH && v2026ProviderOutageSmokeTrusted(artifact, artifactPath)) {
    return "provider_outage_smoke";
  }
  if (artifactPath === V2_026_PLAN22_ROLLBACK_SMOKE_PATH && v2026RollbackSmokeTrusted(artifact, artifactPath)) {
    return "rollback_smoke";
  }
  if (artifactPath === V2_026_PLAN22_DASHBOARD.path && v2026DashboardArtifactTrusted(artifact)) {
    return "dashboard";
  }
  return "";
}

function v2026ProviderOutageSmokeTrusted(smoke, artifactPath) {
  if (!v2026SmokeArtifactTrusted(smoke, artifactPath, "auth-provider-outage")) {
    return false;
  }
  const scenarios = smoke.scenarios ?? [];
  return V2_026_PLAN22_PROVIDER_OUTAGE_COMPONENTS.every((component) => {
    const scenario = scenarios.find((item) => item.component === component);
    const expectedQuery = V2_026_PLAN22_PROVIDER_OUTAGE_QUERIES.get(component);
    return scenario?.status === "pass"
      && scenario.fail_closed === true
      && scenario.no_downstream_mutation === true
      && scenario.audit_written === true
      && scenario.metric_written === true
      && isNonEmptyString(scenario.problem_code)
      && scenario.dashboard_checked === true
      && scenario.alert_rule_evaluated === true
      && Array.isArray(scenario.artifacts)
      && scenario.artifacts.length > 0
      && scenario.artifacts.every(v2026SafeEvidenceArtifactPath)
      && trustedStagingQueryResults(scenario.query_results)
      && queryResultsUseExpectedMetric(scenario.query_results, expectedQuery);
  });
}

function v2026RollbackSmokeTrusted(smoke, artifactPath) {
  if (!v2026SmokeArtifactTrusted(smoke, artifactPath, "auth-rollback")) {
    return false;
  }
  const rows = smoke.disabled_action_behavior ?? [];
  return V2_026_PLAN22_ROLLBACK_ACTIONS.every((action) => {
    const row = rows.find((item) => item.action === action);
    return row?.status === "pass"
      && ["auth.step_up_required", "auth.step_up_action_disabled", "auth.step_up_unavailable"].includes(row.problem_code)
      && row.no_downstream_mutation === true
      && row.audit_written === true
      && row.metric_written === true
      && row.dashboard_checked === true
      && row.alert_rule_evaluated === true
      && Number(row.support_dashboard_visible_within_minutes) >= 0
      && Number(row.support_dashboard_visible_within_minutes) <= 5
      && row.reenable_requires_same_approval_gate === true
      && Array.isArray(row.artifacts)
      && row.artifacts.length > 0
      && row.artifacts.every(v2026SafeEvidenceArtifactPath)
      && trustedStagingQueryResults(row.query_results)
      && queryResultsUseExpectedMetric(row.query_results, v2026RollbackMetricQuery(action));
  });
}

function v2026SmokeArtifactTrusted(smoke, artifactPath, mode) {
  return smoke?.schema_version === "production-smoke-result.v1"
    && smoke.spec_id === "V2-026"
    && smoke.window === "v2-026-staging-candidate-001"
    && smoke.environment === "staging"
    && smoke.mode === mode
    && smoke.actor_role === "role:sre_oncall"
    && smoke.result === "passed"
    && smoke.artifact_path === artifactPath
    && isValidISODate(smoke.checked_at)
    && Array.isArray(smoke.checks)
    && smoke.checks.length > 0
    && smoke.checks.every((check) => check.status === "pass")
    && Array.isArray(smoke.artifacts)
    && smoke.artifacts.length > 0
    && smoke.artifacts.every(v2026SafeEvidenceArtifactPath);
}

function v2026DashboardArtifactTrusted(dashboard) {
  const titles = new Set((dashboard?.panels ?? []).map((panel) => panel.title).filter(isNonEmptyString));
  const expressions = dashboardExpressions(dashboard ?? {});
  return dashboard?.title === V2_026_PLAN22_DASHBOARD.title
    && V2_026_PLAN22_DASHBOARD.panels.every((panel) => titles.has(panel))
    && V2_026_PLAN22_DASHBOARD.metrics.every((metric) => expressions.includes(metric));
}

function registryRow(registry, key) {
  return registry.split(/\r?\n/).find((line) => line.trim().startsWith(`| ${key} |`)) ?? "";
}

function v2026RollbackExportValid(rollback) {
  return rollback?.schema_version === "v2-026.rollback-drill.v1"
    && rollback.spec_id === "V2-026"
    && rollback.environment === "staging"
    && rollback.window === "v2-026-staging-candidate-001"
    && rollback.privacy_classification === "internal_operational"
    && rollback.evidence_source === "staging_auth_rollback_drill"
    && isNonEmptyString(rollback.drill_execution_id)
    && isValidISODate(rollback.executed_at)
    && rollback.operator_role === "role:sre_oncall";
}

async function v2026RollbackActionTrusted(root, rollback, action) {
  const row = (rollback?.disabled_action_behavior ?? []).find((item) => item.action === action);
  const expectedQuery = v2026RollbackMetricQuery(action);
  return row?.status === "pass"
    && ["auth.step_up_required", "auth.step_up_action_disabled", "auth.step_up_unavailable"].includes(row.problem_code)
    && row.no_downstream_mutation === true
    && row.audit_written === true
    && row.metric_written === true
    && isNonEmptyString(row.staging_export_id)
    && row.dashboard_checked === true
    && row.alert_rule_evaluated === true
    && Array.isArray(row.query_results)
    && trustedStagingQueryResults(row.query_results)
    && queryResultsUseExpectedMetric(row.query_results, expectedQuery)
    && Number.isFinite(Number(row.support_dashboard_visible_within_minutes))
    && Number(row.support_dashboard_visible_within_minutes) >= 0
    && Number(row.support_dashboard_visible_within_minutes) <= 5
    && row.reenable_requires_same_approval_gate === true
    && Array.isArray(row.artifacts)
    && row.artifacts.length > 0
    && await v2026StagingArtifactsTrusted(root, row.artifacts, {
      export_id: row.staging_export_id,
      source: rollback.evidence_source,
      action,
      query_results: row.query_results,
      observed_values: {
        no_downstream_mutation: true,
        audit_written: true,
        metric_written: true,
        dashboard_checked: true,
        alert_rule_evaluated: true,
        reenable_requires_same_approval_gate: true,
        support_dashboard_visible_within_minutes: Number(row.support_dashboard_visible_within_minutes),
      },
    });
}

function v2026RollbackMetricQuery(action) {
  const actionKey = V2_026_PLAN22_ROLLBACK_ACTION_KEYS.get(action);
  if (!actionKey) return "";
  return `sum(rate(auth_step_up_denied_total{action_key="${actionKey}",reason_code="registry_disabled"}[5m]))`;
}

async function v2026StagingArtifactsTrusted(root, artifacts, expected) {
  let matched = false;
  for (const artifact of artifacts ?? []) {
    if (!v2026SafeEvidenceArtifactPath(artifact)) {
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

function v2026SafeEvidenceArtifactPath(artifact) {
  return isNonEmptyString(artifact)
    && !artifact.includes("://")
    && !artifact.startsWith("/")
    && !artifact.startsWith("\\")
    && !/^[A-Za-z]:[\\/]/.test(artifact)
    && !artifact.includes("\\")
    && !artifact.includes("\0")
    && !artifact.split("/").includes("..");
}

function v2026StagingArtifactTrusted(artifact, expected) {
  if (artifact?.schema_version !== "v2-026.staging-export-artifact.v1") return false;
  if (artifact.export_id !== expected.export_id) return false;
  if (artifact.source !== expected.source) return false;
  if (!isNonEmptyString(artifact.source_system_id)) return false;
  if (!isValidISODate(artifact.captured_at)) return false;
  if (!isValidISODate(artifact.query_window?.start) || !isValidISODate(artifact.query_window?.end)) return false;
  if (expected.action && artifact.action !== expected.action) return false;
  if (expected.component && artifact.component !== expected.component) return false;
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
      && isNonEmptyString(match.query)
      && isValidISODate(match.executed_at);
  });
}

function queryResultsUseExpectedMetric(results, expectedQuery) {
  return isNonEmptyString(expectedQuery)
    && Array.isArray(results)
    && results.some((result) => result?.query === expectedQuery);
}

function trustedStagingQueryResults(results) {
  return Array.isArray(results)
    && results.length > 0
    && results.every((result) =>
      isNonEmptyString(result.query_id)
      && Number(result.data_points) > 0
      && isTrustedStagingEvidenceSource(result.source)
      && isNonEmptyString(result.query)
      && isValidISODate(result.executed_at));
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
  if (!isValidISODate(record.observed_at)) return false;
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
  if (!isNonEmptyString(source)) {
    return false;
  }
  return !/(?:fixture|local|repo|placeholder|mock|dry[_-]?run|self[_-]?attested)/i.test(source);
}

function v2050RollbackExportValid(rollback) {
  return rollback?.schema_version === "v2-050.rollback-drill.v1"
    && rollback.spec_id === "V2-050"
    && rollback.environment === "staging"
    && rollback.window === "v2-050-staging-candidate-001"
    && rollback.privacy_classification === "internal_operational"
    && rollback.evidence_source === "staging_rollback_drill_export"
    && isNonEmptyString(rollback.drill_execution_id)
    && isValidISODate(rollback.executed_at)
    && rollback.operator_role === "role:sre_oncall";
}

function v2050RollbackControlTrusted(control, rollback) {
  return control?.status === "pass"
    && isNonEmptyString(control.evidence_id)
    && isNonEmptyString(control.runbook_step_id)
    && control.drill_execution_id === rollback?.drill_execution_id
    && control.operator_role === rollback?.operator_role
    && isValidISODate(control.executed_at)
    && Array.isArray(control.artifacts)
    && control.artifacts.length > 0;
}

async function checkV2050GoFiles(root) {
  const checks = [];
  for (const path of V2_050_GO_FILES) {
    checks.push(check(await pathExists(join(root, path)), "OBS-V2-050-GO-DESCRIPTOR", `${path} exists.`, `${path} is missing.`, [path]));
  }
  return checks;
}

function dashboardExpressions(dashboard) {
  return dashboardTargetExpressions(dashboard).join("\n");
}

function dashboardTargetExpressions(dashboard) {
  return (dashboard.panels ?? [])
    .flatMap((panel) => panel.targets ?? [])
    .map((target) => target.expr ?? "");
}

async function readJsonIfExists(root, path) {
  try {
    return JSON.parse(await readFile(join(root, path), "utf8"));
  } catch {
    return undefined;
  }
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch {
    return "";
  }
}

async function listFiles(root, path) {
  const fullPath = join(root, path);
  let entries;
  try {
    entries = await readdir(fullPath, { withFileTypes: true });
  } catch {
    return [];
  }
  const files = [];
  for (const entry of entries) {
    const child = `${path}/${entry.name}`;
    if (entry.isDirectory()) {
      files.push(...await listFiles(root, child));
    } else if (entry.isFile()) {
      files.push(child);
    }
  }
  return files;
}

function parseJson(text) {
  try {
    return JSON.parse(text);
  } catch {
    return undefined;
  }
}

function sectionFor(text, heading) {
  const start = text.indexOf(`### ${heading}`);
  if (start === -1) return "";
  const next = text.indexOf("\n### ", start + 1);
  return next === -1 ? text.slice(start) : text.slice(start, next);
}

function alertSection(text, alertName) {
  const start = text.indexOf(`alert: ${alertName}`);
  if (start === -1) return "";
  const next = text.indexOf("\n      - alert:", start + 1);
  return next === -1 ? text.slice(start) : text.slice(start, next);
}

function isNonEmptyString(value) {
  return typeof value === "string" && value.trim() !== "";
}

function isValidISODate(value) {
  return isNonEmptyString(value) && !Number.isNaN(Date.parse(value));
}

function check(condition, code, passMessage, failMessage, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failMessage,
    owner: "Platform/SRE",
    action: condition ? "No action required." : failMessage,
    paths,
  };
}

function reportOnlyCheck(condition, code, passMessage, failMessage, paths) {
  const result = check(condition, code, passMessage, failMessage, paths);
  if (!condition) {
    result.report_only = true;
    result.action = `${failMessage} This is owned by V2-026 plan 22 and must be completed before production readiness.`;
  }
  return result;
}

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

function valueAfter(name) {
  const index = process.argv.indexOf(name);
  return index === -1 ? undefined : process.argv[index + 1];
}

async function writeOutputIfRequested(output, spec) {
  const outPath = valueAfter("--out")
    ?? (spec.toUpperCase() === "V2-033"
      ? "docs/release/production-readiness/v2-033/evidence/observability-gate.json"
      : undefined);
  if (!outPath) {
    return;
  }
  const fullPath = join(process.cwd(), outPath);
  await mkdir(dirname(fullPath), { recursive: true });
  await writeFile(fullPath, `${JSON.stringify(output, null, 2)}\n`);
}

async function addSpecEvidenceMetadata(output, spec) {
  const normalizedSpec = spec.toUpperCase();
  if (normalizedSpec === "V2-033") {
    return bindGateOutputToGitCommit({
      ...output,
      spec_id: normalizedSpec,
    }, process.cwd());
  }
  if (normalizedSpec !== "V2-004") {
    return output;
  }
  const reviewedCheckout = await currentV2004ReviewedCheckout(process.cwd());
  return {
    ...output,
    spec_id: "V2-004",
    commit_sha: reviewedCheckout.commit_sha ?? output.commit_sha,
    reviewed_checkout: reviewedCheckout,
  };
}

async function main() {
  const spec = valueAfter("--spec") ?? "V2-001";
  const checks = await collectObservabilityChecks(process.cwd(), spec);
  const normalizedSpec = spec.toUpperCase();
  const artifacts = normalizedSpec === "V2-024"
    ? [{ path: V2_024_OBSERVABILITY_FIXTURE_PATH, privacy_classification: "internal_operational" }]
    : ["V2-004", "V2-026", "V2-029", "V2-033", "V2-050"].includes(normalizedSpec)
      ? [{ path: "infra/observability", privacy_classification: "internal_operational" }]
      : [];
  const output = await addSpecEvidenceMetadata(formatGateOutput("repo:observability", checks, {
    owner: "Platform/SRE",
    artifacts,
  }), spec);
  await writeOutputIfRequested(output, spec);
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch(async (error) => {
    const spec = valueAfter("--spec") ?? "V2-001";
    const output = await addSpecEvidenceMetadata(formatGateOutput("repo:observability", [
      {
        code: "OBS-V2-004-GATE-ERROR",
        status: "fail",
        message: error.message,
        owner: "Platform/SRE",
        action: "Fix observability gate execution.",
        paths: ["scripts/repo/observability-gate.ts"],
      },
    ], { owner: "Platform/SRE" }), spec);
    await writeOutputIfRequested(output);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
