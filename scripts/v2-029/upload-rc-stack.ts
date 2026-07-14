import process from "node:process";
import { readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { renderCompose } from "./upload-rc-compose-render.ts";
import { dockerComposePrefix } from "./upload-rc-compose.ts";
import { verifyComposeModel, type ComposePolicyReport } from "./upload-rc-compose-policy.ts";
import { adaptPinnedCaddyfile, verifyStorageIngressCaddyModel } from "./upload-rc-caddy.ts";
import { executeOpenBaoProvision, executeOpenBaoRotation, executeOperatorPlan, executeStorageProvision, uploadRCOperatorCommands, type OperatorCommandName } from "./upload-rc-operator.ts";
import { uploadRCDeploymentSecretEnvironment } from "./upload-rc-contract.ts";
import { runProductionPreflight } from "./upload-rc-preflight.ts";
import { operatorReport, writeRefuseOverwriteJSONReport, type OperatorPhase } from "./upload-rc-report.ts";
import { readAttendedOpenBaoInput } from "./upload-rc-secrets.ts";
import { renderSyntheticComposeOverride } from "./upload-rc-synthetic-compose.ts";
import { executeSyntheticTestDown, executeSyntheticTestUp, generateSyntheticFixtureRoot } from "./upload-rc-synthetic.ts";
import { verifySyntheticArtifactRoot } from "./upload-rc-artifacts.ts";
import { executeSyntheticCapabilities } from "./upload-rc-capabilities.ts";
import { canonicalExternalReportPath } from "./upload-rc-external-paths.ts";
import { runFixedCommand, type FixedCommand, type FixedCommandResult } from "./upload-rc-process.ts";

export { verifyComposeModel } from "./upload-rc-compose-policy.ts";

const variantLocationMarker = "location ~ ^/variants/staging/([0-9a-f]{64})$ {";

/**
 * Render the checked-in cache policy for the already-validated public image
 * origin. This function deliberately has no token parameter: credentials are
 * substituted from the mounted Docker secret inside the Nginx tmpfs at
 * container start, never returned by deployment tooling or written to source.
 */
export function renderVariantCacheNginxConfig(publicBaseURL: string, source?: string): string {
  const prefix = validatedVariantPublicPathPrefix(publicBaseURL);
  const template = source ?? readFileSync(resolve(repoRoot(), "infra", "v2-029-upload-evidence", "nginx", "nginx.conf"), "utf8");
  const occurrences = template.split(variantLocationMarker).length - 1;
  if (occurrences !== 1) throw new Error("variant cache location authority is invalid");
  return template.replace(variantLocationMarker, `location ~ ^${escapeNginxRegex(prefix)}/variants/staging/([0-9a-f]{64})$ {`);
}

function validatedVariantPublicPathPrefix(raw: string): string {
  if (raw === "" || raw.trim() !== raw || raw.includes("?") || raw.includes("#") || /%(?![0-9a-f]{2})/i.test(raw)) {
    throw new Error("public base URL is invalid");
  }
  const authority = /^https:\/\/([^/?#]+)/.exec(raw)?.[1];
  if (authority === undefined || /[^\x00-\x7f]/.test(authority)) throw new Error("public base URL is invalid");
  let parsed: URL;
  try {
    parsed = new URL(raw);
  } catch {
    throw new Error("public base URL is invalid");
  }
  if (parsed.protocol !== "https:" || parsed.username !== "" || parsed.password !== "" || parsed.hostname === "") {
    throw new Error("public base URL is invalid");
  }
  const hostname = parsed.hostname.toLowerCase().replace(/\.$/, "");
  if (hostname === "localhost" || hostname.endsWith(".localhost") || hostname === "[::1]" || /^127\./.test(hostname)) {
    throw new Error("public base URL is invalid");
  }
  return parsed.pathname.replace(/\/+$/, "");
}

function escapeNginxRegex(value: string): string {
  return value.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function renderSyntheticCompose(baseComposePath: string, testComposePath: string): ComposePolicyReport {
  const syntheticRoot = resolve(repoRoot(), "..", "v2-029-synthetic-compose-verify");
  const { baseComposeJSON: _baseComposeJSON, mergedComposeJSON: _mergedComposeJSON, ...report } =
    renderSyntheticComposeOverride(baseComposePath, testComposePath, syntheticRoot);
  return report;
}

function valueAfter(args: string[], name: string): string | undefined {
  const index = args.indexOf(name);
  return index >= 0 ? args[index + 1] : undefined;
}

export type CacheVerificationOptions = {
  composePath: string;
  reportFile: string;
  requireHitAuthorization: true;
  composeEnvironment?: NodeJS.ProcessEnv;
};

export type CacheVerificationPhase = {
  phase_id: string;
  commands: FixedCommand[];
  cleanup: FixedCommand[];
};

export type CacheVerificationReport = {
  schema_version: "v2-029.cache-verification.v1";
  ok: boolean;
  failed_phase_ids: string[];
  phases: OperatorPhase[];
};

type CacheVerificationDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
  writeReport: (path: string, report: CacheVerificationReport) => void;
};

const cacheScope = {
  tenant: "11111111-1111-4111-8111-111111111111",
  store: "22222222-2222-4222-8222-222222222222",
  outlet: "33333333-3333-4333-8333-333333333333",
} as const;

const cacheVerificationPhaseIDs = [
  "cache.preflight_healthy",
  "cache.miss_verified",
  "cache.hit_authorized_each_request",
  "cache.revocation_denied",
  "cache.origin_outage_denied",
  "cache.mtls_sni_denied",
  "cache.public_boundary_denied",
  "cache.disabled_still_authorized",
] as const;

const cacheCandidateSQL = `
SELECT btrim(variant.opaque_reference) || '|' || (
  SELECT count(*)::text FROM api_audit_log WHERE action = 'upload.variant_origin.read'
)
FROM product_image_variant variant
JOIN upload_object parent
  ON parent.tenant_id = variant.tenant_id
 AND parent.store_id = variant.store_id
 AND parent.outlet_id = variant.outlet_id
 AND parent.upload_id = variant.parent_upload_id
JOIN upload_guard_policy guard
  ON guard.tenant_id = variant.tenant_id
 AND guard.store_id = variant.store_id
 AND guard.outlet_id = variant.outlet_id
 AND guard.guard_key = 'uploads.product_image.public_variants.enabled'
WHERE variant.tenant_id = '${cacheScope.tenant}'::uuid
  AND variant.store_id = '${cacheScope.store}'::uuid
  AND variant.outlet_id = '${cacheScope.outlet}'::uuid
  AND parent.state = 'ready'
  AND parent.scan_state = 'clean'
  AND parent.processing_state = 'complete'
  AND guard.enabled = true
ORDER BY variant.created_at DESC
LIMIT 1;
`.trim();

const cacheAuditCountSQL = "SELECT count(*) FROM api_audit_log WHERE action = 'upload.variant_origin.read';";
const cacheDisableGuardSQL = `WITH changed AS (UPDATE upload_guard_policy SET enabled = false, updated_at = now() WHERE tenant_id = '${cacheScope.tenant}'::uuid AND store_id = '${cacheScope.store}'::uuid AND outlet_id = '${cacheScope.outlet}'::uuid AND guard_key = 'uploads.product_image.public_variants.enabled' AND enabled = true RETURNING 1) SELECT CASE count(*) WHEN 1 THEN 'disabled' ELSE 'not-disabled' END FROM changed;`;
const cacheRestoreGuardSQL = `WITH changed AS (UPDATE upload_guard_policy SET enabled = true, updated_at = now() WHERE tenant_id = '${cacheScope.tenant}'::uuid AND store_id = '${cacheScope.store}'::uuid AND outlet_id = '${cacheScope.outlet}'::uuid AND guard_key = 'uploads.product_image.public_variants.enabled' RETURNING 1) SELECT CASE WHEN count(*) > 0 THEN 'restored' ELSE 'not-restored' END FROM changed;`;

const cacheMISSRequest = cacheRequestScript("MISS", true);
const cacheHITRequest = cacheRequestScript("HIT", false);
const cacheDeniedRequest = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
headers=$(mktemp /tmp/cache-denied-headers.XXXXXX)
body=$(mktemp /tmp/cache-denied-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
if wget -S --ca-certificate=/run/secrets/internal_ca_cert -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"; then exit 1; fi
if grep -Eiq 'X-Zapna-Cache-Status: (HIT|MISS|BYPASS)' "$headers"; then exit 1; fi
if [ -s "$body" ] && [ -f /run/zapna-nginx/cache-smoke-body.sha256 ]; then
  test "$(sha256sum "$body" | awk '{print $1}')" != "$(cat /run/zapna-nginx/cache-smoke-body.sha256)"
fi
printf 'DENIED\n'
`.trim();

const cacheMTLSSNINegative = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
if wget -q --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://core:8443/v1/internal/uploads/variant-authorize/$ref"; then exit 1; fi
printf 'DENIED\n'
`.trim();

const cachePublicBoundaryRequest = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
headers=$(mktemp /tmp/cache-boundary-headers.XXXXXX)
body=$(mktemp /tmp/cache-boundary-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
if wget -q --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://images.example.test:8443/variants/staging/$ref?scope=spoof"; then exit 1; fi
wget -S --ca-certificate=/run/secrets/internal_ca_cert \
  --header='X-Zapna-Tenant-ID: 99999999-9999-4999-8999-999999999999' \
  --header='X-Zapna-Store-ID: 99999999-9999-4999-8999-999999999999' \
  --header='X-Zapna-Outlet-ID: 99999999-9999-4999-8999-999999999999' \
  -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"
grep -Eiq 'X-Zapna-Cache-Status: (HIT|MISS)' "$headers"
test "$(sha256sum "$body" | awk '{print $1}')" = "$(cat /run/zapna-nginx/cache-smoke-body.sha256)"
for path in raw/forbidden uploads/finalized/forbidden; do
  : >"$headers"
  if wget -S --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://images.example.test:8443/$path" 2>"$headers"; then exit 1; fi
  if grep -Eiq 'X-Zapna-Cache-Status: (HIT|MISS|BYPASS)' "$headers"; then exit 1; fi
done
printf 'DENIED\n'
`.trim();

const cacheDisabledRequest = cacheRequestScript("BYPASS", false);

function cacheRequestScript(expectedStatus: "MISS" | "HIT" | "BYPASS", persistDigest: boolean): string {
  return `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
headers=$(mktemp /tmp/cache-request-headers.XXXXXX)
body=$(mktemp /tmp/cache-request-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
wget -S --ca-certificate=/run/secrets/internal_ca_cert -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"
grep -Eiq 'X-Zapna-Cache-Status: ${expectedStatus}' "$headers"
test -s "$body"
${persistDigest
    ? "sha256sum \"$body\" | awk '{print $1}' > /run/zapna-nginx/cache-smoke-body.sha256"
    : "test \"$(sha256sum \"$body\" | awk '{print $1}')\" = \"$(cat /run/zapna-nginx/cache-smoke-body.sha256)\""}
printf '${expectedStatus}\\n'
`.trim();
}

export function parseCacheVerificationArgs(args: string[]): CacheVerificationOptions {
  const composePath = valueAfter(args, "--compose");
  const reportFile = valueAfter(args, "--report-file");
  const expected = composePath && reportFile
    ? ["verify-cache", "--require-hit-authorization", "--compose", composePath, "--report-file", reportFile]
    : [];
  if (!composePath || !reportFile || !matchesExactOperatorArgs(args, expected)) {
    throw new Error("cache verification arguments are invalid");
  }
  return { composePath, reportFile, requireHitAuthorization: true };
}

export function buildCacheVerificationPlan(options: CacheVerificationOptions): CacheVerificationPhase[] {
  if (options.requireHitAuthorization !== true) throw new Error("per-HIT authorization is required");
  const prefix = dockerComposePrefix({ composePath: resolve(options.composePath) }, []);
  const command = (phase_id: string, tail: string[]): FixedCommand => ({
    phase_id,
    executable: "docker",
    argv: [...prefix, ...tail],
    environment: options.composeEnvironment,
  });
  const postgres = (phase_id: string, sql: string) => command(phase_id, [
    "exec", "-T", "postgres", "/bin/sh", "-ec",
    'export PGPASSWORD="$(cat /run/secrets/postgres_password)"; exec psql -X -v ON_ERROR_STOP=1 -U postgres -d zapna_v2029_test -At -c "$1"',
    "cache-verification", sql,
  ]);
  const cache = (phase_id: string, script: string) => command(phase_id, ["exec", "-T", "variant-cache", "/bin/sh", "-ec", script]);
  return [
    {
      phase_id: cacheVerificationPhaseIDs[0],
      commands: [
        command("cache.preflight_services", ["ps", "--services", "--status", "running", "core", "variant-cache"]),
        postgres("cache.preflight_candidate", cacheCandidateSQL),
      ], cleanup: [],
    },
    { phase_id: cacheVerificationPhaseIDs[1], commands: [cache("cache.miss_request", cacheMISSRequest)], cleanup: [] },
    { phase_id: cacheVerificationPhaseIDs[2], commands: [cache("cache.hit_request", cacheHITRequest), postgres("cache.hit_audit", cacheAuditCountSQL)], cleanup: [] },
    {
      phase_id: cacheVerificationPhaseIDs[3],
      commands: [postgres("cache.revocation_disable", cacheDisableGuardSQL), cache("cache.revocation_request", cacheDeniedRequest)],
      cleanup: [postgres("cache.revocation_restore", cacheRestoreGuardSQL)],
    },
    {
      phase_id: cacheVerificationPhaseIDs[4],
      commands: [command("cache.origin_pause", ["pause", "core"]), cache("cache.origin_request", cacheDeniedRequest)],
      cleanup: [command("cache.origin_resume", ["unpause", "core"])],
    },
    { phase_id: cacheVerificationPhaseIDs[5], commands: [cache("cache.mtls_sni_request", cacheMTLSSNINegative)], cleanup: [] },
    { phase_id: cacheVerificationPhaseIDs[6], commands: [cache("cache.public_boundary_request", cachePublicBoundaryRequest)], cleanup: [] },
    {
      phase_id: cacheVerificationPhaseIDs[7],
      commands: [
        command("cache.disabled_off", ["exec", "-T", "variant-cache", "/bin/sh", "/opt/zapna/run-cache.sh", "cache-off"]),
        postgres("cache.disabled_audit_before", cacheAuditCountSQL),
        cache("cache.disabled_request", cacheDisabledRequest),
        postgres("cache.disabled_audit_after", cacheAuditCountSQL),
      ],
      cleanup: [command("cache.disabled_restore", ["exec", "-T", "variant-cache", "/bin/sh", "/opt/zapna/run-cache.sh", "cache-on"])],
    },
  ];
}

export function executeCacheVerification(
  options: CacheVerificationOptions,
  dependencies: CacheVerificationDependencies = { run: runFixedCommand, writeReport: writeCacheVerificationReport },
): CacheVerificationReport {
  const plan = buildCacheVerificationPlan(options);
  const phases: OperatorPhase[] = [];
  let reference = "";
  let auditBaseline = -1;
  const activeCleanup: FixedCommand[] = [];
  const run = (command: FixedCommand, input?: string) => safeCacheRun(dependencies.run, input === undefined ? command : { ...command, input });
  try {
    for (const phase of plan) {
      let exitCode = 0;
      try {
        switch (phase.phase_id) {
          case "cache.preflight_healthy": {
            const services = run(phase.commands[0]);
            const serviceSet = new Set(services.stdout.trim().split(/\s+/).filter(Boolean));
            if (services.exitCode !== 0 || serviceSet.size !== 2 || !serviceSet.has("core") || !serviceSet.has("variant-cache")) {
              exitCode = services.exitCode || 1;
              break;
            }
            const candidate = run(phase.commands[1]);
            const parsed = /^([0-9a-f]{64})\|([0-9]+)\s*$/.exec(candidate.stdout);
            if (candidate.exitCode !== 0 || parsed === null) {
              exitCode = candidate.exitCode || 1;
              break;
            }
            reference = parsed[1];
            auditBaseline = Number(parsed[2]);
            if (!Number.isSafeInteger(auditBaseline)) exitCode = 1;
            break;
          }
          case "cache.miss_verified": {
            const result = run(phase.commands[0], `${reference}\n`);
            exitCode = exactCacheMarker(result, "MISS");
            break;
          }
          case "cache.hit_authorized_each_request": {
            const hit = run(phase.commands[0], `${reference}\n`);
            if (exactCacheMarker(hit, "HIT") !== 0) {
              exitCode = hit.exitCode || 1;
              break;
            }
            const audit = run(phase.commands[1]);
            const count = parseCount(audit);
            exitCode = audit.exitCode === 0 && count >= auditBaseline + 2 ? 0 : audit.exitCode || 1;
            if (exitCode === 0) auditBaseline = count;
            break;
          }
          case "cache.revocation_denied":
          case "cache.origin_outage_denied":
          case "cache.disabled_still_authorized": {
            const cleanup = phase.cleanup[0];
            let mutated = false;
            try {
              const first = run(phase.commands[0]);
              mutated = first.exitCode === 0;
              if (mutated) activeCleanup.push(cleanup);
              const mutationMarkerValid = phase.phase_id === "cache.origin_outage_denied"
                ? mutated
                : first.stdout.trim() === "disabled";
              if (!mutated || !mutationMarkerValid) {
                exitCode = first.exitCode || 1;
                break;
              }
              if (phase.phase_id === "cache.disabled_still_authorized") {
                const before = run(phase.commands[1]);
                const beforeCount = parseCount(before);
                const request = run(phase.commands[2], `${reference}\n`);
                const after = run(phase.commands[3]);
                const afterCount = parseCount(after);
                exitCode = before.exitCode === 0 && exactCacheMarker(request, "BYPASS") === 0 && after.exitCode === 0 && afterCount >= beforeCount + 1
                  ? 0 : request.exitCode || before.exitCode || after.exitCode || 1;
              } else {
                const denied = run(phase.commands[1], `${reference}\n`);
                exitCode = exactCacheMarker(denied, "DENIED");
              }
            } finally {
              if (mutated) {
                const cleanupResult = run(cleanup);
                removeActiveCleanup(activeCleanup, cleanup.phase_id);
                if (cleanupResult.exitCode !== 0) exitCode = cleanupResult.exitCode || 1;
              }
            }
            break;
          }
          case "cache.mtls_sni_denied":
          case "cache.public_boundary_denied": {
            const denied = run(phase.commands[0], `${reference}\n`);
            exitCode = exactCacheMarker(denied, "DENIED");
            break;
          }
          default:
            exitCode = 1;
        }
      } catch {
        exitCode = 1;
      }
      phases.push({ phase_id: phase.phase_id, ok: exitCode === 0, exit_code: exitCode });
      if (exitCode !== 0) break;
    }
  } finally {
    for (const cleanup of activeCleanup.reverse()) {
      const result = run(cleanup);
      if (result.exitCode !== 0 && phases.length > 0) {
        phases[phases.length - 1] = { ...phases[phases.length - 1], ok: false, exit_code: result.exitCode || 1 };
      }
    }
    const cleanup = buildCacheCleanupCommand(options);
    const cleanupResult = run(cleanup);
    if (cleanupResult.exitCode !== 0 && phases.length > 0) {
      phases[phases.length - 1] = { ...phases[phases.length - 1], ok: false, exit_code: cleanupResult.exitCode || 1 };
    }
  }
  const report: CacheVerificationReport = {
    schema_version: "v2-029.cache-verification.v1",
    ok: phases.length === plan.length && phases.every((phase) => phase.ok),
    failed_phase_ids: phases.filter((phase) => !phase.ok).map((phase) => phase.phase_id),
    phases,
  };
  dependencies.writeReport(options.reportFile, report);
  return report;
}

function buildCacheCleanupCommand(options: CacheVerificationOptions): FixedCommand {
  return {
    phase_id: "cache.cleanup",
    executable: "docker",
    argv: [...dockerComposePrefix({ composePath: resolve(options.composePath) }, []), "exec", "-T", "variant-cache", "rm", "-f", "/run/zapna-nginx/cache-smoke-body.sha256"],
    environment: options.composeEnvironment,
  };
}

function safeCacheRun(run: CacheVerificationDependencies["run"], command: FixedCommand): FixedCommandResult {
  try {
    const result = run(command);
    return { exitCode: Number.isSafeInteger(result.exitCode) ? result.exitCode : 1, stdout: typeof result.stdout === "string" ? result.stdout : "" };
  } catch {
    return { exitCode: 1, stdout: "" };
  }
}

function exactCacheMarker(result: FixedCommandResult, marker: "MISS" | "HIT" | "BYPASS" | "DENIED"): number {
  return result.exitCode === 0 && result.stdout.trim() === marker ? 0 : result.exitCode || 1;
}

function parseCount(result: FixedCommandResult): number {
  const value = result.stdout.trim();
  return result.exitCode === 0 && /^[0-9]+$/.test(value) ? Number(value) : -1;
}

function removeActiveCleanup(cleanup: FixedCommand[], phaseID: string): void {
  const index = cleanup.findIndex((command) => command.phase_id === phaseID);
  if (index >= 0) cleanup.splice(index, 1);
}

function writeCacheVerificationReport(path: string, report: CacheVerificationReport): void {
  const target = canonicalExternalReportPath(path, repoRoot());
  writeRefuseOverwriteJSONReport(target.path, report, 16 * 1024);
}

function runCLI(args: string[]): number {
  if (args[0] === "generate-test-secrets") return runGenerateTestSecretsCLI(args);
  if (args[0] === "test-up" || args[0] === "test-down") return runSyntheticLifecycleCLI(args);
  if (args[0] === "test-capabilities") return runSyntheticCapabilitiesCLI(args);
  if (args[0] === "verify-artifact-root") return runArtifactRootCLI(args);
  if (args[0] === "verify-cache") return runCacheVerificationCLI(args);
  if (args[0] === "verify-caddy-config") return runCaddyCLI(args);
  if (args[0] !== "verify-compose") return runOperatorCLI(args);
  if (valueAfter(args, "--report") !== "json") {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const composePath = valueAfter(args, "--compose");
  if (!composePath) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const allowUnresolvedDeploymentSecretPaths = args.includes("--allow-unresolved-deployment-secret-paths");
  const testComposePath = valueAfter(args, "--test-compose");
  try {
    const report = testComposePath === undefined
      ? verifyComposeModel(renderCompose(resolve(composePath), allowUnresolvedDeploymentSecretPaths))
      : renderSyntheticCompose(resolve(composePath), resolve(testComposePath));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["compose.render"] })}\n`);
    return 1;
  }
}

function runCacheVerificationCLI(args: string[]): number {
  try {
    const parsed = parseCacheVerificationArgs(args);
    const composePath = resolve(parsed.composePath);
    const preflight = runProductionPreflight({ command: "start-stack", composePath, repoRoot: repoRoot() });
    const report = executeCacheVerification({ ...parsed, composePath, composeEnvironment: preflight.environment });
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    const report: CacheVerificationReport = {
      schema_version: "v2-029.cache-verification.v1",
      ok: false,
      failed_phase_ids: ["cache.preflight_healthy"],
      phases: [{ phase_id: "cache.preflight_healthy", ok: false, exit_code: 1 }],
    };
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return 1;
  }
}

function runSyntheticCapabilitiesCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  const testComposePath = valueAfter(args, "--test-compose");
  const secretsRoot = valueAfter(args, "--secrets-root");
  const stackReportFile = valueAfter(args, "--stack-report-file");
  const reportFile = valueAfter(args, "--report-file");
  if (command !== "test-capabilities" || !composePath || !testComposePath || !secretsRoot || !stackReportFile || !reportFile ||
    !matchesExactOperatorArgs(args, [
      command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot,
      "--stack-report-file", stackReportFile, "--report-file", reportFile,
    ])) return writeOperatorCLIError(command ?? "test-capabilities");
  try {
    const report = executeSyntheticCapabilities({
      composePath: resolve(composePath),
      composePaths: [resolve(composePath), resolve(testComposePath)],
      secretsRoot,
      stackReportFile,
      reportFile,
      repoRoot: repoRoot(),
    });
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "capabilities.preflight");
  }
}

function runArtifactRootCLI(args: string[]): number {
  const root = valueAfter(args, "--root");
  if (!root || !matchesExactOperatorArgs(args, ["verify-artifact-root", "--root", root, "--reject-secret-material", "--report", "json"])) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.artifact-root.v1", ok: false, failed_rule_ids: ["cli.arguments"], file_names: [], checks: [] })}\n`);
    return 1;
  }
  try {
    const report = verifySyntheticArtifactRoot(root, repoRoot(), true);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.artifact-root.v1", ok: false, failed_rule_ids: ["artifact.root_invalid"], file_names: [], checks: [] })}\n`);
    return 1;
  }
}

function runSyntheticLifecycleCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  const testComposePath = valueAfter(args, "--test-compose");
  const secretsRoot = valueAfter(args, "--secrets-root");
  const reportFile = valueAfter(args, "--report-file");
  if ((command !== "test-up" && command !== "test-down") || !composePath || !testComposePath || !secretsRoot || !reportFile) return writeOperatorCLIError(command ?? "invalid");
  const expected = command === "test-down"
    ? [command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot, "--remove-secrets", "--report-file", reportFile]
    : [command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot, "--report-file", reportFile];
  if (!matchesExactOperatorArgs(args, expected)) return writeOperatorCLIError(command);
  try {
    const options = {
      composePath: resolve(composePath),
      composePaths: [resolve(composePath), resolve(testComposePath)],
      secretsRoot,
      reportFile,
      repoRoot: repoRoot(),
    };
    const report = command === "test-up" ? executeSyntheticTestUp(options) : executeSyntheticTestDown(options);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "synthetic.preflight");
  }
}

function runGenerateTestSecretsCLI(args: string[]): number {
  const out = valueAfter(args, "--out");
  if (!out || !matchesExactOperatorArgs(args, ["generate-test-secrets", "--out", out])) {
    return writeOperatorCLIError("generate-test-secrets");
  }
  try {
    generateSyntheticFixtureRoot(out, repoRoot());
    const report = operatorReport("generate-test-secrets", [{ phase_id: "fixtures.generated", ok: true, exit_code: 0 }]);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return 0;
  } catch {
    const report = operatorReport("generate-test-secrets", [{ phase_id: "fixtures.generated", ok: false, exit_code: 1 }]);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return 1;
  }
}

