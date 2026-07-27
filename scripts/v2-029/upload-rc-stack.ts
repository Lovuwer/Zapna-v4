import { createHash, randomBytes } from "node:crypto";
import {
  closeSync,
  constants,
  fstatSync,
  openSync,
  readFileSync,
  readdirSync,
  writeFileSync,
} from "node:fs";
import process from "node:process";
import { basename, dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { renderCompose, renderComposeJSON } from "./upload-rc-compose-render.ts";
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
  loadReleaseStackRunProof,
  parseUniqueJSON,
  parseReleaseStackRunProof,
  readBoundedJSONArtifact,
  releaseArtifactFiles,
  requireRollbackDrillReport,
  requireReleaseDownReport,
  type StackRunProof,
  validSyntheticTestUpReport,
  verifyReleaseArtifactRoot,
  verifySyntheticArtifactRoot,
} from "./upload-rc-artifacts.ts";
import {
  abortNewReleaseProducerSession,
  createReleaseProducerSession,
  generateReleaseProducerSigningKeyPair,
  loadReleaseTeardownAuthority,
  releaseProducerSessionExists,
  removeReleaseProducerSession,
  verifyReleaseProducerJournal,
  type ReleaseProducerEntries,
  type ReleaseProducerSessionOptions,
} from "./upload-release-producer-session.ts";
import { executeProviderCapabilities, executeSyntheticCapabilities } from "./upload-rc-capabilities.ts";
import { canonicalExternalReportPath, canonicalExternalRoot, requireDistinctNonAncestorRoots } from "./upload-rc-external-paths.ts";
import {
  runFixedCommand,
  sanitizedDeploymentToolEnvironment,
  type FixedCommand,
  type FixedCommandResult,
} from "./upload-rc-process.ts";
import { withMaterializedSyntheticComposeCommand } from "./upload-rc-synthetic-authority.ts";
import {
  requireSeaweedRuntimeProof,
  seaweedPatchImageInspectCommand,
  seaweedRuntimeBinaryHashCommand,
  seaweedRuntimeImageInspectCommand,
  uploadRCSeaweedPatchedImage,
  verifySeaweedPatchImageInspectionOutput,
  verifySeaweedPatchProvenance,
  verifySeaweedRuntimeImageInspectionOutput,
  verifyWeedBinarySHA256Output,
} from "./upload-rc-seaweed-patch.ts";

export { verifyComposeModel } from "./upload-rc-compose-policy.ts";

const coreContainerInspectFormat = '{"container_id":{{json .Id}},"image_id":{{json .Image}}}';
const rollbackDrillBinaryPath = "/usr/local/bin/upload-rollback-drill";
const rollbackDrillContainerReportPath = "/tmp/rollback-drill-report.json";

export const uploadRCRecoveryBackupEnvironmentVariables = [
  "ZAPNA_V2_029_MAINTENANCE_EPOCH",
  "ZAPNA_V2_029_OFFSITE_BACKUP_CA_CERT_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_REPOSITORY_PASSWORD_FILE",
  "ZAPNA_V2_029_OFFSITE_BACKUP_WRITER_CREDENTIALS_FILE",
  "ZAPNA_V2_029_POSTGRES_CREDENTIALS_FILE",
  "ZAPNA_V2_029_RECOVERY_EVIDENCE_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_ROOT_DIRECTORY",
  "ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE",
  "ZAPNA_V2_029_SOURCE_LEASE_ID",
  "ZAPNA_V2_029_UPLOAD_BACKUP_AGE_RECIPIENTS_FILE",
  "ZAPNA_V2_029_UPLOAD_BACKUP_SERVICE_AUTHORIZATION_FILE",
  "ZAPNA_V2_029_UPLOAD_DEPLOYMENT_INVENTORY_FILE",
  "ZAPNA_V2_029_UPLOAD_OPENBAO_SNAPSHOT_TOKEN_FILE",
  "ZAPNA_V2_029_UPLOAD_PRE_EPOCH_POLICY_FILE",
  "ZAPNA_V2_029_UPLOAD_STORAGE_DRAIN_URL_FILE",
] as const;

const forbiddenRecoveryAuthorityDuplicates = [
  "ZAPNA_V2_029_CORE_ENVIRONMENT",
  "ZAPNA_V2_029_OPENBAO_ADDRESS",
  "ZAPNA_V2_029_UPLOAD_S3_ADDRESSING_STYLE",
  "ZAPNA_V2_029_UPLOAD_S3_BUCKET",
  "ZAPNA_V2_029_UPLOAD_S3_ENDPOINT",
  "ZAPNA_V2_029_UPLOAD_S3_KMS_KEY_ID",
  "ZAPNA_V2_029_UPLOAD_S3_REGION",
  "ZAPNA_V2_029_UPLOAD_STORAGE_REFERENCE_KEYRING_FILE",
] as const;

const canonicalRecoveryRuntimeEnvironment = {
  ZAPNA_V2_029_CORE_ENVIRONMENT: "local",
  ZAPNA_V2_029_OPENBAO_ADDRESS: "https://openbao:8200",
  ZAPNA_V2_029_UPLOAD_S3_ADDRESSING_STYLE: "path",
  ZAPNA_V2_029_UPLOAD_S3_ENDPOINT: "https://storage-ingress:8333",
  ZAPNA_V2_029_UPLOAD_S3_REGION: "self-hosted-region",
} as const;

