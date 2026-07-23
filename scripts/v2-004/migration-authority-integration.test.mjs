import assert from "node:assert/strict";
import { mkdtemp, readFile, readdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

import { assertImplementationArtifact, buildChildEnvironment, parseArgs, runIntegration, writeJSONOnce } from "./migration-authority-integration.mjs";

function implementationArtifact(overrides = {}) {
  return {
    schema_version: "v2-004.migration-run.v1",
    candidate_sha: "d".repeat(40),
    release_id: "test-release",
    command_kind: "migration_up",
    started_at: "2026-07-23T00:00:00.000000001Z",
    ended_at: "2026-07-23T00:00:00.001000001Z",
    duration_ms: 1,
    prior_goose_version: 202607190050,
    final_goose_version: 202607190050,
    endpoint_sha256: "e".repeat(64),
    role_contract: "passed",
    connection_boundary_contract: "passed",
    owner_acl_contract: "passed",
    security_definer_contract: "passed",
    exit_code: 0,
    error_class: null,
    ...overrides,
  };
}

test("argument parser accepts only exact suites and bounded report paths", () => {
  const root = resolve("repo-root");
  assert.deepEqual(parseArgs(["--suite", "foundation", "--report", "evidence/report.json"], root), {
    suite: "foundation", reportPath: resolve(root, "evidence", "report.json"),
  });
  for (const argv of [
    [], ["--suite", "unknown", "--report", "report.json"], ["--suite", "foundation", "--report", "../escape.json"],
    ["--suite", "foundation", "--report", "report.txt"], ["--unknown", "x", "--report", "report.json"],
  ]) assert.throws(() => parseArgs(argv, root));
});

test("foundation runner is serial, secret-safe, and always tears down", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-runner-"));
  const reportPath = join(directory, "integration.json");
  const calls = [];
  let stopped = 0;
  const dependencies = {
    candidateSHA: "a".repeat(40),
    gitSHA: async () => "a".repeat(40),
    startPostgres: async () => ({ clusterURL: "postgres://admin:fixture-secret@127.0.0.1/db", secrets: ["fixture-secret"], stop: async () => { stopped += 1; } }),
    runCommand: async (argv) => {
      calls.push(argv.join(" "));
      if (argv[0] === "rg") return { exitCode: 0, stdout: "services/core/internal/databasemigrate/migrate.go:1:goose.UpContext\n", stderr: "" };
      return { exitCode: 0, stdout: "", stderr: "" };
    },
    writeDiagnostic: () => {},
  };
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, dependencies), /ENOENT/);
  const report = JSON.parse(await readFile(reportPath, "utf8"));
  assert.equal(stopped, 1);
  assert.ok(calls.length > 1);
	for (const selector of [
		"TestV2033ImportParserPrivileges",
		"TestV2033ImportParserPrivilegesFunctionACLInventory",
		"TestV2033ImportParserRawExecutor",
		"TestV2033ImportParserMaintenance",
	]) assert.match(calls.join("\n"), new RegExp(selector));
  assert.equal(report.result, "failed");
  assert.doesNotMatch(JSON.stringify(report), /fixture-secret|postgres:\/\//);
  await rm(directory, { recursive: true, force: true });
});

test("command failure is blocking and still records a bounded report", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-runner-failure-"));
  const reportPath = join(directory, "integration.json");
  let stopped = 0;
  let calls = 0;
  const dependencies = {
    candidateSHA: "b".repeat(40),
    gitSHA: async () => "b".repeat(40),
    startPostgres: async () => ({ clusterURL: "postgres://admin:do-not-record@127.0.0.1/db", secrets: ["do-not-record"], stop: async () => { stopped += 1; } }),
    runCommand: async () => {
      calls += 1;
      return calls === 1 ? { exitCode: 0, stdout: "", stderr: "" } : { exitCode: 9, stdout: "", stderr: "postgres://user:do-not-record@host/db" };
    },
    writeDiagnostic: () => {},
  };
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, dependencies), /failed with exit code 9/);
  const raw = await readFile(reportPath, "utf8");
  const report = JSON.parse(raw);
  assert.equal(stopped, 1);
  assert.equal(report.result, "failed");
  assert.equal(report.failure_class, "verification_failed");
  assert.doesNotMatch(raw, /do-not-record|postgres:\/\//);
  await rm(directory, { recursive: true, force: true });
});

