import { createHash, randomUUID } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import type { CatalogEnrichmentReviewLookup } from "./catalog-enrichment.js";
import type {
  CanonicalCatalogDecision,
  CanonicalProductPresentation,
  CanonicalVariantRecord,
  CatalogEnrichmentPublicationGuard,
  CatalogProductRecord,
  CatalogPublicationIssue,
  CatalogPublicationResultRecord,
  CatalogState,
} from "./catalog-state.js";
import { CatalogEnrichmentReviewChangedError, CatalogImportReplayConflictError } from "./catalog-state.js";
import { catalogPreviewBindingToken } from "./catalog-preview-proof.js";
import { normalizeTrustworthyGtin } from "./gtin.js";
import type { OpenFoodFactsReferenceCandidate } from "./open-food-facts-reference.js";
import { categoryPlacement } from "./phase1-taxonomy.js";
import type {
  SourceSkuPreviewBackend,
  SourceSkuPreviewBackendProblem,
  SourceSkuPreviewParseRunSummary,
  SourceSkuPreviewStagedRow,
} from "./source-sku-preview.js";
import {
  bindCurrentSourceColumns,
  hasStrongCommerceTypeDrift,
  hasStrongIdentityDrift,
  inferredSourceHeaderRowNumber,
  sameSourceColumns,
} from "./source-column-shape.js";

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

type MappingProfileLookup = (input: Readonly<{
  mappingProfileId: string;
  storeId: string;
  outletId: string;
}>) => CatalogPublicationMappingProfile | null | Promise<CatalogPublicationMappingProfile | null>;

type PublicationRequest = Readonly<{
  mappingProfileId?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
  presentations?: unknown;
  enrichmentReviewId?: unknown;
  disappearanceConfirmationToken?: unknown;
  massDisappearanceConfirmationToken?: unknown;
  previewToken?: unknown;
}>;

type Presentation = Readonly<{
  sourceProductIdentity: string;
  categoryId: string;
}>;

type TrustedPresentation = Readonly<{
  sourceProductIdentity: string;
  categoryId: string;
  displayName: string | null;
  brand?: string;
  openFoodFactsReference?: OpenFoodFactsReferenceCandidate;
  productFamily: Readonly<{
    productId: string;
    displayName: string;
    variantLabel: string;
    packBaseQuantity?: number;
  }> | null;
}>;

type FamilyProductPresentation = Readonly<{
  product: CanonicalProductPresentation;
  openFoodFactsReference?: OpenFoodFactsReferenceCandidate;
}>;

type ParsedPublicationRequest = Readonly<{
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  presentations: readonly Presentation[] | null;
  enrichmentReviewId: string | null;
  disappearanceConfirmationToken: string | null;
  massDisappearanceConfirmationToken: string | null;
  previewToken: string | null;
}>;

type PublicationIssue = CatalogPublicationIssue;

type ExistingListingLocation = Readonly<{
  productIndex: number;
  variantIndex: number;
}>;

type PreparedRow = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  itemCode: string | null;
  barcode: string | null;
  sourceName: string | null;
  brand: string | null;
  rawName: string | null;
  rawCategory: string | null;
  mrpPaise: number | null;
  sellingPricePaise: number | null;
  stockQuantity: number | null;
  onlineStockQuantity: number | null;
  errors: readonly PublicationIssue[];
  warnings: readonly PublicationIssue[];
}>;

type PublicationLoadResult =
  | Readonly<{ ok: true; rows: readonly PreparedRow[]; sourceSnapshot: Readonly<{ parseRunId: string; createdAt: string }> }>
  | Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }>;

const SOURCE_SKU_BACKEND_DECORATOR = "sourceSkuPreviewBackend";
const STAGED_PAGE_SIZE = 100;
const MAX_ROWS = 50_000;
const MAX_PAGES = Math.ceil(MAX_ROWS / STAGED_PAGE_SIZE) + 1;

