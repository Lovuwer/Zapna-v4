# Storefront API Base Runbook

Scope: V2-004 Storefront API base scaffold observability, rollout, rollback, and support search controls.

Support can search by request_id, safe external reference, provider plus provider event id, and generated-client version.
Support cannot search by raw bearer token, raw webhook body, OTP, or unmasked payment identifier.

Preserve `api_audit_log`, `idempotency_record`, `api_webhook_receipt`, and `api_rate_limit_policy` evidence for every alert, smoke failure, rollback drill, and post-incident review.

## Dedicated Migration Authority

The active authority contract is
`docs/specs/V2-004-dedicated-migration-authority-amendment.md` at SHA-256
`76813de345a787e6637aa928b41aecd1d5efb933ed5e09c38b2dbf564dacee70`,
accepted through the two-entry sole-`project_owner` record in
`docs/specs/V2-004-dedicated-migration-authority-acceptance.json`. The
coordinator-authorized sole-owner deviation is binding; do not demand or
fabricate separate Commerce Platform, Security, or SRE identities. The prior
evidence chain is invalidated, not deleted, by
`docs/release/production-readiness/v2-004/evidence/migration-authority/supersession/56768a6d9f083856ebf7c8268f8af26c46a4cd1b.json`.

The accepted migration boundary is Goose version `202607190050`. Before cutover, stop every target-database runtime and worker, reject new target sessions, and confirm that no client except the attended administrative session remains. Do not start the authority command if the database is empty, ahead of the accepted boundary, on an intermediate version, or if any sibling-database authentication rule would admit the migrator.

The deployment order is `database-baseline`, `database-authority`, `database-migrate`, then long-running runtime services. The baseline job is prepare-or-verify: it constructs the accepted boundary only for an empty fixture database; an existing database at the exact boundary is verified without catalog mutation, and missing River state or any intermediate/later version fails closed. The authority command receives only the target administrative credential, a distinct migrator password for provisioning or rotation, immutable release metadata, and the evidence hash salt. The migrator receives only its target-scoped credential, release metadata, and evidence hash salt. Runtime receives only the NOBYPASSRLS application credential. Administrative URLs, migrator URLs, owner credentials, migrator passwords, and baseline-fixture URLs are prohibited in every long-running service.

Before executing cutover, record a secret-free catalog diff covering database, `public` schema, Goose metadata, V2-024 stock relations, role flags, memberships and options, role/database settings, schema ACLs, relation ACLs, security-definer ownership, and unrelated relation owner/ACL inventory. The cut-over object owner for the database, `public` schema, Goose metadata, and V2-024 stock relations—and the owner required for every admitted post-cutover object—is the non-login, NOBYPASSRLS `zapna_core_owner`. Unrelated pre-cutover relations and functions may remain application-login-owned with their exact existing ACLs, as recorded by the catalog diff. That preserved legacy ownership is explicit V2-004 production-readiness debt tracked by the V2-004 readiness owner; broader conversion requires each owning product plan's exact privilege matrix and remains a blocking deployability gate for that consumer. It is not evidence of full legacy conversion, and blanket grants are prohibited. Runtime remains NOBYPASSRLS and unable to assume owner or migrator. The one-shot migrator is BYPASSRLS and may `SET ROLE zapna_core_owner` through its sole membership; it may authenticate only to the target database and never owns objects. `PUBLIC` must have neither `USAGE` nor `CREATE` on `public`; the migrator has direct `USAGE` but not `CREATE`.

Cutover and migration both run at explicit `READ COMMITTED` under the shared advisory lock. The cutover is transactional across role reconciliation, membership and setting cleanup, ownership, database ACL, schema ACL, and relation ACL changes. A failure in any mutation class requires rollback of the whole transaction; correct the cause and rerun the idempotent cutover. Never compensate by granting BYPASSRLS, disabling RLS, broadening the HBA rule, adding a second migration authority, or handing the runtime a privileged URL.

