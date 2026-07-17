import { createHash, createHmac, randomBytes } from "node:crypto";
import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  readdirSync,
  rmdirSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import process from "node:process";
import { basename, dirname, join, resolve } from "node:path";

import { parseUniqueJSON } from "./upload-rc-artifacts.ts";

const authoritySchema = "v2-029.release-session-authority.v1";
const entrySchema = "v2-029.release-producer-entry.v1";
const maximumPrivateFileBytes = 16 * 1024;
const artifactByKind = {
  "backup-target": "backup-target-report.json",
  "backup-create": "backup-create.json",
  "backup-restore": "backup-restore-report.json",
} as const;

export type ReleaseProducerKind = keyof typeof artifactByKind;

type ReleaseProducerAuthority = {
  schema: typeof authoritySchema;
  stack_run_id: string;
  stack_run_proof_sha256: string;
  artifact_root_basename: string;
  hmac_key_base64: string;
};

type ReleaseProducerEntry = {
  schema: typeof entrySchema;
  stack_run_id: string;
  stack_run_proof_sha256: string;
  kind: ReleaseProducerKind;
  artifact_file: string;
  artifact_sha256: string;
  hmac_sha256: string;
};

export function createReleaseProducerSession(
  reportRoot: string,
  stackRunID: string,
  proofSHA: string,
): void {
  const root = requirePrivateReportRoot(reportRoot);
  requireStackBinding(stackRunID, proofSHA);
  const session = sessionPaths(root);
  mkdirSync(session.root, { mode: 0o700 });
  mkdirSync(session.entries, { mode: 0o700 });
  const authority: ReleaseProducerAuthority = {
    schema: authoritySchema,
    stack_run_id: stackRunID,
    stack_run_proof_sha256: proofSHA,
    artifact_root_basename: basename(root),
    hmac_key_base64: randomBytes(32).toString("base64"),
  };
  writePrivateJSON(session.authority, authority);
}

export function recordReleaseProducerArtifact(reportFile: string, kind: ReleaseProducerKind): void {
  const expectedName = artifactByKind[kind];
  if (expectedName === undefined) throw new Error("release producer kind is invalid");
  const reportPath = resolve(reportFile);
  const unresolvedRoot = dirname(reportPath);
  const unresolvedSession = sessionPaths(unresolvedRoot);
  if (!pathExists(unresolvedSession.root)) return;
  const root = requirePrivateReportRoot(unresolvedRoot);
  if (basename(reportPath) !== expectedName || reportPath !== join(root, expectedName)) {
    throw new Error("release producer artifact path is invalid");
  }
  const session = sessionPaths(root);
  const authority = loadAuthority(root);
  requireEntryInventory(session.entries, true);
  const artifactSHA256 = snapshotPrivateFile(reportPath).sha256;
  const unsigned = {
    schema: entrySchema,
    stack_run_id: authority.stack_run_id,
    stack_run_proof_sha256: authority.stack_run_proof_sha256,
    kind,
    artifact_file: expectedName,
    artifact_sha256: artifactSHA256,
  } as const;
  const entry: ReleaseProducerEntry = {
    ...unsigned,
    hmac_sha256: entryHMAC(authority, unsigned),
  };
  const entryPath = join(session.entries, `${kind}.json`);
  if (pathExists(entryPath)) {
    const existing = requireEntry(
      parseUniqueJSON(snapshotPrivateFile(entryPath).bytes.toString("utf8")),
      authority,
      kind,
    );
    if (existing.artifact_sha256 !== entry.artifact_sha256 || existing.hmac_sha256 !== entry.hmac_sha256) {
      throw new Error("release producer entry is immutable");
    }
    return;
  }
  writePrivateJSON(entryPath, entry);
}

