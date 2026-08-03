# V2-029 Upload Plan Index Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver the narrow Phase 1 upload boundary for stock sheets, fresh-produce sheets, and product images, so clean, scoped upload references can safely enter parsing and publish review without becoming catalog or checkout authority.

**Architecture:** V2-029 extends V2-004's tenant/RLS, idempotency, audit, and worker primitives; V2-026's capability checks; and V2-050's route and generated-contract lifecycle. Its existing UploadStorage module remains the single storage seam while the production contract becomes provider-neutral self-hosted S3. The first pinned single-node release candidate uses SeaweedFS/OpenBao, authenticated exact-version variant-origin delivery through Nginx with shared body caching disabled, and encrypted independent-target backup without adding a generic file product, parallel auth/route stack, or V2-048 dependency.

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

Authority order is strict: `docs/specs/V2-029-upload-service.md` is normative for the current candidate; V2-004, V2-026, and V2-050 own their foundations; all historical, future-consumer, and provider-research documents are non-normative here.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 Phase 1 Stock Sheet, Fresh Produce Sheet, And Product Image Upload.
- Foundation dependencies read: V2-004, V2-026, V2-050, V2-032, workflow map, and the V2 foundation usage guide.
- Foundation owner for API/runtime/RLS: V2-004; extend `services/core/internal/db`, `internal/idempotency`, `internal/jobs`, and `internal/httpserver`.
- Foundation owner for auth/capability/audit: V2-026; use route capability metadata and existing authorization/audit enforcement without creating roles or middleware.
- Foundation owner for OpenAPI/generated clients: V2-050; use route records, OpenAPI generation, compatibility checks, and the existing TypeScript client only.
- Foundation owner for release evidence/gates: V2-001/V2-050 repo gates and production-readiness tooling.
- Forbidden/deferred scope: V2-048 is not a dependency. No live POS/ERP, local agent, Tally/ODBC, Frappe-family runtime, generic upload manager, public raw bucket, or customer-upload scope is allowed. The fixed **Deferred V2-066 lane** decision below is the sole current-plan authority for that future seam.
- Existing files/routes/gates extended: the V2-032 aggregate guardrail; V2-004 tenant, idempotency, audit, and worker helpers; V2-050 route records and contract gates.
- New foundation introduced: No. The storage and scanner interfaces are private to `internal/uploads` and serve exactly the three V2-029 kinds.

## Fixed Implementation Decisions

These values close underspecified implementation gaps without broadening the normative scope. Changing one requires a plan amendment, fresh tests, and review before implementation continues.

