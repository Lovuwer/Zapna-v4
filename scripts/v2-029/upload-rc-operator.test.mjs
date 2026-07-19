import assert from "node:assert/strict";
import { existsSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const cliPath = join(repoRoot, "scripts/v2-029/upload-rc-stack.ts");
const operationID = "review-operation-id-0001";

function accessorList(accessors) {
  return JSON.stringify({ data: { keys: accessors } });
}

function accessorLookup(kind, accessor, operation = operationID, overrides = {}) {
  const runtime = kind === "runtime";
  return JSON.stringify({ data: {
    accessor,
    path: runtime ? "auth/token/create/zapna-v2-029-upload-runtime" : "auth/token/create",
    policies: [runtime ? "zapna-v2-029-upload-runtime" : "zapna-v2-029-upload-provision"],
    orphan: true,
    creation_ttl: runtime ? 2592000 : 900,
    explicit_max_ttl: runtime ? 2592000 : 900,
    renewable: false,
    meta: { zapna_scope: runtime ? "v2-029-runtime" : "v2-029-provisioner", zapna_operation: operation },
    ...overrides,
  } });
}

function successfulOpenBaoRunner({ calls = [], provisioner, runtime, unsealAfter, onAction } = {}) {
  const provisionerCredential = provisioner ?? { token: "provisioner-token-sentinel-value", accessor: "provisioner-accessor-sentinel" };
  const runtimeCredential = runtime ?? { token: "runtime-token-sentinel-value", accessor: "runtime-accessor-sentinel-value" };
  let listCount = 0;
  let activeOperation = operationID;
  return (command) => {
    calls.push(command);
    const action = command.argv.at(-1);
    if (["create-provisioner", "provision-runtime"].includes(action)) activeOperation = command.input?.split("\n")[1] ?? activeOperation;
    const overridden = onAction?.(action, command, listCount);
    if (overridden !== undefined) return overridden;
    if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ data: { sealed: unsealAfter !== undefined && command.input !== unsealAfter } }) };
    if (action === "list-accessors") {
      listCount += 1;
      const values = listCount === 1 ? ["existing-root-accessor"] : listCount === 2 ? ["existing-root-accessor", provisionerCredential.accessor] : ["existing-root-accessor", provisionerCredential.accessor, runtimeCredential.accessor];
      return { exitCode: 0, stdout: accessorList(values) };
    }
    if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisionerCredential) };
    if (action === "provision-runtime") return { exitCode: 0, stdout: JSON.stringify(runtimeCredential) };
    if (action === "lookup-accessor") {
      const accessor = command.input.split("\n").at(-1);
      return { exitCode: 0, stdout: accessorLookup(accessor === runtimeCredential.accessor ? "runtime" : "provisioner", accessor, activeOperation) };
    }
    return { exitCode: 0, stdout: "" };
  };
}

test("operator start-openbao plan starts and verifies only the KMS phase boundary", async () => {
  const { buildOperatorCommandPlan } = await import("./upload-rc-operator.ts");
  const composePath = resolve("infra/v2-029-upload-evidence/compose.yaml");
  assert.deepEqual(buildOperatorCommandPlan("start-openbao", { composePath }), [
    {
      phase_id: "openbao.started",
      executable: "docker",
      argv: ["compose", "--profile", "operator-bootstrap", "-f", composePath, "up", "-d", "--wait", "openbao"],
    },
    {
      phase_id: "openbao.zero_swap_verified",
      executable: "docker",
      argv: ["compose", "--profile", "operator-bootstrap", "-f", composePath, "exec", "-T", "openbao", "/bin/sh", "-ec", 'test "$(cat /sys/fs/cgroup/memory.swap.current)" = 0 && test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0'],
    },
  ]);
});

test("operator plans share one Compose target builder for multiple files and an isolated project", async () => {
  const { buildOperatorCommandPlan } = await import("./upload-rc-operator.ts");
  const base = resolve("infra/v2-029-upload-evidence/compose.yaml");
  const override = resolve("infra/v2-029-upload-evidence/compose.test.yaml");
  const [start] = buildOperatorCommandPlan("start-openbao", {
    composePath: base,
    composePaths: [base, override],
    projectName: "zapna-v2-029-synthetic-0123456789ab",
  });
  assert.deepEqual(start.argv.slice(0, 10), [
    "compose", "--project-name", "zapna-v2-029-synthetic-0123456789ab",
    "--profile", "operator-bootstrap", "-f", base, "-f", override, "up",
  ]);
});

test("verify-capabilities runs the verifier without starting dependency services", async () => {
  const { buildOperatorCommandPlan } = await import("./upload-rc-operator.ts");
  const composePath = resolve("infra/v2-029-upload-evidence/compose.yaml");
  assert.deepEqual(buildOperatorCommandPlan("verify-capabilities", { composePath }), [{
    phase_id: "capabilities.verified",
    executable: "docker",
    argv: ["compose", "--profile", "verification", "-f", composePath, "run", "--no-deps", "--rm", "provider-verify"],
  }]);
});

test("operator plans convert a thrown runner into a bounded failed phase", async () => {
  const { executeOperatorPlan } = await import("./upload-rc-operator.ts");
  const report = executeOperatorPlan("start-stack", { composePath: resolve("infra/v2-029-upload-evidence/compose.yaml") }, () => {
    throw new Error("secret-bearing synthetic error");
  });
  assert.equal(report.ok, false);
  assert.deepEqual(report.failed_phase_ids, ["stack.started"]);
  assert.doesNotMatch(JSON.stringify(report), /secret-bearing/);
});

