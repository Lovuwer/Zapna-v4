import {
  parseConfirmedMappingProfile,
  parseMappingProfileProposal,
} from "./mapping-profile-review-client";
import type {
  HumanConfirmedMappingProfile,
  MappingDecision,
  MappingProfileProposal,
  MappingProfileProposalOutcome,
} from "./mapping-profile-review";
import {
  parseSourceSkuPreviewResponse,
  type SourceSkuPreviewResponse,
} from "./source-sku-preview";
import {
  parseCatalogEnrichmentAcceptance,
  parseCatalogEnrichmentProgress,
  parseCatalogEnrichmentProposal,
  type CatalogEnrichmentAcceptance,
  type CatalogEnrichmentAttentionReview,
  type CatalogEnrichmentProposal,
  type CatalogEnrichmentProgress,
} from "./catalog-enrichment";
import {
  parseCatalogPublicationPreview,
  type CatalogPublicationApplied,
  type CatalogPublicationPreview,
} from "./catalog-publication";

export type ImportSnapshotState = "awaiting_table_selection" | "ready_for_mapping";

export type ImportSnapshotTable = Readonly<{
  sheetName: string;
  suggestedHeaderRowNumber: number;
  headers: readonly string[];
  detectedRowCount: number;
}>;

export type ImportSnapshotSelection = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  sourceShapeHash: string;
  counts: Readonly<{
    detected: number;
    parseValid: number;
    parserError: number;
  }>;
}>;

export type ImportSnapshot = Readonly<{
  snapshotId: string;
  version: number;
  state: ImportSnapshotState;
  scope: Readonly<{ storeId: string; outletId: string }>;
  file: Readonly<{
    name: string;
    contentType: string;
    sizeBytes: number;
    sha256: string;
  }>;
  detection: Readonly<{
    tables: readonly ImportSnapshotTable[];
    suggestedSheetName: string | null;
    ambiguous: boolean;
  }>;
  selection?: ImportSnapshotSelection;
}>;

export type ImportSnapshotProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
}>;

export type ImportSnapshotTablePreview = Readonly<{
  sheetName: string;
  headerRowNumber: number;
  headers: readonly string[];
  detectedRowCount: number;
}>;

export type ImportSnapshotResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: ImportSnapshotProblem }>;

export type ImportSnapshotMappingState = Readonly<{
  importSnapshotId: string;
  importSnapshotVersion: number;
  sourceProductIdentityRecommendation: Readonly<{
    sourceHeader: string | null;
    recommendation: string;
    explanation: string;
    example: string;
  }>;
  mappingProposal: MappingProfileProposal | null;
  mappingProfile: HumanConfirmedMappingProfile | null;
}>;

export type ImportSnapshotPreparationState = Readonly<{
  state: "not_started" | "processing" | "retry_required" | "complete";
  mappingProfileId: string;
  importSnapshotId: string;
  importSnapshotVersion: number;
  progress: CatalogEnrichmentProgress | null;
  proposal?: CatalogEnrichmentProposal;
  accepted?: CatalogEnrichmentAcceptance;
  currentPublication?: CatalogPublicationApplied;
  retryAfterMs?: number;
  problem?: ImportSnapshotProblem;
}>;

