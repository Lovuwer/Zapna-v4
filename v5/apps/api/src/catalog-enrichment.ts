import { createHash, randomUUID } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import type {
  CanonicalVariantRecord,
  CatalogEnrichmentBatchRecord,
  CatalogEnrichmentProposalRecord,
  CatalogEnrichmentReviewRecord,
  CatalogOwnerImportSessionRecord,
  CatalogState,
} from "./catalog-state.js";
import { normalizeTrustworthyGtin } from "./gtin.js";
import {
  ImportModuleConflict,
  ImportModuleNotFound,
  InvalidImportSelection,
  type ImportModule,
  type PilotAuthorityProvider,
} from "./import-snapshot.js";
import type {
  GtinReferenceLookup,
  OpenFoodFactsReferenceCandidate,
} from "./open-food-facts-reference.js";
import { hasPhase1TaxonomyCategory, PHASE1_TAXONOMY } from "./phase1-taxonomy.js";
import { prepareCatalogPublicationRows } from "./catalog-publication-preparation.js";
import type {
  SourceSkuPreviewBackend,
  SourceSkuPreviewBackendProblem,
  SourceSkuPreviewParseRunSummary,
  SourceSkuPreviewStagedRow,
} from "./source-sku-preview.js";
import type { SourceSkuMappingProfile } from "./source-sku-materialization.js";
import {
  bindCurrentSourceColumns,
  hasStrongCommerceTypeDrift,
  hasStrongIdentityDrift,
  inferredSourceHeaderRowNumber,
  sameSourceColumns,
} from "./source-column-shape.js";

export type CatalogEnrichmentMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion?: number;
  confirmationState?: "human_confirmed";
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
    mappedFact?: "item_code" | "barcode" | "source_field";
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
}>) => CatalogEnrichmentMappingProfile | null | Promise<CatalogEnrichmentMappingProfile | null>;

export type AcceptedCatalogEnrichment = Readonly<{
  enrichmentReviewId: string;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  presentations: readonly Readonly<{
    sourceProductIdentity: string;
    displayName: string;
    categoryId: string;
    brand?: string;
    openFoodFactsReference?: OpenFoodFactsReferenceCandidate;
    productFamily: Readonly<{
      productId: string;
      displayName: string;
      variantLabel: string;
      packBaseQuantity?: number;
    }>;
  }>[];
}>;

export type CatalogEnrichmentReviewLookup = (input: Readonly<{
  enrichmentReviewId: string;
  storeId: string;
  outletId: string;
}>) => AcceptedCatalogEnrichment | null | Promise<AcceptedCatalogEnrichment | null>;

type ProposalRequest = Readonly<{
  mappingProfileId?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
  importSnapshotId?: unknown;
  importSnapshotVersion?: unknown;
}>;

type AcceptRequest = Readonly<{
  acceptReadyNames?: unknown;
  acceptReadyCategories?: unknown;
  acceptReadyFamilies?: unknown;
}>;

type AttentionReviewRequest = Readonly<{
  kind?: unknown;
  sourceProductIdentity?: unknown;
  sourceCategory?: unknown;
  familyRef?: unknown;
  decision?: unknown;
  categoryId?: unknown;
}>;

type Params = Readonly<{ storeId: string; outletId: string }>;
type ProposalParams = Params & Readonly<{ proposalId: string }>;

type ProductEvidence = Readonly<{
  productRef: string;
  sourceProductIdentity: string;
  sourceName: string;
  sourceBrand: string | null;
  sourceCategory: string | null;
  barcode: string | null;
  sourcePack?: UnderstoodPack;
  referenceCandidate?: OpenFoodFactsReferenceCandidate;
}>;

type ReferenceAssessment = Readonly<{
  sourceProductIdentity: string;
  status: "matching" | "conflict";
  candidate: OpenFoodFactsReferenceCandidate;
  reason?: string;
}>;

type ProviderName = Readonly<{
  productRef: string;
  displayName: string;
  confidence: number;
}>;

type ProviderSourceCategory = Readonly<{
  sourceCategory: string;
  categoryId: string | null;
  confidence: number;
}>;

type ProviderIndividualCategory = Readonly<{
  productRef: string;
  categoryId: string | null;
  confidence: number;
}>;

type ProviderFamily = Readonly<{
  displayName: string;
  confidence: number;
  members: readonly Readonly<{
    productRef: string;
    variantLabel: string;
  }>[];
}>;

type ProviderResult = Readonly<{
  names: readonly ProviderName[];
  sourceCategories: readonly ProviderSourceCategory[];
  individualCategories: readonly ProviderIndividualCategory[];
  families: readonly ProviderFamily[];
}>;

type ProposalStatus = "ready" | "attention";

type NameProposal = Readonly<{
  sourceProductIdentity: string;
  sourceName: string;
  displayName: string;
  confidence: number;
  status: ProposalStatus;
  canAcceptProposal: boolean;
  reason?: string;
}>;

type SourceCategoryProposal = Readonly<{
  sourceCategory: string;
  categoryId: string | null;
  confidence: number;
  status: ProposalStatus;
  reason?: string;
}>;

type IndividualCategoryProposal = Readonly<{
  sourceProductIdentity: string;
  sourceName: string;
  categoryId: string | null;
  confidence: number;
  status: ProposalStatus;
  reason?: string;
}>;

type FamilyProposal = Readonly<{
  familyRef: string;
  displayName: string;
  confidence: number;
  status: ProposalStatus;
  canAcceptProposal: boolean;
  members: readonly Readonly<{
    sourceProductIdentity: string;
    sourceName: string;
    variantLabel: string;
    packBaseQuantity?: number;
    canSeparate: boolean;
  }>[];
  canonicalProductId?: string;
  reason?: string;
}>;

type VerifiedImageFallback = Readonly<{
  sourceProductIdentity: string;
  canonicalVariant: CanonicalVariantRecord;
  reference: OpenFoodFactsReferenceCandidate;
}>;

type ProposalRecord = Readonly<{
  proposalId: string;
  reviewRevision: number;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  names: readonly NameProposal[];
  sourceCategories: readonly SourceCategoryProposal[];
  individualCategories: readonly IndividualCategoryProposal[];
  families: readonly FamilyProposal[];
  sourceSkuCount: number;
  excludedProductCount: number;
  excludedProductExamples: readonly Readonly<{
    sourceRowNumber: number;
    sourceProductIdentity: string | null;
    sourceName: string | null;
    issueCodes: readonly string[];
  }>[];
  products: readonly ProductEvidence[];
  references: readonly ReferenceAssessment[];
  verifiedImageFallbacks: readonly VerifiedImageFallback[];
}>;

type Coordinates = Readonly<{
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
}>;

type ParsedAttentionReview =
  | Readonly<{
      kind: "name";
      sourceProductIdentity: string;
      decision: "accept_proposal" | "keep_source";
    }>
  | Readonly<{
      kind: "category";
      sourceProductIdentity: string;
      categoryId: string;
    }>
  | Readonly<{
      kind: "source_category";
      sourceCategory: string;
      categoryId: string;
    }>
  | Readonly<{
      kind: "family";
      familyRef: string;
      decision: "accept_proposal" | "keep_separate";
    }>
  | Readonly<{
      kind: "family_member";
      familyRef: string;
      sourceProductIdentity: string;
      decision: "keep_separate";
    }>;

type LoadProblem = Readonly<{
  statusCode: 401 | 403 | 404 | 409 | 422 | 503;
  code: string;
  title: string;
}>;

type LoadResult =
  | Readonly<{
      ok: true;
      products: readonly ProductEvidence[];
      excludedProductCount: number;
      excludedProductExamples: readonly Readonly<{
        sourceRowNumber: number;
        sourceProductIdentity: string | null;
        sourceName: string | null;
        issueCodes: readonly string[];
      }>[];
    }>
  | Readonly<{ ok: false; problem: LoadProblem }>;

type EnrichmentProducts = Readonly<{
  products: readonly ProductEvidence[];
  lockedFamilies: readonly FamilyProposal[];
  sourceSkuCount: number;
  references: readonly ReferenceAssessment[];
  verifiedImageFallbacks: readonly VerifiedImageFallback[];
}>;

const SOURCE_SKU_BACKEND_DECORATOR = "sourceSkuPreviewBackend";
const STAGED_PAGE_SIZE = 100;
const MAX_ROWS = 50_000;
const MAX_PAGES = Math.ceil(MAX_ROWS / STAGED_PAGE_SIZE) + 1;
const READY_CONFIDENCE = 0.8;
const ENRICHMENT_BATCH_SIZE = 100;
const ENRICHMENT_BATCH_MAX_PRODUCT_INPUT_BYTES = 16 * 1024;
const ENRICHMENT_BATCH_CONCURRENCY = 3;
const ENRICHMENT_LOCK_RETRY_AFTER_MS = 100;
const MAX_FAMILY_IDENTITY_TYPO_VARIANTS = 32;
const MAX_FAMILY_IDENTITY_TYPO_KEY_BYTES = 256;

type EnrichmentBatchPayload = Readonly<{
  provider: ProviderResult;
  fallbackIndividual: readonly ProviderIndividualCategory[];
}>;

type EnrichmentBatchOutcome = Readonly<{ ok: true }> | Readonly<{
  ok: false;
  problem: Readonly<{ statusCode: 502 | 503; code: string; title: string }>;
}>;

type EnrichmentBatchExecution = Readonly<{
  record: CatalogEnrichmentBatchRecord;
  outcome: EnrichmentBatchOutcome;
}>;

type EnrichmentPreparationWave = Readonly<{
  acquired: true;
  persistedBatches: readonly CatalogEnrichmentBatchRecord[];
  outcomes: readonly EnrichmentBatchOutcome[];
}> | Readonly<{
  acquired: false;
  persistedBatches: readonly CatalogEnrichmentBatchRecord[];
}>;

export type EnrichmentProgress = Readonly<{
  stage: "preparing_products" | "final_checks" | "ready_for_review";
  totalProducts: number;
  completedProducts: number;
  failedProducts: number;
  totalBatches: number;
  completedBatches: number;
  failedBatches: number;
  retriedBatches: number;
  remainingBatches: number;
}>;