test("start-stack includes the long-running core and authenticated edge", async () => {
  const { buildOperatorCommandPlan } = await import("./upload-rc-operator.ts");
  const composePath = resolve("infra/v2-029-upload-evidence/compose.yaml");
  const [start] = buildOperatorCommandPlan("start-stack", { composePath });
  assert.deepEqual(start.argv.slice(-7), ["--wait", "postgres", "seaweed", "storage-ingress", "clamd", "core", "variant-cache"]);
});

test("start-openbao blocks when the runtime cgroup reports non-zero swap", async () => {
  const { executeOperatorPlan } = await import("./upload-rc-operator.ts");
  const calls = [];
  const report = executeOperatorPlan("start-openbao", { composePath: resolve("infra/v2-029-upload-evidence/compose.yaml") }, (command) => {
    calls.push(command.phase_id);
    return { exitCode: command.phase_id === "openbao.zero_swap_verified" ? 9 : 0, stdout: "" };
  });
  assert.equal(report.ok, false);
  assert.deepEqual(calls, ["openbao.started", "openbao.zero_swap_verified"]);
  assert.deepEqual(report.failed_phase_ids, ["openbao.zero_swap_verified"]);
});

test("OpenBao provisioning output race unseals and revokes the attended root without overwrite", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const writes = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-existing-runtime-token"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    secretExists: () => true,
    run(command) {
      calls.push(command);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (command.argv.at(-1) === "revoke-self") return { exitCode: 0, stdout: "" };
      throw new Error("state race must not invoke another OpenBao action");
    },
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(report.failed_phase_ids, ["openbao.runtime_token_absent"]);
  assert.deepEqual(writes, []);
  assert.equal(calls.filter((call) => call.phase_id === "openbao.unsealed").length, 1);
  assert.equal(calls.filter((call) => call.argv.at(-1) === "revoke-self").length, 1);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.initial_root_revoked" && phase.ok));
});

test("OpenBao rotation proves the replacement and retires the exact prior accessor", async () => {
  const { executeOpenBaoRotation } = await import("./upload-rc-operator.ts");
  const calls = [];
  const writes = [];
  const priorToken = "prior-runtime-token-sentinel-value";
  const priorAccessor = "prior-runtime-accessor-sentinel";
  const replacement = { token: "replacement-runtime-token-value", accessor: "replacement-runtime-accessor-value" };
  let listCount = 0;
  const report = executeOpenBaoRotation({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    currentRuntimeTokenPath: resolve(tmpdir(), "v2-029-current-runtime-token"),
    nextRuntimeTokenPath: resolve(tmpdir(), "v2-029-next-runtime-token"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "recovery-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    secretExists: (path) => path.endsWith("current-runtime-token"),
    readRuntimeToken: () => priorToken,
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "lookup-token") return { exitCode: 0, stdout: accessorLookup("runtime", priorAccessor, "prior-operation-id-0001") };
      if (action === "list-accessors") {
        listCount += 1;
        return { exitCode: 0, stdout: accessorList(listCount === 1 ? [priorAccessor, "recovery-root-accessor"] : [priorAccessor, "recovery-root-accessor", replacement.accessor]) };
      }
      if (action === "provision-runtime") return { exitCode: 0, stdout: JSON.stringify(replacement) };
      if (action === "lookup-accessor") return { exitCode: 0, stdout: accessorLookup("runtime", replacement.accessor) };
      if (action === "verify-runtime") return { exitCode: 0, stdout: JSON.stringify({ data: { ciphertext: "vault:v1:cHJvYmU=" } }) };
      return { exitCode: 0, stdout: "" };
    },
  });

  assert.equal(report.ok, true, JSON.stringify(report));
  assert.deepEqual(writes, [{ path: resolve(tmpdir(), "v2-029-next-runtime-token"), value: `${replacement.token}\n` }]);
  assert.deepEqual(calls.filter((call) => call.argv.at(-1) === "revoke-accessor").map((call) => call.input), [
    `recovery-root-token-sentinel-value\n${priorAccessor}`,
  ]);
  assert.equal(calls.find((call) => call.argv.at(-1) === "lookup-token")?.input, `recovery-root-token-sentinel-value\n${priorToken}`);
  assert.equal(calls.filter((call) => call.argv.at(-1) === "revoke-self").length, 1);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.replacement_runtime_verified" && phase.ok));
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.prior_runtime_revoked" && phase.ok));
  assert.doesNotMatch(JSON.stringify({ calls: calls.map(({ executable, argv }) => ({ executable, argv })), report }), new RegExp(`${priorToken}|${replacement.token}|recovery-root-token`));
});

