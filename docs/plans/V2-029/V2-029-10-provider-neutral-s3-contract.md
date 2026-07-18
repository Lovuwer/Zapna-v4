# V2-029 Provider-Neutral S3 Contract Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Generalize the existing V2-029 S3 adapter from AWS-only production assumptions to a tested provider-neutral self-hosted contract without changing upload or consumer behavior.

**Architecture:** Keep internal/uploads.UploadStorage as the single deep storage module and keep AWS SDK for Go v2 as the S3 wire-protocol client. Extract endpoint/addressing/KMS policy from storage_s3.go, require production HTTPS custom endpoints, and prove provider transparency at the existing V2-033/V2-025/V2-024 readiness interfaces.

**Tech Stack:** Go 1.26.4, AWS SDK for Go v2 S3 client, Huma v2, Postgres 16.8, existing V2-004/V2-026/V2-050 foundations.

---

## Source Inputs

- Normative spec: docs/specs/V2-029-upload-service.md.
- Approved design: docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md.
- Existing implementation: services/core/internal/uploads/storage.go, storage_ref.go, storage_s3.go, and services/core/cmd/core/upload_runtime.go.
- Consumer contract: services/core/internal/uploadcontract/api.go and docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md.
- Prerequisites: completed Plans 01 through 07 and design commit 35149df.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 provider-neutral storage amendment.
- API/runtime/RLS owner: V2-004; reuse the existing runtime and transaction patterns.
- Auth/capability/audit owner: V2-026; this slice adds no user capability or role.
- OpenAPI/generated-client owner: V2-050; existing public and readiness routes remain unchanged.
- Release evidence owner: V2-001 and V2-029 Plans 08/09.
- Forbidden/deferred scope considered: V2-048, generic file storage, customer uploads, live ERP/POS, local agents, and provider-specific product modules remain excluded.
- New foundation introduced: No.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [x] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; route architecture/source-authority findings to Terra and forensic security/failure/test review to Luna xhigh before marking this plan complete.

## V2-033 Compatibility Invariant

V2-033 must observe no behavioral or schema change. The exact StockSheetReadiness fields, route, capability, status/problem behavior, and Cache-Control: no-store contract remain unchanged. Plan 10 also closes V2-033's already-declared Plan 09 dependency by publishing the missing safe stock-sheet byte handle. That in-process handle returns the existing readiness metadata plus a bounded verified stream and never exposes an endpoint, bucket, object key, provider version ID, KMS reference, credential, or cache field.

`StockSheetReadiness` intentionally has no `scan_state` field: a successful
ready result is the V2-029-owned proof that scan/state/guard predicates passed.
V2-033 must not duplicate or infer those internal predicates from a new DTO
field.

## Owned Files And Directories

- Modify: docs/specs/V2-029-upload-service.md
- Modify: docs/plans/V2-029/V2-029-00-plan-index.md
- Modify: docs/plans/V2-029/V2-029-04-signed-upload-create-finalize-apis.md
- Create: services/core/internal/uploads/storage_s3_config.go
- Create: services/core/internal/uploads/storage_s3_config_test.go
- Create: services/core/internal/transporttls/client.go
- Create: services/core/internal/transporttls/client_test.go
- Modify: services/core/internal/uploads/storage_s3.go
- Modify: services/core/internal/uploads/storage_s3_test.go
- Modify: services/core/cmd/core/upload_runtime.go in Task 2 only for the
  mechanical existing-bool-to-addressing-enum bridge required to keep the
  repository compiling; Task 4 still owns the environment contract
- Modify: services/core/cmd/core/upload_runtime_test.go in Task 2 only to add
  the now-required private HTTPS endpoint to the existing valid staging fixture;
  Task 4 still owns the new environment parsing/negative test matrix
- Modify: services/core/internal/uploads/storage_s3_integration_test.go in Task
  2 only for the mechanical integration-tag enum callsite, then in Task 3 for
  KMS authority coverage
- Modify: services/core/cmd/core/upload_public_postgres_integration_test.go in
  Task 2 only for the mechanical integration-tag enum callsite
