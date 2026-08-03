import assert from "node:assert/strict";
import { mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";
import { collectDirectTransportChecks, collectLayoutChecks, collectWorkspaceProjects, summarizeChecks } from "./lib.mjs";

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

test("layout gate reports required path and owner failures", async () => {
  const root = await withFixture("layout-missing", async (dir) => {
    await writeFile(join(dir, "pnpm-workspace.yaml"), "packages:\n  - apps/*\n  - packages/*\n  - tools/*\n");
    await writeFile(join(dir, "CODEOWNERS"), "/.github/ @zapna/platform\n");
  });

  const checks = await collectLayoutChecks(root);
  const summary = summarizeChecks(checks);

  assert.equal(summary.failed > 0, true);
  assert.equal(checks.some((check) => check.code === "V2-001-POLICY-MISSING-PATH"), true);
  assert.equal(checks.some((check) => check.code === "V2-001-POLICY-CODEOWNERS-COVERAGE"), true);
});

test("layout gate passes required paths, manifests, and workspace discovery", async () => {
  const root = await withFixture("layout-complete", async (dir) => {
    await writeFile(join(dir, "pnpm-workspace.yaml"), "packages:\n  - apps/*\n  - packages/*\n  - tools/*\n");
    await writeFile(
      join(dir, "CODEOWNERS"),
      [
        "/.github/ @zapna/platform",
        "/infra/ @zapna/platform",
        "/scripts/ @zapna/platform",
        "/tools/ @zapna/platform",
        "/services/core/ @zapna/backend",
        "/packages/api-contracts/ @zapna/backend",
        "/packages/api-client-ts/ @zapna/backend",
        "/packages/release-manifest-schema/ @zapna/release",
        "/apps/customer-app/app.config.ts @zapna/mobile",
        "/apps/picker-app/app.config.ts @zapna/mobile",
        "/apps/rider-app/app.config.ts @zapna/mobile",
        "/infra/deploy/ @zapna/sre",
        "",
      ].join("\n"),
    );

    for (const path of [
      "apps/customer-app",
      "apps/picker-app",
      "apps/rider-app",
      "apps/operator-dashboard",
      "apps/admin-dashboard",
      "apps/onboarding-wizard",
      "apps/owner-portal",
      "apps/customer-web",
      "packages/design-tokens",
      "packages/ui-rn",
      "packages/ui-web",
      "packages/feature-flags-ts",
      "packages/eslint-config-zapna",
      "packages/tsconfig",
      "packages/test-utils",
      "packages/release-manifest-schema",
      "packages/api-contracts",
      "packages/api-client-ts",
      "infra",
      "scripts",
      "tools",
      "security",
      "services/core",
      "tools/repo-layout",
      "tools/repo-toolchain",
    ]) {
      await mkdir(join(dir, path), { recursive: true });
    }

    for (const path of [
      "apps/customer-app",
      "apps/picker-app",
      "apps/rider-app",
      "apps/operator-dashboard",
      "apps/admin-dashboard",
      "apps/onboarding-wizard",
      "apps/owner-portal",
      "apps/customer-web",
      "packages/design-tokens",
      "packages/ui-rn",
      "packages/ui-web",
      "packages/feature-flags-ts",
      "packages/eslint-config-zapna",
      "packages/tsconfig",
      "packages/test-utils",
      "packages/release-manifest-schema",
      "packages/api-contracts",
      "packages/api-client-ts",
      "tools/repo-layout",
      "tools/repo-toolchain",
    ]) {
      const isMobile = ["apps/customer-app", "apps/picker-app", "apps/rider-app"].includes(path);
      const isWeb = [
        "apps/operator-dashboard",
        "apps/admin-dashboard",
        "apps/onboarding-wizard",
        "apps/owner-portal",
        "apps/customer-web",
      ].includes(path);
      await writeJson(join(dir, path, "package.json"), {
        name: `@zapna/${path.split("/").at(-1)}`,
        version: "0.0.0",
        private: true,
        type: "module",
        owner: "Platform/SRE",
        scripts: {
          lint: "node -e \"process.exit(0)\"",
          typecheck: "node -e \"process.exit(0)\"",
          test: "node -e \"process.exit(0)\"",
          build: "node -e \"process.exit(0)\"",
        },
        ...(isMobile
          ? {
              zapna: {
                baseline: {
                  expoSdk: "56",
                  react: "19.2.0",
                  reactNative: "0.85",
                  newArchitecture: true,
                },
              },
            }
          : {}),
        ...(isWeb
          ? {
              zapna: {
                baseline: {
                  next: "15.5.21",
                  react: "19.1.0",
                  reactDom: "19.1.0",
                },
              },
            }
          : {}),
      });
    }

    await writeJson(join(dir, "services/core/service.manifest.json"), {
      name: "core",
      owner: "Backend/SRE",
      runtime: "go",
      pnpm_workspace: false,
    });
  });

  const checks = await collectLayoutChecks(root);
  const summary = summarizeChecks(checks);

  assert.equal(summary.failed, 0);
  assert.equal(checks.some((check) => check.code === "V2-001-POLICY-SERVICES-CORE-PNPM"), true);
});

test("workspace project listing includes JS workspaces and excludes services core", async () => {
  const root = await withFixture("workspace-list", async (dir) => {
    await writeFile(join(dir, "pnpm-workspace.yaml"), "packages:\n  - apps/*\n  - packages/*\n  - tools/*\n");
    for (const path of [
      "apps/customer-app",
      "packages/tsconfig",
      "tools/repo-layout",
      "services/core",
    ]) {
      await mkdir(join(dir, path), { recursive: true });
    }
    for (const path of ["apps/customer-app", "packages/tsconfig", "tools/repo-layout", "services/core"]) {
      await writeJson(join(dir, path, "package.json"), {
        name: `@zapna/${path.split("/").at(-1)}`,
        version: "0.0.0",
        private: true,
        type: "module",
        owner: "Platform/SRE",
        scripts: {
          lint: "node -e \"process.exit(0)\"",
          typecheck: "node -e \"process.exit(0)\"",
          test: "node -e \"process.exit(0)\"",
          build: "node -e \"process.exit(0)\"",
        },
      });
    }
  });

  const projects = await collectWorkspaceProjects(root);
  const projectPaths = projects.map((project) => project.relativePath);

  assert.deepEqual(projectPaths, [
    "apps/customer-app",
    "packages/tsconfig",
    "tools/repo-layout",
  ]);
});

test("direct transport lint blocks fetch outside generated API client package", async () => {
  const root = await withFixture("direct-transport", async (dir) => {
    await mkdir(join(dir, "apps/customer-app/src"), { recursive: true });
    await writeFile(join(dir, "apps/customer-app/src/direct.ts"), "export const load = () => fetch('/healthz');\n");
    await mkdir(join(dir, "packages/api-client-ts/src"), { recursive: true });
    await writeFile(join(dir, "packages/api-client-ts/src/client.ts"), "export const ok = () => fetch('/healthz');\n");
  });

  const checks = await collectDirectTransportChecks(root);

  assert.equal(checks.some((check) => check.status === "fail" && check.paths.includes("apps/customer-app/src/direct.ts")), true);
  assert.equal(checks.some((check) => check.paths.includes("packages/api-client-ts/src/client.ts")), false);
});
