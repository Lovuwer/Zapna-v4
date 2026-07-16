# Phase 1 Stock Import And Catalog Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `superpowers:using-git-worktrees` before implementation, then use `superpowers:subagent-driven-development` (recommended) or `superpowers:executing-plans` to implement one worktree slice at a time. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Split the Phase 1 upload, parser, mapping, and canonical catalog specs into small worktree-ready implementation plans.
**Architecture:** V2-029 stores safe upload evidence, V2-033 stages parsed rows, V2-035 stores advisory mapping proposals, V2-025 approves publish, and V2-024 becomes the Zapna customer-visible catalog/stock authority. V2-032 remains the guardrail reference and is intentionally not duplicated here.
**Tech Stack:** Go 1.26.4, Huma v2, pgx v5, sqlc, Postgres 16.8, Node.js 22.16.0, pnpm 10.12.1, TypeScript 5.8.3, Redocly CLI, openapi-typescript.

---

## Source Specs

- `docs/specs/V2-024-universal-catalog-data-model.md`
- `docs/specs/V2-029-upload-service.md`
- `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`
- `docs/specs/V2-035-byo-erp-gemini-mapping-pipeline-sub-project-d.md`
- `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`
- Existing guardrail plans, amended for worktree use: `docs/plans/V2-032`

## Audited Delivery State

Audited on 2026-07-16 against `origin/main` and the existing worktrees:

| Spec | State | Required action |
|---|---|---|
| V2-024 | Implemented and merged; production evidence remains blocked | Consume as the canonical provider. Do not execute the legacy worktree plan again. |
| V2-029 | In progress; core merged; formal completion 9/13 | Resume `codex/v2-029-completion` and its existing Plan 00 order. |
| V2-032 | Implemented and merged; current-policy review refresh remains | Consume the guardrail provider. Keep review refresh separate from product implementation. |
| V2-033 | In progress off-main; Plans 01-08 implemented and slice-review-clean | The V2-029 merge is resolved locally at `73a69e8`; resume the branch, publish the accepted state, then continue Plans 09-21. |
| V2-035 | Planned; no implementation exists | Create one worktree after the V2-033 sample/handoff contract is merged. |
| V2-025 | Planned; no implementation or plan index exists | Create one worktree after V2-033, V2-035, and V2-068 Tranche A's stock-account/rebase provider; use the owning spec plus the central worktree contract until a bounded slice plan is accepted. |

## Mandatory Skills For Every Slice

- [ ] Use `ponytail` in full mode and stop at the smallest solution that extends the accepted foundations.
- [ ] Use codebase-memory-mcp graph tools before grep/file search for code discovery; run `index_repository` only if the project index is absent or stale.
- [ ] Use `superpowers:using-git-worktrees` before implementation; each spec gets one branch and isolated worktree, and its numbered tasks run serially there.
- [ ] Use `superpowers:test-driven-development` for every production behavior, route, gate, migration, worker, parser, and validator.
- [ ] Use `superpowers:systematic-debugging` before fixing failed tests, gate output, migration behavior, parser behavior, or API behavior.
- [ ] Use `superpowers:verification-before-completion` before claiming a slice, command, gate, or acceptance criterion is complete.
- [ ] Use `superpowers:requesting-code-review` after each worktree slice.
- [ ] Use `zapna-slice-review-verdict` for independent slice and production-readiness review; implementation agents cannot self-approve production readiness.

## Plan Files

| Plan | Scope | Delivery branch |
|---|---|---|
| `docs/plans/V2-024/V2-024-00-plan-index.md` | Published one-store catalog, listing, price, stock, publish ledger, snapshots, and visibility overlays | `codex/v2-024-pr` (merged; do not rerun) |
| `docs/plans/V2-029/V2-029-00-plan-index.md` | Stock sheet and product image upload metadata, finalize, scan, image variants, safe readiness checks, and the remaining completion lane | `codex/v2-029-completion` |
| `docs/plans/V2-033/V2-033-00-plan-index.md` | CSV/XLSX parser, immutable staged rows, safe samples, V2-025 handoff, and remaining delivery slices | `codex/v2-033-parser-staging` |
| `V2-035-gemini-suggestions-worktree-plan.md` | Deterministic and Gemini-assisted mapping suggestions, review decisions, and approved profiles | `codex/v2-035-mapping` |
| `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md` | Validate, preview, row decisions, protected approval, atomic V2-024 apply, and V2-068 stock rebase | `codex/v2-025-catalog-import` |

The older V2-024, V2-029, and V2-033 files beside this index are historical
planning references only. Their current per-spec plan indexes above control
execution and override legacy V2-048 or per-task-worktree instructions.

## Worktree Execution Rules

- [ ] Run each spec from its owning worktree and branch. Execute numbered tasks serially when they share runtime or generated files.
- [ ] Keep each branch scoped to the files listed by that task; do not opportunistically edit another spec's files.
- [ ] When two slices need the same generated file, the schema/route-owner slice produces the contract first, and later slices rebase rather than hand-editing generated artifacts.
- [ ] Resume the existing V2-029 and V2-033 branches. Do not create replacement worktrees for their completed slices.
- [ ] New V2-035 and V2-025 worktrees start from the latest accepted integration commit containing their hard providers, not the historical frozen execution baseline.
- [ ] Record verification evidence in the slice final report: exact command, exit code, pass/fail summary, and artifact path.
- [ ] If Postgres, object storage, scanner, Gemini credentials, generated client tooling, or an independent reviewer is unavailable, mark the slice blocked with the exact missing prerequisite.

## Global Out Of Scope

- [ ] Do not create a generic BYO ERP platform, connector marketplace, adapter registry, source certification platform, live POS/ERP transport, live Tally, ODBC, local-agent integration, public ERP endpoint, POS writeback, voucher push, ERP stock mutation, Frappe, ERPNext, POSNext, customer checkout dependency on POS data, AI direct publish, promotions, GST invoice automation, wallet, loyalty, route optimization, 3PL, or Meilisearch service.
- [ ] Do not let uploads, staged rows, Gemini suggestions, POS files, search projections, app caches, or support diagnostics become checkout authority.
- [ ] Do not bypass V2-004 tenant/outlet context, V2-026 capabilities, V2-050 route/generated-client conventions, audit, idempotency, RLS, privacy scrubbers, or V2-025 approval. V2-048 is not a Phase 1 dependency.

## Final Verification

Run after integrating all completed slices in a provisioned environment:

```powershell
corepack enable
corepack pnpm install --frozen-lockfile
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json
corepack pnpm api:generate --report json
corepack pnpm api:lint --report json
corepack pnpm api:check-drift --report json
corepack pnpm api:compat --report json
corepack pnpm flags:contract
corepack pnpm repo:test:unit --report json
corepack pnpm repo:typecheck --report json
corepack pnpm repo:production-ready -- --spec phase1-stock-import-catalog --report json
```

Expected output:

- All commands exit `0` in a fully provisioned environment.
- Integration tests that require `ZAPNA_TEST_DATABASE_URL`, object storage, scanner, or Gemini credentials either run successfully or report the exact missing prerequisite and keep the affected slice blocked.
- Independent review returns `APPROVE_PRODUCTION_READY` only when every required artifact is present; conditional approval counts as `BLOCK_NOT_PRODUCTION_READY`.

