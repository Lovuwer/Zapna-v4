import { createHash } from "node:crypto";
import { lstatSync, readFileSync, readdirSync, realpathSync } from "node:fs";
import { join, resolve } from "node:path";

import type { FixedCommand } from "./upload-rc-process.ts";
import {
  uploadRCSeaweedPatchContract,
  uploadRCSeaweedPatchDirectoryFiles,
  uploadRCSeaweedPatchProvenanceKeys,
} from "./upload-rc-seaweed-patch-contract.mjs";

export const uploadRCSeaweedPatchedImage = uploadRCSeaweedPatchContract.localImage;
export const uploadRCSeaweedImageInspectFormat = '{"image_id":{{json .Id}},"architecture":{{json .Architecture}},"os":{{json .Os}},"labels":{{json .Config.Labels}}}';
export const uploadRCSeaweedContainerInspectFormat = '{"container_id":{{json .Id}},"image_id":{{json .Image}}}';

const {
  sourceCommit,
  sourceTag,
  sourceArchiveURL,
  sourceArchiveSHA256,
  patchSHA256,
  dockerfileSHA256,
  readmeSHA256,
  builderImage,
  runtimeBaseImage,
} = uploadRCSeaweedPatchContract;

export type SeaweedPatchProvenance = {
  source_commit: string;
  source_tag: string;
  source_archive_sha256: string;
  license: "Apache-2.0";
  builder_image: string;
  runtime_base_image: string;
  local_image: string;
  patch_sha256: string;
  dockerfile_sha256: string;
};

export type SeaweedPatchEvidence = {
  source_commit: string;
  source_archive_sha256: string;
  patch_sha256: string;
  dockerfile_sha256: string;
  builder_image: string;
  runtime_base_image: string;
  local_image: string;
  rebuilt_image_id: string | null;
  running_image_id: string | null;
  weed_binary_sha256: string | null;
};

export type SeaweedRuntimeProof = {
  container_id: string;
  built_image_id: string;
  running_image_id: string;
  weed_binary_sha256: string;
};

export function verifySeaweedPatchProvenance(repoRoot: string): SeaweedPatchProvenance {
  return verifySeaweedPatchDirectory(resolve(repoRoot, "infra", "v2-029-upload-evidence", "seaweed-patched"));
}

