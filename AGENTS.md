# Zapna Agent Instructions

These rules apply repository-wide unless a nearer `AGENTS.md` narrows them.

## Safety

- Preserve changes you did not make and keep commits scoped.
- Never perform destructive cleanup without explicit authority.
- Never expose secrets, credentials, PII, payment data, or raw uploads.

## Authority And Context

- `docs/specs/` is the only current product-specification authority. Root
  `specs/` is legacy and excluded.
- Start nontrivial work with:

  ```text
  pnpm repo:context --intent "<task>" --mode plan|implement|review \
    [--spec V2-NNN] [--path <path>] [--journey <id>]
  ```

- Follow the returned owners, skills, checks, capsule decision, and agent
  envelope. Resolve ambiguous ownership before editing. Reuse or extend
  catalogued modules before introducing a capability.

## Vertical Integration

- When context says a journey is required, start or resume it before editing.
- Execute its ordered boundaries continuously. Stop at the first broken edge,
  repair only that seam through its owner, add one focused regression, rebuild
  once, and resume. Do not insert broad replanning or review between stages.
- Candidate identity is the computed deployable-runtime input and artifact
  binding, not every repository commit. Test/fixture/evidence descendants stay
  current only when tooling proves the runtime digest is byte-identical. Dirty
  runtime paths invalidate journey evidence.
- Record genuinely new edge evidence as progress. Each distinct failure
  fingerprint gets two repairs; the same failure twice, 45 minutes without
  evidence, or 90 minutes on one edge stops it. A separately capped
  verification-only correction may resume a fixture/evidence/control stop only
  with unchanged runtime and a matching durable product-state/identifier
  checkpoint digest.
- Component checks establish only `COMPONENT_COMPLETE`. Only
  `pnpm repo:journey:check` can establish `VERTICAL_SLICE_GREEN`.
- A new plan during an active journey requires a recorded `authority_gap`.
- Protected and release work still requires a ready execution capsule.

## Parallel Work

- The coordinator remains the primary implementer. Use at most two spawned
  threads and only for independent, disjoint work.
- A Terra implementer/reviewer or Sol reviewer/adjudicator may spawn one
  read-only Luna evidence child. The parent retains implementation or verdict
  ownership; Luna never edits, approves, chooses architecture, or spawns.

## Verification And Review

- Verify with fresh evidence and `pnpm repo:verify:changed --base <SHA>`.
- Broad review waits for a green journey; only a bounded high-risk broken-edge
  review may run earlier.
- Implementers and reviewers cannot approve their own work. Humans retain
  release approval.

## Git

- Check status before editing. Stage only intended files and verify before
  committing.
