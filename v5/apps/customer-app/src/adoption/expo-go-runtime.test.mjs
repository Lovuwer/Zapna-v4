import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";

const v5Root = join(import.meta.dirname, "../../../..");
const repositoryRoot = join(v5Root, "..");

const mobileSurfaces = [
  {
    actor: "customer",
    appRoot: join(v5Root, "apps", "customer-app"),
    phoneCode: "customer-phone-code.ts",
  },
  // Picker and rider have not moved into v5 yet. Keep their existing mobile safety contracts
  // under the v5 adoption gate until those surfaces are migrated instead of silently dropping
  // coverage while the reboot is incomplete.
  {
    actor: "picker",
    appRoot: join(repositoryRoot, "apps", "picker-app"),
    phoneCode: "picker-phone-code.ts",
  },
  {
    actor: "rider",
    appRoot: join(repositoryRoot, "apps", "rider-app"),
    phoneCode: "rider-phone-code.ts",
  },
];

test("mobile apps keep Expo Go metadata and native secure-randomness coverage", async () => {
  for (const { actor, appRoot, phoneCode } of mobileSurfaces) {
    const [config, metadata, authSource] = await Promise.all([
      readFile(join(appRoot, "app.config.ts"), "utf8"),
      readFile(join(appRoot, "src/app-metadata.ts"), "utf8"),
      readFile(join(appRoot, "src/auth", phoneCode), "utf8"),
    ]);

    assert.match(config, /EAS_BUILD_PROFILE \?\? "development"/);
    assert.match(
      metadata,
      /const runningInExpoGo = Constants\.executionEnvironment === ExecutionEnvironment\.StoreClient/,
    );
    assert.match(
      metadata,
      /runtime: runningInExpoGo\s*\?\s*null\s*:\s*mobileNativeRuntimeMetadataFromExpoModules/,
    );
    assert.match(metadata, /requireComplete: true/);
    assert.match(authSource, /import \* as ExpoCrypto from ['"]expo-crypto['"]/);
    assert.match(authSource, /randomUUID: secureRandomUUID/);
    assert.match(authSource, /randomBytes: secureRandomBytes/);
    assert.match(authSource, /ExpoCrypto\.getRandomValues\(new Uint8Array\(size\)\)/);

    if (actor === "customer") {
      const phoneScreen = await readFile(
        join(appRoot, "app/onboarding/phone.tsx"),
        "utf8",
      );
      assert.match(
        phoneScreen,
        /\{sendError \? \(\s*<Text[\s\S]*testID=\{sendErrorCode \? `golden-customer-send-error-\$\{sendErrorCode\}` : undefined\}/,
      );
    }
  }
});


test("customer Metro config resolves only helpers inside the isolated v5 workspace", async () => {
  const [metroConfig, resolver] = await Promise.all([
    readFile(join(v5Root, "apps/customer-app/metro.config.cjs"), "utf8"),
    readFile(join(v5Root, "scripts/repo/metro-typescript-esm.cjs"), "utf8"),
  ]);
  assert.match(metroConfig, /\.\.\/\.\.\/scripts\/repo\/metro-typescript-esm\.cjs/);
  assert.match(resolver, /withZapnaTypeScriptEsmResolution/);
});
test("customer routes wait for the mobile API runtime and expose a bounded retry", async () => {
  const layout = await readFile(
    join(v5Root, "apps/customer-app/app/_layout.tsx"),
    "utf8",
  );

  assert.match(
    layout,
    /bootstrapCustomerAppRuntime\(\)[\s\S]*setRuntimeState\(runtime \? 'ready' : 'error'\)/,
  );
  assert.match(
    layout,
    /const ready = resourcesReady && runtimeState !== 'loading'/,
  );
  assert.match(
    layout,
    /if \(!resourcesReady \|\| runtimeState === 'loading'\) return null/,
  );
  assert.match(layout, /testID="golden-customer-runtime-retry"/);
});
