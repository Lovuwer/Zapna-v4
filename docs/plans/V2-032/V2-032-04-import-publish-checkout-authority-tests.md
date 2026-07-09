# V2-032 Import Publish Checkout Authority Tests Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Prove the Phase 1 stock-import-to-publish lane never treats uploads, staged rows, AI suggestions, or POS files as checkout authority.
**Architecture:** Cross-flow tests exercise the V2-032 assertion runtime with representative actions from V2-029, V2-033, V2-035, V2-025, and V2-024. Static gates verify dependent specs and implementation routes preserve the authority progression.
**Tech Stack:** Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3.

---

## Source Inputs

- Primary spec thought experiments and verification evidence sections.
- Dependent specs: V2-029 upload, V2-033 parser/staging, V2-035 mapping suggestions, V2-025 publish approval/apply, and V2-024 published catalog/stock.
- Prior plans: `V2-032-01-guardrail-registry-and-spec-lint.md`, `V2-032-02-source-truth-assertion-runtime.md`, and `V2-032-03-guardrail-event-store.md`

## Mandatory Worker Skills

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:zapna-with-tenant`.
- [x] Use `superpowers:zapna-pii-scrubber-india`.
- [x] Use `superpowers:systematic-debugging` before fixing failed authority tests.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/sourcetruth/authority_matrix_test.go`
- Create: `services/core/internal/sourcetruth/fixtures/authority_matrix.json`
- Create: `scripts/repo/source-truth-flow-gate.ts`
- Create: `scripts/repo/source-truth-flow-gate.test.mjs`
- Create: `scripts/repo/fixtures/v2-032/checkout-from-published.valid.json`
- Create: `scripts/repo/fixtures/v2-032/checkout-from-staged-row.invalid.json`
- Modify: `scripts/repo/source-truth-guardrail-gate.ts`
- Modify: `package.json`

## Tasks