Commands write `authority.json` and `migration.json` atomically with mode `0600` under the externally managed migration-evidence directory's exact `implementation/<release_id>/` attempt directory. The authority job creates a missing mode-`0700` directory or reuses that same non-symlink directory for a retry; the migration job accepts only that authority-created directory. A retry may replace only an existing artifact with the exact schema and the same candidate, release, command kind, and salted endpoint identity after revalidation; an unrelated or malformed artifact fails closed. Each record has exactly: `schema_version`, `candidate_sha`, `release_id`, `command_kind`, `started_at`, `ended_at`, `duration_ms`, `prior_goose_version`, `final_goose_version`, `endpoint_sha256`, `role_contract`, `connection_boundary_contract`, `owner_acl_contract`, `security_definer_contract`, `exit_code`, and `error_class`. Because the authority command is prohibited from receiving or constructing the migrator URL, its successful record honestly leaves `connection_boundary_contract` as `failed`; only the following migration command may record `passed`, after both live login probes succeed, and runtime remains blocked until that migration record exists. The endpoint is a salted hash only. Evidence must never contain a credential, URL, tenant identifier, row payload, or SQL contents. Preserve replacement implementation artifacts only under `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/` after verifying all four bind the immutable source candidate; the fixed implementation directory is historical and must not be written.

Failure classes distinguish configuration, connection-boundary, database transaction, postflight, and committed-but-evidence-pending outcomes. Configuration, boundary, database, or postflight failure is safe to retry only after the catalog/version diff proves the database remains at the expected state and quiescence is restored. If migration committed but evidence publication failed, do not rerun migration blindly: preserve the version/catalog proof, repair the external evidence destination, and use the documented evidence recovery decision. If catalog state is partially changed outside the transaction, or the deployed migration cannot be safely replayed, stop and assign an explicit forward-repair owner; do not downgrade or mutate Goose metadata by hand.

Suspected credential exposure requires stopping the affected command or runtime, rotating or revoking that login, re-proving that runtime cannot assume owner or migrator, and preserving only secret-free catalog/version evidence. Rollback means returning to the last verified runtime only after the database contract is known compatible; the authority cutover itself is forward-only and idempotent, not reversed by restoring privileged ownership to a login role.

### Forward Remediation Authority Checks

This subsection is authoritative for the replacement candidate and supersedes
the earlier fixed implementation/review evidence locations without changing
their historical bytes.

- The creation namespace is `public` only. Before mutation, inventory every
  non-system schema, exact owner and normalized non-owner ACL, effective
  `USAGE`/`CREATE` for application, runtime, migrator, and
  `zapna_core_owner`, and the schema owner's BYPASSRLS state. Every
  pre-existing non-public schema must preserve that exact inventory and confer
  no direct or effective authority on those principals or `PUBLIC`. Reject
  preflight authority drift, an additive schema, an additive relation outside
  `public`, or an additive relation not owned by `zapna_core_owner`.
- Inventory every distinct `pg_catalog.pg_default_acl` row, including
  database-global `<global>` rows and possibly empty entry lists, with exact
  grantor, grantee, privilege, and grantability. Reject migrator/runtime-owned
  rows and every non-owner grant. Cutover accepts only the exact legacy-absent
  or exact already-safe owner function/type pair, then establishes the safe
  owner-global defaults with no implicit `PUBLIC EXECUTE` or type/domain
  `USAGE`. Effective defaults for owner-created tables, sequences, functions,
  types/domains, and schemas grant only the owner. Preserve unrelated rows
  byte-semantically; explicit per-object ACLs remain mandatory.
- Cutover and migration pin the same physical connection to exactly
  `pg_catalog, public, pg_temp`, with `pg_temp` explicit and last. Startup
  attempts to replace the path are overwritten, the path is attested before
  Goose, and hostile temporary/public name collisions must resolve to
  `public`.
- Namespace, relation, default-ACL, or search-path preflight drift fails before
  mutation. The same drift found after Goose blocks runtime as
  `migration_committed_evidence_pending`; preserve the committed version and
  catalog proof and use forward repair. Never widen authority or rerun the
  committed migration blindly.
- Replacement evidence lives only below
  `docs/release/production-readiness/v2-004/evidence/migration-authority/candidates/<NEW_SOURCE_CANDIDATE>/implementation/`
  and `/review/`. Verify the embedded candidate, implementation-evidence
  commit binding, exact schemas, and every artifact SHA-256. The old fixed
  `migration-authority/implementation` and `/review` directories are
  byte-immutable invalidated history; never edit or delete them to make a gate
  pass.
