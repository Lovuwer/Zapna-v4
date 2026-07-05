#!/usr/bin/env node
import { collectLayoutChecks, formatGateOutput } from "./lib.mjs";

const checks = await collectLayoutChecks(process.cwd());
const output = formatGateOutput("repo:layout", checks, { mode: "blocking" });
console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;
