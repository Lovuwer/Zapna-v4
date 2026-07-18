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
import {
  dirname,
  isAbsolute,
  join,
  relative,
  resolve,
  sep,
} from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";
import { parseDocument } from "yaml";

const sqlcImage = "sqlc/sqlc:1.30.0";
const repositoryRoot = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
const defaultCoreRoot = join(repositoryRoot, "services/core");
const defaultFacadeVerifierPath = join(repositoryRoot, "scripts/repo/verify-v2-029-facade.go");
const generatedRelative = "internal/db/v2029sqlc";
const canonicalQueryRelative = "internal/db/queries/v2_029_uploads.sql";
const facadeRelative = "internal/db/queries_v2_029.go";
const facadeValidationCache = new Map();

export function normalizeGeneratedText(value) {
  return value.replace(/\r\n?/g, "\n");
}

export function dockerUserArgs() {
  return typeof process.getuid === "function" && typeof process.getgid === "function"
    ? ["--user", `${process.getuid()}:${process.getgid()}`]
    : [];
}

export async function verifyV2029SQLCArchitecture(
  coreRoot,
  { facadeVerifierPath = defaultFacadeVerifierPath } = {},
) {
  const canonicalPath = await realpath(join(coreRoot, canonicalQueryRelative));
  const sqlcConfigs = (await readdir(coreRoot))
    .filter((name) => /^sqlc(?:\.[a-z0-9_-]+)?\.yaml$/i.test(name))
    .sort();
  if (sqlcConfigs.length === 0) {
    throw new Error("V2-029 SQLC architecture requires at least one sqlc config");
  }

  const owners = [];
  for (const configName of sqlcConfigs) {
    const configPath = join(coreRoot, configName);
    const config = parseSQLCConfig(await readFile(configPath, "utf8"), configName);
    for (const queryEntry of sqlcQueryEntries(config, configName)) {
      const resolvedEntry = resolve(dirname(configPath), queryEntry);
      let entryStat;
      try {
        entryStat = await stat(resolvedEntry);
      } catch (error) {
        throw new Error(`${configName} query entry ${JSON.stringify(queryEntry)} cannot be resolved: ${error.message}`);
      }
      const realEntry = await realpath(resolvedEntry);
      if (entryStat.isFile() && samePath(realEntry, canonicalPath)) {
        owners.push({ configName, queryEntry, kind: "file" });
      } else if (entryStat.isDirectory() && pathContains(realEntry, canonicalPath)) {
        owners.push({ configName, queryEntry, kind: "directory" });
      } else if (!entryStat.isFile() && !entryStat.isDirectory()) {
        throw new Error(`${configName} query entry ${JSON.stringify(queryEntry)} is neither a file nor a directory`);
      }
    }
  }
  if (owners.length !== 1) {
    throw new Error(
      `${canonicalQueryRelative} must be owned by exactly one sqlc query entry; found ${owners.length}`,
    );
  }

  const facadePath = join(coreRoot, facadeRelative);
  await verifyFacadeAST(facadePath, facadeVerifierPath);
  return { owner: owners[0], sqlcConfigs, canonicalPath, facadePath };
}

function parseSQLCConfig(source, configName) {
  const document = parseDocument(source, { uniqueKeys: true });
  if (document.errors.length > 0) {
    throw new Error(`${configName} is not valid unique-key YAML: ${document.errors.map((error) => error.message).join("; ")}`);
  }
  const config = document.toJS();
  if (config === null || typeof config !== "object" || Array.isArray(config)) {
    throw new Error(`${configName} must contain a YAML mapping`);
  }
  return config;
}

function sqlcQueryEntries(config, configName) {
  if (!Array.isArray(config.sql)) {
    throw new Error(`${configName} must declare sql as an array`);
  }
  const entries = [];
  for (const [index, block] of config.sql.entries()) {
    if (block === null || typeof block !== "object" || Array.isArray(block)) {
      throw new Error(`${configName} sql[${index}] must be a mapping`);
    }
    const queries = Array.isArray(block.queries) ? block.queries : [block.queries];
    for (const queryEntry of queries) {
      if (typeof queryEntry !== "string" || queryEntry.trim() === "") {
        throw new Error(`${configName} sql[${index}].queries must contain non-empty path strings`);
      }
      entries.push(queryEntry);
    }
  }
  return entries;
}