test("OpenBao rotation reports prior or root revocation uncertainty and still attempts root cleanup", async () => {
  const { executeOpenBaoRotation } = await import("./upload-rc-operator.ts");
  const calls = [];
  const priorAccessor = "prior-runtime-accessor-sentinel";
  const replacement = { token: "replacement-runtime-token-value", accessor: "replacement-runtime-accessor-value" };
  let listCount = 0;
  const report = executeOpenBaoRotation({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    currentRuntimeTokenPath: resolve(tmpdir(), "v2-029-current-runtime-token-fail"),
    nextRuntimeTokenPath: resolve(tmpdir(), "v2-029-next-runtime-token-fail"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "recovery-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    secretExists: (path) => path.includes("current-runtime-token"),
    readRuntimeToken: () => "prior-runtime-token-sentinel-value",
    writeSecretAtomic() {},
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "lookup-token") return { exitCode: 0, stdout: accessorLookup("runtime", priorAccessor, "prior-operation-id-0001") };
      if (action === "list-accessors") {
        listCount += 1;
        return { exitCode: 0, stdout: accessorList(listCount === 1 ? [priorAccessor] : [priorAccessor, replacement.accessor]) };
      }
      if (action === "provision-runtime") return { exitCode: 0, stdout: JSON.stringify(replacement) };
      if (action === "lookup-accessor") return { exitCode: 0, stdout: accessorLookup("runtime", replacement.accessor) };
      if (action === "verify-runtime") return { exitCode: 0, stdout: JSON.stringify({ data: { ciphertext: "vault:v1:cHJvYmU=" } }) };
      if (action === "revoke-accessor" || action === "revoke-self") return { exitCode: 9, stdout: "" };
      return { exitCode: 0, stdout: "" };
    },
  });

  assert.equal(report.ok, false);
  assert.ok(report.failed_phase_ids.includes("openbao.prior_runtime_revoked"));
  assert.ok(report.failed_phase_ids.includes("openbao.recovery_root_revoked"));
  assert.equal(calls.filter((call) => call.argv.at(-1) === "revoke-self").length, 1);
});

test("OpenBao rotation state races still unseal and revoke the attended recovery root", async () => {
  const { executeOpenBaoRotation } = await import("./upload-rc-operator.ts");
  for (const race of ["current-missing", "next-existing"]) {
    const calls = [];
    const report = executeOpenBaoRotation({
      composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
      currentRuntimeTokenPath: resolve(tmpdir(), `v2-029-current-${race}`),
      nextRuntimeTokenPath: resolve(tmpdir(), `v2-029-next-${race}`),
      attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "recovery-root-token-sentinel-value" },
    }, {
      readRuntimeToken() { throw new Error("state race must stop before token read"); },
      secretExists(path) {
        if (race === "current-missing") return false;
        return true;
      },
      writeSecretAtomic() { throw new Error("state race must not persist"); },
      run(command) {
        calls.push(command);
        if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
        if (command.argv.at(-1) === "revoke-self") return { exitCode: 0, stdout: "" };
        throw new Error("state race must not invoke another OpenBao action");
      },
    });
    assert.equal(report.ok, false, race);
    assert.equal(calls.filter((call) => call.phase_id === "openbao.unsealed").length, 1, race);
    assert.equal(calls.filter((call) => call.argv.at(-1) === "revoke-self").length, 1, race);
    assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.recovery_root_revoked" && phase.ok), race);
    assert.ok(report.failed_phase_ids.includes(race === "current-missing" ? "openbao.prior_runtime_present" : "openbao.replacement_runtime_absent"), race);
  }
});

test("concurrent same-role OpenBao workflows ignore and never revoke other operation accessors", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const ownProvisioner = { token: "own-provisioner-token-value", accessor: "own-provisioner-accessor" };
  const ownRuntime = { token: "own-runtime-token-value", accessor: "own-runtime-accessor-value" };
  const otherProvisioner = "other-provisioner-accessor";
  const otherRuntime = "other-runtime-accessor-value";
  let listCount = 0;
  const calls = [];
  const writes = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-concurrent"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") {
        listCount += 1;
        const values = listCount === 1
          ? ["existing-root-accessor"]
          : listCount === 2
            ? ["existing-root-accessor", otherProvisioner, ownProvisioner.accessor]
            : ["existing-root-accessor", otherProvisioner, ownProvisioner.accessor, otherRuntime, ownRuntime.accessor];
        return { exitCode: 0, stdout: accessorList(values) };
      }
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(ownProvisioner) };
      if (action === "provision-runtime") return { exitCode: 0, stdout: JSON.stringify(ownRuntime) };
      if (action === "lookup-accessor") {
        const accessor = command.input.split("\n").at(-1);
        const kind = [otherRuntime, ownRuntime.accessor].includes(accessor) ? "runtime" : "provisioner";
        const operation = [otherProvisioner, otherRuntime].includes(accessor) ? "other-operation-id-0002" : operationID;
        return { exitCode: 0, stdout: accessorLookup(kind, accessor, operation) };
      }
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
  });
  assert.equal(report.ok, true, JSON.stringify(report));
  assert.equal(writes.length, 1);
  const revokedInputs = calls.filter((call) => call.argv.at(-1) === "revoke-accessor").map((call) => call.input);
  assert.ok(revokedInputs.some((input) => input.endsWith(ownProvisioner.accessor)));
  assert.ok(revokedInputs.every((input) => !input.endsWith(otherProvisioner) && !input.endsWith(otherRuntime)));
  assert.ok(calls.filter((call) => ["create-provisioner", "provision-runtime"].includes(call.argv.at(-1))).every((call) => call.input.endsWith(`\n${operationID}`)));
});

