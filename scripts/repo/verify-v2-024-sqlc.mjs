import assert from "node:assert/strict";
import {
  cp,
  mkdir,
  mkdtemp,
  readFile,
  readdir,
  realpath,
  rm,
  stat,
} from "node:fs/promises";
import { tmpdir } from "node:os";
import { dirname, isAbsolute, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { parseDocument } from "yaml";

const sqlcImage = "sqlc/sqlc:1.29.0@sha256:0de3f476fb9c11192b4dd5413c531512e9fc5b3ec3cce075b7d7b4709a0c3e58";
const repositoryRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const defaultCoreRoot = join(repositoryRoot, "services/core");
const canonicalQueryRelative = "internal/db/queries/v2_024_catalog.sql";
const dedicatedConfig = "sqlc.v2_024.yaml";
const generatedRelative = "internal/db/v2024sqlc";
const adapterRelative = "internal/db/queries_v2_024.go";
const evidenceRelative = "docs/release/production-readiness/v2-024/reviews/11-catalog-kind-primary-image-persistence-runtime/sqlc-module-verification.json";

export function normalizeGeneratedText(value) {
  return value.replace(/\r\n?/g, "\n");
}

function parseSQLCConfig(source, name) {
  const document = parseDocument(source, { uniqueKeys: true });
  if (document.errors.length > 0) {
    throw new Error(`${name} is not valid unique-key YAML: ${document.errors.join("; ")}`);
  }
  return document.toJS();
}

function queryEntries(config, name) {
  if (!Array.isArray(config?.sql)) throw new Error(`${name} must declare sql as an array`);
  return config.sql.flatMap((block, index) => {
    const values = Array.isArray(block?.queries) ? block.queries : [block?.queries];
    if (values.some((value) => typeof value !== "string" || value.length === 0)) {
      throw new Error(`${name} sql[${index}].queries must contain paths`);
    }
    return values;
  });
}

function samePath(left, right) {
  return process.platform === "win32"
    ? left.toLocaleLowerCase("en-US") === right.toLocaleLowerCase("en-US")
    : left === right;
}

function containsPath(directory, candidate) {
  const child = relative(directory, candidate);
  return child !== "" && child !== ".." && !child.startsWith(`..${sep}`) && !isAbsolute(child);
}

async function walkGo(root) {
  const files = [];
  for (const entry of await readdir(root, { withFileTypes: true })) {
    const path = join(root, entry.name);
    if (entry.isDirectory()) files.push(...await walkGo(path));
    else if (entry.isFile() && entry.name.endsWith(".go")) files.push(path);
  }
  return files;
}

export async function verifyV2024SQLCArchitecture(coreRoot) {
  const canonicalPath = await realpath(join(coreRoot, canonicalQueryRelative));
  const configs = (await readdir(coreRoot))
    .filter((name) => /^sqlc(?:\.[a-z0-9_-]+)?\.yaml$/i.test(name))
    .sort();
  const owners = [];
  let ownerConfig;
  for (const name of configs) {
    const configPath = join(coreRoot, name);
    const config = parseSQLCConfig(await readFile(configPath, "utf8"), name);
    for (const entry of queryEntries(config, name)) {
      const resolved = resolve(dirname(configPath), entry);
      const resolvedStat = await stat(resolved);
      const realEntry = await realpath(resolved);
      if ((resolvedStat.isFile() && samePath(realEntry, canonicalPath))
          || (resolvedStat.isDirectory() && containsPath(realEntry, canonicalPath))) {
        owners.push(name);
        ownerConfig = config;
      }
    }
  }
  if (owners.length !== 1) {
    throw new Error(`${canonicalQueryRelative} must be owned by exactly one sqlc query entry; found ${owners.length}`);
  }
  assert.equal(owners[0], dedicatedConfig, `${dedicatedConfig} must be the sole owner`);
  const go = ownerConfig.sql[0]?.gen?.go;
  assert.equal(go?.package, "v2024sqlc", "generated package must remain private v2024sqlc");
  assert.equal(go?.out, generatedRelative, "generated output path drifted");
  assert.equal(go?.sql_package, "pgx/v5", "generated driver drifted");
  assert.equal(go?.emit_methods_with_db_argument, true, "generated queries must receive the transaction explicitly");
  assert.notEqual(go?.emit_interface, true, "generated Querier must not be exported");

  const adapterPath = join(coreRoot, adapterRelative);
  const adapter = await readFile(adapterPath, "utf8");
  if (/`[^`]*(?:SELECT|INSERT|UPDATE|DELETE|WITH)\b/is.test(adapter)) {
    throw new Error(`${adapterRelative} contains handwritten SQL`);
  }
  const generatedImport = /github\.com\/zapna\/core\/internal\/db\/v2024sqlc/;
  for (const path of await walkGo(coreRoot)) {
    if (containsPath(join(coreRoot, generatedRelative), path)) continue;
    const source = await readFile(path, "utf8");
    if (generatedImport.test(source) && !samePath(path, adapterPath)) {
      throw new Error(`only queries_v2_024.go may import the generated V2-024 package: ${relative(coreRoot, path)}`);
    }
  }
  const catalogTableSQL = /\b(?:FROM|JOIN|INTO|UPDATE)\s+(?:(?:"?[a-z_][a-z0-9_]*"?\s*\.\s*)?)"?(?:category|product|listing|stock_snapshot|catalog_publish_ledger|outlet)"?\b/i;
  for (const path of await walkGo(join(coreRoot, "internal/catalog"))) {
    if (path.endsWith("_test.go")) continue;
    if (catalogTableSQL.test(await readFile(path, "utf8"))) {
      throw new Error(`${relative(coreRoot, path)} duplicates generated V2-024 catalog SQL`);
    }
  }
  return { owner: owners[0], adapterPath };
}

