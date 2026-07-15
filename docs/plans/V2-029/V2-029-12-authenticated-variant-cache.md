# V2-029 Authenticated Variant Cache Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use `subagent-driven-development` (recommended) or `executing-plans` to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Serve only clean processed product-image variants through an Nginx cache whose private Zapna origin is authenticated from day one, without changing downstream readiness DTOs.

**Architecture:** Extend the existing UploadStorage module with a version-pinned processed-variant read and persist a sealed variant storage reference plus canonical opaque lookup token. A new deep variant-origin module owns all state/guard/storage checks and fully verifies a bounded spool before emitting bytes. Nginx preserves existing safe_public_ref values, performs authenticated live authorization on every HIT and MISS, caches only verified bodies, and never receives S3 credentials or object keys.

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

- [x] Use `using-git-worktrees`, `test-driven-development`, `zapna-with-tenant`, `zapna-pii-scrubber-india`, `systematic-debugging`, `verification-before-completion`, and `requesting-code-review`.
- [x] Read and apply `docs/agent-guides/model-orchestration.md` and `zapna-slice-review-verdict`; use Luna xhigh for RLS/storage-authority/cache-origin review and Terra for the module/interface and source-authority decision before marking this plan complete.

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
- Create: services/core/internal/uploads/verified_variant_spool.go
- Create: services/core/internal/uploads/verified_variant_spool_test.go
- Modify: services/core/internal/uploads/postgres_store.go
- Modify: services/core/internal/uploads/worker_processor.go
- Modify: services/core/internal/uploads/worker_postgres_integration_test.go
- Create: services/core/internal/uploads/variant_activation.go
- Create: services/core/internal/uploads/variant_activation_test.go
- Create: services/core/internal/uploads/variant_activation_postgres_integration_test.go
- Create: services/core/cmd/upload-variant-activate/main.go
- Create: services/core/cmd/upload-variant-activate/main_test.go
- Modify: services/core/cmd/core/scoped_service_token.go to delegate to the shared verifier without behavior change
- Create: services/core/internal/serviceauth/scoped_service_identity.go
- Create: services/core/internal/serviceauth/scoped_service_identity_test.go
- Modify: services/core/internal/authz/capability.go
- Modify: services/core/internal/authz/capability_test.go
- Modify: services/core/internal/api/route_record.go
- Modify: services/core/internal/api/upload_readiness_contract_test.go
- Modify: services/core/internal/httpserver/server.go
- Modify: services/core/internal/httpserver/upload_readiness_route_test.go
- Create: services/core/internal/transporttls/server.go
- Create: services/core/internal/transporttls/server_test.go
- Modify: services/core/cmd/core/main.go
- Modify: services/core/cmd/core/upload_runtime.go
- Modify: services/core/cmd/core/upload_runtime_test.go
- Create: infra/v2-029-upload-evidence/nginx/nginx.conf
- Create: infra/v2-029-upload-evidence/nginx/origin-proxy-common.conf
- Create: infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs
- Modify: infra/v2-029-upload-evidence/compose.yaml
- Modify: infra/v2-029-upload-evidence/compose.test.yaml
- Modify: scripts/v2-029/upload-rc-stack.ts
- Modify: scripts/v2-029/upload-rc-stack.test.mjs
- Modify: scripts/repo/api-gate.ts
- Modify: scripts/repo/api-gate.test.mjs
- Regenerate: packages/api-contracts/openapi/core-service.v1.openapi.json only; storefront aliases and generated storefront clients must remain unchanged
- Modify: docs/release/production-readiness/v2-029/capability-provisioning.md
- Create after completion: docs/release/production-readiness/v2-029/plan-12-verification.md

## Tasks

### Task 1: Persist A Version-Pinned Sealed Variant Reference

