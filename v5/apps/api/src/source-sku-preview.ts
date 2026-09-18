import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import {
  ImportModuleConflict,
  ImportModuleNotFound,
  InvalidImportSelection,
  type ImportModule,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";
import {
  bindCurrentSourceColumns,
  hasStrongCommerceTypeDrift,
  hasStrongIdentityDrift,
  inferredSourceHeaderRowNumber,
  sameSourceColumns,
} from "./source-column-shape.js";
import type { SourceSkuMappingProfile as BoundSourceSkuMappingProfile } from "./source-sku-materialization.js";

type SourceSkuMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion: 1;
  confirmationState: "human_confirmed";
  importSnapshot?: Readonly<{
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
    targetField: string | null;
    ignored: boolean;
  }>[];
}>;

type SourceSkuProfileLookup = (input: Readonly<{
  mappingProfileId: string;
  storeId: string;
  outletId: string;
}>) => SourceSkuMappingProfile | null | Promise<SourceSkuMappingProfile | null>;

type SourceSkuPreviewParams = Readonly<{
  storeId: string;
  outletId: string;
}>;

type SourceSkuPreviewRequest = Readonly<{
  mappingProfileId?: unknown;
  importSnapshotId?: unknown;
  importSnapshotVersion?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
  pageSize?: unknown;
  cursor?: unknown;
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

type SourceSkuPreviewDataset = Readonly<{
  mappingProfileId: string;
  summary: Readonly<{
    total: number;
    ready: number;
    errors: number;
    warnings: number;
  }>;
  rows: readonly SourceSkuPreviewRow[];
}>;

export type SourceSkuPreviewParseRunSummary = Readonly<{
  parseRunId: string;
  version: number;
  state: string;
  stagedRowCount?: number;
  createdAt: string;
}>;

export type SourceSkuPreviewStagedRow = Readonly<{
  stagedRowId: string;
  sourceSheetName: string;
  sourceColumns: readonly string[];
  rowNumber: number;
  rowHash: string;
  normalizedValues: Readonly<Record<string, string>>;
  rawValues?: Readonly<Record<string, string>>;
  issueCodes: readonly string[];
}>;

export type SourceSkuPreviewBackendProblem = Readonly<{
  statusCode: 401 | 403 | 404 | 409 | 503;
  code: string;
  title: string;
}>;

type SourceSkuPreviewBackendFailure = Readonly<{
  ok: false;
  problem: SourceSkuPreviewBackendProblem;
}>;

export type SourceSkuPreviewBackendResult<T> =
  | Readonly<{ ok: true; data: T }>
  | SourceSkuPreviewBackendFailure;

export type SourceSkuPreviewBackend = Readonly<{
  readParseRunSummary(input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    headers: IncomingHttpHeaders;
  }>): Promise<SourceSkuPreviewBackendResult<SourceSkuPreviewParseRunSummary>>;
  listParseRows(input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    pageSize: number;
    cursor?: string;
    includeRaw?: boolean;
    headers: IncomingHttpHeaders;
  }>): Promise<SourceSkuPreviewBackendResult<Readonly<{
    items: readonly SourceSkuPreviewStagedRow[];
    nextCursor?: string;
  }>>>;
}>;

const MAX_PREVIEW_ROWS = 50_000;
const STAGED_PAGE_SIZE = 100;
const MAX_STAGED_PAGES = Math.ceil(MAX_PREVIEW_ROWS / STAGED_PAGE_SIZE) + 1;
const MAX_RESPONSE_PAGE_SIZE = 100;
const SOURCE_SKU_BACKEND_DECORATOR = "sourceSkuPreviewBackend";
const SOURCE_SKU_MAPPING_TARGETS = new Set([
  "display_name",
  "item_code",
  "barcode",
  "brand",
  "category",
  "pack_size",
  "unit",
  "mrp_paise",
  "selling_price_paise",
  "stock_quantity",
  "tax_hints",
  "active_marker",
  "image_reference",
]);

export function decorateSourceSkuPreviewBackend(
  app: FastifyInstance,
  backend: SourceSkuPreviewBackend | undefined,
): void {
  app.decorate(SOURCE_SKU_BACKEND_DECORATOR, backend ?? null);
}

