# Zapna Agent Instructions

These rules apply repository-wide unless a nearer `AGENTS.md` narrows them.

## Product-first workflow

- Preserve changes you did not make and keep commits scoped.
- Never perform destructive cleanup without explicit authority.
- Never expose secrets, credentials, PII, payment data, or raw uploads.
- `docs/specs/` is the only current product-specification authority. Root
  `specs/` is legacy and excluded.
- Reuse current modules and server-issued identifiers. Do not invent identities
  or bypass tenant, capability, audit, idempotency, payment, stock, or privacy
  boundaries to make a demo pass.
- Prefer one focused regression and `pnpm verify:fast` while developing.
- For Phase 1 composition, use `pnpm phase1:golden`. It resumes by default and
  stops at the first product/runtime failure with an actionable safe error.
- Runtime identity is the Core image digest, migration head, and runtime
  configuration digest. Documentation and progress changes do not invalidate
  it.
- Keep the retained worker and persisted stack running while useful. Never
  stop, prune, recreate, or tear them down unless the user explicitly asks, the
  complete goal is green, or a safety incident requires it.
- Human release approval remains required. Production OTP is masked human
  input and must never appear in commands, logs, reports, or repository files.

## Optional legacy audit tooling

The former context router, execution capsules, journey ledgers, correction
budgets, candidate rebinding, changed-file verification, and production
readiness pack remain available under `pnpm legacy:*`. They are optional audit
tools, not prerequisites for ordinary implementation or the Phase 1 golden
runner. Use the manual release-audit workflow when that evidence is desired.

## Git

- Check status before editing. Stage only intended files and verify before
  committing.
