import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { Worker } from "node:worker_threads";

import { verifySqlContractManifest } from "./contracts.mjs";
import { parseSqlContractDocument } from "./document.mjs";
import { generateExecutableTokenMutations } from "./mutations.mjs";

export const FIXED_EXHAUSTIVE_SHARD_COUNT = 4;

const DEFAULT_WATCHDOG_MS = 235_000;
const MAXIMUM_RESULT_MS = 240_000;
const REPOSITORY_ROOT = fileURLToPath(new URL("../../../../", import.meta.url));
const CURRENT_SOURCE_PATHS = Object.freeze({
  manifest: "scripts/repo/contracts/v2-033-db-contract.v2.json",
});
const LOCKED_CURRENT_INVENTORY = Object.freeze({
  manifest_units: 135,
  executable_tokens: 12712,
  goose_statement_blocks: 22,
  goose_annotations: 50,
  source_changing_mutations: 51664,
});
const LOCKED_SHARD_TOTALS = Object.freeze([12916, 12916, 12916, 12916]);

function exhaustiveError(code, message, details) {
  const error = new Error(message);
  error.code = code;
  if (details !== undefined) error.details = details;
  return error;
}

export function isSameExhaustiveRecord(actual, expected) {
  return JSON.stringify(actual) === JSON.stringify(expected);
}

function countExecutableTokens(document) {
  return document.units.reduce(
    (total, unit) => total + unit.tokens.filter((token) => token.executable).length,
    0,
  );
}

export function gooseInventory(goose) {
  const migrations = Array.isArray(goose.migrations) ? goose.migrations : [goose];
  return {
    statement_blocks: migrations.reduce(
      (total, migration) => total + migration.statement_blocks.length,
      0,
    ),
    annotations: migrations.reduce(
      (total, migration) => total + migration.annotations.length,
      0,
    ),
  };
}

function inventoryFrom(document, manifest, mutations) {
  const goose = gooseInventory(manifest.structure.goose);
  return {
    manifest_units: manifest.units.length,
    executable_tokens: countExecutableTokens(document),
    goose_statement_blocks: goose.statement_blocks,
    goose_annotations: goose.annotations,
    source_changing_mutations: mutations.length,
  };
}

export function validateLockedCurrentInventory(inventory) {
  for (const [field, expected] of Object.entries(LOCKED_CURRENT_INVENTORY)) {
    if (inventory[field] !== expected) {
      throw exhaustiveError(
        "SQL_CONTRACT_EXHAUSTIVE_INVENTORY",
        `current V2-033 ${field} is ${inventory[field]}, expected ${expected}`,
        { inventory },
      );
    }
  }
}

function mergeCounts(results, field) {
  const aggregate = {};
  for (const result of results) {
    for (const [key, count] of Object.entries(result[field])) {
      aggregate[key] = (aggregate[key] ?? 0) + count;
    }
  }
  return Object.fromEntries(Object.entries(aggregate).sort(([left], [right]) => left.localeCompare(right)));
}

function totalCounts(counts) {
  return Object.values(counts).reduce((total, count) => total + count, 0);
}

function currentCleanup(records, joined) {
  return {
    workers_started: records.length,
    workers_joined: joined.size,
    active_workers_after_cleanup: records.length - joined.size,
  };
}

function observeWorker(worker, shardIndex, joined) {
  let message;
  let eventError;
  let duplicateMessage = false;
  worker.on("message", (incoming) => {
    if (message !== undefined) duplicateMessage = true;
    else message = incoming;
  });
  worker.on("error", (error) => {
    eventError = error;
  });

  return new Promise((resolve, reject) => {
    worker.once("exit", (exitCode) => {
      joined.add(shardIndex);
      if (eventError) {
        reject(exhaustiveError(
          "SQL_CONTRACT_EXHAUSTIVE_WORKER",
          `exhaustive worker ${shardIndex} emitted an error: ${eventError.message}`,
          { shard_index: shardIndex, stack: eventError.stack },
        ));
        return;
      }
      if (duplicateMessage) {
        reject(exhaustiveError(
          "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT",
          `exhaustive worker ${shardIndex} sent duplicate results`,
          { shard_index: shardIndex },
        ));
        return;
      }
      if (!message || !["success", "failure"].includes(message.type)) {
        reject(exhaustiveError(
          "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT",
          `exhaustive worker ${shardIndex} sent no valid result`,
          { shard_index: shardIndex, exit_code: exitCode },
        ));
        return;
      }
      if (message.type === "failure") {
        reject(exhaustiveError(
          "SQL_CONTRACT_EXHAUSTIVE_WORKER",
          `exhaustive worker ${shardIndex} failed: ${message.message}`,
          message,
        ));
        return;
      }
      if (exitCode !== 0) {
        reject(exhaustiveError(
          "SQL_CONTRACT_EXHAUSTIVE_WORKER_EXIT",
          `exhaustive worker ${shardIndex} exited ${exitCode}`,
          { shard_index: shardIndex, exit_code: exitCode },
        ));
        return;
      }
      resolve(message);
    });
  });
}