const exactUploadProviderEnvironmentKeys = [
  "ZAPNA_TEST_S3_BUCKET",
  "ZAPNA_TEST_S3_KMS_KEY_ID",
] as const;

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
const variantOriginGuardLockSQL = `SELECT pg_advisory_xact_lock(hashtextextended('v2-029:upload-guard:' || '${variantOriginScope.tenant}'::uuid::text || ':' || '${variantOriginScope.store}'::uuid::text || ':' || '${variantOriginScope.outlet}'::uuid::text, 0))`;
const variantOriginDisableGuardSQL = `WITH guard_lock AS (${variantOriginGuardLockSQL}), changed AS (UPDATE upload_guard_policy guard SET enabled = false, updated_at = now() FROM guard_lock WHERE guard.tenant_id = '${variantOriginScope.tenant}'::uuid AND guard.store_id = '${variantOriginScope.store}'::uuid AND guard.outlet_id = '${variantOriginScope.outlet}'::uuid AND guard.guard_key = 'uploads.product_image.public_variants.enabled' AND guard.enabled = true RETURNING 1) SELECT CASE count(*) WHEN 1 THEN 'disabled' ELSE 'not-disabled' END FROM changed;`;
const variantOriginRestoreGuardSQL = `WITH guard_lock AS (${variantOriginGuardLockSQL}), changed AS (UPDATE upload_guard_policy guard SET enabled = true, updated_at = now() FROM guard_lock WHERE guard.tenant_id = '${variantOriginScope.tenant}'::uuid AND guard.store_id = '${variantOriginScope.store}'::uuid AND guard.outlet_id = '${variantOriginScope.outlet}'::uuid AND guard.guard_key = 'uploads.product_image.public_variants.enabled' RETURNING 1) SELECT CASE WHEN count(*) > 0 THEN 'restored' ELSE 'not-restored' END FROM changed;`;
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
  if (args[0]?.startsWith("release-")) return runProductionReleaseCLI(args);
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

function runProductionReleaseCLI(args: string[]): number {
  const command = args[0] ?? "invalid";
  const compose = valueAfter(args, "--compose");
  const recoveryCompose = valueAfter(args, "--recovery-compose");
  const secretsRoot = valueAfter(args, "--deployment-secrets-root");
  const reportFile = valueAfter(args, "--report-file");
  const stackReportFile = valueAfter(args, "--stack-report-file");
  const exact = command === "release-preflight"
    ? compose && secretsRoot && matchesExactOperatorArgs(args, [command, "--compose", compose, "--deployment-secrets-root", secretsRoot, "--report", "json"])
    : command === "release-up" || command === "release-down"
      ? compose && secretsRoot && reportFile && matchesExactOperatorArgs(args, [command, "--compose", compose, "--deployment-secrets-root", secretsRoot, "--report-file", reportFile])
      : command === "release-capabilities"
        ? compose && secretsRoot && stackReportFile && reportFile && matchesExactOperatorArgs(args, [
          command, "--compose", compose, "--deployment-secrets-root", secretsRoot,
          "--stack-report-file", stackReportFile, "--report-file", reportFile,
        ])
        : command === "release-rollback-drill"
          ? compose && secretsRoot && stackReportFile && reportFile && matchesExactOperatorArgs(args, [
            command, "--compose", compose, "--deployment-secrets-root", secretsRoot,
            "--stack-report-file", stackReportFile, "--report-file", reportFile,
          ])
        : command === "release-variant-origin"
          ? compose && secretsRoot && reportFile && matchesExactOperatorArgs(args, [
            command, "--require-cache-disabled", "--compose", compose,
            "--deployment-secrets-root", secretsRoot, "--report-file", reportFile,
          ])
          : command === "release-backup"
            ? compose && recoveryCompose && secretsRoot && matchesExactOperatorArgs(args, [
              command, "--compose", compose, "--recovery-compose", recoveryCompose,
              "--deployment-secrets-root", secretsRoot, "--report", "json",
            ])
          : false;
  if (!exact || !compose || !secretsRoot) return writeOperatorCLIError(command, "cli.arguments");
  const composePath = resolve(compose);
  if (command === "release-down" && reportFile) {
    let environment = sanitizedDeploymentToolEnvironment(process.env);
    let preflightOK = false;
    try {
      environment = productionReleasePreflight(composePath, secretsRoot).environment;
      preflightOK = true;
    } catch {
      preflightOK = false;
    }
    const report = executeProductionReleaseDown(composePath, reportFile, environment, preflightOK);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok === true ? 0 : 1;
  }
  try {
    const preflight = productionReleasePreflight(composePath, secretsRoot);
    if (command === "release-preflight") {
      const report = operatorReport(command, [{ phase_id: "release.preflight", ok: true, exit_code: 0 }]);
      process.stdout.write(`${JSON.stringify(report)}\n`);
      return 0;
    }
    if (reportFile) {
      const secretAuthority = canonicalExternalRoot(secretsRoot, repoRoot(), { mustExist: true });
      const reportAuthority = canonicalExternalRoot(dirname(reportFile), repoRoot(), { mustExist: true });
      requireDistinctNonAncestorRoots(secretAuthority, reportAuthority);
    }
    let report: Record<string, unknown>;
    if (command === "release-up" && reportFile) {
      report = executeProductionReleaseUp(composePath, reportFile, preflight.environment);
    } else if (command === "release-capabilities" && stackReportFile && reportFile) {
      report = executeProductionReleaseCapabilities(composePath, stackReportFile, reportFile, preflight.environment);
    } else if (command === "release-rollback-drill" && stackReportFile && reportFile) {
      report = executeProductionRollbackDrill(composePath, stackReportFile, reportFile, preflight.environment);
    } else if (command === "release-variant-origin" && reportFile) {
      report = executeProductionReleaseVariantOrigin(composePath, reportFile, preflight.environment);
    } else if (command === "release-backup" && recoveryCompose) {
      report = executeProductionRecoveryBackup(
        composePath,
        resolve(recoveryCompose),
        preflight.environment,
        process.env,
      );
    } else {
      throw new Error("release command arguments are invalid");
    }
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok === true ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "release.preflight");
  }
}

