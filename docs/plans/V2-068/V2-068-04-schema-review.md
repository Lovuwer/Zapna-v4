# V2-068 Schema And RLS Independent Review Plan

> **For agentic reviewers:** REQUIRED SUB-SKILL: Use `ponytail:ponytail` full, `code-review`, `golang-database`, `golang-concurrency`, `golang-security`, `golang-testing`, `zapna-with-tenant`, `review-failure-invariants`, and `verification-before-completion`. This plan is read-only. Use an independent GPT-5.6 Luna reviewer at `xhigh`.

**Goal:** Prove the unmerged reserved migration is tenant-safe, collision-free, continuously covers every V2-024 snapshot, and uses only the reviewed foundation-owned all-tenant authority.

**Architecture:** Read-only independent review of Plan 03's migration/RLS ownership and fresh PostgreSQL behavior. The review first proves whether edit-in-place is still lawful, then reproduces the exact migrator/runtime/unprivileged role split, two-tenant backfill, source-write race, rollback, and retry. It owns evidence only.

**Tech Stack:** PostgreSQL 16.8, Goose v3, pgx v5 integration tests, Git/worktree/environment collision and application scans.

---

## Prerequisites And Current Verdict

- Reviewed/merged V2-004 Plans 08/09 and an accepted external V2-068 spec amendment must exist on the reconciled base. A repository plan cannot create foundation or product-spec authority.
- `202607200068` currently exists only in local V2-068 candidate history: the accepted `codex/phase1-reconciled-trunk` ancestry probe exits `1`. The historical review used cached test worker `zapna-v2-029-test`; that is not by itself persistent/shared deployment evidence.
- Before implementation, query the release/deployment owner and migration-version evidence for every persistent/shared/deployable database. Edit-in-place is allowed only if the migration remains absent from the accepted baseline and every such database. Otherwise this plan blocks and requires a fresh collision-free forward repair; a local ancestor alone proves neither outcome.
- The 2026-07-21 Plan 04 approval at reviewed SHA `771eb4a` predates the proven two-stage RLS failure and is historical/superseded. Current verdicts are `BLOCK_SLICE_SCOPE` and `BLOCK_NOT_PRODUCTION_READY` until every task below passes fresh.

## Owned Artifacts

`docs/release/production-readiness/v2-068/reviews/03-schema/review.md`, `finding-resolution.json`, `verification-commands.json`, and `fresh-integration.json`. Plan 03 may generate the last path while verifying its implementation commit, but does not commit it; the independent Plan 04 reviewer deletes/recreates it from the immutable reviewed commit, records its SHA-256 in `verification-commands.json`, and commits all four review artifacts together. Repairs invalidate all four.

`finding-resolution.json` must use Plan 00's paired-review schema, bind Plan 03 and this review plan, record the final reviewed slice SHA and migration SHA-256, distinguish local candidate/cached-test evidence from accepted baseline/deployment evidence, and carry no prior approval forward.

## Review Tasks

- [ ] Re-scan every worktree/ref for duplicate Goose versions and overlapping edits. Prove `202607200068` is absent from `codex/phase1-reconciled-trunk`; collect authoritative environment-application evidence. If edit-in-place is no longer lawful, stop with P1 `migration_immutable_forward_repair_required` instead of reviewing altered original bytes.
- [ ] Verify the V2-004 spec amendment and Plans 08/09 are reviewed/merged. `core-migrate` must require `session_user=current_user=zapna_core_migrator`, exact NOINHERIT membership to the NOLOGIN/NOBYPASS owner, and no inbound migrator membership before it locks or runs Goose; runtime/unprivileged identities cannot assume either privileged role or receive their URLs/secrets. Independently prove cluster authentication denies the migrator against a sibling database retaining `PUBLIC CONNECT`, and catalog ACLs give it target `public` schema `USAGE` but never `CREATE`.
- [ ] Use the merged `migration-authority-integration.mjs --suite orderroot` runner to provision a dedicated pinned PostgreSQL 16.8 cluster, migrate only through `202607190050`, run the authority cutover, and seed stock snapshots for tenant A and tenant B through separate runtime `WithTenant` transactions. Reproduce unscoped seed SQLSTATE `42501`; prove seed-only tenant context expires at commit and does not authorize Goose. Shared/cached DSNs are invalid evidence.
- [ ] Apply amended `202607200068` through the exact owner→temporary-migrator→owner sequence. Prove inserted account count and final target count equal the global source count; temporary source/target grants are absent at commit; every account is zero/unknown/version one with null observation/provenance; runtime A sees only A, runtime B sees only B, missing context fails closed, and unprivileged/cross-tenant access is denied.
- [ ] Use barriers, not sleeps, to run both source-publish orders around `LOCK TABLE public.stock_snapshot IN SHARE MODE`. Prove a winning publish is included in the scan and a losing publish blocks until `orderroot_00_seed_listing_stock_account` exists, then commits with one account. Assert source keys minus target keys is empty after both orders.
- [ ] Inspect `pg_catalog` before and after migration and prove the V2-004-cut-over `stock_snapshot` owner, exact runtime ACL, `relrowsecurity`, `relforcerowsecurity`, policies, and role attributes are unchanged. Every security-definer and new V2-068 object must have the non-bypass owner, never the migrator. Prove the seed trigger is security-invoker, has pinned `pg_catalog, public` search path, cannot be directly executed, and does not read provenance, rebase stock, or grant cross-tenant authority.
- [ ] Inject migration-side role-switch, coverage, and trigger-install failures. Each must roll back temporary ACLs, V2-068 DDL/data/trigger, and `goose_db_version`; after repair, rerunning succeeds. Separately prove publisher-side failure rolls back only that publisher, and a publisher that commits after a failed migration is included by retry. Start two migration runners and prove V2-004's advisory lock serializes them.
- [ ] Keep harness corrections separate: distinct admin/migrator/runtime URLs; a new database stopped before 068; two tenant-scoped fixture transactions; no cached-version skip or session leakage. Keep the `sha256.Sum256(nil)` duplicate-cart rewrite classified as semantics-preserving test clarity that merely reaches `customer_cart_one_active_idx`, never migration authority.
- [ ] Review every original table/constraint/index/FK/RLS policy, immutable snapshot/state-machine rule, query access path, ACL, and refusing down block against the accepted spec. Prove no tenant registry/manifest, generic maintenance function, second stock authority, runtime bypass, or RLS weakening was introduced.
- [ ] Run every Plan 03 verification command fresh and inspect the applied catalog rather than migration text alone. Record exact commands, exit codes, durations, database engine/version, role facts, reviewed hashes, and secret-free artifact paths.
- [ ] Return P0-P3 findings with path/line, proof, failure class, and required invariant. Allowed slice verdicts are `APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`; production remains `BLOCK_NOT_PRODUCTION_READY`. Conditional approval blocks.

## Acceptance

No valid P0-P2 remains; the accepted spec and V2-004 dependency are merged; edit-in-place is proven lawful or a forward repair is re-planned; hostile two-tenant/live-role reproduction, DML-fence race, rollback/retry, forced RLS, unchanged source security, exact ACLs, and every original schema invariant have fresh exit-0 evidence. Only then may this review return `APPROVE_SLICE_SCOPE`; it never approves V2-068 production readiness.