export async function loadCurrentSqlContract(repositoryRoot = REPOSITORY_ROOT) {
  if (typeof repositoryRoot !== "string" || repositoryRoot === "") {
    throw new TypeError("repository root must be a non-empty string");
  }
  const manifestText = await readFile(resolve(repositoryRoot, CURRENT_SOURCE_PATHS.manifest), "utf8");
  const manifest = JSON.parse(manifestText);
  const migrationPaths = manifest.sources?.migrations
    ?? (typeof manifest.sources?.migration === "string" ? [manifest.sources.migration] : []);
  if (migrationPaths.length === 0 || typeof manifest.sources?.query !== "string") {
    throw exhaustiveError(
      "SQL_CONTRACT_EXHAUSTIVE_SOURCES",
      "current V2-033 manifest has no valid source inventory",
    );
  }
  const [migrationSources, querySource] = await Promise.all([
    Promise.all(migrationPaths.map((path) => readFile(resolve(repositoryRoot, path), "utf8"))),
    readFile(resolve(repositoryRoot, manifest.sources.query), "utf8"),
  ]);
  const document = parseSqlContractDocument(manifest.sources.migrations
    ? { migrationSources, querySource }
    : { migrationSource: migrationSources[0], querySource });
  const verification = verifySqlContractManifest(document, manifest);
  if (!verification.ok) {
    throw exhaustiveError(
      "SQL_CONTRACT_EXHAUSTIVE_BASELINE",
      "current V2-033 SQL contract does not match its manifest",
      { failures: verification.failures },
    );
  }
  const mutations = generateExecutableTokenMutations(document, manifest);
  const inventory = inventoryFrom(document, manifest, mutations);
  return { document, manifest, mutations, inventory };
}

export function selectFixedModuloShard(entries, shardIndex) {
  if (!Array.isArray(entries)) throw new TypeError("exhaustive entries must be an array");
  if (!Number.isInteger(shardIndex) || shardIndex < 0 || shardIndex >= FIXED_EXHAUSTIVE_SHARD_COUNT) {
    throw new RangeError(`invalid exhaustive shard index ${shardIndex}`);
  }
  return entries.filter((_, index) => index % FIXED_EXHAUSTIVE_SHARD_COUNT === shardIndex);
}

export function validateCurrentShardResult(result, { shardIndex, inventory, expectedShardTotal }) {
  const expectedGooseCoverage = {
    statement_blocks: inventory.goose_statement_blocks,
    annotations: inventory.goose_annotations,
  };
  if (!result || result.type !== "success"
    || result.shard_index !== shardIndex
    || result.shard_count !== FIXED_EXHAUSTIVE_SHARD_COUNT
    || !isSameExhaustiveRecord(result.inventory, inventory)
    || result.shard_total !== expectedShardTotal
    || result.real_parse_attempts !== expectedShardTotal
    || result.owning_code_failures !== expectedShardTotal
    || result.synthetic_document_attempts !== 0
    || totalCounts(result.mutation_family_totals ?? {}) !== expectedShardTotal
    || totalCounts(result.stable_code_totals ?? {}) !== expectedShardTotal
    || !isSameExhaustiveRecord(result.goose_coverage, expectedGooseCoverage)) {
    throw exhaustiveError(
      "SQL_CONTRACT_EXHAUSTIVE_WORKER_RESULT",
      `exhaustive worker ${shardIndex} returned incomplete or mismatched coverage`,
      result,
    );
  }
  return result;
}