function executeProductionRollbackDrill(
  composePath: string,
  stackReportFile: string,
  reportFile: string,
  environment: NodeJS.ProcessEnv,
): Record<string, unknown> {
  const target = canonicalExternalReportPath(reportFile, repoRoot());
  const root = canonicalExternalRoot(dirname(stackReportFile), repoRoot(), { mustExist: true });
  if (root !== target.root || basename(stackReportFile) !== "rc-stack-report.json" ||
    basename(target.path) !== "rollback-drill-report.json") {
    throw new Error("rollback drill report authority is invalid");
  }
  const authority = loadReleaseStackRunProof(resolve(stackReportFile));
  verifyCurrentStackRunProof(composePath, environment, authority.proof);
  const commandEnvironment = sanitizedDeploymentToolEnvironment(environment);
  const containerID = authority.proof.core_runtime_proof.container_id;
  const prepare = runFixedCommand({
    phase_id: "release.rollback_drill_prepare",
    executable: "docker",
    argv: ["exec", containerID, "rm", "-f", rollbackDrillContainerReportPath],
    environment: commandEnvironment,
  });
  if (prepare.exitCode !== 0) throw new Error("rollback drill preparation failed");
  const result = runFixedCommand({
    phase_id: "release.rollback_drill",
    executable: "docker",
    argv: [
      "exec", containerID, "/bin/sh", "/usr/local/bin/run-rollback-drill.sh",
      "--stack-run-proof-sha256", authority.proofSHA256,
      "--report", rollbackDrillContainerReportPath,
    ],
    environment: commandEnvironment,
  });
  const read = runFixedCommand({
    phase_id: "release.rollback_drill_report_read",
    executable: "docker",
    argv: ["exec", containerID, "cat", rollbackDrillContainerReportPath],
    environment: commandEnvironment,
  });
  const cleanup = runFixedCommand({
    phase_id: "release.rollback_drill_cleanup",
    executable: "docker",
    argv: ["exec", containerID, "rm", "-f", rollbackDrillContainerReportPath],
    environment: commandEnvironment,
  });
  if (read.exitCode !== 0 || read.stdout.length === 0 || cleanup.exitCode !== 0) {
    throw new Error("rollback drill report transfer failed");
  }
  writeFileSync(target.path, read.stdout, { encoding: "utf8", flag: "wx", mode: 0o600 });
  verifyCurrentStackRunProof(composePath, environment, authority.proof);
  const report = readBoundedJSONArtifact(target.path);
  requireRollbackDrillReport(report, authority.proofSHA256);
  if (result.exitCode !== 0) throw new Error("rollback drill failed");
  return report as Record<string, unknown>;
}

export type ProductionRecoveryBackupCommandOptions = {
  composePath: string;
  recoveryComposePath: string;
  callerEnvironment: NodeJS.ProcessEnv;
  deploymentEnvironment: NodeJS.ProcessEnv;
};

export function buildProductionRecoveryBackupCommands(
  options: ProductionRecoveryBackupCommandOptions,
): FixedCommand[] {
  const expectedDeploymentVariables = Object.values(uploadRCDeploymentSecretEnvironment).sort();
  if (JSON.stringify(Object.keys(options.deploymentEnvironment).sort()) !== JSON.stringify(expectedDeploymentVariables)) {
    throw new Error("deployment environment inventory is invalid");
  }
  const recoveryEnvironment: NodeJS.ProcessEnv = {};
  for (const name of uploadRCRecoveryBackupEnvironmentVariables) {
    const value = options.callerEnvironment[name];
    if (typeof value !== "string" || value.length === 0) {
      throw new Error("recovery environment is incomplete");
    }
    recoveryEnvironment[name] = value;
  }
  if (forbiddenRecoveryAuthorityDuplicates.some((name) => options.callerEnvironment[name] !== undefined)) {
    throw new Error("caller-controlled recovery authority duplicates are forbidden");
  }
  const providerEnvironment = readCanonicalUploadProviderEnvironment(
    options.deploymentEnvironment.ZAPNA_V2_029_UPLOAD_PROVIDER_ENVIRONMENT_FILE,
  );
  Object.assign(recoveryEnvironment, canonicalRecoveryRuntimeEnvironment, {
    ZAPNA_V2_029_UPLOAD_S3_BUCKET: providerEnvironment.ZAPNA_TEST_S3_BUCKET,
    ZAPNA_V2_029_UPLOAD_S3_KMS_KEY_ID: providerEnvironment.ZAPNA_TEST_S3_KMS_KEY_ID,
  });
  if (!/^[^\s@]+@sha256:[a-f0-9]{64}$/.test(recoveryEnvironment.ZAPNA_V2_029_RECOVERY_TOOLS_IMAGE ?? "")) {
    throw new Error("recovery tools image is not immutable");
  }
  const environment = sanitizedDeploymentToolEnvironment(options.callerEnvironment, {
    ...recoveryEnvironment,
    ...options.deploymentEnvironment,
  });
  const command = (
    phase_id: string,
    profile: string,
    tail: string[],
  ): FixedCommand => ({
    phase_id,
    executable: "docker",
    argv: [
      ...dockerComposePrefix({
        composePath: options.composePath,
        composePaths: [options.composePath, options.recoveryComposePath],
      }, [profile]),
      ...tail,
    ],
    environment,
  });
  return [
    command("release.backup_source_export", "recovery-backup", ["run", "--rm", "source-export"]),
    command("release.backup_writer", "recovery-backup", ["run", "--rm", "--no-deps", "backup-writer"]),
    command("release.backup_cleanup_resume", "recovery-cleanup-resume", ["run", "--rm", "cleanup-resumer"]),
    command("release.backup_source_resume", "recovery-resume", ["run", "--rm", "source-resume"]),
  ];
}

function readCanonicalUploadProviderEnvironment(path: string | undefined): Record<typeof exactUploadProviderEnvironmentKeys[number], string> {
  if (typeof path !== "string" || path.length === 0) {
    throw new Error("canonical upload provider environment path is missing");
  }
  const source = readFileSync(path, "utf8");
  if (Buffer.byteLength(source) > 1024 || !source.endsWith("\n")) {
    throw new Error("canonical upload provider environment is invalid");
  }
  const entries = source.trimEnd().split("\n").map((line) => {
    const separator = line.indexOf("=");
    if (separator <= 0) throw new Error("canonical upload provider environment is invalid");
    return [line.slice(0, separator), line.slice(separator + 1)] as const;
  });
  const values = Object.fromEntries(entries);
  if (entries.length !== exactUploadProviderEnvironmentKeys.length ||
    JSON.stringify(Object.keys(values).sort()) !== JSON.stringify([...exactUploadProviderEnvironmentKeys].sort()) ||
    values.ZAPNA_TEST_S3_BUCKET !== "zapna-private-uploads" ||
    values.ZAPNA_TEST_S3_KMS_KEY_ID !== "zapna-v2-029-upload") {
    throw new Error("canonical upload provider environment is invalid");
  }
  return values as Record<typeof exactUploadProviderEnvironmentKeys[number], string>;
}

