import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

import { tokenizePostgres } from "./lexer.mjs";
import { parseSqlContractDocument } from "./document.mjs";
import {
  canonicalizeContractUnit,
  snapshotSqlContractManifest,
  verifySqlContractManifest,
} from "./contracts.mjs";
import {
  generateExecutableTokenMutations,
  mutateContractUnit,
} from "./mutations.mjs";

const fixtureMigration = `-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION public.sample_contract(p_value text)
RETURNS text
LANGUAGE plpgsql
AS $body$
BEGIN
  RETURN p_value || '/*not a comment*/' || '--still a string';
END
$body$;
-- +goose StatementEnd
CREATE INDEX sample_contract_idx ON public.sample_table (tenant_id, created_at DESC);
-- +goose Down
DROP INDEX sample_contract_idx;
`;

const fixtureQueries = `-- name: ReadSampleContract :one
SELECT sqlc.arg(tenant_id)::uuid AS "TenantID", @actor_id::text, $1::text
FROM public.sample_table
WHERE tenant_id = sqlc.arg(tenant_id)::uuid;
`;

test("tokenizePostgres preserves executable tokens and classifies benign text", () => {
  const tokens = tokenizePostgres(`SELECT E'a''b', "Quoted""Name", @actor_id, $1, 1.25e2::numeric /* outer /* nested */ done */ -- tail
FROM sample WHERE value != $tag$BEGIN; END$tag$;`);
  const executable = tokens.filter((token) => token.executable);

  assert.ok(tokens.some((token) => token.type === "block_comment" && !token.executable));
  assert.ok(tokens.some((token) => token.type === "line_comment" && !token.executable));
  assert.ok(executable.some((token) => token.type === "string" && token.value === "E'a''b'"));
  assert.ok(executable.some((token) => token.type === "quoted_identifier"));
  assert.ok(executable.some((token) => token.type === "parameter" && token.value === "@actor_id"));
  assert.ok(executable.some((token) => token.type === "parameter" && token.value === "$1"));
  assert.ok(executable.some((token) => token.type === "dollar_string" && token.content === "BEGIN; END"));
  assert.ok(executable.some((token) => token.value === "!="));
});

test("parseSqlContractDocument recognizes Goose and SQLC structure", () => {
  const document = parseSqlContractDocument({
    migrationSource: fixtureMigration,
    querySource: fixtureQueries,
  });

  assert.deepEqual(document.units.map((unit) => unit.id), [
    "migration.function.public.sample_contract",
    "migration.index.sample_contract_idx",
    "query.ReadSampleContract",
  ]);
  assert.equal(document.units.some((unit) => unit.text.includes("DROP INDEX")), false);
  assert.equal(document.units.at(-1).cardinality, "one");
  assert.ok(document.units.at(-1).tokens.some((token) => token.value === "@actor_id"));
});

test("canonicalization accepts only benign source transforms", () => {
  const baseline = parseSqlContractDocument({
    migrationSource: fixtureMigration,
    querySource: fixtureQueries,
  }).units[0];
  const transformed = parseSqlContractDocument({
    migrationSource: fixtureMigration
      .replace("CREATE OR REPLACE FUNCTION", "create /* benign */ or\nreplace function")
      .replaceAll("$body$", "$alternate_delimiter$"),
    querySource: fixtureQueries,
  }).units[0];

  assert.equal(canonicalizeContractUnit(transformed), canonicalizeContractUnit(baseline));
});

test("malformed and ambiguous SQL contracts fail closed", () => {
  assert.throws(() => tokenizePostgres("SELECT 'unterminated"), /unterminated/i);
  assert.throws(() => tokenizePostgres("SELECT /* outer /* inner */"), /unterminated/i);
  assert.throws(() => tokenizePostgres("DO $tag$ BEGIN"), /unterminated/i);
  assert.throws(
    () => parseSqlContractDocument({
      migrationSource: fixtureMigration,
      querySource: `SELECT 1;\n${fixtureQueries}`,
    }),
    /before.*SQLC|ownership/i,
  );
  assert.throws(
    () => parseSqlContractDocument({
      migrationSource: fixtureMigration,
      querySource: `${fixtureQueries}\n${fixtureQueries}`,
    }),
    /duplicate/i,
  );
});

