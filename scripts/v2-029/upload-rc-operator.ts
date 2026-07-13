import { randomBytes } from "node:crypto";
import { existsSync } from "node:fs";

import { type FixedCommand, type FixedCommandResult, runFixedCommand } from "./upload-rc-process.ts";
import { operatorReport, type OperatorPhase, type OperatorReport } from "./upload-rc-report.ts";
import { classifyOpenBaoAccessor, newOpenBaoAccessors, parseOpenBaoAccessorList, parseOpenBaoCredential, type OpenBaoTokenCredential, type OpenBaoTokenKind } from "./upload-rc-openbao.ts";
import { removeSecret, writeSecretAtomic, type AttendedOpenBaoInput } from "./upload-rc-secrets.ts";

export const uploadRCOperatorCommands = [
  "start-openbao",
  "provision-openbao",
  "provision-storage",
  "start-stack",
  "verify-capabilities",
] as const;

export type OperatorCommandName = typeof uploadRCOperatorCommands[number];

type PlanOptions = { composePath: string; composeEnvironment?: NodeJS.ProcessEnv };
type Runner = (command: FixedCommand) => FixedCommandResult;

type OpenBaoProvisionOptions = PlanOptions & {
  runtimeTokenPath: string;
  attendedInput: AttendedOpenBaoInput;
};

type OpenBaoProvisionDependencies = {
  run: Runner;
  generateOperationID?: () => string;
  writeSecretAtomic: (path: string, value: string) => void;
  removeSecret?: (path: string) => void;
  secretExists?: (path: string) => boolean;
};

type StorageProvisionOptions = PlanOptions & { credentialsPath: string };
type StorageCredential = { accessKey: string; secretKey: string };
type StorageProvisionDependencies = {
  run: Runner;
  generateS3Credential: () => StorageCredential;
  writeSecretAtomic: (path: string, value: string) => void;
  removeSecret: (path: string) => void;
  secretExists?: (path: string) => boolean;
};

const defaultOpenBaoDependencies: OpenBaoProvisionDependencies = { run: runFixedCommand, writeSecretAtomic, removeSecret };
const defaultStorageDependencies: StorageProvisionDependencies = {
  run: runFixedCommand,
  generateS3Credential,
  writeSecretAtomic,
  removeSecret,
};

export function buildOperatorCommandPlan(command: OperatorCommandName, options: PlanOptions): FixedCommand[] {
  const prefix = ["compose", "--profile", profileFor(command), "-f", options.composePath];
  switch (command) {
    case "start-openbao":
      return [
        operatorCommand("openbao.started", [...prefix, "up", "-d", "--wait", "openbao"], options.composeEnvironment),
        operatorCommand("openbao.zero_swap_verified", [...prefix, "exec", "-T", "openbao", "/bin/sh", "-ec", 'test "$(cat /sys/fs/cgroup/memory.swap.current)" = 0 && test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0'], options.composeEnvironment),
      ];
    case "start-stack":
      return [operatorCommand("stack.started", [...prefix, "up", "-d", "--wait", "postgres", "seaweed", "storage-ingress", "clamd"], options.composeEnvironment)];
    case "verify-capabilities":
      return [operatorCommand("capabilities.verified", [...prefix, "run", "--no-deps", "--rm", "provider-verify"], options.composeEnvironment)];
    default:
      throw new Error("operator command requires attended workflow");
  }
}

export function executeOperatorPlan(command: "start-openbao" | "start-stack" | "verify-capabilities", options: PlanOptions, run: Runner = runFixedCommand): OperatorReport {
  const phases: OperatorPhase[] = [];
  for (const step of buildOperatorCommandPlan(command, options)) {
    const result = safeRun(run, step);
    phases.push({ phase_id: step.phase_id, ok: result.exitCode === 0, exit_code: result.exitCode });
    if (result.exitCode !== 0) break;
  }
  return operatorReport(command, phases);
}