This task owns the complete write-side authority required for the migration to
be safe at launch. That includes the shared canonical envelope primitive, the
variant-specific sealed-reference domain, the expanded processed-variant write
result, exact-version HEAD/sealing for new writes and legacy activation, and
atomic worker persistence. Task 2 owns only the subsequent version-pinned read
path. This boundary avoids both a transient nullable-authority worker path and a
CLI-local storage implementation.

- [x] **Step 1: Add failing migration/DB, variant-reference, S3 write/activation, and worker persistence tests**

The additive column is internal and never selected by safe/public queries:

    ALTER TABLE product_image_variant
      ADD COLUMN storage_reference_envelope bytea,
      ADD COLUMN opaque_reference char(64);

    ALTER TABLE product_image_variant
      ADD CONSTRAINT product_image_variant_storage_ref_bounded
      CHECK (
        storage_reference_envelope IS NULL OR
        octet_length(storage_reference_envelope) BETWEEN 64 AND 4096
      );

    ALTER TABLE product_image_variant
      ADD CONSTRAINT product_image_variant_opaque_reference_check
      CHECK (opaque_reference IS NULL OR opaque_reference ~ '^[0-9a-f]{64}$');

    CREATE UNIQUE INDEX product_image_variant_opaque_reference_unique
      ON product_image_variant (opaque_reference)
      WHERE opaque_reference IS NOT NULL;

The worker insert requires a non-null envelope and opaque token for new rows.
The full existing `public_reference` remains byte-for-byte unchanged and both
the full reference and token are authenticated by the sealed context.

Before origin enablement, run an offline, guarded backfill with image workers,
readiness, and cache origin disabled. It accepts only existing references whose
strictly parsed path ends in the established
`/variants/staging/<64-lowercase-hex>` shape, recomputes the deterministic object
key, HEADs the current version, verifies exact KMS/content-type/hash/size and
variant context, then seals that exact version and writes the token under forced
RLS with an optimistic null predicate. Missing, ambiguous, mutated, or invalid
rows fail the backfill; origin remains disabled while any otherwise eligible
legacy variant has a null token/envelope. No version is inferred without live
provider verification.

Implement this as a narrow fixed-scope `VariantActivationService` plus
non-HTTP `cmd/upload-variant-activate`. Extract the existing constant-time
scoped service identity validation from `cmd/core` into a shared internal module
used unchanged by core and this CLI; do not create a parallel auth path. The
authorization file binds the dedicated actor, `upload.variant_origin.activate`,
token hash, and fixed tenant/store/outlet scope. The service acquires an advisory
lock, requires the public-variant guard disabled and image workers stopped,
processes deterministic bounded batches, and publishes a resumable report with
hashed row identities only. Each row uses an optimistic null-envelope/token
predicate, so committed retry is idempotent and concurrent duplicate activation
cannot overwrite authority. Provider failure leaves the row null and the origin
enablement gate closed. The command exits nonzero until the count of eligible
null rows is exactly zero; tests cover interruption/resume, credential/scope
denial, changed object, partial batch rollback, and activation race.

    go run ./cmd/upload-variant-activate --authorization-file /run/secrets/upload_variant_activation_authorization --report /evidence/variant-activation.json

After the zero-null gate passes, remove the authorization secret and activation
identity from deployment, restart/reload guarded configuration, and prove
post-use denial. Tests reject forged actor/capability/scope, wrong/old-after-
rotation credentials, missing revocation, and any attempt to grant this
capability to the long-running core identity. Command retry is idempotent, but a
static service credential is not falsely claimed to be replay-proof.

- [x] **Step 2: Run RED**

    corepack pnpm db:migration:check --report json --spec V2-029
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Push-Location services/core
    go test ./internal/db -run "TestV2029.*Variant.*Storage" -count=1
    if ($LASTEXITCODE -ne 0) { $code=$LASTEXITCODE; Pop-Location; exit $code }
    go test ./internal/uploads -run "TestVariantStorageReference|TestS3.*ProcessedVariant.*(Write|Activate)|TestUploadWorkerProcessor.*Variant.*Authority|TestVariantActivation" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Add SQL queries that atomically write/read the sealed envelope and token under forced RLS and regenerate sqlc**
