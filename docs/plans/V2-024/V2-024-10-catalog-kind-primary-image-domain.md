# V2-024 Catalog-Kind And Primary-Image Domain Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans` and `test-driven-development` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add the pure V2-024 domain contract for catalog kind, primary-image state, publication eligibility, visible-version changes, and canonical hash participation.

**Architecture:** The existing `internal/catalog` package remains the only
catalog decision module. Two closed value types and one shared compatibility
decision seam are reused by publish, reads, snapshots, and visibility; this
slice has no SQL, route, OpenAPI, generated-client, upload-runtime, or shared
runtime edits.

**Tech Stack:** Go 1.26.4, standard-library validation and SHA-256.

---

## Prerequisites And Boundary

- Hard dependency: Plan 09 is committed and independently review-clean.
- Use Ponytail at `full`, `zapna-with-tenant`, `zapna-paise-discipline`,
  `zapna-pii-scrubber-india`, and `verification-before-completion`.
- V2-024 owns catalog facts. V2-029 owns image readiness. V2-025 owns approved
  mapping/apply. V2-050 owns public contracts.
- This slice defines no upload lookup and cannot mark an image ready from a
  UUID, filename, source row, Gemini suggestion, or catalog kind.

## Owned Files

- Modify: `services/core/internal/catalog/types.go`
- Create: `services/core/internal/catalog/compatibility.go`
- Create: `services/core/internal/catalog/compatibility_test.go`
- Modify: `services/core/internal/catalog/validation.go`
- Modify: `services/core/internal/catalog/validation_test.go`
- Modify: `services/core/internal/catalog/test_fixtures.go`
- Evidence: `docs/release/production-readiness/v2-024/reviews/10-catalog-kind-primary-image-domain/verification-commands.json`

## Domain Contract

- `CatalogKind` accepts exactly `packaged|fresh_produce`.
- `PrimaryImageState` accepts exactly `pending|ready|blocked`.
- Returned enum inventories are immutable copies and preserve the order above.
- `CatalogProduct` carries `CatalogKind` and `ImageUploadID`.
- `CatalogListing` carries `PrimaryImageState`.
- `CatalogPublicationEligibility` accepts catalog product, listing, category,
  stock, and a server-owned `ImageReadiness` decision. It never performs I/O.
- `ImageReadiness` contains only `Ready bool` and a bounded reason enum. It
  contains no object key, signed URL, raw variant metadata, filename, or
  cross-tenant detail.
- A ready image requires a non-empty upload ID and server-owned readiness.
  Pending/blocked state or absent/unready image makes the listing ineligible.
- Ineligible customer-read and checkout decisions use existing
  `catalog.listing_not_published`; stock/price/stale-version problems retain
  their existing precedence after publication eligibility succeeds.
- Fresh produce may omit MRP. Packaged rows are not rejected solely for absent
  MRP because legal/commercial applicability is supplied by V2-025, not
  inferred here.

## Tasks

For every RED task below, run the first matching focused command from
`Verification` through the cloud worker before implementation and require a
failure caused by the missing compatibility contract. After the minimum
implementation, rerun the same command and require exit `0`; record both
artifacts.

### Task 1: RED closed-enum and mutation tests

- [ ] Add table tests proving only the two catalog kinds and three image states
  validate and that blank, case variants, whitespace-padded, unknown, import
  kind, and upload kind values fail.
- [ ] Prove callers cannot mutate the registry returned by
  `CatalogKinds()`/`PrimaryImageStates()`.
- [ ] Prove fixtures explicitly name both facts; no fixture obtains a default
  from a zero value.

### Task 2: RED publication and orderability matrix

- [ ] Add a complete decision table for both catalog kinds across image states,
  absent/present image ID, ready/unready server decision, product/listing/category
  status, and `is_orderable`.
- [ ] Require published customer visibility and checkout eligibility only for
  `ready + image ID + server ready`; require `is_orderable` false for pending
  and blocked.
- [ ] Prove cross-scope/not-found/quarantined/non-clean/incomplete/variant-missing
  readiness reason values all collapse to the same safe not-published decision.
- [ ] Prove fresh produce with nil MRP can be eligible and packaged nil MRP
  remains delegated to the existing applicability contract.

### Task 3: RED visible-change and hash facts

- [ ] Add a pure `CatalogCompatibilityFacts` representation containing
  `catalog_kind`, `primary_image_state`, `image_upload_id`, and derived
  orderability.
- [ ] Prove changing any one fact changes its canonical SHA-256 input and is a
  visible listing change; identical facts are replay-stable.
- [ ] Prove JSON/object field order and caller slice order cannot change the
  canonical digest.

### Task 4: Implement the minimum shared domain seam

- [ ] Add closed typed constants, validators, and immutable inventory helpers.
- [ ] Extend `CatalogProduct` and `CatalogListing` with explicit fields and
  update named fixtures.
- [ ] Implement one publication-eligibility decision reused by later
  publish/read/snapshot/visibility adapters. Do not duplicate the matrix in
  four call sites.
- [ ] Provide one shared static compatibility validator used by the pure
  publish and checkout compatibility decisions so invalid/blank kinds,
  invalid image states, orderable-without-ready, and ready-without-image fail
  closed with bounded fields/reasons. Do not compose it into the existing live
  `ValidatePublishInput` or `ValidateCheckoutSnapshotEligibility` entry points
  in this pre-migration slice: established runtime adapters cannot yet populate
  the new persisted facts, and defaulting zero values would violate the
  fail-closed contract and pre-empt Plan 12's wire-migration decision. Plan 11
  owns that composition after its migration, explicit projections, and
  resolved domain/store models exist.
- [ ] Add a deterministic canonical hash helper using a fixed struct and
  standard-library JSON/SHA-256; no map iteration or raw external material.

### Task 5: Focused cloud verification and review checkpoint

- [ ] Run the exact commands below through `zapna-cloud-worker`; record source
  SHA, command, exit, summary, duration, and artifact.
- [ ] Run local `git diff --check` and prove the diff contains no SQL, route,
  OpenAPI, client, V2-029 production, V2-025, V2-035, V2-048, or V2-066 edit.
- [ ] Commit as `feat(v2-024): add catalog image compatibility domain`.
- [ ] Run independent `codex-auto-review` at `xhigh` for validation/hash/failure
  paths and Terra at `xhigh` for catalog/upload/approval authority. Repair
  every proved P0-P2, rerun focused verification, and repeat affected reviews.

## Verification

Run only through `scripts/worker.ps1 run -RemoteCommand`:

```powershell
Push-Location services/core; go test ./internal/catalog -run "Test.*(CatalogKind|PrimaryImage|PublicationEligibility|CompatibilityFacts|CompatibilityHash)" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/catalog -run "Test.*(Validation|Publish|Checkout).*Compatibility" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/catalog -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
```

Local deterministic check:

```powershell
git diff --check
```

## Acceptance Criteria

- [ ] Closed kinds/states and one shared fail-closed decision are implemented.
- [ ] Ready cannot be inferred from an image ID or catalog kind.
- [ ] Fresh-produce optional MRP and packaged applicability ownership are
  preserved.
- [ ] New facts deterministically participate in visible-change/hash decisions.
- [ ] Pure publish/checkout compatibility decisions reject every invalid
  static combination; Plan 11 remains explicitly responsible for composing
  the shared validator into existing live entry points after persistence.
- [ ] No persistence, route, generated, shared runtime, or foreign-spec
  production file changes in this slice.
