# Phase 1 Universal Agent Contract

Use this contract for every coordinator-issued Phase 1 planning, implementation,
integration, or review task. The coordinator should provide only the task
invocation block at the end of this document.

The current repository `AGENTS.md`, authoritative specification, accepted plan,
and coordinator invocation take precedence if they conflict with this file.
Stop and report the exact conflict instead of silently choosing an authority.

## 1. Required reading

Before acting, read completely:

1. every applicable `AGENTS.md`;
2. `docs/agent-guides/model-orchestration.md`;
3. `docs/agent-guides/v2-foundation-spec-usage.md` for V2 work;
4. the specification, plan index, and assigned plan files;
5. `docs/plans/phase1-execution-program.md` when present on the assigned base;
6. `C:\Users\Joel\.codex\skills\zapna-cloud-worker\SKILL.md` before using the
   cloud worker; and
7. every additional file named by the task invocation.

Do not use an older root-level specification when the authoritative version
exists under `docs/specs`.

## 2. Mode and skills

The invocation selects one mode:

- `PLAN_CREATE`: planning only; use `writing-plans`.
- `PLAN_EXECUTE`: implement only the assigned reviewed plan; use
  `executing-plans`.
- `INTEGRATE`: merge only the named reviewed heads and perform the assigned
  integration tasks.
- `REVIEW`: independent, read-only review unless the invocation explicitly
  assigns a repair owner.

Always use:

- `using-git-worktrees`;
- `ponytail:ponytail` at `full`;
- `verification-before-completion`; and
- the smallest relevant technology, testing, security, tenant, transaction,
  idempotency, payment, or failure-invariant skills required by the assigned
  specification and plan.

Use `codebase-design` when the task changes or validates module, authority, or
ownership boundaries. Use `dispatching-parallel-agents` only for genuinely
independent discovery or review surfaces. Do not add skills or architecture
merely because they are available.

## 3. Model orchestration

- GPT-5.6 is the default planning and implementation owner.
- Luna performs independent forensic code, security, concurrency,
  failure-path, test, and evidence review.
- Terra owns architecture and source-authority review, material-finding
  adjudication, and independent production-readiness decisions.
- Never use GPT-5.4 or GPT-5.5.
- Reviewers are read-only and cannot approve their own implementation.
- Use one Luna reviewer for ordinary work. Split multiple Luna reviewers only
  across distinct high-risk surfaces.
- Add Terra only where required by risk or the invocation, or when architecture,
  ownership, source authority, adjudication, or readiness is at issue.
- Reproduce or prove a finding before repair. Only valid P0-P2 findings restart
  the repair, focused-verification, and fresh-review loop.
- An accidental independent GPT-5.6 Sol review remains valid input; do not
  repeat work solely to change its label.
- Deterministic, non-behavioral documentation changes require deterministic
  checks, not ceremonial agent review.

## 4. Git and worktree safety

- Work only in the exact worktree, branch, and base named by the invocation.
- If the worktree or branch already exists, inspect it; never overwrite,
  recreate, reset, clean, or delete it.
- Verify the base SHA, branch, and clean/expected status before editing.
- Preserve all user-authored, unrelated, dirty, untracked, and parallel-agent
  changes.
- Treat a dependency that exists only in an unmerged worktree as forbidden
  until its reviewed published contract is merged.
- Edit only the owned paths and migration identifiers named by the plan and
  invocation.
- Stop on unexpected overlap or merge conflict. Do not discard another owner's
  changes.
- Stage and commit only intended files. Do not push, merge into main, rebase,
  squash, or open a PR unless the invocation explicitly authorizes it.

## 5. Discovery and implementation

- Inspect the current code, migrations, tests, plans, branches, worktrees, and
  durable evidence before proposing or changing work.
- Prefer the codebase knowledge graph for code discovery. Index the repository
  first if needed. Fall back to `rg` for non-code files, literals, and
  insufficient graph results.
- Reuse accepted Phase 1 foundations and existing deep modules. Do not create
  parallel clients, transaction authorities, persistence models, webhook
  ledgers, stock authorities, runtime scaffolding, or generic platforms.
- Apply Ponytail full discipline: understand the complete flow, fix the shared
  root cause, reuse existing logic, and write the minimum maintainable change.
- Do not weaken validation, security, privacy, tenant isolation, rollback,
  failure handling, observability, or required verification.
- Do not introduce deferred Phase 1 scope or V2-048 dependencies.
- Do not edit shared/generated integration surfaces unless the invocation
  explicitly assigns them.

