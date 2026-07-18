import {
  createHash,
  createPrivateKey,
  createPublicKey,
  generateKeyPairSync,
  sign,
  verify,
} from "node:crypto";
import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  readdirSync,
  renameSync,
  rmdirSync,
  unlinkSync,
  writeFileSync,
} from "node:fs";
import process from "node:process";
import { basename, dirname, isAbsolute, join, resolve } from "node:path";

import { parseUniqueJSON } from "./upload-unique-json.ts";

const authoritySchema = "v2-029.release-session-authority.v2";
const entrySchema = "v2-029.release-producer-entry.v2";
const maximumPrivateFileBytes = 32 * 1024;
const artifactByKind = {
  "backup-target": "backup-target-report.json",
  "backup-create": "backup-create.json",
  "backup-restore": "backup-restore-report.json",
} as const;
const producerKinds = Object.keys(artifactByKind).sort() as ReleaseProducerKind[];

export type ReleaseProducerKind = keyof typeof artifactByKind;
export type ReleaseProducerSigningKeyPair = {
  publicKeyBase64: string;
  privateKeyBase64: string;
};
export type ReleaseProducerSessionOptions = {
  signingKeyPair: ReleaseProducerSigningKeyPair;
  deploymentEnvironment: Record<string, string>;
  projectName: string;
};
export type ReleaseProducerEntry = {
  schema: typeof entrySchema;
  stack_run_id: string;
  stack_run_proof_sha256: string;
  kind: ReleaseProducerKind;
  artifact_file: string;
  artifact_sha256: string;
  signature_base64: string;
};
export type ReleaseProducerEntries = Record<ReleaseProducerKind, ReleaseProducerEntry>;
export type ReleaseProducerRemovalStage =
  | "session-renamed"
  | `entry-removed:${ReleaseProducerKind}`
  | "entries-directory-removed"
  | "authority-removed"
  | "tombstone-removed";

type ReleaseProducerAuthority = {
  schema: typeof authoritySchema;
  stack_run_id: string;
  stack_run_proof_sha256: string;
  artifact_root_basename: string;
  signing_public_key_base64: string;
  signing_private_key_base64: string;
  project_name: string;
  deployment_environment: Record<string, string>;
};

export function generateReleaseProducerSigningKeyPair(): ReleaseProducerSigningKeyPair {
  const pair = generateKeyPairSync("ed25519");
  return {
    publicKeyBase64: pair.publicKey.export({ format: "der", type: "spki" }).toString("base64"),
    privateKeyBase64: pair.privateKey.export({ format: "der", type: "pkcs8" }).toString("base64"),
  };
}

export function validateReleaseProducerPublicKey(value: string): string {
  requirePublicSigningKey(value);
  return value;
}

export function createReleaseProducerSession(
  reportRoot: string,
  stackRunID: string,
  proofSHA: string,
  options: ReleaseProducerSessionOptions,
): void {
  const root = requirePrivateReportRoot(reportRoot);
  requireStackBinding(stackRunID, proofSHA);
  const keys = requireSigningKeyPair(options.signingKeyPair);
  const deploymentEnvironment = requireDeploymentEnvironment(options.deploymentEnvironment);
  if (!/^[a-z0-9][a-z0-9_-]{0,62}$/.test(options.projectName)) {
    throw new Error("release producer project authority is invalid");
  }
  const session = sessionPaths(root);
  if (pathExists(session.tombstone)) cleanupRemovalTombstone(root);
  mkdirSync(session.root, { mode: 0o700 });
  mkdirSync(session.entries, { mode: 0o700 });
  const authority: ReleaseProducerAuthority = {
    schema: authoritySchema,
    stack_run_id: stackRunID,
    stack_run_proof_sha256: proofSHA,
    artifact_root_basename: basename(root),
    signing_public_key_base64: keys.publicKeyBase64,
    signing_private_key_base64: keys.privateKeyBase64,
    project_name: options.projectName,
    deployment_environment: deploymentEnvironment,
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
  const authority = loadAuthorityFromPath(root, session.root);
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
    signature_base64: signEntry(authority.signing_private_key_base64, unsigned),
  };
  const entryPath = join(session.entries, `${kind}.json`);
  if (pathExists(entryPath)) {
    const existing = requireEntry(
      parseUniqueJSON(snapshotPrivateFile(entryPath).bytes.toString("utf8")),
      authority.stack_run_id,
      authority.stack_run_proof_sha256,
      authority.signing_public_key_base64,
      kind,
    );
    if (existing.artifact_sha256 !== entry.artifact_sha256 ||
      existing.signature_base64 !== entry.signature_base64) {
      throw new Error("release producer entry is immutable");
    }
    return;
  }
  writePrivateJSON(entryPath, entry);
}

