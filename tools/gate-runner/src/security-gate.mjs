import { spawn } from "node:child_process";
import { access, mkdir, readdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { join, relative } from "node:path";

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
const V2_029_FORBIDDEN_EVIDENCE_KEY_PATTERN = /^(?:(?:raw_)?(?:storage_ref(?:erence)?|object_key|object_ref(?:erence)?|variant_ref|safe_public_ref|bucket_name|signed_url|presigned_url|url|policy|policy_fields|form|form_fields|aws_access_key_id|aws_secret_access_key|credential|credentials|sheet|sheet_data|sheet_row|sheet_rows|row|rows|cell|cells|scanner_reply|scanner_output|provider_output|provider_payload|engine_version|version_reply|threat_name|exif|xmp|iptc|actor_id|session_id|object_id|upload_id|request_body|response_body|raw_body)|(?:[a-z]+_)?(?:token|secret)|(?:actor|session|object|upload|customer)_hash|customer(?:_|$).*)$/i;
const V2_029_FORBIDDEN_EVIDENCE_VALUE_PATTERNS = [
  { label: "URL or signed transfer data", pattern: /https?:\/\/|\bx-amz-[a-z0-9-]+\b/i },
  { label: "AWS access credential", pattern: /\bAKIA[0-9A-Z]{16}\b/ },
  { label: "bearer token", pattern: /\bbearer\s+[A-Za-z0-9._~+/=-]{8,}/i },
  { label: "private key", pattern: /-----BEGIN [A-Z ]*PRIVATE KEY-----/ },
  { label: "raw scanner reply or threat", pattern: /\b(?:ClamAV\s+\d|Eicar-Test-Signature|FOUND\b|stream:\s*)/i },
  { label: "image metadata", pattern: /\b(?:GPSLatitude|GPSLongitude|ExifVersion|XMP|IPTC)\b/i },
  { label: "personal email", pattern: /\b[a-z0-9._%+-]+@[a-z0-9.-]+\.[a-z]{2,}\b/i },
  { label: "Indian phone number", pattern: /(?:\+?91[- ]?)?[6-9][0-9]{9}\b/ },
];
const V2_029_OPERATIONAL_DOC_CONTRACTS = Object.freeze([
  ["docs/release/production-readiness/v2-029/s3-provisioning.md", ["private", "versioned", "Block Public Access", "bucket-owner-enforced", "SSE-KMS", "workload identity", "Origin Access Control", "rotation", "fail closed"]],
  ["docs/release/production-readiness/v2-029/clamd-provisioning.md", ["digest-pinned", "network-isolated", "StreamMaxLength", "MaxScanSize", "MaxFileSize", "MaxRecursion", "MaxFiles", "AlertExceedsMax", "24 hours"]],
  ["docs/release/production-readiness/v2-029/capability-provisioning.md", ["least privilege", "v2_029_upload_support_case_bind", "CLI upload-access-provision bind", "revoke"]],
  ["docs/release/production-readiness/v2-029/guard-provisioning.md", ["uploads.stock_sheet.enabled", "uploads.product_image.enabled", "uploads.scan.enforce", "uploads.product_image.public_variants.enabled", "uploads.emergency_pause"]],
  ["docs/release/production-readiness/v2-029/rollback-drill.md", ["rollback", "create", "finalize", "readiness", "quarantine", "audit", "idempotency", "recovery", "scrub"]],
  ["ops/runbooks/v2-029-upload-incident.md", ["emergency pause", "scanner outage", "stale signatures", "storage failure", "worker", "fail closed"]],
]);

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
    args: () => (process.platform === "win32" ? ["/d", "/s", "/c", "corepack pnpm audit --json"] : ["pnpm", "audit", "--json"]),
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
    evidence: V2_029_SYNTHETIC_EVIDENCE_PATH,
  };
  const [scrubber, runtime, cli, compose, dockerfile] = await Promise.all(
    [paths.scrubber, paths.runtime, paths.cli, paths.compose, paths.dockerfile].map((path) => readTextOrEmpty(join(root, path))),
  );
  const checks = [];

  const scrubberMissing = requiredTextFragments(scrubber, [
    "ValidateUploadTelemetryFields", "ScrubUploadLogFields", "uploadSensitiveKeyPattern", "uploadSensitiveValuePattern",
  ]);
  checks.push(v2029Check(
    "V2-029-SECURITY-CENTRAL-SCRUBBER",
    scrubberMissing.length === 0,
    scrubberMissing.length === 0 ? "The shared upload telemetry scrubber rejects private and unbounded upload data." : `The shared upload telemetry scrubber is missing: ${scrubberMissing.join(", ")}.`,
    [paths.scrubber],
  ));

  const runtimeSafe = functionCalls(runtime, "RecordUploadMetric", "safeUploadMetricLabels")
    && functionCalls(runtime, "RecordUploadGauge", "safeUploadMetricLabels")
    && requiredTextFragments(runtime, ["uploadMetricKinds", "uploadMetricStates", "uploadMetricResults", "uploadMetricProblemCodes", "uploadMetricEnvironments"]).length === 0;
  checks.push(v2029Check(
    "V2-029-SECURITY-METRIC-RUNTIME",
    runtimeSafe,
    runtimeSafe ? "Upload counters and gauges share the finite label validator." : "Upload counters and gauges must both call the central finite label validator.",
    [paths.runtime],
  ));

  const cliSafe = requiredTextFragments(cli, [
    'bindOperationIdentity = "CLI upload-access-provision bind"',
    "ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID",
    "store.ValidateBind", "store.Bind", "store.Revoke",
  ]).length === 0 && !/\bnet\/http\b|http\.Handle|ListenAndServe/.test(cli);
  checks.push(v2029Check(
    "V2-029-SECURITY-PROVISIONING-CLI",
    cliSafe,
    cliSafe ? "The non-HTTP provisioning CLI reuses bind validation and keeps bind/revoke authority separate." : "The upload provisioning CLI contract or non-HTTP boundary is incomplete.",
    [paths.cli],
  ));

  const imageLines = [...compose.matchAll(/^\s*image:\s*([^\s#]+)\s*$/gm)].map((match) => match[1]);
  const pinnedImages = imageLines.length > 0 && imageLines.every(isDigestPinnedImage);
  const pinnedBuilder = /^\s*FROM\s+[^\s]+@sha256:[0-9a-f]{64}\s*$/m.test(dockerfile);
  const clamdResources = requiredTextFragments(compose, ['cpus: "0.5"', "memory: 2G", 'cpus: "2.0"', "memory: 4G"]).length === 0;
  const imagesSafe = pinnedImages && pinnedBuilder && clamdResources;
  checks.push(v2029Check(
    "V2-029-SECURITY-PINNED-IMAGES",
    imagesSafe,
    imagesSafe ? "Every V2-029 evidence image is digest-pinned and the clamd resource contract is present." : "Every evidence image and builder must be digest-pinned and clamd resources must match the bounded contract.",
    [paths.compose, paths.dockerfile],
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
  try {
    const evidence = JSON.parse(await readText(join(root, paths.evidence)));
    evidenceProblems = validateV2029EvidenceArtifact(evidence, paths.evidence);
  } catch (error) {
    evidenceProblems = [`evidence cannot be parsed: ${error.message}`];
  }
  checks.push(v2029Check(
    "V2-029-SECURITY-EVIDENCE-PRIVACY",
    evidenceProblems.length === 0,
    evidenceProblems.length === 0 ? "The synthetic upload verification record is bounded and scrubbed." : `Synthetic upload evidence is unsafe: ${evidenceProblems.join("; ")}.`,
    [paths.evidence],
  ));

  return checks;
}

export function validateV2029EvidenceArtifact(value, repoPath = "evidence") {
  const normalizedPath = String(repoPath).replaceAll("\\", "/");
  const problems = [];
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
    value.forEach((child, index) => collectV2029EvidenceProblems(child, `${path}[${index}]`, problems, { isSyntheticVerification }));
    return;
  }
  for (const [key, child] of Object.entries(value)) {
    const childPath = `${path}.${key}`;
    const isAllowedSyntheticField = isSyntheticVerification
      && (childPath.endsWith(".verification_record.sample_filename") || childPath.endsWith(".verification_record.content_sha256"));
    if ((key === "sample_filename" || key === "content_sha256") && !isAllowedSyntheticField) {
      problems.push(`${childPath} is only allowed in the synthetic verification_record`);
    }
    if (V2_029_FORBIDDEN_EVIDENCE_KEY_PATTERN.test(key)) {
      problems.push(`${childPath} uses a forbidden raw or identifying field`);
    }
    if (key === "final_state" && !V2_029_FINAL_STATES.has(child)) {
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

function functionCalls(content, functionName, requiredCall) {
  const start = content.indexOf(`func ${functionName}`);
  if (start < 0) return false;
  const nextFunction = content.indexOf("\nfunc ", start + 1);
  const body = content.slice(start, nextFunction < 0 ? content.length : nextFunction);
  const uncommentedBody = body.replace(/\/\*[\s\S]*?\*\//g, "").replace(/\/\/.*$/gm, "");
  return uncommentedBody.includes(`${requiredCall}(`);
}

function isDigestPinnedImage(image) {
  return /@sha256:[0-9a-f]{64}$/.test(image);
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
