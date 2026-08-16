import { spawn } from "node:child_process";
import { randomUUID } from "node:crypto";
import { existsSync } from "node:fs";
import { chmod } from "node:fs/promises";
import { createServer } from "node:net";
import path from "node:path";
import { setTimeout as delay } from "node:timers/promises";
import { runProcess } from "./process.mjs";

export class AndroidGoldenDriver {
  constructor({ device, mode, secretStore, repoRoot, apps = {}, appApiOrigin, diagnostics }) {
    this.device = device;
    this.mode = mode;
    this.secretStore = secretStore;
    this.repoRoot = repoRoot;
    this.apps = apps;
    this.appApiOrigin = appApiOrigin;
    this.diagnostics = diagnostics;
  }

  async execute(stageApp) {
    const app = { ...(this.apps[stageApp?.actor] ?? {}), ...stageApp };
    assertApp(app);
    const session = `phase1-${app.actor}`;
    const devServer = await this.startDevServer(app);
    const launchURL = devServer?.launchURL ?? app.url;
    const continueCurrentExperience = this.activeActor === app.actor;
    this.diagnostics?.clearSafeFailures?.();
    this.diagnostics?.beginSessionCapture?.(app.actor);
    try {
      const appOpen = await this.command([
        "open", androidAgentDeviceTarget(app),
        "--platform", "android",
        "--device", this.device,
        "--session", session,
        ...(!continueCurrentExperience ? ["--relaunch"] : []),
      ], [0, 1]);
      let experienceOpen;
      if (!continueCurrentExperience && launchURL) {
        experienceOpen = await this.command(
          ["open", launchURL, "--session", session],
          [0, 1],
        );
      }
      this.activeActor = app.actor;
      try {
        // Opening Expo Go can replace its launcher activity before agent-device
        // receives the completion signal, and native maps can make a diagnostic
        // snapshot unavailable. The ordered durable waits below are the actual
        // readiness proof for every golden interaction.
        const snapshot = await this.command(
          ["snapshot", "-i", "--session", session],
          [0, 1],
        );
        const targetOpen = experienceOpen ?? appOpen;
        const expectedBundle = app.host_app === "Expo Go"
          ? "host.exp.exponent"
          : app.package;
        const snapshotHasExpectedApp = snapshot.exitCode === 0
          && String(snapshot.stdout ?? "").includes(expectedBundle);
        if (targetOpen.exitCode !== 0 && !snapshotHasExpectedApp) {
          const unavailable = new Error("named Android device or app could not be opened");
          unavailable.code = "android.device_unavailable";
          throw unavailable;
        }
        for (const step of app.steps) {
          try {
            await this.step(session, step, app);
          } catch (error) {
            const uiFailure = authStepDiagnosticRequired(step)
              ? await this.safeUIFailureCode(session)
              : undefined;
            await this.capturePrivateFailureScreenshot(session, app.actor);
            const failed = new Error(
              `Android golden step failed: ${safeStepDescription(step)}`
              + (uiFailure ? ` (${uiFailure})` : ""),
              { cause: error },
            );
            failed.code = uiFailure ?? error?.code;
            throw failed;
          }
        }
      } finally {
        await this.command(["close", "--session", session], [0, 1]);
      }
    } catch (error) {
      const failure = this.diagnostics?.latestSafeFailure?.();
      if (!failure) {
        const otpSend = this.diagnostics?.latestSafeExchangeFor?.("POST", "/v1/auth/otp/send");
        const exchange = this.diagnostics?.latestSafeExchange?.();
        if (!exchange) throw error;
        throw new Error(
          `${error?.message ?? "Android golden flow failed"}`
          + (otpSend ? `; OTP send HTTP ${otpSend.status}` : "")
          + "; last API exchange "
          + `${exchange.method} ${exchange.pathname} HTTP ${exchange.status}`,
          { cause: error },
        );
      }
      const problem = [
        `Android ${failure.method} ${failure.pathname} failed with HTTP ${failure.status}`,
        failure.code ? `(${failure.code})` : "",
        failure.meta ? `[${failure.meta.field}:${failure.meta.reason_code}]` : "",
      ].filter(Boolean).join(" ");
      const exchangeSummary = this.diagnostics?.safeExchangeSummary?.()
        ?.map((exchange) => `${exchange.method} ${exchange.pathname} ${exchange.status}`)
        .join(", ");
      const diagnosed = new Error(
        problem + (exchangeSummary ? `; exchanges ${exchangeSummary}` : ""),
        { cause: error },
      );
      diagnosed.code = failure.code ?? `http.${failure.status}`;
      throw diagnosed;
    } finally {
      this.diagnostics?.endSessionCapture?.(app.actor);
      await devServer?.close();
    }
    return { actor: app.actor, package: app.package, outcome: app.expected_outcome };
  }