export function registerSourceSkuPreviewRoutes(
  app: FastifyInstance,
  getProfile: SourceSkuProfileLookup,
  importModule?: ImportModule,
  authorityProvider?: PilotAuthorityProvider,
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

      const profile = await getProfile({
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

      const hasSnapshotCoordinates = request.body.importSnapshotId !== undefined ||
        request.body.importSnapshotVersion !== undefined;
      const snapshotCoordinates = parseImportSnapshotCoordinates(request.body);
      if (hasSnapshotCoordinates && snapshotCoordinates === null) {
        return reply.code(400).send({
          code: "source_sku.import_snapshot_required",
          title: "Use the current Import Snapshot revision when materializing Source SKUs.",
        });
      }
      if (snapshotCoordinates !== null) {
        if (!importModule || !authorityProvider) {
          return reply.code(503).send({
            code: "source_sku.import_snapshot_unavailable",
            title: "Durable Source SKU materialization is unavailable.",
          });
        }
        if (!isBoundSourceSkuMappingProfile(profile)) {
          return reply.code(409).send({
            code: "source_sku.mapping_profile_not_snapshot_bound",
            title: "Confirm this Import Snapshot Mapping Profile before materializing Source SKUs.",
          });
        }
        if (
          profile.importSnapshot.snapshotId !== snapshotCoordinates.importSnapshotId ||
          profile.importSnapshot.version !== snapshotCoordinates.importSnapshotVersion
        ) {
          return reply.code(409).send({
            code: "mapping.profile_snapshot_mismatch",
            title: "The confirmed Mapping Profile belongs to a different Import Snapshot revision.",
          });
        }
        let authority;
        try {
          authority = await authorityProvider();
        } catch {
          authority = null;
        }
        if (!authority) {
          return reply.code(503).send({
            code: "source_sku.import_snapshot_authority_unavailable",
            title: "The server-owned pilot store context is unavailable.",
          });
        }
        if (authority.storeId !== request.params.storeId || authority.outletId !== request.params.outletId) {
          return reply.code(403).send({
            code: "auth.scope_forbidden",
            title: "This Import Snapshot belongs to a different store or outlet.",
          });
        }
        try {
          const materialized = await importModule.materializeSourceSkus({
            authority,
            snapshotId: snapshotCoordinates.importSnapshotId,
            expectedVersion: snapshotCoordinates.importSnapshotVersion,
            mappingProfile: profile,
          });
          if (snapshotCoordinates.offset > materialized.rows.length) {
            return reply.code(400).send({
              code: "source_sku.invalid_cursor",
              title: "Refresh the Source SKU preview before requesting another page.",
            });
          }
          const end = Math.min(
            snapshotCoordinates.offset + snapshotCoordinates.pageSize,
            materialized.rows.length,
          );
          const nextCursor = end < materialized.rows.length ? encodeCursor(end) : undefined;
          return reply.send({
            ...materialized,
            rows: materialized.rows.slice(snapshotCoordinates.offset, end),
            page: {
              pageSize: snapshotCoordinates.pageSize,
              ...(nextCursor ? { nextCursor } : {}),
            },
          });
        } catch (error) {
          if (error instanceof ImportModuleNotFound) {
            return reply.code(404).send({
              code: "import_snapshot.not_found",
              title: "The Import Snapshot was not found for this store and outlet.",
            });
          }
          if (error instanceof ImportModuleConflict) {
            return reply.code(409).send({ code: error.code, title: error.message });
          }
          if (error instanceof InvalidImportSelection) {
            return reply.code(422).send({ code: error.code, title: error.message });
          }
          throw error;
        }
      }

      const coordinates = parsePreviewCoordinates(request.body);
      if (!coordinates) {
        return reply.code(400).send({
          code: "source_sku.parse_run_required",
          title: "Use the staged parse run for this upload before previewing Source SKUs.",
        });
      }

      const backend = readDecoratedBackend(app);
      if (!backend) {
        return reply.code(503).send({
          code: "system.dependency_unready",
          title: "The staged inventory service is unavailable.",
        });
      }

      const backendInput = {
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        parseRunId: coordinates.parseRunId,
        headers: request.headers,
      };
      const summary = await readStagedSummary(backend, backendInput);
      if (!summary.ok) {
        return reply.code(summary.problem.statusCode).send({
          code: summary.problem.code,
          title: summary.problem.title,
        });
      }
      if (summary.data.version !== coordinates.parseRunVersion) {
        return reply.code(409).send({
          code: "source_sku.parse_run_version_mismatch",
          title: "The staged inventory changed. Refresh the import before previewing Source SKUs.",
        });
      }
      if (summary.data.state !== "staged") {
        return reply.code(409).send({
          code: "source_sku.parse_run_not_staged",
          title: "The inventory parse is not in a staged state yet.",
        });
      }

      const staged = await loadStagedRows(backend, backendInput, summary.data);
      if (!staged.ok) {
        return reply.code(staged.problem.statusCode).send({
          code: staged.problem.code,
          title: staged.problem.title,
        });
      }

      const rows = staged.rows
        .filter((row) => row.sourceSheetName === profile.sourceShape.sheetName);
      const currentSourceColumns = rows[0]?.sourceColumns;
      if (!currentSourceColumns) return reply.code(409).send(mappingDriftProblem());
      if (inferredSourceHeaderRowNumber(rows) !== profile.sourceShape.headerRowNumber) {
        return reply.code(409).send(mappingDriftProblem());
      }
      if (rows.some((row) => !sameSourceColumns(row.sourceColumns, currentSourceColumns))) {
        return reply.code(409).send(mappingDriftProblem());
      }
      const binding = bindCurrentSourceColumns(
        profile.sourceShape.headers,
        relevantSourceHeaders(profile),
        currentSourceColumns,
      );
      if (!binding.ok) return reply.code(409).send(mappingDriftProblem());
      const reboundRows = rows.map((row) => stagedRowToPreviewRow(row, binding.profileColumnIndexes));
      if (reboundRows.some((row) => row === null)) {
        return reply.code(503).send({
          code: "contract.incompatible",
          title: "The staged inventory rows are not compatible with the confirmed mapping.",
        });
      }
      const previewRows = reboundRows as SourceSkuPreviewInputRow[];
      if (hasStrongCommerceTypeDrift(profile, previewRows) || hasStrongIdentityDrift(profile, previewRows)) {
        return reply.code(409).send(mappingDriftProblem());
      }

      const preview = createPreview(profile, previewRows);
      if (coordinates.offset > preview.rows.length) {
        return reply.code(400).send({
          code: "source_sku.invalid_cursor",
          title: "Refresh the Source SKU preview before requesting another page.",
        });
      }
      const end = Math.min(coordinates.offset + coordinates.pageSize, preview.rows.length);
      const nextCursor = end < preview.rows.length ? encodeCursor(end) : undefined;

      return reply.send({
        mappingProfileId: preview.mappingProfileId,
        parseRunId: summary.data.parseRunId,
        parseRunVersion: summary.data.version,
        summary: preview.summary,
        rows: preview.rows.slice(coordinates.offset, end),
        page: {
          pageSize: coordinates.pageSize,
          ...(nextCursor ? { nextCursor } : {}),
        },
      });
    },
  );
}

