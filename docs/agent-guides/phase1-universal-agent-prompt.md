# Phase 1 Universal Agent Contract

Use this contract for every coordinator-issued Phase 1 planning, implementation,
integration, or review task. The coordinator should provide only the task
invocation block at the end of this document.

The current repository `AGENTS.md`, authoritative specification, accepted plan,
and coordinator invocation take precedence if they conflict with this file.
Resolve harmless wording or stale-document differences through that precedence
order. Stop only for a material security, ownership, migration, contract, or
scope conflict.

## 1. Required reading

Before acting, read completely:

1. every applicable `AGENTS.md`;
2. `docs/agent-guides/model-orchestration.md`;
3. `docs/agent-guides/v2-foundation-spec-usage.md` for V2 work;
4. the specification, plan index, and assigned plan files;
5. `docs/plans/phase1-execution-program.md` when present on the assigned base;
6. `.codex/skills/zapna-cloud-worker/SKILL.md` before using the cloud worker;
7. `docs/agent-guides/spec-completion-contracts.md` and the registered
   completion contracts of every declared dependency;
8. `docs/agent-guides/selective-open-source-porting.md` for donor-code work;
9. `docs/agent-guides/retained-hosted-stack.md` for integration or milestone
   work;
10. `docs/agent-guides/ui-device-e2e.md` for operator, picker, rider or device
    UI work; and
11. every additional file named by the task invocation.

Do not use an older root-level specification when the authoritative version
exists under `docs/specs`.

## 2. Mode and skills

The invocation selects one mode:

- `PLAN_CREATE`: planning only; use `writing-plans`.
- `CAPSULE_EXECUTE`: implement one ready execution capsule; use
  `executing-plans`.
- `PLAN_EXECUTE`: legacy alias for `CAPSULE_EXECUTE`; the invocation must still
  identify one bounded capsule.
- `INTEGRATE`: merge only the named reviewed heads and perform the assigned
  integration tasks.
- `REVIEW`: independent, read-only review unless the invocation explicitly
  assigns a repair owner.

Always use:

- `using-git-worktrees`;
- `verification-before-completion`; and
- the smallest relevant technology, testing, security, tenant, transaction,
  idempotency, payment, or failure-invariant skills required by the assigned
  specification and plan.

Apply the `PONYTAIL-FULL` minimal-implementation rules from `AGENTS.md`.
Invoke a Ponytail skill only when that callable skill is actually installed;
absence of an optional skill is not a blocker.

Use `codebase-design` when the task changes or validates module, authority, or
ownership boundaries. Use `dispatching-parallel-agents` only for genuinely
independent discovery or review surfaces. Do not add skills or architecture
merely because they are available.

## 3. Model orchestration

Follow `docs/agent-guides/model-orchestration.md`; do not restate or override
model names, effort tiers, reviewer counts, or readiness authority in an
invocation. Reviewers are read-only and cannot approve their own
implementation. Reproduce or prove material findings before repair.
Deterministic, non-behavioral changes require deterministic checks, not
ceremonial agent review.

## 4. Git and worktree safety

- Work only in the exact worktree, branch, and base named by the invocation.
- Use one worktree for the capsule's planning, implementation, repair and final
  review. Do not create activity-specific evidence or rereview worktrees.
- If the worktree or branch already exists, inspect it; never overwrite,
  recreate, reset, clean, or delete it.
- Verify the base SHA, branch, and clean/expected status before editing.
- Preserve all user-authored, unrelated, dirty, untracked, and parallel-agent
  changes.
- A dependency in another worktree is forbidden unless the invocation names
  its exact reviewed SHA and merge order. When named, base the dependent branch
  on that SHA and prove ancestry during final integration.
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
- Load dependency completion contracts first. Reuse their exact public
  interfaces, source heads, authority decisions, evidence receipts and known
  blockers instead of rediscovering them.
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

### Automatic blocker panel

A blocked capsule does not stop the execution wave. Queue another ready
capsule. For an in-scope plan mismatch, ownership seam, reversible UX decision,
or minimal path expansion, dispatch one bounded Luna-max panel with product/UX,
architecture/authority, and security/reliability viewpoints. The coordinator
records the simplest safe decision and may approve a reversible plan amendment,
path expansion, capsule split/reorder, donor-port choice, or accessible UX
variant.

