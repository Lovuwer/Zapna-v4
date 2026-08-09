import type { components } from "@zapna/api-client-ts";

export const IMPORT_CONTROL_ROOM_PORT_METHODS = [
  "createUpload",
  "finalizeUpload",
  "readUploadMetadata",
  "createParseRun",
  "readParseRunSummary",
  "listParseRows",
  "createMappingRun",
  "readMappingRun",
  "listMappingSuggestions",
  "writeMappingDecision",
  "createMappingProfile",
  "readMappingProfile",
  "activateMappingProfile",
  "revokeMappingProfile",
  "createImportRun",
  "readImportRun",
  "validateImportRun",
  "readImportPreview",
  "writeImportRowDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "readPublishedImportResult",
  "readCurrentCommercialFacts",
  "activateCommercialConfiguration"
] as const;

export type ImportControlRoomPortMethod = typeof IMPORT_CONTROL_ROOM_PORT_METHODS[number];
export type ImportKind = "stock_sheet" | "fresh_produce_sheet";
export type MappingProviderMode = "deterministic_only" | "provider_if_available";
export type MappingSuggestionStatus = "suggested" | "accepted" | "edited" | "rejected" | "expired";
export type MappingDecision =
  | { readonly kind: "accept" }
  | { readonly kind: "reject" }
  | {
      readonly kind: "edit";
      readonly targetField: MappingTargetField;
      readonly editedValue: string;
    };
export type ImportRowDecision = "accept" | "edit_accept" | "reject" | "hold";
export type ImportRepairCommand = "retry_apply" | "restore_approved_preview";

export type BackendProblem = {
  readonly code: string;
  readonly title: string;
  readonly detail?: string;
  readonly retryable: boolean;
  readonly retryAfterSeconds?: number;
};

export type PortResult<T> =
  | { readonly ok: true; readonly data: T; readonly serverVersion: number }
  | { readonly ok: false; readonly problem: BackendProblem; readonly serverVersion?: number };

export type ServerIssuedStepUpProof = {
  readonly opaqueProof: string;
  readonly action: string;
  readonly actorReference: string;
  readonly scopeReference: string;
  readonly targetHash: string;
  readonly expectedVersion: number;
  readonly expiresAt: string;
};

type RequestControl = { readonly signal?: AbortSignal };
type IdempotentMutationControl = RequestControl & {
  readonly idempotencyKey: string;
};
type VersionedMutationControl = IdempotentMutationControl & {
  readonly expectedVersion: number;
};
type ProtectedMutationControl = VersionedMutationControl & {
  readonly stepUpProof: ServerIssuedStepUpProof;
};
type PageRequest = RequestControl & {
  readonly pageSize: number;
  readonly cursor?: string;
};

export type UploadSummary = {
  readonly uploadId: string;
  readonly state:
    | "requested"
    | "uploaded"
    | "finalize_pending"
    | "scan_queued"
    | "scanning"
    | "processing"
    | "ready"
    | "cancelled"
    | "failed_validation"
    | "failed_processing"
    | "quarantined"
    | "deleted";
};
export type ParseRunSummary = {
  readonly parseRunId: string;
  readonly uploadId: string;
  readonly importKind: ImportKind;
  readonly version: number;
  readonly state:
    | "created"
    | "upload_verified"
    | "parsing"
    | "staged"
    | "failed_upload_not_ready"
    | "failed_unsafe_file"
    | "failed_parser_error"
    | "cancelled"
    | "superseded";
  readonly stagedRowCount?: number;
};
export type SafeStagedRow = {
  readonly stagedRowId: string;
  readonly sourceSheetName: string;
  readonly rowNumber: number;
  readonly rowHash: string;
  /** Safe server projection keyed only by canonical column:N references. */
  readonly normalizedValues: Readonly<Record<string, string>>;
  readonly issueCodes: readonly string[];
};
export type MappingRunSummary = {
  readonly mappingRunId: string;
  readonly parseRunId: string;
  readonly importKind: ImportKind;
  readonly state:
    | "created"
    | "deterministic_suggested"
    | "provider_pending"
    | "provider_suggested"
    | "review_ready"
    | "failed_schema"
    | "failed_provider"
    | "rejected_suspicious"
    | "cancelled"
    | "expired";
};
export type MappingProfileState = "candidate" | "approved" | "active" | "superseded" | "revoked" | "expired";
export type MappingProfileFieldMap = Readonly<Partial<Record<MappingTargetField, string>>>;
export type MappingProfileSummary = {
  readonly mappingProfileId: string;
  readonly parseRunId: string;
  readonly importKind: ImportKind;
  readonly profileVersion: number;
  readonly fieldMap: MappingProfileFieldMap;
  readonly createdFromRunId: string;
  readonly state: MappingProfileState;
  readonly stateVersion: number;
  readonly createdAt: string;
  readonly updatedAt: string;
};
export type MappingProfileMutationResult = {
  readonly profile: MappingProfileSummary;
  readonly restoredProfile?: MappingProfileSummary;
};
export type MappingSuggestion = {
  readonly mappingRunId: string;
  readonly suggestionId: string;
  readonly version: number;
  readonly suggestionType: "column_mapping" | "row_warning" | "display_name" | "category" | "pack_uom";
  readonly sourceRef: string;
  readonly targetField?: MappingTargetField;
  readonly suggestedValue?: string;
  readonly editedValue?: string;
  readonly confidence: number;
  readonly reasonCode: string;
  readonly status: MappingSuggestionStatus;
  readonly provider?: "none" | "fake" | "gemini";
};
export type MappingTargetField =
  | "display_name"
  | "item_code"
  | "barcode"
  | "brand"
  | "category"
  | "pack_size"
  | "unit"
  | "mrp_paise"
  | "selling_price_paise"
  | "stock_quantity"
  | "tax_hints"
  | "active_marker"
  | "image_reference";
