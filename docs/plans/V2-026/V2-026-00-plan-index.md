# V2-026 Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Split `specs/V2-026-auth-step-up-hardening.md` into small, fast-review implementation slices without weakening any security, privacy, rollout, or review gate.
**Architecture:** V2-026 is implemented as narrow auth-hardening slices around a new `services/core/internal/authstepup` package plus existing V2-004 API, idempotency, audit, RLS, generated-client, and observability tooling. Each slice owns one durable boundary and must be reviewed independently before production readiness is evaluated.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, sqlc, Postgres 16.8, Redis, OpenTelemetry, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript, Expo secure storage adapters, Ory Kratos boundary, Go JOSE or equivalent reviewed JOSE implementation, libphonenumber-compatible parser.

---

## Source Inputs

- Primary spec: `specs/V2-026-auth-step-up-hardening.md`
- Existing registry input: `specs/_step_up_action_registry.md`
- Existing capability input: `specs/_capability_registry.md`
- Existing flag input: `specs/_feature_flag_registry.md`
- Existing metric input: `specs/_metric_alert_registry.md`
- Upstream foundation: `specs/V2-004-storefront-api-base-scaffold.md`
- Peer dependencies: ADR-099, V2-011, V2-048, V2-050, V2-052, V2-043
- Existing core service: `services/core`
- Existing API contracts and generated client packages: `packages/api-contracts`, `packages/api-client-ts`
- Existing web and Expo app roots: `apps/customer-app`, `apps/picker-app`, `apps/rider-app`, `apps/customer-web`, `apps/owner-portal`, `apps/operator-dashboard`, `apps/admin-dashboard`

## Mandatory Completion And Review Protocol

- [ ] Use `superpowers:using-git-worktrees` before executing any V2-026 implementation plan.
- [ ] Use `superpowers:test-driven-development` for every feature, behavior change, bug fix, verifier, and gate.
- [ ] Use `superpowers:verification-before-completion` before claiming any V2-026 slice, command, gate, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each implementation slice and before moving to production readiness.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for every table, log, audit event, metric, trace, analytics payload, support view, and client storage path.
- [ ] Use `superpowers:zapna-with-tenant` for any tenant-scoped Postgres access, RLS fixture, background job, or support/admin cross-tenant path.
- [ ] Use `superpowers:zapna-idempotency-pattern` for every mutating endpoint, provider callback, background command, and replay-safe adapter mutation.
- [ ] Use `superpowers:zapna-india-otp-dlt` for OTP, MSG91, Twilio WhatsApp fallback, DLT template metadata, and enumeration defense work.
- [ ] Use `superpowers:systematic-debugging` before fixing any failed test, gate, integration drill, or unexpected runtime behavior.
- [ ] Record fresh verification evidence for every completed slice: exact command, exit code, pass/fail summary, and artifact path when produced.
- [ ] If a required verification command cannot run, mark the slice `blocked` with the missing tool, service, env var, credential, approval, staging artifact, or reviewer verdict.
- [ ] Implementation agents cannot self-approve production readiness. Final readiness is evaluated only by `docs/plans/V2-026/V2-026-23-production-readiness-review.md`.

## Execution Order

