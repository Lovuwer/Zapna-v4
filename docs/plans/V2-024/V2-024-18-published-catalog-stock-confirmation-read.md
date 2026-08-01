# V2-024 Plan 18: Published Catalog/Stock Confirmation Read Contract

> **For agentic workers:** REQUIRED SUB-SKILL: Use `using-git-worktrees`,
> `writing-plans`, `ponytail` at `full` level, `zapna-with-tenant`,
> `zapna-pii-scrubber-india`, `zapna-cloud-worker`, and
> `verification-before-completion`. This is a product-owned contract slice;
> use the serialized V2-050 integration plan only for the later HTTP and
> generated-contract wiring.

**Goal:** Define the smallest tenant-scoped, refresh-safe V2-024 read
operation that lets the operator import control room confirm the durable
published catalog and stock result for one import run. The operation must read
the existing V2-025 apply/run/receipt facts and the existing V2-024 published
catalog/stock authority in one coherent scope. It must never manufacture a
receipt, infer success from a transport response, or create a second catalog
projection.

**Architecture:** V2-025 owns import workflow, approval, apply intent,
idempotency, and the apply ledger; V2-024 owns catalog publication, the
catalog receipt, and the current published catalog/stock projection; focused
V2-068 owns transactional stock rebase and commitment preservation. This
plan adds one deep V2-024 read module whose small interface validates those
already-durable facts without acquiring any write authority. The later V2-050
stage may expose the module over HTTP, but this plan does not edit shared
route, OpenAPI, generated-client, runtime, or UI files.

**Tech Stack:** Go 1.26.4, pgx v5, sqlc, Postgres 16.8, existing V2-024
catalog read models and tenant transaction boundary.

---

## Planning Baseline And Dependencies

- Base the implementation on the review-clean V2-024 Plans 14-17 seam. Plan
  16's receipt identity-set hash and Plan 17's independent verdict must be
  present before this plan consumes a receipt identity.
- Consume only the review-clean V2-025 durable read/apply contracts from
  Plans 04, 07, 08, 09, 10, and 11. Plan 10 owns the exact-scope,
  transaction-bound apply-outcome read interface over
  `catalog_import_run`, `catalog_apply_ledger`, and the linked
  `catalog_publish_ledger` receipt; Plan 18 consumes that interface rather
  than adding V2-025 SQL or inferring a durable value. It must not add a
  table, migration, write query, or second apply state machine.
- Use the V2-004 tenant/RLS transaction context and the existing V2-024
  `PublishedReadScope`/published listing and stock authority. A scope is the
  trusted authenticated tenant plus store and outlet; a path import-run ID is
  not a scope substitute.
- A later accepted serialized V2-050 integration plan extending V2-050 Plans
  02-03 owns route/OpenAPI/client/runtime registration. It is not an
  implementation dependency for the product-owned read logic in this plan.

## Contract To Freeze

Reserve the following names in this product plan. The names are contract
inputs for the later V2-050 stage; no V2-050 file is changed here.

| Item | Frozen contract |
|---|---|
| HTTP method/path | `GET /v1/operator/imports/{import_run_id}/published-confirmation` |
| Operation | `getOperatorImportPublishedConfirmation` |
| Success schema | `CatalogPublishedImportConfirmationEnvelope` |
| Capability | Existing V2-025 operator read capability `catalog.import.run.read` |
| Guard | Existing `catalog.published_reads.enabled`; it cannot weaken RLS, scope, approval, or audit invariants. |
| Scope | Trusted tenant, store, and outlet from auth context; `{import_run_id}` must belong to that exact scope. No body scope, alternate tenant selector, or caller-supplied actor scope. |
| Read semantics | Safe and repeatable `GET`; no `Idempotency-Key`, expected-version precondition, mutation lock, apply retry, audit mutation, or transport receipt. Every response carries the server `version` and clients accept a newer version on refresh. |
| Not-found semantics | A missing run and a run in another tenant/store/outlet are both concealed with the existing safe not-found problem shape; never reveal cross-scope existence. |

The route belongs to a later accepted serialized V2-050 integration plan
extending V2-050 Plans 02-03. Plan 18 freezes its product response only; it
does not add the route, modify V2-024's closed six-route `/v1/catalog` set, or
create a new namespace.
The response is a durable status envelope, not a new listing projection:

