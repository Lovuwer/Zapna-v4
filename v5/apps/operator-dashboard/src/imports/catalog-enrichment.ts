import type { OperatorAuthMode } from "../config/operator-runtime-config";

export type CatalogEnrichmentProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
  mappingReviewRequired?: true;
  progress?: CatalogEnrichmentProgress;
}>;

export type CatalogEnrichmentProgress = Readonly<{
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

export type CatalogEnrichmentNameProposal = Readonly<{
  sourceProductIdentity: string;
  sourceName: string;
  displayName: string;
  confidence: number;
  status: "ready" | "attention";
  canAcceptProposal: boolean;
  reason?: string;
}>;

export type CatalogEnrichmentTaxonomyCategory = Readonly<{
  categoryId: string;
  displayName: string;
  parentCategoryId: string | null;
}>;

export type CatalogEnrichmentAttentionReview = Readonly<
  | { kind: "name"; sourceProductIdentity: string; decision: "accept_proposal" | "keep_source" }
  | { kind: "category"; sourceProductIdentity: string; categoryId: string }
  | { kind: "source_category"; sourceCategory: string; categoryId: string }
  | { kind: "family"; familyRef: string; decision: "accept_proposal" | "keep_separate" }
  | { kind: "family_member"; familyRef: string; sourceProductIdentity: string; decision: "keep_separate" }
>;

export type CatalogEnrichmentSourceCategoryProposal = Readonly<{
  sourceCategory: string;
  categoryId: string | null;
  confidence: number;
  status: "ready" | "attention";
  reason?: string;
}>;

export type CatalogEnrichmentIndividualCategoryProposal = Readonly<{
  sourceProductIdentity: string;
  sourceName: string;
  categoryId: string | null;
  confidence: number;
  status: "ready" | "attention";
  reason?: string;
}>;

export type CatalogEnrichmentFamilyProposal = Readonly<{
  familyRef: string;
  displayName: string;
  confidence: number;
  status: "ready" | "attention";
  canAcceptProposal: boolean;
  members: readonly Readonly<{
    sourceProductIdentity: string;
    sourceName: string;
    variantLabel: string;
    packBaseQuantity?: number;
    canSeparate: boolean;
  }>[];
  reason?: string;
}>;

export type CatalogEnrichmentReferenceEvidence = Readonly<{
  sourceProductIdentity: string;
  status: "matching" | "conflict";
  gtin: string;
  metadata: Readonly<{
    name?: string;
    brand?: string;
    quantity?: string;
  }>;
  provenance: Readonly<{
    source: string;
    sourceRecordId: string;
    dataLicense: string;
    attribution: string;
  }>;
  reason?: string;
}>;

export type CatalogEnrichmentReadyProductExample = Readonly<{
  sourceProductIdentity: string;
  sourceName: string;
  displayName: string;
  categoryId: string;
  familyName: string;
  variantLabel: string;
}>;

export type CatalogEnrichmentExcludedProductExample = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  sourceName: string | null;
  issueCodes: readonly string[];
}>;

export type CatalogEnrichmentProposal = Readonly<{
  proposalId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  taxonomy: readonly CatalogEnrichmentTaxonomyCategory[];
  products: Readonly<{
    summary: Readonly<{ ready: number; attention: number; excluded: number }>;
    readyExamples: readonly CatalogEnrichmentReadyProductExample[];
    excludedExamples: readonly CatalogEnrichmentExcludedProductExample[];
  }>;
  names: Readonly<{
    summary: Readonly<{ ready: number; attention: number }>;
    examples: readonly CatalogEnrichmentNameProposal[];
    attention: readonly CatalogEnrichmentNameProposal[];
  }>;
  categories: Readonly<{
    summary: Readonly<{ ready: number; attention: number }>;
    sourceCategoryMappings: readonly CatalogEnrichmentSourceCategoryProposal[];
    individualMappings: readonly CatalogEnrichmentIndividualCategoryProposal[];
    attention: readonly (CatalogEnrichmentSourceCategoryProposal | CatalogEnrichmentIndividualCategoryProposal)[];
  }>;
  families: Readonly<{
    summary: Readonly<{
      sourceSkus: number;
      proposedProducts: number;
      additionalVariants: number;
      confidentFamilies: number;
      attentionFamilies: number;
    }>;
    examples: readonly CatalogEnrichmentFamilyProposal[];
    attention: readonly CatalogEnrichmentFamilyProposal[];
  }>;
  references: Readonly<{
    summary: Readonly<{ matching: number; conflicts: number }>;
    examples: readonly CatalogEnrichmentReferenceEvidence[];
    conflicts: readonly CatalogEnrichmentReferenceEvidence[];
  }>;
  progress?: CatalogEnrichmentProgress;
}>;

