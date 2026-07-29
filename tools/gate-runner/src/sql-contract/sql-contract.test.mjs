import assert from "node:assert/strict";
import { EventEmitter } from "node:events";
import { readFile } from "node:fs/promises";
import test from "node:test";

import { tokenizePostgres } from "./lexer.mjs";
import {
  parseSqlContractDocument,
  reparseSqlContractDocument,
} from "./document.mjs";
import {
  canonicalizeContractUnit,
  snapshotSqlContractManifest,
  verifySqlContractManifest,
} from "./contracts.mjs";
import {
  generateExecutableTokenMutations,
  mutateContractUnit,
} from "./mutations.mjs";
import {
  FIXED_EXHAUSTIVE_SHARD_COUNT,
  loadCurrentSqlContract,
  runCurrentSourceExhaustiveVerification,
  selectFixedModuloShard,
  validateCurrentShardResult,
  validateLockedCurrentInventory,
} from "./exhaustive-runner.mjs";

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

function fixtureDefinition(document, contractId = "fixture.v2") {
  return {
    schema_version: 2,
    contract_id: contractId,
    sources: { migration: "fixture.sql", query: "fixture-queries.sql" },
    stable_codes: Object.fromEntries(document.units.map((unit) => [unit.id, "DRIFT-FIXTURE"])),
  };
}

function parseChangedSources(changed) {
  try {
    return parseSqlContractDocument(changed);
  } catch (error) {
    return error;
  }
}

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

test("V2-033 ordered migration sources retain independent Goose ownership", () => {
  const replacementMigration = fixtureMigration.replace(
    "RETURN p_value || '/*not a comment*/' || '--still a string';",
    "RETURN lower(p_value);",
  );
  const document = parseSqlContractDocument({
    migrationSources: [fixtureMigration, replacementMigration],
    querySource: fixtureQueries,
  });

  assert.deepEqual(document.units.filter((unit) => unit.sourceKind === "migration").map((unit) => [
    unit.id,
    unit.migrationIndex,
  ]), [
    ["migration.function.public.sample_contract", 0],
    ["migration.index.sample_contract_idx", 0],
    ["migration.function.public.sample_contract.2", 1],
    ["migration.index.sample_contract_idx.2", 1],
  ]);
  assert.equal(document.structure.goose.migrations.length, 2);
  assert.deepEqual(
    document.structure.goose.migrations.map((migration) => migration.statement_blocks.length),
    [1, 1],
  );

  const manifest = snapshotSqlContractManifest(document, {
    schema_version: 2,
    contract_id: "fixture.ordered.v2",
    sources: {
      migrations: ["fixture.sql", "fixture-replacement.sql"],
      query: "fixture-queries.sql",
    },
    stable_codes: Object.fromEntries(document.units.map((unit) => [
      unit.id,
      unit.migrationIndex === 1 ? "DRIFT-ORDERED-REPLACEMENT" : "DRIFT-FIXTURE",
    ])),
  });
  assert.deepEqual(manifest.sources.migrations, ["fixture.sql", "fixture-replacement.sql"]);
  assert.equal(verifySqlContractManifest(document, manifest).ok, true);

  const replacement = document.units.find((unit) => unit.id === "migration.function.public.sample_contract.2");
  const changed = mutateContractUnit(document, replacement.id, {
    kind: "replace",
    tokenIndex: 0,
    expectedCode: "DRIFT-ORDERED-REPLACEMENT",
  });
  assert.equal(changed.migrationSources[0], fixtureMigration);
  assert.notEqual(changed.migrationSources[1], replacementMigration);
  const drift = verifySqlContractManifest(parseSqlContractDocument(changed), manifest);
  assert.equal(drift.ok, false);
  assert.ok(drift.failures.some((failure) => failure.code === "DRIFT-ORDERED-REPLACEMENT"));

  const orderMutation = generateExecutableTokenMutations(document, manifest).find(
    (entry) => entry.mutation.kind === "migration-source-reorder",
  );
  assert.ok(orderMutation);
  const reordered = mutateContractUnit(document, orderMutation.unitId, orderMutation.mutation);
  const reorderedDrift = verifySqlContractManifest(parseSqlContractDocument(reordered), manifest);
  assert.equal(reorderedDrift.ok, false);
  assert.ok(reorderedDrift.failures.some((failure) => failure.code === orderMutation.expectedCode));
});