  async startDevServer(app) {
    if (!app.dev_server) return undefined;
    if (this.mode !== "demo") throw new Error("Expo Go is allowed only in demo golden runs");
    if (!this.repoRoot || !this.appApiOrigin) throw new Error("Android demo server is not configured");
    const expected = {
      customer: { filter: "@zapna/customer-app", project_dir: "apps/customer-app" },
      picker: { filter: "@zapna/picker-app", project_dir: "apps/picker-app" },
      rider: { filter: "@zapna/rider-app", project_dir: "apps/rider-app" },
    }[app.actor];
    if (
      app.dev_server.filter !== expected.filter
      || app.dev_server.project_dir !== expected.project_dir
      || !Number.isInteger(app.dev_server.port)
      || app.dev_server.port < 1024
      || app.dev_server.port > 65535
    ) {
      throw new Error("Android demo server configuration is invalid");
    }
    if (app.host_app !== "Expo Go" || app.url !== `exp://10.0.2.2:${app.dev_server.port}`) {
      throw new Error("Android demo app must use its exact Expo Go URL");
    }
    const pnpmArgs = expoDevServerArguments(app);
    await assertPortAvailable(app.dev_server.port);
    const devSession = randomUUID();
    const processCommand = expoDevServerProcess(pnpmArgs);
    const child = spawn(processCommand.command, processCommand.args, {
      cwd: path.resolve(this.repoRoot, app.dev_server.project_dir),
      env: {
        ...process.env,
        CI: "1",
        NODE_ENV: "development",
        EXPO_NO_TELEMETRY: "1",
        EXPO_PUBLIC_ZAPNA_API_URL: this.appApiOrigin,
        EXPO_PUBLIC_KRATOS_URL: this.appApiOrigin,
        ZAPNA_PHASE1_GOLDEN_ANDROID_HTTP: "1",
        ZAPNA_PHASE1_GOLDEN_DEV_SESSION: devSession,
      },
      stdio: "ignore",
      windowsHide: true,
    });
    try {
      await waitForDevServer(child, app.dev_server.port);
      await prewarmExpoBundle(app.dev_server.port, {
        expectedDevSession: devSession,
      });
    } catch (error) {
      await closeOwnedProcess(child);
      throw error;
    }
    return {
      launchURL: `${app.url}?goldenDevSession=${encodeURIComponent(devSession)}`,
      close: async () => await closeOwnedProcess(child),
    };
  }