export function registerCatalogEnrichmentRoutes(
  app: FastifyInstance,
  getProfile: MappingProfileLookup,
  catalogState: CatalogState,
  gtinReferenceLookup?: Pick<GtinReferenceLookup, "lookupByGtin">,
  importModule?: ImportModule,
  authorityProvider?: PilotAuthorityProvider,
): CatalogEnrichmentReviewLookup {
  const serverOwnedPreparations = new Map<string, Readonly<{
    task: Promise<void>;
    abortController: AbortController;
  }>>();
  let stoppingServerOwnedPreparations = false;
  const readProposal = async (proposalId: string): Promise<ProposalRecord | null> => {
    const persisted = await catalogState.readEnrichmentProposal(proposalId);
    return persisted ? proposalRecordFromCatalog(persisted) : null;
  };
  const toCatalogEnrichmentProposalRecord = (record: ProposalRecord): CatalogEnrichmentProposalRecord => ({
    proposalId: record.proposalId,
    storeId: record.storeId,
    outletId: record.outletId,
    mappingProfileId: record.mappingProfileId,
    parseRunId: record.parseRunId,
    parseRunVersion: record.parseRunVersion,
    proposal: record,
  });
  const persistProposal = async (record: ProposalRecord): Promise<void> => {
    await catalogState.saveEnrichmentProposal(toCatalogEnrichmentProposalRecord(record));
  };
  const proposalWithProgress = async (record: ProposalRecord) => {
    const persistedBatches = await catalogState.readEnrichmentBatches(
      record.storeId,
      record.outletId,
      record.mappingProfileId,
      record.parseRunId,
      record.parseRunVersion,
    );
    return {
      ...proposalResponse(record),
      progress: completedProposalProgress(record, persistedBatches),
    };
  };
  const continuePreparationOnServer = (
    storeId: string,
    outletId: string,
    coordinates: Coordinates,
    products: readonly ProductEvidence[],
    plannedBatches: readonly (readonly ProductEvidence[])[],
  ): void => {
    if (stoppingServerOwnedPreparations) return;
    const key = JSON.stringify([
      storeId,
      outletId,
      coordinates.mappingProfileId,
      coordinates.parseRunId,
      coordinates.parseRunVersion,
    ]);
    if (serverOwnedPreparations.has(key)) return;
    const abortController = new AbortController();

    const task = (async () => {
      await new Promise<void>((resolve) => setImmediate(resolve));
      if (stoppingServerOwnedPreparations) return;
      for (;;) {
        if (stoppingServerOwnedPreparations) return;
        throwIfAborted(abortController.signal);
        const persisted = await catalogState.readEnrichmentBatches(
          storeId,
          outletId,
          coordinates.mappingProfileId,
          coordinates.parseRunId,
          coordinates.parseRunVersion,
        );
        assertBatchPlanMatches(plannedBatches, persisted);
        if (preparationBatchIndexes(plannedBatches, persisted, false).length === 0) return;

        const wave = await runEnrichmentPreparationWave({
          catalogState,
          storeId,
          outletId,
          coordinates,
          products,
          plannedBatches,
          retryFailed: false,
          signal: abortController.signal,
        });
        if (!wave.acquired) {
          await waitForAbortableDelay(ENRICHMENT_LOCK_RETRY_AFTER_MS, abortController.signal);
        }
      }
    })()
      .catch(() => undefined)
      .finally(() => {
        serverOwnedPreparations.delete(key);
      });
    serverOwnedPreparations.set(key, { task, abortController });
  };

  app.addHook("preClose", async () => {
    stoppingServerOwnedPreparations = true;
    for (const preparation of serverOwnedPreparations.values()) preparation.abortController.abort();
    await Promise.allSettled([...serverOwnedPreparations.values()].map((preparation) => preparation.task));
  });

  app.post<{ Params: Params; Body: ProposalRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals",
    async (request, reply) => {
      const coordinates = parseCoordinates(request.body);
      if (!coordinates) {
        return reply.code(400).send({
          code: "catalog.enrichment_request_invalid",
          title: "Use the confirmed mapping and current Import Snapshot when preparing the catalog.",
        });
      }

      const profile = await getProfile({
        mappingProfileId: coordinates.mappingProfileId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
      });
      if (!profile) {
        return reply.code(404).send({
          code: "catalog.enrichment_mapping_profile_not_found",
          title: "The confirmed mapping profile was not found for this store and outlet.",
        });
      }

      const existingSession = await catalogState.readOwnerImportSession(
        request.params.storeId,
        request.params.outletId,
        coordinates.parseRunId,
        coordinates.parseRunVersion,
      );
      if (existingSession?.mappingProfileId === coordinates.mappingProfileId && existingSession.enrichmentProposalId) {
        const existingProposal = await readProposal(existingSession.enrichmentProposalId);
        if (
          existingProposal &&
          existingProposal.storeId === request.params.storeId &&
          existingProposal.outletId === request.params.outletId &&
          existingProposal.mappingProfileId === coordinates.mappingProfileId &&
          existingProposal.parseRunId === coordinates.parseRunId &&
          existingProposal.parseRunVersion === coordinates.parseRunVersion
        ) {
          return reply.code(200).send(await proposalWithProgress(existingProposal));
        }
      }

      const persistedProposal = await catalogState.readEnrichmentProposalByCoordinates(
        request.params.storeId,
        request.params.outletId,
        coordinates.mappingProfileId,
        coordinates.parseRunId,
        coordinates.parseRunVersion,
      );
      if (persistedProposal) {
        const winner = proposalRecordFromCatalog(persistedProposal);
        if (winner) {
          try {
            await catalogState.updateOwnerImportSession({
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: coordinates.parseRunId,
              parseRunVersion: coordinates.parseRunVersion,
              mappingProfileId: coordinates.mappingProfileId,
              enrichmentProposalId: winner.proposalId,
            });
            return reply.code(200).send(await proposalWithProgress(winner));
          } catch {
            return reply.code(503).send({
              code: "catalog.persistence_unavailable",
              title: "The saved catalog enrichment review could not be resumed.",
            });
          }
        }
      }

      const loaded = profile.importSnapshot
        ? importModule && authorityProvider
          ? await loadMaterializedProducts(importModule, authorityProvider, profile, {
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: coordinates.parseRunId,
              parseRunVersion: coordinates.parseRunVersion,
            })
          : failure(
              503,
              "catalog.import_snapshot_unavailable",
              "Durable Import Snapshot preparation is unavailable.",
            )
        : await loadLegacyStagedProducts(app, profile, {
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            parseRunId: coordinates.parseRunId,
            parseRunVersion: coordinates.parseRunVersion,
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

      let persistedPreparationBatches: readonly CatalogEnrichmentBatchRecord[];
      try {
        persistedPreparationBatches = await catalogState.readEnrichmentBatches(
          request.params.storeId,
          request.params.outletId,
          coordinates.mappingProfileId,
          coordinates.parseRunId,
          coordinates.parseRunVersion,
        );
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Saved catalog preparation progress could not be read safely.",
        });
      }

      let enrichment: EnrichmentProducts;
      try {
        enrichment = await classifyEnrichmentProducts(
          loaded.products,
          catalogState,
          request.params.storeId,
          request.params.outletId,
          gtinReferenceLookup,
        );
      } catch {
        const persistedWinner = await catalogState.readEnrichmentProposalByCoordinates(
          request.params.storeId,
          request.params.outletId,
          coordinates.mappingProfileId,
          coordinates.parseRunId,
          coordinates.parseRunVersion,
        );
        const winner = persistedWinner ? proposalRecordFromCatalog(persistedWinner) : null;
        if (winner) {
          try {
            await catalogState.updateOwnerImportSession({
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: coordinates.parseRunId,
              parseRunVersion: coordinates.parseRunVersion,
              mappingProfileId: coordinates.mappingProfileId,
              enrichmentProposalId: winner.proposalId,
            });
            return reply.code(200).send(await proposalWithProgress(winner));
          } catch {
            // Keep the request failed until the durable session pointer can be repaired.
          }
        }
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. The catalog review was not changed.",
        });
      }
      const preparationProducts = restorePersistedPreparationProducts(
        loaded.products,
        enrichment.products,
        persistedPreparationBatches,
      );
      const products = enrichment.products;
      const providerProducts = preparationProducts.filter(providerProductEvidenceFits);
      const oversizedProducts = products.filter((product) => !providerProductEvidenceFits(product));
      const oversizedProductRefs = new Set(oversizedProducts.map((product) => product.productRef));

      let provider: ProviderResult;
      let fallbackIndividual: readonly ProviderIndividualCategory[] = [];
      if (providerProducts.length === 0) {
        provider = { names: [], sourceCategories: [], individualCategories: [], families: [] };
      } else {
        const plannedBatches = enrichmentBatchesForResume(providerProducts, persistedPreparationBatches);
        let preparation: EnrichmentPreparationWave;
        try {
          preparation = await runEnrichmentPreparationWave({
            catalogState,
            storeId: request.params.storeId,
            outletId: request.params.outletId,
            coordinates,
            products: preparationProducts,
            plannedBatches,
            retryFailed: true,
          });
          if (!preparation.acquired) {
            return reply.code(202).send({
              state: "processing",
              ...coordinates,
              progress: enrichmentProgress(preparationProducts.length, plannedBatches.length, preparation.persistedBatches),
              retryAfterMs: ENRICHMENT_LOCK_RETRY_AFTER_MS,
            });
          }
        } catch {
          return reply.code(503).send({
            code: "catalog.persistence_unavailable",
            title: "Saved catalog preparation progress could not be resumed safely.",
          });
        }
        const persistedBatches = preparation.persistedBatches;
        const progress = enrichmentProgress(preparationProducts.length, plannedBatches.length, persistedBatches);
        if (preparationBatchIndexes(plannedBatches, persistedBatches, false).length > 0) {
          continuePreparationOnServer(
            request.params.storeId,
            request.params.outletId,
            coordinates,
            preparationProducts,
            plannedBatches,
          );
        }
        const failed = preparation.outcomes.find((outcome) => !outcome.ok);
        if (failed && !failed.ok) {
          return reply.code(failed.problem.statusCode).send({
            code: failed.problem.code,
            title: failed.problem.title,
            progress,
          });
        }
        if (progress.remainingBatches > 0) {
          return reply.code(202).send({
            state: "processing",
            ...coordinates,
            progress,
          });
        }

        try {
          const payloads = persistedBatches.map((record, batchIndex) =>
            parseEnrichmentBatchPayload(record, plannedBatches[batchIndex]!));
          provider = providerResultForProducts(
            aggregateProviderResults(payloads.map((payload) => payload.provider)),
            products,
          );
          const currentProductRefs = new Set(products.map((product) => product.productRef));
          fallbackIndividual = payloads
            .flatMap((payload) => payload.fallbackIndividual)
            .filter((proposal) => currentProductRefs.has(proposal.productRef));
        } catch {
          return reply.code(503).send({
            code: "catalog.persistence_unavailable",
            title: "Saved catalog preparation results could not be validated.",
          });
        }
      }

      const nameByRef = new Map(provider.names.map((proposal) => [proposal.productRef, proposal]));
      const sourceCategoryByValue = new Map(reconcileSourceCategoryResults(provider.sourceCategories));
      for (const product of oversizedProducts) {
        if (product.sourceCategory && !sourceCategoryByValue.has(product.sourceCategory)) {
          sourceCategoryByValue.set(product.sourceCategory, {
            sourceCategory: product.sourceCategory,
            categoryId: null,
            confidence: 0,
          });
        }
      }
      const initialIndividualByRef = new Map(
        provider.individualCategories.map((proposal) => [proposal.productRef, proposal]),
      );

      const names: NameProposal[] = products.map((product) => {
        const proposal = nameByRef.get(product.productRef);
        if (!proposal && oversizedProductRefs.has(product.productRef)) {
          return {
            sourceProductIdentity: product.sourceProductIdentity,
            sourceName: product.sourceName,
            displayName: product.sourceName,
            confidence: 0,
            status: "attention" as const,
            canAcceptProposal: false,
            reason: "This source product contains too much presentation text for automated preparation and needs individual review.",
          };
        }
        if (!proposal) throw new Error("catalog enrichment provider omitted a product name proposal");
        const supported = nameSupportedByProductEvidence(product, proposal.displayName);
        const ready = proposal.confidence >= READY_CONFIDENCE && supported;
        return {
          sourceProductIdentity: product.sourceProductIdentity,
          sourceName: product.sourceName,
          displayName: proposal.displayName,
          confidence: proposal.confidence,
          status: ready ? "ready" : "attention",
          canAcceptProposal: supported,
          ...(!ready
            ? {
                reason: supported
                  ? "The proposed customer name is not confident enough for bulk acceptance."
                  : "The proposed customer name adds or changes source meaning and needs review.",
              }
            : {}),
        };
      });

      const sourceCategories: SourceCategoryProposal[] = [...sourceCategoryByValue.values()].map((proposal) => {
        const validTaxonomy = proposal.categoryId !== null && hasPhase1TaxonomyCategory(proposal.categoryId);
        const ready = proposal.confidence >= READY_CONFIDENCE && validTaxonomy;
        return {
          sourceCategory: proposal.sourceCategory,
          categoryId: validTaxonomy ? proposal.categoryId : null,
          confidence: proposal.confidence,
          status: ready ? "ready" : "attention",
          ...(!ready
            ? {
                reason: proposal.categoryId === null || !validTaxonomy
                  ? "No existing Phase 1 taxonomy category was safe to choose."
                  : "The source-category mapping is not confident enough for bulk acceptance.",
              }
            : {}),
        };
      });

      const insufficientSourceCategories = new Set(
        sourceCategories
          .filter((proposal) => proposal.status === "attention")
          .map((proposal) => proposal.sourceCategory),
      );
      const fallbackProducts = products.filter(
        (product) => product.sourceCategory !== null && insufficientSourceCategories.has(product.sourceCategory),
      );

      const individualByRef = new Map<string, ProviderIndividualCategory>([
        ...initialIndividualByRef,
        ...fallbackIndividual.map((proposal) => [proposal.productRef, proposal] as const),
      ]);
      const individualProducts = products.filter(
        (product) => product.sourceCategory === null || insufficientSourceCategories.has(product.sourceCategory),
      );
      const individualCategories: IndividualCategoryProposal[] = individualProducts.map((product) => {
        const proposal = individualByRef.get(product.productRef);
        if (!proposal) {
          return {
            sourceProductIdentity: product.sourceProductIdentity,
            sourceName: product.sourceName,
            categoryId: null,
            confidence: 0,
            status: "attention" as const,
            reason: oversizedProductRefs.has(product.productRef)
              ? "This source product contains too much presentation text for automated category preparation and needs individual review."
              : "The source category was inconsistent across preparation batches and needs review.",
          };
        }
        const validTaxonomy = proposal.categoryId !== null && hasPhase1TaxonomyCategory(proposal.categoryId);
        const ready = proposal.confidence >= READY_CONFIDENCE && validTaxonomy;
        return {
          sourceProductIdentity: product.sourceProductIdentity,
          sourceName: product.sourceName,
          categoryId: validTaxonomy ? proposal.categoryId : null,
          confidence: proposal.confidence,
          status: ready ? "ready" : "attention",
          ...(!ready
            ? {
                reason: proposal.categoryId === null || !validTaxonomy
                  ? "No existing Phase 1 taxonomy category was safe to choose for this product."
                  : "The product category is not confident enough for bulk acceptance.",
              }
            : {}),
        };
      });

      const productByRef = new Map(products.map((product) => [product.productRef, product]));
      const proposedFamilies: FamilyProposal[] = provider.families.map((family, index) => {
        const familyProducts = family.members.map((member) => productByRef.get(member.productRef)!);
        const obviousFamily = familyProductsShareConsumerIdentity(familyProducts);
        const canAcceptProposal = familyProductsCanBeConfirmed(familyProducts);
        const displayName = trustedFamilyDisplayName(
          family.displayName,
          familyProducts,
          nameByRef,
        );
        const ready = family.confidence >= READY_CONFIDENCE && obviousFamily;
        return {
          familyRef: `family-${index + 1}`,
          displayName,
          confidence: family.confidence,
          status: ready ? "ready" : "attention",
          canAcceptProposal,
          members: family.members.map((member) => {
            const product = productByRef.get(member.productRef)!;
            const pack = understoodPack(product.sourceName) ??
              (product.referenceCandidate?.quantity
                ? understoodPack(product.referenceCandidate.quantity)
                : undefined);
            const name = nameByRef.get(member.productRef);
            return {
              sourceProductIdentity: product.sourceProductIdentity,
              sourceName: product.sourceName,
              variantLabel: pack?.label ?? (name?.displayName ?? product.sourceName),
              ...(pack === undefined ? {} : { packBaseQuantity: pack.baseQuantity }),
              canSeparate: true,
            };
          }),
          ...(!ready
            ? {
                reason: !canAcceptProposal
                  ? "These Source SKUs contain materially different product, flavor, formulation, or pack-dimension evidence and cannot be one Product family."
                  : obviousFamily
                    ? "This proposed Product family is not confident enough for bulk acceptance."
                    : "This proposed Product family is plausible but the source wording is not an obvious enough match for bulk acceptance.",
              }
            : {}),
        };
      });
      const oversizedFamilies: FamilyProposal[] = oversizedProducts.map((product, index) => {
        const pack = understoodPack(product.sourceName) ??
          (product.referenceCandidate?.quantity
            ? understoodPack(product.referenceCandidate.quantity)
            : undefined);
        return {
          familyRef: `family-oversized-${index + 1}`,
          displayName: product.sourceName,
          confidence: 0,
          status: "attention",
          canAcceptProposal: true,
          members: [{
            sourceProductIdentity: product.sourceProductIdentity,
            sourceName: product.sourceName,
            variantLabel: pack?.label ?? product.sourceName,
            ...(pack === undefined ? {} : { packBaseQuantity: pack.baseQuantity }),
            canSeparate: true,
          }],
          reason: "This source product contains too much presentation text for automated Product-family preparation and remains isolated for review.",
        };
      });
      const families = mergeLockedAndProposedFamilies(
        enrichment.lockedFamilies,
        [
          ...reconcileProposedFamiliesAcrossBatches(proposedFamilies),
          ...oversizedFamilies,
        ],
      );

      const proposalId = randomUUID();
      const record: ProposalRecord = {
        proposalId,
        reviewRevision: 1,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        ...coordinates,
        names,
        sourceCategories,
        individualCategories,
        families,
        sourceSkuCount: enrichment.sourceSkuCount,
        excludedProductCount: loaded.excludedProductCount,
        excludedProductExamples: loaded.excludedProductExamples,
        products,
        references: enrichment.references,
        verifiedImageFallbacks: enrichment.verifiedImageFallbacks,
      };
      try {
        await persistProposal(record);
        await catalogState.updateOwnerImportSession({
          storeId: request.params.storeId,
          outletId: request.params.outletId,
          parseRunId: coordinates.parseRunId,
          parseRunVersion: coordinates.parseRunVersion,
          mappingProfileId: coordinates.mappingProfileId,
          enrichmentProposalId: proposalId,
        });
      } catch {
        const persistedWinner = await catalogState.readEnrichmentProposalByCoordinates(
          request.params.storeId,
          request.params.outletId,
          coordinates.mappingProfileId,
          coordinates.parseRunId,
          coordinates.parseRunVersion,
        );
        const winner = persistedWinner ? proposalRecordFromCatalog(persistedWinner) : null;
        if (winner) {
          try {
            await catalogState.updateOwnerImportSession({
              storeId: request.params.storeId,
              outletId: request.params.outletId,
              parseRunId: coordinates.parseRunId,
              parseRunVersion: coordinates.parseRunVersion,
              mappingProfileId: coordinates.mappingProfileId,
              enrichmentProposalId: winner.proposalId,
            });
            return reply.code(200).send(await proposalWithProgress(winner));
          } catch {
            // Keep the request failed until the durable session pointer can be repaired.
          }
        }
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "The catalog enrichment review could not be saved. Try again before continuing.",
        });
      }

      return reply.code(201).send(await proposalWithProgress(record));
    },
  );

  app.post<{ Params: ProposalParams; Body: AttentionReviewRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/review-attention",
    async (request, reply) => {
      const review = parseAttentionReview(request.body);
      if (!review) {
        return reply.code(400).send({
          code: "catalog.enrichment_attention_review_invalid",
          title: "Review one uncertain name or product category using the choices shown in the catalog review.",
        });
      }

      reviewLoop: for (let attempt = 0; attempt < 5; attempt += 1) {
        const persisted = await catalogState.readEnrichmentProposal(request.params.proposalId);
        const proposal = persisted ? proposalRecordFromCatalog(persisted) : null;
        if (!proposal || proposal.storeId !== request.params.storeId || proposal.outletId !== request.params.outletId) {
          return reply.code(404).send({
            code: "catalog.enrichment_proposal_not_found",
            title: "The catalog enrichment proposal was not found for this store and outlet.",
          });
        }

      if (review.kind === "name") {
        const current = proposal.names.find(
          (item) => item.sourceProductIdentity === review.sourceProductIdentity && item.status === "attention",
        );
        if (!current) {
          return reply.code(409).send({
            code: "catalog.enrichment_attention_name_not_found",
            title: "That product name is no longer waiting for review.",
          });
        }
        if (review.decision === "accept_proposal" && !current.canAcceptProposal) {
          return reply.code(409).send({
            code: "catalog.enrichment_name_unsupported",
            title: "This AI name changes the source meaning. Keep the source name instead of accepting unsupported wording.",
          });
        }

        const reviewedName: NameProposal = review.decision === "keep_source"
          ? {
              sourceProductIdentity: current.sourceProductIdentity,
              sourceName: current.sourceName,
              displayName: current.sourceName,
              confidence: 1,
              status: "ready",
              canAcceptProposal: true,
            }
          : {
              sourceProductIdentity: current.sourceProductIdentity,
              sourceName: current.sourceName,
              displayName: current.displayName,
              confidence: current.confidence,
              status: "ready",
              canAcceptProposal: true,
            };
        const updated: ProposalRecord = {
          ...proposal,
          reviewRevision: proposal.reviewRevision + 1,
          names: proposal.names.map((item) =>
            item.sourceProductIdentity === review.sourceProductIdentity ? reviewedName : item,
          ),
          families: proposal.families.map((family) => {
            if (family.members.length !== 1 || family.members[0]?.sourceProductIdentity !== review.sourceProductIdentity) {
              return family;
            }
            return {
              ...family,
              displayName: reviewedName.displayName,
              members: [{ ...family.members[0], variantLabel: reviewedName.displayName }],
            };
          }),
        };
        try {
          const saved = await catalogState.compareAndSetEnrichmentProposal(toCatalogEnrichmentProposalRecord(updated), persisted!.proposal);
          if (!saved) continue reviewLoop;
        } catch {
          return reply.code(503).send({ code: "catalog.persistence_unavailable", title: "The catalog review change could not be saved." });
        }
        return reply.send(proposalResponse(updated));
      }

      if (review.kind === "family") {
        const current = proposal.families.find(
          (item) => item.familyRef === review.familyRef && item.status === "attention",
        );
        if (!current) {
          return reply.code(409).send({
            code: "catalog.enrichment_attention_family_not_found",
            title: "That Product-family proposal is no longer waiting for review.",
          });
        }
        if (review.decision === "accept_proposal" && !current.canAcceptProposal) {
          return reply.code(409).send({
            code: "catalog.enrichment_family_conflict_requires_separation",
            title: "This Product-family proposal contains materially different products and cannot be accepted as one family.",
          });
        }
        const replacement: readonly FamilyProposal[] = review.decision === "accept_proposal"
          ? [{ ...current, status: "ready" as const, confidence: 1, reason: undefined }]
          : separateAllFamilyMembers(current, proposal.names);
        const updated: ProposalRecord = {
          ...proposal,
          reviewRevision: proposal.reviewRevision + 1,
          families: proposal.families.flatMap((item) => item.familyRef === current.familyRef ? replacement : [item]),
        };
        try {
          const saved = await catalogState.compareAndSetEnrichmentProposal(toCatalogEnrichmentProposalRecord(updated), persisted!.proposal);
          if (!saved) continue reviewLoop;
        } catch {
          return reply.code(503).send({ code: "catalog.persistence_unavailable", title: "The catalog review change could not be saved." });
        }
        return reply.send(proposalResponse(updated));
      }

      if (review.kind === "family_member") {
        const current = proposal.families.find(
          (item) => item.familyRef === review.familyRef && item.status === "attention",
        );
        const member = current?.members.find(
          (item) => item.sourceProductIdentity === review.sourceProductIdentity,
        );
        if (!current || !member) {
          return reply.code(409).send({
            code: "catalog.enrichment_attention_family_member_not_found",
            title: "That Source SKU is no longer part of the Product-family exception.",
          });
        }
        if (!member.canSeparate) {
          return reply.code(409).send({
            code: "catalog.enrichment_canonical_family_member_locked",
            title: "A previously confirmed Canonical Variant cannot be moved to another Product family.",
          });
        }
        if (current.members.length < 2) {
          return reply.code(409).send({
            code: "catalog.enrichment_family_member_already_separate",
            title: "That Source SKU is already its own Product family.",
          });
        }
        const replacement = separateOneFamilyMember(current, member, proposal.names);
        const updated: ProposalRecord = {
          ...proposal,
          reviewRevision: proposal.reviewRevision + 1,
          families: proposal.families.flatMap((item) => item.familyRef === current.familyRef ? replacement : [item]),
        };
        try {
          const saved = await catalogState.compareAndSetEnrichmentProposal(toCatalogEnrichmentProposalRecord(updated), persisted!.proposal);
          if (!saved) continue reviewLoop;
        } catch {
          return reply.code(503).send({ code: "catalog.persistence_unavailable", title: "The catalog review change could not be saved." });
        }
        return reply.send(proposalResponse(updated));
      }

      if (!hasPhase1TaxonomyCategory(review.categoryId)) {
        return reply.code(400).send({
          code: "catalog.enrichment_taxonomy_category_invalid",
          title: "Choose an existing Phase 1 Zapna category for this review.",
        });
      }
      if (review.kind === "source_category") {
        const current = proposal.sourceCategories.find(
          (item) => item.sourceCategory === review.sourceCategory && item.status === "attention",
        );
        if (!current) {
          return reply.code(409).send({
            code: "catalog.enrichment_attention_source_category_not_found",
            title: "That source-category mapping is no longer waiting for review.",
          });
        }
        const affectedProductIdentities = new Set(
          proposal.products
            .filter((product) => product.sourceCategory === review.sourceCategory)
            .map((product) => product.sourceProductIdentity),
        );
        const reviewedSourceCategory: SourceCategoryProposal = {
          sourceCategory: current.sourceCategory,
          categoryId: review.categoryId,
          confidence: 1,
          status: "ready",
        };
        const updated: ProposalRecord = {
          ...proposal,
          reviewRevision: proposal.reviewRevision + 1,
          sourceCategories: proposal.sourceCategories.map((item) =>
            item.sourceCategory === review.sourceCategory ? reviewedSourceCategory : item,
          ),
          individualCategories: proposal.individualCategories.filter(
            (item) => !affectedProductIdentities.has(item.sourceProductIdentity),
          ),
        };
        try {
          const saved = await catalogState.compareAndSetEnrichmentProposal(toCatalogEnrichmentProposalRecord(updated), persisted!.proposal);
          if (!saved) continue reviewLoop;
        } catch {
          return reply.code(503).send({ code: "catalog.persistence_unavailable", title: "The catalog review change could not be saved." });
        }
        return reply.send(proposalResponse(updated));
      }
      const current = proposal.individualCategories.find(
        (item) => item.sourceProductIdentity === review.sourceProductIdentity && item.status === "attention",
      );
      if (!current) {
        return reply.code(409).send({
          code: "catalog.enrichment_attention_category_not_found",
          title: "That product category is no longer waiting for review.",
        });
      }
      const reviewedCategory: IndividualCategoryProposal = {
        sourceProductIdentity: current.sourceProductIdentity,
        sourceName: current.sourceName,
        categoryId: review.categoryId,
        confidence: 1,
        status: "ready",
      };
      const updated: ProposalRecord = {
        ...proposal,
        reviewRevision: proposal.reviewRevision + 1,
        individualCategories: proposal.individualCategories.map((item) =>
          item.sourceProductIdentity === review.sourceProductIdentity ? reviewedCategory : item,
        ),
      };
      try {
        const saved = await catalogState.compareAndSetEnrichmentProposal(toCatalogEnrichmentProposalRecord(updated), persisted!.proposal);
        if (!saved) continue reviewLoop;
      } catch {
        return reply.code(503).send({ code: "catalog.persistence_unavailable", title: "The catalog review change could not be saved." });
      }
      return reply.send(proposalResponse(updated));
      }

      return reply.code(503).send({
        code: "catalog.enrichment_review_conflict",
        title: "The catalog review changed while this decision was being saved. Try the review again.",
      });
    },
  );

  app.post<{ Params: ProposalParams; Body: AcceptRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals/:proposalId/accept-ready",
    async (request, reply) => {
      if (!validAcceptRequest(request.body)) {
        return reply.code(400).send({
          code: "catalog.enrichment_bulk_request_invalid",
          title: "Bulk acceptance can only accept the ready name and category proposals shown for this review.",
        });
      }

      const proposal = await readProposal(request.params.proposalId);
      if (!proposal || proposal.storeId !== request.params.storeId || proposal.outletId !== request.params.outletId) {
        return reply.code(404).send({
          code: "catalog.enrichment_proposal_not_found",
          title: "The catalog enrichment proposal was not found for this store and outlet.",
        });
      }

      const existingReviewRecord = await catalogState.readEnrichmentReviewByProposal(
        request.params.storeId,
        request.params.outletId,
        proposal.proposalId,
        proposal.reviewRevision,
      );
      if (existingReviewRecord) {
        const existingReview = acceptedEnrichmentFromCatalog(existingReviewRecord);
        if (existingReview) {
          try {
            const attached = await catalogState.attachEnrichmentReviewToOwnerImportSession(existingReviewRecord, proposal);
            if (!attached) {
              return reply.code(409).send({
                code: "catalog.enrichment_review_conflict",
                title: "The catalog review changed while this acceptance was being restored. Review the current proposal again.",
              });
            }
          } catch {
            return reply.code(503).send({
              code: "catalog.persistence_unavailable",
              title: "The accepted catalog review could not be restored. No publication was enabled.",
            });
          }
          return reply.code(200).send(acceptanceResponse(proposal, existingReview));
        }
      }

      const namesByIdentity = new Map(
        proposal.names
          .filter((item) => item.status === "ready")
          .map((item) => [item.sourceProductIdentity, item]),
      );
      const sourceCategoryByValue = new Map(
        proposal.sourceCategories
          .filter((item) => item.status === "ready" && item.categoryId !== null)
          .map((item) => [item.sourceCategory, item.categoryId!]),
      );
      const individualByIdentity = new Map(
        proposal.individualCategories
          .filter((item) => item.status === "ready" && item.categoryId !== null)
          .map((item) => [item.sourceProductIdentity, item.categoryId!]),
      );
      const readyFamilyByIdentity = new Map<string, FamilyProposal>();
      for (const family of proposal.families) {
        if (family.status !== "ready") continue;
        for (const member of family.members) readyFamilyByIdentity.set(member.sourceProductIdentity, family);
      }
      const productIdByFamily = new Map(
        proposal.families
          .filter((family) => family.status === "ready")
          .map((family) => [family.familyRef, family.canonicalProductId ?? randomUUID()] as const),
      );

      const presentations = proposal.products.flatMap((product) => {
        const name = namesByIdentity.get(product.sourceProductIdentity);
        const categoryId = individualByIdentity.get(product.sourceProductIdentity) ??
          (product.sourceCategory === null ? undefined : sourceCategoryByValue.get(product.sourceCategory));
        const family = readyFamilyByIdentity.get(product.sourceProductIdentity);
        const member = family?.members.find(
          (candidate) => candidate.sourceProductIdentity === product.sourceProductIdentity,
        );
        const productId = family ? productIdByFamily.get(family.familyRef) : undefined;
        if (!name || !categoryId || !family || !member || !productId) return [];
        return [{
          sourceProductIdentity: product.sourceProductIdentity,
          displayName: name.displayName,
          categoryId,
          ...(product.sourceBrand
            ? { brand: product.sourceBrand }
            : product.referenceCandidate?.brand
              ? { brand: product.referenceCandidate.brand }
              : {}),
          ...(product.referenceCandidate
            ? { openFoodFactsReference: product.referenceCandidate }
            : {}),
          productFamily: {
            productId,
            displayName: family.displayName,
            variantLabel: member.variantLabel,
            ...(member.packBaseQuantity === undefined ? {} : { packBaseQuantity: member.packBaseQuantity }),
          },
        }];
      });

      presentations.push(...proposal.verifiedImageFallbacks.map((fallback) => ({
        sourceProductIdentity: fallback.sourceProductIdentity,
        displayName: fallback.canonicalVariant.product.name,
        categoryId: fallback.canonicalVariant.product.categoryId,
        ...(fallback.canonicalVariant.product.brand ? { brand: fallback.canonicalVariant.product.brand } : {}),
        openFoodFactsReference: fallback.reference,
        productFamily: {
          productId: fallback.canonicalVariant.product.id,
          displayName: fallback.canonicalVariant.product.name,
          variantLabel: fallback.canonicalVariant.variant.label,
          ...(fallback.canonicalVariant.variant.packBaseQuantity === undefined
            ? {}
            : { packBaseQuantity: fallback.canonicalVariant.variant.packBaseQuantity }),
        },
      })));

      const enrichmentReviewId = randomUUID();
      const accepted: AcceptedCatalogEnrichment = {
        enrichmentReviewId,
        storeId: proposal.storeId,
        outletId: proposal.outletId,
        mappingProfileId: proposal.mappingProfileId,
        parseRunId: proposal.parseRunId,
        parseRunVersion: proposal.parseRunVersion,
        presentations,
      };
      const reviewRecord: CatalogEnrichmentReviewRecord = {
        enrichmentReviewId,
        proposalId: proposal.proposalId,
        proposalRevision: proposal.reviewRevision,
        storeId: proposal.storeId,
        outletId: proposal.outletId,
        mappingProfileId: proposal.mappingProfileId,
        parseRunId: proposal.parseRunId,
        parseRunVersion: proposal.parseRunVersion,
        review: accepted,
      };
      try {
        await catalogState.saveEnrichmentReview(reviewRecord);
      } catch {
        const winnerRecord = await catalogState.readEnrichmentReviewByProposal(
          proposal.storeId,
          proposal.outletId,
          proposal.proposalId,
          proposal.reviewRevision,
        );
        const winner = winnerRecord ? acceptedEnrichmentFromCatalog(winnerRecord) : null;
        if (winner && winnerRecord) {
          try {
            const attached = await catalogState.attachEnrichmentReviewToOwnerImportSession(winnerRecord, proposal);
            if (!attached) {
              return reply.code(409).send({
                code: "catalog.enrichment_review_conflict",
                title: "The catalog review changed while this acceptance was being saved. Review the current proposal again.",
              });
            }
            return reply.code(200).send(acceptanceResponse(proposal, winner));
          } catch {
            // Keep the response failed until the durable resume marker can be repaired.
          }
        }
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "The accepted catalog review could not be saved. No publication was enabled.",
        });
      }

      try {
        const attached = await catalogState.attachEnrichmentReviewToOwnerImportSession(reviewRecord, proposal);
        if (!attached) {
          return reply.code(409).send({
            code: "catalog.enrichment_review_conflict",
            title: "The catalog review changed while this acceptance was being saved. Review the current proposal again.",
          });
        }
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "The accepted catalog review was saved but could not be made current. Refresh before publishing.",
        });
      }

      return reply.code(201).send(acceptanceResponse(proposal, accepted));
    },
  );

  return async ({ enrichmentReviewId, storeId, outletId }) => {
    const persisted = await catalogState.readEnrichmentReview(enrichmentReviewId);
    const review = persisted ? acceptedEnrichmentFromCatalog(persisted) : null;
    if (!review || review.storeId !== storeId || review.outletId !== outletId) return null;
    const currentProposal = await readProposal(persisted!.proposalId);
    if (!currentProposal ||
      currentProposal.storeId !== storeId ||
      currentProposal.outletId !== outletId ||
      currentProposal.proposalId !== persisted!.proposalId ||
      currentProposal.reviewRevision !== persisted!.proposalRevision) return null;
    return review;
  };
}

