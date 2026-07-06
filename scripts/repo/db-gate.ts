import { readFile, readdir } from "node:fs/promises";
import { createHash, createHmac, pbkdf2Sync, randomBytes } from "node:crypto";
import net from "node:net";
import { join } from "node:path";
import process from "node:process";
import tls from "node:tls";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "../../tools/gate-runner/src/lib.mjs";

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
const v2004RateLimitPolicies = [
  v2004RateLimitPolicy(
    "openapi.contract.read.v1",
    1,
    "/v1/openapi.json",
    "GET",
    "actor:route",
    60,
    60,
    10,
    "internal_contract",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "public.read.default.v1",
    1,
    "/v1/public/*",
    "GET",
    "ip:route",
    60,
    60,
    20,
    "public_read",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "customer.read.default.v1",
    1,
    "/v1/customer/*",
    "GET",
    "actor:tenant:route",
    600,
    60,
    100,
    "customer_read",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "customer.mutation.default.v1",
    1,
    "/v1/customer/*",
    "POST",
    "actor:tenant:route",
    60,
    60,
    20,
    "customer_mutation",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "operator.read.default.v1",
    1,
    "/v1/operator/*",
    "GET",
    "actor:tenant:route",
    1200,
    60,
    200,
    "operator_read",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "operator.mutation.default.v1",
    1,
    "/v1/operator/*",
    "POST",
    "actor:tenant:route",
    120,
    60,
    30,
    "operator_mutation",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "admin.read.default.v1",
    1,
    "/v1/admin/*",
    "GET",
    "actor:route",
    300,
    60,
    50,
    "admin_read",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "admin.high_risk.default.v1",
    1,
    "/v1/admin/*",
    "POST",
    "actor:route:target_tenant",
    20,
    60,
    5,
    "admin_high_risk",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "provider.webhook.default.v1",
    1,
    "/v1/webhooks/{provider}/*",
    "POST",
    "provider_account:route",
    1000,
    60,
    200,
    "provider_webhook",
    "SRE",
  ),
  v2004RateLimitPolicy(
    "system.worker.default.v1",
    1,
    "/v1/system/*",
    "POST",
    "worker:tenant:job",
    600,
    60,
    100,
    "system_worker",
    "SRE",
  ),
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
  "services/core/internal/idempotency/postgres_store.go",
  "services/core/internal/jobs/audit_write_health.go",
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
  "/v1/customer",
  "/v1/operator",
  "/v1/owner",
  "/v1/admin",
  "/v1/auth",
  "/v1/mobile/customer",
  "/v1/mobile/picker",
  "/v1/mobile/rider",
  "/v1/web/{surface}",
  "/v1/webhooks/{provider}",
  "/v1/_meta",
  "/v1/openapi.json",
];
const v2050RuntimeRouteSeeds = [
  ["/v1/_meta/version-policy", "GET"],
  ["/v1/_meta/routes", "GET"],
  ["/v1/_meta/api-namespaces", "GET"],
  ["/v1/_meta/support/blocked-client", "GET"],
];
const forbiddenActiveNamespaceAliases = ["/v1/op", "/v1/platform", "/operator"];