export function executeOpenBaoProvision(options: OpenBaoProvisionOptions, dependencies: OpenBaoProvisionDependencies = defaultOpenBaoDependencies): OperatorReport {
  if ((dependencies.secretExists ?? existsSync)(options.runtimeTokenPath)) {
    return operatorReport("provision-openbao", [{ phase_id: "openbao.runtime_token_absent", ok: false, exit_code: 1 }]);
  }
  const run = withEnvironment(dependencies.run, options.composeEnvironment);
  const operationID = (dependencies.generateOperationID ?? generateOperationID)();
  if (!/^[a-z0-9-]{16,64}$/.test(operationID)) {
    return operatorReport("provision-openbao", [{ phase_id: "openbao.operation_id_generated", ok: false, exit_code: 1 }]);
  }
  const phases: OperatorPhase[] = [];
  const prefix = ["compose", "--profile", "operator-bootstrap", "-f", options.composePath, "exec", "-T", "openbao"];
  let unsealed = false;
  for (const share of options.attendedInput.unseal_shares) {
    const result = safeRun(run, {
      phase_id: "openbao.unsealed",
      executable: "docker",
      argv: [...prefix, "bao", "operator", "unseal", "-format=json"],
      input: share,
    });
    if (result.exitCode !== 0) return operatorReport("provision-openbao", [...phases, phase("openbao.unsealed", result.exitCode)]);
    unsealed = parseBooleanField(result.stdout, "sealed") === false;
    if (unsealed) break;
  }
  phases.push({ phase_id: "openbao.unsealed", ok: unsealed, exit_code: unsealed ? 0 : 1 });
  if (!unsealed) return operatorReport("provision-openbao", phases);

  const rootToken = options.attendedInput.initial_root_token;
  const initialAccessors = listOpenBaoAccessors(run, options.composePath, rootToken);
  phases.push(phase("openbao.accessor_baseline_captured", initialAccessors === undefined ? 1 : 0));
  if (initialAccessors === undefined) return operatorReport("provision-openbao", phases);

  const provisionerResult = safeRun(run, {
    phase_id: "openbao.provisioner_created",
    executable: "docker",
    argv: [...prefix, "/openbao/config/operator-command.sh", "create-provisioner"],
    input: `${rootToken}\n${operationID}`,
  });
  const provisionerCredential = provisionerResult.exitCode === 0 ? parseOpenBaoCredential(provisionerResult.stdout) : undefined;
  const provisionerAuthority = reconcileOpenBaoAuthority(run, options.composePath, rootToken, initialAccessors, "provisioner", operationID, provisionerCredential?.accessor);
  const provisionerValid = authorityResponseMatches(provisionerCredential, provisionerAuthority);
  phases.push(phase("openbao.provisioner_authority_reconciled", provisionerValid ? 0 : 1));
  if (!provisionerValid) {
    const cleanup = cleanupOpenBaoAccessors(run, options.composePath, rootToken, authorityCleanupTargets(provisionerAuthority));
    if (provisionerAuthority.complete && !provisionerAuthority.unknown && cleanup) {
      phases.push(phase("openbao.initial_root_revoked", safeRun(run, authenticatedHelper(options.composePath, "openbao.initial_root_revoked", "revoke-self", rootToken)).exitCode));
    }
    return operatorReport("provision-openbao", phases);
  }

  const runtimeResult = safeRun(run, {
    phase_id: "openbao.runtime_provisioned",
    executable: "docker",
    argv: [...prefix, "/openbao/config/operator-command.sh", "provision-runtime"],
    input: `${provisionerCredential.token}\n${operationID}`,
  });
  const runtimeCredential = runtimeResult.exitCode === 0 ? parseOpenBaoCredential(runtimeResult.stdout) : undefined;
  const runtimeAuthority = reconcileOpenBaoAuthority(run, options.composePath, rootToken, provisionerAuthority.current, "runtime", operationID, runtimeCredential?.accessor);
  const runtimeValid = authorityResponseMatches(runtimeCredential, runtimeAuthority);
  phases.push(phase("openbao.runtime_authority_reconciled", runtimeValid ? 0 : 1));
  if (!runtimeValid) {
    const runtimeCleanup = cleanupOpenBaoAccessors(run, options.composePath, rootToken, authorityCleanupTargets(runtimeAuthority));
    const provisionerCleanup = cleanupOpenBaoAccessors(run, options.composePath, rootToken, [provisionerCredential.accessor]);
    if (runtimeAuthority.complete && !runtimeAuthority.unknown && runtimeCleanup && provisionerCleanup) {
      phases.push(phase("openbao.initial_root_revoked", safeRun(run, authenticatedHelper(options.composePath, "openbao.initial_root_revoked", "revoke-self", rootToken)).exitCode));
    }
    return operatorReport("provision-openbao", phases);
  }

  const provisionerRevokeResult = safeRun(run, revokeAccessorHelper(options.composePath, rootToken, provisionerCredential.accessor, "openbao.provisioner_revoked"));
  phases.push(phase("openbao.provisioner_revoked", provisionerRevokeResult.exitCode));
  if (provisionerRevokeResult.exitCode !== 0) {
    const rollbackResult = safeRun(run, revokeAccessorHelper(options.composePath, rootToken, runtimeCredential.accessor, "openbao.runtime_token_rolled_back"));
    phases.push(phase("openbao.runtime_token_rolled_back", rollbackResult.exitCode));
    return operatorReport("provision-openbao", phases);
  }

  let tokenWritten = false;
  try {
    dependencies.writeSecretAtomic(options.runtimeTokenPath, `${runtimeCredential.token}\n`);
    tokenWritten = true;
    phases.push({ phase_id: "openbao.runtime_token_written", ok: true, exit_code: 0 });
  } catch {
    phases.push({ phase_id: "openbao.runtime_token_written", ok: false, exit_code: 1 });
    const partialRemoved = tryRemove(dependencies.removeSecret ?? removeSecret, options.runtimeTokenPath);
    phases.push({ phase_id: "openbao.runtime_token_partial_removed", ok: partialRemoved, exit_code: partialRemoved ? 0 : 1 });
    const rollbackResult = safeRun(run, revokeAccessorHelper(options.composePath, rootToken, runtimeCredential.accessor, "openbao.runtime_token_rolled_back"));
    phases.push(phase("openbao.runtime_token_rolled_back", rollbackResult.exitCode));
    if (rollbackResult.exitCode === 0) {
      phases.push(phase("openbao.initial_root_revoked", safeRun(run, authenticatedHelper(options.composePath, "openbao.initial_root_revoked", "revoke-self", rootToken)).exitCode));
    }
    return operatorReport("provision-openbao", phases);
  }

  const rootRevokeResult = safeRun(run, authenticatedHelper(options.composePath, "openbao.initial_root_revoked", "revoke-self", rootToken));
  phases.push(phase("openbao.initial_root_revoked", rootRevokeResult.exitCode));
  if (!tokenWritten || rootRevokeResult.exitCode !== 0) return operatorReport("provision-openbao", phases);
  return operatorReport("provision-openbao", phases);
}

