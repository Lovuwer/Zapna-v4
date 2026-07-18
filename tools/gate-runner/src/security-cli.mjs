#!/usr/bin/env node
import { access, mkdir, readFile, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import { bindGateOutputToGitCommit } from "./git-evidence.mjs";
import { formatGateOutput, readJson } from "./lib.mjs";
import { APPROVED_SECURITY_SCANNERS, collectSpecSecurityChecks, runSecurityScannerChecks, validateSuppressionLedger } from "./security-gate.mjs";

const root = process.cwd();
const spec = (valueAfter("--spec") ?? "V2-001").toUpperCase();
const requiredFiles = [
  "security/scanner-policy.json",
  "security/osv-scanner.toml",
  "security/license-policy.json",
  "security/grype.yml",
  "security/sbom.yml",
  "security/artifact-scrubbers.yml",
  "security/suppressions/gitleaks.json",
  "security/suppressions/osv.json",
  "security/suppressions/pnpm-audit.json",
  "security/suppressions/license.json",
  "security/suppressions/grype.json",
  "docs/release/dependency-policy.schema.json",
  "docs/release/waiver.schema.json",
  "docs/release/spec-lint-allowlist.json",
  "docs/runbooks/security/secret-rotation.md",
  "docs/runbooks/security/dependency-vulnerability.md",
  "docs/runbooks/security/license-exception.md",
  "docs/runbooks/security/image-vulnerability.md",
  "docs/runbooks/release/sbom-generation.md",
];

const checks = [];
for (const file of requiredFiles) {
  const exists = await pathExists(join(root, file));
  checks.push({
    code: "V2-001-POLICY-SECURITY-CONFIG",
    status: exists ? "pass" : "fail",
    message: exists ? `${file} exists.` : `${file} is missing.`,
    owner: "Security",
    action: exists ? "No action required." : "Add the required security config or runbook.",
    paths: [file],
  });
}

for (const file of requiredFiles.filter((path) => path.startsWith("security/suppressions/"))) {
  const ledger = await readJson(join(root, file));
  checks.push(...validateSuppressionLedger(ledger, file));
}

const scannerPolicy = await readJson(join(root, "security/scanner-policy.json"));
const configuredScanners = scannerPolicy.scanners?.map((scanner) => scanner.id) ?? [];
const approvedScanners = APPROVED_SECURITY_SCANNERS.map((scanner) => scanner.id);
checks.push({
  code: "V2-001-POLICY-SECURITY-SCANNER",
  status: JSON.stringify(configuredScanners) === JSON.stringify(approvedScanners) ? "pass" : "fail",
  message:
    JSON.stringify(configuredScanners) === JSON.stringify(approvedScanners)
      ? "security/scanner-policy.json matches the approved V2-001 scanner set."
      : "security/scanner-policy.json does not match the approved V2-001 scanner set.",
  owner: "Security",
  action: "Keep scanner policy aligned with Security-approved V2-001 scanners.",
  paths: ["security/scanner-policy.json"],
});

const fixture = await readFile(join(root, "security/fixtures/pii-scrubbing/redacted-report.txt"), "utf8");
const hasRawFields = /customer_phone|merchant_pan|app_store_secret/i.test(fixture);
checks.push({
  code: "V2-001-POLICY-ARTIFACT-SCRUBBER",
  status: hasRawFields ? "fail" : "pass",
  message: hasRawFields ? "Redacted fixture contains disallowed raw fields." : "Redacted fixture omits disallowed raw fields.",
  owner: "Security",
  action: "Keep uploaded artifacts scrubbed before publication.",
  paths: ["security/fixtures/pii-scrubbing/redacted-report.txt"],
});

checks.push(...(await collectSpecSecurityChecks({ root, spec })));

checks.push(...(await runSecurityScannerChecks({ root })));

const scannerArtifacts = APPROVED_SECURITY_SCANNERS.map((scanner) => ({
  path: `artifacts/security/${scanner.report}`,
  privacy_classification: "confidential_security",
}));
const formatted = {
  ...formatGateOutput("repo:security", checks, {
    owner: "Security",
    failure_exit_code: 50,
    privacy_classification: "confidential_security",
    artifacts: scannerArtifacts,
  }),
  ...(spec === "V2-033" ? { spec_id: spec } : {}),
};
const output = spec === "V2-033"
  ? await bindGateOutputToGitCommit(formatted, root)
  : formatted;
await writeOutputIfRequested(output);
console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;

async function pathExists(path) {
  try {
    await access(path);
    return true;
  } catch {
    return false;
  }
}

function valueAfter(flag) {
	const index = process.argv.indexOf(flag);
	return index >= 0 ? process.argv[index + 1] : undefined;
}

async function writeOutputIfRequested(output) {
  const outPath = valueAfter("--out")
    ?? (spec === "V2-033"
      ? "docs/release/production-readiness/v2-033/evidence/security-gate.json"
      : undefined);
  if (!outPath) {
    return;
  }
  const fullPath = join(root, outPath);
  await mkdir(dirname(fullPath), { recursive: true });
  await writeFile(fullPath, `${JSON.stringify(output, null, 2)}\n`);
}