async function sha256(path) {
  return createHash("sha256").update(await readFile(path)).digest("hex");
}

export async function verifyV2024SQLCEvidence(root, expectedSourceHead) {
  assert.match(expectedSourceHead ?? "", /^[0-9a-f]{40}$/, "V2024_SOURCE_HEAD must be the exact reviewed commit");
  const evidence = JSON.parse(await readFile(join(root, evidenceRelative), "utf8"));
  assert.equal(evidence.source_head, expectedSourceHead, "SQLC evidence source_head drifted");
  const claims = {
    "services/core/sqlc.v2_024.yaml": evidence.sqlc?.config_sha256,
    "services/core/internal/db/queries/v2_024_catalog.sql": evidence.sqlc?.query_sha256,
    ...evidence.sqlc?.generated,
    ...evidence.review_repair?.input_sha256,
  };
  for (const [path, expected] of Object.entries(claims)) {
    assert.match(expected ?? "", /^[0-9a-f]{64}$/, `${path} must have a SHA-256 evidence claim`);
    assert.equal(await sha256(join(root, path)), expected, `${path} evidence hash drifted`);
  }
  return Object.keys(claims).length;
}

function dockerUserArgs() {
  return typeof process.getuid === "function" && typeof process.getgid === "function"
    ? ["--user", `${process.getuid()}:${process.getgid()}`]
    : [];
}

async function generatedInventory(root) {
  const entries = await readdir(root, { withFileTypes: true });
  if (entries.some((entry) => !entry.isFile() || !entry.name.endsWith(".go"))) {
    throw new Error("unexpected V2-024 generated output entry");
  }
  return entries.map((entry) => entry.name).sort();
}

async function verifyPinnedGeneration(coreRoot) {
  const temporaryRoot = await mkdtemp(join(tmpdir(), "zapna-v2-024-sqlc-"));
  try {
    await mkdir(join(temporaryRoot, "internal/db/queries"), { recursive: true });
    await cp(join(coreRoot, "migrations"), join(temporaryRoot, "migrations"), { recursive: true });
    await cp(join(coreRoot, canonicalQueryRelative), join(temporaryRoot, canonicalQueryRelative));
    await cp(join(coreRoot, dedicatedConfig), join(temporaryRoot, dedicatedConfig));
    const generated = spawnSync("docker", [
      "run", "--rm", ...dockerUserArgs(), "-v", `${temporaryRoot}:/src`, "-w", "/src",
      sqlcImage, "generate", "-f", dedicatedConfig,
    ], { encoding: "utf8", shell: false });
    assert.equal(generated.status, 0, `pinned sqlc generation failed: ${(generated.stderr || generated.stdout).trim()}`);
    const expectedRoot = join(coreRoot, generatedRelative);
    const actualRoot = join(temporaryRoot, generatedRelative);
    const [expectedFiles, actualFiles] = await Promise.all([
      generatedInventory(expectedRoot), generatedInventory(actualRoot),
    ]);
    assert.deepEqual(actualFiles, expectedFiles, "committed V2-024 sqlc inventory drifted");
    for (const name of expectedFiles) {
      const [expected, actual] = await Promise.all([
        readFile(join(expectedRoot, name), "utf8"),
        readFile(join(actualRoot, name), "utf8"),
      ]);
      assert.equal(normalizeGeneratedText(actual), normalizeGeneratedText(expected), `${name} drifted`);
    }
    return expectedFiles.length;
  } finally {
    await rm(temporaryRoot, { recursive: true, force: true });
  }
}

async function main() {
  await verifyV2024SQLCArchitecture(defaultCoreRoot);
  const generated = await verifyPinnedGeneration(defaultCoreRoot);
  process.stdout.write(`V2-024 sqlc generation verified (${sqlcImage}, ${generated} files)\n`);
  if (process.argv.includes("--evidence")) {
    const claims = await verifyV2024SQLCEvidence(repositoryRoot, process.env.V2024_SOURCE_HEAD);
    process.stdout.write(`V2-024 sqlc evidence verified (${claims} source hashes)\n`);
  }
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((error) => {
    process.stderr.write(`${error.stack || error.message}\n`);
    process.exitCode = 1;
  });
}
