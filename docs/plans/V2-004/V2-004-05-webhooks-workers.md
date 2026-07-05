# V2-004 Webhooks Workers Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the V2-004 provider webhook and background worker boundary so tenant-scoped work starts only after server-owned tenant derivation and durable idempotency.
**Architecture:** Webhook ingress records raw receipt evidence before tenant work, provider signature verification runs before JSON parsing, and workers reload source objects before entering one tenant transaction. River jobs use the same idempotency, audit, request-id, and tenant-context helpers as HTTP routes.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, River, Postgres RLS, HMAC/SHA-256 helpers.

---

## Source Inputs

- Primary spec: `specs/V2-004-storefront-api-base-scaffold.md`
- Required spec sections: Provider Webhook Authentication Class, `api_webhook_receipt`, Idempotency Baseline, Webhook Receipt state machine, Background Jobs and Async Work, Failure Modes, Testing Plan
- Dependency plans: `V2-004-01-data-rls-tenant-context.md`, `V2-004-04-security-route-controls.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:verification-before-completion` before claiming this slice is complete.
- [ ] Record fresh verification evidence for every command: command, exit code, pass/fail summary, and artifact path when produced.
- [ ] Keep provider-specific signature details behind provider adapters; V2-004 owns the baseline signature-before-parse and tenant-derivation contract.
- [ ] Hand this slice to the independent production-readiness review in `V2-004-07-production-readiness-review.md` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/webhooks/raw_body.go`
- Create: `services/core/internal/webhooks/signature.go`
- Create: `services/core/internal/webhooks/receipt_store.go`
- Create: `services/core/internal/webhooks/ingress.go`
- Create: `services/core/internal/webhooks/webhooks_test.go`
- Create: `services/core/internal/jobs/worker_context.go`
- Create: `services/core/internal/jobs/idempotency_cleanup.go`
- Create: `services/core/internal/jobs/webhook_dead_letter_alert.go`
- Create: `services/core/internal/jobs/audit_write_health.go`
- Create: `services/core/internal/jobs/rate_limit_policy_sync.go`
- Create: `services/core/internal/jobs/jobs_test.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/db/queries/v2_004_base.sql`

## Tasks

- [ ] Add raw webhook body capture.
  - Capture raw body bytes and request id before JSON parsing.
  - Compute `raw_body_hash` as SHA-256 over exact raw bytes.
  - Make raw body available only to signature verification and receipt hash code.
  - Add a test that fails if provider JSON is parsed before signature verification.

- [ ] Add provider signature verification boundary.
  - Define a provider verifier interface that receives provider namespace, signature headers, timestamp, tolerance, provider account ref, and raw bytes.
  - Return 401 `webhook.signature_invalid` for missing, malformed, stale, or invalid signatures.
  - Emit provider-security audit with no tenant context for signature failures.
  - Ignore bearer `Authorization` as provider, tenant, actor, or object authority on provider webhook routes.

- [ ] Persist webhook receipts before tenant processing.
  - Insert `api_webhook_receipt` rows with provider, provider event id when available, raw body hash, signature status, provider account ref, object refs when safely known, state, error code, and timestamps.
  - Enforce unique `(provider, provider_event_id)` when provider event id is present.
  - Enforce unique `(provider, raw_body_hash)` only for providers whose downstream spec opts into raw-hash duplicate handling.
  - Keep raw body storage out of V2-004 unless a downstream retention-approved provider spec requires encrypted storage.

- [ ] Implement server-owned tenant mapping.
  - Resolve tenant only from server-owned provider account, order, message, shipment, payment, ticket, or other persisted mapping.
  - Do not enter tenant context until signature is verified and `resolved_tenant_id` is derived from server-owned state.
  - Persist verified unmapped receipts as `state = tenant_unresolved`, `error_code = webhook.tenant_unresolved`, and `resolved_tenant_id = NULL`.
  - Return 202 problem envelope for valid but unresolved webhook receipts.
  - Add tests proving spoofed tenant fields in body/header are ignored.

- [ ] Implement webhook receipt state transitions.
  - Allow `received -> verified -> tenant_resolved -> dispatched -> processed`.
  - Allow `verified -> tenant_unresolved`.
  - Allow duplicate terminal handling without side effects.
  - Allow `dead_lettered -> dispatched` only through audited admin replay with reason and exact capability.
  - Add tests for duplicate provider event id, same event id with different raw body, unresolved receipt query, and dead-letter replay audit.

- [ ] Implement worker tenant isolation.
  - Make job payloads contain source object ids and idempotency key references, not trusted tenant id authority.
  - Reload the source object or receipt row before tenant work.
  - Open tenant context for exactly one tenant and one unit of work.
  - Release tenant context before the next unit in batch loops.
  - Reject spoofed tenant ids in queue payloads.
  - Link a new worker request id to traces, logs, audit rows, and idempotency rows.

- [ ] Add required base jobs.
  - `api.idempotency_cleanup`: scheduled job that purges only records past `expires_at` and outside retention/reconciliation holds, with dry-run count required before production deletion.
  - `api.webhook_dead_letter_alert`: scheduled job that selects `state = 'tenant_unresolved' AND error_code = 'webhook.tenant_unresolved' AND resolved_tenant_id IS NULL AND received_at < now() - interval '15 minutes'` for money/support/provider routes unless stricter downstream SLA is declared.
  - `api.audit_write_health`: readiness/scheduled job that proves audit sink writability in staging and production smoke without writing PII.
  - `api.rate_limit_policy_sync`: deploy/config-change job that verifies runtime counters use the committed policy version.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/webhooks ./internal/jobs -count=1; Pop-Location
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test:zapna_test@127.0.0.1:5432/zapna_test?sslmode=disable'; Push-Location services/core; go test -tags=integration ./internal/webhooks ./internal/jobs -count=1; Pop-Location
Push-Location services/core; go test ./...; Pop-Location
corepack pnpm api:lint --report json
corepack pnpm repo:observability -- --spec V2-004 --report json
```

