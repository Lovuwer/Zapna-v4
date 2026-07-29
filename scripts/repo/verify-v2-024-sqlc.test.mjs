import assert from "node:assert/strict";
import { mkdtemp, mkdir, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";

import { verifyV2024SQLCArchitecture } from "./verify-v2-024-sqlc.mjs";

async function fixture(configs, adapter = "package db\n") {
  const root = await mkdtemp(join(tmpdir(), "v2-024-sqlc-test-"));
  await mkdir(join(root, "internal/db/queries"), { recursive: true });
  await mkdir(join(root, "internal/db/v2024sqlc"), { recursive: true });
  await mkdir(join(root, "internal/catalog"), { recursive: true });
  await mkdir(join(root, "cmd/core"), { recursive: true });
  await writeFile(join(root, "internal/db/queries/v2_024_catalog.sql"), "-- name: Query :one\nSELECT 1;\n");
  await writeFile(join(root, "internal/db/queries_v2_024.go"), adapter);
  await writeFile(join(root, "internal/db/v2024sqlc/db.go"), "package v2024sqlc\n");
  await writeFile(join(root, "internal/db/v2024sqlc/models.go"), "package v2024sqlc\n");
  await writeFile(join(root, "internal/db/v2024sqlc/v2_024_catalog.sql.go"), "package v2024sqlc\n");
  await writeFile(join(root, "internal/catalog/postgres_store.go"), "package catalog\n");
  for (const [name, content] of Object.entries(configs)) {
    await writeFile(join(root, name), content);
  }
  return root;
}

const valid = `version: "2"
sql:
  - engine: postgresql
    queries: internal/db/queries/v2_024_catalog.sql
    schema: migrations
    gen:
      go:
        package: v2024sqlc
        out: internal/db/v2024sqlc
        sql_package: pgx/v5
        emit_methods_with_db_argument: true
        emit_interface: false
`;

test("requires the dedicated config as sole query owner", async () => {
  const root = await fixture({
    "sqlc.v2_024.yaml": valid,
    "sqlc.yaml": valid,
  });
  await assert.rejects(verifyV2024SQLCArchitecture(root), /exactly one/);
});

test("rejects generated imports outside the stable adapter", async () => {
  const root = await fixture({ "sqlc.v2_024.yaml": valid });
  await writeFile(
    join(root, "internal/catalog/leak.go"),
    'package catalog\nimport "github.com/zapna/core/internal/db/v2024sqlc"\n',
  );
  await assert.rejects(verifyV2024SQLCArchitecture(root), /only queries_v2_024.go may import/);
});

test("rejects generated imports from command packages", async () => {
  const root = await fixture({ "sqlc.v2_024.yaml": valid });
  await writeFile(
    join(root, "cmd/core/main.go"),
    'package main\nimport _ "github.com/zapna/core/internal/db/v2024sqlc"\n',
  );
  await assert.rejects(verifyV2024SQLCArchitecture(root), /only queries_v2_024.go may import/);
});

test("rejects handwritten SQL in the stable adapter", async () => {
  const root = await fixture(
    { "sqlc.v2_024.yaml": valid },
    "package db\nconst query = `SELECT * FROM product`\n",
  );
  await assert.rejects(verifyV2024SQLCArchitecture(root), /handwritten SQL/);
});

test("rejects a duplicate handwritten publish-scope lock", async () => {
  const root = await fixture({ "sqlc.v2_024.yaml": valid });
  await writeFile(
    join(root, "internal/catalog/postgres_store.go"),
    "package catalog\nconst lock = `SELECT 1 FROM outlet WHERE outlet_id = $1 FOR UPDATE`\n",
  );
  await assert.rejects(
    verifyV2024SQLCArchitecture(root),
    /duplicates generated V2-024 catalog SQL/,
  );
});
