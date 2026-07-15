# Model Orchestration Workflow

Keyword: `MODEL-ORCHESTRATION`

Read this guide before choosing models, dispatching implementation or review agents, adjudicating findings, or deciding production readiness.

## Prohibited Models

Never use GPT-5.4 or GPT-5.5 for planning, implementation, review, adjudication, verification, or readiness decisions. If a required permitted model is unavailable, report the unavailable role as a blocker rather than substituting a prohibited model.

## Model Responsibilities

### GPT-5.6

GPT-5.6 is the default implementation owner. It reads the authoritative spec and plan, searches existing foundations and shared modules, writes tests at meaningful behavioral seams, implements the bounded change, verifies it, and records evidence. It cannot approve its own slice or production readiness.

### Terra

Use Terra for architecture, dependency and ownership boundaries, source-authority and spec-alignment review, adjudication of disputed or material findings, minimal repair briefs, and independent production-readiness decisions. Terra is read-only while reviewing and cannot approve work it implemented.

### Luna

Use Luna for forensic implementation review: security, RLS, ACLs, privacy, fail-closed behavior, concurrency, cancellation, timeouts, locks, cleanup, tests, generated artifacts, hashes, mutation coverage, and live hostile-path reproduction. Multiple Luna reviewers are allowed only for genuinely separable high-risk surfaces and must receive distinct scopes.

## Risk-Proportional Routing

### Trivial changes

For exact-text documentation, comments, and mechanical non-behavioral configuration, use deterministic checks only: exact-content validation, relevant format or syntax checks, scoped diff inspection, and clean-worktree confirmation. Do not launch agent reviews for facts deterministic tooling can prove.

### Ordinary implementation

Use one GPT-5.6 implementation owner and one independent Luna reviewer. Add Terra only if architecture, ownership, source authority, or accepted scope changes.

### High-risk implementation

Use one GPT-5.6 implementation owner, Luna reviewers split by distinct material surfaces, and Terra for architecture, adjudication, and production readiness. High-risk work includes auth, authorization, RLS, migrations, payments, privacy, destructive operations, production gates, and repeated failure classes.

## Finding Confirmation

Reviewer findings are inputs, not facts. Before repair, reproduce the behavior with a focused test or live check, or prove it directly from authoritative source and plan. Confirmed material findings follow this loop:

1. Classify the failure and required invariant.
2. Record a failing test or reproducible proof.
3. Apply the smallest maintainable repair.
4. Rerun scoped and required verification.
5. Run a fresh independent review of the repaired surface.

Only material P0-P2 findings restart the loop. Formatting preferences, speculative refactors, and low-value perfection do not block completion.

## Orchestration And Speed

- Parallelize independent discovery, implementation, and review surfaces.
- Assign one implementation owner per file or module surface; never run overlapping editors concurrently.
- Serialize CPU-heavy or environment-contended verification.
- Open a draft PR after the first coherent verified slice when the governing plan permits it.
- Use focused tests during implementation, affected-package gates at slice boundaries, and full gates once at the appropriate final boundary.
- Reuse machine-readable evidence; rerun expensive commands only for a stated freshness or independence reason.
- Use Terra adjudication only for disputed, material, or repeated findings.

## Readiness

Implementation agents cannot self-approve. An independent Terra reviewer decides only `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY` after security, privacy, rollback, observability, release evidence, ownership, and failure behavior are addressed. Conditional approval is blocking.
