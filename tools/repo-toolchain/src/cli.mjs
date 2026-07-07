#!/usr/bin/env node
import { collectToolchainChecks, formatGateOutput } from "./lib.mjs";

const checks = await collectToolchainChecks(process.cwd());
const output = formatGateOutput("repo:toolchain", checks, { mode: "blocking" });
console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;
