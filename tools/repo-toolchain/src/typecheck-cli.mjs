#!/usr/bin/env node
import { spawn } from "node:child_process";
import { formatGateOutput, getTypeScriptCliInvocation } from "./lib.mjs";

const invocation = getTypeScriptCliInvocation(process.cwd());
const child = spawn(invocation.command, invocation.args, {
  cwd: process.cwd(),
  stdio: ["ignore", "pipe", "pipe"],
});

let stdout = "";
let stderr = "";
child.stdout.on("data", (chunk) => {
  stdout += chunk.toString();
});
child.stderr.on("data", (chunk) => {
  stderr += chunk.toString();
});

const exitCode = await new Promise((resolve) => {
  child.on("close", resolve);
});

const output = formatGateOutput(
  "repo:typecheck",
  [
    {
      code: "TOOLCHAIN-TYPESCRIPT-TYPECHECK",
      status: exitCode === 0 ? "pass" : "fail",
      message: exitCode === 0 ? "TypeScript typecheck completed." : "TypeScript typecheck failed.",
      owner: "Platform/SRE",
      action: exitCode === 0 ? "No action required." : "Fix TypeScript diagnostics and rerun repo:typecheck.",
      paths: ["tsconfig.base.json", "tools/"],
    },
  ],
  { mode: "blocking" },
);

if (stdout.trim()) output.checks[0].message += ` stdout: ${stdout.trim()}`;
if (stderr.trim()) output.checks[0].message += ` stderr: ${stderr.trim()}`;

console.log(JSON.stringify(output, null, 2));
process.exitCode = exitCode === 0 ? 0 : 1;
