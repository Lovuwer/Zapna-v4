# V2-025 Durable Apply-Outcome Read Handoff Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `executing-plans`,
> `ponytail` at `full`, `zapna-with-tenant`, `zapna-cloud-worker`, and
> `verification-before-completion`. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Add the V2-025-owned, read-only durable handoff that lets V2-024
published-confirmation compare one import run's apply ledger with its catalog
publish receipt and current catalog/stock authority.

**Architecture:** `catalogimport` owns one exact-scope SQLC read and typed
adapter over existing `catalog_import_run`, `catalog_apply_ledger`, and the
reviewed V2-024 `catalog_publish_ledger` receipt. It returns durable facts and
safe absence/corruption errors only; it never writes, starts idempotency,
repairs/retries, or infers confirmation. A caller-owned transaction-bound
read session lets V2-024 Plan 18 compose one RLS-consistent snapshot without
nested `WithTenant`. Shared route/OpenAPI/generated-client/runtime work is
deferred to a later accepted serialized V2-050 integration plan extending
V2-050 Plans 02-03.

**Tech Stack:** Go 1.26.4, pgx v5, SQLC, PostgreSQL 16.8, V2-004 tenant/RLS
context, V2-025 Plans 07-09, and V2-024 Plans 16-17.

---

## Authority and boundaries

- Owning spec: `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`.
- Preconditions: review-clean V2-025 Plans 01-09, V2-024 Plans 16-17, and
  V2-004/V2-026 foundations. Plan 08/04 must expose the durable apply-ledger
  catalog-publish input hash and linked publish-ledger ID; if absent, stop and
  amend the owning plan rather than derive a value from response bytes or IDs.
- V2-024 Plan 16 exclusively owns receipt columns, input-hash production,
  receipt SQLC source, and receipt immutability. Plan 10 only consumes its
  reviewed read fields and adds no V2-024 migration, trigger, writer, or
  published-row projection.
- The reviewed Plan 04 repair predecessor must first merge migration
  `202608010036_v2_025_catalog_apply_receipt_agreement.sql`, which adds
  `catalog_apply_ledger.catalog_publish_ledger_id`,
  `catalog_apply_ledger.catalog_publish_input_hash`, and
  `catalog_publish_ledger.catalog_publish_input_hash`. Its V2-024 transaction
  result produces the canonical input hash, its receipt insert persists it,
  and its V2-025 apply transition copies the exact receipt pointer/hash into
  the apply ledger in the same transaction. Plan 10 cannot execute against a
  candidate lacking that reviewed migration and writer chain.
- Plan 07's `/v1/catalog-import/runs/{import_run_id}` run-detail read remains
  unchanged. Plan 10 freezes a separate later operator handoff.
- Stop after this seam, its focused cloud-worker evidence, and Plan 11's
  independent review. Do not wire HTTP/OpenAPI/generated clients/runtime,
  V2-013/UI, apply/recovery, stock, catalog writes, or a new namespace.

## Frozen product read interface

```go
type ApplyOutcomeReadQuery struct { ImportRunID string }

type ApplyState string
const (
    ApplyStatePending ApplyState = "pending"
    ApplyStateApprovalRevoked ApplyState = "approval_revoked"
    ApplyStateApplied ApplyState = "applied"
    ApplyStateFailed ApplyState = "failed"
    ApplyStateRepairRequired ApplyState = "repair_required"
    ApplyStateRolledForward ApplyState = "rolled_forward"
)

type ReceiptClassification string
const (
    ReceiptApplied ReceiptClassification = "applied"
    ReceiptFailed ReceiptClassification = "failed"
    ReceiptRepairRequired ReceiptClassification = "repair_required"
    ReceiptRolledForward ReceiptClassification = "rolled_forward"
    ReceiptRolledBack ReceiptClassification = "rolled_back"
)

type ApplyOutcomeCounts struct {
    ApprovedRows, CreatedProducts, UpdatedListings, UpdatedStock *int32
    StockRebaseExceptions *int32
}

type ReceiptAgreementCounts struct {
    ApprovedRows, ProductCreated, ListingUpdated int32
    ListingFanoutUpdated, StockCreated, StockUpdated int32
    PublishedListings, PublishedStock int32
}

type ApplyOutcomeRead struct {
    ImportRunID string
    ImportRunState ImportRunState
    ImportRunVersion uint64
    ApplyLedgerID *string
    ApplyState *ApplyState
    ApplyLedgerVersion *uint64
    Counts *ApplyOutcomeCounts
    IdentityBindingSetHash *string
    CatalogPublishRowsHash *string
    CatalogPublishInputHash *string
    ApplyBeforeHash *string
    ApplyAfterHash *string
    CatalogPublishLedgerID *string
    ReceiptClassification *ReceiptClassification
    ReceiptBeforeHash *string
    ReceiptAfterHash *string
    ReceiptCounts *ReceiptAgreementCounts
}

type ApplyOutcomeReadSession struct {
    // opaque transaction, query, and trusted-scope state
}

func BindApplyOutcomeRead(
    context.Context, db.Tx, Scope,
) (*ApplyOutcomeReadSession, error)

func (s *ApplyOutcomeReadSession) Read(
    context.Context, ApplyOutcomeReadQuery,
) (ApplyOutcomeRead, error)

func (s *Service) ReadApplyOutcome(
    context.Context, Scope, ApplyOutcomeReadQuery,
) (ApplyOutcomeRead, error)
```