function executeProductionRecoveryBackup(
  composePath: string,
  recoveryComposePath: string,
  deploymentEnvironment: NodeJS.ProcessEnv,
  callerEnvironment: NodeJS.ProcessEnv,
): Record<string, unknown> {
  const expectedRecoveryCompose = join(repoRoot(), "infra/v2-029-upload-evidence/compose.recovery-backup.yaml");
  if (recoveryComposePath !== expectedRecoveryCompose) throw new Error("recovery Compose authority is invalid");
  const commands = buildProductionRecoveryBackupCommands({
    composePath,
    recoveryComposePath,
    callerEnvironment,
    deploymentEnvironment: releaseDeploymentPathEnvironment(deploymentEnvironment),
  });
  return executeProductionRecoveryBackupCommands(commands);
}

export function executeProductionRecoveryBackupCommands(
  commands: FixedCommand[],
  run: (command: FixedCommand) => FixedCommandResult = runFixedCommand,
): Record<string, unknown> {
  const phases: OperatorPhase[] = [];
  for (const command of commands) {
    const result = run(command);
    phases.push({ phase_id: command.phase_id, ok: result.exitCode === 0, exit_code: result.exitCode });
    if (result.exitCode !== 0) break;
  }
  return operatorReport("release-backup", phases);
}

function productionReleasePreflight(composePath: string, secretsRoot: string): { environment: NodeJS.ProcessEnv } {
  const root = canonicalExternalRoot(secretsRoot, repoRoot(), { mustExist: true });
  if (process.platform === "win32") throw new Error("production ACL proof is unavailable on Windows");
  const expected = Object.keys(uploadRCDeploymentSecretEnvironment).sort();
  if (JSON.stringify(readdirSync(root).sort()) !== JSON.stringify(expected)) {
    throw new Error("deployment secret inventory is invalid");
  }
  const overrides = Object.fromEntries(Object.entries(uploadRCDeploymentSecretEnvironment)
    .map(([name, variable]) => [variable, join(root, name)]));
  return withProcessEnvironment(overrides, () =>
    runProductionPreflight({ command: "start-stack", composePath, repoRoot: repoRoot() }));
}

function releaseDeploymentPathEnvironment(environment: NodeJS.ProcessEnv): Record<string, string> {
  return Object.fromEntries(Object.values(uploadRCDeploymentSecretEnvironment).sort().map((variable) => {
    const value = environment[variable];
    if (typeof value !== "string" || value.length === 0) {
      throw new Error("release deployment path environment is incomplete");
    }
    return [variable, value];
  }));
}

function executeProductionReleaseUp(
  composePath: string,
  reportFile: string,
  environment: NodeJS.ProcessEnv,
): Record<string, unknown> {
  const target = canonicalExternalReportPath(reportFile, repoRoot());
  if (basename(target.path) !== "rc-stack-report.json") throw new Error("release up report authority is invalid");
  const startedAt = new Date().toISOString();
  const start = executeOperatorPlan("start-stack", { composePath, composeEnvironment: environment });
  const phases = [{
    phase_id: "release.stack_started",
    ok: start.ok,
    exit_code: start.ok ? 0 : 1,
  }];
  if (!start.ok) throw new Error("release stack start failed");
  const signingKeyPair = generateReleaseProducerSigningKeyPair();
  const proof = captureStackRunProof(composePath, environment, signingKeyPair.publicKeyBase64);
  phases.push({ phase_id: "release.runtime_proof_captured", ok: true, exit_code: 0 });
  const report = {
    schema_version: "v2-029.release-stack.v1",
    command: "release-up",
    ok: true,
    failed_phase_ids: [],
    phases,
    started_at: startedAt,
    finished_at: new Date().toISOString(),
    stack_run_proof: proof,
    stack_run_proof_sha256: stackProofSHA256(proof),
  };
  publishReleaseUpTransaction(target.root, target.path, proof, report, {
    signingKeyPair,
    deploymentEnvironment: releaseDeploymentPathEnvironment(environment),
    projectName: proof.project_name,
  });
  return report;
}

type ReleaseUpTransactionDependencies = {
  createSession: typeof createReleaseProducerSession;
  writeReport: typeof writeRefuseOverwriteJSONReport;
  abortSession: typeof abortNewReleaseProducerSession;
};

export function publishReleaseUpTransaction(
  reportRoot: string,
  reportPath: string,
  proof: StackRunProof,
  report: Record<string, unknown>,
  sessionOptions: ReleaseProducerSessionOptions,
  dependencies: ReleaseUpTransactionDependencies = {
    createSession: createReleaseProducerSession,
    writeReport: writeRefuseOverwriteJSONReport,
    abortSession: abortNewReleaseProducerSession,
  },
): void {
  dependencies.createSession(reportRoot, proof.stack_run_id, stackProofSHA256(proof), sessionOptions);
  try {
    dependencies.writeReport(reportPath, report, 32 * 1024);
  } catch (error) {
    dependencies.abortSession(reportRoot);
    throw error;
  }
}