type PreviewCoordinates = Readonly<{
  parseRunId: string;
  parseRunVersion: number;
  pageSize: number;
  offset: number;
}>;

type ImportSnapshotCoordinates = Readonly<{
  importSnapshotId: string;
  importSnapshotVersion: number;
  pageSize: number;
  offset: number;
}>;

function parseImportSnapshotCoordinates(
  input: SourceSkuPreviewRequest,
): ImportSnapshotCoordinates | null {
  if (typeof input.importSnapshotId !== "string" || input.importSnapshotId.trim().length === 0) return null;
  if (typeof input.importSnapshotVersion !== "number" || !Number.isSafeInteger(input.importSnapshotVersion) || input.importSnapshotVersion < 1) return null;
  const pageSize = input.pageSize === undefined ? MAX_RESPONSE_PAGE_SIZE : input.pageSize;
  if (typeof pageSize !== "number" || !Number.isSafeInteger(pageSize) || pageSize < 1 || pageSize > MAX_RESPONSE_PAGE_SIZE) return null;
  const offset = decodeCursor(input.cursor);
  if (offset === null) return null;
  return {
    importSnapshotId: input.importSnapshotId.trim(),
    importSnapshotVersion: input.importSnapshotVersion,
    pageSize,
    offset,
  };
}

