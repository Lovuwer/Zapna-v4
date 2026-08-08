import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import { mkdirSync, writeFileSync } from "node:fs";
import { chmod, mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import {
  HOST_STACK_MARKERS,
  buildOperatorHostStackPlan,
  createOperatorHostStack,
  integratedCoreLaunchCommands,
  operatorDashboardLaunchArgs,
  storageBridgeConfiguration,
  validateActorFixturePair,
  validateOperatorHostTLSPreflight,
  validateSyntheticTarget
} from "./v2-013-operator-host-stack.mjs";

test("dashboard launcher uses the built production server and keeps source-only snapshots usable", async (t) => {
  const root = await mkdtemp(join(tmpdir(), "v2-013-dashboard-launch-"));
  t.after(() => rm(root, { recursive: true, force: true }));
  assert.deepEqual(
    operatorDashboardLaunchArgs(root, 3100),
    ["pnpm", "--filter", "@zapna/operator-dashboard", "dev", "--hostname", "127.0.0.1", "--port", "3100"]
  );
  const nextRoot = join(root, "apps", "operator-dashboard", ".next");
  await mkdir(nextRoot, { recursive: true });
  await writeFile(join(nextRoot, "BUILD_ID"), "production-build-20260808\n");
  assert.deepEqual(
    operatorDashboardLaunchArgs(root, "3100"),
    ["pnpm", "--filter", "@zapna/operator-dashboard", "start", "--hostname", "127.0.0.1", "--port", "3100"]
  );
});

const providerTarget = {
  kind: "v2-029-synthetic",
  composeProject: "zapna-v2-029-synthetic-c0f3ad3ee743",
  resourceName: "zapna-v2-029-synthetic-c0f3ad3ee743-core-1",
  databaseName: "zapna_v2029_test",
  markerPath: "/var/tmp/zapna-operator-host-v2-029-report/stack.json",
  syntheticInstanceID: "syn-066899fcd3108815bb0a9058522175f2",
  marker: HOST_STACK_MARKERS.provider
};

const authTarget = {
  kind: "v2-026-disposable",
  composeProject: "v2-026-operator-host",
  resourceName: "v2-026-operator-host-kratos-1",
  coreResourceName: "v2-026-operator-host-core-live",
  evidenceEnvPath: "/home/fixture/docs/release/production-readiness/v2-026/evidence/docker-emulation/v2-026-operator-host/docker-evidence.env",
  markerPath: "/var/tmp/zapna-operator-host-markers/v2-026-operator-host.json",
  marker: HOST_STACK_MARKERS.auth
};

const actors = {
  tenantId: "11111111-1111-4111-8111-111111111111",
  storeId: "22222222-2222-4222-8222-222222222222",
  outletId: "33333333-3333-4333-8333-333333333333",
  creator: {
    actorId: "44444444-4444-4444-8444-444444444444",
    deviceBindingId: "55555555-5555-4555-8555-555555555555",
    sessionHandoffPath: "/var/tmp/zapna-v2-013-operator-host/fixture/creator.json",
    serverProofStatePath: "/var/tmp/zapna-v2-013-operator-host/fixture/creator-proof.json"
  },
  approver: {
    actorId: "66666666-6666-4666-8666-666666666666",
    deviceBindingId: "77777777-7777-4777-8777-777777777777",
    sessionHandoffPath: "/var/tmp/zapna-v2-013-operator-host/fixture/approver.json",
    serverProofStatePath: "/var/tmp/zapna-v2-013-operator-host/fixture/approver-proof.json"
  }
};

const hostOptions = {
  providerTarget: {
    ...providerTarget,
    postgresResourceName: "zapna-v2-029-synthetic-c0f3ad3ee743-postgres-1",
    secretRoot: "/var/tmp/zapna-operator-host-v2-029-secrets-20260803t1331"
  },
  authTarget,
  actors,
  sourceRoot: "/home/fixture/zapna-source",
  privateRoot: "/var/tmp/zapna-v2-013-operator-host/fixture",
  statePath: "/var/tmp/zapna-v2-013-operator-host/fixture/state.json",
  kratosPublicOrigin: "http://127.0.0.1:32778",
  storageAdvertisedOrigin: "https://storage-ingress:8333"
};

test("host target validation requires exact synthetic/test markers before mutation", () => {
  assert.equal(validateSyntheticTarget(providerTarget), true);
  assert.equal(validateSyntheticTarget(authTarget), true);
  assert.throws(() => validateSyntheticTarget({ ...providerTarget, marker: { ...providerTarget.marker, synthetic: false } }), /synthetic|marker/i);
  assert.throws(() => validateSyntheticTarget({ ...providerTarget, composeProject: "production-core" }), /synthetic|marker/i);
  assert.throws(() => validateSyntheticTarget({ ...providerTarget, databaseName: "zapna_core" }), /product database|target/i);
});

test("actor fixture validation requires two distinct tenant_member actors with independent handoffs", () => {
  assert.equal(validateActorFixturePair(actors), true);
  assert.throws(() => validateActorFixturePair({ ...actors, approver: { ...actors.approver, actorId: actors.creator.actorId } }), /distinct|actor/i);
  assert.throws(() => validateActorFixturePair({ ...actors, approver: { ...actors.approver, deviceBindingId: actors.creator.deviceBindingId } }), /distinct|device/i);
  assert.throws(() => validateActorFixturePair({ ...actors, approver: { ...actors.approver, sessionHandoffPath: actors.creator.sessionHandoffPath } }), /independent|handoff/i);
});

test("TLS preflight failure is redacted and prevents every start mutation", async () => {
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    tlsPreflight: async () => { throw new Error("certificate diagnostics must be redacted"); },
    inspect: async (target) => ({
      running: true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { calls.push("quiesce"); },
    launchIntegratedCore: async () => { calls.push("integrated"); },
    seed: async () => { calls.push("seed"); return exactSeedSummary(); },
    launchPresentation: async () => { calls.push("presentation"); return exactPresentation(); }
  }));

  await assert.rejects(() => stack.start(), /^Error: operator host TLS preflight failed$/);
  assert.deepEqual(calls, []);
});

