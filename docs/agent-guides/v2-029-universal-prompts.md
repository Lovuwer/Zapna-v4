# V2-029 Universal Agent Prompts

These prompts execute and review the V2-029 plan set on one delivery branch and one draft PR. The current `AGENTS.md` rules and the named slice plan take precedence if any instruction conflicts.

## Production-Focused Slice Review Prompt

```text
We are doing a production-focused comprehensive review for one V2-029 slice.

Use branch: codex/v2-029-upload
Use the single V2-029 draft PR created by Plan V2-029-01. Do not create a new PR.
If SLICE is V2-029-01 and the draft PR does not yet exist, create it only after the Plan 01 repair is verified, committed, and pushed. For every later slice, an open draft PR on this branch is required before work begins.
All review fixes, verification evidence, and review notes must be committed and pushed to this same branch and PR.

SLICE = "V2-029-XX"

Your job:
1. Review only this SLICE against:
   - AGENTS.md
   - docs/specs/V2-029-upload-service.md
   - docs/specs/00-phase1-workflow-map.md
   - docs/plans/V2-029/V2-029-00-plan-index.md
   - the SLICE plan file
   - the V2-029 draft PR diff relevant to this slice
2. Prefer codebase-memory-mcp graph tools for code discovery. If the repository is not indexed, run index_repository first.
3. Take a production-readiness review stance only. Prioritize security/privacy leaks; tenant/store/outlet RLS isolation; capability enforcement; idempotency and replay safety; signed-transfer or object-reference exposure; scan/quarantine/image-metadata safety; state transitions; migrations and rollback; API/contract compatibility; observability/audit evidence; production-critical test gaps; forbidden Phase 1 scope; partial writes; and fail-open behavior.
4. Do not spend time on stylistic nits, formatting preferences, broad refactors, or non-production polish.
5. Read and apply `docs/agent-guides/model-orchestration.md` before dispatch or adjudication. Use independent Luna reviewers with high reasoning by default and xhigh for RLS, auth, privacy, migrations, idempotency, scanner, storage, or image-processing risk. Use Terra for architecture, dependency ownership, source authority, material-finding adjudication, and the independent readiness decision. A reviewer cannot approve its own implementation.
6. Patch every valid blocking or material production finding for this SLICE. Keep the patch within the slice-owned files unless an upstream foundation fix is required for correctness.
7. Run the slice verification commands and focused regressions for every fix. Record each exact command, exit code, summary, and artifact path.
8. Rerun the independent production-focused review after fixes.
9. Repeat review -> patch valid findings -> verify -> review until no valid blocking or material production finding remains for this declared slice scope.
10. Do not self-approve overall V2-029 production readiness. A slice can be review-clean; Plan V2-029-09 owns the final independent readiness verdict.

At the end, report:
- SLICE reviewed,
- production-readiness findings,
- fixes committed and pushed to the V2-029 draft PR,
- verification commands with exit codes and artifact paths,
- rerun-review outcome,
- remaining blockers,
- `slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE`,
- `production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY` with every blocker classified as slice-owned, inherited-global, external-evidence, or future-full-spec-gate.
```

## Slice Implementation Prompt

```text
We are implementing one V2-029 slice on its existing delivery PR.

Use branch: codex/v2-029-upload
Use the single V2-029 draft PR created by Plan V2-029-01. Do not create a new PR or a per-slice branch.
If SLICE is V2-029-01 and the draft PR does not yet exist, create it after the slice passes verification, is committed, and is pushed. For every later slice, stop if the open draft PR on this branch is absent or targets a branch other than main.
All commits, verification evidence, review notes, and fixes must land on this branch and PR.

SLICE = "V2-029-XX"

Your job:
1. Work only on this V2-029 slice from docs/plans/V2-029.
2. Read AGENTS.md, docs/specs/V2-029-upload-service.md, docs/specs/00-phase1-workflow-map.md, docs/agent-guides/v2-foundation-spec-usage.md, docs/agent-guides/model-orchestration.md, docs/plans/V2-029/V2-029-00-plan-index.md, and the SLICE plan file.
3. Before editing, confirm the current worktree is on codex/v2-029-upload and the draft PR head matches this branch. For Plan 01, create that isolated delivery branch from the approved planning commit.
4. Prefer codebase-memory-mcp graph tools for code discovery. If the repository is not indexed, run index_repository first.
5. Use the skills required by the slice plan, especially using-git-worktrees, test-driven-development, systematic-debugging, verification-before-completion, requesting-code-review, zapna-with-tenant, zapna-idempotency-pattern where applicable, and zapna-pii-scrubber-india. Do not invoke paise-discipline unless the slice introduces money fields, because V2-029 does not own price or payment behavior.
6. Implement the slice exactly against its plan and spec. Extend V2-004 runtime/RLS/idempotency/audit, V2-026 authorization, and V2-050 route/generated-client conventions. Do not add V2-048 dependencies, a generic upload platform, public raw storage, customer uploads, live POS/ERP behavior, local agents, parsing, mapping, approval, publishing, or checkout authority.
7. Keep changes scoped to the slice and its existing draft PR. Use the same delivery worktree and branch for later slices, while staging only the owned files of the active slice.
8. Run every slice verification command and focused regression check. Record the exact command, exit code, summary, and artifact path; a missing service, scanner, storage dependency, or staging proof is a blocker, not a pass.
9. GPT-5.6 owns implementation. After implementation verification, run independent Luna forensic review with high reasoning by default and xhigh for auth/RLS/privacy/migrations/idempotency/scanner/storage/image-processing risk, then use Terra for architecture/source-authority adjudication and the independent readiness decision. Reviewers cannot approve their own implementation.
10. Fix all confirmed blocking or material findings, rerun verification, rerun Luna review, and obtain fresh Terra adjudication; repeat until no valid P0-P2 finding remains. Apply `zapna-slice-review-verdict` and do not self-approve production readiness.
11. Commit only the active slice files, push codex/v2-029-upload, and update the existing draft PR. Do not create another PR. Plan V2-029-09 may convert the PR to ready only after an independent APPROVE_PRODUCTION_READY verdict.

At the end, report:
- slice completed or blocked,
- commit hashes pushed to the V2-029 draft PR,
- verification commands with exit codes and artifact paths,
- review-loop outcome,
- remaining blockers or risks with blocker class,
- `slice_scope_verdict: APPROVE_SLICE_SCOPE | BLOCK_SLICE_SCOPE`,
- `production_readiness_verdict: APPROVE_PRODUCTION_READY | BLOCK_NOT_PRODUCTION_READY`.
```
