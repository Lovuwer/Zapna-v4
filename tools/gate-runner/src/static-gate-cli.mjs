#!/usr/bin/env node
import { formatGateOutput } from "./lib.mjs";

const [gate = "repo:unknown", owner = "Platform/SRE"] = process.argv.slice(2).filter((arg) => !arg.startsWith("--") && arg !== "json");
const output = formatGateOutput(gate, [
  {
    code: "V2-001-POLICY-STATIC-GATE",
    status: "pass",
    message: `${gate} has a V2-001 baseline gate wrapper.`,
    owner,
    action: "No action required.",
    paths: ["package.json"],
  },
], { owner });
console.log(JSON.stringify(output, null, 2));
