const KEYWORDS = new Set(`
  all alter and as asc begin before by case check constraint create current_setting
  declare default deferrable delete desc distinct do drop else elsif enable end exception
  execute exists false for force foreign from function grant if immutable in index insert
  into is language limit member new not null old on or order perform policy primary procedure
  raise references replace return returning returns revoke row security select set stable
  table then to trigger true unique update using values volatile when where with
`.trim().split(/\s+/));

function fail(message, offset) {
  const error = new SyntaxError(`${message} at offset ${offset}`);
  error.code = "SQL_CONTRACT_PARSE_ERROR";
  error.offset = offset;
  throw error;
}

function token(type, value, start, end, executable, extra = {}) {
  return { type, value, start, end, executable, ...extra };
}

function readQuoted(source, start, quote, type, prefix = "") {
  const prefixLength = prefix.length;
  let cursor = start + prefixLength + 1;
  while (cursor < source.length) {
    if (source[cursor] === quote) {
      if (source[cursor + 1] === quote) {
        cursor += 2;
        continue;
      }
      if (quote === "'" && prefix.toLowerCase() === "e") {
        let backslashes = 0;
        for (let index = cursor - 1; index >= start + prefixLength + 1 && source[index] === "\\"; index -= 1) {
          backslashes += 1;
        }
        if (backslashes % 2 === 1) {
          cursor += 1;
          continue;
        }
      }
      const end = cursor + 1;
      return token(type, source.slice(start, end), start, end, true, {
        prefix,
        content: source.slice(start + prefixLength + 1, cursor),
      });
    }
    cursor += 1;
  }
  fail(`unterminated ${type.replaceAll("_", " ")}`, start);
}