test("V2-033 ordered migration duplicate attribution stays with its owning source", () => {
  const grant = "\nGRANT EXECUTE ON FUNCTION public.sample_contract(text) TO fixture_runtime;";
  const firstMigration = fixtureMigration.replace("-- +goose Down", `${grant}\n-- +goose Down`);
  const secondMigration = firstMigration.replace(
    "RETURN p_value || '/*not a comment*/' || '--still a string';",
    "RETURN lower(p_value);",
  );
  const document = parseSqlContractDocument({
    migrationSources: [firstMigration, secondMigration],
    querySource: fixtureQueries,
  });
  const stableCodes = Object.fromEntries(document.units.map((unit) => [
    unit.id,
    unit.id.endsWith(".2") ? "DRIFT-SECOND-MIGRATION" : "DRIFT-FIRST-MIGRATION",
  ]));
  const manifest = snapshotSqlContractManifest(document, {
    schema_version: 2,
    contract_id: "fixture.ordered-duplicate-attribution.v2",
    sources: {
      migrations: ["fixture.sql", "fixture-replacement.sql"],
      query: "fixture-queries.sql",
    },
    stable_codes: stableCodes,
  });
  const target = document.units.find(
    (unit) => unit.id === "migration.grant.public.sample_contract.2",
  );
  const changed = mutateContractUnit(document, target.id, {
    kind: "unit-duplicate",
    expectedCode: stableCodes[target.id],
  });
  const drift = verifySqlContractManifest(parseSqlContractDocument(changed), manifest);

  assert.equal(drift.ok, false);
  assert.ok(drift.failures.some((failure) =>
    failure.kind === "duplicate_unit"
    && failure.unitId === target.id
    && failure.code === "DRIFT-SECOND-MIGRATION"));
});

test("V2-033 incremental ordered migration reparsing matches full parsing", () => {
  const replacementMigration = fixtureMigration.replace(
    "RETURN p_value || '/*not a comment*/' || '--still a string';",
    "RETURN lower(p_value);",
  );
  const document = parseSqlContractDocument({
    migrationSources: [fixtureMigration, replacementMigration],
    querySource: fixtureQueries,
  });
  const target = document.units.find(
    (unit) => unit.id === "migration.function.public.sample_contract.2",
  );
  const changed = mutateContractUnit(document, target.id, {
    kind: "replace",
    tokenIndex: 0,
    expectedCode: "DRIFT-ORDERED-REPLACEMENT",
  });

  assert.deepEqual(
    reparseSqlContractDocument(document, changed),
    parseSqlContractDocument(changed),
  );

  const firstTarget = document.units.find(
    (unit) => unit.id === "migration.function.public.sample_contract",
  );
  const changedFirst = mutateContractUnit(document, firstTarget.id, {
    kind: "replace",
    tokenIndex: 0,
    expectedCode: "DRIFT-FIXTURE",
  });
  assert.deepEqual(
    reparseSqlContractDocument(document, changedFirst),
    parseSqlContractDocument(changedFirst),
  );
});

