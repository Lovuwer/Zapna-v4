import type { FastifyInstance } from "fastify";

type SourceSkuMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion: 1;
  confirmationState: "human_confirmed";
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
    targetField: string | null;
    ignored: boolean;
  }>[];
}>;

type SourceSkuProfileLookup = (input: Readonly<{
  mappingProfileId: string;
  storeId: string;
  outletId: string;
}>) => SourceSkuMappingProfile | null;

type SourceSkuPreviewParams = Readonly<{
  storeId: string;
  outletId: string;
}>;

type SourceSkuPreviewRequest = Readonly<{
  mappingProfileId?: unknown;
  rows?: unknown;
}>;

type SourceSkuPreviewInputRow = Readonly<{
  sourceRowNumber: number;
  values: readonly string[];
}>;

type SourceSkuIssue = Readonly<{
  code: string;
  field: string;
  message: string;
}>;

type SourceSkuFacts = Readonly<{
  sourceProductIdentity: string | null;
  itemCode: string | null;
  barcode: string | null;
  rawName: string | null;
  mrp: string | null;
  sellingPrice: string | null;
  stock: string | null;
}>;

type SourceSkuNormalized = Readonly<{
  itemCode: string | null;
  barcode: string | null;
  rawName: string | null;
  mrpPaise: number | null;
  sellingPricePaise: number | null;
  stockQuantity: number | null;
  onlineStockQuantity: number | null;
}>;

type SourceSkuPreviewRow = Readonly<{
  sourceRowNumber: number;
  status: "ready" | "error";
  sourceFacts: SourceSkuFacts;
  normalized: SourceSkuNormalized;
  errors: readonly SourceSkuIssue[];
  warnings: readonly SourceSkuIssue[];
}>;

type SourceSkuPreviewResponse = Readonly<{
  mappingProfileId: string;
  summary: Readonly<{
    total: number;
    ready: number;
    errors: number;
    warnings: number;
  }>;
  rows: readonly SourceSkuPreviewRow[];
}>;

const MAX_PREVIEW_ROWS = 50_000;

export function registerSourceSkuPreviewRoutes(
  app: FastifyInstance,
  getProfile: SourceSkuProfileLookup,
): void {
  app.post<{ Params: SourceSkuPreviewParams; Body: SourceSkuPreviewRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/source-sku-previews",
    async (request, reply) => {
      if (typeof request.body?.mappingProfileId !== "string" || request.body.mappingProfileId.trim().length === 0) {
        return reply.code(400).send({
          code: "source_sku.mapping_profile_required",
          title: "Choose a confirmed mapping profile before previewing Source SKUs.",
        });
      }

      const profile = getProfile({
        mappingProfileId: request.body.mappingProfileId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
      });
      if (!profile) {
        return reply.code(404).send({
          code: "source_sku.mapping_profile_not_found",
          title: "The confirmed mapping profile was not found for this store and outlet.",
        });
      }

      const rows = parsePreviewRows(request.body?.rows, profile.sourceShape.headers.length);
      if (!rows) {
        return reply.code(400).send({
          code: "source_sku.invalid_rows",
          title: "Choose a valid product table before previewing Source SKUs.",
        });
      }

      return reply.send(createPreview(profile, rows));
    },
  );
}

function parsePreviewRows(input: unknown, columnCount: number): readonly SourceSkuPreviewInputRow[] | null {
  if (!Array.isArray(input) || input.length === 0 || input.length > MAX_PREVIEW_ROWS) return null;

  const rows: SourceSkuPreviewInputRow[] = [];
  for (const rawRow of input) {
    if (!isRecord(rawRow) || typeof rawRow.sourceRowNumber !== "number" || !Number.isSafeInteger(rawRow.sourceRowNumber) || rawRow.sourceRowNumber < 1) return null;
    if (!Array.isArray(rawRow.values) || rawRow.values.length > columnCount) return null;

    const values: string[] = [];
    for (let columnIndex = 0; columnIndex < columnCount; columnIndex += 1) {
      const rawValue = rawRow.values[columnIndex];
      if (rawValue === undefined || rawValue === null) {
        values.push("");
      } else if (typeof rawValue === "string" || typeof rawValue === "number" || typeof rawValue === "boolean") {
        values.push(String(rawValue));
      } else {
        return null;
      }
    }
    rows.push({ sourceRowNumber: rawRow.sourceRowNumber, values });
  }
  return rows;
}

