# V2-029 Upload Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the narrow Phase 1 upload boundary for stock sheets and product images, so clean, scoped upload references can safely enter parsing and publish review without becoming catalog or checkout authority.

**Architecture:** V2-029 extends V2-004's tenant/RLS, idempotency, audit, and worker primitives; V2-026's capability checks; and V2-050's route and generated-contract lifecycle. Its existing UploadStorage module remains the single storage seam while the production contract becomes provider-neutral self-hosted S3. The first pinned single-node release candidate uses SeaweedFS/OpenBao, an authenticated Nginx variant cache, and encrypted independent-target backup without adding a generic file product, parallel auth/route stack, or V2-048 dependency.

**Tech Stack:** Go 1.26.4, Huma v2, chi v5, pgx v5, goose v3, sqlc, Postgres 16.8 RLS, AWS SDK for Go v2 as S3 protocol client, SeaweedFS 4.29, OpenBao 2.5.5, Nginx 1.30.0, restic 0.18.1, age 1.3.1, ClamAV 1.4.5, Docker Compose, OpenAPI/Redocly, openapi-typescript, Node.js 22.16.0, pnpm 10.12.1.

---

## Source Inputs

- Primary spec: `docs/specs/V2-029-upload-service.md`
- Approved self-hosted amendment design: `docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md`
- Accepted future-consumer design: `docs/plans/2026-07-11-autonomous-product-image-regeneration-design.md`
- Deferred consumer spec: `docs/specs/V2-066-product-image-sourcing-and-autonomous-regeneration.md`
- Workflow map: `docs/specs/00-phase1-workflow-map.md`
- Foundation usage guide: `docs/agent-guides/v2-foundation-spec-usage.md`
- Reusable execution and review prompts: `docs/agent-guides/v2-029-universal-prompts.md`
- API/runtime foundation: `docs/plans/V2-004/V2-004-00-plan-index.md`
- Authorization foundation: `docs/plans/V2-026/V2-026-00-plan-index.md`
- Route/client foundation: `docs/plans/V2-050/V2-050-00-plan-index.md`
- Authority guardrails: `docs/plans/V2-032/V2-032-00-plan-index.md`
- Consumer contracts: `docs/specs/V2-033-erpconnector-interface-tally-read-only-adapter-byo-erp-sub-project-b.md`, `docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md`, and `docs/specs/V2-024-universal-catalog-data-model.md`
- Historical reference only: `docs/plans/phase1-stock-import-catalog/V2-029-upload-worktree-plan.md`. Do not reuse its V2-048 flag dependency.
- Reference-only provider research: root `specs/V2-029-upload-service.md`, `specs/_env_secrets_matrix.md`, and the dated upload OSS reports. These may inform adapter selection, but they cannot add upload kinds, routes, lifecycle states, capabilities, or downstream authority to the normative spec.

Authority order is strict: `docs/specs/V2-029-upload-service.md` is normative; V2-004, V2-026, and V2-050 own their foundations; the accepted V2-066 design/spec own the deferred image-orchestration delivery boundary; all historical and provider-research documents are non-normative.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Phase 1 Stock Sheet And Product Image Upload.
- Foundation dependencies read: V2-004, V2-026, V2-050, V2-032, workflow map, and the V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004; extend `services/core/internal/db`, `internal/idempotency`, `internal/jobs`, and `internal/httpserver`.
- Foundation owner for auth/capability/audit: V2-026; use route capability metadata and existing authorization/audit enforcement without creating roles or middleware.
- Foundation owner for OpenAPI/generated clients: V2-050; use route records, OpenAPI generation, compatibility checks, and the existing TypeScript client only.
- Foundation owner for release evidence/gates: V2-001/V2-050 repo gates and production-readiness tooling.
- Forbidden or deferred specs considered: V2-048 is partial/non-default and is not a dependency. V2-066 is accepted but production-disabled by default; its provider/generated materialization routes, source/lineage columns, service capabilities/guards, provenance, and orchestration are deferred to V2-066 implementation authority after its production gates close. No live POS/ERP, local agent, Tally/ODBC, Frappe-family runtime, generic upload manager, public raw bucket, or customer-upload scope is allowed.
- Current-candidate boundary: Plans 01–13 preserve the existing product-image upload, scan, normalization, variant, and safe-readiness seams but do not implement or claim evidence for the deferred V2-066 lane. V2-066 must extend those shared seams in its own plan/PR rather than create a parallel upload or storage stack. This merge reruns the affected source-truth and API contract gates only to prove no regression of those existing seams.
- Existing files/routes/gates extended: the V2-032 aggregate guardrail; V2-004 tenant, idempotency, audit, and worker helpers; V2-050 route records and contract gates.
- New foundation introduced: No. The storage and scanner interfaces are private to `internal/uploads` and serve only the two V2-029 kinds.

## Fixed Implementation Decisions

These values close underspecified implementation gaps without broadening the normative scope. Changing one requires a plan amendment, fresh tests, and review before implementation continues.

