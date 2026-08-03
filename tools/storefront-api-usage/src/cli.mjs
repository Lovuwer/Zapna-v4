import { readdir, readFile } from "node:fs/promises";
import { join, relative } from "node:path";
import process from "node:process";
import { formatGateOutput } from "../../../tools/gate-runner/src/lib.mjs";

const API_CI_PROMOTION_EVIDENCE_PATH = "docs/release/production-readiness/v2-050/evidence/api-ci-promotion.json";
const scanRoots = [
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app",
  "apps/customer-web",
  "apps/operator-dashboard",
  "apps/owner-portal",
  "apps/admin-dashboard",
  "apps/onboarding-wizard",
  "packages"
];

const apiClientBoundaryFiles = new Set([
  "apps/operator-dashboard/src/api-client.test.ts",
  "apps/operator-dashboard/src/api-client.ts",
  "packages/api-client-ts/src/client.ts",
  "packages/api-client-ts/src/index.ts"
]);
const generatedClientTypeBoundaryFiles = new Set([
  "packages/api-client-ts/src/client.ts",
  "packages/api-client-ts/src/index.ts"
]);

const allowedPathPrefixes = [
  "packages/api-client-ts/src/generated/",
  "packages/api-contracts/openapi/",
  "packages/api-contracts/fixtures/v2-026-",
  "packages/api-contracts/fixtures/old-clients/"
];
const v2026GeneratedMetadataPathPrefixes = [
  "packages/api-client-ts/src/auth-step-up-actions.ts",
  "packages/api-client-ts/src/generated/",
  "packages/api-contracts/openapi/",
  "packages/api-contracts/fixtures/v2-026-",
  "packages/api-contracts/fixtures/old-clients/"
];

const mobileAppRoots = [
  "apps/customer-app",
  "apps/picker-app",
  "apps/rider-app"
];

const sourceExtensions = new Set([".ts", ".tsx", ".js", ".jsx", ".mjs", ".mts"]);
const v2029ForbiddenStorefrontOperationIDs = [
  "getInternalMetrics",
  "getReadiness",
  "createCatalogListingSnapshot",
  "publishCatalog",
  "checkSourceTruthGuardrail",
  "getUploadReadyForParse",
  "getUploadReadyImage",
  "getOpenAPI",
];
const v2026StepUpActionKeys = [
  "account_delete",
  "payment_method_remove",
  "address_delete",
  "phone_number_change_commit",
  "support_recovery_risk_unlock",
  "payout_config_change",
  "platform_config_pricing_write",
  "team_member_suspend",
  "two_person_approve",
  "risk_list_write",
  "legal_hold_write",
  "compliance_query_run",
  "customer_data_export_download",
  "session_logout_all",
  "session_read_any",
  "session_revoke_any",
  "customer_data_export_on_behalf",
  "tenant_data_export_download",
  "csam_evidence_view",
  "gstn_credential_update",
  "network_policy_change"
];
const v2026StableAuthProblemCodes = new Set([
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
  "auth.support_recovery_not_approved"
]);

export async function collectStorefrontApiUsageChecks(root = process.cwd(), spec = requestedSpec()) {
  const findings = [];
  for (const scanRoot of scanRoots) {
    await walk(join(root, scanRoot), root, findings, spec);
  }
  await collectMobileReleaseMetadataFindings(root, findings);

  return [
    {
      code: "STOREFRONT-API-GENERATED-CLIENT-USAGE",
      status: findings.length === 0 ? "pass" : "fail",
      message: findings.length === 0 ? "UI and package sources use the generated Storefront API client boundary." : `Found ${findings.length} handwritten Storefront API usage issue(s).`,
      owner: "Client Platform",
      action: findings.length === 0 ? "No action required." : "Replace handwritten Storefront API URLs/types or direct fetch calls with @zapna/api-client-ts.",
      paths: findings.map((finding) => finding.path),
      findings
    }
  ];
}

export async function storefrontApiUsageGateMode(root = process.cwd(), spec = requestedSpec()) {
  if (spec !== "V2-050") return "blocking";
  try {
    const evidence = await readJson(join(root, API_CI_PROMOTION_EVIDENCE_PATH));
    return apiPromotionEvidenceComplete(evidence) ? "blocking" : "warning";
  } catch {
    return "warning";
  }
}