function executeProductionReleaseCapabilities(
  composePath: string,
  stackReportFile: string,
  reportFile: string,
  environment: NodeJS.ProcessEnv,
): Record<string, unknown> {
  const authority = releaseStackAuthority(stackReportFile, reportFile);
  verifyCurrentStackRunProof(composePath, environment, authority.proof);
  const model = renderComposeJSON(composePath, false, environment, authority.proof.project_name);
  const result = executeProviderCapabilities({
    projectName: authority.proof.project_name,
    containerName: authority.proof.container_name,
    expectedContainerID: authority.proof.seaweed_runtime_proof.container_id,
    expectedBuiltImageID: authority.proof.seaweed_runtime_proof.built_image_id,
    expectedRunningImageID: authority.proof.seaweed_runtime_proof.running_image_id,
    expectedBinarySHA256: authority.proof.seaweed_runtime_proof.weed_binary_sha256,
    imageDigests: releasePinnedImageDigests(model),
    environment,
    composeCommand: (phaseID, profiles, tail) => ({
      phase_id: phaseID,
      executable: "docker",
      argv: [...dockerComposePrefix({
        composePath,
        projectName: authority.proof.project_name,
      }, profiles), ...tail],
      environment,
    }),
  }, verifySeaweedPatchProvenance(repoRoot()));
  const report = {
    schema_version: "v2-029.provider-capabilities.v1",
    ...result,
    stack_run_proof_sha256: authority.proofSHA256,
  };
  writeRefuseOverwriteJSONReport(authority.reportPath, report, 64 * 1024);
  return report;
}

function executeProductionReleaseVariantOrigin(
  composePath: string,
  reportFile: string,
  environment: NodeJS.ProcessEnv,
): Record<string, unknown> {
  const target = canonicalExternalReportPath(reportFile, repoRoot());
  if (basename(target.path) !== "variant-origin-report.json") throw new Error("variant origin report authority is invalid");
  const stackPath = join(target.root, "rc-stack-report.json");
  const authority = loadReleaseStackRunProof(stackPath);
  verifyCurrentStackRunProof(composePath, environment, authority.proof);
  const result = executeVariantOriginVerification({
    composePath,
    projectName: authority.proof.project_name,
    reportFile: target.path,
    composeEnvironment: environment,
  }, {
    run: runFixedCommand,
    writeReport() {},
  });
  const report = { ...result, stack_run_proof_sha256: authority.proofSHA256 };
  writeRefuseOverwriteJSONReport(target.path, report, 32 * 1024);
  return report;
}

function executeProductionReleaseDown(
  composePath: string,
  reportFile: string,
  environment: NodeJS.ProcessEnv,
  preflightOK: boolean,
): Record<string, unknown> {
  const startedAt = new Date().toISOString();
  let target: ReturnType<typeof canonicalExternalReportPath> | undefined;
  try {
    const root = canonicalExternalRoot(dirname(reportFile), repoRoot(), { mustExist: true });
    if (basename(reportFile) !== "rc-stack-cleanup.json") throw new Error("release cleanup report authority is invalid");
    target = { root, path: join(root, "rc-stack-cleanup.json") };
  } catch {
    target = undefined;
  }
  let journal: ReturnType<typeof captureReleaseArtifactJournal> | undefined;
  let authority: ReturnType<typeof parseReleaseStackRunProof> | undefined;
  let producerJournalSHA256: string | undefined;
  let producerEntries: ReleaseProducerEntries | undefined;
  let teardownEnvironment = environment;
  let teardownProjectName: string | undefined;
  let privateTeardown: ReturnType<typeof loadReleaseTeardownAuthority> | undefined;
  let proofOK = false;
  let resumableReport: Record<string, unknown> | undefined;
  if (target !== undefined) {
    try {
      privateTeardown = loadReleaseTeardownAuthority(target.root);
      const expectedVariables = Object.values(uploadRCDeploymentSecretEnvironment).sort();
      if (JSON.stringify(Object.keys(privateTeardown.environment).sort()) !== JSON.stringify(expectedVariables)) {
        throw new Error("release teardown environment inventory is invalid");
      }
      teardownEnvironment = sanitizedDeploymentToolEnvironment(process.env, privateTeardown.environment);
      teardownProjectName = privateTeardown.projectName;
    } catch {
      // Continue to the fixed teardown with the sanitized current environment.
    }
  }
  if (target !== undefined) {
    try {
      const resumed = verifyPublishedReleaseCleanupForResume(target.root, target.path);
      resumableReport = resumed.report;
      journal = resumed.journal;
      authority = resumed.authority;
      producerJournalSHA256 = resumed.producerJournalSHA256;
      producerEntries = resumed.producerEntries;
      teardownProjectName ??= authority.proof.project_name;
      proofOK = true;
    } catch {
      resumableReport = undefined;
    }
  }
  try {
    if (resumableReport !== undefined) throw new Error("release cleanup is already published");
    if (target === undefined) throw new Error("release cleanup report authority is invalid");
    journal = captureReleaseArtifactJournal(target.root);
    authority = parseReleaseStackRunProof(journal.values.get("rc-stack-report.json"));
    if (privateTeardown === undefined || privateTeardown.stackRunID !== authority.proof.stack_run_id ||
      privateTeardown.proofSHA256 !== authority.proofSHA256 ||
      privateTeardown.publicKeyBase64 !== authority.proof.producer_signing_public_key_base64 ||
      privateTeardown.projectName !== authority.proof.project_name) {
      throw new Error("release teardown authority is not bound to the stack proof");
    }
    const producerJournal = verifyReleaseProducerJournal(target.root, authority.proofSHA256);
    producerJournalSHA256 = producerJournal.sha256;
    producerEntries = producerJournal.entries;
    teardownProjectName ??= authority.proof.project_name;
    proofOK = verifyCurrentStackRunProof(composePath, teardownEnvironment, authority.proof);
  } catch {
    proofOK = false;
  }
  const down = runFixedCommand({
    phase_id: "release.stack_stopped",
    executable: "docker",
    argv: [...dockerComposePrefix({
      composePath,
      projectName: teardownProjectName,
    }, ["operator-bootstrap", "verification"]), "down", "--remove-orphans"],
    environment: teardownEnvironment,
  });
  if (resumableReport !== undefined) {
    if (down.exitCode === 0) {
      try {
        if (target !== undefined) removeReleaseProducerSession(target.root);
        return resumableReport;
      } catch {
        // Keep the published report and private session so the finalization can be retried.
      }
    }
    return {
      schema_version: "v2-029.release-cleanup.v1",
      command: "release-down",
      ok: false,
      failed_phase_ids: [
        ...(down.exitCode === 0 ? ["release.artifact_journal_captured"] : ["release.stack_stopped"]),
      ],
      phases: [
        { phase_id: "release.runtime_proof_verified", ok: true, exit_code: 0 },
        {
          phase_id: "release.artifact_journal_captured",
          ok: down.exitCode !== 0,
          exit_code: down.exitCode !== 0 ? 0 : 1,
        },
        { phase_id: "release.stack_stopped", ok: down.exitCode === 0, exit_code: down.exitCode },
      ],
      started_at: startedAt,
      finished_at: new Date().toISOString(),
      stack_run_proof_sha256: authority?.proofSHA256 ?? "0".repeat(64),
      producer_journal_sha256: producerJournalSHA256 ?? "0".repeat(64),
      producer_entries: producerEntries ?? {},
      observed_artifact_sha256: journal?.hashes ?? {},
    };
  }
  const phases = [
    ...(!preflightOK ? [{ phase_id: "release.preflight", ok: false, exit_code: 1 }] : []),
    { phase_id: "release.runtime_proof_verified", ok: proofOK, exit_code: proofOK ? 0 : 1 },
    {
      phase_id: "release.artifact_journal_captured",
      ok: journal !== undefined && producerJournalSHA256 !== undefined && producerEntries !== undefined,
      exit_code: journal === undefined || producerJournalSHA256 === undefined || producerEntries === undefined ? 1 : 0,
    },
    { phase_id: "release.stack_stopped", ok: down.exitCode === 0, exit_code: down.exitCode },
  ];
  const report: Record<string, unknown> = {
    schema_version: "v2-029.release-cleanup.v1",
    command: "release-down",
    ok: phases.every((phase) => phase.ok),
    failed_phase_ids: phases.filter((phase) => !phase.ok).map((phase) => phase.phase_id),
    phases,
    started_at: startedAt,
    finished_at: new Date().toISOString(),
    stack_run_proof_sha256: authority?.proofSHA256 ?? "0".repeat(64),
    producer_journal_sha256: producerJournalSHA256 ?? "0".repeat(64),
    producer_entries: producerEntries ?? {},
    observed_artifact_sha256: journal?.hashes ?? {},
  };
  if (phases.every((phase) => phase.ok) && target !== undefined) {
    try {
      if (!publishReleaseCleanupTransaction(target.root, target.path, report)) {
        const phase = phases.find((item) => item.phase_id === "release.artifact_journal_captured");
        if (phase !== undefined) {
          phase.ok = false;
          phase.exit_code = 1;
        }
      }
    } catch {
      const phase = phases.find((item) => item.phase_id === "release.artifact_journal_captured");
      if (phase !== undefined) {
        phase.ok = false;
        phase.exit_code = 1;
      }
    }
  }
  report.ok = phases.every((phase) => phase.ok);
  report.failed_phase_ids = phases.filter((phase) => !phase.ok).map((phase) => phase.phase_id);
  return report;
}

