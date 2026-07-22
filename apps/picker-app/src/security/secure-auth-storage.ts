import {
  createExpoSecureAuthStorage as createSharedExpoSecureAuthStorage,
  type ExpoSecureStoreModuleLoader,
  type NativeSecureAuthStorage
} from "@zapna/api-client-ts/native-secure-auth-storage";

export {
  canQueueOfflineHighRiskAction,
  createNativeSecureAuthStorage,
  validateNativeAuthLocalCachePayload,
  type ExpoSecureStoreModule,
  type ExpoSecureStoreModuleLoader,
  type NativeAuthCacheDecision,
  type NativeAuthCacheValidationOptions,
  type NativeSecureAuthStorage,
  type NativeSecureAuthStorageAdapter,
  type NativeSecureAuthStorageProvider,
  type NativeSecureAuthStorageWriteOptions,
  type OfflineHighRiskQueueDecision,
  type OfflineHighRiskQueueRequest
} from "@zapna/api-client-ts/native-secure-auth-storage";

export function createExpoSecureAuthStorage(
  options: { surface: string },
  loadModule: ExpoSecureStoreModuleLoader = async () => await import("expo-secure-store")
): Promise<NativeSecureAuthStorage> {
  return createSharedExpoSecureAuthStorage(options, loadModule);
}
