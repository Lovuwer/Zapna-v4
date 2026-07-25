import assert from "node:assert/strict";
import { mkdir, mkdtemp, readFile, readdir, rm, symlink, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

import { assertImplementationArtifact, buildChildEnvironment, normalizeRG, parseArgs, promoteImplementationArtifact, runIntegration, writeJSONOnce } from "./migration-authority-integration.mjs";

const cleanCandidateStatus = async () => "";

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
    gitCandidateStatus: cleanCandidateStatus,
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
  const authorityCommand = calls.find((call) =>
    call.includes("go test -tags=integration") && call.includes("./internal/databasemigrate"));
  assert.ok(authorityCommand);
  for (const selector of [
    "TestMigrationAuthorityRejectsNonPublicAdditiveRelation",
    "TestCutoverRejectsMigratorPrivilegeOnNonPublicSchema",
    "TestCutoverRejectsOwnerAuthorityOnNonPublicSchema",
    "TestMigrationAuthorityRejectsRuntimeDefaultACL",
    "TestMigrationAuthorityRejectsTemporarySchemaShadowing",
    "TestMigrationAuthorityRejectsOwnerAuthorityOnNonPublicSchema",
    "TestMigrationAuthorityRejectsUnsafeEffectiveOwnerDefaults",
    "TestCutoverAcceptsLegacyMissingOwnerDefaults",
    "TestCutoverAcceptsSafeOwnerDefaultsIdempotently",
    "TestCutoverRejectsHostileDefaultACLBeforeMutation",
  ]) assert.match(authorityCommand, new RegExp(selector));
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
    gitCandidateStatus: cleanCandidateStatus,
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
      candidateSHA: "c".repeat(40), gitSHA: async () => "", gitCandidateStatus: cleanCandidateStatus,
      startPostgres: async () => { throw new Error("must not start"); },
    }), /consumer suite is unavailable/);
  }
});

test("candidate SHA must match the checked-out HEAD before infrastructure starts", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-candidate-binding-"));
  const reportPath = join(directory, "integration.json");
  let starts = 0;
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
    candidateSHA: "a".repeat(40),
    gitSHA: async () => "b".repeat(40),
    gitCandidateStatus: cleanCandidateStatus,
    startPostgres: async () => { starts += 1; throw new Error("must not start"); },
  }), /does not match checked-out HEAD/);
  assert.equal(starts, 0);
  await assert.rejects(readFile(reportPath), /ENOENT/);
  await rm(directory, { recursive: true, force: true });
});

test("malformed checkout or asserted candidate SHA fails without side effects", async () => {
  for (const fixture of [
    { checkout: "not-a-sha", candidate: undefined, message: /checked-out HEAD SHA is invalid/ },
    { checkout: "a".repeat(40), candidate: "not-a-sha", message: /candidate SHA is invalid/ },
  ]) {
    const directory = await mkdtemp(join(tmpdir(), "v2-004-invalid-binding-"));
    const reportPath = join(directory, "integration.json");
    let starts = 0;
    await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
      candidateSHA: fixture.candidate,
      gitSHA: async () => fixture.checkout,
      gitCandidateStatus: cleanCandidateStatus,
      startPostgres: async () => { starts += 1; throw new Error("must not start"); },
    }), fixture.message);
    assert.equal(starts, 0);
    await assert.rejects(readFile(reportPath), /ENOENT/);
    await rm(directory, { recursive: true, force: true });
  }
});

test("foundation runner derives candidate SHA from the checkout when no assertion is supplied", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-checkout-binding-"));
  const reportPath = join(directory, "integration.json");
  const checkoutSHA = "e".repeat(40);
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
    gitSHA: async () => checkoutSHA,
    gitCandidateStatus: cleanCandidateStatus,
    startPostgres: async () => ({ clusterURL: "postgres://dedicated", secrets: [], stop: async () => {} }),
    runCommand: async () => ({ exitCode: 9, stdout: "", stderr: "" }),
    writeDiagnostic: () => {},
  }), /failed with exit code 9/);
  assert.equal(JSON.parse(await readFile(reportPath, "utf8")).candidate_sha, checkoutSHA);
  await rm(directory, { recursive: true, force: true });
});

test("tracked or untracked checkout changes fail before infrastructure and report creation", async () => {
  for (const status of [
    " M services/core/internal/databasemigrate/authority.go\n",
    "?? services/core/internal/databasemigrate/untracked_test.go\n",
  ]) {
    const directory = await mkdtemp(join(tmpdir(), "v2-004-dirty-checkout-"));
    const reportPath = join(directory, "integration.json");
    let starts = 0;
    let commands = 0;
    await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
      candidateSHA: "a".repeat(40),
      gitSHA: async () => "a".repeat(40),
      gitCandidateStatus: async () => status,
      startPostgres: async () => { starts += 1; throw new Error("must not start"); },
      runCommand: async () => { commands += 1; throw new Error("must not run"); },
    }), /candidate checkout has source changes/);
    assert.equal(starts, 0);
    assert.equal(commands, 0);
    await assert.rejects(readFile(reportPath), /ENOENT/);
    await rm(directory, { recursive: true, force: true });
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

