# V2-032 Emergency Pause And Diagnostics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement V2-032 emergency pause semantics and read-only support diagnostics without weakening security or hiding recovery views.
**Architecture:** Pause policy composes the V2-032 assertion runtime with V2-048-style safe-disable behavior. The support diagnostics route reads guardrail events and derived state summaries only when the diagnostics flag and case-bound capability allow it.
**Tech Stack:** Go 1.26.4, Huma v2, V2-026 authz, V2-048-compatible flags, V2-050 route metadata, Prometheus/OpenTelemetry fixtures.

---

## Source Inputs

- Primary spec sections: Feature Flags, State Machine, API Or Route Contract, Roles And Capabilities, Thought Experiments, Verification Evidence.
- Prior plans: `V2-032-02-source-truth-assertion-runtime.md` and `V2-032-03-guardrail-event-store.md`
- Existing auth and audit foundations: `services/core/internal/authz`, `services/core/internal/authstepup`, and `services/core/internal/audit`
- Existing observability gate: `scripts/repo/observability-gate.ts`
- Existing feature flag registry ownership: `docs/plans/V2-048-feature-flags-kill-switches`

## Mandatory Worker Skills

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before fixing failed pause, diagnostics, or observability tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/sourcetruth/pause.go`
- Create: `services/core/internal/sourcetruth/pause_test.go`
- Create: `services/core/internal/sourcetruth/diagnostics.go`
- Create: `services/core/internal/sourcetruth/diagnostics_test.go`
- Modify: `services/core/internal/sourcetruth/handlers.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `scripts/repo/observability-gate.ts`
- Modify: `scripts/repo/observability-gate.test.mjs`
- Modify: feature flag registry file owned by V2-048; resolve through `docs/plans/V2-048-feature-flags-kill-switches` before editing.
- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`

## Tasks

- [ ] Register V2-032 flags `source_truth.guardrail_checks.enabled`, `source_truth.import_emergency_pause`, and `source_truth.diagnostics.enabled` in the feature flag registry with the defaults from the spec.
- [ ] Add a registry migration note or tombstone entry for any existing `byo_erp.*` source-truth/import flags so V2-032 active implementation uses `source_truth.*` only.
- [ ] Extend the source-truth guardrail gate to fail when active V2-032 implementation reads `byo_erp.*` flags instead of the canonical `source_truth.*` flags.
- [ ] Implement pause policy so `source_truth.import_emergency_pause = true` blocks new upload, parse, mapping, approve, and apply assertions.
- [ ] Keep already published V2-024 catalog reads, existing orders, audit reads, support diagnostics, and repair paths readable while pause is active.
- [ ] Make flag evaluation fail closed for unsafe mutating assertions and fail open only for already-published read diagnostics that do not mutate product state.
- [ ] Register `GET /v1/support/source-truth/diagnostics/{store_id}/{outlet_id}` as read-only, support-capability protected, case-bound, and disabled unless `source_truth.diagnostics.enabled` is true.
- [ ] Build diagnostics response with store/outlet, current derived authority state, recent event counts by guardrail code/result, latest safe refs, pause status, and support-safe next action labels.
- [ ] Exclude raw rows, raw prompts, provider responses, POS payloads, object-store keys, signed URLs, phone, email, address, payment data, and free-form support/customer text from diagnostics.
- [ ] Add audit for diagnostic reads using safe case reference and bounded event counts.
- [ ] Add observability fixtures for `source_truth_guardrail_check_total`, `source_truth_guardrail_block_total`, `source_truth_import_pause_active`, and `source_truth_diagnostics_read_total`.
- [ ] Extend observability gate to require bounded labels: `guardrail_code`, `result`, `source_spec`, and `env`; do not label by `safe_ref`, `store_id`, `outlet_id`, actor, phone, email, or file name.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/sourcetruth -run "TestPause|TestDiagnostics" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/api ./internal/authz ./internal/audit ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm api:lint --report json --spec V2-032
corepack pnpm flags:contract
corepack pnpm repo:observability -- --spec V2-032 --report json
corepack pnpm repo:security -- --spec V2-032 --report json
```

Expected output:

- Pause tests prove new unsafe import actions are blocked and published reads, audit, support, and repair paths remain visible.
- Diagnostics tests prove flag-off denial, missing case denial, wrong tenant/outlet denial, privacy-safe response shaping, and read-only behavior.
- Observability gate reports bounded metrics, no high-cardinality labels, and no PII in fixtures.

## Acceptance Criteria

- [ ] Emergency pause stops new unsafe import/publish actions without hiding published records or recovery views.
- [ ] Support diagnostics are read-only, case-bound, and disabled by default.
- [ ] Feature flags cannot weaken security, auth, RLS, audit, idempotency, validation, or approval.
- [ ] Metrics and diagnostics contain safe summaries only.