export function registerCatalogPublicationRoutes(
  app: FastifyInstance,
  getProfile: MappingProfileLookup,
  catalogState: CatalogState,
  getEnrichmentReview: CatalogEnrichmentReviewLookup = () => null,
): void {
  app.post<{
    Params: { storeId: string; outletId: string };
    Body: PublicationRequest;
  }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-publications",
    async (request, reply) => {
      const parsed = parsePublicationRequest(request.body);
      if (!parsed) {
        return reply.code(400).send({
          code: "catalog.publication_invalid",
          title: "Choose a confirmed import and valid Zapna categories before publishing.",
        });
      }

      const publicationKey = exactPublicationKey(parsed);
      let existingScope: Awaited<ReturnType<CatalogState["readScope"]>>;
      try {
        existingScope = await catalogState.readScope(request.params.storeId, request.params.outletId);
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. The existing catalog was not changed.",
        });
      }

      if (existingScope) {
        if (existingScope.publicationKey === publicationKey) {
          return reply.code(201).send(existingScope.result);
        }
      } else if (!parsed.enrichmentReviewId && parsed.presentations === null) {
        return reply.code(400).send({
          code: "catalog.publication_invalid",
          title: "Choose reviewed customer presentation before publishing the first store catalog.",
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

      let trustedPresentations: readonly TrustedPresentation[];
      let enrichmentGuard: CatalogEnrichmentPublicationGuard | undefined;
      if (parsed.enrichmentReviewId) {
        const review = await getEnrichmentReview({
          enrichmentReviewId: parsed.enrichmentReviewId,
          storeId: request.params.storeId,
          outletId: request.params.outletId,
        });
        if (!review) {
          return reply.code(404).send({
            code: "catalog.enrichment_review_not_found",
            title: "The accepted catalog enrichment review was not found for this store and outlet.",
          });
        }
        if (
          review.mappingProfileId !== parsed.mappingProfileId ||
          review.parseRunId !== parsed.parseRunId ||
          review.parseRunVersion !== parsed.parseRunVersion
        ) {
          return reply.code(409).send({
            code: "catalog.enrichment_review_mismatch",
            title: "The accepted names and categories belong to a different staged import. Review the current import again.",
          });
        }
        const reviewRecord = await catalogState.readEnrichmentReview(parsed.enrichmentReviewId);
        if (!reviewRecord ||
          reviewRecord.storeId !== request.params.storeId ||
          reviewRecord.outletId !== request.params.outletId) {
          return reply.code(404).send({
            code: "catalog.enrichment_review_not_found",
            title: "The accepted catalog enrichment review was not found for this store and outlet.",
          });
        }
        enrichmentGuard = {
          enrichmentReviewId: reviewRecord.enrichmentReviewId,
          proposalId: reviewRecord.proposalId,
          proposalRevision: reviewRecord.proposalRevision,
        };
        trustedPresentations = review.presentations.map((presentation) => ({
          sourceProductIdentity: presentation.sourceProductIdentity,
          categoryId: presentation.categoryId,
          displayName: presentation.displayName,
          ...(presentation.brand ? { brand: presentation.brand } : {}),
          ...(presentation.openFoodFactsReference
            ? { openFoodFactsReference: presentation.openFoodFactsReference }
            : {}),
          productFamily: presentation.productFamily,
        }));
      } else if (parsed.presentations) {
        trustedPresentations = parsed.presentations!.map((presentation) => ({
          ...presentation,
          displayName: null,
          productFamily: null,
        }));
      } else {
        trustedPresentations = [];
      }

      const backend = readDecoratedBackend(app);
      if (!backend) {
        return reply.code(503).send({
          code: "system.dependency_unready",
          title: "The staged inventory service is unavailable.",
        });
      }

      const loaded = await loadValidatedRows(backend, profile, {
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

      if (existingScope?.sourceSnapshot &&
        snapshotIsOlderOrAmbiguous(loaded.sourceSnapshot, existingScope.sourceSnapshot)) {
        return reply.code(409).send({
          code: "catalog.stale_snapshot",
          title: "A newer inventory snapshot has already been applied. Refresh before publishing this older snapshot.",
        });
      }

      const products: CatalogProductRecord[] = existingScope
        ? structuredClone([...existingScope.products])
        : [];
      const existingListings = indexExistingListings(products);
      const productIndexById = new Map(products.map((product, index) => [product.id, index] as const));
      const disappearance = existingScope
        ? recurringDisappearancePlan(existingScope.publicationKey, parsed, loaded.rows, products, existingListings)
        : null;
      if (disappearance) {
        const ordinaryConfirmed = parsed.disappearanceConfirmationToken === disappearance.confirmationToken;
        const massConfirmed = !disappearance.suspiciousMassDisappearance ||
          parsed.massDisappearanceConfirmationToken === disappearance.massDisappearanceConfirmationToken;
        if (!ordinaryConfirmed || !massConfirmed) {
          return reply.code(409).send({
            code: disappearance.suspiciousMassDisappearance
              ? "catalog.recurring_mass_disappearance_confirmation_required"
              : "catalog.recurring_disappearance_confirmation_required",
            title: disappearance.suspiciousMassDisappearance
              ? "This complete snapshot would make most existing listings unavailable. Review the mass disappearance before applying it."
              : "Review the listings missing from this complete snapshot before making them unavailable.",
            disappearance: {
              count: disappearance.items.length,
              consequence: "Confirming this complete snapshot will make these Store Listings unavailable while preserving their catalog identity and history.",
              suspiciousMassDisappearance: disappearance.suspiciousMassDisappearance,
              confirmationToken: disappearance.confirmationToken,
              ...(disappearance.massDisappearanceConfirmationToken
                ? { massDisappearanceConfirmationToken: disappearance.massDisappearanceConfirmationToken }
                : {}),
            },
          });
        }
      }

      const presentations = new Map(
        trustedPresentations.map((presentation) => [presentation.sourceProductIdentity, presentation]),
      );
      let canonicalVariants: ReadonlyMap<string, CanonicalVariantRecord>;
      const gtins = new Set<string>();
      try {
        for (const row of loaded.rows) {
          if (!row.barcode) continue;
          const gtin = normalizeTrustworthyGtin(row.barcode);
          if (gtin) gtins.add(gtin);
        }
        canonicalVariants = await catalogState.readCanonicalVariants([...gtins]);
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. The existing catalog was not changed.",
        });
      }
      if (parsed.previewToken === null) {
        return reply.code(409).send({
          code: "catalog.preview_required",
          title: "Review the current before/after import diff before applying it.",
        });
      }
      if (parsed.previewToken !== catalogPreviewBindingToken({
        importId: publicationKey,
        baselinePublicationKey: existingScope?.publicationKey ?? null,
        relevantGtins: [...gtins],
        canonicalVariants,
      })) {
        return reply.code(409).send({
          code: "catalog.preview_stale",
          title: "The store or shared catalog changed after this import was reviewed. Review the current diff again before applying it.",
        });
      }
      const canonicalDecisions: CanonicalCatalogDecision[] = [];
      const familyProducts = familyProductPresentations(loaded.rows, presentations, canonicalVariants);
      const publicationRows = loaded.rows.map((row) => publicationRow(
        row,
        presentations,
        familyProducts,
        products,
        productIndexById,
        existingListings,
        existingScope !== null,
        canonicalVariants,
        canonicalDecisions,
      ));
      const quarantinedGtins = new Set(
        canonicalDecisions
          .filter((decision): decision is Extract<CanonicalCatalogDecision, { type: "quarantine" }> =>
            decision.type === "quarantine")
          .map((decision) => decision.gtin),
      );
      const rows = publicationRows.map((row, index) => {
        const barcode = loaded.rows[index]?.barcode;
        const gtin = barcode ? normalizeTrustworthyGtin(barcode) : undefined;
        return gtin && quarantinedGtins.has(gtin)
          ? { ...row, verificationState: "Quarantined" as const }
          : row;
      });
      if (disappearance) markMissingListingsUnavailable(products, disappearance.items);
      const result: CatalogPublicationResultRecord = {
        summary: {
          total: rows.length,
          published: rows.filter((row) => row.status === "published").length,
          unpublished: rows.filter((row) => row.status === "unpublished").length,
          ...(rows.some((row) => row.status === "not_updated")
            ? { notUpdated: rows.filter((row) => row.status === "not_updated").length }
            : {}),
          ...(disappearance ? { madeUnavailable: disappearance.items.length } : {}),
        },
        rows,
      };

      if (existingScope) {
        try {
          const persisted = await catalogState.replaceScopeIfCurrent(
            request.params.storeId,
            request.params.outletId,
            existingScope.publicationKey,
            { publicationKey, products, result, sourceSnapshot: loaded.sourceSnapshot },
            canonicalDecisions,
            enrichmentGuard,
          );
          if (!persisted.replaced) {
            if (persisted.record.publicationKey === publicationKey) {
              return reply.code(201).send(persisted.record.result);
            }
            return reply.code(409).send({
              code: "catalog.publication_changed",
              title: "The store catalog changed while this publication was applying. Refresh the import and try again.",
            });
          }
          return reply.code(201).send(persisted.record.result);
        } catch (error) {
          if (error instanceof CatalogEnrichmentReviewChangedError) {
            return reply.code(409).send({
              code: "catalog.enrichment_review_mismatch",
              title: "The accepted names and categories changed while this publication was applying. Review the current import again.",
            });
          }
          if (error instanceof CatalogImportReplayConflictError) {
            return reply.code(409).send({
              code: "catalog.import_already_applied",
              title: "This exact import was already applied earlier and is no longer current. Review a new import snapshot instead.",
            });
          }
          return reply.code(503).send({
            code: "catalog.persistence_unavailable",
            title: "Catalog persistence is unavailable. The existing catalog was not changed.",
          });
        }
      }

      let persisted: Awaited<ReturnType<CatalogState["publishFirstScope"]>>;
      try {
        persisted = await catalogState.publishFirstScope(
          request.params.storeId,
          request.params.outletId,
          { publicationKey, products, result, sourceSnapshot: loaded.sourceSnapshot },
          canonicalDecisions,
          enrichmentGuard,
        );
      } catch (error) {
        if (error instanceof CatalogEnrichmentReviewChangedError) {
          return reply.code(409).send({
            code: "catalog.enrichment_review_mismatch",
            title: "The accepted names and categories changed while this publication was applying. Review the current import again.",
          });
        }
        if (error instanceof CatalogImportReplayConflictError) {
          return reply.code(409).send({
            code: "catalog.import_already_applied",
            title: "This exact import was already applied earlier and is no longer current. Review a new import snapshot instead.",
          });
        }
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. The existing catalog was not changed.",
        });
      }

      if (!persisted.created) {
        if (persisted.record.publicationKey !== publicationKey) {
          return reply.code(409).send({
            code: "catalog.publication_changed",
            title: "The store catalog changed while this publication was applying. Refresh the import and try again.",
          });
        }
        return reply.code(201).send(persisted.record.result);
      }

      return reply.code(201).send(result);
    },
  );
}

