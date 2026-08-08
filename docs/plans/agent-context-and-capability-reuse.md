# Agent Context and Capability Reuse Implementation Plan

## Goal

Give repository-managed agents a compact, deterministic map of existing
capability owners before implementation begins, then use capsule evidence and
structural checks to prevent unjustified parallel implementations.

## Delivery

1. Extend `tools/repo-layout` with manifest validation, generated catalog
   output, intent retrieval, SHA-bound graph enrichment, and a 30-intent
   evaluation harness.
2. Catalog the initial API, tenant/database, route, import, upload, payment,
   idempotency, OTP, and PII-scrubbing boundaries without moving product code.
3. Extend execution capsules additively to `execution-capsule.v2` while
   retaining v1 compatibility.
4. Add the repository `zapna-module-discovery` skill for coordinator and
   subagent task preparation.
5. Add catalog validation to affected-change selection and CI. Keep duplicate
   enforcement advisory until evaluation and 25-capsule requirements pass.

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
decisions are advisory until the evaluation thresholds and 25-capsule evidence
requirement are both satisfied.