export type ImportSnapshotClient = Readonly<{
  upload(input: Readonly<{ file: File; idempotencyKey: string; signal?: AbortSignal }>): Promise<ImportSnapshotResult<ImportSnapshot>>;
  readCurrent(input?: Readonly<{ signal?: AbortSignal }>): Promise<ImportSnapshotResult<ImportSnapshot | null>>;
  readTablePreview(input: Readonly<{
    snapshotId: string;
    expectedVersion: number;
    sheetName: string;
    headerRowNumber: number;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshotTablePreview>>;
  selectTable(input: Readonly<{
    snapshotId: string;
    expectedVersion: number;
    sheetName: string;
    headerRowNumber: number;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshot>>;
  readMappingState(input: Readonly<{
    snapshot: ImportSnapshot;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshotMappingState>>;
  proposeMapping(input: Readonly<{
    snapshot: ImportSnapshot;
    sourceProductIdentity: string;
    aiSampleDisclosureAcknowledged: boolean;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<MappingProfileProposalOutcome>>;
  confirmMapping(input: Readonly<{
    snapshot: ImportSnapshot;
    proposalId: string;
    mappings: readonly MappingDecision[];
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<HumanConfirmedMappingProfile>>;
  materializeSourceSkus(input: Readonly<{
    snapshot: ImportSnapshot;
    mappingProfileId: string;
    pageSize?: number;
    cursor?: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<SourceSkuPreviewResponse>>;
  readPreparation(input: Readonly<{
    snapshot: ImportSnapshot;
    mappingProfileId: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshotPreparationState>>;
  prepareCatalog(input: Readonly<{
    snapshot: ImportSnapshot;
    mappingProfileId: string;
    onProgress?: (progress: CatalogEnrichmentProgress) => void;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshotPreparationState>>;
  reviewCatalogAttention(input: Readonly<{
    snapshot: ImportSnapshot;
    proposalId: string;
    review: CatalogEnrichmentAttentionReview;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<CatalogEnrichmentProposal>>;
  acceptCatalogReady(input: Readonly<{
    snapshot: ImportSnapshot;
    proposalId: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<CatalogEnrichmentAcceptance>>;
  previewCatalogPublication(input: Readonly<{
    snapshot: ImportSnapshot;
    mappingProfileId: string;
    enrichmentReviewId: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<CatalogPublicationPreview>>;
  publishCatalogPublication(input: Readonly<{
    snapshot: ImportSnapshot;
    preview: CatalogPublicationPreview;
    enrichmentReviewId: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<CatalogPublicationApplied>>;
}>;

const CSV_CONTENT_TYPE = "text/csv";
const XLSX_CONTENT_TYPE = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet";

export function createImportSnapshotClient(options: Readonly<{
  baseUrl: string;
  fetch?: typeof globalThis.fetch;
}>): ImportSnapshotClient {
  const fetchImpl = options.fetch ?? globalThis.fetch;
  const baseUrl = options.baseUrl.replace(/\/+$/, "");

  async function requestSnapshot(path: string, init: RequestInit, signal?: AbortSignal): Promise<ImportSnapshotResult<ImportSnapshot>> {
    try {
      const response = await fetchImpl(`${baseUrl}${path}`, { ...init, signal });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return responseProblem(payload, response.status);
      const parsed = parseImportSnapshot(payload);
      if (!parsed) {
        return problemResult("contract.incompatible", "The inventory snapshot response is not usable.", false);
      }
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return problemResult("system.dependency_unready", "The inventory import service is unavailable.", true);
    }
  }

  async function requestJson<T>(
    path: string,
    init: RequestInit,
    parse: (value: unknown) => T | null,
    signal?: AbortSignal,
  ): Promise<ImportSnapshotResult<T>> {
    try {
      const response = await fetchImpl(`${baseUrl}${path}`, { ...init, signal });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return responseProblem(payload, response.status);
      const parsed = parse(payload);
      if (!parsed) {
        return problemResult("contract.incompatible", "The catalog mapping response is not usable.", false);
      }
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return problemResult("system.dependency_unready", "The catalog mapping service is unavailable.", true);
    }
  }

  async function readPreparationState(input: Readonly<{
    snapshot: ImportSnapshot;
    mappingProfileId: string;
    signal?: AbortSignal;
  }>): Promise<ImportSnapshotResult<ImportSnapshotPreparationState>> {
    const query = new URLSearchParams({
      importSnapshotId: input.snapshot.snapshotId,
      importSnapshotVersion: String(input.snapshot.version),
    });
    try {
      const response = await fetchImpl(
        `${baseUrl}${mappingScopePath(input.snapshot)}/owner-import-session?${query.toString()}`,
        { method: "GET", signal: input.signal },
      );
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return responseProblem(payload, response.status);
      const parsed = parseOwnerPreparationState(payload, input.snapshot, input.mappingProfileId);
      return parsed
        ? { ok: true, data: parsed }
        : problemResult("contract.incompatible", "The saved catalog preparation response is not usable.", false);
    } catch (error) {
      if (isAbortError(error)) throw error;
      return problemResult("system.dependency_unready", "The saved catalog preparation is unavailable.", true);
    }
  }

  return {
    upload: async ({ file, idempotencyKey, signal }) => {
      if (!idempotencyKey.trim()) {
        return problemResult("import_snapshot.idempotency_required", "The inventory upload could not be started safely.", false);
      }
      const contentType = uploadContentType(file);
      if (!contentType) {
        return problemResult("import_snapshot.unsupported_content_type", "Upload a CSV or XLSX inventory file.", false);
      }
      const headers = new Headers();
      headers.set("content-type", contentType);
      headers.set("x-zapna-file-name", uploadFileNameHeader(file.name));
      headers.set("idempotency-key", idempotencyKey);
      return requestSnapshot("/api/v1/operator/import-snapshots", {
        method: "POST",
        headers,
        body: file,
      }, signal);
    },
    readCurrent: async (input = {}) => {
      try {
        const response = await fetchImpl(`${baseUrl}/api/v1/operator/import-snapshots/current`, {
          method: "GET",
          signal: input.signal,
        });
        const payload = await response.json().catch(() => null) as unknown;
        if (response.status === 404) return { ok: true, data: null };
        if (!response.ok) return responseProblem(payload, response.status);
        const parsed = parseImportSnapshot(payload);
        if (!parsed) {
          return problemResult("contract.incompatible", "The inventory snapshot response is not usable.", false);
        }
        return { ok: true, data: parsed };
      } catch (error) {
        if (isAbortError(error)) throw error;
        return problemResult("system.dependency_unready", "The inventory import service is unavailable.", true);
      }
    },
    readTablePreview: async ({ snapshotId, expectedVersion, sheetName, headerRowNumber, signal }) => {
      const query = new URLSearchParams({
        expectedVersion: String(expectedVersion),
        sheetName,
        headerRowNumber: String(headerRowNumber),
      });
      try {
        const response = await fetchImpl(
          `${baseUrl}/api/v1/operator/import-snapshots/${encodeURIComponent(snapshotId)}/table-preview?${query.toString()}`,
          { method: "GET", signal },
        );
        const payload = await response.json().catch(() => null) as unknown;
        if (!response.ok) return responseProblem(payload, response.status);
        const parsed = parseTablePreview(payload);
        if (!parsed) {
          return problemResult("contract.incompatible", "The inventory table preview response is not usable.", false);
        }
        return { ok: true, data: parsed };
      } catch (error) {
        if (isAbortError(error)) throw error;
        return problemResult("system.dependency_unready", "The inventory import service is unavailable.", true);
      }
    },
    selectTable: async ({ snapshotId, expectedVersion, sheetName, headerRowNumber, signal }) => {
      const headers = new Headers();
      headers.set("content-type", "application/json");
      return requestSnapshot(`/api/v1/operator/import-snapshots/${encodeURIComponent(snapshotId)}/table-selection`, {
        method: "PUT",
        headers,
        body: JSON.stringify({ expectedVersion, sheetName, headerRowNumber }),
      }, signal);
    },
    readMappingState: async ({ snapshot, signal }) => {
      const query = new URLSearchParams({
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: String(snapshot.version),
      });
      return requestJson(
        `${mappingScopePath(snapshot)}/import-snapshot-mapping?${query.toString()}`,
        { method: "GET" },
        (value) => parseImportSnapshotMappingState(value, snapshot),
        signal,
      );
    },
    proposeMapping: async ({ snapshot, sourceProductIdentity, aiSampleDisclosureAcknowledged, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/mapping-profile-proposals`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            aiSampleDisclosureAcknowledged,
            importSnapshotId: snapshot.snapshotId,
            importSnapshotVersion: snapshot.version,
            sourceProductIdentity,
          }),
        },
        (value) => {
          const outcome = parseMappingProposalOutcome(value);
          if (!outcome) return null;
          if (outcome.kind === "reused_profile" && !mappingProfileMatchesSnapshot(outcome.profile, snapshot)) {
            return null;
          }
          return outcome;
        },
        signal,
      );
    },
    confirmMapping: async ({ snapshot, proposalId, mappings, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/mapping-profiles`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            proposalId,
            humanConfirmed: true,
            mappings,
          }),
        },
        (value) => {
          const profile = parseConfirmedMappingProfile(value);
          return profile && mappingProfileMatchesSnapshot(profile, snapshot) ? profile : null;
        },
        signal,
      );
    },
    materializeSourceSkus: async ({ snapshot, mappingProfileId, pageSize = 100, cursor, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/source-sku-previews`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            mappingProfileId,
            importSnapshotId: snapshot.snapshotId,
            importSnapshotVersion: snapshot.version,
            pageSize,
            ...(cursor ? { cursor } : {}),
          }),
        },
        (value) => {
          const preview = parseSourceSkuPreviewResponse(value);
          if (
            !preview ||
            !("importSnapshotId" in preview) ||
            preview.mappingProfileId !== mappingProfileId ||
            preview.importSnapshotId !== snapshot.snapshotId ||
            preview.importSnapshotVersion !== snapshot.version
          ) return null;
          return preview;
        },
        signal,
      );
    },
    readPreparation: readPreparationState,
    prepareCatalog: async ({ snapshot, mappingProfileId, onProgress, signal }) => {
      let lastCompletedProducts = -1;
      for (;;) {
        const headers = new Headers({ "content-type": "application/json" });
        try {
          const response = await fetchImpl(
            `${baseUrl}${mappingScopePath(snapshot)}/catalog-enrichment-proposals`,
            {
              method: "POST",
              headers,
              body: JSON.stringify({
                mappingProfileId,
                importSnapshotId: snapshot.snapshotId,
                importSnapshotVersion: snapshot.version,
              }),
              signal,
            },
          );
          const payload = await response.json().catch(() => null) as unknown;
          const state = parsePreparationMutation(payload, snapshot, mappingProfileId, response.status);
          if (!response.ok) {
            if (state?.state === "retry_required") {
              if (state.progress) onProgress?.(state.progress);
              return { ok: true, data: state };
            }
            return responseProblem(payload, response.status);
          }
          if (!state) {
            return problemResult("contract.incompatible", "The catalog preparation response is not usable.", false);
          }
          if (state.progress) {
            if (state.progress.completedProducts < lastCompletedProducts) {
              return problemResult("contract.incompatible", "Catalog preparation did not advance durably.", true);
            }
            lastCompletedProducts = state.progress.completedProducts;
            onProgress?.(state.progress);
          }
          if (state.state !== "processing") return { ok: true, data: state };
          await waitForRetry(state.retryAfterMs ?? 50, signal);
        } catch (error) {
          if (isAbortError(error)) throw error;
          return problemResult("system.dependency_unready", "Catalog preparation is unavailable.", true);
        }
      }
    },
    reviewCatalogAttention: async ({ snapshot, proposalId, review, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/catalog-enrichment-proposals/${encodeURIComponent(proposalId)}/review-attention`,
        {
          method: "POST",
          headers,
          body: JSON.stringify(review),
        },
        (value) => {
          const proposal = parseCatalogEnrichmentProposal(value);
          return proposal && proposal.proposalId === proposalId
            ? proposal
            : null;
        },
        signal,
      );
    },
    acceptCatalogReady: async ({ snapshot, proposalId, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/catalog-enrichment-proposals/${encodeURIComponent(proposalId)}/accept-ready`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            acceptReadyNames: true,
            acceptReadyCategories: true,
            acceptReadyFamilies: true,
          }),
        },
        parseCatalogEnrichmentAcceptance,
        signal,
      );
    },
    previewCatalogPublication: async ({ snapshot, mappingProfileId, enrichmentReviewId, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      return requestJson(
        `${mappingScopePath(snapshot)}/catalog-publication-previews`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            mappingProfileId,
            importSnapshotId: snapshot.snapshotId,
            importSnapshotVersion: snapshot.version,
            enrichmentReviewId,
          }),
        },
        (value) => {
          const preview = parseCatalogPublicationPreview(value);
          return preview &&
            preview.mappingProfileId === mappingProfileId &&
            preview.parseRunId === snapshot.snapshotId &&
            preview.parseRunVersion === snapshot.version
            ? preview
            : null;
        },
        signal,
      );
    },
    publishCatalogPublication: async ({ snapshot, preview, enrichmentReviewId, signal }) => {
      const headers = new Headers({ "content-type": "application/json" });
      const result = await requestJson(
        `${mappingScopePath(snapshot)}/catalog-publications`,
        {
          method: "POST",
          headers,
          body: JSON.stringify({
            mappingProfileId: preview.mappingProfileId,
            importSnapshotId: snapshot.snapshotId,
            importSnapshotVersion: snapshot.version,
            enrichmentReviewId,
            previewToken: preview.previewToken,
            ...(preview.disappearance
              ? { disappearanceConfirmationToken: preview.disappearance.confirmationToken }
              : {}),
            ...(preview.disappearance?.massDisappearanceConfirmationToken
              ? { massDisappearanceConfirmationToken: preview.disappearance.massDisappearanceConfirmationToken }
              : {}),
          }),
        },
        parsePublicationResult,
        signal,
      );
      return result.ok
        ? { ok: true, data: { importId: preview.importId } }
        : result;
    },
  };
}

function mappingScopePath(snapshot: ImportSnapshot): string {
  return `/api/v1/stores/${encodeURIComponent(snapshot.scope.storeId)}/outlets/${encodeURIComponent(snapshot.scope.outletId)}/operator`;
}

function parseOwnerPreparationState(
  input: unknown,
  snapshot: ImportSnapshot,
  mappingProfileId: string,
): ImportSnapshotPreparationState | null {
  if (
    !isRecord(input) ||
    input.importSnapshotId !== snapshot.snapshotId ||
    input.importSnapshotVersion !== snapshot.version ||
    !isRecord(input.mappingProfile) ||
    input.mappingProfile.mappingProfileId !== mappingProfileId
  ) return null;
  const progress = input.enrichmentProgress === null
    ? null
    : parseCatalogEnrichmentProgress(input.enrichmentProgress);
  if (input.enrichmentProgress !== null && !progress) return null;
  const proposal = input.enrichmentProposal === null
    ? null
    : parseCatalogEnrichmentProposal(input.enrichmentProposal);
  if (
    input.enrichmentProposal !== null &&
    (
      !proposal ||
      proposal.mappingProfileId !== mappingProfileId ||
      proposal.parseRunId !== snapshot.snapshotId ||
      proposal.parseRunVersion !== snapshot.version
    )
  ) return null;
  const accepted = input.enrichmentReview === null || input.enrichmentReview === undefined
    ? null
    : parseCatalogEnrichmentAcceptance(input.enrichmentReview);
  if (input.enrichmentReview !== null && input.enrichmentReview !== undefined && !accepted) return null;
  const currentPublication = input.currentPublication === null || input.currentPublication === undefined
    ? null
    : parseCurrentPublication(input.currentPublication);
  if (input.currentPublication !== null && input.currentPublication !== undefined && !currentPublication) return null;
  const state = proposal
    ? "complete"
    : progress
      ? progress.failedBatches > 0
        ? "retry_required"
        : "processing"
      : "not_started";
  return {
    state,
    mappingProfileId,
    importSnapshotId: snapshot.snapshotId,
    importSnapshotVersion: snapshot.version,
    progress,
    ...(proposal ? { proposal } : {}),
    ...(accepted ? { accepted } : {}),
    ...(currentPublication ? { currentPublication } : {}),
    ...(state === "retry_required"
      ? {
          problem: {
            code: "catalog.enrichment_retry_required",
            title: "Some catalog preparation work needs another try.",
            retryable: true,
          },
        }
      : {}),
  };
}

function parseCurrentPublication(input: unknown): CatalogPublicationApplied | null {
  if (!isRecord(input) || typeof input.importId !== "string" || !/^[0-9a-f]{64}$/i.test(input.importId)) return null;
  return { importId: input.importId.toLowerCase() };
}

function parsePublicationResult(input: unknown): Readonly<{ published: number; unpublished: number }> | null {
  if (
    !isRecord(input) ||
    !isRecord(input.summary) ||
    !nonNegativeInteger(input.summary.published) ||
    !nonNegativeInteger(input.summary.unpublished) ||
    !Array.isArray(input.rows)
  ) return null;
  return {
    published: input.summary.published,
    unpublished: input.summary.unpublished,
  };
}

function parsePreparationMutation(
  input: unknown,
  snapshot: ImportSnapshot,
  mappingProfileId: string,
  status: number,
): ImportSnapshotPreparationState | null {
  const proposal = parseCatalogEnrichmentProposal(input);
  if (proposal) {
    if (
      proposal.mappingProfileId !== mappingProfileId ||
      proposal.parseRunId !== snapshot.snapshotId ||
      proposal.parseRunVersion !== snapshot.version
    ) return null;
    return {
      state: "complete",
      mappingProfileId,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      progress: proposal.progress ?? null,
      proposal,
    };
  }
  if (isRecord(input) && input.state === "processing") {
    if (
      input.mappingProfileId !== mappingProfileId ||
      input.parseRunId !== snapshot.snapshotId ||
      input.parseRunVersion !== snapshot.version
    ) return null;
    const progress = parseCatalogEnrichmentProgress(input.progress);
    if (!progress) return null;
    const retryAfterMs = input.retryAfterMs === undefined
      ? undefined
      : positiveInteger(input.retryAfterMs) && input.retryAfterMs <= 5_000
        ? input.retryAfterMs
        : null;
    if (retryAfterMs === null) return null;
    return {
      state: "processing",
      mappingProfileId,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      progress,
      ...(retryAfterMs === undefined ? {} : { retryAfterMs }),
    };
  }
  if (
    status >= 400 &&
    isRecord(input) &&
    typeof input.code === "string" &&
    typeof input.title === "string"
  ) {
    const progress = parseCatalogEnrichmentProgress(input.progress);
    if (!progress || progress.failedBatches === 0) return null;
    return {
      state: "retry_required",
      mappingProfileId,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      progress,
      problem: {
        code: input.code,
        title: input.title,
        retryable: true,
      },
    };
  }
  return null;
}

function parseImportSnapshotMappingState(
  input: unknown,
  snapshot: ImportSnapshot,
): ImportSnapshotMappingState | null {
  if (!isRecord(input) ||
    input.importSnapshotId !== snapshot.snapshotId ||
    input.importSnapshotVersion !== snapshot.version ||
    !isRecord(input.sourceProductIdentityRecommendation)) return null;
  const recommendation = input.sourceProductIdentityRecommendation;
  if (
    !nullableString(recommendation.sourceHeader) ||
    typeof recommendation.recommendation !== "string" ||
    recommendation.recommendation.length === 0 ||
    typeof recommendation.explanation !== "string" ||
    recommendation.explanation.length === 0 ||
    typeof recommendation.example !== "string" ||
    recommendation.example.length === 0
  ) return null;
  const mappingProposal = input.mappingProposal === null
    ? null
    : parseMappingProfileProposal(input.mappingProposal);
  const mappingProfile = input.mappingProfile === null
    ? null
    : parseConfirmedMappingProfile(input.mappingProfile);
  if (
    (input.mappingProposal !== null && !mappingProposal) ||
    (input.mappingProfile !== null && (!mappingProfile || !mappingProfileMatchesSnapshot(mappingProfile, snapshot)))
  ) return null;
  return {
    importSnapshotId: snapshot.snapshotId,
    importSnapshotVersion: snapshot.version,
    sourceProductIdentityRecommendation: {
      sourceHeader: recommendation.sourceHeader as string | null,
      recommendation: recommendation.recommendation,
      explanation: recommendation.explanation,
      example: recommendation.example,
    },
    mappingProposal,
    mappingProfile,
  };
}

function parseMappingProposalOutcome(input: unknown): MappingProfileProposalOutcome | null {
  if (isRecord(input) && "reusedMappingProfile" in input) {
    const profile = parseConfirmedMappingProfile(input.reusedMappingProfile);
    return profile ? { kind: "reused_profile", profile } : null;
  }
  const proposal = parseMappingProfileProposal(input);
  return proposal ? { kind: "proposal", proposal } : null;
}

function mappingProfileMatchesSnapshot(
  profile: HumanConfirmedMappingProfile,
  snapshot: ImportSnapshot,
): boolean {
  return Boolean(
    snapshot.selection &&
    profile.importSnapshot &&
    profile.importSnapshot.snapshotId === snapshot.snapshotId &&
    profile.importSnapshot.version === snapshot.version &&
    profile.importSnapshot.sourceShapeHash === snapshot.selection.sourceShapeHash,
  );
}

function parseTablePreview(input: unknown): ImportSnapshotTablePreview | null {
  if (!isRecord(input) ||
    typeof input.sheetName !== "string" || input.sheetName.length === 0 ||
    !positiveInteger(input.headerRowNumber) ||
    !stringArray(input.headers) ||
    !nonNegativeInteger(input.detectedRowCount)) return null;
  return {
    sheetName: input.sheetName,
    headerRowNumber: input.headerRowNumber,
    headers: input.headers,
    detectedRowCount: input.detectedRowCount,
  };
}

function uploadFileNameHeader(fileName: string): string {
  return /^[\x20-\x7e]+$/.test(fileName)
    ? fileName
    : `zapna-utf8/${encodeURIComponent(fileName)}`;
}

function uploadContentType(file: File): string | null {
  const declared = file.type.trim().toLowerCase();
  if (declared === CSV_CONTENT_TYPE || declared === "application/csv") return CSV_CONTENT_TYPE;
  if (declared === XLSX_CONTENT_TYPE) return XLSX_CONTENT_TYPE;
  const name = file.name.toLowerCase();
  if (name.endsWith(".csv")) return CSV_CONTENT_TYPE;
  if (name.endsWith(".xlsx")) return XLSX_CONTENT_TYPE;
  return null;
}

export function parseImportSnapshot(input: unknown): ImportSnapshot | null {
  if (!isRecord(input) ||
    typeof input.snapshotId !== "string" || input.snapshotId.length === 0 ||
    !positiveInteger(input.version) ||
    (input.state !== "awaiting_table_selection" && input.state !== "ready_for_mapping") ||
    !isRecord(input.scope) || typeof input.scope.storeId !== "string" || typeof input.scope.outletId !== "string" ||
    !isRecord(input.file) || typeof input.file.name !== "string" || typeof input.file.contentType !== "string" || !nonNegativeInteger(input.file.sizeBytes) || typeof input.file.sha256 !== "string" || !isSha256(input.file.sha256) ||
    !isRecord(input.detection) ||
    !Array.isArray(input.detection.tables) ||
    !(typeof input.detection.suggestedSheetName === "string" || input.detection.suggestedSheetName === null) ||
    typeof input.detection.ambiguous !== "boolean") return null;

  const tables: ImportSnapshotTable[] = [];
  for (const value of input.detection.tables) {
    if (!isRecord(value) || typeof value.sheetName !== "string" || value.sheetName.length === 0 || !positiveInteger(value.suggestedHeaderRowNumber) || !stringArray(value.headers) || !nonNegativeInteger(value.detectedRowCount)) return null;
    tables.push({
      sheetName: value.sheetName,
      suggestedHeaderRowNumber: value.suggestedHeaderRowNumber,
      headers: value.headers,
      detectedRowCount: value.detectedRowCount,
    });
  }
  if (tables.length === 0) return null;
  const suggestedSheetName = input.detection.suggestedSheetName;
  if (suggestedSheetName !== null && !tables.some((table) => table.sheetName === suggestedSheetName)) return null;
  if (input.detection.ambiguous && suggestedSheetName !== null) return null;

  const selection = input.selection === undefined ? undefined : parseSelection(input.selection);
  if (input.selection !== undefined && !selection) return null;
  if (input.state === "ready_for_mapping" && !selection) return null;
  if (input.state === "awaiting_table_selection" && selection) return null;

  return {
    snapshotId: input.snapshotId,
    version: input.version,
    state: input.state,
    scope: { storeId: input.scope.storeId, outletId: input.scope.outletId },
    file: {
      name: input.file.name,
      contentType: input.file.contentType,
      sizeBytes: input.file.sizeBytes,
      sha256: input.file.sha256,
    },
    detection: {
      tables,
      suggestedSheetName,
      ambiguous: input.detection.ambiguous,
    },
    ...(selection ? { selection } : {}),
  };
}

function parseSelection(input: unknown): ImportSnapshotSelection | null {
  if (!isRecord(input) || typeof input.sheetName !== "string" || !positiveInteger(input.headerRowNumber) || !stringArray(input.headers) || typeof input.sourceShapeHash !== "string" || !isSha256(input.sourceShapeHash) || !isRecord(input.counts)) return null;
  const counts = input.counts;
  if (!nonNegativeInteger(counts.detected) || !nonNegativeInteger(counts.parseValid) || !nonNegativeInteger(counts.parserError) || counts.parseValid + counts.parserError !== counts.detected) return null;
  return {
    sheetName: input.sheetName,
    headerRowNumber: input.headerRowNumber,
    headers: input.headers,
    sourceShapeHash: input.sourceShapeHash,
    counts: {
      detected: counts.detected,
      parseValid: counts.parseValid,
      parserError: counts.parserError,
    },
  };
}

function responseProblem(payload: unknown, status: number): ImportSnapshotResult<never> {
  if (isRecord(payload) && typeof payload.code === "string" && typeof payload.title === "string") {
    return problemResult(payload.code, payload.title, status >= 500);
  }
  return problemResult("system.dependency_unready", "The inventory import request failed.", status >= 500);
}

function problemResult(code: string, title: string, retryable: boolean): ImportSnapshotResult<never> {
  return { ok: false, problem: { code, title, retryable } };
}

function stringArray(input: unknown): input is string[] {
  return Array.isArray(input) && input.every((value) => typeof value === "string");
}

function positiveInteger(input: unknown): input is number {
  return typeof input === "number" && Number.isSafeInteger(input) && input > 0;
}

function nonNegativeInteger(input: unknown): input is number {
  return typeof input === "number" && Number.isSafeInteger(input) && input >= 0;
}

function nullableString(input: unknown): input is string | null {
  return input === null || typeof input === "string";
}

function isSha256(input: string): boolean {
  return /^sha256:[0-9a-f]{64}$/.test(input);
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function waitForRetry(delayMs: number, signal?: AbortSignal): Promise<void> {
  if (!signal) return new Promise((resolve) => setTimeout(resolve, delayMs));
  if (signal.aborted) return Promise.reject(new DOMException("Aborted", "AbortError"));
  return new Promise<void>((resolve, reject) => {
    const timeout = setTimeout(() => {
      signal.removeEventListener("abort", onAbort);
      resolve();
    }, delayMs);
    const onAbort = () => {
      clearTimeout(timeout);
      reject(new DOMException("Aborted", "AbortError"));
    };
    signal.addEventListener("abort", onAbort, { once: true });
  });
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
