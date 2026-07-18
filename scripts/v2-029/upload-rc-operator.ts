import { randomBytes } from "node:crypto";
import { existsSync } from "node:fs";

import { uploadRCStartStackServices } from "./upload-rc-contract.ts";
import { type FixedCommand, type FixedCommandResult, runFixedCommand } from "./upload-rc-process.ts";
import { dockerComposePrefix, type ComposeTarget } from "./upload-rc-compose.ts";
import { operatorReport, type OperatorPhase, type OperatorReport } from "./upload-rc-report.ts";
import { classifyOpenBaoAccessor, newOpenBaoAccessors, parseOpenBaoAccessorList, parseOpenBaoCredential, parseOpenBaoRuntimeAccessor, parseOpenBaoTransitCiphertext, type OpenBaoTokenCredential, type OpenBaoTokenKind } from "./upload-rc-openbao.ts";
import { readOpenBaoRuntimeToken, removeSecret, writeSecretAtomic, type AttendedOpenBaoInput } from "./upload-rc-secrets.ts";

export const uploadRCOperatorCommands = [
  "start-openbao",
  "provision-openbao",
  "rotate-openbao",
  "provision-storage",
  "start-stack",
  "verify-capabilities",
] as const;

export type OperatorCommandName = typeof uploadRCOperatorCommands[number];

type PlanOptions = ComposeTarget & { composeEnvironment?: NodeJS.ProcessEnv };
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

type OpenBaoRotationOptions = PlanOptions & {
  currentRuntimeTokenPath: string;
  nextRuntimeTokenPath: string;
  attendedInput: AttendedOpenBaoInput;
};

type OpenBaoRotationDependencies = OpenBaoProvisionDependencies & {
  readRuntimeToken: (path: string) => string;
};

type AttendedOpenBaoOptions = PlanOptions & {
  attendedInput: AttendedOpenBaoInput;
};

