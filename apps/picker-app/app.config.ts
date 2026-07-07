declare const process: { env?: { EAS_BUILD_PROFILE?: string } };

const updateChannel = mobileUpdateChannelForProfile(process.env?.EAS_BUILD_PROFILE ?? "production");

export default {
  expo: {
    name: "Zapna Picker",
    slug: "zapna-picker",
    scheme: "zapna-picker",
    version: "0.0.0",
    orientation: "portrait",
    newArchEnabled: true,
    runtimeVersion: { policy: "appVersion" },
    updates: { url: "https://u.expo.dev/fixture-picker-app" },
    extra: {
      eas: { projectId: "fixture-picker-app" },
      zapna: {
        apiBaseUrl: "https://api.zapna.in",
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
