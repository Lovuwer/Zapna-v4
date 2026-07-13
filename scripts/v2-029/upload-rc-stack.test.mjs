import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { stringify } from "yaml";

import { verifyComposeModel } from "./upload-rc-stack.ts";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const cliPath = join(repoRoot, "scripts/v2-029/upload-rc-stack.ts");
const activeComposePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.yaml");
const digest = `sha256:${"a".repeat(64)}`;

function service(image, networks) {
  return {
    image: `${image}:1.0@${digest}`,
    environment: {},
    healthcheck: { test: ["CMD", "true"] },
    deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
    networks,
  };
}

function validComposeModel() {
  const services = {
    postgres: service("example/postgres", ["data"]),
    openbao: { ...service("example/openbao", ["kms"]), mem_limit: "1G", memswap_limit: "1G" },
    seaweed: service("example/seaweed", ["data", "kms"]),
    clamd: service("example/clamd", ["data"]),
    "core-test": {
      build: { context: ".", dockerfile: "core.Dockerfile" },
      environment: { AWS_SHARED_CREDENTIALS_FILE: "/run/secrets/upload_s3_credentials" },
      healthcheck: { test: ["CMD", "true"] },
      deploy: { resources: { limits: { cpus: "1", memory: "1G" } } },
      networks: ["data"],
    },
    "storage-provision": service("example/storage-provision", ["data"]),
    "provider-verify": service("example/provider-verify", ["data"]),
  };
  return {
    name: "v2-029-test",
    services,
    networks: { data: { internal: true }, kms: { internal: true } },
  };
}

function failedRuleIDs(model) {
  return verifyComposeModel(model).checks.filter((check) => !check.ok).map((check) => check.rule_id);
}

test("valid Plan 11 topology satisfies the reusable Compose policy", () => {
  const report = verifyComposeModel(validComposeModel());
  assert.equal(report.ok, true, JSON.stringify(report));
  assert.deepEqual(report.failed_rule_ids, []);
});

const mutations = [
  ["forbidden service", "service.forbidden", (model) => { model.services.minio = service("example/minio", ["data"]); }],
  ["missing required service", "service.required", (model) => { delete model.services.seaweed; }],
  ["unpinned image", "image.digest_pinned", (model) => { model.services.openbao.image = "example/openbao:1.0"; }],
  ["published admin port", "service.admin_ports_private", (model) => { model.services.openbao.ports = ["8200:8200"]; }],
  ["host networking", "service.host_network_forbidden", (model) => { model.services.seaweed.network_mode = "host"; }],
  ["shared service network namespace", "service.network_namespace_share_forbidden", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.networks;
    model.services.sidecar.network_mode = "service:seaweed";
  }],
  ["privileged service", "service.privileged_forbidden", (model) => { model.services.seaweed.privileged = true; }],
  ["added Linux capability", "service.cap_add_forbidden", (model) => { model.services.openbao.cap_add = ["IPC_LOCK"]; }],
  ["literal secret environment", "secret.literal_environment_forbidden", (model) => { model.services["core-test"].environment.AWS_SECRET_ACCESS_KEY = "literal"; }],
  ["literal OpenBao unseal share", "secret.literal_environment_forbidden", (model) => { model.services.openbao.environment.OPENBAO_UNSEAL_SHARE = "synthetic-share"; }],
  ["missing healthcheck", "service.healthcheck_required", (model) => { delete model.services.clamd.healthcheck; }],
  ["disabled healthcheck", "service.healthcheck_required", (model) => { model.services.clamd.healthcheck = { disable: true }; }],
  ["additive service without a healthcheck", "service.healthcheck_required", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.healthcheck;
  }],
  ["secret file outside the Compose secret mount", "secret.literal_environment_forbidden", (model) => { model.services["core-test"].environment.AWS_SHARED_CREDENTIALS_FILE = "C:/deployment/credentials"; }],
  ["missing resource limit", "service.resource_limits_required", (model) => { delete model.services.postgres.deploy.resources.limits.memory; }],
  ["additive service without resource limits", "service.resource_limits_required", (model) => {
    model.services.sidecar = service("example/sidecar", ["data"]);
    delete model.services.sidecar.deploy;
  }],
  ["OpenBao swap access", "openbao.swap_forbidden", (model) => { model.services.openbao.memswap_limit = "2G"; }],
  ["OpenBao swap access hidden by zero swappiness", "openbao.swap_forbidden", (model) => { model.services.openbao.memswap_limit = "2G"; model.services.openbao.mem_swappiness = 0; }],
  ["non-internal network", "network.internal_required", (model) => { model.networks.kms.internal = false; }],
  ["wrong data membership", "network.data_membership", (model) => { model.services.postgres.networks = ["kms"]; }],
  ["wrong KMS membership", "network.kms_membership", (model) => { model.services["core-test"].networks = ["data", "kms"]; }],
  ["unlisted service on KMS", "network.kms_membership", (model) => { model.services.intruder = service("example/intruder", ["kms"]); }],
  ["direct core OpenBao dependency", "core_test.openbao_forbidden", (model) => { model.services["core-test"].depends_on = ["openbao"]; }],
];

