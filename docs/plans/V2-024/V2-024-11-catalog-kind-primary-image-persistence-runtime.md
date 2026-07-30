# V2-024 Catalog-Kind And Primary-Image Persistence And Runtime Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`, `test-driven-development`, `golang-database`, `zapna-with-tenant`, and `zapna-idempotency-pattern` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Persist the two compatibility facts and enforce them through the existing V2-024 publish, customer-read, checkout-snapshot, and visibility paths while reusing V2-029 image readiness.

**Architecture:** A small V2-029-owned prerequisite first extracts its existing
pure readiness evaluation into a caller-transaction resolver. One expand-only
migration then amends `product` and `listing`, and existing SQLC/catalog
adapters consume that resolver without duplicating variant rules. This plan
proves the injected deep module against disposable live PostgreSQL only; Plan
13 owns combined disabled deployment, drain, migration, startup,
mixed-version, and re-enable proof after Plan 12 stabilizes the wire.

**Tech Stack:** PostgreSQL 16.8, Goose v3, pgx v5, sqlc v1.29.0, Go 1.26.4.

---

## Prerequisites

- Hard dependency: Plan 10 implementation and both independent reviews are
  clean at the exact source head.
- Begin from the exact review-clean V2-033 integration head before reserving
  the migration.
- Use Ponytail at `full`, `verification-before-completion`,
  `zapna-with-tenant`, `zapna-idempotency-pattern`,
  `zapna-paise-discipline`, and `zapna-pii-scrubber-india`.

## Migration Reservation And Applied-State Audit

- Provisional migration:
  `services/core/migrations/202607290024_v2_024_catalog_kind_primary_image_state.sql`.
- [ ] Scan `git worktree list --porcelain`, every worktree's
  `services/core/migrations`, and the exact integration base for
  `202607290024`.
- [ ] Through the disposable cloud-worker PostgreSQL instance, inspect
  `goose_db_version` and repository migration checks for the same identifier
  and checksum.
- [ ] Retain the provisional identifier only if globally unused and unapplied.
  For an unapplied collision, reserve the next free timestamp and update Plans
  09/11/13 in the same planning commit. An applied mismatch is a genuine stop.
- [ ] Never edit `202607090024_v2_024_catalog_core.sql`,
  `202607100029_v2_029_uploads.sql`, or any immutable applied migration.

## Owned Files

- Create (V2-029 prerequisite commit):
  `services/core/internal/uploads/product_image_readiness_resolver.go`
- Create (V2-029 prerequisite tests):
  `services/core/internal/uploads/product_image_readiness_resolver_test.go`
- Modify (V2-029 prerequisite): `services/core/internal/uploads/readiness.go`
- Modify (V2-029 prerequisite): `services/core/internal/uploads/readiness_handlers_test.go`
- Modify (V2-029 prerequisite): `services/core/internal/uploads/postgres_store.go`
- Create (shared test support, not exported from a `_test.go` file):
  `services/core/internal/testsupport/uploadfixture/product_image.go`
- Create: `services/core/internal/testsupport/uploadfixture/product_image_test.go`
- Create: `services/core/migrations/202607290024_v2_024_catalog_kind_primary_image_state.sql` (or the audited replacement recorded above)
- Modify: `services/core/internal/db/queries/v2_024_catalog.sql`
- Regenerate: `services/core/internal/db/queries_v2_024.go`
- Modify: `services/core/internal/db/v2_024_catalog_queries_test.go`
- Modify: `services/core/internal/db/rls_integration_test.go` only for the existing V2-024 fixture's new required columns
- Create: `services/core/internal/db/v2_024_catalog_kind_image_state_integration_test.go`
- Modify: `services/core/internal/catalog/publish_models.go`
- Modify: `services/core/internal/catalog/publish.go`
- Modify: `services/core/internal/catalog/publish_test.go`
- Modify: `services/core/internal/catalog/postgres_store.go`
- Modify: `services/core/internal/catalog/postgres_store_integration_test.go`
- Modify: `services/core/internal/catalog/read_handlers.go`
- Modify: `services/core/internal/catalog/read_handlers_test.go`
- Modify: `services/core/internal/catalog/read_models.go`
- Modify: `services/core/internal/catalog/snapshot.go`
- Modify: `services/core/internal/catalog/snapshot_test.go`
- Modify: `services/core/internal/catalog/snapshot_models.go`
- Modify: `services/core/internal/catalog/visibility.go`
- Modify: `services/core/internal/catalog/visibility_test.go`
- Modify: `services/core/internal/catalog/visibility_models.go`
- Modify: `services/core/internal/httpserver/catalog_read_route_inventory_test.go` only for the existing V2-024 publish fixture
- Modify: `services/core/internal/uploads/readiness_postgres_integration_test.go` only to consume the shared `testsupport/uploadfixture` builder
- Evidence: `docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/verification-commands.json`
- Evidence: `docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/live-postgres-report.json`

