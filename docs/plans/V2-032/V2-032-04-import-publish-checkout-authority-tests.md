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

- [ ] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [ ] Use `superpowers:test-driven-development`.
- [ ] Use `superpowers:zapna-with-tenant`.
- [ ] Use `superpowers:zapna-pii-scrubber-india`.
- [ ] Use `superpowers:systematic-debugging` before fixing failed authority tests.
- [ ] Use `superpowers:verification-before-completion`.
- [ ] Use `superpowers:requesting-code-review` after implementation verification.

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

- [ ] Add authority matrix fixtures for upload evidence, staged rows, mapping suggestions, publish review pending, approved-not-applied import, published Zapna catalog, import pause, Phase 2 POS writeback failure, and feature flag weakening.
- [ ] Add Go matrix tests proving upload evidence returns `guardrail.source_file_not_checkout_authority` for checkout attempts.
- [ ] Add Go matrix tests proving staged rows return `guardrail.staged_row_not_checkout_authority` for checkout attempts.
- [ ] Add Go matrix tests proving AI suggestions return `guardrail.ai_not_publish_authority` for publish/apply attempts.
- [ ] Add Go matrix tests proving approval is required before apply with `guardrail.approval_required_before_apply`.
- [ ] Add Go matrix tests proving checkout passes only when the action reads V2-024 published records and returns `guardrail.published_catalog_required_for_checkout` for missing published authority.
- [ ] Add Go matrix tests proving pending imports remain invisible to customers with `guardrail.pending_import_invisible_to_customer`.
- [ ] Add Go matrix tests proving Phase 2 POS writeback failure is warned as `guardrail.phase2_pos_not_phase1_blocker`, not used to block Phase 1 customer ordering.
- [ ] Add Go matrix tests proving feature-flag attempts to weaken auth, RLS, audit, idempotency, tenant/outlet checks, validation, or approval are blocked with `guardrail.feature_flag_cannot_weaken_security`.
- [ ] Implement `source-truth-flow-gate.ts` to scan route metadata and OpenAPI files for forbidden customer-facing routes that read upload, parser, mapping, POS, ERP, or support-diagnostics resources as checkout authority.
- [ ] Add `source-truth:flow` to `package.json` with command `node --experimental-strip-types scripts/repo/source-truth-flow-gate.ts`.
- [ ] Extend `source-truth:guardrail` to call the flow gate when `--spec V2-032` is used.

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

## Acceptance Criteria

- [ ] V2-029 uploads are evidence only.
- [ ] V2-033 staged rows are not customer-visible authority.
- [ ] V2-035 Gemini/deterministic suggestions are proposal-only.
- [ ] V2-025 approval and V2-024 apply are required before catalog or stock changes become checkout authority.
- [ ] Phase 2 POS writeback cannot block Phase 1 customer ordering.