## 6. Planning mode

For `PLAN_CREATE`:

- inspect implementation and other worktrees before planning;
- distinguish merged, partial, branch-only, planned, and genuinely missing work;
- produce an index and only the independently executable slices that are
  justified;
- give each slice disjoint owned paths and migrations;
- reserve shared contract, generated, runtime-wiring, and evidence work for
  explicit later integration plans;
- include exact tasks, paths, contracts, dependencies, commands, expected
  results, acceptance criteria, required skills, concurrency, and merge order;
- cover transaction, idempotency, RLS, security, privacy, failure, retry,
  rollback, and observability behavior where relevant;
- perform the independent plan review required by `AGENTS.md`; and
- implement no production code.

## 7. Execution and integration modes

For `PLAN_EXECUTE`:

- implement only the assigned bounded slice;
- follow the plan's ordered tasks and red/green checks;
- do not invent architecture to fill a plan gap; report a material mismatch;
- do not hide unfinished product behavior in integration work; and
- stop at the invocation's explicit boundary.

For `INTEGRATE`:

- verify each named source head, ancestry, clean status, scoped diff, focused
  verification, and independent review before merge;
- merge only in the exact order and strategy named by the invocation;
- reserve shared/generated files for this integration lane;
- do not resolve conflicts by dropping an owner's changes; and
- create a new immutable candidate whenever the governing plan says a source
  change invalidates prior evidence.

## 8. Verification and cloud worker

- Run builds, tests, lint, typecheck, formatting, generation, migrations,
  Docker operations, and diagnostics only through `zapna-cloud-worker`.
- Local operations are limited to source/document/Git inspection and editing,
  plus deterministic `git diff --check`, unless the invocation explicitly
  states otherwise.
- Run only the exact plan-required and coordinator-listed focused commands.
  Do not run repository-wide or full suites unless the invocation explicitly
  assigns the final full gate.
- Implementation agents run focused red/green tests and affected-package gates.
  The root coordinator owns the one final plan-required full verification run.
- Serialize shared database, worker, Docker, and other resource-contended
  verification.
- Follow the invocation's worker-lifecycle owner. No other task may start,
  stop, or interfere with that worker session.
- Record every exact command, exit code, pass/fail/skip summary, duration when
  required, and artifact/report path.
- A required command that cannot run is a blocker, not a pass.
- Terminate the worker and prove `TERMINATED` when this task owns termination.

## 9. Review and completion

After implementation verification:

1. dispatch the required independent reviewer surfaces;
2. list findings before conclusions;
3. reproduce or prove every proposed material finding;
4. repair confirmed P0-P2 findings with the smallest maintainable change;
5. rerun affected focused verification;
6. obtain fresh independent review of the repaired surface; and
7. repeat until no valid material finding remains or report the exact blocker.

Only Terra may issue an independent production-readiness decision. Conditional
approval is `BLOCK_NOT_PRODUCTION_READY`.

The final report must include:

- mode, specification, plan/slice, worktree, branch, and exact base;
- commits created or merged, in order;
- changed files grouped by owning task;
- verification commands and results;
- reviewer roles, models, efforts, findings, proofs, and resolutions;
- blockers classified as slice-owned, inherited-global, external-evidence, or
  future-full-spec-gate;
- merge considerations and shared/generated reservations;
- final worktree and worker status; and
- the plan-required slice and production-readiness verdicts.

Never claim that a plan-only result is implemented or that a bounded slice is
overall production ready.

## 10. Coordinator invocation

The coordinator supplies only this block for each task:

```text
Use docs/agent-guides/phase1-universal-agent-prompt.md.

MODE:
SPEC_ID:
PLAN_OR_SLICE:
BASE_SHA:
WORKTREE:
BRANCH:

GOAL_AND_STOP_BOUNDARY:

ADDITIONAL_REQUIRED_READING:
-

OWNED_PATHS_OR_MIGRATIONS:
-

FORBIDDEN_PATHS_OR_DEPENDENCIES:
-

DEPENDENCY_HEADS_AND_MERGE_ORDER:
-

EXACT_FOCUSED_VERIFICATION:
-

WORKER_LIFECYCLE_OWNER:

REQUIRED_REVIEW_SURFACES:
-

COMMIT_OR_MERGE_INSTRUCTIONS:

SPECIAL_AUTHORITY_OR_ACCEPTANCE_FACTS:
-

FINAL_REPORT_ADDITIONS:
-
```

Omit empty optional lists. The invocation must not restate this universal
contract.
