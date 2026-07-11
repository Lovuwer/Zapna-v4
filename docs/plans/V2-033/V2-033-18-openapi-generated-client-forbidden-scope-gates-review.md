# V2-033 OpenAPI Generated Client And Forbidden Scope Gates Review Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Independently review Plan 17 for contract fidelity, generated-client integrity, safe examples, and accurate forbidden-scope enforcement.

**Architecture:** Terra reviews the multi-artifact contract and Luna independently reviews API/gate implementation and negative fixtures. Reviewers are read-only.

**Tech Stack:** GPT-5.6 Terra/Luna (`high`), V2-050 API gates, source-truth negative tests.

---

> **Spec precedence:** If this plan or its review conflicts with the active `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, stop, follow the active spec, correct the plan on the same draft PR, and only then resume.

## Review Inputs And Artifacts

- Input: active spec, Plans 00/17, runtime/registry/OpenAPI/client/gate diff, command reports, and verification ledger.
- Create: `docs/release/production-readiness/v2-033/reviews/17-contracts/review.md`
- Create: `docs/release/production-readiness/v2-033/reviews/17-contracts/finding-resolution.json`
- Create: `docs/release/production-readiness/v2-033/reviews/17-contracts/verification-commands.json`

## Tasks

- [ ] Run read-only Terra `high` review for one-source contract flow, active-spec precedence, DTO consistency, compatibility, and generated-client ownership.
- [ ] Run independent Luna `high` reviews split across route/OpenAPI/client correctness and forbidden-gate false-positive/false-negative behavior.
- [ ] Compare methods, paths, operation IDs, capabilities, idempotency, cursor/internal headers, error codes, raw-value optionality, examples, and service/public visibility across all artifacts.
- [ ] Mutate negative fixtures to prove gates catch missing metadata, stale generated output, hardcoded route strings, legacy `erp_import.*`, adapter/live ERP/writeback scope, and forbidden formats while allowing historical docs and explicit negative tests.
- [ ] Confirm the active plan package itself does not accidentally authorize forbidden terms it quotes as prohibitions.
- [ ] Route findings through separate Terra adjudication, Plan 17 owner TDD repair, fresh generation/drift evidence, and fresh Terra/Luna review.
- [ ] Record dual verdicts; repeated contract/gate findings require exact artifact allowlists and verifier invariants.

## Verification

```powershell
corepack pnpm source-truth:forbidden-scope -- --spec V2-033 --report json
corepack pnpm api:lint --report json --spec V2-033
corepack pnpm api:check-drift --report json --spec V2-033
corepack pnpm api:compat --report json --spec V2-033
```

## Acceptance Criteria

- [ ] No unresolved route, schema, metadata, generated-client, example, compatibility, or forbidden-gate finding remains.
- [ ] `APPROVE_SLICE_SCOPE` is recorded before Plan 19; production remains blocked.
