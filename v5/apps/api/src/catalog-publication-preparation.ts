import type { CatalogPublicationIssue } from "./catalog-state.js";

export type CatalogPublicationMappingProfile = Readonly<{
  mappingProfileId: string;
  sourceShape: Readonly<{
    sheetName: string;
    headerRowNumber: number;
    headers: readonly string[];
  }>;
  sourceProductIdentity: Readonly<{
    sourceHeader: string;
  }>;
  mappings: readonly Readonly<{
    sourceHeader: string;
    targetField: string | null;
    ignored: boolean;
  }>[];
}>;

export type CatalogPublicationInputRow = Readonly<{
  sourceRowNumber: number;
  values: readonly string[];
  rawValues: readonly string[];
  issueCodes: readonly string[];
}>;

export type CatalogPublicationPreparedRow = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  itemCode: string | null;
  barcode: string | null;
  sourceName: string | null;
  brand: string | null;
  rawName: string | null;
  rawCategory: string | null;
  rawMrp: string | null;
  rawSellingPrice: string | null;
  rawStock: string | null;
  mrpPaise: number | null;
  sellingPricePaise: number | null;
  stockQuantity: number | null;
  onlineStockQuantity: number | null;
  errors: readonly CatalogPublicationIssue[];
  warnings: readonly CatalogPublicationIssue[];
}>;

export function prepareCatalogPublicationRows(
  profile: CatalogPublicationMappingProfile,
  inputRows: readonly CatalogPublicationInputRow[],
): readonly CatalogPublicationPreparedRow[] | null {
  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  if (identityIndex < 0) return null;
  const columns = columnIndexes(profile);
  const prepared = inputRows.map((row) => prepareRow(row, columns, identityIndex));
  const identityRows = new Map<string, number[]>();
  for (const [index, row] of prepared.entries()) {
    if (!row.sourceProductIdentity) continue;
    const matches = identityRows.get(row.sourceProductIdentity) ?? [];
    matches.push(index);
    identityRows.set(row.sourceProductIdentity, matches);
  }

  for (const matches of identityRows.values()) {
    if (matches.length < 2) continue;
    for (const index of matches) {
      prepared[index]!.errors.push({
        code: "catalog_import.duplicate_identity",
        field: "sourceProductIdentity",
        message: "This source product identity appears on more than one row. Review the duplicate rows before importing.",
      });
    }
  }
  return prepared;
}

type MutablePreparedRow = Omit<CatalogPublicationPreparedRow, "errors" | "warnings"> & {
  errors: CatalogPublicationIssue[];
  warnings: CatalogPublicationIssue[];
};

function prepareRow(
  row: CatalogPublicationInputRow,
  columns: Readonly<{
    itemCode?: number;
    barcode?: number;
    displayName?: number;
    brand?: number;
    category?: number;
    mrp?: number;
    sellingPrice?: number;
    stock?: number;
  }>,
  identityIndex: number,
): MutablePreparedRow {
  const errors: CatalogPublicationIssue[] = [...new Set(row.issueCodes)].map((code) => ({
    code,
    field: "sourceRow",
    message: "The staged parser reported a blocking issue for this row. Review it before publication.",
  }));
  const warnings: CatalogPublicationIssue[] = [];
  const sourceProductIdentity = normalizedText(sourceValue(row.values, identityIndex));
  const itemCode = normalizedText(sourceValue(row.values, columns.itemCode));
  const barcode = normalizedText(sourceValue(row.values, columns.barcode));
  const sourceName = normalizedText(sourceValue(row.values, columns.displayName));
  const brand = normalizedText(sourceValue(row.values, columns.brand));
  const rawName = sourceValue(row.rawValues, columns.displayName);
  const rawCategory = sourceValue(row.rawValues, columns.category);
  const rawMrp = sourceValue(row.values, columns.mrp);
  const rawSellingPrice = sourceValue(row.values, columns.sellingPrice);
  const rawStock = sourceValue(row.values, columns.stock);

  if (!sourceProductIdentity) {
    errors.push({
      code: "catalog_import.missing_required_field",
      field: "sourceProductIdentity",
      message: "This row has no value in the chosen product identifier column.",
    });
  }
  if (!sourceName) {
    errors.push({
      code: "catalog_import.missing_required_field",
      field: "displayName",
      message: "A product name is required for this Source SKU.",
    });
  }

  const sellingPricePaise = parseMoneyField(rawSellingPrice, true, "sellingPrice", errors);
  const mrpPaise = parseMoneyField(rawMrp, false, "mrp", errors);
  if (sellingPricePaise !== null && mrpPaise !== null && sellingPricePaise > mrpPaise) {
    errors.push({
      code: "catalog_import.price_above_mrp",
      field: "sellingPrice",
      message: "Selling price cannot be higher than MRP.",
    });
  }

  const stockQuantity = parseStockField(rawStock, errors);
  const onlineStockQuantity = stockQuantity === null ? null : Math.max(stockQuantity, 0);
  if (stockQuantity !== null && stockQuantity < 0) {
    warnings.push({
      code: "catalog_import.negative_stock_clamped",
      field: "stock",
      message: "The source stock is retained, while online availability is set to zero.",
    });
  }

  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity,
    itemCode,
    barcode,
    sourceName,
    brand,
    rawName,
    rawCategory,
    rawMrp,
    rawSellingPrice,
    rawStock,
    mrpPaise,
    sellingPricePaise,
    stockQuantity,
    onlineStockQuantity,
    errors,
    warnings,
  };
}

function columnIndexes(profile: CatalogPublicationMappingProfile) {
  const indexes: {
    itemCode?: number;
    barcode?: number;
    displayName?: number;
    brand?: number;
    category?: number;
    mrp?: number;
    sellingPrice?: number;
    stock?: number;
  } = {};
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
      case "mrp_paise": indexes.mrp = index; break;
      case "selling_price_paise": indexes.sellingPrice = index; break;
      case "stock_quantity": indexes.stock = index; break;
    }
  }
  return indexes;
}

function sourceValue(values: readonly string[], index: number | undefined): string | null {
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
  errors: CatalogPublicationIssue[],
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
  const fractionPaise = BigInt(fraction.slice(0, 2).padEnd(2, "0") || "0");
  const amount = wholePaise + fractionPaise;
  const signedAmount = match[1] === "-" ? -amount : amount;
  if (signedAmount > BigInt(Number.MAX_SAFE_INTEGER) || signedAmount < BigInt(Number.MIN_SAFE_INTEGER)) return null;
  return Number(signedAmount);
}

function parseStockField(raw: string | null, errors: CatalogPublicationIssue[]): number | null {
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
  if (signedQuantity > BigInt(Number.MAX_SAFE_INTEGER) || signedQuantity < BigInt(Number.MIN_SAFE_INTEGER)) {
    errors.push({
      code: "catalog_import.missing_stock",
      field: "stock",
      message: "This stock quantity is outside the supported safe range.",
    });
    return null;
  }
  return Number(signedQuantity);
}
