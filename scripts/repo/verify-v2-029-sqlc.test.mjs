import assert from "node:assert/strict";
import { mkdtemp, mkdir, rm, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { test } from "node:test";

const verifier = await import("./verify-v2-029-sqlc.mjs");

test("V2-029 SQLC architecture resolves owners structurally and validates the facade AST", async (t) => {
  assert.equal(typeof verifier.verifyV2029SQLCArchitecture, "function");
  assert.equal(typeof verifier.normalizeGeneratedText, "function");
  assert.equal(verifier.normalizeGeneratedText("package db\r\n\r\n"), "package db\n\n");
  assert.deepEqual(
    verifier.dockerUserArgs(),
    typeof process.getuid === "function"
      ? ["--user", `${process.getuid()}:${process.getgid()}`]
      : [],
  );

  const coreRoot = await mkdtemp(join(tmpdir(), "zapna-v2-029-sqlc-architecture-"));
  t.after(() => rm(coreRoot, { recursive: true, force: true }));
  const queryDirectory = join(coreRoot, "internal/db/queries");
  await mkdir(queryDirectory, { recursive: true });
  await writeFile(join(queryDirectory, "v2_029_uploads.sql"), "-- name: Example :one\nSELECT 1;\n");
  await writeFile(
    join(coreRoot, "internal/db/queries_v2_029.go"),
    "package db\r\n\r\nimport v2029sqlc \"github.com/zapna/core/internal/db/v2029sqlc\"\r\n\r\ntype Example = v2029sqlc.Example\r\n",
  );
  await writeFile(
    join(coreRoot, "sqlc.v2_029.yaml"),
    "version: \"2\"\nsql:\n  - engine: postgresql\n    queries: ./internal/db/queries/../queries/v2_029_uploads.sql\n    schema: migrations\n",
  );

  const valid = await verifier.verifyV2029SQLCArchitecture(coreRoot);
  assert.equal(valid.owner.configName, "sqlc.v2_029.yaml");
  assert.equal(valid.owner.kind, "file");

  await writeFile(
    join(coreRoot, "sqlc.directory.yaml"),
    "version: \"2\"\nsql:\n  - engine: postgresql\n    queries:\n      - internal/db/queries\n    schema: migrations\n",
  );
  await assert.rejects(
    verifier.verifyV2029SQLCArchitecture(coreRoot),
    /exactly one sqlc query entry/,
  );

  await rm(join(coreRoot, "sqlc.directory.yaml"));
  await writeFile(
    join(coreRoot, "internal/db/queries_v2_029.go"),
    "package db\n\nimport v2029sqlc \"github.com/zapna/core/internal/db/v2029sqlc\"\n\ntype Example = v2029sqlc.Example\nfunc hiddenSQL() string { return \"SEL\" + \"ECT 1\" }\n",
  );
  await assert.rejects(
    verifier.verifyV2029SQLCArchitecture(coreRoot),
    /facade may contain declarations only/,
  );
});
