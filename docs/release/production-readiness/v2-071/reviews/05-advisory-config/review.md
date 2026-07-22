# V2-071 Plan 06 Advisory And Configuration Review

## Verdict

- `slice_scope_verdict: APPROVE_SLICE_SCOPE`
- `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`
- Review base: `92f9e48fa130bf415c4129fc48a4deed209bc501`
- Final reviewed HEAD: `d5aaf1cb7509588b97d0d91f0f0441cdccb7d6ce`

No valid P0-P2 finding remains for the Plan 05 advisory and configuration
slice. This verdict permits later integration to consume the reviewed product
contract. It does not approve V2-071 for production.

## Scope And Foundations

The reviewed diff owns exactly:

- `services/core/internal/fulfilmentwindows/store.go`
- `services/core/internal/fulfilmentwindows/service.go`
- `services/core/internal/fulfilmentwindows/service_test.go`
- `services/core/internal/fulfilmentwindows/mutation.go`
- `services/core/internal/fulfilmentwindows/mutation_integration_test.go`
- `services/core/internal/fulfilmentwindows/http.go`
- `services/core/internal/fulfilmentwindows/http_test.go`

V2-004 remains the transaction, idempotency, audit, RLS, and problem-envelope
foundation. V2-026 owns trusted authorization facts and V2-050 owns later
route/contract integration. V2-014 and V2-068 are not merged and remained
forbidden. V2-048 remained forbidden.

The slice adds no route registration, generated contract/client, order root,
booking/counter writer, migration, SQLC output, worker, hold flow, or parallel
transaction authority.

## Independent Review

Independent reviewers covered three separable surfaces:

1. transaction atomicity, idempotency/audit composition, tenant scope,
   locking, rollback, and retry behavior;
2. HTTP trust boundaries, problem responses, privacy, observers, and module
   ownership;
3. complete Plan 05 and V2-071 conformance, forbidden dependencies, and
   over-engineering.

The first pass returned material P1/P2 findings. Every valid finding received a
focused RED regression, the smallest owner-correct repair, fresh affected and
full verification, and a new independent review. A repeated post-lock time
finding used `review-failure-invariants` and added a real PostgreSQL
wait-through-effective-time regression. The final independent review reported
no P0-P2 finding and `APPROVE_SLICE_SCOPE`.

## Material Findings And Repairs

The reviewed candidate:

- reads the canonical Chi `{slot_id}` parameter;
- distinguishes required zero-valued template fields from omitted fields;
- rejects malformed, repeated, zero, negative, and over-limit pagination
  values;
- routes idempotency conflict responses through the injected V2-004 problem
  writer while preserving retry headers;
- locks every affected slot in deterministic date/start/id order before
  rechecking capacity;
- reads authoritative database time after slot locks and rejects a template
  whose effective instant passed while waiting;
- preserves the earlier cutoff on closed slots during later configuration;
- returns `fulfilment_window.closed` for a fresh-key close of an already-closed
  slot while preserving exact same-key replay;
- proves both close/admission slot-lock orderings without creating an order or
  counter authority here.

## Verification Evidence

Fresh cloud evidence is retained at:

- source snapshot:
  `/home/jtkongogle25_gmail_com/zapna-v2-071-plan05-green`
- command log:
  `/home/jtkongogle25_gmail_com/v2-071-plan05-verify.out`
- exit ledger:
  `/home/jtkongogle25_gmail_com/v2-071-plan05-verify.exit`

PostgreSQL 16.8 ran in the loopback-only `zapna-v2-071-postgres` container.
The product integration suite used the non-superuser, non-`BYPASSRLS`
`v2071_runtime` role. The foundation RLS suite used a disposable database
owned by the non-superuser, non-`BYPASSRLS` `v2071_migrator` role. The host
race gate used GCC with `CGO_ENABLED=1`.

Every final unit, real-PostgreSQL integration, foundation RLS, race, vet,
privacy, diff, specification, and documentation gate passed. Required
integration tests did not skip.

## Deferred Gates

Plan 07 remains blocked by its own hard merge gates: no merged V2-068 order
root or V2-014 contract exists, and the available V2-003 worktree is not
merged into this branch. Plans 07-13 therefore remain future full-spec gates.
No dependency was copied from another worktree.
