import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { collectRulesetWorkflowChecks, parseWorkflowContexts } from "./cli.mjs";

async function fixture(rulesetContexts, workflowContexts) {
  const root = await mkdtemp(join(tmpdir(), "zapna-ruleset-"));
  await mkdir(join(root, ".github", "rulesets"), { recursive: true });
  await mkdir(join(root, ".github", "workflows"), { recursive: true });
  await writeFile(
    join(root, ".github", "rulesets", "v2-001-branch-protection.json"),
    JSON.stringify({
      rules: [{
        type: "required_status_checks",
        parameters: { required_status_checks: rulesetContexts.map((context) => ({ context })) },
      }],
    }),
  );
  await writeFile(
    join(root, ".github", "workflows", "repo-baseline.yml"),
    `jobs:\r\n  gate:\r\n    strategy:\r\n      matrix:\r\n        include:\r\n${workflowContexts.map((context) => `          - context: ${context}\r\n            command: echo ok\r\n`).join("")}`,
  );
  return root;
}

test("a committed required context missing from the workflow matrix is blocking", async () => {
  const root = await fixture(["repo-layout", "api-lint"], ["repo-layout"]);
  const checks = await collectRulesetWorkflowChecks(root);
  const mismatch = checks.find((check) => check.context === "api-lint" && check.code === "AUTHZ-RULESET-WORKFLOW-CONTEXT");

  assert.equal(mismatch?.status, "fail");
  assert.notEqual(mismatch?.report_only, true);
});
test("workflow parser preserves generic and downstream suffixed API contexts", async () => {
  const workflow = await import("node:fs/promises").then(({ readFile }) => readFile(join(process.cwd(), ".github/workflows/repo-baseline.yml"), "utf8"));
  const contexts = parseWorkflowContexts(workflow);

  for (const context of [
    "api-lint", "api-check-drift", "api-compat",
    "api-lint-v2-004", "api-generate-v2-004", "api-check-drift-v2-004", "api-compat-v2-004", "storefront-api-usage-v2-004",
    "api-lint-v2-050", "api-generate-v2-050", "api-check-drift-v2-050", "api-compat-v2-050", "storefront-api-usage-v2-050",
  ]) {
    assert.equal(contexts.has(context), true, `${context} must remain emitted`);
  }
});

test("repo-toolchain subcheck evidence is included in the artifact upload paths", async () => {
  const workflow = await import("node:fs/promises").then(({ readFile }) => readFile(join(process.cwd(), ".github/workflows/repo-baseline.yml"), "utf8"));
  const occurrences = workflow.match(/artifacts\/gates\/repo-toolchain\.json/g) ?? [];

  assert.equal(occurrences.length >= 2, true, "toolchain evidence must be produced and uploaded");
});
