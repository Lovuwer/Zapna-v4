# V2-024 Catalog-Kind And Primary-Image Evidence And Final Review Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`, `verification-before-completion`, and `zapna-slice-review-verdict` to execute this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Produce consolidated live evidence and independent verdicts for the complete V2-024 catalog-kind/primary-image compatibility candidate.

**Architecture:** One immutable candidate runs the unavoidable combined
database, Go, API, generated-client, security, docs/spec, rollback, and release
gates. Independent `codex-auto-review` and Terra reviewers assess that exact
candidate; external staging or broader V2-024 readiness gaps are recorded
separately and do not invalidate a safe bounded-slice merge.

**Tech Stack:** Zapna cloud worker, PostgreSQL 16.8, Go 1.26.4, pnpm repo gates, Git evidence, independent review artifacts.

---

## Prerequisites And Candidate Binding

- Plans 10-12 are committed in order and independently review-clean.
- Their exact combined head is the base for the Plan 13 gate checkpoint. After
  Task 2 commits and independently reviews that checkpoint, freeze the resulting
  source head as the immutable evidence candidate.
- The migration identifier has been rescanned immediately before the run and
  is collision-free/unapplied outside the disposable test database.
- All builds, tests, migrations, generation, and diagnostics run through
  `zapna-cloud-worker`; local work is Git/source inspection and
  `git diff --check` only.

## Owned Evidence Paths

- Modify: `scripts/repo/db-gate.ts` for the exact new V2-024 checks/codes
- Modify: `scripts/repo/db-gate.test.mjs`
- Modify: `scripts/repo/production-readiness-evidence.ts` for the expected
  V2-024 inventory and required-command constant
- Modify: `scripts/repo/production-readiness-gate.ts` for the exact required
  V2-024 gate/check-code inventory
- Modify: `scripts/repo/production-readiness.test.mjs`
- Modify: `docs/release/production-readiness/v2-024/evidence/verification-commands.json`
- Modify: `docs/release/production-readiness/v2-024/reviewer-packet.md`
- Create: `docs/release/production-readiness/v2-024/reviews/13-catalog-kind-primary-image-final/review.md`
- Create: `docs/release/production-readiness/v2-024/reviews/13-catalog-kind-primary-image-final/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-024/reviews/13-catalog-kind-primary-image-final/verification-commands.json`
- Create: `docs/release/production-readiness/v2-024/reviews/13-catalog-kind-primary-image-final/verdict.json`
- Modify: `docs/release/production-readiness/v2-024/production-readiness-verdict.json`

## Required Evidence Matrix

- Migration: exact identifier/checksum, conservative backfill, no defaults,
  closed checks, orderability implication, expand-only Down, predecessor
  immutability, mixed old/new binary behavior.
- Isolation/security: forced RLS, no-context denial, cross-tenant/store/outlet
  denial for catalog and V2-029 readiness, bounded errors, no existence leak.
- Product behavior: both kinds, all image states, optional fresh MRP, pending/
  blocked non-orderability, current readiness on publish/read/snapshot/unhide.
- Idempotency/failure: identical stored-response replay, conflicting replay,
  omission rejected before idempotency, identical explicit canonical replay,
  conflicting explicit replay, batch rollback, crash/retry,
  exact-response completion in the same `coredb.Tx`, zero ledger for
  pre-write/ordinary-completion/rolled-back failure, and idempotent CAS
  reclassification of the same applied ledger only for a proved ambiguous
  commit/post-commit evidence failure, with bounded recovery to the single
  applied terminal state and stable versions.
- Hashes/audit/privacy: new facts bind request/publication/snapshot hashes and
  audit; no raw uploads, variants, object keys, signed URLs, prompts, PII, or
  secrets.
- Contracts: exact existing operations, closed enums, required persisted and
  response facts, independently adjudicated request requiredness,
  deterministic generated client, old-client proof, separate header/body
  consumer inventories, header migration evidence, body-request migration/
  defaulting proof, compatibility classification, and no combined-exception
  bypass.
- Rollout: all old catalog routes deny before DDL; headerless instances,
  connections, in-flight work, and queued publish work drain to zero before
  the header-only baseline is accepted; legacy-body work drains separately
  before the body cutover; migration runs only then; Plan 12 deploys disabled;
  and routes are re-enabled in recorded dependency order without stale-row/
  DB-error exposure.
- Rollback: guards disable new entry points; rows, ledgers, audit, idempotency,
  and additive schema remain; destructive Down is impossible.
- Forbidden scope: no V2-035, V2-048, V2-066 production implementation, live
  POS/ERP, alternate catalog/stock, alternate upload/image service, or AI
  publication authority.

