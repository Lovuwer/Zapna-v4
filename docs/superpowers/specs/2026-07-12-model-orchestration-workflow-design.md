# Model Orchestration Workflow Design

## Objective

Define a fast, maintainable, risk-proportional workflow for selecting implementation and review models. The workflow must preserve independent review and production-readiness judgment without applying heavyweight multi-agent review to trivial changes.

GPT-5.4 and GPT-5.5 models are forbidden for all implementation, review, planning, adjudication, and readiness work.

## Trigger And Documentation Boundary

The workflow keyword is `MODEL-ORCHESTRATION`.

The repository-root `AGENTS.md` will contain the concise mandatory routing policy and a link to `docs/agent-guides/model-orchestration.md`. Agents must read that linked workflow before selecting models, dispatching implementation agents, launching reviewers, adjudicating findings, or deciding production readiness.

The detailed workflow belongs in one dedicated guide so model responsibilities, risk tiers, and review loops are not duplicated across plans or agent instructions.

## Model Responsibilities

### GPT-5.6

GPT-5.6 is the default implementation owner. It reads the authoritative spec and plan, searches for existing foundations and reusable modules, writes tests at meaningful behavioral seams, implements the bounded change, runs verification, and records evidence.

An implementation agent cannot independently approve its own slice or production readiness.

### Terra

Terra owns broad judgment:

- architecture and dependency planning;
- foundation and ownership boundaries;
- source-authority and spec-alignment review;
- adjudication of disputed or material findings;
- minimal repair briefs for confirmed findings; and
- independent production-readiness decisions.

Terra is normally read-only while reviewing or adjudicating. Terra must not approve work it implemented.

### Luna

Luna owns forensic verification:

- detailed implementation review;
- security, RLS, ACL, privacy, and fail-closed behavior;
- concurrency, cancellation, timeouts, locks, and cleanup;
- test completeness, generated artifacts, hashes, mutation coverage, and evidence fidelity; and
- live reproduction of hostile or cross-scope behavior.

Multiple Luna reviewers are used only when the change has genuinely separable high-risk surfaces. Each reviewer receives one bounded scope rather than duplicating the same review.

## Risk-Proportional Workflow

### Trivial changes

Examples include exact-text documentation changes, comments, and mechanical configuration edits with no behavioral effect.

Use deterministic verification only: exact-content checks, formatting or syntax checks where relevant, scoped diff inspection, and clean-worktree confirmation. Do not launch implementation or review agents solely to validate wording that deterministic tooling can prove.

### Ordinary implementation

Use one GPT-5.6 implementation owner and one independent Luna reviewer focused on correctness and maintainability. Terra is unnecessary unless the work changes architecture, ownership, or accepted scope.

### High-risk implementation

Use one GPT-5.6 implementation owner and independent Luna reviewers split by material surface, such as security versus concurrency/evidence. Use Terra for architecture, source-authority review, finding adjudication, and the final production-readiness decision.

High-risk categories include authentication, authorization, RLS, migrations, payments, privacy, destructive operations, production-readiness gates, and repeated failure classes.

## Finding And Repair Loop

Reviewer findings are inputs, not facts. Before repair, the implementation owner or an independent adjudicator must reproduce the behavior with a focused test or live check, or prove it directly from the authoritative source and plan.

Confirmed material findings follow this loop:

1. Classify the finding and required invariant.
2. Record a failing test or reproducible proof.
3. Apply the smallest maintainable repair.
4. Rerun scoped and required verification.
5. Run a fresh independent review of the repaired surface.

Only material P0-P2 findings restart the loop. Formatting preferences, speculative refactors, and low-value perfection do not block completion.

## Orchestration And Speed Controls

- Parallelize independent discovery, implementation, and review surfaces.
- Assign one implementation owner per file or module surface; do not run overlapping editors concurrently.
- Serialize CPU-heavy or environment-contended verification so timing evidence remains trustworthy.
- Open a draft PR after the first coherent verified slice when the governing plan permits it.
- Prefer focused tests during implementation, affected-package gates at slice boundaries, and complete repository or readiness gates once at the appropriate final boundary.
- Reuse machine-readable evidence rather than rerunning expensive commands without an independence or freshness reason.
- Use a separate Terra adjudicator only for disputed, material, or repeated findings.

## Model Availability And Overrides

Plans may require higher reasoning effort or additional independent review, but they cannot reintroduce GPT-5.4 or GPT-5.5. If GPT-5.6, Terra, or Luna is unavailable for a mandatory role, the task reports the unavailable role as a blocker rather than silently substituting a forbidden model.

An explicit higher-level repository or user policy may narrow the workflow further. Reviewer independence and the prohibition on self-approval always remain in force.

## Success Criteria

- `AGENTS.md` replaces its current GPT-5.4/GPT-5.5 policy with the concise `MODEL-ORCHESTRATION` routing rule and link.
- `docs/agent-guides/model-orchestration.md` contains the detailed executable workflow.
- No active instruction recommends or mandates GPT-5.4 or GPT-5.5.
- Trivial changes use deterministic checks rather than automatic multi-agent review.
- Material findings are confirmed before repair.
- High-risk implementation and production readiness retain independent review.