export async function collectDatabaseMigrationChecks(root = process.cwd()) {
  const sql = await readMigrations(root);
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
  const checks = [];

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
        tableRLSEnabledFinal(sql, table),
        "DRIFT-DB-RLS-ENABLE",
        `${table} enables RLS.`,
        `${table} must enable row level security.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
    checks.push(
      check(
        tableRLSForcedFinal(sql, table),
        "DRIFT-DB-RLS-FORCE",
        `${table} forces RLS.`,
        `${table} must force row level security.`,
        [`${migrationDir}/202606280001_v2_004_base_tables.sql`],
      ),
    );
    checks.push(
      check(
        tenantTablePolicySetIsStrict(sql, table, `${table}_tenant_isolation`),
        "DRIFT-DB-RLS-TENANT-POLICY",
        `${table} has a strict tenant isolation policy using app.tenant_id for USING and WITH CHECK, with only purpose-bound extra policies.`,
        `${table} must define a tenant isolation policy that compares tenant_id to transaction-local app.tenant_id in both USING and WITH CHECK, and extra permissive policies must be purpose-bound platform policies.`,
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

  const missingNamespaceSeeds = v2050NamespaceSeeds.filter(
    (prefix) => !quotedLiteralRegex(prefix).test(sql),
  );
  checks.push(
    check(
      missingNamespaceSeeds.length === 0,
      "DRIFT-DB-V2-050-NAMESPACE-SEEDS",
      "All canonical V2-050 namespace seed rows are present.",
      `Seed missing V2-050 namespaces: ${missingNamespaceSeeds.join(", ")}.`,
      [`${migrationDir}/202606280050_v2_050_api_versioning.sql`],
    ),
  );

  const namespaceInsertBlocks =
    sql.match(/INSERT\s+INTO\s+api_namespace_registry[\s\S]*?;/gi) ?? [];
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
        /CREATE\s+INDEX[\s\S]*auth_device_binding[\s\S]*actor_id[\s\S]*status[\s\S]*last_seen_at\s+DESC/i.test(
          sql,
        ),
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
  const expectedStepUpKeys = v2026StepUpActions.map(
    (action) => action.actionKey,
  );
  const missingStepUpRows = expectedStepUpKeys.filter(
    (key) => !seededStepUpKeys.includes(key),
  );
  const extraStepUpRows = seededStepUpKeys.filter(
    (key) => !expectedStepUpKeys.includes(key),
  );
  const blockedStepUpRows = v2026BlockedStepUpActionKeys.filter((key) =>
    seededStepUpKeys.includes(key),
  );
  const exactStepUpRows = v2026StepUpActions.every((action) =>
    stepUpActionTupleRegex(action).test(stepUpSeedSQL),
  );
  checks.push(
    check(
      stepUpSeedSQL !== "" &&
        missingStepUpRows.length === 0 &&
        extraStepUpRows.length === 0 &&
        blockedStepUpRows.length === 0 &&
        exactStepUpRows &&
        !/\bphonepe\b/i.test(stepUpSeedSQL),
      "DRIFT-DB-V2-026-STEP-UP-ACTION-SEED",
      "V2-026 initial step-up registry seed rows match the canonical action registry exactly and remain disabled shadow version 1.",
      `Fix V2-026 auth_step_up_action seeds: missing=${missingStepUpRows.join(",") || "none"} extra=${extraStepUpRows.join(",") || "none"} blocked=${blockedStepUpRows.join(",") || "none"}. Rows must have exact route patterns, TTLs, shadow mode, enabled=false, registry_version=1, and no legacy PhonePe naming.`,
      [v2026AuthMigrationPath],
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
  const sources = [];
  const tenantSQLVariables = new Set();
  const findings = [];
  for (const file of files) {
    if (file.endsWith("_test.go")) {
      continue;
    }
    const source = await readTextIfExists(root, file);
    sources.push({ file, source });
    for (const variable of tenantTableSQLVariables(source)) {
      tenantSQLVariables.add(variable);
    }
  }
  for (const { file, source } of sources) {
    findings.push(...tenantTableDirectQueryFindingsForSource(file, source, tenantSQLVariables));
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

function tenantTableAccessPattern() {
  const tablePattern = tenantTables.map(escapeRegExp).join("|");
  const tableAccessPattern = String.raw`(?:FROM|JOIN|UPDATE|INTO|DELETE\s+FROM)\s+(?:${tablePattern})\b`;
  return new RegExp(String.raw`\b${tableAccessPattern}`, "i");
}

function tenantTableSQLVariables(source) {
  const variables = new Set();
  const assignmentPattern =
    /\b(?:const|var)?\s*([A-Za-z_][A-Za-z0-9_]*)\s*(?::=|=)\s*((?:`[\s\S]*?`|"[^"\n]*")(?:\s*\+\s*(?:`[\s\S]*?`|"[^"\n]*"))*)/g;
  let match;
  while ((match = assignmentPattern.exec(source)) !== null) {
    if (tenantTableAccessPattern().test(match[2] ?? "")) {
      variables.add(match[1]);
    }
  }
  return variables;
}

function tenantTableSQLCalls(source, tenantSQLVariables) {
  const calls = [];
  const callPattern =
    /\b([A-Za-z_][A-Za-z0-9_]*(?:\s*\.\s*[A-Za-z_][A-Za-z0-9_]*)*)\s*\.\s*(Exec|Query|QueryRow)\s*\(/g;
  let match;
  while ((match = callPattern.exec(source)) !== null) {
    const openIndex = callPattern.lastIndex - 1;
    const endIndex = matchingParenIndex(source, openIndex);
    if (endIndex === -1) {
      continue;
    }
    const callSQL = source.slice(match.index, endIndex + 1);
    callPattern.lastIndex = endIndex + 1;
    if (!tenantTableSQLCallUsesTenantTable(callSQL, tenantSQLVariables)) {
      continue;
    }
    calls.push({
      receiver: (match[1] ?? "").replace(/\s+/g, ""),
      method: match[2] ?? "",
    });
  }
  return calls;
}

function tenantTableSQLCallUsesTenantTable(callSQL, tenantSQLVariables) {
  if (tenantTableAccessPattern().test(callSQL)) {
    return true;
  }
  for (const variable of tenantSQLVariables) {
    if (new RegExp(String.raw`\b${escapeRegExp(variable)}\b`).test(callSQL)) {
      return true;
    }
  }
  return false;
}

function tenantTableDirectQueryFindingsForSource(relativePath, source, tenantSQLVariables) {
  tenantSQLVariables ??= tenantTableSQLVariables(source);
  if (
    !tenantTableAccessPattern().test(source) &&
    tenantSQLVariables.size === 0
  ) {
    return [];
  }
  const normalizedPath = relativePath.replace(/\\/g, "/");
  if (normalizedPath === "services/core/internal/db/queries.go") {
    return [];
  }
  if (
    !approvedTenantTableDirectQueryFiles.has(normalizedPath) &&
    tenantTableAccessPattern().test(source)
  ) {
    return [{ path: `${normalizedPath}#tenant-table-sql-literal` }];
  }
  const functions = goFunctionBlocks(source);
  const scannedBlocks = functions.length > 0
    ? functions
    : [{ name: "<file>", signature: "", body: source }];
  const findings = [];
  for (const block of scannedBlocks) {
    for (const call of tenantTableSQLCalls(block.body, tenantSQLVariables)) {
      if (
        approvedTenantTableDirectQueryFiles.has(normalizedPath) &&
        tenantTableDirectQueryCallIsApproved(block, call)
      ) {
        continue;
      }
      findings.push({ path: `${normalizedPath}#${block.name}.${call.method}` });
    }
  }
  return findings;
}

