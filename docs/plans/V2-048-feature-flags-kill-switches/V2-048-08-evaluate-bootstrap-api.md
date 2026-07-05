# V2-048 Evaluate Bootstrap API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement `/v1/flags/evaluate` and `/v1/flags/bootstrap` over the Go evaluator with strict-mode, client-safe filtering, TTL, and stale-client handling.
**Architecture:** Huma handlers translate V2-050 problem envelopes and generated OpenAPI schemas into evaluator calls. Public access is limited to client-safe flags; service/bearer callers may evaluate server-only flags only with server-derived context.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-050 problem envelope, V2-026 auth/capability boundary.

---

## Source Inputs

- Primary spec sections: API Contract Evaluation APIs, Functional Requirements FR-006, FR-008, FR-009, FR-018, Security and Privacy, Contract Tests
- Prior plans: `V2-048-06-evaluator-snapshot-runtime.md`, `V2-048-15-sdk-manifest-salt-lifecycle.md`

## Mandatory Worker Skills

- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/featureflags/evaluation_handlers.go`
- Create: `services/core/internal/featureflags/evaluation_handlers_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Create: `packages/api-contracts/fixtures/v2-048-evaluate.valid.json`
- Create: `packages/api-contracts/fixtures/v2-048-bootstrap.valid.json`

## Tasks

- [ ] Register `POST /v1/flags/evaluate` with request fields `flag_keys`, `context`, `include_metadata`, `strict`, and `exposure_mode`.
- [ ] Implement strict behavior: unknown, archived, or non-client-exposable key returns `422 flag.key_unknown` or `403 flag.scope_denied` with no partial `flags` object.
- [ ] Implement non-strict behavior: omit unknown keys from `flags` and list each fallback with code and fallback value.
- [ ] Reject request bodies containing phone, email, exact address, exact GPS, payment token, or free-form user input with `422 flag.context_invalid`.
- [ ] Register `GET /v1/flags/bootstrap` with env, surface, app/native/runtime/update-channel, optional SDK manifest version, and optional salt version query fields.
- [ ] Return `426 client.version_unsupported` when app/runtime/manifest/salt cannot safely evaluate active client-safe flags.
- [ ] Ensure bootstrap returns values, flag type, revision, client exposure, and TTL only; no server-only predicates or rule bodies.
- [ ] Apply API rate limits from the spec: evaluate 600/min per actor or IP, bootstrap 120/min per actor or IP.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/featureflags ./internal/httpserver ./internal/api -run "TestEvaluate|TestBootstrap|TestOpenAPI" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-048
corepack pnpm api:generate --report json --spec V2-048
corepack pnpm api:check-drift --report json --spec V2-048
```

Expected output:

- Handler tests prove strict/non-strict behavior, public client-safe filtering, server-only denial, PII rejection, and stale-client 426.
- API gates report V2-048 evaluate/bootstrap schemas and fixtures are valid and generated clients are current.

## Acceptance Criteria

- [ ] Evaluate and bootstrap schemas are published in OpenAPI and SDK packages.
- [ ] Client-safe responses never include server-only predicates or rule bodies.
- [ ] Stale app/runtime/manifest/salt versions receive safe 426 behavior.
