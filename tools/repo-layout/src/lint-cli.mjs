#!/usr/bin/env node
import { collectDirectTransportChecks, formatGateOutput } from "./lib.mjs";

const root = process.cwd();
const checks = await collectDirectTransportChecks(root);
const output = formatGateOutput("repo:lint", checks, {
  owner: "Backend/Web/Mobile",
  failure_exit_code: 10,
});

console.log(JSON.stringify(output, null, 2));
process.exitCode = output.status === "fail" ? 1 : 0;