## Database Contract

- Add nullable `product.catalog_kind`, backfill every existing product to
  `packaged`, reject any nonclosed value, set `NOT NULL`, and leave no default.
- Add nullable `listing.primary_image_state`, then in one bounded update set
  every existing row to `pending`, force `is_orderable=false`, and increment
  `version` exactly once when the compatibility fact/orderability changes.
  Existing `image_upload_id` never selects `ready`.
- Add the closed-state check, set `NOT NULL`, leave no default, and add
  `NOT is_orderable OR primary_image_state='ready'`.
- Preserve table ownership, forced RLS, policies, grants, indexes, foreign
  keys, source lineage, and all fixed-scale/paise constraints.
- `Down` raises stable error `v2_024_catalog_compatibility_expand_only` before
  mutation. Plan 13 owns operational rollback proof; this plan only proves the
  additive columns and conservative backfill remain intact.

## V2-029 Prerequisite Contract

- Land a separate V2-029-owned prerequisite commit before the V2-024 migration
  commit. It exposes one narrow resolver that accepts the caller's existing
  established `coredb.Tx` abstraction (or a smaller interface containing only
  the query methods it needs), exact tenant/store/outlet scope, upload ID, and
  bounded purpose. Do not couple this domain seam to concrete `pgx.Tx`.
- Refactor, do not copy, `safeReadinessFromRecord`,
  `canonicalImageReadinessVariants`, guard evaluation, exact
  `thumbnail|listing|detail` ordering, dimension/reference checks, and safe
  error classification into that resolver. `UploadReadinessService.ReadyImage`
  calls the same resolver and retains its existing V2-029 audit action and
  response behavior.
- The transactional resolver is pure with respect to audit: it returns a
  bounded V2-029-owned decision and never claims the HTTP
  `upload.ready_image.read` audit action. V2-024 records its own catalog
  decision; it cannot construct or rename V2-029 audit events.
- Provide scalar and bounded batch methods over the same caller transaction.
  The batch method accepts unique upload IDs, applies a fixed maximum, returns
  one result per input without existence distinctions, and uses the canonical
  exact-variant evaluator. No V2-024 query may reproduce `COUNT(*)=3`, variant
  names, public-reference checks, or upload guard logic.
- Move the shared deterministic image fixture to
  `internal/testsupport/uploadfixture` as ordinary test-support Go. Production
  V2-029 code does not import testsupport, and no helper is exported from a
  `_test.go` file.
- This prerequisite changes no route, OpenAPI schema, generated client,
  upload table/migration, upload lifecycle, capability, or readiness audit
  contract. Verify and independently review it before its consumer commit.

## Runtime Contract

- Before persistence, the deep domain always receives resolved, explicit
  `catalog_kind` and `primary_image_state`; unknown/blank resolved values fail
  before writes. This is a domain/store invariant and does not prejudge whether
  Plan 12 makes the wire members required or safely normalizes omission.
- Every row with state `ready` must have an image upload ID and pass the exact
  same-scope V2-029 safe-readiness predicate: `product_image`, upload state
  `ready`, scan state `clean`, processing state `complete`, and exactly the
  canonical complete variant set. A V2-029 guard/dependency failure fails
  closed; it never falls back to UUID presence.
- Pending/blocked inputs force non-orderable. A conflicting orderable request
  fails validation rather than silently publishing.
- Product/listing upserts, mutation counts, before/after hashes, audit facts,
  deep request facts, and stored response include both resolved fields. Plan 12
  requires both explicit wire values before idempotency begins and hashes only
  that canonical explicit request; omission is never replay-equivalent.
- Listing version increments for catalog-kind, primary-image-state,
  image-reference, or derived-orderability changes and remains stable for
  identical replay. Add one explicit `force_visible_version_bump` input to the
  listing upsert, derived inside the publish transaction by comparing the
  prior and new product `catalog_kind`/`image_upload_id`; include
  `primary_image_state` in the listing upsert's native change predicate. Do
  not rely on timestamps or a second follow-up update.