- [x] Add authority matrix fixtures for upload evidence, staged rows, mapping suggestions, publish review pending, approved-not-applied import, published Zapna catalog, import pause, Phase 2 POS writeback failure, and feature flag weakening.
- [x] Add Go matrix tests proving upload evidence returns `guardrail.source_file_not_checkout_authority` for checkout attempts.
- [x] Add Go matrix tests proving staged rows return `guardrail.staged_row_not_checkout_authority` for checkout attempts.
- [x] Add Go matrix tests proving AI suggestions return `guardrail.ai_not_publish_authority` for publish/apply attempts.
- [x] Add Go matrix tests proving approval is required before apply with `guardrail.approval_required_before_apply`.
- [x] Add Go matrix tests proving checkout passes only when the action reads V2-024 published records and returns `guardrail.published_catalog_required_for_checkout` for missing published authority.
- [x] Add Go matrix tests proving pending imports remain invisible to customers with `guardrail.pending_import_invisible_to_customer`.
- [x] Add Go matrix tests proving Phase 2 POS writeback failure is warned as `guardrail.phase2_pos_not_phase1_blocker`, not used to block Phase 1 customer ordering.
- [x] Add Go matrix tests proving feature-flag attempts to weaken auth, RLS, audit, idempotency, tenant/outlet checks, validation, or approval are blocked with `guardrail.domain_guard_cannot_weaken_security`.
- [x] Implement `source-truth-flow-gate.ts` to scan route metadata and OpenAPI files for forbidden customer-facing routes that read upload, parser, mapping, POS, ERP, or support-diagnostics resources as checkout authority.
- [x] Add `source-truth:flow` to `package.json` with command `node --experimental-strip-types scripts/repo/source-truth-flow-gate.ts`.
- [x] Extend `source-truth:guardrail` to call the flow gate when `--spec V2-032` is used.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/sourcetruth -run "TestAuthorityMatrix" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --experimental-strip-types --test scripts/repo/source-truth-flow-gate.test.mjs
corepack pnpm source-truth:flow -- --spec V2-032 --report json
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm repo:test:unit --report json
```

Expected output:

- Go matrix tests cover every V2-032 stable guardrail code.
- Flow gate exits `0` and reports no route, OpenAPI operation, fixture, or generated-client contract uses pending import evidence as checkout authority.
- Invalid fixture tests prove staged-row checkout authority and live POS checkout authority are blocked.

## Slice 04 Repair Verification Evidence

| Command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `Push-Location services/core; go test ./internal/sourcetruth -run "TestAuthorityMatrix" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Go authority matrix passed and covers all eight stable V2-032 guardrail codes without `[no tests to run]`. | n/a |
| `node --experimental-strip-types --test scripts/repo/source-truth-flow-gate.test.mjs` | 0 | Flow gate test suite passed `22/22`, including regressions for weak safe-ref schemas, standard OpenAPI examples maps, OpenAPI response examples, generated-client request/response examples, scoped route metadata, fixture privacy, metadata-field artifact privacy, India identity-shaped leaks, UUID-only artifact refs, guardrail embedding, package script, and CLI JSON output. | n/a |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json --out artifacts/v2-032/slice04/source-truth-guardrail-final.json` | 0 | Final post-doc guardrail gate passed `150` checks with `0` failures and included embedded Slice 04 flow checks. | `artifacts/v2-032/slice04/source-truth-guardrail-final.json` |
| `corepack pnpm source-truth:flow -- --spec V2-032 --report json --out artifacts/v2-032/slice04/source-truth-flow-final.json` | 0 | Final flow gate passed `23` checks with `0` failures across authority matrix, checkout fixtures, OpenAPI, generated client, route metadata, and Slice 04 artifact privacy. | `artifacts/v2-032/slice04/source-truth-flow-final.json` |
| `corepack pnpm api:generate` | 0 | OpenAPI snapshot, compatibility aliases, TypeScript client, and manifest regenerated from the repaired Go OpenAPI example source. | `packages/api-contracts/openapi/storefront-api.v1.openapi.json`, `packages/api-contracts/openapi/core.v1.json`, `packages/api-client-ts/src/generated/core.ts`, `packages/api-client-ts/openapi-client-manifest.json` |
| `corepack pnpm api:check-drift` | 0 | API drift gate passed `5` checks with `0` failures; OpenAPI snapshots, generated client, and manifest are current. | n/a |
| `corepack pnpm api:lint` | 0 | API lint gate passed `859` checks with `0` failures, including the internal source-truth assertion route metadata and examples. | n/a |
| `corepack pnpm repo:test:unit --report json` | 0 | Repo unit suite passed `409/409`, including Slice 04 flow tests and the existing source-truth guardrail tests. | n/a |
| `Push-Location services/core; go test ./internal/sourcetruth -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }` | 0 | Full `internal/sourcetruth` package passed. | n/a |
| `Push-Location services/core; go test ./internal/api -run "TestOpenAPISourceTruthGuardrailCheckContract|TestOpenAPIRouteKeys" -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Focused OpenAPI source-truth contract tests passed. | n/a |
| `Push-Location services/core; go test ./internal/api -count=1; $code=$LASTEXITCODE; Pop-Location; exit $code` | 0 | Full `internal/api` package passed. | n/a |
| `node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs` | 0 | Existing source-truth guardrail test suite passed `41/41` after embedding flow checks. | n/a |
| `corepack pnpm repo:typecheck --report json` | 0 | TypeScript typecheck passed `1` check with `0` failures. | n/a |
| `git diff --check` | 0 | Diff whitespace check passed; Git emitted CRLF conversion warnings only. | n/a |

## Acceptance Criteria

- [x] V2-029 uploads are evidence only.
- [x] V2-033 staged rows are not customer-visible authority.
- [x] V2-035 Gemini/deterministic suggestions are proposal-only.
- [x] V2-025 approval and V2-024 apply are required before catalog or stock changes become checkout authority.
- [x] Phase 2 POS writeback cannot block Phase 1 customer ordering.