| Concern | Decision |
| --- | --- |
| Upload provider and network path | Private, versioned S3-compatible object storage through AWS SDK for Go v2 as the S3 protocol client; browser upload uses presigned POST. Production requires an explicit private HTTPS endpoint and addressing style. The approved design is the sole topology authority for operator-to-S3 direct private reachability and Nginx ingress boundaries. Server-side HEAD, version-pinned GET, processed-variant PUT/read, restore, and version-pinned delete are never presigned to clients. Provider acceptance is capability-based; SeaweedFS 4.29 is the first pinned open-source deployment. |
| Object security | Private bucket/policy, versioning, lifecycle cleanup, SSE-KMS backed by self-hosted OpenBao, least-privilege S3 service credentials delivered through deployment-owned Compose file secrets outside the checkout, no ACL/public raw access, no source-controlled credentials, verified TLS, monitoring, credential rotation, and fail-closed KMS/provider behavior. The S3 wire value remains `aws:kms`; AWS accounts, IAM, KMS ARNs, CloudFront, archived MinIO OSS, and deprecated Community KES are not production dependencies. |
| Variant delivery | Nginx 1.30.0 preserves the established `/variants/staging/<opaque-token>` `safe_public_ref` shape and proxies every current-candidate request over verified mTLS plus a dedicated fixed-scope service credential to the deepest Zapna origin. That module performs forced-scope state/guard checks, exact-version storage read, a full bounded content-type/length/SHA-256-verified spool, and safe response headers. Shared Nginx body caching, per-HIT authorization, purge/bypass, and cache-specific live evidence are deferred until measured origin load or an explicit latency SLO requires them; the initial candidate keeps caching disabled. Nginx has no S3 credentials and cannot address raw/finalized sheet objects. V2-033/V2-025/V2-024 DTOs remain unchanged. |
| Backup and restore | The approved design's **Backup And Restore** section is the sole recovery requirements contract, including independent target, credential separation, maintenance fencing, Postgres/OpenBao coverage, configured Phase 1 tenant/store/outlet enumeration, clean-room restore, exact authority verification, and re-sealing. Plan 13 owns implementation/report producers/verifier hooks; Plan 08 owns the live session/status. Platform-global discovery remains deferred until multi-store backup is approved. |
| V2-033 byte handle | V2-029 publishes one in-process safe sheet source method retaining the established `StockSheetReadiness` type name and returning the actual sheet kind plus a bounded exact-version stream that verifies size/SHA-256 at EOF/close. It reuses the forced-RLS readiness decision and `UploadStorage`; it exposes no storage authority and gives V2-033 no S3/provider dependency. V2-033 remains blocked from consuming `fresh_produce_sheet` until its separately owned compatibility plan lands. |
| Deferred V2-066 lane | The accepted V2-066 contract may later add registered-provider/generated-image materialization, source/lineage persistence, dedicated service authority, and orchestration. That delivery is production-disabled by default and belongs to a future V2-066 plan/PR after its own gates close. It must reuse V2-029 upload/storage/scan/variant/readiness modules and cannot become a dependency or completion claim for the current Plans 01–16 candidate. |
| Storage reference | A versioned AES-256-GCM server-only envelope containing a non-secret key ID. The length-delimited canonical AAD is domain-separated with `zapna.upload.storage-ref` and binds algorithm `AES-256-GCM`, envelope version, key ID, tenant, store, outlet, upload ID, kind, and phase. `phase=pending` contains provider, bucket, and opaque key but no object version; finalize decrypts with the exact row context and re-seals as `phase=finalized`, which requires the authoritative S3 version ID. A keyring has one encrypting primary plus retained decrypt-only keys for rotation; duplicate IDs or duplicate key-material aliases, unknown IDs, key-ID/algorithm/context/phase swaps, noncanonical encodings, tampering, or removed required keys fail closed. Inventory attributes a live envelope to a key ID only after successful authentication against its exact persisted context. V2-029 rotation means new writes/re-seals use the new primary while old keys remain decrypt-only until natural deletion/retention makes their authenticated live count zero; early rewrap/retirement is outside this scope and blocks readiness if operations require it. Neither form is selected by safe queries or included in logs, audit payloads, traces, events, idempotency bodies, or API schemas. |
| Sheet types and limit | `stock_sheet` and `fresh_produce_sheet` both use `text/csv` and `application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`; maximum `15_728_640` bytes. They retain distinct guard and idempotency scopes. |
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
| Emergency pause and rollback | Prevent new creation, finalization, processing-to-ready transitions, and public-variant publication. Existing ready stock-sheet and fresh-produce-sheet metadata/readiness remains readable unless the separate maintenance epoch or an incident-specific read pause is active. Existing published catalog, checkout, and orders remain under their owning specs. |
| Capability strings | Human routes use `upload.request`, `upload.finalize.request`, `upload.metadata_read`, and `upload.cancel`. Server/service identities use `upload.finalize`, `upload.ready_for_parse.read`, `upload.ready_image.read`, `upload.variant_origin.read`, one-time fixed-scope `upload.variant_origin.activate`, `upload.worker.process`, and maintenance-only `upload.backup`. Audited security operations retain `upload.quarantine_resolve`; attended disaster restore consumes the V2-026 protected action `v2_029_upload_disaster_restore` bound to the approved manifest/dry-run hash. Origin, activation, backup, and restore authority are private/non-HTTP and add no public API client surface. |
| Metadata object predicate | `tenant_upload_scope_or_exact_support_case`: a tenant member still requires the handler's exact tenant/store/outlet object scope. A server-classified cross-tenant support/security actor must supply the canonical `X-Zapna-Support-Case-ID` UUID lookup header and receive a request-local `ExactUploadSupportGrant` from the production resolver over the forced-RLS `upload_support_case_scope` binding. Binding requires a server-computed V2-026 canonical resource target hash for action `v2_029_upload_support_case_bind`, the case, tenant, and exact upload; store/outlet derive from the upload's composite lineage. The resolver later verifies the actor's active case-bound `upload.metadata_read`, approved/executed unexpired V2-026 case, active unexpired exact binding, and uniquely referenced bind approval remains `executed` with matching action/requester/case/tenant/hash before loading safe metadata under `db.WithTenant`; normal JWT/capability snapshots never synthesize this grant. Missing, spoofed, tenant-only, empty, revoked, wrong-object, or guessed cases return the existing hidden-object response. Cancellation rejects the case header and uses its stricter owner/uploader predicate, never this composite. |
| Support bind approval | Add `v2_029_upload_support_case_bind` through the canonical V2-026 action registry: owner V2-029, `upload.metadata_read`, platform member, `staff_strong_plus_two_person`, 120 seconds, resource target, two-person required, exact non-HTTP operation `CLI upload-access-provision bind`, canonical registry audit `auth.step_up.consumed`, row registry version 1. Seed disabled/shadow, regenerate Go/TypeScript metadata, and activate only through production provisioning. Binding atomically consumes the matching approved request `approved -> executed` through the V2-026 primitive while writing the distinct bounded domain audit `upload.support_case_bind_authorized` with the durable binding; rollback leaves it approved, while committed retry is idempotent and an executed request cannot bind again or rebind after revocation. |
| Problem semantics | Register all ten upload codes centrally as `status/retryable`: kind `422/false`, content type `415/false`, size `413/false`, checksum `422/false`, not finalized `409/true`, scan pending `409/true`, quarantined `409/false`, deleted `404/false`, wrong scope `404/false`, feature disabled `503/true`. Unknown upload codes must still fail to `system.internal`; routes/OpenAPI must prove every declared upload code resolves to its registered status. |
| Route namespaces | Add canonical `/v1/uploads` with surface `uploads`; reconcile the already-shared `/v1/internal` namespace with surface `internal` without claiming it as V2-029 product ownership. Plan 16 extends the accepted seven public/internal records with exactly one public fresh-produce create record; Plan 12's separate private `variant-origin` route remains the exact-version delivery boundary. No cache-authorization route is used or required. Private routes never enter storefront generation. |
| Contract artifacts | Preserve V2-050's `core.v1*.json` compatibility aliases as exact storefront aliases. Add a separate full runtime contract/baseline for server and internal-route reconciliation, then derive the storefront artifact and the one existing TypeScript client by a deterministic visibility filter. This is an explicit V2-050 client-boundary amendment and must pass V2-024, V2-029, and V2-050 gates. |
| Fresh live evidence | Plan 16 additively extends the existing `upload-provider-contract` report with `fresh_csv_create_finalize_ready_source`, `fresh_xlsx_create_finalize_ready_source`, `fresh_guard_isolation`, and `fresh_idempotency_scope_isolation`, and `upload-rollback` with `fresh_create_blocked`, `fresh_finalize_blocked`, `fresh_processing_blocked`, and `fresh_readiness_preserved`. Plan 08 remains the sole live-session/status owner. The six Plan 13 modes and exact artifact inventory do not change. |
| Frozen review scope | Plan 08 runs live evidence at clean verified implementation `V0`, then creates one allowlisted evidence/status commit `S0` with `parent(S0)=V0`. Plan 09 records fetched PR-target tip `T0`, requires `T0` to be an ancestor of `S0`, and requires trusted merge-base `B0=T0`. If the fetched target advanced, incorporate it first, choose a new clean `V0`, rerun affected verification and any runtime evidence invalidated by the changed candidate, create a new `S0`, and only then execute this plan's one frozen full pre-review block. The candidate manifest binds `V0` and hashes the complete external artifact set. The atomic packet/ledger workflow inventories `T0..S0` and binds `T0`, `B0=T0`, `V0`, `S0`, the artifact-root hash, and completed ledger hash. Target drift, merge conflict, non-ancestor target, omitted paths, dirty non-output deltas, changed lineage, or `parent(S0)!=V0` invalidates review. The independent verdict additionally binds packet, ledger, and pre-review-output hashes. |
| Frozen evidence hash policy | Closed frozen-evidence schemas allow only Git SHAs and the named candidate-manifest, artifact, packet, ledger, verdict, evaluation, and pre-review SHA-256 integrity fields. User/request/actor/upload/object/storage-authority identifiers, arbitrary hashes, and other high-cardinality values are rejected. |
| Idempotent create replay | Reuse V2-004 `idempotency_record.resource_type/resource_id` with handler-managed `resource_refresh`. Atomically create one upload, required audit, and resource-bound completion. Never persist the presigned response; exact replay re-mints credentials for the same transfer-eligible upload. |