test("malformed same-operation OpenBao authority is revoked before root authority is released", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const provisioner = { token: "own-provisioner-token-value", accessor: "own-provisioner-accessor" };
  const malformedAccessor = "malformed-operation-accessor";
  let listCount = 0;
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-malformed-operation"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") return { exitCode: 0, stdout: accessorList(++listCount === 1 ? ["existing-root-accessor"] : ["existing-root-accessor", provisioner.accessor, malformedAccessor]) };
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "lookup-accessor") {
        const accessor = command.input.split("\n").at(-1);
        return { exitCode: 0, stdout: accessorLookup("provisioner", accessor, operationID, accessor === malformedAccessor ? { policies: ["wrong-policy"] } : {}) };
      }
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist malformed authority"); },
  });
  assert.equal(report.ok, false);
  const cleanup = calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1)));
  assert.deepEqual(cleanup.map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-accessor", "revoke-self"]);
  assert.deepEqual(new Set(cleanup.slice(0, 2).map((call) => call.input.split("\n").at(-1))), new Set([provisioner.accessor, malformedAccessor]));
});

test("unrelated and unknown OpenBao accessors are never rollback targets and unknown binding retains root", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const provisioner = { token: "own-provisioner-token-value", accessor: "own-provisioner-accessor" };
  const unrelatedAccessor = "unrelated-operation-accessor";
  const unknownAccessor = "unknown-operation-accessor";
  let listCount = 0;
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-unknown-operation"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") return { exitCode: 0, stdout: accessorList(++listCount === 1 ? ["existing-root-accessor"] : ["existing-root-accessor", provisioner.accessor, unrelatedAccessor, unknownAccessor]) };
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "lookup-accessor") {
        const accessor = command.input.split("\n").at(-1);
        if (accessor === unrelatedAccessor) return { exitCode: 0, stdout: accessorLookup("provisioner", accessor, "other-operation-id-0002") };
        if (accessor === unknownAccessor) return { exitCode: 0, stdout: JSON.stringify({ data: { accessor, path: "auth/token/create-orphan" } }) };
        return { exitCode: 0, stdout: accessorLookup("provisioner", accessor) };
      }
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist uncertain authority"); },
  });
  assert.equal(report.ok, false);
  const revoked = calls.filter((call) => call.argv.at(-1) === "revoke-accessor").map((call) => call.input.split("\n").at(-1));
  assert.deepEqual(revoked, [provisioner.accessor]);
  assert.equal(calls.some((call) => call.argv.at(-1) === "revoke-self"), false);
});

test("provisioner create-response accessor remains rollback-owned when lookup claims another operation", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const provisioner = { token: "response-owned-provisioner-token", accessor: "response-owned-provisioner-accessor" };
  const concurrent = "concurrent-provisioner-accessor";
  let listCount = 0;
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-provisioner-response-disagreement"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") {
        listCount += 1;
        return { exitCode: 0, stdout: accessorList(listCount === 1 ? ["existing-root-accessor"] : ["existing-root-accessor", concurrent, provisioner.accessor]) };
      }
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "lookup-accessor") {
        const accessor = command.input.split("\n").at(-1);
        return { exitCode: 0, stdout: accessorLookup("provisioner", accessor, "other-operation-id-0002") };
      }
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist disputed authority"); },
  });

  assert.equal(report.ok, false);
  const cleanup = calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1)));
  assert.deepEqual(cleanup.map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-self"]);
  assert.equal(cleanup[0].input.split("\n").at(-1), provisioner.accessor);
  assert.equal(cleanup.some((call) => call.input?.endsWith(concurrent)), false);
});

test("runtime response-owned cleanup failure revokes provisioner but retains root and concurrent authority", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const provisioner = { token: "response-runtime-provisioner-token", accessor: "response-runtime-provisioner-accessor" };
  const runtime = { token: "response-owned-runtime-token-value", accessor: "response-owned-runtime-accessor" };
  const concurrent = "concurrent-runtime-accessor-value";
  let listCount = 0;
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-runtime-response-disagreement"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") {
        listCount += 1;
        const accessors = listCount === 1
          ? ["existing-root-accessor"]
          : listCount === 2
            ? ["existing-root-accessor", provisioner.accessor]
            : ["existing-root-accessor", provisioner.accessor, concurrent, runtime.accessor];
        return { exitCode: 0, stdout: accessorList(accessors) };
      }
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "provision-runtime") return { exitCode: 0, stdout: JSON.stringify(runtime) };
      if (action === "lookup-accessor") {
        const accessor = command.input.split("\n").at(-1);
        if (accessor === provisioner.accessor) return { exitCode: 0, stdout: accessorLookup("provisioner", accessor) };
        return { exitCode: 0, stdout: accessorLookup("runtime", accessor, "other-operation-id-0002") };
      }
      if (action === "revoke-accessor" && command.input.endsWith(runtime.accessor)) return { exitCode: 9, stdout: "" };
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist disputed authority"); },
  });

  assert.equal(report.ok, false);
  const cleanup = calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1)));
  assert.deepEqual(cleanup.map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-accessor"]);
  assert.deepEqual(cleanup.map((call) => call.input.split("\n").at(-1)), [runtime.accessor, provisioner.accessor]);
  assert.equal(cleanup.some((call) => call.input?.endsWith(concurrent)), false);
  assert.equal(calls.some((call) => call.argv.at(-1) === "revoke-self"), false);
});

