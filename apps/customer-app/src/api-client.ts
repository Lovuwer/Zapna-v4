import { ZapnaMobileVersionPolicyController, createZapnaApiClient, logoutZapnaSession, mobileHeadersFromMetadata, mobileRuntimeConfigFromGlobal, versionPolicyQueryFromMetadata, type ZapnaApiClient, type ZapnaApiClientOptions, type ZapnaMobilePlatform, type ZapnaMobileRuntimeConfig, type ZapnaMobileVersionPolicyState } from "@zapna/api-client-ts";
import { AppState, Linking, Platform } from "react-native";
import appConfig from "../app.config";
import { appMetadata } from "./app-metadata";
import { createExpoSecureAuthStorage } from "./security/secure-auth-storage";

export type CustomerAppApiClientOptions = Omit<ZapnaApiClientOptions, "mobileHeaders"> & {
  platform: ZapnaMobilePlatform;
  installId?: string;
};

export interface CustomerAppRuntime {
  client: ZapnaApiClient;
  policy: ZapnaMobileVersionPolicyController;
  onLoginComplete(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  onForegroundResume(nowMs?: number): Promise<ZapnaMobileVersionPolicyState>;
  beforeProtectedDeepLink(nowMs?: number): Promise<boolean>;
  canCallProtectedAPI(): boolean;
}

type CustomerLifecycleGlobal = {
  __ZAPNA_MOBILE_RUNTIME__?: Record<string, Partial<ZapnaMobileRuntimeConfig>>;
  __ZAPNA_MOBILE_POLICY__?: Record<string, CustomerAppRuntime>;
  __ZAPNA_MOBILE_LIFECYCLE__?: Record<string, unknown>;
  __ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?: Record<string, Array<{ remove(): void }>>;
  __ZAPNA_AUTH_LIFECYCLE__?: Record<string, {
    onLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null>;
    onLogout?(idempotencyKey: string): Promise<void>;
  }>;
};

export function createCustomerAppApiClient(options: CustomerAppApiClientOptions): ZapnaApiClient {
  return createZapnaApiClient({
    ...options,
    mobileHeaders: () => mobileHeadersFromMetadata(appMetadata, { platform: options.platform, installId: options.installId })
  });
}

export function customerVersionPolicyQuery(platform: ZapnaMobilePlatform): Record<string, string> {
  return versionPolicyQueryFromMetadata(appMetadata, { platform });
}

export function createCustomerMobileVersionPolicy(options: CustomerAppApiClientOptions): ZapnaMobileVersionPolicyController {
  return createCustomerAppRuntime(options).policy;
}

export function createCustomerAppRuntime(options: CustomerAppApiClientOptions): CustomerAppRuntime {
  let policy: ZapnaMobileVersionPolicyController | null = null;
  const client = createCustomerAppApiClient({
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

export function customerMobileRuntimeConfig(): ZapnaMobileRuntimeConfig | null {
  const platform = customerRuntimePlatform();
  const fallback = platform ? { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl, platform } : { baseUrl: appConfig.expo.extra.zapna.apiBaseUrl };
  return mobileRuntimeConfigFromGlobal("customer", fallback);
}

export async function bootstrapCustomerAppRuntime(runtime: ZapnaMobileRuntimeConfig | null = customerMobileRuntimeConfig()): Promise<CustomerAppRuntime | null> {
  if (!runtime) return null;
  publishCustomerRuntimeConfig(runtime);
  const authStorage = await createExpoSecureAuthStorage({ surface: "customer-app" });
  const appRuntime = createCustomerAppRuntime({
    ...runtime,
    authToken: authStorage.getKratosNativeSessionToken,
    deviceBindingProof: authStorage.getZapnaDeviceBindingProof
  });
  await appRuntime.policy.refresh("cold_start");
  installCustomerAppLifecycleHandlers(appRuntime);
  const authLifecycle = (globalThis as CustomerLifecycleGlobal).__ZAPNA_AUTH_LIFECYCLE__?.customer;
  if (authLifecycle) {
    authLifecycle.onLogout = idempotencyKey => logoutZapnaSession(appRuntime.client, idempotencyKey, authStorage.clearAuthSession);
  }
  return appRuntime;
}

export async function bootstrapCustomerAppVersionPolicy(runtime: ZapnaMobileRuntimeConfig | null = customerMobileRuntimeConfig()): Promise<ZapnaMobileVersionPolicyController | null> {
  if (!runtime) return null;
  const appRuntime = await bootstrapCustomerAppRuntime(runtime);
  return appRuntime?.policy ?? null;
}

export function installCustomerAppLifecycleHandlers(runtime: CustomerAppRuntime): void {
  publishCustomerRuntime(runtime);
  const target = globalThis as CustomerLifecycleGlobal;
  target.__ZAPNA_MOBILE_LIFECYCLE__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE__ ?? {}),
    customer: {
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
      await handleCustomerProtectedDeepLink(event.url, runtime);
    })
  ];
  target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ = {
    ...(target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__ ?? {}),
    customer: subscriptions
  };
}

function customerRuntimePlatform(): ZapnaMobilePlatform | null {
  if (Platform.OS === "android" || Platform.OS === "ios") {
    return Platform.OS;
  }
  return null;
}

function isCustomerProtectedDeepLink(url: string): boolean {
  try {
    const parsed = new URL(url);
    return parsed.protocol === "zapna-customer:" && !isCustomerBlockedClientSupportDeepLink(parsed);
  } catch {
    return url.startsWith("zapna-customer://") &&
      !url.includes("/support/blocked-client") &&
      !url.startsWith("zapna-customer://support/blocked-client");
  }
}

function isCustomerBlockedClientSupportDeepLink(parsed: URL): boolean {
  return parsed.protocol === "zapna-customer:" &&
    (
      parsed.pathname === "/support/blocked-client" ||
      (parsed.hostname === "support" && parsed.pathname === "/blocked-client")
    );
}

export function triggerCustomerLoginComplete(): Promise<ZapnaMobileVersionPolicyState | null> {
  const lifecycle = (globalThis as CustomerLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.customer as { onLoginComplete?: () => Promise<ZapnaMobileVersionPolicyState> } | undefined;
  return lifecycle?.onLoginComplete?.() ?? Promise.resolve(null);
}

export function registerCustomerLoginCompletionPolicyCheck(): void {
  const target = globalThis as CustomerLifecycleGlobal;
  target.__ZAPNA_AUTH_LIFECYCLE__ = {
    ...(target.__ZAPNA_AUTH_LIFECYCLE__ ?? {}),
    customer: {
      onLoginComplete: triggerCustomerLoginComplete
    }
  };
}

export function triggerCustomerProtectedDeepLink(url: string): Promise<boolean> {
  const lifecycle = (globalThis as CustomerLifecycleGlobal).__ZAPNA_MOBILE_LIFECYCLE__?.customer as { beforeProtectedDeepLink?: () => Promise<boolean> } | undefined;
  if (!isCustomerProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return lifecycle?.beforeProtectedDeepLink?.() ?? Promise.resolve(false);
}

export function handleCustomerProtectedDeepLink(url: string, runtime: CustomerAppRuntime): Promise<boolean> {
  if (!isCustomerProtectedDeepLink(url)) {
    return Promise.resolve(true);
  }
  return runtime.beforeProtectedDeepLink();
}

export function disposeCustomerAppLifecycleHandlers(): void {
  const target = globalThis as CustomerLifecycleGlobal;
  for (const subscription of target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__?.customer ?? []) {
    subscription.remove();
  }
  if (target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__) {
    target.__ZAPNA_MOBILE_LIFECYCLE_SUBSCRIPTIONS__.customer = [];
  }
}

export function getCustomerAppApiClient(): ZapnaApiClient {
  const runtime = (globalThis as CustomerLifecycleGlobal).__ZAPNA_MOBILE_POLICY__?.customer;
  if (!runtime) {
    throw new Error("customer_api_runtime_unavailable");
  }
  return runtime.client;
}

function publishCustomerRuntimeConfig(runtime: ZapnaMobileRuntimeConfig): void {
  const target = globalThis as CustomerLifecycleGlobal;
  target.__ZAPNA_MOBILE_RUNTIME__ = {
    ...(target.__ZAPNA_MOBILE_RUNTIME__ ?? {}),
    customer: runtime
  };
}

function publishCustomerRuntime(runtime: CustomerAppRuntime): void {
  const target = globalThis as CustomerLifecycleGlobal;
  target.__ZAPNA_MOBILE_POLICY__ = {
    ...(target.__ZAPNA_MOBILE_POLICY__ ?? {}),
    customer: runtime
  };
}
