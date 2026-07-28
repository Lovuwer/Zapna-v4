# V2-033 Import Kind OpenAPI And Generated Client Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` for the review checkpoint. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 28 for additive contract fidelity, generated-client integrity, request-authority containment, safe examples, and accurate drift detection.

**Architecture:** An independent read-only `codex-auto-review` reviewer at `high` compares the runtime DTOs, route metadata, OpenAPI snapshots, generated TypeScript, manifests, and negative gate fixtures. Confirmed P0-P2 findings return to the Plan 28 owner for minimal repair and fresh review.

**Tech Stack:** `codex-auto-review` (`high`), V2-050 API gates, OpenAPI/generated-client diffs, `zapna-slice-review-verdict`.

---

## Review Inputs And Artifacts

- Input: active V2-033 and V2-050 specs, foundation guide, Plans 26-29,
  V2-050 Plans 09-10 and their exact reviewed heads/verdicts, exact Plan 28
  commit/base, generation report, both named API compatibility artifacts,
  Plan 09 ordinary-set/digest evidence, and artifact hashes.
- Coordinator records after the read-only review:
  `docs/release/production-readiness/v2-033/reviews/28-import-kind-contracts/review.md`,
  `finding-resolution.json`, and `verification-commands.json`.

## Review Tasks

- [ ] Record independent reviewer model `codex-auto-review`, effort `high`, exact reviewed head/base, and read-only scope.
- [ ] Compare the five route methods, paths, operation IDs, status codes, auth/capability/idempotency/internal-version metadata, request schemas, and response schemas before and after Plan 28.
- [ ] Confirm the only intentional public-contract addition is the required closed response field `import_kind: stock_sheet | fresh_produce_sheet` on create result, summary, row-list lineage, sample, and handoff.
- [ ] Confirm kind is absent from create input, parameters, row objects, cursor data, queue contracts, and every client-controlled authority surface.
- [ ] Compare runtime, all applicable OpenAPI snapshots, generated TypeScript/export manifest, examples, and API gate inventories for exact agreement.
- [ ] Mutate each negative fixture class: missing/open/unknown kind, request kind, stale client, snapshot mismatch, invalid example, internal-route exposure, and forbidden upload/catalog authority. Every mutation must fail the owning gate.
- [ ] Confirm generation used the existing V2-050 tools, no generated artifact was hand-edited, and the compatibility result is additive for old clients.
- [ ] Verify Plan 27 approved the exact Plan 26 head and V2-050 Plan 10 approved the exact Plan 09 head, and all required commits are ancestors of Plan 28.
- [ ] Inspect the two named Plan 28 V2-050 and V2-033 compatibility JSON artifacts. Each `required_response_exception_changes` subset must contain exactly the eight authorized response additions, every entry must carry the exact named ID, and `required_response_exception_ids` must equal `["v2_033_import_kind_required_response_addition_v1"]`. Separately compare each `ordinary_compatibility_changes` canonical set/digest to its Plan 09 pre-Plan-28 evidence. `not_applicable`, a missing/extra tagged entry or ID, a changed ordinary set/digest, or unrelated drift blocks the slice.
- [ ] Report findings first with severity, file/line, proof, failure class, and required invariant. Prove or reproduce P0-P2 findings before repair; re-run affected gates and obtain fresh `codex-auto-review`.
- [ ] Record non-material P3 observations without blocking.
- [ ] After the reviewer returns, the coordinator transcribes the immutable
  reviewer output and evidence ledger into the named artifacts without
  changing the verdict or reviewer identity.

## Focused Cloud Verification

Reuse Plan 28's ledger unless testing a concrete hypothesis. The bounded checkpoint is:

```powershell
node --experimental-strip-types --test --test-name-pattern "V2-033|import_kind" scripts/repo/api-gate.test.mjs packages/api-client-ts/src/client.test.mjs
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:check-drift --report json --spec V2-033
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-050
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
corepack pnpm api:compat --report json --spec V2-033
exit $LASTEXITCODE
```

Every reproduction runs only through `zapna-cloud-worker` and records exact source/artifact bindings.

## Verdict And Acceptance Criteria

- [ ] No valid unresolved P0-P2 contract, generation, request-authority, example, compatibility, or gate finding remains.
- [ ] The actual V2-050 and V2-033 reports prove their exception subsets contain exactly eight tagged additions with only the exact named ID, while their separate ordinary sets equal Plan 09 evidence; Plan 09's earlier `not_applicable` exception state is not reused as consumer evidence.
- [ ] Record `slice_scope_verdict: APPROVE_SLICE_SCOPE` only against the exact review-clean Plan 28 head.
- [ ] Record `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; shared contract compatibility alone is not full production approval.
- [ ] Plan 30 may start only after this checkpoint approves.
