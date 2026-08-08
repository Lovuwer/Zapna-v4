#!/usr/bin/env node
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";

import {
  loadAgentRoutingPolicy,
  validateRoutingEvidence,
} from "./agent-routing.mjs";

const root = process.cwd();
const path = process.argv[2];
if (!path) {
  console.error("Usage: pnpm repo:routing-evidence:validate <evidence.json>");
  process.exitCode = 2;
} else {
  const evidence = JSON.parse(await readFile(resolve(root, path), "utf8"));
  const policy = await loadAgentRoutingPolicy(root);
  const issues = validateRoutingEvidence(evidence, policy);
  console.log(JSON.stringify({
    schema_version: "agent-routing-evidence-validation.v1",
    path,
    status: issues.length === 0 ? "pass" : "fail",
    issues,
  }, null, 2));
  if (issues.length > 0) process.exitCode = 1;
}
