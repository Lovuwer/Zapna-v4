# V2-029 Authenticated Variant-Origin Delivery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development`
> (recommended) or `executing-plans` to implement this plan task-by-task. Steps
> use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serve only clean processed product-image variants through the deepest
exact-version Zapna origin. The tenant-isolated, one-store-per-tenant candidate keeps shared
body caching disabled and preserves the existing downstream readiness DTOs.

**Architecture:** The existing `UploadStorage` module owns version-pinned
processed-variant reads. A sealed variant storage reference plus canonical
opaque lookup token binds the exact immutable object authority. One deep
variant-origin module performs forced-scope state/guard checks, opens the exact
version, fully verifies a bounded spool, and only then emits safe response
metadata and bytes. Nginx is the only Internet-public ingress and reaches that
origin over verified mTLS plus a dedicated fixed-scope service credential; it
never receives S3 credentials or object keys and uses `proxy_cache off` for the
current candidate.

**Tech Stack:** Go 1.26.4, Postgres 16.8 forced RLS, sqlc, Huma/chi, Nginx
1.30.0 stable, Docker Compose, and the existing V2-004/V2-026/V2-050
foundations.

## Status And Scope Amendment

Tasks 1-4 completed the sealed exact-version authority, read path, deep origin,
and private mTLS route. Task 5 completed historical Nginx boundary/cache work in
commits `42a8e4c`, `1ac848b`, and `d05d6ef`. Task 6 owns the current-candidate
no-cache rendering/direct-proxy reconciliation, focused review, and handoff to
Plan 08.

Shared Nginx body caching and every cache authorization, fill/reuse, purge,
bypass, persistence, and live-evidence path must be disabled and unused for the
current candidate. Future measured-load or explicit latency-SLO work may decide
whether to reuse or recreate a cache seam under a separate amendment.

## Source Inputs And Authority

- Normative behavior: `docs/specs/V2-029-upload-service.md`.
- Topology and recovery invariants:
  `docs/superpowers/specs/2026-07-13-v2-029-provider-neutral-self-hosted-storage-design.md`.
- Provider contract: Plan 10. Release-candidate topology: Plan 11.
- Release evidence/status: Plan 08. Frozen review/evaluation: Plan 09.
- Prerequisite: Plans 10 and 11 complete and review-clean.

Plan 12 owns the deepest processed-variant delivery path: sealed version
authority, exact-version read, forced-RLS/fixed-scope decision, full bounded
spool verification, private route, mTLS/service authentication, and safe
response headers. It does not own shared caching for the current candidate.

## Consumer Compatibility Invariants

- V2-033 is unaffected because this path serves product-image variants only.
- V2-025/V2-024 continue receiving the existing `safe_public_ref`, dimensions,
  and variant name. No signed URL, origin credential, storage reference,
  provider version, cache header, or object key enters their DTOs.
- Raw uploads and finalized stock sheets never enter variant delivery.
- The established `/variants/staging/<64-lowercase-hex>` path remains unchanged.
- The current candidate routes every request through the body origin, which
  performs the complete live decision itself; no cache authorization path is
  used.

## Foundation Usage Evidence

- API/runtime/RLS owner: V2-004; reuse its transaction/session/RLS and
  internal-listener patterns.
- Auth/capability/audit owner: V2-026; use the existing server-service registry
  and no parallel role or authentication path.
- OpenAPI/generated-client owner: V2-050; keep private routes out of storefront
  generation and preserve existing consumer DTOs.
- Release evidence owner: Plan 08. Independent review owner: Plan 09.
- New foundation introduced: No.

## Owned Implementation Surfaces

- Variant authority and storage: the additive variant-reference migration,
  `services/core/internal/uploads/{storage,storage_ref,variant_storage_ref,storage_s3}.go`,
  worker persistence, sqlc queries/generated code, and their tests.
- Deep delivery: `variant_origin.go`, `verified_variant_spool.go`, private
  handlers, activation service/CLI, and their unit/integration tests.
- Private boundary: service-auth and transport-TLS helpers, core dual-listener
  composition, private route registry/API gates, Nginx configuration, Compose,
  and focused RC harness tests.
- Focused evidence only:
  `docs/release/production-readiness/v2-029/plan-12-verification.md`.
  Plan 08 alone records the consolidated live session and Plan 12 live-evidence
  status; Plan 00's ledger is the mutable cross-plan status authority.

