import { readFile } from "node:fs/promises";
import path from "node:path";
import { runtimeIdentity } from "./state.mjs";

const modes = new Set(["demo", "production"]);
const catalogModes = new Set(["sampled", "full"]);
const deviceModes = new Set(["android", "api-only"]);
const stepUpModes = new Set(["recent_session", "totp"]);
const approvalModes = new Set(["owner", "two_person"]);

export function goldenHelp(command = "run") {
  const commandUsage = {
    run: "phase1:golden",
    status: "phase1:golden:status",
    check: "phase1:golden:check",
    "bootstrap-state": "phase1:golden:bootstrap-state",
  }[command] ?? "phase1:golden";
  return `Usage: pnpm ${commandUsage} -- [options]

Options:
  --mode demo|production
  --resume                         resume the first incomplete stage (default)
  --fresh --confirm-fresh <name>   use only a configured isolated Compose project
  --catalog-mode sampled|full
  --device-mode android|api-only
  --api-only                       shorthand for --device-mode api-only
  --device <name>                  agent-device target (default: zapna_pixel)
  --target single-vm
  --config <absolute-private-json>
  --until <stage>
  --run <run-id>                   status/check a specific run
  --source <absolute-json>         bootstrap safe retained state
  --help
`;
}

export async function loadConfig(configPath, cli) {
  if (!configPath || !path.isAbsolute(configPath)) {
    throw new Error("--config must point to an absolute private JSON file");
  }
  const config = JSON.parse(await readFile(configPath, "utf8"));
  const mode = cli.mode ?? config.mode;
  const catalogMode = cli.catalogMode ?? config.catalog_mode ?? (mode === "demo" ? "sampled" : "full");
  const deviceMode = cli.deviceMode ?? config.device_mode ?? "android";
  const target = cli.target ?? config.target ?? "single-vm";
  if (!modes.has(mode)) throw new Error("--mode must be demo or production");
  if (!catalogModes.has(catalogMode)) throw new Error("--catalog-mode must be sampled or full");
  if (!deviceModes.has(deviceMode)) throw new Error("--device-mode must be android or api-only");
  if (target !== "single-vm") throw new Error("golden runner v1 supports only --target single-vm");
  if (!path.isAbsolute(config.private_root ?? "")) throw new Error("config.private_root must be absolute");
  if (!/^https?:\/\//.test(config.api_origin ?? "")) throw new Error("config.api_origin must be an HTTP(S) origin");
  const tls = validateTunnelTLS(config.tls);
  const android = validateAndroid(config.android, deviceMode);
  runtimeIdentity(config.runtime);
  if (
    typeof config.deployment?.expected_repo_digest === "string"
    && !config.deployment.expected_repo_digest.endsWith(`@${config.runtime.image_digest}`)
  ) {
    throw new Error("deployment.expected_repo_digest must bind runtime.image_digest");
  }
  const authority = {
    operator_step_up_mode: config.authority?.operator_step_up_mode ?? "recent_session",
    catalog_approval_mode: config.authority?.catalog_approval_mode ?? "owner",
  };
  if (!stepUpModes.has(authority.operator_step_up_mode)) {
    throw new Error("authority.operator_step_up_mode must be recent_session or totp");
  }
  if (!approvalModes.has(authority.catalog_approval_mode)) {
    throw new Error("authority.catalog_approval_mode must be owner or two_person");
  }
  if (mode === "production" && config.demo === true) {
    throw new Error("demo configuration is forbidden in production mode");
  }
  if (mode === "demo" && config.demo !== true) {
    throw new Error("demo mode requires config.demo=true");
  }
  if (mode === "demo") {
    assertAbsoluteSecretPath(config.secret_files?.demo_otp_code, "secret_files.demo_otp_code");
  } else {
    if (config.secret_files?.demo_otp_code) {
      throw new Error("demo OTP configuration is forbidden in production mode");
    }
    assertNoProductionAndroidSecrets(config.android);
  }
  return {
    ...config,
    mode,
    target,
    catalog_mode: catalogMode,
    device_mode: deviceMode,
    device: cli.device ?? config.device ?? "zapna_pixel",
    authority,
    android,
    tls,
    config_path: configPath,
  };
}

function validateAndroid(android, deviceMode) {
  if (deviceMode !== "android") return android;
  if (!android || typeof android !== "object") throw new Error("config.android is required in Android mode");
  const bridge = android.bridge;
  if (!bridge || typeof bridge !== "object") throw new Error("config.android.bridge is required in Android mode");
  if (bridge.host !== "127.0.0.1") throw new Error("config.android.bridge.host must be loopback");
  if (!Number.isInteger(bridge.port) || bridge.port < 1024 || bridge.port > 65535) {
    throw new Error("config.android.bridge.port must be an unprivileged TCP port");
  }
  if (android.app_api_origin !== `http://10.0.2.2:${bridge.port}`) {
    throw new Error("config.android.app_api_origin must target the loopback Android bridge");
  }
  return {
    ...android,
    bridge: { host: bridge.host, port: bridge.port },
    app_api_origin: android.app_api_origin,
  };
}

export function parseCommonArgs(argv) {
  const result = {
    resume: true,
    fresh: false,
  };
  for (let index = 0; index < argv.length; index += 1) {
    const token = argv[index];
    if (token === "--") continue;
    if (token === "--resume") result.resume = true;
    else if (token === "--fresh") {
      result.fresh = true;
      result.resume = false;
    } else if (token === "--mode") result.mode = requiredValue(argv, ++index, token);
    else if (token === "--catalog-mode") result.catalogMode = requiredValue(argv, ++index, token);
    else if (token === "--device-mode") result.deviceMode = requiredValue(argv, ++index, token);
    else if (token === "--api-only") result.deviceMode = "api-only";
    else if (token === "--device") result.device = requiredValue(argv, ++index, token);
    else if (token === "--target") result.target = requiredValue(argv, ++index, token);
    else if (token === "--config") result.config = path.resolve(requiredValue(argv, ++index, token));
    else if (token === "--until") result.until = requiredValue(argv, ++index, token);
    else if (token === "--run") result.runId = requiredValue(argv, ++index, token);
    else if (token === "--confirm-fresh") result.confirmFresh = requiredValue(argv, ++index, token);
    else if (token === "--source") result.source = path.resolve(requiredValue(argv, ++index, token));
    else if (token === "--base") result.base = requiredValue(argv, ++index, token);
    else if (token === "--head") result.head = requiredValue(argv, ++index, token);
    else throw new Error(`unknown argument: ${token}`);
  }
  if (result.fresh && !result.confirmFresh) throw new Error("--fresh requires --confirm-fresh <compose-project>");
  return result;
}

function requiredValue(argv, index, flag) {
  const value = argv[index];
  if (!value || value.startsWith("--")) throw new Error(`${flag} requires a value`);
  return value;
}

function assertAbsoluteSecretPath(value, field) {
  if (typeof value !== "string" || !path.isAbsolute(value)) {
    throw new Error(`${field} must be an absolute private file`);
  }
}

function assertNoProductionAndroidSecrets(android) {
  for (const stage of Object.values(android?.stages ?? {})) {
    for (const step of stage?.steps ?? []) {
      if (step?.secret || step?.secret_path) {
        throw new Error("production Android steps cannot pass OTPs or secrets through agent-device");
      }
    }
  }
}

function validateTunnelTLS(tls) {
  if (tls === undefined) return undefined;
  if (!tls || typeof tls !== "object") throw new Error("config.tls must be an object");
  if (typeof tls.ca_file !== "string" || !path.isAbsolute(tls.ca_file)) {
    throw new Error("config.tls.ca_file must be an absolute CA file");
  }
  if (typeof tls.server_name !== "string" || !/^[a-z0-9.-]{1,253}$/i.test(tls.server_name)) {
    throw new Error("config.tls.server_name must be a DNS name");
  }
  if (!["127.0.0.1", "::1", "localhost"].includes(tls.connect_host)) {
    throw new Error("config.tls.connect_host must be loopback");
  }
  if (!Number.isInteger(tls.connect_port) || tls.connect_port < 1 || tls.connect_port > 65535) {
    throw new Error("config.tls.connect_port must be a TCP port");
  }
  return {
    ca_file: tls.ca_file,
    server_name: tls.server_name,
    connect_host: tls.connect_host,
    connect_port: tls.connect_port,
  };
}
