# V2-029 Upload Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the narrow Phase 1 upload boundary for stock sheets and product images, so clean, scoped upload references can safely enter parsing and publish review without becoming catalog or checkout authority.

**Architecture:** V2-029 extends V2-004's tenant/RLS, idempotency, audit, and worker primitives; V2-026's capability checks; and V2-050's route and generated-contract lifecycle. It adds only an upload-owned persistence, signed-transfer, scan/processing, and safe-readiness boundary. It does not add a generic file product, a parallel auth/route stack, or a V2-048 dependency.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, goose v3, sqlc, Postgres 16.8 RLS, existing worker runtime, OpenAPI/Redocly, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `docs/specs/V2-029-upload-service.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Foundation usage guide: `docs/agent-guides/v2-foundation-spec-usage.md`
- Reusable execution and review prompts: `docs/agent-guides/v2-029-universal-prompts.md`
- API/runtime foundation: `docs/plans/V2-004/V2-004-00-plan-index.md`
- Authorization foundation: `docs/plans/V2-026/V2-026-00-plan-index.md`
- Route/client foundation: `docs/plans/V2-050/V2-050-00-plan-index.md`
- Authority guardrails: `docs/plans/V2-032/V2-032-00-plan-index.md`
- Consumer contracts: `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`, and `docs/specs/V2-024-universal-catalog-data-model.md`
- Historical reference only: `docs/plans/phase1-stock-import-catalog/V2-029-upload-worktree-plan.md`. Do not reuse its V2-048 flag dependency.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Phase 1 Stock Sheet And Product Image Upload.
- Foundation dependencies read: V2-004, V2-026, V2-050, V2-032, workflow map, and the V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004; extend `services/core/internal/db`, `internal/idempotency`, `internal/jobs`, and `internal/httpserver`.
- Foundation owner for auth/capability/audit: V2-026; use route capability metadata and existing authorization/audit enforcement without creating roles or middleware.
- Foundation owner for OpenAPI/generated clients: V2-050; use route records, OpenAPI generation, compatibility checks, and the existing TypeScript client only.
- Foundation owner for release evidence/gates: V2-001/V2-050 repo gates and production-readiness tooling.
- Forbidden or deferred specs considered: V2-048 is partial/non-default and is not a dependency. No live POS/ERP, local agent, Tally/ODBC, Frappe-family runtime, generic upload manager, public raw bucket, or customer-upload scope is allowed.
- Existing files/routes/gates extended: the V2-032 aggregate guardrail; V2-004 tenant, idempotency, audit, and worker helpers; V2-050 route records and contract gates.
- New foundation introduced: No. The storage and scanner interfaces are private to `internal/uploads` and serve only the two V2-029 kinds.

## Mandatory Completion And Review Protocol

