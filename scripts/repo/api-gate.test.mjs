import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { cp, mkdir, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

const apiGate = await import("./api-gate.ts");

test("generates deterministic client output and manifest hashes", async () => {
  const root = join(tmpdir(), "zapna-api-gate-test");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await mkdir(join(root, "packages/api-client-ts/src/generated"), { recursive: true });
  await writeClientPackage(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1", "x-owner": "Backend/SRE" },
      paths: {
        "/health": {
          get: {
            operationId: "getHealth",
            "x-zapna-tenant-source": "none",
            "x-zapna-auth-class": "none",
            "x-zapna-capability": "public.read",
            "x-zapna-object-auth": "none",
            "x-zapna-rate-limit": "public.read.default.v1",
            "x-zapna-audit-event": "api.base.read",
            "x-zapna-error-codes": ["system.internal"],
            "x-zapna-generated-client-tag": "system",
            "x-zapna-package-export": "getHealth",
            responses: {
              200: { content: { "application/json": { schema: { $ref: "#/components/schemas/HealthResponse" } } } },
              default: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
            },
          },
        },
      },
      components: {
        schemas: {
          HealthResponse: {
            type: "object",
            required: ["service"],
            properties: { service: { type: "string" } },
          },
          ProblemEnvelope: {
            type: "object",
            required: ["type", "title", "status", "code", "detail", "request_id", "retryable", "fields", "meta"],
            properties: {
              type: { type: "string" },
              title: { type: "string" },
              status: { type: "integer" },
              code: { type: "string" },
              detail: { type: "string" },
              request_id: { type: "string" },
              retryable: { type: "boolean" },
              fields: { type: "array", items: { type: "object" } },
              meta: { type: "object" },
            },
          },
        },
      },
    }),
  );

  const generated = await apiGate.buildGeneratedClient(root);

  assert.match(generated.clientSource, /export interface paths/);
  assert.match(generated.clientSource, /getHealth/);
  assert.equal(generated.manifest.source, "packages/api-contracts/openapi/storefront-api.v1.openapi.json");
  assert.equal(generated.manifest.generator.name, "openapi-typescript");
  assert.equal(generated.manifest.generator.version, "7.8.0");
  assert.equal(generated.manifest.package.version, "1.0.0");
  assert.equal(generated.manifest.api_major, 1);
  assert.equal(generated.manifest.output_files.length, 1);
  assert.equal(generated.manifest.operation_count, 1);
  assert.equal(generated.manifest.publication_state, "generated");
});

test("compatibility check passes unchanged operation baseline and old-client fixtures", async () => {
  const root = join(tmpdir(), "zapna-api-compat-pass");
  const snapshot = {
    openapi: "3.1.0",
    info: { title: "Zapna Core API", version: "v1", "x-owner": "Backend/SRE" },
    paths: {
      "/health": {
        get: {
          operationId: "getHealth",
          responses: { 200: { content: { "application/json": { schema: { $ref: "#/components/schemas/HealthResponse" } } } } },
        },
      },
    },
    components: { schemas: { HealthResponse: { type: "object" } } },
  };
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), JSON.stringify(snapshot));
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"), JSON.stringify(snapshot));

  const checks = await apiGate.checkCompatibility(root);

  assert.equal(checks[0].status, "pass");
  assert.equal(checks[2].status, "pass");
});

test("compatibility check blocks removed operations", async () => {
  const root = join(tmpdir(), "zapna-api-compat-fail");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: { "/health": { get: { operationId: "getHealth", responses: {} } } },
    }),
  );
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {},
    }),
  );

  const checks = await apiGate.checkCompatibility(root);

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].message, /getHealth/);
});

test("compatibility check does not allow breaking v1 changes just because v2 exists", async () => {
  const root = join(tmpdir(), "zapna-api-compat-v2-does-not-mask-v1-break");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: { "/v1/customer/profile": { get: { operationId: "getProfile", responses: {} } } },
    }),
  );
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: { "/v2/customer/profile": { get: { operationId: "getProfileV2", responses: {} } } },
    }),
  );

  const checks = await apiGate.checkCompatibility(root, "V2-050");

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].message, /getProfile/);
});

test("V2-050 compatibility check rejects env-only emergency exception for same-major breaking changes", async () => {
  const root = join(tmpdir(), "zapna-api-compat-emergency-env-bypass");
  await writeBreakingCompatibilityFixture(root);
  const previousEmergency = process.env.API_VERSION_EMERGENCY_EXCEPTION_ID;
  process.env.API_VERSION_EMERGENCY_EXCEPTION_ID = "env-only-not-evidence";
  try {
    const checks = await apiGate.checkCompatibility(root, "V2-050");

    assert.equal(checks[0].status, "fail");
    assert.notEqual(checks[0].breaking_change_allowed_by, "api_version_emergency_exception_env");
  } finally {
    restoreEnv("API_VERSION_EMERGENCY_EXCEPTION_ID", previousEmergency);
  }
});

test("V2-050 compatibility check rejects empty emergency exception evidence for same-major breaking changes", async () => {
  const root = join(tmpdir(), "zapna-api-compat-emergency-empty-evidence");
  await writeBreakingCompatibilityFixture(root);
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/api-version-emergency-exception.json"), "{}");

  const checks = await apiGate.checkCompatibility(root, "V2-050");

  assert.equal(checks[0].status, "fail");
  assert.notEqual(checks[0].breaking_change_allowed_by, "api_version_emergency_exception_evidence");
});

test("V2-050 compatibility check allows same-major breaking changes with approved emergency evidence", async () => {
  const root = join(tmpdir(), "zapna-api-compat-emergency-approved-evidence");
  await writeBreakingCompatibilityFixture(root);
  await writeApprovedEmergencyExceptionEvidence(root);

  const checks = await apiGate.checkCompatibility(root, "V2-050");

  assert.equal(checks[0].status, "pass");
  assert.equal(checks[0].breaking_change_allowed_by, "api_version_emergency_exception_evidence");
  assert.ok(checks[0].paths.includes("docs/release/production-readiness/v2-050/evidence/api-version-emergency-exception.json"));
});

test("V2-050 compatibility check ignores retired version endpoint alias only", async () => {
  const root = join(tmpdir(), "zapna-api-compat-v2-050-retired-alias");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {
        "/health": { get: { operationId: "getHealth", responses: {} } },
        "/v1/version": { get: { operationId: "getVersion", responses: {} } },
      },
    }),
  );
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {
        "/health": { get: { operationId: "getHealth", responses: {} } },
      },
    }),
  );

  const checks = await apiGate.checkCompatibility(root, "V2-050");

  assert.equal(checks[0].status, "pass");
});

test("V2-050 compatibility check exempts internal non-client response shape changes", async () => {
  const root = join(tmpdir(), "zapna-api-compat-v2-050-internal-non-client");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  const baseline = {
    openapi: "3.1.0",
    info: { title: "Zapna Core API", version: "v1" },
    paths: {
      "/metrics": {
        get: {
          operationId: "getInternalMetrics",
          "x-zapna-auth-class": "internal_network",
          responses: {
            200: { content: { "application/json": { schema: { $ref: "#/components/schemas/MetricsEnvelope" } } } },
            400: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
          },
        },
      },
      "/v1/openapi.json": {
        get: {
          operationId: "getOpenAPI",
          "x-zapna-auth-class": "internal_network",
          responses: {
            200: { content: { "application/json": { schema: { type: "object" } } } },
            400: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
          },
        },
      },
    },
    components: {
      schemas: {
        MetricsEnvelope: { type: "object", required: ["body"], properties: { body: { type: "string" } } },
        ProblemEnvelope: { type: "object" },
      },
    },
  };
  const current = structuredClone(baseline);
  current.paths["/metrics"].get.responses = {
    200: { content: { "text/plain": { schema: { type: "string" } } } },
    400: baseline.paths["/metrics"].get.responses[400],
    426: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
  };
  current.paths["/v1/openapi.json"].get.responses = {
    ...baseline.paths["/v1/openapi.json"].get.responses,
    426: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
  };
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"), JSON.stringify(baseline));
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), JSON.stringify(current));

  const checks = await apiGate.checkCompatibility(root, "V2-050");

  assert.equal(checks[0].status, "pass");
  assert(checks[0].changes.some((change) => change.path === "/metrics" && change.compatibility_exempt));
  assert(checks[0].changes.some((change) => change.path === "/v1/openapi.json" && change.compatibility_exempt));
});

test("V2-004 compatibility check exempts version metadata response shape changes", async () => {
  const root = join(tmpdir(), "zapna-api-compat-v2-004-version-metadata");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  const baseline = {
    openapi: "3.1.0",
    info: { title: "Zapna Core API", version: "v1" },
    paths: {
      "/v1/version": {
        get: {
          operationId: "getVersion",
          responses: {
            200: { content: { "application/json": { schema: { $ref: "#/components/schemas/SuccessEnvelope" } } } },
            400: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
          },
        },
      },
    },
    components: {
      schemas: {
        SuccessEnvelope: { type: "object", properties: { data: { type: "object" } } },
        VersionEnvelope: {
          type: "object",
          required: ["data"],
          properties: {
            data: {
              type: "object",
              required: ["api_version", "build_sha", "schema_version", "service", "version"],
              properties: {
                api_version: { type: "string" },
                build_sha: { type: "string" },
                schema_version: { type: "string" },
                service: { type: "string" },
                version: { type: "string" },
              },
            },
          },
        },
        ProblemEnvelope: { type: "object" },
      },
    },
  };
  const current = structuredClone(baseline);
  current.paths["/v1/version"].get.responses = {
    ...baseline.paths["/v1/version"].get.responses,
    200: { content: { "application/json": { schema: { $ref: "#/components/schemas/VersionEnvelope" } } } },
    429: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" } } } },
  };
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"), JSON.stringify(baseline));
  await writeFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), JSON.stringify(current));

  const checks = await apiGate.checkCompatibility(root, "V2-004");

  assert.equal(checks[0].status, "pass");
  assert(checks[0].changes.some((change) => change.path === "/v1/version" && change.compatibility_exempt));
  assert(checks[0].changes.some((change) => change.path === "get /v1/version response.data" && change.compatibility_exempt));
});

test("V2-026 compatibility check inherits retired version endpoint alias exemption", async () => {
  const root = join(tmpdir(), "zapna-api-compat-v2-026-retired-v2050-alias");
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {
        "/health": { get: { operationId: "getHealth", responses: {} } },
        "/v1/version": { get: { operationId: "getVersion", responses: {} } },
      },
    }),
  );
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {
        "/health": { get: { operationId: "getHealth", responses: {} } },
      },
    }),
  );

  const checks = await apiGate.checkCompatibility(root, "V2-026");

  assert.equal(checks[0].status, "pass");
});

test("V2-050 API lint allows canonical meta roots and rejects forbidden aliases", () => {
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/version-policy", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/version-policy", "V2-026"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/routes", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/api-namespaces", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/support/blocked-client", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/mobile/customer/bootstrap", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/webhooks/{provider}", "V2-004"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/webhooks/{provider}", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/webhooks/{provider}/payments", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/webhooks/razorpay/payments", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/api-versioning/routes/{route_version_id}", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/api-versioning/routes/{route_version_id}/emergency-sunset", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/api-versioning/eas-rollouts/{rollout_id}/decision", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/auth-support-recovery/{case_id}/risk-unlock", "V2-026"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/auth/step-up/challenges/{challenge_id}/verify", "V2-026"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/api-namespaces", "V2-004"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/routes", "V2-004"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/support/blocked-client", "V2-004"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/version-policy", "V2-004"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/web-build", "V2-004"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/op/orders", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/version", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/platform/config", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/operator/orders", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/webhooks/{provider}/{event_family}", "V2-050"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", "V2-032"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/support/source-truth/diagnostics/{store_id}/{outlet_id}", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/categories", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/stock-sheets", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/imports/parse-runs", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/imports/parse-runs/{parse_run_id}", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/imports/parse-runs/{parse_run_id}/rows", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/imports/parse-runs/{parse_run_id}/publish", "V2-024"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/categories", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/listings", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/listings/{listing_id}", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/catalog/publish", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/catalog/listings/{listing_id}/snapshot", "V2-024"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/catalog/publish/debug", "V2-024"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/catalog/listings/{listing_id}/snapshot/debug", "V2-024"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/search/projections", "V2-024"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/support/source-truth/diagnostics/{store_id}", "V2-032"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/support/source-truth/export/{store_id}/{outlet_id}", "V2-032"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/source-truth/guardrails/check", "V2-032"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/source-truth/guardrails/check/debug", "V2-032"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/source-truth/events", "V2-032"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/auth-support-recovery/{case}/risk-unlock", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/auth-support-recovery/{case_id}/risk-unlock/", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/auth-support-recovery/{case_id}/risk-unlock/approve", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/admin/auth-support/{case_id}/risk-unlock", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/auth/step-up/challenges/{id}/verify", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/auth/step-up/challenges/{challenge_id}/verify/", "V2-026"), false);
  assert.equal(apiGate.isAllowedAPIPath("/v1/auth/step-up/challenges/{challenge_id}/verify/complete", "V2-026"), false);
});

test("V2-029 API gate dispatches to its canonical upload and shared internal roots", async () => {
  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/stock-sheets", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/fresh-produce-sheets", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/product-images", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/{upload_id}/finalize", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/uploads/{upload_id}/ready-for-parse", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/uploads/{upload_id}/ready-image", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/uploads/variant-origin/{variant_ref}", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/internal/uploads/variant-authorize/{variant_ref}", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog/categories", "V2-029"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/operator/catalog/listings/{listing_id}/visibility", "V2-029"), true);

  assert.equal(apiGate.isAllowedAPIPath("/v1/uploads/stock-sheets", "V2-004"), false);
  for (const path of [
    "/v1/upload/stock-sheets",
    "/v1/uploadsx/stock-sheets",
    "/v1/internality/uploads/{upload_id}/ready-for-parse",
    "/v1/inventory/uploads",
    "/v1/public/catalog",
    "/v1/system/jobs",
    "/v1/version",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(path, "V2-029"), false, path);
  }

  const originalArgv = [...process.argv];
  try {
    process.argv.push("--spec", "V2-029");
    const root = join(tmpdir(), `zapna-api-lint-v2-029-route-root-${process.pid}-${Date.now()}`);
    await writeLintFixture(root, {
      method: "post",
      path: "/v1/uploads/stock-sheets",
      operation: {
        ...validLintOperation(),
        operationId: "createStockSheetUpload",
        "x-zapna-package-export": "createStockSheetUpload",
      },
    });

    const checks = await apiGate.lintOpenAPI(root);
    const routeRoot = checks.find((check) => check.code === "API-LINT-V2-029-ROUTE-ROOT");
    assert.equal(routeRoot?.status, "pass");
    assert.equal(checks.some((check) => check.code === "API-LINT-V2-004-ROUTE-ROOT"), false);
  } finally {
    process.argv.splice(0, process.argv.length, ...originalArgv);
  }
});

test("V2-033 API gate uses current route roots and bounds parser staging routes", () => {
  for (const path of [
    "/v1/imports/parse-runs",
    "/v1/imports/parse-runs/{parse_run_id}",
    "/v1/imports/parse-runs/{parse_run_id}/rows",
    "/v1/internal/imports/parse-runs/{parse_run_id}/sample",
    "/v1/internal/imports/parse-runs/{parse_run_id}/handoff",
    "/v1/catalog/categories",
    "/v1/uploads/stock-sheets",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(path, "V2-033"), true, path);
  }
  assert.equal(apiGate.isAllowedAPIPath("/v1/imports/parse-runs", "V2-004"), false);
  for (const path of [
    "/v1/imports",
    "/v1/imports/parse-runs/{id}",
    "/v1/imports/parse-runs/{parse_run_id}/publish",
    "/v1/imports/erp-runs",
    "/v1/version",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(path, "V2-033"), false, path);
  }
});

test("current API lint modes allow the frozen V2-050 operator-import route roots", () => {
  for (const path of [
    "/v1/mapping/runs",
    "/v1/mapping/runs/{mapping_run_id}",
    "/v1/mapping/runs/{mapping_run_id}/suggestions",
    "/v1/mapping/runs/{mapping_run_id}/profiles",
    "/v1/mapping/suggestions/{suggestion_id}/decision",
    "/v1/mapping/profiles/{mapping_profile_id}/activate",
    "/v1/mapping/profiles/{mapping_profile_id}/revoke",
    "/v1/catalog-import/runs",
    "/v1/catalog-import/runs/{import_run_id}",
    "/v1/catalog-import/runs/{import_run_id}/validate",
    "/v1/catalog-import/runs/{import_run_id}/preview",
    "/v1/catalog-import/rows/{decision_id}",
    "/v1/catalog-import/rows/{decision_id}/identity-binding",
    "/v1/catalog-import/runs/{import_run_id}/approve",
    "/v1/catalog-import/runs/{import_run_id}/apply",
    "/v1/catalog-import/runs/{import_run_id}/repair",
    "/v1/operator/commercial-configuration",
    "/v1/operator/commercial-configuration/activations",
    "/v1/operator/imports/{import_run_id}/published-confirmation",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(path, "V2-050"), true, path);
  }
  for (const spec of ["V2-024", "V2-026", "V2-029", "V2-033", "V2-050"]) {
    for (const path of [
      "/v1/mapping/runs",
      "/v1/mapping/runs/{mapping_run_id}/suggestions",
      "/v1/catalog-import/runs",
      "/v1/catalog-import/runs/{import_run_id}/preview",
    ]) {
      assert.equal(apiGate.isAllowedAPIPath(path, spec), true, `${spec}: ${path}`);
    }
  }
  assert.equal(apiGate.isAllowedAPIPath("/v1/catalog-import/runs", "V2-004"), false);
  for (const path of [
    "/v1/mapping/runs/{id}/publish",
    "/v1/catalog-import/runs/{import_run_id}/unknown",
    "/v1/catalog-import/rows/{decision_id}/identity-binding/extra",
    "/v1/operator/imports/{import_run_id}/published-confirmation/debug",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(path, "V2-050"), false, path);
  }
});

test("V2-050 API gate binds operator-import idempotency scopes to exact routes", async () => {
  const makeOperation = (scope) => ({
    ...validLintOperation(),
    operationId: "createMappingRun",
    "x-zapna-package-export": "createMappingRun",
    "x-zapna-idempotency-scope": scope,
  });
  for (const [scope, expected] of [
    ["v2-035.mapping.run.create.v1", "pass"],
    ["v2-035.mapping.suggestion.decision.v1", "fail"],
    ["foreign.route.v1", "fail"],
    ["catalog_import.create", "fail"],
    [undefined, "fail"],
  ]) {
    const root = join(tmpdir(), `zapna-api-lint-v2-050-scope-${process.pid}-${Date.now()}-${String(scope).replaceAll(/[^a-z0-9]+/gi, "-")}`);
    await writeLintFixture(root, {
      method: "post",
      path: "/v1/mapping/runs",
      operation: makeOperation(scope),
    });
    const checks = await apiGate.lintOpenAPI(root, "V2-050");
    assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY")?.status, expected, scope);
  }
});

