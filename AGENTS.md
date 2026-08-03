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

## Execution Capsules And Readiness

The default unit of implementation is a **ready execution capsule**, not an
entire specification or release train.

A ready capsule has:

- one owning authority;
- no more than 12 explicitly listed production or test files;
- no more than one migration;
- no more than one shared contract surface;
- no unresolved cross-spec dependency;
- one focused unit gate and one focused integration gate; and
- external staging, approval, provider, rollback, and E2E evidence assigned to
  batch, milestone, or release gates instead of capsule completion.

Before implementation, run:

```text
pnpm repo:spec-ready <SPEC_ID> --capsule <capsule.json>
```

The result is `READY` or `NOT_READY`. A `NOT_READY` capsule is not an
implementation task. Record its machine-readable missing prerequisites and
queue a separate owning capsule. Do not discover and implement unrelated
foundation work inside the consumer capsule.

Before readiness evaluation, load the dependency context described by
`docs/agent-guides/spec-completion-contracts.md`. A dependency that claims
`REPO_COMPLETE` must publish a registered, hash-valid completion contract.
Use that contract and the codebase knowledge graph instead of rediscovering
accepted interfaces, authority rules, evidence receipts, and dependency heads.
Until the context command is implemented, read and validate the registered JSON
files directly; do not invent command output.

For implementation accepted before this contract workflow, create one
lightweight bootstrap contract from the accepted commit, current symbols and
existing verification/review evidence. Do not reopen implementation, recreate
historical capsule fragments, or rerun tests/reviews solely to backfill memory.

Large specifications may require multiple capsules. Measure and review each
capsule independently, then run shared and release gates once at their assigned
integration boundary.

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

For every completed capsule, record:

- the exact command run,
- the exit code,
- the relevant pass/fail summary,
- artifact paths or report paths when produced,
- any command that could not run and the exact blocker.

Every completed capsule also publishes a small completion fragment. The owning
spec integration capsule aggregates those fragments into the registered
spec-completion contract. A spec cannot be reported as `REPO_COMPLETE` without
that hash-valid contract.

Verification has four tiers:

- `edit`: format, compile/typecheck, changed-package unit and static checks;
- `capsule`: one focused unit and one focused integration gate;
- `batch`: migration, security, contract generation/drift and combined-package
  gates;
- `milestone`: full stack, external provider, browser walkthrough and release
  evidence.

Implementation owners run edit and capsule gates. The root integration owner
runs batch gates once after their inputs merge. Milestone gates run once at the
release boundary. A command blocks only the completion level to which it is
assigned. Agent confidence is not evidence.

Machine-generated worker receipts keyed by tree SHA, command digest, worker
image and fixture digest are fresh evidence when all four inputs still match.
Do not rerun an expensive gate after documentation or unrelated source changes
that do not change those inputs.

### Time-Aware Evidence Reuse

Before every verification command, classify it as:

- `REUSE_VALID_EVIDENCE`;
- `RUN_FOCUSED_VERIFICATION`; or
- `RUN_FULL_GATE`.

Use `pnpm repo:evidence-decision --input <decision-input.json>` for expensive
commands and whenever reuse is not obvious. Evidence remains valid when the
command, relevant production and test hashes, dependency lock, generated
artifacts, migration head, fixture digest, worker image and tool versions are
equivalent. A documentation, evidence, review-record, commit-message, worker
restart or unrelated-source change does not invalidate matching evidence.

If an SSH client disconnects, inspect durable job status before rerunning.
When exact head binding is unavailable, compare the relevant input hashes
before deciding. A verbal claim without logs and an exit code is not reusable
evidence.

Use focused verification for bounded repairs. Run a full gate only when its
relevant dependency or authority surface changed, the previous invocation is
incomplete or superseded, or an accepted plan reserves one final exact-
candidate gate. Before any command expected to exceed 60 seconds, record why
it can change the current decision and why a cheaper command is insufficient.
Never rerun an expensive command solely to attach evidence to a newer commit
or evidence document.

## MODEL-ORCHESTRATION: Agent And Model Workflow

Before selecting models, dispatching implementation or review agents,
adjudicating findings, or deciding production readiness, read
[`docs/agent-guides/model-orchestration.md`](docs/agent-guides/model-orchestration.md).

- Ordinary planning and implementation subagents use `gpt-5.6-luna` with
  reasoning effort `high`.
- High-risk implementation, architecture, adjudication, independent review,
  and production-readiness work use `gpt-5.6-luna` with reasoning effort
  `max`. High-risk work includes auth, authorization, RLS, migrations,
  payments, privacy, destructive operations and atomic transactions.
- Do not spawn Terra, Sol, `codex-auto-review`, GPT-5.4, or GPT-5.5 for any
  repository task.
- Review independence is still mandatory: a Luna implementation agent cannot
  review or approve its own work; dispatch a separate Luna-max reviewer.