  async step(session, step, app = {}) {
    if (step.action === "open_customer_address_form") {
      if (
        this.mode !== "demo"
        || app.actor !== "customer"
        || typeof app.url !== "string"
        || !/^\/--\/onboarding\/address-details\?[^\r\n]{1,4096}$/.test(app.address_route ?? "")
      ) {
        throw new Error("Android customer address route is invalid");
      }
      try {
        await this.command(
          [
            "open",
            androidAgentDeviceTarget(app),
            `${app.url}${app.address_route}`,
            "--platform",
            "android",
            "--device",
            this.device,
            "--session",
            session,
          ],
          [0, 1],
        );
      } catch {
        // Expo may replace the launcher activity before agent-device receives its
        // completion signal. The next exact form wait is the navigation proof.
      }
      await this.openDeepLink(`${app.url}${app.address_route}`);
      return;
    }
    if (step.action === "set_location") {
      const latitude = finiteCoordinate(step.latitude, -90, 90, "latitude");
      const longitude = finiteCoordinate(step.longitude, -180, 180, "longitude");
      await this.command([
        "settings", "location", "set", String(latitude), String(longitude),
        "--session", session,
      ]);
      return;
    }
    if (step.action === "grant_permission") {
      if (!["location", "notifications"].includes(step.permission)) {
        throw new Error("Android golden permission is not allowlisted");
      }
      await this.command([
        "settings", "permission", "grant", step.permission,
        "--session", session,
      ], [0, 1]);
      return;
    }
    if (step.action === "dismiss_keyboard") {
      await this.command(["keyboard", "dismiss", "--session", session], [0, 1]);
      return;
    }
    if (step.action === "press") {
      await this.command(["press", selector(step.selector), "--settle", "--session", session]);
      return;
    }
    if (step.action === "press_if_present") {
      const target = selector(step.selector);
      const wait = await this.command([
        "wait", target, String(step.timeout_ms ?? 3_000), "--session", session,
      ], [0, 1]);
      if (wait.exitCode === 0) {
        await this.command(["press", target, "--settle", "--session", session]);
      }
      return;
    }
    if (step.action === "scroll") {
      if (!["up", "down", "top", "bottom"].includes(step.direction)) {
        throw new Error("Android golden scroll direction is invalid");
      }
      const args = ["scroll", step.direction];
      if (step.amount !== undefined) {
        if (
          typeof step.amount !== "number"
          || !Number.isFinite(step.amount)
          || step.amount <= 0
          || step.amount > 1
        ) {
          throw new Error("Android golden scroll amount is invalid");
        }
        args.push(String(step.amount));
      }
      args.push("--session", session);
      await this.command(args);
      return;
    }
    if (step.action === "fill") {
      const value = await this.fillValue(step);
      await this.command(["fill", selector(step.selector), String(value), "--settle", "--session", session]);
      return;
    }
    if (step.action === "fill_if_present") {
      const target = selector(step.selector);
      const successSelectors = Array.isArray(step.success_selectors)
        ? step.success_selectors.map((candidate) => selector(candidate))
        : step.success_selector
          ? [selector(step.success_selector)]
          : [];
      if (successSelectors.length > 5) {
        throw new Error("Android conditional fill accepts at most five destination selectors");
      }
      const wait = await this.command([
        "wait", target, String(step.timeout_ms ?? 3_000), "--session", session,
      ], [0, 1]);
      if (wait.exitCode === 0) {
        const value = await this.fillValue(step);
        const fill = await this.command([
          "fill", target, String(value), "--settle", "--session", session,
        ], successSelectors.length > 0 ? [0, 1] : [0]);
        if (fill.exitCode !== 0) {
          const deadline = Date.now() + (step.success_timeout_ms ?? 10_000);
          while (Date.now() < deadline) {
            for (const destination of successSelectors) {
              const present = await this.command([
                "wait", destination, "250", "--session", session,
              ], [0, 1]);
              if (present.exitCode === 0) return;
            }
          }
          throw new Error("Android conditional fill did not reach a declared destination");
        }
      }
      return;
    }
    if (step.action === "wait_any") {
      const selectors = Array.isArray(step.selectors)
        ? step.selectors.map((candidate) => selector(candidate))
        : [];
      if (selectors.length < 2 || selectors.length > 5) {
        throw new Error("Android wait_any requires two to five durable selectors");
      }
      const deadline = Date.now() + (step.timeout_ms ?? 10_000);
      while (Date.now() < deadline) {
        for (const target of selectors) {
          const present = await this.command([
            "wait", target, "250", "--session", session,
          ], [0, 1]);
          if (present.exitCode === 0) return;
        }
      }
      throw new Error("Android wait_any did not find an allowlisted selector");
    }
    if (step.action === "wait") {
      const timeout = String(step.timeout_ms ?? 10_000);
      if (step.text) await this.command(["wait", "text", step.text, timeout, "--session", session]);
      else await this.command(["wait", selector(step.selector), timeout, "--session", session]);
      return;
    }
    throw new Error(`unsupported Android golden action: ${step.action}`);
  }

  async fillValue(step) {
    let value = step.value;
    if (step.secret) {
      if (this.mode !== "demo") throw new Error("production secrets are never passed to agent-device");
      value = await this.secretStore.read(step.secret);
    } else if (step.secret_path) {
      if (this.mode !== "demo") throw new Error("production secrets are never passed to agent-device");
      value = await this.secretStore.readPath(step.secret_path);
    }
    return value;
  }

  async command(args, allowExitCodes = [0]) {
    const invocation = agentDeviceInvocation(args);
    return await runProcess(invocation.command, invocation.args, { capture: true, allowExitCodes });
  }

