import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";

const repositoryRoot = join(import.meta.dirname, "../../../..");

test("mobile apps use development metadata and native secure randomness in Expo Go", async () => {
  for (const [app, actor] of [
    ["customer-app", "customer"],
    ["picker-app", "picker"],
    ["rider-app", "rider"],
  ]) {
    const appRoot = join(repositoryRoot, "apps", app);
    const [config, metadata, phoneCode, phoneScreen] = await Promise.all([
      readFile(join(appRoot, "app.config.ts"), "utf8"),
      readFile(join(appRoot, "src/app-metadata.ts"), "utf8"),
      readFile(join(appRoot, `src/auth/${actor}-phone-code.ts`), "utf8"),
      actor === "customer"
        ? readFile(join(appRoot, "app/onboarding/phone.tsx"), "utf8")
        : Promise.resolve(""),
    ]);

    assert.match(config, /EAS_BUILD_PROFILE \?\? "development"/);
    assert.match(
      metadata,
      /const runningInExpoGo = Constants\.executionEnvironment === ExecutionEnvironment\.StoreClient/
    );
    assert.match(
      metadata,
      /runtime: runningInExpoGo\s*\?\s*null\s*:\s*mobileNativeRuntimeMetadataFromExpoModules/
    );
    assert.match(metadata, /requireComplete: true/);
    assert.match(phoneCode, /import \* as ExpoCrypto from ['"]expo-crypto['"]/);
    assert.match(phoneCode, /randomUUID: secureRandomUUID/);
    assert.match(phoneCode, /randomBytes: secureRandomBytes/);
    assert.match(phoneCode, /ExpoCrypto\.getRandomValues\(new Uint8Array\(size\)\)/);
    if (actor === "customer") {
      assert.match(
        phoneScreen,
        /\{sendError \? \(\s*<Text[\s\S]*testID=\{sendErrorCode \? `golden-customer-send-error-\$\{sendErrorCode\}` : undefined\}/,
      );
    }
  }
});

test("customer routes wait for the mobile API runtime and expose a bounded retry", async () => {
  const layout = await readFile(
    join(repositoryRoot, "apps/customer-app/app/_layout.tsx"),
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
