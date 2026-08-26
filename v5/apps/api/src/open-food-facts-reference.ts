import { createReadStream } from "node:fs";
import { mkdir, rename, rm } from "node:fs/promises";
import { basename, dirname } from "node:path";
import { createGunzip } from "node:zlib";
import { createInterface } from "node:readline";
import { DatabaseSync } from "node:sqlite";

const DATA_SOURCE = "Open Food Facts";
const DATA_LICENSE = "ODbL-1.0";
const IMAGE_LICENSE = "CC-BY-SA-3.0";
const ATTRIBUTION = "Open Food Facts contributors";

export type OpenFoodFactsReferenceCandidate = Readonly<{
  gtin: string;
  name?: string;
  brand?: string;
  quantity?: string;
  productUrl?: string;
  image?: Readonly<{
    url: string;
    source: typeof DATA_SOURCE;
    license: typeof IMAGE_LICENSE;
  }>;
  provenance: Readonly<{
    source: typeof DATA_SOURCE;
    sourceRecordId: string;
    dataLicense: typeof DATA_LICENSE;
    attribution: typeof ATTRIBUTION;
  }>;
}>;

export type GtinReferenceLookup = {
  lookupByGtin(gtin: string): OpenFoodFactsReferenceCandidate | undefined;
  close(): void;
};

export type PrepareOpenFoodFactsReferenceIndexResult = Readonly<{
  importedCount: number;
  skippedCount: number;
}>;

type PrepareOptions = Readonly<{
  sourcePath: string | URL;
  indexPath: string;
}>;

type ReferenceRow = {
  normalized_gtin: string;
  source_record_id: string;
  product_name: string | null;
  brand: string | null;
  quantity: string | null;
  product_url: string | null;
  image_url: string | null;
  data_source: typeof DATA_SOURCE;
  data_license: typeof DATA_LICENSE;
  image_license: typeof IMAGE_LICENSE;
  attribution: typeof ATTRIBUTION;
};

export async function prepareOpenFoodFactsReferenceIndex(
  options: PrepareOptions,
): Promise<PrepareOpenFoodFactsReferenceIndexResult> {
  await mkdir(dirname(options.indexPath), { recursive: true });
  const temporaryIndexPath = `${options.indexPath}.preparing-${process.pid}`;
  await rm(temporaryIndexPath, { force: true });

  const database = new DatabaseSync(temporaryIndexPath);
  let importedCount = 0;
  let skippedCount = 0;

  try {
    database.exec(`
      CREATE TABLE open_food_facts_references (
        normalized_gtin TEXT PRIMARY KEY,
        source_record_id TEXT NOT NULL,
        product_name TEXT,
        brand TEXT,
        quantity TEXT,
        product_url TEXT,
        image_url TEXT,
        data_source TEXT NOT NULL,
        data_license TEXT NOT NULL,
        image_license TEXT NOT NULL,
        attribution TEXT NOT NULL
      ) STRICT;
    `);
    const insert = database.prepare(`
      INSERT INTO open_food_facts_references (
        normalized_gtin,
        source_record_id,
        product_name,
        brand,
        quantity,
        product_url,
        image_url,
        data_source,
        data_license,
        image_license,
        attribution
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
      ON CONFLICT(normalized_gtin) DO UPDATE SET
        source_record_id = excluded.source_record_id,
        product_name = excluded.product_name,
        brand = excluded.brand,
        quantity = excluded.quantity,
        product_url = excluded.product_url,
        image_url = excluded.image_url,
        data_source = excluded.data_source,
        data_license = excluded.data_license,
        image_license = excluded.image_license,
        attribution = excluded.attribution
    `);

    let headers: string[] | undefined;
    database.exec("BEGIN IMMEDIATE");
    for await (const line of exportLines(options.sourcePath)) {
      if (headers === undefined) {
        headers = line.replace(/^\uFEFF/, "").split("\t");
        if (!headers.includes("code")) {
          throw new Error("Open Food Facts export is missing the required code column.");
        }
        continue;
      }
      if (line.length === 0) continue;

      const values = line.split("\t");
      const record = Object.fromEntries(headers.map((header, index) => [header, values[index] ?? ""]));
      const normalizedGtin = normalizeTrustworthyGtin(record.code ?? "");
      if (normalizedGtin === undefined) {
        skippedCount += 1;
        continue;
      }

      insert.run(
        normalizedGtin,
        record.code!.trim(),
        optionalValue(record.product_name),
        optionalValue(record.brands),
        optionalValue(record.quantity),
        optionalValue(record.url),
        optionalValue(record.image_front_url),
        DATA_SOURCE,
        DATA_LICENSE,
        IMAGE_LICENSE,
        ATTRIBUTION,
      );
      importedCount += 1;
    }
    if (headers === undefined) throw new Error("Open Food Facts export is empty.");
    database.exec("COMMIT");
  } catch (error) {
    try {
      database.exec("ROLLBACK");
    } catch {
      // The import can fail before the transaction starts.
    }
    throw error;
  } finally {
    database.close();
  }

  try {
    await rename(temporaryIndexPath, options.indexPath);
  } catch (error) {
    await rm(temporaryIndexPath, { force: true });
    throw error;
  }
  return { importedCount, skippedCount };
}