## Tasks

### Task 1: Create disposable live environment

- [ ] Start/reuse the authorized cloud worker and resolve an exact disposable
  PostgreSQL container/database/role set created only from committed
  migrations and fixtures.
- [ ] Prove resources are test-only before recreation. Record exact container,
  database, role, and volume names; never remove VM, disk, caches, production,
  unknown, or user-authored state.
- [ ] Apply the full migration head with the one-shot migrator and run
  application checks with `NOBYPASSRLS` runtime/raw/maintenance identities.

### Task 2: Bind final gates and freeze the candidate

- [ ] Extend `db-gate.ts` and its mutation tests with stable codes
  `DRIFT-DB-V2-024-CATALOG-KIND`,
  `DRIFT-DB-V2-024-PRIMARY-IMAGE-STATE`,
  `DRIFT-DB-V2-024-ORDERABILITY-IMPLICATION`,
  `DRIFT-DB-V2-024-CONSERVATIVE-BACKFILL`,
  `DRIFT-DB-V2-024-COMPATIBILITY-MIGRATION-INVENTORY`,
  `DRIFT-DB-V2-024-PREDECESSOR-IMMUTABLE`,
  `DRIFT-DB-V2-024-LEDGER-FANOUT-COUNT`, and
  `DRIFT-DB-V2-024-EXPAND-ONLY-DOWN`. Give each code one
  passing real-source assertion and source-changing negative mutations for its
  exact column/check/backfill/count/Down contract.
- [ ] Update the exact required V2-024 gate/check-code inventory in
  `production-readiness-gate.ts`, its fixture inventory in
  `production-readiness.test.mjs`, and
  `REQUIRED_V2_024_VERIFICATION_COMMANDS` in
  `production-readiness-evidence.ts`; add tests that fail for a missing,
  duplicate, reordered, misspelled, or unexpected V2-024 command/check code.
  The command list below mirrors that accepted source and is not a second
  editable authority.
- [ ] Run focused DB-gate and production-readiness tests, commit as
  `test(v2-024): bind compatibility readiness gates`, and obtain independent
  `codex-auto-review`/Terra review. Repair valid P0-P2 findings before freezing
  this commit as the immutable evidence candidate.

### Task 3: Disabled rollout, rollback, and mixed-version drill

- [ ] Re-verify the already accepted header-only and body cutover evidence,
  including its exact Git/OpenAPI bindings, complete staging and production
  attestations, zero unknown callers, and zero drain counters. This task never
  first supplies a prerequisite required to construct Plan 12B.
- [ ] Recreate a pre-compatibility test DB and start the old deployment only
  against that old schema. Disable every catalog/ordering guard and prove the
  established denial on category/list/detail/publish/snapshot/visibility
  before DDL; stale rows, SQL errors, and partial success are failures.
- [ ] Drain the old deployment to zero headerless instances, active
  connections, in-flight publish work, and queued publish work; bind proof to
  the exact header-only source SHA and service OpenAPI blob. Accept the header
  migration independently. Then drain legacy-body callers/work, apply the
  additive migration with no old binary connected, and prove conservative
  pending/non-orderable backfill; never serve or mutate through the old
  artifact after DDL.
- [ ] Deploy the combined Plan 11+12 binary against the expanded schema while
  every guard remains disabled. Prove startup fails closed without the V2-029
  resolver or the V2-004 same-transaction stored-response completion
  authority; then prove healthy injection and guarded-route denials. Prove
  omitted or blank body members fail before idempotency begins and that no
  omission-normalizing canonicalizer or old-request equivalence exists.
- [ ] Re-enable in order: published reads, operator visibility, publish apply
  only after consumer-cutover/default proof, and ordering last. At each step
  prove health, bounded errors, current readiness, and no stale row.
- [ ] Publish packaged/fresh rows, then disable catalog guards and prove
  safe-stop with preserved rows, ledgers, audit, idempotency, and repair state.
- [ ] Invoke migration Down and prove exact
  `v2_024_catalog_compatibility_expand_only` before mutation.
- [ ] Re-enable only inside the disposable environment and prove recovery does
  not infer ready or change versions/hashes on identical replay.
- [ ] Race publish with visibility mutation and prove the shared lock order
  serializes before-hash observation and sibling fan-out without deadlock or
  lost update. Prove approved input counts remain distinct from unique sibling
  fan-out counts.

### Task 4: Run one combined final checkpoint