export type CatalogEnrichmentAcceptance = Readonly<{
  enrichmentReviewId: string;
  accepted: Readonly<{
    names: number;
    categories: number;
    families: number;
    publishableProducts: number;
  }>;
  attention: Readonly<{
    names: number;
    categories: number;
    families: number;
  }>;
}>;

export type CatalogEnrichmentViewState = Readonly<{
  proposal?: CatalogEnrichmentProposal;
  accepted?: CatalogEnrichmentAcceptance;
  busy?: boolean;
  problem?: CatalogEnrichmentProblem;
  progress?: CatalogEnrichmentProgress;
}>;

export type CatalogEnrichmentResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: CatalogEnrichmentProblem }>;

export function createCatalogEnrichmentClient(options: Readonly<{
  authMode: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof: (signal?: AbortSignal) => Promise<string>;
  fetch?: typeof globalThis.fetch;
}>) {
  const fetchImpl = options.fetch ?? globalThis.fetch;

  async function request<T>(
    path: string,
    body: unknown,
    parse: (value: unknown) => T | null,
    signal?: AbortSignal,
  ): Promise<CatalogEnrichmentResult<T>> {
    try {
      const proof = await options.deviceBindingProof(signal);
      if (typeof proof !== "string" || proof.trim() === "") {
        return { ok: false, problem: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const headers = new Headers({
        "content-type": "application/json",
        "X-Zapna-Client-Surface": "operator_web",
        "X-Device-Binding-Proof": proof.trim(),
      });
      if (options.authMode === "bearer") {
        if (!options.authToken) throw new Error("bearer_auth_token_provider_required");
        const token = await options.authToken();
        if (!token) {
          return { ok: false, problem: { code: "auth.session_required", title: "The operator session is unavailable.", retryable: false } };
        }
        headers.set("authorization", `Bearer ${token}`);
      }

      const response = await fetchImpl(path, {
        method: "POST",
        headers,
        body: JSON.stringify(body),
        credentials: options.authMode === "cookie" ? "include" : "omit",
        signal,
      });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return problem(payload, response.status);
      const parsed = parse(payload);
      if (!parsed) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The catalog enrichment response is not usable.", retryable: false } };
      }
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The catalog enrichment service is unavailable.", retryable: true } };
    }
  }

  return {
    propose: async (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      mappingProfileId: string;
      parseRunId: string;
      parseRunVersion: number;
      onProgress?: (progress: CatalogEnrichmentProgress) => void;
      signal?: AbortSignal;
    }>): Promise<CatalogEnrichmentResult<CatalogEnrichmentProposal>> => {
      let lastCompletedProducts = -1;
      for (;;) {
        const result = await request(
          `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/catalog-enrichment-proposals`,
          {
            mappingProfileId: input.mappingProfileId,
            parseRunId: input.parseRunId,
            parseRunVersion: input.parseRunVersion,
          },
          parseCatalogEnrichmentStep,
          input.signal,
        );
        if (!result.ok) return result;
        if (
          result.data.mappingProfileId !== input.mappingProfileId ||
          result.data.parseRunId !== input.parseRunId ||
          result.data.parseRunVersion !== input.parseRunVersion
        ) {
          return { ok: false, problem: { code: "contract.incompatible", title: "The catalog enrichment response belongs to a different staged import.", retryable: false } };
        }
        if (result.data.kind === "processing") {
          if (result.data.progress.completedProducts < lastCompletedProducts) {
            return { ok: false, problem: { code: "contract.incompatible", title: "Catalog preparation did not advance durably.", retryable: true, progress: result.data.progress } };
          }
          if (
            result.data.progress.completedProducts === lastCompletedProducts &&
            result.data.retryAfterMs === undefined
          ) {
            return { ok: false, problem: { code: "contract.incompatible", title: "Catalog preparation did not advance durably.", retryable: true, progress: result.data.progress } };
          }
          lastCompletedProducts = result.data.progress.completedProducts;
          input.onProgress?.(result.data.progress);
          if (result.data.retryAfterMs !== undefined) {
            await waitForRetry(result.data.retryAfterMs, input.signal);
          }
          continue;
        }
        if (result.data.proposal.progress) input.onProgress?.(result.data.proposal.progress);
        return { ok: true, data: result.data.proposal };
      }
    },
    reviewAttention: async (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      proposalId: string;
      review: CatalogEnrichmentAttentionReview;
      signal?: AbortSignal;
    }>): Promise<CatalogEnrichmentResult<CatalogEnrichmentProposal>> => {
      const result = await request(
        `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/catalog-enrichment-proposals/${encodeURIComponent(input.proposalId)}/review-attention`,
        input.review,
        parseCatalogEnrichmentProposal,
        input.signal,
      );
      if (!result.ok) return result;
      if (result.data.proposalId !== input.proposalId) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The catalog enrichment review belongs to a different proposal.", retryable: false } };
      }
      return result;
    },
    acceptReady: (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      proposalId: string;
      signal?: AbortSignal;
    }>): Promise<CatalogEnrichmentResult<CatalogEnrichmentAcceptance>> => request(
      `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/catalog-enrichment-proposals/${encodeURIComponent(input.proposalId)}/accept-ready`,
      { acceptReadyNames: true, acceptReadyCategories: true, acceptReadyFamilies: true },
      parseCatalogEnrichmentAcceptance,
      input.signal,
    ),
  };
}