The result exposes exact import-run/apply-ledger/receipt IDs, states, versions,
approved/update/exception counts, identity-binding-set hash, catalog
publish-row hash, catalog-publish input hash, ledger/receipt before and after
hashes, and receipt classification. It never exposes actors, source or
provenance values, row bodies, object keys, idempotency keys, response bytes,
`confirmation_state`, a generic `projection_hash`, or recovery facts. V2-024
Plan 18 alone decides whether published catalog/stock is confirmed.
Every pointer inside `ApplyOutcomeCounts` preserves SQL presence independently;
pending and revoked generations expose the required approved-row count without
substituting zero for terminal counts that do not exist yet.

The later transport handoff, implemented only by that serialized V2-050
integration plan, is frozen:

| Item | Contract |
|---|---|
| Method/path | `GET /v1/operator/imports/{import_run_id}/published-confirmation` |
| Operation | `getOperatorImportPublishedConfirmation` |
| Capability | `catalog.import.run.read` |
| Scope/auth | Authenticated tenant member; tenant from auth and trusted store/outlet from route security; exact run membership; no body/query scope |
| Idempotency/version input | None; response carries durable run/apply versions |
| Not-found | Missing and wrong tenant/store/outlet both concealed as `object.not_found` |
| Owner | A later accepted serialized V2-050 integration plan extending V2-050 Plans 02-03 owns the route record, OpenAPI, generated client, registry metadata, and runtime composition; V2-024 Plan 18 owns the confirmation response assembled from this internal handoff plus V2-024 published state |

This route is under the existing `/v1/operator` namespace. No `/v1/catalog`
route, new first-level namespace, or V2-024 transport is proposed.

## State, presence, and safe corruption rules

Use nullable scans; SQL `NULL` never becomes an empty ID, zero version, zero
count, or successful hash.

| Import run state | Selected-generation apply/receipt presence | Valid read |
|---|---|---|
| `created`, `validating`, `preview_ready`, `review_in_progress`, `validation_failed`, `cancelled`, `superseded` | No selected generation or receipt; historical revoked generations may exist | Run ID/state/version only; preserve and ignore history |
| `approval_revoked` | Latest revoked approval evidence's exact `approval_revoked` ledger; no receipt | Exact historical ledger ID/version/hash, no receipt |
| `approved`, `applying` | Exactly one `pending` ledger; no receipt | Ledger ID/version, approved count, canonical identity hash; input hash only when durably present |
| `applied` | `applied` or `rolled_forward` ledger and one linked receipt | All IDs, versions, counts, hashes, and receipt classification; exact agreement required |
| `apply_failed` | `failed` ledger; absent or matching `failed`/`rolled_back` receipt | Durable facts only; never a success claim |
| `repair_required` | `repair_required` ledger; absent or matching `repair_required` receipt | Durable facts only; never recovery or success inference |