test("OpenBao lease constants match production maximum and both token requests", async () => {
  const { openBaoTokenLeaseContract } = await import("./upload-rc-openbao.ts");
  assert.deepEqual(openBaoTokenLeaseContract, {
    provisioner: { duration: "15m", seconds: 900 },
    runtime: { duration: "720h", seconds: 2592000 },
  });
  const configuration = readFileSync(resolve("infra/v2-029-upload-evidence/openbao/openbao.hcl"), "utf8");
  const operator = readFileSync(resolve("infra/v2-029-upload-evidence/openbao/operator-command.sh"), "utf8");
  assert.match(configuration, /default_lease_ttl\s*=\s*"168h"/);
  assert.match(configuration, /max_lease_ttl\s*=\s*"720h"/);
  assert.match(configuration, /disable_unauthed_generate_root_endpoints\s*=\s*true/);
  assert.match(operator, /token create[^\n]*-ttl=15m[^\n]*-explicit-max-ttl=15m/);
  assert.match(operator, /token_explicit_max_ttl=720h/);
  assert.match(operator, /token create[^\n]*-ttl=720h[^\n]*-explicit-max-ttl=720h/);
  assert.doesNotMatch(operator, /8760h|31536000/);
});

test("OpenBao operation binding trusts the documented lookup-accessor data.meta shape only", async () => {
  const { classifyOpenBaoAccessor } = await import("./upload-rc-openbao.ts");
  const accessor = "runtime-accessor-sentinel-value";
  const official = accessorLookup("runtime", accessor, operationID);
  const undocumentedAlias = official.replace('"meta":', '"metadata":');
  assert.equal(classifyOpenBaoAccessor(official, "runtime", accessor, operationID), "match");
  assert.equal(classifyOpenBaoAccessor(undocumentedAlias, "runtime", accessor, operationID), "unknown");
});

test("lost OpenBao runtime response revokes the exact new orphan by accessor before root", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const root = "initial-root-token-sentinel-value";
  const provisioner = { token: "provisioner-token-sentinel-value", accessor: "provisioner-accessor-sentinel" };
  const runtimeAccessor = "runtime-accessor-lost-response";
  const calls = [];
  let listCount = 0;
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-lost-response"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: root },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      calls.push(command);
      const action = command.argv.at(-1);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") {
        listCount += 1;
        return { exitCode: 0, stdout: accessorList(listCount === 1 ? ["existing-root-accessor"] : listCount === 2 ? ["existing-root-accessor", provisioner.accessor] : ["existing-root-accessor", provisioner.accessor, runtimeAccessor]) };
      }
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "provision-runtime") return { exitCode: 0, stdout: "{" };
      if (action === "lookup-accessor") return { exitCode: 0, stdout: accessorLookup(command.input.endsWith(runtimeAccessor) ? "runtime" : "provisioner", command.input.split("\n").at(-1)) };
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist a lost response"); },
  });
  assert.equal(report.ok, false);
  const cleanup = calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1)));
  assert.deepEqual(cleanup.map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-accessor", "revoke-self"]);
  assert.ok(cleanup[0].input.endsWith(runtimeAccessor));
  assert.ok(cleanup[1].input.endsWith(provisioner.accessor));
  const publicShape = JSON.stringify({ calls: calls.map(({ argv }) => argv), report });
  for (const secret of [root, provisioner.token, provisioner.accessor, runtimeAccessor]) assert.doesNotMatch(publicShape, new RegExp(secret));
});

test("OpenBao retains root when a lost runtime response cannot be completely reconciled", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const provisioner = { token: "provisioner-token-sentinel-value", accessor: "provisioner-accessor-sentinel" };
  let listCount = 0;
  const actions = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-uncertain-response"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    generateOperationID: () => operationID,
    run(command) {
      const action = command.argv.at(-1);
      actions.push(action);
      if (command.phase_id === "openbao.unsealed") return { exitCode: 0, stdout: JSON.stringify({ sealed: false }) };
      if (action === "list-accessors") {
        listCount += 1;
        if (listCount === 3) return { exitCode: 9, stdout: "" };
        return { exitCode: 0, stdout: accessorList(listCount === 1 ? ["existing-root-accessor"] : ["existing-root-accessor", provisioner.accessor]) };
      }
      if (action === "create-provisioner") return { exitCode: 0, stdout: JSON.stringify(provisioner) };
      if (action === "lookup-accessor") return { exitCode: 0, stdout: accessorLookup("provisioner", provisioner.accessor) };
      if (action === "provision-runtime") return { exitCode: 0, stdout: "{" };
      return { exitCode: 0, stdout: "" };
    },
    writeSecretAtomic() { throw new Error("must not persist a lost response"); },
  });
  assert.equal(report.ok, false);
  assert.equal(actions.includes("revoke-self"), false);
  assert.ok(report.failed_phase_ids.includes("openbao.runtime_authority_reconciled"));
});

