#!/usr/bin/env node
import path from "node:path";
import { fileURLToPath } from "node:url";
import { runProcess } from "./process.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const corepack = process.platform === "win32" ? "corepack.cmd" : "corepack";
const commands = [
  [process.execPath, ["--test", "tools/phase1-golden/src/golden.test.mjs", "tools/affected-change-matrix/src/affected-change-matrix.test.mjs"], repoRoot],
  [corepack, ["pnpm", "--filter", "@zapna/api-client-ts", "test"], repoRoot],
  [corepack, ["pnpm", "--filter", "@zapna/customer-app", "test"], repoRoot],
  [corepack, ["pnpm", "--filter", "@zapna/operator-dashboard", "test"], repoRoot],
  [corepack, ["pnpm", "--filter", "@zapna/picker-app", "test"], repoRoot],
  [corepack, ["pnpm", "--filter", "@zapna/rider-app", "test"], repoRoot],
  [
    "go",
    [
      "test",
      "./internal/catalogimport",
      "./internal/commercialconfig",
      "./internal/fulfilmentwindows",
      "./internal/orderroot",
      "./internal/owneronboarding",
      "./internal/serviceability",
      "./internal/staffprovisioning",
    ],
    path.join(repoRoot, "services", "core"),
  ],
  [
    "go",
    [
      "test",
      "./internal/authstepup",
      "-run",
      "^(TestProtectedRouteGuardAllowsFreshRecentSessionForExplicitPilotAction|TestProtectedRouteGuardRecentSessionIsNarrowAndExpires|TestDemoOTPTransport)",
    ],
    path.join(repoRoot, "services", "core"),
  ],
  [
    "go",
    [
      "test",
      "./cmd/core",
      "-run",
      "^TestPilotAuthorityModesAreExplicitAndNarrow$",
    ],
    path.join(repoRoot, "services", "core"),
  ],
];

for (const [command, args, cwd] of commands) {
  await runProcess(command, args, { cwd, shell: process.platform === "win32" && command === corepack });
}
