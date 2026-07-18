import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const patchRoot = join(repoRoot, "infra/v2-029-upload-evidence/seaweed-patched");

test("Seaweed patch provenance binds the exact source, patch, Dockerfile, runtime and builder", async () => {
  const module = await import("./upload-rc-seaweed-patch.ts");
  const verified = module.verifySeaweedPatchProvenance(repoRoot);
  assert.deepEqual(Object.keys(verified).sort(), [
    "builder_image", "dockerfile_sha256", "license", "local_image", "patch_sha256",
    "runtime_base_image", "source_archive_sha256", "source_commit", "source_tag",
  ]);
  assert.equal(verified.source_commit, "1355c7a102194d6c461baf090eff50367b575afb");
  assert.equal(verified.source_tag, "4.29");
  assert.equal(verified.source_archive_sha256, "d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed");
  assert.equal(verified.license, "Apache-2.0");
  assert.match(verified.builder_image, /@sha256:[a-f0-9]{64}$/);
  assert.match(verified.runtime_base_image, /chrislusf\/seaweedfs:4\.29@sha256:[a-f0-9]{64}$/);
  assert.equal(verified.local_image, "zapna/seaweedfs:4.29-postpolicy-auth-v1");
  assert.match(verified.patch_sha256, /^[a-f0-9]{64}$/);
  assert.match(verified.dockerfile_sha256, /^[a-f0-9]{64}$/);
});

test("Seaweed patch provenance rejects any mutable build input", async () => {
  const module = await import("./upload-rc-seaweed-patch.ts");
  for (const filename of ["Dockerfile", "postpolicy-prefix-auth.patch", "provenance.json"]) {
    const root = mkdtempSync(join(tmpdir(), "v2-029-seaweed-patch-"));
    try {
      cpSync(patchRoot, root, { recursive: true });
      const path = join(root, filename);
      writeFileSync(path, `${readFileSync(path, "utf8")}\n`);
      assert.throws(() => module.verifySeaweedPatchDirectory(root));
    } finally {
      rmSync(root, { recursive: true, force: true });
    }
  }
});

test("Seaweed patch provenance rejects coordinated authority drift", async () => {
  const module = await import("./upload-rc-seaweed-patch.ts");
  const root = mkdtempSync(join(tmpdir(), "v2-029-seaweed-patch-drift-"));
  try {
    cpSync(patchRoot, root, { recursive: true });
    const provenancePath = join(root, "provenance.json");
    const patchPath = join(root, "postpolicy-prefix-auth.patch");
    const dockerfilePath = join(root, "Dockerfile");
    const provenance = JSON.parse(readFileSync(provenancePath, "utf8"));
    const replacementCommit = "f".repeat(40);
    const replacementArchiveSHA256 = "e".repeat(64);
    const replacementBuilder = `golang:1.25.9-bookworm@sha256:${"d".repeat(64)}`;
    const replacementRuntime = `chrislusf/seaweedfs:4.29@sha256:${"c".repeat(64)}`;
    const coordinatedPatch = `${readFileSync(patchPath, "utf8")}\n# coordinated authority drift\n`;
    const coordinatedPatchSHA256 = createHash("sha256").update(coordinatedPatch).digest("hex");
    const coordinatedDockerfile = readFileSync(dockerfilePath, "utf8")
      .replaceAll(provenance.source_commit, replacementCommit)
      .replaceAll(provenance.source_archive_sha256, replacementArchiveSHA256)
      .replaceAll(provenance.patch_sha256, coordinatedPatchSHA256)
      .replaceAll(provenance.builder_image, replacementBuilder)
      .replaceAll(provenance.runtime_base_image, replacementRuntime);
    Object.assign(provenance, {
      source_commit: replacementCommit,
      source_archive_url: `https://codeload.github.com/seaweedfs/seaweedfs/tar.gz/${replacementCommit}`,
      source_archive_sha256: replacementArchiveSHA256,
      builder_image: replacementBuilder,
      runtime_base_image: replacementRuntime,
      patch_sha256: coordinatedPatchSHA256,
      dockerfile_sha256: createHash("sha256").update(coordinatedDockerfile).digest("hex"),
    });
    writeFileSync(patchPath, coordinatedPatch);
    writeFileSync(dockerfilePath, coordinatedDockerfile);
    writeFileSync(provenancePath, `${JSON.stringify(provenance, null, 2)}\n`);

    assert.throws(() => module.verifySeaweedPatchDirectory(root), /provenance is invalid/);
  } finally {
    rmSync(root, { recursive: true, force: true });
  }
});