```text
CatalogPublishedImportConfirmationEnvelope {
  import_run_id: UUID
  import_run_state: created | validating | preview_ready | review_in_progress |
                    approved | applying | applied | validation_failed |
                    approval_revoked | apply_failed | repair_required |
                    cancelled | superseded
  apply_state: pending | approval_revoked | applied | failed |
               repair_required | rolled_forward | null
  confirmation_state: not_applied | pending | confirmed | failed |
                      repair_required
  projection_state: not_observed | current | partially_superseded | superseded
  version: integer (>= 1; the durable import-run version)
  apply_ledger_id: UUID?                         // present once an apply exists
  catalog_publish_ledger_id: UUID?                // present only when linked
  counts: {
    approved_rows: integer?
    created_products: integer?
    updated_listings: integer?
    updated_stock: integer?
    expected_published_listings: integer?         // immutable receipt row count
    expected_published_stock: integer?            // immutable receipt row count
    observed_current_listings: integer?           // V2-024 latest-source lineage
    observed_current_stock: integer?              // V2-024 latest-source lineage
    stock_rebase_exceptions: integer?
  }?
  problems: [{ code: stable_problem_code }]?      // safe codes only
}
```

The exact state rules are:

1. `confirmation_state=not_applied` covers `created`, `validating`,
   `preview_ready`, `review_in_progress`, `validation_failed`,
   `cancelled`, and `superseded`. Apply/receipt IDs and `apply_state` are
   absent, and `projection_state=not_observed`. Unexpected selected-generation
   facts fail closed. For `approval_revoked`, return the latest revoked
   generation's exact `apply_ledger_id`, `apply_state=approval_revoked`,
   version/hash facts, and no receipt; it remains `not_applied`.
2. `confirmation_state=pending` requires the exact durable
   `import_run_state=approved|applying` and `apply_state=pending`. It does not
   claim that anything is published and does not include a fabricated
   receipt; `projection_state=not_observed`.
3. `confirmation_state=confirmed` requires `import_run_state=applied`,
   `apply_state=applied|rolled_forward`, the linked receipt
   classification, ledger IDs, exact hashes, and receipt/apply counts to
   agree. A receipt is not considered confirmed merely because an apply
   endpoint returned success.
4. Current listing/stock `source_import_run_id` is latest-source lineage, not
   immutable receipt history. Compare it in the same snapshot only to report
   `projection_state=current|partially_superseded|superseded`; a legitimate
   later import never changes a durable `confirmed` result into
   `system.dependency_unready`. `current` requires all expected current
   listing/stock rows still carry this run's lineage; partial or zero
   remaining lineage reports the corresponding superseded state. Expected
   totals come from the immutable receipt listing/stock row counts, not apply
   mutation counts or the current projection itself.
5. `apply_state=rolled_forward` remains explicit in a confirmed response; it
   is not renamed to a synthetic import-run state.
6. `confirmation_state=failed|repair_required` exposes the exact durable
   import-run/apply states and safe counts/IDs. It never exposes raw recovery evidence,
   actor data, source rows, provenance, object keys, signed URLs, or free-form
   error text.
7. A missing required receipt, mismatched durable IDs/states/hashes/counts, or
   out-of-scope row fails closed with `system.dependency_unready` (or the
   existing V2-024 safe problem shape), never with `confirmed`. Current-source
   supersession by a later import is observation state, not corruption.

Count presence is exact. Pre-approval/not-applied states omit `counts`.
`approval_revoked` and pending states expose only selected-generation fields
that are durably present, including `approved_rows`; no zero substitutes for
unknown receipt/projection facts. Confirmed states expose every field. Failed
or repair-required states expose only fields present on their durable
ledger/receipt and leave all others null.

`version` is the run version, not a maximum or hash synthesized from multiple
rows. `apply_ledger_id`, `catalog_publish_ledger_id`, and the count fields are
opaque durable values. Do not add the deleted ownerless
`PublishedCatalogStockConfirmation` type, a generic `projection_hash`, or any
transport-derived success field. Row-level listing/stock details continue to
come from the existing V2-024 published read authority; this operation is the
confirmation summary and does not become a second source of truth.