test("OpenBao provisioning keeps attended secrets off argv and persists only the runtime token", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const sentinels = {
    shareOne: "share-one-secret-sentinel",
    shareTwo: "share-two-secret-sentinel",
    root: "root-token-secret-sentinel",
    provisioner: "provisioner-token-secret-sentinel",
    runtime: "runtime-token-secret-sentinel",
    accessor: "runtime-accessor-secret-sentinel",
  };
  const calls = [];
  const writes = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token"),
    attendedInput: { unseal_shares: [sentinels.shareOne, sentinels.shareTwo], initial_root_token: sentinels.root },
  }, {
    run: successfulOpenBaoRunner({ calls, provisioner: { token: sentinels.provisioner, accessor: "provisioner-accessor-secret-sentinel" }, runtime: { token: sentinels.runtime, accessor: sentinels.accessor }, unsealAfter: sentinels.shareTwo }),
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
  });

  assert.equal(report.ok, true, JSON.stringify(report));
  const unsealCalls = calls.filter((call) => call.phase_id === "openbao.unsealed");
  assert.equal(unsealCalls.length, 2);
  for (const call of unsealCalls) {
    assert.deepEqual(call.argv.slice(-5), ["bao", "write", "-format=json", "sys/unseal", "key=-"]);
    assert.ok([sentinels.shareOne, sentinels.shareTwo].includes(call.input));
  }
  assert.deepEqual(writes, [{ path: resolve(tmpdir(), "v2-029-runtime-token"), value: `${sentinels.runtime}\n` }]);
  for (const call of calls.filter(({ argv }) => argv.includes("/openbao/config/operator-command.sh"))) {
    const helperIndex = call.argv.indexOf("/openbao/config/operator-command.sh");
    assert.equal(call.argv[helperIndex - 1], "/bin/sh");
  }
  const publicShape = JSON.stringify({ calls: calls.map(({ executable, argv }) => ({ executable, argv })), report });
  for (const secret of Object.values(sentinels)) assert.doesNotMatch(publicShape, new RegExp(secret));
  assert.deepEqual(Object.keys(report).sort(), ["command", "failed_phase_ids", "ok", "phases", "schema_version"]);
  assert.deepEqual(calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1))).map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-self"]);
});

test("OpenBao controller revokes provisioner and root when a helper throws", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const writes = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-throw"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ calls, onAction(action) { if (action === "provision-runtime") throw new Error("synthetic runner failure"); } }),
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(writes, []);
  assert.deepEqual(calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1))).map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-accessor", "revoke-self"]);
});

test("OpenBao controller attempts root revocation when provisioner creation throws", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-create-throw"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ calls, onAction(action, _command, listCount) {
      if (action === "create-provisioner") throw new Error("synthetic create failure");
      if (action === "list-accessors" && listCount === 1) return { exitCode: 0, stdout: accessorList(["existing-root-accessor"]) };
    } }),
    writeSecretAtomic() {},
  });
  assert.equal(report.ok, false);
  assert.equal(calls.filter((call) => call.argv.at(-1) === "revoke-self").length, 1);
});

test("OpenBao cleanup failures are reported and block token persistence", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const writes = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-revoke-fail"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ calls, onAction(action, command) {
      if (action === "revoke-accessor" && command.input.endsWith("provisioner-accessor-sentinel")) return { exitCode: 9, stdout: "" };
    } }),
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
  });
  assert.equal(report.ok, false);
  assert.ok(report.failed_phase_ids.includes("openbao.provisioner_revoked"));
  assert.deepEqual(calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1))).map((call) => call.argv.at(-1)), ["revoke-accessor", "revoke-accessor"]);
  assert.deepEqual(writes, []);
});

test("OpenBao write failure revokes the unpersisted runtime accessor and then root", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-write-fail"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ calls }),
    writeSecretAtomic() { throw new Error("synthetic write failure"); },
  });
  assert.equal(report.ok, false);
  const cleanupActions = calls.filter((call) => ["revoke-accessor", "revoke-self"].includes(call.argv.at(-1))).map((call) => call.argv.at(-1));
  assert.deepEqual(cleanupActions, ["revoke-accessor", "revoke-accessor", "revoke-self"]);
  assert.match(calls.filter((call) => call.argv.at(-1) === "revoke-accessor").at(-1).input, /^initial-root-token-sentinel-value\nruntime-accessor-sentinel-value$/);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.runtime_token_rolled_back" && phase.ok));
});

test("OpenBao removes a partial runtime-token target before reporting persistence failure", async (t) => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const directory = await mkdtemp(join(tmpdir(), "v2-029-partial-token-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const target = join(directory, "runtime-token");
  const calls = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: target,
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ calls }),
    writeSecretAtomic(path) {
      writeFileSync(path, "revoked-runtime-token-sentinel", { mode: 0o600 });
      throw new Error("synthetic post-link failure");
    },
    removeSecret(path) { rmSync(path, { force: true }); },
  });
  assert.equal(report.ok, false);
  assert.equal(existsSync(target), false);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.runtime_token_partial_removed" && phase.ok));
  assert.ok(calls.some((call) => call.argv.at(-1) === "revoke-accessor" && call.input.endsWith("runtime-accessor-sentinel-value")));
});

test("OpenBao reports a partial runtime-token removal failure explicitly", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-partial-remove-fail"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner(),
    writeSecretAtomic() { throw new Error("synthetic post-link failure"); },
    removeSecret() { throw new Error("synthetic cleanup failure"); },
  });
  assert.equal(report.ok, false);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.runtime_token_partial_removed" && !phase.ok));
});