| Concern | Decision |
| --- | --- |
| Upload provider | Private, versioned S3-compatible object storage through AWS SDK for Go v2 as the S3 protocol client; browser upload uses presigned POST. Production requires an explicit private HTTPS endpoint and addressing style. Server-side HEAD, version-pinned GET, processed-variant PUT/read, restore, and version-pinned delete are never presigned to clients. Provider acceptance is capability-based; SeaweedFS 4.29 is the first pinned open-source deployment. |
| Object security | Private bucket/policy, versioning, lifecycle cleanup, SSE-KMS backed by self-hosted OpenBao, least-privilege S3 service credentials delivered through deployment-owned Compose file secrets outside the checkout, no ACL/public raw access, no source-controlled credentials, verified TLS, monitoring, credential rotation, and fail-closed KMS/provider behavior. The S3 wire value remains `aws:kms`; AWS accounts, IAM, KMS ARNs, CloudFront, archived MinIO OSS, and deprecated Community KES are not production dependencies. |
| Variant cache | Nginx 1.30.0 preserves the established `/variants/staging/<opaque-token>` `safe_public_ref` shape and caches only verified clean processed-image bodies. Every HIT and MISS performs a live authorization subrequest over verified mTLS plus a dedicated fixed-scope service credential, so guard/quarantine/cancel/delete/maintenance changes fail closed. Nginx has no S3 credentials and cannot address raw/finalized stock-sheet objects. V2-033/V2-025/V2-024 readiness DTOs remain unchanged. |
| Backup and restore | Restic-encrypted backups are written to an independent private S3-compatible target outside the production VPS/provider failure domain using a routine repository-prefix writer that may delete locks only, an attended off-primary prune identity, and a separate read-only/no-lock restore identity. A durable source maintenance epoch spans export, Postgres/OpenBao snapshots, manifest/keyring inventory, and backup verification; a new target-local restore lease binds to the captured epoch/manifest after disaster. Restore imports pending/finalized/variant authority into a fresh primary, verifies SSE-KMS/checksum/version authority, and atomically re-seals new provider-local references under forced RLS while all upload mutation/workers/readiness/cache origin remain disabled. OpenBao unseal shares remain out of band. |
| V2-033 byte handle | V2-029 publishes one in-process safe stock-sheet source method returning the unchanged `StockSheetReadiness` metadata plus a bounded exact-version stream that verifies size/SHA-256 at EOF/close. It reuses the forced-RLS readiness decision and `UploadStorage`; it exposes no storage authority and gives V2-033 no S3/provider dependency. |
| Deferred V2-066 lane | The accepted V2-066 contract may later add registered-provider/generated-image materialization, source/lineage persistence, dedicated service authority, and orchestration. That delivery is production-disabled by default and belongs to a future V2-066 plan/PR after its own gates close. It must reuse V2-029 upload/storage/scan/variant/readiness modules and cannot become a dependency or completion claim for the current Plans 01–13 candidate. |
| Storage reference | A versioned AES-256-GCM server-only envelope containing a non-secret key ID. The length-delimited canonical AAD is domain-separated with `zapna.upload.storage-ref` and binds algorithm `AES-256-GCM`, envelope version, key ID, tenant, store, outlet, upload ID, kind, and phase. `phase=pending` contains provider, bucket, and opaque key but no object version; finalize decrypts with the exact row context and re-seals as `phase=finalized`, which requires the authoritative S3 version ID. A keyring has one encrypting primary plus retained decrypt-only keys for rotation; duplicate IDs or duplicate key-material aliases, unknown IDs, key-ID/algorithm/context/phase swaps, noncanonical encodings, tampering, or removed required keys fail closed. Inventory attributes a live envelope to a key ID only after successful authentication against its exact persisted context. V2-029 rotation means new writes/re-seals use the new primary while old keys remain decrypt-only until natural deletion/retention makes their authenticated live count zero; early rewrap/retirement is outside this scope and blocks readiness if operations require it. Neither form is selected by safe queries or included in logs, audit payloads, traces, events, idempotency bodies, or API schemas. |
| Stock-sheet types and limit | `text/csv` and `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`; maximum `15_728_640` bytes. |
| Product-image types and limit | `image/jpeg`, `image/png`, and `image/webp`; maximum `10_485_760` bytes. |
| Transfer instruction | Presigned POST expires after 10 minutes and is returned with `Cache-Control: no-store`; exact bucket/key, type, size range, checksum, SSE-KMS, and upload metadata are policy-bound. |
| Checksum | API/domain SHA-256 is lowercase 64-hex; convert to base64 only at the S3 checksum boundary. ETag is never treated as SHA-256. |
| Display filename | Valid UTF-8, sanitized and bounded to 255 UTF-8 bytes; display only and never part of object-key authority. |
| Image safety/output | Decode-config before full decode; maximum 40 megapixels and 8192 px per side. Re-encode without source metadata. `thumbnail=256`, `listing=800`, `detail=1600` maximum long edge; preserve aspect ratio, do not upscale; JPEG quality 85 unless alpha requires PNG. |
| XLSX archive safety | Before any pre-scan ZIP entry is opened, require at most 4096 entries, at most 32 MiB declared uncompressed bytes per entry, at most 128 MiB declared total uncompressed bytes, and at most 20:1 declared aggregate expansion. The MIME detector opens only `[Content_Types].xml` and `_rels/.rels`, each through an actual 1 MiB decompression limit plus one byte and strict streaming XML limits of 16,384 tokens, depth 16, 32 attributes per element, and 8 KiB per text/attribute value; directives/DOCTYPE and custom entities are forbidden. No other entry is decompressed before scanning. After ClamAV is clean, Plan 05 repeats the structural checks and enforces the actual 32 MiB per-entry and 128 MiB aggregate limits through bounded readers before Excelize. Reject traversal, duplicate normalized names, encryption, VBA, external relationships, hidden sheets, and formulas at their owned stage. |
| Authoritative MIME | Finalize uses the complete bounded version-pinned object bytes, never filename or client-controlled HEAD content type. Read at most the declared kind limit plus one byte. CSV requires full valid UTF-8 (optional BOM), no NUL, and no conflicting binary/container signature. XLSX requires the pre-open archive limits above, an exact-to-EOF ZIP with normalized unique entry names, bounded authoritative OOXML content-type declaration, and bounded root relationship to exactly `xl/workbook.xml`. JPEG, PNG, and WebP require a bounded structural walk through their terminal marker/chunk and exact EOF, with declared lengths, chunk bounds/padding, and PNG CRCs valid; prefix/suffix data, alternate Office archives, duplicate/injected workbook parts, truncation, spoofing, conflicting signatures, and polyglots are rejected before scan enqueue. This pass performs no image pixel allocation, formula execution, or stock-row parsing; Plan 05 still performs deeper post-scan sheet/image safety checks. |
| Scanner | Private ClamAV `clamd` socket using `zPING`, bounded `zVERSION`, and bounded `zINSTREAM`; 64 KiB chunks, 3-second dial timeout, 60-second scan deadline, and effective `StreamMaxLength` at least `15_728_640` bytes. Pin the production limit profile to `MaxScanSize 160M`, `MaxFileSize 40M`, `MaxRecursion 8`, `MaxFiles 5000`, and `AlertExceedsMax yes`, with container CPU request/limit `500m/2` and memory request/limit `2Gi/4Gi`. Sanitized `clamconf` evidence verifies the effective profile. Any limit/partial-scan alert, including `Heuristics.Limits.Exceeded`, maps to bounded `scanner_limit_exceeded`, can never become `clean`, and leaves the upload failed-validation/non-ready with an operator alert; raw alert/threat text is discarded. Cache only a successfully parsed signature timestamp, never a boolean freshness decision. Recompute its age for every scan; the cached network result expires at `min(observed_at + 5 minutes, signature_timestamp + 24 hours)`. Allow at most 5 minutes of future clock skew and require definitions no older than 24 hours. Missing/malformed/stale/excessively future version data is scanner-unavailable: fail closed, requeue with the fenced retry path, and never treat it as clean. Raw replies and threat names are not retained. |
| Worker | Postgres state is the durable queue. Poll immediately and every 2 seconds; claim `scan_queued`, `processing/queued`, due recoverable `processing/blocked_by_policy` images, and expired leases left in `scanning` or `processing/in_progress`; batch 16; maximum concurrency 2; lease 2 minutes; bounded exponential retry from 5 seconds to 5 minutes. Every timeout/crash recovery increments the fencing version before new work. Scanner/provider outage keeps the upload non-ready but must not take unrelated commerce globally out of readiness. |
| Processing state | `not_started|queued|in_progress|blocked_by_policy|complete|failed`; public image variants remain unavailable and the upload remains non-ready while the public-variant guard is off. |
| Capability strings | Human routes use `upload.request`, `upload.finalize.request`, `upload.metadata_read`, and `upload.cancel`. Server/service identities use `upload.finalize`, `upload.ready_for_parse.read`, `upload.ready_image.read`, `upload.variant_origin.read`, one-time fixed-scope `upload.variant_origin.activate`, `upload.worker.process`, and maintenance-only `upload.backup`. Audited security operations retain `upload.quarantine_resolve`; attended disaster restore consumes the V2-026 protected action `v2_029_upload_disaster_restore` bound to the approved manifest/dry-run hash. Cache, activation, backup, and restore authority are private/non-HTTP and add no public API client surface. |
| Metadata object predicate | `tenant_upload_scope_or_exact_support_case`: a tenant member still requires the handler's exact tenant/store/outlet object scope. A server-classified cross-tenant support/security actor must supply the canonical `X-Zapna-Support-Case-ID` UUID lookup header and receive a request-local `ExactUploadSupportGrant` from the production resolver over the forced-RLS `upload_support_case_scope` binding. Binding requires a server-computed V2-026 canonical resource target hash for action `v2_029_upload_support_case_bind`, the case, tenant, and exact upload; store/outlet derive from the upload's composite lineage. The resolver later verifies the actor's active case-bound `upload.metadata_read`, approved/executed unexpired V2-026 case, active unexpired exact binding, and uniquely referenced bind approval remains `executed` with matching action/requester/case/tenant/hash before loading safe metadata under `db.WithTenant`; normal JWT/capability snapshots never synthesize this grant. Missing, spoofed, tenant-only, empty, revoked, wrong-object, or guessed cases return the existing hidden-object response. Cancellation rejects the case header and uses its stricter owner/uploader predicate, never this composite. |
| Support bind approval | Add `v2_029_upload_support_case_bind` through the canonical V2-026 action registry: owner V2-029, `upload.metadata_read`, platform member, `staff_strong_plus_two_person`, 120 seconds, resource target, two-person required, exact non-HTTP operation `CLI upload-access-provision bind`, canonical registry audit `auth.step_up.consumed`, row registry version 1. Seed disabled/shadow, regenerate Go/TypeScript metadata, and activate only through production provisioning. Binding atomically consumes the matching approved request `approved -> executed` through the V2-026 primitive while writing the distinct bounded domain audit `upload.support_case_bind_authorized` with the durable binding; rollback leaves it approved, while committed retry is idempotent and an executed request cannot bind again or rebind after revocation. |
| Problem semantics | Register all ten upload codes centrally as `status/retryable`: kind `422/false`, content type `415/false`, size `413/false`, checksum `422/false`, not finalized `409/true`, scan pending `409/true`, quarantined `409/false`, deleted `404/false`, wrong scope `404/false`, feature disabled `503/true`. Unknown upload codes must still fail to `system.internal`; routes/OpenAPI must prove every declared upload code resolves to its registered status. |
| Route namespaces | Add canonical `/v1/uploads` with surface `uploads`; reconcile the already-shared `/v1/internal` namespace with surface `internal` without claiming it as V2-029 product ownership. The accepted seven records remain unchanged and Plan 12 additively seeds private `variant-authorize` and `variant-origin`, for nine V2-029 route-version records total. |
| Contract artifacts | Preserve V2-050's `core.v1*.json` compatibility aliases as exact storefront aliases. Add a separate full runtime contract/baseline for server and internal-route reconciliation, then derive the storefront artifact and the one existing TypeScript client by a deterministic visibility filter. This is an explicit V2-050 client-boundary amendment and must pass V2-024, V2-029, and V2-050 gates. |
| Frozen review scope | Plan 08 runs live evidence at clean verified implementation `V0`, then creates one allowlisted evidence/status commit `S0` with `parent(S0)=V0`. Plan 09 records fetched PR-target tip `T0`, requires `T0` to be an ancestor of `S0`, and requires trusted merge-base `B0=T0`. If not, the branch first incorporates the target and reruns affected/full verification before choosing a new `V0`/`S0`; Docker reruns only when implementation or bound runtime evidence changes. The candidate manifest binds `V0` and hashes the complete external artifact set. The atomic packet/ledger workflow inventories `T0..S0` and binds `T0`, `B0=T0`, `V0`, `S0`, the artifact-root hash, and completed ledger hash. Target drift, merge conflict, non-ancestor target, omitted paths, dirty non-output deltas, changed lineage, or `parent(S0)!=V0` invalidates review. The independent verdict additionally binds packet, ledger, and pre-review-output hashes. |
| Idempotent create replay | Reuse V2-004 `idempotency_record.resource_type/resource_id` with handler-managed `resource_refresh`. Atomically create one upload, required audit, and resource-bound completion. Never persist the presigned response; exact replay re-mints credentials for the same transfer-eligible upload. |

