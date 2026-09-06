import { createHash } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import type { CatalogEnrichmentReviewLookup } from "./catalog-enrichment.js";
import type { CatalogPublicationMappingProfile } from "./catalog-publication.js";
import type {
  CanonicalVariantRecord,
  CatalogState,
  CatalogVariantRecord,
  StoreListingSourceFacts,
} from "./catalog-state.js";
import { catalogPreviewBindingToken } from "./catalog-preview-proof.js";
import { normalizeTrustworthyGtin } from "./gtin.js";
import { categoryPlacement } from "./phase1-taxonomy.js";
import {
  bindCurrentSourceColumns,
  hasStrongCommerceTypeDrift,
  hasStrongIdentityDrift,
  inferredSourceHeaderRowNumber,
  sameSourceColumns,
} from "./source-column-shape.js";
import type {
  SourceSkuPreviewBackend,
  SourceSkuPreviewBackendProblem,
  SourceSkuPreviewStagedRow,
} from "./source-sku-preview.js";

const SOURCE_SKU_BACKEND_DECORATOR = "sourceSkuPreviewBackend";
const STAGED_PAGE_SIZE = 100;
const MAX_ROWS = 50_000;
const MAX_PAGES = Math.ceil(MAX_ROWS / STAGED_PAGE_SIZE) + 1;

type MappingProfileLookup = (input: Readonly<{
  mappingProfileId: string;
  storeId: string;
  outletId: string;
}>) => CatalogPublicationMappingProfile | null | Promise<CatalogPublicationMappingProfile | null>;

type PreviewRequest = Readonly<{
  mappingProfileId?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
  presentations?: unknown;
  enrichmentReviewId?: unknown;
}>;

type ParsedPreviewRequest = Readonly<{
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  presentations: readonly Readonly<{ sourceProductIdentity: string; categoryId: string }>[] | null;
  enrichmentReviewId: string | null;
}>;

type PreparedIssue = Readonly<{ code: string; field: string; message: string }>;

type PreparedRow = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  barcode: string | null;
  sourceName: string | null;
  rawCategory: string | null;
  rawMrp: string | null;
  rawSellingPrice: string | null;
  rawStock: string | null;
  mrpPaise: number | null;
  sellingPricePaise: number | null;
  stockQuantity: number | null;
  onlineStockQuantity: number | null;
  errors: readonly PreparedIssue[];
}>;

type ListingLocation = Readonly<{
  productId: string;
  listing: CatalogVariantRecord;
}>;

type ListingFacts = Readonly<{
  sellingPricePaise: number;
  mrpPaise: number | null;
  stockQuantity: number;
  onlineStockQuantity: number;
  available: boolean;
}>;

type PreviewAnomaly = Readonly<{
  code:
    | "catalog_import.extreme_price_change"
    | "catalog_import.invalid_price"
    | "catalog_import.mrp_contradiction"
    | "catalog_import.impossible_packaged_quantity"
    | "catalog_import.mass_disappearance";
  message: string;
}>;

type PreviewRow = Readonly<{
  sourceRowNumber: number | null;
  sourceProductIdentity: string | null;
  kind:
    | "created_listing"
    | "listing_change"
    | "newly_unavailable"
    | "enrichment_exception"
    | "validation_failure"
    | "quarantined_conflict";
  before: ListingFacts | null;
  after: ListingFacts | null;
  changes: readonly ("price_mrp" | "stock" | "availability")[];
  anomalies: readonly PreviewAnomaly[];
}>;

type LoadedRows =
  | Readonly<{ ok: true; rows: readonly PreparedRow[] }>
  | Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }>;

type PreviewPresentation = Readonly<{
  categoryId: string;
  displayName: string | null;
  productName: string | null;
  variantLabel: string | null;
}>;