function familyProductPresentations(
  rows: readonly PreparedRow[],
  presentations: ReadonlyMap<string, TrustedPresentation>,
  canonicalVariants: ReadonlyMap<string, CanonicalVariantRecord>,
): ReadonlyMap<string, FamilyProductPresentation> {
  const candidates = new Map<string, Readonly<{
    sourceProductIdentity: string;
    presentation: FamilyProductPresentation;
  }>>();
  const imageCandidates = new Map<string, Readonly<{
    sourceProductIdentity: string;
    reference: OpenFoodFactsReferenceCandidate;
  }>>();
  for (const row of rows) {
    if (row.errors.length > 0 || !row.sourceProductIdentity) continue;
    const presentation = presentations.get(row.sourceProductIdentity);
    const family = presentation?.productFamily;
    if (!presentation || !family) continue;
    const placement = categoryPlacement(presentation.categoryId);
    if (!placement) continue;
    if (presentation.openFoodFactsReference?.image) {
      const currentImage = imageCandidates.get(family.productId);
      if (!currentImage || currentImage.sourceProductIdentity.localeCompare(row.sourceProductIdentity) > 0) {
        imageCandidates.set(family.productId, {
          sourceProductIdentity: row.sourceProductIdentity,
          reference: presentation.openFoodFactsReference,
        });
      }
    }
    const current = candidates.get(family.productId);
    if (current && current.sourceProductIdentity.localeCompare(row.sourceProductIdentity) <= 0) continue;
    candidates.set(family.productId, {
      sourceProductIdentity: row.sourceProductIdentity,
      presentation: {
        product: {
          id: family.productId,
          name: family.displayName,
          images: [],
          categoryId: placement.rootCategoryId,
          ...(placement.subcategoryId ? { subcategoryId: placement.subcategoryId } : {}),
          ...(row.brand
            ? { brand: row.brand }
            : presentation.brand
              ? { brand: presentation.brand }
              : {}),
        },
      },
    });
  }

  const result = new Map<string, FamilyProductPresentation>(
    [...candidates].map(([productId, candidate]) => {
      const imageReference = imageCandidates.get(productId)?.reference;
      return [
        productId,
        {
          product: {
            ...candidate.presentation.product,
            images: imageReference?.image ? [imageReference.image.url] : [],
          },
          ...(imageReference ? { openFoodFactsReference: imageReference } : {}),
        },
      ] as const;
    }),
  );
  const verified = [...canonicalVariants.values()]
    .filter((variant) => variant.verificationState === "Verified")
    .sort((left, right) => left.gtin.localeCompare(right.gtin));
  const anchoredProductIds = new Set<string>();
  for (const variant of verified) {
    if (anchoredProductIds.has(variant.product.id)) continue;
    const candidate = result.get(variant.product.id);
    const useValidatedOffImage =
      variant.product.images.length === 0 &&
      candidate?.openFoodFactsReference?.image !== undefined &&
      candidate.product.images.length > 0;
    result.set(
      variant.product.id,
      useValidatedOffImage
        ? {
            product: { ...variant.product, images: candidate.product.images },
            openFoodFactsReference: candidate.openFoodFactsReference,
          }
        : { product: variant.product },
    );
    anchoredProductIds.add(variant.product.id);
  }
  return result;
}

function openFoodFactsCanonicalProvenance(
  structuredCandidate: OpenFoodFactsReferenceCandidate | undefined,
  imageCandidate: OpenFoodFactsReferenceCandidate | undefined,
): Pick<Extract<CanonicalCatalogDecision, { type: "verify" }>["provenance"], "openFoodFacts"> | Record<never, never> {
  const structuredData = structuredCandidate
    ? {
        ...structuredCandidate.provenance,
        ...(structuredCandidate.name ? { name: structuredCandidate.name } : {}),
        ...(structuredCandidate.brand ? { brand: structuredCandidate.brand } : {}),
        ...(structuredCandidate.quantity ? { quantity: structuredCandidate.quantity } : {}),
      }
    : undefined;
  const image = imageCandidate?.image
    ? {
        ...imageCandidate.provenance,
        url: imageCandidate.image.url,
        imageSource: imageCandidate.image.source,
        imageLicense: imageCandidate.image.license,
      }
    : undefined;
  if (!structuredData && !image) return {};
  return {
    openFoodFacts: {
      ...(structuredData ? { structuredData } : {}),
      ...(image ? { image } : {}),
    },
  };
}

