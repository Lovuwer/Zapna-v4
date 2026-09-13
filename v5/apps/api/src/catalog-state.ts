import postgres from "postgres";
import { PHASE1_TAXONOMY } from "./phase1-taxonomy.js";

export type StoreListingSourceFacts = Readonly<{
  sourceProductIdentity: string;
  itemCode: string | null;
  barcode: string | null;
  rawName: string;
  rawCategory: string | null;
  sellingPricePaise: number;
  mrpPaise: number | null;
  stockQuantity: number;
  onlineStockQuantity: number;
  available: boolean;
  missingFromCompleteSnapshot?: boolean;
}>;

export interface CatalogVariantRecord {
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
  packBaseQuantity?: number;
  /** Store-private source/commerce evidence; never serialized by the customer catalog. */
  source?: StoreListingSourceFacts;
}

export interface CatalogProductRecord {
  id: string;
  name: string;
  images: readonly string[];
  /** Store-private provenance for an accepted operator photo; never serialized by the customer catalog. */
  imageProvenance?: OperatorProductImageProvenance;
  categoryId: string;
  subcategoryId?: string;
  etaMins: number;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
  variants: readonly CatalogVariantRecord[];
}

export type OperatorProductImageProvenance = Readonly<{
  source: "operator_photo";
  original: Readonly<{
    ref: string;
    sha256: string;
    filename: string;
    contentType: "image/jpeg" | "image/png" | "image/webp";
  }>;
  processed: Readonly<{
    ref: string;
    contentType: "image/jpeg" | "image/png" | "image/webp";
    policyVersion: "v5-002-image-cleanup-v1";
  }>;
}>;

export type ProductImageContentType = "image/jpeg" | "image/png" | "image/webp";

export type OperatorProductImageAsset = Readonly<{
  productId: string;
  listingId: string;
  original: Readonly<{
    sha256: string;
    filename: string;
    contentType: ProductImageContentType;
    bytes: Uint8Array;
  }>;
  processed: Readonly<{
    sha256: string;
    contentType: ProductImageContentType;
    bytes: Uint8Array;
  }>;
}>;

export type OperatorProductImageAcceptanceReceipt = Readonly<{
  proposalId: string;
  productId: string;
  listingId: string;
  processedRef: string;
  provenance: OperatorProductImageProvenance;
}>;

export type AcceptOperatorProductImageResult =
  | Readonly<{
      state: "accepted";
      product: CatalogProductRecord;
      receipt: OperatorProductImageAcceptanceReceipt;
    }>
  | Readonly<{ state: "already_accepted"; receipt: OperatorProductImageAcceptanceReceipt }>
  | Readonly<{ state: "higher_precedence_image"; product: CatalogProductRecord }>
  | Readonly<{ state: "not_found" }>
  | Readonly<{ state: "catalog_changed" }>;

export type CatalogVerificationState = "Candidate" | "Verified" | "Quarantined";

export type CanonicalProductPresentation = Readonly<{
  id: string;
  name: string;
  images: readonly string[];
  categoryId: string;
  subcategoryId?: string;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
}>;

export type CanonicalVariantRecord = Readonly<{
  canonicalVariantId: string;
  gtin: string;
  verificationState: CatalogVerificationState;
  product: CanonicalProductPresentation;
  variant: Readonly<{
    label: string;
    unitLabel: string;
    packBaseQuantity?: number;
  }>;
}>;

export type CanonicalCatalogDecision =
  | Readonly<{
      type: "verify";
      canonicalVariant: CanonicalVariantRecord;
      provenance: Readonly<{
        source: "operator_confirmed_catalog_publication";
        sourceProductIdentity: string;
        openFoodFacts?: Readonly<{
          structuredData?: Readonly<{
            source: "Open Food Facts";
            sourceRecordId: string;
            dataLicense: string;
            attribution: string;
            name?: string;
            brand?: string;
            quantity?: string;
          }>;
          image?: Readonly<{
            source: "Open Food Facts";
            sourceRecordId: string;
            dataLicense: string;
            attribution: string;
            url: string;
            imageSource: "Open Food Facts";
            imageLicense: string;
          }>;
        }>;
      }>;
    }>
  | Readonly<{
      type: "enrich_image";
      gtin: string;
      canonicalVariantId: string;
      imageUrl: string;
      provenance: Readonly<{
        source: "Open Food Facts";
        sourceRecordId: string;
        dataLicense: string;
        attribution: string;
        imageSource: "Open Food Facts";
        imageLicense: string;
      }>;
    }>
  | Readonly<{
      type: "reuse";
      gtin: string;
      canonicalVariantId: string;
    }>
  | Readonly<{
      type: "quarantine";
      gtin: string;
      canonicalVariantId: string;
    }>;

export type CatalogPublicationIssue = Readonly<{
  code: string;
  field: string;
  message: string;
}>;

export type CatalogPublicationRowRecord = Readonly<{
  sourceRowNumber: number;
  sourceProductIdentity: string | null;
  status: "published" | "unpublished" | "not_updated";
  verificationState?: CatalogVerificationState;
  productId?: string;
  listingId?: string;
  errors: readonly CatalogPublicationIssue[];
  warnings: readonly CatalogPublicationIssue[];
}>;

export type CatalogPublicationResultRecord = Readonly<{
  summary: Readonly<{
    total: number;
    published: number;
    unpublished: number;
    notUpdated?: number;
    madeUnavailable?: number;
  }>;
  rows: readonly CatalogPublicationRowRecord[];
}>;

export type CatalogScopeRecord = Readonly<{
  publicationKey: string;
  products: readonly CatalogProductRecord[];
  result: CatalogPublicationResultRecord;
  sourceSnapshot?: Readonly<{ parseRunId: string; createdAt: string }>;
}>;

export type CatalogProductLookupResult =
  | Readonly<{ scopeExists: false; product: null }>
  | Readonly<{ scopeExists: true; product: CatalogProductRecord | null }>;

export type CatalogMappingProfileRecord = Readonly<{
  mappingProfileId: string;
  storeId: string;
  outletId: string;
  proposalId: string;
  profile: unknown;
}>;

export type CatalogMappingProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  parseRunId: string | null;
  parseRunVersion: number | null;
  proposal: unknown;
}>;

export type CatalogEnrichmentProposalRecord = Readonly<{
  proposalId: string;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  proposal: unknown;
}>;

export type CatalogEnrichmentBatchRecord = Readonly<{
  batchId: string;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  batchIndex: number;
  totalProducts: number;
  totalBatches: number;
  expectedProducts: readonly Readonly<{
    productRef: string;
    sourceProductIdentity: string;
  }>[];
  state: "completed" | "failed";
  result: unknown | null;
  errorCode: string | null;
  attemptCount: number;
}>;

export type CatalogEnrichmentReviewRecord = Readonly<{
  enrichmentReviewId: string;
  proposalId: string;
  proposalRevision: number;
  storeId: string;
  outletId: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  review: unknown;
}>;

export type CatalogOwnerImportSessionRecord = Readonly<{
  storeId: string;
  outletId: string;
  parseRunId: string;
  parseRunVersion: number;
  mappingDraft: unknown | null;
  mappingProposalId: string | null;
  mappingProfileId: string | null;
  enrichmentProposalId: string | null;
  enrichmentReviewId: string | null;
}>;

export type CatalogOwnerImportSessionPatch = Readonly<{
  storeId: string;
  outletId: string;
  parseRunId: string;
  parseRunVersion: number;
  mappingDraft?: unknown | null;
  mappingProposalId?: string | null;
  mappingProfileId?: string | null;
  enrichmentProposalId?: string | null;
  enrichmentReviewId?: string | null;
}>;

export type CatalogEnrichmentPublicationGuard = Readonly<{
  enrichmentReviewId: string;
  proposalId: string;
  proposalRevision: number;
}>;

export type CatalogImportRollbackResult = Readonly<{
  state: "rolled_back" | "already_rolled_back" | "not_found" | "conflict";
  importId: string;
  record: CatalogScopeRecord | null;
}>;

export class CatalogImportReplayConflictError extends Error {
  constructor() {
    super("This exact catalog import was already applied and is no longer the current store catalog.");
    this.name = "CatalogImportReplayConflictError";
  }
}

export class CatalogEnrichmentReviewChangedError extends Error {
  constructor() {
    super("The accepted catalog enrichment review is no longer current for this proposal.");
    this.name = "CatalogEnrichmentReviewChangedError";
  }
}

export type CatalogState = Readonly<{
  readScope(storeId: string, outletId: string): Promise<CatalogScopeRecord | null>;
  readLatestAppliedCatalogImportId(storeId: string, outletId: string): Promise<string | null>;
  readProduct(storeId: string, outletId: string, productId: string): Promise<CatalogProductLookupResult>;
  readMappingProposal(proposalId: string): Promise<CatalogMappingProposalRecord | null>;
  readMappingProposalByParseCoordinates(storeId: string, outletId: string, parseRunId: string, parseRunVersion: number): Promise<CatalogMappingProposalRecord | null>;
  saveMappingProposal(record: CatalogMappingProposalRecord): Promise<void>;
  readMappingProfile(mappingProfileId: string): Promise<CatalogMappingProfileRecord | null>;
  readMappingProfileByProposal(storeId: string, outletId: string, proposalId: string): Promise<CatalogMappingProfileRecord | null>;
  readMappingProfiles(storeId: string, outletId: string): Promise<readonly CatalogMappingProfileRecord[]>;
  saveMappingProfile(record: CatalogMappingProfileRecord): Promise<void>;
  readOwnerImportSession(storeId: string, outletId: string, parseRunId: string, parseRunVersion: number): Promise<CatalogOwnerImportSessionRecord | null>;
  updateOwnerImportSession(patch: CatalogOwnerImportSessionPatch): Promise<CatalogOwnerImportSessionRecord>;
  readEnrichmentProposal(proposalId: string): Promise<CatalogEnrichmentProposalRecord | null>;
  readEnrichmentProposalByCoordinates(storeId: string, outletId: string, mappingProfileId: string, parseRunId: string, parseRunVersion: number): Promise<CatalogEnrichmentProposalRecord | null>;
  saveEnrichmentProposal(record: CatalogEnrichmentProposalRecord): Promise<void>;
  compareAndSetEnrichmentProposal(record: CatalogEnrichmentProposalRecord, expectedProposal: unknown): Promise<boolean>;
  readEnrichmentBatches(storeId: string, outletId: string, mappingProfileId: string, parseRunId: string, parseRunVersion: number): Promise<readonly CatalogEnrichmentBatchRecord[]>;
  tryWithEnrichmentPreparationLock<T>(
    storeId: string,
    outletId: string,
    mappingProfileId: string,
    parseRunId: string,
    parseRunVersion: number,
    work: () => Promise<T>,
  ): Promise<Readonly<{ acquired: true; value: T }> | Readonly<{ acquired: false }>>;
  saveEnrichmentBatch(record: CatalogEnrichmentBatchRecord): Promise<CatalogEnrichmentBatchRecord>;
  readEnrichmentReview(enrichmentReviewId: string): Promise<CatalogEnrichmentReviewRecord | null>;
  readEnrichmentReviewByProposal(storeId: string, outletId: string, proposalId: string, proposalRevision: number): Promise<CatalogEnrichmentReviewRecord | null>;
  saveEnrichmentReview(record: CatalogEnrichmentReviewRecord): Promise<void>;
  attachEnrichmentReviewToOwnerImportSession(record: CatalogEnrichmentReviewRecord, expectedProposal: unknown): Promise<boolean>;
  readCanonicalVariants(gtins: readonly string[]): Promise<ReadonlyMap<string, CanonicalVariantRecord>>;
  acceptOperatorProductImage?(
    storeId: string,
    outletId: string,
    input: Readonly<{
      proposalId: string;
      expectedPublicationKey: string;
      productId: string;
      processedRef: string;
      provenance: OperatorProductImageProvenance;
      asset: OperatorProductImageAsset;
    }>,
  ): Promise<AcceptOperatorProductImageResult>;
  readOperatorProductImageAcceptance?(
    storeId: string,
    outletId: string,
    proposalId: string,
  ): Promise<OperatorProductImageAcceptanceReceipt | null>;
  readPublicProductImage?(
    processedSha256: string,
  ): Promise<Readonly<{ bytes: Uint8Array; contentType: ProductImageContentType }> | null>;
  readOperatorProductImageOriginal?(
    storeId: string,
    outletId: string,
    productId: string,
  ): Promise<Readonly<{
    bytes: Uint8Array;
    contentType: ProductImageContentType;
    filename: string;
    sha256: string;
  }> | null>;
  publishFirstScope(
    storeId: string,
    outletId: string,
    record: CatalogScopeRecord,
    canonicalDecisions?: readonly CanonicalCatalogDecision[],
    enrichmentGuard?: CatalogEnrichmentPublicationGuard,
  ): Promise<Readonly<{ created: boolean; record: CatalogScopeRecord }>>;
  replaceScopeIfCurrent(
    storeId: string,
    outletId: string,
    expectedPublicationKey: string,
    record: CatalogScopeRecord,
    canonicalDecisions?: readonly CanonicalCatalogDecision[],
    enrichmentGuard?: CatalogEnrichmentPublicationGuard,
  ): Promise<Readonly<{ replaced: boolean; record: CatalogScopeRecord }>>;
  rollbackImport?(
    storeId: string,
    outletId: string,
    importId: string,
  ): Promise<CatalogImportRollbackResult>;
  close(): Promise<void>;
}>;