test("consumer spec API gates reuse only the exact V2-050 operator-import idempotency scope", async () => {
  const operation = {
    ...validLintOperation(),
    operationId: "createMappingRun",
    "x-zapna-package-export": "createMappingRun",
    "x-zapna-idempotency-scope": "v2-035.mapping.run.create.v1",
  };
  const root = join(tmpdir(), `zapna-api-lint-operator-import-consumers-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/mapping/runs",
    operation,
  });

  for (const spec of ["V2-024", "V2-026", "V2-029", "V2-033"]) {
    const checks = await apiGate.lintOpenAPI(root, spec);
    assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY")?.status, "pass", spec);
  }

  operation["x-zapna-idempotency-scope"] = "v2-035.mapping.run.unknown.v1";
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/mapping/runs",
    operation,
  });
  for (const spec of ["V2-024", "V2-026", "V2-029", "V2-033"]) {
    const checks = await apiGate.lintOpenAPI(root, spec);
    assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY")?.status, "fail", spec);
  }
});

test("V2-033 API gate rejects status, scope, scalar, enum, and example drift", async (t) => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-033-contract-mutations");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const storefrontPath = join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json");
  const authority = await apiGate.loadV2033RequiredResponseAuthority(process.cwd());
  const currentContract = apiGate.createV2033ImportKindCandidate(authority.projection);
  const serviceSource = currentContract.service;
  const storefrontSource = currentContract.storefront;
  await writeFile(servicePath, JSON.stringify(serviceSource));
  await writeFile(storefrontPath, JSON.stringify(storefrontSource));
  const candidate = {
    service: serviceSource,
    storefront: storefrontSource,
  };
  const baseline = candidate.service;
  const storefront = candidate.storefront;
  const generatedPath = join(root, "packages/api-client-ts/src/generated/core.ts");
  const generated = await apiGate.buildGeneratedClient(root);
  await writeFile(generatedPath, generated.clientSource);
  const generatedBaseline = await readFile(generatedPath, "utf8");
  const publicRoutes = [
    ["post", "/v1/imports/parse-runs"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}"],
    ["get", "/v1/imports/parse-runs/{parse_run_id}/rows"],
  ];
  const internalRoutes = [
    ["get", "/v1/internal/imports/parse-runs/{parse_run_id}/sample"],
    ["get", "/v1/internal/imports/parse-runs/{parse_run_id}/handoff"],
  ];
  const baselineChecks = await apiGate.collectV2033ImportParserContractChecks(root, storefront);
  assert.equal(baselineChecks[0].status, "pass", baselineChecks[0].message);
  await t.test("unrelated mapping response import_kind is outside the parser closure", async () => {
    const service = structuredClone(baseline);
    service.components.schemas.MappingRunResponse = {
      type: "object",
      properties: {
        import_kind: { type: "string", enum: ["stock_sheet", "fresh_produce_sheet"] },
      },
    };
    await writeFile(servicePath, JSON.stringify(service));
    const checks = await apiGate.collectV2033ImportParserContractChecks(root, storefront);
    assert.equal(checks[0].status, "pass", checks[0].message);
  });
  const cases = [
    {
      name: "202 success",
      mutate(service) {
        const responses = service.paths["/v1/imports/parse-runs"].post.responses;
        responses["202"] = responses["201"];
        delete responses["201"];
      },
    },
    ...publicRoutes.flatMap(([method, path]) =>
      ["X-Zapna-Store-ID", "X-Zapna-Outlet-ID"].map((header) => ({
        name: `${path} missing ${header}`,
        mutate(service) {
          removeOperationHeader(service.paths[path][method], header);
        },
      }))),
    ...internalRoutes.flatMap(([method, path]) =>
      ["X-Zapna-Tenant-ID", "X-Zapna-Store-ID", "X-Zapna-Outlet-ID"].map((header) => ({
        name: `${path} missing ${header}`,
        mutate(service) {
          removeOperationHeader(service.paths[path][method], header);
        },
      }))),
    {
      name: "open UUID",
      mutate(service) {
        const schema = mutableSchemaProperty(service, "CreateImportParseRunRequest", "upload_id");
        delete schema.pattern;
        delete schema.format;
      },
    },
    {
      name: "open checksum",
      mutate(service) {
        delete mutableSchemaProperty(service, "ImportParseRunSummary", "upload_sha256").pattern;
      },
    },
    {
      name: "open parser state",
      mutate(service) {
        delete mutableSchemaProperty(service, "ImportParseRunSummary", "state").enum;
      },
    },
    {
      name: "open source format",
      mutate(service) {
        delete mutableSchemaProperty(service, "ImportParseRunSummary", "source_format").enum;
      },
    },
    {
      name: "missing closed enum mode",
      mutate(service) {
        delete mutableSchemaProperty(service, "ImportParseRunSummary", "source_format")["x-zapna-enum-mode"];
      },
    },
    {
      name: "open row state",
      mutate(service) {
        delete mutableSchemaProperty(service, "ImportParseRunRow", "row_state").enum;
      },
    },
    {
      name: "invalid request example",
      mutate(service) {
        service.paths["/v1/imports/parse-runs"].post.requestBody.content["application/json"].example.upload_id = "example";
      },
    },
    {
      name: "invalid response example",
      mutate(service) {
        service.paths["/v1/imports/parse-runs"].post.responses["201"].content["application/json"].example.data.parse_run_id = "example";
      },
    },
    {
      name: "invalid route-record example",
      mutate(service) {
        service.paths["/v1/imports/parse-runs"].post["x-zapna-example"].parse_run_id = "example";
      },
    },
    {
      name: "missing required route-record example field",
      mutate(service) {
        delete service.paths["/v1/imports/parse-runs/{parse_run_id}"].get["x-zapna-example"].created_at;
      },
    },
    {
      name: "response envelope data schema drift",
      mutate(service) {
        service.components.schemas.CreateImportParseRunEnvelope.properties.data.$ref =
          "#/components/schemas/ImportParseRunSample";
      },
    },
    {
      name: "response envelope missing data schema",
      mutate(service) {
        delete service.components.schemas.CreateImportParseRunEnvelope.properties.data;
      },
    },
    {
      name: "response envelope unresolvable data schema",
      mutate(service) {
        service.components.schemas.CreateImportParseRunEnvelope.properties.data.$ref =
          "#/components/schemas/MissingImportParseRunData";
      },
    },
    {
      name: "response envelope data is not required",
      mutate(service) {
        const envelope = service.components.schemas.CreateImportParseRunEnvelope;
        envelope.required = envelope.required.filter((field) => field !== "data");
      },
    },
    {
      name: "missing import kind",
      mutate(service) {
        delete service.components.schemas.ImportParseRunCreated.properties.import_kind;
        service.components.schemas.ImportParseRunCreated.required =
          service.components.schemas.ImportParseRunCreated.required.filter((field) => field !== "import_kind");
      },
    },
    {
      name: "string-only import kind",
      mutate(service) {
        service.components.schemas.ImportParseRunSummary.properties.import_kind = { type: "string" };
      },
    },
    {
      name: "unknown image import kind",
      mutate(service) {
        service.components.schemas.ImportParseRunRowsData.properties.import_kind.enum.push("product_image");
      },
    },
    {
      name: "request import kind",
      mutate(service) {
        const request = service.components.schemas.CreateImportParseRunRequest;
        request.properties.import_kind = { type: "string", enum: ["stock_sheet", "fresh_produce_sheet"] };
        request.required.push("import_kind");
      },
    },
    {
      name: "row import kind",
      mutate(service) {
        service.components.schemas.ImportParseRunRow.properties.import_kind = { type: "string" };
      },
    },
    {
      name: "cursor import kind",
      mutate(service) {
        service.paths["/v1/imports/parse-runs/{parse_run_id}/rows"].get.parameters.push({
          name: "import_kind",
          in: "query",
          required: false,
          schema: { type: "string" },
        });
      },
    },
    {
      name: "storefront import kind mismatch",
      mutate(_service, publicDocument) {
        delete publicDocument.components.schemas.ImportParseRunSummary.properties.import_kind;
        publicDocument.components.schemas.ImportParseRunSummary.required =
          publicDocument.components.schemas.ImportParseRunSummary.required.filter((field) => field !== "import_kind");
      },
    },
    {
      name: "stale generated client",
      mutateClient(client) {
        return client.replaceAll(/^\s*import_kind: "stock_sheet" \| "fresh_produce_sheet";\r?\n/gm, "");
      },
    },
  ];

  for (const testCase of cases) {
    await t.test(testCase.name, async () => {
      const service = structuredClone(baseline);
      const publicDocument = structuredClone(storefront);
      testCase.mutate?.(service, publicDocument);
      await writeFile(servicePath, JSON.stringify(service));
      await writeFile(generatedPath, testCase.mutateClient?.(generatedBaseline) ?? generatedBaseline);
      const checks = await apiGate.collectV2033ImportParserContractChecks(root, publicDocument);
      assert.equal(checks[0].status, "fail");
      if (testCase.name === "request import kind" || testCase.name === "row import kind") {
        assert.match(checks[0].message, /import_kind/);
      }
    });
  }
});

test("V2-029 storefront filter fails contradictory visibility and prunes internal reachability", () => {
  const service = {
    openapi: "3.1.0",
    info: { title: "test", version: "1" },
    paths: {
      "/v1/uploads/{upload_id}": {
        get: {
          operationId: "getUploadMetadata",
          "x-zapna-auth-class": "bearer",
          "x-zapna-auth-audience": "tenant_or_support",
          "x-zapna-internal": false,
          "x-zapna-hidden": false,
          security: [{ BearerAuth: [] }],
          responses: { 200: { content: { "application/json": { schema: { $ref: "#/components/schemas/PublicUpload" } } } } },
        },
      },
      "/v1/internal/uploads/{upload_id}/ready-image": {
        get: {
          operationId: "getUploadReadyImage",
          "x-zapna-auth-class": "service_token",
          "x-zapna-auth-audience": "internal",
          "x-zapna-internal": true,
          "x-zapna-hidden": true,
          security: [{ ServiceTokenAuth: [] }],
          responses: { 200: { content: { "application/json": { schema: { $ref: "#/components/schemas/InternalUpload" } } } } },
        },
      },
      "/v1/internal/contradiction": {
        get: {
          operationId: "badVisibility",
          "x-zapna-auth-class": "service_token",
          "x-zapna-auth-audience": "internal",
          "x-zapna-internal": false,
          "x-zapna-hidden": true,
          responses: {},
        },
      },
    },
    components: {
      schemas: { PublicUpload: { type: "object" }, InternalUpload: { type: "object" }, Unused: { type: "object" } },
      securitySchemes: { BearerAuth: { type: "http", scheme: "bearer" }, ServiceTokenAuth: { type: "http", scheme: "bearer" } },
    },
  };

  assert.throws(() => apiGate.filterStorefrontOpenAPI(service), /visibility matrix is inconsistent/);
  delete service.paths["/v1/internal/contradiction"];
  const storefront = apiGate.filterStorefrontOpenAPI(service);

  assert.deepEqual(Object.keys(storefront.paths), ["/v1/uploads/{upload_id}"]);
  assert.deepEqual(Object.keys(storefront.components.schemas), ["PublicUpload"]);
  assert.deepEqual(Object.keys(storefront.components.securitySchemes), ["BearerAuth"]);
});

test("V2-050 service projection withholds only the deferred V2-024 publish header", () => {
  const service = {
    paths: {
      "/v1/internal/catalog/publish": {
        post: {
          parameters: [
            { in: "header", name: "Idempotency-Key", required: true },
            { in: "header", name: "X-Internal-API-Version", required: true, enum: ["1"] },
            { in: "query", name: "dry_run", required: false },
          ],
          requestBody: { required: true, content: { "application/json": { schema: { $ref: "#/components/schemas/PublishRequest" } } } },
        },
      },
      "/v1/internal/other": {
        post: {
          parameters: [{ in: "header", name: "X-Internal-API-Version", required: true }],
        },
      },
    },
    components: { schemas: { PublishRequest: { type: "object", properties: { expected_version: { type: "integer" } } } } },
  };

  const projected = apiGate.projectDeferredV2024ServiceOpenAPI(service);

  assert.deepEqual(projected.paths["/v1/internal/catalog/publish"].post.parameters, [
    { in: "header", name: "Idempotency-Key", required: true },
    { in: "query", name: "dry_run", required: false },
  ]);
  assert.deepEqual(projected.paths["/v1/internal/catalog/publish"].post.requestBody, service.paths["/v1/internal/catalog/publish"].post.requestBody);
  assert.deepEqual(projected.paths["/v1/internal/other"].post.parameters, service.paths["/v1/internal/other"].post.parameters);
  assert.equal(service.paths["/v1/internal/catalog/publish"].post.parameters.some((parameter) => parameter.name === "X-Internal-API-Version"), true);
});

test("Go-compatible service JSON preserves HTML-safe string escapes", () => {
  const value = {
    safeRef: "#/components/schemas/<id>&related>",
    separators: `${String.fromCharCode(0x2028)}${String.fromCharCode(0x2029)}`,
  };
  const serialized = apiGate.stringifyGoJSON(value);

  assert.match(serialized, /\\u003c/);
  assert.match(serialized, /\\u003e/);
  assert.match(serialized, /\\u0026/);
  assert.match(serialized, /\\u2028/);
  assert.match(serialized, /\\u2029/);
  assert.deepEqual(JSON.parse(serialized), value);
});

test("V2-029 final upload contract gate reconciles service storefront and generated boundaries", async () => {
  const repoRoot = process.cwd();
  const storefront = JSON.parse(await readFile(join(repoRoot, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));
  const checks = await apiGate.collectV2029UploadContractChecks(repoRoot, storefront);

  assert.deepEqual(checks.map((check) => check.code), [
    "DRIFT-API-V2-029-RELEASED-MIGRATION-IMMUTABLE",
    "API-LINT-V2-029-ROUTES",
    "API-LINT-V2-029-PROBLEMS",
    "API-LINT-V2-029-SAFE-SCHEMAS",
    "API-LINT-V2-029-SUPPORT-BOUNDARY",
    "API-LINT-V2-029-CLIENT-BOUNDARY",
  ]);
  assert.deepEqual(checks.filter((check) => check.status !== "pass"), []);
});

test("V2-029 fresh-produce contract stays exact across artifacts, client, manifest, and DB route row", async () => {
  const repoRoot = process.cwd();
  const service = JSON.parse(await readFile(join(repoRoot, "packages/api-contracts/openapi/core-service.v1.openapi.json"), "utf8"));
  const storefrontText = await readFile(join(repoRoot, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8");
  const storefront = JSON.parse(storefrontText);
  const legacyAlias = await readFile(join(repoRoot, "packages/api-contracts/openapi/core.v1.json"), "utf8");
  const generatedClient = await readFile(join(repoRoot, "packages/api-client-ts/src/generated/core.ts"), "utf8");
  const manifest = JSON.parse(await readFile(join(repoRoot, "packages/api-client-ts/openapi-client-manifest.json"), "utf8"));
  const freshPath = "/v1/uploads/fresh-produce-sheets";
  const operation = service.paths?.[freshPath]?.post;
  const serviceUploadOperations = Object.entries(service.paths)
    .filter(([path]) => path.startsWith("/v1/uploads") || path.startsWith("/v1/internal/uploads"))
    .flatMap(([path, item]) => Object.keys(item).filter((method) => ["get", "post", "put", "patch", "delete"].includes(method)).map((method) => ({ path, method })));
  const storefrontUploadOperations = Object.entries(storefront.paths)
    .filter(([path]) => path.startsWith("/v1/uploads") || path.startsWith("/v1/internal/uploads"))
    .flatMap(([path, item]) => Object.keys(item).filter((method) => ["get", "post", "put", "patch", "delete"].includes(method)).map((method) => ({ path, method })));

  assert.equal(operation?.operationId, "createFreshProduceSheetUpload");
  assert.equal(operation?.["x-zapna-idempotency-scope"], "upload.create.fresh_produce_sheet.v1");
  assert.equal(operation?.["x-zapna-idempotency-strategy"], "resource_refresh");
  assert.equal(operation?.["x-zapna-upload-guard"], "uploads.fresh_produce_sheet.enabled");
  assert.equal(operation?.requestBody?.content?.["application/json"]?.schema?.$ref, "#/components/schemas/CreateFreshProduceSheetUploadRequest");
  assert.equal(operation?.responses?.["201"]?.content?.["application/json"]?.schema?.$ref, "#/components/schemas/CreateUploadEnvelope");
  assert.equal(serviceUploadOperations.filter(({ path }) => !path.includes("/variant-")).length, 8);
  assert.equal(serviceUploadOperations.filter(({ path }) => path.includes("/variant-")).length, 2);
  assert.equal(storefrontUploadOperations.length, 6);
  assert.ok(storefront.paths?.[freshPath]?.post);
  assert.match(generatedClient, /createFreshProduceSheetUpload/);
  assert.equal(legacyAlias, storefrontText);
  assert.equal(manifest.source, "packages/api-contracts/openapi/storefront-api.v1.openapi.json");
  assert.equal(manifest.source_sha256, `sha256:${createHash("sha256").update(storefrontText).digest("hex")}`);

  const freshRequest = service.components.schemas.CreateFreshProduceSheetUploadRequest;
  assert.deepEqual(freshRequest.properties.content_type.enum, [
    "text/csv",
    "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
  ]);
  assert.equal(freshRequest.properties.content_type["x-zapna-enum-mode"], "closed");
  assert.equal(freshRequest.properties.size_bytes.minimum, 1);
  assert.equal(freshRequest.properties.size_bytes.maximum, 15 * 1024 * 1024);
  assert.deepEqual(freshRequest.required.toSorted(), ["content_type", "original_filename", "sha256", "size_bytes"]);
  assert.deepEqual(
    Object.keys(freshRequest.properties).filter((field) => field !== "$schema").toSorted(),
    ["content_type", "original_filename", "sha256", "size_bytes"],
  );
  assert.deepEqual(service.components.schemas.SafeMetadata.properties.kind.enum, [
    "stock_sheet",
    "fresh_produce_sheet",
    "product_image",
  ]);
  assert.deepEqual(service.components.schemas.StockSheetReadiness.properties.kind.enum, [
    "stock_sheet",
    "fresh_produce_sheet",
  ]);

  const migration = await readFile(
    join(repoRoot, "services/core/migrations/202607260030_v2_029_fresh_produce_route_registry.sql"),
    "utf8",
  );
  assert.match(migration, /000000029210[\s\S]*\/v1\/uploads\/fresh-produce-sheets[\s\S]*'POST'/);
});

test("V2-029 keeps released route migrations immutable and deprecates the unused authorize-only route additively", async () => {
  const repoRoot = process.cwd();
  const releasedPath = join(repoRoot, "services/core/migrations/202607100032_v2_029_internal_route_registry.sql");
  const released = await readFile(releasedPath);
  assert.equal(createHash("sha256").update(released).digest("hex"), "39cbbe8cc8624774366d5d0ad0632b280f588bd52cc55cedfa19968fed410860");
  assert.doesNotMatch(released.toString("utf8"), /00000002920[89]|variant-(?:origin|authorize)/);

  const additivePath = join(repoRoot, "services/core/migrations/202607140029_v2_029_internal_route_registry.sql");
  const additive = await readFile(additivePath, "utf8");
  assert.match(additive, /000000029208[\s\S]*variant-origin/);
  assert.match(additive, /000000029209[\s\S]*variant-authorize/);
  assert.doesNotMatch(additive, /CREATE\s+(?:OR\s+REPLACE\s+)?VIEW|ready-for-parse|ready-image/i);

  const retirementPath = join(repoRoot, "services/core/migrations/202607180029_v2_029_internal_route_registry.sql");
  const retirement = await readFile(retirementPath, "utf8");
  assert.match(retirement, /status = 'deprecated'/);
  assert.match(retirement, /route_version_id = '00000000-0000-0000-0000-000000029209'/);
  assert.match(retirement, /deprecated_at[\s\S]*2026-07-18/);
  assert.match(retirement, /replacement_route[\s\S]*variant-origin/);
  assert.doesNotMatch(retirement, /status = '(?:sunset|archived)'/);
  assert.doesNotMatch(retirement, /\bDELETE\b/i);
});

test("V2-029 API gate rejects released migration drift and scans the additive final route state", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-released-migration");
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));
  const releasedPath = join(root, "services/core/migrations/202607100032_v2_029_internal_route_registry.sql");
  let checks = await apiGate.collectV2029UploadContractChecks(root, storefront);
  assert.equal(checks.find((check) => check.code === "DRIFT-API-V2-029-RELEASED-MIGRATION-IMMUTABLE")?.status, "pass");

  await writeFile(releasedPath, `${await readFile(releasedPath, "utf8")}\n-- forbidden released migration drift\n`);
  checks = await apiGate.collectV2029UploadContractChecks(root, storefront);
  assert.equal(checks.find((check) => check.code === "DRIFT-API-V2-029-RELEASED-MIGRATION-IMMUTABLE")?.status, "fail");

  await rm(join(root, "services/core/migrations/202607140029_v2_029_internal_route_registry.sql"));
  checks = await apiGate.collectV2029UploadContractChecks(root, storefront);
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-CLIENT-BOUNDARY")?.status, "fail");
});

test("V2-029 API gate rejects fresh operation, enum, client, manifest, or DB route parity drift", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-fresh-parity");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  service.paths["/v1/uploads/fresh-produce-sheets"].post["x-zapna-idempotency-strategy"] = "stored_response";
  service.paths["/v1/uploads/fresh-produce-sheets"].post["x-zapna-upload-guard"] = "uploads.stock_sheet.enabled";
  service.components.schemas.SafeMetadata.properties.kind.enum.push("generic_file");
  service.components.schemas.CreateFreshProduceSheetUploadRequest.properties.content_type.enum.push("image/png");
  await writeFile(servicePath, JSON.stringify(service));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));
  const generatedPath = join(root, "packages/api-client-ts/src/generated/core.ts");
  await writeFile(generatedPath, (await readFile(generatedPath, "utf8")).replaceAll("createFreshProduceSheetUpload", "missingFreshProduceOperation"));
  const manifestPath = join(root, "packages/api-client-ts/openapi-client-manifest.json");
  const manifest = JSON.parse(await readFile(manifestPath, "utf8"));
  manifest.source_sha256 = "sha256:ffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff";
  await writeFile(manifestPath, JSON.stringify(manifest));
  await rm(join(root, "services/core/migrations/202607260030_v2_029_fresh_produce_route_registry.sql"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-ROUTES")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SAFE-SCHEMAS")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-CLIENT-BOUNDARY")?.status, "fail");
});

test("V2-029 full runtime keeps the deprecated private compatibility route out of storefront clients", async () => {
  const repoRoot = process.cwd();
  const service = JSON.parse(await readFile(join(repoRoot, "packages/api-contracts/openapi/core-service.v1.openapi.json"), "utf8"));
  const storefront = JSON.parse(await readFile(join(repoRoot, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));
  const generatedClient = await readFile(join(repoRoot, "packages/api-client-ts/src/generated/core.ts"), "utf8");
  const originPath = "/v1/internal/uploads/variant-origin/{variant_ref}";
  const authorizePath = "/v1/internal/uploads/variant-authorize/{variant_ref}";
  assert.ok(service.paths?.[originPath]?.get, `full runtime missing ${originPath}`);
  assert.equal(storefront.paths?.[originPath], undefined, `storefront exposed ${originPath}`);
  assert.ok(service.paths?.[authorizePath]?.get, `full runtime missing deprecated ${authorizePath}`);
  assert.equal(storefront.paths?.[authorizePath], undefined, `storefront exposed ${authorizePath}`);
  assert.doesNotMatch(generatedClient, /getUploadVariantOrigin|authorizeUploadVariantOrigin|variant-(?:origin|authorize)/);
});

test("V2-029 contract gate rejects reachable private fields and misplaced support or transfer inputs", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-private-surface");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  service.components.schemas.SafeMetadata.properties.storage_reference = { type: "string" };
  service.paths["/v1/uploads/stock-sheets"].post.parameters.push({
    name: "X-Zapna-Support-Case-ID",
    in: "query",
    required: false,
    schema: { type: "string", format: "uuid" },
  });
  service.paths["/v1/uploads/{upload_id}/finalize"].post.parameters.push({
    name: "signed_url",
    in: "query",
    required: false,
    schema: { type: "string", format: "uri" },
  });
  service.paths["/v1/uploads/{upload_id}/finalize"].post["x-zapna-example"] = {
    signed_url: "https://signed.invalid/secret",
    support_case_id: "11111111-1111-4111-8111-111111111111",
  };
  await writeFile(servicePath, JSON.stringify(service));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SAFE-SCHEMAS")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SUPPORT-BOUNDARY")?.status, "fail");
});

test("V2-029 contract gate rejects every private provider, scanner, KMS, version, and row field class", async (t) => {
  const cases = [
    {
      name: "provider metadata",
      field: "provider_version",
      mutate(service) {
        service.components.schemas.SafeMetadata.properties.provider_version = { type: "string" };
      },
    },
    {
      name: "provider version authority",
      field: "version_id",
      mutate(service) {
        service.components.schemas.StockSheetReadiness.properties.version_id = { type: "string" };
      },
    },
    {
      name: "KMS error detail",
      field: "kms_key_id",
      mutate(service) {
        service.components.schemas.ProblemEnvelope.properties.kms_key_id = { type: "string" };
      },
    },
    {
      name: "scanner example output",
      field: "scanner_output",
      mutate(service) {
        service.paths["/v1/uploads/{upload_id}"].get["x-zapna-example"] = { scanner_output: "private" };
      },
    },
    {
      name: "generated client rows",
      field: "rows",
      mutate(service) {
        service.components.schemas.CreateUploadEnvelope.properties.rows = {
          type: "array",
          items: { type: "object" },
        };
      },
    },
    {
      name: "immediate create object key",
      field: "object_key",
      mutate(service) {
        service.components.schemas.CreateUploadEnvelope.properties.object_key = { type: "string" };
      },
    },
    {
      name: "immediate create bucket",
      field: "bucket",
      mutate(service) {
        service.components.schemas.CreateUploadEnvelope.properties.bucket = { type: "string" };
      },
    },
  ];

  for (const testCase of cases) {
    await t.test(testCase.name, async () => {
      const root = await createV2029ContractFixtureRoot(`zapna-v2-029-private-${testCase.field}`);
      const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
      const service = JSON.parse(await readFile(servicePath, "utf8"));
      testCase.mutate(service);
      await writeFile(servicePath, JSON.stringify(service));
      const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

      const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);
      const safeSchemas = checks.find((check) => check.code === "API-LINT-V2-029-SAFE-SCHEMAS");
      assert.equal(safeSchemas?.status, "fail");
      assert.match(safeSchemas.message, new RegExp(testCase.field));
    });
  }
});

test("V2-029 contract gate rejects support or transfer material in operation examples", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-operation-example");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  service.paths["/v1/uploads/{upload_id}/finalize"].post["x-zapna-example"] = {
    signed_url: "https://signed.invalid/secret",
    support_case_id: "11111111-1111-4111-8111-111111111111",
  };
  await writeFile(servicePath, JSON.stringify(service));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SAFE-SCHEMAS")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SUPPORT-BOUNDARY")?.status, "fail");
});

test("V2-029 contract gate keeps transfer material out of create operation examples", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-create-operation-example");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  service.paths["/v1/uploads/stock-sheets"].post["x-zapna-example"] = {
    upload_id: "00000000-0000-4000-8000-000000000000",
    signed_url: "https://signed.invalid/secret",
  };
  await writeFile(servicePath, JSON.stringify(service));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-SAFE-SCHEMAS")?.status, "fail");
});

test("V2-029 contract gate rejects route problem substitution and DB route metadata drift", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-route-reconcile");
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  const create = service.paths["/v1/uploads/stock-sheets"].post;
  create["x-zapna-error-codes"] = create["x-zapna-error-codes"].filter((code) => code !== "upload.checksum_mismatch");
  await writeFile(servicePath, JSON.stringify(service));
  const migrationRoot = join(root, "services/core/migrations");
  const routeMigration = (await readdir(migrationRoot)).find((name) => name.includes("v2_029_public_route_registry"));
  assert.ok(routeMigration);
  const migrationPath = join(migrationRoot, routeMigration);
  const migration = await readFile(migrationPath, "utf8");
  await writeFile(migrationPath, migration.replace(
    "'/v1/uploads/stock-sheets', 'POST', 1, '1.0.0', 'active', 'bearer', true",
    "'/v1/uploads/stock-sheets', 'GET', 1, '1.0.0', 'active', 'none', false",
  ));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-PROBLEMS")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-CLIENT-BOUNDARY")?.status, "fail");
});

test("V2-029 contract gate rejects unexpected eleventh DB route rows", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-extra-route-row");
  const migrationRoot = join(root, "services/core/migrations");
  const routeMigration = (await readdir(migrationRoot)).find((name) => name.includes("v2_029_public_route_registry"));
  assert.ok(routeMigration);
  const migrationPath = join(migrationRoot, routeMigration);
  const migration = await readFile(migrationPath, "utf8");
  const extraRow = ",\n  ('00000000-0000-0000-0000-000000029299', '00000000-0000-0000-0000-000000029101', '/v1/catalog/unexpected-v2-029-row', 'GET', 1, '1.0.0', 'active', 'bearer', false, false, false, '{}'::jsonb, '{}'::jsonb)";
  await writeFile(migrationPath, migration.replace("\nON CONFLICT (route_pattern, method, api_major)", `${extraRow}\nON CONFLICT (route_pattern, method, api_major)`));
  const storefront = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"), "utf8"));

  const checks = await apiGate.collectV2029UploadContractChecks(root, storefront);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-029-CLIENT-BOUNDARY")?.status, "fail");
});

test("V2-029 compatibility requires the full-service baseline", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-service-baseline");
  await rm(join(root, "packages/api-contracts/openapi/core-service.v1.compat-baseline.json"));
  const checks = await apiGate.checkCompatibility(root, "V2-029");

  assert.equal(checks.some((check) => check.code === "DRIFT-API-SERVICE-COMPAT-BASELINE" && check.status === "fail"), true);
});

test("V2-029 drift gate accepts the committed LF storefront baseline", async () => {
  const checks = await apiGate.checkDrift(process.cwd());

  assert.equal(
    checks.find((check) => check.code === "DRIFT-OPENAPI-FROZEN-STOREFRONT-BASELINE")?.status,
    "pass",
  );
});

test("V2-029 compatibility rejects a silent full-service baseline refresh", async () => {
  const root = await createV2029ContractFixtureRoot("zapna-v2-029-service-rebaseline");
  const baselinePath = join(root, "packages/api-contracts/openapi/core-service.v1.compat-baseline.json");
  const baseline = JSON.parse(await readFile(baselinePath, "utf8"));
  baseline.info.description = "silently refreshed";
  await writeFile(baselinePath, JSON.stringify(baseline));

  const checks = await apiGate.checkCompatibility(root, "V2-029");

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].message, /full-service compatibility baseline was refreshed/);
});

test("V2-029 compatibility accepts only the exact fresh-produce safe enum expansion", () => {
  const baseline = {
    openapi: "3.1.0",
    info: { title: "test", version: "1" },
    paths: {
      "/v1/uploads/{upload_id}": {
        get: {
          operationId: "getUploadMetadata",
          responses: {
            200: {
              content: {
                "application/json": {
                  schema: {
                    type: "object",
                    required: ["data"],
                    properties: {
                      data: {
                        type: "object",
                        required: ["kind"],
                        properties: {
                          kind: {
                            type: "string",
                            enum: ["stock_sheet", "product_image"],
                            "x-zapna-enum-mode": "closed",
                          },
                        },
                      },
                    },
                  },
                },
              },
            },
          },
        },
      },
    },
  };
  const current = structuredClone(baseline);
  current.paths["/v1/uploads/{upload_id}"].get.responses[200].content["application/json"].schema.properties.data.properties.kind.enum = [
    "stock_sheet",
    "fresh_produce_sheet",
    "product_image",
  ];
  current.paths["/v1/uploads/fresh-produce-sheets"] = {
    post: {
      operationId: "createFreshProduceSheetUpload",
      responses: { 201: { content: { "application/json": { schema: { type: "object" } } } } },
    },
  };

  const accepted = apiGate.classifyOpenAPIChange(baseline, current, "V2-029");
  assert.equal(accepted.change_class, "additive");
  assert.equal(accepted.changes.some((change) => change.change_class === "breaking"), false);
  assert.equal(apiGate.classifyOpenAPIChange(baseline, current, "V2-024").change_class, "additive");
  assert.equal(apiGate.classifyOpenAPIChange(baseline, current, "V2-050").change_class, "additive");

  const extraKind = structuredClone(current);
  extraKind.paths["/v1/uploads/{upload_id}"].get.responses[200].content["application/json"].schema.properties.data.properties.kind.enum.push("generic_file");
  assert.equal(apiGate.classifyOpenAPIChange(baseline, extraKind, "V2-029").change_class, "breaking");

  const wrongField = structuredClone(baseline);
  const responseSchema = wrongField.paths["/v1/uploads/{upload_id}"].get.responses[200].content["application/json"].schema.properties.data;
  responseSchema.required.push("state");
  responseSchema.properties.state = {
    type: "string",
    enum: ["requested", "ready"],
    "x-zapna-enum-mode": "closed",
  };
  const wrongFieldCurrent = structuredClone(wrongField);
  wrongFieldCurrent.paths["/v1/uploads/{upload_id}"].get.responses[200].content["application/json"].schema.properties.data.properties.state.enum.push("fresh_produce_sheet");
  assert.equal(apiGate.classifyOpenAPIChange(wrongField, wrongFieldCurrent, "V2-029").change_class, "breaking");

  const unrelatedBaseline = structuredClone(baseline);
  unrelatedBaseline.paths["/v1/catalog/unrelated"] = structuredClone(unrelatedBaseline.paths["/v1/uploads/{upload_id}"]);
  delete unrelatedBaseline.paths["/v1/uploads/{upload_id}"];
  const unrelatedCurrent = structuredClone(unrelatedBaseline);
  unrelatedCurrent.paths["/v1/catalog/unrelated"].get.responses[200].content["application/json"].schema.properties.data.properties.kind.enum = [
    "stock_sheet",
    "fresh_produce_sheet",
    "product_image",
  ];
  assert.equal(apiGate.classifyOpenAPIChange(unrelatedBaseline, unrelatedCurrent, "V2-029").change_class, "breaking");
});

test("V2-029 boundary correction requires baseline signals service retention and zero client usage", () => {
  const internalOperation = {
    openapi: "3.1.0",
    info: { title: "test", version: "1" },
    paths: {
      "/v1/internal/uploads/{upload_id}/ready-image": {
        get: {
          operationId: "getUploadReadyImage",
          "x-zapna-auth-class": "service_token",
          "x-zapna-auth-audience": "internal",
          "x-zapna-internal": true,
          "x-zapna-hidden": true,
          responses: { 200: { content: { "application/json": { schema: { type: "object" } } } } },
        },
      },
    },
  };
  const empty = { openapi: "3.1.0", info: { title: "test", version: "1" }, paths: {} };
  const approved = apiGate.classifyOpenAPIChange(internalOperation, empty, "V2-029", {
    serviceCurrent: internalOperation,
    usedOperationIDs: new Set(),
  });
  assert.equal(approved.changes[0].compatibility_exempt, true);

  const publicBaseline = structuredClone(internalOperation);
  const operation = publicBaseline.paths["/v1/internal/uploads/{upload_id}/ready-image"].get;
  operation["x-zapna-auth-class"] = "bearer";
  operation["x-zapna-auth-audience"] = "tenant_member";
  operation["x-zapna-internal"] = false;
  operation["x-zapna-hidden"] = false;
  publicBaseline.paths["/v1/uploads/{upload_id}"] = publicBaseline.paths["/v1/internal/uploads/{upload_id}/ready-image"];
  delete publicBaseline.paths["/v1/internal/uploads/{upload_id}/ready-image"];
  assert.equal(apiGate.classifyOpenAPIChange(publicBaseline, empty, "V2-029", {
    serviceCurrent: publicBaseline,
    usedOperationIDs: new Set(),
  }).changes[0].compatibility_exempt, false);
  assert.equal(apiGate.classifyOpenAPIChange(internalOperation, empty, "V2-029", {
    serviceCurrent: empty,
    usedOperationIDs: new Set(),
  }).changes[0].compatibility_exempt, false);
  assert.equal(apiGate.classifyOpenAPIChange(internalOperation, empty, "V2-029", {
    serviceCurrent: internalOperation,
    usedOperationIDs: new Set(["getUploadReadyImage"]),
  }).changes[0].compatibility_exempt, false);

  const publicized = structuredClone(internalOperation);
  const publicizedOperation = publicized.paths["/v1/internal/uploads/{upload_id}/ready-image"].get;
  publicizedOperation["x-zapna-auth-audience"] = "tenant_member";
  publicizedOperation["x-zapna-internal"] = false;
  publicizedOperation["x-zapna-hidden"] = false;
  const visibilityChange = apiGate.classifyOpenAPIChange(internalOperation, publicized, "V2-029");
  assert.equal(visibilityChange.change_class, "breaking");
  assert.equal(visibilityChange.changes.filter((change) => change.change_class === "breaking").length, 3);
});

test("V2-024 contract gate enforces exact catalog routes, stable problems, idempotency, paise, quantity, and guards", async () => {
  const root = process.cwd();
  const openapi = JSON.parse(await readFile(join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json"), "utf8"));

  const contractChecks = await apiGate.collectV2024CatalogContractChecks(root, openapi);
  const guardChecks = await apiGate.collectV2024CatalogGuardChecks(root);

  assert.equal(apiGate.isAllowedAPIPath("/v1/operator/catalog/listings/{listing_id}/visibility", "V2-024"), true);
  assert.equal(contractChecks.every((check) => check.status === "pass"), true, JSON.stringify(contractChecks, null, 2));
  assert.equal(guardChecks.every((check) => check.status === "pass"), true, JSON.stringify(guardChecks, null, 2));

  const drifted = structuredClone(openapi);
  delete drifted.paths["/v1/operator/catalog/listings/{listing_id}/visibility"];
  drifted.paths["/v1/internal/catalog/publish"].post.parameters = [];
  drifted.components.schemas.CatalogPublishListingInput.properties.selling_price_paise.type = "number";
  drifted.components.schemas.CatalogPublishStockInput.properties.quantity_available.type = "number";
	 drifted.paths["/v1/internal/catalog/publish"].post["x-zapna-example"] = { selling_price_paise: 99.5, quantity_available: "1.0" };

  const driftChecks = await apiGate.collectV2024CatalogContractChecks(root, drifted);
  assert.equal(driftChecks.some((check) => check.code === "API-LINT-V2-024-ROUTES" && check.status === "fail"), true);
  assert.equal(driftChecks.some((check) => check.code === "API-LINT-V2-024-IDEMPOTENCY" && check.status === "fail"), true);
  assert.equal(driftChecks.some((check) => check.code === "API-LINT-V2-024-PAISE-QUANTITY" && check.status === "fail"), true);
});

test("V2-024 catalog guard gate rejects legacy flags and V2-048 dependencies", async () => {
  const root = join(tmpdir(), `zapna-api-gate-v2-024-guard-drift-${process.pid}-${Date.now()}`);
  const catalogDir = join(root, "services/core/internal/catalog");
  await mkdir(catalogDir, { recursive: true });
  await writeFile(
    join(catalogDir, "guards.go"),
    `package catalog\n\nconst (\n  GuardPublishedReadsEnabled GuardName = \"catalog.published_reads.enabled\"\n  GuardPublishApplyEnabled GuardName = \"catalog.publish_apply.enabled\"\n  GuardOrderingEnabled GuardName = \"catalog.ordering.enabled\"\n  GuardOperatorVisibilityEnabled GuardName = \"catalog.operator_visibility.enabled\"\n  GuardEmergencyPauseNewOrders GuardName = \"catalog.emergency_pause_new_orders\"\n)\n\nfunc DefaultCatalogGuardSnapshot() CatalogGuardSnapshot { return CatalogGuardSnapshot{} }\n`,
  );
  await writeFile(join(catalogDir, "legacy.go"), "const legacyGuard = \"catalog.global_merge_enabled\"\n");

  const checks = await apiGate.collectV2024CatalogGuardChecks(root);

  assert.equal(checks.some((check) => check.code === "API-LINT-V2-024-LEGACY-GUARD-REFERENCE" && check.status === "fail"), true);

  const contractDir = join(root, "packages/api-contracts/openapi");
  await mkdir(contractDir, { recursive: true });
  await writeFile(join(contractDir, "storefront-api.v1.openapi.json"), "{\"forbidden_dependency\":\"V2-048\"}\n");
  const contractChecks = await apiGate.collectV2024CatalogGuardChecks(root);
  assert.equal(contractChecks.some((check) => check.code === "API-LINT-V2-024-FORBIDDEN-SCOPE" && check.status === "fail"), true);

  await writeFile(join(contractDir, "storefront-api.v1.openapi.json"), "{\"forbidden_dependency\":\"search authority\"}\n");
  const searchAuthorityChecks = await apiGate.collectV2024CatalogGuardChecks(root);
  assert.equal(searchAuthorityChecks.some((check) => check.code === "API-LINT-V2-024-FORBIDDEN-SCOPE" && check.status === "fail"), true);

  for (const forbiddenDependency of ["global catalog", "connector marketplace", "PhonePe active payments", "order lifecycle", "picker rider assignment", "route optimization", "3PL", "automatic reconciliation", "search-engine authority"]) {
    await writeFile(join(contractDir, "storefront-api.v1.openapi.json"), JSON.stringify({ forbidden_dependency: forbiddenDependency }));
    const forbiddenScopeChecks = await apiGate.collectV2024CatalogGuardChecks(root);
    assert.equal(forbiddenScopeChecks.some((check) => check.code === "API-LINT-V2-024-FORBIDDEN-SCOPE" && check.status === "fail"), true, forbiddenDependency);
  }

  const httpServerDir = join(root, "services/core/internal/httpserver");
  await mkdir(httpServerDir, { recursive: true });
  await writeFile(join(httpServerDir, "catalog_runtime.go"), "package httpserver\n// live erp checkout authority\n");
  const lowercaseExternalScopeChecks = await apiGate.collectV2024CatalogGuardChecks(root);
  assert.equal(lowercaseExternalScopeChecks.some((check) => check.code === "API-LINT-V2-024-FORBIDDEN-SCOPE" && check.status === "fail"), true);
});

test("V2-050 API lint allows only exact retired version compatibility alias", async () => {
  const originalArgv = [...process.argv];
  try {
    process.argv.push("--spec", "V2-050");

    const allowedRoot = join(tmpdir(), `zapna-api-lint-v2-050-retired-version-${process.pid}-${Date.now()}`);
    await writeLintFixture(allowedRoot, {
      path: "/v1/version",
      operation: {
        ...validLintOperation(),
        operationId: "getVersion",
        "x-zapna-package-export": "getVersion",
      },
    });

    const allowedChecks = await apiGate.lintOpenAPI(allowedRoot);
    const allowedRouteRoot = allowedChecks.find((check) => check.code === "API-LINT-V2-050-ROUTE-ROOT" && check.message.startsWith("/v1/version "));
    assert.equal(allowedRouteRoot?.status, "pass");

    const blockedRoot = join(tmpdir(), `zapna-api-lint-v2-050-block-version-${process.pid}-${Date.now()}`);
    await writeLintFixture(blockedRoot, {
      path: "/v1/version",
      operation: {
        ...validLintOperation(),
        operationId: "getBuildVersion",
        "x-zapna-package-export": "getBuildVersion",
      },
    });

    const blockedChecks = await apiGate.lintOpenAPI(blockedRoot);
    const blockedRouteRoot = blockedChecks.find((check) => check.code === "API-LINT-V2-050-ROUTE-ROOT" && check.message.startsWith("/v1/version "));
    assert.equal(blockedRouteRoot?.status, "fail");
  } finally {
    process.argv.splice(0, process.argv.length, ...originalArgv);
  }
});

test("V2-004 OpenAPI lint rejects empty or unstable metadata extension values", async () => {
  const root = join(tmpdir(), `zapna-api-lint-metadata-values-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    operation: {
      ...validLintOperation(),
      "x-zapna-tenant-source": "tenant_slug",
      "x-zapna-auth-class": "session_cookie",
      "x-zapna-capability": "",
      "x-zapna-object-auth": "object auth",
      "x-zapna-audit-event": "audit event",
      "x-zapna-error-codes": [],
      "x-zapna-generated-client-tag": "bad tag",
      "x-zapna-package-export": "bad export",
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const metadataCheck = checks.find((check) => check.code === "API-LINT-V2-004-METADATA-VALUE");

  assert.equal(metadataCheck?.status, "fail");
  assert.match(metadataCheck.message, /x-zapna-tenant-source/);
  assert.match(metadataCheck.message, /x-zapna-auth-class/);
  assert.match(metadataCheck.message, /x-zapna-capability/);
  assert.match(metadataCheck.message, /x-zapna-object-auth/);
  assert.match(metadataCheck.message, /x-zapna-audit-event/);
  assert.match(metadataCheck.message, /x-zapna-error-codes/);
  assert.match(metadataCheck.message, /x-zapna-generated-client-tag/);
  assert.match(metadataCheck.message, /x-zapna-package-export/);
});

test("V2-004 OpenAPI lint rejects protected routes without matching security", async () => {
  const root = join(tmpdir(), `zapna-api-lint-security-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    path: "/v1/auth/session/context",
    operation: {
      ...validLintOperation(),
      operationId: "getAuthSessionContext",
      "x-zapna-tenant-source": "jwt_membership",
      "x-zapna-auth-class": "bearer",
      "x-zapna-capability": "auth.session.context",
      security: [],
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const securityCheck = checks.find((check) => check.code === "API-LINT-V2-004-SECURITY");

  assert.equal(securityCheck?.status, "fail");
  assert.match(securityCheck.message, /BearerAuth/);
});

test("V2-004 OpenAPI lint rejects protected routes with optional OR security alternatives", async () => {
  const root = join(tmpdir(), `zapna-api-lint-security-or-bypass-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    path: "/v1/customer/orders",
    operation: {
      ...validLintOperation(),
      operationId: "listCustomerOrders",
      "x-zapna-tenant-source": "jwt_membership",
      "x-zapna-auth-class": "bearer",
      "x-zapna-capability": "customer.order.read",
      "x-zapna-object-auth": "order.customer_id == auth.sub",
      "x-zapna-generated-client-tag": "customer",
      "x-zapna-package-export": "listCustomerOrders",
      security: [{}, { BearerAuth: [] }],
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const securityCheck = checks.find((check) => check.code === "API-LINT-V2-004-SECURITY");

  assert.equal(securityCheck?.status, "fail");
  assert.match(securityCheck.message, /alternative/i);
  assert.match(securityCheck.message, /BearerAuth/);
});

test("V2-004 OpenAPI lint allows provider webhook subpaths with provider signature auth", async () => {
  const root = join(tmpdir(), `zapna-api-lint-provider-webhook-subpath-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/webhooks/razorpay/payments",
    operation: {
      ...validProviderWebhookOperation(),
      operationId: "receiveRazorpayPaymentWebhook",
      "x-zapna-package-export": "receiveRazorpayPaymentWebhook",
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const providerChecks = checks.filter((check) => check.code.startsWith("API-LINT-PROVIDER-"));

  assert.deepEqual(providerChecks.filter((check) => check.status === "fail"), []);
});

test("V2-004 OpenAPI lint rejects provider webhook exact root", async () => {
  const originalArgv = [...process.argv];
  try {
    process.argv.push("--spec", "V2-004");
    const root = join(tmpdir(), `zapna-api-lint-provider-webhook-root-${process.pid}-${Date.now()}`);
    await writeLintFixture(root, {
      method: "post",
      path: "/v1/webhooks/{provider}",
      operation: {
        ...validProviderWebhookOperation(),
        operationId: "receiveProviderWebhookRoot",
        "x-zapna-package-export": "receiveProviderWebhookRoot",
      },
    });

    const checks = await apiGate.lintOpenAPI(root);

    assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-ROUTE-ROOT")?.status, "fail");
    assert.equal(checks.find((check) => check.code === "API-LINT-PROVIDER-WEBHOOK-PATH")?.status, "fail");
  } finally {
    process.argv.splice(0, process.argv.length, ...originalArgv);
  }
});

test("V2-004 OpenAPI lint rejects provider webhook catch-all paths and bearer auth", async () => {
  const root = join(tmpdir(), `zapna-api-lint-provider-webhook-catchall-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/webhooks/{provider}/{event_family}",
    operation: {
      ...validProviderWebhookOperation(),
      operationId: "receiveGenericProviderWebhook",
      "x-zapna-auth-class": "bearer",
      "x-zapna-package-export": "receiveGenericProviderWebhook",
      security: [{ BearerAuth: [] }],
    },
  });

  const checks = await apiGate.lintOpenAPI(root);

  assert.equal(checks.find((check) => check.code === "API-LINT-PROVIDER-NO-CATCHALL")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-PROVIDER-NO-BEARER")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "API-LINT-PROVIDER-SIGNATURE")?.status, "fail");
});

test("V2-004 OpenAPI lint rejects unversioned idempotency scopes", async () => {
  const root = join(tmpdir(), `zapna-api-lint-idempotency-scope-format-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/webhooks/razorpay/payments",
    operation: {
      ...validProviderWebhookOperation(),
      operationId: "receiveRazorpayPaymentWebhook",
      "x-zapna-package-export": "receiveRazorpayPaymentWebhook",
      "x-zapna-idempotency-scope": "webhook.provider.event",
    },
  });

  const checks = await apiGate.lintOpenAPI(root);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY")?.status, "fail");
});

test("V2-004 OpenAPI lint rejects mutating bearer operations without a required Idempotency-Key header", async () => {
  const root = join(tmpdir(), `zapna-api-lint-idempotency-header-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/admin/api-versioning/routes",
    operation: {
      ...validLintOperation(),
      operationId: "registerAPIVersioningRoute",
      "x-zapna-tenant-source": "platform",
      "x-zapna-auth-class": "bearer",
      "x-zapna-capability": "api.versioning.route.write",
      "x-zapna-object-auth": "admin_scope",
      "x-zapna-rate-limit": "admin.api-versioning.write.v1",
      "x-zapna-audit-event": "api_version.route_registered",
      "x-zapna-error-codes": ["idempotency.key_reuse", "auth.forbidden"],
      "x-zapna-generated-client-tag": "admin",
      "x-zapna-package-export": "registerAPIVersioningRoute",
      "x-zapna-idempotency-scope": "api.versioning.route.write.v1",
      security: [{ BearerAuth: [] }],
    },
    policies: [
      ...validRateLimitPolicies(),
      {
        policy_key: "admin.api-versioning.write.v1",
        policy_version: 1,
        route_pattern: "/v1/admin/api-versioning/*",
        method: "POST",
      },
    ],
  });

  const checks = await apiGate.lintOpenAPI(root);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY-KEY")?.status, "fail");
});

test("V2-004 OpenAPI lint allows provider-signature webhooks to use provider event keys instead of Idempotency-Key", async () => {
  const root = join(tmpdir(), `zapna-api-lint-provider-event-idempotency-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    method: "post",
    path: "/v1/webhooks/razorpay/payments",
    operation: {
      ...validProviderWebhookOperation(),
      operationId: "receiveRazorpayPaymentWebhook",
      "x-zapna-package-export": "receiveRazorpayPaymentWebhook",
    },
  });

  const checks = await apiGate.lintOpenAPI(root);

  assert.equal(checks.find((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY")?.status, "pass");
  assert.equal(checks.some((check) => check.code === "API-LINT-V2-004-IDEMPOTENCY-KEY"), false);
});

test("V2-004 OpenAPI lint rejects operations without a problem envelope response", async () => {
  const root = join(tmpdir(), `zapna-api-lint-missing-problem-response-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    operation: {
      ...validLintOperation(),
      responses: {
        200: { content: { "application/json": { schema: { $ref: "#/components/schemas/HealthResponse" } } } },
      },
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const problemCheck = checks.find((check) => check.code === "API-LINT-PROBLEM-REF");

  assert.equal(problemCheck?.status, "fail");
  assert.match(problemCheck.message, /default or non-2xx/);
});

test("V2-004 OpenAPI lint rejects route error codes missing from ProblemEnvelope code enum", async () => {
  const root = join(tmpdir(), `zapna-api-lint-problem-code-schema-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    operation: {
      ...validLintOperation(),
      "x-zapna-error-codes": ["system.internal", "api.unregistered_contract_code"],
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const problemCodeCheck = checks.find((check) => check.code === "API-LINT-V2-004-PROBLEM-CODE-SCHEMA");

  assert.equal(problemCodeCheck?.status, "fail");
  assert.match(problemCodeCheck.message, /api\.unregistered_contract_code/);
});

test("V2-004 OpenAPI lint rejects operations without operation and media examples", async () => {
  const root = join(tmpdir(), `zapna-api-lint-missing-examples-${process.pid}-${Date.now()}`);
  const operation = validLintOperation();
  delete operation["x-zapna-example"];
  delete operation.responses[200].content["application/json"].example;
  delete operation.responses.default.content["application/problem+json"].example;
  await writeLintFixture(root, { operation });

  const checks = await apiGate.lintOpenAPI(root);
  const examplesCheck = checks.find((check) => check.code === "API-LINT-V2-004-EXAMPLES");

  assert.equal(examplesCheck?.status, "fail");
  assert.match(examplesCheck.message, /x-zapna-example/);
  assert.match(examplesCheck.message, /200 application\/json/);
  assert.match(examplesCheck.message, /default application\/problem\+json/);
});

test("V2-004 OpenAPI lint rejects unsafe raw secret or PII examples", async () => {
  const root = join(tmpdir(), `zapna-api-lint-unsafe-examples-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    operation: {
      ...validLintOperation(),
      "x-zapna-example": { phone: "+919876543210" },
      responses: {
        ...validLintOperation().responses,
        200: {
          content: {
            "application/json": {
              schema: { $ref: "#/components/schemas/HealthResponse" },
              example: { authorization: "Bearer example-secret" },
            },
          },
        },
      },
    },
  });

  const checks = await apiGate.lintOpenAPI(root);
  const examplesCheck = checks.find((check) => check.code === "API-LINT-V2-004-EXAMPLES");

  assert.equal(examplesCheck?.status, "fail");
  assert.match(examplesCheck.message, /unsafe/);
  assert.match(examplesCheck.message, /phone/);
  assert.match(examplesCheck.message, /authorization/);
});

test("V2-004 OpenAPI lint rejects rate-limit policy keys without version evidence", async () => {
  const root = join(tmpdir(), `zapna-api-lint-policy-version-${process.pid}-${Date.now()}`);
  await writeLintFixture(root, {
    policies: [
      {
        policy_key: "public.read.default.v1",
        route_pattern: "/v1/public/*",
        method: "GET",
      },
    ],
  });

  const checks = await apiGate.lintOpenAPI(root);
  const versionCheck = checks.find((check) => check.code === "API-LINT-RATE-LIMIT-POLICY-VERSION");

  assert.equal(versionCheck?.status, "fail");
  assert.match(versionCheck.message, /public\.read\.default\.v1/);
  assert.match(versionCheck.message, /policy_version/);
});

test("V2-026 auth surface checks accept committed generated registry fixtures", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-auth-surface-pass");
  const openapi = JSON.parse(await readFixture("packages/api-contracts/openapi/storefront-api.v1.openapi.json"));
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, openapi);

  assert.deepEqual(checks.filter((check) => check.status === "fail"), []);
});

test("V2-026 implemented inventory adds six import-control-room routes without replacing established routes", async () => {
  const fixture = JSON.parse(await readFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json"));
  const implemented = fixture.route_inventory
    .filter((route) => route.status === "implemented")
    .map((route) => `${route.method} ${route.path}:${route.action_key}`)
    .sort();

  assert.deepEqual(implemented, [
    "DELETE /v1/auth/sessions/{session_id}:session_logout_all",
    "DELETE /v1/auth/sessions/{session_id}:session_revoke_any",
    "GET /v1/auth/sessions:session_read_any",
    "POST /v1/admin/auth-support-recovery/{case_id}/risk-unlock:support_recovery_risk_unlock",
    "POST /v1/auth/logout-all:session_logout_all",
    "POST /v1/auth/logout-all:session_revoke_any",
    "POST /v1/catalog-import/runs/{import_run_id}/apply:catalog_import_apply",
    "POST /v1/catalog-import/runs/{import_run_id}/approve:catalog_import_approve",
    "POST /v1/catalog-import/runs/{import_run_id}/repair:catalog_import_repair",
    "POST /v1/mapping/profiles/{mapping_profile_id}/activate:mapping_profile_activate",
    "POST /v1/mapping/profiles/{mapping_profile_id}/revoke:mapping_profile_revoke",
    "POST /v1/operator/commercial-configuration/activations:commercial_configuration_activate",
  ].sort());
});

test("V2-029 support bind stays additive and absent from HTTP route inventory", async () => {
  const fixture = JSON.parse(await readFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json"));
  const action = fixture.actions.find((candidate) => candidate.action_key === "v2_029_upload_support_case_bind");

  assert.equal(action?.audit_event, "auth.step_up.consumed");
  assert.deepEqual(action?.route_patterns, ["CLI upload-access-provision bind"]);
  assert.equal(fixture.route_inventory.some((route) => route.action_key === "v2_029_upload_support_case_bind"), false);
});

test("V2-029 disaster restore stays additive and absent from HTTP route inventory", async () => {
  const fixture = JSON.parse(await readFixture("packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json"));
  const action = fixture.actions.find((candidate) => candidate.action_key === "v2_029_upload_disaster_restore");

  assert.equal(action?.audit_event, "auth.step_up.consumed");
  assert.deepEqual(action?.route_patterns, ["CLI upload-recovery restore apply"]);
  assert.equal(fixture.route_inventory.some((route) => route.action_key === "v2_029_upload_disaster_restore"), false);
});

test("V2-026 route-pattern validation only exempts exact registered non-HTTP operations", () => {
  assert.equal(typeof apiGate.collectV2026StepUpRoutePatternFindings, "function");

  const validActions = [
    { action_key: "account_delete", route_patterns: ["DELETE /v1/users/me"] },
    { action_key: "v2_029_upload_disaster_restore", route_patterns: ["CLI upload-recovery restore apply"] },
    { action_key: "v2_029_upload_support_case_bind", route_patterns: ["CLI upload-access-provision bind"] },
  ];
  assert.deepEqual(apiGate.collectV2026StepUpRoutePatternFindings(validActions), []);

  const findings = apiGate.collectV2026StepUpRoutePatternFindings([
    { action_key: "v2_029_upload_disaster_restore", route_patterns: ["CLI upload-recovery restore dry-run"] },
    { action_key: "v2_029_upload_support_case_bind", route_patterns: ["CLI upload-access-provision revoke"] },
    { action_key: "future_non_http_action", route_patterns: ["CLI upload-access-provision bind"] },
    { action_key: "malformed_http_action", route_patterns: ["POTS /v1/uploads"] },
    { action_key: "empty_http_action", route_patterns: [] },
    { action_key: "zero_major_http_action", route_patterns: ["GET /v0/uploads"] },
    { action_key: "uppercase_http_action", route_patterns: ["GET /v1/Uploads"] },
    { action_key: "double_slash_http_action", route_patterns: ["GET /v1/uploads//items"] },
    { action_key: "query_http_action", route_patterns: ["GET /v1/uploads?state=ready"] },
    { action_key: "fragment_http_action", route_patterns: ["GET /v1/uploads#ready"] },
    { action_key: "malformed_template_http_action", route_patterns: ["GET /v1/uploads/{upload_id"] },
  ]);

  assert.deepEqual(findings.map((finding) => finding.action_key), [
    "v2_029_upload_disaster_restore",
    "v2_029_upload_support_case_bind",
    "future_non_http_action",
    "malformed_http_action",
    "empty_http_action",
    "zero_major_http_action",
    "uppercase_http_action",
    "double_slash_http_action",
    "query_http_action",
    "fragment_http_action",
    "malformed_template_http_action",
  ]);
  assert(findings.every((finding) => /valid HTTP route pattern/.test(finding.message)));

  assert.equal(apiGate.isAllowedAPIPath("/v1/_meta/routes", "V2-050"), true);
  assert.equal(apiGate.isAllowedAPIPath("/v1/auth/.well-known/jwks.json", "V2-050"), true);
  for (const malformedPath of [
    "/v0/uploads",
    "/v1/Uploads",
    "/v1/uploads//items",
    "/v1/uploads?state=ready",
    "/v1/uploads#ready",
    "/v1/uploads/{upload_id",
  ]) {
    assert.equal(apiGate.isAllowedAPIPath(malformedPath, "V2-050"), false, malformedPath);
  }
});

test("V2-026 auth problem-code fixture matches the stable spec table", async () => {
  const fixture = JSON.parse(await readFixture("packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json"));
  const specRows = parseV2026StableProblemCodeRows(await readFixture("specs/V2-026-auth-step-up-hardening.md"));

  assert.deepEqual(fixture.codes, specRows);
});

test("V2-026 auth surface checks reject unregistered auth problem codes", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-auth-code-fail");
  const fixturePath = join(root, "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json");
  const fixture = JSON.parse(await readFixture(fixturePath));
  fixture.codes.push({ code: "auth.not_registered", http_status: 403, producer: "test", description: "test" });
  await writeFile(fixturePath, JSON.stringify(fixture, null, 2));

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());

  assert(checks.some((check) => check.code === "API-LINT-V2-026-AUTH-PROBLEM-CODES" && check.status === "fail"));
});

test("V2-026 auth surface checks reject extra auth codes in ProblemEnvelope", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-problem-envelope-extra-auth-code");
  const openapi = minimalV2026AuthOpenAPI();
  openapi.components.schemas.ProblemEnvelope.properties.code.enum.push("auth.invalid_token");

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, openapi);
  const problemCheck = checks.find((check) => check.code === "API-LINT-V2-026-PROBLEM-CODE-ENUM");

  assert.equal(problemCheck?.status, "fail");
  assert(problemCheck.findings.some((finding) => /auth\.invalid_token/.test(finding.message)));
});

test("V2-026 auth surface checks reject backend handwritten action literals", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-action-literal");
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await writeFile(join(root, "services/core/internal/authstepup/guard_test.go"), `package authstepup

func handwrittenActionKey() string {
  return "account_delete"
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const metadataCheck = checks.find((check) => check.code === "DRIFT-V2-026-GENERATED-AUTH-METADATA");

  assert.equal(metadataCheck?.status, "fail");
  assert(metadataCheck.findings.some((finding) => /handwritten step-up action literal account_delete/.test(finding.message)));
});

test("V2-026 auth surface checks reject raw Go step-up action literals", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-raw-action-literal");
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await writeFile(join(root, "services/core/internal/authstepup/raw_string_test.go"), "package authstepup\n\nfunc rawActionKey() string {\n  return `account_delete`\n}\n");

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const metadataCheck = checks.find((check) => check.code === "DRIFT-V2-026-GENERATED-AUTH-METADATA");

  assert.equal(metadataCheck?.status, "fail");
  assert(metadataCheck.findings.some((finding) => /raw_string_test\.go.*account_delete/.test(finding.message)));
});

test("V2-026 auth surface checks reject backend unregistered auth problem literals", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-auth-code-literal");
  await mkdir(join(root, "services/core/internal/httpserver"), { recursive: true });
  await writeFile(join(root, "services/core/internal/httpserver/server.go"), `package httpserver

func legacyAuthCode() string {
  return "auth.missing"
}
`);
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await writeFile(join(root, "services/core/internal/authstepup/problem.go"), `package authstepup

func unregisteredStepUpAuthCode() string {
  return "auth.step_up.missing"
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const authCodeCheck = checks.find((check) => check.code === "API-LINT-V2-026-BACKEND-AUTH-PROBLEM-CODES");

  assert.equal(authCodeCheck?.status, "fail");
  assert(authCodeCheck.findings.some((finding) => /auth\.missing/.test(finding.message)));
  assert(authCodeCheck.findings.some((finding) => /auth\.step_up\.missing/.test(finding.message)));
});

test("V2-026 auth surface checks allow only the audited legacy, telemetry, and negative-test literals", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-auth-code-exemptions");
  await mkdir(join(root, "services/core/internal/api"), { recursive: true });
  await writeFile(join(root, "services/core/internal/api/problem.go"), `package api

var legacy = []string{"auth.missing", "auth.invalid_token", "auth.token_expired"}
`);
  await writeFile(join(root, "services/core/internal/api/openapi_test.go"), `package api

var legacyAssertions = []string{"auth.missing", "auth.invalid_token", "auth.token_expired"}
`);
  await writeFile(join(root, "services/core/internal/authstepup/adapter_context_store.go"), `package authstepup

var telemetry = "auth.identity_adapter.read_only"
`);
  await writeFile(join(root, "services/core/internal/authstepup/registry_test.go"), `package authstepup

var negativeRegistryCodes = []string{"auth.test", "auth.registry.unlisted"}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const authCodeCheck = checks.find((check) => check.code === "API-LINT-V2-026-BACKEND-AUTH-PROBLEM-CODES");

  assert.equal(authCodeCheck?.status, "pass");
});

test("V2-026 auth problem-code exemptions remain exact-path and exact-literal", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-auth-code-exemption-boundary");
  await mkdir(join(root, "services/core/internal/api"), { recursive: true });
  await writeFile(join(root, "services/core/internal/api/problem.go"), `package api

var unknown = "auth.unregistered_fixture_code"
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const authCodeCheck = checks.find((check) => check.code === "API-LINT-V2-026-BACKEND-AUTH-PROBLEM-CODES");

  assert.equal(authCodeCheck?.status, "fail");
  assert(authCodeCheck.findings.some((finding) => /auth\.unregistered_fixture_code/.test(finding.message)));
});

test("V2-026 auth surface checks allow backend telemetry operation literals", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-backend-auth-telemetry-literals");
  await writeFile(join(root, "services/core/internal/authstepup/telemetry.go"), `package authstepup

func authTelemetryOperations() []string {
  return []string{
    "auth.step_up.challenge.create",
    "auth.step_up.token.consume",
    "auth.audit.write",
    "auth.number_intelligence.check",
  }
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const authCodeCheck = checks.find((check) => check.code === "API-LINT-V2-026-BACKEND-AUTH-PROBLEM-CODES");

  assert.equal(authCodeCheck?.status, "pass");
});

test("V2-026 auth surface checks reject missing adapter metadata and blocked actions", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-auth-route-fail");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, {
    paths: {
      "/v1/auth/logout-all": {
        post: {
          operationId: "logoutAll",
          "x-zapna-step-up-action": "account_merge",
          "x-zapna-error-codes": ["auth.step_up_required"],
          responses: {}
        }
      }
    },
    components: {}
  });

  assert(checks.some((check) => check.code === "API-LINT-V2-026-AUTH-ROUTE-METADATA" && check.status === "fail"));
});

test("V2-026 auth surface checks reject live registry routes without step-up metadata", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-live-registry-route-fail");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, {
    paths: {
      "/v1/users/me": {
        delete: {
          operationId: "deleteOwnAccount",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.step_up_required"],
          responses: {}
        }
      }
    },
    components: {}
  });

  assert(checks.some((check) => check.code === "API-LINT-V2-026-AUTH-ROUTE-METADATA" && check.status === "fail"));
});

test("V2-026 auth surface checks reject inferred protected routes without registered action metadata", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-inferred-protected-route-fail");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, {
    paths: {
      "/v1/customer/high-risk-profile-change": {
        post: {
          operationId: "highRiskProfileChange",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.step_up_required"],
          responses: {}
        }
      }
    },
    components: {}
  });

  const routeCheck = checks.find((check) => check.code === "API-LINT-V2-026-AUTH-ROUTE-METADATA");
  assert.equal(routeCheck?.status, "fail");
  assert(routeCheck.findings.some((finding) => /auth\.step_up_required/.test(finding.message)));
});

test("V2-026 auth surface checks reject local refresh-token authority routes", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-refresh-authority-fail");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, {
    paths: {
      "/v1/auth/session/refresh": {
        post: {
          operationId: "refreshSession",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.identity_session_invalid", "auth.identity_adapter_unavailable"],
          responses: {}
        }
      }
    },
    components: {}
  });

  const routeCheck = checks.find((check) => check.code === "API-LINT-V2-026-AUTH-ROUTE-METADATA");
  assert.equal(routeCheck?.status, "fail");
  assert(routeCheck.findings.some((finding) => /local refresh-token authority/.test(finding.message)));
});

