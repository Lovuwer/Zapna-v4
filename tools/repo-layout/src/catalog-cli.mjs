#!/usr/bin/env node
import { mkdir, writeFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import {
  generateCatalogMarkdown,
  loadCapabilityCatalog,
  validateGeneratedCatalog,
} from "./capability-catalog.mjs";

const args = process.argv.slice(2);
const command = args.find((arg) => !arg.startsWith("--")) ?? "validate";
const root = flag(args, "--root") ?? process.cwd();
const outputPath = flag(args, "--out") ?? "docs/generated/module-catalog.md";
const json = args.includes("--json") || flag(args, "--report") === "json";

const catalog = await loadCapabilityCatalog(root);
const expected = generateCatalogMarkdown(catalog);
const checks = [...catalog.errors];

if (command === "generate") {
  if (checks.length > 0) {
    printResult("fail", catalog, checks, json);
    process.exitCode = 1;
  } else {
    const absolute = join(root, ...outputPath.replaceAll("\\", "/").split("/"));
    await mkdir(dirname(absolute), { recursive: true });
    await writeFile(absolute, expected);
    printResult("pass", catalog, [], json, { generated_path: outputPath.replaceAll("\\", "/") });
  }
} else if (command === "validate") {
  const drift = await validateGeneratedCatalog(root, catalog, outputPath);
  if (drift) checks.push(drift);
  const status = checks.length === 0 ? "pass" : "fail";
  printResult(status, catalog, checks, json);
  process.exitCode = status === "pass" ? 0 : 1;
} else {
  throw new Error("usage: catalog-cli.mjs <validate|generate> [--report json] [--root path] [--out path]");
}

function printResult(status, catalog, errors, asJSON, extra = {}) {
  const result = {
    schema_version: "capability-catalog-check.v1",
    status,
    catalog_digest: catalog.digest,
    summary: {
      modules: catalog.modules.length,
      capabilities: catalog.modules.reduce(
        (count, module) => count + (module.capabilities?.length ?? 0),
        0,
      ),
      errors: errors.length,
    },
    errors,
    ...extra,
  };
  if (asJSON) {
    console.log(JSON.stringify(result, null, 2));
  } else if (status === "pass") {
    console.log(`PASS: ${result.summary.modules} modules, ${result.summary.capabilities} capabilities`);
  } else {
    console.error("FAIL: capability catalog is invalid");
    for (const error of errors) console.error(`- ${error.code}: ${error.message}`);
  }
}

function flag(values, name) {
  const index = values.indexOf(name);
  return index === -1 ? undefined : values[index + 1];
}
