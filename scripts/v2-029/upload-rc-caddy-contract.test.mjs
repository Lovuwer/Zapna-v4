import assert from "node:assert/strict";
import { randomBytes } from "node:crypto";
import { spawnSync } from "node:child_process";
import { mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test, { after } from "node:test";
import { fileURLToPath } from "node:url";
import { parse } from "yaml";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const composePath = join(repoRoot, "infra/v2-029-upload-evidence/compose.yaml");
const caddyfilePath = join(repoRoot, "infra/v2-029-upload-evidence/storage-ingress/Caddyfile");
const cliPath = join(repoRoot, "scripts/v2-029/upload-rc-stack.ts");
const image = "caddy:2.11.4-alpine@sha256:98eb57d882ccd5213d1688764db10c1ca2c58a1ca3a6717a3411ad798f7a423a";
const healthCommand = [
  "CMD",
  "env",
  "SSL_CERT_FILE=/run/secrets/internal_ca_cert",
  "wget",
  "-q",
  "--spider",
  "https://storage-ingress:8333/healthz",
];
const failureMarker = "zapna_storage_upstream_failure";
const suitePrefix = `v2029-caddy-contract-${randomBytes(4).toString("hex")}`;

function docker(args, options = {}) {
  return spawnSync("docker", args, { cwd: repoRoot, encoding: "utf8", timeout: 120_000, ...options });
}

function requireDocker(args, label) {
  const result = docker(args);
  assert.equal(result.status, 0, `${label}: ${result.stderr}\n${result.stdout}`);
  return result;
}

function removeDockerResource(args) {
  docker(args);
}

function createDockerScope(t) {
  const resources = { containers: [], networks: [], volumes: [] };
  t.after(() => {
    for (const container of resources.containers.toReversed()) removeDockerResource(["rm", "-f", container]);
    for (const network of resources.networks.toReversed()) removeDockerResource(["network", "rm", network]);
    if (resources.volumes.length > 0) removeDockerResource(["volume", "rm", ...resources.volumes.toReversed()]);
  });
  return resources;
}

after(() => {
  for (const [kind, args] of [
    ["containers", ["ps", "-a", "--filter", `name=${suitePrefix}`, "--format", "{{.Names}}"]],
    ["networks", ["network", "ls", "--filter", `name=${suitePrefix}`, "--format", "{{.Name}}"]],
    ["volumes", ["volume", "ls", "--filter", `name=${suitePrefix}`, "--format", "{{.Name}}"]],
  ]) {
    const result = requireDocker(args, `audit leftover ${kind}`);
    assert.equal(result.stdout.trim(), "", `pinned Caddy test leaked ${kind}: ${result.stdout.trim()}`);
  }
});

async function waitForFile(container, path) {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    if (docker(["exec", container, "test", "-s", path]).status === 0) return;
    await new Promise((resolveWait) => setTimeout(resolveWait, 100));
  }
  const logs = docker(["logs", container]);
  assert.fail(`TLS fixture did not initialize: ${logs.stderr}\n${logs.stdout}`);
}

