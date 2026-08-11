const { createHash } = require("node:crypto");
const { readFileSync } = require("node:fs");
const { getDefaultConfig } = require("expo/metro-config");
const { withNativeWind } = require("nativewind/metro");

const config = getDefaultConfig(__dirname);
config.cacheVersion = createHash("md5")
  .update(readFileSync(`${__dirname}/src/theme/tailwind-tokens.cjs`))
  .digest("hex");

module.exports = withNativeWind(config, { input: "./global.css" });
