import assert from "node:assert/strict";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { prepareOpenBaoRootMaintenanceConfig, verifyOpenBaoRootListenerState } from "./openbao-root-maintenance.mjs";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const hardenedPath = join(repoRoot, "infra/v2-029-upload-evidence/openbao/openbao.hcl");

test("OpenBao root maintenance config changes only the explicit hardened listener setting", () => {
  const directory = mkdtempSync(join(tmpdir(), "v2-029-openbao-root-maintenance-"));
  try {
    const output = join(directory, "openbao.hcl");
    assert.deepEqual(prepareOpenBaoRootMaintenanceConfig(hardenedPath, output), {
      schema_version: "v2-029.openbao-root-maintenance.v1", ok: true, state: "enabled",
    });
    assert.deepEqual(verifyOpenBaoRootListenerState(output, "enabled"), {
      schema_version: "v2-029.openbao-root-maintenance.v1", ok: true, state: "enabled",
    });
    const hardened = readFileSync(hardenedPath, "utf8");
    const maintenance = readFileSync(output, "utf8");
    assert.equal(maintenance.replace("disable_unauthed_generate_root_endpoints = false", "disable_unauthed_generate_root_endpoints = true"), hardened);
    assert.throws(() => prepareOpenBaoRootMaintenanceConfig(hardenedPath, output));
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});

test("OpenBao root listener verification rejects ambiguous or mismatched state", () => {
  const directory = mkdtempSync(join(tmpdir(), "v2-029-openbao-root-state-"));
  try {
    const path = join(directory, "openbao.hcl");
    writeFileSync(path, "  disable_unauthed_generate_root_endpoints = true\n  disable_unauthed_generate_root_endpoints = false\n");
    assert.throws(() => verifyOpenBaoRootListenerState(path, "hardened"), /listener state is invalid/);
    assert.throws(() => verifyOpenBaoRootListenerState(path, "enabled"), /listener state is invalid/);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});

test("OpenBao root maintenance override adds only the temporary config mount and command", () => {
  const source = readFileSync(join(repoRoot, "infra/v2-029-upload-evidence/compose.openbao-root-maintenance.yaml"), "utf8");
  assert.match(source, /ZAPNA_V2_029_OPENBAO_MAINTENANCE_CONFIG_FILE/);
  assert.match(source, /-config=\/openbao-maintenance\/openbao\.hcl/);
  assert.match(source, /read_only:\s*true/);
  assert.doesNotMatch(source, /ports:|network_mode:|privileged:|cap_add:/);
});

test("OpenBao root-generation runbook unseals and proves sealed=false before initialization", () => {
  const source = readFileSync(join(repoRoot, "docs/release/production-readiness/v2-029/self-hosted-s3-provisioning.md"), "utf8");
  const maintenanceStart = source.indexOf("compose.openbao-root-maintenance.yaml up -d --wait --force-recreate openbao");
  const thresholdUnseal = source.indexOf("sys/unseal key=-", maintenanceStart);
  const sealedFalseProof = source.indexOf("$SealStatus.sealed -ne $false", thresholdUnseal);
  const generateRoot = source.indexOf("generate-root -init", sealedFalseProof);
  assert.ok(maintenanceStart >= 0, "maintenance recreate must be documented");
  assert.ok(thresholdUnseal > maintenanceStart, "threshold unseal must follow maintenance recreate");
  assert.ok(sealedFalseProof > thresholdUnseal, "sealed=false proof must follow threshold unseal");
  assert.ok(generateRoot > sealedFalseProof, "root generation must follow the sealed=false proof");
  assert.match(source.slice(maintenanceStart, generateRoot), /openbao-attended-input\.ps1 -Mode SingleSecret/);
});
