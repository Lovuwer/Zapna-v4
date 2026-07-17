import process from "node:process";
import { basename, dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { renderCompose } from "./upload-rc-compose-render.ts";
import { dockerComposePrefix, type ComposeTarget } from "./upload-rc-compose.ts";
import { verifyComposeModel, type ComposePolicyReport } from "./upload-rc-compose-policy.ts";
import { adaptPinnedCaddyfile, verifyStorageIngressCaddyModel } from "./upload-rc-caddy.ts";
import { executeOpenBaoProvision, executeOpenBaoRotation, executeOperatorPlan, executeStorageProvision, uploadRCOperatorCommands, type OperatorCommandName } from "./upload-rc-operator.ts";
import { uploadRCDeploymentSecretEnvironment } from "./upload-rc-contract.ts";
import { runProductionPreflight } from "./upload-rc-preflight.ts";
import { operatorReport, writeRefuseOverwriteJSONReport, type OperatorPhase } from "./upload-rc-report.ts";
import { readAttendedOpenBaoInput } from "./upload-rc-secrets.ts";
import { renderSyntheticComposeOverride } from "./upload-rc-synthetic-compose.ts";
import { executeSyntheticTestDown, executeSyntheticTestUp, generateSyntheticFixtureRoot, loadSyntheticRuntimeContext, validateSyntheticFixtureRoot } from "./upload-rc-synthetic.ts";
import {
  bindReleaseArtifactRoot,
  readBoundedJSONArtifact,
  validSyntheticTestUpReport,
  verifyReleaseArtifactRoot,
  verifySyntheticArtifactRoot,
} from "./upload-rc-artifacts.ts";
import { executeSyntheticCapabilities } from "./upload-rc-capabilities.ts";
import { canonicalExternalReportPath, canonicalExternalRoot } from "./upload-rc-external-paths.ts";
import { runFixedCommand, type FixedCommand, type FixedCommandResult } from "./upload-rc-process.ts";
import { withMaterializedSyntheticComposeCommand } from "./upload-rc-synthetic-authority.ts";

export { verifyComposeModel } from "./upload-rc-compose-policy.ts";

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

export type VariantOriginVerificationCLIOptions = {
  composePath: string;
  testComposePath: string;
  secretsRoot: string;
  stackReportFile: string;
  reportFile: string;
};

export type VariantOriginVerificationOptions = ComposeTarget & {
  reportFile: string;
  composeEnvironment?: NodeJS.ProcessEnv;
  executeCommand?: (command: FixedCommand, run: VariantOriginVerificationDependencies["run"]) => FixedCommandResult;
};

export type VariantOriginVerificationPhase = {
  phase_id: string;
  commands: FixedCommand[];
  cleanup: FixedCommand[];
};

export type VariantOriginVerificationReport = {
  schema_version: "v2-029.variant-origin-report.v1";
  ok: boolean;
  failed_phase_ids: string[];
  phases: OperatorPhase[];
};

type VariantOriginVerificationDependencies = {
  run: (command: FixedCommand) => FixedCommandResult;
  writeReport: (path: string, report: VariantOriginVerificationReport) => void;
};

const variantOriginScope = {
  tenant: "11111111-1111-4111-8111-111111111111",
  store: "22222222-2222-4222-8222-222222222222",
  outlet: "33333333-3333-4333-8333-333333333333",
} as const;

const variantOriginVerificationPhaseIDs = [
  "variant_origin.preflight_healthy",
  "variant_origin.no_cache_runtime",
  "variant_origin.first_request_audited",
  "variant_origin.second_request_audited",
  "variant_origin.revocation_denied",
  "variant_origin.state_denied",
  "variant_origin.origin_outage_denied",
  "variant_origin.mtls_sni_denied",
  "variant_origin.public_boundary_denied",
] as const;

const variantOriginCandidateSQL = `
SELECT btrim(variant.opaque_reference) || '|' || encode(variant.content_sha256, 'hex')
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
WHERE variant.tenant_id = '${variantOriginScope.tenant}'::uuid
  AND variant.store_id = '${variantOriginScope.store}'::uuid
  AND variant.outlet_id = '${variantOriginScope.outlet}'::uuid
  AND parent.state = 'ready'
  AND parent.scan_state = 'clean'
  AND parent.processing_state = 'complete'
  AND guard.enabled = true
ORDER BY variant.created_at DESC
LIMIT 1;
`.trim();

const variantOriginAuditCountSQL = `SELECT count(*) FROM api_audit_log WHERE tenant_id = '${variantOriginScope.tenant}'::uuid AND actor_id = 'service:v2-029-upload-variant-origin' AND action = 'upload.variant_origin.read';`;
const variantOriginDisableGuardSQL = `WITH changed AS (UPDATE upload_guard_policy SET enabled = false, updated_at = now() WHERE tenant_id = '${variantOriginScope.tenant}'::uuid AND store_id = '${variantOriginScope.store}'::uuid AND outlet_id = '${variantOriginScope.outlet}'::uuid AND guard_key = 'uploads.product_image.public_variants.enabled' AND enabled = true RETURNING 1) SELECT CASE count(*) WHEN 1 THEN 'disabled' ELSE 'not-disabled' END FROM changed;`;
const variantOriginRestoreGuardSQL = `WITH changed AS (UPDATE upload_guard_policy SET enabled = true, updated_at = now() WHERE tenant_id = '${variantOriginScope.tenant}'::uuid AND store_id = '${variantOriginScope.store}'::uuid AND outlet_id = '${variantOriginScope.outlet}'::uuid AND guard_key = 'uploads.product_image.public_variants.enabled' RETURNING 1) SELECT CASE WHEN count(*) > 0 THEN 'restored' ELSE 'not-restored' END FROM changed;`;
const variantOriginDisableStateSQL = `
WITH target AS (
  SELECT parent.tenant_id, parent.store_id, parent.outlet_id, parent.upload_id
  FROM product_image_variant variant
  JOIN upload_object parent
    ON parent.tenant_id = variant.tenant_id
   AND parent.store_id = variant.store_id
   AND parent.outlet_id = variant.outlet_id
   AND parent.upload_id = variant.parent_upload_id
  WHERE variant.tenant_id = '${variantOriginScope.tenant}'::uuid
    AND variant.store_id = '${variantOriginScope.store}'::uuid
    AND variant.outlet_id = '${variantOriginScope.outlet}'::uuid
    AND variant.opaque_reference = :'ref'
), changed AS (
  UPDATE upload_object parent
  SET state = 'failed_processing', processing_state = 'failed', updated_at = now()
  FROM target
  WHERE parent.tenant_id = target.tenant_id
    AND parent.store_id = target.store_id
    AND parent.outlet_id = target.outlet_id
    AND parent.upload_id = target.upload_id
    AND parent.state = 'ready'
    AND parent.scan_state = 'clean'
    AND parent.processing_state = 'complete'
  RETURNING 1
)
SELECT CASE count(*) WHEN 1 THEN 'disabled' ELSE 'not-disabled' END FROM changed;
`.trim();
const variantOriginRestoreStateSQL = `
WITH target AS (
  SELECT parent.tenant_id, parent.store_id, parent.outlet_id, parent.upload_id
  FROM product_image_variant variant
  JOIN upload_object parent
    ON parent.tenant_id = variant.tenant_id
   AND parent.store_id = variant.store_id
   AND parent.outlet_id = variant.outlet_id
   AND parent.upload_id = variant.parent_upload_id
  WHERE variant.tenant_id = '${variantOriginScope.tenant}'::uuid
    AND variant.store_id = '${variantOriginScope.store}'::uuid
    AND variant.outlet_id = '${variantOriginScope.outlet}'::uuid
    AND variant.opaque_reference = :'ref'
), changed AS (
  UPDATE upload_object parent
  SET state = 'ready', processing_state = 'complete', updated_at = now()
  FROM target
  WHERE parent.tenant_id = target.tenant_id
    AND parent.store_id = target.store_id
    AND parent.outlet_id = target.outlet_id
    AND parent.upload_id = target.upload_id
    AND parent.state = 'failed_processing'
    AND parent.scan_state = 'clean'
    AND parent.processing_state = 'failed'
  RETURNING 1
)
SELECT CASE count(*) WHEN 1 THEN 'restored' ELSE 'not-restored' END FROM changed;
`.trim();

const variantOriginRequest = `
set -eu
IFS='|' read -r ref expected_sha
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
case "$expected_sha" in (*[!0-9a-f]*|'') exit 1;; esac
[ "\${#ref}" -eq 64 ] && [ "\${#expected_sha}" -eq 64 ]
headers=$(mktemp /tmp/variant-origin-headers.XXXXXX)
body=$(mktemp /tmp/variant-origin-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
wget -S --ca-certificate=/run/secrets/internal_ca_cert -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"
grep -Eiq 'Cache-Control: no-store' "$headers"
grep -Eiq 'Content-Type: image/(jpeg|png|webp)' "$headers"
grep -Eiq 'Content-Length: [1-9][0-9]*' "$headers"
test -s "$body"
test "$(wc -c <"$body" | tr -d ' ')" = "$(sed -n 's/^[[:space:]]*Content-Length:[[:space:]]*\\([0-9][0-9]*\\).*/\\1/ip' "$headers" | tail -n 1)"
test "$(sha256sum "$body" | awk '{print $1}')" = "$expected_sha"
if grep -Eiq 'X-Zapna-Cache-Status:|^[[:space:]]*(Age|Via):|^[[:space:]]*Set-Cookie:' "$headers"; then exit 1; fi
printf 'ORIGIN\n'
`.trim();

const variantOriginNoCacheRuntime = `
set -eu
config=$(mktemp /tmp/variant-origin-nginx.XXXXXX)
trap 'rm -f "$config"' EXIT HUP INT TERM
nginx -T -c /run/zapna-nginx/nginx.conf >"$config" 2>&1
grep -Eq '^[[:space:]]*proxy_cache[[:space:]]+off;' "$config"
if awk '$1 == "proxy_cache" && $2 != "off;" { bad=1 } END { exit bad ? 0 : 1 }' "$config"; then exit 1; fi
if grep -Eiq 'proxy_cache_(path|key|valid|bypass|lock)|proxy_no_cache|X-Zapna-Cache-Status|/var/cache/nginx|cache-mode-(on|off)' "$config"; then exit 1; fi
printf 'NO_CACHE\n'
`.trim();

const variantOriginDeniedRequest = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
headers=$(mktemp /tmp/variant-origin-denied-headers.XXXXXX)
body=$(mktemp /tmp/variant-origin-denied-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
if wget -S --ca-certificate=/run/secrets/internal_ca_cert -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"; then exit 1; fi
if grep -Eiq 'X-Zapna-Cache-Status:|^[[:space:]]*(Age|Via):' "$headers"; then exit 1; fi
printf 'DENIED\n'
`.trim();

const variantOriginMTLSSNINegative = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
if wget -q --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://core:8443/v1/internal/uploads/variant-origin/$ref"; then exit 1; fi
printf 'DENIED\n'
`.trim();

const variantOriginPublicBoundaryRequest = `
set -eu
IFS= read -r ref
case "$ref" in (*[!0-9a-f]*|'') exit 1;; esac
headers=$(mktemp /tmp/variant-origin-boundary-headers.XXXXXX)
body=$(mktemp /tmp/variant-origin-boundary-body.XXXXXX)
trap 'rm -f "$headers" "$body"' EXIT HUP INT TERM
if wget -q --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://images.example.test:8443/variants/staging/$ref?scope=spoof"; then exit 1; fi
wget -S --ca-certificate=/run/secrets/internal_ca_cert \
  --header='X-Zapna-Tenant-ID: 99999999-9999-4999-8999-999999999999' \
  --header='X-Zapna-Store-ID: 99999999-9999-4999-8999-999999999999' \
  --header='X-Zapna-Outlet-ID: 99999999-9999-4999-8999-999999999999' \
  -O "$body" "https://images.example.test:8443/variants/staging/$ref" 2>"$headers"
grep -Eiq 'Cache-Control: no-store' "$headers"
test -s "$body"
if grep -Eiq 'X-Zapna-Cache-Status:|^[[:space:]]*(Age|Via):' "$headers"; then exit 1; fi
for path in raw/forbidden uploads/finalized/forbidden; do
  : >"$headers"
  if wget -S --ca-certificate=/run/secrets/internal_ca_cert -O /dev/null "https://images.example.test:8443/$path" 2>"$headers"; then exit 1; fi
  if grep -Eiq 'X-Zapna-Cache-Status:|^[[:space:]]*(Age|Via):' "$headers"; then exit 1; fi
done
printf 'DENIED\n'
`.trim();

export function parseVariantOriginVerificationArgs(args: string[]): VariantOriginVerificationCLIOptions {
  const composePath = valueAfter(args, "--compose");
  const testComposePath = valueAfter(args, "--test-compose");
  const secretsRoot = valueAfter(args, "--secrets-root");
  const stackReportFile = valueAfter(args, "--stack-report-file");
  const reportFile = valueAfter(args, "--report-file");
  const expected = composePath && testComposePath && secretsRoot && stackReportFile && reportFile
    ? [
      "verify-origin", "--compose", composePath,
      "--test-compose", testComposePath, "--secrets-root", secretsRoot,
      "--stack-report-file", stackReportFile, "--report-file", reportFile,
    ]
    : [];
  if (!composePath || !testComposePath || !secretsRoot || !stackReportFile || !reportFile || !matchesExactOperatorArgs(args, expected)) {
    throw new Error("variant origin verification arguments are invalid");
  }
  return { composePath, testComposePath, secretsRoot, stackReportFile, reportFile };
}

export function loadVariantOriginVerificationRuntime(options: VariantOriginVerificationCLIOptions, repositoryRoot: string): VariantOriginVerificationOptions {
  const reportTarget = canonicalExternalReportPath(options.reportFile, repositoryRoot);
  const stackReportRoot = canonicalExternalRoot(dirname(options.stackReportFile), repositoryRoot, { mustExist: true });
  const stackReportPath = resolve(stackReportRoot, basename(options.stackReportFile));
  if (basename(stackReportPath) !== "rc-stack-report.json" || reportTarget.root !== stackReportRoot) {
    throw new Error("synthetic stack evidence authority is invalid");
  }
  const stackReport = validSyntheticTestUpReport(readBoundedJSONArtifact(stackReportPath));
  if (stackReport === undefined) throw new Error("synthetic stack evidence is invalid");
  const composePath = resolve(options.composePath);
  const testComposePath = resolve(options.testComposePath);
  const runtime = loadSyntheticRuntimeContext({
    composePath,
    composePaths: [composePath, testComposePath],
    secretsRoot: options.secretsRoot,
    reportFile: options.reportFile,
    repoRoot: repositoryRoot,
  }, stackReport.authorityProof);
  if (runtime.instanceID !== stackReport.instanceID) throw new Error("synthetic stack evidence instance is invalid");
  const validateAuthority = () => validateSyntheticFixtureRoot(runtime.root, repositoryRoot, true, stackReport.authorityProof);
  return {
    ...runtime.target,
    reportFile: options.reportFile,
    composeEnvironment: runtime.environment,
    executeCommand(command, run) {
      validateAuthority();
      try {
        return withMaterializedSyntheticComposeCommand(runtime.authority, runtime.root, repositoryRoot, command, run);
      } finally {
        validateAuthority();
      }
    },
  };
}

export function executeSyntheticVariantOriginVerification(
  options: VariantOriginVerificationCLIOptions,
  dependencies: VariantOriginVerificationDependencies = { run: runFixedCommand, writeReport: writeVariantOriginVerificationReport },
): VariantOriginVerificationReport {
  return executeVariantOriginVerification(loadVariantOriginVerificationRuntime(options, repoRoot()), dependencies);
}

export function buildVariantOriginVerificationPlan(options: VariantOriginVerificationOptions): VariantOriginVerificationPhase[] {
  const prefix = dockerComposePrefix(options, ["verification"]);
  const command = (phase_id: string, tail: string[]): FixedCommand => ({
    phase_id,
    executable: "docker",
    argv: [...prefix, ...tail],
    environment: options.composeEnvironment,
  });
  const postgres = (phase_id: string, sql: string) => command(phase_id, [
    "exec", "-T", "postgres", "/bin/sh", "-ec",
    'export PGPASSWORD="$(cat /run/secrets/postgres_password)"; exec psql -X -v ON_ERROR_STOP=1 -U postgres -d zapna_v2029_test -At -c "$1"',
    "variant-origin-verification", sql,
  ]);
  const postgresForReference = (phase_id: string, sql: string) => command(phase_id, [
    "exec", "-T", "postgres", "/bin/sh", "-ec",
    'IFS= read -r ref; case "$ref" in (*[!0-9a-f]*|"") exit 1;; esac; [ "${#ref}" -eq 64 ]; export PGPASSWORD="$(cat /run/secrets/postgres_password)"; exec psql -X -v ON_ERROR_STOP=1 -v "ref=$ref" -U postgres -d zapna_v2029_test -At -c "$1"',
    "variant-origin-verification", sql,
  ]);
  const candidatePoll = command("variant_origin.preflight_candidate", [
    "exec", "-T", "postgres", "/bin/sh", "-ec",
    'export PGPASSWORD="$(cat /run/secrets/postgres_password)"; attempt=0; while [ "$attempt" -lt 90 ]; do candidate="$(psql -X -v ON_ERROR_STOP=1 -U postgres -d zapna_v2029_test -At -c "$1")"; if [ -n "$candidate" ]; then printf "%s\\n" "$candidate"; exit 0; fi; attempt=$((attempt + 1)); sleep 1; done; printf "%s\\n" "candidate unavailable after bounded wait" >&2; exit 1',
    "variant-origin-verification", variantOriginCandidateSQL,
  ]);
  const gateway = (phase_id: string, script: string) => command(phase_id, ["exec", "-T", "variant-cache", "/bin/sh", "-ec", script]);
  const auditedRequest = (ordinal: "first" | "second"): VariantOriginVerificationPhase => ({
    phase_id: `variant_origin.${ordinal}_request_audited`,
    commands: [
      postgres(`variant_origin.${ordinal}_audit_before`, variantOriginAuditCountSQL),
      gateway(`variant_origin.${ordinal}_request`, variantOriginRequest),
      postgres(`variant_origin.${ordinal}_audit_after`, variantOriginAuditCountSQL),
    ],
    cleanup: [],
  });
  return [
    {
      phase_id: variantOriginVerificationPhaseIDs[0],
      commands: [
        command("variant_origin.preflight_services", ["ps", "--services", "--status", "running", "core", "variant-cache"]),
        candidatePoll,
      ], cleanup: [],
    },
    {
      phase_id: variantOriginVerificationPhaseIDs[1],
      commands: [gateway("variant_origin.no_cache_runtime", variantOriginNoCacheRuntime)],
      cleanup: [],
    },
    auditedRequest("first"),
    auditedRequest("second"),
    {
      phase_id: variantOriginVerificationPhaseIDs[4],
      commands: [postgres("variant_origin.revocation_disable", variantOriginDisableGuardSQL), gateway("variant_origin.revocation_request", variantOriginDeniedRequest)],
      cleanup: [postgres("variant_origin.revocation_restore", variantOriginRestoreGuardSQL)],
    },
    {
      phase_id: variantOriginVerificationPhaseIDs[5],
      commands: [postgresForReference("variant_origin.state_disable", variantOriginDisableStateSQL), gateway("variant_origin.state_request", variantOriginDeniedRequest)],
      cleanup: [postgresForReference("variant_origin.state_restore", variantOriginRestoreStateSQL)],
    },
    {
      phase_id: variantOriginVerificationPhaseIDs[6],
      commands: [command("variant_origin.origin_pause", ["pause", "core"]), gateway("variant_origin.origin_request", variantOriginDeniedRequest)],
      cleanup: [command("variant_origin.origin_resume", ["unpause", "core"])],
    },
    { phase_id: variantOriginVerificationPhaseIDs[7], commands: [gateway("variant_origin.mtls_sni_request", variantOriginMTLSSNINegative)], cleanup: [] },
    { phase_id: variantOriginVerificationPhaseIDs[8], commands: [gateway("variant_origin.public_boundary_request", variantOriginPublicBoundaryRequest)], cleanup: [] },
  ];
}

export function executeVariantOriginVerification(
  options: VariantOriginVerificationOptions,
  dependencies: VariantOriginVerificationDependencies = { run: runFixedCommand, writeReport: writeVariantOriginVerificationReport },
): VariantOriginVerificationReport {
  const plan = buildVariantOriginVerificationPlan(options);
  const phases: OperatorPhase[] = [];
  let reference = "";
  let contentSHA256 = "";
  const activeCleanup: FixedCommand[] = [];
  const executeCommand = options.executeCommand;
  const activeRun = executeCommand === undefined
    ? dependencies.run
    : (command: FixedCommand) => executeCommand(command, dependencies.run);
  const run = (command: FixedCommand, input?: string) => safeVariantOriginRun(activeRun, input === undefined ? command : { ...command, input });
  try {
    for (const phase of plan) {
      let exitCode = 0;
      try {
        switch (phase.phase_id) {
          case "variant_origin.preflight_healthy": {
            const services = run(phase.commands[0]);
            const serviceSet = new Set(services.stdout.trim().split(/\s+/).filter(Boolean));
            if (services.exitCode !== 0 || serviceSet.size !== 2 || !serviceSet.has("core") || !serviceSet.has("variant-cache")) {
              exitCode = services.exitCode || 1;
              break;
            }
            const candidate = run(phase.commands[1]);
            const parsed = /^([0-9a-f]{64})\|([0-9a-f]{64})\s*$/.exec(candidate.stdout);
            if (candidate.exitCode !== 0 || parsed === null) {
              exitCode = candidate.exitCode || 1;
              break;
            }
            reference = parsed[1];
            contentSHA256 = parsed[2];
            break;
          }
          case "variant_origin.no_cache_runtime": {
            const result = run(phase.commands[0]);
            exitCode = exactVariantOriginMarker(result, "NO_CACHE");
            break;
          }
          case "variant_origin.first_request_audited":
          case "variant_origin.second_request_audited": {
            const before = run(phase.commands[0]);
            const beforeCount = parseCount(before);
            const request = run(phase.commands[1], `${reference}|${contentSHA256}\n`);
            const after = run(phase.commands[2]);
            const afterCount = parseCount(after);
            exitCode = before.exitCode === 0 && beforeCount >= 0 && exactVariantOriginMarker(request, "ORIGIN") === 0 &&
              after.exitCode === 0 && afterCount === beforeCount + 1
              ? 0 : before.exitCode || request.exitCode || after.exitCode || 1;
            break;
          }
          case "variant_origin.revocation_denied":
          case "variant_origin.state_denied":
          case "variant_origin.origin_outage_denied": {
            const cleanup = phase.cleanup[0];
            const referenceScoped = phase.phase_id === "variant_origin.state_denied";
            const cleanupCommand = referenceScoped ? { ...cleanup, input: `${reference}\n` } : cleanup;
            let mutated = false;
            try {
              const first = run(phase.commands[0], referenceScoped ? `${reference}\n` : undefined);
              mutated = first.exitCode === 0;
              if (mutated) activeCleanup.push(cleanupCommand);
              const mutationMarkerValid = phase.phase_id === "variant_origin.origin_outage_denied"
                ? mutated
                : first.stdout.trim() === "disabled";
              if (!mutated || !mutationMarkerValid) {
                exitCode = first.exitCode || 1;
                break;
              }
              const denied = run(phase.commands[1], `${reference}\n`);
              exitCode = exactVariantOriginMarker(denied, "DENIED");
            } finally {
              if (mutated) {
                const cleanupResult = run(cleanupCommand);
                removeActiveCleanup(activeCleanup, cleanup.phase_id);
                if (cleanupResult.exitCode !== 0) exitCode = cleanupResult.exitCode || 1;
              }
            }
            break;
          }
          case "variant_origin.mtls_sni_denied":
          case "variant_origin.public_boundary_denied": {
            const denied = run(phase.commands[0], `${reference}\n`);
            exitCode = exactVariantOriginMarker(denied, "DENIED");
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
  }
  const report: VariantOriginVerificationReport = {
    schema_version: "v2-029.variant-origin-report.v1",
    ok: phases.length === plan.length && phases.every((phase) => phase.ok),
    failed_phase_ids: phases.filter((phase) => !phase.ok).map((phase) => phase.phase_id),
    phases,
  };
  dependencies.writeReport(options.reportFile, report);
  return report;
}

function safeVariantOriginRun(run: VariantOriginVerificationDependencies["run"], command: FixedCommand): FixedCommandResult {
  try {
    const result = run(command);
    return { exitCode: Number.isSafeInteger(result.exitCode) ? result.exitCode : 1, stdout: typeof result.stdout === "string" ? result.stdout : "" };
  } catch {
    return { exitCode: 1, stdout: "" };
  }
}

function exactVariantOriginMarker(result: FixedCommandResult, marker: "NO_CACHE" | "ORIGIN" | "DENIED"): number {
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

function writeVariantOriginVerificationReport(path: string, report: VariantOriginVerificationReport): void {
  const target = canonicalExternalReportPath(path, repoRoot());
  writeRefuseOverwriteJSONReport(target.path, report, 16 * 1024);
}

function runCLI(args: string[]): number {
  if (args[0] === "generate-test-secrets") return runGenerateTestSecretsCLI(args);
  if (args[0] === "test-up" || args[0] === "test-down") return runSyntheticLifecycleCLI(args);
  if (args[0] === "test-capabilities") return runSyntheticCapabilitiesCLI(args);
  if (args[0] === "bind-artifact-root") return runBindArtifactRootCLI(args);
  if (args[0] === "verify-artifact-root") return runArtifactRootCLI(args);
  if (args[0] === "verify-origin") return runVariantOriginVerificationCLI(args);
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

function runVariantOriginVerificationCLI(args: string[]): number {
  try {
    const parsed = parseVariantOriginVerificationArgs(args);
    const report = executeSyntheticVariantOriginVerification(parsed);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    const report: VariantOriginVerificationReport = {
      schema_version: "v2-029.variant-origin-report.v1",
      ok: false,
      failed_phase_ids: ["variant_origin.preflight_healthy"],
      phases: [{ phase_id: "variant_origin.preflight_healthy", ok: false, exit_code: 1 }],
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

function runBindArtifactRootCLI(args: string[]): number {
  const root = valueAfter(args, "--root");
  const deploymentSecretsRoot = valueAfter(args, "--deployment-secrets-root");
  const verifiedImplementationSHA = valueAfter(args, "--verified-implementation-sha");
  const window = valueAfter(args, "--window");
  const reportFile = valueAfter(args, "--report-file");
  if (!root || !deploymentSecretsRoot || !verifiedImplementationSHA || !window || !reportFile ||
    !matchesExactOperatorArgs(args, [
      "bind-artifact-root", "--root", root, "--deployment-secrets-root", deploymentSecretsRoot,
      "--verified-implementation-sha", verifiedImplementationSHA, "--window", window, "--report-file", reportFile,
    ])) return writeArtifactRootCLIError("cli.arguments");
  try {
    const manifest = bindReleaseArtifactRoot({
      root,
      deploymentSecretsRoot,
      verifiedImplementationSHA,
      window,
      reportFile,
      repoRoot: repoRoot(),
    });
    process.stdout.write(`${JSON.stringify(manifest)}\n`);
    return 0;
  } catch {
    return writeArtifactRootCLIError("artifact.bind_failed");
  }
}

function runArtifactRootCLI(args: string[]): number {
  const root = valueAfter(args, "--root");
  const deploymentSecretsRoot = valueAfter(args, "--deployment-secrets-root");
  if (root && deploymentSecretsRoot) {
    const expectedSHA = valueAfter(args, "--expected-verified-implementation-sha");
    const exactArgs = expectedSHA === undefined
      ? ["verify-artifact-root", "--root", root, "--deployment-secrets-root", deploymentSecretsRoot, "--reject-secret-material", "--report", "json"]
      : [
        "verify-artifact-root", "--root", root, "--deployment-secrets-root", deploymentSecretsRoot,
        "--expected-verified-implementation-sha", expectedSHA, "--reject-secret-material", "--report", "json",
      ];
    if (!matchesExactOperatorArgs(args, exactArgs)) return writeArtifactRootCLIError("cli.arguments");
    try {
      const report = verifyReleaseArtifactRoot({
        root,
        deploymentSecretsRoot,
        expectedVerifiedImplementationSHA: expectedSHA,
        rejectSecretMaterial: true,
        repoRoot: repoRoot(),
      });
      process.stdout.write(`${JSON.stringify(report)}\n`);
      return report.ok ? 0 : 1;
    } catch {
      return writeArtifactRootCLIError("artifact.root_invalid");
    }
  }
  if (!root || !matchesExactOperatorArgs(args, ["verify-artifact-root", "--root", root, "--reject-secret-material", "--report", "json"])) {
    return writeArtifactRootCLIError("cli.arguments");
  }
  try {
    const report = verifySyntheticArtifactRoot(root, repoRoot(), true);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeArtifactRootCLIError("artifact.root_invalid");
  }
}

function writeArtifactRootCLIError(ruleID: string): number {
  process.stdout.write(`${JSON.stringify({
    schema_version: "v2-029.artifact-root.v1",
    ok: false,
    failed_rule_ids: [ruleID],
    file_names: [],
    checks: [],
  })}\n`);
  return 1;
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