test("TLS preflight accepts only a current CA-signed core.internal server certificate with startup headroom", async () => {
  const root = await mkdtemp(join(tmpdir(), "zapna-v2-013-tls-"));
  try {
    const valid = createTLSFixture(join(root, "valid"), "DNS:core.internal");
    const now = new Date();
    assert.equal(validateOperatorHostTLSPreflight({ tlsDirectory: valid.directory, now, startupHorizonMilliseconds: 60_000 }), true);

    const rejectedSubjectAltNames = [
      ["wildcard", "DNS:*.internal"],
      ["additional", "DNS:core.internal,DNS:extra.internal"],
      ["ip-only", "IP:127.0.0.1"],
      ["reordered", "DNS:extra.internal,DNS:core.internal"],
      ["missing", undefined]
    ];
    for (const [label, subjectAltName] of rejectedSubjectAltNames) {
      const fixture = createTLSFixture(join(root, `san-${label}`), subjectAltName);
      assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: fixture.directory, now, startupHorizonMilliseconds: 60_000 }), /operator host TLS preflight failed/);
    }

    assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: valid.directory, now: new Date(now.getTime() - 86_400_000), startupHorizonMilliseconds: 60_000 }), /operator host TLS preflight failed/);
    assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: valid.directory, now: new Date(now.getTime() + 8 * 86_400_000), startupHorizonMilliseconds: 60_000 }), /operator host TLS preflight failed/);
    assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: valid.directory, now, startupHorizonMilliseconds: 8 * 86_400_000 }), /operator host TLS preflight failed/);

    const shortLivedCA = createTLSFixture(join(root, "short-lived-ca"), "DNS:core.internal", { caDays: 1 });
    assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: shortLivedCA.directory, now: new Date(now.getTime() + 2 * 86_400_000), startupHorizonMilliseconds: 60_000 }), /operator host TLS preflight failed/);

    const anotherCA = createTLSFixture(join(root, "another-ca"), "DNS:core.internal");
    await writeFile(join(valid.directory, "ca.pem"), await readFile(join(anotherCA.directory, "ca.pem")), { mode: 0o600 });
    assert.throws(() => validateOperatorHostTLSPreflight({ tlsDirectory: valid.directory, now, startupHorizonMilliseconds: 60_000 }), /operator host TLS preflight failed/);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("stack plan has one product database, one integrated Core, exact guards, and no migration helper or broad grant", () => {
  const plan = buildOperatorHostStackPlan(hostOptions);
  assert.equal(plan.productDatabase, providerTarget.databaseName);
  assert.equal(plan.integratedCore.count, 1);
  assert.deepEqual(plan.integratedCore.databaseTargets, [providerTarget.databaseName]);
  assert.deepEqual(plan.guards.upload, {
    "uploads.stock_sheet.enabled": true,
    "uploads.fresh_produce_sheet.enabled": true,
    "uploads.scan.enforce": true,
    "uploads.emergency_pause": false
  });
  assert.deepEqual(plan.guards.mapping, {
    "mapping.suggestions.enabled": true,
    "mapping.profile.activation.enabled": true,
    "mapping.emergency_stop": false,
    "mapping.gemini.enabled": false
  });
  assert.deepEqual(plan.guards.parser, {
    "import.parser.enabled": true,
    "import.parser.xlsx.enabled": true,
    "import.parser.safe_raw_values.enabled": true,
    "import.parser.emergency_stop": false
  });
  assert.equal(plan.commands.some((command) => /host_migrate_fixture|migrat(e|ion)|GRANT .* ON (TABLE|SEQUENCE)/i.test(command)), false);
  assert.equal(plan.cleanupMode, "explicit");
  assert.deepEqual(plan.integratedCore.launchCommands.map((command) => command.slice(0, 2)), [
    ["docker", "create"],
    ["docker", "network"],
    ["docker", "network"],
    ["docker", "start"]
  ]);
  assert.equal(plan.integratedCore.launchCommands[0].includes("v2-026-operator-host-core"), true);
  assert.equal(plan.integratedCore.launchCommands[0].includes("com.zapna.host-schema=v2-013.operator-host.v1"), true);
  assert.throws(
    () => buildOperatorHostStackPlan({ ...hostOptions, integratedCore: { command: ["sh", "-c", "anything"] } }),
    /arbitrary|integrated Core configuration/i
  );
  assert.throws(
    () => buildOperatorHostStackPlan({ ...hostOptions, integratedCore: { image: "unreviewed-image" } }),
    /image|integrated Core configuration/i
  );
  assert.throws(
    () => buildOperatorHostStackPlan({ ...hostOptions, command: ["sh", "-c", "anything"] }),
    /arbitrary operator host configuration/i
  );
});

test("storage bridge targets the provider internal S3 endpoint", () => {
  const configuration = storageBridgeConfiguration("https://storage-ingress:8333");
  assert.match(configuration, /reverse_proxy https:\/\/storage-ingress:8333/);
  assert.doesNotMatch(configuration, /storage-ingress:443/);
  assert.throws(
    () => storageBridgeConfiguration("https://untrusted-storage.example:8333"),
    /storage ingress endpoint/i
  );
});

test("storage bridge publishes through a non-internal network before joining provider storage", () => {
  const plan = buildOperatorHostStackPlan(hostOptions);
  const [create, connect, start] = plan.integratedCore.storageBridgeCommands;
  const networkIndex = create.indexOf("--network");
  const publishIndex = create.indexOf("--publish");
  assert.equal(create[networkIndex + 1], "bridge");
  assert.equal(create[publishIndex + 1], "127.0.0.1:31990:8080");
  assert.deepEqual(connect, [
    "docker",
    "network",
    "connect",
    "zapna-v2-029-synthetic-c0f3ad3ee743_storage-client",
    "v2-013-operator-host-storage-bridge"
  ]);
  assert.deepEqual(start, ["docker", "start", "v2-013-operator-host-storage-bridge"]);
});

