import { tokenizePostgres } from "./lexer.mjs";
import { parseSqlcDirective } from "./sqlc.mjs";

const GOOSE_ANNOTATIONS = new Map([
  ["-- +goose Up", "Up"],
  ["-- +goose Down", "Down"],
  ["-- +goose StatementBegin", "StatementBegin"],
  ["-- +goose StatementEnd", "StatementEnd"],
  ["-- +goose NO TRANSACTION", "NO TRANSACTION"],
  ["-- +goose ENVSUB ON", "ENVSUB ON"],
  ["-- +goose ENVSUB OFF", "ENVSUB OFF"],
]);

function parseGooseAnnotation(text) {
  const kind = GOOSE_ANNOTATIONS.get(text);
  if (kind) return { kind };
  if (/^--[ \t]*\+goose/i.test(text)) {
    throw new SyntaxError("malformed or unknown Goose annotation");
  }
  return null;
}

function executable(tokens) {
  return tokens.filter((entry) => entry.executable);
}

function isCodeBody(tokens, index) {
  const words = tokens.map(lower);
  if (words[0] === "do") return index === tokens.findIndex((entry) => entry.type === "dollar_string");
  if (words[0] !== "create") return false;
  let objectIndex = 1;
  if (words[objectIndex] === "or" && words[objectIndex + 1] === "replace") objectIndex += 2;
  if (!["function", "procedure"].includes(words[objectIndex])) return false;
  for (let cursor = index - 1; cursor >= objectIndex; cursor -= 1) {
    if (words[cursor] === "as") return true;
    if (tokens[cursor].type === "dollar_string" || tokens[cursor].value === ";") return false;
  }
  return false;
}

function contractTokens(tokens) {
  return tokens.flatMap((entry) => {
    const index = tokens.indexOf(entry);
    if (entry.type !== "dollar_string" || !isCodeBody(tokens, index)) return entry;
    return executable(tokenizePostgres(entry.content, {
      offset: entry.start + entry.delimiter.length,
    }));
  });
}

function lower(token) {
  return token?.value.toLowerCase();
}

function cleanName(tokens, start, skips = []) {
  while (start < tokens.length && skips.includes(lower(tokens[start]))) start += 1;
  const parts = [];
  let expectIdentifier = true;
  for (let index = start; index < tokens.length; index += 1) {
    const entry = tokens[index];
    if (expectIdentifier && ["identifier", "keyword", "quoted_identifier"].includes(entry.type)) {
      parts.push(entry.value.replaceAll('"', ""));
      expectIdentifier = false;
      continue;
    }
    if (!expectIdentifier && entry.value === ".") {
      parts.push(".");
      expectIdentifier = true;
      continue;
    }
    break;
  }
  return parts.join("").toLowerCase();
}

function tokenAfter(tokens, value, skips = []) {
  const index = tokens.findIndex((entry) => lower(entry) === value);
  if (index < 0) return "";
  let cursor = index + 1;
  return cleanName(tokens, cursor, skips);
}

function migrationBaseId(tokens, ordinal) {
  const words = tokens.map(lower);
  let createCursor = 1;
  if (words[createCursor] === "or" && words[createCursor + 1] === "replace") createCursor += 2;
  if (words[createCursor] === "unique") createCursor += 1;
  const createObject = words[0] === "create" ? words[createCursor] : "";
  if (words[0] === "do") return "migration.do.runtime_role_precondition";
  if (createObject === "table") {
    return `migration.table.${tokenAfter(tokens, "table", ["if", "not", "exists"])}`;
  }
  if (words[0] === "insert" && words[1] === "into") {
    return `migration.insert.${cleanName(tokens, 2)}`;
  }
  if (words[0] === "drop" && words[1] === "trigger") {
    return `migration.drop_trigger.${cleanName(tokens, 2, ["if", "exists"])}`;
  }
  if (createObject === "trigger") {
    return `migration.trigger.${tokenAfter(tokens, "trigger")}`;
  }
  if (createObject === "function") {
    return `migration.function.${tokenAfter(tokens, "function")}`;
  }
  if (createObject === "index") {
    return `migration.index.${tokenAfter(tokens, "index", ["if", "not", "exists"])}`;
  }
  if (words[0] === "alter" && words[1] === "table") {
    const table = cleanName(tokens, 2);
    const tableIndex = words.indexOf(table);
    const action = words.slice(tableIndex + 1).filter((word) => word && word !== ";").join("_");
    return `migration.alter_table.${table}.${action}`;
  }
  if (words[0] === "drop" && words[1] === "policy") {
    return `migration.drop_policy.${cleanName(tokens, 2, ["if", "exists"])}`;
  }
  if (createObject === "policy") {
    return `migration.policy.${cleanName(tokens, 2)}`;
  }
  if (words[0] === "revoke" || words[0] === "grant") {
    const action = words[0];
    const on = words.indexOf("on");
    const target = on >= 0 ? cleanName(tokens, on + 1 + (words[on + 1] === "function" ? 1 : 0)) : "";
    return `migration.${action}.${target || String(ordinal).padStart(3, "0")}`;
  }
  return `migration.statement.${String(ordinal).padStart(3, "0")}`;
}

