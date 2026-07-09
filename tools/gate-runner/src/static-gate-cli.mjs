#!/usr/bin/env node
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { formatGateOutput } from "./lib.mjs";

const FLAG_REGISTRY_PATH = "specs/_feature_flag_registry.md";
const V2_032_REQUIRED_SOURCE_TRUTH_FLAGS = [
  {
    key: "source_truth.guardrail_checks.enabled",
    defaultPattern: /default\s+on\s+in\s+tests\/staging/i,
    statusPattern: /phase1_default_on_test_staging/i,
  },
  {
    key: "source_truth.import_emergency_pause",
    defaultPattern: /default\s+off/i,
    statusPattern: /phase1_default_off_implementation/i,
  },
  {
    key: "source_truth.diagnostics.enabled",
    defaultPattern: /default\s+off/i,
    statusPattern: /phase1_default_off_implementation/i,
  },
];
const ACTIVE_LEGACY_BYO_ERP_STATUS_PATTERN = /\|\s*(?:phase1_default_off_implementation|phase1_default_on_test_staging|ready_for_immediate_implementation|dependency_or_open_question_gated)\s*\|?\s*$/i;
const TOMBSTONED_LEGACY_BYO_ERP_PATTERN = /\b(?:tombstoned|legacy name|must not be read|migration_rejection_only|reserved_no_implementation_until_future_spec|no activation allowed)\b/i;

export async function collectStaticGateChecks(gate = "repo:unknown", owner = "Platform/SRE", root = process.cwd()) {
  if (gate === "flags:contract") {
    return collectFlagsContractChecks(root, owner);
  }
  return [
    {
      code: "V2-001-POLICY-STATIC-GATE",
      status: "pass",
      message: `${gate} has a V2-001 baseline gate wrapper.`,
      owner,
      action: "No action required.",
      paths: ["package.json"],
    },
  ];
}

export async function collectFlagsContractChecks(root = process.cwd(), owner = "Platform/SRE") {
  const registry = await readTextIfExists(root, FLAG_REGISTRY_PATH);
  if (registry === undefined) {
    return [{
      code: "FLAGS-CONTRACT-V2-032-SOURCE-TRUTH",
      status: "fail",
      message: `${FLAG_REGISTRY_PATH} is missing; V2-032 source-truth flags cannot be verified.`,
      owner,
      action: "Restore the feature flag registry.",
      paths: [FLAG_REGISTRY_PATH],
    }];
  }

  const checks = V2_032_REQUIRED_SOURCE_TRUTH_FLAGS.map((flag) => {
    const row = registryRow(registry, flag.key);
    const ok = row.includes("| V2-032 |")
      && flag.defaultPattern.test(row)
      && flag.statusPattern.test(row)
      && /no bypass flag exists/i.test(row);
    return {
      code: "FLAGS-CONTRACT-V2-032-SOURCE-TRUTH",
      status: ok ? "pass" : "fail",
      message: ok
        ? `${flag.key} is registered with V2-032 source-truth semantics.`
        : `${flag.key} must be registered with V2-032 source-truth default and no-bypass semantics.`,
      owner,
      action: ok ? "No action required." : "Correct the canonical source_truth flag registry row.",
      paths: [FLAG_REGISTRY_PATH],
      metadata: { flag_key: flag.key },
    };
  });

  const legacyRows = registry.split(/\r?\n/)
    .filter((line) => /^\|\s*byo_erp\./i.test(line.trim()) && line.includes("| V2-032 |"));
  const activeLegacyRows = legacyRows.filter((line) => ACTIVE_LEGACY_BYO_ERP_STATUS_PATTERN.test(line) && !TOMBSTONED_LEGACY_BYO_ERP_PATTERN.test(line));
  checks.push({
    code: "FLAGS-CONTRACT-V2-032-LEGACY-BYO-ERP",
    status: activeLegacyRows.length === 0 ? "pass" : "fail",
    message: activeLegacyRows.length === 0
      ? "V2-032 legacy byo_erp.* rows are tombstoned or reserved and cannot satisfy active source-truth runtime contracts."
      : "V2-032 active source-truth runtime contracts must not be satisfied by legacy byo_erp.* flags.",
    owner,
    action: activeLegacyRows.length === 0
      ? "No action required."
      : "Tombstone the active V2-032 byo_erp.* rows and use source_truth.* flags.",
    paths: [FLAG_REGISTRY_PATH],
    metadata: {
      legacy_v2_032_rows_checked: legacyRows.length,
      active_legacy_rows: activeLegacyRows.length,
    },
  });
  return checks;
}

async function readTextIfExists(root, path) {
  try {
    return await readFile(join(root, path), "utf8");
  } catch (error) {
    if (error && error.code === "ENOENT") {
      return undefined;
    }
    throw error;
  }
}

function registryRow(registry, key) {
  return registry.split(/\r?\n/).find((line) => line.trim().startsWith(`| ${key} |`)) ?? "";
}

async function main() {
  const [gate = "repo:unknown", owner = "Platform/SRE"] = process.argv.slice(2).filter((arg) => !arg.startsWith("--") && arg !== "json");
  const checks = await collectStaticGateChecks(gate, owner);
  const output = formatGateOutput(gate, checks, { owner });
  console.log(JSON.stringify(output, null, 2));
  process.exitCode = output.status === "fail" ? 1 : 0;
}

if (process.argv[1] && fileURLToPath(import.meta.url) === process.argv[1]) {
  main().catch((error) => {
    const [gate = "repo:unknown", owner = "Platform/SRE"] = process.argv.slice(2).filter((arg) => !arg.startsWith("--") && arg !== "json");
    const output = formatGateOutput(gate, [{
      code: "STATIC-GATE-ERROR",
      status: "fail",
      message: error.message,
      owner,
      action: "Fix static gate execution.",
      paths: ["tools/gate-runner/src/static-gate-cli.mjs"],
    }], { owner });
    console.log(JSON.stringify(output, null, 2));
    process.exitCode = 1;
  });
}