- [x] **Step 4: Extract the shared canonical AEAD-envelope primitive, add the independent variant-reference domain/validators, and expand processed-variant writes to return and persist public ref, opaque ref, and exact-version sealed authority atomically**

The S3 adapter owns one private exact-metadata/version validation and sealing
helper shared by new writes and legacy activation. The activation service may
submit persisted variant identity and the strict public reference, but it never
parses provider authority or implements encryption. New worker rows fail closed
unless all three authority values are present.

- [x] **Step 5: Implement and test the fixed-scope activation service/CLI and zero-null enablement gate**
- [x] **Step 6: Run GREEN plus the complete DB/uploads/activation-command packages**
- [x] **Step 7: Commit**

    git add services/core/migrations services/core/internal/db services/core/internal/authz services/core/internal/serviceauth services/core/internal/uploads/storage.go services/core/internal/uploads/storage_ref.go services/core/internal/uploads/variant_storage_ref.go services/core/internal/uploads/variant_storage_ref_test.go services/core/internal/uploads/storage_s3.go services/core/internal/uploads/storage_s3_test.go services/core/internal/uploads/worker_processor.go services/core/internal/uploads/worker_processor_test.go services/core/internal/uploads/worker_postgres_integration_test.go services/core/internal/uploads/variant_activation.go services/core/internal/uploads/variant_activation_test.go services/core/internal/uploads/variant_activation_postgres_integration_test.go services/core/cmd/core/scoped_service_token.go services/core/cmd/upload-variant-activate docs/release/production-readiness/v2-029/capability-provisioning.md
    git commit -m "feat: persist and activate sealed image variant authority"

Task 1 review checkpoint (2026-07-14): implementation commit `6791525`,
review repairs `97a9c38` and `045f5fa`. Fresh migration checks passed 71/71,
DB-gate tests passed 128/128, full Go tests and vet passed, and the complete
live DB package plus worker retention-audit integration passed under a
non-superuser/NOBYPASSRLS role. Final Luna and Terra reviews reported no
unresolved P0-P2 finding and returned `APPROVE_SLICE_SCOPE`. Full V2-029
production readiness remains future-gated by the remaining tasks and plans.

### Task 2: Add Version-Pinned Processed-Variant Reads

- [x] **Step 1: Add failing version-pinned processed-variant read tests**

Reuse the separate variant-reference domain and exact context established by
Task 1:

    const variantStorageReferenceDomain = "zapna.upload.variant-storage-ref.v1"

    type variantStorageReferenceContext struct {
        Scope       Scope
        UploadID    string
        VariantName VariantName
        SHA256      string
        PublicRef   string
        OpaqueRef   string
    }

Task 1 already proves tampering, cross-tenant/store/outlet/upload/name/hash/public-ref
swaps, unknown key IDs, noncanonical encoding, and missing provider version IDs
fail. This task proves the read path opens only the authenticated exact version
and rejects provider metadata, size, checksum, and version drift.

- [x] **Step 2: Add the minimal UploadStorage read result and method**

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

- [x] **Step 3: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestVariantStorageReference|TestS3.*ProcessedVariant" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 4: Open the Task 1 sealed authority and implement version-pinned bounded GET**

Do not add another encryption or public-reference parser. Reuse the shared
canonical envelope primitive and variant-specific validators established by
Task 1. `OpenProcessedVariant` performs an exact `VersionId`-pinned bounded GET,
validates provider metadata against the authenticated context, and remains an
internal storage stream; HTTP is forbidden from emitting it until the verified
spool below has completed.

- [x] **Step 5: Update existing in-memory storage adapters to satisfy the expanded interface and run GREEN**
- [x] **Step 6: Commit**

    git add services/core/internal/uploads
    git commit -m "feat: add version-pinned variant storage reads"

