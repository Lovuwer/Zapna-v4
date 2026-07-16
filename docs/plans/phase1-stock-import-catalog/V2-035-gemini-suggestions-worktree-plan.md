# V2-035 Gemini Suggestions Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:using-git-worktrees` before implementation, then use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement deterministic and optional Gemini-assisted mapping suggestions over V2-033 scrubbed samples, storing proposal data only until operator/backend approval.
**Architecture:** `internal/mapping` runs deterministic rules first, optionally calls an approved Gemini boundary behind flags, validates structured JSON responses, stores suggestions and profiles, and exposes approved profiles for V2-025. It never writes catalog, stock, checkout, order, payment, picker, or rider records.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3.

---

## Mandatory Worker Skills

- [ ] Use `ponytail` in full mode and stop at the smallest deterministic-first mapping implementation that satisfies the spec.
- [ ] Use `superpowers:using-git-worktrees` before implementation. Create one V2-035 worktree on branch `codex/v2-035-mapping`; execute the tasks below serially on that branch.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant` for mapping runs, suggestions, and profiles.
- [ ] Use `superpowers:zapna-idempotency-pattern` for mapping-run creation, suggestion decisions, profile creation, and activation.
- [ ] Use `superpowers:zapna-pii-scrubber-india` for prompts, samples, provider responses, logs, telemetry, support output, and evidence.
- [ ] Use `superpowers:systematic-debugging` before fixing failed mapping, provider, profile, or contract tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.
- [ ] Use `zapna-slice-review-verdict` for independent review.

## Task V2-035-01: Mapping Schema, RLS, And Queries

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/migrations/202607050035_v2_035_mapping_suggestions.sql`
- Create: `services/core/internal/db/queries/v2_035_mapping.sql`
- Modify: `services/core/sqlc.yaml`
- Create: `services/core/internal/db/queries_v2_035_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go`

- [ ] Write failing tests for `mapping_run`, `mapping_suggestion`, and `mapping_profile` constraints, tenant/outlet RLS, state transitions, confidence bounds, and active profile uniqueness.
- [ ] Store fields exactly from the spec: input snapshot hash, deterministic rules version, provider key, model id, response schema version, reviewed actor, field map, profile version, and source run refs.
- [ ] Ensure suggestion data is proposal-only and cannot be queried as catalog/stock authority.

Run:

```powershell
corepack pnpm db:migration:check --report json --spec V2-035
Push-Location services/core; go test ./internal/db -run 'TestV2035|TestRLS' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0` or a documented missing `ZAPNA_TEST_DATABASE_URL` blocker.

## Task V2-035-02: Domain Validators And State Machines

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/internal/mapping/types.go`
- Create: `services/core/internal/mapping/validation.go`
- Create: `services/core/internal/mapping/validation_test.go`
- Create: `services/core/internal/mapping/store.go`

- [ ] Write failing tests for allowed target fields, suggestion types, reason codes, confidence `0..100`, required field gaps, invalid states, snapshot hash validation, and profile version rules.
- [ ] Implement target fields exactly for product name, SKU/item code, barcode/PLU, brand, category, pack size, UOM, MRP, selling price, stock quantity, tax hints, active marker, and image reference.
- [ ] Return exact problem codes: `mapping.parse_run_not_staged`, `mapping.provider_disabled`, `mapping.provider_unavailable`, `mapping.structured_output_invalid`, `mapping.prompt_injection_detected`, `mapping.target_field_not_allowed`, `mapping.required_field_missing`, `mapping.approval_required`, `mapping.feature_disabled`.
- [ ] Prove validators do not call AI and do not write V2-024 records.

Run:

```powershell
Push-Location services/core; go test ./internal/mapping -run TestValidation -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-035-03: Deterministic Suggestions

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/internal/mapping/deterministic.go`
- Create: `services/core/internal/mapping/deterministic_test.go`
- Create: `services/core/internal/mapping/testdata/scrubbed_sample.json`

- [ ] Write failing tests for source-column mapping suggestions, display-name normalization, category hints, pack/UOM extraction, MRP/selling-price ambiguity, tax hints, active marker, image reference, and suspicious-row flags.
- [ ] Run deterministic rules before provider calls.
- [ ] Persist deterministic suggestions with confidence, reason code, source refs, and status `suggested`.
- [ ] Prove deterministic suggestions remain editable proposals and do not activate a profile or publish catalog.

Run:

```powershell
Push-Location services/core; go test ./internal/mapping -run TestDeterministic -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-035-04: Gemini Provider Boundary And Structured Output

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/internal/mapping/provider.go`
- Create: `services/core/internal/mapping/provider_fake.go`
- Create: `services/core/internal/mapping/provider_gemini.go`
- Create: `services/core/internal/mapping/provider_test.go`
- Create: `services/core/internal/mapping/prompt_safety.go`
- Create: `services/core/internal/mapping/prompt_safety_test.go`

- [ ] Write failing tests for `mapping.gemini.enabled` disabled behavior, fake provider, provider unavailable, prompt-injection detection, malformed JSON, free-form prose, schema drift, unknown fields, unknown target field, and raw prompt/response redaction.
- [ ] Implement an approved backend provider interface with `provider_key` values `none`, `fake`, and Gemini provider key only.
- [ ] Validate structured JSON output against `response_schema_version` before storing suggestions.
- [ ] Reject provider outputs that include write actions, tools, RAG/web browsing, object keys, signed URLs, raw uploads, customer/order/payment/staff data, or unknown fields.

Run:

```powershell
Push-Location services/core; go test ./internal/mapping -run 'TestProvider|TestPromptSafety' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`; live Gemini credentials are not required because the fake provider covers deterministic contract tests.

## Task V2-035-05: Mapping Run And Suggestion Review APIs

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/internal/mapping/handlers.go`
- Create: `services/core/internal/mapping/handlers_test.go`
- Create: `services/core/internal/mapping/postgres_store.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/api/problem.go`