export function parseCatalogEnrichmentProposal(input: unknown): CatalogEnrichmentProposal | null {
  if (!isRecord(input) || typeof input.proposalId !== "string" || typeof input.mappingProfileId !== "string" || typeof input.parseRunId !== "string" || !positiveInteger(input.parseRunVersion) || !Array.isArray(input.taxonomy) || !isRecord(input.products) || !isRecord(input.names) || !isRecord(input.categories) || !isRecord(input.families) || !isRecord(input.references)) return null;
  const productSummary = parseProductSummary(input.products.summary);
  const namesSummary = parseSummary(input.names.summary);
  const categorySummary = parseSummary(input.categories.summary);
  const familySummary = parseFamilySummary(input.families.summary);
  const referenceSummary = parseReferenceSummary(input.references.summary);
  if (!productSummary || !namesSummary || !categorySummary || !familySummary || !referenceSummary || !Array.isArray(input.products.readyExamples) || !Array.isArray(input.products.excludedExamples) || !Array.isArray(input.names.examples) || !Array.isArray(input.names.attention) || !Array.isArray(input.categories.sourceCategoryMappings) || !Array.isArray(input.categories.individualMappings) || !Array.isArray(input.categories.attention) || !Array.isArray(input.families.examples) || !Array.isArray(input.families.attention) || !Array.isArray(input.references.examples) || !Array.isArray(input.references.conflicts)) return null;

  const examples = input.names.examples.map(parseNameProposal);
  const nameAttention = input.names.attention.map(parseNameProposal);
  const sourceCategoryMappings = input.categories.sourceCategoryMappings.map(parseSourceCategoryProposal);
  const individualMappings = input.categories.individualMappings.map(parseIndividualCategoryProposal);
  const taxonomy = input.taxonomy.map(parseTaxonomyCategory);
  const familyExamples = input.families.examples.map(parseFamilyProposal);
  const familyAttention = input.families.attention.map(parseFamilyProposal);
  const referenceExamples = input.references.examples.map(parseReferenceEvidence);
  const referenceConflicts = input.references.conflicts.map(parseReferenceEvidence);
  const readyProductExamples = input.products.readyExamples.map(parseReadyProductExample);
  const excludedProductExamples = input.products.excludedExamples.map(parseExcludedProductExample);
  if (readyProductExamples.some((item) => item === null) || excludedProductExamples.some((item) => item === null) || examples.some((item) => item === null) || nameAttention.some((item) => item === null) || sourceCategoryMappings.some((item) => item === null) || individualMappings.some((item) => item === null) || taxonomy.some((item) => item === null) || familyExamples.some((item) => item === null) || familyAttention.some((item) => item === null) || referenceExamples.some((item) => item === null) || referenceConflicts.some((item) => item === null)) return null;

  const categoryAttention: Array<CatalogEnrichmentSourceCategoryProposal | CatalogEnrichmentIndividualCategoryProposal> = [];
  for (const raw of input.categories.attention) {
    const parsed = isRecord(raw) && typeof raw.sourceCategory === "string"
      ? parseSourceCategoryProposal(raw)
      : parseIndividualCategoryProposal(raw);
    if (!parsed) return null;
    categoryAttention.push(parsed);
  }

  const progress = input.progress === undefined ? undefined : parseCatalogEnrichmentProgress(input.progress);
  if (input.progress !== undefined && !progress) return null;
  return {
    proposalId: input.proposalId,
    mappingProfileId: input.mappingProfileId,
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    taxonomy: taxonomy as CatalogEnrichmentTaxonomyCategory[],
    products: {
      summary: productSummary,
      readyExamples: readyProductExamples as CatalogEnrichmentReadyProductExample[],
      excludedExamples: excludedProductExamples as CatalogEnrichmentExcludedProductExample[],
    },
    names: {
      summary: namesSummary,
      examples: examples as CatalogEnrichmentNameProposal[],
      attention: nameAttention as CatalogEnrichmentNameProposal[],
    },
    categories: {
      summary: categorySummary,
      sourceCategoryMappings: sourceCategoryMappings as CatalogEnrichmentSourceCategoryProposal[],
      individualMappings: individualMappings as CatalogEnrichmentIndividualCategoryProposal[],
      attention: categoryAttention,
    },
    families: {
      summary: familySummary,
      examples: familyExamples as CatalogEnrichmentFamilyProposal[],
      attention: familyAttention as CatalogEnrichmentFamilyProposal[],
    },
    references: {
      summary: referenceSummary,
      examples: referenceExamples as CatalogEnrichmentReferenceEvidence[],
      conflicts: referenceConflicts as CatalogEnrichmentReferenceEvidence[],
    },
    ...(progress ? { progress } : {}),
  };
}