export async function readCatalogEnrichmentSessionState(
  catalogState: CatalogState,
  session: CatalogOwnerImportSessionRecord,
): Promise<Readonly<{
  proposal: ReturnType<typeof proposalResponse> | null;
  review: ReturnType<typeof acceptanceResponse> | null;
  progress: EnrichmentProgress | null;
  proposalPointerBroken: boolean;
  reviewPointerBroken: boolean;
  progressStateBroken: boolean;
}>> {
  let proposal: ProposalRecord | null = null;
  let proposalPointerBroken = false;
  if (session.enrichmentProposalId) {
    const record = await catalogState.readEnrichmentProposal(session.enrichmentProposalId);
    const parsed = record ? proposalRecordFromCatalog(record) : null;
    if (parsed && enrichmentCoordinatesMatchSession(parsed, session)) {
      proposal = parsed;
    } else {
      proposalPointerBroken = true;
    }
  }

  let review: AcceptedCatalogEnrichment | null = null;
  let reviewPointerBroken = false;
  if (session.enrichmentReviewId) {
    const record = await catalogState.readEnrichmentReview(session.enrichmentReviewId);
    const parsed = record ? acceptedEnrichmentFromCatalog(record) : null;
    if (!record || !parsed || !enrichmentCoordinatesMatchSession(parsed, session) || !proposal) {
      reviewPointerBroken = true;
    } else if (
      record.proposalId === proposal.proposalId &&
      record.proposalRevision === proposal.reviewRevision
    ) {
      review = parsed;
    }
    // A well-formed review for an older proposal revision is stale, not corrupt.
    // Resume the current proposal with no accepted review so the operator can re-accept it.
  }

  let progress: EnrichmentProgress | null = null;
  let progressStateBroken = false;
  if (session.mappingProfileId) {
    if (proposal) {
      const batches = await catalogState.readEnrichmentBatches(
        session.storeId,
        session.outletId,
        session.mappingProfileId,
        session.parseRunId,
        session.parseRunVersion,
      );
      progress = completedProposalProgress(proposal, batches);
    } else {
      const batches = await catalogState.readEnrichmentBatches(
        session.storeId,
        session.outletId,
        session.mappingProfileId,
        session.parseRunId,
        session.parseRunVersion,
      );
      if (batches.length > 0) {
        const first = batches[0]!;
        if (batches.some((batch) =>
          batch.totalProducts !== first.totalProducts ||
          batch.totalBatches !== first.totalBatches ||
          batch.batchIndex >= first.totalBatches)) {
          progressStateBroken = true;
        } else {
          progress = enrichmentProgress(
            first.totalProducts,
            first.totalBatches,
            batches,
          );
        }
      }
    }
  }

  return {
    proposal: proposal ? {
      ...proposalResponse(proposal),
      ...(progress ? { progress } : {}),
    } : null,
    review: proposal && review ? acceptanceResponse(proposal, review) : null,
    progress,
    proposalPointerBroken,
    reviewPointerBroken,
    progressStateBroken,
  };
}

function proposalRecordFromCatalog(record: CatalogEnrichmentProposalRecord): ProposalRecord | null {
  const value = record.proposal;
  if (!isRecord(value) ||
    typeof value.proposalId !== "string" ||
    typeof value.storeId !== "string" ||
    typeof value.outletId !== "string" ||
    typeof value.mappingProfileId !== "string" ||
    typeof value.parseRunId !== "string" ||
    typeof value.parseRunVersion !== "number" || !Number.isSafeInteger(value.parseRunVersion) || value.parseRunVersion < 1 ||
    !Array.isArray(value.names) ||
    !Array.isArray(value.sourceCategories) ||
    !Array.isArray(value.individualCategories) ||
    !Array.isArray(value.families) ||
    typeof value.sourceSkuCount !== "number" || !Number.isSafeInteger(value.sourceSkuCount) || value.sourceSkuCount < 0 ||
    !Array.isArray(value.products) ||
    !Array.isArray(value.references) ||
    !Array.isArray(value.verifiedImageFallbacks)) return null;
  const reviewRevision = value.reviewRevision === undefined ? 1 : value.reviewRevision;
  if (typeof reviewRevision !== "number" || !Number.isSafeInteger(reviewRevision) || reviewRevision < 1) return null;
  const excludedProductCount = value.excludedProductCount === undefined ? 0 : value.excludedProductCount;
  const excludedProductExamples = value.excludedProductExamples === undefined ? [] : value.excludedProductExamples;
  if (typeof excludedProductCount !== "number" || !Number.isSafeInteger(excludedProductCount) || excludedProductCount < 0 || !Array.isArray(excludedProductExamples)) return null;
  if (
    value.proposalId !== record.proposalId ||
    value.storeId !== record.storeId ||
    value.outletId !== record.outletId ||
    value.mappingProfileId !== record.mappingProfileId ||
    value.parseRunId !== record.parseRunId ||
    value.parseRunVersion !== record.parseRunVersion
  ) return null;
  return { ...value, reviewRevision, excludedProductCount, excludedProductExamples } as unknown as ProposalRecord;
}

function acceptedEnrichmentFromCatalog(record: CatalogEnrichmentReviewRecord): AcceptedCatalogEnrichment | null {
  const value = record.review;
  if (!isRecord(value) ||
    typeof value.enrichmentReviewId !== "string" ||
    typeof value.storeId !== "string" ||
    typeof value.outletId !== "string" ||
    typeof value.mappingProfileId !== "string" ||
    typeof value.parseRunId !== "string" ||
    typeof value.parseRunVersion !== "number" || !Number.isSafeInteger(value.parseRunVersion) || value.parseRunVersion < 1 ||
    !Array.isArray(value.presentations)) return null;
  if (
    value.enrichmentReviewId !== record.enrichmentReviewId ||
    value.storeId !== record.storeId ||
    value.outletId !== record.outletId ||
    value.mappingProfileId !== record.mappingProfileId ||
    value.parseRunId !== record.parseRunId ||
    value.parseRunVersion !== record.parseRunVersion
  ) return null;
  return value as unknown as AcceptedCatalogEnrichment;
}

function enrichmentCoordinatesMatchSession(
  value: Pick<ProposalRecord, "storeId" | "outletId" | "mappingProfileId" | "parseRunId" | "parseRunVersion">,
  session: CatalogOwnerImportSessionRecord,
): boolean {
  return value.storeId === session.storeId &&
    value.outletId === session.outletId &&
    value.mappingProfileId === session.mappingProfileId &&
    value.parseRunId === session.parseRunId &&
    value.parseRunVersion === session.parseRunVersion;
}

function acceptanceResponse(proposal: ProposalRecord, accepted: AcceptedCatalogEnrichment) {
  return {
    enrichmentReviewId: accepted.enrichmentReviewId,
    accepted: {
      names: proposal.names.filter((item) => item.status === "ready").length,
      categories:
        proposal.sourceCategories.filter((item) => item.status === "ready").length +
        proposal.individualCategories.filter((item) => item.status === "ready").length,
      families: proposal.families.filter((item) => item.status === "ready").length,
      publishableProducts: accepted.presentations.length,
    },
    attention: {
      names: proposal.names.filter((item) => item.status === "attention").length,
      categories:
        proposal.sourceCategories.filter((item) => item.status === "attention").length +
        proposal.individualCategories.filter((item) => item.status === "attention").length,
      families: proposal.families.filter((item) => item.status === "attention").length,
    },
  };
}

