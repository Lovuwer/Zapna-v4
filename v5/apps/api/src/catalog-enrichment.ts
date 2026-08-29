import { randomUUID } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import type { FastifyInstance } from "fastify";
import type { CatalogState } from "./catalog-state.js";
import { normalizeTrustworthyGtin } from "./gtin.js";
import { hasPhase1TaxonomyCategory, PHASE1_TAXONOMY } from "./phase1-taxonomy.js";
import type {
  SourceSkuPreviewBackend,
  SourceSkuPreviewBackendProblem,
  SourceSkuPreviewParseRunSummary,
  SourceSkuPreviewStagedRow,
} from "./source-sku-preview.js";

export type CatalogEnrichmentMappingProfile = Readonly<{
  mappingProfileId: string;
  sourceShape: Readonly<{
    sheetName: string;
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
}>) => CatalogEnrichmentMappingProfile | null;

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
  }>[];
}>;

export type CatalogEnrichmentReviewLookup = (input: Readonly<{
  enrichmentReviewId: string;
  storeId: string;
  outletId: string;
}>) => AcceptedCatalogEnrichment | null;

type ProposalRequest = Readonly<{
  mappingProfileId?: unknown;
  parseRunId?: unknown;
  parseRunVersion?: unknown;
}>;

type AcceptRequest = Readonly<{
  acceptReadyNames?: unknown;
  acceptReadyCategories?: unknown;
}>;

type AttentionReviewRequest = Readonly<{
  kind?: unknown;
  sourceProductIdentity?: unknown;
  sourceCategory?: unknown;
  decision?: unknown;
  categoryId?: unknown;
}>;

type Params = Readonly<{ storeId: string; outletId: string }>;
type ProposalParams = Params & Readonly<{ proposalId: string }>;

