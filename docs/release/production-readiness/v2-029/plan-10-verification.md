# V2-029 Plan 10 Verification

**Slice:** `V2-029-10-provider-neutral-s3-contract`

**Status:** Independent review clean; required live PostgreSQL/S3 integration
evidence blocked until Plan 11 provisions the release-candidate environment.

**Verified at (UTC):** `2026-07-13T13:46:41Z`

**Review reconciled at (UTC):** `2026-07-13T14:02:09Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Approved amendment base:** `35149df`

**Reviewed Task 6 head:** `677d3c5a21b8e1ef71956e4846580fc24588bdaa`

**Task 6 authority/evidence commit:** `677d3c5a21b8e1ef71956e4846580fc24588bdaa`

## Foundation And Source-Authority Evidence

- V2-029 remains the owning product slice. V2-004 still owns tenant/RLS,
  runtime, idempotency, audit, and worker foundations; V2-026 still owns
  capability authority; V2-050 still owns route/OpenAPI/generated-client
  lifecycle. Plan 10 adds no parallel client, adapter, route, schema, or auth
  stack.
- Production storage is now selected by a private S3 capability contract:
  explicit private HTTPS endpoint, verified TLS, explicit `path` or
  `virtual_hosted` addressing, versioning, checksums, version-pinned operations,
  and exact SSE-KMS authority. AWS SDK for Go v2 is only the S3 wire client;
  `aws:kms` remains the wire value.
- AWS accounts, IAM, KMS ARNs, CloudFront, provider-name branches, and the prior
  production custom-endpoint prohibition are not normative application
  authority. SeaweedFS 4.29/OpenBao is the first pinned release-candidate
  deployment owned by Plan 11, not an application dependency.
- The V2-033 readiness route, capability, problem behavior, no-store policy,
  and `StockSheetReadiness` DTO are unchanged. The new in-process byte source
  returns that readiness value plus a bounded `io.ReadCloser`, reuses the shared
  forced-RLS eligibility decision and `UploadStorage`, and exposes no endpoint,
  credentials, bucket, key, version, KMS, or provider authority.
- V2-048, live POS/ERP/Tally, local agents, Frappe-family runtime, generic file
  products, public raw storage, and catalog/publish authority remain forbidden
  or deferred.

## Implementation And Review Boundaries

| Task | Commit or reviewed range | Independent result |
| --- | --- | --- |
| Provider-transparency characterization | `11588eab1c7ef12b6bb1ed41bc5ab793b5410007` | Terra and Luna reported clean/no confirmed P0-P2. The retained handoff preserved no stricter label. |
| Provider-neutral endpoint/addressing policy | `11588ea..4845379` (including `cda1668`, `168e0cb`, `26a60f1`, `de8a825`, `2726ebc`, `0bdbdcd`, `4845379`) | Terra: `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna: `QUALITY_APPROVED`, no P0-P2. |
| Provider-neutral SSE-KMS authority | `4845379..179bc3d` | Terra: `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna: `QUALITY_APPROVED`, no P0-P2. |
| Production runtime wiring | `179bc3d..0c56b5e` | Terra: `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna: `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`. Production verdict remained `BLOCK_NOT_PRODUCTION_READY` only for future Plans 11-13. |
| V2-033 safe byte handle | `0c56b5e..4fc57c5` | Terra: `SPEC_COMPLIANT`, no P0-P2; Luna: `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`, no P0-P2. Production verdict remained `BLOCK_NOT_PRODUCTION_READY` because live PostgreSQL/S3 and Plans 11-13 evidence remain. |
| Task 6 normative authority/evidence | `4fc57c5..677d3c5` | Terra: `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna xhigh: `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`; neither reviewer reported a confirmed P0-P2 finding. |

## Independent Task 6 Review Results

| Reviewer | Reviewed commit | Exact result |
| --- | --- | --- |
| Terra architecture/source authority | `677d3c5a21b8e1ef71956e4846580fc24588bdaa` | `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; no confirmed P0-P2 finding. |
| Luna xhigh endpoint/credential/KMS/compatibility review | `677d3c5a21b8e1ef71956e4846580fc24588bdaa` | `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`; no confirmed P0-P2 finding. |

The independent implementation reviews are clean. Their positive labels do not
override Plan 10 Task 5 Step 5 or Plan 00's verifier invariant: the required
live PostgreSQL/S3 command skipped, so the orchestrator verdict remains blocked
until the exact command executes without a skip and exits zero.

## Fresh Deterministic Verification

All commands below ran on 2026-07-13 against implementation head `4fc57c5`
plus the Task 6 documentation delta. Console output is retained in the Task 6
implementation session unless a repository artifact is named.

