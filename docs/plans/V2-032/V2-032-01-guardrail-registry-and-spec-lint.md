# V2-032 Guardrail Registry And Spec Lint Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Define the canonical V2-032 authority states, source specs, guardrail codes, and forbidden-scope lint used by implementation and reviewers.
**Architecture:** A small Go registry package is the runtime source for stable constants. A TypeScript repo gate scans Phase 1 specs, plans, and release evidence for required authority language and forbidden live ERP/POS platform scope.
**Tech Stack:** Go 1.26.4, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Node test runner.

---

## Source Inputs

- Primary spec: `docs/specs/V2-032-byo-erp-integration-foundation-external-system-of-record-mode.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Dependent specs: `docs/specs/V2-029-upload-service.md`, `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, `docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md`, `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`, and `docs/specs/V2-024-universal-catalog-data-model.md`

## Mandatory Worker Skills

- [x] Use `superpowers:using-git-worktrees` before implementation; create one isolated worktree and branch for this slice, then keep commits scoped to the owned files below.
- [x] Use `superpowers:test-driven-development`.
- [x] Use `superpowers:systematic-debugging` before fixing failed gate output.
- [x] Use `superpowers:zapna-pii-scrubber-india` for lint fixtures and reports.
- [x] Use `superpowers:verification-before-completion`.
- [x] Use `superpowers:requesting-code-review` after implementation verification.

## Owned Files And Directories

- Create: `services/core/internal/sourcetruth/registry.go`
- Create: `services/core/internal/sourcetruth/registry_test.go`
- Create: `scripts/repo/source-truth-guardrail-gate.ts`
- Create: `scripts/repo/source-truth-guardrail-gate.test.mjs`
- Create: `scripts/repo/fixtures/v2-032/phase1-authority.valid.md`
- Create: `scripts/repo/fixtures/v2-032/live-pos-authority.invalid.md`
- Modify: `package.json`

## Tasks

- [x] Add source spec constants for `V2-029`, `V2-033`, `V2-035`, `V2-025`, and `V2-024`.
- [x] Add authority state constants exactly matching the spec: `source_evidence_uploaded`, `source_evidence_staged`, `mapping_suggested`, `publish_review_pending`, `publish_approved_not_applied`, `zapna_published_authority`, and `import_paused`.
- [x] Add guardrail code constants exactly matching the spec: `guardrail.source_file_not_checkout_authority`, `guardrail.staged_row_not_checkout_authority`, `guardrail.ai_not_publish_authority`, `guardrail.approval_required_before_apply`, `guardrail.published_catalog_required_for_checkout`, `guardrail.pending_import_invisible_to_customer`, `guardrail.phase2_pos_not_phase1_blocker`, and `guardrail.domain_guard_cannot_weaken_security`.
- [x] Add Go tests proving every source spec, authority state, and guardrail code is stable, non-empty, unique, and spelled exactly as V2-032 defines it.
- [x] Implement `source-truth-guardrail-gate.ts` so `--spec V2-032 --report json` verifies required authority phrases in V2-029, V2-033, V2-035, V2-025, V2-024, V2-032, and `00-phase1-workflow-map.md`.
- [x] Make the gate fail when active Phase 1 docs or plans introduce live POS/ERP checkout authority, AI direct publish, local-agent integration, connector marketplace, POS writeback, Frappe, ERPNext, POSNext, live Tally, ODBC, voucher push, or ERP stock mutation.
- [x] Make the gate fail when a report contains raw stock rows, raw prompts, provider payloads, signed URLs, object-store keys, phone numbers, email addresses, addresses, or payment identifiers.
- [x] Add valid and invalid fixtures proving the gate passes required authority wording and fails forbidden-scope wording.
- [x] Add `source-truth:guardrail` to `package.json` with command `node --experimental-strip-types scripts/repo/source-truth-guardrail-gate.ts`.

## Verification Commands

```powershell
Push-Location services/core; go test ./internal/sourcetruth -run TestRegistry -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs
corepack pnpm source-truth:guardrail -- --spec V2-032 --report json
corepack pnpm repo:test:unit --report json
```

Expected output:

- Go registry tests pass and prove constants match V2-032 spellings.
- Gate unit tests pass for valid and invalid fixtures.
- `source-truth:guardrail` exits `0` and emits JSON evidence listing checked files, required phrases, forbidden phrase classes, and privacy scans.
- Repo unit tests include the new gate tests without failures.

## Acceptance Criteria

- [x] V2-032 constants are defined once in `services/core/internal/sourcetruth`.
- [x] Spec lint blocks forbidden Phase 1 live ERP/POS scope.
- [x] Gate output is privacy-safe and contains no raw import data.
- [x] The package script can be used by production-readiness evidence.
