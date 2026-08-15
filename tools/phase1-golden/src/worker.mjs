import path from "node:path";
import { runProcess } from "./process.mjs";

export class RetainedWorker {
  constructor(repoRoot) {
    this.repoRoot = repoRoot;
    this.wrapper = path.join(repoRoot, ".codex", "skills", "zapna-cloud-worker", "scripts", "worker.ps1");
    this.shell = process.platform === "win32" ? "powershell.exe" : "pwsh";
  }

  async status() {
    const result = await this.invoke(["status"]);
    const status = result.stdout.trim();
    if (!/^[A-Z_]+$/.test(status)) throw new Error("worker status response was invalid");
    return status;
  }

  async ensureRunning() {
    const before = await this.status();
    if (before === "RUNNING") return { status: before, started: false };
    if (before !== "STOPPED") {
      throw new Error(`retained worker cannot be started from status ${before}`);
    }
    const result = await this.invoke(["start"]);
    const after = result.stdout.trim().split(/\r?\n/).at(-1);
    if (after !== "RUNNING") throw new Error("retained worker did not reach RUNNING");
    return { status: after, started: true, reason: "unexpectedly_stopped" };
  }

  async run(remoteCommand) {
    if (typeof remoteCommand !== "string" || remoteCommand.trim() === "") {
      throw new Error("remote command is required");
    }
    return await this.invoke(["run", "-RemoteCommand", remoteCommand]);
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
      `test "$(docker image inspect --format '{{index .RepoDigests 0}}' ${shellQuote(image)})" = ${shellQuote(deployment.expected_repo_digest)}`,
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

  async invoke(args) {
    return await runProcess(this.shell, ["-NoProfile", "-NonInteractive", "-File", this.wrapper, ...args], {
      cwd: this.repoRoot,
      capture: true,
    });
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