test("V2-026 auth surface checks reject required auth routes without stable error metadata", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-empty-auth-error-metadata");
  const openapi = minimalV2026AuthOpenAPI();
  openapi.paths["/v1/auth/otp/send"].post["x-zapna-error-codes"] = [];

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, openapi);
  const routeCheck = checks.find((check) => check.code === "API-LINT-V2-026-AUTH-ROUTE-METADATA");

  assert.equal(routeCheck?.status, "fail");
  assert(routeCheck.findings.some((finding) => /x-zapna-error-codes/.test(finding.message)));
});

test("V2-026 auth surface checks reject raw secret examples", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-raw-secret-fail");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, {
    paths: {},
    components: {
      examples: {
        Unsafe: {
          value: { refresh_token: "example-refresh-token" }
        }
      }
    }
  });

  assert(checks.some((check) => check.code === "API-LINT-V2-026-RAW-SECRET-EXAMPLES" && check.status === "fail"));
});

test("V2-026 auth surface checks reject per-route protected action setup outside shared helpers", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-copy-pasted-authz-setup");
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await writeFile(join(root, "services/core/internal/authstepup/per_route_authz_setup_test.go"), `package authstepup

func copiedPerRouteAuthorizationSetup() ProtectedActionChecks {
  return ProtectedActionChecks{
    ActionKey: StepUpActionSessionLogoutAll,
    Capability: CapabilityAuthSessionLogoutAllOwn,
  }
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const sharedHelperCheck = checks.find((check) => check.code === "API-LINT-V2-026-SHARED-AUTHZ-HELPERS");

  assert.equal(sharedHelperCheck?.status, "fail");
  assert(sharedHelperCheck.findings.some((finding) => /per_route_authz_setup_test\.go/.test(finding.message)));
});

test("V2-026 auth surface checks reject copied target-loader authorization setup outside shared helpers", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-copy-pasted-target-loader-setup");
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  await writeFile(join(root, "services/core/internal/authstepup/per_route_target_setup_test.go"), `package authstepup

func copiedPerRouteTargetSetup() TargetLoader {
  return NewTargetLoader(TargetSources{})
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const sharedHelperCheck = checks.find((check) => check.code === "API-LINT-V2-026-SHARED-AUTHZ-HELPERS");

  assert.equal(sharedHelperCheck?.status, "fail");
  assert(sharedHelperCheck.findings.some((finding) => /per_route_target_setup_test\.go/.test(finding.message)));
});

test("V2-026 auth surface checks allow the Plan 26 protected-resource authorization test seam", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-plan26-protected-resource-test");
  await writeFile(join(root, "services/core/internal/authstepup/protected_resource_route_authorization_test.go"), `package authstepup

func plan26TargetSetup() TargetLoader {
  return NewTargetLoader(TargetSources{})
}
`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const sharedHelperCheck = checks.find((check) => check.code === "API-LINT-V2-026-SHARED-AUTHZ-HELPERS");

  assert.equal(sharedHelperCheck?.status, "pass");
});

test("V2-026 auth surface checks reject invalid client analytics payloads with raw auth values", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-client-analytics-invalid-pass");
  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const analyticsCheck = checks.find((check) => check.code === "API-LINT-V2-026-CLIENT-ANALYTICS-REJECTION");

  assert.equal(analyticsCheck?.status, "pass");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ step_up_token: "raw" }), "raw_step_up_token_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ queued_step_up_token: "raw" }), "offline_high_risk_queue_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ properties: { phone_number: "invalid-fixture-phone-value" } }), "raw_phone_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ raw_device_secret: "secret" }), "raw_device_secret_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ unknown_problem_code: "auth.invalid_token" }), "unknown_auth_problem_code_requires_upgrade");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ otp: "invalid-fixture-otp-code" }), "raw_otp_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ target_id: "invalid-fixture-target-id" }), "raw_target_id_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ nonce: "invalid-fixture-nonce" }), "raw_nonce_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ webauthn_payload: { raw: "invalid-fixture-webauthn" } }), "raw_webauthn_payload_disallowed");
  assert.equal(apiGate.rejectV2026ClientAnalyticsPayload({ full_ip: "invalid-fixture-ip-address" }), "full_ip_disallowed");
});

