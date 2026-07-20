# V2-016 Plan 08: Independent Expo Shell Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-08-shell-review`, Ponytail review, `code-review`, `expo-router`, `expo-data-fetching`, `react-native-best-practices`, `zapna-india-otp-dlt`, `zapna-pii-scrubber-india`, `verification-before-completion`.

**Goal and scope:** Read-only review of Plan 07. Own only `docs/release/production-readiness/v2-016/reviews/plan-07-expo-shell.md`; edit no app/manifest/lock/generated file.

**Current/gap evidence:** Baseline app is null and tests/lint are deferred; shared secure client exists. Plan 05 supplies callable wrappers only; a separately accepted/reviewed V2-026 merge must supply native session and outlet provisioning, and the reviewer records its SHA or blocks.

**Review tasks:** Run picker Jest, typecheck, Expo lint, and Expo doctor. Verify real TSX test count, route/session guards, fixed picker/login/no-registration OTP, SecureStore-only secrets, purge-on-failure/logout, direct online mutation runner with zero pause/reconnect execution, memory-only stale reads, AbortSignal, intent-key lifecycle, Android accessibility primitives, lockfile rebase, and no client telemetry/no-op route.

**Acceptance and dependencies:** Requires approved Plan 06 and Plan 07 evidence; no concurrent fixes. Artifact records SHA, commands/exits, test count, P0-P2 findings, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Auth/session, offline replay, secret, zero-test, dependency, lint, or accessibility defects block Plans 09/11.