## Mandatory Completion And Review Protocol

- [ ] Every implementation slice uses `verification-before-completion` and records each command, exit code, summary, and artifact path.
- [ ] Before dispatching, reviewing, or closing every slice, read and apply `docs/agent-guides/model-orchestration.md`; record the two-field verdict required by the `zapna-slice-review-verdict` skill. GPT-5.6 owns implementation, Luna owns forensic review, and Terra owns architecture/source authority plus the independent readiness decision. A reviewer never approves its own implementation.
- [x] Plan 01 established the original V2-029 delivery worktree and PR #3. PR #3 merged to `main` at `ab7847b5c0e9926d768c8d34a4aea689a4a452af`; remaining Plans 12, 13, 08, and 09 continue from that merge on the isolated `codex/v2-029-completion` follow-up branch and one new draft PR.
- [ ] A failed prerequisite, missing Postgres service, missing scanner configuration, unavailable object store, or missing independent approval is recorded as `blocked`, with the exact dependency named.
- [ ] V2-029 guards are upload-domain policy with the defaults in the spec. They do not use V2-048 rollout, experiment, SDK, or kill-switch surfaces.
- [ ] Guards never bypass RLS, tenant/store/outlet matching, capability checks, idempotency, audit, checksum verification, scan-clean requirements, or quarantine.
- [ ] Independent reviewers use the declared scope and return `APPROVE_PRODUCTION_READY` or `BLOCK_NOT_PRODUCTION_READY`; a conditional verdict is a block.
- [ ] Implementation slices 01–08 and amendment/compatibility slices 10–16 are marked complete only after their task and acceptance boxes have fresh evidence, required tests exit zero, independent Luna review (or the documented `codex-auto-review` fallback when Luna is unavailable) has no unresolved slice-owned blocking or material finding, Terra has adjudicated architecture/source-authority findings, and the evidence file records `slice_scope_verdict: APPROVE_SLICE_SCOPE`. The original delivery workflow also required a pushed follow-up draft-PR branch; the current autonomous queue explicitly forbids push/PR actions, so exact local commit ancestry plus the clean integration worktree is the governing immutable handoff for this execution. Plans 12–16 may become implementation-complete/review-clean before the consolidated Plan 08 release-candidate run, but their final live-evidence boxes stay unchecked until that one run passes.
- [ ] Plan 09's review procedure may record `slice_scope_verdict: APPROVE_SLICE_SCOPE` with `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` when the independent review is complete but identifies inherited, external-evidence, or production blockers. Those blockers stay explicit, the production-ready row stays unchecked, and the PR stays draft; only a flaw in the review procedure itself blocks Plan 09 slice scope.
- [ ] Every slice evidence file records both verdict-contract fields. Plans 01–08 and 10–16 must retain `production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY`; Plan 09 alone may record `APPROVE_PRODUCTION_READY` after full evidence. A command that cannot run remains unchecked and records its exact blocker.
- [ ] Verifier-scope invariant: while implementing a slice, map every owned `.go` file to its package and run focused tests for every affected package. Run affected-package gates at the slice boundary. Plan 00 defines the frozen pre-review boundary; Plan 09 executes its `go test ./... -count=1`, `repo:test:unit`, and other full repository gates exactly once. Plans 12, 13, and 08 do not run them, and Plan 09 does not repeat them. Required DB/provider integration tests must fail explicitly when their environment is absent; a skipped integration test is not completion evidence.