type CatalogImportHistoryRecord = Readonly<{
  importId: string;
  before: CatalogScopeRecord | null;
  after: CatalogScopeRecord;
  state: "applied" | "rolled_back";
}>;

function cloneRecord(record: CatalogScopeRecord): CatalogScopeRecord {
  return structuredClone(record);
}

function cloneNullableRecord(record: CatalogScopeRecord | null): CatalogScopeRecord | null {
  return record ? cloneRecord(record) : null;
}

function scopeKey(storeId: string, outletId: string): string {
  return `${storeId.length}:${storeId}${outletId.length}:${outletId}`;
}

function historyKey(storeId: string, outletId: string, importId: string): string {
  return `${scopeKey(storeId, outletId)}${importId.length}:${importId}`;
}

function ownerSessionKey(storeId: string, outletId: string, parseRunId: string, parseRunVersion: number): string {
  return `${scopeKey(storeId, outletId)}${parseRunId.length}:${parseRunId}:${parseRunVersion}`;
}

function enrichmentPreparationLockKey(
  storeId: string,
  outletId: string,
  mappingProfileId: string,
  parseRunId: string,
  parseRunVersion: number,
): string {
  return `${scopeKey(storeId, outletId)}${mappingProfileId.length}:${mappingProfileId}${parseRunId.length}:${parseRunId}:${parseRunVersion}`;
}

function hasOwn(value: object, key: PropertyKey): boolean {
  return Object.prototype.hasOwnProperty.call(value, key);
}

function sameEnrichmentCoordinates(
  left: Pick<CatalogEnrichmentProposalRecord, "storeId" | "outletId" | "mappingProfileId" | "parseRunId" | "parseRunVersion">,
  right: Pick<CatalogEnrichmentProposalRecord, "storeId" | "outletId" | "mappingProfileId" | "parseRunId" | "parseRunVersion">,
): boolean {
  return left.storeId === right.storeId &&
    left.outletId === right.outletId &&
    left.mappingProfileId === right.mappingProfileId &&
    left.parseRunId === right.parseRunId &&
    left.parseRunVersion === right.parseRunVersion;
}

function enrichmentProposalReviewRevision(proposal: unknown): number | null {
  if (typeof proposal !== "object" || proposal === null || Array.isArray(proposal)) return null;
  const revision = (proposal as { reviewRevision?: unknown }).reviewRevision;
  if (revision === undefined) return 1;
  return typeof revision === "number" && Number.isSafeInteger(revision) && revision >= 1 ? revision : null;
}

function preserveOperatorImages(
  current: CatalogScopeRecord,
  next: CatalogScopeRecord,
): CatalogScopeRecord {
  const currentProducts = new Map(current.products.map((product) => [product.id, product]));
  return {
    ...next,
    products: next.products.map((product) => {
      if (product.images.length > 0) return product;
      const previous = currentProducts.get(product.id);
      if (!previous?.imageProvenance || previous.imageProvenance.source !== "operator_photo") return product;
      return {
        ...product,
        images: [...previous.images],
        imageProvenance: structuredClone(previous.imageProvenance),
      };
    }),
  };
}

function operatorImageMutationKey(processedSha256: string): string {
  return `operator-image:${processedSha256}`;
}

function orderedCanonicalDecisions(
  decisions: readonly CanonicalCatalogDecision[],
): readonly CanonicalCatalogDecision[] {
  const rank = (decision: CanonicalCatalogDecision): number => {
    if (decision.type === "verify") return 0;
    if (decision.type === "enrich_image") return 1;
    if (decision.type === "reuse") return 2;
    return 3;
  };
  return [...decisions].sort((left, right) => {
    const leftGtin = left.type === "verify" ? left.canonicalVariant.gtin : left.gtin;
    const rightGtin = right.type === "verify" ? right.canonicalVariant.gtin : right.gtin;
    return leftGtin.localeCompare(rightGtin) || rank(left) - rank(right);
  });
}

