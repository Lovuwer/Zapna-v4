#!/usr/bin/env node
import path from "node:path";
import { fileURLToPath } from "node:url";
import { goldenHelp, parseCommonArgs } from "./config.mjs";
import { bootstrapGolden, checkGolden, runGolden, statusGolden } from "./runner.mjs";

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), "..", "..", "..");
const [command, ...argv] = process.argv.slice(2);

try {
  if (argv.includes("--help") || argv.includes("-h")) {
    process.stdout.write(goldenHelp(command));
    process.exit(0);
  }
  const args = parseCommonArgs(argv);
  let result;
  let exitCode = 0;
  if (command === "run") {
    const execution = await runGolden(repoRoot, args);
    result = execution.report;
    exitCode = execution.exitCode;
  } else if (command === "status") {
    result = await statusGolden(repoRoot, args);
  } else if (command === "check") {
    result = await checkGolden(repoRoot, args);
  } else if (command === "bootstrap-state") {
    result = await bootstrapGolden(repoRoot, args);
  } else {
    throw new Error("command must be run, status, check, or bootstrap-state");
  }
  process.stdout.write(`${JSON.stringify(result, null, 2)}\n`);
  process.exitCode = exitCode;
} catch (error) {
  process.stderr.write(`${error?.message ?? "phase1 golden runner failed"}\n`);
  process.exitCode = Number.isInteger(error?.exitCode) ? error.exitCode : 1;
}
