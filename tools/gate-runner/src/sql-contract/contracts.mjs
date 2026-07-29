import { createHash } from "node:crypto";
import { isSqlcCardinality } from "./sqlc.mjs";

function executableTokens(unit) {
  if (!unit || !Array.isArray(unit.tokens)) throw new TypeError("contract unit must contain tokens");
  return unit.tokens.filter((token) => token.executable);
}

export function canonicalizeContractUnit(unit) {
  return JSON.stringify(executableTokens(unit).map((token) => {
    if (token.type === "keyword" || token.type === "identifier") {
      return [token.type, token.value.toLowerCase()];
    }
    if (token.type === "string" && Array.isArray(token.segments)) {
      return ["string_concatenation", token.segments];
    }
    if (token.type === "dollar_string") return [token.type, token.content];
    return [token.type, token.value];
  }));
}

function unitSnapshot(unit, stableCode) {
  const canonical = canonicalizeContractUnit(unit);
  const snapshot = {
    id: unit.id,
    source: unit.sourceKind,
    stable_code: stableCode,
    token_count: executableTokens(unit).length,
    sha256: createHash("sha256").update(canonical).digest("hex"),
  };
  if (unit.sourceKind === "query") {
    snapshot.sqlc_name = unit.name;
    snapshot.cardinality = unit.cardinality;
  } else if (Number.isInteger(unit.migrationIndex)) {
    snapshot.migration_index = unit.migrationIndex;
  }
  return snapshot;
}

function gooseStructureSnapshot(goose) {
  return {
    up_count: goose.up_count,
    down_count: goose.down_count,
    annotations: goose.annotations.map((annotation) => annotation.kind),
    statement_blocks: goose.statement_blocks.map((block) => ({
      section: block.section,
      unit_ids: [...block.unit_ids],
    })),
  };
}

function structureSnapshot(document) {
  const goose = document.structure?.goose;
  const sqlc = document.structure?.sqlc;
  if (!goose || !sqlc) throw new TypeError("parsed SQL contract structure is required");
  return {
    goose: Array.isArray(goose.migrations)
      ? { migrations: goose.migrations.map(gooseStructureSnapshot) }
      : gooseStructureSnapshot(goose),
    sqlc: {
      directives: sqlc.directives.map((directive) => ({
        unit_id: directive.unit_id,
        name: directive.name,
        cardinality: directive.cardinality,
      })),
    },
  };
}

