# V2-033 Import Kind Final Independent Bounded-Slice Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` for the final review checkpoint. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Decide independently whether the V2-033 current-spec `import_kind` compatibility slice is complete and safe to merge, while separately deciding whether the full parser is production ready.

**Architecture:** A read-only `codex-auto-review` reviewer at `xhigh` performs the final forensic code/evidence pass over Plans 22-31. A separate read-only Terra reviewer at `xhigh` owns source-authority adjudication and the permitted production-readiness verdict; the two verdict axes remain independent, so genuine protected pilot/staging gaps may coexist with `APPROVE_SLICE_SCOPE`.

**Tech Stack:** `codex-auto-review` (`xhigh`), GPT-5.6 Terra (`xhigh`), focused Go/Postgres/API/observability/security gates, `zapna-slice-review-verdict`.

---

## Required Inputs And Independence

- Active V2-029/V2-033 specs, workflow map, foundation guide, Plan 00, Plans 22-31, exact compatibility commit range, scoped diff, and fresh combined verification ledger.
- Every paired review must record `APPROVE_SLICE_SCOPE` with no unresolved P0-P2.
- Reviewers are independent of implementation and repair owners, remain read-only, and record exact model/effort/base/head.
- External/protected artifacts are inputs only when genuinely available; reviewers must not fabricate, downgrade, or replace them.

## Review Artifacts

- Coordinator records after both read-only reviews:
  `docs/release/production-readiness/v2-033/reviews/32-import-kind-final/review.md`,
  `finding-resolution.json`, `verification-commands.json`, and `verdict.json`.
- Coordinator generates/records:
  `docs/release/production-readiness/v2-033/reviewer-packet.md` and
  `production-readiness-verdict.json`.

## Final Review Tasks

- [ ] Verify Plans 22-31 executed in exact order with scoped commits and fresh paired reviews; no reviewed ancestor was rewritten, and any minimal ownership expansion is documented, verified, and independently reviewed.
- [ ] Run independent `codex-auto-review` `xhigh` across kind domain/template validation, immutable persistence/RLS, migration safety, exact worker revalidation, idempotency/concurrency/failure paths, downstream hashes/privacy, shared API/client output, fixtures, observability, and evidence verifiers.
- [ ] Run independent Terra `xhigh` for spec alignment, V2-029/V2-004/V2-026/V2-050 authority preservation, migration/source ownership, downstream V2-035/V2-025/V2-024 boundaries, blocker classification, and production readiness.
- [ ] Confirm kind originates only from V2-029 readiness; is exactly `stock_sheet | fresh_produce_sheet`; cannot be supplied by client/job/file heuristics; is immutable in Postgres; and is revalidated from both readiness and opened-source metadata.
- [ ] Confirm Plan 22 records ordinary MRP policy as conditional and fresh MRP
  policy as optional without deciding legal/commercial applicability, validates
  present recognized values, applies advisory whole-pack errors, and preserves
  unknown headers as downstream mapping evidence.
- [ ] Confirm parser/candidate/worker idempotency and downstream sample/handoff lineage cannot alias across kinds, retries/restarts retain kind, and all failure/interleaving paths expose no partial or cross-tenant rows.
- [ ] Confirm public/internal response contracts expose the same closed kind additively, create input remains kind-free, generated output has no drift, and no upload/storage/catalog/stock/approval/checkout authority was duplicated.
- [ ] Confirm metrics/fixtures/evidence are kind-aware, bounded, privacy-safe, and fail closed on every hostile mutation.
- [ ] Confirm the compatibility classifier requires Plans
  23/25/27/29/31 in their exact review groups, reads Plan 32 rather than stale
  Plan 21, preserves the default historical production mode, and treats every
  non-allowlisted code as a slice blocker.
- [ ] Confirm the entire compatibility diff contains no V2-048 dependency, no live ERP/POS scope, no adapter registry or certification, no local agent, no writeback, no object-store access, no AI direct publish, and no canonical catalog or stock writes.
- [ ] Report findings first. Reproduce or prove each P0-P2; route confirmed repairs to the owning implementation plan, rerun only affected focused verification plus the final combined checkpoint, and obtain fresh independent reviews.
- [ ] After both reviewers return, the coordinator transcribes their immutable
  outputs and the evidence ledger into the named artifacts without changing
  verdicts or presenting the recorder as a reviewer.