test("V2-033 import kind expand-only Down block is structurally owned", () => {
  const migrationSource = `-- +goose Up
ALTER TABLE public.sample_table ADD COLUMN import_kind text;
-- +goose Down
-- +goose StatementBegin
DO $migration$
BEGIN
  RAISE EXCEPTION 'v2_033_import_kind_expand_only';
END
$migration$;
-- +goose StatementEnd
`;
  const document = parseSqlContractDocument({ migrationSource, querySource: fixtureQueries });
  assert.deepEqual(document.structure.goose.statement_blocks.map((block) => [
    block.section,
    block.unit_ids,
  ]), [["down", []]]);
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document, "fixture.down.v2"));
  assert.equal(verifySqlContractManifest(document, manifest).ok, true);
  const boundaryMutation = generateExecutableTokenMutations(document, manifest).find(
    (entry) =>
      entry.mutation.kind === "goose-boundary-remove"
      && entry.mutation.boundaryIndex === 0,
  );
  assert.ok(boundaryMutation);
  const changed = mutateContractUnit(document, boundaryMutation.unitId, boundaryMutation.mutation);
  const drift = verifySqlContractManifest(parseChangedSources(changed), manifest);
  assert.equal(drift.ok, false);
  assert.ok(drift.failures.some((failure) => failure.code === boundaryMutation.expectedCode));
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
    schema_version: 2,
    contract_id: "fixture.v2",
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
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document));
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
    "sqlc-directive-remove",
    "sqlc-directive-duplicate",
    "sqlc-directive-move",
    "sqlc-directive-name",
    "sqlc-directive-cardinality",
    "sqlc-directive-malformed",
    "goose-boundary-remove",
    "goose-boundary-add",
    "goose-boundary-move",
    "goose-boundary-duplicate",
    "goose-boundary-remove-all",
  ]));
  for (const entry of mutations) {
    const changed = mutateContractUnit(document, entry.unitId, entry.mutation);
    assert.notEqual(
      `${changed.migrationSource}\n${changed.querySource}`,
      `${document.migrationSource}\n${document.querySource}`,
      `${entry.unitId} ${entry.mutation.kind}`,
    );
    assert.equal(Object.hasOwn(changed, "document"), false, "mutations must never synthesize documents");
    assert.deepEqual(Object.keys(changed).sort(), ["migrationSource", "mutationContext", "querySource"]);
  }
});

test("source-changing mutations are reparsed and parse errors retain owning context", () => {
  const document = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries });
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document));
  const changed = mutateContractUnit(document, document.units[0].id, {
    kind: "delete",
    tokenIndex: 0,
    expectedCode: "DRIFT-FIXTURE",
  });

  assert.equal(Object.hasOwn(changed, "document"), false);
  const reparsed = parseChangedSources(changed);
  const result = verifySqlContractManifest(reparsed, manifest);
  assert.equal(result.ok, false);
  assert.ok(result.failures.some((failure) => failure.code === "DRIFT-FIXTURE"));

  const malformed = {
    ...changed,
    migrationSource: fixtureMigration.replace("$body$;", "$missing$;"),
    mutationContext: Object.freeze({
      unitId: document.units[0].id,
      stableCode: "DRIFT-FIXTURE",
      kind: "test-malformed-body",
    }),
  };
  const parseError = parseChangedSources(malformed);
  assert.ok(parseError instanceof Error);
  assert.equal(parseError.mutationContext, malformed.mutationContext);
  assert.equal(parseError.stableCode, "DRIFT-FIXTURE");
});

test("manifest v2 owns exact SQLC name and cardinality", () => {
  const document = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries });
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document));
  const query = manifest.units.find((unit) => unit.source === "query");

  assert.equal(manifest.schema_version, 2);
  assert.equal(query.sqlc_name, "ReadSampleContract");
  assert.equal(query.cardinality, "one");
  assert.throws(
    () => parseSqlContractDocument({
      migrationSource: fixtureMigration,
      querySource: fixtureQueries.replace(":one", ":bogus"),
    }),
    /malformed SQLC directive/i,
  );

  const supported = [
    "exec",
    "execresult",
    "execrows",
    "execlastid",
    "many",
    "one",
    "batchexec",
    "batchmany",
    "batchone",
    "copyfrom",
  ];
  const allDirectives = supported.map((cardinality, index) =>
    `-- name: Contract${index} :${cardinality}\nSELECT ${index};`).join("\n");
  assert.deepEqual(
    parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: allDirectives })
      .units.filter((unit) => unit.sourceKind === "query")
      .map((unit) => unit.cardinality),
    supported,
  );
});

