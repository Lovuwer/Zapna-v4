# V2-016 Plan 02: Independent Picking-Policy Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-02-picking-review`, Ponytail review, `code-review`, `codebase-design`, `golang-testing`, `verification-before-completion`.

**Goal and scope:** Read-only review of Plan 01 against V2-016 and V2-003 ownership. No migration or shared/generated/runtime file is owned. The sole output is `docs/release/production-readiness/v2-016/reviews/plan-01-picking-policy.md`.

**Current/gap evidence:** `picking` was absent at planning time; Plan 01 must add only its enumerated files. V2-003 is the lifecycle authority and unmerged donor code is forbidden. Published task events/inputs/problems/fixtures are Plan 00 compatibility contracts.

**Review tasks:** Inspect the exact Plan 01 diff; prove release/ordered claimed→picking/assignment/cancellation are complete; prove order-line/shortage/pack/payment/refund/rider legality is absent; run `Push-Location services/core; go test ./internal/picking -count=1; go vet ./internal/picking; Pop-Location` and the Plan 01 Linux race command. Check deterministic fixtures, PII denial, failure/retry/rollback/observability statements, and Ponytail simplicity.

**Acceptance and dependencies:** Runs only after Plan 01 evidence exists and not concurrently with fixes. Record commands, exits, reviewed SHA, P0-P2 findings, `slice_scope_verdict` (`APPROVE_SLICE_SCOPE` or `BLOCK_SLICE_SCOPE`), and `production_readiness_verdict` (necessarily `BLOCK_NOT_PRODUCTION_READY` before Plan 17). Any missing command, fixture, or authority violation blocks Plans 03/05. The implementer fixes valid findings in Plan 01, reruns evidence, and requests a fresh independent review.