export function createCatalogState(): CatalogState {
  const scopes = new Map<string, CatalogScopeRecord>();
  const importHistory = new Map<string, CatalogImportHistoryRecord>();
  const mappingProposals = new Map<string, CatalogMappingProposalRecord>();
  const mappingProfiles = new Map<string, CatalogMappingProfileRecord>();
  const ownerImportSessions = new Map<string, CatalogOwnerImportSessionRecord>();
  const enrichmentProposals = new Map<string, CatalogEnrichmentProposalRecord>();
  const enrichmentBatches = new Map<string, CatalogEnrichmentBatchRecord>();
  const enrichmentPreparationLocks = new Set<string>();
  const enrichmentReviews = new Map<string, CatalogEnrichmentReviewRecord>();
  const canonicalVariants = new Map<string, CanonicalVariantRecord>();
  const operatorImageAssets = new Map<string, OperatorProductImageAsset>();
  const operatorImageAcceptances = new Map<string, OperatorProductImageAcceptanceReceipt>();
  const canonicalProvenance = new Map<string, Readonly<{
    storeId: string;
    outletId: string;
    source: "operator_confirmed_catalog_publication";
    sourceProductIdentity: string;
    openFoodFacts?: Extract<CanonicalCatalogDecision, { type: "verify" }>["provenance"]["openFoodFacts"];
  }>>();
  const nextCanonicalState = (
    storeId: string,
    outletId: string,
    canonicalDecisions: readonly CanonicalCatalogDecision[],
  ) => {
    const nextCanonicalVariants = new Map(canonicalVariants);
    const nextCanonicalProvenance = new Map(canonicalProvenance);
    for (const decision of orderedCanonicalDecisions(canonicalDecisions)) {
      if (decision.type === "verify") {
        if (nextCanonicalVariants.has(decision.canonicalVariant.gtin)) {
          throw new Error("canonical GTIN changed while publishing; retry against the winning canonical record");
        }
        nextCanonicalVariants.set(decision.canonicalVariant.gtin, structuredClone(decision.canonicalVariant));
        nextCanonicalProvenance.set(decision.canonicalVariant.gtin, {
          storeId,
          outletId,
          ...decision.provenance,
        });
        continue;
      }
      const current = nextCanonicalVariants.get(decision.gtin);
      if (
        !current ||
        current.canonicalVariantId !== decision.canonicalVariantId ||
        current.verificationState !== "Verified"
      ) {
        throw new Error("canonical GTIN trust changed while publishing; retry before automatic reuse");
      }
      if (decision.type === "enrich_image") {
        if (current.product.images.length > 0) {
          if (current.product.images.length === 1 && current.product.images[0] === decision.imageUrl) continue;
          throw new Error("canonical GTIN image changed while publishing; retry against the winning canonical record");
        }
        nextCanonicalVariants.set(decision.gtin, {
          ...current,
          product: { ...current.product, images: [decision.imageUrl] },
        });
        const currentProvenance = nextCanonicalProvenance.get(decision.gtin);
        if (currentProvenance) {
          nextCanonicalProvenance.set(decision.gtin, {
            ...currentProvenance,
            openFoodFacts: {
              ...(currentProvenance.openFoodFacts ?? {}),
              image: { ...decision.provenance, url: decision.imageUrl },
            },
          });
        }
        continue;
      }
      if (decision.type === "quarantine") {
        nextCanonicalVariants.set(decision.gtin, { ...current, verificationState: "Quarantined" });
      }
    }
    return { nextCanonicalVariants, nextCanonicalProvenance };
  };
  const commitCanonicalState = (next: ReturnType<typeof nextCanonicalState>) => {
    canonicalVariants.clear();
    for (const [gtin, canonicalVariant] of next.nextCanonicalVariants) {
      canonicalVariants.set(gtin, canonicalVariant);
    }
    canonicalProvenance.clear();
    for (const [gtin, provenance] of next.nextCanonicalProvenance) {
      canonicalProvenance.set(gtin, provenance);
    }
  };
  return {
    async readScope(storeId, outletId) {
      const record = scopes.get(scopeKey(storeId, outletId));
      return record ? cloneRecord(record) : null;
    },
    async readLatestAppliedCatalogImportId(storeId, outletId) {
      const prefix = scopeKey(storeId, outletId);
      for (const [key, record] of [...importHistory.entries()].reverse()) {
        if (key.startsWith(prefix) && record.state === "applied") return record.importId;
      }
      return null;
    },
    async readProduct(storeId, outletId, productId) {
      const record = scopes.get(scopeKey(storeId, outletId));
      if (!record) return { scopeExists: false, product: null };
      const product = record.products.find((candidate) => candidate.id === productId);
      return {
        scopeExists: true,
        product: product ? structuredClone(product) : null,
      };
    },
    async readMappingProposal(proposalId) {
      const record = mappingProposals.get(proposalId);
      return record ? structuredClone(record) : null;
    },
    async readMappingProposalByParseCoordinates(storeId, outletId, parseRunId, parseRunVersion) {
      for (const record of mappingProposals.values()) {
        if (
          record.storeId === storeId &&
          record.outletId === outletId &&
          record.parseRunId === parseRunId &&
          record.parseRunVersion === parseRunVersion
        ) return structuredClone(record);
      }
      return null;
    },
    async saveMappingProposal(record) {
      if (mappingProposals.has(record.proposalId)) throw new Error("mapping proposal already exists");
      if (record.parseRunId !== null && record.parseRunVersion !== null) {
        for (const current of mappingProposals.values()) {
          if (
            current.storeId === record.storeId &&
            current.outletId === record.outletId &&
            current.parseRunId === record.parseRunId &&
            current.parseRunVersion === record.parseRunVersion
          ) throw new Error("mapping proposal already exists for parse coordinates");
        }
      }
      mappingProposals.set(record.proposalId, structuredClone(record));
    },
    async readMappingProfile(mappingProfileId) {
      const record = mappingProfiles.get(mappingProfileId);
      return record ? structuredClone(record) : null;
    },
    async readMappingProfileByProposal(storeId, outletId, proposalId) {
      for (const record of mappingProfiles.values()) {
        if (record.storeId === storeId && record.outletId === outletId && record.proposalId === proposalId) {
          return structuredClone(record);
        }
      }
      return null;
    },
    async readMappingProfiles(storeId, outletId) {
      return [...mappingProfiles.values()]
        .filter((record) => record.storeId === storeId && record.outletId === outletId)
        .map((record) => structuredClone(record));
    },
    async saveMappingProfile(record) {
      if (mappingProfiles.has(record.mappingProfileId)) throw new Error("mapping profile already exists");
      for (const current of mappingProfiles.values()) {
        if (current.storeId === record.storeId && current.outletId === record.outletId && current.proposalId === record.proposalId) {
          throw new Error("mapping proposal already confirmed");
        }
      }
      mappingProfiles.set(record.mappingProfileId, structuredClone(record));
    },
    async readOwnerImportSession(storeId, outletId, parseRunId, parseRunVersion) {
      const record = ownerImportSessions.get(ownerSessionKey(storeId, outletId, parseRunId, parseRunVersion));
      return record ? structuredClone(record) : null;
    },
    async updateOwnerImportSession(patch) {
      const key = ownerSessionKey(patch.storeId, patch.outletId, patch.parseRunId, patch.parseRunVersion);
      const current = ownerImportSessions.get(key) ?? {
        storeId: patch.storeId,
        outletId: patch.outletId,
        parseRunId: patch.parseRunId,
        parseRunVersion: patch.parseRunVersion,
        mappingDraft: null,
        mappingProposalId: null,
        mappingProfileId: null,
        enrichmentProposalId: null,
        enrichmentReviewId: null,
      };
      const next: CatalogOwnerImportSessionRecord = {
        ...current,
        ...(hasOwn(patch, "mappingDraft") ? { mappingDraft: patch.mappingDraft ?? null } : {}),
        ...(hasOwn(patch, "mappingProposalId") ? { mappingProposalId: patch.mappingProposalId ?? null } : {}),
        ...(hasOwn(patch, "mappingProfileId") ? { mappingProfileId: patch.mappingProfileId ?? null } : {}),
        ...(hasOwn(patch, "enrichmentProposalId") ? { enrichmentProposalId: patch.enrichmentProposalId ?? null } : {}),
        ...(hasOwn(patch, "enrichmentReviewId") ? { enrichmentReviewId: patch.enrichmentReviewId ?? null } : {}),
      };
      ownerImportSessions.set(key, structuredClone(next));
      return structuredClone(next);
    },
    async readEnrichmentProposal(proposalId) {
      const record = enrichmentProposals.get(proposalId);
      return record ? structuredClone(record) : null;
    },
    async readEnrichmentProposalByCoordinates(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion) {
      for (const record of enrichmentProposals.values()) {
        if (
          record.storeId === storeId &&
          record.outletId === outletId &&
          record.mappingProfileId === mappingProfileId &&
          record.parseRunId === parseRunId &&
          record.parseRunVersion === parseRunVersion
        ) return structuredClone(record);
      }
      return null;
    },
    async saveEnrichmentProposal(record) {
      const current = enrichmentProposals.get(record.proposalId);
      if (current) throw new Error("enrichment proposal already exists");
      for (const candidate of enrichmentProposals.values()) {
        if (candidate.proposalId !== record.proposalId && sameEnrichmentCoordinates(candidate, record)) {
          throw new Error("enrichment proposal already exists for parse coordinates");
        }
      }
      enrichmentProposals.set(record.proposalId, structuredClone(record));
    },
    async compareAndSetEnrichmentProposal(record, expectedProposal) {
      const current = enrichmentProposals.get(record.proposalId);
      if (!current || !sameEnrichmentCoordinates(current, record)) return false;
      if (JSON.stringify(current.proposal) !== JSON.stringify(expectedProposal)) return false;
      enrichmentProposals.set(record.proposalId, structuredClone(record));
      const sessionKey = ownerSessionKey(record.storeId, record.outletId, record.parseRunId, record.parseRunVersion);
      const session = ownerImportSessions.get(sessionKey);
      if (session?.enrichmentProposalId === record.proposalId && session.enrichmentReviewId !== null) {
        ownerImportSessions.set(sessionKey, { ...structuredClone(session), enrichmentReviewId: null });
      }
      return true;
    },
    async readEnrichmentBatches(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion) {
      return [...enrichmentBatches.values()]
        .filter((record) =>
          record.storeId === storeId &&
          record.outletId === outletId &&
          record.mappingProfileId === mappingProfileId &&
          record.parseRunId === parseRunId &&
          record.parseRunVersion === parseRunVersion)
        .sort((left, right) => left.batchIndex - right.batchIndex)
        .map((record) => structuredClone(record));
    },
    async tryWithEnrichmentPreparationLock(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion, work) {
      const key = enrichmentPreparationLockKey(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion);
      if (enrichmentPreparationLocks.has(key)) return { acquired: false };
      enrichmentPreparationLocks.add(key);
      try {
        return { acquired: true, value: await work() };
      } finally {
        enrichmentPreparationLocks.delete(key);
      }
    },
    async saveEnrichmentBatch(record) {
      const coordinateKey = `${scopeKey(record.storeId, record.outletId)}:${record.mappingProfileId}:${record.parseRunId}:${record.parseRunVersion}:${record.batchIndex}`;
      const current = enrichmentBatches.get(coordinateKey);
      if (current) {
        if (
          current.totalProducts !== record.totalProducts ||
          current.totalBatches !== record.totalBatches ||
          JSON.stringify(current.expectedProducts) !== JSON.stringify(record.expectedProducts)
        ) {
          throw new Error("enrichment batch products changed for parse coordinates");
        }
        if (current.state === "completed") return structuredClone(current);
        const next = structuredClone({ ...record, batchId: current.batchId, attemptCount: current.attemptCount + 1 });
        enrichmentBatches.set(coordinateKey, next);
        return structuredClone(next);
      }
      const next = structuredClone({ ...record, attemptCount: Math.max(1, record.attemptCount) });
      enrichmentBatches.set(coordinateKey, next);
      return structuredClone(next);
    },
    async readEnrichmentReview(enrichmentReviewId) {
      const record = enrichmentReviews.get(enrichmentReviewId);
      return record ? structuredClone(record) : null;
    },
    async readEnrichmentReviewByProposal(storeId, outletId, proposalId, proposalRevision) {
      for (const record of enrichmentReviews.values()) {
        if (
          record.storeId === storeId &&
          record.outletId === outletId &&
          record.proposalId === proposalId &&
          record.proposalRevision === proposalRevision
        ) {
          return structuredClone(record);
        }
      }
      return null;
    },
    async saveEnrichmentReview(record) {
      if (enrichmentReviews.has(record.enrichmentReviewId)) throw new Error("enrichment review already exists");
      for (const current of enrichmentReviews.values()) {
        if (
          current.storeId === record.storeId &&
          current.outletId === record.outletId &&
          current.proposalId === record.proposalId &&
          current.proposalRevision === record.proposalRevision
        ) {
          throw new Error("enrichment proposal revision already accepted");
        }
      }
      enrichmentReviews.set(record.enrichmentReviewId, structuredClone(record));
    },
    async attachEnrichmentReviewToOwnerImportSession(record, expectedProposal) {
      const proposal = enrichmentProposals.get(record.proposalId);
      if (!proposal || !sameEnrichmentCoordinates(proposal, record)) return false;
      if (JSON.stringify(proposal.proposal) !== JSON.stringify(expectedProposal)) return false;
      const key = ownerSessionKey(record.storeId, record.outletId, record.parseRunId, record.parseRunVersion);
      const current = ownerImportSessions.get(key) ?? {
        storeId: record.storeId,
        outletId: record.outletId,
        parseRunId: record.parseRunId,
        parseRunVersion: record.parseRunVersion,
        mappingDraft: null,
        mappingProposalId: null,
        mappingProfileId: null,
        enrichmentProposalId: null,
        enrichmentReviewId: null,
      };
      ownerImportSessions.set(key, {
        ...structuredClone(current),
        mappingProfileId: record.mappingProfileId,
        enrichmentProposalId: record.proposalId,
        enrichmentReviewId: record.enrichmentReviewId,
      });
      return true;
    },
    async readCanonicalVariants(gtins) {
      const result = new Map<string, CanonicalVariantRecord>();
      for (const gtin of new Set(gtins)) {
        const record = canonicalVariants.get(gtin);
        if (record) result.set(gtin, structuredClone(record));
      }
      return result;
    },
    async acceptOperatorProductImage(storeId, outletId, input) {
      const key = scopeKey(storeId, outletId);
      const acceptanceKey = `${key}:${input.proposalId}`;
      const existingAcceptance = operatorImageAcceptances.get(acceptanceKey);
      if (existingAcceptance) {
        return { state: "already_accepted", receipt: structuredClone(existingAcceptance) };
      }
      const current = scopes.get(key);
      if (!current) return { state: "not_found" };
      if (current.publicationKey !== input.expectedPublicationKey) return { state: "catalog_changed" };
      const productIndex = current.products.findIndex((product) => product.id === input.productId);
      const product = current.products[productIndex];
      if (!product) return { state: "not_found" };
      if (product.images.length > 0) {
        return { state: "higher_precedence_image", product: structuredClone(product) };
      }
      const acceptedProduct: CatalogProductRecord = {
        ...product,
        images: [input.processedRef],
        imageProvenance: structuredClone(input.provenance),
      };
      const nextProducts = [...current.products];
      nextProducts[productIndex] = acceptedProduct;
      scopes.set(key, cloneRecord({
        ...current,
        publicationKey: operatorImageMutationKey(input.asset.processed.sha256),
        products: nextProducts,
      }));
      operatorImageAssets.set(`${key}:${input.productId}`, structuredClone(input.asset));
      const receipt: OperatorProductImageAcceptanceReceipt = {
        proposalId: input.proposalId,
        productId: input.productId,
        listingId: input.asset.listingId,
        processedRef: input.processedRef,
        provenance: structuredClone(input.provenance),
      };
      operatorImageAcceptances.set(acceptanceKey, receipt);
      return {
        state: "accepted",
        product: structuredClone(acceptedProduct),
        receipt: structuredClone(receipt),
      };
    },
    async readOperatorProductImageAcceptance(storeId, outletId, proposalId) {
      const receipt = operatorImageAcceptances.get(`${scopeKey(storeId, outletId)}:${proposalId}`);
      return receipt ? structuredClone(receipt) : null;
    },
    async readPublicProductImage(processedSha256) {
      for (const asset of operatorImageAssets.values()) {
        if (asset.processed.sha256 !== processedSha256) continue;
        return {
          bytes: new Uint8Array(asset.processed.bytes),
          contentType: asset.processed.contentType,
        };
      }
      return null;
    },
    async readOperatorProductImageOriginal(storeId, outletId, productId) {
      const asset = operatorImageAssets.get(`${scopeKey(storeId, outletId)}:${productId}`);
      if (!asset) return null;
      return {
        bytes: new Uint8Array(asset.original.bytes),
        contentType: asset.original.contentType,
        filename: asset.original.filename,
        sha256: asset.original.sha256,
      };
    },
    async publishFirstScope(storeId, outletId, record, canonicalDecisions = [], enrichmentGuard) {
      const key = scopeKey(storeId, outletId);
      const existing = scopes.get(key);
      if (existing) return { created: false, record: cloneRecord(existing) };
      const previousImport = importHistory.get(historyKey(storeId, outletId, record.publicationKey));
      if (previousImport?.state === "applied") throw new CatalogImportReplayConflictError();
      if (enrichmentGuard) {
        const review = enrichmentReviews.get(enrichmentGuard.enrichmentReviewId);
        const proposal = enrichmentProposals.get(enrichmentGuard.proposalId);
        if (
          !review ||
          !proposal ||
          review.storeId !== storeId ||
          review.outletId !== outletId ||
          review.proposalId !== enrichmentGuard.proposalId ||
          review.proposalRevision !== enrichmentGuard.proposalRevision ||
          proposal.storeId !== storeId ||
          proposal.outletId !== outletId ||
          enrichmentProposalReviewRevision(proposal.proposal) !== enrichmentGuard.proposalRevision
        ) throw new CatalogEnrichmentReviewChangedError();
      }

      const stored = cloneRecord(record);
      const next = nextCanonicalState(storeId, outletId, canonicalDecisions);
      commitCanonicalState(next);
      scopes.set(key, stored);
      const importHistoryKey = historyKey(storeId, outletId, record.publicationKey);
      importHistory.delete(importHistoryKey);
      importHistory.set(importHistoryKey, {
        importId: record.publicationKey,
        before: null,
        after: cloneRecord(stored),
        state: "applied",
      });
      return { created: true, record: cloneRecord(stored) };
    },
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record, canonicalDecisions = [], enrichmentGuard) {
      const key = scopeKey(storeId, outletId);
      const current = scopes.get(key);
      if (!current) throw new Error("catalog scope does not exist");
      if (current.publicationKey !== expectedPublicationKey) {
        return { replaced: false, record: cloneRecord(current) };
      }
      const previousImport = importHistory.get(historyKey(storeId, outletId, record.publicationKey));
      if (previousImport?.state === "applied") throw new CatalogImportReplayConflictError();
      if (enrichmentGuard) {
        const review = enrichmentReviews.get(enrichmentGuard.enrichmentReviewId);
        const proposal = enrichmentProposals.get(enrichmentGuard.proposalId);
        if (
          !review ||
          !proposal ||
          review.storeId !== storeId ||
          review.outletId !== outletId ||
          review.proposalId !== enrichmentGuard.proposalId ||
          review.proposalRevision !== enrichmentGuard.proposalRevision ||
          proposal.storeId !== storeId ||
          proposal.outletId !== outletId ||
          enrichmentProposalReviewRevision(proposal.proposal) !== enrichmentGuard.proposalRevision
        ) throw new CatalogEnrichmentReviewChangedError();
      }
      const before = cloneRecord(current);
      const next = nextCanonicalState(storeId, outletId, canonicalDecisions);
      const stored = cloneRecord(preserveOperatorImages(current, record));
      commitCanonicalState(next);
      scopes.set(key, stored);
      const importHistoryKey = historyKey(storeId, outletId, record.publicationKey);
      importHistory.delete(importHistoryKey);
      importHistory.set(importHistoryKey, {
        importId: record.publicationKey,
        before,
        after: cloneRecord(stored),
        state: "applied",
      });
      return { replaced: true, record: cloneRecord(stored) };
    },
    async rollbackImport(storeId, outletId, importId) {
      const historyId = historyKey(storeId, outletId, importId);
      const history = importHistory.get(historyId);
      if (!history) return { state: "not_found", importId, record: null };
      if (history.state === "rolled_back") {
        return {
          state: "already_rolled_back",
          importId,
          record: cloneNullableRecord(history.before),
        };
      }
      const key = scopeKey(storeId, outletId);
      const current = scopes.get(key);
      if (!current || current.publicationKey !== history.after.publicationKey) {
        return { state: "conflict", importId, record: current ? cloneRecord(current) : null };
      }
      if (history.before) scopes.set(key, cloneRecord(history.before));
      else scopes.delete(key);
      importHistory.set(historyId, { ...history, state: "rolled_back" });
      return {
        state: "rolled_back",
        importId,
        record: cloneNullableRecord(history.before),
      };
    },
    async close() {},
  };
}