- [ ] Start with `V2-026-01-identity-boundary-authorizer.md`; it defines the Kratos adapter and `Authorizer` seams every later slice consumes.
- [ ] Run `V2-026-02-identity-capability-device-schema.md` before any endpoint, guard, or worker persists auth identity, capability, or device posture.
- [ ] Run `V2-026-03-proof-send-phone-risk-data.md` before OTP send, phone-risk, number-intelligence, support recovery, or rate-limit behavior.
- [ ] Run `V2-026-04-auth-security-event-audit-contract.md` before any state-changing auth path can claim fail-closed behavior.
- [ ] Run `V2-026-05-step-up-registry-schema-seed.md` before challenge creation, generated constants, route-diff, or protected guard work.
- [ ] Run `V2-026-06-registry-generated-metadata-route-diff.md` after plan 05 and before protected downstream route owners merge high-risk routes.
- [ ] Run `V2-026-07-target-hash-canonicalization.md` before challenge creation, token issuance, token consume, support recovery, or two-person approval target checks.
- [ ] Run `V2-026-08-nonce-jose-token-profile.md` before proof verification issues a token or the shared guard accepts one.
- [ ] Run `V2-026-09-rate-limits-redis-degraded.md` before OTP send, challenge create, proof verify, adapter context, or consume-denial enforcement.
- [ ] Run `V2-026-10-kratos-adapter-context.md` before any `/v1/auth/*` endpoint accepts session evidence.
- [ ] Run endpoint slices 11 through 16 after their data and helper dependencies exist.
- [ ] Run workflow slices 17 and 18 before staff/admin/support enforcement can advance beyond disabled or fail-closed routes.
- [ ] Run `V2-026-19-state-machines-background-jobs.md` after data tables exist and before rollout evidence claims async behavior.
- [ ] Run `V2-026-20-permissions-negative-concurrency-tests.md` after endpoint, guard, and workflow slices land.
- [ ] Run `V2-026-21-client-security-analytics.md` after stable problem codes, generated clients, and challenge response shapes exist.
- [ ] Run `V2-026-22-observability-alerts-runbooks-rollout.md` after metrics, audit event names, problem codes, and rollout flags are implemented.
- [ ] Run `V2-026-24-import-control-room-permissions.md` and `V2-026-25-import-control-room-permissions-review.md` before any import-control-room or commercial-configuration route relies on the added capability and protected-action vocabulary.
- [ ] Run `V2-026-26-commercial-configuration-target-binding.md` after V2-026 Plans 24 and 25 and V2-039 Plans 01 through 06, and before V2-039 Plan 09. It supplies the source-neutral target-ID parser, capability-before-resource loading for every resource binding, injected typed facts-source port, authoritative scope/version binding, unforgeable guard result, and exact later Plan 09 V2-004 consumer handoff. It owns no PostgreSQL query, commercialconfig adapter, route, runtime wiring, or idempotency composition fixture.
- [ ] Run `V2-026-27-commercial-configuration-target-binding-review.md` with one independent `gpt-5.6-luna` reviewer at `max` after Plan 26. V2-039 Plan 09 remains blocked until the Plan 26 plan, implementation, and approving Plan 27 review commits are merged and an accepted V2-039-owned Plans 09-10 revalidation commit has amended V2-039 Plan 00/09/10 to enumerate the exact concrete source files, unit/integration tests, current-target query/reader changes, signed-scan proof, and production runtime-identity ACL/RLS proof. Record its merge SHA and require `git merge-base --is-ancestor <revalidation-merge-sha> HEAD` to exit `0` on the Plan 09 execution base. Absence, incomplete scope, or failed ancestry is `BLOCKED_SCOPE_ESCAPE`; V2-026 does not edit those V2-039 documents. Plan 09 then owns the concrete V2-039 commercialconfig facts-source adapter/query and its database/ACL evidence.
- [ ] Run `V2-026-28-commercial-configuration-read-permission.md` after reviewed Plans 24-27 and before V2-039 Plan 11 or serialized V2-050 registration. It adds only `commercial.configuration.read` and exact owner/operator provisioning; it adds no protected action, SQL, route, OpenAPI, or runtime behavior.
- [ ] Run `V2-026-29-real-operator-auth-fixture.md` when a real non-production operator session is required for dashboard or protected-route evidence. It extends only the disposable V2-026 Docker evidence stack to enroll TOTP, seed one verified `operator_web` device binding through the accepted hashes and RLS authority, obtain a real Kratos AAL2 session, and prove the existing core session-context verifier accepts it. It never creates V2-025 approval evidence or weakens protected approval/apply behavior.
- [ ] Keep the commercial activation route unavailable until serialized V2-050 integration composes the accepted V2-039 facts source into the accepted V2-026 resource-target mux and independently verifies that wiring. V2-013 owns only its thin transport adapter and never owns backend runtime composition.
- [ ] Run `V2-026-23-production-readiness-review.md` only after every accepted V2-026 implementation/review slice, including Plans 24 through 29 when the real-operator fixture is part of the declared evidence scope, attaches fresh verification evidence and no required staging drill, runbook, alert, dashboard, or reviewer approval is missing.

## Parallel Agent Split

- [ ] Agent A owns identity seams, schema, SQLC, and RLS: plans 01, 02, and table/query portions of 03, 04, 05, 17, and 18.
- [ ] Agent B owns phone proof, risk gates, rate limits, provider fail-closed behavior, and OTP API paths: plans 03, 09, and 11.
- [ ] Agent C owns target hashing, nonce, JOSE signer/verifier, challenge/token lifecycle, and shared guard: plans 07, 08, 14, 15, and 16.
- [ ] Agent D owns OpenAPI, route metadata, generated constants, TypeScript clients, and drift gates: plans 06, 11 through 16 contract updates, and 21 generated-client use.
- [ ] Agent E owns session context, logout, session list/revoke, Kratos adapter integration, and idempotent replay: plans 10, 12, and 13.
- [ ] Agent F owns two-person approval, support recovery, staff proof, RLS denial, and support runbook hooks: plans 17 and 18.
- [ ] Agent G owns background jobs, observability, dashboards, alerts, client analytics, rollout evidence, and production readiness: plans 19, 21, 22, and 23.
- [ ] The V2-026 implementation owner owns Plans 24, 26, and 28; the sole required reviewer/adjudicator for Plans 25 and 27 is independent `gpt-5.6-luna` at `max` and cannot approve its own implementation. Plan 28 also requires a fresh independent Luna-max review before its handoff is accepted.
- [ ] Every fresh or repeated queue review for Plans 25 and 27 uses that Luna-max reviewer. Earlier review packets are historical evidence only and do not satisfy, replace, approve, or adjudicate the current queue gate.
- [ ] Reviewer agents are independent from implementation agents and receive only the spec excerpt, plan, diff, verification evidence, reviewer packet, and declared scope.

