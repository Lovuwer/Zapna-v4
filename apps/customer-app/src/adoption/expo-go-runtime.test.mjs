import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";

const repositoryRoot = join(import.meta.dirname, "../../../..");

test("mobile apps use development metadata in Expo Go without weakening build checks", async () => {
  for (const app of ["customer-app", "picker-app", "rider-app"]) {
    const appRoot = join(repositoryRoot, "apps", app);
    const [config, metadata] = await Promise.all([
      readFile(join(appRoot, "app.config.ts"), "utf8"),
      readFile(join(appRoot, "src/app-metadata.ts"), "utf8"),
    ]);

    assert.match(config, /EAS_BUILD_PROFILE \?\? "development"/);
    assert.match(metadata, /ExecutionEnvironment\.StoreClient/);
    assert.match(
      metadata,
      /requireComplete: Constants\.executionEnvironment !== ExecutionEnvironment\.StoreClient/
    );
  }
});
