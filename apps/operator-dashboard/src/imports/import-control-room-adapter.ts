import type { OperatorDashboardApiClient, OperatorScope, OperatorApiResult } from "../api-client";
import type {
  ImportControlRoomPort,
  PortResult,
  UploadSummary,
  ParseRunSummary,
  SafeStagedRow,
  MappingRunSummary,
  MappingProfileMutationResult,
  MappingProfileSummary,
  MappingSuggestion,
  ImportRunSummary,
  ImportPreviewPage,
  NormalizedImportRow,
  CommercialConfigurationState,
  ConfiguredCommercialConfigurationState
} from "./import-control-room-port";
import type { components } from "@zapna/api-client-ts";

export type ImportControlRoomAdapterOptions = Readonly<{
  scope: OperatorScope;
  uploadStorageOrigins: ReadonlySet<string>;
  production?: boolean;
  sourceTransfer?: (target: components["schemas"]["TransferTarget"], source: Blob, input: { sizeBytes: number; contentType: string; sha256: string; signal?: AbortSignal }) => Promise<void>;
}>;

export type PublishedConfirmation = Readonly<{
  importRunId: string;
  importRunState: components["schemas"]["CatalogPublishedImportConfirmationResponse"]["import_run_state"];
  confirmationState: components["schemas"]["CatalogPublishedImportConfirmationResponse"]["confirmation_state"];
  applyState?: components["schemas"]["CatalogPublishedImportConfirmationResponse"]["apply_state"];
  projectionState: components["schemas"]["CatalogPublishedImportConfirmationResponse"]["projection_state"];
  version: number;
  applyLedgerId?: string;
  catalogPublishLedgerId?: string;
  counts?: components["schemas"]["CatalogPublishedImportConfirmationResponse"]["counts"];
}>;