export function openOpenFoodFactsReferenceIndex(indexPath: string): GtinReferenceLookup {
  const database = new DatabaseSync(indexPath, { readOnly: true });
  const findReferenceByNormalizedGtin = database.prepare(`
    SELECT
      normalized_gtin,
      source_record_id,
      product_name,
      brand,
      quantity,
      product_url,
      image_url,
      data_source,
      data_license,
      image_license,
      attribution
    FROM open_food_facts_references
    WHERE normalized_gtin = ?
  `);

  return {
    lookupByGtin(gtin) {
      const normalizedGtin = normalizeTrustworthyGtin(gtin);
      if (normalizedGtin === undefined) return undefined;
      const row = findReferenceByNormalizedGtin.get(normalizedGtin) as ReferenceRow | undefined;
      return row === undefined ? undefined : toCandidate(row);
    },
    close() {
      database.close();
    },
  };
}

function toCandidate(row: ReferenceRow): OpenFoodFactsReferenceCandidate {
  return {
    gtin: row.normalized_gtin,
    ...(row.product_name === null ? {} : { name: row.product_name }),
    ...(row.brand === null ? {} : { brand: row.brand }),
    ...(row.quantity === null ? {} : { quantity: row.quantity }),
    ...(row.product_url === null ? {} : { productUrl: row.product_url }),
    ...(row.image_url === null
      ? {}
      : {
          image: {
            url: row.image_url,
            source: row.data_source,
            license: row.image_license,
          },
        }),
    provenance: {
      source: row.data_source,
      sourceRecordId: row.source_record_id,
      dataLicense: row.data_license,
      attribution: row.attribution,
    },
  };
}

async function* exportLines(sourcePath: string | URL): AsyncGenerator<string> {
  const sourceName = sourcePath instanceof URL ? basename(sourcePath.pathname) : basename(sourcePath);
  const file = createReadStream(sourcePath);
  const input = sourceName.endsWith(".gz") ? file.pipe(createGunzip()) : file;
  const lines = createInterface({ input, crlfDelay: Infinity });
  for await (const line of lines) yield line;
}

function optionalValue(value: string | undefined): string | null {
  const trimmed = value?.trim();
  return trimmed ? trimmed : null;
}

function normalizeTrustworthyGtin(value: string): string | undefined {
  const digits = value.trim();
  if (!/^(?:\d{8}|\d{12}|\d{13}|\d{14})$/.test(digits)) return undefined;
  if (/^0+$/.test(digits)) return undefined;
  if (isRestrictedCirculationGtin(digits)) return undefined;

  const payload = digits.slice(0, -1);
  const expectedCheckDigit = Number(digits.at(-1));
  let sum = 0;
  for (let index = payload.length - 1, weight = 3; index >= 0; index -= 1, weight = weight === 3 ? 1 : 3) {
    sum += Number(payload[index]) * weight;
  }
  const actualCheckDigit = (10 - (sum % 10)) % 10;
  if (actualCheckDigit !== expectedCheckDigit) return undefined;
  return digits.padStart(14, "0");
}

function isRestrictedCirculationGtin(digits: string): boolean {
  if (digits.length === 8) return /^[02]/.test(digits);
  if (digits.length === 12) return /^[24]/.test(digits);
  if (digits.length === 13) return /^(?:02|04|2)/.test(digits);
  if (digits.length === 14) {
    return digits.startsWith("9") || /^(?:02|04|2)/.test(digits.slice(1));
  }
  return false;
}