export type ImportRunState =
  | "created"
  | "validating"
  | "preview_ready"
  | "review_in_progress"
  | "approved"
  | "applying"
  | "applied"
  | "validation_failed"
  | "approval_revoked"
  | "apply_failed"
  | "repair_required"
  | "cancelled"
  | "superseded";
export type ImportRunSummary = {
  readonly importRunId: string;
  readonly state: ImportRunState;
  readonly version: number;
  /** Server-owned validation coordinates; never derive these from staged rows. */
  readonly parseRunId?: string;
  readonly parseRunVersion?: number;
  readonly mappingProfile?: components["schemas"]["CatalogImportMappingProfileBinding"];
  readonly stockMutationMode?: "apply_stock" | "catalog_only";
  readonly previewHash?: string;
  readonly approvedDecisionSetHash?: string;
  readonly identityBindingSetHash?: string;
  readonly actionCoordinates?: components["schemas"]["CatalogImportActionCoordinates"];
};
export type NormalizedImportRow = {
  readonly catalogKind: "packaged" | "fresh_produce";
  readonly itemCode: string;
  readonly productName: string;
  readonly fixedPack: string;
  readonly unitOfMeasure: string;
  readonly category: string;
  readonly sellingPricePaise: number;
  readonly integerPackStock: number;
  readonly mrpPaise?: number;
  readonly barcodeOrPlu?: string;
  readonly brand?: string;
  readonly taxHint?: string;
  readonly active?: boolean;
  readonly imageUploadId?: string;
};
export type ImportPreviewRow = {
  readonly decisionId: string;
  /** Internal server-issued mutation coordinate; never render or persist. */
  readonly stagedRowId: string;
  /** Exact versions returned by the row action-coordinate read. */
  readonly runVersion: number;
  readonly decisionVersion: number;
  readonly rowNumber: number;
  readonly decision: ImportRowDecision;
  readonly normalizedRow?: NormalizedImportRow;
  readonly issueCodes: readonly string[];
};
export type ImportPreviewPage = {
  readonly importRunId: string;
  readonly previewHash: string;
  readonly items: readonly ImportPreviewRow[];
  readonly nextCursor?: string;
};
export type CommercialConfigurationState =
  | {
      readonly configured: false;
      readonly version: 0;
    }
  | {
      readonly configured: true;
      readonly version: number;
      readonly minimumOrderSubtotalPaise: number;
      readonly deliveryFeePaise: number;
      readonly freeDeliverySubtotalThresholdPaise: number;
    };
export type ConfiguredCommercialConfigurationState = Extract<
  CommercialConfigurationState,
  { readonly configured: true }
>;
export type CommercialConfigurationActivationInput = ProtectedMutationControl & {
  readonly minimumOrderSubtotalPaise: number;
  readonly deliveryFeePaise: number;
  readonly freeDeliverySubtotalThresholdPaise: number;
};
export type PublishedImportResult = {
  readonly importRunId: string;
  readonly catalogPublishId: string;
  readonly publishedListingCount: number;
  readonly stockConfirmationCount: number;
};
export type Page<T> = {
  readonly items: readonly T[];
  readonly nextCursor?: string;
};