export function verifyReleaseProducerJournal(
  reportRoot: string,
  proofSHA: string,
): { sha256: string; entries: ReleaseProducerEntries } {
  const root = requirePrivateReportRoot(reportRoot);
  if (!/^[a-f0-9]{64}$/.test(proofSHA)) throw new Error("release proof hash is invalid");
  const session = sessionPaths(root);
  const authority = loadAuthorityFromPath(root, session.root);
  if (authority.stack_run_proof_sha256 !== proofSHA) throw new Error("release producer proof binding is invalid");
  requireEntryInventory(session.entries, false);
  const hashes: Record<string, string> = {};
  for (const kind of producerKinds) {
    hashes[artifactByKind[kind]] = snapshotPrivateFile(join(root, artifactByKind[kind])).sha256;
  }
  return verifyEmbeddedReleaseProducerEntries(
    Object.fromEntries(producerKinds.map((kind) => {
      const entry = parseUniqueJSON(snapshotPrivateFile(join(session.entries, `${kind}.json`)).bytes.toString("utf8"));
      return [kind, entry];
    })),
    authority.stack_run_id,
    authority.stack_run_proof_sha256,
    authority.signing_public_key_base64,
    hashes,
  );
}

export function verifyEmbeddedReleaseProducerEntries(
  value: unknown,
  stackRunID: string,
  proofSHA: string,
  publicKeyBase64: string,
  artifactHashes: Record<string, string>,
): { sha256: string; entries: ReleaseProducerEntries } {
  requireStackBinding(stackRunID, proofSHA);
  requirePublicSigningKey(publicKeyBase64);
  if (!isObject(value) || !exactKeys(value, producerKinds)) {
    throw new Error("release producer entries are invalid");
  }
  const entries = {} as ReleaseProducerEntries;
  const digest = createHash("sha256");
  for (const kind of producerKinds) {
    const entry = requireEntry(value[kind], stackRunID, proofSHA, publicKeyBase64, kind);
    if (artifactHashes[entry.artifact_file] !== entry.artifact_sha256) {
      throw new Error("release producer artifact changed after production");
    }
    entries[kind] = entry;
    digest.update(`${kind}.json\0${entrySHA256(entry)}\n`, "utf8");
  }
  return { sha256: digest.digest("hex"), entries };
}

export function loadReleaseTeardownAuthority(reportRoot: string): {
  environment: Record<string, string>;
  projectName: string;
  stackRunID: string;
  proofSHA256: string;
  publicKeyBase64: string;
} {
  const root = requirePrivateReportRoot(reportRoot);
  const paths = sessionPaths(root);
  const authorityRoot = pathExists(paths.root) ? paths.root : paths.tombstone;
  const authority = loadAuthorityFromPath(root, authorityRoot);
  return {
    environment: authority.deployment_environment,
    projectName: authority.project_name,
    stackRunID: authority.stack_run_id,
    proofSHA256: authority.stack_run_proof_sha256,
    publicKeyBase64: authority.signing_public_key_base64,
  };
}

export function removeReleaseProducerSession(
  reportRoot: string,
  afterStage: (stage: ReleaseProducerRemovalStage) => void = () => {},
): void {
  const root = requirePrivateReportRoot(reportRoot);
  const paths = sessionPaths(root);
  if (pathExists(paths.root) && pathExists(paths.tombstone)) {
    throw new Error("release producer removal state is ambiguous");
  }
  if (pathExists(paths.root)) {
    loadAuthorityFromPath(root, paths.root);
    requireEntryInventory(join(paths.root, "entries"), false);
    renameSync(paths.root, paths.tombstone);
    afterStage("session-renamed");
  }
  if (pathExists(paths.tombstone)) cleanupRemovalTombstone(root, afterStage);
}

export function abortNewReleaseProducerSession(reportRoot: string): void {
  const root = requirePrivateReportRoot(reportRoot);
  const paths = sessionPaths(root);
  loadAuthorityFromPath(root, paths.root);
  if (readdirSync(paths.entries).length !== 0) {
    throw new Error("active release producer session cannot be aborted");
  }
  renameSync(paths.root, paths.tombstone);
  cleanupRemovalTombstone(root);
}