export function verifyPublishedReleaseCleanupForResume(
  reportRoot: string,
  reportPath: string,
): {
  report: Record<string, unknown>;
  journal: ReturnType<typeof captureReleaseArtifactJournal>;
  authority: ReturnType<typeof parseReleaseStackRunProof>;
  producerJournalSHA256: string;
  producerEntries: ReleaseProducerEntries;
} {
  const existing = readBoundedJSONArtifact(reportPath);
  const journal = captureReleaseArtifactJournal(reportRoot, true);
  const authority = parseReleaseStackRunProof(journal.values.get("rc-stack-report.json"));
  let expectedProducerJournalSHA256: string | undefined;
  if (releaseProducerSessionExists(reportRoot)) {
    expectedProducerJournalSHA256 =
      verifyReleaseProducerJournal(reportRoot, authority.proofSHA256).sha256;
  }
  requireReleaseDownReport(
    existing,
    journal.hashes,
    authority.proof,
    expectedProducerJournalSHA256,
  );
  if (existing === null || typeof existing !== "object" || Array.isArray(existing) ||
    typeof (existing as Record<string, unknown>).producer_journal_sha256 !== "string" ||
    typeof (existing as Record<string, unknown>).producer_entries !== "object" ||
    (existing as Record<string, unknown>).producer_entries === null) {
    throw new Error("release cleanup report is invalid");
  }
  return {
    report: existing as Record<string, unknown>,
    journal,
    authority,
    producerJournalSHA256: (existing as Record<string, unknown>).producer_journal_sha256 as string,
    producerEntries: (existing as Record<string, unknown>).producer_entries as ReleaseProducerEntries,
  };
}

type ReleaseCleanupTransactionDependencies = {
  writeReport: typeof writeRefuseOverwriteJSONReport;
  removeSession: typeof removeReleaseProducerSession;
};

export function publishReleaseCleanupTransaction(
  reportRoot: string,
  reportPath: string,
  report: Record<string, unknown>,
  dependencies: ReleaseCleanupTransactionDependencies = {
    writeReport: writeRefuseOverwriteJSONReport,
    removeSession: removeReleaseProducerSession,
  },
): boolean {
  dependencies.writeReport(reportPath, report, 32 * 1024);
  try {
    dependencies.removeSession(reportRoot);
    return true;
  } catch {
    // The signed cleanup report is the durable replay authority for tombstone cleanup.
    return false;
  }
}

