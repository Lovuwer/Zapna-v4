declare const process: {
  env?: {
    EAS_BUILD_PROFILE?: string;
    EXPO_PUBLIC_KRATOS_URL?: string;
    EXPO_PUBLIC_ZAPNA_API_URL?: string;
    ZAPNA_PHASE1_GOLDEN_ANDROID_HTTP?: string;
    ZAPNA_PHASE1_GOLDEN_DEV_SESSION?: string;
  };
};

const updateChannel = mobileUpdateChannelForProfile(process.env?.EAS_BUILD_PROFILE ?? "development");
const easBuild = Boolean(process.env?.EAS_BUILD_PROFILE);
const goldenAndroidHTTP = process.env?.ZAPNA_PHASE1_GOLDEN_ANDROID_HTTP === "1";
const goldenDevSession = process.env?.ZAPNA_PHASE1_GOLDEN_DEV_SESSION?.trim();

export default {
  expo: {
    name: "Zapna Picker",
    slug: "zapna-picker",
    scheme: "zapna-picker",
    version: "0.0.0",
    orientation: "portrait",
    userInterfaceStyle: "light",
    newArchEnabled: true,
    android: {
      package: "com.zapna.picker",
      edgeToEdgeEnabled: true,
      predictiveBackGestureEnabled: false
    },
    plugins: [
      "expo-router",
      "expo-secure-store",
      ...(goldenAndroidHTTP
        ? ["../../tools/phase1-golden/expo-golden-android-http.cjs"]
        : []),
    ],
    ...(easBuild
      ? {
          runtimeVersion: { policy: "appVersion" },
          updates: { url: "https://u.expo.dev/fixture-picker-app" }
        }
      : {}),
    extra: {
      ...(easBuild ? { eas: { projectId: "fixture-picker-app" } } : {}),
      zapna: {
        apiBaseUrl: process.env?.EXPO_PUBLIC_ZAPNA_API_URL ?? "https://api.zapna.in",
        kratosPublicOrigin: process.env?.EXPO_PUBLIC_KRATOS_URL ?? "https://identity.zapna.in",
        mobileRelease: { buildNumber: "100", updateChannel },
        environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" },
        bd001StoreSubmission: "blocked",
        ...(goldenDevSession ? { goldenDevSession } : {})
      }
    }
  }
};

function mobileUpdateChannelForProfile(profile: string): "development" | "preview" | "staging" | "production" {
  switch (profile) {
    case "development":
    case "preview":
    case "staging":
    case "production":
      return profile;
    default:
      return "production";
  }
}
