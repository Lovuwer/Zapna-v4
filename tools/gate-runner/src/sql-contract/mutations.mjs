import { mutateSqlcDirective } from "./sqlc.mjs";
import { tokenizePostgres } from "./lexer.mjs";

function findUnit(document, unitId) {
  const unit = document.units.find((candidate) => candidate.id === unitId);
  if (!unit) throw new RangeError(`unknown SQL contract unit ${unitId}`);
  return unit;
}

function tokenReplacement(token) {
  switch (token.type) {
    case "string":
      return "'contract_mutant'";
    case "quoted_identifier":
      return '"contract_mutant"';
    case "number":
      return token.value === "999999999" ? "888888888" : "999999999";
    case "parameter":
      return token.value === "@contract_mutant" ? "@contract_mutant_2" : "@contract_mutant";
    case "dollar_string":
      return "$contract_mutant$contract_mutant$contract_mutant$";
    case "operator":
      return token.value === "+" ? "-" : "+";
    case "punctuation":
      return token.value === "(" ? ")" : "(";
    default:
      return token.value.toLowerCase() === "contract_mutant" ? "contract_mutant_2" : "contract_mutant";
  }
}

function replaceRange(source, start, end, replacement) {
  return source.slice(0, start) + replacement + source.slice(end);
}

function sourceFor(document, unit) {
  if (unit.sourceKind === "query") return document.querySource;
  return Array.isArray(document.migrationSources)
    ? document.migrationSources[unit.migrationIndex]
    : document.migrationSource;
}

function adjacentUnit(document, unit) {
  const peers = document.units.filter((candidate) =>
    candidate.sourceKind === unit.sourceKind
    && (unit.sourceKind !== "migration" || candidate.migrationIndex === unit.migrationIndex));
  const index = peers.findIndex((candidate) => candidate.id === unit.id);
  return peers[index + 1] ?? peers[index - 1];
}

function adjacentTokenIndex(tokens, tokenIndex) {
  for (const candidate of [tokenIndex + 1, tokenIndex - 1]) {
    if (candidate >= 0 && candidate < tokens.length && tokens[candidate].value !== tokens[tokenIndex].value) {
      return candidate;
    }
  }
  return -1;
}

function changedSources(document, unit, changedSource, mutation) {
  const migrationSources = Array.isArray(document.migrationSources)
    ? document.migrationSources.map((source, index) =>
      unit.sourceKind === "migration" && index === unit.migrationIndex ? changedSource : source)
    : null;
  const result = {
    ...(migrationSources
      ? { migrationSources }
      : { migrationSource: unit.sourceKind === "migration" ? changedSource : document.migrationSource }),
    querySource: unit.sourceKind === "query" ? changedSource : document.querySource,
    mutationContext: Object.freeze({
      unitId: unit.id,
      stableCode: mutation.expectedCode,
      kind: mutation.kind,
      ...(Number.isInteger(mutation.tokenIndex) ? { tokenIndex: mutation.tokenIndex } : {}),
      ...(Number.isInteger(mutation.boundaryIndex) ? { boundaryIndex: mutation.boundaryIndex } : {}),
      ...(typeof mutation.boundarySide === "string" ? { boundarySide: mutation.boundarySide } : {}),
      ...(Number.isInteger(mutation.sourceIndex) ? { sourceIndex: mutation.sourceIndex } : {}),
    }),
  };
  const migrationsChanged = migrationSources
    ? migrationSources.some((source, index) => source !== document.migrationSources[index])
    : result.migrationSource !== document.migrationSource;
  if (!migrationsChanged && result.querySource === document.querySource) {
    throw new Error("SQL contract mutation did not change source");
  }
  return result;
}

function reorderedMigrationSources(document, unit, mutation) {
  if (!Array.isArray(document.migrationSources) || document.migrationSources.length < 2) {
    return notApplicable(mutation.kind, unit.id);
  }
  const sourceIndex = mutation.sourceIndex;
  if (!Number.isInteger(sourceIndex) || sourceIndex < 1 || sourceIndex >= document.migrationSources.length) {
    throw new RangeError(`invalid migration source index ${sourceIndex}`);
  }
  const migrationSources = [...document.migrationSources];
  [migrationSources[sourceIndex - 1], migrationSources[sourceIndex]] = [
    migrationSources[sourceIndex],
    migrationSources[sourceIndex - 1],
  ];
  return {
    migrationSources,
    querySource: document.querySource,
    mutationContext: Object.freeze({
      unitId: unit.id,
      stableCode: mutation.expectedCode,
      kind: mutation.kind,
      sourceIndex,
    }),
  };
}

