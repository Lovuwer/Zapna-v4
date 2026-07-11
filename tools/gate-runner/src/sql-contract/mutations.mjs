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
      return "$contract_mutant$BEGIN NULL; END$contract_mutant$";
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
  return unit.sourceKind === "migration" ? document.migrationSource : document.querySource;
}

function changedDocument(document, unit, changedSource) {
  const result = {
    migrationSource: unit.sourceKind === "migration" ? changedSource : document.migrationSource,
    querySource: unit.sourceKind === "query" ? changedSource : document.querySource,
    mutationContext: {
      unitId: unit.id,
      stableCode: undefined,
    },
  };
  if (result.migrationSource === document.migrationSource && result.querySource === document.querySource) {
    throw new Error("SQL contract mutation did not change source");
  }
  return result;
}

function contractMutationDocument(document, unit, mutation) {
  const units = document.units.map((candidate) => ({
    ...candidate,
    tokens: candidate.tokens.map((token) => ({ ...token })),
  }));
  const index = units.findIndex((candidate) => candidate.id === unit.id);
  const changedUnit = units[index];
  const tokenIndex = mutation.tokenIndex;
  if (mutation.kind === "insert") {
    changedUnit.tokens.splice(tokenIndex, 0, {
      type: "identifier", value: "contract_mutant", executable: true, start: -1, end: -1,
    });
  } else if (mutation.kind === "delete") {
    changedUnit.tokens.splice(tokenIndex, 1);
  } else if (mutation.kind === "replace") {
    changedUnit.tokens[tokenIndex] = {
      ...changedUnit.tokens[tokenIndex],
      type: "identifier",
      value: changedUnit.tokens[tokenIndex].value === "contract_mutant"
        ? "contract_mutant_2"
        : "contract_mutant",
    };
  } else if (mutation.kind === "adjacent-swap") {
    const neighbor = adjacentTokenIndex(changedUnit.tokens, tokenIndex);
    [changedUnit.tokens[tokenIndex], changedUnit.tokens[neighbor]] =
      [changedUnit.tokens[neighbor], changedUnit.tokens[tokenIndex]];
  } else if (mutation.kind === "unit-omit") {
    units.splice(index, 1);
  } else if (mutation.kind === "unit-duplicate") {
    units.splice(index + 1, 0, {
      ...changedUnit,
      id: `${changedUnit.id}.contract_duplicate`,
      tokens: changedUnit.tokens.map((token) => ({ ...token })),
    });
  } else if (mutation.kind === "unit-add") {
    units.splice(index, 0, {
      id: `${changedUnit.sourceKind}.contract_mutation_extra`,
      sourceKind: changedUnit.sourceKind,
      tokens: [{ type: "identifier", value: "contract_mutant", executable: true }],
    });
  } else if (mutation.kind === "unit-reorder") {
    const peer = adjacentUnit(document, unit);
    const peerIndex = units.findIndex((candidate) => candidate.id === peer.id);
    [units[index], units[peerIndex]] = [units[peerIndex], units[index]];
  }
  return {
    migrationSource: document.migrationSource,
    querySource: document.querySource,
    units,
  };
}

function adjacentUnit(document, unit) {
  const peers = document.units.filter((candidate) => candidate.sourceKind === unit.sourceKind);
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

export function mutateContractUnit(document, unitId, mutation) {
  const unit = findUnit(document, unitId);
  const source = sourceFor(document, unit);
  const tokens = unit.tokens.filter((token) => token.executable);
  let changed;

  if (["insert", "delete", "replace", "adjacent-swap"].includes(mutation.kind)) {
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
  const result = changedDocument(document, unit, changed);
  result.mutationContext.stableCode = mutation.expectedCode;
  result.document = contractMutationDocument(document, unit, mutation);
  return result;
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
        mutations.push({
          unitId: unit.id,
          expectedCode: expected.stable_code,
          mutation: { kind, tokenIndex, expectedCode: expected.stable_code },
        });
      }
    }
    const unitKinds = ["unit-add", "unit-omit", "unit-duplicate"];
    if (adjacentUnit(document, unit)) unitKinds.push("unit-reorder");
    for (const kind of unitKinds) {
      mutations.push({
        unitId: unit.id,
        expectedCode: expected.stable_code,
        mutation: { kind, expectedCode: expected.stable_code },
      });
    }
  }
  return mutations;
}