test("integrated Core launches the captured provider image rather than a mutable auth tag", () => {
  const plan = buildOperatorHostStackPlan(hostOptions);
  const imageID = `sha256:${"a".repeat(64)}`;
  const providerEntrypoint = ["/bin/sh", "/usr/local/bin/run-core-service.sh"];
  const [create, ...rest] = integratedCoreLaunchCommands(plan, imageID, providerEntrypoint);
  assert.deepEqual(
    create.slice(create.indexOf("--entrypoint")),
    ["--entrypoint", "/bin/sh", imageID, "/usr/local/bin/run-core-service.sh"]
  );
  assert.equal(create.includes("v2-026-operator-host-core"), false);
  for (const secret of [
    "postgres_app_password",
    "upload_provider_environment",
    "upload_variant_origin_token",
    "catalog_read_cursor_secret"
  ]) {
    assert.ok(create.some((value) => value.includes(`dst=/run/secrets/${secret},readonly`)));
  }
  assert.deepEqual(rest, plan.integratedCore.launchCommands.slice(1));
  assert.throws(() => integratedCoreLaunchCommands(plan, "mutable-tag", providerEntrypoint), /image/i);
  assert.throws(() => integratedCoreLaunchCommands(plan, imageID, ["/usr/local/bin/core"]), /entrypoint/i);
});

test("lifecycle launches the integrated Core before seeding and starts both proxies only after exact authority assertions", async () => {
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName === hostOptions.providerTarget.resourceName
        ? !calls.includes("provider-stop")
        : true,
      healthy: true,
      marker: target.resourceName === hostOptions.providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { calls.push("provider-stop"); },
    restoreProvider: async () => { calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => {
      calls.push("seed");
      return exactSeedSummary();
    },
    launchPresentation: async () => {
      calls.push("presentation-start");
      return { creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } };
    },
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));
  const started = await stack.start();
  assert.equal(started.status, "running");
  assert.equal(started.originalCore.running, true);
  assert.deepEqual(calls.slice(0, 4), ["provider-stop", "integrated-start", "seed", "presentation-start"]);
  assert.equal((await stack.status()).status, "running");
  const stopped = await stack.stop();
  assert.equal(stopped.status, "stopped");
  assert.equal(calls.indexOf("presentation-stop") < calls.indexOf("integrated-remove"), true);
  assert.equal(calls.includes("provider-start"), true);
});

test("start, status, and stop preserve lifecycle state across CLI process boundaries", async () => {
  const calls = [];
  const retryFlags = [];
  let persisted;
  let providerRunning = true;
  const dependencies = {
    inspectBindings: async () => exactBindings(),
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectIntegrated: async () => integratedIdentity("5"),
    quiesceProvider: async () => { providerRunning = false; calls.push("provider-stop"); },
    restoreProvider: async () => { providerRunning = true; calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async ({ retryAuthorized }) => {
      retryFlags.push(retryAuthorized);
      return exactSeedSummary();
    },
    launchPresentation: async () => ({ creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } }),
    stopPresentation: async () => {},
    presentationStatus: async () => true,
    authReady: async () => {},
    tlsPreflight: async () => true,
    prepareEnvironment: async () => ({}),
    geminiReady: async () => false,
    sleep: async () => {},
    loadState: () => persisted ? structuredClone(persisted) : undefined,
    saveState: (value) => { persisted = structuredClone(value); }
  };

  assert.equal((await createOperatorHostStack(hostOptions, dependencies).start()).status, "running");
  assert.equal((await createOperatorHostStack(hostOptions, dependencies).status()).status, "running");
  assert.equal((await createOperatorHostStack(hostOptions, dependencies).stop()).status, "stopped");
  assert.equal(calls.includes("provider-start"), true);
  assert.equal((await createOperatorHostStack(hostOptions, dependencies).start()).status, "running");
  assert.deepEqual(retryFlags, [false, true]);
});

test("startup failure removes only the partial integrated Core before restoring the original Core", async () => {
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName !== providerTarget.resourceName || !calls.includes("provider-stop"),
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName ? providerTarget.marker : target.resourceName === authTarget.resourceName ? authTarget.marker : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { calls.push("provider-stop"); },
    restoreProvider: async () => { calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => { calls.push("seed"); throw new Error("seed failed"); },
    launchPresentation: async () => { calls.push("presentation-start"); },
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));
  await assert.rejects(() => stack.start(), /seed failed|startup/i);
  assert.equal(calls.indexOf("integrated-remove") < calls.indexOf("provider-start"), true);
  assert.equal((await stack.status()).status, "failed");
});

test("integrated cleanup is armed before a partial launch promise rejects", async () => {
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName !== providerTarget.resourceName || !calls.includes("provider-stop"),
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { calls.push("provider-stop"); },
    restoreProvider: async () => { calls.push("provider-start"); },
    launchIntegratedCore: async () => {
      calls.push("integrated-created");
      throw new Error("network attach failed");
    },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => exactSeedSummary(),
    launchPresentation: async () => ({ creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } }),
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));

  await assert.rejects(() => stack.start(), /network attach failed/);
  assert.equal(calls.indexOf("integrated-remove") > calls.indexOf("integrated-created"), true);
  assert.equal(calls.indexOf("integrated-remove") < calls.indexOf("provider-start"), true);
});

test("caught presentation failure records a safe stage and authorizes exact retry", async () => {
  let persisted;
  let providerRunning = true;
  let presentationAttempts = 0;
  const retryFlags = [];
  const dependencies = {
    inspectBindings: async () => exactBindings(),
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    authReady: async () => {},
    tlsPreflight: async () => true,
    quiesceProvider: async () => { providerRunning = false; },
    restoreProvider: async () => { providerRunning = true; },
    prepareEnvironment: async ({ retryAuthorized }) => ({ retryAuthorized }),
    launchIntegratedCore: async () => {},
    removeIntegratedCore: async () => {},
    seed: async ({ retryAuthorized }) => {
      retryFlags.push(retryAuthorized === true);
      return exactSeedSummary();
    },
    launchPresentation: async () => {
      presentationAttempts += 1;
      if (presentationAttempts === 1) throw new Error("presentation failed");
      return { creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } };
    },
    stopPresentation: async () => {},
    presentationStatus: async () => true,
    geminiReady: async () => false,
    sleep: async () => {},
    loadState: () => persisted ? structuredClone(persisted) : undefined,
    saveState: (value) => { persisted = structuredClone(value); },
    scrubPrivateState: () => {}
  };

  await assert.rejects(() => createOperatorHostStack(hostOptions, dependencies).start(), /presentation failed/);
  assert.equal(persisted.status, "failed");
  assert.equal(persisted.failureStage, "presentation");
  assert.equal("error" in persisted, false);
  const recovered = await createOperatorHostStack(hostOptions, dependencies).start();
  assert.equal(recovered.status, "running");
  assert.deepEqual(retryFlags, [false, true]);
});

