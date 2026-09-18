import type {
  ImportSnapshotSelection,
  SourceEvidenceRow,
} from "./import-snapshot.js";

export type SourceSkuMappingTarget =
  | "display_name"
  | "item_code"
  | "barcode"
  | "brand"
  | "category"
  | "pack_size"
  | "unit"
  | "mrp_paise"
  | "selling_price_paise"
  | "stock_quantity"
  | "tax_hints"
  | "active_marker"
  | "image_reference";

export type SourceSkuMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion: number;
  confirmationState: "human_confirmed";
  importSnapshot: Readonly<{
    snapshotId: string;
    version: number;
    sourceShapeHash: string;
  }>;
  sourceShape: Readonly<{
    sheetName: string;
    headerRowNumber: number;
    headers: readonly string[];
  }>;
  sourceProductIdentity: Readonly<{
    sourceHeader: string;
    mappedFact: "item_code" | "barcode" | "source_field";
  }>;
  mappings: readonly Readonly<{
    sourceHeader: string;
    targetField: SourceSkuMappingTarget | null;
    ignored: boolean;
  }>[];
}>;

export type SourceSkuIssue = Readonly<{
  code: string;
  field: string;
  message: string;
}>;

export type MaterializedSourceSku = Readonly<{
  sourceRowNumber: number;
  sourceRowHash: string;
  status: "ready" | "error";
  sourceFacts: Readonly<{
    sourceProductIdentity: string | null;
    itemCode: string | null;
    barcode: string | null;
    rawName: string | null;
    mrp: string | null;
    sellingPrice: string | null;
    stock: string | null;
  }>;
  presentationEvidence: Readonly<{
    brand: string | null;
    category: string | null;
    packSize: string | null;
    unit: string | null;
  }>;
  normalized: Readonly<{
    itemCode: string | null;
    barcode: string | null;
    rawName: string | null;
    mrpPaise: number | null;
    sellingPricePaise: number | null;
    stockQuantity: number | null;
    onlineStockQuantity: number | null;
  }>;
  errors: readonly SourceSkuIssue[];
  warnings: readonly SourceSkuIssue[];
}>;

export type SourceSkuMaterialization = Readonly<{
  mappingProfileId: string;
  mappingProfileVersion: number;
  importSnapshotId: string;
  importSnapshotVersion: number;
  sourceShapeHash: string;
  summary: Readonly<{
    total: number;
    ready: number;
    errors: number;
    warnings: number;
  }>;
  reconciliation: Readonly<{
    detected: number;
    parseValid: number;
    parserError: number;
    materialized: number;
    ready: number;
    errors: number;
  }>;
  rows: readonly MaterializedSourceSku[];
}>;

export function materializeSourceSkuEvidence(
  profile: SourceSkuMappingProfile,
  selection: ImportSnapshotSelection,
  evidence: readonly SourceEvidenceRow[],
): SourceSkuMaterialization {
  const columns = columnIndexes(profile);
  const identityIndex = profile.sourceShape.headers.indexOf(
    profile.sourceProductIdentity.sourceHeader,
  );
  const prepared = evidence.map((row) =>
    prepareRow(row, columns, identityIndex),
  );
  const identityRows = new Map<string, number[]>();

  for (const [rowIndex, row] of prepared.entries()) {
    if (row.identity === null) continue;
    const matchingRows = identityRows.get(row.identity) ?? [];
    matchingRows.push(rowIndex);
    identityRows.set(row.identity, matchingRows);
  }
  for (const matchingRows of identityRows.values()) {
    if (matchingRows.length < 2) continue;
    for (const rowIndex of matchingRows) {
      prepared[rowIndex]!.errors.push({
        code: "catalog_import.duplicate_identity",
        field: "sourceProductIdentity",
        message: "This source product identity appears on more than one row. Review the duplicate rows before importing.",
      });
    }
  }

  const rows = prepared.map((row) => {
    const { identity: _identity, errors, ...visible } = row;
    return {
      ...visible,
      status: errors.length === 0 ? "ready" as const : "error" as const,
      errors,
    };
  });
  const ready = rows.filter((row) => row.status === "ready").length;
  const errors = rows.length - ready;
  const warnings = rows.reduce((total, row) => total + row.warnings.length, 0);
  if (
    evidence.length !== selection.counts.detected ||
    ready + errors !== selection.counts.detected
  ) {
    throw new Error("Import Snapshot source evidence does not reconcile with materialized Source SKUs.");
  }

  return {
    mappingProfileId: profile.mappingProfileId,
    mappingProfileVersion: profile.profileVersion,
    importSnapshotId: profile.importSnapshot.snapshotId,
    importSnapshotVersion: profile.importSnapshot.version,
    sourceShapeHash: profile.importSnapshot.sourceShapeHash,
    summary: {
      total: rows.length,
      ready,
      errors,
      warnings,
    },
    reconciliation: {
      detected: selection.counts.detected,
      parseValid: selection.counts.parseValid,
      parserError: selection.counts.parserError,
      materialized: rows.length,
      ready,
      errors,
    },
    rows,
  };
}

