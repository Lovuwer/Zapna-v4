# Model Orchestration Workflow

Keyword: `MODEL-ORCHESTRATION`

Read this guide before choosing models, dispatching implementation or review agents, adjudicating findings, or deciding production readiness.

## Model Policy

Use `gpt-5.6-luna` for repository subagents. Do not substitute Terra, Sol,
`codex-auto-review`, GPT-5.4, or GPT-5.5.

Route effort by risk:

| Work | Effort |
| --- | --- |
| Exact-text, generated or mechanical work | Deterministic tooling; no subagent |
| Ordinary discovery, planning and implementation | `high` |
| Auth, authorization, RLS, migrations, payments, privacy, destructive operations and atomic transactions | `max` |
| Independent implementation review, architecture adjudication and production readiness | `max` |

If the required Luna tier is unavailable, record that agent-dependent lane as
blocked. Model selection is not a substitute for deterministic readiness,
focused tests or independent review.

## Model Responsibilities

### Luna implementation owner

The implementation owner reads the authoritative spec and ready capsule,
searches existing foundations and shared modules, writes tests at meaningful
behavioral seams, implements the bounded change, verifies it, and records
machine-generated receipts. It cannot approve its own capsule or production
readiness. Use `high` for ordinary capsules and `max` only for the high-risk
surfaces listed above.

### Independent Luna reviewer

Use one separate Luna-max agent for architecture, dependency and ownership
boundaries, source-authority alignment, material-finding adjudication,
and forensic implementation review: security, RLS,
ACLs, privacy, fail-closed behavior, concurrency, cancellation, timeouts,
locks, cleanup, tests, generated artifacts, hashes, mutation coverage, and
hostile-path reproduction. A reviewer is read-only and cannot approve work it
implemented. A second reviewer is allowed only for two genuinely independent
high-risk surfaces or a confirmed architecture dispute, and must receive a
distinct scope.

Production-readiness review is a separate milestone/release assignment. A
capsule reviewer decides only whether the declared repository scope is
review-clean and merge-ready.

## Readiness Before Dispatch

Do not dispatch an implementation owner until the execution capsule returns
`READY` from:

```text
pnpm repo:spec-ready <SPEC_ID> --capsule <capsule.json>
```

`NOT_READY` ends that capsule before implementation begins. Record the
machine-readable missing prerequisite, queue it under its owning authority, and
continue another ready capsule. Do not repair a foundation opportunistically
inside a consumer capsule.

## Risk-Proportional Routing

### Trivial changes

For exact-text documentation, comments, and mechanical non-behavioral configuration, use deterministic checks only: exact-content validation, relevant format or syntax checks, scoped diff inspection, and clean-worktree confirmation. Do not launch agent reviews for facts deterministic tooling can prove.

### Ordinary implementation

Use one Luna-high implementation owner and one separate Luna-max reviewer.

### High-risk implementation

Use one Luna-max implementation owner and one Luna-max reviewer. Add a second
reviewer only for a genuinely independent high-risk surface or confirmed
architecture dispute. High-risk work includes auth, authorization, RLS,
migrations, payments, privacy, destructive operations, atomic transactions,
production gates, and repeated failure classes.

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
5. Rerun focused reproducers and only the required affected-capsule
   verification.
6. For P0/P1, run one capsule rereview limited to the repaired findings and
   plausible regression surface. For P2, obtain narrow confirmation of that
   invariant only.

P0/P1 restart the affected capsule loop. P2 receives targeted repair and
confirmation without reopening cleared surfaces. Formatting preferences,
speculative refactors, P3 findings and low-value perfection do not block
completion.

## Bounded Review Loop Policy

The default review budget is one review and at most one affected rereview:

1. **Initial review:** after implementation, self-audit, focused red/green
   testing, and affected-slice verification, run one independent review.
   Parallel reviewers are allowed only for genuinely separable high-risk
   surfaces and together count as this single round.
2. **Affected rereview:** reproduce findings and batch repairs. P0/P1 rerun
   focused verification and receive one affected rereview. P2 receives narrow
   reproducer confirmation only.

Do not restart a broad review after every small repair. Only a newly confirmed
P0 or P1 in the affected rereview may authorize another broad loop.

Additional rules:

- P3 findings are recorded for later work and do not restart the loop.
- Inherited global failures, external credentials or staging evidence, and
  future full-spec gates are classified separately and do not restart a
  review-clean bounded slice.
- Reuse machine-generated receipts when tree SHA, command digest, worker image
  and fixture digest match. Run an expensive gate again only when one of those
  inputs changed or the integration/release boundary explicitly owns freshness.
- Before any rerun, apply the time-aware evidence decision from
  `docs/agent-guides/execution-capsules.md`. Matching relevant source, test,
  dependency, generated, migration, fixture, worker and toolchain inputs
  preserve evidence even when `HEAD` or evidence prose changed.
- Inspect a durable job after an SSH disconnect instead of immediately
  resubmitting it. Commands expected to exceed 60 seconds require a recorded
  reason they can alter the decision and why a narrower command is
  insufficient.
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
- Use edit gates during implementation, focused capsule gates at capsule
  boundaries, batch gates once after integration, and milestone gates once at
  the release boundary.
- Reuse machine-readable evidence; rerun expensive commands only for a stated freshness or independence reason.
- Use independent Luna-max adjudication only for disputed, material, or
  repeated findings.
- Keep review prompts and rereviews bounded to the declared slice and changed
  risk surface; unrelated exploration requires a separately authorized task.
- A blocked capsule never pauses unrelated ready work. For a reversible
  in-scope ownership/plan/UX mismatch, use one Luna-max panel spanning
  product/UX, architecture/authority, and security/reliability, then record the
  coordinator's smallest safe decision. Do not multiply one shared invariant
  into ceremonial repair lanes.
- User-owned legal/licensing decisions are recorded as release considerations,
  not repository-implementation blockers. Provenance must still identify the
  exact source before code is copied.

## Completion And Release Readiness

An independent capsule reviewer may approve `REPO_COMPLETE` after capsule
verification and review pass. Missing staging, rollback, telemetry or
operational evidence yields `RELEASE_BLOCKED`; missing provider credentials or
external systems yields `EXTERNAL_E2E_BLOCKED`. Both states preserve repository
completion and allow other ready capsules to proceed.

Only an explicitly assigned independent Luna-max milestone/release reviewer
decides `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` after
security, privacy, rollback, observability, release evidence, ownership, and
failure behavior are addressed. Conditional production approval is blocking.