- A product `catalog_kind` or `image_upload_id` delta locks every same-scope
  sibling listing for that product in ascending `listing_id`, deduplicates
  multiple input rows for the same product, and applies one combined
  visible-change decision per sibling. The input listing and non-input siblings
  each increment at most once even when their own listing/image-state fields
  also change.
- Acquire the existing same-scope publish serialization lock, then lock unique
  product IDs and listing IDs in ascending order before reading `beforeHash`,
  versions, or deltas. Visibility uses the same scope/product/listing lock
  order; if its established seam cannot share it, prove it cannot interleave
  between observation and fan-out. Never derive `beforeHash` from an unlocked
  observation.
- `approved_row_count` remains exactly the number of approved input rows.
  Existing per-entity `row_counts` describe unique normalized input entities
  and retain `created + updated = row_count` for each entity. Record sibling
  fan-out unconditionally as `listing_fanout_updated_count`: the number of
  unique non-input sibling listings updated by the product-level compatibility
  delta. The input listing is counted only in `listing_updated_count`; a
  non-input sibling is counted only in `listing_fanout_updated_count`, so total
  unique updated listings equals their sum with no double count. Add this fact
  to the ledger migration, SQL/generated models, response, safe audit,
  canonical hashes, and stored response; this creates no generic metrics owner.
- Publication before/after hashes and safe audit facts bind every unique input
  and sibling-visible change. Stored responses expose approved input counts
  and the separate sibling fan-out count deterministically.
- Existing listing version in publish input is an expected version for an
  existing row. Any stale target or sibling observation aborts the whole batch
  before product/listing/stock/ledger/audit/idempotent completion.
- Customer list/detail and checkout snapshot require ready state, non-null
  image, and current V2-029 resolver approval in the same
  tenant/store/outlet. They return no existence distinction for cross-scope,
  quarantined, failed, non-clean, incomplete, missing-variant, or missing
  images.
- List pagination reads ordinary published candidates in the existing
  `(category_sort_order, product_display_name, listing_id)` order, resolves
  readiness in bounded batches inside the same tenant transaction, and scans
  at most the configured fixed budget per request. Filtering occurs before
  response assembly. The signed next cursor records the last scanned database
  key, including rejected candidates, so no eligible row is skipped or
  duplicated and sparse pages make monotonic progress. `has_more` is derived
  from an actual `limit+1` candidate beyond that scan frontier, never guessed
  from the number of ready rows. Category/search filters and stable ordering
  remain unchanged.
- Visibility unhide can make a listing orderable only after rechecking
  the same readiness predicate. Hide/pause preserves catalog kind, image state,
  image reference, price, stock, and source lineage.
- Build the exact publish response inside the catalog transaction. Obtain
  V2-004 completion material through `StoredResponseCompletionFromContext`,
  call `CompleteStoredResponseTx` on the same `coredb.Tx`, and prepare/commit
  the V2-004 completion context only with transaction success. Product,
  listing, stock, applied ledger, audit, and exact stored response therefore
  commit or roll back together. Pre-write validation, approval rejection,
  stale-version rejection, ordinary stored-response completion failure, and
  any transaction that fully rolls back leave zero `catalog_publish_ledger`
  rows and zero catalog mutation/audit completion.
- `repair_required` is reserved only for a genuinely ambiguous commit
  acknowledgement or post-commit evidence failure after reconnect proves the
  atomic transaction committed. It is an idempotent compare-and-swap
  reclassification of that same existing `applied` ledger row, never a second
  insert with the same identity. It preserves committed hashes/counts,
  records one safe repair audit and deterministic recovery identity, and
  transitions back to the single terminal `applied` state only after bounded
  recovery proves the V2-004 stored response and catalog state agree. Never
  classify ordinary completion failure or a fully rolled-back attempt as
  repair-required.

## Tasks

For every RED task below, run its matching focused Go/Node command from
`Verification` through the cloud worker before implementation and require a
failure that names the missing column, constraint, enum, readiness, hash, or
runtime behavior. After the minimum implementation, rerun the same command and
require exit `0`; retain both artifacts.

### Task 1: RED and implement the V2-029-owned prerequisite

- [ ] Add pure scalar/batch tests for exact variants, order, bounds, guard
  failure, wrong scope, unsafe references, duplicates, and bounded errors.
- [ ] Add caller-transaction tests proving no nested tenant transaction opens,
  cancellation/rollback propagate, and the HTTP service still writes its
  existing audit through its original path.
- [ ] Move deterministic image construction into
  `testsupport/uploadfixture`; prove both V2-029 and V2-024 tests consume it and
  production packages do not.