function validateManifest(manifest) {
  if (!manifest || typeof manifest !== "object" || Array.isArray(manifest)) {
    throw new TypeError("SQL contract manifest must be an object");
  }
  if (manifest.schema_version !== 2) throw new TypeError("unsupported SQL contract manifest schema_version");
  if (typeof manifest.contract_id !== "string" || manifest.contract_id === "") {
    throw new TypeError("SQL contract manifest contract_id is required");
  }
  const singleMigration = typeof manifest.sources?.migration === "string";
  const orderedMigrations = Array.isArray(manifest.sources?.migrations)
    && manifest.sources.migrations.length > 0
    && manifest.sources.migrations.every((source) => typeof source === "string" && source !== "");
  if (!manifest.sources || singleMigration === orderedMigrations
    || typeof manifest.sources.query !== "string") {
    throw new TypeError("SQL contract manifest sources are required");
  }
  if (!Array.isArray(manifest.units) || manifest.units.length === 0) {
    throw new TypeError("SQL contract manifest units are required");
  }
  if (!manifest.structure || !manifest.structure.goose || !manifest.structure.sqlc) {
    throw new TypeError("SQL contract manifest structure is required");
  }
  const goose = manifest.structure.goose;
  const gooseMigrations = orderedMigrations ? goose.migrations : [goose];
  if (!Array.isArray(gooseMigrations)
    || gooseMigrations.length !== (orderedMigrations ? manifest.sources.migrations.length : 1)
    || gooseMigrations.some((migration) =>
      migration?.up_count !== 1 || migration?.down_count !== 1
      || !Array.isArray(migration.annotations) || !Array.isArray(migration.statement_blocks))) {
    throw new TypeError("invalid Goose structure in SQL contract manifest");
  }
  if (!Array.isArray(manifest.structure.sqlc.directives)) {
    throw new TypeError("invalid SQLC structure in SQL contract manifest");
  }
  const ids = new Set();
  for (const unit of manifest.units) {
    if (!unit || typeof unit.id !== "string" || ids.has(unit.id)) {
      throw new TypeError(`invalid or duplicate manifest unit ${unit?.id ?? ""}`);
    }
    ids.add(unit.id);
    if (!["migration", "query"].includes(unit.source)) throw new TypeError(`invalid source for ${unit.id}`);
    if (!/^DRIFT-[A-Z0-9-]+$/.test(unit.stable_code)) throw new TypeError(`invalid stable code for ${unit.id}`);
    if (!Number.isInteger(unit.token_count) || unit.token_count < 1) throw new TypeError(`invalid token count for ${unit.id}`);
    if (!/^[0-9a-f]{64}$/.test(unit.sha256)) throw new TypeError(`invalid SHA-256 for ${unit.id}`);
    if (unit.source === "query") {
      if (unit.sqlc_name !== unit.id.slice("query.".length)) {
        throw new TypeError(`invalid SQLC name for ${unit.id}`);
      }
      if (!isSqlcCardinality(unit.cardinality)) {
        throw new TypeError(`invalid SQLC cardinality for ${unit.id}`);
      }
      if (Object.hasOwn(unit, "migration_index")) {
        throw new TypeError(`query unit ${unit.id} must not declare migration ownership`);
      }
    } else if (Object.hasOwn(unit, "sqlc_name") || Object.hasOwn(unit, "cardinality")) {
      throw new TypeError(`migration unit ${unit.id} must not declare SQLC metadata`);
    } else if (!Number.isInteger(unit.migration_index)
      || unit.migration_index < 0
      || unit.migration_index >= gooseMigrations.length) {
      throw new TypeError(`invalid migration ownership for ${unit.id}`);
    }
  }
  const queryUnits = manifest.units.filter((unit) => unit.source === "query");
  const directives = manifest.structure.sqlc.directives;
  if (directives.length !== queryUnits.length || directives.some((directive, index) =>
    directive.unit_id !== queryUnits[index].id
    || directive.name !== queryUnits[index].sqlc_name
    || directive.cardinality !== queryUnits[index].cardinality)) {
    throw new TypeError("manifest SQLC directive inventory does not match query units");
  }
  const migrationIds = new Set(manifest.units.filter((unit) => unit.source === "migration").map((unit) => unit.id));
  for (const [migrationIndex, migration] of gooseMigrations.entries()) {
    for (const block of migration.statement_blocks) {
      if (!["up", "down"].includes(block.section)
        || !Array.isArray(block.unit_ids)
        || (block.section === "up" && block.unit_ids.length === 0)
        || (block.section === "down" && block.unit_ids.length !== 0)
        || block.unit_ids.some((id) => !migrationIds.has(id)
          || manifest.units.find((unit) => unit.id === id)?.migration_index !== migrationIndex)) {
        throw new TypeError("invalid Goose StatementBegin ownership in SQL contract manifest");
      }
    }
  }
}

function verificationResult(manifest, failures) {
  const codes = [...new Set(manifest.units.map((unit) => unit.stable_code))];
  return {
    ok: failures.length === 0,
    failures,
    checks: codes.map((code) => ({
      code,
      ok: !failures.some((failure) => failure.code === code),
      failures: failures.filter((failure) => failure.code === code),
      unitIds: manifest.units.filter((unit) => unit.stable_code === code).map((unit) => unit.id),
    })),
  };
}

export function snapshotSqlContractManifest(document, definition) {
  if (!document || !Array.isArray(document.units)) throw new TypeError("parsed SQL contract document is required");
  const stableCodes = definition?.stable_codes;
  if (!stableCodes || typeof stableCodes !== "object") throw new TypeError("stable_codes are required");
  const manifest = {
    schema_version: definition.schema_version,
    contract_id: definition.contract_id,
    sources: {
      ...(Array.isArray(definition.sources?.migrations)
        ? { migrations: [...definition.sources.migrations] }
        : { migration: definition.sources?.migration }),
      query: definition.sources?.query,
    },
    structure: structureSnapshot(document),
    units: document.units.map((unit) => {
      const stableCode = stableCodes[unit.id];
      if (typeof stableCode !== "string") throw new TypeError(`stable code missing for ${unit.id}`);
      return unitSnapshot(unit, stableCode);
    }),
  };
  validateManifest(manifest);
  return manifest;
}