function notApplicable(kind, unitId) {
  const error = new RangeError(`${kind} is not applicable to ${unitId}`);
  error.code = "SQL_CONTRACT_MUTATION_NOT_APPLICABLE";
  throw error;
}

function toggleCase(value) {
  return value === value.toUpperCase() ? value.toLowerCase() : value.toUpperCase();
}

function mutateBenignSource(document, unit, mutation) {
  const source = sourceFor(document, unit);
  const tokens = unit.tokens.filter((entry) => entry.executable);
  if (mutation.kind === "benign-whitespace") {
    return replaceRange(source, tokens[0].start, tokens[0].start, "\n  ");
  }
  if (mutation.kind === "benign-comment") {
    return replaceRange(source, tokens[0].start, tokens[0].start, "/* benign contract comment */ ");
  }
  if (mutation.kind === "benign-keyword-case" || mutation.kind === "benign-unquoted-identifier-case") {
    const type = mutation.kind === "benign-keyword-case" ? "keyword" : "identifier";
    const target = tokens.find((entry) => entry.type === type);
    if (!target) return notApplicable(mutation.kind, unit.id);
    return replaceRange(source, target.start, target.end, toggleCase(target.value));
  }
  if (mutation.kind === "benign-dollar-delimiter") {
    const dollar = tokenizePostgres(source).find((entry) =>
      entry.type === "dollar_string"
      && entry.start >= unit.ownershipStart
      && entry.end <= unit.ownershipEnd);
    if (!dollar) return notApplicable(mutation.kind, unit.id);
    const candidates = ["$benign_contract$", "$benign_contract_alt$"];
    const delimiter = candidates.find((candidate) => candidate !== dollar.delimiter && !dollar.content.includes(candidate));
    if (!delimiter) return notApplicable(mutation.kind, unit.id);
    const closingChanged = replaceRange(
      source,
      dollar.end - dollar.delimiter.length,
      dollar.end,
      delimiter,
    );
    return replaceRange(closingChanged, dollar.start, dollar.start + dollar.delimiter.length, delimiter);
  }
  throw new TypeError(`unsupported benign SQL contract mutation ${mutation.kind}`);
}

function mutateDirective(document, unit, mutation) {
  if (unit.sourceKind !== "query" || !unit.directive) {
    throw new TypeError(`${mutation.kind} requires a SQLC query unit`);
  }
  const source = document.querySource;
  const directive = source.slice(unit.directive.start, unit.directive.end);
  switch (mutation.kind) {
    case "sqlc-directive-remove":
      return replaceRange(source, unit.directive.start, unit.directive.end, "");
    case "sqlc-directive-duplicate":
      return replaceRange(source, unit.directive.start, unit.directive.start, `${directive}\n`);
    case "sqlc-directive-move": {
      const removed = replaceRange(source, unit.directive.start, unit.directive.end, "");
      const adjustedEnd = unit.ownershipEnd - directive.length;
      return replaceRange(removed, adjustedEnd, adjustedEnd, `\n${directive}`);
    }
    case "sqlc-directive-name":
    case "sqlc-directive-cardinality":
    case "sqlc-directive-malformed":
      return replaceRange(
        source,
        unit.directive.start,
        unit.directive.end,
        mutateSqlcDirective(directive, mutation.kind),
      );
    default:
      throw new TypeError(`unsupported SQLC directive mutation ${mutation.kind}`);
  }
}

function boundarySpan(block, side) {
  if (side === "begin") return [block.begin_start, block.begin_end];
  if (side === "end") return [block.end_start, block.end_end];
  throw new TypeError(`invalid Goose boundary side ${side}`);
}