test("capability authority provenance or expiry violation fails before presentation", async () => {
  const summary = exactSeedSummary();
  summary.authority_assertions.capability_authority_violations = 1;
  let presentationStarted = false;
  let providerRunning = true;
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { providerRunning = false; },
    restoreProvider: async () => { providerRunning = true; },
    launchIntegratedCore: async () => {},
    removeIntegratedCore: async () => {},
    seed: async () => summary,
    launchPresentation: async () => {
      presentationStarted = true;
      return { creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } };
    },
    stopPresentation: async () => {},
    geminiReady: async () => false,
    sleep: async () => {}
  }));

  await assert.rejects(() => stack.start(), /authority assertions/i);
  assert.equal(presentationStarted, false);
});

test("checked-in launcher resolves the ignored config without a hidden environment variable", async () => {
  const source = await readFile(new URL("./v2-013-operator-host-stack.mjs", import.meta.url), "utf8");
  assert.match(source, /resolve\(process\.cwd\(\), "\.codex-local", "operator-host-config\.json"\)/);
  assert.match(source, /ZAPNA_OPERATOR_HOST_MODE:\s*"1"/);
});

test("immutable target bindings flow to every preparation and provider mutation boundary", async () => {
  const source = await readFile(new URL("./v2-013-operator-host-stack.mjs", import.meta.url), "utf8");
  assert.match(
    source,
    /defaultRestoreProvider[\s\S]{0,250}!originalCore\) return[\s\S]{0,250}originalCore\.running[\s\S]{0,250}"docker", "start"[\s\S]{0,250}else[\s\S]{0,250}"docker", "stop"[\s\S]{0,250}originalCore\.resourceID/
  );
  const calls = [];
  let providerRunning = true;
  const bindings = exactBindings();
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectBindings: async () => bindings,
    prepareEnvironment: async ({ bindings: observed }) => {
      assert.deepEqual(observed, bindings);
      calls.push("prepare");
      return {};
    },
    quiesceProvider: async (_plan, resourceID) => {
      assert.equal(resourceID, bindings.providerCore.resourceID);
      providerRunning = false;
      calls.push("quiesce");
    },
    restoreProvider: async (_plan, original) => {
      assert.equal(original.resourceID, bindings.providerCore.resourceID);
      providerRunning = true;
      calls.push("restore");
    },
    launchIntegratedCore: async ({ bindings: observed }) => {
      assert.deepEqual(observed, bindings);
    },
    removeIntegratedCore: async () => {},
    seed: async ({ bindings: observed }) => {
      assert.deepEqual(observed, bindings);
      return exactSeedSummary();
    },
    launchPresentation: async () => ({ creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } }),
    stopPresentation: async () => {},
    geminiReady: async () => ({ enabled: false, model: "" }),
    sleep: async () => {}
  }));

  assert.equal((await stack.start()).status, "running");
  assert.deepEqual(calls, ["prepare", "quiesce"]);
  await stack.stop();
  assert.deepEqual(calls, ["prepare", "quiesce", "restore"]);
});

