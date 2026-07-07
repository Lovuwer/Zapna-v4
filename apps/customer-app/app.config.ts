declare const process: { env?: { EAS_BUILD_PROFILE?: string } };

const updateChannel = mobileUpdateChannelForProfile(process.env?.EAS_BUILD_PROFILE ?? "production");

export default {
  expo: {
    name: "Zapna Customer",
    slug: "zapna-customer",
    scheme: "zapna-customer",
    version: "0.0.0",
    orientation: "portrait",
    newArchEnabled: true,
    runtimeVersion: { policy: "appVersion" },
    updates: { url: "https://u.expo.dev/fixture-customer-app" },
    extra: {
      eas: { projectId: "fixture-customer-app" },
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
