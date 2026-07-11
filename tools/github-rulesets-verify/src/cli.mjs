#!/usr/bin/env node
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { pathToFileURL } from "node:url";
import { formatGateOutput, readJson } from "../../gate-runner/src/lib.mjs";

export const CANONICAL_REQUIRED_CONTEXTS = [
  "repo-layout",
  "repo-format",
  "repo-lint",
  "repo-typecheck",
  "repo-test-unit",
  "repo-test-integration",
  "api-lint",
  "api-check-drift",
  "api-compat",
  "db-migration-check",
  "repo-security",
  "repo-spec",
  "repo-docs",
  "repo-expo",
  "repo-build",
  "repo-observability",
  "repo-release-dry-run",
];

export function parseWorkflowContexts(workflow) {
  const contexts = new Set();
  for (const line of workflow.split(/\r?\n/)) {
    const match = line.match(/^\s*-\s+context:\s*(["']?)([^#"']+?)\1\s*(?:#.*)?$/);
    if (match) contexts.add(match[2].trim());
  }
  return contexts;
}

export async function collectRulesetWorkflowChecks(root) {
  const rulesetPath = ".github/rulesets/v2-001-branch-protection.json";
  const workflowPath = ".github/workflows/repo-baseline.yml";
  const ruleset = await readJson(join(root, rulesetPath));
  const workflowContexts = parseWorkflowContexts(await readFile(join(root, workflowPath), "utf8"));
  const configured = new Set(
    ruleset.rules
      .find((rule) => rule.type === "required_status_checks")
      ?.parameters?.required_status_checks?.map((check) => check.context) ?? [],
  );
  const checks = CANONICAL_REQUIRED_CONTEXTS.map((context) => ({
    code: "AUTHZ-RULESET-STATUS-CHECK",
    context,
    status: configured.has(context) ? "pass" : "fail",
    message: configured.has(context)
      ? `${context} is required by branch protection source.`
      : `${context} is missing from branch protection source.`,
    owner: "Platform/SRE",
    action: configured.has(context)
      ? "No action required."
      : `Add ${context} to ${rulesetPath}.`,
    paths: [rulesetPath],
  }));

  for (const context of configured) {
    const emitted = workflowContexts.has(context);
    checks.push({
      code: "AUTHZ-RULESET-WORKFLOW-CONTEXT",
      context,
      status: emitted ? "pass" : "fail",
      message: emitted
        ? `${context} is emitted by the repo-baseline workflow matrix.`
        : `${context} is committed as required but is not emitted by the repo-baseline workflow matrix.`,
      owner: "Platform/SRE",
      action: emitted
        ? "No action required."
        : `Add an exact ${context} matrix context to ${workflowPath} or remove it from branch protection through an approved ruleset change.`,
      paths: [rulesetPath, workflowPath],
    });
  }

  return checks;
}

async function main() {
  const checks = await collectRulesetWorkflowChecks(process.cwd());
  checks.push({
    code: "PROVIDER-GITHUB-RULESET-VERIFY",
    status: "fail",
    message: "Live GitHub ruleset drift verification requires repository admin API credentials.",
    owner: "Platform/SRE",
    action: "Run this gate with GitHub admin credentials before promoting branch protection to blocking.",
    paths: [".github/rulesets/v2-001-branch-protection.json"],
    report_only: true,
  });

  const output = formatGateOutput("github:rulesets:verify", checks, { owner: "Platform/SRE", failure_exit_code: 60 });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  await main();
}