export function executeStorageProvision(options: StorageProvisionOptions, dependencies: StorageProvisionDependencies = defaultStorageDependencies): OperatorReport {
  if ((dependencies.secretExists ?? existsSync)(options.credentialsPath)) {
    return operatorReport("provision-storage", [{ phase_id: "storage.credential_absent", ok: false, exit_code: 1 }]);
  }
  const run = withEnvironment(dependencies.run, options.composeEnvironment);
  const prefix = ["compose", "--profile", "operator-bootstrap", "-f", options.composePath];
  const phases: OperatorPhase[] = [{ phase_id: "storage.credential_absent", ok: true, exit_code: 0 }];
  let productionOwnersRemoved = true;
  for (const cleanup of [
    { phase_id: "storage.production_prebootstrap_stopped", executable: "docker", argv: [...prefix, "stop", "storage-ingress", "seaweed"] },
    { phase_id: "storage.production_prebootstrap_removed", executable: "docker", argv: [...prefix, "rm", "-f", "storage-ingress", "seaweed"] },
  ] satisfies FixedCommand[]) {
    const result = safeRun(run, cleanup);
    phases.push(phase(cleanup.phase_id, result.exitCode));
    if (result.exitCode !== 0) productionOwnersRemoved = false;
  }
  if (!productionOwnersRemoved) return operatorReport("provision-storage", phases);

  let credential: StorageCredential;
  try {
    credential = dependencies.generateS3Credential();
    validateStorageCredential(credential);
  } catch {
    phases.push({ phase_id: "storage.credential_generated", ok: false, exit_code: 1 });
    return operatorReport("provision-storage", phases);
  }
  const bootstrapSteps: FixedCommand[] = [
    { phase_id: "storage.bootstrap_started", executable: "docker", argv: [...prefix, "up", "-d", "--wait", "seaweed-bootstrap"] },
    { phase_id: "storage.policy_applied", executable: "docker", argv: [...prefix, "run", "--rm", "storage-provision"] },
  ];
  let bootstrapOK = true;
  for (const step of bootstrapSteps) {
    const result = safeRun(run, step);
    phases.push(phase(step.phase_id, result.exitCode));
    if (result.exitCode !== 0) {
      bootstrapOK = false;
      break;
    }
  }
  for (const cleanup of [
    { phase_id: "storage.bootstrap_stopped", executable: "docker", argv: [...prefix, "stop", "seaweed-bootstrap"] },
    { phase_id: "storage.bootstrap_removed", executable: "docker", argv: [...prefix, "rm", "-f", "seaweed-bootstrap"] },
  ] satisfies FixedCommand[]) {
    const result = safeRun(run, cleanup);
    phases.push(phase(cleanup.phase_id, result.exitCode));
    if (result.exitCode !== 0) bootstrapOK = false;
  }
  if (!bootstrapOK) {
    return operatorReport("provision-storage", phases);
  }
  try {
    dependencies.writeSecretAtomic(options.credentialsPath, awsCredentialFile(credential));
    phases.push({ phase_id: "storage.credential_written", ok: true, exit_code: 0 });
  } catch {
    safeRemove(dependencies.removeSecret, options.credentialsPath);
    phases.push({ phase_id: "storage.credential_written", ok: false, exit_code: 1 });
    return operatorReport("provision-storage", phases);
  }
  const productionStart = safeRun(run, {
    phase_id: "storage.production_started",
    executable: "docker",
    argv: [...prefix, "up", "-d", "--wait", "seaweed", "storage-ingress"],
  });
  phases.push(phase("storage.production_started", productionStart.exitCode));
  if (productionStart.exitCode !== 0) {
    let productionCleanupOK = true;
    for (const cleanup of [
      { phase_id: "storage.production_stopped", executable: "docker", argv: [...prefix, "stop", "storage-ingress", "seaweed"] },
      { phase_id: "storage.production_removed", executable: "docker", argv: [...prefix, "rm", "-f", "storage-ingress", "seaweed"] },
    ] satisfies FixedCommand[]) {
      const result = safeRun(run, cleanup);
      phases.push(phase(cleanup.phase_id, result.exitCode));
      if (result.exitCode !== 0) productionCleanupOK = false;
    }
    if (productionCleanupOK) {
      const removed = tryRemove(dependencies.removeSecret, options.credentialsPath);
      phases.push({ phase_id: "storage.credential_removed", ok: removed, exit_code: removed ? 0 : 1 });
    }
  }
  return operatorReport("provision-storage", phases);
}

