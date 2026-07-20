import {
  createHash,
  createPublicKey,
  verify,
} from "node:crypto";
import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  openSync,
  readFileSync,
  realpathSync,
} from "node:fs";
import { dirname, isAbsolute, relative, resolve } from "node:path";

const CHECKOUT_KEYS = [
  "commit_sha",
  "dirty",
  "dirty_path_count",
  "dirty_paths_sha256",
  "dirty_tree_sha256",
];

export function canonicalJSONString(value) {
  if (value === null || typeof value === "boolean" || typeof value === "string") {
    return JSON.stringify(value);
  }
  if (typeof value === "number") {
    if (!Number.isFinite(value)) throw new Error("trusted JSON number is invalid");
    return JSON.stringify(value);
  }
  if (Array.isArray(value)) {
    return `[${value.map(canonicalJSONString).join(",")}]`;
  }
  if (isPlainObject(value)) {
    return `{${Object.keys(value).sort().map((key) =>
      `${JSON.stringify(key)}:${canonicalJSONString(value[key])}`
    ).join(",")}}`;
  }
  throw new Error("trusted JSON value is invalid");
}

export function exactObjectKeys(value, expected) {
  return isPlainObject(value)
    && JSON.stringify(Object.keys(value).sort()) === JSON.stringify([...expected].sort());
}

export function verifyDetachedEd25519Manifest({
  repoRoot,
  manifestPath,
  signaturePath,
  publicKeyBase64,
  schemaVersion,
  specId,
  purpose,
  artifactKinds,
  additionalManifestKeys = [],
  artifactsMustBeExternal = true,
  parseArtifactsAsJSON = true,
  expectedArtifactPaths,
}) {
  const manifestSnapshot = readProtectedExternalFile(manifestPath, repoRoot, 128 * 1024);
  const signatureSnapshot = readProtectedExternalFile(signaturePath, repoRoot, 256);
  const manifest = parseCanonicalJSON(manifestSnapshot.bytes, "trusted evidence manifest");
  const expectedKeys = [
    "schema_version",
    "spec_id",
    "purpose",
    "checkout",
    "issued_at",
    "artifacts",
    ...additionalManifestKeys,
  ];
  if (!exactObjectKeys(manifest, expectedKeys)
    || manifest.schema_version !== schemaVersion
    || manifest.spec_id !== specId
    || manifest.purpose !== purpose
    || !validCheckout(manifest.checkout)
    || !validISOTimestamp(manifest.issued_at)
    || !Array.isArray(manifest.artifacts)) {
    throw new Error("trusted evidence manifest schema or keys are invalid");
  }

  const publicKeyDER = decodeCanonicalBase64(publicKeyBase64, "protected trust root");
  const publicKey = createPublicKey({ key: publicKeyDER, format: "der", type: "spki" });
  if (publicKey.asymmetricKeyType !== "ed25519") {
    throw new Error("protected trust root is not Ed25519");
  }
  const signature = decodeCanonicalBase64(
    signatureSnapshot.bytes.toString("utf8").replace(/\n$/, ""),
    "detached signature",
  );
  if (signature.length !== 64 || !verify(null, manifestSnapshot.bytes, publicKey, signature)) {
    throw new Error("trusted evidence manifest signature is invalid");
  }

  const expectedKinds = [...artifactKinds].sort();
  if (!artifactsMustBeExternal
    && (!expectedArtifactPaths || Object.keys(expectedArtifactPaths).length !== expectedKinds.length)) {
    throw new Error("repository evidence requires exact allowlisted artifact paths");
  }
  const actualKinds = manifest.artifacts.map((artifact) => artifact?.kind).sort();
  if (new Set(actualKinds).size !== actualKinds.length
    || JSON.stringify(actualKinds) !== JSON.stringify(expectedKinds)) {
    throw new Error("trusted evidence manifest artifact kinds are invalid");
  }

  const artifacts = new Map();
  for (const artifact of manifest.artifacts) {
    if (!exactObjectKeys(artifact, ["kind", "path", "sha256"])
      || typeof artifact.kind !== "string"
      || typeof artifact.path !== "string"
      || !/^sha256:[a-f0-9]{64}$/.test(artifact.sha256)) {
      throw new Error("trusted evidence manifest artifact keys are invalid");
    }
    const expectedPath = expectedArtifactPaths?.[artifact.kind];
    if (expectedPath !== undefined && !samePath(resolve(artifact.path), resolve(expectedPath))) {
      throw new Error(`trusted evidence artifact path is invalid for ${artifact.kind}`);
    }
    const snapshot = readStableFile(artifact.path, repoRoot, 4 * 1024 * 1024, {
      mustBeExternal: artifactsMustBeExternal,
      privatePermissions: artifactsMustBeExternal,
    });
    const actualSHA256 = sha256(snapshot.bytes);
    if (actualSHA256 !== artifact.sha256) {
      throw new Error(`trusted evidence artifact digest is invalid for ${artifact.kind}`);
    }
    artifacts.set(artifact.kind, {
      value: parseArtifactsAsJSON
        ? parseCanonicalJSON(snapshot.bytes, `trusted evidence artifact ${artifact.kind}`)
        : undefined,
      sha256: actualSHA256,
    });
  }

  return {
    manifest,
    manifestSHA256: sha256(manifestSnapshot.bytes),
    trustRootSHA256: sha256(publicKeyDER),
    artifacts,
  };
}