export function registerCatalogImportReviewRoutes(
  app: FastifyInstance,
  getProfile: MappingProfileLookup,
  catalogState: CatalogState,
  getEnrichmentReview: CatalogEnrichmentReviewLookup,
): void {
  app.post<{
    Params: { storeId: string; outletId: string };
    Body: PreviewRequest;
  }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publication-previews",
    async (request, reply) => {
      const parsed = parsePreviewRequest(request.body);
      if (!parsed) {
        return reply.code(400).send({
          code: "catalog.preview_invalid",
          title: "Choose the current staged import and reviewed catalog decisions before previewing changes.",
        });
      }
      const profile = await getProfile({
        mappingProfileId: parsed.mappingProfileId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
      });
      if (!profile) {
        return reply.code(404).send({
          code: "catalog.mapping_profile_not_found",
          title: "The confirmed mapping profile was not found for this store and outlet.",
        });
      }

      let presentations: ReadonlyMap<string, PreviewPresentation>;
      if (parsed.enrichmentReviewId) {
        const review = await getEnrichmentReview({
          enrichmentReviewId: parsed.enrichmentReviewId,
          storeId: request.params.storeId,
          outletId: request.params.outletId,
        });
        if (!review) {
          return reply.code(404).send({
            code: "catalog.enrichment_review_not_found",
            title: "The accepted catalog review was not found for this store and outlet.",
          });
        }
        if (
          review.mappingProfileId !== parsed.mappingProfileId ||
          review.parseRunId !== parsed.parseRunId ||
          review.parseRunVersion !== parsed.parseRunVersion
        ) {
          return reply.code(409).send({
            code: "catalog.enrichment_review_mismatch",
            title: "The accepted catalog review belongs to a different staged import.",
          });
        }
        presentations = new Map(review.presentations.map((item) => [item.sourceProductIdentity, {
          categoryId: item.categoryId,
          displayName: item.displayName,
          productName: item.productFamily.displayName,
          variantLabel: item.productFamily.variantLabel,
        }]));
      } else {
        presentations = new Map((parsed.presentations ?? []).map((item) => [item.sourceProductIdentity, {
          categoryId: item.categoryId,
          displayName: null,
          productName: null,
          variantLabel: null,
        }]));
      }

      const backend = readDecoratedBackend(app);
      if (!backend) {
        return reply.code(503).send({
          code: "system.dependency_unready",
          title: "The staged inventory service is unavailable.",
        });
      }
      const loaded = await loadRows(backend, profile, {
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        parseRunId: parsed.parseRunId,
        parseRunVersion: parsed.parseRunVersion,
        headers: request.headers,
      });
      if (!loaded.ok) {
        return reply.code(loaded.problem.statusCode).send({
          code: loaded.problem.code,
          title: loaded.problem.title,
          ...(loaded.problem.code === "mapping.profile_drift_requires_review"
            ? { mappingReviewRequired: true }
            : {}),
        });
      }

      let existingScope: Awaited<ReturnType<CatalogState["readScope"]>>;
      try {
        existingScope = await catalogState.readScope(request.params.storeId, request.params.outletId);
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. No import changes were made.",
        });
      }
      if (!existingScope && !parsed.enrichmentReviewId && parsed.presentations === null) {
        return reply.code(400).send({
          code: "catalog.publication_invalid",
          title: "Choose reviewed customer presentation before publishing the first store catalog.",
        });
      }

      const existingListings = indexExistingListings(existingScope?.products ?? []);
      const gtins = new Set<string>();
      for (const row of loaded.rows) {
        if (!row.barcode) continue;
        const gtin = normalizeTrustworthyGtin(row.barcode);
        if (gtin) gtins.add(gtin);
      }
      let canonicalVariants: ReadonlyMap<string, CanonicalVariantRecord>;
      try {
        canonicalVariants = await catalogState.readCanonicalVariants([...gtins]);
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. No import changes were made.",
        });
      }

      const rows: PreviewRow[] = [];
      let createdListings = 0;
      let priceMrpChanges = 0;
      let stockChanges = 0;
      let newlyUnavailable = 0;
      let enrichmentExceptions = 0;
      let validationFailures = 0;
      let quarantinedConflicts = 0;
      let anomalyCount = 0;
      const pendingCanonicalVariants = new Map<string, CanonicalVariantRecord>();

      for (const row of loaded.rows) {
        const existing = row.sourceProductIdentity
          ? existingListings.get(row.sourceProductIdentity)
          : undefined;
        const before = existing?.listing.source ? listingFacts(existing.listing.source) : null;
        const rowAnomalies = commercialAnomalies(row, before);
        anomalyCount += rowAnomalies.length;

        if (row.errors.length > 0) {
          validationFailures += 1;
          rows.push({
            sourceRowNumber: row.sourceRowNumber,
            sourceProductIdentity: row.sourceProductIdentity,
            kind: "validation_failure",
            before,
            after: null,
            changes: [],
            anomalies: rowAnomalies,
          });
          continue;
        }

        const after = preparedFacts(row);
        if (existing) {
          const changes: Array<"price_mrp" | "stock" | "availability"> = [];
          if (before && (before.sellingPricePaise !== after.sellingPricePaise || before.mrpPaise !== after.mrpPaise)) {
            priceMrpChanges += 1;
            changes.push("price_mrp");
          }
          if (before && (before.stockQuantity !== after.stockQuantity || before.onlineStockQuantity !== after.onlineStockQuantity)) {
            stockChanges += 1;
            changes.push("stock");
          }
          if (before && before.available !== after.available) {
            changes.push("availability");
            if (before.available && !after.available) newlyUnavailable += 1;
          }
          if (changes.length > 0 || rowAnomalies.length > 0) {
            rows.push({
              sourceRowNumber: row.sourceRowNumber,
              sourceProductIdentity: row.sourceProductIdentity,
              kind: "listing_change",
              before,
              after,
              changes,
              anomalies: rowAnomalies,
            });
          }
          continue;
        }

        const gtin = row.barcode ? normalizeTrustworthyGtin(row.barcode) : undefined;
        const canonical = gtin ? canonicalVariants.get(gtin) ?? pendingCanonicalVariants.get(gtin) : undefined;
        if (
          canonical?.verificationState === "Quarantined" ||
          (canonical?.verificationState === "Verified" && materialCanonicalConflict(row, canonical))
        ) {
          quarantinedConflicts += 1;
          rows.push({
            sourceRowNumber: row.sourceRowNumber,
            sourceProductIdentity: row.sourceProductIdentity,
            kind: "quarantined_conflict",
            before: null,
            after: null,
            changes: [],
            anomalies: rowAnomalies,
          });
          continue;
        }

        const presentation = row.sourceProductIdentity === null ? undefined : presentations.get(row.sourceProductIdentity);
        const hasTrustedPresentation = presentation !== undefined;
        if (canonical?.verificationState === "Verified" || hasTrustedPresentation) {
          createdListings += 1;
          rows.push({
            sourceRowNumber: row.sourceRowNumber,
            sourceProductIdentity: row.sourceProductIdentity,
            kind: "created_listing",
            before: null,
            after,
            changes: ["price_mrp", "stock", ...(after.available ? ["availability" as const] : [])],
            anomalies: rowAnomalies,
          });
          if (gtin && canonical === undefined && presentation && presentation.displayName !== null) {
            const pending = previewCanonicalVariant(gtin, row, presentation);
            if (pending) pendingCanonicalVariants.set(gtin, pending);
          }
        } else {
          enrichmentExceptions += 1;
          rows.push({
            sourceRowNumber: row.sourceRowNumber,
            sourceProductIdentity: row.sourceProductIdentity,
            kind: "enrichment_exception",
            before: null,
            after: null,
            changes: [],
            anomalies: rowAnomalies,
          });
        }
      }

      const disappearance = existingScope
        ? disappearancePlan(existingScope.publicationKey, parsed, loaded.rows, existingListings)
        : null;
      if (disappearance) {
        newlyUnavailable += disappearance.items.length;
        for (const item of disappearance.items) {
          const before = listingFacts(item.listing.source!);
          rows.push({
            sourceRowNumber: null,
            sourceProductIdentity: item.sourceProductIdentity,
            kind: "newly_unavailable",
            before,
            after: {
              ...before,
              onlineStockQuantity: 0,
              available: false,
            },
            changes: ["availability"],
            anomalies: disappearance.suspiciousMassDisappearance
              ? [{
                  code: "catalog_import.mass_disappearance",
                  message: "Most current listings would become unavailable.",
                }]
              : [],
          });
        }
        if (disappearance.suspiciousMassDisappearance) anomalyCount += 1;
      }

      rows.sort((left, right) => {
        if (left.sourceRowNumber === null && right.sourceRowNumber !== null) return 1;
        if (left.sourceRowNumber !== null && right.sourceRowNumber === null) return -1;
        if (left.sourceRowNumber !== right.sourceRowNumber) return (left.sourceRowNumber ?? 0) - (right.sourceRowNumber ?? 0);
        return (left.sourceProductIdentity ?? "").localeCompare(right.sourceProductIdentity ?? "");
      });

      const importId = exactPublicationKey(parsed);
      return reply.send({
        importId,
        previewToken: catalogPreviewBindingToken({
          importId,
          baselinePublicationKey: existingScope?.publicationKey ?? null,
          relevantGtins: [...gtins],
          canonicalVariants,
        }),
        mappingProfileId: parsed.mappingProfileId,
        parseRunId: parsed.parseRunId,
        parseRunVersion: parsed.parseRunVersion,
        summary: {
          createdListings,
          priceMrpChanges,
          stockChanges,
          newlyUnavailable,
          enrichmentExceptions,
          validationFailures,
          quarantinedConflicts,
          anomalies: anomalyCount,
        },
        rows,
        ...(disappearance ? {
          disappearance: {
            count: disappearance.items.length,
            suspiciousMassDisappearance: disappearance.suspiciousMassDisappearance,
            confirmationToken: disappearance.confirmationToken,
            ...(disappearance.massDisappearanceConfirmationToken
              ? { massDisappearanceConfirmationToken: disappearance.massDisappearanceConfirmationToken }
              : {}),
          },
        } : {}),
      });
    },
  );

  app.post<{
    Params: { storeId: string; outletId: string; importId: string };
  }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications/:importId/rollback",
    async (request, reply) => {
      if (!request.params.importId.trim()) {
        return reply.code(400).send({
          code: "catalog.rollback_invalid",
          title: "Choose an applied import to undo.",
        });
      }
      if (!catalogState.rollbackImport) {
        return reply.code(503).send({
          code: "catalog.rollback_unavailable",
          title: "Import undo is unavailable for this catalog store.",
        });
      }
      let outcome: Awaited<ReturnType<NonNullable<CatalogState["rollbackImport"]>>>;
      try {
        outcome = await catalogState.rollbackImport(
          request.params.storeId,
          request.params.outletId,
          request.params.importId,
        );
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. No import was undone.",
        });
      }
      if (outcome.state === "not_found") {
        return reply.code(404).send({
          code: "catalog.rollback_not_found",
          title: "That applied import was not found for this store and outlet.",
        });
      }
      if (outcome.state === "conflict") {
        return reply.code(409).send({
          code: "catalog.rollback_conflict",
          title: "The store catalog changed after this import was applied. Refresh before choosing what to undo.",
        });
      }
      return reply.send({ importId: outcome.importId, state: outcome.state });
    },
  );
}