  async openDeepLink(uri) {
    const invocation = androidDeepLinkInvocation(uri);
    return await runProcess(invocation.command, invocation.args, { capture: true });
  }

  async safeUIFailureCode(session) {
    try {
      const snapshot = await this.command(["snapshot", "-i", "--session", session]);
      const code = safeUIFailureCode(snapshot.stdout);
      if (code) return code;
    } catch {
      // Fall through to exact allowlisted selector probes.
    }
    for (const [testID, code] of safeUIFailureSelectors) {
      try {
        const present = await this.command([
          "wait", `id='${testID}'`, "250", "--session", session,
        ], [0, 1]);
        if (present.exitCode === 0) return code;
      } catch {
        // Diagnostics must never replace the original Android failure.
      }
    }
    return undefined;
  }

  async capturePrivateFailureScreenshot(session, actor) {
    if (!["customer", "picker", "rider"].includes(actor)) return;
    const privateDirectory = this.secretStore?.root;
    if (typeof privateDirectory !== "string" || !path.isAbsolute(privateDirectory)) return;
    const target = path.join(privateDirectory, `android-${actor}-failure.png`);
    try {
      await this.command(["screenshot", "--out", target, "--session", session]);
      try {
        await chmod(target, 0o600);
      } catch (error) {
        if (process.platform !== "win32") throw error;
      }
    } catch {
      // The product failure remains authoritative if screenshot capture fails.
    }
  }
}

export function expoDevServerArguments(app) {
  return [
    "--filter", app.dev_server.filter,
    "exec", "expo", "start", "--go", "--port", String(app.dev_server.port),
  ];
}

export function expoDevServerProcess(
  pnpmArgs,
  {
    platform = process.platform,
    pnpmHome = process.env.PNPM_HOME,
    pathEnvironment = process.env.PATH,
    exists = existsSync,
  } = {},
) {
  if (platform !== "win32") {
    return { command: "pnpm", args: pnpmArgs };
  }
  const platformPath = path.win32;
  const searchDirectories = [
    pnpmHome,
    ...String(pathEnvironment ?? "").split(platformPath.delimiter),
  ].filter((entry, index, entries) =>
    typeof entry === "string"
    && platformPath.isAbsolute(entry)
    && entries.indexOf(entry) === index
  );
  const pnpmScript = searchDirectories
    .map((directory) => platformPath.join(directory, "pnpm.ps1"))
    .find((candidate) => exists(candidate));
  if (!pnpmScript) {
    throw new Error("Android demo pnpm launcher is unavailable");
  }
  return {
    command: "pwsh.exe",
    args: [
      "-NoLogo",
      "-NoProfile",
      "-NonInteractive",
      "-File",
      pnpmScript,
      ...pnpmArgs,
    ],
  };
}

export async function assertPortAvailable(port) {
  if (!Number.isInteger(port) || port < 1024 || port > 65535) {
    throw new Error("Android demo server port is invalid");
  }
  await new Promise((resolve, reject) => {
    const server = createServer();
    server.unref();
    server.once("error", (error) => {
      reject(
        error?.code === "EADDRINUSE"
          ? new Error("Android demo server port is already in use")
          : error,
      );
    });
    server.listen({ host: "127.0.0.1", port, exclusive: true }, () => {
      server.close(resolve);
    });
  });
}

