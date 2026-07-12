export const SQLC_CARDINALITIES = Object.freeze([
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
]);

const CARDINALITY_PATTERN = SQLC_CARDINALITIES.join("|");
const DIRECTIVE_PATTERN = new RegExp(
  `^-- name: ([A-Za-z_][A-Za-z0-9_]*) :(${CARDINALITY_PATTERN})$`,
);

function isSqlcDirectiveLike(text) {
  return /^--[ \t]*name(?=[ \t:]|$)/i.test(text);
}

export function parseSqlcDirective(text) {
  if (!isSqlcDirectiveLike(text)) return null;
  const match = DIRECTIVE_PATTERN.exec(text);
  if (!match) throw new SyntaxError("malformed SQLC directive");
  return { name: match[1], cardinality: match[2].toLowerCase() };
}

export function isSqlcCardinality(value) {
  return SQLC_CARDINALITIES.includes(value);
}

export function mutateSqlcDirective(text, kind) {
  const parsed = parseSqlcDirective(text);
  if (!parsed) throw new TypeError("SQLC directive text is required");
  if (kind === "sqlc-directive-name") {
    return text.replace(/(--\s*name:\s*)([A-Za-z_][A-Za-z0-9_]*)/i, "$1$2ContractMutant");
  }
  if (kind === "sqlc-directive-cardinality") {
    const replacement = parsed.cardinality === "one" ? "many" : "one";
    return text.replace(new RegExp(`:${parsed.cardinality}\\s*$`, "i"), `:${replacement}`);
  }
  if (kind === "sqlc-directive-malformed") {
    return text.replace(new RegExp(`:${parsed.cardinality}\\s*$`, "i"), ":contract_mutant");
  }
  throw new TypeError(`unsupported SQLC directive text mutation ${kind}`);
}
