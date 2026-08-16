declare const process: {
  env?: {
    EAS_BUILD_PROFILE?: string;
    EXPO_PUBLIC_KRATOS_URL?: string;
    EXPO_PUBLIC_ZAPNA_API_URL?: string;
    GOOGLE_MAPS_ANDROID_API_KEY?: string;
    ZAPNA_PHASE1_GOLDEN_ANDROID_HTTP?: string;
    ZAPNA_PHASE1_GOLDEN_DEV_SESSION?: string;
  };
};

const updateChannel = mobileUpdateChannelForProfile(process.env?.EAS_BUILD_PROFILE ?? "development");
const easBuild = Boolean(process.env?.EAS_BUILD_PROFILE);
const googleMapsAndroidAPIKey = process.env?.GOOGLE_MAPS_ANDROID_API_KEY?.trim() ?? "";
const goldenAndroidHTTP = process.env?.ZAPNA_PHASE1_GOLDEN_ANDROID_HTTP === "1";
const goldenDevSession = process.env?.ZAPNA_PHASE1_GOLDEN_DEV_SESSION?.trim();

export default {
  expo: {
    name: "Zapna Customer",
    slug: "zapna-customer",
    scheme: "zapna-customer",
    version: "0.0.0",
    orientation: "portrait",
    icon: "./assets/images/icon.png",
    userInterfaceStyle: "automatic",
    newArchEnabled: true,
    splash: {
      image: "./assets/images/splash-icon.png",
      resizeMode: "contain",
      backgroundColor: "#ffffff"
    },
    android: {
      adaptiveIcon: {
        foregroundImage: "./assets/images/adaptive-icon.png",
        backgroundColor: "#ffffff"
      },
      edgeToEdgeEnabled: true,
      predictiveBackGestureEnabled: false,
      permissions: [
        "ACCESS_COARSE_LOCATION",
        "ACCESS_FINE_LOCATION"
      ],
      package: "com.zapna.customer",
      ...(googleMapsAndroidAPIKey
        ? {
            config: {
              googleMaps: {
                apiKey: googleMapsAndroidAPIKey
              }
            }
          }
        : {})
    },
    plugins: [
      "expo-router",
      "expo-font",
      "expo-secure-store",
      [
        "expo-location",
        {
          locationAlwaysAndWhenInUsePermission: "Zapna uses your location to show addresses near you and place the delivery pin."
        }
      ],
      ...(goldenAndroidHTTP
        ? ["../../tools/phase1-golden/expo-golden-android-http.cjs"]
        : []),
    ],
    ...(easBuild
      ? {
          runtimeVersion: { policy: "appVersion" },
          updates: { url: "https://u.expo.dev/fixture-customer-app" }
        }
      : {}),
    extra: {
      ...(easBuild ? { eas: { projectId: "fixture-customer-app" } } : {}),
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
