import assert from "node:assert/strict";
import { mkdir, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { collectStorefrontApiUsageChecks, storefrontApiUsageGateMode } from "./cli.mjs";

test("passes generated client wrapper usage", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-pass");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `import { createZapnaApiClient } from "@zapna/api-client-ts";\ncreateZapnaApiClient("/api");\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "pass");
});

test("fails handwritten route strings and fetch calls", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-fail");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `fetch("/v1/customer/orders");\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].message, /Found 1/);
});

test("fails direct component fetch even when the URL is not a route literal", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-variable-fetch-fail");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const endpoint = window.__ZAPNA_API_URL__;\nfetch(endpoint);\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].findings[0].message, /direct fetch/);
});

test("fails dotted fetch and HTTP client methods even when the URL is composed outside the call", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-dotted-fetch-fail");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `
const endpoint = window.__ZAPNA_API_URL__ + "/" + ["v1", "customer", "orders"].join("/");
window.fetch(endpoint);
const client = axios.create();
client.post(endpoint, {});
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].message, /Found 1/);
});

test("fails direct package fetch even when the URL is not a route literal", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-package-fetch-fail");
  await mkdir(join(root, "packages/usage-negative/src"), { recursive: true });
  await writeFile(join(root, "packages/usage-negative/src/bypass.ts"), `export function bypass(endpoint: string) {\n  return fetch(endpoint);\n}\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("packages/usage-negative/src/bypass.ts")));
});

test("fails direct fetch and handwritten v1 route literals in the api client wrapper", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-client-wrapper-fetch-fail");
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/src/client.ts"), `export function bypassGeneratedClient() {\n  return fetch("/v1/customer/orders");\n}\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("packages/api-client-ts/src/client.ts")));
});

test("allows api client wrapper internal fetch delegation", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-client-wrapper-fetch-pass");
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/src/client.ts"), `
export function createZapnaApiClient(options) {
  const fetchImpl = options.fetch ?? ((request) => globalThis.fetch(request));
  return createClient({ baseUrl: options.baseUrl, fetch: fetchImpl });
}
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "pass");
});

test("allows the operator facade to invoke generated operations and delegate its configured transport", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-facade-pass");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.ts"), `
export function createOperatorFacade(generated, input) {
  const fetchImpl = input.fetch ?? ((request: Request) => globalThis.fetch(request));
  return {
    readImport: (id) => generated.GET("/v1/catalog-import/runs/{import_run_id}", {
      params: { path: { import_run_id: id } }
    }),
    fetchImpl
  };
}
`);
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.test.ts"), `
expect(new URL(request.url).pathname).toBe("/v1/catalog-import/runs/run-1");
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "pass");
});

test("still rejects handwritten operator transport outside the generated facade allowance", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-bypass-fail");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.ts"), `
export function bypassGeneratedClient() {
  return fetch("/v1/catalog-import/runs/run-1");
}
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("apps/operator-dashboard/src/api-client.ts")));
});

test("rejects a second raw fetch shaped like the operator transport delegate", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-second-delegate-fail");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.ts"), `
export function createOperatorFacade(generated, input) {
  const fetchImpl = input.fetch ?? ((request: Request) => globalThis.fetch(request));
  const bypass = (request: Request) => globalThis.fetch(request);
  return { fetchImpl, bypass };
}
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("apps/operator-dashboard/src/api-client.ts")));
});

test("rejects handwritten DTOs in the operator generated-client facade", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-dto-fail");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.ts"), `
interface FooRequest {
  data: { import_run_id: string };
}
const FooPayload = { import_run_id: "run-1" };
export const request: FooRequest = { data: FooPayload };
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("apps/operator-dashboard/src/api-client.ts")));
});

test("still rejects internal operations that cross the operator facade boundary", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-internal-fail");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.ts"), `
export function readInternalState(generated) {
  return generated.GET("/v1/internal/source-truth/guardrails/check");
}
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-050");

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.message.includes("Internal-only route")));
});

test("still rejects direct transport hidden in the operator facade test", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-operator-test-bypass-fail");
  await mkdir(join(root, "apps/operator-dashboard/src"), { recursive: true });
  await writeFile(join(root, "apps/operator-dashboard/src/api-client.test.ts"), `
expect(new URL(request.url).pathname).toBe("/v1/catalog-import/runs/run-1");
fetch("/v1/catalog-import/runs/run-1");
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("apps/operator-dashboard/src/api-client.test.ts")));
});

test("allows the generated client wrapper's typed logout operation", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-client-wrapper-logout-pass");
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/src/client.ts"), `
export function logout(client) {
  return client.POST("/v1/auth/logout", { body: { reason: "user_logout" } });
}
`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "pass");
});

test("fails handwritten v1 route literals passed through wrapper calls", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-wrapper-route-literal");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const api = { get(path) { return path; } };\napi.get("/v1/public/storefront-status");\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].findings[0].message, /\/v1\//);
});

test("fails handwritten route patterns in non-generated auth step-up actions", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-auth-step-up-actions-route");
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await writeFile(
    join(root, "packages/api-client-ts/src/auth-step-up-actions.ts"),
    `export const actions = [{ action_key: "account_delete", route_patterns: ["DELETE /v1/users/me"] }];\n`,
  );
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("packages/api-client-ts/src/auth-step-up-actions.ts")));
});

test("allows frozen old-client compatibility fixtures to exercise route strings", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-old-client-fixture");
  await mkdir(join(root, "packages/api-contracts/fixtures/old-clients"), { recursive: true });
  await writeFile(join(root, "packages/api-contracts/fixtures/old-clients/api-client-ts-1.0.0.mjs"), `export function createZapnaApiClient() { return { GET(path) { return path; } }; }\ncreateZapnaApiClient().GET("/v1/_meta/version-policy");\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "pass");
});

