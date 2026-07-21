import { parentPort, workerData } from "node:worker_threads";

import { verifySqlContractManifest } from "./contracts.mjs";
import { parseSqlContractDocument } from "./document.mjs";
import {
  mutateContractUnit,
} from "./mutations.mjs";
import {
  FIXED_EXHAUSTIVE_SHARD_COUNT,
  isSameExhaustiveRecord,
  loadCurrentSqlContract,
  selectFixedModuloShard,
} from "./exhaustive-runner.mjs";

function increment(counts, key) {
  counts[key] = (counts[key] ?? 0) + 1;
}

function serializedFailure(error, currentEntry) {
  return {
    type: "failure",
    shard_index: workerData?.shardIndex,
    message: error instanceof Error ? error.message : String(error),
    mutation_context: error?.mutationContext ?? currentEntry?.mutation ?? null,
    stable_code: error?.stableCode ?? currentEntry?.expectedCode ?? null,
    stack: error instanceof Error ? error.stack : null,
  };
}

async function runShard() {
  const expectedKeys = ["expectedInventory", "repositoryRoot", "shardCount", "shardIndex"];
  if (!workerData || !isSameExhaustiveRecord(Object.keys(workerData).sort(), expectedKeys)) {
    throw new TypeError("exhaustive worker received unsupported workerData");
  }
  const { repositoryRoot, shardIndex, shardCount, expectedInventory } = workerData;
  if (typeof repositoryRoot !== "string" || repositoryRoot === ""
    || shardCount !== FIXED_EXHAUSTIVE_SHARD_COUNT
    || !Number.isInteger(shardIndex) || shardIndex < 0 || shardIndex >= shardCount
    || !expectedInventory || typeof expectedInventory !== "object") {
    throw new TypeError("exhaustive worker received invalid workerData");
  }

  const { document, manifest, mutations, inventory } = await loadCurrentSqlContract(repositoryRoot);
  if (!isSameExhaustiveRecord(inventory, expectedInventory)) {
    throw new Error("worker current-source inventory differs from the parent inventory");
  }

  const assigned = selectFixedModuloShard(mutations, shardIndex);
  const mutationFamilyTotals = {};
  const stableCodeTotals = {};
  let currentEntry;
  let realParseAttempts = 0;
  let owningCodeFailures = 0;
  let syntheticDocumentAttempts = 0;
  try {
    for (const entry of assigned) {
      currentEntry = entry;
      const changed = mutateContractUnit(document, entry.unitId, entry.mutation);
      if (Object.hasOwn(changed, "document")) {
        syntheticDocumentAttempts += 1;
        throw new Error("SQL contract mutation returned a synthetic document");
      }
      let reparsed;
      try {
        reparsed = parseSqlContractDocument(changed);
      } catch (error) {
        reparsed = error;
      }
      realParseAttempts += 1;
      const verification = verifySqlContractManifest(reparsed, manifest);
      if (verification.ok || !verification.failures.some((failure) => failure.code === entry.expectedCode)) {
        const error = new Error(
          `${entry.unitId} ${entry.mutation.kind} did not fail owning code ${entry.expectedCode}`,
        );
        error.mutationContext = changed.mutationContext;
        error.stableCode = entry.expectedCode;
        throw error;
      }
      owningCodeFailures += 1;
      increment(mutationFamilyTotals, entry.mutation.kind);
      increment(stableCodeTotals, entry.expectedCode);
    }
  } catch (error) {
    if (!error.mutationContext && currentEntry) error.mutationContext = currentEntry.mutation;
    if (!error.stableCode && currentEntry) error.stableCode = currentEntry.expectedCode;
    throw error;
  }

  return {
    type: "success",
    shard_index: shardIndex,
    shard_count: shardCount,
    inventory,
    shard_total: assigned.length,
    real_parse_attempts: realParseAttempts,
    owning_code_failures: owningCodeFailures,
    synthetic_document_attempts: syntheticDocumentAttempts,
    mutation_family_totals: mutationFamilyTotals,
    stable_code_totals: stableCodeTotals,
    goose_coverage: {
      statement_blocks: manifest.structure.goose.statement_blocks.length,
      annotations: manifest.structure.goose.annotations.length,
    },
  };
}

if (!parentPort) throw new Error("exhaustive worker requires a parent worker thread");

try {
  const result = await runShard();
  parentPort.postMessage(result);
} catch (error) {
  parentPort.postMessage(serializedFailure(error));
  process.exitCode = 1;
}
