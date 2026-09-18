import type { CatalogEnrichmentAcceptance, CatalogEnrichmentProgress, CatalogEnrichmentProposal } from "./catalog-enrichment";

export const MAPPING_TARGET_FIELDS = [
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
  "image_reference"
] as const;

export type MappingTargetField = typeof MAPPING_TARGET_FIELDS[number];

export type MappingSample = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  rows: readonly (readonly string[])[];
  sourceProductIdentity: string;
}>;

export type MappingReviewRow = Readonly<{
  sourceHeader: string;
  examples: readonly string[];
  valueShape: string;
  suggestedField: MappingTargetField | null;
  providerSuggestedField: MappingTargetField | null;
  explanation: string;
  providerExplanation: string | null;
  needsReview: boolean;
  canIgnore: boolean;
}>;

export type MappingProfileProposal = Readonly<{
  proposalId: string;
  mappingRows: readonly MappingReviewRow[];
  sourceProductIdentity: Readonly<{
    sourceHeader: string;
    recommendedSourceHeader: string | null;
    recommendation: string;
    explanation: string;
    example: string;
  }>;
}>;

export type MappingDecision = Readonly<{
  sourceHeader: string;
  targetField: MappingTargetField | null;
}>;

export type HumanConfirmedMappingProfile = Readonly<{
  mappingProfileId: string;
  profileVersion: number;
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
    targetField: MappingTargetField | null;
    ignored: boolean;
  }>[];
}>;

export type MappingProfileReviewProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
}>;

export type MappingProfileReviewResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: MappingProfileReviewProblem }>;

export type MappingProfileProposalOutcome =
  | Readonly<{ kind: "proposal"; proposal: MappingProfileProposal }>
  | Readonly<{ kind: "reused_profile"; profile: HumanConfirmedMappingProfile }>;

export type OwnerImportSessionState = Readonly<{
  parseRunId: string;
  parseRunVersion: number;
  mappingDraft: MappingSample | null;
  mappingProposal: MappingProfileProposal | null;
  mappingProfile: HumanConfirmedMappingProfile | null;
  enrichmentProposal: CatalogEnrichmentProposal | null;
  enrichmentReview: CatalogEnrichmentAcceptance | null;
  enrichmentProgress: CatalogEnrichmentProgress | null;
  currentPublication: Readonly<{ importId: string }> | null;
}>;

export type MappingProfileReviewPort = Readonly<{
  saveDraft(input: Readonly<{
    scope: Readonly<{ storeId: string; outletId: string }>;
    sample: MappingSample;
    parseRunId: string;
    parseRunVersion: number;
    signal?: AbortSignal;
  }>): Promise<MappingProfileReviewResult<MappingSample>>;
  propose(input: Readonly<{
    scope: Readonly<{ storeId: string; outletId: string }>;
    sample: MappingSample;
    parseRunId?: string;
    parseRunVersion?: number;
    aiSampleDisclosureAcknowledged: boolean;
    signal?: AbortSignal;
  }>): Promise<MappingProfileReviewResult<MappingProfileProposalOutcome>>;
  resume(input: Readonly<{
    scope: Readonly<{ storeId: string; outletId: string }>;
    parseRunId: string;
    parseRunVersion: number;
    signal?: AbortSignal;
  }>): Promise<MappingProfileReviewResult<OwnerImportSessionState | null>>;
  confirm(input: Readonly<{
    scope: Readonly<{ storeId: string; outletId: string }>;
    proposalId: string;
    humanConfirmed: boolean;
    mappings: readonly MappingDecision[];
    signal?: AbortSignal;
  }>): Promise<MappingProfileReviewResult<HumanConfirmedMappingProfile>>;
}>;
