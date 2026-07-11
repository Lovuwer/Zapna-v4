import assert from "node:assert/strict";
import { mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { collectRepositoryLintChecks, packageLintInvocation } from "./lint-cli.mjs";

async function workspaceFixture(script) {
  const root = await mkdtemp(join(tmpdir(), "zapna-lint-"));
  const packageRoot = join(root, "packages", "fixture");
  await mkdir(packageRoot, { recursive: true });
  await writeFile(join(packageRoot, "package.json"), JSON.stringify({
    name: "@zapna/fixture",
    scripts: { lint: script },
  }));
  return { root, packageRoot };
}

for (const [label, script] of [
  ["deferred", "node ../../tools/repo-layout/src/deferred-gate.mjs fixture:lint V2-001 Platform"],
  ["no-op", "node -e \"process.exit(0)\""],
  ["recursive", "corepack pnpm repo:lint --report json"],
]) {
  test(`repo lint rejects ${label} workspace lint scripts`, async () => {
    const { root } = await workspaceFixture(script);
    const checks = await collectRepositoryLintChecks(root, { runCommand: async () => ({ exitCode: 0, stdout: "", stderr: "" }) });

    assert.equal(checks.some((check) => check.code === "V2-001-POLICY-LINT-SCRIPT" && check.status === "fail"), true);
  });
}

test("validated package lint invocation is Windows-safe and does not use a shell", async () => {
  const { root, packageRoot } = await workspaceFixture("eslint src --max-warnings=0");
  const calls = [];
  const checks = await collectRepositoryLintChecks(root, {
    runCommand: async (invocation) => {
      calls.push(invocation);
      return { exitCode: 0, stdout: "", stderr: "" };
    },
  });

  assert.deepEqual(calls[0], packageLintInvocation(packageRoot));
  const windowsInvocation = packageLintInvocation(packageRoot, "win32", "C:\\Windows\\System32\\cmd.exe");
  assert.deepEqual(windowsInvocation, {
    command: "C:\\Windows\\System32\\cmd.exe",
    args: ["/d", "/s", "/c", "corepack pnpm run lint"],
    cwd: packageRoot,
    shell: false,
  });
  assert.equal(checks.some((check) => check.code === "V2-001-POLICY-WORKSPACE-LINT" && check.status === "pass"), true);
});