function pathContains(directory, candidate) {
  const child = relative(directory, candidate);
  return child !== "" && child !== ".." && !child.startsWith(`..${sep}`) && !isAbsolute(child);
}

function samePath(left, right) {
  return process.platform === "win32"
    ? left.toLocaleLowerCase("en-US") === right.toLocaleLowerCase("en-US")
    : left === right;
}

async function verifyFacadeAST(facadePath, facadeVerifierPath) {
  const source = normalizeGeneratedText(await readFile(facadePath, "utf8"));
  const cached = facadeValidationCache.get(source);
  if (cached !== undefined) {
    if (cached !== null) throw new Error(cached);
    return;
  }
  const verified = spawnSync(
    "go",
    ["run", facadeVerifierPath, "--", facadePath],
    { encoding: "utf8", shell: false },
  );
  if (verified.error) {
    const message = `unable to run V2-029 facade AST verifier: ${verified.error.message}`;
    facadeValidationCache.set(source, message);
    throw new Error(message);
  }
  if (verified.status !== 0) {
    const message = (verified.stderr || verified.stdout).trim() || "V2-029 facade AST verification failed";
    facadeValidationCache.set(source, message);
    throw new Error(message);
  }
  facadeValidationCache.set(source, null);
}

async function generatedFileInventory(root) {
  const entries = await readdir(root, { withFileTypes: true });
  for (const entry of entries) {
    if (!entry.isFile() || !entry.name.endsWith(".go")) {
      throw new Error(`unexpected V2-029 generated output entry ${entry.name}`);
    }
  }
  return entries.map((entry) => entry.name).sort();
}

async function verifyPinnedGeneration(coreRoot) {
  const temporaryRoot = await mkdtemp(join(tmpdir(), "zapna-v2-029-sqlc-"));
  try {
    await mkdir(join(temporaryRoot, "internal/db/queries"), { recursive: true });
    await cp(join(coreRoot, "migrations"), join(temporaryRoot, "migrations"), { recursive: true });
    await cp(join(coreRoot, canonicalQueryRelative), join(temporaryRoot, canonicalQueryRelative));
    await cp(join(coreRoot, "sqlc.v2_029.yaml"), join(temporaryRoot, "sqlc.v2_029.yaml"));

    const generated = spawnSync(
      "docker",
      [
        "run",
        "--rm",
        ...dockerUserArgs(),
        "-v",
        `${temporaryRoot}:/src`,
        "-w",
        "/src",
        sqlcImage,
        "generate",
        "-f",
        "sqlc.v2_029.yaml",
      ],
      { encoding: "utf8", shell: false },
    );
    if (generated.error) {
      throw new Error(`unable to run pinned sqlc image: ${generated.error.message}`);
    }
    assert.equal(
      generated.status,
      0,
      `pinned sqlc generation failed: ${(generated.stderr || generated.stdout).trim()}`,
    );

    const expectedRoot = join(coreRoot, generatedRelative);
    const actualRoot = join(temporaryRoot, generatedRelative);
    const [expectedFiles, actualFiles] = await Promise.all([
      generatedFileInventory(expectedRoot),
      generatedFileInventory(actualRoot),
    ]);
    assert.deepEqual(actualFiles, expectedFiles, "committed V2-029 sqlc file inventory drifted");
    for (const name of expectedFiles) {
      const [expected, actual] = await Promise.all([
        readFile(join(expectedRoot, name), "utf8"),
        readFile(join(actualRoot, name), "utf8"),
      ]);
      assert.equal(
        normalizeGeneratedText(actual),
        normalizeGeneratedText(expected),
        `${name} differs from pinned sqlc generation`,
      );
    }
    return expectedFiles.length;
  } finally {
    await rm(temporaryRoot, { recursive: true, force: true });
  }
}

async function main() {
  await verifyV2029SQLCArchitecture(defaultCoreRoot);
  const generatedFileCount = await verifyPinnedGeneration(defaultCoreRoot);
  process.stdout.write(`V2-029 sqlc generation verified (${sqlcImage}, ${generatedFileCount} files)\n`);
}

if (process.argv[1] && resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  main().catch((error) => {
    process.stderr.write(`${error.stack || error.message}\n`);
    process.exitCode = 1;
  });
}
