import { execFile } from "node:child_process";
import { promisify } from "node:util";

const execFileAsync = promisify(execFile);

export async function bindGateOutputToGitCommit(output, root) {
  try {
    const { stdout } = await execFileAsync("git", ["rev-parse", "HEAD"], { cwd: root });
    const commitSHA = stdout.trim().toLowerCase();
    if (/^[a-f0-9]{40,64}$/.test(commitSHA)) {
      return { ...output, commit_sha: commitSHA };
    }
  } catch {
    // Non-checkout test fixtures retain formatGateOutput's fail-closed local marker.
  }
  return output;
}
