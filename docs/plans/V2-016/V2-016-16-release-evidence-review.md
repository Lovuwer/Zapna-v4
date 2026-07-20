# V2-016 Plan 16: Independent Release-Evidence Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-16-evidence-review`, Ponytail review, `code-review`, `verification-before-completion`, `review-failure-invariants`, `zapna-pii-scrubber-india`.

**Goal and scope:** Read-only `xhigh` review of Plan 15 gates/runbooks/evidence. Own only `docs/release/production-readiness/v2-016/reviews/plan-15-release-evidence.md`; edit no gate, evidence input, or product file.

**Current/gap evidence:** Baseline has unknown-spec fallback, synthetic V2-001 mobile evidence, unresolved BD-001/global blockers, and no V2-016 device-lab runner.

**Review tasks:** Independently run the complete Plan 15 command block. Validate command timestamps/SHA/exits/nonzero tests/digests; real Postgres and Linux race; exactly eight routes/usage/compat; real EAS build bound to SHA; Android picker flow with TalkBack/large font; non-synthetic rollback; runbook owners; bounded server telemetry; PII/secret scrub; inherited/global blockers and no waiver/fail-open path.

**Acceptance and dependencies:** Requires approved Plans 08/10/12/14 and immutable evidence; no concurrent regeneration/fixes. Artifact records exact commands/exits/digests/P0-P2, `slice_scope_verdict`, and `production_readiness_verdict`. Plan 15 can earn `APPROVE_SLICE_SCOPE` when it correctly fails closed and records inherited blockers; unresolved BD-001/EAS/device/global evidence still yields `BLOCK_NOT_PRODUCTION_READY`. Missing Plan-15-owned gate logic or dishonest evidence yields `BLOCK_SLICE_SCOPE`. Fixes return to the owning plan and require fresh review.