test("Seaweed patch is key-aware for V4 and V2 without broad bucket authorization", () => {
  const source = readFileSync(join(patchRoot, "postpolicy-prefix-auth.patch"), "utf8");
  const additions = source.split(/\r?\n/).filter((line) => line.startsWith("+") && !line.startsWith("+++ ")).join("\n");
  assert.match(additions, /doesPolicySignatureMatch\(formValues, bucket, object\)/);
  assert.match(additions, /doesPolicySignatureV4Match\(formValues http\.Header, bucket, object string\)/);
  assert.match(additions, /doesPolicySignatureV2Match\(formValues http\.Header, bucket, object string\)/);
  assert.equal(additions.includes("CanDo(s3_constants.ACTION_WRITE, bucket, \"\")"), false);
  assert.ok((additions.match(/CanDo\(s3_constants\.ACTION_WRITE, bucket, object\)/g) ?? []).length >= 2);
  for (const behavior of ["allowed raw prefix", "denied sibling prefix", "bad signature", "expanded filename", "bucket-wide compatibility", "SSE-KMS form"]) {
    assert.ok(additions.includes(behavior), behavior);
  }
});

test("Seaweed POST policy writes reuse the PUT versioning state machine", () => {
  const source = readFileSync(join(patchRoot, "postpolicy-prefix-auth.patch"), "utf8");
  const additions = source.split(/\r?\n/).filter((line) => line.startsWith("+") && !line.startsWith("+++ ")).join("\n");
  assert.match(additions, /putObjectByVersioningState/);
  assert.match(additions, /getVersioningState\(bucket\)/);
  assert.match(additions, /s3_constants\.VersioningEnabled/);
  assert.match(additions, /s3_constants\.VersioningSuspended/);
  assert.match(additions, /w\.Header\(\)\.Set\("x-amz-version-id", versionId\)/);
});