function prefixedQuote(source, start) {
  if (/^[Uu]&'/.test(source.slice(start))) return { prefix: source.slice(start, start + 2), quote: "'", type: "string" };
  if (/^[Uu]&"/.test(source.slice(start))) return { prefix: source.slice(start, start + 2), quote: '"', type: "quoted_identifier" };
  if (/^[EeBbXxNn]'/.test(source.slice(start))) return { prefix: source[start], quote: "'", type: "string" };
  if (source[start] === "'") return { prefix: "", quote: "'", type: "string" };
  if (source[start] === '"') return { prefix: "", quote: '"', type: "quoted_identifier" };
  return null;
}

function mergeAdjacentNewlineStrings(source, first) {
  if (first.type !== "string") return first;
  const segments = [first.value];
  let cursor = first.end;
  let end = first.end;
  while (cursor < source.length) {
    const whitespaceStart = cursor;
    while (cursor < source.length && /\s/.test(source[cursor])) cursor += 1;
    const separator = source.slice(whitespaceStart, cursor);
    if (!/[\r\n]/.test(separator)) break;
    const nextPrefix = prefixedQuote(source, cursor);
    if (!nextPrefix || nextPrefix.type !== "string") break;
    const next = readQuoted(source, cursor, nextPrefix.quote, nextPrefix.type, nextPrefix.prefix);
    segments.push(next.value);
    end = next.end;
    cursor = next.end;
  }
  if (segments.length === 1) return first;
  return token("string", source.slice(first.start, end), first.start, end, true, {
    prefix: first.prefix,
    content: segments.map((segment) => {
      const prefix = /^[Uu]&/.test(segment) ? segment.slice(0, 2) : /^[EeBbXxNn]'/.test(segment) ? segment[0] : "";
      return segment.slice(prefix.length + 1, -1);
    }).join(""),
    segments,
  });
}

function readBlockComment(source, start) {
  let cursor = start + 2;
  let depth = 1;
  while (cursor < source.length) {
    if (source.startsWith("/*", cursor)) {
      depth += 1;
      cursor += 2;
      continue;
    }
    if (source.startsWith("*/", cursor)) {
      depth -= 1;
      cursor += 2;
      if (depth === 0) {
        return token("block_comment", source.slice(start, cursor), start, cursor, false);
      }
      continue;
    }
    cursor += 1;
  }
  fail("unterminated block comment", start);
}

function readDollar(source, start) {
  const parameter = /^\$[0-9]+/.exec(source.slice(start));
  if (parameter) {
    return token("parameter", parameter[0], start, start + parameter[0].length, true);
  }
  const delimiter = /^\$(?:[A-Za-z_][A-Za-z0-9_]*)?\$/.exec(source.slice(start))?.[0];
  if (!delimiter) fail("ambiguous dollar construct", start);
  const contentStart = start + delimiter.length;
  const close = source.indexOf(delimiter, contentStart);
  if (close < 0) fail("unterminated dollar string", start);
  const end = close + delimiter.length;
  return token("dollar_string", source.slice(start, end), start, end, true, {
    delimiter,
    content: source.slice(contentStart, close),
  });
}

/**
 * Tokenize PostgreSQL source without interpreting its grammar.
 *
 * Tokens retain exact source spans. Whitespace and comments are benign tokens;
 * every other token is executable and participates in contract fingerprints.
 */
export function tokenizePostgres(source, options = {}) {
  if (typeof source !== "string") throw new TypeError("PostgreSQL source must be a string");
  const offset = Number.isInteger(options.offset) ? options.offset : 0;
  const tokens = [];
  let cursor = 0;

  while (cursor < source.length) {
    const start = cursor;
    const character = source[cursor];

    if (/\s/.test(character)) {
      cursor += 1;
      while (cursor < source.length && /\s/.test(source[cursor])) cursor += 1;
      tokens.push(token("whitespace", source.slice(start, cursor), start, cursor, false));
      continue;
    }
    if (source.startsWith("--", cursor)) {
      const newline = source.indexOf("\n", cursor + 2);
      cursor = newline < 0 ? source.length : newline;
      tokens.push(token("line_comment", source.slice(start, cursor), start, cursor, false));
      continue;
    }
    if (source.startsWith("/*", cursor)) {
      const comment = readBlockComment(source, cursor);
      tokens.push(comment);
      cursor = comment.end;
      continue;
    }
    const quote = prefixedQuote(source, cursor);
    if (quote) {
      const quoted = mergeAdjacentNewlineStrings(
        source,
        readQuoted(source, cursor, quote.quote, quote.type, quote.prefix),
      );
      tokens.push(quoted);
      cursor = quoted.end;
      continue;
    }
    if (character === "$") {
      const dollar = readDollar(source, cursor);
      tokens.push(dollar);
      cursor = dollar.end;
      continue;
    }
    const namedParameter = /^@[A-Za-z_][A-Za-z0-9_]*/.exec(source.slice(cursor));
    if (namedParameter) {
      cursor += namedParameter[0].length;
      tokens.push(token("parameter", namedParameter[0], start, cursor, true));
      continue;
    }
    const identifier = /^[A-Za-z_][A-Za-z0-9_$]*/.exec(source.slice(cursor));
    if (identifier) {
      cursor += identifier[0].length;
      const type = KEYWORDS.has(identifier[0].toLowerCase()) ? "keyword" : "identifier";
      tokens.push(token(type, identifier[0], start, cursor, true));
      continue;
    }
    const number = /^(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?/.exec(source.slice(cursor));
    if (number) {
      cursor += number[0].length;
      tokens.push(token("number", number[0], start, cursor, true));
      continue;
    }
    const operator = /^(?:::|->>|->|#>>|#>|<=|>=|<>|!=|:=|=>|\|\||&&|[-+*/<>=~!@#%^&|?]+)/.exec(source.slice(cursor));
    if (operator) {
      cursor += operator[0].length;
      tokens.push(token("operator", operator[0], start, cursor, true));
      continue;
    }
    if ("()[]{},.;:".includes(character)) {
      cursor += 1;
      tokens.push(token("punctuation", character, start, cursor, true));
      continue;
    }
    fail(`unsupported or ambiguous character ${JSON.stringify(character)}`, cursor);
  }

  if (offset === 0) return tokens;
  return tokens.map((entry) => ({ ...entry, start: entry.start + offset, end: entry.end + offset }));
}
