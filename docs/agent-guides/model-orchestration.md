# Model Orchestration Workflow

Keyword: `MODEL-ORCHESTRATION`

Read this guide before choosing models, dispatching implementation or review agents, adjudicating findings, or deciding production readiness.

## Prohibited Models

Every spawned subagent must use `gpt-5.6-luna` with reasoning effort `max`.
Do not substitute Terra, Sol, `codex-auto-review`, GPT-5.4, or GPT-5.5. If
Luna-max is unavailable, record that agent-dependent lane as blocked.

## Model Responsibilities

### Luna implementation owner

The Luna-max implementation owner reads the authoritative spec and plan,
searches existing foundations and shared modules, writes tests at meaningful
behavioral seams, implements the bounded change, verifies it, and records
evidence. It cannot approve its own slice or production readiness.

### Independent Luna reviewer

Use a separate Luna-max agent for architecture, dependency and ownership
boundaries, source-authority alignment, material-finding adjudication,
production readiness, and forensic implementation review: security, RLS,
ACLs, privacy, fail-closed behavior, concurrency, cancellation, timeouts,
locks, cleanup, tests, generated artifacts, hashes, mutation coverage, and
hostile-path reproduction. A reviewer is read-only and cannot approve work it
implemented. Multiple reviewers are allowed only for genuinely separable
high-risk surfaces and must receive distinct scopes.

## Risk-Proportional Routing

### Trivial changes

For exact-text documentation, comments, and mechanical non-behavioral configuration, use deterministic checks only: exact-content validation, relevant format or syntax checks, scoped diff inspection, and clean-worktree confirmation. Do not launch agent reviews for facts deterministic tooling can prove.

### Ordinary implementation

Use one Luna-max implementation owner and one separate Luna-max reviewer.

### High-risk implementation

Use one Luna-max implementation owner and separate Luna-max reviewers split
only by distinct material surfaces. Assign architecture, adjudication, and
production-readiness review to an independent Luna-max agent. High-risk work
includes auth, authorization, RLS, migrations, payments, privacy, destructive
operations, production gates, and repeated failure classes.

## Finding Confirmation

Reviewer findings are hypotheses until confirmed. The reviewer should confirm
each material finding before reporting it by running a focused reproducer or
proving it directly from authoritative code, spec, or plan. Reviewers remain
read-only: they may investigate and produce evidence, but they never repair the
implementation they review.

The root coordinator reuses adequate reviewer evidence and does not duplicate
the reproducer. It reruns confirmation only when the evidence is incomplete,
disputed, stale, affected by later source changes, or unsafe to trust.
Confirmed material findings follow this loop:

1. Classify the failure and required invariant.
2. Have the reviewer record a focused failing test, live reproduction, or
   authoritative proof.
3. Batch all confirmed P0-P2 findings from the review.
4. Apply the smallest maintainable repairs in one pass.
5. Rerun focused reproducers and only the required affected-slice verification.
6. Run one independent rereview limited to the repaired findings and plausible
   regression surface.

Only material P0-P2 findings restart the loop. Formatting preferences, speculative refactors, and low-value perfection do not block completion.

## Bounded Review Loop Policy

The default review budget is two rounds:

1. **Initial review:** after implementation, self-audit, focused red/green
   testing, and affected-slice verification, run one independent review.
   Parallel reviewers are allowed only for genuinely separable high-risk
   surfaces and together count as this single round.
2. **Final rereview:** reproduce findings, batch every confirmed P0-P2 repair,
   rerun focused verification, then review only the repairs and their plausible
   regression surface.

Do not restart a broad review after every small repair. A second-round P2 is
reproduced, repaired, and receives narrow reviewer confirmation without
reopening already-cleared surfaces. Only a newly confirmed P0 or P1 in the
final rereview may authorize another broad loop.

Additional rules:

- P3 findings are recorded for later work and do not restart the loop.
- Inherited global failures, external credentials or staging evidence, and
  future full-spec gates are classified separately and do not restart a
  review-clean bounded slice.
- Reuse recorded immutable evidence. Run an expensive or full gate again only
  when relevant source inputs changed or the accepted plan requires fresh
  final evidence.
- Reviewer prompts must include the exact diff, known findings, verification
  ledger, and declared scope so the reviewer does not rediscover unrelated
  repository history.
- If repeated findings expose one shared failure invariant, repair that
  invariant once at its owning boundary instead of opening multiple ceremonial
  repair lanes.

## Orchestration And Speed

- Parallelize independent discovery, implementation, and review surfaces.
- Assign one implementation owner per file or module surface; never run overlapping editors concurrently.
- Serialize CPU-heavy or environment-contended verification.
- Open a draft PR after the first coherent verified slice when the governing plan permits it.
- Use focused tests during implementation, affected-package gates at slice boundaries, and full gates once at the appropriate final boundary.
- Reuse machine-readable evidence; rerun expensive commands only for a stated freshness or independence reason.
- Use independent Luna-max adjudication only for disputed, material, or
  repeated findings.
- Keep review prompts and rereviews bounded to the declared slice and changed
  risk surface; unrelated exploration requires a separately authorized task.

## Readiness

Implementation agents cannot self-approve. An independent Luna-max reviewer
decides only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` after
security, privacy, rollback, observability, release evidence, ownership, and
failure behavior are addressed. Conditional approval is blocking.
