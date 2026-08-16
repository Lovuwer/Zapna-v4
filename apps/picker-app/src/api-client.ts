import { ZapnaMobileVersionPolicyController, createZapnaApiClient, logoutZapnaSession, mobileHeadersFromMetadata, mobileRuntimeConfigFromGlobal, versionPolicyQueryFromMetadata, type ZapnaApiClient, type ZapnaApiClientOptions, type ZapnaMobilePlatform, type ZapnaMobileRuntimeConfig, type ZapnaMobileVersionPolicyState } from "@zapna/api-client-ts";
import { AppState, Linking, Platform } from "react-native";
import appConfig from "../app.config";
import { appMetadata } from "./app-metadata";
import { createExpoSecureAuthStorage } from "./security/secure-auth-storage";

export type PickerAppApiClientOptions = Omit<ZapnaApiClientOptions, "mobileHeaders"> & {
  platform: ZapnaMobilePlatform;
  installId?: string;
};

export interface PickerAppRuntime {
  client: ZapnaApiClient;
  policy: ZapnaMobileVersionPolicyController;
  onLoginComplete(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  onForegroundResume(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  beforeProtectedDeepLink(nowMs?: number): Promise<boolean>;
  canCallProtectedAPI(): boolean;
}

type PickerLifecycleGlobal = {
  __ZAPNA_MOBILE_RUNTIME__?: Record<string, Partial<ZapnaMobileRuntimeConfig>>;
  __ZAPNA_MOBILE_POLICY__?: Record<string, PickerAppRuntime>;
  __ZAPNA_MOBILE_LIFECYCLE__?: Record<string, unknown>;
  __ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?: Record<string, Array<{ remove(): void }>>;
  __ZAPNA_AUTH_LIFECYCLE__?: Record<string, {
    onLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null>;
    onLogout?(idempotencyKey: string): Promise<void>;
  }>;
};

export function createPickerAppApiClient(options: PickerAppApiClientOptions): ZapnaApiClient {
  return createZapnaApiClient({
    ...options,
    mobileHeaders: () => mobileHeadersFromMetadata(appMetadata, { platform: options.platform, installId: options.installId })
  });
}

export function pickerVersionPolicyQuery(platform: ZapnaMobilePlatform): Record<string, string> {
  return versionPolicyQueryFromMetadata(appMetadata, { platform });
}

export function createPickerMobileVersionPolicy(options: PickerAppApiClientOptions): ZapnaMobileVersionPolicyController {
  return createPickerAppRuntime(options).policy;
}

export function createPickerAppRuntime(options: PickerAppApiClientOptions): PickerAppRuntime {
  let policy: ZapnaMobileVersionPolicyController | null = null;
  const client = createPickerAppApiClient({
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

export function pickerMobileRuntimeConfig(): ZapnaMobileRuntimeConfig | null {
  const platform = pickerRuntimePlatform();
  const fallback = platform ? { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl, platform } : { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl };
  return mobileRuntimeConfigFromGlobal("picker", fallback);
}

export async function bootstrapPickerAppRuntime(runtime: ZapnaMobileRuntimeConfig | null = pickerMobileRuntimeConfig()): Promise<PickerAppRuntime | null> {
  if (!runtime) return null;
  publishPickerRuntimeConfig(runtime);
  const authStorage = await createExpoSecureAuthStorage({ surface: "picker-app" });
  const appRuntime = createPickerAppRuntime({
    ...runtime,
    authToken: authStorage.getKratosNativeSessionToken,
    deviceBindingProof: authStorage.getZapnaDeviceBindingProof
  });
  await appRuntime.policy.refresh("cold_start");
  installPickerAppLifecycleHandlers(appRuntime);
  const authLifecycle = (globalThis as PickerLifecycleGlobal).__ZAPNA_AUTH_LIFECYCLE__?.picker;
  if (authLifecycle) {
    authLifecycle.onLogout = idempotencyKey => logoutZapnaSession(appRuntime.client, idempotencyKey, authStorage.clearAuthSession);
  }
  return appRuntime;
}

export async function bootstrapPickerAppVersionPolicy(runtime: ZapnaMobileRuntimeConfig | null = pickerMobileRuntimeConfig()): Promise<ZapnaMobileVersionPolicyController | null> {
  if (!runtime) return null;
  const appRuntime = await bootstrapPickerAppRuntime(runtime);
  return appRuntime?.policy ?? null;
}

export function installPickerAppLifecycleHandlers(runtime: PickerAppRuntime): void {
  publishPickerRuntime(runtime);
  const target = globalThis as PickerLifecycleGlobal;
  target.__ZAPNA_MOBILE_LIFECYCLE__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE__ ?? {}),
    picker: {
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
      await handlePickerProtectedDeepLink(event.url, runtime);
    })
  ];
  target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ ?? {}),
    picker: subscriptions
  };
}