test("atomic secret persistence removes a linked target on post-link failure and fsyncs its directory", async () => {
  const { writeSecretAtomic } = await import("./upload-rc-secrets.ts");
  const events = [];
  let linked = false;
  assert.throws(() => writeSecretAtomic("/canonical/runtime-token", "runtime-token-value\n", {
    platform: "linux",
    realpath(path) { return path; },
    open(path, flags) { events.push(["open", path, flags]); return path === "/canonical" ? 22 : 11; },
    writeFile(descriptor) { events.push(["write", descriptor]); },
    fsync(descriptor) { events.push(["fsync", descriptor]); },
    close(descriptor) { events.push(["close", descriptor]); },
    link(_source, target) { linked = true; events.push(["link", target]); },
    remove(path) {
      events.push(["remove", path]);
      if (linked && path.includes(".tmp-")) throw new Error("synthetic temp cleanup failure");
      if (path === "/canonical/runtime-token") linked = false;
    },
  }), /synthetic temp cleanup failure/);
  assert.equal(linked, false);
  assert.ok(events.some((event) => event[0] === "fsync" && event[1] === 22), JSON.stringify(events));
  assert.ok(events.some((event) => event[0] === "remove" && event[1] === "/canonical/runtime-token"), JSON.stringify(events));
});

test("OpenBao retains a persisted runtime token when root revocation is uncertain", async () => {
  const { executeOpenBaoProvision } = await import("./upload-rc-operator.ts");
  const removals = [];
  const report = executeOpenBaoProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    runtimeTokenPath: resolve(tmpdir(), "v2-029-runtime-token-uncertain"),
    attendedInput: { unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: "initial-root-token-sentinel-value" },
  }, {
    run: successfulOpenBaoRunner({ onAction(action) { if (action === "revoke-self") return { exitCode: 9, stdout: "" }; } }),
    writeSecretAtomic() {},
    removeSecret(path) { removals.push(path); },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(removals, []);
  assert.ok(report.phases.some((phase) => phase.phase_id === "openbao.initial_root_revoked" && !phase.ok));
});

test("storage provisioning generates one credential authority and removes it on failure", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const accessKey = "ACCESSKEYSENTINEL0001";
  const secretKey = "secret-key-sentinel-value-0000000000000000";
  const writes = [];
  const removals = [];
  const calls = [];
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-upload-credentials"),
  }, {
    generateS3Credential: () => ({ accessKey, secretKey }),
    writeSecretAtomic(path, value) { writes.push({ path, value }); },
    removeSecret(path) { removals.push(path); },
    run(command) {
      calls.push(command);
      return command.argv.includes("storage-provision") ? { exitCode: 9, stdout: "" } : { exitCode: 0, stdout: "" };
    },
  });

  assert.equal(report.ok, false);
  assert.deepEqual(removals, []);
  assert.equal(writes.length, 0);
  const publicShape = JSON.stringify({ calls: calls.map(({ executable, argv }) => ({ executable, argv })), report });
  assert.doesNotMatch(publicShape, new RegExp(`${accessKey}|${secretKey}`));
  assert.deepEqual(calls.map((call) => call.phase_id), [
    "storage.production_prebootstrap_stopped",
    "storage.production_prebootstrap_removed",
    "storage.bootstrap_started",
    "storage.policy_applied",
    "storage.bootstrap_stopped",
    "storage.bootstrap_removed",
  ]);
});

test("storage provisioning removes the credential authority when a runner throws", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const removals = [];
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-upload-credentials-throw"),
  }, {
    generateS3Credential: () => ({ accessKey: "ACCESSKEYSENTINEL0002", secretKey: "secret-key-sentinel-value-0000000000000001" }),
    writeSecretAtomic() {},
    removeSecret(path) { removals.push(path); },
    run(command) {
      if (command.phase_id === "storage.bootstrap_started") throw new Error("synthetic runner failure");
      return { exitCode: 0, stdout: "" };
    },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(removals, []);
});

test("storage provisioning refuses to rotate an existing credential authority", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  let generated = false;
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-existing-upload-credentials"),
  }, {
    secretExists: () => true,
    generateS3Credential() { generated = true; return { accessKey: "ACCESSKEYSENTINEL0005", secretKey: "secret-key-sentinel-value-0000000000000004" }; },
    writeSecretAtomic() {},
    removeSecret() {},
    run(command) { calls.push(command); return { exitCode: 0, stdout: "" }; },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(report.failed_phase_ids, ["storage.credential_absent"]);
  assert.equal(generated, false);
  assert.deepEqual(calls, []);
});

test("storage bootstrap refuses to start when production volume owners cannot be removed", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  let written = false;
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-upload-credentials-volume-owner"),
  }, {
    secretExists: () => false,
    generateS3Credential: () => ({ accessKey: "ACCESSKEYSENTINEL0006", secretKey: "secret-key-sentinel-value-0000000000000005" }),
    writeSecretAtomic() { written = true; },
    removeSecret() {},
    run(command) {
      calls.push(command);
      return command.phase_id === "storage.production_prebootstrap_removed" ? { exitCode: 9, stdout: "" } : { exitCode: 0, stdout: "" };
    },
  });
  assert.equal(report.ok, false);
  assert.equal(written, false);
  assert.deepEqual(calls.map((call) => call.phase_id), ["storage.production_prebootstrap_stopped", "storage.production_prebootstrap_removed"]);
});

