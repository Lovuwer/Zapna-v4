# Zapna v5 Agent Instructions

These rules apply only under `v5/`.

## Purpose

v5 is an isolated product-first reboot.

**Do not use v4 architecture for v5.** v4 is not an architecture template, design authority, implementation reference, or source of preferred seams/modules for v5. Do not copy or preserve v4 services, repositories, database/persistence structure, APIs, queues, workers, auth architecture, deployment topology, concurrency patterns, adapters, boundaries, or infrastructure simply because they already exist.

When designing or reviewing v5, reason from v5 product requirements, v5 specs, v5 domain language, and the current v5 code only. If v4 demonstrates useful product behavior, that behavior may inform the requirement, but the v5 architecture must be designed independently.

## Design

- Prefer deep modules: small public interfaces with meaningful behavior behind them.
- Add a seam only when behavior genuinely varies across it. One adapter is not evidence that an abstraction is needed.
- Treat the HTTP application as the initial backend seam. Test behavior through that interface.
- Do not port v4 architecture. Only user-visible/product behavior may be carried forward when the current v5 product requirements explicitly require it.
- Work in vertical slices. One externally observable behavior, one minimal implementation, then the next.
- Keep state and infrastructure simple until a real requirement proves otherwise.

## Scope discipline

- Do not edit, depend on, extend, or design around v4 paths as part of v5 implementation unless a separate migration task explicitly requires it.
- Do not add production infrastructure to make the prototype look complete.
- Do not add auth providers, queues, caches, route registries, service identities, or deployment abstractions speculatively.
- Preserve server-issued identities and tenant/store isolation in product behavior; simplify implementation, not security semantics.

## Verification

- Tests verify public behavior, not implementation details.
- Run the smallest relevant test while implementing and `pnpm check` from `v5/` before completion.
- For Phase 1 catalog work, `v5/docs/PHASE1_REGRESSION_CORPUS.md` is supporting regression evidence; it is not final acceptance.
- Phase 1 is complete only after the real Owner Run in `v5/docs/PHASE1_CATALOG_ACCEPTANCE.md` passes through the real Operator UI, API/Postgres runtime, configured Gemini provider where required, publication path, and Customer app.
- Do not begin Phase 2 implementation while the Phase 1 Owner Run is failing or incomplete.
- Review every PR against both the originating spec and these standards.