function uniquify(baseId, counts) {
  const next = (counts.get(baseId) ?? 0) + 1;
  counts.set(baseId, next);
  return next === 1 ? baseId : `${baseId}.${next}`;
}

function splitStatements(source, sourceOffset, sourceKind, counts) {
  const tokens = tokenizePostgres(source, { offset: sourceOffset });
  const statements = [];
  let current = [];
  let ordinal = 0;
  for (const entry of tokens) {
    if (!entry.executable) continue;
    current.push(entry);
    if (entry.value !== ";") continue;
    ordinal += 1;
    const start = current[0].start;
    const end = current.at(-1).end;
    const baseId = migrationBaseId(current, ordinal);
    statements.push({
      id: uniquify(baseId, counts),
      baseId,
      sourceKind,
      start,
      end,
      ownershipStart: start,
      ownershipEnd: end,
      text: sourceKind === "migration"
        ? source.slice(start - sourceOffset, end - sourceOffset)
        : "",
      tokens: contractTokens(current),
    });
    current = [];
  }
  if (current.length > 0) {
    throw new SyntaxError(`unterminated ${sourceKind} statement at offset ${current[0].start}`);
  }
  return statements;
}

function gooseSections(migrationSource) {
  const comments = tokenizePostgres(migrationSource).filter((entry) => entry.type === "line_comment");
  const annotations = [];
  for (const entry of comments) {
    let parsed;
    try {
      parsed = parseGooseAnnotation(entry.value);
    } catch (error) {
      throw new SyntaxError(`${error.message} at offset ${entry.start}`);
    }
    if (parsed) annotations.push({ entry, ...parsed });
  }
  const ups = annotations.filter(({ kind }) => kind === "Up");
  const downs = annotations.filter(({ kind }) => kind === "Down");
  if (ups.length !== 1 || downs.length !== 1 || ups[0].entry.end >= downs[0].entry.start) {
    throw new SyntaxError("migration must contain exactly one ordered Goose Up and Down section");
  }
  let openBlock = null;
  const blocks = [];
  for (const { entry, kind } of annotations) {
    if (!["StatementBegin", "StatementEnd"].includes(kind)) continue;
    if (entry.start <= ups[0].entry.end) {
      throw new SyntaxError(`Goose ${kind} must be inside the Up or Down section`);
    }
    if (kind === "StatementBegin") {
      if (openBlock) throw new SyntaxError("nested Goose StatementBegin is forbidden");
      openBlock = entry;
      continue;
    }
    if (!openBlock) throw new SyntaxError("Goose StatementEnd has no matching StatementBegin");
    if ((openBlock.start < downs[0].entry.start) !== (entry.start < downs[0].entry.start)) {
      throw new SyntaxError("Goose StatementBegin block cannot cross from Up into Down");
    }
    blocks.push({
      index: blocks.length,
      section: openBlock.start < downs[0].entry.start ? "up" : "down",
      depth: 1,
      begin_start: openBlock.start,
      begin_end: openBlock.end,
      content_start: openBlock.end,
      content_end: entry.start,
      end_start: entry.start,
      end_end: entry.end,
    });
    openBlock = null;
  }
  if (openBlock) throw new SyntaxError("Goose StatementBegin has no matching StatementEnd");
  return {
    start: ups[0].entry.end,
    end: downs[0].entry.start,
    structure: {
      up_count: ups.length,
      down_count: downs.length,
      up: { start: ups[0].entry.start, end: ups[0].entry.end },
      down: { start: downs[0].entry.start, end: downs[0].entry.end },
      annotations: annotations.map(({ entry, kind }) => ({
        kind,
        start: entry.start,
        end: entry.end,
      })),
      statement_blocks: blocks,
    },
  };
}