test("snapshot and verification enforce exact inventory and fingerprints", () => {
  const document = parseSqlContractDocument({
    migrationSource: fixtureMigration,
    querySource: fixtureQueries,
  });
  const codes = Object.fromEntries(document.units.map((unit) => [
    unit.id,
    unit.sourceKind === "query" ? "DRIFT-QUERY" : "DRIFT-MIGRATION",
  ]));
  const manifest = snapshotSqlContractManifest(document, {
    schema_version: 1,
    contract_id: "fixture.v1",
    sources: {
      migration: "fixture.sql",
      query: "fixture-queries.sql",
    },
    stable_codes: codes,
  });

  assert.equal(verifySqlContractManifest(document, manifest).ok, true);
  const drifted = mutateContractUnit(document, document.units[0].id, {
    kind: "replace",
    tokenIndex: 0,
  });
  const driftDocument = parseSqlContractDocument(drifted);
  const result = verifySqlContractManifest(driftDocument, manifest);
  assert.equal(result.ok, false);
  assert.equal(result.failures[0].code, "DRIFT-MIGRATION");
});

test("generated token and inventory mutations are deterministic and source-changing", () => {
  const document = parseSqlContractDocument({
    migrationSource: fixtureMigration,
    querySource: fixtureQueries,
  });
  const manifest = snapshotSqlContractManifest(document, {
    schema_version: 1,
    contract_id: "fixture.v1",
    sources: { migration: "fixture.sql", query: "fixture-queries.sql" },
    stable_codes: Object.fromEntries(document.units.map((unit) => [unit.id, "DRIFT-FIXTURE"])),
  });
  const mutations = generateExecutableTokenMutations(document, manifest);

  assert.deepEqual(new Set(mutations.map((entry) => entry.mutation.kind)), new Set([
    "insert",
    "delete",
    "replace",
    "adjacent-swap",
    "unit-add",
    "unit-omit",
    "unit-duplicate",
    "unit-reorder",
  ]));
  for (const entry of mutations) {
    const changed = mutateContractUnit(document, entry.unitId, entry.mutation);
    assert.notEqual(
      `${changed.migrationSource}\n${changed.querySource}`,
      `${document.migrationSource}\n${document.querySource}`,
      `${entry.unitId} ${entry.mutation.kind}`,
    );
  }
});

test("every V2-033 unit accepts benign comments, whitespace, keyword case, and dollar delimiters", async () => {
  const [migrationSource, querySource, manifestText] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v1.json", "utf8"),
  ]);
  const document = parseSqlContractDocument({ migrationSource, querySource });
  for (const unit of document.units) {
    const transformed = {
      ...unit,
      tokens: [
        { type: "whitespace", value: "\n  ", executable: false },
        { type: "block_comment", value: "/* benign */", executable: false },
        ...unit.tokens.map((token) => ["keyword", "identifier"].includes(token.type)
          ? { ...token, value: token.value === token.value.toUpperCase()
            ? token.value.toLowerCase()
            : token.value.toUpperCase() }
          : token),
      ],
    };
    assert.equal(
      canonicalizeContractUnit(transformed),
      canonicalizeContractUnit(unit),
      unit.id,
    );
  }

  const delimiterDocument = parseSqlContractDocument({
    migrationSource: migrationSource
      .replaceAll("$function$", "$benign_function$")
      .replaceAll("$$", "$benign_body$"),
    querySource,
  });
  assert.equal(
    verifySqlContractManifest(delimiterDocument, JSON.parse(manifestText)).ok,
    true,
  );
});

test("the V2-033 manifest rejects every generated executable mutation", { timeout: 60_000 }, async () => {
  const [migrationSource, querySource, manifestText] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v1.json", "utf8"),
  ]);
  const document = parseSqlContractDocument({ migrationSource, querySource });
  const manifest = JSON.parse(manifestText);
  assert.equal(verifySqlContractManifest(document, manifest).ok, true);

  for (const entry of generateExecutableTokenMutations(document, manifest)) {
    const changed = mutateContractUnit(document, entry.unitId, entry.mutation);
    const result = verifySqlContractManifest(changed.document, manifest);
    assert.equal(result.ok, false, `${entry.unitId} ${entry.mutation.kind}`);
    assert.ok(
      result.failures.some((failure) => failure.code === entry.expectedCode),
      `${entry.unitId} ${entry.mutation.kind} must fail ${entry.expectedCode}`,
    );
  }
});
