import assert from "node:assert/strict";
import { X509Certificate, createHash, createPrivateKey } from "node:crypto";
import { chmodSync, cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, isAbsolute, join, relative, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { parse as parseYAML, stringify as stringifyYAML } from "yaml";

const repoRoot = resolve(import.meta.dirname, "..", "..");
const cli = resolve(import.meta.dirname, "upload-rc-stack.ts");
const compose = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.yaml");
const testCompose = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.test.yaml");

const generatedFixtureFiles = [
  "core_internal_tls_cert.pem",
  "core_internal_tls_key.pem",
  "internal_ca_cert.pem",
  "nginx_origin_client_tls_cert.pem",
  "nginx_origin_client_tls_key.pem",
  "nginx_public_tls_cert.pem",
  "nginx_public_tls_key.pem",
  "openbao_tls_cert.pem",
  "openbao_tls_key.pem",
  "postgres_app_password",
  "postgres_password",
  "seaweed_tls_cert.pem",
  "seaweed_tls_key.pem",
  "storage_ingress_tls_cert.pem",
  "storage_ingress_tls_key.pem",
  "synthetic-fixture.json",
  "synthetic-openbao-bootstrap.json",
  "upload_provider_environment",
  "upload_s3_credentials",
  "upload_storage_ref_keyring.json",
  "upload_variant_origin_token",
];

function runCLI(args) {
  return spawnSync(process.execPath, ["--experimental-strip-types", cli, ...args], {
    cwd: repoRoot,
    encoding: "utf8",
    env: { ...process.env, NODE_NO_WARNINGS: "1" },
    shell: false,
  });
}

function seaweedInspectionFixture(seaweedPatch) {
  const provenance = seaweedPatch.verifySeaweedPatchProvenance(repoRoot);
  const imageID = `sha256:${"b".repeat(64)}`;
  return {
    imageID,
    inspection: {
      image_id: imageID,
      architecture: "amd64",
      os: "linux",
      labels: seaweedPatch.expectedSeaweedPatchImageLabels(provenance),
    },
  };
}

const driftedOverrideMutations = {
  port: '    ports: ["8333:8333"]',
  privilege: "    privileged: true",
  image: "    image: caddy:latest",
  command: '    command: ["sh", "-c", "echo drift"]',
  network: "    network_mode: host",
};

function writeDriftedTestOverride(path, mutation = "privilege") {
  const model = parseYAML(readFileSync(testCompose, "utf8"));
  const drift = parseYAML(`services:\n  storage-ingress:\n${driftedOverrideMutations[mutation]}\n`);
  model.services["storage-ingress"] = drift.services["storage-ingress"];
  writeFileSync(path, stringifyYAML(model));
}

test("compose.test.yaml is an additive secret-source override accepted by the structured gate", () => {
  const baseModel = parseYAML(readFileSync(compose, "utf8"));
  const overrideModel = parseYAML(readFileSync(testCompose, "utf8"));
  assert.equal(baseModel.services.core.environment.ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME, undefined);
  assert.deepEqual(overrideModel.services, {
    core: { environment: { ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME: "true" } },
  });
  const result = runCLI([
    "verify-compose",
    "--compose", compose,
    "--test-compose", testCompose,
    "--allow-unresolved-deployment-secret-paths",
    "--report", "json",
  ]);
  assert.equal(result.status, 0, result.stdout || result.stderr);
  const report = JSON.parse(result.stdout);
  assert.equal(report.ok, true);
  assert.equal(report.checks.find((check) => check.rule_id === "test_override.additive_only")?.ok, true);
  assert.equal(report.checks.find((check) => check.rule_id === "test_override.synthetic_secret_root_only")?.ok, true);
});

test("frozen synthetic topology binds every named resource to the path-derived synthetic project", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-resource-isolation-red-"));
  const secretsRoot = join(parent, "secrets");
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const marker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
  const expectedProject = `zapna-v2-029-synthetic-${createHash("sha256").update(resolve(secretsRoot)).digest("hex").slice(0, 12)}`;
  try {
    const rendered = composePolicy.renderSyntheticComposeOverride(compose, testCompose, secretsRoot);
    assert.equal(rendered.ok, true);
    assert.equal(rendered.checks.find((check) => check.rule_id === "test_override.synthetic_project_bound")?.ok, true);
    const authority = composeAuthority.freezeSyntheticComposeAuthority(secretsRoot, marker.synthetic_instance_id, rendered, repoRoot);
    composeAuthority.validateSyntheticComposeAuthority(secretsRoot, marker.synthetic_instance_id, repoRoot);

    for (const path of [authority.basePath, authority.mergedPath]) {
      const model = JSON.parse(readFileSync(path, "utf8"));
      assert.equal(model.name, expectedProject);
      for (const collectionName of ["networks", "volumes", "secrets"]) {
        for (const [logicalName, resource] of Object.entries(model[collectionName])) {
          assert.equal(resource.name, `${expectedProject}_${logicalName}`, `${collectionName}.${logicalName}`);
        }
      }
      assert.equal(JSON.stringify(model).includes("zapna-v2-029-upload-release-candidate_"), false);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("cache verification loads only the validated frozen synthetic runtime authority", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const stack = await import("./upload-rc-stack.ts");
  assert.equal(typeof stack.loadCacheVerificationRuntime, "function");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-cache-runtime-authority-red-"));
  const template = join(parent, "template");
  try {
    synthetic.generateSyntheticFixtureRoot(template, repoRoot);
    writeFileSync(join(template, "openbao_transit_token"), "SYNTHETIC_cache_runtime_authority_token\n", { mode: 0o600 });
    const marker = JSON.parse(readFileSync(join(template, "synthetic-fixture.json"), "utf8"));
    const authority = composeAuthority.freezeSyntheticComposeAuthority(
      template,
      marker.synthetic_instance_id,
      composePolicy.renderSyntheticComposeOverride(compose, testCompose, template),
      repoRoot,
    );
    const options = {
      composePath: compose,
      testComposePath: testCompose,
      secretsRoot: template,
      reportFile: join(parent, "cache-verification.json"),
      requireHitAuthorization: true,
    };
    const runtime = stack.loadCacheVerificationRuntime(options, repoRoot);
    assert.deepEqual(runtime.composePaths, [authority.mergedPath]);
    assert.equal(runtime.projectName, `zapna-v2-029-synthetic-${createHash("sha256").update(resolve(template)).digest("hex").slice(0, 12)}`);
    assert.deepEqual(runtime.composeProfiles, ["synthetic-test"]);
    assert.equal(runtime.composeEnvironment.ZAPNA_V2_029_TEST_SECRETS_ROOT, resolve(template));

    const missing = join(parent, "missing");
    cpSync(template, missing, { recursive: true });
    for (const filename of ["synthetic-compose-base.snapshot.json", "synthetic-compose-merged.snapshot.json", "synthetic-compose-authority.json"]) rmSync(join(missing, filename));
    assert.throws(() => stack.loadCacheVerificationRuntime({ ...options, secretsRoot: missing }, repoRoot));

    const tampered = join(parent, "tampered");
    cpSync(template, tampered, { recursive: true });
    rewritePrivateAuthority(join(tampered, "synthetic-compose-merged.snapshot.json"), `${readFileSync(join(tampered, "synthetic-compose-merged.snapshot.json"), "utf8")} `);
    assert.throws(() => stack.loadCacheVerificationRuntime({ ...options, secretsRoot: tampered }, repoRoot));

    const mismatched = join(parent, "mismatched");
    cpSync(template, mismatched, { recursive: true });
    writeFileSync(join(mismatched, "synthetic-fixture.json"), `${JSON.stringify({
      schema_version: "v2-029.synthetic-fixture.v1",
      synthetic: true,
      synthetic_instance_id: `syn-${"f".repeat(32)}`,
    })}\n`);
    assert.throws(() => stack.loadCacheVerificationRuntime({ ...options, secretsRoot: mismatched }, repoRoot));
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up rejects port, privilege, image, command, and network override drift before the lifecycle Docker runner", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-drifted-test-up-red-"));
  let dockerRunnerCalls = 0;
  try {
    for (const mutation of Object.keys(driftedOverrideMutations)) {
      const secretsRoot = join(parent, `secrets-${mutation}`);
      const artifactRoot = join(parent, `artifacts-${mutation}`);
      const driftedTestCompose = join(parent, `compose.${mutation}.test.yaml`);
      mkdirSync(artifactRoot, { mode: 0o700 });
      synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
      writeDriftedTestOverride(driftedTestCompose, mutation);
      const reportPath = join(artifactRoot, "rc-stack-report.json");
      const report = synthetic.executeSyntheticTestUp({
        composePath: compose,
        composePaths: [compose, driftedTestCompose],
        secretsRoot,
        reportFile: reportPath,
        repoRoot,
      }, {
        run() {
          dockerRunnerCalls += 1;
          return { exitCode: 0, stdout: "" };
        },
      });
      assert.equal(report.ok, false, mutation);
      assert.deepEqual(report.failed_phase_ids, ["synthetic.test_override_verified"], mutation);
      assert.equal(existsSync(secretsRoot), true, mutation);
      const retained = readFileSync(reportPath, "utf8");
      assert.equal(retained.includes(parent), false, mutation);
      assert.equal(retained.includes(driftedOverrideMutations[mutation].trim()), false, mutation);
    }
    assert.equal(dockerRunnerCalls, 0);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up applies the full shared Compose policy to unsafe base topology before the lifecycle runner", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-base-policy-red-"));
  const baseSource = readFileSync(compose, "utf8");
  const mutations = {
    "published-admin-port": { rule: "base.service.admin_ports_private", apply: (model) => { model.services.openbao.ports = ["8200:8200"]; } },
    "unpinned-image": { rule: "base.image.digest_pinned", apply: (model) => { model.services.openbao.image = "quay.io/openbao/openbao:latest"; } },
    "host-network": { rule: "base.service.host_network_forbidden", apply: (model) => { delete model.services.seaweed.networks; model.services.seaweed.network_mode = "host"; } },
    privileged: { rule: "base.service.privileged_forbidden", apply: (model) => { model.services.seaweed.privileged = true; } },
    capability: { rule: "base.service.cap_add_forbidden", apply: (model) => { model.services.openbao.cap_add = ["IPC_LOCK"]; } },
    "literal-secret-environment": { rule: "base.secret.literal_environment_forbidden", apply: (model) => { model.services["core-test"].environment.AWS_SECRET_ACCESS_KEY = "SYNTHETIC_POLICY_SENTINEL"; } },
    "missing-healthcheck": { rule: "base.service.healthcheck_required", apply: (model) => { delete model.services.clamd.healthcheck; } },
    "missing-resource-limit": { rule: "base.service.resource_limits_required", apply: (model) => { delete model.services.postgres.deploy.resources.limits.memory; } },
    "forbidden-network-member": { rule: "base.network.kms_membership", apply: (model) => { model.services["core-test"].networks.push("kms"); } },
    "alternate-command": { apply: (model) => { model.services["storage-ingress"].command = ["sh", "-c", "echo drift"]; } },
    "alternate-bind-mount": { apply: (model) => { model.services.openbao.volumes.push("./compose.yaml:/tmp/alternate-compose:ro"); } },
  };
  let lifecycleDockerCalls = 0;
  const temporaryBasePaths = [];
  try {
    for (const [name, mutation] of Object.entries(mutations)) {
      const basePath = join(dirname(compose), `.compose.base-policy-${process.pid}-${Date.now()}-${name}.yaml`);
      temporaryBasePaths.push(basePath);
      const model = parseYAML(baseSource);
      mutation.apply(model);
      writeFileSync(basePath, stringifyYAML(model));
      const secretsRoot = join(parent, `secrets-${name}`);
      const artifactRoot = join(parent, `artifacts-${name}`);
      mkdirSync(artifactRoot, { mode: 0o700 });
      synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
      if (mutation.rule !== undefined) {
        const policyReport = composePolicy.renderSyntheticComposeOverride(basePath, testCompose, secretsRoot);
        assert.equal(policyReport.ok, false, name);
        assert.ok(policyReport.failed_rule_ids.includes(mutation.rule), name);
      }
      const report = synthetic.executeSyntheticTestUp({
        composePath: basePath,
        composePaths: [basePath, testCompose],
        secretsRoot,
        reportFile: join(artifactRoot, "rc-stack-report.json"),
        repoRoot,
      }, {
        run() {
          lifecycleDockerCalls += 1;
          return { exitCode: 17, stdout: "" };
        },
      });
      assert.equal(report.ok, false, name);
      assert.deepEqual(report.failed_phase_ids, ["synthetic.test_override_verified"], name);
      assert.equal(existsSync(join(secretsRoot, "synthetic-compose-authority.json")), false, name);
    }
    assert.equal(lifecycleDockerCalls, 0);
  } finally {
    for (const path of temporaryBasePaths) rmSync(path, { force: true });
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up and rollback execute the frozen verified topology after the caller override mutates", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-check-use-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const mutableTestCompose = join(parent, "compose.test.yaml");
  mkdirSync(artifactRoot, { mode: 0o700 });
  cpSync(testCompose, mutableTestCompose);
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const executedAuthorities = [];
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, mutableTestCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "rc-stack-report.json"),
      repoRoot,
    }, {
      verifyComposeOverride(basePath, overridePath, root) {
        const verified = composePolicy.renderSyntheticComposeOverride(basePath, overridePath, root);
        writeDriftedTestOverride(overridePath, "privilege");
        return verified;
      },
      run(command) {
        const composeFiles = [];
        for (let index = 0; index < command.argv.length; index += 1) {
          if (command.argv[index] === "-f") composeFiles.push(command.argv[index + 1]);
        }
        executedAuthorities.push({
          phaseID: command.phase_id,
          argv: command.argv,
          composeFiles,
          sources: composeFiles.map((path) => readFileSync(path, "utf8")),
        });
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        return { exitCode: command.phase_id === "synthetic.openbao_started" ? 17 : 0, stdout: "" };
      },
    });

    assert.equal(report.ok, false);
    assert.deepEqual(report.failed_phase_ids, ["synthetic.openbao_started"]);
    assert.deepEqual(executedAuthorities.map(({ phaseID }) => phaseID), [
      "synthetic.seaweed_patch_built",
      "synthetic.seaweed_patch_image_verified",
      "synthetic.openbao_started",
      "synthetic.rollback_stack_stopped",
    ]);
    for (const authority of executedAuthorities) {
      if (authority.phaseID === "synthetic.seaweed_patch_image_verified") {
        assert.equal(authority.composeFiles.length, 0);
        continue;
      }
      assert.equal(authority.composeFiles.length, 1, authority.phaseID);
      assert.equal(authority.argv.includes(compose), false, authority.phaseID);
      assert.equal(authority.argv.includes(mutableTestCompose), false, authority.phaseID);
      const relativeSnapshot = relative(resolve(secretsRoot), resolve(authority.composeFiles[0]));
      assert.equal(relativeSnapshot.startsWith("..") || isAbsolute(relativeSnapshot), false, authority.phaseID);
      assert.equal(authority.sources[0].includes('"privileged":true'), false, authority.phaseID);
    }
    assert.equal(existsSync(secretsRoot), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-down uses only the base Compose topology when the override has drifted", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-drifted-test-down-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const driftedTestCompose = join(parent, "compose.test.yaml");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const marker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
  const renderedAuthority = composePolicy.renderSyntheticComposeOverride(compose, testCompose, secretsRoot);
  composeAuthority.freezeSyntheticComposeAuthority(
    secretsRoot,
    marker.synthetic_instance_id,
    renderedAuthority,
    repoRoot,
  );
  assert.throws(() => composeAuthority.freezeSyntheticComposeAuthority(secretsRoot, marker.synthetic_instance_id, renderedAuthority, repoRoot));
  writeDriftedTestOverride(driftedTestCompose);
  const calls = [];
  try {
    const report = synthetic.executeSyntheticTestDown({
      composePath: compose,
      composePaths: [compose, driftedTestCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "rc-stack-cleanup.json"),
      repoRoot,
    }, {
      run(command) {
        calls.push(command);
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, true);
    assert.equal(calls.length, 1);
    assert.equal(calls[0].argv.includes(compose), false);
    assert.equal(calls[0].argv.includes(driftedTestCompose), false);
    const composeFileIndex = calls[0].argv.indexOf("-f");
    assert.notEqual(composeFileIndex, -1);
    assert.equal(calls[0].argv[composeFileIndex + 1], join(secretsRoot, "synthetic-compose-base.snapshot.json"));
    assert.equal(existsSync(secretsRoot), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-down rejects a tampered frozen Compose authority without invoking Docker or deleting retry evidence", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-tampered-authority-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const marker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
  composeAuthority.freezeSyntheticComposeAuthority(
    secretsRoot,
    marker.synthetic_instance_id,
    composePolicy.renderSyntheticComposeOverride(compose, testCompose, secretsRoot),
    repoRoot,
  );
  const baseSnapshot = join(secretsRoot, "synthetic-compose-base.snapshot.json");
  chmodSync(baseSnapshot, 0o600);
  writeFileSync(baseSnapshot, `${readFileSync(baseSnapshot, "utf8")} `);
  chmodSync(baseSnapshot, 0o400);
  let dockerRunnerCalls = 0;
  try {
    const report = synthetic.executeSyntheticTestDown({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "rc-stack-cleanup.json"),
      repoRoot,
    }, {
      run() {
        dockerRunnerCalls += 1;
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, false);
    assert.deepEqual(report.failed_phase_ids, ["synthetic.cleanup_authority_verified"]);
    assert.equal(report.synthetic_instance_id, marker.synthetic_instance_id);
    assert.equal(dockerRunnerCalls, 0);
    assert.equal(existsSync(secretsRoot), true);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-down rejects self-consistent forged cleanup authorities before Docker and retains investigation evidence", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-forged-cleanup-authority-red-"));
  const forgeries = {
    "production-resource-name": (base, merged) => {
      base.networks.data.name = "zapna-v2-029-upload-release-candidate_data";
      merged.networks.data.name = "zapna-v2-029-upload-release-candidate_data";
    },
    "external-resource": (base, merged) => {
      base.volumes["postgres-data"].external = true;
      merged.volumes["postgres-data"].external = true;
    },
    "cleanup-lifecycle-hook": (base, merged) => {
      base.services.postgres.pre_stop = [{ command: ["sh", "-c", "echo forged"] }];
      merged.services.postgres.pre_stop = [{ command: ["sh", "-c", "echo forged"] }];
    },
    "checkout-external-bind": (base, merged) => {
      base.services.openbao.volumes[0].source = join(parent, "forged-openbao-config");
      merged.services.openbao.volumes[0].source = join(parent, "forged-openbao-config");
    },
    "writable-bind": (base, merged) => {
      base.services.openbao.volumes[0].read_only = false;
      merged.services.openbao.volumes[0].read_only = false;
    },
    "malformed-command": (base, merged) => {
      base.services.openbao.command = "sh -c echo-forged";
      merged.services.openbao.command = "sh -c echo-forged";
    },
  };
  let dockerRunnerCalls = 0;
  try {
    for (const [name, forge] of Object.entries(forgeries)) {
      const secretsRoot = join(parent, `secrets-${name}`);
      const artifactRoot = join(parent, `artifacts-${name}`);
      mkdirSync(artifactRoot, { mode: 0o700 });
      synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
      const marker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
      const rendered = composePolicy.renderSyntheticComposeOverride(compose, testCompose, secretsRoot);
      const authority = composeAuthority.freezeSyntheticComposeAuthority(secretsRoot, marker.synthetic_instance_id, rendered, repoRoot);
      const base = JSON.parse(readFileSync(authority.basePath, "utf8"));
      const merged = JSON.parse(readFileSync(authority.mergedPath, "utf8"));
      forge(base, merged);
      const baseSource = `${JSON.stringify(base)}\n`;
      const mergedSource = `${JSON.stringify(merged)}\n`;
      rewritePrivateAuthority(authority.basePath, baseSource);
      rewritePrivateAuthority(authority.mergedPath, mergedSource);
      rewritePrivateAuthority(join(secretsRoot, "synthetic-compose-authority.json"), `${JSON.stringify({
        schema_version: "v2-029.synthetic-compose-authority.v1",
        synthetic_instance_id: marker.synthetic_instance_id,
        base_sha256: createHash("sha256").update(baseSource).digest("hex"),
        merged_sha256: createHash("sha256").update(mergedSource).digest("hex"),
      })}\n`);

      const report = synthetic.executeSyntheticTestDown({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot,
        reportFile: join(artifactRoot, "rc-stack-cleanup.json"),
        repoRoot,
      }, {
        run() {
          dockerRunnerCalls += 1;
          return { exitCode: 0, stdout: "" };
        },
      });
      assert.equal(report.ok, false, name);
      assert.deepEqual(report.failed_phase_ids, ["synthetic.cleanup_authority_verified"], name);
      assert.equal(existsSync(secretsRoot), true, name);
    }
    assert.equal(dockerRunnerCalls, 0);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

function rewritePrivateAuthority(path, source) {
  chmodSync(path, 0o600);
  writeFileSync(path, source);
  chmodSync(path, 0o400);
}

test("generate-test-secrets creates bounded SAN-correct SYNTHETIC fixtures with a distinct synthetic instance identity", () => {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-synthetic-red-"));
  const root = join(parent, "secrets");
  const secondRoot = join(parent, "secrets-second");
  try {
    const result = runCLI(["generate-test-secrets", "--out", root]);
    assert.equal(result.status, 0, result.stdout || result.stderr);
    const report = JSON.parse(result.stdout);
    assert.deepEqual(Object.keys(report).sort(), ["command", "failed_phase_ids", "ok", "phases", "schema_version"]);
    assert.equal(report.command, "generate-test-secrets");
    assert.equal(report.ok, true);
    assert.deepEqual(readdirSync(root).sort(), generatedFixtureFiles);

    const marker = JSON.parse(readFileSync(join(root, "synthetic-fixture.json"), "utf8"));
    assert.deepEqual(Object.keys(marker).sort(), ["schema_version", "synthetic", "synthetic_instance_id"]);
    assert.equal(marker.schema_version, "v2-029.synthetic-fixture.v1");
    assert.equal(marker.synthetic, true);
    assert.match(marker.synthetic_instance_id, /^syn-[a-f0-9]{32}$/);
    assert.equal(marker.synthetic_instance_id.includes(parent), false);
    const secondResult = runCLI(["generate-test-secrets", "--out", secondRoot]);
    assert.equal(secondResult.status, 0, secondResult.stdout || secondResult.stderr);
    const secondMarker = JSON.parse(readFileSync(join(secondRoot, "synthetic-fixture.json"), "utf8"));
    assert.match(secondMarker.synthetic_instance_id, /^syn-[a-f0-9]{32}$/);
    assert.notEqual(secondMarker.synthetic_instance_id, marker.synthetic_instance_id);
    const bootstrap = JSON.parse(readFileSync(join(root, "synthetic-openbao-bootstrap.json"), "utf8"));
    assert.deepEqual(bootstrap, { schema_version: "v2-029.synthetic-openbao-bootstrap.v1", synthetic: true, key_shares: 1, key_threshold: 1 });
    const keyring = JSON.parse(readFileSync(join(root, "upload_storage_ref_keyring.json"), "utf8"));
    assert.equal(keyring.synthetic, true);
    assert.match(keyring.primary.id, /^SYNTHETIC-/);
    assert.equal(keyring.decrypt_only.length, 1);
    assert.match(keyring.decrypt_only[0].id, /^SYNTHETIC-/);
    assert.match(readFileSync(join(root, "upload_s3_credentials"), "utf8"), /aws_access_key_id=SYNTHETIC[A-Z0-9]+/);
    assert.match(readFileSync(join(root, "postgres_password"), "utf8"), /^SYNTHETIC_/);
    assert.equal(readdirSync(root).includes("openbao_transit_token"), false);

    const ca = new X509Certificate(readFileSync(join(root, "internal_ca_cert.pem")));
    assert.equal(ca.ca, true);
    for (const service of ["seaweed", "storage_ingress", "openbao", "core_internal", "nginx_public", "nginx_origin_client"]) {
      const filename = `${service}_tls_cert.pem`;
      const keyFilename = `${service}_tls_key.pem`;
      const certificate = new X509Certificate(readFileSync(join(root, filename)));
      const host = service === "storage_ingress" ? "storage-ingress" : service === "core_internal" ? "zapna-variant-origin.internal" : service === "nginx_public" ? "images.example.test" : service === "nginx_origin_client" ? "nginx-origin.internal" : service;
      assert.ok(certificate.checkHost(host), `${filename} missing ${host} SAN`);
      assert.equal(certificate.verify(ca.publicKey), true);
      assert.equal(certificate.checkPrivateKey(createPrivateKey(readFileSync(join(root, keyFilename)))), true);
    }
    if (process.platform !== "win32") {
      assert.equal(statSync(root).mode & 0o777, 0o700);
      for (const filename of generatedFixtureFiles) assert.equal(statSync(join(root, filename)).mode & 0o777, 0o600, filename);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("synthetic lifecycle binds exact up/down report schemas to one synthetic instance identity", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof synthetic.executeSyntheticTestUp, "function");
  assert.equal(typeof synthetic.executeSyntheticTestDown, "function");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-lifecycle-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const upReportPath = join(artifactRoot, "rc-stack-report.json");
  const downReportPath = join(artifactRoot, "rc-stack-cleanup.json");
  mkdirSync(secretsRoot, { mode: 0o700 });
  mkdirSync(artifactRoot, { mode: 0o700 });
  const calls = [];
  const secrets = ["synthetic-unseal-share-sentinel-value", "synthetic-root-token-sentinel-value"];
  const seaweedImageID = `sha256:${"b".repeat(64)}`;
  const seaweedProvenance = seaweedPatch.verifySeaweedPatchProvenance(repoRoot);
  const seaweedInspection = JSON.stringify({
    image_id: seaweedImageID,
    architecture: "amd64",
    os: "linux",
    labels: seaweedPatch.expectedSeaweedPatchImageLabels(seaweedProvenance),
  });
  try {
    const up = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: upReportPath,
      repoRoot,
    }, {
      run(command) {
        calls.push(command);
        if (command.phase_id === "synthetic.openbao_initialized") {
          return { exitCode: 0, stdout: JSON.stringify({ unseal_keys_b64: [secrets[0]], root_token: secrets[1] }) };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${seaweedInspection}\n` };
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified" || command.phase_id === "synthetic.seaweed_runtime_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImageID}\n` };
        }
        return { exitCode: 0, stdout: "" };
      },
      provisionOpenBao(options) {
        writeFileSync(options.runtimeTokenPath, "SYNTHETIC_runtime_token_sentinel_value\n", { mode: 0o600 });
        return {
          schema_version: "v2-029.operator.v1",
          command: "provision-openbao",
          ok: true,
          failed_phase_ids: [],
          phases: [{ phase_id: "openbao.runtime_token_written", ok: true, exit_code: 0 }],
        };
      },
    });
    assert.equal(up.ok, true);
    assert.equal(existsSync(join(secretsRoot, "openbao_transit_token")), true);
    const fixtureMarker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
    const composeAuthorityManifest = JSON.parse(readFileSync(join(secretsRoot, "synthetic-compose-authority.json"), "utf8"));
    assert.deepEqual(Object.keys(composeAuthorityManifest).sort(), ["base_sha256", "merged_sha256", "schema_version", "synthetic_instance_id"]);
    assert.equal(composeAuthorityManifest.synthetic_instance_id, fixtureMarker.synthetic_instance_id);
    assert.match(composeAuthorityManifest.base_sha256, /^[a-f0-9]{64}$/);
    assert.match(composeAuthorityManifest.merged_sha256, /^[a-f0-9]{64}$/);
    if (process.platform !== "win32") {
      for (const filename of ["synthetic-compose-authority.json", "synthetic-compose-base.snapshot.json", "synthetic-compose-merged.snapshot.json"]) {
        assert.equal(statSync(join(secretsRoot, filename)).mode & 0o777, 0o400, filename);
      }
    }
    const retainedUp = JSON.parse(readFileSync(upReportPath, "utf8"));
    assert.equal(retainedUp.ok, true);
    assert.deepEqual(Object.keys(retainedUp).sort(), ["command", "failed_phase_ids", "ok", "phases", "schema_version", "synthetic_instance_id"]);
    assert.equal(retainedUp.synthetic_instance_id, fixtureMarker.synthetic_instance_id);
    assert.doesNotMatch(JSON.stringify(retainedUp), new RegExp(secrets.join("|")));
    assert.equal(JSON.stringify(retainedUp).includes(secretsRoot), false);
    assert.deepEqual(calls.map((call) => call.phase_id), [
      "synthetic.seaweed_patch_built",
      "synthetic.seaweed_patch_image_verified",
      "synthetic.openbao_started",
      "synthetic.openbao_zero_swap_verified",
      "synthetic.openbao_initialized",
      "synthetic.storage_bootstrap_started",
      "synthetic.seaweed_bootstrap_image_verified",
      "synthetic.storage_policy_applied",
      "synthetic.storage_bootstrap_stopped",
      "synthetic.storage_bootstrap_removed",
      "synthetic.stack_started",
      "synthetic.seaweed_runtime_image_verified",
    ]);
    const stackStart = calls.find((call) => call.phase_id === "synthetic.stack_started");
    assert.deepEqual(stackStart.argv.slice(stackStart.argv.indexOf("--wait")), [
      "--wait", "openbao", "postgres", "seaweed", "storage-ingress", "clamd", "database-migrate", "upload-cache-candidate", "core", "variant-cache",
    ], "the isolated lifecycle must leave the complete cache runtime running");
    for (const command of calls) {
      if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
        assert.deepEqual(command.argv, ["image", "inspect", "--format", seaweedPatch.uploadRCSeaweedImageInspectFormat, seaweedPatch.uploadRCSeaweedPatchedImage]);
        continue;
      }
      assert.ok(command.argv.includes("--project-name"));
      assert.ok(command.argv.includes("--profile"));
      assert.equal(command.argv.includes(compose), false);
      assert.equal(command.argv.includes(testCompose), false);
      const composeFileIndex = command.argv.indexOf("-f");
      assert.notEqual(composeFileIndex, -1);
      assert.equal(command.argv[composeFileIndex + 1], join(secretsRoot, "synthetic-compose-merged.snapshot.json"));
    }

    const downCalls = [];
    const cleanupModel = JSON.parse(readFileSync(join(secretsRoot, "synthetic-compose-base.snapshot.json"), "utf8"));
    for (const serviceName of ["upload-cache-candidate", "core", "variant-cache"]) {
      assert.ok(cleanupModel.services[serviceName], `${serviceName} must be inside cleanup authority`);
    }
    const down = synthetic.executeSyntheticTestDown({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: downReportPath,
      repoRoot,
    }, { run(command) { downCalls.push(command); return { exitCode: 0, stdout: "" }; } });
    assert.equal(down.ok, true);
    assert.equal(downCalls.length, 1);
    assert.ok(downCalls[0].argv.includes("synthetic-test"));
    assert.ok(downCalls[0].argv.includes("operator-bootstrap"));
    assert.ok(downCalls[0].argv.includes("verification"));
    assert.deepEqual(downCalls[0].argv.slice(-3), ["down", "--volumes", "--remove-orphans"]);
    assert.ok(downCalls[0].argv.includes(join(secretsRoot, "synthetic-compose-base.snapshot.json")));
    assert.equal(existsSync(secretsRoot), false);
    const retainedDown = JSON.parse(readFileSync(downReportPath, "utf8"));
    assert.equal(retainedDown.ok, true);
    assert.deepEqual(Object.keys(retainedDown).sort(), ["command", "failed_phase_ids", "ok", "phases", "schema_version", "synthetic_instance_id"]);
    assert.equal(retainedDown.synthetic_instance_id, fixtureMarker.synthetic_instance_id);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-down reports cleanup failure and never deletes an unmarked caller directory", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  assert.equal(typeof synthetic.executeSyntheticTestDown, "function");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-cleanup-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(secretsRoot);
  mkdirSync(artifactRoot);
  writeFileSync(join(secretsRoot, "do-not-delete"), "caller-owned\n");
  try {
    const report = synthetic.executeSyntheticTestDown({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "rc-stack-cleanup.json"),
      repoRoot,
    }, { run: () => ({ exitCode: 0, stdout: "" }) });
    assert.equal(report.ok, false);
    assert.equal(existsSync(secretsRoot), true);
    assert.equal(readFileSync(join(secretsRoot, "do-not-delete"), "utf8"), "caller-owned\n");
    assert.deepEqual(report.failed_phase_ids, ["synthetic.cleanup_authority_verified"]);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up retains validated retry authority when rollback stack teardown fails", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-rollback-retention-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const secretSentinel = readFileSync(join(secretsRoot, "postgres_password"), "utf8").trim();
  try {
    const reportPath = join(artifactRoot, "rc-stack-report.json");
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: reportPath,
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.openbao_started") {
          return { exitCode: 17, stdout: `startup failure ${secretSentinel} ${secretsRoot}` };
        }
        if (command.phase_id === "synthetic.rollback_stack_stopped") {
          return { exitCode: 29, stdout: `rollback failure ${secretSentinel} ${repoRoot}` };
        }
        return { exitCode: 0, stdout: "" };
      },
    });

    assert.equal(report.ok, false);
    assert.deepEqual(report.failed_phase_ids, [
      "synthetic.openbao_started",
      "synthetic.rollback_stack_stopped",
      "synthetic.rollback_secrets_removed",
    ]);
    assert.deepEqual(report.phases.map(({ phase_id, exit_code }) => [phase_id, exit_code]), [
      ["synthetic.fixtures_prepared", 0],
      ["synthetic.test_override_verified", 0],
      ["synthetic.compose_authority_frozen", 0],
      ["synthetic.seaweed_patch_source_verified", 0],
      ["synthetic.seaweed_patch_built", 0],
      ["synthetic.seaweed_patch_image_verified", 0],
      ["synthetic.openbao_started", 17],
      ["synthetic.rollback_stack_stopped", 29],
      ["synthetic.rollback_secrets_removed", 1],
    ]);
    assert.equal(existsSync(secretsRoot), true);
    assert.equal(synthetic.validateSyntheticFixtureRoot(secretsRoot, repoRoot, false), secretsRoot);

    const retained = readFileSync(reportPath, "utf8");
    for (const forbidden of [secretSentinel, secretsRoot, repoRoot, compose, testCompose, "startup failure", "rollback failure"]) {
      assert.equal(retained.includes(forbidden), false, forbidden);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up removes the exact marked root after every startup or provisioning failure without retaining authority", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-rollback-red-"));
  const template = join(parent, "template");
  synthetic.generateSyntheticFixtureRoot(template, repoRoot);
  const failurePhases = [
    "synthetic.openbao_started",
    "synthetic.openbao_zero_swap_verified",
    "synthetic.openbao_initialized",
    "synthetic.openbao_provisioned",
    "synthetic.storage_bootstrap_started",
    "synthetic.storage_policy_applied",
    "synthetic.storage_bootstrap_stopped",
    "synthetic.storage_bootstrap_removed",
    "synthetic.stack_started",
  ];
  const authoritySentinels = ["synthetic-unseal-share-rollback", "synthetic-root-token-rollback", "SYNTHETIC_runtime_token_rollback"];
  try {
    for (const [index, failedPhase] of failurePhases.entries()) {
      const secretsRoot = join(parent, `secrets-${index}`);
      const artifactRoot = join(parent, `artifacts-${index}`);
      cpSync(template, secretsRoot, { recursive: true });
      mkdirSync(artifactRoot);
      const calls = [];
      const report = synthetic.executeSyntheticTestUp({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot,
        reportFile: join(artifactRoot, "rc-stack-report.json"),
        repoRoot,
      }, {
        run(command) {
          calls.push(command);
          if (command.phase_id === failedPhase) return { exitCode: 17, stdout: "provider secret error" };
          if (command.phase_id === "synthetic.openbao_initialized") return { exitCode: 0, stdout: JSON.stringify({ unseal_keys_b64: [authoritySentinels[0]], root_token: authoritySentinels[1] }) };
          return { exitCode: 0, stdout: "" };
        },
        provisionOpenBao(options) {
          if (failedPhase === "synthetic.openbao_provisioned") return { schema_version: "v2-029.operator.v1", command: "provision-openbao", ok: false, failed_phase_ids: ["openbao.runtime_provisioned"], phases: [{ phase_id: "openbao.runtime_provisioned", ok: false, exit_code: 17 }] };
          writeFileSync(options.runtimeTokenPath, `${authoritySentinels[2]}\n`, { mode: 0o600 });
          return { schema_version: "v2-029.operator.v1", command: "provision-openbao", ok: true, failed_phase_ids: [], phases: [{ phase_id: "openbao.runtime_token_written", ok: true, exit_code: 0 }] };
        },
      });
      assert.equal(report.ok, false, failedPhase);
      assert.equal(existsSync(secretsRoot), false, failedPhase);
      assert.ok(calls.some((call) => call.phase_id === "synthetic.rollback_stack_stopped"), failedPhase);
      const rollback = calls.find((call) => call.phase_id === "synthetic.rollback_stack_stopped");
      assert.ok(rollback.argv.includes("synthetic-test"), failedPhase);
      assert.ok(rollback.argv.includes("operator-bootstrap"), failedPhase);
      assert.ok(rollback.argv.includes("verification"), failedPhase);
      assert.deepEqual(rollback.argv.slice(-3), ["down", "--volumes", "--remove-orphans"], failedPhase);
      const retained = readFileSync(join(artifactRoot, "rc-stack-report.json"), "utf8");
      for (const sentinel of authoritySentinels) {
        assert.doesNotMatch(retained, new RegExp(sentinel), failedPhase);
        assert.equal(calls.some((call) => call.argv.some((value) => value.includes(sentinel))), false, failedPhase);
      }
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("fixture validation rejects non-regular entries, symlink aliases, and certificate/private-key mismatch", async (context) => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-fixture-validation-red-"));
  const template = join(parent, "template");
  synthetic.generateSyntheticFixtureRoot(template, repoRoot);
  try {
    const mismatch = join(parent, "mismatch");
    cpSync(template, mismatch, { recursive: true });
    writeFileSync(join(mismatch, "seaweed_tls_key.pem"), readFileSync(join(mismatch, "openbao_tls_key.pem")));
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(mismatch, repoRoot, false));

    const nonRegular = join(parent, "non-regular");
    cpSync(template, nonRegular, { recursive: true });
    rmSync(join(nonRegular, "postgres_password"));
    mkdirSync(join(nonRegular, "postgres_password"));
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(nonRegular, repoRoot, false));

    const symlinked = join(parent, "symlinked");
    cpSync(template, symlinked, { recursive: true });
    rmSync(join(symlinked, "postgres_password"));
    try {
      symlinkSync(join(template, "postgres_password"), join(symlinked, "postgres_password"), "file");
      assert.throws(() => synthetic.validateSyntheticFixtureRoot(symlinked, repoRoot, false));
    } catch (error) {
      if (error?.code === "EPERM") context.diagnostic("symlink creation unavailable on this Windows host");
      else throw error;
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("fixture validation rejects non-synthetic consumer credentials, inexact provider config, and oversized entries", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-fixture-consumers-red-"));
  const template = join(parent, "template");
  synthetic.generateSyntheticFixtureRoot(template, repoRoot);
  const tamperCases = [
    ["postgres", "postgres_password", `${"real-looking-password-".repeat(3)}\n`],
    ["s3", "upload_s3_credentials", "[default]\naws_access_key_id=AKIAREALLOOKINGCRED01\naws_secret_access_key=realLookingSecretMaterialThatMustNeverBeDeleted123456789\n"],
    ["provider-extra", "upload_provider_environment", "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\nUNEXPECTED=value\n"],
    ["provider-duplicate", "upload_provider_environment", "ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n"],
    ["oversized", "upload_provider_environment", `ZAPNA_TEST_S3_BUCKET=zapna-private-uploads\nZAPNA_TEST_S3_KMS_KEY_ID=zapna-v2-029-upload\n${"X".repeat(64 * 1024)}\n`],
  ];
  try {
    for (const [name, filename, value] of tamperCases) {
      const root = join(parent, name);
      cpSync(template, root, { recursive: true });
      writeFileSync(join(root, filename), value);
      assert.throws(() => synthetic.validateSyntheticFixtureRoot(root, repoRoot, false), name);
    }

    const wrongCA = join(parent, "wrong-ca");
    cpSync(template, wrongCA, { recursive: true });
    writeFileSync(join(wrongCA, "internal_ca_cert.pem"), readFileSync(join(wrongCA, "seaweed_tls_cert.pem")));
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(wrongCA, repoRoot, false), "CA identity and authority must be validated");
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("fixture validation rejects missing, malformed, path-shaped, and credential-shaped synthetic instance identities", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-fixture-instance-red-"));
  const template = join(parent, "template");
  synthetic.generateSyntheticFixtureRoot(template, repoRoot);
  const invalidIDs = [undefined, "syn-short", `syn-${"a".repeat(33)}`, parent, "AKIAREALLOOKINGCRED01"];
  try {
    for (const [index, syntheticInstanceID] of invalidIDs.entries()) {
      const root = join(parent, `invalid-${index}`);
      cpSync(template, root, { recursive: true });
      const marker = { schema_version: "v2-029.synthetic-fixture.v1", synthetic: true };
      if (syntheticInstanceID !== undefined) marker.synthetic_instance_id = syntheticInstanceID;
      writeFileSync(join(root, "synthetic-fixture.json"), `${JSON.stringify(marker)}\n`);
      assert.throws(() => synthetic.validateSyntheticFixtureRoot(root, repoRoot, false), String(syntheticInstanceID));
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up rejects a malformed synthetic instance identity before any lifecycle Docker call", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-fixture-instance-lifecycle-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  writeFileSync(join(secretsRoot, "synthetic-fixture.json"), `${JSON.stringify({
    schema_version: "v2-029.synthetic-fixture.v1",
    synthetic: true,
    synthetic_instance_id: "syn-invalid",
  })}\n`);
  let lifecycleDockerCalls = 0;
  try {
    assert.throws(() => synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "rc-stack-report.json"),
      repoRoot,
    }, {
      run() {
        lifecycleDockerCalls += 1;
        return { exitCode: 0, stdout: "" };
      },
    }));
    assert.equal(lifecycleDockerCalls, 0);
    assert.equal(existsSync(secretsRoot), true);
    assert.equal(existsSync(join(artifactRoot, "rc-stack-report.json")), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-down CLI requires --remove-secrets and routes exact arguments to a retained bounded report", () => {
  const parent = mkdtempSync(join(tmpdir(), "v2-029-test-down-cli-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(secretsRoot);
  mkdirSync(artifactRoot);
  writeFileSync(join(secretsRoot, "caller-owned"), "preserve\n");
  const reportFile = join(artifactRoot, "rc-stack-cleanup.json");
  try {
    const missingFlag = runCLI(["test-down", "--compose", compose, "--test-compose", testCompose, "--secrets-root", secretsRoot, "--report-file", reportFile]);
    assert.equal(missingFlag.status, 1);
    assert.equal(existsSync(reportFile), false);
    const routed = runCLI(["test-down", "--compose", compose, "--test-compose", testCompose, "--secrets-root", secretsRoot, "--remove-secrets", "--report-file", reportFile]);
    assert.equal(routed.status, 1);
    assert.equal(existsSync(secretsRoot), true);
    const report = JSON.parse(readFileSync(reportFile, "utf8"));
    assert.equal(report.command, "test-down");
    assert.deepEqual(report.failed_phase_ids, ["synthetic.cleanup_authority_verified"]);
    assert.doesNotMatch(JSON.stringify(report), new RegExp(parent.replaceAll("\\", "\\\\")));
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("artifact verifier binds exact successful up/cleanup schemas to one synthetic instance and rejects mixed reports", async () => {
  const artifacts = await import("./upload-rc-artifacts.ts").catch(() => ({}));
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  assert.equal(typeof artifacts.verifySyntheticArtifactRoot, "function");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-artifact-red-"));
  const root = join(parent, "artifacts");
  mkdirSync(root);
  const up = {
    schema_version: "v2-029.operator.v1",
    command: "test-up",
    synthetic_instance_id: `syn-${"a".repeat(32)}`,
    ok: true,
    failed_phase_ids: [],
    phases: [
      "synthetic.fixtures_prepared",
      "synthetic.test_override_verified",
      "synthetic.compose_authority_frozen",
      "synthetic.seaweed_patch_source_verified",
      "synthetic.seaweed_patch_built",
      "synthetic.seaweed_patch_image_verified",
      "synthetic.openbao_started",
      "synthetic.openbao_zero_swap_verified",
      "synthetic.openbao_initialized",
      "synthetic.openbao_provisioned",
      "synthetic.storage_bootstrap_started",
      "synthetic.seaweed_bootstrap_image_verified",
      "synthetic.storage_policy_applied",
      "synthetic.storage_bootstrap_stopped",
      "synthetic.storage_bootstrap_removed",
      "synthetic.stack_started",
      "synthetic.seaweed_runtime_image_verified",
    ].map((phase_id) => ({ phase_id, ok: true, exit_code: 0 })),
  };
  const cleanup = {
    schema_version: "v2-029.operator.v1",
    command: "test-down",
    synthetic_instance_id: `syn-${"a".repeat(32)}`,
    ok: true,
    failed_phase_ids: [],
    phases: [
      { phase_id: "synthetic.cleanup_authority_verified", ok: true, exit_code: 0 },
      { phase_id: "synthetic.stack_stopped", ok: true, exit_code: 0 },
      { phase_id: "synthetic.secrets_removed", ok: true, exit_code: 0 },
    ],
  };
  const capabilities = {
    schema_version: "v2-029.provider-capabilities.v1",
    synthetic_instance_id: `syn-${"a".repeat(32)}`,
    started_at: "2026-07-14T00:00:00.000Z",
    finished_at: "2026-07-14T00:01:00.000Z",
    ok: true,
    failed_rule_ids: [],
    checks: [
      "provider.stack_instance_bound",
      "provider.lifecycle_provenance",
      "provider.seaweed_patch_verified",
      "provider.presigned_constraints",
      "provider.anonymous_denied",
      "provider.prefix_denied",
      "provider.version_pinned",
      "provider.checksum_preserved",
      "provider.sse_kms_authority",
      "provider.kms_outage_fail_closed",
      "provider.kms_recovered",
      "provider.slow_upload_drained",
    ].map((rule_id) => ({ rule_id, ok: true })),
    seaweed_patch: seaweedPatch.seaweedPatchEvidence(
      seaweedPatch.verifySeaweedPatchProvenance(repoRoot),
      `sha256:${"c".repeat(64)}`,
      `sha256:${"d".repeat(64)}`,
      "e".repeat(64),
    ),
    image_digests: [
      `docker.io/library/postgres:16.8-alpine@sha256:${"a".repeat(64)}`,
    ],
    command_exits: [
      "provider.seaweed_patch_built",
      "provider.seaweed_patch_image_verified",
      "provider.seaweed_rebuilt_binary_verified",
      "provider.seaweed_runtime_image_recorded",
      "provider.seaweed_runtime_binary_verified",
      "provider.integration_suite",
      "provider.s3_integration_pass_verified",
      "provider.ready_stock_sheet_pass_verified",
      "provider.public_boundary_pass_verified",
      "provider.kms_fixture_prepared",
      "provider.openbao_paused",
      "provider.kms_outage_checked",
      "provider.openbao_unpaused",
      "provider.kms_recovery_checked",
      "provider.slow_ingress_started",
      "provider.slow_upload_checked",
      "provider.slow_ingress_stopped",
    ].map((command_id) => ({ command_id, exit_code: 0 })),
  };
  try {
    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify(up));
    writeFileSync(join(root, "provider-capabilities.json"), JSON.stringify(capabilities));
    const beforeCleanup = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.equal(beforeCleanup.ok, false);
    assert.ok(beforeCleanup.failed_rule_ids.includes("artifact.cleanup_required"));

    writeFileSync(join(root, "rc-stack-cleanup.json"), JSON.stringify(cleanup));
    assert.equal(artifacts.verifySyntheticArtifactRoot(root, repoRoot, true).ok, true);
    const cliResult = runCLI(["verify-artifact-root", "--root", root, "--reject-secret-material", "--report", "json"]);
    assert.equal(cliResult.status, 0, cliResult.stdout || cliResult.stderr);
    assert.equal(JSON.parse(cliResult.stdout).schema_version, "v2-029.artifact-root.v1");

    writeFileSync(join(root, "rc-stack-cleanup.json"), JSON.stringify({ ...cleanup, synthetic_instance_id: `syn-${"b".repeat(32)}` }));
    const mixedInstances = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.equal(mixedInstances.ok, false);
    assert.ok(mixedInstances.failed_rule_ids.includes("artifact.synthetic_instance_binding"));
    writeFileSync(join(root, "rc-stack-cleanup.json"), JSON.stringify(cleanup));

    writeFileSync(join(root, "provider-capabilities.json"), JSON.stringify({
      ...capabilities,
      seaweed_patch: { ...capabilities.seaweed_patch, patch_sha256: "f".repeat(64) },
    }));
    const tamperedPatchEvidence = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(tamperedPatchEvidence.failed_rule_ids.includes("artifact.provider_capabilities_required"));
    writeFileSync(join(root, "provider-capabilities.json"), JSON.stringify(capabilities));

    writeFileSync(join(root, "unknown.json"), "{}\n");
    const unknown = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(unknown.failed_rule_ids.includes("artifact.file_inventory_exact"));
    assert.deepEqual(unknown.file_names, ["provider-capabilities.json", "rc-stack-cleanup.json", "rc-stack-report.json"]);
    rmSync(join(root, "unknown.json"));

    for (let index = 0; index < 33; index += 1) writeFileSync(join(root, `attacker-${index}.json`), "{}\n");
    const excessiveInventory = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(excessiveInventory.failed_rule_ids.includes("artifact.inventory_bounded"));
    assert.deepEqual(excessiveInventory.file_names, ["provider-capabilities.json", "rc-stack-cleanup.json", "rc-stack-report.json"]);
    for (let index = 0; index < 33; index += 1) rmSync(join(root, `attacker-${index}.json`));

    mkdirSync(join(root, "nested-secret-dir"));
    assert.equal(artifacts.verifySyntheticArtifactRoot(root, repoRoot, true).ok, false);
    rmSync(join(root, "nested-secret-dir"), { recursive: true });

    writeFileSync(join(root, "rc-stack-cleanup.json"), JSON.stringify({ ...cleanup, root_token: "hvs.synthetic-authority" }));
    const secretBearing = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(secretBearing.failed_rule_ids.includes("artifact.secret_material_absent"));
    writeFileSync(join(root, "rc-stack-cleanup.json"), JSON.stringify(cleanup));

    writeFileSync(join(root, "provider-capabilities.json"), JSON.stringify({ ...capabilities, synthetic_instance_id: `syn-${"b".repeat(32)}` }));
    const mixedCapabilityInstance = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(mixedCapabilityInstance.failed_rule_ids.includes("artifact.synthetic_instance_binding"));
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});