## Optimized Verification Cadence

This cadence applies to all remaining work and implements the speed rules in
`docs/agent-guides/model-orchestration.md` without weakening production
readiness:

- [ ] Plans 12–16 use focused tests while code changes and affected-package
  gates at their implementation/review checkpoints. They do not start a clean
  Docker release-candidate stack merely to duplicate the final evidence run.
- [ ] Plan 12 replaces the duplicate combined-plus-individual provider runs with
  one structured JSON integration run. Each normal-state provider test runs once
  and emits its own parsed machine-readable proof; each stateful KMS/slow-drain
  test runs once under its required fault state. The already-running pinned
  SeaweedFS image is inspected instead of rebuilt by the capability command.
- [ ] Plan 08 owns one clean consolidated release-candidate session after Plans
  12–16 are implementation-complete and review-clean. It uses base Compose
  plus deployment-owned external secrets, never the test override or generated
  synthetic fixtures. The session covers provider/KMS, authenticated
  exact-version variant-origin delivery with shared caching disabled,
  independent backup, clean-room restore, six current smoke modes including the
  closed fresh scenarios above, cleanup, and secret-free artifact verification.
- [ ] The consolidated session writes only to one new external artifact root and
  binds it to `verified_implementation_sha=V0`. Plan 00 defines, and Plan 09
  executes once, the validation/hash-binding boundary for that immutable root;
  neither starts Docker or repeats provider, KMS, origin, backup, restore, or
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
- [ ] Before starting each remaining implementation plan, confirm the chosen V2-029 completion worktree is on the follow-up PR head branch and that the PR is still open and targets `main`.
- [ ] After each remaining implementation checkpoint passes scoped verification, commit only its owned files and push the same follow-up draft PR branch.
- [ ] Plan 09 records independent review on the follow-up PR. Convert it from
  draft to ready only after an `APPROVE_PRODUCTION_READY` verdict, zero final
  evaluation, retained exact-S2 validation, the status-only `S3`, and exact-S3
  validation all succeed. A verdict alone is insufficient; otherwise keep the PR
  draft with exact blockers.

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
- [x] Complete `V2-029-12-authenticated-variant-cache.md`; sealed exact-version authority, the private no-cache origin, focused evidence, and the independent review/repair loop are complete. Plan 08 still owns live-origin evidence.
- [x] Complete the implementation-owned work in `V2-029-13-backup-restore-operations-evidence.md`; the recovery commands, report producers, verifier hooks, focused cloud evidence, and independent review/repair loop are complete. Plan 08 still owns the independent-target and clean-room live evidence.
- [x] Before Plan 14, require the separately owned V2-004 idempotency retry/restart and stored-response-digest follow-up to be reviewed, merged, and present in the assigned V2-029 implementation base. Rebase on that accepted head and rerun the Plan 14 baseline; do not implement or bypass the missing V2-004 contract here.
- [x] Execute `V2-029-14-fresh-produce-product-compatibility.md` next. It adds the distinct product-owned kind, policy, guard, idempotency scope, scanner/worker/readiness, safe-source, recovery, and focused-test behavior by extending the existing `internal/uploads` authority only.
- [x] Execute `V2-029-15-fresh-produce-persistence-compatibility.md` after Plan 14 is implementation-complete and review-clean. It widens only the canonical persistence constraints and sheet-query predicates, regenerates sqlc, and proves forced-RLS/fencing behavior.
- [x] Execute `V2-029-16-fresh-produce-contract-runtime-integration.md` after Plan 15 is implementation-complete and review-clean. It serially integrates the one new public route, shared OpenAPI/generated-client/runtime/job/observability/recovery allowlists, and compatibility gates without creating another upload authority.
- [ ] Resume `V2-029-08-observability-privacy-rollback-evidence.md` after Plans 12–16 are implementation-complete/review-clean. Plan 08 executes the single consolidated Docker release-candidate run and alone records the remaining live-evidence status for Plans 12–16 and 08.
- [ ] Execute `V2-029-09-independent-production-readiness-review.md` only after every preceding plan has fresh evidence and no material review finding remains.