function parseProductSummary(input: unknown): { ready: number; attention: number; excluded: number } | null {
  if (!isRecord(input) || !nonNegativeInteger(input.ready) || !nonNegativeInteger(input.attention) || !nonNegativeInteger(input.excluded)) return null;
  return { ready: input.ready, attention: input.attention, excluded: input.excluded };
}

function parseReadyProductExample(input: unknown): CatalogEnrichmentReadyProductExample | null {
  if (!isRecord(input) || typeof input.sourceProductIdentity !== "string" || typeof input.sourceName !== "string" || typeof input.displayName !== "string" || typeof input.categoryId !== "string" || typeof input.familyName !== "string" || typeof input.variantLabel !== "string") return null;
  return {
    sourceProductIdentity: input.sourceProductIdentity,
    sourceName: input.sourceName,
    displayName: input.displayName,
    categoryId: input.categoryId,
    familyName: input.familyName,
    variantLabel: input.variantLabel,
  };
}

function parseExcludedProductExample(input: unknown): CatalogEnrichmentExcludedProductExample | null {
  if (!isRecord(input) || !positiveInteger(input.sourceRowNumber) || (input.sourceProductIdentity !== null && typeof input.sourceProductIdentity !== "string") || (input.sourceName !== null && typeof input.sourceName !== "string") || !Array.isArray(input.issueCodes) || !input.issueCodes.every((code) => typeof code === "string")) return null;
  return {
    sourceRowNumber: input.sourceRowNumber,
    sourceProductIdentity: input.sourceProductIdentity as string | null,
    sourceName: input.sourceName as string | null,
    issueCodes: input.issueCodes as string[],
  };
}

type CatalogEnrichmentStep = Readonly<{
  kind: "processing";
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  progress: CatalogEnrichmentProgress;
  retryAfterMs?: number;
}> | Readonly<{
  kind: "proposal";
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  proposal: CatalogEnrichmentProposal;
}>;