type SqlClient = ReturnType<typeof postgres>;
type SqlQueryClient = SqlClient | postgres.TransactionSql;

type PublicationRow = Readonly<{
  publication_key: string;
  result_json: CatalogPublicationResultRecord;
  source_parse_run_id: string | null;
  source_snapshot_created_at: string | null;
}>;

type ProductRow = Readonly<{
  product_id: string;
  presentation_json: Omit<CatalogProductRecord, "variants">;
}>;

type ListingRow = Readonly<{
  product_id: string;
  listing_json: CatalogVariantRecord;
}>;

type ProductLookupRow = Readonly<{
  product_id: string | null;
  presentation_json: Omit<CatalogProductRecord, "variants"> | null;
  listing_json: CatalogVariantRecord | null;
}>;

type CanonicalVariantRow = Readonly<{
  canonical_variant_id: string;
  normalized_gtin: string;
  verification_state: CatalogVerificationState;
  public_product_json: CanonicalProductPresentation;
  public_variant_json: CanonicalVariantRecord["variant"];
}>;

type CatalogImportHistoryRow = Readonly<{
  import_id: string;
  state: "applied" | "rolled_back";
  before_scope_json: CatalogScopeRecord | null;
  after_scope_json: CatalogScopeRecord;
}>;

type OperatorProductImageAssetRow = Readonly<{
  original_sha256: string;
  original_filename: string;
  original_content_type: ProductImageContentType;
  original_bytes: Buffer;
  processed_sha256: string;
  processed_content_type: ProductImageContentType;
  processed_bytes: Buffer;
}>;

type OperatorProductImageAcceptanceRow = Readonly<{
  receipt_json: OperatorProductImageAcceptanceReceipt;
}>;

type OwnerImportSessionRow = Readonly<{
  store_id: string;
  outlet_id: string;
  parse_run_id: string;
  parse_run_version: number;
  mapping_draft_json: unknown | null;
  mapping_proposal_id: string | null;
  mapping_profile_id: string | null;
  enrichment_proposal_id: string | null;
  enrichment_review_id: string | null;
}>;

type EnrichmentReviewRow = Readonly<{
  enrichment_review_id: string;
  proposal_id: string;
  proposal_revision: number;
  store_id: string;
  outlet_id: string;
  mapping_profile_id: string;
  parse_run_id: string;
  parse_run_version: number;
  review_json: unknown;
}>;

type EnrichmentBatchRow = Readonly<{
  batch_id: string;
  store_id: string;
  outlet_id: string;
  mapping_profile_id: string;
  parse_run_id: string;
  parse_run_version: number;
  batch_index: number;
  total_products: number;
  total_batches: number;
  expected_products_json: CatalogEnrichmentBatchRecord["expectedProducts"];
  state: CatalogEnrichmentBatchRecord["state"];
  result_json: unknown | null;
  error_code: string | null;
  attempt_count: number;
}>;

function canonicalVariantFromRow(row: CanonicalVariantRow): CanonicalVariantRecord {
  return {
    canonicalVariantId: row.canonical_variant_id,
    gtin: row.normalized_gtin,
    verificationState: row.verification_state,
    product: row.public_product_json,
    variant: row.public_variant_json,
  };
}

function ownerImportSessionFromRow(row: OwnerImportSessionRow): CatalogOwnerImportSessionRecord {
  return {
    storeId: row.store_id,
    outletId: row.outlet_id,
    parseRunId: row.parse_run_id,
    parseRunVersion: row.parse_run_version,
    mappingDraft: row.mapping_draft_json,
    mappingProposalId: row.mapping_proposal_id,
    mappingProfileId: row.mapping_profile_id,
    enrichmentProposalId: row.enrichment_proposal_id,
    enrichmentReviewId: row.enrichment_review_id,
  };
}

function enrichmentReviewFromRow(row: EnrichmentReviewRow): CatalogEnrichmentReviewRecord {
  return {
    enrichmentReviewId: row.enrichment_review_id,
    proposalId: row.proposal_id,
    proposalRevision: row.proposal_revision,
    storeId: row.store_id,
    outletId: row.outlet_id,
    mappingProfileId: row.mapping_profile_id,
    parseRunId: row.parse_run_id,
    parseRunVersion: row.parse_run_version,
    review: row.review_json,
  };
}

function enrichmentBatchFromRow(row: EnrichmentBatchRow): CatalogEnrichmentBatchRecord {
  return {
    batchId: row.batch_id,
    storeId: row.store_id,
    outletId: row.outlet_id,
    mappingProfileId: row.mapping_profile_id,
    parseRunId: row.parse_run_id,
    parseRunVersion: row.parse_run_version,
    batchIndex: row.batch_index,
    totalProducts: row.total_products,
    totalBatches: row.total_batches,
    expectedProducts: row.expected_products_json,
    state: row.state,
    result: row.result_json,
    errorCode: row.error_code,
    attemptCount: row.attempt_count,
  };
}

function jsonValue(value: unknown): any {
  return JSON.parse(JSON.stringify(value));
}