test("Goose discovery retains every migration selector and bounded rollback maximum", () => {
  const fixture = [
    "services/core/a.go:1:goose.Down(database, directory)",
    "services/core/a.go:2:goose.DownContext(ctx, database, directory)",
    "services/core/a.go:3:goose.DownTo(database, directory, 12)",
    "services/core/a.go:4:goose.Redo(database, directory)",
    "services/core/a.go:5:goose.Reset(database, directory)",
    "services/core/a.go:6:goose.UpByOne(database, directory)",
    "services/core/a.go:7:goose.RunWithOptions(command, database, directory); goose.Reset(database, directory)",
    "services/core/internal/fulfilmentwindows/store_integration_test.go:8:integrationdb.DownOneAtExactHeadForFixture(ctx, database, directory, 39)",
  ].join("\n");
  assert.deepEqual(normalizeRG(fixture), [
    { path: "services/core/a.go", line: 1, selector: "Down" },
    { path: "services/core/a.go", line: 2, selector: "DownContext" },
    { path: "services/core/a.go", line: 3, selector: "DownTo" },
    { path: "services/core/a.go", line: 4, selector: "Redo" },
    { path: "services/core/a.go", line: 5, selector: "Reset" },
    { path: "services/core/a.go", line: 6, selector: "UpByOne" },
    { path: "services/core/a.go", line: 7, selector: "Reset" },
    { path: "services/core/a.go", line: 7, selector: "RunWithOptions" },
    { path: "services/core/internal/fulfilmentwindows/store_integration_test.go", line: 8, selector: "DownOneAtExactHeadForFixture", maximum_version: 39 },
  ]);
});

test("pre-existing report blocks before PostgreSQL or promotion", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-runner-teardown-"));
  const reportPath = join(directory, "integration.json");
  await writeFile(reportPath, "{}\n");
  let stopped = 0;
  await assert.rejects(runIntegration({ suite: "foundation", reportPath }, {
    candidateSHA: "f".repeat(40),
    gitSHA: async () => "f".repeat(40),
    gitCandidateStatus: cleanCandidateStatus,
    startPostgres: async () => ({ clusterURL: "postgres://dedicated", secrets: [], stop: async () => { stopped += 1; } }),
    runCommand: async () => ({ exitCode: 9, stdout: "", stderr: "" }),
    writeDiagnostic: () => {},
  }), /report already exists/);
  assert.equal(stopped, 0);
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
  await assert.rejects(assertImplementationArtifact(artifactPath, "d".repeat(40), true, "v2-004-foundation-evidence"), /release identity/);
  await rm(directory, { recursive: true, force: true });
});

test("nested implementation artifacts promote byte-identically to the candidate root", async () => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-artifact-promotion-"));
  const attempt = join(directory, "v2-004-foundation-evidence");
  await mkdir(attempt, { recursive: true, mode: 0o700 });
  const sourcePath = join(attempt, "migration.json");
  const targetPath = join(directory, "migration.json");
  const raw = JSON.stringify(implementationArtifact());
  await writeFile(sourcePath, raw);
  const results = await Promise.allSettled([
    promoteImplementationArtifact(sourcePath, targetPath),
    promoteImplementationArtifact(sourcePath, targetPath),
  ]);
  assert.equal(results.filter((result) => result.status === "fulfilled").length, 1);
  assert.equal(results.filter((result) => result.status === "rejected").length, 1);
  assert.equal(await readFile(targetPath, "utf8"), raw);
  await assert.doesNotReject(promoteImplementationArtifact(sourcePath, targetPath));
  await writeFile(targetPath, `${raw}mismatch`);
  await assert.rejects(promoteImplementationArtifact(sourcePath, targetPath), /differs/);
  await rm(directory, { recursive: true, force: true });
});

test("promotion rejects symlink sources, targets, and parents", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-004-artifact-symlink-"));
  const attempt = join(directory, "v2-004-foundation-evidence");
  await mkdir(attempt, { recursive: true, mode: 0o700 });
  const sourcePath = join(attempt, "migration.json");
  const raw = JSON.stringify(implementationArtifact());
  await writeFile(sourcePath, raw);
  try {
    const sourceLink = join(directory, "source-link.json");
    await symlink(sourcePath, sourceLink);
    await assert.rejects(promoteImplementationArtifact(sourceLink, join(directory, "source-link-target.json")), /regular file/);

    const targetLink = join(directory, "target-link.json");
    await symlink(sourcePath, targetLink);
    await assert.rejects(promoteImplementationArtifact(sourcePath, targetLink), /regular file/);

    const sourceParent = join(directory, "source-parent");
    const sourceParentLink = join(directory, "source-parent-link");
    await mkdir(sourceParent);
    await writeFile(join(sourceParent, "artifact.json"), raw);
    await symlink(sourceParent, sourceParentLink);
    await assert.rejects(promoteImplementationArtifact(join(sourceParentLink, "artifact.json"), join(directory, "parent-source-target.json")), /real directory/);

    const targetParent = join(directory, "target-parent");
    const targetParentLink = join(directory, "target-parent-link");
    await mkdir(targetParent);
    await symlink(targetParent, targetParentLink);
    await assert.rejects(promoteImplementationArtifact(sourcePath, join(targetParentLink, "artifact.json")), /real directory/);
  } catch (error) {
    if (!isUnsupportedSymlinkError(error)) throw error;
    t.skip(`symlinks unavailable: ${error.code}`);
  } finally {
    await rm(directory, { recursive: true, force: true });
  }
});

function isUnsupportedSymlinkError(error) {
  return ["EPERM", "EACCES", "ENOTSUP", "EINVAL"].includes(error?.code);
}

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
