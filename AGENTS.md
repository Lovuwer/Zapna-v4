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
- Record genuinely new edge evidence as progress. The journey stops after the
  same failure twice, two repairs, 45 minutes without evidence, or 90 minutes
  on one edge. A stopped journey forbids repeated commands and repair work.
- Component checks establish only `COMPONENT_COMPLETE`. Only
  `pnpm repo:journey:check` can establish `VERTICAL_SLICE_GREEN`.
- A new plan during an active journey requires a recorded `authority_gap`.
- Protected and release work still requires a ready execution capsule.

## Verification And Review

- Verify with fresh evidence and `pnpm repo:verify:changed --base <SHA>`.
- Broad review waits for a green journey; only a bounded high-risk broken-edge
  review may run earlier.
- Implementers and reviewers cannot approve their own work. Humans retain
  release approval.

## Git

- Check status before editing. Stage only intended files and verify before
  committing.
