import assert from "node:assert/strict";
import { X509Certificate, createHash, createPrivateKey } from "node:crypto";
import { chmodSync, cpSync, existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, statSync, symlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { parse as parseYAML, stringify as stringifyYAML } from "yaml";

const repoRoot = resolve(import.meta.dirname, "..", "..");
const cli = resolve(import.meta.dirname, "upload-rc-stack.ts");
const compose = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.yaml");
const testCompose = resolve(repoRoot, "infra", "v2-029-upload-evidence", "compose.test.yaml");

const generatedFixtureFiles = [
  "candidate_sha",
  "core_auth_reference_hmac_secret",
  "core_catalog_read_cursor_secret",
  "core_google_maps_api_key",
  "core_internal_tls_cert.pem",
  "core_internal_tls_key.pem",
  "core_kratos_admin_bearer_token",
  "core_step_up_jwks_public_keys.json",
  "core_step_up_signing_key.json",
  "internal_ca_cert.pem",
  "kratos_cipher_secret",
  "kratos_cookie_secret",
  "kratos_database_password",
  "kratos_tls_cert.pem",
  "kratos_tls_key.pem",
  "migration_evidence_hash_salt",
  "msg91_auth_key",
  "nginx_origin_client_tls_cert.pem",
  "nginx_origin_client_tls_key.pem",
  "nginx_public_tls_cert.pem",
  "nginx_public_tls_key.pem",
  "openbao_tls_cert.pem",
  "openbao_tls_key.pem",
  "postgres_app_password",
  "postgres_migrator_password",
  "postgres_password",
  "release_id",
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

function executeSuccessfulSyntheticTestUp(synthetic, seaweedPatch, secretsRoot, reportFile) {
  const image = seaweedInspectionFixture(seaweedPatch);
  const runningImageID = `sha256:${"a".repeat(64)}`;
  const containerID = "c".repeat(64);
  const binarySHA256 = "d".repeat(64);
  return synthetic.executeSyntheticTestUp({
    composePath: compose,
    composePaths: [compose, testCompose],
    secretsRoot,
    reportFile,
    repoRoot,
  }, {
    run(command) {
      if (command.phase_id === "synthetic.openbao_initialized") {
        return { exitCode: 0, stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }) };
      }
      if (command.phase_id === "synthetic.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
      if (command.phase_id === "synthetic.seaweed_built_binary_verified" || command.phase_id === "synthetic.seaweed_runtime_binary_verified") {
        return { exitCode: 0, stdout: `${binarySHA256}  /usr/bin/weed\n` };
      }
      if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") return { exitCode: 0, stdout: `${image.imageID}\n` };
      if (command.phase_id === "synthetic.seaweed_runtime_container_recorded") {
        const project = command.argv[command.argv.indexOf("--project-name") + 1];
        return { exitCode: 0, stdout: `${JSON.stringify({
          ID: containerID, Project: project, Service: "seaweed", State: "running", Health: "healthy", Name: `${project}-seaweed-1`,
        })}\n` };
      }
      if (command.phase_id === "synthetic.seaweed_runtime_image_verified") {
        return { exitCode: 0, stdout: `${JSON.stringify({ container_id: containerID, image_id: runningImageID })}\n` };
      }
      if (command.phase_id === "synthetic.seaweed_runtime_labels_verified") {
        return { exitCode: 0, stdout: `${JSON.stringify({ ...image.inspection, image_id: runningImageID })}\n` };
      }
      return { exitCode: 0, stdout: "" };
    },
    provisionOpenBao(options) {
      writeFileSync(options.runtimeTokenPath, "SYNTHETIC_runtime_token_sentinel_value\n", { mode: 0o600 });
      return {
        schema_version: "v2-029.operator.v1", command: "provision-openbao", ok: true, failed_phase_ids: [],
        phases: [{ phase_id: "openbao.runtime_token_written", ok: true, exit_code: 0 }],
      };
    },
  });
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
  assert.equal(baseModel.services["upload-rollback-drill"].environment.ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME, undefined);
  assert.deepEqual(overrideModel.services, {
    "upload-cache-candidate": { environment: { ZAPNA_CORE_ENVIRONMENT: "local" } },
    core: { environment: { ZAPNA_CORE_ENVIRONMENT: "local", ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME: "true" } },
    "upload-rollback-drill": {
      environment: { ZAPNA_CORE_ENVIRONMENT: "local", ZAPNA_CORE_UPLOAD_SYNTHETIC_RUNTIME: "true" },
    },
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

test("synthetic network ranges are path-bound and reject caller-selected IPAM", async () => {
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const contract = await import("./upload-rc-synthetic-contract.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-network-ipam-red-"));
  const trustedRoot = join(parent, "trusted");
  const alternateRoot = join(parent, "alternate");
  const driftedTestCompose = join(parent, "compose.test.yaml");
  try {
    const trusted = contract.syntheticNetworkSubnetEnvironment(trustedRoot);
    const alternate = contract.syntheticNetworkSubnetEnvironment(alternateRoot);
    assert.equal(Object.keys(trusted).length, contract.uploadRCSyntheticNetworkNames.length);
    assert.notDeepEqual(trusted, alternate);
    assert.equal(new Set(Object.values(trusted)).size, contract.uploadRCSyntheticNetworkNames.length);
    assert.ok(Object.values(trusted).every((subnet) => /^10\.(?:19[2-9]|2[0-4][0-9]|25[0-5])\.\d{1,3}\.(?:0|16|32|48|64|80|96|112|128|144|160)\/28$/.test(subnet)));

    const model = parseYAML(readFileSync(testCompose, "utf8"));
    model.networks.data.ipam.config[0].subnet = "10.200.200.0/28";
    writeFileSync(driftedTestCompose, stringifyYAML(model));
    const { baseModel, mergedModel, overrideModel } = composePolicy.renderSyntheticComposeModels(
      compose,
      driftedTestCompose,
      trustedRoot,
    );
    const checks = composePolicy.verifySyntheticOverrideInvariants(
      baseModel,
      mergedModel,
      overrideModel,
      trustedRoot,
    );
    assert.equal(checks.find((check) => check.rule_id === "test_override.additive_only")?.ok, false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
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

test("original Compose authority rejects coordinated replacement and materializes private exact bytes with cleanup", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composePolicy = await import("./upload-rc-synthetic-compose.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-original-authority-red-"));
  const secretsRoot = join(parent, "secrets");
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  const marker = JSON.parse(readFileSync(join(secretsRoot, "synthetic-fixture.json"), "utf8"));
  try {
    const authority = composeAuthority.freezeSyntheticComposeAuthority(
      secretsRoot,
      marker.synthetic_instance_id,
      composePolicy.renderSyntheticComposeOverride(compose, testCompose, secretsRoot),
      repoRoot,
    );
    assert.deepEqual(authority.proof, {
      base_sha256: createHash("sha256").update(authority.baseComposeJSON).digest("hex"),
      merged_sha256: createHash("sha256").update(authority.mergedComposeJSON).digest("hex"),
    });

    let materializedPath;
    assert.equal(composeAuthority.withMaterializedSyntheticComposeAuthority(
      authority,
      "merged",
      secretsRoot,
      repoRoot,
      (path) => {
        materializedPath = path;
        assert.notEqual(path, authority.mergedPath);
        assert.equal(readFileSync(path, "utf8"), authority.mergedComposeJSON);
        return "validated";
      },
    ), "validated");
    assert.equal(existsSync(materializedPath), false);

    let failedMaterializedPath;
    assert.throws(() => composeAuthority.withMaterializedSyntheticComposeAuthority(
      authority,
      "base",
      secretsRoot,
      repoRoot,
      (path) => {
        failedMaterializedPath = path;
        throw new Error("callback failure");
      },
    ));
    assert.equal(existsSync(failedMaterializedPath), false);

    let driftedFailedMaterializedPath;
    assert.throws(() => composeAuthority.withMaterializedSyntheticComposeAuthority(
      authority,
      "base",
      secretsRoot,
      repoRoot,
      (path) => {
        driftedFailedMaterializedPath = path;
        rewritePrivateAuthority(path, "{}\n");
        throw new Error("callback failure");
      },
    ), /materialized/i);
    assert.equal(existsSync(driftedFailedMaterializedPath), false);

    coordinatedReplaceAuthority(secretsRoot, marker.synthetic_instance_id);
    const replacement = composeAuthority.validateSyntheticComposeAuthority(secretsRoot, marker.synthetic_instance_id, repoRoot);
    assert.notDeepEqual(replacement.proof, authority.proof);
    assert.throws(() => composeAuthority.validateSyntheticComposeAuthority(
      secretsRoot,
      marker.synthetic_instance_id,
      repoRoot,
      authority.proof,
    ), /original|changed|manifest/i);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("variant-origin verification loads only the validated frozen synthetic runtime authority", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const composeAuthority = await import("./upload-rc-synthetic-authority.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const stack = await import("./upload-rc-stack.ts");
  assert.equal(typeof stack.loadVariantOriginVerificationRuntime, "function");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-origin-runtime-authority-red-"));
  const template = join(parent, "template");
  const artifactRoot = join(parent, "artifacts");
  const stackReportFile = join(artifactRoot, "rc-stack-report.json");
  try {
    mkdirSync(template, { mode: 0o700 });
    mkdirSync(artifactRoot, { mode: 0o700 });
    const up = executeSuccessfulSyntheticTestUp(synthetic, seaweedPatch, template, stackReportFile);
    assert.equal(up.ok, true);
    const authority = composeAuthority.validateSyntheticComposeAuthority(template, up.synthetic_instance_id, repoRoot);
    const options = {
      composePath: compose,
      testComposePath: testCompose,
      secretsRoot: template,
      stackReportFile,
      reportFile: join(artifactRoot, "variant-origin-report.json"),
    };
    const runtime = stack.loadVariantOriginVerificationRuntime(options, repoRoot);
    assert.deepEqual(runtime.composePaths, [authority.mergedPath]);
    assert.equal(runtime.projectName, `zapna-v2-029-synthetic-${createHash("sha256").update(resolve(template)).digest("hex").slice(0, 12)}`);
    assert.deepEqual(runtime.composeProfiles, ["synthetic-test"]);
    assert.equal(runtime.composeEnvironment.ZAPNA_V2_029_TEST_SECRETS_ROOT, resolve(template));

    const missing = join(parent, "missing");
    cpSync(template, missing, { recursive: true });
    for (const filename of ["synthetic-compose-base.snapshot.json", "synthetic-compose-merged.snapshot.json", "synthetic-compose-authority.json"]) rmSync(join(missing, filename));
    assert.throws(() => stack.loadVariantOriginVerificationRuntime({ ...options, secretsRoot: missing }, repoRoot));

    const tampered = join(parent, "tampered");
    cpSync(template, tampered, { recursive: true });
    rewritePrivateAuthority(join(tampered, "synthetic-compose-merged.snapshot.json"), `${readFileSync(join(tampered, "synthetic-compose-merged.snapshot.json"), "utf8")} `);
    assert.throws(() => stack.loadVariantOriginVerificationRuntime({ ...options, secretsRoot: tampered }, repoRoot));

    const mismatched = join(parent, "mismatched");
    cpSync(template, mismatched, { recursive: true });
    writeFileSync(join(mismatched, "synthetic-fixture.json"), `${JSON.stringify({
      schema_version: "v2-029.synthetic-fixture.v1",
      synthetic: true,
      synthetic_instance_id: `syn-${"f".repeat(32)}`,
    })}\n`);
    assert.throws(() => stack.loadVariantOriginVerificationRuntime({ ...options, secretsRoot: mismatched }, repoRoot));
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
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        return { exitCode: command.phase_id === "synthetic.openbao_started" ? 17 : 0, stdout: "" };
      },
    });

    assert.equal(report.ok, false);
    assert.deepEqual(report.failed_phase_ids, ["synthetic.openbao_started"]);
    assert.deepEqual(executedAuthorities.map(({ phaseID }) => phaseID), [
      "synthetic.seaweed_patch_built",
      "synthetic.seaweed_patch_image_verified",
      "synthetic.seaweed_built_binary_verified",
      "synthetic.openbao_started",
      "synthetic.rollback_stack_stopped",
    ]);
    for (const authority of executedAuthorities) {
      if (authority.phaseID === "synthetic.seaweed_patch_image_verified") {
        assert.equal(authority.composeFiles.length, 0);
        continue;
      }
      if (authority.phaseID === "synthetic.seaweed_built_binary_verified") {
        assert.equal(authority.composeFiles.length, 0);
        continue;
      }
      assert.equal(authority.composeFiles.length, 1, authority.phaseID);
      assert.equal(authority.argv.includes(compose), false, authority.phaseID);
      assert.equal(authority.argv.includes(mutableTestCompose), false, authority.phaseID);
      assert.notEqual(authority.composeFiles[0], join(secretsRoot, "synthetic-compose-merged.snapshot.json"), authority.phaseID);
      assert.equal(authority.sources[0].includes('"privileged":true'), false, authority.phaseID);
      assert.equal(existsSync(authority.composeFiles[0]), false, authority.phaseID);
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
  const authority = composeAuthority.freezeSyntheticComposeAuthority(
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
        const composeFileIndex = command.argv.indexOf("-f");
        calls.push({
          ...command,
          composeSource: composeFileIndex === -1 ? undefined : readFileSync(command.argv[composeFileIndex + 1], "utf8"),
        });
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, true);
    assert.equal(calls.length, 1);
    assert.equal(calls[0].argv.includes(compose), false);
    assert.equal(calls[0].argv.includes(driftedTestCompose), false);
    const composeFileIndex = calls[0].argv.indexOf("-f");
    assert.notEqual(composeFileIndex, -1);
    const materializedPath = calls[0].argv[composeFileIndex + 1];
    assert.notEqual(materializedPath, authority.basePath);
    assert.equal(calls[0].composeSource, authority.baseComposeJSON);
    assert.equal(existsSync(materializedPath), false);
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

function coordinatedReplaceAuthority(root, instanceID) {
  const basePath = join(root, "synthetic-compose-base.snapshot.json");
  const mergedPath = join(root, "synthetic-compose-merged.snapshot.json");
  const baseSource = reorderedCanonicalJSON(readFileSync(basePath, "utf8"));
  const mergedSource = reorderedCanonicalJSON(readFileSync(mergedPath, "utf8"));
  rewritePrivateAuthority(basePath, baseSource);
  rewritePrivateAuthority(mergedPath, mergedSource);
  rewritePrivateAuthority(join(root, "synthetic-compose-authority.json"), `${JSON.stringify({
    schema_version: "v2-029.synthetic-compose-authority.v1",
    synthetic_instance_id: instanceID,
    base_sha256: createHash("sha256").update(baseSource).digest("hex"),
    merged_sha256: createHash("sha256").update(mergedSource).digest("hex"),
  })}\n`);
}

function reorderedCanonicalJSON(source) {
  return `${JSON.stringify(Object.fromEntries(Object.entries(JSON.parse(source)).reverse()))}\n`;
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
    assert.match(keyring.primary.id, /^synthetic-/);
    assert.equal(keyring.decrypt_only.length, 1);
    assert.match(keyring.decrypt_only[0].id, /^synthetic-/);
    assert.match(readFileSync(join(root, "upload_s3_credentials"), "utf8"), /aws_access_key_id=SYNTHETIC[A-Z0-9]+/);
    const migrationSecrets = ["postgres_password", "postgres_app_password", "kratos_database_password", "postgres_migrator_password", "migration_evidence_hash_salt"]
      .map((name) => readFileSync(join(root, name), "utf8"));
    assert.equal(new Set(migrationSecrets).size, migrationSecrets.length);
    for (const value of migrationSecrets) assert.match(value, /^SYNTHETIC_[A-Za-z0-9._-]+\n$/);
    assert.match(readFileSync(join(root, "candidate_sha"), "utf8"), /^[a-f0-9]{40}\n$/);
    assert.match(readFileSync(join(root, "release_id"), "utf8"), /^synthetic-[a-f0-9]{32}\n$/);
    const publicKeys = JSON.parse(readFileSync(join(root, "core_step_up_jwks_public_keys.json"), "utf8"));
    const signingKey = JSON.parse(readFileSync(join(root, "core_step_up_signing_key.json"), "utf8"));
    assert.equal(publicKeys.length, 1);
    assert.deepEqual(signingKey, { ...publicKeys[0], d: signingKey.d });
    assert.match(signingKey.d, /^[A-Za-z0-9_-]{43}$/);
    assert.equal(readFileSync(join(root, "kratos_cipher_secret"), "utf8").trim().length, 32);
    assert.equal(readdirSync(root).includes("openbao_transit_token"), false);

    const ca = new X509Certificate(readFileSync(join(root, "internal_ca_cert.pem")));
    assert.equal(ca.ca, true);
    for (const service of ["seaweed", "storage_ingress", "openbao", "core_internal", "nginx_public", "nginx_origin_client", "kratos"]) {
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
      for (const filename of generatedFixtureFiles) assert.equal(statSync(join(root, filename)).mode & 0o777, 0o644, filename);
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
  const seaweedRunningImageID = `sha256:${"a".repeat(64)}`;
  const seaweedContainerID = "c".repeat(64);
  const seaweedBinarySHA256 = "d".repeat(64);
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
        const composeFileIndex = command.argv.indexOf("-f");
        calls.push({
          ...command,
          composeSource: composeFileIndex === -1 ? undefined : readFileSync(command.argv[composeFileIndex + 1], "utf8"),
        });
        if (command.phase_id === "synthetic.openbao_initialized") {
          return { exitCode: 0, stdout: JSON.stringify({ unseal_keys_b64: [secrets[0]], root_token: secrets[1] }) };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") return { exitCode: 0, stdout: `${seaweedInspection}\n` };
        if (command.phase_id === "synthetic.seaweed_built_binary_verified" || command.phase_id === "synthetic.seaweed_runtime_binary_verified") {
          return { exitCode: 0, stdout: `${seaweedBinarySHA256}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImageID}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_runtime_container_recorded") {
          return { exitCode: 0, stdout: `${JSON.stringify({
            ID: seaweedContainerID,
            Project: command.argv[command.argv.indexOf("--project-name") + 1],
            Service: "seaweed",
            State: "running",
            Health: "healthy",
            Name: `${command.argv[command.argv.indexOf("--project-name") + 1]}-seaweed-1`,
          })}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_runtime_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify({ container_id: seaweedContainerID, image_id: seaweedRunningImageID })}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_runtime_labels_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify({ ...JSON.parse(seaweedInspection), image_id: seaweedRunningImageID })}\n` };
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
    assert.deepEqual(Object.keys(retainedUp).sort(), [
      "command", "failed_phase_ids", "ok", "phases", "schema_version", "seaweed_runtime_proof",
      "synthetic_authority_proof", "synthetic_instance_id",
    ]);
    assert.equal(retainedUp.synthetic_instance_id, fixtureMarker.synthetic_instance_id);
    assert.deepEqual(retainedUp.synthetic_authority_proof, {
      base_sha256: composeAuthorityManifest.base_sha256,
      merged_sha256: composeAuthorityManifest.merged_sha256,
      fixture_authority_sha256: retainedUp.synthetic_authority_proof.fixture_authority_sha256,
    });
    assert.match(retainedUp.synthetic_authority_proof.fixture_authority_sha256, /^[a-f0-9]{64}$/);
    assert.deepEqual(retainedUp.seaweed_runtime_proof, {
      container_id: seaweedContainerID,
      built_image_id: seaweedImageID,
      running_image_id: seaweedRunningImageID,
      weed_binary_sha256: seaweedBinarySHA256,
    });
    assert.doesNotMatch(JSON.stringify(retainedUp), new RegExp(secrets.join("|")));
    assert.equal(JSON.stringify(retainedUp).includes(secretsRoot), false);
    assert.deepEqual(calls.map((call) => call.phase_id), [
      "synthetic.seaweed_patch_built",
      "synthetic.seaweed_patch_image_verified",
      "synthetic.seaweed_built_binary_verified",
      "synthetic.openbao_started",
      "synthetic.openbao_zero_swap_verified",
      "synthetic.openbao_initialized",
      "synthetic.storage_bootstrap_started",
      "synthetic.seaweed_bootstrap_image_verified",
      "synthetic.storage_policy_applied",
      "synthetic.storage_bootstrap_stopped",
      "synthetic.storage_bootstrap_removed",
      "synthetic.long_lived_prerequisites_started",
      "synthetic.kratos_migration_completed",
      "synthetic.kratos_started",
      "synthetic.database_baseline_completed",
      "synthetic.database_authority_completed",
      "synthetic.database_migration_completed",
      "synthetic.cache_candidate_seeded",
      "synthetic.core_started",
      "synthetic.stack_started",
      "synthetic.seaweed_runtime_container_recorded",
      "synthetic.seaweed_runtime_image_verified",
      "synthetic.seaweed_runtime_labels_verified",
      "synthetic.seaweed_runtime_binary_verified",
    ]);
    const prerequisiteStart = calls.find((call) => call.phase_id === "synthetic.long_lived_prerequisites_started");
    assert.deepEqual(prerequisiteStart.argv.slice(prerequisiteStart.argv.indexOf("--wait")), [
      "--wait", "openbao", "postgres", "seaweed", "storage-ingress", "clamd",
    ], "the isolated lifecycle must health-wait only long-lived prerequisites");
    for (const [phaseID, service] of [
      ["synthetic.kratos_migration_completed", "kratos-migrate"],
      ["synthetic.database_baseline_completed", "database-baseline"],
      ["synthetic.database_authority_completed", "database-authority"],
      ["synthetic.database_migration_completed", "database-migrate"],
    ]) {
      const oneShot = calls.find((call) => call.phase_id === phaseID);
      assert.deepEqual(oneShot.argv.slice(oneShot.argv.indexOf("run")), [
        "run", "--no-deps", "--rm", service,
      ], `${service} must be judged by its exit code`);
    }
    const kratosStart = calls.find((call) => call.phase_id === "synthetic.kratos_started");
    assert.deepEqual(kratosStart.argv.slice(kratosStart.argv.indexOf("up")), [
      "up", "--no-deps", "-d", "--wait", "kratos",
    ], "Kratos must start only after its migration completed");
    const candidateSeed = calls.find((call) => call.phase_id === "synthetic.cache_candidate_seeded");
    assert.deepEqual(candidateSeed.argv.slice(candidateSeed.argv.indexOf("run")), [
      "run", "--no-deps", "--rm", "upload-cache-candidate",
    ], "the successful one-shot candidate must be judged by its exit code instead of container health");
    const coreStart = calls.find((call) => call.phase_id === "synthetic.core_started");
    assert.deepEqual(coreStart.argv.slice(coreStart.argv.indexOf("up")), [
      "up", "--no-deps", "-d", "--wait", "core",
    ], "Core must become healthy before its public edge starts");
    const stackStart = calls.find((call) => call.phase_id === "synthetic.stack_started");
    assert.deepEqual(stackStart.argv.slice(stackStart.argv.indexOf("up")), [
      "up", "--no-deps", "-d", "--wait", "variant-cache",
    ], "the isolated lifecycle must start its edge only after Core is healthy");
    for (const command of calls) {
      if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
        assert.deepEqual(command.argv, ["image", "inspect", "--format", seaweedPatch.uploadRCSeaweedImageInspectFormat, seaweedPatch.uploadRCSeaweedPatchedImage]);
        continue;
      }
      if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
        assert.equal(command.argv[0], "run");
        assert.equal(command.argv.at(-2), seaweedImageID);
        continue;
      }
      if (command.phase_id === "synthetic.seaweed_runtime_image_verified") {
        assert.deepEqual(command.argv, [
          "container", "inspect", "--format", seaweedPatch.uploadRCSeaweedContainerInspectFormat, seaweedContainerID,
        ]);
        continue;
      }
      if (command.phase_id === "synthetic.seaweed_runtime_labels_verified") {
        assert.deepEqual(command.argv.slice(-2), [seaweedPatch.uploadRCSeaweedImageInspectFormat, seaweedRunningImageID]);
        continue;
      }
      if (command.phase_id === "synthetic.seaweed_runtime_binary_verified") {
        assert.deepEqual(command.argv, ["exec", seaweedContainerID, "sha256sum", "/usr/bin/weed"]);
        continue;
      }
      assert.ok(command.argv.includes("--project-name"));
      assert.ok(command.argv.includes("--profile"));
      assert.equal(command.argv.includes(compose), false);
      assert.equal(command.argv.includes(testCompose), false);
      const composeFileIndex = command.argv.indexOf("-f");
      assert.notEqual(composeFileIndex, -1);
      const materializedPath = command.argv[composeFileIndex + 1];
      assert.notEqual(materializedPath, join(secretsRoot, "synthetic-compose-merged.snapshot.json"));
      assert.equal(command.composeSource, readFileSync(join(secretsRoot, "synthetic-compose-merged.snapshot.json"), "utf8"));
      assert.equal(existsSync(materializedPath), false);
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
    }, { run(command) {
      const composeFileIndex = command.argv.indexOf("-f");
      downCalls.push({
        ...command,
        composeSource: composeFileIndex === -1 ? undefined : readFileSync(command.argv[composeFileIndex + 1], "utf8"),
      });
      return { exitCode: 0, stdout: "" };
    } });
    assert.equal(down.ok, true);
    assert.equal(downCalls.length, 1);
    assert.ok(downCalls[0].argv.includes("synthetic-test"));
    assert.ok(downCalls[0].argv.includes("operator-bootstrap"));
    assert.ok(downCalls[0].argv.includes("verification"));
    assert.deepEqual(downCalls[0].argv.slice(-3), ["down", "--volumes", "--remove-orphans"]);
    const downComposePath = downCalls[0].argv[downCalls[0].argv.indexOf("-f") + 1];
    assert.notEqual(downComposePath, join(secretsRoot, "synthetic-compose-base.snapshot.json"));
    assert.equal(downCalls[0].composeSource, JSON.stringify(cleanupModel) + "\n");
    assert.equal(existsSync(downComposePath), false);
    assert.equal(existsSync(secretsRoot), false);
    const retainedDown = JSON.parse(readFileSync(downReportPath, "utf8"));
    assert.equal(retainedDown.ok, true);
    assert.deepEqual(Object.keys(retainedDown).sort(), ["command", "failed_phase_ids", "ok", "phases", "schema_version", "synthetic_instance_id"]);
    assert.equal(retainedDown.synthetic_instance_id, fixtureMarker.synthetic_instance_id);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up refuses successful runtime proof when the running image labels or binary differ from the trusted build", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedInspectionFixture(seaweedPatch);
  const builtImageID = image.inspection.image_id;
  const containerID = "c".repeat(64);
  for (const mutation of ["label-mismatch", "binary-mismatch"]) {
    const parent = mkdtempSync(join(tmpdir(), "v2-029-runtime-proof-red-"));
    const secretsRoot = join(parent, "secrets");
    const artifactRoot = join(parent, "artifacts");
    mkdirSync(secretsRoot);
    mkdirSync(artifactRoot);
    try {
      const report = synthetic.executeSyntheticTestUp({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot,
        reportFile: join(artifactRoot, "rc-stack-report.json"),
        repoRoot,
      }, {
        run(command) {
          if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
            return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
            return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
          }
          if (command.phase_id === "synthetic.openbao_initialized") {
            return {
              exitCode: 0,
              stdout: JSON.stringify({
                unseal_keys_b64: ["synthetic-unseal-share-sentinel-value"],
                root_token: "synthetic-root-token-sentinel-value",
              }),
            };
          }
          if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
            return { exitCode: 0, stdout: `${builtImageID}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_runtime_container_recorded") {
            const project = command.argv[command.argv.indexOf("--project-name") + 1];
            return { exitCode: 0, stdout: `${JSON.stringify({
              ID: containerID,
              Project: project,
              Service: "seaweed",
              State: "running",
              Health: "healthy",
              Name: `${project}-seaweed-1`,
            })}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_runtime_image_verified") {
            return { exitCode: 0, stdout: `${JSON.stringify({
              container_id: containerID,
              image_id: `sha256:${"e".repeat(64)}`,
            })}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_runtime_labels_verified") {
            const inspection = structuredClone(image.inspection);
            inspection.image_id = `sha256:${"e".repeat(64)}`;
            if (mutation === "label-mismatch") inspection.labels["org.opencontainers.image.revision"] = "f".repeat(40);
            return { exitCode: 0, stdout: `${JSON.stringify(inspection)}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_runtime_binary_verified") {
            return { exitCode: 0, stdout: `${mutation === "binary-mismatch" ? "e".repeat(64) : "d".repeat(64)}  /usr/bin/weed\n` };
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
      assert.equal(report.ok, false, `${mutation}: ${JSON.stringify(report)}`);
      assert.equal("seaweed_runtime_proof" in report, false, mutation);
      assert.equal("synthetic_authority_proof" in report, false, mutation);
      assert.ok(report.failed_phase_ids.includes(
        mutation === "label-mismatch" ? "synthetic.seaweed_runtime_labels_verified" : "synthetic.seaweed_runtime_binary_verified",
      ), mutation);
    } finally {
      rmSync(parent, { recursive: true, force: true });
    }
  }
});

test("test-up records a bounded failure when successful command output throws before a phase fails", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const image = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-unrecorded-failure-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const reportFile = join(artifactRoot, "rc-stack-report.json");
  const secretSentinel = "SYNTHETIC_parse_secret_must_not_escape";
  mkdirSync(secretsRoot);
  mkdirSync(artifactRoot);
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile,
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(image.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.openbao_initialized") {
          return { exitCode: 0, stdout: `{"root_token":"${secretSentinel}"` };
        }
        return { exitCode: 0, stdout: "" };
      },
    });
    assert.equal(report.ok, false);
    assert.equal("seaweed_runtime_proof" in report, false);
    assert.equal("synthetic_authority_proof" in report, false);
    assert.deepEqual(report.failed_phase_ids, ["synthetic.lifecycle_failed"]);
    assert.deepEqual(report.phases.slice(-3).map((phase) => phase.phase_id), [
      "synthetic.lifecycle_failed", "synthetic.rollback_stack_stopped", "synthetic.rollback_secrets_removed",
    ]);
    const retained = readFileSync(reportFile, "utf8");
    assert.equal(retained.includes(secretSentinel), false);
    assert.equal(JSON.parse(retained).ok, false);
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
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.openbao_started") {
          return {
            exitCode: 17,
            stdout: `startup failure ${secretSentinel} ${secretsRoot}`,
            stderr: `dependency failed to start: container candidate-openbao-1 is unhealthy ${secretSentinel}`,
            stderrSHA256: "a".repeat(64),
          };
        }
        if (command.phase_id === "synthetic.failure_service_status") {
          return {
            exitCode: 0,
            stdout: JSON.stringify([{ State: "restarting", Health: "unhealthy", ExitCode: 1 }]),
          };
        }
        if (command.phase_id === "synthetic.failure_service_logs") {
          return {
            exitCode: 0,
            stdout: `permission denied ${secretSentinel}`,
          };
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
      ["synthetic.seaweed_built_binary_verified", 0],
      ["synthetic.openbao_started", 17],
      ["synthetic.rollback_stack_stopped", 29],
      ["synthetic.rollback_secrets_removed", 1],
    ]);
    assert.equal(existsSync(secretsRoot), true);
    assert.equal(synthetic.validateSyntheticFixtureRoot(secretsRoot, repoRoot, false), secretsRoot);
    assert.deepEqual(report.failure_diagnostic, {
      phase_id: "synthetic.openbao_started",
      stderr_sha256: "a".repeat(64),
      classification: "service:openbao:unhealthy",
      service_state: "restarting",
      service_health: "unhealthy",
      service_exit_code: 1,
      service_log_sha256: createHash("sha256").update(`permission denied ${secretSentinel}`, "utf8").digest("hex"),
      service_log_classification: "permission-denied",
    });

    const retained = readFileSync(reportPath, "utf8");
    for (const forbidden of [secretSentinel, secretsRoot, repoRoot, compose, testCompose, "startup failure", "rollback failure"]) {
      assert.equal(retained.includes(forbidden), false, forbidden);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("fixed command runner captures bounded stderr separately from stdout", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const result = synthetic.runSyntheticFixedCommand({
    phase_id: "synthetic.diagnostic.test",
    executable: process.execPath,
    argv: ["-e", "process.stdout.write('safe-out'); process.stderr.write('safe-error'); process.exit(7)"],
  });
  assert.equal(result.exitCode, 7);
  assert.equal(result.stdout, "safe-out");
  assert.equal(result.stderr, "safe-error");
  assert.match(result.stderrSHA256, /^[a-f0-9]{64}$/);
});

test("diagnostic runner timeout is bounded and cannot replace rollback", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const startedAt = Date.now();
  const result = synthetic.runSyntheticDiagnosticCommand({
    phase_id: "synthetic.diagnostic.timeout",
    executable: process.execPath,
    argv: ["-e", "setTimeout(() => {}, 60_000)"],
  }, 25);
  assert.equal(result.exitCode, 1);
  assert.ok(Date.now() - startedAt < 1_000);

  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const parent = mkdtempSync(join(tmpdir(), "v2-029-diagnostic-rollback-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  let rollbackCalled = false;
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedInspectionFixture(seaweedPatch).inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.openbao_started") {
          return { exitCode: 1, stdout: "", stderr: "container openbao is unhealthy" };
        }
        if (command.phase_id === "synthetic.rollback_stack_stopped") rollbackCalled = true;
        return { exitCode: 0, stdout: "" };
      },
      runDiagnostic() {
        throw new Error("diagnostic timeout");
      },
    });
    assert.equal(report.ok, false);
    assert.equal(rollbackCalled, true);
    assert.equal(report.phases.at(-2).phase_id, "synthetic.rollback_stack_stopped");
    assert.equal(report.phases.at(-2).ok, true);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up classifies the cache candidate allowlisted failure stage without retaining its log", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-cache-candidate-diagnostic-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.openbao_initialized") {
          return {
            exitCode: 0,
            stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
          };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
        }
        if (command.phase_id === "synthetic.cache_candidate_seeded") {
          return {
            exitCode: 1,
            stdout: "",
            stderr: "cache candidate failed stage=create\n",
          };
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

    assert.equal(report.ok, false);
    assert.equal(report.failure_diagnostic?.classification, "cache-candidate-create");
    assert.match(report.failure_diagnostic?.stderr_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.equal(report.failure_diagnostic?.service_log_classification, undefined);
    assert.equal(JSON.stringify(report).includes("cache candidate failed"), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up diagnoses cache transfer with a mounted verification test and retains only safe facts", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-cache-transfer-diagnostic-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const privateDetail = "private-provider-body-must-not-escape";
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  let buildCommand;
  let diagnosticCommand;
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.openbao_initialized") {
          return {
            exitCode: 0,
            stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
          };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
        }
        if (command.phase_id === "synthetic.cache_candidate_seeded") {
          return {
            exitCode: 1,
            stdout: "",
            stderr: "cache candidate failed stage=transfer\n",
          };
        }
        if (command.phase_id === "synthetic.cache_candidate_transfer_diagnostic_built") {
          buildCommand = command;
          return { exitCode: 0, stdout: "" };
        }
        if (command.phase_id === "synthetic.cache_candidate_transfer_diagnostic") {
          diagnosticCommand = command;
          return {
            exitCode: 1,
            stdout: "",
            stderr: `production_transfer_diagnostic_test.go:93: cache transfer diagnostic category=provider-status status=403 response_sha256=${"a".repeat(64)} response_bytes=16 truncated=false ${privateDetail}\n`,
          };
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

    assert.equal(report.ok, false);
    assert.equal(
      report.failure_diagnostic?.classification,
      "cache-candidate-transfer-diagnostic-provider-status-403",
    );
    assert.equal(report.failure_diagnostic?.cache_transfer_category, "provider-status");
    assert.equal(report.failure_diagnostic?.cache_transfer_status_code, 403);
    assert.equal(report.failure_diagnostic?.cache_transfer_response_sha256, "a".repeat(64));
    assert.equal(report.failure_diagnostic?.cache_transfer_response_bytes, 16);
    assert.equal(report.failure_diagnostic?.cache_transfer_response_truncated, false);
    assert.match(report.failure_diagnostic?.command_output_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.equal(JSON.stringify(report).includes(privateDetail), false);
    assert.ok(diagnosticCommand.argv.includes("ZAPNA_UPLOAD_RC_TRANSFER_DIAGNOSTIC=true"));
    assert.ok(
      diagnosticCommand.argv.some((value) =>
        value.includes("^TestProductionCacheTransferDiagnostic$")
        && value.includes("load_zapna_database_environment")
        && value.includes("load_zapna_upload_provider_environment")),
    );
    assert.ok(diagnosticCommand.argv.some((value) =>
      value.includes("uploadrc.test")
      && value.endsWith(":/usr/local/bin/uploadrc-diagnostic:ro")));
    assert.ok(buildCommand.argv.includes(`${join(repoRoot, "services/core")}:/workspace/services/core:ro`));
    assert.ok(buildCommand.argv.some((value) => value.endsWith("-upload-cache-candidate")));
    assert.ok(buildCommand.argv.includes("/out/uploadrc.test"));
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up classifies Kratos migration failures by causal signature without retaining stderr", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-kratos-migration-diagnostic-red-"));
  const privateDetail = "private-database-detail-must-not-escape";
  try {
    for (const [name, stderr, expected] of [
      ["connect", `dial tcp postgres:5432: connect: connection refused ${privateDetail}\n`, "kratos-database-connect-failed"],
      ["migration", `migration failed using --config /run/kratos/kratos.yaml SQLSTATE 42501 ${privateDetail}\n`, "kratos-migration-failed"],
      ["configuration", `yaml: line 17: failed to parse configuration ${privateDetail}\n`, "kratos-configuration-invalid"],
    ]) {
      const secretsRoot = join(parent, `secrets-${name}`);
      const artifactRoot = join(parent, `artifacts-${name}`);
      mkdirSync(artifactRoot, { mode: 0o700 });
      synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
      const report = synthetic.executeSyntheticTestUp({
        composePath: compose,
        composePaths: [compose, testCompose],
        secretsRoot,
        reportFile: join(artifactRoot, "report.json"),
        repoRoot,
      }, {
        run(command) {
          if (command.phase_id === "synthetic.openbao_initialized") {
            return {
              exitCode: 0,
              stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
            };
          }
          if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
            return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
          }
          if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
            return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
          }
          if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
            return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
          }
          if (command.phase_id === "synthetic.kratos_migration_completed") {
            return { exitCode: 255, stdout: stderr, stderr: "" };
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

      assert.equal(report.ok, false, name);
      assert.equal(report.failure_diagnostic?.classification, expected, name);
      assert.match(report.failure_diagnostic?.stderr_sha256 ?? "", /^[a-f0-9]{64}$/, name);
      assert.match(report.failure_diagnostic?.command_output_sha256 ?? "", /^[a-f0-9]{64}$/, name);
      assert.equal(JSON.stringify(report).includes(privateDetail), false, name);
    }
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up classifies oversized Kratos migration output without retaining raw bytes", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-kratos-migration-oversized-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const privateDetail = "private-oversized-database-detail-must-not-escape";
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  try {
    const oversizedFailure = synthetic.runSyntheticFixedCommand({
      phase_id: "synthetic.kratos_migration_completed",
      executable: process.execPath,
      argv: [
        "-e",
        `process.stderr.write(String.fromCodePoint(0x1f642).repeat(32700)); process.stderr.write(" SQLSTATE 42501 ${privateDetail}\\n"); process.exit(255);`,
      ],
    });
    assert.notEqual(oversizedFailure.exitCode, 0);
    assert.equal(oversizedFailure.stdout, "");
    assert.equal(oversizedFailure.stderr, "");

    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.openbao_initialized") {
          return {
            exitCode: 0,
            stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
          };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
        }
        if (command.phase_id === "synthetic.kratos_migration_completed") return oversizedFailure;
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

    assert.equal(report.ok, false);
    assert.equal(report.failure_diagnostic?.classification, "kratos-migration-failed");
    assert.match(report.failure_diagnostic?.stderr_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.match(report.failure_diagnostic?.command_output_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.notEqual(report.failure_diagnostic?.command_output_sha256, createHash("sha256").update("").digest("hex"));
    assert.equal(JSON.stringify(report).includes(privateDetail), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up classifies Core auth-session startup failure without retaining its log", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-core-startup-diagnostic-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const privateDetail = "+919876543210 otp=123456 private-token-must-not-escape";
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.openbao_initialized") {
          return {
            exitCode: 0,
            stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
          };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
        }
        if (command.phase_id === "synthetic.core_started") {
          return { exitCode: 1, stdout: "", stderr: "container core is unhealthy" };
        }
        if (command.phase_id === "synthetic.failure_service_status") {
          return { exitCode: 0, stdout: JSON.stringify({ State: "restarting", ExitCode: 1 }) };
        }
        if (command.phase_id === "synthetic.failure_service_logs") {
          return {
            exitCode: 0,
            stdout: `V2-026 auth session proof verifier unavailable: invalid issuer ${privateDetail}\ncore: V2-026 OTP login session runtime unavailable\n`,
          };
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

    assert.equal(report.ok, false);
    assert.equal(report.failure_diagnostic?.classification, "service:core:unhealthy");
    assert.equal(report.failure_diagnostic?.service_log_classification, "core-auth-session-runtime-unavailable");
    assert.match(report.failure_diagnostic?.service_log_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.equal(JSON.stringify(report).includes(privateDetail), false);
  } finally {
    rmSync(parent, { recursive: true, force: true });
  }
});

test("test-up classifies the storage bootstrap allowlisted failure code without retaining stderr", async () => {
  const synthetic = await import("./upload-rc-synthetic.ts");
  const seaweedPatch = await import("./upload-rc-seaweed-patch.ts");
  const seaweedImage = seaweedInspectionFixture(seaweedPatch);
  const parent = mkdtempSync(join(tmpdir(), "v2-029-storage-bootstrap-diagnostic-red-"));
  const secretsRoot = join(parent, "secrets");
  const artifactRoot = join(parent, "artifacts");
  const secretSentinel = "sensitive-provider-detail-must-not-escape";
  mkdirSync(artifactRoot, { mode: 0o700 });
  synthetic.generateSyntheticFixtureRoot(secretsRoot, repoRoot);
  try {
    const report = synthetic.executeSyntheticTestUp({
      composePath: compose,
      composePaths: [compose, testCompose],
      secretsRoot,
      reportFile: join(artifactRoot, "report.json"),
      repoRoot,
    }, {
      run(command) {
        if (command.phase_id === "synthetic.openbao_initialized") {
          return {
            exitCode: 0,
            stdout: JSON.stringify({ unseal_keys_b64: ["synthetic-unseal-share"], root_token: "synthetic-root-token" }),
          };
        }
        if (command.phase_id === "synthetic.seaweed_patch_image_verified") {
          return { exitCode: 0, stdout: `${JSON.stringify(seaweedImage.inspection)}\n` };
        }
        if (command.phase_id === "synthetic.seaweed_built_binary_verified") {
          return { exitCode: 0, stdout: `${"d".repeat(64)}  /usr/bin/weed\n` };
        }
        if (command.phase_id === "synthetic.seaweed_bootstrap_image_verified") {
          return { exitCode: 0, stdout: `${seaweedImage.imageID}\n` };
        }
        if (command.phase_id === "synthetic.storage_policy_applied") {
          return {
            exitCode: 1,
            stdout: "",
            stderr: `storage bootstrap failed: put_bucket_versioning\n${secretSentinel}\n`,
          };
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

    assert.equal(report.ok, false);
    assert.equal(report.failure_diagnostic?.classification, "storage-bootstrap-put-bucket-versioning");
    assert.match(report.failure_diagnostic?.stderr_sha256 ?? "", /^[a-f0-9]{64}$/);
    assert.equal(JSON.stringify(report).includes("storage bootstrap failed"), false);
    assert.equal(JSON.stringify(report).includes(secretSentinel), false);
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
    "synthetic.long_lived_prerequisites_started",
    "synthetic.kratos_migration_completed",
    "synthetic.kratos_started",
    "synthetic.database_baseline_completed",
    "synthetic.database_authority_completed",
    "synthetic.database_migration_completed",
    "synthetic.cache_candidate_seeded",
    "synthetic.core_started",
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

    const kratosMismatch = join(parent, "kratos-mismatch");
    cpSync(template, kratosMismatch, { recursive: true });
    writeFileSync(join(kratosMismatch, "kratos_tls_key.pem"), readFileSync(join(kratosMismatch, "openbao_tls_key.pem")));
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(kratosMismatch, repoRoot, false));

    const malformedStepUp = join(parent, "malformed-step-up");
    cpSync(template, malformedStepUp, { recursive: true });
    writeFileSync(join(malformedStepUp, "core_step_up_signing_key.json"), '{"kid":"synthetic-invalid"}\n');
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(malformedStepUp, repoRoot, false));

    const oversizedCipher = join(parent, "oversized-cipher");
    cpSync(template, oversizedCipher, { recursive: true });
    writeFileSync(join(oversizedCipher, "kratos_cipher_secret"), `${"SYNTHETIC_".padEnd(48, "x")}\n`);
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(oversizedCipher, repoRoot, false));

    for (const [name, filename, value] of [
      ["candidate", "candidate_sha", "invalid\n"],
      ["release", "release_id", "invalid\n"],
      ["salt", "migration_evidence_hash_salt", "invalid\n"],
    ]) {
      const invalid = join(parent, `invalid-${name}`);
      cpSync(template, invalid, { recursive: true });
      writeFileSync(join(invalid, filename), value);
      assert.throws(() => synthetic.validateSyntheticFixtureRoot(invalid, repoRoot, false));
    }

    const reusedCredential = join(parent, "reused-credential");
    cpSync(template, reusedCredential, { recursive: true });
    writeFileSync(join(reusedCredential, "postgres_migrator_password"), readFileSync(join(reusedCredential, "postgres_password")));
    assert.throws(() => synthetic.validateSyntheticFixtureRoot(reusedCredential, repoRoot, false));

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
      "synthetic.seaweed_built_binary_verified",
      "synthetic.openbao_started",
      "synthetic.openbao_zero_swap_verified",
      "synthetic.openbao_initialized",
      "synthetic.openbao_provisioned",
      "synthetic.storage_bootstrap_started",
      "synthetic.seaweed_bootstrap_image_verified",
      "synthetic.storage_policy_applied",
      "synthetic.storage_bootstrap_stopped",
      "synthetic.storage_bootstrap_removed",
      "synthetic.long_lived_prerequisites_started",
      "synthetic.kratos_migration_completed",
      "synthetic.kratos_started",
      "synthetic.database_baseline_completed",
      "synthetic.database_authority_completed",
      "synthetic.database_migration_completed",
      "synthetic.cache_candidate_seeded",
      "synthetic.core_started",
      "synthetic.stack_started",
      "synthetic.seaweed_runtime_container_recorded",
      "synthetic.seaweed_runtime_image_verified",
      "synthetic.seaweed_runtime_labels_verified",
      "synthetic.seaweed_runtime_binary_verified",
    ].map((phase_id) => ({ phase_id, ok: true, exit_code: 0 })),
    seaweed_runtime_proof: {
      container_id: "b".repeat(64),
      built_image_id: `sha256:${"c".repeat(64)}`,
      running_image_id: `sha256:${"d".repeat(64)}`,
      weed_binary_sha256: "e".repeat(64),
    },
    synthetic_authority_proof: {
      base_sha256: "1".repeat(64),
      merged_sha256: "2".repeat(64),
      fixture_authority_sha256: "3".repeat(64),
    },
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
    synthetic_authority_proof: { ...up.synthetic_authority_proof },
    started_at: "2026-07-14T00:00:00.000Z",
    finished_at: "2026-07-14T00:01:00.000Z",
    ok: true,
    failed_rule_ids: [],
    checks: artifacts.providerCapabilityRuleIDs.map((rule_id) => ({ rule_id, ok: true })),
    seaweed_patch: seaweedPatch.seaweedPatchEvidence(
      seaweedPatch.verifySeaweedPatchProvenance(repoRoot),
      `sha256:${"c".repeat(64)}`,
      `sha256:${"d".repeat(64)}`,
      "e".repeat(64),
    ),
    image_digests: [
      `docker.io/library/postgres:16.8-alpine@sha256:${"a".repeat(64)}`,
    ],
    command_exits: artifacts.providerCapabilityCommandIDs.map((command_id) => ({ command_id, exit_code: 0 })),
  };
  capabilities.seaweed_patch = seaweedPatch.seaweedPatchEvidence(
    seaweedPatch.verifySeaweedPatchProvenance(repoRoot),
    up.seaweed_runtime_proof.built_image_id,
    up.seaweed_runtime_proof.running_image_id,
    up.seaweed_runtime_proof.weed_binary_sha256,
  );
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

    for (const reportName of ["rc-stack-report.json", "provider-capabilities.json"]) {
      for (const field of ["base_sha256", "merged_sha256", "fixture_authority_sha256"]) {
        const source = reportName === "rc-stack-report.json" ? up : capabilities;
        writeFileSync(join(root, reportName), JSON.stringify({
          ...source,
          synthetic_authority_proof: { ...source.synthetic_authority_proof, [field]: "f".repeat(64) },
        }));
        const mismatchedAuthority = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
        assert.equal(mismatchedAuthority.ok, false, `${reportName}:${field}`);
        assert.ok(mismatchedAuthority.failed_rule_ids.includes("artifact.synthetic_authority_binding"), `${reportName}:${field}`);
        writeFileSync(join(root, reportName), JSON.stringify(source));
      }
    }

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

    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify({
      ...up,
      seaweed_runtime_proof: { ...up.seaweed_runtime_proof, weed_binary_sha256: "f".repeat(64) },
    }));
    const mismatchedRuntimeProof = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(mismatchedRuntimeProof.failed_rule_ids.includes("artifact.provider_capabilities_required"));
    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify(up));

    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify({
      ...up,
      seaweed_runtime_proof: { ...up.seaweed_runtime_proof, unexpected: true },
    }));
    const extendedRuntimeProof = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(extendedRuntimeProof.failed_rule_ids.includes("artifact.test_up_required"));
    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify(up));

    const { synthetic_authority_proof: _omittedAuthorityProof, ...upWithoutAuthorityProof } = up;
    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify(upWithoutAuthorityProof));
    const missingAuthorityProof = artifacts.verifySyntheticArtifactRoot(root, repoRoot, true);
    assert.ok(missingAuthorityProof.failed_rule_ids.includes("artifact.test_up_required"));
    writeFileSync(join(root, "rc-stack-report.json"), JSON.stringify(up));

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
