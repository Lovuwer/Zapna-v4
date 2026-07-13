# V2-029 Authenticated Variant Cache Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serve only clean processed product-image variants through an Nginx cache whose private Zapna origin is authenticated from day one, without changing downstream readiness DTOs.

**Architecture:** Extend the existing UploadStorage module with a version-pinned processed-variant read and persist a sealed variant storage reference. A new deep variant-origin module owns all state/guard/storage checks. Nginx caches opaque safe_public_ref paths, authenticates to the private origin over mTLS plus a dedicated service credential, and never receives S3 credentials or object keys.

**Tech Stack:** Go 1.26.4, Postgres 16.8 forced RLS, sqlc, Huma/chi, Nginx 1.30.0 stable, Docker Compose, existing V2-004/V2-026/V2-050 foundations.

---

## Source Inputs

- Approved design and Plan 10 provider contract.
- Existing product-image processing: services/core/internal/uploads/worker_processor.go and storage_s3.go.
- Existing readiness DTO: services/core/internal/uploadcontract/api.go.
- Existing route/auth patterns: services/core/internal/httpserver/server.go and services/core/cmd/core/upload_runtime.go.
- Prerequisite: Plans 10 and 11 complete and review-clean.

## Consumer Compatibility Invariants

- V2-033 is unaffected because this slice serves product-image variants only.
- V2-025/V2-024 continue receiving the existing safe_public_ref string, dimensions, and variant name. No signed URL, origin credential, storage reference, provider version, cache header, or object key is added to their DTO.
- Raw uploads and finalized stock sheets never enter the cache path.

## Foundation Usage Evidence

- Owning product/spec slice: V2-029 processed product-image delivery.
- API/runtime/RLS owner: V2-004; reuse its transaction/session/RLS and internal-listener patterns.
- Auth/capability/audit owner: V2-026; add one server-only capability through the existing registry without a role or parallel auth path.
- OpenAPI/generated-client owner: V2-050; reconcile the route in the full internal contract while excluding it from storefront generation.
- Release evidence owner: V2-001 and V2-029 Plans 08/09.
- Forbidden/deferred scope considered: no customer upload, raw-file CDN, generic media service, V2-048 dependency, or public object store.
- New foundation introduced: No.

## Mandatory Worker Skills

- [ ] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [ ] Use Luna xhigh for RLS/storage-authority/cache-origin review and Terra for the module/interface and source-authority decision.

## Owned Files And Directories

- Create: services/core/migrations/202607130001_v2_029_variant_storage_reference.sql
- Modify: services/core/internal/db/queries/v2_029_uploads.sql
- Regenerate: services/core/internal/db/v2029sqlc/v2_029_uploads.sql.go
- Modify: services/core/internal/db/v2_029_upload_integration_test.go
- Modify: services/core/internal/uploads/storage.go
- Modify: services/core/internal/uploads/storage_ref.go
- Create: services/core/internal/uploads/variant_storage_ref.go
- Create: services/core/internal/uploads/variant_storage_ref_test.go
- Modify: services/core/internal/uploads/storage_s3.go
- Modify: services/core/internal/uploads/storage_s3_test.go
- Modify: services/core/internal/uploads/observability.go
- Modify: services/core/internal/uploads/observability_test.go
- Create: services/core/internal/uploads/variant_origin.go
- Create: services/core/internal/uploads/variant_origin_test.go
- Create: services/core/internal/uploads/variant_origin_handlers.go
- Create: services/core/internal/uploads/variant_origin_handlers_test.go
- Modify: services/core/internal/uploads/postgres_store.go
- Modify: services/core/internal/uploads/worker_processor.go
- Modify: services/core/internal/uploads/worker_postgres_integration_test.go
- Modify: services/core/internal/authz/capability.go
- Modify: services/core/internal/authz/capability_test.go
- Modify: services/core/internal/api/route_record.go
- Modify: services/core/internal/api/upload_readiness_contract_test.go
- Modify: services/core/internal/httpserver/server.go
- Modify: services/core/internal/httpserver/upload_readiness_route_test.go
- Modify: services/core/cmd/core/main.go
- Modify: services/core/cmd/core/upload_runtime.go
- Modify: services/core/cmd/core/upload_runtime_test.go
- Create: infra/v2-029-upload-evidence/nginx/nginx.conf
- Create: infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs
- Modify: infra/v2-029-upload-evidence/compose.yaml
- Modify: infra/v2-029-upload-evidence/compose.test.yaml
- Create after completion: docs/release/production-readiness/v2-029/plan-12-verification.md

## Tasks

### Task 1: Persist A Version-Pinned Sealed Variant Reference

- [ ] **Step 1: Add a failing migration/DB integration test**

