import { createHash, randomBytes, X509Certificate } from "node:crypto";
import { spawn } from "node:child_process";
import {
  chmodSync,
  closeSync,
  lstatSync,
  mkdirSync,
  openSync,
  readFileSync,
  renameSync,
  rmSync,
  unlinkSync,
  writeFileSync
} from "node:fs";
import { dirname, isAbsolute, join, normalize, resolve } from "node:path";
import { pathToFileURL } from "node:url";

export const HOST_STACK_MARKERS = Object.freeze({
  provider: Object.freeze({ schema_version: "v2-029.synthetic-fixture.v1", synthetic: true }),
  auth: Object.freeze({ schema_version: "v2-026.disposable-fixture.v1", synthetic: true }),
  integrated: Object.freeze({ schema_version: "v2-013.operator-host.v1", synthetic: true })
});

const HOST_PLAN_SCHEMA = "v2-013.operator-host-stack-plan.v2";
const HOST_STATE_SCHEMA = "v2-013.operator-host-state.v3";
const SUPERVISOR_CONFIG_SCHEMA = "v2-013.operator-host-supervisor-config.v1";
const SUPERVISOR_STATE_SCHEMA = "v2-013.operator-host-supervisor.v1";
const STARTUP_STAGES = Object.freeze([
  "preflight", "prepare", "quiesce", "integrated-core", "seed", "presentation"
]);
const FAILURE_STAGES = Object.freeze([...STARTUP_STAGES, "recovery"]);
const INTEGRATED_IMAGE = "v2-026-operator-host-core";
const STORAGE_BRIDGE_IMAGE = "caddy:2.11.4-alpine@sha256:98eb57d882ccd5213d1688764db10c1ca2c58a1ca3a6717a3411ad798f7a423a";
const DEFAULT_RUN_ID = "v2-013-operator-host";
const PROVIDER_REPORT_SCHEMA = "v2-029.operator.v1";
const MAPPING_SERVICE_ACTOR_ID = "88888888-8888-4888-8888-888888888888";
const OPERATOR_HOST_TLS_NAME = "core.internal";
const OPERATOR_HOST_TLS_PREFLIGHT_ERROR = "operator host TLS preflight failed";
const DEFAULT_TLS_STARTUP_HORIZON_MILLISECONDS = 5 * 60 * 1_000;

const DEFAULT_GUARDS = Object.freeze({
  upload: Object.freeze({
    "uploads.stock_sheet.enabled": true,
    "uploads.fresh_produce_sheet.enabled": true,
    "uploads.scan.enforce": true,
    "uploads.emergency_pause": false
  }),
  mapping: Object.freeze({
    "mapping.suggestions.enabled": true,
    "mapping.profile.activation.enabled": true,
    "mapping.emergency_stop": false,
    "mapping.gemini.enabled": false
  }),
  parser: Object.freeze({
    "import.parser.enabled": true,
    "import.parser.xlsx.enabled": true,
    "import.parser.safe_raw_values.enabled": true,
    "import.parser.emergency_stop": false
  })
});

const OPERATOR_CAPABILITIES = Object.freeze([
  "auth.session.context",
  "upload.request",
  "upload.finalize.request",
  "upload.metadata_read",
  "import.parser.parse.start",
  "import.parser.parse.read",
  "mapping.run.create",
  "mapping.run.read",
  "mapping.suggestion.review",
  "mapping.profile.create",
  "mapping.profile.read",
  "catalog.import.run.create",
  "catalog.import.run.read",
  "catalog.import.validate",
  "catalog.import.decision.write",
  "catalog.import.approve",
  "catalog.import.apply",
  "catalog.import.repair",
  "commercial.configuration.read",
  "commercial.configuration.activate"
]);

const OWNER_CAPABILITIES = Object.freeze([
  ...OPERATOR_CAPABILITIES,
  "mapping.profile.activate",
  "mapping.profile.revoke"
]);

export function validateSyntheticTarget(target) {
  if (!isRecord(target) || !isSafeName(target.composeProject) || !isSafeName(target.resourceName) || !isRecord(target.marker)) {
    throw new Error("synthetic target marker is invalid");
  }
  const expected = target.kind === "v2-029-synthetic"
    ? HOST_STACK_MARKERS.provider
    : target.kind === "v2-026-disposable"
      ? HOST_STACK_MARKERS.auth
      : target.kind === "v2-013-integrated"
        ? HOST_STACK_MARKERS.integrated
        : undefined;
  if (!expected || !exactMarker(target.marker, expected)) throw new Error("synthetic target marker is invalid");
  if (target.kind === "v2-029-synthetic") {
    if (
      !/^zapna-v2-029-synthetic-[a-z0-9-]{8,63}$/.test(target.composeProject) ||
      !target.resourceName.startsWith(`${target.composeProject}-`) ||
      target.databaseName !== "zapna_v2029_test" ||
      !isPrivateWorkerPath(target.markerPath) ||
      typeof target.syntheticInstanceID !== "string" ||
      !/^syn-[a-f0-9]{32}$/.test(target.syntheticInstanceID)
    ) throw new Error("synthetic product target is invalid");
  } else if (target.kind === "v2-026-disposable") {
    if (
      !/^v2-026-operator-host(?:-[a-z0-9-]{1,32})?$/.test(target.composeProject) ||
      !target.resourceName.startsWith(`${target.composeProject}-`) ||
      !isPrivateWorkerPath(target.markerPath)
    ) throw new Error("disposable auth target is invalid");
  } else if (
    !/^v2-013-operator-host(?:-[a-z0-9-]{1,32})?$/.test(target.composeProject) ||
    !target.resourceName.startsWith(`${target.composeProject}-`)
  ) {
    throw new Error("integrated host target is invalid");
  }
  return true;
}

export const validateSyntheticResource = validateSyntheticTarget;

export function storageBridgeConfiguration(endpoint) {
  let target;
  try {
    target = new URL(endpoint);
  } catch {
    throw new Error("storage ingress endpoint is invalid");
  }
  if (
    target.protocol !== "https:" ||
    target.hostname !== "storage-ingress" ||
    target.username ||
    target.password ||
    target.pathname !== "/" ||
    target.search ||
    target.hash
  ) throw new Error("storage ingress endpoint is invalid");
  return [
    ":8080 {",
    `  reverse_proxy ${target.origin} {`,
    "    header_up Host storage-ingress",
    "    transport http {",
    "      tls_server_name storage-ingress",
    "      tls_trust_pool file /run/secrets/internal_ca_cert",
    "    }",
    "  }",
    "}",
    ""
  ].join("\n");
}

export function operatorDashboardLaunchArgs(sourceRoot, port) {
  const buildIDPath = join(sourceRoot, "apps", "operator-dashboard", ".next", "BUILD_ID");
  let command = "dev";
  try {
    const buildID = readFileSync(buildIDPath, "utf8").trim();
    if (lstatSync(buildIDPath).isFile() && /^[A-Za-z0-9_-]{8,128}$/.test(buildID)) command = "start";
  } catch {
    // A source-only snapshot remains usable through the existing development host.
  }
  return ["pnpm", "--filter", "@zapna/operator-dashboard", command, "--hostname", "127.0.0.1", "--port", String(port)];
}

export function validateActorFixturePair(value) {
  if (!isRecord(value) || !isUUID(value.tenantId) || !isUUID(value.storeId) || !isUUID(value.outletId)) {
    throw new Error("operator actor scope is invalid");
  }
  const creator = validateActor(value.creator, "creator");
  const approver = validateActor(value.approver, "approver");
  if (creator.actorId === approver.actorId) throw new Error("creator and approver actors must be distinct");
  if (creator.deviceBindingId === approver.deviceBindingId) throw new Error("creator and approver devices must be distinct");
  if (
    creator.sessionHandoffPath === approver.sessionHandoffPath ||
    creator.serverProofStatePath === approver.serverProofStatePath
  ) throw new Error("creator and approver handoffs must be independent");
  for (const actor of [creator, approver]) {
    if (actor.actorType !== undefined && actor.actorType !== "tenant_member") throw new Error("operator actor type must be tenant_member");
    if (actor.capabilities?.some((capability) => capability === "*" || capability.includes("*"))) {
      throw new Error("wildcard actor capability is forbidden");
    }
  }
  return true;
}

