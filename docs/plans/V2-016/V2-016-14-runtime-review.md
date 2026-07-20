# V2-016 Plan 14: Independent Runtime/Transaction Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-14-runtime-review`, Ponytail review, `code-review`, `codebase-design`, `golang-database`, `golang-security`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `verification-before-completion`.

**Goal and scope:** Read-only `xhigh` review of Plan 13. Own only `docs/release/production-readiness/v2-016/reviews/plan-13-runtime.md`; edit no runtime/SQL/migration/generated file.

**Current/gap evidence:** V2-068/V2-003/V2-071/V2-038/V2-028 contracts were absent at planning time. No unmerged donor is acceptable.

**Review tasks:** Verify every dependency commit is merged; run all Plan 13 local/Postgres/Linux-race/DB/API/security commands. Trace task creation, canonical locks including claim, V2-003 lifecycle decisions, V2-016 task decisions, V2-068 sole transaction, same-scope FK, status/body idempotency replay and deterministic headers, RLS/outlet/assignment, cancellation/first-Picked race, stock/refund/delivery/payment boundaries, audit/outbox rollback, bounded retry, HTTP cancellation, PII, telemetry, and route rollback.

**Acceptance and dependencies:** Requires approved Plans 02/04/06 and all merged owner contracts; no shared runtime work may overlap. Artifact records SHA, dependency SHAs, commands/exits, P0-P2, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Missing real DB/race evidence or any atomicity/auth defect blocks Plan 15.
