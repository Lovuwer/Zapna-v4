# V2-033 Plan 01D Independent R2 Review

## Findings

No P0-P2 material findings remain in the complete Plan 01C/01D boundary at reviewed head `5d7ceaba682b4d6e13cc2aa75834a1ca1e982692`.

R1 correctly blocked slice approval for four bounded gaps: NULL-equivalent raw request authority, NULL cleanup action, incomplete helper-function execute revocation, and missing hostile evidence for expired/case-bound capabilities and same-position pagination. The adjudicated repair is committed at `4d87ae8e0bebf48e5b1948a467e735aa9086b1b0`; refreshed evidence is committed at `5d7ceaba682b4d6e13cc2aa75834a1ca1e982692`.

## Reviewed Scope

- Plan: V2-033 Plans 01C and 01D.
- R1 reviewed head: `18db749d125707366e2ebc1a0208553bf8acf150`.
- R2 reviewed head: `5d7ceaba682b4d6e13cc2aa75834a1ca1e982692`.
- Repair commits: `4d87ae8e0bebf48e5b1948a467e735aa9086b1b0`, `5d7ceaba682b4d6e13cc2aa75834a1ca1e982692`.
- Included: migration, manifest, source/gate tests, four-identity integration tests, Plan 01C evidence, and live ACL catalog evidence.
- Unchanged by the repair: SQLC query source and generated Go.
- Excluded: V2-029, Plan 02, Plans 03+, and production role provisioning.

## R1 Finding Resolution

1. Raw reads now reject missing/empty `app.request_id`, NULL/empty `p_request_id`, and request mismatch with SQLSTATE `42501` before any row is returned.
2. Cleanup now rejects NULL action with SQLSTATE `22023`; live verification proves the terminal staged row survives.
3. All 13 V2-033 functions have exact catalog-owned ACL assertions. PUBLIC executes none. Runtime executes only the three immutable CHECK helpers and transition/claim/finalize; raw executor executes only the raw reader; maintenance executes only cleanup.
4. The named CHECK constraints remain installed. Evidence now covers expired and case-bound capability denial plus same-position safe/raw UUID pagination in `2+1` pages without duplication, omission, or reorder.

The initial repair experiment that moved validation into the parent-lock trigger was rejected after PostgreSQL proved runtime must execute the pure helpers during CHECK evaluation. The final repair preserves the explicit CHECK surface and grants runtime only those three immutable helper signatures.

## Independent Reviewer Attestations

### Terra - Ownership, Data Flow, And Failure Modes (`xhigh`)

- Operated read-only and made no repository edits.
- Found no P0-P2 material findings at R2.
- Confirmed missing/NULL request and NULL cleanup fail closed, cleanup preserves evidence, all 13 functions are restricted, named CHECK constraints and Plan 01A mutation authority remain intact, and shared four-DSN/pool/context helpers avoid duplicated setup.
- Confirmed expired/case-bound, actor/request mismatch, disabled guard, non-staged, cross-scope, and `2+1` safe/raw pagination evidence.
- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

### Luna - ACL And Security-Definer Boundary (`xhigh`)

- Operated read-only and made no repository edits.
- Found no material P0-P2 findings at R2.
- Confirmed 13/13 migrator-owned functions, six `SECURITY DEFINER` functions with `search_path=pg_catalog, pg_temp`, no PUBLIC execute, exact runtime/raw/maintenance grants, and all three CHECK constraints.
- Independently verified empty-request denial in both directions and confirmed query/generated Go remained unchanged.
- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

### Luna - Live Four-Identity PostgreSQL (`xhigh`)

- Operated read-only and made no repository edits.
- Found no P0-P2 findings at R2.
- Confirmed missing-role precondition atomicity, four distinct safe logins, exact group membership, live ACLs, hostile request/capability/scope/cleanup behavior, and identical safe/raw `2+1` pagination.
- Confirmed NULL cleanup returns `22023`, wrong-scope cleanup fails, and protected rows survive.
- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`

## Evidence Reviewed

| Evidence | Result |
| --- | --- |
| Focused Go source-contract tests | Exit 0 |
| V2-033 DB gate | 123/123 passed |
| Migration gate | 74 passed, 0 failed, 0 warnings |
| Fresh PostgreSQL 16.8 integration | 5/5 passed |
| Exact function catalog | 13/13 owned and ACL-bound |
| Security-definer configuration | 6/6 safe search paths |
| Isolated SQLC | Native/tracked hashes identical |
| Full SQLC | Nonzero only for inherited V2-024/V2-026/V2-050 ambiguity |
| Git whitespace/status | Clean |

Exact command evidence is recorded in [verification-commands.json](./verification-commands.json). R1 adjudication and resolution are recorded in [finding-resolution.json](./finding-resolution.json). Live roles, functions, and hostile outcomes are recorded in [live-acl-review.json](./live-acl-review.json).

## Residual Gates

- `external_evidence`: V2-004 deployment proof must show the three required `NOLOGIN` groups and their safe attributes exist before the V2-033 migration.
- `future_full_spec_gate`: Plan 02 must approve the combined schema/RLS/immutability boundary.
- `future_full_spec_gate`: Later plan pairs and Plan 21 production-readiness review remain incomplete.

## Verdicts

All three independent R2 reviewers returned:

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 02 is the next authorized review. This review does not approve production deployment.
