import assert from "node:assert/strict";
import { mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { collectToolchainChecks, getTypeScriptCliInvocation, summarizeChecks } from "./lib.mjs";

async function withFixture(name, setup) {
  const root = join(tmpdir(), "zapna-v2-001-tests", name);
  await rm(root, { recursive: true, force: true });
  await mkdir(root, { recursive: true });
  await setup(root);
  return root;
}

async function writeJson(path, value) {
  await mkdir(join(path, ".."), { recursive: true });
  await writeFile(path, `${JSON.stringify(value, null, 2)}\n`);
}

test("toolchain gate fails missing runner digest in report-only mode", async () => {
  const root = await withFixture("toolchain-missing-digest", async (dir) => {
    await writeFile(join(dir, ".node-version"), "22.16.0\n");
    await writeFile(join(dir, ".go-version"), "1.26.4\n");
    await writeFile(join(dir, "pnpm-lock.yaml"), "lockfileVersion: '9.0'\n");
    await writeJson(join(dir, "package.json"), {
      packageManager: "pnpm@10.12.1",
      engines: { node: "22.16.0" },
      devDependencies: { typescript: "5.8.3" },
    });
    await writeJson(join(dir, ".github/ci/runner-images.lock.json"), {
      schema_version: "runner-images.lock.v1",
      runner: "ubuntu-24.04",
      image: {
        name: "ghcr.io/zapna/ci-go-node",
        tag: "2026.06.15",
        digest: null,
      },
    });
    await writeJson(join(dir, ".github/ci/services.lock.json"), {
      schema_version: "ci-services.lock.v1",
      docker: { engine: "27.5.1", compose: "2.32.4" },
      services: { postgres: "16.8", redis: "7.4.2" },
    });
  });

  const checks = await collectToolchainChecks(root);
  const summary = summarizeChecks(checks);

  assert.equal(summary.failed, 1);
  assert.equal(checks.find((check) => check.code === "TOOLCHAIN-RUNNER-DIGEST").status, "fail");
});

test("toolchain gate passes exact V2-001 pins when digest is present", async () => {
  const root = await withFixture("toolchain-complete", async (dir) => {
    await writeFile(join(dir, ".node-version"), "22.16.0\n");
    await writeFile(join(dir, ".go-version"), "1.26.4\n");
    await writeFile(join(dir, "pnpm-lock.yaml"), "lockfileVersion: '9.0'\n");
    await writeJson(join(dir, "package.json"), {
      packageManager: "pnpm@10.12.1",
      engines: { node: "22.16.0" },
      devDependencies: { typescript: "5.8.3" },
    });
    await writeJson(join(dir, ".github/ci/runner-images.lock.json"), {
      schema_version: "runner-images.lock.v1",
      runner: "ubuntu-24.04",
      image: {
        name: "ghcr.io/zapna/ci-go-node",
        tag: "2026.06.15",
        digest: "sha256:1111111111111111111111111111111111111111111111111111111111111111",
      },
    });
    await writeJson(join(dir, ".github/ci/services.lock.json"), {
      schema_version: "ci-services.lock.v1",
      docker: { engine: "27.5.1", compose: "2.32.4" },
      services: { postgres: "16.8", redis: "7.4.2" },
    });
  });

  const checks = await collectToolchainChecks(root);
  const summary = summarizeChecks(checks);

  assert.equal(summary.failed, 0);
});

test("typecheck wrapper invokes the local TypeScript CLI through node", () => {
  const invocation = getTypeScriptCliInvocation("repo-root");

  assert.equal(invocation.command, process.execPath);
  assert.deepEqual(invocation.args, ["repo-root/node_modules/typescript/bin/tsc", "-p", "tsconfig.base.json", "--noEmit"]);
});