## Ownership Boundaries

- Plan 01 owns the V2-032 aggregate gate and its tests, plus creation of the single V2-029 delivery draft PR.
- Plan 02 owns migrations, sqlc queries, generated DB code, DB integration tests, DB-gate assertions, and the additive `/v1/uploads` plus shared `/v1/internal` namespace persistence/runtime entries.
- Plan 03 owns `services/core/internal/uploads` pure domain policy and its unit tests.
- Plan 04 owns the original public upload transfer handlers and route wiring; Plan 16 owns only the additive fresh create integration.
- Plan 05 owns the original scanner, sheet-safety, image-processing, and worker files; Plan 14 owns only the additive fresh product behavior in those files.
- Plan 06 owns the original internal readiness handlers and V2-033/V2-025/V2-024-safe DTO boundary; Plan 14 extends the product behavior and Plan 16 widens only the shared safe contract enum.
- Plan 07 owns the original V2-029 API-gate dispatch/route-root recognition, route/namespace parity, contract snapshots, and generated client output; Plan 16 serially owns the additive fresh route/contract generation and must regenerate once after Plans 14–15.
- Plan 08 owns upload observability/privacy/rollback evidence, the one consolidated live release-candidate session, and live-evidence status for Plans 08 and 12–16.
- Plan 09 owns independent review, evaluate, exact-SHA validation, readiness verdict, and PR artifact procedure.
- Plan 10 owns provider-neutral S3 configuration, endpoint/addressing/KMS policy, the original V2-033 safe stock-sheet byte handle, and provider-transparency regression gates; Plan 14 additively widens that existing source behavior without adding an interface.
- Plan 11 owns the pinned SeaweedFS/OpenBao topology, external-secret/TLS policy, and real S3/KMS capability evidence.
- Plan 12 owns sealed variant version authority, exact-version reads, the deep forced-scope bounded-spool origin, private mTLS route, and current no-cache delivery boundary. Shared caching is disabled and unused; future measured-load/SLO work may decide whether to reuse or recreate a seam.
- Plan 13 owns backup/restore implementation, recovery report producers, shared artifact-verifier hooks, recovery runbook inputs, and focused `plan-13-verification.md` evidence only.
- Plan 14 owns the product-module `fresh_produce_sheet` behavior under `services/core/internal/uploads` and its focused tests; it does not own persistence, shared route/runtime registration, OpenAPI, or generated clients.
- Plan 15 owns additive migration, canonical SQL predicates, sqlc output, DB integration tests, and DB-gate assertions for the third kind; it does not own product policy or shared HTTP/contracts/runtime.
- Plan 16 owns the serialized shared route/OpenAPI/generated-client/runtime/job/observability/recovery integration and compatibility gates for the already-implemented third kind; it must reuse the existing upload authority.