## Cross-Plan Rules

- [ ] Do not replace protected-action authorization with Kratos, Ory Keto, Cerbos, OpenFGA, Casbin, or any external IAM decision alone.
- [ ] Do not add Ory Keto, Cerbos, Temporal, immudb, or Trillian as production baseline dependencies under V2-026.
- [ ] Do not implement downstream business logic for account deletion, payment-method deletion, data export assembly, payout updates, team management, compliance queries, QR campaign behavior, or BYO-ERP behavior in V2-026 slices.
- [ ] Do not add emergency flags that bypass step-up. Emergency controls may disable entry points or registry rows only.
- [ ] Do not store raw OTPs, raw refresh tokens, raw bearer tokens, raw phone numbers, raw Kratos session IDs, raw provider payloads, WebAuthn/TOTP secrets, or private keys in Zapna tables, logs, audit events, support views, analytics, examples, or generated fixtures.
- [ ] Do not trust client-provided tenant, target, actor, capability, risk, target hash, nonce hash, or session authority.
- [ ] Do not introduce Frappe, ERPNext, POSNext, or legacy payment-provider naming.
- [ ] Use canonical V2-026 action keys and capability strings from the spec and `specs/_step_up_action_registry.md`; `account_merge` remains absent from active seed rows, generated constants, route metadata, and route inventory.
- [ ] Support recovery and two-person approval may remain disabled or fail closed until runtime execution lands, but their policy, registry rows, data contracts, denial behavior, audit schema, and tests are required by V2-026.
- [ ] Production enablement remains gated until independent review returns `APPROVE_PRODUCTION_READY`.

## Spec Coverage Matrix

| Spec area | Owning plan |
|---|---|
| Status, goals, non-goals, assumptions, dependencies, release-cut ownership patch, cross-plan order | `V2-026-00-plan-index.md` |
| External Identity Boundary, Roles and Capabilities, Source of Truth identity/authorization rows | `V2-026-01-identity-boundary-authorizer.md` |
| `auth_actor_identity`, `auth_actor_capability`, `auth_device_binding`, RLS and SQLC baseline | `V2-026-02-identity-capability-device-schema.md` |
| `auth_proof_send_decision`, `auth_phone_risk`, `auth_phone_blocklist`, phone normalization, provider/risk fail-closed | `V2-026-03-proof-send-phone-risk-data.md` |
| `auth_security_event`, audit/domain event schemas, audit fail-closed invariant | `V2-026-04-auth-security-event-audit-contract.md` |
| `auth_step_up_action`, initial registry rows, `account_merge` exclusion | `V2-026-05-step-up-registry-schema-seed.md` |
| Stable problem codes, generated Go/TypeScript constants, route inventory, oasdiff/Spectral/action drift gates | `V2-026-06-registry-generated-metadata-route-diff.md` |
| Target hash canonicalization, KMS pepper rotation, golden vectors | `V2-026-07-target-hash-canonicalization.md` |
| Step-up nonce contract, JOSE signing profile, JWKS, key rotation | `V2-026-08-nonce-jose-token-profile.md` |
| Rate-limit table, Redis degraded mode, Retry-After, capacity drill | `V2-026-09-rate-limits-redis-degraded.md` |
| Kratos adapter context, session evidence, no local refresh authority | `V2-026-10-kratos-adapter-context.md` |
| `POST /v1/auth/otp/send`, `POST /v1/auth/otp/verify` | `V2-026-11-otp-send-verify-api.md` |
| `POST /v1/auth/session/context`, `POST /v1/auth/logout`, `POST /v1/auth/logout-all` | `V2-026-12-session-context-logout-api.md` |
| `GET /v1/auth/sessions`, `DELETE /v1/auth/sessions/{session_id}` | `V2-026-13-session-list-revoke-api.md` |
| `POST /v1/auth/step-up/challenges` | `V2-026-14-step-up-challenge-create-api.md` |
| `POST /v1/auth/step-up/challenges/{challenge_id}/verify` | `V2-026-15-step-up-proof-verify-token-issue-api.md` |
| Shared protected route guard and durable token consume | `V2-026-16-shared-protected-route-guard.md` |
| Two-person approval data, policy, denial behavior, deferred fail-closed runtime | `V2-026-17-two-person-approval-contract.md` |
| Support recovery risk unlock, rollback, case gates, deferred fail-closed runtime | `V2-026-18-support-recovery-risk-unlock.md` |
| State machines, background jobs, async work | `V2-026-19-state-machines-background-jobs.md` |
| Permissions matrix, negative tests, concurrency tests, E2E/security matrix | `V2-026-20-permissions-negative-concurrency-tests.md` |
| UI/UX API states, secure storage constraints, client analytics schemas | `V2-026-21-client-security-analytics.md` |
| Metrics, logs, traces, dashboards, alerts, runbooks, rollout flags, rollback drill | `V2-026-22-observability-alerts-runbooks-rollout.md` |
| Acceptance criteria, Definition of Done, reviewer packet, independent production readiness verdict | `V2-026-23-production-readiness-review.md` |
| Import-control-room and commercial-activation capability/action vocabulary | `V2-026-24-import-control-room-permissions.md` |
| Independent import-control-room permission review | `V2-026-25-import-control-room-permissions-review.md` |
| Commercial-configuration target identity, capability-before-resource/no-oracle ordering, injected facts-source port, authoritative scope/version binding, sealed guard result, V2-039 Plans 09-10 revalidation ancestry prerequisite, and V2-039/V2-004 handoff; no concrete SQL or wiring | `V2-026-26-commercial-configuration-target-binding.md` |
| Independent Luna-max commercial-configuration target-binding review plus V2-050 wiring gate | `V2-026-27-commercial-configuration-target-binding-review.md` |
| Least-privilege current-commercial read capability, owner/operator provisioning, concealment order, and negative grants | `V2-026-28-commercial-configuration-read-permission.md` |
| Disposable real Kratos operator identity/session, TOTP enrollment, verified `operator_web` device binding, privacy-safe session-context evidence, and teardown | `V2-026-29-real-operator-auth-fixture.md` |