type PreparedRow = Omit<MaterializedSourceSku, "status"> & {
  errors: SourceSkuIssue[];
  warnings: SourceSkuIssue[];
  identity: string | null;
};

type ColumnIndexes = Readonly<{
  itemCode?: number;
  barcode?: number;
  displayName?: number;
  brand?: number;
  category?: number;
  packSize?: number;
  unit?: number;
  mrp?: number;
  sellingPrice?: number;
  stock?: number;
}>;

function prepareRow(
  row: SourceEvidenceRow,
  columns: ColumnIndexes,
  identityIndex: number,
): PreparedRow {
  const sourceFacts = {
    sourceProductIdentity: sourceValue(row.values, identityIndex),
    itemCode: sourceValue(row.values, columns.itemCode),
    barcode: sourceValue(row.values, columns.barcode),
    rawName: sourceValue(row.values, columns.displayName),
    mrp: sourceValue(row.values, columns.mrp),
    sellingPrice: sourceValue(row.values, columns.sellingPrice),
    stock: sourceValue(row.values, columns.stock),
  };
  const presentationEvidence = {
    brand: sourceValue(row.values, columns.brand),
    category: sourceValue(row.values, columns.category),
    packSize: sourceValue(row.values, columns.packSize),
    unit: sourceValue(row.values, columns.unit),
  };
  const errors: SourceSkuIssue[] = row.issues.map((issue) => ({
    code: issue.code,
    field: "sourceRow",
    message: issue.message,
  }));
  const warnings: SourceSkuIssue[] = [];
  const identity = normalizedText(sourceFacts.sourceProductIdentity);
  if (identity === null) {
    errors.push({
      code: "catalog_import.missing_required_field",
      field: "sourceProductIdentity",
      message: "This source row has no value in the chosen product identifier column.",
    });
  }

  const rawName = normalizedText(sourceFacts.rawName);
  if (rawName === null) {
    errors.push({
      code: "catalog_import.missing_required_field",
      field: "displayName",
      message: "A product name is required for this Source SKU.",
    });
  }

  const sellingPricePaise = parseMoneyField(
    sourceFacts.sellingPrice,
    true,
    "sellingPrice",
    errors,
  );
  const mrpPaise = parseMoneyField(sourceFacts.mrp, false, "mrp", errors);
  if (
    sellingPricePaise !== null &&
    mrpPaise !== null &&
    sellingPricePaise > mrpPaise
  ) {
    errors.push({
      code: "catalog_import.price_above_mrp",
      field: "sellingPrice",
      message: "Selling price cannot be higher than MRP.",
    });
  }

  const stockQuantity = parseStockField(sourceFacts.stock, errors);
  const onlineStockQuantity =
    stockQuantity === null ? null : Math.max(stockQuantity, 0);
  if (stockQuantity !== null && stockQuantity < 0) {
    warnings.push({
      code: "catalog_import.negative_stock_clamped",
      field: "stock",
      message: "The source stock is retained, while online availability is set to zero.",
    });
  }

  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceRowHash: row.rowHash,
    sourceFacts,
    presentationEvidence: {
      brand: normalizedText(sourceValue(row.values, columns.brand)),
      category: normalizedText(sourceValue(row.values, columns.category)),
      packSize: normalizedText(sourceValue(row.values, columns.packSize)),
      unit: normalizedText(sourceValue(row.values, columns.unit)),
    },
    normalized: {
      itemCode: normalizedText(sourceFacts.itemCode),
      barcode: normalizedText(sourceFacts.barcode),
      rawName,
      mrpPaise,
      sellingPricePaise,
      stockQuantity,
      onlineStockQuantity,
    },
    warnings,
    errors,
    identity,
  };
}