type ProductEvidence = Readonly<{
  productRef: string;
  sourceProductIdentity: string;
  sourceName: string;
  sourceCategory: string | null;
  barcode: string | null;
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

type ProviderResult = Readonly<{
  names: readonly ProviderName[];
  sourceCategories: readonly ProviderSourceCategory[];
  individualCategories: readonly ProviderIndividualCategory[];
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

type ProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  names: readonly NameProposal[];
  sourceCategories: readonly SourceCategoryProposal[];
  individualCategories: readonly IndividualCategoryProposal[];
  products: readonly ProductEvidence[];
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
    }>;

type LoadResult =
  | Readonly<{ ok: true; products: readonly ProductEvidence[] }>
  | Readonly<{ ok: false; problem: SourceSkuPreviewBackendProblem }>;

const SOURCE_SKU_BACKEND_DECORATOR = "sourceSkuPreviewBackend";
const STAGED_PAGE_SIZE = 100;
const MAX_ROWS = 50_000;
const MAX_PAGES = Math.ceil(MAX_ROWS / STAGED_PAGE_SIZE) + 1;
const READY_CONFIDENCE = 0.8;

export function registerCatalogEnrichmentRoutes(
  app: FastifyInstance,
  getProfile: MappingProfileLookup,
  catalogState: Pick<CatalogState, "readCanonicalVariants">,
): CatalogEnrichmentReviewLookup {
  const proposals = new Map<string, ProposalRecord>();
  const reviews = new Map<string, AcceptedCatalogEnrichment>();

  app.post<{ Params: Params; Body: ProposalRequest }>(
    "/api/v1/stores/:storeId/outlets/:outletId/operator/catalog-enrichment-proposals",
    async (request, reply) => {
      const coordinates = parseCoordinates(request.body);
      if (!coordinates) {
        return reply.code(400).send({
          code: "catalog.enrichment_request_invalid",
          title: "Use only the confirmed mapping and staged parse coordinates when reviewing names and categories.",
        });
      }

      const profile = getProfile({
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

      const backend = readDecoratedBackend(app);
      if (!backend) {
        return reply.code(503).send({
          code: "system.dependency_unready",
          title: "The staged inventory service is unavailable.",
        });
      }

      const loaded = await loadProducts(backend, profile, {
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
        });
      }

      let products: readonly ProductEvidence[];
      try {
        products = await productsNeedingEnrichment(loaded.products, catalogState);
      } catch {
        return reply.code(503).send({
          code: "catalog.persistence_unavailable",
          title: "Catalog persistence is unavailable. The catalog review was not changed.",
        });
      }

      let provider: ProviderResult;
      if (products.length === 0) {
        provider = { names: [], sourceCategories: [], individualCategories: [] };
      } else {
        try {
          provider = await reviewWithGemini(products);
        } catch (error) {
          const problem = providerProblem(error);
          return reply.code(problem.statusCode).send({ code: problem.code, title: problem.title });
        }
      }

      const nameByRef = new Map(provider.names.map((proposal) => [proposal.productRef, proposal]));
      const sourceCategoryByValue = new Map(
        provider.sourceCategories.map((proposal) => [proposal.sourceCategory, proposal]),
      );
      const initialIndividualByRef = new Map(
        provider.individualCategories.map((proposal) => [proposal.productRef, proposal]),
      );

      const names: NameProposal[] = products.map((product) => {
        const proposal = nameByRef.get(product.productRef)!;
        const supported = nameSupportedBySource(product.sourceName, proposal.displayName);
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

      let fallbackIndividual: readonly ProviderIndividualCategory[] = [];
      if (fallbackProducts.length > 0) {
        try {
          fallbackIndividual = await reviewInsufficientCategoriesWithGemini(fallbackProducts);
        } catch (error) {
          const problem = providerProblem(error);
          return reply.code(problem.statusCode).send({ code: problem.code, title: problem.title });
        }
      }

      const individualByRef = new Map<string, ProviderIndividualCategory>([
        ...initialIndividualByRef,
        ...fallbackIndividual.map((proposal) => [proposal.productRef, proposal] as const),
      ]);
      const individualProducts = products.filter(
        (product) => product.sourceCategory === null || insufficientSourceCategories.has(product.sourceCategory),
      );
      const individualCategories: IndividualCategoryProposal[] = individualProducts.map((product) => {
        const proposal = individualByRef.get(product.productRef);
        if (!proposal) throw new Error("catalog enrichment lost an individual category decision");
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

      const proposalId = randomUUID();
      const record: ProposalRecord = {
        proposalId,
        storeId: request.params.storeId,
        outletId: request.params.outletId,
        ...coordinates,
        names,
        sourceCategories,
        individualCategories,
        products,
      };
      proposals.set(proposalId, record);

      return reply.code(201).send(proposalResponse(record));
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

      const proposal = proposals.get(request.params.proposalId);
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
          names: proposal.names.map((item) =>
            item.sourceProductIdentity === review.sourceProductIdentity ? reviewedName : item,
          ),
        };
        proposals.set(proposal.proposalId, updated);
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
          sourceCategories: proposal.sourceCategories.map((item) =>
            item.sourceCategory === review.sourceCategory ? reviewedSourceCategory : item,
          ),
          individualCategories: proposal.individualCategories.filter(
            (item) => !affectedProductIdentities.has(item.sourceProductIdentity),
          ),
        };
        proposals.set(proposal.proposalId, updated);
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
        individualCategories: proposal.individualCategories.map((item) =>
          item.sourceProductIdentity === review.sourceProductIdentity ? reviewedCategory : item,
        ),
      };
      proposals.set(proposal.proposalId, updated);
      return reply.send(proposalResponse(updated));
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

      const proposal = proposals.get(request.params.proposalId);
      if (!proposal || proposal.storeId !== request.params.storeId || proposal.outletId !== request.params.outletId) {
        return reply.code(404).send({
          code: "catalog.enrichment_proposal_not_found",
          title: "The catalog enrichment proposal was not found for this store and outlet.",
        });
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

      const presentations = proposal.products.flatMap((product) => {
        const name = namesByIdentity.get(product.sourceProductIdentity);
        const categoryId = individualByIdentity.get(product.sourceProductIdentity) ??
          (product.sourceCategory === null ? undefined : sourceCategoryByValue.get(product.sourceCategory));
        if (!name || !categoryId) return [];
        return [{
          sourceProductIdentity: product.sourceProductIdentity,
          displayName: name.displayName,
          categoryId,
        }];
      });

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
      reviews.set(enrichmentReviewId, accepted);

      return reply.code(201).send({
        enrichmentReviewId,
        accepted: {
          names: proposal.names.filter((item) => item.status === "ready").length,
          categories:
            proposal.sourceCategories.filter((item) => item.status === "ready").length +
            proposal.individualCategories.filter((item) => item.status === "ready").length,
          publishableProducts: presentations.length,
        },
        attention: {
          names: proposal.names.filter((item) => item.status === "attention").length,
          categories:
            proposal.sourceCategories.filter((item) => item.status === "attention").length +
            proposal.individualCategories.filter((item) => item.status === "attention").length,
        },
      });
    },
  );

  return ({ enrichmentReviewId, storeId, outletId }) => {
    const review = reviews.get(enrichmentReviewId);
    if (!review || review.storeId !== storeId || review.outletId !== outletId) return null;
    return review;
  };
}

function proposalResponse(record: ProposalRecord) {
  const readyNames = record.names.filter((item) => item.status === "ready");
  const attentionNames = record.names.filter((item) => item.status === "attention");
  const readySourceCategories = record.sourceCategories.filter((item) => item.status === "ready");
  const attentionSourceCategories = record.sourceCategories.filter((item) => item.status === "attention");
  const readyIndividualCategories = record.individualCategories.filter((item) => item.status === "ready");
  const attentionIndividualCategories = record.individualCategories.filter((item) => item.status === "attention");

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
  };
}

function parseCoordinates(input: ProposalRequest): Coordinates | null {
  if (!isRecord(input)) return null;
  const keys = Object.keys(input).sort();
  if (keys.length !== 3 || keys[0] !== "mappingProfileId" || keys[1] !== "parseRunId" || keys[2] !== "parseRunVersion") return null;
  if (typeof input.mappingProfileId !== "string" || !input.mappingProfileId.trim()) return null;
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
  return keys.length === 2 &&
    keys[0] === "acceptReadyCategories" &&
    keys[1] === "acceptReadyNames" &&
    input.acceptReadyNames === true &&
    input.acceptReadyCategories === true;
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
  return null;
}

async function loadProducts(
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
  if (selected.length === 0) {
    return failure(409, "source_sku.source_shape_mismatch", "The staged inventory does not contain rows for the confirmed source sheet.");
  }

  const identityIndex = profile.sourceShape.headers.indexOf(profile.sourceProductIdentity.sourceHeader);
  const nameIndex = mappedIndex(profile, "display_name");
  const categoryIndex = mappedIndex(profile, "category");
  const barcodeIndex = mappedIndex(profile, "barcode");
  if (identityIndex < 0 || nameIndex === undefined) return incompatibleContract();

  const products: ProductEvidence[] = [];
  const seenIdentities = new Set<string>();
  for (const row of selected) {
    const sourceProductIdentity = normalizedText(row.normalizedValues[`column:${identityIndex + 1}`] ?? "");
    const sourceName = normalizedText(row.normalizedValues[`column:${nameIndex + 1}`] ?? "");
    if (!sourceProductIdentity || !sourceName || seenIdentities.has(sourceProductIdentity)) continue;
    seenIdentities.add(sourceProductIdentity);
    const sourceCategory = categoryIndex === undefined
      ? null
      : normalizedText(row.normalizedValues[`column:${categoryIndex + 1}`] ?? "");
    const barcode = barcodeIndex === undefined
      ? null
      : normalizedText(row.normalizedValues[`column:${barcodeIndex + 1}`] ?? "");
    products.push({
      productRef: `p${products.length + 1}`,
      sourceProductIdentity,
      sourceName,
      sourceCategory,
      barcode,
    });
  }
  if (products.length === 0) {
    return failure(409, "catalog.enrichment_no_understood_products", "No staged products have both a stable source identity and source name to review.");
  }
  return { ok: true, products };
}

async function productsNeedingEnrichment(
  products: readonly ProductEvidence[],
  catalogState: Pick<CatalogState, "readCanonicalVariants">,
): Promise<readonly ProductEvidence[]> {
  const gtins = new Set<string>();
  for (const product of products) {
    if (!product.barcode) continue;
    const gtin = normalizeTrustworthyGtin(product.barcode);
    if (gtin) gtins.add(gtin);
  }
  const canonicalVariants = await catalogState.readCanonicalVariants([...gtins]);
  const result: ProductEvidence[] = [];
  for (const product of products) {
    const gtin = product.barcode ? normalizeTrustworthyGtin(product.barcode) : undefined;
    if (!gtin) {
      result.push(product);
      continue;
    }
    const canonicalVariant = canonicalVariants.get(gtin);
    if (canonicalVariant?.verificationState !== "Verified") result.push(product);
  }
  return result;
}

function mappedIndex(profile: CatalogEnrichmentMappingProfile, targetField: string): number | undefined {
  const mapping = profile.mappings.find((candidate) => !candidate.ignored && candidate.targetField === targetField);
  if (!mapping) return undefined;
  const index = profile.sourceShape.headers.indexOf(mapping.sourceHeader);
  return index >= 0 ? index : undefined;
}

async function reviewWithGemini(products: readonly ProductEvidence[]): Promise<ProviderResult> {
  const sourceCategories = [...new Set(products.flatMap((product) => product.sourceCategory ? [product.sourceCategory] : []))].sort();
  const providerInput = {
    products: products.map((product) => ({
      productRef: product.productRef,
      sourceName: product.sourceName,
      ...(product.sourceCategory ? { sourceCategory: product.sourceCategory } : {}),
    })),
    sourceCategories,
    allowedTaxonomy: taxonomyProviderInput(),
  };
  const parsed = await geminiJson(
    "You are reviewing supermarket presentation metadata only. Propose customer display names supported by the supplied source name. Never add unsupported claims, ingredients, certifications, health or regulatory attributes, or marketing descriptors. Map each unique source category to an existing supplied taxonomy category first. Only classify individual products here when they have no source category. Never create taxonomy nodes. Use null when uncertain. Return JSON with names [{productRef,displayName,confidence}], sourceCategories [{sourceCategory,categoryId,confidence}], and individualCategories [{productRef,categoryId,confidence}] for every product without a source category.",
    providerInput,
  );
  return parseProviderResult(parsed, products, sourceCategories);
}

async function reviewInsufficientCategoriesWithGemini(
  products: readonly ProductEvidence[],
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
  );
  return parseIndividualCategoryResult(parsed, products);
}

async function geminiJson(systemInstruction: string, providerInput: Readonly<Record<string, unknown>>): Promise<unknown> {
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
        generationConfig: { responseMimeType: "application/json" },
      }),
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

function parseProviderResult(
  parsed: unknown,
  products: readonly ProductEvidence[],
  sourceCategories: readonly string[],
): ProviderResult {
  if (!isRecord(parsed) || !Array.isArray(parsed.names) || !Array.isArray(parsed.sourceCategories) || !Array.isArray(parsed.individualCategories)) {
    throw invalidProviderResponse();
  }

  const productRefs = new Set(products.map((product) => product.productRef));
  const productsWithoutCategory = new Set(products.filter((product) => product.sourceCategory === null).map((product) => product.productRef));
  const categoryValues = new Set(sourceCategories);
  const seenNames = new Set<string>();
  const names: ProviderName[] = [];
  for (const value of parsed.names) {
    if (!isRecord(value) || typeof value.productRef !== "string" || !productRefs.has(value.productRef) || seenNames.has(value.productRef) ||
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
    if (!isRecord(value) || typeof value.sourceCategory !== "string" || !categoryValues.has(value.sourceCategory) || seenSourceCategories.has(value.sourceCategory) ||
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
  return { names, sourceCategories: mappedSourceCategories, individualCategories };
}

function parseIndividualCategoryResult(
  parsed: unknown,
  products: readonly ProductEvidence[],
): readonly ProviderIndividualCategory[] {
  if (!isRecord(parsed) || !Array.isArray(parsed.individualCategories)) throw invalidProviderResponse();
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
    if (!isRecord(value) || typeof value.productRef !== "string" || !expectedRefs.has(value.productRef) || seen.has(value.productRef) ||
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
  return value === null || (typeof value === "string" && value.trim().length > 0);
}

function validConfidence(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 && value <= 1;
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
  for (let index = 0; index < longer.length; index += 1) {
    if (longer.slice(0, index) + longer.slice(index + 1) === shorter) return true;
  }
  return false;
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

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}
