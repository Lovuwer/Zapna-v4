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
  const [migrationSource, querySource, manifestText] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v2.json", "utf8"),
  ]);
  const document = parseSqlContractDocument({ migrationSource, querySource });
  const manifest = JSON.parse(manifestText);
  assert.equal(document.structure.goose.statement_blocks.length, 9);

  const kinds = new Set(generateExecutableTokenMutations(document, manifest).map((entry) => entry.mutation.kind));
  for (const kind of [
    "goose-boundary-remove",
    "goose-boundary-add",
    "goose-boundary-move",
    "goose-boundary-duplicate",
    "goose-boundary-remove-all",
    "goose-boundary-wrap-table-ddl",
  ]) assert.ok(kinds.has(kind), kind);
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
  const [migrationSource, querySource, manifestText] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v2.json", "utf8"),
  ]);
  const document = parseSqlContractDocument({ migrationSource, querySource });
  const manifest = JSON.parse(manifestText);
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

test("the V2-033 manifest reparses every generated source mutation", { timeout: 240_000 }, async (context) => {
  const [migrationSource, querySource, manifestText] = await Promise.all([
    readFile("services/core/migrations/202607110033_v2_033_import_parser.sql", "utf8"),
    readFile("services/core/internal/db/queries/v2_033_import_parser.sql", "utf8"),
    readFile("scripts/repo/contracts/v2-033-db-contract.v2.json", "utf8"),
  ]);
  const document = parseSqlContractDocument({ migrationSource, querySource });
  const manifest = JSON.parse(manifestText);
  assert.equal(verifySqlContractManifest(document, manifest).ok, true);

  const mutations = generateExecutableTokenMutations(document, manifest);
  let realParseAttempts = 0;
  let syntheticDocumentAttempts = 0;
  for (const entry of mutations) {
    const changed = mutateContractUnit(document, entry.unitId, entry.mutation);
    syntheticDocumentAttempts += Number(Object.hasOwn(changed, "document"));
    const reparsed = parseChangedSources(changed);
    realParseAttempts += 1;
    const result = verifySqlContractManifest(reparsed, manifest);
    assert.equal(result.ok, false, `${entry.unitId} ${entry.mutation.kind}`);
    assert.ok(
      result.failures.some((failure) => failure.code === entry.expectedCode),
      `${entry.unitId} ${entry.mutation.kind} must fail ${entry.expectedCode}`,
    );
  }
  context.diagnostic(JSON.stringify({
    all_source_changing_mutations: mutations.length,
    real_parse_attempts: realParseAttempts,
    synthetic_document_attempts: syntheticDocumentAttempts,
  }));
  assert.equal(realParseAttempts, mutations.length);
  assert.equal(syntheticDocumentAttempts, 0);
});
