# V2-039 Phase 1 Commercial Configuration Plan Index

> **For agentic workers:** REQUIRED SUB-SKILL: use `executing-plans` or
> `subagent-driven-development`, `using-git-worktrees`,
> `ponytail:ponytail` at `full`, `codebase-design`, the technology skills named
> by the executing plan, and `verification-before-completion`.
>
> **Planning status:** complete implementation plan only. Nothing in this plan
> set is implemented or production ready by virtue of these documents.

**Goal:** Deliver the three outlet commercial configuration facts, their sole
V2-039-owned persistence and concurrency seam, a current-facts reader, and
bounded handoffs to the V2-068 quote/admission owner and V2-013 operator
adapter.

**Architecture:** `services/core/internal/commercialconfig` is the one deep
module. It reuses `catalog.Paise`, `tenantscope.Scope`, `db.WithTenant`, the
merged V2-004 migration authority, and forced-RLS patterns already present.
V2-068 consumes the module inside its own transaction; it owns no V2-039 table,
migration, query, insert, or lock implementation.

**Tech Stack:** Go 1.26.4, PostgreSQL 16.8, pgx v5, Goose v3, V2-004 forced RLS
and migration authority, Node.js 22.16.0, pnpm 10.12.1.

---

## 1. Authority and rebaseline

- **Current base:** `543c5293782019d5ac2e238b01abbb8c7bdca6b8`.
- **Existing planning source only:**
  `23bcde6e3ce76e1c5745bf7043887fd696750e26`. Do not merge its stale branch.
- **Owning specification:**
  `docs/specs/V2-039-store-promotions-and-coupons.md`.
- **Coordinator authority:** `docs/plans/phase1-execution-program.md` at the
  current base.
- **Merged V2-004 authority:** accepted amendment SHA-256
  `76813de345a787e6637aa928b41aecd1d5efb933ed5e09c38b2dbf564dacee70`,
  authority contract `4ba7ab7c65322eaa1195d7ff984de044145df5ef`,
  reviewed source candidate
  `4849ad2d54fb1094d0088172fddad3ee500e560f`, review head
  `dc08ad27b8e0082734c80a9a25bf02dd788af540`, and merge commit
  `09cd8fb0b5edb095210bbb298fc48009676556cb`.
- **V2-068 boundary:** V2-068 is the sole cart, quote, Atomic Order Admission,
  and order-root transaction authority. It snapshots and consumes V2-039 facts.
- **V2-013 boundary:** V2-013 is a later HTTP/UI adapter. It does not own
  commercial facts, rows, version allocation, SQL, or locking.

The V2-039 specification phrase “V2-068-owned at runtime” means V2-068 owns the
runtime quote/admission decision. It does not transfer the facts, table,
migration, persistence, reader, writer, or commercial lock to V2-068. This
interpretation is required by the coordinator’s newer explicit ownership rule:
V2-039 alone owns the three facts and their persistence.

## 2. Scope and invariants

One immutable revision is scoped by canonical
`(tenant_id, store_id, outlet_id)` and has a positive monotonically increasing
`version`.

| Fact | Go/database representation | Invariant |
| --- | --- | --- |
| `minimum_order_subtotal_paise` | `catalog.Paise` / `BIGINT` | `> 0` |
| `delivery_fee_paise` | `catalog.Paise` / `BIGINT` | `>= 0` |
| `free_delivery_subtotal_threshold_paise` | `catalog.Paise` / `BIGINT` | `>= minimum_order_subtotal_paise` |

Additional invariants:

- all money remains signed integer paise; floats and conversions are forbidden;
- a current read returns the greatest `version` for the exact scope;
- no row means `commercial_configuration_not_found`; there is no default,
  seed, tenant/outlet fallback, cache, or stale read;
- prior revisions are immutable;
- one V2-039-owned transaction-scoped advisory lock serializes activation with
  V2-068 quote/admission reads for the exact scope;
- V2-068 owns minimum/fee/pickup calculations and persists the applied version;
  V2-039 contains no quote calculator.

This plan creates no coupon, promotion, discount, campaign, membership,
loyalty, referral, wallet, tip, handling fee, surge, personalized pricing,
hold, redemption, worker, public route, UI, or generated client.
It also creates no scheduled/future activation: accepted changes take effect
at their transaction’s database `statement_timestamp()`.

## 3. Foundation usage evidence

- Owning product/spec slice: V2-039 commercial configuration.
- API/runtime/RLS/idempotency/audit foundation: V2-004.
- Auth/capability/audit foundation: V2-026.
- OpenAPI/generated clients: V2-050, reserved for a later serialized contract
  lane and not edited by Plans 01–10.
- Release evidence/tooling: V2-001.
- Existing code extended: `catalog.Paise`, `tenantscope.Scope`,
  `db.WithTenant`, `db.Tx`, `testsupport/integrationdb`, and V2-071’s immutable
  version/forced-RLS patterns.
- Forbidden/deferred: V2-048 and every promotion/coupon surface.
- New foundation introduced: No.

Current implementation facts at the base:

- `services/core/internal/catalog/types.go` defines `type Paise int64`;
- `services/core/internal/tenantscope/scope.go` provides
  `Scope.CanonicalUUIDs`;
