import { spawn } from "node:child_process";
import { createHash } from "node:crypto";
import { access, mkdir, readdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { extname, join, relative } from "node:path";

import {
  uploadRCSeaweedPatchContract,
  uploadRCSeaweedPatchProvenanceKeys,
} from "../../../scripts/v2-029/upload-rc-seaweed-patch-contract.mjs";

const ARTIFACT_ROOT = "artifacts/security";
const DEFAULT_TIMEOUT_MS = 10 * 60 * 1000;
const SECURITY_PATH_IGNORES = new Set([".git", "node_modules", ".pnpm-store", ".tmp-tests", "artifacts"]);
const SYFT_SCAN_EXCLUDES = [".git", "node_modules", ".pnpm-store", "artifacts", ".tmp-tests"];
const SUPPRESSION_REQUIRED_FIELDS = ["scanner", "finding_id", "owner", "reason", "compensating_control", "expires_at", "issue_link", "approver"];
const UTC_TIMESTAMP_PATTERN = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{3})?Z$/;
const V2_029_SYNTHETIC_EVIDENCE_PATH = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";
const V2_029_SYNTHETIC_FILENAME_PATTERN = /^(?:synthetic|fixture|test)[a-z0-9._-]{0,72}\.(?:csv|xlsx|png|jpe?g|webp)$/i;
const V2_029_CONTENT_SHA256_PATTERN = /^[0-9a-f]{64}$/;
const V2_029_SYNTHETIC_SHA256_PATTERN = /^([0-9a-f])\1{63}$/;
const V2_029_FINAL_STATES = new Set([
  "requested", "uploaded", "finalize_pending", "scan_queued", "scanning", "processing", "ready",
  "cancelled", "failed_validation", "failed_processing", "quarantined", "deleted",
]);
const V2_029_EVIDENCE_FORMATS = new Map([[".json", "json"], [".log", "text"], [".md", "text"], [".txt", "text"]]);
const V2_029_MAX_EVIDENCE_BYTES = 2 * 1024 * 1024;
const V2_029_FORBIDDEN_EVIDENCE_KEY_PATTERN = /(?:^|_)(?:original_filename|filename|s3|storage|bucket_name|signed_url|presigned_url|url|uri|policy|form|aws|credential|token|secret|sheet|row|rows|cell|scanner|threat|exif|xmp|iptc|customer|phone|email|address|request_body|response_body|raw_body|provider_output|provider_payload|provider_reply|clamd_reply|reply|engine_version|version_reply|digest|md5|checksum|sha1|sha256|operator_name|aadhaar)(?:_|$)/i;
const V2_029_IDENTIFYING_EVIDENCE_KEY_PATTERN = /(?:^|_)(?:actor|session|identity|customer|upload|object)(?:_id|_hash|_ref|_token|$)/i;
const V2_029_FORBIDDEN_EVIDENCE_VALUE_PATTERNS = [
  { label: "URL or signed transfer data", pattern: /(?:https?|s3):\/\/|\bx-amz-[a-z0-9-]+\b/i },
  { label: "AWS access credential", pattern: /\bAKIA[0-9A-Z]{16}\b/ },
  { label: "AWS secret or policy material", pattern: /\b(?:AWS_SECRET_ACCESS_KEY|AWS_SESSION_TOKEN|x-amz-credential|policy|form_fields?)\s*[:=]/i },
  { label: "JWT token", pattern: /\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b/ },
  { label: "bearer token", pattern: /\bbearer\s+[A-Za-z0-9._~+/=-]{8,}/i },
  { label: "raw OTP", pattern: /\botp\s*[:=_-]\s*[0-9]{4,8}\b/i },
  { label: "private key", pattern: /-----BEGIN [A-Z ]*PRIVATE KEY-----/ },
  { label: "raw scanner reply or threat", pattern: /\b(?:ClamAV\s+\d|Eicar-Test-Signature|FOUND\b|stream:\s*)/i },
  { label: "image metadata", pattern: /\b(?:GPSLatitude|GPSLongitude|ExifVersion|XMP|IPTC)\b/i },
  { label: "personal email", pattern: /\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b/i },
  { label: "Indian phone number", pattern: /(?:\+?91[- ]?)?[6-9][0-9]{9}\b/ },
  { label: "UUID identifier", pattern: /\b[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}\b/i },
  { label: "raw upload filename", pattern: /\b[^/\\\s]+\.(?:csv|xlsx|png|jpe?g|webp)\b/i },
  { label: "base64 digest", pattern: /\b(?:[A-Za-z0-9+/]{4}){8,}={0,2}\b/ },
  { label: "MD5 digest", pattern: /\b[0-9a-f]{32}\b/i },
  { label: "Aadhaar number", pattern: /\b[0-9]{4}[ -]?[0-9]{4}[ -]?[0-9]{4}\b/ },
];
const V2_029_OPERATIONAL_DOC_CONTRACTS = Object.freeze([
  ["docs/release/production-readiness/v2-029/self-hosted-s3-provisioning.md", ["private", "versioned", "path-style", "SSE-KMS", "OpenBao", "mounted", "service identity", "lifecycle", "rotation", "monitoring", "backup", "restore", "fail closed"]],
  ["docs/release/production-readiness/v2-029/clamd-provisioning.md", ["digest-pinned", "network-isolated", "StreamMaxLength", "MaxScanSize", "MaxFileSize", "MaxRecursion", "MaxFiles", "AlertExceedsMax", "24 hours"]],
  ["docs/release/production-readiness/v2-029/capability-provisioning.md", ["least privilege", "v2_029_upload_support_case_bind", "CLI upload-access-provision bind", "revoke"]],
  ["docs/release/production-readiness/v2-029/guard-provisioning.md", ["uploads.stock_sheet.enabled", "uploads.fresh_produce_sheet.enabled", "uploads.product_image.enabled", "uploads.scan.enforce", "uploads.product_image.public_variants.enabled", "uploads.emergency_pause"]],
  ["docs/release/production-readiness/v2-029/rollback-drill.md", ["rollback", "create", "finalize", "readiness", "quarantine", "audit", "idempotency", "recovery", "scrub"]],
  ["ops/runbooks/v2-029-upload-incident.md", ["emergency pause", "uploads.fresh_produce_sheet.enabled", "fresh processing", "fresh readiness", "scanner outage", "stale signatures", "storage failure", "worker", "fail closed"]],
  ["scripts/v2-029/upload-rc-stack.ts", ["pg_advisory_xact_lock", "v2-029:upload-guard:", "uploads.product_image.public_variants.enabled", "FROM guard_lock"]],
]);
const V2_029_HISTORICAL_SYNTHETIC_SMOKE_SCENARIOS = Object.freeze({
  "upload-provider-contract": Object.freeze([
    "presigned_post_finalize", "wrong_type_rejected", "wrong_size_rejected", "wrong_checksum_rejected",
    "policy_field_injection_rejected", "adversarial_container_rejected", "aead_context_binding",
    "key_rotation_inventory", "clamd_clean_eicar", "clamd_limit_fail_closed", "metadata_stripping", "no_storage_leak",
  ]),
  "upload-rollback": Object.freeze([
    "create_blocked", "finalize_blocked", "readiness_preserved", "quarantine_preserved",
    "audit_idempotency_preserved", "worker_recovery", "published_domains_untouched",
  ]),
});
export const V2_029_SMOKE_SCENARIOS = Object.freeze({
  "upload-provider-contract": [
    ...V2_029_HISTORICAL_SYNTHETIC_SMOKE_SCENARIOS["upload-provider-contract"],
    "fresh_csv_create_finalize_ready_source", "fresh_xlsx_create_finalize_ready_source",
    "fresh_guard_isolation", "fresh_idempotency_scope_isolation",
  ],
  "upload-scanner-outage": [
    "scanner_down_fail_closed", "stale_signature", "malformed_version", "future_signature",
    "cache_boundary", "deployment_clock_jump", "worker_recovery",
  ],
  "upload-rollback": [
    "create_blocked", "finalize_blocked", "readiness_preserved",
    "fresh_create_blocked", "fresh_finalize_blocked", "fresh_processing_blocked", "fresh_readiness_preserved",
    "quarantine_preserved", "audit_idempotency_preserved", "worker_recovery",
    "published_catalog_checkout_state_unchanged", "guard_state_restored",
  ],
  "upload-kms-outage": [
    "kms_unavailable_fail_closed", "create_finalize_blocked", "worker_ready_transition_blocked",
    "variant_origin_denied", "kms_recovery_guarded_resume",
  ],
  "upload-backup-restore": [
    "pre_epoch_policy_denied", "active_writes_drained", "source_epoch_consistent",
    "offsite_snapshot_bound", "clean_room_empty", "postgres_openbao_restored",
    "objects_resealed", "credentials_rotated", "variant_origin_no_cache",
    "ephemeral_authority_removed",
  ],
  "upload-host-recovery": [
    "host_loss_detected", "new_host_empty", "backup_restored",
    "provider_authority_resealed", "runtime_blocked_before_validation",
    "guarded_resume", "old_host_authority_revoked",
  ],
});
const V2_029_SYNTHETIC_SCENARIOS = [
  "bad_checksum", "oversized_type", "unsupported_type", "scan_pending", "quarantine",
  "wrong_scope", "metadata_stripping", "no_storage_leak",
];

