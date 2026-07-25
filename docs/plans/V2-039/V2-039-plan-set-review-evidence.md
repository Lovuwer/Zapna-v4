# V2-039 Plan-Set Review Evidence

## Planning source

- Required base: `543c5293782019d5ac2e238b01abbb8c7bdca6b8`
- Existing planning source only:
  `23bcde6e3ce76e1c5745bf7043887fd696750e26`
- Branch: `codex/v2-039-plan-review-current`
- Worktree:
  `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\V2-039-plan-review-current`
- Owned path: `docs/plans/V2-039/**`
- Knowledge-graph project:
  `C-Users-Joel-.config-superpowers-worktrees-Zapna-v3-master-V2-039-plan-review-current`

## Rebaseline authority

- V2-039 specification:
  `docs/specs/V2-039-store-promotions-and-coupons.md`
- Phase 1 authority: `docs/plans/phase1-execution-program.md`
- V2 foundation usage:
  `docs/agent-guides/v2-foundation-spec-usage.md`
- Accepted V2-004 migration-authority amendment:
  `76813de345a787e6637aa928b41aecd1d5efb933ed5e09c38b2dbf564dacee70`
- Accepted V2-004 authority contract:
  `4ba7ab7c65322eaa1195d7ff984de044145df5ef`
- Merged V2-004 review head:
  `dc08ad27b8e0082734c80a9a25bf02dd788af540`
- V2-004 merge:
  `09cd8fb0b5edb095210bbb298fc48009676556cb`

V2-039 solely owns its three commercial facts and persistence, including the
table, reader, activation writer, and commercial scope lock implementation.
V2-068 owns quote/order calculations, orchestration, and applied-version
snapshots. It must consume V2-039 and remove duplicate table, migration,
direct-query, and commercial-lock ownership.

## Corrections made

- Rebased every checkpoint on the required source/base and current authority.
- Replaced the obsolete untracked router with the phase execution program.
- Changed V2-004 from an unresolved blocker to the merged migration authority.
- Removed scheduled `effective_at` behavior, redundant current-read indexing,
  and other speculative configuration machinery.
- Assigned table, reader, writer, and lock implementation solely to V2-039.
- Required V2-068 applied-state reconciliation and removal of duplicate DDL,
  direct queries, and lock SQL while preserving V2-068 orchestration ownership.
- Reused `catalog.Paise`, `tenantscope.Scope`, `db.WithTenant`, `db.Beginner`,
  `db.Tx`, V2-071 immutable-version patterns, and V2-004 migration tooling.
- Added the minimum test-only `OpenMigratedHead` plan so the consumer migration
  is exercised by accepted V2-004 allocation/cutover rather than a parallel
  runner; existing `OpenMigrated` behavior remains unchanged.
- Removed a nonexistent migration command and corrected Go working directories.
- Removed the invented V2-013 capability and made accepted V2-013, V2-026, and
  V2-004 contracts hard prerequisites for Plan 09.
- Added explicit RLS/ACL, immutability, concurrency, rollback, replay,
  executability, evidence, and worker-termination review gates.

## Independent review

### First pass

- `/root/luna_v2039_plan_review` — `gpt-5.6-luna`, `xhigh`:
  `BLOCK_PLAN_SET`.
- `/root/terra_v2039_plan_review` — `gpt-5.6-terra`, `xhigh`:
  `BLOCK_PLAN_SET`.

The planning owner directly reproduced all material findings:

- integration commands in Plans 04-06 and 09-10 omitted the integration build
  tag and hard database requirement, so real RLS/lock/rollback tests could
  skip; Plan 04 also named a nonexistent migration package;
- Plans 00/07 dictated a commercial-lock position even though V2-068 owns the
  global order and its current authority has no accepted V2-039 insertion;
- Plan 07 did not gate on the missing V2-004 atomic-idempotency follow-up;
- Plans 07-08 did not require a full applied-state disposition for the stale
  V2-068 migration history, especially `202607200068_v2_068_order_root.sql`;
- Plan 04 omitted Terra source-authority review;
- Plans 07-08 omitted the specification's negative proof that quotes contain no
  promotion/coupon adjustment or redemption; and
- this evidence ledger had not yet recorded gates or review.

All findings were valid. Repairs added fail-on-missing/fail-on-skip integration
commands and the real `internal/databasemigrate` path; returned complete lock
order to an accepted source-hashed V2-068 reconciliation; gated V2-068 work on
the V2-004 atomic-idempotency contract; expanded the applied-state audit to the
complete stale history; added Terra migration-authority review; added the
negative quote proof; and populated this ledger.

### Post-repair pass

The fresh Luna and Terra passes both returned `BLOCK_PLAN_SET` with three
additional P2 defects:

- the pre-Plan-09 V2-068 integration path had no V2-039-owned way to seed a
  persisted revision without direct V2-068 SQL;
- future V2-068/V2-004/V2-013/V2-026 gates did not require exact accepted
  provenance SHAs and merged-ancestor proof; and
- `git diff --check` did not cover the still-untracked plan directory.

Repairs added the integration-tagged V2-039
`commercialconfigtest.SeedRevision` seam to Plan 05 and required V2-068 tests
to use it; added authority-contract, accepted-source, review-head, merge-SHA,
and `git merge-base --is-ancestor` gates; and require staging of the owned plan
set plus `git diff --cached --check`.

### Final post-repair pass

- `/root/luna_v2039_plan_review` — `gpt-5.6-luna`, `xhigh`:
  `APPROVE_PLAN_SET`; no remaining P0-P2 findings.
- `/root/terra_v2039_plan_review` — `gpt-5.6-terra`, `xhigh`:
  `APPROVE_PLAN_SET`; no remaining P0-P2 findings.

Both reviewers verified all prior repairs, the exact 12-file staged scope,
cached-diff coverage, dependency provenance/ancestor gates, and the sole
integration-tagged V2-039 consumer seeder. The plan set is review-clean.
Production readiness remains `BLOCK_NOT_PRODUCTION_READY` because this task is
planning only.

## Planning-only verification

Populate only with fresh results from the final plan tree:

| Command | Location | Exit | Summary |
| --- | --- | ---: | --- |
| `corepack pnpm repo:spec` | worker snapshot `/var/tmp/v2-039-plan-review-repair1` | 0 | pass; 1 passed, 0 failed, 0 warnings |
| `corepack pnpm repo:docs` | same worker snapshot | 0 | pass; 1 passed, 0 failed, 0 warnings |
| `git diff --check` | planning worktree | 0 | clean after the material repairs |
| `git diff --cached --check` | staged `docs/plans/V2-039/**` | 0 | clean; all 12 plan/evidence files covered |
| worker final status | `zapna-cloud-worker` | 0 | `TERMINATED` after gates |

The repaired worker snapshot archive SHA-256 is
`cee6a74f0da204bbe0e5720731e710a6779da9dc653db8d1ad5cc3d7be424800`.
The pnpm gates produced structured console evidence and no artifact paths.

No full test suite, production implementation, migration, V2-068 plan edit,
shared contract, generated client, runtime wiring, or V2-048 work is part of
this planning task.