export interface ImportControlRoomPort {
  createUpload(input: IdempotentMutationControl & {
    readonly importKind: ImportKind;
    readonly filename: string;
    readonly contentType: string;
    readonly sizeBytes: number;
    readonly contentSha256: string;
    readonly source: Blob;
  }): Promise<PortResult<UploadSummary>>;
  finalizeUpload(input: IdempotentMutationControl & { readonly uploadId: string }): Promise<PortResult<UploadSummary>>;
  readUploadMetadata(input: RequestControl & { readonly uploadId: string }): Promise<PortResult<UploadSummary>>;
  createParseRun(input: IdempotentMutationControl & { readonly uploadId: string; readonly importKind: ImportKind }): Promise<PortResult<ParseRunSummary>>;
  readParseRunSummary(input: RequestControl & { readonly parseRunId: string }): Promise<PortResult<ParseRunSummary>>;
  listParseRows(input: PageRequest & { readonly parseRunId: string }): Promise<PortResult<Page<SafeStagedRow>>>;
  createMappingRun(input: IdempotentMutationControl & {
    readonly parseRunId: string;
    readonly providerMode: MappingProviderMode;
  }): Promise<PortResult<MappingRunSummary>>;
  readMappingRun(input: RequestControl & { readonly mappingRunId: string }): Promise<PortResult<MappingRunSummary>>;
  listMappingSuggestions(input: PageRequest & { readonly mappingRunId: string }): Promise<PortResult<Page<MappingSuggestion>>>;
  writeMappingDecision(input: VersionedMutationControl & {
    readonly mappingRunId: string;
    readonly suggestionId: string;
    readonly decision: MappingDecision;
  }): Promise<PortResult<MappingRunSummary>>;
  createMappingProfile(input: IdempotentMutationControl & { readonly mappingRunId: string }): Promise<PortResult<MappingProfileMutationResult>>;
  readMappingProfile(input: RequestControl & { readonly mappingProfileId: string }): Promise<PortResult<MappingProfileMutationResult>>;
  activateMappingProfile(input: ProtectedMutationControl & { readonly mappingProfileId: string }): Promise<PortResult<MappingProfileMutationResult>>;
  revokeMappingProfile(input: ProtectedMutationControl & { readonly mappingProfileId: string }): Promise<PortResult<MappingProfileMutationResult>>;
  createImportRun(input: IdempotentMutationControl & {
    readonly importRunId: string;
    readonly parseRunId: string;
    readonly parseRunVersion: number;
    readonly stockMutationMode: "apply_stock" | "catalog_only";
    readonly mappingProfile?: components["schemas"]["CatalogImportMappingProfileBinding"];
  }): Promise<PortResult<ImportRunSummary>>;
  readImportRun(input: RequestControl & { readonly importRunId: string }): Promise<PortResult<ImportRunSummary>>;
  validateImportRun(input: IdempotentMutationControl & { readonly importRunId: string; readonly body: components["schemas"]["ValidateCatalogImportRunRequest"] }): Promise<PortResult<ImportRunSummary>>;
  readImportPreview(input: PageRequest & { readonly importRunId: string }): Promise<PortResult<ImportPreviewPage>>;
  writeImportRowDecision(input: IdempotentMutationControl & {
    readonly importRunId: string;
    readonly decisionId: string;
    readonly decision: ImportRowDecision;
    readonly normalizedRow?: NormalizedImportRow;
    readonly body: components["schemas"]["RecordCatalogImportDecisionRequest"];
  }): Promise<PortResult<ImportRunSummary>>;
  approveImportRun(input: ProtectedMutationControl & { readonly importRunId: string; readonly body: components["schemas"]["CatalogImportApprovalRequest"] }): Promise<PortResult<ImportRunSummary>>;
  applyImportRun(input: ProtectedMutationControl & { readonly importRunId: string; readonly body: components["schemas"]["CatalogImportApplyRequest"] }): Promise<PortResult<ImportRunSummary>>;
  repairImportRun(input: ProtectedMutationControl & {
    readonly importRunId: string;
    readonly failedApplyLedgerId: string;
    readonly command: ImportRepairCommand;
    readonly body: components["schemas"]["CatalogImportRepairRequest"];
  }): Promise<PortResult<ImportRunSummary>>;
  readPublishedImportResult(input: RequestControl & { readonly importRunId: string }): Promise<PortResult<PublishedImportResult>>;
  readCurrentCommercialFacts(input: RequestControl): Promise<PortResult<CommercialConfigurationState>>;
  activateCommercialConfiguration(input: CommercialConfigurationActivationInput): Promise<PortResult<ConfiguredCommercialConfigurationState>>;
}

