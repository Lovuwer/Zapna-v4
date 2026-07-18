import { createHash } from "node:crypto";
import { chmodSync, existsSync, lstatSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import process from "node:process";

import { verifyFrozenSyntheticComposePolicy } from "./upload-rc-synthetic-compose.ts";
import { requireSyntheticInstanceID, uploadRCSyntheticAuthorityFiles } from "./upload-rc-synthetic-contract.ts";
import type { FixedCommand } from "./upload-rc-process.ts";

const maximumComposeSnapshotBytes = 1024 * 1024;
const sha256Pattern = /^[a-f0-9]{64}$/;

export type RenderedSyntheticComposeAuthority = {
  ok: boolean;
  failed_rule_ids: string[];
  checks: unknown[];
  baseComposeJSON: string;
  mergedComposeJSON: string;
};

export type FrozenSyntheticComposeAuthority = {
  basePath: string;
  mergedPath: string;
  baseComposeJSON: string;
  mergedComposeJSON: string;
  proof: SyntheticComposeAuthorityProof;
};

export type SyntheticComposeAuthorityProof = {
  base_sha256: string;
  merged_sha256: string;
};

export type SyntheticAuthorityProof = SyntheticComposeAuthorityProof & {
  fixture_authority_sha256: string;
};

export function freezeSyntheticComposeAuthority(root: string, instanceID: string, rendered: RenderedSyntheticComposeAuthority, repoRoot: string): FrozenSyntheticComposeAuthority {
  const validatedInstanceID = requireSyntheticInstanceID(instanceID);
  const base = canonicalComposeSnapshot(rendered.baseComposeJSON);
  const merged = canonicalComposeSnapshot(rendered.mergedComposeJSON);
  const paths = authorityPaths(root);
  if (Object.values(paths).some((path) => existsSync(path))) throw new Error("synthetic Compose authority already exists");
  const created: string[] = [];
  try {
    writePrivateSnapshot(paths.basePath, base);
    created.push(paths.basePath);
    writePrivateSnapshot(paths.mergedPath, merged);
    created.push(paths.mergedPath);
    writePrivateSnapshot(paths.manifestPath, `${JSON.stringify({
      schema_version: "v2-029.synthetic-compose-authority.v1",
      synthetic_instance_id: validatedInstanceID,
      base_sha256: sha256(base),
      merged_sha256: sha256(merged),
    })}\n`);
    created.push(paths.manifestPath);
    return validateSyntheticComposeAuthority(root, validatedInstanceID, repoRoot);
  } catch (error) {
    for (const path of created.reverse()) rmSync(path, { force: true });
    throw error;
  }
}

export function validateSyntheticComposeAuthority(
  root: string,
  instanceID: string,
  repoRoot: string,
  expectedProof?: SyntheticComposeAuthorityProof,
): FrozenSyntheticComposeAuthority {
  const validatedInstanceID = requireSyntheticInstanceID(instanceID);
  const paths = authorityPaths(root);
  const base = readPrivateSnapshot(paths.basePath, true);
  const merged = readPrivateSnapshot(paths.mergedPath, true);
  const manifestSource = readPrivateSnapshot(paths.manifestPath, false);
  let manifest: unknown;
  try {
    manifest = JSON.parse(manifestSource);
  } catch {
    throw new Error("synthetic Compose authority manifest is invalid");
  }
  if (`${JSON.stringify(manifest)}\n` !== manifestSource) throw new Error("synthetic Compose authority manifest is invalid");
  if (!isObject(manifest) || !exactKeys(manifest, ["schema_version", "synthetic_instance_id", "base_sha256", "merged_sha256"]) ||
    manifest.schema_version !== "v2-029.synthetic-compose-authority.v1" || manifest.synthetic_instance_id !== validatedInstanceID ||
    typeof manifest.base_sha256 !== "string" || !sha256Pattern.test(manifest.base_sha256) ||
    typeof manifest.merged_sha256 !== "string" || !sha256Pattern.test(manifest.merged_sha256) ||
    manifest.base_sha256 !== sha256(base) || manifest.merged_sha256 !== sha256(merged)) {
    throw new Error("synthetic Compose authority manifest is invalid");
  }
  const proof = requireSyntheticComposeAuthorityProof({
    base_sha256: manifest.base_sha256,
    merged_sha256: manifest.merged_sha256,
  });
  if (expectedProof !== undefined) {
    const expected = requireSyntheticComposeAuthorityProof(expectedProof);
    if (proof.base_sha256 !== expected.base_sha256 || proof.merged_sha256 !== expected.merged_sha256) {
      throw new Error("synthetic Compose authority changed from original proof");
    }
  }
  const policy = verifyFrozenSyntheticComposePolicy(JSON.parse(base), JSON.parse(merged), root, repoRoot);
  if (!policy.ok) throw new Error("synthetic Compose authority policy is invalid");
  return {
    basePath: paths.basePath,
    mergedPath: paths.mergedPath,
    baseComposeJSON: base,
    mergedComposeJSON: merged,
    proof,
  };
}

export function withMaterializedSyntheticComposeAuthority<T>(
  authority: FrozenSyntheticComposeAuthority,
  topology: "base" | "merged",
  root: string,
  repoRoot: string,
  callback: (path: string) => T,
): T {
  const source = topology === "base" ? authority.baseComposeJSON : authority.mergedComposeJSON;
  const temporaryRoot = mkdtempSync(join(tmpdir(), "zapna-v2-029-compose-"));
  const path = join(temporaryRoot, `${topology}.snapshot.json`);
  try {
    if (process.platform !== "win32") chmodSync(temporaryRoot, 0o700);
    writePrivateSnapshot(path, source);
    validateMaterializedAuthority(path, source, topology, authority, root, repoRoot);
    try {
      return callback(path);
    } finally {
      validateMaterializedAuthority(path, source, topology, authority, root, repoRoot);
    }
  } finally {
    rmSync(temporaryRoot, { recursive: true, force: true });
  }
}

export function withMaterializedSyntheticComposeCommand<T>(
  authority: FrozenSyntheticComposeAuthority,
  root: string,
  repoRoot: string,
  command: FixedCommand,
  callback: (command: FixedCommand) => T,
): T {
  return withMaterializedSyntheticComposeAuthority(authority, "merged", root, repoRoot, (path) => {
    const indexes = command.argv.flatMap((value, index) => value === "-f" ? [index] : []);
    if (command.executable !== "docker" || command.argv[0] !== "compose" || indexes.length !== 1 ||
      command.argv[indexes[0] + 1] !== authority.mergedPath) {
      throw new Error("synthetic Compose command authority is invalid");
    }
    const argv = [...command.argv];
    argv[indexes[0] + 1] = path;
    return callback({ ...command, argv });
  });
}

export function requireSyntheticComposeAuthorityProof(value: unknown): SyntheticComposeAuthorityProof {
  if (!isObject(value) || !exactKeys(value, ["base_sha256", "merged_sha256"]) ||
    typeof value.base_sha256 !== "string" || !sha256Pattern.test(value.base_sha256) ||
    typeof value.merged_sha256 !== "string" || !sha256Pattern.test(value.merged_sha256)) {
    throw new Error("synthetic Compose authority proof is invalid");
  }
  return {
    base_sha256: value.base_sha256,
    merged_sha256: value.merged_sha256,
  };
}

export function requireSyntheticAuthorityProof(value: unknown): SyntheticAuthorityProof {
  if (!isObject(value) || !exactKeys(value, ["base_sha256", "merged_sha256", "fixture_authority_sha256"]) ||
    typeof value.fixture_authority_sha256 !== "string" || !sha256Pattern.test(value.fixture_authority_sha256)) {
    throw new Error("synthetic authority proof is invalid");
  }
  return {
    ...requireSyntheticComposeAuthorityProof({
      base_sha256: value.base_sha256,
      merged_sha256: value.merged_sha256,
    }),
    fixture_authority_sha256: value.fixture_authority_sha256,
  };
}

function authorityPaths(root: string): { basePath: string; mergedPath: string; manifestPath: string } {
  return {
    basePath: join(root, uploadRCSyntheticAuthorityFiles.base),
    mergedPath: join(root, uploadRCSyntheticAuthorityFiles.merged),
    manifestPath: join(root, uploadRCSyntheticAuthorityFiles.manifest),
  };
}

function canonicalComposeSnapshot(source: string): string {
  if (Buffer.byteLength(source, "utf8") < 2 || Buffer.byteLength(source, "utf8") > maximumComposeSnapshotBytes) {
    throw new Error("synthetic Compose snapshot is outside bounds");
  }
  let parsed: unknown;
  try {
    parsed = JSON.parse(source);
  } catch {
    throw new Error("synthetic Compose snapshot is invalid");
  }
  if (!isObject(parsed)) throw new Error("synthetic Compose snapshot is invalid");
  const canonical = `${JSON.stringify(parsed)}\n`;
  if (Buffer.byteLength(canonical, "utf8") > maximumComposeSnapshotBytes) throw new Error("synthetic Compose snapshot is outside bounds");
  if (source !== canonical) throw new Error("synthetic Compose snapshot is not canonical");
  return canonical;
}

function validateMaterializedAuthority(
  path: string,
  source: string,
  topology: "base" | "merged",
  authority: FrozenSyntheticComposeAuthority,
  root: string,
  repoRoot: string,
): void {
  const clone = readPrivateSnapshot(path, true);
  if (clone !== source) throw new Error("materialized synthetic Compose authority changed");
  const base = topology === "base" ? clone : authority.baseComposeJSON;
  const merged = topology === "merged" ? clone : authority.mergedComposeJSON;
  if (!verifyFrozenSyntheticComposePolicy(JSON.parse(base), JSON.parse(merged), root, repoRoot).ok) {
    throw new Error("materialized synthetic Compose authority policy is invalid");
  }
}

function readPrivateSnapshot(path: string, composeSnapshot: boolean): string {
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isFile() || stat.size < 2 || stat.size > maximumComposeSnapshotBytes) {
    throw new Error("synthetic Compose authority entry is invalid");
  }
  if (process.platform !== "win32" && (stat.mode & 0o777) !== 0o400) {
    throw new Error("synthetic Compose authority permissions are unsafe");
  }
  const source = readFileSync(path, "utf8");
  return composeSnapshot ? canonicalComposeSnapshot(source) : source;
}

function writePrivateSnapshot(path: string, source: string): void {
  if (Buffer.byteLength(source, "utf8") > maximumComposeSnapshotBytes) throw new Error("synthetic Compose authority entry is outside bounds");
  writeFileSync(path, source, { encoding: "utf8", flag: "wx", mode: 0o400 });
  if (process.platform !== "win32") chmodSync(path, 0o400);
}

function sha256(source: string): string {
  return createHash("sha256").update(source).digest("hex");
}

function exactKeys(value: Record<string, unknown>, expected: readonly string[]): boolean {
  return JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