The execution is deliberately serial where files overlap. `postgres_store.go`, route records, the HTTP server, runtime composition, and repo gates may be touched by more than one slice; each later slice must build on the pushed earlier slice and stage only its own delta. No two editing agents may modify an overlapping file concurrently.

## Spec Coverage Matrix

| V2-029 area | Owning plan |
| --- | --- |
| Known V2-032 guardrail baseline failure | `V2-029-01-v2-032-negative-test-guardrail-repair.md` |
| Core data model, object/variant state persistence, RLS, scoped queries | `V2-029-02-upload-schema-rls-queries.md` |
| Kinds, stable problem codes, state machine, capabilities, domain guards | `V2-029-03-upload-domain-policy-capabilities.md` |
| Signed creation, object finalization, metadata read, cancellation | `V2-029-04-signed-upload-create-finalize-apis.md` |
| Malware result, sheet safety checks, image metadata stripping, variants, workers | `V2-029-05-scan-image-processing-workers.md` |
| Clean sheet and image readiness handoff | `V2-029-06-safe-readiness-consumer-contracts.md`, extended for the fresh kind by Plans 14 and 16 |
| Route metadata, OpenAPI, generated TypeScript client, contract compatibility | `V2-029-07-openapi-generated-client-contract-gates.md` |
| Metrics, logs, privacy, emergency pause, recovery, rollback, evidence | `V2-029-08-observability-privacy-rollback-evidence.md` |
| Definition of Done and independent production-readiness verdict | `V2-029-09-independent-production-readiness-review.md` |
| Provider-neutral HTTPS S3 adapter and unchanged consumer contracts | `V2-029-10-provider-neutral-s3-contract.md` |
| Pinned SeaweedFS/OpenBao single-node release-candidate stack | `V2-029-11-seaweedfs-openbao-release-candidate.md` |
| Exact-version authenticated variant origin and current no-cache delivery | `V2-029-12-authenticated-variant-cache.md` |
| Independent S3 backup, restore/re-seal, report producers, verifier hooks, and focused recovery evidence | `V2-029-13-backup-restore-operations-evidence.md` |
| Product-owned fresh-produce kind, guard/idempotency isolation, sheet pipeline, readiness, and safe-source behavior | `V2-029-14-fresh-produce-product-compatibility.md` |
| Fresh-produce persistence constraints, sheet query eligibility, sqlc output, forced-RLS and fencing evidence | `V2-029-15-fresh-produce-persistence-compatibility.md` |
| Fresh-produce public route, OpenAPI/generated client, shared runtime/job/observability/recovery integration | `V2-029-16-fresh-produce-contract-runtime-integration.md` |
| Future image sourcing/generation seam | See the fixed **Deferred V2-066 lane** decision; excluded from the current Plan 09 candidate and Definition of Done |

## Current Delivery Status

See **Slice Evidence And Status Ledger** for current delivery status.

## Slice Evidence And Status Ledger

Each slice's `docs/release/production-readiness/v2-029/plan-XX-verification.md`
holds its detailed procedure evidence, and each slice plan may update only its
own task and live-evidence boxes. This table is the sole cross-plan aggregate
authority for status, implementation/status commits, evidence pointers, review
state, and residual blockers. **Execution Order** remains immutable.

