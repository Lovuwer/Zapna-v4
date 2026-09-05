import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import openapiTS, { astToString, COMMENT_HEADER } from "openapi-typescript";

const manifest = JSON.parse(await readFile(new URL("../openapi-client-manifest.json", import.meta.url), "utf8"));
const generated = await readFile(new URL("../src/generated/core.ts", import.meta.url));
const digest = `sha256:${createHash("sha256").update(generated).digest("hex")}`;
const entry = manifest.output_files?.find((candidate) => candidate.path?.endsWith("packages/api-client-ts/src/generated/core.ts"));
assert.ok(entry, "generated client manifest must describe src/generated/core.ts");
assert.equal(digest, entry.sha256, "generated client drifted from its committed manifest");

const catalogAst = await openapiTS(new URL("../openapi/catalog.v1.openapi.json", import.meta.url));
const expectedCatalog = `${COMMENT_HEADER}${astToString(catalogAst)}`;
const generatedCatalog = await readFile(new URL("../src/generated/catalog.ts", import.meta.url), "utf8");
assert.equal(
  generatedCatalog,
  expectedCatalog,
  "generated catalog client drifted from openapi/catalog.v1.openapi.json; run pnpm generate:catalog",
);
