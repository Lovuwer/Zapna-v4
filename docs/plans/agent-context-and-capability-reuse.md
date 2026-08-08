# Agent Context and Capability Reuse Implementation Plan

## Goal

Give repository-managed agents a compact, deterministic map of existing
capability owners before implementation begins, then use capsule evidence and
structural checks to prevent unjustified parallel implementations.

## Delivery

1. Extend `tools/repo-layout` with manifest validation, generated catalog
   output, intent retrieval, SHA-bound graph enrichment, cost-aware task
   routing, and a 30-intent evaluation harness.
2. Catalog the initial API, tenant/database, route, import, upload, payment,
   idempotency, OTP, and PII-scrubbing boundaries without moving product code.
3. Reserve full `execution-capsule.v2` readiness for protected and release
   lanes while retaining v1 compatibility.
4. Make `repo:context` the single front door; keep
   `zapna-module-discovery` as a thin routing skill.
5. Add catalog validation to affected-change selection and CI. Keep duplicate
   enforcement advisory until evaluation and 25-capsule requirements pass.
6. Route bounded implementation to Terra, final standard review to a separate
   Terra-high reviewer, high-risk review to Sol-high, and cheap read-only
   evidence work to Luna-low/medium under a fixed call envelope.

## Verification

- `pnpm --filter @zapna/repo-layout test`
- `pnpm --filter @zapna/execution-capsules test`
- `pnpm repo:catalog:validate --report json`
- `pnpm repo:context:eval`
- `pnpm repo:context --intent "reuse the generated TypeScript client" --format json`
- `pnpm repo:layout --report json`
- `pnpm repo:typecheck --report json`

## Rollout State

Catalog correctness and generated-document drift are blocking. Capability reuse
and model routing decisions are advisory until the evaluation thresholds and
25-task evidence requirement are both satisfied.