Expected output:

- Unit tests pass for raw body capture order, signature invalid handling, bearer-ignore behavior, receipt state transitions, tenant-unresolved responses, spoofed tenant rejection, and worker one-tenant transaction boundaries.
- Integration tests pass for durable receipt uniqueness, unresolved webhook query, worker tenant context, idempotency cleanup dry-run, audit write health, and rate-limit policy sync.
- API lint confirms provider webhooks use `ProviderSignatureAuth` and `x-zapna-auth-class = provider_signature`.

Latest 2026-07-02 evidence:

- `Push-Location services/core; go test ./internal/jobs -run "TestWorkerUnitRollsBackTenantWorkWhen(SuccessAuditFails|IdempotencyCompletionFails)$" -count=1; Pop-Location` exited `0`.
- `Push-Location services/core; go test ./internal/db ./internal/idempotency ./internal/jobs -count=1; Pop-Location` exited `0`.
- `docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/summary.json` records a passing Docker-backed run with `corepack pnpm db:migration:check --report json` exit `0` and `go test -tags=integration -p=1 ./internal/db ./internal/webhooks ./internal/idempotency ./internal/jobs -count=1` exit `0`.
- `docs/release/production-readiness/v2-004/evidence/docker-wrapup-20260702T154218Z/summary.json` records the latest Docker-backed wrap-up run with `ZAPNA_DB_GATE_LIVE_ROLE_CHECK=1` enabled. `postgres-role-check.out` confirms `zapna_test rolsuper=false rolbypassrls=false`; `db-migration-check-json.out` reports `39` passed / `0` failed; `go-integration.out` reports `ok` for `./internal/db`, `./internal/webhooks`, `./internal/idempotency`, `./internal/jobs`, `./cmd/core`, and `./internal/httpserver`.

## Acceptance Criteria

- [ ] Provider webhook routes are bearer-exempt and signature-authenticated.
- [ ] Signature verification happens before webhook JSON parsing.
- [ ] Verified but unmapped webhooks persist `tenant_unresolved` with `webhook.tenant_unresolved`, remain support-queryable, and trigger the unresolved alert query after SLA.
- [ ] Provider body/header tenant fields cannot select tenant, actor, or object authority.
- [ ] Worker commands derive tenant from persisted source objects and process one tenant per transaction.
- [ ] Worker replay uses existing logical idempotency key, new request id, reason, and audit row.
- [ ] Required V2-004 base jobs exist with tests and readiness/alert hooks.