## Mandatory Completion And Review Protocol

- [ ] Use `ponytail` in full mode for every remaining task, repair, review, and
  evidence change. Preserve completed behavior and stop at the smallest change
  that closes the named Plan 12, 13, 08, or 09 requirement.
- [ ] Every implementation slice uses `verification-before-completion` and records each command, exit code, summary, and artifact path.
- [ ] Before dispatching, reviewing, or closing every slice, read and apply `docs/agent-guides/model-orchestration.md`; record the two-field verdict required by the `zapna-slice-review-verdict` skill. GPT-5.6 owns implementation, Luna owns forensic review, and Terra owns architecture/source authority plus the independent readiness decision. A reviewer never approves its own implementation.
- [x] Plan 01 established the original V2-029 delivery worktree and PR #3. PR #3 merged to `main` at `ab7847b5c0e9926d768c8d34a4aea689a4a452af`; remaining Plans 12, 13, 08, and 09 continue from that merge on the isolated `codex/v2-029-completion` follow-up branch and one new draft PR.
- [ ] A failed prerequisite, missing Postgres service, missing scanner configuration, unavailable object store, or missing independent approval is recorded as `blocked`, with the exact dependency named.
- [ ] V2-029 guards are upload-domain policy with the defaults in the spec. They do not use V2-048 rollout, experiment, SDK, or kill-switch surfaces.
- [ ] Guards never bypass RLS, tenant/store/outlet matching, capability checks, idempotency, audit, checksum verification, scan-clean requirements, or quarantine.
- [ ] Independent reviewers use the declared scope and return `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; a conditional verdict is a block.
- [ ] Implementation slices 01–08 and amendment slices 10–13 are marked complete only after their task and acceptance boxes have fresh evidence, required tests exit zero, independent Luna review has no unresolved slice-owned blocking or material finding, Terra has adjudicated architecture/source-authority findings, the evidence file records `slice_scope_verdict: APPROVE_SLICE_SCOPE`, and the follow-up draft-PR branch is pushed. Plans 12 and 13 may become implementation-complete/review-clean before the consolidated Plan 08 release-candidate run, but their final live-evidence boxes stay unchecked until that one run passes.
- [ ] Plan 09's review procedure may record `slice_scope_verdict: APPROVE_SLICE_SCOPE` with `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` when the independent review is complete but identifies inherited, external-evidence, or production blockers. Those blockers stay explicit, the production-ready row stays unchecked, and the PR stays draft; only a flaw in the review procedure itself blocks Plan 09 slice scope.
- [ ] Every slice evidence file records both verdict-contract fields. Plans 01–08 and 10–13 must retain `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; Plan 09 alone may record `APPROVE_PRODUCTION_READY` after full evidence. A command that cannot run remains unchecked and records its exact blocker.
- [ ] Verifier-scope invariant: while implementing a slice, map every owned `.go` file to its package and run focused tests for every affected package. Run affected-package gates at the slice boundary. Plan 00 defines the frozen pre-review boundary; Plan 09 executes its `go test ./... -count=1`, `repo:test:unit`, and other full repository gates exactly once. Plans 12, 13, and 08 do not run them, and Plan 09 does not repeat them. Required DB/provider integration tests must fail explicitly when their environment is absent; a skipped integration test is not completion evidence.

