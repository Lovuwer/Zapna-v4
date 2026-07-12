# V2-029 Plan 07 Verification

**Slice:** `V2-029-07-openapi-generated-client-contract-gates`

**Status:** Complete; Phase A and Phase B verified with independent review clean.

**Phase A verified at (UTC):** `2026-07-12T04:27:09.5366688Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Phase A implementation commit:** `0f6132a8c8a6a8266bf34162f6ef544eee834f71`

**Phase B verified at (UTC):** `2026-07-12T16:53:39.9699215Z`

**Phase B implementation commits:** `23f4cfbb8770e6350506a924b4c3399ed4f99fe6`, `8a3652f726d4d26d0324734fca13ed8d4212e02b`, `2006bfcec1960c9c335b9490e54e0df82c1db6bb`, and `377204d10a3ca8d4d21909499b736f7367953c6f`

**Phase B evidence/status commit:** `b2b7f30ab56a1a7ec984eba254008cf6e2b2dac2`

## Foundation And Scope Evidence

- Owning work: Plan 07 Phase A API-gate dispatch, canonical route-root recognition, and namespace surface parity only.
- Foundations extended: V2-050 API-gate routing, V2-024 exact accepted catalog routes, and Plan 02's V2-029 namespace persistence/runtime entries.
- Shared logic: V2-024-owned exact paths are separated from its V2-004 compatibility fallback, and V2-029 composes those exact paths with the current canonical route policy. No copied route inventory or second namespace source was added.
- Canonical namespace truth remains in Plan 02's `202607100030_v2_029_api_namespaces.sql` and `apiversioning.CanonicalNamespacePrefixes`. Phase A adds verification, not another registry.
- Forbidden dependencies: no V2-048 rollout/flag/SDK dependency, generated internal client, POS/ERP adapter, local agent, Frappe-family runtime, payment-provider drift, or other forbidden Phase 1 scope.
- At the Phase A checkpoint, contract snapshots, final route records, generated-client changes, and the full verdict were correctly deferred until Plans 04 and 06 exposed their final operations and DTOs.

## Test-First And Review-Driven Evidence

| Scenario | RED evidence | GREEN evidence |
| --- | --- | --- |
| V2-029 gate dispatch | `node --experimental-strip-types --test --test-name-pattern "V2-029|V2-050" scripts/repo/api-gate.test.mjs` exited 1 because V2-029 fell through to V2-004 and rejected `/v1/uploads/stock-sheets`. | V2-029 emits `API-LINT-V2-029-ROUTE-ROOT`, accepts canonical upload/internal paths, and the focused suite passes. |
| Current storefront composition | The first real `api:lint --spec V2-029` run exited 1 with four false failures for already accepted V2-024 catalog operations. | V2-029 composes V2-024-owned exact paths with the current canonical policy; the real lint gate passes 1,047 checks. |
| Legacy fallback isolation | The Luna finding was reproduced by a focused test: `/v1/public/catalog` was incorrectly accepted under V2-029. | V2-024-owned exact paths are now separate from the V2-004 fallback; V2-029 rejects `/v1/public/*`, `/v1/system/*`, arbitrary `/v1/version`, adjacent upload roots, and unrelated namespaces. |
| Namespace surface parity | Plan 02 already persisted and registered `/v1/uploads` and `/v1/internal`; the new runtime parity test initially passed, confirming reuse rather than reimplementation. | `BuildRouteInventory` preserves route namespace metadata and derives exactly `uploads` and `internal` surfaces. |

## Fresh Phase A Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `node --experimental-strip-types --test --test-name-pattern "V2-029|V2-050" scripts/repo/api-gate.test.mjs` | 0 | 15 passed, 0 failed after final review remediation. | Console TAP captured in the implementation session. |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` | 0 | 68 passed, 0 failed after final review remediation. | Console TAP captured in the implementation session. |
| `go test ./internal/apiversioning -count=1` from `services/core` | 0 | Package passed in 3.927 seconds; includes migration contract, runtime surface parity, and registry behavior. | Console output captured in the implementation session. |
| `go vet ./internal/apiversioning` from `services/core` | 0 | No findings. | Console output captured in the implementation session. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | Gate passed: 1,047 passed, 0 failed. | Structured JSON console output captured in the implementation session. |
| `git diff --check` | 0 | No whitespace errors in the Phase A worktree delta. | Git output captured in the implementation session. |
| `git push origin codex/v2-029-upload` | 0 | Phase A implementation commit pushed to the existing draft PR branch. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

## Independent GPT-5.6 Luna Review Loop

| Review | Exact command | Outcome |
| --- | --- | --- |
| Initial high review | `codex exec review --uncommitted --title "V2-029 Plan 07 Phase A API gate and namespace review" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="high"'` | Exit 0; one P1 found: V2-029 inherited broad V2-004 legacy roots through the V2-024 compatibility fallback. |
| Remediation high review | `codex exec review --uncommitted --title "V2-029 Plan 07 Phase A remediation review" --ephemeral -m gpt-5.6-luna -c 'model_reasoning_effort="high"'` | Exit 0; no remaining material finding. The reviewer confirmed V2-029 dispatch and runtime namespace parity coverage, with relevant Node and Go tests passing. |

## Finding Disposition

- `slice_owned`: broad V2-004 route-root inheritance through `isAllowedV2024Path` - fixed by extracting `isAllowedV2024OwnedPath` and composing V2-029 only from exact predecessor-owned routes plus current canonical roots.
- Historical `future_full_spec_gate`: at the Phase A checkpoint, the seven final route records, OpenAPI service/storefront split, compatibility classification, generated client, and manifest reconciliation remained owned by Phase B. Those items are completed below.
- No material Phase A finding remains.

## Phase Checkpoint Verdict

```text
phase_a_checkpoint_verdict: APPROVE_PHASE_A
slice_scope_verdict: IN_PROGRESS_PHASE_B_PENDING
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

This was the historical Phase A checkpoint that unblocked Plan 04. The completed Phase B record follows.

## Phase B Architecture And Boundary Evidence

- `core-service.v1.openapi.json` is the complete runtime contract. It retains 47 operations across 44 paths, including the two V2-029 readiness routes and the established non-client service operations.
- `storefront-api.v1.openapi.json` and `core.v1.json` are exact aliases after deterministic visibility validation/filtering and unreachable-component pruning. They retain 39 storefront operations across 36 paths. The one existing TypeScript client and manifest are generated only from this filtered document.
- V2-029 reconciles exactly seven full-service/DB/runtime operations and five storefront/client operations. The DB gate compares namespace, method, API major, schema version, lifecycle status, auth class, idempotency, force-upgrade, and kill-switch fields and rejects extra rows or paths.
- The ten upload problem contracts are sourced from the central Go registry with exact status/retryability pairs. The gate also enforces each route's exact upload-code set, so `system.internal` cannot replace a known upload state.
- Reachable operation schemas, request/response surfaces, and operation examples are traversed through local component references. Private storage/scanner/source material always fails. Transfer material is limited to immediate create `201` response media; operation-level examples stay safe and resource-refresh descriptors remain persistence-only.
- The optional canonical `X-Zapna-Support-Case-ID` UUID header exists only on metadata read. Support bind/revoke/resolver authority remains non-HTTP and absent from the storefront/generated client.
- The new full-service compatibility baseline is required, frozen by content hash, and never created or refreshed by ordinary generation. The existing V2-050 storefront baseline remains unchanged and pinned.
- Explicit auth-audience/internal/hidden changes on retained operations are breaking. Legacy frozen documents that never declared a visibility field do not false-fail merely because the current emitter adds a consistent authoritative declaration.
- Shared logic introduced or deepened: one visibility filter and component pruner, one generic local-reference field traversal, one compatibility classifier, and one V2-029 DB-row parser/reconciler. No second client, hand-written consumer routes, parallel contract source, or V2-048 dependency was added.

## Fresh Phase B Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` | 0 | 78 passed, 0 failed on the final repaired tree. | Console TAP captured in the implementation session. |
| `node --test tools/storefront-api-usage/src/storefront-api-usage.test.mjs` | 0 | 20 passed, 0 failed. | Console TAP captured in the implementation session. |
| `go test ./internal/apiversioning ./internal/api -count=1` from `services/core` | 0 | Both affected packages passed. | Console output captured in the implementation session. |
| `corepack pnpm api:generate --report json --spec V2-029` | 0 | 1 passed, 0 failed; service, storefront aliases, client, and manifest generated. | Structured JSON console output. |
| `corepack pnpm api:lint --report json --spec V2-029` | 0 | 1,121 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | 0 | 9 passed, 0 failed, including both frozen-baseline checks. | Structured JSON console output. |
| `corepack pnpm api:compat --report json --spec V2-029` | 0 | 2 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:lint --report json --spec V2-024` | 0 | 1,124 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:check-drift --report json --spec V2-024` | 0 | 9 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:compat --report json --spec V2-024` | 0 | 2 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:lint --report json --spec V2-050` | 0 | 1,118 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:check-drift --report json --spec V2-050` | 0 | 9 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm api:compat --report json --spec V2-050` | 0 | 2 passed, 0 failed. | Structured JSON console output. |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | 0 | 1 passed, 0 failed; no internal operation or route usage. | Structured JSON console output. |
| `go test ./... -count=1` from `services/core` | 0 | All Go packages passed; packages without tests were reported explicitly. | Console output captured in the implementation session. |
| `git diff --check` | 0 | No whitespace errors. | Git output captured in the implementation session. |

One orchestration-only attempt ran `api:generate` and `api:check-drift` concurrently against the same generated JSON files. The V2-029 drift command exited `1` with `Unexpected end of JSON input` while generation was writing. After generation completed, the exact drift command was rerun sequentially and exited `0` with 9 passed and 0 failed. Generated-artifact mutation and drift verification must remain serialized.

## Phase B Independent Review Loop

| Review surface | Initial finding | Remediation and final result |
| --- | --- | --- |
| GPT-5.6 Luna xhigh contract/DB/problem review | DB reconciliation checked only path counts; route-level upload problems could be replaced; the first repair still admitted an eighth DB row. | Reproduced with hostile migration and route-code fixtures. Exact row fields, exact route problem sets, total row count, and unexpected-path rejection were added. Final delta rereview at `377204d` was `REVIEW_CLEAN`. |
| GPT-5.6 Luna xhigh privacy/generated-client review | Reachable `SafeMetadata`, misplaced support/transfer inputs, and later operation-level examples could bypass the first gates. | Reproduced with forbidden component, query, and operation-example mutations. Generic local-reference traversal and annotation checks now fail each mutation; create operation examples are safe. Final delta rereview at `377204d` was `REVIEW_CLEAN`. |
| Terra architecture/source-authority adjudication | Full-service baseline deletion/rebaselining failed open; retained explicit visibility transitions were not classified. A later pass found transfer material still present in create operation examples and the SQL parser ignoring extra non-upload rows in V2-029 route migrations. | Baseline/visibility authority was repaired first. The final repair makes operation examples safe, keeps transfer examples only in `201` response media, and counts every row in the two owned route migrations before exact-path reconciliation. Final rereview at `377204d` was `REVIEW_CLEAN`; focused V2-029 Node tests were 13/13 and the Go emitter authority test passed. |

## Phase B Finding Disposition

- `slice_owned`: reachable private/support/transfer material could bypass checks — fixed with component-aware semantic traversal and hostile fixtures.
- `slice_owned`: operation-level examples were not traversed — fixed with explicit annotation traversal while excluding only the known safe migration-document URL metadata.
- `slice_owned`: create operation examples still carried transfer fields — fixed in the emitter and frozen artifacts; only create `201` response media retains the synthetic transfer example.
- `slice_owned`: DB route checks did not validate fields or reject unexpected rows — fixed with exact seven-row reconciliation.
- `slice_owned`: the first exact-seven parser discarded non-upload rows before counting — fixed by selecting only the two V2-029 route-registry migrations and parsing every tuple within them.
- `slice_owned`: route problem coverage did not prevent generic substitution — fixed with exact per-operation upload problem sets.
- `slice_owned`: service baseline deletion/rebaseline failed open — fixed with required presence, frozen hash, and non-generating lifecycle.
- `slice_owned`: explicit visibility transitions were ignored — fixed as breaking compatibility changes; only truly undeclared legacy fields receive bootstrap treatment.
- No valid blocking or material Plan 07 finding remains.

## Final Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 07 is complete for its declared scope. Overall production readiness remains future-gated by Plans 08 and 09, including real deployment evidence and the frozen-candidate independent verdict.
