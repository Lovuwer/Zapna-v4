# Zapna v5 Agent Instructions

These rules apply only under `v5/`.

## Purpose

v5 is an isolated product-first reboot. v4 remains intact and is source material, not an architecture template.

## Design

- Prefer deep modules: small public interfaces with meaningful behavior behind them.
- Add a seam only when behavior genuinely varies across it. One adapter is not evidence that an abstraction is needed.
- Treat the HTTP application as the initial backend seam. Test behavior through that interface.
- Port behavior from v4; do not mechanically translate Go framework, repository, queue, deployment, or concurrency structure.
- Work in vertical slices. One externally observable behavior, one minimal implementation, then the next.
- Keep state and infrastructure simple until a real requirement proves otherwise.

## Scope discipline

- Do not edit v4 paths as part of v5 implementation unless a separate migration PR explicitly requires it.
- Do not add production infrastructure to make the prototype look complete.
- Do not add auth providers, queues, caches, route registries, service identities, or deployment abstractions speculatively.
- Preserve server-issued identities and tenant/store isolation in product behavior; simplify implementation, not security semantics.

## Verification

- Tests verify public behavior, not implementation details.
- Phase 2 commerce/fulfilment work must read `docs/PHASE2_GOLDEN_RUN_CORPUS.md`; its mapped Golden Runs are binding acceptance for V5-003 tickets.
- Run the smallest relevant test while implementing and `pnpm check` from `v5/` before completion.
- Review every PR against both the originating spec and these standards.