export function verifySqlContractManifest(document, manifest) {
  validateManifest(manifest);
  if (document instanceof Error) {
    const knownCodes = new Set(manifest.units.map((unit) => unit.stable_code));
    const attributedCode = document.mutationContext?.stableCode;
    const codes = knownCodes.has(attributedCode) ? [attributedCode] : [...knownCodes];
    return verificationResult(manifest, codes.map((code) => ({
      code,
      unitId: document.mutationContext?.unitId ?? null,
      kind: "parse_error",
      message: document.message,
    })));
  }
  if (!document || !Array.isArray(document.units)) throw new TypeError("parsed SQL contract document is required");
  const failures = [];
  const actualStructure = structureSnapshot(document);
  if (JSON.stringify(actualStructure.goose) !== JSON.stringify(manifest.structure.goose)) {
    failures.push({
      code: document.mutationContext?.stableCode ?? manifest.units.find((unit) => unit.source === "migration").stable_code,
      unitId: document.mutationContext?.unitId ?? null,
      kind: "goose_structure",
      message: "Goose section or StatementBegin ownership drift",
    });
  }
  if (JSON.stringify(actualStructure.sqlc) !== JSON.stringify(manifest.structure.sqlc)) {
    failures.push({
      code: document.mutationContext?.stableCode ?? manifest.units.find((unit) => unit.source === "query").stable_code,
      unitId: document.mutationContext?.unitId ?? null,
      kind: "sqlc_structure",
      message: "SQLC directive name, cardinality, ownership, or order drift",
    });
  }
  const expectedById = new Map(manifest.units.map((unit, index) => [unit.id, { ...unit, index }]));
  for (const [index, actual] of document.units.entries()) {
    const expectedIdentity = expectedById.get(actual.id);
    if (expectedIdentity && expectedIdentity.index !== index) {
      failures.push({
        code: expectedIdentity.stable_code,
        unitId: actual.id,
        kind: "reordered_unit",
        message: `${actual.id} moved from index ${expectedIdentity.index} to ${index}`,
      });
      continue;
    }
    if (expectedIdentity) continue;
    const actualSnapshot = unitSnapshot(actual, "");
    const duplicateOf = manifest.units.find((unit) =>
      unit.source === actual.sourceKind
      && (unit.source !== "migration"
        || unit.migration_index === actualSnapshot.migration_index)
      && unit.token_count === actualSnapshot.token_count
      && unit.sha256 === actualSnapshot.sha256);
    if (duplicateOf) {
      failures.push({
        code: duplicateOf.stable_code,
        unitId: duplicateOf.id,
        kind: "duplicate_unit",
        message: `unexpected duplicate of ${duplicateOf.id} at index ${index}`,
      });
    }
  }
  const maximum = Math.max(document.units.length, manifest.units.length);
  for (let index = 0; index < maximum; index += 1) {
    const expected = manifest.units[index];
    const actual = document.units[index];
    const owner = expected ?? manifest.units.at(-1);
    if (!expected) {
      failures.push({
        code: owner.stable_code,
        unitId: actual.id,
        kind: "extra_unit",
        message: `unexpected unit ${actual.id} at index ${index}`,
      });
      continue;
    }
    if (!actual) {
      failures.push({
        code: expected.stable_code,
        unitId: expected.id,
        kind: "missing_unit",
        message: `missing unit ${expected.id} at index ${index}`,
      });
      continue;
    }
    if (actual.id !== expected.id || actual.sourceKind !== expected.source) {
      failures.push({
        code: expected.stable_code,
        unitId: expected.id,
        kind: "unit_order",
        message: `expected ${expected.id}, found ${actual.id} at index ${index}`,
      });
      continue;
    }
    const snapshot = unitSnapshot(actual, expected.stable_code);
    if (snapshot.token_count !== expected.token_count) {
      failures.push({
        code: expected.stable_code,
        unitId: expected.id,
        kind: "token_count",
        message: `${expected.id} token count ${snapshot.token_count}, expected ${expected.token_count}`,
      });
    }
    if (snapshot.sha256 !== expected.sha256) {
      failures.push({
        code: expected.stable_code,
        unitId: expected.id,
        kind: "fingerprint",
        message: `${expected.id} fingerprint drift`,
      });
    }
    if (expected.source === "query"
      && (snapshot.sqlc_name !== expected.sqlc_name || snapshot.cardinality !== expected.cardinality)) {
      failures.push({
        code: expected.stable_code,
        unitId: expected.id,
        kind: "sqlc_directive",
        message: `${expected.id} SQLC name or cardinality drift`,
      });
    }
  }
  return verificationResult(manifest, failures);
}