Task 2 review checkpoint (2026-07-14): implementation commit `6887fb2` and
entity-tag hardening commit `3c9d38f`. Fresh focused and full uploads tests,
all Go packages, vet, and integration-tag compilation passed. The live S3
integration assertion is present but was skipped locally because the release-
candidate endpoint was absent; final provider execution remains Task 6
evidence. Final Luna and Terra reviews reported no unresolved P0-P2 finding and
returned `APPROVE_SLICE_SCOPE`.

### Task 3: Add The Shared Variant-Origin Module

- [x] **Step 1: Write failing module tests**

The request accepts only the persisted 64-character lowercase opaque reference
token extracted from the unchanged public path:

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

Tests cover clean/ready/enabled success and denial for absent, malformed, wrong kind, scan pending/infected, processing incomplete, failed, cancelled, quarantined, deleted, public-variant guard disabled, missing sealed reference, context mismatch, provider error, oversized body, checksum mismatch, and audit failure. Plan 13 later adds the shared disaster-recovery maintenance predicate to this module before release evidence can pass.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/uploads -run "TestVariantOrigin" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Resolve inside the fixed Phase 1 service scope and normal forced-RLS load**

Reuse the existing scoped-service-token resolver. The dedicated origin identity is
configured with the one-supermarket Phase 1 tenant/store/outlet scope; Nginx
sends no client-selected tenant headers. After authenticating that service
identity, the application enters `db.WithTenant` for its fixed scope and looks
up exactly one indexed `opaque_reference`, then loads the complete
variant/parent record under forced RLS. Do not add BYPASSRLS, SECURITY DEFINER,
or a global cross-tenant locator. Tests cover wrong configured scope,
duplicate/missing token, ordinary-role denial, spoofed client scope headers,
pooled context isolation, and lookup/load races. A future multi-store cache
locator requires its own accepted spec.

- [x] **Step 4: Use the existing policy/guard evaluator, open the exact provider version, and write a bounded audit**

Do not duplicate readiness conditions in the HTTP handler, resolver, or Nginx.

- [x] **Step 5: Verify the complete bounded body before any cacheable 200**

Spool each normalized variant into an isolated bounded temporary file (or
equivalent bounded seekable abstraction), recompute exact length/hash, validate
content metadata and sealed context, rewind, and only then return a body to the
HTTP adapter. Cleanup is mandatory on success, disconnect, and every failure.
Same-length corruption must never emit response bytes or populate Nginx cache.
- [x] **Step 6: Run GREEN and full uploads/DB tests**
- [x] **Step 7: Commit**

    git add services/core/internal/uploads services/core/internal/db
    git commit -m "feat: add authenticated image variant origin"

Task 3 review checkpoint (2026-07-14): implementation commit `25fa447` and
review repair `138d86c`. Fresh root verification recorded
`go test ./internal/uploads ./internal/db -count=1` from `services/core` exit
0, `go vet ./...` from `services/core` exit 0,
`pnpm db:v2-029:sqlc:verify` exit 0,
`node --experimental-strip-types --test --test-name-pattern "private variant-origin projection" scripts/repo/db-gate.test.mjs`
exit 0, and `pnpm db:migration:check` exit 0 with 71/71 checks.
Final Luna and Terra rereviews reported no unresolved P0-P2 finding.
`slice_scope_verdict: APPROVE_SLICE_SCOPE`;
`production_readiness_verdict: BLOCK_NOT_PRODUCTION_READY` only for the
`future_full_spec_gate` work in Tasks 4-6.

### Task 4: Register A Private Origin Route And Capability

- [x] **Step 1: Add failing route/auth tests**

Register two private internal-listener routes:

    GET /v1/internal/uploads/variant-origin/{variant_ref}
    GET /v1/internal/uploads/variant-authorize/{variant_ref}