- Use deterministic checks without agent review for trivial non-behavioral
  changes.
- Reviewer findings must be reproduced or proven before repair.
- Reviewers cannot approve their own implementation.
- Parallelize independent work, but serialize overlapping edits and
  resource-contended verification.
- P0/P1 findings restart affected verification and capsule rereview. P2
  findings receive focused repair, reproduction and narrow confirmation only.
  P3 findings are recorded and nonblocking.

## Code Review Model Policy

After an implementation owner finishes and verifies behavioral work, one
separate Luna-max reviewer reviews the final capsule diff against the relevant
plan and spec before it is treated as review-clean.

Use `gpt-5.6-luna` with reasoning effort `max` for every required review. If
Luna is unavailable, stop that agent-dependent lane and record the blocker;
do not substitute another model.

Use a second reviewer only when there are two genuinely independent high-risk
surfaces or a confirmed architecture dispute. Do not review plans, plan
repairs, evidence prose, deterministic generated output, and each intermediate
commit as separate release artifacts. Review the final capsule diff. Fix valid
findings in one batch. P0/P1 findings receive affected capsule rereview; P2
findings receive narrow confirmation of the repaired invariant. Do not chase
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

## Repository Completion And Production Readiness

Implementation agents cannot self-approve production readiness.

Use these completion states:

- `REPO_COMPLETE`: code, capsule verification and independent slice review
  passed; safe to merge for the declared capsule.
- `RELEASE_BLOCKED`: repository work is complete, but staging, rollback,
  telemetry, operational approval or release evidence remains.
- `EXTERNAL_E2E_BLOCKED`: repository work is complete, but external provider
  credentials or systems prevent E2E verification.

Missing release or external evidence does not reopen or block repository-
complete code. Record it in run state and continue other ready capsules.

Independent production-readiness review happens only at an explicitly assigned
milestone or release boundary. The reviewer decides whether the combined
release result is production ready.

Allowed reviewer verdicts:

- `APPROVE_PRODUCTION_READY`
- `BLOCK_NOT_PRODUCTION_READY`

Conditional approval counts as `BLOCK_NOT_PRODUCTION_READY`.

Production ready means the combined release is safe to operate for its stated
scope, with security, privacy, rollback, observability, release evidence,
ownership, and failure behavior handled. `REPO_COMPLETE` is merge readiness,
not a claim of production readiness.

## Zapna V2 Direction

- Current Phase 1 direction supports multiple independent supermarkets. Each
  supermarket is its own tenant and has exactly one store/outlet; chains,
  multi-outlet ownership, cross-store carts and cross-store workers remain out
  of scope. V2-074 owns self-service onboarding, platform activation and
  exclusive serviceability.
- The active commerce path is upload/import/validate/approve/publish into Zapna
  canonical catalog and stock, then COD order admission, picking and delivery,
  built on the accepted V2 foundations already present in the repo.
- V2-075 explicitly reopens a private FleetOps/VROOM logistics subsystem for
  assignment, grouping, route optimization and tracking computation. Zapna Core
  remains the authority for delivery state and accepts only validated,
  versioned facts. Apps and dashboards never call FleetOps directly.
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
- V2-074 and V2-075 are the accepted exceptions for supermarket onboarding and
  private route optimization respectively. They do not authorize multi-outlet
  commerce, a second auth/customer/order/catalog/stock/payment authority, or a
  public Fleetbase administration product.
- Do not introduce Frappe, ERPNext, or POSNext runtime scaffold unless an
  accepted future spec explicitly reopens that scope.
- Razorpay is the active payment provider direction. Do not introduce legacy
  payment-provider naming into new active implementation work.
- V2-001 is repo infrastructure and release engineering only. Do not add
  catalog, checkout, inventory, auth, notification, payment, reservation, or
  other product-domain behavior under V2-001.

## Cross-Spec Implementation Guides

Read the relevant guide before planning or implementing the corresponding
surface:

- `docs/agent-guides/selective-open-source-porting.md` for donor-code reuse;
- `docs/agent-guides/retained-hosted-stack.md` for milestone integration;
- `docs/agent-guides/ui-device-e2e.md` for operator, picker and rider UI work;
- `docs/agent-guides/spec-completion-contracts.md` for dependency handoff and
  persistent implementation context.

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
- Use one worktree per execution capsule for planning, implementation, repair
  and final review evidence. Do not create separate worktrees for each activity.
- A reviewed dependency head may be used before it reaches `main` when the
  coordinator supplies its exact SHA and merge order. Base the dependent branch
  on that head and prove dependency ancestry before final integration.
- Stage only intended files.
- Do not commit unrelated untracked files.
- Use concise commit messages that describe the actual change.
- If the user asks for a commit, make the commit after verification and report
  the commit hash.
