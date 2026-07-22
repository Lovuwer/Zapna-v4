# V2-071 Plan 04 Schema And Store Review

## Verdict

- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
- Final reviewed HEAD: `8899b310ac19837f5d715673eabd8f1fa4821c37`
- Review base: `235ebbfda8632251ec25d3782847fb7dbded4133`

No valid P0-P3 finding remains for the Plan 03 persistence slice. This verdict
does not approve V2-071 for production. Plans 05-13 and their owning merged
dependencies remain future gates.

## Scope And Foundations

The reviewed slice owns only:

- `services/core/migrations/202607200071_v2_071_fulfilment_windows.sql`
- `services/core/internal/fulfilmentwindows/store.go`
- `services/core/internal/fulfilmentwindows/store_test.go`
- `services/core/internal/fulfilmentwindows/store_integration_test.go`

V2-004 owns tenant transactions and RLS. V2-071 owns this schema and store.
V2-003, V2-014, and V2-068 implementation code remained forbidden because
their required contracts are not merged. V2-048 remained forbidden.

The reviewed implementation adds no order root, booking/counter writer, SQLC
output, route registration, generated client, worker, hold, or parallel
transaction authority.

## Independent Review

Three independent review surfaces evaluated the final candidate:

1. GPT-5.6 Luna with reasoning `xhigh` reviewed the complete Plan 03 candidate,
   the repair, and the final isolation-only increment.
2. A schema/security reviewer focused on constraints, RLS, role privileges,
   append-only behavior, migration rollback, and immutability.
3. A store/concurrency reviewer focused on scoped predicates, materialization
   serialization, version races, close rollback/replay, and authority
   boundaries.

All three final reviews reported no P0-P3 findings and
`APPROVE_SLICE_SCOPE`.

## Material Findings And Repairs

The first review pass correctly blocked the slice. The repaired candidate:

- requires a non-null accepted release reason for released bookings;
- serializes configuration and materialization on the same outlet row lock;
- treats an already-closed slot as a successful read-only replay before
  expected-version comparison;
- links templates and events to the owning outlet with composite tenant,
  store, and outlet foreign keys;
- proves template and booking snapshot immutability and event update/delete
  denial through real PostgreSQL errors;
- proves unset tenant context fails closed;
- proves two tenants can share store, outlet, and order UUIDs without
  visibility or mutation leakage;
- proves two real scopes inside one tenant cannot read, close, or link each
  other's rows;
- seeds consumed capacity before close and proves close/replay preserve both
  the accepted booking and `booked_count`;
- records exact commands, exit codes, role properties, source hashes, and
  evidence paths.

The repeated isolation verifier finding was promoted to an explicit executable
matrix in Plan 03 before the final test repair.

## Deferred Ownership

Plan 05 owns V2-004 idempotency/audit composition and the business application
of future configuration to already-materialized, not-started slots. Plan 07
remains the only planned booking/counter writer inside the future V2-068 order
transaction. Those concerns were not hidden inside this persistence review.

## Verification Evidence

Fresh remote evidence:

`/home/jtkongogle25_gmail_com/zapna-v2-071-plan04-isolation-evidence`

The runtime role `v2071_runtime` and migrator role `v2071_migrator` were each
verified as non-superuser, without `BYPASSRLS`, and not database owner. The
runtime role was additionally verified as not table owner in the integration
suite. PostgreSQL was version 16.8 and the host race gate used the installed
GCC toolchain with `CGO_ENABLED=1`.

Every recorded migration, formatting, unit, real-role integration,
foundation-RLS, vet, and race command exited `0`; integration tests did not
skip. The active-worktree migration scan found exactly one reservation and
the repository `repo:spec` and `repo:docs` gates passed on the worker snapshot
at `/home/jtkongogle25_gmail_com/zapna-v2-071-plan04-artifacts`.
`git diff --check` exited `0`.