## Verification Commands

Run after all implementation plans are executed in a fully provisioned environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-026
corepack pnpm api:lint --report json --spec V2-026
corepack pnpm api:generate --report json --spec V2-026
corepack pnpm api:check-drift --report json --spec V2-026
corepack pnpm api:compat --report json --spec V2-026
corepack pnpm storefront-api:usage --report json --spec V2-026
corepack pnpm repo:observability -- --spec V2-026 --report json
corepack pnpm repo:security -- --spec V2-026 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-provider-outage --actor-role role:sre_oncall --request-id req_v2_026_provider_outage_001
corepack pnpm launch:smoke -- --spec V2-026 --window v2-026-staging-candidate-001 --env staging --mode auth-rollback --actor-role role:sre_oncall --request-id req_v2_026_rollback_001
corepack pnpm production-readiness:pack -- --spec V2-026 --out docs/release/production-readiness/v2-026/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-026 --packet docs/release/production-readiness/v2-026/reviewer-packet.md --report json
```

Expected outcome:

- All commands exit `0` in a fully provisioned environment.
- Commands that require Postgres, Redis, Kratos, KMS, MSG91, Twilio WhatsApp, number-intelligence provider, staging listeners, dashboard exports, alert exports, mobile secure-storage proof, provider drill artifacts, or independent reviewer approval identify missing prerequisites explicitly when unavailable.
- No protected mutation executes from a base session, shadow-only row, disabled row, missing row, missing proof, stale proof, target mismatch, nonce mismatch, consumed token, unsupported client, unsafe provider state, unaudited path, or missing capability.
- Production rollout remains gated until independent review returns `APPROVE_PRODUCTION_READY`.

## Acceptance Criteria

- [ ] Every V2-026 spec section maps to exactly one primary owning plan in the coverage matrix.
- [ ] Every implementation plan requires fresh verification evidence and independent review discipline.
- [ ] Every high-risk action path remains disabled, fail-closed, or guarded by registry-backed fresh proof.
- [ ] Every resource binding proves one live capability snapshot against authenticated `request.TenantID` before any resource/facts lookup, reuses that snapshot after canonical tenant/full-scope equality, performs no second capability read, and binds authoritative version only after the object predicate passes.
- [ ] V2-039 Plan 09 remains hard-blocked until an accepted V2-039 Plans 09-10 revalidation commit explicitly amends Plan 00/09/10 with the concrete source/test/query/reader/signed-scan/runtime-identity proof scope and its merge SHA passes the required ancestor check.
- [ ] Production readiness remains blocked until `V2-026-23-production-readiness-review.md` records `APPROVE_PRODUCTION_READY`.