with capability upload.variant_origin.read, server-service identity only, no
tenant headers, no public/storefront client generation, Cache-Control from the
origin result, and no-store errors. `variant-authorize` returns no body/object
metadata and performs the same live state/guard/maintenance decision used by
the body route.

Tests deny missing/wrong/old-after-rotation service credentials, ordinary JWTs,
direct public-listener access, malformed refs, wrong fixed service scope, and
resolver absence. A reusable static bearer credential is intentionally not
claimed to be replay-proof; rotation is a guarded single-node secret update and
restart. Certificate expiry is enforced by TLS validation.

- [x] **Step 2: Run RED**

    Push-Location services/core
    go test ./internal/api ./internal/httpserver ./cmd/core -run "Test.*VariantOrigin" -count=1
    $code=$LASTEXITCODE
    Pop-Location
    exit $code

- [x] **Step 3: Reuse the scoped service-token resolver pattern and add distinct runtime configuration**

Required values are a dedicated actor ID, fixed tenant/store/outlet scope, and
SHA-256 token hash distinct from parse/image readiness, admin, diagnostics,
catalog, and finalizer identities.

- [x] **Step 4: Add a real private mTLS listener boundary**

Deepen the shared internal-listener construction with certificate, key, and
client-CA secret-file configuration; require TLS 1.3 (or the repository's
approved minimum), `RequireAndVerifyClientCert`, exact Nginx client SAN, and
startup failure for missing/weak/invalid material. The public listener must not
register either route. Tests cover expired/untrusted/wrong-SAN client certs,
server-name mismatch, plaintext attempts, and successful rotation.

Refactor `cmd/core` explicitly from its accepted single server into one runtime
composition with coordinated public and private `http.Server` instances. The
public and internal addresses/TLS inputs are distinct fail-closed configuration
(`ZAPNA_CORE_PUBLIC_LISTEN_ADDR`, `ZAPNA_CORE_INTERNAL_LISTEN_ADDR`, internal
certificate/key/client-CA files and required client SAN); shared DB,
storage, services, and workers are constructed once, and the worker scheduler
starts exactly once. Only public route inventory is mounted on the public
server; only private route inventory, including the two variant routes, is
mounted on the mTLS server. Startup is atomic, either listener failure cancels
both, and graceful shutdown drains both before shared dependencies/workers close.
Tests prove no duplicate workers, no private route on public, no public route on
private unless explicitly allowlisted, partial-bind cleanup, signal shutdown,
and one bounded readiness result for the combined process.

- [x] **Step 5: Wire handlers and the coordinated dual-listener runtime without changing ready-image or ready-for-parse routes; add the long-running `core` Compose service with both unexposed listener ports, and seed both internal route records in the additive migration**
- [x] **Step 6: Update the V2-029 API gate/fixtures from seven to nine exact route records, regenerate only the full core runtime contract, run route/DB parity and API drift gates, and prove storefront aliases/clients are unchanged**
- [x] **Step 7: Commit**

    git add services/core/internal/authz services/core/internal/api services/core/internal/httpserver services/core/cmd/core services/core/internal/uploads services/core/internal/transporttls services/core/migrations packages/api-contracts infra/v2-029-upload-evidence scripts/v2-029 scripts/repo/api-gate.ts scripts/repo/api-gate.test.mjs
    git commit -m "feat: expose private variant origin"

Task 4 review checkpoint (2026-07-14): implementation commit `14dc376` and
review repair `84ee03d`. The focused route/auth Go command and full
`go test ./...` exited 0; `go vet ./...` and
`go test -tags integration ./... -run '^$' -count=1` exited 0. The V2-029
API gate passed 81/81 tests, the Compose/synthetic contract suites passed
90/90 tests, the migration gate passed 71/71 checks,
`pnpm db:v2-029:sqlc:verify` exited 0, and API generation/drift verification
commands exited 0 without storefront or generated-client changes. The released
`202607100032_v2_029_internal_route_registry.sql` remained byte-identical to
its accepted base, while the two new route rows moved to the later additive
migration. A live base-to-head database upgrade was not captured locally
because `ZAPNA_TEST_DATABASE_URL` was unavailable and the existing isolated
harness supports fresh-to-head only; this is retained Task 6 evidence work,
not a Task 4 slice blocker. Final Luna and Terra rereviews reported no
remaining P0-P2 finding and returned `APPROVE_SLICE_SCOPE` /
`BLOCK_NOT_PRODUCTION_READY`; the production-readiness block is only the
future Tasks 5-6 gate.