type PortResultByMethod = {
  createUpload: PortResult<UploadSummary>;
  finalizeUpload: PortResult<UploadSummary>;
  readUploadMetadata: PortResult<UploadSummary>;
  createParseRun: PortResult<ParseRunSummary>;
  readParseRunSummary: PortResult<ParseRunSummary>;
  listParseRows: PortResult<Page<SafeStagedRow>>;
  createMappingRun: PortResult<MappingRunSummary>;
  readMappingRun: PortResult<MappingRunSummary>;
  listMappingSuggestions: PortResult<Page<MappingSuggestion>>;
  writeMappingDecision: PortResult<MappingRunSummary>;
  createMappingProfile: PortResult<MappingProfileMutationResult>;
  readMappingProfile: PortResult<MappingProfileMutationResult>;
  activateMappingProfile: PortResult<MappingProfileMutationResult>;
  revokeMappingProfile: PortResult<MappingProfileMutationResult>;
  createImportRun: PortResult<ImportRunSummary>;
  readImportRun: PortResult<ImportRunSummary>;
  validateImportRun: PortResult<ImportRunSummary>;
  readImportPreview: PortResult<ImportPreviewPage>;
  writeImportRowDecision: PortResult<ImportRunSummary>;
  approveImportRun: PortResult<ImportRunSummary>;
  applyImportRun: PortResult<ImportRunSummary>;
  repairImportRun: PortResult<ImportRunSummary>;
  readPublishedImportResult: PortResult<PublishedImportResult>;
  readCurrentCommercialFacts: PortResult<CommercialConfigurationState>;
  activateCommercialConfiguration: PortResult<ConfiguredCommercialConfigurationState>;
};

export type InMemoryImportControlRoomScript = {
  readonly [Method in ImportControlRoomPortMethod]?: readonly PortResultByMethod[Method][];
};

export type SafePortInvocation = {
  readonly method: ImportControlRoomPortMethod;
  readonly resourceId?: string;
  readonly expectedVersion?: number;
  readonly idempotencySupplied?: true;
  readonly stepUpProofSupplied?: true;
  readonly pageSize?: number;
  readonly cursor?: string;
};

const mutationMethods = new Set<ImportControlRoomPortMethod>([
  "createUpload",
  "finalizeUpload",
  "createParseRun",
  "createMappingRun",
  "writeMappingDecision",
  "createMappingProfile",
  "activateMappingProfile",
  "revokeMappingProfile",
  "createImportRun",
  "validateImportRun",
  "writeImportRowDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "activateCommercialConfiguration"
]);

const protectedMutationMethods = new Set<ImportControlRoomPortMethod>([
  "activateMappingProfile",
  "revokeMappingProfile",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "activateCommercialConfiguration"
]);

const versionedMutationMethods = new Set<ImportControlRoomPortMethod>([
  "activateMappingProfile",
  "revokeMappingProfile",
  "writeMappingDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "activateCommercialConfiguration"
]);

const importRunSummaryMethods = new Set<ImportControlRoomPortMethod>([
  "createImportRun",
  "readImportRun",
  "validateImportRun",
  "writeImportRowDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun"
]);

const commercialReadMethods = new Set<ImportControlRoomPortMethod>([
  "readCurrentCommercialFacts"
]);

const commercialActivationMethods = new Set<ImportControlRoomPortMethod>([
  "activateCommercialConfiguration"
]);

const pagedMethods = new Set<ImportControlRoomPortMethod>([
  "listParseRows",
  "listMappingSuggestions",
  "readImportPreview"
]);

const importControlRoomPageSizeMin = 1;
const importControlRoomPageSizeMax = 100;

export class InMemoryImportControlRoomPort implements ImportControlRoomPort {
  private readonly queues = new Map<ImportControlRoomPortMethod, unknown[]>();
  private readonly invocationLog: SafePortInvocation[] = [];

  constructor(script: InMemoryImportControlRoomScript) {
    for (const method of IMPORT_CONTROL_ROOM_PORT_METHODS) {
      const responses = script[method];
      if (responses) this.queues.set(method, [...responses]);
    }
  }