export function verifySeaweedPatchDirectory(directory: string): SeaweedPatchProvenance {
  const root = resolve(directory);
  const stat = lstatSync(root);
  if (stat.isSymbolicLink() || !stat.isDirectory() || realpathSync.native(root) !== root) {
    throw new Error("Seaweed patch directory is invalid");
  }
  const inventory = readdirSync(root).sort();
  if (JSON.stringify(inventory) !== JSON.stringify([...uploadRCSeaweedPatchDirectoryFiles].sort())) {
    throw new Error("Seaweed patch inventory is invalid");
  }
  for (const filename of uploadRCSeaweedPatchDirectoryFiles) {
    const file = lstatSync(join(root, filename));
    if (file.isSymbolicLink() || !file.isFile() || file.size < 2 || file.size > 128 * 1024) {
      throw new Error("Seaweed patch input is invalid");
    }
  }

  const provenanceSource = readFileSync(join(root, "provenance.json"), "utf8");
  const provenance = parseObject(provenanceSource);
  if (provenanceSource !== `${JSON.stringify(provenance, null, 2)}\n`) {
    throw new Error("Seaweed patch provenance encoding is invalid");
  }
  if (JSON.stringify(Object.keys(provenance).sort()) !== JSON.stringify([...uploadRCSeaweedPatchProvenanceKeys].sort()) ||
    provenance.schema_version !== uploadRCSeaweedPatchContract.schemaVersion ||
    provenance.source_commit !== sourceCommit || provenance.source_tag !== sourceTag ||
    provenance.source_archive_url !== sourceArchiveURL || provenance.source_archive_sha256 !== sourceArchiveSHA256 ||
    provenance.license !== uploadRCSeaweedPatchContract.license || provenance.builder_image !== builderImage ||
    provenance.runtime_base_image !== runtimeBaseImage || provenance.local_image !== uploadRCSeaweedPatchedImage ||
    provenance.patch_file !== uploadRCSeaweedPatchContract.patchFile || provenance.patch_sha256 !== patchSHA256 ||
    provenance.dockerfile_sha256 !== dockerfileSHA256 || provenance.readme_sha256 !== readmeSHA256) {
    throw new Error("Seaweed patch provenance is invalid");
  }
  if (fileSHA256(join(root, "postpolicy-prefix-auth.patch")) !== patchSHA256 ||
    fileSHA256(join(root, "Dockerfile")) !== dockerfileSHA256 || fileSHA256(join(root, "README.md")) !== readmeSHA256) {
    throw new Error("Seaweed patch input hash is invalid");
  }

  const patch = readFileSync(join(root, "postpolicy-prefix-auth.patch"), "utf8");
  const additions = patch.split(/\r?\n/).filter((line) => line.startsWith("+") && !line.startsWith("+++ ")).join("\n");
  if (!additions.includes("doesPolicySignatureMatch(formValues, bucket, object)") ||
    !additions.includes("doesPolicySignatureV4Match(formValues http.Header, bucket, object string)") ||
    !additions.includes("doesPolicySignatureV2Match(formValues http.Header, bucket, object string)") ||
    additions.includes('CanDo(s3_constants.ACTION_WRITE, bucket, "")') ||
    (additions.match(/CanDo\(s3_constants\.ACTION_WRITE, bucket, object\)/g) ?? []).length !== 2 ||
    ![
      "allowed raw prefix", "denied sibling prefix", "bad signature", "expanded filename", "bucket-wide compatibility", "SSE-KMS form",
      "TestZapnaPutObjectByVersioningStateDefaultOverwritesCanonicalObject",
      "TestZapnaPutObjectByVersioningStateSuspendedReplacesNullVersion",
      "TestZapnaPutObjectByVersioningStateEnabledReturnsVersion",
    ].every((value) => additions.includes(value)) ||
    (additions.match(/putObjectByVersioningState\(/g) ?? []).length !== 3 ||
    !additions.includes("getVersioningState(bucket)") ||
    !additions.includes("s3_constants.VersioningEnabled") ||
    !additions.includes("s3_constants.VersioningSuspended") ||
    !additions.includes("lifecycleTTLForObjectWrite(bucket, object, fileSize)") ||
    !additions.includes('w.Header().Set("x-amz-version-id", versionId)')) {
    throw new Error("Seaweed patch authorization contract is invalid");
  }

  return {
    source_commit: sourceCommit,
    source_tag: sourceTag,
    source_archive_sha256: sourceArchiveSHA256,
    license: uploadRCSeaweedPatchContract.license,
    builder_image: builderImage,
    runtime_base_image: runtimeBaseImage,
    local_image: uploadRCSeaweedPatchedImage,
    patch_sha256: patchSHA256,
    dockerfile_sha256: dockerfileSHA256,
  };
}

export function expectedSeaweedPatchImageLabels(provenance: SeaweedPatchProvenance): Readonly<Record<string, string>> {
  return {
    "dev.zapna.patch.sha256": provenance.patch_sha256,
    "dev.zapna.source.archive.sha256": provenance.source_archive_sha256,
    "org.opencontainers.image.base.digest": provenance.runtime_base_image.slice(provenance.runtime_base_image.indexOf("@") + 1),
    "org.opencontainers.image.licenses": provenance.license,
    "org.opencontainers.image.revision": provenance.source_commit,
    "org.opencontainers.image.version": uploadRCSeaweedPatchContract.imageVersion,
  };
}

export function verifySeaweedPatchImageInspection(source: string, provenance: SeaweedPatchProvenance): string {
  if (source.length < 2 || source.length > 32 * 1024 || source.includes("\r") || source.trim() !== source) {
    throw new Error("Seaweed patch image inspection is invalid");
  }
  const value = parseObject(source);
  if (JSON.stringify(Object.keys(value).sort()) !== JSON.stringify(["architecture", "image_id", "labels", "os"]) ||
    value.architecture !== "amd64" || value.os !== "linux" || typeof value.image_id !== "string" ||
    !/^sha256:[a-f0-9]{64}$/.test(value.image_id) || value.labels === null || typeof value.labels !== "object" || Array.isArray(value.labels)) {
    throw new Error("Seaweed patch image inspection is invalid");
  }
  const labels = value.labels as Record<string, unknown>;
  for (const [name, expected] of Object.entries(expectedSeaweedPatchImageLabels(provenance))) {
    if (labels[name] !== expected) throw new Error("Seaweed patch image label is invalid");
  }
  return value.image_id;
}

export function seaweedPatchImageInspectCommand(environment: NodeJS.ProcessEnv, phaseID: string): FixedCommand {
  return {
    phase_id: phaseID,
    executable: "docker",
    argv: ["image", "inspect", "--format", uploadRCSeaweedImageInspectFormat, uploadRCSeaweedPatchedImage],
    environment,
  };
}

export function seaweedPatchImageBinaryHashCommand(
  environment: NodeJS.ProcessEnv,
  phaseID: string,
  imageID: string,
): FixedCommand {
  if (!/^sha256:[a-f0-9]{64}$/.test(imageID)) throw new Error("Seaweed patch image identity is invalid");
  return {
    phase_id: phaseID,
    executable: "docker",
    argv: [
      "run", "--rm", "--pull=never", "--network", "none", "--read-only", "--cap-drop", "ALL",
      "--security-opt", "no-new-privileges:true", "--entrypoint", "sha256sum", imageID, "/usr/bin/weed",
    ],
    environment,
  };
}

export function seaweedRuntimeBinaryHashCommand(
  environment: NodeJS.ProcessEnv,
  phaseID: string,
  containerID: string,
): FixedCommand {
  if (!/^[a-f0-9]{64}$/.test(containerID)) throw new Error("Seaweed runtime container identity is invalid");
  return {
    phase_id: phaseID,
    executable: "docker",
    argv: ["exec", containerID, "sha256sum", "/usr/bin/weed"],
    environment,
  };
}

export function seaweedRuntimeImageInspectCommand(
  environment: NodeJS.ProcessEnv,
  phaseID: string,
  containerID: string,
): FixedCommand {
  if (!/^[a-f0-9]{64}$/.test(containerID)) throw new Error("Seaweed runtime container identity is invalid");
  return {
    phase_id: phaseID,
    executable: "docker",
    argv: ["container", "inspect", "--format", uploadRCSeaweedContainerInspectFormat, containerID],
    environment,
  };
}

export function verifySeaweedPatchImageInspectionOutput(source: string, provenance: SeaweedPatchProvenance): string {
  if (!source.endsWith("\n") || source.endsWith("\n\n") || source.includes("\r")) {
    throw new Error("Seaweed patch image inspection output is invalid");
  }
  return verifySeaweedPatchImageInspection(source.slice(0, -1), provenance);
}

export function seaweedPatchEvidence(
  provenance: SeaweedPatchProvenance,
  rebuiltImageID: string | null,
  runningImageID: string | null,
  weedBinarySHA256: string | null,
): SeaweedPatchEvidence {
  if ((rebuiltImageID !== null && !/^sha256:[a-f0-9]{64}$/.test(rebuiltImageID)) ||
    (runningImageID !== null && !/^sha256:[a-f0-9]{64}$/.test(runningImageID)) ||
    (weedBinarySHA256 !== null && !/^[a-f0-9]{64}$/.test(weedBinarySHA256))) {
    throw new Error("Seaweed patch content identity is invalid");
  }
  return {
    source_commit: provenance.source_commit,
    source_archive_sha256: provenance.source_archive_sha256,
    patch_sha256: provenance.patch_sha256,
    dockerfile_sha256: provenance.dockerfile_sha256,
    builder_image: provenance.builder_image,
    runtime_base_image: provenance.runtime_base_image,
    local_image: provenance.local_image,
    rebuilt_image_id: rebuiltImageID,
    running_image_id: runningImageID,
    weed_binary_sha256: weedBinarySHA256,
  };
}

export function verifySeaweedImageIDOutput(source: string): string {
  const canonical = /^sha256:[a-f0-9]{64}\n$/.test(source)
    ? source.slice(0, -1)
    : /^[a-f0-9]{64}\n$/.test(source) ? `sha256:${source.slice(0, -1)}` : undefined;
  if (canonical === undefined) throw new Error("Seaweed image identity output is invalid");
  return canonical;
}

export function verifySeaweedRuntimeComposeOutput(
  source: string,
  expected: { projectName: string; containerName: string },
): string {
  if (!/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(expected.projectName) ||
    !/^[a-z0-9][a-z0-9_.-]{0,127}$/.test(expected.containerName) ||
    source.length < 2 || source.length > 32 * 1024 ||
    !source.endsWith("\n") || source.endsWith("\n\n") || source.includes("\r")) {
    throw new Error("Seaweed runtime identity output is invalid");
  }
  const parsed: unknown = JSON.parse(source.slice(0, -1));
  const value = Array.isArray(parsed) && parsed.length === 1 ? parsed[0] : parsed;
  if (!isObject(value)) throw new Error("Seaweed runtime identity output is invalid");
  if (value.Project !== expected.projectName || value.Service !== "seaweed" || value.State !== "running" || value.Health !== "healthy" ||
    value.Name !== expected.containerName || typeof value.ID !== "string" || !/^[a-f0-9]{64}$/.test(value.ID)) {
    throw new Error("Seaweed runtime identity output is invalid");
  }
  return value.ID;
}

export function verifySeaweedRuntimeImageInspectionOutput(
  source: string,
  expectedContainerID: string,
  expectedImageID?: string,
): string {
  if (!/^[a-f0-9]{64}$/.test(expectedContainerID) ||
    (expectedImageID !== undefined && !/^sha256:[a-f0-9]{64}$/.test(expectedImageID)) ||
    source.length < 2 || source.length > 32 * 1024 || !source.endsWith("\n") || source.endsWith("\n\n") || source.includes("\r")) {
    throw new Error("Seaweed runtime image inspection output is invalid");
  }
  const value = parseObject(source.slice(0, -1));
  if (JSON.stringify(Object.keys(value).sort()) !== JSON.stringify(["container_id", "image_id"]) ||
    value.container_id !== expectedContainerID || typeof value.image_id !== "string" ||
    !/^sha256:[a-f0-9]{64}$/.test(value.image_id) ||
    (expectedImageID !== undefined && value.image_id !== expectedImageID)) {
    throw new Error("Seaweed runtime image inspection output is invalid");
  }
  return value.image_id;
}

export function verifyWeedBinarySHA256Output(source: string): string {
  const match = /^([a-f0-9]{64})  \/usr\/bin\/weed\n$/.exec(source);
  if (match === null) throw new Error("Seaweed binary identity output is invalid");
  return match[1];
}

export function requireSeaweedRuntimeProof(value: unknown): SeaweedRuntimeProof {
  if (!isObject(value) || JSON.stringify(Object.keys(value).sort()) !== JSON.stringify([
    "built_image_id", "container_id", "running_image_id", "weed_binary_sha256",
  ]) || typeof value.container_id !== "string" || !/^[a-f0-9]{64}$/.test(value.container_id) ||
    typeof value.built_image_id !== "string" || !/^sha256:[a-f0-9]{64}$/.test(value.built_image_id) ||
    typeof value.running_image_id !== "string" || !/^sha256:[a-f0-9]{64}$/.test(value.running_image_id) ||
    typeof value.weed_binary_sha256 !== "string" || !/^[a-f0-9]{64}$/.test(value.weed_binary_sha256)) {
    throw new Error("Seaweed runtime proof is invalid");
  }
  return value as SeaweedRuntimeProof;
}

export function requireExactSeaweedComposeImageID(source: string, expectedImageID: string): string {
  if (!/^sha256:[a-f0-9]{64}$/.test(expectedImageID) ||
    (source !== `${expectedImageID}\n` && source !== `${expectedImageID.slice("sha256:".length)}\n`)) {
    throw new Error("Seaweed Compose image identity is invalid");
  }
  return expectedImageID;
}

function fileSHA256(path: string): string {
  return createHash("sha256").update(readFileSync(path)).digest("hex");
}

function parseObject(source: string): Record<string, unknown> {
  const parsed: unknown = JSON.parse(source);
  if (parsed === null || typeof parsed !== "object" || Array.isArray(parsed)) throw new Error("Seaweed patch provenance is invalid");
  return parsed as Record<string, unknown>;
}

function isObject(value: unknown): value is Record<string, unknown> {
  return value !== null && typeof value === "object" && !Array.isArray(value);
}