function proposalResponse(record: ProposalRecord) {
  const readyNames = record.names.filter((item) => item.status === "ready");
  const attentionNames = record.names.filter((item) => item.status === "attention");
  const readySourceCategories = record.sourceCategories.filter((item) => item.status === "ready");
  const attentionSourceCategories = record.sourceCategories.filter((item) => item.status === "attention");
  const readyIndividualCategories = record.individualCategories.filter((item) => item.status === "ready");
  const attentionIndividualCategories = record.individualCategories.filter((item) => item.status === "attention");
  const readyFamilies = record.families.filter((item) => item.status === "ready");
  const attentionFamilies = record.families.filter((item) => item.status === "attention");
  const productOutcomes = productOutcomeSummary(record);

  return {
    proposalId: record.proposalId,
    mappingProfileId: record.mappingProfileId,
    parseRunId: record.parseRunId,
    parseRunVersion: record.parseRunVersion,
    taxonomy: PHASE1_TAXONOMY.map((category) => ({
      categoryId: category.categoryId,
      displayName: category.displayName,
      parentCategoryId: category.parentCategoryId ?? null,
    })),
    products: productOutcomes,
    names: {
      summary: { ready: readyNames.length, attention: attentionNames.length },
      examples: record.names.slice(0, 5),
      attention: attentionNames,
    },
    categories: {
      summary: {
        ready: readySourceCategories.length + readyIndividualCategories.length,
        attention: attentionSourceCategories.length + attentionIndividualCategories.length,
      },
      sourceCategoryMappings: record.sourceCategories,
      individualMappings: record.individualCategories,
      attention: [...attentionSourceCategories, ...attentionIndividualCategories],
    },
    families: {
      summary: {
        sourceSkus: record.sourceSkuCount,
        proposedProducts: record.families.length,
        additionalVariants: Math.max(0, record.sourceSkuCount - record.families.length),
        confidentFamilies: readyFamilies.length,
        attentionFamilies: attentionFamilies.length,
      },
      examples: [
        ...record.families.filter((family) => family.members.length > 1),
        ...record.families.filter((family) => family.members.length === 1),
      ].slice(0, 5).map(familyResponse),
      attention: attentionFamilies.map(familyResponse),
    },
    references: {
      summary: {
        matching: record.references.filter((reference) => reference.status === "matching").length,
        conflicts: record.references.filter((reference) => reference.status === "conflict").length,
      },
      examples: record.references
        .filter((reference) => reference.status === "matching")
        .slice(0, 5)
        .map(referenceResponse),
      conflicts: record.references
        .filter((reference) => reference.status === "conflict")
        .map(referenceResponse),
    },
  };
}

function productOutcomeSummary(record: ProposalRecord) {
  const namesByIdentity = new Map(
    record.names.filter((item) => item.status === "ready").map((item) => [item.sourceProductIdentity, item]),
  );
  const sourceCategoryByValue = new Map(
    record.sourceCategories
      .filter((item) => item.status === "ready" && item.categoryId !== null)
      .map((item) => [item.sourceCategory, item.categoryId!]),
  );
  const individualByIdentity = new Map(
    record.individualCategories
      .filter((item) => item.status === "ready" && item.categoryId !== null)
      .map((item) => [item.sourceProductIdentity, item.categoryId!]),
  );
  const readyFamilyByIdentity = new Map<string, FamilyProposal>();
  for (const family of record.families) {
    if (family.status !== "ready") continue;
    for (const member of family.members) readyFamilyByIdentity.set(member.sourceProductIdentity, family);
  }

  const readyExamples: Array<{
    sourceProductIdentity: string;
    sourceName: string;
    displayName: string;
    categoryId: string;
    familyName: string;
    variantLabel: string;
  }> = [];
  const readyIdentities = new Set<string>();
  for (const family of record.families) {
    if (family.status !== "ready" || !family.canonicalProductId) continue;
    for (const member of family.members) {
      if (!member.canSeparate) readyIdentities.add(member.sourceProductIdentity);
    }
  }
  for (const product of record.products) {
    const name = namesByIdentity.get(product.sourceProductIdentity);
    const categoryId = individualByIdentity.get(product.sourceProductIdentity) ??
      (product.sourceCategory === null ? undefined : sourceCategoryByValue.get(product.sourceCategory));
    const family = readyFamilyByIdentity.get(product.sourceProductIdentity);
    const member = family?.members.find((candidate) => candidate.sourceProductIdentity === product.sourceProductIdentity);
    if (!name || !categoryId || !family || !member) continue;
    readyIdentities.add(product.sourceProductIdentity);
    if (readyExamples.length < 5) {
      readyExamples.push({
        sourceProductIdentity: product.sourceProductIdentity,
        sourceName: product.sourceName,
        displayName: name.displayName,
        categoryId,
        familyName: family.displayName,
        variantLabel: member.variantLabel,
      });
    }
  }
  for (const fallback of record.verifiedImageFallbacks) {
    readyIdentities.add(fallback.sourceProductIdentity);
    if (readyExamples.length < 5 && !readyExamples.some((example) => example.sourceProductIdentity === fallback.sourceProductIdentity)) {
      readyExamples.push({
        sourceProductIdentity: fallback.sourceProductIdentity,
        sourceName: fallback.canonicalVariant.product.name,
        displayName: fallback.canonicalVariant.product.name,
        categoryId: fallback.canonicalVariant.product.categoryId,
        familyName: fallback.canonicalVariant.product.name,
        variantLabel: fallback.canonicalVariant.variant.label,
      });
    }
  }

  const ready = Math.min(record.sourceSkuCount, readyIdentities.size);
  return {
    summary: {
      ready,
      attention: Math.max(0, record.sourceSkuCount - ready),
      excluded: record.excludedProductCount,
    },
    readyExamples,
    excludedExamples: record.excludedProductExamples,
  };
}

function referenceResponse(reference: ReferenceAssessment) {
  const candidate = reference.candidate;
  return {
    sourceProductIdentity: reference.sourceProductIdentity,
    status: reference.status,
    gtin: candidate.gtin,
    metadata: {
      ...(candidate.name ? { name: candidate.name } : {}),
      ...(candidate.brand ? { brand: candidate.brand } : {}),
      ...(candidate.quantity ? { quantity: candidate.quantity } : {}),
    },
    ...(candidate.image ? { image: candidate.image } : {}),
    provenance: candidate.provenance,
    ...(reference.reason ? { reason: reference.reason } : {}),
  };
}

function familyResponse(family: FamilyProposal) {
  return {
    familyRef: family.familyRef,
    displayName: family.displayName,
    confidence: family.confidence,
    status: family.status,
    canAcceptProposal: family.canAcceptProposal,
    members: family.members,
    ...(family.reason === undefined ? {} : { reason: family.reason }),
  };
}

function separateAllFamilyMembers(
  family: FamilyProposal,
  names: readonly NameProposal[],
): readonly FamilyProposal[] {
  const lockedMembers = family.members.filter((member) => !member.canSeparate);
  const separableMembers = family.members.filter((member) => member.canSeparate);
  const result: FamilyProposal[] = [];
  if (lockedMembers.length > 0) {
    result.push({
      familyRef: `${family.familyRef}-canonical`,
      displayName: family.displayName,
      confidence: 1,
      status: "ready",
      canAcceptProposal: true,
      ...(family.canonicalProductId ? { canonicalProductId: family.canonicalProductId } : {}),
      members: lockedMembers,
    });
  }
  for (const [index, member] of separableMembers.entries()) {
    result.push(singletonFamily(family, member, names, index + 1));
  }
  return result;
}

function separateOneFamilyMember(
  family: FamilyProposal,
  member: FamilyProposal["members"][number],
  names: readonly NameProposal[],
): readonly FamilyProposal[] {
  const remainingMembers = family.members.filter(
    (candidate) => candidate.sourceProductIdentity !== member.sourceProductIdentity,
  );
  const remaining = refreshFamilyAfterMemberRemoval(family, remainingMembers);
  return [remaining, singletonFamily(family, member, names, 1)];
}

function refreshFamilyAfterMemberRemoval(
  family: FamilyProposal,
  members: readonly FamilyProposal["members"][number][],
): FamilyProposal {
  if (members.length <= 1) {
    return {
      ...family,
      confidence: 1,
      status: "ready",
      canAcceptProposal: true,
      members,
      reason: undefined,
    };
  }
  const sourceNames = members.map((member) => member.sourceName);
  const obvious = familySourceNamesHaveCompatiblePacks(sourceNames) && familyIdentitiesAreObvious(sourceNames);
  const canAcceptProposal = familySourceNamesHaveCompatiblePacks(sourceNames) && familyIdentitiesCouldMatch(sourceNames);
  return {
    ...family,
    confidence: obvious ? 1 : family.confidence,
    status: obvious ? "ready" : "attention",
    canAcceptProposal,
    members,
    ...(obvious
      ? { reason: undefined }
      : {
          reason: canAcceptProposal
            ? "This remaining Product family still needs review before it can be accepted."
            : "These remaining Source SKUs still contain materially different product, flavor, formulation, or pack-dimension evidence.",
        }),
  };
}

function singletonFamily(
  family: FamilyProposal,
  member: FamilyProposal["members"][number],
  names: readonly NameProposal[],
  suffix: number,
): FamilyProposal {
  const reviewedName = names.find((name) => name.sourceProductIdentity === member.sourceProductIdentity)?.displayName;
  return {
    familyRef: `${family.familyRef}-separate-${suffix}-${member.sourceProductIdentity}`,
    displayName: reviewedName ?? (stripPackAndPackaging(member.sourceName) || member.sourceName),
    confidence: 1,
    status: "ready",
    canAcceptProposal: true,
    members: [member],
  };
}

function parseCoordinates(input: ProposalRequest): Coordinates | null {
  if (!isRecord(input)) return null;
  const keys = Object.keys(input).sort();
  if (typeof input.mappingProfileId !== "string" || !input.mappingProfileId.trim()) return null;
  const snapshotRequest = keys.length === 3 &&
    keys[0] === "importSnapshotId" &&
    keys[1] === "importSnapshotVersion" &&
    keys[2] === "mappingProfileId";
  if (snapshotRequest) {
    if (typeof input.importSnapshotId !== "string" || !input.importSnapshotId.trim()) return null;
    if (typeof input.importSnapshotVersion !== "number" || !Number.isSafeInteger(input.importSnapshotVersion) || input.importSnapshotVersion < 1) return null;
    return {
      mappingProfileId: input.mappingProfileId.trim(),
      parseRunId: input.importSnapshotId.trim(),
      parseRunVersion: input.importSnapshotVersion,
    };
  }
  const legacyRequest = keys.length === 3 &&
    keys[0] === "mappingProfileId" &&
    keys[1] === "parseRunId" &&
    keys[2] === "parseRunVersion";
  if (!legacyRequest) return null;
  if (typeof input.parseRunId !== "string" || !input.parseRunId.trim()) return null;
  if (typeof input.parseRunVersion !== "number" || !Number.isSafeInteger(input.parseRunVersion) || input.parseRunVersion < 1) return null;
  return {
    mappingProfileId: input.mappingProfileId.trim(),
    parseRunId: input.parseRunId.trim(),
    parseRunVersion: input.parseRunVersion,
  };
}

function validAcceptRequest(input: AcceptRequest): boolean {
  if (!isRecord(input)) return false;
  const keys = Object.keys(input).sort();
  return keys.length === 3 &&
    keys[0] === "acceptReadyCategories" &&
    keys[1] === "acceptReadyFamilies" &&
    keys[2] === "acceptReadyNames" &&
    input.acceptReadyNames === true &&
    input.acceptReadyCategories === true &&
    input.acceptReadyFamilies === true;
}

function parseAttentionReview(input: AttentionReviewRequest): ParsedAttentionReview | null {
  if (!isRecord(input) || typeof input.kind !== "string") return null;
  if (input.kind === "name") {
    const keys = Object.keys(input).sort();
    if (keys.length !== 3 || keys[0] !== "decision" || keys[1] !== "kind" || keys[2] !== "sourceProductIdentity") return null;
    if (typeof input.sourceProductIdentity !== "string" || !input.sourceProductIdentity.trim()) return null;
    if (input.decision !== "accept_proposal" && input.decision !== "keep_source") return null;
    return {
      kind: "name",
      sourceProductIdentity: input.sourceProductIdentity.trim(),
      decision: input.decision,
    };
  }
  if (input.kind === "category") {
    const keys = Object.keys(input).sort();
    if (keys.length !== 3 || keys[0] !== "categoryId" || keys[1] !== "kind" || keys[2] !== "sourceProductIdentity") return null;
    if (typeof input.sourceProductIdentity !== "string" || !input.sourceProductIdentity.trim()) return null;
    if (typeof input.categoryId !== "string" || !input.categoryId.trim()) return null;
    return {
      kind: "category",
      sourceProductIdentity: input.sourceProductIdentity.trim(),
      categoryId: input.categoryId.trim(),
    };
  }
  if (input.kind === "source_category") {
    const keys = Object.keys(input).sort();
    if (keys.length !== 3 || keys[0] !== "categoryId" || keys[1] !== "kind" || keys[2] !== "sourceCategory") return null;
    if (typeof input.sourceCategory !== "string" || !input.sourceCategory.trim()) return null;
    if (typeof input.categoryId !== "string" || !input.categoryId.trim()) return null;
    return {
      kind: "source_category",
      sourceCategory: input.sourceCategory.trim(),
      categoryId: input.categoryId.trim(),
    };
  }
  if (input.kind === "family") {
    const keys = Object.keys(input).sort();
    if (keys.length !== 3 || keys[0] !== "decision" || keys[1] !== "familyRef" || keys[2] !== "kind") return null;
    if (typeof input.familyRef !== "string" || !input.familyRef.trim()) return null;
    if (input.decision !== "accept_proposal" && input.decision !== "keep_separate") return null;
    return {
      kind: "family",
      familyRef: input.familyRef.trim(),
      decision: input.decision,
    };
  }
  if (input.kind === "family_member") {
    const keys = Object.keys(input).sort();
    if (keys.length !== 4 || keys[0] !== "decision" || keys[1] !== "familyRef" || keys[2] !== "kind" || keys[3] !== "sourceProductIdentity") return null;
    if (typeof input.familyRef !== "string" || !input.familyRef.trim()) return null;
    if (typeof input.sourceProductIdentity !== "string" || !input.sourceProductIdentity.trim()) return null;
    if (input.decision !== "keep_separate") return null;
    return {
      kind: "family_member",
      familyRef: input.familyRef.trim(),
      sourceProductIdentity: input.sourceProductIdentity.trim(),
      decision: "keep_separate",
    };
  }
  return null;
}

async function loadMaterializedProducts(
  importModule: ImportModule,
  authorityProvider: PilotAuthorityProvider,
  profile: CatalogEnrichmentMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    parseRunVersion: number;
  }>,
): Promise<LoadResult> {
  if (
    !profile.importSnapshot ||
    profile.importSnapshot.snapshotId !== input.parseRunId ||
    profile.importSnapshot.version !== input.parseRunVersion
  ) {
    return failure(409, "mapping.profile_snapshot_mismatch", "The confirmed Mapping Profile belongs to a different Import Snapshot revision.");
  }
  if (!isMaterializationProfile(profile)) {
    return failure(409, "source_sku.mapping_profile_not_snapshot_bound", "Confirm this Import Snapshot Mapping Profile before preparing the catalog.");
  }

  let authority;
  try {
    authority = await authorityProvider();
  } catch {
    authority = null;
  }
  if (!authority) {
    return failure(503, "catalog.import_snapshot_authority_unavailable", "The server-owned pilot store context is unavailable.");
  }
  if (authority.storeId !== input.storeId || authority.outletId !== input.outletId) {
    return failure(403, "auth.scope_forbidden", "This Import Snapshot belongs to a different store or outlet.");
  }

  try {
    const materialized = await importModule.materializeSourceSkus({
      authority,
      snapshotId: profile.importSnapshot.snapshotId,
      expectedVersion: profile.importSnapshot.version,
      mappingProfile: profile,
    });
    const excludedRows = materialized.rows.filter((row) => row.status === "error");
    const products: ProductEvidence[] = [];
    for (const row of materialized.rows) {
      if (row.status !== "ready") continue;
      const sourceProductIdentity = row.sourceFacts.sourceProductIdentity?.trim() ?? "";
      const sourceName = row.normalized.rawName?.trim() ?? "";
      if (!sourceProductIdentity || !sourceName) {
        return failure(
          503,
          "contract.incompatible",
          "A materialized Ready Source SKU is missing required identity or name evidence.",
        );
      }
      const sourcePack = materializedPackEvidence(
        row.presentationEvidence.packSize,
        row.presentationEvidence.unit,
      );
      products.push({
        productRef: `p${products.length + 1}`,
        sourceProductIdentity,
        sourceName,
        sourceBrand: row.presentationEvidence.brand,
        sourceCategory: row.presentationEvidence.category,
        barcode: row.normalized.barcode,
        ...(sourcePack ? { sourcePack } : {}),
      });
    }
    if (products.length === 0) {
      return failure(409, "catalog.enrichment_no_understood_products", "No materialized Source SKUs have both a stable source identity and source name to review.");
    }
    return {
      ok: true,
      products,
      excludedProductCount: excludedRows.length,
      excludedProductExamples: excludedRows.slice(0, 5).map((row) => ({
        sourceRowNumber: row.sourceRowNumber,
        sourceProductIdentity: row.sourceFacts.sourceProductIdentity,
        sourceName: row.sourceFacts.rawName,
        issueCodes: [...new Set(row.errors.map((error) => error.code))],
      })),
    };
  } catch (error) {
    if (error instanceof ImportModuleNotFound) {
      return failure(404, "import_snapshot.not_found", "The Import Snapshot was not found for this store and outlet.");
    }
    if (error instanceof ImportModuleConflict) {
      return failure(409, error.code, error.message);
    }
    if (error instanceof InvalidImportSelection) {
      return failure(422, error.code, error.message);
    }
    return failure(
      503,
      "catalog.import_snapshot_unavailable",
      "The durable Import Snapshot could not be materialized for catalog preparation.",
    );
  }
}

function isMaterializationProfile(
  profile: CatalogEnrichmentMappingProfile,
): profile is CatalogEnrichmentMappingProfile & SourceSkuMappingProfile {
  return profile.profileVersion === 1 &&
    profile.confirmationState === "human_confirmed" &&
    profile.importSnapshot !== undefined &&
    typeof profile.importSnapshot.snapshotId === "string" &&
    profile.importSnapshot.snapshotId.length > 0 &&
    Number.isSafeInteger(profile.importSnapshot.version) &&
    profile.importSnapshot.version > 0 &&
    /^sha256:[0-9a-f]{64}$/.test(profile.importSnapshot.sourceShapeHash) &&
    (profile.sourceProductIdentity.mappedFact === "item_code" ||
      profile.sourceProductIdentity.mappedFact === "barcode" ||
      profile.sourceProductIdentity.mappedFact === "source_field");
}

function materializedPackEvidence(
  packSize: string | null,
  unit: string | null,
): UnderstoodPack | undefined {
  if (!packSize) return undefined;
  const pack = understoodPack(packSize);
  if (pack) return pack;
  return unit ? understoodPack(`${packSize} ${unit}`) : undefined;
}

