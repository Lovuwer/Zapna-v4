import assert from "node:assert/strict";
import test from "node:test";

import { uploadRCDeploymentSecretEnvironment, uploadRCStartStackSecretMounts } from "./upload-rc-contract.ts";
import { executeStorageProvision } from "./upload-rc-operator.ts";
import { runProductionPreflight, uploadRCPreflightSecretInventory } from "./upload-rc-preflight.ts";

const repoRoot = "/checkout";
const composePath = "/checkout/infra/compose.yaml";

function virtualPreflight(command, overrides = {}) {
  const inventory = uploadRCPreflightSecretInventory[command];
  const environment = {};
  const entries = new Map([
    [repoRoot, { kind: "directory", mode: 0o700 }],
    [composePath, { kind: "file", mode: 0o600 }],
    ["/secure", { kind: "directory", mode: 0o700 }],
  ]);
  for (const secret of inventory) {
    const path = `/secure/${secret}`;
    environment[uploadRCDeploymentSecretEnvironment[secret]] = path;
    entries.set(path, { kind: "file", mode: 0o600, contents: `${secret}-${"x".repeat(64)}\n` });
  }
  const calls = [];
  const dependencies = {
    environment,
    platform: "linux",
    realpath(path) {
      const entry = entries.get(path);
      if (!entry) throw Object.assign(new Error("missing"), { code: "ENOENT" });
      return entry.real ?? path;
    },
    lstat(path) {
      const entry = entries.get(path);
      if (!entry) throw Object.assign(new Error("missing"), { code: "ENOENT" });
      return {
        mode: entry.mode,
        isFile: () => entry.kind === "file",
        isDirectory: () => entry.kind === "directory",
        isSymbolicLink: () => entry.kind === "symlink",
      };
    },
    readFile(path) {
      const entry = entries.get(path);
      if (!entry || entry.kind !== "file") throw Object.assign(new Error("missing"), { code: "ENOENT" });
      return entry.contents;
    },
    run(command) { calls.push(command); return { exitCode: 0, stdout: "{}" }; },
    ...overrides.dependencies,
  };
  return { environment, entries, calls, dependencies, options: { command, composePath, repoRoot, ...overrides.options } };
}

test("production preflight rejects reused database credential paths or values", () => {
  const samePath = virtualPreflight("start-stack");
  samePath.environment.ZAPNA_V2_029_POSTGRES_MIGRATOR_PASSWORD_FILE = "/secure/postgres_app_password";
  assert.throws(() => runProductionPreflight(samePath.options, samePath.dependencies), /operator preflight failed/);
  assert.deepEqual(samePath.calls, []);

  const sameValue = virtualPreflight("start-stack");
  sameValue.entries.get("/secure/postgres_migrator_password").contents = sameValue.entries.get("/secure/postgres_app_password").contents;
  assert.throws(() => runProductionPreflight(sameValue.options, sameValue.dependencies), /operator preflight failed/);
  assert.deepEqual(sameValue.calls, []);
});

test("production preflight keeps an exact phase-specific secret inventory", () => {
  assert.deepEqual(uploadRCPreflightSecretInventory, {
    "start-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
    "provision-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key"],
    "rotate-openbao": ["internal_ca_cert", "openbao_tls_cert", "openbao_tls_key", "openbao_transit_token"],
    "provision-storage": ["internal_ca_cert", "openbao_transit_token", "upload_provider_environment", "seaweed_tls_cert", "seaweed_tls_key", "storage_ingress_tls_cert", "storage_ingress_tls_key"],
    "start-stack": uploadRCStartStackSecretMounts,
    "verify-capabilities": ["internal_ca_cert", "upload_s3_credentials", "upload_provider_environment", "upload_storage_ref_keyring"],
  });
});

test("production preflight rejects a missing required file before Compose render", () => {
  const fixture = virtualPreflight("start-openbao");
  fixture.entries.delete("/secure/internal_ca_cert");
  assert.throws(() => runProductionPreflight(fixture.options, fixture.dependencies), /operator preflight failed/);
  assert.deepEqual(fixture.calls, []);
});

test("production preflight rejects weak POSIX secret permissions", () => {
  const fixture = virtualPreflight("start-openbao");
  fixture.entries.get("/secure/internal_ca_cert").mode = 0o644;
  assert.throws(() => runProductionPreflight(fixture.options, fixture.dependencies), /operator preflight failed/);
  assert.deepEqual(fixture.calls, []);
});