function mutateGooseBoundary(document, unit, mutation) {
  if (unit.sourceKind !== "migration") throw new TypeError(`${mutation.kind} requires a migration unit`);
  const source = sourceFor(document, unit);
  const goose = Array.isArray(document.structure.goose.migrations)
    ? document.structure.goose.migrations[unit.migrationIndex]
    : document.structure.goose;
  const blocks = goose.statement_blocks;
  if (mutation.kind === "goose-boundary-remove-all") {
    const ranges = blocks.flatMap((block) => [
      [block.begin_start, block.begin_end],
      [block.end_start, block.end_end],
    ]).sort((left, right) => right[0] - left[0]);
    return ranges.reduce((changed, [start, end]) => replaceRange(changed, start, end, ""), source);
  }
  if (mutation.kind === "goose-boundary-wrap-table-ddl") {
    return replaceRange(
      replaceRange(source, unit.ownershipEnd, unit.ownershipEnd, "\n-- +goose StatementEnd"),
      unit.ownershipStart,
      unit.ownershipStart,
      "-- +goose StatementBegin\n",
    );
  }
  const block = blocks[mutation.boundaryIndex];
  if (!block) throw new RangeError(`unknown Goose boundary block ${mutation.boundaryIndex}`);
  const [start, end] = boundarySpan(block, mutation.boundarySide ?? "begin");
  const boundary = source.slice(start, end);
  switch (mutation.kind) {
    case "goose-boundary-remove":
      return replaceRange(source, start, end, "");
    case "goose-boundary-duplicate":
      return replaceRange(source, start, start, `${boundary}\n`);
    case "goose-boundary-add":
      return replaceRange(source, block.content_start, block.content_start, "\n-- +goose StatementBegin");
    case "goose-boundary-move": {
      const removed = replaceRange(source, start, end, "");
      const destination = mutation.boundarySide === "end"
        ? block.content_start - boundary.length
        : block.content_end - boundary.length;
      return replaceRange(removed, destination, destination, `\n${boundary}`);
    }
    default:
      throw new TypeError(`unsupported Goose boundary mutation ${mutation.kind}`);
  }
}

export function mutateContractUnit(document, unitId, mutation) {
  const unit = findUnit(document, unitId);
  if (mutation.kind === "migration-source-reorder") {
    return reorderedMigrationSources(document, unit, mutation);
  }
  const source = sourceFor(document, unit);
  const tokens = unit.tokens.filter((token) => token.executable);
  let changed;

  if (mutation.kind.startsWith("benign-")) {
    changed = mutateBenignSource(document, unit, mutation);
  } else if (mutation.kind.startsWith("sqlc-directive-")) {
    changed = mutateDirective(document, unit, mutation);
  } else if (mutation.kind.startsWith("goose-boundary-")) {
    changed = mutateGooseBoundary(document, unit, mutation);
  } else if (["insert", "delete", "replace", "adjacent-swap"].includes(mutation.kind)) {
    const tokenIndex = mutation.tokenIndex;
    if (!Number.isInteger(tokenIndex) || tokenIndex < 0 || tokenIndex >= tokens.length) {
      throw new RangeError(`invalid token index for ${unitId}`);
    }
    const target = tokens[tokenIndex];
    if (mutation.kind === "insert") {
      changed = replaceRange(source, target.start, target.start, " contract_mutant ");
    } else if (mutation.kind === "delete") {
      changed = replaceRange(source, target.start, target.end, " ");
    } else if (mutation.kind === "replace") {
      changed = replaceRange(source, target.start, target.end, tokenReplacement(target));
    } else {
      const neighborIndex = adjacentTokenIndex(tokens, tokenIndex);
      if (neighborIndex < 0) throw new Error(`${unitId} has no adjacent executable token`);
      const first = tokens[Math.min(tokenIndex, neighborIndex)];
      const second = tokens[Math.max(tokenIndex, neighborIndex)];
      const between = source.slice(first.end, second.start);
      changed = replaceRange(
        source,
        first.start,
        second.end,
        source.slice(second.start, second.end) + between + source.slice(first.start, first.end),
      );
    }
  } else if (mutation.kind === "unit-omit") {
    changed = replaceRange(source, unit.ownershipStart, unit.ownershipEnd, "");
  } else if (mutation.kind === "unit-duplicate") {
    let duplicate = source.slice(unit.ownershipStart, unit.ownershipEnd);
    if (unit.sourceKind === "query") {
      duplicate = duplicate.replace(
        /(--\s*name:\s*)([A-Za-z_][A-Za-z0-9_]*)/i,
        (_, prefix, name) => `${prefix}${name}ContractDuplicate`,
      );
    }
    changed = replaceRange(source, unit.ownershipEnd, unit.ownershipEnd, `\n${duplicate}`);
  } else if (mutation.kind === "unit-add") {
    const extra = unit.sourceKind === "migration"
      ? "\nSELECT contract_mutant;\n"
      : "\n-- name: ContractMutationExtra :one\nSELECT contract_mutant;\n";
    changed = replaceRange(source, unit.ownershipStart, unit.ownershipStart, extra);
  } else if (mutation.kind === "unit-reorder") {
    const neighbor = adjacentUnit(document, unit);
    if (!neighbor) throw new Error(`${unitId} has no adjacent contract unit`);
    const first = unit.ownershipStart < neighbor.ownershipStart ? unit : neighbor;
    const second = first === unit ? neighbor : unit;
    const between = source.slice(first.ownershipEnd, second.ownershipStart);
    changed = replaceRange(
      source,
      first.ownershipStart,
      second.ownershipEnd,
      source.slice(second.ownershipStart, second.ownershipEnd)
        + between
        + source.slice(first.ownershipStart, first.ownershipEnd),
    );
  } else {
    throw new TypeError(`unsupported SQL contract mutation ${mutation.kind}`);
  }
  return changedSources(document, unit, changed, mutation);
}