The additive column is internal and never selected by safe/public queries:

    ALTER TABLE product_image_variant
      ADD COLUMN storage_reference_envelope bytea;

    ALTER TABLE product_image_variant
      ADD CONSTRAINT product_image_variant_storage_ref_bounded
      CHECK (
        storage_reference_envelope IS NULL OR
        octet_length(storage_reference_envelope) BETWEEN 64 AND 4096
      );

The worker insert requires a non-null envelope for new rows. Existing nullable rows remain non-servable and fail closed; no unsafe backfill infers an object version.

- [ ] **Step 2: Run RED**

    corepack pnpm db:migration:check --report json --spec V2-029
    Push-Location services/core
    go test ./internal/db -run "TestV2029.*Variant.*Storage" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Add SQL queries that atomically write/read the sealed envelope under forced RLS and regenerate sqlc**
- [ ] **Step 4: Run GREEN plus the complete DB package**
- [ ] **Step 5: Commit**

    git add services/core/migrations services/core/internal/db
    git commit -m "feat: persist sealed image variant authority"

### Task 2: Deepen UploadStorage For Variant Reads

- [ ] **Step 1: Add failing storage-reference tests**

Use a separate domain and exact context:

    const variantStorageReferenceDomain = "zapna.upload.variant-storage-ref.v1"

    type variantStorageReferenceContext struct {
        Scope       Scope
        UploadID    string
        VariantName VariantName
        SHA256      string
        PublicRef   string
    }

Tampering, cross-tenant/store/outlet/upload/name/hash/public-ref swaps, unknown key IDs, noncanonical encoding, and missing provider version IDs must fail.

- [ ] **Step 2: Add the minimal UploadStorage interface result**

    type processedVariantWriteResult struct {
        PublicReference          string
        StorageReferenceEnvelope []byte
        Created                  bool
    }

    type processedVariantObject struct {
        ContentType   string
        ContentLength int64
        SHA256        string
        ETag          string
        Body          io.ReadCloser
    }

    OpenProcessedVariant(
        context.Context,
        variantStorageReferenceContext,
        []byte,
        int64,
    ) (processedVariantObject, error)

- [ ] **Step 3: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestVariantStorageReference|TestS3.*ProcessedVariant" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 4: Reuse the existing AEAD keyring/canonical length encoding, seal the exact S3 version returned by write/HEAD, and implement version-pinned bounded GET**

Do not copy encryption primitives from storage_ref.go. Extract a private canonical-envelope helper only where both domains genuinely share it, while keeping domain/context validators separate.

- [ ] **Step 5: Update existing in-memory storage adapters to satisfy the expanded interface and run GREEN**
- [ ] **Step 6: Commit**

    git add services/core/internal/uploads
    git commit -m "feat: add version-pinned variant storage reads"

### Task 3: Add The Shared Variant-Origin Module

- [ ] **Step 1: Write failing module tests**

The request accepts only the 64-character lowercase opaque reference tail:

    type VariantOriginRequest struct {
        OpaqueRef string
        RequestID string
    }

The result is:

    type VariantOriginResult struct {
        ContentType   string
        ContentLength int64
        SHA256        string
        ETag          string
        CacheControl  string
        Body          io.ReadCloser
    }

Tests cover clean/ready/enabled success and denial for absent, malformed, wrong kind, scan pending/infected, processing incomplete, failed, cancelled, quarantined, deleted, public-variant guard disabled, missing sealed reference, context mismatch, provider error, oversized body, and audit failure.

- [ ] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestVariantOrigin" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Add an exact cross-tenant scope resolver followed by the normal forced-RLS load**

The migration creates a locked-down invoker entry point owned by V2-029 that accepts only one canonical opaque public ref, returns tenant/store/outlet/variant IDs, fixes search_path, grants execute only to the variant-origin database role, and exposes no object/storage metadata. The application then enters db.WithTenant for that returned scope and loads the complete variant/parent record under forced RLS. Tests cover duplicate/missing refs, ordinary-role denial, spoofed scope, pooled context isolation, and resolver/load races.

- [ ] **Step 4: Use the existing policy/guard evaluator, open the exact provider version, and write a bounded audit**

Do not duplicate readiness conditions in the HTTP handler, resolver, or Nginx.

- [ ] **Step 5: Return immutable cache metadata only after the object content type, length, checksum metadata, and sealed context match**
- [ ] **Step 6: Run GREEN and full uploads/DB tests**
- [ ] **Step 7: Commit**

    git add services/core/internal/uploads services/core/internal/db
    git commit -m "feat: add authenticated image variant origin"

### Task 4: Register A Private Origin Route And Capability

- [ ] **Step 1: Add failing route/auth tests**

Register:

    GET /v1/internal/uploads/variant-origin/{variant_ref}