export async function prewarmExpoBundle(
  port,
  {
    fetchImpl = globalThis.fetch,
    timeoutMs = 300_000,
    expectedDevSession,
  } = {},
) {
  if (!Number.isInteger(port) || port < 1024 || port > 65535) {
    throw new Error("Android demo server port is invalid");
  }
  if (typeof fetchImpl !== "function") throw new Error("Android demo bundle fetch is unavailable");
  const signal = AbortSignal.timeout(timeoutMs);
  const manifestResponse = await fetchImpl(`http://127.0.0.1:${port}`, {
    headers: {
      accept: "application/expo+json,application/json",
      "expo-platform": "android",
      "expo-runtime-version": "exposdk:54.0.0",
    },
    signal,
  });
  if (!manifestResponse.ok) throw new Error("Android demo manifest prewarm failed");
  const manifest = await manifestResponse.json();
  if (
    typeof expectedDevSession === "string"
    && manifest?.extra?.expoClient?.extra?.zapna?.goldenDevSession !== expectedDevSession
  ) {
    throw new Error("Android demo manifest belongs to a stale dev server");
  }
  const bundleURL = new URL(manifest?.launchAsset?.url ?? "");
  if (
    bundleURL.protocol !== "http:"
    || !["10.0.2.2", "127.0.0.1"].includes(bundleURL.hostname)
    || bundleURL.port !== String(port)
    || !bundleURL.pathname.endsWith(".bundle")
  ) {
    throw new Error("Android demo manifest returned an invalid bundle URL");
  }
  bundleURL.hostname = "127.0.0.1";
  const bundleResponse = await fetchImpl(bundleURL, { signal });
  if (!bundleResponse.ok || !bundleResponse.body) {
    throw new Error("Android demo bundle prewarm failed");
  }
  const maximumBytes = 64 * 1024 * 1024;
  const declaredBytes = Number(bundleResponse.headers.get("content-length") ?? "0");
  if (Number.isFinite(declaredBytes) && declaredBytes > maximumBytes) {
    throw new Error("Android demo bundle exceeded its bounded size");
  }
  let receivedBytes = 0;
  for await (const chunk of bundleResponse.body) {
    receivedBytes += chunk.byteLength;
    if (receivedBytes > maximumBytes) {
      throw new Error("Android demo bundle exceeded its bounded size");
    }
  }
  return { receivedBytes };
}

export function safeUIFailureCode(snapshot) {
  const source = String(snapshot ?? "");
  const match = source.match(
    /\bgolden-(?:customer|picker|rider)-send-error-(invalid_input|provider_unavailable|client_type_error|client_reference_error|client_exception|runtime_platform|secure_random_uuid|secure_random_bytes|send_response)\b/,
  );
  if (match) return `android.auth.${match[1]}`;
  if (/\bgolden-customer-send-pending\b/.test(source)) return "android.auth.send_pending";
  if (/\bgolden-customer-phone-ready\b/.test(source)) return "android.auth.phone_ready";
  if (/\bgolden-customer-phone-not-ready\b/.test(source)) return "android.auth.phone_not_ready";
  return undefined;
}

const safeUIFailureSelectors = Object.freeze([
  ["golden-customer-send-error-invalid_input", "android.auth.invalid_input"],
  ["golden-customer-send-error-provider_unavailable", "android.auth.provider_unavailable"],
  ["golden-customer-send-error-client_type_error", "android.auth.client_type_error"],
  ["golden-customer-send-error-client_reference_error", "android.auth.client_reference_error"],
  ["golden-customer-send-error-client_exception", "android.auth.client_exception"],
  ["golden-customer-send-error-runtime_platform", "android.auth.runtime_platform"],
  ["golden-customer-send-error-secure_random_uuid", "android.auth.secure_random_uuid"],
  ["golden-customer-send-error-secure_random_bytes", "android.auth.secure_random_bytes"],
  ["golden-customer-send-error-send_response", "android.auth.send_response"],
  ["golden-customer-send-pending", "android.auth.send_pending"],
  ["golden-customer-phone-ready", "android.auth.phone_ready"],
  ["golden-customer-phone-not-ready", "android.auth.phone_not_ready"],
  ["golden-customer-verify-error-native_verify", "android.auth.native_verify"],
  ["golden-customer-verify-error-secure_store_open", "android.auth.secure_store_open"],
  ["golden-customer-verify-error-secure_store_session", "android.auth.secure_store_session"],
  ["golden-customer-verify-error-secure_store_proof", "android.auth.secure_store_proof"],
  ["golden-customer-verify-error-secure_read_session", "android.auth.secure_read_session"],
  ["golden-customer-verify-error-secure_read_proof", "android.auth.secure_read_proof"],
  ["golden-customer-verify-error-session_context", "android.auth.session_context"],
  ["golden-customer-verify-error-session_context_transport", "android.auth.session_context_transport"],
  ["golden-customer-verify-error-session_context_response", "android.auth.session_context_response"],
  ["golden-customer-verify-error-session_context_contract", "android.auth.session_context_contract"],
]);

export function safeStepDescription(step) {
  const action = /^(?:open_customer_address_form|set_location|grant_permission|dismiss_keyboard|press|press_if_present|scroll|fill|fill_if_present|wait|wait_any)$/.test(step?.action ?? "")
    ? step.action
    : "unknown";
  if (typeof step?.selector === "string") return `${action} ${selector(step.selector)}`;
  if (action === "grant_permission" && ["location", "notifications"].includes(step?.permission)) {
    return `${action} ${step.permission}`;
  }
  if (action === "scroll" && ["up", "down", "top", "bottom"].includes(step?.direction)) {
    return `${action} ${step.direction}`;
  }
  return action;
}