test("SQLC directives require exact canonical ASCII spelling and own malformed candidates", () => {
  const canonical = parseSqlContractDocument({
    migrationSource: fixtureMigration,
    querySource: fixtureQueries,
  });
  assert.equal(canonical.units.at(-1).name, "ReadSampleContract");

  const malformedCandidates = [
    "--  name: ReadSampleContract :one",
    "-- name:  ReadSampleContract :one",
    "-- name: ReadSampleContract  :one",
    "-- name: ReadSampleContract :ONE",
    "-- name: Read-SampleContract :one",
    "-- name: ReadSampleContract:one",
    "-- name : ReadSampleContract :one",
    "-- name: ReadSampleContract :one ",
    "-- name: RëadSampleContract :one",
  ];
  for (const candidate of malformedCandidates) {
    assert.throws(
      () => parseSqlContractDocument({
        migrationSource: fixtureMigration,
        querySource: `${fixtureQueries}\n${candidate}`,
      }),
      /malformed SQLC directive/i,
      candidate,
    );
  }
});

test("SQLC directive mutations are generated and reparse through the production parser", () => {
  const document = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries });
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document));
  const directiveKinds = new Set(
    generateExecutableTokenMutations(document, manifest)
      .filter((entry) => entry.unitId === "query.ReadSampleContract")
      .map((entry) => entry.mutation.kind),
  );

  for (const kind of [
    "sqlc-directive-remove",
    "sqlc-directive-duplicate",
    "sqlc-directive-move",
    "sqlc-directive-name",
    "sqlc-directive-cardinality",
    "sqlc-directive-malformed",
  ]) {
    assert.ok(directiveKinds.has(kind), kind);
    const changed = mutateContractUnit(document, "query.ReadSampleContract", {
      kind,
      expectedCode: "DRIFT-FIXTURE",
    });
    const result = verifySqlContractManifest(parseChangedSources(changed), manifest);
    assert.equal(result.ok, false, kind);
    assert.ok(result.failures.some((failure) => failure.code === "DRIFT-FIXTURE"), kind);
  }
});

test("Goose sections and StatementBegin blocks are exact first-class structure", () => {
  const document = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries });
  assert.equal(document.structure.goose.up_count, 1);
  assert.equal(document.structure.goose.down_count, 1);
  assert.equal(document.structure.goose.statement_blocks.length, 1);
  assert.equal(document.structure.goose.statement_blocks[0].depth, 1);
  assert.equal(document.units[0].goose_block, 0);
  assert.deepEqual(document.structure.goose.annotations.map((entry) => entry.kind), [
    "Up",
    "StatementBegin",
    "StatementEnd",
    "Down",
  ]);

  assert.throws(
    () => parseSqlContractDocument({
      migrationSource: fixtureMigration.replace(
        "-- +goose StatementBegin",
        "-- +goose StatementBegin\n-- +goose StatementBegin",
      ),
      querySource: fixtureQueries,
    }),
    /nested.*StatementBegin/i,
  );
});

test("Goose owns every annotation-like comment and rejects unknown or malformed candidates", () => {
  for (const candidate of [
    "-- +goose ContractMutant",
    "-- +goose StatementBegun",
    "-- +gooseStatementBegin",
    "-- +goose up",
    "-- +goose  StatementBegin",
  ]) {
    assert.throws(
      () => parseSqlContractDocument({
        migrationSource: fixtureMigration.replace("-- +goose Up", `-- +goose Up\n${candidate}`),
        querySource: fixtureQueries,
      }),
      /malformed|unknown.*Goose|Goose annotation/i,
      candidate,
    );
  }
});

test("valid optional Goose annotations parse but drift the ordered manifest inventory", () => {
  const document = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries });
  const manifest = snapshotSqlContractManifest(document, fixtureDefinition(document));
  for (const annotation of ["NO TRANSACTION", "ENVSUB ON", "ENVSUB OFF"]) {
    const changed = parseSqlContractDocument({
      migrationSource: fixtureMigration.replace("-- +goose Up", `-- +goose Up\n-- +goose ${annotation}`),
      querySource: fixtureQueries,
    });
    assert.ok(changed.structure.goose.annotations.some((entry) => entry.kind === annotation));
    const result = verifySqlContractManifest(changed, manifest);
    assert.equal(result.ok, false, annotation);
    assert.ok(result.failures.some((failure) => failure.kind === "goose_structure"), annotation);
  }
});

