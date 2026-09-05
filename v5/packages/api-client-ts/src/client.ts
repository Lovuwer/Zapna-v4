import createClient, { type Client } from "openapi-fetch";
import type { paths as CatalogPaths } from "./generated/catalog.js";
import type { components, paths as LegacyPaths } from "./generated/core.js";

export const API_CLIENT_VERSION = "1.0.0";

export type ZapnaApiPaths = LegacyPaths & CatalogPaths;
export type ZapnaApiClient = Client<ZapnaApiPaths>;
export type ZapnaApiBlockKind = "route_sunset" | "force_upgrade" | "runtime_blocked" | "unsupported_api_client" | "kill_switch" | "web_build_stale" | "none";
export type ZapnaMobileApp = "customer" | "picker" | "rider";
export type ZapnaMobilePlatform = "android" | "ios";
export type ZapnaMobileUpdateChannel = "development" | "preview" | "staging" | "production";
export type ZapnaMobilePlatformSource = "runtime_platform";
export type ZapnaVersionPolicyTrigger = "cold_start" | "login_complete" | "foreground_resume" | "protected_deep_link";
export type ZapnaVersionPolicyDecision = "allow" | "soft_upgrade" | "deadline_upgrade" | "force_upgrade" | "runtime_blocked" | "unsupported_api_client" | "kill_switch_blocked" | "route_sunset";

export const VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS = 12 * 60 * 60 * 1000;

export const ZAPNA_VERSION_POLICY_I18N_KEYS = {
  softTitle: "mobile.update.soft.title",
  softBody: "mobile.update.soft.body",
  deadlineTitle: "mobile.update.deadline.title",
  deadlineBody: "mobile.update.deadline.body",
  forceTitle: "mobile.update.force.title",
  forceBody: "mobile.update.force.body",
  openStore: "mobile.update.open_store",
  checkAgain: "mobile.update.check_again",
  support: "mobile.update.support"
} as const;

export interface ZapnaMobileAppMetadata {
  app: ZapnaMobileApp;
  platformSource: ZapnaMobilePlatformSource;
  nativeVersion: string;
  buildNumber: string;
  runtimeVersion: string;
  updateChannel: ZapnaMobileUpdateChannel;
  apiClientVersion?: string;
}

export interface ZapnaMobileNativeRuntimeMetadata {
  nativeApplicationVersion?: string | null;
  nativeBuildVersion?: string | null;
  runtimeVersion?: string | null;
  updateChannel?: string | null;
  channel?: string | null;
}

export interface ZapnaExpoApplicationModule {
  nativeApplicationVersion?: string | null;
  nativeBuildVersion?: string | null;
}

export interface ZapnaExpoUpdatesModule {
  runtimeVersion?: string | null;
  updateChannel?: string | null;
  channel?: string | null;
}

export interface ZapnaExpoRuntimeMetadataOptions {
  app?: ZapnaMobileApp;
  requireComplete?: boolean;
}

export interface ZapnaMobileAppMetadataFallback {
  nativeVersion: string;
  buildNumber: string;
  runtimeVersion: string;
  updateChannel: ZapnaMobileUpdateChannel;
  apiClientVersion?: string;
}

export interface ZapnaMobileAppMetadataInput {
  app: ZapnaMobileApp;
  fallback: ZapnaMobileAppMetadataFallback;
  runtime?: ZapnaMobileNativeRuntimeMetadata | null;
}

export interface ZapnaMobileHeaderOptions {
  platform: ZapnaMobilePlatform;
  installId?: string;
}

export interface ZapnaMobileRuntimeConfig extends ZapnaMobileHeaderOptions {
  baseUrl: string;
}

export interface ZapnaMobileVersionPolicyState {
  decision: ZapnaVersionPolicyDecision | null;
  lastFetchedAtMs: number | null;
  lastTrigger: ZapnaVersionPolicyTrigger | null;
  protectedCallsAllowed: boolean;
}

interface ZapnaVersionPolicyClient {
  GET: (path: "/v1/_meta/version-policy", init: { params: { query: Record<string, string> } }) => Promise<{
    data?: { decision?: ZapnaVersionPolicyDecision | string };
    error?: unknown;
  }>;
}

