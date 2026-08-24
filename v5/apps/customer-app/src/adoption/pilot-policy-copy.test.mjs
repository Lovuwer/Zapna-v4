import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { dirname, join } from "node:path";
import test from "node:test";
import { fileURLToPath } from "node:url";

const appRoot = join(dirname(fileURLToPath(import.meta.url)), "..", "..");

test("active onboarding policy copy describes the real pilot rather than the donor demo", async () => {
  const source = await readFile(
    join(
      appRoot,
      "src",
      "components",
      "onboarding",
      "login",
      "PolicySheet.tsx",
    ),
    "utf8",
  );

  assert.doesNotMatch(
    source,
    /demo build|no account|no server|local fixture|no order can be placed|fictional/i,
  );
  assert.match(source, /check delivery serviceability/);
  assert.match(source, /assigned rider receives only/);
  assert.match(source, /cash-on-delivery amount/);
  assert.match(source, /stock and delivery capacity are committed/);
});
