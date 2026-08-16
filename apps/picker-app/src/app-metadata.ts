import * as ExpoApplication from "expo-application";
import Constants, { ExecutionEnvironment } from "expo-constants";
import * as ExpoUpdates from "expo-updates";
import { mobileNativeRuntimeMetadataFromExpoModules, resolveMobileAppMetadata, type ZapnaMobileAppMetadata, type ZapnaMobileUpdateChannel } from "@zapna/api-client-ts";
import appConfig from "../app.config";

const release = appConfig.expo.extra.zapna.mobileRelease;
const runningInExpoGo = Constants.executionEnvironment === ExecutionEnvironment.StoreClient;
const resolvedMetadata = resolveMobileAppMetadata({
  app: "picker",
  fallback: {
    nativeVersion: appConfig.expo.version,
    buildNumber: release.buildNumber,
    runtimeVersion: appConfig.expo.version,
    updateChannel: mobileUpdateChannel(release.updateChannel),
    apiClientVersion: "1.0.0"
  },
  runtime: runningInExpoGo
    ? null
    : mobileNativeRuntimeMetadataFromExpoModules(ExpoApplication, ExpoUpdates, {
        app: "picker",
        requireComplete: true
      })
});

export const appMetadata = {
  ...resolvedMetadata,
  surface: "picker",
  storeSubmission: appConfig.expo.extra.zapna.bd001StoreSubmission
} satisfies ZapnaMobileAppMetadata & { surface: "picker"; storeSubmission: string };

function mobileUpdateChannel(value: string): ZapnaMobileUpdateChannel {
  switch (value) {
    case "development":
    case "preview":
    case "staging":
    case "production":
      return value;
    default:
      throw new Error(`Unsupported picker update channel: ${value}`);
  }
}