| Exact command | Working directory | Exit | Summary or artifact |
| --- | --- | ---: | --- |
| `git diff --check` | repository root | 0 | No whitespace errors; only Windows line-ending notices. |
| `go test ./internal/api ./internal/sourcetruth ./internal/uploads -run 'Test.*Upload.*Readiness\|Test.*ReadyForParse' -count=1` | `services/core` | 0 | All three readiness/contract packages passed. |
| `go test ./internal/uploads -run 'TestS3\|TestStorageReference' -count=1` | `services/core` | 0 | Endpoint/addressing, provider contract, KMS authority, and storage-reference tests passed. |
| `go test ./internal/uploads -run 'TestReadyStockSheetSource' -count=1` | `services/core` | 0 | Safe source scope/state/audit, bounded size/SHA-256, provider failure, EOF, early-close, and close-error cases passed. |
| `go test ./cmd/core -run 'Test.*Upload.*Config\|Test.*Upload.*Runtime' -count=1` | `services/core` | 0 | Upload runtime configuration tests passed. |
| `go test ./cmd/core ./internal/uploads -count=1` | `services/core` | 0 | Both affected packages passed. |
| `go test -tags=integration ./internal/uploads ./cmd/core ./internal/db -run '^$' -count=1` | `services/core` | 0 | Integration-tag uploads, runtime, and generated DB packages compiled; no tests selected. |
| `corepack pnpm db:v2-029:sqlc:verify` | repository root | 0 | sqlc 1.30.0 generation verified for 4 files under `services/core/internal/db/v2029sqlc`. |
| `go test ./internal/uploads ./internal/db ./internal/idempotency ./internal/jobs ./internal/httpserver -count=1` | `services/core` | 0 | All five Plan 00 affected Core packages passed. |
| `go test ./... -count=1` | `services/core` | 0 | Full Core suite passed; all packages either passed or reported no test files. |
| `corepack pnpm api:generate --report json --spec V2-029` | repository root | 0 | 1 passed, 0 failed, 0 warnings; generated service/storefront/client/manifest artifacts remained clean. |
| `corepack pnpm api:lint --report json --spec V2-029` | repository root | 0 | 1,121 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:check-drift --report json --spec V2-029` | repository root | 0 | 9 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:compat --report json --spec V2-029` | repository root | 0 | 2 passed, 0 failed, 0 warnings; compatibility classified additive. |
| `corepack pnpm api:lint --report json --spec V2-024` | repository root | 0 | 1,124 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:check-drift --report json --spec V2-024` | repository root | 0 | 9 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:compat --report json --spec V2-024` | repository root | 0 | 2 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:lint --report json --spec V2-050` | repository root | 0 | 1,118 passed, 0 failed, 0 warnings; existing promotion artifact: `docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json`. |
| `corepack pnpm api:check-drift --report json --spec V2-050` | repository root | 0 | 9 passed, 0 failed, 0 warnings. |
| `corepack pnpm api:compat --report json --spec V2-050` | repository root | 0 | 2 passed, 0 failed, 0 warnings; compatibility classified additive. |
| `corepack pnpm storefront-api:usage --report json --spec V2-050` | repository root | 0 | 1 passed, 0 failed, 0 warnings; consumers use the generated storefront boundary. |
| `node --experimental-strip-types --test scripts/repo/api-gate.test.mjs` | repository root | 0 | 78 passed, 0 failed, 0 skipped. |

`api:generate` was followed by `git status --short`; no generated contract or
client file changed. The only tracked changes at that checkpoint were the two
Task 6 authority documents.

## Live Integration Evidence And Exact Blockers

| Exact command | Exit | Result |
| --- | ---: | --- |
| `$names=@('ZAPNA_TEST_DATABASE_URL','ZAPNA_TEST_S3_ENDPOINT','ZAPNA_TEST_S3_BUCKET','ZAPNA_TEST_S3_KMS_KEY_ID','AWS_ACCESS_KEY_ID','AWS_SECRET_ACCESS_KEY'); foreach($name in $names){ $value=[Environment]::GetEnvironmentVariable($name); '{0}={1}' -f $name,(-not [string]::IsNullOrWhiteSpace($value)) }` | 0 | Every required live-test variable was `False`; no secret value was printed. |
| `go test -tags=integration ./internal/uploads -run '^TestReadyStockSheetSourcePostgresS3Integration$' -v -count=1` | 0 | Test binary passed, but the named test was **SKIPPED** with `ZAPNA_TEST_S3_ENDPOINT is required`. This is not live PostgreSQL/S3 evidence. |

The real PostgreSQL/S3 safe-source integration test exists and compiles, but it
did not execute because `ZAPNA_TEST_DATABASE_URL` and the required S3 test
endpoint/bucket/KMS/credentials were not provisioned. Therefore this record does
not claim a live provider, live KMS, SeaweedFS/OpenBao release candidate, or
production-shaped result.

## Findings, Residual Blockers, And Verdict

- No confirmed P0-P2 code, security, privacy, contract, or source-authority
  finding remains on reviewed Task 6 commit `677d3c5`.
- `external_evidence`: the required live PostgreSQL/S3 safe-source integration
  test skipped because the live test environment was absent. This is not a code
  defect. Plan 11 owns the pinned SeaweedFS/OpenBao release-candidate topology
  and the provider/KMS environment that can unblock it. The exact unblock
  condition is for
  `go test -tags=integration ./internal/uploads -run '^TestReadyStockSheetSourcePostgresS3Integration$' -v -count=1`
  to execute the named test without `SKIP` and exit zero against that provisioned
  environment.
- `future_full_spec_gate`: Plan 12 owns the authenticated variant cache, Plan 13
  owns independent backup and restore, and Plans 08 and 09 remain incomplete.
  Production readiness cannot be claimed.
- No push, release-candidate run, candidate freeze, production-readiness packet,
  or production approval was performed by Task 6.

```text
slice_scope_verdict: BLOCK_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```