  calls(): readonly SafePortInvocation[] {
    return [...this.invocationLog];
  }

  callsFor(method: ImportControlRoomPortMethod): readonly SafePortInvocation[] {
    return this.invocationLog.filter((call) => call.method === method);
  }

  createUpload(input: Parameters<ImportControlRoomPort["createUpload"]>[0]) {
    return this.invoke("createUpload", input);
  }
  finalizeUpload(input: Parameters<ImportControlRoomPort["finalizeUpload"]>[0]) {
    return this.invoke("finalizeUpload", input);
  }
  readUploadMetadata(input: Parameters<ImportControlRoomPort["readUploadMetadata"]>[0]) {
    return this.invoke("readUploadMetadata", input);
  }
  createParseRun(input: Parameters<ImportControlRoomPort["createParseRun"]>[0]) {
    return this.invoke("createParseRun", input);
  }
  readParseRunSummary(input: Parameters<ImportControlRoomPort["readParseRunSummary"]>[0]) {
    return this.invoke("readParseRunSummary", input);
  }
  listParseRows(input: Parameters<ImportControlRoomPort["listParseRows"]>[0]) {
    return this.invoke("listParseRows", input);
  }
  createMappingRun(input: Parameters<ImportControlRoomPort["createMappingRun"]>[0]) {
    return this.invoke("createMappingRun", input);
  }
  readMappingRun(input: Parameters<ImportControlRoomPort["readMappingRun"]>[0]) {
    return this.invoke("readMappingRun", input);
  }
  listMappingSuggestions(input: Parameters<ImportControlRoomPort["listMappingSuggestions"]>[0]) {
    return this.invoke("listMappingSuggestions", input);
  }
  writeMappingDecision(input: Parameters<ImportControlRoomPort["writeMappingDecision"]>[0]) {
    return this.invoke("writeMappingDecision", input);
  }
  createMappingProfile(input: Parameters<ImportControlRoomPort["createMappingProfile"]>[0]) {
    return this.invoke("createMappingProfile", input);
  }
  readMappingProfile(input: Parameters<ImportControlRoomPort["readMappingProfile"]>[0]) {
    return this.invoke("readMappingProfile", input);
  }
  activateMappingProfile(input: Parameters<ImportControlRoomPort["activateMappingProfile"]>[0]) {
    return this.invoke("activateMappingProfile", input);
  }
  revokeMappingProfile(input: Parameters<ImportControlRoomPort["revokeMappingProfile"]>[0]) {
    return this.invoke("revokeMappingProfile", input);
  }
  createImportRun(input: Parameters<ImportControlRoomPort["createImportRun"]>[0]) {
    return this.invoke("createImportRun", input);
  }
  readImportRun(input: Parameters<ImportControlRoomPort["readImportRun"]>[0]) {
    return this.invoke("readImportRun", input);
  }
  validateImportRun(input: Parameters<ImportControlRoomPort["validateImportRun"]>[0]) {
    return this.invoke("validateImportRun", input);
  }
  readImportPreview(input: Parameters<ImportControlRoomPort["readImportPreview"]>[0]) {
    return this.invoke("readImportPreview", input);
  }
  writeImportRowDecision(input: Parameters<ImportControlRoomPort["writeImportRowDecision"]>[0]) {
    return this.invoke("writeImportRowDecision", input);
  }
  approveImportRun(input: Parameters<ImportControlRoomPort["approveImportRun"]>[0]) {
    return this.invoke("approveImportRun", input);
  }
  applyImportRun(input: Parameters<ImportControlRoomPort["applyImportRun"]>[0]) {
    return this.invoke("applyImportRun", input);
  }
  repairImportRun(input: Parameters<ImportControlRoomPort["repairImportRun"]>[0]) {
    return this.invoke("repairImportRun", input);
  }
  readPublishedImportResult(input: Parameters<ImportControlRoomPort["readPublishedImportResult"]>[0]) {
    return this.invoke("readPublishedImportResult", input);
  }
  readCurrentCommercialFacts(input: Parameters<ImportControlRoomPort["readCurrentCommercialFacts"]>[0]) {
    return this.invoke("readCurrentCommercialFacts", input);
  }
  activateCommercialConfiguration(input: Parameters<ImportControlRoomPort["activateCommercialConfiguration"]>[0]) {
    return this.invoke("activateCommercialConfiguration", input);
  }