function columnIndexes(profile: SourceSkuMappingProfile): ColumnIndexes {
  const indexes: Partial<Record<keyof ColumnIndexes, number>> = {};
  for (const mapping of profile.mappings) {
    if (mapping.ignored || mapping.targetField === null) continue;
    const index = profile.sourceShape.headers.indexOf(mapping.sourceHeader);
    if (index < 0) continue;
    switch (mapping.targetField) {
      case "item_code": indexes.itemCode = index; break;
      case "barcode": indexes.barcode = index; break;
      case "display_name": indexes.displayName = index; break;
      case "brand": indexes.brand = index; break;
      case "category": indexes.category = index; break;
      case "pack_size": indexes.packSize = index; break;
      case "unit": indexes.unit = index; break;
      case "mrp_paise": indexes.mrp = index; break;
      case "selling_price_paise": indexes.sellingPrice = index; break;
      case "stock_quantity": indexes.stock = index; break;
    }
  }
  return indexes;
}

function sourceValue(
  values: readonly string[],
  index: number | undefined,
): string | null {
  return index === undefined || index < 0 ? null : values[index] ?? "";
}

function normalizedText(value: string | null): string | null {
  if (value === null) return null;
  const normalized = value.trim();
  return normalized.length === 0 ? null : normalized;
}

function parseMoneyField(
  raw: string | null,
  required: boolean,
  field: "mrp" | "sellingPrice",
  errors: SourceSkuIssue[],
): number | null {
  if (raw === null || raw.trim().length === 0) {
    if (required) {
      errors.push({
        code: "catalog_import.missing_price",
        field,
        message: "A selling price is required for this Source SKU.",
      });
    }
    return null;
  }
  const parsed = parseMoney(raw);
  if (parsed === null || parsed <= 0) {
    errors.push({
      code: "catalog_import.missing_price",
      field,
      message: `${field === "mrp" ? "MRP" : "Selling price"} must be a positive amount with no more than two non-zero decimal places.`,
    });
    return null;
  }
  return parsed;
}

function parseMoney(value: string): number | null {
  const match = value.trim().match(/^([+-]?)(\d+)(?:\.(\d+))?$/);
  if (!match) return null;
  const fraction = match[3] ?? "";
  if (fraction.length > 2 && /[^0]/.test(fraction.slice(2))) return null;
  const wholePaise = BigInt(match[2]!) * 100n;
  const fractionPaise = BigInt(
    fraction.slice(0, 2).padEnd(2, "0") || "0",
  );
  const amount = wholePaise + fractionPaise;
  const signedAmount = match[1] === "-" ? -amount : amount;
  if (
    signedAmount > BigInt(Number.MAX_SAFE_INTEGER) ||
    signedAmount < BigInt(Number.MIN_SAFE_INTEGER)
  ) return null;
  return Number(signedAmount);
}

function parseStockField(
  raw: string | null,
  errors: SourceSkuIssue[],
): number | null {
  if (raw === null || raw.trim().length === 0) {
    errors.push({
      code: "catalog_import.missing_stock",
      field: "stock",
      message: "A packaged stock quantity is required for this Source SKU.",
    });
    return null;
  }
  const match = raw.trim().match(/^([+-]?)(\d+)(?:\.(\d+))?$/);
  const fraction = match?.[3] ?? "";
  if (!match || /[^0]/.test(fraction)) {
    errors.push({
      code: "catalog_import.missing_stock",
      field: "stock",
      message: "Packaged stock must be a whole quantity; fractional or malformed values are not guessed.",
    });
    return null;
  }
  const whole = BigInt(match[2]!);
  const signedQuantity = match[1] === "-" ? -whole : whole;
  if (
    signedQuantity > BigInt(Number.MAX_SAFE_INTEGER) ||
    signedQuantity < BigInt(Number.MIN_SAFE_INTEGER)
  ) {
    errors.push({
      code: "catalog_import.missing_stock",
      field: "stock",
      message: "This stock quantity is outside the supported safe range.",
    });
    return null;
  }
  return Number(signedQuantity);
}