export function releaseProducerSessionExists(reportRoot: string): boolean {
  return pathExists(sessionPaths(resolve(reportRoot)).root);
}

function cleanupRemovalTombstone(
  reportRoot: string,
  afterStage: (stage: ReleaseProducerRemovalStage) => void = () => {},
): void {
  const paths = sessionPaths(reportRoot);
  requirePrivateDirectory(paths.tombstone);
  const rootNames = readdirSync(paths.tombstone).sort();
  if (rootNames.some((name) => name !== "authority.json" && name !== "entries")) {
    throw new Error("release producer tombstone inventory is invalid");
  }
  const tombstoneAuthority = join(paths.tombstone, "authority.json");
  const tombstoneEntries = join(paths.tombstone, "entries");
  if (pathExists(tombstoneEntries)) {
    if (!pathExists(tombstoneAuthority)) throw new Error("release producer tombstone authority is missing");
    loadAuthorityFromPath(reportRoot, paths.tombstone);
    requirePrivateDirectory(tombstoneEntries);
    const actual = readdirSync(tombstoneEntries).sort();
    const expected = producerKinds.map((kind) => `${kind}.json`);
    if (actual.some((name) => !expected.includes(name))) {
      throw new Error("release producer tombstone entries are invalid");
    }
    for (const kind of producerKinds) {
      const entryPath = join(tombstoneEntries, `${kind}.json`);
      if (!pathExists(entryPath)) continue;
      snapshotPrivateFile(entryPath);
      unlinkSync(entryPath);
      afterStage(`entry-removed:${kind}`);
    }
    rmdirSync(tombstoneEntries);
    afterStage("entries-directory-removed");
  }
  if (pathExists(tombstoneAuthority)) {
    snapshotPrivateFile(tombstoneAuthority);
    unlinkSync(tombstoneAuthority);
    afterStage("authority-removed");
  }
  if (readdirSync(paths.tombstone).length !== 0) {
    throw new Error("release producer tombstone is not empty");
  }
  rmdirSync(paths.tombstone);
  afterStage("tombstone-removed");
}

function sessionPaths(reportRoot: string): {
  root: string;
  authority: string;
  entries: string;
  tombstone: string;
} {
  const root = join(dirname(reportRoot), `.${basename(reportRoot)}.v2-029-release-session`);
  return {
    root,
    authority: join(root, "authority.json"),
    entries: join(root, "entries"),
    tombstone: `${root}.removing`,
  };
}

function loadAuthorityFromPath(reportRoot: string, authorityRoot: string): ReleaseProducerAuthority {
  requirePrivateDirectory(authorityRoot);
  const authorityRootNames = readdirSync(authorityRoot).sort();
  if (authorityRootNames.some((name) => name !== "authority.json" && name !== "entries") ||
    (authorityRoot === sessionPaths(reportRoot).root &&
      !sameValues(authorityRootNames, ["authority.json", "entries"]))) {
    throw new Error("release producer authority inventory is invalid");
  }
  const authorityPath = join(authorityRoot, "authority.json");
  const value = parseUniqueJSON(snapshotPrivateFile(authorityPath).bytes.toString("utf8"));
  if (!isObject(value) || !exactKeys(value, [
    "schema", "stack_run_id", "stack_run_proof_sha256", "artifact_root_basename",
    "signing_public_key_base64", "signing_private_key_base64", "project_name", "deployment_environment",
  ]) || value.schema !== authoritySchema || value.artifact_root_basename !== basename(reportRoot) ||
    typeof value.stack_run_id !== "string" || typeof value.stack_run_proof_sha256 !== "string" ||
    typeof value.signing_public_key_base64 !== "string" || typeof value.signing_private_key_base64 !== "string" ||
    typeof value.project_name !== "string" || !isObject(value.deployment_environment)) {
    throw new Error("release producer authority is invalid");
  }
  requireStackBinding(value.stack_run_id, value.stack_run_proof_sha256);
  requireSigningKeyPair({
    publicKeyBase64: value.signing_public_key_base64,
    privateKeyBase64: value.signing_private_key_base64,
  });
  if (!/^[a-z0-9][a-z0-9_-]{0,62}$/.test(value.project_name)) {
    throw new Error("release producer project authority is invalid");
  }
  requireDeploymentEnvironment(value.deployment_environment as Record<string, string>);
  return value as ReleaseProducerAuthority;
}