  private async invoke<Method extends ImportControlRoomPortMethod>(
    method: Method,
    input: RequestControl & object
  ): Promise<PortResultByMethod[Method]> {
    if (input.signal?.aborted) throw abortError();
    const record = input as Readonly<Record<string, unknown>>;
    validateControls(method, record);
    this.invocationLog.push(safeInvocation(method, record));
    const queue = this.queues.get(method);
    if (!queue || queue.length === 0) throw new Error(`No scripted response for ${method}.`);
    return validateScriptedResponse(method, queue.shift(), record) as PortResultByMethod[Method];
  }
}

function validateScriptedResponse(method: ImportControlRoomPortMethod, value: unknown, input: Readonly<Record<string, unknown>>): unknown {
  if (!isObject(value) || typeof value.ok !== "boolean") return incompatibleResult();
  if (!value.ok) return value;
  const serverVersion = value.serverVersion;
  if (!nonNegativeSafeInteger(serverVersion)) return incompatibleResult();
  if (commercialReadMethods.has(method)) {
    return validateCommercialResult(value, false) ? value : incompatibleResult(serverVersion);
  }
  if (commercialActivationMethods.has(method)) {
    return validateCommercialResult(value, true) ? value : incompatibleResult(serverVersion);
  }
  if (importRunSummaryMethods.has(method)) {
    return validateImportRunResult(value) ? value : incompatibleResult(serverVersion);
  }
  if (mappingProfileMethods.has(method)) {
    return validateMappingProfileResult(value) && validateMappingProfileOperation(method, input, value) ? value : incompatibleResult(serverVersion);
  }
  if (parseRunMethods.has(method)) {
    return validateParseRunResult(value) ? value : incompatibleResult(serverVersion);
  }
  return value;
}

function validateMappingProfileOperation(method: ImportControlRoomPortMethod, input: Readonly<Record<string, unknown>>, value: Readonly<Record<string, unknown>>): boolean {
  const result = value.data;
  if (!isObject(result) || !isObject(result.profile)) return false;
  const profile = result.profile;
  if (method === "createMappingProfile") return profile.createdFromRunId === input.mappingRunId && profile.state === "approved" && profile.stateVersion === 1;
  if (method === "readMappingProfile") return profile.mappingProfileId === input.mappingProfileId;
  if (typeof input.expectedVersion !== "number" || !Number.isSafeInteger(input.expectedVersion) || input.expectedVersion < 1 || input.expectedVersion >= Number.MAX_SAFE_INTEGER) return false;
  if (profile.mappingProfileId !== input.mappingProfileId || profile.stateVersion !== input.expectedVersion + 1) return false;
  const restored = result.restoredProfile;
  if (restored !== undefined && (!isObject(restored) || restored.importKind !== profile.importKind)) return false;
  if (method === "activateMappingProfile") return profile.state === "active" && (restored === undefined || restored.state === "superseded");
  return method === "revokeMappingProfile" && profile.state === "revoked" && (restored === undefined || restored.state === "active");
}

const parseRunMethods = new Set<ImportControlRoomPortMethod>(["createParseRun", "readParseRunSummary"]);

function validateParseRunResult(result: Readonly<Record<string, unknown>>): boolean {
  if (!isObject(result.data)) return false;
  const parseRun = result.data;
  return typeof parseRun.parseRunId === "string" &&
    typeof parseRun.uploadId === "string" &&
    mappingImportKinds.has(parseRun.importKind as ImportKind) &&
    isPositiveSafeInteger(parseRun.version) &&
    result.serverVersion === parseRun.version &&
    typeof parseRun.state === "string";
}

const mappingProfileMethods = new Set<ImportControlRoomPortMethod>([
  "createMappingProfile",
  "readMappingProfile",
  "activateMappingProfile",
  "revokeMappingProfile"
]);

function validateMappingProfileResult(result: Readonly<Record<string, unknown>>): boolean {
  if (!isObject(result.data)) return false;
  const profile = result.data.profile;
  if (!validateMappingProfileSummary(profile)) return false;
  if (result.serverVersion !== profile.stateVersion) return false;
  if (hasOwn(result.data, "restoredProfile") && result.data.restoredProfile !== undefined && !validateMappingProfileSummary(result.data.restoredProfile)) return false;
  return true;
}