function runCaddyCLI(args: string[]): number {
  const caddyfilePath = valueAfter(args, "--caddyfile");
  if (!caddyfilePath || valueAfter(args, "--report") !== "json" || !matchesExactOperatorArgs(args, ["verify-caddy-config", "--caddyfile", caddyfilePath, "--report", "json"])) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"], checks: [] })}\n`);
    return 1;
  }
  try {
    const report = verifyStorageIngressCaddyModel(adaptPinnedCaddyfile(caddyfilePath));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["caddy.adapt"], checks: [] })}\n`);
    return 1;
  }
}

function runOperatorCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  if (!isOperatorCommand(command) || !composePath || valueAfter(args, "--report") !== "json") {
    return writeOperatorCLIError(typeof command === "string" ? command : "invalid");
  }
  try {
    const absoluteComposePath = resolve(composePath);
    let report;
    switch (command) {
      case "start-openbao":
      case "start-stack":
      case "verify-capabilities":
        if (!matchesExactOperatorArgs(args, [command, "--compose", composePath, "--report", "json"])) return writeOperatorCLIError(command);
        report = executeOperatorPlan(command, {
          composePath: absoluteComposePath,
          composeEnvironment: runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot() }).environment,
        });
        break;
      case "provision-openbao": {
        const runtimeTokenPath = valueAfter(args, "--runtime-token");
        if (!runtimeTokenPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--runtime-token", runtimeTokenPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: runtimeTokenPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        const attendedInput = readAttendedOpenBaoInput();
        report = executeOpenBaoProvision({
          composePath: absoluteComposePath,
          runtimeTokenPath: preflight.outputAuthorityPath,
          attendedInput,
          composeEnvironment: preflight.environment,
        });
        break;
      }
      case "rotate-openbao": {
        const nextRuntimeTokenPath = valueAfter(args, "--next-runtime-token");
        if (!nextRuntimeTokenPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--next-runtime-token", nextRuntimeTokenPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: nextRuntimeTokenPath });
        const currentRuntimeTokenPath = preflight.environment[uploadRCDeploymentSecretEnvironment.openbao_transit_token];
        if (preflight.outputAuthorityPath === undefined || currentRuntimeTokenPath === undefined) throw new Error("canonical rotation authority path is missing");
        const attendedInput = readAttendedOpenBaoInput();
        report = executeOpenBaoRotation({
          composePath: absoluteComposePath,
          currentRuntimeTokenPath,
          nextRuntimeTokenPath: preflight.outputAuthorityPath,
          attendedInput,
          composeEnvironment: preflight.environment,
        });
        break;
      }
      case "provision-storage": {
        const credentialsPath = valueAfter(args, "--credentials");
        if (!credentialsPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--credentials", credentialsPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: credentialsPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        report = executeStorageProvision({
          composePath: absoluteComposePath,
          credentialsPath: preflight.outputAuthorityPath,
          composeEnvironment: preflight.environment,
        });
        break;
      }
    }
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "operator.preflight");
  }
}

function isOperatorCommand(value: string | undefined): value is OperatorCommandName {
  return typeof value === "string" && (uploadRCOperatorCommands as readonly string[]).includes(value);
}

function matchesExactOperatorArgs(actual: string[], expected: string[]): boolean {
  return actual.length === expected.length && actual.every((value, index) => value === expected[index]);
}

function writeOperatorCLIError(command: string, phaseID = "cli.arguments"): number {
  const report = operatorReport(command, [{ phase_id: phaseID, ok: false, exit_code: 1 }]);
  process.stdout.write(`${JSON.stringify(report)}\n`);
  return 1;
}

function repoRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
}

const invokedPath = process.argv[1] ? resolve(process.argv[1]) : "";
if (invokedPath && invokedPath === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