function tenantTableDirectQueryCallIsApproved(block, call) {
  return scopedTxReceiverNames(block).has(call.receiver);
}

function scopedTxReceiverNames(block) {
  const source = `${block.signature}\n${block.body}`;
  const names = new Set();
  const pattern =
    /\b([A-Za-z_][A-Za-z0-9_]*)\s+(?:db\.Tx|coredb\.Tx|Tx|pgx\.Tx)\b/g;
  let match;
  while ((match = pattern.exec(source)) !== null) {
    names.add(match[1]);
  }
  return names;
}

function goFunctionBlocks(source) {
  const blocks = [];
  const pattern = /func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)/g;
  let match;
  while ((match = pattern.exec(source)) !== null) {
    const openIndex = findGoFunctionBodyOpen(source, pattern.lastIndex);
    const endIndex = matchingBraceIndex(source, openIndex);
    if (endIndex === -1) {
      continue;
    }
    blocks.push({
      name: match[1],
      signature: source.slice(match.index, openIndex),
      body: source.slice(openIndex + 1, endIndex),
    });
    pattern.lastIndex = endIndex + 1;
  }
  return blocks;
}

function findGoFunctionBodyOpen(source, startIndex) {
  let parenDepth = 0;
  let quote = "";
  let escaped = false;
  for (let index = startIndex; index < source.length; index++) {
    const char = source[index];
    const next = source[index + 1];
    if (quote) {
      if (quote !== "`" && escaped) {
        escaped = false;
        continue;
      }
      if (quote !== "`" && char === "\\") {
        escaped = true;
        continue;
      }
      if (char === quote) {
        quote = "";
      }
      continue;
    }
    if (char === '"' || char === "'" || char === "`") {
      quote = char;
      continue;
    }
    if (char === "/" && next === "/") {
      index = source.indexOf("\n", index);
      if (index === -1) {
        return -1;
      }
      continue;
    }
    if (char === "/" && next === "*") {
      const endComment = source.indexOf("*/", index + 2);
      if (endComment === -1) {
        return -1;
      }
      index = endComment + 1;
      continue;
    }
    if (char === "(") {
      parenDepth++;
      continue;
    }
    if (char === ")") {
      parenDepth = Math.max(0, parenDepth - 1);
      continue;
    }
    if (char === "{" && parenDepth === 0) {
      return index;
    }
  }
  return -1;
}

function matchingBraceIndex(source, openIndex) {
  if (openIndex < 0) {
    return -1;
  }
  let depth = 0;
  let quote = "";
  let escaped = false;
  for (let index = openIndex; index < source.length; index++) {
    const char = source[index];
    const next = source[index + 1];
    if (quote) {
      if (quote !== "`" && escaped) {
        escaped = false;
        continue;
      }
      if (quote !== "`" && char === "\\") {
        escaped = true;
        continue;
      }
      if (char === quote) {
        quote = "";
      }
      continue;
    }
    if (char === '"' || char === "'" || char === "`") {
      quote = char;
      continue;
    }
    if (char === "/" && next === "/") {
      index = source.indexOf("\n", index);
      if (index === -1) {
        return -1;
      }
      continue;
    }
    if (char === "/" && next === "*") {
      const endComment = source.indexOf("*/", index + 2);
      if (endComment === -1) {
        return -1;
      }
      index = endComment + 1;
      continue;
    }
    if (char === "{") {
      depth++;
      continue;
    }
    if (char !== "}") {
      continue;
    }
    depth--;
    if (depth === 0) {
      return index;
    }
  }
  return -1;
}

function matchingParenIndex(source, openIndex) {
  if (openIndex < 0) {
    return -1;
  }
  let depth = 0;
  let quote = "";
  let escaped = false;
  for (let index = openIndex; index < source.length; index++) {
    const char = source[index];
    const next = source[index + 1];
    if (quote) {
      if (quote !== "`" && escaped) {
        escaped = false;
        continue;
      }
      if (quote !== "`" && char === "\\") {
        escaped = true;
        continue;
      }
      if (char === quote) {
        quote = "";
      }
      continue;
    }
    if (char === '"' || char === "'" || char === "`") {
      quote = char;
      continue;
    }
    if (char === "/" && next === "/") {
      index = source.indexOf("\n", index);
      if (index === -1) {
        return -1;
      }
      continue;
    }
    if (char === "/" && next === "*") {
      const endComment = source.indexOf("*/", index + 2);
      if (endComment === -1) {
        return -1;
      }
      index = endComment + 1;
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
      return index;
    }
  }
  return -1;
}

const webhookReceiptPolicyNames = [
  "api_webhook_receipt_tenant_resolved_access",
  "api_webhook_receipt_platform_select",
  "api_webhook_receipt_platform_insert",
  "api_webhook_receipt_platform_update",
];