type AttendedOpenBaoSession = {
  prefix: string[];
  rootToken: string;
  unsealed: boolean;
  finalize: () => OperatorReport;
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
const defaultOpenBaoRotationDependencies: OpenBaoRotationDependencies = { ...defaultOpenBaoDependencies, readRuntimeToken: readOpenBaoRuntimeToken };
const openBaoOperatorCommand = ["/bin/sh", "/openbao/config/operator-command.sh"] as const;
const defaultStorageDependencies: StorageProvisionDependencies = {
  run: runFixedCommand,
  generateS3Credential,
  writeSecretAtomic,
  removeSecret,
};

export function buildOperatorCommandPlan(command: OperatorCommandName, options: PlanOptions): FixedCommand[] {
  const prefix = dockerComposePrefix(options, [profileFor(command)]);
  switch (command) {
    case "start-openbao":
      return [
        operatorCommand("openbao.started", [...prefix, "up", "-d", "--wait", "openbao"], options.composeEnvironment),
        operatorCommand("openbao.zero_swap_verified", [...prefix, "exec", "-T", "openbao", "/bin/sh", "-ec", 'test "$(cat /sys/fs/cgroup/memory.swap.current)" = 0 && test "$(cat /sys/fs/cgroup/memory.swap.max)" = 0'], options.composeEnvironment),
      ];
    case "start-stack":
      return [operatorCommand("stack.started", [...prefix, "up", "-d", "--wait", ...uploadRCStartStackServices], options.composeEnvironment)];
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
  const run = withEnvironment(dependencies.run, options.composeEnvironment);
  const phases: OperatorPhase[] = [];
  const session = beginAttendedOpenBaoSession("provision-openbao", "openbao.initial_root_revoked", options, run, phases);
  if (!session.unsealed) return operatorReport("provision-openbao", phases);

  const runtimeTokenAbsent = !(dependencies.secretExists ?? existsSync)(options.runtimeTokenPath);
  phases.push(phase("openbao.runtime_token_absent", runtimeTokenAbsent ? 0 : 1));
  if (!runtimeTokenAbsent) return session.finalize();

  const operationID = (dependencies.generateOperationID ?? generateOperationID)();
  if (!/^[a-z0-9-]{16,64}$/.test(operationID)) {
    phases.push(phase("openbao.operation_id_generated", 1));
    return session.finalize();
  }

  const { prefix, rootToken } = session;
  const initialAccessors = listOpenBaoAccessors(run, options, rootToken);
  phases.push(phase("openbao.accessor_baseline_captured", initialAccessors === undefined ? 1 : 0));
  if (initialAccessors === undefined) return operatorReport("provision-openbao", phases);

  const provisionerResult = safeRun(run, {
    phase_id: "openbao.provisioner_created",
    executable: "docker",
    argv: [...prefix, ...openBaoOperatorCommand, "create-provisioner"],
    input: `${rootToken}\n${operationID}`,
  });
  const provisionerCredential = provisionerResult.exitCode === 0 ? parseOpenBaoCredential(provisionerResult.stdout) : undefined;
  const provisionerAuthority = reconcileOpenBaoAuthority(run, options, rootToken, initialAccessors, "provisioner", operationID, provisionerCredential?.accessor);
  const provisionerValid = authorityResponseMatches(provisionerCredential, provisionerAuthority);
  phases.push(phase("openbao.provisioner_authority_reconciled", provisionerValid ? 0 : 1));
  if (!provisionerValid) {
    const cleanup = cleanupOpenBaoAccessors(run, options, rootToken, authorityCleanupTargets(provisionerAuthority));
    if (provisionerAuthority.complete && !provisionerAuthority.unknown && cleanup) {
      return session.finalize();
    }
    return operatorReport("provision-openbao", phases);
  }

  const runtimeResult = safeRun(run, {
    phase_id: "openbao.runtime_provisioned",
    executable: "docker",
    argv: [...prefix, ...openBaoOperatorCommand, "provision-runtime"],
    input: `${provisionerCredential.token}\n${operationID}`,
  });
  const runtimeCredential = runtimeResult.exitCode === 0 ? parseOpenBaoCredential(runtimeResult.stdout) : undefined;
  const runtimeAuthority = reconcileOpenBaoAuthority(run, options, rootToken, provisionerAuthority.current, "runtime", operationID, runtimeCredential?.accessor);
  const runtimeValid = authorityResponseMatches(runtimeCredential, runtimeAuthority);
  phases.push(phase("openbao.runtime_authority_reconciled", runtimeValid ? 0 : 1));
  if (!runtimeValid) {
    const runtimeCleanup = cleanupOpenBaoAccessors(run, options, rootToken, authorityCleanupTargets(runtimeAuthority));
    const provisionerCleanup = cleanupOpenBaoAccessors(run, options, rootToken, [provisionerCredential.accessor]);
    if (runtimeAuthority.complete && !runtimeAuthority.unknown && runtimeCleanup && provisionerCleanup) {
      return session.finalize();
    }
    return operatorReport("provision-openbao", phases);
  }

  const provisionerRevokeResult = safeRun(run, revokeAccessorHelper(options, rootToken, provisionerCredential.accessor, "openbao.provisioner_revoked"));
  phases.push(phase("openbao.provisioner_revoked", provisionerRevokeResult.exitCode));
  if (provisionerRevokeResult.exitCode !== 0) {
    const rollbackResult = safeRun(run, revokeAccessorHelper(options, rootToken, runtimeCredential.accessor, "openbao.runtime_token_rolled_back"));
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
    const rollbackResult = safeRun(run, revokeAccessorHelper(options, rootToken, runtimeCredential.accessor, "openbao.runtime_token_rolled_back"));
    phases.push(phase("openbao.runtime_token_rolled_back", rollbackResult.exitCode));
    if (rollbackResult.exitCode === 0) {
      return session.finalize();
    }
    return operatorReport("provision-openbao", phases);
  }

  return tokenWritten ? session.finalize() : operatorReport("provision-openbao", phases);
}

export function executeOpenBaoRotation(options: OpenBaoRotationOptions, dependencies: OpenBaoRotationDependencies = defaultOpenBaoRotationDependencies): OperatorReport {
  const secretExists = dependencies.secretExists ?? existsSync;
  const run = withEnvironment(dependencies.run, options.composeEnvironment);
  const phases: OperatorPhase[] = [];
  const session = beginAttendedOpenBaoSession("rotate-openbao", "openbao.recovery_root_revoked", options, run, phases);
  const { finalize: finish, prefix, rootToken } = session;
  if (!session.unsealed) return finish();

  const priorRuntimePresent = secretExists(options.currentRuntimeTokenPath);
  phases.push(phase("openbao.prior_runtime_present", priorRuntimePresent ? 0 : 1));
  if (!priorRuntimePresent) return finish();
  const replacementRuntimeAbsent = !secretExists(options.nextRuntimeTokenPath);
  phases.push(phase("openbao.replacement_runtime_absent", replacementRuntimeAbsent ? 0 : 1));
  if (!replacementRuntimeAbsent) return finish();

  let priorToken: string;
  try {
    priorToken = dependencies.readRuntimeToken(options.currentRuntimeTokenPath);
    phases.push({ phase_id: "openbao.prior_runtime_loaded", ok: true, exit_code: 0 });
  } catch {
    phases.push({ phase_id: "openbao.prior_runtime_loaded", ok: false, exit_code: 1 });
    return finish();
  }
  const priorLookup = safeRun(run, openBaoHelper(options, "openbao.prior_runtime_looked_up", "lookup-token", `${rootToken}\n${priorToken}`));
  const priorAccessor = priorLookup.exitCode === 0 ? parseOpenBaoRuntimeAccessor(priorLookup.stdout) : undefined;
  phases.push(phase("openbao.prior_runtime_bound", priorAccessor === undefined ? 1 : 0));
  if (priorAccessor === undefined) return finish();

  const baseline = listOpenBaoAccessors(run, options, rootToken);
  const exactPriorBinding = baseline !== undefined && baseline.filter((accessor) => accessor === priorAccessor).length === 1;
  phases.push(phase("openbao.prior_runtime_binding_unique", exactPriorBinding ? 0 : 1));
  if (!exactPriorBinding || baseline === undefined) return finish();

  const operationID = (dependencies.generateOperationID ?? generateOperationID)();
  if (!/^[a-z0-9-]{16,64}$/.test(operationID)) {
    phases.push(phase("openbao.operation_id_generated", 1));
    return finish();
  }
  const runtimeResult = safeRun(run, {
    phase_id: "openbao.replacement_runtime_provisioned",
    executable: "docker",
    argv: [...prefix, ...openBaoOperatorCommand, "provision-runtime"],
    input: `${rootToken}\n${operationID}`,
  });
  const runtimeCredential = runtimeResult.exitCode === 0 ? parseOpenBaoCredential(runtimeResult.stdout) : undefined;
  const runtimeAuthority = reconcileOpenBaoAuthority(run, options, rootToken, baseline, "runtime", operationID, runtimeCredential?.accessor);
  const runtimeValid = authorityResponseMatches(runtimeCredential, runtimeAuthority);
  phases.push(phase("openbao.replacement_runtime_reconciled", runtimeValid ? 0 : 1));
  if (!runtimeValid) {
    const cleanup = cleanupOpenBaoAccessors(run, options, rootToken, authorityCleanupTargets(runtimeAuthority));
    phases.push(phase("openbao.replacement_runtime_rolled_back", cleanup ? 0 : 1));
    return finish();
  }

  const runtimeVerification = safeRun(run, openBaoHelper(options, "openbao.replacement_runtime_verified", "verify-runtime", runtimeCredential.token));
  const runtimeVerified = runtimeVerification.exitCode === 0 && parseOpenBaoTransitCiphertext(runtimeVerification.stdout) !== undefined;
  phases.push(phase("openbao.replacement_runtime_verified", runtimeVerified ? 0 : 1));
  if (!runtimeVerified) {
    const rollback = safeRun(run, revokeAccessorHelper(options, rootToken, runtimeCredential.accessor, "openbao.replacement_runtime_rolled_back"));
    phases.push(phase("openbao.replacement_runtime_rolled_back", rollback.exitCode));
    return finish();
  }

  try {
    dependencies.writeSecretAtomic(options.nextRuntimeTokenPath, `${runtimeCredential.token}\n`);
    phases.push({ phase_id: "openbao.replacement_runtime_written", ok: true, exit_code: 0 });
  } catch {
    phases.push({ phase_id: "openbao.replacement_runtime_written", ok: false, exit_code: 1 });
    const partialRemoved = tryRemove(dependencies.removeSecret ?? removeSecret, options.nextRuntimeTokenPath);
    phases.push({ phase_id: "openbao.replacement_runtime_partial_removed", ok: partialRemoved, exit_code: partialRemoved ? 0 : 1 });
    const rollback = safeRun(run, revokeAccessorHelper(options, rootToken, runtimeCredential.accessor, "openbao.replacement_runtime_rolled_back"));
    phases.push(phase("openbao.replacement_runtime_rolled_back", rollback.exitCode));
    return finish();
  }

  const priorRevoke = safeRun(run, revokeAccessorHelper(options, rootToken, priorAccessor, "openbao.prior_runtime_revoked"));
  phases.push(phase("openbao.prior_runtime_revoked", priorRevoke.exitCode));
  return finish();
}

export function executeStorageProvision(options: StorageProvisionOptions, dependencies: StorageProvisionDependencies = defaultStorageDependencies): OperatorReport {
  if ((dependencies.secretExists ?? existsSync)(options.credentialsPath)) {
    return operatorReport("provision-storage", [{ phase_id: "storage.credential_absent", ok: false, exit_code: 1 }]);
  }
  const run = withEnvironment(dependencies.run, options.composeEnvironment);
  const prefix = dockerComposePrefix(options, ["operator-bootstrap"]);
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

function beginAttendedOpenBaoSession(
  command: "provision-openbao" | "rotate-openbao",
  rootRevocationPhase: "openbao.initial_root_revoked" | "openbao.recovery_root_revoked",
  options: AttendedOpenBaoOptions,
  run: Runner,
  phases: OperatorPhase[],
): AttendedOpenBaoSession {
  const prefix = [...dockerComposePrefix(options, ["operator-bootstrap"]), "exec", "-T", "openbao"];
  const rootToken = options.attendedInput.initial_root_token;
  let finalized = false;
  const finalize = (): OperatorReport => {
    if (!finalized) {
      const result = safeRun(run, authenticatedHelper(options, rootRevocationPhase, "revoke-self", rootToken));
      phases.push(phase(rootRevocationPhase, result.exitCode));
      finalized = true;
    }
    return operatorReport(command, phases);
  };

  let unsealed = false;
  for (const share of options.attendedInput.unseal_shares) {
    const result = safeRun(run, {
      phase_id: "openbao.unsealed",
      executable: "docker",
      argv: [...prefix, "bao", "write", "-format=json", "sys/unseal", "key=-"],
      input: share,
    });
    if (result.exitCode !== 0) {
      phases.push(phase("openbao.unsealed", result.exitCode));
      return { prefix, rootToken, unsealed, finalize };
    }
    unsealed = parseBooleanField(result.stdout, "sealed") === false;
    if (unsealed) break;
  }
  phases.push({ phase_id: "openbao.unsealed", ok: unsealed, exit_code: unsealed ? 0 : 1 });
  return { prefix, rootToken, unsealed, finalize };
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

function listOpenBaoAccessors(run: Runner, target: ComposeTarget, rootToken: string): string[] | undefined {
  const result = safeRun(run, openBaoHelper(target, "openbao.accessors_listed", "list-accessors", rootToken));
  return result.exitCode === 0 ? parseOpenBaoAccessorList(result.stdout) : undefined;
}

function reconcileOpenBaoAuthority(
  run: Runner,
  target: ComposeTarget,
  rootToken: string,
  baseline: readonly string[],
  kind: OpenBaoTokenKind,
  operationID: string,
  responseAccessor?: string,
): ReconciledOpenBaoAuthority {
  const current = listOpenBaoAccessors(run, target, rootToken);
  const cleanupTargets = responseAccessor === undefined ? [] : [responseAccessor];
  if (current === undefined) return { current: [...baseline], candidates: [], cleanupTargets, complete: false, malformed: false, unknown: false };
  const newAccessors = newOpenBaoAccessors(baseline, current);
  const candidates: string[] = [];
  let complete = true;
  let malformed = responseAccessor !== undefined && !newAccessors.includes(responseAccessor);
  let unknown = false;
  for (const accessor of newAccessors) {
    const responseOwned = accessor === responseAccessor;
    const lookup = safeRun(run, openBaoHelper(target, "openbao.accessor_looked_up", "lookup-accessor", `${rootToken}\n${accessor}`));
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

function cleanupOpenBaoAccessors(run: Runner, target: ComposeTarget, rootToken: string, accessors: readonly string[]): boolean {
  let cleaned = true;
  for (const accessor of [...new Set(accessors)]) {
    const result = safeRun(run, revokeAccessorHelper(target, rootToken, accessor, "openbao.authority_rolled_back"));
    if (result.exitCode !== 0) cleaned = false;
  }
  return cleaned;
}

function openBaoHelper(target: ComposeTarget, phase_id: string, action: "list-accessors" | "lookup-accessor" | "lookup-token" | "verify-runtime", input: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: [...dockerComposePrefix(target, ["operator-bootstrap"]), "exec", "-T", "openbao", ...openBaoOperatorCommand, action],
    input,
  };
}

function authenticatedHelper(target: ComposeTarget, phase_id: string, action: "revoke-self", input: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: [...dockerComposePrefix(target, ["operator-bootstrap"]), "exec", "-T", "openbao", ...openBaoOperatorCommand, action],
    input,
  };
}

function revokeAccessorHelper(target: ComposeTarget, rootToken: string, accessor: string, phase_id: string): FixedCommand {
  return {
    phase_id,
    executable: "docker",
    argv: [...dockerComposePrefix(target, ["operator-bootstrap"]), "exec", "-T", "openbao", ...openBaoOperatorCommand, "revoke-accessor"],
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
    if (!isObject(value)) return undefined;
    if (typeof value[name] === "boolean") return value[name] as boolean;
    return isObject(value.data) && typeof value.data[name] === "boolean" ? value.data[name] as boolean : undefined;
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