function requireEntry(
  value: unknown,
  stackRunID: string,
  proofSHA: string,
  publicKeyBase64: string,
  kind: ReleaseProducerKind,
): ReleaseProducerEntry {
  const artifactFile = artifactByKind[kind];
  if (!isObject(value) || !exactKeys(value, [
    "schema", "stack_run_id", "stack_run_proof_sha256", "kind", "artifact_file", "artifact_sha256",
    "signature_base64",
  ]) || value.schema !== entrySchema || value.stack_run_id !== stackRunID ||
    value.stack_run_proof_sha256 !== proofSHA || value.kind !== kind ||
    value.artifact_file !== artifactFile || typeof value.artifact_sha256 !== "string" ||
    !/^[a-f0-9]{64}$/.test(value.artifact_sha256) || typeof value.signature_base64 !== "string") {
    throw new Error("release producer entry is invalid");
  }
  const signature = Buffer.from(value.signature_base64, "base64");
  if (signature.length !== 64 || signature.toString("base64") !== value.signature_base64) {
    throw new Error("release producer signature is invalid");
  }
  const unsigned = {
    schema: entrySchema,
    stack_run_id: stackRunID,
    stack_run_proof_sha256: proofSHA,
    kind,
    artifact_file: artifactFile,
    artifact_sha256: value.artifact_sha256,
  } as const;
  if (!verify(
    null,
    Buffer.from(entrySigningInput(unsigned), "utf8"),
    requirePublicSigningKey(publicKeyBase64),
    signature,
  )) {
    throw new Error("release producer signature verification failed");
  }
  return value as ReleaseProducerEntry;
}

function signEntry(
  privateKeyBase64: string,
  entry: Omit<ReleaseProducerEntry, "signature_base64">,
): string {
  const key = createPrivateKey({
    key: Buffer.from(privateKeyBase64, "base64"),
    format: "der",
    type: "pkcs8",
  });
  return sign(null, Buffer.from(entrySigningInput(entry), "utf8"), key).toString("base64");
}

function entrySigningInput(entry: Omit<ReleaseProducerEntry, "signature_base64">): string {
  return [
    entrySchema,
    entry.stack_run_id,
    entry.stack_run_proof_sha256,
    entry.kind,
    entry.artifact_file,
    entry.artifact_sha256,
    "",
  ].join("\n");
}

function entrySHA256(entry: ReleaseProducerEntry): string {
  return createHash("sha256").update(`${JSON.stringify(entry)}\n`, "utf8").digest("hex");
}

function requireSigningKeyPair(value: ReleaseProducerSigningKeyPair): ReleaseProducerSigningKeyPair {
  const publicKey = requirePublicSigningKey(value.publicKeyBase64);
  const privateBytes = Buffer.from(value.privateKeyBase64, "base64");
  if (privateBytes.toString("base64") !== value.privateKeyBase64) {
    throw new Error("release producer private key is invalid");
  }
  const privateKey = createPrivateKey({ key: privateBytes, format: "der", type: "pkcs8" });
  if (privateKey.asymmetricKeyType !== "ed25519") throw new Error("release producer private key is invalid");
  const derived = createPublicKey(privateKey).export({ format: "der", type: "spki" });
  const expected = publicKey.export({ format: "der", type: "spki" });
  if (!Buffer.from(derived).equals(Buffer.from(expected))) {
    throw new Error("release producer signing keypair is invalid");
  }
  return value;
}

function requirePublicSigningKey(value: string): ReturnType<typeof createPublicKey> {
  const bytes = Buffer.from(value, "base64");
  if (bytes.toString("base64") !== value) throw new Error("release producer public key is invalid");
  const key = createPublicKey({ key: bytes, format: "der", type: "spki" });
  if (key.asymmetricKeyType !== "ed25519") throw new Error("release producer public key is invalid");
  return key;
}

function requireDeploymentEnvironment(value: Record<string, string>): Record<string, string> {
  const entries = Object.entries(value).sort(([left], [right]) => left.localeCompare(right));
  if (entries.length < 1 || entries.length > 32 ||
    entries.some(([name, path]) => !/^[A-Z][A-Z0-9_]{1,127}$/.test(name) ||
      typeof path !== "string" || !isAbsolute(path) || path.length > 4096)) {
    throw new Error("release teardown environment is invalid");
  }
  return Object.fromEntries(entries);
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
  const expected = producerKinds.map((kind) => `${kind}.json`);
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