function publicationRow(
  row: PreparedRow,
  presentations: ReadonlyMap<string, TrustedPresentation>,
  familyProducts: ReadonlyMap<string, FamilyProductPresentation>,
  products: CatalogProductRecord[],
  productIndexById: Map<string, number>,
  existingListings: ReadonlyMap<string, ExistingListingLocation>,
  recurringSnapshot: boolean,
  canonicalVariants: ReadonlyMap<string, CanonicalVariantRecord>,
  canonicalDecisions: CanonicalCatalogDecision[],
) {
  const existing = row.sourceProductIdentity
    ? existingListings.get(row.sourceProductIdentity)
    : undefined;
  if (row.errors.length > 0) {
    if (existing) return notUpdatedKnownPublicationRow(row, products, existing);
    return {
      sourceRowNumber: row.sourceRowNumber,
      sourceProductIdentity: row.sourceProductIdentity,
      status: "unpublished" as const,
      errors: row.errors,
      warnings: row.warnings,
    };
  }

  const sourceProductIdentity = row.sourceProductIdentity!;
  if (existing) return updateKnownPublicationRow(row, products, existing);

  const presentation = presentations.get(sourceProductIdentity);
  const gtin = row.barcode ? normalizeTrustworthyGtin(row.barcode) : undefined;
  const persistedCanonicalVariant = gtin ? canonicalVariants.get(gtin) ?? null : null;
  const pendingCanonicalVariant = gtin
    ? canonicalDecisions.find(
        (decision): decision is Extract<CanonicalCatalogDecision, { type: "verify" }> =>
          decision.type === "verify" && decision.canonicalVariant.gtin === gtin,
      )?.canonicalVariant
    : undefined;
  const canonicalVariant = persistedCanonicalVariant ?? pendingCanonicalVariant ?? null;
  if (canonicalVariant?.verificationState === "Quarantined") {
    return blockedCanonicalPublicationRow(
      row,
      "catalog.gtin_quarantined",
      "This GTIN is quarantined and cannot be reused until its canonical conflict is reviewed.",
    );
  }
  if (canonicalVariant?.verificationState === "Verified") {
    if (materialCanonicalConflict(row, canonicalVariant)) {
      addCanonicalDecision(canonicalDecisions, {
        type: "quarantine",
        gtin: canonicalVariant.gtin,
        canonicalVariantId: canonicalVariant.canonicalVariantId,
      });
      return blockedCanonicalPublicationRow(
        row,
        "catalog.gtin_conflict_quarantined",
        "This source evidence materially conflicts with the Verified GTIN and was quarantined for review.",
      );
    }
    let reusableCanonical = canonicalVariant;
    const validatedReference = presentation?.openFoodFactsReference;
    if (
      persistedCanonicalVariant &&
      canonicalVariant.product.images.length === 0 &&
      validatedReference?.image &&
      validatedReference.gtin === canonicalVariant.gtin
    ) {
      canonicalDecisions.push({
        type: "enrich_image",
        gtin: canonicalVariant.gtin,
        canonicalVariantId: canonicalVariant.canonicalVariantId,
        imageUrl: validatedReference.image.url,
        provenance: {
          ...validatedReference.provenance,
          imageSource: validatedReference.image.source,
          imageLicense: validatedReference.image.license,
        },
      });
      reusableCanonical = {
        ...canonicalVariant,
        product: { ...canonicalVariant.product, images: [validatedReference.image.url] },
      };
    }
    if (persistedCanonicalVariant) {
      addCanonicalDecision(canonicalDecisions, {
        type: "reuse",
        gtin: canonicalVariant.gtin,
        canonicalVariantId: canonicalVariant.canonicalVariantId,
      });
    }
    return reusedCanonicalPublicationRow(row, reusableCanonical, products, productIndexById);
  }
  if (recurringSnapshot && !presentation) {
    return {
      sourceRowNumber: row.sourceRowNumber,
      sourceProductIdentity,
      status: "unpublished" as const,
      errors: [{
        code: "catalog.recurring_new_product_pending",
        field: "sourceProductIdentity",
        message: "This Source SKU is new to the store catalog and remains pending without blocking known inventory updates.",
      }],
      warnings: row.warnings,
    };
  }
  if (!presentation) {
    return {
      sourceRowNumber: row.sourceRowNumber,
      sourceProductIdentity,
      status: "unpublished" as const,
      errors: [{
        code: "catalog.presentation_required",
        field: "categoryId",
        message: "Choose a Zapna category for this ready Source SKU before publishing it.",
      }],
      warnings: row.warnings,
    };
  }

  const placement = categoryPlacement(presentation.categoryId)!;
  const productId = presentation.productFamily?.productId ?? randomUUID();
  const familyProductPresentation = presentation.productFamily ? familyProducts.get(productId) : undefined;
  const familyProduct = familyProductPresentation?.product;
  const listingId = randomUUID();
  const sellingPricePaise = row.sellingPricePaise!;
  const sourceMrpPaise = row.mrpPaise;
  const customerMrpPaise = sourceMrpPaise ?? sellingPricePaise;
  const sourceName = row.sourceName!;
  const rawName = row.rawName!;
  const customerName = presentation.displayName ?? sourceName;
  const productName = presentation.productFamily?.displayName ?? customerName;
  const variantLabel = presentation.productFamily?.variantLabel ?? customerName;
  const packBaseQuantity = presentation.productFamily?.packBaseQuantity;
  const stockQuantity = row.stockQuantity!;
  const onlineStockQuantity = row.onlineStockQuantity!;
  const inStock = onlineStockQuantity > 0;

  const listing: CatalogProductRecord["variants"][number] = {
      id: listingId,
      label: variantLabel,
      price: sellingPricePaise,
      mrp: customerMrpPaise,
      displayPrice: formatPaise(sellingPricePaise),
      ...(sourceMrpPaise !== null && sourceMrpPaise > sellingPricePaise
        ? {
            displayOriginalPrice: formatPaise(sourceMrpPaise),
            displayDiscount: `${Math.round(((sourceMrpPaise - sellingPricePaise) * 100) / sourceMrpPaise)}% OFF`,
          }
        : {}),
      unitLabel: variantLabel,
      inStock,
      ...(packBaseQuantity === undefined ? {} : { packBaseQuantity }),
      source: {
        sourceProductIdentity,
        itemCode: row.itemCode,
        barcode: row.barcode,
        rawName,
        rawCategory: row.rawCategory,
        sellingPricePaise,
        mrpPaise: sourceMrpPaise,
        stockQuantity,
        onlineStockQuantity,
        available: inStock,
      },
  };
  const existingFamilyIndex = productIndexById.get(productId) ?? -1;
  let product: CatalogProductRecord;
  if (existingFamilyIndex >= 0) {
    const existingFamily = products[existingFamilyIndex]!;
    product = {
      ...existingFamily,
      ...(existingFamily.images.length === 0 && familyProduct?.images.length
        ? { images: familyProduct.images }
        : {}),
      variants: [...existingFamily.variants, listing],
    };
    products[existingFamilyIndex] = product;
  } else {
    product = {
      ...(familyProduct ?? {
        id: productId,
        name: productName,
        images: presentation.openFoodFactsReference?.image
          ? [presentation.openFoodFactsReference.image.url]
          : [],
        categoryId: placement.rootCategoryId,
        ...(placement.subcategoryId ? { subcategoryId: placement.subcategoryId } : {}),
        ...(row.brand
          ? { brand: row.brand }
          : presentation.brand
            ? { brand: presentation.brand }
            : {}),
      }),
      etaMins: 0,
      variants: [listing],
    };
    products.push(product);
    productIndexById.set(product.id, products.length - 1);
  }

  let verificationState: "Candidate" | "Verified" | undefined;
  if (gtin && canonicalVariant === null && presentation.displayName !== null) {
    const canonicalProduct = familyProduct ?? (() => {
      const { variants: _variants, etaMins: _etaMins, ...productPresentation } = product;
      return productPresentation;
    })();
    canonicalDecisions.push({
      type: "verify",
      provenance: {
        source: "operator_confirmed_catalog_publication",
        sourceProductIdentity,
        ...openFoodFactsCanonicalProvenance(
          presentation.openFoodFactsReference,
          presentation.productFamily
            ? familyProductPresentation?.openFoodFactsReference
            : presentation.openFoodFactsReference,
        ),
      },
      canonicalVariant: {
        canonicalVariantId: randomUUID(),
        gtin,
        verificationState: "Verified",
        product: canonicalProduct,
        variant: {
          label: listing.label,
          unitLabel: listing.unitLabel,
          ...(listing.packBaseQuantity === undefined ? {} : { packBaseQuantity: listing.packBaseQuantity }),
        },
      },
    });
    verificationState = "Verified";
  } else if (gtin && canonicalVariant === null) {
    verificationState = "Candidate";
  }

  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity,
    status: "published" as const,
    ...(verificationState ? { verificationState } : {}),
    productId,
    listingId,
    errors: [],
    warnings: row.warnings,
  };
}

function notUpdatedKnownPublicationRow(
  row: PreparedRow,
  products: readonly CatalogProductRecord[],
  location: ExistingListingLocation,
) {
  const product = products[location.productIndex];
  const listing = product?.variants[location.variantIndex];
  if (!product || !listing?.source) {
    throw new Error("known Source SKU lost its persisted Store Listing identity");
  }
  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity: row.sourceProductIdentity!,
    status: "not_updated" as const,
    productId: product.id,
    listingId: listing.id,
    errors: row.errors,
    warnings: row.warnings,
  };
}

function indexExistingListings(
  products: readonly CatalogProductRecord[],
): ReadonlyMap<string, ExistingListingLocation> {
  const index = new Map<string, ExistingListingLocation>();
  for (const [productIndex, product] of products.entries()) {
    for (const [variantIndex, variant] of product.variants.entries()) {
      const identity = variant.source?.sourceProductIdentity;
      if (!identity) continue;
      index.set(identity, { productIndex, variantIndex });
    }
  }
  return index;
}

type DisappearanceItem = Readonly<{
  sourceProductIdentity: string;
  location: ExistingListingLocation;
}>;

type RecurringDisappearancePlan = Readonly<{
  items: readonly DisappearanceItem[];
  suspiciousMassDisappearance: boolean;
  confirmationToken: string;
  massDisappearanceConfirmationToken: string | null;
}>;

