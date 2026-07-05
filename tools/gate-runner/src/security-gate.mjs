import { spawn } from "node:child_process";
import { access, mkdir, readdir, readFile, rm, stat, writeFile } from "node:fs/promises";
import { join, relative } from "node:path";

const ARTIFACT_ROOT = "artifacts/security";
const DEFAULT_TIMEOUT_MS = 10 * 60 * 1000;
const SECURITY_PATH_IGNORES = new Set([".git", "node_modules", ".pnpm-store", ".tmp-tests", "artifacts"]);
const SYFT_SCAN_EXCLUDES = [".git", "node_modules", ".pnpm-store", "artifacts", ".tmp-tests"];
const SUPPRESSION_REQUIRED_FIELDS = ["scanner", "finding_id", "owner", "reason", "compensating_control", "expires_at", "issue_link", "approver"];
const UTC_TIMESTAMP_PATTERN = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{3})?Z$/;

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