async function loadRows(
  backend: SourceSkuPreviewBackend,
  profile: CatalogPublicationMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    parseRunVersion: number;
    headers: IncomingHttpHeaders;
  }>,
): Promise<LoadedRows> {
  let summary: Awaited<ReturnType<SourceSkuPreviewBackend["readParseRunSummary"]>>;
  try {
    summary = await backend.readParseRunSummary({
      storeId: input.storeId,
      outletId: input.outletId,
      parseRunId: input.parseRunId,
      headers: input.headers,
    });
  } catch {
    return dependencyUnavailable();
  }
  if (!summary.ok) return summary;
  if (
    summary.data.parseRunId !== input.parseRunId ||
    !Number.isSafeInteger(summary.data.version) ||
    summary.data.version !== input.parseRunVersion ||
    summary.data.state !== "staged"
  ) {
    return stalePreview();
  }

  const staged: SourceSkuPreviewStagedRow[] = [];
  const seenIds = new Set<string>();
  const seenCursors = new Set<string>();
  let cursor: string | undefined;
  for (let page = 0; page < MAX_PAGES; page += 1) {
    let result: Awaited<ReturnType<SourceSkuPreviewBackend["listParseRows"]>>;
    try {
      result = await backend.listParseRows({
        storeId: input.storeId,
        outletId: input.outletId,
        parseRunId: input.parseRunId,
        pageSize: STAGED_PAGE_SIZE,
        includeRaw: true,
        headers: input.headers,
        ...(cursor ? { cursor } : {}),
      });
    } catch {
      return dependencyUnavailable();
    }
    if (!result.ok) return result;
    if (result.data.items.length > STAGED_PAGE_SIZE) return incompatibleContract();
    for (const row of result.data.items) {
      if (!validStagedRow(row) || seenIds.has(row.stagedRowId)) return incompatibleContract();
      seenIds.add(row.stagedRowId);
      staged.push(row);
      if (staged.length > MAX_ROWS) return incompatibleContract();
    }
    if (result.data.nextCursor === undefined) break;
    if (!result.data.nextCursor.trim() || seenCursors.has(result.data.nextCursor)) return incompatibleContract();
    seenCursors.add(result.data.nextCursor);
    cursor = result.data.nextCursor;
    if (page === MAX_PAGES - 1) return incompatibleContract();
  }
  if (summary.data.stagedRowCount !== undefined && summary.data.stagedRowCount !== staged.length) return incompatibleContract();
  if (staged.length === 0) return { ok: true, rows: [] };

  const selected = staged.filter((row) => row.sourceSheetName === profile.sourceShape.sheetName);
  if (selected.length === 0) return mappingDrift();
  const first = selected[0]!;
  if (selected.some((row) => !sameSourceColumns(row.sourceColumns, first.sourceColumns))) return mappingDrift();
  if (inferredSourceHeaderRowNumber(selected) !== profile.sourceShape.headerRowNumber) return mappingDrift();

  const relevantHeaders = [...new Set([
    profile.sourceProductIdentity.sourceHeader,
    ...profile.mappings
      .filter((mapping) => !mapping.ignored && mapping.targetField !== null)
      .map((mapping) => mapping.sourceHeader),
  ])];
  const binding = bindCurrentSourceColumns(profile.sourceShape.headers, relevantHeaders, first.sourceColumns);
  if (!binding.ok) return mappingDrift();

  const boundRows = selected.map((row) => ({
    sourceRowNumber: row.rowNumber,
    values: profile.sourceShape.headers.map((_, index) => {
      const currentIndex = binding.profileColumnIndexes[index] ?? -1;
      return currentIndex < 0 ? "" : row.normalizedValues[`column:${currentIndex + 1}`] ?? "";
    }),
    rawValues: profile.sourceShape.headers.map((_, index) => {
      const currentIndex = binding.profileColumnIndexes[index] ?? -1;
      if (currentIndex < 0) return "";
      return row.rawValues![`column:${currentIndex + 1}`] ?? "";
    }),
    issueCodes: row.issueCodes,
  }));
  if (hasStrongCommerceTypeDrift(profile, boundRows) || hasStrongIdentityDrift(profile, boundRows)) return mappingDrift();

  const columns = columnIndexes(profile);
  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  if (identityIndex < 0) return incompatibleContract();
  const prepared = boundRows.map((row) => prepareRow(row, columns, identityIndex));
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
      const row = prepared[index]!;
      prepared[index] = {
        ...row,
        errors: [...row.errors, {
          code: "catalog_import.duplicate_identity",
          field: "sourceProductIdentity",
          message: "This source product identity appears on more than one row.",
        }],
      };
    }
  }
  return { ok: true, rows: prepared };
}

