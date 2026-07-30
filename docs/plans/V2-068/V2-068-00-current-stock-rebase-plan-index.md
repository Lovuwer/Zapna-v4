# V2-068 Current-Head Stock Rebase Plan Index

> **Implementation agents:** use `executing-plans`, `ponytail` at `full`,
> `test-driven-development`, Go database/concurrency/security skills, and
> `verification-before-completion`. Implementation agents do not self-approve.
> `codex-auto-review` reviews failure/concurrency/security; Terra adjudicates source authority
> and production readiness.

**Goal:** Land only the current-head V2-068 stock-account and import-rebase
foundation required by V2-025, preserving future active commitments,
post-observation consumption, online suppression, and accepted-order safety.

**Architecture:** Start from current main, not the stale V2-068 branch. Add a
forward-only stock-account migration after the mandatory authority/environment
audit. Put the pure rebase decision in the intended deep `orderroot` module.
V2-025/V2-024 owns the one apply transaction and uses generated V2-068 queries
bound to that caller-owned transaction. No trigger performs business rebase,
no internal HTTP call occurs, and no V2-068 helper begins a nested transaction.

**Planning base:** `6eac30ac49ec7c68dea63cb1e5779e6ba51bfa11`

## Immutable authority

| Authority | SHA-256 / commit |
|---|---|
| V2-068 spec | `2912a0208c94ddd2894ea617799c9418b6091a4abd6e521b92eaf44f0aca9b1b` |
| V2-025 spec | `1e2280222f8782f181acff857fc52d2a469b3390bca70e28d37fdcf5bef45bdc` |
| V2-024 spec | `72cd535925b15c3f00c7bea3fcc5553c3c4feb649cc2f4c9eaccfaa796c77038` |
| Phase 1 program | `daad419e7cd6278b619724d0d4eff1a0070a179857be48a9699552fb59491e4c` |
| Stale V2-068 branch head, evidence only | `5acb6bd7460441831fc7976d849dd430417d4ae3` |

Recompute against the immutable implementation base before coding. Changed
authority requires a complete plan update.

## Scope boundary

This plan owns:

- `listing_stock_account`;
- conservative account coverage for every V2-024 `stock_snapshot`;
- immutable stock overcommitment exceptions;
- pure rebase arithmetic/provenance/suppression rules;
- generated lock/read/write queries consumed by V2-025 in its transaction;
- the shared snapshot-then-account ascending-listing lock contract;
- focused commitment/consumption preservation tests.

It does not implement cart, quote, order admission, order root/line,
commitment-group/line, consumption-ledger producers, lifecycle, payment,
window booking, HTTP routes, or runtime enablement. Those remain blocked until
a separately current-head-reconciled full V2-068 plan is accepted. This slice
creates no parallel order schema and cannot approve full V2-068 production
readiness.

## Stale work that may be studied but not merged

The branch `codex/v2-068-integration` is far behind current main. Its
`202607200068_v2_068_order_root.sql` contains full order schema, a direct
all-tenant backfill, and `commerce_configuration_revision`, now owned on main
by V2-039. Its Plan 07 SQL trigger/function rebase is unimplemented and no
longer the selected in-process architecture.

No wholesale merge, migration replay, migration byte edit, or direct copy is
allowed. Pure fixtures/contract ideas may be manually extracted only after
current-spec comparison and independent review.

## Work order

1. [Plan 01](V2-068-01-current-head-and-migration-authority-audit.md) records
   current-head/source/environment/migration authority and chooses the only
   legal forward path.
2. [Plan 02](V2-068-02-forward-stock-account-schema.md) creates the additive
   account/exception schema and conservative all-snapshot coverage.
3. [Plan 03](V2-068-03-pure-rebase-and-transaction-seam.md) implements the
   pure decision and caller-transaction query seam.
4. [Plan 04](V2-068-04-commitment-preservation-and-concurrency.md) proves
   preservation and shared lock order, while keeping order admission disabled
   until its own current-head schema exists.
5. [Plan 05](V2-068-05-evidence-review-and-slice-verdict.md) runs final
   evidence and independent bounded-slice review.

Each stage requires fresh focused verification and independent review before
the next starts.

## Candidate migration

Current collision-free candidate, not reserved by this document:

`services/core/migrations/202607300068_v2_068_stock_account_rebase.sql`

Plan 01 must reserve it after scanning accepted refs/worktrees and every
authoritative database/release ledger. If it collides, update this entire plan
set with the next coordinator-approved forward-only V2-068 ID.

## Mandatory integration contract

Approved import and future order admission use:

```text
V2-004 idempotency record
-> operation-specific roots
-> V2-024 stock_snapshot, then V2-068 listing_stock_account
   for each unique ascending listing_id
-> child/evidence writes
-> exact stored-response completion
-> commit
```

V2-025 owns the import apply transaction. V2-068 exposes pure facts/results and
generated queries that run on its caller-owned transaction. No exported service
method may call `WithTenant` from inside apply.

## Blocked versus complete

This bounded slice may receive `APPROVE_SLICE_SCOPE` only. Full V2-068 remains
`BLOCK_NOT_PRODUCTION_READY` until cart/quote/admission/commitment producers,
all dependencies, runtime evidence, and independent full review land. Missing
explicit owner acceptance of the current all-tenant proposal blocks Plan 02.
Missing external applied-state evidence blocks deployment of Plan 02, but does
not block reviewable source development against disposable databases when Plan
01 reserves a new forward-only migration that is valid whether the stale
migration is absent or already applied. That source remains
`BLOCK_NOT_PRODUCTION_READY` until every deployable environment is reconciled.