- [ ] Write failing tests for `POST /v1/mapping/runs`, `GET /v1/mapping/runs/{mapping_run_id}`, `GET /v1/mapping/runs/{mapping_run_id}/suggestions`, and `POST /v1/mapping/suggestions/{suggestion_id}/decision`.
- [ ] Require `Idempotency-Key` on mutating APIs.
- [ ] Gate run creation with `mapping.suggestions.enabled`; gate provider calls with `mapping.gemini.enabled`.
- [ ] Allow only accept, edit, or reject decisions with reviewer actor, audit-safe diff, target-field validation, and idempotent replay.

Run:

```powershell
Push-Location services/core; go test ./internal/mapping ./internal/httpserver -run 'TestMappingRunAPI|TestSuggestionDecisionAPI' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-035-06: Profile Creation, Activation, And V2-025 Read

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Create: `services/core/internal/mapping/profile.go`
- Create: `services/core/internal/mapping/profile_test.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/api/openapi.go`

- [ ] Write failing tests for `POST /v1/mapping/runs/{mapping_run_id}/profiles`, `POST /v1/mapping/profiles/{mapping_profile_id}/activate`, and `GET /v1/internal/mapping/profiles/{mapping_profile_id}`.
- [ ] Require reviewed suggestions and approval before candidate profile creation.
- [ ] Gate activation with `mapping.profile.activation.enabled`; supersede previous active profiles under tenant/store/outlet scope.
- [ ] Prove V2-025 reads approved active profiles without AI calls and without catalog/stock writes.

Run:

```powershell
Push-Location services/core; go test ./internal/mapping -run 'TestProfile|TestActivation|TestInternalProfileRead' -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Expected: exit `0`.

## Task V2-035-07: Contracts, Flags, Evidence, And Review

**Worktree:** V2-035 delivery worktree on branch `codex/v2-035-mapping`

**Files:**
- Modify: `packages/api-contracts/openapi/core.v1.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`
- Modify: the existing domain-guard registry using the current repository pattern; do not consume V2-048 rollout, experiment, SDK, or kill-switch behavior.
- Modify: `scripts/repo/api-gate.ts`
- Modify: `scripts/repo/observability-gate.ts`
- Create: `docs/release/production-readiness/v2-035/reviewer-packet.md`

- [ ] Add exact V2-035 routes, operation IDs, generated client surface, and domain guards.
- [ ] Register domain guards: `mapping.suggestions.enabled`, `mapping.gemini.enabled`, `mapping.profile.activation.enabled`, `mapping.emergency_stop`.
- [ ] Add evidence for schema validation, fake provider, Gemini-disabled, prompt injection, malformed JSON, unknown target field, low confidence, profile activation, RLS denial, idempotency replay, and safe logging.
- [ ] Request independent review using `zapna-slice-review-verdict`.

Run:

```powershell
corepack pnpm api:generate --report json --spec V2-035
corepack pnpm api:lint --report json --spec V2-035
corepack pnpm api:check-drift --report json --spec V2-035
corepack pnpm api:compat --report json --spec V2-035
corepack pnpm flags:contract
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
```

Expected: exit `0`; production readiness remains blocked until independent review returns `APPROVE_PRODUCTION_READY`.

## Out Of Scope

- [ ] Do not implement AI direct publish, autonomous provider tool writes, RAG/web browsing, vector search, provider marketplace, catalog writes, stock writes, checkout/order/payment/fulfillment behavior, POS writeback, connector marketplace, Frappe, ERPNext, POSNext, live Tally, ODBC, local-agent integration, or direct provider calls outside the approved backend boundary.