function recurringDisappearancePlan(
  currentPublicationKey: string,
  parsed: ParsedPublicationRequest,
  rows: readonly PreparedRow[],
  products: readonly CatalogProductRecord[],
  existingListings: ReadonlyMap<string, ExistingListingLocation>,
): RecurringDisappearancePlan | null {
  const present = new Set(
    rows
      .map((row) => row.sourceProductIdentity)
      .filter((identity): identity is string => identity !== null),
  );
  const items: DisappearanceItem[] = [];
  let eligibleExistingCount = 0;
  for (const [sourceProductIdentity, location] of existingListings) {
    const listing = products[location.productIndex]?.variants[location.variantIndex];
    if (!listing?.source || listing.source.missingFromCompleteSnapshot === true) continue;
    eligibleExistingCount += 1;
    if (present.has(sourceProductIdentity)) continue;
    items.push({ sourceProductIdentity, location });
  }
  if (items.length === 0) return null;

  items.sort((left, right) => left.sourceProductIdentity.localeCompare(right.sourceProductIdentity));
  const remainingExistingCount = eligibleExistingCount - items.length;
  const suspiciousMassDisappearance = items.length >= 2 && items.length > remainingExistingCount;
  const confirmationToken = createHash("sha256")
    .update(JSON.stringify({
      version: "v5-t11-disappearance",
      currentPublicationKey,
      mappingProfileId: parsed.mappingProfileId,
      parseRunId: parsed.parseRunId,
      parseRunVersion: parsed.parseRunVersion,
      missingSourceProductIdentities: items.map((item) => item.sourceProductIdentity),
    }))
    .digest("hex");
  const massDisappearanceConfirmationToken = suspiciousMassDisappearance
    ? createHash("sha256")
        .update(`v5-t11-mass-disappearance:${confirmationToken}`)
        .digest("hex")
    : null;
  return {
    items,
    suspiciousMassDisappearance,
    confirmationToken,
    massDisappearanceConfirmationToken,
  };
}

function markMissingListingsUnavailable(
  products: CatalogProductRecord[],
  items: readonly DisappearanceItem[],
): void {
  for (const item of items) {
    const product = products[item.location.productIndex];
    const listing = product?.variants[item.location.variantIndex];
    if (!product || !listing?.source) {
      throw new Error("disappeared Source SKU lost its persisted Store Listing identity");
    }
    const variants = [...product.variants];
    variants[item.location.variantIndex] = {
      ...listing,
      inStock: false,
      source: {
        ...listing.source,
        onlineStockQuantity: 0,
        available: false,
        missingFromCompleteSnapshot: true,
      },
    };
    products[item.location.productIndex] = { ...product, variants };
  }
}

function updateKnownPublicationRow(
  row: PreparedRow,
  products: CatalogProductRecord[],
  location: ExistingListingLocation,
) {
  const product = products[location.productIndex];
  const listing = product?.variants[location.variantIndex];
  if (!product || !listing?.source) {
    throw new Error("known Source SKU lost its persisted Store Listing identity");
  }

  const sellingPricePaise = row.sellingPricePaise!;
  const sourceMrpPaise = row.mrpPaise;
  const customerMrpPaise = sourceMrpPaise ?? sellingPricePaise;
  const stockQuantity = row.stockQuantity!;
  const onlineStockQuantity = row.onlineStockQuantity!;
  const inStock = onlineStockQuantity > 0;
  const {
    displayOriginalPrice: _previousOriginalPrice,
    displayDiscount: _previousDiscount,
    ...stableListing
  } = listing;
  const variants = [...product.variants];
  variants[location.variantIndex] = {
    ...stableListing,
    price: sellingPricePaise,
    mrp: customerMrpPaise,
    displayPrice: formatPaise(sellingPricePaise),
    ...(sourceMrpPaise !== null && sourceMrpPaise > sellingPricePaise
      ? {
          displayOriginalPrice: formatPaise(sourceMrpPaise),
          displayDiscount: `${Math.round(((sourceMrpPaise - sellingPricePaise) * 100) / sourceMrpPaise)}% OFF`,
        }
      : {}),
    inStock,
    source: {
      sourceProductIdentity: row.sourceProductIdentity!,
      itemCode: row.itemCode,
      barcode: row.barcode,
      rawName: row.rawName ?? listing.source.rawName,
      rawCategory: row.rawCategory,
      sellingPricePaise,
      mrpPaise: sourceMrpPaise,
      stockQuantity,
      onlineStockQuantity,
      available: inStock,
    },
  };
  products[location.productIndex] = { ...product, variants };

  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity: row.sourceProductIdentity!,
    status: "published" as const,
    productId: product.id,
    listingId: listing.id,
    errors: [],
    warnings: row.warnings,
  };
}

function blockedCanonicalPublicationRow(
  row: PreparedRow,
  code: "catalog.gtin_conflict_quarantined" | "catalog.gtin_quarantined",
  message: string,
) {
  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity: row.sourceProductIdentity,
    status: "unpublished" as const,
    verificationState: "Quarantined" as const,
    errors: [{ code, field: "barcode", message }],
    warnings: row.warnings,
  };
}

type PackSemantic = Readonly<{
  dimension: "mass" | "volume";
  baseQuantity: number;
  configurationKey: string;
}>;

function materialCanonicalConflict(row: PreparedRow, canonicalVariant: CanonicalVariantRecord): boolean {
  const sourcePack = row.sourceName ? packSemantic(row.sourceName) : null;
  const canonicalPack = packSemantic(
    `${canonicalVariant.product.name} ${canonicalVariant.variant.label} ${canonicalVariant.variant.unitLabel}`,
  );
  if (
    sourcePack &&
    canonicalPack &&
    (sourcePack.dimension !== canonicalPack.dimension ||
      sourcePack.baseQuantity !== canonicalPack.baseQuantity ||
      sourcePack.configurationKey !== canonicalPack.configurationKey)
  ) {
    return true;
  }
  const sourceRoot = strongSourceSemanticRoot(`${row.sourceName ?? ""} ${row.rawCategory ?? ""}`);
  if (sourceRoot !== null && sourceRoot !== canonicalVariant.product.categoryId) return true;
  if (row.sourceName && materialVariantConflict(row.sourceName, canonicalVariant.product.name)) return true;

  const sourceIdentity = row.sourceName ? strongIdentitySignature(row.sourceName) : null;
  const canonicalIdentity = strongIdentitySignature(canonicalVariant.product.name);
  if (!sourceIdentity || !canonicalIdentity) return false;
  return !sourceIdentityFitsCanonical(sourceIdentity, canonicalIdentity);
}

type VariantSemantics = Readonly<{
  baseline: boolean;
  formulation: string | null;
  flavor: string | null;
  fat: string | null;
  salt: string | null;
}>;

function materialVariantConflict(sourceValue: string, canonicalValue: string): boolean {
  const source = variantSemantics(sourceValue);
  const canonical = variantSemantics(canonicalValue);
  if (source.baseline && canonical.formulation !== null) return true;
  if (canonical.baseline && source.formulation !== null) return true;
  if (source.baseline && source.flavor === null && canonical.flavor !== null) return true;
  if (canonical.baseline && canonical.flavor === null && source.flavor !== null) return true;
  return contradictoryMarker(source.formulation, canonical.formulation) ||
    contradictoryMarker(source.flavor, canonical.flavor) ||
    contradictoryMarker(source.fat, canonical.fat) ||
    contradictoryMarker(source.salt, canonical.salt);
}

function contradictoryMarker(left: string | null, right: string | null): boolean {
  return left !== null && right !== null && left !== right;
}

