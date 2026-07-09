import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

import { collectFlagsContractChecks } from "./static-gate-cli.mjs";

test("flags contract verifies canonical V2-032 source_truth rows", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-flags-contract-pass-"));
  await writeRegistry(root, [
    "| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |",
    "| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |",
    "| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |",
    "| byo_erp.emergency_pause | V2-032 | tombstoned legacy name; must not be read by active V2-032 runtime; migrate to source_truth.import_emergency_pause | migration_rejection_only |",
  ]);

  const checks = await collectFlagsContractChecks(root, "Platform");

  assert.equal(checks.every((check) => check.status !== "fail"), true, JSON.stringify(checks.filter((check) => check.status === "fail"), null, 2));
});

test("flags contract rejects legacy active byo_erp V2-032 rows", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-flags-contract-fail-"));
  await writeRegistry(root, [
    "| source_truth.guardrail_checks.enabled | V2-032 | default on in tests/staging; enables explicit guardrail assertion checks; no bypass flag exists | phase1_default_on_test_staging |",
    "| source_truth.import_emergency_pause | V2-032 | default off; emergency pause stops new upload/parse/map/approve/apply actions while preserving published reads, audit, support diagnostics, and repair paths; no bypass flag exists | phase1_default_off_implementation |",
    "| source_truth.diagnostics.enabled | V2-032 | default off; enables case-bound safe support diagnostics only; no bypass flag exists | phase1_default_off_implementation |",
    "| byo_erp.emergency_pause | V2-032 | default false; active pause flag for BYO tenants | phase1_default_off_implementation |",
  ]);

  const checks = await collectFlagsContractChecks(root, "Platform");

  assert.equal(checks.some((check) => check.code === "FLAGS-CONTRACT-V2-032-LEGACY-BYO-ERP" && check.status === "fail"), true, JSON.stringify(checks, null, 2));
});

async function writeRegistry(root, rows) {
  const path = join(root, "specs", "_feature_flag_registry.md");
  await mkdir(join(path, ".."), { recursive: true });
  await writeFile(path, [
    "# Feature Flag Registry",
    "",
    "| Flag | Owner | Notes | Status |",
    "|---|---|---|---|",
    ...rows,
    "",
  ].join("\n"));
}