function prepareRow(
  row: Readonly<{
    sourceRowNumber: number;
    values: readonly string[];
    rawValues: readonly string[];
    issueCodes: readonly string[];
  }>,
  columns: Readonly<{
    barcode?: number;
    displayName?: number;
    category?: number;
    mrp?: number;
    sellingPrice?: number;
    stock?: number;
  }>,
  identityIndex: number,
): PreparedRow {
  const errors: PreparedIssue[] = [...new Set(row.issueCodes)].map((code) => ({
    code,
    field: "sourceRow",
    message: "The staged parser reported a blocking issue for this row.",
  }));
  const sourceProductIdentity = normalizedText(sourceValue(row.values, identityIndex));
  const barcode = normalizedText(sourceValue(row.values, columns.barcode));
  const sourceName = normalizedText(sourceValue(row.values, columns.displayName));
  const rawCategory = sourceValue(row.rawValues, columns.category);
  const rawMrp = sourceValue(row.values, columns.mrp);
  const rawSellingPrice = sourceValue(row.values, columns.sellingPrice);
  const rawStock = sourceValue(row.values, columns.stock);

  if (!sourceProductIdentity) errors.push({
    code: "catalog_import.missing_required_field",
    field: "sourceProductIdentity",
    message: "This row has no value in the chosen product identifier column.",
  });
  if (!sourceName) errors.push({
    code: "catalog_import.missing_required_field",
    field: "displayName",
    message: "A product name is required for this Source SKU.",
  });
  const sellingPricePaise = parseMoneyField(rawSellingPrice, true, "sellingPrice", errors);
  const mrpPaise = parseMoneyField(rawMrp, false, "mrp", errors);
  if (sellingPricePaise !== null && mrpPaise !== null && sellingPricePaise > mrpPaise) errors.push({
    code: "catalog_import.price_above_mrp",
    field: "sellingPrice",
    message: "Selling price cannot be higher than MRP.",
  });
  const stockQuantity = parseStockField(rawStock, errors);
  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity,
    barcode,
    sourceName,
    rawCategory,
    rawMrp,
    rawSellingPrice,
    rawStock,
    mrpPaise,
    sellingPricePaise,
    stockQuantity,
    onlineStockQuantity: stockQuantity === null ? null : Math.max(stockQuantity, 0),
    errors,
  };
}

