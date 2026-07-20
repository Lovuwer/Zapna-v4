# V2-016 Plan 12: Independent Picker-Mutations Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-12-mutations-review`, Ponytail review, `code-review`, `expo-data-fetching`, `react-native-best-practices`, `zapna-idempotency-pattern`, `zapna-paise-discipline`, `verification-before-completion`.

**Goal and scope:** Read-only review of Plan 11. Own only `docs/release/production-readiness/v2-016/reviews/plan-11-mutations.md`; no product/shared file edits.

**Current/gap evidence:** Five active mutation actions and their screens were absent; forbidden scans/substitutions/offline/payment decisions must remain absent.

**Review tasks:** Run full picker test/typecheck/lint/Expo doctor and inspect only Plan 11 paths. Verify shared fixture consumption; Picked/Unavailable/Packed/Payment-received/Collected only; task assignment/version; direct online runner; idempotency-key lifecycle; cancellation/version current-envelope replacement; hidden assignment errors; pay-at-pickup versus Razorpay sequencing; no paise/refund/rider/OTP/proof authority; privacy, accessibility, failure/retry/rollback.

**Acceptance and dependencies:** Requires approved Plans 06/08; may review beside Plan 10 but not concurrent with fixes. Artifact records SHA/commands/exits/P0-P2, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Any material issue blocks Plan 15 and returns to Plan 11 for rerun/re-review.