async function loadLegacyStagedProducts(
  app: FastifyInstance,
  profile: CatalogEnrichmentMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    parseRunVersion: number;
    headers: IncomingHttpHeaders;
  }>,
): Promise<LoadResult> {
  const backend = readDecoratedBackend(app);
  if (!backend) {
    return failure(503, "system.dependency_unready", "The staged inventory service is unavailable.");
  }
  return loadProductsFromStagedBackend(backend, profile, input);
}

async function loadProductsFromStagedBackend(
  backend: SourceSkuPreviewBackend,
  profile: CatalogEnrichmentMappingProfile,
  input: Readonly<{
    storeId: string;
    outletId: string;
    parseRunId: string;
    parseRunVersion: number;
    headers: IncomingHttpHeaders;
  }>,
): Promise<LoadResult> {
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
    return failure(409, "source_sku.parse_run_version_mismatch", "The staged inventory changed. Refresh the import before reviewing names and categories.");
  }
  if (summaryResult.data.state !== "staged") {
    return failure(409, "source_sku.parse_run_not_staged", "The inventory parse is not in a staged state yet.");
  }

  const staged = await loadStagedRows(backend, backendInput, summaryResult.data);
  if (!staged.ok) return staged;
  const selected = staged.rows.filter((row) => row.sourceSheetName === profile.sourceShape.sheetName);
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

  const profileOrderedRows = selected.map((row) => ({
    values: binding.profileColumnIndexes.map((currentColumnIndex) =>
      currentColumnIndex < 0 ? "" : (row.normalizedValues[`column:${currentColumnIndex + 1}`] ?? "")),
  }));
  if (hasStrongCommerceTypeDrift(profile, profileOrderedRows) || hasStrongIdentityDrift(profile, profileOrderedRows)) {
    return mappingDriftFailure();
  }

  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  const nameIndex = mappedIndex(profile, "display_name");
  const brandIndex = mappedIndex(profile, "brand");
  const categoryIndex = mappedIndex(profile, "category");
  const barcodeIndex = mappedIndex(profile, "barcode");
  const packSizeIndex = mappedIndex(profile, "pack_size");
  const unitIndex = mappedIndex(profile, "unit");
  if (identityIndex < 0 || nameIndex === undefined) return incompatibleContract();
  const currentIndex = (profileIndex: number | undefined): number | undefined => {
    if (profileIndex === undefined) return undefined;
    const resolved = binding.profileColumnIndexes[profileIndex];
    return resolved === undefined || resolved < 0 ? undefined : resolved;
  };
  const currentIdentityIndex = currentIndex(identityIndex);
  const currentNameIndex = currentIndex(nameIndex);
  const currentBrandIndex = currentIndex(brandIndex);
  const currentCategoryIndex = currentIndex(categoryIndex);
  const currentBarcodeIndex = currentIndex(barcodeIndex);
  const currentPackSizeIndex = currentIndex(packSizeIndex);
  const currentUnitIndex = currentIndex(unitIndex);
  if (currentIdentityIndex === undefined || currentNameIndex === undefined) return mappingDriftFailure();

  const prepared = prepareCatalogPublicationRows(profile, selected.map((row) => ({
    sourceRowNumber: row.rowNumber,
    values: binding.profileColumnIndexes.map((currentColumnIndex) =>
      currentColumnIndex < 0 ? "" : (row.normalizedValues[`column:${currentColumnIndex + 1}`] ?? "")),
    rawValues: binding.profileColumnIndexes.map((currentColumnIndex) => {
      if (currentColumnIndex < 0) return "";
      const key = `column:${currentColumnIndex + 1}`;
      return row.rawValues?.[key] ?? row.normalizedValues[key] ?? "";
    }),
    issueCodes: row.issueCodes,
  })));
  if (!prepared) return incompatibleContract();
  const excludedRows = prepared.filter((row) => row.errors.length > 0);
  const excludedRowNumbers = new Set(excludedRows.map((row) => row.sourceRowNumber));

  const products: ProductEvidence[] = [];
  const seenIdentities = new Set<string>();
  for (const row of selected) {
    if (excludedRowNumbers.has(row.rowNumber)) continue;
    const sourceProductIdentity = normalizedText(row.normalizedValues[`column:${currentIdentityIndex + 1}`] ?? "");
    const sourceName = normalizedText(row.normalizedValues[`column:${currentNameIndex + 1}`] ?? "");
    if (!sourceProductIdentity || !sourceName || seenIdentities.has(sourceProductIdentity)) continue;
    seenIdentities.add(sourceProductIdentity);
    const sourceCategory = currentCategoryIndex === undefined
      ? null
      : normalizedText(row.normalizedValues[`column:${currentCategoryIndex + 1}`] ?? "");
    const sourceBrand = currentBrandIndex === undefined
      ? null
      : normalizedText(row.normalizedValues[`column:${currentBrandIndex + 1}`] ?? "");
    const barcode = currentBarcodeIndex === undefined
      ? null
      : normalizedText(row.normalizedValues[`column:${currentBarcodeIndex + 1}`] ?? "");
    const sourcePack = mappedPackEvidence(row, currentPackSizeIndex, currentUnitIndex);
    products.push({
      productRef: `p${products.length + 1}`,
      sourceProductIdentity,
      sourceName,
      sourceBrand,
      sourceCategory,
      barcode,
      ...(sourcePack ? { sourcePack } : {}),
    });
  }
  if (products.length === 0) {
    return failure(409, "catalog.enrichment_no_understood_products", "No staged products have both a stable source identity and source name to review.");
  }
  return {
    ok: true,
    products,
    excludedProductCount: excludedRows.length,
    excludedProductExamples: excludedRows.slice(0, 5).map((row) => ({
      sourceRowNumber: row.sourceRowNumber,
      sourceProductIdentity: row.sourceProductIdentity,
      sourceName: row.sourceName,
      issueCodes: [...new Set(row.errors.map((error) => error.code))],
    })),
  };
}

async function classifyEnrichmentProducts(
  products: readonly ProductEvidence[],
  catalogState: Pick<CatalogState, "readCanonicalVariants" | "readScope">,
  storeId: string,
  outletId: string,
  gtinReferenceLookup?: Pick<GtinReferenceLookup, "lookupByGtin">,
): Promise<EnrichmentProducts> {
  const existingScope = await catalogState.readScope(storeId, outletId);
  const knownSourceIdentities = new Set(
    existingScope?.products.flatMap((product) =>
      product.variants.flatMap((variant) => variant.source ? [variant.source.sourceProductIdentity] : []),
    ) ?? [],
  );
  const unknownProducts = products.filter(
    (product) => !knownSourceIdentities.has(product.sourceProductIdentity),
  );
  const gtins = new Set<string>();
  for (const product of unknownProducts) {
    if (!product.barcode) continue;
    const gtin = normalizeTrustworthyGtin(product.barcode);
    if (gtin) gtins.add(gtin);
  }
  const canonicalVariants = await catalogState.readCanonicalVariants([...gtins]);
  const result: ProductEvidence[] = [];
  const references: ReferenceAssessment[] = [];
  const verifiedImageFallbacks: VerifiedImageFallback[] = [];
  const lockedByProductId = new Map<string, {
    canonical: CanonicalVariantRecord;
    members: Array<FamilyProposal["members"][number]>;
  }>();
  for (const product of unknownProducts) {
    const gtin = product.barcode ? normalizeTrustworthyGtin(product.barcode) : undefined;
    if (!gtin) {
      result.push(product);
      continue;
    }
    const canonicalVariant = canonicalVariants.get(gtin);
    if (canonicalVariant?.verificationState !== "Verified") {
      if (!canonicalVariant && gtinReferenceLookup) {
        let candidate: OpenFoodFactsReferenceCandidate | undefined;
        try {
          candidate = gtinReferenceLookup.lookupByGtin(gtin);
        } catch {
          candidate = undefined;
        }
        if (candidate) {
          const conflict = referenceConflictReason(product, gtin, candidate);
          references.push({
            sourceProductIdentity: product.sourceProductIdentity,
            status: conflict ? "conflict" : "matching",
            candidate,
            ...(conflict ? { reason: conflict } : {}),
          });
          result.push(conflict ? product : { ...product, referenceCandidate: candidate });
          continue;
        }
      }
      result.push(product);
      continue;
    }
    if (canonicalVariant.product.images.length === 0 && gtinReferenceLookup) {
      let candidate: OpenFoodFactsReferenceCandidate | undefined;
      try {
        candidate = gtinReferenceLookup.lookupByGtin(gtin);
      } catch {
        candidate = undefined;
      }
      if (candidate?.image) {
        const conflict = verifiedReferenceConflictReason(product, gtin, candidate, canonicalVariant);
        references.push({
          sourceProductIdentity: product.sourceProductIdentity,
          status: conflict ? "conflict" : "matching",
          candidate,
          ...(conflict ? { reason: conflict } : {}),
        });
        if (!conflict) {
          verifiedImageFallbacks.push({
            sourceProductIdentity: product.sourceProductIdentity,
            canonicalVariant,
            reference: candidate,
          });
        }
      }
    }
    const pack = understoodPack(product.sourceName);
    const locked = lockedByProductId.get(canonicalVariant.product.id) ?? {
      canonical: canonicalVariant,
      members: [],
    };
    locked.members.push({
      sourceProductIdentity: product.sourceProductIdentity,
      sourceName: product.sourceName,
      variantLabel: canonicalVariant.variant.label || pack?.label || product.sourceName,
      ...(canonicalVariant.variant.packBaseQuantity !== undefined
        ? { packBaseQuantity: canonicalVariant.variant.packBaseQuantity }
        : pack === undefined
          ? {}
          : { packBaseQuantity: pack.baseQuantity }),
      canSeparate: false,
    });
    lockedByProductId.set(canonicalVariant.product.id, locked);
  }
  const lockedFamilies = [...lockedByProductId.values()].map(({ canonical, members }, index): FamilyProposal => ({
    familyRef: `canonical-family-${index + 1}`,
    displayName: canonical.product.name,
    confidence: 1,
    status: "ready",
    canAcceptProposal: true,
    canonicalProductId: canonical.product.id,
    members,
  }));
  return { products: result, lockedFamilies, sourceSkuCount: unknownProducts.length, references, verifiedImageFallbacks };
}

function verifiedReferenceConflictReason(
  product: ProductEvidence,
  gtin: string,
  candidate: OpenFoodFactsReferenceCandidate,
  canonicalVariant: CanonicalVariantRecord,
): string | null {
  const sourceConflict = referenceConflictReason(product, gtin, candidate);
  if (sourceConflict) return sourceConflict;
  if (!candidate.name || !referenceIdentityCouldMatch(canonicalVariant.product.name, candidate)) {
    return "The OFF product identity conflicts with the existing Verified Zapna canonical identity.";
  }
  if (canonicalVariant.product.brand && candidate.brand &&
    canonicalName(canonicalVariant.product.brand) !== canonicalName(candidate.brand)) {
    return "The OFF brand conflicts with the existing Verified Zapna canonical brand.";
  }
  const canonicalPack = understoodPack(`${canonicalVariant.variant.label} ${canonicalVariant.variant.unitLabel}`);
  const candidatePack = candidate.quantity ? understoodPack(candidate.quantity) : understoodPack(candidate.name);
  if (canonicalPack && candidatePack && canonicalPack.configurationKey !== candidatePack.configurationKey) {
    return "The OFF pack evidence conflicts with the existing Verified Zapna canonical pack.";
  }
  return null;
}

function referenceConflictReason(
  product: ProductEvidence,
  gtin: string,
  candidate: OpenFoodFactsReferenceCandidate,
): string | null {
  if (candidate.gtin !== gtin) {
    return "The local OFF reference did not resolve to the same normalized trustworthy GTIN.";
  }
  if (!candidate.name) {
    return "The OFF reference does not have enough product identity evidence for semantic validation.";
  }

  const sourcePacks = [understoodPack(product.sourceName), product.sourcePack]
    .filter((pack): pack is UnderstoodPack => pack !== undefined);
  const candidatePack = candidate.quantity
    ? understoodPack(candidate.quantity)
    : candidate.name
      ? understoodPack(candidate.name)
      : undefined;
  if (
    candidatePack &&
    sourcePacks.some((sourcePack) =>
      sourcePack.dimension !== candidatePack.dimension ||
      sourcePack.configurationKey !== candidatePack.configurationKey)
  ) {
    return "The OFF pack evidence conflicts with the trusted store product evidence.";
  }

  if (candidate.name && !referenceIdentityCouldMatch(product.sourceName, candidate)) {
    return "The OFF product identity conflicts with the trusted store product evidence.";
  }

  if (
    product.sourceBrand &&
    candidate.brand &&
    canonicalName(product.sourceBrand) !== canonicalName(candidate.brand)
  ) {
    return "The OFF brand conflicts with the trusted store brand evidence.";
  }

  return null;
}

function referenceIdentityCouldMatch(
  sourceName: string,
  candidate: OpenFoodFactsReferenceCandidate,
): boolean {
  if (!candidate.name) return false;
  const referenceNames = [
    candidate.name,
    ...(candidate.brand ? [`${candidate.brand} ${candidate.name}`] : []),
  ];
  return referenceNames.some((referenceName) => {
    if (familyVariantConflict(sourceName, referenceName)) return false;
    const sourceTokens = familyConsumerIdentityTokens(sourceName);
    const referenceTokens = familyConsumerIdentityTokens(referenceName);
    const differences = identityTokenDifferences(sourceTokens, referenceTokens);
    if (differences.matched === 0) return false;
    return differences.sourceOnly.length === 0;
  });
}

function identityTokenDifferences(
  sourceTokens: readonly string[],
  referenceTokens: readonly string[],
): Readonly<{ matched: number; sourceOnly: readonly string[]; referenceOnly: readonly string[] }> {
  const remainingReference = [...referenceTokens];
  const sourceOnly: string[] = [];
  let matched = 0;
  for (const sourceToken of sourceTokens) {
    let matchIndex = remainingReference.findIndex((referenceToken) => referenceToken === sourceToken);
    if (matchIndex < 0) {
      matchIndex = remainingReference.findIndex((referenceToken) =>
        isOneCharacterSpellingCleanup(sourceToken, referenceToken));
    }
    if (matchIndex < 0) {
      sourceOnly.push(sourceToken);
      continue;
    }
    matched += 1;
    remainingReference.splice(matchIndex, 1);
  }
  return { matched, sourceOnly, referenceOnly: remainingReference };
}

function mappedPackEvidence(
  row: SourceSkuPreviewStagedRow,
  packSizeIndex: number | undefined,
  unitIndex: number | undefined,
): UnderstoodPack | undefined {
  if (packSizeIndex === undefined) return undefined;
  const packSize = normalizedText(row.normalizedValues[`column:${packSizeIndex + 1}`] ?? "");
  if (!packSize) return undefined;
  const pack = understoodPack(packSize);
  if (pack) return pack;
  if (unitIndex === undefined) return undefined;
  const unit = normalizedText(row.normalizedValues[`column:${unitIndex + 1}`] ?? "");
  return unit ? understoodPack(`${packSize} ${unit}`) : undefined;
}

function mappedIndex(profile: CatalogEnrichmentMappingProfile, targetField: string): number | undefined {
  const mapping = profile.mappings.find((candidate) => !candidate.ignored && candidate.targetField === targetField);
  if (!mapping) return undefined;
  const index = profile.sourceShape.headers.indexOf(mapping.sourceHeader);
  return index >= 0 ? index : undefined;
}

function relevantSourceHeaders(profile: CatalogEnrichmentMappingProfile): readonly string[] {
  return [...new Set([
    profile.sourceProductIdentity.sourceHeader,
    ...profile.mappings
      .filter((mapping) => !mapping.ignored && mapping.targetField !== null)
      .map((mapping) => mapping.sourceHeader),
  ])];
}

function enrichmentBatches(products: readonly ProductEvidence[]): readonly (readonly ProductEvidence[])[] {
  const batches: ProductEvidence[][] = [];
  let current: ProductEvidence[] = [];
  let currentBytes = 0;
  for (const product of products) {
    const inputBytes = providerProductInputBytes(product);
    if (inputBytes > ENRICHMENT_BATCH_MAX_PRODUCT_INPUT_BYTES) continue;
    if (
      current.length > 0 &&
      (current.length >= ENRICHMENT_BATCH_SIZE || currentBytes + inputBytes > ENRICHMENT_BATCH_MAX_PRODUCT_INPUT_BYTES)
    ) {
      batches.push(current);
      current = [];
      currentBytes = 0;
    }
    current.push(product);
    currentBytes += inputBytes;
  }
  if (current.length > 0) batches.push(current);
  return batches;
}

function providerProductInputBytes(product: ProductEvidence): number {
  return Buffer.byteLength(JSON.stringify(providerProductInput(product)), "utf8") + 1;
}

function providerProductEvidenceFits(product: ProductEvidence): boolean {
  return providerProductInputBytes(product) <= ENRICHMENT_BATCH_MAX_PRODUCT_INPUT_BYTES;
}

function expectedBatchProducts(products: readonly ProductEvidence[]) {
  return products.map((product) => ({
    productRef: product.productRef,
    sourceProductIdentity: product.sourceProductIdentity,
  }));
}

function restorePersistedPreparationProducts(
  loadedProducts: readonly ProductEvidence[],
  currentProviderProducts: readonly ProductEvidence[],
  persistedBatches: readonly CatalogEnrichmentBatchRecord[],
): readonly ProductEvidence[] {
  if (persistedBatches.length === 0) {
    return currentProviderProducts;
  }
  const expectedIdentityByRef = new Map(
    persistedBatches.flatMap((batch) =>
      batch.expectedProducts.map((product) => [product.productRef, product.sourceProductIdentity] as const)),
  );
  const currentByRef = new Map(currentProviderProducts.map((product) => [product.productRef, product] as const));
  const products = loadedProducts.flatMap((loadedProduct) => {
    const current = currentByRef.get(loadedProduct.productRef);
    if (current) return [current];
    if (expectedIdentityByRef.get(loadedProduct.productRef) !== loadedProduct.sourceProductIdentity) return [];
    return [loadedProduct];
  });
  return products;
}