const pnpmAuditCompatibilityCommand = "corepack pnpm@11.4.0 --pm-on-fail=ignore audit --json";
export const PNPM_AUDIT_COMPATIBILITY = Object.freeze({
  version: "11.4.0",
  command: pnpmAuditCompatibilityCommand,
  corepackArgs: Object.freeze(pnpmAuditCompatibilityCommand.split(" ").slice(1)),
});

export const APPROVED_SECURITY_SCANNERS = Object.freeze([
  {
    id: "gitleaks",
    name: "Gitleaks",
    report: "gitleaks.json",
    command: "gitleaks",
    args: ({ root, reportPath }) => ["detect", "--source", root, "--no-banner", "--redact", "--report-format", "json", "--report-path", reportPath],
  },
  {
    id: "osv-scanner",
    name: "OSV Scanner",
    report: "osv-scanner.json",
    command: "osv-scanner",
    args: ({ root, reportPath }) => ["scan", root, "--config", join(root, "security/osv-scanner.toml"), "--format", "json", "--output", reportPath],
  },
  {
    id: "pnpm-audit",
    name: "pnpm audit",
    report: "pnpm-audit.json",
    command: process.platform === "win32" ? "cmd.exe" : "corepack",
    args: () => (process.platform === "win32"
      ? ["/d", "/s", "/c", PNPM_AUDIT_COMPATIBILITY.command]
      : [...PNPM_AUDIT_COMPATIBILITY.corepackArgs]),
    stdoutToReport: true,
  },
  {
    id: "license-policy",
    name: "License policy",
    report: "license-policy.json",
    command: "license-policy",
    args: () => [],
    local: true,
  },
  {
    id: "syft",
    name: "Syft SBOM",
    report: "syft.cyclonedx.json",
    command: "syft",
    args: ({ reportPath }) => [".", ...SYFT_SCAN_EXCLUDES.flatMap((path) => ["--exclude", `./${path}`]), "-o", `cyclonedx-json=${reportPath}`],
  },
  {
    id: "grype",
    name: "Grype",
    report: "grype.json",
    command: "grype",
    args: ({ syftReportPath }) => [`sbom:${syftReportPath}`, "-o", "json"],
    stdoutToReport: true,
  },
  {
    id: "gosec",
    name: "gosec",
    report: "gosec.json",
    command: "gosec",
    args: ({ reportPath }) => ["-fmt=json", `-out=${reportPath}`, "./..."],
    cwd: ({ root }) => join(root, "services/core"),
  },
  {
    id: "actionlint",
    name: "actionlint",
    report: "actionlint.json",
    command: "actionlint",
    args: () => ["-format", "{{json .}}"],
    stdoutToReport: true,
  },
  {
    id: "zizmor",
    name: "zizmor",
    report: "zizmor.json",
    command: "uvx",
    args: ({ root }) => ["zizmor@1.25.2", "--format=json-v1", "--offline", join(root, ".github/workflows")],
    stdoutToReport: true,
  },
]);

export async function runSecurityScannerChecks({ root = process.cwd(), runCommand = runSecurityScannerCommand } = {}) {
  const artifactDir = join(root, ARTIFACT_ROOT);
  await mkdir(artifactDir, { recursive: true });
  const syftReportPath = join(artifactDir, "syft.cyclonedx.json");
  const checks = [];

  for (const scanner of APPROVED_SECURITY_SCANNERS) {
    const reportPath = join(artifactDir, scanner.report);
    await rm(reportPath, { force: true });
    const cwd = scanner.cwd ? scanner.cwd({ root }) : root;
    const command = scanner.command;
    const args = scanner.args({ root, reportPath, syftReportPath });
    const result = await runCommand({ scanner: scanner.id, command, args, cwd, root, reportPath, syftReportPath, stdoutToReport: scanner.stdoutToReport, local: scanner.local });

    if ((result.stdoutToReport ?? scanner.stdoutToReport) && result.stdout?.trim()) {
      await writeReport(reportPath, result.stdout);
    }

    if (result.exitCode === 0 && !(await pathExists(reportPath))) {
      await writeFile(reportPath, JSON.stringify({ scanner: scanner.id, status: "passed", stdout: result.stdout ?? "" }, null, 2));
    }

    const reportExists = await pathExists(reportPath);
    const failed = result.exitCode !== 0 || !reportExists;
    checks.push({
      code: "V2-001-POLICY-SECURITY-SCANNER",
      status: failed ? "fail" : "pass",
      message: failed ? scannerFailureMessage(scanner, result, reportExists) : `${scanner.name} completed and produced security evidence.`,
      owner: "Security",
      action: failed ? scannerFailureAction(scanner) : "No action required.",
      paths: reportExists ? [toRepoPath(root, reportPath)] : ["security/scanner-policy.json"],
      command: [command, ...args].join(" "),
    });
  }

  return checks;
}

