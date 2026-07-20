# V2-016 Plan 10: Independent Queue/Claim Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-10-queue-review`, Ponytail review, `code-review`, `expo-data-fetching`, `react-native-best-practices`, `zapna-idempotency-pattern`, `verification-before-completion`.

**Goal and scope:** Read-only review of Plan 09. Own only `docs/release/production-readiness/v2-016/reviews/plan-09-queue.md`; no app or shared file edits.

**Current/gap evidence:** Queue/detail paths were absent. The slice must consume the shared V2-016 task/order fixture and Plan 07 primitives.

**Review tasks:** Run `corepack pnpm --filter @zapna/picker-app test -- tasks`, full test/typecheck/lint, and inspect the exact Plan 09 paths. Verify released-only server ordering, opaque cursor, stale/cold-offline states, no local release policy, one non-optimistic claim, same-intent key, no mutation cache/reconnect execution, current-envelope replacement, hidden cross-scope errors, privacy, accessibility, abort, rollback, and no shared-file collision.

**Acceptance and dependencies:** Requires approved Plans 06/08; may review independently of Plan 12 but not while Plan 09 is changing. Artifact records SHA/commands/exits/P0-P2, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Material findings return to Plan 09; Plan 15 waits for approval.