| Slice | Status | Implementation commit | Evidence | Review | Residual blocker |
| --- | --- | --- | --- | --- | --- |
| 01 | Complete | `ab3304b909c6a6aef173125594749cccb957c421` plus status commit `3bb758a` | `docs/release/production-readiness/v2-029/plan-01-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 02 | Complete | `cae44ad231a47942ebdf2fed7e54fdab548cf118` through `25bb1b972b6ef905e764b9437c58740d60b2d199`; evidence/status `ff4a1a9450543278833ba8ae921e0479ebfd4aa1` | `docs/release/production-readiness/v2-029/plan-02-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 03 | Complete | `cd949d59b2bae4f127cfe0de13cc02527047d8da`; evidence/status `063ed777a7b5c5ebd227ba9cfd51b12819748e0d` | `docs/release/production-readiness/v2-029/plan-03-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 04 | Complete | `51385dada452a517ef3849a5227d2d197e1454e6`; evidence/status `4624a64721d27e9a767a786cf73c5f2485120bee` | `docs/release/production-readiness/v2-029/plan-04-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 05 | Complete | `6725d68a76f84e7f8eebf1ce73bdc54ed935d07b`; evidence/status `4cad404f64e07d37bac6170fe1208f74ad20514a` | `docs/release/production-readiness/v2-029/plan-05-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 06 | Complete | `76d13c824de6d134f81771d62e2c4be3ab2603ab` through `208161bda3c2e07351f449e77bb5d8968b19b47c`; evidence/status `b7da21ce1761f7ac8da696d2d47a1b8ad3820f9b` | `docs/release/production-readiness/v2-029/plan-06-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 07 | Complete | Phase A `0f6132a8c8a6a8266bf34162f6ef544eee834f71`; Phase B `23f4cfbb8770e6350506a924b4c3399ed4f99fe6` through `377204d10a3ca8d4d21909499b736f7367953c6f`; evidence/status `b2b7f30ab56a1a7ec984eba254008cf6e2b2dac2` | `docs/release/production-readiness/v2-029/plan-07-verification.md` | `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in slice scope |
| 08 | Source/synthetic implementation review-clean; production live evidence pending | `f321fe8` through `86d0e4e`; completion working tree based on `1fe451f4`; prior evidence/status `b77fbab` | `docs/release/production-readiness/v2-029/plan-08-verification.md` | Fresh Luna/Terra loop clean; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Externally owned deployment secrets, attended ceremonies, private reachability, independent backup authority, and the one consolidated production session |
| 09 | Blocked before freeze | — | `docs/release/production-readiness/v2-029/plan-09-verification.md` | `BLOCK_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 live evidence and canonical `S0` are absent; GitHub Actions billing and the protected independent-review environment also block trusted CI |
| 10 | Complete | `11588ea` through `4fc57c5`; Task 6 authority/evidence `677d3c5a21b8e1ef71956e4846580fc24588bdaa`; Plan 11 live proof `f8e9f55759e0b4883dae699b78bda921ebfb1250` | `docs/release/production-readiness/v2-029/plan-10-verification.md`; live proof reconciled in `plan-11-verification.md` | Terra `SPEC_COMPLIANT` + `APPROVE_SLICE_SCOPE`; Luna `QUALITY_APPROVED` + `APPROVE_SLICE_SCOPE`; no confirmed P0-P2 finding | None in Plan 10 slice scope; Plan 08 production evidence and Plan 09 verdict remain externally blocked |
| 11 | Complete | Tasks 1-2 `adbea301e163b806a883be97742ee9eb0e1c00c1` + status `b7db2b4f3556d2592d39f1cf3104af047210b204`; Task 3 `d57aedefc9b2b3b8e2155a2b4927cd1421d41a10` + status `e35d6639456dfb2c67bf09cea4ab17c1b729f107`; Task 4 `f8e9f55759e0b4883dae699b78bda921ebfb1250` + status/base `5a582b1dc56540bdec458fbd2409c14f2234c3b5`; Task 5 source `3b16045f1f30174492f18b9876440c7a520111d8`, immutable binding `5a582b1dc56540bdec458fbd2409c14f2234c3b5..3b16045f1f30174492f18b9876440c7a520111d8`, status/evidence `62043c0d869b2726815bb606db5edc784cd327f4` | `docs/release/production-readiness/v2-029/plan-11-verification.md`; historical Task 5 verification/reviews ran against the parent plus working diff before source materialization | Luna `LUNA_REVIEW_CLEAN`; Terra no P0-P2; both `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | None in Plan 11 slice scope; Plan 08 production evidence and Plan 09 verdict remain externally blocked |
| 12 | Implementation complete; live evidence pending | Tasks 1-5 as recorded in the slice plan; Task 6 verified implementation `36a5cd581541e6c0899d015765a617e05f2d669a` | `docs/release/production-readiness/v2-029/plan-12-verification.md` | Luna/Terra review/repair loop clean; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 owns the one production-shaped live-origin session |
| 13 | Implementation complete; live evidence pending | Reviewed implementation `481ed88e1acd0799f3e4b9706b888cc4ef139e20`; focused evidence/status through `1fe451f4d3dcdfcf4f58a65f27ebd54903b558c8` | `docs/release/production-readiness/v2-029/plan-13-verification.md` | Luna/Terra review/repair loop clean; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 owns the independent-target, attended clean-room restore, exact artifact inventory, and live status |
| 14 | Implementation complete; live evidence pending | `e825974` through `d940920` | `docs/release/production-readiness/v2-029/plan-14-verification.md` | Independent implementation review/repair loop clean; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 owns the one consolidated fresh-produce live session |
| 15 | Implementation complete; live evidence pending | `2d08976` through `10d7f15` after V2-004 migration-authority prerequisite `6f59b17` | `docs/release/production-readiness/v2-029/plan-15-verification.md` | Independent implementation review/repair loop clean; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 owns the one consolidated persistence/live-recovery session |
| 16 | Implementation and independent review complete; live evidence pending | `f3c26b8` through reviewed head `6e4d26e`; focused repair `6c27e72`; status `100a7cb`; evidence repairs through final reviewed head `86fcc8c7566656b38a8d3f8f0e22587b52f55972` | `docs/release/production-readiness/v2-029/plan-16-verification.md` | Mendel `codex-auto-review` fallback and Rawls Terra xhigh reviewed exact `86fcc8c`; no P0-P3 slice-owned findings; `APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY` | Plan 08 owns consolidated staging evidence; Plan 09 owns the final production-readiness decision |
| 17 | Planned; independent review pending | — | Live disposable synthetic proof is owned by this slice | Pending Luna-max review | V2-029 Core lacks delivery of the already-required V2-024/V2-033 cursor secret |

## Pre-Review Verification For The Plan Set

This is the sole pre-review command block. Plan 09 executes it exactly once at a
clean frozen `S0`. If the fetched target advanced or is not an ancestor, stop:
incorporate that target first through the normal branch workflow, choose a new
clean `V0`, rerun affected verification and any invalidated Plan 08 evidence,
create a new `S0`, and only then restart this block. No `S0`-bound verification
is required before that `S0` exists.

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

## Post-Review Authority

Plan 09 is the sole authority for independent review, trusted producer artifact
verification, final evaluate/validate commands, exact-SHA `S1`/`S2`/`S3`
lineage, readiness verdict, and PR draft/ready behavior. This plan intentionally
contains no duplicate post-review command block.

## Acceptance Criteria

- [ ] Exactly `stock_sheet`, `fresh_produce_sheet`, and `product_image` exist as Phase 1 upload kinds.
- [ ] Every operational record and query is tenant/store/outlet scoped and protected by forced RLS.
- [ ] Raw object keys and signed transfer material are never persisted or logged; signed material appears only in the immediate authorized `no-store` creation response and is re-minted, not replayed from storage.
- [ ] Storage-reference ciphertext authenticates domain, algorithm, envelope version, key ID, and exact row/kind/phase context; inventory counts only authenticated envelopes, and the explicit primary/decrypt-only rotation lifecycle cannot retire a live key.
- [ ] Finalize derives type from bounded complete version-pinned bytes; client HEAD metadata, filenames, structural truncation, conflicting lengths, alternate containers, spoofed signatures, trailing data, and polyglots cannot reach scan enqueue.
- [ ] V2-029 exposes only finalized clean stock-sheet or fresh-produce-sheet metadata/source bytes through the existing safe sheet seam; V2-033 fresh-kind parsing remains blocked until its separately reviewed compatibility plan lands. V2-025/V2-024 receive only finalized clean image variants and safe metadata.
- [ ] Failed, cancelled, quarantined, deleted, scan-pending, and wrong-scope uploads fail closed.
- [ ] Stale, missing, malformed, or more-than-5-minute future-skewed ClamAV signature metadata can never produce `clean`; work remains non-ready and follows the fenced retry path.
- [ ] All ten upload problems resolve through the central taxonomy, and support metadata access requires the canonical registered/single-use bind approval, durable exact case/upload binding, canonical lookup header, production resolver, and request-local grant rather than broad cross-tenant membership.
- [ ] New upload actions default off; emergency pause/rollback prevent creation, finalization, processing-to-ready transitions, and public-variant publication while preserving existing ready stock-sheet and fresh-produce-sheet metadata/readiness unless maintenance or an incident-specific read pause is active.
- [ ] Processed variants use the authenticated exact-version bounded-spool origin with shared body caching disabled for the current one-supermarket candidate.
- [ ] The plan set adds no generic file manager, customer file submission, external stock authority, provider/generated materialization route, or unapproved AI-originated publishing scope.