## Optimized Verification Cadence

This cadence applies to all remaining work and implements the speed rules in
`docs/agent-guides/model-orchestration.md` without weakening production
readiness:

- [ ] Plans 12 and 13 use focused tests while code changes and affected-package
  gates at their implementation/review checkpoints. They do not start a clean
  Docker release-candidate stack merely to duplicate the final evidence run.
- [ ] Plan 12 replaces the duplicate combined-plus-individual provider runs with
  one structured JSON integration run. Each normal-state provider test runs once
  and emits its own parsed machine-readable proof; each stateful KMS/slow-drain
  test runs once under its required fault state. The already-running pinned
  SeaweedFS image is inspected instead of rebuilt by the capability command.
- [ ] Plan 08 owns one clean consolidated release-candidate session after Plans
  12 and 13 are implementation-complete and review-clean. It uses base Compose
  plus deployment-owned external secrets, never the test override or generated
  synthetic fixtures. The session covers provider/KMS, cache authorization,
  independent backup, clean-room restore, seven smoke modes, cleanup, and
  secret-free artifact verification.
- [ ] The consolidated session writes only to one new external artifact root and
  binds it to `verified_implementation_sha=V0`. Plan 00 defines, and Plan 09
  executes once, the validation/hash-binding boundary for that immutable root;
  neither starts Docker or repeats provider, KMS, cache, backup, restore, or
  smoke work.
- [ ] `repo:test:unit` is the sole full Node test pass at freeze. Do not also run
  its constituent focused test files in the same completion command block.
- [ ] Full gates rerun only after an implementation change, a material finding
  repair, target-branch drift that changes the candidate, or loss/corruption of
  the bound evidence. A documentation-only status commit does not trigger a
  Docker rerun.

## Repeated Review-Failure Invariants

These rules were promoted after the self-hosted amendment review repeatedly
found adjacent ownership, lifecycle, and evidence defects:

- [ ] **Owned-surface gate:** every slice review maps each new route, action,
  capability, schema field, CLI command, Compose subcommand, and generated
  artifact to its implementation, test, registry/gate, documentation, staging,
  and commit paths. An unowned surface is a blocking finding.
- [ ] **No future-slice dependency:** a slice may expose an extension seam for a
  later slice but cannot require later code to pass its own acceptance. Compose
  service inventories and tests are evaluated at the current slice boundary.
- [ ] **One deep policy predicate:** HTTP adapters, CLIs, and workers do not
  duplicate state/auth/maintenance decisions. Tests exercise the deepest
  mutation/claim/read seam plus public adapters and prove non-HTTP callers
  cannot bypass it.
- [ ] **External-writer drain:** stopping application handlers is insufficient
  when a previously issued capability can mutate S3 directly. Backup evidence
  must stop issuance, wait TTL+skew+bounded request duration, prove expiry and
  zero active writes, and verify stable versions before snapshot.
- [ ] **Credential-lifecycle gate:** every declared privileged action names its
  exact existing verifier, actor/capability/scope binding, delivery path,
  rotation/revocation, post-use denial, and negative tests. A scope/config file
  alone is never authentication.
- [ ] **Immutable-evidence gate:** multi-command blocks fail fast; frozen
  verification writes only to a new empty external artifact root, hashes that
  root into the ledger, and leaves the reviewed tree unchanged except for the
  explicitly allowlisted packet outputs.
- [ ] **Contract-characterization gate:** accepted DTO/path/readiness behavior is
  first captured by a passing baseline. New RED tests target genuinely missing
  behavior and cannot manufacture fixture/compile failures.

## Follow-Up PR Delivery Workflow