## Mandatory Worker Skills

- [x] Use `using-git-worktrees`, `test-driven-development`,
  `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`,
  `verification-before-completion`, and `requesting-code-review`.
- [x] Apply `docs/agent-guides/model-orchestration.md` and
  `zapna-slice-review-verdict`; Luna reviews storage/RLS/TLS/failure behavior and
  Terra adjudicates module/interface/source authority.

## Tasks

### Task 1: Persist Version-Pinned Sealed Variant Authority

- [x] Add the internal sealed variant reference and canonical opaque token under
  forced RLS; neither is selected by safe/public queries.
- [x] Bind tenant/store/outlet/upload/variant/hash/public-ref/token and the exact
  provider version through the existing authenticated envelope primitive.
- [x] Require new worker writes to persist public ref, opaque ref, and sealed
  exact-version authority atomically.
- [x] Provide the fixed-scope offline activation service/CLI for eligible legacy
  rows while workers, readiness, and public-variant publication are disabled.
  Missing, changed, ambiguous, or unverifiable objects fail closed.
- [x] Preserve optimistic null predicates, advisory exclusion, idempotent retry,
  revocation/post-use denial, and no long-running-core activation authority.
- [x] Commits: `6791525`, `97a9c38`, `045f5fa`.

### Task 2: Add Exact-Version Processed-Variant Reads

- [x] Reuse the Task 1 sealed context; do not add another encryption or public-ref
  parser.
- [x] Open only the authenticated `VersionId`, bound the read, and reject version,
  metadata, type, size, checksum, ETag, context, or close-result drift.
- [x] Keep the storage result internal; HTTP cannot emit bytes before Task 3's
  verified spool completes.
- [x] Commits: `6887fb2`, `3c9d38f`.

### Task 3: Implement The Deep Variant-Origin Decision

- [x] Accept only the persisted 64-character lowercase opaque token.
- [x] Resolve inside the authenticated tenant/store/outlet scope
  using the existing scoped service identity and `db.WithTenant`; do not accept
  client tenant headers, use BYPASSRLS/SECURITY DEFINER, or add a global locator.
- [x] In one deep module, require product-image kind, scan clean, processing
  complete, non-failed/non-cancelled/non-quarantined/non-deleted state, enabled
  public-variant policy, authenticated sealed authority, and successful bounded
  audit.
- [x] Open the exact provider version, fully spool to a bounded isolated file or
  equivalent, recompute exact length/SHA-256, verify content type and sealed
  context, rewind, and only then return a body. Cleanup is mandatory on every
  success, disconnect, and failure path.
- [x] Return safe `Content-Type`, `Content-Length`, `ETag`, and conservative
  response headers; all errors are generic and `no-store`.
- [x] Expose the deepest origin policy hook that Plan 13 later binds to the
  maintenance epoch. Plan 13 owns that binding and proof; it is not a
  prerequisite for Plan 12 implementation-complete/review-clean status.
- [x] Commits: `25fa447`, `138d86c`.

### Task 4: Expose The Private Authenticated Origin

- [x] Register the private body route with `upload.variant_origin.read`, a
  server-service identity, fixed scope, no client tenant headers, no storefront
  generation, and no public-listener exposure.
- [x] Require the private listener to verify TLS and the exact Nginx client SAN,
  use the repository-approved TLS minimum, and fail startup for missing, weak,
  expired, or untrusted material.
- [x] Use a dedicated rotatable origin credential distinct from readiness,
  diagnostics, admin, catalog, and finalizer identities.
- [x] Construct shared services/workers once across coordinated public/private
  listeners; startup and shutdown are atomic and private routes remain absent
  from the public listener.
- [x] Keep the current serving procedure and release evidence on the private
  body-origin route only; no cache authorization route participates.
- [x] Commits: `14dc376`, `84ee03d`.

### Task 5: Complete The Nginx Boundary (Historical)

- [x] Established Nginx as the only Internet-public TLS ingress, with no route or
  credential capable of reaching SeaweedFS directly.
- [x] Established exact `safe_public_ref` routing, query rejection, header
  stripping, mTLS verification, exact internal API version, dedicated origin
  credential, bounded proxy behavior, and raw/finalized-path denial.