function parseCatalogEnrichmentStep(input: unknown): CatalogEnrichmentStep | null {
  const proposal = parseCatalogEnrichmentProposal(input);
  if (proposal) {
    return {
      kind: "proposal",
      mappingProfileId: proposal.mappingProfileId,
      parseRunId: proposal.parseRunId,
      parseRunVersion: proposal.parseRunVersion,
      proposal,
    };
  }
  if (!isRecord(input) || input.state !== "processing" || typeof input.mappingProfileId !== "string" || typeof input.parseRunId !== "string" || !positiveInteger(input.parseRunVersion)) return null;
  const progress = parseCatalogEnrichmentProgress(input.progress);
  if (!progress) return null;
  const retryAfterMs = input.retryAfterMs === undefined
    ? undefined
    : positiveInteger(input.retryAfterMs) && input.retryAfterMs <= 5_000
      ? input.retryAfterMs
      : null;
  if (retryAfterMs === null) return null;
  return {
    kind: "processing",
    mappingProfileId: input.mappingProfileId,
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    progress,
    ...(retryAfterMs === undefined ? {} : { retryAfterMs }),
  };
}

export function parseCatalogEnrichmentProgress(input: unknown): CatalogEnrichmentProgress | null {
  if (!isRecord(input) ||
    (input.stage !== "preparing_products" && input.stage !== "final_checks" && input.stage !== "ready_for_review") ||
    !nonNegativeInteger(input.totalProducts) ||
    !nonNegativeInteger(input.completedProducts) ||
    !nonNegativeInteger(input.failedProducts) ||
    !nonNegativeInteger(input.totalBatches) ||
    !nonNegativeInteger(input.completedBatches) ||
    !nonNegativeInteger(input.failedBatches) ||
    !(input.retriedBatches === undefined || nonNegativeInteger(input.retriedBatches)) ||
    !nonNegativeInteger(input.remainingBatches)) return null;
  if (
    input.completedProducts > input.totalProducts ||
    input.failedProducts > input.totalProducts ||
    input.completedProducts + input.failedProducts > input.totalProducts ||
    input.completedBatches > input.totalBatches ||
    input.failedBatches > input.totalBatches ||
    input.failedBatches > input.remainingBatches ||
    (input.retriedBatches !== undefined && input.retriedBatches > input.totalBatches) ||
    input.remainingBatches > input.totalBatches ||
    input.completedBatches + input.remainingBatches !== input.totalBatches
  ) return null;
  return {
    stage: input.stage,
    totalProducts: input.totalProducts,
    completedProducts: input.completedProducts,
    failedProducts: input.failedProducts,
    totalBatches: input.totalBatches,
    completedBatches: input.completedBatches,
    failedBatches: input.failedBatches,
    retriedBatches: input.retriedBatches ?? 0,
    remainingBatches: input.remainingBatches,
  };
}

function parseReferenceEvidence(input: unknown): CatalogEnrichmentReferenceEvidence | null {
  if (!isRecord(input) || typeof input.sourceProductIdentity !== "string" || (input.status !== "matching" && input.status !== "conflict") || typeof input.gtin !== "string" || !isRecord(input.metadata) || !isRecord(input.provenance) || (input.reason !== undefined && typeof input.reason !== "string")) return null;
  if ((input.metadata.name !== undefined && typeof input.metadata.name !== "string") || (input.metadata.brand !== undefined && typeof input.metadata.brand !== "string") || (input.metadata.quantity !== undefined && typeof input.metadata.quantity !== "string")) return null;
  if (typeof input.provenance.source !== "string" || typeof input.provenance.sourceRecordId !== "string" || typeof input.provenance.dataLicense !== "string" || typeof input.provenance.attribution !== "string") return null;
  return {
    sourceProductIdentity: input.sourceProductIdentity,
    status: input.status,
    gtin: input.gtin,
    metadata: {
      ...(typeof input.metadata.name === "string" ? { name: input.metadata.name } : {}),
      ...(typeof input.metadata.brand === "string" ? { brand: input.metadata.brand } : {}),
      ...(typeof input.metadata.quantity === "string" ? { quantity: input.metadata.quantity } : {}),
    },
    provenance: {
      source: input.provenance.source,
      sourceRecordId: input.provenance.sourceRecordId,
      dataLicense: input.provenance.dataLicense,
      attribution: input.provenance.attribution,
    },
    ...(typeof input.reason === "string" ? { reason: input.reason } : {}),
  };
}