function captureStackRunProof(
  composePath: string,
  environment: NodeJS.ProcessEnv,
  producerSigningPublicKeyBase64: string,
): StackRunProof {
  const provenance = verifySeaweedPatchProvenance(repoRoot());
  const builtImageID = verifySeaweedPatchImageInspectionOutput(runChecked(
    seaweedPatchImageInspectCommand(environment, "release.seaweed_built_image"),
  ), provenance);
  const ps = runChecked({
    phase_id: "release.seaweed_runtime",
    executable: "docker",
    argv: [...dockerComposePrefix({ composePath }, ["operator-bootstrap"]), "ps", "--no-trunc", "--format", "json", "seaweed"],
    environment,
  });
  const runtime = parseReleaseSeaweedRuntime(ps);
  const runningImageID = verifySeaweedRuntimeImageInspectionOutput(runChecked(
    seaweedRuntimeImageInspectCommand(environment, "release.seaweed_runtime_image", runtime.containerID),
  ), runtime.containerID, builtImageID);
  const binarySHA256 = verifyWeedBinarySHA256Output(runChecked(
    seaweedRuntimeBinaryHashCommand(environment, "release.seaweed_runtime_binary", runtime.containerID),
  ));
  const coreRuntime = captureCoreRuntimeProof(composePath, environment, runtime.projectName);
  const proof: StackRunProof = {
    schema_version: "v2-029.stack-run-proof.v2",
    stack_run_id: `run-${randomBytes(16).toString("hex")}`,
    compose_sha256: createHash("sha256").update(readFileSync(composePath)).digest("hex"),
    project_name: runtime.projectName,
    container_name: runtime.containerName,
    producer_signing_public_key_base64: producerSigningPublicKeyBase64,
    seaweed_runtime_proof: {
      container_id: runtime.containerID,
      built_image_id: builtImageID,
      running_image_id: runningImageID,
      weed_binary_sha256: binarySHA256,
    },
    core_runtime_proof: coreRuntime,
  };
  requireSeaweedRuntimeProof(proof.seaweed_runtime_proof);
  return proof;
}

function verifyCurrentStackRunProof(
  composePath: string,
  environment: NodeJS.ProcessEnv,
  expected: StackRunProof,
): true {
  if (createHash("sha256").update(readFileSync(composePath)).digest("hex") !== expected.compose_sha256) {
    throw new Error("release Compose authority drifted");
  }
  const ps = runChecked({
    phase_id: "release.seaweed_runtime",
    executable: "docker",
    argv: [...dockerComposePrefix({
      composePath,
      projectName: expected.project_name,
    }, ["operator-bootstrap"]), "ps", "--no-trunc", "--format", "json", "seaweed"],
    environment,
  });
  const runtime = parseReleaseSeaweedRuntime(ps);
  if (runtime.projectName !== expected.project_name || runtime.containerName !== expected.container_name ||
    runtime.containerID !== expected.seaweed_runtime_proof.container_id) {
    throw new Error("release runtime identity drifted");
  }
  const runningImageID = verifySeaweedRuntimeImageInspectionOutput(runChecked(
    seaweedRuntimeImageInspectCommand(environment, "release.seaweed_runtime_image", runtime.containerID),
  ), runtime.containerID, expected.seaweed_runtime_proof.running_image_id);
  const binarySHA256 = verifyWeedBinarySHA256Output(runChecked(
    seaweedRuntimeBinaryHashCommand(environment, "release.seaweed_runtime_binary", runtime.containerID),
  ));
  if (runningImageID !== expected.seaweed_runtime_proof.running_image_id ||
    binarySHA256 !== expected.seaweed_runtime_proof.weed_binary_sha256) {
    throw new Error("release runtime proof drifted");
  }
  const observedCore = captureCoreRuntimeProof(composePath, environment, expected.project_name);
  verifyCoreRuntimeObservation(expected.core_runtime_proof, observedCore);
  return true;
}

function parseReleaseSeaweedRuntime(source: string): {
  projectName: string;
  containerName: string;
  containerID: string;
} {
  if (source.length < 2 || source.length > 32 * 1024 || !source.endsWith("\n") || source.includes("\r")) {
    throw new Error("release runtime output is invalid");
  }
  const parsed: unknown = JSON.parse(source.trim());
  const value = Array.isArray(parsed) && parsed.length === 1 ? parsed[0] : parsed;
  if (value === null || typeof value !== "object" || Array.isArray(value)) throw new Error("release runtime output is invalid");
  const record = value as Record<string, unknown>;
  if (typeof record.Project !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(record.Project) ||
    typeof record.Name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(record.Name) ||
    typeof record.ID !== "string" || !/^[a-f0-9]{64}$/.test(record.ID) ||
    record.Service !== "seaweed" || record.State !== "running" || record.Health !== "healthy") {
    throw new Error("release runtime output is invalid");
  }
  return { projectName: record.Project, containerName: record.Name, containerID: record.ID };
}

function captureCoreRuntimeProof(
  composePath: string,
  environment: NodeJS.ProcessEnv,
  projectName: string,
): StackRunProof["core_runtime_proof"] {
  const source = runChecked({
    phase_id: "release.core_runtime",
    executable: "docker",
    argv: [...dockerComposePrefix({ composePath, projectName }), "ps", "--no-trunc", "--format", "json", "core"],
    environment,
  });
  const runtime = parseReleaseServiceRuntime(source, "core");
  if (runtime.projectName !== projectName) throw new Error("release core project identity drifted");
  const runningImageID = verifySeaweedRuntimeImageInspectionOutput(runChecked({
    phase_id: "release.core_runtime_image",
    executable: "docker",
    argv: ["container", "inspect", "--format", coreContainerInspectFormat, runtime.containerID],
    environment,
  }), runtime.containerID);
  const rollbackBinarySHA256 = parseRollbackBinarySHA256(runChecked({
    phase_id: "release.rollback_binary",
    executable: "docker",
    argv: ["exec", runtime.containerID, "sha256sum", rollbackDrillBinaryPath],
    environment,
  }));
  const runtimeEnvironment = parseCoreRuntimeEnvironment(runChecked({
    phase_id: "release.core_environment",
    executable: "docker",
    argv: ["exec", runtime.containerID, "printenv", "ZAPNA_CORE_ENVIRONMENT"],
    environment,
  }));
  return {
    container_id: runtime.containerID,
    running_image_id: runningImageID,
    rollback_binary_sha256: rollbackBinarySHA256,
    environment: runtimeEnvironment,
  };
}

