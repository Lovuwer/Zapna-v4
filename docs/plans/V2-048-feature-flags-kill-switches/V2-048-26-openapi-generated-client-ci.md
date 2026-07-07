# V2-048 OpenAPI Generated Client CI Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Publish V2-048 OpenAPI schemas, problem codes, generated TypeScript clients, fixtures, and CI compatibility gates.
**Architecture:** API contract files remain the generated-client source of truth for SDKs and UI surfaces. CI validates schema lint, generation, drift, compatibility, strict-mode errors, idempotency replay responses, and old-client behavior.
**Tech Stack:** OpenAPI 3.1, Redocly CLI, openapi-typescript, Node.js 22.16.0, TypeScript 5.8.3.

---

## Source Inputs

- Primary spec sections: API Contract, Contract Tests, Acceptance Criteria item 3, NFR generated/released together, Rollout Plan items 4 and 5
- Existing files: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, `packages/api-client-ts/src/generated/core.ts`, `scripts/repo/api-gate.ts`, `packages/api-client-ts/openapi-client-manifest.json`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for contract fixtures.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: `packages/api-client-ts/openapi-client-manifest.json`
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/api-gate.test.mjs`
- Create: `packages/api-contracts/fixtures/v2-048-problem-codes.valid.json`
- Create: `packages/api-contracts/fixtures/old-client-flags-compatibility.v1.json`

## Tasks

- [ ] Add OpenAPI schemas for evaluation context, rule predicate, evaluate, bootstrap, exposure, conversion, admin create/revision/activate/pause/archive/emergency-disable, approval request/decision, support status, telemetry query, strict-mode errors, and idempotency replay.
- [ ] Add stable problem codes including `flag.key_unknown`, `flag.scope_denied`, `flag.context_invalid`, `flag.compliance_policy_violation`, `flag.compliance_disable_forbidden`, `feature.disabled`, `feature_experiment.conversion_not_allowed`, `feature_experiment.conversion_identity_conflict`, `client.version_unsupported`, and V2-004 idempotency errors.
- [ ] Add JSON fixtures for every request/response body shown in the API Contract section.
- [ ] Generate TypeScript clients and update client manifest with V2-048 routes.
- [ ] Add API gate checks that reject server-only fields in bootstrap/client-safe schemas.
- [ ] Add strict-mode contract test proving unknown/archived/non-client-exposable keys return no partial flags.
- [ ] Add old-client compatibility fixture for cache TTL, unknown flags, stale salt, and 426 min-version response.

## Verification Commands

```powershell
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm api:generate --report json --spec V2-048
corepack pnpm api:check-drift --report json --spec V2-048
corepack pnpm api:compat --report json --spec V2-048
node --experimental-strip-types --test scripts/repo/api-gate.test.mjs
corepack pnpm --filter @zapna/api-client-ts test
```

Expected output:

- API gates exit `0` and report V2-048 schemas, fixtures, generated clients, compatibility, and drift checks pass.
- Generated TypeScript client tests compile and exercise V2-048 request/response shapes.

## Acceptance Criteria

- [ ] All V2-048 API schemas are published and generated.
- [ ] Generated clients compile and are the required API source for SDKs/UI surfaces.
- [ ] Old-client compatibility and strict-mode behavior are covered by CI.