function validateMappingProfileSummary(value: unknown): value is MappingProfileSummary {
  if (!isObject(value) ||
    typeof value.mappingProfileId !== "string" ||
    typeof value.parseRunId !== "string" ||
    typeof value.importKind !== "string" ||
    !isPositiveSafeInteger(value.profileVersion) ||
    !isObject(value.fieldMap) ||
    typeof value.createdFromRunId !== "string" ||
    typeof value.state !== "string" ||
    !mappingProfileStates.has(value.state as MappingProfileState) ||
    !isPositiveSafeInteger(value.stateVersion) ||
    typeof value.createdAt !== "string" ||
    typeof value.updatedAt !== "string" ||
    !canonicalUUID(value.mappingProfileId) ||
    !canonicalUUID(value.parseRunId) ||
    !canonicalUUID(value.createdFromRunId) ||
    !canonicalDateTime(value.createdAt) ||
    !canonicalDateTime(value.updatedAt)) return false;
  if (!mappingImportKinds.has(value.importKind as ImportKind)) return false;
  const fieldMap = value.fieldMap as Readonly<Record<string, unknown>>;
  const entries = Object.entries(fieldMap);
  const requiredFields = value.importKind === "fresh_produce_sheet"
    ? ["display_name", "pack_size", "unit", "selling_price_paise", "stock_quantity"]
    : ["display_name", "selling_price_paise", "stock_quantity"];
  return entries.length > 0 && requiredFields.every((field) => hasOwn(fieldMap, field)) && entries.every(([key, source]) => mappingTargetFields.has(key) && typeof source === "string" && /^column:[1-9][0-9]*$/.test(source));
}

const mappingProfileStates = new Set<MappingProfileState>([
  "candidate",
  "approved",
  "active",
  "superseded",
  "revoked",
  "expired"
]);

const mappingImportKinds = new Set<ImportKind>(["stock_sheet", "fresh_produce_sheet"]);

function validateCommercialResult(
  result: Readonly<Record<string, unknown>>,
  configuredOnly: boolean
): boolean {
  if (!isObject(result.data)) return false;
  const data = result.data;
  if (data.configured === false) {
    return !configuredOnly && data.version === 0 &&
      !hasOwn(data, "minimumOrderSubtotalPaise") &&
      !hasOwn(data, "deliveryFeePaise") &&
      !hasOwn(data, "freeDeliverySubtotalThresholdPaise");
  }
  return data.configured === true &&
    isPositiveSafeInteger(data.version) &&
    isPositiveSafeInteger(data.minimumOrderSubtotalPaise) &&
    nonNegativeSafeInteger(data.deliveryFeePaise) &&
    nonNegativeSafeInteger(data.freeDeliverySubtotalThresholdPaise);
}

function validateImportRunResult(result: Readonly<Record<string, unknown>>): boolean {
  if (!isObject(result.data)) return false;
  const summary = result.data;
  if (typeof summary.importRunId !== "string" || summary.importRunId.trim() === "" ||
    !isPositiveSafeInteger(summary.version) || typeof summary.state !== "string" ||
    !importRunStates.has(summary.state as ImportRunState)) return false;

  const preview = hashPresence(summary, "previewHash");
  const approved = hashPresence(summary, "approvedDecisionSetHash");
  const identity = hashPresence(summary, "identityBindingSetHash");
  switch (summary.state as ImportRunState) {
    case "created":
    case "validating":
    case "validation_failed":
    case "cancelled":
    case "superseded":
      return preview === "absent" && approved === "absent" && identity === "absent";
    case "preview_ready":
    case "review_in_progress":
    case "approval_revoked":
      return preview === "valid" && approved === "absent" && (identity === "absent" || identity === "valid");
    case "approved":
    case "applying":
    case "applied":
    case "apply_failed":
    case "repair_required":
      return preview === "valid" && approved === "valid" && identity === "valid";
  }
  return false;
}

const importRunStates = new Set<ImportRunState>([
  "created",
  "validating",
  "preview_ready",
  "review_in_progress",
  "approved",
  "applying",
  "applied",
  "validation_failed",
  "approval_revoked",
  "apply_failed",
  "repair_required",
  "cancelled",
  "superseded"
]);

function hashPresence(input: Readonly<Record<string, unknown>>, key: string): "absent" | "valid" | "invalid" {
  if (!hasOwn(input, key)) return "absent";
  return typeof input[key] === "string" && /^sha256:[0-9a-f]{64}$/.test(input[key] as string)
    ? "valid"
    : "invalid";
}

function incompatibleResult(serverVersion?: number): PortResult<never> {
  return {
    ok: false,
    problem: {
      code: "contract.incompatible",
      title: "The server returned an unsupported import state.",
      retryable: false
    },
    ...(serverVersion === undefined ? {} : { serverVersion })
  };
}

