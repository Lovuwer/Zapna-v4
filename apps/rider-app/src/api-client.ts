import { ZapnaMobileVersionPolicyController, createZapnaApiClient, logoutZapnaSession, mobileHeadersFromMetadata, mobileRuntimeConfigFromGlobal, versionPolicyQueryFromMetadata, type ZapnaApiClient, type ZapnaApiClientOptions, type ZapnaMobilePlatform, type ZapnaMobileRuntimeConfig, type ZapnaMobileVersionPolicyState } from "@zapna/api-client-ts";
import { AppState, Linking, Platform } from "react-native";
import appConfig from "../app.config";
import { appMetadata } from "./app-metadata";
import { createExpoSecureAuthStorage } from "./security/secure-auth-storage";

export type RiderAppApiClientOptions = Omit<ZapnaApiClientOptions, "mobileHeaders"> & {
  platform: ZapnaMobilePlatform;
  installId?: string;
};

export interface RiderAppRuntime {
  client: ZapnaApiClient;
  policy: ZapnaMobileVersionPolicyController;
  onLoginComplete(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  onForegroundResume(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  beforeProtectedDeepLink(nowMs?: number): Promise<boolean>;
  canCallProtectedAPI(): boolean;
}

type RiderLifecycleGlobal = {
  __ZAPNA_MOBILE_RUNTIME__?: Record<string, Partial<ZapnaMobileRuntimeConfig>>;
  __ZAPNA_MOBILE_POLICY__?: Record<string, RiderAppRuntime>;
  __ZAPNA_MOBILE_LIFECYCLE__?: Record<string, unknown>;
  __ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?: Record<string, Array<{ remove(): void }>>;
  __ZAPNA_AUTH_LIFECYCLE__?: Record<string, {
    onLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null>;
    onLogout?(idempotencyKey: string): Promise<void>;
  }>;
};

export function createRiderAppApiClient(options: RiderAppApiClientOptions): ZapnaApiClient {
  return createZapnaApiClient({
    ...options,
    mobileHeaders: () => mobileHeadersFromMetadata(appMetadata, { platform: options.platform, installId: options.installId })
  });
}

export function riderVersionPolicyQuery(platform: ZapnaMobilePlatform): Record<string, string> {
  return versionPolicyQueryFromMetadata(appMetadata, { platform });
}

export function createRiderMobileVersionPolicy(options: RiderAppApiClientOptions): ZapnaMobileVersionPolicyController {
  return createRiderAppRuntime(options).policy;
}

export function createRiderAppRuntime(options: RiderAppApiClientOptions): RiderAppRuntime {
  let policy: ZapnaMobileVersionPolicyController | null = null;
  const client = createRiderAppApiClient({
    ...options,
    versionPolicyState: () => policy?.getState() ?? null
  });
  policy = new ZapnaMobileVersionPolicyController(client, appMetadata, {
    platform: options.platform,
    installId: options.installId
  });

  return {
    client,
    policy,
    onLoginComplete: (nowMs = Date.now()) => policy.refresh("login_complete", nowMs),
    onForegroundResume: (nowMs = Date.now()) => policy.refresh("foreground_resume", nowMs),
    beforeProtectedDeepLink: (nowMs = Date.now()) => policy.beforeProtectedDeepLink(nowMs),
    canCallProtectedAPI: () => policy.canCallProtectedAPI()
  };
}

export function riderMobileRuntimeConfig(): ZapnaMobileRuntimeConfig | null {
  const platform = riderRuntimePlatform();
  const fallback = platform ? { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl, platform } : { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl };
  return mobileRuntimeConfigFromGlobal("rider", fallback);
}

export async function bootstrapRiderAppRuntime(runtime: ZapnaMobileRuntimeConfig | null = riderMobileRuntimeConfig()): Promise<RiderAppRuntime | null> {
  if (!runtime) return null;
  publishRiderRuntimeConfig(runtime);
  const authStorage = await createExpoSecureAuthStorage({ surface: "rider-app" });
  const appRuntime = createRiderAppRuntime({
    ...runtime,
    authToken: authStorage.getKratosNativeSessionToken,
    deviceBindingProof: authStorage.getZapnaDeviceBindingProof
  });
  await appRuntime.policy.refresh("cold_start");
  installRiderAppLifecycleHandlers(appRuntime);
  const authLifecycle = (globalThis as RiderLifecycleGlobal).__ZAPNA_AUTH_LIFECYCLE__?.rider;
  if (authLifecycle) {
    authLifecycle.onLogout = idempotencyKey => logoutZapnaSession(appRuntime.client, idempotencyKey, authStorage.clearAuthSession);
  }
  return appRuntime;
}

export async function bootstrapRiderAppVersionPolicy(runtime: ZapnaMobileRuntimeConfig | null = riderMobileRuntimeConfig()): Promise<ZapnaMobileVersionPolicyController | null> {
  if (!runtime) return null;
  const appRuntime = await bootstrapRiderAppRuntime(runtime);
  return appRuntime?.policy ?? null;
}

export function installRiderAppLifecycleHandlers(runtime: RiderAppRuntime): void {
  publishRiderRuntime(runtime);
  const target = globalThis as RiderLifecycleGlobal;
  target.__ZAPNA_MOBILE_LIFECYCLE__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE__ ?? {}),
    rider: {
      onLoginComplete: runtime.onLoginComplete,
      onForegroundResume: runtime.onForegroundResume,
      beforeProtectedDeepLink: runtime.beforeProtectedDeepLink,
      canCallProtectedAPI: runtime.canCallProtectedAPI
    }
  };
  const subscriptions = [
    AppState.addEventListener("change", state => {
      if (state === "active") {
        void runtime.onForegroundResume();
      }
    }),
    Linking.addEventListener("url", async event => {
      await handleRiderProtectedDeepLink(event.url, runtime);
    })
  ];
  target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ ?? {}),
    rider: subscriptions
  };
}