test("Goose boundary mutations cover add remove move duplicate all-pairs and table wrapping", async () => {
  const { document, manifest } = await loadCurrentSqlContract();
  assert.deepEqual(
    document.structure.goose.migrations.map((migration) => ({
      statement_blocks: migration.statement_blocks.map((block) => ({
        section: block.section,
        unit_ids: block.unit_ids,
      })),
    })),
    manifest.structure.goose.migrations.map((migration) => ({
      statement_blocks: migration.statement_blocks,
    })),
  );

  const mutations = generateExecutableTokenMutations(document, manifest);
  const kinds = new Set(mutations.map((entry) => entry.mutation.kind));
  for (const kind of [
    "goose-boundary-remove",
    "goose-boundary-add",
    "goose-boundary-move",
    "goose-boundary-duplicate",
    "goose-boundary-remove-all",
    "goose-boundary-wrap-table-ddl",
  ]) assert.ok(kinds.has(kind), kind);
  for (const [migrationIndex, migration] of manifest.structure.goose.migrations.entries()) {
    for (const [boundaryIndex] of migration.statement_blocks.entries()) {
      const blockMutations = mutations.filter((entry) =>
        entry.mutation.boundaryIndex === boundaryIndex
        && document.units.find((unit) => unit.id === entry.unitId)?.migrationIndex === migrationIndex);
      for (const side of ["begin", "end"]) {
        for (const kind of ["goose-boundary-remove", "goose-boundary-duplicate", "goose-boundary-move"]) {
          assert.ok(
            blockMutations.some((entry) =>
              entry.mutation.kind === kind && entry.mutation.boundarySide === side),
            `Goose migration ${migrationIndex} block ${boundaryIndex} ${side} ${kind}`,
          );
        }
      }
      assert.ok(
        blockMutations.some((entry) => entry.mutation.kind === "goose-boundary-add"),
        `Goose migration ${migrationIndex} block ${boundaryIndex} goose-boundary-add`,
      );
    }
  }
});

test("dollar strings recurse only for function procedure AS and DO code bodies", () => {
  const ordinary = parseSqlContractDocument({
    migrationSource: `-- +goose Up\nSELECT $data$BEGIN; SELECT secret; END$data$;\n-- +goose Down\n`,
    querySource: fixtureQueries,
  }).units[0];
  assert.deepEqual(
    ordinary.tokens.filter((entry) => entry.type === "dollar_string").map((entry) => entry.content),
    ["BEGIN; SELECT secret; END"],
  );
  assert.equal(ordinary.tokens.some((entry) => entry.value?.toLowerCase() === "secret"), false);

  const codeBody = parseSqlContractDocument({ migrationSource: fixtureMigration, querySource: fixtureQueries }).units[0];
  assert.equal(codeBody.tokens.some((entry) => entry.value?.toLowerCase() === "return"), true);
  assert.equal(codeBody.tokens.some((entry) => entry.type === "dollar_string"), false);

  const bodyAndData = parseSqlContractDocument({
    migrationSource: `-- +goose Up
CREATE FUNCTION public.body_and_data() RETURNS text LANGUAGE sql
AS $code$ SELECT 'ok' $code$
SET custom.option = $data$BEGIN; SELECT secret; END$data$;
-- +goose Down
`,
    querySource: fixtureQueries,
  }).units[0];
  assert.equal(bodyAndData.tokens.filter((entry) => entry.type === "dollar_string").length, 1);
  assert.equal(bodyAndData.tokens.some((entry) => entry.value?.toLowerCase() === "secret"), false);
});