export function verifyReleaseProducerJournal(reportRoot: string, proofSHA: string): { sha256: string } {
  const root = requirePrivateReportRoot(reportRoot);
  if (!/^[a-f0-9]{64}$/.test(proofSHA)) throw new Error("release proof hash is invalid");
  const session = sessionPaths(root);
  const authority = loadAuthority(root);
  if (authority.stack_run_proof_sha256 !== proofSHA) throw new Error("release producer proof binding is invalid");
  requireEntryInventory(session.entries, false);
  const digest = createHash("sha256");
  for (const kind of Object.keys(artifactByKind).sort() as ReleaseProducerKind[]) {
    const entryPath = join(session.entries, `${kind}.json`);
    const entrySnapshot = snapshotPrivateFile(entryPath);
    const entry = requireEntry(parseUniqueJSON(entrySnapshot.bytes.toString("utf8")), authority, kind);
    const current = snapshotPrivateFile(join(root, entry.artifact_file));
    if (entry.artifact_sha256 !== current.sha256) {
      throw new Error("release producer artifact changed after production");
    }
    digest.update(`${kind}.json\0${entrySnapshot.sha256}\n`, "utf8");
  }
  return { sha256: digest.digest("hex") };
}

export function removeReleaseProducerSession(reportRoot: string): void {
  const root = requirePrivateReportRoot(reportRoot);
  const session = sessionPaths(root);
  loadAuthority(root);
  requireEntryInventory(session.entries, false);
  for (const kind of Object.keys(artifactByKind).sort() as ReleaseProducerKind[]) {
    unlinkSync(join(session.entries, `${kind}.json`));
  }
  rmdirSync(session.entries);
  unlinkSync(session.authority);
  rmdirSync(session.root);
}

export function abortNewReleaseProducerSession(reportRoot: string): void {
  const root = requirePrivateReportRoot(reportRoot);
  const session = sessionPaths(root);
  loadAuthority(root);
  if (readdirSync(session.entries).length !== 0) {
    throw new Error("active release producer session cannot be aborted");
  }
  rmdirSync(session.entries);
  unlinkSync(session.authority);
  rmdirSync(session.root);
}

export function releaseProducerSessionExists(reportRoot: string): boolean {
  return pathExists(sessionPaths(resolve(reportRoot)).root);
}

function sessionPaths(reportRoot: string): { root: string; authority: string; entries: string } {
  const root = join(dirname(reportRoot), `.${basename(reportRoot)}.v2-029-release-session`);
  return { root, authority: join(root, "authority.json"), entries: join(root, "entries") };
}

function loadAuthority(reportRoot: string): ReleaseProducerAuthority {
  const session = sessionPaths(reportRoot);
  requirePrivateDirectory(session.root);
  requirePrivateDirectory(session.entries);
  if (!sameValues(readdirSync(session.root).sort(), ["authority.json", "entries"])) {
    throw new Error("release producer session inventory is invalid");
  }
  const value = parseUniqueJSON(snapshotPrivateFile(session.authority).bytes.toString("utf8"));
  if (!isObject(value) || !exactKeys(value, [
    "schema", "stack_run_id", "stack_run_proof_sha256", "artifact_root_basename", "hmac_key_base64",
  ]) || value.schema !== authoritySchema || value.artifact_root_basename !== basename(reportRoot) ||
    typeof value.stack_run_id !== "string" || typeof value.stack_run_proof_sha256 !== "string" ||
    typeof value.hmac_key_base64 !== "string") {
    throw new Error("release producer authority is invalid");
  }
  requireStackBinding(value.stack_run_id, value.stack_run_proof_sha256);
  const key = Buffer.from(value.hmac_key_base64, "base64");
  if (key.length !== 32 || key.toString("base64") !== value.hmac_key_base64) {
    throw new Error("release producer authority key is invalid");
  }
  return value as ReleaseProducerAuthority;
}

function requireEntry(
  value: unknown,
  authority: ReleaseProducerAuthority,
  kind: ReleaseProducerKind,
): ReleaseProducerEntry {
  const artifactFile = artifactByKind[kind];
  if (!isObject(value) || !exactKeys(value, [
    "schema", "stack_run_id", "stack_run_proof_sha256", "kind", "artifact_file", "artifact_sha256", "hmac_sha256",
  ]) || value.schema !== entrySchema || value.stack_run_id !== authority.stack_run_id ||
    value.stack_run_proof_sha256 !== authority.stack_run_proof_sha256 || value.kind !== kind ||
    value.artifact_file !== artifactFile || typeof value.artifact_sha256 !== "string" ||
    !/^[a-f0-9]{64}$/.test(value.artifact_sha256) || typeof value.hmac_sha256 !== "string" ||
    !/^[a-f0-9]{64}$/.test(value.hmac_sha256)) {
    throw new Error("release producer entry is invalid");
  }
  const unsigned = {
    schema: entrySchema,
    stack_run_id: authority.stack_run_id,
    stack_run_proof_sha256: authority.stack_run_proof_sha256,
    kind,
    artifact_file: artifactFile,
    artifact_sha256: value.artifact_sha256,
  } as const;
  if (value.hmac_sha256 !== entryHMAC(authority, unsigned)) {
    throw new Error("release producer entry authentication failed");
  }
  return value as ReleaseProducerEntry;
}