## Owned Implementation Surface

Only the V2-024 product-owned deep layer may change in this slice:

- Create a V2-024 confirmation read module and focused tests under
  `services/core/internal/catalog/` (for example,
  `published_confirmation.go` and `published_confirmation_test.go`). The
  module must expose a context-cancellable, typed read operation and keep
  response normalization separate from transport concerns.
- Consume the narrow read-only outcome interface reviewed under V2-025 Plans
  10-11. It returns only the durable IDs, states, versions, and counts required
  by the frozen schema; Plan 18 does not import V2-025 write services, add
  V2-025 SQL, or call an HTTP client.
- Reuse the existing `PublishedReadScope`, tenant transaction boundary, and
  V2-024 published listing/stock queries. If a new V2-024 query is necessary,
  it may select current published rows by exact `source_import_run_id` and
  exact tenant/store/outlet only, with deterministic ordering and no draft,
  staged, POS, AI, search, or client-cache source. A query change must remain
  V2-024-owned and use the repository's sqlc generation/check path.
- Compare apply-ledger counts only with the receipt's exact mutation
  components. Separately compare observed current source-lineage counts with
  the receipt's immutable `listing_row_count`/`stock_row_count` to classify
  current versus superseded projection state in one read-consistent
  transaction (or an explicitly transaction-bound adapter).
  Preserve image readiness and `is_orderable` as existing V2-024 row facts;
  do not hide a structurally published row merely because its image is still
  pending. Do not add a customer-facing route for pending images.
- Add focused unit and database-backed tests for the state matrix, exact
  tenant/store/outlet isolation, refresh/version behavior, receipt/ledger
  agreement, count mismatch fail-closed behavior, stock quantity/state
  precision, and safe problem/telemetry payloads. Tests must prove that GET
  performs no idempotency or mutation write.

## Explicitly Forbidden In This Plan

- No changes under `services/core/internal/api`,
  `services/core/internal/httpserver`, shared route/security registries,
  `packages/api-contracts`, generated clients, OpenAPI JSON, manifests, or
  `services/core/cmd/core/main.go`; those paths belong to the later accepted
  serialized V2-050 integration plan extending V2-050 Plans 02-03.
- No changes to the V2-013 TypeScript port/model, adapter, fixtures, or UI.
  In particular, do not resurrect the ownerless published-confirmation type
  deleted by V2-013 Plan 04; that consumer waits for this accepted contract.
- No legacy Plan12B HTTP cutover, staging attestation, production rollout,
  flag/kill-switch scaffolding, or release-only migration. No new route
  caller or generated internal HTTP client.
- No new table, migration, catalog projection, apply/repair writer, receipt
  manufacture, rebase, identity allocation, or V2-068 transactional stock
  accounting. Existing V2-025 apply and V2-068 stock rebase facts are read,
  not reimplemented.
- No raw source rows, provenance, before/after hashes, actor IDs, idempotency
  keys, signed URLs, phone numbers, emails, addresses, or free-form support
  text in the response, logs, metrics, fixtures, or reviewer packet.

## Execution Tasks

1. **Freeze the boundary and schema.** Record the route, operation, capability,
   guard, scope, version, state matrix, safe problems, and forbidden paths in
   contract tests or typed comments before writing the reader. Verify that all
   durable fields map to existing V2-025 query results and all published row
   fields map to existing V2-024 reads.
2. **Implement the product-owned read seam.** Add the outcome interface,
   V2-024 response types, and a transaction-bound read function. Validate the
   exact scope before every lookup, classify missing/cross-scope rows as the
   safe not-found result, and fail closed on any durable/authority mismatch.
3. **Reuse catalog/stock authority.** Add only the minimum V2-024 query or
   adapter needed to count/list structurally published rows for one source
   import run. Keep deterministic ordering, fixed-scale quantity handling,
   image/orderability state, RLS context, and no unbounded raw-row response.
4. **Add focused tests and evidence hooks.** Cover pending/applying,
   confirmed, rolled-forward, failed/repair-required, absent receipt,
   mismatched versions/counts, stale refresh responses, later-import partial
   and full supersession, wrong scope, guard disabled, and telemetry
   redaction. Confirm that repeated reads are
   side-effect free and return the durable run version.