- Modify: services/core/internal/uploads/observability.go
- Modify: services/core/internal/uploads/observability_test.go
- Create: services/core/internal/uploads/stock_sheet_source.go
- Create: services/core/internal/uploads/stock_sheet_source_test.go
- Create: services/core/internal/uploads/stock_sheet_source_postgres_integration_test.go
- Modify: services/core/internal/uploads/readiness.go
- Modify: services/core/internal/uploads/postgres_store.go
- Modify: services/core/internal/db/queries/v2_029_uploads.sql
- Regenerate: services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go
- Modify: services/core/internal/db/v2_029_upload_integration_test.go
- Modify: services/core/internal/uploadcontract/api.go only for provider-neutral comments; DTO fields must not change
- Modify: services/core/internal/api/upload_readiness_contract_test.go
- Modify: services/core/internal/sourcetruth/upload_readiness_contract_test.go
- Modify: services/core/cmd/core/main.go
- Modify: services/core/cmd/core/main_test.go
- Modify: services/core/cmd/core/upload_runtime.go
- Modify: services/core/cmd/core/upload_runtime_test.go
- Create after completion: docs/release/production-readiness/v2-029/plan-10-verification.md

## Draft PR Continuity

- [x] Confirm PR #3 remains open, draft, based on main, and this worktree is on codex/v2-029-upload.
- [x] Keep Plan 10 implementation commits scoped to Plan 10-owned files and on the same draft branch; the final status-only bookkeeping delta is handed to the orchestration owner for commit/push.

## Tasks

### Task 1: Freeze Existing Consumer Contracts

- [x] **Step 1: Add provider-transparency characterization assertions**

Extend the readiness contract tests with this exact field allowlist. This is a
baseline characterization test and must pass before refactoring:

    wantStockSheetFields := []string{
        "upload_id", "tenant_id", "store_id", "outlet_id", "kind", "sha256",
        "detected_content_type", "final_size_bytes", "ready_at", "state",
    }
    for _, forbidden := range []string{
        "provider", "endpoint", "bucket", "object_key", "version_id",
        "kms", "credential", "cache", "origin",
    } {
        assertSchemaFieldAbsent(t, stockSheetSchema, forbidden)
    }

- [x] **Step 2: Run the focused contract tests and verify the accepted baseline**

    Push-Location services/core
    go test ./internal/api ./internal/sourcetruth ./internal/uploads -run "Test.*Upload.*Readiness|Test.*ReadyForParse" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

Expected: PASS. Any failure is a pre-existing contract defect and blocks the
provider refactor; do not manufacture a compile/fixture failure for RED.

- [x] **Step 3: Make the assertion use the existing generated schema and response fixtures without changing the DTO**
- [x] **Step 4: Rerun the command and require exit 0**
- [x] **Step 5: Commit**

    git add services/core/internal/api/upload_readiness_contract_test.go services/core/internal/sourcetruth/upload_readiness_contract_test.go
    git commit -m "test: freeze V2-029 consumer provider transparency"

### Task 2: Extract The Provider-Neutral Configuration Policy

- [x] **Step 1: Write failing table tests for production and test environments**

Use this exact addressing vocabulary:

    type S3AddressingStyle string

    const (
        S3AddressingPath          S3AddressingStyle = "path"
        S3AddressingVirtualHosted S3AddressingStyle = "virtual_hosted"
    )

The production table must accept `https://objects.internal.example` with either
explicit addressing style and reject empty endpoint, HTTP, userinfo, query,
fragment, missing host, and any TLS-insecure flag. Environment is a closed enum
(`local`, `ci`, `test`, `staging`, `production`); unknown or misspelled values
fail startup. Only `local`, `ci`, and `test` may use HTTP, and only when
`AllowInsecureTestEndpoint` is true. Public serving origins must reject
userinfo, query, fragment, and loopback hosts (`localhost`, `127.0.0.0/8`, and
`::1`) so a production-facing URL cannot silently resolve back to the single
node. Require ASCII/A-label host syntax and reject ambiguous decimal, octal,
hexadecimal, shortened, or Unicode numeric host forms that browsers can
canonicalize differently; internationalized domains remain supported through
their punycode A-label representation.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestS3StorageConfig" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

Expected: FAIL because the new addressing and endpoint policy does not exist.

- [x] **Step 3: Move static validation into storage_s3_config.go**

The configuration shape is:

    type S3StorageConfig struct {
        Region                    string
        Bucket                    string
        KMSKeyID                  string
        RawPrefix                 string
        VariantPrefix             string
        TransferTTL               time.Duration
        Environment               string
        Endpoint                  string
        AddressingStyle           S3AddressingStyle
        AllowInsecureTestEndpoint bool
        TLSCAFile                 string
        PublicBaseURL             string
    }

Keep URL parsing, environment rules, prefix normalization, and public-base URL validation private to this module. `storage_s3.go` maps S3AddressingPath to the SDK UsePathStyle option. Reuse a small `internal/transporttls` loader which starts from the system root pool and appends an optional secret-mounted PEM CA file; invalid/empty/non-file CA input fails startup and TLS verification is never disabled. Plan 12 deepens the same module for server-side mTLS rather than copying certificate parsing.

