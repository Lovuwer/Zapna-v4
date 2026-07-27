# Zapna Agent Instructions

These instructions apply to the entire repository unless a deeper `AGENTS.md`
overrides them.

## First Rule: You Are Not Alone

You are not alone in this repo. Other humans and parallel agents may be working
at the same time.

- Do not revert, reset, delete, rename, or overwrite changes you did not make.
- Do not run `git reset --hard`, `git checkout -- <path>`, `git clean`, or
  destructive cleanup commands unless the user explicitly asks for that exact
  operation.
- If another agent or the user changed files in your area, read those changes
  and work with them.
- If unrelated files are dirty, leave them alone.
- If a conflict makes your task impossible, stop and report the conflict with
  exact paths instead of guessing.
- Keep commits scoped to the files you intentionally changed.

## Required Work Habits

- Read the relevant spec and plan before implementing. (Zapna-v3-master/specs don't use this spec folder, use this : C:\Users\Joel\Documents\Zapna-v3-master\docs\specs)
- For V2 work, read `docs/agent-guides/v2-foundation-spec-usage.md`
  before implementing or reviewing; record the owning foundation spec and any
  forbidden dependencies in the plan or review evidence.
- Build on the already accepted foundation before adding new scaffolding:
  search the existing apps, packages, services, routes, specs, and plans first,
  then extend the established foundation instead of creating parallel clients,
  adapters, services, dashboards, schemas, or workflows.
- Prefer small, reviewable changes over broad rewrites.
- Follow the existing project structure and naming before inventing new
  patterns.
- Use `rg` or `rg --files` for searching when available.
- Use structured parsers and typed tooling instead of ad hoc text munging when
  the codebase provides a safer option.
- Do not introduce placeholders such as `TODO`, `TBD`, "implement later", or
  vague "handle edge cases" instructions in production-facing work.
- Do not claim completion until verification has actually run.

## Long-Term Maintainability

Long term maintainability is a core priority. If you add new functionality,
first check if there is shared logic that can be extracted to a separate
module. Duplicate logic across multiple files is a code smell and should be
avoided. Don't be afraid to change existing code. Don't take shortcuts by just
adding local logic to solve a problem.

## Verification Before Completion

Every implementation agent must use the `verification-before-completion`
discipline before claiming anything is complete, fixed, passing, or production
ready.

For every completed task, record:

- the exact command run,
- the exit code,
- the relevant pass/fail summary,
- artifact paths or report paths when produced,
- any command that could not run and the exact blocker.

If a required verification command cannot run, the task is blocked, not done.
Agent confidence is not evidence. Previous output is not fresh evidence.

## MODEL-ORCHESTRATION: Agent And Model Workflow

Before selecting models, dispatching implementation or review agents,
adjudicating findings, or deciding production readiness, read
[`docs/agent-guides/model-orchestration.md`](docs/agent-guides/model-orchestration.md).

- GPT-5.6 is the default implementation owner.
- Terra owns architecture, source authority, material-finding adjudication, and
  independent production-readiness decisions.
- Luna owns forensic code, security, concurrency, failure-path, test, and
  evidence review.
- Never use GPT-5.4 or GPT-5.5 for any repository task.
- Use deterministic checks without agent review for trivial non-behavioral
  changes.
- Reviewer findings must be reproduced or proven before repair.
- Reviewers cannot approve their own implementation.
- Parallelize independent work, but serialize overlapping edits and
  resource-contended verification.
- Only material P0-P2 findings restart a repair and fresh-review loop.

## Code Review Model Policy

After a GPT-5.6 implementation agent finishes and verifies work, independent
reviewers must review the implementation against the relevant plan and spec
before the work is treated as review-clean.

Use `gpt-5.6 Luna` with reasoning effort `high` by default. Use `xhigh` for
high-risk changes involving RLS, auth, payments, privacy, migrations,
production-readiness gates, or repeated review loops.

If `gpt-5.6 Luna` is unavailable, use `codex-auto-review` as the fallback
independent reviewer and record Luna's unavailability in the review evidence.

When a change has separable review surfaces, spawn multiple independent
reviewers in parallel and give each reviewer a bounded focus. Fix valid
findings, rerun the required verification, rerun the independent review, and
repeat until there are no valid blocking or material bug findings. Do not chase
stylistic nits or low-value perfection.

Independent code review is required review input, not automatic production
approval. Implementation agents still cannot self-approve production
readiness. Do not use `gpt-5.4-mini` for required code-review loops.

## PONYTAIL-FULL: Minimal Implementation Discipline

For coding, refactoring, review, and design work, use the `ponytail` skill at
`full` level. Reuse existing project logic, the standard library/native
platform, and installed dependencies before writing the minimum new code.
Ponytail must not weaken validation, security, privacy, tenant isolation,
failure handling, or required verification. Implementation agents run focused
red/green tests and affected-package gates only. The root orchestrator owns the
one final plan-required full verification run after all prerequisites exist;
reviewers reuse recorded evidence and run only focused reproductions for
confirmed material findings.

## Independent Production Readiness Review

Implementation agents cannot self-approve production readiness.

After implementation verification, an independent reviewer must evaluate the
work. The reviewer only decides whether the result is production ready for the
declared scope.

Allowed reviewer verdicts:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional approval counts as `BLOCK_NOT_PRODUCTION_READY`.

Production ready means the work is safe to merge and operate for its stated
scope, with security, privacy, rollback, observability, release evidence,
ownership, and failure behavior handled. Partial progress, local-only success,
or "works except..." is not production ready.

## Zapna V2 Direction

- Current Phase 1 direction is one-supermarket BYO stock-source/import
  foundation. The active path is upload/import/validate/approve/publish into
  Zapna canonical catalog and stock, built on the accepted V2 foundations
  already present in the repo.
- The active Phase 1 foundations are V2-001, V2-004, V2-026, and V2-050.
  Do not create parallel foundations when one of these specs already owns the
  needed release, API, auth, or generated-client concern.
- V2-048 is partial/non-foundational for Phase 1. Do not use V2-048 feature
  flags, kill switches, rollout APIs, SDKs, experiment scaffolding, or related
  evidence as a dependency or blocker for Phase 1 implementation work unless an
  accepted future spec explicitly reopens that scope.
- Do not introduce live POS/ERP adapters, local agents, Tally writeback,
  PhonePe active payments, standalone platform admin, route optimization, 3PL,
  Meilisearch service, or automatic reconciliation in Phase 1 unless an accepted
  future spec explicitly reopens that scope.
- Do not introduce Frappe, ERPNext, or POSNext runtime scaffold unless an
  accepted future spec explicitly reopens that scope.
- Razorpay is the active payment provider direction. Do not introduce legacy
  payment-provider naming into new active implementation work.
- V2-001 is repo infrastructure and release engineering only. Do not add
  catalog, checkout, inventory, auth, notification, payment, reservation, or
  other product-domain behavior under V2-001.

## Canonical V2-001 Paths

Use these mobile app paths when working on V2-001:

- `apps/customer-app`
- `apps/picker-app`
- `apps/rider-app`

Do not rename them to `customer-mobile`, `picker-mobile`, or `rider-mobile`.

## Script Policy

- Prefer Node/TypeScript repo tools for cross-platform gates.
- Add shell scripts only when there is a clear reason.
- Shell scripts must be lintable, deterministic, non-destructive, and safe to
  run from a clean checkout.
- Do not put secrets in scripts, logs, examples, fixtures, or command output.
- Windows developers must have a documented PowerShell or Node/TypeScript path
  for required local workflows.

## Git And Commit Policy

- Check `git status --short` before editing and before committing.
- Stage only intended files.
- Do not commit unrelated untracked files.
- Use concise commit messages that describe the actual change.
- If the user asks for a commit, make the commit after verification and report
  the commit hash.