function variantSemantics(value: string): VariantSemantics {
  const normalized = value.toLowerCase().replace(/[-_]+/g, " ");
  const baseline = /\b(?:original|regular|classic)\b/.test(normalized);
  const formulation = firstVariantMarker(normalized, [
    ["zero", /\bzero(?:\s+sugar)?\b/],
    ["diet", /\bdiet\b/],
    ["sugar-free", /\b(?:sugar\s*free|no\s+sugar)\b/],
    ["light", /\b(?:light|lite)\b/],
    ["decaf", /\bdecaf(?:feinated)?\b/],
  ]);
  const flavor = firstVariantMarker(normalized, [
    ["chocolate", /\bchocolate\b/],
    ["vanilla", /\bvanilla\b/],
    ["strawberry", /\bstrawberry\b/],
    ["mango", /\bmango\b/],
    ["orange", /\borange\b/],
    ["lemon", /\blemon\b/],
    ["lime", /\blime\b/],
    ["mint", /\bmint\b/],
    ["cherry", /\bcherry\b/],
  ]);
  const fat = firstVariantMarker(normalized, [
    ["full-cream", /\b(?:full\s+cream|whole\s+milk)\b/],
    ["low-fat", /\b(?:low\s+fat|toned)\b/],
    ["skimmed", /\b(?:skimmed|skim)\b/],
  ]);
  const salt = firstVariantMarker(normalized, [
    ["unsalted", /\bunsalted\b/],
    ["salted", /\bsalted\b/],
  ]);
  return { baseline, formulation, flavor, fat, salt };
}

function firstVariantMarker(
  value: string,
  markers: readonly (readonly [string, RegExp])[],
): string | null {
  return markers.find(([, pattern]) => pattern.test(value))?.[0] ?? null;
}

const GENERIC_IDENTITY_TOKENS = new Set([
  "bottle",
  "btl",
  "can",
  "classic",
  "different",
  "drink",
  "item",
  "jar",
  "local",
  "original",
  "pack",
  "packet",
  "pet",
  "piece",
  "pieces",
  "product",
  "regular",
  "source",
  "taste",
  "wording",
]);

type StrongIdentitySignature = Readonly<{
  tokens: readonly string[];
}>;

function strongIdentitySignature(value: string): StrongIdentitySignature | null {
  const normalized = value
    .toLowerCase()
    .replace(/coca[\s-]*cola/g, " cocacola ")
    .replace(/\bcoke\b/g, " cocacola ")
    .replace(/\bsoft\s+drinks?\b/g, " drink ");
  const tokens = normalized.match(/[a-z][a-z0-9]*/g) ?? [];
  const strongTokens = tokens.filter((token) =>
    token.length > 2 &&
    !GENERIC_IDENTITY_TOKENS.has(token) &&
    !/^(?:ml|kg|pcs?)$/.test(token),
  );
  if (strongTokens.length === 0) return null;
  return { tokens: strongTokens };
}

function sourceIdentityFitsCanonical(
  source: StrongIdentitySignature,
  canonical: StrongIdentitySignature,
): boolean {
  const unmatchedCanonical = [...canonical.tokens];
  const unmatchedSource: string[] = [];
  for (const token of source.tokens) {
    const exactIndex = unmatchedCanonical.indexOf(token);
    if (exactIndex < 0) {
      unmatchedSource.push(token);
      continue;
    }
    unmatchedCanonical.splice(exactIndex, 1);
  }

  for (const token of unmatchedSource) {
    const spellingIndex = unmatchedCanonical.findIndex((candidate) => oneVowelCompressionApart(token, candidate));
    if (spellingIndex < 0) return false;
    unmatchedCanonical.splice(spellingIndex, 1);
  }
  return true;
}