In the same task, mechanically map the existing runtime
`UploadS3UsePathStyle` boolean to `S3AddressingPath` or
`S3AddressingVirtualHosted` when constructing `S3StorageConfig`. Do not add the
new environment variable or change runtime validation yet; Task 4 owns that
contract. This narrow bridge prevents a broken intermediate commit without
retaining a duplicate compatibility field in the storage module.

Apply the same addressing-field conversion to the existing integration-tag
config literals in `storage_s3_integration_test.go` and
`upload_public_postgres_integration_test.go`. Because the accepted Compose
fixture intentionally uses the local HTTP MinIO endpoint, those literals must
also opt in explicitly with `AllowInsecureTestEndpoint: true`; this preserves
their existing test-only behavior under the new fail-closed policy. Exercise at
least one focused constructor/config regression so the opt-in is validated at
runtime, not only by compilation. Compile both integration-tag packages with an
empty test pattern so the task cannot leave optional builds broken without
requiring live services.
Update only the existing valid staging runtime fixture in
`upload_runtime_test.go` with an explicit private HTTPS endpoint so it reflects
the new static invariant; do not add Task 4's environment parsing matrix early.

- [x] **Step 4: Run GREEN and the complete uploads package**

    Push-Location services/core
    go test ./internal/uploads ./cmd/core -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

    Push-Location services/core
    go test -tags=integration ./internal/uploads ./cmd/core -run "^$" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

Expected: PASS.

- [x] **Step 5: Commit**

    git add services/core/internal/uploads/storage_s3_config.go services/core/internal/uploads/storage_s3_config_test.go services/core/internal/uploads/storage_s3.go services/core/internal/uploads/storage_s3_test.go services/core/internal/uploads/storage_s3_integration_test.go services/core/internal/transporttls services/core/cmd/core/upload_runtime.go services/core/cmd/core/upload_runtime_test.go services/core/cmd/core/upload_public_postgres_integration_test.go
    git commit -m "refactor: generalize V2-029 S3 configuration"

### Task 3: Generalize KMS And Provider Authority Checks

- [x] **Step 1: Add failing tests proving the S3 wire value stays aws:kms while key authority is provider-neutral**

Require exact canonical configured/observed equality. Cover presigned POST conditions, HeadObject, PutObject, finalized open, and processed-variant write. An absent, whitespace-mutated, or different observed key fails closed.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestS3.*KMS|TestS3.*Authority|TestS3.*Post" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Replace AWS-identifier special cases with one canonical key-authority helper reused across every storage operation**
- [x] **Step 4: Run GREEN plus storage-reference tests**

    Push-Location services/core
    go test ./internal/uploads -run "TestS3|TestStorageReference" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 5: Commit**

    git add services/core/internal/uploads/storage_s3.go services/core/internal/uploads/storage_s3_test.go services/core/internal/uploads/storage_s3_integration_test.go
    git commit -m "fix: enforce provider-neutral SSE-KMS authority"

### Task 4: Wire Production Runtime Without Provider Leakage

- [x] **Step 1: Add failing runtime tests**

Require a staging/production endpoint plus addressing style, preserve the existing ZAPNA_CORE_UPLOAD_S3_* names, accept an optional `ZAPNA_CORE_UPLOAD_S3_TLS_CA_FILE`, and accept SDK credentials only from a mounted credential file or standard credential provider chain. Reject partly specified endpoint/CA configuration and TLS bypass.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./cmd/core -run "Test.*Upload.*Config|Test.*Upload.*Runtime" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Add ZAPNA_CORE_UPLOAD_S3_ADDRESSING_STYLE parsing and pass the validated value into the existing runtime**

Do not add SeaweedFS branches. Preserve the storage-reference keyring, scanner, worker, handlers, and readiness construction.

- [x] **Step 4: Run GREEN and full core tests**

    Push-Location services/core
    go test ./cmd/core ./internal/uploads -count=1
    if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
    go test ./... -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 5: Commit**

    git add services/core/cmd/core/main.go services/core/cmd/core/main_test.go services/core/cmd/core/upload_runtime.go services/core/cmd/core/upload_runtime_test.go
    git commit -m "feat: configure self-hosted S3 endpoints"

### Task 5: Publish The V2-033 Safe Byte Handle

- [x] **Step 1: Write failing service tests**

Define the result without provider authority:

    type ReadyStockSheetSource struct {
        Readiness StockSheetReadiness
        Body      io.ReadCloser
    }

    type ReadyStockSheetSourceService struct {
        store   ReadyStockSheetSourceStore
        storage UploadStorage
        now     func() time.Time
    }

    func (service *ReadyStockSheetSourceService) Open(
        ctx context.Context,
        request UploadRequestContext,
        uploadID string,
    ) (ReadyStockSheetSource, error)