function columnIndexes(profile: CatalogPublicationMappingProfile): {
  barcode?: number;
  displayName?: number;
  category?: number;
  mrp?: number;
  sellingPrice?: number;
  stock?: number;
} {
  const result: {
    barcode?: number;
    displayName?: number;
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
      case "barcode": result.barcode = index; break;
      case "display_name": result.displayName = index; break;
      case "category": result.category = index; break;
      case "mrp_paise": result.mrp = index; break;
      case "selling_price_paise": result.sellingPrice = index; break;
      case "stock_quantity": result.stock = index; break;
    }
  }
  return result;
}

function parsePreviewRequest(input: PreviewRequest): ParsedPreviewRequest | null {
  if (typeof input?.mappingProfileId !== "string" || !input.mappingProfileId.trim()) return null;
  if (typeof input.parseRunId !== "string" || !input.parseRunId.trim()) return null;
  if (typeof input.parseRunVersion !== "number" || !Number.isSafeInteger(input.parseRunVersion) || input.parseRunVersion < 1) return null;
  if (input.enrichmentReviewId !== undefined && (typeof input.enrichmentReviewId !== "string" || !input.enrichmentReviewId.trim())) return null;
  if (input.presentations !== undefined && !Array.isArray(input.presentations)) return null;
  const hasReview = typeof input.enrichmentReviewId === "string";
  const hasPresentations = Array.isArray(input.presentations);
  if (hasReview && hasPresentations) return null;
  let presentations: Array<{ sourceProductIdentity: string; categoryId: string }> | null = null;
  if (hasPresentations) {
    if (input.presentations!.length > MAX_ROWS) return null;
    presentations = [];
    const seen = new Set<string>();
    for (const item of input.presentations as unknown[]) {
      if (!isRecord(item)) return null;
      if (Object.keys(item).some((key) => key !== "sourceProductIdentity" && key !== "categoryId")) return null;
      if (typeof item.sourceProductIdentity !== "string" || !item.sourceProductIdentity.trim()) return null;
      if (typeof item.categoryId !== "string" || !categoryPlacement(item.categoryId.trim())) return null;
      const sourceProductIdentity = item.sourceProductIdentity.trim();
      if (seen.has(sourceProductIdentity)) return null;
      seen.add(sourceProductIdentity);
      presentations.push({ sourceProductIdentity, categoryId: item.categoryId.trim() });
    }
  }
  return {
    mappingProfileId: input.mappingProfileId.trim(),
    parseRunId: input.parseRunId.trim(),
    parseRunVersion: input.parseRunVersion,
    presentations,
    enrichmentReviewId: hasReview ? (input.enrichmentReviewId as string).trim() : null,
  };
}

function exactPublicationKey(input: ParsedPreviewRequest): string {
  if (input.enrichmentReviewId) {
    return createHash("sha256").update(JSON.stringify({
      version: "v5-t06a",
      mappingProfileId: input.mappingProfileId,
      parseRunId: input.parseRunId,
      parseRunVersion: input.parseRunVersion,
      enrichmentReviewId: input.enrichmentReviewId,
    })).digest("hex");
  }
  if (input.presentations === null) {
    return createHash("sha256").update(JSON.stringify({
      version: "v5-t10",
      mappingProfileId: input.mappingProfileId,
      parseRunId: input.parseRunId,
      parseRunVersion: input.parseRunVersion,
    })).digest("hex");
  }
  const presentations = [...input.presentations].sort((left, right) => {
    if (left.sourceProductIdentity < right.sourceProductIdentity) return -1;
    if (left.sourceProductIdentity > right.sourceProductIdentity) return 1;
    if (left.categoryId < right.categoryId) return -1;
    if (left.categoryId > right.categoryId) return 1;
    return 0;
  });
  return createHash("sha256").update(JSON.stringify({
    version: "v5-t05",
    mappingProfileId: input.mappingProfileId,
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    presentations,
  })).digest("hex");
}

function indexExistingListings(products: readonly Readonly<{ id: string; variants: readonly CatalogVariantRecord[] }>[]): ReadonlyMap<string, ListingLocation> {
  const index = new Map<string, ListingLocation>();
  for (const product of products) {
    for (const listing of product.variants) {
      const identity = listing.source?.sourceProductIdentity;
      if (identity) index.set(identity, { productId: product.id, listing });
    }
  }
  return index;
}

function listingFacts(source: StoreListingSourceFacts): ListingFacts {
  return {
    sellingPricePaise: source.sellingPricePaise,
    mrpPaise: source.mrpPaise,
    stockQuantity: source.stockQuantity,
    onlineStockQuantity: source.onlineStockQuantity,
    available: source.available,
  };
}

function preparedFacts(row: PreparedRow): ListingFacts {
  return {
    sellingPricePaise: row.sellingPricePaise!,
    mrpPaise: row.mrpPaise,
    stockQuantity: row.stockQuantity!,
    onlineStockQuantity: row.onlineStockQuantity!,
    available: row.onlineStockQuantity! > 0,
  };
}

