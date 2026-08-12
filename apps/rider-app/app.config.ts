declare const process: {
  env?: {
    EAS_BUILD_PROFILE?: string;
    EXPO_PUBLIC_KRATOS_URL?: string;
    EXPO_PUBLIC_ZAPNA_API_URL?: string;
  };
};

const updateChannel = mobileUpdateChannelForProfile(process.env?.EAS_BUILD_PROFILE ?? "development");
const easBuild = Boolean(process.env?.EAS_BUILD_PROFILE);

export default {
  expo: {
    name: "Zapna Rider",
    slug: "zapna-rider",
    scheme: "zapna-rider",
    version: "0.0.0",
    orientation: "portrait",
    userInterfaceStyle: "light",
    newArchEnabled: true,
    android: {
      package: "com.zapna.rider",
      edgeToEdgeEnabled: true,
      predictiveBackGestureEnabled: false
    },
    plugins: ["expo-router", "expo-secure-store"],
    ...(easBuild
      ? {
          runtimeVersion: { policy: "appVersion" },
          updates: { url: "https://u.expo.dev/fixture-rider-app" }
        }
      : {}),
    extra: {
      ...(easBuild ? { eas: { projectId: "fixture-rider-app" } } : {}),
      zapna: {
        apiBaseUrl: process.env?.EXPO_PUBLIC_ZAPNA_API_URL ?? "https://api.zapna.in",
        kratosPublicOrigin: process.env?.EXPO_PUBLIC_KRATOS_URL ?? "https://identity.zapna.in",
        mobileRelease: { buildNumber: "100", updateChannel },
        environmentChannels: { development: "development", preview: "preview", staging: "staging", production: "production" },
        bd001StoreSubmission: "blocked"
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