function isBoundSourceSkuMappingProfile(
  profile: SourceSkuMappingProfile,
): profile is SourceSkuMappingProfile & BoundSourceSkuMappingProfile {
  return profile.importSnapshot !== undefined &&
    typeof profile.importSnapshot.snapshotId === "string" && profile.importSnapshot.snapshotId.length > 0 &&
    Number.isSafeInteger(profile.importSnapshot.version) && profile.importSnapshot.version > 0 &&
    /^sha256:[0-9a-f]{64}$/.test(profile.importSnapshot.sourceShapeHash) &&
    profile.mappings.every((mapping) =>
      mapping.targetField === null || SOURCE_SKU_MAPPING_TARGETS.has(mapping.targetField));
}

function parsePreviewCoordinates(input: SourceSkuPreviewRequest): PreviewCoordinates | null {
  if (typeof input.parseRunId !== "string" || input.parseRunId.trim().length === 0) return null;
  if (typeof input.parseRunVersion !== "number" || !Number.isSafeInteger(input.parseRunVersion) || input.parseRunVersion < 1) return null;
  const pageSize = input.pageSize === undefined ? MAX_RESPONSE_PAGE_SIZE : input.pageSize;
  if (typeof pageSize !== "number" || !Number.isSafeInteger(pageSize) || pageSize < 1 || pageSize > MAX_RESPONSE_PAGE_SIZE) return null;
  const offset = decodeCursor(input.cursor);
  if (offset === null) return null;
  return {
    parseRunId: input.parseRunId.trim(),
    parseRunVersion: input.parseRunVersion,
    pageSize,
    offset,
  };
}

function encodeCursor(offset: number): string {
  return `offset:${offset}`;
}

function decodeCursor(cursor: unknown): number | null {
  if (cursor === undefined) return 0;
  if (typeof cursor !== "string") return null;
  const match = /^offset:(0|[1-9][0-9]*)$/.exec(cursor);
  if (!match) return null;
  const offset = Number(match[1]);
  return Number.isSafeInteger(offset) && offset >= 0 ? offset : null;
}

function readDecoratedBackend(app: FastifyInstance): SourceSkuPreviewBackend | null {
  const decorated = app as FastifyInstance & Record<string, unknown>;
  const backend = decorated[SOURCE_SKU_BACKEND_DECORATOR];
  return backend && typeof backend === "object" ? backend as SourceSkuPreviewBackend : null;
}

type BackendInput = Readonly<{
  storeId: string;
  outletId: string;
  parseRunId: string;
  headers: IncomingHttpHeaders;
}>;

async function readStagedSummary(
  backend: SourceSkuPreviewBackend,
  input: BackendInput,
): Promise<SourceSkuPreviewBackendResult<SourceSkuPreviewParseRunSummary>> {
  let result: SourceSkuPreviewBackendResult<SourceSkuPreviewParseRunSummary>;
  try {
    result = await backend.readParseRunSummary(input);
  } catch {
    return backendUnavailable();
  }
  if (!result.ok) return result;
  const summary = result.data;
  if (
    summary.parseRunId !== input.parseRunId ||
    !Number.isSafeInteger(summary.version) ||
    summary.version < 1 ||
    (summary.stagedRowCount !== undefined &&
      (!Number.isSafeInteger(summary.stagedRowCount) || summary.stagedRowCount < 0 || summary.stagedRowCount > MAX_PREVIEW_ROWS))
  ) {
    return backendContractProblem();
  }
  return result;
}

type LoadedStagedRows =
  | Readonly<{
      ok: true;
      rows: readonly SourceSkuPreviewStagedRow[];
    }>
  | SourceSkuPreviewBackendFailure;