- [x] Completed the historical cache work in commits `42a8e4c`, `1ac848b`, and
  `d05d6ef`; current-candidate requirements do not depend on preserving it.

### Task 6: Reconcile The Candidate And Prepare Consolidated Evidence

The partial capability-harness repair remains authoritative and must be
preserved:

- Built and Compose-materialized Seaweed image identities may differ, but exact
  OCI labels and identical `/usr/bin/weed` SHA-256 bind them.
- One shared runtime-proof helper rechecks the exact container, running image,
  labels, and binary after normal, KMS-recovery, and slow-drain evidence.
- Synthetic stack reports bind the original base/merged Compose SHA-256 values
  and bounded fixture authority; failure/rollback reports do not claim success
  bindings.
- Docker/Compose receives only a randomized private clone of the validated
  process-retained configuration, removed on success and failure.
- The synthetic adapter revalidates original Compose hashes and fixture/secret
  authority immediately before and after each capability command. Release
  adapters omit synthetic-only fixture guards.
- KMS recovery verification runs after the finally-style unpause attempt,
  including outage or unpause failure.
- V2-001's dated audit-only compatibility amendment remains the sole pnpm 11
  authority; all non-audit work stays on pnpm 10.12.1.

- [x] For the current candidate, render and verify `proxy_cache off` and direct
  proxying to the Task 3 body origin. Disable and leave unused every
  authorization subrequest, shared-cache fill/reuse path, cache key/lock/TTL,
  purge, bypass, and persistent cache volume. The internal authorize-only route
  remains temporarily as an unused deprecated V2-050 compatibility route until
  its lifecycle can advance; Nginx has no path to call it.
- [x] Replace duplicate combined-plus-individual provider executions with one
  structured JSON normal-state run and one execution per required fault state;
  derive machine-readable proofs from those streams and inspect the already
  running pinned SeaweedFS image rather than rebuilding it.
- [x] Reconcile Nginx, Compose, RC harness, artifact schema, and focused tests to
  the current no-cache candidate. The retained live artifact must prove private
  mTLS/service authentication, fixed-scope forced RLS, current state/guard
  denial, exact-version storage read, full bounded type/length/hash verification,
  safe headers, caching disabled, and no raw-object exposure. It must not require
  any shared-cache live artifact.
- [x] Prove ready-for-parse and ready-image schemas are unchanged,
  `safe_public_ref` remains opaque, no private origin route enters the storefront
  client, and no V2-033 source change or public raw storage is introduced.
- [x] Run focused capability/origin/TLS/Compose plus affected Go, DB, API,
  security, observability, and diff gates only. Do not start the clean final
  stack or run Plan 00's full suite; Plan 08 owns the one live session and Plan
  09 executes Plan 00's sole frozen pre-review block once.
- [x] Record detailed commands, exits, reviewed SHA, reviews, and blockers only in
  `plan-12-verification.md`; Plan 00's ledger keeps the mutable status/commit
  summary.
- [x] Obtain fresh independent Luna and Terra review, repair confirmed material
  findings test-first, and rerun affected gates.
- [x] Mark Plan 12 implementation-complete/review-clean after focused evidence is
  clean. Leave live-evidence status for Plan 08's consolidated session.

## Acceptance Criteria

- [ ] Only clean, processed, guard-enabled product-image variants are served.
- [ ] Every request is fixed-scope/forced-RLS resolved, audited, exact-version,
  bounded, content-type/length/SHA-256 verified, and fully spooled before bytes
  are emitted.
- [ ] Nginx authenticates to Zapna over verified mTLS plus a dedicated service
  credential, has no S3 authority, and uses shared body caching disabled.
- [ ] SeaweedFS is never directly public and raw/finalized stock-sheet paths
  cannot enter variant delivery.
- [ ] Emergency pause and rollback stop new public-variant publication without
  an alternate serving path. Plan 13 owns maintenance-epoch and incident-read-
  pause enforcement; Plan 08 owns the consolidated live proof.
- [ ] V2-033, V2-025, and V2-024 readiness DTOs and `safe_public_ref` remain
  unchanged.
- [ ] Shared caching is disabled and unused. Future measured-load or explicit-
  SLO work may decide whether to reuse or recreate a cache seam under a separate
  amendment and evidence contract.