function authStepDiagnosticRequired(step) {
  const safeShape = JSON.stringify({
    selector: step?.selector,
    selectors: step?.selectors,
  });
  return /golden-customer-(?:phone|otp|verify|send)/.test(safeShape);
}

export function androidAgentDeviceTarget(app) {
  if (app?.host_app === "Expo Go") return "Exponent";
  return app?.host_app ?? app?.package;
}

export function agentDeviceInvocation(args, options = {}) {
  const platform = options.platform ?? process.platform;
  if (platform !== "win32") return { command: "agent-device", args };
  const platformPath = path.win32;
  const pathValue = options.pathValue ?? process.env.PATH ?? "";
  const exists = options.exists ?? existsSync;
  const nodeExecutable = options.nodeExecutable ?? process.execPath;
  for (const rawDirectory of pathValue.split(platformPath.delimiter)) {
    const directory = rawDirectory.trim().replace(/^"(.*)"$/, "$1");
    if (!directory) continue;
    const entrypoint = platformPath.join(
      directory,
      "node_modules",
      "agent-device",
      "bin",
      "agent-device.mjs",
    );
    if (exists(entrypoint)) {
      return { command: nodeExecutable, args: [entrypoint, ...args] };
    }
  }
  throw new Error("agent-device is not installed on the golden runner PATH");
}

export function androidDeepLinkInvocation(uri) {
  if (
    typeof uri !== "string"
    || !/^exp:\/\/10\.0\.2\.2:\d{4,5}\/--\/[^\r\n']{1,4096}$/.test(uri)
  ) {
    throw new Error("Android demo deep link is invalid");
  }
  return {
    command: "adb",
    args: [
      "-e",
      "shell",
      "am",
      "start",
      "-W",
      "-a",
      "android.intent.action.VIEW",
      "-d",
      `'${uri}'`,
    ],
  };
}

function finiteCoordinate(value, minimum, maximum, label) {
  if (typeof value !== "number" || !Number.isFinite(value) || value < minimum || value > maximum) {
    throw new Error(`Android golden ${label} is invalid`);
  }
  return value;
}

function selector(value) {
  if (typeof value !== "string" || !/^(?:id|label|role)=["'][^"'\r\n]{1,120}["']$/.test(value)) {
    throw new Error("Android steps require a durable id/label/role selector");
  }
  return value;
}

function assertApp(app) {
  if (!/^(customer|picker|rider)$/.test(app?.actor ?? "")) throw new Error("invalid Android golden actor");
  if (!/^com\.zapna\.(?:customer|picker|rider)$/.test(app?.package ?? "")) {
    throw new Error("invalid Android package");
  }
  if (!Array.isArray(app.steps) || app.steps.length === 0) throw new Error("Android golden app requires steps");
  if (typeof app.expected_outcome !== "string" || app.expected_outcome.trim() === "") {
    throw new Error("Android golden app requires a named outcome");
  }
}

async function waitForDevServer(child, port) {
  const deadline = Date.now() + 90_000;
  while (Date.now() < deadline) {
    if (child.exitCode !== null) throw new Error("Android demo server exited before becoming ready");
    try {
      await fetch(`http://127.0.0.1:${port}`, { signal: AbortSignal.timeout(1_000) });
      return;
    } catch {
      await delay(500);
    }
  }
  await closeOwnedProcess(child);
  throw new Error("Android demo server did not become ready");
}

async function closeOwnedProcess(child) {
  if (child.exitCode !== null) return;
  if (process.platform === "win32") {
    await new Promise((resolve) => {
      const killer = spawn("taskkill.exe", ["/pid", String(child.pid), "/t", "/f"], {
        stdio: "ignore",
        windowsHide: true,
      });
      killer.once("exit", resolve);
      killer.once("error", resolve);
    });
    return;
  }
  child.kill("SIGTERM");
  await Promise.race([
    new Promise((resolve) => child.once("exit", resolve)),
    delay(5_000),
  ]);
  if (child.exitCode === null) child.kill("SIGKILL");
}
