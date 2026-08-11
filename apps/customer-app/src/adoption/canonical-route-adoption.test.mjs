import assert from "node:assert/strict";
import { access, readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";
import { donorRouteManifest } from "./donor-route-manifest.mjs";

const appRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");

test("adopts every donor route source at its declared canonical location", async () => {
  await Promise.all(
    donorRouteManifest.map((route) =>
      access(join(appRoot, ...route.canonical_path.split("/"))),
    ),
  );
});

test("keeps deferred screens unreachable through Expo Router", async () => {
  const rootLayout = await readFile(join(appRoot, "app", "_layout.tsx"), "utf8");
  const tabLayout = await readFile(
    join(appRoot, "app", "(tabs)", "_layout.tsx"),
    "utf8",
  );

  await assert.rejects(access(join(appRoot, "app", "index.tsx")));
  await assert.rejects(access(join(appRoot, "app", "wishlist.tsx")));
  await assert.rejects(
    access(join(appRoot, "app", "(tabs)", "reorder.tsx")),
  );
  await assert.rejects(
    access(join(appRoot, "app", "onboarding", "notifications.tsx")),
  );
  assert.doesNotMatch(rootLayout, /name=["']wishlist["']/);
  assert.doesNotMatch(tabLayout, /name=["']reorder["']/);
});