function enrichmentBatchesForResume(
  products: readonly ProductEvidence[],
  persistedBatches: readonly CatalogEnrichmentBatchRecord[],
): readonly (readonly ProductEvidence[])[] {
  if (persistedBatches.length === 0) return enrichmentBatches(products);
  const productByRef = new Map(products.map((product) => [product.productRef, product] as const));
  const usedRefs = new Set<string>();
  const durablePrefix = persistedBatches.map((record, expectedBatchIndex) => {
    if (record.batchIndex !== expectedBatchIndex) throw new Error("saved enrichment batches are not a contiguous durable prefix");
    return record.expectedProducts.map((expected) => {
      const product = productByRef.get(expected.productRef);
      if (!product || product.sourceProductIdentity !== expected.sourceProductIdentity || usedRefs.has(product.productRef)) {
        throw new Error("saved enrichment batch does not match current staged products");
      }
      usedRefs.add(product.productRef);
      return product;
    });
  });
  return [
    ...durablePrefix,
    ...enrichmentBatches(products.filter((product) => !usedRefs.has(product.productRef))),
  ];
}

function assertBatchPlanMatches(
  planned: readonly (readonly ProductEvidence[])[],
  persisted: readonly CatalogEnrichmentBatchRecord[],
): void {
  for (const record of persisted) {
    const batch = planned[record.batchIndex];
    if (!batch || JSON.stringify(record.expectedProducts) !== JSON.stringify(expectedBatchProducts(batch))) {
      throw new Error("saved enrichment batch does not match current staged products");
    }
  }
}

function enrichmentProgress(
  totalProducts: number,
  totalBatches: number,
  batches: readonly CatalogEnrichmentBatchRecord[],
  stage?: EnrichmentProgress["stage"],
): EnrichmentProgress {
  const completed = batches.filter((batch) => batch.state === "completed");
  const failed = batches.filter((batch) => batch.state === "failed");
  const remainingBatches = Math.max(0, totalBatches - completed.length);
  return {
    stage: stage ?? (remainingBatches > 0 ? "preparing_products" : "final_checks"),
    totalProducts,
    completedProducts: completed.reduce((sum, batch) => sum + batch.expectedProducts.length, 0),
    failedProducts: failed.reduce((sum, batch) => sum + batch.expectedProducts.length, 0),
    totalBatches,
    completedBatches: completed.length,
    failedBatches: failed.length,
    retriedBatches: batches.filter((batch) => batch.attemptCount > 1).length,
    remainingBatches,
  };
}

function preparationBatchIndexes(
  plannedBatches: readonly (readonly ProductEvidence[])[],
  persistedBatches: readonly CatalogEnrichmentBatchRecord[],
  retryFailed: boolean,
): readonly number[] {
  const persistedStateByIndex = new Map(
    persistedBatches.map((batch) => [batch.batchIndex, batch.state] as const),
  );
  const allBatchIndexes = plannedBatches.map((_, batchIndex) => batchIndex);
  const neverAttemptedIndexes = allBatchIndexes.filter(
    (batchIndex) => !persistedStateByIndex.has(batchIndex),
  );
  if (!retryFailed) return neverAttemptedIndexes;
  const failedIndexes = allBatchIndexes.filter(
    (batchIndex) => persistedStateByIndex.get(batchIndex) === "failed",
  );
  return [...neverAttemptedIndexes, ...failedIndexes];
}

async function runEnrichmentPreparationWave(input: Readonly<{
  catalogState: CatalogState;
  storeId: string;
  outletId: string;
  coordinates: Coordinates;
  products: readonly ProductEvidence[];
  plannedBatches: readonly (readonly ProductEvidence[])[];
  retryFailed: boolean;
  signal?: AbortSignal;
}>): Promise<EnrichmentPreparationWave> {
  throwIfAborted(input.signal);
  const locked = await input.catalogState.tryWithEnrichmentPreparationLock(
    input.storeId,
    input.outletId,
    input.coordinates.mappingProfileId,
    input.coordinates.parseRunId,
    input.coordinates.parseRunVersion,
    async () => {
      throwIfAborted(input.signal);
      let persistedBatches = await input.catalogState.readEnrichmentBatches(
        input.storeId,
        input.outletId,
        input.coordinates.mappingProfileId,
        input.coordinates.parseRunId,
        input.coordinates.parseRunVersion,
      );
      assertBatchPlanMatches(input.plannedBatches, persistedBatches);
      const waveIndexes = preparationBatchIndexes(
        input.plannedBatches,
        persistedBatches,
        input.retryFailed,
      ).slice(0, ENRICHMENT_BATCH_CONCURRENCY);
      const executions = await Promise.all(waveIndexes.map((batchIndex) => runEnrichmentBatch({
        catalogState: input.catalogState,
        storeId: input.storeId,
        outletId: input.outletId,
        ...input.coordinates,
        batchIndex,
        totalProducts: input.products.length,
        totalBatches: input.plannedBatches.length,
        products: input.plannedBatches[batchIndex]!,
        signal: input.signal,
      })));
      const outcomes: EnrichmentBatchOutcome[] = [];
      for (const execution of executions) {
        try {
          await input.catalogState.saveEnrichmentBatch(execution.record);
          outcomes.push(execution.outcome);
        } catch {
          outcomes.push({
            ok: false,
            problem: {
              statusCode: 503,
              code: "catalog.persistence_unavailable",
              title: "The catalog preparation batch could not be recorded safely.",
            },
          });
          break;
        }
      }
      persistedBatches = await input.catalogState.readEnrichmentBatches(
        input.storeId,
        input.outletId,
        input.coordinates.mappingProfileId,
        input.coordinates.parseRunId,
        input.coordinates.parseRunVersion,
      );
      assertBatchPlanMatches(input.plannedBatches, persistedBatches);
      return { persistedBatches, outcomes };
    },
  );
  if (locked.acquired) return { acquired: true, ...locked.value };
  const persistedBatches = await input.catalogState.readEnrichmentBatches(
    input.storeId,
    input.outletId,
    input.coordinates.mappingProfileId,
    input.coordinates.parseRunId,
    input.coordinates.parseRunVersion,
  );
  assertBatchPlanMatches(input.plannedBatches, persistedBatches);
  return { acquired: false, persistedBatches };
}

function completedProposalProgress(
  record: Pick<ProposalRecord, "products">,
  batches: readonly CatalogEnrichmentBatchRecord[],
): EnrichmentProgress {
  const totalProducts = record.products.length;
  const totalBatches = enrichmentBatches(record.products).length;
  return {
    stage: "ready_for_review",
    totalProducts,
    completedProducts: record.products.filter(providerProductEvidenceFits).length,
    failedProducts: 0,
    totalBatches,
    completedBatches: totalBatches,
    failedBatches: 0,
    retriedBatches: batches.filter((batch) => batch.attemptCount > 1).length,
    remainingBatches: 0,
  };
}

function insufficientSourceCategoryValues(sourceCategories: readonly ProviderSourceCategory[]): ReadonlySet<string> {
  return new Set(sourceCategories
    .filter((proposal) => proposal.confidence < READY_CONFIDENCE || proposal.categoryId === null || !hasPhase1TaxonomyCategory(proposal.categoryId))
    .map((proposal) => proposal.sourceCategory));
}

async function runEnrichmentBatch(input: Readonly<{
  catalogState: CatalogState;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  batchIndex: number;
  totalProducts: number;
  totalBatches: number;
  products: readonly ProductEvidence[];
  signal?: AbortSignal;
}>): Promise<EnrichmentBatchExecution> {
  const baseRecord = {
    batchId: randomUUID(),
    storeId: input.storeId,
    outletId: input.outletId,
    mappingProfileId: input.mappingProfileId,
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    batchIndex: input.batchIndex,
    totalProducts: input.totalProducts,
    totalBatches: input.totalBatches,
    expectedProducts: expectedBatchProducts(input.products),
    attemptCount: 1,
  } as const;
  try {
    throwIfAborted(input.signal);
    const provider = await reviewWithGemini(input.products, input.signal);
    const insufficient = insufficientSourceCategoryValues(provider.sourceCategories);
    const fallbackProducts = input.products.filter((product) =>
      product.sourceCategory !== null && insufficient.has(product.sourceCategory));
    const fallbackIndividual = fallbackProducts.length > 0
      ? await reviewInsufficientCategoriesWithGemini(fallbackProducts, input.signal)
      : [];
    throwIfAborted(input.signal);
    const payload: EnrichmentBatchPayload = { provider, fallbackIndividual };
    return {
      record: {
        ...baseRecord,
        state: "completed",
        result: payload,
        errorCode: null,
      },
      outcome: { ok: true },
    };
  } catch (error) {
    if (isAbortError(error)) throw error;
    const problem = providerProblem(error);
    return {
      record: {
        ...baseRecord,
        state: "failed",
        result: null,
        errorCode: problem.code,
      },
      outcome: { ok: false, problem },
    };
  }
}

function parseEnrichmentBatchPayload(
  record: CatalogEnrichmentBatchRecord,
  products: readonly ProductEvidence[],
): EnrichmentBatchPayload {
  if (record.state !== "completed" || !isRecord(record.result) || !("provider" in record.result) || !Array.isArray(record.result.fallbackIndividual)) {
    throw new Error("enrichment batch is not complete");
  }
  const sourceCategories = [...new Set(products.flatMap((product) => product.sourceCategory ? [product.sourceCategory] : []))].sort();
  const provider = parseProviderResult(record.result.provider, products, sourceCategories);
  const insufficient = insufficientSourceCategoryValues(provider.sourceCategories);
  const fallbackProducts = products.filter((product) =>
    product.sourceCategory !== null && insufficient.has(product.sourceCategory));
  const fallbackIndividual = fallbackProducts.length > 0
    ? parseIndividualCategoryResult({ individualCategories: record.result.fallbackIndividual }, fallbackProducts)
    : (() => {
        if (record.result.fallbackIndividual.length !== 0) throw new Error("unexpected persisted fallback categories");
        return [] as readonly ProviderIndividualCategory[];
      })();
  return { provider, fallbackIndividual };
}

function aggregateProviderResults(results: readonly ProviderResult[]): ProviderResult {
  return {
    names: results.flatMap((result) => result.names),
    sourceCategories: results.flatMap((result) => result.sourceCategories),
    individualCategories: results.flatMap((result) => result.individualCategories),
    families: results.flatMap((result) => result.families),
  };
}

function providerResultForProducts(
  provider: ProviderResult,
  products: readonly ProductEvidence[],
): ProviderResult {
  const productRefs = new Set(products.map((product) => product.productRef));
  const sourceCategories = new Set(products.flatMap((product) => product.sourceCategory ? [product.sourceCategory] : []));
  return {
    names: provider.names.filter((proposal) => productRefs.has(proposal.productRef)),
    sourceCategories: provider.sourceCategories.filter((proposal) => sourceCategories.has(proposal.sourceCategory)),
    individualCategories: provider.individualCategories.filter((proposal) => productRefs.has(proposal.productRef)),
    families: provider.families.flatMap((family) => {
      const members = family.members.filter((member) => productRefs.has(member.productRef));
      return members.length > 0 ? [{ ...family, members }] : [];
    }),
  };
}

function reconcileSourceCategoryResults(
  proposals: readonly ProviderSourceCategory[],
): ReadonlyMap<string, ProviderSourceCategory> {
  const grouped = new Map<string, ProviderSourceCategory[]>();
  for (const proposal of proposals) {
    const values = grouped.get(proposal.sourceCategory) ?? [];
    values.push(proposal);
    grouped.set(proposal.sourceCategory, values);
  }
  return new Map([...grouped.entries()].map(([sourceCategory, values]) => {
    const categoryIds = new Set(values.map((value) => value.categoryId));
    if (categoryIds.size !== 1) {
      return [sourceCategory, { sourceCategory, categoryId: null, confidence: 0 }] as const;
    }
    return [sourceCategory, {
      sourceCategory,
      categoryId: values[0]!.categoryId,
      confidence: Math.min(...values.map((value) => value.confidence)),
    }] as const;
  }));
}

function reconcileProposedFamiliesAcrossBatches(families: readonly FamilyProposal[]): readonly FamilyProposal[] {
  const reconciled: FamilyProposal[] = [];
  const evidence: Array<FamilyReconciliationEvidence | null> = [];
  const candidatesByIdentityKey = new Map<string, Set<number>>();
  for (const family of families) {
    const familyEvidence = proposedFamilyReconciliationEvidence(family);
    if (!familyEvidence) {
      reconciled.push(family);
      evidence.push(null);
      continue;
    }
    const candidateIndexes = new Set<number>();
    for (const key of familyEvidence.identityLookupKeys) {
      for (const index of candidatesByIdentityKey.get(key) ?? []) candidateIndexes.add(index);
    }
    const matchingIndexes = [...candidateIndexes].filter((index) => {
      const candidateEvidence = evidence[index];
      return candidateEvidence !== null && familyReconciliationEvidenceCompatible(candidateEvidence, familyEvidence);
    });
    if (matchingIndexes.length !== 1) {
      const index = reconciled.length;
      reconciled.push(familyEvidence.typoLookupSuppressed && matchingIndexes.length === 0
        ? familyWithCrossBatchIdentityAttention(family)
        : family);
      evidence.push(familyEvidence);
      indexFamilyReconciliationCandidate(candidatesByIdentityKey, familyEvidence, index);
      continue;
    }
    const index = matchingIndexes[0]!;
    const current = reconciled[index]!;
    const currentEvidence = evidence[index]!;
    const confidence = Math.min(current.confidence, family.confidence);
    reconciled[index] = {
      ...current,
      confidence,
      status: confidence >= READY_CONFIDENCE ? "ready" : "attention",
      members: [...current.members, ...family.members],
      ...(confidence >= READY_CONFIDENCE
        ? { reason: undefined }
        : { reason: "This proposed Product family is not confident enough for bulk acceptance." }),
    };
    evidence[index] = {
      ...currentEvidence,
      packConfigurationKeys: new Set([
        ...currentEvidence.packConfigurationKeys,
        ...familyEvidence.packConfigurationKeys,
      ]),
    };
  }
  return reconciled;
}

type FamilyReconciliationEvidence = Readonly<{
  anchorIdentityTokens: readonly string[];
  memberIdentityTokens: readonly (readonly string[])[];
  identityLookupKeys: readonly string[];
  typoLookupSuppressed: boolean;
  packDimension: UnderstoodPack["dimension"];
  packConfigurationKeys: ReadonlySet<string>;
}>;

function proposedFamilyReconciliationEvidence(family: FamilyProposal): FamilyReconciliationEvidence | null {
  if (!family.canAcceptProposal || family.members.length === 0) return null;
  const packs = family.members.map((member) => understoodPack(member.sourceName));
  if (packs.some((pack) => pack === undefined)) return null;
  const understood = packs as UnderstoodPack[];
  const packDimension = understood[0]!.dimension;
  if (understood.some((pack) => pack.dimension !== packDimension)) return null;
  const packConfigurationKeys = new Set(understood.map((pack) => pack.configurationKey));
  if (packConfigurationKeys.size !== understood.length) return null;

  const identities = family.members.map((member) => familyConsumerIdentityTokens(member.sourceName));
  const anchorIdentityTokens = identities[0]!;
  if (identities.slice(1).some((identity) => !familyIdentityTokensEquivalent(anchorIdentityTokens, identity))) return null;
  const identityLookup = familyIdentityLookupKeys(anchorIdentityTokens);
  return {
    anchorIdentityTokens,
    memberIdentityTokens: identities,
    identityLookupKeys: identityLookup.keys,
    typoLookupSuppressed: identityLookup.typoLookupSuppressed,
    packDimension,
    packConfigurationKeys,
  };
}

function familyWithCrossBatchIdentityAttention(family: FamilyProposal): FamilyProposal {
  if (family.status === "attention") return family;
  return {
    ...family,
    status: "attention",
    reason: "This Product family name is too long or complex for safe automatic matching across the import. Review it before acceptance.",
  };
}

function familyReconciliationEvidenceCompatible(
  candidate: FamilyReconciliationEvidence,
  incoming: FamilyReconciliationEvidence,
): boolean {
  if (candidate.packDimension !== incoming.packDimension) return false;
  for (const key of incoming.packConfigurationKeys) {
    if (candidate.packConfigurationKeys.has(key)) return false;
  }
  return incoming.memberIdentityTokens.every((identity) =>
    familyIdentityTokensEquivalent(candidate.anchorIdentityTokens, identity));
}

function indexFamilyReconciliationCandidate(
  candidatesByIdentityKey: Map<string, Set<number>>,
  candidate: FamilyReconciliationEvidence,
  index: number,
): void {
  for (const key of candidate.identityLookupKeys) {
    const indexes = candidatesByIdentityKey.get(key) ?? new Set<number>();
    indexes.add(index);
    candidatesByIdentityKey.set(key, indexes);
  }
}

function familyIdentityLookupKeys(tokens: readonly string[]): Readonly<{
  keys: readonly string[];
  typoLookupSuppressed: boolean;
}> {
  const exactKey = tokens.join("\u0000");
  const keys = new Set<string>([compactFamilyIdentityLookupKey(exactKey)]);
  const hasPotentialTypoToken = tokens.some((token) => /^\p{L}+$/u.test(token) && token.length >= 5);
  const typoVariantCount = tokens.reduce((count, token) =>
    count + (/^\p{L}+$/u.test(token) && token.length >= 6 ? token.length : 0), 0);
  const typoLookupSuppressed = hasPotentialTypoToken && (
    Buffer.byteLength(exactKey, "utf8") > MAX_FAMILY_IDENTITY_TYPO_KEY_BYTES ||
    typoVariantCount > MAX_FAMILY_IDENTITY_TYPO_VARIANTS
  );
  if (typoLookupSuppressed) return { keys: [...keys], typoLookupSuppressed: true };

  for (let tokenIndex = 0; tokenIndex < tokens.length; tokenIndex += 1) {
    const token = tokens[tokenIndex]!;
    if (!/^\p{L}+$/u.test(token) || token.length < 6) continue;
    for (let characterIndex = 0; characterIndex < token.length; characterIndex += 1) {
      const shortened = token.slice(0, characterIndex) + token.slice(characterIndex + 1);
      keys.add(compactFamilyIdentityLookupKey([
        ...tokens.slice(0, tokenIndex),
        shortened,
        ...tokens.slice(tokenIndex + 1),
      ].join("\u0000")));
    }
  }
  return { keys: [...keys], typoLookupSuppressed: false };
}

function compactFamilyIdentityLookupKey(value: string): string {
  return createHash("sha256").update(value, "utf8").digest("base64url");
}