test("V2-026 auth surface checks fail when invalid client analytics fixture stops exercising rejection", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-client-analytics-invalid-fail");
  const fixturePath = join(root, "packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json");
  const fixture = JSON.parse(await readFixture(fixturePath));
  fixture.invalid_events[0].payload = { storage_reference: "secure://step-up/token-ref" };
  await writeFile(fixturePath, `${JSON.stringify(fixture, null, 2)}\n`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const analyticsCheck = checks.find((check) => check.code === "API-LINT-V2-026-CLIENT-ANALYTICS-REJECTION");

  assert.equal(analyticsCheck?.status, "fail");
  assert(analyticsCheck.findings.some((finding) => /secure_storage_only/.test(finding.message)));
});

test("V2-026 auth surface checks reject phone-like values in invalid client analytics fixtures", async () => {
  const root = await v2026AuthFixtureRoot("zapna-v2-026-client-analytics-phone-like-fail");
  const fixturePath = join(root, "packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json");
  const fixture = JSON.parse(await readFixture(fixturePath));
  fixture.invalid_events.find((event) => event.name === "local_cache_raw_phone_rejection").payload.phone_number = "+91" + "98765" + "43210";
  await writeFile(fixturePath, `${JSON.stringify(fixture, null, 2)}\n`);

  const checks = await apiGate.collectV2026AuthSurfaceChecks(root, minimalV2026AuthOpenAPI());
  const analyticsCheck = checks.find((check) => check.code === "API-LINT-V2-026-CLIENT-ANALYTICS-REJECTION");

  assert.equal(analyticsCheck?.status, "fail");
  assert(analyticsCheck.findings.some((finding) => /phone-like value/.test(finding.message)));
});

test("classifies additive and breaking schema changes", () => {
  const baseline = openapiWithSchema({
    type: "object",
    required: ["id", "status"],
    properties: {
      id: { type: "string" },
      status: { type: "string", enum: ["active"], "x-zapna-enum-mode": "closed" },
    },
  });
  const additive = openapiWithSchema({
    type: "object",
    required: ["id", "status"],
    properties: {
      id: { type: "string" },
      status: { type: "string", enum: ["active"], "x-zapna-enum-mode": "closed" },
      note: { type: "string" },
    },
  });
  const breaking = openapiWithSchema({
    type: "object",
    required: ["id", "status", "note"],
    properties: {
      id: { type: "string" },
      status: { type: "string", enum: ["active", "removed"], "x-zapna-enum-mode": "closed" },
      note: { type: "string" },
    },
  });

  assert.equal(apiGate.classifyOpenAPIChange(baseline, additive, "V2-050").change_class, "additive");
  assert.equal(apiGate.classifyOpenAPIChange(baseline, breaking, "V2-050").change_class, "breaking");
});

test("V2-024 catalog kind primary image compatibility authority is Git-bound", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());

  assert.deepEqual(Object.keys(authority.fixture).sort(), [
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
  ]);
  assert.equal(authority.fixture.schema_version, "v2-024-catalog-compatibility-prechange.v1");
  assert.equal(
    authority.fixture.response_exception_id,
    "v2_024_catalog_compatibility_required_response_addition_v1",
  );
  assert.equal(
    authority.fixture.header_exception_id,
    "v2_024_catalog_publish_internal_api_version_header_migration_v1",
  );
  assert.equal(
    authority.fixture.request_exception_id,
    "v2_024_catalog_kind_primary_image_state_publish_request_migration_v1",
  );
  assert.equal(authority.fixture.source_head, "e83d210b4ab63aeb74098a44a9f7de4b0bfc2662");
  assert.deepEqual(authority.fixture.header_scope, {
    header: "X-Internal-API-Version",
    method: "POST",
    operation_id: "publishCatalog",
    path: "/v1/internal/catalog/publish",
    value: "1",
  });
  assert.deepEqual(authority.fixture.request_scope, {
    members: [
      "CatalogPublishListingInput.primary_image_state",
      "CatalogPublishProductInput.catalog_kind",
    ],
    method: "POST",
    operation_id: "publishCatalog",
    path: "/v1/internal/catalog/publish",
  });
  assert.match(authority.fixture.response_projection_sha256, /^sha256:[0-9a-f]{64}$/);
  assert.match(authority.fixture.header_projection_sha256, /^sha256:[0-9a-f]{64}$/);
  assert.match(authority.fixture.request_projection_sha256, /^sha256:[0-9a-f]{64}$/);
  assert.deepEqual(Object.keys(authority.fixture.source_sha256).sort(), ["service", "storefront"]);
});