- [ ] Read `REQUIRED_V2_024_VERIFICATION_COMMANDS` directly from
  `scripts/repo/production-readiness-evidence.ts` at the candidate SHA and run
  every entry byte-for-byte in array order. Record source SHA, command,
  environment classification, exit, summary, duration, and output path in a
  candidate-bound ledger.
- [ ] A required command that does not run is a blocker, not a pass.
- [ ] A nonzero inherited or newly introduced failure remains a recorded
  blocker; it is never converted into a pass by attribution.
- [ ] Do not run unrelated full repository suites or repeat an expensive gate
  merely for formatting.

### Task 5: Produce packet and independent reviews

- [ ] Generate the V2-024 packet from the exact candidate and bind every
  artifact by SHA-256.
- [ ] Dispatch read-only `codex-auto-review` at `xhigh` for forensic code,
  migration, RLS, idempotency, concurrency, failure, tests, privacy, hashes,
  generated artifacts, and evidence.
- [ ] Dispatch read-only Terra at `xhigh` concurrently for spec alignment,
  V2-024/V2-029/V2-025/V2-050 authority, migration/mixed-version/rollback
  safety, finding adjudication, and production readiness.
- [ ] Reviewers list findings before conclusions and cannot edit or approve
  their own work.

### Task 6: Repair loop and verdict

- [ ] Reproduce or prove each proposed P0-P2 before repair. Record rejected
  findings with evidence.
- [ ] Repair every confirmed P0-P2 in the owning checkpoint, rerun affected
  focused gates, create a new immutable candidate, and repeat both affected
  reviews.
- [ ] Record P3 observations without blocking.
- [ ] Final slice verdict must be exactly `APPROVE_SLICE_SCOPE` or
  `BLOCK_SLICE_SCOPE`.
- [ ] Terra records exactly `APPROVE_PRODUCTION_READY` or
  `BLOCK_NOT_PRODUCTION_READY`. Missing external staging evidence may keep the
  full readiness verdict blocked while the bounded compatibility slice is
  approved and mergeable.

### Task 7: Commit evidence and clean resources

- [ ] Commit evidence/reviews as
  `docs(v2-024): record catalog image compatibility review`.
- [ ] Remove only the exact disposable test container/database/volume created
  here and prove zero matching resources remain.
- [ ] Stop the cloud worker and prove final status `TERMINATED`.

## Exact Combined Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/catalog ./internal/db ./internal/uploads ./internal/httpserver ./internal/api ./cmd/core -run "Test.*(V2024|Catalog|PrimaryImage|CatalogKind|ImageReadiness|Publish|Snapshot|Visibility|RLS)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db ./internal/catalog ./internal/uploads -run "Test.*(V2024CatalogKindImageState|CatalogImageReadiness|CatalogRLS)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

The two Go commands above are plan-specific live integration
evidence. After them, execute the constant-backed command array exactly as
listed below, with no additions, removals, reordering, or spelling changes:

```powershell
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs --test-name-pattern "V2-024"
node --experimental-strip-types --test scripts/repo/db-gate.test.mjs --test-name-pattern "V2-024"
node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs --test-name-pattern "V2-024"
corepack pnpm api:generate --report json --spec V2-024
corepack pnpm api:lint --report json --spec V2-024
corepack pnpm api:check-drift --report json --spec V2-024
corepack pnpm api:compat --report json --spec V2-024
corepack pnpm db:migration:check --report json --spec V2-024
corepack pnpm repo:observability -- --spec V2-024 --report json
corepack pnpm repo:security -- --spec V2-024 --report json
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
corepack pnpm production-readiness:pack -- --spec V2-024 --out docs/release/production-readiness/v2-024/reviewer-packet.md
```

Run these additional queue-level documentation/readiness checks after the
constant-backed array; they do not replace any required entry:

```powershell
corepack pnpm repo:spec --report json
corepack pnpm repo:docs --report json
corepack pnpm repo:production-ready -- --spec V2-024 --packet docs/release/production-readiness/v2-024/reviewer-packet.md --report json
```

Local deterministic checks:

```powershell
git diff --check
git diff -- services/core/migrations/202607090024_v2_024_catalog_core.sql services/core/migrations/202607100029_v2_029_uploads.sql
```

The predecessor migration diff must be empty.

## Acceptance Criteria

- [ ] Every required command has fresh machine-readable evidence or an exact
  blocker; no missing command is reported as passed.
- [ ] No valid P0-P2 remains after fresh independent review.
- [ ] The bounded slice verdict and full production-readiness verdict are
  separately recorded and evidence-bound.
- [ ] Disposable resources are removed and the worker is `TERMINATED`.
- [ ] Review-clean commits are ready to merge in unsquashed Plan 10-13 order.