async function reviewWithGemini(products: readonly ProductEvidence[], signal?: AbortSignal): Promise<ProviderResult> {
  const sourceCategories = [...new Set(products.flatMap((product) => product.sourceCategory ? [product.sourceCategory] : []))].sort();
  const providerInput = {
    products: products.map(providerProductInput),
    sourceCategories,
    allowedTaxonomy: taxonomyProviderInput(),
  };
  const parsed = await geminiJson(
    "You are reviewing supermarket presentation metadata only. Propose customer display names supported by the supplied source name. A product may also include a referenceCandidate from Open Food Facts; the server has already semantically validated that candidate against trusted store evidence, so it may assist display name, brand/pack understanding, and category classification, but it is supporting evidence rather than canonical authority. Never add unsupported claims, ingredients, certifications, health or regulatory attributes, or marketing descriptors. Map each unique source category to an existing supplied taxonomy category first. Only classify individual products here when they have no source category. Never create taxonomy nodes. Also organize every supplied product into exactly one customer Product family: only different pack size/count/quantity of substantially the same consumer product may share a family; flavor, formulation, or materially different products must remain separate. For each family return a customer family displayName and one pack/count variantLabel per member. Use lower confidence for ambiguous grouping. Return JSON with names [{productRef,displayName,confidence}], sourceCategories [{sourceCategory,categoryId,confidence}], individualCategories [{productRef,categoryId,confidence}] for every product without a source category, and families [{displayName,confidence,members:[{productRef,variantLabel}]}] covering every supplied product exactly once.",
    providerInput,
    enrichmentProviderResponseSchema(products, sourceCategories),
    signal,
  );
  return parseProviderResult(parsed, products, sourceCategories);
}

function providerProductInput(product: ProductEvidence) {
  return {
    productRef: product.productRef,
    sourceName: product.sourceName,
    ...(product.sourceCategory ? { sourceCategory: product.sourceCategory } : {}),
    ...(product.referenceCandidate
      ? {
          referenceCandidate: {
            source: product.referenceCandidate.provenance.source,
            ...(product.referenceCandidate.name ? { name: product.referenceCandidate.name } : {}),
            ...(product.referenceCandidate.brand ? { brand: product.referenceCandidate.brand } : {}),
            ...(product.referenceCandidate.quantity ? { quantity: product.referenceCandidate.quantity } : {}),
          },
        }
      : {}),
  };
}

async function reviewInsufficientCategoriesWithGemini(
  products: readonly ProductEvidence[],
  signal?: AbortSignal,
): Promise<readonly ProviderIndividualCategory[]> {
  const parsed = await geminiJson(
    "The source-category mapping for these supermarket products was unavailable or insufficient. Classify each supplied product individually using only the existing supplied taxonomy. Do not create taxonomy nodes. Use null when the product itself is uncertain. Return JSON with individualCategories [{productRef,categoryId,confidence}] for every supplied product.",
    {
      products: products.map((product) => ({
        productRef: product.productRef,
        sourceName: product.sourceName,
        ...(product.sourceCategory ? { sourceCategory: product.sourceCategory } : {}),
      })),
      allowedTaxonomy: taxonomyProviderInput(),
    },
    individualCategoryProviderResponseSchema(products),
    signal,
  );
  return parseIndividualCategoryResult(parsed, products);
}

async function geminiJson(
  systemInstruction: string,
  providerInput: Readonly<Record<string, unknown>>,
  responseSchema: Readonly<Record<string, unknown>>,
  signal?: AbortSignal,
): Promise<unknown> {
  const apiKey = process.env.GEMINI_API_KEY?.trim();
  const model = process.env.GEMINI_MODEL?.trim();
  if (!apiKey || !model) {
    throw new ProviderError(503, "catalog.enrichment_provider_unconfigured", "Catalog enrichment with Gemini is not configured.");
  }
  const response = await fetch(
    `https://generativelanguage.googleapis.com/v1beta/models/${encodeURIComponent(model)}:generateContent`,
    {
      method: "POST",
      headers: {
        "content-type": "application/json",
        "x-goog-api-key": apiKey,
      },
      body: JSON.stringify({
        systemInstruction: { parts: [{ text: systemInstruction }] },
        contents: [{ role: "user", parts: [{ text: JSON.stringify(providerInput) }] }],
        generationConfig: { responseMimeType: "application/json", responseSchema },
      }),
      signal,
    },
  );
  if (!response.ok) {
    throw new ProviderError(502, "catalog.enrichment_provider_failed", "Catalog enrichment with Gemini did not complete.");
  }
  const responseBody = await response.json() as unknown;
  const text = geminiText(responseBody);
  if (!text) throw invalidProviderResponse();
  try {
    return JSON.parse(text) as unknown;
  } catch {
    throw invalidProviderResponse();
  }
}

function taxonomyProviderInput() {
  return PHASE1_TAXONOMY.map((category) => ({
    categoryId: category.categoryId,
    displayName: category.displayName,
    parentCategoryId: category.parentCategoryId ?? null,
  }));
}

function taxonomyCategoryIdSchema() {
  return {
    type: "STRING",
    enum: PHASE1_TAXONOMY.map((category) => category.categoryId),
    nullable: true,
  };
}

function enrichmentProviderResponseSchema(
  products: readonly ProductEvidence[],
  sourceCategories: readonly string[],
): Readonly<Record<string, unknown>> {
  const productRefs = products.map((product) => product.productRef);
  const productsWithoutSourceCategory = products
    .filter((product) => product.sourceCategory === null)
    .map((product) => product.productRef);
  return {
    type: "OBJECT",
    required: ["names", "sourceCategories", "individualCategories", "families"],
    properties: {
      names: {
        type: "ARRAY",
        minItems: productRefs.length,
        maxItems: productRefs.length,
        items: {
          type: "OBJECT",
          required: ["productRef", "displayName", "confidence"],
          properties: {
            productRef: { type: "STRING", enum: productRefs },
            displayName: { type: "STRING" },
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
          },
        },
      },
      sourceCategories: {
        type: "ARRAY",
        minItems: sourceCategories.length,
        maxItems: sourceCategories.length,
        items: {
          type: "OBJECT",
          required: ["sourceCategory", "categoryId", "confidence"],
          properties: {
            sourceCategory: {
              type: "STRING",
              ...(sourceCategories.length > 0 ? { enum: sourceCategories } : {}),
            },
            categoryId: taxonomyCategoryIdSchema(),
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
          },
        },
      },
      individualCategories: {
        type: "ARRAY",
        minItems: productsWithoutSourceCategory.length,
        maxItems: productsWithoutSourceCategory.length,
        items: {
          type: "OBJECT",
          required: ["productRef", "categoryId", "confidence"],
          properties: {
            productRef: {
              type: "STRING",
              ...(productsWithoutSourceCategory.length > 0 ? { enum: productsWithoutSourceCategory } : {}),
            },
            categoryId: taxonomyCategoryIdSchema(),
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
          },
        },
      },
      families: {
        type: "ARRAY",
        minItems: 1,
        maxItems: productRefs.length,
        items: {
          type: "OBJECT",
          required: ["displayName", "confidence", "members"],
          properties: {
            displayName: { type: "STRING" },
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
            members: {
              type: "ARRAY",
              minItems: 1,
              maxItems: productRefs.length,
              items: {
                type: "OBJECT",
                required: ["productRef", "variantLabel"],
                properties: {
                  productRef: { type: "STRING", enum: productRefs },
                  variantLabel: { type: "STRING" },
                },
              },
            },
          },
        },
      },
    },
  };
}

function individualCategoryProviderResponseSchema(
  products: readonly ProductEvidence[],
): Readonly<Record<string, unknown>> {
  const productRefs = products.map((product) => product.productRef);
  return {
    type: "OBJECT",
    required: ["individualCategories"],
    properties: {
      individualCategories: {
        type: "ARRAY",
        minItems: productRefs.length,
        maxItems: productRefs.length,
        items: {
          type: "OBJECT",
          required: ["productRef", "categoryId", "confidence"],
          properties: {
            productRef: { type: "STRING", enum: productRefs },
            categoryId: taxonomyCategoryIdSchema(),
            confidence: { type: "NUMBER", minimum: 0, maximum: 1 },
          },
        },
      },
    },
  };
}

function parseProviderResult(
  parsed: unknown,
  products: readonly ProductEvidence[],
  sourceCategories: readonly string[],
): ProviderResult {
  if (!isRecord(parsed) ||
    Object.keys(parsed).sort().join("\u0000") !== ["names", "sourceCategories", "individualCategories", "families"].sort().join("\u0000") ||
    !Array.isArray(parsed.names) || !Array.isArray(parsed.sourceCategories) || !Array.isArray(parsed.individualCategories) || !Array.isArray(parsed.families)) {
    throw invalidProviderResponse();
  }

  const productRefs = new Set(products.map((product) => product.productRef));
  const productsWithoutCategory = new Set(products.filter((product) => product.sourceCategory === null).map((product) => product.productRef));
  const categoryValues = new Set(sourceCategories);
  const seenNames = new Set<string>();
  const names: ProviderName[] = [];
  for (const value of parsed.names) {
    if (!isRecord(value) ||
      Object.keys(value).sort().join("\u0000") !== ["productRef", "displayName", "confidence"].sort().join("\u0000") ||
      typeof value.productRef !== "string" || !productRefs.has(value.productRef) || seenNames.has(value.productRef) ||
      typeof value.displayName !== "string" || !value.displayName.trim() || value.displayName.trim().length > 240 || !validConfidence(value.confidence)) {
      throw invalidProviderResponse();
    }
    seenNames.add(value.productRef);
    names.push({ productRef: value.productRef, displayName: value.displayName.trim(), confidence: value.confidence });
  }
  if (seenNames.size !== productRefs.size) throw invalidProviderResponse();

  const seenSourceCategories = new Set<string>();
  const mappedSourceCategories: ProviderSourceCategory[] = [];
  for (const value of parsed.sourceCategories) {
    if (!isRecord(value) ||
      Object.keys(value).sort().join("\u0000") !== ["sourceCategory", "categoryId", "confidence"].sort().join("\u0000") ||
      typeof value.sourceCategory !== "string" || !categoryValues.has(value.sourceCategory) || seenSourceCategories.has(value.sourceCategory) ||
      !nullableCategoryId(value.categoryId) || !validConfidence(value.confidence)) {
      throw invalidProviderResponse();
    }
    seenSourceCategories.add(value.sourceCategory);
    mappedSourceCategories.push({
      sourceCategory: value.sourceCategory,
      categoryId: value.categoryId as string | null,
      confidence: value.confidence,
    });
  }
  if (seenSourceCategories.size !== categoryValues.size) throw invalidProviderResponse();

  const individualCategories = parseIndividualCategoryValues(parsed.individualCategories, productsWithoutCategory);
  const seenFamilyRefs = new Set<string>();
  const families: ProviderFamily[] = [];
  for (const value of parsed.families) {
    if (!isRecord(value) ||
      Object.keys(value).sort().join("\u0000") !== ["displayName", "confidence", "members"].sort().join("\u0000") ||
      typeof value.displayName !== "string" || !value.displayName.trim() ||
      value.displayName.trim().length > 240 || !validConfidence(value.confidence) || !Array.isArray(value.members) || value.members.length === 0) {
      throw invalidProviderResponse();
    }
    const members: Array<{ productRef: string; variantLabel: string }> = [];
    for (const member of value.members) {
      if (!isRecord(member) ||
        Object.keys(member).sort().join("\u0000") !== ["productRef", "variantLabel"].sort().join("\u0000") ||
        typeof member.productRef !== "string" || !productRefs.has(member.productRef) ||
        seenFamilyRefs.has(member.productRef) || typeof member.variantLabel !== "string" || !member.variantLabel.trim() || member.variantLabel.trim().length > 120) {
        throw invalidProviderResponse();
      }
      seenFamilyRefs.add(member.productRef);
      members.push({ productRef: member.productRef, variantLabel: member.variantLabel.trim() });
    }
    families.push({ displayName: value.displayName.trim(), confidence: value.confidence, members });
  }
  if (seenFamilyRefs.size !== productRefs.size) throw invalidProviderResponse();
  return { names, sourceCategories: mappedSourceCategories, individualCategories, families };
}

function parseIndividualCategoryResult(
  parsed: unknown,
  products: readonly ProductEvidence[],
): readonly ProviderIndividualCategory[] {
  if (!isRecord(parsed) ||
    Object.keys(parsed).length !== 1 ||
    !("individualCategories" in parsed) ||
    !Array.isArray(parsed.individualCategories)) throw invalidProviderResponse();
  return parseIndividualCategoryValues(
    parsed.individualCategories,
    new Set(products.map((product) => product.productRef)),
  );
}

function parseIndividualCategoryValues(
  values: readonly unknown[],
  expectedRefs: ReadonlySet<string>,
): readonly ProviderIndividualCategory[] {
  const seen = new Set<string>();
  const result: ProviderIndividualCategory[] = [];
  for (const value of values) {
    if (!isRecord(value) ||
      Object.keys(value).sort().join("\u0000") !== ["productRef", "categoryId", "confidence"].sort().join("\u0000") ||
      typeof value.productRef !== "string" || !expectedRefs.has(value.productRef) || seen.has(value.productRef) ||
      !nullableCategoryId(value.categoryId) || !validConfidence(value.confidence)) {
      throw invalidProviderResponse();
    }
    seen.add(value.productRef);
    result.push({
      productRef: value.productRef,
      categoryId: value.categoryId as string | null,
      confidence: value.confidence,
    });
  }
  if (seen.size !== expectedRefs.size) throw invalidProviderResponse();
  return result;
}

function nullableCategoryId(value: unknown): boolean {
  return value === null || (typeof value === "string" && hasPhase1TaxonomyCategory(value));
}

function validConfidence(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 && value <= 1;
}

type UnderstoodPack = Readonly<{
  dimension: "mass" | "volume" | "count";
  baseQuantity: number;
  configurationKey: string;
  label: string;
}>;

function understoodPack(value: string): UnderstoodPack | undefined {
  const multiplied = value.match(/(?:^|\s)(\d+)\s*[x×]\s*(\d+(?:\.\d+)?)\s*(ml|l|gms?|g|kg)(?=\s|$|[^a-z])/i);
  if (multiplied) {
    const count = Number(multiplied[1]);
    const unit = normalizedPackInputUnit(multiplied[3]!);
    const quantity = packQuantity(Number(multiplied[2]), unit);
    if (Number.isSafeInteger(count) && count > 0 && quantity !== undefined) {
      return {
        dimension: unit === "ml" || unit === "l" ? "volume" : "mass",
        baseQuantity: count * quantity,
        configurationKey: `${unit === "ml" || unit === "l" ? "volume" : "mass"}:${count}x${quantity}`,
        label: `${count} × ${formatPackNumber(Number(multiplied[2]))} ${normalizedPackUnit(unit)}`,
      };
    }
  }
  const ordinary = value.match(/(?:^|\s)(\d+(?:\.\d+)?)\s*(ml|l|gms?|g|kg)(?=\s|$|[^a-z])/i);
  if (ordinary) {
    const unit = normalizedPackInputUnit(ordinary[2]!);
    const quantity = packQuantity(Number(ordinary[1]), unit);
    if (quantity !== undefined) {
      return {
        dimension: unit === "ml" || unit === "l" ? "volume" : "mass",
        baseQuantity: quantity,
        configurationKey: `${unit === "ml" || unit === "l" ? "volume" : "mass"}:1x${quantity}`,
        label: `${formatPackNumber(Number(ordinary[1]))} ${normalizedPackUnit(unit)}`,
      };
    }
  }
  const count = value.match(/(?:^|\s)(\d+)\s*(?:pcs?|pieces?|count|ct)(?=\s|$|[^a-z])/i);
  if (!count) return undefined;
  const parsed = Number(count[1]);
  return Number.isSafeInteger(parsed) && parsed > 0
    ? { dimension: "count", baseQuantity: parsed, configurationKey: `count:${parsed}`, label: `${parsed} pc` }
    : undefined;
}

function normalizedPackInputUnit(unit: string): string {
  const normalized = unit.toLowerCase();
  return normalized === "gm" || normalized === "gms" ? "g" : normalized;
}

function packQuantity(quantity: number, unit: string): number | undefined {
  if (!Number.isFinite(quantity) || quantity <= 0) return undefined;
  switch (unit.toLowerCase()) {
    case "ml":
    case "g": return quantity;
    case "l":
    case "kg": return quantity * 1000;
    default: return undefined;
  }
}

function normalizedPackUnit(unit: string): string {
  switch (unit.toLowerCase()) {
    case "ml": return "ml";
    case "l": return "L";
    case "g": return "g";
    case "kg": return "kg";
    default: return unit;
  }
}

function formatPackNumber(value: number): string {
  return Number.isInteger(value) ? String(value) : String(value).replace(/\.0+$/u, "");
}

function familyProductsShareConsumerIdentity(products: readonly ProductEvidence[]): boolean {
  if (products.length < 2) return true;
  return familySourceNamesHaveCompatiblePacks(products.map((product) => product.sourceName)) &&
    familyIdentitiesAreObvious(products.map((product) => product.sourceName));
}

function familyProductsCanBeConfirmed(products: readonly ProductEvidence[]): boolean {
  if (products.length < 2) return true;
  const sourceNames = products.map((product) => product.sourceName);
  return familySourceNamesHaveCompatiblePacks(sourceNames) && familyIdentitiesCouldMatch(sourceNames);
}

function familySourceNamesHaveCompatiblePacks(sourceNames: readonly string[]): boolean {
  if (sourceNames.length < 2) return true;
  const packs = sourceNames.map(understoodPack);
  if (packs.some((pack) => pack === undefined)) return false;
  const understood = packs as UnderstoodPack[];
  if (new Set(understood.map((pack) => pack.dimension)).size !== 1) return false;
  return new Set(understood.map((pack) => pack.configurationKey)).size === understood.length;
}

function familyIdentitiesAreObvious(sourceNames: readonly string[]): boolean {
  if (sourceNames.length < 2) return true;
  const first = familyConsumerIdentityTokens(sourceNames[0]!);
  return sourceNames.slice(1).every((sourceName) =>
    familyIdentityTokensEquivalent(first, familyConsumerIdentityTokens(sourceName)),
  );
}