with capability upload.variant_origin.read, server-service identity only, no tenant headers, no public OpenAPI/storefront client generation, Cache-Control from the origin result, and no-store errors.

Tests deny missing/wrong/replayed/expired service credential, ordinary JWTs, direct public-listener access, malformed refs, and resolver absence.

- [ ] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/api ./internal/httpserver ./cmd/core -run "Test.*VariantOrigin" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [ ] **Step 3: Reuse the scoped service-token resolver pattern and add distinct runtime configuration**

Required values are a dedicated actor ID and SHA-256 token hash that are distinct from parse/image readiness, admin, diagnostics, catalog, and finalizer identities.

- [ ] **Step 4: Wire handlers and runtime without changing ready-image or ready-for-parse routes**
- [ ] **Step 5: Run GREEN and API drift gates**
- [ ] **Step 6: Commit**

    git add services/core/internal/authz services/core/internal/api services/core/internal/httpserver services/core/cmd/core services/core/internal/uploads
    git commit -m "feat: expose private variant origin"

### Task 5: Add Nginx Cache With Authenticated Origin

- [ ] **Step 1: Write failing configuration tests**

The Nginx test rejects any proxy_pass to SeaweedFS, S3 credential variable, object key header, raw/finalized route, cache key containing Authorization/cookies/query secrets, missing proxy TLS verification, missing client certificate, or unbounded cache.

The intended location is:

    location ~ ^/variants/([0-9a-f]{64})$ {
        proxy_cache v2_029_variants;
        proxy_cache_key $uri;
        proxy_cache_valid 200 1h;
        proxy_cache_lock on;
        proxy_pass https://zapna_variant_origin/v1/internal/uploads/variant-origin/$1;
        proxy_ssl_verify on;
        proxy_ssl_trusted_certificate /run/secrets/internal_ca_cert;
        proxy_ssl_certificate /run/secrets/nginx_origin_client_cert;
        proxy_ssl_certificate_key /run/secrets/nginx_origin_client_key;
        proxy_set_header Authorization "Bearer ${ORIGIN_SERVICE_TOKEN}";
        proxy_hide_header Set-Cookie;
    }

The generated runtime configuration lives on tmpfs and is created from a Docker secret without printing the token.

- [ ] **Step 2: Run RED**

    node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs

- [ ] **Step 3: Add Nginx 1.30.0 stable pinned by digest, a bounded persistent cache volume, public TLS only, internal origin networking, and health checks**
- [ ] **Step 4: Add live tests for MISS, HIT, cache lock, immutable key isolation, purge, core/origin outage, expired credential, mTLS failure, guard disable, and raw-path denial**
- [ ] **Step 5: Run GREEN**

    docker compose -f infra/v2-029-upload-evidence/compose.yaml -f infra/v2-029-upload-evidence/compose.test.yaml up -d --wait
    node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs
    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-cache --compose infra/v2-029-upload-evidence/compose.yaml --report json

- [ ] **Step 6: Commit**

    git add infra/v2-029-upload-evidence services/core scripts/v2-029
    git commit -m "feat: cache clean image variants"

### Task 6: Verify Consumer Stability And Complete The Slice

- [ ] Prove ready-for-parse and ready-image response schemas are unchanged and safe_public_ref remains an opaque stable path.
- [ ] Prove no cache/origin route enters the storefront generated API, no V2-033 file changes are required, and no raw object becomes public.
- [ ] Run DB migration gates, Go full tests, API lint/generate/drift/compat, storefront usage, Compose/cache tests, security, observability, and git diff --check.
- [ ] Record exact commands/exits, cache HIT/MISS artifacts, mTLS/origin-auth results, reviewed SHA, and blockers in docs/release/production-readiness/v2-029/plan-12-verification.md.
- [ ] Obtain separate Luna xhigh reviews for variant authorization/storage authority and Nginx/TLS/cache failure behavior. Use Terra for the new module/interface and source-authority review.
- [ ] Repair confirmed material findings test-first, rerun verification, and obtain fresh clean reviews.
- [ ] Update Plan 00's ledger, check only verified boxes, commit status/evidence, and push PR #3.

## Acceptance Criteria

- [ ] Only clean, processed, guard-enabled product-image variants are cacheable.
- [ ] Every origin read is exact-version, bounded, checksum-verified, forced-RLS resolved, and audited.
- [ ] Nginx authenticates to Zapna over verified mTLS plus a dedicated service credential and has no S3 credentials.
- [ ] SeaweedFS is never directly public and raw/finalized stock-sheet paths cannot enter Nginx cache.
- [ ] V2-033, V2-025, and V2-024 readiness DTOs remain unchanged.
- [ ] Cache failure cannot bypass the shared variant-origin module.
