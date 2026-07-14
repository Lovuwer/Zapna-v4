import process from "node:process";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { renderCompose } from "./upload-rc-compose-render.ts";
import { verifyComposeModel, type ComposePolicyReport } from "./upload-rc-compose-policy.ts";
import { adaptPinnedCaddyfile, verifyStorageIngressCaddyModel } from "./upload-rc-caddy.ts";
import { executeOpenBaoProvision, executeOpenBaoRotation, executeOperatorPlan, executeStorageProvision, uploadRCOperatorCommands, type OperatorCommandName } from "./upload-rc-operator.ts";
import { uploadRCDeploymentSecretEnvironment } from "./upload-rc-contract.ts";
import { runProductionPreflight } from "./upload-rc-preflight.ts";
import { operatorReport } from "./upload-rc-report.ts";
import { readAttendedOpenBaoInput } from "./upload-rc-secrets.ts";
import { renderSyntheticComposeOverride } from "./upload-rc-synthetic-compose.ts";
import { executeSyntheticTestDown, executeSyntheticTestUp, generateSyntheticFixtureRoot } from "./upload-rc-synthetic.ts";
import { verifySyntheticArtifactRoot } from "./upload-rc-artifacts.ts";
import { executeSyntheticCapabilities } from "./upload-rc-capabilities.ts";

export { verifyComposeModel } from "./upload-rc-compose-policy.ts";

function renderSyntheticCompose(baseComposePath: string, testComposePath: string): ComposePolicyReport {
  const syntheticRoot = resolve(repoRoot(), "..", "v2-029-synthetic-compose-verify");
  const { baseComposeJSON: _baseComposeJSON, mergedComposeJSON: _mergedComposeJSON, ...report } =
    renderSyntheticComposeOverride(baseComposePath, testComposePath, syntheticRoot);
  return report;
}

function valueAfter(args: string[], name: string): string | undefined {
  const index = args.indexOf(name);
  return index >= 0 ? args[index + 1] : undefined;
}

function runCLI(args: string[]): number {
  if (args[0] === "generate-test-secrets") return runGenerateTestSecretsCLI(args);
  if (args[0] === "test-up" || args[0] === "test-down") return runSyntheticLifecycleCLI(args);
  if (args[0] === "test-capabilities") return runSyntheticCapabilitiesCLI(args);
  if (args[0] === "verify-artifact-root") return runArtifactRootCLI(args);
  if (args[0] === "verify-caddy-config") return runCaddyCLI(args);
  if (args[0] !== "verify-compose") return runOperatorCLI(args);
  if (valueAfter(args, "--report") !== "json") {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const composePath = valueAfter(args, "--compose");
  if (!composePath) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"] })}\n`);
    return 1;
  }
  const allowUnresolvedDeploymentSecretPaths = args.includes("--allow-unresolved-deployment-secret-paths");
  const testComposePath = valueAfter(args, "--test-compose");
  try {
    const report = testComposePath === undefined
      ? verifyComposeModel(renderCompose(resolve(composePath), allowUnresolvedDeploymentSecretPaths))
      : renderSyntheticCompose(resolve(composePath), resolve(testComposePath));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.compose-policy.v1", ok: false, failed_rule_ids: ["compose.render"] })}\n`);
    return 1;
  }
}

function runSyntheticCapabilitiesCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  const testComposePath = valueAfter(args, "--test-compose");
  const secretsRoot = valueAfter(args, "--secrets-root");
  const stackReportFile = valueAfter(args, "--stack-report-file");
  const reportFile = valueAfter(args, "--report-file");
  if (command !== "test-capabilities" || !composePath || !testComposePath || !secretsRoot || !stackReportFile || !reportFile ||
    !matchesExactOperatorArgs(args, [
      command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot,
      "--stack-report-file", stackReportFile, "--report-file", reportFile,
    ])) return writeOperatorCLIError(command ?? "test-capabilities");
  try {
    const report = executeSyntheticCapabilities({
      composePath: resolve(composePath),
      composePaths: [resolve(composePath), resolve(testComposePath)],
      secretsRoot,
      stackReportFile,
      reportFile,
      repoRoot: repoRoot(),
    });
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "capabilities.preflight");
  }
}

function runArtifactRootCLI(args: string[]): number {
  const root = valueAfter(args, "--root");
  if (!root || !matchesExactOperatorArgs(args, ["verify-artifact-root", "--root", root, "--reject-secret-material", "--report", "json"])) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.artifact-root.v1", ok: false, failed_rule_ids: ["cli.arguments"], file_names: [], checks: [] })}\n`);
    return 1;
  }
  try {
    const report = verifySyntheticArtifactRoot(root, repoRoot(), true);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.artifact-root.v1", ok: false, failed_rule_ids: ["artifact.root_invalid"], file_names: [], checks: [] })}\n`);
    return 1;
  }
}

function runSyntheticLifecycleCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  const testComposePath = valueAfter(args, "--test-compose");
  const secretsRoot = valueAfter(args, "--secrets-root");
  const reportFile = valueAfter(args, "--report-file");
  if ((command !== "test-up" && command !== "test-down") || !composePath || !testComposePath || !secretsRoot || !reportFile) return writeOperatorCLIError(command ?? "invalid");
  const expected = command === "test-down"
    ? [command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot, "--remove-secrets", "--report-file", reportFile]
    : [command, "--compose", composePath, "--test-compose", testComposePath, "--secrets-root", secretsRoot, "--report-file", reportFile];
  if (!matchesExactOperatorArgs(args, expected)) return writeOperatorCLIError(command);
  try {
    const options = {
      composePath: resolve(composePath),
      composePaths: [resolve(composePath), resolve(testComposePath)],
      secretsRoot,
      reportFile,
      repoRoot: repoRoot(),
    };
    const report = command === "test-up" ? executeSyntheticTestUp(options) : executeSyntheticTestDown(options);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "synthetic.preflight");
  }
}

