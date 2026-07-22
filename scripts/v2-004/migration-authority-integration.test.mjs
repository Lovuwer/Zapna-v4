import assert from "node:assert/strict";
import { mkdtemp, readFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import test from "node:test";

import { parseArgs, runIntegration } from "./migration-authority-integration.mjs";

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
