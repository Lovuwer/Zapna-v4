# V2-032 Emergency Pause And Diagnostics Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement V2-032 emergency pause semantics and read-only support diagnostics without weakening security or hiding recovery views.
**Architecture:** Pause policy composes the V2-032 assertion runtime with V2-032-owned safe-disable behavior. The support diagnostics route reads guardrail events and derived state summaries only when the diagnostics guard and case-bound capability allow it.
**Tech Stack:** Go 1.26.4, Huma v2, V2-026 authz, V2-032 domain guards, V2-050 route metadata, Prometheus/OpenTelemetry fixtures.

---

## Source Inputs

- Primary spec sections: Feature Flags, State Machine, API Or Route Contract, Roles And Capabilities, Thought Experiments, Verification Evidence.
- Prior plans: `V2-032-02-source-truth-assertion-runtime.md` and `V2-032-03-guardrail-event-store.md`
- Existing auth and audit foundations: `services/core/internal/authz`, `services/core/internal/authstepup`, and `services/core/internal/audit`
- Existing observability gate: `scripts/repo/observability-gate.ts`
- Existing domain-guard registry entries use V2-032 `source_truth.*` names; V2-048 is not a dependency.

## Mandatory Worker Skills

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-with-tenant`.
- [x] Use `superpowers:zapna-pii-scrubber-india`.
- [x] Use `superpowers:systematic-debugging` before fixing failed pause, diagnostics, or observability tests.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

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
- Modify: the existing domain-guard registry using the current V2-032 pattern; do not consume V2-048 rollout, SDK, experiment, or kill-switch behavior.
- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `packages/api-contracts/openapi/storefront-api.v1.openapi.json`

## Tasks

- [x] Register V2-032 flags `source_truth.guardrail_checks.enabled`, `source_truth.import_emergency_pause`, and `source_truth.diagnostics.enabled` in the feature flag registry with the defaults from the spec.
- [x] Add a registry migration note or tombstone entry for any existing `byo_erp.*` source-truth/import flags so V2-032 active implementation uses `source_truth.*` only.
- [x] Extend the source-truth guardrail gate to fail when active V2-032 implementation reads `byo_erp.*` flags instead of the canonical `source_truth.*` flags.
- [x] Implement pause policy so `source_truth.import_emergency_pause = true` blocks new upload, parse, mapping, approve, and apply assertions.
- [x] Keep already published V2-024 catalog reads, existing orders, audit reads, support diagnostics, and repair paths readable while pause is active.
- [x] Make flag evaluation fail closed for unsafe mutating assertions and fail open only for already-published read diagnostics that do not mutate product state.
- [x] Register `GET /v1/support/source-truth/diagnostics/{store_id}/{outlet_id}` as read-only, support-capability protected, case-bound, and disabled unless `source_truth.diagnostics.enabled` is true.
- [x] Build diagnostics response with store/outlet, current derived authority state, recent event counts by guardrail code/result, latest safe refs, pause status, and support-safe next action labels.
- [x] Exclude raw rows, raw prompts, provider responses, POS payloads, object-store keys, signed URLs, phone, email, address, payment data, and free-form support/customer text from diagnostics.
- [x] Add audit for diagnostic reads using safe case reference and bounded event counts.
- [x] Add observability fixtures for `source_truth_guardrail_check_total`, `source_truth_guardrail_block_total`, `source_truth_import_pause_active`, and `source_truth_diagnostics_read_total`.
- [x] Extend observability gate to require bounded labels: `guardrail_code`, `result`, `source_spec`, and `env`; do not label by `safe_ref`, `store_id`, `outlet_id`, actor, phone, email, or file name.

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

- [x] Emergency pause stops new unsafe import/publish actions without hiding published records or recovery views.
- [x] Support diagnostics are read-only, case-bound, and disabled by default.
- [x] Feature flags cannot weaken security, auth, RLS, audit, idempotency, validation, or approval.
- [x] Metrics and diagnostics contain safe summaries only.

## Slice 05 Repair Verification Evidence

Fresh verification for the V2-032-05 repair pass was recorded under `artifacts/v2-032/slice05/`.

| Command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `Push-Location services/core; go test ./internal/sourcetruth -list "TestPause|TestDiagnostics|TestSourceTruthRoutesEmitRuntimeMetrics|TestSourceTruthDiagnostics"; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Listed concrete pause and diagnostics tests, including flag-off, snapshot-unavailable read-only diagnostics, derived authority-state, bounded audit, HTTP handler read-only, and pause fail-closed coverage. | `artifacts/v2-032/slice05/go-sourcetruth-test-list.log` |
| `Push-Location services/core; go test ./internal/sourcetruth -run "TestPause|TestDiagnostics" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Required pause and diagnostics tests passed. | `artifacts/v2-032/slice05/go-sourcetruth-pause-diagnostics.log` |
| `Push-Location services/core; go test ./internal/api ./internal/authz ./internal/audit ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Required API, authz, audit, and source-truth package tests passed. | `artifacts/v2-032/slice05/go-api-authz-audit-sourcetruth.log` |
| `corepack pnpm api:lint --report json --spec V2-032` | 0 | Required API lint passed `882` checks with `0` failures, including the support diagnostics route metadata and rate-limit policy. | `artifacts/v2-032/slice05/api-lint.log` |
| `corepack pnpm flags:contract` | 0 | Required flag contract passed `4` checks with `0` failures for canonical `source_truth.*` flags and tombstoned legacy `byo_erp.*` rows. | `artifacts/v2-032/slice05/flags-contract.log` |
| `corepack pnpm repo:observability -- --spec V2-032 --report json` | 0 | Required observability gate passed `5` checks with `0` failures for bounded source-truth metrics and labels. | `artifacts/v2-032/slice05/repo-observability.log` |
| `corepack pnpm repo:security -- --spec V2-032 --report json` | 0 | Required security gate passed `35` checks with `0` failures after plan/backlog updates; scanner artifacts were refreshed under `artifacts/security/`. | `artifacts/v2-032/slice05/repo-security-after-docs.log` |
| `corepack pnpm db:migration:check --report json --spec V2-032` | 0 | Affected DB gate passed `48` checks with `0` failures after adding the V2-032 support namespace and diagnostics route seed. | `artifacts/v2-032/slice05/db-migration-check.log` |
| `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` | 0 | Affected DB gate unit suite passed `108/108`. | `artifacts/v2-032/slice05/db-gate-test.log` |
| `Push-Location services/core; go test ./internal/apiversioning -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Affected API-versioning namespace and route inventory tests passed. | `artifacts/v2-032/slice05/go-apiversioning.log` |
| `Push-Location services/core; go test ./internal/httpserver ./cmd/core ./internal/observability -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Affected HTTP server, production bootstrap, and observability package tests passed. | `artifacts/v2-032/slice05/go-httpserver-cmd-observability.log` |
| `corepack pnpm api:generate --report json --spec V2-032` | 0 | OpenAPI snapshots, generated TypeScript client, and manifest regenerated. | `artifacts/v2-032/slice05/api-generate.log` |
| `corepack pnpm api:check-drift --report json --spec V2-032` | 0 | API drift check passed `5` checks with `0` failures. | `artifacts/v2-032/slice05/api-check-drift.log` |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` | 0 | API gate unit suite passed `63/63`. | `artifacts/v2-032/slice05/api-gate-test.log` |
| `node --experimental-strip-types --test scripts/repo/observability-gate.test.mjs` | 0 | Observability gate unit suite passed `22/22`. | `artifacts/v2-032/slice05/observability-gate-test.log` |
| `corepack pnpm source-truth:flow -- --spec V2-032 --report json` | 0 | Source-truth flow gate passed `23` checks with `0` failures. | `artifacts/v2-032/slice05/source-truth-flow.log` |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | Source-truth guardrail gate passed `154` checks with `0` failures after plan/backlog updates. | `artifacts/v2-032/slice05/source-truth-guardrail-after-docs.log` |
| `git -c core.whitespace=-cr-at-eol diff --check` | 0 | Diff whitespace check passed; Git emitted CRLF conversion warnings only. | `artifacts/v2-032/slice05/git-diff-check.log` |
| `corepack pnpm repo:test:unit --report json` | 0 | Repo unit suite passed `415/415`. | `artifacts/v2-032/slice05/repo-test-unit.log` |

Final review-repair evidence for the production fail-closed and diagnostics authority-state findings:

- `Push-Location services/core; go test ./cmd/core -run "TestProductionSourceTruthDiagnosticsRouteUsesConfiguredSupportTokenScope|TestProductionSourceTruthDiagnosticsRouteMissingConfigFailsClosed" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` exited `0`; production diagnostics support-token scope and missing-config fail-closed behavior passed in `artifacts/v2-032/slice05/go-cmd-core-diagnostics-production-final.log`.
- `Push-Location services/core; go test ./internal/sourcetruth -run "TestDiagnosticsDerivesCurrentAuthorityStateBeyondRecentCountsAndIgnoresWarnings|TestDiagnosticsCapsEventCountsToAPIContract" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` first exited `1` before the fix with the expected authority-state/count-cap failures, then exited `0` after the fix.
- `Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` exited `0`; full source-truth package passed in `artifacts/v2-032/slice05/go-sourcetruth-full-authority-fix.log`.
- `node --experimental-strip-types --test scripts/repo/db-gate.test.mjs` exited `0`; DB gate unit suite passed `108/108` in `artifacts/v2-032/slice05/db-gate-test-authority-fix.log`.
- `corepack pnpm db:migration:check --report json --spec V2-032` exited `0`; DB migration gate passed `48` checks with `0` failures in `artifacts/v2-032/slice05/db-migration-check-authority-fix.log`.
- `corepack pnpm api:lint --report json --spec V2-032`, `corepack pnpm api:generate --report json --spec V2-032`, and `corepack pnpm api:check-drift --report json --spec V2-032` each exited `0`; API lint passed `882/882`, generation completed, and drift passed `5/5` in the `*-authority-fix.log` artifacts.
- `corepack pnpm flags:contract`, `corepack pnpm repo:observability -- --spec V2-032 --report json`, `corepack pnpm source-truth:flow -- --spec V2-032 --report json`, `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json`, `corepack pnpm repo:security -- --spec V2-032 --report json`, and `corepack pnpm repo:test:unit --report json` each exited `0`; the refreshed authority-fix artifacts are under `artifacts/v2-032/slice05/`.
- `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` first exited `1` with the expected V2-032 sibling-route scope failure, then exited `0` after exact-route allowlisting in `artifacts/v2-032/slice05/api-gate-scope-fix.log`.
- `Push-Location services/core; go test ./cmd/core -run "TestProductionSourceTruthDiagnosticsRouteUsesConfiguredSupportTokenScope|TestProductionSourceTruthDiagnosticsRouteMissingConfigFailsClosed" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` first exited `1` with the expected wrong-case production diagnostics acceptance failure, then exited `0` after adding configured support-case binding in `artifacts/v2-032/slice05/go-cmd-core-diagnostics-case-fix.log`.
- `Push-Location services/core; go test ./cmd/core -run "TestProductionSourceTruthDiagnosticsRouteUsesConfiguredSupportTokenScope" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` first exited `1` with the expected wrong-outlet production diagnostics acceptance failure, then exited `0` after adding configured support-outlet binding in `artifacts/v2-032/slice05/go-cmd-core-diagnostics-outlet-fix.log`.
- `Push-Location services/core; go test ./internal/authz -run "TestEvaluateObjectPredicate.*SupportCase" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` exited `0`; exact support-case actor predicates passed in `artifacts/v2-032/slice05/go-authz-support-case-scope-fix.log`.
- `Push-Location services/core; go test ./internal/sourcetruth -run "TestDiagnosticsCapsPerBucketEventCountToAPIContract" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` first exited `1` with the expected `125` versus `100` per-bucket count failure, then exited `0` after saturating each diagnostics event-count bucket at the OpenAPI maximum in `artifacts/v2-032/slice05/go-sourcetruth-event-count-bucket-fix.log`.

Additional files outside the original Slice 05 owned list were required to keep the support diagnostics route valid end-to-end: `services/core/internal/httpserver`, `services/core/cmd/core`, `services/core/internal/authz`, `services/core/internal/observability`, `services/core/internal/apiversioning`, `services/core/internal/db/queries/v2_032_source_truth_guardrails.sql`, `services/core/internal/db/queries_v2_032.go`, `services/core/migrations/202607050032_v2_032_source_truth_guardrail_event.sql`, `scripts/repo/api-gate.ts`, and generated API artifacts. These touches bind the route to production auth including `ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_CASE_ID` and `ZAPNA_CORE_SOURCE_TRUTH_DIAGNOSTICS_SUPPORT_OUTLET_ID`, case-aware rate limits, runtime metrics, canonical `/v1/support` namespace/registry rows, exact V2-032 API lint paths, current authority-state support reads, and generated-client drift checks.

Production readiness was not evaluated or approved by this slice.