Tests cover clean ready success and denial for wrong scope/kind, pending,
infected, quarantined, failed, cancelled, deleted, malformed
sealed reference, provider error, size/checksum mismatch, early-close before
EOF, and audit failure. The stream caps reads at final_size_bytes plus one,
recomputes SHA-256, and reports a stable failure unless exact size/hash are
observed at EOF and Close succeeds.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestReadyStockSheetSource" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Extract the shared clean-stock-sheet readiness decision used by ReadyForParse and the byte-handle service**

Do not copy state, scan, scope, audit, or problem mapping. Preserve the accepted
readiness behavior that emergency pause does not hide already-ready recovery
metadata; disaster-recovery maintenance is a separate predicate added by Plan
13. Add a dedicated
forced-RLS internal source query/store method which returns an unexported
candidate containing the sealed storage reference plus only the fields required
by the shared clean-stock-sheet eligibility evaluator. Do not weaken or add
storage authority to `v2029_upload_safe_metadata`, `UploadReadinessStore`, or
any API DTO. The byte service calls UploadStorage.OpenFinalized with the exact
row context and adds no HTTP route.

The verified stream is a deliberate caller contract: consumers must drain it to
the terminal verification result and check `Close`; early close returns a stable
error. V2-033 parse-start validates readiness without opening the stream. Only
its worker opens, fully consumes, and checks the handle.

- [x] **Step 4: Add a real Postgres/S3 integration test and prove V2-033 can own a narrow UploadReader adapter without importing AWS SDK types**
- [x] **Step 5: Run GREEN plus readiness/provider integration tests**
- [x] **Step 6: Commit**

Step 5's initial local attempt skipped without the live endpoint and database.
Plan 11 later executed the exact named test without skip against the pinned
SeaweedFS/OpenBao/PostgreSQL release-candidate stack; its bounded structured
proof and artifact-root revalidation are recorded in
`plan-10-verification.md` and `plan-11-verification.md`.

    git add services/core/internal/uploads/stock_sheet_source.go services/core/internal/uploads/stock_sheet_source_test.go services/core/internal/uploads/stock_sheet_source_postgres_integration_test.go services/core/internal/uploads/readiness.go services/core/internal/uploads/postgres_store.go services/core/internal/db
    git commit -m "feat: expose safe stock-sheet byte handle"

### Task 6: Amend Source Authority And Verify The Slice

- [x] Amend the V2-029 spec and Plans 00/04 so Amazon S3, AWS IAM/KMS, CloudFront OAC, and the production custom-endpoint prohibition are no longer normative. Keep S3 wire-protocol and SSE-KMS semantics explicit.
- [x] State that SeaweedFS is the first tested deployment, not an application dependency, and record the V2-033 zero-drift plus safe-byte-handle invariant.
- [x] Run git diff --check, the focused tests above, go test ./... -count=1, and Plan 00's API/readiness gates. The live PostgreSQL/S3 test skip remains separately blocked above.
- [x] Record exact commands, exits, summaries, reviewed SHA, artifacts, and residual blockers in docs/release/production-readiness/v2-029/plan-10-verification.md.
- [x] Obtain an independent Luna xhigh review of endpoint validation, credential/KMS fail-closed behavior, consumer compatibility, and tests. Use Terra for architecture/source-authority approval.
- [x] No confirmed P0-P2 findings required a failing-test repair/rerun loop; Terra returned `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE` and Luna returned `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE` on `677d3c5`.
- [x] Update Plan 00's ledger and check only verified Plan 10 boxes. The scoped status/evidence commit and push are the orchestration owner's immediate mechanical handoff; PR #3 remains draft.

## Acceptance Criteria

- [x] Production requires a private TLS S3-compatible endpoint and explicit addressing style.
- [x] The adapter uses no provider-name branches and retains the existing UploadStorage calling model.
- [x] Presigned POST, version-pinned operations, checksum checks, and SSE-KMS fail closed exactly as before.
- [x] The V2-033 readiness route and DTO are byte/schema compatible and contain no storage-provider information.
- [x] V2-033's existing Plan 09 dependency is satisfied by a bounded exact-version byte handle backed only by V2-029; V2-033 needs no S3 client or provider condition.
- [x] V2-025/V2-024 readiness DTOs also remain provider-neutral.
- [x] No AWS account, IAM, KMS ARN, CloudFront, MinIO, SeaweedFS, or OpenBao assumption leaks into upload domain handlers or consumer contracts.
