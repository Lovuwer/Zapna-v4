import { createHash } from "node:crypto";

function executableTokens(unit) {
  if (!unit || !Array.isArray(unit.tokens)) throw new TypeError("contract unit must contain tokens");
  return unit.tokens.filter((token) => token.executable);
}

export function canonicalizeContractUnit(unit) {
  return JSON.stringify(executableTokens(unit).map((token) => {
    if (token.type === "keyword" || token.type === "identifier") {
      return [token.type, token.value.toLowerCase()];
    }
    if (token.type === "dollar_string") return [token.type, token.content];
    return [token.type, token.value];
  }));
}

function unitSnapshot(unit, stableCode) {
  const canonical = canonicalizeContractUnit(unit);
  return {
    id: unit.id,
    source: unit.sourceKind,
    stable_code: stableCode,
    token_count: executableTokens(unit).length,
    sha256: createHash("sha256").update(canonical).digest("hex"),
  };
}

function validateManifest(manifest) {
  if (!manifest || typeof manifest !== "object" || Array.isArray(manifest)) {
    throw new TypeError("SQL contract manifest must be an object");
  }
  if (manifest.schema_version !== 1) throw new TypeError("unsupported SQL contract manifest schema_version");
  if (typeof manifest.contract_id !== "string" || manifest.contract_id === "") {
    throw new TypeError("SQL contract manifest contract_id is required");
  }
  if (!manifest.sources || typeof manifest.sources.migration !== "string" || typeof manifest.sources.query !== "string") {
    throw new TypeError("SQL contract manifest sources are required");
  }
  if (!Array.isArray(manifest.units) || manifest.units.length === 0) {
    throw new TypeError("SQL contract manifest units are required");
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
      migration: definition.sources?.migration,
      query: definition.sources?.query,
    },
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
  }
  return verificationResult(manifest, failures);
}
