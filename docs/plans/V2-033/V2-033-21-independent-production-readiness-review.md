# V2-033 Independent Production Readiness Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently decide whether the active V2-033 CSV/XLSX parser and
staging boundary is production ready for the tenant-isolated,
one-store-per-tenant Phase 1 scope.

**Architecture:** This review/evidence slice makes no feature changes. Independent Terra and Luna reviewers evaluate the active spec, the full draft PR, all paired slice reviews, fresh verification, pilot fixtures, V2-029 integration, security/privacy evidence, and trusted rollback drills before one allowed verdict is recorded.

**Tech Stack:** GPT-5.6 Terra/Luna (`xhigh`), `zapna-slice-review-verdict`, production-readiness and security gates.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Source Authority Rule

Judge only the active `docs/specs/V2-033...` Phase 1 scope. The supplemental comprehensive spec cannot add adapter/certification/live ERP scope or additional production prerequisites. If the plans and active spec differ, the spec wins and readiness blocks until the plan/implementation is corrected.

## Required Inputs

- Active V2-033 spec, workflow map, foundation guide, Plan 00, Plans 01-20, and full draft PR diff.
- Accepted V2-004/V2-026/V2-050 foundations and real V2-029 clean-readiness/byte-handle integration evidence.
- Scrubbed representative pilot CSV/XLSX with checksums, header inventory, exact oracle manifests, parser version, row counts, and safe error counts.
- Fresh DB/RLS, parser, XLSX security, idempotency/concurrency, worker atomicity, API/generated-client, forbidden-scope, observability, security, and rollback reports.
- Every paired review artifact with `APPROVE_SLICE_SCOPE` and no unresolved material finding.
- Trusted staging rollback drill and final checkout-bound reviewer packet.
- Detached signed external-evidence manifest for pilot CSV/XLSX, V2-029
  readiness, V2-004 role provisioning, and rollback artifacts, verified
  against the protected execution trust root.
- Detached signed independent-review attestation, verified with a separate
  protected review trust root and bound to the exact review, packet, checkout,
  reviewer subject, and implementation-owner subject.

## Files

- Create or update: `docs/release/production-readiness/v2-033/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-033/independent-review.md`
- Create: `docs/release/production-readiness/v2-033/production-readiness-verdict.json`
- Create or update: `docs/release/production-readiness/v2-033/verification-commands.json`

## Mandatory Skills And Independence

- [ ] Use `verification-before-completion`, `requesting-code-review`, `zapna-slice-review-verdict`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, and `zapna-paise-discipline`.
- [ ] Reviewers must be independent of implementation and repair agents. Terra and Luna reviewers are read-only and receive only specs/plans, diff, evidence, and declared scope.

## Tasks

- [ ] Verify Plans 01-20 are present in accepted reviewed history, every
  implementation capsule has the required independent review, and no repeated
  failure class remains without an executable invariant.
- [ ] Run a Terra `xhigh` full-system review for source precedence, architecture, data/authority flow, failure modes, rollback, operations, and declared-scope completeness.
- [ ] Run independent Luna `xhigh` reviews with bounded focuses: schema/RLS/raw access; parser/XLSX/resource safety; auth/idempotency/worker atomicity; contracts/privacy/forbidden scope; operations/rollback/evidence.
- [ ] Confirm clean CSV/XLSX become immutable staged rows with ordered source evidence, deterministic hashes, safe candidates, exact counts, and no partial visibility.
- [ ] Confirm unsafe encoding/structure, hidden sheets, formulas, macros, external links, limits, upload drift, wrong scope, disabled guards, audit failure, and emergency stop all fail closed before handoff.
- [ ] Confirm V2-035 receives scrubbed samples and V2-025 receives staged refs/safe candidates only; uploads, rows, samples, AI suggestions, and handoffs cannot publish or become checkout authority.
- [ ] Confirm raw values require the exact elevated path and never appear in logs, telemetry, examples, support output, review artifacts, or default APIs.
- [ ] Confirm the implementation contains no retired adapter registry/certification, Tally/Marg/InfoShoppe, V2-048 dependency, `erp_import.*`, live POS/ERP, ODBC, local agent, writeback, forbidden formats, Frappe-family runtime, AI direct publish, or catalog/stock apply behavior.
- [ ] Re-run the full Plan 00 verification set in the same review cycle and bind the reviewer packet to the exact PR head SHA. Missing/failed commands, pilot fixtures, V2-029 integration, real Postgres, trusted staging rollback, or review evidence require a blocking verdict.
- [ ] Record exactly one verdict: `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`. Conditional approval is `BLOCK_NOT_PRODUCTION_READY`; list exact blocker class, owner, evidence, and unblock condition.
- [ ] If approved, mark the existing PR ready for human merge review. If blocked, keep it draft. Do not self-approve or auto-merge.

## Verification

```powershell
Push-Location services/core; go test ./internal/importparser ./internal/db ./internal/jobs ./internal/api ./internal/httpserver -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-033
corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json
corepack pnpm api:lint --report json --spec V2-033
corepack pnpm api:check-drift --report json --spec V2-033
corepack pnpm api:compat --report json --spec V2-033
corepack pnpm repo:observability -- --spec V2-033 --report json
corepack pnpm repo:security -- --spec V2-033 --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:test:unit --report json
corepack pnpm launch:smoke -- --spec V2-033 --window v2-033-staging-candidate-001 --env staging --mode parser-rollback --actor-role role:sre_oncall --request-id req_v2_033_rollback_001
corepack pnpm production-readiness:pack -- --spec V2-033 --out docs/release/production-readiness/v2-033/reviewer-packet.md
corepack pnpm repo:production-ready -- --spec V2-033 --packet docs/release/production-readiness/v2-033/reviewer-packet.md --report json
```

## Acceptance Criteria

- [ ] The final review is independent, findings-first, production-focused, and bounded to the active V2-033 scope.
- [ ] Every required command has fresh exit-code evidence and every external/staging prerequisite is real rather than self-attested.
- [ ] The packet proves tenant isolation, idempotency, deterministic parsing, XLSX safety, raw-value privacy, atomic staging, safe handoffs, disable/rollback behavior, and forbidden-scope absence.
- [ ] The verdict is exactly one permitted value and the draft PR state matches it.