- `services/core/internal/db/tenant_context.go` provides `db.WithTenant`,
  `db.Beginner`, and `db.Tx`;
- `services/core/internal/testsupport/integrationdb/postgres.go` provides the
  dedicated authority-cluster fixture seam;
- main has no `services/core/internal/commercialconfig` package or V2-039
  migration;
- main has no `orderroot`; V2-068 histories are branch-only evidence;
- the V2-013 dashboard remains a scaffold and has no accepted V2-039 route or
  capability contract.

## 4. Exact ownership map

| Order | Plan | Owned implementation paths | Exit |
| --- | --- | --- | --- |
| 01 | [Commercial facts and fixture](V2-039-01-commercial-facts-and-fixture.md) | `services/core/internal/commercialconfig/{doc.go,facts.go,facts_test.go,fixture_test.go,testdata/**}` | focused facts checks pass |
| 02 | [Facts review](V2-039-02-commercial-facts-review.md) | read-only | no valid P0–P2 |
| 03 | [Persistence and RLS](V2-039-03-commercial-persistence-and-rls.md) | migration `202607230039`, V2-039 migration tests, and the minimal test-only `integrationdb.OpenMigratedHead` extension | authority-backed schema/RLS checks pass |
| 04 | [Persistence review](V2-039-04-commercial-persistence-review.md) | read-only | no valid P0–P2 |
| 05 | [Current reader and lock](V2-039-05-current-facts-reader.md) | `commercialconfig` reader/lock files plus the integration-tagged V2-039 consumer seeder | reader, lock, seed, isolation, failure checks pass |
| 06 | [Reader/lock review](V2-039-06-current-facts-reader-review.md) | read-only | no valid P0–P2 |
| 07 | [V2-068 handoff](V2-039-07-v2-068-quote-admission-integration.md) | no V2-039 code; requirements for the separately reconciled V2-068 plan owner | V2-068 removes duplicate ownership and consumes V2-039 |
| 08 | [V2-068 integration review](V2-039-08-v2-068-integration-review.md) | read-only criteria routed to V2-068 | no valid P0–P2 |
| 09 | [Operator activation command](V2-039-09-v2-013-mutation-adapter.md) | `commercialconfig/activation*` files only | accepted V2-013/V2-026 adapter contract and focused checks |
| 10 | [Activation review](V2-039-10-v2-013-mutation-review.md) | read-only | no valid P0–P2 |

Plans 01–06 and 09 own V2-039 implementation. Plans 07–08 are a mandatory
consumer handoff and review contract; they authorize no edit in this worktree
or in `docs/plans/V2-068/**`.

## 5. Exact execution order

```text
01 -> 02 -> 03 -> 04 -> 05 -> 06
                         |
                         +-> 07 -> 08   (after current V2-068 Plans 01–04 are
                         |              reconciled; executes in Wave 5)
                         |
                         +-> 09 -> 10   (after an accepted V2-013/V2-026
                                        operator adapter contract; Wave 9)
```

The coordinator may start Plan 09 after Plan 06 without waiting for V2-068 if
the accepted V2-013/V2-026 prerequisites already exist; Plans 07 and 09 own
disjoint files. Merge order for the program remains:

1. Plans 01/02 in Wave 2;
2. Plans 03/04 and 05/06 in Wave 3, with V2-039 merged before V2-068 schema
   reconciliation;
3. V2-068’s reconciled schema base in Wave 4, with all duplicate V2-039 table,
   migration, query, and lock ownership removed;
4. Plan 07 requirements inside V2-068’s Wave 5 quote/admission work, followed
   by Plan 08 review;
5. Plan 09’s V2-039 activation command in the later V2-013 adapter lane,
   followed by Plan 10 review;
6. shared route/OpenAPI/generated-client/runtime wiring only in the serialized
   Wave 7/9 integration lanes owned outside this plan set.

## 6. Migration and lock reservations

Reserved migration:

`services/core/migrations/202607230039_v2_039_commercial_configuration.sql`

Immediately before Plan 03 implementation and again before merge:

- scan `git log --all`, every registered worktree, and the integration
  baseline for `202607230039` and the exact filename;
- audit persistent/shared/CI/staging/deployable Goose state;
- stop on any collision or evidence that these bytes were applied;
- never rewrite an applied migration; reserve a collision-free forward
  migration instead.

V2-039 owns the one lock implementation in
`commercialconfig.LockScope(context.Context, db.Tx, tenantscope.Scope)`.
It uses one transaction-scoped PostgreSQL advisory lock derived by a single
parameterized SQL expression from the canonical scope and a fixed V2-039
namespace seed. Callers never compute the key or issue lock SQL themselves.
Hash collision may serialize unrelated scopes but cannot violate correctness.
Do not add a database function, second lock, lock token, or caller-owned key.

V2-068 owns the complete global order of its transaction locks. Before it can
consume `LockScope`, its owning reconciliation must produce an accepted,
source-hashed V2-068 lock-order contract that places the V2-039 lock exactly
once and updates every producer/consumer path and concurrency test. This
V2-039 plan does not choose that placement or silently amend the current
V2-068 specification/program sequence.

