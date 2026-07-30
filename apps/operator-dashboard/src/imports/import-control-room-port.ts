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
  "activateCommercialFacts",
  "readPublishedCatalogStockConfirmation"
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
type MutationControl = RequestControl & {
  readonly expectedVersion: number;
  readonly idempotencyKey: string;
};
type ProtectedMutationControl = MutationControl & {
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
  readonly rowNumber: number;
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
export type MappingSuggestion = {
  readonly suggestionId: string;
  readonly suggestionType: "column_mapping" | "row_warning" | "display_name" | "category" | "pack_uom";
  readonly sourceRef: string;
  readonly targetField: MappingTargetField;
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
export type ImportRunSummary = {
  readonly importRunId: string;
  readonly state:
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
  readonly projectionHash: string;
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
export type CommercialFacts = {
  readonly minimumOrderSubtotalPaise: number;
  readonly deliveryFeePaise: number;
  readonly freeDeliverySubtotalThresholdPaise: number;
  readonly version: number;
};
export type PublishedImportResult = {
  readonly importRunId: string;
  readonly catalogPublishId: string;
  readonly publishedListingCount: number;
  readonly stockConfirmationCount: number;
};
export type PublishedCatalogStockConfirmation = {
  readonly catalogPublishId: string;
  readonly listingCount: number;
  readonly stockConfirmationCount: number;
  readonly projectionHash: string;
};
export type Page<T> = {
  readonly items: readonly T[];
  readonly nextCursor?: string;
};

export interface ImportControlRoomPort {
  createUpload(input: MutationControl & {
    readonly filename: string;
    readonly contentType: string;
    readonly sizeBytes: number;
    readonly contentSha256: string;
    readonly source: Blob;
  }): Promise<PortResult<UploadSummary>>;
  finalizeUpload(input: MutationControl & { readonly uploadId: string }): Promise<PortResult<UploadSummary>>;
  readUploadMetadata(input: RequestControl & { readonly uploadId: string }): Promise<PortResult<UploadSummary>>;
  createParseRun(input: MutationControl & { readonly uploadId: string; readonly importKind: ImportKind }): Promise<PortResult<ParseRunSummary>>;
  readParseRunSummary(input: RequestControl & { readonly parseRunId: string }): Promise<PortResult<ParseRunSummary>>;
  listParseRows(input: PageRequest & { readonly parseRunId: string }): Promise<PortResult<Page<SafeStagedRow>>>;
  createMappingRun(input: MutationControl & {
    readonly parseRunId: string;
    readonly providerMode: MappingProviderMode;
  }): Promise<PortResult<MappingRunSummary>>;
  readMappingRun(input: RequestControl & { readonly mappingRunId: string }): Promise<PortResult<MappingRunSummary>>;
  listMappingSuggestions(input: PageRequest & { readonly mappingRunId: string }): Promise<PortResult<Page<MappingSuggestion>>>;
  writeMappingDecision(input: MutationControl & {
    readonly mappingRunId: string;
    readonly suggestionId: string;
    readonly decision: MappingDecision;
  }): Promise<PortResult<MappingRunSummary>>;
  createImportRun(input: MutationControl & {
    readonly parseRunId: string;
    readonly mappingProfileId?: string;
  }): Promise<PortResult<ImportRunSummary>>;
  readImportRun(input: RequestControl & { readonly importRunId: string }): Promise<PortResult<ImportRunSummary>>;
  validateImportRun(input: MutationControl & { readonly importRunId: string }): Promise<PortResult<ImportRunSummary>>;
  readImportPreview(input: PageRequest & { readonly importRunId: string }): Promise<PortResult<ImportPreviewPage>>;
  writeImportRowDecision(input: MutationControl & {
    readonly importRunId: string;
    readonly decisionId: string;
    readonly decision: ImportRowDecision;
    readonly normalizedRow?: NormalizedImportRow;
  }): Promise<PortResult<ImportRunSummary>>;
  approveImportRun(input: ProtectedMutationControl & { readonly importRunId: string }): Promise<PortResult<ImportRunSummary>>;
  applyImportRun(input: ProtectedMutationControl & { readonly importRunId: string }): Promise<PortResult<ImportRunSummary>>;
  repairImportRun(input: ProtectedMutationControl & {
    readonly importRunId: string;
    readonly failedApplyLedgerId: string;
    readonly command: ImportRepairCommand;
  }): Promise<PortResult<ImportRunSummary>>;
  readPublishedImportResult(input: RequestControl & { readonly importRunId: string }): Promise<PortResult<PublishedImportResult>>;
  readCurrentCommercialFacts(input: RequestControl): Promise<PortResult<CommercialFacts>>;
  activateCommercialFacts(input: ProtectedMutationControl & {
    readonly minimumOrderSubtotalPaise: number;
    readonly deliveryFeePaise: number;
    readonly freeDeliverySubtotalThresholdPaise: number;
  }): Promise<PortResult<CommercialFacts>>;
  readPublishedCatalogStockConfirmation(input: RequestControl & {
    readonly catalogPublishId: string;
  }): Promise<PortResult<PublishedCatalogStockConfirmation>>;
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
  createImportRun: PortResult<ImportRunSummary>;
  readImportRun: PortResult<ImportRunSummary>;
  validateImportRun: PortResult<ImportRunSummary>;
  readImportPreview: PortResult<ImportPreviewPage>;
  writeImportRowDecision: PortResult<ImportRunSummary>;
  approveImportRun: PortResult<ImportRunSummary>;
  applyImportRun: PortResult<ImportRunSummary>;
  repairImportRun: PortResult<ImportRunSummary>;
  readPublishedImportResult: PortResult<PublishedImportResult>;
  readCurrentCommercialFacts: PortResult<CommercialFacts>;
  activateCommercialFacts: PortResult<CommercialFacts>;
  readPublishedCatalogStockConfirmation: PortResult<PublishedCatalogStockConfirmation>;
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
  "createImportRun",
  "validateImportRun",
  "writeImportRowDecision",
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "activateCommercialFacts"
]);

const protectedMutationMethods = new Set<ImportControlRoomPortMethod>([
  "approveImportRun",
  "applyImportRun",
  "repairImportRun",
  "activateCommercialFacts"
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
  activateCommercialFacts(input: Parameters<ImportControlRoomPort["activateCommercialFacts"]>[0]) {
    return this.invoke("activateCommercialFacts", input);
  }
  readPublishedCatalogStockConfirmation(input: Parameters<ImportControlRoomPort["readPublishedCatalogStockConfirmation"]>[0]) {
    return this.invoke("readPublishedCatalogStockConfirmation", input);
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
    return queue.shift() as PortResultByMethod[Method];
  }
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
    if (!Number.isSafeInteger(input.expectedVersion) || Number(input.expectedVersion) < 0) {
      throw new TypeError(`${method} requires a server-issued expected version.`);
    }
    if (typeof input.idempotencyKey !== "string" || input.idempotencyKey.trim() === "") {
      throw new TypeError(`${method} requires an idempotency key.`);
    }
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