for (const [name, ruleID, mutate] of mutations) {
  test(`Compose policy rejects ${name}`, () => {
    const model = validComposeModel();
    mutate(model);
    assert.ok(failedRuleIDs(model).includes(ruleID), JSON.stringify(verifyComposeModel(model)));
  });
}

test("CLI renders Compose through Docker and emits a bounded JSON report", async (t) => {
  const docker = spawnSync("docker", ["compose", "version"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(docker.status, 0, "Docker Compose is required for the Plan 11 policy gate");
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-policy-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  await writeFile(composePath, stringify(validComposeModel()), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 0, `${result.stderr}\n${result.stdout}`);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, true);
  assert.deepEqual(report.failed_rule_ids, []);
  assert.deepEqual(new Set(report.service_names), new Set(Object.keys(validComposeModel().services)));
  assert.deepEqual(Object.keys(report).sort(), ["checks", "failed_rule_ids", "image_refs", "ok", "schema_version", "service_names"]);
});

test("CLI rejects KMS reachability inherited through a shared service network namespace", async (t) => {
  const docker = spawnSync("docker", ["compose", "version"], { cwd: repoRoot, encoding: "utf8" });
  assert.equal(docker.status, 0, "Docker Compose is required for the Plan 11 policy gate");
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-namespace-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  const model = validComposeModel();
  model.services.sidecar = service("example/sidecar", ["data"]);
  delete model.services.sidecar.networks;
  model.services.sidecar.network_mode = "service:seaweed";
  await writeFile(composePath, stringify(model), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 1);
  assert.ok(JSON.parse(result.stdout).failed_rule_ids.includes("service.network_namespace_share_forbidden"));
});

test("current active Compose is rejected without exposing its literal secret values", async () => {
  const source = await readFile(activeComposePath, "utf8");
  const secretMatch = source.match(/MINIO_ROOT_PASSWORD:\s*(\S+)/);
  assert.ok(secretMatch);
  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", activeComposePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(result.status, 1);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, false);
  for (const rule of ["service.forbidden", "service.required", "secret.literal_environment_forbidden", "service.resource_limits_required", "network.data_membership"]) {
    assert.ok(report.failed_rule_ids.includes(rule), `${rule}: ${result.stdout}`);
  }
  assert.doesNotMatch(result.stdout + result.stderr, new RegExp(secretMatch[1].replace(/[.*+?^${}()|[\]\\]/g, "\\$&")));
});

test("CLI never interpolates or reports caller environment secrets", async (t) => {
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-interpolation-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  const model = validComposeModel();
  model.services.seaweed.image = `\${REVIEW_SENTINEL}:1.0@${digest}`;
  await writeFile(composePath, stringify(model), "utf8");
  const sentinel = "top-secret-review-sentinel";

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, REVIEW_SENTINEL: sentinel },
  });
  assert.equal(result.status, 1);
  assert.deepEqual(JSON.parse(result.stdout).failed_rule_ids, ["compose.render"]);
  assert.doesNotMatch(result.stdout + result.stderr, new RegExp(sentinel, "i"));
});

test("CLI rejects image interpolation hidden behind a YAML merge", async (t) => {
  const temp = await mkdtemp(join(tmpdir(), "v2-029-compose-merge-"));
  t.after(() => rm(temp, { recursive: true, force: true }));
  const composePath = join(temp, "compose.yaml");
  await writeFile(composePath, [
    "x-seaweed: &seaweed",
    `  image: "\${REVIEW_SENTINEL:-merge-default-secret}:1.0@${digest}"`,
    "  command: [\"true\"]",
    "services:",
    "  seaweed:",
    "    <<: *seaweed",
    "",
  ].join("\n"), "utf8");

  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-compose", "--compose", composePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, REVIEW_SENTINEL: "merged-secret" },
  });
  assert.equal(result.status, 1);
  assert.deepEqual(JSON.parse(result.stdout).failed_rule_ids, ["compose.render"]);
  assert.doesNotMatch(result.stdout + result.stderr, /merged-secret|merge-default-secret/i);
});