function entryHMAC(
  authority: ReleaseProducerAuthority,
  entry: Omit<ReleaseProducerEntry, "hmac_sha256">,
): string {
  const input = [
    entrySchema,
    entry.stack_run_id,
    entry.stack_run_proof_sha256,
    entry.kind,
    entry.artifact_file,
    entry.artifact_sha256,
    "",
  ].join("\n");
  return createHmac("sha256", Buffer.from(authority.hmac_key_base64, "base64")).update(input, "utf8").digest("hex");
}

function snapshotPrivateFile(path: string): { bytes: Buffer; sha256: string } {
  const descriptor = openSync(
    path,
    constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW),
  );
  try {
    const before = fstatSync(descriptor);
    if (!before.isFile() || before.size < 2 || before.size > maximumPrivateFileBytes ||
      (process.platform !== "win32" && (before.mode & 0o077) !== 0)) {
      throw new Error("release producer file is invalid");
    }
    const bytes = readFileSync(descriptor);
    const after = fstatSync(descriptor);
    if (bytes.length !== before.size || statIdentity(before) !== statIdentity(after)) {
      throw new Error("release producer file changed while reading");
    }
    return { bytes, sha256: createHash("sha256").update(bytes).digest("hex") };
  } finally {
    closeSync(descriptor);
  }
}

function writePrivateJSON(path: string, value: unknown): void {
  writeFileSync(path, `${JSON.stringify(value)}\n`, { encoding: "utf8", flag: "wx", mode: 0o600 });
}

function requirePrivateReportRoot(path: string): string {
  const root = resolve(path);
  requirePrivateDirectory(root);
  return root;
}

function requirePrivateDirectory(path: string): void {
  if (process.platform === "win32") throw new Error("production ACL proof is unavailable on Windows");
  const stat = lstatSync(path);
  if (stat.isSymbolicLink() || !stat.isDirectory() || (stat.mode & 0o077) !== 0) {
    throw new Error("release producer directory is not private");
  }
}

function requireEntryInventory(entriesRoot: string, allowPartial: boolean): void {
  requirePrivateDirectory(entriesRoot);
  const expected = Object.keys(artifactByKind).sort().map((kind) => `${kind}.json`);
  const actual = readdirSync(entriesRoot).sort();
  if (actual.some((name) => !expected.includes(name)) || (!allowPartial && !sameValues(actual, expected))) {
    throw new Error("release producer entry inventory is invalid");
  }
}

function requireStackBinding(stackRunID: string, proofSHA: string): void {
  if (!/^run-[a-f0-9]{32}$/.test(stackRunID) || !/^[a-f0-9]{64}$/.test(proofSHA)) {
    throw new Error("release producer stack binding is invalid");
  }
}

function statIdentity(stat: {
  dev: number | bigint;
  ino: number | bigint;
  mode: number;
  size: number;
  mtimeMs: number;
  ctimeMs: number;
}): string {
  return [stat.dev, stat.ino, stat.mode, stat.size, stat.mtimeMs, stat.ctimeMs].join(":");
}

function pathExists(path: string): boolean {
  try {
    lstatSync(path);
    return true;
  } catch (error) {
    if (isObject(error) && error.code === "ENOENT") return false;
    throw error;
  }
}

function exactKeys(value: Record<string, unknown>, expected: readonly string[]): boolean {
  return sameValues(Object.keys(value).sort(), [...expected].sort());
}

function sameValues(left: readonly string[], right: readonly string[]): boolean {
  return JSON.stringify(left) === JSON.stringify(right);
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