5. **Stop before integration.** Hand the typed product seam and contract
   evidence to the later serialized V2-050 plan. Do not wire HTTP/OpenAPI,
   generated clients, runtime composition, V2-013 adapters, or UI in this
   slice.

## Focused Cloud-Worker Verification

The implementation agent must run the following exact focused block through
the Zapna cloud worker after the files and required Postgres fixtures exist;
local install/build/test output is not accepted as substitute evidence:

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand @'
set -euo pipefail
cd /home/jtkongogle25_gmail_com/zapna-snapshots/v2024-published-confirmation/services/core
go test -json ./internal/catalog ./internal/db -count=1 -run 'Test(PublishedImportConfirmation|PublishedConfirmation|CatalogPublished.*|PublishedRead.*)' | tee /tmp/v2024-confirmation-unit.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2024-confirmation-unit.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
: "${ZAPNA_AUTHORITY_TEST_CLUSTER_URL:?ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required}"
export ZAPNA_REQUIRE_INTEGRATION_DB=1
go test -json -tags=integration -p=1 ./internal/catalog ./internal/db -count=1 -run 'Test(PublishedImportConfirmation|PublishedConfirmation).*Integration' | tee /tmp/v2024-confirmation-integration.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2024-confirmation-integration.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
'@
```

Record the worker job ID, each command's exit code, pass/fail summary, and
artifact/report paths. If the integration database or required reviewed
V2-025 fixtures are unavailable, mark this slice blocked with that exact
blocker. Do not run the broad V2-024 final gate or any V2-050 API/client
generation as part of this focused slice. The implementation agent may run
local `git diff --check` only as a documentation/source hygiene check.

## Independent Luna-Max Review Checkpoint

After the focused worker block passes, a separate reviewer (not the
implementation agent) must use `gpt-5.6-luna` with reasoning effort `max` and
review only the immutable Plan 18 diff, this plan, the V2-024/V2-025 source
contracts, and the worker evidence. The reviewer must independently check:

- route/operation/schema/capability/guard names and V2-013 consumer
  compatibility;
- one trusted tenant/store/outlet scope, RLS/transaction consistency, safe
  cross-scope concealment, refresh/version semantics, and no GET mutation;
- durable run/apply/receipt agreement with V2-024 published listing/stock
  authority, including repair/rollback and partial-projection fail-closed
  behavior;
- fixed-scale quantities, image/orderability semantics, redacted telemetry,
  and absence of generic projection hashes or ownerless confirmation aliases;
- exact forbidden-path compliance (V2-050, V2-013, UI, Plan12B, rollout,
  new schema/writer).

The reviewer records `APPROVE_SLICE_SCOPE` or
`BLOCK_SLICE_SCOPE` with reproduced evidence. Any valid P0-P2 finding requires
repair, a fresh focused worker run, and a fresh independent Luna-max review;
stylistic nits do not block. Plan 19 is the review packet and checklist for
this checkpoint.

## Acceptance Criteria

- [ ] A single typed V2-024 product-owned read seam implements the frozen
  operation without adding tables, writers, projections, or HTTP clients.
- [ ] Every response is exact-scope, refresh-safe, versioned, side-effect
  free, and grounded in durable V2-025 run/apply/receipt facts plus existing
  V2-024 published catalog/stock authority.
- [ ] Every authoritative import-run state has a total mapping. Pending,
  applying, failed, and repair-required states cannot be reported as
  confirmed; `rolled_forward` is confirmed only with its exact linked receipt
  agreement. Durable agreement mismatches fail closed, while legitimate later
  source-lineage replacement reports a superseded projection state.
- [ ] The deleted ownerless V2-013 confirmation model and generic
  `projection_hash` are not reintroduced.
- [ ] No V2-050 shared route/OpenAPI/generated-client/runtime, V2-013/UI,
  Plan12B, rollout, or production-readiness work is included.
- [ ] The exact focused cloud-worker block passes and its job/exit-code/
  artifact evidence is recorded; local test/install output is not substituted.
- [ ] Independent Luna-max review returns `APPROVE_SLICE_SCOPE` with no valid
  material findings.