test("persisted host state rejects unknown keys and non-allowlisted failure stages", async () => {
  await mkdir("/var/tmp/zapna-v2-013-operator-host", { recursive: true });
  const root = await mkdtemp("/var/tmp/zapna-v2-013-operator-host/state-");
  const options = {
    ...hostOptions,
    privateRoot: root,
    statePath: join(root, "state.json"),
    actors: {
      ...actors,
      creator: {
        ...actors.creator,
        sessionHandoffPath: join(root, "creator.json"),
        serverProofStatePath: join(root, "creator-proof.json")
      },
      approver: {
        ...actors.approver,
        sessionHandoffPath: join(root, "approver.json"),
        serverProofStatePath: join(root, "approver-proof.json")
      }
    }
  };
  const base = {
    schemaVersion: "v2-013.operator-host-state.v3",
    runId: "v2-013-operator-host",
    status: "failed",
    originalCore: { running: true, healthy: true, resourceID: "a".repeat(64) },
    integratedCore: { resourceName: "v2-013-operator-host-core-integrated" },
    providerTarget: {
      composeProject: providerTarget.composeProject,
      resourceName: providerTarget.resourceName
    },
    authTarget: {
      composeProject: authTarget.composeProject,
      resourceName: authTarget.resourceName
    },
    bindings: exactBindings(),
    fixtureFingerprint: "b".repeat(64),
    failureStage: "presentation",
    provider: { enabled: false, model: "" }
  };
  try {
    await writeFile(options.statePath, JSON.stringify({ ...base, error: "secret-bearing detail" }), { mode: 0o600 });
    await chmod(options.statePath, 0o600);
    assert.throws(() => createOperatorHostStack(options), /state is invalid/i);
    await writeFile(options.statePath, JSON.stringify({ ...base, failureStage: "database" }), { mode: 0o600 });
    await chmod(options.statePath, 0o600);
    assert.throws(() => createOperatorHostStack(options), /state is invalid/i);
    await writeFile(options.statePath, JSON.stringify({
      ...base,
      status: "running",
      failureStage: undefined,
      presentation: { secret: "raw-session-token" },
      provider: { enabled: true, model: "secret=leak" }
    }), { mode: 0o600 });
    await chmod(options.statePath, 0o600);
    assert.throws(() => createOperatorHostStack(options), /state is invalid/i);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("failed stale recovery remains starting and cannot authorize convergence", async () => {
  let persisted = {
    status: "starting",
    originalCore: { running: true, healthy: true, resourceID: "1".repeat(64) },
    integratedCore: integratedIdentity("5"),
    bindings: exactBindings(),
    presentation: undefined,
    provider: { enabled: false, model: "" },
    fixtureFingerprint: fixtureFingerprint(),
    startupStage: "seed"
  };
  let prepareCalls = 0;
  const mismatched = exactBindings();
  mismatched.providerCore.resourceID = "9".repeat(64);
  const dependencies = {
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    loadState: () => structuredClone(persisted),
    saveState: (value) => { persisted = structuredClone(value); },
    inspect: async (target) => ({
      running: true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectBindings: async () => mismatched,
    prepareEnvironment: async () => { prepareCalls += 1; return {}; },
    stopPresentation: async () => {},
    removeIntegratedCore: async () => {},
    restoreProvider: async () => {},
    scrubPrivateState: async () => {}
  };

  await assert.rejects(() => createOperatorHostStack(hostOptions, dependencies).start(), /recovery target authority changed/i);
  assert.equal(persisted.status, "starting");
  assert.equal(persisted.startupStage, "seed");
  await assert.rejects(() => createOperatorHostStack(hostOptions, dependencies).start(), /recovery target authority changed/i);
  assert.equal(prepareCalls, 0);
});

test("stale presentation recovery discovers supervisor markers before cleanup", async () => {
  const discovered = {
    dashboard: supervisorIdentity("dashboard", 41),
    creator: supervisorIdentity("creator", 42)
  };
  let persisted = {
    status: "starting",
    originalCore: { running: true, healthy: true, resourceID: "1".repeat(64) },
    integratedCore: integratedIdentity("5"),
    bindings: exactBindings(),
    presentation: undefined,
    provider: { enabled: false, model: "" },
    fixtureFingerprint: fixtureFingerprint(),
    startupStage: "presentation"
  };
  let stopped;
  let providerRunning = true;
  const stack = createOperatorHostStack(hostOptions, {
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    loadState: () => structuredClone(persisted),
    saveState: (value) => { persisted = structuredClone(value); },
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectBindings: async () => exactBindings(),
    discoverPresentation: async () => discovered,
    stopPresentation: async ({ presentation }) => { stopped = structuredClone(presentation); },
    cleanupPresentationMarkers: async () => {},
    removeIntegratedCore: async () => {},
    restoreProvider: async () => {},
    scrubPrivateState: async () => {},
    authReady: async () => {},
    tlsPreflight: async () => true,
    geminiReady: async () => ({ enabled: false, model: "" }),
    prepareEnvironment: async () => ({}),
    quiesceProvider: async () => { providerRunning = false; },
    restoreProvider: async () => { providerRunning = true; },
    launchIntegratedCore: async () => { throw new Error("stop after recovery"); }
  });

  await assert.rejects(() => stack.start(), /stop after recovery/);
  assert.deepEqual(stopped, discovered);
});

test("authority fingerprints include immutable Docker resource IDs", async () => {
  const source = await readFile(new URL("./v2-013-operator-host-stack.mjs", import.meta.url), "utf8");
  assert.match(source, /const resourceID = requireContainerID\(observed\.resourceID\)/);
  assert.equal(
    [...source.matchAll(/authorityFingerprint:\s*sha256\(JSON\.stringify\(\{\s*resourceID,/g)].length,
    3
  );
  assert.match(source, /legacyBindingsMatch[\s\S]{0,900}resourceID/);
});

test("a persisted pre-ID fingerprint upgrades only with the same immutable resource bindings", async () => {
  const currentBindings = exactBindings();
  currentBindings.providerCore.authorityFingerprint = "provider-fingerprint-with-id";
  currentBindings.authKratos.authorityFingerprint = "auth-fingerprint-with-id";
  let persisted = {
    status: "running",
    originalCore: { running: true, healthy: true, resourceID: "1".repeat(64) },
    integratedCore: integratedIdentity("5"),
    bindings: exactBindings(),
    presentation: exactPresentation(),
    provider: { enabled: false, model: "" },
    fixtureFingerprint: fixtureFingerprint()
  };
  const stack = createOperatorHostStack(hostOptions, {
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    loadState: () => structuredClone(persisted),
    saveState: (value) => { persisted = structuredClone(value); },
    inspect: async (target) => ({
      running: target.resourceName !== providerTarget.resourceName,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      legacyAuthorityFingerprint: target.resourceName === authTarget.resourceName
        ? "auth-fingerprint"
        : "provider-fingerprint",
      authorityFingerprint: target.resourceName === authTarget.resourceName
        ? "auth-fingerprint-with-id"
        : "provider-fingerprint-with-id"
    }),
    inspectIntegrated: async () => integratedIdentity("5"),
    inspectBindings: async () => structuredClone(currentBindings),
    presentationStatus: async () => true
  });

  assert.equal((await stack.start()).status, "running");
  assert.deepEqual(persisted.bindings, currentBindings);
});

test("the exact legacy failed state requires a read-only fixture proof before retry convergence", async () => {
  await mkdir("/var/tmp/zapna-v2-013-operator-host", { recursive: true });
  const root = await mkdtemp("/var/tmp/zapna-v2-013-operator-host/legacy-");
  const options = {
    ...hostOptions,
    privateRoot: root,
    statePath: join(root, "state.json"),
    actors: {
      ...actors,
      creator: {
        ...actors.creator,
        sessionHandoffPath: join(root, "creator.json"),
        serverProofStatePath: join(root, "creator-proof.json")
      },
      approver: {
        ...actors.approver,
        sessionHandoffPath: join(root, "approver.json"),
        serverProofStatePath: join(root, "approver-proof.json")
      }
    }
  };
  const legacy = {
    schemaVersion: "v2-013.operator-host-state.v2",
    runId: "v2-013-operator-host",
    status: "failed",
    originalCore: { running: true, healthy: true },
    integratedCore: { resourceName: "v2-013-operator-host-core-integrated" },
    providerTarget: {
      composeProject: providerTarget.composeProject,
      resourceName: providerTarget.resourceName
    },
    authTarget: {
      composeProject: authTarget.composeProject,
      resourceName: authTarget.resourceName
    },
    bindings: {
      provider: {
        composeProject: providerTarget.composeProject,
        resourceName: providerTarget.resourceName,
        resourceID: "1".repeat(64),
        markerPath: providerTarget.markerPath,
        authorityFingerprint: "provider-fingerprint"
      },
      auth: {
        composeProject: authTarget.composeProject,
        resourceName: authTarget.resourceName,
        resourceID: "4".repeat(64),
        markerPath: authTarget.markerPath,
        authorityFingerprint: "auth-fingerprint"
      }
    },
    provider: { enabled: false, model: "" }
  };
  let providerRunning = true;
  let proofCalls = 0;
  let seededRetry;
  try {
    const unboundLegacy = structuredClone(legacy);
    delete unboundLegacy.bindings.provider.resourceID;
    delete unboundLegacy.bindings.auth.resourceID;
    await writeFile(options.statePath, JSON.stringify(unboundLegacy), { mode: 0o600 });
    await chmod(options.statePath, 0o600);
    assert.throws(
      () => createOperatorHostStack(options),
      /state is invalid/i
    );
    await writeFile(options.statePath, JSON.stringify(legacy), { mode: 0o600 });
    await chmod(options.statePath, 0o600);
    const stack = createOperatorHostStack(options, {
      acquireStartLease: () => ({ release: () => {} }),
      releaseStartLease: (lease) => lease.release(),
      inspect: async (target) => ({
        running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
        healthy: true,
        marker: target.resourceName === providerTarget.resourceName
          ? providerTarget.marker
          : target.resourceName === authTarget.resourceName
            ? authTarget.marker
            : HOST_STACK_MARKERS.integrated,
        authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
      }),
      inspectBindings: async () => exactBindings(),
      authReady: async () => {},
      tlsPreflight: async () => true,
      geminiReady: async () => ({ enabled: false, model: "" }),
      prepareEnvironment: async () => ({ seedEnvironment: { ZAPNA_V2026_OPERATOR_RETRY: "0" } }),
      verifyLegacyRetry: async () => { proofCalls += 1; },
      quiesceProvider: async () => { providerRunning = false; },
      restoreProvider: async () => { providerRunning = true; },
      launchIntegratedCore: async () => {},
      removeIntegratedCore: async () => {},
      seed: async ({ retryAuthorized, prepared }) => {
        seededRetry = retryAuthorized;
        assert.equal(prepared.seedEnvironment.ZAPNA_V2026_OPERATOR_RETRY, "1");
        return exactSeedSummary();
      },
      launchPresentation: async () => exactPresentation(options),
      stopPresentation: async () => {},
      presentationStatus: async () => true,
      scrubPrivateState: () => {},
      sleep: async () => {}
    });
    assert.equal((await stack.start()).status, "running");
    assert.equal(proofCalls, 1);
    assert.equal(seededRetry, true);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("an atomic live start lease rejects a concurrent launcher and replaces a dead owner", async () => {
  const module = await import("./v2-013-operator-host-stack.mjs");
  const root = await mkdtemp("/var/tmp/zapna-v2-013-lease-");
  const leasePath = join(root, "start-lease");
  try {
    const first = module.acquireOperatorHostStartLease(leasePath, "v2-013-operator-host");
    assert.throws(
      () => module.acquireOperatorHostStartLease(leasePath, "v2-013-operator-host"),
      /start already active/i
    );
    module.releaseOperatorHostStartLease(first);
    await mkdir(leasePath, { mode: 0o700 });
    await writeFile(join(leasePath, "owner.json"), JSON.stringify({
      pid: 2147483000,
      startTime: "1",
      commandDigest: "c".repeat(64),
      runId: "v2-013-operator-host"
    }), { mode: 0o600 });
    const replacement = module.acquireOperatorHostStartLease(leasePath, "v2-013-operator-host");
    module.releaseOperatorHostStartLease(replacement);
  } finally {
    await rm(root, { recursive: true, force: true });
  }
});

test("startup failure reports cleanup leaks while still attempting provider restoration", async () => {
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName !== providerTarget.resourceName || !calls.includes("provider-stop"),
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { calls.push("provider-stop"); },
    restoreProvider: async () => { calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); throw new Error("docker unavailable"); },
    seed: async () => { throw new Error("seed failed"); },
    launchPresentation: async () => ({ creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } }),
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));
  await assert.rejects(() => stack.start(), /seed failed; cleanup incomplete: integrated host/);
  assert.equal(calls.includes("provider-start"), true);
  assert.equal((await stack.status()).status, "starting");
  const integratedStartsBeforeRecovery = calls.filter((call) => call === "integrated-start").length;
  await assert.rejects(() => stack.start(), /recovery failed; cleanup incomplete: integrated host/);
  assert.equal(calls.filter((call) => call === "integrated-start").length, integratedStartsBeforeRecovery);
});

test("status tears down the owned integrated host if the original provider Core resumes", async () => {
  let providerRunning = true;
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName ? providerTarget.marker : target.resourceName === authTarget.resourceName ? authTarget.marker : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    quiesceProvider: async () => { providerRunning = false; },
    restoreProvider: async () => { providerRunning = true; },
    launchIntegratedCore: async () => {},
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => exactSeedSummary(),
    launchPresentation: async () => ({ creator: { pid: 11 }, approver: { pid: 12 }, dashboard: { pid: 13 } }),
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));
  assert.equal((await stack.start()).status, "running");
  providerRunning = true;
  assert.equal((await stack.status()).status, "failed");
  assert.deepEqual(calls, ["presentation-stop", "integrated-remove"]);
});

test("status reconciles stored running state when the retained integrated Core is stopped", async () => {
  let providerRunning = true;
  let integratedRunning = true;
  const calls = [];
  const stack = createOperatorHostStack(hostOptions, withMemoryState({
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectIntegrated: async () => ({
      running: integratedRunning,
      healthy: integratedRunning,
      marker: HOST_STACK_MARKERS.integrated,
      authorityFingerprint: "integrated-fingerprint"
    }),
    quiesceProvider: async () => { providerRunning = false; },
    restoreProvider: async () => { providerRunning = true; calls.push("provider-start"); },
    launchIntegratedCore: async () => {},
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => exactSeedSummary(),
    launchPresentation: async () => exactPresentation(),
    presentationStatus: async () => true,
    stopPresentation: async () => { calls.push("presentation-stop"); },
    geminiReady: async () => false,
    sleep: async () => {}
  }));

  assert.equal((await stack.start()).status, "running");
  integratedRunning = false;
  const reconciled = await stack.status();
  assert.equal(reconciled.status, "failed");
  assert.equal(reconciled.failureStage, "recovery");
  assert.deepEqual(calls, ["presentation-stop", "integrated-remove", "provider-start"]);
});

test("same-label integrated Core replacement fails closed before retained-state cleanup or fresh startup", async () => {
  let persisted;
  let providerRunning = true;
  let integrated = integratedIdentity("5");
  const calls = [];
  const dependencies = {
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectIntegrated: async () => integrated,
    inspectBindings: async () => exactBindings(),
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    authReady: async () => {},
    tlsPreflight: async () => { calls.push("tls"); },
    prepareEnvironment: async () => { calls.push("prepare"); return {}; },
    quiesceProvider: async () => { providerRunning = false; calls.push("quiesce"); },
    restoreProvider: async () => { providerRunning = true; calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => { calls.push("seed"); return exactSeedSummary(); },
    launchPresentation: async () => { calls.push("presentation-start"); return exactPresentation(); },
    discoverPresentation: async ({ presentation }) => presentation,
    stopPresentation: async () => { calls.push("presentation-stop"); },
    cleanupPresentationMarkers: async () => {},
    presentationStatus: async () => true,
    geminiReady: async () => ({ enabled: false, model: "" }),
    sleep: async () => {},
    loadState: () => persisted ? structuredClone(persisted) : undefined,
    saveState: (value) => { persisted = structuredClone(value); },
    scrubPrivateState: async () => { calls.push("scrub"); }
  };

  assert.equal((await createOperatorHostStack(hostOptions, dependencies).start()).status, "running");
  integrated = integratedIdentity("6");
  calls.length = 0;

  await assert.rejects(
    () => createOperatorHostStack(hostOptions, dependencies).start(),
    /integrated Core immutable resource changed/
  );
  assert.deepEqual(calls, []);
});

test("start recovers an absent retained integrated Core before TLS or fresh startup mutation", async () => {
  let persisted;
  let providerRunning = true;
  let integratedPresent = true;
  const calls = [];
  const dependencies = {
    inspect: async (target) => ({
      running: target.resourceName === providerTarget.resourceName ? providerRunning : true,
      healthy: true,
      marker: target.resourceName === providerTarget.resourceName
        ? providerTarget.marker
        : target.resourceName === authTarget.resourceName
          ? authTarget.marker
          : HOST_STACK_MARKERS.integrated,
      authorityFingerprint: target.resourceName === authTarget.resourceName ? "auth-fingerprint" : "provider-fingerprint"
    }),
    inspectIntegrated: async () => integratedPresent
      ? {
          running: true,
          healthy: true,
          marker: HOST_STACK_MARKERS.integrated,
          authorityFingerprint: "integrated-fingerprint"
        }
      : undefined,
    inspectBindings: async () => exactBindings(),
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    authReady: async () => {},
    tlsPreflight: async () => {
      calls.push("tls");
      if (!integratedPresent) throw new Error("expired");
    },
    prepareEnvironment: async () => { calls.push("prepare"); return {}; },
    quiesceProvider: async () => { providerRunning = false; calls.push("quiesce"); },
    restoreProvider: async () => { providerRunning = true; calls.push("provider-start"); },
    launchIntegratedCore: async () => { calls.push("integrated-start"); },
    removeIntegratedCore: async () => { calls.push("integrated-remove"); },
    seed: async () => { calls.push("seed"); return exactSeedSummary(); },
    launchPresentation: async () => { calls.push("presentation-start"); return exactPresentation(); },
    discoverPresentation: async ({ presentation }) => presentation,
    stopPresentation: async () => { calls.push("presentation-stop"); },
    cleanupPresentationMarkers: async () => {},
    presentationStatus: async () => true,
    geminiReady: async () => ({ enabled: false, model: "" }),
    sleep: async () => {},
    loadState: () => persisted ? structuredClone(persisted) : undefined,
    saveState: (value) => { persisted = structuredClone(value); },
    scrubPrivateState: async () => { calls.push("scrub"); }
  };

  assert.equal((await createOperatorHostStack(hostOptions, dependencies).start()).status, "running");
  integratedPresent = false;
  calls.length = 0;

  await assert.rejects(
    () => createOperatorHostStack(hostOptions, dependencies).start(),
    /^Error: operator host TLS preflight failed$/
  );
  assert.deepEqual(calls, [
    "presentation-stop",
    "integrated-remove",
    "provider-start",
    "scrub",
    "tls"
  ]);
});

function exactSeedSummary() {
  return {
    product_database: providerTarget.databaseName,
    tenant_id: actors.tenantId,
    store_id: actors.storeId,
    outlet_id: actors.outletId,
    actor_separation: true,
    actors: {
      creator: { actor_id: actors.creator.actorId, device_binding_id: actors.creator.deviceBindingId, role: "creator" },
      approver: { actor_id: actors.approver.actorId, device_binding_id: actors.approver.deviceBindingId, role: "approver" }
    },
    authority_assertions: {
      actors: 2,
      devices: 2,
      actor_device_pairs: 2,
      capability_authority_violations: 0,
      wildcards: 0,
      scope: 1,
      upload_guards: 4,
      mapping_guards: 4,
      parser_guards: 4,
      creator_capability_set: [
        "auth.session.context", "upload.request", "upload.finalize.request",
        "upload.metadata_read", "import.parser.parse.start",
        "import.parser.parse.read", "mapping.run.create", "mapping.run.read",
        "mapping.suggestion.review", "mapping.profile.create",
        "mapping.profile.read", "catalog.import.run.create",
        "catalog.import.run.read", "catalog.import.validate",
        "catalog.import.decision.write", "catalog.import.approve",
        "catalog.import.apply", "catalog.import.repair",
        "commercial.configuration.read", "commercial.configuration.activate",
        "mapping.profile.activate", "mapping.profile.revoke"
      ],
      approver_capability_set: [
        "auth.session.context", "upload.request", "upload.finalize.request",
        "upload.metadata_read", "import.parser.parse.start",
        "import.parser.parse.read", "mapping.run.create", "mapping.run.read",
        "mapping.suggestion.review", "mapping.profile.create",
        "mapping.profile.read", "catalog.import.run.create",
        "catalog.import.run.read", "catalog.import.validate",
        "catalog.import.decision.write", "catalog.import.approve",
        "catalog.import.apply", "catalog.import.repair",
        "commercial.configuration.read", "commercial.configuration.activate"
      ],
      upload_guard_values: {
        "uploads.stock_sheet.enabled": true,
        "uploads.fresh_produce_sheet.enabled": true,
        "uploads.scan.enforce": true,
        "uploads.emergency_pause": false
      },
      mapping_guard_values: {
        "mapping.suggestions.enabled": true,
        "mapping.profile.activation.enabled": true,
        "mapping.emergency_stop": false,
        "mapping.gemini.enabled": false
      },
      parser_guard_values: {
        "import.parser.enabled": true,
        "import.parser.xlsx.enabled": true,
        "import.parser.safe_raw_values.enabled": true,
        "import.parser.emergency_stop": false
      },
      creator_actor_id: actors.creator.actorId,
      approver_actor_id: actors.approver.actorId,
      creator_device_binding_id: actors.creator.deviceBindingId,
      approver_device_binding_id: actors.approver.deviceBindingId,
      tenant_id: actors.tenantId,
      store_id: actors.storeId,
      outlet_id: actors.outletId
    }
  };
}

function exactBindings() {
  return {
    providerCore: {
      composeProject: providerTarget.composeProject,
      resourceName: providerTarget.resourceName,
      resourceID: "1".repeat(64),
      authorityFingerprint: "provider-fingerprint"
    },
    providerPostgres: {
      composeProject: providerTarget.composeProject,
      resourceName: hostOptions.providerTarget.postgresResourceName,
      resourceID: "2".repeat(64)
    },
    authCore: {
      composeProject: authTarget.composeProject,
      resourceName: authTarget.coreResourceName,
      resourceID: "3".repeat(64)
    },
    authKratos: {
      composeProject: authTarget.composeProject,
      resourceName: authTarget.resourceName,
      resourceID: "4".repeat(64),
      authorityFingerprint: "auth-fingerprint"
    }
  };
}

function integratedIdentity(character) {
  return {
    resourceID: character.repeat(64),
    authorityFingerprint: `integrated-fingerprint-${character}`,
    running: true,
    healthy: true,
    marker: HOST_STACK_MARKERS.integrated
  };
}

function fixtureFingerprint() {
  return createHash("sha256").update(JSON.stringify({
    tenantId: actors.tenantId,
    storeId: actors.storeId,
    outletId: actors.outletId,
    creatorActorId: actors.creator.actorId,
    creatorDeviceBindingId: actors.creator.deviceBindingId,
    approverActorId: actors.approver.actorId,
    approverDeviceBindingId: actors.approver.deviceBindingId
  })).digest("hex");
}

function supervisorIdentity(role, pid) {
  return {
    schemaVersion: "v2-013.operator-host-supervisor.v1",
    runId: "v2-013-operator-host",
    role,
    pid,
    startTime: String(pid * 10),
    commandDigest: String(pid).padStart(64, "0"),
    markerPath: `/var/tmp/zapna-v2-013-operator-host/fixture/${role}-supervisor.marker.json`
  };
}

function exactPresentation(options = hostOptions) {
  const root = options.privateRoot;
  return {
    dashboard: { ...supervisorIdentity("dashboard", 41), markerPath: join(root, "dashboard-supervisor.marker.json") },
    creator: { ...supervisorIdentity("creator", 42), markerPath: join(root, "creator-supervisor.marker.json") },
    approver: { ...supervisorIdentity("approver", 43), markerPath: join(root, "approver-supervisor.marker.json") },
    health: {
      dashboard: "http://127.0.0.1:3100/operator/imports",
      creator: "http://127.0.0.1:3110/operator/imports",
      approver: "http://127.0.0.1:3111/operator/imports"
    }
  };
}

function withMemoryState(dependencies) {
  let persisted;
  return {
    authReady: async () => {},
    tlsPreflight: async () => true,
    inspectBindings: async () => exactBindings(),
    inspectIntegrated: async () => integratedIdentity("5"),
    acquireStartLease: () => ({ release: () => {} }),
    releaseStartLease: (lease) => lease.release(),
    prepareEnvironment: async () => ({}),
    presentationStatus: async () => true,
    ...dependencies,
    loadState: () => persisted ? structuredClone(persisted) : undefined,
    saveState: (value) => { persisted = structuredClone(value); },
    scrubPrivateState: () => {}
  };
}

function createTLSFixture(directory, subjectAltName, { caDays = 3650, serverDays = 7 } = {}) {
  const caKey = join(directory, "ca.key");
  const caCertificate = join(directory, "ca.pem");
  const serverKey = join(directory, "server.key");
  const serverRequest = join(directory, "server.csr");
  const serverCertificate = join(directory, "server.pem");
  const extensions = join(directory, "server.ext");
  mkdirSync(directory, { recursive: true, mode: 0o700 });
  runOpenSSL([
    "req", "-x509", "-newkey", "rsa:2048", "-nodes",
    "-keyout", caKey, "-out", caCertificate,
    "-days", String(caDays),
    "-subj", "/CN=Zapna disposable CA",
    "-addext", "basicConstraints=critical,CA:TRUE",
    "-addext", "keyUsage=critical,keyCertSign,cRLSign"
  ]);
  runOpenSSL(["req", "-newkey", "rsa:2048", "-nodes", "-keyout", serverKey, "-out", serverRequest, "-subj", "/CN=core.internal"]);
  writeFileSync(extensions, [
    "basicConstraints=critical,CA:FALSE",
    "keyUsage=critical,digitalSignature,keyEncipherment",
    "extendedKeyUsage=serverAuth",
    ...(subjectAltName === undefined ? [] : [`subjectAltName=${subjectAltName}`]),
    ""
  ].join("\n"), { mode: 0o600 });
  runOpenSSL([
    "x509", "-req", "-in", serverRequest,
    "-CA", caCertificate, "-CAkey", caKey, "-CAcreateserial",
    "-out", serverCertificate, "-days", String(serverDays), "-extfile", extensions
  ]);
  return { directory };
}

function runOpenSSL(arguments_) {
  const result = spawnSync("openssl", arguments_, { encoding: "utf8" });
  assert.equal(result.status, 0, result.stderr || "openssl failed");
}
