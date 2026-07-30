# V2-025 Prerequisites And Domain Contract Plan

**Goal:** Freeze current-head dependencies and implement the smallest pure
`catalogimport` contract for deterministic preview, row decisions, approval
binding, observation provenance, and sealed apply results.

**Architecture:** Domain values contain no database, HTTP, generated-client, or
provider dependency. Canonical hashing and source-observation normalization are
pure and versioned. Persistence and handlers consume these values in later
plans.

## Preconditions

Before editing:

1. Verify the planning-base ancestry and all hashes in Plan 00.
2. Confirm V2-029 image-readiness, V2-033 staged parse rows/import kind, merged
   V2-024 compatibility fields, V2-004 retry/restart transaction helpers, and
   V2-050 namespace foundations exist on the selected base.
3. Record that focused V2-068 stock rebase may still be blocked. That blocks
   stock apply, not pure domain work.
4. Run `git status --short`; the owned worktree must have no unexpected
   overlapping changes.

## Owned files

Create only:

- `services/core/internal/catalogimport/doc.go`
- `services/core/internal/catalogimport/types.go`
- `services/core/internal/catalogimport/types_test.go`
- `services/core/internal/catalogimport/problems.go`
- `services/core/internal/catalogimport/problems_test.go`
- `services/core/internal/catalogimport/guards.go`
- `services/core/internal/catalogimport/guards_test.go`
- `services/core/internal/catalogimport/provenance.go`
- `services/core/internal/catalogimport/provenance_test.go`
- `services/core/internal/catalogimport/preview.go`
- `services/core/internal/catalogimport/preview_test.go`
- `services/core/internal/catalogimport/sealed_result.go`
- `services/core/internal/catalogimport/sealed_result_test.go`
- `services/core/internal/catalogimport/testdata/v2_025_preview_cases.json`
- `services/core/internal/catalogimport/testdata/v2_025_provenance_cases.json`

Do not edit migration, SQLC, handler, runtime, V2-024 publisher, V2-068, OpenAPI,
or generated-client files in this plan.

## Contract

Publish a transaction-free interface vocabulary:

```go
type ImportRunState string

const (
    ImportRunCreated          ImportRunState = "created"
    ImportRunValidating       ImportRunState = "validating"
    ImportRunPreviewReady     ImportRunState = "preview_ready"
    ImportRunReviewInProgress ImportRunState = "review_in_progress"
    ImportRunApproved         ImportRunState = "approved"
    ImportRunApplying         ImportRunState = "applying"
    ImportRunApplied          ImportRunState = "applied"
    ImportRunValidationFailed ImportRunState = "validation_failed"
    ImportRunApplyFailed      ImportRunState = "apply_failed"
    ImportRunRepairRequired   ImportRunState = "repair_required"
    ImportRunCancelled        ImportRunState = "cancelled"
    ImportRunApprovalRevoked  ImportRunState = "approval_revoked"
    ImportRunSuperseded       ImportRunState = "superseded"
)

type RowDecision string

const (
    DecisionAccept     RowDecision = "accept"
    DecisionEditAccept RowDecision = "edit_accept"
    DecisionReject     RowDecision = "reject"
    DecisionHold       RowDecision = "hold"
)

type RowCoordinate struct {
    SourceSheetName string
    SourceRowNumber uint64
    StagedRowID, RowSHA256 string
}

type GuardSnapshot struct {
    CreateEnabled, ValidateEnabled, ApproveEnabled, ApplyEnabled bool
    EmergencyPaused bool
}

type ObservationProvenance struct {
    Kind, SourceReference, OriginalValue, Timezone, Precision, EvidenceHash string
    NormalizedAt, ServerReceivedAt time.Time
    AttestedByActorID string
}

type ApplyCoordinate struct {
    TenantID, StoreID, OutletID, ImportRunID, ApplyLedgerID string
    ImportRunVersion uint64
    PreviewHash, ApprovedRowsHash, ApprovalEvidenceHash string
}

type SealedApplyResult struct {
    StatusCode int
    Body []byte
}
```

Keep UUID parsing/normalization and whole-pack values consistent with existing
V2-024 types. Do not introduce floats or an alternative money/quantity type.

## Deterministic preview contract

- Authority correction (2026-07-30): the earlier Plan 01 draft named a
  `source_sheet_index` that V2-033 does not persist. Use V2-033's immutable
  exact `source_sheet_name`, 1-based `source_row_number`, and `staged_row_id`;
  do not add a V2-033 migration or derive a parallel sheet index. Preserve the
  sheet-name bytes without text normalization and validate only V2-033's
  existing PostgreSQL constraint
  `length(btrim(source_sheet_name)) BETWEEN 1 AND 128`.