function runGenerateTestSecretsCLI(args: string[]): number {
  const out = valueAfter(args, "--out");
  if (!out || !matchesExactOperatorArgs(args, ["generate-test-secrets", "--out", out])) {
    return writeOperatorCLIError("generate-test-secrets");
  }
  try {
    generateSyntheticFixtureRoot(out, repoRoot());
    const report = operatorReport("generate-test-secrets", [{ phase_id: "fixtures.generated", ok: true, exit_code: 0 }]);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return 0;
  } catch {
    const report = operatorReport("generate-test-secrets", [{ phase_id: "fixtures.generated", ok: false, exit_code: 1 }]);
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return 1;
  }
}

function runCaddyCLI(args: string[]): number {
  const caddyfilePath = valueAfter(args, "--caddyfile");
  if (!caddyfilePath || valueAfter(args, "--report") !== "json" || !matchesExactOperatorArgs(args, ["verify-caddy-config", "--caddyfile", caddyfilePath, "--report", "json"])) {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["cli.arguments"], checks: [] })}\n`);
    return 1;
  }
  try {
    const report = verifyStorageIngressCaddyModel(adaptPinnedCaddyfile(caddyfilePath));
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    process.stdout.write(`${JSON.stringify({ schema_version: "v2-029.caddy-policy.v1", ok: false, failed_rule_ids: ["caddy.adapt"], checks: [] })}\n`);
    return 1;
  }
}

function runOperatorCLI(args: string[]): number {
  const command = args[0];
  const composePath = valueAfter(args, "--compose");
  if (!isOperatorCommand(command) || !composePath || valueAfter(args, "--report") !== "json") {
    return writeOperatorCLIError(typeof command === "string" ? command : "invalid");
  }
  try {
    const absoluteComposePath = resolve(composePath);
    let report;
    switch (command) {
      case "start-openbao":
      case "start-stack":
      case "verify-capabilities":
        if (!matchesExactOperatorArgs(args, [command, "--compose", composePath, "--report", "json"])) return writeOperatorCLIError(command);
        report = executeOperatorPlan(command, {
          composePath: absoluteComposePath,
          composeEnvironment: runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot() }).environment,
        });
        break;
      case "provision-openbao": {
        const runtimeTokenPath = valueAfter(args, "--runtime-token");
        if (!runtimeTokenPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--runtime-token", runtimeTokenPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: runtimeTokenPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        const attendedInput = readAttendedOpenBaoInput();
        report = executeOpenBaoProvision({
          composePath: absoluteComposePath,
          runtimeTokenPath: preflight.outputAuthorityPath,
          attendedInput,
          composeEnvironment: preflight.environment,
        });
        break;
      }
      case "rotate-openbao": {
        const nextRuntimeTokenPath = valueAfter(args, "--next-runtime-token");
        if (!nextRuntimeTokenPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--next-runtime-token", nextRuntimeTokenPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: nextRuntimeTokenPath });
        const currentRuntimeTokenPath = preflight.environment[uploadRCDeploymentSecretEnvironment.openbao_transit_token];
        if (preflight.outputAuthorityPath === undefined || currentRuntimeTokenPath === undefined) throw new Error("canonical rotation authority path is missing");
        const attendedInput = readAttendedOpenBaoInput();
        report = executeOpenBaoRotation({
          composePath: absoluteComposePath,
          currentRuntimeTokenPath,
          nextRuntimeTokenPath: preflight.outputAuthorityPath,
          attendedInput,
          composeEnvironment: preflight.environment,
        });
        break;
      }
      case "provision-storage": {
        const credentialsPath = valueAfter(args, "--credentials");
        if (!credentialsPath || !matchesExactOperatorArgs(args, [command, "--compose", composePath, "--credentials", credentialsPath, "--report", "json"])) return writeOperatorCLIError(command);
        const preflight = runProductionPreflight({ command, composePath: absoluteComposePath, repoRoot: repoRoot(), outputAuthorityPath: credentialsPath });
        if (preflight.outputAuthorityPath === undefined) throw new Error("canonical output authority path is missing");
        report = executeStorageProvision({
          composePath: absoluteComposePath,
          credentialsPath: preflight.outputAuthorityPath,
          composeEnvironment: preflight.environment,
        });
        break;
      }
    }
    process.stdout.write(`${JSON.stringify(report)}\n`);
    return report.ok ? 0 : 1;
  } catch {
    return writeOperatorCLIError(command, "operator.preflight");
  }
}

function isOperatorCommand(value: string | undefined): value is OperatorCommandName {
  return typeof value === "string" && (uploadRCOperatorCommands as readonly string[]).includes(value);
}

function matchesExactOperatorArgs(actual: string[], expected: string[]): boolean {
  return actual.length === expected.length && actual.every((value, index) => value === expected[index]);
}

function writeOperatorCLIError(command: string, phaseID = "cli.arguments"): number {
  const report = operatorReport(command, [{ phase_id: phaseID, ok: false, exit_code: 1 }]);
  process.stdout.write(`${JSON.stringify(report)}\n`);
  return 1;
}

function repoRoot(): string {
  return resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
}

const invokedPath = process.argv[1] ? resolve(process.argv[1]) : "";
if (invokedPath && invokedPath === resolve(fileURLToPath(import.meta.url))) {
  process.exitCode = runCLI(process.argv.slice(2));
}