test("V2-024 catalog kind primary image compatibility authority rejects fixture mutations", async () => {
  const root = join(tmpdir(), `zapna-v2-024-compat-authority-${Date.now()}`);
  await rm(root, { recursive: true, force: true });
  const cloned = spawnSync("git", ["clone", "-q", "--shared", process.cwd(), root], { encoding: "utf8" });
  assert.equal(cloned.status, 0, cloned.stderr);
  const fixturePath = "scripts/repo/fixtures/v2-024/catalog-compatibility-prechange.v1.json";
  await mkdir(join(root, "scripts/repo/fixtures/v2-024"), { recursive: true });
  const original = JSON.parse(await readFile(join(process.cwd(), fixturePath), "utf8"));
  const cases = [
    ["wrong source", (fixture) => {
      fixture.source_head = "0".repeat(40);
    }],
    ["wrong projection digest", (fixture) => {
      fixture.response_projection_sha256 = `sha256:${"0".repeat(64)}`;
    }],
    ["wrong header projection digest", (fixture) => {
      fixture.header_projection_sha256 = `sha256:${"0".repeat(64)}`;
    }],
    ["wrong source digest", (fixture) => {
      fixture.source_sha256.service = `sha256:${"0".repeat(64)}`;
    }],
    ["wrong header discriminator", (fixture) => {
      fixture.header_scope.header = "X-Other-Version";
    }],
    ["header in body scope", (fixture) => {
      fixture.request_scope.header = "X-Internal-API-Version";
    }],
    ["generic exception", (fixture) => {
      fixture.response_exception_id = "required_response_addition";
    }],
    ["generic header exception", (fixture) => {
      fixture.header_exception_id = "required_header_addition";
    }],
    ["extra authority", (fixture) => {
      fixture.emergency_exception = { approved: true };
    }],
  ];
  for (const [name, mutate] of cases) {
    const fixture = structuredClone(original);
    mutate(fixture);
    await writeFile(join(root, fixturePath), `${canonicalTestJSON(fixture)}\n`);
    await assert.rejects(
      apiGate.loadV2024CompatibilityAuthority(root),
      /V2-024|fixture|projection|scope/i,
      name,
    );
  }
  await writeFile(join(root, fixturePath), `${JSON.stringify(original, null, 2)}\n`);
  await assert.rejects(
    apiGate.loadV2024CompatibilityAuthority(root),
    /canonical JSON/i,
    "noncanonical fixture",
  );
});

test("V2-024 required response classifier preserves all frozen compatibility baselines", async () => {
  const expected = new Map([
    ["packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json", "9382b8ee1112e5e7eef5f7a95ac54eb7991aaea454d38738290e77a3e3ba4c10"],
    ["packages/api-contracts/openapi/core-service.v1.compat-baseline.json", "3f3ae13f5d469f2881234a0d942316bef60dfb77b607a9bf621f8965856071dd"],
    ["packages/api-contracts/openapi/core.v1.compat-baseline.json", "9382b8ee1112e5e7eef5f7a95ac54eb7991aaea454d38738290e77a3e3ba4c10"],
  ]);
  for (const [path, digest] of expected) {
    const actual = createHash("sha256").update(await readFile(join(process.cwd(), path))).digest("hex");
    assert.equal(actual, digest, path);
  }
});

test("V2-024 required response exception classifies exactly thirteen catalog kind primary image records", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const candidate = apiGate.createV2024RequiredResponseCandidate(authority.responseProjection);
  const result = await apiGate.classifyV2024RequiredResponseException(process.cwd(), candidate);

  assert.equal(result.change_class, "additive");
  assert.equal(result.required_response_exception_state, "applicable");
  assert.deepEqual(result.required_response_exception_ids, [
    "v2_024_catalog_compatibility_required_response_addition_v1",
  ]);
  assert.equal(result.required_response_exception_changes.length, 13);
  assert.equal(result.ordinary_compatibility_changes.length, 0);
  for (const change of result.required_response_exception_changes) {
    assert.equal(change.change_class, "additive");
    assert.equal(
      change.required_response_exception_id,
      "v2_024_catalog_compatibility_required_response_addition_v1",
    );
  }
});

test("V2-024 catalog kind primary image request mutation contains exactly two body members", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const candidate = apiGate.createV2024PublishRequestCandidate(authority.requestProjection);
  const result = await apiGate.classifyV2024PublishRequestMutation(process.cwd(), candidate);

  assert.equal(result.change_class, "breaking");
  assert.equal(result.publish_request_mutation_state, "exact");
  assert.equal(result.publish_request_mutation_changes.length, 2);
  assert.equal(result.ordinary_compatibility_changes.length, 0);
  for (const change of result.publish_request_mutation_changes) {
    assert.equal(change.change_class, "breaking");
  }
});

test("V2-024 catalog publish version header migration contains exactly one parameter", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const candidate = apiGate.createV2024PublishHeaderCandidate(authority.headerProjection);
  const result = await apiGate.classifyV2024PublishHeaderMutation(process.cwd(), candidate);

  assert.equal(result.change_class, "breaking");
  assert.equal(result.publish_header_mutation_state, "exact");
  assert.equal(result.publish_header_mutation_changes.length, 1);
  assert.equal(result.ordinary_compatibility_changes.length, 0);
  assert.match(result.publish_header_mutation_changes[0].message, /X-Internal-API-Version/);
});

test("V2-024 header and body classifiers reject a combined mutation under either exception", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const headerOnly = apiGate.createV2024PublishHeaderCandidate(authority.headerProjection);
  const combinedForHeader = apiGate.createV2024PublishRequestCandidate(headerOnly);
  const header = await apiGate.classifyV2024PublishHeaderMutation(
    process.cwd(),
    combinedForHeader,
  );
  assert.equal(header.publish_header_mutation_state, "blocked");
  assert.deepEqual(header.publish_header_mutation_changes, []);

  const bodyOnly = apiGate.createV2024PublishRequestCandidate(authority.requestProjection);
  const combinedForBody = apiGate.createV2024PublishHeaderCandidate(bodyOnly);
  const body = await apiGate.classifyV2024PublishRequestMutation(
    process.cwd(),
    combinedForBody,
  );
  assert.equal(body.publish_request_mutation_state, "blocked");
  assert.deepEqual(body.publish_request_mutation_changes, []);
});

test("V2-024 catalog kind primary image request migration blocks exact mutation without live evidence", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const candidate = apiGate.createV2024PublishRequestCandidate(authority.requestProjection);
  const result = await apiGate.classifyV2024PublishRequestMigration(process.cwd(), candidate);

  assert.equal(result.change_class, "breaking");
  assert.equal(result.publish_request_migration_state, "blocked");
  assert.deepEqual(result.publish_request_migration_ids, []);
  assert.deepEqual(result.publish_request_migration_changes, []);
  assert.match(result.blocking_reason, /evidence|X-Internal-API-Version/i);
});

