#!/usr/bin/env node
import { join } from "node:path";
import { formatGateOutput, readJson } from "../../gate-runner/src/lib.mjs";

const root = process.cwd();
const ruleset = await readJson(join(root, ".github/rulesets/v2-001-branch-protection.json"));
const requiredContexts = [
  "repo-layout",
  "repo-catalog-validate",
  "repo-context-eval",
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
const configured = new Set(
  ruleset.rules
    .find((rule) => rule.type === "required_status_checks")
    ?.parameters?.required_status_checks?.map((check) => check.context) ?? [],
);

const checks = requiredContexts.map((context) => ({
  code: "AUTHZ-RULESET-STATUS-CHECK",
  status: configured.has(context) ? "pass" : "fail",
  message: configured.has(context) ? `${context} is required by branch protection source.` : `${context} is missing from branch protection source.`,
  owner: "Platform/SRE",
  action: configured.has(context) ? "No action required." : "Add the required status check to .github/rulesets/v2-001-branch-protection.json.",
  paths: [".github/rulesets/v2-001-branch-protection.json"],
}));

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