test("V2-050 rejects internal operations in generated or consumer client surfaces", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-internal-boundary");
  await mkdir(join(root, "packages/api-client-ts/src/generated"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/src/generated/core.ts"), `export type paths = { getUploadReadyImage: true };\n`);
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const operation = "getUploadReadyForParse";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-050");

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => /getUploadReadyImage/.test(finding.message)));
  assert(checks[0].findings.some((finding) => /getUploadReadyForParse/.test(finding.message)));
});

test("fails mobile release metadata without bundled API client version", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-mobile-metadata-fail");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `import { createZapnaApiClient } from "@zapna/api-client-ts";\ncreateZapnaApiClient("/api");\n`);

  const checks = await collectStorefrontApiUsageChecks(root);

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("src/app-metadata.ts")));
});

test("uses V2-050 warning mode until API promotion evidence is complete", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-warning-mode");

  const mode = await storefrontApiUsageGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

test("V2-026 fails handwritten step-up action literals outside generated metadata", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-v2-026-action-literal");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const action = "session_logout_all";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-026");

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].findings[0].message, /step-up action/i);
});

test("V2-026 fails handwritten step-up action literals in client and test files", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-v2-026-action-literal-client");
  await mkdir(join(root, "packages/api-client-ts/src"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/src/client.ts"), `export const action = "session_logout_all";\n`);
  await writeFile(join(root, "apps/customer-web/src/page.test.ts"), `const action = "session_read_any";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-026");

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => finding.path.endsWith("packages/api-client-ts/src/client.ts")));
  assert(checks[0].findings.some((finding) => finding.path.endsWith("apps/customer-web/src/page.test.ts")));
});

test("V2-026 fails composed step-up action and auth problem literals", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-v2-026-composed-literals");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const action = ["session", "logout", "all"].join("_");\nconst code = "auth." + "not_registered";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-026");

  assert.equal(checks[0].status, "fail");
  assert(checks[0].findings.some((finding) => /session_logout_all/.test(finding.message)));
  assert(checks[0].findings.some((finding) => /auth\.not_registered/.test(finding.message)));
});

test("V2-026 fails unregistered auth problem code literals in client surfaces", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-v2-026-auth-problem-code");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const code = "auth.not_registered";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-026");

  assert.equal(checks[0].status, "fail");
  assert.match(checks[0].findings[0].message, /auth problem code/i);
});

test("V2-026 allows stable auth problem code literals in client surfaces", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-v2-026-stable-auth-problem-code");
  await writeFile(join(root, "apps/customer-web/src/page.ts"), `const code = "auth.step_up_required";\n`);
  await writeMobileMetadata(root, "1.0.0");

  const checks = await collectStorefrontApiUsageChecks(root, "V2-026");

  assert.equal(checks[0].status, "pass");
});

test("stays in warning mode when numeric promotion evidence is missing", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-missing-numeric-evidence");
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json"), JSON.stringify({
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

  const mode = await storefrontApiUsageGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

test("stays in warning mode when numeric promotion evidence is null", async () => {
  const root = await fixtureRoot("zapna-storefront-usage-null-numeric-evidence");
  await mkdir(join(root, "docs/release/production-readiness/v2-050/evidence"), { recursive: true });
  await writeFile(join(root, "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json"), JSON.stringify({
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

  const mode = await storefrontApiUsageGateMode(root, "V2-050");

  assert.equal(mode, "warning");
});

async function fixtureRoot(name) {
  const root = join(tmpdir(), `${name}-${process.pid}-${Date.now()}`);
  await mkdir(join(root, "apps/customer-web/src"), { recursive: true });
  await mkdir(join(root, "packages/api-client-ts"), { recursive: true });
  await writeFile(join(root, "packages/api-client-ts/package.json"), JSON.stringify({ name: "@zapna/api-client-ts", version: "1.0.0" }));
  return root;
}

async function writeMobileMetadata(root, apiClientVersion) {
  for (const app of ["customer-app", "picker-app", "rider-app"]) {
    await mkdir(join(root, "apps", app, "src"), { recursive: true });
    await writeFile(join(root, "apps", app, "src/app-metadata.ts"), `export const appMetadata = { surface: "${app}", apiClientVersion: "${apiClientVersion}" };\n`);
  }
}