export function validateSuppressionLedger(ledger, file, now = Date.now()) {
  const checks = [];
  const suppressions = ledger.suppressions ?? [];

  if (suppressions.length === 0) {
    return [
      {
        code: "V2-001-POLICY-SUPPRESSION-SCHEMA",
        status: "pass",
        message: `${file} has no suppressions.`,
        owner: "Security",
        action: "No action required.",
        paths: [file],
      },
    ];
  }

  suppressions.forEach((suppression, index) => {
    const missing = SUPPRESSION_REQUIRED_FIELDS.filter((field) => !hasNonEmptyString(suppression[field]));
    if (!hasNonEmptyString(suppression.artifact) && !hasNonEmptyString(suppression.package)) {
      missing.push("artifact_or_package");
    }
    if (suppression.scanner !== ledger.scanner) {
      missing.push("scanner_matches_ledger");
    }
    if (!UTC_TIMESTAMP_PATTERN.test(suppression.expires_at ?? "")) {
      missing.push("expires_at_utc");
    } else if (Date.parse(suppression.expires_at) <= now) {
      missing.push("expires_at_future");
    }
    if (hasNonEmptyString(suppression.issue_link) && !suppression.issue_link.startsWith("https://")) {
      missing.push("issue_link_https");
    }
    if (ledger.scanner === "gitleaks" && /high/i.test(suppression.confidence ?? "")) {
      missing.push("high_confidence_secret_not_suppressible");
    }

    checks.push({
      code: "V2-001-POLICY-SUPPRESSION-SCHEMA",
      status: missing.length === 0 ? "pass" : "fail",
      message: missing.length === 0 ? `${file} suppression ${index} is valid.` : `${file} suppression ${index} is missing or invalid: ${missing.join(", ")}.`,
      owner: "Security",
      action: missing.length === 0 ? "No action required." : "Complete suppression metadata or remove the suppression.",
      paths: [file],
    });
  });

  return checks;
}

export async function collectSpecSecurityChecks({ root = process.cwd(), spec = "V2-001" } = {}) {
  return String(spec).toUpperCase() === "V2-029" ? collectV2029SecurityChecks({ root }) : [];
}

