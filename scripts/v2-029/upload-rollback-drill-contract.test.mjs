import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");
const compose = readFileSync(join(repoRoot, "infra", "v2-029-upload-evidence", "compose.yaml"), "utf8");
const dockerfile = readFileSync(join(repoRoot, "infra", "v2-029-upload-evidence", "core.Dockerfile"), "utf8");
const runner = readFileSync(join(repoRoot, "infra", "v2-029-upload-evidence", "run-rollback-drill.sh"), "utf8");
const releaseCLI = readFileSync(join(repoRoot, "scripts", "v2-029", "upload-rc-stack.ts"), "utf8");

test("rollback drill is a one-shot verification-profile service bound to external evidence", () => {
  const service = compose.slice(
    compose.indexOf("  upload-rollback-drill:"),
    compose.indexOf("\n  variant-cache:", compose.indexOf("  upload-rollback-drill:")),
  );
  assert.match(service, /profiles: \["verification"\]/);
  assert.match(service, /core:\s*\n\s*condition: service_healthy/);
  assert.doesNotMatch(service, /\$\{ZAPNA_V2_029_(?:ARTIFACT_ROOT_DIRECTORY|STACK_RUN_PROOF_SHA256)/);
  assert.match(service, /read_only: true/);
  assert.match(service, /restart: "no"/);
  assert.doesNotMatch(service, /SYNTHETIC/);
});

test("core image contains the production drill binary and secret-loading runner", () => {
  assert.match(dockerfile, /COPY infra\/v2-029-upload-evidence\/run-rollback-drill\.sh \/usr\/local\/bin\/run-rollback-drill\.sh/);
  assert.match(dockerfile, /go build -o \/usr\/local\/bin\/upload-rollback-drill \.\/cmd\/upload-rollback-drill/);
  assert.match(runner, /load_zapna_database_environment \/run\/secrets\/postgres_app_password/);
  assert.match(runner, /load_zapna_upload_provider_environment \/run\/secrets\/upload_provider_environment/);
  assert.match(runner, /exec \/usr\/local\/bin\/upload-rollback-drill "\$@"/);
});

test("release drill executes the proof-bound binary inside core and exports its bounded report", () => {
  const command = releaseCLI.slice(
    releaseCLI.indexOf('phase_id: "release.rollback_drill"'),
    releaseCLI.indexOf("if (result.exitCode", releaseCLI.indexOf('phase_id: "release.rollback_drill"')),
  );
  assert.match(command, /"exec", containerID, "\/bin\/sh", "\/usr\/local\/bin\/run-rollback-drill\.sh"/);
  assert.doesNotMatch(command, /"run"|"--volume"|upload-rollback-drill",/);
  assert.match(releaseCLI, /argv: \["exec", containerID, "cat", rollbackDrillContainerReportPath\]/);
  assert.doesNotMatch(releaseCLI, /argv: \["cp", `\$\{containerID\}:/);
  assert.match(releaseCLI, /writeFileSync\(target\.path, read\.stdout, \{ encoding: "utf8", flag: "wx", mode: 0o600 \}\)/);
  assert.match(releaseCLI, /const rollbackDrillContainerReportPath = "\/tmp\/rollback-drill-report\.json"/);
  assert.match(releaseCLI, /verifyCurrentStackRunProof\(composePath, environment, authority\.proof\);[\s\S]*readBoundedJSONArtifact/);
});