test("Seaweed patch image inspection binds labels, platform and immutable image ID", async () => {
  const module = await import("./upload-rc-seaweed-patch.ts");
  const provenance = module.verifySeaweedPatchProvenance(repoRoot);
  const labels = module.expectedSeaweedPatchImageLabels(provenance);
  const imageID = `sha256:${"b".repeat(64)}`;
  const source = JSON.stringify({ image_id: imageID, architecture: "amd64", os: "linux", labels: { author: "upstream", ...labels } });
  assert.equal(module.verifySeaweedPatchImageInspection(source, provenance), imageID);
  assert.equal(module.requireExactSeaweedComposeImageID(`${imageID}\n`, imageID), imageID);
  assert.equal(module.requireExactSeaweedComposeImageID(`${imageID.slice("sha256:".length)}\n`, imageID), imageID);
  assert.equal(module.verifySeaweedImageIDOutput(`${imageID}\n`), imageID);
  assert.equal(module.verifySeaweedImageIDOutput(`${imageID.slice("sha256:".length)}\n`), imageID);
  const project = "zapna-v2-029-synthetic-aaaaaaaaaaaa";
  const containerID = "b".repeat(64);
  const containerName = `${project}-seaweed-1`;
  const runtimeRecord = {
    ID: containerID, Project: project, Service: "seaweed", State: "running", Health: "healthy", Name: containerName,
  };
  assert.equal(module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify(runtimeRecord)}\n`, {
    projectName: project, containerName,
  }), containerID);
  assert.equal(module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify([runtimeRecord])}\n`, {
    projectName: project, containerName,
  }), containerID);
  assert.deepEqual(module.seaweedRuntimeImageInspectCommand({}, "synthetic.seaweed_runtime_image_verified", containerID), {
    phase_id: "synthetic.seaweed_runtime_image_verified",
    executable: "docker",
    argv: ["container", "inspect", "--format", module.uploadRCSeaweedContainerInspectFormat, containerID],
    environment: {},
  });
  assert.equal(module.verifySeaweedRuntimeImageInspectionOutput(`${JSON.stringify({
    container_id: containerID, image_id: imageID,
  })}\n`, containerID, imageID), imageID);
  assert.deepEqual(module.requireSeaweedRuntimeProof({
    container_id: containerID,
    built_image_id: imageID,
    running_image_id: `sha256:${"c".repeat(64)}`,
    weed_binary_sha256: "d".repeat(64),
  }), {
    container_id: containerID,
    built_image_id: imageID,
    running_image_id: `sha256:${"c".repeat(64)}`,
    weed_binary_sha256: "d".repeat(64),
  });
  assert.deepEqual(module.seaweedRuntimeBinaryHashCommand({}, "synthetic.seaweed_runtime_binary_verified", containerID), {
    phase_id: "synthetic.seaweed_runtime_binary_verified",
    executable: "docker",
    argv: ["exec", containerID, "sha256sum", "/usr/bin/weed"],
    environment: {},
  });
  assert.equal(module.verifyWeedBinarySHA256Output(`${"d".repeat(64)}  /usr/bin/weed\n`), "d".repeat(64));
  assert.throws(() => module.verifySeaweedPatchImageInspection(source.replace(provenance.patch_sha256, "0".repeat(64)), provenance));
  assert.throws(() => module.verifySeaweedPatchImageInspection(source.replace('"amd64"', '"arm64"'), provenance));
  assert.throws(() => module.requireExactSeaweedComposeImageID(`sha256:${"c".repeat(64)}\n`, imageID));
  assert.throws(() => module.requireExactSeaweedComposeImageID(`${imageID}\n${imageID}\n`, imageID));
  assert.throws(() => module.verifyWeedBinarySHA256Output(`${"d".repeat(64)} /usr/bin/weed\n`));
  assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify({ ID: containerID })}\n`, { projectName: project, containerName }));
  assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify({
    ID: containerID, Project: project, Service: "seaweed", State: "running", Health: "healthy", Name: `${project}-seaweed-2`,
  })}\n`, { projectName: project, containerName }));
  assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify(runtimeRecord)}\n${JSON.stringify(runtimeRecord)}\n`, {
    projectName: project, containerName,
  }));
  assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify([runtimeRecord, runtimeRecord])}\n`, {
    projectName: project, containerName,
  }));
  assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify({ ...runtimeRecord, ID: containerID.slice(0, 12) })}\n`, {
    projectName: project, containerName,
  }));
  for (const [field, value] of [
    ["Project", "wrong-project"], ["Service", "wrong-service"], ["State", "exited"], ["Health", "unhealthy"], ["Name", `${project}-seaweed-2`],
  ]) {
    assert.throws(() => module.verifySeaweedRuntimeComposeOutput(`${JSON.stringify({ ...runtimeRecord, [field]: value })}\n`, {
      projectName: project, containerName,
    }), field);
  }
  assert.throws(() => module.verifySeaweedRuntimeImageInspectionOutput(`${JSON.stringify({
    container_id: "c".repeat(64), image_id: imageID,
  })}\n`, containerID, imageID));
  assert.throws(() => module.verifySeaweedRuntimeImageInspectionOutput(`${JSON.stringify({
    container_id: containerID, image_id: `sha256:${"c".repeat(64)}`,
  })}\n`, containerID, imageID));
  assert.throws(() => module.seaweedRuntimeBinaryHashCommand({}, "phase", "b".repeat(12)));
});

test("trusted build binary proof runs the inspected immutable image ID", async () => {
  const module = await import("./upload-rc-seaweed-patch.ts");
  const imageID = `sha256:${"b".repeat(64)}`;
  const command = module.seaweedPatchImageBinaryHashCommand({}, "synthetic.seaweed_built_binary_verified", imageID);
  assert.equal(command.argv.at(-2), imageID);
  assert.equal(command.argv.includes(module.uploadRCSeaweedPatchedImage), false);
  assert.throws(() => module.seaweedPatchImageBinaryHashCommand({}, "phase", module.uploadRCSeaweedPatchedImage));
});
