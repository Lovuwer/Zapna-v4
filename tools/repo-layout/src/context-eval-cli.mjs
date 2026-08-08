#!/usr/bin/env node
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { evaluateContextCorpus } from "./capability-catalog.mjs";

const args = process.argv.slice(2);
const root = flag(args, "--root") ?? process.cwd();
const corpusPath = flag(args, "--corpus")
  ?? "tools/repo-layout/fixtures/agent-context-eval.v1.json";
const corpus = JSON.parse(
  await readFile(join(root, ...corpusPath.replaceAll("\\", "/").split("/")), "utf8"),
);
const result = await evaluateContextCorpus(root, corpus);
console.log(JSON.stringify(result, null, 2));
process.exitCode = result.status === "pass" ? 0 : 1;

function flag(values, name) {
  const index = values.indexOf(name);
  return index === -1 ? undefined : values[index + 1];
}