function mutationEntry(unit, expected, mutation) {
  return {
    unitId: unit.id,
    expectedCode: expected.stable_code,
    mutation: { ...mutation, expectedCode: expected.stable_code },
  };
}

export function generateExecutableTokenMutations(document, manifest) {
  const manifestById = new Map(manifest.units.map((unit, index) => [unit.id, { ...unit, index }]));
  const mutations = [];
  for (const unit of document.units) {
    const expected = manifestById.get(unit.id);
    if (!expected) throw new Error(`manifest does not own ${unit.id}`);
    const tokens = unit.tokens.filter((token) => token.executable);
    for (let tokenIndex = 0; tokenIndex < tokens.length; tokenIndex += 1) {
      const tokenKinds = ["insert", "delete", "replace"];
      if (adjacentTokenIndex(tokens, tokenIndex) >= 0) tokenKinds.push("adjacent-swap");
      for (const kind of tokenKinds) {
        mutations.push(mutationEntry(unit, expected, { kind, tokenIndex }));
      }
    }
    const unitKinds = ["unit-add", "unit-omit", "unit-duplicate"];
    if (adjacentUnit(document, unit)) unitKinds.push("unit-reorder");
    for (const kind of unitKinds) mutations.push(mutationEntry(unit, expected, { kind }));

    if (unit.sourceKind === "query") {
      for (const kind of [
        "sqlc-directive-remove",
        "sqlc-directive-duplicate",
        "sqlc-directive-move",
        "sqlc-directive-name",
        "sqlc-directive-cardinality",
        "sqlc-directive-malformed",
      ]) mutations.push(mutationEntry(unit, expected, { kind }));
    }
  }

  const gooseMigrations = Array.isArray(document.structure.goose.migrations)
    ? document.structure.goose.migrations
    : [document.structure.goose];
  for (const migration of gooseMigrations) {
    const blocks = migration.statement_blocks;
    for (const block of blocks) {
      const unit = block.unit_ids.length > 0
        ? findUnit(document, block.unit_ids[0])
        : document.units.findLast((candidate) =>
          candidate.sourceKind === "migration"
          && candidate.migrationIndex === migration.migration_index);
      if (!unit) throw new Error(`Goose block ${block.index} has no migration owner`);
      const expected = manifestById.get(unit.id);
      for (const side of ["begin", "end"]) {
        for (const kind of ["goose-boundary-remove", "goose-boundary-duplicate", "goose-boundary-move"]) {
          mutations.push(mutationEntry(unit, expected, {
            kind,
            boundaryIndex: block.index,
            boundarySide: side,
          }));
        }
      }
      mutations.push(mutationEntry(unit, expected, {
        kind: "goose-boundary-add",
        boundaryIndex: block.index,
        boundarySide: "begin",
      }));
    }
    if (blocks.length > 0) {
      const unit = document.units.find((candidate) =>
        candidate.sourceKind === "migration"
        && candidate.migrationIndex === migration.migration_index);
      if (!unit) throw new Error("Goose migration has no contract unit");
      const expected = manifestById.get(unit.id);
      mutations.push(mutationEntry(unit, expected, { kind: "goose-boundary-remove-all" }));
    }
    const table = document.units.find((unit) =>
      unit.sourceKind === "migration"
      && unit.migrationIndex === migration.migration_index
      && unit.id.startsWith("migration.table."));
    if (table) {
      mutations.push(mutationEntry(
        table,
        manifestById.get(table.id),
        { kind: "goose-boundary-wrap-table-ddl" },
      ));
    }
  }
  if (Array.isArray(document.migrationSources)) {
    for (let sourceIndex = 1; sourceIndex < document.migrationSources.length; sourceIndex += 1) {
      const unit = document.units.find((candidate) =>
        candidate.sourceKind === "migration" && candidate.migrationIndex === sourceIndex);
      if (unit) {
        mutations.push(mutationEntry(unit, manifestById.get(unit.id), {
          kind: "migration-source-reorder",
          sourceIndex,
        }));
      }
    }
  }
  return mutations;
}