test("production preflight requires owner-read on secrets and owner-write-execute on output parents", () => {
  const unreadable = virtualPreflight("start-openbao");
  unreadable.entries.get("/secure/internal_ca_cert").mode = 0o200;
  assert.throws(() => runProductionPreflight(unreadable.options, unreadable.dependencies), /operator preflight failed/);

  const unwritableParent = virtualPreflight("provision-openbao", { options: { outputAuthorityPath: "/secure/runtime-token" } });
  unwritableParent.entries.get("/secure").mode = 0o500;
  assert.throws(() => runProductionPreflight(unwritableParent.options, unwritableParent.dependencies), /operator preflight failed/);
});

test("production preflight rejects an output parent symlink resolving into checkout", () => {
  const fixture = virtualPreflight("provision-openbao", { options: { outputAuthorityPath: "/secure/runtime-token" } });
  fixture.entries.set("/secure", { kind: "symlink", mode: 0o700, real: "/checkout/escaped" });
  assert.throws(() => runProductionPreflight(fixture.options, fixture.dependencies), /operator preflight failed/);
  assert.deepEqual(fixture.calls, []);
});

test("production preflight performs a real secret-safe Compose render and fails closed", () => {
  const fixture = virtualPreflight("start-openbao", { dependencies: { run(command) { fixture.calls.push(command); return { exitCode: 9, stdout: "secret path sentinel" }; } } });
  assert.throws(() => runProductionPreflight(fixture.options, fixture.dependencies), /operator preflight failed/);
  assert.equal(fixture.calls.length, 1);
  assert.deepEqual(fixture.calls[0].argv.slice(-3), ["config", "--format", "json"]);
  assert.equal(fixture.calls[0].environment.ZAPNA_V2_029_INTERNAL_CA_CERT_FILE, "/secure/internal_ca_cert");
});

test("production preflight validates a secure absent output authority parent", () => {
  const fixture = virtualPreflight("provision-openbao", { options: { outputAuthorityPath: "/secure/runtime-token" } });
  const result = runProductionPreflight(fixture.options, fixture.dependencies);
  assert.equal(result.environment.ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE, "/secure/runtime-token");
  assert.equal(fixture.calls.length, 1);
});

test("OpenBao rotation preflight preserves the prior mounted authority and canonicalizes an absent replacement", () => {
  const fixture = virtualPreflight("rotate-openbao", { options: { outputAuthorityPath: "/secure/runtime-token-next" } });
  const result = runProductionPreflight(fixture.options, fixture.dependencies);
  assert.equal(result.environment.ZAPNA_V2_029_OPENBAO_TRANSIT_TOKEN_FILE, "/secure/openbao_transit_token");
  assert.equal(result.outputAuthorityPath, "/secure/runtime-token-next");
  assert.equal(fixture.calls.length, 1);
});

test("production preflight strips unrelated caller secrets from Compose and operator environments", () => {
  const fixture = virtualPreflight("start-openbao");
  fixture.dependencies.environment.REVIEW_UNRELATED_SECRET = "must-not-reach-docker";
  const result = runProductionPreflight(fixture.options, fixture.dependencies);
  assert.equal(fixture.calls[0].environment.REVIEW_UNRELATED_SECRET, undefined);
  assert.equal(result.environment.REVIEW_UNRELATED_SECRET, undefined);
  assert.equal(result.environment.COMPOSE_DISABLE_ENV_FILE, "1");
});

test("production preflight canonicalizes an outside symlink parent for Compose and persistence", () => {
  const fixture = virtualPreflight("provision-storage", { options: { outputAuthorityPath: "/secure-link/upload-credentials" } });
  fixture.entries.set("/secure-link", { kind: "symlink", mode: 0o777, real: "/secure" });
  const preflight = runProductionPreflight(fixture.options, fixture.dependencies);
  assert.equal(preflight.outputAuthorityPath, "/secure/upload-credentials");
  assert.equal(preflight.environment.ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE, "/secure/upload-credentials");

  const commands = [];
  const writes = [];
  const report = executeStorageProvision({
    composePath,
    credentialsPath: preflight.outputAuthorityPath,
    composeEnvironment: preflight.environment,
  }, {
    secretExists: () => false,
    generateS3Credential: () => ({ accessKey: "A".repeat(20), secretKey: "b".repeat(32) }),
    run(command) { commands.push(command); return { exitCode: 0, stdout: "" }; },
    writeSecretAtomic(path) { writes.push(path); },
    removeSecret() {},
  });
  assert.equal(report.ok, true, JSON.stringify(report));
  assert.deepEqual(writes, ["/secure/upload-credentials"]);
  assert.ok(commands.every((command) => command.environment.ZAPNA_V2_029_UPLOAD_S3_CREDENTIALS_FILE === "/secure/upload-credentials"));
  assert.ok(commands.every((command) => command.environment.REVIEW_UNRELATED_SECRET === undefined));
});
