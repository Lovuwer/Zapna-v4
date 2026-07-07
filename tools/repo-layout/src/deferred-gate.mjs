#!/usr/bin/env node
import { formatGateOutput } from "./lib.mjs";

const [gate = "repo:unknown", plan = "V2-001", owner = "Platform/SRE"] = process.argv.slice(2).filter((arg) => !arg.startsWith("--") && arg !== "json");

const output = formatGateOutput(
  gate,
  [
    {
      code: "V2-001-POLICY-DEFERRED-GATE",
      status: "not_applicable",
      message: `${gate} is declared for V2-001 root orchestration and is implemented by ${plan}.`,
      owner,
      action: `Run the ${plan} implementation plan before making ${gate} blocking.`,
      paths: ["package.json"],
    },
  ],
  { mode: "report-only" },
);

console.log(JSON.stringify(output, null, 2));
