import assert from "node:assert/strict";
import { createHash, generateKeyPairSync, sign } from "node:crypto";
import { chmod, mkdir, mkdtemp, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import {
  canonicalJSONString,
  verifyDetachedEd25519Manifest,
} from "./trusted-evidence.mjs";

const keys = generateKeyPairSync("ed25519");
const wrongKeys = generateKeyPairSync("ed25519");
const publicKeyBase64 = keys.publicKey.export({ format: "der", type: "spki" }).toString("base64");

test("detached Ed25519 manifest verifies canonical external artifacts", async () => {
  const fixture = await signedManifestFixture();
  const verified = verifyDetachedEd25519Manifest({
    repoRoot: fixture.repoRoot,
    manifestPath: fixture.manifestPath,
    signaturePath: fixture.signaturePath,
    publicKeyBase64,
    schemaVersion: "zapna.trusted-evidence-manifest.v1",
    specId: "V2-033",
    purpose: "production_evidence",
    artifactKinds: ["rollback"],
  });

  assert.equal(verified.artifacts.get("rollback").value.status, "pass");
  assert.match(verified.manifestSHA256, /^sha256:[a-f0-9]{64}$/);
});

test("detached manifest rejects wrong keys, digests, unknown fields, and repository paths", async () => {
  const wrongKey = await signedManifestFixture();
  assert.throws(() => verifyFixture(wrongKey, {
    publicKeyBase64: wrongKeys.publicKey.export({ format: "der", type: "spki" }).toString("base64"),
  }), /signature/i);

  const wrongDigest = await signedManifestFixture({
    artifact: { schema_version: "rollback.v1", status: "fail" },
    signedArtifact: { schema_version: "rollback.v1", status: "pass" },
  });
  assert.throws(() => verifyFixture(wrongDigest), /digest/i);

  const unknownField = await signedManifestFixture({ manifestExtra: { email: "operator@example.com" } });
  assert.throws(() => verifyFixture(unknownField), /keys/i);

  const repositoryArtifact = await signedManifestFixture({ artifactInsideRepository: true });
  assert.throws(() => verifyFixture(repositoryArtifact), /outside the repository/i);
});

test("detached review manifest can bind exact allowlisted repository bytes", async () => {
  const fixture = await signedManifestFixture({ artifactInsideRepository: true });
  const verified = verifyDetachedEd25519Manifest({
    repoRoot: fixture.repoRoot,
    manifestPath: fixture.manifestPath,
    signaturePath: fixture.signaturePath,
    publicKeyBase64,
    schemaVersion: "zapna.trusted-evidence-manifest.v1",
    specId: "V2-033",
    purpose: "production_evidence",
    artifactKinds: ["rollback"],
    artifactsMustBeExternal: false,
    parseArtifactsAsJSON: false,
    expectedArtifactPaths: { rollback: join(fixture.repoRoot, "rollback.json") },
  });

  assert.match(verified.artifacts.get("rollback").sha256, /^sha256:[a-f0-9]{64}$/);
  assert.equal(verified.artifacts.get("rollback").value, undefined);
});

function verifyFixture(fixture, overrides = {}) {
  return verifyDetachedEd25519Manifest({
    repoRoot: fixture.repoRoot,
    manifestPath: fixture.manifestPath,
    signaturePath: fixture.signaturePath,
    publicKeyBase64,
    schemaVersion: "zapna.trusted-evidence-manifest.v1",
    specId: "V2-033",
    purpose: "production_evidence",
    artifactKinds: ["rollback"],
    ...overrides,
  });
}

async function signedManifestFixture(options = {}) {
  const root = await mkdtemp(join(tmpdir(), "zapna-trusted-evidence-"));
  const repoRoot = join(root, "repo");
  const externalRoot = join(root, "protected");
  await mkdir(repoRoot);
  await mkdir(externalRoot);
  if (process.platform !== "win32") await chmod(externalRoot, 0o700);

  const artifact = options.artifact ?? { schema_version: "rollback.v1", status: "pass" };
  const signedArtifact = options.signedArtifact ?? artifact;
  const artifactPath = options.artifactInsideRepository
    ? join(repoRoot, "rollback.json")
    : join(externalRoot, "rollback.json");
  await writeCanonicalJSON(artifactPath, artifact);
  const manifest = {
    schema_version: "zapna.trusted-evidence-manifest.v1",
    spec_id: "V2-033",
    purpose: "production_evidence",
    checkout: {
      commit_sha: "a".repeat(40),
      dirty: false,
      dirty_paths_sha256: `sha256:${"b".repeat(64)}`,
      dirty_tree_sha256: `sha256:${"c".repeat(64)}`,
      dirty_path_count: 0,
    },
    issued_at: "2026-07-19T00:00:00.000Z",
    artifacts: [{
      kind: "rollback",
      path: artifactPath,
      sha256: sha256Canonical(signedArtifact),
    }],
    ...options.manifestExtra,
  };
  const manifestPath = join(externalRoot, "manifest.json");
  const signaturePath = join(externalRoot, "manifest.sig");
  const payload = Buffer.from(`${canonicalJSONString(manifest)}\n`);
  await writeFile(manifestPath, payload);
  await writeFile(signaturePath, `${sign(null, payload, keys.privateKey).toString("base64")}\n`);
  if (process.platform !== "win32") {
    await chmod(artifactPath, 0o600);
    await chmod(manifestPath, 0o600);
    await chmod(signaturePath, 0o600);
  }
  return { repoRoot, manifestPath, signaturePath };
}

async function writeCanonicalJSON(path, value) {
  await writeFile(path, `${canonicalJSONString(value)}\n`);
}

function sha256Canonical(value) {
  return `sha256:${createHash("sha256").update(`${canonicalJSONString(value)}\n`).digest("hex")}`;
}