async function createTLSFixture(scope, root, label, certificateName, networkAlias = certificateName) {
  const suffix = randomBytes(5).toString("hex");
  const network = `${suitePrefix}-${label}-net-${suffix}`;
  const container = `${suitePrefix}-${label}-caddy-${suffix}`;
  const dataVolume = `${suitePrefix}-${label}-data-${suffix}`;
  const secretVolume = `${suitePrefix}-${label}-secrets-${suffix}`;
  const fixtureCaddyfile = join(root, `${label}.Caddyfile`);
  await writeFile(fixtureCaddyfile, [
    "{",
    "\tadmin off",
    "}",
    `https://${certificateName}:8333 {`,
    "\ttls internal",
    "\trespond /healthz 200",
    "}",
    "",
  ].join("\n"), "utf8");

  scope.networks.push(network);
  scope.volumes.push(dataVolume, secretVolume);
  scope.containers.push(container);
  requireDocker(["network", "create", network], "create fixture network");
  requireDocker(["volume", "create", dataVolume], "create fixture data volume");
  requireDocker(["volume", "create", secretVolume], "create fixture secret volume");
  requireDocker([
    "run", "-d", "--name", container, "--network", network, "--network-alias", networkAlias,
    "-v", `${dataVolume}:/data`,
    "--mount", `type=bind,src=${fixtureCaddyfile},dst=/etc/caddy/Caddyfile,readonly`,
    image, "caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile",
  ], "start fixture Caddy");
  await waitForFile(container, "/data/caddy/pki/authorities/local/root.crt");
  requireDocker([
    "run", "--rm", "-v", `${dataVolume}:/data:ro`, "-v", `${secretVolume}:/secrets`,
    "--entrypoint", "/bin/sh", image, "-ec",
    "cp /data/caddy/pki/authorities/local/root.crt /secrets/internal_ca_cert && leaf_crt=$(find /data/caddy/certificates/local -type f -name '*.crt' | head -n 1) && leaf_key=$(find /data/caddy/certificates/local -type f -name '*.key' | head -n 1) && test -n \"$leaf_crt\" && test -n \"$leaf_key\" && cp \"$leaf_crt\" /secrets/storage_ingress_tls_cert && cp \"$leaf_key\" /secrets/storage_ingress_tls_key",
  ], "copy fixture TLS authorities");
  return { container, dataVolume, network, secretVolume };
}

function runHealthProbe(network, secretVolume) {
  const [, entrypoint, ...args] = healthCommand;
  return docker([
    "run", "--rm", "--network", network, "-v", `${secretVolume}:/run/secrets:ro`,
    "--entrypoint", entrypoint, image, ...args,
  ]);
}

test("pinned Caddy executes the exact TLS healthcheck and rejects wrong trust or identity", { timeout: 120_000 }, async (t) => {
  assert.equal(docker(["version"]).status, 0, "Docker is required for the pinned Caddy contract");
  const scope = createDockerScope(t);
  const root = await mkdtemp(join(tmpdir(), "v2-029-caddy-health-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const compose = parse(await readFile(composePath, "utf8"));
  assert.deepEqual(compose.services["storage-ingress"].healthcheck.test, healthCommand);

  const correct = await createTLSFixture(scope, root, "correct", "storage-ingress");
  const wrongCA = await createTLSFixture(scope, root, "wrong-ca", "wrong-ca-source");
  const wrongIdentity = await createTLSFixture(scope, root, "wrong-identity", "wrong-storage-ingress", "storage-ingress");
  assert.equal(runHealthProbe(correct.network, correct.secretVolume).status, 0, "correct private CA and storage-ingress identity must pass");
  assert.notEqual(runHealthProbe(correct.network, wrongCA.secretVolume).status, 0, "unrelated private CA must fail");
  assert.notEqual(runHealthProbe(wrongIdentity.network, wrongIdentity.secretVolume).status, 0, "wrong server identity must fail");
});

test("Caddy verifier enforces a single redacted upstream-error logger", { timeout: 120_000 }, async (t) => {
  const verified = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-caddy-config", "--caddyfile", caddyfilePath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
  });
  assert.equal(verified.status, 0, `${verified.stderr}\n${verified.stdout}`);
  const report = JSON.parse(verified.stdout);
  assert.equal(report.ok, true);
  assert.deepEqual(report.failed_rule_ids, []);
  assert.deepEqual(Object.keys(report).sort(), ["checks", "failed_rule_ids", "ok", "schema_version"]);

  const root = await mkdtemp(join(tmpdir(), "v2-029-caddy-policy-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const source = await readFile(caddyfilePath, "utf8");
  for (const [name, mutation, ruleID] of [
    ["default duplicate", (value) => value.replace("exclude http.log.error", "exclude http.log.unrelated"), "caddy.error_logger_single"],
    ["request context", (value) => value.replace("request delete", "request replace redacted"), "caddy.error_logger_request_redacted"],
    ["missing marker", (value) => value.replace(`event ${failureMarker}`, "event wrong_failure_marker"), "caddy.error_logger_marker_bounded"],
  ]) {
    const path = join(root, `${name.replaceAll(" ", "-")}.Caddyfile`);
    await writeFile(path, mutation(source), "utf8");
    const rejected = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "verify-caddy-config", "--caddyfile", path, "--report", "json"], { cwd: repoRoot, encoding: "utf8" });
    assert.equal(rejected.status, 1, name);
    assert.ok(JSON.parse(rejected.stdout).failed_rule_ids.includes(ruleID), `${name}: ${rejected.stdout}`);
  }
});