- [x] Plan 01 starts the delivery branch from the approved V2-029 planning commit, verifies its baseline, fixes the V2-032 gate issue, commits the repair, pushes the branch, and opens a draft PR to `main` titled `feat: implement V2-029 uploads`.
- [x] The draft PR body records that Plans 02 through 08 remain pending and links this plan index, the V2-029 spec, the V2-004/V2-026/V2-050 foundations, and the V2-032 repair evidence.
- [x] The original delivery PR #3 merged into `main`; it is historical evidence and cannot be reused as an open review surface.
- [ ] Push `codex/v2-029-completion` and open one follow-up draft PR to `main` after the first coherent verified repair. All remaining plans use that PR; do not create a per-slice PR.
- [ ] Before starting each remaining plan, confirm the completion worktree is on the follow-up PR head branch and that the PR is still open and targets `main`.
- [ ] After each remaining implementation checkpoint passes scoped verification, commit only its owned files and push the same follow-up draft PR branch.
- [ ] Plan 09 records independent review on the follow-up PR. Convert it from draft to ready only when the review verdict is `APPROVE_PRODUCTION_READY`; otherwise keep it draft with exact blockers.

## Execution Order

- [x] Execute `V2-029-01-v2-032-negative-test-guardrail-repair.md` first. It repairs the known baseline false positive without reducing detection of active forbidden behavior.
- [x] Execute `V2-029-02-upload-schema-rls-queries.md` next. It establishes the only durable upload, variant, and guard-policy records.
- [x] Execute `V2-029-03-upload-domain-policy-capabilities.md` after Plan 02. It supplies states, stable problems, guard decisions, and capability vocabulary for every later route and worker.
- [x] Start Plan 07 Phase A after Plans 02 and 03 to teach the existing API gate to dispatch and validate V2-029 while verifying/reusing Plan 02's canonical namespace persistence/runtime entries. Do not mark Plan 07 complete yet.
- [x] Execute `V2-029-04-signed-upload-create-finalize-apis.md` after Plans 02, 03, and Plan 07 Phase A.
- [x] Execute `V2-029-05-scan-image-processing-workers.md` after Plan 04 defines and verifies the upload storage interface; it may proceed independently from contract-gate work once that interface and lifecycle transitions are stable.
- [x] Execute `V2-029-06-safe-readiness-consumer-contracts.md` after Plans 04 and 05.
- [x] Finish Plan 07 Phase B after Plans 04 and 06 expose final route records and response models.
- [x] Execute `V2-029-10-provider-neutral-s3-contract.md` first for the approved self-hosted amendment. It preserves existing upload/readiness behavior while generalizing only the S3 deployment policy.
- [x] Execute `V2-029-11-seaweedfs-openbao-release-candidate.md` after Plan 10. It replaces the active MinIO evidence dependency with the pinned open-source SeaweedFS/OpenBao release-candidate stack.
- [ ] Continue `V2-029-12-authenticated-variant-cache.md`; Tasks 1-5 are implementation-complete and independently review-clean. Task 6 removes duplicate capability execution and prepares cache evidence for the consolidated Plan 08 run; it does not start a separate clean stack.
- [ ] Execute `V2-029-13-backup-restore-operations-evidence.md` after Plan 12 Tasks 1-5 and the Task 6 harness repair are review-clean. It adds the independent S3 backup target, clean-room restore, and the exact full-artifact verifier required by Plan 08.
- [ ] Resume `V2-029-08-observability-privacy-rollback-evidence.md` after Plans 12 and 13 are implementation-complete/review-clean. Plan 08 executes the single consolidated Docker release-candidate run and closes the remaining live-evidence boxes for Plans 12, 13, and 08.
- [ ] Execute `V2-029-09-independent-production-readiness-review.md` only after every preceding plan has fresh evidence and no material review finding remains.

## Ownership Boundaries

- [x] Plan 01 owns the V2-032 aggregate gate and its tests, plus creation of the single V2-029 delivery draft PR.
- [x] Plan 02 owns migrations, sqlc queries, generated DB code, DB integration tests, DB-gate assertions, and the additive `/v1/uploads` plus shared `/v1/internal` namespace persistence/runtime entries.
- [x] Plan 03 owns `services/core/internal/uploads` pure domain policy and its unit tests.
- [x] Plan 04 owns public upload transfer handlers and their route wiring.
- [x] Plan 05 owns scanner, sheet-safety, image-processing, and worker files.
- [x] Plan 06 owns internal readiness handlers and the V2-033/V2-025/V2-024-safe DTO boundary.
- [x] Plan 07 owns V2-029 API-gate dispatch/route-root recognition, route/namespace parity checks, contract snapshots, and generated client output; it reuses rather than recreates Plan 02 namespace truth.
- [ ] Plan 08 remains the umbrella owner for upload observability, runbooks, rollback evidence, and readiness-gate completion.
- [ ] Plan 09 is an independent review/evidence slice, not an implementation slice.
- [x] Plan 10 owns provider-neutral S3 configuration, endpoint/addressing/KMS policy, the V2-033 safe stock-sheet byte handle, and V2-033/V2-025/V2-024 provider-transparency regression gates.
- [x] Plan 11 owns the pinned SeaweedFS/OpenBao Docker release-candidate topology, external-secret/TLS policy, and real S3/KMS capability evidence.
- [ ] Plan 12 owns sealed variant version authority, the shared variant-origin module/private route, and Nginx authenticated caching. Tasks 1-5 are complete and review-clean; Task 6 remains.
- [ ] Plan 13 owns independent-target backup, offline restore/re-seal, clean-room recovery, and the amended operational evidence that unblocks Plan 08.

The execution is deliberately serial where files overlap. `postgres_store.go`, route records, the HTTP server, runtime composition, and repo gates may be touched by more than one slice; each later slice must build on the pushed earlier slice and stage only its own delta. No two editing agents may modify an overlapping file concurrently.

## Spec Coverage Matrix

| V2-029 area | Owning plan |
| --- | --- |
| Known V2-032 guardrail baseline failure | `V2-029-01-v2-032-negative-test-guardrail-repair.md` |
| Core data model, object/variant state persistence, RLS, scoped queries | `V2-029-02-upload-schema-rls-queries.md` |
| Kinds, stable problem codes, state machine, capabilities, domain guards | `V2-029-03-upload-domain-policy-capabilities.md` |
| Signed creation, object finalization, metadata read, cancellation | `V2-029-04-signed-upload-create-finalize-apis.md` |
| Malware result, sheet safety checks, image metadata stripping, variants, workers | `V2-029-05-scan-image-processing-workers.md` |
| Clean stock-sheet and image readiness handoff | `V2-029-06-safe-readiness-consumer-contracts.md` |
| Route metadata, OpenAPI, generated TypeScript client, contract compatibility | `V2-029-07-openapi-generated-client-contract-gates.md` |
| Metrics, logs, privacy, emergency pause, recovery, rollback, evidence | `V2-029-08-observability-privacy-rollback-evidence.md` |
| Definition of Done and independent production-readiness verdict | `V2-029-09-independent-production-readiness-review.md` |
| Provider-neutral HTTPS S3 adapter and unchanged consumer contracts | `V2-029-10-provider-neutral-s3-contract.md` |
| Pinned SeaweedFS/OpenBao single-node release-candidate stack | `V2-029-11-seaweedfs-openbao-release-candidate.md` |
| Exact-version variant origin and authenticated Nginx cache | `V2-029-12-authenticated-variant-cache.md` |
| Independent S3 backup, restore/re-seal, and amended production evidence | `V2-029-13-backup-restore-operations-evidence.md` |
| V2-066 provider/generated materialization routes, source/lineage fields, service capabilities/guards, provenance, and orchestration | Deferred to a future V2-066 plan/PR; explicitly excluded from the current Plan 09 candidate and its declared-scope Definition of Done |