function parseQueries(querySource) {
  const allTokens = tokenizePostgres(querySource);
  const directives = [];
  for (const entry of allTokens.filter((token) => token.type === "line_comment")) {
    let parsed;
    try {
      parsed = parseSqlcDirective(entry.value);
    } catch {
      throw new SyntaxError(`malformed SQLC directive at offset ${entry.start}`);
    }
    if (parsed) directives.push({ entry, ...parsed });
  }
  if (directives.length === 0 && executable(allTokens).length > 0) {
    throw new SyntaxError("query executable text has no SQLC ownership directive");
  }
  const names = new Set();
  for (const directive of directives) {
    if (names.has(directive.name)) throw new SyntaxError(`duplicate SQLC directive ${directive.name}`);
    names.add(directive.name);
  }
  const prefixTokens = executable(allTokens.filter((entry) => entry.end <= (directives[0]?.entry.start ?? querySource.length)));
  if (prefixTokens.length > 0) throw new SyntaxError("executable text before first SQLC ownership directive");

  return directives.map((directive, index) => {
    const regionStart = directive.entry.end;
    const regionEnd = directives[index + 1]?.entry.start ?? querySource.length;
    const regionTokens = executable(allTokens.filter((entry) => entry.start >= regionStart && entry.end <= regionEnd));
    if (regionTokens.length === 0) throw new SyntaxError(`SQLC directive ${directive.name} owns no statement`);
    const semicolons = regionTokens.filter((entry) => entry.value === ";");
    if (semicolons.length !== 1 || regionTokens.at(-1).value !== ";") {
      throw new SyntaxError(`SQLC directive ${directive.name} has ambiguous statement ownership`);
    }
    const start = regionTokens[0].start;
    const end = regionTokens.at(-1).end;
    return {
      id: `query.${directive.name}`,
      name: directive.name,
      cardinality: directive.cardinality,
      directive: {
        start: directive.entry.start,
        end: directive.entry.end,
        text: directive.entry.value,
      },
      sourceKind: "query",
      start,
      end,
      ownershipStart: directive.entry.start,
      ownershipEnd: end,
      text: querySource.slice(start, end),
      tokens: contractTokens(regionTokens),
    };
  });
}

function parseMigration(migrationSource, migrationIndex, counts) {
  const section = gooseSections(migrationSource);
  const units = splitStatements(
    migrationSource.slice(section.start, section.end),
    section.start,
    "migration",
    counts,
  ).map((unit) => {
    const blocks = section.structure.statement_blocks.filter((block) =>
      unit.start >= block.content_start && unit.end <= block.content_end);
    const crossed = section.structure.statement_blocks.some((block) =>
      (unit.start < block.content_start && unit.end > block.content_start)
      || (unit.start < block.content_end && unit.end > block.content_end));
    if (crossed || blocks.length > 1) {
      throw new SyntaxError(`ambiguous Goose StatementBegin ownership for ${unit.id}`);
    }
    return {
      ...unit,
      migrationIndex,
      text: migrationSource.slice(unit.start, unit.end),
      goose_block: blocks[0]?.index ?? null,
    };
  });
  const blocks = section.structure.statement_blocks.map((block) => ({
    ...block,
    unit_ids: block.section === "up"
      ? units.filter((unit) => unit.goose_block === block.index).map((unit) => unit.id)
      : [],
  }));
  if (blocks.some((block) => block.section === "up" && block.unit_ids.length === 0)) {
    throw new SyntaxError("Goose StatementBegin block owns no executable unit");
  }
  return {
    units,
    structure: {
      ...section.structure,
      migration_index: migrationIndex,
      statement_blocks: blocks,
    },
  };
}