export interface ZapnaMobileHeaders {
  "X-Zapna-App": ZapnaMobileApp;
  "X-Zapna-Platform": ZapnaMobilePlatform;
  "X-Zapna-App-Version": string;
  "X-Zapna-Build-Number": string;
  "X-Zapna-Runtime-Version": string;
  "X-Zapna-Update-Channel": ZapnaMobileUpdateChannel;
  "X-Zapna-Api-Client-Version": string;
  "X-Zapna-Install-Id"?: string;
}

export interface ZapnaApiProblem {
  type: string;
  title: string;
  status: number;
  code: components["schemas"]["ProblemEnvelope"]["code"];
  detail: string;
  request_id: string;
  retryable: boolean;
  fields: Array<{ name: string; reason: string }>;
  meta: Record<string, unknown>;
}

export interface ZapnaApiResponseMetadata {
  status: number;
  block_kind: ZapnaApiBlockKind;
  api_version: string | null;
  schema_version: string | null;
  request_id: string | null;
  compatibility_decision: string | null;
  grace_deadline: string | null;
  deprecation: string | null;
  sunset: string | null;
  link: string | null;
  route_status: string | null;
  idempotency_replayed: boolean;
  idempotency_key: string | null;
  retry_after: string | null;
}

export interface ZapnaApiClientOptions {
  baseUrl: string;
  fetch?: (input: Request) => Promise<Response>;
  headers?: HeadersInit;
  authToken?: () => Promise<string | null>;
  deviceBindingProof?: () => Promise<string | null>;
  mobileHeaders?: ZapnaMobileHeaders | (() => ZapnaMobileHeaders | undefined);
  versionPolicyState?: () => ZapnaMobileVersionPolicyState | null | undefined;
  onMetadata?: (metadata: ZapnaApiResponseMetadata) => void;
}

export function createZapnaApiClient(baseUrlOrOptions: string | ZapnaApiClientOptions): ZapnaApiClient {
  const options = typeof baseUrlOrOptions === "string" ? { baseUrl: baseUrlOrOptions } : baseUrlOrOptions;
  const fetchImpl = options.fetch ?? ((request: Request) => globalThis.fetch(request));
  const metadataFetch = async (request: Request): Promise<Response> => {
    const [authToken, deviceBindingProof] = await Promise.all([
      options.authToken
        ? settleWithAbort(options.authToken(), request.signal)
        : Promise.resolve(undefined),
      options.deviceBindingProof
        ? settleWithAbort(options.deviceBindingProof(), request.signal)
        : Promise.resolve(undefined)
    ]);
    const outbound = withDefaultHeaders(
      request,
      options.headers,
      resolveMobileHeaders(options.mobileHeaders),
      authToken,
      deviceBindingProof
    );
    const policyState = options.versionPolicyState?.() ?? null;
    if (policyState && isProtectedStorefrontRequest(outbound) && !policyState.protectedCallsAllowed) {
      const blocked = blockedByVersionPolicyResponse(policyState);
      options.onMetadata?.(metadataFromResponse(blocked));
      return blocked;
    }
    const response = await fetchImpl(outbound);
    options.onMetadata?.(metadataFromResponse(response));
    return response;
  };
  return createClient<ZapnaApiPaths>({ baseUrl: options.baseUrl, fetch: metadataFetch });
}

function settleWithAbort<T>(pending: Promise<T>, signal: AbortSignal): Promise<T> {
  if (signal.aborted) {
    return Promise.reject(requestAbortError(signal.reason));
  }
  return new Promise<T>((resolve, reject) => {
    const onAbort = () =>
      reject(requestAbortError(signal.reason));
    signal.addEventListener("abort", onAbort, { once: true });
    pending.then(
      (value) => {
        signal.removeEventListener("abort", onAbort);
        resolve(value);
      },
      (error) => {
        signal.removeEventListener("abort", onAbort);
        reject(error);
      }
    );
  });
}

export function requestAbortError(reason?: unknown): unknown {
  if (reason !== undefined) return reason;
  const error = new Error("Request aborted");
  error.name = "AbortError";
  return error;
}