test("pinned Caddy emits one bounded failure signal without request sentinels", { timeout: 120_000 }, async (t) => {
  const scope = createDockerScope(t);
  const root = await mkdtemp(join(tmpdir(), "v2-029-caddy-logs-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  const fixture = await createTLSFixture(scope, root, "failure-log", "storage-ingress");
  requireDocker(["rm", "-f", fixture.container], "stop certificate fixture");

  const suffix = randomBytes(5).toString("hex");
  const container = `${suitePrefix}-safe-caddy-${suffix}`;
  const unavailableUpstream = `${suitePrefix}-unavailable-seaweed-${suffix}`;
  scope.containers.push(unavailableUpstream, container);
  requireDocker([
    "run", "-d", "--name", unavailableUpstream, "--network", fixture.network, "--network-alias", "seaweed",
    "--entrypoint", "/bin/sh", image, "-ec", "exec sleep 120",
  ], "start unavailable upstream fixture");
  requireDocker([
    "run", "-d", "--name", container, "--network", fixture.network, "--network-alias", "storage-ingress",
    "-v", `${fixture.secretVolume}:/run/secrets:ro`,
    "--mount", `type=bind,src=${caddyfilePath},dst=/etc/caddy/Caddyfile,readonly`,
    image, "caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile",
  ], "start production Caddy config");

  let ready = false;
  for (let attempt = 0; attempt < 30; attempt += 1) {
    if (runHealthProbe(fixture.network, fixture.secretVolume).status === 0) {
      ready = true;
      break;
    }
    await new Promise((resolveWait) => setTimeout(resolveWait, 100));
  }
  assert.equal(ready, true, `production Caddy did not become ready: ${docker(["logs", container]).stderr}`);
  const sentinels = [
    "object-path-sentinel-029",
    "query-authority-sentinel-029",
    "authorization-sentinel-029",
    "cookie-sentinel-029",
    "signed-header-sentinel-029",
  ];
  const request = docker([
    "run", "--rm", "--network", fixture.network, "-v", `${fixture.secretVolume}:/run/secrets:ro`,
    "--entrypoint", "/bin/sh", image, "-ec",
    `SSL_CERT_FILE=/run/secrets/internal_ca_cert exec wget -q -O /dev/null --header 'Authorization: Bearer ${sentinels[2]}' --header 'Cookie: session=${sentinels[3]}' --header 'X-Amz-Security-Token: ${sentinels[4]}' 'https://storage-ingress:8333/${sentinels[0]}?X-Amz-Credential=${sentinels[1]}'`,
  ]);
  assert.notEqual(request.status, 0, "missing upstream must fail");
  await new Promise((resolveWait) => setTimeout(resolveWait, 250));
  const logsResult = requireDocker(["logs", container], "read Caddy logs");
  const logs = `${logsResult.stdout}\n${logsResult.stderr}`;
  const errorEvents = logs.split(/\r?\n/).filter((line) => line.includes('"logger":"http.log.error"'));
  assert.equal(errorEvents.length, 1, logs);
  const event = JSON.parse(errorEvents[0]);
  assert.equal(event.event, failureMarker);
  assert.ok(typeof event.msg === "string" && event.msg.length <= 256);
  assert.equal(event.status, 502);
  assert.equal(event.request, undefined);
  for (const sentinel of sentinels) assert.doesNotMatch(logs, new RegExp(sentinel, "i"));
});