function webhookReceiptControlledAccessIsStrict(sql) {
  const tableSQL = tableDefinition(sql, "api_webhook_receipt");
  const policies = policyDefinitionsForTable(sql, "api_webhook_receipt");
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
    tableRLSEnabledFinal(sql, "api_webhook_receipt") &&
    tableRLSForcedFinal(sql, "api_webhook_receipt") &&
    policyNameSetIsAllowedAndComplete(policies, webhookReceiptPolicyNames) &&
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
    ], [
      "service:webhook-receipt-store",
      "service:storefront-api-base-jobs",
    ]) &&
    /\bFOR\s+INSERT\b/i.test(platformInsertPolicy) &&
    webhookPlatformPolicyIsPurposeBound(platformInsertPolicy, [
      "webhook.receipt.insert",
    ], ["service:webhook-receipt-store"]) &&
    /\bFOR\s+UPDATE\b/i.test(platformUpdatePolicy) &&
    /\bUSING\b/i.test(platformUpdatePolicy) &&
    /\bWITH\s+CHECK\b/i.test(platformUpdatePolicy) &&
    webhookPlatformPolicyIsPurposeBound(platformUpdatePolicy, [
      "webhook.receipt.update_state",
      "webhook.receipt.resolve_tenant",
      "webhook.receipt.replay",
    ], ["service:webhook-receipt-store"]) &&
    webhookReceiptPlatformSelectIsScoped(platformSelectPolicy) &&
    webhookReceiptPlatformInsertIsScoped(platformInsertPolicy) &&
    webhookReceiptPlatformUpdateIsScoped(platformUpdatePolicy)
  );
}

function webhookPlatformPolicyIsPurposeBound(
  policySQL,
  requiredActions,
  allowedActors,
) {
  const uncommented = stripSQLComments(policySQL);
  const policyActions = settingLiteralValues(uncommented, "app.platform_action");
  const policyActors = settingLiteralValues(uncommented, "app.actor_id");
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
    uniqueStringSetMatches(policyActions, requiredActions) &&
    uniqueStringSetMatches(policyActors, allowedActors)
  );
}

function webhookReceiptPlatformSelectIsScoped(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  const using = parenthesizedClauseAfter(uncommented, /\bUSING\b/i);
  const parts = splitTopLevelExpression(using, "AND");
  return (
    parts.length === 2 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
    ) &&
    webhookReceiptPlatformSelectBranchesAreScoped(parts[1])
  );
}

function webhookReceiptPlatformInsertIsScoped(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  const withCheck = parenthesizedClauseAfter(uncommented, /\bWITH\s+CHECK\b/i);
  const parts = splitTopLevelExpression(withCheck, "AND");
  return (
    parts.length === 4 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
    ) &&
    settingEquals(parts[1], "app.actor_id", "service:webhook-receipt-store") &&
    settingEquals(parts[2], "app.platform_action", "webhook.receipt.insert") &&
    expressionMatchesOnly(parts[3], requestIDScopePattern())
  );
}

function webhookReceiptPlatformUpdateIsScoped(policySQL) {
  const uncommented = stripSQLComments(policySQL);
  const using = parenthesizedClauseAfter(uncommented, /\bUSING\b/i);
  const withCheck = parenthesizedClauseAfter(uncommented, /\bWITH\s+CHECK\b/i);
  return (
    webhookReceiptPlatformUpdateClauseIsScoped(using) &&
    webhookReceiptPlatformUpdateClauseIsScoped(withCheck)
  );
}

function webhookReceiptPlatformSelectBranchesAreScoped(expression) {
  const branches = splitTopLevelExpression(expression, "OR");
  return (
    branches.length === 3 &&
    webhookReceiptInsertLookupBranchIsScoped(branches[0]) &&
    webhookReceiptUpdateLookupBranchIsScoped(branches[1]) &&
    webhookReceiptDeadLetterBranchIsScoped(branches[2])
  );
}

function webhookReceiptInsertLookupBranchIsScoped(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 3 &&
    settingEquals(parts[0], "app.actor_id", "service:webhook-receipt-store") &&
    settingEquals(parts[1], "app.platform_action", "webhook.receipt.insert") &&
    webhookReceiptInsertLookupScopesAreStrict(parts[2])
  );
}

function webhookReceiptInsertLookupScopesAreStrict(expression) {
  const branches = splitTopLevelExpression(expression, "OR");
  return (
    branches.length === 4 &&
    expressionMatchesOnly(branches[0], requestIDScopePattern()) &&
    expressionMatchesOnly(branches[1], webhookReceiptIDScopePattern()) &&
    webhookReceiptProviderEventScopeIsStrict(branches[2]) &&
    webhookReceiptRawHashScopeIsStrict(branches[3])
  );
}

function webhookReceiptProviderEventScopeIsStrict(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 3 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`provider\s*=\s*current_setting\s*\(\s*['"]app\.webhook_provider['"]\s*,\s*true\s*\)`,
    ) &&
    expressionMatchesOnly(parts[1], String.raw`provider_event_id\s+IS\s+NOT\s+NULL`) &&
    expressionMatchesOnly(
      parts[2],
      String.raw`provider_event_id\s*=\s*NULLIF\s*\(\s*current_setting\s*\(\s*['"]app\.webhook_provider_event_id['"]\s*,\s*true\s*\)\s*,\s*''\s*\)`,
    )
  );
}

function webhookReceiptRawHashScopeIsStrict(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 3 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`provider\s*=\s*current_setting\s*\(\s*['"]app\.webhook_provider['"]\s*,\s*true\s*\)`,
    ) &&
    expressionMatchesOnly(
      parts[1],
      String.raw`raw_body_hash\s*=\s*current_setting\s*\(\s*['"]app\.webhook_raw_body_hash['"]\s*,\s*true\s*\)`,
    ) &&
    expressionMatchesOnly(parts[2], String.raw`raw_body_hash_dedupe_enabled`)
  );
}

