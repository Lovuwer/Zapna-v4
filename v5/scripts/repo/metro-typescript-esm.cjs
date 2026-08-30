"use strict";

const API_CLIENT_SOURCE_SEGMENT =
  "/packages/api-client-ts/src/";

function withZapnaTypeScriptEsmResolution(config) {
  const resolver = config.resolver ?? {};
  const upstream = resolver.resolveRequest;
  return {
    ...config,
    resolver: {
      ...resolver,
      resolveRequest(context, moduleName, platform) {
        const resolve = upstream
          ? (name) => upstream(context, name, platform)
          : (name) => context.resolveRequest(context, name, platform);
        if (
          isZapnaApiClientSource(context.originModulePath) &&
          isRelativeJavaScriptSpecifier(moduleName)
        ) {
          return resolve(moduleName.slice(0, -3));
        }
        return resolve(moduleName);
      },
    },
  };
}

function isZapnaApiClientSource(originModulePath) {
  return String(originModulePath)
    .replaceAll("\\", "/")
    .includes(API_CLIENT_SOURCE_SEGMENT);
}

function isRelativeJavaScriptSpecifier(moduleName) {
  return (
    (moduleName.startsWith("./") || moduleName.startsWith("../")) &&
    moduleName.endsWith(".js")
  );
}

module.exports = { withZapnaTypeScriptEsmResolution };
