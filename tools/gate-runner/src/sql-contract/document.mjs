import { tokenizePostgres } from "./lexer.mjs";

function executable(tokens) {
  return tokens.filter((entry) => entry.executable);
}

function contractTokens(tokens) {
  return tokens.flatMap((entry) => {
    if (entry.type !== "dollar_string") return entry;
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
  const directives = comments
    .map((entry) => ({
      entry,
      directive: /^--\s*\+goose\s+(Up|Down|StatementBegin|StatementEnd)\s*$/i.exec(entry.value)?.[1],
    }))
    .filter(({ directive }) => directive);
  const ups = directives.filter(({ directive }) => directive.toLowerCase() === "up");
  const downs = directives.filter(({ directive }) => directive.toLowerCase() === "down");
  if (ups.length !== 1 || downs.length !== 1 || ups[0].entry.end >= downs[0].entry.start) {
    throw new SyntaxError("migration must contain exactly one ordered Goose Up and Down section");
  }
  let statementDepth = 0;
  for (const { entry, directive } of directives) {
    if (entry.start <= ups[0].entry.end || entry.start >= downs[0].entry.start) continue;
    if (directive.toLowerCase() === "statementbegin") statementDepth += 1;
    if (directive.toLowerCase() === "statementend") statementDepth -= 1;
    if (statementDepth < 0) throw new SyntaxError("Goose StatementEnd has no matching StatementBegin");
  }
  if (statementDepth !== 0) throw new SyntaxError("Goose StatementBegin has no matching StatementEnd");
  return { start: ups[0].entry.end, end: downs[0].entry.start };
}

function parseQueries(querySource) {
  const allTokens = tokenizePostgres(querySource);
  const directives = [];
  for (const entry of allTokens.filter((token) => token.type === "line_comment")) {
    if (!/^--\s*name\s*:/i.test(entry.value)) continue;
    const match = /^--\s*name:\s*([A-Za-z_][A-Za-z0-9_]*)\s+:(one|many|exec|execrows|execlastid|copyfrom)\s*$/i.exec(entry.value);
    if (!match) throw new SyntaxError(`malformed SQLC directive at offset ${entry.start}`);
    directives.push({ entry, name: match[1], cardinality: match[2].toLowerCase() });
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

export function parseSqlContractDocument(input) {
  const { migrationSource, querySource } = input ?? {};
  try {
    if (typeof migrationSource !== "string" || typeof querySource !== "string") {
      throw new TypeError("migrationSource and querySource must be strings");
    }
    const section = gooseSections(migrationSource);
    const counts = new Map();
    const migrationUnits = splitStatements(
      migrationSource.slice(section.start, section.end),
      section.start,
      "migration",
      counts,
    ).map((unit) => ({ ...unit, text: migrationSource.slice(unit.start, unit.end) }));
    const queryUnits = parseQueries(querySource);
    return {
      migrationSource,
      querySource,
      units: [...migrationUnits, ...queryUnits],
    };
  } catch (error) {
    if (input?.mutationContext) error.mutationContext = input.mutationContext;
    throw error;
  }
}