export async function logoutZapnaSession(
  client: Pick<ZapnaApiClient, "POST">,
  idempotencyKey: string,
  purgeLocalSession: () => Promise<void>
): Promise<void> {
  try {
    await client.POST("/v1/auth/logout", {
      params: { header: { "Idempotency-Key": idempotencyKey } },
      body: { reason: "user_logout" }
    });
  } finally {
    await purgeLocalSession();
  }
}

export function metadataFromResponse(response: Pick<Response, "headers" | "status">): ZapnaApiResponseMetadata {
  const compatibilityDecision = response.headers.get("X-Zapna-Compatibility-Decision");
  return {
    status: response.status,
    block_kind: blockKindForStatus(response.status, compatibilityDecision),
    api_version: response.headers.get("X-Zapna-Api-Version"),
    schema_version: response.headers.get("X-Zapna-Schema-Version"),
    request_id: response.headers.get("X-Request-ID"),
    compatibility_decision: compatibilityDecision,
    grace_deadline: response.headers.get("X-Zapna-Grace-Deadline"),
    deprecation: response.headers.get("Deprecation"),
    sunset: response.headers.get("Sunset"),
    link: response.headers.get("Link"),
    route_status: response.headers.get("X-Zapna-Route-Status"),
    idempotency_replayed: response.headers.get("X-Zapna-Idempotency-Replayed") === "true",
    idempotency_key: response.headers.get("Idempotency-Key"),
    retry_after: response.headers.get("Retry-After")
  };
}

export function blockKindForStatus(status: number, compatibilityDecision?: string | null): ZapnaApiBlockKind {
  if (compatibilityDecision === "runtime_blocked") return "runtime_blocked";
  if (compatibilityDecision === "unsupported_api_client") return "unsupported_api_client";
  if (compatibilityDecision === "kill_switch_blocked") return "kill_switch";
  if (compatibilityDecision === "force_upgrade") return "force_upgrade";
  if (status === 410) return "route_sunset";
  if (status === 426) return "force_upgrade";
  if (status === 503) return "kill_switch";
  if (status === 409) return "web_build_stale";
  return "none";
}

export function mobileHeadersFromMetadata(metadata: ZapnaMobileAppMetadata, options: ZapnaMobileHeaderOptions): ZapnaMobileHeaders {
  const headers: ZapnaMobileHeaders = {
    "X-Zapna-App": metadata.app,
    "X-Zapna-Platform": options.platform,
    "X-Zapna-App-Version": metadata.nativeVersion,
    "X-Zapna-Build-Number": metadata.buildNumber,
    "X-Zapna-Runtime-Version": metadata.runtimeVersion,
    "X-Zapna-Update-Channel": metadata.updateChannel,
    "X-Zapna-Api-Client-Version": metadata.apiClientVersion ?? API_CLIENT_VERSION
  };
  if (options.installId) {
    headers["X-Zapna-Install-Id"] = options.installId;
  }
  return headers;
}

export function resolveMobileAppMetadata(input: ZapnaMobileAppMetadataInput): ZapnaMobileAppMetadata {
  const runtime = input.runtime ?? {};
  return {
    app: input.app,
    platformSource: "runtime_platform",
    nativeVersion: runtimeString(runtime.nativeApplicationVersion, input.fallback.nativeVersion),
    buildNumber: runtimeString(runtime.nativeBuildVersion, input.fallback.buildNumber),
    runtimeVersion: runtimeString(runtime.runtimeVersion, input.fallback.runtimeVersion),
    updateChannel: runtimeUpdateChannel(runtime.updateChannel ?? runtime.channel, input.fallback.updateChannel),
    apiClientVersion: input.fallback.apiClientVersion ?? API_CLIENT_VERSION
  };
}

export function mobileNativeRuntimeMetadataFromGlobal(source: unknown = globalThis): ZapnaMobileNativeRuntimeMetadata | null {
  const runtime = source as {
    __ZAPNA_MOBILE_NATIVE_METADATA__?: ZapnaMobileNativeRuntimeMetadata;
    ExpoApplication?: ZapnaExpoApplicationModule;
    ExpoUpdates?: ZapnaExpoUpdatesModule;
    expo?: {
      modules?: {
        ExpoApplication?: ZapnaExpoApplicationModule;
        ExpoUpdates?: ZapnaExpoUpdatesModule;
      };
    };
  };
  if (runtime.__ZAPNA_MOBILE_NATIVE_METADATA__) {
    return runtime.__ZAPNA_MOBILE_NATIVE_METADATA__;
  }
  const application = runtime.ExpoApplication ?? runtime.expo?.modules?.ExpoApplication;
  const updates = runtime.ExpoUpdates ?? runtime.expo?.modules?.ExpoUpdates;
  return mobileNativeRuntimeMetadataFromExpoModules(application, updates);
}

