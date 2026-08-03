# Execution Capsules

Execution capsules are Zapna's default implementation unit. They preserve
foundation ownership and hostile verification while removing release ceremony
from ordinary source changes.

## Lifecycle

1. Create one capsule JSON using
   [`execution-capsule.schema.json`](execution-capsule.schema.json).
2. Run `pnpm repo:spec-ready <SPEC_ID> --capsule <path>`.
3. If `NOT_READY`, record the missing prerequisite and schedule its owning
   capsule. Do not edit consumer code.
4. If `READY`, use one worktree for implementation, repair and final review.
5. Run edit gates during development and capsule gates at the final capsule
   head.
6. Obtain one independent review of the final capsule diff.
7. Publish the capsule completion fragment described by
   [`spec-completion-contracts.md`](spec-completion-contracts.md).
8. Record `REPO_COMPLETE`, `RELEASE_BLOCKED` or
   `EXTERNAL_E2E_BLOCKED`.
9. Aggregate the fragments into the registered spec-completion contract at the
   owning spec integration boundary.
10. Run batch and milestone gates once at their assigned integration boundary.

## Gate normalization

Older accepted plans may list full migration, security, generated-contract,
Docker, provider, browser and production-readiness commands under every slice.
Before execution, the coordinator classifies each command:

| Tier | Owner | Examples |
| --- | --- | --- |
| `edit` | Implementation owner | format, compile, focused unit/static |
| `capsule` | Implementation owner | explicit unit selector and one focused integration selector |
| `batch` | Root integration owner | full migration checker, security, OpenAPI/client drift, combined packages |
| `milestone` | Release owner | full stack, staging/rollback, provider smoke, browser walkthrough, production-readiness packet |

This tiering changes when a command runs; it does not waive a required
invariant. A plan may promote an expensive command to capsule-blocking only
when it explains why the capsule cannot be reviewed safely without fresh
evidence from that exact command.

Use `pnpm repo:verify:changed --base <SHA>` to obtain a conservative tiered
gate plan from changed paths.

## Time-aware evidence decisions

Before rerunning a verification command, compare its relevant inputs with the
previous passing result:

```text
pnpm repo:evidence-decision --input <decision-input.json>
```

Start from
[`evidence-decision.example.json`](evidence-decision.example.json). Set
`change_scope` to `none`, `documentation_only`, `unrelated`, `bounded`,
`authority` or `broad`; unknown values fail closed.

The input records the command, relevant source and test hashes, dependency
lock, generated artifacts, migration head, fixture digest, worker image and
tool versions. The output is:

- `REUSE_VALID_EVIDENCE`;
- `RUN_FOCUSED_VERIFICATION`;
- `RUN_FULL_GATE`; or
- `INSPECT_DURABLE_STATUS` when a disconnected client may still have a live
  or completed worker job.

Do not invalidate evidence merely because `HEAD`, documentation, review
records, evidence prose or unrelated files changed. For commands expected to
exceed 60 seconds, the decision input must explain why the result can alter
the current decision and why a narrower command is insufficient.

## Dependency stacking

A dependency does not need to be in `main` before dependent implementation
starts. The coordinator may name a reviewed dependency SHA. Create the
dependent branch from that SHA and list it in the capsule. Readiness requires
the SHA to be an ancestor of the working head. Final integration preserves the
declared merge order and proves ancestry.

Unreviewed, ambiguous or unnamed worktree state remains forbidden.

## Dependency context

Before readiness, load the registered completion contracts for all declared
dependencies. A completion contract is the durable handoff for source heads,
published interfaces, authority rules, verification receipts and remaining
external blockers. It is not a substitute for Git ancestry or focused
inspection of a changed interface.

The planned context command is:

```text
pnpm repo:spec-context --spec V2-NNN --strict --json
```

Until that command is implemented and registered by its own ready capsule,
validate and read the JSON contracts directly. Do not claim that a
contract-only command ran.

## Run state

Run state is local and gitignored:

```text
pnpm repo:run-state init --baseline <SHA>
pnpm repo:run-state set --capsule <ID> --status ready --head <SHA>
pnpm repo:run-state show
```

The default path is `.codex-local/RUN_STATE.json`. It stores active capsule
heads, status, durable worker job IDs and blockers. It is a resume checkpoint,
not release evidence or a source-of-truth replacement for Git.

## Reporting

Send progress only at:

- readiness result;
- RED confirmed;
- GREEN/capsule verification confirmed;
- review result;
- merge or blocker.

Final capsule reports contain changed files, commit, worker receipt/job IDs,
concise verification summaries, findings/resolutions, merge order and
repository completion state. Do not manually reproduce command ledgers or hash
manifests already present in receipts.