function oneVowelCompressionApart(left: string, right: string): boolean {
  if (Math.abs(left.length - right.length) !== 1) return false;
  if (Math.min(left.length, right.length) < 5) return false;
  const shorter = left.length < right.length ? left : right;
  const longer = left.length < right.length ? right : left;
  let shortIndex = 0;
  let longIndex = 0;
  let skipped = false;
  while (shortIndex < shorter.length && longIndex < longer.length) {
    if (shorter[shortIndex] === longer[longIndex]) {
      shortIndex += 1;
      longIndex += 1;
      continue;
    }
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

function addCanonicalDecision(
  decisions: CanonicalCatalogDecision[],
  decision: Extract<CanonicalCatalogDecision, { type: "reuse" | "quarantine" }>,
): void {
  if (decision.type === "quarantine" && decisions.some((candidate) =>
    candidate.type === "quarantine" && candidate.gtin === decision.gtin)) return;
  const existingIndex = decisions.findIndex((candidate) => {
    if (candidate.type === "verify") return candidate.canonicalVariant.gtin === decision.gtin;
    return candidate.gtin === decision.gtin;
  });
  if (existingIndex < 0) {
    decisions.push(decision);
    return;
  }
  const existing = decisions[existingIndex]!;
  if (existing.type === "verify") {
    if (decision.type === "quarantine") decisions.push(decision);
    return;
  }
  if (existing.type === "quarantine" || decision.type === "reuse") return;
  decisions[existingIndex] = decision;
}

function packSemantic(value: string): PackSemantic | null {
  const multiplied = value.match(/(?:^|\s)(\d+)\s*[x\u00D7]\s*(\d+(?:\.\d+)?)\s*(ml|l|g|kg)(?=\s|$|[^a-z])/i);
  if (multiplied) {
    const count = Number(multiplied[1]);
    const quantity = basePackQuantity(Number(multiplied[2]), multiplied[3]!);
    if (Number.isSafeInteger(count) && count > 0 && quantity !== null) {
      const dimension = /^(?:ml|l)$/i.test(multiplied[3]!) ? "volume" as const : "mass" as const;
      return { dimension, baseQuantity: count * quantity, configurationKey: `${dimension}:${count}x${quantity}` };
    }
  }
  const match = value.match(/(?:^|\s)(\d+(?:\.\d+)?)\s*(ml|l|g|kg)(?=\s|$|[^a-z])/i);
  if (!match) return null;
  const quantity = basePackQuantity(Number(match[1]), match[2]!);
  if (quantity === null) return null;
  const dimension = /^(?:ml|l)$/i.test(match[2]!) ? "volume" as const : "mass" as const;
  return { dimension, baseQuantity: quantity, configurationKey: `${dimension}:1x${quantity}` };
}

function basePackQuantity(quantity: number, unit: string): number | null {
  if (!Number.isFinite(quantity) || quantity <= 0) return null;
  switch (unit.toLowerCase()) {
    case "ml":
    case "g": return quantity;
    case "l":
    case "kg": return quantity * 1000;
    default: return null;
  }
}

function reusedCanonicalPublicationRow(
  row: PreparedRow,
  canonicalVariant: CanonicalVariantRecord,
  products: CatalogProductRecord[],
  productIndexById: Map<string, number>,
) {
  const listingId = randomUUID();
  const sellingPricePaise = row.sellingPricePaise!;
  const sourceMrpPaise = row.mrpPaise;
  const customerMrpPaise = sourceMrpPaise ?? sellingPricePaise;
  const stockQuantity = row.stockQuantity!;
  const onlineStockQuantity = row.onlineStockQuantity!;
  const inStock = onlineStockQuantity > 0;
  const listing: CatalogProductRecord["variants"][number] = {
      id: listingId,
      label: canonicalVariant.variant.label,
      price: sellingPricePaise,
      mrp: customerMrpPaise,
      displayPrice: formatPaise(sellingPricePaise),
      ...(sourceMrpPaise !== null && sourceMrpPaise > sellingPricePaise
        ? {
            displayOriginalPrice: formatPaise(sourceMrpPaise),
            displayDiscount: `${Math.round(((sourceMrpPaise - sellingPricePaise) * 100) / sourceMrpPaise)}% OFF`,
          }
        : {}),
      unitLabel: canonicalVariant.variant.unitLabel,
      inStock,
      ...(canonicalVariant.variant.packBaseQuantity === undefined
        ? {}
        : { packBaseQuantity: canonicalVariant.variant.packBaseQuantity }),
      source: {
        sourceProductIdentity: row.sourceProductIdentity!,
        itemCode: row.itemCode,
        barcode: row.barcode,
        rawName: row.rawName!,
        rawCategory: row.rawCategory,
        sellingPricePaise,
        mrpPaise: sourceMrpPaise,
        stockQuantity,
        onlineStockQuantity,
        available: inStock,
      },
    };
  const existingProductIndex = productIndexById.get(canonicalVariant.product.id) ?? -1;
  if (existingProductIndex >= 0) {
    const existingProduct = products[existingProductIndex]!;
    products[existingProductIndex] = {
      ...canonicalVariant.product,
      images: canonicalVariant.product.images.length > 0
        ? canonicalVariant.product.images
        : existingProduct.images,
      etaMins: 0,
      variants: [...existingProduct.variants, listing],
    };
  } else {
    products.push({
      ...canonicalVariant.product,
      etaMins: 0,
      variants: [listing],
    });
    productIndexById.set(canonicalVariant.product.id, products.length - 1);
  }

  return {
    sourceRowNumber: row.sourceRowNumber,
    sourceProductIdentity: row.sourceProductIdentity!,
    status: "published" as const,
    verificationState: "Verified" as const,
    productId: canonicalVariant.product.id,
    listingId,
    errors: [],
    warnings: row.warnings,
  };
}

async function loadValidatedRows(
  backend: SourceSkuPreviewBackend,
  profile: CatalogPublicationMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    parseRunVersion: number;
    headers: IncomingHttpHeaders;
  }>,
): Promise<PublicationLoadResult> {
  const backendInput = {
    storeId: input.storeId,
    outletId: input.outletId,
    parseRunId: input.parseRunId,
    headers: input.headers,
  };

  let summaryResult: Awaited<ReturnType<SourceSkuPreviewBackend["readParseRunSummary"]>>;
  try {
    summaryResult = await backend.readParseRunSummary(backendInput);
  } catch {
    return dependencyUnavailable();
  }
  if (!summaryResult.ok) return summaryResult;
  if (!validSummary(summaryResult.data, input.parseRunId)) return incompatibleContract();
  if (summaryResult.data.version !== input.parseRunVersion) {
    return failure(409, "source_sku.parse_run_version_mismatch", "The staged inventory changed. Refresh the import before publishing.");
  }
  if (summaryResult.data.state !== "staged") {
    return failure(409, "source_sku.parse_run_not_staged", "The inventory parse is not in a staged state yet.");
  }

  const stagedResult = await loadStagedRows(backend, backendInput, summaryResult.data);
  if (!stagedResult.ok) return stagedResult;

  const selected = stagedResult.rows.filter((row) => row.sourceSheetName === profile.sourceShape.sheetName);
  if (selected.length === 0) return mappingDriftFailure();
  if (inferredSourceHeaderRowNumber(selected) !== profile.sourceShape.headerRowNumber) {
    return mappingDriftFailure();
  }

  const currentSourceColumns = selected[0]!.sourceColumns;
  if (selected.some((row) => !sameSourceColumns(row.sourceColumns, currentSourceColumns))) {
    return mappingDriftFailure();
  }
  const binding = bindCurrentSourceColumns(
    profile.sourceShape.headers,
    relevantSourceHeaders(profile),
    currentSourceColumns,
  );
  if (!binding.ok) return mappingDriftFailure();

  const inputRows = selected.map((row) => {
    const values: string[] = [];
    const rawValues: string[] = [];
    for (const currentColumnIndex of binding.profileColumnIndexes) {
      if (currentColumnIndex < 0) {
        values.push("");
        rawValues.push("");
        continue;
      }
      values.push(row.normalizedValues[`column:${currentColumnIndex + 1}`] ?? "");
      rawValues.push(row.rawValues![`column:${currentColumnIndex + 1}`] ?? "");
    }
    return {
      sourceRowNumber: row.rowNumber,
      values,
      rawValues,
      issueCodes: row.issueCodes,
    };
  });

  if (hasStrongCommerceTypeDrift(profile, inputRows) || hasStrongIdentityDrift(profile, inputRows)) {
    return mappingDriftFailure();
  }

  const columns = columnIndexes(profile);
  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  if (identityIndex < 0) return incompatibleContract();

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

  return {
    ok: true,
    rows: prepared,
    sourceSnapshot: { parseRunId: input.parseRunId, createdAt: summaryResult.data.createdAt },
  };
}

function prepareRow(
  row: Readonly<{
    sourceRowNumber: number;
    values: readonly string[];
    rawValues: readonly string[];
    issueCodes: readonly string[];
  }>,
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
): {
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  itemCode: string | null;
  barcode: string | null;
  sourceName: string | null;
  brand: string | null;
  rawName: string | null;
  rawCategory: string | null;
  mrpPaise: number | null;
  sellingPricePaise: number | null;
  stockQuantity: number | null;
  onlineStockQuantity: number | null;
  errors: PublicationIssue[];
  warnings: PublicationIssue[];
} {
  const errors: PublicationIssue[] = [...new Set(row.issueCodes)].map((code) => ({
    code,
    field: "sourceRow",
    message: "The staged parser reported a blocking issue for this row. Review it before publication.",
  }));
  const warnings: PublicationIssue[] = [];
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
    mrpPaise,
    sellingPricePaise,
    stockQuantity,
    onlineStockQuantity,
    errors,
    warnings,
  };
}

function columnIndexes(profile: CatalogPublicationMappingProfile): {
  itemCode?: number;
  barcode?: number;
  displayName?: number;
  brand?: number;
  category?: number;
  mrp?: number;
  sellingPrice?: number;
  stock?: number;
} {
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

async function loadStagedRows(
  backend: SourceSkuPreviewBackend,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    headers: IncomingHttpHeaders;
  }>,
  summary: SourceSkuPreviewParseRunSummary,
): Promise<
  | Readonly<{ ok: true; rows: readonly SourceSkuPreviewStagedRow[] }>
  | Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }>
