import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

import {
  QUALITY_GATE_IDS,
  collectRepositoryQualityChecks,
  repositoryQualityGateOutput,
} from "./repository-quality-gate.mjs";

const COMMAND_GATES = ["repo:format", "repo:test:integration", "repo:build", "repo:spec"];

test("repository quality gates execute concrete checks and never report not_applicable", async () => {
  const root = await fixtureRoot("passing");
  const commands = [];
  const runCommand = async (command) => {
    commands.push(command);
    return { exitCode: 0, stdout: "ok", stderr: "" };
  };

  for (const gate of QUALITY_GATE_IDS) {
    const checks = await collectRepositoryQualityChecks(gate, root, { runCommand });
    const output = repositoryQualityGateOutput(gate, checks);

    assert.ok(checks.length > 0, `${gate} must execute at least one check`);
    assert.equal(checks.some((check) => check.status === "not_applicable"), false, gate);
    assert.equal(output.result, "passed", JSON.stringify(output, null, 2));
    assert.equal(output.mode, "blocking", gate);
  }

  for (const gate of COMMAND_GATES) {
    assert.equal(commands.some((command) => command.gate === gate), true, `${gate} did not execute a command`);
  }
});

test("command-backed repository quality gates fail when their executable check fails", async () => {
  const root = await fixtureRoot("command-failure");
  const runCommand = async () => ({ exitCode: 1, stdout: "", stderr: "fixture failure" });

  for (const gate of COMMAND_GATES) {
    const checks = await collectRepositoryQualityChecks(gate, root, { runCommand });
    const output = repositoryQualityGateOutput(gate, checks);

    assert.equal(output.result, "failed", `${gate} returned unconditional success`);
    assert.equal(output.exit_code, 10, gate);
    assert.equal(checks.some((check) => check.status === "fail"), true, gate);
  }
});

test("docs gate fails closed on a broken local Markdown reference", async () => {
  const root = await fixtureRoot("broken-docs", {
    guide: "# Foundation guide\n\n[Missing plan](../plans/missing-plan.md)\n",
  });

  const checks = await collectRepositoryQualityChecks("repo:docs", root);
  const output = repositoryQualityGateOutput("repo:docs", checks);

  assert.equal(output.result, "failed");
  assert.equal(checks.some((check) => check.code === "DRIFT-DOCS-REFERENCE" && check.status === "fail"), true);
});

test("unknown repository quality gate fails closed", async () => {
  await assert.rejects(
    collectRepositoryQualityChecks("repo:unknown", await fixtureRoot("unknown")),
    /Unsupported repository quality gate/,
  );
});

async function fixtureRoot(name, options = {}) {
  const root = await mkdtemp(join(tmpdir(), `zapna-quality-${name}-`));
  await mkdir(join(root, "services", "core"), { recursive: true });
  await mkdir(join(root, "docs", "agent-guides"), { recursive: true });
  await mkdir(join(root, "docs", "plans"), { recursive: true });
  await mkdir(join(root, "docs", "specs"), { recursive: true });
  await writeFile(join(root, "docs", "plans", "V2-001-00-plan-index.md"), "# V2-001 plan\n");
  await writeFile(join(root, "docs", "specs", "00-phase1-workflow-map.md"), "# Phase 1 map\n");
  await writeFile(
    join(root, "docs", "agent-guides", "v2-foundation-spec-usage.md"),
    options.guide ?? "# Foundation guide\n\n[Plan](../plans/V2-001-00-plan-index.md)\n[Map](../specs/00-phase1-workflow-map.md)\n",
  );
  return root;
}