test("storage provisioning removes the isolated bootstrap phase before exposing production storage", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const events = [];
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-upload-credentials-success"),
  }, {
    generateS3Credential: () => ({ accessKey: "ACCESSKEYSENTINEL0003", secretKey: "secret-key-sentinel-value-0000000000000002" }),
    writeSecretAtomic(path, value) { events.push({ kind: "write", path, value }); },
    removeSecret() {},
    run(command) { calls.push(command); events.push({ kind: "command", phase: command.phase_id }); return { exitCode: 0, stdout: "" }; },
  });
  assert.equal(report.ok, true, JSON.stringify(report));
  assert.deepEqual(calls.map((call) => call.phase_id), [
    "storage.production_prebootstrap_stopped",
    "storage.production_prebootstrap_removed",
    "storage.bootstrap_started",
    "storage.policy_applied",
    "storage.bootstrap_stopped",
    "storage.bootstrap_removed",
    "storage.production_started",
  ]);
  assert.deepEqual(calls.at(-1).argv.slice(-5), ["up", "-d", "--wait", "seaweed", "storage-ingress"]);
  assert.deepEqual(events.map((event) => event.kind === "command" ? event.phase : event.kind), [
    "storage.production_prebootstrap_stopped",
    "storage.production_prebootstrap_removed",
    "storage.bootstrap_started",
    "storage.policy_applied",
    "storage.bootstrap_stopped",
    "storage.bootstrap_removed",
    "write",
    "storage.production_started",
  ]);
  assert.match(events.find((event) => event.kind === "write").value, /^\[default\]\naws_access_key_id=[A-Z0-9]+\naws_secret_access_key=[A-Za-z0-9_-]+\n$/);
});

test("storage production start failure stops partial services before deleting credentials", async () => {
  const { executeStorageProvision } = await import("./upload-rc-operator.ts");
  const calls = [];
  const removals = [];
  const report = executeStorageProvision({
    composePath: resolve("infra/v2-029-upload-evidence/compose.yaml"),
    credentialsPath: resolve(tmpdir(), "v2-029-upload-credentials-partial"),
  }, {
    generateS3Credential: () => ({ accessKey: "ACCESSKEYSENTINEL0004", secretKey: "secret-key-sentinel-value-0000000000000003" }),
    writeSecretAtomic() {},
    removeSecret(path) { removals.push(path); },
    run(command) {
      calls.push(command);
      return command.phase_id === "storage.production_started" ? { exitCode: 9, stdout: "" } : { exitCode: 0, stdout: "" };
    },
  });
  assert.equal(report.ok, false);
  assert.deepEqual(calls.slice(-3).map((call) => call.phase_id), ["storage.production_started", "storage.production_stopped", "storage.production_removed"]);
  assert.deepEqual(removals, [resolve(tmpdir(), "v2-029-upload-credentials-partial")]);
});

test("production operator CLI fails closed on Windows without exposing existing authorities", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-029-operator-cli-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const runtimeTokenPath = join(directory, "runtime-token");
  const storageCredentialPath = join(directory, "storage-credential");
  await writeFile(runtimeTokenPath, "existing-runtime-authority\n", { mode: 0o600 });
  await writeFile(storageCredentialPath, "existing-storage-authority\n", { mode: 0o600 });
  const rootSentinel = "initial-root-token-sentinel-value";
  const openbao = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "provision-openbao", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--runtime-token", runtimeTokenPath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    input: JSON.stringify({ unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: rootSentinel }),
    shell: false,
  });
  assert.equal(openbao.status, 1);
  assert.deepEqual(JSON.parse(openbao.stdout).failed_phase_ids, ["operator.preflight"]);
  assert.doesNotMatch(openbao.stdout + openbao.stderr, new RegExp(rootSentinel));

  const rotation = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "rotate-openbao", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--next-runtime-token", join(directory, "runtime-token-next"), "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    input: JSON.stringify({ unseal_shares: ["unseal-share-sentinel-value"], initial_root_token: rootSentinel }),
    shell: false,
  });
  assert.equal(rotation.status, 1);
  assert.deepEqual(JSON.parse(rotation.stdout).failed_phase_ids, ["operator.preflight"]);
  assert.doesNotMatch(rotation.stdout + rotation.stderr, new RegExp(rootSentinel));

  const storage = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "provision-storage", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--credentials", storageCredentialPath, "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    shell: false,
  });
  assert.equal(storage.status, 1);
  assert.deepEqual(JSON.parse(storage.stdout).failed_phase_ids, ["operator.preflight"]);
  assert.doesNotMatch(storage.stdout + storage.stderr, /existing-storage-authority/);
});

test("real operator CLI rejects oversized attended input with a bounded report", async (t) => {
  const directory = await mkdtemp(join(tmpdir(), "v2-029-operator-oversized-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  const result = spawnSync(process.execPath, ["--experimental-strip-types", cliPath, "provision-openbao", "--compose", "infra/v2-029-upload-evidence/compose.yaml", "--runtime-token", join(directory, "runtime-token"), "--report", "json"], {
    cwd: repoRoot,
    encoding: "utf8",
    input: "X".repeat(64 * 1024 + 1),
    shell: false,
  });
  assert.equal(result.status, 1);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, false);
  assert.doesNotMatch(result.stdout + result.stderr, /X{16}/);
});
