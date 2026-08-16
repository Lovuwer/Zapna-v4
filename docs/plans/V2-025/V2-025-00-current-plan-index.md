# V2-025 Current Import-to-Publish Plan Index

> **Implementation agents:** use `executing-plans`, `ponytail` at `full`,
> `test-driven-development`, the relevant Go/database/security skills, and
> `verification-before-completion`. The root coordinator owns the one final
> plan-required full verification run. Every implementation checkpoint requires
> separate `gpt-5.6-luna` reviewers at reasoning effort `max`; no legacy model
> substitution is permitted. Production readiness remains an
> independent verdict from the implementation owner.

**Goal:** Implement the one-supermarket Phase 1 validate, preview, decide,
approve, and apply workflow on the accepted V2-004, V2-024, V2-026, and V2-050
foundations without internal HTTP, nested tenant transactions, or a second
catalog/stock authority.

**Architecture:** `catalogimport` owns import workflow state, the single
transaction coordinator, and a stateful
`catalog_apply_ledger`. The existing V2-024 `catalog_publish_ledger` remains an
immutable catalog-mutation receipt. Approved apply enters one deep
`catalogimport` command that owns exactly one `coredb.WithTenant` transaction
and composes transaction-bound V2-024 and V2-068 seams. That
transaction binds the V2-004 idempotency record, V2-025 approval and pending
apply ledger, V2-024 catalog mutation and receipt, and focused V2-068 stock
account rebase. The two ledgers are one-to-one and cannot commit independently.

**Planning base:** `6eac30ac49ec7c68dea63cb1e5779e6ba51bfa11`

**Catalog-identity correction planning base:**
`322f30acfcaf2b2a248edda8cfe21adb2cc8a062`.

**Decision-coordinate resolver planning base:**
`fd618a0c0de738fcf5bc28dc2b62c12d3588f444`.

## Immutable source authority

| Authority | SHA-256 / commit |
|---|---|
| V2-025 spec | `1e2280222f8782f181acff857fc52d2a469b3390bca70e28d37fdcf5bef45bdc` |
| V2-024 spec | `72cd535925b15c3f00c7bea3fcc5553c3c4feb649cc2f4c9eaccfaa796c77038` |
| V2-068 spec | `2912a0208c94ddd2894ea617799c9418b6091a4abd6e521b92eaf44f0aca9b1b` |
| Phase 1 execution program | `daad419e7cd6278b619724d0d4eff1a0070a179857be48a9699552fb59491e4c` |
| Foundation usage guide | `635266fc1a58816bb831092dd444f2ebdfeed531a6327ae446352e62a741c685` |
| V2-050 operator-import Plan 11/12 commit | `d4b1ceb103e23cb9588bb8e65da014946ce5350a` (Plan 11 blob `132c33b806322c73dd43d0d67e358ca7ba6ac49d`; Plan 12 blob `454b4f757328deebadf6390b463f2f4627065af2`) |

Before implementation, recompute these values from the selected immutable
implementation base. A mismatch stops the slice and requires a complete plan
update; an agent must not silently apply this plan to changed authority.

## Foundation ownership and forbidden dependencies

- V2-025 owns import runs, deterministic preview, row decisions, approval,
  apply intent/workflow state, and apply evidence.
- V2-024 owns category/product/listing/current-stock publication,
  compatibility validation, before/after hashes, and the immutable
  `catalog_publish_ledger` receipt.
- Focused V2-068 owns stock-account facts, the rebase formula, commitment and
  post-observation-consumption preservation, suppression preservation, and
  overcommitment exceptions.
- V2-004 owns tenant transaction setup, RLS, durable idempotency, audit,
  problem shape, and migration authority.
- V2-026 owns authenticated action/capability resolution.
- V2-050 owns `/v1`, OpenAPI composition, generated clients, and drift gates.
- V2-029/V2-033 supply upload/image and staged parse facts. V2-035 mapping is
  optional and must be consumed as evidence, never as publish authority.
- V2-048 feature flags, rollout APIs, kill-switch SDKs, and experiments are
  forbidden Phase 1 dependencies. Use the V2-025 closed import guard snapshot.
- Live POS/ERP adapters, local agents, Frappe/ERPNext/POSNext, Tally writeback,
  PhonePe, Meilisearch, automatic reconciliation, promotions, substitutions,
  wallet, multi-supermarket aggregation, and provider calls in database
  transactions are out of scope.

## Current-head reuse

Extend these accepted surfaces instead of creating parallel implementations:

- `services/core/internal/catalog/publish.go`
- `services/core/internal/catalog/publish_models.go`
- `services/core/internal/catalog/postgres_store.go`
- `services/core/internal/catalog/publish_recovery.go`
- `services/core/internal/db/queries/v2_024_catalog.sql`
- `services/core/internal/idempotency/postgres_store.go`
- `services/core/internal/idempotency/store.go`
- `services/core/internal/db/tenant_context.go`
- `services/core/internal/audit`
- `services/core/internal/importparser`
- `services/core/internal/uploads`
- `packages/api-contracts/openapi/core.v1.json`
- `packages/api-client-ts/src/generated/core.ts`

The current V2-024 publisher already proves catalog/receipt/audit/stored-response
completion can share one transaction. It must be deepened; it must not be
called through its HTTP route from V2-025. Its generic idempotency middleware
begins in a separate transaction and is not the apply transaction boundary.

## Non-negotiable transaction contract

One exported command-oriented facade accepts trusted scope, exact approved
workflow coordinates, and a canonical request fingerprint. It does not expose
`db.Tx`, repositories, or callbacks.

Inside one `coredb.WithTenant` transaction, in this order:

1. Call the merged V2-004 `BeginTx`; completed replay returns exact durable
   bytes without domain work, key reuse fails before business evaluation.
2. Lock the V2-025 import run, active approval evidence, pending
   `catalog_apply_ledger`, and approved row decisions; recheck preview hash,
   row versions, actor separation, source-observation provenance, and state.
3. Bind V2-024, call `Prepare`, and lock the outlet publication scope,
   products, and listings in stable order.
4. Call `ApplyCatalog`; it writes V2-024-owned catalog rows and creates each
   new listing's zero/unknown `stock_snapshot`. The V2-068 coverage mechanism
   creates the matching zero/unknown `listing_stock_account` in the same
   transaction.
5. Normalize all existing/new listing IDs. For every affected listing in
   ascending `listing_id`, lock the V2-024 `stock_snapshot` and focused V2-068
   `listing_stock_account` in that exact pair order. Order admission must use
   the same pair order.
6. Record immutable source observation, compute
   focused V2-068 rebase, preserve active commitments/post-observation
   consumption/suppression, update the V2-024 current projection, and append
   bounded overcommitment exceptions.
7. Call V2-024 `Finalize`, insert one `catalog_publish_ledger` receipt, link it one-to-one to
   the V2-025 ledger, transition the V2-025 ledger/run to `applied`, append the
   safe audit entry, seal exact response bytes, and call
   `CompleteStoredResponseTx`.
8. Commit. Only after commit publish the prepared completion and emit the same
   bytes unchanged.

No internal HTTP, provider call, nested `WithTenant`, second idempotency begin,
or independent catalog/stock transaction is permitted.

## Work order

1. [V2-025-01](V2-025-01-prerequisites-and-domain-contract.md) freezes
   prerequisites and implements only pure domain/provenance/preview contracts.
2. [V2-025-02](V2-025-02-persistence-schema-rls.md) adds forward-only
   persistence, RLS, queries, and the one-to-one ledger relationship.
3. [V2-025-03](V2-025-03-validate-preview-approval-workflow.md) implements
   create/validate/preview/decision/approval state transitions.
4. [V2-025-04](V2-025-04-atomic-in-process-apply.md) deepens V2-024 into the
   single atomic apply command and integrates focused V2-068 rebase.
5. [V2-025-05](V2-025-05-v2-050-api-runtime-integration.md) is the historical
   `/v1` adapter plan; its shared transport/runtime work is superseded by the
   immutable V2-050 Plans 11/12 handoff at `d4b1ceb1`.
6. [V2-025-06](V2-025-06-evidence-review-and-readiness.md) runs the final
   evidence and independent review loop.
7. [V2-025-07](V2-025-07-catalog-import-run-detail-read-contract.md) is the
   append-only correction for the missing run-detail service and
   `GET /v1/catalog-import/runs/{import_run_id}`. Despite its appended number,
   it must be reviewed and merged before Plan 05 starts or resumes.
8. [V2-025-08](V2-025-08-frozen-catalog-identity-binding-integration.md) is the
   append-only source-authority correction for explicit catalog identity
   selection/allocation, forward persistence, approval freezing, apply,
   recovery, API/generated clients, and evidence. It begins only after
   V2-024 Plans 16-17 are review-clean.
9. [V2-025-09](V2-025-09-catalog-identity-binding-independent-review.md)
   independently reviews the immutable Plan 08 candidate.
10. [V2-025-10](V2-025-10-durable-apply-outcome-read-handoff.md) defines the
   V2-025-owned, read-only durable apply-outcome handoff consumed by the
   V2-024 published-confirmation reader. Its later operator transport is
   frozen under the existing V2-050 `/v1/operator` namespace and is not a new
   V2-024 `/v1/catalog` route.
11. [V2-025-11](V2-025-11-durable-apply-outcome-read-review.md)
   independently reviews the Plan 10 read seam and handoff contract.