function profileFor(command: OperatorCommandName): string {
  return command === "verify-capabilities" ? "verification" : "operator-bootstrap";
}

function operatorCommand(phase_id: string, argv: string[], environment?: NodeJS.ProcessEnv): FixedCommand {
  return environment === undefined
    ? { phase_id, executable: "docker", argv }
    : { phase_id, executable: "docker", argv, environment };
}

function withEnvironment(run: Runner, environment?: NodeJS.ProcessEnv): Runner {
  if (environment === undefined) return run;
  return (command) => run({ ...command, environment });
}

function phase(phase_id: string, exitCode: number): OperatorPhase {
  return { phase_id, ok: exitCode === 0, exit_code: exitCode };
}

type ReconciledOpenBaoAuthority = {
  current: string[];
  candidates: string[];
  cleanupTargets: string[];
  complete: boolean;
  malformed: boolean;
  unknown: boolean;
};

function listOpenBaoAccessors(run: Runner, composePath: string, rootToken: string): string[] | undefined {
  const result = safeRun(run, openBaoHelper(composePath, "openbao.accessors_listed", "list-accessors", rootToken));
  return result.exitCode === 0 ? parseOpenBaoAccessorList(result.stdout) : undefined;
}

function reconcileOpenBaoAuthority(
  run: Runner,
  composePath: string,
  rootToken: string,
  baseline: readonly string[],
  kind: OpenBaoTokenKind,
  operationID: string,
  responseAccessor?: string,
): ReconciledOpenBaoAuthority {
  const current = listOpenBaoAccessors(run, composePath, rootToken);
  const cleanupTargets = responseAccessor === undefined ? [] : [responseAccessor];
  if (current === undefined) return { current: [...baseline], candidates: [], cleanupTargets, complete: false, malformed: false, unknown: false };
  const newAccessors = newOpenBaoAccessors(baseline, current);
  const candidates: string[] = [];
  let complete = true;
  let malformed = responseAccessor !== undefined && !newAccessors.includes(responseAccessor);
  let unknown = false;
  for (const accessor of newAccessors) {
    const responseOwned = accessor === responseAccessor;
    const lookup = safeRun(run, openBaoHelper(composePath, "openbao.accessor_looked_up", "lookup-accessor", `${rootToken}\n${accessor}`));
    if (lookup.exitCode !== 0) {
      complete = false;
    } else {
      const classification = classifyOpenBaoAccessor(lookup.stdout, kind, accessor, operationID);
      if (classification === "match") {
        candidates.push(accessor);
        cleanupTargets.push(accessor);
      }
      if (classification === "malformed-same-operation") {
        malformed = true;
        cleanupTargets.push(accessor);
      }
      if (classification === "unrelated" && responseOwned) malformed = true;
      if (classification === "unknown") {
        if (responseOwned) malformed = true;
        else unknown = true;
      }
    }
  }
  return { current, candidates, cleanupTargets, complete, malformed, unknown };
}