- [ ] Run focused V2-029 cloud verification, commit as
  `refactor(v2-029): expose transactional image readiness`, then obtain
  `codex-auto-review`/Terra `xhigh` approval before proceeding.

### Task 2: RED resolved domain and transaction-seam proof

- [ ] Require the store seam to reject blank/unknown resolved compatibility
  facts and accept only closed explicit domain values, without asserting wire
  requiredness or omission behavior.
- [ ] Prove the V2-029 resolver accepts `coredb.Tx` or the accepted minimal
  query interface, opens no nested transaction, and remains mockable without a
  concrete pgx transaction.

### Task 3: RED migration/source-contract tests

- [ ] Require exact additive columns, conservative backfills, no defaults,
  closed checks, orderable implication, version bump, expand-only Down, and
  no predecessor migration diff.
- [ ] Prove a pre-compatibility database upgrades with all products packaged
  and every listing pending/non-orderable even when it already has an image ID.
- [ ] Prove invalid rows, direct orderable/pending writes, and destructive
  rollback fail atomically.

### Task 4: RED RLS and readiness integration tests

- [ ] Build ready, pending, quarantined, infected, incomplete,
  wrong-variant-count, and cross-tenant/store/outlet product-image fixtures
  through existing V2-029 test helpers.
- [ ] Prove only the exact same-scope ready fixture can satisfy a ready
  publication, list/detail read, snapshot, or unhide.
- [ ] Prove no-context and cross-tenant runtime identities cannot read the
  catalog row or V2-029 readiness projection and tenant context does not leak
  across pooled transactions.
- [ ] Prove sparse ready-image list pages preserve filters/order, make bounded
  progress with a last-scanned signed cursor, and neither skip nor duplicate
  ready listings across page boundaries.

### Task 5: Implement migration, SQLC source, and generated output

- [ ] Write the audited expand-only migration and live catalog tests.
- [ ] Extend every explicit product/listing SELECT and RETURNING projection,
  publish upsert, visibility update, and readiness-filtered read/snapshot query.
  Do not use `SELECT *`.
- [ ] Make the product upsert expose the prior-versus-new compatibility change
  needed to set listing `force_visible_version_bump`; prove catalog-kind-only
  and image-reference-only changes increment the listing version once, while
  identical replay does not.
- [ ] Add deterministic sibling discovery/locking in ascending listing ID and
  one fan-out version update driven by the combined per-product/per-listing
  delta. Lock products/listings before `beforeHash`; share the lock order with
  visibility. Preserve input row-count equations and add the unconditional
  `listing_fanout_updated_count` fact for unique non-input siblings across the
  migration, ledger SQL/models, response, audit, canonical hashes, and stored
  response.
- [ ] Regenerate `queries_v2_024.go` through the repository's isolated sqlc
  v1.29.0 procedure; record source/generated SHA-256 provenance and do not
  hand-edit generated Go.
- [ ] Record the exact column/check/backfill/readiness facts Plan 13 must bind
  into stable DB-gate codes; do not edit the shared DB gate in this checkpoint.

### Task 6: RED publish/idempotency/hash/fan-out tests

- [ ] Add packaged/fresh-produce publish fixtures for pending, blocked, ready,
  missing image, unsafe image, and cross-scope image states.
- [ ] Prove any invalid row aborts the complete batch and creates no partial
  product/listing/stock/ledger state.
- [ ] Prove identical replay returns the stored response without a version
  bump and conflicting kind/image-state/image-reference replay is rejected.
- [ ] Prove before/after hashes change for each compatibility fact and contain
  no raw upload metadata.
- [ ] Prove one product delta updates every scoped sibling exactly once,
  multiple batch rows do not double bump, cross-scope siblings remain
  untouched, stale expected versions abort all work, crash/rollback leaves no
  bump/hash/audit/mutation, and stored replay adds no second bump.
- [ ] Prove the exact response uses
  `StoredResponseCompletionFromContext`/`CompleteStoredResponseTx` in the same
  `coredb.Tx`; ordinary completion failure and fully atomic rollback create
  zero ledger/domain mutation. Simulate only a genuinely ambiguous
  commit-acknowledgement/post-commit evidence failure, then prove reconnect
  verification CAS-reclassifies the same applied ledger exactly once,
  preserves hashes/counts, records one safe repair audit, and bounded recovery
  returns it to the single applied terminal state without a second mutation.
- [ ] Race publish fan-out against visibility hide/unhide and prove the shared
  deterministic lock order yields one serial result, no deadlock, no lost
  version, and hashes matching the committed serialization.