export function mobileNativeRuntimeMetadataFromExpoModules(
  application?: ZapnaExpoApplicationModule | null,
  updates?: ZapnaExpoUpdatesModule | null,
  options: ZapnaExpoRuntimeMetadataOptions = {}
): ZapnaMobileNativeRuntimeMetadata | null {
  if (!application && !updates) {
    if (options.requireComplete) {
      throw new Error(`Zapna ${options.app ? `${options.app} ` : ""}mobile runtime metadata is unavailable from Expo native modules: ExpoApplication, ExpoUpdates`);
    }
    return null;
  }
  const metadata = {
    nativeApplicationVersion: application?.nativeApplicationVersion,
    nativeBuildVersion: application?.nativeBuildVersion,
    runtimeVersion: updates?.runtimeVersion,
    updateChannel: updates?.updateChannel ?? updates?.channel
  };
  if (options.requireComplete) {
    validateCompleteExpoRuntimeMetadata(metadata, options.app);
  }
  return metadata;
}

function validateCompleteExpoRuntimeMetadata(metadata: ZapnaMobileNativeRuntimeMetadata, app?: ZapnaMobileApp): void {
  const missing: string[] = [];
  if (runtimeString(metadata.nativeApplicationVersion, "") === "") missing.push("Application.nativeApplicationVersion");
  if (runtimeString(metadata.nativeBuildVersion, "") === "") missing.push("Application.nativeBuildVersion");
  if (runtimeString(metadata.runtimeVersion, "") === "") missing.push("Updates.runtimeVersion");
  if (runtimeString(metadata.updateChannel ?? metadata.channel, "") === "") missing.push("Updates.channel");
  if (missing.length > 0) {
    throw new Error(`Zapna ${app ? `${app} ` : ""}mobile runtime metadata is unavailable from Expo native modules: ${missing.join(", ")}`);
  }
}

export function versionPolicyQueryFromMetadata(metadata: ZapnaMobileAppMetadata, options: ZapnaMobileHeaderOptions): Record<string, string> {
  return {
    app: metadata.app,
    platform: options.platform,
    native_version: metadata.nativeVersion,
    build_number: metadata.buildNumber,
    runtime_version: metadata.runtimeVersion,
    update_channel: metadata.updateChannel,
    api_client_version: metadata.apiClientVersion ?? API_CLIENT_VERSION
  };
}

export function shouldFetchVersionPolicy(trigger: ZapnaVersionPolicyTrigger, lastFetchedAtMs: number | null | undefined, nowMs = Date.now()): boolean {
  if (trigger === "cold_start" || trigger === "login_complete" || trigger === "protected_deep_link") {
    return true;
  }
  if (!lastFetchedAtMs) {
    return true;
  }
  return nowMs - lastFetchedAtMs >= VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS;
}

export function protectedApiCallsAllowedByPolicy(decision: ZapnaVersionPolicyDecision | string | null | undefined): boolean {
  return decision === "allow" || decision === "soft_upgrade" || decision === "deadline_upgrade";
}

export class ZapnaMobileVersionPolicyController {
  private readonly client: ZapnaVersionPolicyClient;
  private readonly metadata: ZapnaMobileAppMetadata;
  private readonly headers: ZapnaMobileHeaderOptions;

  readonly state: ZapnaMobileVersionPolicyState = {
    decision: null,
    lastFetchedAtMs: null,
    lastTrigger: null,
    protectedCallsAllowed: false
  };

  constructor(client: ZapnaVersionPolicyClient, metadata: ZapnaMobileAppMetadata, headers: ZapnaMobileHeaderOptions) {
    this.client = client;
    this.metadata = metadata;
    this.headers = headers;
  }