function authorityResponseMatches(credential: OpenBaoTokenCredential | undefined, authority: ReconciledOpenBaoAuthority): credential is OpenBaoTokenCredential {
  return credential !== undefined && authority.complete && !authority.malformed && !authority.unknown && authority.candidates.length === 1 && authority.candidates[0] === credential.accessor;
}

function authorityCleanupTargets(authority: ReconciledOpenBaoAuthority): string[] {
  return [...new Set(authority.cleanupTargets)];
}

function cleanupOpenBaoAccessors(run: Runner, composePath: string, rootToken: string, accessors: readonly string[]): boolean {
  let cleaned = true;
  for (const accessor of [...new Set(accessors)]) {
    const result = safeRun(run, revokeAccessorHelper(composePath, rootToken, accessor, "openbao.authority_rolled_back"));
    if (result.exitCode !== 0) cleaned = false;
  }
  return cleaned;
}

function openBaoHelper(composePath: string, phase_id: string, action: "list-accessors" | "lookup-accessor", input: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: ["compose", "--profile", "operator-bootstrap", "-f", composePath, "exec", "-T", "openbao", "/openbao/config/operator-command.sh", action],
    input,
  };
}

function authenticatedHelper(composePath: string, phase_id: string, action: "revoke-self", input: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: ["compose", "--profile", "operator-bootstrap", "-f", composePath, "exec", "-T", "openbao", "/openbao/config/operator-command.sh", action],
    input,
  };
}

function revokeAccessorHelper(composePath: string, rootToken: string, accessor: string, phase_id: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: ["compose", "--profile", "operator-bootstrap", "-f", composePath, "exec", "-T", "openbao", "/openbao/config/operator-command.sh", "revoke-accessor"],
    input: `${rootToken}\n${accessor}`,
  };
}

function safeRun(run: Runner, command: FixedCommand): FixedCommandResult {
  try {
    return run(command);
  } catch {
    return { exitCode: 1, stdout: "" };
  }
}

function safeRemove(remove: (path: string) => void, path: string): void {
  try {
    remove(path);
  } catch {
    // Cleanup failure remains represented by the already-failed phase without exposing the path.
  }
}

function tryRemove(remove: (path: string) => void, path: string): boolean {
  try {
    remove(path);
    return true;
  } catch {
    return false;
  }
}

function parseBooleanField(source: string, name: string): boolean | undefined {
  try {
    const value: unknown = JSON.parse(source);
    return isObject(value) && typeof value[name] === "boolean" ? value[name] as boolean : undefined;
  } catch {
    return undefined;
  }
}

function generateS3Credential(): StorageCredential {
  return {
    accessKey: randomBytes(16).toString("hex").toUpperCase(),
    secretKey: randomBytes(48).toString("base64url"),
  };
}

function generateOperationID(): string {
  return randomBytes(16).toString("hex");
}

function validateStorageCredential(value: StorageCredential): void {
  if (!/^[A-Z0-9]{20,64}$/.test(value.accessKey) || !/^[A-Za-z0-9_-]{32,128}$/.test(value.secretKey)) throw new Error("generated storage credential is invalid");
}

function awsCredentialFile(value: StorageCredential): string {
  return `[default]\naws_access_key_id=${value.accessKey}\naws_secret_access_key=${value.secretKey}\n`;
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
