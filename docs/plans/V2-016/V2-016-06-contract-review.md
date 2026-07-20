# V2-016 Plan 06: Independent Contract Review

> **Reviewer skills:** `using-git-worktrees` on `codex/v2-016-06-contract-review`, Ponytail review, `code-review`, `codebase-design`, `golang-security`, `zapna-idempotency-pattern`, `verification-before-completion`.

**Goal and scope:** Read-only review of Plan 05's V2-050 contract integration. Own only `docs/release/production-readiness/v2-016/reviews/plan-05-contract.md`; own no migration, registry, OpenAPI, wrapper, or generator file.

**Current/gap evidence:** Baseline has only `/v1/picker` namespace, type-only generation, and a failing storefront-usage gate. Outlet/capability and native Kratos contracts must already be merged from an independently reviewed V2-026 owner; their absence blocks review. Legacy V2-016 routes are forbidden.

**Review tasks:** Verify the accepted V2-026 dependency SHA, then run Plan 05 API/client commands plus `api:compat` and `storefront-api:usage`. Verify the route migration, V2-026 predicate/capability references, exactly eight routes, generated callable wrappers, shared task/order fixture, authorized current-state problem envelope, hidden cross-scope errors, dynamic bearer/AbortSignal/logout purge, no handwritten app paths, and deterministic rollback/observability metadata.

**Acceptance and dependencies:** Requires approved Plan 02, merged V2-033, and merged independently reviewed V2-026 prerequisites; no concurrent contract edits. Record SHA, commands/exits, artifact hashes, P0-P2 findings, `slice_scope_verdict`, and `production_readiness_verdict` (`BLOCK_NOT_PRODUCTION_READY` before Plan 17). Any dependency, generator, privacy, route, drift, or usage-gate failure blocks Plans 07/13; fixes require fresh review.