### Task 5: Add Nginx Cache With Authenticated Origin

- [x] **Step 1: Write failing configuration tests**

The Nginx test rejects any proxy_pass to SeaweedFS, S3 credential variable,
object key header, raw/finalized route, cache key containing
Authorization/cookies/query secrets, missing proxy TLS verification, missing
client certificate, missing exact
`proxy_set_header X-Internal-API-Version "1";`, or unbounded cache.

The intended root-base location is below. If the already configured
`PublicBaseURL` contains a validated path prefix, the generated tmpfs
configuration prepends exactly that prefix; tests characterize both root and
prefixed existing references and never rewrite persisted/public DTO values.

    location ~ ^/variants/staging/([0-9a-f]{64})$ {
        if ($args != "") { return 400; }
        auth_request /__v2_029_variant_authorize/$1;
        proxy_cache v2_029_variants;
        proxy_cache_key $uri;
        proxy_cache_valid 200 1h;
        proxy_cache_lock on;
        proxy_pass https://zapna_variant_origin/v1/internal/uploads/variant-origin/$1;
        include /etc/nginx/conf.d/v2-029-origin-proxy-common.conf;
        proxy_hide_header Set-Cookie;
    }

    location ~ ^/__v2_029_variant_authorize/([0-9a-f]{64})$ {
        internal;
        proxy_pass https://zapna_variant_origin/v1/internal/uploads/variant-authorize/$1;
        include /etc/nginx/conf.d/v2-029-origin-proxy-common.conf;
    }

The shared include is generated on tmpfs and contains the exact common boundary,
not duplicated location-local policy:

    proxy_ssl_verify on;
    proxy_ssl_server_name on;
    proxy_ssl_name zapna-variant-origin.internal;
    proxy_ssl_trusted_certificate /run/secrets/internal_ca_cert;
    proxy_ssl_certificate /run/secrets/nginx_origin_client_cert;
    proxy_ssl_certificate_key /run/secrets/nginx_origin_client_key;
    proxy_pass_request_headers off;
    proxy_set_header Host zapna-variant-origin.internal;
    proxy_set_header X-Internal-API-Version "1";
    proxy_set_header Authorization "Bearer ${ORIGIN_SERVICE_TOKEN}";
    proxy_set_header Cookie "";
    proxy_set_header X-Zapna-Tenant-ID "";
    proxy_set_header X-Zapna-Store-ID "";
    proxy_set_header X-Zapna-Outlet-ID "";
    proxy_set_header X-Zapna-Support-Case-ID "";

Ordinary public API traffic has a separate non-caching catch-all which proxies
to the long-running core public listener; only the exact processed-variant
location uses cache/internal mTLS origin:

    location / {
        proxy_cache off;
        proxy_pass http://zapna_core_public;
    }

The generated runtime configuration lives on tmpfs and is created from a Docker secret without printing the token.

- [x] **Step 2: Run RED**

    node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs

- [x] **Step 3: Add Nginx 1.30.0 stable pinned by digest, a bounded persistent cache volume, public TLS only, internal origin networking, and health checks**
- [x] Extend the Compose verifier with edge/origin segmentation: Nginx joins edge+origin only, the long-running core joins origin+data, and neither Nginx nor core can reach KMS directly; Nginx cannot reach Postgres, ClamAV, or SeaweedFS.
- [x] **Step 4: Add live-test execution support for MISS, HIT, per-request authorization, core/origin outage, mTLS/SNI failure, query/header stripping, raw-path denial, revocation after HIT, and emergency cache bypass; require the exact `X-Internal-API-Version: 1` origin header and fail when it is absent or different**