## Final Combined Cloud Verification

Run this combined compatibility checkpoint once at the final source head through `C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1 run -RemoteCommand`:

```powershell
if (!$env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required; focused integration tests must not skip' }
$env:ZAPNA_REQUIRE_INTEGRATION_DB = '1'
Push-Location services/core
go test ./internal/importparser ./internal/db ./internal/jobs ./internal/api ./internal/apiversioning ./internal/httpserver ./internal/observability ./cmd/core -run "Test.*V2033|Test.*ImportKind|Test.*ParseRun.*(Start|Worker|Summary|Rows|Sample|Handoff|Runtime|Replay|Retry)" -count=1
if ($LASTEXITCODE -ne 0) { $code = $LASTEXITCODE; Pop-Location; exit $code }
go test -tags=integration ./internal/importparser ./internal/db ./cmd/core -run "Test.*V2033.*(ImportKind|RLS|Migration)|Test.*ParseRun.*(Postgres|Atomic|Retry|Tenant|ExactRun|Summary|Sample|Handoff|Runtime)" -count=1
$code = $LASTEXITCODE
Pop-Location
if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:generate --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:lint --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:observability -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:security -- --spec V2-033 --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:spec --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:docs --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm production-readiness:pack -- --spec V2-033 --scope current-spec-compatibility --out docs/release/production-readiness/v2-033/reviewer-packet.md
exit $LASTEXITCODE
```

Expected: every repository-owned command exits `0`; integration tests run; generation has no drift; reports and packet bind the exact final head. Run local `git diff --check` and record exact exits, summaries, durations, source SHA, fixture/database identities in bounded form, artifact hashes/paths, and cleanup status.

## Separate Production-Readiness Classification

- [ ] Run the exact command below through `zapna-cloud-worker` only after the
  combined repository checkpoint and packet generation. Store stdout/stderr,
  exit code, report JSON, packet SHA-256, and exact source head under the Plan
  32 evidence directory.

```powershell
corepack pnpm repo:production-ready -- --spec V2-033 --scope current-spec-compatibility --packet docs/release/production-readiness/v2-033/reviewer-packet.md --report json
$readinessExit = $LASTEXITCODE
Write-Output "V2_033_PRODUCTION_READINESS_EXIT=$readinessExit"
exit $readinessExit
```

- [ ] Interpret this command only as classification. Exit `0` is allowed only
  with `APPROVE_PRODUCTION_READY`. A nonzero exit is acceptable for bounded
  merge only when the closed-schema report contains exclusively
  `V2-033-PILOT-CSV`, `V2-033-PILOT-XLSX`,
  `V2-033-V2-029-PRODUCTION-READINESS`,
  `V2-033-V2-004-ROLE-PROVISIONING`, `V2-033-ROLLBACK`, or the detached
  Plan-32 final-attestation condition bound solely to those codes. Any other
  failure is `BLOCK_SLICE_SCOPE`.
- [ ] At minimum, missing protected pilot stock/fresh runs, remaining V2-029 live certification, V2-004 protected role proof, trusted staging rollback, or detached independent-review attestation must keep production readiness blocked.
- [ ] If a repository-owned gate, implementation invariant, review, or evidence verifier is incomplete, record `BLOCK_SLICE_SCOPE` and repair it before merge.
- [ ] Production approval may be issued only by the independent Terra reviewer and only as exactly `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; conditional approval is blocking.

## Verdict Rules And Acceptance Criteria

- [ ] `slice_scope_verdict: APPROVE_SLICE_SCOPE` is permitted when Plans 22-31 are implemented, focused-verified, review-clean, and merge-safe, even while protected pilot/staging artifacts are unavailable.
- [ ] `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` must accompany that slice approval whenever any external/protected full-scope artifact is missing.
- [ ] No valid unresolved P0-P2 remains in the bounded repository compatibility slice.
- [ ] The final report lists commits/merge order, files by owner, verification, reviewers/findings/repairs, exact external blockers, and the required next queue step.
