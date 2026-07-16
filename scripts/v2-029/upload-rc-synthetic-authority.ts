import { createHash } from "node:crypto";
import { chmodSync, existsSync, lstatSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import process from "node:process";

import { verifyFrozenSyntheticComposePolicy } from "./upload-rc-synthetic-compose.ts";
import { requireSyntheticInstanceID, uploadRCSyntheticAuthorityFiles } from "./upload-rc-synthetic-contract.ts";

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

export function validateSyntheticComposeAuthority(root: string, instanceID: string, repoRoot: string): FrozenSyntheticComposeAuthority {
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
  const policy = verifyFrozenSyntheticComposePolicy(JSON.parse(base), JSON.parse(merged), root, repoRoot);
  if (!policy.ok) throw new Error("synthetic Compose authority policy is invalid");
  return { basePath: paths.basePath, mergedPath: paths.mergedPath };
}

function authorityPaths(root: string): FrozenSyntheticComposeAuthority & { manifestPath: string } {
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