12. [V2-025-12](V2-025-12-tenant-scoped-decision-coordinate-resolver.md) is the
   append-only product-owned correction for the missing tenant-scoped public
   `decision_id` to exact `import_run_id`/`staged_row_id` handoff required by
   V2-050 Plans 11/12. It owns only the typed `catalogimport` seam, the
   existing V2-025 SQLC query, and their focused tests; it adds no migration,
   route, OpenAPI, generated-client, or runtime-composition work.
13. [V2-025-13](V2-025-13-tenant-scoped-decision-coordinate-resolver-review.md)
   independently reviews the immutable Plan 12 candidate with a separate
   `gpt-5.6-luna` reviewer at reasoning effort `max` and returns the bounded
   `APPROVE_SLICE_SCOPE`/`BLOCK_SLICE_SCOPE` verdict.
14. [V2-025-14](V2-025-14-explicit-bulk-onboarding-decision.md) adds the
    product-owned, explicit bulk onboarding decision required to review a
    6,300-row trusted preview without thousands of independent HTTP
    transactions. It reuses the existing V2-004 idempotency transaction,
    V2-025 decision/provenance/binding persistence, and V2-024 identity
    resolver; it adds no parallel catalog or approval authority. It starts
    only after V2-024 Plan 20's sealed empty-catalog proof is independently
    review-clean.

Plans are serialized by number. A later plan may start only after the previous
implementation checkpoint has fresh focused verification and independent
review with no valid P0-P2 finding, except that appended Plan 07 is an explicit
pre-Plan-05 authority correction and does not reopen Plans 01-04.

The read-only Plan 10-11 handoff is a second explicit ordering exception: it
may start after Plan 09 is review-clean, must be review-clean before V2-024
Plans 18-19 consume the durable outcome, and reserves the later shared route,
OpenAPI, generated-client, and central-runtime work for serialized V2-050
integration plan extending V2-050 Plans 02-03. It does not reopen or replace
Plans 01-09.

The decision-coordinate resolver is a third explicit ordering exception. Plans
12-13 may start only after Plans 01-04 and 07-11 have fresh focused evidence
and independent review; Plans 05-06 remain paused because this correction
supplies their missing seam. Plan 13 must return `APPROVE_SLICE_SCOPE` before
V2-050 Plans 11/12 start or resume their decision and identity-binding routes.
V2-050 consumes the exact `DECISION_RESOLVER_IMPLEMENTATION_SHA` and
`DECISION_RESOLVER_REVIEW_SHA`, proves both are ancestors of its integration
head, and calls only `ResolveScopedDecisionCoordinate` plus the existing
`Service.Decide`/`Service.BindCatalogIdentity` commands. Both body pairs are
assertions against the resolved triple; V2-050 must not query V2-025
persistence, import SQLC, or alias a public decision ID to a client-selected
coordinate. Any Plan 12 source/query/generated change creates a new
implementation/review pair; Plans 01-04 and 07-11 remain accepted history,
while the historical Plan 05/Plan 06 lanes resume only after this resolver pair
is review-clean.

Catalog identity is the first explicit ordering exception: Plans 08-09 augment
Plans 03-06 and block Plan 04 from starting or resuming until both are merged
with dual `APPROVE_SLICE_SCOPE`. Accepted Plans 01-07 remain unchanged
history. Plan 08 may edit only its declared serialized stage; its V2-050 stage
must not overlap another shared contract/runtime owner.

## Catalog identity correction invariants

- Every accepted row carries explicit `existing` or `create_new` choices for
  category, product, listing, and stock with exact IDs/relationships.
- Existing choices bind expected state hashes, listing/stock versions, and
  explicit category/product rename intent.
- V2-024 Plan 16 allocates each independent create-new UUIDv4 once inside the
  V2-025 caller transaction; V2-025 never generates catalog IDs.
- Trusted catalog scope is bound from the V2-004 transaction. Raw prior
  allocation IDs never enter service/request commands; reuse requires a
  sealed proof derived from locked binding plus allocation-registry facts.
- One scoped allocation-registry primary key enforces UUID uniqueness across
  category, product, listing, and stock, including concurrent cross-kind
  collisions.
- Barcode, local SKU, category hint, staged-row identity, display similarity,
  and Gemini output never auto-match catalog identities.
- V2-025 persists and freezes resolver version, binding hashes, and the
  complete identity-binding-set hash before approval. Approval, apply,
  V2-024 command/input/prepared/final receipt, recovery, run detail, and exact
  stored responses bind that same set hash.
- V2-024 Plan 16 exclusively owns the forward receipt-hash migration, check,
  insert trigger, immutability, SQLC query, and evidence. Plan 08 consumes the
  reviewed receipt column and owns only its V2-025 run, approval-evidence,
  apply-ledger, binding, and allocation-registry schema.