function webhookReceiptUpdateLookupBranchIsScoped(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 3 &&
    settingEquals(parts[0], "app.actor_id", "service:webhook-receipt-store") &&
    settingIn(parts[1], "app.platform_action", [
      "webhook.receipt.update_state.lookup",
      "webhook.receipt.update_state",
      "webhook.receipt.resolve_tenant",
      "webhook.receipt.replay",
    ]) &&
    expressionMatchesOnly(parts[2], webhookReceiptIDScopePattern())
  );
}

function webhookReceiptDeadLetterBranchIsScoped(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 4 &&
    settingEquals(parts[0], "app.actor_id", "service:storefront-api-base-jobs") &&
    settingEquals(
      parts[1],
      "app.platform_action",
      "api.webhook_dead_letter_alert.select",
    ) &&
    expressionMatchesOnly(
      parts[2],
      String.raw`received_at\s*<\s*now\s*\(\s*\)\s*-\s*interval\s*['"]15 minutes['"]`,
    ) &&
    webhookReceiptDeadLetterStateScopeIsStrict(parts[3])
  );
}

function webhookReceiptDeadLetterStateScopeIsStrict(expression) {
  const branches = splitTopLevelExpression(expression, "OR");
  const unresolvedParts = splitTopLevelExpression(branches[0] ?? "", "AND");
  return (
    branches.length === 2 &&
    unresolvedParts.length === 3 &&
    expressionMatchesOnly(unresolvedParts[0], String.raw`state\s*=\s*['"]tenant_unresolved['"]`) &&
    expressionMatchesOnly(
      unresolvedParts[1],
      String.raw`error_code\s*=\s*['"]webhook\.tenant_unresolved['"]`,
    ) &&
    expressionMatchesOnly(unresolvedParts[2], String.raw`resolved_tenant_id\s+IS\s+NULL`) &&
    expressionMatchesOnly(branches[1], String.raw`state\s*=\s*['"]dead_lettered['"]`)
  );
}

function webhookReceiptPlatformUpdateClauseIsScoped(expression) {
  const parts = splitTopLevelExpression(expression, "AND");
  return (
    parts.length === 4 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
    ) &&
    settingEquals(parts[1], "app.actor_id", "service:webhook-receipt-store") &&
    settingIn(parts[2], "app.platform_action", [
      "webhook.receipt.update_state",
      "webhook.receipt.resolve_tenant",
      "webhook.receipt.replay",
    ]) &&
    expressionMatchesOnly(parts[3], webhookReceiptIDScopePattern())
  );
}

function requestIDScopePattern() {
  return String.raw`request_id\s*=\s*NULLIF\s*\(\s*current_setting\s*\(\s*['"]app\.request_id['"]\s*,\s*true\s*\)\s*,\s*''\s*\)\s*::\s*uuid`;
}

