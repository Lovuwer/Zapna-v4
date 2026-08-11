import { createHash } from "node:crypto";
import { spawnSync } from "node:child_process";
import { existsSync } from "node:fs";
import { mkdir, mkdtemp, readFile, readdir, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import process from "node:process";
import { fileURLToPath, pathToFileURL } from "node:url";
import openapiTS, { astToString, COMMENT_HEADER } from "openapi-typescript";

import {
  CANONICAL_API_MAJOR as API_MAJOR,
  isCanonicalVersionedAPIPathTemplate,
  isHTTPMethod,
  parseCanonicalHTTPRoutePattern,
} from "./api-route-pattern.ts";

const OPENAPI_PATH = "packages/api-contracts/openapi/storefront-api.v1.openapi.json";
const COMPAT_BASELINE_PATH = "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json";
const SERVICE_OPENAPI_PATH = "packages/api-contracts/openapi/core-service.v1.openapi.json";
const SERVICE_COMPAT_BASELINE_PATH = "packages/api-contracts/openapi/core-service.v1.compat-baseline.json";
const FROZEN_STOREFRONT_COMPAT_BASELINE_SHA256 = "sha256:9382b8ee1112e5e7eef5f7a95ac54eb7991aaea454d38738290e77a3e3ba4c10";
const FROZEN_SERVICE_COMPAT_BASELINE_SHA256 = "sha256:3f3ae13f5d469f2881234a0d942316bef60dfb77b607a9bf621f8965856071dd";
const LEGACY_OPENAPI_ALIAS_PATH = "packages/api-contracts/openapi/core.v1.json";
const LEGACY_COMPAT_ALIAS_PATH = "packages/api-contracts/openapi/core.v1.compat-baseline.json";
const OLD_CLIENT_COMPAT_FIXTURE_PATH = "packages/api-contracts/fixtures/old-client-compatibility.v1.json";
const OLD_CLIENT_PARSER_PREFIX = "packages/api-contracts/fixtures/old-clients/";
const V2_033_SEALED_OLD_CLIENT_PATH = "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs";
const V2_033_SEALED_OLD_CLIENT_SHA256 = "sha256:7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a";
const V2_033_SEALED_GENERATED_CORE_SHA256 = "sha256:81a2df961a24fe624a9a6561019fea8212cdb2657bd2c62b6e5692eb47c61b2b";
const V2_033_REQUIRED_RESPONSE_FIXTURE_PATH = "scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json";
const V2_033_PLAN_27_VERDICT_PATH = "docs/release/production-readiness/v2-033/reviews/26-import-kind-runtime/finding-resolution.json";
const V2_033_PLAN_10_VERIFICATION_PATH = "docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/verification-commands.json";
const V2_033_PLAN_10_VERIFIED_SOURCE_SHA = "61e2ec6b43fad24592b604a6646ec24975bb1221";
const V2_033_REQUIRED_RESPONSE_ADAPTER_PATH = "packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs";
const V2_033_REQUIRED_RESPONSE_EXCEPTION_ID = "v2_033_import_kind_required_response_addition_v1";
const V2_033_REQUIRED_RESPONSE_FIXTURE_SCHEMA = "v2-033-import-kind-required-response-prechange.v1";
const V2_033_APPROVED_PLAN_27_HEAD = "b39431b33af49f3ebb6a076e2e35c3c7ceb6843e";
const V2_024_COMPATIBILITY_FIXTURE_PATH = "scripts/repo/fixtures/v2-024/catalog-compatibility-prechange.v1.json";
const V2_024_COMPATIBILITY_FIXTURE_SCHEMA = "v2-024-catalog-compatibility-prechange.v1";
const V2_024_COMPATIBILITY_SOURCE_HEAD = "e83d210b4ab63aeb74098a44a9f7de4b0bfc2662";
const V2_024_REQUIRED_RESPONSE_EXCEPTION_ID = "v2_024_catalog_compatibility_required_response_addition_v1";
const V2_024_PUBLISH_HEADER_MIGRATION_ID =
  "v2_024_catalog_publish_internal_api_version_header_migration_v1";
const V2_024_PUBLISH_REQUEST_MIGRATION_ID = "v2_024_catalog_kind_primary_image_state_publish_request_migration_v1";
const V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.json";
const V2_024_PUBLISH_HEADER_MIGRATION_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.json";
const V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-body-consumer-inventory.json";
const V2_024_PUBLISH_BODY_MIGRATION_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.json";
const V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_SCHEMA_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.schema.json";
const V2_024_PUBLISH_HEADER_MIGRATION_SCHEMA_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.schema.json";
const V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_SCHEMA_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-body-consumer-inventory.schema.json";
const V2_024_PUBLISH_BODY_MIGRATION_SCHEMA_PATH =
  "packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.schema.json";
const V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_SCHEMA =
  "v2-024-catalog-publish-header-consumer-inventory.v1";
const V2_024_PUBLISH_HEADER_MIGRATION_SCHEMA =
  "v2-024-catalog-publish-header-migration.v1";
const V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_SCHEMA =
  "v2-024-catalog-publish-body-consumer-inventory.v1";
const V2_024_PUBLISH_BODY_MIGRATION_SCHEMA =
  "v2-024-catalog-publish-body-migration.v1";
const V2_024_REQUIRED_PUBLISH_HEADER =
  "X-Internal-API-Version:1";
const V2_024_REQUIRED_PUBLISH_REQUEST_SHAPE =
  "catalog_kind_primary_image_state_required.v1";
const V2_024_CUTOVER_EVIDENCE_MAX_AGE_MS = 24 * 60 * 60 * 1000;
const V2_024_COMPATIBILITY_SOURCE_PATHS = {
  service: SERVICE_OPENAPI_PATH,
  storefront: OPENAPI_PATH,
};
const V2_024_RESPONSE_OPERATIONS = {
  service: [
    ["get", "/v1/catalog/listings", "listCatalogListings"],
    ["get", "/v1/catalog/listings/{listing_id}", "getCatalogListing"],
    ["post", "/v1/internal/catalog/listings/{listing_id}/snapshot", "createCatalogListingSnapshot"],
    ["post", "/v1/internal/catalog/publish", "publishCatalog"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/visibility", "updateCatalogListingVisibility"],
  ],
  storefront: [
    ["get", "/v1/catalog/listings", "listCatalogListings"],
    ["get", "/v1/catalog/listings/{listing_id}", "getCatalogListing"],
    ["post", "/v1/operator/catalog/listings/{listing_id}/visibility", "updateCatalogListingVisibility"],
  ],
};
const V2_024_REQUEST_OPERATIONS = {
  service: [["post", "/v1/internal/catalog/publish", "publishCatalog"]],
};
const V2_024_PUBLISH_HEADER_EVIDENCE = [{
  surface: "service",
  message: "post /v1/internal/catalog/publish header parameter X-Internal-API-Version was added as required",
  path: "/v1/internal/catalog/publish",
  compatibility_exempt: false,
}];
const V2_024_REQUIRED_RESPONSE_SCHEMA_ADDITIONS = [
  ["CatalogListingProductResponse", "catalog_kind", "product_id", ["packaged", "fresh_produce"]],
  ["CatalogListingSummary", "primary_image_state", "listing_version", ["pending", "ready", "blocked"]],
  ["CatalogListingDetail", "primary_image_state", "listing_version", ["pending", "ready", "blocked"]],
  ["CatalogSnapshotProductResponse", "catalog_kind", "product_id", ["packaged", "fresh_produce"]],
  ["CatalogSnapshot", "primary_image_state", "listing_version", ["pending", "ready", "blocked"]],
  ["CatalogVisibilityListingResponse", "primary_image_state", "version", ["pending", "ready", "blocked"]],
  ["CatalogPublishApplyResponse", "listing_fanout_updated_count", "mutation_counts", null],
];
const V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS = [
  ["CatalogPublishProductInput", "catalog_kind", "product_id", ["packaged", "fresh_produce"]],
  ["CatalogPublishListingInput", "primary_image_state", "version", ["pending", "ready", "blocked"]],
];
const V2_024_REQUIRED_RESPONSE_EVIDENCE = [
  ["storefront", "get /v1/catalog/listings response.data.listings[].product.catalog_kind was added as required", "get /v1/catalog/listings response.data.listings[].product", false],
  ["storefront", "get /v1/catalog/listings response.data.listings[].primary_image_state was added as required", "get /v1/catalog/listings response.data.listings[]", false],
  ["storefront", "get /v1/catalog/listings/{listing_id} response.data.listing.product.catalog_kind was added as required", "get /v1/catalog/listings/{listing_id} response.data.listing.product", false],
  ["storefront", "get /v1/catalog/listings/{listing_id} response.data.listing.primary_image_state was added as required", "get /v1/catalog/listings/{listing_id} response.data.listing", false],
  ["storefront", "post /v1/operator/catalog/listings/{listing_id}/visibility response.data.listing.primary_image_state was added as required", "post /v1/operator/catalog/listings/{listing_id}/visibility response.data.listing", false],
  ["service", "get /v1/catalog/listings response.data.listings[].product.catalog_kind was added as required", "get /v1/catalog/listings response.data.listings[].product", false],
  ["service", "get /v1/catalog/listings response.data.listings[].primary_image_state was added as required", "get /v1/catalog/listings response.data.listings[]", false],
  ["service", "get /v1/catalog/listings/{listing_id} response.data.listing.product.catalog_kind was added as required", "get /v1/catalog/listings/{listing_id} response.data.listing.product", false],
  ["service", "get /v1/catalog/listings/{listing_id} response.data.listing.primary_image_state was added as required", "get /v1/catalog/listings/{listing_id} response.data.listing", false],
  ["service", "post /v1/internal/catalog/listings/{listing_id}/snapshot response.data.snapshot.product.catalog_kind was added as required", "post /v1/internal/catalog/listings/{listing_id}/snapshot response.data.snapshot.product", false],
  ["service", "post /v1/internal/catalog/listings/{listing_id}/snapshot response.data.snapshot.primary_image_state was added as required", "post /v1/internal/catalog/listings/{listing_id}/snapshot response.data.snapshot", false],
  ["service", "post /v1/internal/catalog/publish response.data.listing_fanout_updated_count was added as required", "post /v1/internal/catalog/publish response.data", false],
  ["service", "post /v1/operator/catalog/listings/{listing_id}/visibility response.data.listing.primary_image_state was added as required", "post /v1/operator/catalog/listings/{listing_id}/visibility response.data.listing", false],
].map(([surface, message, path, compatibilityExempt]) => ({
  surface,
  message,
  path,
  compatibility_exempt: compatibilityExempt,
}));
const V2_024_PUBLISH_REQUEST_EVIDENCE = [
  {
    surface: "service",
    message: "post /v1/internal/catalog/publish request.rows[].listing.primary_image_state was added as required",
    path: "post /v1/internal/catalog/publish request.rows[].listing",
    compatibility_exempt: false,
  },
  {
    surface: "service",
    message: "post /v1/internal/catalog/publish request.rows[].product.catalog_kind was added as required",
    path: "post /v1/internal/catalog/publish request.rows[].product",
    compatibility_exempt: false,
  },
];
const V2_033_REQUIRED_RESPONSE_SOURCE_PATHS = {
  service: SERVICE_OPENAPI_PATH,
  storefront: OPENAPI_PATH,
};
const V2_033_REQUIRED_RESPONSE_INVENTORY = {
  service: [
    ["post", "/v1/imports/parse-runs", "createImportParseRun", "ImportParseRunCreated", "source_format", "201"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}", "getImportParseRun", "ImportParseRunSummary", "source_format", "200"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}/rows", "listImportParseRunRows", "ImportParseRunRowsData", null, "200"],
    ["get", "/v1/internal/imports/parse-runs/{parse_run_id}/sample", "getImportParseRunSample", "ImportParseRunSample", "source_format", "200"],
    ["get", "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", "getImportParseRunHandoff", "ImportParseRunHandoff", "source_format", "200"],
  ],
  storefront: [
    ["post", "/v1/imports/parse-runs", "createImportParseRun", "ImportParseRunCreated", "source_format", "201"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}", "getImportParseRun", "ImportParseRunSummary", "source_format", "200"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}/rows", "listImportParseRunRows", "ImportParseRunRowsData", null, "200"],
  ],
};
const V2_033_OLD_CLIENT_RESPONSE_CASES = {
  createImportParseRun: ["POST", "/v1/imports/parse-runs", 201],
  getImportParseRun: ["GET", "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444", 200],
  listImportParseRunRows: ["GET", "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444/rows", 200],
};
const OLD_GENERATED_CLIENT_PACKAGE = "@zapna/api-client-ts";
const REQUIRED_OLD_GENERATED_CLIENT_EXPORTS = [
  "API_CLIENT_VERSION",
  "createZapnaApiClient",
  "metadataFromResponse",
  "blockKindForStatus",
];
const API_CI_PROMOTION_EVIDENCE_PATH = "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json";
const API_VERSION_EMERGENCY_EXCEPTION_EVIDENCE_PATH = "docs/release/production-readiness/v2-050/evidence/api-version-emergency-exception.json";
const GENERATED_PATH = "packages/api-client-ts/src/generated/core.ts";
const MANIFEST_PATH = "packages/api-client-ts/openapi-client-manifest.json";
const V2_029_RELEASED_INTERNAL_ROUTE_MIGRATION_PATH = "services/core/migrations/202607100032_v2_029_internal_route_registry.sql";
const V2_029_RELEASED_INTERNAL_ROUTE_MIGRATION_SHA256 = "39cbbe8cc8624774366d5d0ad0632b280f588bd52cc55cedfa19968fed410860";
const CLIENT_PACKAGE_PATH = "packages/api-client-ts/package.json";
const OPENAPI_TYPESCRIPT_VERSION = "7.8.0";
const REDOCLY_VERSION = "2.35.1";
const CHANGE_RANK = { none: 0, patch: 1, additive: 2, breaking: 3 };
const VALID_ZAPNA_AUTH_CLASSES = new Set(["none", "bearer", "internal_network", "service_token", "provider_signature"]);
const VALID_ZAPNA_TENANT_SOURCES = new Set(["none", "jwt_membership", "object_lookup", "provider_mapping", "platform_case", "worker_source"]);
const V2_029_UPLOAD_OPERATIONS = [
  { path: "/v1/uploads/stock-sheets", method: "post", operationId: "createStockSheetUpload", capability: "upload.request", authClass: "bearer", internal: false, hidden: false, idempotency: "upload.create.stock_sheet.v1", idempotencyStrategy: "resource_refresh", uploadGuard: "uploads.stock_sheet.enabled" },
  { path: "/v1/uploads/fresh-produce-sheets", method: "post", operationId: "createFreshProduceSheetUpload", capability: "upload.request", authClass: "bearer", internal: false, hidden: false, idempotency: "upload.create.fresh_produce_sheet.v1", idempotencyStrategy: "resource_refresh", uploadGuard: "uploads.fresh_produce_sheet.enabled", requestSchema: "CreateFreshProduceSheetUploadRequest", responseSchema: "CreateUploadEnvelope" },
  { path: "/v1/uploads/product-images", method: "post", operationId: "createProductImageUpload", capability: "upload.request", authClass: "bearer", internal: false, hidden: false, idempotency: "upload.create.product_image.v1", idempotencyStrategy: "resource_refresh", uploadGuard: "uploads.product_image.enabled" },
  { path: "/v1/uploads/{upload_id}/finalize", method: "post", operationId: "finalizeUpload", capability: "upload.finalize.request", authClass: "bearer", internal: false, hidden: false, idempotency: "upload.finalize.v1", idempotencyStrategy: "stored_response" },
  { path: "/v1/uploads/{upload_id}", method: "get", operationId: "getUploadMetadata", capability: "upload.metadata_read", authClass: "bearer", internal: false, hidden: false, idempotency: "", idempotencyStrategy: "" },
  { path: "/v1/uploads/{upload_id}/cancel", method: "post", operationId: "cancelUpload", capability: "upload.cancel", authClass: "bearer", internal: false, hidden: false, idempotency: "upload.cancel.v1", idempotencyStrategy: "stored_response" },
  { path: "/v1/internal/uploads/{upload_id}/ready-for-parse", method: "get", operationId: "getUploadReadyForParse", capability: "upload.ready_for_parse.read", authClass: "service_token", internal: true, hidden: true, idempotency: "", idempotencyStrategy: "" },
  { path: "/v1/internal/uploads/{upload_id}/ready-image", method: "get", operationId: "getUploadReadyImage", capability: "upload.ready_image.read", authClass: "service_token", internal: true, hidden: true, idempotency: "", idempotencyStrategy: "" },
];
const V2_029_PRIVATE_VARIANT_ORIGIN_OPERATIONS = [
  { path: "/v1/internal/uploads/variant-origin/{variant_ref}", method: "get", operationId: "getUploadVariantOrigin", capability: "upload.variant_origin.read", authClass: "service_token", internal: true, hidden: true, idempotency: "", idempotencyStrategy: "" },
  { path: "/v1/internal/uploads/variant-authorize/{variant_ref}", method: "get", operationId: "authorizeUploadVariantOrigin", capability: "upload.variant_origin.read", authClass: "service_token", internal: true, hidden: true, idempotency: "", idempotencyStrategy: "" },
];
const V2_029_ALL_UPLOAD_OPERATIONS = [...V2_029_UPLOAD_OPERATIONS, ...V2_029_PRIVATE_VARIANT_ORIGIN_OPERATIONS];
const V2_029_UPLOAD_PROBLEM_CONTRACTS = new Map([
  ["upload.kind_not_allowed", { status: 422, retryable: false }],
  ["upload.content_type_not_allowed", { status: 415, retryable: false }],
  ["upload.size_limit_exceeded", { status: 413, retryable: false }],
  ["upload.checksum_mismatch", { status: 422, retryable: false }],
  ["upload.not_finalized", { status: 409, retryable: true }],
  ["upload.scan_pending", { status: 409, retryable: true }],
  ["upload.quarantined", { status: 409, retryable: false }],
  ["upload.deleted", { status: 404, retryable: false }],
  ["upload.wrong_store_or_outlet", { status: 404, retryable: false }],
  ["upload.feature_disabled", { status: 503, retryable: true }],
]);
const V2_029_ALL_UPLOAD_PROBLEM_CODES = [...V2_029_UPLOAD_PROBLEM_CONTRACTS.keys()];
const V2_029_READ_UPLOAD_PROBLEM_CODES = [
  "upload.not_finalized",
  "upload.scan_pending",
  "upload.quarantined",
  "upload.deleted",
  "upload.wrong_store_or_outlet",
];
const V2_029_UPLOAD_ROUTE_PROBLEMS = new Map([
  ["createStockSheetUpload", V2_029_ALL_UPLOAD_PROBLEM_CODES],
  ["createFreshProduceSheetUpload", V2_029_ALL_UPLOAD_PROBLEM_CODES],
  ["createProductImageUpload", V2_029_ALL_UPLOAD_PROBLEM_CODES],
  ["finalizeUpload", V2_029_ALL_UPLOAD_PROBLEM_CODES],
  ["getUploadMetadata", V2_029_READ_UPLOAD_PROBLEM_CODES],
  ["cancelUpload", V2_029_ALL_UPLOAD_PROBLEM_CODES],
  ["getUploadReadyForParse", [...V2_029_READ_UPLOAD_PROBLEM_CODES, "upload.feature_disabled"]],
  ["getUploadReadyImage", [...V2_029_READ_UPLOAD_PROBLEM_CODES, "upload.feature_disabled"]],
]);
const V2_029_PUBLIC_NAMESPACE_ID = "00000000-0000-0000-0000-000000029101";
const V2_029_INTERNAL_NAMESPACE_ID = "00000000-0000-0000-0000-000000029102";
const STABLE_ZAPNA_LITERAL_PATTERN = /^[a-z][a-z0-9]*(?:[._][a-z0-9]+)*$/;
const IDEMPOTENCY_SCOPE_PATTERN = /^[a-z][a-z0-9]*(?:_[a-z0-9]+)*(?:\.[a-z][a-z0-9]*(?:_[a-z0-9]+)*)+\.v[1-9][0-9]*$/;
const STABLE_GENERATED_CLIENT_TAG_PATTERN = /^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$/;
const PACKAGE_EXPORT_PATTERN = /^[A-Za-z_$][A-Za-z0-9_$]*$/;
const SENSITIVE_OPENAPI_EXAMPLE_KEY_PATTERN = /(^|[_-])(authorization|cookie|email|otp|password|phone|secret|signature|token|api[_-]?key|access[_-]?token|refresh[_-]?token)([_-]|$)/i;
const SAFE_REDACTED_EXAMPLE_VALUE_PATTERN = /^redacted(?:[_-][a-z0-9]+)*$/i;
const UNSAFE_OPENAPI_EXAMPLE_VALUE_PATTERNS = [
  /\bBearer\s+[A-Za-z0-9._~+/=-]+\b/i,
  /\b[A-Z0-9._%+-]+@[A-Z0-9.-]+\.[A-Z]{2,}\b/i,
  /\b(?:\+91[\s-]?|91[\s-]?)?[6-9]\d{9}\b/,
  /\beyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\b/,
];
const REQUIRED_V2_050_META_ROUTES = [
  "/v1/_meta/version-policy",
  "/v1/_meta/routes",
  "/v1/_meta/api-namespaces",
  "/v1/openapi.json",
  "/v1/_meta/support/blocked-client",
];
const V2_050_OPERATOR_IMPORT_ROUTE_PATHS = new Set([
  "/v1/mapping/runs",
  "/v1/mapping/runs/{mapping_run_id}",
  "/v1/mapping/runs/{mapping_run_id}/suggestions",
  "/v1/mapping/runs/{mapping_run_id}/profiles",
  "/v1/mapping/suggestions/{suggestion_id}/decision",
  "/v1/mapping/profiles/{mapping_profile_id}/activate",
  "/v1/mapping/profiles/{mapping_profile_id}/revoke",
  "/v1/mapping/profiles/{mapping_profile_id}",
  "/v1/catalog-import/runs",
  "/v1/catalog-import/runs/{import_run_id}",
  "/v1/catalog-import/runs/{import_run_id}/validate",
  "/v1/catalog-import/runs/{import_run_id}/preview",
  "/v1/catalog-import/rows/{decision_id}",
  "/v1/catalog-import/rows/{decision_id}/identity-binding",
  "/v1/catalog-import/runs/{import_run_id}/approve",
  "/v1/catalog-import/runs/{import_run_id}/apply",
  "/v1/catalog-import/runs/{import_run_id}/repair",
  "/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate",
  "/v1/operator/commercial-configuration",
  "/v1/operator/commercial-configuration/activations",
  "/v1/operator/imports/{import_run_id}/published-confirmation",
]);
const V2_050_OPERATOR_IMPORT_IDEMPOTENCY_SCOPES = new Map([
  ["post /v1/mapping/runs", "v2-035.mapping.run.create.v1"],
  ["post /v1/mapping/suggestions/{suggestion_id}/decision", "v2-035.mapping.suggestion.decision.v1"],
  ["post /v1/mapping/runs/{mapping_run_id}/profiles", "v2-035.mapping.profile.create.v1"],
  ["post /v1/mapping/profiles/{mapping_profile_id}/activate", "v2-035.mapping.profile.activate.v1"],
  ["post /v1/mapping/profiles/{mapping_profile_id}/revoke", "v2-035.mapping.profile.revoke.v1"],
  ["post /v1/catalog-import/runs", "catalog_import.create"],
  ["post /v1/catalog-import/runs/{import_run_id}/validate", "catalog_import.validate"],
  ["post /v1/catalog-import/rows/{decision_id}", "catalog_import.decision"],
  ["post /v1/catalog-import/rows/{decision_id}/identity-binding", "catalog_import.identity_binding"],
  ["post /v1/catalog-import/runs/{import_run_id}/approve", "catalog_import.approve"],
  ["post /v1/catalog-import/runs/{import_run_id}/apply", "catalog_import.apply"],
  ["post /v1/catalog-import/runs/{import_run_id}/repair", "catalog_import.repair"],
  ["post /v1/operator/commercial-configuration/activations", "commercial.configuration.activate.v1"],
]);
const V2_050_OPERATOR_IMPORT_CONSUMER_SPEC_IDS = new Set([
  "V2-024",
  "V2-026",
  "V2-029",
  "V2-033",
  "V2-050",
]);
const CURRENT_API_ROUTE_ROOT_SPEC_IDS = new Set(["V2-026", "V2-029", "V2-033", "V2-050"]);
const V2_033_IMPORT_PARSER_ROUTES = [
  { path: "/v1/imports/parse-runs", method: "post", operationId: "createImportParseRun", responseSchema: "CreateImportParseRunEnvelope", capability: "import.parser.parse.start", authClass: "bearer", tenantSource: "jwt_membership", objectAuth: "operator_tenant_membership", auditEvent: "import.parse_run.created", internal: false },
  { path: "/v1/imports/parse-runs/{parse_run_id}", method: "get", operationId: "getImportParseRun", responseSchema: "ImportParseRunSummaryEnvelope", capability: "import.parser.parse.read", authClass: "bearer", tenantSource: "jwt_membership", objectAuth: "operator_tenant_membership", auditEvent: "import.parse_run.read", internal: false },
  { path: "/v1/imports/parse-runs/{parse_run_id}/rows", method: "get", operationId: "listImportParseRunRows", responseSchema: "ImportParseRunRowsEnvelope", capability: "import.parser.parse.read", authClass: "bearer", tenantSource: "jwt_membership", objectAuth: "operator_tenant_membership", auditEvent: "import.parse_run.read", internal: false },
  { path: "/v1/internal/imports/parse-runs/{parse_run_id}/sample", method: "get", operationId: "getImportParseRunSample", responseSchema: "ImportParseRunSampleEnvelope", capability: "import.parser.mapping.sample.read", authClass: "service_token", tenantSource: "worker_source", objectAuth: "service_tenant_scope", auditEvent: "import.parse_run.sample.read", internal: true },
  { path: "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", method: "get", operationId: "getImportParseRunHandoff", responseSchema: "ImportParseRunHandoffEnvelope", capability: "import.parser.publish.handoff.read", authClass: "service_token", tenantSource: "worker_source", objectAuth: "service_tenant_scope", auditEvent: "import.parse_run.handoff.read", internal: true },
];
const V2_033_IMPORT_PARSER_PROBLEM_CODES = [
  "import_parser.upload_not_ready",
  "import_parser.unsupported_file_type",
  "import_parser.file_too_large",
  "import_parser.too_many_rows",
  "import_parser.unsafe_xlsx_features",
  "import_parser.duplicate_headers",
  "import_parser.no_data_rows",
  "import_parser.wrong_store_or_outlet",
  "import_parser.feature_disabled",
];
const V2_033_RUN_STATES = [
  "created",
  "upload_verified",
  "parsing",
  "staged",
  "failed_upload_not_ready",
  "failed_unsafe_file",
  "failed_parser_error",
  "cancelled",
  "superseded",
];
const V2_033_SOURCE_FORMATS = ["csv", "xlsx"];
const V2_033_ROW_STATES = ["staged", "parser_error", "ignored_blank"];
const V2_033_IMPORT_KINDS = ["stock_sheet", "fresh_produce_sheet"];
const V2_033_SERVICE_IMPORT_KIND_SCHEMAS = [
  "ImportParseRunCreated",
  "ImportParseRunSummary",
  "ImportParseRunRowsData",
  "ImportParseRunSample",
  "ImportParseRunHandoff",
];
const V2_033_STOREFRONT_IMPORT_KIND_SCHEMAS = V2_033_SERVICE_IMPORT_KIND_SCHEMAS.slice(0, 3);
const V2_033_UUID_PATTERN = "^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$";
const V2_033_DIGEST_PATTERN = "^sha256:[0-9a-f]{64}$";
const V2_024_CATALOG_ROUTES = [
  { path: "/v1/catalog/categories", method: "get", operationId: "listCatalogCategories", guard: "catalog.published_reads.enabled", idempotencyScope: "" },
  { path: "/v1/catalog/listings", method: "get", operationId: "listCatalogListings", guard: "catalog.published_reads.enabled", idempotencyScope: "" },
  { path: "/v1/catalog/listings/{listing_id}", method: "get", operationId: "getCatalogListing", guard: "catalog.published_reads.enabled", idempotencyScope: "" },
  { path: "/v1/internal/catalog/publish", method: "post", operationId: "publishCatalog", guard: "catalog.publish_apply.enabled", idempotencyScope: "catalog.publish.apply.v1" },
  { path: "/v1/internal/catalog/listings/{listing_id}/snapshot", method: "post", operationId: "createCatalogListingSnapshot", guard: "catalog.ordering.enabled", emergencyGuard: "catalog.emergency_pause_new_orders", idempotencyScope: "catalog.checkout.snapshot.v1" },
  { path: "/v1/operator/catalog/listings/{listing_id}/visibility", method: "post", operationId: "updateCatalogListingVisibility", guard: "catalog.operator_visibility.enabled", idempotencyScope: "catalog.operator_visibility.v1" },
];
const V2_024_CATALOG_GUARDS = [
  "catalog.published_reads.enabled",
  "catalog.publish_apply.enabled",
  "catalog.ordering.enabled",
  "catalog.operator_visibility.enabled",
  "catalog.emergency_pause_new_orders",
];
const V2_024_CATALOG_PROBLEM_CODES = [
  "catalog.listing_not_found",
  "catalog.listing_not_published",
  "catalog.price_above_mrp",
  "catalog.stock_unavailable",
  "catalog.stock_unknown",
  "catalog.stale_version",
  "catalog.wrong_store_or_outlet",
  "catalog.publish_not_approved",
  "catalog.feature_disabled",
];
const V2_024_LEGACY_GUARD_REFERENCES = [
  "catalog.global_merge_enabled",
  "catalog.v2_writes_enabled",
  "catalog.checkout_snapshot_enabled",
  "catalog.inventory_balance_reservable",
];
const V2_024_FORBIDDEN_SCOPE_PATTERNS = [
  /\bV2-048\b/i, /\bglobal\s+catalog\b/i, /\bdedup(?:lication)?\s+platform\b/i, /\b(?:live\s+)?erp\s+(?:checkout(?:\s+authority)?|writeback|adapter|connector|integration|authority|source(?:\s+of\s+truth)?)\b/i, /\b(?:live\s+)?pos\s+(?:checkout(?:\s+authority)?|writeback|adapter|connector|integration|authority|source(?:\s+of\s+truth)?)\b/i, /\blocal[- ]agent\b/i, /\bFrappe\b/i, /\bERPNext\b/i, /\bPOSNext\b/i, /\bTally(?:\s+writeback)?\b/i, /\bODBC\b/i, /\bMeilisearch\b/i, /\bconnector\s+marketplace\b/i, /\bAI\s+direct[- ]publish\b/i, /\b(?:search(?:[-_\s]+engine)?(?:[-_\s]+)(?:authority|source[-_\s]+of[-_\s]+truth))\b/i, /\b(?:PhonePe\s+active\s+payments?|payments?\s+(?:provider|lifecycle))\b/i, /\border\s+lifecycle\b/i, /\b(?:picker|rider)\s+assignment\b/i, /\broute\s+optimization\b/i, /\b3PL\b/i, /\bautomatic\s+reconciliation\b/i, /\bstandalone\s+platform\s+admin\b/i,
];
const V2_024_FIXED_SCALE_QUANTITY_PATTERN = "^[0-9]+\\.[0-9]{3}$";
const V2_026_STEP_UP_ACTIONS_FIXTURE_PATH = "packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json";
const V2_026_AUTH_PROBLEM_CODES_FIXTURE_PATH = "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json";
const V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH = "packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json";
const V2_026_AUTH_PROBLEM_CODES = [
  { code: "auth.rate_limited", http_status: 429, producer: "Rate limiter" },
  { code: "auth.provider_unavailable_fail_closed", http_status: 503, producer: "OTP/number-intelligence/provider gate" },
  { code: "auth.device_risk_locked", http_status: 403, producer: "Device/session risk gate" },
  { code: "auth.invalid_phone_format", http_status: 400, producer: "OTP send" },
  { code: "auth.unsupported_client_version", http_status: 426, producer: "Version gate" },
  { code: "auth.otp_invalid", http_status: 400, producer: "Kratos proof handoff" },
  { code: "auth.otp_expired", http_status: 400, producer: "Kratos proof handoff" },
  { code: "auth.otp_max_attempts", http_status: 429, producer: "Kratos proof handoff" },
  { code: "auth.otp_risk_denied", http_status: 403, producer: "Proof send-policy gate" },
  { code: "auth.device_binding_failed", http_status: 403, producer: "Adapter/device proof" },
  { code: "auth.audit_unavailable", http_status: 503, producer: "Audit writer" },
  { code: "idempotency.key_reuse", http_status: 409, producer: "V2-004 idempotency layer" },
  { code: "auth.identity_session_invalid", http_status: 401, producer: "ZapnaAuthAdapter" },
  { code: "auth.identity_adapter_unavailable", http_status: 503, producer: "ZapnaAuthAdapter" },
  { code: "auth.identity_reauthentication_required", http_status: 403, producer: "ZapnaAuthAdapter" },
  { code: "auth.step_up_required", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_action_not_registered", http_status: 403, producer: "Registry guard" },
  { code: "auth.step_up_action_disabled", http_status: 403, producer: "Registry guard" },
  { code: "auth.capability_denied", http_status: 403, producer: "Capability guard" },
  { code: "auth.step_up_target_not_owned", http_status: 403, producer: "Target guard" },
  { code: "auth.step_up_target_mismatch", http_status: 403, producer: "Target guard" },
  { code: "auth.step_up_fresh_proof_required", http_status: 403, producer: "Step-up verify" },
  { code: "auth.step_up_fresh_proof_unavailable", http_status: 503, producer: "Proof provider/risk gate" },
  { code: "auth.step_up_nonce_mismatch", http_status: 403, producer: "Step-up verify/consume" },
  { code: "auth.step_up_proof_invalid", http_status: 400, producer: "Step-up verify" },
  { code: "auth.step_up_token_consumed", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_token_expired", http_status: 403, producer: "Protected route guard" },
  { code: "auth.step_up_unavailable", http_status: 503, producer: "Registry/KMS/DB/audit guard" },
  { code: "auth.sim_swap_risk", http_status: 403, producer: "Phone risk gate" },
  { code: "auth.recycled_number_risk", http_status: 403, producer: "Phone risk gate" },
  { code: "auth.case_required", http_status: 403, producer: "Support/admin guard" },
  { code: "auth.two_person_required", http_status: 403, producer: "Approval guard" },
  { code: "auth.two_person_same_actor_denied", http_status: 403, producer: "Approval guard" },
  { code: "auth.support_recovery_not_approved", http_status: 403, producer: "Support recovery guard" },
];
const V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES = new Set(V2_026_AUTH_PROBLEM_CODES.map((problem) => problem.code));
const V2_026_STEP_UP_ACTIONS = [
  { action_key: "account_delete", owner_spec_id: "V2-027", capability: "customer.account.delete", allowed_actor_types: ["customer"], proof_policy: "customer_otp_device", ttl_seconds: 180, target_binding: "actor", two_person_policy: "not_required", route_patterns: ["DELETE /v1/users/me"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "payment_method_remove", owner_spec_id: "V2-012", capability: "customer.payment_method.delete", allowed_actor_types: ["customer"], proof_policy: "customer_otp_device", ttl_seconds: 180, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["DELETE /v1/users/me/payment-methods/{token_id}"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "address_delete", owner_spec_id: "V2-010", capability: "customer.address.delete", allowed_actor_types: ["customer"], proof_policy: "customer_otp_device", ttl_seconds: 180, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["DELETE /v1/users/me/addresses/{address_id}"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "phone_number_change_commit", owner_spec_id: "V2-055", capability: "customer.phone.change", allowed_actor_types: ["customer"], proof_policy: "customer_old_and_new_phone_device", ttl_seconds: 120, target_binding: "actor", two_person_policy: "not_required", route_patterns: ["POST /v1/users/me/phone-change/{request_id}/commit"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "support_recovery_risk_unlock", owner_spec_id: "V2-026/V2-055", capability: "support.auth_recovery.risk_unlock", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "case", two_person_policy: "required", route_patterns: ["POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "payout_config_change", owner_spec_id: "V2-030", capability: "tenant.payout_config.write", allowed_actor_types: ["tenant_member", "platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "tenant", two_person_policy: "conditional_by_payload", route_patterns: ["PUT /v1/tenants/{tenant_id}/payout-config"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "platform_config_pricing_write", owner_spec_id: "V2-030/V2-039", capability: "platform.config.pricing.write", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "resource", two_person_policy: "required", route_patterns: ["PUT /v1/platform/config/pricing/{key}"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "team_member_suspend", owner_spec_id: "V2-030", capability: "platform.team.suspend", allowed_actor_types: ["platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 180, target_binding: "resource", two_person_policy: "conditional_by_payload", route_patterns: ["POST /v1/platform/team/{member_id}/suspend"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "two_person_approve", owner_spec_id: "V2-030", capability: "governance.approval.approve", allowed_actor_types: ["tenant_member", "platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/platform/admin-requests/{request_id}/approve"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "risk_list_write", owner_spec_id: "V2-043", capability: "risk.list.write", allowed_actor_types: ["platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "conditional_by_payload", route_patterns: ["POST /v1/admin/risk/lists/{list_id}/entries"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "legal_hold_write", owner_spec_id: "V2-052", capability: "legal_hold.write", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "case", two_person_policy: "required", route_patterns: ["POST /v1/admin/legal-holds"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "compliance_query_run", owner_spec_id: "V2-052", capability: "compliance.query.run", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "case", two_person_policy: "required", route_patterns: ["POST /v1/admin/compliance/queries"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "customer_data_export_download", owner_spec_id: "V2-053", capability: "customer.data_export.download", allowed_actor_types: ["customer"], proof_policy: "customer_otp_device", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/users/me/data-exports/{export_id}/download-session"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "session_logout_all", owner_spec_id: "V2-026", capability: "auth.session.logout_all_own", allowed_actor_types: ["customer", "tenant_member", "platform_member"], proof_policy: "customer_or_staff_strong", ttl_seconds: 120, target_binding: "actor", two_person_policy: "not_required", route_patterns: ["POST /v1/auth/logout-all", "DELETE /v1/auth/sessions/{session_id}"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "session_read_any", owner_spec_id: "V2-026", capability: "auth.session.read_any", allowed_actor_types: ["platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "case", two_person_policy: "not_required", route_patterns: ["GET /v1/auth/sessions"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "session_revoke_any", owner_spec_id: "V2-026", capability: "auth.session.revoke_any", allowed_actor_types: ["platform_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "case", two_person_policy: "not_required", route_patterns: ["DELETE /v1/auth/sessions/{session_id}", "POST /v1/auth/logout-all"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "customer_data_export_on_behalf", owner_spec_id: "V2-053", capability: "dpo.customer_export.on_behalf", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "case", two_person_policy: "required", route_patterns: ["POST /v1/admin/customer-data-exports/{request_id}/approve"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "tenant_data_export_download", owner_spec_id: "V2-061", capability: "tenant.data_export.download", allowed_actor_types: ["tenant_member", "platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "resource", two_person_policy: "required", route_patterns: ["POST /v1/operator/tenant-exports/{export_id}/download-session"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "csam_evidence_view", owner_spec_id: "V2-022", capability: "trust_safety.evidence.view", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 60, target_binding: "case", two_person_policy: "required", route_patterns: ["POST /v1/admin/trust-safety/evidence/{case_id}/view-session"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "gstn_credential_update", owner_spec_id: "V2-040", capability: "tenant.gstn_credentials.write", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "tenant", two_person_policy: "conditional_by_payload", route_patterns: ["PUT /v1/operator/gstn-credentials"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "network_policy_change", owner_spec_id: "V2-030", capability: "platform.network_policy.write", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "resource", two_person_policy: "required", route_patterns: ["PUT /v1/admin/network-policy/{policy_id}"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "v2_029_upload_disaster_restore", owner_spec_id: "V2-029", capability: "upload.backup", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "resource", two_person_policy: "required", route_patterns: ["CLI upload-recovery restore apply"], audit_event: "auth.step_up.consumed", registry_version: 1 },
  { action_key: "v2_029_upload_support_case_bind", owner_spec_id: "V2-029", capability: "upload.metadata_read", allowed_actor_types: ["platform_member"], proof_policy: "staff_strong_plus_two_person", ttl_seconds: 120, target_binding: "resource", two_person_policy: "required", route_patterns: ["CLI upload-access-provision bind"], audit_event: "auth.step_up.consumed", registry_version: 1 },
  { action_key: "catalog_import_apply", owner_spec_id: "V2-025", capability: "catalog.import.apply", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/catalog-import/runs/{import_run_id}/apply"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "catalog_import_approve", owner_spec_id: "V2-025", capability: "catalog.import.approve", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/catalog-import/runs/{import_run_id}/approve"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "catalog_import_repair", owner_spec_id: "V2-025", capability: "catalog.import.repair", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/catalog-import/runs/{import_run_id}/repair"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "commercial_configuration_activate", owner_spec_id: "V2-039", capability: "commercial.configuration.activate", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/operator/commercial-configuration/activations"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "mapping_profile_activate", owner_spec_id: "V2-035", capability: "mapping.profile.activate", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/mapping/profiles/{mapping_profile_id}/activate"], audit_event: "auth.step_up.denied", registry_version: 1 },
  { action_key: "mapping_profile_revoke", owner_spec_id: "V2-035", capability: "mapping.profile.revoke", allowed_actor_types: ["tenant_member"], proof_policy: "staff_totp_or_webauthn", ttl_seconds: 120, target_binding: "resource", two_person_policy: "not_required", route_patterns: ["POST /v1/mapping/profiles/{mapping_profile_id}/revoke"], audit_event: "auth.step_up.denied", registry_version: 1 },
];
const V2_026_STEP_UP_ACTION_BY_KEY = new Map(V2_026_STEP_UP_ACTIONS.map((action) => [action.action_key, action]));
const V2_026_ALLOWED_NON_HTTP_STEP_UP_OPERATIONS = new Map([
  ["v2_029_upload_disaster_restore", new Set(["CLI upload-recovery restore apply"])],
  ["v2_029_upload_support_case_bind", new Set(["CLI upload-access-provision bind"])],
]);
const V2_026_BLOCKED_STEP_UP_ACTION_KEYS = [
  "account_merge",
  "dpdp_erasure_request",
  "dpdp_export_request",
  "dpdp_export_download",
  "dpdp_dpo_approve",
  "dpdp_job_replay",
];
const V2_026_AUTH_METADATA_ROUTES = new Set([
  "POST /v1/auth/otp/send",
  "POST /v1/auth/otp/verify",
  "POST /v1/auth/session/context",
  "POST /v1/auth/logout",
  "POST /v1/auth/logout-all",
  "GET /v1/auth/sessions",
  "DELETE /v1/auth/sessions/{session_id}",
  "POST /v1/auth/step-up/challenges",
  "POST /v1/auth/step-up/challenges/{challenge_id}/verify",
  "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock",
]);
const V2_026_AUTH_SECURITY_EVENT_LITERALS = [
  "auth.otp.requested",
  "auth.otp.verified",
  "auth.otp.failed",
  "auth.identity_adapter.accepted",
  "auth.identity_adapter.denied",
  "auth.identity_adapter.reconciled",
  "auth.identity_adapter.validated",
  "auth.step_up.challenge_created",
  "auth.step_up.challenge_denied",
  "auth.step_up.proof_verified",
  "auth.step_up.denied",
  "auth.step_up.consumed",
  "auth.two_person.requested",
  "auth.two_person.approved",
  "auth.support_recovery.opened",
  "auth.support_recovery.executed",
  "auth.support_recovery.rolled_back",
  "auth.raw_phone_accessed",
  "auth.registry.changed",
  "auth.capability.allowed",
  "auth.capability.denied",
  "auth.protected_action.allowed",
  "auth.protected_action.denied",
  "auth.session.revoked",
];
const V2_026_BACKEND_AUTH_NON_PROBLEM_LITERALS = new Set([
  "auth.sub",
  "auth.context",
  "auth.context.concurrent",
  "auth.audit.write",
  "auth.identity_adapter.validate",
  "auth.identity_adapter.context",
  "auth.device_binding.seed",
  "auth.number_intelligence.check",
  "auth.otp.dispatch.enqueue",
  "auth.otp.send",
  "auth.security_event.read",
  "auth.security_event.write",
  "auth.otp.decision.lookup",
  "auth.otp.provider_accepted.write",
  "auth.otp.provider_unavailable.read",
  "auth.otp.provider_unavailable.write",
  "auth.otp.send_decision.write",
  "auth.otp.verify",
  "auth.otp.verified_handoff.read",
  "auth.otp.verified_handoff.write",
  "auth.session.active_device_count",
  "auth.session.context",
  "auth.session.list",
  "auth.session.lookup",
  "auth.session.logout",
  "auth.session.logout.local_revoke",
  "auth.session.logout_all",
  "auth.session.logout_all.local_revoke",
  "auth.session.logout_all_own",
  "auth.session.logout_current",
  "auth.session.read_any",
  "auth.session.revoke.local_revoke",
  "auth.session.revoke_any",
  "auth.step_up.device_status.fixture",
  "auth.step_up.challenge.create",
  "auth.step_up.proof.verify",
  "auth.step_up.token.consume",
  "auth.step_up.token.issue",
  "auth.step_up.verify",
  "auth.support_recovery.assert_case",
  "auth.support_recovery.assert_device",
  "auth.support_recovery.assert_event",
  "auth.support_recovery.assert_two_person",
  "auth.support_recovery.case_fixture",
  "auth.support_recovery.device_fixture",
  "auth.support_recovery.lookup_two_person",
  "auth.support_recovery.rollback",
  "auth.support_recovery.two_person_fixture",
  "auth.two_person.case_proof_use_rls_test",
  "auth.two_person.case_rls_test",
  "auth.two_person.consume",
  "auth.two_person.proof_fixture",
  "auth.two_person.registry_fixture",
  "auth.two_person.require",
  "auth.telemetry",
  ...V2_026_AUTH_SECURITY_EVENT_LITERALS,
  ...V2_026_STEP_UP_ACTIONS.map((action) => action.audit_event),
  ...V2_026_STEP_UP_ACTIONS.map((action) => action.capability),
]);
const V2_026_REQUIRED_OPENAPI_AUTH_ROUTES = new Set([
  "POST /v1/auth/otp/send",
  "POST /v1/auth/otp/verify",
  "POST /v1/auth/session/context",
  "POST /v1/auth/logout",
  "POST /v1/auth/logout-all",
]);
const V2_026_RAW_SECRET_KEYS = [
  "refresh_token",
  "refreshToken",
  "session_cookie",
  "sessionCookie",
  "bearer_token",
  "bearerToken",
  "raw_otp",
  "rawOtp",
  "verification_code",
  "verificationCode",
  "client_secret",
  "clientSecret",
  "private_key",
  "privateKey",
];
const V2_026_BACKEND_ACTION_LITERAL_ROOTS = [
  "services/core/internal/authstepup",
];
const V2_026_BACKEND_ACTION_LITERAL_EXEMPT_PATHS = new Set([
  "services/core/internal/authstepup/generated_actions.go",
  "services/core/internal/authstepup/generated_actions_test.go",
]);
const V2_026_BACKEND_BLOCKED_ACTION_LITERAL_EXEMPT_PATHS = new Set([
  "services/core/internal/authstepup/registry_test.go",
]);
const V2_026_SHARED_AUTHZ_HELPER_EXEMPT_PATHS = new Set([
  "services/core/internal/authstepup/authorizer_test.go",
  "services/core/internal/authstepup/testfixtures/fixtures.go",
]);
const V2_026_DIRECT_TARGET_AUTHZ_EXEMPT_PATHS = new Set([
  ...V2_026_SHARED_AUTHZ_HELPER_EXEMPT_PATHS,
  "services/core/internal/authstepup/challenge_test.go",
  "services/core/internal/authstepup/logout_handlers_test.go",
  "services/core/internal/authstepup/proof_verify_test.go",
  "services/core/internal/authstepup/protected_route_guard_test.go",
  "services/core/internal/authstepup/protected_resource_route_authorization_test.go",
  "services/core/internal/authstepup/session_list_test.go",
  "services/core/internal/authstepup/target_guard_test.go",
  "services/core/internal/authstepup/target_loader.go",
  "services/core/internal/authstepup/target_loader_test.go",
]);
const V2_026_CLIENT_ANALYTICS_INVALID_CASES = [
  { name: "secure_storage_only", field: "step_up_token", error: "raw_step_up_token_disallowed" },
  { name: "local_cache_raw_phone_rejection", field: "phone_number", error: "raw_phone_disallowed" },
  { name: "nested_raw_phone_rejection", field: "phone_number", error: "raw_phone_disallowed" },
  { name: "old_runtime_typed_upgrade_error", field: "unknown_problem_code", error: "unknown_auth_problem_code_requires_upgrade" },
  { name: "same_device_continuation_after_restart", field: "raw_device_secret", error: "raw_device_secret_disallowed" },
  { name: "offline_high_risk_queue_denial", field: "queued_step_up_token", error: "offline_high_risk_queue_disallowed" },
  { name: "otp_value_rejection", field: "otp", error: "raw_otp_disallowed" },
  { name: "target_id_rejection", field: "target_id", error: "raw_target_id_disallowed" },
  { name: "nonce_rejection", field: "nonce", error: "raw_nonce_disallowed" },
  { name: "webauthn_payload_rejection", field: "webauthn_payload", error: "raw_webauthn_payload_disallowed" },
  { name: "full_ip_rejection", field: "full_ip", error: "full_ip_disallowed" },
];
const V2_026_CLIENT_ANALYTICS_RAW_KEY_ERRORS = {
  step_up_token: "raw_step_up_token_disallowed",
  queued_step_up_token: "offline_high_risk_queue_disallowed",
  phone_number: "raw_phone_disallowed",
  raw_device_secret: "raw_device_secret_disallowed",
  raw_otp: "raw_otp_disallowed",
  otp: "raw_otp_disallowed",
  otp_code: "raw_otp_disallowed",
  verification_code: "raw_otp_disallowed",
  target_id: "raw_target_id_disallowed",
  nonce: "raw_nonce_disallowed",
  challenge_nonce: "raw_nonce_disallowed",
  webauthn_payload: "raw_webauthn_payload_disallowed",
  full_ip: "full_ip_disallowed",
  ip_address: "full_ip_disallowed",
  raw_ip: "full_ip_disallowed",
};
const V2_026_BACKEND_AUTH_PROBLEM_LITERAL_ROOTS = [
  "services/core/cmd/core",
  "services/core/internal/api",
  "services/core/internal/apiversioning",
  "services/core/internal/authstepup",
  "services/core/internal/authz",
  "services/core/internal/httpserver",
];
const V2_026_BACKEND_AUTH_PROBLEM_LITERAL_EXEMPTIONS = new Map([
  ["services/core/internal/api/problem.go", new Set([
    "auth.missing",
    "auth.invalid_token",
    "auth.token_expired",
  ])],
  ["services/core/internal/api/openapi_test.go", new Set([
    "auth.missing",
    "auth.invalid_token",
    "auth.token_expired",
  ])],
  ["services/core/internal/authstepup/adapter_context_store.go", new Set([
    "auth.identity_adapter.read_only",
  ])],
  ["services/core/internal/authstepup/registry_test.go", new Set([
    "auth.test",
    "auth.registry.unlisted",
  ])],
]);
const V2_026_IMPLEMENTED_STEP_UP_ROUTE_INVENTORY = new Set([
  "POST /v1/auth/logout-all:session_logout_all",
  "DELETE /v1/auth/sessions/{session_id}:session_logout_all",
  "GET /v1/auth/sessions:session_read_any",
  "DELETE /v1/auth/sessions/{session_id}:session_revoke_any",
  "POST /v1/auth/logout-all:session_revoke_any",
  "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock:support_recovery_risk_unlock",
  "POST /v1/catalog-import/runs/{import_run_id}/apply:catalog_import_apply",
  "POST /v1/catalog-import/runs/{import_run_id}/approve:catalog_import_approve",
  "POST /v1/catalog-import/runs/{import_run_id}/repair:catalog_import_repair",
  "POST /v1/operator/commercial-configuration/activations:commercial_configuration_activate",
  "POST /v1/mapping/profiles/{mapping_profile_id}/activate:mapping_profile_activate",
  "POST /v1/mapping/profiles/{mapping_profile_id}/revoke:mapping_profile_revoke",
]);

export async function buildGeneratedClient(root) {
  const openapi = await readJson(join(root, OPENAPI_PATH));
  const sourceText = await readFile(join(root, OPENAPI_PATH), "utf8");
  const clientSource = await renderOpenAPITypeScript(root);
  const outputHash = sha256(clientSource);
  const operations = collectOperations(openapi);
  const packageJson = await readJson(join(root, CLIENT_PACKAGE_PATH));
  const apiMajor = inferAPIMajor(openapi);
  const manifest = {
    schema_version: "openapi-client-manifest.v1",
    source: OPENAPI_PATH,
    source_sha256: sha256(sourceText),
    generator: {
      name: "openapi-typescript",
      version: OPENAPI_TYPESCRIPT_VERSION
    },
    package: {
      name: "@zapna/api-client-ts",
      version: packageJson.version
    },
    api_major: apiMajor,
    output_files: [
      {
        path: GENERATED_PATH,
        sha256: outputHash
      }
    ],
    operation_count: operations.length,
    compatibility_snapshot_sha256: sha256(stableStringify(operations)),
    react_query_version: "5.80.7",
    commit_sha_policy: "source_commit_or_release_candidate",
    openapi_commit_sha_policy: "source_commit_or_release_candidate",
    publication_state: "generated"
  };

  return { clientSource, manifest };
}

export async function writeGeneratedClient(root) {
  const generated = await buildGeneratedClient(root);
  await writeText(join(root, GENERATED_PATH), generated.clientSource);
  await writeText(join(root, MANIFEST_PATH), `${JSON.stringify(generated.manifest, null, 2)}\n`);
  return generated;
}

export async function lintOpenAPI(root, specOverride) {
  const checks = [];
  const openapi = await readJson(join(root, OPENAPI_PATH));
  const rateLimitPolicyRecords = await collectCommittedRateLimitPolicies(root);
  const rateLimitPolicyVersionFindings = collectRateLimitPolicyVersionFindings(rateLimitPolicyRecords);
  const validRateLimitPolicies = new Map(
    rateLimitPolicyRecords
      .filter((policy) => isValidCommittedRateLimitPolicy(policy))
      .map((policy) => [policy.policyKey, policy]),
  );
  const spec = specOverride ?? requestedSpec();
  checks.push(redoclyCheck(root));
  checks.push(check(openapi.openapi === "3.1.0", "API-LINT-OPENAPI-VERSION", "OpenAPI snapshot uses 3.1.0.", "Set openapi to 3.1.0.", [OPENAPI_PATH]));
  checks.push(check(Boolean(openapi.info?.["x-owner"]), "API-LINT-OWNER", "OpenAPI info owner metadata is present.", "Add info.x-owner.", [OPENAPI_PATH]));
  checks.push(check(rateLimitPolicyRecords.length > 0, "API-LINT-RATE-LIMIT-POLICY-SOURCE", "Committed rate-limit policy keys are discoverable.", "Add committed api_rate_limit_policy seed/config.", ["services/core/migrations", "services/core/config/api_rate_limit_policy.v1.json"]));
  checks.push({
    code: "API-LINT-RATE-LIMIT-POLICY-VERSION",
    status: rateLimitPolicyVersionFindings.length === 0 ? "pass" : "fail",
    message: rateLimitPolicyVersionFindings.length === 0
      ? "Every committed rate-limit policy declares a stable matching policy_version."
      : `Invalid committed rate-limit policy_version evidence: ${rateLimitPolicyVersionFindings.map((finding) => `${finding.policy_key} in ${finding.source}`).join(", ")}.`,
    owner: "SRE",
    action: rateLimitPolicyVersionFindings.length === 0 ? "No action required." : "Declare a positive policy_version matching the policy key .vN suffix in committed rate-limit policy config or migrations.",
    paths: ["services/core/migrations", "services/core/config/api_rate_limit_policy.v1.json"],
    findings: rateLimitPolicyVersionFindings,
  });

  if (spec === "V2-050") {
    const servicePath = join(root, SERVICE_OPENAPI_PATH);
    const serviceContract = existsSync(servicePath) ? await readJson(servicePath) : openapi;
    const missingMetaRoutes = REQUIRED_V2_050_META_ROUTES.filter((path) => !serviceContract.paths?.[path]);
    checks.push(check(missingMetaRoutes.length === 0, "API-LINT-V2-050-META-ROUTES", "All required V2-050 stable meta routes are present.", `Missing required V2-050 stable meta routes: ${missingMetaRoutes.join(", ")}.`, [OPENAPI_PATH]));
    const enumViolations = findOpenAPIEnumModeViolations(openapi);
    checks.push(check(enumViolations.length === 0, "API-LINT-V2-050-ENUM-MODE", "Every OpenAPI enum declares x-zapna-enum-mode.", `Missing or invalid x-zapna-enum-mode: ${enumViolations.map((item) => item.location).join(", ")}.`, [OPENAPI_PATH]));
  }
  if (spec === "V2-026") {
    checks.push(...await collectV2026AuthSurfaceChecks(root, openapi));
  }
  if (spec === "V2-024") {
    checks.push(...await collectV2024CatalogContractChecks(root, openapi));
    checks.push(...await collectV2024CatalogGuardChecks(root));
  }
  if (spec === "V2-029") {
    checks.push(...await collectV2029UploadContractChecks(root, openapi));
  }
  if (spec === "V2-033") {
    checks.push(...await collectV2033ImportParserContractChecks(root, openapi));
  }

  for (const [path, item] of Object.entries(openapi.paths ?? {})) {
    const { code: routeRootCode, label: routeRootLabel } = apiRouteRootGateMetadata(spec);
    const routeRootAllowed = isAllowedAPIPath(path, spec) || isRetiredV2050CompatibilityAliasPath(path, item, spec);
    checks.push(check(routeRootAllowed, routeRootCode, `${path} uses an allowed ${routeRootLabel} route root.`, `${path} is not an allowed ${routeRootLabel} route root.`, [OPENAPI_PATH]));
    for (const [method, operation] of Object.entries(item)) {
      if (!isHTTPMethod(method)) continue;
      const opPath = `${path} ${method.toUpperCase()}`;
      checks.push(check(Boolean(operation.operationId), "API-LINT-OPERATION-ID", `${opPath} has operationId.`, `${opPath} must define operationId.`, [OPENAPI_PATH]));
      for (const extension of [
        "x-zapna-tenant-source",
        "x-zapna-auth-class",
        "x-zapna-capability",
        "x-zapna-object-auth",
        "x-zapna-rate-limit",
        "x-zapna-audit-event",
        "x-zapna-error-codes",
        "x-zapna-generated-client-tag",
        "x-zapna-package-export",
        "x-zapna-internal",
        "x-zapna-hidden",
      ]) {
        checks.push(check(operation[extension] !== undefined, "API-LINT-V2-004-METADATA", `${opPath} has ${extension}.`, `${opPath} must define ${extension}.`, [OPENAPI_PATH]));
      }
      const metadataFindings = collectV2004MetadataValueFindings(opPath, operation);
      checks.push({
        code: "API-LINT-V2-004-METADATA-VALUE",
        status: metadataFindings.length === 0 ? "pass" : "fail",
        message: metadataFindings.length === 0
          ? `${opPath} metadata extension values are non-empty and stable.`
          : `${opPath} has invalid V2-004 metadata values: ${metadataFindings.map((finding) => finding.extension).join(", ")}.`,
        owner: "Backend",
        action: metadataFindings.length === 0 ? "No action required." : "Use stable V2-004 metadata enum values and non-empty stable literals.",
        paths: [OPENAPI_PATH],
        findings: metadataFindings,
      });
      const securityFindings = collectV2004SecurityFindings(openapi, opPath, operation);
      checks.push({
        code: "API-LINT-V2-004-SECURITY",
        status: securityFindings.length === 0 ? "pass" : "fail",
        message: securityFindings.length === 0
          ? `${opPath} OpenAPI security requirements match auth class.`
          : `${opPath} OpenAPI security requirements do not match auth class: ${securityFindings.map((finding) => finding.message).join("; ")}`,
        owner: "Security",
        action: securityFindings.length === 0 ? "No action required." : "Add matching components.securitySchemes entries and operation.security requirements for protected routes.",
        paths: [OPENAPI_PATH],
        findings: securityFindings,
      });
      const problemCodeSchemaFindings = collectV2004ProblemCodeSchemaFindings(openapi, opPath, operation);
      checks.push({
        code: "API-LINT-V2-004-PROBLEM-CODE-SCHEMA",
        status: problemCodeSchemaFindings.length === 0 ? "pass" : "fail",
        message: problemCodeSchemaFindings.length === 0
          ? `${opPath} route error codes are represented by ProblemEnvelope.code.`
          : `${opPath} route error codes missing from ProblemEnvelope.code: ${problemCodeSchemaFindings.map((finding) => finding.code ?? finding.location).join(", ")}.`,
        owner: "Backend",
        action: problemCodeSchemaFindings.length === 0 ? "No action required." : "Add stable problem-code specs before declaring route x-zapna-error-codes.",
        paths: [OPENAPI_PATH, "services/core/internal/api/problem.go"],
        findings: problemCodeSchemaFindings,
      });
      const exampleFindings = collectV2004ExampleFindings(opPath, operation);
      checks.push({
        code: "API-LINT-V2-004-EXAMPLES",
        status: exampleFindings.length === 0 ? "pass" : "fail",
        message: exampleFindings.length === 0
          ? `${opPath} publishes safe operation and media examples.`
          : `${opPath} has missing or unsafe OpenAPI examples: ${exampleFindings.map((finding) => finding.message).join("; ")}.`,
        owner: "Backend",
        action: exampleFindings.length === 0 ? "No action required." : "Add deterministic no-secret/no-PII operation, request, and response examples.",
        paths: [OPENAPI_PATH, "services/core/internal/api/route_record.go", "services/core/internal/api/openapi.go"],
        findings: exampleFindings,
      });
      const requiresIdempotency = (["post", "put", "patch", "delete"].includes(method.toLowerCase()) || path.startsWith("/v1/webhooks/")) &&
        !(spec === "V2-026" && method.toLowerCase() === "post" && path === "/v1/auth/session/context");
      if (requiresIdempotency) {
        const v2033StableScope = method.toLowerCase() === "post" &&
          path === "/v1/imports/parse-runs" &&
          operation["x-zapna-idempotency-scope"] === "import_parser.parse_run.create";
        const operatorImportRoute = V2_050_OPERATOR_IMPORT_CONSUMER_SPEC_IDS.has(spec) &&
          V2_050_OPERATOR_IMPORT_ROUTE_PATHS.has(path);
        const expectedOperatorImportScope = operatorImportRoute
          ? V2_050_OPERATOR_IMPORT_IDEMPOTENCY_SCOPES.get(`${method.toLowerCase()} ${path}`)
          : undefined;
        const hasStableScope = operatorImportRoute
          ? expectedOperatorImportScope !== undefined &&
            operation["x-zapna-idempotency-scope"] === expectedOperatorImportScope
          : isValidIdempotencyScope(operation["x-zapna-idempotency-scope"]) || v2033StableScope;
        checks.push(check(hasStableScope, "API-LINT-V2-004-IDEMPOTENCY", `${opPath} has a stable idempotency scope.`, `${opPath} must define the stable scope owned by its foundation contract.`, [OPENAPI_PATH]));
        const usesProviderEventKey = operation["x-zapna-auth-class"] === "provider_signature";
        if (!usesProviderEventKey) {
          checks.push(check(hasRequiredIdempotencyKeyParameter(operation, openapi), "API-LINT-V2-004-IDEMPOTENCY-KEY", `${opPath} exposes required Idempotency-Key header.`, `${opPath} must expose Idempotency-Key as a required header parameter for mutating HTTP idempotency.`, [OPENAPI_PATH]));
        }
      }
      if (isListOperation(operation)) {
        checks.push(check(isValidPaginationMetadata(operation["x-zapna-pagination"]), "API-LINT-V2-004-PAGINATION", `${opPath} has pagination metadata.`, `${opPath} pagination metadata must describe cursor fields, default sort, max limit, and filters.`, [OPENAPI_PATH]));
      }
      const rateLimitPolicy = validRateLimitPolicies.get(operation["x-zapna-rate-limit"]);
      checks.push({
        code: "API-LINT-RATE-LIMIT-POLICY",
        status: rateLimitPolicy ? "pass" : "fail",
        message: rateLimitPolicy
          ? `${opPath} references committed rate-limit policy ${rateLimitPolicy.policyKey} version ${rateLimitPolicy.policyVersion}.`
          : `${opPath} references unknown or invalid x-zapna-rate-limit policy ${operation["x-zapna-rate-limit"]}.`,
        owner: "Backend",
        action: rateLimitPolicy ? "No action required." : "Add committed api_rate_limit_policy seed/config with matching policy_version evidence.",
        paths: [OPENAPI_PATH, "services/core/migrations", "services/core/config/api_rate_limit_policy.v1.json"],
        policy_key: operation["x-zapna-rate-limit"],
        policy_version: rateLimitPolicy?.policyVersion ?? null,
        policy_source: rateLimitPolicy?.source ?? null,
      });
      const problemResponses = Object.entries(operation.responses ?? {})
        .filter(([status]) => status === "default" || !status.startsWith("2"));
      if (problemResponses.length === 0) {
        checks.push(check(false, "API-LINT-PROBLEM-REF", `${opPath} defines a default or non-2xx problem envelope response.`, `${opPath} must define a default or non-2xx response with application/problem+json ProblemEnvelope.`, [OPENAPI_PATH]));
      }
      for (const [status, response] of problemResponses) {
        if (status !== "default" && status.startsWith("2")) continue;
        const problemRef = response?.content?.["application/problem+json"]?.schema?.["$ref"];
        checks.push(check(problemRef === "#/components/schemas/ProblemEnvelope", "API-LINT-PROBLEM-REF", `${opPath} ${status} uses shared problem envelope.`, `${opPath} ${status} response must reference ProblemEnvelope with application/problem+json.`, [OPENAPI_PATH]));
      }
      if (path.startsWith("/v1/webhooks/")) {
        const isProviderPath = isProviderWebhookPath(path);
        const isCatchAll = /^\/v1\/webhooks\/\{provider\}\/\{event_family\}/.test(path);
        const usesProviderSignature = operation["x-zapna-auth-class"] === "provider_signature" && operation.security?.some((entry) => Object.hasOwn(entry, "ProviderSignatureAuth"));
        const usesBearer = operation.security?.some((entry) => Object.hasOwn(entry, "BearerAuth") || Object.hasOwn(entry, "bearerAuth"));
        checks.push(check(isProviderPath, "API-LINT-PROVIDER-WEBHOOK-PATH", `${opPath} uses provider webhook namespace.`, `${opPath} must live under /v1/webhooks/{provider}/*; immutable callback exceptions require V2-050 evidence.`, [OPENAPI_PATH]));
        checks.push(check(!isCatchAll, "API-LINT-PROVIDER-NO-CATCHALL", `${opPath} is not an active provider event-family catch-all.`, `${opPath} must not register /v1/webhooks/{provider}/{event_family}.`, [OPENAPI_PATH]));
        checks.push(check(usesProviderSignature, "API-LINT-PROVIDER-SIGNATURE", `${opPath} uses ProviderSignatureAuth.`, `${opPath} must use ProviderSignatureAuth and provider_signature auth class.`, [OPENAPI_PATH]));
        checks.push(check(!usesBearer, "API-LINT-PROVIDER-NO-BEARER", `${opPath} does not use bearer auth for provider authority.`, `${opPath} must not use bearer Authorization for provider webhook authority.`, [OPENAPI_PATH]));
      }
    }
  }
  return checks;
}

export async function checkDrift(root) {
  const checks = [];
  const serviceBaselinePresent = await fileExists(join(root, SERVICE_COMPAT_BASELINE_PATH));
  checks.push(check(
    serviceBaselinePresent,
    "DRIFT-API-SERVICE-COMPAT-BASELINE",
    "The released full-service compatibility baseline is present.",
    "Restore the released full-service compatibility baseline; ordinary generation cannot initialize or refresh it.",
    [SERVICE_COMPAT_BASELINE_PATH],
  ));
  if (serviceBaselinePresent) {
    const serviceBaselineText = await readFile(join(root, SERVICE_COMPAT_BASELINE_PATH), "utf8");
    checks.push(check(
      sha256(serviceBaselineText) === FROZEN_SERVICE_COMPAT_BASELINE_SHA256,
      "DRIFT-API-FROZEN-SERVICE-BASELINE",
      "The released full-service compatibility baseline has not been refreshed.",
      "Restore the released full-service baseline; changes require an explicit API release lifecycle.",
      [SERVICE_COMPAT_BASELINE_PATH],
    ));
  }
  const emitted = await emitOpenAPIToTemp(root);
  const emittedDocument = projectDeferredV2024ServiceOpenAPI(JSON.parse(emitted));
  const emittedProjected = `${stringifyGoJSON(emittedDocument)}\n`;
  const filtered = `${JSON.stringify(filterStorefrontOpenAPI(emittedDocument), null, 2)}\n`;
  const committedService = await readFile(join(root, SERVICE_OPENAPI_PATH), "utf8");
  const committed = await readFile(join(root, OPENAPI_PATH), "utf8");
  checks.push(check(emittedProjected === committedService, "DRIFT-OPENAPI-SERVICE-SNAPSHOT", "Committed full service snapshot matches the projected Go emitter.", "Run corepack pnpm api:generate.", [SERVICE_OPENAPI_PATH, "services/core"]));
  checks.push(check(filtered === committed, "DRIFT-OPENAPI-SNAPSHOT", "Committed storefront snapshot matches the visibility-filtered Go emitter.", "Run corepack pnpm api:generate.", [OPENAPI_PATH, SERVICE_OPENAPI_PATH]));

  if (await fileExists(join(root, LEGACY_OPENAPI_ALIAS_PATH))) {
    const legacy = await readFile(join(root, LEGACY_OPENAPI_ALIAS_PATH), "utf8");
    checks.push(check(legacy === committed, "DRIFT-OPENAPI-LEGACY-ALIAS", "Legacy core.v1 OpenAPI alias matches V2-050 source artifact.", "Run corepack pnpm api:generate.", [LEGACY_OPENAPI_ALIAS_PATH, OPENAPI_PATH]));
  }
  if (await fileExists(join(root, COMPAT_BASELINE_PATH)) && await fileExists(join(root, LEGACY_COMPAT_ALIAS_PATH))) {
    const baseline = await readFile(join(root, COMPAT_BASELINE_PATH), "utf8");
    const legacyBaseline = await readFile(join(root, LEGACY_COMPAT_ALIAS_PATH), "utf8");
    checks.push(check(legacyBaseline === baseline, "DRIFT-OPENAPI-COMPAT-ALIAS", "Legacy core.v1 compatibility baseline alias matches V2-050 baseline.", "Copy the V2-050 compatibility baseline to the legacy alias.", [LEGACY_COMPAT_ALIAS_PATH, COMPAT_BASELINE_PATH]));
    checks.push(check(sha256(baseline) === FROZEN_STOREFRONT_COMPAT_BASELINE_SHA256, "DRIFT-OPENAPI-FROZEN-STOREFRONT-BASELINE", "The frozen V2-050 storefront baseline was not refreshed to conceal a boundary correction.", "Restore the released storefront baseline; changes require the V2-050 major-version or emergency-exception process.", [COMPAT_BASELINE_PATH]));
  }

  const generated = await buildGeneratedClient(root);
  const committedClient = await readFile(join(root, GENERATED_PATH), "utf8");
  const committedManifest = await readFile(join(root, MANIFEST_PATH), "utf8");
  checks.push(check(committedClient === generated.clientSource, "DRIFT-API-CLIENT", "Generated TypeScript client is current.", "Run corepack pnpm api:generate.", [GENERATED_PATH]));
  checks.push(check(committedManifest === `${JSON.stringify(generated.manifest, null, 2)}\n`, "DRIFT-API-MANIFEST", "OpenAPI client manifest is current.", "Run corepack pnpm api:generate.", [MANIFEST_PATH]));
  if (requestedSpec() === "V2-026") {
    checks.push(...await collectV2026GeneratedArtifactChecks(root));
  }
  if (requestedSpec() === "V2-033") {
    checks.push(...await collectV2033ImportParserContractChecks(root, JSON.parse(committed)));
  }
  return checks;
}

export async function checkCompatibility(root, spec = requestedSpec()) {
  if (!(await fileExists(join(root, COMPAT_BASELINE_PATH)))) {
    return [
      {
        code: "DRIFT-API-COMPAT-BASELINE",
        status: "fail",
        message: "OpenAPI compatibility baseline is missing.",
        owner: "Backend",
        action: "Create the released compatibility baseline before running api:compat.",
        paths: [COMPAT_BASELINE_PATH],
      },
    ];
  }

  const baselineText = await readFile(join(root, COMPAT_BASELINE_PATH), "utf8");
  const baseline = JSON.parse(baselineText);
  const current = await readJson(join(root, OPENAPI_PATH));
  const serviceArtifactPresent = await fileExists(join(root, SERVICE_OPENAPI_PATH));
  const serviceBaselinePresent = await fileExists(join(root, SERVICE_COMPAT_BASELINE_PATH));
  if (serviceArtifactPresent && !serviceBaselinePresent) {
    return [
      {
        code: "DRIFT-API-SERVICE-COMPAT-BASELINE",
        status: "fail",
        message: "Full-service OpenAPI compatibility baseline is missing.",
        owner: "Backend",
        action: "Restore the released full-service baseline. Ordinary generation must not initialize or refresh compatibility authority.",
        paths: [SERVICE_COMPAT_BASELINE_PATH, SERVICE_OPENAPI_PATH],
      },
    ];
  }
  const serviceCurrent = serviceArtifactPresent
    ? await readJson(join(root, SERVICE_OPENAPI_PATH))
    : current;
  const removedOperationIDs = collectOperationDetails(baseline)
    .filter((operation) => !collectOperationDetails(current).some((candidate) => candidate.key === operation.key))
    .map((operation) => operation.operationId)
    .filter(Boolean);
  const usedOperationIDs = await findSourceOperationIDUsage(root, removedOperationIDs);
  const classification = classifyOpenAPIChange(baseline, current, spec, { serviceCurrent, usedOperationIDs });
  const serviceClassification = serviceBaselinePresent
    ? classifyOpenAPIChange(await readJson(join(root, SERVICE_COMPAT_BASELINE_PATH)), serviceCurrent, spec)
    : { change_class: "none", changes: [] };
  const requiredResponseException = await classifyLiveV2033RequiredResponseException(root, {
    service: serviceCurrent,
    storefront: current,
  });
  const v2024Compatibility = await classifyLiveV2024Compatibility(root, {
    service: serviceCurrent,
    storefront: current,
  });
  const requiredResponseEvidenceKeys = new Set(
    requiredResponseException.required_response_exception_changes.map(v2033RequiredResponseEvidenceKey),
  );
  const v2024ResponseEvidenceKeys = new Set(
    v2024Compatibility.response.required_response_exception_changes.map(v2024CompatibilityEvidenceKey),
  );
  const v2024HeaderEvidenceKeys = new Set(
    v2024Compatibility.header.publish_header_migration_changes.map(v2024CompatibilityEvidenceKey),
  );
  const v2024RequestEvidenceKeys = new Set(
    v2024Compatibility.request.publish_request_migration_changes.map(v2024CompatibilityEvidenceKey),
  );
  const emergencyAllowed = await emergencyExceptionAllowed(root);
  const trailerBreakingAllowed = emergencyAllowed.allowed ||
    introducesHigherAPIMajor(baseline, current) ||
    v2024Compatibility.header.publish_header_migration_state === "applicable" ||
    v2024Compatibility.request.publish_request_migration_state === "applicable";
  const enumViolations = findOpenAPIEnumModeViolations(current);
  const blockingChanges = classification.changes.filter((change) =>
    change.change_class === "breaking" &&
    !change.compatibility_exempt &&
    !requiredResponseEvidenceKeys.has(v2033RequiredResponseEvidenceKey({ surface: "storefront", ...change })) &&
    !v2024ResponseEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "storefront", ...change })) &&
    !v2024HeaderEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "storefront", ...change })) &&
    !v2024RequestEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "storefront", ...change })));
  const blockingServiceChanges = serviceClassification.changes.filter((change) =>
    change.change_class === "breaking" &&
    !change.compatibility_exempt &&
    !requiredResponseEvidenceKeys.has(v2033RequiredResponseEvidenceKey({ surface: "service", ...change })) &&
    !v2024ResponseEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "service", ...change })) &&
    !v2024HeaderEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "service", ...change })) &&
    !v2024RequestEvidenceKeys.has(v2024CompatibilityEvidenceKey({ surface: "service", ...change })));
  const failures = [];
  if (serviceArtifactPresent && sha256(baselineText) !== FROZEN_STOREFRONT_COMPAT_BASELINE_SHA256) {
    failures.push("the frozen V2-050 storefront compatibility baseline was refreshed");
  }
  if (serviceBaselinePresent) {
    const serviceBaselineText = await readFile(join(root, SERVICE_COMPAT_BASELINE_PATH), "utf8");
    if (sha256(serviceBaselineText) !== FROZEN_SERVICE_COMPAT_BASELINE_SHA256) {
      failures.push("the frozen full-service compatibility baseline was refreshed");
    }
  }
  if (enumViolations.length > 0) {
    failures.push(`missing enum mode: ${enumViolations.map((item) => item.location).join(", ")}`);
  }
  if (blockingChanges.length > 0 && !emergencyAllowed.allowed) {
    failures.push(...blockingChanges.map((change) => change.message));
  }
  if (blockingServiceChanges.length > 0 && !emergencyAllowed.allowed) {
    failures.push(...blockingServiceChanges.map((change) => `full service: ${change.message}`));
  }
  if (requiredResponseException.required_response_exception_state === "blocked") {
    failures.push(`V2-033 required-response exception: ${requiredResponseException.blocking_reason}`);
  }
  if (v2024Compatibility.response.required_response_exception_state === "blocked") {
    failures.push(`V2-024 required-response exception: ${v2024Compatibility.response.blocking_reason}`);
  }
  if (v2024Compatibility.header.publish_header_migration_state === "blocked") {
    failures.push(`V2-024 publish-header migration: ${v2024Compatibility.header.blocking_reason}`);
  }
  if (v2024Compatibility.request.publish_request_migration_state === "blocked") {
    failures.push(`V2-024 publish-request migration: ${v2024Compatibility.request.blocking_reason}`);
  }

  const compatPaths = [
    OPENAPI_PATH,
    COMPAT_BASELINE_PATH,
    SERVICE_OPENAPI_PATH,
    SERVICE_COMPAT_BASELINE_PATH,
    V2_033_REQUIRED_RESPONSE_FIXTURE_PATH,
    V2_033_PLAN_27_VERDICT_PATH,
    OLD_CLIENT_COMPAT_FIXTURE_PATH,
    V2_033_REQUIRED_RESPONSE_ADAPTER_PATH,
    V2_033_SEALED_OLD_CLIENT_PATH,
    V2_024_COMPATIBILITY_FIXTURE_PATH,
    V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_SCHEMA_PATH,
    V2_024_PUBLISH_HEADER_MIGRATION_SCHEMA_PATH,
    V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_SCHEMA_PATH,
    V2_024_PUBLISH_BODY_MIGRATION_SCHEMA_PATH,
    V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_PATH,
    V2_024_PUBLISH_HEADER_MIGRATION_PATH,
    V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_PATH,
    V2_024_PUBLISH_BODY_MIGRATION_PATH,
  ];
  if (emergencyAllowed.allowed) {
    compatPaths.push(API_VERSION_EMERGENCY_EXCEPTION_EVIDENCE_PATH);
  }
  if (spec === "V2-050" || spec === "V2-033") {
    compatPaths.push(V2_033_PLAN_10_VERIFICATION_PATH);
  }
  const ordinaryCompatibilityChanges = [
    ...classification.changes.map((item) => ({ surface: "storefront", ...item })),
    ...serviceClassification.changes.map((item) => ({ surface: "service", ...item })),
  ]
    .filter((item) =>
      !requiredResponseEvidenceKeys.has(v2033RequiredResponseEvidenceKey(item)) &&
      !v2024ResponseEvidenceKeys.has(v2024CompatibilityEvidenceKey(item)) &&
      !v2024HeaderEvidenceKeys.has(v2024CompatibilityEvidenceKey(item)) &&
      !v2024RequestEvidenceKeys.has(v2024CompatibilityEvidenceKey(item)))
    .sort((left, right) => compareUnicodeCodePoints(canonicalJSONString(left), canonicalJSONString(right)));
  if (requiredResponseException.required_response_exception_state === "applicable" &&
      (spec === "V2-050" || spec === "V2-033")) {
    const ordinaryAuthority = await validateV2033OrdinaryCompatibilityAuthority(
      root,
      spec,
      ordinaryCompatibilityChanges,
    );
    if (!ordinaryAuthority.valid) {
      failures.push(`V2-033 ordinary compatibility authority: ${ordinaryAuthority.reason}`);
    }
  }
  const effectiveChangeClass = [
    ...classification.changes.map((item) => ({ surface: "storefront", ...item })),
    ...serviceClassification.changes.map((item) => ({ surface: "service", ...item })),
  ]
    .filter((item) => !item.compatibility_exempt)
    .reduce((detected, item) => {
      const changeClass = requiredResponseEvidenceKeys.has(v2033RequiredResponseEvidenceKey(item))
        ? "additive"
        : v2024ResponseEvidenceKeys.has(v2024CompatibilityEvidenceKey(item))
          ? "additive"
          : item.change_class;
      return CHANGE_RANK[changeClass] > CHANGE_RANK[detected] ? changeClass : detected;
    }, "none");
  const compatCheck = {
    code: "DRIFT-API-COMPAT",
    status: failures.length === 0 ? "pass" : "fail",
    message: failures.length === 0 ? `OpenAPI compatibility classified as ${effectiveChangeClass}.` : failures.join("; "),
    owner: "Backend",
    action: failures.length === 0
      ? "No action required."
      : requiredResponseException.required_response_exception_state === "blocked"
        ? "Restore the exact Git-bound V2-033 eight-member response candidate and sealed old-client proof; emergency evidence cannot authorize this exception."
        : "Restore same-major compatibility or attach approved V2-050 emergency exception evidence.",
    paths: compatPaths,
    detected_change_class: effectiveChangeClass,
    breaking_change_allowed_by: emergencyAllowed.reason,
    changes: classification.changes,
    service_changes: serviceClassification.changes,
    ordinary_compatibility_changes: ordinaryCompatibilityChanges,
    ordinary_compatibility_changes_sha256: sha256(canonicalJSONString(ordinaryCompatibilityChanges)),
    required_response_exception_state: requiredResponseException.required_response_exception_state,
    required_response_exception_ids: requiredResponseException.required_response_exception_ids,
    required_response_exception_changes: requiredResponseException.required_response_exception_changes,
    v2_024_required_response_exception_state: v2024Compatibility.response.required_response_exception_state,
    v2_024_required_response_exception_ids: v2024Compatibility.response.required_response_exception_ids,
    v2_024_required_response_exception_changes: v2024Compatibility.response.required_response_exception_changes,
    v2_024_publish_header_migration_state: v2024Compatibility.header.publish_header_migration_state,
    v2_024_publish_header_migration_ids: v2024Compatibility.header.publish_header_migration_ids,
    v2_024_publish_header_migration_changes: v2024Compatibility.header.publish_header_migration_changes,
    v2_024_publish_request_migration_state: v2024Compatibility.request.publish_request_migration_state,
    v2_024_publish_request_migration_ids: v2024Compatibility.request.publish_request_migration_ids,
    v2_024_publish_request_migration_changes: v2024Compatibility.request.publish_request_migration_changes,
  };
  const trailerCheck = apiChangeTrailerCheck(root, effectiveChangeClass, trailerBreakingAllowed);
  const oldClientCheck = await checkOldClientCompatibilityFixtures(root);
  const v2033Checks = spec === "V2-033"
    ? await collectV2033ImportParserContractChecks(root, current)
    : [];
  return [compatCheck, trailerCheck, oldClientCheck, ...v2033Checks];
}

async function classifyLiveV2024Compatibility(root, documents) {
  const notApplicableResponse = {
    change_class: "none",
    required_response_exception_state: "not_applicable",
    required_response_exception_ids: [],
    required_response_exception_changes: [],
    ordinary_compatibility_changes: [],
  };
  const notApplicableRequest = {
    change_class: "none",
    publish_request_migration_state: "not_applicable",
    publish_request_migration_ids: [],
    publish_request_migration_changes: [],
    ordinary_compatibility_changes: [],
  };
  const notApplicableHeader = {
    change_class: "none",
    publish_header_migration_state: "not_applicable",
    publish_header_migration_ids: [],
    publish_header_migration_changes: [],
    ordinary_compatibility_changes: [],
  };
  const responseExpected = Object.entries(V2_024_RESPONSE_OPERATIONS)
    .reduce((count, [surface]) =>
      count + V2_024_REQUIRED_RESPONSE_SCHEMA_ADDITIONS.filter(([schemaName]) =>
        documents?.[surface]?.components?.schemas?.[schemaName]).length, 0);
  const responsePresent = Object.entries(V2_024_RESPONSE_OPERATIONS)
    .reduce((count, [surface]) =>
      count + V2_024_REQUIRED_RESPONSE_SCHEMA_ADDITIONS.filter(([schemaName, member]) =>
        documents?.[surface]?.components?.schemas?.[schemaName]?.properties?.[member]).length, 0);
  let response = notApplicableResponse;
  if (responsePresent > 0 && responsePresent !== responseExpected) {
    response = blockedV2024RequiredResponse(
      `current OpenAPI exposes ${responsePresent} of ${responseExpected} exact V2-024 response schema members`,
    );
  } else if (responsePresent === responseExpected && responseExpected > 0) {
    try {
      const candidate = {
        service: projectV2024ResponseOpenAPI(
          documents.service,
          "service",
          V2_024_RESPONSE_OPERATIONS.service,
        ),
        storefront: projectV2024ResponseOpenAPI(
          documents.storefront,
          "storefront",
          V2_024_RESPONSE_OPERATIONS.storefront,
        ),
      };
      response = await classifyV2024RequiredResponseException(root, candidate);
    } catch (error) {
      response = blockedV2024RequiredResponse(error.message);
    }
  }

  const publishOperation = documents?.service?.paths?.["/v1/internal/catalog/publish"]?.post;
  const publishHeaders = Array.isArray(publishOperation?.parameters)
    ? publishOperation.parameters.filter((parameter) =>
      parameter?.in === "header" && parameter?.name === "X-Internal-API-Version")
    : [];
  let header = notApplicableHeader;
  if (publishHeaders.length > 0) {
    try {
      const candidate = {
        service: projectV2024PublishHeaderOpenAPI(documents.service),
      };
      header = await classifyV2024PublishHeaderMigration(root, candidate);
    } catch (error) {
      header = blockedV2024PublishHeader(error.message);
    }
  }

  const requestSchemas = documents?.service?.components?.schemas ?? {};
  const requestPresent = V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS.filter(([schemaName, member]) =>
    requestSchemas?.[schemaName]?.properties?.[member]).length;
  let request = notApplicableRequest;
  if (requestPresent > 0 && requestPresent !== V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS.length) {
    request = blockedV2024PublishRequest(
      `current OpenAPI exposes ${requestPresent} of ${V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS.length} exact V2-024 publish request members`,
    );
  } else if (requestPresent === V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS.length) {
    try {
      const candidate = {
        service: projectV2024PublishRequestOpenAPI(documents.service),
      };
      request = await classifyV2024PublishRequestMigration(root, candidate);
    } catch (error) {
      request = blockedV2024PublishRequest(error.message);
    }
  }
  return { response, header, request };
}

async function classifyLiveV2033RequiredResponseException(root, documents) {
  const present = Object.entries(V2_033_REQUIRED_RESPONSE_INVENTORY).flatMap(([surface, inventory]) =>
    inventory.filter(([method, path, operationId]) =>
      documents?.[surface]?.paths?.[path]?.[method]?.operationId === operationId));
  const expectedCount = Object.values(V2_033_REQUIRED_RESPONSE_INVENTORY).flat().length;
  if (present.length === 0) {
    return {
      change_class: "none",
      required_response_exception_state: "not_applicable",
      required_response_exception_ids: [],
      required_response_exception_changes: [],
      ordinary_compatibility_changes: [],
    };
  }
  if (present.length !== expectedCount) {
    return blockedV2033RequiredResponse(
      `current OpenAPI exposes ${present.length} of ${expectedCount} exact V2-033 operations`,
    );
  }
  let authority;
  let candidate;
  try {
    authority = await loadV2033RequiredResponseAuthority(root);
    candidate = {
      service: projectV2033RequiredResponseOpenAPI(documents.service, "service"),
      storefront: projectV2033RequiredResponseOpenAPI(documents.storefront, "storefront"),
    };
  } catch (error) {
    return blockedV2033RequiredResponse(error.message);
  }
  if (canonicalJSONString(candidate) === authority.canonicalProjection) {
    return {
      change_class: "none",
      required_response_exception_state: "not_applicable",
      required_response_exception_ids: [],
      required_response_exception_changes: [],
      ordinary_compatibility_changes: [],
    };
  }
  try {
    const expected = createV2033ImportKindCandidate(authority.projection);
    const actualTargets = projectV2033RequiredResponseTargets(candidate);
    const expectedTargets = projectV2033RequiredResponseTargets(expected);
    if (canonicalJSONString(actualTargets) !== canonicalJSONString(expectedTargets)) {
      return blockedV2033RequiredResponse(
        "candidate differs from the exact eight-member V2-033 required-response addition",
      );
    }
    // The live OpenAPI may contain unrelated current changes in the reference
    // closure. Classify the sealed target addition against its reviewed
    // authority while ordinary compatibility classification handles those
    // unrelated changes independently.
    return classifyV2033RequiredResponseException(root, expected);
  } catch (error) {
    return blockedV2033RequiredResponse(error.message);
  }
}

export async function validateV2033OrdinaryCompatibilityAuthority(root, spec, actual) {
  try {
    const evidence = parseIJSON(
      await readFile(join(root, V2_033_PLAN_10_VERIFICATION_PATH), "utf8"),
      V2_033_PLAN_10_VERIFICATION_PATH,
    );
    if (evidence?.verified_source_sha !== V2_033_PLAN_10_VERIFIED_SOURCE_SHA) {
      return { valid: false, reason: "Plan 10 evidence is not bound to the reviewed source" };
    }
    const reports = (evidence?.compatibility_reports ?? []).filter((report) => report?.spec === spec);
    if (reports.length !== 1) {
      return { valid: false, reason: `Plan 10 evidence must contain exactly one ${spec} compatibility report` };
    }
    const report = reports[0];
    if (!Array.isArray(report.ordinary_compatibility_changes) || !Array.isArray(actual)) {
      return { valid: false, reason: "ordinary compatibility changes are missing or malformed" };
    }
    const evidenceCanonical = canonicalJSONString(report.ordinary_compatibility_changes);
    const evidenceDigest = sha256(evidenceCanonical);
    if (report.ordinary_compatibility_changes_sha256 !== evidenceDigest) {
      return { valid: false, reason: "Plan 10 ordinary compatibility ledger digest is invalid" };
    }
    const actualCounts = new Map();
    for (const item of actual) {
      const key = canonicalJSONString(item);
      actualCounts.set(key, (actualCounts.get(key) ?? 0) + 1);
    }
    for (const item of report.ordinary_compatibility_changes) {
      const key = canonicalJSONString(item);
      const remaining = actualCounts.get(key) ?? 0;
      if (remaining < 1) {
        return {
          valid: false,
          reason: "actual ordinary compatibility changes are missing a sealed Plan 10 ledger row",
        };
      }
      actualCounts.set(key, remaining - 1);
    }
    return { valid: true, digest: evidenceDigest };
  } catch (error) {
    return { valid: false, reason: error.message };
  }
}

async function emitOpenAPIToTemp(root) {
  const dir = await mkdtemp(join(tmpdir(), "zapna-openapi-"));
  const output = join(dir, "storefront-api.v1.openapi.json");
  const result = spawnSync("go", ["run", "./cmd/core", "--emit-openapi", output], {
    cwd: join(root, "services/core"),
    encoding: "utf8"
  });
  if (result.status !== 0) {
    throw new Error(`go OpenAPI emission failed: ${result.stderr || result.stdout}`);
  }
  return readFile(output, "utf8");
}

async function renderOpenAPITypeScript(root) {
  const ast = await openapiTS(pathToFileURL(join(root, OPENAPI_PATH)), {
    alphabetize: true,
  });
  return `${COMMENT_HEADER}${astToString(ast)}`;
}

function collectOperations(openapi) {
  const operations = [];
  for (const [path, item] of Object.entries(openapi.paths ?? {})) {
    for (const [method, operation] of Object.entries(item)) {
      if (!isHTTPMethod(method)) continue;
      const successRef = operation.responses?.["200"]?.content?.["application/json"]?.schema?.["$ref"] ?? "";
      operations.push({
        key: `${method.toLowerCase()} ${path}`,
        path,
        method: method.toLowerCase(),
        operationId: operation.operationId,
        successSchema: successRef.split("/").at(-1) ?? "unknown"
      });
    }
  }
  return operations.sort((left, right) => `${left.path}:${left.method}`.localeCompare(`${right.path}:${right.method}`));
}

function collectOperationDetails(openapi) {
  return collectOperations(openapi).map((operation) => {
    const item = openapi.paths?.[operation.path]?.[operation.method] ?? {};
    return {
      ...operation,
      authClass: item["x-zapna-auth-class"] ?? "",
      authAudience: item["x-zapna-auth-audience"] ?? "",
      internal: item["x-zapna-internal"],
      hidden: item["x-zapna-hidden"],
      tenantSource: item["x-zapna-tenant-source"] ?? "",
      idempotencyScope: item["x-zapna-idempotency-scope"] ?? "",
      parameters: canonicalizeParameters(item.parameters, openapi),
      statusCodes: Object.keys(item.responses ?? {}).filter((status) => status !== "default").sort(),
      requestSchema: resolveContentSchema(item.requestBody?.content?.["application/json"]?.schema, openapi),
      successSchemaObject: resolveContentSchema(firstSuccessJSONSchema(item.responses), openapi),
    };
  });
}

export function classifyOpenAPIChange(baseline, current, spec = "", options = {}) {
  const changes = [];
  const baselineOperations = collectOperationDetails(baseline);
  const currentByKey = new Map(collectOperationDetails(current).map((operation) => [operation.key, operation]));
  const baselineByKey = new Map(baselineOperations.map((operation) => [operation.key, operation]));

  for (const operation of baselineOperations) {
    if (usesCurrentAPIRouteRoots(spec) && isRetiredV2050CompatibilityAlias(operation)) {
      changes.push(change("additive", `${operation.method.toUpperCase()} ${operation.path} is a retired V2-050 compatibility alias.`, operation.path, true));
      continue;
    }
    const currentOperation = currentByKey.get(operation.key);
    if (!currentOperation) {
      const boundaryCorrection = isNonPublicBoundaryCorrection(operation, options.serviceCurrent, options.usedOperationIDs ?? new Set());
      changes.push(change("breaking", `${operation.method.toUpperCase()} ${operation.path} (${operation.operationId}) was removed${boundaryCorrection ? " from the storefront client boundary" : ""}`, operation.path, boundaryCorrection));
      continue;
    }
    if (currentOperation.operationId !== operation.operationId) {
      changes.push(change("breaking", `${operation.method.toUpperCase()} ${operation.path} operationId changed from ${operation.operationId} to ${currentOperation.operationId}`, operation.path));
    }
    for (const field of ["authClass", "authAudience", "internal", "hidden", "tenantSource", "idempotencyScope"]) {
      const baselineDidNotDeclareVisibility =
        (field === "authAudience" && operation[field] === "") ||
        ((field === "internal" || field === "hidden") && operation[field] === undefined);
      if (baselineDidNotDeclareVisibility) continue;
      if ((currentOperation[field] ?? "") !== (operation[field] ?? "")) {
        changes.push(change("breaking", `${operation.method.toUpperCase()} ${operation.path} ${field} changed from ${operation[field] ?? ""} to ${currentOperation[field] ?? ""}`, operation.path));
      }
    }
    const responseCompatibilityExempt = isInternalNonClientCompatibilityOperation(operation);
    if (stableStringify(currentOperation.statusCodes) !== stableStringify(operation.statusCodes)) {
      changes.push(change("breaking", `${operation.method.toUpperCase()} ${operation.path} response status codes changed from ${operation.statusCodes.join(",")} to ${currentOperation.statusCodes.join(",")}`, operation.path, responseCompatibilityExempt));
    }
    compareParameters(operation.parameters, currentOperation.parameters, `${operation.method} ${operation.path}`, operation.path, changes);
    compareSchemas(operation.requestSchema, currentOperation.requestSchema, "request", `${operation.method} ${operation.path} request`, changes);
    compareSchemas(operation.successSchemaObject, currentOperation.successSchemaObject, "response", `${operation.method} ${operation.path} response`, changes, responseCompatibilityExempt);
  }

  for (const operation of collectOperationDetails(current)) {
    if (!baselineByKey.has(operation.key)) {
      changes.push(change("additive", `${operation.method.toUpperCase()} ${operation.path} was added`, operation.path));
    }
  }

  return {
    change_class: changes
      .filter((item) => !item.compatibility_exempt)
      .reduce((max, item) => CHANGE_RANK[item.change_class] > CHANGE_RANK[max] ? item.change_class : max, "none"),
    changes,
  };
}

export async function loadV2024CompatibilityAuthority(root) {
  const authority = await deriveV2024CompatibilityProjections(root);
  const fixturePath = join(root, V2_024_COMPATIBILITY_FIXTURE_PATH);
  const fixtureText = await readFile(fixturePath, "utf8");
  const fixture = parseIJSON(fixtureText, V2_024_COMPATIBILITY_FIXTURE_PATH);
  const expectedKeys = [
    "header_exception_id",
    "header_projection_sha256",
    "header_scope",
    "request_exception_id",
    "request_projection_sha256",
    "request_scope",
    "response_exception_id",
    "response_projection_sha256",
    "schema_version",
    "source_head",
    "source_sha256",
  ];
  if (canonicalJSONString(Object.keys(fixture).sort()) !== canonicalJSONString(expectedKeys)) {
    throw new Error("V2-024 compatibility fixture has missing or extra top-level fields");
  }
  if (fixture.schema_version !== V2_024_COMPATIBILITY_FIXTURE_SCHEMA ||
      fixture.source_head !== V2_024_COMPATIBILITY_SOURCE_HEAD ||
      fixture.response_exception_id !== V2_024_REQUIRED_RESPONSE_EXCEPTION_ID ||
      fixture.header_exception_id !== V2_024_PUBLISH_HEADER_MIGRATION_ID ||
      fixture.request_exception_id !== V2_024_PUBLISH_REQUEST_MIGRATION_ID) {
    throw new Error("V2-024 compatibility fixture identity is invalid");
  }
  const expectedHeaderScope = {
    header: "X-Internal-API-Version",
    method: "POST",
    operation_id: "publishCatalog",
    path: "/v1/internal/catalog/publish",
    value: "1",
  };
  const expectedRequestScope = {
    members: [
      "CatalogPublishListingInput.primary_image_state",
      "CatalogPublishProductInput.catalog_kind",
    ],
    method: "POST",
    operation_id: "publishCatalog",
    path: "/v1/internal/catalog/publish",
  };
  if (canonicalJSONString(fixture.header_scope) !== canonicalJSONString(expectedHeaderScope) ||
      canonicalJSONString(fixture.request_scope) !== canonicalJSONString(expectedRequestScope)) {
    throw new Error("V2-024 publish header or body migration scope is invalid");
  }
  if (canonicalJSONString(fixture.source_sha256) !== canonicalJSONString(authority.sourceSha256) ||
      fixture.response_projection_sha256 !== authority.responseProjectionSha256 ||
      fixture.header_projection_sha256 !== authority.headerProjectionSha256 ||
      fixture.request_projection_sha256 !== authority.requestProjectionSha256) {
    throw new Error("V2-024 compatibility fixture diverges from its Git-derived projections");
  }
  if (`${canonicalJSONString(fixture)}\n` !== fixtureText) {
    throw new Error("V2-024 compatibility fixture bytes are not RFC 8785 canonical JSON");
  }
  return { fixture, ...authority };
}

export async function deriveV2024CompatibilityProjections(root) {
  const ancestor = spawnSync("git", ["merge-base", "--is-ancestor", V2_024_COMPATIBILITY_SOURCE_HEAD, "HEAD"], {
    cwd: root,
    encoding: "utf8",
  });
  if (ancestor.status !== 0) {
    throw new Error(`V2-024 compatibility source ${V2_024_COMPATIBILITY_SOURCE_HEAD} is not an ancestor`);
  }
  const documents = {};
  const sourceSha256 = {};
  for (const surface of ["service", "storefront"]) {
    const sourcePath = V2_024_COMPATIBILITY_SOURCE_PATHS[surface];
    const blob = spawnSync("git", ["show", `${V2_024_COMPATIBILITY_SOURCE_HEAD}:${sourcePath}`], {
      cwd: root,
      encoding: "utf8",
      maxBuffer: 64 * 1024 * 1024,
    });
    if (blob.status !== 0) {
      throw new Error(`cannot read V2-024 compatibility source ${V2_024_COMPATIBILITY_SOURCE_HEAD}:${sourcePath}`);
    }
    documents[surface] = parseIJSON(blob.stdout, `${V2_024_COMPATIBILITY_SOURCE_HEAD}:${sourcePath}`);
    sourceSha256[surface] = sha256(blob.stdout);
  }
  const responseProjection = {
    service: projectV2024ResponseOpenAPI(
      documents.service,
      "service",
      V2_024_RESPONSE_OPERATIONS.service,
    ),
    storefront: projectV2024ResponseOpenAPI(
      documents.storefront,
      "storefront",
      V2_024_RESPONSE_OPERATIONS.storefront,
    ),
  };
  const headerProjection = {
    service: projectV2024PublishHeaderOpenAPI(documents.service),
  };
  const requestProjection = {
    service: projectV2024PublishRequestOpenAPI(documents.service),
  };
  assertNoV2024CompatibilityPlacements(responseProjection, headerProjection, requestProjection);
  return {
    sourceHead: V2_024_COMPATIBILITY_SOURCE_HEAD,
    sourceSha256,
    responseProjection,
    headerProjection,
    requestProjection,
    responseProjectionSha256: sha256(canonicalJSONString(responseProjection)),
    headerProjectionSha256: sha256(canonicalJSONString(headerProjection)),
    requestProjectionSha256: sha256(canonicalJSONString(requestProjection)),
  };
}

export async function renderV2024CompatibilityFixture(root) {
  const authority = await deriveV2024CompatibilityProjections(root);
  return `${canonicalJSONString({
    schema_version: V2_024_COMPATIBILITY_FIXTURE_SCHEMA,
    response_exception_id: V2_024_REQUIRED_RESPONSE_EXCEPTION_ID,
    header_exception_id: V2_024_PUBLISH_HEADER_MIGRATION_ID,
    request_exception_id: V2_024_PUBLISH_REQUEST_MIGRATION_ID,
    header_scope: {
      method: "POST",
      path: "/v1/internal/catalog/publish",
      operation_id: "publishCatalog",
      header: "X-Internal-API-Version",
      value: "1",
    },
    request_scope: {
      method: "POST",
      path: "/v1/internal/catalog/publish",
      operation_id: "publishCatalog",
      members: [
        "CatalogPublishListingInput.primary_image_state",
        "CatalogPublishProductInput.catalog_kind",
      ],
    },
    source_head: authority.sourceHead,
    source_sha256: authority.sourceSha256,
    response_projection_sha256: authority.responseProjectionSha256,
    header_projection_sha256: authority.headerProjectionSha256,
    request_projection_sha256: authority.requestProjectionSha256,
  })}\n`;
}

export function createV2024RequiredResponseCandidate(projection) {
  const candidate = structuredClone(projection);
  for (const surface of Object.keys(candidate)) {
    for (const [schemaName, member, requiredAfter, enumValues] of V2_024_REQUIRED_RESPONSE_SCHEMA_ADDITIONS) {
      const schema = candidate[surface]?.components?.schemas?.[schemaName];
      if (!schema) continue;
      addV2024RequiredSchemaMember(schema, schemaName, member, requiredAfter, enumValues);
    }
  }
  setV2024ExampleMember(
    candidate,
    "service",
    "/v1/catalog/listings/{listing_id}",
    "get",
    "200",
    ["listing", "product", "catalog_kind"],
    "packaged",
  );
  setV2024ExampleMember(candidate, "service", "/v1/catalog/listings/{listing_id}", "get", "200", ["listing", "primary_image_state"], "pending");
  setV2024ExampleMember(
    candidate,
    "service",
    "/v1/internal/catalog/listings/{listing_id}/snapshot",
    "post",
    "200",
    ["snapshot", "product", "catalog_kind"],
    "fresh_produce",
  );
  setV2024ExampleMember(
    candidate,
    "service",
    "/v1/internal/catalog/listings/{listing_id}/snapshot",
    "post",
    "200",
    ["snapshot", "primary_image_state"],
    "ready",
  );
  setV2024ExampleMember(
    candidate,
    "service",
    "/v1/operator/catalog/listings/{listing_id}/visibility",
    "post",
    "200",
    ["listing", "primary_image_state"],
    "ready",
  );
  setV2024ExampleMember(
    candidate,
    "service",
    "/v1/internal/catalog/publish",
    "post",
    "202",
    ["listing_fanout_updated_count"],
    0,
  );
  setV2024ExampleMember(
    candidate,
    "storefront",
    "/v1/catalog/listings/{listing_id}",
    "get",
    "200",
    ["listing", "product", "catalog_kind"],
    "packaged",
  );
  setV2024ExampleMember(
    candidate,
    "storefront",
    "/v1/catalog/listings/{listing_id}",
    "get",
    "200",
    ["listing", "primary_image_state"],
    "pending",
  );
  setV2024ExampleMember(
    candidate,
    "storefront",
    "/v1/operator/catalog/listings/{listing_id}/visibility",
    "post",
    "200",
    ["listing", "primary_image_state"],
    "ready",
  );
  return candidate;
}

export function createV2024PublishRequestCandidate(projection) {
  const candidate = structuredClone(projection);
  for (const [schemaName, member, requiredAfter, enumValues] of V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS) {
    const schema = candidate.service?.components?.schemas?.[schemaName];
    addV2024RequiredSchemaMember(schema, schemaName, member, requiredAfter, enumValues);
  }
  return candidate;
}

export function createV2024PublishHeaderCandidate(projection) {
  const candidate = structuredClone(projection);
  const operation = candidate.service?.paths?.["/v1/internal/catalog/publish"]?.post;
  if (!operation || operation.operationId !== "publishCatalog") {
    throw new Error("V2-024 publish header target operation is invalid");
  }
  if (!Array.isArray(operation.parameters)) operation.parameters = [];
  if (operation.parameters.some((parameter) =>
    parameter?.in === "header" && parameter?.name === "X-Internal-API-Version")) {
    throw new Error("V2-024 publish header target already declares X-Internal-API-Version");
  }
  operation.parameters.push({
    description: "Closed internal catalog-publish contract version.",
    in: "header",
    name: "X-Internal-API-Version",
    required: true,
    schema: {
      description: "Closed internal catalog-publish contract version.",
      enum: ["1"],
      type: "string",
      "x-zapna-enum-mode": "closed",
    },
  });
  return candidate;
}

export async function classifyV2024RequiredResponseException(root, candidate) {
  let authority;
  try {
    authority = await loadV2024CompatibilityAuthority(root);
  } catch (error) {
    return blockedV2024RequiredResponse(error.message);
  }
  const expected = createV2024RequiredResponseCandidate(authority.responseProjection);
  if (canonicalJSONString(candidate) !== canonicalJSONString(expected)) {
    return blockedV2024RequiredResponse("candidate differs from the exact thirteen-record V2-024 response addition");
  }
  const ordinary = classifyV2024ProjectionChanges(authority.responseProjection, candidate);
  if (canonicalJSONString(ordinary.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints)) !==
      canonicalJSONString(V2_024_REQUIRED_RESPONSE_EVIDENCE.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints))) {
    return blockedV2024RequiredResponse("ordinary comparator did not produce the exact thirteen response records", ordinary);
  }
  return {
    change_class: "additive",
    required_response_exception_state: "applicable",
    required_response_exception_ids: [V2_024_REQUIRED_RESPONSE_EXCEPTION_ID],
    required_response_exception_changes: ordinary.map((change) => ({
      ...change,
      change_class: "additive",
      required_response_exception_id: V2_024_REQUIRED_RESPONSE_EXCEPTION_ID,
    })),
    ordinary_compatibility_changes: [],
  };
}

export async function classifyV2024PublishHeaderMutation(root, candidate) {
  let authority;
  try {
    authority = await loadV2024CompatibilityAuthority(root);
  } catch (error) {
    return blockedV2024PublishHeaderMutation(error.message);
  }
  const expected = createV2024PublishHeaderCandidate(authority.headerProjection);
  if (canonicalJSONString(candidate) !== canonicalJSONString(expected)) {
    return blockedV2024PublishHeaderMutation(
      "candidate differs from the exact one-parameter V2-024 publish header mutation",
    );
  }
  const ordinary = classifyV2024ProjectionChanges(authority.headerProjection, candidate);
  if (canonicalJSONString(ordinary.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints)) !==
      canonicalJSONString(V2_024_PUBLISH_HEADER_EVIDENCE.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints))) {
    return blockedV2024PublishHeaderMutation(
      "ordinary comparator did not produce the exact publish header record",
      ordinary,
    );
  }
  return {
    change_class: "breaking",
    publish_header_mutation_state: "exact",
    publish_header_mutation_changes: ordinary,
    ordinary_compatibility_changes: [],
  };
}

export async function classifyV2024PublishHeaderMigration(root, candidate) {
  const mutation = await classifyV2024PublishHeaderMutation(root, candidate);
  if (mutation.publish_header_mutation_state !== "exact") {
    return blockedV2024PublishHeader(
      mutation.blocking_reason,
      mutation.ordinary_compatibility_changes,
    );
  }
  const cutover = await validateV2024CatalogPublishHeaderCutover(root);
  if (!cutover.valid) {
    return blockedV2024PublishHeader(cutover.reason, mutation.publish_header_mutation_changes);
  }
  return {
    change_class: "breaking",
    publish_header_migration_state: "applicable",
    publish_header_migration_ids: [V2_024_PUBLISH_HEADER_MIGRATION_ID],
    publish_header_migration_changes: mutation.publish_header_mutation_changes.map((change) => ({
      ...change,
      publish_header_migration_id: V2_024_PUBLISH_HEADER_MIGRATION_ID,
    })),
    ordinary_compatibility_changes: [],
  };
}

export async function classifyV2024PublishRequestMutation(root, candidate) {
  let authority;
  try {
    authority = await loadV2024CompatibilityAuthority(root);
  } catch (error) {
    return blockedV2024PublishRequestMutation(error.message);
  }
  const expected = createV2024PublishRequestCandidate(authority.requestProjection);
  if (canonicalJSONString(candidate) !== canonicalJSONString(expected)) {
    return blockedV2024PublishRequestMutation(
      "candidate differs from the exact two-member V2-024 publish request mutation",
    );
  }
  const ordinary = classifyV2024ProjectionChanges(authority.requestProjection, candidate);
  if (canonicalJSONString(ordinary.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints)) !==
      canonicalJSONString(V2_024_PUBLISH_REQUEST_EVIDENCE.map(v2024CompatibilityEvidenceKey).sort(compareUnicodeCodePoints))) {
    return blockedV2024PublishRequestMutation(
      "ordinary comparator did not produce the exact two publish request records",
      ordinary,
    );
  }
  return {
    change_class: "breaking",
    publish_request_mutation_state: "exact",
    publish_request_mutation_changes: ordinary,
    ordinary_compatibility_changes: [],
  };
}

export async function classifyV2024PublishRequestMigration(root, candidate) {
  const mutation = await classifyV2024PublishRequestMutation(root, candidate);
  if (mutation.publish_request_mutation_state !== "exact") {
    return blockedV2024PublishRequest(
      mutation.blocking_reason,
      mutation.ordinary_compatibility_changes,
    );
  }
  const cutover = await validateV2024CatalogPublishBodyCutover(root);
  if (!cutover.valid) {
    return blockedV2024PublishRequest(
      cutover.reason,
      mutation.publish_request_mutation_changes,
    );
  }
  return {
    change_class: "breaking",
    publish_request_migration_state: "applicable",
    publish_request_migration_ids: [V2_024_PUBLISH_REQUEST_MIGRATION_ID],
    publish_request_migration_changes: mutation.publish_request_mutation_changes.map((change) => ({
      ...change,
      publish_request_migration_id: V2_024_PUBLISH_REQUEST_MIGRATION_ID,
    })),
    ordinary_compatibility_changes: [],
  };
}

export async function validateV2024CatalogPublishHeaderCutover(root) {
  try {
    const serviceText = await readFile(join(root, SERVICE_OPENAPI_PATH), "utf8");
    const service = parseIJSON(serviceText, SERVICE_OPENAPI_PATH);
    validateV2024PublishVersionHeader(service);
    const currentHead = gitV2024EvidenceObject(root, ["rev-parse", "HEAD"], "current source SHA");
    const worktreeBlob = gitV2024EvidenceObject(
      root,
      ["hash-object", SERVICE_OPENAPI_PATH],
      "worktree service OpenAPI Git blob",
    );
    const currentBlob = gitV2024EvidenceObject(
      root,
      ["rev-parse", `HEAD:${SERVICE_OPENAPI_PATH}`],
      "current service OpenAPI Git blob",
    );
    if (worktreeBlob !== currentBlob) {
      throw new Error("V2-024 header cutover service OpenAPI differs from the current Git object");
    }
    const inventory = await readCanonicalV2024CutoverEvidence(
      root,
      V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_PATH,
    );
    const migration = await readCanonicalV2024CutoverEvidence(
      root,
      V2_024_PUBLISH_HEADER_MIGRATION_PATH,
    );
    await validateV2024EvidenceSchema(
      root,
      V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_SCHEMA_PATH,
      inventory,
      "header consumer inventory",
    );
    await validateV2024EvidenceSchema(
      root,
      V2_024_PUBLISH_HEADER_MIGRATION_SCHEMA_PATH,
      migration,
      "header migration evidence",
    );
    const sourceHead = migration?.candidate_source_sha;
    if (!/^[0-9a-f]{40}$/.test(sourceHead ?? "")) {
      throw new Error("V2-024 header migration candidate source SHA is invalid");
    }
    const ancestor = spawnSync("git", ["merge-base", "--is-ancestor", sourceHead, currentHead], {
      cwd: root,
      encoding: "utf8",
    });
    if (ancestor.status !== 0) {
      throw new Error("V2-024 accepted header candidate is not an ancestor of the current source");
    }
    const sourceBlob = gitV2024EvidenceObject(
      root,
      ["rev-parse", `${sourceHead}:${SERVICE_OPENAPI_PATH}`],
      "accepted header service OpenAPI Git blob",
    );
    const sourceText = spawnSync(
      "git",
      ["show", `${sourceHead}:${SERVICE_OPENAPI_PATH}`],
      { cwd: root, encoding: "utf8", maxBuffer: 64 * 1024 * 1024 },
    );
    if (sourceText.status !== 0) {
      throw new Error("V2-024 cannot read the accepted header service OpenAPI Git object");
    }
    const sourceService = parseIJSON(sourceText.stdout, `${sourceHead}:${SERVICE_OPENAPI_PATH}`);
    validateV2024PublishVersionHeader(sourceService);
    validateV2024PublishBodyMembersAbsent(sourceService);
    const now = Date.now();
    validateV2024HeaderConsumerInventory(inventory, sourceHead, sourceBlob, now);
    validateV2024HeaderMigrationEvidence(migration, inventory, sourceHead, sourceBlob, now);
    return {
      valid: true,
      candidate_source_sha: sourceHead,
      inventory_sha256: migration.inventory_sha256,
      service_openapi_git_blob: sourceBlob,
    };
  } catch (error) {
    return {
      valid: false,
      reason: error instanceof Error ? error.message : String(error),
    };
  }
}

export async function validateV2024CatalogPublishBodyCutover(root) {
  try {
    const header = await validateV2024CatalogPublishHeaderCutover(root);
    if (!header.valid) {
      throw new Error(`V2-024 body migration requires separately accepted publish header evidence: ${header.reason}`);
    }
    const serviceText = await readFile(join(root, SERVICE_OPENAPI_PATH), "utf8");
    const service = parseIJSON(serviceText, SERVICE_OPENAPI_PATH);
    validateV2024PublishVersionHeader(service);
    const requestCandidate = {
      service: projectV2024PublishRequestOpenAPI(service),
    };
    const bodyMutation = await classifyV2024PublishRequestMutation(root, requestCandidate);
    if (bodyMutation.publish_request_mutation_state !== "exact") {
      throw new Error(`V2-024 body migration candidate is not exact: ${bodyMutation.blocking_reason}`);
    }

    const inventory = await readCanonicalV2024CutoverEvidence(
      root,
      V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_PATH,
    );
    const migration = await readCanonicalV2024CutoverEvidence(
      root,
      V2_024_PUBLISH_BODY_MIGRATION_PATH,
    );
    await validateV2024EvidenceSchema(
      root,
      V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_SCHEMA_PATH,
      inventory,
      "body consumer inventory",
    );
    await validateV2024EvidenceSchema(
      root,
      V2_024_PUBLISH_BODY_MIGRATION_SCHEMA_PATH,
      migration,
      "body migration evidence",
    );
    const sourceHead = gitV2024EvidenceObject(root, ["rev-parse", "HEAD"], "candidate source SHA");
    const serviceOpenapiGitBlob = gitV2024EvidenceObject(
      root,
      ["rev-parse", `HEAD:${SERVICE_OPENAPI_PATH}`],
      "service OpenAPI Git blob",
    );
    const worktreeServiceOpenapiGitBlob = gitV2024EvidenceObject(
      root,
      ["hash-object", SERVICE_OPENAPI_PATH],
      "worktree service OpenAPI Git blob",
    );
    if (worktreeServiceOpenapiGitBlob !== serviceOpenapiGitBlob) {
      throw new Error("V2-024 publish cutover service OpenAPI differs from the candidate Git object");
    }
    const now = Date.now();

    validateV2024BodyConsumerInventory(
      inventory,
      sourceHead,
      serviceOpenapiGitBlob,
      now,
    );
    validateV2024BodyMigrationEvidence(
      migration,
      inventory,
      sourceHead,
      serviceOpenapiGitBlob,
      now,
    );
    return {
      valid: true,
      inventory_sha256: migration.inventory_sha256,
      service_openapi_git_blob: serviceOpenapiGitBlob,
    };
  } catch (error) {
    return {
      valid: false,
      reason: error instanceof Error ? error.message : String(error),
    };
  }
}

function validateV2024PublishVersionHeader(service) {
  const operation = service?.paths?.["/v1/internal/catalog/publish"]?.post;
  if (operation?.operationId !== "publishCatalog") {
    throw new Error("V2-024 publish cutover lacks the exact publishCatalog operation");
  }
  const parameters = Array.isArray(operation.parameters) ? operation.parameters : [];
  const headers = parameters.filter((parameter) =>
    parameter?.in === "header" && parameter?.name === "X-Internal-API-Version");
  const header = headers[0];
  if (headers.length !== 1 ||
      header.required !== true ||
      header.schema?.type !== "string" ||
      canonicalJSONString(header.schema?.enum) !== canonicalJSONString(["1"]) ||
      header.schema?.["x-zapna-enum-mode"] !== "closed") {
    throw new Error(
      "V2-024 publish cutover requires exactly one audited X-Internal-API-Version: 1 header contract",
    );
  }
}

function validateV2024PublishBodyMembersAbsent(service) {
  for (const [schemaName, member] of V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS) {
    const schema = service?.components?.schemas?.[schemaName];
    if (schema?.properties?.[member] !== undefined || schema?.required?.includes(member)) {
      throw new Error(
        "V2-024 accepted header baseline must not combine header and body migrations",
      );
    }
  }
}

function validateV2024HeaderConsumerInventory(inventory, sourceHead, serviceOpenapiGitBlob, now) {
  assertV2024EvidenceKeys(inventory, [
    "attestation",
    "candidate_source_sha",
    "collected_at",
    "environments",
    "exception_id",
    "no_request_or_response_bodies",
    "schema_version",
    "service_openapi_git_blob",
    "spec_id",
  ], "header consumer inventory");
  if (inventory.schema_version !== V2_024_PUBLISH_HEADER_CONSUMER_INVENTORY_SCHEMA ||
      inventory.spec_id !== "V2-024" ||
      inventory.exception_id !== V2_024_PUBLISH_HEADER_MIGRATION_ID ||
      inventory.candidate_source_sha !== sourceHead ||
      inventory.service_openapi_git_blob !== serviceOpenapiGitBlob ||
      inventory.no_request_or_response_bodies !== true) {
    throw new Error("V2-024 header consumer inventory identity or Git binding is invalid");
  }
  assertV2024CurrentTime(inventory.collected_at, now, "header consumer inventory collected_at");
  assertV2024EvidenceKeys(
    inventory.attestation,
    ["approved_at", "complete", "platform_deployment_owner_ref"],
    "header consumer inventory attestation",
  );
  if (inventory.attestation.complete !== true ||
      !nonEmptyString(inventory.attestation.platform_deployment_owner_ref)) {
    throw new Error("V2-024 header inventory requires unregistered-callers-impossible attestation");
  }
  assertV2024CurrentTime(
    inventory.attestation.approved_at,
    now,
    "header consumer inventory attestation approved_at",
  );
  if (!Array.isArray(inventory.environments) || inventory.environments.length !== 2) {
    throw new Error("V2-024 header consumer inventory must contain staging and production");
  }
  const environments = new Set();
  const callerIdentities = new Set();
  for (const environment of inventory.environments) {
    assertV2024EvidenceKeys(environment, [
      "attestation",
      "callers",
      "cutover_status",
      "environment",
      "inventory_evidence_ref",
      "inventory_evidence_sha256",
      "inventory_source",
      "owner_ref",
      "queue_worker_producers",
      "unregistered_callers_impossible",
    ], "header consumer inventory environment");
    assertV2024EnvironmentAttestation(environment.attestation, now, environment.environment, "header");
    if (!["staging", "production"].includes(environment.environment) ||
        environments.has(environment.environment) ||
        environment.inventory_source !== "deployment-control-plane" ||
        !/^evidence:[A-Za-z0-9._:-]+$/.test(environment.inventory_evidence_ref ?? "") ||
        !/^sha256:[0-9a-f]{64}$/.test(environment.inventory_evidence_sha256 ?? "") ||
        !nonEmptyString(environment.owner_ref) ||
        environment.cutover_status !== "cut_over" ||
        environment.unregistered_callers_impossible !== true) {
      throw new Error("V2-024 header inventory cannot exclude unknown callers");
    }
    environments.add(environment.environment);
    if (!Array.isArray(environment.queue_worker_producers) ||
        environment.queue_worker_producers.some((producer) => !nonEmptyString(producer)) ||
        !Array.isArray(environment.callers)) {
      throw new Error(`V2-024 ${environment.environment} header caller/queue inventory is incomplete`);
    }
    for (const caller of environment.callers) {
      assertV2024EvidenceKeys(caller, [
        "cutover_status",
        "deployed_sha",
        "header_contract",
        "owner_ref",
        "service_identity",
      ], "header consumer inventory caller");
      if (!nonEmptyString(caller.service_identity) ||
          callerIdentities.has(caller.service_identity) ||
          !nonEmptyString(caller.owner_ref) ||
          !/^[0-9a-f]{40}$/.test(caller.deployed_sha ?? "") ||
          caller.header_contract !== V2_024_REQUIRED_PUBLISH_HEADER ||
          caller.cutover_status !== "cut_over") {
        throw new Error(`V2-024 ${environment.environment} header caller inventory is invalid`);
      }
      callerIdentities.add(caller.service_identity);
    }
  }
  if (!environments.has("staging") || !environments.has("production")) {
    throw new Error("V2-024 header inventory must prove staging and production");
  }
}

function validateV2024HeaderMigrationEvidence(
  migration,
  inventory,
  sourceHead,
  serviceOpenapiGitBlob,
  now,
) {
  assertV2024EvidenceKeys(migration, [
    "approved_at",
    "approvals",
    "candidate_source_sha",
    "exception_id",
    "expires_at",
    "inventory_sha256",
    "no_request_or_response_bodies",
    "cutover_drain",
    "schema_version",
    "service_openapi_git_blob",
    "spec_id",
    "telemetry",
  ], "header migration evidence");
  if (migration.schema_version !== V2_024_PUBLISH_HEADER_MIGRATION_SCHEMA ||
      migration.spec_id !== "V2-024" ||
      migration.exception_id !== V2_024_PUBLISH_HEADER_MIGRATION_ID ||
      migration.candidate_source_sha !== sourceHead ||
      migration.service_openapi_git_blob !== serviceOpenapiGitBlob ||
      migration.inventory_sha256 !== sha256(canonicalJSONString(inventory)) ||
      migration.no_request_or_response_bodies !== true) {
    throw new Error("V2-024 header migration evidence identity or Git binding is invalid");
  }
  const approvedAt = assertV2024CurrentTime(migration.approved_at, now, "header migration approved_at");
  assertV2024InventoryAttestationOrder(inventory, approvedAt, "header");
  const expiresAt = Date.parse(migration.expires_at);
  if (!isValidDateTime(migration.expires_at) ||
      expiresAt <= now ||
      expiresAt - approvedAt > V2_024_CUTOVER_EVIDENCE_MAX_AGE_MS) {
    throw new Error("V2-024 header migration evidence is expired or invalid");
  }
  assertV2024EvidenceKeys(migration.telemetry, [
    "all_callers_emit_required_header",
    "evidence_ref",
    "evidence_sha256",
    "longest_retry_queue_retention_seconds",
    "observed_duration_seconds",
    "source",
    "unknown_caller_count",
    "window_ended_at",
    "window_started_at",
  ], "header migration telemetry");
  const windowStartedAt = assertV2024CurrentTime(
    migration.telemetry.window_started_at,
    now,
    "header telemetry window_started_at",
  );
  const windowEndedAt = assertV2024CurrentTime(
    migration.telemetry.window_ended_at,
    now,
    "header telemetry window_ended_at",
  );
  const retention = migration.telemetry.longest_retry_queue_retention_seconds;
  const observed = migration.telemetry.observed_duration_seconds;
  const windowDuration = Math.floor((windowEndedAt - windowStartedAt) / 1000);
  if (migration.telemetry.source !== "catalog-publish-header-telemetry" ||
      !/^evidence:[A-Za-z0-9._:-]+$/.test(migration.telemetry.evidence_ref ?? "") ||
      !/^sha256:[0-9a-f]{64}$/.test(migration.telemetry.evidence_sha256 ?? "") ||
      !Number.isInteger(retention) || retention <= 0 ||
      !Number.isInteger(observed) ||
      observed < retention ||
      observed > windowDuration + 1 ||
      windowDuration < retention ||
      windowEndedAt > approvedAt ||
      migration.telemetry.unknown_caller_count !== 0 ||
      migration.telemetry.all_callers_emit_required_header !== true) {
    throw new Error("V2-024 header telemetry must cover retry retention with zero unknown callers");
  }
  assertV2024EvidenceKeys(migration.cutover_drain, [
    "evidence_ref",
    "evidence_sha256",
    "headerless_connections",
    "headerless_in_flight_publish_work",
    "headerless_instances",
    "headerless_queued_publish_work",
    "observed_at",
  ], "header cutover drain evidence");
  const drainObservedAt = assertV2024CurrentTime(
    migration.cutover_drain.observed_at,
    now,
    "header cutover drain observed_at",
  );
  if (!/^evidence:[A-Za-z0-9._:-]+$/.test(migration.cutover_drain.evidence_ref ?? "") ||
      !/^sha256:[0-9a-f]{64}$/.test(migration.cutover_drain.evidence_sha256 ?? "") ||
      drainObservedAt > approvedAt ||
      migration.cutover_drain.headerless_connections !== 0 ||
      migration.cutover_drain.headerless_in_flight_publish_work !== 0 ||
      migration.cutover_drain.headerless_instances !== 0 ||
      migration.cutover_drain.headerless_queued_publish_work !== 0) {
    throw new Error("V2-024 header cutover must prove zero headerless instances, connections, and work");
  }
  validateV2024MigrationApprovals(migration.approvals, approvedAt, now, "header");
}

async function readCanonicalV2024CutoverEvidence(root, path) {
  let text;
  try {
    text = await readFile(join(root, path), "utf8");
  } catch {
    throw new Error(`V2-024 publish cutover is missing external evidence ${path}`);
  }
  const value = parseIJSON(text, path);
  if (`${canonicalJSONString(value)}\n` !== text) {
    throw new Error(`${path} must be RFC 8785 canonical JSON`);
  }
  return value;
}

async function validateV2024EvidenceSchema(root, schemaPath, value, label) {
  const schemaText = await readFile(join(root, schemaPath), "utf8");
  const schema = parseIJSON(schemaText, schemaPath);
  validateV2024JSONSchemaValue(schema, value, "$", schema);
  if (schema.additionalProperties !== false || schema.type !== "object") {
    throw new Error(`V2-024 ${label} schema must remain a closed object`);
  }
}

function validateV2024JSONSchemaValue(schema, value, path, rootSchema) {
  if (typeof schema.$ref === "string") {
    const segments = schema.$ref.match(/^#\/(.+)$/)?.[1]
      .split("/")
      .map((segment) => segment.replaceAll("~1", "/").replaceAll("~0", "~"));
    let referenced = rootSchema;
    for (const segment of segments ?? []) referenced = referenced?.[segment];
    if (!referenced || segments === undefined) {
      throw new Error(`V2-024 evidence schema rejected ${path}: unsupported $ref`);
    }
    validateV2024JSONSchemaValue(referenced, value, path, rootSchema);
    return;
  }
  if (schema.const !== undefined &&
      canonicalJSONString(value) !== canonicalJSONString(schema.const)) {
    throw new Error(`V2-024 evidence schema rejected ${path}: const mismatch`);
  }
  if (Array.isArray(schema.enum) &&
      !schema.enum.some((item) => canonicalJSONString(item) === canonicalJSONString(value))) {
    throw new Error(`V2-024 evidence schema rejected ${path}: enum mismatch`);
  }
  if (schema.type === "object") {
    if (value === null || typeof value !== "object" || Array.isArray(value)) {
      throw new Error(`V2-024 evidence schema rejected ${path}: expected object`);
    }
    const properties = schema.properties ?? {};
    for (const key of schema.required ?? []) {
      if (!Object.prototype.hasOwnProperty.call(value, key)) {
        throw new Error(`V2-024 evidence schema rejected ${path}.${key}: required`);
      }
    }
    if (schema.additionalProperties === false) {
      for (const key of Object.keys(value)) {
        if (!Object.prototype.hasOwnProperty.call(properties, key)) {
          throw new Error(`V2-024 evidence schema rejected ${path}.${key}: additional property`);
        }
      }
    }
    for (const [key, child] of Object.entries(properties)) {
      if (Object.prototype.hasOwnProperty.call(value, key)) {
        validateV2024JSONSchemaValue(child, value[key], `${path}.${key}`, rootSchema);
      }
    }
  } else if (schema.type === "array") {
    if (!Array.isArray(value)) {
      throw new Error(`V2-024 evidence schema rejected ${path}: expected array`);
    }
    if (Number.isInteger(schema.minItems) && value.length < schema.minItems) {
      throw new Error(`V2-024 evidence schema rejected ${path}: minItems`);
    }
    if (Number.isInteger(schema.maxItems) && value.length > schema.maxItems) {
      throw new Error(`V2-024 evidence schema rejected ${path}: maxItems`);
    }
    if (schema.uniqueItems === true &&
        new Set(value.map((item) => canonicalJSONString(item))).size !== value.length) {
      throw new Error(`V2-024 evidence schema rejected ${path}: uniqueItems`);
    }
    if (schema.items) {
      value.forEach((item, index) =>
        validateV2024JSONSchemaValue(schema.items, item, `${path}[${index}]`, rootSchema));
    }
  } else if (schema.type === "string") {
    if (typeof value !== "string") {
      throw new Error(`V2-024 evidence schema rejected ${path}: expected string`);
    }
    if (Number.isInteger(schema.minLength) && value.length < schema.minLength) {
      throw new Error(`V2-024 evidence schema rejected ${path}: minLength`);
    }
    if (schema.pattern && !(new RegExp(schema.pattern)).test(value)) {
      throw new Error(`V2-024 evidence schema rejected ${path}: pattern`);
    }
    if (schema.format === "date-time" && !isValidDateTime(value)) {
      throw new Error(`V2-024 evidence schema rejected ${path}: date-time`);
    }
  } else if (schema.type === "integer") {
    if (!Number.isInteger(value)) {
      throw new Error(`V2-024 evidence schema rejected ${path}: expected integer`);
    }
    if (typeof schema.minimum === "number" && value < schema.minimum) {
      throw new Error(`V2-024 evidence schema rejected ${path}: minimum`);
    }
    if (typeof schema.maximum === "number" && value > schema.maximum) {
      throw new Error(`V2-024 evidence schema rejected ${path}: maximum`);
    }
  } else if (schema.type === "boolean" && typeof value !== "boolean") {
    throw new Error(`V2-024 evidence schema rejected ${path}: expected boolean`);
  }
}

function assertV2024EnvironmentAttestation(attestation, now, environment, label) {
  assertV2024EvidenceKeys(
    attestation,
    ["approved_at", "complete", "platform_deployment_owner_ref"],
    `${label} ${environment} environment attestation`,
  );
  if (attestation.complete !== true ||
      !nonEmptyString(attestation.platform_deployment_owner_ref)) {
    throw new Error(`V2-024 ${label} ${environment} attestation is incomplete`);
  }
  assertV2024CurrentTime(
    attestation.approved_at,
    now,
    `${label} ${environment} environment attestation approved_at`,
  );
}

function assertV2024InventoryAttestationOrder(inventory, migrationApprovedAt, label) {
  const collectedAt = Date.parse(inventory.collected_at);
  const attestationTimes = [
    ["inventory", Date.parse(inventory.attestation.approved_at)],
    ...inventory.environments.map((environment) => [
      environment.environment,
      Date.parse(environment.attestation.approved_at),
    ]),
  ];
  for (const [environment, attestedAt] of attestationTimes) {
    if (collectedAt > attestedAt || attestedAt > migrationApprovedAt) {
      throw new Error(
        `V2-024 ${label} ${environment} attestation must follow collection and precede migration approval`,
      );
    }
  }
}

function gitV2024EvidenceObject(root, args, label) {
  const result = spawnSync("git", args, {
    cwd: root,
    encoding: "utf8",
  });
  const value = result.stdout?.trim();
  if (result.status !== 0 || !/^[0-9a-f]{40}$/.test(value ?? "")) {
    throw new Error(`V2-024 publish cutover cannot resolve ${label}`);
  }
  return value;
}

function validateV2024BodyConsumerInventory(inventory, sourceHead, serviceOpenapiGitBlob, now) {
  assertV2024EvidenceKeys(inventory, [
    "attestation",
    "candidate_source_sha",
    "collected_at",
    "environments",
    "exception_id",
    "no_request_or_response_bodies",
    "schema_version",
    "service_openapi_git_blob",
    "spec_id",
  ], "consumer inventory");
  if (inventory.schema_version !== V2_024_PUBLISH_BODY_CONSUMER_INVENTORY_SCHEMA ||
      inventory.spec_id !== "V2-024" ||
      inventory.exception_id !== V2_024_PUBLISH_REQUEST_MIGRATION_ID ||
      inventory.candidate_source_sha !== sourceHead ||
      inventory.service_openapi_git_blob !== serviceOpenapiGitBlob ||
      inventory.no_request_or_response_bodies !== true) {
    throw new Error("V2-024 consumer inventory identity or Git binding is invalid");
  }
  assertV2024CurrentTime(inventory.collected_at, now, "consumer inventory collected_at");
  assertV2024EvidenceKeys(
    inventory.attestation,
    ["approved_at", "complete", "platform_deployment_owner_ref"],
    "consumer inventory attestation",
  );
  if (inventory.attestation.complete !== true ||
      !nonEmptyString(inventory.attestation.platform_deployment_owner_ref)) {
    throw new Error("V2-024 consumer inventory requires complete deployment-owner attestation");
  }
  assertV2024CurrentTime(
    inventory.attestation.approved_at,
    now,
    "consumer inventory attestation approved_at",
  );
  if (!Array.isArray(inventory.environments) || inventory.environments.length !== 2) {
    throw new Error("V2-024 consumer inventory must contain staging and production");
  }
  const environments = new Set();
  const callerIdentities = new Set();
  for (const environment of inventory.environments) {
    assertV2024EvidenceKeys(environment, [
      "attestation",
      "callers",
      "cutover_status",
      "environment",
      "inventory_evidence_ref",
      "inventory_evidence_sha256",
      "inventory_source",
      "owner_ref",
      "queue_worker_producers",
      "unregistered_callers_impossible",
    ], "consumer inventory environment");
    assertV2024EnvironmentAttestation(environment.attestation, now, environment.environment, "body");
    if (!["staging", "production"].includes(environment.environment) ||
        environments.has(environment.environment)) {
      throw new Error("V2-024 consumer inventory environments are invalid");
    }
    environments.add(environment.environment);
    if (environment.inventory_source !== "deployment-control-plane" ||
        !/^evidence:[A-Za-z0-9._:-]+$/.test(environment.inventory_evidence_ref ?? "") ||
        !/^sha256:[0-9a-f]{64}$/.test(environment.inventory_evidence_sha256 ?? "") ||
        !nonEmptyString(environment.owner_ref) ||
        environment.cutover_status !== "cut_over" ||
        environment.unregistered_callers_impossible !== true) {
      throw new Error(
        `V2-024 ${environment.environment} consumer inventory cannot exclude unknown callers`,
      );
    }
    if (!Array.isArray(environment.queue_worker_producers) ||
        environment.queue_worker_producers.some((producer) => !nonEmptyString(producer))) {
      throw new Error(`V2-024 ${environment.environment} queue-worker inventory is incomplete`);
    }
    if (!Array.isArray(environment.callers)) {
      throw new Error(`V2-024 ${environment.environment} caller inventory is invalid`);
    }
    for (const caller of environment.callers) {
      assertV2024EvidenceKeys(caller, [
        "cutover_status",
        "deployed_sha",
        "owner_ref",
        "request_shape",
        "service_identity",
      ], "consumer inventory caller");
      if (!nonEmptyString(caller.service_identity) ||
          callerIdentities.has(caller.service_identity) ||
          !nonEmptyString(caller.owner_ref) ||
          !/^[0-9a-f]{40}$/.test(caller.deployed_sha ?? "") ||
          caller.request_shape !== V2_024_REQUIRED_PUBLISH_REQUEST_SHAPE ||
          caller.cutover_status !== "cut_over") {
        throw new Error(`V2-024 ${environment.environment} caller inventory is invalid`);
      }
      callerIdentities.add(caller.service_identity);
    }
  }
  if (!environments.has("staging") || !environments.has("production")) {
    throw new Error("V2-024 consumer inventory must prove staging and production");
  }
}

function validateV2024BodyMigrationEvidence(
  migration,
  inventory,
  sourceHead,
  serviceOpenapiGitBlob,
  now,
) {
  assertV2024EvidenceKeys(migration, [
    "approved_at",
    "approvals",
    "candidate_source_sha",
    "exception_id",
    "expires_at",
    "inventory_sha256",
    "no_request_or_response_bodies",
    "cutover_drain",
    "schema_version",
    "service_openapi_git_blob",
    "spec_id",
    "telemetry",
  ], "request migration evidence");
  const inventorySha256 = sha256(canonicalJSONString(inventory));
  if (migration.schema_version !== V2_024_PUBLISH_BODY_MIGRATION_SCHEMA ||
      migration.spec_id !== "V2-024" ||
      migration.exception_id !== V2_024_PUBLISH_REQUEST_MIGRATION_ID ||
      migration.candidate_source_sha !== sourceHead ||
      migration.service_openapi_git_blob !== serviceOpenapiGitBlob ||
      migration.inventory_sha256 !== inventorySha256 ||
      migration.no_request_or_response_bodies !== true) {
    throw new Error("V2-024 request migration evidence identity or Git binding is invalid");
  }
  const approvedAt = assertV2024CurrentTime(migration.approved_at, now, "request migration approved_at");
  assertV2024InventoryAttestationOrder(inventory, approvedAt, "body");
  const collectedAt = Date.parse(inventory.collected_at);
  const inventoryApprovedAt = Date.parse(inventory.attestation.approved_at);
  const expiresAt = Date.parse(migration.expires_at);
  if (!isValidDateTime(migration.expires_at) ||
      expiresAt <= now ||
      expiresAt - approvedAt > V2_024_CUTOVER_EVIDENCE_MAX_AGE_MS) {
    throw new Error("V2-024 request migration evidence is expired or has an invalid validity window");
  }

  assertV2024EvidenceKeys(migration.telemetry, [
    "all_callers_emit_required_shape",
    "evidence_ref",
    "evidence_sha256",
    "longest_retry_queue_retention_seconds",
    "observed_duration_seconds",
    "source",
    "unknown_caller_count",
    "window_ended_at",
    "window_started_at",
  ], "request migration telemetry");
  const windowStartedAt = assertV2024CurrentTime(
    migration.telemetry.window_started_at,
    now,
    "telemetry window_started_at",
  );
  const windowEndedAt = assertV2024CurrentTime(
    migration.telemetry.window_ended_at,
    now,
    "telemetry window_ended_at",
  );
  const retention = migration.telemetry.longest_retry_queue_retention_seconds;
  const observed = migration.telemetry.observed_duration_seconds;
  const windowDuration = Math.floor((windowEndedAt - windowStartedAt) / 1000);
  if (migration.telemetry.source !== "catalog-publish-route-telemetry" ||
      !/^evidence:[A-Za-z0-9._:-]+$/.test(migration.telemetry.evidence_ref ?? "") ||
      !/^sha256:[0-9a-f]{64}$/.test(migration.telemetry.evidence_sha256 ?? "") ||
      !Number.isInteger(retention) || retention <= 0 ||
      !Number.isInteger(observed) ||
      observed < retention ||
      observed > windowDuration + 1 ||
      windowDuration < retention ||
      windowEndedAt > approvedAt ||
      collectedAt > inventoryApprovedAt ||
      inventoryApprovedAt > approvedAt ||
      migration.telemetry.unknown_caller_count !== 0 ||
      migration.telemetry.all_callers_emit_required_shape !== true) {
    throw new Error(
      "V2-024 request migration telemetry must cover retry retention with zero unknown callers",
    );
  }

  assertV2024EvidenceKeys(migration.cutover_drain, [
    "evidence_ref",
    "evidence_sha256",
    "legacy_body_connections",
    "legacy_body_in_flight_publish_work",
    "legacy_body_instances",
    "legacy_body_queued_publish_work",
    "observed_at",
  ], "body cutover drain evidence");
  const drainObservedAt = assertV2024CurrentTime(
    migration.cutover_drain.observed_at,
    now,
    "body cutover drain observed_at",
  );
  if (!/^evidence:[A-Za-z0-9._:-]+$/.test(migration.cutover_drain.evidence_ref ?? "") ||
      !/^sha256:[0-9a-f]{64}$/.test(migration.cutover_drain.evidence_sha256 ?? "") ||
      drainObservedAt > approvedAt ||
      migration.cutover_drain.legacy_body_connections !== 0 ||
      migration.cutover_drain.legacy_body_in_flight_publish_work !== 0 ||
      migration.cutover_drain.legacy_body_instances !== 0 ||
      migration.cutover_drain.legacy_body_queued_publish_work !== 0) {
    throw new Error("V2-024 body cutover drain evidence must prove zero legacy-body work and instances");
  }

  validateV2024MigrationApprovals(migration.approvals, approvedAt, now, "body");
}

function validateV2024MigrationApprovals(approvals, approvedAt, now, label) {
  assertV2024EvidenceKeys(
    approvals,
    ["api_platform_owner", "deployment_owner"],
    `${label} migration approvals`,
  );
  for (const [role, approval] of Object.entries(approvals)) {
    assertV2024EvidenceKeys(
      approval,
      ["approved", "approved_at", "owner_ref"],
      `${label} ${role} approval`,
    );
    if (approval.approved !== true || !nonEmptyString(approval.owner_ref)) {
      throw new Error(`V2-024 ${label} migration ${role} approval is invalid`);
    }
    const roleApprovedAt = assertV2024CurrentTime(
      approval.approved_at,
      now,
      `${label} ${role} approved_at`,
    );
    if (roleApprovedAt > approvedAt) {
      throw new Error(`V2-024 ${label} migration ${role} approval is newer than cutover approval`);
    }
  }
}

function assertV2024EvidenceKeys(value, keys, label) {
  if (value === null ||
      typeof value !== "object" ||
      Array.isArray(value) ||
      canonicalJSONString(Object.keys(value).sort()) !== canonicalJSONString([...keys].sort())) {
    throw new Error(`V2-024 ${label} has missing or extra fields`);
  }
}

function assertV2024CurrentTime(value, now, label) {
  const timestamp = Date.parse(value);
  if (!isValidDateTime(value) ||
      timestamp > now ||
      now - timestamp > V2_024_CUTOVER_EVIDENCE_MAX_AGE_MS) {
    throw new Error(`V2-024 ${label} is stale or invalid`);
  }
  return timestamp;
}

function blockedV2024PublishRequestMutation(reason, ordinary = []) {
  return {
    change_class: "breaking",
    publish_request_mutation_state: "blocked",
    publish_request_mutation_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

function blockedV2024PublishHeaderMutation(reason, ordinary = []) {
  return {
    change_class: "breaking",
    publish_header_mutation_state: "blocked",
    publish_header_mutation_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

function blockedV2024PublishHeader(reason, ordinary = []) {
  return {
    change_class: "breaking",
    publish_header_migration_state: "blocked",
    publish_header_migration_ids: [],
    publish_header_migration_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

function classifyV2024ProjectionChanges(baseline, current) {
  return Object.keys(baseline).flatMap((surface) =>
    classifyOpenAPIChange(baseline[surface], current[surface], "V2-050").changes
      .map((change) => ({ surface, ...change })));
}

function blockedV2024RequiredResponse(reason, ordinary = []) {
  return {
    change_class: "breaking",
    required_response_exception_state: "blocked",
    required_response_exception_ids: [],
    required_response_exception_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

function blockedV2024PublishRequest(reason, ordinary = []) {
  return {
    change_class: "breaking",
    publish_request_migration_state: "blocked",
    publish_request_migration_ids: [],
    publish_request_migration_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

export async function loadV2033RequiredResponseAuthority(root) {
  const authority = await deriveV2033RequiredResponseProjection(root);
  const { projection, reviewedHead } = authority;
  const fixturePath = join(root, V2_033_REQUIRED_RESPONSE_FIXTURE_PATH);
  const fixtureText = await readFile(fixturePath, "utf8");
  const fixture = parseIJSON(fixtureText, V2_033_REQUIRED_RESPONSE_FIXTURE_PATH);
  const expectedKeys = ["exception_id", "plan_27_reviewed_head", "projection_sha256", "schema_version", "service", "storefront"];
  if (canonicalJSONString(Object.keys(fixture).sort()) !== canonicalJSONString(expectedKeys)) {
    throw new Error("V2-033 required-response fixture has missing or extra top-level fields");
  }
  if (fixture.schema_version !== V2_033_REQUIRED_RESPONSE_FIXTURE_SCHEMA ||
      fixture.exception_id !== V2_033_REQUIRED_RESPONSE_EXCEPTION_ID ||
      fixture.plan_27_reviewed_head !== reviewedHead) {
    throw new Error("V2-033 required-response fixture identity or reviewed-head binding is invalid");
  }
  const canonicalProjection = authority.canonicalProjection;
  const digest = sha256(canonicalProjection);
  if (fixture.projection_sha256 !== digest ||
      canonicalJSONString({ service: fixture.service, storefront: fixture.storefront }) !== canonicalProjection) {
    throw new Error("V2-033 required-response fixture projection or digest diverges from the approved Git objects");
  }
  if (`${canonicalJSONString(fixture)}\n` !== fixtureText) {
    throw new Error("V2-033 required-response fixture bytes are not RFC 8785 canonical JSON");
  }
  return { fixture, projection, reviewedHead, canonicalProjection };
}

export async function deriveV2033RequiredResponseProjection(root) {
  const verdictText = await readFile(join(root, V2_033_PLAN_27_VERDICT_PATH), "utf8");
  const verdict = parseIJSON(verdictText, V2_033_PLAN_27_VERDICT_PATH);
  const reviewedHead = verdict?.reviewed_head;
  const approved = verdict?.aggregate_verdict?.slice_scope_verdict === "APPROVE_SLICE_SCOPE"
    && verdict?.reviewers?.some((reviewer) => reviewer?.slice_scope_verdict === "APPROVE_SLICE_SCOPE");
  if (!/^[0-9a-f]{40}$/.test(reviewedHead ?? "") ||
      reviewedHead !== V2_033_APPROVED_PLAN_27_HEAD ||
      !approved) {
    throw new Error("V2-033 Plan 27 verdict must record a canonical reviewed_head and APPROVE_SLICE_SCOPE");
  }
  const ancestor = spawnSync("git", ["merge-base", "--is-ancestor", reviewedHead, "HEAD"], {
    cwd: root,
    encoding: "utf8",
  });
  if (ancestor.status !== 0) {
    throw new Error(`V2-033 Plan 27 reviewed head ${reviewedHead} is not an ancestor of this checkout`);
  }

  const projection = {};
  for (const surface of ["service", "storefront"]) {
    const sourcePath = V2_033_REQUIRED_RESPONSE_SOURCE_PATHS[surface];
    const blob = spawnSync("git", ["show", `${reviewedHead}:${sourcePath}`], {
      cwd: root,
      encoding: "utf8",
      maxBuffer: 64 * 1024 * 1024,
    });
    if (blob.status !== 0) {
      throw new Error(`cannot read approved V2-033 Git object ${reviewedHead}:${sourcePath}`);
    }
    projection[surface] = projectV2033RequiredResponseOpenAPI(
      parseIJSON(blob.stdout, `${reviewedHead}:${sourcePath}`),
      surface,
    );
  }
  assertNoImportKindPlacement(projection);
  const canonicalProjection = canonicalJSONString(projection);
  return {
    projection,
    reviewedHead,
    canonicalProjection,
    projectionSha256: sha256(canonicalProjection),
  };
}

export async function renderV2033RequiredResponseFixture(root) {
  const authority = await deriveV2033RequiredResponseProjection(root);
  return `${canonicalJSONString({
    schema_version: V2_033_REQUIRED_RESPONSE_FIXTURE_SCHEMA,
    exception_id: V2_033_REQUIRED_RESPONSE_EXCEPTION_ID,
    plan_27_reviewed_head: authority.reviewedHead,
    projection_sha256: authority.projectionSha256,
    service: authority.projection.service,
    storefront: authority.projection.storefront,
  })}\n`;
}

export function createV2033ImportKindCandidate(projection) {
  const candidate = structuredClone(projection);
  for (const [surface, inventory] of Object.entries(V2_033_REQUIRED_RESPONSE_INVENTORY)) {
    for (const [method, path, , schemaName, requiredAfter, responseStatus] of inventory) {
      const schema = candidate?.[surface]?.components?.schemas?.[schemaName];
      if (!schema || schema.type !== "object" || !Array.isArray(schema.required) || !schema.properties) {
        throw new Error(`V2-033 required-response target schema ${surface}/${schemaName} is invalid`);
      }
      schema.properties.import_kind = {
        type: "string",
        enum: ["stock_sheet", "fresh_produce_sheet"],
        "x-zapna-enum-mode": "closed",
      };
      const index = requiredAfter === null ? -1 : schema.required.indexOf(requiredAfter);
      if (requiredAfter !== null && index < 0) {
        throw new Error(`V2-033 required-response target ${surface}/${schemaName} lacks ${requiredAfter}`);
      }
      schema.required.splice(index + 1, 0, "import_kind");
      const operation = candidate?.[surface]?.paths?.[path]?.[method];
      const routeExample = operation?.["x-zapna-example"];
      const responseExample = operation?.responses?.[responseStatus]
        ?.content?.["application/json"]?.example?.data;
      if (!routeExample || !responseExample) {
        throw new Error(`V2-033 required-response examples ${surface}/${method} ${path} are invalid`);
      }
      routeExample.import_kind = "stock_sheet";
      responseExample.import_kind = "stock_sheet";
    }
  }
  return candidate;
}

export function projectV2033RequiredResponseTargets(projection) {
  const targetPaths = new Set();
  const requiredPaths = [];
  for (const [surface, inventory] of Object.entries(V2_033_REQUIRED_RESPONSE_INVENTORY)) {
    for (const [method, path, , schemaName, , responseStatus] of inventory) {
      const schemaPath = `$.${surface}.components.schemas.${schemaName}`;
      targetPaths.add(`${schemaPath}.properties.import_kind`);
      requiredPaths.push({
        prefix: `${schemaPath}.required[`,
        suffix: "]",
      });
      targetPaths.add(`$.${surface}.paths.${path}.${method}.x-zapna-example.import_kind`);
      targetPaths.add(
        `$.${surface}.paths.${path}.${method}.responses.${responseStatus}.content.application/json.example.data.import_kind`,
      );
    }
  }

  const unexpectedPlacements = [];
  walkJSON(projection, (_value, key, path) => {
    if (key !== "import_kind") return;
    const isRequiredTarget = requiredPaths.some(({ prefix, suffix }) =>
      path.startsWith(prefix) && path.endsWith(suffix) && /^\d+$/.test(path.slice(prefix.length, -suffix.length)));
    if (!targetPaths.has(path) && !isRequiredTarget) unexpectedPlacements.push(path);
  });
  if (unexpectedPlacements.length > 0) {
    throw new Error(
      `V2-033 target projection has unexpected import_kind placement: ${unexpectedPlacements.join(", ")}`,
    );
  }

  const rows = [];
  for (const [surface, inventory] of Object.entries(V2_033_REQUIRED_RESPONSE_INVENTORY)) {
    for (const [method, path, operationId, schemaName, requiredAfter, responseStatus] of inventory) {
      const schema = projection?.[surface]?.components?.schemas?.[schemaName];
      if (!schema || schema.type !== "object" || !schema.properties || !Array.isArray(schema.required)) {
        throw new Error(`V2-033 required-response target schema ${surface}/${schemaName} is invalid`);
      }
      const importKind = schema.properties.import_kind;
      if (!importKind || typeof importKind !== "object" || Array.isArray(importKind)) {
        throw new Error(`V2-033 required-response target schema ${surface}/${schemaName} lacks import_kind`);
      }
      const requiredIndexes = schema.required
        .map((member, index) => member === "import_kind" ? index : -1)
        .filter((index) => index >= 0);
      if (requiredIndexes.length !== 1) {
        throw new Error(
          `V2-033 required-response target schema ${surface}/${schemaName} must require import_kind exactly once`,
        );
      }
      const requiredAfterIndexes = schema.required
        .map((member, index) => member === requiredAfter ? index : -1)
        .filter((index) => index >= 0);
      if (requiredAfter !== null && requiredAfterIndexes.length !== 1) {
        throw new Error(`V2-033 required-response target ${surface}/${schemaName} lacks unique ${requiredAfter}`);
      }
      const expectedIndex = requiredAfter === null ? 0 : requiredAfterIndexes[0] + 1;
      if (requiredIndexes[0] !== expectedIndex) {
        throw new Error(
          `V2-033 required-response target schema ${surface}/${schemaName} places import_kind at the wrong required index`,
        );
      }
      const operation = projection?.[surface]?.paths?.[path]?.[method];
      if (!operation || operation.operationId !== operationId) {
        throw new Error(`V2-033 required-response target ${surface}/${method.toUpperCase()} ${path} is invalid`);
      }
      const routeExample = operation["x-zapna-example"];
      const responseExample = operation.responses?.[responseStatus]
        ?.content?.["application/json"]?.example?.data;
      if (!routeExample || typeof routeExample !== "object" || !("import_kind" in routeExample) ||
        !responseExample || typeof responseExample !== "object" || !("import_kind" in responseExample)) {
        throw new Error(`V2-033 required-response examples ${surface}/${method} ${path} are invalid`);
      }
      rows.push({
        surface,
        method,
        path,
        operationId,
        schema: {
          name: schemaName,
          required_after: requiredAfter,
          import_kind: structuredClone(importKind),
        },
        route_example_import_kind: structuredClone(routeExample.import_kind),
        response_example_import_kind: structuredClone(responseExample.import_kind),
      });
    }
  }
  return rows;
}

export async function classifyV2033RequiredResponseException(root, candidate) {
  let authority;
  try {
    authority = await loadV2033RequiredResponseAuthority(root);
  } catch (error) {
    return blockedV2033RequiredResponse(error.message);
  }
  const expected = createV2033ImportKindCandidate(authority.projection);
  if (canonicalJSONString(candidate) !== canonicalJSONString(expected)) {
    return blockedV2033RequiredResponse("candidate differs from the exact eight-member V2-033 required-response addition");
  }

  const ordinary = [];
  for (const surface of ["service", "storefront"]) {
    const classification = classifyOpenAPIChange(
      authority.projection[surface],
      candidate[surface],
      "V2-050",
    );
    ordinary.push(...classification.changes.map((item) => ({ surface, ...item })));
  }
  const expectedEvidence = v2033RequiredResponseExpectedEvidence();
  const actualEvidence = ordinary.map(v2033RequiredResponseEvidenceKey).sort(compareUnicodeCodePoints);
  if (canonicalJSONString(actualEvidence) !== canonicalJSONString(expectedEvidence)) {
    return blockedV2033RequiredResponse("ordinary comparator did not produce the exact eight required-response records", ordinary);
  }
  const exceptionChanges = ordinary.map((item) => ({
    ...item,
    change_class: "additive",
    required_response_exception_id: V2_033_REQUIRED_RESPONSE_EXCEPTION_ID,
  }));
  return {
    change_class: "additive",
    required_response_exception_state: "applicable",
    required_response_exception_ids: [V2_033_REQUIRED_RESPONSE_EXCEPTION_ID],
    required_response_exception_changes: exceptionChanges,
    ordinary_compatibility_changes: [],
  };
}

function blockedV2033RequiredResponse(reason, ordinary = []) {
  return {
    change_class: "breaking",
    required_response_exception_state: "blocked",
    required_response_exception_ids: [],
    required_response_exception_changes: [],
    ordinary_compatibility_changes: ordinary,
    blocking_reason: reason,
  };
}

function v2033RequiredResponseExpectedEvidence() {
  const projection = {};
  for (const surface of ["service", "storefront"]) {
    projection[surface] = V2_033_REQUIRED_RESPONSE_INVENTORY[surface].map(([method, path]) =>
      `${surface}\u0000${method} ${path} response.data.import_kind was added as required\u0000${method} ${path} response.data\u0000false`);
  }
  return [...projection.service, ...projection.storefront].sort(compareUnicodeCodePoints);
}

function v2033RequiredResponseEvidenceKey(item) {
  return `${item.surface}\u0000${item.message}\u0000${item.path}\u0000${item.compatibility_exempt}`;
}

function v2024CompatibilityEvidenceKey(item) {
  return `${item.surface}\u0000${item.message}\u0000${item.path}\u0000${item.compatibility_exempt}`;
}

function projectV2024CompatibilityOpenAPI(openapi, surface, inventory) {
  const paths = {};
  for (const [method, path, operationId] of inventory) {
    const sourcePathItem = openapi?.paths?.[path];
    const operation = sourcePathItem?.[method];
    if (!operation || operation.operationId !== operationId) {
      throw new Error(`V2-024 ${surface} source lacks exact ${method.toUpperCase()} ${path} ${operationId}`);
    }
    if (!paths[path]) {
      paths[path] = Object.fromEntries(
        Object.entries(sourcePathItem)
          .filter(([key]) => !isHTTPMethod(key))
          .map(([key, value]) => [key, structuredClone(value)]),
      );
    }
    paths[path][method] = structuredClone(operation);
  }
  const projection = {
    openapi: openapi.openapi,
    info: structuredClone(openapi.info),
    paths,
    components: {},
  };
  for (const key of ["jsonSchemaDialect", "servers", "tags", "externalDocs"]) {
    if (openapi[key] !== undefined) projection[key] = structuredClone(openapi[key]);
  }
  includeV2033ReferenceClosure(openapi, projection);
  return projection;
}

function projectV2024ResponseOpenAPI(openapi, surface, inventory) {
  const projection = projectV2024CompatibilityOpenAPI(openapi, surface, inventory);
  stripV2024PublishHeader(projection);
  stripV2024PublishBodyMembers(projection);
  return projection;
}

function projectV2024PublishHeaderOpenAPI(openapi) {
  const projection = projectV2024CompatibilityOpenAPI(
    openapi,
    "service",
    V2_024_REQUEST_OPERATIONS.service,
  );
  stripV2024PublishBodyMembers(projection);
  return projection;
}

function projectV2024PublishRequestOpenAPI(openapi) {
  const projection = projectV2024CompatibilityOpenAPI(
    openapi,
    "service",
    V2_024_REQUEST_OPERATIONS.service,
  );
  stripV2024PublishHeader(projection);
  return projection;
}

export function projectDeferredV2024ServiceOpenAPI(serviceDocument) {
  const projection = structuredClone(serviceDocument);
  stripV2024PublishHeader(projection);
  return projection;
}

export function stringifyGoJSON(value) {
  return JSON.stringify(value, null, 2).replace(/[&<>\u2028\u2029]/g, (character) => ({
    "&": "\\u0026",
    "<": "\\u003c",
    ">": "\\u003e",
    "\u2028": "\\u2028",
    "\u2029": "\\u2029",
  })[character]);
}

function stripV2024PublishHeader(projection) {
  const operation = projection.paths?.["/v1/internal/catalog/publish"]?.post;
  if (Array.isArray(operation?.parameters)) {
    operation.parameters = operation.parameters.filter((parameter) =>
      parameter?.in !== "header" || parameter?.name !== "X-Internal-API-Version");
  }
}

function stripV2024PublishBodyMembers(projection) {
  for (const [schemaName, member] of V2_024_PUBLISH_REQUEST_SCHEMA_ADDITIONS) {
    const schema = projection.components?.schemas?.[schemaName];
    if (!schema) continue;
    delete schema.properties?.[member];
    if (Array.isArray(schema.required)) {
      schema.required = schema.required.filter((name) => name !== member);
    }
  }
}

function assertNoV2024CompatibilityPlacements(responseProjection, headerProjection, requestProjection) {
  const responsePlacements = [];
  const forbiddenResponseMembers = new Set(["catalog_kind", "primary_image_state", "listing_fanout_updated_count"]);
  walkJSON(responseProjection, (_value, key, path) => {
    if (forbiddenResponseMembers.has(key)) responsePlacements.push(path);
  });
  if (responsePlacements.length > 0) {
    throw new Error(`V2-024 response pre-change projection already contains compatibility members: ${responsePlacements.join(", ")}`);
  }
  const headerPlacements = [];
  walkJSON(headerProjection, (value, key, path) => {
    if (key === "name" && value === "X-Internal-API-Version") headerPlacements.push(path);
  });
  if (headerPlacements.length > 0) {
    throw new Error(`V2-024 header pre-change projection already contains migration members: ${headerPlacements.join(", ")}`);
  }
  const requestPlacements = [];
  walkJSON(requestProjection, (_value, key, path) => {
    if (key === "catalog_kind" || key === "primary_image_state") requestPlacements.push(path);
  });
  if (requestPlacements.length > 0) {
    throw new Error(`V2-024 request pre-change projection already contains compatibility members: ${requestPlacements.join(", ")}`);
  }
}

function addV2024RequiredSchemaMember(schema, schemaName, member, requiredAfter, enumValues) {
  if (!schema || schema.type !== "object" || !schema.properties || !Array.isArray(schema.required)) {
    throw new Error(`V2-024 target schema ${schemaName} is invalid`);
  }
  if (Object.hasOwn(schema.properties, member) || schema.required.includes(member)) {
    throw new Error(`V2-024 target schema ${schemaName} already contains ${member}`);
  }
  const index = schema.required.indexOf(requiredAfter);
  if (index < 0) {
    throw new Error(`V2-024 target schema ${schemaName} lacks ${requiredAfter}`);
  }
  schema.properties[member] = enumValues
    ? { type: "string", enum: [...enumValues], "x-zapna-enum-mode": "closed" }
    : { type: "integer", minimum: 0 };
  schema.required.splice(index + 1, 0, member);
}

function setV2024ExampleMember(candidate, surface, path, method, status, memberPath, value) {
  const operation = candidate?.[surface]?.paths?.[path]?.[method];
  let current = operation?.responses?.[status]?.content?.["application/json"]?.example?.data;
  if (!current) {
    throw new Error(`V2-024 ${surface} ${method.toUpperCase()} ${path} response example is missing`);
  }
  for (const segment of memberPath.slice(0, -1)) {
    current = current?.[segment];
    if (!current || typeof current !== "object") {
      throw new Error(`V2-024 ${surface} ${method.toUpperCase()} ${path} example path is missing ${segment}`);
    }
  }
  current[memberPath.at(-1)] = value;
}

function projectV2033RequiredResponseOpenAPI(openapi, surface) {
  const inventory = V2_033_REQUIRED_RESPONSE_INVENTORY[surface];
  const paths = {};
  for (const [method, path, operationId] of inventory) {
    const sourcePathItem = openapi?.paths?.[path];
    const operation = sourcePathItem?.[method];
    if (!operation || operation.operationId !== operationId) {
      throw new Error(`approved ${surface} OpenAPI lacks exact ${method.toUpperCase()} ${path} ${operationId}`);
    }
    if (!paths[path]) {
      paths[path] = Object.fromEntries(
        Object.entries(sourcePathItem)
          .filter(([key]) => !isHTTPMethod(key))
          .map(([key, value]) => [key, structuredClone(value)]),
      );
    }
    paths[path][method] = structuredClone(operation);
  }
  const projection = {
    openapi: openapi.openapi,
    info: structuredClone(openapi.info),
    paths,
    components: {},
  };
  for (const key of ["jsonSchemaDialect", "servers", "tags", "externalDocs"]) {
    if (openapi[key] !== undefined) projection[key] = structuredClone(openapi[key]);
  }
  includeV2033ReferenceClosure(openapi, projection);
  return projection;
}

function includeV2033ReferenceClosure(source, projection) {
  const pending = [];
  walkJSON(projection.paths, (value, key) => {
    if (key === "$ref") pending.push(value);
  });
  walkJSON(projection.paths, (value, key) => {
    if (key !== "security" || !Array.isArray(value)) return;
    for (const requirement of value) {
      for (const name of Object.keys(requirement ?? {})) {
        pending.push(`#/components/securitySchemes/${escapeJSONPointer(name)}`);
      }
    }
  });
  const included = new Set();
  while (pending.length > 0) {
    const ref = pending.shift();
    if (typeof ref !== "string" || !ref.startsWith("#/components/")) {
      throw new Error(`V2-033 projection rejects external or non-component reference ${String(ref)}`);
    }
    const segments = ref.slice(2).split("/").map(unescapeJSONPointer);
    if (segments.length < 3 || segments[0] !== "components") {
      throw new Error(`V2-033 projection rejects malformed reference ${ref}`);
    }
    const [, section, name] = segments;
    const componentRef = `#/components/${escapeJSONPointer(section)}/${escapeJSONPointer(name)}`;
    if (!resolveJSONPointer(source, ref)) {
      throw new Error(`V2-033 projection has dangling reference ${ref}`);
    }
    if (included.has(componentRef)) continue;
    const component = source?.components?.[section]?.[name];
    if (component === undefined) {
      throw new Error(`V2-033 projection has ambiguous component reference ${ref}`);
    }
    included.add(componentRef);
    projection.components[section] ??= {};
    projection.components[section][name] = structuredClone(component);
    walkJSON(component, (value, key) => {
      if (key === "$ref") pending.push(value);
    });
  }
}

function assertNoImportKindPlacement(projection) {
  const placements = [];
  walkJSON(projection, (_value, key, path) => {
    if (key === "import_kind") placements.push(path);
  });
  if (placements.length > 0) {
    throw new Error(`approved V2-033 pre-change projection already contains import_kind: ${placements.join(", ")}`);
  }
}

function walkJSON(value, visit, path = "$") {
  if (!value || typeof value !== "object") return;
  if (Array.isArray(value)) {
    value.forEach((item, index) => walkJSON(item, visit, `${path}[${index}]`));
    return;
  }
  for (const [key, item] of Object.entries(value)) {
    visit(item, key, `${path}.${key}`);
    walkJSON(item, visit, `${path}.${key}`);
  }
}

function resolveJSONPointer(value, ref) {
  let current = value;
  for (const segment of ref.slice(2).split("/").map(unescapeJSONPointer)) {
    if (!current || typeof current !== "object" || !Object.hasOwn(current, segment)) return undefined;
    current = current[segment];
  }
  return current;
}

function escapeJSONPointer(value) {
  return String(value).replaceAll("~", "~0").replaceAll("/", "~1");
}

function unescapeJSONPointer(value) {
  return value.replaceAll("~1", "/").replaceAll("~0", "~");
}

function canonicalizeParameters(parameters, openapi) {
  if (!Array.isArray(parameters)) return [];
  return parameters
    .map((parameter) => canonicalizeParameter(resolveParameterRef(parameter, openapi), openapi))
    .filter(Boolean)
    .sort((left, right) => left.key.localeCompare(right.key));
}

function resolveParameterRef(parameter, openapi, seen = new Set()) {
  if (!parameter || typeof parameter !== "object") return parameter;
  if (!parameter.$ref) return parameter;
  if (seen.has(parameter.$ref)) return parameter;
  seen.add(parameter.$ref);
  const name = parameter.$ref.split("/").at(-1);
  const resolved = openapi.components?.parameters?.[name];
  return resolved ? resolveParameterRef(resolved, openapi, seen) : parameter;
}

function canonicalizeParameter(parameter, openapi) {
  if (!parameter || typeof parameter !== "object") return undefined;
  const location = typeof parameter.in === "string" ? parameter.in : "";
  const name = typeof parameter.name === "string" ? parameter.name : "";
  if (!location || !name) return undefined;
  const style = parameter.style ?? defaultParameterStyle(location);
  return {
    key: `${location}:${name}`,
    name,
    in: location,
    required: location === "path" ? true : Boolean(parameter.required),
    style,
    explode: parameter.explode ?? (style === "form"),
    allowReserved: parameter.allowReserved ?? false,
    schema: parameter.schema ? resolveRefs(parameter.schema, openapi) : undefined,
    content: canonicalizeParameterContent(parameter.content, openapi),
  };
}

function defaultParameterStyle(location) {
  return location === "query" || location === "cookie" ? "form" : "simple";
}

function canonicalizeParameterContent(content, openapi) {
  if (!content || typeof content !== "object") return undefined;
  const result = {};
  for (const [mediaType, media] of Object.entries(content).sort(([left], [right]) => left.localeCompare(right))) {
    result[mediaType] = {
      schema: media?.schema ? resolveRefs(media.schema, openapi) : undefined,
    };
  }
  return result;
}

function compareParameters(baseline, current, operationLocation, path, changes) {
  const currentByKey = new Map((current ?? []).map((parameter) => [parameter.key, parameter]));
  const baselineByKey = new Map((baseline ?? []).map((parameter) => [parameter.key, parameter]));

  for (const parameter of baseline ?? []) {
    const currentParameter = currentByKey.get(parameter.key);
    const label = `${operationLocation} ${parameter.in} parameter ${parameter.name}`;
    if (!currentParameter) {
      changes.push(change("breaking", `${label} was removed`, path));
      continue;
    }
    if (currentParameter.required !== parameter.required) {
      changes.push(change("breaking", `${label} requiredness changed`, path));
    }
    for (const field of ["style", "explode", "allowReserved"]) {
      if (stableStringify(currentParameter[field]) !== stableStringify(parameter[field])) {
        changes.push(change("breaking", `${label} ${field} changed`, path));
      }
    }
    if (stableStringify(stripDescription(currentParameter.content)) !== stableStringify(stripDescription(parameter.content))) {
      changes.push(change("breaking", `${label} content changed`, path));
    }
    compareSchemas(parameter.schema, currentParameter.schema, "request", `${label} schema`, changes);
  }

  for (const parameter of current ?? []) {
    if (baselineByKey.has(parameter.key)) continue;
    changes.push(change(parameter.required ? "breaking" : "additive", `${operationLocation} ${parameter.in} parameter ${parameter.name} was added as ${parameter.required ? "required" : "optional"}`, path));
  }
}

function compareSchemas(baseline, current, direction, location, changes, compatibilityExempt = false) {
  if (!baseline && !current) return;
  if (!baseline || !current) {
    changes.push(change("breaking", `${location} schema presence changed`, location, compatibilityExempt));
    return;
  }
  const baselineType = schemaType(baseline);
  const currentType = schemaType(current);
  if (baselineType !== currentType || (baseline.format ?? "") !== (current.format ?? "") || (baseline["x-zapna-unit"] ?? "") !== (current["x-zapna-unit"] ?? "")) {
    changes.push(change("breaking", `${location} field type, format, or unit changed`, location, compatibilityExempt));
    return;
  }
  const acceptedEnumExpansion = compareEnumSchema(baseline, current, location, changes, compatibilityExempt);

  if (baselineType === "object") {
    const baselineProps = baseline.properties ?? {};
    const currentProps = current.properties ?? {};
    const baselineRequired = new Set(baseline.required ?? []);
    const currentRequired = new Set(current.required ?? []);
    for (const prop of Object.keys(baselineProps)) {
      if (!Object.hasOwn(currentProps, prop)) {
        changes.push(change("breaking", `${location}.${prop} was removed`, location, compatibilityExempt));
        continue;
      }
      if (baselineRequired.has(prop) !== currentRequired.has(prop)) {
        changes.push(change("breaking", `${location}.${prop} requiredness changed`, location, compatibilityExempt));
      }
      compareSchemas(baselineProps[prop], currentProps[prop], direction, `${location}.${prop}`, changes, compatibilityExempt);
    }
    for (const prop of Object.keys(currentProps)) {
      if (Object.hasOwn(baselineProps, prop)) continue;
      changes.push(change(currentRequired.has(prop) ? "breaking" : "additive", `${location}.${prop} was added as ${currentRequired.has(prop) ? "required" : "optional"}`, location, compatibilityExempt && currentRequired.has(prop)));
    }
    return;
  }
  if (baselineType === "array") {
    compareSchemas(baseline.items, current.items, direction, `${location}[]`, changes, compatibilityExempt);
    return;
  }
  const baselineComparable = stripDescription(baseline);
  const currentComparable = stripDescription(current);
  if (acceptedEnumExpansion) {
    delete baselineComparable.enum;
    delete currentComparable.enum;
  }
  if (stableStringify(baselineComparable) !== stableStringify(currentComparable)) {
    changes.push(change("breaking", `${location} schema changed`, location, compatibilityExempt));
  }
}

function compareEnumSchema(baseline, current, location, changes, compatibilityExempt = false) {
  if (!Array.isArray(baseline.enum) && !Array.isArray(current.enum)) return false;
  if (!Array.isArray(baseline.enum) || !Array.isArray(current.enum)) {
    changes.push(change("breaking", `${location} enum presence changed`, location, compatibilityExempt));
    return false;
  }
  const mode = current["x-zapna-enum-mode"] ?? baseline["x-zapna-enum-mode"];
  const before = new Set(baseline.enum.map(String));
  const after = new Set(current.enum.map(String));
  const removed = [...before].filter((value) => !after.has(value));
  const added = [...after].filter((value) => !before.has(value));
  if (removed.length === 0 && mode === "closed" && added.length > 0 &&
    isAcceptedV2029FreshProduceEnumExpansion(location, baseline.enum, current.enum)) {
    changes.push(change("additive", `${location} added the accepted fresh-produce kind`, location));
    return true;
  }
  if (removed.length > 0 || (mode === "closed" && added.length > 0)) {
    changes.push(change("breaking", `${location} closed enum values changed`, location, compatibilityExempt));
    return false;
  }
  if (mode === "open" && added.length > 0) {
    changes.push(change("additive", `${location} open enum values were added`, location));
  }
  return false;
}

function isAcceptedV2029FreshProduceEnumExpansion(location, baselineValues, currentValues) {
  const acceptedLocations = new Set([
    "get /v1/uploads/{upload_id} response.data.kind",
    "post /v1/uploads/{upload_id}/finalize response.data.kind",
    "post /v1/uploads/{upload_id}/cancel response.data.kind",
    "get /v1/internal/uploads/{upload_id}/ready-for-parse response.data.kind",
  ]);
  if (!acceptedLocations.has(location)) return false;
  const exactExpansion = (before, after) =>
    sameStrings(baselineValues, before) && baselineValues.length === before.length &&
    sameStrings(currentValues, after) && currentValues.length === after.length;
  return exactExpansion(
    ["stock_sheet", "product_image"],
    ["stock_sheet", "fresh_produce_sheet", "product_image"],
  ) || exactExpansion(
    ["stock_sheet"],
    ["stock_sheet", "fresh_produce_sheet"],
  );
}

export function findOpenAPIEnumModeViolations(openapi) {
  const violations = [];
  visitSchema(openapi, "openapi", (schema, location) => {
    if (!Array.isArray(schema.enum)) return;
    const mode = schema["x-zapna-enum-mode"];
    if (mode !== "open" && mode !== "closed") {
      violations.push({ location, mode });
    }
  });
  return violations;
}

export async function checkOldClientCompatibilityFixtures(root) {
  if (!(await fileExists(join(root, OLD_CLIENT_COMPAT_FIXTURE_PATH)))) {
    return {
      code: "OLD-CLIENT-COMPAT-FIXTURES",
      status: "fail",
      message: "Old-client compatibility fixtures are missing.",
      owner: "Client Platform",
      action: "Add supported old-client compatibility fixtures for V2-050.",
      paths: [OLD_CLIENT_COMPAT_FIXTURE_PATH],
    };
  }
  const fixture = await readJson(join(root, OLD_CLIENT_COMPAT_FIXTURE_PATH));
  const failures = [];
  if (fixture.schema_version !== "old-client-compatibility-fixtures.v1") {
    failures.push("fixture schema_version must be old-client-compatibility-fixtures.v1");
  }
  for (const key of [
    "unknown_optional_response_fields",
    "new_optional_request_defaults",
    "deprecated_route_headers",
    "sunset_route_problems",
    "blocked_client_problems",
    "support_windows",
  ]) {
    if (!Array.isArray(fixture[key]) || fixture[key].length === 0) {
      failures.push(`${key} must include at least one fixture`);
    }
  }
  const blockedStatuses = new Set((fixture.blocked_client_problems ?? []).map((item) => item.expected_status));
  for (const requiredStatus of [426, 503]) {
    if (!blockedStatuses.has(requiredStatus)) {
      failures.push(`blocked_client_problems must include expected_status ${requiredStatus}`);
    }
  }

  for (const item of fixture.unknown_optional_response_fields ?? []) {
    for (const pointer of item.required_known_fields ?? []) {
      if (readPointer(item.current_response, pointer) === undefined) {
        failures.push(`${item.name} missing required old-client field ${pointer}`);
      }
    }
  }

  for (const item of fixture.new_optional_request_defaults ?? []) {
    for (const [field, expected] of Object.entries(item.expected_defaults ?? {})) {
      if (Object.hasOwn(item.old_client_request_body ?? {}, field)) {
        failures.push(`${item.name} old-client request unexpectedly included new optional field ${field}`);
      }
      if (stableStringify(item.server_defaulted_body?.[field]) !== stableStringify(expected)) {
        failures.push(`${item.name} default for ${field} = ${stableStringify(item.server_defaulted_body?.[field])}, want ${stableStringify(expected)}`);
      }
    }
  }

  for (const item of fixture.deprecated_route_headers ?? []) {
    for (const header of ["Deprecation", "Sunset", "Link", "X-Zapna-Route-Status", "X-Zapna-Schema-Version"]) {
      if (!item.headers?.[header]) failures.push(`${item.name} missing ${header}`);
    }
    if (item.client_warning_metadata?.route_status !== "deprecated") {
      failures.push(`${item.name} missing deprecated warning metadata`);
    }
  }

  for (const item of fixture.sunset_route_problems ?? []) {
    if (item.status !== 410) failures.push(`${item.name} status ${item.status}, want 410`);
    if (!item.problem?.meta?.successor || !item.problem?.meta?.migration_doc) {
      failures.push(`${item.name} sunset problem missing successor or migration_doc`);
    }
  }

  for (const item of fixture.blocked_client_problems ?? []) {
    if (item.status !== item.expected_status) failures.push(`${item.name} status ${item.status}, want ${item.expected_status}`);
    if (!["426", "503"].includes(String(item.expected_status))) {
      failures.push(`${item.name} expected status must be 426 or 503`);
    }
    if (!item.support_route) failures.push(`${item.name} missing support_route`);
  }

  for (const item of fixture.support_windows ?? []) {
    const computed = computeSupportUntil(item);
    if (computed === null) {
      if (item.expected_support_continues !== true) {
        failures.push(`${item.name} has fewer than two compatible production releases and must mark expected_support_continues=true`);
      }
      continue;
    }
    if (computed !== item.expected_support_until_at) {
      failures.push(`${item.name} support_until_at ${computed}, want ${item.expected_support_until_at}`);
    }
  }

  await validateSupportedOldClientParsers(root, fixture, failures);
  await validateV2033OldClientResponses(root, fixture, failures);

  return {
    code: "DRIFT-OLD-CLIENT-COMPAT-FIXTURES",
    status: failures.length === 0 ? "pass" : "fail",
    message: failures.length === 0 ? "Old-client compatibility fixtures passed." : failures.join("; "),
    owner: "Client Platform",
    action: failures.length === 0 ? "No action required." : "Fix old-client compatibility fixtures or current response behavior.",
    paths: [
      OLD_CLIENT_COMPAT_FIXTURE_PATH,
      V2_033_REQUIRED_RESPONSE_ADAPTER_PATH,
      V2_033_SEALED_OLD_CLIENT_PATH,
    ],
  };
}

async function validateV2033OldClientResponses(root, fixture, failures) {
  const adapter = fixture.v2_033_response_adapter;
  if (adapter?.adapter_module !== V2_033_REQUIRED_RESPONSE_ADAPTER_PATH ||
      adapter?.client_module !== V2_033_SEALED_OLD_CLIENT_PATH ||
      adapter?.sealed_client_sha256 !== V2_033_SEALED_OLD_CLIENT_SHA256) {
    failures.push("V2-033 response adapter metadata must use the literal adapter, sealed client, and fixed hash");
    return;
  }
  const cases = fixture.v2_033_required_response_additions;
  const expectedOperations = Object.keys(V2_033_OLD_CLIENT_RESPONSE_CASES);
  const actualOperations = Array.isArray(cases)
    ? cases.map((item) => item?.operation_id).sort(compareUnicodeCodePoints)
    : [];
  if (canonicalJSONString(actualOperations) !== canonicalJSONString([...expectedOperations].sort(compareUnicodeCodePoints))) {
    failures.push("v2_033_required_response_additions must equal the exact three public operation IDs");
    return;
  }
  for (const item of cases) {
    const expected = V2_033_OLD_CLIENT_RESPONSE_CASES[item.operation_id];
    if (canonicalJSONString([item.method, item.path, item.response_status]) !== canonicalJSONString(expected)) {
      failures.push(`${item.name} V2-033 old-client method, path, or response status drifted`);
      return;
    }
  }
  const clientBytes = await readFile(join(root, V2_033_SEALED_OLD_CLIENT_PATH));
  if (sha256(clientBytes) !== V2_033_SEALED_OLD_CLIENT_SHA256) {
    failures.push("V2-033 sealed old generated client bytes changed");
    return;
  }

  let clientModule;
  let adapterModule;
  try {
    clientModule = await import(pathToFileURL(join(root, V2_033_SEALED_OLD_CLIENT_PATH)).href);
    adapterModule = await import(pathToFileURL(join(root, V2_033_REQUIRED_RESPONSE_ADAPTER_PATH)).href);
  } catch (error) {
    failures.push(`V2-033 old-client adapter could not be imported: ${error.message}`);
    return;
  }
  const manifest = clientModule.OLD_GENERATED_CLIENT_SNAPSHOT;
  if (!frozenOldGeneratedClientManifestValid(manifest, "1.0.0") ||
      manifest.generated_core_sha256 !== V2_033_SEALED_GENERATED_CORE_SHA256 ||
      typeof adapterModule.executeV2033OldClientResponseCase !== "function") {
    failures.push("V2-033 old-client adapter or sealed generated-client manifest is invalid");
    return;
  }
  const adapterSource = await readFile(join(root, V2_033_REQUIRED_RESPONSE_ADAPTER_PATH), "utf8");
  if (adapterSource.includes("import_kind") || adapterSource.includes("JSON.parse")) {
    failures.push("V2-033 response adapter must not read the new member or replace the sealed parser");
  }

  for (const item of cases) {
    const kind = item?.current_response?.data?.import_kind;
    if (!["stock_sheet", "fresh_produce_sheet"].includes(kind)) {
      failures.push(`${item.name} must include a valid closed import_kind response value`);
      continue;
    }
    for (const forbidden of ["raw_values", "original_filename", "object_key", "signed_url", "publish_instruction"]) {
      if (jsonHasKey(item.current_response, forbidden)) {
        failures.push(`${item.name} contains forbidden response evidence field ${forbidden}`);
      }
    }
    try {
      const result = await adapterModule.executeV2033OldClientResponseCase(clientModule, item);
      if (canonicalJSONString(result.observation) !== canonicalJSONString(item.expected_old_client_observation)) {
        failures.push(`${item.name} old-client observation drifted`);
      }
      if (jsonHasKey(result.observation, "import_kind")) {
        failures.push(`${item.name} made import_kind required old-client knowledge`);
      }
      if (!Array.isArray(result.requests) || result.requests.length !== 1 ||
          result.requests[0].method !== item.method || result.requests[0].path !== item.path) {
        failures.push(`${item.name} old-client request method or path drifted`);
      }
      const requestBody = result.requests?.[0]?.body
        ? parseIJSON(result.requests[0].body, `${item.name} old-client request`)
        : undefined;
      if (jsonHasKey(requestBody, "import_kind")) {
        failures.push(`${item.name} old-client request unexpectedly sent import_kind`);
      }
    } catch (error) {
      failures.push(`${item.name} sealed old-client execution failed: ${error.message}`);
    }
  }
}

function jsonHasKey(value, expected) {
  if (!value || typeof value !== "object") return false;
  if (Array.isArray(value)) return value.some((item) => jsonHasKey(item, expected));
  return Object.entries(value).some(([key, item]) => key === expected || jsonHasKey(item, expected));
}

async function validateSupportedOldClientParsers(root, fixture, failures) {
  const clients = fixture.supported_old_clients;
  if (!Array.isArray(clients) || clients.length === 0) {
    failures.push("supported_old_clients must include at least one executable frozen generated client runner");
    return;
  }

  const requiredVersions = supportedOldClientVersionsFromReleaseEvidence(fixture, failures);
  const parserVersions = new Set();
  for (const client of clients) {
    const version = client?.client_package_version;
    const clientModule = client?.client_module;
    if (!version || typeof version !== "string") {
      failures.push("supported_old_clients entries must declare client_package_version");
      continue;
    }
    if (client.client_package_name !== OLD_GENERATED_CLIENT_PACKAGE) {
      failures.push(`${version} client_package_name must be ${OLD_GENERATED_CLIENT_PACKAGE}`);
    }
    if (client.generated_client_snapshot !== true) {
      failures.push(`${version} must declare generated_client_snapshot=true`);
    }
    if (client.parser_module) {
      failures.push(`${version} parser_module is parser-only evidence; use client_module with a frozen generated client runner`);
    }
    if (!clientModule || typeof clientModule !== "string" || !clientModule.startsWith(OLD_CLIENT_PARSER_PREFIX)) {
      failures.push(`${version} client_module must live under ${OLD_CLIENT_PARSER_PREFIX}`);
      continue;
    }
    if (!Array.isArray(client.fixtures) || client.fixtures.length === 0) {
      failures.push(`${version} supported_old_clients entry must include executable fixtures`);
      continue;
    }

    parserVersions.add(version);
    let runner;
    try {
      const module = await import(pathToFileURL(join(root, clientModule)).href);
      const manifest = module.OLD_GENERATED_CLIENT_SNAPSHOT;
      if (!frozenOldGeneratedClientManifestValid(manifest, version)) {
        failures.push(`${version} client_module must export OLD_GENERATED_CLIENT_SNAPSHOT matching ${OLD_GENERATED_CLIENT_PACKAGE}@${version}`);
        continue;
      }
      const surfaceFailures = oldGeneratedClientPublicSurfaceFailures(module, version);
      if (surfaceFailures.length > 0) {
        failures.push(`${version} frozen generated client public surface invalid: ${surfaceFailures.join(", ")}`);
        continue;
      }
      if (typeof module.createOldGeneratedClientFixtureRunner !== "function") {
        failures.push(`${version} client_module must export createOldGeneratedClientFixtureRunner`);
        continue;
      }
      runner = await module.createOldGeneratedClientFixtureRunner();
    } catch (error) {
      failures.push(`${version} client_module could not be imported: ${error.message}`);
      continue;
    }
    if (!runner || typeof runner.executeFixture !== "function") {
      failures.push(`${version} frozen generated client runner must expose executeFixture`);
      continue;
    }

    for (const parserCase of client.fixtures) {
      const executableFixture = executableOldClientFixture(fixture, parserCase, failures);
      if (!executableFixture) continue;
      try {
        const actual = await runner.executeFixture(executableFixture);
        if (stableStringify(actual) !== stableStringify(parserCase.expected_result)) {
          failures.push(`${version} ${parserCase.name} parsed ${stableStringify(actual)}, want ${stableStringify(parserCase.expected_result)}`);
        }
      } catch (error) {
        failures.push(`${version} ${parserCase.name} frozen generated client runner failed: ${error.message}`);
      }
    }
  }

  for (const version of requiredVersions) {
    if (!parserVersions.has(version)) {
      failures.push(`supported_old_clients missing executable parser for release api_client_version ${version}`);
    }
  }
}

function frozenOldGeneratedClientManifestValid(manifest, version) {
  return manifest?.package_name === OLD_GENERATED_CLIENT_PACKAGE
    && manifest?.package_version === version
    && manifest?.generated_client_snapshot === true
    && manifest?.api_major === API_MAJOR
    && typeof manifest?.generated_core_sha256 === "string"
    && manifest.generated_core_sha256.startsWith("sha256:")
    && Array.isArray(manifest?.public_exports)
    && REQUIRED_OLD_GENERATED_CLIENT_EXPORTS.every((exportName) => manifest.public_exports.includes(exportName))
    && Array.isArray(manifest?.exercised_behaviors)
    && ["unknown_optional_response_fields", "new_optional_request_defaults", "deprecated_route_headers", "sunset_route_problems", "blocked_client_problems"].every((behavior) => manifest.exercised_behaviors.includes(behavior));
}

function oldGeneratedClientPublicSurfaceFailures(module, version) {
  const failures = [];
  if (module.API_CLIENT_VERSION !== version) {
    failures.push(`API_CLIENT_VERSION must equal ${version}`);
  }
  for (const exportName of REQUIRED_OLD_GENERATED_CLIENT_EXPORTS) {
    if (exportName === "API_CLIENT_VERSION") continue;
    if (typeof module[exportName] !== "function") {
      failures.push(`${exportName} must be exported`);
    }
  }
  return failures;
}

function supportedOldClientVersionsFromReleaseEvidence(fixture, failures) {
  const versions = new Set();
  for (const window of fixture.support_windows ?? []) {
    for (const release of window.production_releases ?? []) {
      if (!release.compatible) continue;
      if (!release.api_client_version) {
        failures.push(`${window.name} compatible production release ${release.production_release_sequence} missing api_client_version`);
        continue;
      }
      versions.add(release.api_client_version);
    }
  }
  return versions;
}

function executableOldClientFixture(fixture, parserCase, failures) {
  const category = parserCase?.source_category;
  const sourceName = parserCase?.source_name;
  if (!category || !sourceName) {
    failures.push(`${parserCase?.name ?? "unnamed parser fixture"} must reference source_category and source_name`);
    return null;
  }
  const source = (fixture[category] ?? []).find((item) => item.name === sourceName);
  if (!source) {
    failures.push(`${parserCase.name} references missing ${category}/${sourceName}`);
    return null;
  }
  return { ...source, kind: category, parser_fixture_name: parserCase.name };
}

function readPointer(value, pointer) {
  if (pointer === "" || pointer === "/") return value;
  let current = value;
  for (const raw of pointer.split("/").slice(1)) {
    const segment = raw.replaceAll("~1", "/").replaceAll("~0", "~");
    current = current?.[segment];
    if (current === undefined) return undefined;
  }
  return current;
}

function computeSupportUntil(item) {
  const supportStart = addDaysUTC(item.policy_or_route_support_started_at, 180);
  const compatible = [...(item.production_releases ?? [])]
    .filter((release) => release.compatible)
    .sort((left, right) => Number(left.production_release_sequence) - Number(right.production_release_sequence));
  const secondCompatible = compatible[1];
  if (!secondCompatible) return null;
  const releaseWindow = addDaysUTC(secondCompatible.released_at, 14);
  return new Date(releaseWindow) > new Date(supportStart) ? releaseWindow : supportStart;
}

function addDaysUTC(isoDate, days) {
  const date = new Date(isoDate);
  date.setUTCDate(date.getUTCDate() + days);
  return date.toISOString();
}

function visitSchema(value, location, visitor) {
  if (!value || typeof value !== "object") return;
  if (Array.isArray(value)) {
    value.forEach((item, index) => visitSchema(item, `${location}[${index}]`, visitor));
    return;
  }
  visitor(value, location);
  for (const [key, child] of Object.entries(value)) {
    visitSchema(child, `${location}.${key}`, visitor);
  }
}

function firstSuccessJSONSchema(responses) {
  for (const status of Object.keys(responses ?? {}).sort()) {
    if (!status.startsWith("2")) continue;
    return responses[status]?.content?.["application/json"]?.schema;
  }
  return undefined;
}

function resolveContentSchema(schema, openapi) {
  if (!schema) return undefined;
  if (schema.$ref) {
    const name = schema.$ref.split("/").at(-1);
    return openapi.components?.schemas?.[name] ? resolveRefs(openapi.components.schemas[name], openapi) : schema;
  }
  return resolveRefs(schema, openapi);
}

function resolveRefs(schema, openapi, seen = new Set()) {
  if (!schema || typeof schema !== "object") return schema;
  if (Array.isArray(schema)) return schema.map((item) => resolveRefs(item, openapi, seen));
  if (schema.$ref) {
    if (seen.has(schema.$ref)) return schema;
    seen.add(schema.$ref);
    const name = schema.$ref.split("/").at(-1);
    return resolveRefs(openapi.components?.schemas?.[name] ?? schema, openapi, seen);
  }
  const resolved = {};
  for (const [key, value] of Object.entries(schema)) {
    resolved[key] = resolveRefs(value, openapi, seen);
  }
  return resolved;
}

function schemaType(schema) {
  const type = schema?.type;
  if (Array.isArray(type)) return type.sort().join("|");
  if (typeof type === "string") return type;
  if (schema?.properties) return "object";
  if (schema?.items) return "array";
  return "";
}

function stripDescription(value) {
  if (!value || typeof value !== "object") return value;
  if (Array.isArray(value)) return value.map(stripDescription);
  const out = {};
  for (const [key, child] of Object.entries(value)) {
    if (["description", "title", "examples", "example"].includes(key)) continue;
    out[key] = stripDescription(child);
  }
  return out;
}

function change(changeClass, message, path, compatibilityExempt = false) {
  return { change_class: changeClass, message, path, compatibility_exempt: compatibilityExempt };
}

function isInternalNonClientCompatibilityOperation(operation) {
  return operation.authClass === "internal_network" || operation.path === "/metrics" || operation.path === "/v1/openapi.json" || operation.path === "/v1/version";
}

function isAllowedV2004Path(path) {
  if (["/health", "/readiness", "/metrics", "/v1/openapi.json", "/v1/version"].includes(path)) return true;
  if (
    [
      "/v1/_meta/api-namespaces",
      "/v1/_meta/routes",
      "/v1/_meta/support/blocked-client",
      "/v1/_meta/version-policy",
      "/v1/_meta/web-build",
    ].includes(path)
  ) return true;
  if (/^\/v1\/webhooks\/(?:\{provider\}|[a-z][a-z0-9_-]*)$/.test(path)) return false;
  return [
    "/v1/public/",
    "/v1/auth/",
    "/v1/customer/",
    "/v1/operator/",
    "/v1/admin/",
    "/v1/system/",
    "/v1/webhooks/",
  ].some((prefix) => path.startsWith(prefix)) && !path.startsWith("/v1/op/") && !path.startsWith("/v1/platform/") && !path.includes("{tenant_slug}");
}

function isAllowedV2032Path(path) {
  return path === "/v1/internal/source-truth/guardrails/check" ||
    path === "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}" ||
    isAllowedV2004Path(path);
}

function isAllowedV2024Path(path) {
  return isAllowedV2024OwnedPath(path) ||
    isAllowedV2029PublicUploadPath(path) ||
    isAllowedV2033PublicImportPath(path) ||
    isAllowedV2004Path(path);
}

function isAllowedV2029PublicUploadPath(path) {
  return V2_029_UPLOAD_OPERATIONS.some((route) => route.internal === false && route.path === path);
}

function isAllowedV2033PublicImportPath(path) {
  return V2_033_IMPORT_PARSER_ROUTES.some((route) => route.internal === false && route.path === path);
}

function isNonPublicBoundaryCorrection(operation, serviceCurrent, usedOperationIDs) {
  const baselineNonPublic = operation.internal === true || operation.hidden === true ||
    operation.authAudience === "internal" || ["internal_network", "service_token", "provider_signature"].includes(operation.authClass) ||
    operation.path.startsWith("/v1/internal/") || ["/readiness", "/metrics", "/v1/openapi.json"].includes(operation.path);
  if (!baselineNonPublic || usedOperationIDs.has(operation.operationId)) return false;
  const retained = collectOperationDetails(serviceCurrent ?? {}).find((candidate) => candidate.key === operation.key);
  return Boolean(retained && retained.operationId === operation.operationId);
}

async function findSourceOperationIDUsage(root, operationIDs) {
  const candidates = new Set(operationIDs.filter(Boolean));
  const used = new Set();
  if (candidates.size === 0) return used;
  for (const sourceRoot of ["apps", "packages"]) {
    for (const path of await collectClientSourceFiles(join(root, sourceRoot), root)) {
      if (path.startsWith("packages/api-client-ts/src/generated/") || path.startsWith("packages/api-contracts/")) continue;
      const text = await readFile(join(root, path), "utf8");
      for (const operationID of candidates) {
        if (new RegExp(`\\b${escapeRegExp(operationID)}\\b`).test(text)) used.add(operationID);
      }
    }
  }
  return used;
}

async function collectClientSourceFiles(directory, root) {
  let entries = [];
  try {
    entries = await readdir(directory, { withFileTypes: true });
  } catch {
    return [];
  }
  const files = [];
  for (const entry of entries) {
    if (["node_modules", "dist", "build"].includes(entry.name)) continue;
    const child = join(directory, entry.name);
    if (entry.isDirectory()) files.push(...await collectClientSourceFiles(child, root));
    else if (entry.isFile() && /\.(?:ts|tsx|js|jsx|mjs|mts)$/.test(entry.name)) files.push(relative(root, child).replaceAll("\\", "/"));
  }
  return files;
}

export function filterStorefrontOpenAPI(serviceDocument) {
  const document = structuredClone(serviceDocument);
  const paths = {};
  const visibilityFindings = collectVisibilityFindings(serviceDocument);
  if (visibilityFindings.length > 0) {
    throw new Error(`OpenAPI visibility matrix is inconsistent: ${visibilityFindings.join("; ")}`);
  }
  for (const [path, item] of Object.entries(serviceDocument.paths ?? {})) {
    const filteredItem = {};
    for (const [method, operation] of Object.entries(item ?? {})) {
      if (!isHTTPMethod(method)) {
        filteredItem[method] = structuredClone(operation);
        continue;
      }
      if (!operationIsStorefrontReachable(path, operation)) continue;
      filteredItem[method] = structuredClone(operation);
    }
    if (Object.keys(filteredItem).some((key) => isHTTPMethod(key))) {
      paths[path] = filteredItem;
    }
  }
  document.paths = paths;
  pruneUnreachableComponents(document);
  return document;
}

export function collectVisibilityFindings(openapi) {
  const findings = [];
  for (const [path, item] of Object.entries(openapi.paths ?? {})) {
    for (const [method, operation] of Object.entries(item ?? {})) {
      if (!isHTTPMethod(method)) continue;
      const location = `${method.toUpperCase()} ${path}`;
      if (typeof operation?.["x-zapna-internal"] !== "boolean" || typeof operation?.["x-zapna-hidden"] !== "boolean") {
        findings.push(`${location} must declare boolean x-zapna-internal and x-zapna-hidden`);
        continue;
      }
      const internalPath = path.startsWith("/v1/internal/") || ["/readiness", "/metrics", "/v1/openapi.json"].includes(path);
      const internalAudience = operation["x-zapna-auth-audience"] === "internal";
      const internalAuth = operation["x-zapna-auth-class"] === "internal_network";
      if ((internalPath || internalAudience || internalAuth) && operation["x-zapna-internal"] !== true) {
        findings.push(`${location} has an internal signal but x-zapna-internal is false`);
      }
      if ((internalPath || internalAuth) && !internalAudience) {
        findings.push(`${location} has an internal path or auth class but a non-internal audience`);
      }
      if (operation["x-zapna-internal"] === true && !internalPath && !internalAudience && !internalAuth) {
        findings.push(`${location} declares x-zapna-internal without an internal path, audience, or auth class`);
      }
    }
  }
  return findings;
}

function operationIsStorefrontReachable(path, operation) {
  const authClass = operation?.["x-zapna-auth-class"];
  return operation?.["x-zapna-internal"] !== true &&
    operation?.["x-zapna-hidden"] !== true &&
    operation?.["x-zapna-auth-audience"] !== "internal" &&
    !path.startsWith("/v1/internal/") &&
    !["/readiness", "/metrics", "/v1/openapi.json"].includes(path) &&
    ["none", "bearer"].includes(authClass);
}

function pruneUnreachableComponents(openapi) {
  const components = openapi.components ?? {};
  const reachable = new Set();
  const queue = [];
  collectComponentRefs(openapi.paths ?? {}, queue);
  for (const item of Object.values(openapi.paths ?? {})) {
    for (const [method, operation] of Object.entries(item ?? {})) {
      if (!isHTTPMethod(method)) continue;
      for (const requirement of operation.security ?? []) {
        for (const scheme of Object.keys(requirement ?? {})) {
          queue.push(`#/components/securitySchemes/${scheme}`);
        }
      }
    }
  }
  while (queue.length > 0) {
    const reference = queue.shift();
    if (reachable.has(reference)) continue;
    reachable.add(reference);
    const parts = reference.split("/");
    if (parts.length !== 4 || parts[0] !== "#" || parts[1] !== "components") continue;
    const value = components?.[parts[2]]?.[parts[3]];
    collectComponentRefs(value, queue);
  }
  const pruned = {};
  for (const [section, values] of Object.entries(components)) {
    const kept = {};
    for (const [name, value] of Object.entries(values ?? {})) {
      if (reachable.has(`#/components/${section}/${name}`)) kept[name] = value;
    }
    if (Object.keys(kept).length > 0) pruned[section] = kept;
  }
  openapi.components = pruned;
}

function collectComponentRefs(value, refs) {
  if (Array.isArray(value)) {
    value.forEach((item) => collectComponentRefs(item, refs));
    return;
  }
  if (!value || typeof value !== "object") return;
  if (typeof value.$ref === "string" && value.$ref.startsWith("#/components/")) refs.push(value.$ref);
  Object.values(value).forEach((item) => collectComponentRefs(item, refs));
}

function isAllowedV2024OwnedPath(path) {
  return /^\/v1\/catalog\/(?:categories|listings(?:\/\{listing_id\})?)$/.test(path) ||
    path === "/v1/internal/catalog/publish" ||
    path === "/v1/internal/catalog/listings/{listing_id}/snapshot" ||
    path === "/v1/operator/catalog/listings/{listing_id}/visibility" ||
    path === "/v1/internal/source-truth/guardrails/check" ||
    path === "/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}";
}

function isRetiredV2050CompatibilityAlias(operation) {
  return operation.key === "get /v1/version" && operation.operationId === "getVersion";
}

function isRetiredV2050CompatibilityAliasPath(path, item, spec) {
  if (!usesCurrentAPIRouteRoots(spec) || path !== "/v1/version" || !item || typeof item !== "object") {
    return false;
  }
  const methods = Object.entries(item).filter(([method]) => isHTTPMethod(method));
  return methods.length === 1 && methods[0][0].toLowerCase() === "get" && methods[0][1]?.operationId === "getVersion";
}

export function isAllowedAPIPath(path, spec) {
  if (V2_050_OPERATOR_IMPORT_CONSUMER_SPEC_IDS.has(spec) && V2_050_OPERATOR_IMPORT_ROUTE_PATHS.has(path)) return true;
  if (spec === "V2-024") return isAllowedV2024Path(path);
  if (spec === "V2-029") return isAllowedV2029Path(path);
  if (spec === "V2-032") return isAllowedV2032Path(path);
  if (!usesCurrentAPIRouteRoots(spec)) return isAllowedV2004Path(path);
  return isAllowedV2024OwnedPath(path) || isAllowedCurrentAPIPath(path, spec);
}

function isAllowedV2029Path(path) {
  return isAllowedV2024OwnedPath(path) || isAllowedCurrentAPIPath(path, "V2-029");
}

function isAllowedCurrentAPIPath(path, spec = "V2-050") {
  if (["/health", "/readiness", "/metrics", "/v1/openapi.json"].includes(path)) return true;
  if (isStaticAssetPath(path)) return true;
  if (V2_050_OPERATOR_IMPORT_CONSUMER_SPEC_IDS.has(spec) && V2_050_OPERATOR_IMPORT_ROUTE_PATHS.has(path)) return true;
  if (!isCanonicalVersionedAPIPathTemplate(path)) return false;
  if (path === "/v1/_meta" || path.startsWith("/v1/_meta/")) return true;
  if (
    path.startsWith("/v1/op/") ||
    path.startsWith("/v1/platform/") ||
    path.startsWith("/operator/") ||
    path.includes("{tenant_slug}") ||
    /^\/v1\/webhooks\/\{provider\}\/\{event_family\}/.test(path)
  ) {
    return false;
  }
  if (
    /^\/v1\/admin\/api-versioning\/(?:namespaces|routes|mobile-policies|compatibility)$/.test(path) ||
    /^\/v1\/admin\/api-versioning\/(?:routes|mobile-policies)\/\{[^/{}]+\}$/.test(path) ||
    /^\/v1\/admin\/api-versioning\/routes\/\{[^/{}]+\}\/emergency-sunset$/.test(path) ||
    /^\/v1\/admin\/api-versioning\/eas-rollouts\/\{[^/{}]+\}\/decision$/.test(path) ||
    /^\/v1\/admin\/auth-support-recovery\/\{case_id\}\/risk-unlock$/.test(path)
  ) {
    return true;
  }
  if (/^\/v1\/auth\/step-up\/challenges\/\{challenge_id\}\/verify$/.test(path)) {
    return true;
  }
  if (/^\/v1\/webhooks\/(?:\{provider\}|[a-z][a-z0-9_-]*)\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/.test(path)) {
    return true;
  }
  return [
    /^\/v1\/auth\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/customer\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/operator\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/owner\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/picker\/(?:[^/{}]+|\{[^/{}]+\})(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/,
    /^\/v1\/rider\/(?:[^/{}]+|\{[^/{}]+\})(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/,
    /^\/v1\/admin\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/uploads\/(?:[^/{}]+|\{[^/{}]+\})(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/,
    /^\/v1\/imports\/parse-runs(?:\/\{parse_run_id\}(?:\/rows)?)?$/,
    /^\/v1\/internal\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/,
    /^\/v1\/support\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/,
    /^\/v1\/mobile\/(?:customer|picker|rider)\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
    /^\/v1\/web\/\{surface\}\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))?$/,
  ].some((pattern) => pattern.test(path));
}

function usesCurrentAPIRouteRoots(spec) {
  return CURRENT_API_ROUTE_ROOT_SPEC_IDS.has(spec);
}

function apiRouteRootGateMetadata(spec) {
  if (spec === "V2-029") {
    return { code: "API-LINT-V2-029-ROUTE-ROOT", label: "V2-029" };
  }
  if (usesCurrentAPIRouteRoots(spec)) {
    if (spec === "V2-033") {
      return { code: "API-LINT-V2-033-ROUTE-ROOT", label: "V2-033" };
    }
    return { code: "API-LINT-V2-050-ROUTE-ROOT", label: "V2-050" };
  }
  return { code: "API-LINT-V2-004-ROUTE-ROOT", label: "V2-004" };
}

function isStaticAssetPath(path) {
  return path.startsWith("/assets/") || path.startsWith("/static/") || path === "/favicon.ico";
}

function requestedSpec() {
  const index = process.argv.indexOf("--spec");
  return index >= 0 ? process.argv[index + 1] : "V2-050";
}

export async function apiGateMode(root, spec = requestedSpec()) {
  if (spec !== "V2-050") return "blocking";
  try {
    const evidence = await readJson(join(root, API_CI_PROMOTION_EVIDENCE_PATH));
    return apiPromotionEvidenceComplete(evidence) ? "blocking" : "warning";
  } catch {
    return "warning";
  }
}

function specPromotionArtifact() {
  if (requestedSpec() !== "V2-050") return [];
  return [
    {
      path: API_CI_PROMOTION_EVIDENCE_PATH,
      privacy_classification: "internal_operational",
    },
  ];
}

function apiPromotionEvidenceComplete(evidence) {
  if (evidence?.schema_version !== "api-ci-promotion.v1" || evidence?.spec_id !== "V2-050") return false;
  if (!atLeastDaysBetween(evidence.warning_mode_started_at, evidence.blocking_promoted_at, 7)) return false;
  if (evidence.signoffs?.api_platform_owner?.approved !== true) return false;
  if (evidence.signoffs?.release_owner?.approved !== true) return false;
  if (!atLeastNumber(evidence.zero_blocking_warnings_business_days, 5)) return false;
  if (evidence.generated_client_diff_clean !== true) return false;
  if (evidence.old_client_fixtures_passing !== true) return false;
  if (!lessThanNumber(evidence.non_blocking_flaky_warning_rate, 0.01)) return false;
  return evidence.no_request_or_response_bodies === true;
}

export async function collectV2024CatalogContractChecks(root, openapi) {
  const checks = [];
  const routeFindings = [];
  const idempotencyFindings = [];
  const problemCodeFindings = [];

  const suppliedDocumentIsServiceContract = Object.keys(openapi.paths ?? {})
    .some((path) => path.startsWith("/v1/internal/"));
  const servicePath = join(root, SERVICE_OPENAPI_PATH);
  const contract = suppliedDocumentIsServiceContract
    ? openapi
    : existsSync(servicePath)
      ? await readJson(servicePath)
      : openapi;

  const activeCatalogPaths = Object.keys(contract.paths ?? {}).filter((path) => path.includes("/catalog/"));
  const expectedCatalogPaths = new Set(V2_024_CATALOG_ROUTES.map((route) => route.path));
  for (const path of activeCatalogPaths) {
    if (!expectedCatalogPaths.has(path)) {
      routeFindings.push(`${path} is outside the V2-024 catalog route allowlist`);
    }
  }

  for (const expected of V2_024_CATALOG_ROUTES) {
    const item = contract.paths?.[expected.path];
    const operation = item?.[expected.method];
    if (!operation || typeof operation !== "object") {
      routeFindings.push(`${expected.method.toUpperCase()} ${expected.path} is missing`);
      continue;
    }
    if (operation.operationId !== expected.operationId) {
      routeFindings.push(`${expected.method.toUpperCase()} ${expected.path} operationId must be ${expected.operationId}`);
    }
    if (operation["x-zapna-catalog-guard"] !== expected.guard) {
      routeFindings.push(`${expected.method.toUpperCase()} ${expected.path} must declare catalog guard ${expected.guard}`);
    }
    if ((operation["x-zapna-catalog-emergency-guard"] ?? "") !== (expected.emergencyGuard ?? "")) {
      routeFindings.push(`${expected.method.toUpperCase()} ${expected.path} emergency guard metadata drifted`);
    }

    const idempotencyHeader = operation.parameters?.find((parameter) =>
      parameter?.in === "header" && String(parameter?.name).toLowerCase() === "idempotency-key",
    );
    if (expected.idempotencyScope === "") {
      if (operation["x-zapna-idempotency-scope"] !== "" || idempotencyHeader?.required === true) {
        idempotencyFindings.push(`${expected.method.toUpperCase()} ${expected.path} must not require Idempotency-Key`);
      }
    } else if (operation["x-zapna-idempotency-scope"] !== expected.idempotencyScope || idempotencyHeader?.required !== true) {
      idempotencyFindings.push(`${expected.method.toUpperCase()} ${expected.path} must require Idempotency-Key with scope ${expected.idempotencyScope}`);
    }
  }

  const routeErrorCodes = new Set();
  for (const route of V2_024_CATALOG_ROUTES) {
    const operation = contract.paths?.[route.path]?.[route.method];
    for (const code of operation?.["x-zapna-error-codes"] ?? []) {
      routeErrorCodes.add(code);
    }
  }
  const problemEnum = new Set(contract.components?.schemas?.ProblemEnvelope?.properties?.code?.enum ?? []);
  for (const code of V2_024_CATALOG_PROBLEM_CODES) {
    if (!problemEnum.has(code)) problemCodeFindings.push(`${code} is missing from ProblemEnvelope.code`);
    if (!routeErrorCodes.has(code)) problemCodeFindings.push(`${code} is not declared by a V2-024 catalog operation`);
  }

  const paiseAndQuantityFindings = collectV2024PaiseAndQuantityFindings(contract);
  const generatedClient = await readTextIfExists(root, GENERATED_PATH);
  const generatedClientFindings = V2_024_CATALOG_ROUTES
    .filter((route) => operationIsStorefrontReachable(route.path, contract.paths?.[route.path]?.[route.method]))
    .filter((route) => !generatedClient.includes(`\"${route.path}\"`) || !generatedClient.includes(route.operationId))
    .map((route) => `${route.operationId} is missing from ${GENERATED_PATH}`);

  checks.push(check(routeFindings.length === 0, "API-LINT-V2-024-ROUTES", "V2-024 exposes only the six approved catalog routes with guard metadata.", `Fix V2-024 catalog route contract drift: ${routeFindings.join("; ")}.`, [OPENAPI_PATH]));
  checks.at(-1).findings = routeFindings;
  checks.push(check(problemCodeFindings.length === 0, "API-LINT-V2-024-PROBLEM-CODES", "V2-024 stable catalog problem codes are present in route and shared schemas.", `Fix V2-024 catalog problem-code drift: ${problemCodeFindings.join("; ")}.`, [OPENAPI_PATH]));
  checks.at(-1).findings = problemCodeFindings;
  checks.push(check(idempotencyFindings.length === 0, "API-LINT-V2-024-IDEMPOTENCY", "V2-024 mutating routes require idempotency and catalog reads do not.", `Fix V2-024 idempotency contract drift: ${idempotencyFindings.join("; ")}.`, [OPENAPI_PATH]));
  checks.at(-1).findings = idempotencyFindings;
  checks.push(check(paiseAndQuantityFindings.length === 0, "API-LINT-V2-024-PAISE-QUANTITY", "V2-024 catalog schemas and examples use integer paise and fixed-scale quantities.", `Fix V2-024 paise or quantity contract drift: ${paiseAndQuantityFindings.join("; ")}.`, [OPENAPI_PATH]));
  checks.at(-1).findings = paiseAndQuantityFindings;
  checks.push(check(generatedClientFindings.length === 0, "API-LINT-V2-024-GENERATED-CLIENT", "V2-024 catalog operations are present in the generated TypeScript client.", `Regenerate the V2-050 client for V2-024 operations: ${generatedClientFindings.join("; ")}.`, [GENERATED_PATH]));
  checks.at(-1).findings = generatedClientFindings;
  return checks;
}

export async function collectV2024CatalogGuardChecks(root) {
  const guardPath = "services/core/internal/catalog/guards.go";
  const guardText = await readTextIfExists(root, guardPath);
  const exactGuardNames = [...guardText.matchAll(/\"(catalog\.[a-z0-9_.]+)\"/g)].map((match) => match[1]);
  const guardSet = new Set(exactGuardNames);
  const missingGuards = V2_024_CATALOG_GUARDS.filter((guard) => !guardSet.has(guard));
  const extraGuards = [...guardSet].filter((guard) => !V2_024_CATALOG_GUARDS.includes(guard));
  const defaultsOff = /func\s+DefaultCatalogGuardSnapshot\s*\(\s*\)\s*CatalogGuardSnapshot\s*\{\s*return\s+CatalogGuardSnapshot\s*\{\s*\}\s*\}/s.test(guardText);
  const sourceFiles = await collectV2024ProductionCatalogFiles(root);
  const sourceTexts = await Promise.all(sourceFiles.map(async (path) => ({ path, text: await readTextIfExists(root, path) })));
  const legacyReferences = sourceTexts.flatMap(({ path, text }) => V2_024_LEGACY_GUARD_REFERENCES
    .filter((reference) => text.includes(reference))
    .map((reference) => `${path}: ${reference}`));
  const forbiddenScopeReferences = sourceTexts.flatMap(({ path, text }) => {
    const matches = V2_024_FORBIDDEN_SCOPE_PATTERNS
      .map((pattern) => text.match(pattern)?.[0])
      .filter(Boolean);
    return matches.map((match) => `${path}: ${match}`);
  });

  const checks = [
    check(missingGuards.length === 0 && extraGuards.length === 0 && defaultsOff, "API-LINT-V2-024-GUARD-REGISTRY", "V2-024 uses exactly five default-off catalog guards.", `V2-024 guard registry drifted: missing ${missingGuards.join(", ") || "none"}; extra ${extraGuards.join(", ") || "none"}; defaults_off=${defaultsOff}.`, [guardPath]),
    check(legacyReferences.length === 0, "API-LINT-V2-024-LEGACY-GUARD-REFERENCE", "V2-024 has no legacy global-catalog guard references.", `Remove legacy catalog guard references: ${legacyReferences.join("; ")}.`, sourceFiles),
    check(forbiddenScopeReferences.length === 0, "API-LINT-V2-024-FORBIDDEN-SCOPE", "V2-024 production catalog sources contain no V2-048 or forbidden Phase 1 dependency.", `Remove V2-048 or forbidden Phase 1 dependency references: ${forbiddenScopeReferences.join("; ")}.`, sourceFiles),
  ];
  checks[0].findings = [...missingGuards.map((guard) => `missing ${guard}`), ...extraGuards.map((guard) => `extra ${guard}`), ...(defaultsOff ? [] : ["default catalog guards are not all off"])];
  checks[1].findings = legacyReferences;
  checks[2].findings = forbiddenScopeReferences;
  return checks;
}

function collectV2024PaiseAndQuantityFindings(openapi) {
  const findings = [];
  const schemas = Object.entries(openapi.components?.schemas ?? {}).filter(([name]) => name.startsWith("Catalog"));
  for (const [schemaName, schema] of schemas) {
    collectV2024SchemaFieldFindings(schema, `components.schemas.${schemaName}`, findings);
  }
  for (const route of V2_024_CATALOG_ROUTES) {
    const operation = openapi.paths?.[route.path]?.[route.method];
    collectV2024ExampleFieldFindings(operation, `${route.method.toUpperCase()} ${route.path}`, findings);
  }
  return findings;
}

function collectV2024SchemaFieldFindings(value, location, findings) {
  if (!value || typeof value !== "object") return;
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectV2024SchemaFieldFindings(item, `${location}[${index}]`, findings));
    return;
  }
  for (const [key, child] of Object.entries(value.properties ?? {})) {
    const childLocation = `${location}.properties.${key}`;
    if (key.endsWith("_paise") && (!schemaAllowsType(child, "integer") || schemaAllowsType(child, "number"))) {
      findings.push(`${childLocation} must be integer paise`);
    }
    if ((key === "quantity_available" || key === "requested_quantity") && (!schemaAllowsType(child, "string") || schemaAllowsType(child, "number") || child.pattern !== V2_024_FIXED_SCALE_QUANTITY_PATTERN)) {
      findings.push(`${childLocation} must be fixed-scale quantity string`);
    }
    collectV2024SchemaFieldFindings(child, childLocation, findings);
  }
  for (const [key, child] of Object.entries(value)) {
    if (key !== "properties") collectV2024SchemaFieldFindings(child, `${location}.${key}`, findings);
  }
}

function schemaAllowsType(schema, type) {
  const types = Array.isArray(schema?.type) ? schema.type : [schema?.type];
  return types.includes(type);
}

function collectV2024ExampleFieldFindings(value, location, findings, fieldName = "") {
  if (value === null || value === undefined) return;
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectV2024ExampleFieldFindings(item, `${location}[${index}]`, findings, fieldName));
    return;
  }
  if (typeof value !== "object") {
    if (fieldName.endsWith("_paise") && (!Number.isInteger(value) || value < 0)) findings.push(`${location} must use non-negative integer paise example`);
    if ((fieldName === "quantity_available" || fieldName === "requested_quantity") && (typeof value !== "string" || !new RegExp(V2_024_FIXED_SCALE_QUANTITY_PATTERN).test(value))) findings.push(`${location} must use fixed-scale quantity example`);
    return;
  }
  for (const [key, child] of Object.entries(value)) {
    if (key === "example" || key === "examples" || key === "x-zapna-example") {
      collectV2024ExampleFieldFindings(child, `${location}.${key}`, findings, fieldName);
    } else if (key.endsWith("_paise") || key === "quantity_available" || key === "requested_quantity") {
      collectV2024ExampleFieldFindings(child, `${location}.${key}`, findings, key);
    } else {
      collectV2024ExampleFieldFindings(child, `${location}.${key}`, findings, fieldName);
    }
  }
}

async function collectV2024ProductionCatalogFiles(root) {
  const sourceRoots = [
    "services/core/internal/catalog",
    "services/core/internal/api",
    "services/core/internal/httpserver",
    "services/core/cmd/core",
  ];
  const files = (await Promise.all(sourceRoots.map((sourceRoot) =>
    collectV2026SourceFiles(join(root, sourceRoot), root)))).flat();
  return [...new Set([
    ...files.filter((path) => path.endsWith(".go") && !path.endsWith("_test.go")),
    "services/core/internal/api/openapi.go",
    "services/core/internal/api/route_record.go",
    OPENAPI_PATH,
    LEGACY_OPENAPI_ALIAS_PATH,
    GENERATED_PATH,
    MANIFEST_PATH,
  ])].sort();
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch {
    return "";
  }
}

export async function collectV2033ImportParserContractChecks(root, storefront) {
  const servicePath = join(root, SERVICE_OPENAPI_PATH);
  const service = await fileExists(servicePath) ? await readJson(servicePath) : storefront;
  const findings = [];
  const serviceOperations = collectOperationDetails(service)
    .filter((operation) => operation.path.includes("/imports/parse-runs"));
  const storefrontOperations = collectOperationDetails(storefront)
    .filter((operation) => operation.path.includes("/imports/parse-runs"));

  if (serviceOperations.length !== V2_033_IMPORT_PARSER_ROUTES.length) {
    findings.push({ location: SERVICE_OPENAPI_PATH, message: `expected exactly five V2-033 service routes, found ${serviceOperations.length}` });
  }
  if (storefrontOperations.length !== 3 || storefrontOperations.some((operation) => operation.internal || operation.path.startsWith("/v1/internal/"))) {
    findings.push({ location: OPENAPI_PATH, message: "the storefront contract must expose exactly the three public V2-033 routes" });
  }

  for (const expected of V2_033_IMPORT_PARSER_ROUTES) {
    const operation = service.paths?.[expected.path]?.[expected.method];
    if (!operation) {
      findings.push({ location: `${expected.method.toUpperCase()} ${expected.path}`, message: "missing V2-033 route" });
      continue;
    }
    for (const [extension, value] of [
      ["operationId", expected.operationId],
      ["x-zapna-capability", expected.capability],
      ["x-zapna-auth-class", expected.authClass],
      ["x-zapna-tenant-source", expected.tenantSource],
      ["x-zapna-object-auth", expected.objectAuth],
      ["x-zapna-audit-event", expected.auditEvent],
      ["x-zapna-internal", expected.internal],
    ]) {
      if (operation[extension] !== value) {
        findings.push({ location: `${expected.method.toUpperCase()} ${expected.path}`, message: `${extension} must equal ${JSON.stringify(value)}` });
      }
    }
    if (!JSON.stringify(operation.responses).includes(expected.responseSchema)) {
      findings.push({ location: `${expected.method.toUpperCase()} ${expected.path}`, message: `success response must use ${expected.responseSchema}` });
    }
    if (expected.internal) {
      if (!operationHasRequiredHeader(operation, service, "X-Internal-API-Version") || operation["x-zapna-hidden"] !== true) {
        findings.push({ location: `${expected.method.toUpperCase()} ${expected.path}`, message: "internal parser routes must be hidden and require X-Internal-API-Version" });
      }
    }
    const scopeHeaders = expected.internal
      ? ["X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"]
      : ["X-Zapna-Store-ID", "X-Zapna-Outlet-ID"];
    for (const header of scopeHeaders) {
      if (!operationHasRequiredHeader(operation, service, header)) {
        findings.push({ location: `${expected.method.toUpperCase()} ${expected.path}`, message: `missing required ${header}` });
      }
    }
  }

  const create = service.paths?.["/v1/imports/parse-runs"]?.post;
  if (create) {
    const missingProblems = V2_033_IMPORT_PARSER_PROBLEM_CODES.filter((code) => !create["x-zapna-error-codes"]?.includes(code));
    if (missingProblems.length > 0) {
      findings.push({ location: "POST /v1/imports/parse-runs", message: `missing stable problem codes: ${missingProblems.join(", ")}` });
    }
    if (!hasRequiredIdempotencyKeyParameter(create, service) || create["x-zapna-idempotency-scope"] !== "import_parser.parse_run.create") {
      findings.push({ location: "POST /v1/imports/parse-runs", message: "create must require Idempotency-Key and the stable parse-run scope" });
    }
    if (!JSON.stringify(create.requestBody).includes("CreateImportParseRunRequest")) {
      findings.push({ location: "POST /v1/imports/parse-runs", message: "create request must use CreateImportParseRunRequest" });
    }
    const successStatuses = Object.keys(create.responses ?? {}).filter((status) => /^2\d\d$/.test(status));
    if (JSON.stringify(successStatuses) !== JSON.stringify(["201"])) {
      findings.push({ location: "POST /v1/imports/parse-runs", message: "create success response must be exactly 201 Created" });
    }
  }

  const rows = service.paths?.["/v1/imports/parse-runs/{parse_run_id}/rows"]?.get;
  if (rows && !isValidPaginationMetadata(rows["x-zapna-pagination"])) {
    findings.push({ location: "GET /v1/imports/parse-runs/{parse_run_id}/rows", message: "rows must publish valid cursor pagination metadata" });
  }
  if (rows) {
    const cursorFields = rows["x-zapna-pagination"]?.cursor_fields ??
      rows["x-zapna-pagination"]?.cursorFields ??
      rows["x-zapna-pagination"]?.CursorFields;
    if (JSON.stringify(cursorFields) !== JSON.stringify(["source_sheet_name", "source_row_number", "staged_row_id"])) {
      findings.push({ location: "GET /v1/imports/parse-runs/{parse_run_id}/rows", message: "rows cursor fields must preserve deterministic source order" });
    }
  }

  const parserContract = JSON.stringify(
    Object.fromEntries(V2_033_IMPORT_PARSER_ROUTES.map(({ path }) => [path, service.paths?.[path]])),
  ).toLowerCase();
  for (const forbidden of ["object_key", "signed_url", "filename", "provider_payload", "prompt"]) {
    if (parserContract.includes(forbidden)) {
      findings.push({ location: SERVICE_OPENAPI_PATH, message: `V2-033 parser contract exposes forbidden field ${forbidden}` });
    }
  }

  collectV2033ScalarAndEnumFindings(service, storefront, findings);
  collectV2033ExampleConstraintFindings(service, findings);

  if (await fileExists(join(root, GENERATED_PATH))) {
    const client = await readFile(join(root, GENERATED_PATH), "utf8");
    for (const expected of V2_033_IMPORT_PARSER_ROUTES) {
      const present = client.includes(expected.operationId);
      if ((!expected.internal && !present) || (expected.internal && present)) {
        findings.push({
          location: GENERATED_PATH,
          message: expected.internal
            ? `generated storefront client must exclude ${expected.operationId}`
            : `generated storefront client must include ${expected.operationId}`,
        });
      }
    }
    const importKindUnion = /^[ \t]*import_kind: "stock_sheet" \| "fresh_produce_sheet";\r?$/gm;
    for (const schemaName of V2_033_STOREFRONT_IMPORT_KIND_SCHEMAS) {
      const block = generatedSchemaBlock(client, schemaName);
      if ((block.match(importKindUnion) ?? []).length !== 1) {
        findings.push({
          location: `${GENERATED_PATH}:${schemaName}`,
          message: "generated storefront client must publish the exact closed response import_kind union",
        });
      }
    }
    if (/CreateImportParseRunRequest: \{[^}]*import_kind:/s.test(client)) {
      findings.push({
        location: GENERATED_PATH,
        message: "generated create request must not accept import_kind authority",
      });
    }
  }

  return [{
    code: "API-LINT-V2-033-IMPORT-PARSER-CONTRACT",
    status: findings.length === 0 ? "pass" : "fail",
    message: findings.length === 0
      ? "V2-033 publishes exactly three public and two internal parser/staging routes with stable metadata."
      : `V2-033 parser/staging contract violations: ${findings.map((finding) => `${finding.location}: ${finding.message}`).join("; ")}`,
    owner: "Backend",
    action: findings.length === 0 ? "No action required." : "Restore the bounded V2-033 route, metadata, schema, and generated-client contract.",
    paths: [OPENAPI_PATH, SERVICE_OPENAPI_PATH, GENERATED_PATH],
    findings,
  }];
}

function collectV2033ScalarAndEnumFindings(service, storefront, findings) {
  for (const [schemaName, field] of [
    ["CreateImportParseRunRequest", "upload_id"],
    ["CreateImportParseRunRequest", "store_id"],
    ["CreateImportParseRunRequest", "outlet_id"],
    ["ImportParseRunCreated", "parse_run_id"],
    ["ImportParseRunCreated", "upload_id"],
    ["ImportParseRunSummary", "parse_run_id"],
    ["ImportParseRunSummary", "upload_id"],
    ["ImportParseRunRow", "staged_row_id"],
    ["ImportParseRunSample", "parse_run_id"],
    ["ImportParseRunSampleRow", "staged_row_ref"],
    ["ImportParseRunHandoff", "parse_run_id"],
    ["ImportParseRunHandoffRow", "staged_row_ref"],
  ]) {
    const schema = v2033SchemaProperty(service, schemaName, field);
    if (!schema || (schema.format !== "uuid" && schema.pattern !== V2_033_UUID_PATTERN)) {
      findings.push({ location: `${schemaName}.${field}`, message: "must publish a canonical UUID constraint" });
    }
  }

  for (const [schemaName, field] of [
    ["ImportParseRunSummary", "upload_sha256"],
    ["ImportParseRunRow", "row_hash"],
    ["ImportParseRunSafeValue", "removed_hash"],
    ["ImportParseRunSample", "upload_sha256"],
    ["ImportParseRunSample", "sample_hash"],
    ["ImportParseRunSample", "input_snapshot_hash"],
    ["ImportParseRunSampleRow", "row_hash"],
    ["ImportParseRunHandoff", "upload_sha256"],
    ["ImportParseRunHandoff", "handoff_hash"],
    ["ImportParseRunHandoffRow", "row_hash"],
  ]) {
    const schema = v2033SchemaProperty(service, schemaName, field);
    if (schema?.pattern !== V2_033_DIGEST_PATTERN || schema.minLength !== 71 || schema.maxLength !== 71) {
      findings.push({ location: `${schemaName}.${field}`, message: "must publish the bounded sha256 digest constraint" });
    }
  }

  for (const [schemaName, field, values] of [
    ["ImportParseRunCreated", "state", V2_033_RUN_STATES],
    ["ImportParseRunSummary", "state", V2_033_RUN_STATES],
    ["ImportParseRunCreated", "source_format", V2_033_SOURCE_FORMATS],
    ["ImportParseRunSummary", "source_format", V2_033_SOURCE_FORMATS],
    ["ImportParseRunSample", "source_format", V2_033_SOURCE_FORMATS],
    ["ImportParseRunHandoff", "source_format", V2_033_SOURCE_FORMATS],
    ["ImportParseRunRow", "row_state", V2_033_ROW_STATES],
    ["ImportParseRunHandoffRow", "row_state", V2_033_ROW_STATES],
  ]) {
    const schema = v2033SchemaProperty(service, schemaName, field);
    if (!sameStrings(schema?.enum, values) || schema?.["x-zapna-enum-mode"] !== "closed") {
      findings.push({ location: `${schemaName}.${field}`, message: `enum must equal ${values.join(" | ")}` });
    }
  }

  for (const [surface, document, allowedSchemas] of [
    ["service", service, V2_033_SERVICE_IMPORT_KIND_SCHEMAS],
    ["storefront", storefront, V2_033_STOREFRONT_IMPORT_KIND_SCHEMAS],
  ]) {
    for (const schemaName of allowedSchemas) {
      const schema = resolveV2033Schema(document.components?.schemas?.[schemaName], document);
      const property = v2033SchemaProperty(document, schemaName, "import_kind");
      if (!schema?.required?.includes("import_kind") ||
          property?.type !== "string" ||
          JSON.stringify(property?.enum) !== JSON.stringify(V2_033_IMPORT_KINDS) ||
          property?.["x-zapna-enum-mode"] !== "closed") {
        findings.push({
          location: `${surface}.${schemaName}.import_kind`,
          message: `must be required and equal the exact closed enum ${V2_033_IMPORT_KINDS.join(" | ")}`,
        });
      }
    }
    let parserClosure;
    try {
      parserClosure = projectV2033RequiredResponseOpenAPI(document, surface);
    } catch (error) {
      findings.push({
        location: `${surface} V2-033 operation reference closure`,
        message: `cannot validate import_kind placement: ${error instanceof Error ? error.message : String(error)}`,
      });
    }
    for (const [schemaName, schema] of Object.entries(parserClosure?.components?.schemas ?? {})) {
      if (!allowedSchemas.includes(schemaName) &&
          resolveV2033Schema(schema, parserClosure)?.properties?.import_kind) {
        findings.push({
          location: `${surface}.${schemaName}.import_kind`,
          message: "import_kind is response lineage only and must not appear on requests, rows, cursors, jobs, or other schemas",
        });
      }
    }
    for (const operation of collectOperationDetails(document)
      .filter((item) => item.path.includes("/imports/parse-runs"))) {
      const parameters = [
        ...canonicalizeParameters(document.paths?.[operation.path]?.parameters, document),
        ...canonicalizeParameters(document.paths?.[operation.path]?.[operation.method]?.parameters, document),
      ];
      if (parameters.some((parameter) => parameter.name === "import_kind")) {
        findings.push({
          location: `${surface}.${operation.method.toUpperCase()} ${operation.path}`,
          message: "import_kind must not be a path, query, header, or cursor parameter",
        });
      }
    }
  }
}

function collectV2033ExampleConstraintFindings(service, findings) {
  for (const expected of V2_033_IMPORT_PARSER_ROUTES) {
    const operation = service.paths?.[expected.path]?.[expected.method];
    if (!operation) continue;
    const routeLocation = `${expected.method.toUpperCase()} ${expected.path}`;
    const responseDataSchema = v2033SuccessResponseDataSchema(operation, service);
    if (!responseDataSchema) {
      findings.push({
        location: routeLocation,
        message: "success response must resolve an envelope with required data schema",
      });
    }
    const bodies = [{
      example: operation["x-zapna-example"],
      schema: responseDataSchema,
      location: `${routeLocation} x-zapna-example`,
    }];
    for (const [mediaType, media] of Object.entries(operation.requestBody?.content ?? {})) {
      for (const example of mediaExampleValues(media)) {
        bodies.push({ example, schema: media.schema, location: `${expected.method.toUpperCase()} ${expected.path} request ${mediaType}` });
      }
    }
    for (const [status, response] of Object.entries(operation.responses ?? {})) {
      if (!/^2\d\d$/.test(status)) continue;
      for (const [mediaType, media] of Object.entries(response?.content ?? {})) {
        for (const example of mediaExampleValues(media)) {
          bodies.push({ example, schema: media.schema, location: `${expected.method.toUpperCase()} ${expected.path} response ${status} ${mediaType}` });
        }
      }
    }
    for (const body of bodies) {
      visitV2033Example(body.example, body.schema, service, body.location, findings);
    }
  }
}

function visitV2033Example(value, rawSchema, openapi, location, findings) {
  const schema = resolveV2033Schema(rawSchema, openapi);
  if (!schema) return;
  if (typeof value === "string") {
    if (Array.isArray(schema.enum) && !schema.enum.includes(value)) {
      findings.push({ location, message: `example ${JSON.stringify(value)} is outside the closed enum` });
    }
    if (schema.format === "uuid" && !new RegExp(V2_033_UUID_PATTERN).test(value)) {
      findings.push({ location, message: `example ${JSON.stringify(value)} is not a canonical UUID` });
    }
    if (schema.pattern && !new RegExp(schema.pattern).test(value)) {
      findings.push({ location, message: `example ${JSON.stringify(value)} does not match its schema pattern` });
    }
    if (typeof schema.minLength === "number" && value.length < schema.minLength ||
        typeof schema.maxLength === "number" && value.length > schema.maxLength) {
      findings.push({ location, message: `example ${JSON.stringify(value)} violates its length bounds` });
    }
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => visitV2033Example(item, schema.items, openapi, `${location}[${index}]`, findings));
    return;
  }
  if (!value || typeof value !== "object") return;
  for (const field of schema.required ?? []) {
    if (!Object.hasOwn(value, field)) {
      findings.push({ location, message: `example is missing required field ${field}` });
    }
  }
  for (const [field, child] of Object.entries(value)) {
    if (schema.properties?.[field]) {
      visitV2033Example(child, schema.properties[field], openapi, `${location}.${field}`, findings);
    }
  }
}

function v2033SuccessResponseDataSchema(operation, openapi) {
  const envelope = resolveV2033Schema(firstSuccessJSONSchema(operation.responses), openapi);
  if (!envelope || !envelope.required?.includes("data")) return undefined;
  return resolveV2033Schema(envelope.properties?.data, openapi);
}

function v2033SchemaProperty(openapi, schemaName, field) {
  const schema = resolveV2033Schema(openapi.components?.schemas?.[schemaName], openapi);
  return resolveV2033Schema(schema?.properties?.[field], openapi);
}

function resolveV2033Schema(schema, openapi) {
  const seen = new Set();
  while (schema?.$ref && !seen.has(schema.$ref)) {
    seen.add(schema.$ref);
    schema = openapi.components?.schemas?.[schema.$ref.split("/").at(-1)];
  }
  return schema;
}

function sameStrings(actual, expected) {
  return Array.isArray(actual) &&
    actual.length === expected.length &&
    expected.every((value) => actual.includes(value));
}

function generatedSchemaBlock(client, schemaName) {
  const marker = new RegExp(`^([ \\t]*)${escapeRegExp(schemaName)}:\\s*\\{`, "m").exec(client);
  if (!marker) return "";
  const body = client.slice(marker.index + marker[0].length);
  const closing = new RegExp(`^${escapeRegExp(marker[1])}};\\s*$`, "m").exec(body);
  return closing ? body.slice(0, closing.index) : body;
}

export async function collectV2029UploadContractChecks(root, storefront) {
  const requiredArtifacts = [SERVICE_OPENAPI_PATH, SERVICE_COMPAT_BASELINE_PATH, GENERATED_PATH, MANIFEST_PATH, LEGACY_OPENAPI_ALIAS_PATH, OPENAPI_PATH]
    .filter((path) => !existsSync(join(root, path)));
  if (requiredArtifacts.length > 0) {
    return [check(
      false,
      "API-LINT-V2-029-ARTIFACTS",
      "V2-029 service and storefront artifacts are present.",
      `Generate the V2-029 contract artifacts before final contract validation: ${requiredArtifacts.join(", ")}.`,
      requiredArtifacts,
    )];
  }
  const service = await readJson(join(root, SERVICE_OPENAPI_PATH));
  const generatedClient = await readFile(join(root, GENERATED_PATH), "utf8");
  const manifest = await readJson(join(root, MANIFEST_PATH));
  const coreAlias = await readFile(join(root, LEGACY_OPENAPI_ALIAS_PATH), "utf8");
  const storefrontText = await readFile(join(root, OPENAPI_PATH), "utf8");
  const releasedInternalRouteMigration = await readFile(join(root, V2_029_RELEASED_INTERNAL_ROUTE_MIGRATION_PATH));
  const releasedInternalRouteMigrationHash = createHash("sha256").update(releasedInternalRouteMigration).digest("hex");
  const migrationEntries = (await readdir(join(root, "services/core/migrations"), { withFileTypes: true }))
    .filter((entry) => entry.isFile() && /_v2_029_(?:public|internal|fresh_produce)_route_registry\.sql$/i.test(entry.name));
  const migrationSQL = (await Promise.all(migrationEntries.map((entry) =>
    readFile(join(root, "services/core/migrations", entry.name), "utf8")))).join("\n");
  const routeFindings = [];

  const expectedByKey = new Map(V2_029_ALL_UPLOAD_OPERATIONS.map((route) => [`${route.method} ${route.path}`, route]));
  const productExpectedKeys = new Set(V2_029_UPLOAD_OPERATIONS.map((route) => `${route.method} ${route.path}`));
  const privateExpectedKeys = new Set(V2_029_PRIVATE_VARIANT_ORIGIN_OPERATIONS.map((route) => `${route.method} ${route.path}`));
  const actual = [];
  for (const [path, item] of Object.entries(service.paths ?? {})) {
    if (!path.startsWith("/v1/uploads") && !path.startsWith("/v1/internal/uploads")) continue;
    for (const [method, operation] of Object.entries(item ?? {})) {
      if (isHTTPMethod(method)) actual.push({ path, method: method.toLowerCase(), operation });
    }
  }
  const actualKeys = actual.map(({ path, method }) => `${method} ${path}`);
  const actualProductCount = actualKeys.filter((key) => productExpectedKeys.has(key)).length;
  const actualPrivateCount = actualKeys.filter((key) => privateExpectedKeys.has(key)).length;
  if (actualProductCount !== V2_029_UPLOAD_OPERATIONS.length) {
    routeFindings.push(`full service exposes ${actualProductCount} public/internal V2-029 product operations, want ${V2_029_UPLOAD_OPERATIONS.length}`);
  }
  if (actualPrivateCount !== V2_029_PRIVATE_VARIANT_ORIGIN_OPERATIONS.length) {
    routeFindings.push(`full service exposes ${actualPrivateCount} private variant-origin operations, want ${V2_029_PRIVATE_VARIANT_ORIGIN_OPERATIONS.length}`);
  }
  if (actual.length !== V2_029_ALL_UPLOAD_OPERATIONS.length) {
    routeFindings.push(`full service exposes ${actual.length} total upload operations, want ${V2_029_ALL_UPLOAD_OPERATIONS.length}`);
  }
  for (const { path, method, operation } of actual) {
    const expected = expectedByKey.get(`${method} ${path}`);
    if (!expected) {
      routeFindings.push(`unexpected upload operation ${method.toUpperCase()} ${path}`);
      continue;
    }
    for (const [field, actualValue] of [
      ["operationId", operation.operationId],
      ["capability", operation["x-zapna-capability"]],
      ["authClass", operation["x-zapna-auth-class"]],
      ["internal", operation["x-zapna-internal"]],
      ["hidden", operation["x-zapna-hidden"]],
      ["idempotency", operation["x-zapna-idempotency-scope"] ?? ""],
    ]) {
      if (actualValue !== expected[field]) routeFindings.push(`${method.toUpperCase()} ${path} ${field}=${actualValue}, want ${expected[field]}`);
    }
    if (expected.idempotency !== "") {
      if (!hasRequiredIdempotencyKeyParameter(operation, service)) routeFindings.push(`${method.toUpperCase()} ${path} must require Idempotency-Key`);
      if (operation["x-zapna-idempotency-strategy"] !== expected.idempotencyStrategy) {
        routeFindings.push(`${method.toUpperCase()} ${path} idempotency strategy must be ${expected.idempotencyStrategy}`);
      }
    } else if ((operation["x-zapna-idempotency-strategy"] ?? "") !== expected.idempotencyStrategy) {
      routeFindings.push(`${method.toUpperCase()} ${path} must not declare an idempotency strategy`);
    }
    if ((operation["x-zapna-upload-guard"] ?? "") !== (expected.uploadGuard ?? "")) {
      routeFindings.push(`${method.toUpperCase()} ${path} upload guard must be ${expected.uploadGuard ?? "empty"}`);
    }
    if (expected.requestSchema) {
      const requestSchemaRef = operation.requestBody?.content?.["application/json"]?.schema?.$ref;
      if (requestSchemaRef !== `#/components/schemas/${expected.requestSchema}`) {
        routeFindings.push(`${method.toUpperCase()} ${path} request schema=${requestSchemaRef}, want ${expected.requestSchema}`);
      }
    }
    if (expected.responseSchema) {
      const responseSchemaRef = operation.responses?.["201"]?.content?.["application/json"]?.schema?.$ref;
      if (responseSchemaRef !== `#/components/schemas/${expected.responseSchema}`) {
        routeFindings.push(`${method.toUpperCase()} ${path} 201 schema=${responseSchemaRef}, want ${expected.responseSchema}`);
      }
    }
    if (expected.internal && !operationHasRequiredHeader(operation, service, "X-Internal-API-Version")) {
      routeFindings.push(`${method.toUpperCase()} ${path} must require X-Internal-API-Version`);
    }
  }

  const storefrontUploadOperations = collectOperationDetails(storefront)
    .filter((operation) => operation.path.startsWith("/v1/uploads") || operation.path.startsWith("/v1/internal/uploads"));
  const publicExpected = V2_029_UPLOAD_OPERATIONS.filter((route) => !route.internal);
  if (storefrontUploadOperations.length !== publicExpected.length ||
    publicExpected.some((route) => !storefrontUploadOperations.some((operation) => operation.key === `${route.method} ${route.path}`))) {
    routeFindings.push("storefront snapshot must expose exactly the six public upload operations");
  }
  if (collectVisibilityFindings(service).length > 0) routeFindings.push(...collectVisibilityFindings(service));
  if (collectVisibilityFindings(storefront).length > 0) routeFindings.push(...collectVisibilityFindings(storefront));
  if (Object.entries(storefront.paths ?? {}).some(([path, item]) =>
    Object.entries(item ?? {}).some(([method, operation]) => isHTTPMethod(method) && !operationIsStorefrontReachable(path, operation)))) {
    routeFindings.push("storefront snapshot retains a hidden, internal, or non-client operation");
  }

  const supportHeaderFindings = [];
  for (const route of V2_029_ALL_UPLOAD_OPERATIONS) {
    const operation = service.paths?.[route.path]?.[route.method];
    const supportParameters = (operation?.parameters ?? [])
      .map((parameter) => resolveParameterRef(parameter, service))
      .filter((parameter) => /support.*case|case.*id/i.test(String(parameter?.name ?? "")));
    if (route.operationId === "getUploadMetadata") {
      if (supportParameters.length !== 1) {
        supportHeaderFindings.push(`${route.operationId} must expose exactly one support-case parameter`);
      } else {
        const parameter = supportParameters[0];
        if (parameter.name !== "X-Zapna-Support-Case-ID" || parameter.in !== "header" || parameter.required === true ||
          parameter.schema?.type !== "string" || parameter.schema?.format !== "uuid") {
          supportHeaderFindings.push(`${route.operationId} support-case parameter must be the optional canonical UUID header`);
        }
      }
    } else if (supportParameters.length > 0) {
      supportHeaderFindings.push(`${route.operationId} exposes a support-case parameter outside metadata read`);
    }
    const bodyOrResponseSupportFields = [
      ...collectNamedContractFields(operationContractAnnotations(operation), service, /support.*case|case.*id/i, `${route.operationId}.annotations`),
      ...collectNamedContractFields(operation?.requestBody, service, /support.*case|case.*id/i, `${route.operationId}.request`),
      ...collectNamedContractFields(operation?.responses, service, /support.*case|case.*id/i, `${route.operationId}.responses`),
    ];
    if (bodyOrResponseSupportFields.length > 0) {
      supportHeaderFindings.push(...bodyOrResponseSupportFields.map((finding) => `${route.operationId} exposes support-case material at ${finding}`));
    }
  }
  const metadataOperation = service.paths?.["/v1/uploads/{upload_id}"]?.get;
  if (metadataOperation?.["x-zapna-object-auth"] !== "tenant_upload_scope_or_exact_support_case") {
    supportHeaderFindings.push("metadata route lost exact support-case object authorization");
  }
  if (service.paths?.["/v1/uploads/{upload_id}/cancel"]?.post?.["x-zapna-object-auth"] !== "upload_owner_uploader_pending") {
    supportHeaderFindings.push("cancel route lost Owner/uploader pending-object authorization");
  }
  const supportBindForbidden = /v2_029_upload_support_case_bind|upload-access-provision|bindUploadSupportCase/i;
  if (supportBindForbidden.test(JSON.stringify(service.paths ?? {})) || supportBindForbidden.test(generatedClient)) {
    supportHeaderFindings.push("support bind leaked into HTTP or generated-client operations");
  }

  const problemFindings = [];
  const contracts = service["x-zapna-problem-contracts"] ?? {};
  for (const [code, expected] of V2_029_UPLOAD_PROBLEM_CONTRACTS) {
    const actualContract = contracts[code];
    if (actualContract?.status !== expected.status || actualContract?.retryable !== expected.retryable) {
      problemFindings.push(`${code}=${JSON.stringify(actualContract)}, want ${JSON.stringify(expected)}`);
    }
  }
  const publishedUploadCodes = Object.keys(contracts).filter((code) => code.startsWith("upload."));
  if (publishedUploadCodes.length !== V2_029_UPLOAD_PROBLEM_CONTRACTS.size) {
    problemFindings.push(`published ${publishedUploadCodes.length} upload problem contracts, want ${V2_029_UPLOAD_PROBLEM_CONTRACTS.size}`);
  }
  for (const route of V2_029_ALL_UPLOAD_OPERATIONS) {
    const operation = service.paths?.[route.path]?.[route.method];
    const actualCodes = new Set((operation?.["x-zapna-error-codes"] ?? []).filter((code) => code.startsWith("upload.")));
    const expectedCodes = new Set(V2_029_UPLOAD_ROUTE_PROBLEMS.get(route.operationId) ?? []);
    const missing = [...expectedCodes].filter((code) => !actualCodes.has(code));
    const extra = [...actualCodes].filter((code) => !expectedCodes.has(code));
    if (missing.length > 0 || extra.length > 0) {
      problemFindings.push(`${route.operationId} upload problems drifted: missing=${missing.join(",") || "none"}; extra=${extra.join(",") || "none"}`);
    }
  }

  const schemaFindings = [];
  const forbiddenPrivateFieldPattern = /storage[_-]?(?:reference|ref|key)|raw[_-]?(?:scan|scanner|exif|sheet|row)|scan[_-]?payload|scanner[_-]?(?:payload|output|reply|response)|provider[_-]?(?:version|reply|response|output)|version[_-]?id|kms(?:[_-]?(?:key|key[_-]?id|data|reply|response))?|(?:^|[_-])(?:bucket|object[_-]?key|rows?)(?:$|[_-])|(?:^|[_-])(?:exif|xmp|iptc)(?:$|[_-])|source[_-]?sheet[_-]?data/i;
  const transferFieldPattern = /(?:^|[_-])(?:signed[_-]?url|transfer|policy|form[_-]?fields|url|object[_-]?key|storage[_-]?key)(?:$|[_-])/i;
  const persistenceOnlyFieldPattern = /resource[_-]?refresh|idempotency[_-]?descriptor/i;
  for (const route of V2_029_ALL_UPLOAD_OPERATIONS) {
    const operation = service.paths?.[route.path]?.[route.method];
    schemaFindings.push(...collectNamedContractFields(operation, service, forbiddenPrivateFieldPattern, route.operationId)
      .map((finding) => `${finding} exposes forbidden private upload material`));
    schemaFindings.push(...collectNamedContractFields(operationContractAnnotations(operation), service, transferFieldPattern, `${route.operationId}.annotations`)
      .map((finding) => `${finding} exposes transfer material outside an immediate create response`));
    for (const [surface, value] of [["parameters", operation?.parameters], ["request", operation?.requestBody]]) {
      schemaFindings.push(...collectNamedContractFields(value, service, transferFieldPattern, `${route.operationId}.${surface}`)
        .map((finding) => `${finding} exposes transfer material outside an immediate create response`));
    }
    for (const [status, response] of Object.entries(operation?.responses ?? {})) {
      const immediateCreateResponse = route.operationId.startsWith("create") && status === "201";
      const pattern = immediateCreateResponse ? persistenceOnlyFieldPattern : transferFieldPattern;
      schemaFindings.push(...collectNamedContractFields(response, service, pattern, `${route.operationId}.responses.${status}`)
        .map((finding) => `${finding} exposes ${immediateCreateResponse ? "persistence-only" : "transfer"} material`));
    }
    if (route.operationId.startsWith("create") && !operationResponseHasHeader(operation, "201", "Cache-Control")) {
      schemaFindings.push(`${route.operationId} must return Cache-Control: no-store`);
    }
  }
  const exactClosedEnum = (schemaName, field, expected) => {
    const property = service.components?.schemas?.[schemaName]?.properties?.[field];
    if (!property || JSON.stringify(property.enum) !== JSON.stringify(expected) || property["x-zapna-enum-mode"] !== "closed") {
      schemaFindings.push(`${schemaName}.${field} must be the exact closed enum ${expected.join("|")}`);
    }
  };
  exactClosedEnum("SafeMetadata", "kind", ["stock_sheet", "fresh_produce_sheet", "product_image"]);
  exactClosedEnum("StockSheetReadiness", "kind", ["stock_sheet", "fresh_produce_sheet"]);
  exactClosedEnum("CreateFreshProduceSheetUploadRequest", "content_type", [
    "text/csv",
    "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  ]);
  const freshRequestSchema = service.components?.schemas?.CreateFreshProduceSheetUploadRequest;
  const freshRequestFields = Object.keys(freshRequestSchema?.properties ?? {}).filter((field) => field !== "$schema");
  const expectedFreshRequestFields = ["original_filename", "content_type", "size_bytes", "sha256"];
  if (!sameStrings(freshRequestFields, expectedFreshRequestFields) ||
    !sameStrings(freshRequestSchema?.required, expectedFreshRequestFields) ||
    freshRequestSchema?.additionalProperties !== false) {
    schemaFindings.push("CreateFreshProduceSheetUploadRequest must retain only its four required safe fields");
  }
  const freshSizeSchema = freshRequestSchema?.properties?.size_bytes;
  if (freshSizeSchema?.minimum !== 1 || freshSizeSchema?.maximum !== 15 * 1024 * 1024) {
    schemaFindings.push("CreateFreshProduceSheetUploadRequest.size_bytes must remain within 1..15728640 bytes");
  }
  const freshRequestExample = service.paths?.["/v1/uploads/fresh-produce-sheets"]?.post
    ?.requestBody?.content?.["application/json"]?.example;
  if (!freshRequestExample ||
    !["text/csv", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"].includes(freshRequestExample.content_type) ||
    !Number.isSafeInteger(freshRequestExample.size_bytes) ||
    freshRequestExample.size_bytes < 1 ||
    freshRequestExample.size_bytes > 15 * 1024 * 1024 ||
    !/^[0-9a-f]{64}$/.test(freshRequestExample.sha256 ?? "") ||
    typeof freshRequestExample.original_filename !== "string" ||
    freshRequestExample.original_filename.length < 1) {
    schemaFindings.push("fresh-produce create must publish one synthetic request example within the exact CSV/XLSX and 15 MiB contract");
  }

  const boundaryFindings = [];
  if (coreAlias !== storefrontText) boundaryFindings.push("core.v1.json is not an exact storefront alias");
  for (const route of V2_029_UPLOAD_OPERATIONS.filter((candidate) => !candidate.internal)) {
    if (!generatedClient.includes(route.operationId) || !generatedClient.includes(`"${route.path}"`)) {
      boundaryFindings.push(`generated TypeScript client must include ${route.operationId}`);
    }
  }
  if (V2_029_ALL_UPLOAD_OPERATIONS.filter((route) => route.internal).some((route) => generatedClient.includes(route.operationId)) ||
    generatedClient.includes("/v1/internal/uploads")) {
    boundaryFindings.push("generated TypeScript client exposes private upload operations");
  }
  const manifestOutput = manifest.output_files?.find((entry) => entry.path === GENERATED_PATH);
  if (manifest.source !== OPENAPI_PATH ||
    manifest.source_sha256 !== sha256(storefrontText) ||
    manifest.operation_count !== collectOperations(storefront).length ||
    manifest.compatibility_snapshot_sha256 !== sha256(stableStringify(collectOperations(storefront))) ||
    manifest.output_files?.length !== 1 ||
    manifestOutput?.sha256 !== sha256(generatedClient)) {
    boundaryFindings.push("generated-client manifest does not bind the filtered storefront snapshot");
  }
  const migrationRows = parseV2029RouteMigrationRows(migrationSQL);
  const expectedMigrationPaths = new Set(V2_029_ALL_UPLOAD_OPERATIONS.map((route) => route.path));
  if (migrationRows.length !== V2_029_ALL_UPLOAD_OPERATIONS.length) {
    boundaryFindings.push(`V2-029 has ${migrationRows.length} parsed DB route rows, want ${V2_029_ALL_UPLOAD_OPERATIONS.length}`);
  }
  const unexpectedMigrationPaths = migrationRows.map((row) => row.path).filter((path) => !expectedMigrationPaths.has(path));
  if (unexpectedMigrationPaths.length > 0) {
    boundaryFindings.push(`unexpected V2-029 DB route paths: ${[...new Set(unexpectedMigrationPaths)].join(",")}`);
  }
  for (const route of V2_029_ALL_UPLOAD_OPERATIONS) {
    const rows = migrationRows.filter((row) => row.path === route.path);
    if (rows.length !== 1) {
      boundaryFindings.push(`${route.path} has ${rows.length} V2-029 DB route rows, want one`);
      continue;
    }
    const row = rows[0];
    const expected = {
      namespaceID: route.internal ? V2_029_INTERNAL_NAMESPACE_ID : V2_029_PUBLIC_NAMESPACE_ID,
      method: route.method.toUpperCase(),
      apiMajor: 1,
      schemaVersion: "1.0.0",
      status: "active",
      authClass: route.authClass === "service_token" ? "service" : route.authClass,
      idempotencyRequired: route.idempotency !== "",
      forceUpgradeAllowed: false,
      killSwitchAllowed: false,
    };
    for (const field of Object.keys(expected)) {
      if (row[field] !== expected[field]) {
        boundaryFindings.push(`${route.path} DB ${field}=${row[field]}, want ${expected[field]}`);
      }
    }
  }

  return [
    check(releasedInternalRouteMigrationHash === V2_029_RELEASED_INTERNAL_ROUTE_MIGRATION_SHA256,
      "DRIFT-API-V2-029-RELEASED-MIGRATION-IMMUTABLE",
      "The released V2-029 internal route migration remains byte-identical.",
      "Restore the released V2-029 internal route migration and place new route rows in a later additive migration.",
      [V2_029_RELEASED_INTERNAL_ROUTE_MIGRATION_PATH]),
    check(routeFindings.length === 0, "API-LINT-V2-029-ROUTES", "V2-029 full-service and storefront route boundaries reconcile exactly.", `Fix V2-029 route reconciliation: ${routeFindings.join("; ")}.`, [SERVICE_OPENAPI_PATH, OPENAPI_PATH, "services/core/internal/api/route_record.go", "services/core/migrations"]),
    check(problemFindings.length === 0, "API-LINT-V2-029-PROBLEMS", "V2-029 publishes the ten exact stable problem contracts.", `Fix V2-029 problem contracts: ${problemFindings.join("; ")}.`, [SERVICE_OPENAPI_PATH, "services/core/internal/uploadcontract/problem.go"]),
    check(schemaFindings.length === 0, "API-LINT-V2-029-SAFE-SCHEMAS", "V2-029 response schemas retain only safe upload metadata and immediate no-store transfer material.", `Fix V2-029 safe schema boundary: ${schemaFindings.join("; ")}.`, [SERVICE_OPENAPI_PATH, OPENAPI_PATH]),
    check(supportHeaderFindings.length === 0, "API-LINT-V2-029-SUPPORT-BOUNDARY", "V2-029 support-case transport is metadata-read-only and support binding remains non-HTTP.", `Fix V2-029 support boundary: ${supportHeaderFindings.join("; ")}.`, [SERVICE_OPENAPI_PATH, GENERATED_PATH]),
    check(boundaryFindings.length === 0, "API-LINT-V2-029-CLIENT-BOUNDARY", "V2-029 full-service, storefront aliases, migrations, generated client, and manifest agree.", `Fix V2-029 generated-client boundary: ${boundaryFindings.join("; ")}.`, [SERVICE_OPENAPI_PATH, OPENAPI_PATH, LEGACY_OPENAPI_ALIAS_PATH, GENERATED_PATH, MANIFEST_PATH]),
  ];
}

function collectNamedContractFields(value, openapi, pattern, location, seenRefs = new Set(), findings = []) {
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectNamedContractFields(item, openapi, pattern, `${location}[${index}]`, seenRefs, findings));
    return findings;
  }
  if (!value || typeof value !== "object") return findings;
  if (typeof value.$ref === "string" && value.$ref.startsWith("#/")) {
    if (!seenRefs.has(value.$ref)) {
      seenRefs.add(value.$ref);
      const resolved = resolveLocalOpenAPIRef(openapi, value.$ref);
      if (resolved !== undefined) collectNamedContractFields(resolved, openapi, pattern, value.$ref, seenRefs, findings);
    }
  }
  for (const [key, child] of Object.entries(value)) {
    if (key !== "$ref" && pattern.test(key)) findings.push(`${location}.${key}`);
    if (key === "name" && typeof child === "string" && pattern.test(child)) findings.push(`${location}.name(${child})`);
    collectNamedContractFields(child, openapi, pattern, `${location}.${key}`, seenRefs, findings);
  }
  return [...new Set(findings)];
}

function operationContractAnnotations(operation) {
  if (!operation || typeof operation !== "object") return {};
  const {
    parameters: _parameters,
    requestBody: _requestBody,
    responses: _responses,
    "x-zapna-migration-doc-url": _migrationDocURL,
    ...annotations
  } = operation;
  return annotations;
}

function resolveLocalOpenAPIRef(openapi, reference) {
  if (!reference.startsWith("#/")) return undefined;
  return reference.slice(2).split("/").map((part) => part.replaceAll("~1", "/").replaceAll("~0", "~"))
    .reduce((value, part) => value?.[part], openapi);
}

function parseV2029RouteMigrationRows(sql) {
  const rows = [];
  const rowPattern = /\(\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(\d+)\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*'([^']+)'\s*,\s*(true|false)\s*,\s*(true|false)\s*,\s*(true|false)\s*,/gi;
  for (const match of sql.matchAll(rowPattern)) {
    const [, routeVersionID, namespaceID, path, method, apiMajor, schemaVersion, status, authClass, idempotencyRequired, forceUpgradeAllowed, killSwitchAllowed] = match;
    rows.push({
      routeVersionID,
      namespaceID,
      path,
      method,
      apiMajor: Number(apiMajor),
      schemaVersion,
      status,
      authClass,
      idempotencyRequired: idempotencyRequired.toLowerCase() === "true",
      forceUpgradeAllowed: forceUpgradeAllowed.toLowerCase() === "true",
      killSwitchAllowed: killSwitchAllowed.toLowerCase() === "true",
    });
  }
  return rows;
}

function operationHasRequiredHeader(operation, openapi, name) {
  return (operation?.parameters ?? []).some((parameter) => {
    const resolved = resolveParameterRef(parameter, openapi);
    return resolved?.in === "header" && resolved?.name === name && resolved?.required === true;
  });
}

function operationResponseHasHeader(operation, status, name) {
  return Boolean(operation?.responses?.[status]?.headers?.[name]);
}

export async function collectV2026AuthSurfaceChecks(root, openapi) {
  const checks = [];
  checks.push(...await collectV2026GeneratedArtifactChecks(root));

  const stepUpFixture = await safeReadJson(join(root, V2_026_STEP_UP_ACTIONS_FIXTURE_PATH));
  const routeInventory = stepUpFixture.ok && Array.isArray(stepUpFixture.value?.route_inventory) ? stepUpFixture.value.route_inventory : [];
  const routeFindings = collectV2026RouteMetadataFindings(openapi, routeInventory);
  checks.push(check(
    routeFindings.length === 0,
    "API-LINT-V2-026-AUTH-ROUTE-METADATA",
    "V2-026 auth route metadata and registry route inventory are consistent.",
    `Fix V2-026 auth route metadata: ${routeFindings.map((finding) => finding.message).join("; ")}.`,
    [OPENAPI_PATH, V2_026_STEP_UP_ACTIONS_FIXTURE_PATH]
  ));
  checks.at(-1).findings = routeFindings;

  const rawSecretFindings = collectV2026RawSecretFindings(openapi);
  checks.push(check(
    rawSecretFindings.length === 0,
    "API-LINT-V2-026-RAW-SECRET-EXAMPLES",
    "V2-026 OpenAPI examples do not publish raw auth secrets or local refresh-token authority.",
    `Remove raw auth secret examples: ${rawSecretFindings.map((finding) => finding.location).join(", ")}.`,
    [OPENAPI_PATH]
  ));
  checks.at(-1).findings = rawSecretFindings;

  const problemEnvelopeFindings = collectV2026ProblemEnvelopeFindings(openapi);
  checks.push(check(
    problemEnvelopeFindings.length === 0,
    "API-LINT-V2-026-PROBLEM-CODE-ENUM",
    "ProblemEnvelope.code publishes every stable V2-026 auth problem code.",
    `Fix ProblemEnvelope.code enum: ${problemEnvelopeFindings.map((finding) => finding.message).join("; ")}.`,
    [OPENAPI_PATH, "services/core/internal/api/openapi.go", "services/core/internal/api/problem.go"]
  ));
  checks.at(-1).findings = problemEnvelopeFindings;

  const backendAuthCodeFindings = await collectV2026BackendAuthProblemCodeFindings(root);
  checks.push(check(
    backendAuthCodeFindings.length === 0,
    "API-LINT-V2-026-BACKEND-AUTH-PROBLEM-CODES",
    "Backend auth problem-code literals use the V2-026 stable source of truth.",
    `Replace unregistered backend auth problem-code literals: ${backendAuthCodeFindings.map((finding) => finding.message).join("; ")}.`,
    V2_026_BACKEND_AUTH_PROBLEM_LITERAL_ROOTS
  ));
  checks.at(-1).findings = backendAuthCodeFindings;

  const sharedAuthzFindings = await collectV2026SharedAuthzHelperFindings(root);
  checks.push(check(
    sharedAuthzFindings.length === 0,
    "API-LINT-V2-026-SHARED-AUTHZ-HELPERS",
    "V2-026 protected-action authorization tests use shared fixtures instead of per-route setup.",
    `Move per-route protected action setup into services/core/internal/authstepup/testfixtures: ${sharedAuthzFindings.map((finding) => finding.message).join("; ")}.`,
    ["services/core/internal/authstepup/testfixtures/fixtures.go", "services/core/internal/authstepup"]
  ));
  checks.at(-1).findings = sharedAuthzFindings;

  const clientAnalyticsFindings = await collectV2026ClientAnalyticsRejectionFindings(root);
  checks.push(check(
    clientAnalyticsFindings.length === 0,
    "API-LINT-V2-026-CLIENT-ANALYTICS-REJECTION",
    "V2-026 invalid client analytics fixture exercises recursive rejection of raw step-up tokens, OTPs, phone values, target IDs, nonces, WebAuthn payloads, full IPs, device secrets, queued offline tokens, and unknown auth problem codes.",
    `Fix V2-026 invalid client analytics fixture or rejection rules: ${clientAnalyticsFindings.map((finding) => finding.message).join("; ")}.`,
    [V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, "packages/api-client-ts/src/auth-step-up-actions.ts", "packages/api-client-ts/src/auth-step-up-client-security.ts"]
  ));
  checks.at(-1).findings = clientAnalyticsFindings;
  return checks;
}

export async function collectV2026GeneratedArtifactChecks(root) {
  const checks = [];
  const expectedStepUpFixture = expectedV2026StepUpActionFixture();
  const expectedProblemFixture = expectedV2026AuthProblemCodeFixture();

  const routePatternFindings = collectV2026StepUpRoutePatternFindings(V2_026_STEP_UP_ACTIONS);
  checks.push(check(
    routePatternFindings.length === 0,
    "API-LINT-V2-026-STEP-UP-ROUTE-PATTERNS",
    "Every step-up action uses a valid HTTP route pattern or an explicitly allowlisted non-HTTP operation identity.",
    `Fix invalid step-up route patterns: ${routePatternFindings.map((finding) => finding.message).join("; ")}.`,
    ["specs/_step_up_action_registry.md", V2_026_STEP_UP_ACTIONS_FIXTURE_PATH]
  ));
  checks.at(-1).findings = routePatternFindings;

  const stepUpFixture = await safeReadJson(join(root, V2_026_STEP_UP_ACTIONS_FIXTURE_PATH));
  const stepUpFixtureMatches = stepUpFixture.ok && stableStringify(stepUpFixture.value) === stableStringify(expectedStepUpFixture);
  checks.push(check(
    stepUpFixtureMatches,
    "API-LINT-V2-026-STEP-UP-ACTIONS",
    "V2-026 step-up action fixture matches the generated registry source of truth.",
    stepUpFixture.ok ? "Regenerate packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json from the V2-026 registry." : stepUpFixture.error,
    [V2_026_STEP_UP_ACTIONS_FIXTURE_PATH]
  ));

  const problemFixture = await safeReadJson(join(root, V2_026_AUTH_PROBLEM_CODES_FIXTURE_PATH));
  const problemFixtureMatches = problemFixture.ok && stableStringify(problemFixture.value) === stableStringify(expectedProblemFixture);
  checks.push(check(
    problemFixtureMatches,
    "API-LINT-V2-026-AUTH-PROBLEM-CODES",
    "V2-026 auth problem-code fixture matches the stable source of truth.",
    problemFixture.ok ? "Regenerate packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json from the V2-026 stable code table." : problemFixture.error,
    [V2_026_AUTH_PROBLEM_CODES_FIXTURE_PATH]
  ));

  const generatedTexts = await collectV2026GeneratedMetadataTexts(root);
  const missingGeneratedMetadata = generatedTexts.findings;
  missingGeneratedMetadata.push(...await collectV2026GeneratedTypeScriptMetadataFindings(root));
  missingGeneratedMetadata.push(...await collectV2026BackendActionLiteralFindings(root));
  checks.push(check(
    missingGeneratedMetadata.length === 0,
    "DRIFT-V2-026-GENERATED-AUTH-METADATA",
    "Generated V2-026 auth metadata contains exact TypeScript rows, every Go key/code, no blocked action, and no backend handwritten action literals.",
    `Regenerate V2-026 auth metadata: ${missingGeneratedMetadata.map((finding) => finding.message).join("; ")}.`,
    ["services/core/internal/authstepup", "packages/api-client-ts/src/auth-step-up-actions.ts"]
  ));
  checks.at(-1).findings = missingGeneratedMetadata;
  return checks;
}

function expectedV2026AuthProblemCodeFixture() {
  return {
    schema_version: "v2-026-auth-problem-codes.v1",
    spec_id: "V2-026",
    codes: V2_026_AUTH_PROBLEM_CODES,
  };
}

function expectedV2026StepUpActionFixture() {
  return {
    schema_version: "v2-026-step-up-actions.v1",
    spec_id: "V2-026",
    registry_version: 1,
    source: "specs/_step_up_action_registry.md",
    actions: V2_026_STEP_UP_ACTIONS,
    route_inventory: V2_026_STEP_UP_ACTIONS.flatMap((action) =>
      v2026HTTPRoutePatterns(action).map((routePattern) => {
        const route = routePatternToInventoryRoute(routePattern);
        const inventoryKey = `${route.method} ${route.path}:${action.action_key}`;
        return {
          method: route.method,
          path: route.path,
          action_key: action.action_key,
          status: V2_026_IMPLEMENTED_STEP_UP_ROUTE_INVENTORY.has(inventoryKey) ? "implemented" : "disabled_downstream_route_pending",
        };
      })
    ),
    build_start_route_coverage: [
      {
        owner_spec_id: "V2-032",
        route_family: "byo_erp_build_start",
        status: "registration_planning_only",
        production_execution_enabled: false,
      },
      {
        owner_spec_id: "V2-064",
        route_family: "qr_campaign_build_start",
        status: "registration_planning_only",
        production_execution_enabled: false,
      },
    ],
    blocked_candidate_action_keys: V2_026_BLOCKED_STEP_UP_ACTION_KEYS,
  };
}

async function collectV2026GeneratedMetadataTexts(root) {
  const findings = [];
  const goPath = "services/core/internal/authstepup/generated_actions.go";
  const tsPath = "packages/api-client-ts/src/auth-step-up-actions.ts";
  const goText = await safeReadText(join(root, goPath));
  const tsText = await safeReadText(join(root, tsPath));
  for (const action of V2_026_STEP_UP_ACTIONS) {
    if (!goText.ok || !goText.value.includes(action.action_key)) {
      findings.push({ path: goPath, message: `Go generated metadata is missing action ${action.action_key}.` });
    }
    if (!tsText.ok || !tsText.value.includes(action.action_key)) {
      findings.push({ path: tsPath, message: `TypeScript generated metadata is missing action ${action.action_key}.` });
    }
  }
  for (const problem of V2_026_AUTH_PROBLEM_CODES) {
    if (!tsText.ok || !tsText.value.includes(problem.code)) {
      findings.push({ path: tsPath, message: `TypeScript generated metadata is missing auth problem code ${problem.code}.` });
    }
  }
  for (const blocked of V2_026_BLOCKED_STEP_UP_ACTION_KEYS) {
    if (goText.ok && goText.value.includes(`"${blocked}"`)) {
      findings.push({ path: goPath, message: `Go generated metadata publishes blocked action ${blocked}.` });
    }
    if (tsText.ok && tsText.value.includes(`"${blocked}"`)) {
      findings.push({ path: tsPath, message: `TypeScript generated metadata publishes blocked action ${blocked}.` });
    }
  }
  return { findings };
}

async function collectV2026GeneratedTypeScriptMetadataFindings(root) {
  const tsPath = "packages/api-client-ts/src/auth-step-up-actions.ts";
  try {
    const module = await import(pathToFileURL(join(root, tsPath)).href);
    const findings = [];
    if (stableStringify(module.ZAPNA_STEP_UP_ACTIONS) !== stableStringify(V2_026_STEP_UP_ACTIONS)) {
      findings.push({ path: tsPath, message: "TypeScript generated step-up action rows do not exactly match V2-026 source rows." });
    }
    if (stableStringify(module.ZAPNA_AUTH_PROBLEM_CODES) !== stableStringify(V2_026_AUTH_PROBLEM_CODES)) {
      findings.push({ path: tsPath, message: "TypeScript generated auth problem codes do not exactly match V2-026 source rows." });
    }
    return findings;
  } catch (error) {
    return [{ path: tsPath, message: `TypeScript generated metadata import failed: ${error.message}.` }];
  }
}

async function collectV2026BackendActionLiteralFindings(root) {
  const findings = [];
  const actionKeys = new Set([
    ...V2_026_STEP_UP_ACTIONS.map((action) => action.action_key),
    ...V2_026_BLOCKED_STEP_UP_ACTION_KEYS,
  ]);
  for (const sourceRoot of V2_026_BACKEND_ACTION_LITERAL_ROOTS) {
    const files = await collectV2026SourceFiles(join(root, sourceRoot), root);
    for (const filePath of files) {
      if (V2_026_BACKEND_ACTION_LITERAL_EXEMPT_PATHS.has(filePath)) continue;
      const text = await safeReadText(join(root, filePath));
      if (!text.ok) {
        findings.push({ path: filePath, message: `Could not scan backend action literals: ${text.error}.` });
        continue;
      }
      for (const literal of collectGoStringLiterals(text.value)) {
        if (!actionKeys.has(literal)) continue;
        if (isAllowedV2026BackendActionLiteral(filePath, literal)) continue;
        findings.push({ path: filePath, message: `${filePath} contains handwritten step-up action literal ${literal}; use generated constants or fixture helpers.` });
      }
    }
  }
  return findings;
}

async function collectV2026BackendAuthProblemCodeFindings(root) {
  const findings = [];
  for (const sourceRoot of V2_026_BACKEND_AUTH_PROBLEM_LITERAL_ROOTS) {
    const files = await collectV2026SourceFiles(join(root, sourceRoot), root);
    for (const filePath of files) {
      const text = await safeReadText(join(root, filePath));
      if (!text.ok) {
        findings.push({ path: filePath, message: `Could not scan backend auth problem-code literals: ${text.error}.` });
        continue;
      }
      for (const literal of collectGoStringLiterals(text.value)) {
        for (const match of literal.matchAll(/\bauth\.[a-z0-9_]+(?:\.[a-z0-9_]+)*\b/g)) {
          const code = match[0];
          if (V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES.has(code)) continue;
          if (V2_026_BACKEND_AUTH_PROBLEM_LITERAL_EXEMPTIONS.get(filePath)?.has(code)) continue;
          if (isAllowedV2026BackendAuthToken(code)) continue;
          findings.push({ path: filePath, message: `${filePath} contains unregistered V2-026 auth problem-code literal ${code}.` });
        }
      }
    }
  }
  return findings;
}

async function collectV2026SharedAuthzHelperFindings(root) {
  const findings = [];
  const targetAuthzSetupPatterns = [
    { pattern: /\bNewTargetLoader\s*\(/, label: "NewTargetLoader" },
    { pattern: /\bTargetSources\s*\{/, label: "TargetSources" },
    { pattern: /\bProtectedRouteGuard\s*\{/, label: "ProtectedRouteGuard" },
  ];
  for (const sourceRoot of V2_026_BACKEND_ACTION_LITERAL_ROOTS) {
    const files = await collectV2026SourceFiles(join(root, sourceRoot), root);
    for (const filePath of files) {
      const text = await safeReadText(join(root, filePath));
      if (!text.ok) {
        findings.push({ path: filePath, message: `Could not scan shared authz helper usage: ${text.error}.` });
        continue;
      }
      if (!V2_026_SHARED_AUTHZ_HELPER_EXEMPT_PATHS.has(filePath) && /\bProtectedActionChecks\s*\{/.test(text.value)) {
        findings.push({ path: filePath, message: `${filePath} builds ProtectedActionChecks directly; use the shared V2-026 authstepup testfixtures helpers.` });
      }
      if (V2_026_DIRECT_TARGET_AUTHZ_EXEMPT_PATHS.has(filePath)) continue;
      for (const setup of targetAuthzSetupPatterns) {
        if (setup.pattern.test(text.value)) {
          findings.push({ path: filePath, message: `${filePath} builds ${setup.label} directly; use the shared V2-026 authstepup testfixtures helpers.` });
          break;
        }
      }
    }
  }
  return findings;
}

async function collectV2026ClientAnalyticsRejectionFindings(root) {
  const findings = [];
  const fixture = await safeReadJson(join(root, V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH));
  if (!fixture.ok) {
    return [{ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: fixture.error }];
  }
  const value = fixture.value;
  if (value?.schema_version !== "v2-026-client-analytics.invalid.v1" || value?.spec_id !== "V2-026") {
    findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: "invalid client analytics fixture identity must be v2-026-client-analytics.invalid.v1/V2-026." });
  }
  if (value?.privacy_classification !== "invalid_pii_fixture") {
    findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: "invalid client analytics fixture must be classified invalid_pii_fixture." });
  }
  if (!Array.isArray(value?.invalid_events)) {
    findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: "invalid_events must be an array." });
    return findings;
  }
  for (const expected of V2_026_CLIENT_ANALYTICS_INVALID_CASES) {
    const event = value.invalid_events.find((item) => item?.name === expected.name);
    if (!event) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `missing invalid analytics event ${expected.name}.` });
      continue;
    }
    if (!isNonEmptyString(event.analytics_event)) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${expected.name} must name the analytics_event being rejected.` });
    }
    if (!event.payload || typeof event.payload !== "object" || Array.isArray(event.payload)) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${expected.name} payload must be an object.` });
      continue;
    }
    if (!payloadContainsKey(event.payload, expected.field)) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${expected.name} must exercise rejected field ${expected.field}.` });
    }
    if (expected.field === "phone_number" && payloadContainsPhoneLikeValue(event.payload)) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${expected.name} uses a phone-like value; use a non-phone sentinel while exercising the rejected phone_number field.` });
    }
    const rejection = rejectV2026ClientAnalyticsPayload(event.payload);
    if (rejection !== expected.error || event.expected_error !== expected.error) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${expected.name} rejected as ${rejection || "allowed"} with expected_error ${event.expected_error || "missing"}; want ${expected.error}.` });
    }
  }
  for (const event of value.invalid_events) {
    const rejection = rejectV2026ClientAnalyticsPayload(event?.payload);
    if (!rejection) {
      findings.push({ path: V2_026_CLIENT_ANALYTICS_INVALID_FIXTURE_PATH, message: `${event?.name || "unnamed invalid event"} payload is not rejected by client analytics rules.` });
    }
  }
  return findings;
}

export function rejectV2026ClientAnalyticsPayload(payload) {
  if (!payload || typeof payload !== "object" || Array.isArray(payload)) return "invalid_payload_shape";
  return rejectV2026ClientAnalyticsValue(payload);
}

function looksLikeIndianPhoneValue(value) {
  return typeof value === "string" && /^\+91[6-9]\d{9}$/.test(value.trim());
}

function rejectV2026ClientAnalyticsValue(value) {
  if (!value || typeof value !== "object") return "";
  if (Array.isArray(value)) {
    for (const item of value) {
      const rejection = rejectV2026ClientAnalyticsValue(item);
      if (rejection) return rejection;
    }
    return "";
  }
  for (const [key, child] of Object.entries(value)) {
    if (V2_026_CLIENT_ANALYTICS_RAW_KEY_ERRORS[key]) return V2_026_CLIENT_ANALYTICS_RAW_KEY_ERRORS[key];
    if (key === "unknown_problem_code" && (typeof child !== "string" || !V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES.has(child))) {
      return "unknown_auth_problem_code_requires_upgrade";
    }
    const rejection = rejectV2026ClientAnalyticsValue(child);
    if (rejection) return rejection;
  }
  return "";
}

function payloadContainsKey(value, wantedKey) {
  if (!value || typeof value !== "object") return false;
  if (Array.isArray(value)) return value.some((item) => payloadContainsKey(item, wantedKey));
  return Object.entries(value).some(([key, child]) => key === wantedKey || payloadContainsKey(child, wantedKey));
}

function payloadContainsPhoneLikeValue(value) {
  if (!value || typeof value !== "object") return false;
  if (Array.isArray(value)) return value.some((item) => payloadContainsPhoneLikeValue(item));
  return Object.values(value).some((child) => looksLikeIndianPhoneValue(child) || payloadContainsPhoneLikeValue(child));
}

function isNonEmptyString(value) {
  return typeof value === "string" && value.trim() !== "";
}

function isAllowedV2026BackendAuthToken(code) {
  return V2_026_BACKEND_AUTH_NON_PROBLEM_LITERALS.has(code)
    || /^auth\.[a-z0-9_]+(?:[._][a-z0-9_]+)*\.v[0-9]+$/.test(code);
}

async function collectV2026SourceFiles(directory, root) {
  let entries = [];
  try {
    entries = await readdir(directory, { withFileTypes: true });
  } catch {
    return [];
  }
  const files = [];
  for (const entry of entries) {
    const child = join(directory, entry.name);
    if (entry.isDirectory()) {
      files.push(...await collectV2026SourceFiles(child, root));
    } else if (entry.isFile() && child.endsWith(".go")) {
      files.push(relative(root, child).replaceAll("\\", "/"));
    }
  }
  return files.sort();
}

function collectGoStringLiterals(text) {
  const literals = [];
  for (const match of text.matchAll(/"((?:\\.|[^"\\])*)"|`([^`]*)`/g)) {
    literals.push(match[1] ?? match[2]);
  }
  return literals;
}

function isAllowedV2026BackendActionLiteral(filePath, literal) {
  return V2_026_BACKEND_BLOCKED_ACTION_LITERAL_EXEMPT_PATHS.has(filePath) &&
    V2_026_BLOCKED_STEP_UP_ACTION_KEYS.includes(literal);
}

function collectV2026StepUpActionKeys(operation) {
  const keys = [];
  for (const field of ["x-zapna-step-up-action", "x-zapna-protected-action", "x-zapna-step-up-action-key"]) {
    const value = operation[field];
    if (typeof value === "string" && !keys.includes(value)) {
      keys.push(value);
    }
  }
  const values = operation["x-zapna-step-up-actions"];
  if (Array.isArray(values)) {
    for (const value of values) {
      if (typeof value === "string" && !keys.includes(value)) {
        keys.push(value);
      }
    }
  }
  return keys;
}

function collectV2026RouteMetadataFindings(openapi, routeInventory) {
  const findings = [];
  const registryActionsByRoute = new Map();
  for (const action of V2_026_STEP_UP_ACTIONS) {
    for (const routePattern of v2026HTTPRoutePatterns(action)) {
      const existing = registryActionsByRoute.get(routePattern) ?? [];
      existing.push(action);
      registryActionsByRoute.set(routePattern, existing);
    }
  }
  const disabledRouteInventory = new Set(
    routeInventory
      .filter((item) => item?.status === "disabled_downstream_route_pending")
      .map((item) => `${item.method} ${item.path}:${item.action_key}`)
  );
  const openapiRouteInventory = new Set();
  const openapiAuthRouteInventory = new Set();

  for (const [path, item] of Object.entries(openapi.paths ?? {})) {
    for (const [method, operation] of Object.entries(item ?? {})) {
      if (!isHTTPMethod(method)) continue;
      const routeKey = `${method.toUpperCase()} ${path}`;
      const actionKeys = collectV2026StepUpActionKeys(operation);
      const registeredRouteActions = registryActionsByRoute.get(routeKey) ?? [];
      const errorCodes = Array.isArray(operation["x-zapna-error-codes"]) ? operation["x-zapna-error-codes"] : [];
      const usesZapnaAuthAdapter = operation["x-zapna-auth-adapter"] === "ZapnaAuthAdapter";
      if (isV2026LocalRefreshAuthorityRoute(path, operation)) {
        findings.push({ route: routeKey, message: `${routeKey} must not publish local refresh-token authority; use ZapnaAuthAdapter session continuation only.` });
      }
      for (const registeredRouteAction of registeredRouteActions) {
        const disabledInventoryKey = `${routeKey}:${registeredRouteAction.action_key}`;
        if (disabledRouteInventory.has(disabledInventoryKey)) {
          findings.push({ route: routeKey, message: `${routeKey} is live in OpenAPI but still marked disabled_downstream_route_pending for ${registeredRouteAction.action_key}.` });
        }
        if (!actionKeys.includes(registeredRouteAction.action_key)) {
          findings.push({ route: routeKey, message: `${routeKey} is a registered protected route and must declare x-zapna-step-up-action=${registeredRouteAction.action_key}.` });
        }
      }
      for (const field of ["x-zapna-step-up-action", "x-zapna-protected-action", "x-zapna-step-up-action-key"]) {
        if (operation[field] !== undefined && typeof operation[field] !== "string") {
          findings.push({ route: routeKey, message: `${routeKey} has non-string step-up action metadata.` });
        }
      }
      if (operation["x-zapna-step-up-actions"] !== undefined && !Array.isArray(operation["x-zapna-step-up-actions"])) {
        findings.push({ route: routeKey, message: `${routeKey} has non-array step-up actions metadata.` });
      }
      if (Array.isArray(operation["x-zapna-step-up-actions"])) {
        for (const value of operation["x-zapna-step-up-actions"]) {
          if (typeof value !== "string") {
            findings.push({ route: routeKey, message: `${routeKey} has non-string step-up action metadata.` });
          }
        }
      }
      for (const actionKey of actionKeys) {
        if (typeof actionKey !== "string") {
          findings.push({ route: routeKey, message: `${routeKey} has non-string step-up action metadata.` });
        } else if (V2_026_BLOCKED_STEP_UP_ACTION_KEYS.includes(actionKey)) {
          findings.push({ route: routeKey, message: `${routeKey} uses blocked candidate action ${actionKey}.` });
        } else if (!V2_026_STEP_UP_ACTION_BY_KEY.has(actionKey)) {
          findings.push({ route: routeKey, message: `${routeKey} uses unregistered step-up action ${actionKey}.` });
        } else {
          const action = V2_026_STEP_UP_ACTION_BY_KEY.get(actionKey);
          if (!action.route_patterns.includes(routeKey)) {
            findings.push({ route: routeKey, message: `${routeKey} does not match registry route patterns for ${actionKey}.` });
          } else {
            openapiRouteInventory.add(`${routeKey}:${actionKey}`);
          }
        }
      }
      if (usesZapnaAuthAdapter && errorCodes.includes("auth.step_up_required") && actionKeys.length === 0) {
        findings.push({ route: routeKey, message: `${routeKey} declares auth.step_up_required and must declare a registered x-zapna-step-up-action.` });
      }

      if (V2_026_AUTH_METADATA_ROUTES.has(routeKey)) {
        openapiAuthRouteInventory.add(routeKey);
        if (!usesZapnaAuthAdapter) {
          findings.push({ route: routeKey, message: `${routeKey} must declare x-zapna-auth-adapter=ZapnaAuthAdapter.` });
        }
        if (errorCodes.length === 0) {
          findings.push({ route: routeKey, message: `${routeKey} must declare non-empty x-zapna-error-codes using stable V2-026 problem codes.` });
        }
      }
      if (path.includes("account-merge") || actionKeys.includes("account_merge")) {
        findings.push({ route: routeKey, message: `${routeKey} must not publish deferred account_merge route metadata.` });
      }

      if (isV2026AuthSurfaceRoute(path, actionKeys[0])) {
        for (const code of errorCodes) {
          if ((code === "idempotency.key_reuse" || String(code).startsWith("auth.")) && !V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES.has(code)) {
            findings.push({ route: routeKey, message: `${routeKey} uses unregistered V2-026 auth problem code ${code}.` });
          }
        }
      }
    }
  }

  for (const routeKey of V2_026_REQUIRED_OPENAPI_AUTH_ROUTES) {
    if (!openapiAuthRouteInventory.has(routeKey)) {
      findings.push({ route: routeKey, message: `${routeKey} is absent from OpenAPI route metadata.` });
    }
  }

  for (const action of V2_026_STEP_UP_ACTIONS) {
    for (const routePattern of v2026HTTPRoutePatterns(action)) {
      const routeKey = `${routePattern}:${action.action_key}`;
      if (!openapiRouteInventory.has(routeKey) && !disabledRouteInventory.has(routeKey)) {
        findings.push({ route: routePattern, message: `${routePattern} for ${action.action_key} is absent from OpenAPI route metadata and route_inventory.` });
      }
    }
  }
  return findings;
}

function collectV2026RawSecretFindings(openapi) {
  const findings = [];
  const secretKeys = new Set(V2_026_RAW_SECRET_KEYS);
  walkV2026OpenAPIValue(openapi, "$", findings, secretKeys);
  return findings;
}

function collectV2026ProblemEnvelopeFindings(openapi) {
  const findings = [];
  const codeEnum = openapi.components?.schemas?.ProblemEnvelope?.properties?.code?.enum;
  if (!Array.isArray(codeEnum)) {
    return [{ location: "#/components/schemas/ProblemEnvelope/properties/code", message: "ProblemEnvelope.code must declare an enum for generated clients." }];
  }
  const enumValues = new Set(codeEnum);
  for (const code of V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES) {
    if (!enumValues.has(code)) {
      findings.push({ location: "#/components/schemas/ProblemEnvelope/properties/code", message: `ProblemEnvelope.code enum is missing ${code}.` });
    }
  }
  for (const code of enumValues) {
    if (typeof code === "string" && code.startsWith("auth.") && !V2_026_STABLE_AUTH_PROBLEM_CODE_VALUES.has(code)) {
      findings.push({ location: "#/components/schemas/ProblemEnvelope/properties/code", message: `ProblemEnvelope.code enum includes unregistered V2-026 auth problem code ${code}.` });
    }
  }
  return findings;
}

function walkV2026OpenAPIValue(value, location, findings, secretKeys) {
  if (value === null || value === undefined) return;
  if (typeof value === "string") {
    for (const key of secretKeys) {
      if (value.includes(key)) {
        findings.push({ location, message: `String example contains ${key}.` });
      }
    }
    return;
  }
  if (Array.isArray(value)) {
    value.forEach((item, index) => walkV2026OpenAPIValue(item, `${location}/${index}`, findings, secretKeys));
    return;
  }
  if (typeof value === "object") {
    for (const [key, child] of Object.entries(value)) {
      const childLocation = `${location}/${key}`;
      if (secretKeys.has(key)) {
        findings.push({ location: childLocation, message: `OpenAPI example/schema exposes ${key}.` });
      }
      walkV2026OpenAPIValue(child, childLocation, findings, secretKeys);
    }
  }
}

function isV2026AuthSurfaceRoute(path, actionKey) {
  return path.startsWith("/v1/auth/") ||
    path === "/v1/admin/auth-support-recovery/{case_id}/risk-unlock" ||
    actionKey !== undefined;
}

function isV2026LocalRefreshAuthorityRoute(path, operation) {
  if (!path.startsWith("/v1/auth/")) return false;
  const operationId = typeof operation?.operationId === "string" ? operation.operationId : "";
  return /(^|\/)refresh($|\/|-)|refresh/i.test(path) || /refresh/i.test(operationId);
}

function routePatternToInventoryRoute(routePattern) {
  return parseCanonicalHTTPRoutePattern(routePattern) ?? { method: "", path: routePattern };
}

export function collectV2026StepUpRoutePatternFindings(actions) {
  const findings = [];
  for (const action of actions) {
    const actionKey = typeof action?.action_key === "string" ? action.action_key : "<invalid-action-key>";
    if (!Array.isArray(action?.route_patterns)) {
      findings.push({
        action_key: actionKey,
        route_pattern: action?.route_patterns,
        message: `${actionKey} must declare route_patterns as an array of valid HTTP route patterns.`,
      });
      continue;
    }
    if (action.route_patterns.length === 0) {
      findings.push({
        action_key: actionKey,
        route_pattern: undefined,
        message: `${actionKey} must declare at least one valid HTTP route pattern or explicitly allowlisted non-HTTP operation identity.`,
      });
      continue;
    }
    for (const routePattern of action.route_patterns) {
      if (classifyV2026StepUpRoutePattern(actionKey, routePattern) !== "invalid") continue;
      findings.push({
        action_key: actionKey,
        route_pattern: routePattern,
        message: `${actionKey} route pattern ${JSON.stringify(routePattern)} must be a valid HTTP route pattern or the exact allowlisted non-HTTP operation identity.`,
      });
    }
  }
  return findings;
}

function v2026HTTPRoutePatterns(action) {
  if (!Array.isArray(action?.route_patterns)) return [];
  return action.route_patterns.filter((routePattern) =>
    classifyV2026StepUpRoutePattern(action.action_key, routePattern) === "http");
}

function classifyV2026StepUpRoutePattern(actionKey, routePattern) {
  if (typeof routePattern !== "string") return "invalid";
  if (parseCanonicalHTTPRoutePattern(routePattern)) return "http";
  if (V2_026_ALLOWED_NON_HTTP_STEP_UP_OPERATIONS.get(actionKey)?.has(routePattern)) return "non_http";
  return "invalid";
}

async function safeReadJson(path) {
  try {
    return { ok: true, value: await readJson(path) };
  } catch (error) {
    return { ok: false, error: error.message };
  }
}

async function safeReadText(path) {
  try {
    return { ok: true, value: await readFile(path, "utf8") };
  } catch (error) {
    return { ok: false, error: error.message };
  }
}

function atLeastDaysBetween(start, end, days) {
  const startTime = Date.parse(start);
  const endTime = Date.parse(end);
  if (!Number.isFinite(startTime) || !Number.isFinite(endTime)) return false;
  return endTime - startTime >= days * 24 * 60 * 60 * 1000;
}

function atLeastNumber(value, minimum) {
  if (typeof value !== "number") return false;
  const number = value;
  return Number.isFinite(number) && number >= minimum;
}

function lessThanNumber(value, maximum) {
  if (typeof value !== "number") return false;
  const number = value;
  return Number.isFinite(number) && number < maximum;
}

function isListOperation(operation) {
  return operation?.operationId?.toLowerCase().startsWith("list") || (operation?.["x-zapna-pagination"] !== undefined && operation?.["x-zapna-pagination"] !== null);
}

function collectV2004SecurityFindings(openapi, route, operation) {
  const requirementsByAuthClass = new Map([
    ["bearer", ["BearerAuth"]],
    ["internal_network", ["InternalNetworkAuth", "InternalContractTokenAuth"]],
    ["service_token", ["ServiceTokenAuth"]],
    ["provider_signature", ["ProviderSignatureAuth"]],
  ]);
  const requiredSchemes = requirementsByAuthClass.get(operation["x-zapna-auth-class"]);
  if (!requiredSchemes) return [];

  const securitySchemes = openapi.components?.securitySchemes ?? {};
  const findings = [];
  const missingSchemes = requiredSchemes.filter((scheme) => !Object.hasOwn(securitySchemes, scheme));
  if (missingSchemes.length > 0) {
    findings.push({
      route,
      message: `components.securitySchemes is missing ${missingSchemes.join(", ")}`,
      missing_schemes: missingSchemes,
    });
  }
  findings.push(...collectOperationSecuritySchemeFindings(route, operation.security, requiredSchemes));
  return findings;
}

function collectOperationSecuritySchemeFindings(route, security, schemes) {
  const requiredSchemes = schemes.join(" + ");
  if (!Array.isArray(security) || security.length === 0) {
    return [{
      route,
      message: `operation.security must define at least one alternative requiring ${requiredSchemes}`,
      required_schemes: schemes,
    }];
  }

  const findings = [];
  security.forEach((entry, index) => {
    const alternative = index + 1;
    if (!entry || typeof entry !== "object" || Array.isArray(entry)) {
      findings.push({
        route,
        message: `operation.security alternative ${alternative} must be an object requiring ${requiredSchemes}`,
        required_schemes: schemes,
        alternative,
      });
      return;
    }
    if (Object.keys(entry).length === 0) {
      findings.push({
        route,
        message: `operation.security alternative ${alternative} is empty and makes auth optional; every alternative must require ${requiredSchemes}`,
        required_schemes: schemes,
        alternative,
      });
      return;
    }
    const missingSchemes = schemes.filter((scheme) => !Object.hasOwn(entry, scheme));
    if (missingSchemes.length > 0) {
      findings.push({
        route,
        message: `operation.security alternative ${alternative} must require ${requiredSchemes}; missing ${missingSchemes.join(", ")}`,
        required_schemes: schemes,
        missing_schemes: missingSchemes,
        alternative,
      });
    }
  });
  return findings;
}

function isValidPaginationMetadata(pagination) {
  if (!pagination || typeof pagination !== "object") return false;
  const cursorFields = pagination.cursor_fields ?? pagination.cursorFields ?? pagination.CursorFields;
  const defaultSort = pagination.default_sort ?? pagination.defaultSort ?? pagination.DefaultSort;
  const maxLimit = pagination.max_limit ?? pagination.maxLimit ?? pagination.MaxLimit;
  const allowedFilters = pagination.allowed_filters ?? pagination.allowedFilters ?? pagination.AllowedFilters;
  return Array.isArray(cursorFields) && cursorFields.length > 0 &&
    typeof defaultSort === "string" && defaultSort.length > 0 &&
    Number.isInteger(maxLimit) && maxLimit > 0 &&
    Array.isArray(allowedFilters);
}

function isProviderWebhookPath(path) {
  return /^\/v1\/webhooks\/(?:\{provider\}|[a-z][a-z0-9_-]*)\/[^/{}]+(?:\/(?:[^/{}]+|\{[^/{}]+\}))*$/.test(path);
}

function collectV2004ProblemCodeSchemaFindings(openapi, route, operation) {
  const codeEnum = openapi.components?.schemas?.ProblemEnvelope?.properties?.code?.enum;
  if (!Array.isArray(codeEnum) || codeEnum.length === 0) {
    return [{
      route,
      location: "#/components/schemas/ProblemEnvelope/properties/code/enum",
      message: `${route} cannot verify x-zapna-error-codes because ProblemEnvelope.code does not declare a generated-client enum.`,
    }];
  }
  const declaredCodes = Array.isArray(operation["x-zapna-error-codes"]) ? operation["x-zapna-error-codes"] : [];
  const knownCodes = new Set(codeEnum.filter((code) => typeof code === "string"));
  const findings = [];
  for (const code of declaredCodes) {
    if (typeof code !== "string" || knownCodes.has(code)) continue;
    findings.push({
      route,
      code,
      location: `${route} x-zapna-error-codes`,
      message: `${route} declares ${code}, but ProblemEnvelope.code enum does not publish it to generated clients.`,
    });
  }
  return findings;
}

function collectV2004ExampleFindings(route, operation) {
  const findings = [];
  collectOperationExampleFindings(route, operation, findings);
  collectMediaExampleFindings(route, "request", operation.requestBody?.content, findings);
  for (const [status, response] of Object.entries(operation.responses ?? {})) {
    collectMediaExampleFindings(route, `response ${status}`, response?.content, findings);
  }
  return findings;
}

function collectOperationExampleFindings(route, operation, findings) {
  if (!Object.hasOwn(operation, "x-zapna-example") || !hasNonEmptyExampleValue(operation["x-zapna-example"])) {
    findings.push({
      route,
      location: `${route} x-zapna-example`,
      message: "x-zapna-example is required",
    });
    return;
  }
  collectUnsafeOpenAPIExampleFindings(operation["x-zapna-example"], `${route} x-zapna-example`, findings, route);
}

function collectMediaExampleFindings(route, kind, content, findings) {
  if (!content || typeof content !== "object") return;
  for (const [mediaType, media] of Object.entries(content)) {
    const location = `${route} ${kind} ${mediaType}`;
    const examples = mediaExampleValues(media);
    if (examples.length === 0) {
      findings.push({
        route,
        location,
        message: `${kind} ${mediaType} example is required`,
      });
      continue;
    }
    for (const [index, example] of examples.entries()) {
      collectUnsafeOpenAPIExampleFindings(example, `${location} example ${index + 1}`, findings, route);
    }
  }
}

function mediaExampleValues(media) {
  if (!media || typeof media !== "object") return [];
  const values = [];
  if (Object.hasOwn(media, "example") && hasNonEmptyExampleValue(media.example)) {
    values.push(media.example);
  }
  if (media.examples && typeof media.examples === "object") {
    for (const example of Object.values(media.examples)) {
      const value = example && typeof example === "object" && Object.hasOwn(example, "value") ? example.value : example;
      if (hasNonEmptyExampleValue(value)) {
        values.push(value);
      }
    }
  }
  return values;
}

function hasNonEmptyExampleValue(value) {
  if (value === null || value === undefined) return false;
  if (typeof value === "string") return value.length > 0;
  if (Array.isArray(value)) return true;
  if (typeof value === "object") return Object.keys(value).length > 0;
  return true;
}

function collectUnsafeOpenAPIExampleFindings(value, location, findings, route) {
  if (typeof value === "string") {
    for (const pattern of UNSAFE_OPENAPI_EXAMPLE_VALUE_PATTERNS) {
      if (pattern.test(value)) {
        findings.push({
          route,
          location,
          message: `${location} contains unsafe raw example value`,
        });
        return;
      }
    }
    return;
  }
  if (!value || typeof value !== "object") return;
  if (Array.isArray(value)) {
    value.forEach((item, index) => collectUnsafeOpenAPIExampleFindings(item, `${location}[${index}]`, findings, route));
    return;
  }
  for (const [key, child] of Object.entries(value)) {
    const childLocation = `${location}.${key}`;
    if (SENSITIVE_OPENAPI_EXAMPLE_KEY_PATTERN.test(key) && typeof child === "string" && !SAFE_REDACTED_EXAMPLE_VALUE_PATTERN.test(child)) {
      findings.push({
        route,
        location: childLocation,
        message: `${childLocation} contains unsafe raw example value for sensitive key ${key}`,
      });
    }
    collectUnsafeOpenAPIExampleFindings(child, childLocation, findings, route);
  }
}

function collectV2004MetadataValueFindings(route, operation) {
  const findings = [];
  if (!VALID_ZAPNA_TENANT_SOURCES.has(operation["x-zapna-tenant-source"])) {
    findings.push(metadataValueFinding(route, "x-zapna-tenant-source", operation["x-zapna-tenant-source"], "must be a registered tenant source enum"));
  }
  if (!VALID_ZAPNA_AUTH_CLASSES.has(operation["x-zapna-auth-class"])) {
    findings.push(metadataValueFinding(route, "x-zapna-auth-class", operation["x-zapna-auth-class"], "must be a registered auth class enum"));
  }
  for (const extension of ["x-zapna-capability", "x-zapna-object-auth", "x-zapna-audit-event", "x-zapna-rate-limit"]) {
    if (!isStableZapnaLiteral(operation[extension])) {
      findings.push(metadataValueFinding(route, extension, operation[extension], "must be a non-empty stable Zapna literal"));
    }
  }
  if (!isStableGeneratedClientTag(operation["x-zapna-generated-client-tag"])) {
    findings.push(metadataValueFinding(route, "x-zapna-generated-client-tag", operation["x-zapna-generated-client-tag"], "must be a non-empty stable generated-client tag"));
  }
  if (!isPackageExportName(operation["x-zapna-package-export"])) {
    findings.push(metadataValueFinding(route, "x-zapna-package-export", operation["x-zapna-package-export"], "must be a stable package export identifier"));
  }
  const errorCodes = operation["x-zapna-error-codes"];
  if (!Array.isArray(errorCodes) || errorCodes.length === 0 || errorCodes.some((code) => !isStableZapnaLiteral(code))) {
    findings.push(metadataValueFinding(route, "x-zapna-error-codes", errorCodes, "must be a non-empty array of stable problem-code literals"));
  }
  return findings;
}

function metadataValueFinding(route, extension, value, reason) {
  return { route, extension, value, message: `${route} ${extension} ${reason}.` };
}

function isStableZapnaLiteral(value) {
  return typeof value === "string" && value.trim() === value && STABLE_ZAPNA_LITERAL_PATTERN.test(value);
}

function isStableGeneratedClientTag(value) {
  return typeof value === "string" && value.trim() === value && STABLE_GENERATED_CLIENT_TAG_PATTERN.test(value);
}

function isPackageExportName(value) {
  return typeof value === "string" && value.trim() === value && PACKAGE_EXPORT_PATTERN.test(value);
}

function isValidIdempotencyScope(value) {
  return typeof value === "string" && value.trim() === value && IDEMPOTENCY_SCOPE_PATTERN.test(value);
}

function hasRequiredIdempotencyKeyParameter(operation, openapi) {
  return canonicalizeParameters(operation?.parameters, openapi).some((parameter) =>
    parameter.in === "header" &&
    parameter.name.toLowerCase() === "idempotency-key" &&
    parameter.required === true);
}

async function collectCommittedRateLimitPolicies(root) {
  const policies = [];
  const configPath = join(root, "services/core/config/api_rate_limit_policy.v1.json");
  if (await fileExists(configPath)) {
    const config = await readJson(configPath);
    for (const policy of config.policies ?? []) {
      const policyKey = typeof policy.policy_key === "string" ? policy.policy_key : policy.policyKey;
      if (typeof policyKey === "string") {
        policies.push({
          policyKey,
          policyVersion: policy.policy_version ?? policy.policyVersion,
          source: "services/core/config/api_rate_limit_policy.v1.json",
        });
      }
    }
  }

  const migrationsDir = join(root, "services/core/migrations");
  let migrations = [];
  try {
    migrations = await readdir(migrationsDir);
  } catch {
    return policies;
  }
  for (const migration of migrations.filter((name) => name.endsWith(".sql"))) {
    const sql = await readFile(join(migrationsDir, migration), "utf8");
    for (const match of sql.matchAll(/\(\s*'([^']+)'\s*,\s*\d+\s*,\s*'[^']+'\s*,\s*'(GET|POST|PUT|PATCH|DELETE)'/g)) {
      const versionMatch = /\(\s*'[^']+'\s*,\s*(\d+)\s*,/.exec(match[0]);
      policies.push({
        policyKey: match[1],
        policyVersion: versionMatch ? Number.parseInt(versionMatch[1], 10) : undefined,
        source: `services/core/migrations/${migration}`,
      });
    }
  }
  return policies;
}

function collectRateLimitPolicyVersionFindings(policies) {
  return policies
    .filter((policy) => !isValidCommittedRateLimitPolicy(policy))
    .map((policy) => ({
      policy_key: policy.policyKey,
      policy_version: policy.policyVersion ?? null,
      source: policy.source,
      message: `${policy.policyKey} must declare a positive policy_version matching its .vN suffix.`,
    }));
}

function isValidCommittedRateLimitPolicy(policy) {
  if (!isStableZapnaLiteral(policy.policyKey)) return false;
  if (!Number.isInteger(policy.policyVersion) || policy.policyVersion <= 0) return false;
  const version = rateLimitPolicyKeyVersion(policy.policyKey);
  return version !== null && version === policy.policyVersion;
}

function rateLimitPolicyKeyVersion(policyKey) {
  const match = typeof policyKey === "string" ? /\.v([1-9][0-9]*)$/.exec(policyKey) : null;
  return match ? Number.parseInt(match[1], 10) : null;
}

async function emergencyExceptionAllowed(root) {
  const evidencePath = join(root, API_VERSION_EMERGENCY_EXCEPTION_EVIDENCE_PATH);
  if (!(await fileExists(evidencePath))) {
    return { allowed: false, reason: "none" };
  }
  try {
    const evidence = await readJson(evidencePath);
    if (!isValidEmergencyExceptionEvidence(evidence)) {
      return { allowed: false, reason: "none" };
    }
    return { allowed: true, reason: "api_version_emergency_exception_evidence" };
  } catch {
    return { allowed: false, reason: "none" };
  }
}

function isValidEmergencyExceptionEvidence(evidence) {
  if (!evidence || typeof evidence !== "object" || Array.isArray(evidence)) return false;
  if (evidence.schema_version !== "api-version-emergency-exception.v1") return false;
  if (evidence.spec_id !== "V2-050") return false;
  if (!isUUID(evidence.emergency_exception_id)) return false;
  if (!nonEmptyString(evidence.incident_id)) return false;
  if (evidence.scope !== "route") return false;
  if (!isUUID(evidence.route_version_id)) return false;
  if (!nonEmptyString(evidence.reason_code)) return false;
  if (!nonEmptyString(evidence.user_impact_note)) return false;
  if (!nonEmptyString(evidence.support_note)) return false;
  if (!nonEmptyString(evidence.fallback_plan)) return false;
  if (!["open", "review_due"].includes(evidence.status)) return false;
  if (evidence.no_request_or_response_bodies !== true) return false;
  if (!isApprovedEmergencyEvidence(evidence.approvals?.api_platform_owner)) return false;
  if (!isApprovedEmergencyEvidence(evidence.approvals?.security_sre)) return false;
  return postIncidentReviewDueWithinFiveBusinessDays(evidence.created_at, evidence.post_incident_review_due_at);
}

function isApprovedEmergencyEvidence(approval) {
  return approval?.approved === true && isUUID(approval.actor_id) && isValidDateTime(approval.approved_at);
}

function postIncidentReviewDueWithinFiveBusinessDays(createdAt, dueAt) {
  if (!isValidDateTime(createdAt) || !isValidDateTime(dueAt)) return false;
  const created = new Date(createdAt);
  const due = new Date(dueAt);
  if (due < created) return false;
  return due <= addBusinessDays(created, 5);
}

function addBusinessDays(start, days) {
  const result = new Date(start);
  let added = 0;
  while (added < days) {
    result.setUTCDate(result.getUTCDate() + 1);
    const day = result.getUTCDay();
    if (day !== 0 && day !== 6) added += 1;
  }
  return result;
}

function isValidDateTime(value) {
  if (typeof value !== "string" || value.trim().length === 0) return false;
  return Number.isFinite(Date.parse(value));
}

function isUUID(value) {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

function nonEmptyString(value) {
  return typeof value === "string" && value.trim().length > 0;
}

function introducesHigherAPIMajor(baseline, current) {
  return highestAPIMajor(current) > highestAPIMajor(baseline);
}

function highestAPIMajor(openapi) {
  let highest = API_MAJOR;
  for (const path of Object.keys(openapi.paths ?? {})) {
    const match = /^\/v(\d+)\//.exec(path);
    if (match) highest = Math.max(highest, Number(match[1]));
  }
  return highest;
}

export function apiChangeTrailerCheck(root, detectedClass, breakingAllowed) {
  const changed = collectChangedAPISurfacePaths(root);
  if (changed.detection_failed) {
    return {
      code: "API-CHANGE-TRAILER",
      status: "fail",
      message: changed.message,
      owner: "Backend",
      action: "Fetch enough git history or set API_GATE_CHANGED_PATHS/API_GATE_BASE_REF for Api-Change enforcement.",
      paths: [],
      changed_paths: [],
      detected_change_class: detectedClass,
      declared_trailer: null,
      required_owner_approval: detectedClass === "breaking",
    };
  }
  if (changed.paths.length === 0) {
    return {
      code: "API-CHANGE-TRAILER",
      status: "not_applicable",
      message: "No API contract surface changes were supplied to the trailer gate.",
      owner: "Backend",
      action: "No action required.",
      paths: [],
      detected_change_class: detectedClass,
      declared_trailer: null,
      required_owner_approval: false,
    };
  }
  const trailerAudit = collectApiChangeTrailerDeclarations(root, changed);
  if (trailerAudit.detection_failed) {
    return {
      code: "API-CHANGE-TRAILER",
      status: "fail",
      message: trailerAudit.message,
      owner: "Backend",
      action: "Fetch enough git history or set API_CHANGE_TRAILER/API_GATE_COMMIT_MESSAGE for Api-Change enforcement.",
      paths: changed.paths,
      changed_paths: changed.paths,
      detected_change_class: detectedClass,
      declared_trailer: null,
      declared_trailers: [],
      required_owner_approval: detectedClass === "breaking",
    };
  }
  const trailerDeclarations = trailerAudit.declarations;
  const missing = trailerDeclarations.filter((item) => !item.declared);
  const understated = trailerDeclarations.filter((item) => item.declared && CHANGE_RANK[item.declared] < CHANGE_RANK[detectedClass]);
  const disallowedBreaking = trailerDeclarations.filter((item) => item.declared === "breaking" && !breakingAllowed);
  const declared = highestDeclaredTrailer(trailerDeclarations);
  const requiredApproval = detectedClass === "breaking";
  let status = "pass";
  let message = "API change trailer is present and accurate.";
  let action = "No action required.";
  if (missing.length > 0) {
    status = "fail";
    message = `API surface commits require Api-Change: none|patch|additive|breaking; missing on ${formatCommitList(missing)}.`;
    action = "Add an accurate Api-Change trailer.";
  } else if (understated.length > 0) {
    status = "fail";
    message = `Api-Change trailer understates detected ${detectedClass} change on ${formatCommitList(understated)}.`;
    action = "Update the Api-Change trailer or restore compatibility.";
  } else if (disallowedBreaking.length > 0) {
    status = "fail";
    message = `Api-Change: breaking requires a new API major route or approved emergency exception evidence on ${formatCommitList(disallowedBreaking)}.`;
    action = "Add the next API major route or approved api_version_emergency_exception evidence.";
  }
  return {
    code: "API-CHANGE-TRAILER",
    status,
    message,
    owner: "Backend",
    action,
    paths: changed.paths,
    changed_paths: changed.paths,
    detected_change_class: detectedClass,
    declared_trailer: declared,
    declared_trailers: trailerDeclarations.map((item) => ({
      source: item.source,
      commit: item.commit,
      declared_trailer: item.declared,
    })),
    required_owner_approval: requiredApproval,
  };
}

function collectChangedAPISurfacePaths(root) {
  const envPaths = process.env.API_GATE_CHANGED_PATHS;
  if (envPaths) {
    return { paths: envPaths.split(/\r?\n|,/).map((path) => path.trim()).filter(apiSurfacePathChanged), detection_failed: false };
  }
  const gitContext = configuredGitChangeContext();
  if (gitContext) {
    const diff = changedPathsFromGit(root, gitContext.diffRange);
    if (diff.ok) return { paths: diff.paths.filter(apiSurfacePathChanged), detection_failed: false };
  }
  if (process.env.GITHUB_ACTIONS) {
    return {
      paths: [],
      detection_failed: true,
      message: "API surface change detection failed in CI; git diff context was unavailable.",
    };
  }
  return { paths: [], detection_failed: false };
}

function configuredGitChangeContext() {
  const explicitRange = process.env.API_GATE_COMMIT_RANGE?.trim();
  if (explicitRange) {
    return { diffRange: explicitRange, logRange: explicitRange };
  }
  const base = (process.env.API_GATE_BASE_REF ?? (process.env.GITHUB_BASE_REF ? `origin/${process.env.GITHUB_BASE_REF}` : "")).trim();
  if (!base || isZeroSha(base)) return null;
  const head = (process.env.API_GATE_HEAD_REF ?? process.env.GITHUB_SHA ?? "HEAD").trim() || "HEAD";
  return { diffRange: `${base}...${head}`, logRange: `${base}..${head}` };
}

function isZeroSha(ref) {
  return /^0+$/.test(ref);
}

function changedPathsFromGit(root, range) {
  const result = spawnSync("git", ["diff", "--name-only", range], { cwd: root, encoding: "utf8" });
  if (result.status !== 0) return { ok: false, paths: [] };
  return { ok: true, paths: result.stdout.split(/\r?\n/).map((path) => path.trim()).filter(Boolean) };
}

function apiSurfacePathChanged(path) {
  return path.startsWith("services/core/") ||
    path.startsWith("packages/api-contracts/openapi/") ||
    path.startsWith("packages/api-client-ts/") ||
    path.startsWith("services/core/migrations/") ||
    path.startsWith("services/core/internal/api/") ||
    path.startsWith("services/core/internal/apiversioning/") ||
    path.startsWith("services/core/internal/db/queries/");
}

function collectApiChangeTrailerDeclarations(root, changed) {
  const text = process.env.API_CHANGE_TRAILER ?? process.env.API_GATE_COMMIT_MESSAGE ?? "";
  if (text) {
    return {
      detection_failed: false,
      declarations: [{ source: "env", commit: "env", declared: parseApiChangeTrailer(text) }],
    };
  }
  const gitContext = configuredGitChangeContext();
  if (gitContext) {
    const commits = apiSurfaceCommitsFromGit(root, gitContext.logRange, changed.paths);
    if (!commits.ok) {
      return {
        detection_failed: true,
        message: "API surface commit trailer detection failed in CI; git log context was unavailable.",
      };
    }
    if (commits.items.length === 0) {
      return {
        detection_failed: true,
        message: "API surface commit trailer detection found changed API paths but no matching commits.",
      };
    }
    return {
      detection_failed: false,
      declarations: commits.items.map((item) => ({
        source: "git-log-range",
        commit: item.sha,
        declared: parseApiChangeTrailer(item.message),
      })),
    };
  }
  const commitText = readCurrentCommitMessage(root);
  return {
    detection_failed: false,
    declarations: [{ source: "git-log-head", commit: "HEAD", declared: parseApiChangeTrailer(commitText) }],
  };
}

function apiSurfaceCommitsFromGit(root, range, paths) {
  const result = spawnSync("git", ["log", "--format=%H%x1f%B%x1e", range, "--", ...paths], { cwd: root, encoding: "utf8" });
  if (result.status !== 0) return { ok: false, items: [] };
  const items = [];
  for (const record of result.stdout.split("\x1e")) {
    if (!record.trim()) continue;
    const separator = record.indexOf("\x1f");
    if (separator === -1) continue;
    items.push({
      sha: record.slice(0, separator).trim(),
      message: record.slice(separator + 1).trim(),
    });
  }
  return { ok: true, items };
}

function parseApiChangeTrailer(commitText) {
  const match = /^Api-Change:\s*(none|patch|additive|breaking)\s*$/im.exec(commitText);
  return match?.[1] ?? null;
}

function highestDeclaredTrailer(declarations) {
  let highest = null;
  for (const item of declarations) {
    if (!item.declared) continue;
    if (!highest || CHANGE_RANK[item.declared] > CHANGE_RANK[highest]) highest = item.declared;
  }
  return highest;
}

function formatCommitList(items) {
  return items.map((item) => item.commit === "env" || item.commit === "HEAD" ? item.commit : item.commit.slice(0, 12)).join(", ");
}

function readCurrentCommitMessage(root) {
  const result = spawnSync("git", ["log", "-1", "--pretty=%B"], { cwd: root, encoding: "utf8" });
  return result.status === 0 ? result.stdout : "";
}

function inferAPIMajor(openapi) {
  const majors = new Set();
  for (const path of Object.keys(openapi.paths ?? {})) {
    const match = /^\/v(\d+)\//.exec(path);
    if (match) majors.add(Number(match[1]));
  }
  return majors.size === 1 ? [...majors][0] : API_MAJOR;
}

function check(condition, code, passMessage, failAction, paths) {
  return {
    code,
    status: condition ? "pass" : "fail",
    message: condition ? passMessage : failAction,
    owner: "Backend",
    action: condition ? "No action required." : failAction,
    paths
  };
}

function redoclyCheck(root) {
  const redoclyBin = join(root, "node_modules/@redocly/cli/bin/cli.js");
  const result = spawnSync(process.execPath, [
    redoclyBin,
    "lint",
    OPENAPI_PATH,
    "--config",
    "packages/api-contracts/redocly.yaml",
    "--format=json",
  ], {
    cwd: root,
    encoding: "utf8",
    env: {
      ...process.env,
      NO_COLOR: "1",
      REDOCLY_TELEMETRY: "off",
    },
  });
  const output = result.error?.message ?? `${result.stdout ?? ""}${result.stderr ?? ""}`.trim();
  return {
    code: "API-LINT-REDOCLY",
    status: result.status === 0 ? "pass" : "fail",
    message: result.status === 0 ? `Redocly CLI ${REDOCLY_VERSION} accepted the OpenAPI snapshot.` : summarizeToolOutput(output),
    owner: "Backend",
    action: result.status === 0 ? "No action required." : "Fix Redocly OpenAPI lint errors.",
    paths: [OPENAPI_PATH, "packages/api-contracts/redocly.yaml"],
  };
}

function formatGate(gate, checks, options = {}) {
  const summary = checks.reduce((acc, item) => {
    if (item.status === "pass") acc.passed += 1;
    if (item.status === "fail") acc.failed += 1;
    if (item.status === "warn") acc.warnings += 1;
    return acc;
  }, { passed: 0, failed: 0, warnings: 0 });
  const reportOnlyFailure = summary.failed > 0 && checks.filter((item) => item.status === "fail").every((item) => item.report_only);
  const status = summary.failed === 0 ? (checks.every((item) => item.status === "not_applicable") ? "not_applicable" : "pass") : reportOnlyFailure ? "report_only_failure" : "fail";
  const generatedAt = new Date().toISOString();
  const mode = reportOnlyFailure ? "report-only" : options.mode ?? "blocking";
  const exitCode = status === "fail" && mode !== "warning" ? 20 : 0;
  return {
    schema_version: "gate-output.v1",
    gate,
    gate_id: gate.replaceAll(":", "-"),
    status_check_name: gate.replaceAll(":", "-"),
    command: process.argv.join(" "),
    exit_code: exitCode,
    result: status === "pass" ? "passed" : status === "not_applicable" ? "not_applicable" : status === "report_only_failure" ? "report_only_failed" : "failed",
    mode,
    status,
    generated_at: generatedAt,
    started_at: generatedAt,
    ended_at: generatedAt,
    duration_ms: 0,
    commit_sha: process.env.GITHUB_SHA ?? "local-uncommitted",
    branch: process.env.GITHUB_REF_NAME ?? "local",
    ci_run_id: process.env.GITHUB_RUN_ID ?? "local",
    correlation_id: process.env.GITHUB_RUN_ID ? `github-${process.env.GITHUB_RUN_ID}-${gate}` : `local-${gate}`,
    owner: options.owner ?? checks.find((item) => item.owner)?.owner ?? "Backend",
    artifacts: options.artifacts ?? [],
    errors: checks.filter((item) => item.status === "fail").map((item) => ({ code: item.code, message: item.message, paths: item.paths ?? [] })),
    privacy_classification: options.privacy_classification ?? "internal_operational",
    owner_resolution_pending: checks.some((item) => item.owner_resolution_pending),
    summary,
    checks
  };
}

function summarizeToolOutput(output) {
  return output.replace(/\s+/g, " ").slice(0, 1000);
}

function sha256(value) {
  return `sha256:${createHash("sha256").update(value).digest("hex")}`;
}

async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

async function fileExists(path) {
  try {
    await readFile(path);
    return true;
  } catch {
    return false;
  }
}

async function writeText(path, content) {
  await mkdir(dirname(path), { recursive: true });
  await writeFile(path, content);
}

async function copyText(source, destination) {
  await writeText(destination, await readFile(source, "utf8"));
}

function stableStringify(value) {
  if (value === null || typeof value !== "object") return JSON.stringify(value);
  if (Array.isArray(value)) return `[${value.map(stableStringify).join(",")}]`;
  return `{${Object.keys(value).sort().map((key) => `${JSON.stringify(key)}:${stableStringify(value[key])}`).join(",")}}`;
}

function parseIJSON(text, label) {
  let index = 0;
  const fail = (message) => {
    throw new Error(`${label}: ${message} at byte ${index}`);
  };
  const whitespace = () => {
    while (index < text.length && /\s/.test(text[index])) index += 1;
  };
  const stringToken = () => {
    if (text[index] !== "\"") fail("expected string");
    const start = index++;
    while (index < text.length) {
      if (text[index] === "\\") {
        index += 2;
        continue;
      }
      if (text[index++] === "\"") {
        try {
          return JSON.parse(text.slice(start, index));
        } catch {
          fail("invalid string");
        }
      }
    }
    fail("unterminated string");
  };
  const value = () => {
    whitespace();
    if (text[index] === "{") {
      index += 1;
      whitespace();
      const keys = new Set();
      if (text[index] === "}") {
        index += 1;
        return;
      }
      while (index < text.length) {
        const key = stringToken();
        if (keys.has(key)) fail(`duplicate object key ${key}`);
        keys.add(key);
        whitespace();
        if (text[index++] !== ":") fail("expected colon");
        value();
        whitespace();
        if (text[index] === "}") {
          index += 1;
          return;
        }
        if (text[index++] !== ",") fail("expected comma");
        whitespace();
      }
      fail("unterminated object");
    }
    if (text[index] === "[") {
      index += 1;
      whitespace();
      if (text[index] === "]") {
        index += 1;
        return;
      }
      while (index < text.length) {
        value();
        whitespace();
        if (text[index] === "]") {
          index += 1;
          return;
        }
        if (text[index++] !== ",") fail("expected comma");
      }
      fail("unterminated array");
    }
    if (text[index] === "\"") {
      stringToken();
      return;
    }
    const match = text.slice(index).match(/^(?:-?(?:0|[1-9]\d*)(?:\.\d+)?(?:[eE][+-]?\d+)?|true|false|null)/);
    if (!match) fail("invalid value");
    index += match[0].length;
  };
  value();
  whitespace();
  if (index !== text.length) fail("trailing content");
  const parsed = JSON.parse(text);
  canonicalJSONString(parsed);
  return parsed;
}

function canonicalJSONString(value) {
  if (value === null) return "null";
  if (typeof value === "boolean") return value ? "true" : "false";
  if (typeof value === "number") {
    if (!Number.isFinite(value)) throw new Error("RFC 8785 rejects non-finite numbers");
    return JSON.stringify(value);
  }
  if (typeof value === "string") {
    assertIJSONString(value);
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) return `[${value.map(canonicalJSONString).join(",")}]`;
  if (!value || typeof value !== "object") throw new Error(`RFC 8785 rejects ${typeof value}`);
  return `{${Object.keys(value)
    .sort(compareUnicodeCodePoints)
    .map((key) => `${canonicalJSONString(key)}:${canonicalJSONString(value[key])}`)
    .join(",")}}`;
}

function assertIJSONString(value) {
  for (let index = 0; index < value.length; index += 1) {
    const code = value.charCodeAt(index);
    if (code >= 0xd800 && code <= 0xdbff) {
      const next = value.charCodeAt(index + 1);
      if (!(next >= 0xdc00 && next <= 0xdfff)) throw new Error("I-JSON rejects lone high surrogate");
      index += 1;
    } else if (code >= 0xdc00 && code <= 0xdfff) {
      throw new Error("I-JSON rejects lone low surrogate");
    }
  }
}

function compareUnicodeCodePoints(left, right) {
  const a = [...left].map((item) => item.codePointAt(0));
  const b = [...right].map((item) => item.codePointAt(0));
  for (let index = 0; index < Math.min(a.length, b.length); index += 1) {
    if (a[index] !== b[index]) return a[index] - b[index];
  }
  return a.length - b.length;
}

function escapeRegExp(value) {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

async function main() {
  const action = process.argv.find((arg) => ["lint", "generate", "check-drift", "compat"].includes(arg)) ?? "lint";
  const root = resolveRepoRoot(process.cwd());
  let checks = [];

  if (action === "generate") {
    if (!(await fileExists(join(root, SERVICE_COMPAT_BASELINE_PATH)))) {
      checks.push({
        code: "DRIFT-API-SERVICE-COMPAT-BASELINE",
        status: "fail",
        message: "Full-service OpenAPI compatibility baseline is missing.",
        owner: "Backend",
        action: "Restore the released full-service baseline before generation; ordinary generation cannot initialize or refresh it.",
        paths: [SERVICE_COMPAT_BASELINE_PATH],
      });
    } else {
      const result = spawnSync("go", ["run", "./cmd/core", "--emit-openapi", relative(join(root, "services/core"), join(root, SERVICE_OPENAPI_PATH))], {
        cwd: join(root, "services/core"),
        encoding: "utf8"
      });
      if (result.status !== 0) {
        checks.push({ code: "DRIFT-OPENAPI-EMIT", status: "fail", message: result.stderr || result.stdout, owner: "Backend", action: "Fix Go OpenAPI emission.", paths: ["services/core"] });
      } else {
        const emittedServiceDocument = await readJson(join(root, SERVICE_OPENAPI_PATH));
        const serviceDocument = projectDeferredV2024ServiceOpenAPI(emittedServiceDocument);
        await writeText(join(root, SERVICE_OPENAPI_PATH), `${stringifyGoJSON(serviceDocument)}\n`);
        const storefrontDocument = filterStorefrontOpenAPI(serviceDocument);
        await writeText(join(root, OPENAPI_PATH), `${JSON.stringify(storefrontDocument, null, 2)}\n`);
        await copyText(join(root, OPENAPI_PATH), join(root, LEGACY_OPENAPI_ALIAS_PATH));
        if (await fileExists(join(root, COMPAT_BASELINE_PATH))) {
          await copyText(join(root, COMPAT_BASELINE_PATH), join(root, LEGACY_COMPAT_ALIAS_PATH));
        }
        await writeGeneratedClient(root);
        checks.push({ code: "DRIFT-API-GENERATE", status: "pass", message: "Full service OpenAPI, visibility-filtered storefront aliases, TypeScript client, and manifest generated.", owner: "Backend", action: "No action required.", paths: [SERVICE_OPENAPI_PATH, OPENAPI_PATH, LEGACY_OPENAPI_ALIAS_PATH, GENERATED_PATH, MANIFEST_PATH] });
      }
    }
  } else if (action === "check-drift") {
    checks = await checkDrift(root);
  } else if (action === "compat") {
    checks = await checkCompatibility(root);
  } else {
    checks = await lintOpenAPI(root);
  }

  const mode = await apiGateMode(root, requestedSpec());
  const output = formatGate(`api:${action}`, checks, {
    mode,
    artifacts: specPromotionArtifact(),
  });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.exit_code === 0 ? 0 : 1;
}

function resolveRepoRoot(start) {
  let current = start;
  while (true) {
    if (existsSync(join(current, "services/core/cmd/core")) && existsSync(join(current, "package.json"))) {
      return current;
    }
    const parent = dirname(current);
    if (parent === current) {
      return start;
    }
    current = parent;
  }
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const output = formatGate("api:error", [
      { code: "DRIFT-API-GATE-ERROR", status: "fail", message: error.message, owner: "Backend", action: "Fix API gate execution.", paths: ["scripts/repo/api-gate.ts"] }
    ]);
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