test("lexer preserves PostgreSQL prefixed literals identifiers and escape parity", () => {
  const source = String.raw`SELECT E'it\\''s', e'even\\\\', U&'d\\0061t', B'1010', b'11', X'0f', x'aa', N'national', n'lower', U&"d\\0061t";`;
  const tokens = tokenizePostgres(source).filter((entry) => entry.executable);
  const exact = tokens.filter((entry) => ["string", "quoted_identifier"].includes(entry.type));
  assert.deepEqual(exact.map((entry) => entry.value), [
    String.raw`E'it\\''s'`,
    String.raw`e'even\\\\'`,
    String.raw`U&'d\\0061t'`,
    "B'1010'",
    "b'11'",
    "X'0f'",
    "x'aa'",
    "N'national'",
    "n'lower'",
    String.raw`U&"d\\0061t"`,
  ]);
  assert.deepEqual(exact.map((entry) => entry.prefix), ["E", "e", "U&", "B", "b", "X", "x", "N", "n", "U&"]);
  assert.throws(() => tokenizePostgres(String.raw`SELECT E'odd\'`), /unterminated/i);
});

test("lexer marks PostgreSQL newline string concatenation but not same-line adjacency", () => {
  const newline = tokenizePostgres("SELECT 'a'\n  'b';").filter((entry) => entry.executable);
  const sameLine = tokenizePostgres("SELECT 'a'  'b';").filter((entry) => entry.executable);
  const newlineStrings = newline.filter((entry) => entry.type === "string");
  const sameLineStrings = sameLine.filter((entry) => entry.type === "string");

  assert.equal(newlineStrings.length, 1);
  assert.equal(newlineStrings[0].value, "'a'\n  'b'");
  assert.deepEqual(newlineStrings[0].segments, ["'a'", "'b'"]);
  assert.equal(sameLineStrings.length, 2);

  const parseConcat = (separator) => parseSqlContractDocument({
    migrationSource: `-- +goose Up\nSELECT 'a'${separator}'b';\n-- +goose Down\n`,
    querySource: fixtureQueries,
  }).units[0];
  assert.equal(
    canonicalizeContractUnit(parseConcat("\r\n    ")),
    canonicalizeContractUnit(parseConcat("\n  ")),
  );
  assert.notEqual(
    canonicalizeContractUnit(parseConcat("  ")),
    canonicalizeContractUnit(parseConcat("\n  ")),
  );
});

test("canonicalization has exactly five benign case and layout families", () => {
  const parseUnit = (expression) => parseSqlContractDocument({
    migrationSource: `-- +goose Up\nSELECT ${expression};\n-- +goose Down\n`,
    querySource: fixtureQueries,
  }).units[0];
  const baseline = parseUnit(`sample_name, "Quoted", 'Text', $data$DollarData$data$`);
  const benign = parseUnit(`SAMPLE_NAME /* comment */ , "Quoted", 'Text', $other$DollarData$other$`);
  assert.equal(canonicalizeContractUnit(benign), canonicalizeContractUnit(baseline));

  for (const drift of [
    `sample_name, "quoted", 'Text', $data$DollarData$data$`,
    `sample_name, "Quoted", 'text', $data$DollarData$data$`,
    `sample_name, "Quoted", 'Text', $data$dollardata$data$`,
  ]) assert.notEqual(canonicalizeContractUnit(parseUnit(drift)), canonicalizeContractUnit(baseline));
});

test("every applicable V2-033 unit reparses five benign transform families", async (context) => {
  const { document, manifest } = await loadCurrentSqlContract();
  const familyCounts = Object.fromEntries([
    "benign-whitespace",
    "benign-comment",
    "benign-keyword-case",
    "benign-dollar-delimiter",
    "benign-unquoted-identifier-case",
  ].map((kind) => [kind, 0]));
  for (const unit of document.units) {
    const expectedCode = manifest.units.find((entry) => entry.id === unit.id).stable_code;
    for (const kind of Object.keys(familyCounts)) {
      let changed;
      try {
        changed = mutateContractUnit(document, unit.id, { kind, expectedCode });
      } catch (error) {
        if (error.code === "SQL_CONTRACT_MUTATION_NOT_APPLICABLE") continue;
        throw error;
      }
      familyCounts[kind] += 1;
      const result = verifySqlContractManifest(parseSqlContractDocument(changed), manifest);
      assert.equal(result.ok, true, `${unit.id} ${kind}`);
    }
  }
  for (const [kind, count] of Object.entries(familyCounts)) assert.ok(count > 0, kind);
  context.diagnostic(JSON.stringify({ benign_real_parse_attempts: familyCounts }));
});

