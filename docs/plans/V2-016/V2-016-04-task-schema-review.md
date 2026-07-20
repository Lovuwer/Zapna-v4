# V2-016 Plan 04: Independent Task-Schema Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-04-schema-review`, Ponytail review, `code-review`, `golang-database`, `golang-security`, `zapna-with-tenant`, `verification-before-completion`.

**Goal and scope:** Read-only RLS/migration/concurrency review of Plan 03. Own only `docs/release/production-readiness/v2-016/reviews/plan-03-task-schema.md`; edit no SQL/code/generated file.

**Current/gap evidence:** Reserved migration is `202607200016_v2_016_picking_tasks.sql`; orderroot is not yet merged and the FK belongs to Plan 13’s `202607210016...`. Published storage is task/event only—never order-line authority.

**Review tasks:** With a nonempty secret `ZAPNA_TEST_DATABASE_URL`, run Plan 03 Postgres tests and `corepack pnpm db:migration:check --report json --spec V2-016`. Inspect composite tenant/store/outlet lineage, forced RLS, claim winner plus ordered events, event immutability, same-tenant wrong-outlet denial, constraints/indexes, Up/Down, PII, retry/failure/rollback, and absence of sibling tables.

**Acceptance and dependencies:** Requires approved Plan 02 and fresh Plan 03 evidence; no concurrent fixes. Artifact records SHA, commands/exits, migration hash, P0-P2 findings, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Missing real Postgres evidence or any tenant/RLS/immutability defect blocks Plan 13. Fixes return to Plan 03 and require a full rerun/re-review.
