import { createHash } from "node:crypto";
import { lstatSync, readFileSync, readdirSync, realpathSync } from "node:fs";
import { join, resolve } from "node:path";

import type { FixedCommand } from "./upload-rc-process.ts";

export const uploadRCSeaweedPatchedImage = "zapna/seaweedfs:4.29-postpolicy-auth-v1";
export const uploadRCSeaweedImageInspectFormat = '{"image_id":{{json .Id}},"architecture":{{json .Architecture}},"os":{{json .Os}},"labels":{{json .Config.Labels}}}';

const sourceCommit = "1355c7a102194d6c461baf090eff50367b575afb";
const sourceTag = "4.29";
const sourceArchiveURL = `https://codeload.github.com/seaweedfs/seaweedfs/tar.gz/${sourceCommit}`;
const sourceArchiveSHA256 = "d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed";
const patchSHA256 = "428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258";
const dockerfileSHA256 = "822d2fcb4557ef47a70e456e27b2f4810295dcf43bb6f24396d15781e1ca0b4f";
const readmeSHA256 = "65223696c4f381a3b54a9930dab53070826725215c8e663ecd7a6984fcddee63";
const builderImage = "golang:1.25.9-bookworm@sha256:1a1408bf8d2d3077f9508880caf0e8bb0fde195fe3c890e7ea480dfb66dc7827";
const runtimeBaseImage = "chrislusf/seaweedfs:4.29@sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e";
const patchDirectoryFiles = ["Dockerfile", "README.md", "postpolicy-prefix-auth.patch", "provenance.json"] as const;
const provenanceKeys = [
  "builder_image", "dockerfile_sha256", "license", "local_image", "patch_file", "patch_sha256",
  "readme_sha256", "runtime_base_image", "schema_version", "source_archive_sha256", "source_archive_url",
  "source_commit", "source_tag",
] as const;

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
  if (JSON.stringify(inventory) !== JSON.stringify([...patchDirectoryFiles].sort())) {
    throw new Error("Seaweed patch inventory is invalid");
  }
  for (const filename of patchDirectoryFiles) {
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
  if (JSON.stringify(Object.keys(provenance).sort()) !== JSON.stringify([...provenanceKeys].sort()) ||
    provenance.schema_version !== "v2-029.seaweed-patch-provenance.v1" ||
    provenance.source_commit !== sourceCommit || provenance.source_tag !== sourceTag ||
    provenance.source_archive_url !== sourceArchiveURL || provenance.source_archive_sha256 !== sourceArchiveSHA256 ||
    provenance.license !== "Apache-2.0" || provenance.builder_image !== builderImage ||
    provenance.runtime_base_image !== runtimeBaseImage || provenance.local_image !== uploadRCSeaweedPatchedImage ||
    provenance.patch_file !== "postpolicy-prefix-auth.patch" || provenance.patch_sha256 !== patchSHA256 ||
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
    license: "Apache-2.0",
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
    "org.opencontainers.image.version": "4.29-postpolicy-auth-v1",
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

export function seaweedPatchImageBinaryHashCommand(environment: NodeJS.ProcessEnv, phaseID: string): FixedCommand {
  return {
    phase_id: phaseID,
    executable: "docker",
    argv: [
      "run", "--rm", "--pull=never", "--network", "none", "--read-only", "--cap-drop", "ALL",
      "--security-opt", "no-new-privileges:true", "--entrypoint", "sha256sum", uploadRCSeaweedPatchedImage, "/usr/bin/weed",
    ],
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

export function verifySeaweedRuntimeComposeOutput(source: string, projectName: string): string {
  if (!/^zapna-v2-029-synthetic-[a-f0-9]{12}$/.test(projectName) || source.length < 2 || source.length > 32 * 1024 ||
    !source.endsWith("\n") || source.endsWith("\n\n") || source.includes("\r")) {
    throw new Error("Seaweed runtime identity output is invalid");
  }
  const value = parseObject(source.slice(0, -1));
  if (value.Project !== projectName || value.Service !== "seaweed" || value.State !== "running" || value.Health !== "healthy" ||
    value.Name !== `${projectName}-seaweed-1` || typeof value.ID !== "string" || !/^[a-f0-9]{12,64}$/.test(value.ID) ||
    typeof value.Image !== "string" || !/^sha256:[a-f0-9]{64}$/.test(value.Image)) {
    throw new Error("Seaweed runtime identity output is invalid");
  }
  return value.Image;
}

export function verifyWeedBinarySHA256Output(source: string): string {
  const match = /^([a-f0-9]{64})  \/usr\/bin\/weed\n$/.exec(source);
  if (match === null) throw new Error("Seaweed binary identity output is invalid");
  return match[1];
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