test("fixed exhaustive modulo sharding assigns every entry exactly once", () => {
  const entries = Array.from({ length: 17 }, (_, index) => ({ index }));
  const shards = Array.from(
    { length: FIXED_EXHAUSTIVE_SHARD_COUNT },
    (_, shardIndex) => selectFixedModuloShard(entries, shardIndex),
  );

  assert.deepEqual(shards.map((shard) => shard.length), [5, 4, 4, 4]);
  assert.deepEqual(
    shards.flat().map((entry) => entry.index).sort((left, right) => left - right),
    entries.map((entry) => entry.index),
  );
  for (const [shardIndex, shard] of shards.entries()) {
    assert.ok(shard.every((entry) => entry.index % FIXED_EXHAUSTIVE_SHARD_COUNT === shardIndex));
  }
});

test("tiny exhaustive deadline terminates and joins every worker", { timeout: 30_000 }, async () => {
  await assert.rejects(
    runCurrentSourceExhaustiveVerification({ watchdogMs: 1 }),
    (error) => {
      assert.equal(error.code, "SQL_CONTRACT_EXHAUSTIVE_TIMEOUT");
      assert.deepEqual(error.cleanup, {
        workers_started: 4,
        workers_joined: 4,
        active_workers_after_cleanup: 0,
      });
      return true;
    },
  );
});

function injectedWorkerFailureHarness(mode) {
  const metrics = {
    workers_started: 0,
    workers_joined: 0,
    terminated_shards: [],
  };
  class InjectedWorker extends EventEmitter {
    constructor(shardIndex) {
      super();
      this.shardIndex = shardIndex;
      this.threadId = shardIndex + 1;
      this.exited = false;
      metrics.workers_started += 1;
      if (shardIndex === 0) queueMicrotask(() => this.#induceFailure());
    }

    #exit(exitCode) {
      if (this.exited) return;
      this.exited = true;
      this.threadId = -1;
      metrics.workers_joined += 1;
      this.emit("exit", exitCode);
    }

    #induceFailure() {
      if (mode === "error-event") {
        this.emit("error", new Error("injected worker error"));
        this.#exit(1);
      } else if (mode === "malformed-message") {
        this.emit("message", { type: "not-a-result" });
        this.#exit(0);
      } else if (mode === "duplicate-message") {
        this.emit("message", { type: "success" });
        this.emit("message", { type: "success" });
        this.#exit(0);
      } else if (mode === "success-nonzero-exit") {
        this.emit("message", { type: "success" });
        this.#exit(7);
      } else if (mode === "first-failure") {
        this.emit("message", {
          type: "failure",
          shard_index: 0,
          message: "injected first worker failure",
          mutation_context: { unitId: "query.Injected", kind: "replace" },
          stable_code: "DRIFT-DB-V2-033-QUERY-SURFACE",
        });
        this.#exit(1);
      } else {
        throw new Error(`unsupported injected worker mode ${mode}`);
      }
    }

    terminate() {
      metrics.terminated_shards.push(this.shardIndex);
      this.#exit(1);
      return Promise.resolve(1);
    }
  }
  return {
    metrics,
    workerFactory: ({ workerData }) => new InjectedWorker(workerData.shardIndex),
  };
}

async function assertInjectedWorkerFailure(mode, expectedCode, inspect = () => {}) {
  const { metrics, workerFactory } = injectedWorkerFailureHarness(mode);
  const startedAt = performance.now();
  await assert.rejects(
    runCurrentSourceExhaustiveVerification({ workerFactory }),
    (error) => {
      assert.equal(error.code, expectedCode);
      assert.equal(error.details.shard_index, 0);
      assert.equal(error.watchdog_cleared, true);
      assert.deepEqual(error.cleanup, {
        workers_started: 4,
        workers_joined: 4,
        active_workers_after_cleanup: 0,
      });
      inspect(error);
      return true;
    },
  );
  assert.ok(performance.now() - startedAt < 2_000, `${mode} cancellation must be prompt`);
  assert.equal(metrics.workers_started, 4);
  assert.equal(metrics.workers_joined, 4);
  assert.deepEqual(metrics.terminated_shards.sort((left, right) => left - right), [1, 2, 3]);
}