function parseReferenceSummary(input: unknown): CatalogEnrichmentProposal["references"]["summary"] | null {
  if (!isRecord(input) || !nonNegativeInteger(input.matching) || !nonNegativeInteger(input.conflicts)) return null;
  return { matching: input.matching, conflicts: input.conflicts };
}

export function parseCatalogEnrichmentAcceptance(input: unknown): CatalogEnrichmentAcceptance | null {
  if (!isRecord(input) || typeof input.enrichmentReviewId !== "string" || !isRecord(input.accepted) || !isRecord(input.attention)) return null;
  if (!nonNegativeInteger(input.accepted.names) || !nonNegativeInteger(input.accepted.categories) || !nonNegativeInteger(input.accepted.families) || !nonNegativeInteger(input.accepted.publishableProducts) || !nonNegativeInteger(input.attention.names) || !nonNegativeInteger(input.attention.categories) || !nonNegativeInteger(input.attention.families)) return null;
  return {
    enrichmentReviewId: input.enrichmentReviewId,
    accepted: {
      names: input.accepted.names,
      categories: input.accepted.categories,
      families: input.accepted.families,
      publishableProducts: input.accepted.publishableProducts,
    },
    attention: {
      names: input.attention.names,
      categories: input.attention.categories,
      families: input.attention.families,
    },
  };
}

function parseFamilyProposal(input: unknown): CatalogEnrichmentFamilyProposal | null {
  if (!isRecord(input) || typeof input.familyRef !== "string" || typeof input.displayName !== "string" || !validConfidence(input.confidence) || !validStatus(input.status) || typeof input.canAcceptProposal !== "boolean" || !Array.isArray(input.members) || input.members.length === 0 || (input.reason !== undefined && typeof input.reason !== "string")) return null;
  const members = input.members.map((member) => {
    if (!isRecord(member) || typeof member.sourceProductIdentity !== "string" || typeof member.sourceName !== "string" || typeof member.variantLabel !== "string" || typeof member.canSeparate !== "boolean" || (member.packBaseQuantity !== undefined && (!positiveNumber(member.packBaseQuantity)))) return null;
    return {
      sourceProductIdentity: member.sourceProductIdentity,
      sourceName: member.sourceName,
      variantLabel: member.variantLabel,
      canSeparate: member.canSeparate,
      ...(member.packBaseQuantity === undefined ? {} : { packBaseQuantity: member.packBaseQuantity }),
    };
  });
  if (members.some((member) => member === null)) return null;
  return {
    familyRef: input.familyRef,
    displayName: input.displayName,
    confidence: input.confidence,
    status: input.status,
    canAcceptProposal: input.canAcceptProposal,
    members: members as CatalogEnrichmentFamilyProposal["members"],
    ...(typeof input.reason === "string" ? { reason: input.reason } : {}),
  };
}

function parseFamilySummary(input: unknown): CatalogEnrichmentProposal["families"]["summary"] | null {
  if (!isRecord(input) || !nonNegativeInteger(input.sourceSkus) || !nonNegativeInteger(input.proposedProducts) || !nonNegativeInteger(input.additionalVariants) || !nonNegativeInteger(input.confidentFamilies) || !nonNegativeInteger(input.attentionFamilies)) return null;
  return {
    sourceSkus: input.sourceSkus,
    proposedProducts: input.proposedProducts,
    additionalVariants: input.additionalVariants,
    confidentFamilies: input.confidentFamilies,
    attentionFamilies: input.attentionFamilies,
  };
}