  async refresh(trigger: ZapnaVersionPolicyTrigger, nowMs = Date.now()): Promise<ZapnaMobileVersionPolicyState> {
    if (!shouldFetchVersionPolicy(trigger, this.state.lastFetchedAtMs, nowMs)) {
      return this.snapshot();
    }
    let decision: ZapnaVersionPolicyDecision | null = null;
    try {
      const result = await this.client.GET("/v1/_meta/version-policy", {
        params: { query: versionPolicyQueryFromMetadata(this.metadata, this.headers) }
      });
      decision = normalizeVersionPolicyDecision(result.data?.decision);
    } catch {
      return this.applyVersionPolicyFetchFailure(trigger, nowMs);
    }
    if (!decision) {
      return this.applyVersionPolicyFetchFailure(trigger, nowMs);
    }
    this.state.decision = decision;
    this.state.lastFetchedAtMs = nowMs;
    this.state.lastTrigger = trigger;
    this.state.protectedCallsAllowed = protectedApiCallsAllowedByPolicy(decision);
    return this.snapshot();
  }

  async beforeProtectedDeepLink(nowMs = Date.now()): Promise<boolean> {
    await this.refresh("protected_deep_link", nowMs);
    return this.state.protectedCallsAllowed;
  }

  canCallProtectedAPI(): boolean {
    return this.state.protectedCallsAllowed;
  }

  getState(): ZapnaMobileVersionPolicyState {
    return this.snapshot();
  }

  private applyVersionPolicyFetchFailure(trigger: ZapnaVersionPolicyTrigger, nowMs: number): ZapnaMobileVersionPolicyState {
    this.state.lastTrigger = trigger;
    if (this.state.protectedCallsAllowed && this.state.lastFetchedAtMs !== null && nowMs - this.state.lastFetchedAtMs <= VERSION_POLICY_FOREGROUND_REFRESH_AFTER_MS) {
      return this.snapshot();
    }
    this.state.decision = null;
    this.state.protectedCallsAllowed = false;
    return this.snapshot();
  }

  private snapshot(): ZapnaMobileVersionPolicyState {
    return { ...this.state };
  }
}

export function mobileRuntimeConfigFromGlobal(app: ZapnaMobileApp, fallback?: Partial<ZapnaMobileRuntimeConfig>): ZapnaMobileRuntimeConfig | null {
  const source = (globalThis as { __ZAPNA_MOBILE_RUNTIME__?: Partial<Record<ZapnaMobileApp, Partial<ZapnaMobileRuntimeConfig>>> & Partial<ZapnaMobileRuntimeConfig> }).__ZAPNA_MOBILE_RUNTIME__;
  const candidate = source?.[app] ?? source ?? fallback;
  if (!candidate || typeof candidate.baseUrl !== "string" || !isZapnaMobilePlatform(candidate.platform)) {
    return null;
  }
  return {
    baseUrl: candidate.baseUrl,
    platform: candidate.platform,
    installId: typeof candidate.installId === "string" ? candidate.installId : undefined
  };
}

export function mobilePlatformFromRuntime(): ZapnaMobilePlatform | null {
  const source = globalThis as {
    __ZAPNA_MOBILE_PLATFORM__?: unknown;
    navigator?: { platform?: string; userAgent?: string };
  };
  if (isZapnaMobilePlatform(source.__ZAPNA_MOBILE_PLATFORM__)) {
    return source.__ZAPNA_MOBILE_PLATFORM__;
  }
  const runtimeText = `${source.navigator?.platform ?? ""} ${source.navigator?.userAgent ?? ""}`.toLowerCase();
  if (runtimeText.includes("android")) {
    return "android";
  }
  if (runtimeText.includes("iphone") || runtimeText.includes("ipad") || runtimeText.includes("ios")) {
    return "ios";
  }
  return null;
}

function normalizeVersionPolicyDecision(value: ZapnaVersionPolicyDecision | string | undefined): ZapnaVersionPolicyDecision | null {
  switch (value) {
    case "allow":
    case "soft_upgrade":
    case "deadline_upgrade":
    case "force_upgrade":
    case "runtime_blocked":
    case "unsupported_api_client":
    case "kill_switch_blocked":
    case "route_sunset":
      return value;
    default:
      return null;
  }
}

function isZapnaMobilePlatform(value: unknown): value is ZapnaMobilePlatform {
  return value === "android" || value === "ios";
}

