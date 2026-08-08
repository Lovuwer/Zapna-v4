# Zapna Agent Instructions

These rules apply repository-wide unless a nearer `AGENTS.md` narrows them.

## Safety

- Other humans and agents may be working here. Preserve changes you did not
  make, leave unrelated dirty files alone, and keep commits scoped.
- Never use destructive Git or filesystem cleanup unless the user explicitly
  requests the exact operation. Report path conflicts instead of guessing.
- Do not expose secrets, credentials, PII, or payment data in code, fixtures,
  prompts, commands, or logs.

## Authority And Task Context

- `docs/specs/` is the only current product-specification authority. Root
  `specs/` is legacy and excluded unless a future accepted change activates it.
- Before nontrivial planning, implementation, or review, run:

  ```text
  pnpm repo:context --intent "<task>" --mode plan|implement|review \
    [--spec V2-NNN] [--path <likely-path>]
  ```

- Treat the result as the task brief: read its current authorities and selected
  entry points, declare `use`, `extend`, or `introduce`, load only its required
  skills, follow its agent envelope, and run its focused checks.
- Resolve `ambiguous_ownership` before editing. `no_match` never manufactures
  an owner. `stale_graph` means optional graph evidence was omitted.

## Implementation And Capsules

- Reuse or extend current modules before introducing a capability. New
  capability boundaries require a rationale and manifest.
- Trivial and standard lanes do not require a full execution capsule.
  Protected and release lanes do. For a full capsule, run
  `pnpm repo:spec-ready <SPEC_ID> --capsule <capsule.json>` and stop on
  `NOT_READY`.
- Keep work bounded. Split oversized work instead of increasing model effort
  or discovering unrelated foundation work inside the task.

## Verification And Review

- Do not claim completion without fresh commands, exit codes, and relevant
  pass/fail output. Use `pnpm repo:verify:changed --base <SHA>` for affected
  checks and `pnpm repo:evidence-decision --input <file>` only for expensive or
  unclear reruns.
- Behavioral work receives the independent final-diff review emitted by the
  task brief. Prove findings, repair confirmed P0-P2 findings in one batch,
  narrowly rereview P0/P1, confirm P2 directly, and leave P3 nonblocking.
- Implementers and reviewers cannot approve their own work or production
  readiness. Humans retain release approval.

## Git

- Check `git status --short` before editing and committing.
- Stage only intended files. Do not commit unrelated untracked files.
- If the user requests a commit, verify first and report the commit hash.