Repair one owning invariant rather than open multiple ceremonial repair lanes.
Only irreversible data loss, unavailable required external authority, or a
genuine security contradiction requires user input. Legal/licensing decisions
are recorded for the user and do not pause repository implementation.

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
- run deterministic capsule readiness checks; use independent plan review only
  for high-risk architecture, ownership, migration, auth, payment, privacy or
  atomicity decisions; and
- implement no production code.

## 7. Execution and integration modes

For `CAPSULE_EXECUTE` or `PLAN_EXECUTE`:

- run `pnpm repo:spec-ready <SPEC_ID> --capsule <capsule.json>` before editing;
- if it returns `NOT_READY`, record the missing prerequisite in run state,
  return without editing that capsule, and allow the coordinator to schedule
  another ready capsule; a blocked capsule must not stop other independent
  ready work;
- implement only the assigned ready capsule;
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
- reuse content-addressed receipts when their tree SHA, command digest, worker
  image and fixture digest still match; create fresh evidence only when an
  input changes or the assigned boundary requires it.

## 8. Verification and cloud worker

- Run builds, tests, lint, typecheck, formatting, generation, migrations,
  Docker operations, and diagnostics through the repository-owned
  `zapna-cloud-worker`.
- Local operations are limited to source/document/Git inspection and editing,
  plus deterministic `git diff --check`, unless the invocation explicitly
  states otherwise.
- The invocation classifies commands as `EDIT_GATES`, `CAPSULE_GATES`,
  `BATCH_GATES`, or `MILESTONE_GATES`.
- Implementation agents run edit and capsule gates only. The integration owner
  runs batch gates once. The milestone/release owner runs milestone gates once.
- Submit long work as durable jobs. Record job IDs and machine-generated
  receipts; do not stream long commands through foreground IAP SSH.
- Before rerunning verification, use the time-aware evidence policy in
  `docs/agent-guides/execution-capsules.md`: reuse equivalent evidence, inspect
  durable status after disconnects, and require recorded value plus
  narrower-command justification for commands expected to exceed 60 seconds.
- Serialize shared database, Docker and other resource-contended integration
  jobs. Independent fast jobs may overlap.
- Follow the invocation's execution-wave lifecycle owner. Capsule agents never
  start or stop the worker. Only the wave owner proves final termination.
- A command blocks only the completion level to which it is assigned.

## 9. Review and completion

After capsule verification:

1. dispatch one independent reviewer by default;
2. list findings before conclusions;
3. reproduce or prove every proposed material finding;
4. batch confirmed repairs with the smallest maintainable change;
5. rerun affected focused verification;
6. obtain affected capsule rereview for P0/P1 or narrow confirmation for P2;
   and
7. record P3 findings without blocking.

Publish the capsule completion fragment defined by
`docs/agent-guides/spec-completion-contracts.md`. The owning spec integration
capsule aggregates registered fragments into the final spec-completion
contract. Missing milestone or external evidence may yield `RELEASE_BLOCKED` or
`EXTERNAL_E2E_BLOCKED`, but does not erase repository-complete source work.

Use `REPO_COMPLETE`, `RELEASE_BLOCKED`, or `EXTERNAL_E2E_BLOCKED` for capsule
completion. Only an explicitly assigned milestone/release reviewer issues
`APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`.

The final report must include:

- mode, specification, plan/slice, worktree, branch, and exact base;
- commits created or merged, in order;
- changed files grouped by owning task;
- worker receipt paths/job IDs and concise verification results;
- reviewer findings, proofs and resolutions;
- blockers classified as slice-owned, inherited-global, external-evidence, or
  future-full-spec-gate;
- merge considerations and shared/generated reservations;
- final worktree status and, only for the lifecycle owner, worker status; and
- repository completion state, plus a production-readiness verdict only for an
  explicitly assigned milestone/release review.
- completion fragment or aggregate contract path and its content hash.

Never claim that a plan-only result is implemented or that a bounded slice is
overall production ready.

## 10. Coordinator invocation

The coordinator supplies only this block for each task:

```text
Use docs/agent-guides/phase1-universal-agent-prompt.md.

MODE:
SPEC_ID:
PLAN_OR_SLICE:
CAPSULE_FILE:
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

EDIT_GATES:
-

CAPSULE_GATES:
-

BATCH_GATES:
-

MILESTONE_GATES:
-

EXECUTION_WAVE_LIFECYCLE_OWNER:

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