export async function runCurrentSourceExhaustiveVerification(options = {}) {
  const allowedOptions = new Set(["watchdogMs", "workerFactory"]);
  if (Object.keys(options).some((key) => !allowedOptions.has(key))) {
    throw new TypeError("unsupported exhaustive runner option");
  }
  const watchdogMs = options.watchdogMs ?? DEFAULT_WATCHDOG_MS;
  if (!Number.isInteger(watchdogMs) || watchdogMs < 1 || watchdogMs > DEFAULT_WATCHDOG_MS) {
    throw new RangeError(`watchdogMs must be an integer from 1 to ${DEFAULT_WATCHDOG_MS}`);
  }
  const workerFactory = options.workerFactory ?? (({ workerUrl, workerData }) => new Worker(workerUrl, {
    workerData,
  }));
  if (typeof workerFactory !== "function") throw new TypeError("workerFactory must be a function");

  const startedAt = performance.now();
  const { document, inventory, mutations } = await loadCurrentSqlContract();
  validateLockedCurrentInventory(inventory);
  if (gooseInventory(document.structure.goose).statement_blocks !== inventory.goose_statement_blocks) {
    throw exhaustiveError(
      "SQL_CONTRACT_EXHAUSTIVE_INVENTORY",
      "parsed Goose block ownership does not match the manifest-derived inventory",
      {
        inventory,
        parsed_goose_statement_blocks: gooseInventory(document.structure.goose).statement_blocks,
      },
    );
  }
  const shardTotals = Array.from(
    { length: FIXED_EXHAUSTIVE_SHARD_COUNT },
    (_, shardIndex) => selectFixedModuloShard(mutations, shardIndex).length,
  );
  if (!isSameExhaustiveRecord(shardTotals, LOCKED_SHARD_TOTALS)) {
    throw exhaustiveError(
      "SQL_CONTRACT_EXHAUSTIVE_SHARDS",
      `current V2-033 shard totals are ${shardTotals.join("/")}, expected ${LOCKED_SHARD_TOTALS.join("/")}`,
      { shard_totals: shardTotals },
    );
  }

  const records = [];
  const joined = new Set();
  let watchdog;
  let caughtError;
  try {
    for (let shardIndex = 0; shardIndex < FIXED_EXHAUSTIVE_SHARD_COUNT; shardIndex += 1) {
      const workerData = {
        repositoryRoot: REPOSITORY_ROOT,
        shardIndex,
        shardCount: FIXED_EXHAUSTIVE_SHARD_COUNT,
        expectedInventory: inventory,
      };
      const worker = workerFactory({
        workerUrl: new URL("./exhaustive-worker.mjs", import.meta.url),
        workerData,
      });
      records.push({
        shardIndex,
        worker,
        outcome: observeWorker(worker, shardIndex, joined),
      });
    }

    const timeout = new Promise((_, reject) => {
      watchdog = setTimeout(() => reject(exhaustiveError(
        "SQL_CONTRACT_EXHAUSTIVE_TIMEOUT",
        `current-source exhaustive verification exceeded ${watchdogMs} ms`,
      )), watchdogMs);
    });
    const results = await Promise.race([
      Promise.all(records.map((record) => record.outcome)),
      timeout,
    ]);
    results.sort((left, right) => left.shard_index - right.shard_index);

    for (const [shardIndex, result] of results.entries()) validateCurrentShardResult(result, {
      shardIndex,
      inventory,
      expectedShardTotal: LOCKED_SHARD_TOTALS[shardIndex],
    });

    const realParseAttempts = results.reduce((total, result) => total + result.real_parse_attempts, 0);
    const owningCodeFailures = results.reduce((total, result) => total + result.owning_code_failures, 0);
    const syntheticDocumentAttempts = results.reduce(
      (total, result) => total + result.synthetic_document_attempts,
      0,
    );
    const mutationFamilyTotals = mergeCounts(results, "mutation_family_totals");
    const stableCodeTotals = mergeCounts(results, "stable_code_totals");
    if (realParseAttempts !== inventory.source_changing_mutations
      || owningCodeFailures !== inventory.source_changing_mutations
      || syntheticDocumentAttempts !== 0
      || totalCounts(mutationFamilyTotals) !== inventory.source_changing_mutations
      || totalCounts(stableCodeTotals) !== inventory.source_changing_mutations) {
      throw exhaustiveError(
        "SQL_CONTRACT_EXHAUSTIVE_COVERAGE",
        "current-source exhaustive aggregate coverage is incomplete",
        {
          real_parse_attempts: realParseAttempts,
          owning_code_failures: owningCodeFailures,
          synthetic_document_attempts: syntheticDocumentAttempts,
          mutation_family_total: totalCounts(mutationFamilyTotals),
          stable_code_total: totalCounts(stableCodeTotals),
        },
      );
    }
    const elapsedMs = Math.round((performance.now() - startedAt) * 1000) / 1000;
    if (elapsedMs >= MAXIMUM_RESULT_MS) {
      throw exhaustiveError(
        "SQL_CONTRACT_EXHAUSTIVE_TIMEOUT",
        `current-source exhaustive verification took ${elapsedMs} ms`,
      );
    }
    return {
      inventory,
      manifest_inventory: {
        goose_statement_blocks: inventory.goose_statement_blocks,
      },
      shard_totals: shardTotals,
      real_parse_attempts: realParseAttempts,
      owning_code_failures: owningCodeFailures,
      synthetic_document_attempts: syntheticDocumentAttempts,
      mutation_family_totals: mutationFamilyTotals,
      stable_code_totals: stableCodeTotals,
      elapsed_ms: elapsedMs,
      cleanup: currentCleanup(records, joined),
    };
  } catch (error) {
    caughtError = error;
    await Promise.all(records
      .filter((record) => !joined.has(record.shardIndex))
      .map((record) => record.worker.terminate()));
    await Promise.allSettled(records.map((record) => record.outcome));
    error.cleanup = currentCleanup(records, joined);
    throw error;
  } finally {
    if (watchdog !== undefined) clearTimeout(watchdog);
    if (caughtError) caughtError.watchdog_cleared = true;
  }
}
