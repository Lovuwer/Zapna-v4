export function parseUniqueJSON(source: string): unknown {
  let offset = 0;
  const skipWhitespace = () => {
    while (offset < source.length && /[\t\n\r ]/.test(source[offset] ?? "")) offset += 1;
  };
  const parseString = (): string => {
    const start = offset;
    if (source[offset] !== '"') throw new Error("JSON string is invalid");
    offset += 1;
    while (offset < source.length) {
      const character = source[offset];
      if (character === '"') {
        offset += 1;
        return JSON.parse(source.slice(start, offset)) as string;
      }
      if (character === "\\") {
        offset += 2;
      } else {
        if (character !== undefined && character.charCodeAt(0) < 0x20) throw new Error("JSON string is invalid");
        offset += 1;
      }
    }
    throw new Error("JSON string is unterminated");
  };
  const parseValue = (): unknown => {
    skipWhitespace();
    const character = source[offset];
    if (character === '"') return parseString();
    if (character === "{") {
      offset += 1;
      skipWhitespace();
      const value = Object.create(null) as Record<string, unknown>;
      const keys = new Set<string>();
      if (source[offset] === "}") {
        offset += 1;
        return value;
      }
      while (offset < source.length) {
        skipWhitespace();
        const key = parseString();
        if (keys.has(key)) throw new Error("duplicate JSON object key");
        keys.add(key);
        skipWhitespace();
        if (source[offset] !== ":") throw new Error("JSON object is invalid");
        offset += 1;
        value[key] = parseValue();
        skipWhitespace();
        if (source[offset] === "}") {
          offset += 1;
          return value;
        }
        if (source[offset] !== ",") throw new Error("JSON object is invalid");
        offset += 1;
      }
      throw new Error("JSON object is unterminated");
    }
    if (character === "[") {
      offset += 1;
      skipWhitespace();
      const value: unknown[] = [];
      if (source[offset] === "]") {
        offset += 1;
        return value;
      }
      while (offset < source.length) {
        value.push(parseValue());
        skipWhitespace();
        if (source[offset] === "]") {
          offset += 1;
          return value;
        }
        if (source[offset] !== ",") throw new Error("JSON array is invalid");
        offset += 1;
      }
      throw new Error("JSON array is unterminated");
    }
    const literal = source.slice(offset).match(/^(?:true|false|null)(?![A-Za-z0-9_])/);
    if (literal !== null) {
      offset += literal[0].length;
      return literal[0] === "true" ? true : literal[0] === "false" ? false : null;
    }
    const number = source.slice(offset).match(/^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?/);
    if (number !== null) {
      offset += number[0].length;
      return JSON.parse(number[0]) as number;
    }
    throw new Error("JSON value is invalid");
  };
  const value = parseValue();
  skipWhitespace();
  if (offset !== source.length) throw new Error("JSON has trailing content");
  return value;
}
