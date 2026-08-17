import { randomUUID } from "node:crypto";
import { mkdtemp, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import path from "node:path";
import { runProcess } from "./process.mjs";

export class RetainedWorker {
  constructor(repoRoot, options = {}) {
    this.repoRoot = repoRoot;
    this.platform = options.platform ?? process.platform;
    this.wrapper = path.join(repoRoot, ".codex", "skills", "zapna-cloud-worker", "scripts", "worker.ps1");
    this.shell = this.platform === "win32" ? "pwsh.exe" : "pwsh";
    this.gcloud = this.platform === "win32" ? "gcloud.cmd" : "gcloud";
    this.temporaryRoot = options.temporaryRoot ?? tmpdir();
    this.remote = validateRemote(options.remote);
    this.processRunner = options.processRunner ?? runProcess;
    this.windowsGcloud = undefined;
  }

  async status() {
    const result = this.remote
      ? await this.invokeGcloud([
          "compute",
          "instances",
          "describe",
          this.remote.instance,
          `--project=${this.remote.project}`,
          `--zone=${this.remote.zone}`,
          "--format=value(status)",
        ])
      : await this.invoke(["status"]);
    const remoteStatus = result.stdout.trim();
    const status = this.remote && remoteStatus === "TERMINATED" ? "STOPPED" : remoteStatus;
    if (!/^[A-Z_]+$/.test(status)) throw new Error("worker status response was invalid");
    return status;
  }

  async ensureRunning() {
    const before = await this.status();
    if (before === "RUNNING") return { status: before, started: false };
    if (before !== "STOPPED") {
      throw new Error(`retained worker cannot be started from status ${before}`);
    }
    let result;
    if (this.remote) {
      await this.invokeGcloud([
          "compute",
          "instances",
          "start",
          this.remote.instance,
          `--project=${this.remote.project}`,
          `--zone=${this.remote.zone}`,
          "--quiet",
        ]);
      result = { stdout: `${await this.status()}\n` };
    } else {
      result = await this.invoke(["start"]);
    }
    const after = result.stdout.trim().split(/\r?\n/).at(-1);
    if (after !== "RUNNING") throw new Error("retained worker did not reach RUNNING");
    return { status: after, started: true, reason: "unexpectedly_stopped" };
  }

  async run(remoteCommand) {
    if (typeof remoteCommand !== "string" || remoteCommand.trim() === "") {
      throw new Error("remote command is required");
    }
    if (this.remote) {
      const command = this.remote.sudo
        ? `sudo -- bash -c ${shellQuote(remoteCommand)}`
        : remoteCommand;
      return await this.invokeRemoteCommand(command);
    }
    return await this.invoke(["run", "-RemoteCommand", remoteCommand]);
  }

  async ensureOpenBaoUnsealed(deployment) {
    if (!deployment.openbao_container || !deployment.openbao_unseal_file) {
      return { configured: false, was_sealed: false, unsealed: false };
    }
    const container = safeShellAtom(deployment.openbao_container, "openbao_container");
    const unsealFile = safeAbsoluteRemotePath(deployment.openbao_unseal_file);
    const command = [
      "set -eu",
      `test -f ${shellQuote(unsealFile)}`,
      `test "$(stat -c '%a' ${shellQuote(unsealFile)})" = 400`,
      `status="$(docker exec ${shellQuote(container)} bao status -format=json 2>/dev/null || true)"`,
      'if printf \'%s\' "$status" | grep -Eq \'"initialized"[[:space:]]*:[[:space:]]*true\''
        + ' && printf \'%s\' "$status" | grep -Eq \'"sealed"[[:space:]]*:[[:space:]]*true\'; then was_sealed=true;'
        + ` docker exec -i ${shellQuote(container)} bao operator unseal -format=json < ${shellQuote(unsealFile)}`
        + ' | grep -Eq \'"sealed"[[:space:]]*:[[:space:]]*false\';'
        + ' else was_sealed=false; fi',
      `status="$(docker exec ${shellQuote(container)} bao status -format=json 2>/dev/null)"`,
      'printf \'%s\' "$status" | grep -Eq \'"initialized"[[:space:]]*:[[:space:]]*true\'',
      'printf \'%s\' "$status" | grep -Eq \'"sealed"[[:space:]]*:[[:space:]]*false\'',
      'printf \'openbao_was_sealed=%s\\nopenbao_unsealed=yes\\n\' "$was_sealed"',
    ].join("; ");
    const result = await this.run(command);
    const output = result.stdout.trim().split(/\r?\n/);
    const wasSealed = output.includes("openbao_was_sealed=true");
    if (!output.includes("openbao_unsealed=yes")) {
      throw new Error("OpenBao did not reach the unsealed state");
    }
    return { configured: true, was_sealed: wasSealed, unsealed: true };
  }

  async probeRuntime(deployment, runtimeIdentity) {
    const project = safeShellAtom(deployment.compose_project, "compose_project");
    const image = safeShellAtom(deployment.core_image_ref, "core_image_ref");
    const runtimeFile = safeAbsoluteRemotePath(deployment.runtime_identity_file);
    const imageDigest = safeShellAtom(runtimeIdentity.image_digest, "runtime.image_digest");
    const migrationHead = safeShellAtom(runtimeIdentity.migration_head, "runtime.migration_head");
    const configurationDigest = safeShellAtom(
      runtimeIdentity.configuration_digest,
      "runtime.configuration_digest",
    );
    const command = [
      "set -eu",
      `test "$(wc -l < ${shellQuote(runtimeFile)} | tr -d ' ')" = 3`,
      `grep -Fqx -- ${shellQuote(`image_digest=${imageDigest}`)} ${shellQuote(runtimeFile)}`,
      `grep -Fqx -- ${shellQuote(`migration_head=${migrationHead}`)} ${shellQuote(runtimeFile)}`,
      `grep -Fqx -- ${shellQuote(`configuration_digest=${configurationDigest}`)} ${shellQuote(runtimeFile)}`,
      `test "$(docker inspect --format '{{index .Config.Labels \"com.docker.compose.project\"}}' ${shellQuote(deployment.core_container)})" = ${shellQuote(project)}`,
      `test "$(docker image inspect --format '{{.Id}}' ${shellQuote(image)})" = ${shellQuote(imageDigest)}`,
      `test "$(docker inspect --format '{{.Image}}' ${shellQuote(deployment.core_container)})" = ${shellQuote(imageDigest)}`,
      `docker inspect --format '{{.State.Health.Status}}' ${shellQuote(deployment.core_container)}`,
    ].join("; ");
    const result = await this.run(command);
    const health = result.stdout.trim().split(/\r?\n/).at(-1);
    if (health !== "healthy") throw new Error("retained Core container is not healthy");
    return { health, worker: "RUNNING", runtime_identity_verified: true };
  }

  async rebindCore(deployment) {
    const snapshot = safeAbsoluteRemotePath(deployment.snapshot_root);
    const compose = safeAbsoluteRemotePath(deployment.compose_file);
    const project = safeShellAtom(deployment.compose_project, "compose_project");
    const files = [compose, ...(deployment.compose_overrides ?? []).map(safeAbsoluteRemotePath)];
    const composeArgs = files.map((file) => `-f ${shellQuote(file)}`).join(" ");
    const envArgs = (deployment.env_files ?? [])
      .map(safeAbsoluteRemotePath)
      .map((file) => `--env-file ${shellQuote(file)}`)
      .join(" ");
    const command = [
      "set -eu",
      `test -d ${shellQuote(snapshot)}`,
      `cd ${shellQuote(snapshot)}`,
      `docker compose --project-name ${shellQuote(project)} ${envArgs} ${composeArgs} up --no-deps -d --wait core`,
      `docker compose --project-name ${shellQuote(project)} ${envArgs} ${composeArgs} up --no-deps -d --wait variant-cache`,
    ].join("; ");
    await this.run(command);
  }

  async provisionStaff(deployment, remoteInputFile) {
    const project = safeShellAtom(deployment.compose_project, "compose_project");
    const compose = safeAbsoluteRemotePath(deployment.compose_file);
    const input = safeAbsoluteRemotePath(remoteInputFile);
    const files = [compose, ...(deployment.compose_overrides ?? []).map(safeAbsoluteRemotePath)];
    const composeArgs = files.map((file) => `-f ${shellQuote(file)}`).join(" ");
    const envArgs = (deployment.env_files ?? [])
      .map(safeAbsoluteRemotePath)
      .map((file) => `--env-file ${shellQuote(file)}`)
      .join(" ");
    const command = [
      "set -eu",
      `test -f ${shellQuote(input)}`,
      `docker compose --project-name ${shellQuote(project)} ${envArgs} ${composeArgs} exec -T core /usr/local/bin/run-staff-provision.sh < ${shellQuote(input)}`,
    ].join("; ");
    const result = await this.run(command);
    return parseSafeStaffResult(result.stdout);
  }

  async provisionStaffFresh(deployment, remoteInputFile) {
    const project = safeShellAtom(deployment.compose_project, "compose_project");
    const compose = safeAbsoluteRemotePath(deployment.compose_file);
    const input = safeAbsoluteRemotePath(remoteInputFile);
    const operationID = randomUUID();
    const temporary = safeAbsoluteRemotePath(`${input}.golden-${operationID}.json`);
    const files = [compose, ...(deployment.compose_overrides ?? []).map(safeAbsoluteRemotePath)];
    const composeArgs = files.map((file) => `-f ${shellQuote(file)}`).join(" ");
    const envArgs = (deployment.env_files ?? [])
      .map(safeAbsoluteRemotePath)
      .map((file) => `--env-file ${shellQuote(file)}`)
      .join(" ");
    const rewrite = Buffer.from([
      "import json, os, sys",
      "source, destination, operation_id = sys.argv[1:]",
      "with open(source, encoding='utf-8') as handle:",
      "    value = json.load(handle)",
      "value['operation_id'] = operation_id",
      "payload = (json.dumps(value, separators=(',', ':')) + '\\n').encode()",
      "descriptor = os.open(destination, os.O_WRONLY | os.O_CREAT | os.O_EXCL, 0o600)",
      "with os.fdopen(descriptor, 'wb') as handle:",
      "    handle.write(payload)",
    ].join("\n")).toString("base64");
    const command = [
      "set -eu",
      `test -f ${shellQuote(input)}`,
      `temporary=${shellQuote(temporary)}`,
      'trap \'rm -f "$temporary"\' EXIT',
      `python3 -c "import base64;exec(base64.b64decode('${rewrite}'))" ${shellQuote(input)} "$temporary" ${shellQuote(operationID)}`,
      `docker compose --project-name ${shellQuote(project)} ${envArgs} ${composeArgs} exec -T core /usr/local/bin/run-staff-provision.sh < "$temporary"`,
    ].join("; ");
    const result = await this.run(command);
    return parseSafeStaffResult(result.stdout);
  }

  async invoke(args) {
    return await this.processRunner(this.shell, ["-NoProfile", "-NonInteractive", "-File", this.wrapper, ...args], {
      cwd: this.repoRoot,
      capture: true,
    });
  }

  async invokeGcloud(args) {
    let command = this.gcloud;
    let invocationArgs = args;
    if (this.platform === "win32") {
      const invocation = await this.resolveWindowsGcloud();
      command = invocation.command;
      invocationArgs = [...invocation.prefixArgs, ...args];
    }
    return await this.processRunner(command, invocationArgs, {
      cwd: this.repoRoot,
      capture: true,
      shell: false,
    });
  }

  async invokeRemoteCommand(command) {
    const temporary = await mkdtemp(path.join(this.temporaryRoot, "zapna-golden-gcloud-"));
    const flagsFile = path.join(temporary, "flags.json");
    await writeFile(flagsFile, JSON.stringify({ "--command": command }), {
      encoding: "utf8",
      mode: 0o600,
    });
    try {
      return await this.invokeGcloud([
        "compute",
        "ssh",
        this.remote.instance,
        `--project=${this.remote.project}`,
        `--zone=${this.remote.zone}`,
        "--tunnel-through-iap",
        "--quiet",
        `--flags-file=${flagsFile}`,
      ]);
    } finally {
      await rm(temporary, { recursive: true, force: true });
    }
  }

  async resolveWindowsGcloud() {
    if (this.windowsGcloud) return this.windowsGcloud;
    const windowsPath = path.win32;
    const located = await this.processRunner("where.exe", [this.gcloud], {
      cwd: this.repoRoot,
      capture: true,
      shell: false,
    });
    const launcher = located.stdout
      .split(/\r?\n/)
      .map((entry) => entry.trim())
      .find(
        (entry) =>
          windowsPath.isAbsolute(entry) && windowsPath.basename(entry).toLowerCase() === "gcloud.cmd",
      );
    if (!launcher) throw new Error("Google Cloud CLI launcher was not found");
    const sdkRoot = windowsPath.resolve(windowsPath.dirname(launcher), "..");
    this.windowsGcloud = {
      command: windowsPath.join(sdkRoot, "platform", "bundledpython", "python.exe"),
      prefixArgs: ["-S", windowsPath.join(sdkRoot, "lib", "gcloud.py")],
    };
    return this.windowsGcloud;
  }
}

function parseSafeStaffResult(stdout) {
  const value = JSON.parse(stdout.trim().split(/\r?\n/).at(-1));
  const result = {
    actor_id: value.actor_id,
    tenant_id: value.tenant_id,
    store_id: value.store_id,
    outlet_id: value.outlet_id,
    role: value.role,
    state: value.state,
  };
  for (const [key, entry] of Object.entries(result)) {
    if (typeof entry !== "string" || entry.trim() === "") throw new Error(`staff provisioning omitted ${key}`);
  }
  return result;
}

function safeShellAtom(value, field) {
  if (typeof value !== "string" || !/^[a-z0-9@._:/+-]{1,240}$/i.test(value)) {
    throw new Error(`deployment.${field} is invalid`);
  }
  return value;
}

function safeAbsoluteRemotePath(value) {
  if (typeof value !== "string" || !/^\/[a-z0-9._/+:-]{1,400}$/i.test(value)) {
    throw new Error("deployment remote path is invalid");
  }
  return value;
}

function shellQuote(value) {
  return `'${String(value).replaceAll("'", "'\"'\"'")}'`;
}

function validateRemote(remote) {
  if (remote === undefined) return undefined;
  if (!remote || typeof remote !== "object") {
    throw new Error("deployment.remote must be an object");
  }
  if (!/^[a-z][a-z0-9-]{4,62}[a-z0-9]$/.test(remote.project ?? "")) {
    throw new Error("deployment.remote.project is invalid");
  }
  if (!/^[a-z]+-[a-z0-9]+[0-9]-[a-z]$/.test(remote.zone ?? "")) {
    throw new Error("deployment.remote.zone is invalid");
  }
  if (!/^[a-z](?:[-a-z0-9]{0,61}[a-z0-9])?$/.test(remote.instance ?? "")) {
    throw new Error("deployment.remote.instance is invalid");
  }
  if (remote.sudo !== undefined && typeof remote.sudo !== "boolean") {
    throw new Error("deployment.remote.sudo must be boolean");
  }
  return {
    project: remote.project,
    zone: remote.zone,
    instance: remote.instance,
    sudo: remote.sudo === true,
  };
}
