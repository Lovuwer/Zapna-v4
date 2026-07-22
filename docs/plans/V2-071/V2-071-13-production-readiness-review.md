# V2-071 Independent Production Readiness Review Plan

> **Reviewer mode:** Independent GPT-5.6 Luna, reasoning `xhigh`, read-only. The implementation agents and prior slice reviewers cannot self-approve this gate.

**Goal:** Return the sole final verdict for the declared V2-071 scope after every implementation/review pair and operational gate has completed.

**Allowed verdicts only:**

```text
APPROVE_PRODUCTION_READY
BLOCK_NOT_PRODUCTION_READY
```

Conditional approval is `BLOCK_NOT_PRODUCTION_READY`. This plan creates review evidence; it does not mutate production.

## Entry Gates

- [ ] Plans 02, 04, 06, 08, 10, and 12 each record `APPROVE_SLICE_SCOPE` with no valid P0-P2.
- [ ] Product, V2-068 transaction, contract, and runtime commits are merged in the candidate commit.
- [ ] The packet records both immutable `reviewed_checkout_sha` and final `candidate_sha`; the former is an ancestor, all commands ran against it, and their intervening diff contains only hashed immutable evidence/review artifacts.
- [ ] No dependency is sourced from an unmerged worktree.
- [ ] Migration collision scan, clean up/down/up, RLS runtime-role proof, unit/integration/race, API generation/drift/compatibility, security, observability, typecheck, unit suite, staging last-capacity, and rollback drill evidence is fresh.
- [ ] Owners, release window, rollback authority, dashboards/alerts, and incident escalation are named.

Missing entry evidence yields `BLOCK_NOT_PRODUCTION_READY`; do not infer a pass from local tests.

## Required Skills And Review Surfaces

Use `zapna-slice-review-verdict`, `code-review`, `codebase-design`, `golang-database`, `golang-concurrency`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `verification-before-completion`, and `review-failure-invariants` if a class repeats.

Review against AGENTS, active V2-071, foundation guide, architecture-hardening reservations, Plan 00/all numbered plans, candidate diff from fixed merge base, review history, and raw evidence rather than summaries.

## Comprehensive Review

- [ ] **Spec/scope:** single outlet, delivery/optional pickup, two-hour Kolkata today/tomorrow windows, cutoff/preorder/picking release, no holds/deferred scope.
- [ ] **Authority:** V2-068 alone writes booking/counters inside order root; V2-003 legality and V2-014 serviceability are reused; no duplicate client/model/ledger/transaction/runtime authority.
- [ ] **Data/RLS:** four tables, single reserved migration, forced RLS, tenant/outlet composite boundaries, immutable snapshots, counter constraints, safe future versions.
- [ ] **Concurrency:** mandated lock order, after-lock server checks, last-capacity linearizability, exact idempotency replay, exact-once release, rollback and retry evidence.
- [ ] **API/security/privacy:** five routes, capabilities/object auth/rates/problems/guards, no body-trusted scope/hold route/PII/raw key, generated clients canonical and compatible.
- [ ] **Failure/operations:** local disable behavior, accepted-booking release/recovery, audit atomicity, bounded metrics, actionable alerts/runbook, rollback ownership and staging transcript.
- [ ] **Release hygiene:** no worktree collisions, placeholders, unexplained skips, generated drift, unrelated edits, or unreviewed P0-P2.

## Fresh Verification

Run the full command block in Plan 00 on the exact candidate commit, plus:

```powershell
corepack pnpm repo:docs --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:spec --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm db:migration:check --report json --spec V2-071
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm production-readiness:pack -- --spec V2-071 --out docs/release/production-readiness/v2-071/reviewer-packet.md
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm repo:production-ready -- --spec V2-071 --packet docs/release/production-readiness/v2-071/reviewer-packet.md --report json
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git status --short
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Expected: every applicable command exits `0`, the packet is complete and specific to V2-071, diff check is clean, and status contains only deliberate review artifacts. `repo:release-dry-run --spec V2-071` must not be used until its registry demonstrably supports V2-071; current fallback to V2-001 would be false evidence.

## Reviewer Packet And Verdict

- [ ] Write `docs/release/production-readiness/v2-071/reviewer-packet.md` with candidate commit, merge base, scope, owning foundations/forbidden dependencies, files/migration, commands/exit codes/report paths, dashboards/alerts, runbook/drill, review links, open risks, owners, and rollback.
- [ ] Write independent review under `docs/release/production-readiness/v2-071/reviews/` and machine-readable verdict using the repository's existing schema.
- [ ] Findings appear first with P0-P3, file/artifact, evidence, failure class, required invariant, owner, and blocker classification.
- [ ] If any valid P0-P2 or missing required evidence exists, emit `BLOCK_NOT_PRODUCTION_READY`, return it to the owning plan, require TDD/drill repair plus full re-verification and a fresh independent review.
- [ ] Emit `APPROVE_PRODUCTION_READY` only when no condition remains and the declared scope is safe to merge and operate.

## Acceptance Criteria

- [ ] The verdict is independent, unconditional, and one of the two allowed strings.
- [ ] It is tied to the exact candidate commit and fresh raw evidence.
- [ ] Every security, privacy, transaction, RLS, rollback, observability, release, and ownership requirement is decided explicitly.
- [ ] A block names the exact owner and re-entry evidence; an approval contains no deferred condition.