## 7. Failure, retry, rollback, and observability

- Validate facts and canonical scope before writes; database checks repeat the
  money/version invariants.
- Missing/corrupt/cross-scope current facts fail closed.
- V2-039 does not retry `40001`, `40P01`, cancellation, connection failure, or
  ambiguous commit in process. The owning V2-004 idempotency boundary and
  same-key replay handle externally retried mutations.
- The migration is expand-only. Its Goose down section raises and preserves
  immutable rows. Rollback disables consumers/mutation entry points and uses a
  reviewed forward repair.
- No logs, metrics, errors, or audit payloads contain tenant/outlet IDs,
  idempotency keys, or paise values. Reuse bounded existing dependency,
  authorization, conflict, and transaction outcome categories.
- V2-068 owns quote/admission outcome telemetry; V2-013 owns adapter-level
  visibility, not commercial persistence telemetry.

## 8. Shared and forbidden files

No Plan 01–10 edits:

- `docs/plans/V2-068/**`;
- V2-068 production files or migrations;
- V2-013 dashboard files;
- `services/core/internal/api/**`, `services/core/internal/httpserver/**`,
  `services/core/cmd/core/**`, shared runtime/job/observability registries;
- shared SQLC sources/output;
- OpenAPI, compatibility baselines, generated clients/manifests;
- V2-048 code or plans; or
- repository-wide release/readiness evidence.

Plan 03 may make the explicitly reserved, test-only extension from
`integrationdb.OpenMigrated` to `integrationdb.OpenMigratedHead`, implemented
as one mode of the existing private allocator and existing
`databasemigrate.Up` runner. It must preserve every current bounded caller and
must not change roles, credentials, cutover, evidence, AST gates, or migration
authority. If that minimal reuse is not possible, Plan 03 is blocked pending an
independently reviewed V2-004-owned fixture extension; a private bypass fixture
is forbidden.

## 9. Review protocol

Every implementation plan has an independent paired review. Reviewers are
read-only and receive the spec, this index, the executing plan, current base
and dependency SHAs, scoped diff, and fresh verification ledger.

- Luna covers plan executability, PostgreSQL/RLS/ACLs, concurrency, failure
  paths, retry, rollback, tests, and evidence.
- Terra covers specification/source authority, architecture, module depth,
  ownership, dependency direction, V2-068/V2-013 boundaries, and adjudication.
- Findings include severity, exact file/line, failure class, invariant,
  reproduction or direct proof, and minimum correction.
- The owner reproduces or proves each proposed P0–P2 before repair.
- Every valid P0–P2 triggers the smallest repair, affected focused gates, and
  a fresh independent review of the repaired surface.
- P3 or stylistic preference does not block unless it proves an executable
  defect.

Plan-only work is never given a production-readiness approval. The plan-set
verdict is `APPROVE_PLAN_SET` or `BLOCK_PLAN_SET`; production remains
`BLOCK_NOT_PRODUCTION_READY`.

## 10. Planning-only verification

For this rebaseline, run exactly:

```powershell
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:spec'
scripts/worker.ps1 run -RemoteCommand 'corepack pnpm repo:docs'
git diff --check
```

The pnpm gates run only through the one task-owned `zapna-cloud-worker`
lifecycle. Do not run Go, Docker, database, orderroot, payment, or full
repository suites for this planning-only change. Stop the worker in success
and failure paths and prove final status `TERMINATED`.

Before the local check, stage only `docs/plans/V2-039/**` so newly created plan
files are included, then also run `git diff --cached --check`. An unstaged or
untracked-only `git diff --check` is not complete evidence.

## 11. Known future blockers

- Plan 03 implementation must re-prove the migration ID and authoritative
  applied state immediately before editing and merge.
- Plan 07 cannot execute until V2-068’s divergent Plans 01–04 are reconciled,
  the complete stale V2-068 migration history (including
  `202607200068_v2_068_order_root.sql`) has an authoritative environment
  disposition, every duplicate V2-039 table, migration, persistence, query,
  and lock statement is removed or forward repaired, and an accepted
  source-hashed V2-068 contract places `LockScope` in the global lock order.
- Plan 07 also requires the accepted V2-004 atomic idempotency follow-up for
  safe restart, prepared commit, digest handling, and success/rollback replay.
  Before execution and again before merge, record the exact V2-068 and V2-004
  authority-contract, accepted-source, review-head, and merge SHAs, then prove
  each required merge with
  `git merge-base --is-ancestor <dependency-merge-sha> HEAD`.
- Plan 09 cannot expose an operator adapter until V2-013/V2-026 accept an exact
  scoped capability/authorizer and V2-004 idempotency/audit prerequisites are
  present. Record their exact authority-contract, accepted-source, review-head,
  and merge SHAs and prove every required merge is an ancestor of `HEAD`
  before implementation and merge. Plan 09 must not invent that central
  contract.
- Public routes, OpenAPI/generated clients, runtime composition, trusted
  staging, rollback drills, and whole-system readiness are later
  `future_full_spec_gate` or `inherited_global` work.