function commercialAnomalies(row: PreparedRow, before: ListingFacts | null): PreviewAnomaly[] {
  const anomalies: PreviewAnomaly[] = [];
  const rawPrice = parseSignedDecimal(row.rawSellingPrice);
  if (rawPrice !== null && rawPrice <= 0) anomalies.push({
    code: "catalog_import.invalid_price",
    message: "Selling price is zero or negative.",
  });
  if (row.errors.some((issue) => issue.code === "catalog_import.price_above_mrp")) anomalies.push({
    code: "catalog_import.mrp_contradiction",
    message: "MRP is below the selling price.",
  });
  if (hasFractionalPackagedQuantity(row.rawStock)) anomalies.push({
    code: "catalog_import.impossible_packaged_quantity",
    message: "Packaged stock is not a whole quantity.",
  });
  if (before && row.sellingPricePaise !== null && before.sellingPricePaise > 0) {
    const ratio = row.sellingPricePaise / before.sellingPricePaise;
    if (ratio <= 0.25 || ratio >= 4) anomalies.push({
      code: "catalog_import.extreme_price_change",
      message: "Large price change compared with the current listing.",
    });
  }
  return anomalies;
}

function parseSignedDecimal(value: string | null): number | null {
  if (value === null || !/^[+-]?\d+(?:\.\d+)?$/.test(value.trim())) return null;
  const parsed = Number(value.trim());
  return Number.isFinite(parsed) ? parsed : null;
}

function hasFractionalPackagedQuantity(value: string | null): boolean {
  if (value === null) return false;
  const match = /^[+-]?\d+\.(\d+)$/.exec(value.trim());
  return Boolean(match && /[1-9]/.test(match[1]!));
}

type DisappearanceItem = Readonly<{
  sourceProductIdentity: string;
  listing: CatalogVariantRecord;
}>;

type DisappearancePlan = Readonly<{
  items: readonly DisappearanceItem[];
  suspiciousMassDisappearance: boolean;
  confirmationToken: string;
  massDisappearanceConfirmationToken: string | null;
}>;

function disappearancePlan(
  currentPublicationKey: string,
  parsed: ParsedPreviewRequest,
  rows: readonly PreparedRow[],
  existing: ReadonlyMap<string, ListingLocation>,
): DisappearancePlan | null {
  const present = new Set(rows.map((row) => row.sourceProductIdentity).filter((value): value is string => value !== null));
  const items: DisappearanceItem[] = [];
  let eligibleExistingCount = 0;
  for (const [sourceProductIdentity, location] of existing) {
    if (!location.listing.source || location.listing.source.missingFromCompleteSnapshot === true) continue;
    eligibleExistingCount += 1;
    if (!present.has(sourceProductIdentity)) items.push({ sourceProductIdentity, listing: location.listing });
  }
  if (items.length === 0) return null;
  items.sort((left, right) => left.sourceProductIdentity.localeCompare(right.sourceProductIdentity));
  const remainingExistingCount = eligibleExistingCount - items.length;
  const suspiciousMassDisappearance = items.length >= 2 && items.length > remainingExistingCount;
  const confirmationToken = createHash("sha256").update(JSON.stringify({
    version: "v5-t11-disappearance",
    currentPublicationKey,
    mappingProfileId: parsed.mappingProfileId,
    parseRunId: parsed.parseRunId,
    parseRunVersion: parsed.parseRunVersion,
    missingSourceProductIdentities: items.map((item) => item.sourceProductIdentity),
  })).digest("hex");
  const massDisappearanceConfirmationToken = suspiciousMassDisappearance
    ? createHash("sha256").update(`v5-t11-mass-disappearance:${confirmationToken}`).digest("hex")
    : null;
  return { items, suspiciousMassDisappearance, confirmationToken, massDisappearanceConfirmationToken };
}

type PackSemantic = Readonly<{ dimension: "mass" | "volume"; baseQuantity: number }>;

function previewCanonicalVariant(
  gtin: string,
  row: PreparedRow,
  presentation: PreviewPresentation,
): CanonicalVariantRecord | null {
  const placement = categoryPlacement(presentation.categoryId);
  const productName = presentation.productName ?? presentation.displayName ?? row.sourceName;
  const variantLabel = presentation.variantLabel ?? presentation.displayName ?? row.sourceName;
  if (!placement || !productName || !variantLabel) return null;
  return {
    canonicalVariantId: `preview:${gtin}`,
    gtin,
    verificationState: "Verified",
    product: {
      id: `preview:${gtin}`,
      name: productName,
      images: [],
      categoryId: placement.rootCategoryId,
      ...(placement.subcategoryId ? { subcategoryId: placement.subcategoryId } : {}),
    },
    variant: {
      label: variantLabel,
      unitLabel: variantLabel,
    },
  };
}

function materialCanonicalConflict(row: PreparedRow, canonicalVariant: CanonicalVariantRecord): boolean {
  const sourcePack = row.sourceName ? packSemantic(row.sourceName) : null;
  const canonicalPack = packSemantic(`${canonicalVariant.product.name} ${canonicalVariant.variant.label} ${canonicalVariant.variant.unitLabel}`);
  if (sourcePack && canonicalPack && (sourcePack.dimension !== canonicalPack.dimension || sourcePack.baseQuantity !== canonicalPack.baseQuantity)) return true;
  const sourceRoot = strongSourceSemanticRoot(`${row.sourceName ?? ""} ${row.rawCategory ?? ""}`);
  if (sourceRoot !== null && sourceRoot !== canonicalVariant.product.categoryId) return true;
  if (row.sourceName && materialVariantConflict(row.sourceName, canonicalVariant.product.name)) return true;
  const sourceIdentity = row.sourceName ? strongIdentitySignature(row.sourceName) : null;
  const canonicalIdentity = strongIdentitySignature(canonicalVariant.product.name);
  if (!sourceIdentity || !canonicalIdentity) return false;
  return !sourceIdentityFitsCanonical(sourceIdentity, canonicalIdentity);
}