export async function collectV2029SecurityChecks({ root = process.cwd() } = {}) {
  const paths = {
    scrubber: "services/core/internal/observability/logging.go",
    runtime: "services/core/internal/observability/storefront_runtime.go",
    cli: "services/core/cmd/upload-access-provision/main.go",
    compose: "infra/v2-029-upload-evidence/compose.yaml",
    dockerfile: "infra/v2-029-upload-evidence/core.Dockerfile",
    seaweedDockerfile: "infra/v2-029-upload-evidence/seaweed-patched/Dockerfile",
    seaweedPatch: "infra/v2-029-upload-evidence/seaweed-patched/postpolicy-prefix-auth.patch",
    seaweedProvenance: "infra/v2-029-upload-evidence/seaweed-patched/provenance.json",
    seaweedReadme: "infra/v2-029-upload-evidence/seaweed-patched/README.md",
    evidenceDir: "docs/release/production-readiness/v2-029/evidence",
  };
  const [scrubber, runtime, cli, compose, dockerfile, seaweedDockerfile, seaweedPatch, seaweedProvenance, seaweedReadme] = await Promise.all(
    [paths.scrubber, paths.runtime, paths.cli, paths.compose, paths.dockerfile, paths.seaweedDockerfile, paths.seaweedPatch, paths.seaweedProvenance, paths.seaweedReadme]
      .map((path) => readTextOrEmpty(join(root, path))),
  );
  const checks = [];

  const scrubberSafe = v2029ScrubberBehaviorPresent(scrubber);
  checks.push(v2029Check(
    "V2-029-SECURITY-CENTRAL-SCRUBBER",
    scrubberSafe,
    scrubberSafe ? "The shared upload telemetry scrubber rejects private and unbounded upload data." : "The shared upload telemetry validator and scrubber must contain real allowlist, rejection, and redaction behavior.",
    [paths.scrubber],
  ));

  const runtimeSafe = v2029MetricRuntimeBehaviorPresent(runtime);
  checks.push(v2029Check(
    "V2-029-SECURITY-METRIC-RUNTIME",
    runtimeSafe,
    runtimeSafe ? "Upload counters and gauges share the finite label validator." : "Upload counters and gauges must both call the central finite label validator.",
    [paths.runtime],
  ));

  const cliSafe = v2029ProvisioningCLIBehaviorPresent(cli);
  checks.push(v2029Check(
    "V2-029-SECURITY-PROVISIONING-CLI",
    cliSafe,
    cliSafe ? "The non-HTTP provisioning CLI reuses bind validation and keeps bind/revoke authority separate." : "The upload provisioning CLI contract or non-HTTP boundary is incomplete.",
    [paths.cli],
  ));

  const imageLines = [...compose.matchAll(/^\s*image:\s*([^\s#]+)\s*$/gm)].map((match) => match[1]);
  const pinnedImages = v2029ImageReferencesContentBound({ imageLines, compose, seaweedDockerfile, seaweedPatch, seaweedProvenance, seaweedReadme });
  const pinnedBuilder = /^\s*FROM\s+[^\s]+@sha256:[0-9a-f]{64}\s*$/m.test(dockerfile);
  const clamdResources = requiredTextFragments(compose, ['cpus: "0.5"', "memory: 2G", 'cpus: "2.0"', "memory: 4G"]).length === 0;
  const imagesSafe = pinnedImages && pinnedBuilder && clamdResources;
  checks.push(v2029Check(
    "V2-029-SECURITY-PINNED-IMAGES",
    imagesSafe,
    imagesSafe ? "Every V2-029 registry image is digest-pinned, the authorized local SeaweedFS build is content-bound, and the clamd resource contract is present." : "Every registry image and builder must be digest-pinned, the exact local SeaweedFS exception must be content-bound, and clamd resources must match the bounded contract.",
    [paths.compose, paths.dockerfile, paths.seaweedDockerfile, paths.seaweedPatch, paths.seaweedProvenance, paths.seaweedReadme],
  ));

  const coreSourceReadableByRuntime =
    /^\s*COPY\s+--chown=1000:1000\s+services\/core\s+\.\/\s*$/m.test(dockerfile);
  checks.push(v2029Check(
    "V2-029-CORE-RUNTIME-SOURCE-READABLE",
    coreSourceReadableByRuntime,
    coreSourceReadableByRuntime
      ? "The Core source and migrations are owned by the non-root runtime user."
      : "The Core source copy must use --chown=1000:1000 so the runtime user can read migrations regardless of checkout umask.",
    [paths.dockerfile],
  ));

  const docFailures = [];
  for (const [path, fragments] of V2_029_OPERATIONAL_DOC_CONTRACTS) {
    const content = await readTextOrEmpty(join(root, path));
    const missing = requiredTextFragments(content, fragments);
    if (missing.length > 0) docFailures.push(`${path}: ${missing.join(", ")}`);
  }
  checks.push(v2029Check(
    "V2-029-SECURITY-OPERATIONS-DOCS",
    docFailures.length === 0,
    docFailures.length === 0 ? "The V2-029 private-storage, scanner, access, guard, rollback, and incident contracts are retained." : `Operational security contracts are incomplete: ${docFailures.join("; ")}.`,
    V2_029_OPERATIONAL_DOC_CONTRACTS.map(([path]) => path),
  ));

  let evidenceProblems = [];
  let evidencePaths = [];
  try {
    evidencePaths = await listEvidenceFiles(join(root, paths.evidenceDir), root);
    if (evidencePaths.length === 0) evidenceProblems.push(`${paths.evidenceDir} contains no evidence files`);
    for (const evidencePath of evidencePaths) {
      const format = V2_029_EVIDENCE_FORMATS.get(extname(evidencePath).toLowerCase());
      if (!format) {
        evidenceProblems.push(`${evidencePath} uses unsupported evidence format`);
        continue;
      }
      const bytes = await readFile(join(root, evidencePath));
      if (bytes.length > V2_029_MAX_EVIDENCE_BYTES) {
        evidenceProblems.push(`${evidencePath} exceeds the bounded evidence size`);
        continue;
      }
      const content = new TextDecoder("utf-8", { fatal: true }).decode(bytes);
      if (content.includes("\0")) {
        evidenceProblems.push(`${evidencePath} contains binary data`);
        continue;
      }
      if (format === "json") {
        const evidence = parseV2029EvidenceJson(content, evidencePath);
        evidenceProblems.push(...validateV2029EvidenceArtifact(evidence, evidencePath));
      } else {
        evidenceProblems.push(...validateV2029EvidenceText(content, evidencePath));
      }
    }
  } catch (error) {
    evidenceProblems.push(`evidence cannot be enumerated or parsed: ${error.message}`);
  }
  checks.push(v2029Check(
    "V2-029-SECURITY-EVIDENCE-PRIVACY",
    evidenceProblems.length === 0,
    evidenceProblems.length === 0 ? "Every V2-029 JSON evidence record is bounded and scrubbed." : `V2-029 evidence is unsafe: ${evidenceProblems.join("; ")}.`,
    evidencePaths.length > 0 ? evidencePaths : [paths.evidenceDir],
  ));

  return checks;
}

export function validateV2029EvidenceArtifact(value, repoPath = "evidence") {
  const normalizedPath = String(repoPath).replaceAll("\\", "/");
  const problems = validateV2029ClosedSchema(value, normalizedPath);
  const isSyntheticVerification = normalizedPath === V2_029_SYNTHETIC_EVIDENCE_PATH;

  if (isSyntheticVerification) {
    if (!value || typeof value !== "object" || Array.isArray(value) || value.synthetic !== true) {
      problems.push("synthetic verification evidence must declare synthetic=true");
    }
    const record = value?.verification_record;
    if (!record || typeof record !== "object" || Array.isArray(record)) {
      problems.push("verification_record must be an object");
    } else {
      if (!V2_029_SYNTHETIC_FILENAME_PATTERN.test(record.sample_filename ?? "")) {
        problems.push("verification_record.sample_filename must be a bounded, clearly synthetic basename");
      }
      if (!V2_029_CONTENT_SHA256_PATTERN.test(record.content_sha256 ?? "") || !V2_029_SYNTHETIC_SHA256_PATTERN.test(record.content_sha256 ?? "")) {
        problems.push("verification_record.content_sha256 must be a lowercase 64-character clearly synthetic fixture hash");
      }
      if (!V2_029_FINAL_STATES.has(record.final_state)) {
        problems.push("verification_record.final_state must be a bounded upload state");
      }
    }
  }

  collectV2029EvidenceProblems(value, normalizedPath, problems, { isSyntheticVerification });
  return [...new Set(problems)];
}

function validateV2029ClosedSchema(value, repoPath) {
  const problems = [];
  const schema = v2029SchemaFor(value, repoPath);
  if (!schema) return [`${repoPath} has unknown V2-029 evidence JSON shape`];
  validateClosedSchemaValue(value, schema, repoPath, problems);
  return problems;
}

function v2029UploadSmokeScenarios(value, repoPath) {
  const currentScenarios = V2_029_SMOKE_SCENARIOS[value?.mode];
  const historicalScenarios = V2_029_HISTORICAL_SYNTHETIC_SMOKE_SCENARIOS[value?.mode];
  if (!currentScenarios || !historicalScenarios) return currentScenarios;

  const historicalFixture = repoPath ===
      `docs/release/production-readiness/v2-029/evidence/${value.mode}.fixture.json` &&
    value.window === "local-synthetic-v2-029" &&
    value.environment === "local" &&
    value.evidence_source === "local_synthetic_fixture" &&
    value.captured_at === "2026-07-12T00:00:00.000Z" &&
    value.synthetic === true &&
    value.scrubbed === true;
  return historicalFixture ? historicalScenarios : currentScenarios;
}

function v2029SchemaFor(value, repoPath) {
  const evidenceRoot = "docs/release/production-readiness/v2-029/evidence";
  if (repoPath === V2_029_SYNTHETIC_EVIDENCE_PATH) {
    return objectField({
      schema_version: fixedField("v2-029.synthetic-verification.v1"),
      spec_id: fixedField("V2-029"),
      synthetic: booleanField(),
      verification_record: objectField({
        sample_filename: stringField(), content_sha256: stringField(), final_state: oneOfField([...V2_029_FINAL_STATES]),
      }),
      scenarios: exactSequenceArrayField(objectField({
        scenario: oneOfField(V2_029_SYNTHETIC_SCENARIOS), result: stringField(), problem_code: stringField(),
      }), "scenario", V2_029_SYNTHETIC_SCENARIOS),
    });
  }
  if (value?.schema_version === "v2-029.upload-smoke.v1") {
    const scenarios = v2029UploadSmokeScenarios(value, repoPath);
    if (!scenarios || repoPath !== `${evidenceRoot}/${value.mode}.fixture.json`) return undefined;
    return objectField({
      schema_version: fixedField("v2-029.upload-smoke.v1"),
      spec_id: fixedField("V2-029"),
      mode: fixedField(value.mode),
      window: stringField(),
      environment: stringField(),
      actor_role: stringField(),
      evidence_source: stringField(),
      execution_id: stringField(),
      captured_at: stringField(),
      synthetic: booleanField(),
      scrubbed: booleanField(),
      scenarios: exactSequenceArrayField(objectField({
        scenario: oneOfField(scenarios), result: stringField(), artifact: stringField(),
      }), "scenario", scenarios),
    });
  }
  if (value?.schema_version === "production-smoke-result.v1") {
    const scenarios = V2_029_SMOKE_SCENARIOS[value?.mode];
    if (!scenarios || !repoPath.startsWith(`${evidenceRoot}/${value.mode}.`) || !repoPath.endsWith(".json")) return undefined;
    const expectedChecks = [
      "V2-029-SMOKE-MODE",
      "V2-029-SMOKE-FIXTURE",
      "V2-029-SMOKE-STAGING-PROVENANCE",
      "V2-029-SMOKE-PRIVACY",
      ...scenarios.map(() => "V2-029-SMOKE-SCENARIO"),
    ];
    return objectField({
      schema_version: fixedField("production-smoke-result.v1"),
      spec_id: fixedField("V2-029"),
      window: stringField(),
      environment: stringField(),
      mode: fixedField(value.mode),
      actor_role: stringField(),
      request_id: stringField(),
      result: oneOfField(["passed", "failed"]),
      checked_at: stringField(),
      artifact_path: stringField(),
      artifacts: arrayField(stringField()),
      checks: exactSequenceArrayField(objectField({
        code: stringField(), status: oneOfField(["pass", "fail"]), message: stringField(),
        owner: stringField(), action: stringField(), paths: arrayField(stringField()),
      }), "code", expectedChecks),
    });
  }
  if (repoPath.startsWith("docs/release/production-readiness/v2-029/evidence/staging/")) {
    return objectField({ result: oneOfField(["passed", "failed"]), scrubbed: booleanField() });
  }
  return undefined;
}

function validateClosedSchemaValue(value, descriptor, path, problems) {
  if (descriptor.object) {
    if (!value || typeof value !== "object" || Array.isArray(value)) {
      problems.push(`${path} must be an object`);
      return;
    }
    for (const key of descriptor.required) {
      if (!Object.hasOwn(value, key)) problems.push(`${path} is missing required key ${key}`);
    }
    for (const [key, child] of Object.entries(value)) {
      const childDescriptor = descriptor.object[key];
      const childPath = `${path}.${key}`;
      if (!childDescriptor) {
        problems.push(`${path} contains unknown key ${key}`);
        continue;
      }
      validateClosedSchemaValue(child, childDescriptor, childPath, problems);
    }
    return;
  }
  if (descriptor.array) {
    if (!Array.isArray(value)) {
      problems.push(`${path} must be an array`);
      return;
    }
    if (descriptor.exactSequence) {
      const { key, values } = descriptor.exactSequence;
      const actual = value.map((child) => child?.[key]);
      if (actual.length !== values.length || actual.some((entry, index) => entry !== values[index])) {
        problems.push(`${path} must exactly match the ordered ${key} contract: ${values.join(", ")}`);
      }
    }
    value.forEach((child, index) => validateClosedSchemaValue(child, descriptor.array, `${path}[${index}]`, problems));
    return;
  }
  if (descriptor.type && typeof value !== descriptor.type) {
    problems.push(`${path} must be ${descriptor.type}`);
    return;
  }
  if (descriptor.values && !descriptor.values.has(value)) problems.push(`${path} has unsupported value ${String(value)}`);
}

function stringField() { return { type: "string" }; }
function booleanField() { return { type: "boolean" }; }
function fixedField(value) { return { type: typeof value, values: new Set([value]) }; }
function oneOfField(values) { return { type: "string", values: new Set(values) }; }
function objectField(object) { return { object, required: new Set(Object.keys(object)) }; }
function arrayField(array) { return { array }; }
function exactSequenceArrayField(array, key, values) { return { array, exactSequence: { key, values } }; }

export function parseV2029EvidenceJson(text, repoPath = "evidence") {
  const tokenizer = new DuplicateAwareJsonTokenizer(text, repoPath);
  tokenizer.parse();
  return JSON.parse(text);
}

function validateV2029EvidenceText(text, repoPath) {
  const problems = [];
  collectV2029EvidenceProblems(text, repoPath, problems, { isSyntheticVerification: false });
  for (const match of text.matchAll(/(?:^|[\s,{])([A-Za-z][A-Za-z0-9_-]{1,64})\s*[:=]/gm)) {
    const key = match[1].replaceAll("-", "_");
    if (V2_029_FORBIDDEN_EVIDENCE_KEY_PATTERN.test(key) || V2_029_IDENTIFYING_EVIDENCE_KEY_PATTERN.test(key)) {
      problems.push(`${repoPath} uses forbidden raw or identifying field ${match[1]}`);
    }
  }
  return [...new Set(problems)];
}

export async function runSecurityScannerCommand({ scanner, command, args, cwd, root, reportPath, stdoutToReport }) {
  if (scanner === "license-policy") {
    return runLicensePolicyGate({ root, reportPath });
  }

  return runProcess(command, args, { cwd, timeoutMs: DEFAULT_TIMEOUT_MS, stdoutToReport });
}

export async function runLicensePolicyGate({ root, reportPath }) {
  const policyPath = join(root, "security/license-policy.json");
  const policy = JSON.parse(await readFile(policyPath, "utf8"));
  const packages = await findPackageManifests(root);
  const findings = [];

  for (const packagePath of packages) {
    const manifest = JSON.parse(await readFile(packagePath, "utf8"));
    const license = manifest.license;
    if (!license) continue;
    if (policy.denied?.includes(license)) {
      findings.push({
        package: manifest.name ?? toRepoPath(root, packagePath),
        license,
        reason: "License is explicitly denied by security/license-policy.json.",
      });
    }
    if (policy.allowed?.length > 0 && !policy.allowed.includes(license)) {
      findings.push({
        package: manifest.name ?? toRepoPath(root, packagePath),
        license,
        reason: "License is not in the allowed license list.",
      });
    }
  }

  await writeFile(
    reportPath,
    JSON.stringify(
      {
        schema_version: "license-policy-result.v1",
        policy: toRepoPath(root, policyPath),
        checked_packages: packages.map((path) => toRepoPath(root, path)),
        findings,
      },
      null,
      2,
    ),
  );

  return {
    scanner: "license-policy",
    exitCode: findings.length === 0 ? 0 : 1,
    stdout: JSON.stringify({ findings }),
    stderr: findings.length === 0 ? "" : "Denied or unapproved licenses found.",
  };
}

async function runProcess(command, args, { cwd, timeoutMs, stdoutToReport }) {
  return await new Promise((resolve) => {
    let child;
    try {
      child = spawn(resolveCommand(command), args, { cwd, shell: false, windowsHide: true });
    } catch (error) {
      resolve({ exitCode: 127, stdout: "", stderr: error.message, stdoutToReport });
      return;
    }
    const stdoutChunks = [];
    const stderrChunks = [];
    let settled = false;
    const timer = setTimeout(() => {
      if (settled) return;
      settled = true;
      child.kill("SIGTERM");
      resolve({
        exitCode: 124,
        stdout: Buffer.concat(stdoutChunks).toString("utf8"),
        stderr: `${command} timed out after ${timeoutMs}ms.`,
        stdoutToReport,
      });
    }, timeoutMs);

    child.stdout?.on("data", (chunk) => stdoutChunks.push(Buffer.from(chunk)));
    child.stderr?.on("data", (chunk) => stderrChunks.push(Buffer.from(chunk)));
    child.on("error", (error) => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve({ exitCode: 127, stdout: "", stderr: error.message, stdoutToReport });
    });
    child.on("close", (code) => {
      if (settled) return;
      settled = true;
      clearTimeout(timer);
      resolve({
        exitCode: code ?? 1,
        stdout: Buffer.concat(stdoutChunks).toString("utf8"),
        stderr: Buffer.concat(stderrChunks).toString("utf8"),
        stdoutToReport,
      });
    });
  });
}

async function findPackageManifests(root) {
  const manifests = [];

  async function walk(directory) {
    for (const entry of await readdir(directory, { withFileTypes: true })) {
      if (entry.isDirectory()) {
        if (!SECURITY_PATH_IGNORES.has(entry.name)) {
          await walk(join(directory, entry.name));
        }
        continue;
      }
      if (entry.isFile() && entry.name === "package.json") {
        manifests.push(join(directory, entry.name));
      }
    }
  }

  await walk(root);
  return manifests.sort();
}

async function writeReport(reportPath, stdout) {
  const body = stdout?.trim();
  await writeFile(reportPath, body && isJsonLike(body) ? body : JSON.stringify({ findings: [], stdout: body ?? "" }, null, 2));
}

function isJsonLike(value) {
  try {
    JSON.parse(value);
    return true;
  } catch {
    return false;
  }
}

function scannerFailureMessage(scanner, result, reportExists) {
  if (!reportExists && result.exitCode === 0) {
    return `${scanner.name} completed without producing the required security evidence report.`;
  }
  return `${scanner.name} failed with exit code ${result.exitCode}: ${truncate(result.stderr || result.stdout || "no scanner output")}`;
}

function scannerFailureAction(scanner) {
  return scanner.local
    ? "Fix policy findings or update the policy with Security approval."
    : `Install and pin ${scanner.name}, then fix or suppress findings according to security policy.`;
}

function truncate(value, max = 500) {
  return value.length > max ? `${value.slice(0, max)}...` : value;
}

function hasNonEmptyString(value) {
  return typeof value === "string" && value.trim().length > 0;
}

function collectV2029EvidenceProblems(value, path, problems, { isSyntheticVerification }) {
  if (value === null || value === undefined) return;
  if (typeof value === "string") {
    for (const { label, pattern } of V2_029_FORBIDDEN_EVIDENCE_VALUE_PATTERNS) {
      const allowedSyntheticFilename = path === `${V2_029_SYNTHETIC_EVIDENCE_PATH}.verification_record.sample_filename`;
      const allowedSyntheticHash = path === `${V2_029_SYNTHETIC_EVIDENCE_PATH}.verification_record.content_sha256`;
      if (label === "raw upload filename" && allowedSyntheticFilename) continue;
      if ((label === "base64 digest" || label === "MD5 digest") && allowedSyntheticHash) continue;
      if (pattern.test(value)) problems.push(`${path} contains ${label}`);
    }
    for (const match of value.matchAll(/\b[0-9A-Fa-f]{64}\b/g)) {
      const allowedSyntheticHash = isSyntheticVerification
        && path.endsWith(".verification_record.content_sha256")
        && V2_029_SYNTHETIC_SHA256_PATTERN.test(match[0]);
      if (!allowedSyntheticHash) problems.push(`${path} contains a misplaced or high-cardinality hash`);
    }
    return;
  }
  if (typeof value !== "object") return;
  if (Array.isArray(value)) {
    if (value.some(Array.isArray)) problems.push(`${path} contains raw tabular row data`);
    value.forEach((child, index) => collectV2029EvidenceProblems(child, `${path}[${index}]`, problems, { isSyntheticVerification }));
    return;
  }
  for (const [key, child] of Object.entries(value)) {
    const childPath = `${path}.${key}`;
    const allowedSyntheticPaths = new Set([
      `${V2_029_SYNTHETIC_EVIDENCE_PATH}.verification_record.sample_filename`,
      `${V2_029_SYNTHETIC_EVIDENCE_PATH}.verification_record.content_sha256`,
      `${V2_029_SYNTHETIC_EVIDENCE_PATH}.verification_record.final_state`,
    ]);
    const isAllowedSyntheticField = isSyntheticVerification && allowedSyntheticPaths.has(childPath);
    if ((key === "sample_filename" || key === "content_sha256" || key === "final_state") && !isAllowedSyntheticField) {
      problems.push(`${childPath} is only allowed in the canonical synthetic verification_record`);
    }
    if ((V2_029_FORBIDDEN_EVIDENCE_KEY_PATTERN.test(key) || V2_029_IDENTIFYING_EVIDENCE_KEY_PATTERN.test(key)) && !isAllowedSyntheticField) {
      problems.push(`${childPath} uses a forbidden raw or identifying field`);
    }
    if (key === "final_state" && isAllowedSyntheticField && !V2_029_FINAL_STATES.has(child)) {
      problems.push(`${childPath} must be a bounded upload state`);
    }
    collectV2029EvidenceProblems(child, childPath, problems, { isSyntheticVerification });
  }
}

function v2029Check(code, passed, message, paths) {
  return {
    code,
    status: passed ? "pass" : "fail",
    message,
    owner: "Security",
    action: passed ? "No action required." : "Restore the accepted V2-029 security and privacy contract.",
    paths,
  };
}

function requiredTextFragments(content, fragments) {
  const normalizedContent = content.toLowerCase().replaceAll("-", " ");
  return fragments.filter((fragment) => !normalizedContent.includes(fragment.toLowerCase().replaceAll("-", " ")));
}

function v2029ScrubberBehaviorPresent(source) {
  const validate = goFunctionBody(source, "ValidateUploadTelemetryFields");
  const scrub = goFunctionBody(source, "ScrubUploadLogFields");
  const boundedValues = goFunctionBody(source, "uploadTelemetryFieldValueAllowed");
  return sourcePatternsPresent(validate, [
    /len\s*\(\s*fields\s*\)\s*==\s*0/,
    /for\s+key\s*,\s*value\s*:=\s*range\s+fields/,
    /uploadTelemetryFields\s*\[\s*key\s*\]/,
    /uploadSensitiveKeyPattern\.MatchString\s*\(\s*key\s*\)/,
    /ContainsUnsafeTelemetryValue\s*\(\s*value\s*\)/,
    /uploadSensitiveValuePattern\.MatchString\s*\(\s*value\s*\)/,
    /uploadTelemetryFieldValueAllowed\s*\(\s*key\s*,\s*value\s*\)/,
    /fields\s*\[\s*"event_name"\s*\]/,
    /return\s+(?:fmt\.Errorf|errors\.New)\s*\(/,
  ]) && sourcePatternsPresent(scrub, [
    /make\s*\(\s*map\[string\]string/,
    /for\s+key\s*,\s*value\s*:=\s*range\s+fields/,
    /uploadTelemetryFields\s*\[\s*key\s*\]/,
    /uploadSensitiveKeyPattern\.MatchString\s*\(\s*key\s*\)/,
    /ContainsUnsafeTelemetryValue\s*\(\s*value\s*\)/,
    /uploadSensitiveValuePattern\.MatchString\s*\(\s*value\s*\)/,
    /uploadTelemetryFieldValueAllowed\s*\(\s*key\s*,/,
    /\[redacted_upload_data\]/,
    /strings\.TrimSpace\s*\(\s*value\s*\)/,
    /return\s+scrubbed/,
  ]) && sourcePatternsPresent(boundedValues, [
    /switch\s+key/,
    /case\s+"event_name"/,
    /case\s+"kind"/,
    /case\s+"state"/,
    /case\s+"result"/,
    /case\s+"problem_code"/,
    /case\s+"env"/,
    /default\s*:\s*return\s+false/,
  ]);
}

function v2029MetricRuntimeBehaviorPresent(source) {
  const counter = goFunctionBody(source, "RecordUploadMetric");
  const gauge = goFunctionBody(source, "RecordUploadGauge");
  const safeLabels = goFunctionBody(source, "safeUploadMetricLabels");
  const boundedValues = goFunctionBody(source, "uploadMetricLabelValueAllowed");
  const finiteSets = [
    "uploadMetricEnvironments", "uploadMetricKinds", "uploadMetricResults", "uploadMetricStates", "uploadMetricProblemCodes",
  ].every((name) => finiteStringSetDeclared(source, name));
  return finiteSets && sourcePatternsPresent(counter, [
    /requiredMetricDescriptor\s*\(/,
    /descriptor\.Type\s*!=\s*"counter"/,
    /safeUploadMetricLabels\s*\(/,
    /storefrontMetricCounterFor\s*\(/,
    /counter\.count\+\+/,
    /recordStorefrontOTelCounter\s*\([^)]*safeLabels/,
  ]) && sourcePatternsPresent(gauge, [
    /requiredMetricDescriptor\s*\(/,
    /descriptor\.Type\s*!=\s*"gauge"/,
    /(?:math\.IsNaN\s*\(|value\s*<\s*0)/,
    /safeUploadMetricLabels\s*\(/,
    /storefrontMetricCounterFor\s*\(/,
    /counter\.sum\s*=\s*value/,
    /recordStorefrontOTelGauge\s*\([^)]*safeLabels\s*,\s*value/,
  ]) && sourcePatternsPresent(safeLabels, [
    /for\s+key\s*,\s*value\s*:=\s*range\s+labels/,
    /forbiddenMetricLabels\s*\[\s*key\s*\]/,
    /slices\.Contains\s*\(\s*descriptor\.Labels\s*,\s*key\s*\)/,
    /ContainsUnsafeTelemetryValue\s*\(\s*value\s*\)/,
    /for\s+_\s*,\s*label\s*:=\s*range\s+descriptor\.Labels/,
    /uploadMetricLabelValueAllowed\s*\(\s*label\s*,/,
    /return\s+nil\s*,\s*nil\s*,\s*fmt\.Errorf\s*\(/,
  ]) && sourcePatternsPresent(boundedValues, [
    /switch\s+label/,
    /uploadMetricEnvironments\s*\[\s*value\s*\]/,
    /uploadMetricKinds\s*\[\s*value\s*\]/,
    /uploadMetricResults\s*\[\s*value\s*\]/,
    /uploadMetricProblemCodes\s*\[\s*value\s*\]/,
    /uploadMetricStates\s*\[\s*value\s*\]/,
    /default\s*:\s*return\s+false/,
  ]);
}

function v2029ProvisioningCLIBehaviorPresent(source) {
  const uncommented = stripSourceComments(source);
  const runCLI = goFunctionBody(source, "runCLI");
  const requiredBehavior = sourcePatternsPresent(uncommented, [
    /bindOperationIdentity\s*=\s*"CLI upload-access-provision bind"/,
    /ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID/,
  ]) && sourcePatternsPresent(runCLI, [
    /correlationID\s*:=\s*uuid\.NewString\s*\(\s*\)/,
    /flags\.SetOutput\s*\(\s*io\.Discard\s*\)/,
    /store\.ValidateBind\s*\(/,
    /store\.Bind\s*\(/,
    /store\.Revoke\s*\(/,
  ]);
  const allowedWrites = [
    /fmt\.Fprintf\s*\(\s*stderr\s*,\s*"failure correlation_id=%s\\n"\s*,\s*correlationID\s*\)/g,
    /fmt\.Fprintf\s*\(\s*stdout\s*,\s*"success correlation_id=%s\\n"\s*,\s*correlationID\s*\)/g,
  ];
  let residual = uncommented;
  for (const pattern of allowedWrites) {
    const matches = residual.match(pattern) ?? [];
    if (matches.length !== 1) return false;
    residual = residual.replace(pattern, "");
  }
  const forbiddenOutputSink = /fmt\.(?:Fprint|Fprintf|Fprintln|Print|Printf|Println)\s*\(|io\.WriteString\s*\(\s*(?:stdout|stderr)|(?:stdout|stderr|os\.Stdout|os\.Stderr)\.Write\s*\(|\b(?:log|slog)\.[A-Za-z]+\s*\(|\b(?:print|println)\s*\(/;
  return requiredBehavior
    && !/\bnet\/http\b|http\.Handle|ListenAndServe/.test(uncommented)
    && !forbiddenOutputSink.test(residual);
}

function goFunctionBody(source, functionName) {
  const uncommented = stripSourceComments(source);
  const start = uncommented.search(new RegExp(`\\bfunc\\s+${functionName}\\s*\\(`));
  if (start < 0) return "";
  const openingBrace = uncommented.indexOf("{", start);
  if (openingBrace < 0) return "";
  let depth = 0;
  for (let index = openingBrace; index < uncommented.length; index += 1) {
    if (uncommented[index] === "{") depth += 1;
    if (uncommented[index] === "}") depth -= 1;
    if (depth === 0) return uncommented.slice(openingBrace + 1, index);
  }
  return "";
}

function stripSourceComments(source) {
  return source.replace(/\/\*[\s\S]*?\*\//g, "").replace(/\/\/.*$/gm, "");
}

function sourcePatternsPresent(source, patterns) {
  return source.length > 0 && patterns.every((pattern) => pattern.test(source));
}

function finiteStringSetDeclared(source, name) {
  const match = stripSourceComments(source).match(new RegExp(`\\bvar\\s+${name}\\s*=\\s*setOf\\s*\\(([\\s\\S]*?)\\)`));
  return Boolean(match && (match[1].match(/"[^"]+"/g) ?? []).length > 0);
}

function isDigestPinnedImage(image) {
  return /@sha256:[0-9a-f]{64}$/.test(image);
}

function v2029ImageReferencesContentBound({ imageLines, compose, seaweedDockerfile, seaweedPatch, seaweedProvenance, seaweedReadme }) {
  if (imageLines.length === 0) return false;
  const localImages = imageLines.filter((image) => !isDigestPinnedImage(image));
  if (localImages.length === 0) return true;

  let provenance;
  try {
    provenance = JSON.parse(seaweedProvenance);
  } catch {
    return false;
  }
  const sha256 = (value) => createHash("sha256").update(value).digest("hex");
  const contract = uploadRCSeaweedPatchContract;
  const expectedProvenance = {
    schema_version: contract.schemaVersion,
    source_commit: contract.sourceCommit,
    source_tag: contract.sourceTag,
    source_archive_url: contract.sourceArchiveURL,
    source_archive_sha256: contract.sourceArchiveSHA256,
    license: contract.license,
    builder_image: contract.builderImage,
    runtime_base_image: contract.runtimeBaseImage,
    local_image: contract.localImage,
    patch_file: contract.patchFile,
    patch_sha256: contract.patchSHA256,
    dockerfile_sha256: contract.dockerfileSHA256,
    readme_sha256: contract.readmeSHA256,
  };

  return JSON.stringify(Object.keys(provenance).sort()) === JSON.stringify([...uploadRCSeaweedPatchProvenanceKeys].sort())
    && seaweedProvenance === `${JSON.stringify(provenance, null, 2)}\n`
    && Object.entries(expectedProvenance).every(([key, expected]) => provenance[key] === expected)
    && localImages.every((image) => image === contract.localImage)
    && sha256(seaweedPatch) === contract.patchSHA256
    && sha256(seaweedDockerfile) === contract.dockerfileSHA256
    && sha256(seaweedReadme) === contract.readmeSHA256
    && seaweedDockerfile.includes(contract.sourceArchiveURL)
    && seaweedDockerfile.includes(contract.sourceCommit)
    && seaweedDockerfile.includes(contract.sourceArchiveSHA256)
    && seaweedDockerfile.includes(contract.patchSHA256)
    && seaweedDockerfile.includes(contract.builderImage)
    && seaweedDockerfile.includes(contract.runtimeBaseImage)
    && /^\s*context:\s*\.\/seaweed-patched\s*$/m.test(compose)
    && /^\s*dockerfile:\s*Dockerfile\s*$/m.test(compose);
}

async function readText(path) {
  return await readFile(path, "utf8");
}

async function readTextOrEmpty(path) {
  try {
    return await readText(path);
  } catch {
    return "";
  }
}

async function listEvidenceFiles(directory, root) {
  const files = [];
  async function walk(current) {
    const entries = await readdir(current, { withFileTypes: true });
    for (const entry of entries.sort((left, right) => left.name.localeCompare(right.name))) {
      const path = join(current, entry.name);
      if (entry.isDirectory()) await walk(path);
      if (entry.isFile()) files.push(toRepoPath(root, path));
    }
  }
  await walk(directory);
  return files;
}

class DuplicateAwareJsonTokenizer {
  constructor(text, repoPath) {
    this.text = text;
    this.repoPath = repoPath;
    this.index = 0;
  }

  parse() {
    this.skipWhitespace();
    this.parseValue("$");
    this.skipWhitespace();
    if (this.index !== this.text.length) this.fail("unexpected trailing content");
  }

  parseValue(path) {
    this.skipWhitespace();
    const token = this.text[this.index];
    if (token === "{") return this.parseObject(path);
    if (token === "[") return this.parseArray(path);
    if (token === '"') return this.parseString();
    if (token === "t") return this.consumeLiteral("true");
    if (token === "f") return this.consumeLiteral("false");
    if (token === "n") return this.consumeLiteral("null");
    const number = this.text.slice(this.index).match(/^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/);
    if (number) {
      this.index += number[0].length;
      return;
    }
    this.fail("expected JSON value");
  }

  parseObject(path) {
    this.index += 1;
    this.skipWhitespace();
    const keys = new Set();
    if (this.text[this.index] === "}") {
      this.index += 1;
      return;
    }
    while (this.index < this.text.length) {
      if (this.text[this.index] !== '"') this.fail("expected object key");
      const key = this.parseString();
      if (keys.has(key)) throw new Error(`${this.repoPath} contains duplicate JSON key ${key} at ${path}`);
      keys.add(key);
      this.skipWhitespace();
      this.expect(":");
      this.parseValue(`${path}.${key}`);
      this.skipWhitespace();
      if (this.text[this.index] === "}") {
        this.index += 1;
        return;
      }
      this.expect(",");
      this.skipWhitespace();
    }
    this.fail("unterminated object");
  }

  parseArray(path) {
    this.index += 1;
    this.skipWhitespace();
    if (this.text[this.index] === "]") {
      this.index += 1;
      return;
    }
    let item = 0;
    while (this.index < this.text.length) {
      this.parseValue(`${path}[${item}]`);
      item += 1;
      this.skipWhitespace();
      if (this.text[this.index] === "]") {
        this.index += 1;
        return;
      }
      this.expect(",");
    }
    this.fail("unterminated array");
  }

  parseString() {
    const start = this.index;
    this.index += 1;
    while (this.index < this.text.length) {
      const token = this.text[this.index];
      if (token === '"') {
        this.index += 1;
        try {
          return JSON.parse(this.text.slice(start, this.index));
        } catch {
          this.fail("invalid JSON string");
        }
      }
      if (token === "\\") {
        this.index += 2;
        continue;
      }
      if (this.text.charCodeAt(this.index) < 0x20) this.fail("control character in JSON string");
      this.index += 1;
    }
    this.fail("unterminated JSON string");
  }

  consumeLiteral(literal) {
    if (!this.text.startsWith(literal, this.index)) this.fail(`invalid ${literal} literal`);
    this.index += literal.length;
  }

  expect(token) {
    if (this.text[this.index] !== token) this.fail(`expected ${token}`);
    this.index += 1;
  }

  skipWhitespace() {
    while (/\s/.test(this.text[this.index] ?? "")) this.index += 1;
  }

  fail(message) {
    throw new Error(`${this.repoPath} has invalid JSON at offset ${this.index}: ${message}`);
  }
}

function resolveCommand(command) {
  return command;
}

async function pathExists(path) {
  try {
    await access(path);
    const result = await stat(path);
    return result.isFile();
  } catch {
    return false;
  }
}

function toRepoPath(root, path) {
  return relative(root, path).replaceAll("\\", "/");
}
