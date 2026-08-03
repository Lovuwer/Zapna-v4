#!/usr/bin/env node
import { readFile } from "node:fs/promises";
import { decideEvidenceAction } from "./evidence-decision.mjs";

async function main() {
  const args = process.argv.slice(2);
  const inputPath = flag(args, "--input");
  if (!inputPath) {
    throw new Error("usage: repo:evidence-decision --input <decision-input.json>");
  }
  const input = JSON.parse(await readFile(inputPath, "utf8"));
  console.log(JSON.stringify(decideEvidenceAction(input), null, 2));
}

function flag(args, name) {
  const index = args.indexOf(name);
  return index === -1 ? undefined : args[index + 1];
}

main().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