function parseReleaseServiceRuntime(source: string, service: string): {
  projectName: string;
  containerName: string;
  containerID: string;
} {
  if (!/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(service) ||
    source.length < 2 || source.length > 32 * 1024 || !source.endsWith("\n") ||
    source.endsWith("\n\n") || source.includes("\r")) {
    throw new Error("release service runtime output is invalid");
  }
  const parsed: unknown = JSON.parse(source.trim());
  const value = Array.isArray(parsed) && parsed.length === 1 ? parsed[0] : parsed;
  if (value === null || typeof value !== "object" || Array.isArray(value)) {
    throw new Error("release service runtime output is invalid");
  }
  const record = value as Record<string, unknown>;
  if (typeof record.Project !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(record.Project) ||
    typeof record.Name !== "string" || !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(record.Name) ||
    typeof record.ID !== "string" || !/^[a-f0-9]{64}$/.test(record.ID) ||
    record.Service !== service || record.State !== "running" || record.Health !== "healthy") {
    throw new Error("release service runtime output is invalid");
  }
  return { projectName: record.Project, containerName: record.Name, containerID: record.ID };
}

function parseRollbackBinarySHA256(source: string): string {
  const match = new RegExp(`^([a-f0-9]{64})  ${rollbackDrillBinaryPath}\\n$`).exec(source);
  if (match === null) throw new Error("rollback drill binary identity is invalid");
  return match[1];
}

function parseCoreRuntimeEnvironment(source: string): "staging" {
  if (source !== "staging\n") throw new Error("release core runtime environment is invalid");
  return "staging";
}

export function verifyCoreRuntimeObservation(
  expected: StackRunProof["core_runtime_proof"],
  observed: StackRunProof["core_runtime_proof"],
): true {
  const valid = (value: StackRunProof["core_runtime_proof"]) =>
    /^[a-f0-9]{64}$/.test(value.container_id) &&
    /^sha256:[a-f0-9]{64}$/.test(value.running_image_id) &&
    /^[a-f0-9]{64}$/.test(value.rollback_binary_sha256) &&
    value.environment === "staging";
  if (!valid(expected) || !valid(observed) ||
    observed.container_id !== expected.container_id ||
    observed.running_image_id !== expected.running_image_id ||
    observed.rollback_binary_sha256 !== expected.rollback_binary_sha256 ||
    observed.environment !== expected.environment) {
    throw new Error("release core runtime proof drifted");
  }
  return true;
}

function releaseStackAuthority(stackReportFile: string, reportFile: string): {
  proof: StackRunProof;
  proofSHA256: string;
  reportPath: string;
} {
  const target = canonicalExternalReportPath(reportFile, repoRoot());
  const root = canonicalExternalRoot(dirname(stackReportFile), repoRoot(), { mustExist: true });
  if (root !== target.root || basename(stackReportFile) !== "rc-stack-report.json" ||
    basename(target.path) !== "provider-capabilities.json") {
    throw new Error("release capability report authority is invalid");
  }
  return { ...loadReleaseStackRunProof(resolve(stackReportFile)), reportPath: target.path };
}

function captureReleaseArtifactJournal(root: string, cleanupPublished = false): {
  hashes: Record<string, string>;
  values: Map<string, unknown>;
} {
  const names = releaseArtifactFiles.filter((name) => name !== "rc-stack-cleanup.json");
  const expectedInventory = cleanupPublished ? [...names, "rc-stack-cleanup.json"] : [...names];
  if (JSON.stringify(readdirSync(root).sort()) !== JSON.stringify(expectedInventory.sort())) {
    throw new Error("release pre-cleanup inventory is invalid");
  }
  const hashes: Record<string, string> = {};
  const values = new Map<string, unknown>();
  for (const name of names) {
    const path = join(root, name);
    const descriptor = openSync(path, constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW));
    try {
      const before = fstatSync(descriptor);
      if (!before.isFile() || before.size < 2 || before.size > 64 * 1024 ||
        (process.platform !== "win32" && (before.mode & 0o077) !== 0)) {
        throw new Error("release artifact is invalid");
      }
      const bytes = readFileSync(descriptor);
      const after = fstatSync(descriptor);
      if (bytes.length !== before.size || releaseStatIdentity(before) !== releaseStatIdentity(after)) {
        throw new Error("release artifact changed while journaling");
      }
      hashes[name] = createHash("sha256").update(bytes).digest("hex");
      values.set(name, parseUniqueJSON(bytes.toString("utf8")));
    } finally {
      closeSync(descriptor);
    }
  }
  return { hashes, values };
}

function releaseStatIdentity(stat: { dev: number | bigint; ino: number | bigint; mode: number; size: number; mtimeMs: number; ctimeMs: number }): string {
  return [stat.dev, stat.ino, stat.mode, stat.size, stat.mtimeMs, stat.ctimeMs].join(":");
}

function releasePinnedImageDigests(model: unknown): string[] {
  if (model === null || typeof model !== "object" || Array.isArray(model) ||
    !("services" in model) || model.services === null || typeof model.services !== "object" || Array.isArray(model.services)) {
    throw new Error("release Compose image evidence is invalid");
  }
  const images = Object.values(model.services as Record<string, unknown>).flatMap((service) => {
    if (service === null || typeof service !== "object" || Array.isArray(service) || !("image" in service) ||
      typeof service.image !== "string" || service.image === uploadRCSeaweedPatchedImage) return [];
    return [service.image];
  });
  const unique = [...new Set(images)].sort();
  if (unique.length < 1 || unique.length > 16 ||
    unique.some((image) => !/^[a-z0-9./:_-]+@sha256:[a-f0-9]{64}$/.test(image))) {
    throw new Error("release Compose image evidence is invalid");
  }
  return unique;
}

function stackProofSHA256(proof: StackRunProof): string {
  return createHash("sha256").update(JSON.stringify(proof)).digest("hex");
}

function runChecked(command: FixedCommand): string {
  const result = runFixedCommand(command);
  if (result.exitCode !== 0) throw new Error("release command failed");
  return result.stdout;
}

function withProcessEnvironment<T>(overrides: NodeJS.ProcessEnv, callback: () => T): T {
  const previous = new Map<string, string | undefined>();
  try {
    for (const [name, value] of Object.entries(overrides)) {
      previous.set(name, process.env[name]);
      if (value !== undefined) process.env[name] = value;
    }
    return callback();
  } finally {
    for (const [name, value] of previous) {
      if (value === undefined) delete process.env[name];
      else process.env[name] = value;
    }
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
