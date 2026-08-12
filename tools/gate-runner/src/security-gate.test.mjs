import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { mkdir, mkdtemp, readFile, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { tmpdir } from "node:os";
import { test } from "node:test";

import {
  APPROVED_SECURITY_SCANNERS,
  collectSpecSecurityChecks,
  collectV2029SecurityChecks,
  PNPM_AUDIT_COMPATIBILITY,
  runSecurityScannerChecks,
  validateSuppressionLedger,
  validateV2029EvidenceArtifact,
  V2_029_SMOKE_SCENARIOS,
} from "./security-gate.mjs";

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

test("pnpm 11.4.0 is the exact audit-only compatibility runner and cannot mutate the workspace", async () => {
  const scanner = APPROVED_SECURITY_SCANNERS.find((candidate) => candidate.id === "pnpm-audit");
  const args = scanner.args({});
  const policy = JSON.parse(await readFile("security/scanner-policy.json", "utf8"));
  const policyScanner = policy.scanners.find((candidate) => candidate.id === "pnpm-audit");
  const packageManifest = JSON.parse(await readFile("package.json", "utf8"));
  const runtimeSource = await readFile("tools/gate-runner/src/security-gate.mjs", "utf8");
  const sourceSpec = await readFile("specs/V2-001-repo-infrastructure-phase-0-scaffold.md", "utf8");
  const plan = await readFile("docs/plans/V2-001-03-ci-security-branch-protection.md", "utf8");
  const runbook = await readFile("docs/runbooks/security/dependency-vulnerability.md", "utf8");
  const exactCommand = "corepack pnpm@11.4.0 --pm-on-fail=ignore audit --json";

  assert.deepEqual(PNPM_AUDIT_COMPATIBILITY, {
    version: "11.4.0",
    command: exactCommand,
    corepackArgs: ["pnpm@11.4.0", "--pm-on-fail=ignore", "audit", "--json"],
  });
  assert.deepEqual(args, process.platform === "win32"
    ? ["/d", "/s", "/c", exactCommand]
    : PNPM_AUDIT_COMPATIBILITY.corepackArgs);
  assert.equal(packageManifest.packageManager, "pnpm@10.12.1");
  assert.equal(policyScanner.version, "11.4.0");
  assert.equal(policyScanner.command, exactCommand);
  assert.equal(policy.scanners.filter((candidate) => candidate.command.includes("pnpm@11")).length, 1);
  assert.equal(runtimeSource.split("pnpm@11.4.0").length - 1, 1);
  assert.doesNotMatch(`${exactCommand} ${args.join(" ")}`, /--ignore-registry-errors|\b(?:install|add|update|upgrade|remove|unlink|link|import|rebuild|run|exec|dlx|deploy|publish|pack)\b/);
  for (const document of [sourceSpec, plan]) {
    assert.match(document, /pnpm\/pnpm#11265/);
    assert.match(document, /Platform\/SRE.*Security|Security.*Platform\/SRE/s);
    assert.match(document, /corepack pnpm@11\.4\.0 --pm-on-fail=ignore audit --json/);
    assert.match(document, /(?:must not use|or use) `--ignore-registry-errors`/);
  }
  assert.match(runbook, /corepack pnpm@11\.4\.0 --pm-on-fail=ignore audit --json/);
  assert.doesNotMatch(runbook, /`corepack pnpm audit --json`/);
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

test("V2-029 collector verifies the shared privacy/runtime, provisioning CLI, pinned stack, runbooks, and evidence", async () => {
  const checks = await collectV2029SecurityChecks({ root: process.cwd() });
  const byCode = new Map(checks.map((check) => [check.code, check]));

  for (const code of [
    "V2-029-SECURITY-CENTRAL-SCRUBBER",
    "V2-029-SECURITY-METRIC-RUNTIME",
    "V2-029-SECURITY-PROVISIONING-CLI",
    "V2-029-SECURITY-PINNED-IMAGES",
    "V2-029-CORE-RUNTIME-SOURCE-READABLE",
    "V2-029-SECURITY-OPERATIONS-DOCS",
    "V2-029-SECURITY-EVIDENCE-PRIVACY",
  ]) {
    assert.equal(byCode.get(code)?.status, "pass", `${code}: ${byCode.get(code)?.message}`);
  }
});

test("V2-029 privacy schema covers every retained smoke mode", async () => {
  const evidenceRoot = join(process.cwd(), "docs", "release", "production-readiness", "v2-029", "evidence");
  for (const mode of [
    "upload-provider-contract",
    "upload-scanner-outage",
    "upload-rollback",
    "upload-kms-outage",
    "upload-backup-restore",
    "upload-host-recovery",
  ]) {
    const path = join(evidenceRoot, `${mode}.fixture.json`);
    const evidence = JSON.parse(await readFile(path, "utf8"));
    assert.deepEqual(validateV2029EvidenceArtifact(evidence, `docs/release/production-readiness/v2-029/evidence/${mode}.fixture.json`), [], mode);
  }
});

test("V2-029 current smoke authority includes exact fresh provider and rollback scenarios", () => {
  assert.deepEqual(V2_029_SMOKE_SCENARIOS["upload-provider-contract"].slice(-4), [
    "fresh_csv_create_finalize_ready_source",
    "fresh_xlsx_create_finalize_ready_source",
    "fresh_guard_isolation",
    "fresh_idempotency_scope_isolation",
  ]);
  assert.deepEqual(V2_029_SMOKE_SCENARIOS["upload-rollback"].slice(3, 7), [
    "fresh_create_blocked",
    "fresh_finalize_blocked",
    "fresh_processing_blocked",
    "fresh_readiness_preserved",
  ]);
});

test("V2-029 spec dispatch is explicit and other specs do not inherit upload checks", async () => {
  const uploadChecks = await collectSpecSecurityChecks({ root: process.cwd(), spec: "v2-029" });
  const otherChecks = await collectSpecSecurityChecks({ root: process.cwd(), spec: "V2-026" });

  assert.equal(uploadChecks.some((check) => check.code === "V2-029-SECURITY-CENTRAL-SCRUBBER"), true);
  assert.deepEqual(otherChecks, []);

  const cli = await readFile("tools/gate-runner/src/security-cli.mjs", "utf8");
  assert.match(cli, /valueAfter\("--spec"\)/);
  assert.match(cli, /collectSpecSecurityChecks\(\{\s*root,\s*spec\s*\}\)/);
  assert.match(cli, /valueAfter\("--out"\)/);
  assert.match(cli, /writeOutputIfRequested\(output\)/);
  assert.match(cli, /spec === "V2-033"[\s\S]*spec_id: spec/);
  assert.match(cli, /V2-033"[\s\S]*docs\/release\/production-readiness\/v2-033\/evidence\/security-gate\.json/);
});

test("V2-029 collector blocks unpinned evidence images", async () => {
  const root = await createV2029SecurityFixture();
  await writeFile(join(root, "infra/v2-029-upload-evidence/compose.yaml"), "services:\n  clamd:\n    image: clamav/clamav:latest\n");

  const checks = await collectV2029SecurityChecks({ root });
  const digestCheck = checks.find((check) => check.code === "V2-029-SECURITY-PINNED-IMAGES");
  assert.equal(digestCheck?.status, "fail");
  assert.match(digestCheck?.message ?? "", /digest/i);
});

test("V2-029 collector requires runtime-readable Core source ownership", async () => {
  const root = await createV2029SecurityFixture();
  await writeFile(
    join(root, "infra/v2-029-upload-evidence/core.Dockerfile"),
    `FROM golang:1.26.4-bookworm@sha256:${"b".repeat(64)}\nCOPY services/core ./\n`,
  );

  const checks = await collectV2029SecurityChecks({ root });
  const sourceCheck = checks.find(
    (check) => check.code === "V2-029-CORE-RUNTIME-SOURCE-READABLE",
  );
  assert.equal(sourceCheck?.status, "fail");
  assert.match(sourceCheck?.message ?? "", /runtime user/i);
});

test("V2-029 collector accepts only the content-bound local SeaweedFS build exception", async () => {
  const root = await createV2029SecurityFixture();
  await mkdir(join(root, "infra/v2-029-upload-evidence/seaweed-patched"), { recursive: true });
  await writeFile(
    join(root, "infra/v2-029-upload-evidence/compose.yaml"),
    `services:\n  clamd:\n    image: clamav/clamav:1.4.5@sha256:${"a".repeat(64)}\n    deploy:\n      resources:\n        reservations:\n          cpus: "0.5"\n          memory: 2G\n        limits:\n          cpus: "2.0"\n          memory: 4G\n  seaweed:\n    image: zapna/seaweedfs:4.29-postpolicy-auth-v1\n    build:\n      context: ./seaweed-patched\n      dockerfile: Dockerfile\n  seaweed-bootstrap:\n    image: zapna/seaweedfs:4.29-postpolicy-auth-v1\n`,
  );
  for (const file of ["Dockerfile", "README.md", "postpolicy-prefix-auth.patch", "provenance.json"]) {
    await writeFile(
      join(root, "infra/v2-029-upload-evidence/seaweed-patched", file),
      await readFile(join(process.cwd(), "infra/v2-029-upload-evidence/seaweed-patched", file)),
    );
  }

  let checks = await collectV2029SecurityChecks({ root });
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-PINNED-IMAGES")?.status, "pass");

  await writeFile(
    join(root, "infra/v2-029-upload-evidence/seaweed-patched/postpolicy-prefix-auth.patch"),
    "tampered patch\n",
  );
  checks = await collectV2029SecurityChecks({ root });
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-PINNED-IMAGES")?.status, "fail");

  const patchDirectory = join(root, "infra/v2-029-upload-evidence/seaweed-patched");
  const originalPatch = await readFile(join(process.cwd(), "infra/v2-029-upload-evidence/seaweed-patched/postpolicy-prefix-auth.patch"), "utf8");
  const originalDockerfile = await readFile(join(process.cwd(), "infra/v2-029-upload-evidence/seaweed-patched/Dockerfile"), "utf8");
  const provenance = JSON.parse(await readFile(join(process.cwd(), "infra/v2-029-upload-evidence/seaweed-patched/provenance.json"), "utf8"));
  const replacementCommit = "f".repeat(40);
  const replacementArchiveSHA256 = "e".repeat(64);
  const replacementBuilder = `golang:1.25.9-bookworm@sha256:${"d".repeat(64)}`;
  const replacementRuntime = `chrislusf/seaweedfs:4.29@sha256:${"c".repeat(64)}`;
  const coordinatedPatch = `${originalPatch}\n# coordinated authority drift\n`;
  const coordinatedPatchSHA256 = createHash("sha256").update(coordinatedPatch).digest("hex");
  const coordinatedDockerfile = originalDockerfile
    .replaceAll(provenance.source_commit, replacementCommit)
    .replaceAll(provenance.source_archive_sha256, replacementArchiveSHA256)
    .replaceAll(provenance.patch_sha256, coordinatedPatchSHA256)
    .replaceAll(provenance.builder_image, replacementBuilder)
    .replaceAll(provenance.runtime_base_image, replacementRuntime);
  Object.assign(provenance, {
    source_commit: replacementCommit,
    source_archive_url: `https://codeload.github.com/seaweedfs/seaweedfs/tar.gz/${replacementCommit}`,
    source_archive_sha256: replacementArchiveSHA256,
    builder_image: replacementBuilder,
    runtime_base_image: replacementRuntime,
    patch_sha256: coordinatedPatchSHA256,
    dockerfile_sha256: createHash("sha256").update(coordinatedDockerfile).digest("hex"),
  });
  await writeFile(join(patchDirectory, "postpolicy-prefix-auth.patch"), coordinatedPatch);
  await writeFile(join(patchDirectory, "Dockerfile"), coordinatedDockerfile);
  await writeFile(join(patchDirectory, "provenance.json"), `${JSON.stringify(provenance, null, 2)}\n`);

  checks = await collectV2029SecurityChecks({ root });
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-PINNED-IMAGES")?.status, "fail");
});

test("V2-029 collector does not accept a commented-out central metric validator", async () => {
  const root = await createV2029SecurityFixture();
  await writeFile(
    join(root, "services/core/internal/observability/storefront_runtime.go"),
    `var uploadMetricKinds, uploadMetricStates, uploadMetricResults, uploadMetricProblemCodes, uploadMetricEnvironments int\nfunc RecordUploadMetric() { // safeUploadMetricLabels()\n}\nfunc RecordUploadGauge() { /* safeUploadMetricLabels() */ }`,
  );

  const checks = await collectV2029SecurityChecks({ root });
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-METRIC-RUNTIME")?.status, "fail");
});

test("V2-029 collector rejects no-op scrubber and metric stubs containing only expected names", async () => {
  const root = await createV2029SecurityFixture();
  await writeFile(
    join(root, "services/core/internal/observability/logging.go"),
    `var uploadSensitiveKeyPattern, uploadSensitiveValuePattern int\nfunc ValidateUploadTelemetryFields(fields map[string]string) error { return nil }\nfunc ScrubUploadLogFields(fields map[string]string) map[string]string { return fields }`,
  );
  await writeFile(
    join(root, "services/core/internal/observability/storefront_runtime.go"),
    `var uploadMetricKinds, uploadMetricStates, uploadMetricResults, uploadMetricProblemCodes, uploadMetricEnvironments int\nfunc RecordUploadMetric() { safeUploadMetricLabels() }\nfunc RecordUploadGauge() { safeUploadMetricLabels() }\nfunc safeUploadMetricLabels() {}`,
  );

  const checks = await collectV2029SecurityChecks({ root });
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-CENTRAL-SCRUBBER")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-METRIC-RUNTIME")?.status, "fail");
});

test("V2-029 collector rejects provisioning CLI output sourced from secrets or identifiers", async () => {
  for (const unsafeWrite of [
    'fmt.Fprintf(stdout, "AWS_SECRET_ACCESS_KEY=%s\\n", lookup("AWS_SECRET_ACCESS_KEY"))',
    'fmt.Fprintf(stderr, "token=%s\\n", "eyJhbGciOiJIUzI1NiJ9.aaaaaaaaaaaa.bbbbbbbbbbbb")',
    'fmt.Fprintf(stdout, "otp=%s\\n", "123456")',
    'fmt.Fprintf(stdout, "actor=%s\\n", actorID)',
    'io.WriteString(stdout, "550e8400-e29b-41d4-a716-446655440000")',
  ]) {
    const root = await createV2029SecurityFixture();
    const cliPath = join(root, "services/core/cmd/upload-access-provision/main.go");
    await writeFile(cliPath, `${await readFile(cliPath, "utf8")}\n${unsafeWrite}\n`);

    const checks = await collectV2029SecurityChecks({ root });
    assert.equal(
      checks.find((check) => check.code === "V2-029-SECURITY-PROVISIONING-CLI")?.status,
      "fail",
      unsafeWrite,
    );
  }
});

test("V2-029 collector reports missing contract files as failed checks instead of crashing", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-029-security-missing-"));
  const checks = await collectV2029SecurityChecks({ root });

  assert.equal(checks.some((check) => check.status === "fail"), true);
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-CENTRAL-SCRUBBER")?.status, "fail");
  assert.equal(checks.find((check) => check.code === "V2-029-SECURITY-OPERATIONS-DOCS")?.status, "fail");
});

test("V2-029 bounded synthetic verification record is the only filename and content hash exception", () => {
  const path = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";
  const artifact = v2029SyntheticVerification();

  assert.deepEqual(validateV2029EvidenceArtifact(artifact, path), []);

  const misplaced = structuredClone(artifact);
  misplaced.sample_filename = misplaced.verification_record.sample_filename;
  delete misplaced.verification_record.sample_filename;
  assert.match(validateV2029EvidenceArtifact(misplaced, path).join("\n"), /sample_filename.*verification_record/i);

  const misplacedState = structuredClone(artifact);
  misplacedState.scenarios[0].final_state = "failed_validation";
  assert.match(validateV2029EvidenceArtifact(misplacedState, path).join("\n"), /final_state.*only allowed/i);

  assert.match(
    validateV2029EvidenceArtifact(artifact, "docs/release/production-readiness/v2-029/evidence/other.json").join("\n"),
    /only allowed in/i,
  );
});

test("V2-029 verification evidence rejects malformed, real-looking, and high-cardinality hashes", () => {
  const path = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";

  for (const [label, mutate] of [
    ["path filename", (value) => { value.verification_record.sample_filename = "../synthetic-stock.csv"; }],
    ["real-looking filename", (value) => { value.verification_record.sample_filename = "joel-stock.csv"; }],
    ["uppercase hash", (value) => { value.verification_record.content_sha256 = "A".repeat(64); }],
    ["malformed hash", (value) => { value.verification_record.content_sha256 = "a".repeat(63); }],
    ["real-looking hash", (value) => { value.verification_record.content_sha256 = "0123456789abcdef".repeat(4); }],
    ["high-cardinality hash", (value) => { value.trace_hash = "b".repeat(64); }],
  ]) {
    const artifact = v2029SyntheticVerification();
    mutate(artifact);
    assert.notDeepEqual(validateV2029EvidenceArtifact(artifact, path), [], label);
  }
});

test("V2-029 verification evidence rejects raw upload, provider, identity, scanner, and customer data", () => {
  const path = "docs/release/production-readiness/v2-029/evidence/upload-provider-contract.fixture.json";
  const cases = [
    { storage_reference: "sealed-envelope" },
    { signed_url: "https://bucket.example/object?X-Amz-Signature=secret" },
    { policy_fields: { key: "raw" } },
    { aws_access_key_id: `AKIA${"ABCDEFGHIJKLMNOP"}` },
    { sheet_rows: [["customer@zapna.example"]] },
    { scanner_reply: "stream: Eicar-Test-Signature FOUND" },
    { threat_name: "Eicar-Test-Signature" },
    { exif: { GPSLatitude: "12.34" } },
    { actor_id: "actor-real" },
    { session_id: "session-real" },
    { upload_id: "upload-real" },
    { customer_phone: "+919876543210" },
    { rows: [["ordinary product row"]] },
    { provider_payload: "opaque provider response" },
    { engine_version: "1.4.5/12345" },
    { access_token: "secret-value" },
    { customer_name: "Real Customer" },
    { actor_hash: "actor:sha256:deadbeef" },
    { response_body: "raw body" },
    { original_filename: "customer-stock.xlsx" },
    { s3_uri: "s3://private-bucket/raw-object" },
    { detail: "eyJhbGciOiJIUzI1NiJ9.aaaaaaaaaaaa.bbbbbbbbbbbb" },
    { detail: "otp=123456" },
    { detail: "550e8400-e29b-41d4-a716-446655440000" },
    { data: [["sku", "customer row"]] },
  ];

  for (const value of cases) {
    assert.notDeepEqual(validateV2029EvidenceArtifact(value, path), [], JSON.stringify(value));
  }
});

test("V2-029 collector recursively scans every evidence JSON file", async () => {
  const root = await createV2029SecurityFixture();
  const unsafePath = "docs/release/production-readiness/v2-029/evidence/nested/provider-export.json";
  await mkdir(join(root, unsafePath, ".."), { recursive: true });
  await writeFile(join(root, unsafePath), JSON.stringify({ original_filename: "real-stock.xlsx", s3_uri: "s3://private/raw" }));

  const checks = await collectV2029SecurityChecks({ root });
  const privacy = checks.find((check) => check.code === "V2-029-SECURITY-EVIDENCE-PRIVACY");
  assert.equal(privacy?.status, "fail");
  assert.equal(privacy?.paths.includes(unsafePath), true);
  assert.match(privacy?.message ?? "", /original_filename|s3_uri/i);
});

test("V2-029 collector scans supported non-JSON evidence and rejects unsupported formats", async () => {
  const root = await createV2029SecurityFixture();
  const unsafeLog = "docs/release/production-readiness/v2-029/evidence/nested/provider-export.log";
  const unsupported = "docs/release/production-readiness/v2-029/evidence/nested/provider-export.bin";
  await mkdir(join(root, unsafeLog, ".."), { recursive: true });
  await writeFile(join(root, unsafeLog), `provider_reply=${"ClamAV raw reply"}\nAWS_SECRET_ACCESS_KEY=${"synthetic-secret"}\n`);
  await writeFile(join(root, unsupported), "bounded-looking content");

  const checks = await collectV2029SecurityChecks({ root });
  const privacy = checks.find((check) => check.code === "V2-029-SECURITY-EVIDENCE-PRIVACY");
  assert.equal(privacy?.status, "fail");
  assert.equal(privacy?.paths.includes(unsafeLog), true);
  assert.equal(privacy?.paths.includes(unsupported), true);
  assert.match(privacy?.message ?? "", /provider_reply|unsupported evidence format/i);
});

test("V2-029 collector rejects duplicate JSON keys before semantic parsing", async () => {
  const root = await createV2029SecurityFixture();
  const duplicatePath = "docs/release/production-readiness/v2-029/evidence/nested/duplicate.json";
  await mkdir(join(root, duplicatePath, ".."), { recursive: true });
  await writeFile(
    join(root, duplicatePath),
    `{"provider_reply":"${"raw scanner reply"}","provider_reply":"safe","nested":{"result":"pass","result":"pass"}}`,
  );

  const checks = await collectV2029SecurityChecks({ root });
  const privacy = checks.find((check) => check.code === "V2-029-SECURITY-EVIDENCE-PRIVACY");
  assert.equal(privacy?.status, "fail");
  assert.equal(privacy?.paths.includes(duplicatePath), true);
  assert.match(privacy?.message ?? "", /duplicate JSON key.*provider_reply|duplicate JSON key.*result/i);
});

test("V2-029 evidence rejects raw digests and additional provider or operator identity fields", () => {
  const path = "docs/release/production-readiness/v2-029/evidence/provider.json";
  for (const value of [
    { digest: "YWJjZGVmZ2hpamtsbW5vcHFyc3R1dnd4eXphYmNkZWZnaGk=" },
    { md5: "d41d8cd98f00b204e9800998ecf8427e" },
    { operator_name: "Real Operator" },
    { aadhaar: "1234 5678 9012" },
    { provider_reply: "opaque raw reply" },
    { clamd_reply: "raw version reply" },
  ]) {
    assert.notDeepEqual(validateV2029EvidenceArtifact(value, path), [], JSON.stringify(value));
  }
});

test("V2-029 Gitleaks exceptions are exact historical hostile-fixture fingerprints", async () => {
  const ignore = await readFile(".gitleaksignore", "utf8");
  const fingerprints = [
    "50e15a9cf753a40b24e64fa6fe63adbed573d49e:tools/gate-runner/src/security-gate.test.mjs:aws-access-token:212",
    "f8e9f55759e0b4883dae699b78bda921ebfb1250:services/core/internal/testsupport/providerfixture/fixture_test.go:generic-api-key:56",
    "14dc376e11311e3fb5fff177aa07dca032814a83:services/core/cmd/core/upload_variant_origin_runtime_test.go:generic-api-key:86",
  ];
  const activeLines = ignore.split(/\r?\n/).map((line) => line.trim()).filter((line) => line && !line.startsWith("#"));

  for (const fingerprint of fingerprints) {
    assert.equal(activeLines.filter((line) => line === fingerprint).length, 1, fingerprint);
  }
  assert.match(ignore, /V2-029.*synthetic.*hostile.*fixture/i);
  assert.match(ignore, /V2-029.*hostile.*endpoint.*fixture/i);
});

test("V2-029 closed schemas accept the synthetic record and all six smoke modes", () => {
  const syntheticPath = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";
  assert.deepEqual(validateV2029EvidenceArtifact(v2029SyntheticVerification(), syntheticPath), []);

  for (const mode of Object.keys(V2_029_SMOKE_SCENARIOS)) {
    const path = `docs/release/production-readiness/v2-029/evidence/${mode}.fixture.json`;
    assert.deepEqual(validateV2029EvidenceArtifact(v2029UploadSmokeEvidence(mode), path), [], mode);
  }
});

test("V2-029 closed schemas reject missing required fields and off-path synthetic records", () => {
  const evidenceRoot = "docs/release/production-readiness/v2-029/evidence";
  const missingUploadFields = validateV2029EvidenceArtifact(
    { schema_version: "v2-029.upload-smoke.v1", mode: "upload-rollback" },
    `${evidenceRoot}/upload-rollback.fixture.json`,
  ).join("\n");
  assert.match(missingUploadFields, /missing required key spec_id/i);
  assert.match(missingUploadFields, /missing required key scenarios/i);

  const missingProductionFields = validateV2029EvidenceArtifact(
    { schema_version: "production-smoke-result.v1", mode: "upload-rollback" },
    `${evidenceRoot}/upload-rollback.v2-029-staging-candidate-001.json`,
  ).join("\n");
  assert.match(missingProductionFields, /missing required key request_id/i);
  assert.match(missingProductionFields, /missing required key checks/i);

  assert.match(
    validateV2029EvidenceArtifact({}, `${evidenceRoot}/staging/upload-rollback-1.json`).join("\n"),
    /missing required key result/i,
  );
  assert.match(
    validateV2029EvidenceArtifact({}, `${evidenceRoot}/synthetic-upload-verification.fixture.json`).join("\n"),
    /missing required key schema_version/i,
  );
  assert.match(
    validateV2029EvidenceArtifact(
      { schema_version: "v2-029.synthetic-verification.v1", synthetic: true },
      `${evidenceRoot}/off-path.json`,
    ).join("\n"),
    /unknown V2-029 evidence JSON shape/i,
  );
});

test("V2-029 scenario arrays require exact contract membership, cardinality, and order", () => {
  const mode = "upload-rollback";
  const path = `docs/release/production-readiness/v2-029/evidence/${mode}.fixture.json`;
  const missing = v2029UploadSmokeEvidence(mode);
  missing.scenarios.pop();
  assert.match(validateV2029EvidenceArtifact(missing, path).join("\n"), /scenarios must exactly match/i);

  const reordered = v2029UploadSmokeEvidence(mode);
  [reordered.scenarios[0], reordered.scenarios[1]] = [reordered.scenarios[1], reordered.scenarios[0]];
  assert.match(validateV2029EvidenceArtifact(reordered, path).join("\n"), /scenarios must exactly match/i);

  const duplicate = v2029UploadSmokeEvidence(mode);
  duplicate.scenarios[1] = { ...duplicate.scenarios[0] };
  assert.match(validateV2029EvidenceArtifact(duplicate, path).join("\n"), /scenarios must exactly match/i);

  const unknown = v2029UploadSmokeEvidence(mode);
  unknown.scenarios[3].scenario = "unknown";
  assert.match(validateV2029EvidenceArtifact(unknown, path).join("\n"), /scenarios must exactly match/i);

  const legacyShapeOutsideHistoricalFixture = v2029UploadSmokeEvidence("upload-provider-contract");
  legacyShapeOutsideHistoricalFixture.scenarios.splice(-4);
  assert.match(
    validateV2029EvidenceArtifact(
      legacyShapeOutsideHistoricalFixture,
      "docs/release/production-readiness/v2-029/evidence/upload-provider-contract.fixture.json",
    ).join("\n"),
    /scenarios must exactly match/i,
  );

  const duplicateSynthetic = v2029SyntheticVerification();
  duplicateSynthetic.scenarios[1] = { ...duplicateSynthetic.scenarios[0] };
  assert.match(
    validateV2029EvidenceArtifact(
      duplicateSynthetic,
      "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json",
    ).join("\n"),
    /scenarios must exactly match/i,
  );
});

test("V2-029 closed schemas reject unknown aliases at every object depth", () => {
  const syntheticPath = "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json";
  for (const alias of ["beneficiary_name", "tax_reference", "antivirus_response", "source_location"]) {
    const rootAlias = v2029SyntheticVerification();
    rootAlias[alias] = "opaque";
    assert.match(validateV2029EvidenceArtifact(rootAlias, syntheticPath).join("\n"), new RegExp(`unknown key.*${alias}`, "i"));

    const nestedAlias = v2029SyntheticVerification();
    nestedAlias.verification_record[alias] = "opaque";
    assert.match(validateV2029EvidenceArtifact(nestedAlias, syntheticPath).join("\n"), new RegExp(`unknown key.*${alias}`, "i"));
  }
});

test("V2-029 smoke schemas reject unknown top-level and nested scenario keys", () => {
  const mode = "upload-provider-contract";
  const path = `docs/release/production-readiness/v2-029/evidence/${mode}.fixture.json`;
  const fixture = v2029UploadSmokeEvidence(mode);
  fixture.beneficiary_name = "opaque";
  fixture.scenarios = [{
    scenario: "presigned_post_finalize",
    result: "passed",
    artifact: "docs/release/production-readiness/v2-029/evidence/staging/upload-provider-contract-1.json",
    details: { source_location: "opaque" },
  }];

  const problems = validateV2029EvidenceArtifact(fixture, path).join("\n");
  assert.match(problems, /unknown key.*beneficiary_name/i);
  assert.match(problems, /unknown key.*details/i);
});

test("V2-029 production smoke result and operational proof use closed recursive schemas", () => {
  const outputPath = "docs/release/production-readiness/v2-029/evidence/upload-rollback.v2-029-staging-candidate-001.json";
  const output = {
    schema_version: "production-smoke-result.v1",
    spec_id: "V2-029",
    window: "v2-029-staging-candidate-001",
    environment: "staging",
    mode: "upload-rollback",
    actor_role: "role:sre_oncall",
    request_id: "req_v2_029_rollback_001",
    result: "passed",
    checked_at: "2026-07-13T00:00:00.000Z",
    artifact_path: outputPath,
    artifacts: [outputPath],
    checks: v2029ProductionSmokeChecks("upload-rollback"),
  };
  assert.deepEqual(validateV2029EvidenceArtifact(output, outputPath), []);

  output.checks[0].antivirus_response = "opaque";
  assert.match(validateV2029EvidenceArtifact(output, outputPath).join("\n"), /unknown key.*antivirus_response/i);

  const proofPath = "docs/release/production-readiness/v2-029/evidence/staging/upload-rollback-1.json";
  assert.deepEqual(validateV2029EvidenceArtifact({ result: "passed", scrubbed: true }, proofPath), []);
  assert.match(validateV2029EvidenceArtifact({ result: "passed", scrubbed: true, source_location: "opaque" }, proofPath).join("\n"), /unknown key.*source_location/i);
});

function v2029SyntheticVerification() {
  return {
    schema_version: "v2-029.synthetic-verification.v1",
    spec_id: "V2-029",
    synthetic: true,
    verification_record: {
      sample_filename: "synthetic-stock.csv",
      content_sha256: "a".repeat(64),
      final_state: "failed_validation",
    },
    scenarios: [
      { scenario: "bad_checksum", result: "rejected", problem_code: "upload.checksum_mismatch" },
      { scenario: "oversized_type", result: "rejected", problem_code: "upload.size_limit_exceeded" },
      { scenario: "unsupported_type", result: "rejected", problem_code: "upload.content_type_not_allowed" },
      { scenario: "scan_pending", result: "not_ready", problem_code: "upload.scan_pending" },
      { scenario: "quarantine", result: "not_ready", problem_code: "upload.quarantined" },
      { scenario: "wrong_scope", result: "hidden", problem_code: "object.not_found" },
      { scenario: "metadata_stripping", result: "passed", problem_code: "none" },
      { scenario: "no_storage_leak", result: "passed", problem_code: "none" },
    ],
  };
}

function v2029UploadSmokeEvidence(mode) {
  return {
    schema_version: "v2-029.upload-smoke.v1",
    spec_id: "V2-029",
    mode,
    window: "local-synthetic-v2-029",
    environment: "local",
    actor_role: "role:test_harness",
    evidence_source: "local_synthetic_fixture",
    execution_id: `synthetic-${mode}`,
    captured_at: "2026-07-13T00:00:00.000Z",
    synthetic: true,
    scrubbed: true,
    scenarios: V2_029_SMOKE_SCENARIOS[mode].map((scenario) => ({
      scenario,
      result: "not_run",
      artifact: "unavailable",
    })),
  };
}

function v2029ProductionSmokeChecks(mode) {
  const check = (code) => ({
    code,
    status: "pass",
    message: "passed",
    owner: "Platform/SRE",
    action: "none",
    paths: ["scripts/launch/smoke.ts"],
  });
  return [
    check("V2-029-SMOKE-MODE"),
    check("V2-029-SMOKE-FIXTURE"),
    check("V2-029-SMOKE-STAGING-PROVENANCE"),
    check("V2-029-SMOKE-PRIVACY"),
    ...V2_029_SMOKE_SCENARIOS[mode].map(() => check("V2-029-SMOKE-SCENARIO")),
  ];
}

async function createV2029SecurityFixture() {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-029-security-"));
  const files = {
    "services/core/internal/observability/logging.go": `var uploadTelemetryFields map[string]struct{}\nvar uploadSensitiveKeyPattern, uploadSensitiveValuePattern matcher\nfunc ValidateUploadTelemetryFields(fields map[string]string) error {\n  if len(fields) == 0 { return errors.New("required") }\n  for key, value := range fields {\n    if _, allowed := uploadTelemetryFields[key]; !allowed || uploadSensitiveKeyPattern.MatchString(key) { return fmt.Errorf("forbidden") }\n    if ContainsUnsafeTelemetryValue(value) || uploadSensitiveValuePattern.MatchString(value) || !uploadTelemetryFieldValueAllowed(key, value) { return fmt.Errorf("unsafe") }\n  }\n  if _, ok := fields["event_name"]; !ok { return errors.New("event required") }\n  return nil\n}\nfunc ScrubUploadLogFields(fields map[string]string) map[string]string {\n  scrubbed := make(map[string]string, len(fields))\n  for key, value := range fields {\n    if _, allowed := uploadTelemetryFields[key]; !allowed || uploadSensitiveKeyPattern.MatchString(key) || ContainsUnsafeTelemetryValue(value) || uploadSensitiveValuePattern.MatchString(value) || !uploadTelemetryFieldValueAllowed(key, value) { scrubbed[key] = "[redacted_upload_data]"; continue }\n    scrubbed[key] = strings.TrimSpace(value)\n  }\n  return scrubbed\n}\nfunc uploadTelemetryFieldValueAllowed(key, value string) bool { switch key { case "event_name", "kind", "state", "result", "problem_code", "env": return value != ""; default: return false } }`,
    "services/core/internal/observability/storefront_runtime.go": `var uploadMetricEnvironments = setOf("test")\nvar uploadMetricKinds = setOf("stock_sheet")\nvar uploadMetricResults = setOf("accepted")\nvar uploadMetricStates = setOf("ready")\nvar uploadMetricProblemCodes = setOf("none")\nfunc RecordUploadMetric(name string, labels map[string]string) error {\n  descriptor, ok := requiredMetricDescriptor(name); if !ok { return fmt.Errorf("unknown") }; if descriptor.Type != "counter" { return fmt.Errorf("type") }\n  safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels); if err != nil { return err }\n  counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil); counter.mu.Lock(); counter.count++; counter.mu.Unlock()\n  return recordStorefrontOTelCounter(name, descriptor, safeLabels)\n}\nfunc RecordUploadGauge(name string, labels map[string]string, value float64) error {\n  descriptor, ok := requiredMetricDescriptor(name); if !ok { return fmt.Errorf("unknown") }; if descriptor.Type != "gauge" || value < 0 { return fmt.Errorf("type") }\n  safeLabels, values, err := safeUploadMetricLabels(name, descriptor, labels); if err != nil { return err }\n  counter := storefrontMetricCounterFor(name, descriptor.Type, descriptor.Labels, values, nil); counter.mu.Lock(); counter.sum = value; counter.mu.Unlock()\n  return recordStorefrontOTelGauge(name, descriptor, safeLabels, value)\n}\nfunc safeUploadMetricLabels(name string, descriptor MetricDescriptor, labels map[string]string) (map[string]string, []string, error) {\n  for key, value := range labels { if _, forbidden := forbiddenMetricLabels[key]; forbidden || !slices.Contains(descriptor.Labels, key) || ContainsUnsafeTelemetryValue(value) { return nil, nil, fmt.Errorf("unsafe") } }\n  for _, label := range descriptor.Labels { if !uploadMetricLabelValueAllowed(label, labels[label]) { return nil, nil, fmt.Errorf("unbounded") } }\n  return labels, nil, nil\n}`,
    "services/core/cmd/upload-access-provision/main.go": `const bindOperationIdentity = "CLI upload-access-provision bind"\nfunc runCLI(stdout, stderr io.Writer, lookup func(string) string, store Store) int {\n  correlationID := uuid.NewString()\n  fail := func() int { _, _ = fmt.Fprintf(stderr, "failure correlation_id=%s\\n", correlationID); return 1 }\n  flags.SetOutput(io.Discard)\n  actorID := lookup("ZAPNA_UPLOAD_ACCESS_OPERATOR_ACTOR_ID"); if actorID == "" { return fail() }\n  store.ValidateBind(); store.Bind(); store.Revoke()\n  _, _ = fmt.Fprintf(stdout, "success correlation_id=%s\\n", correlationID)\n  return 0\n}`,
    "infra/v2-029-upload-evidence/compose.yaml": `services:\n  clamd:\n    image: clamav/clamav:1.4.5@sha256:${"a".repeat(64)}\n    deploy:\n      resources:\n        reservations:\n          cpus: "0.5"\n          memory: 2G\n        limits:\n          cpus: "2.0"\n          memory: 4G\n`,
    "infra/v2-029-upload-evidence/core.Dockerfile": `FROM golang:1.26.4-bookworm@sha256:${"b".repeat(64)}\nCOPY --chown=1000:1000 services/core ./\n`,
    "docs/release/production-readiness/v2-029/self-hosted-s3-provisioning.md": "private versioned path-style SSE-KMS OpenBao mounted service identity lifecycle rotation monitoring backup restore fail closed",
    "docs/release/production-readiness/v2-029/clamd-provisioning.md": "digest-pinned network-isolated StreamMaxLength MaxScanSize MaxFileSize MaxRecursion MaxFiles AlertExceedsMax 24 hours fail closed",
    "docs/release/production-readiness/v2-029/capability-provisioning.md": "least privilege v2_029_upload_support_case_bind CLI upload-access-provision bind dry run revoke",
    "docs/release/production-readiness/v2-029/guard-provisioning.md": "uploads.stock_sheet.enabled uploads.fresh_produce_sheet.enabled uploads.product_image.enabled uploads.scan.enforce uploads.product_image.public_variants.enabled uploads.emergency_pause",
    "docs/release/production-readiness/v2-029/rollback-drill.md": "rollback create finalize readiness quarantine audit idempotency recovery scrub",
    "ops/runbooks/v2-029-upload-incident.md": "emergency pause scanner outage stale signatures storage failure worker recovery fail closed",
    "scripts/v2-029/upload-rc-stack.ts": "pg_advisory_xact_lock v2-029:upload-guard: uploads.product_image.public_variants.enabled FROM guard_lock",
    "docs/release/production-readiness/v2-029/evidence/synthetic-upload-verification.fixture.json": JSON.stringify(v2029SyntheticVerification()),
  };
  for (const [path, content] of Object.entries(files)) {
    await mkdir(join(root, path, ".."), { recursive: true });
    await writeFile(join(root, path), content);
  }
  return root;
}