async function walk(path, root, findings, spec) {
  let entries;
  try {
    entries = await readdir(path, { withFileTypes: true });
  } catch {
    return;
  }
  for (const entry of entries) {
    if (entry.name === "node_modules" || entry.name === "dist" || entry.name === "build") continue;
    const fullPath = join(path, entry.name);
    if (entry.isDirectory()) {
      await walk(fullPath, root, findings, spec);
      continue;
    }
    if (!sourceExtensions.has(extension(entry.name))) continue;
    const rel = relative(root, fullPath).replaceAll("\\", "/");
    const skipGenericUsageCheck = allowedPathPrefixes.some((prefix) => rel.startsWith(prefix));
    const skipV2026LiteralCheck = v2026GeneratedMetadataPathPrefixes.some((prefix) => rel.startsWith(prefix));
    const text = await readFile(fullPath, "utf8");
    if (spec === "V2-050" && !rel.startsWith("packages/api-contracts/")) {
      for (const operationID of v2029ForbiddenStorefrontOperationIDs) {
        if (new RegExp(`\\b${operationID}\\b`).test(text)) {
          findings.push({ path: rel, message: `Internal-only operation ${operationID} crossed the Storefront API client boundary.` });
        }
      }
      if (/\/v1\/internal\/|["'`]\/(?:readiness|metrics)["'`]|["'`]\/v1\/openapi\.json["'`]/.test(text)) {
        findings.push({ path: rel, message: "Internal-only route crossed the Storefront API client boundary." });
      }
    }
    if (!skipGenericUsageCheck && hasHandwrittenApiUsage(text, rel)) {
      findings.push({ path: rel, message: "Handwritten Storefront API /v1/ route/type or direct fetch usage detected." });
    }
    if (spec === "V2-026" && !skipV2026LiteralCheck) {
      const literalText = normalizeV2026LiteralFragments(text);
      for (const actionKey of findV2026StepUpActionLiterals(literalText)) {
        findings.push({ path: rel, message: `Handwritten V2-026 step-up action literal ${actionKey} detected.` });
      }
      for (const problemCode of findUnregisteredV2026AuthProblemCodeLiterals(literalText)) {
        findings.push({ path: rel, message: `Unregistered V2-026 auth problem code literal ${problemCode} detected.` });
      }
    }
  }
}