function webhookReceiptIDScopePattern() {
  return String.raw`id\s*=\s*NULLIF\s*\(\s*current_setting\s*\(\s*['"]app\.webhook_receipt_id['"]\s*,\s*true\s*\)\s*,\s*''\s*\)\s*::\s*uuid`;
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
  const clause =
    parenthesizedClauseAfter(uncommented, /\bUSING\b/i) ||
    parenthesizedClauseAfter(uncommented, /\bWITH\s+CHECK\b/i);
  const parts = splitTopLevelExpression(clause, "AND");
  return (
    parts.length === 10 &&
    expressionMatchesOnly(
      parts[0],
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
    ) &&
    expressionMatchesOnly(parts[1], String.raw`tenant_id\s*=\s*${platformTenantPattern()}`) &&
    settingEquals(parts[2], "app.platform_action", "webhook.provider_security.audit") &&
    settingEquals(parts[3], "app.actor_id", "service:webhook-security-auditor") &&
    expressionMatchesOnly(
      parts[4],
      String.raw`actor_id\s*=\s*['"]service:webhook-security-auditor['"]`,
    ) &&
    expressionMatchesOnly(
      parts[5],
      String.raw`capability\s*=\s*['"]provider\.webhook\.security\.audit['"]`,
    ) &&
    columnIn(parts[6], "action", [
      "webhook.signature_invalid",
      "webhook.tenant_authority_prohibited",
      "webhook.duplicate_conflict",
    ]) &&
    expressionMatchesOnly(parts[7], String.raw`decision\s*=\s*['"]deny['"]`) &&
    expressionMatchesOnly(parts[8], String.raw`target_type\s*=\s*['"]provider_webhook['"]`) &&
    expressionMatchesOnly(parts[9], String.raw`retention_class\s*=\s*['"]security['"]`)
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
    exactStringSet(v2004RateLimitPolicySeedKeys(sql), v2004RateLimitPolicyKeys) &&
    v2004RateLimitPolicies.every((policy) =>
      v2004RateLimitPolicySeedMatches(sql, policy),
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

function v2004RateLimitPolicy(
  policyKey,
  policyVersion,
  routePattern,
  method,
  bucketKeyTemplate,
  limit,
  windowSeconds,
  burst,
  scope,
  owner,
) {
  return {
    policyKey,
    policyVersion,
    routePattern,
    method,
    bucketKeyTemplate,
    limit,
    windowSeconds,
    burst,
    scope,
    owner,
  };
}

function v2004RateLimitPolicySeedMatches(sql, policy) {
  const tuplePattern = [
    sqlLiteralPattern(policy.policyKey),
    String.raw`${policy.policyVersion}`,
    sqlLiteralPattern(policy.routePattern),
    sqlLiteralPattern(policy.method),
    sqlLiteralPattern(policy.bucketKeyTemplate),
    String.raw`${policy.limit}`,
    String.raw`${policy.windowSeconds}`,
    String.raw`${policy.burst}`,
    sqlLiteralPattern(policy.scope),
    sqlLiteralPattern(policy.owner),
    String.raw`now\s*\(\s*\)`,
    String.raw`now\s*\(\s*\)`,
  ].join(String.raw`\s*,\s*`);
  return new RegExp(String.raw`\(\s*${tuplePattern}\s*\)`, "i").test(sql);
}

function v2004RateLimitPolicySeedKeys(sql) {
  const activeSQL = stripGooseDownSections(sql);
  const statements =
    activeSQL.match(
      /INSERT\s+INTO\s+api_rate_limit_policy\b[\s\S]*?ON\s+CONFLICT\s*\(\s*policy_key\s*\)\s+DO\s+UPDATE[\s\S]*?;/gi,
    ) ?? [];
  const keys = [];
  for (const statement of statements) {
    for (const match of statement.matchAll(/\(\s*'((?:''|[^'])*)'\s*,\s*\d+\s*,/g)) {
      keys.push(match[1].replace(/''/g, "'"));
    }
  }
  return keys;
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

function uniqueStringSetMatches(actual, expected) {
  const actualSet = new Set(actual);
  if (actualSet.size !== expected.length) {
    return false;
  }
  for (const value of actualSet) {
    if (!expected.includes(value)) {
      return false;
    }
  }
  return expected.every((value) => actualSet.has(value));
}

function policyNameSetIsAllowedAndComplete(policies, expectedNames) {
  if (policies.length === 0) {
    return false;
  }
  const names = policies.map((policy) => policy.name);
  const nameSet = new Set(names);
  return (
    names.every((name) => expectedNames.includes(name)) &&
    expectedNames.every((name) => nameSet.has(name))
  );
}

function stepUpActionInsertSQL(sql) {
  return (
    sql.match(/INSERT\s+INTO\s+auth_step_up_action[\s\S]*?;/gi) ?? []
  ).join("\n");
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
  return policyDefinitionsForTable(sql, tableName).find((policy) =>
    policy.name === policyName
  )?.sql ?? "";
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

function tenantTablePolicySetIsStrict(sql, table, tenantPolicyName) {
  const policies = policyDefinitionsForTable(sql, table);
  const tenantPolicies = policies.filter((policy) =>
    policy.name === tenantPolicyName
  );
  if (
    tenantPolicies.length === 0 ||
    !tenantPolicies.every((policy) => tenantPolicyEnforcesCurrentTenant(policy.sql))
  ) {
    return false;
  }
  return policies.every((policy) => {
    if (policy.name === tenantPolicyName) {
      return true;
    }
    if (/\bAS\s+RESTRICTIVE\b/i.test(policy.sql)) {
      return true;
    }
    return tenantExtraPolicyIsPurposeBound(table, policy);
  });
}

function tenantExtraPolicyIsPurposeBound(table, policy) {
  const rule = tenantExtraPolicyRule(table, policy.name);
  if (!rule) {
    return false;
  }
  const policySQL = policy.sql;
  const uncommented = stripSQLComments(policySQL);
  if (
    rule.command &&
    !new RegExp(String.raw`\bFOR\s+${rule.command}\b`, "i").test(uncommented)
  ) {
    return false;
  }
  if (
    !new RegExp(
      String.raw`${currentTenantSettingPattern()}\s*=\s*${platformTenantPattern()}`,
      "i",
    ).test(uncommented)
  ) {
    return false;
  }
  if (
    rule.actors &&
    !uniqueStringSetMatches(settingLiteralValues(uncommented, "app.actor_id"), rule.actors)
  ) {
    return false;
  }
  if (
    rule.actorMatchesRowActor &&
    !/current_setting\s*\(\s*['"]app\.actor_id['"]\s*,\s*true\s*\)\s*=\s*actor_id\b/i.test(
      uncommented,
    )
  ) {
    return false;
  }
  if (
    rule.platformActions &&
    !uniqueStringSetMatches(
      settingLiteralValues(uncommented, "app.platform_action"),
      rule.platformActions,
    )
  ) {
    return false;
  }
  if (
    rule.platformActionMatchesRowAction &&
    !/current_setting\s*\(\s*['"]app\.platform_action['"]\s*,\s*true\s*\)\s*=\s*action\b/i.test(
      uncommented,
    )
  ) {
    return false;
  }
  if (
    rule.rowActions &&
    !uniqueStringSetMatches(columnLiteralValues(uncommented, "action"), rule.rowActions)
  ) {
    return false;
  }
  if (
    rule.decisions &&
    !uniqueStringSetMatches(columnLiteralValues(uncommented, "decision"), rule.decisions)
  ) {
    return false;
  }
  return rule.requiredPatterns.every((pattern) => pattern.test(uncommented));
}

function tenantExtraPolicyRule(table, policyName) {
  const rules = {
    idempotency_record: {
      idempotency_record_platform_cleanup_select: {
        command: "SELECT",
        actors: ["service:storefront-api-base-jobs"],
        platformActions: [
          "api.idempotency_cleanup",
          "api.idempotency_cleanup.count",
          "api.idempotency_cleanup.delete",
        ],
        requiredPatterns: idempotencyCleanupPolicyPatterns(),
      },
      idempotency_record_platform_cleanup_delete: {
        command: "DELETE",
        actors: ["service:storefront-api-base-jobs"],
        platformActions: [
          "api.idempotency_cleanup",
          "api.idempotency_cleanup.delete",
        ],
        requiredPatterns: idempotencyCleanupPolicyPatterns(),
      },
    },
    api_audit_log: {
      api_audit_log_platform_webhook_replay_insert: {
        command: "INSERT",
        actors: ["service:webhook-receipt-store"],
        platformActions: ["webhook.receipt.replay"],
        rowActions: ["webhook.receipt.replay"],
        decisions: ["replay"],
        requiredPatterns: [
          new RegExp(String.raw`\btenant_id\s*<>\s*${platformTenantPattern()}`, "i"),
        ],
      },
      api_audit_log_platform_denial_insert: {
        command: "INSERT",
        actorMatchesRowActor: true,
        platformActionMatchesRowAction: true,
        rowActions: ["authorization.route.denied", "rate_limit.exceeded"],
        decisions: ["deny"],
        requiredPatterns: [
          /\btenant_id\s*=\s*'00000000-0000-0000-0000-000000000000'::uuid/i,
          /\bretention_class\s*=\s*['"]security['"]/i,
        ],
      },
      api_audit_log_platform_provider_security_select: {
        command: "SELECT",
        actors: ["service:webhook-security-auditor"],
        platformActions: ["webhook.provider_security.audit"],
        rowActions: [
          "webhook.signature_invalid",
          "webhook.tenant_authority_prohibited",
          "webhook.duplicate_conflict",
        ],
        decisions: ["deny"],
        requiredPatterns: providerSecurityAuditPolicyPatterns(),
      },
      api_audit_log_platform_provider_security_insert: {
        command: "INSERT",
        actors: ["service:webhook-security-auditor"],
        platformActions: ["webhook.provider_security.audit"],
        rowActions: [
          "webhook.signature_invalid",
          "webhook.tenant_authority_prohibited",
          "webhook.duplicate_conflict",
        ],
        decisions: ["deny"],
        requiredPatterns: providerSecurityAuditPolicyPatterns(),
      },
    },
  };
  return rules[table]?.[policyName] ?? null;
}

function idempotencyCleanupPolicyPatterns() {
  return [
    /\bexpires_at\s*<\s*now\s*\(\s*\)/i,
    /\bretention_hold_until\s+IS\s+NULL\b/i,
    /\breconciliation_hold_until\s+IS\s+NULL\b/i,
  ];
}

function providerSecurityAuditPolicyPatterns() {
  return [
    /\bactor_id\s*=\s*['"]service:webhook-security-auditor['"]/i,
    /\bcapability\s*=\s*['"]provider\.webhook\.security\.audit['"]/i,
    /\btarget_type\s*=\s*['"]provider_webhook['"]/i,
    /\bretention_class\s*=\s*['"]security['"]/i,
  ];
}

function policyDefinitionsForTable(sql, tableName) {
  const activeSQL = stripGooseDownSections(sql);
  const pattern = new RegExp(
    [
      String.raw`DROP\s+POLICY(?:\s+IF\s+EXISTS)?\s+([a-zA-Z_][a-zA-Z0-9_]*)\s+ON\s+${escapeRegExp(tableName)}\b[\s\S]*?;`,
      String.raw`CREATE\s+POLICY\s+([a-zA-Z_][a-zA-Z0-9_]*)\s+ON\s+${escapeRegExp(tableName)}\b[\s\S]*?;`,
      String.raw`ALTER\s+POLICY\s+([a-zA-Z_][a-zA-Z0-9_]*)\s+ON\s+${escapeRegExp(tableName)}\b[\s\S]*?;`,
    ].join("|"),
    "ig",
  );
  const policies = new Map();
  let match;
  while ((match = pattern.exec(activeSQL)) !== null) {
    const dropped = match[1];
    const created = match[2];
    const altered = match[3];
    if (dropped) {
      policies.delete(dropped);
      continue;
    }
    if (created) {
      policies.set(created, { name: created, sql: match[0] ?? "" });
      continue;
    }
    if (altered) {
      policies.set(altered, { name: altered, sql: match[0] ?? "" });
    }
  }
  return Array.from(policies.values());
}

function tableRLSEnabledFinal(sql, tableName) {
  return finalTableRLSState(sql, tableName, "ROW LEVEL SECURITY") === "ENABLE";
}

function tableRLSForcedFinal(sql, tableName) {
  return finalTableRLSState(sql, tableName, "FORCE ROW LEVEL SECURITY") === "FORCE";
}

function finalTableRLSState(sql, tableName, clause) {
  const activeSQL = stripGooseDownSections(sql);
  const statePattern = clause === "ROW LEVEL SECURITY"
    ? String.raw`(ENABLE|DISABLE)\s+ROW\s+LEVEL\s+SECURITY`
    : String.raw`(FORCE|NO\s+FORCE)\s+ROW\s+LEVEL\s+SECURITY`;
  const pattern = new RegExp(
    String.raw`ALTER\s+TABLE\s+(?:IF\s+EXISTS\s+)?${escapeRegExp(tableName)}\s+${statePattern}`,
    "ig",
  );
  let state = "";
  let match;
  while ((match = pattern.exec(activeSQL)) !== null) {
    state = (match[1] ?? "").replace(/\s+/g, " ").toUpperCase();
  }
  return state;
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

function splitTopLevelExpression(expression, operator) {
  const normalizedOperator = operator.toUpperCase();
  const source = unwrapParenthesizedExpression(expression);
  const parts = [];
  let depth = 0;
  let quote = "";
  let start = 0;
  for (let index = 0; index < source.length; index++) {
    const char = source[index];
    const next = source[index + 1];
    if (quote) {
      if (char === quote && next === quote) {
        index++;
        continue;
      }
      if (char === quote) {
        quote = "";
      }
      continue;
    }
    if (char === "'" || char === '"') {
      quote = char;
      continue;
    }
    if (char === "(") {
      depth++;
      continue;
    }
    if (char === ")") {
      depth--;
      continue;
    }
    if (
      depth === 0 &&
      source.slice(index, index + normalizedOperator.length).toUpperCase() ===
        normalizedOperator &&
      isSQLWordBoundary(source[index - 1]) &&
      isSQLWordBoundary(source[index + normalizedOperator.length])
    ) {
      parts.push(source.slice(start, index).trim());
      start = index + normalizedOperator.length;
      index = start - 1;
    }
  }
  parts.push(source.slice(start).trim());
  return parts.filter((part) => part !== "").map(unwrapParenthesizedExpression);
}

function unwrapParenthesizedExpression(expression) {
  let current = expression.trim();
  while (current.startsWith("(")) {
    const closeIndex = matchingSQLParenIndex(current, 0);
    if (closeIndex !== current.length - 1) {
      break;
    }
    current = current.slice(1, -1).trim();
  }
  return current;
}

function matchingSQLParenIndex(sql, openIndex) {
  let depth = 0;
  let quote = "";
  for (let index = openIndex; index < sql.length; index++) {
    const char = sql[index];
    const next = sql[index + 1];
    if (quote) {
      if (char === quote && next === quote) {
        index++;
        continue;
      }
      if (char === quote) {
        quote = "";
      }
      continue;
    }
    if (char === "'" || char === '"') {
      quote = char;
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
      return index;
    }
  }
  return -1;
}

function isSQLWordBoundary(char) {
  return !char || !/[a-z0-9_]/i.test(char);
}

function expressionMatchesOnly(expression, pattern) {
  return new RegExp(String.raw`^\s*${pattern}\s*$`, "i").test(
    unwrapParenthesizedExpression(expression),
  );
}

function settingEquals(expression, settingName, expectedValue) {
  return expressionMatchesOnly(
    expression,
    String.raw`current_setting\s*\(\s*['"]${escapeRegExp(settingName)}['"]\s*,\s*true\s*\)\s*=\s*['"]${escapeRegExp(expectedValue)}['"]`,
  );
}

function settingIn(expression, settingName, expectedValues) {
  return (
    expressionMatchesOnly(
      expression,
      String.raw`current_setting\s*\(\s*['"]${escapeRegExp(settingName)}['"]\s*,\s*true\s*\)\s*IN\s*\([\s\S]*\)`,
    ) &&
    uniqueStringSetMatches(settingLiteralValues(expression, settingName), expectedValues)
  );
}

function columnIn(expression, columnName, expectedValues) {
  return (
    expressionMatchesOnly(
      expression,
      String.raw`${escapeRegExp(columnName)}\s+IN\s*\([\s\S]*\)`,
    ) &&
    uniqueStringSetMatches(columnLiteralValues(expression, columnName), expectedValues)
  );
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
  return sql.replace(/--.*$/gm, "").replace(/\/\*[\s\S]*?\*\//g, "");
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

function quotedSQLLiteralValues(sql) {
  return Array.from(sql.matchAll(/'((?:''|[^'])*)'/g)).map((match) =>
    match[1].replace(/''/g, "'"),
  );
}

function settingLiteralValues(sql, settingName) {
  const pattern = new RegExp(
    String.raw`current_setting\s*\(\s*['"]${escapeRegExp(settingName)}['"]\s*,\s*true\s*\)\s*(?:=\s*('(?:''|[^'])*')|IN\s*\(([\s\S]*?)\))`,
    "gi",
  );
  const values = [];
  let match;
  while ((match = pattern.exec(sql)) !== null) {
    values.push(...quotedSQLLiteralValues(match[1] ?? match[2] ?? ""));
  }
  return values;
}

function columnLiteralValues(sql, columnName) {
  const pattern = new RegExp(
    String.raw`\b${escapeRegExp(columnName)}\s*(?:=\s*('(?:''|[^'])*')|IN\s*\(([\s\S]*?)\))`,
    "gi",
  );
  const values = [];
  let match;
  while ((match = pattern.exec(sql)) !== null) {
    values.push(...quotedSQLLiteralValues(match[1] ?? match[2] ?? ""));
  }
  return values;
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

function stripSQLLiterals(sql) {
  return sql.replace(/'([^']|'')*'/g, "''").replace(/"([^"]|"")*"/g, '""');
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

async function main() {
  const checks = await collectDatabaseMigrationChecks(process.cwd());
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