function createPreview(
  profile: SourceSkuMappingProfile,
  rows: readonly SourceSkuPreviewInputRow[],
): SourceSkuPreviewResponse {
  const columns = columnIndexes(profile);
  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  const prepared = rows.map((row) => prepareRow(row, columns, identityIndex));
  const identityRows = new Map<string, number[]>();

  for (const [rowIndex, row] of prepared.entries()) {
    const identity = row.identity;
    if (identity === null) continue;
    const matchingRows = identityRows.get(identity) ?? [];
    matchingRows.push(rowIndex);
    identityRows.set(identity, matchingRows);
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

  const previewRows = prepared.map((row) => {
    const { identity: _identity, errors, ...visibleRow } = row;
    return {
      ...visibleRow,
      status: errors.length === 0 ? "ready" : "error",
      errors,
    } satisfies SourceSkuPreviewRow;
  });
  const warningCount = previewRows.reduce((total, row) => total + row.warnings.length, 0);

  return {
    mappingProfileId: profile.mappingProfileId,
    summary: {
      total: previewRows.length,
      ready: previewRows.filter((row) => row.status === "ready").length,
      errors: previewRows.filter((row) => row.status === "error").length,
      warnings: warningCount,
    },
    rows: previewRows,
  };
}

type PreparedSourceSkuRow = {
  sourceRowNumber: number;
  sourceFacts: SourceSkuFacts;
  normalized: SourceSkuNormalized;
  warnings: SourceSkuIssue[];
  errors: SourceSkuIssue[];
  identity: string | null;
};

type ColumnIndexes = Readonly<{
  itemCode: number | undefined;
  barcode: number | undefined;
  displayName: number | undefined;
  mrp: number | undefined;
  sellingPrice: number | undefined;
  stock: number | undefined;
}>;

function prepareRow(
  row: SourceSkuPreviewInputRow,
  columns: ColumnIndexes,
  identityIndex: number,
): PreparedSourceSkuRow {
  const sourceFacts: SourceSkuFacts = {
    sourceProductIdentity: sourceValue(row.values, identityIndex),
    itemCode: sourceValue(row.values, columns.itemCode),
    barcode: sourceValue(row.values, columns.barcode),
    rawName: sourceValue(row.values, columns.displayName),
    mrp: sourceValue(row.values, columns.mrp),
    sellingPrice: sourceValue(row.values, columns.sellingPrice),
    stock: sourceValue(row.values, columns.stock),
  };
  const errors: SourceSkuIssue[] = [];
  const warnings: SourceSkuIssue[] = [];

  const identity = sourceValue(row.values, identityIndex);
  if (identity === null || identity.trim().length === 0) {
    errors.push({
      code: "catalog_import.missing_required_field",
      field: "sourceProductIdentity",
      message: "This row has no value in the chosen product identifier column.",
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

  const sellingPricePaise = parseMoneyField(sourceFacts.sellingPrice, true, "sellingPrice", errors);
  const mrpPaise = parseMoneyField(sourceFacts.mrp, false, "mrp", errors);
  if (sellingPricePaise !== null && mrpPaise !== null && sellingPricePaise > mrpPaise) {
    errors.push({
      code: "catalog_import.price_above_mrp",
      field: "sellingPrice",
      message: "Selling price cannot be higher than MRP.",
    });
  }

  const stockQuantity = parseStockField(sourceFacts.stock, errors);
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
    sourceFacts,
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
    identity: normalizedText(identity),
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
  const fractionPaise = BigInt(fraction.slice(0, 2).padEnd(2, "0") || "0");
  const amount = wholePaise + fractionPaise;
  const signedAmount = match[1] === "-" ? -amount : amount;
  if (signedAmount > BigInt(Number.MAX_SAFE_INTEGER) || signedAmount < BigInt(Number.MIN_SAFE_INTEGER)) return null;
  return Number(signedAmount);
}

function parseStockField(raw: string | null, errors: SourceSkuIssue[]): number | null {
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

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