function hasHandwrittenApiUsage(text, rel) {
  const isApiClientBoundaryFile = apiClientBoundaryFiles.has(rel);
  const isGeneratedClientTypeBoundaryFile = generatedClientTypeBoundaryFiles.has(rel);
  const usageText = isApiClientBoundaryFile ? stripAllowedApiClientBoundaryUsage(text, rel) : text;
  const directHTTPCall = (rel.startsWith("apps/") || rel.startsWith("packages/")) &&
    (
      /(?<![\w.])(?:fetch|axios|ofetch|ky|got)\s*\(/.test(usageText) ||
      /\b(?:window|globalThis|self)\s*\.\s*fetch\s*\(/.test(usageText) ||
      /(?<![\w.])(?:axios|ofetch|ky|got)\s*\.\s*(?:request|get|post|put|patch|delete)\s*\(/.test(usageText) ||
      /\b(?:api|client|http|httpClient|storefrontClient)\s*\.\s*(?:request|get|post|put|patch|delete)\s*\(/.test(usageText)
    );
  return directHTTPCall ||
    /["'`](?:GET|POST|PUT|PATCH|DELETE|OPTIONS|HEAD) \/v1\/[^"'`\s]*/.test(usageText) ||
    /["'`]\/v1\/[^"'`\s]*/.test(usageText) ||
    /["'`]\/v1\/(?:_meta|auth|customer|operator|owner|admin|mobile\/(?:customer|picker|rider)|web(?:\/|\{)|webhooks)(?:\/|["'`])/.test(usageText) ||
    /(?<![\w.])fetch\s*\([^)]*["'`][^"'`]*\/v1\//s.test(usageText) ||
    (!isGeneratedClientTypeBoundaryFile && /\b(?:interface|type)\s+\w*(Response|Request)\b[\s\S]{0,400}\b(request_id|schema_version|api_version|retryable|fields|data)\b/.test(usageText)) ||
    (!isGeneratedClientTypeBoundaryFile && /\b(?:const|let)\s+\w*(RequestBody|ResponseBody|Payload)\s*[:=]\s*\{[\s\S]{0,300}\}/.test(usageText));
}

function stripAllowedApiClientBoundaryUsage(text, rel) {
  if (rel === "packages/api-client-ts/src/client.ts") {
    return text
      .replaceAll('path: "/v1/_meta/version-policy"', 'path: "__zapna_allowed_version_policy__"')
      .replaceAll('this.client.GET("/v1/_meta/version-policy"', 'this.client.GET("__zapna_allowed_version_policy__"')
      .replaceAll('path.startsWith("/v1/")', 'path.startsWith("__zapna_v1_prefix__")')
      .replaceAll('path !== "/v1/_meta/version-policy"', 'path !== "__zapna_allowed_version_policy__"')
      .replaceAll('path !== "/v1/_meta/support/blocked-client"', 'path !== "__zapna_allowed_blocked_client__"')
      .replaceAll('path !== "/v1/auth/logout"', 'path !== "__zapna_allowed_logout__"')
      .replaceAll('client.POST("/v1/auth/logout"', 'client.POST("__zapna_allowed_logout__"')
      .replaceAll("globalThis.fetch(request)", "__zapna_allowed_fetch_delegate__(request)");
  }
  if (rel === "apps/operator-dashboard/src/api-client.ts") {
    return text
      .replace(
        /(\bgenerated\.(?:GET|POST|PUT|PATCH|DELETE|OPTIONS|HEAD)\(\s*)["'`]\/v1\/[^"'`]+["'`]/g,
        '$1"__zapna_generated_operation__"'
      )
      .replaceAll(
        "const fetchImpl = input.fetch ?? ((request: Request) => globalThis.fetch(request));",
        "const fetchImpl = input.fetch ?? ((request: Request) => __zapna_allowed_fetch_delegate__(request));"
      );
  }
  if (rel === "apps/operator-dashboard/src/api-client.test.ts") {
    return text.replace(
      /(\.pathname\)\.toBe\(\s*)["'`]\/v1\/[^"'`]+["'`]/g,
      '$1"__zapna_generated_operation_assertion__"'
    );
  }
  return text;
}

function findV2026StepUpActionLiterals(text) {
  const found = [];
  for (const actionKey of v2026StepUpActionKeys) {
    const escaped = actionKey.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
    if (new RegExp(`[\"'\`]${escaped}[\"'\`]`).test(text)) {
      found.push(actionKey);
    }
  }
  return found;
}

function normalizeV2026LiteralFragments(text) {
  const withJoinedArrays = text.replace(/\[\s*["'`][a-z0-9]+["'`](?:\s*,\s*["'`][a-z0-9]+["'`])+\s*\]\.join\(\s*["'`]([_.])["'`]\s*\)/g, (match, delimiter) => {
    const parts = [...match.matchAll(/["'`]([a-z0-9]+)["'`]/g)].map((part) => part[1]);
    return `"${parts.join(delimiter)}"`;
  });
  return withJoinedArrays.replace(/(?:["'`][a-z0-9_.]+["'`]\s*\+\s*)+["'`][a-z0-9_.]+["'`]/g, (match) => {
    const parts = [...match.matchAll(/["'`]([a-z0-9_.]+)["'`]/g)].map((part) => part[1]);
    return `"${parts.join("")}"`;
  });
}

function findUnregisteredV2026AuthProblemCodeLiterals(text) {
  const found = [];
  for (const match of text.matchAll(/[\"'`](auth\.[a-z0-9_.]+|idempotency\.key_reuse)[\"'`]/g)) {
    const code = match[1];
    if (!v2026StableAuthProblemCodes.has(code)) {
      found.push(code);
    }
  }
  return [...new Set(found)];
}

async function collectMobileReleaseMetadataFindings(root, findings) {
  const clientPackage = await readJson(join(root, "packages/api-client-ts/package.json"));
  for (const appRoot of mobileAppRoots) {
    const metadataPath = join(root, appRoot, "src/app-metadata.ts");
    let text = "";
    try {
      text = await readFile(metadataPath, "utf8");
    } catch {
      findings.push({ path: `${appRoot}/src/app-metadata.ts`, message: "Mobile release metadata file is missing bundled @zapna/api-client-ts version." });
      continue;
    }
    const relativePath = relative(root, metadataPath).replaceAll("\\", "/");
    const match = /\bapiClientVersion\s*:\s*["'`]([^"'`]+)["'`]/.exec(text);
    if (!match) {
      findings.push({ path: relativePath, message: "Mobile release metadata omits bundled @zapna/api-client-ts version for mobile_app_release." });
      continue;
    }
    if (match[1] !== clientPackage.version) {
      findings.push({ path: relativePath, message: `Mobile release metadata apiClientVersion ${match[1]} does not match @zapna/api-client-ts ${clientPackage.version}.` });
    }
  }
}

async function readJson(path) {
  return JSON.parse(await readFile(path, "utf8"));
}

function extension(name) {
  const index = name.lastIndexOf(".");
  return index === -1 ? "" : name.slice(index);
}

async function main() {
  const root = process.cwd();
  const checks = await collectStorefrontApiUsageChecks(root, requestedSpec());
  const mode = await storefrontApiUsageGateMode(root);
  const output = formatGateOutput("storefront-api:usage", checks, {
    owner: "Client Platform",
    mode,
    artifacts: specPromotionArtifact()
  });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.exit_code === 0 ? 0 : 1;
}

if (process.argv[1] && process.argv[1].endsWith("cli.mjs")) {
  main().catch(async (error) => {
    const mode = await storefrontApiUsageGateMode(process.cwd());
    const output = formatGateOutput("storefront-api:usage", [
      {
        code: "STOREFRONT-API-USAGE-GATE-ERROR",
        status: "fail",
        message: error.message,
        owner: "Client Platform",
        action: "Fix storefront API usage gate execution.",
        paths: ["tools/storefront-api-usage/src/cli.mjs"]
      }
    ], { owner: "Client Platform", mode, artifacts: specPromotionArtifact() });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = output.exit_code === 0 ? 0 : 1;
  });
}

function requestedSpec() {
  const index = process.argv.indexOf("--spec");
  return index >= 0 ? process.argv[index + 1] : "";
}

function specPromotionArtifact() {
  if (requestedSpec() !== "V2-050") return [];
  return [
    {
      path: API_CI_PROMOTION_EVIDENCE_PATH,
      privacy_classification: "internal_operational"
    }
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