function riderRuntimePlatform(): ZapnaMobilePlatform | null {
  if (Platform.OS === "android" || Platform.OS === "ios") {
    return Platform.OS;
  }
  return null;
}

function isRiderProtectedDeepLink(url: string): boolean {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "zapna-rider:" && !isRiderBlockedClientSupportDeepLink(parsed);
  } catch {
    return url.startsWith("zapna-rider://") &&
      !url.includes("/support/blocked-client") &&
      !url.startsWith("zapna-rider://support/blocked-client");
  }
}

function isRiderBlockedClientSupportDeepLink(parsed: URL): boolean {
  return parsed.protocol === "zapna-rider:" &&
    (
      parsed.pathname === "/support/blocked-client" ||
      (parsed.hostname === "support" && parsed.pathname === "/blocked-client")
    );
}

export function triggerRiderLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null> {
  const lifecycle = (globalThis as RiderLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.rider as { onLoginComplete?: () => Promise<ZapnaMobileVersionPolicyState> } | undefined;
  return lifecycle?.onLoginComplete?.() ?? Promise.resolve(null);
}

export function registerRiderLoginCompletionPolicyCheck(): void {
  const target = globalThis as RiderLifecycleGlobal;
  target.__ZAPNA_AUTH_LIFECYCLE__ = {
    ...(target.__ZAPNA_AUTH_LIFECYCLE__ ?? {}),
    rider: {
      onLoginComplete: triggerRiderLoginComplete
    }
  };
}

export function triggerRiderProtectedDeepLink(url: string): Promise<boolean> {
  const lifecycle = (globalThis as RiderLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.rider as { beforeProtectedDeepLink?: () => Promise<boolean> } | undefined;
  if (!isRiderProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return lifecycle?.beforeProtectedDeepLink?.() ?? Promise.resolve(false);
}

export function handleRiderProtectedDeepLink(url: string, runtime: RiderAppRuntime): Promise<boolean> {
  if (!isRiderProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return runtime.beforeProtectedDeepLink();
}

export function disposeRiderAppLifecycleHandlers(): void {
  const target = globalThis as RiderLifecycleGlobal;
  for (const subscription of target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?.rider ?? []) {
    subscription.remove();
  }
  if (target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__) {
    target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__.rider = [];
  }
}

export function getRiderAppApiClient(): ZapnaApiClient {
  const runtime = (globalThis as RiderLifecycleGlobal).__ZAPNA_MOBILE_POLICY__?.rider;
  if (!runtime) {
    throw new Error("rider_api_runtime_unavailable");
  }
  return runtime.client;
}

function publishRiderRuntimeConfig(runtime: ZapnaMobileRuntimeConfig): void {
  const target = globalThis as RiderLifecycleGlobal;
  target.__ZAPNA_MOBILE_RUNTIME__ = {
    ...(target.__ZAPNA_MOBILE_RUNTIME__ ?? {}),
    rider: runtime
  };
}

function publishRiderRuntime(runtime: RiderAppRuntime): void {
  const target = globalThis as RiderLifecycleGlobal;
  target.__ZAPNA_MOBILE_POLICY__ = {
    ...(target.__ZAPNA_MOBILE_POLICY__ ?? {}),
    rider: runtime
  };
}
