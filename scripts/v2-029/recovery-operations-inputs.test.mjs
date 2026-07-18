import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const requiredInputs = [
  "object_store_up",
  "kms_up",
  "variant_origin_up",
  "backup_age_seconds",
  "backup_max_age_seconds",
  "backup_failures_total",
  "restore_drill_age_seconds",
  "restore_drill_max_age_seconds",
  "restore_drill_failures_total",
  "credential_age_seconds",
  "credential_max_age_seconds",
  "lifecycle_contract_up",
  "disk_pressure",
  "single_node_host_up",
].map((name) => `zapna_v2_029_${name}`);

test("V2-029 recovery operations inputs are bounded and runbook-complete", async () => {
  const alerts = await readFile(join(repoRoot, "infra/observability/alerts/upload-service-alerts.yml"), "utf8");
  const dashboard = await readFile(join(repoRoot, "infra/observability/upload-service-dashboard.grafana.json"), "utf8");
  const runbook = await readFile(join(repoRoot, "ops/runbooks/v2-029-upload-incident.md"), "utf8");
  const selectors = `${alerts}\n${dashboard}`.match(/zapna_v2_029_[a-z_]+(?:\{[^}]*\})?/g) ?? [];

  for (const metric of requiredInputs) {
    assert.match(alerts, new RegExp(`\\b${metric}\\b`));
    assert.match(dashboard, new RegExp(`\\b${metric}\\b`));
    assert.match(runbook, new RegExp(`\\b${metric}\\b`));
  }
  for (const selector of selectors) {
    const labels = (selector.match(/\{([^}]*)\}/)?.[1] ?? "").replaceAll('\\"', '"');
    assert.doesNotMatch(labels, /\b(?:tenant|store|outlet|upload|object|bucket|endpoint|credential|key|hash|path|provider|reply|url|id)\b/i);
    assert.match(labels, /^(?:|env="\$env")$/);
  }
  for (const heading of [
    "KMS recovery",
    "Credential rotation",
    "Backup failure",
    "Host replacement",
    "Clean-room restore",
    "Exact validation",
    "Guarded resume",
  ]) {
    assert.match(runbook, new RegExp(`\\*\\*${heading}:\\*\\*`, "i"));
  }
  for (const schema of [
    "v2-029.provider-capabilities.v1",
    "v2-029.backup-target.v1",
    "v2-029.backup-create.v1",
    "v2-029.backup-restore.v1",
  ]) {
    assert.match(runbook, new RegExp(schema.replaceAll(".", "\\.")));
  }
  assert.match(runbook, /processing-to-ready transitions/i);
  assert.match(runbook, /existing ready stock-sheet metadata and readiness remain readable unless/i);
});