export function createPostgresCatalogState(
  connectionString = process.env.ZAPNA_V5_DATABASE_URL ?? process.env.DATABASE_URL,
): CatalogState {
  let sql: SqlClient | null = null;
  let lockSql: SqlClient | null = null;
  let schemaReady: Promise<void> | null = null;

  const client = (): SqlClient => {
    if (!connectionString?.trim()) {
      throw new Error("ZAPNA_V5_DATABASE_URL or DATABASE_URL is required for durable v5 catalog persistence");
    }
    sql ??= postgres(connectionString, { max: 5 });
    return sql;
  };

  const lockClient = (): SqlClient => {
    if (!connectionString?.trim()) {
      throw new Error("ZAPNA_V5_DATABASE_URL or DATABASE_URL is required for durable v5 catalog persistence");
    }
    // Preparation locks can span provider calls. Keep them off the catalog query
    // pool so several distinct imports cannot reserve every query connection and
    // then deadlock while their protected work re-enters catalog persistence.
    lockSql ??= postgres(connectionString, { max: 5 });
    return lockSql;
  };

  const ensureSchema = async (): Promise<SqlClient> => {
    const db = client();
    schemaReady ??= db.begin(async (tx) => {
      // CREATE TABLE IF NOT EXISTS can still race in Postgres system catalogs across sessions.
      await tx`SELECT pg_advisory_xact_lock(90421, 5002)`;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_categories (
          category_id text PRIMARY KEY,
          display_name text NOT NULL,
          parent_category_id text,
          sort_order integer NOT NULL
        )
      `;
      for (const category of PHASE1_TAXONOMY) {
        await tx`
          INSERT INTO zapna_v5_catalog_categories (
            category_id,
            display_name,
            parent_category_id,
            sort_order
          ) VALUES (
            ${category.categoryId},
            ${category.displayName},
            ${category.parentCategoryId ?? null},
            ${category.sortOrder}
          )
          ON CONFLICT (category_id) DO UPDATE SET
            display_name = EXCLUDED.display_name,
            parent_category_id = EXCLUDED.parent_category_id,
            sort_order = EXCLUDED.sort_order
        `;
      }
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_mapping_profiles (
          mapping_profile_id text PRIMARY KEY,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          proposal_id text NOT NULL,
          profile_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          UNIQUE (store_id, outlet_id, proposal_id)
        )
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_mapping_profiles_scope_lookup
        ON zapna_v5_mapping_profiles (store_id, outlet_id, created_at DESC, mapping_profile_id)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_mapping_proposals (
          proposal_id text PRIMARY KEY,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          parse_run_id text,
          parse_run_version integer,
          proposal_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          CHECK (
            (parse_run_id IS NULL AND parse_run_version IS NULL)
            OR (parse_run_id IS NOT NULL AND parse_run_version IS NOT NULL AND parse_run_version > 0)
          )
        )
      `;
      await tx`
        CREATE UNIQUE INDEX IF NOT EXISTS zapna_v5_mapping_proposals_parse_coordinates
        ON zapna_v5_mapping_proposals (store_id, outlet_id, parse_run_id, parse_run_version)
        WHERE parse_run_id IS NOT NULL AND parse_run_version IS NOT NULL
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_owner_import_sessions (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          parse_run_id text NOT NULL,
          parse_run_version integer NOT NULL CHECK (parse_run_version > 0),
          mapping_draft_json jsonb,
          mapping_proposal_id text,
          mapping_profile_id text,
          enrichment_proposal_id text,
          enrichment_review_id text,
          updated_at timestamptz NOT NULL DEFAULT now(),
          PRIMARY KEY (store_id, outlet_id, parse_run_id, parse_run_version)
        )
      `;
      await tx`
        ALTER TABLE zapna_v5_owner_import_sessions
        ADD COLUMN IF NOT EXISTS mapping_draft_json jsonb
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_enrichment_proposals (
          proposal_id text PRIMARY KEY,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          mapping_profile_id text NOT NULL,
          parse_run_id text NOT NULL,
          parse_run_version integer NOT NULL CHECK (parse_run_version > 0),
          proposal_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          updated_at timestamptz NOT NULL DEFAULT now()
        )
      `;
      await tx`
        CREATE UNIQUE INDEX IF NOT EXISTS zapna_v5_enrichment_proposals_parse_coordinates
        ON zapna_v5_enrichment_proposals (store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_enrichment_batches (
          batch_id text PRIMARY KEY,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          mapping_profile_id text NOT NULL,
          parse_run_id text NOT NULL,
          parse_run_version integer NOT NULL CHECK (parse_run_version > 0),
          batch_index integer NOT NULL CHECK (batch_index >= 0),
          total_products integer NOT NULL CHECK (total_products > 0),
          total_batches integer NOT NULL CHECK (total_batches > 0),
          expected_products_json jsonb NOT NULL,
          state text NOT NULL CHECK (state IN ('completed', 'failed')),
          result_json jsonb,
          error_code text,
          attempt_count integer NOT NULL CHECK (attempt_count > 0),
          created_at timestamptz NOT NULL DEFAULT now(),
          updated_at timestamptz NOT NULL DEFAULT now(),
          UNIQUE (store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, batch_index)
        )
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_enrichment_batches_progress_lookup
        ON zapna_v5_enrichment_batches (store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, batch_index)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_enrichment_reviews (
          enrichment_review_id text PRIMARY KEY,
          proposal_id text NOT NULL,
          proposal_revision integer NOT NULL,
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          mapping_profile_id text NOT NULL,
          parse_run_id text NOT NULL,
          parse_run_version integer NOT NULL CHECK (parse_run_version > 0),
          review_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now()
        )
      `;
      await tx`
        ALTER TABLE zapna_v5_enrichment_reviews
        ADD COLUMN IF NOT EXISTS proposal_revision integer
      `;
      await tx`
        UPDATE zapna_v5_enrichment_reviews
        SET proposal_revision = 0
        WHERE proposal_revision IS NULL
      `;
      await tx`
        ALTER TABLE zapna_v5_enrichment_reviews
        ALTER COLUMN proposal_revision SET NOT NULL
      `;
      await tx`
        ALTER TABLE zapna_v5_enrichment_reviews
        DROP CONSTRAINT IF EXISTS zapna_v5_enrichment_reviews_store_id_outlet_id_proposal_id_key
      `;
      await tx`
        CREATE UNIQUE INDEX IF NOT EXISTS zapna_v5_enrichment_reviews_proposal_revision
        ON zapna_v5_enrichment_reviews (store_id, outlet_id, proposal_id, proposal_revision)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_canonical_variants (
          normalized_gtin text PRIMARY KEY,
          canonical_variant_id text NOT NULL UNIQUE,
          verification_state text NOT NULL
            CHECK (verification_state IN ('Candidate', 'Verified', 'Quarantined')),
          public_product_json jsonb NOT NULL,
          public_variant_json jsonb NOT NULL,
          private_provenance_json jsonb NOT NULL
        )
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_publications (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          publication_key text NOT NULL,
          result_json jsonb NOT NULL,
          source_parse_run_id text,
          source_snapshot_created_at text,
          created_at timestamptz NOT NULL DEFAULT now(),
          PRIMARY KEY (store_id, outlet_id)
        )
      `;
      await tx`ALTER TABLE zapna_v5_catalog_publications ADD COLUMN IF NOT EXISTS source_parse_run_id text`;
      await tx`ALTER TABLE zapna_v5_catalog_publications ADD COLUMN IF NOT EXISTS source_snapshot_created_at text`;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_products (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          product_id text NOT NULL,
          sort_index integer NOT NULL,
          presentation_json jsonb NOT NULL,
          PRIMARY KEY (store_id, outlet_id, product_id),
          FOREIGN KEY (store_id, outlet_id)
            REFERENCES zapna_v5_catalog_publications (store_id, outlet_id)
            ON DELETE RESTRICT
        )
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_store_listings (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          listing_id text NOT NULL,
          product_id text NOT NULL,
          sort_index integer NOT NULL,
          source_product_identity text NOT NULL,
          listing_json jsonb NOT NULL,
          PRIMARY KEY (store_id, outlet_id, listing_id),
          UNIQUE (store_id, outlet_id, source_product_identity),
          FOREIGN KEY (store_id, outlet_id, product_id)
            REFERENCES zapna_v5_catalog_products (store_id, outlet_id, product_id)
            ON DELETE RESTRICT
        )
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_store_listings_product_lookup
        ON zapna_v5_store_listings (store_id, outlet_id, product_id, sort_index, listing_id)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_operator_product_images (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          product_id text NOT NULL,
          listing_id text NOT NULL,
          original_sha256 text NOT NULL,
          original_filename text NOT NULL,
          original_content_type text NOT NULL,
          original_bytes bytea NOT NULL,
          processed_sha256 text NOT NULL,
          processed_content_type text NOT NULL,
          processed_bytes bytea NOT NULL,
          policy_version text NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          PRIMARY KEY (store_id, outlet_id, product_id)
        )
      `;
      await tx`
        CREATE INDEX IF NOT EXISTS zapna_v5_operator_product_images_processed_sha256
        ON zapna_v5_operator_product_images (processed_sha256)
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_operator_product_image_acceptances (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          proposal_id text NOT NULL,
          receipt_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          PRIMARY KEY (store_id, outlet_id, proposal_id)
        )
      `;
      await tx`
        CREATE TABLE IF NOT EXISTS zapna_v5_catalog_import_history (
          store_id text NOT NULL,
          outlet_id text NOT NULL,
          import_id text NOT NULL,
          state text NOT NULL CHECK (state IN ('applied', 'rolled_back')),
          before_scope_json jsonb,
          after_scope_json jsonb NOT NULL,
          created_at timestamptz NOT NULL DEFAULT now(),
          rolled_back_at timestamptz,
          PRIMARY KEY (store_id, outlet_id, import_id)
        )
      `;
    });
    await schemaReady;
    return db;
  };

  const readScopeWith = async (
    db: SqlQueryClient,
    storeId: string,
    outletId: string,
  ): Promise<CatalogScopeRecord | null> => {
    const publications = await db<PublicationRow[]>`
      SELECT publication_key, result_json, source_parse_run_id, source_snapshot_created_at
      FROM zapna_v5_catalog_publications
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      LIMIT 1
    `;
    const publication = publications[0];
    if (!publication) return null;

    const productRows = await db<ProductRow[]>`
      SELECT product_id, presentation_json
      FROM zapna_v5_catalog_products
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      ORDER BY sort_index ASC, product_id ASC
    `;
    const listingRows = await db<ListingRow[]>`
      SELECT product_id, listing_json
      FROM zapna_v5_store_listings
      WHERE store_id = ${storeId} AND outlet_id = ${outletId}
      ORDER BY sort_index ASC, listing_id ASC
    `;

    const listingsByProduct = new Map<string, CatalogVariantRecord[]>();
    for (const row of listingRows) {
      const listings = listingsByProduct.get(row.product_id) ?? [];
      listings.push(row.listing_json);
      listingsByProduct.set(row.product_id, listings);
    }

    return {
      publicationKey: publication.publication_key,
      result: publication.result_json,
      ...(publication.source_parse_run_id && publication.source_snapshot_created_at
        ? { sourceSnapshot: { parseRunId: publication.source_parse_run_id, createdAt: publication.source_snapshot_created_at } }
        : {}),
      products: productRows.map((row) => ({
        ...row.presentation_json,
        variants: listingsByProduct.get(row.product_id) ?? [],
      })),
    };
  };

  return {
    async readScope(storeId, outletId) {
      const db = await ensureSchema();
      return db.begin("read only isolation level repeatable read", (tx) =>
        readScopeWith(tx, storeId, outletId));
    },
    async readLatestAppliedCatalogImportId(storeId, outletId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{ import_id: string }>[]>`
        SELECT import_id
        FROM zapna_v5_catalog_import_history
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND state = 'applied'
        ORDER BY created_at DESC, import_id DESC
        LIMIT 1
      `;
      return rows[0]?.import_id ?? null;
    },
    async readProduct(storeId, outletId, productId) {
      const db = await ensureSchema();
      const rows = await db<ProductLookupRow[]>`
        SELECT
          product.product_id,
          product.presentation_json,
          listing.listing_json
        FROM zapna_v5_catalog_publications AS publication
        LEFT JOIN zapna_v5_catalog_products AS product
          ON product.store_id = publication.store_id
          AND product.outlet_id = publication.outlet_id
          AND product.product_id = ${productId}
        LEFT JOIN zapna_v5_store_listings AS listing
          ON listing.store_id = publication.store_id
          AND listing.outlet_id = publication.outlet_id
          AND listing.product_id = product.product_id
        WHERE publication.store_id = ${storeId}
          AND publication.outlet_id = ${outletId}
        ORDER BY listing.sort_index ASC, listing.listing_id ASC
      `;
      const first = rows[0];
      if (!first) return { scopeExists: false, product: null };
      if (!first.product_id || !first.presentation_json) {
        return { scopeExists: true, product: null };
      }
      return {
        scopeExists: true,
        product: {
          ...first.presentation_json,
          variants: rows.flatMap((row) => row.listing_json ? [row.listing_json] : []),
        },
      };
    },
    async readMappingProposal(proposalId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        proposal_id: string;
        store_id: string;
        outlet_id: string;
        parse_run_id: string | null;
        parse_run_version: number | null;
        proposal_json: unknown;
      }>[]>`
        SELECT proposal_id, store_id, outlet_id, parse_run_id, parse_run_version, proposal_json
        FROM zapna_v5_mapping_proposals
        WHERE proposal_id = ${proposalId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        proposalId: row.proposal_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        parseRunId: row.parse_run_id,
        parseRunVersion: row.parse_run_version,
        proposal: row.proposal_json,
      } : null;
    },
    async readMappingProposalByParseCoordinates(storeId, outletId, parseRunId, parseRunVersion) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        proposal_id: string;
        store_id: string;
        outlet_id: string;
        parse_run_id: string | null;
        parse_run_version: number | null;
        proposal_json: unknown;
      }>[]>`
        SELECT proposal_id, store_id, outlet_id, parse_run_id, parse_run_version, proposal_json
        FROM zapna_v5_mapping_proposals
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND parse_run_id = ${parseRunId}
          AND parse_run_version = ${parseRunVersion}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        proposalId: row.proposal_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        parseRunId: row.parse_run_id,
        parseRunVersion: row.parse_run_version,
        proposal: row.proposal_json,
      } : null;
    },
    async saveMappingProposal(record) {
      const db = await ensureSchema();
      await db`
        INSERT INTO zapna_v5_mapping_proposals (
          proposal_id, store_id, outlet_id, parse_run_id, parse_run_version, proposal_json
        ) VALUES (
          ${record.proposalId},
          ${record.storeId},
          ${record.outletId},
          ${record.parseRunId},
          ${record.parseRunVersion},
          ${db.json(record.proposal as never)}
        )
      `;
    },
    async readMappingProfile(mappingProfileId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        mapping_profile_id: string;
        store_id: string;
        outlet_id: string;
        proposal_id: string;
        profile_json: unknown;
      }>[]>`
        SELECT mapping_profile_id, store_id, outlet_id, proposal_id, profile_json
        FROM zapna_v5_mapping_profiles
        WHERE mapping_profile_id = ${mappingProfileId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        mappingProfileId: row.mapping_profile_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        proposalId: row.proposal_id,
        profile: row.profile_json,
      } : null;
    },
    async readMappingProfileByProposal(storeId, outletId, proposalId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        mapping_profile_id: string;
        store_id: string;
        outlet_id: string;
        proposal_id: string;
        profile_json: unknown;
      }>[]>`
        SELECT mapping_profile_id, store_id, outlet_id, proposal_id, profile_json
        FROM zapna_v5_mapping_profiles
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND proposal_id = ${proposalId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        mappingProfileId: row.mapping_profile_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        proposalId: row.proposal_id,
        profile: row.profile_json,
      } : null;
    },
    async readMappingProfiles(storeId, outletId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        mapping_profile_id: string;
        store_id: string;
        outlet_id: string;
        proposal_id: string;
        profile_json: unknown;
      }>[]>`
        SELECT mapping_profile_id, store_id, outlet_id, proposal_id, profile_json
        FROM zapna_v5_mapping_profiles
        WHERE store_id = ${storeId} AND outlet_id = ${outletId}
        ORDER BY created_at DESC, mapping_profile_id ASC
      `;
      return rows.map((row) => ({
        mappingProfileId: row.mapping_profile_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        proposalId: row.proposal_id,
        profile: row.profile_json,
      }));
    },
    async saveMappingProfile(record) {
      const db = await ensureSchema();
      await db`
        INSERT INTO zapna_v5_mapping_profiles (
          mapping_profile_id, store_id, outlet_id, proposal_id, profile_json
        ) VALUES (
          ${record.mappingProfileId},
          ${record.storeId},
          ${record.outletId},
          ${record.proposalId},
          ${db.json(record.profile as never)}
        )
      `;
    },
    async readOwnerImportSession(storeId, outletId, parseRunId, parseRunVersion) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        store_id: string;
        outlet_id: string;
        parse_run_id: string;
        parse_run_version: number;
        mapping_draft_json: unknown | null;
        mapping_proposal_id: string | null;
        mapping_profile_id: string | null;
        enrichment_proposal_id: string | null;
        enrichment_review_id: string | null;
      }>[]>`
        SELECT
          store_id,
          outlet_id,
          parse_run_id,
          parse_run_version,
          mapping_draft_json,
          mapping_proposal_id,
          mapping_profile_id,
          enrichment_proposal_id,
          enrichment_review_id
        FROM zapna_v5_owner_import_sessions
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND parse_run_id = ${parseRunId}
          AND parse_run_version = ${parseRunVersion}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? ownerImportSessionFromRow(row) : null;
    },
    async updateOwnerImportSession(patch) {
      const db = await ensureSchema();
      const mappingDraftProvided = hasOwn(patch, "mappingDraft");
      const mappingProposalProvided = hasOwn(patch, "mappingProposalId");
      const mappingProfileProvided = hasOwn(patch, "mappingProfileId");
      const enrichmentProposalProvided = hasOwn(patch, "enrichmentProposalId");
      const enrichmentReviewProvided = hasOwn(patch, "enrichmentReviewId");
      const rows = await db<Readonly<{
        store_id: string;
        outlet_id: string;
        parse_run_id: string;
        parse_run_version: number;
        mapping_draft_json: unknown | null;
        mapping_proposal_id: string | null;
        mapping_profile_id: string | null;
        enrichment_proposal_id: string | null;
        enrichment_review_id: string | null;
      }>[]>`
        INSERT INTO zapna_v5_owner_import_sessions (
          store_id,
          outlet_id,
          parse_run_id,
          parse_run_version,
          mapping_draft_json,
          mapping_proposal_id,
          mapping_profile_id,
          enrichment_proposal_id,
          enrichment_review_id
        ) VALUES (
          ${patch.storeId},
          ${patch.outletId},
          ${patch.parseRunId},
          ${patch.parseRunVersion},
          ${patch.mappingDraft === undefined || patch.mappingDraft === null ? null : db.json(patch.mappingDraft as never)},
          ${patch.mappingProposalId ?? null},
          ${patch.mappingProfileId ?? null},
          ${patch.enrichmentProposalId ?? null},
          ${patch.enrichmentReviewId ?? null}
        )
        ON CONFLICT (store_id, outlet_id, parse_run_id, parse_run_version)
        DO UPDATE SET
          mapping_draft_json = CASE
            WHEN ${mappingDraftProvided} THEN EXCLUDED.mapping_draft_json
            ELSE zapna_v5_owner_import_sessions.mapping_draft_json
          END,
          mapping_proposal_id = CASE
            WHEN ${mappingProposalProvided} THEN EXCLUDED.mapping_proposal_id
            ELSE zapna_v5_owner_import_sessions.mapping_proposal_id
          END,
          mapping_profile_id = CASE
            WHEN ${mappingProfileProvided} THEN EXCLUDED.mapping_profile_id
            ELSE zapna_v5_owner_import_sessions.mapping_profile_id
          END,
          enrichment_proposal_id = CASE
            WHEN ${enrichmentProposalProvided} THEN EXCLUDED.enrichment_proposal_id
            ELSE zapna_v5_owner_import_sessions.enrichment_proposal_id
          END,
          enrichment_review_id = CASE
            WHEN ${enrichmentReviewProvided} THEN EXCLUDED.enrichment_review_id
            ELSE zapna_v5_owner_import_sessions.enrichment_review_id
          END,
          updated_at = now()
        RETURNING
          store_id,
          outlet_id,
          parse_run_id,
          parse_run_version,
          mapping_draft_json,
          mapping_proposal_id,
          mapping_profile_id,
          enrichment_proposal_id,
          enrichment_review_id
      `;
      const row = rows[0];
      if (!row) throw new Error("owner import session could not be updated");
      return ownerImportSessionFromRow(row);
    },
    async readEnrichmentProposal(proposalId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        proposal_id: string;
        store_id: string;
        outlet_id: string;
        mapping_profile_id: string;
        parse_run_id: string;
        parse_run_version: number;
        proposal_json: unknown;
      }>[]>`
        SELECT proposal_id, store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, proposal_json
        FROM zapna_v5_enrichment_proposals
        WHERE proposal_id = ${proposalId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        proposalId: row.proposal_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        mappingProfileId: row.mapping_profile_id,
        parseRunId: row.parse_run_id,
        parseRunVersion: row.parse_run_version,
        proposal: row.proposal_json,
      } : null;
    },
    async readEnrichmentProposalByCoordinates(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        proposal_id: string;
        store_id: string;
        outlet_id: string;
        mapping_profile_id: string;
        parse_run_id: string;
        parse_run_version: number;
        proposal_json: unknown;
      }>[]>`
        SELECT proposal_id, store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, proposal_json
        FROM zapna_v5_enrichment_proposals
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND mapping_profile_id = ${mappingProfileId}
          AND parse_run_id = ${parseRunId}
          AND parse_run_version = ${parseRunVersion}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        proposalId: row.proposal_id,
        storeId: row.store_id,
        outletId: row.outlet_id,
        mappingProfileId: row.mapping_profile_id,
        parseRunId: row.parse_run_id,
        parseRunVersion: row.parse_run_version,
        proposal: row.proposal_json,
      } : null;
    },
    async saveEnrichmentProposal(record) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{ proposal_id: string }>[]>`
        INSERT INTO zapna_v5_enrichment_proposals (
          proposal_id,
          store_id,
          outlet_id,
          mapping_profile_id,
          parse_run_id,
          parse_run_version,
          proposal_json
        ) VALUES (
          ${record.proposalId},
          ${record.storeId},
          ${record.outletId},
          ${record.mappingProfileId},
          ${record.parseRunId},
          ${record.parseRunVersion},
          ${db.json(record.proposal as never)}
        )
        ON CONFLICT DO NOTHING
        RETURNING proposal_id
      `;
      if (rows.length !== 1) throw new Error("enrichment proposal already exists");
    },
    async compareAndSetEnrichmentProposal(record, expectedProposal) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const rows = await tx<Readonly<{ proposal_id: string }>[]>`
          UPDATE zapna_v5_enrichment_proposals
          SET proposal_json = ${tx.json(record.proposal as never)}, updated_at = now()
          WHERE proposal_id = ${record.proposalId}
            AND store_id = ${record.storeId}
            AND outlet_id = ${record.outletId}
            AND mapping_profile_id = ${record.mappingProfileId}
            AND parse_run_id = ${record.parseRunId}
            AND parse_run_version = ${record.parseRunVersion}
            AND proposal_json = ${tx.json(expectedProposal as never)}
          RETURNING proposal_id
        `;
        if (rows.length !== 1) return false;
        await tx`
          UPDATE zapna_v5_owner_import_sessions
          SET enrichment_review_id = NULL, updated_at = now()
          WHERE store_id = ${record.storeId}
            AND outlet_id = ${record.outletId}
            AND parse_run_id = ${record.parseRunId}
            AND parse_run_version = ${record.parseRunVersion}
            AND enrichment_proposal_id = ${record.proposalId}
        `;
        return true;
      });
    },
    async readEnrichmentBatches(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion) {
      const db = await ensureSchema();
      const rows = await db<EnrichmentBatchRow[]>`
        SELECT
          batch_id,
          store_id,
          outlet_id,
          mapping_profile_id,
          parse_run_id,
          parse_run_version,
          batch_index,
          total_products,
          total_batches,
          expected_products_json,
          state,
          result_json,
          error_code,
          attempt_count
        FROM zapna_v5_enrichment_batches
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND mapping_profile_id = ${mappingProfileId}
          AND parse_run_id = ${parseRunId}
          AND parse_run_version = ${parseRunVersion}
        ORDER BY batch_index ASC
      `;
      return rows.map(enrichmentBatchFromRow);
    },
    async tryWithEnrichmentPreparationLock(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion, work) {
      await ensureSchema();
      const reserved = await lockClient().reserve();
      const lockKey = enrichmentPreparationLockKey(storeId, outletId, mappingProfileId, parseRunId, parseRunVersion);
      let acquired = false;
      try {
        const rows = await reserved<Readonly<{ acquired: boolean }>[]>`
          SELECT pg_try_advisory_lock(hashtextextended(${lockKey}, 0)) AS acquired
        `;
        acquired = rows[0]?.acquired === true;
        if (!acquired) return { acquired: false };
        return { acquired: true, value: await work() };
      } finally {
        if (acquired) {
          await reserved`SELECT pg_advisory_unlock(hashtextextended(${lockKey}, 0))`;
        }
        reserved.release();
      }
    },
    async saveEnrichmentBatch(record) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const existing = await tx<EnrichmentBatchRow[]>`
          SELECT
            batch_id,
            store_id,
            outlet_id,
            mapping_profile_id,
            parse_run_id,
            parse_run_version,
            batch_index,
            total_products,
            total_batches,
            expected_products_json,
            state,
            result_json,
            error_code,
            attempt_count
          FROM zapna_v5_enrichment_batches
          WHERE store_id = ${record.storeId}
            AND outlet_id = ${record.outletId}
            AND mapping_profile_id = ${record.mappingProfileId}
            AND parse_run_id = ${record.parseRunId}
            AND parse_run_version = ${record.parseRunVersion}
            AND batch_index = ${record.batchIndex}
          FOR UPDATE
        `;
        const current = existing[0];
        if (current) {
          if (
            current.total_products !== record.totalProducts ||
            current.total_batches !== record.totalBatches ||
            JSON.stringify(current.expected_products_json) !== JSON.stringify(record.expectedProducts)
          ) {
            throw new Error("enrichment batch products changed for parse coordinates");
          }
          if (current.state === "completed") return enrichmentBatchFromRow(current);
          const updated = await tx<EnrichmentBatchRow[]>`
            UPDATE zapna_v5_enrichment_batches
            SET
              state = ${record.state},
              result_json = ${record.result === null ? null : tx.json(record.result as never)},
              error_code = ${record.errorCode},
              attempt_count = attempt_count + 1,
              updated_at = now()
            WHERE batch_id = ${current.batch_id}
            RETURNING
              batch_id,
              store_id,
              outlet_id,
              mapping_profile_id,
              parse_run_id,
              parse_run_version,
              batch_index,
              total_products,
              total_batches,
              expected_products_json,
              state,
              result_json,
              error_code,
              attempt_count
          `;
          const row = updated[0];
          if (!row) throw new Error("enrichment batch could not be updated");
          return enrichmentBatchFromRow(row);
        }
        const inserted = await tx<EnrichmentBatchRow[]>`
          INSERT INTO zapna_v5_enrichment_batches (
            batch_id,
            store_id,
            outlet_id,
            mapping_profile_id,
            parse_run_id,
            parse_run_version,
            batch_index,
            total_products,
            total_batches,
            expected_products_json,
            state,
            result_json,
            error_code,
            attempt_count
          ) VALUES (
            ${record.batchId},
            ${record.storeId},
            ${record.outletId},
            ${record.mappingProfileId},
            ${record.parseRunId},
            ${record.parseRunVersion},
            ${record.batchIndex},
            ${record.totalProducts},
            ${record.totalBatches},
            ${tx.json(record.expectedProducts as never)},
            ${record.state},
            ${record.result === null ? null : tx.json(record.result as never)},
            ${record.errorCode},
            ${Math.max(1, record.attemptCount)}
          )
          RETURNING
            batch_id,
            store_id,
            outlet_id,
            mapping_profile_id,
            parse_run_id,
            parse_run_version,
            batch_index,
            total_products,
            total_batches,
            expected_products_json,
            state,
            result_json,
            error_code,
            attempt_count
        `;
        const row = inserted[0];
        if (!row) throw new Error("enrichment batch could not be saved");
        return enrichmentBatchFromRow(row);
      });
    },
    async readEnrichmentReview(enrichmentReviewId) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        enrichment_review_id: string;
        proposal_id: string;
        proposal_revision: number;
        store_id: string;
        outlet_id: string;
        mapping_profile_id: string;
        parse_run_id: string;
        parse_run_version: number;
        review_json: unknown;
      }>[]>`
        SELECT enrichment_review_id, proposal_id, proposal_revision, store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, review_json
        FROM zapna_v5_enrichment_reviews
        WHERE enrichment_review_id = ${enrichmentReviewId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? enrichmentReviewFromRow(row) : null;
    },
    async readEnrichmentReviewByProposal(storeId, outletId, proposalId, proposalRevision) {
      const db = await ensureSchema();
      const rows = await db<Readonly<{
        enrichment_review_id: string;
        proposal_id: string;
        proposal_revision: number;
        store_id: string;
        outlet_id: string;
        mapping_profile_id: string;
        parse_run_id: string;
        parse_run_version: number;
        review_json: unknown;
      }>[]>`
        SELECT enrichment_review_id, proposal_id, proposal_revision, store_id, outlet_id, mapping_profile_id, parse_run_id, parse_run_version, review_json
        FROM zapna_v5_enrichment_reviews
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND proposal_id = ${proposalId}
          AND proposal_revision = ${proposalRevision}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? enrichmentReviewFromRow(row) : null;
    },
    async saveEnrichmentReview(record) {
      const db = await ensureSchema();
      await db`
        INSERT INTO zapna_v5_enrichment_reviews (
          enrichment_review_id,
          proposal_id,
          proposal_revision,
          store_id,
          outlet_id,
          mapping_profile_id,
          parse_run_id,
          parse_run_version,
          review_json
        ) VALUES (
          ${record.enrichmentReviewId},
          ${record.proposalId},
          ${record.proposalRevision},
          ${record.storeId},
          ${record.outletId},
          ${record.mappingProfileId},
          ${record.parseRunId},
          ${record.parseRunVersion},
          ${db.json(record.review as never)}
        )
      `;
    },
    async attachEnrichmentReviewToOwnerImportSession(record, expectedProposal) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const current = await tx<Readonly<{ proposal_id: string }>[]>`
          SELECT proposal_id
          FROM zapna_v5_enrichment_proposals
          WHERE proposal_id = ${record.proposalId}
            AND store_id = ${record.storeId}
            AND outlet_id = ${record.outletId}
            AND mapping_profile_id = ${record.mappingProfileId}
            AND parse_run_id = ${record.parseRunId}
            AND parse_run_version = ${record.parseRunVersion}
            AND proposal_json = ${tx.json(expectedProposal as never)}
          FOR UPDATE
        `;
        if (current.length !== 1) return false;
        await tx`
          INSERT INTO zapna_v5_owner_import_sessions (
            store_id,
            outlet_id,
            parse_run_id,
            parse_run_version,
            mapping_proposal_id,
            mapping_profile_id,
            enrichment_proposal_id,
            enrichment_review_id
          ) VALUES (
            ${record.storeId},
            ${record.outletId},
            ${record.parseRunId},
            ${record.parseRunVersion},
            NULL,
            ${record.mappingProfileId},
            ${record.proposalId},
            ${record.enrichmentReviewId}
          )
          ON CONFLICT (store_id, outlet_id, parse_run_id, parse_run_version)
          DO UPDATE SET
            mapping_profile_id = EXCLUDED.mapping_profile_id,
            enrichment_proposal_id = EXCLUDED.enrichment_proposal_id,
            enrichment_review_id = EXCLUDED.enrichment_review_id,
            updated_at = now()
        `;
        return true;
      });
    },
    async readCanonicalVariants(gtins) {
      const uniqueGtins = [...new Set(gtins)];
      if (uniqueGtins.length === 0) return new Map();
      const db = await ensureSchema();
      const rows = await db<CanonicalVariantRow[]>`
        SELECT
          canonical_variant_id,
          normalized_gtin,
          verification_state,
          public_product_json,
          public_variant_json
        FROM zapna_v5_canonical_variants
        WHERE normalized_gtin = ANY(${db.array(uniqueGtins, 25)})
      `;
      return new Map(rows.map((row) => [row.normalized_gtin, canonicalVariantFromRow(row)]));
    },
    async acceptOperatorProductImage(storeId, outletId, input) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const existingAcceptances = await tx<OperatorProductImageAcceptanceRow[]>`
          SELECT receipt_json
          FROM zapna_v5_operator_product_image_acceptances
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND proposal_id = ${input.proposalId}
          LIMIT 1
        `;
        const existingAcceptance = existingAcceptances[0];
        if (existingAcceptance) {
          return { state: "already_accepted" as const, receipt: existingAcceptance.receipt_json };
        }
        const publications = await tx<Readonly<{ publication_key: string }>[]>`
          SELECT publication_key
          FROM zapna_v5_catalog_publications
          WHERE store_id = ${storeId} AND outlet_id = ${outletId}
          FOR UPDATE
        `;
        const publication = publications[0];
        if (!publication) return { state: "not_found" as const };
        const acceptanceAfterLock = await tx<OperatorProductImageAcceptanceRow[]>`
          SELECT receipt_json
          FROM zapna_v5_operator_product_image_acceptances
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND proposal_id = ${input.proposalId}
          LIMIT 1
        `;
        if (acceptanceAfterLock[0]) {
          return { state: "already_accepted" as const, receipt: acceptanceAfterLock[0].receipt_json };
        }
        if (publication.publication_key !== input.expectedPublicationKey) {
          return { state: "catalog_changed" as const };
        }
        const products = await tx<ProductRow[]>`
          SELECT product_id, presentation_json
          FROM zapna_v5_catalog_products
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND product_id = ${input.productId}
          FOR UPDATE
        `;
        const row = products[0];
        if (!row) return { state: "not_found" as const };
        if (row.presentation_json.images.length > 0) {
          const listings = await tx<ListingRow[]>`
            SELECT product_id, listing_json
            FROM zapna_v5_store_listings
            WHERE store_id = ${storeId}
              AND outlet_id = ${outletId}
              AND product_id = ${input.productId}
            ORDER BY sort_index ASC, listing_id ASC
          `;
          return {
            state: "higher_precedence_image" as const,
            product: { ...row.presentation_json, variants: listings.map((listing) => listing.listing_json) },
          };
        }
        const presentation = {
          ...row.presentation_json,
          images: [input.processedRef],
          imageProvenance: input.provenance,
        };
        await tx`
          UPDATE zapna_v5_catalog_publications
          SET publication_key = ${operatorImageMutationKey(input.asset.processed.sha256)}
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND publication_key = ${input.expectedPublicationKey}
        `;
        await tx`
          UPDATE zapna_v5_catalog_products
          SET presentation_json = ${tx.json(presentation)}
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND product_id = ${input.productId}
        `;
        await tx`
          INSERT INTO zapna_v5_operator_product_images (
            store_id,
            outlet_id,
            product_id,
            listing_id,
            original_sha256,
            original_filename,
            original_content_type,
            original_bytes,
            processed_sha256,
            processed_content_type,
            processed_bytes,
            policy_version
          ) VALUES (
            ${storeId},
            ${outletId},
            ${input.asset.productId},
            ${input.asset.listingId},
            ${input.asset.original.sha256},
            ${input.asset.original.filename},
            ${input.asset.original.contentType},
            ${Buffer.from(input.asset.original.bytes)},
            ${input.asset.processed.sha256},
            ${input.asset.processed.contentType},
            ${Buffer.from(input.asset.processed.bytes)},
            ${input.provenance.processed.policyVersion}
          )
          ON CONFLICT (store_id, outlet_id, product_id) DO UPDATE SET
            listing_id = EXCLUDED.listing_id,
            original_sha256 = EXCLUDED.original_sha256,
            original_filename = EXCLUDED.original_filename,
            original_content_type = EXCLUDED.original_content_type,
            original_bytes = EXCLUDED.original_bytes,
            processed_sha256 = EXCLUDED.processed_sha256,
            processed_content_type = EXCLUDED.processed_content_type,
            processed_bytes = EXCLUDED.processed_bytes,
            policy_version = EXCLUDED.policy_version,
            created_at = now()
        `;
        const listings = await tx<ListingRow[]>`
          SELECT product_id, listing_json
          FROM zapna_v5_store_listings
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND product_id = ${input.productId}
          ORDER BY sort_index ASC, listing_id ASC
        `;
        const receipt: OperatorProductImageAcceptanceReceipt = {
          proposalId: input.proposalId,
          productId: input.productId,
          listingId: input.asset.listingId,
          processedRef: input.processedRef,
          provenance: input.provenance,
        };
        await tx`
          INSERT INTO zapna_v5_operator_product_image_acceptances (
            store_id,
            outlet_id,
            proposal_id,
            receipt_json
          ) VALUES (
            ${storeId},
            ${outletId},
            ${input.proposalId},
            ${tx.json(receipt)}
          )
        `;
        return {
          state: "accepted" as const,
          product: { ...presentation, variants: listings.map((listing) => listing.listing_json) },
          receipt,
        };
      });
    },
    async readOperatorProductImageAcceptance(storeId, outletId, proposalId) {
      const db = await ensureSchema();
      const rows = await db<OperatorProductImageAcceptanceRow[]>`
        SELECT receipt_json
        FROM zapna_v5_operator_product_image_acceptances
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND proposal_id = ${proposalId}
        LIMIT 1
      `;
      return rows[0]?.receipt_json ?? null;
    },
    async readPublicProductImage(processedSha256) {
      const db = await ensureSchema();
      const rows = await db<Pick<OperatorProductImageAssetRow, "processed_content_type" | "processed_bytes">[]>`
        SELECT processed_content_type, processed_bytes
        FROM zapna_v5_operator_product_images
        WHERE processed_sha256 = ${processedSha256}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        bytes: new Uint8Array(row.processed_bytes),
        contentType: row.processed_content_type,
      } : null;
    },
    async readOperatorProductImageOriginal(storeId, outletId, productId) {
      const db = await ensureSchema();
      const rows = await db<Pick<OperatorProductImageAssetRow,
        "original_sha256" | "original_filename" | "original_content_type" | "original_bytes"
      >[]>`
        SELECT original_sha256, original_filename, original_content_type, original_bytes
        FROM zapna_v5_operator_product_images
        WHERE store_id = ${storeId}
          AND outlet_id = ${outletId}
          AND product_id = ${productId}
        LIMIT 1
      `;
      const row = rows[0];
      return row ? {
        bytes: new Uint8Array(row.original_bytes),
        contentType: row.original_content_type,
        filename: row.original_filename,
        sha256: row.original_sha256,
      } : null;
    },
    async publishFirstScope(storeId, outletId, record, canonicalDecisions = [], enrichmentGuard) {
      const db = await ensureSchema();
      const created = await db.begin(async (tx) => {
        if (enrichmentGuard) {
          const currentReview = await tx<Readonly<{ proposal_id: string }>[]>`
            SELECT proposal.proposal_id
            FROM zapna_v5_enrichment_proposals AS proposal
            JOIN zapna_v5_enrichment_reviews AS review
              ON review.proposal_id = proposal.proposal_id
            WHERE proposal.proposal_id = ${enrichmentGuard.proposalId}
              AND proposal.store_id = ${storeId}
              AND proposal.outlet_id = ${outletId}
              AND review.enrichment_review_id = ${enrichmentGuard.enrichmentReviewId}
              AND review.store_id = ${storeId}
              AND review.outlet_id = ${outletId}
              AND review.proposal_revision = ${enrichmentGuard.proposalRevision}
              AND COALESCE((proposal.proposal_json ->> 'reviewRevision')::integer, 1) = ${enrichmentGuard.proposalRevision}
            FOR UPDATE OF proposal
          `;
          if (currentReview.length !== 1) throw new CatalogEnrichmentReviewChangedError();
        }
        const inserted = await tx<Readonly<{ publication_key: string }>[]>`
          INSERT INTO zapna_v5_catalog_publications (
            store_id,
            outlet_id,
            publication_key,
            result_json,
            source_parse_run_id,
            source_snapshot_created_at
          ) VALUES (
            ${storeId},
            ${outletId},
            ${record.publicationKey},
            ${tx.json(record.result)},
            ${record.sourceSnapshot?.parseRunId ?? null},
            ${record.sourceSnapshot?.createdAt ?? null}
          )
          ON CONFLICT (store_id, outlet_id) DO NOTHING
          RETURNING publication_key
        `;

        if (inserted.length === 0) return false;

        for (const decision of orderedCanonicalDecisions(canonicalDecisions)) {
          if (decision.type === "verify") {
            const canonicalVariant = decision.canonicalVariant;
            const insertedCanonical = await tx<Readonly<{ normalized_gtin: string }>[]>`
              INSERT INTO zapna_v5_canonical_variants (
                normalized_gtin,
                canonical_variant_id,
                verification_state,
                public_product_json,
                public_variant_json,
                private_provenance_json
              ) VALUES (
                ${canonicalVariant.gtin},
                ${canonicalVariant.canonicalVariantId},
                ${canonicalVariant.verificationState},
                ${tx.json(canonicalVariant.product)},
                ${tx.json(canonicalVariant.variant)},
                ${tx.json({ storeId, outletId, ...decision.provenance })}
              )
              ON CONFLICT (normalized_gtin) DO NOTHING
              RETURNING normalized_gtin
            `;
            if (insertedCanonical.length === 0) {
              throw new Error("canonical GTIN changed while publishing; retry against the winning canonical record");
            }
            continue;
          }
          const locked = await tx<CanonicalVariantRow[]>`
            SELECT
              canonical_variant_id,
              normalized_gtin,
              verification_state,
              public_product_json,
              public_variant_json
            FROM zapna_v5_canonical_variants
            WHERE normalized_gtin = ${decision.gtin}
            FOR UPDATE
          `;
          const current = locked[0];
          if (
            !current ||
            current.canonical_variant_id !== decision.canonicalVariantId ||
            current.verification_state !== "Verified"
          ) {
            throw new Error("canonical GTIN trust changed while publishing; retry before automatic reuse");
          }
          if (decision.type === "enrich_image") {
            const currentImages = current.public_product_json.images;
            if (currentImages.length > 0) {
              if (currentImages.length === 1 && currentImages[0] === decision.imageUrl) continue;
              throw new Error("canonical GTIN image changed while publishing; retry against the winning canonical record");
            }
            await tx`
              UPDATE zapna_v5_canonical_variants
              SET public_product_json = ${tx.json({ ...current.public_product_json, images: [decision.imageUrl] })},
                  private_provenance_json = jsonb_set(
                    private_provenance_json,
                    '{openFoodFacts}',
                    COALESCE(private_provenance_json -> 'openFoodFacts', '{}'::jsonb) ||
                      jsonb_build_object('image', ${tx.json({ ...decision.provenance, url: decision.imageUrl })}::jsonb),
                    true
                  )
              WHERE normalized_gtin = ${decision.gtin}
            `;
            continue;
          }
          if (decision.type === "reuse") continue;
          await tx`
            UPDATE zapna_v5_canonical_variants
            SET verification_state = 'Quarantined'
            WHERE normalized_gtin = ${decision.gtin}
          `;
        }

        for (const [productIndex, product] of record.products.entries()) {
          const { variants, ...presentation } = product;
          await tx`
            INSERT INTO zapna_v5_catalog_products (
              store_id,
              outlet_id,
              product_id,
              sort_index,
              presentation_json
            ) VALUES (
              ${storeId},
              ${outletId},
              ${product.id},
              ${productIndex},
              ${tx.json(presentation)}
            )
          `;

          for (const [listingIndex, listing] of variants.entries()) {
            if (!listing.source) {
              throw new Error("published Store Listing is missing private source identity facts");
            }
            await tx`
              INSERT INTO zapna_v5_store_listings (
                store_id,
                outlet_id,
                listing_id,
                product_id,
                sort_index,
                source_product_identity,
                listing_json
              ) VALUES (
                ${storeId},
                ${outletId},
                ${listing.id},
                ${product.id},
                ${listingIndex},
                ${listing.source.sourceProductIdentity},
                ${tx.json({ ...listing })}
              )
            `;
          }
        }

        const historyRows = await tx<Readonly<{ import_id: string }>[]>`
          INSERT INTO zapna_v5_catalog_import_history (
            store_id,
            outlet_id,
            import_id,
            state,
            before_scope_json,
            after_scope_json
          ) VALUES (
            ${storeId},
            ${outletId},
            ${record.publicationKey},
            'applied',
            NULL,
            ${tx.json(jsonValue(record))}
          )
          ON CONFLICT (store_id, outlet_id, import_id) DO UPDATE SET
            state = 'applied',
            before_scope_json = EXCLUDED.before_scope_json,
            after_scope_json = EXCLUDED.after_scope_json,
            created_at = now(),
            rolled_back_at = NULL
          WHERE zapna_v5_catalog_import_history.state = 'rolled_back'
          RETURNING import_id
        `;
        if (historyRows.length === 0) throw new CatalogImportReplayConflictError();

        return true;
      });

      if (!created) {
        const existing = await readScopeWith(db, storeId, outletId);
        if (!existing) throw new Error("catalog publication conflict resolved without a persisted scope");
        return { created: false, record: cloneRecord(existing) };
      }

      return { created: true, record: cloneRecord(record) };
    },
    async replaceScopeIfCurrent(storeId, outletId, expectedPublicationKey, record, canonicalDecisions = [], enrichmentGuard) {
      const db = await ensureSchema();
      const before = await readScopeWith(db, storeId, outletId);
      if (!before) throw new Error("catalog scope does not exist");
      if (before.publicationKey !== expectedPublicationKey) {
        return { replaced: false, record: cloneRecord(before) };
      }
      const stored = preserveOperatorImages(before, record);

      const replaced = await db.begin(async (tx) => {
        if (enrichmentGuard) {
          const currentReview = await tx<Readonly<{ proposal_id: string }>[]>`
            SELECT proposal.proposal_id
            FROM zapna_v5_enrichment_proposals AS proposal
            JOIN zapna_v5_enrichment_reviews AS review
              ON review.proposal_id = proposal.proposal_id
            WHERE proposal.proposal_id = ${enrichmentGuard.proposalId}
              AND proposal.store_id = ${storeId}
              AND proposal.outlet_id = ${outletId}
              AND review.enrichment_review_id = ${enrichmentGuard.enrichmentReviewId}
              AND review.store_id = ${storeId}
              AND review.outlet_id = ${outletId}
              AND review.proposal_revision = ${enrichmentGuard.proposalRevision}
              AND COALESCE((proposal.proposal_json ->> 'reviewRevision')::integer, 1) = ${enrichmentGuard.proposalRevision}
            FOR UPDATE OF proposal
          `;
          if (currentReview.length !== 1) throw new CatalogEnrichmentReviewChangedError();
        }
        const updated = await tx<Readonly<{ publication_key: string }>[]>`
          UPDATE zapna_v5_catalog_publications
          SET publication_key = ${stored.publicationKey},
              result_json = ${tx.json(stored.result)},
              source_parse_run_id = ${stored.sourceSnapshot?.parseRunId ?? null},
              source_snapshot_created_at = ${stored.sourceSnapshot?.createdAt ?? null}
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND publication_key = ${expectedPublicationKey}
          RETURNING publication_key
        `;
        if (updated.length === 0) return false;

        for (const decision of orderedCanonicalDecisions(canonicalDecisions)) {
          if (decision.type === "verify") {
            const canonicalVariant = decision.canonicalVariant;
            const insertedCanonical = await tx<Readonly<{ normalized_gtin: string }>[]>`
              INSERT INTO zapna_v5_canonical_variants (
                normalized_gtin,
                canonical_variant_id,
                verification_state,
                public_product_json,
                public_variant_json,
                private_provenance_json
              ) VALUES (
                ${canonicalVariant.gtin},
                ${canonicalVariant.canonicalVariantId},
                ${canonicalVariant.verificationState},
                ${tx.json(canonicalVariant.product)},
                ${tx.json(canonicalVariant.variant)},
                ${tx.json({ storeId, outletId, ...decision.provenance })}
              )
              ON CONFLICT (normalized_gtin) DO NOTHING
              RETURNING normalized_gtin
            `;
            if (insertedCanonical.length === 0) {
              throw new Error("canonical GTIN changed while publishing; retry against the winning canonical record");
            }
            continue;
          }
          const locked = await tx<CanonicalVariantRow[]>`
            SELECT
              canonical_variant_id,
              normalized_gtin,
              verification_state,
              public_product_json,
              public_variant_json
            FROM zapna_v5_canonical_variants
            WHERE normalized_gtin = ${decision.gtin}
            FOR UPDATE
          `;
          const current = locked[0];
          if (
            !current ||
            current.canonical_variant_id !== decision.canonicalVariantId ||
            current.verification_state !== "Verified"
          ) {
            throw new Error("canonical GTIN trust changed while publishing; retry before automatic reuse");
          }
          if (decision.type === "enrich_image") {
            const currentImages = current.public_product_json.images;
            if (currentImages.length > 0) {
              if (currentImages.length === 1 && currentImages[0] === decision.imageUrl) continue;
              throw new Error("canonical GTIN image changed while publishing; retry against the winning canonical record");
            }
            await tx`
              UPDATE zapna_v5_canonical_variants
              SET public_product_json = ${tx.json({ ...current.public_product_json, images: [decision.imageUrl] })},
                  private_provenance_json = jsonb_set(
                    private_provenance_json,
                    '{openFoodFacts}',
                    COALESCE(private_provenance_json -> 'openFoodFacts', '{}'::jsonb) ||
                      jsonb_build_object('image', ${tx.json({ ...decision.provenance, url: decision.imageUrl })}::jsonb),
                    true
                  )
              WHERE normalized_gtin = ${decision.gtin}
            `;
            continue;
          }
          if (decision.type === "reuse") continue;
          await tx`
            UPDATE zapna_v5_canonical_variants
            SET verification_state = 'Quarantined'
            WHERE normalized_gtin = ${decision.gtin}
          `;
        }

        for (const [productIndex, product] of stored.products.entries()) {
          const { variants, ...presentation } = product;
          await tx`
            INSERT INTO zapna_v5_catalog_products (
              store_id,
              outlet_id,
              product_id,
              sort_index,
              presentation_json
            ) VALUES (
              ${storeId},
              ${outletId},
              ${product.id},
              ${productIndex},
              ${tx.json(presentation)}
            )
            ON CONFLICT (store_id, outlet_id, product_id) DO UPDATE SET
              sort_index = EXCLUDED.sort_index,
              presentation_json = EXCLUDED.presentation_json
          `;

          for (const [listingIndex, listing] of variants.entries()) {
            if (!listing.source) {
              throw new Error("published Store Listing is missing private source identity facts");
            }
            await tx`
              INSERT INTO zapna_v5_store_listings (
                store_id,
                outlet_id,
                listing_id,
                product_id,
                sort_index,
                source_product_identity,
                listing_json
              ) VALUES (
                ${storeId},
                ${outletId},
                ${listing.id},
                ${product.id},
                ${listingIndex},
                ${listing.source.sourceProductIdentity},
                ${tx.json({ ...listing })}
              )
              ON CONFLICT (store_id, outlet_id, listing_id) DO UPDATE SET
                product_id = EXCLUDED.product_id,
                sort_index = EXCLUDED.sort_index,
                source_product_identity = EXCLUDED.source_product_identity,
                listing_json = EXCLUDED.listing_json
            `;
          }
        }

        const historyRows = await tx<Readonly<{ import_id: string }>[]>`
          INSERT INTO zapna_v5_catalog_import_history (
            store_id,
            outlet_id,
            import_id,
            state,
            before_scope_json,
            after_scope_json
          ) VALUES (
            ${storeId},
            ${outletId},
            ${stored.publicationKey},
            'applied',
            ${tx.json(jsonValue(before))},
            ${tx.json(jsonValue(stored))}
          )
          ON CONFLICT (store_id, outlet_id, import_id) DO UPDATE SET
            state = 'applied',
            before_scope_json = EXCLUDED.before_scope_json,
            after_scope_json = EXCLUDED.after_scope_json,
            created_at = now(),
            rolled_back_at = NULL
          WHERE zapna_v5_catalog_import_history.state = 'rolled_back'
          RETURNING import_id
        `;
        if (historyRows.length === 0) throw new CatalogImportReplayConflictError();

        return true;
      });
      if (replaced) return { replaced: true, record: cloneRecord(stored) };

      const current = await readScopeWith(db, storeId, outletId);
      if (!current) throw new Error("catalog scope does not exist");
      return { replaced: false, record: cloneRecord(current) };
    },
    async rollbackImport(storeId, outletId, importId) {
      const db = await ensureSchema();
      return db.begin(async (tx) => {
        const histories = await tx<CatalogImportHistoryRow[]>`
          SELECT import_id, state, before_scope_json, after_scope_json
          FROM zapna_v5_catalog_import_history
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND import_id = ${importId}
          FOR UPDATE
        `;
        const history = histories[0];
        if (!history) return { state: "not_found" as const, importId, record: null };
        if (history.state === "rolled_back") {
          return {
            state: "already_rolled_back" as const,
            importId,
            record: cloneNullableRecord(history.before_scope_json),
          };
        }

        const currentRows = await tx<Readonly<{ publication_key: string }>[]>`
          SELECT publication_key
          FROM zapna_v5_catalog_publications
          WHERE store_id = ${storeId} AND outlet_id = ${outletId}
          FOR UPDATE
        `;
        const current = currentRows[0];
        if (!current || current.publication_key !== history.after_scope_json.publicationKey) {
          return { state: "conflict" as const, importId, record: null };
        }

        await tx`
          DELETE FROM zapna_v5_store_listings
          WHERE store_id = ${storeId} AND outlet_id = ${outletId}
        `;
        await tx`
          DELETE FROM zapna_v5_catalog_products
          WHERE store_id = ${storeId} AND outlet_id = ${outletId}
        `;

        const before = history.before_scope_json;
        if (!before) {
          await tx`
            DELETE FROM zapna_v5_catalog_publications
            WHERE store_id = ${storeId} AND outlet_id = ${outletId}
          `;
        } else {
          await tx`
            UPDATE zapna_v5_catalog_publications
            SET publication_key = ${before.publicationKey},
                result_json = ${tx.json(before.result)},
                source_parse_run_id = ${before.sourceSnapshot?.parseRunId ?? null},
                source_snapshot_created_at = ${before.sourceSnapshot?.createdAt ?? null}
            WHERE store_id = ${storeId} AND outlet_id = ${outletId}
          `;
          for (const [productIndex, product] of before.products.entries()) {
            const { variants, ...presentation } = product;
            await tx`
              INSERT INTO zapna_v5_catalog_products (
                store_id,
                outlet_id,
                product_id,
                sort_index,
                presentation_json
              ) VALUES (
                ${storeId},
                ${outletId},
                ${product.id},
                ${productIndex},
                ${tx.json(presentation)}
              )
            `;
            for (const [listingIndex, listing] of variants.entries()) {
              if (!listing.source) throw new Error("rollback snapshot lost Store Listing source facts");
              await tx`
                INSERT INTO zapna_v5_store_listings (
                  store_id,
                  outlet_id,
                  listing_id,
                  product_id,
                  sort_index,
                  source_product_identity,
                  listing_json
                ) VALUES (
                  ${storeId},
                  ${outletId},
                  ${listing.id},
                  ${product.id},
                  ${listingIndex},
                  ${listing.source.sourceProductIdentity},
                  ${tx.json({ ...listing })}
                )
              `;
            }
          }
        }

        await tx`
          UPDATE zapna_v5_catalog_import_history
          SET state = 'rolled_back', rolled_back_at = COALESCE(rolled_back_at, now())
          WHERE store_id = ${storeId}
            AND outlet_id = ${outletId}
            AND import_id = ${importId}
        `;

        return {
          state: "rolled_back" as const,
          importId,
          record: cloneNullableRecord(before),
        };
      });
    },
    async close() {
      const current = sql;
      const currentLock = lockSql;
      sql = null;
      lockSql = null;
      schemaReady = null;
      await Promise.all([
        current?.end({ timeout: 5 }),
        currentLock?.end({ timeout: 5 }),
      ]);
    },
  };
}