function familyIdentitiesCouldMatch(sourceNames: readonly string[]): boolean {
  for (let leftIndex = 0; leftIndex < sourceNames.length; leftIndex += 1) {
    for (let rightIndex = leftIndex + 1; rightIndex < sourceNames.length; rightIndex += 1) {
      const leftName = sourceNames[leftIndex]!;
      const rightName = sourceNames[rightIndex]!;
      if (familyVariantConflict(leftName, rightName)) return false;
      const left = familyConsumerIdentityTokens(leftName);
      const right = familyConsumerIdentityTokens(rightName);
      if (familyIdentityTokensEquivalent(left, right)) continue;
      const rightSet = new Set(right);
      const shared = new Set(left.filter((token) => rightSet.has(token)));
      if (shared.size < 2) return false;
    }
  }
  return true;
}

function familyIdentityTokensEquivalent(left: readonly string[], right: readonly string[]): boolean {
  if (sameTokens(left, right)) return true;
  if (left.length !== right.length) return false;
  let spellingChanges = 0;
  for (let index = 0; index < left.length; index += 1) {
    const leftToken = left[index]!;
    const rightToken = right[index]!;
    if (leftToken === rightToken) continue;
    if (!isOneCharacterSpellingCleanup(leftToken, rightToken)) return false;
    spellingChanges += 1;
    if (spellingChanges > 1) return false;
  }
  return spellingChanges === 1;
}

type FamilyVariantEvidence = Readonly<{
  baseline: string | null;
  formulation: string | null;
  flavor: string | null;
  form: string | null;
}>;

function familyVariantConflict(left: string, right: string): boolean {
  const leftEvidence = familyVariantEvidence(left);
  const rightEvidence = familyVariantEvidence(right);
  if (differentExplicitMarker(leftEvidence.formulation, rightEvidence.formulation)) return true;
  if (differentExplicitMarker(leftEvidence.flavor, rightEvidence.flavor)) return true;
  if (differentExplicitMarker(leftEvidence.form, rightEvidence.form)) return true;
  if (
    (leftEvidence.baseline !== null && (rightEvidence.formulation !== null || rightEvidence.flavor !== null)) ||
    (rightEvidence.baseline !== null && (leftEvidence.formulation !== null || leftEvidence.flavor !== null))
  ) return true;
  return false;
}

function differentExplicitMarker(left: string | null, right: string | null): boolean {
  if (left === null && right === null) return false;
  return left !== right;
}

function familyVariantEvidence(value: string): FamilyVariantEvidence {
  const normalized = value.toLowerCase().replace(/[-_]+/gu, " ");
  return {
    baseline: firstFamilyMarker(normalized, [
      ["original", /\boriginal\b/u],
      ["regular", /\bregular\b/u],
      ["classic", /\bclassic\b/u],
    ]),
    formulation: firstFamilyMarker(normalized, [
      ["zero", /\bzero(?:\s+sugar)?\b/u],
      ["diet", /\bdiet\b/u],
      ["sugar-free", /\b(?:sugar\s*free|no\s+sugar)\b/u],
      ["light", /\b(?:light|lite)\b/u],
      ["decaf", /\bdecaf(?:feinated)?\b/u],
    ]),
    flavor: firstFamilyMarker(normalized, [
      ["salted", /\bsalted\b/u],
      ["unsalted", /\bunsalted\b/u],
      ["masala", /\bmasala\b/u],
      ["chocolate", /\bchocolate\b/u],
      ["vanilla", /\bvanilla\b/u],
      ["strawberry", /\bstrawberry\b/u],
      ["mango", /\bmango\b/u],
      ["orange", /\borange\b/u],
      ["lemon", /\blemon\b/u],
      ["lime", /\blime\b/u],
      ["mint", /\bmint\b/u],
      ["cherry", /\bcherry\b/u],
    ]),
    form: firstFamilyMarker(normalized, [
      ["bar", /\bbar\b/u],
      ["liquid", /\bliquid\b/u],
      ["powder", /\bpowder\b/u],
      ["gel", /\bgel\b/u],
    ]),
  };
}

function firstFamilyMarker(
  value: string,
  markers: readonly (readonly [string, RegExp])[],
): string | null {
  return markers.find(([, pattern]) => pattern.test(value))?.[0] ?? null;
}

function mergeLockedAndProposedFamilies(
  lockedFamilies: readonly FamilyProposal[],
  proposedFamilies: readonly FamilyProposal[],
): readonly FamilyProposal[] {
  const lockedByRef = new Map(lockedFamilies.map((family) => [family.familyRef, family]));
  const mergedLocked = new Map<string, FamilyProposal>();
  const unmatched: FamilyProposal[] = [];
  for (const proposed of proposedFamilies) {
    const matches = [...lockedByRef.values()].filter((locked) =>
      familyCanAttachToLocked(proposed, mergedLocked.get(locked.familyRef) ?? locked));
    if (matches.length !== 1) {
      unmatched.push(proposed);
      continue;
    }
    const locked = matches[0]!;
    const current = mergedLocked.get(locked.familyRef) ?? locked;
    const confidence = Math.min(current.confidence, proposed.confidence);
    const ready = current.status === "ready" && proposed.status === "ready" && confidence >= READY_CONFIDENCE;
    mergedLocked.set(locked.familyRef, {
      ...current,
      familyRef: locked.familyRef,
      displayName: locked.displayName,
      canonicalProductId: locked.canonicalProductId,
      confidence,
      status: ready ? "ready" : "attention",
      canAcceptProposal: current.canAcceptProposal && proposed.canAcceptProposal,
      members: [...current.members, ...proposed.members],
      ...(ready ? { reason: undefined } : { reason: proposed.reason ?? current.reason }),
    });
  }
  return [
    ...unmatched,
    ...lockedFamilies.map((locked) => mergedLocked.get(locked.familyRef) ?? locked),
  ];
}

function familyCanAttachToLocked(proposed: FamilyProposal, locked: FamilyProposal): boolean {
  if (!locked.canonicalProductId || !proposed.canAcceptProposal) return false;
  if (!proposed.members.every((member) => familyIdentityMatchesLocked(locked.displayName, member.sourceName))) return false;
  return familySourceNamesHaveCompatiblePacks(
    [...locked.members, ...proposed.members].map((member) => member.sourceName),
  );
}

function familyIdentityMatchesLocked(lockedDisplayName: string, sourceName: string): boolean {
  if (familyVariantConflict(lockedDisplayName, sourceName)) return false;
  const lockedTokens = familyConsumerIdentityTokens(lockedDisplayName);
  const sourceTokens = familyConsumerIdentityTokens(sourceName);
  if (familyIdentityTokensEquivalent(lockedTokens, sourceTokens)) return true;
  const sourceSet = new Set(sourceTokens);
  if (lockedTokens.every((token) => sourceSet.has(token))) return true;
  const lockedSet = new Set(lockedTokens);
  if (sourceTokens.every((token) => lockedSet.has(token))) return true;
  return nameSupportedBySource(sourceName, lockedDisplayName);
}

function trustedFamilyDisplayName(
  providerDisplayName: string,
  products: readonly ProductEvidence[],
  nameByRef: ReadonlyMap<string, ProviderName>,
): string {
  if (products.every((product) => familyDisplayNameSupportedByProductEvidence(product, providerDisplayName))) {
    return providerDisplayName;
  }

  const first = products[0]!;
  const proposedName = nameByRef.get(first.productRef);
  const sourceBackedName = proposedName && nameSupportedByProductEvidence(first, proposedName.displayName)
    ? proposedName.displayName
    : first.sourceName;
  const fallback = stripPackAndPackaging(sourceBackedName);
  if (fallback && products.every((product) => familyDisplayNameSupportedByProductEvidence(product, fallback))) {
    return fallback;
  }
  return stripPackAndPackaging(first.sourceName) || first.sourceName;
}

function familyDisplayNameSupportedByProductEvidence(
  product: ProductEvidence,
  displayName: string,
): boolean {
  if (familyDisplayNameSupportedBySource(product.sourceName, displayName)) return true;
  const referenceName = product.referenceCandidate?.name;
  return referenceName ? familyDisplayNameSupportedBySource(referenceName, displayName) : false;
}

function familyDisplayNameSupportedBySource(sourceName: string, displayName: string): boolean {
  if (familyConsumerIdentity(sourceName) === familyConsumerIdentity(displayName)) return true;
  return nameSupportedBySource(stripPackAndPackaging(sourceName), displayName);
}

function stripPackAndPackaging(value: string): string {
  return value
    .replace(/(?:^|\s)\d+\s*[x×]\s*\d+(?:\.\d+)?\s*(?:ml|l|g|kg)(?=\s|$|[^a-z])/giu, " ")
    .replace(/(?:^|\s)\d+(?:\.\d+)?\s*(?:ml|l|g|kg)(?=\s|$|[^a-z])/giu, " ")
    .replace(/(?:^|\s)\d+\s*(?:pcs?|pieces?|count|ct)(?=\s|$|[^a-z])/giu, " ")
    .replace(/\b(?:pet|bottle|btl|can|pack|packet|pouch|jar)\b/giu, " ")
    .replace(/\s+/gu, " ")
    .trim();
}

function familyConsumerIdentity(value: string): string {
  return familyConsumerIdentityTokens(value).join(" ");
}

function familyConsumerIdentityTokens(value: string): readonly string[] {
  const normalized = value
    .normalize("NFKC")
    .toLowerCase()
    .replace(/coca[\s-]*cola/g, " cocacola ")
    .replace(/\bcoke\b/g, " cocacola ")
    .replace(/\b\d+\s*[x×]\s*\d+(?:[.,]\d+)?\s*(?:millilit(?:er|re)s?|ml|lit(?:er|re)s?|l|kilograms?|kgs?|kg|grams?|gms?|gm|g)\b/gu, " ")
    .replace(/\b\d+(?:[.,]\d+)?\s*(?:millilit(?:er|re)s?|ml|lit(?:er|re)s?|l|kilograms?|kgs?|kg|grams?|gms?|gm|g|pcs?|pieces?|count|ct)\b/gu, " ")
    .replace(/\b(?:pet|bottle|btl|can|pack|packet|pouch|jar)\b/gu, " ")
    .replace(/[^\p{L}\p{N}]+/gu, " ")
    .trim()
    .replace(/\s+/gu, " ");
  return normalized ? normalized.split(" ") : [];
}

function nameSupportedBySource(sourceName: string, displayName: string): boolean {
  const displayCanonical = canonicalName(displayName);
  if (canonicalName(sourceName) === displayCanonical) return true;

  const petPackagingPattern = /\bpet\b(?=\s*\d+(?:[.,]\d+)?\s*(?:ml|l)\b)/iu;
  const sourceWithoutPackaging = sourceName.replace(petPackagingPattern, " ");
  if (canonicalName(sourceWithoutPackaging) === displayCanonical) return true;
  if (hasSingleSupportedSpellingCleanup(sourceWithoutPackaging, displayName)) return true;
  return matchesDocumentedNameExpansion(sourceWithoutPackaging, displayName);
}

function nameSupportedByProductEvidence(product: ProductEvidence, displayName: string): boolean {
  if (nameSupportedBySource(product.sourceName, displayName)) return true;
  const referenceName = product.referenceCandidate?.name;
  return referenceName ? nameSupportedBySource(referenceName, displayName) : false;
}

function canonicalName(value: string): string {
  return canonicalNameTokens(value).join("");
}

function canonicalNameTokens(value: string): readonly string[] {
  const normalized = value
    .normalize("NFKC")
    .toLowerCase()
    .replace(/(\p{N})\s*(?:grams?|gms?|gm|g)\b/gu, "$1g")
    .replace(/(\p{N})\s*(?:millilit(?:er|re)s?|ml)\b/gu, "$1ml")
    .replace(/[^\p{L}\p{N}]+/gu, " ")
    .trim();
  return normalized ? normalized.split(/\s+/u) : [];
}

function hasSingleSupportedSpellingCleanup(sourceName: string, displayName: string): boolean {
  const sourceTokens = canonicalNameTokens(sourceName);
  const displayTokens = canonicalNameTokens(displayName);
  if (sourceTokens.length !== displayTokens.length) return false;

  let spellingChanges = 0;
  for (let index = 0; index < sourceTokens.length; index += 1) {
    const sourceToken = sourceTokens[index]!;
    const displayToken = displayTokens[index]!;
    if (sourceToken === displayToken) continue;
    if (!isOneCharacterSpellingCleanup(sourceToken, displayToken)) return false;
    spellingChanges += 1;
    if (spellingChanges > 1) return false;
  }
  return spellingChanges === 1;
}

function isOneCharacterSpellingCleanup(sourceToken: string, displayToken: string): boolean {
  if (!/^\p{L}+$/u.test(sourceToken) || !/^\p{L}+$/u.test(displayToken)) return false;
  if (Math.min(sourceToken.length, displayToken.length) < 5 || Math.abs(sourceToken.length - displayToken.length) !== 1) return false;
  if (sourceToken[0] !== displayToken[0] || sourceToken.at(-1) !== displayToken.at(-1)) return false;

  const shorter = sourceToken.length < displayToken.length ? sourceToken : displayToken;
  const longer = sourceToken.length < displayToken.length ? displayToken : sourceToken;
  let shorterIndex = 0;
  let longerIndex = 0;
  let skippedLongerCharacter = false;

  while (shorterIndex < shorter.length && longerIndex < longer.length) {
    if (shorter[shorterIndex] === longer[longerIndex]) {
      shorterIndex += 1;
      longerIndex += 1;
      continue;
    }
    if (skippedLongerCharacter) return false;
    skippedLongerCharacter = true;
    longerIndex += 1;
  }

  return true;
}

const DOCUMENTED_NAME_EXPANSIONS: readonly Readonly<{
  source: readonly string[];
  display: readonly string[];
}>[] = [
  { source: ["maggi", "masala"], display: ["maggi", "masala", "noodles"] },
  { source: ["colgate", "maxfrsh", "red"], display: ["colgate", "maxfresh", "red", "gel"] },
];

function matchesDocumentedNameExpansion(sourceName: string, displayName: string): boolean {
  const sourceTokens = canonicalNameTokens(sourceName);
  const displayTokens = canonicalNameTokens(displayName);

  for (const expansion of DOCUMENTED_NAME_EXPANSIONS) {
    for (let index = 0; index <= sourceTokens.length - expansion.source.length; index += 1) {
      const sourceSegment = sourceTokens.slice(index, index + expansion.source.length);
      if (!sameTokens(sourceSegment, expansion.source)) continue;
      const expanded = [
        ...sourceTokens.slice(0, index),
        ...expansion.display,
        ...sourceTokens.slice(index + expansion.source.length),
      ];
      if (sameTokens(expanded, displayTokens)) return true;
    }
  }
  return false;
}

function sameTokens(left: readonly string[], right: readonly string[]): boolean {
  return left.length === right.length && left.every((token, index) => token === right[index]);
}

function geminiText(input: unknown): string | null {
  if (!isRecord(input) || !Array.isArray(input.candidates)) return null;
  const candidate = input.candidates[0];
  if (!isRecord(candidate) || !isRecord(candidate.content) || !Array.isArray(candidate.content.parts)) return null;
  const part = candidate.content.parts[0];
  return isRecord(part) && typeof part.text === "string" ? part.text : null;
}

function providerProblem(error: unknown): Readonly<{ statusCode: 502 | 503; code: string; title: string }> {
  if (error instanceof ProviderError) {
    return { statusCode: error.statusCode, code: error.code, title: error.message };
  }
  return {
    statusCode: 502,
    code: "catalog.enrichment_provider_failed",
    title: "Catalog enrichment with Gemini did not complete.",
  };
}

function invalidProviderResponse(): ProviderError {
  return new ProviderError(502, "catalog.enrichment_provider_invalid_response", "Catalog enrichment with Gemini returned an invalid response.");
}

class ProviderError extends Error {
  constructor(
    readonly statusCode: 502 | 503,
    readonly code: string,
    message: string,
  ) {
    super(message);
  }
}

function throwIfAborted(signal?: AbortSignal): void {
  if (!signal?.aborted) return;
  if (signal.reason !== undefined) throw signal.reason;
  const error = new Error("The operation was aborted.");
  error.name = "AbortError";
  throw error;
}

function isAbortError(error: unknown): boolean {
  return typeof error === "object" && error !== null && "name" in error && error.name === "AbortError";
}

function waitForAbortableDelay(delayMs: number, signal?: AbortSignal): Promise<void> {
  if (!signal) return new Promise((resolve) => setTimeout(resolve, delayMs));
  if (signal.aborted) {
    try {
      throwIfAborted(signal);
    } catch (error) {
      return Promise.reject(error);
    }
  }
  return new Promise<void>((resolve, reject) => {
    const timeout = setTimeout(() => {
      signal.removeEventListener("abort", onAbort);
      resolve();
    }, delayMs);
    const onAbort = () => {
      clearTimeout(timeout);
      signal.removeEventListener("abort", onAbort);
      try {
        throwIfAborted(signal);
      } catch (error) {
        reject(error);
      }
    };
    signal.addEventListener("abort", onAbort, { once: true });
  });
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
    Number.isSafeInteger(summary.version) && summary.version >= 1 &&
    (summary.stagedRowCount === undefined ||
      (Number.isSafeInteger(summary.stagedRowCount) && summary.stagedRowCount >= 0 && summary.stagedRowCount <= MAX_ROWS));
}

function validStagedRow(row: SourceSkuPreviewStagedRow): boolean {
  return typeof row.stagedRowId === "string" && row.stagedRowId.length > 0 &&
    typeof row.sourceSheetName === "string" && row.sourceSheetName.trim().length > 0 &&
    Array.isArray(row.sourceColumns) && row.sourceColumns.every((column) => typeof column === "string") &&
    Number.isSafeInteger(row.rowNumber) && row.rowNumber >= 1 &&
    typeof row.rowHash === "string" && row.rowHash.length > 0 &&
    isRecord(row.normalizedValues) &&
    Object.entries(row.normalizedValues).every(([key, value]) => /^column:[1-9][0-9]*$/.test(key) && typeof value === "string") &&
    Array.isArray(row.issueCodes) && row.issueCodes.every((code) => typeof code === "string");
}

function normalizedText(value: string): string | null {
  const normalized = value.trim();
  return normalized.length > 0 ? normalized : null;
}

function failure(
  statusCode: LoadProblem["statusCode"],
  code: string,
  title: string,
): Readonly<{ ok: false; problem: LoadProblem }> {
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
      title: "The inventory export shape materially changed. Create and human-confirm a fresh Mapping Profile before reviewing enrichment.",
    },
  };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