export function buildOperatorHostStackPlan(options = {}) {
  const allowedOptions = new Set([
    "providerTarget", "authTarget", "actors", "runId", "privateRoot", "statePath",
    "sourceRoot", "integratedCore", "corePort", "dashboardPort", "creatorPort",
    "approverPort", "storageBridgePort", "kratosPublicOrigin",
    "storageAdvertisedOrigin", "gemini"
  ]);
  if (!isRecord(options) || Object.keys(options).some((key) => !allowedOptions.has(key))) {
    throw new Error("arbitrary operator host configuration is forbidden");
  }
  validateSyntheticTarget(options.providerTarget);
  validateSyntheticTarget(options.authTarget);
  validateActorFixturePair(options.actors);
  const runId = requireRunID(options.runId ?? DEFAULT_RUN_ID);
  const privateRoot = requirePrivateRoot(options.privateRoot ?? `/var/tmp/zapna-v2-013-operator-host/${runId}`);
  const statePath = requireChildPath(options.statePath ?? join(privateRoot, "state.json"), privateRoot, "operator host state");
  const sourceRoot = requireSourceRoot(options.sourceRoot);
  const providerTarget = normalizeProviderTarget(options.providerTarget);
  const authTarget = normalizeAuthTarget(options.authTarget);
  const actors = normalizeActors(options.actors, privateRoot);
  const integratedOptions = options.integratedCore ?? {};
  if (!isRecord(integratedOptions) || Object.keys(integratedOptions).some((key) => !["name", "image"].includes(key))) {
    throw new Error("arbitrary integrated Core configuration is forbidden");
  }
  if (integratedOptions.image !== undefined && integratedOptions.image !== INTEGRATED_IMAGE) {
    throw new Error("integrated Core image is invalid");
  }
  const integratedName = integratedOptions.name ?? "v2-013-operator-host-core-integrated";
  if (!/^v2-013-operator-host-core-[a-z0-9-]{3,48}$/.test(integratedName)) throw new Error("integrated Core name is invalid");
  const integratedTarget = {
    kind: "v2-013-integrated",
    composeProject: "v2-013-operator-host",
    resourceName: integratedName,
    runId,
    marker: HOST_STACK_MARKERS.integrated
  };
  validateSyntheticTarget(integratedTarget);
  const corePort = requirePort(options.corePort ?? "32956", "Core");
  const dashboardPort = requirePort(options.dashboardPort ?? "3100", "dashboard");
  const creatorPort = requirePort(options.creatorPort ?? "3110", "creator proxy");
  const approverPort = requirePort(options.approverPort ?? "3111", "approver proxy");
  const storageBridgePort = requirePort(options.storageBridgePort ?? "31990", "storage bridge");
  const ports = [corePort, dashboardPort, creatorPort, approverPort, storageBridgePort];
  if (new Set(ports).size !== ports.length) throw new Error("operator host ports must be distinct");
  const kratosPublicOrigin = requireLoopbackOrigin(options.kratosPublicOrigin, "Kratos public origin");
  const storageAdvertisedOrigin = requireHTTPSOrigin(options.storageAdvertisedOrigin, "storage advertised origin");
  const storageOrigin = `http://127.0.0.1:${storageBridgePort}`;
  const dashboardOrigin = `http://127.0.0.1:${dashboardPort}`;
  const coreOrigin = `http://127.0.0.1:${corePort}`;
  const creatorOrigin = `http://127.0.0.1:${creatorPort}`;
  const approverOrigin = `http://127.0.0.1:${approverPort}`;
  const privatePaths = {
    root: privateRoot,
    state: statePath,
    coreEnvironment: join(privateRoot, "integrated-core.env"),
    storageBridgeConfig: join(privateRoot, "storage-bridge.Caddyfile"),
    creatorApprovalKey: join(privateRoot, "creator-approval.key"),
    approverApprovalKey: join(privateRoot, "approver-approval.key"),
    integratedCoreLog: join(privateRoot, "integrated-core.log"),
    seedLog: join(privateRoot, "seed.log"),
    dashboardLog: join(privateRoot, "dashboard.log"),
    creatorProxyLog: join(privateRoot, "creator-proxy.log"),
    approverProxyLog: join(privateRoot, "approver-proxy.log"),
    startLease: join(privateRoot, "start-lease"),
    dashboardSupervisorConfig: join(privateRoot, "dashboard-supervisor.json"),
    creatorSupervisorConfig: join(privateRoot, "creator-supervisor.json"),
    approverSupervisorConfig: join(privateRoot, "approver-supervisor.json"),
    dashboardSupervisorMarker: join(privateRoot, "dashboard-supervisor.marker.json"),
    creatorSupervisorMarker: join(privateRoot, "creator-supervisor.marker.json"),
    approverSupervisorMarker: join(privateRoot, "approver-supervisor.marker.json")
  };
  for (const [key, path] of Object.entries(privatePaths)) {
    if (key !== "root") requireChildPath(path, privateRoot, "operator host private path");
  }
  const authNetwork = `${authTarget.composeProject}_default`;
  const dataNetwork = `${providerTarget.composeProject}_data`;
  const storageNetwork = `${providerTarget.composeProject}_storage-client`;
  const storageBridgeName = "v2-013-operator-host-storage-bridge";
  const createCore = [
    "docker", "create",
    "--name", integratedName,
    "--label", "com.zapna.synthetic=true",
    "--label", `com.zapna.host-schema=${HOST_STACK_MARKERS.integrated.schema_version}`,
    "--label", `com.zapna.host-run=${runId}`,
    "--label", "com.docker.compose.project=v2-013-operator-host",
    "--label", "com.docker.compose.service=core",
    "--restart", "unless-stopped",
    "--env-file", privatePaths.coreEnvironment,
    "--network", authNetwork,
    "--publish", `127.0.0.1:${corePort}:8080`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/postgres_app_password,dst=/run/secrets/postgres_app_password,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/upload_provider_environment,dst=/run/secrets/upload_provider_environment,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/upload_variant_origin_token,dst=/run/secrets/upload_variant_origin_token,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/catalog_read_cursor_secret,dst=/run/secrets/catalog_read_cursor_secret,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/upload_s3_credentials,dst=/run/secrets/upload_s3_credentials,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/internal_ca_cert.pem,dst=/run/secrets/internal_ca_cert,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/upload_storage_ref_keyring.json,dst=/run/secrets/upload_storage_ref_keyring,readonly`,
    "--mount", `type=bind,src=${authTarget.tlsDirectory},dst=/run/v2-026-tls,readonly`,
    "--tmpfs", "/run/variant-origin-spool:rw,noexec,nosuid,size=128m,mode=0700",
    "--health-cmd", "wget -q -O - http://127.0.0.1:8080/health",
    "--health-interval", "3s",
    "--health-timeout", "3s",
    "--health-retries", "40",
    INTEGRATED_IMAGE
  ];
  const createStorageBridge = [
    "docker", "create",
    "--name", storageBridgeName,
    "--label", "com.zapna.synthetic=true",
    "--label", `com.zapna.host-schema=${HOST_STACK_MARKERS.integrated.schema_version}`,
    "--label", `com.zapna.host-run=${runId}`,
    "--label", "com.docker.compose.project=v2-013-operator-host",
    "--label", "com.docker.compose.service=storage-bridge",
    "--network", "bridge",
    "--publish", `127.0.0.1:${storageBridgePort}:8080`,
    "--mount", `type=bind,src=${privatePaths.storageBridgeConfig},dst=/etc/caddy/Caddyfile,readonly`,
    "--mount", `type=bind,src=${providerTarget.secretRoot}/internal_ca_cert.pem,dst=/run/secrets/internal_ca_cert,readonly`,
    STORAGE_BRIDGE_IMAGE,
    "caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"
  ];
  const launchCommands = [
    createCore,
    ["docker", "network", "connect", dataNetwork, integratedName],
    ["docker", "network", "connect", storageNetwork, integratedName],
    ["docker", "start", integratedName]
  ];
  const storageBridgeCommands = [
    createStorageBridge,
    ["docker", "network", "connect", storageNetwork, storageBridgeName],
    ["docker", "start", storageBridgeName]
  ];
  const seedCommand = [
    "node", "--experimental-strip-types", "scripts/launch/v2-026-docker-evidence.ts",
    "--seed-hosted-operator-only", "--run-id", runId, "--core-port", corePort
  ];
  const gemini = normalizeGeminiConfiguration(options.gemini);
  const guards = {
    upload: { ...DEFAULT_GUARDS.upload },
    mapping: { ...DEFAULT_GUARDS.mapping },
    parser: { ...DEFAULT_GUARDS.parser }
  };
  const plan = {
    schemaVersion: HOST_PLAN_SCHEMA,
    runId,
    sourceRoot,
    productDatabase: providerTarget.databaseName,
    productDatabaseTarget: providerTarget,
    providerTarget,
    authTarget,
    integratedTarget,
    storageBridgeTarget: {
      composeProject: "v2-013-operator-host",
      resourceName: storageBridgeName,
      service: "storage-bridge",
      marker: HOST_STACK_MARKERS.integrated
    },
    integratedCore: {
      count: 1,
      name: integratedName,
      image: INTEGRATED_IMAGE,
      databaseTargets: [providerTarget.databaseName],
      launchCommands,
      storageBridgeCommands
    },
    seedCommand,
    actors,
    capabilities: { creator: [...OWNER_CAPABILITIES], approver: [...OPERATOR_CAPABILITIES] },
    guards,
    gemini,
    origins: { core: coreOrigin, dashboard: dashboardOrigin, creator: creatorOrigin, approver: approverOrigin, kratos: kratosPublicOrigin, storage: storageOrigin, storageAdvertised: storageAdvertisedOrigin },
    networks: { auth: authNetwork, data: dataNetwork, storage: storageNetwork },
    ports: { core: corePort, dashboard: dashboardPort, creator: creatorPort, approver: approverPort, storageBridge: storageBridgePort },
    privatePaths,
    cleanupMode: "explicit",
    commands: [
      `docker stop ${providerTarget.resourceName}`,
      ...launchCommands.map((command) => command.join(" ")),
      ...storageBridgeCommands.map((command) => command.join(" ")),
      seedCommand.join(" ")
    ]
  };
  if (plan.commands.some((command) => /host_migrate_fixture|\bGRANT\b|\bmigration(?:s|_)?\b/i.test(command))) {
    throw new Error("operator host plan contains forbidden authority");
  }
  return deepFreeze(plan);
}

export const buildHostStackPlan = buildOperatorHostStackPlan;

export function createOperatorHostStack(options, dependencies = {}) {
  const plan = buildOperatorHostStackPlan(options);
  const inspect = dependencies.inspect ?? defaultInspect;
  const inspectIntegrated = dependencies.inspectIntegrated ?? (
    dependencies.inspect
      ? (() => inspect(plan.integratedTarget))
      : (() => defaultInspectIntegratedOptional(plan))
  );
  const inspectBindings = dependencies.inspectBindings ?? defaultInspectBindings;
  const authReady = dependencies.authReady ?? defaultAuthReady;
  const quiesceProvider = dependencies.quiesceProvider ?? defaultQuiesceProvider;
  const restoreProvider = dependencies.restoreProvider ?? defaultRestoreProvider;
  const prepareEnvironment = dependencies.prepareEnvironment ?? defaultPrepareEnvironment;
  const launchIntegratedCore = dependencies.launchIntegratedCore ?? defaultLaunchIntegratedCore;
  const removeIntegratedCore = dependencies.removeIntegratedCore ?? defaultRemoveIntegratedCore;
  const seed = dependencies.seed ?? defaultSeed;
  const launchPresentation = dependencies.launchPresentation ?? defaultLaunchPresentation;
  const stopPresentation = dependencies.stopPresentation ?? defaultStopPresentation;
  const discoverPresentation = dependencies.discoverPresentation ?? defaultDiscoverPresentation;
  const cleanupPresentationMarkers = dependencies.cleanupPresentationMarkers ?? defaultCleanupPresentationMarkers;
  const presentationStatus = dependencies.presentationStatus ?? defaultPresentationStatus;
  const geminiReady = dependencies.geminiReady ?? defaultGeminiReady;
  const verifyLegacyRetry = dependencies.verifyLegacyRetry ?? defaultVerifyLegacyRetry;
  const readTLSFile = dependencies.readTLSFile ?? readFileSync;
  const currentTime = dependencies.currentTime ?? (() => new Date());
  const tlsStartupHorizonMilliseconds = dependencies.tlsStartupHorizonMilliseconds ?? DEFAULT_TLS_STARTUP_HORIZON_MILLISECONDS;
  const tlsPreflight = dependencies.tlsPreflight ?? validateOperatorHostTLSPreflight;
  const sleep = dependencies.sleep ?? ((milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds)));
  const loadState = dependencies.loadState ?? (() => readStackState(plan.privatePaths.state, plan));
  const saveState = dependencies.saveState ?? ((value) => writeStackState(plan.privatePaths.state, plan, value));
  const scrubPrivateState = dependencies.scrubPrivateState ?? (() => scrubPlanPrivateState(plan));
  const acquireStartLease = dependencies.acquireStartLease ?? acquireOperatorHostStartLease;
  const releaseStartLease = dependencies.releaseStartLease ?? releaseOperatorHostStartLease;
  const fixtureFingerprint = operatorFixtureFingerprint(plan);
  let state = loadState() ?? initialState(plan);
  let startPromise;
  const persist = () => saveState(snapshotState(state));

  async function start() {
    if (startPromise) return startPromise;
    startPromise = (async () => {
      let presentation;
      let integratedAttempted = false;
      let providerMutationAttempted = false;
      let originalCore;
      let bindings;
      let failureStage = "preflight";
      let recoveringInterruptedStart = false;
      let lease;
      try {
        lease = acquireStartLease(plan.privatePaths.startLease, plan.runId);
        if (state.status === "running") {
          const retained = await assessRunning();
          if (retained) return snapshotState(state);
        }
        if (state.status === "starting") {
          recoveringInterruptedStart = true;
          await recoverInterruptedStart();
          recoveringInterruptedStart = false;
        }

        const priorState = snapshotState(state);
        const provider = await inspect(plan.providerTarget);
        const auth = await inspect(plan.authTarget);
        assertObservedTarget(provider, plan.providerTarget.marker, "provider Core", true);
        assertObservedTarget(auth, plan.authTarget.marker, "auth resource", true);
        bindings = await inspectBindings(plan, provider, auth);
        assertTargetBindings(bindings, plan);
        await authReady(plan, bindings);
        try {
          await tlsPreflight({
            tlsDirectory: plan.authTarget.tlsDirectory,
            now: currentTime(),
            startupHorizonMilliseconds: tlsStartupHorizonMilliseconds,
            readTLSFile
          });
        } catch {
          throw new Error(OPERATOR_HOST_TLS_PREFLIGHT_ERROR);
        }
        state = {
          ...initialState(plan),
          status: "starting",
          fixtureFingerprint,
          startupStage: failureStage
        };
        persist();
        const priorStateAllowsRetry =
          priorState?.status === "stopped" ||
          (
            priorState?.status === "failed" &&
            (
              priorState.failureStage !== "recovery" ||
              priorState.recoveredFromStartup === true
            )
          );
        let retryAuthorized =
          priorStateAllowsRetry &&
          priorState.fixtureFingerprint === fixtureFingerprint &&
          bindingsMatchWithFingerprintUpgrade(priorState.bindings, bindings, provider, auth);
        const legacyRetryCandidate =
          priorState?.legacyFailedState === true &&
          legacyBindingsMatch(priorState.legacyBindings, plan, bindings, provider, auth);
        originalCore = {
          running: provider.running === true,
          healthy: provider.healthy === true,
          resourceID: bindings.providerCore.resourceID
        };
        state = {
          ...state,
          originalCore,
          bindings
        };
        persist();

        failureStage = "prepare";
        state = { ...state, startupStage: failureStage };
        persist();
        const providerConfiguration = await geminiReady(plan);
        const prepared = await prepareEnvironment({
          plan,
          providerConfiguration,
          bindings,
          retryAuthorized
        });
        if (legacyRetryCandidate) {
          await verifyLegacyRetry({ plan, prepared, bindings });
          if (!isRecord(prepared.seedEnvironment)) {
            throw new Error("operator host legacy retry environment is invalid");
          }
          prepared.seedEnvironment.ZAPNA_V2026_OPERATOR_RETRY = "1";
          retryAuthorized = true;
        }

        failureStage = "quiesce";
        state = { ...state, startupStage: failureStage };
        persist();
        if (provider.running === true) {
          providerMutationAttempted = true;
          await quiesceProvider(plan, bindings.providerCore.resourceID);
        }
        const stoppedProvider = await inspect(plan.providerTarget);
        assertObservedTarget(stoppedProvider, plan.providerTarget.marker, "provider Core", false);
        assertObservedResourceID(stoppedProvider, bindings.providerCore.resourceID, "provider Core");
        if (stoppedProvider.running !== false) throw new Error("original provider Core did not quiesce");

        failureStage = "integrated-core";
        state = { ...state, startupStage: failureStage };
        persist();
        integratedAttempted = true;
        await launchIntegratedCore({ plan, prepared, bindings });
        await waitForIntegratedCore(plan, inspect, sleep);
        const launchedIntegrated = await inspectIntegrated();
        if (launchedIntegrated !== undefined) {
          assertObservedTarget(launchedIntegrated, plan.integratedTarget.marker, "integrated Core", true);
        }
        const stillStopped = await inspect(plan.providerTarget);
        assertObservedTarget(stillStopped, plan.providerTarget.marker, "provider Core", false);
        assertObservedResourceID(stillStopped, bindings.providerCore.resourceID, "provider Core");
        if (stillStopped.running !== false) throw new Error("two product Core schedulers became active");
        state = {
          ...state,
          integratedCore: integratedCoreStateRecord(plan, launchedIntegrated)
        };
        persist();
        const guards = {
          upload: { ...plan.guards.upload },
          mapping: { ...plan.guards.mapping, "mapping.gemini.enabled": providerConfiguration.enabled === true },
          parser: { ...plan.guards.parser }
        };

        failureStage = "seed";
        state = { ...state, startupStage: failureStage };
        persist();
        const seeded = await seed({
          plan,
          prepared,
          actors: plan.actors,
          guards,
          bindings,
          retryAuthorized
        });
        assertExactSeedSummary(seeded, plan, guards);

        failureStage = "presentation";
        state = { ...state, startupStage: failureStage };
        persist();
        presentation = await launchPresentation({ plan, prepared });
        if (!isRecord(presentation) || !isRecord(presentation.creator) || !isRecord(presentation.approver) || !isRecord(presentation.dashboard)) {
          throw new Error("operator host presentation did not start");
        }
        state = {
          ...state,
          status: "running",
          presentation: snapshotState(presentation),
          provider: { enabled: providerConfiguration.enabled === true, model: providerConfiguration.model ?? "" },
          startupStage: undefined,
          failureStage: undefined,
          recoveredFromStartup: undefined
        };
        persist();
        return snapshotState(state);
      } catch (error) {
        if (recoveringInterruptedStart) throw error;
        const cleanupFailures = [];
        if (failureStage !== "preflight") {
          await runCleanupStep(cleanupFailures, "presentation", () =>
            stopOwnedPresentation(presentation ?? state.presentation));
        }
        if (integratedAttempted) {
          await runCleanupStep(cleanupFailures, "integrated host", () => removeIntegratedCore(plan, state.integratedCore));
        }
        if (providerMutationAttempted && originalCore) {
          await runCleanupStep(cleanupFailures, "provider restore", () => restoreProvider(plan, originalCore));
        }
        if (failureStage !== "preflight") {
          await runCleanupStep(cleanupFailures, "private state", async () => scrubPrivateState());
        }
        const cleanupIncomplete = cleanupFailures.length > 0;
        state = {
          ...state,
          status: cleanupIncomplete ? "starting" : "failed",
          fixtureFingerprint,
          startupStage: cleanupIncomplete ? failureStage : undefined,
          failureStage: cleanupIncomplete ? undefined : failureStage,
          recoveredFromStartup: undefined,
          presentation: cleanupFailures.includes("presentation")
            ? (presentation ?? state.presentation)
            : undefined
        };
        try {
          persist();
        } catch {
          cleanupFailures.push("state record");
        }
        throw cleanupFailureError(error, cleanupFailures, "operator host startup failed");
      } finally {
        if (lease) releaseStartLease(lease);
        startPromise = undefined;
      }
    })();
    return startPromise;
  }

  async function recoverInterruptedStart() {
    if (state.fixtureFingerprint !== fixtureFingerprint) throw new Error("operator host recovery fixture changed");
    const provider = await inspect(plan.providerTarget);
    const auth = await inspect(plan.authTarget);
    assertObservedTarget(provider, plan.providerTarget.marker, "provider Core", false);
    assertObservedTarget(auth, plan.authTarget.marker, "auth resource", true);
    const observedBindings = await inspectBindings(plan, provider, auth);
    assertTargetBindings(observedBindings, plan);
    if (!bindingsMatchWithFingerprintUpgrade(state.bindings, observedBindings, provider, auth)) {
      throw new Error("operator host recovery target authority changed");
    }
    if (!sameBindings(state.bindings, observedBindings)) {
      state = { ...state, bindings: observedBindings };
      persist();
    }
    const cleanupFailures = [];
    await runCleanupStep(cleanupFailures, "presentation", () =>
      stopOwnedPresentation(state.presentation));
    await runCleanupStep(cleanupFailures, "integrated host", () => removeIntegratedCore(plan, state.integratedCore));
    if (provider.running !== state.originalCore?.running) {
      await runCleanupStep(cleanupFailures, "provider restore", () => restoreProvider(plan, state.originalCore));
    }
    await runCleanupStep(cleanupFailures, "private state", async () => scrubPrivateState());
    if (cleanupFailures.length > 0) {
      throw cleanupFailureError(undefined, cleanupFailures, "operator host recovery failed");
    }
    state = {
      ...state,
      status: "failed",
      startupStage: undefined,
      failureStage: "recovery",
      recoveredFromStartup: true,
      presentation: undefined
    };
    persist();
  }

  async function assessRunning() {
    const provider = await inspect(plan.providerTarget);
    const auth = await inspect(plan.authTarget);
    const integrated = await inspectIntegrated();
    const observedBindings = await inspectBindings(plan, provider, auth);
    const upgradedBindings = assertPersistedBindings(state, plan, observedBindings, provider, auth);
    if (upgradedBindings) {
      state = { ...state, bindings: observedBindings };
      persist();
    }
    assertObservedTarget(auth, plan.authTarget.marker, "auth resource", true);
    if (integrated !== undefined) {
      assertObservedTarget(integrated, plan.integratedTarget.marker, "integrated Core", false);
      assertPersistedIntegratedCore(state.integratedCore, integrated);
    }
    const presentationHealthy = await presentationStatus({ plan, presentation: state.presentation });
    if (
      provider.running === false &&
      integrated?.running === true &&
      integrated.healthy === true &&
      hasIntegratedCoreIdentity(state.integratedCore) &&
      presentationHealthy === true
    ) {
      return true;
    }
    const cleanupFailures = [];
    await runCleanupStep(cleanupFailures, "presentation", () =>
      stopOwnedPresentation(state.presentation));
    await runCleanupStep(cleanupFailures, "integrated host", () => removeIntegratedCore(plan, state.integratedCore));
    if (provider.running !== true) {
      await runCleanupStep(cleanupFailures, "provider restore", () => restoreProvider(plan, state.originalCore));
    }
    await runCleanupStep(cleanupFailures, "private state", async () => scrubPrivateState());
    const cleanupIncomplete = cleanupFailures.length > 0;
    state = {
      ...state,
      status: cleanupIncomplete ? "starting" : "failed",
      startupStage: cleanupIncomplete ? "preflight" : undefined,
      failureStage: cleanupIncomplete ? undefined : "recovery",
      recoveredFromStartup: cleanupIncomplete ? undefined : true,
      presentation: cleanupFailures.includes("presentation") ? state.presentation : undefined
    };
    try {
      persist();
    } catch {
      cleanupFailures.push("state record");
    }
    if (cleanupFailures.length > 0) {
      throw cleanupFailureError(undefined, cleanupFailures, "operator host recovery failed");
    }
    return false;
  }

  async function status() {
    if (state.status === "running") await assessRunning();
    return snapshotState(state);
  }

  async function stop() {
    if (state.status === "stopped") return snapshotState(state);
    if (state.status === "starting") throw new Error("operator host is still starting");
    const cleanupFailures = [];
    await runCleanupStep(cleanupFailures, "presentation", () =>
      stopOwnedPresentation(state.presentation));
    await runCleanupStep(cleanupFailures, "integrated host", () => removeIntegratedCore(plan, state.integratedCore));
    await runCleanupStep(cleanupFailures, "private state", async () => scrubPrivateState());
    await runCleanupStep(cleanupFailures, "provider restore", () => restoreProvider(plan, state.originalCore));
    state = {
      ...state,
      status: cleanupFailures.length > 0 ? "starting" : "stopped",
      startupStage: cleanupFailures.length > 0 ? "preflight" : undefined,
      failureStage: undefined,
      recoveredFromStartup: undefined,
      presentation: cleanupFailures.includes("presentation") ? state.presentation : undefined
    };
    try {
      persist();
    } catch {
      cleanupFailures.push("state record");
      state = { ...state, status: "failed" };
    }
    if (cleanupFailures.length > 0) {
      throw cleanupFailureError(undefined, cleanupFailures, "operator host teardown failed");
    }
    return snapshotState(state);
  }

  async function stopOwnedPresentation(presentation) {
    const discovered = await discoverPresentation({ plan, presentation });
    await stopPresentation({ plan, presentation: discovered });
    await cleanupPresentationMarkers({ plan, presentation: discovered });
  }

  return Object.freeze({ plan, start, status, stop });
}

export const startOperatorHostStack = createOperatorHostStack;

export function validateOperatorHostTLSPreflight({
  tlsDirectory,
  now = new Date(),
  startupHorizonMilliseconds = DEFAULT_TLS_STARTUP_HORIZON_MILLISECONDS,
  readTLSFile = readFileSync
} = {}) {
  try {
    if (
      !isAbsolutePath(tlsDirectory) ||
      !Number.isSafeInteger(startupHorizonMilliseconds) ||
      startupHorizonMilliseconds < 0 ||
      startupHorizonMilliseconds > 30 * 24 * 60 * 60 * 1_000
    ) throw new Error("invalid TLS preflight input");
    const nowMilliseconds = now instanceof Date ? now.getTime() : NaN;
    if (!Number.isFinite(nowMilliseconds)) throw new Error("invalid TLS preflight clock");
    if (typeof readTLSFile !== "function") throw new Error("invalid TLS file reader");
    const caCertificate = new X509Certificate(readTLSFile(join(tlsDirectory, "ca.pem")));
    const serverCertificate = new X509Certificate(readTLSFile(join(tlsDirectory, "server.pem")));
    if (
      caCertificate.ca !== true ||
      serverCertificate.ca === true ||
      !certificateIsValidForStartup(caCertificate, nowMilliseconds, startupHorizonMilliseconds) ||
      !certificateIsValidForStartup(serverCertificate, nowMilliseconds, startupHorizonMilliseconds) ||
      serverCertificate.subjectAltName !== `DNS:${OPERATOR_HOST_TLS_NAME}` ||
      serverCertificate.checkHost(OPERATOR_HOST_TLS_NAME) !== OPERATOR_HOST_TLS_NAME ||
      serverCertificate.issuer !== caCertificate.subject ||
      serverCertificate.verify(caCertificate.publicKey) !== true
    ) throw new Error("invalid TLS certificate relationship");
    return true;
  } catch {
    throw new Error(OPERATOR_HOST_TLS_PREFLIGHT_ERROR);
  }
}

function certificateIsValidForStartup(certificate, nowMilliseconds, startupHorizonMilliseconds) {
  const validFrom = Date.parse(certificate.validFrom);
  const validTo = Date.parse(certificate.validTo);
  return (
    Number.isFinite(validFrom) &&
    Number.isFinite(validTo) &&
    validFrom <= nowMilliseconds &&
    validTo - nowMilliseconds > startupHorizonMilliseconds
  );
}

function normalizeProviderTarget(target) {
  const postgresResourceName = target.postgresResourceName;
  if (postgresResourceName !== `${target.composeProject}-postgres-1`) throw new Error("synthetic product Postgres target is invalid");
  const secretRoot = requireProviderSecretRoot(target.secretRoot);
  return {
    ...target,
    postgresResourceName,
    secretRoot
  };
}

function normalizeAuthTarget(target) {
  if (
    typeof target.coreResourceName !== "string" ||
    !target.coreResourceName.startsWith(`${target.composeProject}-core`) ||
    !isSafeName(target.coreResourceName)
  ) throw new Error("disposable auth Core target is invalid");
  const evidenceEnvPath = requireAuthEvidencePath(target.evidenceEnvPath, target.composeProject);
  const tlsDirectory = dirname(evidenceEnvPath).replaceAll("\\", "/") + "/tls";
  return { ...target, evidenceEnvPath, tlsDirectory };
}

function normalizeActors(value, privateRoot) {
  const creatorCapabilities = [...(value.creator.capabilities ?? OWNER_CAPABILITIES)];
  const approverCapabilities = [...(value.approver.capabilities ?? OPERATOR_CAPABILITIES)];
  assertExactCapabilities(creatorCapabilities, OWNER_CAPABILITIES, "creator");
  assertExactCapabilities(approverCapabilities, OPERATOR_CAPABILITIES, "approver");
  for (const actor of [value.creator, value.approver]) {
    requireChildPath(actor.sessionHandoffPath, privateRoot, "operator session handoff");
    requireChildPath(actor.serverProofStatePath, privateRoot, "operator proof handoff");
  }
  return {
    tenantId: value.tenantId,
    storeId: value.storeId,
    outletId: value.outletId,
    creator: {
      ...value.creator,
      actorType: "tenant_member",
      fixtureRole: "owner",
      capabilities: creatorCapabilities
    },
    approver: {
      ...value.approver,
      actorType: "tenant_member",
      fixtureRole: "operator",
      capabilities: approverCapabilities
    }
  };
}

function normalizeGeminiConfiguration(value) {
  if (value === undefined) return { provider: "none", secretPath: "", model: "" };
  if (
    !isRecord(value) ||
    value.provider !== "gemini" ||
    !isSafeModel(value.model) ||
    !isPrivateWorkerPath(value.secretPath)
  ) throw new Error("Gemini host configuration is invalid");
  return { provider: "gemini", secretPath: value.secretPath, model: value.model };
}

async function defaultInspectBindings(plan, provider, auth) {
  const providerPostgres = await inspectDockerResource(plan.providerTarget.postgresResourceName);
  const authCore = await inspectDockerResource(plan.authTarget.coreResourceName);
  assertDockerLabels(
    providerPostgres,
    plan.providerTarget.composeProject,
    "postgres",
    "provider Postgres"
  );
  assertDockerLabels(authCore, plan.authTarget.composeProject, "core", "auth Core");
  if (providerPostgres.running !== true || providerPostgres.healthy !== true) {
    throw new Error("provider Postgres is not healthy");
  }
  if (authCore.running !== true || authCore.healthy !== true) {
    throw new Error("disposable auth Core is not healthy");
  }
  return {
    providerCore: {
      composeProject: plan.providerTarget.composeProject,
      resourceName: plan.providerTarget.resourceName,
      resourceID: requireContainerID(provider.resourceID),
      authorityFingerprint: requireFingerprint(provider.authorityFingerprint)
    },
    providerPostgres: {
      composeProject: plan.providerTarget.composeProject,
      resourceName: plan.providerTarget.postgresResourceName,
      resourceID: requireContainerID(providerPostgres.resourceID)
    },
    authCore: {
      composeProject: plan.authTarget.composeProject,
      resourceName: plan.authTarget.coreResourceName,
      resourceID: requireContainerID(authCore.resourceID)
    },
    authKratos: {
      composeProject: plan.authTarget.composeProject,
      resourceName: plan.authTarget.resourceName,
      resourceID: requireContainerID(auth.resourceID),
      authorityFingerprint: requireFingerprint(auth.authorityFingerprint)
    }
  };
}

function assertPersistedBindings(currentState, plan, observedBindings, provider, auth) {
  assertTargetBindings(observedBindings, plan);
  if (!bindingsMatchWithFingerprintUpgrade(currentState.bindings, observedBindings, provider, auth)) {
    throw new Error("operator host target authority changed");
  }
  return !sameBindings(currentState.bindings, observedBindings);
}

function assertExactSeedSummary(value, plan, guards) {
  const authority = value?.authority_assertions;
  if (
    !isRecord(value) ||
    value.product_database !== plan.productDatabase ||
    value.tenant_id !== plan.actors.tenantId ||
    value.store_id !== plan.actors.storeId ||
    value.outlet_id !== plan.actors.outletId ||
    value.actor_separation !== true ||
    value.actors?.creator?.actor_id !== plan.actors.creator.actorId ||
    value.actors?.approver?.actor_id !== plan.actors.approver.actorId ||
    value.actors?.creator?.device_binding_id !== plan.actors.creator.deviceBindingId ||
    value.actors?.approver?.device_binding_id !== plan.actors.approver.deviceBindingId ||
    !isRecord(authority) ||
    authority.actors !== 2 ||
    authority.devices !== 2 ||
    authority.actor_device_pairs !== 2 ||
    authority.capability_authority_violations !== 0 ||
    authority.wildcards !== 0 ||
    authority.scope !== 1 ||
    authority.upload_guards !== Object.keys(guards.upload).length ||
    authority.mapping_guards !== Object.keys(guards.mapping).length ||
    authority.parser_guards !== Object.keys(guards.parser).length ||
    !sameStringSet(authority.creator_capability_set, plan.capabilities.creator) ||
    !sameStringSet(authority.approver_capability_set, plan.capabilities.approver) ||
    !sameBooleanMap(authority.upload_guard_values, guards.upload) ||
    !sameBooleanMap(authority.mapping_guard_values, guards.mapping) ||
    !sameBooleanMap(authority.parser_guard_values, guards.parser) ||
    authority.creator_actor_id !== plan.actors.creator.actorId ||
    authority.approver_actor_id !== plan.actors.approver.actorId ||
    authority.creator_device_binding_id !== plan.actors.creator.deviceBindingId ||
    authority.approver_device_binding_id !== plan.actors.approver.deviceBindingId ||
    authority.tenant_id !== plan.actors.tenantId ||
    authority.store_id !== plan.actors.storeId ||
    authority.outlet_id !== plan.actors.outletId
  ) {
    throw new Error("host auth fixture authority assertions are invalid");
  }
}

async function waitForIntegratedCore(plan, inspect, sleep) {
  for (let attempt = 0; attempt < 45; attempt += 1) {
    const integrated = await inspect(plan.integratedTarget);
    assertObservedTarget(integrated, plan.integratedTarget.marker, "integrated Core", false);
    if (integrated.running === true && integrated.healthy === true) return;
    await sleep(1_000);
  }
  try {
    const logs = await runCommand(["docker", "logs", "--tail", "120", plan.integratedTarget.resourceName]);
    writePrivateFile(plan.privatePaths.integratedCoreLog, `${logs.stdout}\n${logs.stderr}`.slice(0, 40_000));
  } catch {
    // The primary health failure remains authoritative when diagnostics are unavailable.
  }
  throw new Error("integrated Core is not healthy");
}

async function defaultInspect(target) {
  const observed = await inspectDockerResource(target.resourceName);
  const resourceID = requireContainerID(observed.resourceID);
  const labels = observed.labels;
  if (labels["com.docker.compose.project"] !== target.composeProject) throw new Error("host resource project marker mismatch");
  if (target.kind === "v2-029-synthetic") {
    if (labels["com.docker.compose.service"] !== "core") throw new Error("provider Core service marker mismatch");
    const report = readJSONFile(target.markerPath, "provider authority marker");
    const proof = report.synthetic_authority_proof;
    if (
      report.schema_version !== PROVIDER_REPORT_SCHEMA ||
      report.command !== "test-up" ||
      report.ok !== true ||
      !Array.isArray(report.failed_phase_ids) ||
      report.failed_phase_ids.length !== 0 ||
      report.synthetic_instance_id !== target.syntheticInstanceID ||
      !isRecord(proof) ||
      !["base_sha256", "merged_sha256", "fixture_authority_sha256"].every((field) => /^[a-f0-9]{64}$/.test(proof[field]))
    ) throw new Error("provider authority marker mismatch");
    return {
      resourceID,
      running: observed.running,
      healthy: observed.healthy,
      marker: HOST_STACK_MARKERS.provider,
      legacyAuthorityFingerprint: sha256(JSON.stringify({
        schema: report.schema_version,
        instance: report.synthetic_instance_id,
        proof
      })),
      authorityFingerprint: sha256(JSON.stringify({
        resourceID,
        schema: report.schema_version,
        instance: report.synthetic_instance_id,
        proof
      }))
    };
  }
  if (target.kind === "v2-026-disposable") {
    if (labels["com.docker.compose.service"] !== "kratos") throw new Error("auth service marker mismatch");
    const record = readJSONFile(target.markerPath, "auth authority marker");
    if (
      !exactMarker(record.marker, HOST_STACK_MARKERS.auth) ||
      record.compose_project !== target.composeProject ||
      record.resource_name !== target.resourceName ||
      record.service !== "kratos" ||
      record.running !== true ||
      record.healthy !== true ||
      record.evidence_env_path !== target.evidenceEnvPath ||
      !/^[a-f0-9]{64}$/.test(record.evidence_env_sha256) ||
      sha256(readFileSync(record.evidence_env_path)) !== record.evidence_env_sha256
    ) throw new Error("auth authority marker mismatch");
    return {
      resourceID,
      running: observed.running,
      healthy: observed.healthy,
      marker: HOST_STACK_MARKERS.auth,
      legacyAuthorityFingerprint: sha256(JSON.stringify({
        project: record.compose_project,
        resource: record.resource_name,
        environment: record.evidence_env_sha256
      })),
      authorityFingerprint: sha256(JSON.stringify({
        resourceID,
        project: record.compose_project,
        resource: record.resource_name,
        environment: record.evidence_env_sha256
      }))
    };
  }
  return normalizeIntegratedObservation(observed, target);
}

async function defaultInspectIntegratedOptional(plan) {
  const observed = await inspectDockerResourceOptional(plan.integratedTarget.resourceName);
  if (!observed) return undefined;
  return normalizeIntegratedObservation(observed, plan.integratedTarget);
}

function normalizeIntegratedObservation(observed, target) {
  const labels = observed.labels;
  if (
    labels["com.zapna.synthetic"] !== "true" ||
    labels["com.zapna.host-schema"] !== HOST_STACK_MARKERS.integrated.schema_version ||
    labels["com.zapna.host-run"] !== target.runId ||
    labels["com.docker.compose.project"] !== target.composeProject ||
    labels["com.docker.compose.service"] !== "core"
  ) throw new Error("integrated Core marker is invalid");
  const resourceID = requireContainerID(observed.resourceID);
  return {
    resourceID,
    running: observed.running,
    healthy: observed.healthy,
    marker: HOST_STACK_MARKERS.integrated,
    authorityFingerprint: sha256(JSON.stringify({
      resourceID,
      project: labels["com.docker.compose.project"],
      schema: labels["com.zapna.host-schema"],
      run: labels["com.zapna.host-run"]
    }))
  };
}

async function defaultAuthReady(plan, bindings) {
  const observed = await inspectDockerResource(bindings.authCore.resourceID);
  assertDockerLabels(observed, plan.authTarget.composeProject, "core", "auth Core");
  if (
    observed.running !== true ||
    observed.healthy !== true ||
    requireContainerID(observed.resourceID) !== bindings.authCore.resourceID
  ) throw new Error("disposable auth Core is not healthy");
}

async function defaultQuiesceProvider(_plan, providerResourceID) {
  await runCommand(["docker", "stop", requireContainerID(providerResourceID)]);
}

async function defaultRestoreProvider(_plan, originalCore) {
  if (!originalCore) return;
  if (originalCore.running) {
    await runCommand(["docker", "start", requireContainerID(originalCore.resourceID)]);
  } else {
    await runCommand(["docker", "stop", requireContainerID(originalCore.resourceID)]);
  }
}

async function defaultGeminiReady(plan) {
  if (plan.gemini.provider === "none") return { enabled: false, model: "" };
  const path = plan.gemini.secretPath;
  let info;
  try {
    info = lstatSync(path);
  } catch {
    return { enabled: false, model: plan.gemini.model };
  }
  if (!info.isFile() || (info.mode & 0o077) !== 0) throw new Error("Gemini secret permissions are invalid");
  const apiKey = readFileSync(path, "utf8").trim();
  if (apiKey.length < 20 || /[\u0000\r\n]/.test(apiKey)) throw new Error("Gemini secret is invalid");
  return { enabled: true, model: plan.gemini.model, apiKey };
}

async function defaultPrepareEnvironment({ plan, providerConfiguration, bindings, retryAuthorized }) {
  assertTargetBindings(bindings, plan);
  const authEnvironment = parseEnvironment(await readDockerEnvironment(bindings.authCore.resourceID));
  const providerEnvironment = parseEnvironment(await readDockerProcessEnvironment(bindings.providerCore.resourceID));
  const runtimeDatabaseURL = normalizeRuntimeDatabaseURL(
    providerEnvironment.ZAPNA_DATABASE_URL,
    plan.providerTarget.postgresResourceName,
    plan.productDatabase
  );
  const applicationPassword = readRequiredSecret(join(plan.providerTarget.secretRoot, "postgres_app_password"));
  const seedURL = new URL(runtimeDatabaseURL);
  seedURL.username = "zapna_v2029_test";
  seedURL.password = applicationPassword;
  const uploadProviderEnvironment = parseEnvironmentFile(join(plan.providerTarget.secretRoot, "upload_provider_environment"));
  const environment = {};
  for (const [name, value] of Object.entries(authEnvironment)) {
    if (!["ZAPNA_DATABASE_URL", "ZAPNA_CORE_ROUTE_REGISTRY_DATABASE_URL"].includes(name)) environment[name] = value;
  }
  for (const [name, value] of Object.entries(providerEnvironment)) {
    if (
      name.startsWith("AWS_") ||
      name.startsWith("ZAPNA_CORE_UPLOAD_") ||
      name === "ZAPNA_UPLOAD_RC_SYNTHETIC" ||
      name === "ZAPNA_CORE_CATALOG_READ_CURSOR_SECRET"
    ) environment[name] = value;
  }
  environment.ZAPNA_DATABASE_URL = runtimeDatabaseURL;
  environment.ZAPNA_CORE_ROUTE_REGISTRY_DATABASE_URL = runtimeDatabaseURL;
  environment.ZAPNA_CORE_ENVIRONMENT = "ci";
  environment.ZAPNA_CORE_PUBLIC_LISTEN_ADDR = ":8080";
  environment.ZAPNA_CORE_INTERNAL_LISTEN_ADDR = ":8443";
  environment.ZAPNA_CORE_OPERATOR_IMPORT_RUNTIME_ENABLED = "true";
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_CURSOR_SECRET = randomBytes(32).toString("base64url");
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_SERVICE_TOKEN_SHA256 = sha256(randomBytes(32));
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_ACTOR_ID = MAPPING_SERVICE_ACTOR_ID;
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_TENANT_ID = plan.actors.tenantId;
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_STORE_ID = plan.actors.storeId;
  environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_INTERNAL_OUTLET_ID = plan.actors.outletId;
  environment.ZAPNA_CORE_CATALOG_IMPORT_CREATE_ENABLED = "true";
  environment.ZAPNA_CORE_CATALOG_IMPORT_VALIDATE_ENABLED = "true";
  environment.ZAPNA_CORE_CATALOG_IMPORT_APPROVE_ENABLED = "true";
  environment.ZAPNA_CORE_CATALOG_IMPORT_APPLY_ENABLED = "true";
  environment.ZAPNA_CORE_CATALOG_IMPORT_EMERGENCY_PAUSE = "false";
  // The control room reads its V2-024 publication result through the accepted
  // operator confirmation route. Public catalog cutover/visibility/ordering
  // remain in the separately evidenced V2-024 release lane.
  environment.ZAPNA_CORE_CATALOG_PUBLISHED_READS_ENABLED = "false";
  environment.ZAPNA_CORE_CATALOG_PUBLISH_APPLY_ENABLED = "true";
  environment.ZAPNA_CORE_CATALOG_OPERATOR_VISIBILITY_ENABLED = "false";
  environment.ZAPNA_CORE_CATALOG_ORDERING_ENABLED = "false";
  environment.ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_TENANT_ID = plan.actors.tenantId;
  environment.ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_STORE_ID = plan.actors.storeId;
  environment.ZAPNA_CORE_UPLOAD_READY_FOR_PARSE_OUTLET_ID = plan.actors.outletId;
  environment.ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_TENANT_ID = plan.actors.tenantId;
  environment.ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_STORE_ID = plan.actors.storeId;
  environment.ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_OUTLET_ID = plan.actors.outletId;
  environment.ZAPNA_CORE_UPLOAD_VARIANT_ORIGIN_SPOOL_DIRECTORY = "/run/variant-origin-spool";
  environment.ZAPNA_CORE_UPLOAD_S3_BUCKET = uploadProviderEnvironment.ZAPNA_TEST_S3_BUCKET;
  environment.ZAPNA_CORE_UPLOAD_S3_KMS_KEY_ID = uploadProviderEnvironment.ZAPNA_TEST_S3_KMS_KEY_ID;
  if (providerConfiguration.enabled) {
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_PROVIDER = "gemini";
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_MODEL = providerConfiguration.model;
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_ALLOWED_MODELS = providerConfiguration.model;
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY = providerConfiguration.apiKey;
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_TIMEOUT = "30s";
  } else {
    environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_PROVIDER = "none";
    delete environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_MODEL;
    delete environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_ALLOWED_MODELS;
    delete environment.ZAPNA_CORE_OPERATOR_IMPORT_MAPPING_API_KEY;
  }
  writeEnvironmentFile(plan.privatePaths.coreEnvironment, environment);
  writePrivateFile(
    plan.privatePaths.storageBridgeConfig,
    storageBridgeConfiguration(environment.ZAPNA_CORE_UPLOAD_S3_ENDPOINT)
  );
  return {
    seedEnvironment: {
      ZAPNA_V2026_AUTH_COMPOSE_PROJECT: plan.authTarget.composeProject,
      ZAPNA_V2026_AUTH_RESOURCE_NAME: plan.authTarget.resourceName,
      ZAPNA_V2026_AUTH_RESOURCE_ID: bindings.authKratos.resourceID,
      ZAPNA_V2026_AUTH_CORE_RESOURCE_NAME: plan.authTarget.coreResourceName,
      ZAPNA_V2026_AUTH_CORE_RESOURCE_ID: bindings.authCore.resourceID,
      ZAPNA_V2026_AUTH_SERVICE: "kratos",
      ZAPNA_V2026_AUTH_MARKER_PATH: plan.authTarget.markerPath,
      ZAPNA_V2026_EVIDENCE_ENV_FILE: plan.authTarget.evidenceEnvPath,
      ZAPNA_V2026_OPERATOR_PRODUCT_POSTGRES_CONTAINER_ID: bindings.providerPostgres.resourceID,
      ZAPNA_V2026_PROVIDER_COMPOSE_PROJECT: plan.providerTarget.composeProject,
      ZAPNA_V2026_PROVIDER_MARKER_PATH: plan.providerTarget.markerPath,
      ZAPNA_V2026_SYNTHETIC_INSTANCE_ID: plan.providerTarget.syntheticInstanceID,
      ZAPNA_V2026_OPERATOR_SEED_DATABASE_URL: seedURL.toString(),
      ZAPNA_V2026_OPERATOR_TENANT_ID: plan.actors.tenantId,
      ZAPNA_V2026_OPERATOR_STORE_ID: plan.actors.storeId,
      ZAPNA_V2026_OPERATOR_OUTLET_ID: plan.actors.outletId,
      ZAPNA_V2026_CREATOR_ACTOR_ID: plan.actors.creator.actorId,
      ZAPNA_V2026_APPROVER_ACTOR_ID: plan.actors.approver.actorId,
      ZAPNA_V2026_CREATOR_DEVICE_ID: plan.actors.creator.deviceBindingId,
      ZAPNA_V2026_APPROVER_DEVICE_ID: plan.actors.approver.deviceBindingId,
      ZAPNA_V2026_CREATOR_HANDOFF_PATH: plan.actors.creator.sessionHandoffPath,
      ZAPNA_V2026_APPROVER_HANDOFF_PATH: plan.actors.approver.sessionHandoffPath,
      ZAPNA_V2026_CREATOR_PROOF_STATE_PATH: plan.actors.creator.serverProofStatePath,
      ZAPNA_V2026_APPROVER_PROOF_STATE_PATH: plan.actors.approver.serverProofStatePath,
      ZAPNA_V2026_GEMINI_CONFIGURED: providerConfiguration.enabled ? "1" : "0",
      ZAPNA_V2026_OPERATOR_RETRY: retryAuthorized ? "1" : "0"
    }
  };
}

export function integratedCoreLaunchCommands(plan, imageID, entrypoint) {
  const normalizedImageID = requireImageID(imageID);
  if (
    !Array.isArray(entrypoint) ||
    entrypoint.length !== 2 ||
    entrypoint[0] !== "/bin/sh" ||
    entrypoint[1] !== "/usr/local/bin/run-core-service.sh"
  ) throw new Error("provider Core entrypoint is invalid");
  const [create, ...remaining] = plan?.integratedCore?.launchCommands ?? [];
  if (!Array.isArray(create) || create.at(-1) !== INTEGRATED_IMAGE) {
    throw new Error("integrated Core launch plan is invalid");
  }
  return [
    [...create.slice(0, -1), "--entrypoint", entrypoint[0], `sha256:${normalizedImageID}`, entrypoint[1]],
    ...remaining.map((command) => [...command])
  ];
}

async function defaultLaunchIntegratedCore({ plan, bindings }) {
  assertTargetBindings(bindings, plan);
  const provider = await inspectDockerResource(bindings.providerCore.resourceID);
  assertDockerLabels(provider, plan.providerTarget.composeProject, "core", "provider Core");
  assertObservedResourceID(provider, bindings.providerCore.resourceID, "provider Core");
  for (const command of [
    ...integratedCoreLaunchCommands(plan, provider.imageID, provider.entrypoint),
    ...plan.integratedCore.storageBridgeCommands
  ]) {
    await runCommand(command);
  }
}

async function defaultRemoveIntegratedCore(plan, expectedIntegratedCore) {
  const targets = [{ ...plan.integratedTarget, service: "core" }, plan.storageBridgeTarget];
  const observations = await Promise.all(targets.map(async (target) => ({
    target,
    observed: await inspectDockerResourceOptional(target.resourceName)
  })));
  const integrated = observations[0].observed;
  if (integrated) {
    const observedIntegrated = normalizeIntegratedObservation(integrated, plan.integratedTarget);
    assertPersistedIntegratedCore(expectedIntegratedCore, observedIntegrated);
  }
  for (const { target, observed } of observations) {
    if (!observed) continue;
    const labels = observed.labels;
    if (
      labels["com.zapna.synthetic"] !== "true" ||
      labels["com.zapna.host-schema"] !== HOST_STACK_MARKERS.integrated.schema_version ||
      labels["com.zapna.host-run"] !== plan.runId ||
      labels["com.docker.compose.project"] !== "v2-013-operator-host" ||
      labels["com.docker.compose.service"] !== target.service
    ) throw new Error(`refused to remove unowned host resource ${target.resourceName}`);
    await runCommand(["docker", "rm", "-f", requireContainerID(observed.resourceID)]);
  }
}

async function defaultSeed({ plan, prepared }) {
  let result;
  try {
    result = await runCommand(plan.seedCommand, prepared.seedEnvironment);
  } catch (error) {
    if (typeof error?.safeOutput === "string" && error.safeOutput) {
      writePrivateFile(plan.privatePaths.seedLog, error.safeOutput);
    }
    throw error;
  }
  try {
    return JSON.parse(result.stdout);
  } catch {
    throw new Error("host auth fixture seed response is invalid");
  }
}

async function defaultVerifyLegacyRetry({ plan, prepared }) {
  const command = [...plan.seedCommand];
  const modeIndex = command.indexOf("--seed-hosted-operator-only");
  if (modeIndex === -1) throw new Error("operator host legacy retry verifier is invalid");
  command[modeIndex] = "--verify-hosted-operator-fixture-only";
  const result = await runCommand(command, prepared.seedEnvironment);
  let verified;
  try {
    verified = JSON.parse(result.stdout);
  } catch {
    throw new Error("operator host legacy fixture proof is invalid");
  }
  if (!isRecord(verified) || verified.verified !== true) {
    throw new Error("operator host legacy fixture proof is invalid");
  }
}

async function defaultLaunchPresentation({ plan }) {
  writePrivateFile(plan.privatePaths.creatorApprovalKey, randomBytes(32).toString("base64url"));
  writePrivateFile(plan.privatePaths.approverApprovalKey, randomBytes(32).toString("base64url"));
  const dashboard = await spawnSupervised({
    plan,
    role: "dashboard",
    command: "corepack",
    args: operatorDashboardLaunchArgs(plan.sourceRoot, plan.ports.dashboard),
    cwd: plan.sourceRoot,
    environment: { ZAPNA_OPERATOR_HOST_MODE: "1" },
    logPath: plan.privatePaths.dashboardLog,
    configPath: plan.privatePaths.dashboardSupervisorConfig,
    markerPath: plan.privatePaths.dashboardSupervisorMarker
  });
  const proxyFor = async (role, port, logPath, approvalKeyPath) => {
    const actor = plan.actors[role];
    return spawnSupervised({
      plan,
      role,
      command: "node",
      args: ["scripts/launch/v2-013-operator-host-proxy.mjs"],
      cwd: plan.sourceRoot,
      environment: {
        ZAPNA_OPERATOR_HOST_HANDOFF_PATH: actor.sessionHandoffPath,
        ZAPNA_OPERATOR_HOST_PROOF_STATE_PATH: actor.serverProofStatePath,
        ZAPNA_OPERATOR_HOST_APPROVAL_KEY_PATH: approvalKeyPath,
        ZAPNA_OPERATOR_HOST_NEXT_ORIGIN: plan.origins.dashboard,
        ZAPNA_OPERATOR_HOST_CORE_ORIGIN: plan.origins.core,
        ZAPNA_OPERATOR_HOST_KRATOS_PUBLIC_ORIGIN: plan.origins.kratos,
        ZAPNA_OPERATOR_HOST_STORAGE_ORIGIN: plan.origins.storage,
        ZAPNA_OPERATOR_HOST_STORAGE_ADVERTISED_ORIGIN: plan.origins.storageAdvertised,
        ZAPNA_OPERATOR_HOST_PUBLIC_ORIGIN: plan.origins[role],
        ZAPNA_OPERATOR_HOST_PORT: port
      },
      logPath,
      configPath: plan.privatePaths[`${role}SupervisorConfig`],
      markerPath: plan.privatePaths[`${role}SupervisorMarker`]
    });
  };
  let creator;
  let approver;
  try {
    creator = await proxyFor("creator", plan.ports.creator, plan.privatePaths.creatorProxyLog, plan.privatePaths.creatorApprovalKey);
    approver = await proxyFor("approver", plan.ports.approver, plan.privatePaths.approverProxyLog, plan.privatePaths.approverApprovalKey);
    await waitForHTTP(`${plan.origins.core}/health`, 60_000);
    await waitForHTTP(`${plan.origins.dashboard}/operator/imports`, 60_000);
    await waitForHTTP(`${plan.origins.creator}/operator/imports`, 60_000);
    await waitForHTTP(`${plan.origins.approver}/operator/imports`, 60_000);
    return {
      dashboard,
      creator,
      approver,
      health: {
        dashboard: `${plan.origins.dashboard}/operator/imports`,
        creator: `${plan.origins.creator}/operator/imports`,
        approver: `${plan.origins.approver}/operator/imports`
      }
    };
  } catch (error) {
    await defaultStopPresentation({ plan, presentation: { dashboard, creator, approver } });
    throw error;
  }
}

async function defaultDiscoverPresentation({ plan, presentation }) {
  const discovered = isRecord(presentation) ? { ...presentation } : {};
  for (const role of ["dashboard", "creator", "approver"]) {
    if (isRecord(discovered[role])) continue;
    const markerPath = plan.privatePaths[`${role}SupervisorMarker`];
    const marker = readSupervisorMarkerOptional(markerPath, plan.runId, role);
    if (marker) discovered[role] = { ...marker, markerPath };
  }
  return discovered;
}

async function defaultCleanupPresentationMarkers({ plan, presentation }) {
  for (const role of ["dashboard", "creator", "approver"]) {
    const identity = presentation?.[role];
    const markerPath = plan.privatePaths[`${role}SupervisorMarker`];
    const marker = readSupervisorMarkerOptional(markerPath, plan.runId, role);
    if (!marker) continue;
    if (
      isRecord(identity) &&
      (
        marker.pid !== identity.pid ||
        marker.startTime !== identity.startTime ||
        marker.commandDigest !== identity.commandDigest
      )
    ) throw new Error(`operator host ${role} supervisor marker changed`);
    if (processIdentityMatches(marker)) {
      throw new Error(`operator host ${role} supervisor is still running`);
    }
    securelyUnlinkFile(markerPath);
  }
}

async function defaultPresentationStatus({ presentation }) {
  if (!isRecord(presentation)) return false;
  if (!["dashboard", "creator", "approver"].every((role) => supervisorIdentityMatches(presentation[role], role))) return false;
  const urls = [
    presentation.health?.dashboard,
    presentation.health?.creator,
    presentation.health?.approver
  ];
  if (urls.some((url) => typeof url !== "string")) return false;
  const results = await Promise.all(urls.map((url) => probeHTTP200(url)));
  return results.every(Boolean);
}

async function defaultStopPresentation({ presentation }) {
  if (!isRecord(presentation)) return;
  const invalid = [];
  for (const role of ["creator", "approver", "dashboard"]) {
    const identity = presentation[role];
    if (!isRecord(identity)) continue;
    if (!supervisorIdentityMatches(identity, role)) {
      invalid.push(role);
      continue;
    }
    try {
      process.kill(-identity.pid, "SIGTERM");
    } catch (error) {
      if (error?.code !== "ESRCH") throw error;
    }
  }
  for (let attempt = 0; attempt < 50; attempt += 1) {
    if (["creator", "approver", "dashboard"].every((role) => !processIdentityMatches(presentation[role]))) return;
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  if (invalid.length > 0) {
    throw new Error(`operator host presentation marker is invalid for ${invalid.join(",")}`);
  }
  throw new Error("operator host presentation did not stop");
}

function initialState(plan) {
  return {
    status: "stopped",
    originalCore: undefined,
    integratedCore: plan.integratedTarget,
    bindings: undefined,
    presentation: undefined,
    provider: { enabled: false, model: "" },
    fixtureFingerprint: undefined,
    startupStage: undefined,
    failureStage: undefined,
    recoveredFromStartup: undefined
  };
}

function readStackState(path, plan) {
  if (!isPrivateWorkerPath(path)) throw new Error("operator host state path is invalid");
  let parsed;
  try {
    const info = lstatSync(path);
    if (!info.isFile() || (info.mode & 0o077) !== 0) throw new Error("mode");
    parsed = JSON.parse(readFileSync(path, "utf8"));
  } catch (error) {
    if (error?.code === "ENOENT") return undefined;
    throw new Error("operator host state is invalid");
  }
  if (parsed?.schemaVersion === "v2-013.operator-host-state.v2") {
    return readLegacyFailedStackState(parsed, plan);
  }
  assertStackStateRecord(parsed, plan);
  return {
    status: parsed.status,
    originalCore: parsed.originalCore,
    integratedCore: parsed.integratedCore,
    bindings: parsed.bindings,
    presentation: parsed.presentation,
    provider: parsed.provider ?? { enabled: false, model: "" },
    fixtureFingerprint: parsed.fixtureFingerprint,
    startupStage: parsed.startupStage,
    failureStage: parsed.failureStage,
    recoveredFromStartup: parsed.recoveredFromStartup
  };
}

function readLegacyFailedStackState(parsed, plan) {
  const allowed = new Set([
    "schemaVersion", "runId", "status", "originalCore", "integratedCore",
    "providerTarget", "authTarget", "bindings", "provider"
  ]);
  const provider = parsed?.bindings?.provider;
  const auth = parsed?.bindings?.auth;
  if (
    !isRecord(parsed) ||
    Object.keys(parsed).some((key) => !allowed.has(key)) ||
    parsed.runId !== plan.runId ||
    parsed.status !== "failed" ||
    !hasExactKeys(parsed.integratedCore, ["resourceName"]) ||
    parsed.integratedCore?.resourceName !== plan.integratedTarget.resourceName ||
    !hasExactKeys(parsed.providerTarget, ["composeProject", "resourceName"]) ||
    parsed.providerTarget?.composeProject !== plan.providerTarget.composeProject ||
    parsed.providerTarget?.resourceName !== plan.providerTarget.resourceName ||
    !hasExactKeys(parsed.authTarget, ["composeProject", "resourceName"]) ||
    parsed.authTarget?.composeProject !== plan.authTarget.composeProject ||
    parsed.authTarget?.resourceName !== plan.authTarget.resourceName ||
    !isRecord(parsed.originalCore) ||
    !hasExactKeys(parsed.originalCore, ["running", "healthy"]) ||
    typeof parsed.originalCore.running !== "boolean" ||
    typeof parsed.originalCore.healthy !== "boolean" ||
    !hasExactKeys(parsed.bindings, ["provider", "auth"]) ||
    !isRecord(parsed.provider) ||
    !hasExactKeys(parsed.provider, ["enabled", "model"]) ||
    typeof parsed.provider.enabled !== "boolean" ||
    !(parsed.provider.model === "" || isSafeModel(parsed.provider.model)) ||
    !isRecord(provider) ||
    !hasExactKeys(provider, ["composeProject", "resourceName", "resourceID", "markerPath", "authorityFingerprint"]) ||
    provider.composeProject !== plan.providerTarget.composeProject ||
    provider.resourceName !== plan.providerTarget.resourceName ||
    !/^[a-f0-9]{64}$/.test(provider.resourceID ?? "") ||
    provider.markerPath !== plan.providerTarget.markerPath ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(provider.authorityFingerprint ?? "") ||
    !isRecord(auth) ||
    !hasExactKeys(auth, ["composeProject", "resourceName", "resourceID", "markerPath", "authorityFingerprint"]) ||
    auth.composeProject !== plan.authTarget.composeProject ||
    auth.resourceName !== plan.authTarget.resourceName ||
    !/^[a-f0-9]{64}$/.test(auth.resourceID ?? "") ||
    auth.markerPath !== plan.authTarget.markerPath ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(auth.authorityFingerprint ?? "")
  ) throw new Error("operator host state is invalid");
  return {
    ...initialState(plan),
    status: "failed",
    originalCore: { ...parsed.originalCore, resourceID: provider.resourceID },
    provider: parsed.provider,
    legacyFailedState: true,
    legacyBindings: { provider, auth }
  };
}

function writeStackState(path, plan, state) {
  const directory = dirname(path);
  mkdirSync(directory, { recursive: true, mode: 0o700 });
  chmodSync(directory, 0o700);
  const temporaryPath = `${path}.${process.pid}.${Date.now()}.tmp`;
  const record = {
    schemaVersion: HOST_STATE_SCHEMA,
    runId: plan.runId,
    status: state.status,
    integratedCore: integratedCoreStateRecord(plan, state.integratedCore),
    providerTarget: { composeProject: plan.providerTarget.composeProject, resourceName: plan.providerTarget.resourceName },
    authTarget: { composeProject: plan.authTarget.composeProject, resourceName: plan.authTarget.resourceName },
    provider: state.provider
  };
  for (const key of [
    "originalCore",
    "bindings",
    "presentation",
    "fixtureFingerprint",
    "startupStage",
    "failureStage",
    "recoveredFromStartup"
  ]) {
    if (state[key] !== undefined) record[key] = state[key];
  }
  assertStackStateRecord(record, plan);
  writeFileSync(temporaryPath, JSON.stringify(record), { encoding: "utf8", mode: 0o600 });
  chmodSync(temporaryPath, 0o600);
  renameSync(temporaryPath, path);
  chmodSync(path, 0o600);
}

function assertStackStateRecord(parsed, plan) {
  const allowedKeys = new Set([
    "schemaVersion", "runId", "status", "originalCore", "integratedCore",
    "providerTarget", "authTarget", "bindings", "presentation", "provider",
    "fixtureFingerprint", "startupStage", "failureStage", "recoveredFromStartup"
  ]);
  if (
    !isRecord(parsed) ||
    Object.keys(parsed).some((key) => !allowedKeys.has(key)) ||
    parsed.schemaVersion !== HOST_STATE_SCHEMA ||
    parsed.runId !== plan.runId ||
    !["stopped", "starting", "running", "failed"].includes(parsed.status) ||
    !isIntegratedCoreStateRecord(parsed.integratedCore, plan) ||
    !hasExactKeys(parsed.providerTarget, ["composeProject", "resourceName"]) ||
    parsed.providerTarget?.composeProject !== plan.providerTarget.composeProject ||
    parsed.providerTarget?.resourceName !== plan.providerTarget.resourceName ||
    !hasExactKeys(parsed.authTarget, ["composeProject", "resourceName"]) ||
    parsed.authTarget?.composeProject !== plan.authTarget.composeProject ||
    parsed.authTarget?.resourceName !== plan.authTarget.resourceName ||
    !isRecord(parsed.provider) ||
    !hasExactKeys(parsed.provider, ["enabled", "model"]) ||
    typeof parsed.provider.enabled !== "boolean" ||
    !(parsed.provider.model === "" || isSafeModel(parsed.provider.model))
  ) throw new Error("operator host state is invalid");
  if (parsed.originalCore !== undefined && (
    !isRecord(parsed.originalCore) ||
    !hasExactKeys(parsed.originalCore, ["running", "healthy", "resourceID"]) ||
    typeof parsed.originalCore.running !== "boolean" ||
    typeof parsed.originalCore.healthy !== "boolean" ||
    !/^[a-f0-9]{64}$/.test(parsed.originalCore.resourceID ?? "")
  )) throw new Error("operator host state is invalid");
  if (parsed.bindings !== undefined) assertTargetBindings(parsed.bindings, plan);
  if (parsed.presentation !== undefined) assertPresentationRecord(parsed.presentation, plan);
  if (
    parsed.fixtureFingerprint !== undefined &&
    !/^[a-f0-9]{64}$/.test(parsed.fixtureFingerprint)
  ) throw new Error("operator host state is invalid");
  if (
    parsed.startupStage !== undefined &&
    !STARTUP_STAGES.includes(parsed.startupStage)
  ) throw new Error("operator host state is invalid");
  if (
    parsed.failureStage !== undefined &&
    !FAILURE_STAGES.includes(parsed.failureStage)
  ) throw new Error("operator host state is invalid");
  if (
    parsed.recoveredFromStartup !== undefined &&
    parsed.recoveredFromStartup !== true
  ) throw new Error("operator host state is invalid");
  if (
    (parsed.status === "starting" && (
      parsed.startupStage === undefined ||
      parsed.failureStage !== undefined ||
      parsed.fixtureFingerprint === undefined
    )) ||
    (parsed.status === "failed" && (
      parsed.failureStage === undefined ||
      parsed.startupStage !== undefined ||
      parsed.fixtureFingerprint === undefined
    )) ||
    (["running", "stopped"].includes(parsed.status) && (
      parsed.startupStage !== undefined ||
      parsed.failureStage !== undefined ||
      parsed.recoveredFromStartup !== undefined
    )) ||
    (parsed.recoveredFromStartup === true && (
      parsed.status !== "failed" ||
      parsed.failureStage !== "recovery"
    )) ||
    (parsed.status === "running" && (
      parsed.originalCore === undefined ||
      parsed.bindings === undefined ||
      parsed.presentation === undefined ||
      parsed.fixtureFingerprint === undefined
    ))
  ) throw new Error("operator host state is invalid");
}

function assertPresentationRecord(presentation, plan) {
  if (
    !isRecord(presentation) ||
    !hasExactKeys(presentation, ["dashboard", "creator", "approver", "health"])
  ) throw new Error("operator host state is invalid");
  for (const role of ["dashboard", "creator", "approver"]) {
    const identity = presentation[role];
    if (
      !isRecord(identity) ||
      !hasExactKeys(identity, [
        "schemaVersion", "runId", "role", "pid", "startTime",
        "commandDigest", "markerPath"
      ]) ||
      identity.schemaVersion !== SUPERVISOR_STATE_SCHEMA ||
      identity.runId !== plan.runId ||
      identity.role !== role ||
      !Number.isSafeInteger(identity.pid) ||
      identity.pid <= 1 ||
      !/^\d+$/.test(identity.startTime ?? "") ||
      !/^[a-f0-9]{64}$/.test(identity.commandDigest ?? "") ||
      identity.markerPath !== plan.privatePaths[`${role}SupervisorMarker`]
    ) throw new Error("operator host state is invalid");
  }
  if (
    !isRecord(presentation.health) ||
    !hasExactKeys(presentation.health, ["dashboard", "creator", "approver"]) ||
    presentation.health.dashboard !== `${plan.origins.dashboard}/operator/imports` ||
    presentation.health.creator !== `${plan.origins.creator}/operator/imports` ||
    presentation.health.approver !== `${plan.origins.approver}/operator/imports`
  ) throw new Error("operator host state is invalid");
}

export function acquireOperatorHostStartLease(leasePath, runId) {
  if (!isPrivateWorkerPath(leasePath) || !leasePath.replaceAll("\\", "/").endsWith("/start-lease")) {
    throw new Error("operator host start lease path is invalid");
  }
  requireRunID(runId);
  mkdirSync(dirname(leasePath), { recursive: true, mode: 0o700 });
  chmodSync(dirname(leasePath), 0o700);
  const owner = { ...readProcessIdentity(process.pid), runId };
  const candidatePath = `${leasePath}.candidate.${process.pid}.${randomBytes(6).toString("hex")}`;
  mkdirSync(candidatePath, { mode: 0o700 });
  writePrivateFile(join(candidatePath, "owner.json"), JSON.stringify(owner));
  try {
    try {
      renameSync(candidatePath, leasePath);
    } catch (error) {
      if (!["EEXIST", "ENOTEMPTY"].includes(error?.code)) throw error;
      const existing = readLeaseOwner(leasePath);
      if (existing.runId === runId && processIdentityMatches(existing)) {
        throw new Error("operator host start already active");
      }
      const quarantinePath = `${leasePath}.stale.${process.pid}.${randomBytes(6).toString("hex")}`;
      renameSync(leasePath, quarantinePath);
      try {
        renameSync(candidatePath, leasePath);
      } catch (acquireError) {
        try {
          renameSync(quarantinePath, leasePath);
        } catch {
          // A concurrent launcher now owns the fixed lease; fail closed.
        }
        throw acquireError;
      }
      safeRemoveLeaseDirectory(quarantinePath);
    }
    return Object.freeze({ path: leasePath, owner });
  } catch (error) {
    safeRemoveLeaseDirectory(candidatePath);
    throw error;
  }
}

export function releaseOperatorHostStartLease(lease) {
  if (!isRecord(lease) || !isPrivateWorkerPath(lease.path) || !lease.path.replaceAll("\\", "/").endsWith("/start-lease")) {
    throw new Error("operator host start lease is invalid");
  }
  const existing = readLeaseOwner(lease.path);
  if (JSON.stringify(existing) !== JSON.stringify(lease.owner)) {
    throw new Error("operator host start lease owner changed");
  }
  safeRemoveLeaseDirectory(lease.path);
}

function readLeaseOwner(leasePath) {
  const ownerPath = join(leasePath, "owner.json");
  let owner;
  try {
    const directory = lstatSync(leasePath);
    const file = lstatSync(ownerPath);
    if (!directory.isDirectory() || (directory.mode & 0o077) !== 0 || !file.isFile() || (file.mode & 0o077) !== 0) {
      throw new Error("mode");
    }
    owner = JSON.parse(readFileSync(ownerPath, "utf8"));
  } catch {
    throw new Error("operator host start lease is invalid");
  }
  if (
    !isRecord(owner) ||
    !Number.isSafeInteger(owner.pid) ||
    owner.pid <= 1 ||
    !/^\d+$/.test(owner.startTime ?? "") ||
    !/^[a-f0-9]{64}$/.test(owner.commandDigest ?? "") ||
    typeof owner.runId !== "string"
  ) throw new Error("operator host start lease is invalid");
  return owner;
}

function safeRemoveLeaseDirectory(path) {
  const normalized = path.replaceAll("\\", "/");
  if (!isPrivateWorkerPath(path) || !/\/start-lease(?:\.(?:candidate|stale)\.\d+\.[a-f0-9]+)?$/.test(normalized)) {
    throw new Error("operator host start lease cleanup path is invalid");
  }
  rmSync(path, { recursive: true, force: true });
}

function scrubPlanPrivateState(plan) {
  const paths = [
    plan.privatePaths.coreEnvironment,
    plan.privatePaths.storageBridgeConfig,
    plan.privatePaths.creatorApprovalKey,
    plan.privatePaths.approverApprovalKey,
    plan.privatePaths.dashboardSupervisorConfig,
    plan.privatePaths.creatorSupervisorConfig,
    plan.privatePaths.approverSupervisorConfig,
    plan.actors.creator.sessionHandoffPath,
    plan.actors.creator.serverProofStatePath,
    plan.actors.approver.sessionHandoffPath,
    plan.actors.approver.serverProofStatePath
  ];
  for (const path of paths) securelyUnlinkFile(path);
}

function securelyUnlinkFile(path) {
  try {
    const info = lstatSync(path);
    if (!info.isFile()) throw new Error("operator host private path is not a file");
    if (info.size > 0) writeFileSync(path, Buffer.alloc(info.size), { flag: "r+" });
    unlinkSync(path);
  } catch (error) {
    if (error?.code !== "ENOENT") throw error;
  }
}

async function inspectDockerResource(resourceName) {
  const result = await runSensitive(["docker", "inspect", resourceName]);
  let value;
  try {
    value = JSON.parse(result.stdout)[0];
  } catch {
    throw new Error("host resource inspection failed");
  }
  const health = value?.State?.Health?.Status;
  return {
    resourceID: requireContainerID(value?.Id),
    imageID: requireImageID(value?.Image),
    entrypoint: Array.isArray(value?.Config?.Entrypoint) ? [...value.Config.Entrypoint] : [],
    labels: value?.Config?.Labels ?? {},
    running: value?.State?.Running === true,
    healthy: health ? health === "healthy" : value?.State?.Running === true
  };
}

async function inspectDockerResourceOptional(resourceName) {
  try {
    return await inspectDockerResource(resourceName);
  } catch {
    const listed = await runSensitive([
      "docker", "ps", "-a",
      "--filter", `name=^/${resourceName}$`,
      "--format", "{{.Names}}"
    ]);
    if (listed.stdout.trim() === "") return undefined;
    throw new Error("host resource inspection failed");
  }
}

async function readDockerEnvironment(resourceName) {
  const result = await runSensitive(["docker", "inspect", "--format", "{{json .Config.Env}}", resourceName]);
  let values;
  try {
    values = JSON.parse(result.stdout.trim());
  } catch {
    throw new Error("host resource environment inspection failed");
  }
  if (!Array.isArray(values) || values.some((value) => typeof value !== "string")) throw new Error("host resource environment is invalid");
  return values;
}

async function readDockerProcessEnvironment(resourceName) {
  const result = await runSensitive([
    "docker", "exec", resourceName,
    "sh", "-c", "tr '\\000' '\\n' </proc/1/environ"
  ]);
  const values = result.stdout.split(/\r?\n/).filter(Boolean);
  if (values.some((value) => typeof value !== "string")) {
    throw new Error("host resource process environment is invalid");
  }
  return values;
}

function parseEnvironment(values) {
  const result = {};
  for (const item of values) {
    const index = item.indexOf("=");
    if (index <= 0) continue;
    result[item.slice(0, index)] = item.slice(index + 1);
  }
  return result;
}

function parseEnvironmentFile(path) {
  return parseEnvironment(readFileSync(path, "utf8").split(/\r?\n/).filter(Boolean));
}

function normalizeRuntimeDatabaseURL(value, postgresResourceName, databaseName) {
  let parsed;
  try {
    parsed = new URL(value);
  } catch {
    throw new Error("provider runtime database URL is invalid");
  }
  if (!["postgres:", "postgresql:"].includes(parsed.protocol) || parsed.pathname !== `/${databaseName}` || !parsed.username || !parsed.password) {
    throw new Error("provider runtime database URL is invalid");
  }
  parsed.hostname = postgresResourceName;
  parsed.port = parsed.port || "5432";
  return parsed.toString();
}

function readRequiredSecret(path) {
  const value = readFileSync(path, "utf8").trim();
  if (value.length < 16 || /[\u0000\r\n]/.test(value)) throw new Error("provider secret is invalid");
  return value;
}

function writeEnvironmentFile(path, values) {
  const lines = [];
  for (const name of Object.keys(values).sort()) {
    const value = String(values[name] ?? "");
    if (!/^[A-Z][A-Z0-9_]*$/.test(name) || /[\u0000\r\n]/.test(value)) throw new Error("integrated Core environment is invalid");
    lines.push(`${name}=${value}`);
  }
  writePrivateFile(path, `${lines.join("\n")}\n`);
}

function writePrivateFile(path, value) {
  mkdirSync(dirname(path), { recursive: true, mode: 0o700 });
  chmodSync(dirname(path), 0o700);
  writeFileSync(path, value, { encoding: typeof value === "string" ? "utf8" : undefined, mode: 0o600 });
  chmodSync(path, 0o600);
}

async function spawnSupervised({
  plan,
  role,
  command,
  args,
  cwd,
  environment,
  logPath,
  configPath,
  markerPath
}) {
  const config = {
    schemaVersion: SUPERVISOR_CONFIG_SCHEMA,
    runId: plan.runId,
    role,
    markerPath,
    command,
    args,
    cwd,
    environment,
    logPath
  };
  writePrivateFile(configPath, JSON.stringify(config));
  const supervisor = await spawnDetached({
    command: process.execPath,
    args: ["scripts/launch/v2-013-operator-host-supervisor.mjs", configPath],
    cwd: plan.sourceRoot,
    environment: {},
    logPath
  });
  for (let attempt = 0; attempt < 200; attempt += 1) {
    try {
      const marker = readSupervisorMarker(markerPath, plan.runId, role);
      if (
        marker.pid === supervisor.pid &&
        marker.startTime === supervisor.startTime &&
        marker.commandDigest === supervisor.commandDigest &&
        processIdentityMatches(marker)
      ) {
        return { ...marker, markerPath };
      }
    } catch {
      // The supervisor may still be between process start and marker rename.
    }
    await new Promise((resolve) => setTimeout(resolve, 25));
  }
  if (processIdentityMatches(supervisor)) {
    try {
      process.kill(-supervisor.pid, "SIGTERM");
    } catch {
      // Preserve the readiness failure.
    }
  }
  throw new Error(`operator host ${role} supervisor did not journal`);
}

function readSupervisorMarker(markerPath, runId, role) {
  let marker;
  try {
    const info = lstatSync(markerPath);
    if (!info.isFile() || (info.mode & 0o077) !== 0) throw new Error("mode");
    marker = JSON.parse(readFileSync(markerPath, "utf8"));
  } catch {
    throw new Error("operator host supervisor marker is invalid");
  }
  const allowed = new Set(["schemaVersion", "runId", "role", "pid", "startTime", "commandDigest"]);
  if (
    !isRecord(marker) ||
    Object.keys(marker).some((key) => !allowed.has(key)) ||
    marker.schemaVersion !== SUPERVISOR_STATE_SCHEMA ||
    marker.runId !== runId ||
    marker.role !== role ||
    !Number.isSafeInteger(marker.pid) ||
    marker.pid <= 1 ||
    !/^\d+$/.test(marker.startTime ?? "") ||
    !/^[a-f0-9]{64}$/.test(marker.commandDigest ?? "")
  ) throw new Error("operator host supervisor marker is invalid");
  return marker;
}

function readSupervisorMarkerOptional(markerPath, runId, role) {
  try {
    return readSupervisorMarker(markerPath, runId, role);
  } catch (error) {
    try {
      lstatSync(markerPath);
    } catch (missing) {
      if (missing?.code === "ENOENT") return undefined;
    }
    throw error;
  }
}

function supervisorIdentityMatches(identity, role) {
  if (
    !isRecord(identity) ||
    identity.schemaVersion !== SUPERVISOR_STATE_SCHEMA ||
    identity.role !== role ||
    !isPrivateWorkerPath(identity.markerPath)
  ) return false;
  try {
    const marker = readSupervisorMarker(identity.markerPath, identity.runId, role);
    return (
      marker.pid === identity.pid &&
      marker.startTime === identity.startTime &&
      marker.commandDigest === identity.commandDigest &&
      processIdentityMatches(marker)
    );
  } catch {
    return false;
  }
}

async function spawnDetached({ command, args, cwd, environment, logPath }) {
  mkdirSync(dirname(logPath), { recursive: true, mode: 0o700 });
  chmodSync(dirname(logPath), 0o700);
  const descriptor = openSync(logPath, "a", 0o600);
  let child;
  try {
    child = spawn(command, args, {
      cwd,
      env: { ...process.env, ...environment },
      detached: true,
      windowsHide: true,
      stdio: ["ignore", descriptor, descriptor]
    });
  } finally {
    closeSync(descriptor);
  }
  await new Promise((resolve, reject) => {
    child.once("spawn", resolve);
    child.once("error", reject);
  });
  child.unref();
  await new Promise((resolve) => setTimeout(resolve, 50));
  return readProcessIdentity(child.pid);
}

function readProcessIdentity(pid) {
  if (!Number.isSafeInteger(pid) || pid <= 1) throw new Error("operator host process identity is invalid");
  const stat = readFileSync(`/proc/${pid}/stat`, "utf8");
  const closing = stat.lastIndexOf(")");
  const fields = stat.slice(closing + 2).split(" ");
  const startTime = fields[19];
  const command = readFileSync(`/proc/${pid}/cmdline`);
  if (!/^\d+$/.test(startTime) || command.length === 0) throw new Error("operator host process identity is invalid");
  return { pid, startTime, commandDigest: sha256(command) };
}

function processIdentityMatches(identity) {
  if (!isRecord(identity)) return false;
  try {
    const current = readProcessIdentity(identity.pid);
    return current.startTime === identity.startTime && current.commandDigest === identity.commandDigest;
  } catch {
    return false;
  }
}

async function waitForHTTP(url, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const response = await fetch(url, { redirect: "manual", signal: AbortSignal.timeout(2_000) });
      if (response.status === 200) return;
    } catch {
      // Condition polling owns the retry; no upstream body is logged.
    }
    await new Promise((resolve) => setTimeout(resolve, 250));
  }
  throw new Error("operator host readiness timed out");
}

async function probeHTTP200(url) {
  try {
    const response = await fetch(url, { redirect: "manual", signal: AbortSignal.timeout(2_000) });
    return response.status === 200;
  } catch {
    return false;
  }
}

async function runSensitive(argv, environment) {
  return runProcess(argv, environment, false);
}

async function runCommand(argv, environment) {
  return runProcess(argv, environment, true);
}

async function runProcess(argv, environment, sanitize) {
  if (!Array.isArray(argv) || argv.length === 0 || argv.some((value) => typeof value !== "string" || /[\u0000\r\n]/.test(value))) {
    throw new Error("host command is invalid");
  }
  return new Promise((resolve, reject) => {
    const child = spawn(argv[0], argv.slice(1), {
      stdio: ["ignore", "pipe", "pipe"],
      env: environment ? { ...process.env, ...environment } : process.env,
      windowsHide: true
    });
    let stdout = "";
    let stderr = "";
    child.stdout.on("data", (chunk) => { stdout += String(chunk); });
    child.stderr.on("data", (chunk) => { stderr += String(chunk); });
    child.once("error", () => reject(new Error("host command failed to start")));
    child.once("exit", (code) => {
      if (code !== 0) {
        const commandLabel = argv.slice(0, 2).join(" ");
        const detail = safeHostFailureDetail(`${stderr}\n${stdout}`);
        const failure = new Error(`host command ${commandLabel} failed with exit code ${code}${detail ? `: ${detail}` : ""}`);
        Object.defineProperty(failure, "safeOutput", {
          value: redact(`${stderr}\n${stdout}`).slice(-20_000),
          enumerable: false
        });
        reject(failure);
        return;
      }
      resolve({
        exitCode: 0,
        stdout: sanitize ? redact(stdout) : stdout,
        stderr: sanitize ? redact(stderr) : stderr
      });
    });
  });
}

function safeHostFailureDetail(value) {
  const safe = redact(value);
  const matches = safe.match(
    /(?:real operator auth fixture|hosted operator|operator host)[a-z0-9 _-]{1,180}(?:failed(?: with status \d+)?|invalid|unavailable)/gi
  );
  return matches?.at(-1)?.trim() ?? "";
}

function assertObservedTarget(observed, expectedMarker, label, requireHealthy) {
  if (
    !isRecord(observed) ||
    typeof observed.running !== "boolean" ||
    typeof observed.healthy !== "boolean" ||
    !exactMarker(observed.marker, expectedMarker)
  ) throw new Error(`${label} marker is invalid`);
  if (requireHealthy && (observed.running !== true || observed.healthy !== true)) throw new Error(`${label} is not healthy`);
}

function assertObservedResourceID(observed, expectedResourceID, label) {
  if (observed.resourceID === undefined) return;
  if (requireContainerID(observed.resourceID) !== requireContainerID(expectedResourceID)) {
    throw new Error(`${label} immutable resource changed`);
  }
}

function integratedCoreStateRecord(plan, observed) {
  if (
    isRecord(observed) &&
    observed.resourceID !== undefined &&
    observed.authorityFingerprint !== undefined
  ) {
    return {
      resourceName: plan.integratedTarget.resourceName,
      resourceID: requireContainerID(observed.resourceID),
      authorityFingerprint: requireFingerprint(observed.authorityFingerprint)
    };
  }
  return { resourceName: plan.integratedTarget.resourceName };
}

function isIntegratedCoreStateRecord(value, plan) {
  return (
    isRecord(value) &&
    value.resourceName === plan.integratedTarget.resourceName &&
    (
      hasExactKeys(value, ["resourceName"]) ||
      (
        hasExactKeys(value, ["resourceName", "resourceID", "authorityFingerprint"]) &&
        /^[a-f0-9]{64}$/.test(value.resourceID ?? "") &&
        /^[A-Za-z0-9_-]{8,128}$/.test(value.authorityFingerprint ?? "")
      )
    )
  );
}

function hasIntegratedCoreIdentity(value) {
  return isRecord(value) &&
    /^[a-f0-9]{64}$/.test(value.resourceID ?? "") &&
    /^[A-Za-z0-9_-]{8,128}$/.test(value.authorityFingerprint ?? "");
}

function assertPersistedIntegratedCore(persisted, observed) {
  if (!isRecord(persisted) || persisted.resourceID === undefined || persisted.authorityFingerprint === undefined) return;
  if (
    requireContainerID(persisted.resourceID) !== requireContainerID(observed?.resourceID) ||
    requireFingerprint(persisted.authorityFingerprint) !== requireFingerprint(observed?.authorityFingerprint)
  ) throw new Error("integrated Core immutable resource changed");
}

function assertDockerLabels(observed, composeProject, service, label) {
  if (
    !isRecord(observed) ||
    observed.labels?.["com.docker.compose.project"] !== composeProject ||
    observed.labels?.["com.docker.compose.service"] !== service
  ) throw new Error(`${label} marker is invalid`);
}

async function runCleanupStep(failures, label, operation) {
  try {
    await operation();
  } catch {
    failures.push(label);
  }
}

function cleanupFailureError(original, failures, fallbackMessage) {
  const originalMessage = original instanceof Error ? original.message : fallbackMessage;
  if (failures.length === 0) return original instanceof Error ? original : new Error(fallbackMessage);
  return new Error(`${originalMessage}; cleanup incomplete: ${failures.join(", ")}`, {
    cause: original instanceof Error ? original : undefined
  });
}

function validateActor(value, role) {
  if (
    !isRecord(value) ||
    !isUUID(value.actorId) ||
    !isUUID(value.deviceBindingId) ||
    !isAbsolutePath(value.sessionHandoffPath) ||
    !isAbsolutePath(value.serverProofStatePath)
  ) throw new Error(`${role} actor fixture is invalid`);
  return value;
}

function assertExactCapabilities(actual, expected, role) {
  if (
    !Array.isArray(actual) ||
    actual.length !== expected.length ||
    new Set(actual).size !== actual.length ||
    expected.some((capability) => !actual.includes(capability))
  ) throw new Error(`${role} actor capability set is invalid`);
}

function sameStringSet(actual, expected) {
  return (
    Array.isArray(actual) &&
    actual.every((value) => typeof value === "string") &&
    JSON.stringify([...actual].sort()) === JSON.stringify([...expected].sort())
  );
}

function sameBooleanMap(actual, expected) {
  return (
    isRecord(actual) &&
    Object.keys(actual).length === Object.keys(expected).length &&
    Object.entries(expected).every(([key, value]) => actual[key] === value)
  );
}

function exactMarker(actual, expected) {
  return isRecord(actual) &&
    Object.keys(actual).length === Object.keys(expected).length &&
    Object.keys(expected).every((key) => actual[key] === expected[key]);
}

function requireRunID(value) {
  if (typeof value !== "string" || !/^[a-z0-9][a-z0-9-]{2,62}$/.test(value)) throw new Error("host run ID is invalid");
  return value;
}

function requirePort(value, label) {
  const string = String(value);
  if (!/^\d{4,5}$/.test(string) || Number(string) < 1024 || Number(string) > 65535) throw new Error(`${label} port is invalid`);
  return string;
}

function requirePrivateRoot(value) {
  if (!isPrivateWorkerPath(value) || !value.replaceAll("\\", "/").startsWith("/var/tmp/zapna-v2-013-operator-host/")) {
    throw new Error("operator host private root is invalid");
  }
  return normalize(value);
}

function requireChildPath(value, root, label) {
  if (!isAbsolutePath(value)) throw new Error(`${label} path is invalid`);
  const normalizedRoot = normalize(root).replaceAll("\\", "/").replace(/\/+$/, "");
  const normalizedValue = normalize(value).replaceAll("\\", "/");
  if (!normalizedValue.startsWith(`${normalizedRoot}/`) || normalizedValue.split("/").includes("..")) {
    throw new Error(`${label} path is outside the private root`);
  }
  return value;
}

function requireSourceRoot(value) {
  if (typeof value !== "string" || !isAbsolute(value) || /[\u0000\r\n]/.test(value)) throw new Error("operator host source root is invalid");
  return value;
}

function requireProviderSecretRoot(value) {
  if (
    !isPrivateWorkerPath(value) ||
    !/^\/var\/tmp\/zapna-operator-host-v2-029-secrets-[a-z0-9-]{6,64}$/.test(value.replaceAll("\\", "/"))
  ) throw new Error("provider secret root is invalid");
  return value;
}

function requireAuthEvidencePath(value, composeProject) {
  const normalized = typeof value === "string" ? value.replaceAll("\\", "/") : "";
  if (
    !normalized.startsWith("/home/") ||
    !normalized.endsWith(`/docs/release/production-readiness/v2-026/evidence/docker-emulation/${composeProject}/docker-evidence.env`) ||
    normalized.split("/").includes("..")
  ) throw new Error("auth evidence environment path is invalid");
  return value;
}

function requireLoopbackOrigin(value, label) {
  let parsed;
  try {
    parsed = new URL(value);
  } catch {
    throw new Error(`${label} is invalid`);
  }
  const hostname = parsed.hostname.replace(/^\[|\]$/g, "").toLowerCase();
  if (
    parsed.protocol !== "http:" ||
    !["127.0.0.1", "localhost", "::1"].includes(hostname) ||
    parsed.username ||
    parsed.password ||
    parsed.pathname !== "/" ||
    parsed.search ||
    parsed.hash
  ) throw new Error(`${label} must be loopback`);
  return parsed.origin;
}

function requireHTTPSOrigin(value, label) {
  let parsed;
  try {
    parsed = new URL(value);
  } catch {
    throw new Error(`${label} is invalid`);
  }
  if (parsed.protocol !== "https:" || parsed.username || parsed.password || parsed.pathname !== "/" || parsed.search || parsed.hash) {
    throw new Error(`${label} is invalid`);
  }
  return parsed.origin;
}

function isPrivateWorkerPath(value) {
  const normalized = typeof value === "string" ? value.replaceAll("\\", "/") : "";
  return normalized.startsWith("/var/tmp/") && !normalized.split("/").includes("..") && !/[\u0000\r\n]/.test(normalized);
}

function isAbsolutePath(value) {
  return typeof value === "string" && isAbsolute(value) && !/[\u0000\r\n]/.test(value);
}

function isSafeName(value) {
  return typeof value === "string" && /^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,127}$/.test(value);
}

function isUUID(value) {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value);
}

function isSafeModel(value) {
  return typeof value === "string" && /^[a-z0-9][a-z0-9.-]{2,63}$/.test(value);
}

function isRecord(value) {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function requireFingerprint(value) {
  if (typeof value !== "string" || !/^[A-Za-z0-9_-]{8,128}$/.test(value)) throw new Error("authority fingerprint is invalid");
  return value;
}

function requireContainerID(value) {
  const normalized = typeof value === "string" ? value.replace(/^sha256:/, "").toLowerCase() : "";
  if (!/^[a-f0-9]{64}$/.test(normalized)) throw new Error("host container ID is invalid");
  return normalized;
}

function requireImageID(value) {
  const normalized = typeof value === "string" ? value.replace(/^sha256:/, "").toLowerCase() : "";
  if (!/^[a-f0-9]{64}$/.test(normalized)) throw new Error("host image ID is invalid");
  return normalized;
}

function assertTargetBindings(bindings, plan) {
  if (!isRecord(bindings)) throw new Error("operator host target bindings are invalid");
  const expected = {
    providerCore: [plan.providerTarget.composeProject, plan.providerTarget.resourceName, true],
    providerPostgres: [plan.providerTarget.composeProject, plan.providerTarget.postgresResourceName, false],
    authCore: [plan.authTarget.composeProject, plan.authTarget.coreResourceName, false],
    authKratos: [plan.authTarget.composeProject, plan.authTarget.resourceName, true]
  };
  if (
    Object.keys(bindings).length !== Object.keys(expected).length ||
    Object.entries(expected).some(([key, [composeProject, resourceName, hasAuthorityFingerprint]]) => {
      const binding = bindings[key];
      return (
        !isRecord(binding) ||
        !hasExactKeys(
          binding,
          hasAuthorityFingerprint
            ? ["composeProject", "resourceName", "resourceID", "authorityFingerprint"]
            : ["composeProject", "resourceName", "resourceID"]
        ) ||
        binding.composeProject !== composeProject ||
        binding.resourceName !== resourceName ||
        !/^[a-f0-9]{64}$/.test(binding.resourceID ?? "")
      );
    }) ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(bindings.providerCore.authorityFingerprint ?? "") ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(bindings.authKratos.authorityFingerprint ?? "")
  ) throw new Error("operator host target bindings are invalid");
}

function sameBindings(left, right) {
  return isRecord(left) && isRecord(right) && JSON.stringify(left) === JSON.stringify(right);
}

function legacyBindingsMatch(legacyBindings, plan, bindings, provider, auth) {
  return (
    isRecord(legacyBindings) &&
    legacyBindings.provider?.composeProject === plan.providerTarget.composeProject &&
    legacyBindings.provider?.resourceName === plan.providerTarget.resourceName &&
    legacyBindings.provider?.resourceID === bindings.providerCore.resourceID &&
    legacyBindings.provider?.markerPath === plan.providerTarget.markerPath &&
    authorityFingerprintMatches(
      legacyBindings.provider?.authorityFingerprint,
      bindings.providerCore.authorityFingerprint,
      provider?.legacyAuthorityFingerprint
    ) &&
    legacyBindings.auth?.composeProject === plan.authTarget.composeProject &&
    legacyBindings.auth?.resourceName === plan.authTarget.resourceName &&
    legacyBindings.auth?.resourceID === bindings.authKratos.resourceID &&
    legacyBindings.auth?.markerPath === plan.authTarget.markerPath &&
    authorityFingerprintMatches(
      legacyBindings.auth?.authorityFingerprint,
      bindings.authKratos.authorityFingerprint,
      auth?.legacyAuthorityFingerprint
    )
  );
}

function bindingsMatchWithFingerprintUpgrade(persisted, observed, provider, auth) {
  if (sameBindings(persisted, observed)) return true;
  if (
    !isRecord(persisted) ||
    !isRecord(observed) ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(provider?.legacyAuthorityFingerprint ?? "") ||
    !/^[A-Za-z0-9_-]{8,128}$/.test(auth?.legacyAuthorityFingerprint ?? "")
  ) return false;
  const legacyObserved = snapshotState(observed);
  legacyObserved.providerCore.authorityFingerprint = provider.legacyAuthorityFingerprint;
  legacyObserved.authKratos.authorityFingerprint = auth.legacyAuthorityFingerprint;
  return sameBindings(persisted, legacyObserved);
}

function authorityFingerprintMatches(persisted, current, legacy) {
  return persisted === current || (
    /^[A-Za-z0-9_-]{8,128}$/.test(legacy ?? "") &&
    persisted === legacy
  );
}

function hasExactKeys(value, expectedKeys) {
  if (!isRecord(value)) return false;
  const actualKeys = Object.keys(value);
  return actualKeys.length === expectedKeys.length && expectedKeys.every((key) => actualKeys.includes(key));
}

function operatorFixtureFingerprint(plan) {
  return sha256(JSON.stringify({
    tenantId: plan.actors.tenantId,
    storeId: plan.actors.storeId,
    outletId: plan.actors.outletId,
    creatorActorId: plan.actors.creator.actorId,
    creatorDeviceBindingId: plan.actors.creator.deviceBindingId,
    approverActorId: plan.actors.approver.actorId,
    approverDeviceBindingId: plan.actors.approver.deviceBindingId
  }));
}

function deepFreeze(value) {
  if (Array.isArray(value)) {
    for (const item of value) deepFreeze(item);
  } else if (isRecord(value)) {
    for (const item of Object.values(value)) deepFreeze(item);
  }
  return Object.freeze(value);
}

function snapshotState(value) {
  return value === undefined ? undefined : JSON.parse(JSON.stringify(value));
}

function sha256(value) {
  return createHash("sha256").update(value).digest("hex");
}

function readJSONFile(path, label) {
  try {
    return JSON.parse(readFileSync(path, "utf8"));
  } catch {
    throw new Error(`${label} is invalid`);
  }
}

function redact(value) {
  return String(value ?? "")
    .replace(/("?(?:password|secret|token|bearer|hmac|proof)[^"=\s]*"?\s*[=:]\s*)("[^"]*"|\S+)/gi, "$1<redacted>")
    .replace(/:\/\/[^:/\s]+:[^@\s]+@/g, "://<redacted>@")
    .slice(0, 20_000);
}

function parseArgs(argv) {
  const mode = argv[2] ?? "status";
  const configPath =
    argv[3] ??
    process.env.ZAPNA_OPERATOR_HOST_STACK_CONFIG ??
    resolve(process.cwd(), ".codex-local", "operator-host-config.json");
  if (!["start", "status", "stop"].includes(mode) || !isAbsolute(configPath)) {
    throw new Error("operator host stack configuration is invalid");
  }
  const config = readJSONFile(configPath, "operator host stack configuration");
  if (!isRecord(config)) throw new Error("operator host stack configuration is invalid");
  return { mode, config };
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  const { mode, config } = parseArgs(process.argv);
  const stack = createOperatorHostStack(config);
  const operation = mode === "start" ? stack.start() : mode === "stop" ? stack.stop() : stack.status();
  operation.then((result) => process.stdout.write(`${JSON.stringify(result)}\n`)).catch((error) => {
    process.stderr.write(`${error instanceof Error ? error.message : "operator host stack failed"}\n`);
    process.exitCode = 1;
  });
}