export function createImportControlRoomAdapter(api: OperatorDashboardApiClient, options: ImportControlRoomAdapterOptions): ImportControlRoomPort & {
  readPublishedImportConfirmation(input: { importRunId: string; signal?: AbortSignal }): Promise<PortResult<PublishedConfirmation>>;
} {
  const scope = options.scope;
  const result = <T>(response: OperatorApiResult<T>, mapper: (value: T) => unknown, serverVersion = 0): PortResult<any> => {
    if (!response.ok) return { ok: false, problem: { code: response.error.code, title: response.error.title, retryable: response.error.retryable }, serverVersion };
    try {
      return { ok: true, data: mapper(response.data), serverVersion };
    } catch {
      return { ok: false, problem: { code: "contract.incompatible", title: "The server returned an unsupported import projection.", retryable: false }, serverVersion };
    }
  };
  const adapter = {} as Partial<ImportControlRoomPort> & { readPublishedImportConfirmation: (input: { importRunId: string; signal?: AbortSignal }) => Promise<PortResult<PublishedConfirmation>> };

  adapter.createUpload = async (input) => {
    const response = await api.createUpload({ kind: input.importKind, filename: input.filename, contentType: input.contentType, sizeBytes: input.sizeBytes, sha256: input.contentSha256, idempotencyKey: input.idempotencyKey, scope, signal: input.signal });
    if (!response.ok) return result(response, () => { throw new Error(response.error.code); });
    try {
      if (!options.sourceTransfer) throw new Error("source_transfer_required");
      await options.sourceTransfer(response.data.transfer, input.source, { sizeBytes: input.sizeBytes, contentType: input.contentType, sha256: input.contentSha256, signal: input.signal });
      const finalized = await api.finalizeUpload({ uploadId: response.data.upload_id, idempotencyKey: input.idempotencyKey, scope, signal: input.signal });
      if (!finalized.ok) return result(finalized, () => { throw new Error(finalized.error.code); });
      return { ok: true, data: { uploadId: response.data.upload_id, state: mapUploadState(finalized.data.state, finalized.data.scan_state, finalized.data.processing_state) }, serverVersion: 0 };
    } catch (error) {
      if (error instanceof Error && error.message === "contract.incompatible") {
        return {
          ok: false,
          problem: {
            code: "contract.incompatible",
            title: "The server returned an unsupported upload projection.",
            retryable: false
          }
        };
      }
      return { ok: false, problem: { code: error instanceof Error ? error.message : "upload.transfer_failed", title: "The file could not be transferred.", retryable: true } };
    }
  };
  adapter.finalizeUpload = async (input) => result(await api.finalizeUpload({ uploadId: input.uploadId, idempotencyKey: input.idempotencyKey, scope, signal: input.signal }), (data) => ({ uploadId: input.uploadId, state: mapUploadState(data.state, data.scan_state, data.processing_state) } satisfies UploadSummary));
  adapter.readUploadMetadata = async (input) => result(await api.readUploadMetadata({ uploadId: input.uploadId, signal: input.signal, scope }), (data) => ({ uploadId: input.uploadId, state: mapUploadState(data.state, data.scan_state, data.processing_state) } satisfies UploadSummary));
  adapter.createParseRun = async (input) => parseRunResult(await api.createParseRun({ uploadId: input.uploadId, scope, idempotencyKey: input.idempotencyKey, signal: input.signal }));
  adapter.readParseRunSummary = async (input) => parseRunResult(await api.readParseRun({ parseRunId: input.parseRunId, scope, signal: input.signal }));
  adapter.listParseRows = async (input) => result(await api.listParseRows({ parseRunId: input.parseRunId, scope, pageSize: input.pageSize, cursor: input.cursor, signal: input.signal }), (data) => ({ items: data.rows.map(mapStagedRow), nextCursor: data.page.next_cursor || undefined }));
  adapter.createMappingRun = async (input) => result(await api.createMappingRun({ parseRunId: input.parseRunId, mode: input.providerMode, scope, idempotencyKey: input.idempotencyKey, signal: input.signal }), mapMappingRun);
  adapter.readMappingRun = async (input) => result(await api.readMappingRun({ mappingRunId: input.mappingRunId, scope, signal: input.signal }), mapMappingRun);
  adapter.listMappingSuggestions = async (input) => {
    const response = await api.listMappingSuggestions({ mappingRunId: input.mappingRunId, scope, pageSize: input.pageSize, cursor: input.cursor, signal: input.signal });
    const serverVersion = response.ok && positiveSafeInteger(response.data.run_version) ? response.data.run_version : 0;
    return result(response, (data) => {
      if (!positiveSafeInteger(data.run_version) || !Array.isArray(data.suggestions) || !isRecord(data.page)) {
        throw new Error("contract.incompatible");
      }
      const nextCursor = typeof data.page.next_cursor === "string" && data.page.next_cursor !== "" ? data.page.next_cursor : undefined;
      if (data.page.has_more !== Boolean(nextCursor)) throw new Error("contract.incompatible");
      return {
        items: data.suggestions.map((suggestion) => mapSuggestion(suggestion, input.mappingRunId)),
        nextCursor
      };
    }, serverVersion);
  };
  adapter.writeMappingDecision = async (input) => {
    const decision = input.decision.kind === "edit" ? { decision: "edit" as const, editedValue: input.decision.editedValue } : { decision: input.decision.kind };
    const mutation = await api.reviewMappingSuggestion({ suggestionId: input.suggestionId, expectedVersion: input.expectedVersion, scope, idempotencyKey: input.idempotencyKey, signal: input.signal, ...decision });
    if (!mutation.ok) return result(mutation, () => { throw new Error(mutation.error.code); }, input.expectedVersion);
    try {
      const reviewed = mapSuggestion(mutation.data, input.mappingRunId);
      const expectedState = input.decision.kind === "accept" ? "accepted" : input.decision.kind === "edit" ? "edited" : "rejected";
      if (reviewed.suggestionId !== input.suggestionId ||
        reviewed.version !== input.expectedVersion + 1 ||
        reviewed.status !== expectedState) {
        throw new Error("contract.incompatible");
      }
    } catch {
      return {
        ok: false,
        problem: {
          code: "contract.incompatible",
          title: "The server returned an unsupported mapping decision projection.",
          retryable: false
        },
        serverVersion: input.expectedVersion
      };
    }
    return result(await api.readMappingRun({ mappingRunId: input.mappingRunId, scope, signal: input.signal }), mapMappingRun, input.expectedVersion);
  };
  adapter.createMappingProfile = async (input) => mappingProfileResult(await api.createMappingProfile({ mappingRunId: input.mappingRunId, scope, idempotencyKey: input.idempotencyKey, signal: input.signal }), { operation: "create", mappingRunId: input.mappingRunId });
  adapter.readMappingProfile = async (input) => mappingProfileResult(await api.readMappingProfile({ mappingProfileId: input.mappingProfileId, scope, signal: input.signal }), { operation: "read", mappingProfileId: input.mappingProfileId });
  adapter.activateMappingProfile = async (input) => mappingProfileResult(await api.activateMappingProfile({ mappingProfileId: input.mappingProfileId, expectedVersion: input.expectedVersion, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), { operation: "activate", mappingProfileId: input.mappingProfileId, expectedStateVersion: input.expectedVersion });
  adapter.revokeMappingProfile = async (input) => mappingProfileResult(await api.revokeMappingProfile({ mappingProfileId: input.mappingProfileId, expectedVersion: input.expectedVersion, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), { operation: "revoke", mappingProfileId: input.mappingProfileId, expectedStateVersion: input.expectedVersion });
  adapter.createImportRun = async (input) => result(await api.createImportRun({ importRunId: input.importRunId, parseRunId: input.parseRunId, parseRunVersion: input.parseRunVersion, stockMutationMode: input.stockMutationMode, mappingProfile: input.mappingProfile, scope, idempotencyKey: input.idempotencyKey, signal: input.signal }), mapImportRun);
  adapter.readImportRun = async (input) => result(await api.readImportRun({ importRunId: input.importRunId, scope, signal: input.signal }), mapImportRun);
  adapter.validateImportRun = async (input) => result(await api.validateImportRun({ importRunId: input.importRunId, body: input.body, scope, idempotencyKey: input.idempotencyKey, signal: input.signal }), mapImportRun);
  adapter.readImportPreview = async (input) => {
    const preview = await api.readImportPreview({ importRunId: input.importRunId, scope, pageSize: input.pageSize, cursor: input.cursor, signal: input.signal });
    if (!preview.ok) return result(preview, () => { throw new Error(preview.error.code); });
    if (!canonicalUUID(preview.data.import_run_id) ||
      preview.data.import_run_id !== input.importRunId ||
      !Number.isSafeInteger(preview.data.run_version) ||
      preview.data.run_version < 1 ||
      !canonicalHash(preview.data.preview_hash) ||
      !Array.isArray(preview.data.rows) ||
      !preview.data.rows.every(validPreviewRowShape)) {
      return {
        ok: false,
        problem: {
          code: "contract.incompatible",
          title: "The server returned inconsistent row action coordinates.",
          retryable: false
        }
      };
    }
    const coordinates = await Promise.all(preview.data.rows.map((row) => api.readImportRowActionCoordinate({
      importRunId: input.importRunId,
      stagedRowId: row.coordinate.staged_row_id,
      scope,
      signal: input.signal
    })));
    const failed = coordinates.find((coordinate) => !coordinate.ok);
    if (failed && !failed.ok) return result(failed, () => { throw new Error(failed.error.code); });
    try {
      return {
        ok: true,
        data: mapPreview(preview.data, coordinates.map((coordinate) => {
          if (!coordinate.ok) throw new Error("coordinate_unavailable");
          return coordinate.data;
        })),
        serverVersion: 0
      };
    } catch {
      return {
        ok: false,
        problem: {
          code: "contract.incompatible",
          title: "The server returned inconsistent row action coordinates.",
          retryable: false
        }
      };
    }
  };
  adapter.writeImportRowDecision = async (input) => {
    const mutation = await api.writeImportRowDecision({ decisionId: input.decisionId, body: input.body, scope, idempotencyKey: input.idempotencyKey, signal: input.signal });
    if (!mutation.ok) return result(mutation, () => { throw new Error(mutation.error.code); });
    return result(await api.readImportRun({ importRunId: input.importRunId, scope, signal: input.signal }), mapImportRun);
  };
  adapter.approveImportRun = async (input) => result(await api.approveImportRun({ importRunId: input.importRunId, body: input.body, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), (data) => ({ importRunId: data.import_run_id, state: data.state, version: data.run_version } satisfies ImportRunSummary), input.expectedVersion);
  adapter.applyImportRun = async (input) => result(await api.applyImportRun({ importRunId: input.importRunId, body: input.body, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), (data) => ({ importRunId: data.import_run_id, state: data.state, version: data.run_version, identityBindingSetHash: data.identity_binding_set_hash } satisfies ImportRunSummary), input.expectedVersion);
  adapter.repairImportRun = async (input) => result(await api.repairImportRun({ importRunId: input.importRunId, body: input.body, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), (data) => ({ importRunId: data.import_run_id, state: data.state, version: data.run_version } satisfies ImportRunSummary), input.expectedVersion);
  adapter.readPublishedImportResult = async (input) => {
    const confirmation = await adapter.readPublishedImportConfirmation!({ importRunId: input.importRunId, signal: input.signal });
    if (!confirmation.ok || confirmation.data.confirmationState !== "confirmed" || !confirmation.data.catalogPublishLedgerId) return { ok: false, problem: { code: "system.dependency_unready", title: "Publication confirmation is not available yet.", retryable: true } };
    const counts = confirmation.data.counts;
    const publishedListingCount = counts?.observed_current_listings;
    const stockConfirmationCount = counts?.observed_current_stock;
    if (typeof publishedListingCount !== "number" || !Number.isSafeInteger(publishedListingCount) || publishedListingCount < 0 || typeof stockConfirmationCount !== "number" || !Number.isSafeInteger(stockConfirmationCount) || stockConfirmationCount < 0) return { ok: false, problem: { code: "contract.incompatible", title: "Publication counts are not available yet.", retryable: false } };
    return { ok: true, serverVersion: confirmation.data.version, data: { importRunId: input.importRunId, catalogPublishId: confirmation.data.catalogPublishLedgerId, publishedListingCount, stockConfirmationCount } };
  };
  adapter.readCurrentCommercialFacts = async (input) => result(await api.readCurrentCommercialConfiguration({ scope, signal: input.signal }), mapCommercial);
  adapter.activateCommercialConfiguration = async (input) => result(await api.activateCommercialConfiguration({ body: { minimum_order_subtotal_paise: input.minimumOrderSubtotalPaise, delivery_fee_paise: input.deliveryFeePaise, free_delivery_subtotal_threshold_paise: input.freeDeliverySubtotalThresholdPaise, expected_version: input.expectedVersion }, scope, idempotencyKey: input.idempotencyKey, proof: input.stepUpProof, signal: input.signal }), mapConfiguredCommercial, input.expectedVersion);
  adapter.readPublishedImportConfirmation = async (input) => result(await api.readPublishedImportConfirmation({ importRunId: input.importRunId, scope, signal: input.signal }), mapConfirmation);
  return adapter as ImportControlRoomPort & { readPublishedImportConfirmation: (input: { importRunId: string; signal?: AbortSignal }) => Promise<PortResult<PublishedConfirmation>> };
}

type MappingProfileOperationContext =
  | Readonly<{ operation: "create"; mappingRunId: string }>
  | Readonly<{ operation: "read"; mappingProfileId: string }>
  | Readonly<{ operation: "activate"; mappingProfileId: string; expectedStateVersion: number }>
  | Readonly<{ operation: "revoke"; mappingProfileId: string; expectedStateVersion: number }>;

function mappingProfileResult(response: OperatorApiResult<components["schemas"]["MappingProfileMutationResponse"]>, context: MappingProfileOperationContext): PortResult<MappingProfileMutationResult> {
  if (!response.ok) return { ok: false, problem: { code: response.error.code, title: response.error.title, retryable: response.error.retryable }, serverVersion: 0 };
  try {
    const data = mapMappingProfileMutation(response.data);
    if (!validMappingProfileOperation(data, context)) throw new Error("contract.incompatible");
    return { ok: true, data, serverVersion: data.profile.stateVersion };
  } catch {
    return {
      ok: false,
      problem: {
        code: "contract.incompatible",
        title: "The server returned an unsupported mapping profile projection.",
        retryable: false
      },
      serverVersion: 0
    };
  }
}

function parseRunResult(response: OperatorApiResult<components["schemas"]["ImportParseRunSummary"] | components["schemas"]["ImportParseRunCreated"]>): PortResult<ParseRunSummary> {
  if (!response.ok) return { ok: false, problem: { code: response.error.code, title: response.error.title, retryable: response.error.retryable }, serverVersion: 0 };
  try {
    const data = mapParseRun(response.data);
    return { ok: true, data, serverVersion: data.version };
  } catch {
    return {
      ok: false,
      problem: {
        code: "contract.incompatible",
        title: "The server returned an unsupported parse-run projection.",
        retryable: false
      },
      serverVersion: 0
    };
  }
}

function mapUploadState(state: string, scanState: string, processingState: string): UploadSummary["state"] {
  const allowed = new Set<UploadSummary["state"]>([
    "requested",
    "uploaded",
    "finalize_pending",
    "scan_queued",
    "scanning",
    "processing",
    "ready",
    "cancelled",
    "failed_validation",
    "failed_processing",
    "quarantined",
    "deleted"
  ]);
  const scanStates = new Set(["not_required", "queued", "clean", "infected", "failed"]);
  const processingStates = new Set(["not_started", "queued", "in_progress", "blocked_by_policy", "complete", "failed"]);
  if (!allowed.has(state as UploadSummary["state"]) ||
    !scanStates.has(scanState) ||
    !processingStates.has(processingState) ||
    (state === "ready" && (scanState !== "clean" || processingState !== "complete"))) {
    throw new Error("contract.incompatible");
  }
  return state as UploadSummary["state"];
}

function mapParseRun(data: components["schemas"]["ImportParseRunSummary"] | components["schemas"]["ImportParseRunCreated"]): ParseRunSummary {
  const version = data.version;
  if (typeof version !== "number" || !Number.isSafeInteger(version) || version < 1) throw new Error("contract.incompatible");
  return { parseRunId: data.parse_run_id, uploadId: data.upload_id, importKind: data.import_kind, version, state: data.state, ...(typeof (data as any).row_count_staged === "number" ? { stagedRowCount: (data as any).row_count_staged } : {}) };
}

function mapStagedRow(data: components["schemas"]["ImportParseRunRow"]): SafeStagedRow {
  const normalizedValues: Record<string, string> = {};
  for (const [sourceRef, value] of Object.entries(data.normalized_values)) {
    if (/^column:[1-9][0-9]*$/.test(sourceRef) && typeof value === "string") normalizedValues[sourceRef] = value;
  }
  return {
    stagedRowId: data.staged_row_id,
    sourceSheetName: data.source_sheet_name,
    rowNumber: data.source_row_number,
    rowHash: data.row_hash,
    normalizedValues,
    issueCodes: data.parser_errors.map((error) => error.code)
  };
}

function mapMappingProfileMutation(data: components["schemas"]["MappingProfileMutationResponse"]): MappingProfileMutationResult {
  if (!isRecord(data) || !isRecord(data.profile)) throw new Error("contract.incompatible");
  const profile = mapMappingProfile(data.profile);
  const restoredProfile = data.restored_profile === undefined ? undefined : mapMappingProfile(data.restored_profile);
  return { profile, ...(restoredProfile ? { restoredProfile } : {}) };
}

function mapMappingProfile(data: components["schemas"]["MappingProfileResponse"]): MappingProfileSummary {
  if (!canonicalUUID(data.mapping_profile_id) ||
    !canonicalUUID(data.parse_run_id) ||
    !canonicalUUID(data.created_from_run_id) ||
    !mappingImportKinds.has(data.import_kind) ||
    !mappingProfileStates.has(data.state) ||
    !Number.isSafeInteger(data.profile_version) || data.profile_version < 1 ||
    !Number.isSafeInteger(data.state_version) || data.state_version < 1 ||
    !isDateTime(data.created_at) || !isDateTime(data.updated_at)) {
    throw new Error("contract.incompatible");
  }
  if (!isRecord(data.field_map)) throw new Error("contract.incompatible");
  const fieldMap: Record<string, string> = {};
  for (const [target, source] of Object.entries(data.field_map)) {
    if (!mappingTargetFields.has(target) || typeof source !== "string" || !/^column:[1-9][0-9]*$/.test(source)) throw new Error("contract.incompatible");
    fieldMap[target] = source;
  }
  const requiredFields = data.import_kind === "fresh_produce_sheet"
    ? ["display_name", "pack_size", "unit", "selling_price_paise", "stock_quantity"]
    : ["display_name", "selling_price_paise", "stock_quantity"];
  if (Object.keys(fieldMap).length === 0 || requiredFields.some((field) => !Object.prototype.hasOwnProperty.call(fieldMap, field))) throw new Error("contract.incompatible");
  return {
    mappingProfileId: data.mapping_profile_id,
    parseRunId: data.parse_run_id,
    importKind: data.import_kind,
    profileVersion: data.profile_version,
    fieldMap,
    createdFromRunId: data.created_from_run_id,
    state: data.state,
    stateVersion: data.state_version,
    createdAt: data.created_at,
    updatedAt: data.updated_at
  };
}

function validMappingProfileOperation(data: MappingProfileMutationResult, context: MappingProfileOperationContext): boolean {
  const profile = data.profile;
  if (context.operation === "create") {
    return profile.createdFromRunId === context.mappingRunId && profile.state === "approved" && profile.stateVersion === 1;
  }
  if (context.operation === "read") return profile.mappingProfileId === context.mappingProfileId;
  if (profile.mappingProfileId !== context.mappingProfileId || !Number.isSafeInteger(context.expectedStateVersion) || context.expectedStateVersion < 1 || context.expectedStateVersion >= Number.MAX_SAFE_INTEGER) return false;
  if (profile.stateVersion !== context.expectedStateVersion + 1) return false;
  if (context.operation === "activate") {
    return profile.state === "active" && (data.restoredProfile === undefined || data.restoredProfile.importKind === profile.importKind && data.restoredProfile.state === "superseded");
  }
  return profile.state === "revoked" && (data.restoredProfile === undefined || data.restoredProfile.importKind === profile.importKind && data.restoredProfile.state === "active");
}

const mappingProfileStates = new Set<MappingProfileSummary["state"]>([
  "candidate",
  "approved",
  "active",
  "superseded",
  "revoked",
  "expired"
]);

const mappingImportKinds = new Set<MappingProfileSummary["importKind"]>(["stock_sheet", "fresh_produce_sheet"]);

const mappingTargetFields = new Set<string>([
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
]);

const mappingSuggestionTypes = new Set<MappingSuggestion["suggestionType"]>([
  "column_mapping",
  "row_warning",
  "display_name",
  "category",
  "pack_uom"
]);

const mappingSuggestionStates = new Set<MappingSuggestion["status"]>([
  "suggested",
  "accepted",
  "edited",
  "rejected",
  "expired"
]);

const mappingSuggestionProviders = new Set<NonNullable<MappingSuggestion["provider"]>>([
  "none",
  "fake",
  "gemini"
]);

const mappingSuggestionReasons = new Set<string>([
  "header_dictionary_exact_v1",
  "header_dictionary_ambiguous_v1",
  "fresh_produce_mrp_optional_v1",
  "normalized_candidate_v1",
  "parser_warning_v1",
  "provider_header_match_v1",
  "provider_header_ambiguous_v1",
  "provider_row_suspicious_v1",
  "provider_normalized_value_v1"
]);

function isDateTime(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(value) && !Number.isNaN(Date.parse(value));
}

function mapMappingRun(data: components["schemas"]["MappingRunResponse"]): MappingRunSummary {
  const allowedStates = new Set<MappingRunSummary["state"]>([
    "created",
    "deterministic_suggested",
    "provider_pending",
    "provider_suggested",
    "review_ready",
    "failed_schema",
    "failed_provider",
    "rejected_suspicious",
    "cancelled",
    "expired"
  ]);
  if (!allowedStates.has(data.state) || !Number.isSafeInteger(data.state_version) || data.state_version < 1) {
    throw new Error("contract.incompatible");
  }
  return { mappingRunId: data.mapping_run_id, parseRunId: data.parse_run_id, importKind: data.import_kind, state: data.state };
}

function mapSuggestion(data: components["schemas"]["MappingSuggestionResponse"], expectedMappingRunId: string): MappingSuggestion {
  if (!canonicalUUID(data.mapping_run_id) ||
    data.mapping_run_id !== expectedMappingRunId ||
    !canonicalUUID(data.suggestion_id) ||
    !positiveSafeInteger(data.version) ||
    !Number.isSafeInteger(data.confidence) ||
    data.confidence < 0 ||
    data.confidence > 100 ||
    !mappingSuggestionTypes.has(data.suggestion_type) ||
    !mappingSuggestionStates.has(data.review_state) ||
    !mappingSuggestionProviders.has(data.provider_key) ||
    !mappingSuggestionReasons.has(data.reason_code) ||
    (data.target_field !== undefined && !mappingTargetFields.has(data.target_field)) ||
    (data.provider_key === "none" ? data.provider_result_hash !== undefined : !canonicalHash(data.provider_result_hash))) {
    throw new Error("contract.incompatible");
  }
  const columnSource = /^column:[1-9][0-9]*$/.test(data.source_ref);
  const rowSource = /^row:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(data.source_ref);
  const suggestedValue = data.suggested_value;
  const normalizedValue = typeof suggestedValue === "string" && suggestedValue.trim() !== "" && suggestedValue.length <= 512;
  const validTypedShape =
    (data.suggestion_type === "column_mapping" && columnSource && data.target_field !== undefined && suggestedValue === undefined) ||
    (data.suggestion_type === "row_warning" && rowSource && data.target_field === undefined && suggestedValue === undefined) ||
    (data.suggestion_type === "display_name" && rowSource && data.target_field === "display_name" && normalizedValue) ||
    (data.suggestion_type === "category" && rowSource && data.target_field === "category" && normalizedValue) ||
    (data.suggestion_type === "pack_uom" && rowSource && (data.target_field === "pack_size" || data.target_field === "unit") && normalizedValue);
  if (!validTypedShape) throw new Error("contract.incompatible");
  return {
    mappingRunId: data.mapping_run_id,
    suggestionId: data.suggestion_id,
    version: data.version,
    suggestionType: data.suggestion_type,
    sourceRef: data.source_ref,
    ...(data.target_field ? { targetField: data.target_field } : {}),
    ...(suggestedValue ? { suggestedValue } : {}),
    confidence: data.confidence,
    reasonCode: data.reason_code,
    status: data.review_state,
    provider: data.provider_key
  };
}

function mapImportRun(data: components["schemas"]["CatalogImportRunResponse"]): ImportRunSummary {
  return {
    importRunId: data.import_run_id,
    state: data.state,
    version: data.version,
    ...(data.parse_run_id !== undefined ? { parseRunId: data.parse_run_id } : {}),
    ...(data.parse_run_version !== undefined ? { parseRunVersion: data.parse_run_version } : {}),
    ...(data.mapping_profile !== undefined ? { mappingProfile: data.mapping_profile } : {}),
    ...(data.stock_mutation_mode !== undefined ? { stockMutationMode: data.stock_mutation_mode } : {}),
    ...(data.preview_hash ? { previewHash: data.preview_hash } : {}),
    ...(data.approved_decision_set_hash ? { approvedDecisionSetHash: data.approved_decision_set_hash } : {}),
    ...(data.identity_binding_set_hash ? { identityBindingSetHash: data.identity_binding_set_hash } : {}),
    ...(data.action_coordinates ? { actionCoordinates: data.action_coordinates } : {})
  };
}

function mapPreview(
  data: components["schemas"]["CatalogImportPreviewResponse"],
  coordinates: readonly components["schemas"]["CatalogImportRowActionCoordinateResponse"][]
): ImportPreviewPage {
  if (coordinates.length !== data.rows.length) throw new Error("coordinate_count_mismatch");
  const decisionIds = new Set<string>();
  return {
    importRunId: data.import_run_id,
    previewHash: data.preview_hash,
    nextCursor: data.page.next_cursor || undefined,
    items: data.rows.map((row, index) => {
      const coordinate = coordinates[index];
      if (!coordinate ||
        !canonicalUUID(data.import_run_id) ||
        !canonicalUUID(row.coordinate.staged_row_id) ||
        !canonicalUUID(coordinate.decision_id) ||
        !canonicalUUID(coordinate.import_run_id) ||
        !canonicalUUID(coordinate.staged_row_id) ||
        coordinate.import_run_id !== data.import_run_id ||
        coordinate.staged_row_id !== row.coordinate.staged_row_id ||
        !Number.isSafeInteger(coordinate.run_version) ||
        coordinate.run_version < 1 ||
        coordinate.run_version !== data.run_version ||
        !Number.isSafeInteger(coordinate.decision_version) ||
        coordinate.decision_version < 1 ||
        coordinate.decision_version !== row.decision_version ||
        decisionIds.has(coordinate.decision_id)) {
        throw new Error("coordinate_mismatch");
      }
      decisionIds.add(coordinate.decision_id);
      return {
        decisionId: coordinate.decision_id,
        stagedRowId: coordinate.staged_row_id,
        runVersion: coordinate.run_version,
        decisionVersion: coordinate.decision_version,
        rowNumber: row.coordinate.source_row_number,
        decision: row.decision,
        issueCodes: row.issues,
        normalizedRow: normalizedRow(row.candidate.fields)
      };
    })
  };
}

function canonicalUUID(value: string): boolean {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

function canonicalHash(value: unknown): value is string {
  return typeof value === "string" && /^sha256:[0-9a-f]{64}$/.test(value);
}

function positiveSafeInteger(value: unknown): value is number {
  return Number.isSafeInteger(value) && Number(value) >= 1;
}

function validPreviewRowShape(input: unknown): boolean {
  if (!isRecord(input) || !isRecord(input.coordinate)) return false;
  return canonicalUUIDValue(input.coordinate.staged_row_id) &&
    Number.isSafeInteger(input.decision_version) &&
    Number(input.decision_version) > 0;
}

function canonicalUUIDValue(value: unknown): value is string {
  return typeof value === "string" && canonicalUUID(value);
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function normalizedRow(fields: Record<string, string>): NormalizedImportRow | undefined {
  const price = Number(fields.selling_price_paise ?? "");
  const stock = Number(fields.stock_quantity ?? "");
  if (!fields.display_name || !fields.item_code || !fields.pack_size || !fields.unit || !fields.category || !Number.isSafeInteger(price) || !Number.isSafeInteger(stock)) return undefined;
  return { catalogKind: fields.catalog_kind === "fresh_produce" ? "fresh_produce" : "packaged", itemCode: fields.item_code, productName: fields.display_name, fixedPack: fields.pack_size, unitOfMeasure: fields.unit, category: fields.category, sellingPricePaise: price, integerPackStock: stock, ...(fields.mrp_paise ? { mrpPaise: Number(fields.mrp_paise) } : {}), ...(fields.barcode ? { barcodeOrPlu: fields.barcode } : {}), ...(fields.brand ? { brand: fields.brand } : {}) };
}

function mapCommercial(data: components["schemas"]["CommercialConfigurationCurrentResponse"]): CommercialConfigurationState {
  if (typeof data.configured !== "boolean") throw new Error("contract.incompatible");
  if (data.configured === false && data.version === 0 &&
    !Object.prototype.hasOwnProperty.call(data, "minimum_order_subtotal_paise") &&
    !Object.prototype.hasOwnProperty.call(data, "delivery_fee_paise") &&
    !Object.prototype.hasOwnProperty.call(data, "free_delivery_subtotal_threshold_paise")) {
    return { configured: false, version: 0 };
  }
  if (data.configured === true) return mapConfiguredCommercial(data);
  throw new Error("contract.incompatible");
}

function mapConfiguredCommercial(data: {
  version: number;
  minimum_order_subtotal_paise?: number;
  delivery_fee_paise?: number;
  free_delivery_subtotal_threshold_paise?: number;
}): ConfiguredCommercialConfigurationState {
  const version = data.version;
  const minimumOrderSubtotalPaise = data.minimum_order_subtotal_paise;
  const deliveryFeePaise = data.delivery_fee_paise;
  const freeDeliverySubtotalThresholdPaise = data.free_delivery_subtotal_threshold_paise;
  if (Number.isSafeInteger(version) && version > 0 &&
    typeof minimumOrderSubtotalPaise === "number" && Number.isSafeInteger(minimumOrderSubtotalPaise) && minimumOrderSubtotalPaise > 0 &&
    typeof deliveryFeePaise === "number" && Number.isSafeInteger(deliveryFeePaise) && deliveryFeePaise >= 0 &&
    typeof freeDeliverySubtotalThresholdPaise === "number" && Number.isSafeInteger(freeDeliverySubtotalThresholdPaise) && freeDeliverySubtotalThresholdPaise >= 0) {
    return {
      configured: true,
      version,
      minimumOrderSubtotalPaise,
      deliveryFeePaise,
      freeDeliverySubtotalThresholdPaise
    };
  }
  throw new Error("contract.incompatible");
}

function mapConfirmation(data: components["schemas"]["CatalogPublishedImportConfirmationResponse"]): PublishedConfirmation {
  const importRunStates = new Set(["created", "validating", "preview_ready", "review_in_progress", "approved", "applying", "applied", "validation_failed", "approval_revoked", "apply_failed", "repair_required", "cancelled", "superseded"]);
  const applyStates = new Set(["pending", "approval_revoked", "applied", "failed", "repair_required", "rolled_forward"]);
  const projectionStates = new Set(["not_observed", "current", "partially_superseded", "superseded"]);
  const confirmationStates = new Set(["not_applied", "pending", "confirmed", "failed", "repair_required"]);
  const applyState = (data.apply_state as string | null | undefined) ?? undefined;
  const counts = (data.counts as components["schemas"]["CatalogPublishedImportConfirmationCounts"] | null | undefined) ?? undefined;
  if (typeof data.import_run_id !== "string" || data.import_run_id.trim() === "" || !Number.isSafeInteger(data.version) || data.version < 1 || !importRunStates.has(data.import_run_state) || (applyState !== undefined && !applyStates.has(applyState)) || !projectionStates.has(data.projection_state) || !confirmationStates.has(data.confirmation_state) || (counts !== undefined && !validCounts(counts, false))) throw new Error("contract.incompatible");
  const hasApplyLedger = typeof data.apply_ledger_id === "string" && data.apply_ledger_id.trim() !== "";
  const hasPublishLedger = typeof data.catalog_publish_ledger_id === "string" && data.catalog_publish_ledger_id.trim() !== "";
  if (data.confirmation_state === "not_applied") {
    if (data.import_run_state === "approval_revoked") {
      if (!hasApplyLedger || hasPublishLedger || applyState !== "approval_revoked" || counts !== undefined || data.projection_state !== "not_observed") throw new Error("contract.incompatible");
    } else if (!["created", "validating", "preview_ready", "review_in_progress", "validation_failed", "cancelled", "superseded"].includes(data.import_run_state) || hasApplyLedger || hasPublishLedger || applyState !== undefined || counts !== undefined || data.projection_state !== "not_observed") throw new Error("contract.incompatible");
  } else if (data.confirmation_state === "pending") {
    if (!["approved", "applying"].includes(data.import_run_state) || applyState !== "pending" || hasApplyLedger || hasPublishLedger || data.projection_state !== "not_observed") throw new Error("contract.incompatible");
  } else if (data.confirmation_state === "confirmed") {
    if (data.import_run_state !== "applied" || !["applied", "rolled_forward"].includes(applyState ?? "") || !hasApplyLedger || !hasPublishLedger || data.projection_state === "not_observed" || !counts || !validCounts(counts, true)) throw new Error("contract.incompatible");
  } else if (data.confirmation_state === "failed") {
    if (data.import_run_state !== "apply_failed" || applyState !== "failed" || !hasApplyLedger || hasPublishLedger || data.projection_state === "not_observed") throw new Error("contract.incompatible");
  } else if (data.import_run_state !== "repair_required" || applyState !== "repair_required" || !hasApplyLedger || hasPublishLedger || data.projection_state === "not_observed") throw new Error("contract.incompatible");
  return { importRunId: data.import_run_id, importRunState: data.import_run_state, confirmationState: data.confirmation_state, ...(applyState ? { applyState: applyState as PublishedConfirmation["applyState"] } : {}), projectionState: data.projection_state, version: data.version, ...(data.apply_ledger_id ? { applyLedgerId: data.apply_ledger_id } : {}), ...(data.catalog_publish_ledger_id ? { catalogPublishLedgerId: data.catalog_publish_ledger_id } : {}), ...(counts ? { counts } : {}) };
}

const confirmationCountFields = ["approved_rows", "created_products", "updated_listings", "updated_stock", "expected_published_listings", "expected_published_stock", "observed_current_listings", "observed_current_stock", "stock_rebase_exceptions"] as const;

function validCounts(value: components["schemas"]["CatalogPublishedImportConfirmationCounts"], requireAll: boolean): boolean {
  const record = value as Record<string, unknown>;
  if (Object.keys(record).some((key) => !(confirmationCountFields as readonly string[]).includes(key))) return false;
  if (requireAll && confirmationCountFields.some((key) => !Object.prototype.hasOwnProperty.call(record, key))) return false;
  return confirmationCountFields.every((key) => !Object.prototype.hasOwnProperty.call(record, key) || typeof record[key] === "number" && Number.isSafeInteger(record[key]) && (record[key] as number) >= 0);
}