> {
  const rows: SourceSkuPreviewStagedRow[] = [];
  const seenIds = new Set<string>();
  const seenCursors = new Set<string>();
  let cursor: string | undefined;

  for (let page = 0; page < MAX_PAGES; page += 1) {
    let result: Awaited<ReturnType<SourceSkuPreviewBackend["listParseRows"]>>;
    try {
      result = await backend.listParseRows({
        ...input,
        pageSize: STAGED_PAGE_SIZE,
        includeRaw: true,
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
      rows.push(row);
      if (rows.length > MAX_ROWS) return incompatibleContract();
    }

    const nextCursor = result.data.nextCursor;
    if (nextCursor === undefined) {
      if (summary.stagedRowCount !== undefined && summary.stagedRowCount !== rows.length) return incompatibleContract();
      return { ok: true, rows };
    }
    if (typeof nextCursor !== "string" || !nextCursor.trim() || seenCursors.has(nextCursor)) return incompatibleContract();
    seenCursors.add(nextCursor);
    cursor = nextCursor;
  }
  return incompatibleContract();
}

function readDecoratedBackend(app: FastifyInstance): SourceSkuPreviewBackend | null {
  const decorated = app as FastifyInstance & Record<string, unknown>;
  const backend = decorated[SOURCE_SKU_BACKEND_DECORATOR];
  return backend && typeof backend === "object" ? backend as SourceSkuPreviewBackend : null;
}

function validSummary(summary: SourceSkuPreviewParseRunSummary, parseRunId: string): boolean {
  return summary.parseRunId === parseRunId &&
    Number.isSafeInteger(summary.version) &&
    summary.version >= 1 &&
    (summary.stagedRowCount === undefined ||
      (Number.isSafeInteger(summary.stagedRowCount) && summary.stagedRowCount >= 0 && summary.stagedRowCount <= MAX_ROWS)) &&
    validSnapshotTimestamp(summary.createdAt);
}

function validSnapshotTimestamp(value: unknown): value is string {
  return typeof value === "string" && value.trim() === value && value.length > 0 && Number.isFinite(Date.parse(value));
}

function snapshotIsOlderOrAmbiguous(
  incoming: Readonly<{ parseRunId: string; createdAt: string }>,
  current: Readonly<{ parseRunId: string; createdAt: string }>,
): boolean {
  const incomingTime = Date.parse(incoming.createdAt);
  const currentTime = Date.parse(current.createdAt);
  if (incomingTime < currentTime) return true;
  return incomingTime === currentTime && incoming.parseRunId !== current.parseRunId;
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
    Array.isArray(row.issueCodes) &&
    row.issueCodes.every((code) => typeof code === "string" && code.trim().length > 0);
}

function relevantSourceHeaders(profile: CatalogPublicationMappingProfile): readonly string[] {
  return [...new Set([
    profile.sourceProductIdentity.sourceHeader,
    ...profile.mappings
      .filter((mapping) => !mapping.ignored && mapping.targetField !== null)
      .map((mapping) => mapping.sourceHeader),
  ])];
}

function parsePublicationRequest(input: PublicationRequest): ParsedPublicationRequest | null {
  if (typeof input?.mappingProfileId !== "string" || !input.mappingProfileId.trim()) return null;
  if (typeof input.parseRunId !== "string" || !input.parseRunId.trim()) return null;
  if (typeof input.parseRunVersion !== "number" || !Number.isSafeInteger(input.parseRunVersion) || input.parseRunVersion < 1) return null;

  if (input.enrichmentReviewId !== undefined &&
    (typeof input.enrichmentReviewId !== "string" || input.enrichmentReviewId.trim().length === 0)) return null;
  if (input.presentations !== undefined && !Array.isArray(input.presentations)) return null;
  if (input.disappearanceConfirmationToken !== undefined &&
    (typeof input.disappearanceConfirmationToken !== "string" || input.disappearanceConfirmationToken.trim().length === 0)) return null;
  if (input.massDisappearanceConfirmationToken !== undefined &&
    (typeof input.massDisappearanceConfirmationToken !== "string" || input.massDisappearanceConfirmationToken.trim().length === 0)) return null;
  if (input.previewToken !== undefined &&
    (typeof input.previewToken !== "string" || !/^[0-9a-f]{64}$/i.test(input.previewToken.trim()))) return null;

  const disappearanceConfirmationToken = typeof input.disappearanceConfirmationToken === "string"
    ? input.disappearanceConfirmationToken.trim()
    : null;
  const massDisappearanceConfirmationToken = typeof input.massDisappearanceConfirmationToken === "string"
    ? input.massDisappearanceConfirmationToken.trim()
    : null;
  const previewToken = typeof input.previewToken === "string"
    ? input.previewToken.trim().toLowerCase()
    : null;

  const hasReview = typeof input.enrichmentReviewId === "string";
  const hasPresentations = Array.isArray(input.presentations);
  if (hasReview && hasPresentations) return null;

  if (hasReview) {
    return {
      mappingProfileId: input.mappingProfileId.trim(),
      parseRunId: input.parseRunId.trim(),
      parseRunVersion: input.parseRunVersion,
      presentations: null,
      enrichmentReviewId: (input.enrichmentReviewId as string).trim(),
      disappearanceConfirmationToken,
      massDisappearanceConfirmationToken,
      previewToken,
    };
  }

  if (!hasPresentations) {
    return {
      mappingProfileId: input.mappingProfileId.trim(),
      parseRunId: input.parseRunId.trim(),
      parseRunVersion: input.parseRunVersion,
      presentations: null,
      enrichmentReviewId: null,
      disappearanceConfirmationToken,
      massDisappearanceConfirmationToken,
      previewToken,
    };
  }

  if (input.presentations!.length > MAX_ROWS) return null;
  const presentations: Presentation[] = [];
  const seen = new Set<string>();
  for (const value of input.presentations!) {
    if (!isRecord(value)) return null;
    if (Object.keys(value).some((key) => key !== "sourceProductIdentity" && key !== "categoryId")) return null;
    if (typeof value.sourceProductIdentity !== "string" || !value.sourceProductIdentity.trim()) return null;
    if (typeof value.categoryId !== "string" || !categoryPlacement(value.categoryId.trim())) return null;
    const sourceProductIdentity = value.sourceProductIdentity.trim();
    if (seen.has(sourceProductIdentity)) return null;
    seen.add(sourceProductIdentity);
    presentations.push({ sourceProductIdentity, categoryId: value.categoryId.trim() });
  }
  return {
    mappingProfileId: input.mappingProfileId.trim(),
    parseRunId: input.parseRunId.trim(),
    parseRunVersion: input.parseRunVersion,
    presentations,
    enrichmentReviewId: null,
    disappearanceConfirmationToken,
    massDisappearanceConfirmationToken,
    previewToken,
  };
}

function exactPublicationKey(input: ParsedPublicationRequest): string {
  if (input.enrichmentReviewId) {
    return createHash("sha256")
      .update(JSON.stringify({
        version: "v5-t06a",
        mappingProfileId: input.mappingProfileId,
        parseRunId: input.parseRunId,
        parseRunVersion: input.parseRunVersion,
        enrichmentReviewId: input.enrichmentReviewId,
      }))
      .digest("hex");
  }

  if (input.presentations === null) {
    return createHash("sha256")
      .update(JSON.stringify({
        version: "v5-t10",
        mappingProfileId: input.mappingProfileId,
        parseRunId: input.parseRunId,
        parseRunVersion: input.parseRunVersion,
      }))
      .digest("hex");
  }

  const presentations = [...input.presentations!].sort((left, right) => {
    if (left.sourceProductIdentity < right.sourceProductIdentity) return -1;
    if (left.sourceProductIdentity > right.sourceProductIdentity) return 1;
    if (left.categoryId < right.categoryId) return -1;
    if (left.categoryId > right.categoryId) return 1;
    return 0;
  });
  return createHash("sha256")
    .update(JSON.stringify({
      version: "v5-t05",
      mappingProfileId: input.mappingProfileId,
      parseRunId: input.parseRunId,
      parseRunVersion: input.parseRunVersion,
      presentations,
    }))
    .digest("hex");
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
  errors: PublicationIssue[],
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

function parseStockField(raw: string | null, errors: PublicationIssue[]): number | null {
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

function formatPaise(paise: number): string {
  const whole = Math.floor(paise / 100);
  const fraction = paise % 100;
  return fraction === 0 ? `₹${whole}` : `₹${whole}.${String(fraction).padStart(2, "0")}`;
}

function failure(
  statusCode: 409,
  code: string,
  title: string,
): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return { ok: false, problem: { statusCode, code, title } };
}

function dependencyUnavailable(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return {
    ok: false,
    problem: {
      statusCode: 503,
      code: "system.dependency_unready",
      title: "The staged inventory service is unavailable.",
    },
  };
}

function incompatibleContract(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return {
    ok: false,
    problem: {
      statusCode: 503,
      code: "contract.incompatible",
      title: "The staged inventory service returned an incompatible parse projection.",
    },
  };
}

function mappingDriftFailure(): Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }> {
  return {
    ok: false,
    problem: {
      statusCode: 409,
      code: "mapping.profile_drift_requires_review",
      title: "The inventory export shape materially changed. Create and human-confirm a fresh Mapping Profile before applying this snapshot.",
    },
  };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