function readProtectedExternalFile(path, repoRoot, maximumBytes) {
  return readStableFile(path, repoRoot, maximumBytes, {
    mustBeExternal: true,
    privatePermissions: true,
  });
}

function readStableFile(path, repoRoot, maximumBytes, { mustBeExternal, privatePermissions }) {
  if (typeof path !== "string" || !isAbsolute(path)) {
    throw new Error("trusted evidence path must be absolute");
  }
  const repository = realpathSync(repoRoot);
  const resolved = resolve(path);
  const canonical = realpathSync(resolved);
  if (mustBeExternal && (samePath(canonical, repository) || isWithin(repository, canonical))) {
    throw new Error("trusted evidence must remain outside the repository");
  }
  const parentPath = dirname(resolved);
  const parent = lstatSync(parentPath);
  if (parent.isSymbolicLink()
    || !parent.isDirectory()
    || !samePath(realpathSync(parentPath), resolve(parentPath))
    || (privatePermissions && process.platform !== "win32" && (parent.mode & 0o077) !== 0)) {
    throw new Error("trusted evidence directory is invalid");
  }

  const flags = constants.O_RDONLY | (process.platform === "win32" ? 0 : constants.O_NOFOLLOW);
  let descriptor;
  try {
    descriptor = openSync(canonical, flags);
    const before = fstatSync(descriptor);
    const namedBefore = lstatSync(resolved);
    if (!before.isFile()
      || before.size < 2
      || before.size > maximumBytes
      || namedBefore.isSymbolicLink()
      || !namedBefore.isFile()
      || statIdentity(before) !== statIdentity(namedBefore)
      || !samePath(canonical, resolved)
      || (privatePermissions && process.platform !== "win32" && (before.mode & 0o077) !== 0)) {
      throw new Error("trusted evidence file is invalid");
    }
    const bytes = readFileSync(descriptor);
    const after = fstatSync(descriptor);
    const namedAfter = lstatSync(resolved);
    if (bytes.length !== before.size
      || statIdentity(before) !== statIdentity(after)
      || namedAfter.isSymbolicLink()
      || !namedAfter.isFile()
      || statIdentity(after) !== statIdentity(namedAfter)
      || !samePath(realpathSync(resolved), canonical)) {
      throw new Error("trusted evidence file changed while being read");
    }
    return { bytes };
  } finally {
    if (descriptor !== undefined) closeSync(descriptor);
  }
}

function parseCanonicalJSON(bytes, label) {
  const source = bytes.toString("utf8");
  let value;
  try {
    value = JSON.parse(source);
  } catch {
    throw new Error(`${label} is not JSON`);
  }
  if (source !== `${canonicalJSONString(value)}\n`) {
    throw new Error(`${label} is not canonical JSON`);
  }
  return value;
}

function decodeCanonicalBase64(value, label) {
  if (typeof value !== "string" || !/^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$/.test(value)) {
    throw new Error(`${label} is not canonical base64`);
  }
  const bytes = Buffer.from(value, "base64");
  if (bytes.toString("base64") !== value) throw new Error(`${label} is not canonical base64`);
  return bytes;
}

function validCheckout(value) {
  return exactObjectKeys(value, CHECKOUT_KEYS)
    && typeof value.commit_sha === "string"
    && value.commit_sha.length > 0
    && typeof value.dirty === "boolean"
    && Number.isSafeInteger(value.dirty_path_count)
    && value.dirty_path_count >= 0
    && /^sha256:[a-f0-9]{64}$/.test(value.dirty_paths_sha256 ?? "")
    && /^sha256:[a-f0-9]{64}$/.test(value.dirty_tree_sha256 ?? "");
}

function validISOTimestamp(value) {
  return typeof value === "string"
    && Number.isFinite(Date.parse(value))
    && new Date(value).toISOString() === value;
}

function isPlainObject(value) {
  if (value === null || typeof value !== "object" || Array.isArray(value)) return false;
  const prototype = Object.getPrototypeOf(value);
  return prototype === Object.prototype || prototype === null;
}

function isWithin(parent, child) {
  const path = relative(parent, child);
  return path !== "" && path !== ".." && !path.startsWith(`..${process.platform === "win32" ? "\\" : "/"}`);
}

function samePath(left, right) {
  return process.platform === "win32"
    ? left.toLowerCase() === right.toLowerCase()
    : left === right;
}

function statIdentity(stat) {
  const fields = [stat.ino, stat.mode, stat.nlink, stat.size, stat.mtimeMs, stat.ctimeMs];
  return (process.platform === "win32" ? fields : [stat.dev, ...fields]).join(":");
}

function sha256(bytes) {
  return `sha256:${createHash("sha256").update(bytes).digest("hex")}`;
}
