import assert from "node:assert/strict";
import { createRequire } from "node:module";
import test from "node:test";

const require = createRequire(import.meta.url);

test("maps NodeNext relative .js specifiers to TypeScript source only inside the API client", () => {
  const { withZapnaTypeScriptEsmResolution } = require(
    "./metro-typescript-esm.cjs",
  );
  const requests = [];
  const config = withZapnaTypeScriptEsmResolution({ resolver: {} });
  const context = {
    originModulePath:
      "C:\\repo\\packages\\api-client-ts\\src\\index.ts",
    resolveRequest(_context, moduleName, platform) {
      requests.push({ moduleName, platform });
      if (moduleName === "./client") {
        return { filePath: "C:\\repo\\packages\\api-client-ts\\src\\client.ts" };
      }
      throw new Error("unexpected resolution");
    },
  };

  const result = config.resolver.resolveRequest(
    context,
    "./client.js",
    "android",
  );
  assert.equal(result.filePath.endsWith("client.ts"), true);
  assert.deepEqual(requests, [{ moduleName: "./client", platform: "android" }]);
});

test("leaves non-Zapna and non-relative requests on the normal Metro resolver", () => {
  const { withZapnaTypeScriptEsmResolution } = require(
    "./metro-typescript-esm.cjs",
  );
  const requests = [];
  const config = withZapnaTypeScriptEsmResolution({ resolver: {} });
  const context = {
    originModulePath: "C:\\repo\\apps\\picker-app\\app\\index.tsx",
    resolveRequest(_context, moduleName, platform) {
      requests.push({ moduleName, platform });
      return { filePath: moduleName };
    },
  };

  config.resolver.resolveRequest(context, "./screen.js", "android");
  config.resolver.resolveRequest(
    { ...context, originModulePath: "C:\\repo\\packages\\api-client-ts\\src\\index.ts" },
    "openapi-fetch",
    "android",
  );
  assert.deepEqual(requests, [
    { moduleName: "./screen.js", platform: "android" },
    { moduleName: "openapi-fetch", platform: "android" },
  ]);
});