- Administrative URLs, migrator URLs, owner credentials, migrator passwords,
  baseline-fixture URLs, and any other privileged database authority remain
  prohibited in every long-running service.

## Support Search Rules

- Allowed: request_id from response headers, support-safe external reference, provider name plus provider event id, generated-client package version.
- Allowed unresolved webhook view: provider, provider event id, raw body hash, received age, stable error code, and safe mapping reason.
- Allowed hidden-object denial view: request_id, action, actor, route operation id, target type, target id, and hashed target hint for users with the case-scoped capability.
- Forbidden: raw bearer token, raw webhook body, OTP, unmasked payment identifier, address, or customer phone search.

## Alerts

### StorefrontAPIAuditWriteFailuresP0

Owner team: Security.

Paging severity: P0.

Dashboard: infra/observability/storefront-api-audit-dashboard.grafana.json.

Query: `sum(increase(storefront_api_audit_write_failures_total{event_class=~"auth|tenant|money|inventory|privacy|admin|provider|state_transition"}[5m])) > 0`.

First five triage checks:

1. Confirm the alert labels show service `core` and spec `V2-004`.
2. Open the audit dashboard and identify the failing event_class.
3. Check `/readiness` audit sink status on the internal listener.
4. Search by request_id in logs and traces to identify impacted operation_id values.
5. Confirm whether the failure happens before or after the business transaction boundary.

Rollback/disable decision tree: if audit writes fail on auth, tenant, money, inventory, privacy, admin, provider, or state-transition actions, fail closed and remove affected downstream operation IDs from `api.route_registration.enabled_operation_ids`; do not disable audit.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: Security incident commander with Support lead.

Post-incident audit-retention note: retain alert export, request IDs, route operation IDs, and failed audit sink evidence until V2-052 retention policy assigns a longer class.

### StorefrontAPIRLSForceDisabledP0

Owner team: Security.

Paging severity: P0.

Dashboard: infra/observability/storefront-api-tenant-isolation-dashboard.grafana.json.

Query: `min(storefront_api_rls_force_enabled) by (table) == 0`.

First five triage checks:

1. Identify the table label and compare it with the deployed migration version.
2. Run the database RLS gate in the same release candidate.
3. Confirm no request/admin connection role has BYPASSRLS outside approved aggregate paths.
4. Check whether readiness has failed on RLS force status.
5. Search logs by request_id for the latest tenant-context error before alert fire.

Rollback/disable decision tree: stop production enablement; if a downstream route uses the affected table, remove it from `api.route_registration.enabled_operation_ids` and redeploy only after the migration proves RLS enabled and forced.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: Security incident commander with Commerce Platform owner.

Post-incident audit-retention note: retain migration SHA, RLS query output, readiness output, and any denied request IDs.

### StorefrontAPIGeneratedClientDriftP0

Owner team: Client Platform.

Paging severity: P0.

Dashboard: infra/observability/storefront-api-generated-client-dashboard.grafana.json.

Query: `sum(increase(storefront_api_generated_client_contract_drift_total{client=~"web|expo|dashboard|owner|operator|admin|onboarding|customer-web"}[5m])) > 0`.

First five triage checks:

1. Identify the client label and release branch build.
2. Compare the generated package version with the OpenAPI commit SHA.
3. Run the API drift and generated-client compile gates.
4. Confirm no UI surface has introduced a handwritten Storefront API route.
5. Check release manifest publication_state for held or published state.

Rollback/disable decision tree: set `api.generated_client.publication_state` to `held`, stop publication, and pin clients to the last passing generated package; if an API route caused drift, also remove it from the route-registration allowlist.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: Client Platform release owner.

Post-incident audit-retention note: retain OpenAPI SHA, generated package version, compile logs, and publication state diff.

### StorefrontAPIHighFiveXXRateP1

Owner team: SRE.

Paging severity: P1.

Dashboard: infra/observability/storefront-api-health-dashboard.grafana.json.