The selected generation is never chosen by `import_run_id` alone. For
`approved`, `applying`, and terminal apply states, select the unique
`catalog_publish_approval_evidence.state='approved'` row for the scoped run
and follow its immutable `v2_025_apply_ledger_id`. For
`approval_revoked`, mirror the accepted Plan 08 authority: select the latest
revoked evidence by `created_at DESC, approved_evidence_ref DESC` and follow
its immutable ledger ID. Other states select no generation. Return explicit
`selected_evidence_count` and `selected_apply_ledger_count`; each required
selected generation must produce exactly one of each. Older revoked or
superseded generations remain valid history and are neither folded into the
result nor rejected.

For terminal success, receipt and apply ledger must agree on run/apply IDs,
identity-set hash, catalog-publish input hash, before hash, after hash,
approved rows, created products, updated listings, and updated stock.
`CatalogPublishRowsHash` comes from the selected immutable approval evidence
linked to the selected apply ledger. The current schema does not duplicate
that hash on the receipt, so Plan 10 must not invent or derive a receipt-side
copy.
`created_products = receipt.product_created_count`,
`updated_listings = receipt.listing_updated_count +
receipt.listing_fanout_updated_count`, and
`updated_stock = receipt.stock_created_count + receipt.stock_updated_count`;
`PublishedListings` and `PublishedStock` copy the receipt's immutable
listing/stock row counts for later current-lineage observation. Tests vary
every receipt component independently. Any
missing/duplicate/malformed/wrong-
scope row, impossible state pair, negative count, non-canonical hash, or
agreement mismatch maps to safe `system.dependency_unready`; do not repair,
retry, omit, or infer. Context cancellation and deadlines remain `ctx.Err()`
at the product/session boundary and are mapped exactly once by the later
transport. Wrong-scope/not-found maps to concealed `object.not_found`.

## Owned files and tasks

- Create `services/core/internal/catalogimport/apply_outcome_read.go` and
  focused unit tests.
- Create `services/core/internal/catalogimport/apply_outcome_postgres.go`,
  adapter tests, and a database-backed integration test.
- Modify `services/core/internal/catalogimport/service.go` and focused service
  tests only for `ReadApplyOutcome` and capability-before-lookup behavior.
- Modify `services/core/internal/db/queries/v2_025_catalog_import.sql` only
  with one generated `:one` aggregate read query joining the exact scoped run
  to the state-selected approval evidence and then its immutable
  `v2_025_apply_ledger_id`. Return `selected_evidence_count`,
  `selected_apply_ledger_count`, and `linked_receipt_count` plus nullable
  receipt facts; it must return one aggregate row without selecting an
  arbitrary ledger or receipt. Regenerate `queries_v2_025.go` and add
  `v2_025_catalog_import_outcome_query_test.go` for SQL shape.

### Task 1: Pure contract and matrix

- [ ] RED/GREEN tests cover every state row, nullable versus present values,
  canonical IDs/enums/versions/hashes, count bounds, classifications, and
  every one-field agreement mismatch.
- [ ] Prove explicit `IS NOT NULL` before regex checks, no first-row-wins on
  duplicate receipts, and no confirmation/recovery inference.

### Task 2: Query, adapter, and service

- [ ] Add a read-only SQLC aggregate query with exact
  tenant/store/outlet/run predicates, no mutation CTE/`FOR UPDATE`, and no
  source/provenance/actor/idempotency columns. Follow the state-selected
  evidence to its exact apply-ledger ID; never join a ledger by run ID alone.
  Return exact selected-evidence/selected-ledger/linked-receipt counts and
  reject invalid state-required cardinality. Read only the reviewed V2-024
  receipt agreement fields.
- [ ] Implement standalone `ReadApplyOutcome` in one V2-004 tenant read
  transaction by delegating to `BindApplyOutcomeRead(...).Read(...)`.
  `BindApplyOutcomeRead` accepts the caller's existing `db.Tx` plus the
  normalized trusted `Scope`, validates/seals tenant/store/outlet once, and
  returns the opaque `ApplyOutcomeReadSession`. The session owns no pool,
  starts/commits/rolls back no transaction, rechecks the sealed scope for each
  query, and exports no `pgx.Tx`, SQLC query, mutation, or write capability.
  V2-024 Plan 18 receives only this narrow session interface from the later
  composition owner; neither product package imports the other's write
  service.
- [ ] Check `catalog.import.run.read` before lookup; emergency pause preserves
  this read; perform no idempotency, audit mutation, lock, apply, repair, or
  external call. Prove two-tenant RLS, wrong store/outlet, cancellation,
  database failure, duplicate receipt, and query fan-out behavior.

