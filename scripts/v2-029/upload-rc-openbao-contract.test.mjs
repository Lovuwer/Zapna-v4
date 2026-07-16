import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import { dirname, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { classifyOpenBaoAccessor, parseOpenBaoCredential, parseOpenBaoRuntimeAccessor, parseOpenBaoTransitCiphertext } from "./upload-rc-openbao.ts";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const openBaoConfig = resolve(repoRoot, "infra/v2-029-upload-evidence/openbao");
const pinnedImage = "quay.io/openbao/openbao:2.5.5@sha256:e59b4c73cfce6875363d25548222819433c6ce0af9c6d3ec9ede220e905723f9";

function docker(args, options = {}) {
  return spawnSync("docker", args, {
    cwd: repoRoot,
    encoding: "utf8",
    shell: false,
    timeout: 30_000,
    ...options,
  });
}

function requireSuccess(result, label) {
  assert.equal(result.error, undefined, `${label} could not execute`);
  assert.equal(result.status, 0, `${label} exited ${result.status}`);
  return result.stdout;
}

function operator(container, action, input) {
  return requireSuccess(docker([
    "exec", "-i",
    "-e", "BAO_ADDR=http://127.0.0.1:8200",
    container,
    "/bin/sh", "/openbao/config/operator-command.sh", action,
  ], { input }), `OpenBao ${action}`);
}

test("pinned OpenBao 2.5.5 lookup-accessor response satisfies the production TTL classifier", { timeout: 120_000 }, async (t) => {
  const suffix = randomBytes(6).toString("hex");
  const container = `zapna-v2-029-openbao-contract-${suffix}`;
  const rootToken = `probe-root-token-${suffix}`;
  const operationID = `probe-operation-${suffix}`;
  t.after(() => requireSuccess(docker(["rm", "-f", container]), "pinned OpenBao cleanup"));

  requireSuccess(docker([
    "run", "-d", "--name", container,
    "--user", "openbao", "--cap-drop=ALL",
    "--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=16m",
    "--entrypoint", "bao",
    "--mount", `type=bind,src=${openBaoConfig},dst=/openbao/config,readonly`,
    "-e", `BAO_DEV_ROOT_TOKEN_ID=${rootToken}`,
    "-e", "BAO_DEV_LISTEN_ADDRESS=0.0.0.0:8200",
    pinnedImage, "server", "-dev",
  ]), "pinned OpenBao start");

  let ready = false;
  for (let attempt = 0; attempt < 50; attempt += 1) {
    const status = docker(["exec", "-e", "BAO_ADDR=http://127.0.0.1:8200", "-e", `BAO_TOKEN=${rootToken}`, container, "bao", "status"]);
    if (status.status === 0) {
      ready = true;
      break;
    }
    await new Promise((resolveDelay) => setTimeout(resolveDelay, 100));
  }
  assert.equal(ready, true, "pinned OpenBao did not become ready");

  const provisioner = parseOpenBaoCredential(operator(container, "create-provisioner", `${rootToken}\n${operationID}\n`));
  assert.notEqual(provisioner, undefined, "real provisioner response must contain a credential");
  const provisionerLookup = operator(container, "lookup-accessor", `${rootToken}\n${provisioner.accessor}\n`);
  assert.equal(classifyOpenBaoAccessor(provisionerLookup, "provisioner", provisioner.accessor, operationID), "match");

  const runtime = parseOpenBaoCredential(operator(container, "provision-runtime", `${provisioner.token}\n${operationID}\n`));
  assert.notEqual(runtime, undefined, "real runtime response must contain a credential");
  const runtimeLookup = operator(container, "lookup-accessor", `${rootToken}\n${runtime.accessor}\n`);
  const lookupData = JSON.parse(runtimeLookup).data;
  assert.equal(lookupData.creation_ttl, 2_592_000);
  assert.equal(lookupData.explicit_max_ttl, 2_592_000);
  assert.deepEqual(lookupData.meta, { zapna_operation: operationID, zapna_scope: "v2-029-runtime" });
  assert.equal(classifyOpenBaoAccessor(runtimeLookup, "runtime", runtime.accessor, operationID), "match");
  assert.equal(parseOpenBaoRuntimeAccessor(operator(container, "lookup-token", `${rootToken}\n${runtime.token}\n`)), runtime.accessor);
  assert.match(parseOpenBaoTransitCiphertext(operator(container, "verify-runtime", `${runtime.token}\n`)) ?? "", /^vault:v1:/);
});

test("pinned OpenBao 2.5.5 blocks generate-root while sealed and permits init only after threshold unseal", { timeout: 120_000 }, async (t) => {
  const suffix = randomBytes(6).toString("hex");
  const container = `zapna-v2-029-openbao-sealed-${suffix}`;
  const address = "http://127.0.0.1:8200";
  const environment = ["-e", `BAO_ADDR=${address}`];
  const configuration = JSON.stringify({
    storage: { file: { path: "/openbao/file" } },
    listener: { tcp: { address: "0.0.0.0:8200", tls_disable: true, disable_unauthed_generate_root_endpoints: false } },
    ui: false,
  });
  t.after(() => requireSuccess(docker(["rm", "-f", container]), "sealed OpenBao cleanup"));

  requireSuccess(docker([
    "run", "-d", "--name", container,
    "--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=16m",
    "-e", `BAO_LOCAL_CONFIG=${configuration}`,
    pinnedImage, "server",
  ]), "sealed OpenBao start");

  let ready = false;
  for (let attempt = 0; attempt < 50; attempt += 1) {
    const status = docker(["exec", ...environment, container, "bao", "status", "-format=json"]);
    if (status.status === 2) {
      ready = true;
      break;
    }
    await new Promise((resolveDelay) => setTimeout(resolveDelay, 100));
  }
  assert.equal(ready, true, "sealed OpenBao did not become ready");

  const initialization = JSON.parse(requireSuccess(docker([
    "exec", ...environment, container, "bao", "operator", "init", "-key-shares=1", "-key-threshold=1", "-format=json",
  ]), "sealed OpenBao initialization"));
  const unsealKey = initialization.unseal_keys_b64?.[0];
  const initialRootToken = initialization.root_token;
  assert.match(unsealKey ?? "", /^[A-Za-z0-9+/=]{16,4096}$/);
  assert.match(initialRootToken ?? "", /^[A-Za-z0-9._-]{16,4096}$/);

  const initiallyUnsealed = JSON.parse(requireSuccess(docker([
    "exec", "-i", ...environment, container, "bao", "write", "-format=json", "sys/unseal", "key=-",
  ], { input: unsealKey }), "initial threshold unseal"));
  assert.equal(initiallyUnsealed.sealed ?? initiallyUnsealed.data?.sealed, false);

  const otp = requireSuccess(docker([
    "exec", ...environment, container, "bao", "operator", "generate-root", "-generate-otp",
  ]), "generate-root OTP").trim();
  assert.match(otp, /^[A-Za-z0-9+/=]{16,4096}$/);
  requireSuccess(docker([
    "exec", ...environment, "-e", `BAO_TOKEN=${initialRootToken}`, container, "bao", "operator", "seal",
  ]), "OpenBao reseal");
  const sealedAttempt = docker([
    "exec", ...environment, container, "bao", "operator", "generate-root", "-init", `-otp=${otp}`, "-format=json",
  ]);
  assert.notEqual(sealedAttempt.status, 0, "generate-root unexpectedly initialized while sealed");

  const unsealed = JSON.parse(requireSuccess(docker([
    "exec", "-i", ...environment, container, "bao", "write", "-format=json", "sys/unseal", "key=-",
  ], { input: unsealKey }), "threshold unseal"));
  assert.equal(unsealed.sealed ?? unsealed.data?.sealed, false);
  const status = JSON.parse(requireSuccess(docker([
    "exec", ...environment, container, "bao", "status", "-format=json",
  ]), "unsealed status"));
  assert.equal(status.sealed, false);

  const generated = JSON.parse(requireSuccess(docker([
    "exec", ...environment, container, "bao", "operator", "generate-root", "-init", `-otp=${otp}`, "-format=json",
  ]), "unsealed generate-root initialization"));
  assert.equal(generated.started, true);
  requireSuccess(docker([
    "exec", ...environment, container, "bao", "operator", "generate-root", "-cancel", "-format=json",
  ]), "generate-root cancellation");
});

test("pinned OpenBao user owns only its bounded ephemeral staging tmpfs", { timeout: 120_000 }, () => {
  const tmpfs = "/tmp:rw,noexec,nosuid,nodev,size=16m,mode=1770,uid=100,gid=1000";
  const hardened = [
    "run", "--rm", "--read-only", "--cap-drop=ALL",
    "--security-opt", "no-new-privileges:true", "--tmpfs", tmpfs,
  ];
  requireSuccess(docker([
    ...hardened, "--user", "100:1000", "--entrypoint", "/bin/sh", pinnedImage,
    "-ec", "mkdir -m 0700 /tmp/openbao-root-pgp && test -d /tmp/openbao-root-pgp && rmdir /tmp/openbao-root-pgp",
  ]), "OpenBao staging tmpfs owner proof");

  const unrelated = docker([
    ...hardened, "--user", "101:1001", "--entrypoint", "/bin/sh", pinnedImage,
    "-ec", "mkdir /tmp/unrelated-staging",
  ]);
  assert.equal(unrelated.error, undefined, "unrelated-user proof could not execute");
  assert.notEqual(unrelated.status, 0, "unrelated user unexpectedly gained tmpfs write authority");
});
