import { spawn } from "node:child_process";

export async function runProcess(command, args, options = {}) {
  const {
    cwd = process.cwd(),
    env = process.env,
    allowExitCodes = [0],
    capture = false,
    input,
    shell = false,
  } = options;
  return await new Promise((resolve, reject) => {
    const child = spawn(command, args, {
      cwd,
      env,
      shell,
      windowsHide: true,
      stdio: capture || input !== undefined ? ["pipe", "pipe", "pipe"] : "inherit",
    });
    const stdout = [];
    const stderr = [];
    if (child.stdout) child.stdout.on("data", (chunk) => stdout.push(chunk));
    if (child.stderr) child.stderr.on("data", (chunk) => stderr.push(chunk));
    child.on("error", reject);
    child.on("close", (exitCode) => {
      const result = {
        exitCode: exitCode ?? 1,
        stdout: Buffer.concat(stdout).toString("utf8"),
        stderr: Buffer.concat(stderr).toString("utf8"),
      };
      if (!allowExitCodes.includes(result.exitCode)) {
        const error = new Error(`${command} exited with code ${result.exitCode}`);
        error.result = result;
        reject(error);
        return;
      }
      resolve(result);
    });
    if (child.stdin) {
      if (input !== undefined) child.stdin.end(input);
      else child.stdin.end();
    }
  });
}
