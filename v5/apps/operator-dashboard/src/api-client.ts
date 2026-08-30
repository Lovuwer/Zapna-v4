import {
  createZapnaApiClient,
  type ZapnaApiClient,
  type ZapnaApiClientOptions,
  type components
} from "@zapna/api-client-ts";
import type { OperatorAuthMode } from "./config/operator-runtime-config";
import type { ServerIssuedStepUpProof } from "./imports/import-control-room-port";

export type OperatorScope = Readonly<{ storeId: string; outletId: string }>;

export type OperatorApiError = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
  status?: number;
}>;

export type OperatorApiResult<T> =
  | Readonly<{ ok: true; data: T; status: number }>
  | Readonly<{ ok: false; error: OperatorApiError; status?: number }>;

export type OperatorFulfilmentWindowTemplate =
  components["schemas"]["OperatorFulfilmentWindowTemplateResponse"];

export type OperatorFulfilmentWindowTemplateCreateRequest =
  components["schemas"]["OperatorFulfilmentWindowTemplateCreateRequest"];

export type OperatorDashboardApiClient = Readonly<{
  generated: ZapnaApiClient;
  enrollAuthDeviceBinding(input: { deviceBindingId: string; deviceBindingSecret: string; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["AuthDeviceBindingEnrollmentResponse"]>>;
  getAuthSessionContext(input: { idempotencyKey: string; deviceBindingProof: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["AuthSessionContextResponse"]>>;
  readOperatorWorkspace(input: { signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorWorkspaceResponse"]>>;
  readOperatorStoreSettings(input: { signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorStoreSettingsResponse"]>>;
  updateOperatorStoreSettings(input: { body: components["schemas"]["OperatorStoreSettingsUpdateRequest"]; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorStoreSettingsResponse"]>>;
  readOutletServiceability(input: { signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorServiceabilityPolicyResponse"]>>;
  listOperatorFulfilmentWindowTemplates(input: { scope: OperatorScope; pageSize: number; cursor?: string; signal?: AbortSignal }): Promise<OperatorApiResult<Readonly<{ items: OperatorFulfilmentWindowTemplate[]; next_cursor?: string }>>>;
  createOperatorFulfilmentWindowTemplate(input: { scope: OperatorScope; body: OperatorFulfilmentWindowTemplateCreateRequest; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<OperatorFulfilmentWindowTemplate>>;
  listOperatorOrders(input: { signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OrderProjectionResponse"][]>>;
  listOperatorCatalog(input: { pageSize: number; cursor?: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorCatalogResponse"]>>;
  createUpload(input: { kind: "stock_sheet" | "fresh_produce_sheet" | "product_image"; filename: string; contentType: string; sizeBytes: number; sha256: string; idempotencyKey: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CreateUploadResponse"]>>;
  finalizeUpload(input: { uploadId: string; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["SafeMetadata"]>>;
  readUploadMetadata(input: { uploadId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["SafeMetadata"]>>;
  cancelUpload(input: { uploadId: string; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["SafeMetadata"]>>;
  attachCatalogPrimaryImage(input: { listingId: string; imageUploadId: string; expectedListingVersion: number; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogPrimaryImageResponse"]>>;
  createParseRun(input: { uploadId: string; sourceSheetName: string; headerRowNumber: number; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["ImportParseRunCreated"]>>;
  readParseRun(input: { parseRunId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["ImportParseRunSummary"]>>;
  listParseRows(input: { parseRunId: string; scope: OperatorScope; pageSize: number; cursor?: string; includeRaw?: boolean; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["ImportParseRunRowsData"]>>;
  createMappingRun(input: { parseRunId: string; mode: "deterministic_only" | "provider_if_available"; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingRunResponse"]>>;
  readMappingRun(input: { mappingRunId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingRunResponse"]>>;
  listMappingSuggestions(input: { mappingRunId: string; scope: OperatorScope; pageSize: number; cursor?: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingSuggestionPageResponse"]>>;
  reviewMappingSuggestion(input: { suggestionId: string; decision: "accept" | "edit" | "reject"; editedValue?: string; expectedVersion: number; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingSuggestionResponse"]>>;
  createMappingProfile(input: { mappingRunId: string; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingProfileMutationResponse"]>>;
  readMappingProfile(input: { mappingProfileId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingProfileMutationResponse"]>>;
  activateMappingProfile(input: { mappingProfileId: string; expectedVersion: number; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingProfileMutationResponse"]>>;
  revokeMappingProfile(input: { mappingProfileId: string; expectedVersion: number; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["MappingProfileMutationResponse"]>>;
  createImportRun(input: { importRunId: string; parseRunId: string; parseRunVersion: number; mappingProfile?: { profile_id: string; version: number }; stockMutationMode: "apply_stock" | "catalog_only"; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportRunResponse"]>>;
  readImportRun(input: { importRunId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportRunResponse"]>>;
  validateImportRun(input: { importRunId: string; body: components["schemas"]["ValidateCatalogImportRunRequest"]; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportRunResponse"]>>;
  readImportPreview(input: { importRunId: string; scope: OperatorScope; pageSize: number; cursor?: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportPreviewResponse"]>>;
  readImportRowActionCoordinate(input: { importRunId: string; stagedRowId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportRowActionCoordinateResponse"]>>;
  writeImportRowDecision(input: { decisionId: string; body: components["schemas"]["RecordCatalogImportDecisionRequest"]; scope: OperatorScope; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportDecisionResponse"]>>;
  approveImportRun(input: { importRunId: string; body: components["schemas"]["CatalogImportApprovalRequest"]; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportApprovalResponse"]>>;
  applyImportRun(input: { importRunId: string; body: components["schemas"]["CatalogImportApplyRequest"]; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportApplyResponse"]>>;
  repairImportRun(input: { importRunId: string; body: components["schemas"]["CatalogImportRepairRequest"]; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogImportRepairResponse"]>>;
  readPublishedImportConfirmation(input: { importRunId: string; scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CatalogPublishedImportConfirmationResponse"]>>;
  readCurrentCommercialConfiguration(input: { scope: OperatorScope; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CommercialConfigurationCurrentResponse"]>>;
  activateCommercialConfiguration(input: { body: components["schemas"]["ActivateCommercialConfigurationRequest"]; scope: OperatorScope; idempotencyKey: string; proof: ServerIssuedStepUpProof; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["CommercialConfigurationActivationResponse"]>>;
  configureOutletServiceability(input: { body: components["schemas"]["OperatorServiceabilityPolicyConfigureRequest"]; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["OperatorServiceabilityPolicyResponse"]>>;
  createAuthStepUpChallenge(input: { actionKey: string; targetType: string; targetId: string; caseId: string | null; expectedVersion?: number; deviceBindingProof: string; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["AuthStepUpChallengeCreateResponse"]>>;
  verifyAuthStepUpChallenge(input: { challengeId: string; nonce: string; proofMethod: string; proofEvidenceRef: string; idempotencyKey: string; signal?: AbortSignal }): Promise<OperatorApiResult<components["schemas"]["AuthStepUpChallengeVerifyResponse"]>>;
}>;

type ClientFactoryOptions = Readonly<{
  baseUrl: string;
  authMode?: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof?: (signal?: AbortSignal) => Promise<string>;
  fetch?: (input: Request) => Promise<Response>;
}>;

export function createOperatorDashboardApiClient(options: ClientFactoryOptions | string): OperatorDashboardApiClient {
  const input = typeof options === "string" ? { baseUrl: options, authMode: "cookie" as const } : options;
  if (input.authMode === "bearer" && !input.authToken) throw new Error("bearer_auth_token_provider_required");
  if (input.authMode === "cookie" && input.authToken) throw new Error("cookie_bearer_ambiguity");
  const fetchImpl = input.fetch ?? ((request: Request) => globalThis.fetch(request));
  const approvedOrigin = new URL(input.baseUrl).origin;
  const configured: ZapnaApiClientOptions = {
    baseUrl: input.baseUrl,
    authToken: input.authMode === "bearer" ? input.authToken : undefined,
    fetch: async (request) => {
      if (new URL(request.url).origin !== approvedOrigin) throw new Error("unapproved_api_origin");
      const headers = new Headers(request.headers);
      headers.set("X-Zapna-Client-Surface", "operator_web");
      if (requiresDeviceBindingHeader(request)) {
        if (!input.deviceBindingProof) throw new Error("device_binding_proof_source_missing");
        const proof = await input.deviceBindingProof(request.signal);
        if (typeof proof !== "string" || proof.trim() === "") throw new Error("device_binding_proof_unavailable");
        headers.set("X-Device-Binding-Proof", proof.trim());
      }
      const credentials = input.authMode === "cookie"
        ? (new URL(request.url).origin === approvedOrigin ? "include" : "omit")
        : "omit";
      return fetchImpl(new Request(request, { credentials, headers }));
    }
  };
  const generated = createZapnaApiClient(configured);
  // The generated client exposes readonly operation members. Keep it as a
  // separate property and build our typed operator facade around it.
  const client = { generated } as unknown as Record<string, (...args: any[]) => any> & { generated: ZapnaApiClient };
  const read = async <T>(operation: Promise<{ data?: unknown; error?: unknown; response?: Response }>): Promise<OperatorApiResult<T>> => {
    try {
      const result = await operation;
      if (result.error || result.data === undefined) return failure(result.error, result.response);
      const payload = unwrapEnvelope(result.data);
      if (payload === undefined) return failure(result.data, result.response);
      return { ok: true, data: payload as T, status: result.response?.status ?? 200 };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, error: { code: "system.dependency_unready", title: "The operator service is unavailable.", retryable: true } };
    }
  };
  const scopeHeaders = (scope: OperatorScope): { "X-Zapna-Store-ID": string; "X-Zapna-Outlet-ID": string } => ({
    "X-Zapna-Store-ID": scope.storeId,
    "X-Zapna-Outlet-ID": scope.outletId
  });
  const idempotencyHeaders = (key: string): { "Idempotency-Key": string } => ({ "Idempotency-Key": key });
  const protectedHeaders = (scope: OperatorScope, key: string, proof: ServerIssuedStepUpProof): {
    "Idempotency-Key": string;
    "X-Zapna-Store-ID": string;
    "X-Zapna-Outlet-ID": string;
    "X-Step-Up-Token": string;
  } => ({
    ...scopeHeaders(scope),
    ...idempotencyHeaders(key),
    "X-Step-Up-Token": proof.opaqueProof
  });

  client.getAuthSessionContext = (input) => read(generated.POST("/v1/auth/session/context", {
    params: { header: idempotencyHeaders(input.idempotencyKey) },
    body: { client_surface: "operator_web", device_binding_proof: input.deviceBindingProof },
    signal: input.signal
  }));
  client.enrollAuthDeviceBinding = (input) => read(generated.POST("/v1/auth/session/device-bind", {
    params: { header: idempotencyHeaders(input.idempotencyKey) },
    body: {
      client_surface: "operator_web",
      device_binding_id: input.deviceBindingId,
      device_binding_secret: input.deviceBindingSecret,
      app_version: "operator-dashboard-0.0.0",
      runtime_version: "browser"
    },
    signal: input.signal
  }));
  client.readOperatorWorkspace = (input) => read(generated.GET("/v1/operator/workspace", {
    // The generated signature models the required wire header. The guarded
    // fetch boundary above replaces this sentinel with a fresh transient proof.
    params: { header: { "X-Device-Binding-Proof": "transport-managed" } },
    signal: input.signal
  }));
  client.readOperatorStoreSettings = (input) => read(generated.GET("/v1/operator/store-settings", {
    params: { header: { "X-Device-Binding-Proof": "transport-managed" } },
    signal: input.signal
  }));
  client.updateOperatorStoreSettings = (input) => read(generated.PUT("/v1/operator/store-settings", {
    params: {
      header: {
        "X-Device-Binding-Proof": "transport-managed",
        ...idempotencyHeaders(input.idempotencyKey)
      }
    },
    body: input.body,
    signal: input.signal
  }));
  client.listOperatorFulfilmentWindowTemplates = (input) => read(
    generated.GET("/v1/operator/fulfilment-window-templates", {
      params: {
        header: scopeHeaders(input.scope),
        query: {
          limit: input.pageSize,
          ...(input.cursor ? { cursor: input.cursor } : {})
        }
      },
      signal: input.signal
    })
  );
  client.createOperatorFulfilmentWindowTemplate = async (input) => {
    const result = await read<{ template: OperatorFulfilmentWindowTemplate }>(
      generated.POST("/v1/operator/fulfilment-window-templates", {
        params: {
          header: {
            ...scopeHeaders(input.scope),
            ...idempotencyHeaders(input.idempotencyKey)
          }
        },
        body: input.body,
        signal: input.signal
      })
    );
    return result.ok
      ? { ok: true, data: result.data.template, status: result.status }
      : result;
  };
  client.listOperatorOrders = (input) => read(generated.GET("/v1/operator/orders", {
    signal: input.signal
  }));
  client.listOperatorCatalog = (input) => read(generated.GET("/v1/operator/catalog/listings", {
    params: { query: { limit: input.pageSize, ...(input.cursor ? { after_listing_id: input.cursor } : {}) } },
    signal: input.signal
  }));
  client.createUpload = (input) => {
    const sha256 = uploadRequestSha256(input.sha256);
    if (!sha256) {
      return Promise.resolve({
        ok: false,
        error: {
          code: "request.validation_failed",
          title: "The upload checksum is invalid.",
          retryable: false
        }
      });
    }
    if (input.kind === "fresh_produce_sheet") {
      return read(generated.POST("/v1/uploads/fresh-produce-sheets", {
        params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
        body: { original_filename: input.filename, content_type: input.contentType, size_bytes: input.sizeBytes, sha256 },
        signal: input.signal
      }));
    }
    if (input.kind === "product_image") {
      return read(generated.POST("/v1/uploads/product-images", {
        params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
        body: { original_filename: input.filename, content_type: input.contentType, size_bytes: input.sizeBytes, sha256 },
        signal: input.signal
      }));
    }
    return read(generated.POST("/v1/uploads/stock-sheets", {
      params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
      body: { original_filename: input.filename, content_type: input.contentType, size_bytes: input.sizeBytes, sha256 },
      signal: input.signal
    }));
  };
  client.finalizeUpload = (input) => read(generated.POST("/v1/uploads/{upload_id}/finalize", {
    params: { path: { upload_id: input.uploadId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
    body: {}, signal: input.signal
  }));
  client.readUploadMetadata = (input) => read(generated.GET("/v1/uploads/{upload_id}", {
    params: { path: { upload_id: input.uploadId }, header: scopeHeaders(input.scope) }, signal: input.signal
  }));
  client.cancelUpload = (input) => read(generated.POST("/v1/uploads/{upload_id}/cancel", {
    params: { path: { upload_id: input.uploadId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: {}, signal: input.signal
  }));
  client.attachCatalogPrimaryImage = (input) => read(generated.POST("/v1/operator/catalog/listings/{listing_id}/primary-image", {
    params: {
      path: { listing_id: input.listingId },
      header: idempotencyHeaders(input.idempotencyKey)
    },
    body: {
      store_id: input.scope.storeId,
      outlet_id: input.scope.outletId,
      listing_id: input.listingId,
      image_upload_id: input.imageUploadId,
      expected_listing_version: input.expectedListingVersion
    },
    signal: input.signal
  }));
  client.createParseRun = (input) => read(generated.POST("/v1/imports/parse-runs", {
    params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
    body: { upload_id: input.uploadId, store_id: input.scope.storeId, outlet_id: input.scope.outletId, source_sheet_name: input.sourceSheetName, header_row_number: input.headerRowNumber }, signal: input.signal
  }));
  client.readParseRun = (input) => read(generated.GET("/v1/imports/parse-runs/{parse_run_id}", { params: { path: { parse_run_id: input.parseRunId }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.listParseRows = (input) => read(generated.GET("/v1/imports/parse-runs/{parse_run_id}/rows", { params: { path: { parse_run_id: input.parseRunId }, query: { limit: input.pageSize, ...(input.cursor ? { cursor: input.cursor } : {}), ...(input.includeRaw === true ? { include_raw: true } : {}) }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.createMappingRun = (input) => read(generated.POST("/v1/mapping/runs", { params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: { parse_run_id: input.parseRunId, mode: input.mode }, signal: input.signal }));
  client.readMappingRun = (input) => read(generated.GET("/v1/mapping/runs/{mapping_run_id}", { params: { path: { mapping_run_id: input.mappingRunId }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.listMappingSuggestions = (input) => read(generated.GET("/v1/mapping/runs/{mapping_run_id}/suggestions", { params: { path: { mapping_run_id: input.mappingRunId }, query: { limit: input.pageSize, ...(input.cursor ? { cursor: input.cursor } : {}) }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.reviewMappingSuggestion = (input) => read(generated.POST("/v1/mapping/suggestions/{suggestion_id}/decision", { params: { path: { suggestion_id: input.suggestionId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: { decision: input.decision, expected_version: input.expectedVersion, ...(input.editedValue ? { edited_value: input.editedValue } : {}) }, signal: input.signal }));
  client.createMappingProfile = (input) => read(generated.POST("/v1/mapping/runs/{mapping_run_id}/profiles", {
    params: { path: { mapping_run_id: input.mappingRunId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } },
    body: { mapping_run_id: input.mappingRunId }, signal: input.signal
  }));
  client.readMappingProfile = (input) => read(generated.GET("/v1/mapping/profiles/{mapping_profile_id}", {
    params: { path: { mapping_profile_id: input.mappingProfileId }, header: scopeHeaders(input.scope) }, signal: input.signal
  }));
  client.activateMappingProfile = (input) => read(generated.POST("/v1/mapping/profiles/{mapping_profile_id}/activate", {
    params: { path: { mapping_profile_id: input.mappingProfileId }, header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) },
    body: { expected_version: input.expectedVersion }, signal: input.signal
  }));
  client.revokeMappingProfile = (input) => read(generated.POST("/v1/mapping/profiles/{mapping_profile_id}/revoke", {
    params: { path: { mapping_profile_id: input.mappingProfileId }, header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) },
    body: { expected_version: input.expectedVersion }, signal: input.signal
  }));
  client.createImportRun = (input) => read(generated.POST("/v1/catalog-import/runs", { params: { header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: { import_run_id: input.importRunId, parse_run_id: input.parseRunId, parse_run_version: input.parseRunVersion, stock_mutation_mode: input.stockMutationMode, ...(input.mappingProfile ? { mapping_profile: input.mappingProfile } : {}) }, signal: input.signal }));
  client.readImportRun = (input) => read(generated.GET("/v1/catalog-import/runs/{import_run_id}", { params: { path: { import_run_id: input.importRunId }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.validateImportRun = (input) => read(generated.POST("/v1/catalog-import/runs/{import_run_id}/validate", { params: { path: { import_run_id: input.importRunId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: input.body, signal: input.signal }));
  client.readImportPreview = (input) => read(generated.GET("/v1/catalog-import/runs/{import_run_id}/preview", { params: { path: { import_run_id: input.importRunId }, query: { limit: input.pageSize, ...(input.cursor ? { cursor: input.cursor } : {}) }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.readImportRowActionCoordinate = (input) => read(generated.GET("/v1/catalog-import/runs/{import_run_id}/rows/{staged_row_id}/action-coordinate", {
    params: {
      path: { import_run_id: input.importRunId, staged_row_id: input.stagedRowId },
      header: scopeHeaders(input.scope)
    },
    signal: input.signal
  }));
  client.writeImportRowDecision = (input) => read(generated.POST("/v1/catalog-import/rows/{decision_id}", { params: { path: { decision_id: input.decisionId }, header: { ...scopeHeaders(input.scope), ...idempotencyHeaders(input.idempotencyKey) } }, body: input.body, signal: input.signal }));
  client.approveImportRun = (input) => read(generated.POST("/v1/catalog-import/runs/{import_run_id}/approve", { params: { path: { import_run_id: input.importRunId }, header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) }, body: input.body, signal: input.signal }));
  client.applyImportRun = (input) => read(generated.POST("/v1/catalog-import/runs/{import_run_id}/apply", { params: { path: { import_run_id: input.importRunId }, header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) }, body: input.body, signal: input.signal }));
  client.repairImportRun = (input) => read(generated.POST("/v1/catalog-import/runs/{import_run_id}/repair", { params: { path: { import_run_id: input.importRunId }, header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) }, body: input.body, signal: input.signal }));
  client.readPublishedImportConfirmation = (input) => read(generated.GET("/v1/operator/imports/{import_run_id}/published-confirmation", { params: { path: { import_run_id: input.importRunId }, header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.readCurrentCommercialConfiguration = (input) => read(generated.GET("/v1/operator/commercial-configuration", { params: { header: scopeHeaders(input.scope) }, signal: input.signal }));
  client.activateCommercialConfiguration = (input) => read(generated.POST("/v1/operator/commercial-configuration/activations", { params: { header: protectedHeaders(input.scope, input.idempotencyKey, input.proof) }, body: input.body, signal: input.signal }));
  client.readOutletServiceability = (input) => read(generated.GET("/v1/operator/serviceability/policy", {
    signal: input.signal
  }));
  client.configureOutletServiceability = (input) => read(generated.PUT("/v1/operator/serviceability/policy", {
    params: { header: idempotencyHeaders(input.idempotencyKey) },
    body: input.body,
    signal: input.signal
  }));
  client.createAuthStepUpChallenge = (input) => read(generated.POST("/v1/auth/step-up/challenges", { params: { header: idempotencyHeaders(input.idempotencyKey) }, body: { action_key: input.actionKey, target_type: input.targetType, target_id: input.targetId, case_id: input.caseId, ...(input.expectedVersion === undefined ? {} : { expected_version: input.expectedVersion }), device_binding_proof: input.deviceBindingProof }, signal: input.signal }));
  client.verifyAuthStepUpChallenge = (input) => read(generated.POST("/v1/auth/step-up/challenges/{challenge_id}/verify", {
    params: {
      path: { challenge_id: input.challengeId },
      header: idempotencyHeaders(input.idempotencyKey)
    },
    body: { challenge_nonce: input.nonce, proof_method: input.proofMethod, proof_evidence_ref: input.proofEvidenceRef },
    signal: input.signal
  }));
  return client as unknown as OperatorDashboardApiClient;
}

function failure(error: unknown, response?: Response): OperatorApiResult<never> {
  const record = isRecord(error) ? error : {};
  const code = typeof record.code === "string" ? record.code : "system.dependency_unready";
  const title = typeof record.title === "string" ? record.title : "The operator service is unavailable.";
  return { ok: false, status: response?.status, error: { code, title, retryable: record.retryable === true || response?.status === 429 || response?.status === 503 } };
}

function unwrapEnvelope(value: unknown): unknown {
  if (!isRecord(value) || !("data" in value)) return value;
  return value.data;
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function isAbortError(error: unknown): boolean {
  return isRecord(error) && error.name === "AbortError";
}

function requiresDeviceBindingHeader(request: Request): boolean {
  const path = new URL(request.url).pathname;
  return !path.startsWith("/v1/auth/") ||
    (path.startsWith("/v1/auth/step-up/challenges/") && path.endsWith("/verify"));
}

function uploadRequestSha256(value: string): string | null {
  const match = /^sha256:([0-9a-f]{64})$/.exec(value);
  return match?.[1] ?? (/^[0-9a-f]{64}$/.test(value) ? value : null);
}