async function loadStagedRows(
  backend: SourceSkuPreviewBackend,
  input: BackendInput,
  summary: SourceSkuPreviewParseRunSummary,
): Promise<LoadedStagedRows> {
  const rows: SourceSkuPreviewStagedRow[] = [];
  const seenRowIds = new Set<string>();
  const seenCursors = new Set<string>();
  let cursor: string | undefined;
  for (let page = 0; page < MAX_STAGED_PAGES; page += 1) {
    let pageResult: Awaited<ReturnType<SourceSkuPreviewBackend["listParseRows"]>>;
    try {
      pageResult = await backend.listParseRows({
        ...input,
        pageSize: STAGED_PAGE_SIZE,
        ...(cursor ? { cursor } : {}),
      });
    } catch {
      return backendUnavailable();
    }
    if (!pageResult.ok) return pageResult;
    if (pageResult.data.items.length > STAGED_PAGE_SIZE) return backendContractProblem();

    for (const row of pageResult.data.items) {
      if (!validStagedRow(row) || seenRowIds.has(row.stagedRowId)) return backendContractProblem();
      seenRowIds.add(row.stagedRowId);
      rows.push(row);
      if (rows.length > MAX_PREVIEW_ROWS) return backendContractProblem();
    }

    const nextCursor = pageResult.data.nextCursor;
    if (nextCursor === undefined) {
      if (summary.stagedRowCount !== undefined && summary.stagedRowCount !== rows.length) return backendContractProblem();
      return { ok: true, rows };
    }
    if (typeof nextCursor !== "string" || nextCursor.trim().length === 0 || seenCursors.has(nextCursor)) {
      return backendContractProblem();
    }
    seenCursors.add(nextCursor);
    cursor = nextCursor;
  }
  return backendContractProblem();
}

function validStagedRow(row: SourceSkuPreviewStagedRow): boolean {
  if (
    typeof row.stagedRowId !== "string" || row.stagedRowId.length === 0 ||
    typeof row.sourceSheetName !== "string" || row.sourceSheetName.trim().length === 0 ||
    !Array.isArray(row.sourceColumns) || row.sourceColumns.some((column) => typeof column !== "string") ||
    !Number.isSafeInteger(row.rowNumber) || row.rowNumber < 1 ||
    typeof row.rowHash !== "string" || row.rowHash.length === 0 ||
    !isRecord(row.normalizedValues) || !Array.isArray(row.issueCodes)
  ) return false;
  return Object.entries(row.normalizedValues).every(([key, value]) => /^column:[1-9][0-9]*$/.test(key) && typeof value === "string") &&
    row.issueCodes.every((code) => typeof code === "string");
}

function stagedRowToPreviewRow(
  row: SourceSkuPreviewStagedRow,
  profileColumnIndexes: readonly number[],
): SourceSkuPreviewInputRow | null {
  const values: string[] = [];
  for (const currentColumnIndex of profileColumnIndexes) {
    if (currentColumnIndex < 0) {
      values.push("");
      continue;
    }
    const value = row.normalizedValues[`column:${currentColumnIndex + 1}`];
    if (value !== undefined && typeof value !== "string") return null;
    values.push(value ?? "");
  }
  return { sourceRowNumber: row.rowNumber, values };
}

function relevantSourceHeaders(profile: SourceSkuMappingProfile): readonly string[] {
  return [...new Set([
    profile.sourceProductIdentity.sourceHeader,
    ...profile.mappings
      .filter((mapping) => !mapping.ignored && mapping.targetField !== null)
      .map((mapping) => mapping.sourceHeader),
  ])];
}

function mappingDriftProblem(): Readonly<{ code: string; title: string; mappingReviewRequired: true }> {
  return {
    code: "mapping.profile_drift_requires_review",
    title: "The inventory export shape materially changed. Create and human-confirm a fresh Mapping Profile before continuing.",
    mappingReviewRequired: true,
  };
}

function backendUnavailable(): SourceSkuPreviewBackendFailure {
  return {
    ok: false,
    problem: {
      statusCode: 503,
      code: "system.dependency_unready",
      title: "The staged inventory service is unavailable.",
    },
  };
}

function backendContractProblem(): SourceSkuPreviewBackendFailure {
  return {
    ok: false,
    problem: {
      statusCode: 503,
      code: "contract.incompatible",
      title: "The staged inventory service returned an incompatible parse projection.",
    },
  };
}

function createPreview(
  profile: SourceSkuMappingProfile,
  rows: readonly SourceSkuPreviewInputRow[],
): SourceSkuPreviewDataset {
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
  itemCode?: number;
  barcode?: number;
  displayName?: number;
  mrp?: number;
  sellingPrice?: number;
  stock?: number;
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