The decisive transition tests first populate a HIT, then disable the public
variant guard or quarantine/cancel/delete the parent and require the next
request to fail closed without cached bytes. Loss of the authorization
subrequest must also fail closed. Emergency cache disable bypasses only body
caching and still uses the same authorization and origin module.
- [x] **Step 5: Run deterministic GREEN for the cache policy, executable plan, launcher, and Compose contract**

    node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs
    node --experimental-strip-types --test scripts/v2-029/upload-rc-stack.test.mjs scripts/v2-029/upload-rc-synthetic.test.mjs
    sh -n infra/v2-029-upload-evidence/nginx/run-cache.sh
    sh -n infra/v2-029-upload-evidence/nginx/render-cache-config.sh
    node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-compose --compose infra/v2-029-upload-evidence/compose.yaml --allow-unresolved-deployment-secret-paths --report json

- [x] **Step 6: Commit**

Task 5 review checkpoint (2026-07-14): implementation commit `42a8e4c`,
review repair `1ac848b`, and rendering-authority repair `d05d6ef`. Fresh root
verification passed the focused Go public-base contract, 9/9 Nginx cache-policy
tests, 79/79 RC stack tests, 19/19 synthetic lifecycle tests, both launcher
syntax checks, the exact Compose verifier with no failed rules, and diff checks.
Luna and Terra returned no unresolved P0-P2 finding and
`APPROVE_SLICE_SCOPE` / `BLOCK_NOT_PRODUCTION_READY`; the production block is
only Task 6's clean-stack migration, real product-workflow candidate, live
eight-step drill, and final evidence. The live command below is intentionally
executed exactly once in Task 6 rather than repeated during Task 5 review.

### Task 6: Verify Consumer Stability And Complete The Slice

- [ ] Run this clean-stack sequence once after the migration and real product-workflow candidate services are wired:

    function Invoke-CheckedNative { param([scriptblock]$Command) & $Command; if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE } }
    $cacheRunID = [guid]::NewGuid().ToString()
    $cacheBase = Join-Path $env:TEMP "v2-029-cache-$cacheRunID"
    $cacheSecretsRoot = "$cacheBase-secrets"
    $cacheArtifactRoot = "$cacheBase-artifacts"
    foreach ($freshRoot in @($cacheSecretsRoot, $cacheArtifactRoot)) {
      if (Test-Path -LiteralPath $freshRoot) { throw "fresh cache-verification root already exists: $freshRoot" }
      New-Item -ItemType Directory -Path $freshRoot | Out-Null
    }
    try {
      Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-up --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $cacheSecretsRoot --report-file (Join-Path $cacheArtifactRoot 'rc-stack-report.json') }
      Invoke-CheckedNative { node --test infra/v2-029-upload-evidence/nginx/cache-policy.test.mjs }
      Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-cache --require-hit-authorization --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $cacheSecretsRoot --report-file (Join-Path $cacheArtifactRoot 'cache-drill.json') }
    } finally {
      Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts test-down --compose infra/v2-029-upload-evidence/compose.yaml --test-compose infra/v2-029-upload-evidence/compose.test.yaml --secrets-root $cacheSecretsRoot --remove-secrets --report-file (Join-Path $cacheArtifactRoot 'rc-stack-cleanup.json') }
    }
    if (Test-Path -LiteralPath $cacheSecretsRoot) { throw 'synthetic cache-verification secrets were not removed' }
    Invoke-CheckedNative { node --experimental-strip-types scripts/v2-029/upload-rc-stack.ts verify-artifact-root --root $cacheArtifactRoot --reject-secret-material --report json }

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
