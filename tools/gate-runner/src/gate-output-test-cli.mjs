#!/usr/bin/env node
import { spawnSync } from "node:child_process";
import { readdir } from "node:fs/promises";
import { join } from "node:path";
import { formatGateOutput, readJson, requiredKeysPresent } from "./lib.mjs";

const root = process.cwd();
const gateSchema = await readJson(join(root, "packages/release-manifest-schema/schemas/gate-output.schema.json"));
const gateRequired = gateSchema.required;
const ciRequired = (await readJson(join(root, "packages/release-manifest-schema/schemas/ci-evidence.schema.json"))).required;
const checks = [];

for (const file of ["gate-output.valid.json", "ci-evidence.valid.json"]) {
  const data = await readJson(join(root, "packages/release-manifest-schema/examples", file));
  const required = file.startsWith("gate") ? gateRequired : ciRequired;
  const missing = invalidReasons(data, required);
  checks.push({
    code: "V2-001-POLICY-SCHEMA-EXAMPLE",
    status: missing.length === 0 ? "pass" : "fail",
    message: missing.length === 0 ? `${file} has required schema fields.` : `${file} is missing: ${missing.join(", ")}.`,
    owner: "Platform/SRE",
    action: missing.length === 0 ? "No action required." : "Update the schema example.",
    paths: [`packages/release-manifest-schema/examples/${file}`],
  });
}

for (const [fixtureDir, required] of [["gate-output", gateRequired], ["ci-evidence", ciRequired]]) {
  const dir = join(root, "packages/release-manifest-schema/fixtures", fixtureDir);
  for (const file of await readdir(dir)) {
    if (!file.endsWith(".invalid.json")) continue;
    const data = await readJson(join(dir, file));
    const missing = invalidReasons(data, required);
    checks.push({
      code: "V2-001-POLICY-SCHEMA-NEGATIVE-FIXTURE",
      status: missing.length > 0 ? "pass" : "fail",
      message: missing.length > 0 ? `${fixtureDir}/${file} fails required-field validation.` : `${fixtureDir}/${file} unexpectedly has every required field.`,
      owner: "Platform/SRE",
      action: missing.length > 0 ? "No action required." : "Make the negative fixture invalid.",
      paths: [`packages/release-manifest-schema/fixtures/${fixtureDir}/${file}`],
    });
  }
}

for (const command of [
  ["corepack", ["pnpm", "api:compat", "--report", "json", "--spec", "V2-050"]],
  ["corepack", ["pnpm", "storefront-api:usage", "--report", "json", "--spec", "V2-050"]],
]) {
  const [bin, args] = command;
  const result = spawnSync(bin, args, { cwd: root, encoding: "utf8", shell: process.platform === "win32" });
  const output = result.status === 0 ? parseGateOutput(result.stdout) : null;
  const problems = output ? validateGateOutput(output, gateSchema) : [`command exited ${result.status}: ${summarize(result.stderr || result.stdout)}`];
  checks.push({
    code: "V2-001-POLICY-SCHEMA-EXAMPLE",
    status: problems.length === 0 ? "pass" : "fail",
    message: problems.length === 0 ? `${args[1]} V2-050 output conforms to gate-output schema.` : `${args[1]} V2-050 output schema problems: ${problems.join(", ")}.`,
    owner: "Platform/SRE",
    action: problems.length === 0 ? "No action required." : "Update gate-output schema or emitted gate fields.",
    paths: ["packages/release-manifest-schema/schemas/gate-output.schema.json", "scripts/repo/api-gate.ts", "tools/storefront-api-usage/src/cli.mjs"],
  });
}

const output = formatGateOutput("gate-output:test", checks, { owner: "Platform/SRE" });
console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;

function invalidReasons(data, required) {
  const reasons = requiredKeysPresent(data, required);
  if (Array.isArray(data.artifacts)) {
    data.artifacts.forEach((artifact, index) => {
      if (artifact.privacy_classification === undefined) reasons.push(`artifacts[${index}].privacy_classification`);
    });
  }
  return reasons;
}

function validateGateOutput(data, schema) {
  const problems = invalidReasons(data, schema.required);
  const allowedTopLevel = new Set(Object.keys(schema.properties));
  for (const key of Object.keys(data)) {
    if (!allowedTopLevel.has(key)) problems.push(`unexpected top-level field ${key}`);
  }
  if (!schema.properties.mode.enum.includes(data.mode)) problems.push(`mode ${data.mode} is not allowed`);
  validateItems("artifacts", data.artifacts ?? [], schema.properties.artifacts.items, problems);
  validateItems("errors", data.errors ?? [], schema.properties.errors.items, problems);
  validateItems("checks", data.checks ?? [], schema.properties.checks.items, problems);
  return problems;
}

function validateItems(name, items, itemSchema, problems) {
  const allowed = new Set(Object.keys(itemSchema.properties));
  for (const [index, item] of items.entries()) {
    for (const required of itemSchema.required ?? []) {
      if (item[required] === undefined) problems.push(`${name}[${index}].${required}`);
    }
    for (const key of Object.keys(item)) {
      if (!allowed.has(key)) problems.push(`${name}[${index}] unexpected field ${key}`);
    }
    const codePattern = itemSchema.properties.code?.pattern;
    if (codePattern && item.code !== undefined && !(new RegExp(codePattern).test(item.code))) {
      problems.push(`${name}[${index}].code ${item.code} does not match schema pattern`);
    }
  }
}

function parseGateOutput(stdout) {
  const start = stdout.indexOf('{\n  "schema_version"');
  const end = stdout.lastIndexOf("\n}");
  if (start === -1 || end === -1 || end < start) {
    throw new Error(`gate output JSON not found: ${summarize(stdout)}`);
  }
  return JSON.parse(stdout.slice(start, end + 2));
}

function summarize(value) {
  return value.replace(/\s+/g, " ").slice(0, 240);
}
