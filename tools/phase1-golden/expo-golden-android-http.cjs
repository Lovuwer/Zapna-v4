const expoConfigPlugins = require.resolve("expo/config-plugins", { paths: [process.cwd()] });
const { withAndroidManifest } = require(expoConfigPlugins);

module.exports = function withGoldenAndroidHTTP(config) {
  return withAndroidManifest(config, (result) => {
    const application = result.modResults.manifest.application?.[0];
    if (!application?.$) throw new Error("golden Android build could not locate the application manifest");
    application.$["android:usesCleartextTraffic"] = "true";
    return result;
  });
};