- [ ] Every implementation slice uses `verification-before-completion` and records each command, exit code, summary, and artifact path.
- [ ] Plan 01 establishes one isolated V2-029 delivery worktree and the draft-PR branch. Plans 02 through 08 commit only their owned files to that same branch.
- [ ] A failed prerequisite, missing Postgres service, missing scanner configuration, unavailable object store, or missing independent approval is recorded as `blocked`, with the exact dependency named.
- [ ] V2-029 guards are upload-domain policy with the defaults in the spec. They do not use V2-048 rollout, experiment, SDK, or kill-switch surfaces.
- [ ] Guards never bypass RLS, tenant/store/outlet matching, capability checks, idempotency, audit, checksum verification, scan-clean requirements, or quarantine.
- [ ] Independent reviewers use the declared scope and return `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; a conditional verdict is a block.

## Draft PR Delivery Workflow

- [x] Plan 01 starts the delivery branch from the approved V2-029 planning commit, verifies its baseline, fixes the V2-032 gate issue, commits the repair, pushes the branch, and opens a draft PR to `main` titled `feat: implement V2-029 uploads`.
- [x] The draft PR body records that Plans 02 through 08 remain pending and links this plan index, the V2-029 spec, the V2-004/V2-026/V2-050 foundations, and the V2-032 repair evidence.
- [ ] Before starting each later plan, confirm the delivery worktree is on the draft PR head branch and that the PR is still open and targets `main`.
- [ ] After each later plan passes its scoped verification, commit only its owned files and push that same draft PR branch. Do not create a per-slice branch, a replacement PR, or an unrelated commit.
- [ ] Plan 09 records independent review on the same PR. Convert the PR from draft to ready only when the review verdict is `APPROVE_PRODUCTION_READY`; otherwise keep it draft with exact blockers.

## Execution Order

- [x] Execute `V2-029-01-v2-032-negative-test-guardrail-repair.md` first. It repairs the known baseline false positive without reducing detection of active forbidden behavior.
- [ ] Execute `V2-029-02-upload-schema-rls-queries.md` next. It establishes the only durable upload, variant, and guard-policy records.
- [ ] Execute `V2-029-03-upload-domain-policy-capabilities.md` after Plan 02. It supplies states, stable problems, guard decisions, and capability vocabulary for every later route and worker.
- [ ] Execute `V2-029-04-signed-upload-create-finalize-apis.md` after Plans 02 and 03.
- [ ] Execute `V2-029-05-scan-image-processing-workers.md` after Plan 04 defines and verifies the upload storage interface; it may proceed independently from contract-gate work once that interface and lifecycle transitions are stable.
- [ ] Execute `V2-029-06-safe-readiness-consumer-contracts.md` after Plans 04 and 05.
- [ ] Execute `V2-029-07-openapi-generated-client-contract-gates.md` after Plans 04 and 06 expose final route records and response models.
- [ ] Execute `V2-029-08-observability-privacy-rollback-evidence.md` after Plans 04 through 07 establish concrete metrics, safe payloads, and guard behavior.
- [ ] Execute `V2-029-09-independent-production-readiness-review.md` only after every preceding plan has fresh evidence and no material review finding remains.

## Parallel Ownership Boundaries

- [x] Plan 01 owns the V2-032 aggregate gate and its tests, plus creation of the single V2-029 delivery draft PR.
- [ ] Plan 02 owns migrations, sqlc queries, generated DB code, DB integration tests, and DB-gate assertions.
- [ ] Plan 03 owns `services/core/internal/uploads` pure domain policy and its unit tests.
- [ ] Plan 04 owns public upload transfer handlers and their route wiring.
- [ ] Plan 05 owns scanner, sheet-safety, image-processing, and worker files.
- [ ] Plan 06 owns internal readiness handlers and the V2-033/V2-025/V2-024-safe DTO boundary.
- [ ] Plan 07 owns contract snapshots, generated client output, and API-gate tests.
- [ ] Plan 08 owns upload observability, runbooks, rollback evidence, and observability-gate tests.
- [ ] Plan 09 is an independent review/evidence slice, not an implementation slice.

## Spec Coverage Matrix

| V2-029 area | Owning plan |
| --- | --- |
| Known V2-032 guardrail baseline failure | `V2-029-01-v2-032-negative-test-guardrail-repair.md` |
| Core data model, object/variant state persistence, RLS, scoped queries | `V2-029-02-upload-schema-rls-queries.md` |
| Kinds, stable problem codes, state machine, capabilities, domain guards | `V2-029-03-upload-domain-policy-capabilities.md` |
| Signed creation, object finalization, metadata read, cancellation | `V2-029-04-signed-upload-create-finalize-apis.md` |
| Malware result, sheet safety checks, image metadata stripping, variants, workers | `V2-029-05-scan-image-processing-workers.md` |
| Clean stock-sheet and image readiness handoff | `V2-029-06-safe-readiness-consumer-contracts.md` |
| Route metadata, OpenAPI, generated TypeScript client, contract compatibility | `V2-029-07-openapi-generated-client-contract-gates.md` |
| Metrics, logs, privacy, emergency pause, recovery, rollback, evidence | `V2-029-08-observability-privacy-rollback-evidence.md` |
| Definition of Done and independent production-readiness verdict | `V2-029-09-independent-production-readiness-review.md` |

## Current Delivery Status

- [x] Plan 01 completed on 2026-07-11 with evidence in `docs/release/production-readiness/v2-029/plan-01-verification.md`.
- [x] Single delivery draft PR opened: [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3).
- [ ] Plan-set repair checkpoint: close signed-transfer replay, provider/runtime wiring, route/capability registration, policy constants, evidence ownership, and final-verdict ordering gaps before Plan 02.
- [ ] Plans 02 through 09 remain pending.

## Final Verification For The Plan Set

```powershell
node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm db:migration:check --report json --spec V2-029
Push-Location services/core; go test ./internal/uploads ./internal/db ./internal/idempotency ./internal/jobs ./internal/httpserver -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-029
corepack pnpm api:generate --report json --spec V2-029
corepack pnpm api:check-drift --report json --spec V2-029
corepack pnpm api:compat --report json --spec V2-029
corepack pnpm repo:observability -- --spec V2-029 --report json
corepack pnpm repo:security -- --spec V2-029 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit
corepack pnpm production-readiness:pack -- --spec V2-029 --out docs/release/production-readiness/v2-029/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-029 --packet docs/release/production-readiness/v2-029/reviewer-packet.md --report json
```

## Acceptance Criteria

- [ ] Only `stock_sheet` and `product_image` exist as Phase 1 upload kinds.
- [ ] Every operational record and query is tenant/store/outlet scoped and protected by forced RLS.
- [ ] Raw object keys and signed transfer URLs are never persisted in public payloads, logs, events, metrics, support views, or consumer handoffs.
- [ ] V2-033 receives only finalized clean stock-sheet metadata; V2-025/V2-024 receive only finalized clean image variants and safe metadata.
- [ ] Failed, cancelled, quarantined, deleted, scan-pending, and wrong-scope uploads fail closed.
- [ ] New upload actions default off; emergency pause preserves safe metadata, recovery, audit, and already-published commerce behavior.
- [ ] The plan set adds no generic file manager, customer file submission, external stock authority, or unapproved AI-originated publishing scope.