type VariantSemantics = Readonly<{ baseline: boolean; formulation: string | null; flavor: string | null; fat: string | null; salt: string | null }>;

function materialVariantConflict(sourceValue: string, canonicalValue: string): boolean {
  const source = variantSemantics(sourceValue);
  const canonical = variantSemantics(canonicalValue);
  if (source.baseline && canonical.formulation !== null) return true;
  if (canonical.baseline && source.formulation !== null) return true;
  if (source.baseline && source.flavor === null && canonical.flavor !== null) return true;
  if (canonical.baseline && canonical.flavor === null && source.flavor !== null) return true;
  return contradictoryMarker(source.formulation, canonical.formulation) || contradictoryMarker(source.flavor, canonical.flavor) || contradictoryMarker(source.fat, canonical.fat) || contradictoryMarker(source.salt, canonical.salt);
}

function contradictoryMarker(left: string | null, right: string | null): boolean {
  return left !== null && right !== null && left !== right;
}

function variantSemantics(value: string): VariantSemantics {
  const normalized = value.toLowerCase().replace(/[-_]+/g, " ");
  return {
    baseline: /\b(?:original|regular|classic)\b/.test(normalized),
    formulation: firstVariantMarker(normalized, [["zero", /\bzero(?:\s+sugar)?\b/], ["diet", /\bdiet\b/], ["sugar-free", /\b(?:sugar\s*free|no\s+sugar)\b/], ["light", /\b(?:light|lite)\b/], ["decaf", /\bdecaf(?:feinated)?\b/]]),
    flavor: firstVariantMarker(normalized, [["chocolate", /\bchocolate\b/], ["vanilla", /\bvanilla\b/], ["strawberry", /\bstrawberry\b/], ["mango", /\bmango\b/], ["orange", /\borange\b/], ["lemon", /\blemon\b/], ["lime", /\blime\b/], ["mint", /\bmint\b/], ["cherry", /\bcherry\b/]]),
    fat: firstVariantMarker(normalized, [["full-cream", /\b(?:full\s+cream|whole\s+milk)\b/], ["low-fat", /\b(?:low\s+fat|toned)\b/], ["skimmed", /\b(?:skimmed|skim)\b/]]),
    salt: firstVariantMarker(normalized, [["unsalted", /\bunsalted\b/], ["salted", /\bsalted\b/]]),
  };
}

function firstVariantMarker(value: string, markers: readonly (readonly [string, RegExp])[]): string | null {
  return markers.find(([, pattern]) => pattern.test(value))?.[0] ?? null;
}

const GENERIC_IDENTITY_TOKENS = new Set(["bottle", "btl", "can", "classic", "different", "drink", "item", "jar", "local", "original", "pack", "packet", "pet", "piece", "pieces", "product", "regular", "source", "taste", "wording"]);
type StrongIdentitySignature = Readonly<{ tokens: readonly string[] }>;

function strongIdentitySignature(value: string): StrongIdentitySignature | null {
  const normalized = value.toLowerCase().replace(/coca[\s-]*cola/g, " cocacola ").replace(/\bcoke\b/g, " cocacola ");
  const tokens = normalized.match(/[a-z][a-z0-9]*/g) ?? [];
  const strongTokens = tokens.filter((token) => token.length > 2 && !GENERIC_IDENTITY_TOKENS.has(token) && !/^(?:ml|kg|pcs?)$/.test(token));
  return strongTokens.length === 0 ? null : { tokens: strongTokens };
}

function sourceIdentityFitsCanonical(source: StrongIdentitySignature, canonical: StrongIdentitySignature): boolean {
  const unmatchedCanonical = [...canonical.tokens];
  const unmatchedSource: string[] = [];
  for (const token of source.tokens) {
    const exactIndex = unmatchedCanonical.indexOf(token);
    if (exactIndex < 0) unmatchedSource.push(token);
    else unmatchedCanonical.splice(exactIndex, 1);
  }
  for (const token of unmatchedSource) {
    const spellingIndex = unmatchedCanonical.findIndex((candidate) => oneVowelCompressionApart(token, candidate));
    if (spellingIndex < 0) return false;
    unmatchedCanonical.splice(spellingIndex, 1);
  }
  return true;
}

function oneVowelCompressionApart(left: string, right: string): boolean {
  if (Math.abs(left.length - right.length) !== 1 || Math.min(left.length, right.length) < 5) return false;
  const shorter = left.length < right.length ? left : right;
  const longer = left.length < right.length ? right : left;
  let shortIndex = 0;
  let longIndex = 0;
  let skipped = false;
  while (shortIndex < shorter.length && longIndex < longer.length) {
    if (shorter[shortIndex] === longer[longIndex]) { shortIndex += 1; longIndex += 1; continue; }
    if (skipped || !/[aeiou]/.test(longer[longIndex]!)) return false;
    skipped = true;
    longIndex += 1;
  }
  if (longIndex < longer.length) {
    if (skipped || longIndex !== longer.length - 1 || !/[aeiou]/.test(longer[longIndex]!)) return false;
    skipped = true;
  }
  return skipped;
}