function hasOwn(input: Readonly<Record<string, unknown>>, key: string): boolean {
  return Object.prototype.hasOwnProperty.call(input, key);
}

function nonNegativeSafeInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}

function isPositiveSafeInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}

function canonicalUUID(value: unknown): value is string {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

function canonicalDateTime(value: string): boolean {
  return /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,9})?(?:Z|[+-]\d{2}:\d{2})$/.test(value) && !Number.isNaN(Date.parse(value));
}

function validateControls(method: ImportControlRoomPortMethod, input: Readonly<Record<string, unknown>>): void {
  if (pagedMethods.has(method) &&
    (!Number.isSafeInteger(input.pageSize) ||
      Number(input.pageSize) < importControlRoomPageSizeMin ||
      Number(input.pageSize) > importControlRoomPageSizeMax)) {
    throw new TypeError(
      `${method} requires a page size from ${importControlRoomPageSizeMin} through ${importControlRoomPageSizeMax}.`
    );
  }
  if (mutationMethods.has(method)) {
    if (typeof input.idempotencyKey !== "string" || input.idempotencyKey.trim() === "") {
      throw new TypeError(`${method} requires an idempotency key.`);
    }
  }
  const minimumExpectedVersion = method === "activateCommercialConfiguration" ? 0 : 1;
  if (versionedMutationMethods.has(method) &&
    (!Number.isSafeInteger(input.expectedVersion) || Number(input.expectedVersion) < minimumExpectedVersion)) {
    throw new TypeError(
      method === "activateCommercialConfiguration"
        ? `${method} requires a non-negative server-issued expected version.`
        : `${method} requires a positive server-issued expected version.`
    );
  }
  if (protectedMutationMethods.has(method) && !isObject(input.stepUpProof)) {
    throw new TypeError(`${method} requires a server-issued step-up proof.`);
  }
  if (method === "writeMappingDecision") validateMappingDecision(input.decision);
}

function validateMappingDecision(value: unknown): void {
  if (!isObject(value) || (value.kind !== "accept" && value.kind !== "edit" && value.kind !== "reject")) {
    throw new TypeError("writeMappingDecision requires an accept, edit, or reject decision.");
  }
  if (value.kind !== "edit") {
    if ("editedValue" in value || "targetField" in value) {
      throw new TypeError("Only an edit decision may carry an edited value or target field.");
    }
    return;
  }
  if (typeof value.editedValue !== "string" || value.editedValue.trim() === "") {
    throw new TypeError("An edit decision requires a non-empty edited value.");
  }
  if (typeof value.targetField !== "string" || !mappingTargetFields.has(value.targetField)) {
    throw new TypeError("An edit decision requires an allowlisted target field.");
  }
}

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

function safeInvocation(method: ImportControlRoomPortMethod, input: Readonly<Record<string, unknown>>): SafePortInvocation {
  const resourceId = firstString(input, [
    "uploadId",
    "parseRunId",
    "mappingRunId",
    "mappingProfileId",
    "importRunId",
    "catalogPublishId"
  ]);
  const expectedVersion = Number.isSafeInteger(input.expectedVersion) ? Number(input.expectedVersion) : undefined;
  const pageSize = Number.isSafeInteger(input.pageSize) ? Number(input.pageSize) : undefined;
  const cursor = typeof input.cursor === "string" && input.cursor !== "" ? input.cursor : undefined;
  return {
    method,
    ...(resourceId ? { resourceId } : {}),
    ...(expectedVersion !== undefined ? { expectedVersion } : {}),
    ...(typeof input.idempotencyKey === "string" && input.idempotencyKey !== "" ? { idempotencySupplied: true as const } : {}),
    ...(isObject(input.stepUpProof) ? { stepUpProofSupplied: true as const } : {}),
    ...(pageSize !== undefined ? { pageSize } : {}),
    ...(cursor ? { cursor } : {})
  };
}

function firstString(input: Readonly<Record<string, unknown>>, keys: readonly string[]): string | undefined {
  for (const key of keys) {
    const value = input[key];
    if (typeof value === "string" && value !== "") return value;
  }
  return undefined;
}

function isObject(input: unknown): input is Readonly<Record<string, unknown>> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function abortError(): Error {
  const error = new Error("The import control room request was aborted.");
  error.name = "AbortError";
  return error;
}
