# V2-029 Signed Upload Create Finalize APIs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Expose the scoped signed-upload creation, finalization, safe metadata, and cancellation APIs required by V2-029.

**Architecture:** Public handlers use existing route records, authorization, audit, request envelopes, and a narrow V2-004 resource-refresh idempotency strategy. Upload identity, required audit, and idempotency completion commit atomically; short-lived transfer credentials are minted only after commit and are re-minted for the same upload on exact replay. A private provider-neutral S3 adapter serves only V2-029 and never becomes a general file client.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, V2-004 idempotency and audit, V2-026 route capabilities, V2-050 route records/OpenAPI.

---

## Source Inputs

- Primary spec sections: API Contract, Roles And Capabilities, Upload Guards, Verification Evidence.
- Prerequisites: Plans 02 and 03.
- Existing route enforcement: `services/core/internal/httpserver/route_authorization.go`, `services/core/internal/idempotency`, `services/core/internal/api/route_record.go`, `services/core/internal/httpserver/server.go`.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-idempotency-pattern`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.

## Owned Files And Directories

- Create: `services/core/internal/uploads/storage.go`
- Create: `services/core/internal/uploads/storage_test.go`
- Create: `services/core/internal/uploads/storage_ref.go`
- Create: `services/core/internal/uploads/storage_ref_test.go`
- Create: `services/core/internal/uploads/storage_s3.go`
- Create: `services/core/internal/uploads/storage_s3_test.go`
- Create: `services/core/internal/uploads/content_detection.go`
- Create: `services/core/internal/uploads/content_detection_test.go`
- Create: `services/core/internal/uploads/support_access.go`
- Create: `services/core/internal/uploads/support_access_test.go`
- Create: `services/core/internal/uploads/handlers.go`
- Create: `services/core/internal/uploads/handlers_test.go`
- Create: `services/core/internal/uploads/postgres_store.go`
- Create: `services/core/internal/uploads/postgres_store_test.go`
- Modify: `services/core/internal/idempotency/store.go`
- Modify: `services/core/internal/idempotency/postgres_store.go`
- Modify: `services/core/internal/idempotency/middleware.go`
- Modify: `services/core/internal/idempotency/idempotency_test.go`
- Modify: `services/core/internal/idempotency/postgres_store_integration_test.go`
- Modify: `services/core/internal/api/route_record.go`
- Modify: `services/core/internal/api/openapi.go`
- Modify: `services/core/internal/httpserver/server.go`
- Modify: `services/core/internal/httpserver/server_test.go`
- Modify: `services/core/internal/httpserver/route_authorization.go`
- Modify: `services/core/cmd/core/main.go`
- Modify: `services/core/cmd/core/main_test.go`
- Create: `services/core/cmd/core/upload_runtime.go`
- Create: `services/core/cmd/core/upload_runtime_test.go`
- Modify: `services/core/go.mod`
- Modify: `services/core/go.sum`
- Create: `services/core/migrations/202607100031_v2_029_public_route_registry.sql`
- Create: `infra/v2-029-upload-evidence/core.Dockerfile`
- Create: `infra/v2-029-upload-evidence/compose.yaml` with the original local MinIO/core-test provider-contract harness; Plan 05 extends the same file with clamd. This remains historical Plan 04 test evidence, not production provider authority; Plan 11 replaces the active release-candidate topology.
- Create after completion: `docs/release/production-readiness/v2-029/plan-04-verification.md`

## Draft PR Continuity

- [x] Before implementation, confirm the open V2-029 draft PR created by Plan 01 targets `main` and this worktree is on its head branch.
- [x] After scoped verification, commit only these owned files and push the existing draft PR branch. Do not open another PR.

## Tasks

- [x] Add failing handler tests for `POST /v1/uploads/stock-sheets` and `POST /v1/uploads/product-images`: missing capability, wrong store/outlet, disabled guard, invalid kind/type/size/checksum, missing idempotency key, exact resource-refresh replay, concurrent duplicate, signer failure, and idempotency-key reuse all fail or replay with the expected stable outcome.
- [x] Add failing handler tests for `POST /v1/uploads/{upload_id}/finalize`, `GET /v1/uploads/{upload_id}`, and `POST /v1/uploads/{upload_id}/cancel`, including operator cancellation denial, owner-not-uploader denial, owner-uploader pending success, ready/cancelled/quarantined/deleted state behavior, wrong scope, tenant-member metadata access, exact support-case-object metadata access, broad/empty/wrong/expired support-case hidden denial, and audit-write failure.
- [x] Define a private `UploadStorage` contract for pending-reference creation, transfer-target signing, HEAD inspection, finalized-reference sealing, version-pinned bounded open, processed-variant write, and version-pinned delete/abandon. Use the Plan 00 versioned AES-256-GCM keyring envelope with a random nonce and a length-delimited canonical AAD encoding that includes the constant domain `zapna.upload.storage-ref`, algorithm `AES-256-GCM`, envelope version, non-secret key ID, tenant, store, outlet, upload ID, kind, and phase. Reject noncanonical encodings and any domain/algorithm/version/key-ID/context/phase substitution. Pending plaintext has no S3 version ID; finalized re-sealing under `phase=finalized` requires the authoritative version ID. Decrypt accepts retained decrypt-only keys but new writes use only the configured primary. Both forms are opaque outside `internal/uploads`; the only signed material leaves in the immediate authorized creation response and is never persisted or logged.
- [x] Extend V2-004 idempotency additively: expose `resource_type/resource_id`, factor a transaction-aware begin/preparation path, and add `CompleteResourceTx` that cannot accept arbitrary response bytes. Add route metadata `stored_response|resource_refresh`; ordinary routes remain byte-response replay, while only the two create routes use handler-managed resource refresh. When an ordinary upload mutation completes its response in the same transaction as the terminal domain transition, encode one canonical status/body artifact, persist its exact bytes in additive byte-preserving storage while dual-writing legacy JSONB for rollback compatibility, carry that committed artifact through the request boundary, serve those exact bytes, and require the outer middleware to verify and preserve the completion rather than overwrite it. Replay prefers exact bytes and falls back to legacy JSONB only for historical rows; ordinary outer completion is compare-and-set from `in_progress`.
- [x] Implement creation as one tenant transaction: begin the canonical V2-004 fingerprint; on first execution create one opaque upload and sealed storage reference, insert `requested`, write required safe audit, bind `resource_type=upload_object/resource_id=<upload_id>`, and commit. On replay load the same scoped resource. Only after commit mint a fresh 10-minute POST target. Return `Idempotency-Replayed: true` on replay and `Cache-Control: no-store` on both.
- [x] Re-mint only while the upload remains transfer-eligible and current create/emergency guards permit it. Finalized, cancelled, failed, quarantined, or deleted resources never receive a new write grant. Signing failure after commit is retryable against the same upload and must never create a second row.
- [x] Implement the S3 adapter with AWS SDK for Go v2 as the wire-protocol client for `PresignPostObject`, server-side `HeadObject`, version-pinned `GetObject`, `PutObject`, and version-pinned delete. Bind exact key, declared MIME, content-length range, SHA-256 checksum, SSE-KMS key, and upload metadata. Production requires an explicit private HTTPS endpoint, verified TLS, and explicit `path` or `virtual_hosted` addressing; credentials use the standard SDK provider chain or deployment-owned mounted credential file. Provider identity, AWS accounts/IAM, KMS ARNs, and CDN products are not application authority. Treat HEAD content type and user metadata as declared/client-controlled, never as detected truth.
- [x] Add a bounded full-container detector before scan enqueue. Read the complete version-pinned object up to the kind limit plus one byte, close the stream, and reject oversize before parsing. CSV must be wholly valid UTF-8 (optional BOM), contain no NUL, and not carry a conflicting image/archive signature. Before opening any XLSX entry, require the ZIP to end exactly at object EOF, contain at most 4096 entries with normalized unique names, declare at most 32 MiB uncompressed per entry and 128 MiB total uncompressed, and stay within a 20:1 aggregate expansion ratio; reject overflow and inconsistent central/local metadata. Open only `[Content_Types].xml` and `_rels/.rels`, each through a 1 MiB `LimitReader` plus one byte and a strict streaming XML decoder capped at 16,384 tokens, depth 16, 32 attributes per element, and 8 KiB per text/attribute value; reject directives/DOCTYPE, custom entities, and unexpected trailing XML. Require one authoritative workbook content-type declaration plus one root office-document relationship targeting normalized `xl/workbook.xml`; do not decompress the workbook or any other entry before scan. Reject duplicate/injected workbook parts, alternate Office archives, forged size/ratio metadata, and byte/token/depth/attribute/value overflow. JPEG requires a bounded marker/segment walk through one terminal EOI at exact EOF; PNG requires valid chunk bounds and CRCs through one IEND at exact EOF; WebP requires RIFF length equal to the object length plus valid VP8/VP8L/VP8X chunk bounds/padding at exact EOF. Reject truncation, conflicting lengths/signatures, extension/HEAD spoofing, declared/detected disagreement, fake ZIPs, prefix/suffix polyglots, ambiguous bytes, and trailing data with stable validation problems. This structural pass allocates no image pixels and executes no formulas or stock rows; Plan 05 performs the actual-decompression archive pass and deep safety checks only after scan clean.
- [x] Require `upload.finalize.request` on the public route, accept no client-supplied detected metadata/state, and invoke only the server finalizer provisioned with `upload.finalize`. Implement retry-safe scoped stages with initiator/executor audit: decrypt the pending reference with exact row AAD, inspect it, obtain and pin the authoritative S3 version, verify size/checksum/byte-detected MIME/encryption/key authority and derive the bounded pre-scan verdict, atomically re-seal it under finalized-phase AAD while persisting `requested -> uploaded`, then persist `uploaded -> finalize_pending` together with the verified facts and verdict. Persist `finalize_pending -> scan_queued` only when that persisted verdict is accepted. Detection failure transitions to `failed_validation` and never enqueues; a crash, audit failure, idempotency-completion failure, or retry after `finalize_pending` must recover from the persisted rejection verdict rather than infer success or repeat provider work. The durable DB state is the enqueue; never jump directly from `requested` to `scan_queued` or enqueue only in memory.
- [x] Implement a production `ExactUploadSupportGrant` resolver for metadata only. A server-classified support/security actor supplies the existing canonical `X-Zapna-Support-Case-ID` UUID header as an untrusted lookup key; query/body case IDs and ordinary tenant actors cannot select the support path. Under `v2_029_upload_support_case_resolve`, call Plan 02's single authoritative resolver query with only the authenticated actor, header case ID, and path upload ID. Its invoker-rights support-authority view fixes capability to `upload.metadata_read`, evaluates expiry against the database statement clock, atomically verifies the approved/executed unexpired V2-026 case, active unexpired durable exact binding, active case capability, and uniquely referenced approval remains `executed` with matching registered action/requester/case/tenant/target hash, and derives tenant/store/outlet exclusively from the binding without joining or exposing the sealed upload row. Return only a request-local grant plus that authoritative safe scope, write a bounded authorization audit without an existence hint, then perform the metadata query under `db.WithTenant`. Never accept client scope or inject tenant membership/case grants into normal JWT/capability snapshots. Integration tests must exercise the production header transport and real Postgres resolver for valid exact access plus malformed/spoofed header, ordinary-tenant header injection, missing/inactive capability, missing/non-executed/mismatched bind approval, empty/tenant-only/wrong-object case, unapproved/denied/rolled-back/revoked/expired case, expired/revoked binding, actor mismatch, attempted client-scope injection, and pooled-context isolation; every denial is the same hidden response.
- [x] Implement safe metadata read and cancellation through the same scoped store. Metadata uses Plan 03's composite predicate: ordinary tenant actors must pass their authoritative membership plus exact tenant/store/outlet load; support/security actors must pass the production resolver above. The route-security resolver uses one narrow audit-free authorization projection containing only object-predicate facts; it must not call the audited metadata-read operation. After authorization succeeds, the public metadata handler performs one scoped safe read plus exactly one required `upload.metadata.read` allow audit in the same transaction. Finalize/cancel authorization probes never emit metadata-read allow audits. Missing/malformed/spoofed/wrong/revoked/expired/unapproved cases and dependency errors return the existing hidden-object response without an existence hint. Cancellation requires `upload.cancel` (provisioned only to Owner assignments), same-scope `uploaded_by_actor_id` ownership, and an allowed pending state; it never accepts the support-case header, uses the composite support predicate, trusts a display role, or deletes audit/idempotency evidence.
- [x] Register all five public routes through existing `/v1/uploads` records with required bearer auth, exact V2-026 capability, tenant source, the exact per-route object predicate (including composite metadata access and strict owner/uploader cancellation), idempotency strategy/scope where mutating, rate policy, audit event, and exact registered problem codes. Seed the same five V2-050 route-version rows idempotently.
- [x] Prove normal JSON bodies never carry large binary content and handlers never emit raw object keys, signed URLs after the creation response, scanner payloads, or filename-derived storage authority.
- [x] Add sentinel persistence tests containing URL, policy, signature, credential, token, bucket, key, and arbitrary form secrets. Inspect `idempotency_record`, safe `upload_object` projections, audit rows, logs, traces, and events and prove none contain signed material. Add AEAD tests for nonce/ciphertext tampering; domain/algorithm/envelope-version/key-ID substitution; noncanonical or ambiguous AAD encoding; cross-tenant/store/outlet/upload/kind/phase swaps; unknown key ID; duplicate key-material aliases; new-primary encryption; retained-old-key decryption; and rejection after an old key is deliberately absent. Prove replay returns the same upload ID with a newly signed target and no repeated creation side effect; emit only the bounded replay audit required by the foundation.
- [x] Add a tenant-scoped operational inventory verifier that reads only tenant-scoped sealed candidates internally, authenticates every envelope with its exact persisted tenant/store/outlet/upload/kind/phase context, and then returns bounded aggregate live-envelope counts by the authenticated non-secret key ID. An unknown/tampered/context-mismatched envelope makes inventory fail closed rather than counting its unauthenticated outer `kid`; no ciphertext, object reference, upload ID, or per-object result leaves the verifier. Prove an old decrypt-only key cannot be retired while its authenticated count is nonzero. No online rewrap endpoint or global ordinary-tenant read is added.
- [x] Add crash/concurrency tests before insert, after upload insert, audit failure, idempotency completion failure, after commit-before-sign, and signer failure. Transactional failures roll back and never sign; post-commit failures replay the same resource. A real-Postgres duplicate storm creates one upload/resource link.
- [x] Add the three promoted adversarial transaction regressions with real Postgres and the public request boundary: persisted rejected `finalize_pending` rows recover only to `failed_validation` without repeated provider work or scan enqueue; authorization projections are minimal, RLS-scoped, and audit-free while authorized metadata emits exactly one business-read audit; and transactional stored responses preserve exact first-response/replay bytes across commit-before-flush, recorder mismatch, rollback, failed-validation, and historical JSONB fallback paths.
- [x] Wire production configuration through `cmd/core`: private HTTPS endpoint, explicit addressing style, optional verified private-CA file, S3 region/bucket/KMS/raw and variant prefixes, a secret-sourced storage-reference keyring with one named 32-byte primary plus zero or more named 32-byte decrypt-only keys, 10-minute TTL, and optional public base URL. Reject partial endpoint/addressing/CA configuration, TLS bypass, duplicate/empty key IDs, duplicate key material under different IDs, invalid key lengths, absent primary material, or logging of key material. Rotation makes a new primary encrypt immediately; an old key cannot be removed while any authenticated live-envelope count references it. V2-029 exposes only the safe aggregate verifier and retains old decrypt-only keys until natural object deletion/retention reduces the count to zero. It does not claim early key retirement or add an online rewrap mutation; if an operator requires early retirement, production readiness blocks pending an accepted future rewrap spec. Provider runtime failure fails upload actions closed without disabling unrelated catalog/checkout/order traffic.
- [x] Create the synthetic local MinIO provider-contract harness in `infra/v2-029-upload-evidence`; pin images, keep it network-isolated, and test the real S3 adapter contract including POST conditions, version pinning, HEAD/GET/PUT/delete, checksum failure, full-container byte detection, and AEAD context/rotation behavior with secret-free diagnostics. The adversarial corpus must cover byte prefixes/suffixes, conflicting RIFF/ZIP/chunk lengths, truncated terminal markers, PNG CRC failure, more than 4096 ZIP entries, declared per-entry/total/ratio overflow, forged/inconsistent ZIP sizes, a compressed OOXML entry that crosses the 1 MiB actual-read limit, XML token/depth/attribute/value overflow, directives/entities/trailing XML, duplicate normalized ZIP entries, injected/alternate workbook parts, wrong root relationship/content type, conflicting binary signatures, and trailing data. This is historical provider-contract evidence only, not a production provider dependency or release-candidate proof; Plan 11 owns the first pinned SeaweedFS/OpenBao release-candidate stack.

## Slice Completion Record

- [x] Record every fresh command, exit code, summary, and artifact in `docs/release/production-readiness/v2-029/plan-04-verification.md`.
- [x] Obtain independent GPT-5.6 Luna `xhigh` reviews for idempotency/transactionality and S3/privacy surfaces. Fix every valid blocking or material finding and rerun verification/review.
- [x] Only then check verified task/acceptance boxes, update Plan 00's ledger with exact commits, commit the status/evidence delta, and push the existing draft PR branch.

## Verification Commands

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Push-Location services/core; go test ./internal/uploads ./internal/idempotency ./internal/httpserver -run "TestUploadCreate|TestUploadFinalize|TestUploadMetadata|TestUploadSupportAccess|TestUploadCancel|TestUploadContentDetection|TestStorageReference|TestIdempotency" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Push-Location services/core; go test ./internal/uploads ./internal/idempotency ./internal/httpserver ./internal/api ./cmd/core -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
if (-not $env:ZAPNA_TEST_DATABASE_URL) { throw 'ZAPNA_TEST_DATABASE_URL is required for V2-029 resource-refresh concurrency evidence' }
Push-Location services/core; go test -tags=integration ./internal/uploads ./internal/idempotency -run "TestUploadCreateResourceRefresh|TestV2029UploadCreateConcurrent|TestUploadSupportAccess|TestStorageReferenceKeyInventory" -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml config --quiet }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml build }
Invoke-CheckedNative { docker compose -f infra/v2-029-upload-evidence/compose.yaml run --rm core-test go test -tags=integration ./internal/uploads -run "TestS3StorageIntegration" -count=1 }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-029 }
```

## Acceptance Criteria

- [x] Creation, finalize, read, and cancel behavior is authorized, scoped, audited, and idempotent.
- [x] Only short-lived creation instructions expose a signed transfer URL; no durable safe payload contains it.
- [x] Exact replay identifies the same upload but re-mints ephemeral credentials; generic stored-response idempotency remains unchanged for all other routes.
- [x] Finalization cannot mark an object ready or usable before scanning and processing.
- [x] The implementation extends the V2-004/V2-026/V2-050 route stack without a parallel router or API client.
- [x] Finalize derives MIME from bounded version-pinned bytes and cannot enqueue spoofed, ambiguous, polyglot, truncated, or oversized content.
- [x] Sealed storage references are context-bound and support safe primary/decrypt-only key rotation without cross-row or cross-phase reuse.
- [x] Safe metadata is available to same-scope tenant members or one exact approved support-case object, never a broad cross-tenant case.