test("injected exhaustive worker error event cancels and joins unfinished workers", async () => {
  await assertInjectedWorkerFailure("error-event", "SQL_CONTRACT_EXHAUSTIVE_WORKER", (error) => {
    assert.match(error.message, /injected worker error/);
  });
});

test("injected exhaustive worker malformed message fails closed and cleans up", async () => {
  await assertInjectedWorkerFailure("malformed-message", "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT");
});

test("injected exhaustive worker duplicate result fails closed and cleans up", async () => {
  await assertInjectedWorkerFailure("duplicate-message", "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT");
});

test("injected exhaustive worker success followed by nonzero exit fails closed", async () => {
  await assertInjectedWorkerFailure("success-nonzero-exit", "SQL_CONTRACT_EXHAUSTIVE_WORKER_EXIT", (error) => {
    assert.equal(error.details.exit_code, 7);
  });
});

test("injected exhaustive worker first failure preserves context and cancels peers", async () => {
  await assertInjectedWorkerFailure("first-failure", "SQL_CONTRACT_EXHAUSTIVE_WORKER", (error) => {
    assert.deepEqual(error.details.mutation_context, {
      unitId: "query.Injected",
      kind: "replace",
    });
    assert.equal(error.details.stable_code, "DRIFT-DB-V2-033-QUERY-SURFACE");
  });
});

test("structured exhaustive shard results fail closed on incomplete coverage", () => {
  const inventory = {
    manifest_units: 1,
    executable_tokens: 1,
    goose_statement_blocks: 1,
    goose_annotations: 4,
    source_changing_mutations: 4,
  };
  const result = {
    type: "success",
    shard_index: 0,
    shard_count: 4,
    inventory,
    shard_total: 1,
    real_parse_attempts: 0,
    owning_code_failures: 1,
    synthetic_document_attempts: 0,
    mutation_family_totals: { replace: 1 },
    stable_code_totals: { "DRIFT-TEST": 1 },
    goose_coverage: { statement_blocks: 1, annotations: 4 },
  };

  assert.throws(
    () => validateCurrentShardResult(result, {
      shardIndex: 0,
      inventory,
      expectedShardTotal: 1,
    }),
    (error) => error.code === "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT",
  );
});

test("locked current inventory rejects Goose block drift", async () => {
  const { inventory } = await loadCurrentSqlContract();
  assert.equal(inventory.goose_statement_blocks, 22);
  assert.doesNotThrow(() => validateLockedCurrentInventory(inventory));
  assert.throws(
    () => validateLockedCurrentInventory({
      ...inventory,
      goose_statement_blocks: 23,
    }),
    (error) => error.code === "SQL_CONTRACT_EXHAUSTIVE_INVENTORY",
  );
});

test("current V2-033 manifest inventory and exhaustive reparsing", { timeout: 240_000 }, async (context) => {
  const result = await runCurrentSourceExhaustiveVerification();
  context.diagnostic(JSON.stringify(result));

  assert.deepEqual(result.inventory, {
    manifest_units: 135,
    executable_tokens: 12712,
    goose_statement_blocks: 22,
    goose_annotations: 50,
    source_changing_mutations: 51664,
  });
  assert.equal(result.manifest_inventory.goose_statement_blocks, result.inventory.goose_statement_blocks);
  assert.deepEqual(result.shard_totals, [12916, 12916, 12916, 12916]);
  assert.equal(result.real_parse_attempts, 51664);
  assert.equal(result.owning_code_failures, 51664);
  assert.equal(result.synthetic_document_attempts, 0);
  assert.equal(Object.values(result.mutation_family_totals).reduce((sum, count) => sum + count, 0), 51664);
  assert.equal(Object.values(result.stable_code_totals).reduce((sum, count) => sum + count, 0), 51664);
  assert.ok(result.elapsed_ms < 240_000);
  assert.deepEqual(result.cleanup, {
    workers_started: 4,
    workers_joined: 4,
    active_workers_after_cleanup: 0,
  });
});
