import assert from "node:assert/strict";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { test } from "node:test";

import { APPROVED_SECURITY_SCANNERS, runSecurityScannerChecks, validateSuppressionLedger } from "./security-gate.mjs";

test("approved scanner policy matches the Security-approved V2-001 scanner set", () => {
  assert.deepEqual(
    APPROVED_SECURITY_SCANNERS.map((scanner) => scanner.id),
    ["gitleaks", "osv-scanner", "pnpm-audit", "license-policy", "syft", "grype", "gosec", "actionlint", "zizmor"],
  );
  assert.equal(APPROVED_SECURITY_SCANNERS.some((scanner) => scanner.id === "cosign"), false);
});

test("checked-in scanner policy JSON matches runtime scanner order", async () => {
	const policy = JSON.parse(await readFile("security/scanner-policy.json", "utf8"));
	assert.deepEqual(
		policy.scanners.map((scanner) => scanner.id),
		APPROVED_SECURITY_SCANNERS.map((scanner) => scanner.id),
	);
});

test("syft scanner excludes generated dependency and security artifact directories", () => {
	const syft = APPROVED_SECURITY_SCANNERS.find((scanner) => scanner.id === "syft");
	const args = syft.args({ root: "C:/repo", reportPath: "C:/repo/artifacts/security/syft.cyclonedx.json" });

	for (const ignored of [".git", "node_modules", ".pnpm-store", "artifacts", ".tmp-tests"]) {
		assert(args.includes("--exclude"), "syft command must use explicit exclusions");
		assert(args.includes(`./${ignored}`), `syft command must exclude ./${ignored}`);
	}
});

test("scanner failures are blocking and not report-only", async () => {
	const root = await mkdtemp(join(tmpdir(), "zapna-security-gate-fail-"));
	await mkdir(join(root, "security"), { recursive: true });

  const checks = await runSecurityScannerChecks({
    root,
    runCommand: async ({ scanner }) => ({
      scanner,
      exitCode: scanner === "license-policy" ? 0 : 127,
      stdout: "",
      stderr: `${scanner} is not installed`,
    }),
  });

  const failed = checks.filter((check) => check.status === "fail");
  assert.equal(failed.length, 8);
  assert.equal(failed.every((check) => "report_only" in check === false), true);
  assert.equal(failed.some((check) => check.message.includes("gitleaks")), true);
  assert.equal(failed.some((check) => check.message.includes("zizmor")), true);
});

test("suppression validation blocks incomplete suppression records", () => {
  const checks = validateSuppressionLedger(
    {
      schema_version: "security-suppressions.v1",
      scanner: "gitleaks",
      suppressions: [{ scanner: "gitleaks", finding_id: "G101", expires_at: "2027-01-01T00:00:00Z" }],
    },
    "security/suppressions/gitleaks.json",
    Date.parse("2026-06-28T00:00:00Z"),
  );

  assert.equal(checks.some((check) => check.status === "fail"), true);
  assert.equal(checks.some((check) => check.message.includes("artifact_or_package")), true);
  assert.equal(checks.some((check) => check.message.includes("approver")), true);
});

test("suppression validation accepts empty ledgers", () => {
  const checks = validateSuppressionLedger(
    {
      schema_version: "security-suppressions.v1",
      scanner: "gitleaks",
      suppressions: [],
    },
    "security/suppressions/gitleaks.json",
    Date.parse("2026-06-28T00:00:00Z"),
  );

  assert.equal(checks.length, 1);
  assert.equal(checks[0].status, "pass");
});

test("successful scanner execution records evidence artifacts", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-security-gate-pass-"));
  await mkdir(join(root, ".github", "workflows"), { recursive: true });
  await mkdir(join(root, "services", "core"), { recursive: true });
  await writeFile(join(root, "pnpm-lock.yaml"), "lockfileVersion: '9.0'\n");
  await writeFile(join(root, ".github", "workflows", "baseline.yml"), "name: baseline\n");

  const checks = await runSecurityScannerChecks({
    root,
    runCommand: async ({ scanner, reportPath }) => {
      await writeFile(reportPath, JSON.stringify({ scanner, ok: true }));
      return { scanner, exitCode: 0, stdout: "ok", stderr: "" };
    },
  });

  assert.equal(checks.length, APPROVED_SECURITY_SCANNERS.length);
  assert.equal(checks.every((check) => check.status === "pass"), true);
  assert.equal(checks.every((check) => check.paths?.some((path) => path.startsWith("artifacts/security/"))), true);
});
