const { getDefaultConfig } = require("expo/metro-config");
const {
  withZapnaTypeScriptEsmResolution,
} = require("../../scripts/repo/metro-typescript-esm.cjs");

module.exports = withZapnaTypeScriptEsmResolution(
  getDefaultConfig(__dirname),
);
