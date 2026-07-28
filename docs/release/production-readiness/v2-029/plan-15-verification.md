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
`zapna-v2-029-test`. Static commands used repository root
`/var/tmp/v2-029-plan16-task2`; SQLC vet used its `services/core` directory.
The exact rollback-bound Go commands used detached source checkpoint
`10d7f15ebff6f16479ca13f17bc6af9e545cf848` at
`/var/tmp/v2-029-plan15-10d7f15/services/core`.

| Exact command | Exit | Duration | Result / cloud artifact / SHA-256 |
| --- | ---: | ---: | --- |
| `node --experimental-strip-types --test --test-name-pattern "V2-029" scripts/repo/db-gate.test.mjs` | 0 | 45.57 s | Migration/query mutation coverage passed. `/var/tmp/v2-029-plan15-db-gate.log`, SHA-256 `862c7987442871f159d5709a2dd1a9fcb0708434e4ccc4037fb7706ef0fbbc49`. |
| `corepack pnpm db:migration:check --report json --spec V2-029` | 0 | 319.54 s | Full migration gate passed. `/var/tmp/v2-029-plan15-migration-check.log`, SHA-256 `00c97855374ba80226cc916453e4d6c71dfe2b0d7219feb8011d2bc43a16895c`. |
| `corepack pnpm db:v2-029:sqlc:verify` | 0 | 1.90 s | Canonical SQL and generated output matched. `/var/tmp/v2-029-plan15-sqlc-verify.log`, SHA-256 `38fd33ed4b7f213da24ec38a4d828f6f10c45d8daec03a696034993866709d79`. |
| `docker run --rm -v "${PWD}:/src" -w /src sqlc/sqlc:1.30.0 vet -f sqlc.v2_029.yaml` | 0 | 0.63 s | Pinned SQLC contract passed. `/var/tmp/v2-029-plan15-sqlc-vet.log`, SHA-256 `e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855` (successful vet emitted no stdout). |
| `GOFLAGS=-p=1 go test ./internal/db ./internal/uploads -run 'TestV2029.*FreshProduce\|TestFreshProduce.*Postgres\|TestV2029Upload.*RLS\|TestV2029UploadLeaseRecoveryAndFencing' -count=1` | 0 | 17.71 s | `internal/db` and `internal/uploads` passed. `/var/tmp/v2-029-plan15-evidence-10d7f15-r2/go-focused.log`, SHA-256 `af9ab7517db2d8507708e9ce07b9cb1c9d48098c67724bfa04ea5fa47f64847f`. |
| `GOFLAGS=-p=1 go test -tags=integration ./internal/db ./internal/uploads -run 'TestV2029.*FreshProduce\|TestFreshProduce.*Postgres\|TestV2029Upload.*RLS\|TestV2029UploadLeaseRecoveryAndFencing' -count=1` | 0 | 14.59 s | Real-Postgres tests ran rather than skipped; both packages passed. `/var/tmp/v2-029-plan15-evidence-10d7f15-r2/go-integration.log`, SHA-256 `d3b5ab2ddba2fd605498f24827d06995f108aa82efb2343957509f69e9673ad2`. |
| `git diff --check` | 0 | 0.085 s | No whitespace errors. |

The Go evidence set used `ZAPNA_REQUIRE_INTEGRATION_DB=1` and three
loopback-only, `zapna.test-only=true` Postgres containers pinned to
`postgres:16.8-alpine@sha256:b0193ab17e40d8292932955de12d15f065ac9520ac382f6e661a52068e4c27b1`:
one repository-head database, one accepted-baseline database, and one clean
authority allocator. Cryptographically random database names were recorded
only in `/var/tmp/v2-029-plan15-evidence-10d7f15-r2/database-identities.txt`
(SHA-256 `3265592d44b8f1a5689b9463f1beb4822bebd53b960032eb46518714abe72e18`);
credentials and DSNs were not retained. The cleanup proof reported
`remaining_plan15_test_containers=0`.

## Independent Review

- The implementation review/repair loop completed at `10d7f15`; no confirmed
  P0-P2 finding remained.
- The final aggregate `codex-auto-review` forensic fallback and Terra
  architecture/authority review cover this exact checkpoint evidence, forced
  RLS, tenant/store/outlet isolation, migration rollback, fencing, canonical
  SQL ownership, and the Plan 16 handoff.

## Residual Blockers

- Plan 16 owns the route/OpenAPI/generated-client/runtime integration.
- Plan 08 owns live persistence/recovery evidence.
- Plan 09 owns the final production-readiness decision.

`slice_scope_verdict: APPROVE_SLICE_SCOPE`

`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