export function parseSqlContractDocument(input) {
  const { migrationSource, migrationSources, querySource } = input ?? {};
  try {
    if (typeof querySource !== "string") {
      throw new TypeError("querySource must be a string");
    }
    const hasOrderedSources = migrationSources !== undefined;
    if (hasOrderedSources && migrationSource !== undefined) {
      throw new TypeError("use migrationSource or migrationSources, not both");
    }
    const orderedSources = hasOrderedSources ? migrationSources : [migrationSource];
    if (!Array.isArray(orderedSources) || orderedSources.length === 0
      || orderedSources.some((source) => typeof source !== "string")) {
      throw new TypeError("migrationSource must be a string or migrationSources must be a non-empty string array");
    }
    const counts = new Map();
    const parsedMigrations = orderedSources.map((source, index) => parseMigration(source, index, counts));
    const queryUnits = parseQueries(querySource);
    return {
      ...(hasOrderedSources
        ? { migrationSources: [...orderedSources] }
        : { migrationSource }),
      querySource,
      ...(input?.mutationContext ? { mutationContext: input.mutationContext } : {}),
      units: [...parsedMigrations.flatMap(({ units }) => units), ...queryUnits],
      structure: {
        goose: hasOrderedSources
          ? { migrations: parsedMigrations.map(({ structure }) => structure) }
          : parsedMigrations[0].structure,
        sqlc: {
          directives: queryUnits.map((unit) => ({
            unit_id: unit.id,
            name: unit.name,
            cardinality: unit.cardinality,
            start: unit.directive.start,
            end: unit.directive.end,
          })),
        },
      },
    };
  } catch (error) {
    if (input?.mutationContext) {
      error.mutationContext = input.mutationContext;
      error.stableCode = input.mutationContext.stableCode;
    }
    throw error;
  }
}

export function reparseSqlContractDocument(document, input) {
  const { migrationSource, migrationSources, querySource } = input ?? {};
  try {
    if (!document || !Array.isArray(document.units) || !document.structure?.goose) {
      throw new TypeError("parsed baseline SQL contract document is required");
    }
    if (typeof querySource !== "string") throw new TypeError("querySource must be a string");
    const hasOrderedSources = migrationSources !== undefined;
    if (hasOrderedSources && migrationSource !== undefined) {
      throw new TypeError("use migrationSource or migrationSources, not both");
    }
    const orderedSources = hasOrderedSources ? migrationSources : [migrationSource];
    const baselineSources = Array.isArray(document.migrationSources)
      ? document.migrationSources
      : [document.migrationSource];
    if (!Array.isArray(orderedSources) || orderedSources.length === 0
      || orderedSources.some((source) => typeof source !== "string")
      || orderedSources.length !== baselineSources.length
      || hasOrderedSources !== Array.isArray(document.migrationSources)) {
      return parseSqlContractDocument(input);
    }

    const baselineGoose = Array.isArray(document.structure.goose.migrations)
      ? document.structure.goose.migrations
      : [document.structure.goose];
    const counts = new Map();
    const parsedMigrations = [];
    for (const [index, source] of orderedSources.entries()) {
      if (source === baselineSources[index]) {
        const baselineUnits = document.units.filter((unit) =>
          unit.sourceKind === "migration" && unit.migrationIndex === index);
        const units = baselineUnits.map((unit) => {
          if (typeof unit.baseId !== "string") {
            throw new TypeError(`baseline migration unit ${unit.id} has no base identity`);
          }
          const id = uniquify(unit.baseId, counts);
          return id === unit.id ? unit : { ...unit, id };
        });
        const idsUnchanged = units.every((unit, unitIndex) =>
          unit.id === baselineUnits[unitIndex].id);
        const structure = idsUnchanged
          ? baselineGoose[index]
          : {
            ...baselineGoose[index],
            statement_blocks: baselineGoose[index].statement_blocks.map((block) => ({
              ...block,
              unit_ids: block.section === "up"
                ? units
                  .filter((unit) => unit.goose_block === block.index)
                  .map((unit) => unit.id)
                : [],
            })),
          };
        parsedMigrations.push({ units, structure });
      } else {
        parsedMigrations.push(parseMigration(source, index, counts));
      }
    }
    const queryUnits = querySource === document.querySource
      ? document.units.filter((unit) => unit.sourceKind === "query")
      : parseQueries(querySource);
    return {
      ...(hasOrderedSources
        ? { migrationSources: [...orderedSources] }
        : { migrationSource }),
      querySource,
      ...(input?.mutationContext ? { mutationContext: input.mutationContext } : {}),
      units: [...parsedMigrations.flatMap(({ units }) => units), ...queryUnits],
      structure: {
        goose: hasOrderedSources
          ? { migrations: parsedMigrations.map(({ structure }) => structure) }
          : parsedMigrations[0].structure,
        sqlc: querySource === document.querySource
          ? document.structure.sqlc
          : {
            directives: queryUnits.map((unit) => ({
              unit_id: unit.id,
              name: unit.name,
              cardinality: unit.cardinality,
              start: unit.directive.start,
              end: unit.directive.end,
            })),
          },
      },
    };
  } catch (error) {
    if (input?.mutationContext) {
      error.mutationContext = input.mutationContext;
      error.stableCode = input.mutationContext.stableCode;
    }
    throw error;
  }
}
