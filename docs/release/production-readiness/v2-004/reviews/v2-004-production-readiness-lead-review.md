BLOCK_NOT_PRODUCTION_READY

# V2-004 Production Readiness Lead Review

Reviewer: independent production-readiness lead
Review date: 2026-06-28
Scope: full V2-004 Storefront API base scaffold production-readiness decision after domain reviews.

Verdict: BLOCK_NOT_PRODUCTION_READY

Current Evidence Blocker: Trusted V2-004 staging smoke and rollback drill proof is absent. Fixture/self-attested V2-004 evidence is not production-ready evidence.

- [P0] Trusted V2-004 staging smoke and rollback drill proof is absent; fixture/self-attested evidence cannot prove production readiness.

## 2026-07-02 Wrap-Up Addendum

The Plan 05 worker/idempotency transactional-boundary regression and final HTTP route-control ordering/idempotency reviewer blocker were reworked and verified with fresh local and Docker-backed evidence.

| Command | Exit code | Summary |
| --- | ---: | --- |
| `Push-Location services/core; go test ./internal/jobs -run "TestWorkerUnitRollsBackTenantWorkWhen(SuccessAuditFails|IdempotencyCompletionFails)$" -count=1; Pop-Location` | 0 | Worker success-audit and idempotency-completion failure paths now return through the tenant runner as rollback-triggering errors. |
| `Push-Location services/core; go test ./internal/db ./internal/idempotency ./internal/jobs -count=1; Pop-Location` | 0 | Focused Plan 05-adjacent local packages passed. |
| `Push-Location services/core; go test ./internal/httpserver -run "TestRouteSecurityControlsAuthorizeBeforeIdempotencyKeyValidation|TestRouteIdempotencyUsesResolvedSecurityTenantAndActor|TestRouteAuthorizationDeniesHiddenObjectBeforeHandlerAndAudits" -count=1; Pop-Location` | 0 | HTTP security controls now resolve/authorize before idempotency-key validation, idempotency uses the resolved tenant and actor, and hidden-object denial audit safe diffs include `route_operation_id`. |
| `Push-Location services/core; go test ./internal/authz ./internal/audit ./internal/idempotency ./internal/ratelimit ./internal/httpserver ./cmd/core -count=1; Pop-Location` | 0 | Focused route-control packages passed together after the HTTP ordering fix. |
| Docker evidence run in `docs/release/production-readiness/v2-004/evidence/docker-plan05-20260702T143712Z/summary.json` | 0 | Fresh Postgres 16.8 container with non-superuser, non-`BYPASSRLS` `zapna_test` role passed `corepack pnpm db:migration:check --report json` and `go test -tags=integration -p=1 ./internal/db ./internal/webhooks ./internal/idempotency ./internal/jobs -count=1`. |
| Docker evidence run in `docs/release/production-readiness/v2-004/evidence/docker-wrapup-final-20260702T162037Z/summary.json` | 0 | Fresh Postgres 16.8 container with non-superuser, non-`BYPASSRLS` `zapna_test` role passed the live-role DB gate (`39` passed / `0` failed) and `go test -tags=integration -p=1 ./internal/db ./internal/webhooks ./internal/idempotency ./internal/jobs ./cmd/core ./internal/httpserver -count=1`. |
| `corepack pnpm repo:test:unit --report json` | 0 | Latest unit gate passed after evidence-path and checkout-stamp cleanup: `296` passed / `0` failed. Evidence: `docs/release/production-readiness/v2-004/evidence/verification-ledger-refresh-20260702T164059Z-batch4/run-results.json`. |
| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode dashboard --actor-role role:sre_oncall --request-id req_v2_004_dashboard_001` | 1 | Current dashboard smoke artifact is stamped for the reviewed checkout but fails because trusted captured staging dashboard proof is absent. Evidence: `docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_dashboard_001.dashboard.json`. |
| `corepack pnpm launch:smoke -- --spec V2-004 --window v2-004-staging-candidate-001 --env staging --mode rollback --actor-role role:sre_oncall --request-id req_v2_004_rollback_001` | 1 | Current rollback smoke artifact is stamped for the reviewed checkout but fails because trusted rollback drill proof is absent. Evidence: `docs/release/production-readiness/v2-004/evidence/smoke.req_v2_004_rollback_001.rollback.json` and `docs/release/production-readiness/v2-004/evidence/rollback-drill.v2-004-staging-candidate-001.json`. |
| `corepack pnpm production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md` | 1 | `docs/release/production-readiness/v2-004/evidence/production-readiness-pack-wrapup-20260702T164250Z.json` records the packet gate as failed only because the two required staging smoke ledger entries have non-zero exits. |
| `corepack pnpm repo:production-ready -- --spec V2-004 --packet docs/release/production-readiness/v2-004/reviewer-packet.md --report json` | 1 | `docs/release/production-readiness/v2-004/evidence/production-ready-wrapup-20260702T164309Z.json` records `repo:production-ready` as `fail` with `10` passed / `9` failed checks. Manifest gating and rollback preservation pass; trusted staging smoke, trusted rollback drill, the two failed smoke ledger rows, reviewer attestations, and reviewer-packet checkout binding remain blocked. |

This addendum does not change the production-readiness verdict. The remaining blocker is still external evidence: trusted V2-004 staging smoke and rollback drill proof must replace fixture/self-attested evidence before any `APPROVE_PRODUCTION_READY` decision.

## Decision Basis

- Reviewer packet exists at `docs/release/production-readiness/v2-004/reviewer-packet.md`.
- Evidence ledger exists at `docs/release/production-readiness/v2-004/evidence/verification-commands.json`.
- Required source inputs were inspected: V2-004 plan index, V2-004 primary spec, reviewer packet, verification ledger, review artifacts, and `scripts/repo/production-readiness-gate.ts`.
- Required domain reviews are present, but they now block production readiness because trusted V2-004 staging smoke and rollback drill proof is absent.
- The historical V2-004 evidence ledger records 24 commands with exit code `0`, but fixture/self-attested smoke, rollback, and untimestamped command evidence cannot be treated as production-ready proof.
- The committed OpenAPI surface is base-only: `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version`.
- No production non-test implementation file in the reviewed service/API/client surfaces contained excluded product-domain route scope, Frappe, ERPNext, POSNext, or legacy mobile path naming.

## Required Review Artifacts

| Artifact | Status |
| --- | --- |
| `docs/release/production-readiness/v2-004/reviewer-packet.md` | present |
| `docs/release/production-readiness/v2-004/evidence/verification-commands.json` | present |
| `docs/release/production-readiness/v2-004/reviews/v2-004-security-privacy-review.md` | present; blocking until trusted staging proof exists |
| `docs/release/production-readiness/v2-004/reviews/v2-004-sre-release-review.md` | present; blocking until trusted staging proof exists |
| `docs/release/production-readiness/v2-004/reviews/v2-004-api-generated-client-review.md` | present; blocking until trusted staging proof exists |
| `docs/release/production-readiness/v2-004/reviews/v2-004-commerce-platform-review.md` | present; blocking until trusted staging proof exists |

## Focused Verification Run

| Command | Exit code | Summary |
| --- | ---: | --- |
| `git status --short` | 0 | Worktree already contained V2-004 implementation and release artifacts before this lead review; this review intentionally writes only this lead artifact. |
| `pnpm repo:production-ready -- --spec V2-004 --packet docs/release/production-readiness/v2-004/reviewer-packet.md --report json` | 1 | Pre-lead expected failure: packet existed, and the only failed check was missing production-readiness lead review. |
| `pnpm repo:production-ready -- --spec V2-004 --packet docs/release/production-readiness/v2-004/reviewer-packet.md --report json` | 0 | Historical pre-strict-parser run; no longer sufficient because fixture/self-attested evidence is not production-ready proof. |
| `node` ledger coverage script over `docs/release/production-readiness/v2-004/evidence/verification-commands.json` | 0 | Ledger contained 24 commands, all exit `0`, with evidence for DB/RLS, core runtime, OpenAPI/client, security controls, webhooks/workers, observability, rollout, and rollback. |
| `node` OpenAPI path allowlist script over `packages/api-contracts/openapi/core.v1.json` | 0 | Printed only `/health`, `/metrics`, `/readiness`, `/v1/openapi.json`, and `/v1/version`; `extra` was empty. |
| `rg -n "Frappe\|ERPNext\|POSNext\|customer-mobile\|picker-mobile\|rider-mobile\|legacy payment\|catalog\|cart\|checkout\|inventory\|reservation\|fulfillment\|notification\|orders\|products\|payments" services/core packages/api-contracts/openapi/core.v1.json packages/api-client-ts/src/generated/core.ts -S` | 0 | Matches were limited to tests and route-contract examples, not production route registration or committed OpenAPI paths. |
| `node` production non-test excluded-scope scan over `services/core`, `packages/api-contracts/openapi/core.v1.json`, and `packages/api-client-ts/src/generated/core.ts` | 0 | No excluded product-domain, Frappe, ERPNext, POSNext, legacy mobile path, or legacy payment naming findings in production non-test reviewed surfaces. |
| `node` required input existence script | 0 | Reviewer packet, verification ledger, plan index, primary spec, and production-readiness gate script all existed. |
| `node` required domain review verdict-count script | 0 | Historical pre-strict-parser run; no longer sufficient because reviews must use exact first-line verdicts and block without trusted staging proof. |

## Notes

- `pnpm production-readiness:pack` was run without V2-004 arguments during orientation and exited `0`, but it reported the default V2-001 packet path, so I did not use it as V2-004 readiness evidence.
- `pnpm repo:production-ready` was run without V2-004 arguments during orientation and exited `1` against default V2-001 artifacts, so I did not use it as V2-004 readiness evidence.
- I did not rerun `production-readiness:pack -- --spec V2-004 --out docs/release/production-readiness/v2-004/reviewer-packet.md` because that command rewrites the reviewer packet and this review was limited to writing the lead review artifact.

## Residual Scope Boundary

This decision covers the declared V2-004 base scaffold only. It does not approve any downstream catalog, cart, checkout, payment, fulfillment, notification, reservation, support UI, admin UI, native ERP runtime, or other product-domain behavior.
