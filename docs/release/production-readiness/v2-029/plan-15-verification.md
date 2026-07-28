# V2-029 Plan 15 Verification

## Scope And Commits

- Slice: additive fresh-produce persistence compatibility under the existing
  V2-004 migration authority and canonical V2-029 SQL source.
- Implementation commits: `2d08976` through `10d7f15`.
- Bounded foundation prerequisite: V2-004 migration-authority repair
  `6f59b17`.
- Existing tables, forced RLS, tenant/store/outlet predicates, worker fences,
  and product-image variant rules remain authoritative.

## Focused Verification

All build, SQLC, migration, and database commands ran on
`zapna-v2-029-test`.

| Command | Exit | Result / artifact |
| --- | ---: | --- |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs` | 0 | Exact migration/query mutation coverage passed. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | Full migration gate: 90 passed, 0 failed; `/var/tmp/v2-029-db-final.log`. |
| `corepack pnpm db:v2-029:sqlc:verify` | 0 | Canonical SQL and generated output matched. |
| `docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 vet -f sqlc.v2_029.yaml` | 0 | Pinned SQLC contract passed. |
| `go test ./internal/db ./internal/uploads -run "TestV2029.*FreshProduce\|TestFreshProduce.*Postgres\|TestV2029Upload.*RLS\|TestV2029UploadLeaseRecoveryAndFencing" -count=1` | 0 | Focused adapter/RLS/fencing tests passed. |
| `go test -tags=integration ./internal/db ./internal/uploads -run "TestV2029.*FreshProduce\|TestFreshProduce.*Postgres\|TestV2029Upload.*RLS\|TestV2029UploadLeaseRecoveryAndFencing" -count=1` | 0 | Real-Postgres tests ran rather than skipped and passed. |
| `git diff --check` | 0 | No whitespace errors. |

## Independent Review

- Independent forensic/RLS/concurrency review found no remaining P0-P2 after
  `10d7f15`.
- Independent Terra review accepted the bounded V2-004 migration-authority
  prerequisite, single canonical query owner, and Plan 16 handoff.
- The final aggregate V2-029 review must include this record and its checked
  plan before landing.

## Residual Blockers

- Plan 16 owns the route/OpenAPI/generated-client/runtime integration.
- Plan 08 owns live persistence/recovery evidence.
- Plan 09 owns the final production-readiness decision.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