- The exact `ApplyLedgerID` is part of the apply request hash,
  stored-response hash, recovery-fact digest, and typed ledger/receipt
  agreement; lookup-key equality alone is insufficient.
- The only `approval_revoked -> review_in_progress` identity unfreeze is the
  explicitly flagged `RecordDecision` path, guarded by both existing decision
  and approval capabilities, through
  `ReopenRevokedCatalogIdentityBindingsForReview`. It advances binding
  versions once, preserves allocated UUIDs and revoked approval generations,
  and requires reapproval to insert a new pending ledger.
- Database enforcement is one V2-025-owned `SECURITY DEFINER` function owned
  by existing `zapna_core_owner`, with PUBLIC/migrator execute revoked and
  runtime granted only exact EXECUTE. Security-invoker triggers require both
  owner context and the function's scoped transaction marker; equivalent
  runtime DML fails even with a forged marker.
- Every required/version-1 hash branch uses explicit SQL `IS NOT NULL` before
  regex validation. Required run states, version-1 evidence/ledger tuples, and
  apply-linked receipts reject SQL `NULL`.
- Plan 04 must call the typed V2-024 sequence
  `Prepare` -> `RecheckFrozenIdentities` -> verification-token
  `ApplyCatalog`; exact frozen IDs/relationships/hashes/versions/rename intent
  are locked and rechecked before any upsert.
- Run-detail SQL/API presence is absent, optional, or required according to
  the complete 13-state matrix in Plan 08; malformed/partial persisted hashes
  are corruption, never successful empty values.
- Same-ID operations serialize and reject stale facts. Independent
  create-new choices receive distinct IDs. Replay/ambiguous recovery never
  regenerates a durable identity.
- V2-033 remains lineage only, V2-068 receives fixed listing/stock coordinates
  only after catalog application, V2-004 owns transaction/idempotency/RLS, and
  V2-050 owns routes/OpenAPI/generated clients.

## Migration reservation

The current collision-free V2-025 candidate is:

`services/core/migrations/202607300025_v2_025_catalog_import_publish.sql`

This document does not reserve or create it. Immediately before Plan 02,
rescan accepted main, every local/remote ref, every worktree, and the
coordinator migration registry. If the identifier collides, reserve the next
coordinator-approved forward-only V2-025 identifier and update this complete
plan set before writing SQL. Never amend an applied migration.

Focused V2-068 schema uses a separately owned migration and must satisfy its
own migration/environment audit. The V2-025 migration must not create
V2-068-owned stock-account or commitment objects.

Plan 08 proposes a separate forward-only candidate:

`services/core/migrations/202608010025_v2_025_catalog_identity_binding.sql`

The filename is not reserved until a fresh all-ref, all-worktree, untracked,
coordinator-registry, and every-declared-environment applied-state/checksum
audit proves it free and unapplied. Collision selects the next
coordinator-approved identifier and updates Plans 08-09 before SQL exists.
An applied identifier is immutable and blocks reuse; never rewrite an applied
migration.

This V2-025 candidate must not add or alter
`catalog_publish_ledger.identity_binding_set_hash`. Its implementation base
must contain the reviewed, coordinator-approved successor to provisional
V2-024 migration
`202608010024_v2_024_catalog_publish_identity_receipt.sql`.

## Development versus release evidence

The legacy V2-024 internal HTTP caller cutover and staging attestations are
release-only evidence. They do not block development of the in-process apply
command. The legacy route remains internal/default-off and may be retained as
a thin compatibility adapter until an explicit release plan removes it.

## Completion rule

This plan set is complete only when appended Plan 07 has merged before Plan 05,
V2-024 Plans 16-17 and V2-025 Plans 08-09 are review-clean before Plan 04
resumes, and Plan 06 records exact commands, exit codes, selected test counts, zero
skips, artifact paths, generated drift status, and independent
`APPROVE_SLICE_SCOPE` verdicts for the declared repository scope. A separate
`gpt-5.6-luna` reviewer at reasoning effort `max` records
`APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; an external rollout-only blocker does not
invalidate an approved bounded slice. Missing migration authority, focused
V2-068 schema, or a required repository verification command is a blocker, not
partial completion.
Plans 10-11 must additionally be review-clean before the V2-024 confirmation
read consumes the handoff or the later accepted serialized V2-050 integration
plan freezes its operator route contract. Plans 12-13 must additionally be
review-clean before V2-050 Plans 11/12 consume the decision-coordinate handoff,
with both immutable resolver SHAs and the d4b1ceb1 consumer blobs recorded in
the V2-050 evidence packet.
Plan 14 is an append-only milestone correction discovered by the retained
operator walkthrough. It begins from the accepted current implementation
head, requires its own full execution capsule and independent review, and must
be review-clean before V2-013 Plan 28 registers the public route or exposes
the explicit dashboard action.