### Task 7: Implement deep runtime adapters

- [ ] Add both values to publish request/domain/store params and response
  models, then call one shared readiness/eligibility seam.
- [ ] After every SQL projection and adapter supplies explicit resolved facts,
  compose Plan 10's shared static compatibility validation into the existing
  `ValidatePublishInput`, published-read, and
  `ValidateCheckoutSnapshotEligibility` entry points. Prove blank/unknown
  values and unsafe state/orderability/image combinations fail closed through
  those real APIs; never introduce an implicit zero-value default.
- [ ] Consume the review-clean V2-029 transactional scalar/batch resolver.
  Plan 12 supplies its production instance; nil, unavailable, malformed, or
  disabled resolvers deny ready visibility.
- [ ] Recheck readiness inside the publish transaction immediately before
  upserts and hash finalization.
- [ ] Apply fail-closed filters to list/detail/snapshot and readiness recheck
  to visibility unhide.
- [ ] Update only the named existing V2-004/V2-029/httpserver test fixtures
  needed for new non-null fields. Document each ownership expansion in review
  evidence; do not open another repair lane.

### Task 8: Injected live deep-module proof

- [ ] Against disposable migrated PostgreSQL, construct the Plan 11 deep
  publish/read/snapshot/visibility modules with the review-clean transactional
  readiness resolver injected directly; do not require Plan 12 routes,
  OpenAPI, generated client, or production startup wiring.
- [ ] Prove both kinds, all states, RLS denial, failure-ledger split, sibling
  fan-out, publish-versus-visibility locking, and expand-only `Down`.
- [ ] Record the complete Plan 11 source SHA and live report. Plan 13 owns
  disabled deployment/startup/drain/re-enable/mixed-version proof.

### Task 9: Focused verification, commit, and review

- [ ] Run the exact commands below through `zapna-cloud-worker`, record full
  evidence, and run local `git diff --check`.
- [ ] Commit as `feat(v2-024): persist catalog image compatibility`.
- [ ] Run `codex-auto-review` at `xhigh` for migration/RLS/idempotency/
  concurrency/failure paths and Terra at `xhigh` for V2-024/V2-029/V2-025
  authority and transaction semantics. Repair proved P0-P2 findings and repeat.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/uploads ./internal/testsupport/uploadfixture -run "Test.*ProductImageReadiness" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/catalog ./internal/db -run "Test.*(CatalogKind|PrimaryImage|Compatibility|ImageReadiness|Publish|Snapshot|Visibility)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
$env:ZAPNA_REQUIRE_INTEGRATION_DB='1'
$env:ZAPNA_TEST_MIGRATOR_DATABASE_URL='postgres://zapna_test_migrator:zapna_test_migrator@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_DATABASE_URL='postgres://zapna_test_runtime:zapna_test_runtime@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_RAW_EXECUTOR_DATABASE_URL='postgres://zapna_test_raw_executor:zapna_test_raw_executor@127.0.0.1:5432/zapna_test?sslmode=disable'
$env:ZAPNA_TEST_MAINTENANCE_DATABASE_URL='postgres://zapna_test_maintenance:zapna_test_maintenance@127.0.0.1:5432/zapna_test?sslmode=disable'
Push-Location services/core; go test -tags=integration ./internal/db ./internal/catalog ./internal/uploads -run "Test.*(V2024CatalogKindImageState|CatalogImageReadiness|CatalogRLS)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
corepack pnpm db:migration:check --report json --spec V2-024
```

Local deterministic checks:

```powershell
git diff --check
git diff -- services/core/migrations/202607090024_v2_024_catalog_core.sql services/core/migrations/202607100029_v2_029_uploads.sql
```

The second command must print no diff.

## Acceptance Criteria

- [ ] Migration is collision-free, additive, conservative, expand-only, and
  leaves predecessor migrations untouched.
- [ ] Every persisted product/listing has a closed explicit fact.
- [ ] Ready publication/read/snapshot/unhide reuses current same-scope V2-029
  readiness and fails closed without leaking existence.
- [ ] RLS, idempotency, batch atomicity, visible versions, hashes, audit, and
  rollback invariants pass live PostgreSQL evidence.
- [ ] Apart from the explicitly listed, separately committed and reviewed
  V2-029 transactional-readiness prerequisite, no V2-029 production mutation,
  upload migration, route/API change, or authority change occurs. No V2-025
  approval authority, V2-066 image authority, OpenAPI, generated-client, or
  shared runtime edit occurs.
