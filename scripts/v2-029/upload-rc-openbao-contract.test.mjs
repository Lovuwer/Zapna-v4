import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { randomBytes } from "node:crypto";
import { dirname, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

import { classifyOpenBaoAccessor, parseOpenBaoCredential } from "./upload-rc-openbao.ts";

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
});
