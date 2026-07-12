# V2-029 Plan 07 Verification

**Slice:** `V2-029-07-openapi-generated-client-contract-gates`

**Status:** In progress; Phase A complete, Phase B pending Plans 04 and 06.

**Phase A verified at (UTC):** `2026-07-12T04:27:09.5366688Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Phase A implementation commit:** `0f6132a8c8a6a8266bf34162f6ef544eee834f71`

## Foundation And Scope Evidence

- Owning work: Plan 07 Phase A API-gate dispatch, canonical route-root recognition, and namespace surface parity only.
- Foundations extended: V2-050 API-gate routing, V2-024 exact accepted catalog routes, and Plan 02's V2-029 namespace persistence/runtime entries.
- Shared logic: V2-024-owned exact paths are separated from its V2-004 compatibility fallback, and V2-029 composes those exact paths with the current canonical route policy. No copied route inventory or second namespace source was added.
- Canonical namespace truth remains in Plan 02's `202607100030_v2_029_api_namespaces.sql` and `apiversioning.CanonicalNamespacePrefixes`. Phase A adds verification, not another registry.
- Forbidden dependencies: no V2-048 rollout/flag/SDK dependency, generated internal client, POS/ERP adapter, local agent, Frappe-family runtime, payment-provider drift, or other forbidden Phase 1 scope.
- Phase B contract snapshots, route records, generated client changes, and final Plan 07 verdict remain deferred until Plans 04 and 06 expose their final operations and DTOs.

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
- `future_full_spec_gate`: the seven final route records, OpenAPI service/storefront split, compatibility classification, generated client, and manifest reconciliation are owned by Plan 07 Phase B after Plans 04 and 06.
- No material Phase A finding remains.

## Phase Checkpoint Verdict

```text
phase_a_checkpoint_verdict: APPROVE_PHASE_A
slice_scope_verdict: IN_PROGRESS_PHASE_B_PENDING
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 07 is intentionally not complete. Phase A unblocks Plan 04; the production-readiness block is future-gated by Plans 04 through 09, including Plan 07 Phase B and the independent Plan 09 frozen-candidate review.