test("orderroot and all remain blocked until the consumer owns them", async () => {
  for (const suite of ["orderroot", "all"]) {
    await assert.rejects(runIntegration({ suite, reportPath: join(tmpdir(), `v2-004-${suite}-${Date.now()}.json`) }, {
      candidateSHA: "c".repeat(40), gitSHA: async () => "", startPostgres: async () => { throw new Error("must not start"); },
    }), /consumer suite is unavailable/);
  }
});

test("child commands receive only toolchain state and the dedicated authority inputs", () => {
  const environment = buildChildEnvironment({
    PATH: "/toolchain", HOME: "/home/test", ZAPNA_TEST_DATABASE_URL: "postgres://shared",
    ZAPNA_TEST_MIGRATOR_DATABASE_URL: "postgres://privileged", CLOUD_TOKEN: "credential",
  }, { ZAPNA_AUTHORITY_TEST_CLUSTER_URL: "postgres://dedicated" });
  assert.deepEqual(environment, {
    PATH: "/toolchain", HOME: "/home/test", GOENV: "off", ZAPNA_AUTHORITY_TEST_CLUSTER_URL: "postgres://dedicated",
  });
});

test("report publication failure still tears down PostgreSQL", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-runner-teardown-"));
  const reportPath = join(directory, "integration.json");
  await writeFile(reportPath, "{}\n");
  let stopped = 0;
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
    candidateSHA: "f".repeat(40),
    gitSHA: async () => "f".repeat(40),
    startPostgres: async () => ({ clusterURL: "postgres://dedicated", secrets: [], stop: async () => { stopped += 1; } }),
    runCommand: async () => ({ exitCode: 9, stdout: "", stderr: "" }),
    writeDiagnostic: () => {},
  }), /report already exists/);
  assert.equal(stopped, 1);
  await rm(directory, { recursive: true, force: true });
});

test("implementation artifacts require the exact schema and coherent success fields", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-artifact-schema-"));
  const artifactPath = join(directory, "migration.json");
  const invalid = [
    { unexpected: true },
    { candidate_sha: "not-a-sha" },
    { endpoint_sha256: "not-a-hash" },
    { started_at: "yesterday" },
    { started_at: "2026-02-30T00:00:00Z" },
    { ended_at: "2026-07-22T23:59:59Z" },
    { duration_ms: 2 },
    { final_goose_version: 1 },
    { role_contract: "unknown" },
    { exit_code: 1 },
  ];
  for (const overrides of invalid) {
    await writeFile(artifactPath, JSON.stringify(implementationArtifact(overrides)));
    await assert.rejects(assertImplementationArtifact(artifactPath, "d".repeat(40), true));
  }
  await writeFile(artifactPath, JSON.stringify(implementationArtifact()));
  await assert.doesNotReject(assertImplementationArtifact(artifactPath, "d".repeat(40), true));
  await rm(directory, { recursive: true, force: true });
});

test("write-once evidence publication cannot replace a concurrent winner", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-write-once-"));
  const reportPath = join(directory, "report.json");
  const results = await Promise.allSettled([
    writeJSONOnce(reportPath, { writer: "first" }),
    writeJSONOnce(reportPath, { writer: "second" }),
  ]);
  assert.equal(results.filter((result) => result.status === "fulfilled").length, 1);
  assert.equal(results.filter((result) => result.status === "rejected").length, 1);
  assert.match(JSON.parse(await readFile(reportPath, "utf8")).writer, /^(first|second)$/);
  assert.deepEqual((await readdir(directory)).sort(), ["report.json"]);
  await rm(directory, { recursive: true, force: true });
});
