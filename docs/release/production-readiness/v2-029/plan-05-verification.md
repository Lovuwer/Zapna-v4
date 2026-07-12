# V2-029 Plan 05 Verification

**Slice:** `V2-029-05-scan-image-processing-workers`

**Verified at (UTC):** `2026-07-12T14:30:42.4192856Z`

**Delivery branch:** `codex/v2-029-upload`

**Draft PR:** [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3)

**Implementation commit:** `6725d68a76f84e7f8eebf1ce73bdc54ed935d07b`

## Foundation And Scope Evidence

- V2-004 remains the tenant transaction, durable idempotency, audit, platform discovery, and `RunWorkerUnit` owner. Claim commits before provider processing; processing reloads the exact authoritative scope and current fence.
- V2-026 remains the capability owner and V2-050 remains the route/client lifecycle owner. Plan 05 adds no route stack, role model, or client.
- V2-001 remains the release-evidence owner. No V2-048 rollout surface, POS/ERP/Tally/local agent, Frappe runtime, generic file manager, raw public bucket, parsing, approval, publish, or checkout authority was introduced.
- The slice owns only scan, safety inspection, image normalization, deterministic processed-variant storage, and recoverable upload worker behavior.

## Maintainability And Failure-Invariant Evidence

- One `UploadScanner` boundary owns bounded ClamAV results; one clamd adapter owns protocol framing, signature freshness caching, deadlines, and safe result mapping.
- One stock-sheet safety module owns actual ZIP limits and all-part formula/VBA/relationship/hidden-sheet rejection before Excelize can inspect the workbook.
- One image module owns decode bounds, EXIF orientation, resizing, metadata-free re-encoding, and the exact three-variant contract.
- One scheduler composes authoritative platform discovery, durable fenced claim, V2-004 worker idempotency/audit, and tenant processing. Provider work can never roll back the already committed claim.
- Timing configuration exactly matches the database contract: two-minute leases, five-second exponential retry base capped at five minutes, policy rechecks within five seconds to five minutes, three-second dial deadline, and sixty-second scan deadline.
- Processed variants use one content-addressed identity per upload/variant. A partial attempt retains at most three objects, audits retention, and a retry/takeover reuses and transactionally audits reconciliation; stale workers never delete replacement-worker objects.
- Public processed-object metadata contains only bounded kind, variant, and content hash. Tenant, store, outlet, and upload identifiers are not attached to public variant responses.

## Fresh Verification

| Exact command | Exit | Summary | Artifact |
| --- | ---: | --- | --- |
| `go test ./internal/uploads ./internal/jobs ./cmd/core -count=1` from `services/core` | 0 | Scanner, sheet, image, storage, worker, scheduler, and runtime suites passed. | Console output captured in the implementation session. |
| `go test ./... -count=1` from `services/core` | 0 | Every Go package passed on the final reviewed tree; uploads 5.163s and all affected packages passed. | Console output captured in the implementation session. |
| `npm run db:v2-029:sqlc:verify` | 0 | V2-029 sqlc generation verified with `sqlc/sqlc:1.30.0`; four owned generated files matched. | Console output captured in the implementation session. |
| `npm run db:migration:check` | 0 | 71 passed, 0 failed, 0 warnings. | JSON gate output captured in the implementation session. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet` | 0 | Pinned Postgres, MinIO, ClamAV, and core-test composition is valid. | `infra/v2-029-upload-evidence/compose.yaml` |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml build core-test` | 0 | Final reviewed provider-contract image built successfully. | Local Docker image `zapna-v2-029-upload-evidence-core-test`. |
| `docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads ./internal/jobs -run 'TestClamd\|TestS3StorageIntegration\|TestUploadProcessProviderIntegration\|TestV2029UploadWorker\|TestUploadProcessConcurrent' -count=1` | 0 | Real ClamAV, real MinIO, real Postgres worker, partial-variant reconciliation, and composed scheduler suites passed; uploads 11.730s and jobs 2.702s. | Console output captured in the implementation session. |
| `git diff --check` | 0 | No whitespace errors; only Windows line-ending notices. | Git output captured in the implementation session. |
| `gh pr view 3 --json number,state,isDraft,headRefName,baseRefName,url,headRefOid` | 0 | PR #3 remained open/draft on `codex/v2-029-upload`, targeting `main`; no replacement PR was created. | [PR #3](https://github.com/Lovuwer/Zapna-v4/pull/3) |

The real ClamAV harness covers clean, EICAR, INSTREAM overflow, outage, nested recursion, file-count, expanded-size, inner-file-size, timeout, malformed scan reply, fresh/stale/malformed VERSION, cache expiry, the hard 24-hour boundary while network cache time remains, and deployment-clock movement. Fault cases proxy through the real daemon before applying bounded response mutation.

## Independent Review Loop

| Surface | Outcome |
| --- | --- |
| Tenant/fencing/idempotency Luna xhigh | Initial findings covered claim/provider transaction coupling, composed scheduler evidence, timing-policy drift, stale cleanup races, and generation orphan accumulation. Shared scheduler/storage invariants and real Postgres regressions closed each finding. Final: `REVIEW_CLEAN`, `APPROVE_SLICE_SCOPE`. |
| Content/provider/privacy Luna xhigh | Initial findings covered freshness TOCTOU, incomplete provider evidence, formula forms, startup validation, public S3 metadata, and orphan reuse. Real-provider fault injection, all-part formula inspection, strict startup policy, safe metadata, and stable audited reuse closed each finding. Final: `REVIEW_CLEAN`, `APPROVE_SLICE_SCOPE`. |
| Terra adjudication | Terra identified the remaining 2s/30s runtime-policy drift. Exact 3s/60s defaults and rejection tests fixed it. Final adjudication: no unresolved slice-owned P0-P2 finding; `APPROVE_SLICE_SCOPE`. |

## Slice Verdict

```text
slice_scope_verdict: APPROVE_SLICE_SCOPE
production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY
```

Plan 05 is complete for its declared scanner, file-safety, image-normalization, and worker scope. Overall V2-029 production readiness remains blocked by Plans 06, 07 Phase B, 08, and 09, including safe consumer routes, final generated contracts, observability/rollback and real AWS staging evidence, and the frozen independent production-readiness review.