### Task 3: Handoff evidence

- [ ] Prove V2-024 can consume the session without nested `WithTenant` and can
  compare the facts without adding a second projection.
- [ ] Run the exact cloud-worker commands below, record job IDs, exits,
  selected/pass/fail/skip counts, zero skips, duration, SQLC second-run hash,
  artifact paths, and a changed-path/privacy manifest. Stop for Plan 11.

## Exact Linux cloud-worker verification

Run all Go, SQLC, and integration commands through the worker; local work is
limited to `git diff --check` and source inspection. Require
`ZAPNA_AUTHORITY_TEST_CLUSTER_URL`; zero selected tests or any selected skip is
a blocker.

```powershell
& 'C:\Users\Joel\.codex\skills\zapna-cloud-worker\scripts\worker.ps1' run -RemoteCommand @'
set -euo pipefail
cd /home/jtkongogle25_gmail_com/zapna-snapshots/v2025-outcome-read-plan/services/core
go test -json ./internal/catalogimport ./internal/db -count=1 -run 'Test(ApplyOutcome|ReadApplyOutcome|ApplyOutcomeAgreement|ApplyOutcomeStateMatrix)' | tee /tmp/v2025-outcome-unit.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-outcome-unit.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
go vet ./internal/catalogimport
find internal/db -maxdepth 1 -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum > /tmp/v2025-outcome-generated.before
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.29.0@sha256:0de3f476fb9c11192b4dd5413c531512e9fc5b3ec3cce075b7d7b4709a0c3e58 generate -f sqlc.yaml
find internal/db -maxdepth 1 -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum > /tmp/v2025-outcome-generated.first
diff -u /tmp/v2025-outcome-generated.before /tmp/v2025-outcome-generated.first
docker run --rm -v "$PWD:/src" -w /src sqlc/sqlc:1.29.0@sha256:0de3f476fb9c11192b4dd5413c531512e9fc5b3ec3cce075b7d7b4709a0c3e58 generate -f sqlc.yaml
find internal/db -maxdepth 1 -type f -name '*.go' -print0 | sort -z | xargs -0 sha256sum > /tmp/v2025-outcome-generated.second
diff -u /tmp/v2025-outcome-generated.first /tmp/v2025-outcome-generated.second
: "${ZAPNA_AUTHORITY_TEST_CLUSTER_URL:?ZAPNA_AUTHORITY_TEST_CLUSTER_URL is required}"
export ZAPNA_REQUIRE_INTEGRATION_DB=1
go test -json -tags=integration -p=1 ./internal/catalogimport ./internal/db -count=1 -run 'Test(ApplyOutcome|ReadApplyOutcome).*Integration' | tee /tmp/v2025-outcome-integration.jsonl
node -e 'const fs=require("fs");const e=fs.readFileSync("/tmp/v2025-outcome-integration.jsonl","utf8").trim().split(/\n/).filter(Boolean).map(JSON.parse);const r=e.filter(x=>x.Action==="run"&&x.Test).length;const s=e.filter(x=>x.Action==="skip"&&x.Test).length;if(r===0||s!==0)process.exit(1);'
'@
```

Record worker evidence; missing worker, authority database, SQLC/query
prerequisite, or required artifact blocks the slice. No local build/test or
install output substitutes for this cloud-worker evidence.

Before the block, the queue coordinator starts the worker if needed, binds the
remote snapshot to the exact candidate with a local/remote SHA-256 manifest,
and records worker status plus the job ID. Plan 10 owns no worker lifecycle:
the queue coordinator may retain it only for consecutive queued tasks and must
record final `TERMINATED` proof when the queue ends.

## Acceptance and stop

- [ ] The seam returns exact durable IDs, states, versions, counts, hashes,
  and receipt classification with safe absence/corruption behavior.
- [ ] Reads are tenant/RLS consistent, side-effect free, idempotency-free,
  recovery-free, and composable without nested tenant transactions.
- [ ] The exact operator handoff is reserved under `/v1/operator` with
  `catalog.import.run.read`; shared transport waits for a later accepted
  serialized V2-050 integration plan extending Plans 02-03.
- [ ] Focused evidence is fresh, nonzero, zero-skip, and handed to Plan 11.
  Do not claim V2-024 confirmation or production readiness.