- Sort staged rows by
  `(source_sheet_name bytewise UTF-8 lexical order, source_row_number,
  staged_row_id)`.
- Preserve the V2-033 immutable `row_sha256` and exact staged-row coordinate.
  V2-033 guarantees stable staged-row identity but does not guarantee that
  `(source_sheet_name, source_row_number)` is unique, so distinct staged row
  IDs at the same sheet/row position remain valid and ordered by staged ID.
- Normalize strings with the existing import/parser conventions; never use
  locale-dependent formatting.
- Emit closed issue codes for missing required field, duplicate identity,
  missing price, missing stock, suspicious unit, price above MRP, unsafe image,
  inactive row, and stock-observation failure.
- Sort issue codes lexically and duplicate candidates by stable row coordinate.
- Build `preview_hash` as lowercase `sha256:` plus SHA-256 of the version/domain
  prefix `zapna.catalog-import.preview.v1`, followed by every field as
  `uint32-big-endian byte length || UTF-8 bytes`. Include scoped IDs, parse run
  ID/version, mapping profile identity/version or explicit absence, each
  ordered row's staged hash, normalized approved candidate bytes, issue bytes,
  observation-provenance hash, and the exact summary counts.
- Build each approved-row hash and `approved_rows_hash` with separate
  domain/version prefixes and the same unambiguous encoding.
- A hash change caused by row edit, decision version, provenance evidence
  hash, mapping
  version, image readiness, or staged evidence makes approval stale.

## Observation provenance rules

- Accept only `source_field`, `source_export_metadata`, or
  `operator_attested`.
- Freeze original value, timezone, precision, normalized instant, source
  reference, `EvidenceHash`, and attester when required. Include the evidence
  hash in canonical provenance, row, preview, approval, and apply hashes.
- Date-only/interval evidence normalizes to the earliest possible instant.
- Reject future observation relative to recorded server receipt, missing or
  mixed timezone, unparseable values, ambiguity, and unverified source-clock
  offset. Detect repeated local values from the exact adjacent IANA zone
  periods; do not cap ambiguity checks to ordinary daylight-saving shifts.
- Never substitute upload, parse, validation, approval, apply, or server
  receipt time.
- Non-stock facts may continue only in an explicitly separate atomic
  generation that carries zero stock mutations; silently dropping one invalid
  stock row from an otherwise approved stock generation is forbidden.

## Problems and guards

Define the spec problem codes exactly:

- `catalog_import.parse_run_not_staged`
- `catalog_import.mapping_profile_required`
- `catalog_import.validation_failed`
- `catalog_import.price_above_mrp`
- `catalog_import.missing_required_field`
- `catalog_import.duplicate_identity`
- `catalog_import.unsafe_image`
- `catalog_import.preview_stale`
- `catalog_import.approval_required`
- `catalog_import.apply_failed`
- `catalog_import.stock_observation_time_required`
- `catalog_import.stock_rebase_conflict`
- `catalog_import.feature_disabled`

Guard evaluation is pure, default-deny, and has a closed safe reason. Emergency
pause blocks new create/validate/approve/apply and does not block preview reads
or evidence repair reads. No raw row, source value, actor identifier,
provenance reference, or tenant coordinate enters a problem safe-facts map.

## TDD work order

1. Add strict fixture loaders and invalid-fixture tests.
2. RED/GREEN the exact primary graph
   `created -> validating -> preview_ready -> review_in_progress -> approved
   -> applying -> applied`, every typed exception state, and illegal
   transitions.
3. RED/GREEN preview stability under map order, input row order, timezone
   formatting, and repeated execution.
4. RED/GREEN hash drift for every approval-bound field.
5. RED/GREEN provenance acceptance, evidence-hash drift at every approval/apply
   boundary, and every rejection case.
6. RED/GREEN whole-pack/paise overflow and invalid quantity behavior using
   existing V2-024 values.
7. RED/GREEN guard matrix and PII-safe problem facts.
8. RED/GREEN sealed result exact-byte cloning and invalid status/body rejection.

## Focused verification

Run from `services/core`:

```powershell
gofmt -w internal/catalogimport
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go test -count=1 -v ./internal/catalogimport
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
go vet ./internal/catalogimport
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
```

Then run at the worktree root:

```powershell
git diff --check
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
git status --short
```

Record exact command, exit code, duration, test count, zero skips, and the
changed-path list. Commit only owned files after independent focused review.
Plan 02 cannot start until valid P0-P2 findings are repaired and re-reviewed.