function strongSourceSemanticRoot(value: string): string | null {
  const normalized = value.toLowerCase();
  const matches = [
    ["snacks-drinks", /\b(?:beverages?|soft\s+drinks?|cold\s+drinks?|juice|cola|coke|soda|tea|coffee|snacks?)\b/],
    ["household-lifestyle", /\b(?:laundry|detergents?|cleaners?|cleaning|dishwash|repellents?|fabric\s+conditioner)\b/],
    ["beauty-wellness", /\b(?:shampoo|skincare|makeup|soap|body\s+wash|feminine\s+hygiene|baby\s+care)\b/],
    ["grocery-kitchen", /\b(?:grocery|atta|rice|dal|masala|spices?|oil|ghee|cereals?)\b/],
    ["fresh-items", /\b(?:fresh\s+fruits?|fresh\s+vegetables?|meat|seafood|dairy|eggs?)\b/],
  ] as const;
  const roots = matches.filter(([, pattern]) => pattern.test(normalized)).map(([root]) => root);
  return roots.length === 1 ? roots[0]! : null;
}

function packSemantic(value: string): PackSemantic | null {
  const match = value.match(/(?:^|\s)(\d+(?:\.\d+)?)\s*(ml|l|g|kg)(?=\s|$|[^a-z])/i);
  if (!match) return null;
  const quantity = Number(match[1]);
  if (!Number.isFinite(quantity) || quantity <= 0) return null;
  switch (match[2]!.toLowerCase()) {
    case "ml": return { dimension: "volume", baseQuantity: quantity };
    case "l": return { dimension: "volume", baseQuantity: quantity * 1000 };
    case "g": return { dimension: "mass", baseQuantity: quantity };
    case "kg": return { dimension: "mass", baseQuantity: quantity * 1000 };
  }
  return null;
}

function parseMoneyField(raw: string | null, required: boolean, field: "mrp" | "sellingPrice", errors: PreparedIssue[]): number | null {
  if (raw === null || raw.trim().length === 0) {
    if (required) errors.push({ code: "catalog_import.missing_price", field, message: "A selling price is required for this Source SKU." });
    return null;
  }
  const parsed = parseMoney(raw);
  if (parsed === null || parsed <= 0) {
    errors.push({ code: "catalog_import.missing_price", field, message: `${field === "mrp" ? "MRP" : "Selling price"} must be a positive amount.` });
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

function parseStockField(raw: string | null, errors: PreparedIssue[]): number | null {
  if (raw === null || raw.trim().length === 0) {
    errors.push({ code: "catalog_import.missing_stock", field: "stock", message: "A packaged stock quantity is required for this Source SKU." });
    return null;
  }
  const match = raw.trim().match(/^([+-]?)(\d+)(?:\.(\d+))?$/);
  const fraction = match?.[3] ?? "";
  if (!match || /[^0]/.test(fraction)) {
    errors.push({ code: "catalog_import.missing_stock", field: "stock", message: "Packaged stock must be a whole quantity." });
    return null;
  }
  const whole = BigInt(match[2]!);
  const signedQuantity = match[1] === "-" ? -whole : whole;
  if (signedQuantity > BigInt(Number.MAX_SAFE_INTEGER) || signedQuantity < BigInt(Number.MIN_SAFE_INTEGER)) {
    errors.push({ code: "catalog_import.missing_stock", field: "stock", message: "This stock quantity is outside the supported safe range." });
    return null;
  }
  return Number(signedQuantity);
}

function sourceValue(values: readonly string[], index: number | undefined): string | null {
  return index === undefined || index < 0 ? null : values[index] ?? "";
}

function normalizedText(value: string | null): string | null {
  if (value === null) return null;
  const normalized = value.trim();
  return normalized.length === 0 ? null : normalized;
}

function readDecoratedBackend(app: FastifyInstance): SourceSkuPreviewBackend | null {
  const backend = (app as FastifyInstance & Record<string, unknown>)[SOURCE_SKU_BACKEND_DECORATOR];
  return backend && typeof backend === "object" ? backend as SourceSkuPreviewBackend : null;
}

function validStagedRow(row: SourceSkuPreviewStagedRow): boolean {
  return typeof row.stagedRowId === "string" && row.stagedRowId.length > 0 &&
    typeof row.sourceSheetName === "string" && row.sourceSheetName.trim().length > 0 &&
    Array.isArray(row.sourceColumns) && row.sourceColumns.every((column) => typeof column === "string") &&
    Number.isSafeInteger(row.rowNumber) && row.rowNumber >= 1 &&
    typeof row.rowHash === "string" && row.rowHash.length > 0 &&
    isRecord(row.normalizedValues) &&
    Object.entries(row.normalizedValues).every(([key, value]) => /^column:[1-9][0-9]*$/.test(key) && typeof value === "string") &&
    isRecord(row.rawValues) &&
    Object.entries(row.rawValues).every(([key, value]) => /^column:[1-9][0-9]*$/.test(key) && typeof value === "string") &&
    Object.keys(row.normalizedValues).every((key) => typeof row.rawValues?.[key] === "string") &&
    Array.isArray(row.issueCodes) && row.issueCodes.every((code) => typeof code === "string" && code.trim().length > 0);
}

function dependencyUnavailable(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return { ok: false, problem: { statusCode: 503, code: "system.dependency_unready", title: "The staged inventory service is unavailable." } };
}

function stalePreview(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return { ok: false, problem: { statusCode: 409, code: "catalog.preview_stale", title: "The staged inventory changed. Refresh the import preview." } };
}

function mappingDrift(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return { ok: false, problem: { statusCode: 409, code: "mapping.profile_drift_requires_review", title: "The recurring export changed shape. Review the mapping again." } };
}

function incompatibleContract(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return { ok: false, problem: { statusCode: 503, code: "contract.incompatible", title: "The staged inventory service returned an incompatible import projection." } };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
