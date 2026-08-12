import { readFile, readdir } from "node:fs/promises";
import { createHash, createHmac, pbkdf2Sync, randomBytes } from "node:crypto";
import net from "node:net";
import { join } from "node:path";
import process from "node:process";
import tls from "node:tls";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";
import { parseSqlContractDocument } from "../../tools/gate-runner/src/sql-contract/document.mjs";
import { verifySqlContractManifest } from "../../tools/gate-runner/src/sql-contract/contracts.mjs";
import { verifyV2029SQLCArchitecture } from "./verify-v2-029-sqlc.mjs";

const migrationDir = "services/core/migrations";
const tenantTables = ["idempotency_record", "api_audit_log"];
const controlledTables = ["api_webhook_receipt", "api_rate_limit_policy"];
const v2004RateLimitPolicyKeys = [
  "openapi.contract.read.v1",
  "public.read.default.v1",
  "customer.read.default.v1",
  "customer.mutation.default.v1",
  "operator.read.default.v1",
  "operator.mutation.default.v1",
  "admin.read.default.v1",
  "admin.high_risk.default.v1",
  "provider.webhook.default.v1",
  "system.worker.default.v1",
];
const tenantTableDirectQueryRoots = ["services/core/internal", "services/core/cmd"];
const approvedTenantTableDirectQueryFiles = new Set([
  "services/core/cmd/core/main.go",
  "services/core/internal/apiversioning/admin_handlers.go",
  "services/core/internal/apiversioning/eas_rollout.go",
  "services/core/internal/audit/postgres_writer.go",
  "services/core/internal/authstepup/adapter_context_store.go",
  "services/core/internal/authstepup/challenge_store.go",
  "services/core/internal/db/queries.go",
  "services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go",
  "services/core/internal/idempotency/postgres_store.go",
  "services/core/internal/jobs/audit_write_health.go",
  "services/core/internal/uploadrollback/production.go",
  "services/core/internal/webhooks/receipt_store_postgres.go",
  "services/core/internal/webhooks/security_auditor_postgres.go",
]);
const v2004AuditRepairMigrationPath = `${migrationDir}/202607021001_v2_004_audit_rls_invariant_repair.sql`;
const v2004WebhookReceiptRepairMigrationPath = `${migrationDir}/202607021002_v2_004_webhook_receipt_invariant_repair.sql`;
const v2004IdempotencyKeyRepairMigrationPath = `${migrationDir}/202607021003_v2_004_idempotency_key_shape_repair.sql`;
const v2004PlatformAuditRepairMigrationPath = `${migrationDir}/202607021006_v2_004_platform_audit_denial_repair.sql`;
const v2026AuthTables = [
  "auth_actor_identity",
  "auth_actor_capability",
  "auth_device_binding",
  "auth_step_up_resource_authority",
  "auth_step_up_challenge",
  "auth_two_person_approval",
  "auth_two_person_approval_proof_use",
  "auth_support_recovery_case",
];
const v2026PhoneTables = [
  "auth_proof_send_decision",
  "auth_phone_risk",
  "auth_phone_blocklist",
];
const v2026StepUpActions = [
  {
    actionKey: "account_delete",
    ownerSpecID: "V2-027",
    capability: "customer.account.delete",
    actors: ["customer"],
    proofPolicy: "customer_otp_device",
    ttlSeconds: 180,
    targetBinding: "actor",
    twoPersonPolicy: "not_required",
    routePattern: "DELETE /v1/users/me",
  },
  {
    actionKey: "payment_method_remove",
    ownerSpecID: "V2-012",
    capability: "customer.payment_method.delete",
    actors: ["customer"],
    proofPolicy: "customer_otp_device",
    ttlSeconds: 180,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "DELETE /v1/users/me/payment-methods/{token_id}",
  },
  {
    actionKey: "address_delete",
    ownerSpecID: "V2-010",
    capability: "customer.address.delete",
    actors: ["customer"],
    proofPolicy: "customer_otp_device",
    ttlSeconds: 180,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "DELETE /v1/users/me/addresses/{address_id}",
  },
  {
    actionKey: "phone_number_change_commit",
    ownerSpecID: "V2-055",
    capability: "customer.phone.change",
    actors: ["customer"],
    proofPolicy: "customer_old_and_new_phone_device",
    ttlSeconds: 120,
    targetBinding: "actor",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/users/me/phone-change/{request_id}/commit",
  },
  {
    actionKey: "support_recovery_risk_unlock",
    ownerSpecID: "V2-026/V2-055",
    capability: "support.auth_recovery.risk_unlock",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "required",
    routePattern: "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock",
  },
  {
    actionKey: "payout_config_change",
    ownerSpecID: "V2-030",
    capability: "tenant.payout_config.write",
    actors: ["tenant_member", "platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "tenant",
    twoPersonPolicy: "conditional_by_payload",
    routePattern: "PUT /v1/tenants/{tenant_id}/payout-config",
  },
  {
    actionKey: "platform_config_pricing_write",
    ownerSpecID: "V2-030/V2-039",
    capability: "platform.config.pricing.write",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "required",
    routePattern: "PUT /v1/platform/config/pricing/{key}",
  },
  {
    actionKey: "team_member_suspend",
    ownerSpecID: "V2-030",
    capability: "platform.team.suspend",
    actors: ["platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 180,
    targetBinding: "resource",
    twoPersonPolicy: "conditional_by_payload",
    routePattern: "POST /v1/platform/team/{member_id}/suspend",
  },
  {
    actionKey: "two_person_approve",
    ownerSpecID: "V2-030",
    capability: "governance.approval.approve",
    actors: ["tenant_member", "platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/platform/admin-requests/{request_id}/approve",
  },
  {
    actionKey: "risk_list_write",
    ownerSpecID: "V2-043",
    capability: "risk.list.write",
    actors: ["platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "conditional_by_payload",
    routePattern: "POST /v1/admin/risk/lists/{list_id}/entries",
  },
  {
    actionKey: "legal_hold_write",
    ownerSpecID: "V2-052",
    capability: "legal_hold.write",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "required",
    routePattern: "POST /v1/admin/legal-holds",
  },
  {
    actionKey: "compliance_query_run",
    ownerSpecID: "V2-052",
    capability: "compliance.query.run",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "required",
    routePattern: "POST /v1/admin/compliance/queries",
  },
  {
    actionKey: "customer_data_export_download",
    ownerSpecID: "V2-053",
    capability: "customer.data_export.download",
    actors: ["customer"],
    proofPolicy: "customer_otp_device",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/users/me/data-exports/{export_id}/download-session",
  },
  {
    actionKey: "session_logout_all",
    ownerSpecID: "V2-026",
    capability: "auth.session.logout_all_own",
    actors: ["customer", "tenant_member", "platform_member"],
    proofPolicy: "customer_or_staff_strong",
    ttlSeconds: 120,
    targetBinding: "actor",
    twoPersonPolicy: "not_required",
    routePatterns: [
      "POST /v1/auth/logout-all",
      "DELETE /v1/auth/sessions/{session_id}",
    ],
  },
  {
    actionKey: "session_read_any",
    ownerSpecID: "V2-026",
    capability: "auth.session.read_any",
    actors: ["platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "not_required",
    routePattern: "GET /v1/auth/sessions",
  },
  {
    actionKey: "session_revoke_any",
    ownerSpecID: "V2-026",
    capability: "auth.session.revoke_any",
    actors: ["platform_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "not_required",
    routePatterns: [
      "DELETE /v1/auth/sessions/{session_id}",
      "POST /v1/auth/logout-all",
    ],
  },
  {
    actionKey: "customer_data_export_on_behalf",
    ownerSpecID: "V2-053",
    capability: "dpo.customer_export.on_behalf",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "case",
    twoPersonPolicy: "required",
    routePattern: "POST /v1/admin/customer-data-exports/{request_id}/approve",
  },
  {
    actionKey: "tenant_data_export_download",
    ownerSpecID: "V2-061",
    capability: "tenant.data_export.download",
    actors: ["tenant_member", "platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "required",
    routePattern:
      "POST /v1/operator/tenant-exports/{export_id}/download-session",
  },
  {
    actionKey: "csam_evidence_view",
    ownerSpecID: "V2-022",
    capability: "trust_safety.evidence.view",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 60,
    targetBinding: "case",
    twoPersonPolicy: "required",
    routePattern: "POST /v1/admin/trust-safety/evidence/{case_id}/view-session",
  },
  {
    actionKey: "gstn_credential_update",
    ownerSpecID: "V2-040",
    capability: "tenant.gstn_credentials.write",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "tenant",
    twoPersonPolicy: "conditional_by_payload",
    routePattern: "PUT /v1/operator/gstn-credentials",
  },
  {
    actionKey: "network_policy_change",
    ownerSpecID: "V2-030",
    capability: "platform.network_policy.write",
    actors: ["platform_member"],
    proofPolicy: "staff_strong_plus_two_person",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "required",
    routePattern: "PUT /v1/admin/network-policy/{policy_id}",
  },
];
const v2026ImportControlRoomStepUpActions = [
  {
    actionKey: "catalog_import_apply",
    ownerSpecID: "V2-025",
    capability: "catalog.import.apply",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/catalog-import/runs/{import_run_id}/apply",
  },
  {
    actionKey: "catalog_import_approve",
    ownerSpecID: "V2-025",
    capability: "catalog.import.approve",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/catalog-import/runs/{import_run_id}/approve",
  },
  {
    actionKey: "catalog_import_repair",
    ownerSpecID: "V2-025",
    capability: "catalog.import.repair",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/catalog-import/runs/{import_run_id}/repair",
  },
  {
    actionKey: "commercial_configuration_activate",
    ownerSpecID: "V2-039",
    capability: "commercial.configuration.activate",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/operator/commercial-configuration/activations",
  },
  {
    actionKey: "mapping_profile_activate",
    ownerSpecID: "V2-035",
    capability: "mapping.profile.activate",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/mapping/profiles/{mapping_profile_id}/activate",
  },
  {
    actionKey: "mapping_profile_revoke",
    ownerSpecID: "V2-035",
    capability: "mapping.profile.revoke",
    actors: ["tenant_member"],
    proofPolicy: "staff_totp_or_webauthn",
    ttlSeconds: 120,
    targetBinding: "resource",
    twoPersonPolicy: "not_required",
    routePattern: "POST /v1/mapping/profiles/{mapping_profile_id}/revoke",
  },
];
const v2026BlockedStepUpActionKeys = [
  "account_merge",
  "dpdp_erasure_request",
  "dpdp_export_request",
  "dpdp_export_download",
  "dpdp_dpo_approve",
  "dpdp_job_replay",
];
const v2026AuthSecurityEventNames = [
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
const v2026RateLimitConfigPath =
  "services/core/config/api_rate_limit_policy.v1.json";
const v2026RateLimitPlanPath =
  "docs/plans/V2-026/V2-026-09-rate-limits-redis-degraded.md";
const v2026RateLimitPolicies = [
  v2026RateLimitPolicy(
    "auth.otp_send.phone_purpose.10m.v1",
    "/v1/auth/otp/send",
    "POST",
    "phone_hmac:purpose",
    3,
    600,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    500,
  ),
  v2026RateLimitPolicy(
    "auth.otp_send.phone_purpose.24h.v1",
    "/v1/auth/otp/send",
    "POST",
    "phone_hmac:purpose",
    10,
    86400,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    86400,
    500,
  ),
  v2026RateLimitPolicy(
    "auth.otp_send.ip_network_purpose.10m.v1",
    "/v1/auth/otp/send",
    "POST",
    "ip_network_hash:purpose",
    20,
    600,
    "redis",
    "fail_closed",
    "auth.rate_limited",
    3600,
    500,
  ),
  v2026RateLimitPolicy(
    "auth.otp_send.device_purpose.10m.v1",
    "/v1/auth/otp/send",
    "POST",
    "device_binding_or_client_fingerprint:purpose",
    5,
    600,
    "redis",
    "fail_closed",
    "auth.rate_limited",
    3600,
    500,
  ),
  v2026RateLimitPolicy(
    "auth.proof_resend.decision.30s.v1",
    "/v1/auth/otp/resend",
    "POST",
    "proof_send_decision_id",
    1,
    30,
    "redis_send_decision_row",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    0,
  ),
  v2026RateLimitPolicy(
    "auth.proof_verify_handoff.flow_ttl.v1",
    "/v1/auth/otp/verify",
    "POST",
    "kratos_flow_ref_hash",
    5,
    0,
    "kratos_flow_state_zapna_audit_counter",
    "fail_closed",
    "auth.otp_max_attempts",
    3600,
    0,
    "proof_flow_ttl",
  ),
  v2026RateLimitPolicy(
    "auth.proof_verify_handoff.phone_purpose.10m.v1",
    "/v1/auth/otp/verify",
    "POST",
    "phone_hmac:purpose",
    10,
    600,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    0,
  ),
  v2026RateLimitPolicy(
    "auth.identity_adapter_context.session.60s.v1",
    "/v1/auth/session/context",
    "POST",
    "kratos_session_id_hash",
    60,
    60,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    200,
  ),
  v2026RateLimitPolicy(
    "auth.step_up_challenge.actor_action.10m.v1",
    "/v1/auth/step-up/challenges",
    "POST",
    "actor_id:action_key",
    3,
    600,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    100,
  ),
  v2026RateLimitPolicy(
    "auth.step_up_challenge.target_action.30m.v1",
    "/v1/auth/step-up/challenges",
    "POST",
    "target_hash:action_key",
    5,
    1800,
    "redis_postgres_audit_counter",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    100,
  ),
  v2026RateLimitPolicy(
    "auth.step_up_proof_verify.challenge_ttl.v1",
    "/v1/auth/step-up/challenges/{challenge_id}/verify",
    "POST",
    "challenge_id",
    5,
    0,
    "challenge_row",
    "postgres_fallback",
    "auth.step_up_proof_invalid",
    3600,
    0,
    "challenge_ttl",
  ),
  v2026RateLimitPolicy(
    "auth.step_up_token_consume_denial.actor_action_target.5m.v1",
    "/v1/auth/step-up/tokens/consume-denial",
    "POST",
    "actor_id:action_key:target_hash",
    10,
    300,
    "redis",
    "fail_closed",
    "auth.rate_limited",
    3600,
    0,
  ),
  v2026RateLimitPolicy(
    "auth.support_recovery_risk_unlock.case.24h.v1",
    "/v1/admin/auth-support-recovery/{case_id}/risk-unlock",
    "POST",
    "case_id",
    3,
    86400,
    "postgres_case_row",
    "postgres_fallback",
    "auth.rate_limited",
    3600,
    0,
  ),
];
const v2026AuthMigrationPath = `${migrationDir}/202606290053_v2_026_auth_step_up_hardening.sql`;
const v2026AuthSecurityEventMigrationPath = `${migrationDir}/202606290057_v2_026_auth_security_event_audit.sql`;
const v2026AuthSecurityEventRepairMigrationPath = `${migrationDir}/202606290058_v2_026_auth_security_event_safe_payload_repair.sql`;
const v2026RateLimitCounterMigrationPath = `${migrationDir}/202606290059_v2_026_rate_limit_counters.sql`;
const v2026PhoneRiskMigrationPath = `${migrationDir}/202606290054_v2_026_phone_risk_data.sql`;
const v2026PhoneDigestMigrationPath = `${migrationDir}/202606290055_v2_026_phone_digest_constraints.sql`;
const v2026ProductionGuardMigrationPath = `${migrationDir}/202606290056_v2_026_auth_step_up_production_guards.sql`;
const v2026ImportControlRoomPermissionsMigrationPath = `${migrationDir}/202607300026_v2_026_import_control_room_permissions.sql`;
const v2026ImportControlRoomActionEnforcementMigrationPath = `${migrationDir}/202608030026_v2_026_import_control_room_action_enforcement.sql`;
const v2050Phase1ProductNamespacesMigrationPath = `${migrationDir}/202607190050_v2_050_phase1_product_namespaces.sql`;
const v2068StockAccountMigrationPath = `${migrationDir}/202607300068_v2_068_stock_account_rebase.sql`;
const v2068StockAccountMigrationSHA256 =
  "f2a2406b1c0a454df849f13a44157e439483606900dcf41f622592009f69cb7c";
const v2068BoundedPreflightBodySHA256 =
  "3f7da8b8aefd3b8fc613b643052872b1aadb94c289b927b55604e8dd20078caa";
const v2068BoundedScanBodySHA256 =
  "4bf9a0376a11dfabbcca86179dbda34934d343698b46219cbd1d88871c67c73f";
const v2068BoundedPostflightBodySHA256 =
  "dd5a83fcdfac68334cd1e768be14cf277a3e68cd6517d901183ab8848d271ca1";
const v2068FinalInvariantsBodySHA256 =
  "1842ca36cc65c05a607b97048f2970e591dccf6bd26689b083244ffc077a38fd";
const v2068StockAccountTableBodySHA256 =
  "a3667b953c5d97d87dbb91c9dc467967ee7a2c5081cfa5616d0cb0033c7f4179";
const v2068OvercommitmentTableBodySHA256 =
  "0833372b204d6c96829cf46ff45ca99e22c9237f7638853454c65a3032f8a90e";
const v2050Tables = [
  "api_namespace_registry",
  "api_route_version",
  "api_contract_snapshot",
  "mobile_app_release",
  "mobile_compatibility_policy",
  "api_compatibility_observation",
  "eas_rollout_record",
  "eas_rollout_decision",
  "eas_rollout_monitor_evidence",
  "api_version_emergency_exception",
];
const v2050NamespaceSeeds = [
  ["/v1/customer", "V2-050"],
  ["/v1/operator", "V2-050"],
  ["/v1/owner", "V2-050"],
  ["/v1/admin", "V2-050"],
  ["/v1/auth", "V2-026"],
  ["/v1/catalog", "V2-024/V2-025/V2-018"],
  ["/v1/picker", "V2-016"],
  ["/v1/rider", "V2-015/V2-028"],
  ["/v1/mobile/customer", "V2-010"],
  ["/v1/mobile/picker", "V2-016"],
  ["/v1/mobile/rider", "V2-015"],
  ["/v1/web/{surface}", "V2-050"],
  ["/v1/webhooks/{provider}", "V2-050"],
  ["/v1/_meta", "V2-050"],
  ["/v1/openapi.json", "V2-004"],
];
const v2050RuntimeRouteSeeds = [
  ["/v1/_meta/version-policy", "GET"],
  ["/v1/_meta/routes", "GET"],
  ["/v1/_meta/api-namespaces", "GET"],
  ["/v1/_meta/support/blocked-client", "GET"],
];
const forbiddenActiveNamespaceAliases = ["/v1/op", "/v1/platform", "/operator"];
const v2024CatalogMigrationPath = `${migrationDir}/202607090024_v2_024_catalog_core.sql`;
const v2024CatalogTables = [
  "store",
  "outlet",
  "category",
  "product",
  "listing",
  "stock_snapshot",
  "catalog_publish_ledger",
  "catalog_publish_approval_evidence",
];
const v2025CatalogImportMigrationPath =
  `${migrationDir}/202607300025_v2_025_catalog_import_publish.sql`;
const v2025WorkflowFoundationRepairMigrationPath =
  `${migrationDir}/202607310025_v2_025_workflow_foundation_repair.sql`;
const v2025CatalogImportTables = [
  "catalog_import_run",
  "catalog_import_row_decision",
  "catalog_apply_ledger",
  "catalog_apply_recovery_evidence",
];
const v2033ImportParserMigrationPaths = [
  `${migrationDir}/202607110033_v2_033_import_parser.sql`,
  `${migrationDir}/202607160033_v2_033_parse_worker.sql`,
  `${migrationDir}/202607280033_v2_033_import_kind.sql`,
];
const v2033ImportParserQueryPath =
  "services/core/internal/db/queries/v2_033_import_parser.sql";
const v2033ImportParserContractPath =
  "scripts/repo/contracts/v2-033-db-contract.v2.json";
const v2035MappingMigrationPath =
  `${migrationDir}/202607310035_v2_035_mapping_suggestions.sql`;
const v2035MappingPredecessorMigrationPath =
  `${migrationDir}/202608010035_v2_035_mapping_profile_predecessor.sql`;
const v2035MappingMigrationNames = [
  "202607310035_v2_035_mapping_suggestions.sql",
  "202608010035_v2_035_mapping_profile_predecessor.sql",
];
const v2035MappingQueryPath =
  "services/core/internal/db/queries/v2_035_mapping.sql";
const v2035MappingTables = [
  "mapping_run",
  "mapping_suggestion",
  "mapping_profile",
  "mapping_guard_policy",
];
const v2029UploadMigrationPath = `${migrationDir}/202607100029_v2_029_uploads.sql`;
const v2029UploadMaintenanceMigrationPath = `${migrationDir}/202607180030_v2_029_upload_maintenance.sql`;
const v2029VariantStorageMigrationPath = `${migrationDir}/202607130001_v2_029_variant_storage_reference.sql`;
const v2029FreshProduceMigrationPath = `${migrationDir}/202607260029_v2_029_fresh_produce_sheet.sql`;
const v2029UploadQueriesPath =
  "services/core/internal/db/queries/v2_029_uploads.sql";
const v2029QueryFacadePath = "services/core/internal/db/queries_v2_029.go";
const v2029UploadTables = [
  "upload_object",
  "product_image_variant",
  "upload_guard_policy",
  "upload_support_case_scope",
];
const v2029MaintenanceTables = [
  "upload_maintenance_epoch",
  "upload_restore_lease",
];
const v2029RepositoryTables = [
  ...v2029UploadTables,
  ...v2029MaintenanceTables,
];
const v2029ExpectedFunctionNames = [
  "v2029_current_uuid_setting",
  "v2029_guard_upload_two_person_transition",
  "v2029_upload_lease_window_valid",
  "v2029_upload_observed_at_is_current",
  "v2029_upload_retry_window_valid",
  "v2029_upload_work_discoverable",
  "v2029_upload_support_case_context_visible",
  "v2029_upload_support_bind_approval_visible",
  "v2029_upload_two_person_lifecycle_visible",
  "v2029_upload_two_person_lifecycle_proof_use_visible",
];
const v2029ApprovalTransitionTrigger =
  "auth_two_person_approval_v2029_transition_guard";
const v2029ExpectedViewNames = [
  "v2029_upload_safe_metadata",
  "v2029_upload_support_authority",
];
// This trigger is a database-level immutability boundary. Lock its normalized
// body so an added early return or widened transition cannot preserve a few
// expected fragments while silently bypassing the rest of the state machine.
const v2029ApprovalTransitionGuardBodySHA256 =
  "8f17986c8fc5406298a6ca52f478f4863a993be4b3d1fec2ad90cd39903e6687";
// The support authority view is a single, security-sensitive join boundary.
// Lock its normalized statement so consumers cannot retain the view name while
// a join, expiry, actor, capability, or post-consume predicate is weakened.
const v2029SupportAuthorityViewSHA256 =
  "a90e8856ab7d965ecd450b6fb4a743459ec2c31aeb33d0edf1c869b56935541b";
const v2029ExpectedPolicyNames = new Map([
  [
    "upload_object",
    [
      "upload_object_tenant_isolation",
      "upload_object_platform_worker_discover_select",
      "upload_object_platform_worker_observe_select",
      "upload_object_platform_worker_resolve_select",
    ],
  ],
  ["product_image_variant", ["product_image_variant_tenant_isolation"]],
  ["upload_guard_policy", ["upload_guard_policy_tenant_isolation"]],
  [
    "upload_support_case_scope",
    [
      "upload_support_case_scope_platform_bind_select",
      "upload_support_case_scope_platform_bind_insert",
      "upload_support_case_scope_platform_revoke_select",
      "upload_support_case_scope_platform_revoke_update",
      "upload_support_case_scope_platform_resolve_select",
    ],
  ],
  [
    "auth_actor_capability",
    ["auth_actor_capability_v2029_upload_lifecycle_select"],
  ],
  [
    "auth_two_person_approval",
    [
      "auth_two_person_approval_v2029_upload_bind_select",
      "auth_two_person_approval_v2029_upload_lifecycle_select",
      "auth_two_person_approval_v2029_upload_lifecycle_insert",
      "auth_two_person_approval_v2029_upload_lifecycle_update",
      "auth_two_person_approval_v2029_upload_bind_update",
      "auth_two_person_approval_v2029_upload_resolve_select",
    ],
  ],
  [
    "auth_two_person_approval_proof_use",
    [
      "auth_two_person_approval_proof_use_v2029_upload_lifecycle_select",
      "auth_two_person_approval_proof_use_v2029_upload_lifecycle_insert",
      "auth_two_person_approval_proof_use_v2029_upload_lifecycle_delete",
    ],
  ],
  [
    "api_audit_log",
    [
      "api_audit_log_v2029_upload_support_resolve_select",
      "api_audit_log_v2029_upload_support_resolve_insert",
    ],
  ],
]);
const v2029ExpectedRepositoryPolicyNames = new Map([
  ...v2029ExpectedPolicyNames,
  [
    "upload_maintenance_epoch",
    ["upload_maintenance_epoch_tenant_isolation"],
  ],
  ["upload_restore_lease", ["upload_restore_lease_tenant_isolation"]],
]);
const v2029ExpectedActionRegistryKeys = [
  "v2_029_upload_disaster_restore",
  "v2_029_upload_support_case_bind",
];
const v2029TenantScopedQueryNames = [
  "CreateV2029UploadObject",
  "GetV2029UploadForFinalize",
  "GetV2029UploadForCancel",
  "MarkV2029UploadUploaded",
  "MarkV2029UploadFinalizePending",
  "FailV2029UploadValidation",
  "QueueV2029UploadForScan",
  "CancelV2029PendingUpload",
  "GetV2029UploadSafeMetadata",
  "GetV2029UploadAuthorizationProjection",
  "GetV2029ReadyStockSheetSourceCandidate",
  "GetV2029CleanStockSheetReadiness",
  "GetV2029CleanProductImageReadiness",
  "InsertV2029ProductImageVariantSet",
  "ListV2029ProductImageVariants",
  "ListV2029VariantOriginCandidates",
  "ListV2029VariantActivationCandidates",
  "ActivateV2029ProductImageVariantAuthority",
  "CountV2029VariantActivationPending",
  "ListV2029UploadGuardSnapshot",
  "UpsertV2029UploadGuardPolicy",
  "ListV2029LiveStorageReferenceInventory",
];
const v2029WorkerQueryNames = [
  "SetV2029UploadWorkerContext",
  "LockV2029UploadGuardScope",
  "DiscoverV2029UploadWorkCandidates",
  "ListV2029OldestScanQueueTimes",
  "ResolveV2029UploadWorkerScope",
  "ClaimV2029ScanWork",
  "ClaimV2029ProcessingWork",
  "ClaimV2029BlockedImageWork",
  "TakeOverV2029ExpiredScanWork",
  "TakeOverV2029ExpiredProcessingWork",
  "TakeOverV2029ExpiredBlockedImageWork",
  "RequeueV2029ScannerTimeout",
  "GetV2029ClaimedUploadWork",
  "RequeueV2029ProcessingFailure",
  "MarkV2029UploadScanClean",
  "MarkV2029UploadQuarantined",
  "FailV2029UploadScanValidation",
  "MarkV2029UploadProcessingBlocked",
  "ResumeV2029BlockedImageProcessing",
  "ReleaseV2029BlockedImageWork",
  "CompleteV2029UploadProcessing",
  "FailV2029UploadProcessing",
];
const v2029SupportQueryNames = [
  "SetV2029UploadSupportBindContext",
  "SetV2029UploadSupportResolveContext",
  "ResolveV2029UploadTenantLineageForBind",
  "BindV2029UploadSupportCase",
  "GetV2029ExactUploadSupportCaseBinding",
  "RevokeV2029UploadSupportCase",
  "ResolveV2029UploadSupportCase",
];
const v2029RecoveryQueryNames = [
  "HasV2029RecoveryScopeLineage",
  "HasV2029RecoveryTargetLease",
  "ListV2029RecoveryInventory",
  "GetV2029RecoveryIdempotencyForUpdate",
  "CheckpointV2029RecoveryApply",
  "CompleteV2029RecoveryApply",
  "ResealV2029RecoveryUploadObject",
  "ResealV2029RecoveryProductImageVariant",
];
const v2029BaseSafeUploadProjectionColumns = [
  "upload_id",
  "tenant_id",
  "store_id",
  "outlet_id",
  "kind",
  "state",
  "original_filename",
  "declared_content_type",
  "detected_content_type",
  "final_size_bytes",
  "content_sha256",
  "scan_state",
  "processing_state",
  "uploaded_by_actor_id",
  "created_at",
  "updated_at",
];
const v2029SafeUploadProjectionColumns = [
  ...v2029BaseSafeUploadProjectionColumns,
  "ready_at",
];
const v2032GuardrailEventMigrationPath = `${migrationDir}/202607050032_v2_032_source_truth_guardrail_event.sql`;
const v2032SourceSpecs = ["V2-029", "V2-033", "V2-035", "V2-025", "V2-024"];
const v2032GuardrailCodes = [
  "guardrail.source_file_not_checkout_authority",
  "guardrail.staged_row_not_checkout_authority",
  "guardrail.ai_not_publish_authority",
  "guardrail.approval_required_before_apply",
  "guardrail.published_catalog_required_for_checkout",
  "guardrail.pending_import_invisible_to_customer",
  "guardrail.phase2_pos_not_phase1_blocker",
  "guardrail.domain_guard_cannot_weaken_security",
];

export async function collectDatabaseMigrationChecks(root = process.cwd()) {
  const sql = await readMigrations(root);
  const v2025CatalogImportMigrationSQL = await readTextIfExists(
    root,
    v2025CatalogImportMigrationPath,
  );
  const v2025WorkflowFoundationRepairMigrationSQL = await readTextIfExists(
    root,
    v2025WorkflowFoundationRepairMigrationPath,
  );
  const v2025MigrationNames = await readMigrationNamesMatching(
    root,
    (entry) => /_v2_025_/i.test(entry),
  );
  const v2068StockAccountMigrationSQL = await readTextIfExists(
    root,
    v2068StockAccountMigrationPath,
  );
  const v2033ImportParserQueries = await readTextIfExists(
    root,
    v2033ImportParserQueryPath,
  );
  const v2033ImportParserMigrations = await Promise.all(
    v2033ImportParserMigrationPaths.map((path) => readTextIfExists(root, path)),
  );
  const v2033ImportParserContract = await readTextIfExists(
    root,
    v2033ImportParserContractPath,
  );
  const v2035MappingMigrationSQL = await Promise.all([
    v2035MappingMigrationPath,
    v2035MappingPredecessorMigrationPath,
  ].map((path) => readTextIfExists(root, path)));
  const v2035MappingQuerySQL = await readTextIfExists(
    root,
    v2035MappingQueryPath,
  );
  const v2035MigrationNames = await readMigrationNamesMatching(
    root,
    (entry) => /_v2_035_/i.test(entry),
  );
  const v2004AuditRepairSQL = await readTextIfExists(
    root,
    v2004AuditRepairMigrationPath,
  );
  const v2004WebhookReceiptRepairSQL = await readTextIfExists(
    root,
    v2004WebhookReceiptRepairMigrationPath,
  );
  const v2004IdempotencyKeyRepairSQL = await readTextIfExists(
    root,
    v2004IdempotencyKeyRepairMigrationPath,
  );
  const v2004PlatformAuditRepairSQL = await readTextIfExists(
    root,
    v2004PlatformAuditRepairMigrationPath,
  );
  const v2026ImportControlRoomPermissionsMigrationSQL =
    await readTextIfExists(
      root,
      v2026ImportControlRoomPermissionsMigrationPath,
    );
  const v2026ImportControlRoomActionEnforcementMigrationSQL =
    await readTextIfExists(
      root,
      v2026ImportControlRoomActionEnforcementMigrationPath,
    );
  const v2029UploadMigrationSQL = await readTextIfExists(
    root,
    v2029UploadMigrationPath,
  );
  const v2029UploadMaintenanceMigrationSQL = await readTextIfExists(
    root,
    v2029UploadMaintenanceMigrationPath,
  );
  const v2029VariantStorageMigrationSQL = await readTextIfExists(
    root,
    v2029VariantStorageMigrationPath,
  );
  const v2029FreshProduceMigrationSQL = await readTextIfExists(
    root,
    v2029FreshProduceMigrationPath,
  );
  const v2029UploadQueriesSQL = await readTextIfExists(
    root,
    v2029UploadQueriesPath,
  );
  let v2029SQLCArchitectureIsStrict = false;
  try {
    await verifyV2029SQLCArchitecture(join(root, "services/core"));
    v2029SQLCArchitectureIsStrict = true;
  } catch {
    v2029SQLCArchitectureIsStrict = false;
  }
  const v2029RelatedMigrationsSQL = await readMigrationsMatching(
    root,
    (entry) => /_v2_029_/i.test(entry),
  );
  const checks = [];
  checks.push(
    ...v2068StockAccountChecks(
      v2068StockAccountMigrationSQL,
      v2068StockAccountMigrationSHA256,
    ),
  );

  for (const table of tenantTables) {
    const createTable = tableDefinition(sql, table);
    const tenantPolicy = policyDefinition(
      sql,
      `${table}_tenant_isolation`,
      table,
    );
    checks.push(
      check(
        /\btenant_id\s+UUID\s+NOT\s+NULL\b/i.test(createTable),
        "DRIFT-DB-TENANT-ID",
        `${table} declares tenant_id UUID NOT NULL.`,
        `${table} must declare tenant_id UUID NOT NULL.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
    checks.push(
      check(
        new RegExp(
          `ALTER\\s+TABLE\\s+${table}\\s+ENABLE\\s+ROW\\s+LEVEL\\s+SECURITY`,
          "i",
        ).test(sql),
        "DRIFT-DB-RLS-ENABLE",
        `${table} enables RLS.`,
        `${table} must enable row level security.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
    checks.push(
      check(
        new RegExp(
          `ALTER\\s+TABLE\\s+${table}\\s+FORCE\\s+ROW\\s+LEVEL\\s+SECURITY`,
          "i",
        ).test(sql),
        "DRIFT-DB-RLS-FORCE",
        `${table} forces RLS.`,
        `${table} must force row level security.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
    checks.push(
      check(
        tenantPolicyEnforcesCurrentTenant(tenantPolicy),
        "DRIFT-DB-RLS-TENANT-POLICY",
        `${table} has a strict tenant isolation policy using app.tenant_id for USING and WITH CHECK.`,
        `${table} must define a tenant isolation policy that compares tenant_id to transaction-local app.tenant_id in both USING and WITH CHECK.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
  }

  checks.push(
    check(
      idempotencyKeyShapeIsStrict(sql),
      "DRIFT-DB-IDEMPOTENCY-KEY-SHAPE",
      "idempotency_record.key is constrained to 8-128 visible printable ASCII characters.",
      "Constrain idempotency_record.key to visible printable ASCII, for example CHECK (key ~ '^[!-~]{8,128}$'), and validate the constraint in a V2-004 repair migration for existing databases.",
      [`${migrationDir}/202606280001_v2_004_base_tables.sql`, migrationDir],
    ),
  );
  checks.push(
    check(
      idempotencyKeyRepairIsValidated(v2004IdempotencyKeyRepairSQL),
      "DRIFT-DB-V2-004-IDEMPOTENCY-KEY-REPAIR",
      "V2-004 idempotency key shape repair idempotently validates the printable ASCII constraint for existing databases.",
      "Add the V2-004 idempotency key shape repair migration with DROP CONSTRAINT IF EXISTS, ADD CONSTRAINT idempotency_record_key_shape_check CHECK (key ~ '^[!-~]{8,128}$') NOT VALID, and VALIDATE CONSTRAINT.",
      [v2004IdempotencyKeyRepairMigrationPath],
    ),
  );

  checks.push(
    check(
      webhookReceiptControlledAccessIsStrict(sql),
      "DRIFT-DB-WEBHOOK-CONTROLLED",
      "api_webhook_receipt has controlled unresolved-receipt fields, forced RLS, tenant-resolved access, and purpose-bound platform policies.",
      "api_webhook_receipt must support tenant_unresolved rows and enforce forced RLS with tenant-resolved reads plus purpose-bound platform select/insert/update policies.",
      [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
    ),
  );
  checks.push(
    check(
      rateLimitPolicyControlledAccessIsStrict(sql),
      "DRIFT-DB-RATE-POLICY-CONTROLLED",
      "api_rate_limit_policy has durable policy fields, deterministic upsert, and canonical V2-004 policy seeds.",
      "api_rate_limit_policy must include durable policy fields, a policy_key primary key, deterministic ON CONFLICT sync, and the canonical V2-004 policy seed rows.",
      [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
    ),
  );

  const directTenantTableQueryFindings =
    await collectTenantTableDirectQueryFindings(root);
  checks.push(
    check(
      directTenantTableQueryFindings.length === 0,
      "DRIFT-DB-V2-004-TENANT-TABLE-DIRECT-QUERY",
      "Production tenant-table SQL is confined to approved tenant/platform context helpers.",
      `Move direct V2-004 tenant-table SQL behind approved tenant/platform context helpers: ${directTenantTableQueryFindings
        .map((finding) => finding.path)
        .join(", ")}`,
      directTenantTableQueryFindings.length > 0
        ? directTenantTableQueryFindings.map((finding) => finding.path)
        : ["services/core/internal"],
    ),
  );

  const v2004AuditAppendOnlyFunction = functionDefinition(
    v2004AuditRepairSQL,
    "prevent_api_audit_log_mutation",
  );
  const v2004AuditRepairAppendOnly =
    /CREATE\s+OR\s+REPLACE\s+FUNCTION\s+prevent_api_audit_log_mutation\s*\(\)/i.test(
      v2004AuditRepairSQL,
    ) &&
    v2004AuditAppendOnlyFunction !== "" &&
    /RAISE\s+EXCEPTION/i.test(v2004AuditAppendOnlyFunction) &&
    /api_audit_log_append_only/i.test(v2004AuditAppendOnlyFunction) &&
    /DROP\s+TRIGGER\s+IF\s+EXISTS\s+api_audit_log_append_only\s+ON\s+api_audit_log/i.test(
      v2004AuditRepairSQL,
    ) &&
    /CREATE\s+TRIGGER\s+api_audit_log_append_only[\s\S]*?BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+api_audit_log[\s\S]*?EXECUTE\s+FUNCTION\s+prevent_api_audit_log_mutation\s*\(\s*\)/i.test(
      v2004AuditRepairSQL,
    );
  checks.push(
    check(
      v2004AuditRepairAppendOnly,
      "DRIFT-DB-V2-004-AUDIT-APPEND-ONLY",
      "V2-004 repair migration idempotently protects api_audit_log with an append-only trigger.",
      "Add the V2-004 audit/RLS invariant repair migration with CREATE OR REPLACE FUNCTION, DROP TRIGGER IF EXISTS, and a BEFORE UPDATE OR DELETE api_audit_log append-only trigger.",
      [v2004AuditRepairMigrationPath],
    ),
  );
  checks.push(
    check(
      platformProviderSecurityAuditPolicyIsStrict(v2004PlatformAuditRepairSQL),
      "DRIFT-DB-V2-004-PLATFORM-AUDIT-POLICY",
      "V2-004 provider security platform audits are insertable and readable only through purpose-bound platform RLS context.",
      "Add purpose-bound api_audit_log platform provider-security SELECT and INSERT policies for webhook.provider_security.audit, restricted to service:webhook-security-auditor and known webhook security action codes.",
      [v2004PlatformAuditRepairMigrationPath],
    ),
  );

  const webhookReceiptResolvedConstraint =
    "api_webhook_receipt_resolved_state_requires_tenant_chk";
  const webhookReceiptUnresolvedConstraint =
    "api_webhook_receipt_unresolved_state_requires_error_chk";
  const webhookReceiptRepairPreflight =
    /IF\s+EXISTS\s*\([\s\S]*FROM\s+api_webhook_receipt[\s\S]*state\s+IN\s*\(\s*['"]tenant_resolved['"]\s*,\s*['"]dispatched['"]\s*,\s*['"]processed['"]\s*\)[\s\S]*RAISE\s+EXCEPTION[\s\S]*api_webhook_receipt_resolved_state_requires_tenant_chk/i.test(
      v2004WebhookReceiptRepairSQL,
    ) &&
    /IF\s+EXISTS\s*\([\s\S]*FROM\s+api_webhook_receipt[\s\S]*state\s*=\s*['"]tenant_unresolved['"][\s\S]*webhook\.tenant_unresolved[\s\S]*RAISE\s+EXCEPTION[\s\S]*api_webhook_receipt_unresolved_state_requires_error_chk/i.test(
      v2004WebhookReceiptRepairSQL,
    );
  checks.push(
    check(
      webhookReceiptRepairPreflight,
      "DRIFT-DB-V2-004-WEBHOOK-REPAIR-PREFLIGHT",
      "V2-004 webhook receipt repair fails fast before adding state invariant controls when existing rows violate them.",
      "Add fail-fast preflight checks for resolved and tenant_unresolved api_webhook_receipt invariant violations before adding repair constraints.",
      [v2004WebhookReceiptRepairMigrationPath],
    ),
  );
  checks.push(
    check(
      v2004WebhookReceiptRepairSQL !== "" &&
        constraintValidatedIfNotValid(
          v2004WebhookReceiptRepairSQL,
          webhookReceiptResolvedConstraint,
        ) &&
        constraintValidatedIfNotValid(
          v2004WebhookReceiptRepairSQL,
          webhookReceiptUnresolvedConstraint,
        ),
      "DRIFT-DB-V2-004-WEBHOOK-REPAIR-VALIDATED",
      "V2-004 webhook receipt repair validates every NOT VALID receipt state invariant constraint.",
      "Validate every NOT VALID api_webhook_receipt state invariant constraint in the V2-004 webhook receipt repair migration.",
      [v2004WebhookReceiptRepairMigrationPath],
    ),
  );
  const webhookReceiptRepairDown = gooseDownSection(
    v2004WebhookReceiptRepairSQL,
  );
  const webhookReceiptRepairDownDestructive =
    /\bDROP\s+(?:CONSTRAINT|COLUMN|TABLE|INDEX)\b|\bTRUNCATE\b|\bDELETE\s+FROM\b/i.test(
      stripSQLComments(webhookReceiptRepairDown),
    );
  checks.push(
    check(
      v2004WebhookReceiptRepairSQL !== "" &&
        webhookReceiptRepairDown !== "" &&
        !webhookReceiptRepairDownDestructive,
      "DRIFT-DB-V2-004-WEBHOOK-REPAIR-NONDESTRUCTIVE-DOWN",
      "V2-004 webhook receipt repair down migration preserves evidence and control state.",
      "Make the V2-004 webhook receipt repair down migration non-destructive; it must not drop receipt constraints, columns, indexes, rows, or tables.",
      [v2004WebhookReceiptRepairMigrationPath],
    ),
  );

  const missingV2050Tables = v2050Tables.filter(
    (table) =>
      !new RegExp(
        `CREATE\\s+TABLE\\s+(IF\\s+NOT\\s+EXISTS\\s+)?${table}\\b`,
        "i",
      ).test(sql),
  );
  checks.push(
    check(
      missingV2050Tables.length === 0,
      "DRIFT-DB-V2-050-TABLES",
      "All V2-050 API versioning registry and evidence tables are present.",
      `Add missing V2-050 tables: ${missingV2050Tables.join(", ")}.`,
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const namespaceInsertBlocks =
    sql.match(/INSERT\s+INTO\s+api_namespace_registry[\s\S]*?;/gi) ?? [];
  const namespaceSeedRows = extractInsertRows(
    stripSQLComments(sql),
    "api_namespace_registry",
  );
  const missingNamespaceSeeds = v2050NamespaceSeeds.filter(
    ([prefix, ownerSpecID]) =>
      !namespaceSeedRows.some(
        (row) =>
          sqlStringLiteral(row.path_prefix) === prefix &&
          sqlStringLiteral(row.owner_spec_id) === ownerSpecID &&
          sqlStringLiteral(row.status) === "active" &&
          /^ARRAY\s*\[\s*'(?:''|[^'])+'/i.test(
            row.allowed_callers?.trim() ?? "",
          ),
      ),
  );
  checks.push(
    check(
      missingNamespaceSeeds.length === 0,
      "DRIFT-DB-V2-050-NAMESPACE-SEEDS",
      "All canonical V2-050 namespace seed rows are present.",
      `Seed missing or malformed V2-050 namespaces: ${missingNamespaceSeeds
        .map(([prefix]) => prefix)
        .join(", ")}.`,
      [
        `${migrationDir}/202606280050_v2_050_api_versioning.sql`,
        v2050Phase1ProductNamespacesMigrationPath,
      ],
    ),
  );

  const activeForbiddenAliases = forbiddenActiveNamespaceAliases.filter(
    (prefix) =>
      namespaceInsertBlocks.some(
        (block) =>
          activeNamespaceAliasRegex(prefix).test(block) &&
          /['"]active['"]/i.test(block),
      ),
  );
  checks.push(
    check(
      activeForbiddenAliases.length === 0,
      "DRIFT-DB-V2-050-FORBIDDEN-ALIASES",
      "No forbidden V2-050 namespace aliases are seeded as active namespaces.",
      `Remove active forbidden namespace aliases: ${activeForbiddenAliases.join(", ")}.`,
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const namespaceDefinition = tableDefinition(sql, "api_namespace_registry");
  const routeDefinition = tableDefinition(sql, "api_route_version");
  const routeNamespaceFunction = functionDefinition(
    sql,
    "api_route_version_validate_namespace",
  );
  const routePatternMethodConstraint =
    /api_route_version_route_pattern_method_unique[\s\S]*?UNIQUE\s*\(\s*route_pattern\s*,\s*method\s*\)/i.test(
      sql,
    ) ||
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*?ON\s+api_route_version\s*\(\s*route_pattern\s*,\s*method\s*\)/i.test(
      sql,
    );
  const routeNamespaceEnforcement =
    routeNamespaceFunction !== "" &&
    /NEW\.api_major\s*<>\s*namespace_major/i.test(routeNamespaceFunction) &&
    /NOT\s+api_segment_boundary_prefix_match\s*\(\s*namespace_prefix\s*,\s*NEW\.route_pattern\s*\)/i.test(
      routeNamespaceFunction,
    ) &&
    /RAISE\s+EXCEPTION/i.test(routeNamespaceFunction);
  checks.push(
    check(
      /api_namespace_registry_path_prefix_regex_check/i.test(
        namespaceDefinition,
      ) &&
        /\^\/v\[1-9\]\[0-9\]\*\//.test(namespaceDefinition) &&
        /api_route_version_route_major_check/i.test(routeDefinition) &&
        /api_route_version_sunset_window_check/i.test(routeDefinition) &&
        /api_route_version_force_upgrade_allowed_check/i.test(
          routeDefinition,
        ) &&
        /api_route_version_kill_switch_allowed_check/i.test(routeDefinition) &&
        routePatternMethodConstraint &&
        runtimeRouteSeedsActive(sql) &&
        /api_segment_boundary_prefix_match/i.test(sql) &&
        routeNamespaceEnforcement &&
        /CREATE\s+TRIGGER\s+api_route_version_namespace_consistency/i.test(sql),
      "DRIFT-DB-V2-050-ROUTE-CONSISTENCY",
      "V2-050 route registry enforces path regex, API major, namespace-prefix, sunset-window, support-route consistency, and active implemented runtime route seeds.",
      "Add V2-050 route-pattern/API-major/namespace consistency constraints, triggers, and active seed rows for implemented runtime routes.",
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const observationDefinition = tableDefinition(
    sql,
    "api_compatibility_observation",
  );
  const piiColumnPattern =
    /\b(raw_install_id|install_id|user_id|phone|email|ip_address|account_id|device_id|device_identifier|raw_device_identifier|free_form_device_identifier)\b/i;
  const observationRouteConstraint =
    /api_compatibility_observation_route_fkey/i.test(sql) &&
    /FOREIGN\s+KEY\s*\(\s*route_pattern\s*,\s*method\s*\)\s+REFERENCES\s+api_route_version\s*\(\s*route_pattern\s*,\s*method\s*\)/i.test(
      sql,
    );
  const observationWindowFunction = functionDefinition(
    sql,
    "validate_api_compatibility_observation_window",
  );
  const observationCompleteUTCWindow =
    observationWindowFunction !== "" &&
    /1440\s*%\s*NEW\.bucket_duration_minutes/i.test(
      observationWindowFunction,
    ) &&
    /mod\s*\(\s*extract\s*\(\s*epoch\s+FROM\s+NEW\.source_window_start\s*\)::BIGINT\s*,\s*window_seconds\s*\)/i.test(
      observationWindowFunction,
    ) &&
    /NEW\.source_window_end\s*<>\s*NEW\.source_window_start\s*\+\s*\(\s*NEW\.bucket_duration_minutes\s*\*\s*interval\s+'1 minute'\s*\)/i.test(
      observationWindowFunction,
    ) &&
    /NEW\.source_window_end\s*>\s*current_complete_window_end/i.test(
      observationWindowFunction,
    ) &&
    /RAISE\s+EXCEPTION/i.test(observationWindowFunction) &&
    /CREATE\s+TRIGGER\s+api_compatibility_observation_complete_window_check[\s\S]*?BEFORE\s+INSERT\s+OR\s+UPDATE/i.test(
      sql,
    );
  checks.push(
    check(
      observationDefinition !== "" &&
        !piiColumnPattern.test(observationDefinition) &&
        /distinct_install_hll\s+BYTEA/i.test(observationDefinition) &&
        /distinct_install_hll_cardinality\s+BIGINT\s+NOT\s+NULL/i.test(
          observationDefinition,
        ) &&
        /privacy_threshold_met\s+BOOLEAN\s+NOT\s+NULL/i.test(
          observationDefinition,
        ) &&
        /api_compatibility_observation_privacy_threshold_check/i.test(
          observationDefinition,
        ) &&
        observationRouteConstraint &&
        observationCompleteUTCWindow,
      "DRIFT-DB-V2-050-OBSERVATION-PRIVACY",
      "api_compatibility_observation stores aggregate HLL telemetry, suppresses below-threshold dashboard counts, constrains observations to registered routes, and accepts only completed aligned UTC windows.",
      "Remove raw install/user/device/PII columns, enforce privacy-threshold suppression, constrain observations to registered api_route_version routes, and reject partial/current UTC windows.",
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const easDecisionDefinition = tableDefinition(sql, "eas_rollout_decision");
  const easAppendOnlyFunction = functionDefinition(
    sql,
    "prevent_eas_rollout_decision_mutation",
  );
  const easTransitionFunction = functionDefinition(
    sql,
    "validate_eas_rollout_decision_transition",
  );
  const easDecisionAuditRequired =
    /\baudit_event_id\s+UUID\s+NOT\s+NULL\s+REFERENCES\s+api_audit_log\s*\(\s*id\s*\)/i.test(
      easDecisionDefinition,
    ) ||
    (/ALTER\s+TABLE\s+eas_rollout_decision\s+ALTER\s+COLUMN\s+audit_event_id\s+SET\s+NOT\s+NULL/i.test(
      sql,
    ) &&
      /ALTER\s+TABLE\s+eas_rollout_decision[\s\S]*?FOREIGN\s+KEY\s*\(\s*audit_event_id\s*\)\s+REFERENCES\s+api_audit_log\s*\(\s*id\s*\)/i.test(
        sql,
      ));
  const easAppendOnlyEnforcement =
    easAppendOnlyFunction !== "" &&
    /TG_OP\s*=\s*'DELETE'/i.test(easAppendOnlyFunction) &&
    !/OLD\.audit_event_id\s+IS\s+NULL/i.test(easAppendOnlyFunction) &&
    !/NEW\.audit_event_id\s+IS\s+NOT\s+NULL/i.test(easAppendOnlyFunction) &&
    /RAISE\s+EXCEPTION/i.test(easAppendOnlyFunction) &&
    /CREATE\s+TRIGGER\s+eas_rollout_decision_append_only[\s\S]*?BEFORE\s+UPDATE\s+OR\s+DELETE/i.test(
      sql,
    );
  const easTransitionEnforcement =
    easTransitionFunction !== "" &&
    /NEW\.from_state\s*<>\s*rollout_state/i.test(easTransitionFunction) &&
    /NEW\.decision\s*=\s*'publish_staging'/i.test(easTransitionFunction) &&
    /NEW\.decision\s*=\s*'start_production_rollout'/i.test(
      easTransitionFunction,
    ) &&
    /NEW\.decision\s*=\s*'increase_rollout'/i.test(easTransitionFunction) &&
    /NEW\.decision\s*=\s*'mark_production_active'/i.test(
      easTransitionFunction,
    ) &&
    /RAISE\s+EXCEPTION/i.test(easTransitionFunction) &&
    /CREATE\s+TRIGGER\s+eas_rollout_decision_transition_check/i.test(sql);
  const easSameRolloutActiveDecision =
    /eas_rollout_decision_rollout_decision_unique[\s\S]*?UNIQUE\s*\(\s*rollout_id\s*,\s*decision_id\s*\)/i.test(
      sql,
    ) &&
    /FOREIGN\s+KEY\s*\(\s*rollout_id\s*,\s*active_decision_id\s*\)\s+REFERENCES\s+eas_rollout_decision\s*\(\s*rollout_id\s*,\s*decision_id\s*\)/i.test(
      sql,
    );
  const easRecordDecisionFunction = functionDefinition(
    sql,
    "validate_eas_rollout_record_active_decision",
  );
  const easRecordActiveDecisionMatch =
    /eas_rollout_record_active_decision_required_check/i.test(sql) &&
    easRecordDecisionFunction !== "" &&
    /NEW\.current_state\s*<>\s*'planned'\s+AND\s+NEW\.active_decision_id\s+IS\s+NULL/i.test(
      easRecordDecisionFunction,
    ) &&
    /SELECT\s+to_state\s*,\s*to_percentage\s*,\s*audit_event_id/i.test(
      easRecordDecisionFunction,
    ) &&
    /decision_id\s*=\s*NEW\.active_decision_id/i.test(
      easRecordDecisionFunction,
    ) &&
    /decision_audit_event_id\s+IS\s+NULL/i.test(easRecordDecisionFunction) &&
    /NEW\.current_state\s*<>\s*decision_to_state/i.test(
      easRecordDecisionFunction,
    ) &&
    /NEW\.current_percentage\s*<>\s*decision_to_percentage/i.test(
      easRecordDecisionFunction,
    ) &&
    /decision_to_percentage\s+IS\s+NULL[\s\S]*NEW\.current_percentage\s*<>\s*OLD\.current_percentage/i.test(
      easRecordDecisionFunction,
    ) &&
    /CREATE\s+TRIGGER\s+eas_rollout_record_active_decision_match_check[\s\S]*?BEFORE\s+INSERT\s+OR\s+UPDATE/i.test(
      sql,
    );
  checks.push(
    check(
      easDecisionDefinition !== "" &&
        easDecisionAuditRequired &&
        !/\bupdated_at\b/i.test(easDecisionDefinition) &&
        /eas_rollout_decision_production_percent_check/i.test(sql) &&
        easAppendOnlyEnforcement &&
        easTransitionEnforcement &&
        easSameRolloutActiveDecision &&
        easRecordActiveDecisionMatch,
      "DRIFT-DB-V2-050-EAS-DECISION-APPEND-ONLY",
      "eas_rollout_decision is insert-only with mandatory api_audit_log evidence, enforces rollout transitions, and rollout records preserve same-rollout state/percentage audit linkage.",
      "Make eas_rollout_decision insert-only, require audit_event_id to reference api_audit_log at insert time, enforce rollout transitions/percentages, and require rollout record state/percentage to match same-rollout active-decision evidence.",
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const auditAppendOnlyFunction = functionDefinition(
    sql,
    "prevent_api_audit_log_mutation",
  );
  const auditAppendOnlyEnforcement =
    auditAppendOnlyFunction !== "" &&
    /RAISE\s+EXCEPTION/i.test(auditAppendOnlyFunction) &&
    /api_audit_log_append_only/i.test(sql) &&
    /CREATE\s+TRIGGER\s+api_audit_log_append_only[\s\S]*?BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+api_audit_log/i.test(
      sql,
    );
  checks.push(
    check(
      auditAppendOnlyEnforcement,
      "DRIFT-DB-V2-050-AUDIT-APPEND-ONLY",
      "api_audit_log is protected by an append-only trigger for V2-050 admin evidence.",
      "Add an api_audit_log append-only trigger that blocks UPDATE and DELETE for immutable admin audit evidence.",
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const missingV2026Tables = v2026AuthTables.filter(
    (table) =>
      !new RegExp(
        `CREATE\\s+TABLE\\s+(IF\\s+NOT\\s+EXISTS\\s+)?${table}\\b`,
        "i",
      ).test(sql),
  );
  const actorIdentityDefinition = tableDefinition(sql, "auth_actor_identity");
  const capabilityDefinition = tableDefinition(sql, "auth_actor_capability");
  const deviceDefinition = tableDefinition(sql, "auth_device_binding");
  const resourceAuthorityDefinition = tableDefinition(
    sql,
    "auth_step_up_resource_authority",
  );
  const securityEventDefinition = tableDefinition(sql, "auth_security_event");
  const stepUpActionDefinition = tableDefinition(sql, "auth_step_up_action");
  const stepUpChallengeDefinition = tableDefinition(
    sql,
    "auth_step_up_challenge",
  );
  const twoPersonApprovalDefinition = tableDefinition(
    sql,
    "auth_two_person_approval",
  );
  const twoPersonProofUseDefinition = tableDefinition(
    sql,
    "auth_two_person_approval_proof_use",
  );
  const supportRecoveryCaseDefinition = tableDefinition(
    sql,
    "auth_support_recovery_case",
  );
  const actorIdentityConstraints =
    /actor_type\s+TEXT\s+NOT\s+NULL/i.test(actorIdentityDefinition) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(actorIdentityDefinition) &&
    /octet_length\s*\(\s*kratos_identity_id_hash\s*\)\s*=\s*32/i.test(
      actorIdentityDefinition,
    ) &&
    /kratos_identity_id_hash\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      actorIdentityDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_actor_identity_kratos_identity_hash_len_check",
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_actor_identity_kratos_identity_hash_nonzero_check",
    ) &&
    /actor_type[\s\S]*customer[\s\S]*tenant_member[\s\S]*platform_member[\s\S]*service/i.test(
      actorIdentityDefinition,
    ) &&
    /status[\s\S]*active[\s\S]*disabled[\s\S]*risk_locked[\s\S]*pending_review/i.test(
      actorIdentityDefinition,
    ) &&
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_actor_identity[\s\S]*kratos_identity_id_hash/i.test(
      sql,
    );
  checks.push(
    check(
      missingV2026Tables.length === 0 && actorIdentityConstraints,
      "DRIFT-DB-V2-026-AUTH-TABLES",
      "V2-026 actor identity, capability, and device posture tables are present with actor identity constraints.",
      `Add missing V2-026 auth hardening tables or actor identity constraints: ${missingV2026Tables.join(", ")}.`,
      [v2026AuthMigrationPath, v2026ProductionGuardMigrationPath],
    ),
  );

  const proofSendDefinition = tableDefinition(sql, "auth_proof_send_decision");
  const phoneRiskDefinition = tableDefinition(sql, "auth_phone_risk");
  const phoneBlocklistDefinition = tableDefinition(sql, "auth_phone_blocklist");
  const v2026Definitions = [
    actorIdentityDefinition,
    capabilityDefinition,
    deviceDefinition,
    resourceAuthorityDefinition,
    securityEventDefinition,
    stepUpActionDefinition,
    stepUpChallengeDefinition,
    twoPersonApprovalDefinition,
    twoPersonProofUseDefinition,
    supportRecoveryCaseDefinition,
    proofSendDefinition,
    phoneRiskDefinition,
    phoneBlocklistDefinition,
  ].join("\n");
  const v2026AlterColumnDefinitions = alterAddedColumnDefinitions(sql, [
    ...v2026AuthTables,
    "auth_security_event",
    "auth_step_up_action",
    "auth_step_up_token",
    ...v2026PhoneTables,
  ]);
  const forbiddenV2026ColumnPattern =
    /\b(raw_kratos_identity_id|raw_kratos_session_id|kratos_identity_id|kratos_session_id|raw_phone|phone|phone_number|raw_otp|otp|bearer_token|refresh_token|raw_token|session_cookie|cookie|raw_provider_payload|provider_payload|provider_request|provider_response|provider_secret|private_key|full_address|full_ip_address|full_user_agent|user_agent|webauthn_payload|totp_secret)\b/i;
  const v2026ColumnDefinitions = stripSQLLiterals(
    `${v2026Definitions}\n${v2026AlterColumnDefinitions}`,
  );
  checks.push(
    check(
      v2026Definitions !== "" &&
        !forbiddenV2026ColumnPattern.test(v2026ColumnDefinitions),
      "DRIFT-DB-V2-026-SAFE-COLUMNS",
      "V2-026 auth hardening tables store only hashed or opaque identity, phone, token, and device evidence.",
      "Remove raw Kratos identity/session, raw phone, OTP, bearer token, refresh token, or session cookie columns from V2-026 auth tables.",
      [
        v2026AuthMigrationPath,
        v2026PhoneRiskMigrationPath,
        v2026PhoneDigestMigrationPath,
      ],
    ),
  );

  const capabilityActiveUnique =
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_actor_capability[\s\S]*COALESCE\s*\(\s*tenant_id/i.test(
      sql,
    ) &&
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_actor_capability[\s\S]*COALESCE\s*\(\s*case_id/i.test(
      sql,
    ) &&
    /WHERE\s+status\s*=\s*['"]active['"]/i.test(sql);
  const capabilityTenantPolicy =
    /ALTER\s+TABLE\s+auth_actor_capability\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_actor_capability\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_actor_capability[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"]/i.test(
      sql,
    );
  const capabilityCaseSourceConstraint =
    /case_id\s+IS\s+NULL\s+OR\s+source\s*=\s*['"]support_case['"]/i.test(sql);
  const capabilitySourceScopeConstraint =
    /auth_actor_capability_source_scope_check[\s\S]*source\s*=\s*['"]tenant_membership['"][\s\S]*tenant_id\s+IS\s+NOT\s+NULL[\s\S]*case_id\s+IS\s+NULL[\s\S]*source\s*=\s*['"]platform_membership['"][\s\S]*tenant_id\s+IS\s+NULL[\s\S]*case_id\s+IS\s+NULL[\s\S]*source\s*=\s*['"]support_case['"][\s\S]*tenant_id\s+IS\s+NULL[\s\S]*case_id\s+IS\s+NOT\s+NULL[\s\S]*source\s*=\s*['"]system_seed['"][\s\S]*tenant_id\s+IS\s+NULL[\s\S]*case_id\s+IS\s+NULL/i.test(sql);
  checks.push(
    check(
      /tenant_id\s+UUID/i.test(capabilityDefinition) &&
        /source[\s\S]*tenant_membership[\s\S]*platform_membership[\s\S]*support_case[\s\S]*system_seed/i.test(
          capabilityDefinition,
        ) &&
        /status[\s\S]*active[\s\S]*revoked[\s\S]*expired/i.test(
          capabilityDefinition,
        ) &&
        capabilityCaseSourceConstraint &&
        capabilitySourceScopeConstraint &&
        capabilityActiveUnique &&
        capabilityTenantPolicy,
      "DRIFT-DB-V2-026-CAPABILITY-RLS",
      "V2-026 capability grants have source/status constraints, unique active grants, and forced tenant RLS.",
      "Add V2-026 capability source/status constraints, unique active grant index, and forced tenant RLS policy.",
      [v2026AuthMigrationPath, v2026ProductionGuardMigrationPath],
    ),
  );

  checks.push(
    check(
      /client_surface[\s\S]*customer_app[\s\S]*customer_web[\s\S]*operator_web[\s\S]*admin_web[\s\S]*picker_app[\s\S]*rider_app/i.test(
        deviceDefinition,
      ) &&
        /attestation_status[\s\S]*verified[\s\S]*failed[\s\S]*unsupported[\s\S]*expired/i.test(
          deviceDefinition,
        ) &&
        /status[\s\S]*active[\s\S]*rotated[\s\S]*lost[\s\S]*revoked[\s\S]*risk_locked/i.test(
          deviceDefinition,
        ) &&
        /binding_secret_hash\s+BYTEA/i.test(deviceDefinition) &&
        /octet_length\s*\(\s*binding_secret_hash\s*\)\s*=\s*32/i.test(
          deviceDefinition,
        ) &&
        constraintValidatedIfNotValid(
          sql,
          "auth_device_binding_secret_hash_len_check",
        ) &&
        /last_seen_ip_hash\s+BYTEA/i.test(deviceDefinition) &&
        /octet_length\s*\(\s*last_seen_ip_hash\s*\)\s*=\s*32/i.test(
          deviceDefinition,
        ) &&
        constraintValidatedIfNotValid(
          sql,
          "auth_device_binding_last_seen_ip_hash_len_check",
        ) &&
        /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+prevent_auth_device_binding_reactivation/i.test(
          sql,
        ) &&
        /CREATE\s+TRIGGER\s+auth_device_binding_prevent_reactivation[\s\S]*BEFORE\s+UPDATE\s+OF\s+status\s+ON\s+auth_device_binding/i.test(
          sql,
        ) &&
        /ALTER\s+TABLE\s+auth_device_binding\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
          sql,
        ) &&
        /ALTER\s+TABLE\s+auth_device_binding\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
          sql,
        ) &&
        /CREATE\s+POLICY\s+auth_device_binding_tenant_isolation\s+ON\s+auth_device_binding[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"][\s\S]*auth_actor_capability/i.test(
          sql,
        ) &&
        /CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+auth_device_binding_tenant_access[\s\S]*security_barrier[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"]/i.test(
          sql,
        ) &&
        namedIndexMatches(stripGooseDownSections(sql), {
          name: "auth_device_binding_actor_status_seen_idx",
          table: "auth_device_binding",
          columns: ["actor_id", "status", "last_seen_at desc"],
        }),
      "DRIFT-DB-V2-026-DEVICE-POSTURE",
      "V2-026 device bindings store safe posture fields with client surface, attestation, risky status constraints, forced tenant RLS, tenant-safe view, one-way risk trigger, and actor/status recency index.",
      "Add V2-026 device posture constraints for surfaces, attestation, risky statuses, hash-only telemetry, forced tenant RLS, tenant-safe access view, reactivation prevention trigger, and actor/status recency lookup.",
      [v2026AuthMigrationPath, v2026ProductionGuardMigrationPath],
    ),
  );

  const securityEventAppendOnlyFunction = functionDefinition(
    sql,
    "prevent_auth_security_event_mutation",
  );
  const securityEventAppendOnly =
    securityEventAppendOnlyFunction !== "" &&
    /IF\s+TG_OP\s*=\s*['"]UPDATE['"]\s+THEN\s+RAISE\s+EXCEPTION[\s\S]*?auth_security_event_append_only[\s\S]*?END\s+IF/i.test(
      securityEventAppendOnlyFunction,
    ) &&
    /IF\s+TG_OP\s*=\s*['"]DELETE['"]\s+THEN\s+RAISE\s+EXCEPTION[\s\S]*?auth_security_event_append_only[\s\S]*?END\s+IF/i.test(
      securityEventAppendOnlyFunction,
    ) &&
    /RAISE\s+EXCEPTION/i.test(securityEventAppendOnlyFunction) &&
    /CREATE\s+TRIGGER\s+auth_security_event_append_only[\s\S]*BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+auth_security_event/i.test(
      sql,
    );
  const securityEventTenantPolicy =
    /ALTER\s+TABLE\s+auth_security_event\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_security_event\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_security_event[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"]/i.test(
      sql,
    );
  const securityEventIndexes =
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*created_at\s+DESC/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*event_name/i.test(sql) &&
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*actor_id/i.test(sql) &&
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*tenant_id/i.test(sql) &&
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*action_key/i.test(sql) &&
    /CREATE\s+INDEX[\s\S]*auth_security_event[\s\S]*case_id/i.test(sql);
  const securityEventFields =
    /event_id\s+UUID\s+PRIMARY\s+KEY/i.test(securityEventDefinition) &&
    /schema_version\s+TEXT\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /event_name\s+TEXT\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /tenant_id\s+UUID/i.test(securityEventDefinition) &&
    /actor_id\s+UUID/i.test(securityEventDefinition) &&
    /session_id\s+TEXT/i.test(securityEventDefinition) &&
    /device_binding_id\s+UUID/i.test(securityEventDefinition) &&
    /phone_hmac\s+BYTEA/i.test(securityEventDefinition) &&
    /ip_hash\s+BYTEA/i.test(securityEventDefinition) &&
    /action_key\s+TEXT/i.test(securityEventDefinition) &&
    /target_hash\s+TEXT/i.test(securityEventDefinition) &&
    /case_id\s+UUID/i.test(securityEventDefinition) &&
    /request_id\s+UUID\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /idempotency_record_ref_hash\s+BYTEA/i.test(securityEventDefinition) &&
    /result\s+TEXT\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /reason_code\s+TEXT\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /risk_level\s+TEXT\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /safe_payload\s+JSONB\s+NOT\s+NULL/i.test(securityEventDefinition) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(securityEventDefinition);
  const securityEventPayloadTextFunction = functionDefinition(
    sql,
    "auth_security_event_payload_text_is_safe",
  );
  const securityEventPayloadKeyFunction = functionDefinition(
    sql,
    "auth_security_event_payload_key_is_safe",
  );
  const securityEventCodeLikeFunction = functionDefinition(
    sql,
    "auth_security_event_payload_key_is_code_like",
  );
  const securityEventSafePayloadFunction = functionDefinition(
    sql,
    "auth_security_event_safe_payload_is_safe",
  );
  const securityEventSafePayloadDBEnforcement =
    securityEventPayloadTextFunction !== "" &&
    securityEventPayloadKeyFunction !== "" &&
    securityEventCodeLikeFunction !== "" &&
    securityEventSafePayloadFunction !== "" &&
    /bearer/i.test(securityEventPayloadTextFunction) &&
    /set-cookie/i.test(securityEventPayloadTextFunction) &&
    /regexp_replace\s*\(\s*value\s*,\s*['"]\[\\s\(\)\.-\]['"]/i.test(
      securityEventPayloadTextFunction,
    ) &&
    /mozilla/i.test(securityEventPayloadTextFunction) &&
    /raw_key\s+IN\s*\(\s*['"]phone_hmac['"]\s*,\s*['"]ip_hash['"]\s*,\s*['"]idempotency_record_ref_hash['"]\s*\)/i.test(
      securityEventPayloadKeyFunction,
    ) &&
    [
      "token",
      "raw_token",
      "refresh_token",
      "bearer_token",
      "session_token",
      "client_token",
    ].every((token) => securityEventPayloadKeyFunction.includes(token)) &&
    [
      "provider_secret",
      "private_key",
      "provider_payload",
      "providersecret",
      "privatekey",
      "providerpayload",
    ].every((token) => securityEventPayloadKeyFunction.includes(token)) &&
    ["raw_phone", "phone_number", "raw_ip", "ip_address"].every((token) =>
      securityEventPayloadKeyFunction.includes(token),
    ) &&
    [
      "raw_user_agent",
      "request_user_agent",
      "user_agent",
      "full_user_agent",
    ].every((token) => securityEventPayloadKeyFunction.includes(token)) &&
    [
      "api_key",
      "auth_key",
      "authkey",
      "apikey",
      "secret",
      "provider_api_key",
    ].every((token) => securityEventPayloadKeyFunction.includes(token)) &&
    [
      "otpcode",
      "one_time_password",
      "totp",
      "totp_uri",
      "webauthn",
      "client_data_json",
      "attestation_object",
      "authenticator_data",
      "rawrequestbody",
      "rawresponsebody",
    ].every((token) => securityEventPayloadKeyFunction.includes(token)) &&
    /\(\^\|_\)\(code\|pin\)\(\$\|_\)/i.test(securityEventCodeLikeFunction) &&
    /jsonb_each/i.test(securityEventSafePayloadFunction) &&
    /jsonb_array_elements/i.test(securityEventSafePayloadFunction) &&
    /NOT\s+EXISTS/i.test(securityEventSafePayloadFunction) &&
    /auth_security_event_payload_key_is_safe\s*\(\s*key\s*\)/i.test(
      securityEventSafePayloadFunction,
    ) &&
    /auth_security_event_payload_key_is_code_like\s*\(\s*key\s*\)/i.test(
      securityEventSafePayloadFunction,
    ) &&
    /auth_security_event_payload_text_is_safe\s*\(\s*value\s*#>>\s*['"]\{\}['"]\s*\)/i.test(
      securityEventSafePayloadFunction,
    ) &&
    /auth_security_event_safe_payload_safe_check[\s\S]*auth_security_event_safe_payload_is_safe\s*\(\s*safe_payload\s*\)/i.test(
      sql,
    );
  const securityEventConstraints =
    /schema_version\s*=\s*['"]auth-security-event-v1['"]/i.test(
      securityEventDefinition,
    ) &&
    v2026AuthSecurityEventNames.every((name) =>
      quotedLiteralRegex(name).test(securityEventDefinition),
    ) &&
    /octet_length\s*\(\s*phone_hmac\s*\)\s*=\s*32/i.test(
      securityEventDefinition,
    ) &&
    /phone_hmac\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      securityEventDefinition,
    ) &&
    /octet_length\s*\(\s*ip_hash\s*\)\s*=\s*32/i.test(
      securityEventDefinition,
    ) &&
    /ip_hash\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      securityEventDefinition,
    ) &&
    /octet_length\s*\(\s*idempotency_record_ref_hash\s*\)\s*=\s*32/i.test(
      securityEventDefinition,
    ) &&
    /idempotency_record_ref_hash\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      securityEventDefinition,
    ) &&
    /reason_code[\s\S]*audit_write_failed[\s\S]*same_actor_denied[\s\S]*kms_unavailable/i.test(
      securityEventDefinition,
    ) &&
    /result[\s\S]*requested[\s\S]*accepted[\s\S]*denied[\s\S]*rolled_back[\s\S]*sent/i.test(
      securityEventDefinition,
    ) &&
    /risk_level[\s\S]*none[\s\S]*low[\s\S]*medium[\s\S]*high[\s\S]*critical/i.test(
      securityEventDefinition,
    ) &&
    /jsonb_typeof\s*\(\s*safe_payload\s*\)\s*=\s*['"]object['"]/i.test(sql) &&
    securityEventSafePayloadDBEnforcement;
  checks.push(
    check(
      securityEventDefinition !== "" &&
        securityEventFields &&
        securityEventConstraints &&
        securityEventAppendOnly &&
        securityEventTenantPolicy &&
        securityEventIndexes,
      "DRIFT-DB-V2-026-AUTH-SECURITY-EVENT",
      "V2-026 auth_security_event is schema-versioned, safe-only, append-only, indexed for audit lookup, and protected by forced tenant RLS.",
      "Add the V2-026 auth_security_event safe-field table, schema-version/event constraints, append-only trigger, tenant RLS policy, and audit lookup indexes.",
      [
        v2026AuthMigrationPath,
        v2026AuthSecurityEventMigrationPath,
        v2026AuthSecurityEventRepairMigrationPath,
      ],
    ),
  );

  const missingV2026PhoneTables = v2026PhoneTables.filter(
    (table) =>
      !new RegExp(
        `CREATE\\s+TABLE\\s+(IF\\s+NOT\\s+EXISTS\\s+)?${table}\\b`,
        "i",
      ).test(sql),
  );
  const proofSendConstraints =
    /kratos_flow_ref_hash\s+BYTEA/i.test(proofSendDefinition) &&
    /tenant_id\s+UUID/i.test(proofSendDefinition) &&
    /actor_id\s+UUID/i.test(proofSendDefinition) &&
    /phone_hmac\s+BYTEA\s+NOT\s+NULL/i.test(proofSendDefinition) &&
    /provider_message_ref_hash\s+BYTEA/i.test(proofSendDefinition) &&
    /risk_decision_id\s+UUID\s+NOT\s+NULL/i.test(proofSendDefinition) &&
    /octet_length\s*\(\s*kratos_flow_ref_hash\s*\)\s*=\s*32/i.test(
      proofSendDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_proof_send_decision_kratos_flow_hash_len_check",
    ) &&
    /octet_length\s*\(\s*phone_hmac\s*\)\s*=\s*32/i.test(proofSendDefinition) &&
    /phone_hmac\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      proofSendDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_proof_send_decision_phone_hmac_len_check",
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_proof_send_decision_phone_hmac_nonzero_check",
    ) &&
    /octet_length\s*\(\s*provider_message_ref_hash\s*\)\s*=\s*32/i.test(
      proofSendDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_proof_send_decision_provider_ref_hash_len_check",
    ) &&
    /purpose[\s\S]*login[\s\S]*step_up[\s\S]*phone_change[\s\S]*account_recovery/i.test(
      proofSendDefinition,
    ) &&
    /channel[\s\S]*sms[\s\S]*whatsapp[\s\S]*none_suppressed[\s\S]*none_denied/i.test(
      proofSendDefinition,
    ) &&
    /status[\s\S]*created[\s\S]*queued[\s\S]*sent[\s\S]*suppressed[\s\S]*risk_denied[\s\S]*provider_unavailable[\s\S]*flow_completed[\s\S]*expired/i.test(
      proofSendDefinition,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_proof_send_decision[\s\S]*phone_hmac[\s\S]*purpose[\s\S]*created_at\s+DESC/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_proof_send_decision[\s\S]*phone_hmac[\s\S]*purpose[\s\S]*WHERE\s+status\s+IN\s*\(\s*['"]created['"]\s*,\s*['"]queued['"]\s*,\s*['"]sent['"]\s*\)/i.test(
      sql,
    );
  const phoneRiskConstraints =
    /phone_hmac\s+BYTEA\s+PRIMARY\s+KEY/i.test(phoneRiskDefinition) &&
    /risk_reasons\s+TEXT\[\]\s+NOT\s+NULL/i.test(phoneRiskDefinition) &&
    /octet_length\s*\(\s*phone_hmac\s*\)\s*=\s*32/i.test(phoneRiskDefinition) &&
    /phone_hmac\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      phoneRiskDefinition,
    ) &&
    /risk_reasons\s*<@\s*ARRAY[\s\S]*provider_timeout[\s\S]*provider_5xx[\s\S]*phone_blocklisted[\s\S]*dpdp_phone_lock[\s\S]*recycled_number_risk[\s\S]*provider_unknown[\s\S]*kms_unavailable/i.test(
      phoneRiskDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_phone_risk_phone_hmac_len_check",
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_phone_risk_phone_hmac_nonzero_check",
    ) &&
    constraintValidatedIfNotValid(sql, "auth_phone_risk_reason_codes_check") &&
    /risk_state[\s\S]*clear[\s\S]*manual_monitoring[\s\S]*recent_port[\s\S]*recycled_suspected[\s\S]*blocklisted[\s\S]*dpdp_phone_lock[\s\S]*provider_unknown[\s\S]*support_review[\s\S]*denied/i.test(
      phoneRiskDefinition,
    ) &&
    /source[\s\S]*msg91_hlr[\s\S]*manual[\s\S]*support_recovery[\s\S]*dpdp_erasure_pipeline[\s\S]*fraud_signal[\s\S]*phone_change[\s\S]*provider_outage/i.test(
      phoneRiskDefinition,
    ) &&
    /effective_until\s+TIMESTAMPTZ/i.test(phoneRiskDefinition) &&
    /last_checked_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(phoneRiskDefinition) &&
    /CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+prevent_auth_phone_risk_locked_lowering/i.test(
      sql,
    ) &&
    /CREATE\s+TRIGGER\s+auth_phone_risk_prevent_locked_lowering[\s\S]*BEFORE\s+UPDATE\s+OF\s+risk_state\s+ON\s+auth_phone_risk/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_phone_risk[\s\S]*risk_state[\s\S]*effective_until/i.test(
      sql,
    );
  const phoneBlocklistConstraints =
    /phone_hmac\s+BYTEA\s+PRIMARY\s+KEY/i.test(phoneBlocklistDefinition) &&
    /reason[\s\S]*fraud[\s\S]*abuse[\s\S]*chargeback[\s\S]*dpdp_erasure[\s\S]*manual_security[\s\S]*recycled_number/i.test(
      phoneBlocklistDefinition,
    ) &&
    /octet_length\s*\(\s*phone_hmac\s*\)\s*=\s*32/i.test(
      phoneBlocklistDefinition,
    ) &&
    /phone_hmac\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      phoneBlocklistDefinition,
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_phone_blocklist_phone_hmac_len_check",
    ) &&
    constraintValidatedIfNotValid(
      sql,
      "auth_phone_blocklist_phone_hmac_nonzero_check",
    ) &&
    /blocked_by_actor_id\s+UUID/i.test(phoneBlocklistDefinition) &&
    /case_id\s+UUID/i.test(phoneBlocklistDefinition) &&
    /blocked_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(phoneBlocklistDefinition) &&
    /expires_at\s+TIMESTAMPTZ/i.test(phoneBlocklistDefinition) &&
    /reason\s+<>\s+['"]manual_security['"][\s\S]*blocked_by_actor_id\s+IS\s+NOT\s+NULL[\s\S]*case_id\s+IS\s+NOT\s+NULL/i.test(
      phoneBlocklistDefinition,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_phone_blocklist[\s\S]*expires_at[\s\S]*WHERE\s+expires_at\s+IS\s+NOT\s+NULL/i.test(
      sql,
    );
  checks.push(
    check(
      missingV2026PhoneTables.length === 0 &&
        proofSendConstraints &&
        phoneRiskConstraints &&
        phoneBlocklistConstraints,
      "DRIFT-DB-V2-026-PHONE-RISK-TABLES",
      "V2-026 proof-send decision, phone risk, and phone blocklist tables are present with safe enum and lookup constraints.",
      `Add missing V2-026 phone risk tables or constraints: ${missingV2026PhoneTables.join(", ")}.`,
      [
        v2026PhoneRiskMigrationPath,
        v2026PhoneDigestMigrationPath,
        v2026ProductionGuardMigrationPath,
      ],
    ),
  );

  const proofSendTenantPolicy =
    /ALTER\s+TABLE\s+auth_proof_send_decision\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_proof_send_decision\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_proof_send_decision[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"]/i.test(
      sql,
    );
  checks.push(
    check(
      /tenant_id\s+UUID/i.test(proofSendDefinition) && proofSendTenantPolicy,
      "DRIFT-DB-V2-026-PROOF-SEND-RLS",
      "V2-026 proof-send decisions are protected by forced tenant RLS.",
      "Add forced tenant RLS policy to auth_proof_send_decision.",
      [v2026PhoneRiskMigrationPath],
    ),
  );

  const stepUpActionFields =
    /action_key\s+TEXT\s+PRIMARY\s+KEY/i.test(stepUpActionDefinition) &&
    /owner_spec_id\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /capability\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /allowed_actor_types\s+TEXT\[\]\s+NOT\s+NULL/i.test(
      stepUpActionDefinition,
    ) &&
    /proof_policy\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /ttl_seconds\s+INTEGER\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /target_binding\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /two_person_policy\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /route_patterns\s+TEXT\[\]\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /audit_event\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /enabled\s+BOOLEAN\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /enforcement_mode\s+TEXT\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /registry_version\s+INTEGER\s+NOT\s+NULL/i.test(stepUpActionDefinition) &&
    /disabled_at\s+TIMESTAMPTZ/i.test(stepUpActionDefinition) &&
    /disabled_reason\s+TEXT/i.test(stepUpActionDefinition) &&
    /disabled_by_actor_id\s+UUID/i.test(stepUpActionDefinition);
  const stepUpActionConstraints =
    /proof_policy[\s\S]*customer_otp_device[\s\S]*customer_old_and_new_phone_device[\s\S]*staff_totp_or_webauthn[\s\S]*staff_strong_plus_two_person[\s\S]*customer_or_staff_strong/i.test(
      stepUpActionDefinition,
    ) &&
    /target_binding[\s\S]*none[\s\S]*actor[\s\S]*tenant[\s\S]*resource[\s\S]*case/i.test(
      stepUpActionDefinition,
    ) &&
    /two_person_policy[\s\S]*not_required[\s\S]*required[\s\S]*conditional_by_payload/i.test(
      stepUpActionDefinition,
    ) &&
    /enforcement_mode[\s\S]*shadow[\s\S]*enforce[\s\S]*disabled/i.test(
      stepUpActionDefinition,
    ) &&
    /ttl_seconds\s+BETWEEN\s+60\s+AND\s+300/i.test(stepUpActionDefinition) &&
    /registry_version\s+>=\s+1/i.test(stepUpActionDefinition) &&
    /array_length\s*\(\s*route_patterns\s*,\s*1\s*\)/i.test(
      stepUpActionDefinition,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_step_up_action[\s\S]*registry_version/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_step_up_action[\s\S]*USING\s+GIN\s*\(\s*route_patterns\s*\)/i.test(
      sql,
    );
  checks.push(
    check(
      stepUpActionDefinition !== "" &&
        stepUpActionFields &&
        stepUpActionConstraints,
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SCHEMA",
      "V2-026 auth_step_up_action has the canonical registry fields, policy constraints, TTL bounds, route lookup, and registry version indexes.",
      "Add the V2-026 auth_step_up_action table with canonical policy constraints, route patterns, TTL bounds, enforcement modes, disabled metadata, and lookup indexes.",
      [v2026AuthMigrationPath],
    ),
  );

  const stepUpChallengeFields =
    /id\s+UUID\s+PRIMARY\s+KEY/i.test(stepUpChallengeDefinition) &&
    /action_key\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /capability\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /registry_version\s+INTEGER\s+NOT\s+NULL/i.test(
      stepUpChallengeDefinition,
    ) &&
    /tenant_id\s+UUID/i.test(stepUpChallengeDefinition) &&
    /actor_id\s+UUID\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /session_id\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /device_binding_id\s+UUID/i.test(stepUpChallengeDefinition) &&
    /target_type\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /target_id\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /target_hash\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /case_id\s+UUID/i.test(stepUpChallengeDefinition) &&
    /risk_decision_id\s+UUID\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /challenge_nonce_hash\s+TEXT\s+NOT\s+NULL/i.test(
      stepUpChallengeDefinition,
    ) &&
    /nonce_version\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /proof_method\s+TEXT/i.test(stepUpChallengeDefinition) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /expires_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(stepUpChallengeDefinition) &&
    /proof_verified_at\s+TIMESTAMPTZ/i.test(stepUpChallengeDefinition) &&
    /proof_attempt_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(
      stepUpChallengeDefinition,
    );
  const stepUpChallengeConstraints =
    /target_hash\s*~\s*['"]\^v1:/i.test(stepUpChallengeDefinition) &&
    /challenge_nonce_hash\s*~\s*['"]\^v1:/i.test(stepUpChallengeDefinition) &&
    /nonce_version\s*=\s*['"]step-up-nonce-v1['"]/i.test(
      stepUpChallengeDefinition,
    ) &&
    /proof_method[\s\S]*otp[\s\S]*totp[\s\S]*webauthn[\s\S]*passkey[\s\S]*two_person/i.test(
      stepUpChallengeDefinition,
    ) &&
    /status[\s\S]*created[\s\S]*proof_pending[\s\S]*proof_verified[\s\S]*token_issued[\s\S]*consumed[\s\S]*expired[\s\S]*denied[\s\S]*cancelled/i.test(
      stepUpChallengeDefinition,
    ) &&
    /expires_at\s*>\s*created_at/i.test(stepUpChallengeDefinition) &&
    /proof_attempt_count\s+BETWEEN\s+0\s+AND\s+5/i.test(
      stepUpChallengeDefinition,
    ) &&
    !/\braw_nonce\b|\bnonce\s+TEXT\b/i.test(
      stripSQLLiterals(stepUpChallengeDefinition),
    );
  const stepUpChallengeIndexes =
    /CREATE\s+INDEX[\s\S]*auth_step_up_challenge_actor_action_created_idx[\s\S]*auth_step_up_challenge[\s\S]*actor_id[\s\S]*action_key[\s\S]*created_at\s+DESC/i.test(
      sql,
    ) &&
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_step_up_challenge_active_unique_idx[\s\S]*ON\s+auth_step_up_challenge\s*\(\s*session_id\s*,\s*action_key\s*,\s*target_hash\s*\)[\s\S]*WHERE\s+status\s+IN\s*\(\s*['"]created['"]\s*,\s*['"]proof_pending['"]\s*,\s*['"]proof_verified['"]\s*,\s*['"]token_issued['"]\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_step_up_challenge_target_hash_idx[\s\S]*auth_step_up_challenge[\s\S]*target_hash/i.test(
      sql,
    );
  const stepUpChallengeTenantPolicy =
    /ALTER\s+TABLE\s+auth_step_up_challenge\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_step_up_challenge\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_step_up_challenge[\s\S]*current_setting\s*\(\s*['"]app\.tenant_id['"]/i.test(
      sql,
    );
  checks.push(
    check(
      stepUpChallengeDefinition !== "" &&
        stepUpChallengeFields &&
        stepUpChallengeConstraints &&
        stepUpChallengeIndexes &&
        stepUpChallengeTenantPolicy,
      "DRIFT-DB-V2-026-STEP-UP-CHALLENGE-SCHEMA",
      "V2-026 auth_step_up_challenge stores hashed nonce/target state, enforces one active challenge per session/action/target, and has forced tenant RLS.",
      "Add the V2-026 auth_step_up_challenge table with hashed nonce storage, active challenge unique index, status/expiry constraints, lookup indexes, and forced tenant RLS.",
      [v2026AuthMigrationPath],
    ),
  );

  const twoPersonApprovalFields =
    /request_id\s+UUID\s+PRIMARY\s+KEY/i.test(twoPersonApprovalDefinition) &&
    /action_key\s+TEXT\s+NOT\s+NULL/i.test(twoPersonApprovalDefinition) &&
    /target_hash\s+TEXT\s+NOT\s+NULL/i.test(twoPersonApprovalDefinition) &&
    /tenant_id\s+UUID/i.test(twoPersonApprovalDefinition) &&
    /case_id\s+UUID/i.test(twoPersonApprovalDefinition) &&
    /requester_actor_id\s+UUID\s+NOT\s+NULL/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_session_id\s+TEXT\s+NOT\s+NULL/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_device_binding_id\s+UUID\s+NOT\s+NULL/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /approver_actor_id\s+UUID/i.test(twoPersonApprovalDefinition) &&
    /approver_session_id\s+TEXT/i.test(twoPersonApprovalDefinition) &&
    /approver_device_binding_id\s+UUID/i.test(twoPersonApprovalDefinition) &&
    /requester_step_up_token_jti_hash\s+BYTEA\s+NOT\s+NULL\s+REFERENCES\s+auth_step_up_token\s*\(\s*jti_hash\s*\)/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /approver_step_up_token_jti_hash\s+BYTEA\s+REFERENCES\s+auth_step_up_token\s*\(\s*jti_hash\s*\)/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(twoPersonApprovalDefinition) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /expires_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /approved_at\s+TIMESTAMPTZ/i.test(twoPersonApprovalDefinition) &&
    /executed_at\s+TIMESTAMPTZ/i.test(twoPersonApprovalDefinition) &&
    /reason_code\s+TEXT\s+NOT\s+NULL/i.test(twoPersonApprovalDefinition);
  const twoPersonApprovalConstraints =
    /status[\s\S]*requested[\s\S]*pending_approval[\s\S]*approved[\s\S]*rejected[\s\S]*expired[\s\S]*cancelled[\s\S]*executed/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /octet_length\s*\(\s*requester_step_up_token_jti_hash\s*\)\s*=\s*32/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /octet_length\s*\(\s*approver_step_up_token_jti_hash\s*\)\s*=\s*32/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /expires_at\s*>\s*created_at/i.test(twoPersonApprovalDefinition) &&
    /expires_at\s*<=\s*created_at\s*\+\s*INTERVAL\s+['"]15 minutes['"]/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_step_up_token_jti_hash\s*<>\s*approver_step_up_token_jti_hash/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_actor_id\s*<>\s*approver_actor_id/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_session_id\s*<>\s*approver_session_id/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /requester_device_binding_id\s*<>\s*approver_device_binding_id/i.test(
      twoPersonApprovalDefinition,
    ) &&
    /reason_code[\s\S]*same_actor_denied[\s\S]*two_person_required/i.test(
      twoPersonApprovalDefinition,
    );
  const twoPersonApprovalIndexes =
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_two_person_approval_active_unique_idx[\s\S]*ON\s+auth_two_person_approval\s*\(\s*action_key\s*,\s*target_hash\s*,\s*requester_actor_id\s*\)[\s\S]*WHERE\s+status\s+IN\s*\(\s*['"]requested['"]\s*,\s*['"]pending_approval['"]\s*,\s*['"]approved['"]\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_two_person_requester_token_unique_idx[\s\S]*ON\s+auth_two_person_approval\s*\(\s*requester_step_up_token_jti_hash\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+UNIQUE\s+INDEX[\s\S]*auth_two_person_approver_token_unique_idx[\s\S]*ON\s+auth_two_person_approval\s*\(\s*approver_step_up_token_jti_hash\s*\)[\s\S]*WHERE\s+approver_step_up_token_jti_hash\s+IS\s+NOT\s+NULL/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_two_person_approval_target_idx[\s\S]*auth_two_person_approval[\s\S]*action_key[\s\S]*target_hash[\s\S]*status[\s\S]*expires_at/i.test(
      sql,
    );
  const twoPersonProofUse =
    twoPersonProofUseDefinition !== "" &&
    /proof_jti_hash\s+BYTEA\s+PRIMARY\s+KEY\s+REFERENCES\s+auth_step_up_token\s*\(\s*jti_hash\s*\)/i.test(
      twoPersonProofUseDefinition,
    ) &&
    /request_id\s+UUID\s+NOT\s+NULL\s+REFERENCES\s+auth_two_person_approval\s*\(\s*request_id\s*\)\s+ON\s+DELETE\s+CASCADE/i.test(
      twoPersonProofUseDefinition,
    ) &&
    /proof_role\s+TEXT\s+NOT\s+NULL/i.test(twoPersonProofUseDefinition) &&
    /proof_role[\s\S]*requester[\s\S]*approver/i.test(
      twoPersonProofUseDefinition,
    ) &&
    /ALTER\s+TABLE\s+auth_two_person_approval_proof_use\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_two_person_approval_proof_use\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+OR\s+REPLACE\s+FUNCTION\s+sync_auth_two_person_approval_proof_use/i.test(
      sql,
    ) &&
    /DELETE\s+FROM\s+auth_two_person_approval_proof_use[\s\S]*request_id\s*=\s*NEW\.request_id/i.test(
      sql,
    ) &&
    /INSERT\s+INTO\s+auth_two_person_approval_proof_use[\s\S]*NEW\.requester_step_up_token_jti_hash[\s\S]*['"]requester['"]/i.test(
      sql,
    ) &&
    /INSERT\s+INTO\s+auth_two_person_approval_proof_use[\s\S]*NEW\.approver_step_up_token_jti_hash[\s\S]*['"]approver['"]/i.test(
      sql,
    ) &&
    /CREATE\s+TRIGGER\s+auth_two_person_approval_proof_use_sync_trigger[\s\S]*AFTER\s+INSERT\s+OR\s+UPDATE\s+OF\s+requester_step_up_token_jti_hash\s*,\s*approver_step_up_token_jti_hash\s*,\s*tenant_id\s*,\s*case_id\s+ON\s+auth_two_person_approval/i.test(
      sql,
    );
  const twoPersonScopeGuardFunction = functionDefinition(
    sql,
    "auth_two_person_approval_scope_guard",
  );
  const twoPersonScopeVisibleFunction = functionDefinition(
    sql,
    "auth_two_person_approval_scope_visible",
  );
  const twoPersonApprovalScopeGuard =
    twoPersonScopeGuardFunction !== "" &&
    /target_binding/i.test(twoPersonScopeGuardFunction) &&
    /binding\s*=\s*['"]tenant['"][\s\S]*NEW\.tenant_id\s+IS\s+NULL[\s\S]*RAISE\s+EXCEPTION/i.test(
      twoPersonScopeGuardFunction,
    ) &&
    /binding\s*=\s*['"]case['"][\s\S]*NEW\.case_id\s+IS\s+NULL[\s\S]*RAISE\s+EXCEPTION/i.test(
      twoPersonScopeGuardFunction,
    ) &&
    /CREATE\s+TRIGGER\s+auth_two_person_approval_scope_guard_trigger[\s\S]*BEFORE\s+INSERT\s+OR\s+UPDATE\s+OF\s+action_key\s*,\s*tenant_id\s*,\s*case_id\s+ON\s+auth_two_person_approval/i.test(
      sql,
    );
  const twoPersonApprovalTenantPolicy =
    /ALTER\s+TABLE\s+auth_two_person_approval\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_two_person_approval\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    twoPersonScopeVisibleFunction !== "" &&
    /auth_actor_capability[\s\S]*source\s*=\s*['"]support_case['"][\s\S]*case_id\s*=\s*row_case_id/i.test(
      twoPersonScopeVisibleFunction,
    ) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]/i.test(
      twoPersonScopeVisibleFunction,
    ) &&
    /CREATE\s+POLICY\s+auth_two_person_approval[\s\S]*auth_two_person_approval_scope_visible\s*\(\s*tenant_id\s*,\s*case_id\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_two_person_approval_proof_use[\s\S]*auth_two_person_approval_scope_visible\s*\(\s*tenant_id\s*,\s*case_id\s*\)/i.test(
      sql,
    );
  checks.push(
    check(
      twoPersonApprovalDefinition !== "" &&
        twoPersonApprovalFields &&
        twoPersonApprovalConstraints &&
        twoPersonApprovalIndexes &&
        twoPersonProofUse &&
        twoPersonApprovalScopeGuard &&
        twoPersonApprovalTenantPolicy,
      "DRIFT-DB-V2-026-TWO-PERSON-APPROVAL",
      "V2-026 auth_two_person_approval stores bounded approval lifecycle state with proof-token binding, global proof-use enforcement, target-scope guard, active uniqueness, and case-aware forced RLS.",
      "Add the V2-026 auth_two_person_approval table plus proof-use table/trigger with requester/approver proof-token foreign keys, 15-minute TTL, target-scope guard, active uniqueness, distinct approver constraints, indexes, and case-aware forced RLS.",
      [v2026AuthMigrationPath],
    ),
  );

  const supportRecoveryFields =
    /case_id\s+UUID\s+PRIMARY\s+KEY/i.test(supportRecoveryCaseDefinition) &&
    /phone_hmac\s+BYTEA\s+NOT\s+NULL/i.test(supportRecoveryCaseDefinition) &&
    /target_actor_id\s+UUID\s+REFERENCES\s+auth_actor_identity\s*\(\s*actor_id\s*\)/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /risk_state_before\s+TEXT\s+NOT\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /risk_state_after\s+TEXT\s+NOT\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /requester_actor_id\s+UUID\s+REFERENCES\s+auth_actor_identity\s*\(\s*actor_id\s*\)/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /approver_actor_id\s+UUID\s+REFERENCES\s+auth_actor_identity\s*\(\s*actor_id\s*\)/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(supportRecoveryCaseDefinition) &&
    /evidence_refs\s+TEXT\[\]\s+NOT\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /expires_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /approved_at\s+TIMESTAMPTZ/i.test(supportRecoveryCaseDefinition) &&
    /executed_at\s+TIMESTAMPTZ/i.test(supportRecoveryCaseDefinition) &&
    /rolled_back_at\s+TIMESTAMPTZ/i.test(supportRecoveryCaseDefinition) &&
    /rollback_reason\s+TEXT/i.test(supportRecoveryCaseDefinition);
  const supportRecoveryConstraints =
    /octet_length\s*\(\s*phone_hmac\s*\)\s*=\s*32/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /phone_hmac\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /status[\s\S]*opened[\s\S]*awaiting_evidence[\s\S]*pending_second_approval[\s\S]*approved[\s\S]*executed[\s\S]*denied[\s\S]*rolled_back[\s\S]*expired/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /risk_state_before[\s\S]*support_review[\s\S]*recent_port[\s\S]*recycled_suspected[\s\S]*blocklisted[\s\S]*dpdp_phone_lock[\s\S]*denied/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /risk_state_after[\s\S]*clear[\s\S]*manual_monitoring[\s\S]*recent_port[\s\S]*recycled_suspected[\s\S]*blocklisted[\s\S]*dpdp_phone_lock[\s\S]*denied/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /approver_actor_id\s+IS\s+NULL[\s\S]*requester_actor_id\s+IS\s+NULL[\s\S]*approver_actor_id\s*<>\s*requester_actor_id/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /expires_at\s*>\s*created_at/i.test(supportRecoveryCaseDefinition) &&
    /expires_at\s*<=\s*created_at\s*\+\s*INTERVAL\s+['"]24 hours['"]/i.test(
      supportRecoveryCaseDefinition,
    ) &&
    /array_position\s*\(\s*evidence_refs\s*,\s*['"]{0,1}['"]{0,1}\s*\)\s+IS\s+NULL/i.test(
      supportRecoveryCaseDefinition,
    );
  const supportRecoveryIndexes =
    /CREATE\s+INDEX[\s\S]*auth_support_recovery_case_phone_idx[\s\S]*auth_support_recovery_case[\s\S]*phone_hmac/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_support_recovery_case_target_actor_idx[\s\S]*auth_support_recovery_case[\s\S]*target_actor_id/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*auth_support_recovery_case_status_expires_idx[\s\S]*auth_support_recovery_case[\s\S]*status[\s\S]*expires_at/i.test(
      sql,
    );
  const supportRecoveryRLS =
    /ALTER\s+TABLE\s+auth_support_recovery_case\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+auth_support_recovery_case\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+POLICY\s+auth_support_recovery_case[\s\S]*auth_two_person_approval_scope_visible\s*\(\s*NULL\s*,\s*case_id\s*\)/i.test(
      sql,
    );
  checks.push(
    check(
      supportRecoveryCaseDefinition !== "" &&
        supportRecoveryFields &&
        supportRecoveryConstraints &&
        supportRecoveryIndexes &&
        supportRecoveryRLS,
      "DRIFT-DB-V2-026-SUPPORT-RECOVERY-CASE",
      "V2-026 auth_support_recovery_case stores bounded risk-unlock cases with safe evidence references, indexes, 24h expiry, distinct approver constraints, and case-aware forced RLS.",
      "Add the V2-026 auth_support_recovery_case table with case/phone/risk/status/evidence/timestamp fields, 24h expiry, distinct approver constraint, support-recovery indexes, and forced case-aware RLS.",
      [v2026AuthMigrationPath],
    ),
  );

  const stepUpSeedSQL = stepUpActionInsertSQL(sql);
  const seededStepUpKeys = stepUpActionSeedKeys(sql);
  const importControlRoomSeedSQL = stripSQLComments(
    stripGooseDownSections(v2026ImportControlRoomPermissionsMigrationSQL),
  );
  const hasImportControlRoomPermissionsMigration =
    v2026ImportControlRoomPermissionsMigrationSQL.trim() !== "";
  const expectedVersionedStepUpActions =
    hasImportControlRoomPermissionsMigration
      ? [
          ...v2026StepUpActions,
          ...v2026ImportControlRoomStepUpActions,
        ]
      : v2026StepUpActions;
  const expectedStepUpKeys = expectedVersionedStepUpActions.map(
    (action) => action.actionKey,
  );
  const acceptedAdditiveStepUpKeys = [];
  if (
    v2029ActionRegistrySeedIsExact(
      stripSQLComments(stripGooseDownSections(v2029UploadMigrationSQL)),
    )
  ) {
    acceptedAdditiveStepUpKeys.push("v2_029_upload_support_case_bind");
  }
  if (
    v2029ActionRegistrySeedIsExact(
      stripSQLComments(stripGooseDownSections(v2029UploadMaintenanceMigrationSQL)),
    )
  ) {
    acceptedAdditiveStepUpKeys.push("v2_029_upload_disaster_restore");
  }
  const missingStepUpRows = expectedStepUpKeys.filter(
    (key) => !seededStepUpKeys.includes(key),
  );
  const extraStepUpRows = seededStepUpKeys.filter(
    (key) =>
      !expectedStepUpKeys.includes(key) &&
      !acceptedAdditiveStepUpKeys.includes(key),
  );
  const blockedStepUpRows = v2026BlockedStepUpActionKeys.filter((key) =>
    seededStepUpKeys.includes(key),
  );
  const exactStepUpRows = expectedVersionedStepUpActions.every((action) =>
    stepUpActionTupleRegex(action).test(stepUpSeedSQL),
  );
  const importControlRoomStepUpRowsAreExact =
    !hasImportControlRoomPermissionsMigration ||
    (exactStringSet(
      stepUpActionSeedKeys(importControlRoomSeedSQL),
      v2026ImportControlRoomStepUpActions.map((action) => action.actionKey),
    ) &&
      v2026ImportControlRoomStepUpActions.every((action) =>
        stepUpActionTupleRegex(action).test(importControlRoomSeedSQL),
      ));
  checks.push(
    check(
      stepUpSeedSQL !== "" &&
        missingStepUpRows.length === 0 &&
        extraStepUpRows.length === 0 &&
        blockedStepUpRows.length === 0 &&
        exactStepUpRows &&
        importControlRoomStepUpRowsAreExact &&
        !/\bphonepe\b/i.test(stepUpSeedSQL),
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
      "V2-026 initial step-up registry seed rows match the canonical action registry exactly and remain disabled shadow version 1.",
      `Fix V2-026 auth_step_up_action seeds: missing=${missingStepUpRows.join(",") || "none"} extra=${extraStepUpRows.join(",") || "none"} blocked=${blockedStepUpRows.join(",") || "none"}. Rows must have exact route patterns, TTLs, shadow mode, enabled=false, registry_version=1, and no legacy PhonePe naming.`,
      [
        v2026AuthMigrationPath,
        v2026ImportControlRoomPermissionsMigrationPath,
      ],
    ),
  );

  const actionEnforcementMigrationRequired =
    hasImportControlRoomPermissionsMigration;
  const actionEnforcementMigrationIsExact =
    !actionEnforcementMigrationRequired ||
    v2026ImportControlRoomActionEnforcementMigrationIsExact(
      v2026ImportControlRoomActionEnforcementMigrationSQL,
    );
  checks.push(
    check(
      actionEnforcementMigrationIsExact,
      "DRIFT-DB-V2-026-IMPORT-ACTION-ENFORCEMENT",
      "V2-026 import-control-room action enablement is guarded by one exact, forward-only migration that preconditions all six disabled-shadow rows and mutates only those rows to enforce while preserving generated registry version 1.",
      actionEnforcementMigrationRequired
        ? "Add the exact V2-026 import-control-room action-enforcement migration: require all six rows with canonical owner/capability/route facts, enabled=false, enforcement_mode=shadow, registry_version=1, and null disabled metadata; then atomically update only those six rows to enabled=true and enforcement_mode=enforce while preserving registry_version=1."
        : "",
      [
        v2026ImportControlRoomPermissionsMigrationPath,
        v2026ImportControlRoomActionEnforcementMigrationPath,
      ],
    ),
  );

  const rateLimitConfig = await readJsonIfExists(
    root,
    v2026RateLimitConfigPath,
  );
  const rateLimitConfigPolicies = Array.isArray(rateLimitConfig?.policies)
    ? rateLimitConfig.policies
    : [];
  const configuredRateLimitPolicies = new Map(
    rateLimitConfigPolicies
      .filter((policy) => typeof policy?.policy_key === "string")
      .map((policy) => [policy.policy_key, policy]),
  );
  const missingRateLimitPolicies = v2026RateLimitPolicies
    .filter((expected) => !configuredRateLimitPolicies.has(expected.policyKey))
    .map((expected) => expected.policyKey);
  const driftedRateLimitPolicies = v2026RateLimitPolicies
    .filter((expected) => {
      const policy = configuredRateLimitPolicies.get(expected.policyKey);
      return policy && !rateLimitPolicyMatches(policy, expected);
    })
    .map((expected) => expected.policyKey);
  const expectedRateLimitPolicyKeys = new Set(
    v2026RateLimitPolicies.map((expected) => expected.policyKey),
  );
  const rateLimitPolicyCandidateRows = rateLimitConfigPolicies.filter(
    (policy) =>
      isV2026AuthRateLimitPolicyCandidate(policy, expectedRateLimitPolicyKeys),
  );
  const duplicateRateLimitPolicies = duplicateValues(
    rateLimitPolicyCandidateRows
      .map((policy) => policy.policy_key)
      .filter((policyKey) => expectedRateLimitPolicyKeys.has(policyKey)),
  );
  const extraRateLimitPolicies = rateLimitPolicyCandidateRows
    .filter((policy) => !expectedRateLimitPolicyKeys.has(policy.policy_key))
    .map((policy) => policy.policy_key);
  checks.push(
    check(
      Boolean(rateLimitConfig) &&
        missingRateLimitPolicies.length === 0 &&
        driftedRateLimitPolicies.length === 0 &&
        extraRateLimitPolicies.length === 0 &&
        duplicateRateLimitPolicies.length === 0 &&
        rateLimitPolicyCandidateRows.length === v2026RateLimitPolicies.length,
      "DRIFT-DB-V2-026-RATE-LIMIT-POLICY",
      "V2-026 auth rate-limit policy config matches the normative Redis degradation table.",
      `Fix V2-026 auth rate-limit config: missing=${missingRateLimitPolicies.join(",") || "none"} drifted=${driftedRateLimitPolicies.join(",") || "none"} extra=${extraRateLimitPolicies.join(",") || "none"} duplicate=${duplicateRateLimitPolicies.join(",") || "none"}. Thresholds, windows, key templates, Redis-unavailable behavior, errors, retry caps, and staging drill rates must match the slice-9 plan exactly.`,
      [v2026RateLimitConfigPath, v2026RateLimitPlanPath],
    ),
  );

  const rateLimitCounterDefinition = tableDefinition(
    sql,
    "auth_rate_limit_counter",
  );
  const rateLimitCounterBucketIDs = sqlInLiteralValues(
    rateLimitCounterDefinition,
    "bucket_id",
  );
  const rateLimitCounterBucketValues = exactStringSet(
    rateLimitCounterBucketIDs,
    v2026RateLimitPolicies.map((expected) => expected.policyKey),
  );
  checks.push(
    check(
      rateLimitCounterDefinition !== "" &&
        /bucket_id\s+TEXT\s+NOT\s+NULL/i.test(rateLimitCounterDefinition) &&
        /bucket_key_hash\s+BYTEA\s+NOT\s+NULL/i.test(
          rateLimitCounterDefinition,
        ) &&
        /window_start\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
          rateLimitCounterDefinition,
        ) &&
        /window_seconds\s+INTEGER\s+NOT\s+NULL/i.test(
          rateLimitCounterDefinition,
        ) &&
        /count\s+INTEGER\s+NOT\s+NULL/i.test(rateLimitCounterDefinition) &&
        /reset_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(
          rateLimitCounterDefinition,
        ) &&
        /PRIMARY\s+KEY\s*\(\s*bucket_id\s*,\s*bucket_key_hash\s*,\s*window_start\s*\)/i.test(
          rateLimitCounterDefinition,
        ) &&
        /octet_length\s*\(\s*bucket_key_hash\s*\)\s*=\s*32/i.test(
          rateLimitCounterDefinition,
        ) &&
        /bucket_key_hash\s*<>\s*decode\s*\(\s*repeat\s*\(\s*['"]00['"]\s*,\s*32\s*\)\s*,\s*['"]hex['"]\s*\)/i.test(
          rateLimitCounterDefinition,
        ) &&
        /window_seconds\s*>\s*0/i.test(rateLimitCounterDefinition) &&
        /count\s*>=\s*1/i.test(rateLimitCounterDefinition) &&
        /reset_at\s*=\s*window_start\s*\+\s*\(\s*window_seconds\s*\*\s*interval\s+['"]1 second['"]\s*\)/i.test(
          rateLimitCounterDefinition,
        ) &&
        !unsafeRateLimitCounterColumnPattern().test(
          stripSQLLiterals(rateLimitCounterDefinition),
        ) &&
        rateLimitCounterBucketValues,
      "DRIFT-DB-V2-026-RATE-LIMIT-COUNTER",
      "V2-026 auth_rate_limit_counter stores only bucket IDs and 32-byte key hashes with exact bucket allowlist and window constraints.",
      "Add the V2-026 auth_rate_limit_counter table with exact bucket allowlist, hashed key storage, window/count constraints, and no raw key material.",
      [v2026RateLimitCounterMigrationPath, v2026RateLimitPlanPath],
    ),
  );

  checks.push(
    ...v2029UploadDatabaseChecks(
      v2029UploadMigrationSQL,
      v2029UploadQueriesSQL,
      sql,
      v2029RelatedMigrationsSQL,
      v2029SQLCArchitectureIsStrict,
      v2029VariantStorageMigrationSQL,
      v2029FreshProduceMigrationSQL,
    ),
  );
  checks.push(...v2024CatalogChecks(sql));
  checks.push(
    ...v2025CatalogImportChecks(
      v2025CatalogImportMigrationSQL,
      v2025WorkflowFoundationRepairMigrationSQL,
      v2025MigrationNames,
    ),
  );
  checks.push(...v2033SqlContractChecks(
    v2033ImportParserMigrations,
    v2033ImportParserQueries,
    v2033ImportParserContract,
  ));
  checks.push(...v2035MappingDatabaseChecks(
    v2035MappingMigrationSQL,
    v2035MappingQuerySQL,
    v2035MigrationNames,
  ));
  checks.push(...sourceTruthGuardrailEventChecks(sql));

  const unapprovedBypass = unapprovedBypassRLSStatements(sql);
  checks.push(
    check(
      unapprovedBypass.length === 0,
      "DRIFT-DB-BYPASSRLS",
      "No request/admin BYPASSRLS role appears without an approved aggregate marker.",
      `Remove unapproved BYPASSRLS role grants or scope them to approved platform aggregate roles: ${unapprovedBypass.join(" | ") || "none"}.`,
      [migrationDir],
    ),
  );

  if (process.env.ZAPNA_DB_GATE_LIVE_ROLE_CHECK === "1") {
    const liveRoleDSN =
      process.env.ZAPNA_TEST_DATABASE_URL || process.env.DATABASE_URL || "";
    if (liveRoleDSN === "") {
      checks.push(
        check(
          false,
          "DRIFT-DB-LIVE-BYPASSRLS-CHECK",
          "Live database role attributes are safe.",
          "ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1 was requested, but ZAPNA_TEST_DATABASE_URL or DATABASE_URL is not set; static migration checks ran, live external role verification is blocked.",
          [migrationDir],
        ),
      );
    } else {
      try {
        checks.push(
          evaluateLiveDatabaseRoleRows(await inspectLiveDatabaseRoles(liveRoleDSN)),
        );
      } catch (error) {
        checks.push(
          check(
            false,
            "DRIFT-DB-LIVE-BYPASSRLS-CHECK",
            "Live database role attributes are safe.",
            `ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1 could not verify live database roles: ${error.message}`,
            [migrationDir],
          ),
        );
      }
    }
  }

  return checks;
}

async function readMigrations(root) {
  let entries = [];
  try {
    entries = await readdir(join(root, migrationDir));
  } catch {
    return "";
  }
  const sqlFiles = entries.filter((entry) => entry.endsWith(".sql")).sort();
  const contents = await Promise.all(
    sqlFiles.map((entry) => readFile(join(root, migrationDir, entry), "utf8")),
  );
  return contents.join("\n\n");
}

async function readMigrationsMatching(root, predicate) {
  let entries = [];
  try {
    entries = await readdir(join(root, migrationDir));
  } catch {
    return "";
  }
  const sqlFiles = entries
    .filter((entry) => entry.endsWith(".sql") && predicate(entry))
    .sort();
  const contents = await Promise.all(
    sqlFiles.map((entry) => readFile(join(root, migrationDir, entry), "utf8")),
  );
  return contents.join("\n\n");
}

async function readMigrationNamesMatching(root, predicate) {
  try {
    return (await readdir(join(root, migrationDir)))
      .filter((entry) => entry.endsWith(".sql") && predicate(entry))
      .sort();
  } catch {
    return [];
  }
}

async function readJsonIfExists(root, path) {
  try {
    return JSON.parse(await readFile(join(root, path), "utf8"));
  } catch {
    return null;
  }
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch {
    return "";
  }
}

async function collectTenantTableDirectQueryFindings(root) {
  const files = [];
  for (const sourceRoot of tenantTableDirectQueryRoots) {
    files.push(...(await collectGoSourceFiles(root, sourceRoot)));
  }
  const findings = [];
  for (const file of files) {
    if (file.endsWith("_test.go")) {
      continue;
    }
    const source = await readTextIfExists(root, file);
    if (!tenantTableSQLCallPattern().test(source)) {
      continue;
    }
    if (tenantTableDirectQueryFileIsApproved(file, source)) {
      continue;
    }
    findings.push({ path: file });
  }
  return findings;
}

async function collectGoSourceFiles(root, relativeDir) {
  let entries = [];
  try {
    entries = await readdir(join(root, relativeDir), { withFileTypes: true });
  } catch {
    return [];
  }
  const files = [];
  for (const entry of entries) {
    const relativePath = `${relativeDir}/${entry.name}`;
    if (entry.isDirectory()) {
      files.push(...(await collectGoSourceFiles(root, relativePath)));
      continue;
    }
    if (entry.isFile() && entry.name.endsWith(".go")) {
      files.push(relativePath);
    }
  }
  return files;
}

function tenantTableSQLCallPattern() {
  const tablePattern = tenantTables.map(escapeRegExp).join("|");
  const tableAccessPattern = String.raw`(?:FROM|JOIN|UPDATE|INTO|DELETE\s+FROM)\s+(?:${tablePattern})\b`;
  return new RegExp(
    String.raw`\b(?:Exec|Query|QueryRow)\s*\([\s\S]*?(?:` +
      "`" +
      String.raw`[\s\S]*?\b${tableAccessPattern}[\s\S]*?` +
      "`" +
      String.raw`|"[^"\n]*\b${tableAccessPattern}[^"\n]*")`,
    "i",
  );
}

function tenantTableDirectQueryFileIsApproved(relativePath, source) {
  const normalizedPath = relativePath.replace(/\\/g, "/");
  if (!approvedTenantTableDirectQueryFiles.has(normalizedPath)) {
    return false;
  }
  if (normalizedPath === "services/core/internal/db/queries.go") {
    return true;
  }
  if (
    normalizedPath ===
    "services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go"
  ) {
    return /^\/\/ Code generated by sqlc\. DO NOT EDIT\.\r?$/m.test(source) &&
      /^\/\/ source: v2_029_uploads\.sql\r?$/m.test(source);
  }
  return /\b(?:db|coredb)\.WithTenant\s*\(/.test(source) ||
    /\b(?:db|coredb)\.WithPlatformGlobal\s*\(/.test(source);
}

function webhookReceiptControlledAccessIsStrict(sql) {
  const tableSQL = tableDefinition(sql, "api_webhook_receipt");
  const tenantResolvedPolicy = policyDefinition(
    sql,
    "api_webhook_receipt_tenant_resolved_access",
    "api_webhook_receipt",
  );
  const platformSelectPolicy = policyDefinition(
    sql,
    "api_webhook_receipt_platform_select",
    "api_webhook_receipt",
  );
  const platformInsertPolicy = policyDefinition(
    sql,
    "api_webhook_receipt_platform_insert",
    "api_webhook_receipt",
  );
  const platformUpdatePolicy = policyDefinition(
    sql,
    "api_webhook_receipt_platform_update",
    "api_webhook_receipt",
  );

  return (
    /resolved_tenant_id\s+UUID/i.test(tableSQL) &&
    /tenant_unresolved/i.test(tableSQL) &&
    /ALTER\s+TABLE\s+api_webhook_receipt\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+api_webhook_receipt\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /\bFOR\s+SELECT\b/i.test(tenantResolvedPolicy) &&
    new RegExp(
      String.raw`resolved_tenant_id\s*=\s*${currentTenantSettingPattern()}`,
      "i",
    ).test(tenantResolvedPolicy) &&
    webhookPlatformPolicyIsPurposeBound(platformSelectPolicy, [
      "webhook.receipt.insert",
      "webhook.receipt.update_state.lookup",
      "webhook.receipt.update_state",
      "webhook.receipt.resolve_tenant",
      "webhook.receipt.replay",
      "api.webhook_dead_letter_alert.select",
    ]) &&
    /\bFOR\s+INSERT\b/i.test(platformInsertPolicy) &&
    webhookPlatformPolicyIsPurposeBound(platformInsertPolicy, [
      "webhook.receipt.insert",
    ]) &&
    /\bFOR\s+UPDATE\b/i.test(platformUpdatePolicy) &&
    /\bUSING\b/i.test(platformUpdatePolicy) &&
    /\bWITH\s+CHECK\b/i.test(platformUpdatePolicy) &&
    webhookPlatformPolicyIsPurposeBound(platformUpdatePolicy, [
      "webhook.receipt.update_state",
      "webhook.receipt.resolve_tenant",
      "webhook.receipt.replay",
    ])
  );
}

function webhookPlatformPolicyIsPurposeBound(policySQL, requiredActions) {
  const uncommented = stripSQLComments(policySQL);
  return (
    new RegExp(
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
      "i",
    ).test(uncommented) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)/i.test(
      uncommented,
    ) &&
    /current_setting\s*\(\s*['"]app\.platform_action['"]\s*,\s*true\s*\)/i.test(
      uncommented,
    ) &&
    requiredActions.every((action) => quotedLiteralRegex(action).test(uncommented))
  );
}

function platformProviderSecurityAuditPolicyIsStrict(sql) {
  const selectPolicy = policyDefinition(
    sql,
    "api_audit_log_platform_provider_security_select",
    "api_audit_log",
  );
  const insertPolicy = policyDefinition(
    sql,
    "api_audit_log_platform_provider_security_insert",
    "api_audit_log",
  );
  return (
    /\bFOR\s+SELECT\b/i.test(selectPolicy) &&
    /\bUSING\b/i.test(selectPolicy) &&
    platformProviderSecurityAuditClauseIsStrict(selectPolicy) &&
    /\bFOR\s+INSERT\b/i.test(insertPolicy) &&
    /\bWITH\s+CHECK\b/i.test(insertPolicy) &&
    platformProviderSecurityAuditClauseIsStrict(insertPolicy)
  );
}

function platformProviderSecurityAuditClauseIsStrict(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  return (
    new RegExp(
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
      "i",
    ).test(uncommented) &&
    new RegExp(String.raw`tenant_id\s*=\s*${platformTenantPattern()}`, "i").test(
      uncommented,
    ) &&
    /current_setting\s*\(\s*['"]app\.platform_action['"]\s*,\s*true\s*\)\s*=\s*['"]webhook\.provider_security\.audit['"]/i.test(
      uncommented,
    ) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)\s*=\s*['"]service:webhook-security-auditor['"]/i.test(
      uncommented,
    ) &&
    /\bactor_id\s*=\s*['"]service:webhook-security-auditor['"]/i.test(
      uncommented,
    ) &&
    /\bcapability\s*=\s*['"]provider\.webhook\.security\.audit['"]/i.test(
      uncommented,
    ) &&
    [
      "webhook.signature_invalid",
      "webhook.tenant_authority_prohibited",
      "webhook.duplicate_conflict",
    ].every((action) => quotedLiteralRegex(action).test(uncommented)) &&
    /\bdecision\s*=\s*['"]deny['"]/i.test(uncommented) &&
    /\btarget_type\s*=\s*['"]provider_webhook['"]/i.test(uncommented) &&
    /\bretention_class\s*=\s*['"]security['"]/i.test(uncommented)
  );
}

function rateLimitPolicyControlledAccessIsStrict(sql) {
  const tableSQL = tableDefinition(sql, "api_rate_limit_policy");
  return (
    /policy_key\s+TEXT\s+PRIMARY\s+KEY/i.test(tableSQL) &&
    /policy_version\s+INT\s+NOT\s+NULL/i.test(tableSQL) &&
    /route_pattern\s+TEXT\s+NOT\s+NULL/i.test(tableSQL) &&
    /method\s+TEXT\s+NOT\s+NULL/i.test(tableSQL) &&
    /bucket_key_template\s+TEXT\s+NOT\s+NULL/i.test(tableSQL) &&
    /"?limit"?\s+INT\s+NOT\s+NULL/i.test(tableSQL) &&
    /window_seconds\s+INT\s+NOT\s+NULL/i.test(tableSQL) &&
    /burst\s+INT\s+NOT\s+NULL/i.test(tableSQL) &&
    /INSERT\s+INTO\s+api_rate_limit_policy[\s\S]*ON\s+CONFLICT\s*\(\s*policy_key\s*\)\s+DO\s+UPDATE/i.test(
      sql,
    ) &&
    v2004RateLimitPolicyKeys.every((policyKey) =>
      quotedLiteralRegex(policyKey).test(sql),
    )
  );
}

function idempotencyKeyShapeIsStrict(sql) {
  return /CONSTRAINT\s+idempotency_record_key_shape_check\s+CHECK\s*\([\s\S]*?\bkey\s*~\s*['"]\^\[!-\~\]\{8,128\}\$['"][\s\S]*?\)/i.test(
    stripSQLComments(sql),
  );
}

function idempotencyKeyRepairIsValidated(sql) {
  const uncommented = stripSQLComments(sql);
  return (
    /ALTER\s+TABLE\s+idempotency_record\s+DROP\s+CONSTRAINT\s+IF\s+EXISTS\s+idempotency_record_key_shape_check/i.test(
      uncommented,
    ) &&
    /ALTER\s+TABLE\s+idempotency_record\s+ADD\s+CONSTRAINT\s+idempotency_record_key_shape_check\s+CHECK\s*\(\s*key\s*~\s*['"]\^\[!-\~\]\{8,128\}\$['"]\s*\)\s+NOT\s+VALID/i.test(
      uncommented,
    ) &&
    /ALTER\s+TABLE\s+idempotency_record\s+VALIDATE\s+CONSTRAINT\s+idempotency_record_key_shape_check/i.test(
      uncommented,
    )
  );
}

export function evaluateLiveDatabaseRoleRows(rows) {
  const missingRoles = rows.filter((row) => row.role_exists === "false");
  const unsafeRoles = rows.filter(
    (row) =>
      row.role_exists !== "false" &&
      (pgBoolean(row.rolsuper) || pgBoolean(row.rolbypassrls)),
  );
  const roleSummary = rows
    .map(
      (row) =>
        `${row.source}:${row.role_name}(SUPERUSER=${pgBoolean(row.rolsuper)},BYPASSRLS=${pgBoolean(row.rolbypassrls)})`,
    )
    .join(", ");
  const unsafeSummary = unsafeRoles
    .map(
      (row) =>
        `${row.source}:${row.role_name}(SUPERUSER=${pgBoolean(row.rolsuper)},BYPASSRLS=${pgBoolean(row.rolbypassrls)})`,
    )
    .join(", ");
  const missingSummary = missingRoles
    .map((row) => `${row.source}:${row.role_name}(missing)`)
    .join(", ");
  return check(
    rows.length > 0 && missingRoles.length === 0 && unsafeRoles.length === 0,
    "DRIFT-DB-LIVE-BYPASSRLS-CHECK",
    `Live database role attributes are safe: ${roleSummary || "none"}.`,
    rows.length === 0
      ? "Live database role check returned no role rows; verify current_user, session_user, and configured role can be inspected."
      : missingRoles.length > 0
        ? `Live database role check could not resolve configured role rows: ${missingSummary}. Verify every configured DB role exists and is inspected.`
        : `Live database role check found unsafe request/admin role attributes: ${unsafeSummary}. Use a NOSUPERUSER NOBYPASSRLS role such as zapna_test for RLS verification and app pools.`,
    [migrationDir],
  );
}

async function inspectLiveDatabaseRoles(dsn) {
  const config = parsePostgresDSN(dsn);
  const sql = liveRoleInspectionSQL(config.configuredRoles);
  return withPostgresConnection(config, async (socket, reader) => {
    await postgresStartup(socket, reader, config);
    return postgresQuery(socket, reader, sql);
  });
}

export function parsePostgresDSN(dsn) {
  const url = new URL(dsn);
  if (url.protocol !== "postgres:" && url.protocol !== "postgresql:") {
    throw new Error("database URL must use postgres:// or postgresql://");
  }
  const user = decodeURIComponent(url.username || "");
  const requestedRole = url.searchParams.get("role") || "";
  const configuredRoles = configuredRolesFromOptions(
    [url.searchParams.get("options") || "", requestedRole ? `-c role=${requestedRole}` : ""]
      .filter(Boolean)
      .join(" "),
  );
  const startupOptions = startupOptionsWithRole(
    url.searchParams.get("options") || "",
    requestedRole,
  );
  return {
    host: url.hostname || "127.0.0.1",
    port: Number(url.port || "5432"),
    user,
    password: decodeURIComponent(url.password || ""),
    database: decodeURIComponent(url.pathname.replace(/^\//, "") || user),
    sslmode: (url.searchParams.get("sslmode") || "prefer").toLowerCase(),
    startupOptions,
    configuredRoles,
    timeoutMilliseconds:
      Math.max(1, Number(url.searchParams.get("connect_timeout") || "5")) *
      1000,
  };
}

function liveRoleInspectionSQL(configuredRoles) {
  const configuredRoleRows = configuredRoles
    .map((role) => `('dsn_configured_role'::text, ${sqlLiteral(role)})`)
    .join(",\n        ");
  const values = [
    "('current_user'::text, current_user)",
    "('session_user'::text, session_user)",
    "('configured_role'::text, NULLIF(NULLIF(current_setting('role', true), ''), 'none'))",
    configuredRoleRows,
  ]
    .filter(Boolean)
    .join(",\n        ");
  return `
    SELECT source, role_name, (pg_roles.oid IS NOT NULL)::text AS role_exists,
      COALESCE(rolsuper::text, 'false') AS rolsuper,
      COALESCE(rolbypassrls::text, 'false') AS rolbypassrls
    FROM (
      VALUES
        ${values}
    ) AS active_roles(source, role_name)
    LEFT JOIN pg_roles ON pg_roles.rolname = active_roles.role_name
    WHERE role_name IS NOT NULL
    ORDER BY source, role_name
  `;
}

function startupOptionsWithRole(options, requestedRole) {
  const trimmedOptions = options.trim();
  if (!requestedRole) {
    return trimmedOptions;
  }
  if (configuredRolesFromOptions(trimmedOptions).includes(requestedRole)) {
    return trimmedOptions;
  }
  return [trimmedOptions, `-c role=${requestedRole}`].filter(Boolean).join(" ");
}

function configuredRolesFromOptions(options) {
  return Array.from(
    options.matchAll(/(?:^|\s)(?:-c\s+role=|-crole=|--role=)([^\s]+)/g),
  ).map((match) => match[1].replace(/^['"]|['"]$/g, ""));
}

function sqlLiteral(value) {
  return `'${String(value).replace(/'/g, "''")}'`;
}

async function withPostgresConnection(config, fn) {
  const socket = await connectPostgresSocket(config);
  const reader = createPostgresReader(socket, config.timeoutMilliseconds);
  try {
    return await fn(socket, reader);
  } finally {
    try {
      socket.write(postgresMessage("X", Buffer.alloc(0)));
    } catch {}
    socket.end();
  }
}

async function connectPostgresSocket(config) {
  const socket = net.createConnection({
    host: config.host,
    port: config.port,
  });
  socket.setNoDelay(true);
  await waitForSocketConnect(socket, config.timeoutMilliseconds);
  if (config.sslmode === "disable") {
    return socket;
  }

  socket.write(
    Buffer.concat([int32Buffer(8), int32Buffer(80877103)]),
  );
  const response = await readSingleByte(socket, config.timeoutMilliseconds);
  if (response === 83) {
    const secureSocket = tls.connect({
      socket,
      servername: config.host,
      rejectUnauthorized:
        config.sslmode === "verify-full" || config.sslmode === "verify-ca",
    });
    await waitForSecureConnect(secureSocket, config.timeoutMilliseconds);
    return secureSocket;
  }
  if (config.sslmode === "require" || config.sslmode.startsWith("verify")) {
    throw new Error(`Postgres server refused sslmode=${config.sslmode}`);
  }
  return socket;
}

async function postgresStartup(socket, reader, config) {
  const startupParameters = [
    ["user", config.user],
    ["database", config.database],
    ["application_name", "zapna-db-gate"],
    ["client_encoding", "UTF8"],
  ];
  if (config.startupOptions) {
    startupParameters.push(["options", config.startupOptions]);
  }
  const parameterBuffers = startupParameters.flatMap(([key, value]) => [
    Buffer.from(key + "\0"),
    Buffer.from(String(value) + "\0"),
  ]);
  const startupBody = Buffer.concat([
    int32Buffer(196608),
    ...parameterBuffers,
    Buffer.from("\0"),
  ]);
  socket.write(Buffer.concat([int32Buffer(startupBody.length + 4), startupBody]));

  let scramState = null;
  for (;;) {
    const message = await reader.readMessage();
    if (message.type === "R") {
      const authCode = message.payload.readInt32BE(0);
      if (authCode === 0) {
        continue;
      }
      if (authCode === 3) {
        socket.write(postgresPasswordMessage(config.password));
        continue;
      }
      if (authCode === 5) {
        socket.write(
          postgresPasswordMessage(
            postgresMD5Password(config.user, config.password, message.payload.subarray(4, 8)),
          ),
        );
        continue;
      }
      if (authCode === 10) {
        if (!message.payload.subarray(4).toString("utf8").includes("SCRAM-SHA-256")) {
          throw new Error("Postgres requested unsupported SASL authentication mechanism");
        }
        scramState = createScramState(config.user);
        socket.write(postgresSASLInitialMessage(scramState.clientFirstMessage));
        continue;
      }
      if (authCode === 11) {
        if (!scramState) {
          throw new Error("Postgres sent SASL continuation before initialization");
        }
        const serverFirst = message.payload.subarray(4).toString("utf8");
        const clientFinal = scramClientFinalMessage(
          scramState,
          config.password,
          serverFirst,
        );
        socket.write(postgresSASLResponseMessage(clientFinal));
        continue;
      }
      if (authCode === 12) {
        if (scramState?.serverSignature) {
          const attrs = scramAttributes(message.payload.subarray(4).toString("utf8"));
          if (attrs.v && attrs.v !== scramState.serverSignature) {
            throw new Error("Postgres SCRAM server signature mismatch");
          }
        }
        continue;
      }
      throw new Error(`Postgres requested unsupported authentication code ${authCode}`);
    }
    if (message.type === "S" || message.type === "K" || message.type === "N") {
      continue;
    }
    if (message.type === "E") {
      throw new Error(postgresErrorMessage(message.payload));
    }
    if (message.type === "Z") {
      return;
    }
  }
}

async function postgresQuery(socket, reader, sql) {
  socket.write(postgresMessage("Q", Buffer.from(sql + "\0")));
  let columns = [];
  const rows = [];
  for (;;) {
    const message = await reader.readMessage();
    if (message.type === "T") {
      columns = postgresRowDescription(message.payload);
      continue;
    }
    if (message.type === "D") {
      rows.push(postgresDataRow(message.payload, columns));
      continue;
    }
    if (message.type === "C" || message.type === "N") {
      continue;
    }
    if (message.type === "E") {
      throw new Error(postgresErrorMessage(message.payload));
    }
    if (message.type === "Z") {
      return rows;
    }
  }
}

function createPostgresReader(socket, timeoutMilliseconds) {
  let buffered = Buffer.alloc(0);
  const waiters = [];
  let endedError = null;

  socket.on("data", (chunk) => {
    buffered = Buffer.concat([buffered, chunk]);
    drainWaiters();
  });
  socket.on("error", (error) => {
    endedError = error;
    drainWaiters();
  });
  socket.on("end", () => {
    endedError = new Error("Postgres connection ended before response completed");
    drainWaiters();
  });

  function drainWaiters() {
    for (let index = 0; index < waiters.length; index++) {
      const waiter = waiters[index];
      if (endedError) {
        waiters.splice(index, 1);
        index--;
        waiter.reject(endedError);
        continue;
      }
      if (buffered.length >= waiter.length) {
        const chunk = buffered.subarray(0, waiter.length);
        buffered = buffered.subarray(waiter.length);
        waiters.splice(index, 1);
        index--;
        clearTimeout(waiter.timer);
        waiter.resolve(chunk);
      }
    }
  }

  async function readBytes(length) {
    if (buffered.length >= length) {
      const chunk = buffered.subarray(0, length);
      buffered = buffered.subarray(length);
      return chunk;
    }
    if (endedError) {
      throw endedError;
    }
    return await new Promise((resolve, reject) => {
      const timer = setTimeout(
        () => reject(new Error("Postgres live role check timed out")),
        timeoutMilliseconds,
      );
      waiters.push({ length, resolve, reject, timer });
      drainWaiters();
    });
  }

  return {
    async readMessage() {
      const type = (await readBytes(1)).toString("utf8");
      const length = (await readBytes(4)).readInt32BE(0);
      const payload = await readBytes(length - 4);
      return { type, payload };
    },
  };
}

function postgresRowDescription(payload) {
  const columns = [];
  const count = payload.readInt16BE(0);
  let offset = 2;
  for (let index = 0; index < count; index++) {
    const end = payload.indexOf(0, offset);
    columns.push(payload.toString("utf8", offset, end));
    offset = end + 1 + 18;
  }
  return columns;
}

function postgresDataRow(payload, columns) {
  const values = {};
  const count = payload.readInt16BE(0);
  let offset = 2;
  for (let index = 0; index < count; index++) {
    const length = payload.readInt32BE(offset);
    offset += 4;
    if (length === -1) {
      values[columns[index]] = null;
      continue;
    }
    values[columns[index]] = payload.toString("utf8", offset, offset + length);
    offset += length;
  }
  return values;
}

function postgresErrorMessage(payload) {
  const fields = {};
  let offset = 0;
  while (offset < payload.length && payload[offset] !== 0) {
    const fieldType = String.fromCharCode(payload[offset]);
    const end = payload.indexOf(0, offset + 1);
    fields[fieldType] = payload.toString("utf8", offset + 1, end);
    offset = end + 1;
  }
  return fields.M || "Postgres returned an error";
}

function postgresMessage(type, payload) {
  return Buffer.concat([
    Buffer.from(type),
    int32Buffer(payload.length + 4),
    payload,
  ]);
}

function postgresPasswordMessage(password) {
  return postgresMessage("p", Buffer.from(`${password}\0`));
}

function postgresSASLInitialMessage(clientFirstMessage) {
  const mechanism = Buffer.from("SCRAM-SHA-256\0");
  const response = Buffer.from(clientFirstMessage);
  return postgresMessage(
    "p",
    Buffer.concat([mechanism, int32Buffer(response.length), response]),
  );
}

function postgresSASLResponseMessage(response) {
  return postgresMessage("p", Buffer.from(response));
}

function postgresMD5Password(user, password, salt) {
  const inner = createHash("md5").update(password + user).digest("hex");
  return "md5" + createHash("md5").update(Buffer.concat([Buffer.from(inner), salt])).digest("hex");
}

function createScramState(user) {
  const nonce = randomBytes(18)
    .toString("base64")
    .replace(/[^A-Za-z0-9]/g, "");
  const clientFirstBare = `n=${scramEscape(user)},r=${nonce}`;
  return {
    nonce,
    clientFirstBare,
    clientFirstMessage: `n,,${clientFirstBare}`,
    serverSignature: "",
  };
}

function scramClientFinalMessage(state, password, serverFirst) {
  const attrs = scramAttributes(serverFirst);
  if (!attrs.r?.startsWith(state.nonce) || !attrs.s || !attrs.i) {
    throw new Error("Postgres SCRAM challenge was invalid");
  }
  const clientFinalWithoutProof = `c=biws,r=${attrs.r}`;
  const authMessage = `${state.clientFirstBare},${serverFirst},${clientFinalWithoutProof}`;
  const saltedPassword = pbkdf2Sync(
    password,
    Buffer.from(attrs.s, "base64"),
    Number(attrs.i),
    32,
    "sha256",
  );
  const clientKey = createHmac("sha256", saltedPassword)
    .update("Client Key")
    .digest();
  const storedKey = createHash("sha256").update(clientKey).digest();
  const clientSignature = createHmac("sha256", storedKey)
    .update(authMessage)
    .digest();
  const clientProof = xorBuffers(clientKey, clientSignature).toString("base64");
  state.serverSignature = createHmac(
    "sha256",
    createHmac("sha256", saltedPassword).update("Server Key").digest(),
  )
    .update(authMessage)
    .digest("base64");
  return `${clientFinalWithoutProof},p=${clientProof}`;
}

function scramAttributes(value) {
  return Object.fromEntries(
    value.split(",").map((part) => [part.slice(0, 1), part.slice(2)]),
  );
}

function scramEscape(value) {
  return value.replace(/=/g, "=3D").replace(/,/g, "=2C");
}

function xorBuffers(left, right) {
  const result = Buffer.alloc(left.length);
  for (let index = 0; index < left.length; index++) {
    result[index] = left[index] ^ right[index];
  }
  return result;
}

function int32Buffer(value) {
  const buffer = Buffer.alloc(4);
  buffer.writeInt32BE(value);
  return buffer;
}

function pgBoolean(value) {
  return /^(true|t|1|yes)$/i.test(String(value));
}

function waitForSocketConnect(socket, timeoutMilliseconds) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(
      () => reject(new Error("Postgres live role check connection timed out")),
      timeoutMilliseconds,
    );
    socket.once("connect", () => {
      clearTimeout(timer);
      resolve();
    });
    socket.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
  });
}

function waitForSecureConnect(socket, timeoutMilliseconds) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(
      () => reject(new Error("Postgres live role check TLS timed out")),
      timeoutMilliseconds,
    );
    socket.once("secureConnect", () => {
      clearTimeout(timer);
      resolve();
    });
    socket.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
  });
}

function readSingleByte(socket, timeoutMilliseconds) {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(
      () => reject(new Error("Postgres live role check SSL negotiation timed out")),
      timeoutMilliseconds,
    );
    socket.once("data", (chunk) => {
      clearTimeout(timer);
      resolve(chunk[0]);
    });
    socket.once("error", (error) => {
      clearTimeout(timer);
      reject(error);
    });
  });
}

function v2026RateLimitPolicy(
  policyKey,
  routePattern,
  method,
  bucketKeyTemplate,
  limit,
  windowSeconds,
  counterSource,
  redisUnavailable,
  problemCode,
  retryAfterCapSeconds,
  stagingDrillPerMinute,
  windowSource = "",
) {
  return {
    policyKey,
    routePattern,
    method,
    bucketKeyTemplate,
    limit,
    windowSeconds,
    counterSource,
    redisUnavailable,
    problemCode,
    retryAfterCapSeconds,
    stagingDrillPerMinute,
    windowSource,
  };
}

function rateLimitPolicyMatches(policy, expected) {
  return (
    policy.policy_key === expected.policyKey &&
    policy.policy_version === 1 &&
    policy.route_pattern === expected.routePattern &&
    String(policy.method ?? "").toUpperCase() === expected.method &&
    policy.bucket_key_template === expected.bucketKeyTemplate &&
    policy.limit === expected.limit &&
    policy.window_seconds === expected.windowSeconds &&
    policy.burst === expected.limit &&
    policy.scope === "v2_026_auth_rate_limit" &&
    policy.owner === "Security" &&
    policy.production === true &&
    policy.counter_source === expected.counterSource &&
    policy.redis_unavailable === expected.redisUnavailable &&
    policy.problem_code === expected.problemCode &&
    policy.retry_after_cap_seconds === expected.retryAfterCapSeconds &&
    policy.staging_drill_per_minute === expected.stagingDrillPerMinute &&
    (policy.window_source ?? "") === expected.windowSource
  );
}

function isV2026AuthRateLimitPolicyCandidate(policy, expectedKeys) {
  if (typeof policy?.policy_key !== "string") {
    return false;
  }
  if (
    expectedKeys.has(policy.policy_key) ||
    policy.scope === "v2_026_auth_rate_limit"
  ) {
    return true;
  }
  const routePattern = String(policy.route_pattern ?? "");
  if (v2026AuthRateLimitRouteCandidate(routePattern)) {
    return true;
  }
  return policy.policy_key.startsWith("auth.");
}

function v2029UploadDatabaseChecks(
  sql,
  querySQL,
  repositorySQL = sql,
  relatedMigrationsSQL = sql,
  sqlcArchitectureIsStrict = false,
  variantStorageMigrationSQL = "",
  freshProduceMigrationSQL = "",
) {
  const activeSQL = stripSQLComments(stripGooseDownSections(sql));
  const activeFinalStateSQL = [
    activeSQL,
    stripSQLComments(stripGooseDownSections(freshProduceMigrationSQL)),
  ]
    .filter((migrationSQL) => migrationSQL.trim() !== "")
    .join("\n");
  const activeRepositorySQL = stripSQLComments(
    stripGooseDownSections(repositorySQL),
  );
  const activeRelatedMigrationsSQL = stripSQLComments(
    stripGooseDownSections(relatedMigrationsSQL),
  );
  const createdTableNames = activeCreateTableNames(activeSQL);
  const definitions = new Map(
    v2029UploadTables.map((table) => [table, tableDefinition(activeSQL, table)]),
  );
  const uploadObject = definitions.get("upload_object") ?? "";
  const productImageVariant =
    definitions.get("product_image_variant") ?? "";
  const uploadGuardPolicy = definitions.get("upload_guard_policy") ?? "";
  const supportCaseScope =
    definitions.get("upload_support_case_scope") ?? "";
  const missingTables = v2029UploadTables.filter(
    (table) => (definitions.get(table) ?? "") === "",
  );
  const tableInventoryIsExact = exactStringSet(
    createdTableNames,
    v2029UploadTables,
  );
  const requiredScopeColumns = ["tenant_id", "store_id", "outlet_id"];
  const scopeColumnsAreStrict = v2029UploadTables.every((table) => {
    const definition = definitions.get(table) ?? "";
    return requiredScopeColumns.every((column) =>
      tableHasUUIDNotNullColumn(definition, column),
    );
  });
  const scopeKeysAreStrict =
    tableHasExactPrimaryKey(uploadObject, [
      "tenant_id",
      "store_id",
      "outlet_id",
      "upload_id",
    ]) &&
    namedForeignKeyMatches(
      uploadObject,
      "upload_object_scope_outlet_fkey",
      ["tenant_id", "store_id", "outlet_id"],
      "outlet",
      ["tenant_id", "store_id", "outlet_id"],
    ) &&
    namedForeignKeyMatches(
      uploadObject,
      "upload_object_uploaded_by_actor_fkey",
      ["uploaded_by_actor_id"],
      "auth_actor_identity",
      ["actor_id"],
    ) &&
    namedUniqueConstraintMatches(
      uploadObject,
      "upload_object_upload_id_unique",
      ["upload_id"],
    ) &&
    tableHasExactPrimaryKey(productImageVariant, [
      "tenant_id",
      "store_id",
      "outlet_id",
      "variant_id",
    ]) &&
    tableHasExactPrimaryKey(uploadGuardPolicy, [
      "tenant_id",
      "store_id",
      "outlet_id",
      "guard_key",
    ]) &&
    namedForeignKeyMatches(
      uploadGuardPolicy,
      "upload_guard_policy_outlet_fkey",
      ["tenant_id", "store_id", "outlet_id"],
      "outlet",
      ["tenant_id", "store_id", "outlet_id"],
    ) &&
    namedForeignKeyMatches(
      uploadGuardPolicy,
      "upload_guard_policy_updater_actor_fkey",
      ["updated_by_actor_id"],
      "auth_actor_identity",
      ["actor_id"],
    );

  const expectedPolicyNames = v2029ExpectedPolicyNames;
  const tenantPolicyTables = [
    "upload_object",
    "product_image_variant",
    "upload_guard_policy",
  ];
  const rowSecurityIsStrict =
    v2029UploadTables.every(
      (table) =>
        new RegExp(
          `\\bALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+ENABLE\\s+ROW\\s+LEVEL\\s+SECURITY\\s*;`,
          "i",
        ).test(activeSQL) &&
        new RegExp(
          `\\bALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+FORCE\\s+ROW\\s+LEVEL\\s+SECURITY\\s*;`,
          "i",
        ).test(activeSQL),
    ) &&
    v2029UploadTables.every((table) =>
      exactStringSet(
        policyNamesForTable(activeSQL, table),
        expectedPolicyNames.get(table) ?? [],
      ),
    ) &&
    tenantPolicyTables.every((table) => {
      const policyName = `${table}_tenant_isolation`;
      return tenantPolicyEnforcesCurrentTenant(
        policyDefinition(activeSQL, policyName, table),
      );
    }) &&
    Array.from(expectedPolicyNames.entries())
      .filter(([table]) => !v2029UploadTables.includes(table))
      .every(([table, policyNames]) =>
        exactStringSet(policyNamesForTable(activeSQL, table), policyNames),
      ) &&
    v2029PlatformPoliciesAreExact(activeSQL);
  const migrationFinalStateIsStrict = v2029MigrationFinalStateIsStrict(
    activeFinalStateSQL,
    expectedPolicyNames,
  );
  const freshProduceCompatibilityIsExact =
    v2029FreshProduceMigrationIsExact(freshProduceMigrationSQL) &&
    v2029QueryHasExactSheetKindPredicate(
      querySQL,
      "GetV2029CleanStockSheetReadiness",
    ) &&
    v2029QueryHasExactSheetKindPredicate(
      querySQL,
      "CompleteV2029UploadProcessing",
    );

  const uploadConstraintsAreExact =
    exactInCheckConstraint(
      uploadObject,
      "upload_object_kind_check",
      "kind",
      ["stock_sheet", "product_image"],
    ) &&
    exactInCheckConstraint(
      uploadObject,
      "upload_object_state_check",
      "state",
      [
        "requested",
        "uploaded",
        "finalize_pending",
        "scan_queued",
        "scanning",
        "processing",
        "ready",
        "cancelled",
        "failed_validation",
        "failed_processing",
        "quarantined",
        "deleted",
      ],
    ) &&
    exactInCheckConstraint(
      uploadObject,
      "upload_object_scan_state_check",
      "scan_state",
      ["not_required", "queued", "clean", "infected", "failed"],
    ) &&
    exactInCheckConstraint(
      uploadObject,
      "upload_object_processing_state_check",
      "processing_state",
      [
        "not_started",
        "queued",
        "in_progress",
        "blocked_by_policy",
        "complete",
        "failed",
      ],
    ) &&
    exactInCheckConstraint(
      supportCaseScope,
      "upload_support_case_scope_status_check",
      "status",
      ["active", "revoked", "expired"],
    ) &&
    exactInCheckConstraint(
      uploadGuardPolicy,
      "upload_guard_policy_guard_key_check",
      "guard_key",
      [
        "uploads.stock_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    ) &&
    exactCheckConstraintMatches(
      uploadObject,
      "upload_object_size_check",
      /^final_size_bytes\s+IS\s+NULL\s+OR\s+final_size_bytes\s*>=\s*0$/i,
    ) &&
    exactCheckConstraintMatches(
      uploadObject,
      "upload_object_checksum_check",
      /^content_sha256\s+IS\s+NULL\s+OR\s+octet_length\s*\(\s*content_sha256\s*\)\s*=\s*32$/i,
    ) &&
    exactCheckConstraintMatches(
      uploadObject,
      "upload_object_work_version_check",
      /^work_version\s*>=\s*0$/i,
    ) &&
    exactCheckConstraintMatches(
      uploadObject,
      "upload_object_attempt_count_check",
      /^attempt_count\s*>=\s*0$/i,
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_failure_code_check",
      "failure_code IS NULL OR failure_code ~ '^[a-z0-9_]{1,64}$'",
    ) &&
    /(?:^|,)\s*storage_reference_envelope\s+BYTEA\s+NOT\s+NULL\b/i.test(
      uploadObject,
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_storage_envelope_check",
      "octet_length(storage_reference_envelope) > 0",
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_finalized_metadata_group_check",
      "num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) IN (0, 4)",
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_prefinalize_metadata_check",
      "state NOT IN ('requested', 'uploaded') OR num_nonnulls(detected_content_type, final_size_bytes, content_sha256, finalized_at) = 0",
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_finalized_state_metadata_check",
      "state NOT IN ('finalize_pending', 'scan_queued', 'scanning', 'processing', 'ready', 'failed_validation', 'failed_processing', 'quarantined') OR (detected_content_type IS NOT NULL AND final_size_bytes IS NOT NULL AND content_sha256 IS NOT NULL AND finalized_at IS NOT NULL)",
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_lease_pair_check",
      "(lease_owner IS NULL AND lease_expires_at IS NULL) OR (lease_owner IS NOT NULL AND lease_expires_at IS NOT NULL)",
    ) &&
    v2029CheckConstraintIsExact(
      uploadObject,
      "upload_object_worker_state_consistency_check",
      "(state = 'scan_queued' AND scan_state = 'queued' AND processing_state = 'not_started' AND lease_owner IS NULL) OR (state = 'scanning' AND scan_state = 'queued' AND processing_state = 'not_started' AND lease_owner IS NOT NULL) OR (state = 'processing' AND scan_state = 'clean' AND processing_state IN ('queued', 'in_progress', 'blocked_by_policy') AND (processing_state <> 'queued' OR lease_owner IS NULL) AND (processing_state <> 'in_progress' OR lease_owner IS NOT NULL) AND (processing_state <> 'blocked_by_policy' OR kind = 'product_image')) OR state NOT IN ('scan_queued', 'scanning', 'processing')",
    ) &&
    namedUniqueConstraintMatches(
      uploadObject,
      "upload_object_scope_kind_unique",
      ["tenant_id", "store_id", "outlet_id", "upload_id", "kind"],
    );

  const variantLineageIsStrict =
    v2029CheckConstraintIsExact(
      productImageVariant,
      "product_image_variant_parent_kind_check",
      "parent_kind = 'product_image'",
    ) &&
    namedForeignKeyMatches(
      productImageVariant,
      "product_image_variant_parent_fkey",
      [
        "tenant_id",
        "store_id",
        "outlet_id",
        "parent_upload_id",
        "parent_kind",
      ],
      "upload_object",
      ["tenant_id", "store_id", "outlet_id", "upload_id", "kind"],
    ) &&
    exactInCheckConstraint(
      productImageVariant,
      "product_image_variant_name_check",
      "variant_name",
      ["thumbnail", "listing", "detail"],
    ) &&
    exactCheckConstraintMatches(
      productImageVariant,
      "product_image_variant_hash_check",
      /^octet_length\s*\(\s*content_sha256\s*\)\s*=\s*32$/i,
    ) &&
    exactCheckConstraintMatches(
      productImageVariant,
      "product_image_variant_dimensions_check",
      /^width_pixels\s*>\s*0\s+AND\s+height_pixels\s*>\s*0$/i,
    ) &&
    namedUniqueConstraintMatches(
      productImageVariant,
      "product_image_variant_name_unique",
      [
        "tenant_id",
        "store_id",
        "outlet_id",
        "parent_upload_id",
        "variant_name",
      ],
    );

  const supportBindingIsStrict =
    tableHasExactPrimaryKey(supportCaseScope, [
      "case_id",
      "tenant_id",
      "store_id",
      "outlet_id",
      "upload_id",
    ]) &&
    namedForeignKeyMatches(
      supportCaseScope,
      "upload_support_case_scope_case_fkey",
      ["case_id"],
      "auth_support_recovery_case",
      ["case_id"],
    ) &&
    namedForeignKeyMatches(
      supportCaseScope,
      "upload_support_case_scope_upload_fkey",
      ["tenant_id", "store_id", "outlet_id", "upload_id"],
      "upload_object",
      ["tenant_id", "store_id", "outlet_id", "upload_id"],
    ) &&
    namedForeignKeyMatches(
      supportCaseScope,
      "upload_support_case_scope_binder_actor_fkey",
      ["binder_actor_id"],
      "auth_actor_identity",
      ["actor_id"],
    ) &&
    namedForeignKeyMatches(
      supportCaseScope,
      "upload_support_case_scope_consumed_request_fkey",
      [
        "consumed_bind_request_id",
        "consumed_target_hash",
        "tenant_id",
        "case_id",
        "binder_actor_id",
      ],
      "auth_two_person_approval",
      [
        "request_id",
        "target_hash",
        "tenant_id",
        "case_id",
        "requester_actor_id",
      ],
    ) &&
    namedUniqueConstraintMatches(
      supportCaseScope,
      "upload_support_case_scope_consumed_request_unique",
      ["consumed_bind_request_id"],
    ) &&
    exactCheckConstraintMatches(
      supportCaseScope,
      "upload_support_case_scope_binding_version_check",
      /^binding_version\s*>=\s*1$/i,
    ) &&
    v2029CheckConstraintIsExact(
      supportCaseScope,
      "upload_support_case_scope_target_hash_check",
      "consumed_target_hash ~ '^v1:[A-Za-z0-9_.:-]+:[A-Za-z0-9_-]{32,}$'",
    ) &&
    exactCheckConstraintMatches(
      supportCaseScope,
      "upload_support_case_scope_expiry_check",
      /^expires_at\s*>\s*created_at$/i,
    ) &&
    v2029CheckConstraintIsExact(
      supportCaseScope,
      "upload_support_case_scope_revocation_check",
      "(status = 'revoked') = (revoked_at IS NOT NULL)",
    ) &&
    namedIndexMatches(activeSQL, {
      name: "auth_two_person_approval_request_target_v2029_idx",
      table: "auth_two_person_approval",
      columns: [
        "request_id",
        "target_hash",
        "tenant_id",
        "case_id",
        "requester_actor_id",
      ],
      unique: true,
    });

  const requiredIndexes = [
    {
      name: "auth_two_person_approval_request_target_v2029_idx",
      table: "auth_two_person_approval",
      columns: [
        "request_id",
        "target_hash",
        "tenant_id",
        "case_id",
        "requester_actor_id",
      ],
      unique: true,
    },
    {
      name: "upload_object_state_scan_work_idx",
      table: "upload_object",
      columns: [
        "state",
        "scan_state",
        "next_attempt_at",
        "lease_expires_at",
        "tenant_id",
        "store_id",
        "outlet_id",
        "upload_id",
      ],
    },
    {
      name: "upload_object_processing_work_idx",
      table: "upload_object",
      columns: [
        "state",
        "processing_state",
        "next_attempt_at",
        "lease_expires_at",
        "tenant_id",
        "store_id",
        "outlet_id",
        "upload_id",
      ],
    },
    {
      name: "upload_object_checksum_lookup_idx",
      table: "upload_object",
      columns: [
        "tenant_id",
        "store_id",
        "outlet_id",
        "content_sha256",
      ],
      predicate: "content_sha256 IS NOT NULL",
    },
    {
      name: "upload_object_uploader_history_idx",
      table: "upload_object",
      columns: [
        "tenant_id",
        "store_id",
        "outlet_id",
        "uploaded_by_actor_id",
        "created_at DESC",
      ],
    },
    {
      name: "upload_support_case_scope_exact_idx",
      table: "upload_support_case_scope",
      columns: [
        "case_id",
        "upload_id",
        "binder_actor_id",
        "status",
        "expires_at",
      ],
    },
  ];
  const expectedIndexPairs = requiredIndexes.map(
    (index) => `${index.table}:${index.name}`,
  );
  const expectedRepositoryIndexPairs = [
    ...expectedIndexPairs,
    "product_image_variant:product_image_variant_opaque_reference_unique",
    "upload_maintenance_epoch:upload_maintenance_epoch_one_active_scope_idx",
    "upload_restore_lease:upload_restore_lease_one_active_scope_idx",
  ];
  const createdIndexPairs = activeCreateIndexPairs(activeSQL);
  const indexesAreExact =
    exactStringSet(createdIndexPairs, expectedIndexPairs) &&
    requiredIndexes.every((expected) => namedIndexMatches(activeSQL, expected));
  const actionRegistrySeedIsExact =
    v2029ActionRegistrySeedIsExact(activeSQL) &&
    v2029ActionRegistrySeedKey(activeSQL) ===
      "v2_029_upload_support_case_bind";
  const repositoryFinalStateIsStrict = v2029RepositoryFinalStateIsStrict(
    activeRepositorySQL,
    activeRelatedMigrationsSQL,
    v2029ExpectedRepositoryPolicyNames,
    expectedRepositoryIndexPairs,
  );
  const variantStorageMigrationIsExact =
    v2029VariantStorageMigrationIsExact(variantStorageMigrationSQL);
  const queryClassificationIsExact =
    v2029QueryClassificationIsExact(querySQL);
  const tenantQueryScopeIsStrict = v2029TenantQueryScopeIsStrict(querySQL);
  const recoveryQueryScopeIsStrict =
    v2029RecoveryQueryScopeIsStrict(querySQL);
  const supportAuthorityIsStrict =
    v2029ViewsAreExact(activeSQL) &&
    v2029SupportAuthorityConsumersAreStrict(querySQL);
  const readProjectionQueriesAreStrict =
    v2029ViewsAreExact(activeSQL) && v2029ReadProjectionQueriesAreStrict(querySQL);
  const workerRecoveryQueriesAreStrict =
    v2029WorkerRecoveryQueriesAreStrict(querySQL);
  const workerTimingContractIsStrict =
    v2029WorkerTimingFunctionsAreExact(activeSQL) &&
    v2029WorkerTimingQueriesAreStrict(querySQL);
  return [
    check(
      freshProduceCompatibilityIsExact,
      "DRIFT-DB-V2-029-FRESH-PRODUCE",
      "V2-029 widens only the owned upload and guard constraints plus the two sheet-generic queries for fresh produce.",
      "Restore the exact additive fresh-produce migration, fail-closed rollback, and two-sheet-kind readiness/completion predicates.",
      [v2029FreshProduceMigrationPath, v2029UploadQueriesPath],
    ),
    check(
      missingTables.length === 0 && tableInventoryIsExact,
      "DRIFT-DB-V2-029-UPLOAD-TABLES",
      "The owned V2-029 migration creates exactly the four upload persistence tables once each.",
      `Restore the exact V2-029 CREATE TABLE inventory; missing=${missingTables.join(",") || "none"}, created=${createdTableNames.join(",") || "none"}.`,
      [v2029UploadMigrationPath],
    ),
    check(
      scopeColumnsAreStrict && scopeKeysAreStrict,
      "DRIFT-DB-V2-029-UPLOAD-SCOPE",
      "V2-029 upload tables preserve mandatory tenant, store, and outlet scope through composite keys.",
      "Declare tenant_id, store_id, and outlet_id as UUID NOT NULL on every V2-029 upload table and restore the required composite primary and foreign keys.",
      [v2029UploadMigrationPath],
    ),
    check(
      rowSecurityIsStrict && workerRecoveryQueriesAreStrict,
      "DRIFT-DB-V2-029-UPLOAD-RLS",
      "V2-029 upload tables force exact RLS and keep every durable worker state recoverable.",
      "Restore the exact tenant/platform policies and the named expired blocked-image discovery/takeover queries; ordinary support-scope access must remain denied.",
      [v2029UploadMigrationPath, v2029UploadQueriesPath],
    ),
    check(
      uploadConstraintsAreExact,
      "DRIFT-DB-V2-029-UPLOAD-CONSTRAINTS",
      "V2-029 upload kind, lifecycle, scan, processing, and support-status constraints use exact allowlists.",
      "Restore the exact V2-029 upload kind, lifecycle, scan, processing, and support-status CHECK allowlists without missing or extra values.",
      [v2029UploadMigrationPath],
    ),
    check(
      variantLineageIsStrict,
      "DRIFT-DB-V2-029-VARIANT-LINEAGE",
      "V2-029 image variants are pinned to same-scope product-image parents and exact variant names.",
      "Restore the product-image discriminator CHECK, discriminator-bearing same-scope parent foreign key, and exact variant-name allowlist.",
      [v2029UploadMigrationPath],
    ),
    check(
      supportBindingIsStrict,
      "DRIFT-DB-V2-029-SUPPORT-BINDING",
      "V2-029 support bindings preserve exact case, upload, and single-use approval lineage.",
      "Restore the exact case-upload primary key, support-case/upload/approval foreign keys, and unique consumed approval constraint.",
      [v2029UploadMigrationPath],
    ),
    check(
      supportAuthorityIsStrict,
      "DRIFT-DB-V2-029-SUPPORT-AUTHORITY",
      "V2-029 support retry and resolution consume one exact post-consume authority view.",
      "Restore the security-invoker/barrier support authority view and keep retry/resolution consumers limited to exact case, upload, actor, and request lookup keys.",
      [v2029UploadMigrationPath, v2029UploadQueriesPath],
    ),
    check(
      indexesAreExact,
      "DRIFT-DB-V2-029-UPLOAD-INDEXES",
      "V2-029 explicit indexes preserve their named scoped order without duplicating constraint-backed lookups.",
      "Restore each non-redundant named V2-029 index; primary-key and unique-constraint indexes own exact scope, variant-parent, and guard lookups.",
      [v2029UploadMigrationPath],
    ),
    check(
      queryClassificationIsExact,
      "DRIFT-DB-V2-029-QUERY-CLASSIFICATION",
      "Every V2-029 sqlc query is classified exactly once as tenant, worker, support, or recovery authority.",
      "Classify every canonical V2-029 named query exactly once and remove duplicate or unowned query definitions.",
      [v2029UploadQueriesPath],
    ),
    check(
      tenantQueryScopeIsStrict && recoveryQueryScopeIsStrict,
      "DRIFT-DB-V2-029-TENANT-QUERY-SCOPE",
      "Every tenant and recovery V2-029 query binds its exact approved scope in mutation sources or WHERE predicates.",
      "Restore explicit tenant/store/outlet recovery scope and tenant-bound idempotency predicates for every classified V2-029 query.",
      [v2029UploadQueriesPath],
    ),
    check(
      workerTimingContractIsStrict,
      "DRIFT-DB-V2-029-WORKER-TIMING",
      "V2-029 worker leases, retries, and fenced transitions use bounded database-validated clocks.",
      "Restore the shared 5-second observed-clock, 2-minute lease, and 5-second-to-5-minute retry helpers on every owning worker query.",
      [v2029UploadMigrationPath, v2029UploadQueriesPath],
    ),
    check(
      readProjectionQueriesAreStrict,
      "DRIFT-DB-V2-029-SAFE-QUERY",
      "V2-029 safe metadata/readiness reads and the internal sealed ready-source read use exact scoped projections without wildcard or extra authority.",
      "Restore exact allowlisted result columns and tenant/store/outlet/upload predicates on every V2-029 read projection; keep sealed authority confined to the dedicated source query.",
      [v2029UploadQueriesPath],
    ),
    check(
      sqlcArchitectureIsStrict,
      "DRIFT-DB-V2-029-SQLC-OWNERSHIP",
      "V2-029 upload queries have one structurally resolved sqlc owner and a Go-AST-validated alias-only facade.",
      "Resolve the canonical V2-029 query file from exactly one sqlc query entry and keep the domain-facing Go facade declaration-only.",
      ["services/core/sqlc*.yaml", v2029QueryFacadePath],
    ),
    check(
      migrationFinalStateIsStrict &&
        repositoryFinalStateIsStrict &&
        variantStorageMigrationIsExact,
      "DRIFT-DB-V2-029-MIGRATION-FINAL-STATE",
      "The repository preserves V2-029 canonical tables, forced RLS, policies, indexes, and action metadata through final migration state.",
      "Remove owned or later migration drift affecting V2-029 tables, RLS, policies, indexes, dynamic SQL, or action metadata.",
      [v2029UploadMigrationPath, v2029VariantStorageMigrationPath, migrationDir],
    ),
    check(
      actionRegistrySeedIsExact,
      "DRIFT-DB-V2-029-ACTION-REGISTRY",
      "The owned V2-029 migrations seed the disabled-shadow support bind and disaster-restore actions through canonical metadata.",
      "Seed the exact V2-029 support-bind and disaster-restore actions with V2-026 metadata and deterministic ON CONFLICT synchronization.",
      [v2029UploadMigrationPath],
    ),
  ];
}

function activeCreateTableNames(sql) {
  return topLevelSQLStatements(sql)
    .filter((statement) =>
      /^CREATE\s+(?:(?:GLOBAL|LOCAL)\s+)?(?:(?:TEMP|TEMPORARY|UNLOGGED)\s+)?TABLE\b/i.test(
        statement,
      ),
    )
    .map((statement, index) => {
      const match = /^CREATE\s+(?:(?:GLOBAL|LOCAL)\s+)?(?:(?:TEMP|TEMPORARY|UNLOGGED)\s+)?TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?((?:"(?:[^"]|"")+"|[A-Za-z_][A-Za-z0-9_]*)(?:\s*\.\s*(?:"(?:[^"]|"")+"|[A-Za-z_][A-Za-z0-9_]*))?)/i.exec(
        statement,
      );
      return match
        ? normalizeSQLObjectName(match[1] ?? "")
        : `__unparsed_create_table_${index}`;
    });
}

function activeCreateIndexPairs(sql) {
  return topLevelSQLStatements(sql)
    .filter((statement) =>
      /^CREATE\s+(?:UNIQUE\s+)?INDEX\b/i.test(statement),
    )
    .map((statement, index) => {
      const match = /^CREATE\s+(?:UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s+ON\s+([A-Za-z_][A-Za-z0-9_]*)\b/i.exec(
        oneLine(statement),
      );
      return match
        ? `${(match[2] ?? "").toLowerCase()}:${(match[1] ?? "").toLowerCase()}`
        : `__unparsed_create_index_${index}`;
    });
}

function v2029ActionRegistrySeedKey(sql) {
  const statements = topLevelSQLStatements(sql).filter((statement) =>
    /^INSERT\s+INTO\s+auth_step_up_action\b/i.test(statement),
  );
  if (statements.length !== 1) {
    return "";
  }
  const seededKeys = Array.from(
    statements[0].matchAll(/\(\s*['"]([a-z][a-z0-9_]*)['"]\s*,/gi),
  ).map((match) => match[1] ?? "");
  return seededKeys.length === 1 ? seededKeys[0] : "";
}

function v2029ActionRegistrySeedIsExact(sql) {
  const statements = topLevelSQLStatements(sql).filter((statement) =>
    /^INSERT\s+INTO\s+auth_step_up_action\b/i.test(statement),
  );
  if (statements.length !== 1) {
    return false;
  }
  const statement = statements[0];
  const columns = /^INSERT\s+INTO\s+auth_step_up_action\s*\(([^)]*)\)\s*VALUES\b/i.exec(
    statement,
  )?.[1];
  if (
    !columns ||
    !sqlColumnListMatches(columns, [
      "action_key",
      "owner_spec_id",
      "capability",
      "allowed_actor_types",
      "proof_policy",
      "ttl_seconds",
      "target_binding",
      "two_person_policy",
      "route_patterns",
      "audit_event",
      "enabled",
      "enforcement_mode",
      "registry_version",
    ])
  ) {
    return false;
  }
  const seededKeys = Array.from(
    statement.matchAll(/\(\s*['"]([a-z][a-z0-9_]*)['"]\s*,/gi),
  ).map((match) => match[1] ?? "");
  const actionKey = seededKeys.length === 1 ? seededKeys[0] : "";
  const expected = new Map([
    [
      "v2_029_upload_support_case_bind",
      {
        capability: "upload.metadata_read",
        operation: "CLI upload-access-provision bind",
      },
    ],
    [
      "v2_029_upload_disaster_restore",
      {
        capability: "upload.backup",
        operation: "CLI upload-recovery restore apply",
      },
    ],
  ]).get(actionKey);
  if (!expected) {
    return false;
  }
  const tuple = new RegExp(
    [
      String.raw`\(\s*${sqlLiteralPattern(actionKey)}`,
      sqlLiteralPattern("V2-029"),
      sqlLiteralPattern(expected.capability),
      sqlArrayPattern(["platform_member"]),
      sqlLiteralPattern("staff_strong_plus_two_person"),
      String.raw`120`,
      sqlLiteralPattern("resource"),
      sqlLiteralPattern("required"),
      sqlArrayPattern([expected.operation]),
      sqlLiteralPattern("auth.step_up.consumed"),
      String.raw`false`,
      sqlLiteralPattern("shadow"),
      String.raw`1\s*\)`,
    ].join(String.raw`\s*,\s*`),
    "i",
  );
  const conflict = /ON\s+CONFLICT\s*\(\s*action_key\s*\)\s+DO\s+UPDATE\s+SET\s+([\s\S]*)$/i.exec(
    statement,
  );
  if (!exactStringSet(seededKeys, [actionKey]) || !tuple.test(statement) || !conflict) {
    return false;
  }
  const assignments = (conflict[1] ?? "")
    .split(",")
    .map((assignment) => oneLine(assignment).toLowerCase())
    .filter(Boolean);
  return exactStringSet(assignments, [
    "owner_spec_id = excluded.owner_spec_id",
    "capability = excluded.capability",
    "allowed_actor_types = excluded.allowed_actor_types",
    "proof_policy = excluded.proof_policy",
    "ttl_seconds = excluded.ttl_seconds",
    "target_binding = excluded.target_binding",
    "two_person_policy = excluded.two_person_policy",
    "route_patterns = excluded.route_patterns",
    "audit_event = excluded.audit_event",
    "enabled = excluded.enabled",
    "enforcement_mode = excluded.enforcement_mode",
    "registry_version = excluded.registry_version",
    "disabled_at = null",
    "disabled_reason = null",
    "disabled_by_actor_id = null",
  ]);
}

function activeCreatePolicyPairs(sql) {
  return topLevelSQLStatements(sql)
    .filter((statement) => /^CREATE\s+POLICY\b/i.test(statement))
    .map((statement, index) => {
      const match = /^CREATE\s+POLICY\s+([A-Za-z_][A-Za-z0-9_]*)\s+ON\s+([A-Za-z_][A-Za-z0-9_]*)\b/i.exec(
        oneLine(statement),
      );
      return match
        ? `${(match[2] ?? "").toLowerCase()}:${(match[1] ?? "").toLowerCase()}`
        : `__unparsed_create_policy_${index}`;
    });
}

function v2029RepositoryFinalStateIsStrict(
  sql,
  relatedSQL,
  expectedPolicyNames,
  expectedIndexPairs,
) {
  const statements = topLevelSQLStatements(sql);
  const relatedStatements = topLevelSQLStatements(relatedSQL);
  const expectedPolicyPairs = Array.from(expectedPolicyNames.entries()).flatMap(
    ([table, policies]) =>
      policies.map((policyName) => `${table}:${policyName}`),
  );
  const policyNames = expectedPolicyPairs.map((pair) => pair.split(":")[1]);
  const indexNames = expectedIndexPairs.map((pair) => pair.split(":")[1]);
  const ownedIdentifiers = [
    ...v2029RepositoryTables,
    ...policyNames,
    ...indexNames,
    "v2_029_upload_disaster_restore",
    "v2_029_upload_support_case_bind",
    v2029ApprovalTransitionTrigger,
    ...v2029ExpectedViewNames,
    ...v2029ExpectedFunctionNames,
  ];
  const repositoryTableInventory = activeCreateTableNames(sql).filter(
    v2029TableNameIsCandidate,
  );
  const relatedTableInventory = activeCreateTableNames(relatedSQL);
  const ownedPolicyInventory = activeCreatePolicyPairs(sql).filter((pair) => {
    const [table, policyName] = pair.split(":");
    return (
      v2029RepositoryTables.includes(table ?? "") ||
      (v2029ExpectedPolicyNames.has(table ?? "") &&
        /_v2029_upload_/i.test(policyName ?? ""))
    );
  });
  const relatedPolicyInventory = activeCreatePolicyPairs(relatedSQL);
  const ownedIndexInventory = activeCreateIndexPairs(sql).filter((pair) => {
    const [table, indexName] = pair.split(":");
    return (
      v2029RepositoryTables.includes(table ?? "") ||
      (table === "auth_two_person_approval" &&
        indexName === "auth_two_person_approval_request_target_v2029_idx")
    );
  });
  const relatedIndexInventory = activeCreateIndexPairs(relatedSQL);
  const ownedFunctionInventory = v2029FunctionInventory(statements);
  const relatedFunctionInventory = v2029FunctionInventory(relatedStatements);
  const ownedTriggerInventory = v2029TriggerInventory(statements);
  const relatedTriggerInventory = v2029TriggerInventory(relatedStatements);
  const ownedViewInventory = v2029ViewInventory(
    v2029EffectiveViewStatements(statements),
  );
  const relatedViewInventory = v2029ViewInventory(
    v2029EffectiveViewStatements(relatedStatements),
  );
  const ownedRLSInventory = v2029RLSInventory(statements);
  const relatedRLSInventory = v2029RLSInventory(relatedStatements);
  const expectedRLSInventory = v2029RepositoryTables.flatMap((table) => [
    `${table}:ENABLE`,
    `${table}:FORCE`,
  ]);
  const repositoryRelevantStatements = statements.filter((statement) =>
    v2029StatementMutatesOwnedRepository(statement, ownedIdentifiers),
  );
  const relatedRelevantStatements = relatedStatements.filter((statement) =>
    v2029StatementMutatesOwnedRepository(statement, ownedIdentifiers),
  );
  const relatedRegistryMutations = relatedStatements.filter((statement) =>
    v2029RegistryMutationStatement(statement),
  );
  const actionScopedRegistryMutations = statements.filter((statement) =>
    v2029ActionScopedRegistryMutation(statement),
  );
  const globalRegistryDestructive = statements.filter((statement) =>
    v2029GlobalRegistryDestructiveStatement(statement),
  );
  return (
    exactStringSet(repositoryTableInventory, v2029RepositoryTables) &&
    exactStringSet(relatedTableInventory, v2029RepositoryTables) &&
    exactStringSet(ownedPolicyInventory, expectedPolicyPairs) &&
    exactStringSet(relatedPolicyInventory, expectedPolicyPairs) &&
    exactStringSet(ownedIndexInventory, expectedIndexPairs) &&
    exactStringSet(relatedIndexInventory, expectedIndexPairs) &&
    exactStringSet(ownedFunctionInventory, v2029ExpectedFunctionNames) &&
    exactStringSet(relatedFunctionInventory, v2029ExpectedFunctionNames) &&
    exactStringSet(ownedTriggerInventory, [v2029ApprovalTransitionTrigger]) &&
    exactStringSet(relatedTriggerInventory, [v2029ApprovalTransitionTrigger]) &&
    exactStringSet(ownedViewInventory, v2029ExpectedViewNames) &&
    exactStringSet(relatedViewInventory, v2029ExpectedViewNames) &&
    v2029EffectiveViewsAreExact(sql) &&
    v2029EffectiveViewsAreExact(relatedSQL) &&
    v2029AuthorityFunctionsAreExact(sql) &&
    v2029AuthorityFunctionsAreExact(relatedSQL) &&
    v2029WorkerTimingFunctionsAreExact(sql) &&
    v2029WorkerTimingFunctionsAreExact(relatedSQL) &&
    v2029WorkerEligibilityFunctionIsExact(sql) &&
    v2029WorkerEligibilityFunctionIsExact(relatedSQL) &&
    v2029FreshConstraintReplacementIsExact(
      sql,
      ["stock_sheet", "fresh_produce_sheet", "product_image"],
      [
        "uploads.stock_sheet.enabled",
        "uploads.fresh_produce_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    ) &&
    exactStringSet(ownedRLSInventory, expectedRLSInventory) &&
    exactStringSet(relatedRLSInventory, expectedRLSInventory) &&
    exactStringSet(
      relatedRegistryMutations.map(v2029ActionRegistrySeedKey),
      v2029ExpectedActionRegistryKeys,
    ) &&
    relatedRegistryMutations.every(v2029ActionRegistrySeedIsExact) &&
    exactStringSet(
      actionScopedRegistryMutations.map(v2029ActionRegistrySeedKey),
      v2029ExpectedActionRegistryKeys,
    ) &&
    actionScopedRegistryMutations.every(v2029ActionRegistrySeedIsExact) &&
    globalRegistryDestructive.length === 0 &&
    repositoryRelevantStatements.every((statement) =>
      v2029RepositoryStatementIsCanonical(
        statement,
        expectedPolicyPairs,
        expectedIndexPairs,
      ),
    ) &&
    relatedRelevantStatements.every((statement) =>
      v2029RepositoryStatementIsCanonical(
        statement,
        expectedPolicyPairs,
        expectedIndexPairs,
      ),
    )
  );
}

function v2029FunctionInventory(statements) {
  return statements
    .map(v2029CreatedFunctionName)
    .filter((name) => name !== "");
}

function v2029CreatedFunctionName(statement) {
  const match =
    /^CREATE\s+OR\s+REPLACE\s+FUNCTION\s+(v2029_[A-Za-z0-9_]+)\s*\(/i.exec(
      oneLine(statement),
    );
  return (match?.[1] ?? "").toLowerCase();
}

function v2029TriggerInventory(statements) {
  return statements
    .filter(
      (statement) =>
        /^CREATE\s+TRIGGER\b/i.test(oneLine(statement)) &&
        /\bv2029_/i.test(v2029InspectionText(statement)) &&
        /\bauth_two_person_approval\b/i.test(
          v2029InspectionText(statement),
        ),
    )
    .map((statement, index) => {
      const match =
        /^CREATE\s+TRIGGER\s+([A-Za-z_][A-Za-z0-9_]*)\s+BEFORE\s+UPDATE\s+ON\s+auth_two_person_approval\s+FOR\s+EACH\s+ROW\s+EXECUTE\s+FUNCTION\s+v2029_guard_upload_two_person_transition\s*\(\s*\)$/i.exec(
          oneLine(statement),
        );
      return match
        ? (match[1] ?? "").toLowerCase()
        : `__invalid_v2029_trigger_${index}`;
    });
}

function v2029ViewInventory(statements) {
  return statements
    .map((statement) => {
      const match = /^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+(v2029_[A-Za-z0-9_]+)\b/i.exec(
        oneLine(statement),
      );
      return (match?.[1] ?? "").toLowerCase();
    })
    .filter((name) => name !== "");
}

function v2029ViewsAreExact(
  sql,
  safeProjectionColumns = v2029BaseSafeUploadProjectionColumns,
) {
  const statements = topLevelSQLStatements(sql);
  const viewStatements = statements.filter((statement) =>
    /^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+v2029_/i.test(oneLine(statement)),
  );
  return (
    exactStringSet(v2029ViewInventory(viewStatements), v2029ExpectedViewNames) &&
    v2029SafeMetadataViewIsExact(
      viewStatements.find((statement) =>
        /^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+v2029_upload_safe_metadata\b/i.test(
          oneLine(statement),
        ),
      ) ?? "",
      safeProjectionColumns,
    ) &&
    v2029SupportAuthorityViewIsExact(
      viewStatements.find((statement) =>
        /^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+v2029_upload_support_authority\b/i.test(
          oneLine(statement),
        ),
      ) ?? "",
    )
  );
}

function v2029EffectiveViewStatements(statements) {
  const effective = new Map();
  for (const statement of statements) {
    const name = v2029ViewInventory([statement])[0] ?? "";
    if (name !== "") {
      effective.set(name, statement);
    }
  }
  return Array.from(effective.values());
}

function v2029EffectiveViewsAreExact(sql) {
  const statements = v2029EffectiveViewStatements(topLevelSQLStatements(sql));
  return v2029ViewsAreExact(
    statements.map((statement) => `${statement};`).join("\n"),
    v2029SafeUploadProjectionColumns,
  );
}

function v2029ViewStatementIsCanonical(statement) {
  const viewName = v2029ViewInventory([statement])[0] ?? "";
  if (viewName === "v2029_upload_safe_metadata") {
    return v2029SafeMetadataViewIsExact(
      statement,
      v2029BaseSafeUploadProjectionColumns,
    ) || v2029SafeMetadataViewIsExact(statement, v2029SafeUploadProjectionColumns);
  }
  if (viewName === "v2029_upload_support_authority") {
    return v2029SupportAuthorityViewIsExact(statement);
  }
  return false;
}

function v2029SafeMetadataViewIsExact(
  statement,
  expectedColumns = v2029BaseSafeUploadProjectionColumns,
) {
  const parsed =
    /^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+v2029_upload_safe_metadata\s+WITH\s*\(([^)]*)\)\s+AS\s+SELECT\s+([\s\S]*?)\s+FROM\s+upload_object\s+WHERE\s+([\s\S]*)$/i.exec(
      stripSQLComments(statement).trim(),
    );
  if (!parsed || !v2029ViewOptionsAreExact(parsed[1] ?? "")) {
    return false;
  }
  const columns = (parsed[2] ?? "")
    .split(",")
    .map((column) => oneLine(column).toLowerCase())
    .filter(Boolean);
  const predicates = splitTopLevelAnd(oneLine(parsed[3] ?? ""));
  return (
    exactStringSet(columns, expectedColumns) &&
    predicates.length === 2 &&
    v2029SQLExpressionIsExact(predicates[0] ?? "", "state <> 'deleted'") &&
    v2029SQLExpressionIsExact(predicates[1] ?? "", "deleted_at IS NULL")
  );
}

function v2029SupportAuthorityViewIsExact(statement) {
  if (!v2029ViewOptionsAreExact(
    /^CREATE\s+VIEW\s+v2029_upload_support_authority\s+WITH\s*\(([^)]*)\)/i.exec(
      stripSQLComments(statement).trim(),
    )?.[1] ?? "",
  )) {
    return false;
  }
  return (
    createHash("sha256")
      .update(oneLine(stripSQLComments(statement)), "utf8")
      .digest("hex") === v2029SupportAuthorityViewSHA256
  );
}

function v2029ViewOptionsAreExact(options) {
  return exactStringSet(
    options
      .split(",")
      .map((option) => oneLine(option).toLowerCase().replace(/\s*=\s*/g, "="))
      .filter(Boolean),
    ["security_barrier=true", "security_invoker=true"],
  );
}

function v2029RLSInventory(statements) {
  return statements
    .map((statement) =>
      /^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s+(ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.exec(
        oneLine(statement),
      ),
    )
    .filter(
      (match) =>
        match && v2029RepositoryTables.includes((match[1] ?? "").toLowerCase()),
    )
    .map(
      (match) =>
        `${(match?.[1] ?? "").toLowerCase()}:${(match?.[2] ?? "").toUpperCase()}`,
    );
}

function v2029TableNameIsCandidate(tableName) {
  return (
    v2029RepositoryTables.includes(tableName) ||
    /(?:^|_)v2_029(?:_|$)/i.test(tableName)
  );
}

function v2029IdentifierInspectionText(sql) {
  return decodePostgresUnicodeEscapes(stripSQLStringLiterals(sql));
}

function v2029InspectionText(sql) {
  const literals = sqlStringLiterals(sql);
  return [sql, literals.join(""), literals.join(" ")]
    .map(decodePostgresUnicodeEscapes)
    .join(" ");
}

function v2029SecurityDefinerFunctionDDLPresent(statement) {
  return [
    stripSQLStringLiterals(statement),
    ...v2029ExecutableDynamicSQL(statement),
  ].some(v2029SecurityDefinerFunctionDDL);
}

function v2029ExecutableDynamicSQL(statement) {
  const staticSQL = oneLine(stripSQLStringLiterals(statement));
  if (
    !/^(?:DO\b|CREATE\s+(?:OR\s+REPLACE\s+)?(?:FUNCTION|PROCEDURE)\b)/i.test(
      staticSQL,
    )
  ) {
    return [];
  }
  return sqlDollarQuotedBodies(statement).flatMap((body) => {
    const assignments = [];
    let executesVariable = false;
    const executions = topLevelSQLStatements(stripSQLComments(body)).flatMap((bodyStatement) => {
      const executable = stripSQLStringLiterals(bodyStatement);
      const assignment = /:=/.exec(executable);
      if (assignment) {
        assignments.push(
          ...v2029ExecutableSQLCandidates(
            bodyStatement.slice(assignment.index + assignment[0].length),
          ),
        );
      }
      const execute = /\bEXECUTE\b/i.exec(executable);
      if (!execute) {
        return [];
      }
      const expression = bodyStatement.slice(execute.index + execute[0].length);
      const variable = /^\s*([A-Za-z_][A-Za-z0-9_]*)\s*$/.exec(expression);
      if (variable) {
        executesVariable = true;
        return [];
      }
      return v2029ExecutableSQLCandidates(expression);
    });
    return executesVariable ? [...executions, ...assignments] : executions;
  });
}

function v2029ExecutableSQLCandidates(expression) {
  const formatted = v2029FormattedSQL(expression);
  if (formatted !== undefined) {
    return [formatted];
  }
  const fragments = sqlQuotedFragments(expression);
  if (fragments.length === 0) {
    return [];
  }
  let reconstructed = fragments[0].value;
  for (let index = 1; index < fragments.length; index++) {
    const gap = expression.slice(
      fragments[index - 1].end,
      fragments[index].start,
    );
    if (gap.replaceAll("||", "").trim() !== "") {
      reconstructed += " <dynamic> ";
    }
    reconstructed += fragments[index].value;
  }
  return [reconstructed];
}

function v2029FormattedSQL(expression) {
  const match = /^format\s*\(([\s\S]*)\)$/i.exec(
    v2029UnwrapExecutableExpression(expression),
  );
  if (!match) {
    return undefined;
  }
  const [templateExpression, ...argumentExpressions] = splitSQLTopLevel(
    match[1],
  );
  const template = sqlExecutableLiteral(templateExpression);
  if (template === undefined) {
    return "<dynamic>";
  }
  let nextArgument = 0;
  return template.replace(
    /%%|%(?:(\d+)\$)?[ILs]/gi,
    (placeholder, position) => {
      if (placeholder === "%%") {
        return "%";
      }
      const argumentIndex = position ? Number(position) - 1 : nextArgument++;
      return (
        sqlExecutableLiteral(argumentExpressions[argumentIndex]) ?? "<dynamic>"
      );
    },
  );
}

function v2029UnwrapExecutableExpression(expression) {
  let unwrapped = expression.trim();
  for (let count = 0; count < 4; count++) {
    const withoutCast = unwrapped
      .replace(
        /::\s*(?:pg_catalog\.)?(?:text|varchar|character\s+varying)\s*$/i,
        "",
      )
      .trim();
    if (withoutCast !== unwrapped) {
      unwrapped = withoutCast;
      continue;
    }
    const content = unwrapped.startsWith("(")
      ? balancedParenthesizedContent(unwrapped, 0)
      : "";
    if (content !== "" && unwrapped === `(${content})`) {
      unwrapped = content.trim();
      continue;
    }
    break;
  }
  return unwrapped;
}

function v2029SecurityDefinerFunctionDDL(sql) {
  const executable = oneLine(
    stripSQLStringLiterals(
      stripSQLComments(decodePostgresUnicodeEscapes(sql)),
    ),
  );
  const ddl =
    /^\s*CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+([\s\S]*?)\s*\([\s\S]*?\bSECURITY\s+DEFINER\b/i.exec(
      executable,
    );
  if (!ddl) {
    return false;
  }
  const target = ddl[1].trim();
  if (target.includes("<dynamic>")) {
    return true;
  }
  const identifier =
    /(?:^|\.\s*)(?:"((?:[^"]|"")*)"|([A-Za-z_][A-Za-z0-9_]*))$/.exec(
      target,
    );
  return /^v2029_/i.test(
    identifier?.[1]?.replaceAll('""', '"') ?? identifier?.[2] ?? "",
  );
}

function decodePostgresUnicodeEscapes(value) {
  return value.replace(
    /\\(?:\+([0-9A-Fa-f]{6})|([0-9A-Fa-f]{4}))/g,
    (_match, longCodePoint, shortCodePoint) => {
      const parsed = Number.parseInt(longCodePoint || shortCodePoint, 16);
      return Number.isSafeInteger(parsed) && parsed <= 0x10ffff
        ? String.fromCodePoint(parsed)
        : _match;
    },
  );
}

function v2029RegistryMutationStatement(statement) {
  const normalized = oneLine(statement);
  if (!/\bauth_step_up_action\b/i.test(v2029InspectionText(statement))) {
    return false;
  }
  return /^(?:INSERT|UPDATE|DELETE|MERGE|WITH|DO|CALL|SELECT|TRUNCATE|ALTER|DROP)\b/i.test(
    normalized,
  );
}

function v2029ActionScopedRegistryMutation(statement) {
  return (
    v2029RegistryMutationStatement(statement) &&
    sqlMentionsAnyIdentifier(v2029InspectionText(statement), [
      "v2_029_upload_disaster_restore",
      "v2_029_upload_support_case_bind",
    ])
  );
}

function v2029GlobalRegistryDestructiveStatement(statement) {
  const inspection = v2029InspectionText(statement);
  return (
    /\bauth_step_up_action\b/i.test(inspection) &&
    /\b(?:TRUNCATE|DROP)\b/i.test(inspection) &&
    /^(?:TRUNCATE|DROP|DO|CALL|SELECT|WITH)\b/i.test(oneLine(statement))
  );
}

function sqlMentionsAnyIdentifier(sql, identifiers) {
  return identifiers.some((identifier) =>
    new RegExp(`(?:^|[^A-Za-z0-9_])${escapeRegExp(identifier)}(?:$|[^A-Za-z0-9_])`, "i").test(
      sql,
    ),
  );
}

function v2029StatementMutatesOwnedRepository(
  statement,
  ownedIdentifiers,
) {
  const inspection = v2029InspectionText(statement);
  const ownedTables = v2029RepositoryTables;
  const tableTarget = `(?:public\\.)?(?:(?:U&)?")?(?:${ownedTables
    .map(escapeRegExp)
    .join("|")})(?:")?`;
  const identifierTarget = `(?:(?:U&)?")?(?:${ownedIdentifiers
    .map(escapeRegExp)
    .join("|")})(?:")?`;
  const mutatesOwnedTable = new RegExp(
    `\\b(?:INSERT\\s+INTO|UPDATE|DELETE\\s+FROM|MERGE\\s+INTO|TRUNCATE(?:\\s+TABLE)?|ALTER\\s+TABLE|DROP\\s+TABLE)\\s+(?:ONLY\\s+)?${tableTarget}\\b`,
    "i",
  ).test(inspection);
  const mutatesOwnedNamedObject = new RegExp(
    `\\b(?:CREATE|ALTER|DROP)\\s+(?:POLICY|INDEX|TRIGGER|VIEW|FUNCTION)\\s+(?:IF\\s+EXISTS\\s+|IF\\s+NOT\\s+EXISTS\\s+|OR\\s+REPLACE\\s+)?${identifierTarget}\\b`,
    "i",
  ).test(inspection);

  return (
    mutatesOwnedTable ||
    mutatesOwnedNamedObject ||
    v2029ExecutableDynamicSQL(statement).some((dynamicSQL) =>
      v2029StatementMutatesOwnedRepository(
        dynamicSQL,
        ownedIdentifiers,
      ),
    )
  );
}

function v2029RepositoryStatementIsCanonical(
  statement,
  expectedPolicyPairs,
  expectedIndexPairs,
) {
  const normalized = oneLine(statement);
  if (v2029FreshConstraintStatementIsAllowed(normalized)) {
    return true;
  }
  if (v2029VariantStorageStatementIsCanonical(statement)) {
    return true;
  }
  const table = /^CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s*\(/i.exec(
    normalized,
  );
  if (table) {
    return v2029RepositoryTables.includes((table[1] ?? "").toLowerCase());
  }
  const policy = /^CREATE\s+POLICY\s+([A-Za-z_][A-Za-z0-9_]*)\s+ON\s+([A-Za-z_][A-Za-z0-9_]*)\b/i.exec(
    normalized,
  );
  if (policy) {
    return expectedPolicyPairs.includes(
      `${(policy[2] ?? "").toLowerCase()}:${(policy[1] ?? "").toLowerCase()}`,
    );
  }
  const index = /^CREATE\s+(?:UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s+ON\s+([A-Za-z_][A-Za-z0-9_]*)\b/i.exec(
    normalized,
  );
  if (index) {
    return expectedIndexPairs.includes(
      `${(index[2] ?? "").toLowerCase()}:${(index[1] ?? "").toLowerCase()}`,
    );
  }
  const rls = /^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s+(ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.exec(
    normalized,
  );
  if (rls) {
    return v2029RepositoryTables.includes((rls[1] ?? "").toLowerCase());
  }
  if (/^INSERT\s+INTO\s+auth_step_up_action\b/i.test(normalized)) {
    return v2029ActionRegistrySeedIsExact(statement);
  }
  if (/^CREATE\s+TRIGGER\b/i.test(normalized)) {
    return exactStringSet(v2029TriggerInventory([statement]), [
      v2029ApprovalTransitionTrigger,
    ]);
  }
  if (/^CREATE\s+(?:OR\s+REPLACE\s+)?VIEW\s+v2029_/i.test(normalized)) {
    return v2029ViewStatementIsCanonical(statement);
  }
  const functionName = v2029CreatedFunctionName(statement);
  if (functionName !== "") {
    return (
      v2029ExpectedFunctionNames.includes(functionName) &&
      !/\bSECURITY\s+DEFINER\b/i.test(
        oneLine(stripSQLStringLiterals(stripSQLComments(statement))),
      )
    );
  }
  return false;
}

const v2029VariantStorageStatements = [
  `ALTER TABLE product_image_variant
     ADD COLUMN storage_reference_envelope bytea,
     ADD COLUMN opaque_reference char(64)`,
  `ALTER TABLE product_image_variant
     ADD CONSTRAINT product_image_variant_storage_ref_bounded
     CHECK (storage_reference_envelope IS NULL OR octet_length(storage_reference_envelope) BETWEEN 64 AND 4096),
     ADD CONSTRAINT product_image_variant_opaque_reference_check
     CHECK (opaque_reference IS NULL OR opaque_reference ~ '^[0-9a-f]{64}$')`,
  `CREATE UNIQUE INDEX product_image_variant_opaque_reference_unique
     ON product_image_variant (opaque_reference)
     WHERE opaque_reference IS NOT NULL`,
  `COMMENT ON COLUMN product_image_variant.storage_reference_envelope IS
     'Internal authenticated exact-version provider authority; forbidden from safe/public projections.'`,
  `COMMENT ON COLUMN product_image_variant.opaque_reference IS
     'Canonical lowercase lookup token authenticated with the full unchanged public reference.'`,
];

function v2029VariantStorageStatementIsCanonical(statement) {
  return v2029VariantStorageStatements.some((expected) =>
    v2029SQLExpressionIsExact(statement, expected),
  );
}

function v2029VariantStorageMigrationIsExact(sql) {
  if (!/--\s*\+goose\s+Up\b/i.test(sql) || !/--\s*\+goose\s+Down\b/i.test(sql)) {
    return false;
  }
  const activeStatements = topLevelSQLStatements(
    stripSQLComments(stripGooseDownSections(sql)),
  );
  const matchedStatements = activeStatements.map((statement) =>
    v2029VariantStorageStatements.findIndex((expected) =>
      v2029SQLExpressionIsExact(statement, expected),
    ),
  );
  const downSQL = stripSQLComments(
    sql.slice(sql.search(/--\s*\+goose\s+Down\b/i)),
  );
  return (
    activeStatements.length === v2029VariantStorageStatements.length &&
    exactStringSet(
      matchedStatements.map(String),
      v2029VariantStorageStatements.map((_, index) => String(index)),
    ) &&
    !/\b(?:ALTER|CREATE|DELETE|DROP|INSERT|TRUNCATE|UPDATE)\b/i.test(downSQL)
  );
}

function v2029FreshProduceMigrationIsExact(sql) {
  if (sql.trim() === "") {
    return false;
  }
  const [up, down = ""] = sql.split(/--\s*\+goose\s+Down\b/i);
  const activeUp = stripSQLComments(stripGooseDownSections(up));
  const activeDown = stripSQLComments(down);
  return (
    v2029FreshConstraintReplacementIsExact(
      activeUp,
      ["stock_sheet", "fresh_produce_sheet", "product_image"],
      [
        "uploads.stock_sheet.enabled",
        "uploads.fresh_produce_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    ) &&
    v2029FreshConstraintReplacementIsExact(
      activeDown,
      ["stock_sheet", "product_image"],
      [
        "uploads.stock_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    ) &&
    /\bDO\s+\$\$[\s\S]*\bFROM\s+upload_object\s+WHERE\s+kind\s*=\s*'fresh_produce_sheet'[\s\S]*\bFROM\s+upload_guard_policy\s+WHERE\s+guard_key\s*=\s*'uploads\.fresh_produce_sheet\.enabled'[\s\S]*\bRAISE\s+EXCEPTION\s+USING\s+ERRCODE\s*=\s*'23514'/i.test(
      activeDown,
    )
  );
}

function v2029FreshConstraintReplacementIsExact(
  sql,
  expectedKinds,
  expectedGuardKeys,
) {
  const statements = topLevelSQLStatements(sql).map(oneLine);
  const expected = [
    ["upload_object", "upload_object_kind_check", "kind", expectedKinds],
    [
      "upload_guard_policy",
      "upload_guard_policy_guard_key_check",
      "guard_key",
      expectedGuardKeys,
    ],
  ];
  return expected.every(([table, constraint, column, values]) => {
    const related = statements.filter((statement) =>
      new RegExp(
        `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+.*\\b${escapeRegExp(constraint)}\\b`,
        "i",
      ).test(statement),
    );
    if (related.length !== 3) {
      return false;
    }
    const drop = new RegExp(
      `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+DROP\\s+CONSTRAINT\\s+${escapeRegExp(constraint)}$`,
      "i",
    );
    const validate = new RegExp(
      `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+VALIDATE\\s+CONSTRAINT\\s+${escapeRegExp(constraint)}$`,
      "i",
    );
    const add = new RegExp(
      `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+ADD\\s+CONSTRAINT\\s+${escapeRegExp(constraint)}\\s+CHECK\\s*\\(\\s*${escapeRegExp(column)}\\s+IN\\s*\\(([^)]*)\\)\\s*\\)\\s+NOT\\s+VALID$`,
      "i",
    );
    const addMatch = related
      .map((statement) => add.exec(statement))
      .find(Boolean);
    return (
      related.filter((statement) => drop.test(statement)).length === 1 &&
      related.filter((statement) => validate.test(statement)).length === 1 &&
      addMatch !== undefined &&
      exactStringSet(sqlStringLiterals(addMatch[1] ?? ""), values)
    );
  });
}

function v2029QueryHasExactSheetKindPredicate(sql, queryName) {
  const queries = sqlcNamedQueries(sql, queryName);
  if (queries.length !== 1) {
    return false;
  }
  const matches = Array.from(
    queries[0].body.matchAll(/\bkind\s+IN\s*\(([^)]*)\)/gi),
  );
  return (
    matches.length === 1 &&
    exactStringSet(sqlStringLiterals(matches[0][1] ?? ""), [
      "stock_sheet",
      "fresh_produce_sheet",
    ])
  );
}

function v2029FreshConstraintStatementIsAllowed(statement) {
  const specs = [
    [
      "upload_object",
      "upload_object_kind_check",
      "kind",
      ["stock_sheet", "fresh_produce_sheet", "product_image"],
    ],
    [
      "upload_guard_policy",
      "upload_guard_policy_guard_key_check",
      "guard_key",
      [
        "uploads.stock_sheet.enabled",
        "uploads.fresh_produce_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    ],
  ];
  return specs.some(([table, constraint, column, values]) => {
    if (
      new RegExp(
        `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+(?:DROP|VALIDATE)\\s+CONSTRAINT\\s+${escapeRegExp(constraint)}$`,
        "i",
      ).test(statement)
    ) {
      return true;
    }
    const add = new RegExp(
      `^ALTER\\s+TABLE\\s+${escapeRegExp(table)}\\s+ADD\\s+CONSTRAINT\\s+${escapeRegExp(constraint)}\\s+CHECK\\s*\\(\\s*${escapeRegExp(column)}\\s+IN\\s*\\(([^)]*)\\)\\s*\\)\\s+NOT\\s+VALID$`,
      "i",
    ).exec(statement);
    return (
      add !== null &&
      exactStringSet(sqlStringLiterals(add[1] ?? ""), values)
    );
  });
}

function v2029MigrationFinalStateIsStrict(sql, expectedPolicyNames) {
  const statements = topLevelSQLStatements(sql);
  const statementsAreOwned = statements.every(v2029OwnedStatementIsAllowed);
  const alterTableStatements = statements.filter((statement) =>
    /^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?[A-Za-z_][A-Za-z0-9_]*\s+(?:ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.test(
      oneLine(statement),
    ),
  );
  const actualRLSStatements = alterTableStatements.map((statement, index) => {
    const match = /^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?([A-Za-z_][A-Za-z0-9_]*)\s+(ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.exec(
      oneLine(statement),
    );
    return match
      ? `${(match[1] ?? "").toLowerCase()}:${(match[2] ?? "").toUpperCase()}`
      : `__invalid_alter_table_${index}`;
  });
  const expectedRLSStatements = v2029UploadTables.flatMap((table) => [
    `${table}:ENABLE`,
    `${table}:FORCE`,
  ]);
  const rlsInventoryIsExact = exactStringSet(
    actualRLSStatements,
    expectedRLSStatements,
  );

  const forbiddenFinalStateStatement = statements.some((statement) =>
    /^(?:ALTER\s+POLICY|DROP\s+POLICY|DROP\s+TABLE|ALTER\s+INDEX|DROP\s+INDEX|ALTER\s+TRIGGER|DROP\s+TRIGGER|ALTER\s+VIEW|DROP\s+VIEW)\b/i.test(
      oneLine(statement),
    ),
  );
  const createPolicyStatements = statements.filter((statement) =>
    /^CREATE\s+POLICY\b/i.test(statement),
  );
  const actualPolicyPairs = createPolicyStatements.map((statement, index) => {
    const match = /^CREATE\s+POLICY\s+([A-Za-z_][A-Za-z0-9_]*)\s+ON\s+([A-Za-z_][A-Za-z0-9_]*)\b/i.exec(
      oneLine(statement),
    );
    return match
      ? `${(match[2] ?? "").toLowerCase()}:${(match[1] ?? "").toLowerCase()}`
      : `__unparsed_create_policy_${index}`;
  });
  const expectedPolicyPairs = Array.from(expectedPolicyNames.entries()).flatMap(
    ([table, policies]) =>
      policies.map((policyName) => `${table}:${policyName}`),
  );
  const policyInventoryIsExact = exactStringSet(
    actualPolicyPairs,
    expectedPolicyPairs,
  );
  const functionInventoryIsExact = exactStringSet(
    v2029FunctionInventory(statements),
    v2029ExpectedFunctionNames,
  );
  const triggerInventoryIsExact = exactStringSet(
    v2029TriggerInventory(statements),
    [v2029ApprovalTransitionTrigger],
  );
  const viewInventoryIsExact = exactStringSet(
    v2029ViewInventory(statements),
    v2029ExpectedViewNames,
  );
  return (
    statementsAreOwned &&
    rlsInventoryIsExact &&
    !forbiddenFinalStateStatement &&
    policyInventoryIsExact &&
    functionInventoryIsExact &&
    triggerInventoryIsExact &&
    viewInventoryIsExact &&
    v2029ViewsAreExact(sql) &&
    v2029AuthorityFunctionsAreExact(sql) &&
    v2029WorkerTimingFunctionsAreExact(sql) &&
    v2029WorkerEligibilityFunctionIsExact(sql) &&
    v2029FreshConstraintReplacementIsExact(
      sql,
      ["stock_sheet", "fresh_produce_sheet", "product_image"],
      [
        "uploads.stock_sheet.enabled",
        "uploads.fresh_produce_sheet.enabled",
        "uploads.product_image.enabled",
        "uploads.scan.enforce",
        "uploads.product_image.public_variants.enabled",
        "uploads.emergency_pause",
      ],
    )
  );
}

function v2029OwnedStatementIsAllowed(statement) {
  const normalized = oneLine(statement);
  return (
    /^CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?[A-Za-z_][A-Za-z0-9_]*\s*\(/i.test(
      normalized,
    ) ||
    /^CREATE\s+(?:UNIQUE\s+)?INDEX\s+(?:IF\s+NOT\s+EXISTS\s+)?[A-Za-z_][A-Za-z0-9_]*\s+ON\s+[A-Za-z_][A-Za-z0-9_]*\s*\(/i.test(
      normalized,
    ) ||
    /^ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?[A-Za-z_][A-Za-z0-9_]*\s+(?:ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.test(
      normalized,
    ) ||
    v2029FreshConstraintStatementIsAllowed(normalized) ||
    /^CREATE\s+POLICY\s+[A-Za-z_][A-Za-z0-9_]*\s+ON\s+[A-Za-z_][A-Za-z0-9_]*\b/i.test(
      normalized,
    ) ||
    exactStringSet(v2029TriggerInventory([statement]), [
      v2029ApprovalTransitionTrigger,
    ]) ||
    (/^CREATE\s+VIEW\s+v2029_/i.test(normalized) &&
      v2029ViewStatementIsCanonical(statement)) ||
    v2029ExpectedFunctionNames.includes(v2029CreatedFunctionName(statement)) ||
    /^INSERT\s+INTO\s+auth_step_up_action\b/i.test(normalized)
  );
}

function topLevelSQLStatements(sql) {
  const statements = [];
  let start = 0;
  let inSingleQuote = false;
  let inDoubleQuote = false;
  let dollarTag = "";
  for (let index = 0; index < sql.length; index++) {
    if (dollarTag !== "") {
      if (sql.startsWith(dollarTag, index)) {
        index += dollarTag.length - 1;
        dollarTag = "";
      }
      continue;
    }
    const char = sql[index];
    const next = sql[index + 1];
    if (inSingleQuote) {
      if (char === "'" && next === "'") {
        index++;
        continue;
      }
      if (char === "'") {
        inSingleQuote = false;
      }
      continue;
    }
    if (inDoubleQuote) {
      if (char === '"' && next === '"') {
        index++;
        continue;
      }
      if (char === '"') {
        inDoubleQuote = false;
      }
      continue;
    }
    if (char === "'") {
      inSingleQuote = true;
      continue;
    }
    if (char === '"') {
      inDoubleQuote = true;
      continue;
    }
    if (char === "$") {
      const match = /^\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$/.exec(
        sql.slice(index),
      );
      if (match) {
        dollarTag = match[0];
        index += dollarTag.length - 1;
        continue;
      }
    }
    if (char === ";") {
      const statement = sql.slice(start, index).trim();
      if (statement !== "") {
        statements.push(statement);
      }
      start = index + 1;
    }
  }
  if (inSingleQuote || inDoubleQuote || dollarTag !== "") {
    return [`__unparsed_sql__ ${sql}`];
  }
  const trailing = sql.slice(start).trim();
  if (trailing !== "") {
    statements.push(trailing);
  }
  return statements;
}

function normalizeSQLObjectName(value) {
  return value
    .replace(/\s*\.\s*/g, ".")
    .split(".")
    .map((part) => {
      const trimmed = part.trim();
      return trimmed.startsWith('"') && trimmed.endsWith('"')
        ? trimmed.slice(1, -1).replaceAll('""', '"')
        : trimmed;
    })
    .join(".")
    .toLowerCase();
}

function tableHasUUIDNotNullColumn(definition, columnName) {
  return new RegExp(
    `(?:^|,)\\s*${escapeRegExp(columnName)}\\s+UUID\\s+NOT\\s+NULL\\b`,
    "i",
  ).test(definition);
}

function tableHasExactPrimaryKey(definition, expectedColumns) {
  const matches = Array.from(
    definition.matchAll(/\bPRIMARY\s+KEY\s*\(([^)]*)\)/gi),
  );
  return (
    matches.length === 1 &&
    sqlColumnListMatches(matches[0][1] ?? "", expectedColumns)
  );
}

function namedForeignKeyMatches(
  definition,
  constraintName,
  expectedColumns,
  referencedTable,
  expectedReferencedColumns,
) {
  const pattern = new RegExp(
    `\\bCONSTRAINT\\s+${escapeRegExp(constraintName)}\\s+FOREIGN\\s+KEY\\s*\\(([^)]*)\\)\\s+REFERENCES\\s+${escapeRegExp(referencedTable)}\\s*\\(([^)]*)\\)`,
    "gi",
  );
  const matches = Array.from(definition.matchAll(pattern));
  return (
    matches.length === 1 &&
    sqlColumnListMatches(matches[0][1] ?? "", expectedColumns) &&
    sqlColumnListMatches(
      matches[0][2] ?? "",
      expectedReferencedColumns,
    )
  );
}

function namedUniqueConstraintMatches(
  definition,
  constraintName,
  expectedColumns,
) {
  const pattern = new RegExp(
    `\\bCONSTRAINT\\s+${escapeRegExp(constraintName)}\\s+UNIQUE\\s*\\(([^)]*)\\)`,
    "gi",
  );
  const matches = Array.from(definition.matchAll(pattern));
  return (
    matches.length === 1 &&
    sqlColumnListMatches(matches[0][1] ?? "", expectedColumns)
  );
}

function sqlColumnListMatches(actual, expected) {
  const actualColumns = actual
    .split(",")
    .map((column) => oneLine(column).toLowerCase())
    .filter(Boolean);
  const expectedColumns = expected.map((column) => column.toLowerCase());
  return (
    actualColumns.length === expectedColumns.length &&
    actualColumns.every((column, index) => column === expectedColumns[index])
  );
}

function exactInCheckConstraint(
  definition,
  constraintName,
  columnName,
  expectedValues,
) {
  const expression = oneLine(
    stripSQLComments(checkConstraintExpression(definition, constraintName)),
  );
  const structure = new RegExp(
    `^${escapeRegExp(columnName)}\\s+IN\\s*\\(\\s*'(?:[^']|'')*'(?:\\s*,\\s*'(?:[^']|'')*')*\\s*\\)$`,
    "i",
  );
  const actualValues = Array.from(
    expression.matchAll(/'((?:[^']|'')*)'/g),
  ).map((match) => (match[1] ?? "").replaceAll("''", "'"));
  return structure.test(expression) && exactStringSet(actualValues, expectedValues);
}

function exactCheckConstraintMatches(definition, constraintName, expected) {
  const expression = oneLine(
    stripSQLComments(checkConstraintExpression(definition, constraintName)),
  );
  return expression !== "" && expected.test(expression);
}

function exactEqualityCheckConstraint(
  definition,
  constraintName,
  columnName,
  expectedValue,
) {
  const expression = oneLine(
    stripSQLComments(checkConstraintExpression(definition, constraintName)),
  );
  return new RegExp(
    `^${escapeRegExp(columnName)}\\s*=\\s*'${escapeRegExp(expectedValue)}'$`,
    "i",
  ).test(expression);
}

function namedIndexMatches(sql, expected) {
  const executableCreateIndexSQL = topLevelSQLStatements(stripSQLComments(sql))
    .filter((statement) =>
      /^CREATE\s+(?:UNIQUE\s+)?INDEX\b/i.test(statement),
    )
    .map((statement) => `${statement};`)
    .join("\n");
  const pattern = new RegExp(
    `\\bCREATE\\s+(?:(UNIQUE)\\s+)?INDEX\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?${escapeRegExp(expected.name)}\\s+ON\\s+${escapeRegExp(expected.table)}\\s*\\(([^()]*)\\)\\s*(?:WHERE\\s+([^;]+?))?\\s*;`,
    "gi",
  );
  const matches = Array.from(executableCreateIndexSQL.matchAll(pattern));
  if (
    matches.length !== 1 ||
    Boolean(matches[0][1]) !== Boolean(expected.unique) ||
    !sqlColumnListMatches(matches[0][2] ?? "", expected.columns)
  ) {
    return false;
  }
  const actualPredicate = oneLine(matches[0][3] ?? "").toLowerCase();
  const expectedPredicate = oneLine(expected.predicate ?? "").toLowerCase();
  return actualPredicate === expectedPredicate;
}

function v2029PlatformPoliciesAreExact(sql) {
  const platformSentinel =
    "NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid";
  const nonPlatformTenant =
    "NULLIF(current_setting('app.tenant_id', true), '')::uuid <> '00000000-0000-0000-0000-000000000000'::uuid";
  const workerActor =
    "current_setting('app.actor_id', true) = 'service:v2-029-upload-worker'";
  const workerDiscovery = [
    platformSentinel,
    workerActor,
    "current_setting('app.platform_action', true) = 'v2_029_upload_worker_discover'",
    "v2029_upload_work_discoverable(kind, state, scan_state, processing_state, lease_owner, lease_expires_at, next_attempt_at, now())",
  ].join(" AND ");
  const workerResolve = [
    platformSentinel,
    workerActor,
    "current_setting('app.platform_action', true) = 'v2_029_upload_worker_resolve'",
    "current_setting('app.upload_worker_upload_id', true) = upload_id::text",
  ].join(" AND ");
  const workerObserve = [
    platformSentinel,
    workerActor,
    "current_setting('app.platform_action', true) = 'v2_029_upload_worker_observe'",
    "state = 'scan_queued'",
    "scan_state = 'queued'",
  ].join(" AND ");
  const supportBindContext =
    "v2029_upload_support_case_context_visible('v2_029_upload_support_case_bind', case_id, upload_id, binder_actor_id)";
  const supportResolveContext =
    "v2029_upload_support_case_context_visible('v2_029_upload_support_case_resolve', case_id, upload_id, binder_actor_id)";
  const supportBindSelect = [
    supportBindContext,
    "current_setting('app.two_person_request_id', true) = consumed_bind_request_id::text",
    "status = 'active'",
    "expires_at > now()",
  ].join(" AND ");
  const supportRevokeUsing = [
    supportBindContext,
    "status = 'active'",
    "expires_at > now()",
  ].join(" AND ");
  const supportRevokeCheck = [
    supportBindContext,
    "status = 'revoked'",
    "revoked_at IS NOT NULL",
  ].join(" AND ");
  const supportRevokeSelect = [
    supportBindContext,
    "status IN ('active', 'revoked')",
    "(status = 'revoked' OR expires_at > now())",
  ].join(" AND ");
  const supportResolveScope = [
    supportResolveContext,
    "status = 'active'",
    "expires_at > now()",
  ].join(" AND ");
  const approvalAuthority =
    "v2029_upload_support_bind_approval_visible(request_id, action_key, tenant_id, case_id, requester_actor_id)";
  const resolveApproval = [
    "action_key = 'v2_029_upload_support_case_bind'",
    "tenant_id IS NOT NULL",
    "status = 'executed'",
    "v2029_upload_support_case_context_visible('v2_029_upload_support_case_resolve', case_id, v2029_current_uuid_setting('app.support_upload_id'), requester_actor_id)",
    "EXISTS ( SELECT 1 FROM upload_support_case_scope binding WHERE binding.case_id = auth_two_person_approval.case_id AND binding.tenant_id = auth_two_person_approval.tenant_id AND binding.upload_id = v2029_current_uuid_setting('app.support_upload_id') AND binding.binder_actor_id = requester_actor_id AND binding.consumed_bind_request_id = request_id AND binding.consumed_target_hash = target_hash AND binding.status = 'active' AND binding.expires_at > now() )",
  ].join(" AND ");
  const lifecycleCapability = [
    "tenant_id IS NULL",
    "source = 'support_case'",
    "actor_id = v2029_current_uuid_setting('app.actor_id')",
    "case_id = v2029_current_uuid_setting('app.support_case_id')",
    "capability = current_setting('app.two_person_required_capability', true)",
    "status = 'active'",
    "(expires_at IS NULL OR expires_at > now())",
    nonPlatformTenant,
    "current_setting('app.two_person_lifecycle_action_key', true) = 'v2_029_upload_support_case_bind'",
    "((current_setting('app.two_person_lifecycle_operation', true) = 'request' AND capability = 'upload.metadata_read') OR (current_setting('app.two_person_lifecycle_operation', true) = 'approve' AND capability = 'governance.approval.approve'))",
    "v2029_current_uuid_setting('app.two_person_request_id') IS NOT NULL",
    "NULLIF(current_setting('app.two_person_target_hash', true), '') IS NOT NULL",
  ].join(" AND ");
  const lifecycleAuthority =
    "v2029_upload_two_person_lifecycle_visible(request_id, action_key, target_hash, tenant_id, case_id, requester_actor_id)";
  const lifecycleSelect = [
    lifecycleAuthority,
    "((current_setting('app.two_person_lifecycle_operation', true) = 'request' AND ((status IN ('requested', 'pending_approval', 'approved', 'expired') AND expires_at <= now()) OR (status IN ('requested', 'pending_approval', 'approved') AND expires_at > now()))) OR (current_setting('app.two_person_lifecycle_operation', true) = 'approve' AND status IN ('requested', 'pending_approval', 'approved', 'expired')))",
  ].join(" AND ");
  const lifecycleInsert = [
    "current_setting('app.two_person_lifecycle_operation', true) = 'request'",
    "request_id = v2029_current_uuid_setting('app.two_person_request_id')",
    lifecycleAuthority,
    "status = 'pending_approval'",
    "approver_actor_id IS NULL",
    "approved_at IS NULL",
    "executed_at IS NULL",
    "expires_at > now()",
  ].join(" AND ");
  const lifecycleUpdateUsing = [
    lifecycleAuthority,
    "((current_setting('app.two_person_lifecycle_operation', true) = 'approve' AND status IN ('requested', 'pending_approval', 'approved')) OR (current_setting('app.two_person_lifecycle_operation', true) = 'request' AND status IN ('requested', 'pending_approval', 'approved')))",
  ].join(" AND ");
  const lifecycleUpdateCheck = [
    lifecycleAuthority,
    "((current_setting('app.two_person_lifecycle_operation', true) = 'approve' AND status IN ('approved', 'expired')) OR (current_setting('app.two_person_lifecycle_operation', true) = 'request' AND status = 'expired' AND reason_code = 'two_person_required'))",
  ].join(" AND ");
  const proofUseAuthority = [
    "request_id = v2029_current_uuid_setting('app.two_person_request_id')",
    "v2029_upload_two_person_lifecycle_proof_use_visible(request_id, tenant_id, case_id)",
  ].join(" AND ");
  const supportResolveAuditAuthority = [
    "tenant_id = '00000000-0000-0000-0000-000000000000'::uuid",
    platformSentinel,
    "current_setting('app.platform_action', true) = 'v2_029_upload_support_case_resolve'",
    "current_setting('app.actor_id', true) = actor_id",
    "NULLIF(current_setting('app.request_id', true), '')::uuid = request_id",
    "actor_type = 'platform_member'",
    "capability = 'upload.metadata_read'",
    "action = 'authorization.exact_upload_support_case.resolved'",
    "target_type = 'upload_support_authority'",
    "decision IN ('allow', 'deny')",
    "reason IN ('exact_binding_verified', 'hidden')",
    "safe_diff = jsonb_build_object('authz_outcome', decision, 'response_shape_code', 'object.not_found')",
    "retention_class = 'security'",
  ].join(" AND ");
  const policies = [
    {
      name: "upload_object_platform_worker_discover_select",
      table: "upload_object",
      command: "SELECT",
      using: workerDiscovery,
      withCheck: "",
    },
    {
      name: "upload_object_platform_worker_resolve_select",
      table: "upload_object",
      command: "SELECT",
      using: workerResolve,
      withCheck: "",
    },
    {
      name: "upload_object_platform_worker_observe_select",
      table: "upload_object",
      command: "SELECT",
      using: workerObserve,
      withCheck: "",
    },
    {
      name: "auth_actor_capability_v2029_upload_lifecycle_select",
      table: "auth_actor_capability",
      command: "SELECT",
      using: lifecycleCapability,
      withCheck: "",
    },
    {
      name: "upload_support_case_scope_platform_bind_select",
      table: "upload_support_case_scope",
      command: "SELECT",
      using: supportBindSelect,
      withCheck: "",
    },
    {
      name: "upload_support_case_scope_platform_bind_insert",
      table: "upload_support_case_scope",
      command: "INSERT",
      using: "",
      withCheck: supportBindSelect,
    },
    {
      name: "upload_support_case_scope_platform_revoke_select",
      table: "upload_support_case_scope",
      command: "SELECT",
      using: supportRevokeSelect,
      withCheck: "",
    },
    {
      name: "upload_support_case_scope_platform_revoke_update",
      table: "upload_support_case_scope",
      command: "UPDATE",
      using: supportRevokeUsing,
      withCheck: supportRevokeCheck,
    },
    {
      name: "upload_support_case_scope_platform_resolve_select",
      table: "upload_support_case_scope",
      command: "SELECT",
      using: supportResolveScope,
      withCheck: "",
    },
    {
      name: "auth_two_person_approval_v2029_upload_bind_select",
      table: "auth_two_person_approval",
      command: "SELECT",
      using: approvalAuthority,
      withCheck: "",
    },
    {
      name: "auth_two_person_approval_v2029_upload_lifecycle_select",
      table: "auth_two_person_approval",
      command: "SELECT",
      using: lifecycleSelect,
      withCheck: "",
    },
    {
      name: "auth_two_person_approval_v2029_upload_lifecycle_insert",
      table: "auth_two_person_approval",
      command: "INSERT",
      using: "",
      withCheck: lifecycleInsert,
    },
    {
      name: "auth_two_person_approval_v2029_upload_lifecycle_update",
      table: "auth_two_person_approval",
      command: "UPDATE",
      using: lifecycleUpdateUsing,
      withCheck: lifecycleUpdateCheck,
    },
    {
      name: "auth_two_person_approval_v2029_upload_bind_update",
      table: "auth_two_person_approval",
      command: "UPDATE",
      using: approvalAuthority,
      withCheck: approvalAuthority,
    },
    {
      name: "auth_two_person_approval_v2029_upload_resolve_select",
      table: "auth_two_person_approval",
      command: "SELECT",
      using: resolveApproval,
      withCheck: "",
    },
    {
      name: "auth_two_person_approval_proof_use_v2029_upload_lifecycle_select",
      table: "auth_two_person_approval_proof_use",
      command: "SELECT",
      using: proofUseAuthority,
      withCheck: "",
    },
    {
      name: "auth_two_person_approval_proof_use_v2029_upload_lifecycle_insert",
      table: "auth_two_person_approval_proof_use",
      command: "INSERT",
      using: "",
      withCheck: proofUseAuthority,
    },
    {
      name: "auth_two_person_approval_proof_use_v2029_upload_lifecycle_delete",
      table: "auth_two_person_approval_proof_use",
      command: "DELETE",
      using: proofUseAuthority,
      withCheck: "",
    },
    {
      name: "api_audit_log_v2029_upload_support_resolve_select",
      table: "api_audit_log",
      command: "SELECT",
      using: supportResolveAuditAuthority,
      withCheck: "",
    },
    {
      name: "api_audit_log_v2029_upload_support_resolve_insert",
      table: "api_audit_log",
      command: "INSERT",
      using: "",
      withCheck: supportResolveAuditAuthority,
    },
  ];
  return (
    policies.every((policy) => v2029PolicyMatchesExact(sql, policy)) &&
    v2029AuthorityFunctionsAreExact(sql, platformSentinel) &&
    v2029WorkerTimingFunctionsAreExact(sql) &&
    v2029WorkerEligibilityFunctionIsExact(sql)
  );
}

function v2029AuthorityFunctionsAreExact(
  sql,
  platformSentinel = "NULLIF(current_setting('app.tenant_id', true), '')::uuid = '00000000-0000-0000-0000-000000000000'::uuid",
) {
  const uuidPattern =
    "^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$";
  const uuidSettingBody =
    `SELECT CASE WHEN current_setting(setting_name, true) ~* '${uuidPattern}' THEN current_setting(setting_name, true)::uuid ELSE NULL::uuid END;`;
  const actorMatchesRow = "row_actor_id = v2029_current_uuid_setting('app.actor_id')";
  const capabilityIsActive =
    "EXISTS ( SELECT 1 FROM auth_actor_capability capability WHERE capability.actor_id = row_actor_id AND capability.tenant_id IS NULL AND capability.source = 'support_case' AND capability.case_id = row_case_id AND capability.capability = 'upload.metadata_read' AND capability.status = 'active' AND (capability.expires_at IS NULL OR capability.expires_at > now()) )";
  const caseContextBody = [
    "SELECT expected_action IN ('v2_029_upload_support_case_bind', 'v2_029_upload_support_case_resolve')",
    platformSentinel,
    "current_setting('app.platform_action', true) = expected_action",
    "v2029_current_uuid_setting('app.support_case_id') = row_case_id",
    "v2029_current_uuid_setting('app.support_upload_id') = row_upload_id",
    actorMatchesRow,
    capabilityIsActive,
  ].join(" AND ") + ";";
  const safeUploadID = "v2029_current_uuid_setting('app.support_upload_id')";
  const bindApprovalBody = [
    "SELECT row_action_key = 'v2_029_upload_support_case_bind'",
    "row_tenant_id IS NOT NULL",
    "v2029_current_uuid_setting('app.support_upload_id') IS NOT NULL",
    "current_setting('app.two_person_request_id', true) = row_request_id::text",
    `v2029_upload_support_case_context_visible('v2_029_upload_support_case_bind', row_case_id, ${safeUploadID}, row_requester_actor_id)`,
  ].join(" AND ") + ";";
  const lifecycleBody = [
    "SELECT row_action_key = 'v2_029_upload_support_case_bind'",
    "row_tenant_id IS NOT NULL",
    "row_case_id IS NOT NULL",
    "row_tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid",
    "row_case_id = v2029_current_uuid_setting('app.support_case_id')",
    "row_action_key = current_setting('app.two_person_lifecycle_action_key', true)",
    "row_target_hash = current_setting('app.two_person_target_hash', true)",
    "(current_setting('app.two_person_lifecycle_operation', true) = 'request' OR row_request_id = v2029_current_uuid_setting('app.two_person_request_id'))",
    "((current_setting('app.two_person_lifecycle_operation', true) = 'request' AND current_setting('app.two_person_required_capability', true) = 'upload.metadata_read' AND row_requester_actor_id = v2029_current_uuid_setting('app.actor_id')) OR (current_setting('app.two_person_lifecycle_operation', true) = 'approve' AND current_setting('app.two_person_required_capability', true) = 'governance.approval.approve' AND row_requester_actor_id <> v2029_current_uuid_setting('app.actor_id')))",
    "EXISTS ( SELECT 1 FROM auth_actor_capability capability WHERE capability.actor_id = v2029_current_uuid_setting('app.actor_id') AND capability.tenant_id IS NULL AND capability.source = 'support_case' AND capability.case_id = row_case_id AND capability.capability = current_setting('app.two_person_required_capability', true) AND capability.status = 'active' AND (capability.expires_at IS NULL OR capability.expires_at > now()) )",
  ].join(" AND ") + ";";
  const lifecycleProofUseBody =
    "SELECT EXISTS ( SELECT 1 FROM auth_two_person_approval approval " +
    "WHERE approval.request_id = row_request_id " +
    "AND approval.tenant_id = row_tenant_id " +
    "AND approval.case_id = row_case_id " +
    "AND v2029_upload_two_person_lifecycle_visible(approval.request_id, approval.action_key, approval.target_hash, approval.tenant_id, approval.case_id, approval.requester_actor_id) );";

  const checks = {
    uuid: v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_current_uuid_setting"),
      uuidSettingBody,
    ),
    context: v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_support_case_context_visible"),
      caseContextBody,
    ),
    approval: v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_support_bind_approval_visible"),
      bindApprovalBody,
    ),
    lifecycle: v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_two_person_lifecycle_visible"),
      lifecycleBody,
    ),
    lifecycleProofUse: v2029SQLExpressionIsExact(
      functionDefinition(
        sql,
        "v2029_upload_two_person_lifecycle_proof_use_visible",
      ),
      lifecycleProofUseBody,
    ),
    transitionGuard: v2029ApprovalTransitionGuardIsExact(sql),
    invoker: topLevelSQLStatements(sql).every(
      (statement) => !v2029SecurityDefinerFunctionDDLPresent(statement),
    ),
  };
  return Object.values(checks).every(Boolean);
}

function v2029ApprovalTransitionGuardIsExact(sql) {
  const headers = Array.from(
    sql.matchAll(
      /CREATE\s+OR\s+REPLACE\s+FUNCTION\s+v2029_guard_upload_two_person_transition\s*\(\s*\)\s*RETURNS\s+TRIGGER\s*LANGUAGE\s+plpgsql\s*AS\s+\$\$/gi,
    ),
  );
  if (headers.length !== 1) {
    return false;
  }
  const normalizedBody = oneLine(
    stripSQLComments(
      functionDefinition(sql, "v2029_guard_upload_two_person_transition"),
    ),
  );
  return (
    createHash("sha256").update(normalizedBody, "utf8").digest("hex") ===
    v2029ApprovalTransitionGuardBodySHA256
  );
}

function v2029WorkerTimingFunctionsAreExact(sql) {
  return (
    v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_observed_at_is_current"),
      "SELECT observed_at IS NOT NULL AND observed_at BETWEEN statement_timestamp() - INTERVAL '5 seconds' AND statement_timestamp() + INTERVAL '5 seconds';",
    ) &&
    v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_lease_window_valid"),
      "SELECT v2029_upload_observed_at_is_current(observed_at) AND proposed_expiry = observed_at + INTERVAL '2 minutes';",
    ) &&
    v2029SQLExpressionIsExact(
      functionDefinition(sql, "v2029_upload_retry_window_valid"),
      "SELECT v2029_upload_observed_at_is_current(observed_at) AND proposed_attempt >= observed_at + INTERVAL '5 seconds' AND proposed_attempt <= observed_at + INTERVAL '5 minutes';",
    )
  );
}

function v2029WorkerEligibilityFunctionIsExact(sql) {
  const body = [
    "SELECT CASE",
    "WHEN row_state = 'scan_queued' THEN row_scan_state = 'queued' AND row_lease_owner IS NULL AND row_lease_expires_at IS NULL AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at",
    "WHEN row_state = 'scanning' THEN row_scan_state = 'queued' AND row_lease_owner IS NOT NULL AND row_lease_expires_at <= observed_at",
    "WHEN row_state = 'processing' AND row_processing_state = 'queued' THEN row_scan_state = 'clean' AND row_lease_owner IS NULL AND row_lease_expires_at IS NULL AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at",
    "WHEN row_state = 'processing' AND row_processing_state = 'blocked_by_policy' THEN row_kind = 'product_image' AND row_scan_state = 'clean' AND ((row_lease_owner IS NULL AND row_lease_expires_at IS NULL AND COALESCE(row_next_attempt_at, '-infinity'::timestamptz) <= observed_at) OR (row_lease_owner IS NOT NULL AND row_lease_expires_at <= observed_at))",
    "WHEN row_state = 'processing' AND row_processing_state = 'in_progress' THEN row_scan_state = 'clean' AND row_lease_owner IS NOT NULL AND row_lease_expires_at <= observed_at",
    "ELSE false END;",
  ].join(" ");
  return v2029SQLExpressionIsExact(
    functionDefinition(sql, "v2029_upload_work_discoverable"),
    body,
  );
}

function v2029PolicyMatchesExact(sql, expected) {
  const policy = policyDefinition(sql, expected.name, expected.table);
  const commands = Array.from(
    policy.matchAll(/\bFOR\s+(ALL|SELECT|INSERT|UPDATE|DELETE)\b/gi),
  ).map((match) => (match[1] ?? "").toUpperCase());
  if (
    policy === "" ||
    commands.length !== 1 ||
    commands[0] !== expected.command
  ) {
    return false;
  }
  const using = parenthesizedClauseAfter(policy, /\bUSING\b/i);
  const withCheck = parenthesizedClauseAfter(policy, /\bWITH\s+CHECK\b/i);
  return (
    v2029SQLExpressionIsExact(using, expected.using) &&
    v2029SQLExpressionIsExact(withCheck, expected.withCheck)
  );
}

function v2029SQLExpressionIsExact(actual, expected) {
  const normalize = (value) => {
    const literals = [];
    const protectedSQL = oneLine(value).replace(
      /'(?:[^']|'')*'/g,
      (literal) => {
        const placeholder = `__v2029_literal_${literals.length}__`;
        literals.push([placeholder, literal]);
        return placeholder;
      },
    );
    let normalized = protectedSQL
      .toLowerCase()
      .replace(/\s*([(),])\s*/g, "$1")
      .replace(/\s*(::|<=|>=|=|~)\s*/g, "$1");
    for (const [placeholder, literal] of literals) {
      normalized = normalized.replaceAll(placeholder, literal);
    }
    return normalized;
  };
  return normalize(actual) === normalize(expected);
}

function v2029CheckConstraintIsExact(definition, constraintName, expected) {
  return v2029SQLExpressionIsExact(
    checkConstraintExpression(definition, constraintName),
    expected,
  );
}

function splitTopLevelAnd(expression) {
  const terms = [];
  let start = 0;
  let depth = 0;
  let inSingleQuote = false;
  for (let index = 0; index < expression.length; index++) {
    const char = expression[index];
    const next = expression[index + 1];
    if (inSingleQuote) {
      if (char === "'" && next === "'") {
        index++;
        continue;
      }
      if (char === "'") {
        inSingleQuote = false;
      }
      continue;
    }
    if (char === "'") {
      inSingleQuote = true;
      continue;
    }
    if (char === "(") {
      depth++;
      continue;
    }
    if (char === ")") {
      depth--;
      if (depth < 0) {
        return [];
      }
      continue;
    }
    if (
      depth === 0 &&
      expression.slice(index, index + 3).toUpperCase() === "AND" &&
      /[^A-Za-z0-9_]/.test(expression[index - 1] ?? " ") &&
      /[^A-Za-z0-9_]/.test(expression[index + 3] ?? " ")
    ) {
      terms.push(expression.slice(start, index).trim());
      start = index + 3;
      index += 2;
    }
  }
  if (inSingleQuote || depth !== 0) {
    return [];
  }
  terms.push(expression.slice(start).trim());
  return terms.filter(Boolean);
}

function v2029QueryClassificationIsExact(sql) {
  const classified = [
    ...v2029TenantScopedQueryNames,
    ...v2029WorkerQueryNames,
    ...v2029SupportQueryNames,
    ...v2029RecoveryQueryNames,
  ];
  const queries = sqlcNamedQueries(sql);
  return (
    new Set(classified).size === classified.length &&
    exactStringSet(
      queries.map((query) => query.name),
      classified,
    ) &&
    v2029VariantInsertAuthorityIsStrict(sql)
  );
}

function v2029VariantInsertAuthorityIsStrict(sql) {
  const definitions = sqlcNamedQueries(sql, "InsertV2029ProductImageVariantSet");
  if (definitions.length !== 1) {
    return false;
  }
  const body = stripSQLComments(definitions[0].body).replace(/\s+/g, " ");
  const fenceStart = body.indexOf("AND NOT EXISTS ( SELECT 1 FROM variant_input input WHERE ");
  const insertStart = body.indexOf(" ) INSERT INTO product_image_variant", fenceStart);
  if (fenceStart < 0 || insertStart < 0) {
    return false;
  }
  const fence = body.slice(fenceStart, insertStart);
  return fence === [
    "AND NOT EXISTS ( SELECT 1 FROM variant_input input WHERE",
    "input.storage_reference_envelope IS NULL",
    "OR octet_length(input.storage_reference_envelope) NOT BETWEEN 64 AND 4096",
    "OR input.opaque_reference IS NULL",
    "OR input.opaque_reference !~ '^[0-9a-f]{64}$'",
    "OR input.public_reference IS NULL",
    "OR right(input.public_reference, length(input.opaque_reference) + 1) IS DISTINCT FROM '/' || input.opaque_reference )",
  ].join(" ");
}

function v2029TenantQueryScopeIsStrict(sql) {
  const valueScopedQueries = new Map([
    ["CreateV2029UploadObject", "upload_object"],
    ["UpsertV2029UploadGuardPolicy", "upload_guard_policy"],
  ]);
  const positionalScopeQueries = new Set(["GetV2029UploadSafeMetadata"]);
  const aliasedScopeQueries = new Map([
    ["GetV2029CleanProductImageReadiness", "safe"],
    ["InsertV2029ProductImageVariantSet", "upload"],
    ["ListV2029VariantOriginCandidates", "variant"],
  ]);
  return v2029TenantScopedQueryNames.every((queryName) => {
    const queries = sqlcNamedQueries(sql, queryName);
    if (queries.length !== 1) {
      return false;
    }
    const body = stripSQLComments(queries[0].body);
    const valueTable = valueScopedQueries.get(queryName);
    if (valueTable) {
      return v2029InsertValuesCarryScope(body, valueTable);
    }
    if (positionalScopeQueries.has(queryName)) {
      return v2029QueryHasPositionalScopePredicates(body);
    }
    return v2029QueryHasNamedScopePredicates(
      body,
      aliasedScopeQueries.get(queryName) ?? "",
    );
  });
}

function v2029RecoveryQueryScopeIsStrict(sql) {
  const exactScopeQueries = new Map([
    ["HasV2029RecoveryScopeLineage", [""]],
    ["HasV2029RecoveryTargetLease", [""]],
    ["ListV2029RecoveryInventory", ["upload", "variant"]],
    ["ResealV2029RecoveryUploadObject", [""]],
    ["ResealV2029RecoveryProductImageVariant", [""]],
  ]);
  const idempotencyQueries = [
    "GetV2029RecoveryIdempotencyForUpdate",
    "CheckpointV2029RecoveryApply",
    "CompleteV2029RecoveryApply",
  ];
  return Array.from(exactScopeQueries.entries()).every(([queryName, aliases]) => {
    const queries = sqlcNamedQueries(sql, queryName);
    return queries.length === 1 &&
      aliases.every((alias) =>
        v2029QueryHasNamedScopePredicates(
          stripSQLComments(queries[0].body),
          alias,
        )
      );
  }) && idempotencyQueries.every((queryName) => {
    const queries = sqlcNamedQueries(sql, queryName);
    if (queries.length !== 1) {
      return false;
    }
    const body = stripSQLComments(queries[0].body);
    return [
      ["tenant_id", "tenant_id", "uuid"],
      ["scope", "scope", "text"],
      ["key", "key", "text"],
    ].every(([column, parameter, cast]) =>
      new RegExp(
        `(?:WHERE|AND)\\s+${column}\\s*=\\s*@${parameter}::${cast}\\b`,
        "i",
      ).test(body),
    );
  });
}

function v2029InsertValuesCarryScope(sql, tableName) {
  return new RegExp(
    `INSERT\\s+INTO\\s+${escapeRegExp(tableName)}\\s*\\(\\s*tenant_id\\s*,\\s*store_id\\s*,\\s*outlet_id\\b[\\s\\S]*?\\)\\s*(?:VALUES|SELECT)\\s*\\(?(?:\\s*)@tenant_id::uuid\\s*,\\s*@store_id::uuid\\s*,\\s*@outlet_id::uuid\\b`,
    "i",
  ).test(sql);
}

function v2029QueryHasNamedScopePredicates(sql, alias) {
  const qualifier = alias === "" ? "" : `${escapeRegExp(alias)}\\s*\\.\\s*`;
  return ["tenant", "store", "outlet"].every((scope) =>
    new RegExp(
      `(?:WHERE|AND)\\s+${qualifier}${scope}_id\\s*=\\s*@${scope}_id::uuid\\b`,
      "i",
    ).test(sql),
  );
}

function v2029QueryHasPositionalScopePredicates(sql) {
  return [
    ["tenant_id", "$1"],
    ["store_id", "$2"],
    ["outlet_id", "$3"],
  ].every(([column, parameter]) =>
    new RegExp(
      `(?:WHERE|AND)\\s+${column}\\s*=\\s*${escapeRegExp(parameter)}\\b`,
      "i",
    ).test(sql),
  );
}

function v2029WorkerRecoveryQueriesAreStrict(sql) {
  const discovery = sqlcNamedQueries(
    sql,
    "DiscoverV2029UploadWorkCandidates",
  );
  const takeover = sqlcNamedQueries(
    sql,
    "TakeOverV2029ExpiredBlockedImageWork",
  );
  if (
    discovery.length !== 1 ||
    discovery[0].command.toLowerCase() !== "many" ||
    takeover.length !== 1 ||
    takeover[0].command.toLowerCase() !== "one"
  ) {
    return false;
  }
  const discoverySQL = oneLine(discovery[0].body);
  const takeoverSQL = oneLine(takeover[0].body);
  const sharedEligibilityQueries = [
    "ClaimV2029ScanWork",
    "ClaimV2029ProcessingWork",
    "ClaimV2029BlockedImageWork",
    "TakeOverV2029ExpiredScanWork",
    "TakeOverV2029ExpiredProcessingWork",
    "TakeOverV2029ExpiredBlockedImageWork",
  ];
  return (
    /WHERE\s+v2029_upload_work_discoverable\s*\(\s*kind\s*,\s*state\s*,\s*scan_state\s*,\s*processing_state\s*,\s*lease_owner\s*,\s*lease_expires_at\s*,\s*next_attempt_at\s*,\s*@now_at::timestamptz\s*\)/i.test(discoverySQL) &&
    sharedEligibilityQueries.every((queryName) => {
      const queries = sqlcNamedQueries(sql, queryName);
      return (
        queries.length === 1 &&
        oneLine(queries[0].body).includes("v2029_upload_work_discoverable(")
      );
    }) &&
    [
      "UPDATE upload_object",
      "kind = 'product_image'",
      "state = 'processing'",
      "processing_state = 'blocked_by_policy'",
      "scan_state = 'clean'",
      "work_version = @expected_work_version",
      "lease_expires_at <= @now_at",
      "lease_owner = @lease_owner",
      "lease_expires_at = @lease_expires_at",
      "next_attempt_at = NULL",
      "attempt_count = attempt_count + 1",
      "work_version = work_version + 1",
      "v2029_upload_work_discoverable(",
    ].every((required) => takeoverSQL.includes(required))
  );
}

function v2029WorkerTimingQueriesAreStrict(sql) {
  const leaseQueries = [
    "ClaimV2029ScanWork",
    "ClaimV2029ProcessingWork",
    "ClaimV2029BlockedImageWork",
    "TakeOverV2029ExpiredScanWork",
    "TakeOverV2029ExpiredProcessingWork",
    "TakeOverV2029ExpiredBlockedImageWork",
  ];
  const retryQueries = [
    "RequeueV2029ScannerTimeout",
    "RequeueV2029ProcessingFailure",
    "MarkV2029UploadProcessingBlocked",
    "ReleaseV2029BlockedImageWork",
  ];
  const observedQueries = new Map([
    ["MarkV2029UploadScanClean", "updated_at"],
    ["GetV2029ClaimedUploadWork", "now_at"],
    ["MarkV2029UploadQuarantined", "updated_at"],
    ["FailV2029UploadScanValidation", "updated_at"],
    ["ResumeV2029BlockedImageProcessing", "updated_at"],
    ["CompleteV2029UploadProcessing", "ready_at"],
    ["FailV2029UploadProcessing", "updated_at"],
  ]);
  return (
    leaseQueries.every((queryName) =>
      v2029QueryHasSingleCall(
        sql,
        queryName,
        String.raw`v2029_upload_lease_window_valid\s*\(\s*@now_at::timestamptz\s*,\s*@lease_expires_at::timestamptz\s*\)`,
      ),
    ) &&
    retryQueries.every((queryName) =>
      v2029QueryHasSingleCall(
        sql,
        queryName,
        String.raw`v2029_upload_retry_window_valid\s*\(\s*@updated_at::timestamptz\s*,\s*@next_attempt_at::timestamptz\s*\)`,
      ),
    ) &&
    Array.from(observedQueries.entries()).every(([queryName, parameter]) =>
      v2029QueryHasSingleCall(
        sql,
        queryName,
        `v2029_upload_observed_at_is_current\\s*\\(\\s*@${parameter}::timestamptz\\s*\\)`,
      ),
    )
  );
}

function v2029QueryHasSingleCall(sql, queryName, callPattern) {
  const queries = sqlcNamedQueries(sql, queryName);
  if (queries.length !== 1) {
    return false;
  }
  return (
    Array.from(queries[0].body.matchAll(new RegExp(callPattern, "gi"))).length ===
    1
  );
}

function v2029ReadProjectionQueriesAreStrict(sql) {
  return (
    v2029SafeViewConsumerIsStrict(sql, {
      name: "GetV2029UploadSafeMetadata",
      predicates: [
        "tenant_id = $1",
        "store_id = $2",
        "outlet_id = $3",
        "upload_id = $4",
      ],
    }) &&
    v2029NamedQueryBodyIsExact(
      sql,
      "GetV2029ReadyStockSheetSourceCandidate",
      "one",
      "SELECT tenant_id, store_id, outlet_id, upload_id, kind, state, scan_state, processing_state, detected_content_type, final_size_bytes, content_sha256, ready_at, storage_reference_envelope FROM upload_object WHERE tenant_id = @tenant_id::uuid AND store_id = @store_id::uuid AND outlet_id = @outlet_id::uuid AND upload_id = @upload_id::uuid",
    ) &&
    v2029SafeViewConsumerIsStrict(sql, {
      name: "GetV2029CleanStockSheetReadiness",
      predicates: [
        "tenant_id = @tenant_id::uuid",
        "store_id = @store_id::uuid",
        "outlet_id = @outlet_id::uuid",
        "upload_id = @upload_id::uuid",
        "kind IN ('stock_sheet', 'fresh_produce_sheet')",
        "state = 'ready'",
        "scan_state = 'clean'",
        "processing_state = 'complete'",
      ],
    }) &&
    v2029SafeViewConsumerIsStrict(sql, {
      name: "GetV2029CleanProductImageReadiness",
      predicates: [
        "safe.tenant_id = @tenant_id::uuid",
        "safe.store_id = @store_id::uuid",
        "safe.outlet_id = @outlet_id::uuid",
        "safe.upload_id = @upload_id::uuid",
        "safe.kind = 'product_image'",
        "safe.state = 'ready'",
        "safe.scan_state = 'clean'",
        "safe.processing_state = 'complete'",
        "(SELECT COUNT(*) FROM product_image_variant variant WHERE variant.tenant_id = safe.tenant_id AND variant.store_id = safe.store_id AND variant.outlet_id = safe.outlet_id AND variant.parent_upload_id = safe.upload_id) = 3",
      ],
    }) &&
    v2029NamedQueryBodyIsExact(
      sql,
      "ListV2029VariantOriginCandidates",
      "many",
      "SELECT variant.tenant_id, variant.store_id, variant.outlet_id, variant.variant_id, variant.parent_upload_id, variant.variant_name, variant.content_sha256, variant.public_reference, variant.storage_reference_envelope, variant.opaque_reference, parent.kind AS parent_kind, parent.state AS parent_state, parent.scan_state AS parent_scan_state, parent.processing_state AS parent_processing_state FROM product_image_variant variant JOIN upload_object parent ON parent.tenant_id = variant.tenant_id AND parent.store_id = variant.store_id AND parent.outlet_id = variant.outlet_id AND parent.upload_id = variant.parent_upload_id AND parent.kind = variant.parent_kind WHERE variant.tenant_id = @tenant_id::uuid AND variant.store_id = @store_id::uuid AND variant.outlet_id = @outlet_id::uuid AND variant.opaque_reference = @opaque_reference::char(64) ORDER BY variant.variant_id LIMIT 2",
    )
  );
}

function v2029SafeViewConsumerIsStrict(sql, expected) {
  const queries = sqlcNamedQueries(sql, expected.name);
  if (queries.length !== 1 || queries[0].command.toLowerCase() !== "one") {
    return false;
  }
  const executable = stripSQLComments(queries[0].body).trim();
  if (!executable.endsWith(";")) {
    return false;
  }
  const statements = executable
    .split(";")
    .map((statement) => statement.trim())
    .filter(Boolean);
  if (statements.length !== 1) {
    return false;
  }
  const select =
    /^SELECT\s+safe\s*\.\s*\*\s+FROM\s+v2029_upload_safe_metadata\s+safe\s+WHERE\b([\s\S]*)$/i.exec(
      statements[0],
    );
  if (!select || /\bupload_object\b/i.test(statements[0])) {
    return false;
  }
  const predicates = splitTopLevelAnd(oneLine(select[1] ?? ""));
  return (
    predicates.length === expected.predicates.length &&
    predicates.every((predicate, index) =>
      v2029SQLExpressionIsExact(predicate, expected.predicates[index] ?? ""),
    )
  );
}

function v2029SupportAuthorityConsumersAreStrict(sql) {
  return (
    v2029NamedQueryBodyIsExact(
      sql,
      "GetV2029ExactUploadSupportCaseBinding",
      "one",
      "SELECT binding.* FROM upload_support_case_scope binding JOIN v2029_upload_support_authority authority ON authority.case_id = binding.case_id AND authority.tenant_id = binding.tenant_id AND authority.store_id = binding.store_id AND authority.outlet_id = binding.outlet_id AND authority.upload_id = binding.upload_id WHERE authority.case_id = @case_id::uuid AND authority.upload_id = @upload_id::uuid AND authority.binder_actor_id = @actor_id::uuid AND authority.consumed_bind_request_id = @two_person_request_id::uuid",
    ) &&
    v2029NamedQueryBodyIsExact(
      sql,
      "ResolveV2029UploadSupportCase",
      "one",
      "SELECT authority.tenant_id::text AS tenant_id, authority.store_id::text AS store_id, authority.outlet_id::text AS outlet_id, authority.upload_id::text AS upload_id FROM v2029_upload_support_authority authority WHERE authority.case_id = @case_id::uuid AND authority.upload_id = @upload_id::uuid AND authority.binder_actor_id = @actor_id::uuid",
    )
  );
}

function v2029NamedQueryBodyIsExact(sql, queryName, command, expectedBody) {
  const queries = sqlcNamedQueries(sql, queryName);
  if (
    queries.length !== 1 ||
    queries[0].command.toLowerCase() !== command.toLowerCase()
  ) {
    return false;
  }
  const executable = stripSQLComments(queries[0].body).trim();
  if (!executable.endsWith(";")) {
    return false;
  }
  const statements = executable
    .split(";")
    .map((statement) => statement.trim())
    .filter(Boolean);
  return (
    statements.length === 1 &&
    v2029SQLExpressionIsExact(statements[0] ?? "", expectedBody)
  );
}

function sqlcNamedQueries(sql, queryName = "") {
  const marker =
    /^[ \t]*--[ \t]*name:[ \t]*([A-Za-z_][A-Za-z0-9_]*)[ \t]+:([A-Za-z_][A-Za-z0-9_]*)[ \t]*$/gm;
  const markers = Array.from(sql.matchAll(marker));
  return markers
    .map((match, index) => ({
      name: match[1] ?? "",
      command: match[2] ?? "",
      body: sql.slice(
        (match.index ?? 0) + match[0].length,
        markers[index + 1]?.index ?? sql.length,
      ),
    }))
    .filter((query) => queryName === "" || query.name === queryName);
}

function v2024CatalogChecks(sql) {
  const tableMap = Object.fromEntries(
    v2024CatalogTables.map((tableName) => [
      tableName,
      tableDefinition(sql, tableName),
    ]),
  );
  return [
    check(
      v2024CatalogTablesPresent(tableMap),
      "DRIFT-DB-V2-024-CATALOG-TABLES",
      "V2-024 catalog core tables preserve tenant, store, and outlet scope with same-scope foreign keys.",
      "Add store, outlet, category, product, listing, stock_snapshot, and catalog_publish_ledger tables with tenant/store/outlet scoped keys and same-scope foreign keys.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024CatalogRLSPresent(sql),
      "DRIFT-DB-V2-024-CATALOG-RLS",
      "V2-024 catalog tables enable and force tenant RLS using app.tenant_id.",
      "Enable and force RLS on every V2-024 catalog table with a strict tenant isolation policy using transaction-local app.tenant_id.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024CatalogMoneyAndQuantityPresent(tableMap),
      "DRIFT-DB-V2-024-MONEY-QUANTITY",
      "V2-024 stores prices as integer paise and stock quantity as fixed-scale text without float columns.",
      "Use integer *_paise columns with non-negative checks and fixed-scale text quantity_available; do not use real, double precision, float, numeric, or decimal columns for V2-024 money or quantity.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024ListingMRPCheckPresent(tableMap.listing),
      "DRIFT-DB-V2-024-LISTING-MRP",
      "V2-024 listing rejects selling price above MRP where MRP applies.",
      "Add listing_selling_price_not_above_mrp_check enforcing selling_price_paise <= mrp_paise when both are present.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024PublishedListingPriceRequiredPresent(tableMap.listing),
      "DRIFT-DB-V2-024-PUBLISHED-PRICE",
      "V2-024 published listings require a selling price before storefront or checkout reads can return them.",
      "Add listing_published_selling_price_required_check enforcing status <> 'published' OR selling_price_paise IS NOT NULL.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024PublishLedgerPresent(tableMap.catalog_publish_ledger),
      "DRIFT-DB-V2-024-PUBLISH-LEDGER",
      "V2-024 catalog_publish_ledger stores source lineage, safe hashes, durable row/mutation counts, idempotency hash, and repair classifications.",
      "Add catalog_publish_ledger source_import_run_id, actor and approver ids, approved_at, before/after hashes, row counts, created/updated mutation counts, idempotency_key_hash, applied-only count matching, and applied/failed/repair/rollback classification constraints.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024PublishApprovalEvidencePresent(
        tableMap.catalog_publish_approval_evidence,
      ),
      "DRIFT-DB-V2-024-PUBLISH-APPROVAL-EVIDENCE",
      "V2-024 catalog_publish_approval_evidence preserves tenant-scoped approved publish evidence for apply-time verification.",
      "Add catalog_publish_approval_evidence with scoped primary key, outlet foreign key, safe approval ref/hash/actor/state/count constraints, tenant RLS, and source import lookup index.",
      [v2024CatalogMigrationPath],
    ),
    check(
      v2024CatalogIndexesPresent(sql),
      "DRIFT-DB-V2-024-CATALOG-INDEXES",
      "V2-024 catalog tables have scoped lookup, publish lineage, stock, and duplicate review indexes.",
      "Add scoped indexes for category sort, product barcode/local SKU lookup and duplicate review, published listings by category, stock by listing, source import lineage, and publish ledger lookup.",
      [v2024CatalogMigrationPath],
    ),
  ];
}

function v2025CatalogImportChecks(
  migrationSQL,
  workflowRepairSQL,
  migrationNames,
) {
  const expectedNames = [
    "202607300025_v2_025_catalog_import_publish.sql",
    "202607310025_v2_025_workflow_foundation_repair.sql",
  ];
  return [
    check(
      migrationNames.length === expectedNames.length
        && migrationNames.every((name, index) => name === expectedNames[index])
        && migrationSQL.trim() !== "",
      "DRIFT-DB-V2-025-MIGRATION-INVENTORY",
      "V2-025 uses the reserved Plan02 persistence migration and one exact additive workflow-foundation repair.",
      `Keep exactly the reserved Plan02 migration and additive repair at ${v2025CatalogImportMigrationPath} and ${v2025WorkflowFoundationRepairMigrationPath}.`,
      [
        v2025CatalogImportMigrationPath,
        v2025WorkflowFoundationRepairMigrationPath,
      ],
    ),
    check(
      v2025WorkflowFoundationRepairIsStrict(workflowRepairSQL),
      "DRIFT-DB-V2-025-WORKFLOW-FOUNDATION-REPAIR",
      "The V2-025 workflow repair enforces one active parse owner and approval-safe unapproved decision replacement.",
      "Restore the exact partial active-parse unique index, security-invoker delete guard, bounded runtime DELETE grant, and expand-only rollback.",
      [v2025WorkflowFoundationRepairMigrationPath],
    ),
    check(
      v2025ForwardSchemaIsStrict(migrationSQL),
      "DRIFT-DB-V2-025-FORWARD-SCHEMA",
      "V2-025 Plan02 declares the scoped import, decision, apply, recovery, approval, and receipt linkage schema.",
      "Restore the four scoped V2-025 tables, exact V2-033/V2-024 composite links, closed apply/recovery states, nullable legacy-safe approval fields, unique receipt link, and transaction-bound transition guards.",
      [v2025CatalogImportMigrationPath],
    ),
    check(
      v2025RLSIsStrict(migrationSQL),
      "DRIFT-DB-V2-025-RLS",
      "Every new V2-025 table enables and forces exact app.tenant_id RLS.",
      "Enable and force RLS on every new V2-025 table and add strict tenant isolation policies with both USING and WITH CHECK.",
      [v2025CatalogImportMigrationPath],
    ),
    check(
      v2025ACLIsStrict(migrationSQL),
      "DRIFT-DB-V2-025-ACL",
      "V2-025 Plan02 preserves owner authority, security-invoker guards, bounded runtime DML, and immutable recovery evidence.",
      "Use only security-invoker V2-025 guards, revoke function access from PUBLIC/runtime, grant bounded runtime table DML, and forbid recovery-evidence update/delete.",
      [v2025CatalogImportMigrationPath],
    ),
    check(
      v2025MigrationIsAdditiveOnly(migrationSQL),
      "DRIFT-DB-V2-025-ADDITIVE-ONLY",
      "V2-025 Plan02 is forward-only and does not rewrite immutable predecessor data or introduce V2-068 stock authority.",
      "Remove historical data rewrites, destructive DDL, predecessor-table mutation, V2-068 schema, or executable rollback from the V2-025 Plan02 candidate.",
      [v2025CatalogImportMigrationPath],
    ),
  ];
}

function v2025WorkflowFoundationRepairIsStrict(sql) {
  const active = stripSQLComments(stripGooseDownSections(sql));
  const statements = topLevelSQLStatements(active);
  if (
    statements.length !== 6
    || statements.some((statement) => statement.startsWith("__unparsed_sql__"))
    || !namedIndexMatches(active, {
      name: "catalog_import_run_v2_025_active_parse_generation_unique",
      table: "public.catalog_import_run",
      unique: true,
      columns: ["tenant_id", "store_id", "outlet_id", "parse_run_id"],
      predicate: "state NOT IN ('applied', 'cancelled', 'superseded')",
    })
  ) {
    return false;
  }

  const functionStatement = statements[1] ?? "";
  const functionHeader = oneLine(stripSQLStringLiterals(functionStatement));
  const functionBodies = sqlDollarQuotedBodies(functionStatement);
  const normalizedFunctionBody =
    functionBodies.length === 1
      ? oneLine(stripSQLComments(functionBodies[0] ?? ""))
      : "";
  const statementPatterns = [
    /^CREATE\s+UNIQUE\s+INDEX\s+catalog_import_run_v2_025_active_parse_generation_unique\s+ON\s+public\.catalog_import_run\b/i,
    /^CREATE\s+OR\s+REPLACE\s+FUNCTION\s+public\.enforce_catalog_import_row_decision_write_v1\s*\(\s*\)\s+RETURNS\s+trigger\s+LANGUAGE\s+plpgsql\s+SECURITY\s+INVOKER\s+SET\s+search_path\s*=\s*pg_catalog\s*,\s*pg_temp\s+AS$/i,
    /^DROP\s+TRIGGER\s+catalog_import_row_decision_write_guard\s+ON\s+public\.catalog_import_row_decision$/i,
    /^CREATE\s+TRIGGER\s+catalog_import_row_decision_write_guard\s+BEFORE\s+INSERT\s+OR\s+UPDATE\s+OR\s+DELETE\s+ON\s+public\.catalog_import_row_decision\s+FOR\s+EACH\s+ROW\s+EXECUTE\s+FUNCTION\s+public\.enforce_catalog_import_row_decision_write_v1\s*\(\s*\)$/i,
    /^GRANT\s+DELETE\s+ON\s+public\.catalog_import_row_decision\s+TO\s+zapna_core_runtime$/i,
    /^REVOKE\s+ALL\s+ON\s+FUNCTION\s+public\.enforce_catalog_import_row_decision_write_v1\s*\(\s*\)\s+FROM\s+PUBLIC\s*,\s*zapna_core_runtime$/i,
  ];
  if (
    !statements.every((statement, index) =>
      statementPatterns[index]?.test(
        index === 1 ? functionHeader : oneLine(statement),
      ),
    )
    || createHash("sha256")
      .update(normalizedFunctionBody, "utf8")
      .digest("hex") !==
      "1177882cf62d298016535936e415a55c85e279c4c1671b76a848ca6faaf4281c"
  ) {
    return false;
  }

  const downStatements = topLevelSQLStatements(
    stripSQLComments(gooseDownSection(sql)),
  );
  if (downStatements.length !== 1) {
    return false;
  }
  const downStatement = downStatements[0] ?? "";
  const downBodies = sqlDollarQuotedBodies(downStatement);
  return (
    /^DO$/i.test(oneLine(stripSQLStringLiterals(downStatement)))
    && downBodies.length === 1
    && /^BEGIN\s+RAISE\s+EXCEPTION\s+'v2_025_workflow_foundation_repair_expand_only'\s*;\s*END\s*;$/i.test(
      oneLine(stripSQLComments(downBodies[0] ?? "")),
    )
  );
}

function v2025ForwardSchemaIsStrict(sql) {
  if (
    !v2025CatalogImportTables.every((table) =>
      new RegExp(`CREATE\\s+TABLE\\s+public\\.${table}\\s*\\(`, "i").test(sql),
    )
  ) {
    return false;
  }
  const required = [
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*import_run_id\s*\)/i,
    /REFERENCES\s+public\.stock_import_parse_run\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*parse_run_id\s*\)/i,
    /REFERENCES\s+public\.stock_import_staged_row\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*parse_run_id\s*,\s*staged_row_id\s*\)/i,
    /apply_state\s+text\s+NOT\s+NULL[\s\S]*?pending[\s\S]*?applied[\s\S]*?failed[\s\S]*?repair_required[\s\S]*?rolled_forward/i,
    /classification\s+text\s+NOT\s+NULL[\s\S]*?confirmed_rollback[\s\S]*?ambiguous_or_mismatch[\s\S]*?confirmed_committed/i,
    /ALTER\s+TABLE\s+public\.catalog_publish_approval_evidence[\s\S]*?ADD\s+COLUMN\s+v2_025_import_run_version[\s\S]*?ADD\s+COLUMN\s+v2_025_preview_hash[\s\S]*?ADD\s+COLUMN\s+v2_025_approved_decision_set_hash[\s\S]*?ADD\s+COLUMN\s+v2_025_provenance_hash[\s\S]*?ADD\s+COLUMN\s+v2_025_apply_ledger_id/i,
    /ALTER\s+TABLE\s+public\.catalog_publish_ledger\s+ADD\s+COLUMN\s+apply_ledger_id\s+uuid/i,
    /CREATE\s+UNIQUE\s+INDEX\s+catalog_publish_ledger_v2_025_apply_unique[\s\S]*?WHERE\s+apply_ledger_id\s+IS\s+NOT\s+NULL/i,
    /CREATE\s+TRIGGER\s+catalog_apply_ledger_transition_guard/i,
    /CREATE\s+CONSTRAINT\s+TRIGGER\s+catalog_publish_receipt_apply_state_guard[\s\S]*?DEFERRABLE\s+INITIALLY\s+DEFERRED/i,
    /v2_025_catalog_import_publish_expand_only/i,
  ];
  return required.every((pattern) => pattern.test(sql));
}

function v2025RLSIsStrict(sql) {
  return v2025CatalogImportTables.every((table) => {
    const qualified = `public\\.${table}`;
    const policy = policyDefinition(
      sql,
      `${table}_tenant_isolation`,
      `public.${table}`,
    );
    return (
      new RegExp(
        `ALTER\\s+TABLE\\s+${qualified}\\s+ENABLE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(sql)
      && new RegExp(
        `ALTER\\s+TABLE\\s+${qualified}\\s+FORCE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(sql)
      && tenantPolicyEnforcesCurrentTenant(policy)
    );
  });
}

function v2025ACLIsStrict(sql) {
  const functions = [
    "enforce_catalog_import_run_state_v1",
    "enforce_catalog_import_row_decision_write_v1",
    "reject_catalog_apply_recovery_evidence_mutation_v1",
    "enforce_catalog_apply_ledger_initial_state_v1",
    "enforce_catalog_apply_ledger_transition_v1",
    "enforce_catalog_publish_receipt_apply_state_v1",
  ];
  return (
    !/\bSECURITY\s+DEFINER\b/i.test(sql)
    && functions.every((name) =>
      new RegExp(
        `CREATE\\s+FUNCTION\\s+public\\.${name}\\s*\\(\\s*\\)[\\s\\S]*?SECURITY\\s+INVOKER`,
        "i",
      ).test(sql),
    )
    && functions.every((name) =>
      new RegExp(
        `REVOKE\\s+ALL\\s+ON\\s+FUNCTION\\s+public\\.${name}\\s*\\(\\s*\\)\\s+FROM\\s+PUBLIC\\s*,\\s*zapna_core_runtime`,
        "i",
      ).test(sql),
    )
    && /GRANT\s+SELECT\s*,\s*INSERT\s*,\s*UPDATE\s+ON\s+public\.catalog_import_run\s*,\s*public\.catalog_import_row_decision\s*,\s*public\.catalog_apply_ledger\s+TO\s+zapna_core_runtime/i.test(
      oneLine(sql),
    )
    && /GRANT\s+SELECT\s*,\s*INSERT\s+ON\s+public\.catalog_apply_recovery_evidence\s+TO\s+zapna_core_runtime/i.test(
      oneLine(sql),
    )
    && /REVOKE\s+UPDATE\s*,\s*DELETE\s+ON\s+public\.catalog_apply_recovery_evidence\s+FROM\s+zapna_core_runtime/i.test(
      oneLine(sql),
    )
    && !/\bGRANT\s+(?:ALL|DELETE|TRUNCATE)\b/i.test(sql)
  );
}

function v2025MigrationIsAdditiveOnly(sql) {
  const active = stripSQLComments(stripGooseDownSections(sql));
  return (
    active.trim() !== ""
    && !/(?:^|;)\s*(?:UPDATE|DELETE\s+FROM|TRUNCATE)\b/i.test(
      active,
    )
    && !/\b(?:DROP\s+(?:TABLE|COLUMN|CONSTRAINT)|ALTER\s+COLUMN|RENAME\s+(?:TABLE|COLUMN))\b/i.test(
      active,
    )
    && !/\b(?:stock_commitment|stock_consumption|available_to_sell|inventory_account|v2_068)\b/i.test(
      active,
    )
    && !/ALTER\s+TABLE\s+public\.(?:stock_import_parse_run|stock_import_staged_row)\b/i.test(
      active,
    )
    && /--\s*\+goose\s+Down[\s\S]*?RAISE\s+EXCEPTION\s+'v2_025_catalog_import_publish_expand_only'/i.test(
      sql,
    )
  );
}

const v2033ContractCodes = [
  "DRIFT-DB-V2-033-PARSER-TABLES",
  "DRIFT-DB-V2-033-PARSER-RLS",
  "DRIFT-DB-V2-033-RUN-INVARIANTS",
  "DRIFT-DB-V2-033-ROW-INVARIANTS",
  "DRIFT-DB-V2-033-STAGED-ROW-IMMUTABLE",
  "DRIFT-DB-V2-033-GUARD-POLICY",
  "DRIFT-DB-V2-033-PARSER-INDEXES",
  "DRIFT-DB-V2-033-QUERY-SURFACE",
  "DRIFT-DB-V2-033-RUNTIME-ROLE",
  "DRIFT-DB-V2-033-INSERT-INITIAL",
  "DRIFT-DB-V2-033-MUTATION-FUNCTIONS",
  "DRIFT-DB-V2-033-MUTATION-ACL",
  "DRIFT-DB-V2-033-STATE-TRANSITIONS",
  "DRIFT-DB-V2-033-FINALIZER",
  "DRIFT-DB-V2-033-INSERT-PARENT",
  "DRIFT-DB-V2-033-PAGINATION",
  "DRIFT-DB-V2-033-DOWNSTREAM",
  "DRIFT-DB-V2-033-RAW-PROJECTION",
  "DRIFT-DB-V2-033-MIGRATION-INVENTORY",
  "DRIFT-DB-V2-033-IMPORT-KIND",
  "DRIFT-DB-V2-033-IMPORT-KIND-LINEAGE",
  "DRIFT-DB-V2-033-IMPORT-KIND-V2-FUNCTIONS",
  "DRIFT-DB-V2-033-IMPORT-KIND-V2-QUERIES",
];

function v2033SqlContractChecks(migrationSources, querySource, manifestSource) {
  let verification;
  try {
    const manifest = JSON.parse(manifestSource);
    let document;
    try {
      document = parseSqlContractDocument({ migrationSources, querySource });
    } catch (error) {
      document = error;
    }
    verification = verifySqlContractManifest(document, manifest);
  } catch (error) {
    verification = {
      checks: v2033ContractCodes.map((code) => ({
        code,
        ok: false,
        failures: [{ message: error instanceof Error ? error.message : String(error) }],
      })),
    };
  }

  const checksByCode = new Map(verification.checks.map((entry) => [entry.code, entry]));
  return v2033ContractCodes.map((code) => {
    const result = checksByCode.get(code);
    const detail = result?.failures?.map((failure) => failure.message).join(" | ");
    return check(
      result?.ok === true,
      code,
      `V2-033 SQL contract units owned by ${code} match the versioned token manifest.`,
      detail
        ? `Restore the exact V2-033 SQL contract or intentionally snapshot and review a new manifest: ${detail}`
        : "Restore the exact V2-033 SQL contract or intentionally snapshot and review a new manifest.",
      [
        ...v2033ImportParserMigrationPaths,
        v2033ImportParserQueryPath,
        v2033ImportParserContractPath,
      ],
    );
  });
}

export function v2035MappingDatabaseChecks(
  migrationSources,
  querySQL,
  migrationNames,
) {
  const sources = Array.isArray(migrationSources)
    ? migrationSources
    : [migrationSources];
  const migrationSQL = sources[0] ?? "";
  const predecessorMigrationSQL = sources[1] ?? "";
  const expectedMigrationNames = sources.length > 1
    ? v2035MappingMigrationNames
    : [v2035MappingMigrationNames[0]];
  const names = migrationNames ?? expectedMigrationNames;
  const activeSQL = stripSQLComments(stripGooseDownSections(migrationSQL));
  const statements = topLevelSQLStatements(activeSQL);
  const parsed = statements.length > 0
    && statements.every((statement) => !statement.startsWith("__unparsed_sql__"));
  const createdTables = statements
    .map((statement) =>
      oneLine(statement).match(/^CREATE\s+TABLE\s+public\.([a-z0-9_]+)\b/i)?.[1]
    )
    .filter(Boolean);
  const tableInventoryIsExact =
    createdTables.length === v2035MappingTables.length
    && createdTables.every((name, index) => name === v2035MappingTables[index]);
  const tenantIsolationIsExact = v2035MappingTables.every((table) => {
    const qualified = `public\\.${table}`;
    const policy = policyDefinition(
      activeSQL,
      `${table}_tenant_isolation`,
      `public.${table}`,
    );
    return (
      new RegExp(
        `ALTER\\s+TABLE\\s+${qualified}\\s+ENABLE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(activeSQL)
      && new RegExp(
        `ALTER\\s+TABLE\\s+${qualified}\\s+FORCE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(activeSQL)
      && tenantPolicyEnforcesCurrentTenant(policy)
    );
  });
  const resolverStatements = statements.filter((statement) =>
    /^CREATE\s+FUNCTION\s+public\.resolve_mapping_run_worker_scope_v1\b/i.test(
      oneLine(statement),
    )
  );
  const resolverStatement = resolverStatements[0] ?? "";
  const resolverBodies = sqlDollarQuotedBodies(resolverStatement);
  const normalizedResolverBody = resolverBodies.length === 1
    ? oneLine(stripSQLComments(resolverBodies[0] ?? ""))
    : "";
  const resolverBodySHA256 = createHash("sha256")
    .update(normalizedResolverBody, "utf8")
    .digest("hex");
  const resolverHeaderIsStrict =
    /^CREATE\s+FUNCTION\s+public\.resolve_mapping_run_worker_scope_v1\s*\(\s*p_mapping_run_id\s+uuid\s*\)\s+RETURNS\s+TABLE\s*\([\s\S]*?\)\s+LANGUAGE\s+plpgsql\s+STABLE\s+SECURITY\s+DEFINER\s+SET\s+search_path\s*=\s*pg_catalog\s*,\s*pg_temp\s+AS\s+\$function\$/i
      .test(resolverStatement);
  const resolverIsStrict =
    resolverStatements.length === 1
    && resolverBodies.length === 1
    && resolverHeaderIsStrict
    && resolverBodySHA256 ===
      "da1fb6f4c53f897b9c3c1f809908667e45deb7a0719960d9c8f325b20e7adc8f"
    && statements.some((statement) =>
      /^REVOKE\s+ALL\s+ON\s+FUNCTION\s+public\.resolve_mapping_run_worker_scope_v1\s*\(\s*uuid\s*\)\s+FROM\s+PUBLIC\s*,\s*zapna_core_runtime$/i
        .test(oneLine(statement))
    )
    && statements.some((statement) =>
      /^GRANT\s+EXECUTE\s+ON\s+FUNCTION\s+public\.resolve_mapping_run_worker_scope_v1\s*\(\s*uuid\s*\)\s+TO\s+zapna_core_runtime$/i
        .test(oneLine(statement))
    );
  const expectedQueries = [
    "GetV2035MappingGuardSnapshot:many",
    "CreateV2035MappingRun:one",
    "GetV2035MappingRun:one",
    "GetV2035MappingRunForUpdate:one",
    "TransitionV2035MappingRun:one",
    "ClaimV2035MappingProviderLease:one",
    "InsertV2035MappingSuggestion:exec",
    "CountV2035MappingSuggestionsByProvider:one",
    "SetV2035MappingWorkerContext:exec",
    "ResolveV2035MappingWorkerScope:one",
    "GetV2035MappingSuggestionForUpdate:one",
    "ReviewV2035MappingSuggestion:one",
    "ListV2035MappingSuggestionsPage:many",
    "ListV2035MappingSuggestionsForProfile:many",
    "LockV2035MappingProfileScope:one",
    "NextV2035MappingProfileVersion:one",
    "CreateV2035MappingProfile:one",
    "GetV2035MappingProfileForUpdate:one",
    "GetV2035MappingProfile:one",
    "GetV2035ActiveMappingProfileForUpdate:one",
    "GetV2035ActivationPredecessorForUpdate:one",
    "ActivateV2035MappingProfile:one",
    "TransitionV2035MappingProfile:one",
    "GetV2035ActiveMappingProfile:one",
  ];
  const actualQueries = Array.from(
    querySQL.matchAll(/--\s+name:\s*([A-Za-z0-9_]+)\s+:(one|many|exec|execrows)\b/g),
    (match) => `${match[1]}:${match[2]}`,
  );
  const queryBody = (name) => {
    const match = new RegExp(
      `--\\s+name:\\s*${name}\\s+:[^\\r\\n]+[\\r\\n]+([\\s\\S]*?)(?=[\\r\\n]+--\\s+name:|$)`,
      "i",
    ).exec(querySQL);
    return oneLine(match?.[1] ?? "");
  };
  const claimBody = queryBody("ClaimV2035MappingProviderLease");
  const claimIsTenantVersionGuarded =
    /^UPDATE\s+public\.mapping_run\s+SET\b/i.test(claimBody)
    && /\bprovider_attempt_id\s*=\s*@provider_attempt_id::uuid\b/i
      .test(claimBody)
    && /\bprovider_lease_expires_at\s*=\s*@provider_lease_expires_at::timestamptz\b/i
      .test(claimBody)
    && /\bstate_version\s*=\s*state_version\s*\+\s*1\b/i.test(claimBody)
    && /\btenant_id\s*=\s*@tenant_id::uuid\b/i.test(claimBody)
    && /\bstore_id\s*=\s*@store_id::uuid\b/i.test(claimBody)
    && /\boutlet_id\s*=\s*@outlet_id::uuid\b/i.test(claimBody)
    && /\bmapping_run_id\s*=\s*@mapping_run_id::uuid\b/i.test(claimBody)
    && /\bstate\s*=\s*'provider_pending'/i.test(claimBody)
    && /\bstate_version\s*=\s*@expected_state_version::bigint\b/i
      .test(claimBody)
    && /\bprovider_lease_expires_at\s+IS\s+NULL\s+OR\s+provider_lease_expires_at\s*<=\s*@updated_at::timestamptz\b/i
      .test(claimBody)
    && /\bRETURNING\s+\*\s*;?$/i.test(claimBody);
  const querySurfaceIsExact =
    actualQueries.length === expectedQueries.length
    && actualQueries.every((name, index) => name === expectedQueries[index])
    && claimIsTenantVersionGuarded
    && /\bpublic\.resolve_mapping_run_worker_scope_v1\s*\(/i.test(querySQL);
  const downStatements = topLevelSQLStatements(
    stripSQLComments(gooseDownSection(migrationSQL)),
  );
  const downBodies = downStatements.length === 1
    ? sqlDollarQuotedBodies(downStatements[0] ?? "")
    : [];
  const downIsExpandOnly =
    downStatements.length === 1
    && /^DO$/i.test(oneLine(stripSQLStringLiterals(downStatements[0] ?? "")))
    && downBodies.length === 1
    && /^BEGIN\s+RAISE\s+EXCEPTION\s+'v2_035_mapping_suggestions_expand_only'\s*;\s*END$/i
      .test(oneLine(stripSQLComments(downBodies[0] ?? "")));

  const predecessorIsStrict =
    sources.length === 2 && v2035ProfilePredecessorMigrationIsStrict(predecessorMigrationSQL);

  const checks = [
    check(
      names.length === expectedMigrationNames.length
        && names.every((name, index) => name === expectedMigrationNames[index])
        && sources.length === expectedMigrationNames.length
        && sources.every((source) => typeof source === "string" && source.trim() !== ""),
      "DRIFT-DB-V2-035-MIGRATION-INVENTORY",
      "V2-035 uses exactly its reserved mapping migration and predecessor repair.",
      `Keep exactly the reserved V2-035 migrations at ${v2035MappingMigrationPath} and ${v2035MappingPredecessorMigrationPath}.`,
      [v2035MappingMigrationPath, v2035MappingPredecessorMigrationPath],
    ),
    check(
      parsed && tableInventoryIsExact,
      "DRIFT-DB-V2-035-MAPPING-SCHEMA",
      "V2-035 declares exactly the run, suggestion, profile, and guard tables.",
      "Restore the parsed four-table V2-035 mapping persistence inventory.",
      [v2035MappingMigrationPath],
    ),
    check(
      parsed && tenantIsolationIsExact,
      "DRIFT-DB-V2-035-MAPPING-RLS",
      "Every V2-035 mapping table enables and forces exact tenant RLS.",
      "Restore forced RLS and strict app.tenant_id policies on every V2-035 mapping table.",
      [v2035MappingMigrationPath],
    ),
    check(
      parsed && resolverIsStrict,
      "DRIFT-DB-V2-035-WORKER-RESOLVER",
      "The V2-035 worker resolver has exact platform authority, trusted lookup, and ACLs.",
      "Restore the exact pg_temp-pinned V2-035 resolver, platform context checks, qualified lookup, revoke, and runtime grant.",
      [v2035MappingMigrationPath],
    ),
    check(
      querySurfaceIsExact,
      "DRIFT-DB-V2-035-QUERY-SURFACE",
      "V2-035 SQLC exposes only the reviewed persistence and recovery query inventory.",
      "Restore the exact ordered V2-035 SQLC query inventory, tenant/version-guarded provider claim, and resolver call.",
      [v2035MappingQueryPath],
    ),
    check(
      downIsExpandOnly,
      "DRIFT-DB-V2-035-ADDITIVE-ONLY",
      "V2-035 mapping persistence has an executable fail-closed expand-only Down section.",
      "Restore the single executable V2-035 expand-only rollback exception.",
      [v2035MappingMigrationPath],
    ),
  ];
  if (sources.length > 1 || names.length > 1) {
    checks.push(
      check(
        predecessorIsStrict,
        "DRIFT-DB-V2-035-PREDECESSOR-MIGRATION",
        "The V2-035 predecessor migration binds exact profile activation lineage and remains expand-only.",
        "Restore the exact profile predecessor columns, constraints, trigger, ACL, and fail-closed Down section.",
        [v2035MappingPredecessorMigrationPath],
      ),
    );
  }
  return checks;
}

function v2035ProfilePredecessorMigrationIsStrict(sql) {
  const active = stripSQLComments(stripGooseDownSections(sql));
  const statements = topLevelSQLStatements(active);
  if (
    statements.length !== 8 ||
    statements.some((statement) => statement.startsWith("__unparsed_sql__"))
  ) {
    return false;
  }
  const normalized = statements.map(oneLine);
  if (
    !/^ALTER TABLE public\.mapping_profile ADD COLUMN activation_predecessor_profile_id uuid, ADD COLUMN activation_predecessor_profile_version bigint$/i.test(normalized[0] ?? "") ||
    !/^ALTER TABLE public\.mapping_profile ADD CONSTRAINT mapping_profile_activation_predecessor_pair_check CHECK \([\s\S]*mapping_profile_activation_predecessor_state_check CHECK \([\s\S]*mapping_profile_activation_predecessor_identity_check CHECK \([\s\S]*mapping_profile_activation_identity_unique UNIQUE \([\s\S]*mapping_profile_activation_predecessor_fkey FOREIGN KEY \([\s\S]*REFERENCES public\.mapping_profile/i.test(normalized[1] ?? "") ||
    !/^COMMENT ON COLUMN public\.mapping_profile\.activation_predecessor_profile_id IS 'Exact active profile superseded by this profile activation; legacy NULL fails closed without guessed restore\.'$/i.test(normalized[2] ?? "") ||
    !/^COMMENT ON COLUMN public\.mapping_profile\.activation_predecessor_profile_version IS 'Immutable profile version paired with activation_predecessor_profile_id\.'$/i.test(normalized[3] ?? "") ||
    !/^CREATE FUNCTION public\.protect_mapping_profile_activation_predecessor\(\) RETURNS trigger LANGUAGE plpgsql SET search_path = pg_catalog, pg_temp AS \$function\$/i.test(normalized[4] ?? "") ||
    !/^CREATE TRIGGER mapping_profile_activation_predecessor_guard BEFORE UPDATE OF activation_predecessor_profile_id, activation_predecessor_profile_version ON public\.mapping_profile FOR EACH ROW EXECUTE FUNCTION public\.protect_mapping_profile_activation_predecessor\(\)$/i.test(normalized[5] ?? "") ||
    !/^GRANT UPDATE \( activation_predecessor_profile_id, activation_predecessor_profile_version \) ON TABLE public\.mapping_profile TO zapna_core_runtime$/i.test(normalized[6] ?? "") ||
    !/^REVOKE ALL ON FUNCTION public\.protect_mapping_profile_activation_predecessor\(\) FROM PUBLIC, zapna_core_runtime$/i.test(normalized[7] ?? "")
  ) {
    return false;
  }
  const functionBodies = sqlDollarQuotedBodies(statements[4] ?? "");
  const body = functionBodies.length === 1 ? oneLine(stripSQLComments(functionBodies[0] ?? "")) : "";
  if (
    !/OLD\.activation_predecessor_profile_id IS NOT DISTINCT FROM NEW\.activation_predecessor_profile_id/i.test(body) ||
    !/OLD\.activation_predecessor_profile_version IS NOT DISTINCT FROM NEW\.activation_predecessor_profile_version/i.test(body) ||
    !/OLD\.state <> 'approved'/i.test(body) ||
    !/NEW\.state <> 'active'/i.test(body) ||
    !/NEW\.activation_predecessor_profile_id IS NULL/i.test(body) ||
    !/NEW\.activation_predecessor_profile_version IS NULL/i.test(body) ||
    !/mapping profile activation predecessor is immutable outside first activation/i.test(body)
  ) {
    return false;
  }
  const down = topLevelSQLStatements(stripSQLComments(gooseDownSection(sql)));
  const downBodies = down.length === 1 ? sqlDollarQuotedBodies(down[0] ?? "") : [];
  return down.length === 1 && downBodies.length === 1 &&
    /v2_035_mapping_profile_predecessor_expand_only/i.test(downBodies[0] ?? "");
}


function v2024CatalogTablesPresent(tables) {
  return (
    v2024StoreTablePresent(tables.store) &&
    v2024OutletTablePresent(tables.outlet) &&
    v2024CategoryTablePresent(tables.category) &&
    v2024ProductTablePresent(tables.product) &&
    v2024ListingTablePresent(tables.listing) &&
    v2024StockSnapshotTablePresent(tables.stock_snapshot) &&
    v2024PublishLedgerPresent(tables.catalog_publish_ledger) &&
    v2024PublishApprovalEvidencePresent(
      tables.catalog_publish_approval_evidence,
    )
  );
}

function v2024StoreTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /name\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL\s+DEFAULT\s+now\s*\(\s*\)/i.test(table) &&
    /updated_at\s+TIMESTAMPTZ\s+NOT\s+NULL\s+DEFAULT\s+now\s*\(\s*\)/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "status"), [
      "setup",
      "active",
      "paused",
      "closed",
    ])
  );
}

function v2024OutletTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /name\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*\)\s+REFERENCES\s+store\s*\(\s*tenant_id\s*,\s*store_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "status"), [
      "setup",
      "active",
      "paused",
      "closed",
    ])
  );
}

function v2024CategoryTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /category_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /parent_category_id\s+UUID/i.test(table) &&
    /display_name\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /sort_order\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*category_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)\s+REFERENCES\s+outlet\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*parent_category_id\s*\)\s+REFERENCES\s+category\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*category_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "status"), ["active", "hidden"])
  );
}

function v2024ProductTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /product_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /display_name\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /brand\s+TEXT/i.test(table) &&
    /pack_size\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /unit_of_measure\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /barcode\s+TEXT/i.test(table) &&
    /local_sku\s+TEXT/i.test(table) &&
    /image_upload_id\s+UUID/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*product_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)\s+REFERENCES\s+outlet\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "status"), [
      "draft",
      "published",
      "hidden",
      "archived",
    ])
  );
}

function v2024ListingTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /listing_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /product_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /category_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /mrp_paise\s+INTEGER/i.test(table) &&
    /selling_price_paise\s+INTEGER/i.test(table) &&
    /is_orderable\s+BOOLEAN\s+NOT\s+NULL/i.test(table) &&
    /source_import_run_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /version\s+BIGINT\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*product_id\s*\)\s+REFERENCES\s+product\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*product_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*category_id\s*\)\s+REFERENCES\s+category\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*category_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "status"), [
      "draft",
      "published",
      "hidden",
      "out_of_stock",
      "archived",
    ])
  );
}

function v2024StockSnapshotTablePresent(table) {
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /stock_snapshot_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /listing_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /quantity_available\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /stock_state\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /source_import_run_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /freshness_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(table) &&
    /version\s+BIGINT\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*stock_snapshot_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)\s+REFERENCES\s+listing\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(table) &&
    /UNIQUE\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "stock_state"), [
      "in_stock",
      "low_stock",
      "out_of_stock",
      "unknown",
      "paused",
    ])
  );
}

function v2024CatalogRLSPresent(sql) {
  return v2024CatalogTables.every((table) => {
    const tenantPolicy =
      policyDefinition(sql, `${table}_tenant_isolation`, table) ||
      rawPolicyDefinition(sql, `${table}_tenant_isolation`, table);
    return (
      new RegExp(
        `ALTER\\s+TABLE\\s+${table}\\s+ENABLE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(sql) &&
      new RegExp(
        `ALTER\\s+TABLE\\s+${table}\\s+FORCE\\s+ROW\\s+LEVEL\\s+SECURITY`,
        "i",
      ).test(sql) &&
      exactStringSet(policyNamesForTable(sql, table), [
        `${table}_tenant_isolation`,
      ]) &&
      tenantPolicyEnforcesCurrentTenant(tenantPolicy)
    );
  });
}

function v2024CatalogMoneyAndQuantityPresent(tables) {
  const definitions = Object.values(tables).join("\n");
  const quantityCheck = checkConstraintExpression(
    tables.stock_snapshot,
    "stock_snapshot_quantity_available_fixed_scale_check",
  );
  return (
    !/\b(?:REAL|DOUBLE\s+PRECISION|FLOAT(?:4|8)?|NUMERIC|DECIMAL)\b/i.test(
      definitions,
    ) &&
    /\bmrp_paise\s+INTEGER\b/i.test(tables.listing) &&
    /\bselling_price_paise\s+INTEGER\b/i.test(tables.listing) &&
    /mrp_paise\s+IS\s+NULL\s+OR\s+mrp_paise\s*>=\s*0/i.test(
      checkConstraintExpression(
        tables.listing,
        "listing_mrp_paise_non_negative_check",
      ),
    ) &&
    /selling_price_paise\s+IS\s+NULL\s+OR\s+selling_price_paise\s*>=\s*0/i.test(
      checkConstraintExpression(
        tables.listing,
        "listing_selling_price_paise_non_negative_check",
      ),
    ) &&
    /\bquantity_available\s+TEXT\s+NOT\s+NULL\b/i.test(
      tables.stock_snapshot,
    ) &&
    /quantity_available\s*~\s*['"]\^\(0\|\[1-9\]\[0-9\]\*\)\\\.\[0-9\]\{3\}\$['"]/i.test(
      quantityCheck,
    )
  );
}

function v2024ListingMRPCheckPresent(table) {
  const expression = checkConstraintExpression(
    table,
    "listing_selling_price_not_above_mrp_check",
  ).replace(/\s+/g, " ");
  return (
    /mrp_paise\s+IS\s+NULL/i.test(expression) &&
    /selling_price_paise\s+IS\s+NULL/i.test(expression) &&
    /selling_price_paise\s*<=\s*mrp_paise/i.test(expression)
  );
}

function v2024PublishedListingPriceRequiredPresent(table) {
  const expression = checkConstraintExpression(
    table,
    "listing_published_selling_price_required_check",
  ).replace(/\s+/g, " ");
  return (
    /status\s*<>\s*'published'/i.test(expression) &&
    /selling_price_paise\s+IS\s+NOT\s+NULL/i.test(expression)
  );
}

function v2024PublishLedgerPresent(table) {
  const countsNonNegative = checkConstraintExpression(
    table,
    "catalog_publish_ledger_counts_non_negative_check",
  );
  const mutationCountsMatch = checkConstraintExpression(
    table,
    "catalog_publish_ledger_mutation_counts_match_check",
  );
  const actorSeparation = checkConstraintExpression(
    table,
    "catalog_publish_ledger_actor_separation_check",
  );
  const approvalActor = checkConstraintExpression(
    table,
    "catalog_publish_ledger_approval_actor_check",
  );
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /publish_ledger_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /source_import_run_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /actor_id\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_by_actor_id\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(table) &&
    /before_hash\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /after_hash\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /idempotency_key_hash\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /category_row_count\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /product_row_count\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /listing_row_count\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /stock_row_count\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /category_created_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /category_updated_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /product_created_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /product_updated_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /listing_created_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /listing_updated_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /stock_created_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /stock_updated_count\s+INTEGER\s+NOT\s+NULL\s+DEFAULT\s+0/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*publish_ledger_id\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)\s+REFERENCES\s+outlet\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(table) &&
    exactStringSet(sqlInLiteralValues(table, "classification"), [
      "applied",
      "failed",
      "repair_required",
      "rolled_forward",
      "rolled_back",
    ]) &&
    /before_hash\s*~\s*['"]\^sha256:\[0-9a-f\]\{64\}\$['"]/i.test(table) &&
    /after_hash\s*~\s*['"]\^sha256:\[0-9a-f\]\{64\}\$['"]/i.test(table) &&
    /idempotency_key_hash\s*~\s*['"]\^sha256:\[0-9a-f\]\{64\}\$['"]/i.test(table) &&
    /category_row_count\s*>=\s*0/i.test(countsNonNegative) &&
    /product_row_count\s*>=\s*0/i.test(countsNonNegative) &&
    /listing_row_count\s*>=\s*0/i.test(countsNonNegative) &&
    /stock_row_count\s*>=\s*0/i.test(countsNonNegative) &&
    /category_created_count\s*>=\s*0/i.test(countsNonNegative) &&
    /category_updated_count\s*>=\s*0/i.test(countsNonNegative) &&
    /product_created_count\s*>=\s*0/i.test(countsNonNegative) &&
    /product_updated_count\s*>=\s*0/i.test(countsNonNegative) &&
    /listing_created_count\s*>=\s*0/i.test(countsNonNegative) &&
    /listing_updated_count\s*>=\s*0/i.test(countsNonNegative) &&
    /stock_created_count\s*>=\s*0/i.test(countsNonNegative) &&
    /stock_updated_count\s*>=\s*0/i.test(countsNonNegative) &&
    /classification\s*<>\s*['"]applied['"]/i.test(mutationCountsMatch) &&
    /category_created_count\s*\+\s*category_updated_count\s*=\s*category_row_count/i.test(
      mutationCountsMatch,
    ) &&
    /product_created_count\s*\+\s*product_updated_count\s*=\s*product_row_count/i.test(
      mutationCountsMatch,
    ) &&
    /listing_created_count\s*\+\s*listing_updated_count\s*=\s*listing_row_count/i.test(
      mutationCountsMatch,
    ) &&
    /stock_created_count\s*\+\s*stock_updated_count\s*=\s*stock_row_count/i.test(
      mutationCountsMatch,
    ) &&
    /btrim\s*\(\s*actor_id\s*\)\s*<>\s*btrim\s*\(\s*approved_by_actor_id\s*\)/i.test(
      actorSeparation,
    ) &&
    /approved_by_actor_id\s*~\s*['"]\^\[0-9a-f\]/i.test(approvalActor) &&
    /approved_by_actor_id\s*~\s*['"]\^\(owner\|manager\|operator\|tenant_member\|platform_member\|human\):/i.test(
      approvalActor,
    )
  );
}

function v2024PublishApprovalEvidencePresent(table) {
  const evidenceHashes = checkConstraintExpression(
    table,
    "catalog_publish_approval_evidence_hash_check",
  );
  const countCheck = checkConstraintExpression(
    table,
    "catalog_publish_approval_evidence_count_check",
  );
  const actorCheck = checkConstraintExpression(
    table,
    "catalog_publish_approval_evidence_actor_check",
  );
  return (
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /source_import_run_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /approved_evidence_ref\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_evidence_hash\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_rows_hash\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_by_actor_id\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /approved_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(table) &&
    /approved_row_count\s+INTEGER\s+NOT\s+NULL/i.test(table) &&
    /state\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_import_run_id\s*,\s*approved_evidence_ref\s*\)/i.test(table) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)\s+REFERENCES\s+outlet\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(table) &&
    /approved_evidence_ref\s*~\s*['"]\^approval:/i.test(table) &&
    /approved_evidence_hash\s*~\s*['"]\^sha256:\[0-9a-f\]\{64\}\$['"]/i.test(
      evidenceHashes,
    ) &&
    /approved_rows_hash\s*~\s*['"]\^sha256:\[0-9a-f\]\{64\}\$['"]/i.test(
      evidenceHashes,
    ) &&
    exactStringSet(sqlInLiteralValues(table, "state"), [
      "approved",
      "revoked",
      "superseded",
    ]) &&
    /approved_row_count\s*>=\s*0/i.test(countCheck) &&
    /approved_by_actor_id\s*~\s*['"]\^\[0-9a-f\]/i.test(actorCheck) &&
    /approved_by_actor_id\s*~\s*['"]\^\(owner\|manager\|operator\|tenant_member\|platform_member\|human\):/i.test(
      actorCheck,
    )
  );
}

function v2024CatalogIndexesPresent(sql) {
  return (
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+category_scope_sort_idx[\s\S]*ON\s+category\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*status\s*,\s*sort_order\s*,\s*display_name\s*\)/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+product_barcode_lookup_idx[\s\S]*ON\s+product\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*barcode\s*\)[\s\S]*WHERE\s+barcode\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+product_local_sku_lookup_idx[\s\S]*ON\s+product\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*local_sku\s*\)[\s\S]*WHERE\s+local_sku\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+product_barcode_duplicate_review_idx[\s\S]*ON\s+product\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*barcode\s*,\s*product_id\s*\)[\s\S]*WHERE\s+barcode\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+product_local_sku_duplicate_review_idx[\s\S]*ON\s+product\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*local_sku\s*,\s*product_id\s*\)[\s\S]*WHERE\s+local_sku\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+listing_published_category_idx[\s\S]*ON\s+listing\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*category_id\s*,\s*version\s*\)[\s\S]*WHERE\s+status\s*=\s*['"]published['"]/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+listing_source_import_run_idx[\s\S]*ON\s+listing\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_import_run_id\s*\)[\s\S]*WHERE\s+source_import_run_id\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+stock_snapshot_listing_idx[\s\S]*ON\s+stock_snapshot\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+stock_snapshot_source_import_run_idx[\s\S]*ON\s+stock_snapshot\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_import_run_id\s*\)[\s\S]*WHERE\s+source_import_run_id\s+IS\s+NOT\s+NULL/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+catalog_publish_ledger_source_import_run_idx[\s\S]*ON\s+catalog_publish_ledger\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_import_run_id\s*,\s*created_at\s+DESC\s*\)/i.test(sql) &&
    /CREATE\s+INDEX(?:\s+IF\s+NOT\s+EXISTS)?\s+catalog_publish_approval_evidence_source_import_run_idx[\s\S]*ON\s+catalog_publish_approval_evidence\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_import_run_id\s*,\s*state\s*,\s*created_at\s+DESC\s*\)/i.test(sql)
  );
}

function sourceTruthGuardrailEventChecks(sql) {
  const table = tableDefinition(sql, "source_truth_guardrail_event");
  const safeRefFunction = functionDefinition(
    sql,
    "source_truth_guardrail_safe_ref_is_safe",
  );
  const tenantPolicy = policyDefinition(
    sql,
    "source_truth_guardrail_event_tenant_read_write",
    "source_truth_guardrail_event",
  ) || rawPolicyDefinition(
    sql,
    "source_truth_guardrail_event_tenant_read_write",
    "source_truth_guardrail_event",
  );
  const supportPolicy = policyDefinition(
    sql,
    "source_truth_guardrail_event_platform_support_select",
    "source_truth_guardrail_event",
  ) || rawPolicyDefinition(
    sql,
    "source_truth_guardrail_event_platform_support_select",
    "source_truth_guardrail_event",
  );
  const supportCaseScopeTable = tableDefinition(
    sql,
    "source_truth_guardrail_support_case_scope",
  );
  const supportCaseScopeSelectPolicy = policyDefinition(
    sql,
    "source_truth_guardrail_support_case_scope_platform_select",
    "source_truth_guardrail_support_case_scope",
  ) || rawPolicyDefinition(
    sql,
    "source_truth_guardrail_support_case_scope_platform_select",
    "source_truth_guardrail_support_case_scope",
  );
  const supportCaseScopeInsertPolicy = policyDefinition(
    sql,
    "source_truth_guardrail_support_case_scope_platform_insert",
    "source_truth_guardrail_support_case_scope",
  ) || rawPolicyDefinition(
    sql,
    "source_truth_guardrail_support_case_scope_platform_insert",
    "source_truth_guardrail_support_case_scope",
  );
  return [
    check(
      sourceTruthGuardrailEventTablePresent(table),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-TABLE",
      "V2-032 source_truth_guardrail_event stores tiny scoped event evidence columns.",
      "Add source_truth_guardrail_event with UUID event/tenant/store/outlet ids, source_spec, guardrail_code, result, safe_ref, optional audit_event_id, and created_at.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventChecksPresent(table),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-CHECKS",
      "V2-032 source_truth_guardrail_event constrains source specs, guardrail codes, and result values.",
      "Add CHECK constraints limiting source_spec, guardrail_code, and result to the canonical V2-032 values.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventSafeRefCheck(table, safeRefFunction),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-SAFE-REF",
      "V2-032 source_truth_guardrail_event rejects unsafe safe_ref values at the database layer.",
      "Add source_truth_guardrail_safe_ref_is_safe and a table CHECK rejecting whitespace, URL/signed-query/object-key/raw-row/PII/provider-token safe refs.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventIndexesPresent(sql),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-INDEXES",
      "V2-032 source_truth_guardrail_event has scope, code/result, and safe_ref time-window indexes.",
      "Add indexes on (tenant_id, store_id, outlet_id, created_at DESC), (guardrail_code, result, created_at DESC), and (safe_ref, created_at DESC).",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailSupportCaseScopePresent(
        sql,
        supportCaseScopeTable,
        supportCaseScopeSelectPolicy,
        supportCaseScopeInsertPolicy,
      ),
      "DRIFT-DB-V2-032-GUARDRAIL-SUPPORT-CASE-SCOPE",
      "V2-032 source_truth guardrail support reads require an authoritative active case-to-store/outlet scope row.",
      "Add source_truth_guardrail_support_case_scope with forced RLS, support_read SELECT policy, support_case_scope.write INSERT policy, and active case/store/outlet expiry checks.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventRLSPresent(sql, tenantPolicy, supportPolicy),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-RLS",
      "V2-032 source_truth_guardrail_event enforces forced tenant RLS and case-bound platform support reads.",
      "Enable and force RLS, add tenant read/write policy using app.tenant_id, and add platform support SELECT policy requiring source_truth.guardrail_event.support_read plus an active source_truth_guardrail_support_case_scope row bound to app.support_case_id/store/outlet settings.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventAuditLinkPresent(table),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-AUDIT",
      "V2-032 blocked protected guardrail events require api_audit_log linkage.",
      "Add audit_event_id foreign key to api_audit_log(id) and a CHECK requiring audit_event_id for blocked protected guardrail results.",
      [v2032GuardrailEventMigrationPath],
    ),
    check(
      sourceTruthGuardrailEventAppendOnly(sql),
      "DRIFT-DB-V2-032-GUARDRAIL-EVENT-APPEND-ONLY",
      "V2-032 source_truth_guardrail_event is append-only.",
      "Add a BEFORE UPDATE OR DELETE trigger that raises for source_truth_guardrail_event mutations.",
      [v2032GuardrailEventMigrationPath],
    ),
  ];
}

function sourceTruthGuardrailEventTablePresent(table) {
  return (
    /event_id\s+UUID\s+PRIMARY\s+KEY/i.test(table) &&
    /tenant_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /source_spec\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /guardrail_code\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /result\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /safe_ref\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /^tenant_id\s*=\s*store_id$/i.test(
      checkConstraintExpression(
        table,
        "source_truth_guardrail_event_tenant_store_match_check",
      ).replace(/\s+/g, " ").trim(),
    ) &&
    /created_at\s+TIMESTAMPTZ\s+NOT\s+NULL\s+DEFAULT\s+now\s*\(\s*\)/i.test(
      table,
    )
  );
}

function sourceTruthGuardrailEventChecksPresent(table) {
  return (
    exactStringSet(sqlInLiteralValues(table, "source_spec"), v2032SourceSpecs) &&
    exactStringSet(
      sqlInLiteralValues(table, "guardrail_code"),
      v2032GuardrailCodes,
    ) &&
    exactStringSet(sqlInLiteralValues(table, "result"), [
      "passed",
      "blocked",
      "warned",
    ])
  );
}

function sourceTruthGuardrailEventSafeRefCheck(table, safeRefFunction) {
  const normalizedFunction = safeRefFunction
    .replace(/\s+/g, " ")
    .replace(/\\\\\./g, "\\.");
  const sensitiveMarkerSQL =
    "'(pay|payment|pos|pos[-_]?payload|pi|card|upi|txn|razorpay|msg91|twilio|provider|provider[-_]?payload|customer|raw[-_]?row|raw[-_]?stock|prompt|signed[-_]?url|object[-_]?key)'";
  return (
    /source_truth_guardrail_event_safe_ref_check[\s\S]*source_truth_guardrail_safe_ref_is_safe\s*\(\s*safe_ref\s*\)/i.test(
      table,
    ) &&
    /length\s*\(\s*value\s*\)\s+BETWEEN\s+3\s+AND\s+160/i.test(
      safeRefFunction,
    ) &&
    /value\s+!~\s*['"](?:\\s|\[\[:space:\]\])['"]/i.test(
      safeRefFunction,
    ) &&
    /value\s+!~\*\s*['"]\^\[a-z\]\[a-z0-9\+\.\-\]\*:\/\/['"]/i.test(
      safeRefFunction,
    ) &&
    /x-amz-/i.test(safeRefFunction) &&
    /signature=/i.test(safeRefFunction) &&
    /expires=/i.test(safeRefFunction) &&
    /token=/i.test(safeRefFunction) &&
    /x-goog-/i.test(safeRefFunction) &&
    safeRefFunction.includes("[A-Z0-9._%+-]+@") &&
    safeRefFunction.includes("[A-Z0-9.-]+") &&
    /regexp_replace\s*\(\s*split_part\s*\(\s*value\s*,\s*['"]\:['"]\s*,\s*2\s*\)/i.test(
      safeRefFunction,
    ) &&
    normalizedFunction.includes(
      "regexp_replace(split_part(value, ':', 2), '[^0-9]', '', 'g') !~ '(91|0)?[6-9][0-9]{9}'",
    ) &&
    normalizedFunction.includes(
      "substring(value from '^flag:source_truth\\.(.*)$') !~* " +
        sensitiveMarkerSQL,
    ) &&
    normalizedFunction.includes(
      "split_part(value, ':', 2) !~* " + sensitiveMarkerSQL,
    ) &&
    /lower\s*\(\s*regexp_replace\s*\(\s*substring\s*\(\s*value\s+from\s+['"]\^flag:source_truth\\\.\(\.\*\)\$['"]/i.test(
      normalizedFunction,
    ) &&
    /pos_writeback/i.test(safeRefFunction) &&
    /provider\[-_\]\?payload|raw\[-_\]\?row|raw\[-_\]\?stock|prompt|signed\[-_\]\?url|object\[-_\]\?key|pos\[-_\]\?payload/i.test(
      safeRefFunction,
    ) &&
    /split_part\s*\(\s*value\s*,\s*['"]\:['"]\s*,\s*1\s*\)\s+IN\s*\([\s\S]*upload[\s\S]*parse_run[\s\S]*mapping_run[\s\S]*import_run[\s\S]*listing[\s\S]*order[\s\S]*flag/i.test(
      safeRefFunction,
    ) &&
    /flag:source_truth/i.test(safeRefFunction)
  );
}

function sourceTruthGuardrailEventIndexesPresent(sql) {
  return (
    /CREATE\s+INDEX[\s\S]*source_truth_guardrail_event_scope_created_idx[\s\S]*source_truth_guardrail_event\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*created_at\s+DESC\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*source_truth_guardrail_event_code_result_created_idx[\s\S]*source_truth_guardrail_event\s*\(\s*guardrail_code\s*,\s*result\s*,\s*created_at\s+DESC\s*\)/i.test(
      sql,
    ) &&
    /CREATE\s+INDEX[\s\S]*source_truth_guardrail_event_safe_ref_created_idx[\s\S]*source_truth_guardrail_event\s*\(\s*safe_ref\s*,\s*created_at\s+DESC\s*\)/i.test(
      sql,
    )
  );
}

function sourceTruthGuardrailEventRLSPresent(sql, tenantPolicy, supportPolicy) {
  const platformTenant = new RegExp(
    currentTenantSettingPattern() + String.raw`\s*=\s*` + platformTenantPattern(),
    "i",
  );
  const supportPolicyWithoutLiterals = stripSQLStringLiterals(supportPolicy);
  return (
    exactStringSet(policyNamesForTable(sql, "source_truth_guardrail_event"), [
      "source_truth_guardrail_event_tenant_read_write",
      "source_truth_guardrail_event_platform_support_select",
    ]) &&
    /ALTER\s+TABLE\s+source_truth_guardrail_event\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+source_truth_guardrail_event\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    tenantPolicyEnforcesCurrentTenant(tenantPolicy) &&
    sourceTruthGuardrailTenantPolicyExcludesPlatform(tenantPolicy) &&
    /FOR\s+SELECT/i.test(supportPolicy) &&
    !/\bOR\b/i.test(supportPolicyWithoutLiterals) &&
    /source_truth\.guardrail_event\.support_read/i.test(supportPolicy) &&
    /app\.support_case_id/i.test(supportPolicy) &&
    /app\.support_case_store_id/i.test(supportPolicy) &&
    /app\.support_case_outlet_id/i.test(supportPolicy) &&
    /EXISTS\s*\([\s\S]*source_truth_guardrail_support_case_scope[\s\S]*support_case_id[\s\S]*current_setting\s*\(\s*['"]app\.support_case_id['"]/i.test(
      supportPolicy,
    ) &&
    /source_truth_guardrail_support_case_scope[\s\S]*status\s*=\s*['"]active['"][\s\S]*expires_at\s*>\s*now\s*\(\s*\)/i.test(
      supportPolicy,
    ) &&
    /source_truth_guardrail_support_case_authorizes_target\s*\(/i.test(
      supportPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)\s*~\s*['"]\^\[0-9a-f\]/i.test(
      supportPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_store_id['"]\s*,\s*true\s*\)\s*=\s*store_id\s*::\s*text/i.test(
      supportPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_outlet_id['"]\s*,\s*true\s*\)\s*=\s*outlet_id\s*::\s*text/i.test(
      supportPolicy,
    ) &&
    !/service:source-truth-diagnostics/i.test(supportPolicy) &&
    platformTenant.test(supportPolicy)
  );
}

function sourceTruthGuardrailSupportCaseScopePresent(
  sql,
  table,
  selectPolicy,
  insertPolicy,
) {
  const selectPolicyWithoutLiterals = stripSQLStringLiterals(selectPolicy);
  const insertPolicyWithoutLiterals = stripSQLStringLiterals(insertPolicy);
  return (
    /support_case_id\s+UUID\s+NOT\s+NULL\s+REFERENCES\s+auth_support_recovery_case\s*\(\s*case_id\s*\)/i.test(
      table,
    ) &&
    /store_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /outlet_id\s+UUID\s+NOT\s+NULL/i.test(table) &&
    /status\s+TEXT\s+NOT\s+NULL/i.test(table) &&
    /expires_at\s+TIMESTAMPTZ\s+NOT\s+NULL/i.test(table) &&
    /PRIMARY\s+KEY\s*\(\s*support_case_id\s*,\s*store_id\s*,\s*outlet_id\s*\)/i.test(
      table,
    ) &&
    exactStringSet(sqlInLiteralValues(table, "status"), [
      "active",
      "revoked",
      "expired",
    ]) &&
    /CREATE\s+INDEX[\s\S]*source_truth_guardrail_support_case_scope_active_idx[\s\S]*source_truth_guardrail_support_case_scope\s*\(\s*support_case_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*expires_at\s*\)[\s\S]*WHERE\s+status\s*=\s*['"]active['"]/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+source_truth_guardrail_support_case_scope\s+ENABLE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /ALTER\s+TABLE\s+source_truth_guardrail_support_case_scope\s+FORCE\s+ROW\s+LEVEL\s+SECURITY/i.test(
      sql,
    ) &&
    /CREATE\s+OR\s+REPLACE\s+FUNCTION\s+source_truth_guardrail_support_case_authorizes_target\s*\([\s\S]*auth_two_person_approval_scope_visible\s*\(\s*NULL\s*,\s*support_case_id_arg\s*\)[\s\S]*auth_support_recovery_case[\s\S]*source_truth_guardrail_scope:/i.test(
      sql,
    ) &&
    exactStringSet(
      policyNamesForTable(sql, "source_truth_guardrail_support_case_scope"),
      [
        "source_truth_guardrail_support_case_scope_platform_select",
        "source_truth_guardrail_support_case_scope_platform_insert",
      ],
    ) &&
    /FOR\s+SELECT/i.test(selectPolicy) &&
    !/\bOR\b/i.test(selectPolicyWithoutLiterals) &&
    /source_truth\.guardrail_event\.support_read/i.test(selectPolicy) &&
    /current_setting\s*\(\s*['"]app\.support_case_id['"]\s*,\s*true\s*\)\s*=\s*support_case_id\s*::\s*text/i.test(
      selectPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_store_id['"]\s*,\s*true\s*\)\s*=\s*store_id\s*::\s*text/i.test(
      selectPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_outlet_id['"]\s*,\s*true\s*\)\s*=\s*outlet_id\s*::\s*text/i.test(
      selectPolicy,
    ) &&
    /status\s*=\s*['"]active['"]/i.test(selectPolicy) &&
    /expires_at\s*>\s*now\s*\(\s*\)/i.test(selectPolicy) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)\s*~\s*['"]\^\[0-9a-f\]/i.test(
      selectPolicy,
    ) &&
    /auth_two_person_approval_scope_visible\s*\(\s*NULL\s*,\s*support_case_id\s*\)/i.test(
      selectPolicy,
    ) &&
    !/service:source-truth-diagnostics/i.test(selectPolicy) &&
    /FOR\s+INSERT/i.test(insertPolicy) &&
    !/\bOR\b/i.test(insertPolicyWithoutLiterals) &&
    /source_truth\.guardrail_event\.support_case_scope\.write/i.test(
      insertPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)\s*~\s*['"]\^\[0-9a-f\]/i.test(
      insertPolicy,
    ) &&
    /auth_two_person_approval_scope_visible\s*\(\s*NULL\s*,\s*support_case_id\s*\)/i.test(
      insertPolicy,
    ) &&
    !/service:source-truth-diagnostics/i.test(insertPolicy) &&
    /current_setting\s*\(\s*['"]app\.support_case_id['"]\s*,\s*true\s*\)\s*=\s*support_case_id\s*::\s*text/i.test(
      insertPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_store_id['"]\s*,\s*true\s*\)\s*=\s*store_id\s*::\s*text/i.test(
      insertPolicy,
    ) &&
    /current_setting\s*\(\s*['"]app\.support_case_outlet_id['"]\s*,\s*true\s*\)\s*=\s*outlet_id\s*::\s*text/i.test(
      insertPolicy,
    )
  );
}

function sourceTruthGuardrailEventAuditLinkPresent(table) {
  const auditCheck = checkConstraintExpression(
    table,
    "source_truth_guardrail_event_blocked_audit_required_check",
  );
  const normalizedAuditCheck = auditCheck.replace(/\s+/g, " ").trim();
  const allowedBlockedAuditExceptions = sqlStringLiterals(auditCheck).filter(
    (value) => v2032GuardrailCodes.includes(value),
  );
  return (
    /audit_event_id\s+UUID\s+REFERENCES\s+api_audit_log\s*\(\s*id\s*\)/i.test(
      table,
    ) &&
    /result\s*<>\s*['"]blocked['"]/i.test(auditCheck) &&
    /audit_event_id\s+IS\s+NOT\s+NULL/i.test(auditCheck) &&
    /^result\s*<>\s*['"]blocked['"]\s+OR\s+guardrail_code\s*=\s*['"]guardrail\.phase2_pos_not_phase1_blocker['"]\s+OR\s+audit_event_id\s+IS\s+NOT\s+NULL$/i.test(
      normalizedAuditCheck,
    ) &&
    exactStringSet(allowedBlockedAuditExceptions, [
      "guardrail.phase2_pos_not_phase1_blocker",
    ]) &&
    /guardrail_code\s*=\s*['"]guardrail\.phase2_pos_not_phase1_blocker['"]/i.test(
      auditCheck,
    ) &&
    v2032GuardrailCodes
      .filter((code) => code !== "guardrail.phase2_pos_not_phase1_blocker")
      .every((code) => table.includes(code))
  );
}

function sourceTruthGuardrailEventAppendOnly(sql) {
  const activeSQL = stripGooseDownSections(sql);
  const inspectionSQL = activeSQL.includes("source_truth_guardrail_event")
    ? activeSQL
    : sql;
  const body = functionDefinition(
    inspectionSQL,
    "prevent_source_truth_guardrail_event_mutation",
  );
  return (
    /RAISE\s+EXCEPTION[\s\S]*append-only/i.test(body) &&
    /--\s*\+goose\s+StatementBegin[\s\S]*?CREATE\s+(?:OR\s+REPLACE\s+)?FUNCTION\s+prevent_source_truth_guardrail_event_mutation\s*\([\s\S]*?\)\s*RETURNS\s+trigger[\s\S]*?AS\s+\$\$[\s\S]*?RAISE\s+EXCEPTION[\s\S]*append-only[\s\S]*?\$\$\s*;[\s\S]*?--\s*\+goose\s+StatementEnd/i.test(
      inspectionSQL,
    ) &&
    /CREATE\s+TRIGGER\s+source_truth_guardrail_event_append_only[\s\S]*BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+source_truth_guardrail_event/i.test(
      inspectionSQL,
    ) &&
    /CREATE\s+TRIGGER\s+source_truth_guardrail_event_append_only[\s\S]*FOR\s+EACH\s+ROW[\s\S]*EXECUTE\s+FUNCTION\s+prevent_source_truth_guardrail_event_mutation\s*\(\s*\)/i.test(
      inspectionSQL,
    )
  );
}

function sourceTruthGuardrailTenantPolicyExcludesPlatform(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  const using = parenthesizedClauseAfter(uncommented, /\bUSING\b/i);
  const withCheck = parenthesizedClauseAfter(uncommented, /\bWITH\s+CHECK\b/i);
  const platformTenant = platformTenantPattern();
  const excludesPlatform = new RegExp(
    String.raw`tenant_id\s*<>\s*${platformTenant}`,
    "i",
  );
  return excludesPlatform.test(using) && excludesPlatform.test(withCheck);
}

function v2026AuthRateLimitRouteCandidate(routePattern) {
  return (
    routePattern === "/v1/auth" ||
    routePattern.startsWith("/v1/auth/") ||
    routePattern === "/v1/admin/auth-support-recovery" ||
    routePattern.startsWith("/v1/admin/auth-support-recovery/")
  );
}

function duplicateValues(values) {
  const seen = new Set();
  const duplicates = new Set();
  for (const value of values) {
    if (seen.has(value)) {
      duplicates.add(value);
    }
    seen.add(value);
  }
  return Array.from(duplicates).sort();
}

function exactStringSet(actual, expected) {
  if (actual.length !== expected.length) {
    return false;
  }
  if (duplicateValues(actual).length > 0) {
    return false;
  }
  const actualSet = new Set(actual);
  return expected.every((value) => actualSet.has(value));
}

function stepUpActionInsertSQL(sql) {
  return topLevelSQLStatements(
    stripSQLComments(stripGooseDownSections(sql)),
  )
    .filter((statement) =>
      /^INSERT\s+INTO\s+auth_step_up_action\b/i.test(statement),
    )
    .map((statement) => `${statement};`)
    .join("\n");
}

function stepUpActionSeedKeys(sql) {
  const insertSQL = stepUpActionInsertSQL(sql);
  return Array.from(
    insertSQL.matchAll(/\(\s*['"]([a-z][a-z0-9_]*)['"]\s*,/gi),
  ).map((match) => match[1]);
}

function stepUpActionTupleRegex(action) {
  const routePatterns = action.routePatterns ?? [action.routePattern];
  return new RegExp(
    [
      String.raw`\(\s*${sqlLiteralPattern(action.actionKey)}`,
      sqlLiteralPattern(action.ownerSpecID),
      sqlLiteralPattern(action.capability),
      sqlArrayPattern(action.actors),
      sqlLiteralPattern(action.proofPolicy),
      String.raw`${action.ttlSeconds}`,
      sqlLiteralPattern(action.targetBinding),
      sqlLiteralPattern(action.twoPersonPolicy),
      sqlArrayPattern(routePatterns),
      sqlLiteralPattern("auth.step_up.denied"),
      String.raw`false`,
      sqlLiteralPattern("shadow"),
      String.raw`1\s*\)`,
    ].join(String.raw`\s*,\s*`),
    "i",
  );
}

function v2026ImportControlRoomActionEnforcementMigrationIsExact(sql) {
  const activeSQL = stripSQLComments(stripGooseDownSections(sql));
  const statements = topLevelSQLStatements(activeSQL);
  if (statements.length !== 1) {
    return false;
  }
  const statement = statements[0] ?? "";
  if (
    !/^DO\s+\$v2_026_import_control_room_action_enforcement\$[\s\S]*\$v2_026_import_control_room_action_enforcement\$$/i.test(
      statement,
    )
  ) {
    return false;
  }
  const expectedActions = v2026ImportControlRoomStepUpActions;
  const expectedKeys = expectedActions.map((action) => action.actionKey);
  const expectedKeysMatch =
    /expected_action_keys\s+CONSTANT\s+TEXT\[\]\s*:=\s*ARRAY\s*\[([\s\S]*?)\]\s*::TEXT\[\]/i.exec(
      statement,
    );
  const declaredKeys = expectedKeysMatch
    ? sqlStringLiterals(expectedKeysMatch[1] ?? "")
    : [];
  if (!exactStringSet(declaredKeys, expectedKeys)) {
    return false;
  }

  const whenKeys = Array.from(
    statement.matchAll(/\bWHEN\s+['"]([a-z][a-z0-9_]*)['"]/gi),
  ).map((match) => match[1] ?? "");
  if (
    whenKeys.length !== expectedKeys.length * 3 ||
    expectedKeys.some(
      (key) => whenKeys.filter((candidate) => candidate === key).length !== 3,
    ) ||
    (statement.match(/\bCASE\s+action_key\b/gi) ?? []).length !== 3
  ) {
    return false;
  }

  for (const action of expectedActions) {
    const routePattern = action.routePattern;
    const ownerPattern = new RegExp(
      `WHEN\\s+${sqlLiteralPattern(action.actionKey)}\\s+THEN\\s+${sqlLiteralPattern(action.ownerSpecID)}`,
      "i",
    );
    const capabilityPattern = new RegExp(
      `WHEN\\s+${sqlLiteralPattern(action.actionKey)}\\s+THEN\\s+${sqlLiteralPattern(action.capability)}`,
      "i",
    );
    const routePatternExpression = new RegExp(
      `WHEN\\s+${sqlLiteralPattern(action.actionKey)}\\s+THEN\\s+ARRAY\\s*\\[\\s*${sqlLiteralPattern(routePattern)}\\s*\\]\\s*::TEXT\\[\\]`,
      "i",
    );
    if (
      !ownerPattern.test(statement) ||
      !capabilityPattern.test(statement) ||
      !routePatternExpression.test(statement)
    ) {
      return false;
    }
  }

  const requiredFragments = [
    /SELECT\s+COUNT\(\*\)::INTEGER\s+INTO\s+expected_row_count[\s\S]*FROM\s+public\.auth_step_up_action/i,
    /SELECT\s+COUNT\(\*\)::INTEGER\s+INTO\s+matching_row_count[\s\S]*FROM\s+public\.auth_step_up_action/i,
    /action_key\s*=\s*ANY\s*\(\s*expected_action_keys\s*\)/i,
    /allowed_actor_types\s*=\s*ARRAY\s*\[\s*['"]tenant_member['"]\s*\]\s*::TEXT\[\]/i,
    /proof_policy\s*=\s*['"]staff_totp_or_webauthn['"]/i,
    /ttl_seconds\s*=\s*120/i,
    /target_binding\s*=\s*['"]resource['"]/i,
    /two_person_policy\s*=\s*['"]not_required['"]/i,
    /audit_event\s*=\s*['"]auth\.step_up\.denied['"]/i,
    /enabled\s*=\s*false/i,
    /enforcement_mode\s*=\s*['"]shadow['"]/i,
    /registry_version\s*=\s*1/i,
    /disabled_at\s+IS\s+NULL/i,
    /disabled_reason\s+IS\s+NULL/i,
    /disabled_by_actor_id\s+IS\s+NULL/i,
    /UPDATE\s+public\.auth_step_up_action\s+SET\s+enabled\s*=\s*true/i,
    /UPDATE\s+public\.auth_step_up_action\s+SET\s+enabled\s*=\s*true[\s\S]*enforcement_mode\s*=\s*['"]enforce['"][\s\S]*registry_version\s*=\s*1[\s\S]*disabled_at\s*=\s*NULL[\s\S]*disabled_reason\s*=\s*NULL[\s\S]*disabled_by_actor_id\s*=\s*NULL[\s\S]*WHERE\s+action_key\s*=\s*ANY\s*\(\s*expected_action_keys\s*\)\s*;/i,
    /enforcement_mode\s*=\s*['"]enforce['"]/i,
    /registry_version\s*=\s*1/i,
    /GET\s+DIAGNOSTICS\s+updated_row_count\s*=\s*ROW_COUNT/i,
    /updated_row_count\s*<>\s*cardinality\s*\(\s*expected_action_keys\s*\)/i,
  ];
  if (requiredFragments.some((fragment) => !fragment.test(statement))) {
    return false;
  }

  const updateStatements = statement.match(/\bUPDATE\s+public\.auth_step_up_action\b/gi) ?? [];
  const cardinalityGuards =
    statement.match(/\b(?:expected_row_count|matching_row_count|updated_row_count)\s*<>\s*cardinality\s*\(\s*expected_action_keys\s*\)\s+THEN/gi) ?? [];
  return (
    updateStatements.length === 1 &&
    cardinalityGuards.length === 3 &&
    !/\b(?:INSERT|DELETE|TRUNCATE|ALTER|DROP|GRANT|REVOKE)\b/i.test(
      stripSQLLiterals(statement),
    ) &&
    topLevelSQLStatements(stripSQLComments(gooseDownSection(sql))).length === 0
  );
}

function sqlArrayPattern(values) {
  return String.raw`ARRAY\[\s*${values.map(sqlLiteralPattern).join(String.raw`\s*,\s*`)}\s*\]::TEXT\[\]`;
}

function sqlLiteralPattern(value) {
  return String.raw`['"]${escapeRegExp(value)}['"]`;
}

function tableDefinition(sql, table) {
  const match = new RegExp(
    `CREATE\\s+TABLE\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?${table}\\s*\\(([\\s\\S]*?)\\);`,
    "i",
  ).exec(sql);
  return match?.[1] ?? "";
}

function checkConstraintExpression(sql, constraintName) {
  const match = new RegExp(
    `CONSTRAINT\\s+${escapeRegExp(constraintName)}\\s+CHECK\\s*`,
    "i",
  ).exec(sql);
  if (!match) {
    return "";
  }
  const openIndex = sql.indexOf("(", match.index + match[0].length);
  if (openIndex === -1) {
    return "";
  }
  return balancedParenthesizedContent(sql, openIndex);
}

function alterAddedColumnDefinitions(sql, tables) {
  const definitions = [];
  for (const table of tables) {
    const pattern = new RegExp(`ALTER\\s+TABLE\\s+(?:IF\\s+EXISTS\\s+)?${table}\\s+ADD\\s+COLUMN\\s+(?:IF\\s+NOT\\s+EXISTS\\s+)?([^;]+);`, "ig");
    let match;
    while ((match = pattern.exec(sql)) !== null) {
      definitions.push(match[1] ?? "");
    }
  }
  return definitions.join("\n");
}

function constraintValidatedIfNotValid(sql, constraintName) {
  const name = escapeRegExp(constraintName);
  const hasNotValidRepair = new RegExp(
    `CONSTRAINT\\s+${name}\\b[^;]*?NOT\\s+VALID`,
    "i",
  ).test(sql);
  return (
    !hasNotValidRepair ||
    new RegExp(`VALIDATE\\s+CONSTRAINT\\s+${name}\\b`, "i").test(sql)
  );
}

function gooseDownSection(sql) {
  const match = /--\s*\+goose\s+Down\b([\s\S]*)$/i.exec(sql);
  return match?.[1] ?? "";
}

function functionDefinition(sql, functionName) {
  const pattern = new RegExp(
    `CREATE\\s+(?:OR\\s+REPLACE\\s+)?FUNCTION\\s+${escapeRegExp(functionName)}\\s*\\([\\s\\S]*?\\)[\\s\\S]*?AS\\s+\\$\\$([\\s\\S]*?)\\$\\$`,
    "ig",
  );
  let body = "";
  let match;
  while ((match = pattern.exec(sql)) !== null) {
    body = match[1] ?? "";
  }
  return body;
}

function policyDefinition(sql, policyName, tableName) {
  const activeSQL = stripGooseDownSections(sql);
  return rawPolicyDefinition(activeSQL, policyName, tableName);
}

function rawPolicyDefinition(sql, policyName, tableName) {
  const pattern = new RegExp(
    `CREATE\\s+POLICY\\s+${escapeRegExp(policyName)}\\s+ON\\s+${escapeRegExp(tableName)}\\b([\\s\\S]*?);`,
    "ig",
  );
  let body = "";
  let match;
  while ((match = pattern.exec(sql)) !== null) {
    body = match[0] ?? "";
  }
  return body;
}

function policyNamesForTable(sql, tableName) {
  const activeSQL = stripGooseDownSections(sql);
  const pattern = new RegExp(
    `CREATE\\s+POLICY\\s+([A-Za-z_][A-Za-z0-9_]*)\\s+ON\\s+${escapeRegExp(tableName)}\\b`,
    "ig",
  );
  return Array.from(activeSQL.matchAll(pattern)).map((match) => match[1] ?? "");
}

function stripSQLStringLiterals(sql) {
  return sql
    .replace(/'(?:[^']|'')*'/g, (literal) => " ".repeat(literal.length))
    .replace(
      /(\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$)[\s\S]*?\1/g,
      (literal) => " ".repeat(literal.length),
    );
}

function tenantPolicyEnforcesCurrentTenant(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  const using = parenthesizedClauseAfter(uncommented, /\bUSING\b/i);
  const withCheck = parenthesizedClauseAfter(uncommented, /\bWITH\s+CHECK\b/i);
  return (
    tenantPolicyExpressionIsStrict(using) &&
    tenantPolicyExpressionIsStrict(withCheck)
  );
}

function tenantPolicyExpressionIsStrict(expression) {
  const currentTenant = currentTenantSettingPattern();
  const platformTenant = platformTenantPattern();
  const tenantMatch = String.raw`tenant_id\s*=\s*${currentTenant}`;
  const tenantNotPlatform = String.raw`tenant_id\s*<>\s*${platformTenant}`;
  return new RegExp(String.raw`^\s*${tenantMatch}\s*$`, "i").test(
    expression,
  ) || new RegExp(
    String.raw`^\s*(?:${tenantNotPlatform}\s+AND\s+${tenantMatch}|${tenantMatch}\s+AND\s+${tenantNotPlatform})\s*$`,
    "i",
  ).test(expression);
}

function currentTenantSettingPattern() {
  return String.raw`NULLIF\s*\(\s*current_setting\s*\(\s*['"]app\.tenant_id['"]\s*,\s*true\s*\)\s*,\s*''\s*\)\s*::\s*uuid`;
}

function platformTenantPattern() {
  return String.raw`['"]00000000-0000-0000-0000-000000000000['"]\s*::\s*uuid`;
}

function parenthesizedClauseAfter(sql, keywordPattern) {
  const match = keywordPattern.exec(sql);
  if (!match) {
    return "";
  }
  const openIndex = sql.indexOf("(", match.index + match[0].length);
  if (openIndex === -1) {
    return "";
  }
  return balancedParenthesizedContent(sql, openIndex);
}

function balancedParenthesizedContent(sql, openIndex) {
  let depth = 0;
  let inSingleQuote = false;
  for (let index = openIndex; index < sql.length; index++) {
    const char = sql[index];
    const next = sql[index + 1];
    if (inSingleQuote) {
      if (char === "'" && next === "'") {
        index++;
        continue;
      }
      if (char === "'") {
        inSingleQuote = false;
      }
      continue;
    }
    if (char === "'") {
      inSingleQuote = true;
      continue;
    }
    if (char === "(") {
      depth++;
      continue;
    }
    if (char !== ")") {
      continue;
    }
    depth--;
    if (depth === 0) {
      return sql.slice(openIndex + 1, index);
    }
  }
  return "";
}

function unapprovedBypassRLSStatements(sql) {
  const findings = [];
  for (const rawStatement of sql.split(";")) {
    const executable = stripSQLComments(rawStatement);
    if (!/\bBYPASSRLS\b/i.test(executable)) {
      continue;
    }
    if (approvedBypassRLSStatement(rawStatement, executable)) {
      continue;
    }
    findings.push(oneLine(executable).slice(0, 180));
  }
  return findings;
}

function approvedBypassRLSStatement(rawStatement, executableStatement) {
  if (!/zapna:approved-bypassrls-platform-aggregate/i.test(rawStatement)) {
    return false;
  }
  const roleMatch =
    /\b(?:CREATE|ALTER)\s+ROLE\s+([a-z_][a-z0-9_]*)\b[\s\S]*\bBYPASSRLS\b/i.exec(
      executableStatement,
    );
  return Boolean(roleMatch && roleMatch[1].startsWith("platform_aggregate_"));
}

function stripSQLComments(sql) {
  let output = "";
  for (let index = 0; index < sql.length; ) {
    const char = sql[index];
    const next = sql[index + 1];
    const dollarTag = char === "$" ? sqlDollarTagAt(sql, index) : "";
    if (char === "'" || char === '"' || dollarTag !== "") {
      const end =
        dollarTag !== ""
          ? sql.indexOf(dollarTag, index + dollarTag.length)
          : sqlQuotedEnd(sql, index, char);
      const length =
        end === -1
          ? sql.length - index
          : end - index + (dollarTag === "" ? 1 : dollarTag.length);
      output += sql.slice(index, index + length);
      index += length;
      continue;
    }
    if (char === "-" && next === "-") {
      while (index < sql.length && !/[\r\n]/.test(sql[index] ?? "")) {
        output += " ";
        index++;
      }
      continue;
    }
    if (char === "/" && next === "*") {
      let depth = 0;
      while (index < sql.length) {
        const current = sql[index];
        const following = sql[index + 1];
        if (current === "/" && following === "*") {
          depth++;
          output += "  ";
          index += 2;
          continue;
        }
        if (current === "*" && following === "/") {
          depth--;
          output += "  ";
          index += 2;
          if (depth === 0) {
            break;
          }
          continue;
        }
        output += /[\r\n]/.test(current ?? "") ? current : " ";
        index++;
      }
      continue;
    }
    output += char;
    index++;
  }
  return output;
}

function sqlDollarTagAt(sql, index) {
  return /^\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$/.exec(sql.slice(index))?.[0] ?? "";
}

function sqlQuotedEnd(sql, start, quote) {
  for (let index = start + 1; index < sql.length; index++) {
    if (sql[index] !== quote) {
      continue;
    }
    if (sql[index + 1] === quote) {
      index++;
      continue;
    }
    return index;
  }
  return -1;
}

function sqlQuotedFragments(sql) {
  const fragments = [];
  for (let index = 0; index < sql.length; index++) {
    const quote = sql[index];
    const dollarTag = quote === "$" ? sqlDollarTagAt(sql, index) : "";
    if (quote !== "'" && dollarTag === "") {
      continue;
    }
    const close =
      dollarTag === ""
        ? sqlQuotedEnd(sql, index, quote)
        : sql.indexOf(dollarTag, index + dollarTag.length);
    if (close === -1) {
      break;
    }
    const contentStart = index + (dollarTag || quote).length;
    const end = close + (dollarTag || quote).length;
    fragments.push({
      start: index,
      end,
      value: sql.slice(contentStart, close).replaceAll("''", "'"),
    });
    index = end - 1;
  }
  return fragments;
}

function sqlExecutableLiteral(expression) {
  const value = expression?.trim() ?? "";
  const stringValue = sqlStringLiteral(value);
  if (stringValue !== undefined) {
    return stringValue;
  }
  const dollarTag = sqlDollarTagAt(value, 0);
  return dollarTag !== "" && value.endsWith(dollarTag)
    ? value.slice(dollarTag.length, -dollarTag.length)
    : undefined;
}

function sqlDollarQuotedBodies(sql) {
  return Array.from(
    sql.matchAll(/(\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$)([\s\S]*?)\1/g),
  ).map((match) => match[2] ?? "");
}

function stripGooseDownSections(sql) {
  return sql.replace(
    /--\s*\+goose\s+Down\b[\s\S]*?(?=--\s*\+goose\s+Up\b|$)/gi,
    "",
  );
}

function oneLine(value) {
  return value.trim().replace(/\s+/g, " ");
}

function quotedLiteralRegex(value) {
  return new RegExp(`['"]${escapeRegExp(value)}['"]`, "i");
}

function sqlInLiteralValues(sql, columnName) {
  const match = new RegExp(
    `${escapeRegExp(columnName)}\\s+IN\\s*\\(([\\s\\S]*?)\\)`,
    "i",
  ).exec(sql);
  if (!match) {
    return [];
  }
  return Array.from(match[1].matchAll(/['"]([^'"]+)['"]/g)).map(
    (literal) => literal[1],
  );
}

function sqlStringLiterals(sql) {
  return Array.from(sql.matchAll(/['"]([^'"]+)['"]/g)).map(
    (literal) => literal[1],
  );
}

function stripSQLLiterals(sql) {
  return sql.replace(/'([^']|'')*'/g, "''").replace(/"([^"]|"")*"/g, '""');
}

function extractInsertRows(sql, tableName) {
  const rows = [];
  const insertPattern = new RegExp(
    `INSERT\\s+INTO\\s+${escapeRegExp(tableName)}\\s*\\(([\\s\\S]*?)\\)\\s*VALUES\\s*([\\s\\S]*?);`,
    "gi",
  );
  for (const match of sql.matchAll(insertPattern)) {
    const columns = splitSQLTopLevel(match[1]).map((column) =>
      column.trim().toLowerCase(),
    );
    for (const tuple of extractSQLTuples(match[2])) {
      const values = splitSQLTopLevel(tuple);
      if (values.length !== columns.length) {
        continue;
      }
      rows.push(Object.fromEntries(columns.map((column, index) => [column, values[index]])));
    }
  }
  return rows;
}

function extractSQLTuples(valuesSQL) {
  const tuples = [];
  let start = -1;
  let depth = 0;
  let quoted = false;
  for (let index = 0; index < valuesSQL.length; index += 1) {
    const character = valuesSQL[index];
    if (quoted) {
      if (character === "'" && valuesSQL[index + 1] === "'") {
        index += 1;
      } else if (character === "'") {
        quoted = false;
      }
      continue;
    }
    if (character === "'") {
      quoted = true;
    } else if (character === "(") {
      if (depth === 0) {
        start = index + 1;
      }
      depth += 1;
    } else if (character === ")") {
      depth -= 1;
      if (depth === 0 && start >= 0) {
        tuples.push(valuesSQL.slice(start, index));
        start = -1;
      }
    }
  }
  return tuples;
}

function splitSQLTopLevel(value) {
  const parts = [];
  let start = 0;
  let depth = 0;
  let quoted = false;
  for (let index = 0; index < value.length; index += 1) {
    const character = value[index];
    if (quoted) {
      if (character === "'" && value[index + 1] === "'") {
        index += 1;
      } else if (character === "'") {
        quoted = false;
      }
      continue;
    }
    if (character === "'") {
      quoted = true;
    } else if (character === "(" || character === "[") {
      depth += 1;
    } else if (character === ")" || character === "]") {
      depth -= 1;
    } else if (character === "," && depth === 0) {
      parts.push(value.slice(start, index).trim());
      start = index + 1;
    }
  }
  parts.push(value.slice(start).trim());
  return parts;
}

function sqlStringLiteral(value) {
  const match = /^'((?:''|[^'])*)'(?:\s*::[\w.]+)?$/i.exec(
    value?.trim() ?? "",
  );
  return match ? match[1].replace(/''/g, "'") : undefined;
}

function unsafeRateLimitCounterColumnPattern() {
  return /(?:^|[^a-z0-9_])(raw_(?:key|phone|token|otp|ip|provider_payload)|bucket_key|phone_number|ip_address|full_ip|full_user_agent|user_agent|bearer_token|provider_payload|provider_secret|private_key|secret)(?:$|[^a-z0-9_])/i;
}

function activeNamespaceAliasRegex(value) {
  return new RegExp(`['"]${escapeRegExp(value)}(?:/[^'"]*)?['"]`, "i");
}

function runtimeRouteSeedsActive(sql) {
  return v2050RuntimeRouteSeeds.every(([routePattern, method]) => {
    const pattern = new RegExp(
      `${escapeRegExp(`'${routePattern}'`)}\\s*,\\s*${escapeRegExp(`'${method}'`)}\\s*,\\s*1\\s*,\\s*['"]1\\.0\\.0['"]\\s*,\\s*['"]active['"]`,
      "i",
    );
    return pattern.test(sql);
  });
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function sqlCodeShape(
  sql,
  preserveLineComments = false,
  preserveQuotedIdentifiers = false,
) {
  // Parser offsets are UTF-16 code-unit indexes. Preserve that exact length so
  // source/shape fragments cannot be desynchronized by astral characters.
  const output = sql.split("");
  const blank = (start, end) => {
    for (let index = start; index < end; index += 1) {
      if (!/[\r\n]/.test(output[index] ?? "")) {
        output[index] = " ";
      }
    }
  };

  for (let index = 0; index < sql.length; ) {
    const char = sql[index];
    const next = sql[index + 1];
    if (char === "-" && next === "-") {
      let end = index + 2;
      while (end < sql.length && !/[\r\n]/.test(sql[end] ?? "")) {
        end += 1;
      }
      if (!preserveLineComments) {
        blank(index, end);
      }
      index = end;
      continue;
    }
    if (char === "/" && next === "*") {
      let end = index;
      let depth = 0;
      while (end < sql.length) {
        if (sql[end] === "/" && sql[end + 1] === "*") {
          depth += 1;
          end += 2;
          continue;
        }
        if (sql[end] === "*" && sql[end + 1] === "/") {
          depth -= 1;
          end += 2;
          if (depth === 0) {
            break;
          }
          continue;
        }
        end += 1;
      }
      blank(index, end);
      index = end;
      continue;
    }
    if (char === "'" || char === '"') {
      const quotedEnd = sqlQuotedEnd(sql, index, char);
      const end = quotedEnd === -1 ? sql.length : quotedEnd + 1;
      blank(index, end);
      if (char === '"' && preserveQuotedIdentifiers && quotedEnd !== -1) {
        const identifier = sql
          .slice(index + 1, quotedEnd)
          .replaceAll('""', '"');
        if (/^[A-Za-z_][A-Za-z0-9_]*$/.test(identifier)) {
          for (
            let offset = 0;
            offset < identifier.length;
            offset += 1
          ) {
            output[index + 1 + offset] = identifier[offset].toLowerCase();
          }
        }
      }
      index = end;
      continue;
    }
    const dollarTag = char === "$" ? sqlDollarTagAt(sql, index) : "";
    if (dollarTag !== "") {
      const close = sql.indexOf(dollarTag, index + dollarTag.length);
      const end = close === -1 ? sql.length : close + dollarTag.length;
      blank(index, end);
      index = end;
      continue;
    }
    index += 1;
  }
  return output.join("");
}

function v2068StatementRecords(statements) {
  return statements.map((source) => ({
    source,
    shape: sqlCodeShape(source, false, true).replace(/\s*\.\s*/g, "."),
  }));
}

function v2068OnlyStatement(records, pattern) {
  const matches = records.filter((record) =>
    pattern.test(oneLine(record.shape)),
  );
  return matches.length === 1 ? matches[0] : { source: "", shape: "" };
}

function v2068OnlyRawStatement(records, pattern) {
  const matches = records.filter((record) =>
    pattern.test(record.source.trim()),
  );
  return matches.length === 1 ? matches[0] : { source: "", shape: "" };
}

function v2068ParenthesizedFragment(source, shape, openIndex) {
  if (shape[openIndex] !== "(") {
    return { source: "", shape: "" };
  }
  let depth = 0;
  for (let index = openIndex; index < shape.length; index += 1) {
    if (shape[index] === "(") {
      depth += 1;
    } else if (shape[index] === ")") {
      depth -= 1;
      if (depth === 0) {
        return {
          source: source.slice(openIndex + 1, index),
          shape: shape.slice(openIndex + 1, index),
        };
      }
    }
  }
  return { source: "", shape: "" };
}

function v2068TableFragment(record, tableName) {
  const match = new RegExp(
    `^\\s*CREATE\\s+TABLE\\s+public\\.${escapeRegExp(tableName)}\\s*`,
    "i",
  ).exec(record.shape);
  if (!match) {
    return { source: "", shape: "" };
  }
  const openIndex = record.shape.indexOf("(", match.index + match[0].length);
  return v2068ParenthesizedFragment(record.source, record.shape, openIndex);
}

function v2068ConstraintFragment(table, constraintName) {
  const pattern = new RegExp(
    `CONSTRAINT\\s+${escapeRegExp(constraintName)}\\s+CHECK\\s*`,
    "ig",
  );
  const matches = Array.from(table.shape.matchAll(pattern));
  if (matches.length !== 1) {
    return { source: "", shape: "" };
  }
  const match = matches[0];
  const openIndex = table.shape.indexOf(
    "(",
    match.index + match[0].length,
  );
  return v2068ParenthesizedFragment(table.source, table.shape, openIndex);
}

function v2068TableColumnMatches(table, columnName, definitionPattern) {
  return new RegExp(
    `(?:^|,)\\s*${escapeRegExp(columnName)}\\s+${definitionPattern}`,
    "i",
  ).test(table.shape);
}

function v2068StringLiteralAfter(fragment, pattern) {
  const match = pattern.exec(fragment.shape);
  if (!match) {
    return undefined;
  }
  const tail = fragment.source.slice(match.index + match[0].length);
  const literal = /^\s*'((?:''|[^'])*)'/.exec(tail);
  return literal?.[1].replaceAll("''", "'");
}

function v2068InStringLiterals(fragment, columnName) {
  const match = new RegExp(
    `\\b${escapeRegExp(columnName)}\\s+IN\\s*`,
    "i",
  ).exec(fragment.shape);
  if (!match) {
    return [];
  }
  const openIndex = fragment.shape.indexOf(
    "(",
    match.index + match[0].length,
  );
  const values = v2068ParenthesizedFragment(
    fragment.source,
    fragment.shape,
    openIndex,
  );
  if (values.source === "" || !/^[\s,]*$/.test(values.shape)) {
    return [];
  }
  return Array.from(values.source.matchAll(/'((?:''|[^'])*)'/g)).map(
    (literal) => literal[1].replaceAll("''", "'"),
  );
}

function v2068DollarBody(statement, prefixPattern, expectedTag) {
  const source = statement.trim();
  const prefix = prefixPattern.exec(source);
  if (!prefix) {
    return "";
  }
  const tail = source.slice(prefix.index + prefix[0].length);
  const opening = /^\s*(\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$)/.exec(tail);
  if (!opening || opening[1] !== expectedTag) {
    return "";
  }
  const bodyStart = opening[0].length;
  const close = tail.indexOf(expectedTag, bodyStart);
  if (
    close === -1 ||
    tail.slice(close + expectedTag.length).trim() !== ""
  ) {
    return "";
  }
  return tail.slice(bodyStart, close);
}

function v2068GooseBlockIdentity(statement) {
  const shape = oneLine(sqlCodeShape(statement));
  const functionMatch =
    /^CREATE\s+FUNCTION\s+public\.(v2_068_[A-Za-z0-9_]+)\s*\(/i.exec(shape);
  if (functionMatch) {
    return `function:${functionMatch[1].toLowerCase()}`;
  }
  const doMatch =
    /^DO\s+(\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$)/i.exec(statement.trim());
  return doMatch ? `do:${doMatch[1].toLowerCase()}` : "";
}

function v2068GooseStatementBlocksAreExecutable(activeSection) {
  const directiveView = sqlCodeShape(activeSection, true);
  const directives = Array.from(
    directiveView.matchAll(
      /^[\t ]*--[\t ]*\+goose[\t ]+(StatementBegin|StatementEnd)[\t ]*(?:\r?\n|$)/gim,
    ),
  );
  const blocks = [];
  let begin;
  for (const directive of directives) {
    const kind = directive[1].toLowerCase();
    if (kind === "statementbegin") {
      if (begin) {
        return false;
      }
      begin = {
        start: directive.index,
        end: directive.index + directive[0].length,
      };
      continue;
    }
    if (!begin) {
      return false;
    }
    blocks.push({
      start: begin.start,
      end: directive.index + directive[0].length,
      body: activeSection.slice(begin.end, directive.index),
    });
    begin = undefined;
  }
  if (begin) {
    return false;
  }

  const identities = [];
  for (const block of blocks) {
    const statements = topLevelSQLStatements(stripSQLComments(block.body));
    if (
      statements.length !== 1 ||
      statements[0].startsWith("__unparsed_sql__")
    ) {
      return false;
    }
    identities.push(v2068GooseBlockIdentity(statements[0]));
  }
  if (
    !exactStringSet(identities, [
      "function:v2_068_reject_overcommitment_exception_mutation",
      "do:$v2_068_bounded_preflight$",
      "do:$v2_068_bounded_scan$",
      "do:$v2_068_bounded_postflight$",
      "function:v2_068_cover_stock_snapshot_insert",
      "do:$v2_068_final_invariants$",
    ])
  ) {
    return false;
  }

  const outside = Array.from(activeSection);
  for (const block of blocks) {
    for (let index = block.start; index < block.end; index += 1) {
      if (!/[\r\n]/.test(outside[index] ?? "")) {
        outside[index] = " ";
      }
    }
  }
  const outsideStatements = topLevelSQLStatements(
    stripSQLComments(outside.join("")),
  );
  return (
    outsideStatements.every(
      (statement) => !statement.startsWith("__unparsed_sql__"),
    ) &&
    !outsideStatements.some((statement) =>
      /^(?:CREATE\s+FUNCTION|DO)\b/i.test(oneLine(sqlCodeShape(statement))),
    )
  );
}

function v2068StockAccountChecks(sql, expectedSHA256) {
  const directiveView = sqlCodeShape(sql, true);
  const upMarkers = Array.from(
    directiveView.matchAll(/^--\s*\+goose\s+Up\s*$/gim),
  );
  const downMarkers = Array.from(
    directiveView.matchAll(/^--\s*\+goose\s+Down\s*$/gim),
  );
  const upMarker = upMarkers[0];
  const downMarker = downMarkers[0];
  const gooseSectionsAreExact =
    upMarkers.length === 1 &&
    downMarkers.length === 1 &&
    upMarker.index === 0 &&
    downMarker.index > upMarker[0].length;
  const activeSection = gooseSectionsAreExact
    ? sql.slice(upMarker[0].length, downMarker.index)
    : "";
  const activeSQL = stripSQLComments(activeSection);
  const activeStatements = topLevelSQLStatements(activeSQL);
  const statementRecords = v2068StatementRecords(activeStatements);
  const requiredDoBodies = [
    {
      tag: "$v2_068_bounded_preflight$",
      sha256: v2068BoundedPreflightBodySHA256,
    },
    {
      tag: "$v2_068_bounded_scan$",
      sha256: v2068BoundedScanBodySHA256,
    },
    {
      tag: "$v2_068_bounded_postflight$",
      sha256: v2068BoundedPostflightBodySHA256,
    },
    {
      tag: "$v2_068_final_invariants$",
      sha256: v2068FinalInvariantsBodySHA256,
    },
  ].map(({ tag, sha256 }) => {
    const statement = v2068OnlyRawStatement(
      statementRecords,
      new RegExp(`^DO\\s+${escapeRegExp(tag)}`, "i"),
    );
    return {
      body: v2068DollarBody(statement.source, /^DO\s*/i, tag),
      sha256,
    };
  });
  const requiredDoBodiesAreReviewed =
    requiredDoBodies.every(({ body }) => body !== "") &&
    requiredDoBodies.every(
      ({ body, sha256 }) =>
        !/\bEXECUTE\b/i.test(sqlCodeShape(body)) &&
        createHash("sha256").update(body, "utf8").digest("hex") === sha256,
    );
  const topLevelStatementSetIsReviewed =
    statementRecords.length === 30 &&
    statementRecords.every((record) => {
      const statement = oneLine(record.shape);
      return (
        /^CREATE\s+TABLE\s+public\.(?:listing_stock_account|stock_overcommitment_exception)\s*\(/i.test(
          statement,
        ) ||
        /^CREATE\s+INDEX\s+(?:listing_stock_account_source_fact_idx|stock_overcommitment_exception_listing_detected_idx)\s+ON\b/i.test(
          statement,
        ) ||
        /^ALTER\s+TABLE\s+public\.(?:listing_stock_account|stock_overcommitment_exception)\s+(?:ENABLE|FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.test(
          statement,
        ) ||
        /^CREATE\s+POLICY\s+(?:listing_stock_account_tenant_isolation|stock_overcommitment_exception_tenant_isolation)\s+ON\b/i.test(
          statement,
        ) ||
        /^(?:GRANT|REVOKE)\b/i.test(statement) ||
        /^CREATE\s+FUNCTION\s+public\.(?:v2_068_reject_overcommitment_exception_mutation|v2_068_cover_stock_snapshot_insert)\s*\(/i.test(
          statement,
        ) ||
        /^CREATE\s+TRIGGER\s+(?:stock_overcommitment_exception_immutable|stock_snapshot_v2_068_account_coverage)\b/i.test(
          statement,
        ) ||
        /^DO\s+\$v2_068_(?:bounded_preflight|bounded_scan|bounded_postflight|final_invariants)\$/i.test(
          record.source.trim(),
        ) ||
        /^SET\s+LOCAL\s+ROLE\s+(?:NONE|zapna_core_owner)$/i.test(statement)
      );
    });
  const activeSectionParses =
    activeSQL.trim() !== "" &&
    activeStatements.length > 0 &&
    activeStatements.every(
      (statement) => !statement.startsWith("__unparsed_sql__"),
    ) &&
    v2068GooseStatementBlocksAreExecutable(activeSection);
  const candidateBytesAreReviewed =
    sql !== "" &&
    createHash("sha256").update(sql, "utf8").digest("hex") ===
      expectedSHA256;
  const candidateIsReviewed =
    candidateBytesAreReviewed &&
    gooseSectionsAreExact &&
    activeSectionParses &&
    topLevelStatementSetIsReviewed &&
    requiredDoBodiesAreReviewed;
  const candidateReviewAction =
    `Restore the exact reviewed ${v2068StockAccountMigrationPath} bytes ` +
    `(SHA-256 ${v2068StockAccountMigrationSHA256}); semantically equivalent ` +
    "or retagged SQL requires a coordinated gate hash update and fresh review.";
  const accountTable = v2068TableFragment(
    v2068OnlyStatement(
      statementRecords,
      /^CREATE\s+TABLE\s+public\.listing_stock_account\s*\(/i,
    ),
    "listing_stock_account",
  );
  const exceptionTable = v2068TableFragment(
    v2068OnlyStatement(
      statementRecords,
      /^CREATE\s+TABLE\s+public\.stock_overcommitment_exception\s*\(/i,
    ),
    "stock_overcommitment_exception",
  );
  const accountCounts = v2068ConstraintFragment(
    accountTable,
    "listing_stock_account_counts_nonnegative_check",
  );
  const accountAvailable = v2068ConstraintFragment(
    accountTable,
    "listing_stock_account_available_exact_check",
  );
  const accountSource = v2068ConstraintFragment(
    accountTable,
    "listing_stock_account_source_complete_check",
  );
  const accountSuppression = v2068ConstraintFragment(
    accountTable,
    "listing_stock_account_suppression_complete_check",
  );
  const exceptionCounts = v2068ConstraintFragment(
    exceptionTable,
    "stock_overcommitment_exception_counts_nonnegative_check",
  );
  const exceptionOvercommitted = v2068ConstraintFragment(
    exceptionTable,
    "stock_overcommitment_exception_is_overcommitted_check",
  );
  const exceptionHash = v2068ConstraintFragment(
    exceptionTable,
    "stock_overcommitment_exception_provenance_hash_check",
  );
  const stockAccountSchemaIsStrict =
    accountTable.source !== "" &&
    exceptionTable.source !== "" &&
    createHash("sha256")
      .update(accountTable.source, "utf8")
      .digest("hex") === v2068StockAccountTableBodySHA256 &&
    createHash("sha256")
      .update(exceptionTable.source, "utf8")
      .digest("hex") === v2068OvercommitmentTableBodySHA256 &&
    [
      "tenant_id",
      "store_id",
      "outlet_id",
      "listing_id",
    ].every((column) =>
      v2068TableColumnMatches(
        accountTable,
        column,
        "UUID\\s+NOT\\s+NULL\\b",
      ),
    ) &&
    [
      "imported_on_hand",
      "active_unfulfilled_commitments",
      "fulfilled_consumption_after_source_observed_at",
      "available_to_sell",
    ].every((column) =>
      v2068TableColumnMatches(
        accountTable,
        column,
        "BIGINT\\s+NOT\\s+NULL\\s+DEFAULT\\s+0\\b",
      ),
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "source_observed_at",
      "TIMESTAMPTZ\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "source_provenance_kind",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "source_provenance_hash",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "source_fact_id",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "source_version",
      "BIGINT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "online_suppressed_at",
      "TIMESTAMPTZ\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "online_suppression_reason",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "online_suppression_source_producer",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "online_suppression_source_fact_id",
      "TEXT\\b(?!\\s+NOT\\s+NULL\\b)",
    ) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(
      accountTable.shape,
    ) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)\s+REFERENCES\s+listing\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(
      accountTable.shape.replace(/\bpublic\./gi, ""),
    ) &&
    [
      "imported_on_hand",
      "active_unfulfilled_commitments",
      "fulfilled_consumption_after_source_observed_at",
      "available_to_sell",
    ].every((column) =>
      new RegExp(`\\b${column}\\s*>=\\s*0\\b`, "i").test(
        accountCounts.shape,
      ),
    ) &&
    /available_to_sell\s*=\s*GREATEST\s*\(\s*imported_on_hand::NUMERIC\s*-\s*active_unfulfilled_commitments::NUMERIC\s*-\s*fulfilled_consumption_after_source_observed_at::NUMERIC\s*,\s*0::NUMERIC\s*\)/i.test(
      accountAvailable.shape,
    ) &&
    /source_observed_at\s+IS\s+NULL/i.test(accountSource.shape) &&
    /source_provenance_kind\s+IS\s+NULL/i.test(accountSource.shape) &&
    /source_provenance_hash\s+IS\s+NULL/i.test(accountSource.shape) &&
    /source_fact_id\s+IS\s+NULL/i.test(accountSource.shape) &&
    /source_version\s+IS\s+NULL/i.test(accountSource.shape) &&
    /imported_on_hand\s*=\s*0\b/i.test(accountSource.shape) &&
    /source_observed_at\s+IS\s+NOT\s+NULL/i.test(accountSource.shape) &&
    !/\bOR\s+TRUE\b/i.test(accountSource.shape) &&
    exactStringSet(v2068InStringLiterals(accountSource, "source_provenance_kind"), [
      "source_field",
      "source_export_metadata",
      "operator_attested",
    ]) &&
    v2068StringLiteralAfter(
      accountSource,
      /\bsource_provenance_hash\s*~/i,
    ) === "^sha256:[0-9a-f]{64}$" &&
    /source_fact_id\s*~/i.test(accountSource.shape) &&
    /source_version\s*>\s*0\b/i.test(accountSource.shape) &&
    /online_suppressed_at\s+IS\s+NULL/i.test(accountSuppression.shape) &&
    /online_suppression_reason\s+IS\s+NULL/i.test(accountSuppression.shape) &&
    /online_suppression_source_producer\s+IS\s+NULL/i.test(
      accountSuppression.shape,
    ) &&
    /online_suppression_source_fact_id\s+IS\s+NULL/i.test(
      accountSuppression.shape,
    ) &&
    /online_suppressed_at\s+IS\s+NOT\s+NULL/i.test(
      accountSuppression.shape,
    ) &&
    v2068StringLiteralAfter(
      accountSuppression,
      /\bonline_suppression_reason\s*=/i,
    ) === "picker_unavailable" &&
    v2068TableColumnMatches(
      accountTable,
      "version",
      "BIGINT\\s+NOT\\s+NULL\\s+DEFAULT\\s+1\\b",
    ) &&
    v2068TableColumnMatches(
      accountTable,
      "updated_at",
      "TIMESTAMPTZ\\s+NOT\\s+NULL\\s+DEFAULT\\s+now\\s*\\(\\s*\\)",
    ) &&
    /listing_stock_account_version_positive_check\s+CHECK\s*\(\s*version\s*>\s*0\s*\)/i.test(
      accountTable.shape,
    ) &&
    [
      "tenant_id",
      "store_id",
      "outlet_id",
      "exception_id",
      "listing_id",
    ].every((column) =>
      v2068TableColumnMatches(
        exceptionTable,
        column,
        "UUID\\s+NOT\\s+NULL\\b",
      ),
    ) &&
    /PRIMARY\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*exception_id\s*\)/i.test(
      exceptionTable.shape,
    ) &&
    /FOREIGN\s+KEY\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)\s+REFERENCES\s+listing_stock_account\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)/i.test(
      exceptionTable.shape.replace(/\bpublic\./gi, ""),
    ) &&
    /UNIQUE\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*,\s*source_fact_id\s*\)/i.test(
      exceptionTable.shape,
    ) &&
    v2068TableColumnMatches(
      exceptionTable,
      "source_fact_id",
      "TEXT\\s+NOT\\s+NULL\\b",
    ) &&
    v2068TableColumnMatches(
      exceptionTable,
      "source_provenance_hash",
      "TEXT\\s+NOT\\s+NULL\\b",
    ) &&
    [
      "imported_on_hand",
      "active_unfulfilled_commitments",
      "fulfilled_consumption_after_source_observed_at",
    ].every((column) =>
      v2068TableColumnMatches(
        exceptionTable,
        column,
        "BIGINT\\s+NOT\\s+NULL\\b",
      ),
    ) &&
    v2068TableColumnMatches(
      exceptionTable,
      "detected_at",
      "TIMESTAMPTZ\\s+NOT\\s+NULL\\s+DEFAULT\\s+now\\s*\\(\\s*\\)",
    ) &&
    v2068StringLiteralAfter(
      exceptionHash,
      /\bsource_provenance_hash\s*~/i,
    ) === "^sha256:[0-9a-f]{64}$" &&
    [
      "imported_on_hand",
      "active_unfulfilled_commitments",
      "fulfilled_consumption_after_source_observed_at",
    ].every((column) =>
      new RegExp(`\\b${column}\\s*>=\\s*0\\b`, "i").test(
        exceptionCounts.shape,
      ),
    ) &&
    /active_unfulfilled_commitments::NUMERIC\s*\+\s*fulfilled_consumption_after_source_observed_at::NUMERIC\s*>\s*imported_on_hand::NUMERIC/i.test(
      exceptionOvercommitted.shape,
    ) &&
    v2068OnlyStatement(
      statementRecords,
      /^CREATE\s+INDEX\s+listing_stock_account_source_fact_idx\s+ON\s+public\.listing_stock_account\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*source_fact_id\s*\)\s+WHERE\s+source_fact_id\s+IS\s+NOT\s+NULL$/i,
    ).source !== "" &&
    v2068OnlyStatement(
      statementRecords,
      /^CREATE\s+INDEX\s+stock_overcommitment_exception_listing_detected_idx\s+ON\s+public\.stock_overcommitment_exception\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*,\s*detected_at\s+DESC\s*\)$/i,
    ).source !== "" &&
    !statementRecords.some((record) => {
      const statement = oneLine(record.shape);
      const targetsV2068Relation =
        /\b(?:public\.)?(?:listing_stock_account|stock_overcommitment_exception)\b/i.test(
          statement,
        );
      const isRLSAlter =
        /^ALTER\s+TABLE\s+public\.(?:listing_stock_account|stock_overcommitment_exception)\s+(?:ENABLE|DISABLE|FORCE|NO\s+FORCE)\s+ROW\s+LEVEL\s+SECURITY$/i.test(
          statement,
        );
      const isPolicyMutation = /^(?:ALTER|DROP)\s+POLICY\b/i.test(
        statement,
      );
      const isDestructiveTargetMutation =
        targetsV2068Relation &&
        !isRLSAlter &&
        !isPolicyMutation &&
        /^(?:DROP\b|TRUNCATE\b|DELETE\b|UPDATE\b|INSERT\b|MERGE\b|ALTER\s+(?:TABLE|INDEX)\b)/i.test(
          statement,
        );
      return (
        isDestructiveTargetMutation ||
        /^DROP\s+INDEX\s+(?:CONCURRENTLY\s+)?(?:IF\s+EXISTS\s+)?(?:public\.)?(?:listing_stock_account_source_fact_idx|stock_overcommitment_exception_listing_detected_idx)(?:\s+(?:CASCADE|RESTRICT))?$/i.test(
          statement,
        ) ||
        /^ALTER\s+TABLE\s+(?:public\.)?(?:listing_stock_account|stock_overcommitment_exception)\s+DROP\s+CONSTRAINT\s+(?:IF\s+EXISTS\s+)?(?:listing_stock_account_source_complete_check|listing_stock_account_suppression_complete_check|stock_overcommitment_exception_provenance_hash_check)(?:\s+(?:CASCADE|RESTRICT))?$/i.test(
          statement,
        )
      );
    });

  const policyRecordsFor = (tableName) => {
    const pattern = new RegExp(
      `^CREATE\\s+POLICY\\s+([A-Za-z_][A-Za-z0-9_]*)\\s+ON\\s+public\\.${escapeRegExp(tableName)}\\b`,
      "i",
    );
    return statementRecords.flatMap((record) => {
      const match = pattern.exec(oneLine(record.shape));
      return match ? [{ name: match[1].toLowerCase(), record }] : [];
    });
  };
  const accountPolicies = policyRecordsFor("listing_stock_account");
  const exceptionPolicies = policyRecordsFor(
    "stock_overcommitment_exception",
  );
  const accountPolicy = accountPolicies[0]?.record ?? {
    source: "",
    shape: "",
  };
  const exceptionPolicy = exceptionPolicies[0]?.record ?? {
    source: "",
    shape: "",
  };
  const rlsStatements = statementRecords
    .map((record) => oneLine(record.shape).toLowerCase())
    .filter((statement) =>
      /^alter table public\.(?:listing_stock_account|stock_overcommitment_exception) (?:enable|force|disable|no force) row level security$/.test(
        statement,
      ),
    );
  const tenantRLSIsStrict =
    exactStringSet(rlsStatements, [
      "alter table public.listing_stock_account enable row level security",
      "alter table public.listing_stock_account force row level security",
      "alter table public.stock_overcommitment_exception enable row level security",
      "alter table public.stock_overcommitment_exception force row level security",
    ]) &&
    exactStringSet(
      accountPolicies.map((policy) => policy.name),
      ["listing_stock_account_tenant_isolation"],
    ) &&
    exactStringSet(
      exceptionPolicies.map((policy) => policy.name),
      ["stock_overcommitment_exception_tenant_isolation"],
    ) &&
    /^CREATE\s+POLICY\s+listing_stock_account_tenant_isolation\s+ON\s+public\.listing_stock_account\s+FOR\s+ALL\s+USING\s*\(.+\)\s+WITH\s+CHECK\s*\(.+\)$/i.test(
      oneLine(accountPolicy.shape),
    ) &&
    /^CREATE\s+POLICY\s+stock_overcommitment_exception_tenant_isolation\s+ON\s+public\.stock_overcommitment_exception\s+FOR\s+ALL\s+USING\s*\(.+\)\s+WITH\s+CHECK\s*\(.+\)$/i.test(
      oneLine(exceptionPolicy.shape),
    ) &&
    tenantPolicyEnforcesCurrentTenant(accountPolicy.source) &&
    tenantPolicyEnforcesCurrentTenant(exceptionPolicy.source) &&
    !statementRecords.some((record) =>
      /^(?:ALTER\s+POLICY|DROP\s+POLICY(?:\s+IF\s+EXISTS)?)\s+(?:listing_stock_account_tenant_isolation|stock_overcommitment_exception_tenant_isolation)\b/i.test(
        oneLine(record.shape),
      ),
    );

  const topLevelTableACLStatements = statementRecords
    .map((record) => oneLine(record.shape))
    .filter(
      (statement) =>
        /^(?:GRANT|REVOKE)\b/i.test(statement) &&
        /\bON\s+TABLE\b/i.test(statement),
    )
    .map((statement) => statement.toLowerCase());
  const topLevelACLStatements = statementRecords
    .map((record) => oneLine(record.shape).toLowerCase())
    .filter((statement) =>
      /^(?:grant|revoke|alter\s+default\s+privileges)\b/i.test(
        statement,
      ),
    );
  const runtimeACLIsExact =
    exactStringSet(topLevelACLStatements, [
      "revoke all on table public.listing_stock_account from public, zapna_core_runtime, zapna_core_migrator",
      "revoke all on table public.stock_overcommitment_exception from public, zapna_core_runtime, zapna_core_migrator",
      "grant select, insert, update on table public.listing_stock_account to zapna_core_runtime",
      "grant select, insert on table public.stock_overcommitment_exception to zapna_core_runtime",
      "grant select on table public.stock_snapshot to zapna_core_migrator",
      "grant select, insert on table public.listing_stock_account to zapna_core_migrator",
      "revoke select on table public.stock_snapshot from zapna_core_migrator",
      "revoke select, insert on table public.listing_stock_account from zapna_core_migrator",
      "revoke all on function public.v2_068_reject_overcommitment_exception_mutation() from public, zapna_core_runtime, zapna_core_migrator",
      "revoke all on function public.v2_068_cover_stock_snapshot_insert() from public, zapna_core_runtime, zapna_core_migrator",
    ]) &&
    topLevelTableACLStatements
      .filter((statement) => statement.startsWith("grant "))
      .every(
        (statement) =>
          !/\b(?:all|truncate|references|delete)\b/i.test(statement),
      ) &&
    v2068OnlyStatement(
      statementRecords,
      /^REVOKE\s+ALL\s+ON\s+TABLE\s+public\.listing_stock_account\s+FROM\s+PUBLIC\s*,\s*zapna_core_runtime\s*,\s*zapna_core_migrator$/i,
    ).source !== "" &&
    v2068OnlyStatement(
      statementRecords,
      /^REVOKE\s+ALL\s+ON\s+TABLE\s+public\.stock_overcommitment_exception\s+FROM\s+PUBLIC\s*,\s*zapna_core_runtime\s*,\s*zapna_core_migrator$/i,
    ).source !== "";

  const immutableFunction = v2068OnlyStatement(
    statementRecords,
    /^CREATE\s+FUNCTION\s+public\.v2_068_reject_overcommitment_exception_mutation\s*\(\s*\)\s+RETURNS\b/i,
  );
  const immutableBody = v2068DollarBody(
    immutableFunction.source,
    /\bAS\s*/i,
    "$$",
  );
  const immutableBodyStatements = topLevelSQLStatements(
    stripSQLComments(immutableBody),
  );
  const immutableBodyRecords = v2068StatementRecords(
    immutableBodyStatements,
  );
  const immutableRaise = immutableBodyRecords[0] ?? {
    source: "",
    shape: "",
  };
  const normalizedTopLevelStatements = statementRecords.map((record) =>
    oneLine(record.shape),
  );
  const immutableTrigger = v2068OnlyStatement(
    statementRecords,
    /^CREATE\s+TRIGGER\s+stock_overcommitment_exception_immutable\s+BEFORE\s+UPDATE\s+OR\s+DELETE\s+ON\s+public\.stock_overcommitment_exception\s+FOR\s+EACH\s+ROW\s+EXECUTE\s+FUNCTION\s+public\.v2_068_reject_overcommitment_exception_mutation\s*\(\s*\)$/i,
  );
  const coverageTrigger = v2068OnlyStatement(
    statementRecords,
    /^CREATE\s+TRIGGER\s+stock_snapshot_v2_068_account_coverage\s+AFTER\s+INSERT\s+ON\s+public\.stock_snapshot\s+FOR\s+EACH\s+ROW\s+EXECUTE\s+FUNCTION\s+public\.v2_068_cover_stock_snapshot_insert\s*\(\s*\)$/i,
  );
  const functionACLStatementsFor = (functionName) =>
    statementRecords
      .map((record) => oneLine(record.shape).toLowerCase())
      .filter(
        (statement) =>
          /^(?:grant|revoke)\b/i.test(statement) &&
          new RegExp(
            `\\bON\\s+FUNCTION\\s+public\\.${escapeRegExp(functionName)}\\s*\\(\\s*\\)(?:\\s|$)`,
            "i",
          ).test(statement),
      );
  const immutableFunctionACLIsExact = exactStringSet(
    functionACLStatementsFor(
      "v2_068_reject_overcommitment_exception_mutation",
    ),
    [
      "revoke all on function public.v2_068_reject_overcommitment_exception_mutation() from public, zapna_core_runtime, zapna_core_migrator",
    ],
  );
  const coverageFunctionACLIsExact = exactStringSet(
    functionACLStatementsFor("v2_068_cover_stock_snapshot_insert"),
    [
      "revoke all on function public.v2_068_cover_stock_snapshot_insert() from public, zapna_core_runtime, zapna_core_migrator",
    ],
  );
  const finalTriggersRemainEnabled =
    immutableTrigger.source !== "" &&
    coverageTrigger.source !== "" &&
    !normalizedTopLevelStatements.some(
      (statement) =>
        /^DROP\s+TRIGGER\b/i.test(statement) ||
        /^ALTER\s+TABLE\s+(?:public\.)?(?:listing_stock_account|stock_overcommitment_exception|stock_snapshot)\s+DISABLE\s+TRIGGER\b/i.test(
          statement,
        ),
    );
  const immutableExceptionIsStrict =
    /^CREATE\s+FUNCTION\s+public\.v2_068_reject_overcommitment_exception_mutation\s*\(\s*\)\s+RETURNS\s+trigger\s+LANGUAGE\s+plpgsql\s+SECURITY\s+INVOKER\s+SET\s+search_path\s*=\s*pg_catalog\s*,\s*public\s+AS$/i.test(
      oneLine(immutableFunction.shape),
    ) &&
    immutableBodyStatements.length === 2 &&
    /^BEGIN\s+RAISE\s+EXCEPTION\s+USING\s+ERRCODE\s*=\s*,\s*CONSTRAINT\s*=$/i.test(
      oneLine(immutableRaise.shape),
    ) &&
    v2068StringLiteralAfter(
      immutableRaise,
      /\bRAISE\s+EXCEPTION/i,
    ) === "stock_overcommitment_exception is immutable" &&
    v2068StringLiteralAfter(immutableRaise, /\bERRCODE\s*=/i) ===
      "23514" &&
    v2068StringLiteralAfter(immutableRaise, /\bCONSTRAINT\s*=/i) ===
      "stock_overcommitment_exception_immutable" &&
    /^END$/i.test(oneLine(immutableBodyRecords[1]?.shape ?? "")) &&
    !/\bRETURN\b/i.test(sqlCodeShape(immutableBody)) &&
    immutableFunctionACLIsExact &&
    finalTriggersRemainEnabled;

  const coverageFunction = v2068OnlyStatement(
    statementRecords,
    /^CREATE\s+FUNCTION\s+public\.v2_068_cover_stock_snapshot_insert\s*\(\s*\)\s+RETURNS\b/i,
  );
  const coverageBody = v2068DollarBody(
    coverageFunction.source,
    /\bAS\s*/i,
    "$$",
  );
  const coverageBodyStatements = topLevelSQLStatements(
    stripSQLComments(coverageBody),
  );
  const coverageBodyRecords = v2068StatementRecords(
    coverageBodyStatements,
  );
  const boundedPreflight = v2068OnlyRawStatement(
    statementRecords,
    /^DO\s+\$v2_068_bounded_preflight\$/i,
  );
  const boundedPreflightBody = v2068DollarBody(
    boundedPreflight.source,
    /^DO\s*/i,
    "$v2_068_bounded_preflight$",
  );
  const boundedPreflightShape = oneLine(
    sqlCodeShape(boundedPreflightBody).replace(/\bpublic\./gi, ""),
  );
  const boundedPreflightIsStrict =
    createHash("sha256")
      .update(boundedPreflightBody, "utf8")
      .digest("hex") === v2068BoundedPreflightBodySHA256 &&
    /\bIF\s+session_user\s*<>\s+OR\s+current_user\s*<>\s+OR\s+current_setting\s*\(\s*\)\s*<>\s+OR\s+current_setting\s*\(\s*\)\s*<>\s+OR\s+current_setting\s*\(\s*\)\s*<>/i.test(
      boundedPreflightShape,
    ) &&
    /\bLOCK\s+TABLE\s+stock_snapshot\s+IN\s+SHARE\s+ROW\s+EXCLUSIVE\s+MODE\b/i.test(
      boundedPreflightShape,
    ) &&
    /\bIF\s+current_setting\s*\(\s*\)\s*<>\s+THEN\s+RAISE\s+EXCEPTION\s+USING\s+ERRCODE\s*=\s*;\s*END\s+IF\b/i.test(
      boundedPreflightShape,
    );
  const boundedScan = v2068OnlyRawStatement(
    statementRecords,
    /^DO\s+\$v2_068_bounded_scan\$/i,
  );
  const boundedScanBody = v2068DollarBody(
    boundedScan.source,
    /^DO\s*/i,
    "$v2_068_bounded_scan$",
  );
  const bootstrapShape = oneLine(
    sqlCodeShape(boundedScanBody).replace(/\bpublic\./gi, ""),
  );
  const bootstrapInsert =
    /INSERT\s+INTO\s+listing_stock_account\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*,\s*imported_on_hand\s*,\s*active_unfulfilled_commitments\s*,\s*fulfilled_consumption_after_source_observed_at\s*,\s*available_to_sell\s*,\s*version\s*\)\s+SELECT\s+snapshot\.tenant_id\s*,\s*snapshot\.store_id\s*,\s*snapshot\.outlet_id\s*,\s*snapshot\.listing_id\s*,\s*0\s*,\s*0\s*,\s*0\s*,\s*0\s*,\s*1\s+FROM\s+stock_snapshot\s+AS\s+snapshot\s+ORDER\s+BY\s+snapshot\.tenant_id\s*,\s*snapshot\.store_id\s*,\s*snapshot\.outlet_id\s*,\s*snapshot\.listing_id\s+RETURNING\s+1/i.exec(
      bootstrapShape,
    )?.[0] ?? "";
  const bootstrapParityIsStrict =
    createHash("sha256")
      .update(boundedScanBody, "utf8")
      .digest("hex") === v2068BoundedScanBodySHA256 &&
    /\bIF\s+inserted_count\s*<>\s*source_count\s+OR\s+final_count\s*<>\s*source_count\s+OR\s+missing_count\s*<>\s*0\s+OR\s+unexpected_count\s*<>\s*0\s+THEN\s+RAISE\s+EXCEPTION\s+USING\s+ERRCODE\s*=\s*;\s*END\s+IF\b/i.test(
      bootstrapShape,
    ) &&
    !/\b(?:UPDATE|DELETE|MERGE|TRUNCATE)\b/i.test(bootstrapShape);
  const coverageInsertShape = oneLine(
    (coverageBodyRecords[0]?.shape ?? "").replace(/\bpublic\./gi, ""),
  );
  const zeroUnknownCoverageIsStrict =
    bootstrapInsert !== "" &&
    boundedPreflightIsStrict &&
    bootstrapParityIsStrict &&
    !/\bquantity_available\b/i.test(bootstrapShape) &&
    /^CREATE\s+FUNCTION\s+public\.v2_068_cover_stock_snapshot_insert\s*\(\s*\)\s+RETURNS\s+trigger\s+LANGUAGE\s+plpgsql\s+SECURITY\s+INVOKER\s+SET\s+search_path\s*=\s*pg_catalog\s*,\s*public\s+AS$/i.test(
      oneLine(coverageFunction.shape),
    ) &&
    coverageBodyStatements.length === 3 &&
    /^BEGIN\s+INSERT\s+INTO\s+listing_stock_account\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*,\s*imported_on_hand\s*,\s*active_unfulfilled_commitments\s*,\s*fulfilled_consumption_after_source_observed_at\s*,\s*available_to_sell\s*,\s*version\s*\)\s+VALUES\s*\(\s*NEW\.tenant_id\s*,\s*NEW\.store_id\s*,\s*NEW\.outlet_id\s*,\s*NEW\.listing_id\s*,\s*0\s*,\s*0\s*,\s*0\s*,\s*0\s*,\s*1\s*\)\s+ON\s+CONFLICT\s*\(\s*tenant_id\s*,\s*store_id\s*,\s*outlet_id\s*,\s*listing_id\s*\)\s+DO\s+NOTHING$/i.test(
      coverageInsertShape,
    ) &&
    /^RETURN\s+NEW$/i.test(
      oneLine(coverageBodyRecords[1]?.shape ?? ""),
    ) &&
    /^END$/i.test(oneLine(coverageBodyRecords[2]?.shape ?? "")) &&
    !/\b(?:quantity_available|source_observed_at|source_provenance_kind|source_provenance_hash|source_fact_id|source_version)\b/i.test(
      sqlCodeShape(coverageBody),
    ) &&
    coverageFunctionACLIsExact &&
    finalTriggersRemainEnabled;

  return [
    check(
      candidateIsReviewed && stockAccountSchemaIsStrict,
      "DRIFT-DB-V2-068-STOCK-ACCOUNT-SCHEMA",
      "The reviewed V2-068 candidate bytes preserve scoped stock-account keys, exact whole-pack arithmetic, closed provenance, and positive versions.",
      `${candidateReviewAction} Preserve the scoped stock-account and exception schema, exact availability arithmetic, zero-only unknown provenance, closed source/suppression facts, and overcommitment constraints.`,
      [v2068StockAccountMigrationPath],
    ),
    check(
      candidateIsReviewed && tenantRLSIsStrict,
      "DRIFT-DB-V2-068-TENANT-RLS",
      "The reviewed V2-068 candidate bytes use forced RLS with one exact transaction-local tenant policy per stock table.",
      `${candidateReviewAction} Enable and force RLS on both tables and preserve their exact app.tenant_id USING/WITH CHECK policies.`,
      [v2068StockAccountMigrationPath],
    ),
    check(
      candidateIsReviewed && runtimeACLIsExact,
      "DRIFT-DB-V2-068-RUNTIME-ACL",
      "The reviewed V2-068 candidate bytes permit runtime account mutation while keeping exception evidence append-only.",
      `${candidateReviewAction} Revoke inherited table access, grant runtime SELECT/INSERT/UPDATE on accounts, and grant only SELECT/INSERT on immutable exceptions.`,
      [v2068StockAccountMigrationPath],
    ),
    check(
      candidateIsReviewed && immutableExceptionIsStrict,
      "DRIFT-DB-V2-068-IMMUTABLE-EXCEPTION",
      "The reviewed V2-068 candidate bytes reject every overcommitment-exception update and delete through a final security-invoker trigger.",
      `${candidateReviewAction} Preserve the security-invoker immutable-exception function and final BEFORE UPDATE OR DELETE trigger.`,
      [v2068StockAccountMigrationPath],
    ),
    check(
      candidateIsReviewed && zeroUnknownCoverageIsStrict,
      "DRIFT-DB-V2-068-ZERO-UNKNOWN-COVERAGE",
      "The reviewed V2-068 candidate bytes bootstrap and continuously create only zero/unknown/version-one stock accounts.",
      `${candidateReviewAction} Preserve the deterministic bootstrap and final same-transaction security-invoker AFTER INSERT coverage trigger.`,
      [v2068StockAccountMigrationPath],
    ),
  ];
}

export function collectV2068StockAccountChecksForTest(
  sql,
  expectedSHA256,
) {
  if (
    typeof sql !== "string" ||
    typeof expectedSHA256 !== "string" ||
    !/^[0-9a-f]{64}$/.test(expectedSHA256)
  ) {
    throw new TypeError(
      "V2-068 semantic test checks require SQL and one lowercase SHA-256.",
    );
  }
  return v2068StockAccountChecks(sql, expectedSHA256);
}

export function sqlCodeShapeForTest(sql) {
  if (typeof sql !== "string") {
    throw new TypeError("SQL code-shape tests require a string.");
  }
  return sqlCodeShape(sql, false, true);
}

function check(condition, code, passMessage, failAction, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failAction,
    owner: "Data",
    action: condition ? "No action required." : failAction,
    paths,
  };
}

export function selectDatabaseMigrationChecks(checks, requestedSpec) {
  if (requestedSpec === undefined) {
    return checks;
  }
  const spec = requestedSpec.toUpperCase();
  if (!/^V2-\d{3}$/.test(spec)) {
    throw new TypeError(`invalid database migration spec ${requestedSpec}`);
  }
  const marker = `-${spec}-`;
  const selected = checks.filter((entry) => entry.code.includes(marker));
  if (selected.length === 0) {
    throw new TypeError(`database migration spec ${spec} has no checks`);
  }
  return selected;
}

export function requestedDatabaseMigrationSpec(args) {
  const indexes = [];
  for (let index = 0; index < args.length; index += 1) {
    if (args[index] === "--spec") {
      indexes.push(index);
    }
  }
  if (indexes.length === 0) {
    return undefined;
  }
  if (indexes.length !== 1) {
    throw new TypeError("--spec must be provided at most once");
  }
  const value = args[indexes[0] + 1];
  if (typeof value !== "string" || value.trim() === "" || value.startsWith("-")) {
    throw new TypeError("--spec requires one exact profile value");
  }
  return value;
}

async function main() {
  const checks = selectDatabaseMigrationChecks(
    await collectDatabaseMigrationChecks(process.cwd()),
    requestedDatabaseMigrationSpec(process.argv.slice(2)),
  );
  const output = formatGateOutput("db:migration:check", checks, {
    owner: "Data",
  });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGateOutput(
      "db:migration:check",
      [
        {
          code: "DRIFT-DB-GATE-ERROR",
          status: "fail",
          message: error.message,
          owner: "Data",
          action: "Fix database migration gate execution.",
          paths: ["scripts/repo/db-gate.ts"],
        },
      ],
      { owner: "Data" },
    );
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