## Current Delivery Status

- [x] Plan 01 completed on 2026-07-11 with evidence in `docs/release/production-readiness/v2-029/plan-01-verification.md`.
- [x] Plan 02 completed on 2026-07-11 with slice-scope approval and evidence in `docs/release/production-readiness/v2-029/plan-02-verification.md`.
- [x] Plan 03 completed on 2026-07-12 with slice-scope approval and evidence in `docs/release/production-readiness/v2-029/plan-03-verification.md`.
- [x] Plan 04 completed on 2026-07-12 with clean transaction/RLS and content/provider Luna reviews, Terra slice-scope approval, and evidence in `docs/release/production-readiness/v2-029/plan-04-verification.md`.
- [x] Plan 07 Phase A completed on 2026-07-12 with clean remediation review and partial-slice evidence in `docs/release/production-readiness/v2-029/plan-07-verification.md`; Plan 07 remains in progress.
- [x] Original delivery PR [#3 feat: implement V2-029 uploads](https://github.com/Lovuwer/Zapna-v4/pull/3) merged to `main` on 2026-07-15 at `ab7847b5c0e9926d768c8d34a4aea689a4a452af`.
- [x] Plan-set repair checkpoint completed on 2026-07-11: signed-transfer replay, provider/runtime wiring, route/capability registration, policy constants, evidence ownership, and final-verdict ordering gaps are closed in plan scope. Evidence: `docs/release/production-readiness/v2-029/plan-set-repair-verification.md`.
- [x] Plan 05 completed on 2026-07-12 with clean tenant/fencing/idempotency and content/provider/privacy Luna reviews, Terra slice-scope approval, and evidence in `docs/release/production-readiness/v2-029/plan-05-verification.md`.
- [x] Plan 06 completed on 2026-07-12 with clean auth/runtime and data/privacy Luna rereviews, Terra slice-scope approval, real PostgreSQL upgrade evidence, and evidence in `docs/release/production-readiness/v2-029/plan-06-verification.md`.
- [x] Plan 07 completed on 2026-07-12 with the full-service/storefront split, exact DB/runtime/client reconciliation, clean Luna/Terra review loops, and evidence in `docs/release/production-readiness/v2-029/plan-07-verification.md`.
- [x] Provider-neutral self-hosted amendment design approved, committed as `35149df`, and expanded into Plans 10 through 13 on 2026-07-13.
- [x] Plan 10 completed on 2026-07-14 with clean independent review, zero V2-033/V2-025/V2-024 contract drift, and Plan 11's `f8e9f55` exact no-skip PostgreSQL/S3 safe-source proof. Evidence: `docs/release/production-readiness/v2-029/plan-10-verification.md` and `plan-11-verification.md`.
- [x] Plan 11 completed on 2026-07-14 with clean Luna/Terra reviews, the pinned SeaweedFS/OpenBao release-candidate stack, exact S3/KMS capability evidence, attended OpenBao maintenance/rotation, and no remaining slice-owned blocker. Evidence: `docs/release/production-readiness/v2-029/plan-11-verification.md`.
- [ ] Plan 12 is in progress: Tasks 1-5 sealed variant authority, exact-version reads, the verified private origin, private routes, mTLS runtime, and the authenticated Nginx cache are complete and review-clean. Task 6 now owns the duplicate capability-run deletion and consolidated-evidence preparation; final live cache evidence comes from Plan 08's single release-candidate session.
- [ ] Plan 13 is planned: independent S3 backup target, restore/re-seal, operations, and amended evidence.
- [ ] Plan 08 is reopened by the approved self-hosted amendment. Its AWS-specific staging blocker is superseded, but it remains incomplete until Plans 12-13 add the cache/backup/restore surfaces and the amended production-shaped Docker evidence passes.
- [ ] Plan 09 is blocked before candidate freeze because reopened Plan 08 and Plans 12-13 are incomplete, PR #3 is already merged, and the latest `main` GitHub Actions run failed every job before any step started. The completion branch must use a new draft PR and trusted CI must execute normally before exact-SHA validation can close. Evidence: `docs/release/production-readiness/v2-029/plan-09-verification.md`.
- The accepted V2-066 future-consumer contract from `main` is preserved without fabricating current implementation evidence; its deferred surfaces are outside this Plan 09 candidate and remain production-disabled until V2-066 closes its own gates.
- [ ] Plan 09 independent review procedure completed and recorded, whether its verdict approves or blocks production readiness.
- [ ] V2-029 production ready for the declared scope: Plan 09 records `APPROVE_PRODUCTION_READY` and the post-recording final validation gate exits zero. A blocking verdict or failed validation leaves this unchecked and the follow-up PR draft.
- Production-readiness validation artifact: `Pending`; an approving S3 replaces this only with the immutable exact-S2 artifact/check pointer verified again by the exact-S3 required check.

Formal plan completion remains 9/13. Plans 12 and 13 may reach
implementation-complete/review-clean status without separate clean-stack runs;
their final live-evidence boxes, Plan 08, and Plan 09 remain unchecked until the
single consolidated release-candidate session and independent review pass.

## Slice Evidence And Status Ledger

Each slice owns `docs/release/production-readiness/v2-029/plan-XX-verification.md`. The file must record UTC run time, exact command, exit code, pass/fail summary, artifact paths, reviewed commit/diff, material finding disposition, `slice_scope_verdict`, `production_readiness_verdict`, and residual blocker. Only verified boxes are checked after the slice; a separate scoped status commit updates the plan, this ledger, and the evidence file before push.

| Slice | Status | Implementation commit | Evidence | Review | Residual blocker |
| --- | --- | --- | --- | --- | --- |
| 01 | Complete | `ab3304b909c6a6aef173125594749cccb957c421` plus status commit `3bb758a` | `docs/release/production-readiness/v2-029/plan-01-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 02 | Complete | `cae44ad231a47942ebdf2fed7e54fdab548cf118` through `25bb1b972b6ef905e764b9437c58740d60b2d199`; evidence/status `ff4a1a9450543278833ba8ae921e0479ebfd4aa1` | `docs/release/production-readiness/v2-029/plan-02-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 03 | Complete | `cd949d59b2bae4f127cfe0de13cc02527047d8da`; evidence/status `063ed777a7b5c5ebd227ba9cfd51b12819748e0d` | `docs/release/production-readiness/v2-029/plan-03-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 04 | Complete | `51385dada452a517ef3849a5227d2d197e1454e6`; evidence/status `4624a64721d27e9a767a786cf73c5f2485120bee` | `docs/release/production-readiness/v2-029/plan-04-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 05 | Complete | `6725d68a76f84e7f8eebf1ce73bdc54ed935d07b`; evidence/status `4cad404f64e07d37bac6170fe1208f74ad20514a` | `docs/release/production-readiness/v2-029/plan-05-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 06 | Complete | `76d13c824de6d134f81771d62e2c4be3ab2603ab` through `208161bda3c2e07351f449e77bb5d8968b19b47c`; evidence/status `b7da21ce1761f7ac8da696d2d47a1b8ad3820f9b` | `docs/release/production-readiness/v2-029/plan-06-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 07 | Complete | Phase A `0f6132a8c8a6a8266bf34162f6ef544eee834f71`; Phase B `23f4cfbb8770e6350506a924b4c3399ed4f99fe6` through `377204d10a3ca8d4d21909499b736f7367953c6f`; evidence/status `b2b7f30ab56a1a7ec984eba254008cf6e2b2dac2` | `docs/release/production-readiness/v2-029/plan-07-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 08 | Reopened by amendment | `f321fe8` through `86d0e4e`; prior evidence/status `b77fbab` | `docs/release/production-readiness/v2-029/plan-08-verification.md` | Prior `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY`; fresh review required | Plans 12/13 must become implementation-complete/review-clean; then Plan 08 owns the one consolidated live session |
| 09 | Blocked before freeze | — | `docs/release/production-readiness/v2-029/plan-09-verification.md` | `BLOCK_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Reopened Plan 08 and Plans 12/13 incomplete; original PR #3 merged; trusted CI must execute on the follow-up PR |
| 10 | Complete | `11588ea` through `4fc57c5`; Task 6 authority/evidence `677d3c5a21b8e1ef71956e4846580fc24588bdaa`; Plan 11 live proof `f8e9f55759e0b4883dae699b78bda921ebfb1250` | `docs/release/production-readiness/v2-029/plan-10-verification.md`; live proof reconciled in `plan-11-verification.md` | Terra `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`; no confirmed P0-P2 finding | None in Plan 10 slice scope; Plans 12-13, reopened Plan 08, and Plan 09 remain `future_full_spec_gate` work |
| 11 | Complete | Tasks 1-2 `adbea301e163b806a883be97742ee9eb0e1c00c1` + status `b7db2b4f3556d2592d39f1cf3104af047210b204`; Task 3 `d57aedefc9b2b3b8e2155a2b4927cd1421d41a10` + status `e35d6639456dfb2c67bf09cea4ab17c1b729f107`; Task 4 `f8e9f55759e0b4883dae699b78bda921ebfb1250` + status/base `5a582b1dc56540bdec458fbd2409c14f2234c3b5`; Task 5 source `3b16045f1f30174492f18b9876440c7a520111d8`, immutable binding `5a582b1dc56540bdec458fbd2409c14f2234c3b5..3b16045f1f30174492f18b9876440c7a520111d8`, status/evidence `62043c0d869b2726815bb606db5edc784cd327f4` | `docs/release/production-readiness/v2-029/plan-11-verification.md`; historical Task 5 verification/reviews ran against the parent plus working diff before source materialization | Luna `LUNA_REVIEW_CLEAN`; Terra no P0-P2; both `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in Plan 11 slice scope; Plans 12-13, reopened Plan 08, and Plan 09 remain `future_full_spec_gate` work |
| 12 | In progress | Task 1 `6791525` + repairs `97a9c38`, `045f5fa`; Task 2 `6887fb2` + repair `3c9d38f`; Task 3 `25fa447` + repair `138d86c`; Task 4 `14dc376` + repair `84ee03d`; Task 5 `42a8e4c` + repairs `1ac848b`, `d05d6ef` | Task 1-5 review checkpoints in `docs/plans/V2-029/V2-029-12-authenticated-variant-cache.md`; final `plan-12-verification.md` remains pending Task 6 | Luna and Terra found no unresolved P0-P2 for Tasks 1-5; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Task 6 capability-harness repair and affected gates; live cache proof is consolidated into Plan 08 |
| 13 | Planned | — | `docs/release/production-readiness/v2-029/plan-13-verification.md` | Pending | Independent backup/restore and amended evidence not implemented |

## Pre-Review Verification For The Plan Set

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
Invoke-CheckedNative { git fetch --no-tags origin main }
$reviewedSha = (git rev-parse HEAD).Trim(); if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$verifiedImplementationSha = (git rev-parse "$reviewedSha^").Trim(); if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
$targetSha = (git rev-parse origin/main).Trim(); if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Invoke-CheckedNative { git merge-base --is-ancestor $targetSha $reviewedSha }
$baseSha = (git merge-base $targetSha $reviewedSha).Trim(); if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($baseSha -ne $targetSha) { throw 'reviewed head must contain the fetched PR target; B0 must equal T0' }
Invoke-CheckedNative { corepack pnpm source-truth:guardrail -- --spec V2-032 --report json }
Invoke-CheckedNative { corepack pnpm db:migration:check --report json --spec V2-029 }
Push-Location services/core; go test ./... -count=1; $code=$LASTEXITCODE; Pop-Location; if ($code -ne 0) { exit $code }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:generate --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-029 }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-024 }
Invoke-CheckedNative { corepack pnpm api:lint --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm api:check-drift --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm api:compat --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm storefront-api:usage --report json --spec V2-050 }
Invoke-CheckedNative { corepack pnpm repo:observability -- --spec V2-029 --report json }
Invoke-CheckedNative { corepack pnpm repo:security -- --spec V2-029 --report json }
Invoke-CheckedNative { corepack pnpm repo:typecheck --report json }
Invoke-CheckedNative { corepack pnpm repo:test:unit }
$frozenTreeBefore = (& git status --porcelain=v1 --untracked-files=no) -join "`n"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($frozenTreeBefore) { throw 'pre-review requires a clean tracked worktree' }
$preReviewArtifactRoot = $env:ZAPNA_V2_029_RC_ARTIFACT_ROOT
if (!$preReviewArtifactRoot -or !(Test-Path -LiteralPath $preReviewArtifactRoot -PathType Container)) {
  throw 'ZAPNA_V2_029_RC_ARTIFACT_ROOT must name the retained external artifact root from the consolidated Plan 08 run'
}
$preReviewDeploymentSecretsRoot = $env:ZAPNA_V2_029_DEPLOYMENT_SECRETS_ROOT
if (!$preReviewDeploymentSecretsRoot -or !(Test-Path -LiteralPath $preReviewDeploymentSecretsRoot -PathType Container)) {
  throw 'ZAPNA_V2_029_DEPLOYMENT_SECRETS_ROOT must name the retained external deployment secrets directory'
}
Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-artifact-root --root $preReviewArtifactRoot --deployment-secrets-root $preReviewDeploymentSecretsRoot --expected-verified-implementation-sha $verifiedImplementationSha --reject-secret-material --report json }
$frozenTreeAfter = (& git status --porcelain=v1 --untracked-files=no) -join "`n"
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($frozenTreeAfter -ne $frozenTreeBefore) { throw 'frozen verification mutated the reviewed tracked tree' }
Invoke-CheckedNative { corepack pnpm production-readiness:pack -- --spec V2-029 --target-sha $targetSha --base-sha $baseSha --verified-implementation-sha $verifiedImplementationSha --reviewed-sha $reviewedSha --external-artifact-root $preReviewArtifactRoot --out docs/release/production-readiness/v2-029/reviewer-packet.md --ledger-out docs/release/production-readiness/v2-029/verification-commands.json }
Invoke-CheckedNative { corepack pnpm repo:production-ready -- --spec V2-029 --phase pre-review --target-sha $targetSha --base-sha $baseSha --reviewed-sha $reviewedSha --packet docs/release/production-readiness/v2-029/reviewer-packet.md --out docs/release/production-readiness/v2-029/pre-review-output.json --report json }
```

## Post-Review Final Gate

Run only after independent review artifacts are recorded against the frozen implementation SHA. Plan 09 first evaluates the review-artifact commit and writes a bound evaluation artifact. It then records that result and Plan 09 procedure status in an allowlisted `S2` commit while leaving production readiness unchecked, and runs exact-S2 validation. After an approving S2 validation only, a final `S3` commit may change the distinct production-ready checkbox and its validation-artifact pointer; exact-S3 validation must prove that is the only delta and verify the immutable S2 artifact. Each validation output is retained as an immutable PR/CI artifact, so recording results never mutates the commit being validated.

The producer `.github/workflows/v2-029-independent-review.yml` must first land unchanged on trusted `main`, and the external GitHub environment `v2-029-independent-review` must exist with at least one required reviewer. Until both bootstrap prerequisites exist, the follow-up PR remains draft and Plan 09 is blocked. Missing or unprotected environment configuration, a non-main workflow ref, a changed workflow blob, or signer mismatch is a production-readiness blocker; local JSON cannot substitute for the workflow's signed attestation and API-derived metadata. Plan 09 contains the mandatory pre-S2 download, GitHub API, attestation verification, and shared-verifier commands.

```powershell
function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
$trustedAttestation = "$env:TEMP/v2-029-trusted-review/trusted-review-attestation.json"
$trustedAttestationMetadata = "$env:TEMP/v2-029-trusted-review/trusted-review-metadata.json"
Invoke-CheckedNative { corepack pnpm repo:production-ready -- --spec V2-029 --phase final --mode evaluate --trusted-attestation $trustedAttestation --trusted-attestation-metadata $trustedAttestationMetadata --packet docs/release/production-readiness/v2-029/reviewer-packet.md --out docs/release/production-readiness/v2-029/final-gate-evaluation.json --report json }
# After committing only the evaluation artifact, Plan 09 evidence, and review-procedure status as S2:
Invoke-CheckedNative { corepack pnpm repo:production-ready -- --spec V2-029 --phase final --mode validate --trusted-attestation $trustedAttestation --trusted-attestation-metadata $trustedAttestationMetadata --packet docs/release/production-readiness/v2-029/reviewer-packet.md --evaluation docs/release/production-readiness/v2-029/final-gate-evaluation.json --out "$env:TEMP/v2-029-final-gate-validation.json" --report json }
# After an approving exact-S2 retained check and a status-only S3 commit, rerun validate for exact S3 before making the PR ready.
```

## Acceptance Criteria

- [ ] Only `stock_sheet` and `product_image` exist as Phase 1 upload kinds.
- [ ] Every operational record and query is tenant/store/outlet scoped and protected by forced RLS.
- [ ] Raw object keys and signed transfer material are never persisted or logged; signed material appears only in the immediate authorized `no-store` creation response and is re-minted, not replayed from storage.
- [ ] Storage-reference ciphertext authenticates domain, algorithm, envelope version, key ID, and exact row/kind/phase context; inventory counts only authenticated envelopes, and the explicit primary/decrypt-only rotation lifecycle cannot retire a live key.
- [ ] Finalize derives type from bounded complete version-pinned bytes; client HEAD metadata, filenames, structural truncation, conflicting lengths, alternate containers, spoofed signatures, trailing data, and polyglots cannot reach scan enqueue.
- [ ] V2-033 receives only finalized clean stock-sheet metadata; V2-025/V2-024 receive only finalized clean image variants and safe metadata.
- [ ] Failed, cancelled, quarantined, deleted, scan-pending, and wrong-scope uploads fail closed.
- [ ] Stale, missing, malformed, or more-than-5-minute future-skewed ClamAV signature metadata can never produce `clean`; work remains non-ready and follows the fenced retry path.
- [ ] All ten upload problems resolve through the central taxonomy, and support metadata access requires the canonical registered/single-use bind approval, durable exact case/upload binding, canonical lookup header, production resolver, and request-local grant rather than broad cross-tenant membership.
- [ ] New upload actions default off; emergency pause preserves safe metadata, recovery, audit, and already-published commerce behavior.
- [ ] The plan set adds no generic file manager, customer file submission, external stock authority, or unapproved AI-originated publishing scope.
