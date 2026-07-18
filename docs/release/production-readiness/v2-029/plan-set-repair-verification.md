# V2-029 Plan-Set Repair Verification

- Verified at (UTC): `2026-07-11T07:52:20Z`
- Worktree: `C:\Users\Joel\.config\superpowers\worktrees\Zapna-v3-master\codex-v2-029-upload`
- Branch: `codex/v2-029-upload`
- Starting reviewed commit: `3bb758a11aa787a6f826d7bfec0a5ca782a23f20`
- Compared from merge base: `038a67d4bc9c5b2cad4bc4231bc5bc929c2de784`
- Scope: the ten files under `docs/plans/V2-029`; no implementation claim is made by this checkpoint.
- Normative owner: `docs/specs/V2-029-upload-service.md`
- Foundation dependencies: V2-004 idempotency/audit/tenant context, V2-026 auth/capability/step-up, V2-050 API lifecycle/generated client, and V2-001 release gates. V2-048 is explicitly not a dependency.

## Outcome

The plan set is executable and review-clean for its declared planning scope. It now fixes provider/runtime constants, idempotent resource refresh, forced-RLS storage and worker fencing, exact support-case authorization, central problem registration, full-container file validation, fail-closed ClamAV behavior, generated-contract boundaries, immutable review evidence, per-slice status/evidence updates, and the final production-verdict ordering.

Implementation, real Postgres/MinIO/clamd/AWS staging evidence, and Plan 09 production review remain pending. This checkpoint therefore does not approve production readiness.

## Fresh Verification

| Command | Exit | Result |
| --- | ---: | --- |
| `node --experimental-strip-types --test scripts/repo/source-truth-guardrail-gate.test.mjs` | 0 | 45 tests passed; 0 failed. |
| `corepack pnpm source-truth:guardrail -- --spec V2-032 --report json` | 0 | Gate passed; 521 checks passed, 0 failed, 0 warnings. |
| `corepack pnpm repo:test:unit` | 0 | 459 tests passed; 0 failed. |
| `git diff --check` | 0 | No whitespace errors; Git reported only expected LF-to-CRLF working-copy warnings. |
| Markdown fence audit over `docs/plans/V2-029/*.md` | 0 | All 10 plan files have balanced fenced blocks. |
| Cross-plan invariant audit | 0 | Required support binding, single-use approval, AEAD, MIME, scanner, worker, API-boundary, T0/S0, verdict, and evidence contracts are present; stale contradictory phrases are absent. |

## Exploratory Existing API Baseline

The read-only exploratory cross-spec sequence stopped at the existing generated-artifact drift and changed no file:

| Command | Exit | Result / owner |
| --- | ---: | --- |
| `corepack pnpm api:lint --report json --spec V2-024` | 0 | Lint passed. |
| `corepack pnpm api:check-drift --report json --spec V2-024` | 20 | Existing generated artifacts require `api:generate`; Plan 07 Phase B owns generation before the V2-024/V2-050 drift and compatibility sequence. The fail-fast wrapper exited 1 and did not continue to compatibility. |

This exploratory failure is not treated as passing evidence and does not authorize skipping Plan 07. It is recorded here so the later slice must close it with fresh generated-client evidence.

## Review-Failure Invariants

Repeated review rounds were treated as one failure-invariant loop rather than isolated wording fixes:

| Invariant | Trigger found during review | Proof now required by the plans |
| --- | --- | --- |
| Foundations remain canonical | Parallel action/client/readiness or V2-048-shaped paths could bypass accepted V2-004/V2-026/V2-050 behavior. | Additive registry/client changes, exact alias tests, and explicit no-V2-048 gates. |
| Cross-tenant access binds one object | Normal capability snapshots lose case-bound object detail. | Durable forced-RLS case/upload binding, canonical single-use V2-026 approval, server-derived scope, metadata-only header, hidden denials, and real-Postgres tests. |
| Security metadata is authenticated before use | Outer key IDs and magic prefixes were insufficient authority. | Domain-separated AEAD AAD including key ID, authenticated inventory, complete bounded container parsing, and adversarial fixtures. |
| A scanner result is clean only after complete inspection | Signature-cache age and clamd archive limits could permit stale or truncated inspection. | Timestamp-age recomputation, hard cache boundary, pinned clamd limits/resources, `AlertExceedsMax`, and real limit-crossing non-clean evidence. |
| Review scope is the merge candidate | A shared merge base alone omits target-side behavior. | Fetch before tests, require target `T0` is an ancestor of `S0` and `B0=T0`, inventory `T0..S0`, and restart after target drift. |
| Evidence cannot self-authorize | Packet, ledger, verdict, and recorded result can otherwise form circular or mutable proof. | Atomic T0/S0-bound pack, complete path/hash manifest, hash-bound independent verdict, S1/S2/S3 allowlists, and retained exact-SHA validation artifacts. |
| Generated metadata obeys its schema | A domain audit name was not valid in the V2-026 registry constraint. | Registry uses `auth.step_up.consumed`; the existing two-person execution audit is preserved; `upload.support_case_bind_authorized` remains a separate atomic domain audit. |

## Independent Reviews

| Review surface | Result |
| --- | --- |
| Whole-plan coherence and production-evidence ordering | CLEAN; no material plan finding remains. |
| Security, tenant isolation, privacy, object processing, and operations | CLEAN; no material plan finding remains. |
| API/client boundary, support transport, V2-050 aliases, and merge-candidate binding | CLEAN; no material plan finding remains. |

All final reviews returned:

- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

## Residual Blockers

- None in the plan-set repair checkpoint.
- Plans 02 through 09 are intentionally pending and must each produce their own fresh verification file, review-clean implementation/status commits, and pushed draft-PR evidence before V2-029 can be considered complete.

slice_scope_verdict: APPROVE_SLICE_SCOPE

production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