function isZapnaMobileUpdateChannel(value: unknown): value is ZapnaMobileUpdateChannel {
  return value === "development" || value === "preview" || value === "staging" || value === "production";
}

function runtimeString(value: string | null | undefined, fallback: string): string {
  const trimmed = typeof value === "string" ? value.trim() : "";
  return trimmed || fallback;
}

function runtimeUpdateChannel(value: string | null | undefined, fallback: ZapnaMobileUpdateChannel): ZapnaMobileUpdateChannel {
  return isZapnaMobileUpdateChannel(value) ? value : fallback;
}

function resolveMobileHeaders(mobileHeaders?: ZapnaMobileHeaders | (() => ZapnaMobileHeaders | undefined)): ZapnaMobileHeaders | undefined {
  if (typeof mobileHeaders === "function") {
    return mobileHeaders();
  }
  return mobileHeaders;
}

function withDefaultHeaders(
  request: Request,
  headers?: HeadersInit,
  mobileHeaders?: ZapnaMobileHeaders,
  authToken?: string | null,
  deviceBindingProof?: string | null
): Request {
  if (!headers && !mobileHeaders && authToken === undefined && deviceBindingProof === undefined) return request;
  const merged = new Headers(headers);
  if (mobileHeaders) {
    copyMobileHeaders(merged, mobileHeaders);
  }
  request.headers.forEach((value, key) => merged.set(key, value));
  if (authToken?.trim()) {
    merged.set("Authorization", `Bearer ${authToken.trim()}`);
  } else if (authToken === null) {
    merged.delete("Authorization");
  }
  if (deviceBindingProof?.trim()) {
    merged.set("X-Device-Binding-Proof", deviceBindingProof.trim());
  } else if (deviceBindingProof === null) {
    merged.delete("X-Device-Binding-Proof");
  }
  return new Request(request, { headers: merged });
}

function copyMobileHeaders(target: Headers, source: ZapnaMobileHeaders): void {
  for (const [key, value] of Object.entries(source)) {
    if (typeof value === "string" && value.length > 0) {
      target.set(key, value);
    }
  }
}

function isProtectedStorefrontRequest(request: Request): boolean {
  const url = new URL(request.url, "https://api.zapna.invalid");
  const path = url.pathname;
  if (!path.startsWith("/v1/")) {
    return false;
  }
  return path !== "/v1/_meta/version-policy" &&
    path !== "/v1/_meta/support/blocked-client" &&
    path !== "/v1/auth/logout";
}

function blockedByVersionPolicyResponse(state: ZapnaMobileVersionPolicyState): Response {
  const decision = state.decision ?? "force_upgrade";
  const status = statusForVersionPolicyDecision(decision);
  const code = codeForVersionPolicyDecision(decision);
  const headers = new Headers({
    "Content-Type": "application/problem+json",
    "X-Zapna-Compatibility-Decision": decision,
    "X-Request-ID": "client-side-version-policy-block"
  });
  return new Response(JSON.stringify({
    type: `https://api.zapna.invalid/problems/${code}`,
    title: titleForClientBlock(code),
    status,
    code,
    detail: "This request was blocked by the latest mobile version policy.",
    request_id: "client-side-version-policy-block",
    retryable: false,
    fields: [],
    meta: {
      compatibility_decision: decision,
      last_trigger: state.lastTrigger
    }
  }), { status, headers });
}

function statusForVersionPolicyDecision(decision: ZapnaVersionPolicyDecision): number {
  if (decision === "kill_switch_blocked") return 503;
  if (decision === "route_sunset") return 410;
  return 426;
}

function codeForVersionPolicyDecision(decision: ZapnaVersionPolicyDecision): string {
  switch (decision) {
    case "runtime_blocked":
      return "mobile.runtime_blocked";
    case "unsupported_api_client":
      return "mobile.unsupported_api_client";
    case "kill_switch_blocked":
      return "mobile.kill_switch_blocked";
    case "route_sunset":
      return "api.route_sunset";
    default:
      return "mobile.force_upgrade_required";
  }
}

function titleForClientBlock(code: string): string {
  return code === "mobile.kill_switch_blocked" ? "Service temporarily unavailable" : code === "api.route_sunset" ? "Route sunset" : "Update required";
}
