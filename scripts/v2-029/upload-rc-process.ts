import { spawnSync } from "node:child_process";

const maximumCapturedBytes = 64 * 1024;
const deploymentToolSystemEnvironment = new Set([
  "PATH", "PATHEXT", "SYSTEMROOT", "WINDIR", "COMSPEC", "TEMP", "TMP", "HOME", "USERPROFILE",
  "APPDATA", "LOCALAPPDATA", "PROGRAMFILES", "PROGRAMFILES(X86)", "PROGRAMDATA", "XDG_CONFIG_HOME",
]);

export type FixedCommand = {
  phase_id: string;
  executable: string;
  argv: string[];
  input?: string;
  environment?: NodeJS.ProcessEnv;
};

export type FixedCommandResult = {
  exitCode: number;
  stdout: string;
};

export type FixedCommandRunner = (command: FixedCommand) => FixedCommandResult;

export function sanitizedDeploymentToolEnvironment(systemEnvironment: NodeJS.ProcessEnv, exactOverrides: NodeJS.ProcessEnv = {}): NodeJS.ProcessEnv {
  const environment: NodeJS.ProcessEnv = { COMPOSE_DISABLE_ENV_FILE: "1" };
  for (const [name, value] of Object.entries(systemEnvironment)) {
    if (value !== undefined && deploymentToolSystemEnvironment.has(name.toUpperCase())) environment[name] = value;
  }
  for (const [name, value] of Object.entries(exactOverrides)) {
    if (value !== undefined) environment[name] = value;
  }
  return environment;
}

export function runFixedCommand(command: FixedCommand): FixedCommandResult {
  const result = spawnSync(command.executable, command.argv, {
    encoding: "utf8",
    input: command.input,
    env: command.environment,
    maxBuffer: maximumCapturedBytes,
    shell: false,
    stdio: ["pipe", "pipe", "pipe"],
  });
  return {
    exitCode: result.status ?? 1,
    stdout: boundedOutput(result.stdout),
  };
}

function boundedOutput(value: string | null | undefined): string {
  const output = value ?? "";
  return output.length <= maximumCapturedBytes ? output : "";
}