function parseNameProposal(input: unknown): CatalogEnrichmentNameProposal | null {
  if (!isRecord(input) || typeof input.sourceProductIdentity !== "string" || typeof input.sourceName !== "string" || typeof input.displayName !== "string" || !validConfidence(input.confidence) || !validStatus(input.status) || typeof input.canAcceptProposal !== "boolean" || (input.reason !== undefined && typeof input.reason !== "string")) return null;
  return {
    sourceProductIdentity: input.sourceProductIdentity,
    sourceName: input.sourceName,
    displayName: input.displayName,
    confidence: input.confidence,
    status: input.status,
    canAcceptProposal: input.canAcceptProposal,
    ...(typeof input.reason === "string" ? { reason: input.reason } : {}),
  };
}

function parseTaxonomyCategory(input: unknown): CatalogEnrichmentTaxonomyCategory | null {
  if (!isRecord(input) || typeof input.categoryId !== "string" || typeof input.displayName !== "string" || (input.parentCategoryId !== null && typeof input.parentCategoryId !== "string")) return null;
  return {
    categoryId: input.categoryId,
    displayName: input.displayName,
    parentCategoryId: input.parentCategoryId,
  };
}

function parseSourceCategoryProposal(input: unknown): CatalogEnrichmentSourceCategoryProposal | null {
  if (!isRecord(input) || typeof input.sourceCategory !== "string" || !nullableString(input.categoryId) || !validConfidence(input.confidence) || !validStatus(input.status) || (input.reason !== undefined && typeof input.reason !== "string")) return null;
  return {
    sourceCategory: input.sourceCategory,
    categoryId: input.categoryId,
    confidence: input.confidence,
    status: input.status,
    ...(typeof input.reason === "string" ? { reason: input.reason } : {}),
  };
}

function parseIndividualCategoryProposal(input: unknown): CatalogEnrichmentIndividualCategoryProposal | null {
  if (!isRecord(input) || typeof input.sourceProductIdentity !== "string" || typeof input.sourceName !== "string" || !nullableString(input.categoryId) || !validConfidence(input.confidence) || !validStatus(input.status) || (input.reason !== undefined && typeof input.reason !== "string")) return null;
  return {
    sourceProductIdentity: input.sourceProductIdentity,
    sourceName: input.sourceName,
    categoryId: input.categoryId,
    confidence: input.confidence,
    status: input.status,
    ...(typeof input.reason === "string" ? { reason: input.reason } : {}),
  };
}

function parseSummary(input: unknown): Readonly<{ ready: number; attention: number }> | null {
  if (!isRecord(input) || !nonNegativeInteger(input.ready) || !nonNegativeInteger(input.attention)) return null;
  return { ready: input.ready, attention: input.attention };
}

function problem(payload: unknown, status: number): CatalogEnrichmentResult<never> {
  if (isRecord(payload) && typeof payload.code === "string" && typeof payload.title === "string") {
    const progress = payload.progress === undefined ? undefined : parseCatalogEnrichmentProgress(payload.progress);
    return {
      ok: false,
      problem: {
        code: payload.code,
        title: payload.title,
        retryable: status >= 500,
        ...(payload.mappingReviewRequired === true ? { mappingReviewRequired: true as const } : {}),
        ...(progress ? { progress } : {}),
      },
    };
  }
  return { ok: false, problem: { code: "system.dependency_unready", title: "The catalog enrichment request failed.", retryable: status >= 500 } };
}

function validStatus(value: unknown): value is "ready" | "attention" {
  return value === "ready" || value === "attention";
}

function validConfidence(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value) && value >= 0 && value <= 1;
}

function positiveNumber(value: unknown): value is number {
  return typeof value === "number" && Number.isFinite(value) && value > 0;
}

function nullableString(value: unknown): value is string | null {
  return value === null || typeof value === "string";
}

function positiveInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}

function nonNegativeInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}

function waitForRetry(delayMs: number, signal?: AbortSignal): Promise<void> {
  if (signal?.aborted) return Promise.reject(new DOMException("The operation was aborted.", "AbortError"));
  return new Promise<void>((resolve, reject) => {
    const timeout = setTimeout(() => {
      signal?.removeEventListener("abort", onAbort);
      resolve();
    }, delayMs);
    const onAbort = () => {
      clearTimeout(timeout);
      signal?.removeEventListener("abort", onAbort);
      reject(new DOMException("The operation was aborted.", "AbortError"));
    };
    signal?.addEventListener("abort", onAbort, { once: true });
  });
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