test("V2-024 catalog kind primary image request migration requires canonical current evidence and header", async () => {
  const headerInventorySchema = JSON.parse(await readFile(
    join(process.cwd(), "packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.schema.json"),
    "utf8",
  ));
  const headerMigrationSchema = JSON.parse(await readFile(
    join(process.cwd(), "packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.schema.json"),
    "utf8",
  ));
  const bodyInventorySchema = JSON.parse(await readFile(
    join(process.cwd(), "packages/api-contracts/fixtures/v2-024/catalog-publish-body-consumer-inventory.schema.json"),
    "utf8",
  ));
  const bodyMigrationSchema = JSON.parse(await readFile(
    join(process.cwd(), "packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.schema.json"),
    "utf8",
  ));
  for (const schema of [
    headerInventorySchema,
    headerMigrationSchema,
    bodyInventorySchema,
    bodyMigrationSchema,
  ]) assert.equal(schema.additionalProperties, false);
  assert.equal(
    headerInventorySchema.properties.schema_version.const,
    "v2-024-catalog-publish-header-consumer-inventory.v1",
  );
  assert.equal(
    headerMigrationSchema.properties.schema_version.const,
    "v2-024-catalog-publish-header-migration.v1",
  );
  assert.equal(
    bodyInventorySchema.properties.schema_version.const,
    "v2-024-catalog-publish-body-consumer-inventory.v1",
  );
  assert.equal(
    bodyMigrationSchema.properties.schema_version.const,
    "v2-024-catalog-publish-body-migration.v1",
  );

  const fixture = await v2024CutoverFixtureRoot();
  const headerValid = await apiGate.validateV2024CatalogPublishHeaderCutover(fixture.root);
  assert.equal(headerValid.valid, true);
  assert.equal(headerValid.candidate_source_sha, fixture.headerMigration.candidate_source_sha);
  const valid = await apiGate.validateV2024CatalogPublishBodyCutover(fixture.root);
  assert.deepEqual(valid, {
    valid: true,
    inventory_sha256: fixture.migration.inventory_sha256,
    service_openapi_git_blob: fixture.migration.service_openapi_git_blob,
  });
  const authority = await apiGate.loadV2024CompatibilityAuthority(fixture.root);
  const candidate = apiGate.createV2024PublishRequestCandidate(authority.requestProjection);
  const applicable = await apiGate.classifyV2024PublishRequestMigration(fixture.root, candidate);
  assert.equal(applicable.publish_request_migration_state, "applicable");
  assert.equal(applicable.publish_request_migration_changes.length, 2);

  const zeroHeaderInventory = structuredClone(fixture.headerInventory);
  for (const environment of zeroHeaderInventory.environments) {
    environment.callers = [];
    environment.queue_worker_producers = [];
  }
  const zeroHeaderMigration = structuredClone(fixture.headerMigration);
  zeroHeaderMigration.inventory_sha256 = sha256Test(canonicalTestJSON(zeroHeaderInventory));
  await writeV2024HeaderEvidence(fixture.root, zeroHeaderInventory, zeroHeaderMigration);
  assert.equal(
    (await apiGate.validateV2024CatalogPublishHeaderCutover(fixture.root)).valid,
    true,
    "attested zero header consumers are valid",
  );
  const headerSchemaPath = join(
    fixture.root,
    "packages/api-contracts/fixtures/v2-024/catalog-publish-header-consumer-inventory.schema.json",
  );
  const headerSchemaText = await readFile(headerSchemaPath, "utf8");
  const hostileHeaderSchema = JSON.parse(headerSchemaText);
  hostileHeaderSchema.properties.environments.items.properties.callers.minItems = 1;
  await writeFile(headerSchemaPath, `${JSON.stringify(hostileHeaderSchema, null, 2)}\n`);
  const schemaDrift = await apiGate.validateV2024CatalogPublishHeaderCutover(fixture.root);
  assert.equal(schemaDrift.valid, false, "live cutover must enforce the declared schema");
  assert.match(schemaDrift.reason, /schema.*minItems/i);
  await writeFile(headerSchemaPath, headerSchemaText);
  await writeV2024HeaderEvidence(
    fixture.root,
    fixture.headerInventory,
    fixture.headerMigration,
  );

  const zeroBodyInventory = structuredClone(fixture.inventory);
  for (const environment of zeroBodyInventory.environments) {
    environment.callers = [];
    environment.queue_worker_producers = [];
  }
  const zeroBodyMigration = structuredClone(fixture.migration);
  zeroBodyMigration.inventory_sha256 = sha256Test(canonicalTestJSON(zeroBodyInventory));
  await writeV2024CutoverFixture(fixture.root, {
    service: fixture.service,
    inventory: zeroBodyInventory,
    migration: zeroBodyMigration,
  });
  assert.equal(
    (await apiGate.validateV2024CatalogPublishBodyCutover(fixture.root)).valid,
    true,
    "attested zero body consumers are valid",
  );
  await writeV2024CutoverFixture(fixture.root, {
    service: fixture.service,
    inventory: fixture.inventory,
    migration: fixture.migration,
  });

  const cases = [
    ["missing header", async ({ service }) => {
      service.paths["/v1/internal/catalog/publish"].post.parameters =
        service.paths["/v1/internal/catalog/publish"].post.parameters
          .filter((parameter) => parameter.name !== "X-Internal-API-Version");
    }, /X-Internal-API-Version/i],
    ["wrong header version", async ({ service }) => {
      service.paths["/v1/internal/catalog/publish"].post.parameters
        .find((parameter) => parameter.name === "X-Internal-API-Version").schema.enum = ["2"];
    }, /X-Internal-API-Version/i],
    ["unknown caller", async ({ inventory, migration }) => {
      inventory.environments[1].unregistered_callers_impossible = false;
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /caller|inventory/i],
    ["missing production attestation", async ({ inventory, migration }) => {
      delete inventory.environments[1].attestation;
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation|required/i],
    ["body top-level attestation after approval", async ({ inventory, migration }) => {
      inventory.attestation.approved_at =
        new Date(Date.parse(migration.approved_at) + 1_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*approval/i],
    ["body environment attestation after approval", async ({ inventory, migration }) => {
      inventory.environments[1].attestation.approved_at =
        new Date(Date.parse(migration.approved_at) + 1_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*approval/i],
    ["body collection after top-level attestation", async ({ inventory, migration }) => {
      inventory.attestation.approved_at =
        new Date(Date.parse(migration.approved_at) - 20_000).toISOString();
      inventory.collected_at =
        new Date(Date.parse(migration.approved_at) - 10_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*collection/i],
    ["body collection after environment attestation", async ({ inventory, migration }) => {
      inventory.environments[0].attestation.approved_at =
        new Date(Date.parse(migration.approved_at) - 20_000).toISOString();
      inventory.collected_at =
        new Date(Date.parse(migration.approved_at) - 10_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*collection/i],
    ["short telemetry", async ({ migration }) => {
      migration.telemetry.observed_duration_seconds = 60;
    }, /telemetry|retention/i],
    ["stale telemetry", async ({ migration }) => {
      migration.telemetry.window_started_at = new Date(Date.now() - 172_800_000).toISOString();
      migration.telemetry.window_ended_at = new Date(Date.now() - 169_200_000).toISOString();
      migration.telemetry.observed_duration_seconds = 3_600;
    }, /telemetry|stale/i],
    ["expired evidence", async ({ migration }) => {
      migration.expires_at = new Date(Date.now() - 60_000).toISOString();
    }, /expired/i],
    ["legacy body instance remains", async ({ migration }) => {
      migration.cutover_drain.legacy_body_instances = 1;
    }, /cutover|drain|instances/i],
    ["wrong candidate SHA", async ({ inventory, migration }) => {
      inventory.candidate_source_sha = "0".repeat(40);
      migration.candidate_source_sha = "0".repeat(40);
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /Git|source|SHA/i],
    ["wrong service OpenAPI blob", async ({ inventory, migration }) => {
      inventory.service_openapi_git_blob = "0".repeat(40);
      migration.service_openapi_git_blob = "0".repeat(40);
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /Git|OpenAPI|blob/i],
  ];

  for (const [name, mutate, reason] of cases) {
    const value = {
      service: structuredClone(fixture.service),
      inventory: structuredClone(fixture.inventory),
      migration: structuredClone(fixture.migration),
    };
    await mutate(value);
    await writeV2024CutoverFixture(fixture.root, value);
    const result = await apiGate.validateV2024CatalogPublishBodyCutover(fixture.root);
    assert.equal(result.valid, false, name);
    assert.match(result.reason, reason, name);
  }

  await writeV2024CutoverFixture(fixture.root, {
    service: fixture.service,
    inventory: fixture.inventory,
    migration: fixture.migration,
  });
  await writeFile(
    join(fixture.root, "packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.json"),
    `${JSON.stringify(fixture.migration, null, 2)}\n`,
  );
  const noncanonical = await apiGate.validateV2024CatalogPublishBodyCutover(fixture.root);
  assert.equal(noncanonical.valid, false);
  assert.match(noncanonical.reason, /canonical JSON/i);

  await rm(join(fixture.root, "packages/api-contracts/fixtures/v2-024/catalog-publish-body-migration.json"));
  const missing = await apiGate.validateV2024CatalogPublishBodyCutover(fixture.root);
  assert.equal(missing.valid, false);
  assert.match(missing.reason, /missing.*evidence/i);
});

test("V2-024 catalog publish header migration requires its own caller telemetry and headerless drain evidence", async () => {
  const fixture = await v2024CutoverFixtureRoot();
  const cases = [
    ["unknown header caller", ({ inventory, migration }) => {
      inventory.environments[0].unregistered_callers_impossible = false;
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /unknown callers|inventory|schema.*const/i],
    ["missing staging attestation", ({ inventory, migration }) => {
      delete inventory.environments[0].attestation;
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation|required/i],
    ["header top-level attestation after approval", ({ inventory, migration }) => {
      inventory.attestation.approved_at =
        new Date(Date.parse(migration.approved_at) + 1_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*approval/i],
    ["header environment attestation after approval", ({ inventory, migration }) => {
      inventory.environments[0].attestation.approved_at =
        new Date(Date.parse(migration.approved_at) + 1_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*approval/i],
    ["header collection after top-level attestation", ({ inventory, migration }) => {
      inventory.attestation.approved_at =
        new Date(Date.parse(migration.approved_at) - 20_000).toISOString();
      inventory.collected_at =
        new Date(Date.parse(migration.approved_at) - 10_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*collection/i],
    ["header collection after environment attestation", ({ inventory, migration }) => {
      inventory.environments[1].attestation.approved_at =
        new Date(Date.parse(migration.approved_at) - 20_000).toISOString();
      inventory.collected_at =
        new Date(Date.parse(migration.approved_at) - 10_000).toISOString();
      migration.inventory_sha256 = sha256Test(canonicalTestJSON(inventory));
    }, /attestation.*collection/i],
    ["short header telemetry", ({ migration }) => {
      migration.telemetry.observed_duration_seconds = 60;
    }, /telemetry|retention/i],
    ["headerless instance remains", ({ migration }) => {
      migration.cutover_drain.headerless_instances = 1;
    }, /headerless|cutover/i],
  ];
  for (const [name, mutate, reason] of cases) {
    const inventory = structuredClone(fixture.headerInventory);
    const migration = structuredClone(fixture.headerMigration);
    mutate({ inventory, migration });
    await writeV2024HeaderEvidence(fixture.root, inventory, migration);
    const result = await apiGate.validateV2024CatalogPublishHeaderCutover(fixture.root);
    assert.equal(result.valid, false, name);
    assert.match(result.reason, reason, name);
  }
  await rm(join(
    fixture.root,
    "packages/api-contracts/fixtures/v2-024/catalog-publish-header-migration.json",
  ));
  const missing = await apiGate.validateV2024CatalogPublishHeaderCutover(fixture.root);
  assert.equal(missing.valid, false);
  assert.match(missing.reason, /missing.*evidence/i);
});

test("V2-024 cutover plans keep accepted header evidence before body migration and final review", async () => {
  const [plan11, plan12, plan13, planIndex, spec] = await Promise.all([
    readFile("docs/plans/V2-024/V2-024-11-catalog-kind-primary-image-persistence-runtime.md", "utf8"),
    readFile("docs/plans/V2-024/V2-024-12-catalog-kind-primary-image-v2-050-integration.md", "utf8"),
    readFile("docs/plans/V2-024/V2-024-13-catalog-kind-primary-image-evidence-review.md", "utf8"),
    readFile("docs/plans/V2-050/V2-050-00-plan-index.md", "utf8"),
    readFile(
      "specs/V2-050-api-versioning-policy-deprecation-lifecycle-and-mobile-app-long-tail-support.md",
      "utf8",
    ),
  ]);

  const sequence = [
    "Plan 12A's classifier",
    "header-only Huma/runtime commit",
    "Accept canonical external header inventory",
    "Accept canonical external body preflight evidence",
    "Execute Plan 13 after the combined candidate exists",
  ];
  let previous = -1;
  for (const marker of sequence) {
    const current = plan12.indexOf(marker);
    assert.ok(current > previous, `missing or out-of-order V2-024 cutover marker: ${marker}`);
    previous = current;
  }

  assert.match(plan12, /full-service OpenAPI\/Huma request\s+enums/i);
  assert.match(plan12, /Generated public-client proof is limited to the closed response\s+unions/i);
  assert.doesNotMatch(plan12, /generated current-client request types/i);
  assert.match(plan13, /never\s+first supplies a prerequisite required to construct Plan 12B/i);
  assert.doesNotMatch(
    `${plan11}\n${plan12}\n${plan13}`,
    /normalized omission|explicit-equivalent replay|normalized-body canonicalizer/i,
  );
  assert.match(planIndex, /Plan 13 never first supplies a Plan 12B prerequisite/i);
  assert.match(spec, /Plan 13 re-verifies those accepted cutover checkpoints/i);
});

test("V2-024 catalog kind primary image required response exception rejects partial and broad mutations", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const exact = apiGate.createV2024RequiredResponseCandidate(authority.responseProjection);
  const cases = [
    ["partial", (value) => {
      delete value.storefront.components.schemas.CatalogListingProductResponse.properties.catalog_kind;
      value.storefront.components.schemas.CatalogListingProductResponse.required =
        value.storefront.components.schemas.CatalogListingProductResponse.required
          .filter((item) => item !== "catalog_kind");
    }],
    ["optional", (value) => {
      value.service.components.schemas.CatalogVisibilityListingResponse.required =
        value.service.components.schemas.CatalogVisibilityListingResponse.required
          .filter((item) => item !== "primary_image_state");
    }],
    ["wrong enum", (value) => {
      value.service.components.schemas.CatalogListingProductResponse.properties.catalog_kind.enum.push("other");
    }],
    ["open enum", (value) => {
      value.storefront.components.schemas.CatalogListingSummary.properties.primary_image_state[
        "x-zapna-enum-mode"
      ] = "open";
    }],
    ["unrelated response", (value) => {
      const schema = value.service.components.schemas.CatalogPublishApplyResponse;
      schema.properties.unrelated = { type: "string" };
      schema.required.push("unrelated");
    }],
    ["request drift", (value) => {
      value.service.components.schemas.CatalogPublishProductInput.properties.catalog_kind = {
        type: "string",
      };
    }],
    ["operation drift", (value) => {
      value.storefront.paths["/v1/catalog/listings"].get.operationId = "otherCatalogList";
    }],
    ["parameter drift", (value) => {
      value.service.paths["/v1/internal/catalog/publish"].post.parameters.push({
        in: "query",
        name: "catalog_kind",
        required: false,
        schema: { type: "string" },
      });
    }],
  ];

  for (const [name, mutate] of cases) {
    const candidate = structuredClone(exact);
    mutate(candidate);
    const result = await apiGate.classifyV2024RequiredResponseException(process.cwd(), candidate);
    assert.equal(result.change_class, "breaking", name);
    assert.equal(result.required_response_exception_state, "blocked", name);
    assert.deepEqual(result.required_response_exception_ids, [], name);
  }
});

test("V2-024 catalog kind primary image request migration rejects every mutation outside two body members", async () => {
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const exact = apiGate.createV2024PublishRequestCandidate(authority.requestProjection);
  const cases = [
    ["partial", (value) => {
      delete value.service.components.schemas.CatalogPublishProductInput.properties.catalog_kind;
      value.service.components.schemas.CatalogPublishProductInput.required =
        value.service.components.schemas.CatalogPublishProductInput.required
          .filter((item) => item !== "catalog_kind");
    }],
    ["optional", (value) => {
      value.service.components.schemas.CatalogPublishListingInput.required =
        value.service.components.schemas.CatalogPublishListingInput.required
          .filter((item) => item !== "primary_image_state");
    }],
    ["wrong enum", (value) => {
      value.service.components.schemas.CatalogPublishListingInput.properties.primary_image_state.enum.push("other");
    }],
    ["response drift", (value) => {
      value.service.components.schemas.CatalogPublishApplyResponse.properties.unrelated = {
        type: "string",
      };
    }],
    ["third request member", (value) => {
      value.service.components.schemas.CatalogPublishProductInput.properties.unrelated = {
        type: "string",
      };
      value.service.components.schemas.CatalogPublishProductInput.required.push("unrelated");
    }],
    ["wrong operation", (value) => {
      value.service.paths["/v1/internal/catalog/publish"].post.operationId = "otherPublish";
    }],
    ["emergency marker", (value) => {
      value.emergency_exception = { approved: true };
    }],
  ];

  for (const [name, mutate] of cases) {
    const candidate = structuredClone(exact);
    mutate(candidate);
    const result = await apiGate.classifyV2024PublishRequestMutation(process.cwd(), candidate);
    assert.equal(result.change_class, "breaking", name);
    assert.equal(result.publish_request_mutation_state, "blocked", name);
    assert.deepEqual(result.publish_request_mutation_changes, [], name);
  }
});

test("V2-024 deferred catalog publish header stays outside live compatibility", async () => {
  const service = JSON.parse(await readFile(
    join(process.cwd(), "packages/api-contracts/openapi/core-service.v1.openapi.json"),
    "utf8",
  ));
  assert.equal(
    service.paths["/v1/internal/catalog/publish"].post.parameters.some(
      (parameter) => parameter.in === "header" && parameter.name === "X-Internal-API-Version",
    ),
    false,
  );
  const checks = await apiGate.checkCompatibility(process.cwd(), "V2-024");
  const compat = checks.find((check) => check.code === "DRIFT-API-COMPAT");

  assert.equal(compat.status, "pass", compat.message);
  assert.equal(compat.v2_024_required_response_exception_state, "not_applicable");
  assert.deepEqual(compat.v2_024_required_response_exception_ids, []);
  assert.deepEqual(compat.v2_024_required_response_exception_changes, []);
  assert.equal(compat.v2_024_publish_header_migration_state, "not_applicable");
  assert.deepEqual(compat.v2_024_publish_header_migration_ids, []);
  assert.deepEqual(compat.v2_024_publish_header_migration_changes, []);
  assert.equal(compat.v2_024_publish_request_migration_state, "not_applicable");
  assert.deepEqual(compat.v2_024_publish_request_migration_ids, []);
  assert.deepEqual(compat.v2_024_publish_request_migration_changes, []);
});

test("V2-024 combined live header and body publication cannot bypass either evidence gate", async () => {
  const root = join(tmpdir(), `zapna-v2-024-combined-live-${Date.now()}`);
  await rm(root, { recursive: true, force: true });
  const cloned = spawnSync("git", ["clone", "-q", "--shared", process.cwd(), root], { encoding: "utf8" });
  assert.equal(cloned.status, 0, cloned.stderr);
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const service = JSON.parse(await readFile(servicePath, "utf8"));
  const combined = apiGate.createV2024PublishRequestCandidate({ service }).service;
  combined.paths["/v1/internal/catalog/publish"].post.parameters.push(v2024HeaderParameter());
  await writeFile(servicePath, `${JSON.stringify(combined, null, 2)}\n`);

  const checks = await apiGate.checkCompatibility(root, "V2-024");
  const compat = checks.find((check) => check.code === "DRIFT-API-COMPAT");
  assert.equal(compat.status, "fail");
  assert.equal(compat.v2_024_publish_header_migration_state, "blocked");
  assert.deepEqual(compat.v2_024_publish_header_migration_ids, []);
  assert.deepEqual(compat.v2_024_publish_header_migration_changes, []);
  assert.equal(compat.v2_024_publish_request_migration_state, "blocked");
  assert.deepEqual(compat.v2_024_publish_request_migration_ids, []);
  assert.deepEqual(compat.v2_024_publish_request_migration_changes, []);
});

test("V2-033 live import_kind compatibility reports exact named exception and preserved ordinary authority", async () => {
  const ledger = JSON.parse(await readFile(
    join(
      process.cwd(),
      "docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/verification-commands.json",
    ),
    "utf8",
  ));
  const historicalDigest = "sha256:4ad3c2af118da2c07f6b4e73c1d8057480c1b03c95cc513d50588afd97ddbb7d";
  for (const spec of ["V2-050", "V2-033"]) {
    const checks = await apiGate.checkCompatibility(process.cwd(), spec);
    const compat = checks.find((check) => check.code === "DRIFT-API-COMPAT");
    assert.equal(compat.status, "pass", `${spec}: ${compat.message}`);
    assert.equal(compat.required_response_exception_state, "applicable", spec);
    assert.deepEqual(compat.required_response_exception_ids, [
      "v2_033_import_kind_required_response_addition_v1",
    ]);
    assert.equal(compat.required_response_exception_changes.length, 8);
    const historical = ledger.compatibility_reports.find((report) => report.spec === spec);
    assert.ok(historical, `${spec}: sealed Plan 10 report is present`);
    assert.equal(historical.ordinary_compatibility_changes.length, 58, `${spec}: sealed Plan 10 row count`);
    assert.equal(historical.ordinary_compatibility_changes_sha256, historicalDigest, `${spec}: sealed Plan 10 digest`);
    assert.ok(
      compat.ordinary_compatibility_changes.length >= historical.ordinary_compatibility_changes.length,
      `${spec}: current ordinary ledger is a superset of sealed Plan 10 rows`,
    );
    assert.deepEqual(
      await apiGate.validateV2033OrdinaryCompatibilityAuthority(
        process.cwd(),
        spec,
        compat.ordinary_compatibility_changes,
      ),
      { valid: true, digest: historicalDigest },
      `${spec}: current ordinary ledger preserves sealed Plan 10 rows`,
    );
    for (const change of compat.required_response_exception_changes) {
      assert.equal(
        change.required_response_exception_id,
        "v2_033_import_kind_required_response_addition_v1",
      );
      assert.equal(change.change_class, "additive");
    }
  }
});

test("V2-033 ordinary compatibility authority rejects actual and ledger divergence", async () => {
  const ledgerPath =
    "docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception/verification-commands.json";
  const ledger = JSON.parse(await readFile(join(process.cwd(), ledgerPath), "utf8"));
  for (const report of ledger.compatibility_reports) {
    const valid = await apiGate.validateV2033OrdinaryCompatibilityAuthority(
      process.cwd(),
      report.spec,
      report.ordinary_compatibility_changes,
    );
    assert.deepEqual(valid, {
      valid: true,
      digest: "sha256:4ad3c2af118da2c07f6b4e73c1d8057480c1b03c95cc513d50588afd97ddbb7d",
    });
    const additiveSuperset = [
      ...report.ordinary_compatibility_changes,
      {
        surface: "service",
        change_class: "additive",
        message: "POST /v1/catalog-import/runs was added",
        path: "/v1/catalog-import/runs",
        compatibility_exempt: false,
      },
    ];
    const supersetValid = await apiGate.validateV2033OrdinaryCompatibilityAuthority(
      process.cwd(),
      report.spec,
      additiveSuperset,
    );
    assert.deepEqual(supersetValid, valid);
    const missing = await apiGate.validateV2033OrdinaryCompatibilityAuthority(
      process.cwd(),
      report.spec,
      report.ordinary_compatibility_changes.slice(1),
    );
    assert.equal(missing.valid, false);
    const mutated = structuredClone(report.ordinary_compatibility_changes);
    mutated[0] = { ...mutated[0], message: `${mutated[0].message} (mutated)` };
    const mutatedRow = await apiGate.validateV2033OrdinaryCompatibilityAuthority(
      process.cwd(),
      report.spec,
      mutated,
    );
    assert.equal(mutatedRow.valid, false);
  }

  const root = join(tmpdir(), "zapna-v2-033-plan10-ordinary-authority");
  await rm(root, { recursive: true, force: true });
  await mkdir(join(root, "docs/release/production-readiness/v2-050/reviews/09-v2-033-required-response-exception"), { recursive: true });
  ledger.compatibility_reports[0].ordinary_compatibility_changes_sha256 = "sha256:" + "0".repeat(64);
  await writeFile(join(root, ledgerPath), JSON.stringify(ledger));
  const tampered = await apiGate.validateV2033OrdinaryCompatibilityAuthority(
    root,
    "V2-050",
    ledger.compatibility_reports[0].ordinary_compatibility_changes,
  );
  assert.equal(tampered.valid, false);
});

test("V2-033 import_kind required-response exception fixture is Git-bound canonical authority", async () => {
  const authority = await apiGate.loadV2033RequiredResponseAuthority(process.cwd());

  assert.deepEqual(Object.keys(authority.fixture).sort(), [
    "exception_id",
    "plan_27_reviewed_head",
    "projection_sha256",
    "schema_version",
    "service",
    "storefront",
  ]);
  assert.equal(authority.fixture.schema_version, "v2-033-import-kind-required-response-prechange.v1");
  assert.equal(authority.fixture.exception_id, "v2_033_import_kind_required_response_addition_v1");
  assert.equal(authority.fixture.plan_27_reviewed_head, "b39431b33af49f3ebb6a076e2e35c3c7ceb6843e");
  assert.match(authority.fixture.projection_sha256, /^sha256:[0-9a-f]{64}$/);
  assert.deepEqual(authority.fixture.service, authority.projection.service);
  assert.deepEqual(authority.fixture.storefront, authority.projection.storefront);
});

test("required-response exception classifies exactly eight V2-033 import_kind additions", async () => {
  const authority = await apiGate.loadV2033RequiredResponseAuthority(process.cwd());
  const candidate = apiGate.createV2033ImportKindCandidate(authority.projection);
  const result = await apiGate.classifyV2033RequiredResponseException(process.cwd(), candidate);

  assert.equal(result.change_class, "additive");
  assert.equal(result.required_response_exception_state, "applicable");
  assert.deepEqual(result.required_response_exception_ids, [
    "v2_033_import_kind_required_response_addition_v1",
  ]);
  assert.equal(result.required_response_exception_changes.length, 8);
  assert.equal(result.ordinary_compatibility_changes.length, 0);
  for (const item of result.required_response_exception_changes) {
    assert.equal(item.change_class, "additive");
    assert.equal(
      item.required_response_exception_id,
      "v2_033_import_kind_required_response_addition_v1",
    );
    assert.match(item.message, /\.import_kind was added as required$/);
    assert.equal(item.compatibility_exempt, false);
  }
  for (const [surface, method, path, responseStatus] of [
    ["service", "post", "/v1/imports/parse-runs", "201"],
    ["service", "get", "/v1/imports/parse-runs/{parse_run_id}", "200"],
    ["service", "get", "/v1/imports/parse-runs/{parse_run_id}/rows", "200"],
    ["service", "get", "/v1/internal/imports/parse-runs/{parse_run_id}/sample", "200"],
    ["service", "get", "/v1/internal/imports/parse-runs/{parse_run_id}/handoff", "200"],
    ["storefront", "post", "/v1/imports/parse-runs", "201"],
    ["storefront", "get", "/v1/imports/parse-runs/{parse_run_id}", "200"],
    ["storefront", "get", "/v1/imports/parse-runs/{parse_run_id}/rows", "200"],
  ]) {
    const operation = candidate[surface].paths[path][method];
    assert.equal(operation["x-zapna-example"].import_kind, "stock_sheet");
    assert.equal(
      operation.responses[responseStatus].content["application/json"].example.data.import_kind,
      "stock_sheet",
    );
  }
});

test("V2-033 target projection isolates closure drift and rejects hostile target placement", async () => {
  const authority = await apiGate.loadV2033RequiredResponseAuthority(process.cwd());
  const exact = apiGate.createV2033ImportKindCandidate(authority.projection);
  const expected = apiGate.projectV2033RequiredResponseTargets(exact);
  assert.equal(expected.length, 8);

  const noisy = structuredClone(exact);
  const problemEnvelope = noisy.service.components.schemas.ProblemEnvelope;
  assert.ok(problemEnvelope?.properties?.code?.enum, "V2-033 target projection must include ProblemEnvelope closure");
  problemEnvelope.properties.code.enum.push("catalog.import.apply");
  const noisyBefore = structuredClone(noisy);
  assert.deepEqual(apiGate.projectV2033RequiredResponseTargets(noisy), expected);
  assert.deepEqual(noisy, noisyBefore, "target projection must not mutate unrelated closure");

  const wrongEnum = structuredClone(exact);
  wrongEnum.service.components.schemas.ImportParseRunRowsData.properties.import_kind.enum.push("unknown");
  assert.notDeepEqual(apiGate.projectV2033RequiredResponseTargets(wrongEnum), expected);

  const wrongOrder = structuredClone(exact);
  const summaryRequired = wrongOrder.service.components.schemas.ImportParseRunSummary.required;
  summaryRequired.push(summaryRequired.splice(summaryRequired.indexOf("import_kind"), 1)[0]);
  assert.throws(
    () => apiGate.projectV2033RequiredResponseTargets(wrongOrder),
    /wrong required index/,
  );

  const wrongRouteExample = structuredClone(exact);
  wrongRouteExample.service.paths["/v1/imports/parse-runs"].post["x-zapna-example"].import_kind =
    "fresh_produce_sheet";
  assert.notDeepEqual(apiGate.projectV2033RequiredResponseTargets(wrongRouteExample), expected);

  const wrongResponseExample = structuredClone(exact);
  wrongResponseExample.storefront.paths["/v1/imports/parse-runs"].post.responses["201"]
    .content["application/json"].example.data.import_kind = "unknown";
  assert.notDeepEqual(apiGate.projectV2033RequiredResponseTargets(wrongResponseExample), expected);

  const extraPlacement = structuredClone(exact);
  extraPlacement.service.components.schemas.CursorPayload = {
    type: "object",
    properties: { import_kind: { type: "string" } },
  };
  assert.throws(
    () => apiGate.projectV2033RequiredResponseTargets(extraPlacement),
    /unexpected import_kind placement/,
  );
});

test("required-response exception rejects partial broad hostile and metadata drift", async () => {
  const authority = await apiGate.loadV2033RequiredResponseAuthority(process.cwd());
  const exact = apiGate.createV2033ImportKindCandidate(authority.projection);
  const cases = [
    ["partial set", (value) => {
      delete value.storefront.components.schemas.ImportParseRunCreated.properties.import_kind;
      value.storefront.components.schemas.ImportParseRunCreated.required =
        value.storefront.components.schemas.ImportParseRunCreated.required.filter((item) => item !== "import_kind");
    }],
    ["optional field", (value) => {
      value.service.components.schemas.ImportParseRunSummary.required =
        value.service.components.schemas.ImportParseRunSummary.required.filter((item) => item !== "import_kind");
    }],
    ["wrong type", (value) => {
      value.service.components.schemas.ImportParseRunRowsData.properties.import_kind.type = "integer";
    }],
    ["third enum", (value) => {
      value.service.components.schemas.ImportParseRunSample.properties.import_kind.enum.push("unknown");
    }],
    ["missing enum", (value) => {
      delete value.service.components.schemas.ImportParseRunSample.properties.import_kind.enum;
    }],
    ["missing enum mode", (value) => {
      delete value.storefront.components.schemas.ImportParseRunSummary.properties.import_kind["x-zapna-enum-mode"];
    }],
    ["open enum", (value) => {
      value.service.components.schemas.ImportParseRunHandoff.properties.import_kind["x-zapna-enum-mode"] = "open";
    }],
    ["request placement", (value) => {
      const schema = value.service.components.schemas.CreateImportParseRunRequest;
      schema.properties.import_kind = { type: "string" };
      schema.required.push("import_kind");
    }],
    ["parameter placement", (value) => {
      value.storefront.paths["/v1/imports/parse-runs/{parse_run_id}"].get.parameters.push({
        name: "import_kind",
        in: "query",
        required: false,
        schema: { type: "string" },
      });
    }],
    ["header parameter placement", (value) => {
      value.storefront.paths["/v1/imports/parse-runs/{parse_run_id}"].get.parameters.push({
        name: "X-Import-Kind",
        in: "header",
        required: false,
        schema: { type: "string" },
      });
    }],
    ["path parameter placement", (value) => {
      value.storefront.paths["/v1/imports/parse-runs/{parse_run_id}"].get.parameters.push({
        name: "import_kind",
        in: "path",
        required: true,
        schema: { type: "string" },
      });
    }],
    ["cursor placement", (value) => {
      value.storefront.components.schemas.CursorPayload = {
        type: "object",
        properties: { import_kind: { type: "string" } },
      };
    }],
    ["job placement", (value) => {
      value.service.components.schemas.RiverJobPayload = {
        type: "object",
        properties: { import_kind: { type: "string" } },
      };
    }],
    ["row placement", (value) => {
      value.service.components.schemas.ImportParseRunSampleRow.properties.import_kind = { type: "string" };
    }],
    ["existing property drift", (value) => {
      value.service.components.schemas.ImportParseRunCreated.properties.parse_run_id.type = "integer";
    }],
    ["response status", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.responses["202"] =
        value.service.paths["/v1/imports/parse-runs"].post.responses["201"];
      delete value.service.paths["/v1/imports/parse-runs"].post.responses["201"];
    }],
    ["route example divergence", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post["x-zapna-example"].import_kind =
        "fresh_produce_sheet";
    }],
    ["response example invalid kind", (value) => {
      value.storefront.paths["/v1/imports/parse-runs"].post.responses["201"]
        .content["application/json"].example.data.import_kind = "unknown";
    }],
    ["operation id", (value) => {
      value.storefront.paths["/v1/imports/parse-runs"].post.operationId = "genericCreate";
    }],
    ["method removal", (value) => {
      delete value.storefront.paths["/v1/imports/parse-runs"].post;
    }],
    ["path removal", (value) => {
      delete value.service.paths["/v1/internal/imports/parse-runs/{parse_run_id}/sample"];
    }],
    ["security", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.security = [];
    }],
    ["description", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.description = "hostile";
    }],
    ["tags", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.tags = ["hostile"];
    }],
    ["deprecation", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.deprecated = true;
    }],
    ["operation metadata", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.summary = "hostile drift";
    }],
    ["request body drift", (value) => {
      value.service.paths["/v1/imports/parse-runs"].post.requestBody.required = false;
    }],
    ["reachable schema drift", (value) => {
      value.service.components.schemas.CreateImportParseRunEnvelope.description = "hostile";
    }],
    ["unrelated required response", (value) => {
      const schema = value.storefront.components.schemas.ImportParseRunCreated;
      schema.properties.unrelated = { type: "string" };
      schema.required.push("unrelated");
    }],
    ["generic exception id", (value) => {
      value.exception_id = "required_response_addition";
    }],
    ["emergency evidence", (value) => {
      value.emergency_exception = { approved: true };
      delete value.service.components.schemas.ImportParseRunHandoff.properties.import_kind;
    }],
  ];

  for (const [name, mutate] of cases) {
    const candidate = structuredClone(exact);
    mutate(candidate);
    const result = await apiGate.classifyV2033RequiredResponseException(process.cwd(), candidate);
    assert.equal(result.change_class, "breaking", name);
    assert.equal(result.required_response_exception_state, "blocked", name);
    assert.deepEqual(result.required_response_exception_ids, [], name);
    assert.equal(
      result.required_response_exception_changes.some((item) =>
        item.required_response_exception_id === "v2_033_import_kind_required_response_addition_v1"),
      false,
      name,
    );
  }
});

test("required-response exception rejects self-consistent source-divergent fixture authority", async () => {
  const root = join(tmpdir(), `zapna-v2-033-authority-${Date.now()}`);
  await rm(root, { recursive: true, force: true });
  const cloned = spawnSync("git", ["clone", "-q", "--shared", process.cwd(), root], { encoding: "utf8" });
  assert.equal(cloned.status, 0, cloned.stderr);
  const fixturePath = join(root, "scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json");
  await mkdir(join(root, "scripts/repo/fixtures/v2-033"), { recursive: true });
  await rm(fixturePath, { force: true });
  const original = JSON.parse(await readFile(
    join(process.cwd(), "scripts/repo/fixtures/v2-033/import-kind-required-response-prechange.v1.json"),
    "utf8",
  ));
  await assert.rejects(
    apiGate.loadV2033RequiredResponseAuthority(root),
    /ENOENT|no such file/i,
    "missing fixture",
  );
  await writeFile(fixturePath, "{");
  await assert.rejects(
    apiGate.loadV2033RequiredResponseAuthority(root),
    /invalid|unterminated|expected string/i,
    "malformed fixture",
  );
  await writeFile(fixturePath, "{\"schema_version\":\"a\",\"schema_version\":\"b\"}");
  await assert.rejects(
    apiGate.loadV2033RequiredResponseAuthority(root),
    /duplicate object key/i,
    "duplicate fixture key",
  );
  await writeFile(fixturePath, "{\"schema_version\":\"\\ud800\"}");
  await assert.rejects(
    apiGate.loadV2033RequiredResponseAuthority(root),
    /I-JSON rejects lone high surrogate/i,
    "non-I-JSON fixture",
  );
  const badDigest = structuredClone(original);
  badDigest.projection_sha256 = `sha256:${"0".repeat(64)}`;
  await writeFile(fixturePath, `${canonicalTestJSON(badDigest)}\n`);
  await assert.rejects(
    apiGate.loadV2033RequiredResponseAuthority(root),
    /projection or digest/i,
    "projection digest mismatch",
  );
  const cases = [
    ["extra top-level field", (fixture) => {
      fixture.generic_exception = true;
    }],
    ["self-consistent projection mutation", (fixture) => {
      fixture.service.info.title = "source-divergent";
    }],
    ["incomplete reference closure", (fixture) => {
      delete fixture.service.components.schemas.ImportParseRunCreated;
    }],
    ["different valid Git head", (fixture) => {
      fixture.plan_27_reviewed_head = spawnSync("git", ["rev-parse", "HEAD"], {
        cwd: root,
        encoding: "utf8",
      }).stdout.trim();
    }],
  ];

  for (const [name, mutate] of cases) {
    const fixture = structuredClone(original);
    mutate(fixture);
    fixture.projection_sha256 = `sha256:${createHash("sha256")
      .update(canonicalTestJSON({ service: fixture.service, storefront: fixture.storefront }))
      .digest("hex")}`;
    await writeFile(fixturePath, `${canonicalTestJSON(fixture)}\n`);
    await assert.rejects(
      apiGate.loadV2033RequiredResponseAuthority(root),
      /top-level|identity|reviewed-head|projection|digest|Git objects/i,
      name,
    );
  }
});

test("classifies OpenAPI parameter additions, removals, schema changes, and requiredness changes", () => {
  const cases = [
    {
      name: "required query parameter addition",
      baseline: openapiWithParameters([]),
      current: openapiWithParameters([{ name: "store_id", in: "query", required: true, schema: { type: "string", format: "uuid" } }]),
      pattern: /query parameter store_id was added as required/,
    },
    {
      name: "required header parameter addition",
      baseline: openapiWithParameters([]),
      current: openapiWithParameters([{ name: "X-Zapna-Tenant-ID", in: "header", required: true, schema: { type: "string", format: "uuid" } }]),
      pattern: /header parameter X-Zapna-Tenant-ID was added as required/,
    },
    {
      name: "path parameter removal",
      baseline: openapiWithParameters([{ name: "order_id", in: "path", required: true, schema: { type: "string" } }]),
      current: openapiWithParameters([]),
      pattern: /path parameter order_id was removed/,
    },
    {
      name: "query parameter schema change",
      baseline: openapiWithParameters([{ name: "cursor", in: "query", required: false, schema: { type: "string" } }]),
      current: openapiWithParameters([{ name: "cursor", in: "query", required: false, schema: { type: "integer" } }]),
      pattern: /query parameter cursor schema field type, format, or unit changed/,
    },
    {
      name: "header parameter requiredness change",
      baseline: openapiWithParameters([{ name: "X-Zapna-Preview", in: "header", required: false, schema: { type: "string" } }]),
      current: openapiWithParameters([{ name: "X-Zapna-Preview", in: "header", required: true, schema: { type: "string" } }]),
      pattern: /header parameter X-Zapna-Preview requiredness changed/,
    },
    {
      name: "path parameter schema change",
      baseline: openapiWithParameters([{ name: "order_id", in: "path", required: true, schema: { type: "string" } }]),
      current: openapiWithParameters([{ name: "order_id", in: "path", required: true, schema: { type: "integer" } }]),
      pattern: /path parameter order_id schema field type, format, or unit changed/,
    },
  ];

  for (const item of cases) {
    const classification = apiGate.classifyOpenAPIChange(item.baseline, item.current, "V2-050");
    assert.equal(classification.change_class, "breaking", item.name);
    assert.match(classification.changes.map((change) => change.message).join("\n"), item.pattern, item.name);
  }
});

test("old-client fixture gate verifies required compatibility cases", async () => {
  const root = join(tmpdir(), "zapna-old-client-fixtures");
  await writeOldClientFixture(root);

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "pass");
});

test("old-client fixture parses all V2-033 required responses through sealed client adapter", async () => {
  const root = process.cwd();
  const fixture = JSON.parse(await readFile(
    join(root, "packages/api-contracts/fixtures/old-client-compatibility.v1.json"),
    "utf8",
  ));
  const operations = fixture.v2_033_required_response_additions
    .map((item) => item.operation_id)
    .sort();
  assert.deepEqual(operations, [
    "createImportParseRun",
    "getImportParseRun",
    "listImportParseRunRows",
  ]);
  assert.deepEqual(
    fixture.v2_033_required_response_additions.map((item) => [
      item.operation_id,
      item.method,
      item.path,
      item.response_status,
    ]),
    [
      ["createImportParseRun", "POST", "/v1/imports/parse-runs", 201],
      ["getImportParseRun", "GET", "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444", 200],
      ["listImportParseRunRows", "GET", "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444/rows", 200],
    ],
  );

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);
  assert.equal(check.status, "pass", check.message);

  const sealedBytes = await readFile(
    join(root, "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs"),
  );
  assert.equal(
    createHash("sha256").update(sealedBytes).digest("hex"),
    "7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a",
  );
  const adapterSource = await readFile(
    join(root, "packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs"),
    "utf8",
  );
  assert.equal(adapterSource.includes("import_kind"), false);
  assert.equal(adapterSource.includes("JSON.parse"), false);
  assert.match(adapterSource, /status: fixture\.response_status/);
});

test("old-client fixture parses all V2-033 hostile omissions and authority attempts fail closed", async () => {
  const sourceRoot = process.cwd();
  const mutations = [
    ["missing case", (fixture) => fixture.v2_033_required_response_additions.pop()],
    ["missing kind", (fixture) => delete fixture.v2_033_required_response_additions[0].current_response.data.import_kind],
    ["invalid kind", (fixture) => {
      fixture.v2_033_required_response_additions[1].current_response.data.import_kind = "unknown";
    }],
    ["request authority", (fixture) => {
      fixture.v2_033_required_response_additions[0].old_client_request_body.import_kind = "stock_sheet";
    }],
    ["observed old knowledge", (fixture) => {
      fixture.v2_033_required_response_additions[2].expected_old_client_observation.import_kind = "stock_sheet";
    }],
    ["method drift", (fixture) => {
      fixture.v2_033_required_response_additions[0].method = "GET";
    }],
    ["path drift", (fixture) => {
      fixture.v2_033_required_response_additions[1].path = "/v1/imports/parse-runs/other";
    }],
    ["response status drift", (fixture) => {
      fixture.v2_033_required_response_additions[0].response_status = 200;
    }],
  ];
  for (const [name, mutate] of mutations) {
    const root = join(tmpdir(), `zapna-v2-033-old-client-${name.replaceAll(" ", "-")}`);
    await rm(root, { recursive: true, force: true });
    await mkdir(join(root, "packages/api-contracts"), { recursive: true });
    await cp(
      join(sourceRoot, "packages/api-contracts/fixtures"),
      join(root, "packages/api-contracts/fixtures"),
      { recursive: true },
    );
    const fixturePath = join(root, "packages/api-contracts/fixtures/old-client-compatibility.v1.json");
    const fixture = JSON.parse(await readFile(fixturePath, "utf8"));
    mutate(fixture);
    await writeFile(fixturePath, JSON.stringify(fixture));

    const check = await apiGate.checkOldClientCompatibilityFixtures(root);
    assert.equal(check.status, "fail", name);
    assert.match(check.message, /V2-033|v2_033|import_kind|operation IDs|observation|method|path|status/i, name);
  }
});

test("old-client fixture gate requires executable supported old generated client parsers", async () => {
  const root = join(tmpdir(), "zapna-old-client-executable-missing");
  await writeOldClientFixture(root, { supported_old_clients: [] });

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "fail");
  assert.match(check.message, /supported_old_clients/);
});

test("old-client fixture gate rejects parser-only modules without a frozen generated client runner", async () => {
  const root = join(tmpdir(), "zapna-old-client-parser-only-module");
  await writeOldClientFixture(root, {
    supported_old_clients: [
      {
        client_package_version: "1.0.0",
        parser_module: "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs",
        fixtures: [
          {
            name: "parse-unknown-response-fields",
            source_category: "unknown_optional_response_fields",
            source_name: "unknown",
            expected_result: { decision: "supported", schema_version: "1.1.0" },
          },
        ],
      },
    ],
  });

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "fail");
  assert.match(check.message, /frozen generated client/i);
});

test("old-client fixture gate rejects generated-client snapshots without the frozen client public surface", async () => {
  const root = join(tmpdir(), "zapna-old-client-marker-only-module");
  await writeOldClientFixture(root);
  await writeFile(join(root, "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs"), `export const OLD_GENERATED_CLIENT_SNAPSHOT = {
  package_name: "@zapna/api-client-ts",
  package_version: "1.0.0",
  generated_client_snapshot: true,
  api_major: 1,
  generated_core_sha256: "sha256:test",
  public_exports: [
    "API_CLIENT_VERSION",
    "createZapnaApiClient",
    "metadataFromResponse",
    "blockKindForStatus",
  ],
  exercised_behaviors: [
    "unknown_optional_response_fields",
    "new_optional_request_defaults",
    "deprecated_route_headers",
    "sunset_route_problems",
    "blocked_client_problems",
  ],
};

export function createOldGeneratedClientFixtureRunner() {
  return {
    async executeFixture(fixture) {
      switch (fixture.kind) {
        case "unknown_optional_response_fields":
          return { decision: fixture.current_response.data.decision, schema_version: fixture.current_response.meta.schema_version };
        case "new_optional_request_defaults":
          return { update_channel: fixture.server_defaulted_body.update_channel };
        case "deprecated_route_headers":
          return { route_status: fixture.client_warning_metadata.route_status };
        case "sunset_route_problems":
          return { status: fixture.status, successor: fixture.problem.meta.successor, migration_doc: fixture.problem.meta.migration_doc };
        case "blocked_client_problems":
          return { status: fixture.status, support_route: fixture.support_route };
        default:
          throw new Error(\`unsupported old-client fixture kind \${fixture.kind}\`);
      }
    },
  };
}
`);

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "fail");
  assert.match(check.message, /frozen generated client public surface/i);
});

test("old-client fixture gate requires mandatory categories", async () => {
  const root = join(tmpdir(), "zapna-old-client-empty-fixtures");
  await mkdir(join(root, "packages/api-contracts/fixtures"), { recursive: true });
  await writeFile(join(root, "packages/api-contracts/fixtures/old-client-compatibility.v1.json"), JSON.stringify({ schema_version: "old-client-compatibility-fixtures.v1" }));

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "fail");
  assert.match(check.message, /unknown_optional_response_fields/);
  assert.match(check.message, /blocked_client_problems/);
});

test("old-client support windows stay open until two compatible production cycles exist", async () => {
  const root = join(tmpdir(), "zapna-old-client-support-open");
  await writeOldClientFixture(root, {
    support_windows: [
      {
        name: "missing-second-compatible-release",
        policy_or_route_support_started_at: "2026-01-01T00:00:00.000Z",
        production_releases: [
          { production_release_sequence: 1, released_at: "2026-07-01T00:00:00.000Z", compatible: true, api_client_version: "1.0.0" },
        ],
        expected_support_until_at: "2026-06-30T00:00:00.000Z",
      },
    ],
  });

  const check = await apiGate.checkOldClientCompatibilityFixtures(root);

  assert.equal(check.status, "fail");
  assert.match(check.message, /expected_support_continues=true/);
});

test("API change trailer gate rejects understated declarations", () => {
  const previousPaths = process.env.API_GATE_CHANGED_PATHS;
  const previousTrailer = process.env.API_CHANGE_TRAILER;
  process.env.API_GATE_CHANGED_PATHS = "services/core/internal/api/openapi.go";
  process.env.API_CHANGE_TRAILER = "Api-Change: patch";
  try {
    const check = apiGate.apiChangeTrailerCheck(process.cwd(), "breaking", false);
    assert.equal(check.status, "fail");
    assert.match(check.message, /understates/);
  } finally {
    restoreEnv("API_GATE_CHANGED_PATHS", previousPaths);
    restoreEnv("API_CHANGE_TRAILER", previousTrailer);
  }
});

test("API change trailer gate fails closed in CI when diff context is unavailable", () => {
  const previousActions = process.env.GITHUB_ACTIONS;
  const previousBase = process.env.GITHUB_BASE_REF;
  const previousBaseRef = process.env.API_GATE_BASE_REF;
  const previousPaths = process.env.API_GATE_CHANGED_PATHS;
  process.env.GITHUB_ACTIONS = "true";
  delete process.env.GITHUB_BASE_REF;
  delete process.env.API_GATE_BASE_REF;
  delete process.env.API_GATE_CHANGED_PATHS;
  try {
    const check = apiGate.apiChangeTrailerCheck(join(tmpdir(), "missing-git-root"), "additive", false);
    assert.equal(check.status, "fail");
    assert.match(check.message, /diff context/);
  } finally {
    restoreEnv("GITHUB_ACTIONS", previousActions);
    restoreEnv("GITHUB_BASE_REF", previousBase);
    restoreEnv("API_GATE_BASE_REF", previousBaseRef);
    restoreEnv("API_GATE_CHANGED_PATHS", previousPaths);
  }
});

test("API change trailer gate audits every API-surface commit in a CI range", async () => {
  const root = await createGitFixture("zapna-api-trailer-range-missing");
  const base = git(root, ["rev-parse", "HEAD"]);
  await writeFile(join(root, "services/core/internal/api/openapi.go"), "package api\n");
  git(root, ["add", "services/core/internal/api/openapi.go"]);
  git(root, ["commit", "-m", "change api without trailer"]);
  await mkdir(join(root, "docs"), { recursive: true });
  await writeFile(join(root, "docs/readme.md"), "docs\n");
  git(root, ["add", "docs/readme.md"]);
  git(root, ["commit", "-m", "document change\n\nApi-Change: additive"]);

  const previousActions = process.env.GITHUB_ACTIONS;
  const previousBaseRef = process.env.API_GATE_BASE_REF;
  const previousHeadRef = process.env.API_GATE_HEAD_REF;
  const previousPaths = process.env.API_GATE_CHANGED_PATHS;
  const previousTrailer = process.env.API_CHANGE_TRAILER;
  process.env.GITHUB_ACTIONS = "true";
  process.env.API_GATE_BASE_REF = base;
  process.env.API_GATE_HEAD_REF = "HEAD";
  delete process.env.API_GATE_CHANGED_PATHS;
  delete process.env.API_CHANGE_TRAILER;
  try {
    const check = apiGate.apiChangeTrailerCheck(root, "additive", false);
    assert.equal(check.status, "fail");
    assert.match(check.message, /missing/);
    assert.equal(check.declared_trailers.length, 1);
    assert.equal(check.declared_trailers[0].declared_trailer, null);
  } finally {
    restoreEnv("GITHUB_ACTIONS", previousActions);
    restoreEnv("API_GATE_BASE_REF", previousBaseRef);
    restoreEnv("API_GATE_HEAD_REF", previousHeadRef);
    restoreEnv("API_GATE_CHANGED_PATHS", previousPaths);
    restoreEnv("API_CHANGE_TRAILER", previousTrailer);
  }
});

test("API change trailer gate passes when API-surface CI range commits carry adequate trailers", async () => {
  const root = await createGitFixture("zapna-api-trailer-range-present");
  const base = git(root, ["rev-parse", "HEAD"]);
  await writeFile(join(root, "services/core/internal/api/openapi.go"), "package api\n");
  git(root, ["add", "services/core/internal/api/openapi.go"]);
  git(root, ["commit", "-m", "change api\n\nApi-Change: additive"]);

  const previousActions = process.env.GITHUB_ACTIONS;
  const previousBaseRef = process.env.API_GATE_BASE_REF;
  const previousHeadRef = process.env.API_GATE_HEAD_REF;
  const previousPaths = process.env.API_GATE_CHANGED_PATHS;
  const previousTrailer = process.env.API_CHANGE_TRAILER;
  process.env.GITHUB_ACTIONS = "true";
  process.env.API_GATE_BASE_REF = base;
  process.env.API_GATE_HEAD_REF = "HEAD";
  delete process.env.API_GATE_CHANGED_PATHS;
  delete process.env.API_CHANGE_TRAILER;
  try {
    const check = apiGate.apiChangeTrailerCheck(root, "additive", false);
    assert.equal(check.status, "pass");
    assert.equal(check.declared_trailer, "additive");
  } finally {
    restoreEnv("GITHUB_ACTIONS", previousActions);
    restoreEnv("API_GATE_BASE_REF", previousBaseRef);
    restoreEnv("API_GATE_HEAD_REF", previousHeadRef);
    restoreEnv("API_GATE_CHANGED_PATHS", previousPaths);
    restoreEnv("API_CHANGE_TRAILER", previousTrailer);
  }
});

test("V2-050 API gates stay in warning mode until promotion evidence is complete", async () => {
  const root = join(tmpdir(), "zapna-api-promotion-warning");

  const mode = await apiGate.apiGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

test("V2-050 API gates do not allow environment bypass of promotion evidence", async () => {
  const root = join(tmpdir(), "zapna-api-promotion-env-bypass");
  const previousForce = process.env.API_GATE_FORCE_BLOCKING;
  process.env.API_GATE_FORCE_BLOCKING = "true";
  try {
    const mode = await apiGate.apiGateMode(root, "V2-050");

    assert.equal(mode, "warning");
  } finally {
    restoreEnv("API_GATE_FORCE_BLOCKING", previousForce);
  }
});

test("V2-050 API gates stay in warning mode when numeric promotion evidence is missing", async () => {
  const root = join(tmpdir(), "zapna-api-promotion-missing-numeric-evidence");
  const evidencePath = join(root, "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json");
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(evidencePath, JSON.stringify({
    schema_version: "api-ci-promotion.v1",
    spec_id: "V2-050",
    warning_mode_started_at: "2026-06-01T00:00:00.000Z",
    blocking_promoted_at: "2026-06-08T00:00:00.000Z",
    signoffs: {
      api_platform_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
      release_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
    },
    generated_client_diff_clean: true,
    old_client_fixtures_passing: true,
    no_request_or_response_bodies: true,
  }));

  const mode = await apiGate.apiGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

test("V2-050 API gates stay in warning mode when numeric promotion evidence is null", async () => {
  const root = join(tmpdir(), "zapna-api-promotion-null-numeric-evidence");
  const evidencePath = join(root, "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json");
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(evidencePath, JSON.stringify({
    schema_version: "api-ci-promotion.v1",
    spec_id: "V2-050",
    warning_mode_started_at: "2026-06-01T00:00:00.000Z",
    blocking_promoted_at: "2026-06-08T00:00:00.000Z",
    signoffs: {
      api_platform_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
      release_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
    },
    zero_blocking_warnings_business_days: 5,
    generated_client_diff_clean: true,
    old_client_fixtures_passing: true,
    non_blocking_flaky_warning_rate: null,
    no_request_or_response_bodies: true,
  }));

  const mode = await apiGate.apiGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

test("V2-050 API gates promote to blocking when promotion evidence is complete", async () => {
  const root = join(tmpdir(), "zapna-api-promotion-blocking");
  const evidencePath = join(root, "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json");
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(evidencePath, JSON.stringify({
    schema_version: "api-ci-promotion.v1",
    spec_id: "V2-050",
    warning_mode_started_at: "2026-06-01T00:00:00.000Z",
    blocking_promoted_at: "2026-06-08T00:00:00.000Z",
    signoffs: {
      api_platform_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
      release_owner: { approved: true, approved_at: "2026-06-08T00:00:00.000Z" },
    },
    zero_blocking_warnings_business_days: 5,
    generated_client_diff_clean: true,
    old_client_fixtures_passing: true,
    non_blocking_flaky_warning_rate: 0.009,
    no_request_or_response_bodies: true,
  }));

  const mode = await apiGate.apiGateMode(root, "V2-050");

  assert.equal(mode, "blocking");
});

function openapiWithSchema(schema) {
  return {
    openapi: "3.1.0",
    info: { title: "Zapna Core API", version: "v1", "x-owner": "Backend/SRE" },
    paths: {
      "/v1/_meta/version-policy": {
        get: {
          operationId: "getVersionPolicy",
          "x-zapna-auth-class": "none",
          "x-zapna-tenant-source": "none",
          responses: { 200: { content: { "application/json": { schema } } } },
        },
      },
    },
  };
}

function openapiWithParameters(parameters) {
  return {
    openapi: "3.1.0",
    info: { title: "Zapna Core API", version: "v1", "x-owner": "Backend/SRE" },
    paths: {
      "/v1/customer/orders/{order_id}": {
        get: {
          operationId: "getCustomerOrder",
          "x-zapna-auth-class": "bearer",
          "x-zapna-tenant-source": "jwt_membership",
          parameters,
          responses: {
            200: {
              content: {
                "application/json": {
                  schema: {
                    type: "object",
                    required: ["id"],
                    properties: { id: { type: "string" } },
                  },
                },
              },
            },
          },
        },
      },
    },
  };
}

async function writeBreakingCompatibilityFixture(root) {
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await writeOldClientFixture(root);
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: { "/v1/customer/profile": { get: { operationId: "getProfile", responses: {} } } },
    }),
  );
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1" },
      paths: {},
    }),
  );
}

async function writeLintFixture(root, { method = "get", path = "/health", operation = validLintOperation(), policies = validRateLimitPolicies() } = {}) {
  await mkdir(join(root, "packages/api-contracts/openapi"), { recursive: true });
  await mkdir(join(root, "services/core/config"), { recursive: true });
  await writeFile(
    join(root, "packages/api-contracts/openapi/storefront-api.v1.openapi.json"),
    JSON.stringify({
      openapi: "3.1.0",
      info: { title: "Zapna Core API", version: "v1", "x-owner": "Backend/SRE" },
      paths: {
        [path]: {
          [method]: operation,
        },
      },
      components: {
        securitySchemes: {
          BearerAuth: { type: "http", scheme: "bearer" },
          InternalNetworkAuth: { type: "apiKey", in: "header", name: "X-Internal-Network" },
          InternalContractTokenAuth: { type: "apiKey", in: "header", name: "X-Internal-Contract-Token" },
          ServiceTokenAuth: { type: "apiKey", in: "header", name: "X-Service-Token" },
          ProviderSignatureAuth: { type: "apiKey", in: "header", name: "X-Provider-Signature" },
        },
        schemas: {
          HealthResponse: { type: "object" },
          ProblemEnvelope: {
            type: "object",
            properties: {
              code: { type: "string", enum: validProblemCodeEnum() },
            },
          },
        },
      },
    }),
  );
  await writeFile(
    join(root, "services/core/config/api_rate_limit_policy.v1.json"),
    JSON.stringify({
      schema_version: "api_rate_limit_policy.v1",
      policies,
    }),
  );
}

function validLintOperation() {
  return {
    operationId: "getHealth",
    "x-zapna-example": { status: "ok" },
    "x-zapna-tenant-source": "none",
    "x-zapna-auth-class": "none",
    "x-zapna-capability": "public.read",
    "x-zapna-object-auth": "none",
    "x-zapna-rate-limit": "public.read.default.v1",
    "x-zapna-audit-event": "api.base.read",
    "x-zapna-error-codes": ["system.internal"],
    "x-zapna-generated-client-tag": "system",
    "x-zapna-package-export": "getHealth",
    responses: {
      200: { content: { "application/json": { schema: { $ref: "#/components/schemas/HealthResponse" }, example: { status: "ok" } } } },
      default: { content: { "application/problem+json": { schema: { $ref: "#/components/schemas/ProblemEnvelope" }, example: validProblemExample() } } },
    },
  };
}

function validProblemExample() {
  return {
    type: "https://api.zapna.invalid/problems/system.internal",
    title: "Internal error",
    status: 500,
    code: "system.internal",
    detail: "An internal system error occurred.",
    request_id: "req_example_0000000000000000",
    retryable: false,
    fields: [],
    meta: {},
  };
}

function validProblemCodeEnum() {
  return [
    "api.expected_version_conflict",
    "api.internal_version_unsupported",
    "audit.write_unavailable",
    "auth.capability_denied",
    "auth.forbidden",
    "auth.identity_session_invalid",
    "idempotency.key_reuse",
    "object.not_found",
    "rate.limit_exceeded",
    "request.validation_failed",
    "system.dependency_unready",
    "system.internal",
    "webhook.signature_invalid",
    "webhook.tenant_unresolved",
  ];
}

function validProviderWebhookOperation() {
  return {
    ...validLintOperation(),
    operationId: "receiveProviderWebhook",
    "x-zapna-tenant-source": "provider_mapping",
    "x-zapna-auth-class": "provider_signature",
    "x-zapna-capability": "webhooks.receive",
    "x-zapna-object-auth": "provider_event_maps_to_server_owned_tenant",
    "x-zapna-rate-limit": "provider.webhook.default.v1",
    "x-zapna-audit-event": "webhook.received",
    "x-zapna-error-codes": ["webhook.signature_invalid", "webhook.tenant_unresolved", "idempotency.key_reuse"],
    "x-zapna-generated-client-tag": "webhooks",
    "x-zapna-package-export": "receiveProviderWebhook",
    "x-zapna-idempotency-scope": "webhook.provider.event.v1",
    security: [{ ProviderSignatureAuth: [] }],
  };
}

function validRateLimitPolicies() {
  return [
    {
      policy_key: "public.read.default.v1",
      policy_version: 1,
      route_pattern: "/v1/public/*",
      method: "GET",
    },
    {
      policy_key: "provider.webhook.default.v1",
      policy_version: 1,
      route_pattern: "/v1/webhooks/{provider}/*",
      method: "POST",
    },
  ];
}

async function writeApprovedEmergencyExceptionEvidence(root) {
  const evidenceDir = join(root, "docs/release/production-readiness/v2-050/evidence");
  await mkdir(evidenceDir, { recursive: true });
  await writeFile(join(evidenceDir, "api-version-emergency-exception.json"), JSON.stringify({
    schema_version: "api-version-emergency-exception.v1",
    spec_id: "V2-050",
    emergency_exception_id: "11111111-1111-4111-8111-111111111111",
    incident_id: "INC-2026-0601-API",
    scope: "route",
    route_version_id: "22222222-2222-4222-8222-222222222222",
    reason_code: "incident_public_api_break_fix",
    user_impact_note: "Old generated clients receive an incompatible response during an incident.",
    support_note: "Use the documented fallback route while the incident is open.",
    fallback_plan: "Forward-fix generated clients or restore the previous response field.",
    status: "open",
    created_at: "2026-06-01T00:00:00.000Z",
    post_incident_review_due_at: "2026-06-08T00:00:00.000Z",
    approvals: {
      api_platform_owner: {
        approved: true,
        actor_id: "33333333-3333-4333-8333-333333333333",
        approved_at: "2026-06-01T00:30:00.000Z",
      },
      security_sre: {
        approved: true,
        actor_id: "44444444-4444-4444-8444-444444444444",
        approved_at: "2026-06-01T00:35:00.000Z",
      },
    },
    no_request_or_response_bodies: true,
  }));
}

async function v2026AuthFixtureRoot(name) {
  const root = join(tmpdir(), `${name}-${process.pid}-${Date.now()}`);
  await mkdir(join(root, "packages/api-contracts/fixtures"), { recursive: true });
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await mkdir(join(root, "services/core/internal/authstepup"), { recursive: true });
  for (const file of [
    "packages/api-contracts/fixtures/v2-026-step-up-actions.valid.json",
    "packages/api-contracts/fixtures/v2-026-auth-problem-codes.valid.json",
    "packages/api-contracts/fixtures/v2-026-client-analytics.invalid.json",
    "packages/api-client-ts/src/auth-step-up-actions.ts",
    "services/core/internal/authstepup/generated_actions.go",
  ]) {
    await writeFile(join(root, file), await readFixture(join(process.cwd(), file)));
  }
  return root;
}

function minimalV2026AuthOpenAPI() {
  return {
    paths: {
      "/v1/auth/otp/send": {
        post: {
          operationId: "sendOtp",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.rate_limited", "auth.invalid_phone_format", "auth.audit_unavailable", "idempotency.key_reuse"],
          responses: {}
        }
      },
      "/v1/auth/otp/verify": {
        post: {
          operationId: "verifyOtp",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.otp_invalid", "auth.otp_expired", "auth.device_binding_failed", "auth.audit_unavailable", "idempotency.key_reuse"],
          responses: {}
        }
      },
      "/v1/auth/session/context": {
        post: {
          operationId: "getAuthSessionContext",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.identity_session_invalid", "auth.identity_adapter_unavailable", "auth.identity_reauthentication_required", "auth.device_binding_failed", "auth.audit_unavailable"],
          responses: {}
        }
      },
      "/v1/auth/logout": {
        post: {
          operationId: "logoutAuthSession",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-error-codes": ["auth.identity_session_invalid", "auth.identity_adapter_unavailable", "auth.audit_unavailable", "idempotency.key_reuse"],
          responses: {}
        }
      },
      "/v1/auth/logout-all": {
        post: {
          operationId: "logoutAllAuthSessions",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-step-up-action": "session_logout_all",
          "x-zapna-step-up-actions": ["session_logout_all", "session_revoke_any"],
          "x-zapna-error-codes": ["auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable", "idempotency.key_reuse"],
          responses: {}
        }
      },
      "/v1/auth/sessions": {
        get: {
          operationId: "listAuthSessions",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-step-up-action": "session_read_any",
          "x-zapna-step-up-actions": ["session_read_any"],
          "x-zapna-error-codes": ["auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable"],
          responses: {}
        }
      },
      "/v1/auth/sessions/{session_id}": {
        delete: {
          operationId: "revokeAuthSession",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-step-up-action": "session_revoke_any",
          "x-zapna-step-up-actions": ["session_logout_all", "session_revoke_any"],
          "x-zapna-error-codes": ["auth.step_up_required", "auth.capability_denied", "auth.case_required", "auth.audit_unavailable", "idempotency.key_reuse"],
          responses: {}
        }
      },
      "/v1/admin/auth-support-recovery/{case_id}/risk-unlock": {
        post: {
          operationId: "unlockAuthSupportRecoveryRisk",
          "x-zapna-auth-adapter": "ZapnaAuthAdapter",
          "x-zapna-step-up-action": "support_recovery_risk_unlock",
          "x-zapna-step-up-actions": ["support_recovery_risk_unlock"],
          "x-zapna-error-codes": [
            "auth.step_up_required",
            "auth.capability_denied",
            "auth.case_required",
            "auth.two_person_required",
            "auth.two_person_same_actor_denied",
            "auth.support_recovery_not_approved",
            "auth.rate_limited",
            "auth.audit_unavailable",
            "auth.identity_session_invalid",
            "auth.identity_adapter_unavailable",
            "auth.provider_unavailable_fail_closed",
            "idempotency.key_reuse"
          ],
          responses: {}
        }
      }
    },
    components: {
      schemas: {
        ProblemEnvelope: {
          type: "object",
          properties: {
            code: {
              type: "string",
              enum: [
                "auth.rate_limited",
                "auth.provider_unavailable_fail_closed",
                "auth.device_risk_locked",
                "auth.invalid_phone_format",
                "auth.unsupported_client_version",
                "auth.otp_invalid",
                "auth.otp_expired",
                "auth.otp_max_attempts",
                "auth.otp_risk_denied",
                "auth.device_binding_failed",
                "auth.audit_unavailable",
                "idempotency.key_reuse",
                "auth.identity_session_invalid",
                "auth.identity_adapter_unavailable",
                "auth.identity_reauthentication_required",
                "auth.step_up_required",
                "auth.step_up_action_not_registered",
                "auth.step_up_action_disabled",
                "auth.capability_denied",
                "auth.step_up_target_not_owned",
                "auth.step_up_target_mismatch",
                "auth.step_up_fresh_proof_required",
                "auth.step_up_fresh_proof_unavailable",
                "auth.step_up_nonce_mismatch",
                "auth.step_up_proof_invalid",
                "auth.step_up_token_consumed",
                "auth.step_up_token_expired",
                "auth.step_up_unavailable",
                "auth.sim_swap_risk",
                "auth.recycled_number_risk",
                "auth.case_required",
                "auth.two_person_required",
                "auth.two_person_same_actor_denied",
                "auth.support_recovery_not_approved",
              ],
            },
          },
        },
      },
    }
  };
}

async function readFixture(path) {
  const fs = await import("node:fs/promises");
  return fs.readFile(path, "utf8");
}

function parseV2026StableProblemCodeRows(specText) {
  const rows = [];
  let inStableProblemTable = false;
  for (const rawLine of specText.split("\n")) {
    const line = rawLine.trim();
    if (line === "| Code | HTTP | Producer | Meaning and safe details |") {
      inStableProblemTable = true;
      continue;
    }
    if (!inStableProblemTable || line === "|---|---:|---|---|") {
      continue;
    }
    if (!line.startsWith("| `")) {
      if (rows.length > 0) break;
      continue;
    }
    const cells = line.slice(1, -1).split("|").map((cell) => cell.trim());
    rows.push({
      code: cells[0].replaceAll("`", ""),
      http_status: Number.parseInt(cells[1], 10),
      producer: cells[2],
    });
  }
  return rows;
}

async function writeClientPackage(root) {
  await mkdir(join(root, "packages/api-client-ts"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/package.json"), JSON.stringify({ name: "@zapna/api-client-ts", version: "1.0.0" }));
}

async function writeOldClientFixture(root, overrides = {}) {
  const fixture = {
    schema_version: "old-client-compatibility-fixtures.v1",
    unknown_optional_response_fields: [
      {
        name: "unknown",
        current_response: { data: { decision: "supported", reason: "no_active_block", extra: true }, meta: { schema_version: "1.1.0" } },
        required_known_fields: ["/data/decision", "/data/reason", "/meta/schema_version"],
      },
    ],
    new_optional_request_defaults: [
      {
        name: "defaulted",
        old_client_request_body: {},
        expected_defaults: { update_channel: "production" },
        server_defaulted_body: { update_channel: "production" },
      },
    ],
    deprecated_route_headers: [
      {
        name: "deprecated",
        headers: { Deprecation: "true", Sunset: "soon", Link: "<x>", "X-Zapna-Route-Status": "deprecated", "X-Zapna-Schema-Version": "1.0.0" },
        client_warning_metadata: { route_status: "deprecated" },
      },
    ],
    sunset_route_problems: [
      { name: "sunset", status: 410, problem: { meta: { successor: "/v2/x", migration_doc: "https://docs.zapna.invalid" } } },
    ],
    blocked_client_problems: [
      { name: "upgrade", status: 426, expected_status: 426, support_route: "/v1/_meta/support/blocked-client" },
      { name: "kill", status: 503, expected_status: 503, support_route: "/v1/_meta/support/blocked-client" },
    ],
    support_windows: [
      {
        name: "formula",
        policy_or_route_support_started_at: "2026-01-01T00:00:00.000Z",
        production_releases: [
          { production_release_sequence: 1, released_at: "2026-07-01T00:00:00.000Z", compatible: true, api_client_version: "1.0.0" },
          { production_release_sequence: 2, released_at: "2026-07-15T00:00:00.000Z", compatible: true, api_client_version: "1.0.0" },
        ],
        expected_support_until_at: "2026-07-29T00:00:00.000Z",
      },
    ],
    v2_033_required_response_additions: [
      {
        name: "create",
        operation_id: "createImportParseRun",
        method: "POST",
        path: "/v1/imports/parse-runs",
        response_status: 201,
        old_client_request_body: { upload_id: "u", store_id: "s", outlet_id: "o" },
        current_response: { data: { parse_run_id: "r", state: "created", source_format: "csv", import_kind: "stock_sheet" } },
        expected_old_client_observation: { parse_run_id: "r", state: "created", source_format: "csv" },
      },
      {
        name: "summary",
        operation_id: "getImportParseRun",
        method: "GET",
        path: "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444",
        response_status: 200,
        current_response: { data: { parse_run_id: "r", state: "staged", row_count_staged: 2, import_kind: "fresh_produce_sheet" } },
        expected_old_client_observation: { parse_run_id: "r", state: "staged", row_count_staged: 2 },
      },
      {
        name: "rows",
        operation_id: "listImportParseRunRows",
        method: "GET",
        path: "/v1/imports/parse-runs/44444444-4444-4444-8444-444444444444/rows",
        response_status: 200,
        current_response: { data: { import_kind: "stock_sheet", rows: [], page: { next_cursor: null } } },
        expected_old_client_observation: { row_count: 0, next_cursor: null },
      },
    ],
    v2_033_response_adapter: {
      adapter_module: "packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs",
      client_module: "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs",
      sealed_client_sha256: "sha256:7d09fdd5109d980c526d21ab129d30626f55b446b1b80d9926903f9cbdc5304a",
    },
    supported_old_clients: [
      {
        client_package_name: "@zapna/api-client-ts",
        client_package_version: "1.0.0",
        generated_client_snapshot: true,
        client_module: "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs",
        fixtures: [
          {
            name: "parse-unknown-response-fields",
            source_category: "unknown_optional_response_fields",
            source_name: "unknown",
            expected_result: { decision: "supported", reason: "no_active_block", schema_version: "1.1.0" },
          },
          {
            name: "parse-defaulted-request-field",
            source_category: "new_optional_request_defaults",
            source_name: "defaulted",
            expected_result: { update_channel: "production" },
          },
          {
            name: "parse-deprecated-route-warning",
            source_category: "deprecated_route_headers",
            source_name: "deprecated",
            expected_result: { route_status: "deprecated" },
          },
          {
            name: "parse-sunset-problem",
            source_category: "sunset_route_problems",
            source_name: "sunset",
            expected_result: { status: 410, successor: "/v2/x", migration_doc: "https://docs.zapna.invalid" },
          },
          {
            name: "parse-force-upgrade-problem",
            source_category: "blocked_client_problems",
            source_name: "upgrade",
            expected_result: { status: 426, support_route: "/v1/_meta/support/blocked-client" },
          },
          {
            name: "parse-kill-switch-problem",
            source_category: "blocked_client_problems",
            source_name: "kill",
            expected_result: { status: 503, support_route: "/v1/_meta/support/blocked-client" },
          },
        ],
      },
    ],
    ...overrides,
  };
  await mkdir(join(root, "packages/api-contracts/fixtures"), { recursive: true });
  await writeOldClientParser(root);
  await writeFile(
    join(root, "packages/api-contracts/fixtures/old-client-compatibility.v1.json"),
    JSON.stringify(fixture),
  );
}

async function writeOldClientParser(root) {
  await mkdir(join(root, "packages/api-contracts/fixtures/old-clients"), { recursive: true });
  await cp(
    join(process.cwd(), "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs"),
    join(root, "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs"),
  );
  await cp(
    join(process.cwd(), "packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs"),
    join(root, "packages/api-contracts/fixtures/v2-033-old-client-response-adapter.mjs"),
  );
}

async function createGitFixture(prefix) {
  const root = join(tmpdir(), `${prefix}-${Date.now()}-${Math.random().toString(16).slice(2)}`);
  await mkdir(join(root, "services/core/internal/api"), { recursive: true });
  git(root, ["init", "-q"]);
  git(root, ["config", "user.email", "ci@example.invalid"]);
  git(root, ["config", "user.name", "CI"]);
  await writeFile(join(root, "README.md"), "base\n");
  git(root, ["add", "README.md"]);
  git(root, ["commit", "-m", "base"]);
  return root;
}

async function createV2029ContractFixtureRoot(prefix) {
  const sourceRoot = process.cwd();
  const root = join(tmpdir(), `${prefix}-${Date.now()}-${Math.random().toString(16).slice(2)}`);
  const files = [
    "packages/api-contracts/openapi/core-service.v1.openapi.json",
    "packages/api-contracts/openapi/core-service.v1.compat-baseline.json",
    "packages/api-contracts/openapi/storefront-api.v1.openapi.json",
    "packages/api-contracts/openapi/storefront-api.v1.compat-baseline.json",
    "packages/api-contracts/openapi/core.v1.json",
    "packages/api-client-ts/package.json",
    "packages/api-client-ts/src/generated/core.ts",
    "packages/api-client-ts/openapi-client-manifest.json",
  ];
  for (const path of files) {
    await mkdir(join(root, path, ".."), { recursive: true });
    await cp(join(sourceRoot, path), join(root, path));
  }
  await cp(join(sourceRoot, "services/core/migrations"), join(root, "services/core/migrations"), { recursive: true });
  return root;
}

function git(root, args) {
  const result = spawnSync("git", args, { cwd: root, encoding: "utf8" });
  assert.equal(result.status, 0, result.stderr || result.stdout);
  return result.stdout.trim();
}

function canonicalTestJSON(value) {
  if (value === null || typeof value !== "object") return JSON.stringify(value);
  if (Array.isArray(value)) return `[${value.map(canonicalTestJSON).join(",")}]`;
  return `{${Object.keys(value).sort().map((key) =>
    `${JSON.stringify(key)}:${canonicalTestJSON(value[key])}`).join(",")}}`;
}

async function v2024CutoverFixtureRoot() {
  const root = join(tmpdir(), `zapna-v2-024-cutover-${Date.now()}-${Math.random().toString(16).slice(2)}`);
  const cloned = spawnSync("git", ["clone", "-q", "--shared", process.cwd(), root], { encoding: "utf8" });
  assert.equal(cloned.status, 0, cloned.stderr);
  await cp(
    join(process.cwd(), "scripts/repo/fixtures/v2-024/catalog-compatibility-prechange.v1.json"),
    join(root, "scripts/repo/fixtures/v2-024/catalog-compatibility-prechange.v1.json"),
  );

  const servicePath = "packages/api-contracts/openapi/core-service.v1.openapi.json";
  const authority = await apiGate.loadV2024CompatibilityAuthority(process.cwd());
  const service = structuredClone(authority.requestProjection.service);
  service.paths["/v1/internal/catalog/publish"].post.parameters.push(v2024HeaderParameter());
  await writeFile(join(root, servicePath), `${JSON.stringify(service, null, 2)}\n`);

  git(root, ["add", servicePath]);
  git(root, [
    "-c",
    "user.name=CI",
    "-c",
    "user.email=ci@example.invalid",
    "commit",
    "-q",
    "-m",
    "test: declare publish version header",
  ]);
  const headerCandidateSourceSha = git(root, ["rev-parse", "HEAD"]);
  const headerServiceOpenapiGitBlob = git(root, ["rev-parse", `HEAD:${servicePath}`]);
  const now = Date.now();
  const approvedAt = new Date(now - 30_000).toISOString();
  const headerInventory = {
    attestation: {
      approved_at: approvedAt,
      complete: true,
      platform_deployment_owner_ref: "owner:platform-deployment",
    },
    candidate_source_sha: headerCandidateSourceSha,
    collected_at: new Date(now - 180_000).toISOString(),
    environments: ["staging", "production"].map((environment) => ({
      attestation: {
        approved_at: approvedAt,
        complete: true,
        platform_deployment_owner_ref: `owner:${environment}-deployment`,
      },
      callers: [{
        cutover_status: "cut_over",
        deployed_sha: headerCandidateSourceSha,
        header_contract: "X-Internal-API-Version:1",
        owner_ref: `owner:imports-${environment}`,
        service_identity: `service:import-publisher-${environment}`,
      }],
      cutover_status: "cut_over",
      environment,
      inventory_source: "deployment-control-plane",
      inventory_evidence_ref: `evidence:header-deployment-inventory-${environment}`,
      inventory_evidence_sha256: `sha256:${(environment === "staging" ? "5" : "6").repeat(64)}`,
      owner_ref: `owner:${environment}-platform`,
      queue_worker_producers: [`worker:import-publisher-${environment}`],
      unregistered_callers_impossible: true,
    })),
    exception_id: "v2_024_catalog_publish_internal_api_version_header_migration_v1",
    no_request_or_response_bodies: true,
    schema_version: "v2-024-catalog-publish-header-consumer-inventory.v1",
    service_openapi_git_blob: headerServiceOpenapiGitBlob,
    spec_id: "V2-024",
  };
  const headerMigration = {
    approved_at: approvedAt,
    approvals: {
      api_platform_owner: { approved: true, approved_at: approvedAt, owner_ref: "owner:api-platform" },
      deployment_owner: { approved: true, approved_at: approvedAt, owner_ref: "owner:deployment" },
    },
    candidate_source_sha: headerCandidateSourceSha,
    exception_id: "v2_024_catalog_publish_internal_api_version_header_migration_v1",
    expires_at: new Date(now + 3_600_000).toISOString(),
    inventory_sha256: sha256Test(canonicalTestJSON(headerInventory)),
    no_request_or_response_bodies: true,
    cutover_drain: {
      evidence_ref: "evidence:v2-024-headerless-cutover-drain-test",
      evidence_sha256: `sha256:${"7".repeat(64)}`,
      headerless_connections: 0,
      headerless_in_flight_publish_work: 0,
      headerless_instances: 0,
      headerless_queued_publish_work: 0,
      observed_at: new Date(now - 60_000).toISOString(),
    },
    schema_version: "v2-024-catalog-publish-header-migration.v1",
    service_openapi_git_blob: headerServiceOpenapiGitBlob,
    spec_id: "V2-024",
    telemetry: {
      all_callers_emit_required_header: true,
      evidence_ref: "evidence:catalog-publish-header-telemetry",
      evidence_sha256: `sha256:${"8".repeat(64)}`,
      longest_retry_queue_retention_seconds: 3_600,
      observed_duration_seconds: 7_140,
      source: "catalog-publish-header-telemetry",
      unknown_caller_count: 0,
      window_ended_at: new Date(now - 60_000).toISOString(),
      window_started_at: new Date(now - 7_200_000).toISOString(),
    },
  };
  await writeV2024HeaderEvidence(root, headerInventory, headerMigration);

  const bodyService = apiGate.createV2024PublishRequestCandidate({ service }).service;
  await writeFile(join(root, servicePath), `${JSON.stringify(bodyService, null, 2)}\n`);
  git(root, ["add", servicePath]);
  git(root, [
    "-c",
    "user.name=CI",
    "-c",
    "user.email=ci@example.invalid",
    "commit",
    "-q",
    "-m",
    "test: declare publish body fields",
  ]);
  const candidateSourceSha = git(root, ["rev-parse", "HEAD"]);
  const serviceOpenapiGitBlob = git(root, ["rev-parse", `HEAD:${servicePath}`]);
  const inventory = {
    attestation: {
      approved_at: approvedAt,
      complete: true,
      platform_deployment_owner_ref: "owner:platform-deployment",
    },
    candidate_source_sha: candidateSourceSha,
    collected_at: new Date(now - 180_000).toISOString(),
    environments: ["staging", "production"].map((environment) => ({
      attestation: {
        approved_at: approvedAt,
        complete: true,
        platform_deployment_owner_ref: `owner:${environment}-deployment`,
      },
      callers: [{
        cutover_status: "cut_over",
        deployed_sha: candidateSourceSha,
        owner_ref: `owner:imports-${environment}`,
        request_shape: "catalog_kind_primary_image_state_required.v1",
        service_identity: `service:import-publisher-${environment}`,
      }],
      cutover_status: "cut_over",
      environment,
      inventory_source: "deployment-control-plane",
      inventory_evidence_ref: `evidence:deployment-inventory-${environment}`,
      inventory_evidence_sha256: `sha256:${(environment === "staging" ? "1" : "2").repeat(64)}`,
      owner_ref: `owner:${environment}-platform`,
      queue_worker_producers: [`worker:import-publisher-${environment}`],
      unregistered_callers_impossible: true,
    })),
    exception_id: "v2_024_catalog_kind_primary_image_state_publish_request_migration_v1",
    no_request_or_response_bodies: true,
    schema_version: "v2-024-catalog-publish-body-consumer-inventory.v1",
    service_openapi_git_blob: serviceOpenapiGitBlob,
    spec_id: "V2-024",
  };
  const migration = {
    approved_at: approvedAt,
    approvals: {
      api_platform_owner: {
        approved: true,
        approved_at: approvedAt,
        owner_ref: "owner:api-platform",
      },
      deployment_owner: {
        approved: true,
        approved_at: approvedAt,
        owner_ref: "owner:deployment",
      },
    },
    candidate_source_sha: candidateSourceSha,
    exception_id: "v2_024_catalog_kind_primary_image_state_publish_request_migration_v1",
    expires_at: new Date(now + 3_600_000).toISOString(),
    inventory_sha256: sha256Test(canonicalTestJSON(inventory)),
    no_request_or_response_bodies: true,
    cutover_drain: {
      evidence_ref: "evidence:v2-024-body-cutover-drain-test",
      evidence_sha256: `sha256:${"4".repeat(64)}`,
      legacy_body_connections: 0,
      legacy_body_in_flight_publish_work: 0,
      legacy_body_instances: 0,
      legacy_body_queued_publish_work: 0,
      observed_at: new Date(now - 60_000).toISOString(),
    },
    schema_version: "v2-024-catalog-publish-body-migration.v1",
    service_openapi_git_blob: serviceOpenapiGitBlob,
    spec_id: "V2-024",
    telemetry: {
      all_callers_emit_required_shape: true,
      evidence_ref: "evidence:catalog-publish-telemetry",
      evidence_sha256: `sha256:${"3".repeat(64)}`,
      longest_retry_queue_retention_seconds: 3_600,
      observed_duration_seconds: 7_140,
      source: "catalog-publish-route-telemetry",
      unknown_caller_count: 0,
      window_ended_at: new Date(now - 60_000).toISOString(),
      window_started_at: new Date(now - 7_200_000).toISOString(),
    },
  };
  await writeV2024CutoverFixture(root, { service: bodyService, inventory, migration });
  return {
    root,
    service: bodyService,
    inventory,
    migration,
    headerInventory,
    headerMigration,
  };
}

function v2024HeaderParameter() {
  return {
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
  };
}

async function writeV2024CutoverFixture(root, { service, inventory, migration }) {
  const servicePath = join(root, "packages/api-contracts/openapi/core-service.v1.openapi.json");
  const evidenceRoot = join(root, "packages/api-contracts/fixtures/v2-024");
  await mkdir(evidenceRoot, { recursive: true });
  await writeFile(servicePath, `${JSON.stringify(service, null, 2)}\n`);
  await writeFile(
    join(evidenceRoot, "catalog-publish-body-consumer-inventory.json"),
    `${canonicalTestJSON(inventory)}\n`,
  );
  await writeFile(
    join(evidenceRoot, "catalog-publish-body-migration.json"),
    `${canonicalTestJSON(migration)}\n`,
  );
}

async function writeV2024HeaderEvidence(root, inventory, migration) {
  const evidenceRoot = join(root, "packages/api-contracts/fixtures/v2-024");
  await mkdir(evidenceRoot, { recursive: true });
  await writeFile(
    join(evidenceRoot, "catalog-publish-header-consumer-inventory.json"),
    `${canonicalTestJSON(inventory)}\n`,
  );
  await writeFile(
    join(evidenceRoot, "catalog-publish-header-migration.json"),
    `${canonicalTestJSON(migration)}\n`,
  );
}

function sha256Test(value) {
  return `sha256:${createHash("sha256").update(value).digest("hex")}`;
}

function restoreEnv(name, value) {
  if (value === undefined) {
    delete process.env[name];
  } else {
    process.env[name] = value;
  }
}

function removeOperationHeader(operation, name) {
  operation.parameters = operation.parameters.filter((parameter) => parameter.name !== name);
}

function mutableSchemaProperty(openapi, schemaName, field) {
  let schema = openapi.components.schemas[schemaName].properties[field];
  if (schema.$ref) {
    schema = openapi.components.schemas[schema.$ref.split("/").at(-1)];
  }
  return schema;
}