function pickerRuntimePlatform(): ZapnaMobilePlatform | null {
  if (Platform.OS === "android" || Platform.OS === "ios") {
    return Platform.OS;
  }
  return null;
}

function isPickerProtectedDeepLink(url: string): boolean {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "zapna-picker:" && !isPickerBlockedClientSupportDeepLink(parsed);
  } catch {
    return url.startsWith("zapna-picker://") &&
      !url.includes("/support/blocked-client") &&
      !url.startsWith("zapna-picker://support/blocked-client");
  }
}

function isPickerBlockedClientSupportDeepLink(parsed: URL): boolean {
  return parsed.protocol === "zapna-picker:" &&
    (
      parsed.pathname === "/support/blocked-client" ||
      (parsed.hostname === "support" && parsed.pathname === "/blocked-client")
    );
}

export function triggerPickerLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null> {
  const lifecycle = (globalThis as PickerLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.picker as { onLoginComplete?: () => Promise<ZapnaMobileVersionPolicyState> } | undefined;
  return lifecycle?.onLoginComplete?.() ?? Promise.resolve(null);
}

export function registerPickerLoginCompletionPolicyCheck(): void {
  const target = globalThis as PickerLifecycleGlobal;
  target.__ZAPNA_AUTH_LIFECYCLE__ = {
    ...(target.__ZAPNA_AUTH_LIFECYCLE__ ?? {}),
    picker: {
      onLoginComplete: triggerPickerLoginComplete
    }
  };
}

export function triggerPickerProtectedDeepLink(url: string): Promise<boolean> {
  const lifecycle = (globalThis as PickerLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.picker as { beforeProtectedDeepLink?: () => Promise<boolean> } | undefined;
  if (!isPickerProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return lifecycle?.beforeProtectedDeepLink?.() ?? Promise.resolve(false);
}

export function handlePickerProtectedDeepLink(url: string, runtime: PickerAppRuntime): Promise<boolean> {
  if (!isPickerProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return runtime.beforeProtectedDeepLink();
}

export function disposePickerAppLifecycleHandlers(): void {
  const target = globalThis as PickerLifecycleGlobal;
  for (const subscription of target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?.picker ?? []) {
    subscription.remove();
  }
  if (target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__) {
    target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__.picker = [];
  }
}

export function getPickerAppApiClient(): ZapnaApiClient {
  const runtime = (globalThis as PickerLifecycleGlobal).__ZAPNA_MOBILE_POLICY__?.picker;
  if (!runtime) {
    throw new Error("picker_api_runtime_unavailable");
  }
  return runtime.client;
}

function publishPickerRuntimeConfig(runtime: ZapnaMobileRuntimeConfig): void {
  const target = globalThis as PickerLifecycleGlobal;
  target.__ZAPNA_MOBILE_RUNTIME__ = {
    ...(target.__ZAPNA_MOBILE_RUNTIME__ ?? {}),
    picker: runtime
  };
}

function publishPickerRuntime(runtime: PickerAppRuntime): void {
  const target = globalThis as PickerLifecycleGlobal;
  target.__ZAPNA_MOBILE_POLICY__ = {
    ...(target.__ZAPNA_MOBILE_POLICY__ ?? {}),
    picker: runtime
  };
}
