# V2-029 Independent Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently determine whether V2-029 is production ready for its declared one-supermarket stock-sheet and product-image upload scope.

**Architecture:** This is a review/evidence slice, not feature implementation. An independent reviewer evaluates the spec, all nine prior plans, code diff, verification ledger, security/privacy evidence, scanner/outage and rollback drills, dependency contracts, and prohibited-scope checks before recording exactly one verdict.

**Tech Stack:** Existing production-readiness tooling, repository gates, independent GPT-5.6 Luna review, and `zapna-slice-review-verdict`.

---

## Source Inputs

- Primary spec: `docs/specs/V2-029-upload-service.md`
- Plan index: `docs/plans/V2-029/V2-029-00-plan-index.md`
- Implementation plans: `V2-029-01-v2-032-negative-test-guardrail-repair.md` through `V2-029-08-observability-privacy-rollback-evidence.md`
- Reviewer packet: `docs/release/production-readiness/v2-029/reviewer-packet.md`
- Required foundations: V2-004, V2-026, V2-050, V2-032.

## Mandatory Worker Skills

- [ ] Use `verification-before-completion`.
- [ ] Use `requesting-code-review` for independent implementation findings.
- [ ] Use `zapna-slice-review-verdict` for the final verdict.
- [ ] Use `zapna-with-tenant`, `zapna-idempotency-pattern`, and `zapna-pii-scrubber-india` when evaluating scope, replay, audit, and evidence.

## Owned Files And Directories

- Create or modify: `docs/release/production-readiness/v2-029/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-029/independent-review.md`
- Create: `docs/release/production-readiness/v2-029/production-readiness-verdict.json`
- Create: `docs/release/production-readiness/v2-029/verification-commands.json`

## Draft PR Continuity

- [ ] Review the same V2-029 draft PR created by Plan 01; do not create a review-only PR.
- [ ] Keep it draft if the verdict is `BLOCK_NOT_PRODUCTION_READY`. Convert it to ready only after the independent verdict is `APPROVE_PRODUCTION_READY`.

## Tasks

- [ ] Confirm Plan 01 has fresh test-first evidence that the aggregate V2-032 baseline repair passes and still rejects active forbidden claims.
- [ ] Confirm schema evidence proves the two permitted kinds, tenant/store/outlet scope, forced RLS, sealed storage references, constrained states, guard defaults, and image-variant lineage.
- [ ] Confirm API evidence proves creation/finalization/read/cancel and readiness contracts, idempotency, capability enforcement, internal route versioning, stable errors, generated-client drift checks, and safe examples.
- [ ] Confirm worker evidence proves tenant is reloaded from source, scanner outage fails closed, infected objects quarantine, unsafe sheets do not enter parsing, image metadata is stripped, and retries preserve idempotency/audit semantics.
- [ ] Confirm readiness evidence proves V2-033, V2-025, and V2-024 receive only safe clean DTOs and cannot use V2-029 to approve, publish, or establish checkout authority.
- [ ] Confirm observability and privacy evidence proves no raw objects, rows, scanner responses, transfer URLs, keys, EXIF, customer data, or high-cardinality upload labels appear in logs, metrics, traces, fixtures, runbooks, or review artifacts.
- [ ] Confirm emergency-pause and rollback evidence preserves recovery/audit/quarantine metadata while stopping new unsafe creation/finalization/public-variant behavior.
- [ ] Confirm no generic file manager, public raw bucket, customer upload, external stock authority, live POS/ERP integration, local-agent path, or unapproved AI-originated publishing behavior was added.
- [ ] Re-run the final verification command set from Plan 00, or attach a fresh artifact for every command in the same review cycle.
- [ ] Record exactly one `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` verdict. Any missing scanner, object-store, RLS, staging-drill, review, or evidence prerequisite requires the blocking verdict.

## Verification Commands

```powershell
corepack pnpm production-readiness:pack -- --spec V2-029 --out docs/release/production-readiness/v2-029/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-029 --packet docs/release/production-readiness/v2-029/reviewer-packet.md --report json
```

## Acceptance Criteria

- [ ] The final reviewer is independent from the implementation agent.
- [ ] The review covers security, privacy, tenant isolation, idempotency, ownership, failure behavior, operations, rollback, and forbidden scope.
- [ ] The verdict is one of the two permitted values and contains exact blockers when it is not approved.
- [ ] Production readiness is assessed only for the declared V2-029 Phase 1 upload scope.
