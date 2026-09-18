import type { OperatorAuthMode } from "../config/operator-runtime-config";
import {
  parseCatalogEnrichmentAcceptance,
  parseCatalogEnrichmentProgress,
  parseCatalogEnrichmentProposal,
} from "./catalog-enrichment";
import {
  MAPPING_TARGET_FIELDS,
  type HumanConfirmedMappingProfile,
  type MappingDecision,
  type MappingSample,
  type MappingProfileProposal,
  type MappingProfileProposalOutcome,
  type MappingProfileReviewPort,
  type MappingProfileReviewResult,
  type MappingReviewRow,
  type MappingTargetField,
  type OwnerImportSessionState,
} from "./mapping-profile-review";

export function createMappingProfileReviewClient(options: Readonly<{
  authMode: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof: (signal?: AbortSignal) => Promise<string>;
  fetch?: typeof globalThis.fetch;
}>): MappingProfileReviewPort {
  const fetchImpl = options.fetch ?? globalThis.fetch;

  async function request<T>(path: string, body: unknown, parse: (value: unknown) => T | null, signal?: AbortSignal): Promise<MappingProfileReviewResult<T>> {
    try {
      const proof = await options.deviceBindingProof(signal);
      if (typeof proof !== "string" || proof.trim() === "") {
        return { ok: false, problem: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const headers = new Headers({
        "content-type": "application/json",
        "X-Zapna-Client-Surface": "operator_web",
        "X-Device-Binding-Proof": proof.trim()
      });
      if (options.authMode === "bearer") {
        if (!options.authToken) throw new Error("bearer_auth_token_provider_required");
        const token = await options.authToken();
        if (!token) return { ok: false, problem: { code: "auth.session_required", title: "The operator session is unavailable.", retryable: false } };
        headers.set("authorization", `Bearer ${token}`);
      }
      const response = await fetchImpl(path, {
        method: "POST",
        headers,
        body: JSON.stringify(body),
        credentials: options.authMode === "cookie" ? "include" : "omit",
        signal
      });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return problem(payload, response.status);
      const parsed = parse(payload);
      if (!parsed) return { ok: false, problem: { code: "contract.incompatible", title: "The mapping review response is not usable.", retryable: false } };
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The mapping review service is unavailable.", retryable: true } };
    }
  }

  async function resumeOwnerImportSession(input: Parameters<MappingProfileReviewPort["resume"]>[0]): Promise<MappingProfileReviewResult<OwnerImportSessionState | null>> {
    try {
      const proof = await options.deviceBindingProof(input.signal);
      if (typeof proof !== "string" || proof.trim() === "") {
        return { ok: false, problem: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const headers = new Headers({
        "X-Zapna-Client-Surface": "operator_web",
        "X-Device-Binding-Proof": proof.trim(),
      });
      if (options.authMode === "bearer") {
        if (!options.authToken) throw new Error("bearer_auth_token_provider_required");
        const token = await options.authToken();
        if (!token) return { ok: false, problem: { code: "auth.session_required", title: "The operator session is unavailable.", retryable: false } };
        headers.set("authorization", `Bearer ${token}`);
      }
      const query = new URLSearchParams({
        parseRunId: input.parseRunId,
        parseRunVersion: String(input.parseRunVersion),
      });
      const response = await fetchImpl(
        `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/owner-import-session?${query}`,
        {
          method: "GET",
          headers,
          credentials: options.authMode === "cookie" ? "include" : "omit",
          signal: input.signal,
        },
      );
      const payload = await response.json().catch(() => null) as unknown;
      if (response.status === 404 && isRecord(payload) && payload.code === "catalog.owner_import_session_not_found") {
        return { ok: true, data: null };
      }
      if (!response.ok) return problem(payload, response.status);
      const parsed = parseOwnerImportSession(payload);
      if (!parsed || parsed.parseRunId !== input.parseRunId || parsed.parseRunVersion !== input.parseRunVersion) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The saved import setup response is not usable.", retryable: false } };
      }
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The saved import setup is unavailable.", retryable: true } };
    }
  }

  return {
    saveDraft: (input) => request(
      `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/owner-import-session/mapping-draft`,
      {
        parseRunId: input.parseRunId,
        parseRunVersion: input.parseRunVersion,
        sheetName: input.sample.sheetName,
        headerRowNumber: input.sample.headerRowNumber,
        headers: input.sample.headers,
        rows: input.sample.rows,
        sourceProductIdentity: input.sample.sourceProductIdentity,
      },
      parseMappingSample,
      input.signal,
    ),
    propose: (input) => request(
      `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/mapping-profile-proposals`,
      {
        aiSampleDisclosureAcknowledged: input.aiSampleDisclosureAcknowledged,
        ...(input.parseRunId && input.parseRunVersion ? {
          parseRunId: input.parseRunId,
          parseRunVersion: input.parseRunVersion,
        } : {}),
        sheetName: input.sample.sheetName,
        headerRowNumber: input.sample.headerRowNumber,
        headers: input.sample.headers,
        rows: input.sample.rows,
        sourceProductIdentity: input.sample.sourceProductIdentity
      },
      parseProposalOutcome,
      input.signal
    ),
    resume: resumeOwnerImportSession,
    confirm: (input) => request(
      `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/mapping-profiles`,
      {
        proposalId: input.proposalId,
        humanConfirmed: input.humanConfirmed,
        mappings: input.mappings
      },
      parseConfirmedMappingProfile,
      input.signal
    )
  };
}

function parseOwnerImportSession(input: unknown): OwnerImportSessionState | null {
  if (!isRecord(input) || typeof input.parseRunId !== "string" || !positiveInteger(input.parseRunVersion)) return null;
  const mappingDraft = input.mappingDraft === null || input.mappingDraft === undefined ? null : parseMappingSample(input.mappingDraft);
  const mappingProposal = input.mappingProposal === null ? null : parseMappingProfileProposal(input.mappingProposal);
  const mappingProfile = input.mappingProfile === null ? null : parseConfirmedMappingProfile(input.mappingProfile);
  const enrichmentProposal = input.enrichmentProposal === null ? null : parseCatalogEnrichmentProposal(input.enrichmentProposal);
  const enrichmentReview = input.enrichmentReview === null ? null : parseCatalogEnrichmentAcceptance(input.enrichmentReview);
  const enrichmentProgress = input.enrichmentProgress === null || input.enrichmentProgress === undefined
    ? null
    : parseCatalogEnrichmentProgress(input.enrichmentProgress);
  const currentPublication = input.currentPublication === null || input.currentPublication === undefined
    ? null
    : parseCurrentPublication(input.currentPublication);
  if (
    (input.mappingDraft !== null && input.mappingDraft !== undefined && !mappingDraft) ||
    (input.mappingProposal !== null && !mappingProposal) ||
    (input.mappingProfile !== null && !mappingProfile) ||
    (input.enrichmentProposal !== null && !enrichmentProposal) ||
    (input.enrichmentReview !== null && !enrichmentReview) ||
    (input.enrichmentProgress !== null && input.enrichmentProgress !== undefined && !enrichmentProgress) ||
    (input.currentPublication !== null && input.currentPublication !== undefined && !currentPublication)
  ) return null;
  return {
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    mappingDraft,
    mappingProposal,
    mappingProfile,
    enrichmentProposal,
    enrichmentReview,
    enrichmentProgress,
    currentPublication,
  };
}

function parseMappingSample(input: unknown): MappingSample | null {
  if (!isRecord(input) || typeof input.sheetName !== "string" || !positiveInteger(input.headerRowNumber)) return null;
  if (!Array.isArray(input.headers)) return null;
  const headers = input.headers;
  if (headers.length === 0 || !headers.every((header) => typeof header === "string" && header.length > 0)) return null;
  if (!Array.isArray(input.rows)) return null;
  const rows = input.rows;
  if (rows.length === 0 || rows.length > 100) return null;
  if (!rows.every((row) => Array.isArray(row) && row.length === headers.length && row.every((value) => typeof value === "string"))) return null;
  if (typeof input.sourceProductIdentity !== "string" || !headers.includes(input.sourceProductIdentity)) return null;
  return {
    sheetName: input.sheetName,
    headerRowNumber: input.headerRowNumber,
    headers: headers as string[],
    rows: rows as string[][],
    sourceProductIdentity: input.sourceProductIdentity,
  };
}

function parseCurrentPublication(input: unknown): OwnerImportSessionState["currentPublication"] {
  if (!isRecord(input) || typeof input.importId !== "string" || !/^[0-9a-f]{64}$/i.test(input.importId)) return null;
  return { importId: input.importId };
}

function parseProposalOutcome(input: unknown): MappingProfileProposalOutcome | null {
  if (isRecord(input) && "reusedMappingProfile" in input) {
    const profile = parseConfirmedMappingProfile(input.reusedMappingProfile);
    return profile ? { kind: "reused_profile", profile } : null;
  }
  const proposal = parseMappingProfileProposal(input);
  return proposal ? { kind: "proposal", proposal } : null;
}

export function parseMappingProfileProposal(input: unknown): MappingProfileProposal | null {
  if (!isRecord(input) || typeof input.proposalId !== "string" || !Array.isArray(input.mappingRows) || !isRecord(input.sourceProductIdentity)) return null;
  const mappingRows: MappingReviewRow[] = [];
  for (const row of input.mappingRows) {
    const parsed = parseMappingRow(row);
    if (!parsed) return null;
    mappingRows.push(parsed);
  }
  const identity = input.sourceProductIdentity;
  if (typeof identity.sourceHeader !== "string" || identity.sourceHeader.length === 0 || (identity.recommendedSourceHeader !== null && typeof identity.recommendedSourceHeader !== "string") || typeof identity.recommendation !== "string" || typeof identity.explanation !== "string" || typeof identity.example !== "string") return null;
  return {
    proposalId: input.proposalId,
    mappingRows,
    sourceProductIdentity: {
      sourceHeader: identity.sourceHeader,
      recommendedSourceHeader: identity.recommendedSourceHeader as string | null,
      recommendation: identity.recommendation,
      explanation: identity.explanation,
      example: identity.example
    }
  };
}

function parseMappingRow(input: unknown): MappingReviewRow | null {
  if (!isRecord(input) || typeof input.sourceHeader !== "string" || !Array.isArray(input.examples) || !input.examples.every((value) => typeof value === "string") || typeof input.valueShape !== "string" || !validTarget(input.suggestedField) || !validTarget(input.providerSuggestedField) || typeof input.explanation !== "string" || (input.providerExplanation !== null && typeof input.providerExplanation !== "string") || typeof input.needsReview !== "boolean" || typeof input.canIgnore !== "boolean") return null;
  return {
    sourceHeader: input.sourceHeader,
    examples: input.examples as string[],
    valueShape: input.valueShape,
    suggestedField: input.suggestedField as MappingTargetField | null,
    providerSuggestedField: input.providerSuggestedField as MappingTargetField | null,
    explanation: input.explanation,
    providerExplanation: input.providerExplanation as string | null,
    needsReview: input.needsReview,
    canIgnore: input.canIgnore
  };
}

export function parseConfirmedMappingProfile(input: unknown): HumanConfirmedMappingProfile | null {
  if (!isRecord(input) || typeof input.mappingProfileId !== "string" || !positiveInteger(input.profileVersion) || input.confirmationState !== "human_confirmed" || !isRecord(input.sourceShape) || !isRecord(input.sourceProductIdentity) || typeof input.sourceProductIdentity.sourceHeader !== "string" || !["item_code", "barcode", "source_field"].includes(String(input.sourceProductIdentity.mappedFact)) || !Array.isArray(input.mappings)) return null;
  const sourceShape = input.sourceShape;
  if (typeof sourceShape.sheetName !== "string" || !positiveInteger(sourceShape.headerRowNumber) || !Array.isArray(sourceShape.headers) || sourceShape.headers.length === 0 || !sourceShape.headers.every((header) => typeof header === "string" && header.length > 0)) return null;
  const mappings: Array<MappingDecision & { ignored: boolean }> = [];
  for (const raw of input.mappings) {
    if (!isRecord(raw) || typeof raw.sourceHeader !== "string" || !validTarget(raw.targetField) || typeof raw.ignored !== "boolean") return null;
    mappings.push({ sourceHeader: raw.sourceHeader, targetField: raw.targetField as MappingTargetField | null, ignored: raw.ignored });
  }
  const importSnapshot = input.importSnapshot === undefined
    ? undefined
    : parseImportSnapshotBinding(input.importSnapshot);
  if (input.importSnapshot !== undefined && !importSnapshot) return null;
  return {
    mappingProfileId: input.mappingProfileId,
    profileVersion: input.profileVersion,
    confirmationState: "human_confirmed",
    ...(importSnapshot ? { importSnapshot } : {}),
    sourceShape: {
      sheetName: sourceShape.sheetName,
      headerRowNumber: sourceShape.headerRowNumber,
      headers: sourceShape.headers as string[]
    },
    sourceProductIdentity: {
      sourceHeader: input.sourceProductIdentity.sourceHeader,
      mappedFact: input.sourceProductIdentity.mappedFact as "item_code" | "barcode" | "source_field"
    },
    mappings
  };
}

function parseImportSnapshotBinding(input: unknown): HumanConfirmedMappingProfile["importSnapshot"] | null {
  if (!isRecord(input) ||
    typeof input.snapshotId !== "string" || input.snapshotId.length === 0 ||
    !positiveInteger(input.version) ||
    typeof input.sourceShapeHash !== "string" || !/^sha256:[0-9a-f]{64}$/.test(input.sourceShapeHash)) return null;
  return {
    snapshotId: input.snapshotId,
    version: input.version,
    sourceShapeHash: input.sourceShapeHash,
  };
}

function validTarget(value: unknown): value is MappingTargetField | null {
  return value === null || (typeof value === "string" && (MAPPING_TARGET_FIELDS as readonly string[]).includes(value));
}

function problem(payload: unknown, status: number): MappingProfileReviewResult<never> {
  if (isRecord(payload) && typeof payload.code === "string" && typeof payload.title === "string") {
    return { ok: false, problem: { code: payload.code, title: payload.title, retryable: status >= 500 } };
  }
  return { ok: false, problem: { code: "system.dependency_unready", title: "The mapping review request failed.", retryable: status >= 500 } };
}

function positiveInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
