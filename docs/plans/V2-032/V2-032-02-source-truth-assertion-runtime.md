# V2-032 Source Truth Assertion Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the minimal internal assertion runtime and `/v1/internal/source-truth/guardrails/check` route for tests and workers to verify authority rules.
**Architecture:** A pure Go policy evaluator maps proposed actions to `passed`, `warned`, or `blocked` decisions. The internal route uses existing V2-050 route metadata, V2-026 auth/capability boundaries, V2-004 tenant/outlet context, idempotency, and V2-032 guardrail constants.
**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-004 idempotency, V2-026 authz, V2-050 route records.

---

## Source Inputs

- Prior plan: `docs/plans/V2-032/V2-032-01-guardrail-registry-and-spec-lint.md`
- Existing route helpers: `services/core/internal/api/route_record.go`, `services/core/internal/api/openapi.go`, and `services/core/cmd/core/main.go`
- Existing route inventory and server wiring: `services/core/internal/apiversioning/route_scan.go` and `services/core/internal/httpserver/server.go`
- Existing auth and tenant helpers: `services/core/internal/authz/capability.go`, `services/core/internal/authz/object_predicate.go`, and `services/core/internal/db/tenant_context.go`
- Existing idempotency examples: `services/core/internal/apiversioning/admin_handlers.go`

## Mandatory Worker Skills

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-with-tenant`.
- [x] Use `superpowers:zapna-pii-scrubber-india`.
- [x] Use `superpowers:zapna-idempotency-pattern`.
- [x] Use `superpowers:systematic-debugging` before fixing failed runtime or route tests.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/sourcetruth/check.go`
- Create: `services/core/internal/sourcetruth/check_test.go`
- Create: `services/core/internal/sourcetruth/handlers.go`
- Create: `services/core/internal/sourcetruth/handlers_test.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/apiversioning/route_scan.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`
- Modify: `packages/api-client-ts/src/generated/core.ts`

## Tasks

- [x] Define `CheckRequest` with `store_id`, `outlet_id`, `source_spec`, `current_state`, `proposed_action`, `safe_ref`, and `request_context`.
- [x] Reject any request missing `store_id`, `outlet_id`, `source_spec`, `current_state`, `proposed_action`, or `safe_ref`.
- [x] Validate `safe_ref` accepts only stable references such as `upload:<id>`, `parse_run:<id>`, `mapping_run:<id>`, `import_run:<id>`, `listing:<id>`, `order:<id>`, and `flag:<key>`.
- [x] Block checkout authority attempts from `source_evidence_uploaded`, `source_evidence_staged`, `mapping_suggested`, `publish_review_pending`, and `publish_approved_not_applied`.
- [x] Pass checkout authority only when `current_state = zapna_published_authority` and `source_spec = V2-024`.
- [x] Block publish/apply attempts from V2-029, V2-033, or V2-035 unless V2-025 approval evidence is present in `request_context.approval_ref`.
- [x] Warn but do not block `phase2_pos_writeback_failure` because Phase 2 POS writeback is not a Phase 1 ordering blocker.
- [x] Block any feature-flag action that attempts to weaken auth, RLS, audit, idempotency, tenant/outlet checks, scan-clean requirements, validation, or approval.
- [x] Register `POST /v1/internal/source-truth/guardrails/check` as an internal route with service auth, idempotency required, no public route discovery leak, and problem+json errors.
- [x] Wire the route through the existing HTTP server registration path in `services/core/internal/httpserver/server.go`; do not create a parallel router or standalone service.
- [x] Extend route inventory tests so the internal source-truth route is versioned and auditable but excluded from public customer route discovery.
- [x] Return `guardrail_code`, `result`, `safe_ref`, `message`, and `evidence_ref`; do not return raw rows, raw prompts, object keys, signed URLs, POS payloads, or provider payloads.
- [x] Update OpenAPI and generated TypeScript clients through the existing API generation path.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/sourcetruth -run "TestCheck|TestHandler" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/api ./internal/authz ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-032
corepack pnpm api:generate --report json --spec V2-032
corepack pnpm api:check-drift --report json --spec V2-032
corepack pnpm api:compat --report json --spec V2-032
```

Expected output:

- Policy tests prove each stable guardrail code returns the expected `passed`, `warned`, or `blocked` result.
- Handler tests prove tenant/outlet context, idempotency, service auth, safe refs, and privacy-safe responses.
- API gates report the internal route is versioned, documented, generated, and excluded from public customer route discovery.

## Acceptance Criteria

- [x] Tests and workers have one internal assertion route for V2-032 authority checks.
- [x] The route cannot be used as a product workflow API or public ERP/POS integration API.
- [x] Pending uploads, staged rows, and AI suggestions are blocked as checkout authority.
- [x] V2-024 published authority is the only passing checkout authority state.

## Completion Evidence

- Verification evidence is recorded in `docs/release/production-readiness/v2-032/reviews/v2-032-review-findings-backlog.md` and raw artifacts under `artifacts/v2-032/slice02/`.
- Independent GPT-5.4 focused re-review returned `APPROVE_SLICE` from spec/compliance, code-quality, and security/privacy reviewers.
- Production readiness was not evaluated or approved by this slice.
