export const uploadRCSeaweedPatchContract = Object.freeze({
  schemaVersion: "v2-029.seaweed-patch-provenance.v1",
  sourceCommit: "1355c7a102194d6c461baf090eff50367b575afb",
  sourceTag: "4.29",
  sourceArchiveURL: "https://codeload.github.com/seaweedfs/seaweedfs/tar.gz/1355c7a102194d6c461baf090eff50367b575afb",
  sourceArchiveSHA256: "d4ec97a7eda952296913fbfdcb3aefc62546fb80da7ad06f8e0c85f59474c6ed",
  license: "Apache-2.0",
  builderImage: "golang:1.25.9-bookworm@sha256:1a1408bf8d2d3077f9508880caf0e8bb0fde195fe3c890e7ea480dfb66dc7827",
  runtimeBaseImage: "chrislusf/seaweedfs:4.29@sha256:f16591b02e7a1d79dca57801405eec2c784711436edf65c0aa6394ef52800a3e",
  localImage: "zapna/seaweedfs:4.29-postpolicy-auth-v1",
  imageVersion: "4.29-postpolicy-auth-v1",
  patchFile: "postpolicy-prefix-auth.patch",
  patchSHA256: "428972ea2b2529a659e0e74f3ddbafa691b3b1e717873d0fff0bf06e0a5fd258",
  dockerfileSHA256: "822d2fcb4557ef47a70e456e27b2f4810295dcf43bb6f24396d15781e1ca0b4f",
  readmeSHA256: "65223696c4f381a3b54a9930dab53070826725215c8e663ecd7a6984fcddee63",
});

export const uploadRCSeaweedPatchDirectoryFiles = Object.freeze([
  "Dockerfile",
  "README.md",
  "postpolicy-prefix-auth.patch",
  "provenance.json",
]);

export const uploadRCSeaweedPatchProvenanceKeys = Object.freeze([
  "builder_image",
  "dockerfile_sha256",
  "license",
  "local_image",
  "patch_file",
  "patch_sha256",
  "readme_sha256",
  "runtime_base_image",
  "schema_version",
  "source_archive_sha256",
  "source_archive_url",
  "source_commit",
  "source_tag",
]);