Query: `(sum(rate(storefront_api_http_requests_total{status_class="5xx",audience=~"customer|operator|admin|provider|system"}[5m])) by (route) / clamp_min(sum(rate(storefront_api_http_requests_total{audience=~"customer|operator|admin|provider|system"}[5m])) by (route), 1)) > 0.01`.

First five triage checks:

1. Identify the route label and status class from the health dashboard.
2. Search logs and traces by request_id for a representative failed request.
3. Check readiness dependency status for Postgres, audit sink, and rate limiter.
4. Confirm stable error_code distribution and whether failures are retryable.
5. Compare route-registration allowlist with the previous release manifest.

Rollback/disable decision tree: if only downstream routes fail, remove those operation IDs; if base endpoints fail, rollback the runtime release after preserving smoke request IDs and release manifest evidence.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: SRE on-call with Support lead.

Post-incident audit-retention note: retain dashboard export, request IDs, and release candidate manifest for incident review.

### StorefrontAPIWebhookUnresolvedOrDLQP1

Owner team: SRE.

Paging severity: P1.

Dashboard: infra/observability/storefront-api-webhooks-dashboard.grafana.json.

Query: `max(storefront_api_webhook_receipt_age_seconds{state="tenant_unresolved",error_code="webhook.tenant_unresolved",resolution_state="unresolved",duplicate="false",route_class=~"money|support|provider"}) by (provider, state, error_code) > 900 or max(storefront_api_webhook_receipt_age_seconds{state="dead_lettered",route_class=~"money|support|provider"}) by (provider, state) > 900`.

First five triage checks:

1. Identify provider and state labels from the webhook dashboard.
2. Search support view by provider plus provider event id.
3. Confirm signature verification succeeded before tenant mapping.
4. Check resolver mapping health for the provider account reference.
5. Confirm dispatcher gate state before replay or forward-fix action.

Rollback/disable decision tree: set `api.webhook_dispatch_enabled.{provider}` to false for the affected provider while signed receipt persistence continues; do not delete unresolved or dead-lettered rows.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: Commerce Platform provider owner with Support lead.

Post-incident audit-retention note: retain provider event ids, raw body hashes, mapping reason, and replay decision audit.

### StorefrontAPIIdempotencyInProgressSlaP1

Owner team: Commerce Platform.

Paging severity: P1.

Dashboard: infra/observability/storefront-api-idempotency-dashboard.grafana.json.

Query: `max(storefront_api_idempotency_in_progress_age_seconds) by (scope) > 300`.

First five triage checks:

1. Identify the idempotency scope from the dashboard.
2. Search logs by request_id associated with the oldest in-progress row.
3. Confirm whether the downstream side effect is unknown, retryable, or terminal.
4. Check worker or route handler health for the scope.
5. Verify stored response and request hash are safe before replay.

Rollback/disable decision tree: disable only the affected downstream operation ID when handler safety is unknown; do not purge or overwrite in-progress rows during rollback.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: Commerce Platform owner with Support lead.

Post-incident audit-retention note: retain scope, request hashes, replay decisions, and forward-fix owner.

### StorefrontAPIRateLimitDependencyDegradedP2

Owner team: SRE.

Paging severity: P2.

Dashboard: infra/observability/storefront-api-rate-limits-dashboard.grafana.json.

Query: `min(storefront_api_rate_limit_dependency_up{traffic_class="low_risk_read"}) == 0`.

First five triage checks:

1. Confirm the degraded traffic_class is low_risk_read.
2. Check readiness output for runtime policy_version mismatch.
3. Compare expected and runtime rate-limit policy versions.
4. Confirm high-risk, admin, provider, money, and mutation traffic still fails closed.
5. Review rate-limited totals by route and policy for unusual abuse.

Rollback/disable decision tree: revert `api.rate_limit_policy_version` to the last passing seed/config version, or disable affected route registration if unknown policy keys remain.

Preserved evidence tables: api_audit_log, idempotency_record, api_webhook_receipt, api_rate_limit_policy.

Customer/support communication owner: SRE on-call.

Post-incident audit-retention note: retain expected/runtime policy versions, readiness output, and route policy overage evidence.
