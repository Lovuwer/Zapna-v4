import type { components } from "@zapna/api-client-ts";
import { newIdempotencyKey, type OperatorSession } from "../auth/operator-session-bootstrap";
import { canUseCapability } from "../auth/operator-access";
import type {
  ImportControlRoomPort,
  ImportKind,
  ImportPreviewPage,
  ImportPreviewRow,
  ImportRepairCommand,
  ImportRowDecision,
  MappingDecision,
  MappingProfileMutationResult,
  MappingProviderMode,
  MappingSuggestion,
  PortResult,
  SafeStagedRow,
  ServerIssuedStepUpProof
} from "./import-control-room-port";
import type {
  ImportControlRoomProblem,
  ImportControlRoomProjection,
  SafeImportRow,
  SafeMappingProfile,
  SafeMappingSuggestion
} from "./import-control-room-model";

type ValidateRequest = components["schemas"]["ValidateCatalogImportRunRequest"];
type ApprovalRequest = components["schemas"]["CatalogImportApprovalRequest"];
type RowDecisionRequest = components["schemas"]["RecordCatalogImportDecisionRequest"];

/** Actions are safe labels only; all opaque IDs, hashes and request bodies stay private. */
export type ImportControlRoomAction =
  | "upload"
  | "refresh"
  | "start_parse"
  | "start_mapping"
  | "review_mapping_suggestion"
  | "create_mapping_profile"
  | "activate_mapping_profile"
  | "revoke_mapping_profile"
  | "create_import_run"
  | "validate_import_run"
  | "approve_import_run"
  | "apply_import_run"
  | "repair_import_run"
  | "record_row_decision";

export type ImportControlRoomIntent =
  | Readonly<{ type: "upload"; file: File; importKind: ImportKind }>
  | Readonly<{ type: "refresh" }>
  | Readonly<{ type: "start_parse" }>
  | Readonly<{ type: "start_mapping"; providerMode: MappingProviderMode }>
  | Readonly<{ type: "review_mapping_suggestion"; suggestionIndex: number; decision: "accept" | "edit" | "reject"; editedValue?: string }>
  | Readonly<{ type: "create_mapping_profile" }>
  | Readonly<{ type: "activate_mapping_profile" }>
  | Readonly<{ type: "revoke_mapping_profile" }>
  | Readonly<{ type: "create_import_run"; stockMutationMode: "apply_stock" | "catalog_only" }>
  | Readonly<{ type: "validate_import_run" }>
  | Readonly<{ type: "approve_import_run" }>
  | Readonly<{ type: "apply_import_run" }>
  | Readonly<{ type: "repair_import_run"; command: ImportRepairCommand }>
  | Readonly<{ type: "record_row_decision"; rowNumber: number; decision: ImportRowDecision }>;

export type ProtectedImportAction =
  | "mapping_profile_activate"
  | "mapping_profile_revoke"
  | "catalog_import_approve"
  | "catalog_import_apply"
  | "catalog_import_repair";

/**
 * This is intentionally an injected boundary.  No browser proof source exists
 * for this slice, so the default route has no protected mutation actions.
 */
export type ImportControlRoomStepUpCoordinator = (input: Readonly<{
  actionKey: ProtectedImportAction;
  targetType: string;
  targetId: string;
  expectedVersion: number;
  signal?: AbortSignal;
}>) => Promise<ServerIssuedStepUpProof | undefined>;

export type ApprovalInputSource = (input: Readonly<{
  importRunId: string;
  expectedRunVersion: number;
  expectedPreviewHash: string;
  signal?: AbortSignal;
}>) => Promise<ApprovalRequest | undefined>;

export type ImportControlRoomControllerOptions = Readonly<{
  initial?: ControllerResources;
  stepUpCoordinator?: ImportControlRoomStepUpCoordinator;
  approvalInputSource?: ApprovalInputSource;
  signal?: AbortSignal;
}>;

export type SafeImportControlRoomModel = Readonly<{
  projection: ImportControlRoomProjection;
  tenantLabel: string;
  storeLabel: string;
  outletLabel: string;
  deviceEpoch: string;
  uploadId?: string;
  parseRunId?: string;
  parseRunVersion?: number;
  mappingRunId?: string;
  mappingRunState?: string;
  importRunId?: string;
  stockMutationMode?: "apply_stock" | "catalog_only";
  profile?: SafeMappingProfile;
  suggestions?: readonly SafeMappingSuggestion[];
  rows?: readonly SafeImportRow[];
  protectedHandoff?: Readonly<{ action: string; title: string }>;
  actions: readonly ImportControlRoomAction[];
  busy: boolean;
}>;

export type ControllerResources = {
  uploadId?: string;
  parseRunId?: string;
  mappingRunId?: string;
  importRunId?: string;
  importKind?: ImportKind;
  parseRunVersion?: number;
  stockMutationMode?: "apply_stock" | "catalog_only";
};

type ExtendedPort = ImportControlRoomPort & {
  readPublishedImportConfirmation?: (input: { importRunId: string; signal?: AbortSignal }) => Promise<PortResult<PublishedConfirmation>>;
};

type PublishedConfirmation = Readonly<{
  importRunId: string;
  confirmationState: "not_applied" | "pending" | "confirmed" | "failed" | "repair_required";
  version: number;
  applyLedgerId?: string;
  catalogPublishLedgerId?: string;
  counts?: Readonly<{ observed_current_listings?: number; observed_current_stock?: number }>;
}>;

type PrivateProfile = MappingProfileMutationResult["profile"];
type PrivateCoordinates = Readonly<{
  apply?: components["schemas"]["CatalogImportApplyRequest"];
  repair?: components["schemas"]["CatalogImportRepairRequest"];
}>;

export class ImportControlRoomController {
  private readonly listeners = new Set<() => void>();
  private readonly resources: ControllerResources;
  private readonly extendedPort: ExtendedPort;
  private readonly stepUpCoordinator?: ImportControlRoomStepUpCoordinator;
  private readonly approvalInputSource?: ApprovalInputSource;
  private readonly signal?: AbortSignal;
  private disposed = false;
  private uploadReplay?: {
    readonly idempotencyKey: string;
    readonly file: File;
    readonly importKind: ImportKind;
    readonly filename: string;
    readonly contentType: string;
    readonly sizeBytes: number;
    readonly contentSha256: string;
  };
  private uploadReady = false;
  private profile?: PrivateProfile;
  private mappingSuggestions?: readonly MappingSuggestion[];
  private stagedRows?: readonly SafeStagedRow[];
  private preview?: ImportPreviewPage;
  private actionCoordinates?: PrivateCoordinates;
  private latestImportVersion = 0;
  private refreshGeneration = 0;
  private lifecycleEpoch = 0;
  private model: SafeImportControlRoomModel;

  constructor(
    port: ImportControlRoomPort,
    private readonly session: OperatorSession,
    private readonly scope: Readonly<{ storeId: string; outletId: string }>,
    private readonly deviceEpoch: string,
    initialOrOptions: ControllerResources | ImportControlRoomControllerOptions = {},
    options: ImportControlRoomControllerOptions = {}
  ) {
    this.extendedPort = port as ExtendedPort;
    const initial = isControllerOptions(initialOrOptions)
      ? (initialOrOptions.initial ?? {})
      : initialOrOptions;
    const suppliedOptions = isControllerOptions(initialOrOptions) ? initialOrOptions : options;
    this.stepUpCoordinator = suppliedOptions.stepUpCoordinator;
    this.approvalInputSource = suppliedOptions.approvalInputSource;
    this.signal = suppliedOptions.signal;
    this.resources = { ...initial };
    this.model = this.buildModel(
      initial.importRunId
        ? quarantine(0, "state.restore_required", "Refreshing the durable import state is required.", true, initial.importRunId)
        : { kind: "empty", serverVersion: 0 },
      false
    );
  }

  subscribe = (listener: () => void) => {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  };

  snapshot = () => this.model;

  dispose(): void {
    this.disposed = true;
    this.lifecycleEpoch += 1;
    this.refreshGeneration += 1;
    this.uploadReplay = undefined;
    this.clearSensitiveState();
    this.listeners.clear();
  }

  async dispatch(intent: ImportControlRoomIntent): Promise<void> {
    if (this.disposed || this.signal?.aborted) return;
    if (!this.model.actions.includes(intent.type as ImportControlRoomAction)) return;
    const lifecycleEpoch = this.lifecycleEpoch;
    const generation = this.refreshGeneration;
    this.publish(this.model.projection, true, generation);
    try {
      switch (intent.type) {
        case "upload": return await this.upload(intent.file, intent.importKind);
        case "refresh": return await this.refresh(false);
        case "start_parse": return await this.startParse();
        case "start_mapping": return await this.startMapping(intent.providerMode);
        case "review_mapping_suggestion": return await this.reviewMappingSuggestion(intent.suggestionIndex, intent.decision, intent.editedValue);
        case "create_mapping_profile": return await this.createMappingProfile();
        case "activate_mapping_profile": return await this.activateMappingProfile();
        case "revoke_mapping_profile": return await this.revokeMappingProfile();
        case "create_import_run": return await this.createImportRun(intent.stockMutationMode);
        case "validate_import_run": return await this.validateImportRun();
        case "approve_import_run": return await this.approveImportRun();
        case "apply_import_run": return await this.applyImportRun();
        case "repair_import_run": return await this.repairImportRun(intent.command);
        case "record_row_decision": return await this.recordRowDecision(intent.rowNumber, intent.decision);
      }
    } catch (error) {
      if (isAbortError(error)) return;
      if (!this.isLifecycleActive(lifecycleEpoch)) return;
      const activeGeneration = this.refreshGeneration;
      this.clearSensitiveState(activeGeneration);
      this.publish(quarantine(
        this.model.projection.serverVersion,
        "system.dependency_unready",
        "The import workspace could not complete the requested operation.",
        true,
        this.resources.importRunId
      ), false, activeGeneration);
    }
  }

  async refresh(navigation = true): Promise<void> {
    if (this.disposed || this.signal?.aborted) return;
    if (navigation) this.lifecycleEpoch += 1;
    const generation = ++this.refreshGeneration;
    this.clearSensitiveState(generation);
    if (this.resources.importRunId) return this.refreshImport(generation);
    if (this.resources.mappingRunId) return this.refreshMapping(generation);
    if (this.resources.parseRunId) return this.refreshParse(generation);
    if (this.resources.uploadId) return this.refreshUpload(generation);
    this.publish({ kind: "empty", serverVersion: 0 }, false, generation);
  }

  private async upload(file: File, importKind: ImportKind, generation = this.refreshGeneration) {
    if (!this.uploadReplay || this.uploadReplay.file !== file || this.uploadReplay.importKind !== importKind) {
      const contentSha256 = await sha256(file);
      if (!this.isActive(generation)) return;
      this.uploadReplay = {
        idempotencyKey: newIdempotencyKey(),
        file,
        importKind,
        filename: file.name,
        contentType: file.type || "text/csv",
        sizeBytes: file.size,
        contentSha256
      };
    }
    if (!this.isActive(generation) || !this.uploadReplay) return;
    const result = await this.extendedPort.createUpload({ ...this.uploadReplay, source: file, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    this.resources.uploadId = result.data.uploadId;
    this.resources.importKind = importKind;
    this.uploadReplay = undefined;
    this.publish(uploadProjection(result.data.uploadId, result.data.state), false, generation);
    if (!this.isActive(generation)) return;
    await this.refreshUpload(++this.refreshGeneration);
  }

  private async refreshUpload(generation: number) {
    const uploadId = this.resources.uploadId;
    if (!uploadId) return;
    const result = await this.extendedPort.readUploadMetadata({ uploadId, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result, uploadId), false, generation);
    this.uploadReady = result.data.state === "ready";
    this.publish(uploadProjection(uploadId, result.data.state), false, generation);
  }

  private async startParse(generation = this.refreshGeneration) {
    if (!this.isActive(generation) || !this.resources.uploadId || !this.resources.importKind) return;
    const result = await this.extendedPort.createParseRun({
      uploadId: this.resources.uploadId,
      importKind: this.resources.importKind,
      idempotencyKey: newIdempotencyKey(),
      signal: this.signal
    });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    if (!isPositiveInteger(result.data.version)) return this.contractFailure(result.serverVersion, "The parse response did not include its persisted version.", undefined, generation);
    this.resources.parseRunId = result.data.parseRunId;
    this.resources.parseRunVersion = result.data.version;
    this.publish(parseProjection(result.data), false, generation);
  }

  private async refreshParse(generation: number) {
    const parseRunId = this.resources.parseRunId;
    if (!parseRunId) return;
    const result = await this.extendedPort.readParseRunSummary({ parseRunId, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    if (!isPositiveInteger(result.data.version)) return this.contractFailure(result.serverVersion, "The parse response did not include its persisted version.", undefined, generation);
    if (this.resources.parseRunVersion !== undefined && result.data.version < this.resources.parseRunVersion) {
      return this.completeStaleRefresh(generation);
    }
    this.resources.parseRunVersion = result.data.version;
    this.publish(parseProjection(result.data), false, generation);
  }

  private async startMapping(providerMode: MappingProviderMode, generation = this.refreshGeneration) {
    if (!this.isActive(generation) || !this.resources.parseRunId || !isPositiveInteger(this.resources.parseRunVersion)) return this.contractFailure(this.model.projection.serverVersion, "The persisted parse version is required before mapping.", undefined, generation);
    const result = await this.extendedPort.createMappingRun({
      parseRunId: this.resources.parseRunId,
      providerMode,
      idempotencyKey: newIdempotencyKey(),
      signal: this.signal
    });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    this.resources.mappingRunId = result.data.mappingRunId;
    await this.refreshMapping(++this.refreshGeneration);
  }

  private async refreshMapping(generation: number) {
    const mappingRunId = this.resources.mappingRunId;
    if (!mappingRunId) return;
    const run = await this.extendedPort.readMappingRun({ mappingRunId, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!run.ok) return this.publish(problemProjection(run), false, generation);
    if (["failed_schema", "failed_provider", "rejected_suspicious", "cancelled", "expired"].includes(run.data.state)) {
      return this.publish(quarantine(0, `mapping.${run.data.state}`, "The mapping run cannot advance from its current backend state.", false), false, generation);
    }
    const loaded = await this.readAllMappingSuggestions(mappingRunId, generation);
    if (!loaded || !this.isActive(generation)) return;
    this.mappingSuggestions = loaded.items;
    const reviewedCount = loaded.items.filter(reviewedMappingSuggestion).length;
    this.publish({
      kind: "mapping",
      serverVersion: loaded.serverVersion,
      parseRunId: run.data.parseRunId,
      mappingRunId,
      mappingState: run.data.state,
      reviewedCount,
      suggestionCount: loaded.items.length
    }, false, generation);
  }

  private async readAllMappingSuggestions(mappingRunId: string, generation: number): Promise<Readonly<{ items: readonly MappingSuggestion[]; serverVersion: number }> | undefined> {
    const suggestions: MappingSuggestion[] = [];
    const suggestionIds = new Set<string>();
    const cursors = new Set<string>();
    let cursor: string | undefined;
    let serverVersion: number | undefined;
    for (let pageNumber = 0; pageNumber < 100; pageNumber += 1) {
      const page = await this.extendedPort.listMappingSuggestions({ mappingRunId, pageSize: 100, ...(cursor ? { cursor } : {}), signal: this.signal });
      if (!this.isActive(generation)) return undefined;
      if (!page.ok) {
        this.publish(problemProjection(page), false, generation);
        return undefined;
      }
      if (!isPositiveInteger(page.serverVersion) || (serverVersion !== undefined && page.serverVersion !== serverVersion)) {
        this.contractFailure(page.serverVersion, "The mapping suggestion page version is not usable.", undefined, generation);
        return undefined;
      }
      serverVersion = page.serverVersion;
      for (const suggestion of page.data.items) {
        if (!validPrivateMappingSuggestion(suggestion, mappingRunId) || suggestionIds.has(suggestion.suggestionId)) {
          this.contractFailure(serverVersion, "The mapping suggestion projection is not usable.", undefined, generation);
          return undefined;
        }
        suggestionIds.add(suggestion.suggestionId);
        suggestions.push(suggestion);
      }
      const nextCursor = page.data.nextCursor;
      if (!nextCursor) return { items: suggestions, serverVersion };
      if (cursors.has(nextCursor)) {
        this.contractFailure(serverVersion, "The mapping suggestion cursor repeated.", undefined, generation);
        return undefined;
      }
      cursors.add(nextCursor);
      cursor = nextCursor;
    }
    this.contractFailure(serverVersion ?? 0, "The mapping suggestion page limit was exceeded.", undefined, generation);
    return undefined;
  }

  private async reviewMappingSuggestion(index: number, decision: "accept" | "edit" | "reject", editedValue: string | undefined, generation = this.refreshGeneration) {
    const mappingRunId = this.resources.mappingRunId;
    const suggestion = Number.isSafeInteger(index) && index >= 0 ? this.mappingSuggestions?.[index] : undefined;
    if (!this.isActive(generation) || !mappingRunId || !suggestion || suggestion.status !== "suggested") {
      return this.contractFailure(this.model.projection.serverVersion, "The mapping suggestion decision is not usable.", undefined, generation);
    }
    let mappingDecision: MappingDecision;
    if (decision === "edit") {
      const normalized = editedValue?.trim();
      if (!suggestion.targetField ||
        !editableMappingSuggestionTypes.has(suggestion.suggestionType) ||
        !normalized ||
        normalized.length > 512) {
        return this.contractFailure(this.model.projection.serverVersion, "The mapping suggestion edit is not usable.", undefined, generation);
      }
      mappingDecision = { kind: "edit", targetField: suggestion.targetField, editedValue: normalized };
    } else {
      if (editedValue !== undefined) {
        return this.contractFailure(this.model.projection.serverVersion, "Only mapping edits may carry an edited value.", undefined, generation);
      }
      mappingDecision = { kind: decision };
    }
    const result = await this.extendedPort.writeMappingDecision({
      mappingRunId,
      suggestionId: suggestion.suggestionId,
      decision: mappingDecision,
      expectedVersion: suggestion.version,
      idempotencyKey: newIdempotencyKey(),
      signal: this.signal
    });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    await this.refreshMapping(++this.refreshGeneration);
  }

  private async createMappingProfile(generation = this.refreshGeneration) {
    if (!this.isActive(generation) || !this.resources.mappingRunId) return;
    const result = await this.extendedPort.createMappingProfile({ mappingRunId: this.resources.mappingRunId, idempotencyKey: newIdempotencyKey(), signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result), false, generation);
    if (!validProfileResult(result.data, this.resources.mappingRunId, this.resources.parseRunId, this.resources.importKind)) return this.contractFailure(result.serverVersion, "The mapping profile projection is not usable.", undefined, generation);
    this.profile = result.data.profile;
    this.publish(this.model.projection, false, generation);
  }

  private async activateMappingProfile(generation = this.refreshGeneration) {
    const profile = this.profile;
    if (!this.isActive(generation) || !profile) return this.contractFailure(this.model.projection.serverVersion, "The mapping profile is not available for activation.", undefined, generation);
    if (!isOwner(this.session) || !canUseCapability(this.session.access, "mapping.profile.activate")) return this.ownerHandoff("mapping_profile_activate", generation);
    const proof = await this.obtainProof("mapping_profile_activate", "mapping_profile", profile.mappingProfileId, profile.stateVersion, generation);
    if (!this.isActive(generation)) return;
    if (!proof) return this.ownerHandoff("mapping_profile_activate", generation);
    try {
      const result = await this.extendedPort.activateMappingProfile({
        mappingProfileId: profile.mappingProfileId,
        expectedVersion: profile.stateVersion,
        idempotencyKey: newIdempotencyKey(),
        stepUpProof: proof,
        signal: this.signal
      });
      if (!this.isActive(generation)) return;
      if (!result.ok) return this.publish(problemProjection(result), false, generation);
      if (!validProfileResult(result.data, profile.mappingProfileId, this.resources.parseRunId, this.resources.importKind)) return this.contractFailure(result.serverVersion, "The activated mapping profile projection is not usable.", undefined, generation);
      this.profile = result.data.profile;
      this.publish(this.model.projection, false, generation);
    } finally {
      this.clearProof(proof);
    }
  }

  private async revokeMappingProfile(generation = this.refreshGeneration) {
    const profile = this.profile;
    if (!this.isActive(generation) || !profile) return this.contractFailure(this.model.projection.serverVersion, "The mapping profile is not available for revocation.", undefined, generation);
    if (!isOwner(this.session) || !canUseCapability(this.session.access, "mapping.profile.revoke")) return this.ownerHandoff("mapping_profile_revoke", generation);
    const proof = await this.obtainProof("mapping_profile_revoke", "mapping_profile", profile.mappingProfileId, profile.stateVersion, generation);
    if (!this.isActive(generation)) return;
    if (!proof) return this.ownerHandoff("mapping_profile_revoke", generation);
    try {
      const result = await this.extendedPort.revokeMappingProfile({
        mappingProfileId: profile.mappingProfileId,
        expectedVersion: profile.stateVersion,
        idempotencyKey: newIdempotencyKey(),
        stepUpProof: proof,
        signal: this.signal
      });
      if (!this.isActive(generation)) return;
      if (!result.ok) return this.publish(problemProjection(result), false, generation);
      if (!validProfileResult(result.data, profile.mappingProfileId, this.resources.parseRunId, this.resources.importKind)) return this.contractFailure(result.serverVersion, "The revoked mapping profile projection is not usable.", undefined, generation);
      this.profile = result.data.profile;
      this.clearSensitiveState(generation);
      this.publish(this.model.projection, false, generation);
    } finally {
      this.clearProof(proof);
    }
  }

  private async createImportRun(stockMutationMode: "apply_stock" | "catalog_only", generation = this.refreshGeneration) {
    if (!this.isActive(generation) || !this.resources.parseRunId || !isPositiveInteger(this.resources.parseRunVersion)) return this.contractFailure(this.model.projection.serverVersion, "The persisted parse version is required before import creation.", undefined, generation);
    if (this.profile && this.profile.state !== "active") return this.ownerHandoff("mapping_profile_activate", generation);
    const importRunId = this.resources.importRunId ?? newIdempotencyKey();
    const mappingProfile = this.profile?.state === "active"
      ? { profile_id: this.profile.mappingProfileId, version: this.profile.profileVersion }
      : undefined;
    const result = await this.extendedPort.createImportRun({
      importRunId,
      parseRunId: this.resources.parseRunId,
      parseRunVersion: this.resources.parseRunVersion,
      stockMutationMode,
      ...(mappingProfile ? { mappingProfile } : {}),
      idempotencyKey: newIdempotencyKey(),
      signal: this.signal
    });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
    if (!isPositiveInteger(result.data.version) || result.data.importRunId !== importRunId) return this.contractFailure(result.serverVersion, "The import create response did not preserve its server-owned identity.", importRunId, generation);
    this.resources.importRunId = importRunId;
    this.resources.stockMutationMode = stockMutationMode;
    this.latestImportVersion = result.data.version;
    await this.refreshImport(++this.refreshGeneration);
  }

  private async validateImportRun(generation = this.refreshGeneration) {
    const importRunId = this.resources.importRunId;
    const parseRunId = this.resources.parseRunId;
    const parseRunVersion = this.resources.parseRunVersion;
    if (!this.isActive(generation) || !importRunId || !parseRunId || !isPositiveInteger(parseRunVersion)) return this.contractFailure(this.model.projection.serverVersion, "The persisted parse version is required before validation.", importRunId, generation);
    const expectedRunVersion = this.latestImportVersion || this.model.projection.serverVersion;
    if (!isPositiveInteger(expectedRunVersion)) return this.contractFailure(this.model.projection.serverVersion, "The import run version is required before validation.", importRunId, generation);
    const rows = await this.loadAllStagedRows(parseRunId, generation);
    if (!this.isActive(generation)) return;
    if (!rows) return this.contractFailure(expectedRunVersion, "The server staged-row projection is incomplete for validation.", importRunId, generation);
    this.stagedRows = rows;
    const profile = this.profile?.state === "active" ? { profile_id: this.profile.mappingProfileId, version: this.profile.profileVersion } : undefined;
    const body = buildValidationBody(rows, {
      importRunId,
      parseRunId,
      parseRunVersion,
      expectedRunVersion,
      stockMutationMode: this.resources.stockMutationMode ?? "catalog_only",
      profile: this.profile?.state === "active" ? this.profile : undefined
    });
    if (!body) {
      this.clearSensitiveState(generation);
      return this.contractFailure(expectedRunVersion, "The server staged-row projection cannot construct validation candidates.", importRunId, generation);
    }
    const result = await this.extendedPort.validateImportRun({ importRunId, body, idempotencyKey: newIdempotencyKey(), signal: this.signal });
    if (!this.isActive(generation)) return;
    this.stagedRows = undefined;
    if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
    if (!isPositiveInteger(result.data.version) || result.data.importRunId !== importRunId) return this.contractFailure(result.serverVersion, "The validation response is not usable.", importRunId, generation);
    this.latestImportVersion = result.data.version;
    await this.refreshImport(++this.refreshGeneration);
  }

  private async refreshImport(generation: number) {
    const importRunId = this.resources.importRunId;
    if (!importRunId) return;
    const result = await this.extendedPort.readImportRun({ importRunId, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
    const summary = result.data;
    if (!isPositiveInteger(summary.version) || summary.importRunId !== importRunId) return this.contractFailure(result.serverVersion, "The import run projection is not usable.", importRunId, generation);
    if (summary.version < this.latestImportVersion) return this.completeStaleRefresh(generation);
    this.latestImportVersion = summary.version;
    const coordinates = validateActionCoordinates(summary.state, summary.actionCoordinates);
    if (coordinates === "invalid") return this.contractFailure(summary.version, "The server action coordinates are incomplete or inconsistent.", importRunId, generation);
    this.actionCoordinates = coordinates;
    if (hasPreviewState(summary.state)) {
      const preview = await this.extendedPort.readImportPreview({ importRunId, pageSize: 100, signal: this.signal });
      if (!this.isActive(generation)) return;
      if (!preview.ok) return this.publish(problemProjection(preview, importRunId), false, generation);
      if (!validPreviewForRun(preview.data, summary)) return this.contractFailure(summary.version, "The preview does not match the current import version.", importRunId, generation);
      this.preview = preview.data;
    }
    const projection = await this.importProjection(summary, generation);
    if (!this.isActive(generation)) return;
    if (projection.serverVersion < this.latestImportVersion) return this.completeStaleRefresh(generation);
    this.latestImportVersion = projection.serverVersion;
    this.publish(projection, false, generation);
  }

  private async loadAllStagedRows(parseRunId: string, generation: number): Promise<readonly SafeStagedRow[] | undefined> {
    const rows: SafeStagedRow[] = [];
    const seen = new Set<string>();
    let cursor: string | undefined;
    for (let page = 0; page < 1000; page += 1) {
      const result = await this.extendedPort.listParseRows({ parseRunId, pageSize: 100, ...(cursor ? { cursor } : {}), signal: this.signal });
      if (!this.isActive(generation)) return undefined;
      if (!result.ok) return undefined;
      for (const row of result.data.items) {
        if (!isUUID(row.stagedRowId) || !row.sourceSheetName.trim() || !Number.isSafeInteger(row.rowNumber) || row.rowNumber < 1 || !isHash(row.rowHash) || seen.has(row.stagedRowId) || Object.keys(row.normalizedValues).some((key) => !/^column:[1-9][0-9]*$/.test(key) || typeof row.normalizedValues[key] !== "string")) return undefined;
        seen.add(row.stagedRowId);
        rows.push(row);
      }
      if (!result.data.nextCursor) return rows;
      if (result.data.nextCursor === cursor) return undefined;
      cursor = result.data.nextCursor;
    }
    return undefined;
  }

  private async importProjection(summary: {
    importRunId: string;
    state: string;
    version: number;
    previewHash?: string;
    approvedDecisionSetHash?: string;
    identityBindingSetHash?: string;
  }, generation: number): Promise<ImportControlRoomProjection> {
    const common = {
      serverVersion: summary.version,
      ...(summary.previewHash ? { previewHash: summary.previewHash } : {}),
      ...(summary.approvedDecisionSetHash ? { approvedDecisionSetHash: summary.approvedDecisionSetHash } : {}),
      ...(summary.identityBindingSetHash ? { identityBindingSetHash: summary.identityBindingSetHash } : {})
    };
    const rows = this.preview?.items ?? [];
    if (summary.state === "preview_ready" || summary.state === "review_in_progress" || summary.state === "approval_revoked") {
      if (!summary.previewHash) return quarantine(summary.version, "contract.incompatible", "The preview hash is missing from the import projection.", false, summary.importRunId);
      const counts = countRows(rows);
      return { ...common, kind: "partial_acceptance", importRunId: summary.importRunId, previewHash: summary.previewHash, ...counts, rowCount: rows.length };
    }
    if (summary.state === "approved") {
      if (!summary.previewHash) return quarantine(summary.version, "contract.incompatible", "The approved import is missing its preview hash.", false, summary.importRunId);
      return { ...common, kind: "awaiting_approval", importRunId: summary.importRunId, previewHash: summary.previewHash, approvedRowCount: countRows(rows).acceptedCount, rowCount: rows.length };
    }
    if (summary.state === "applying") {
      const ledgerId = this.actionCoordinates?.apply?.apply_ledger_id;
      return ledgerId ? { ...common, kind: "applying", importRunId: summary.importRunId, applyLedgerId: ledgerId } : quarantine(summary.version, "contract.incompatible", "The applying import is missing its server action coordinate.", false, summary.importRunId);
    }
    if (summary.state === "apply_failed" || summary.state === "repair_required") {
      const ledgerId = this.actionCoordinates?.repair?.apply_ledger_id;
      return ledgerId ? { ...common, kind: "repair_required", importRunId: summary.importRunId, applyLedgerId: ledgerId, reasonCode: summary.state } : quarantine(summary.version, "contract.incompatible", "The failed import is missing its server repair coordinate.", false, summary.importRunId);
    }
    if (summary.state === "applied") return this.confirmationProjection(summary, common, generation);
    if (summary.state === "created" || summary.state === "validating" || summary.state === "validation_failed") {
      return quarantine(summary.version, `import.${summary.state}`, summary.state === "validation_failed" ? "Validation requires correction before publication." : "The import is waiting for a server-derived validation input.", false, summary.importRunId);
    }
    return quarantine(summary.version, `import.${summary.state}`, "The import run cannot advance from its current backend state.", false, summary.importRunId);
  }

  private async confirmationProjection(summary: { importRunId: string; version: number }, common: Record<string, unknown>, generation: number): Promise<ImportControlRoomProjection> {
    const readConfirmation = this.extendedPort.readPublishedImportConfirmation;
    if (!readConfirmation) return quarantine(summary.version, "system.dependency_unready", "Published confirmation is not available.", true, summary.importRunId);
    const confirmation = await readConfirmation({ importRunId: summary.importRunId, signal: this.signal });
    if (!this.isActive(generation)) return quarantine(summary.version, "system.dependency_unready", "Published confirmation is no longer available.", true, summary.importRunId);
    if (!confirmation.ok) return quarantine(summary.version, confirmation.problem.code, confirmation.problem.title, confirmation.problem.retryable, summary.importRunId);
    if (confirmation.data.importRunId !== summary.importRunId || confirmation.data.version < summary.version) {
      return quarantine(summary.version, "contract.incompatible", "Published confirmation is stale or belongs to another import run.", false, summary.importRunId);
    }
    if (confirmation.data.confirmationState === "confirmed" && confirmation.data.catalogPublishLedgerId && confirmation.data.counts?.observed_current_listings !== undefined && confirmation.data.counts.observed_current_stock !== undefined) {
      return { ...common, kind: "published", serverVersion: confirmation.data.version, importRunId: summary.importRunId, catalogPublishId: confirmation.data.catalogPublishLedgerId, publishedListingCount: confirmation.data.counts.observed_current_listings, stockConfirmationCount: confirmation.data.counts.observed_current_stock };
    }
    if (confirmation.data.confirmationState === "pending") return { ...common, kind: "applying", serverVersion: confirmation.data.version, importRunId: summary.importRunId, applyLedgerId: confirmation.data.applyLedgerId ?? "pending" };
    return { ...common, kind: "repair_required", serverVersion: confirmation.data.version, importRunId: summary.importRunId, applyLedgerId: confirmation.data.applyLedgerId ?? "unavailable", reasonCode: confirmation.data.confirmationState };
  }

  private async recordRowDecision(rowNumber: number, decision: ImportRowDecision, generation = this.refreshGeneration) {
    const importRunId = this.resources.importRunId;
    const row = this.preview?.items.find((item) => item.rowNumber === rowNumber);
    if (!this.isActive(generation) || !importRunId || !row || !isPositiveInteger(this.latestImportVersion) || row.runVersion !== this.latestImportVersion) return this.contractFailure(this.latestImportVersion, "The row action coordinate is missing or stale.", importRunId, generation);
    const body: RowDecisionRequest = {
      decision,
      expected_row_version: row.decisionVersion,
      expected_run_version: row.runVersion,
      import_run_id: importRunId,
      staged_row_id: row.stagedRowId
    };
    if (decision === "edit_accept" && !row.normalizedRow) return this.contractFailure(row.runVersion, "An edited row requires a server-derived candidate.", importRunId, generation);
    if (decision === "edit_accept" && row.normalizedRow) body.approved_candidate = { fields: normalizedRowFields(row.normalizedRow) };
    const result = await this.extendedPort.writeImportRowDecision({ importRunId, decisionId: row.decisionId, decision, ...(row.normalizedRow ? { normalizedRow: row.normalizedRow } : {}), body, idempotencyKey: newIdempotencyKey(), signal: this.signal });
    if (!this.isActive(generation)) return;
    this.clearSensitiveState(generation);
    if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
    await this.refreshImport(++this.refreshGeneration);
  }

  private async approveImportRun(generation = this.refreshGeneration) {
    const importRunId = this.resources.importRunId;
    const previewHash = this.model.projection.previewHash;
    const expectedRunVersion = this.latestImportVersion;
    if (!this.isActive(generation) || !importRunId || !previewHash || !isPositiveInteger(expectedRunVersion) || !this.approvalInputSource) return this.contractFailure(expectedRunVersion, "A server-derived approval input is required before approval.", importRunId, generation);
    if (!canUseCapability(this.session.access, "catalog.import.approve")) return this.protectedHandoff("catalog_import_approve", generation);
    const body = await this.approvalInputSource({ importRunId, expectedRunVersion, expectedPreviewHash: previewHash, signal: this.signal });
    if (!this.isActive(generation)) return;
    if (!body || body.expected_run_version !== expectedRunVersion || body.expected_preview_hash !== previewHash || !isOpaqueApprovalEvidenceRef(body.approval_evidence_ref)) return this.contractFailure(expectedRunVersion, "The approval input is not the exact server-derived contract.", importRunId, generation);
    const proof = await this.obtainProof("catalog_import_approve", "catalog_import_run", importRunId, expectedRunVersion, generation);
    if (!this.isActive(generation)) return;
    if (!proof) return this.protectedHandoff("catalog_import_approve", generation);
    try {
      const result = await this.extendedPort.approveImportRun({ importRunId, body, expectedVersion: expectedRunVersion, idempotencyKey: newIdempotencyKey(), stepUpProof: proof, signal: this.signal });
      if (!this.isActive(generation)) return;
      this.clearSensitiveState(generation);
      if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
      await this.refreshImport(++this.refreshGeneration);
    } finally {
      this.clearProof(proof);
    }
  }

  private async applyImportRun(generation = this.refreshGeneration) {
    const importRunId = this.resources.importRunId;
    const body = this.actionCoordinates?.apply;
    if (!this.isActive(generation) || !importRunId || !body || !isPositiveInteger(body.expected_run_version)) return this.contractFailure(this.latestImportVersion, "The server apply coordinate is missing or incomplete.", importRunId, generation);
    if (!canUseCapability(this.session.access, "catalog.import.apply")) return this.protectedHandoff("catalog_import_apply", generation);
    const proof = await this.obtainProof("catalog_import_apply", "catalog_import_run", importRunId, body.expected_run_version, generation);
    if (!this.isActive(generation)) return;
    if (!proof) return this.protectedHandoff("catalog_import_apply", generation);
    try {
      const result = await this.extendedPort.applyImportRun({ importRunId, body, expectedVersion: body.expected_run_version, idempotencyKey: newIdempotencyKey(), stepUpProof: proof, signal: this.signal });
      if (!this.isActive(generation)) return;
      this.clearSensitiveState(generation);
      if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
      await this.refreshImport(++this.refreshGeneration);
    } finally {
      this.clearProof(proof);
    }
  }

  private async repairImportRun(command: ImportRepairCommand, generation = this.refreshGeneration) {
    const importRunId = this.resources.importRunId;
    const body = this.actionCoordinates?.repair;
    if (!this.isActive(generation) || !importRunId || !body || !isPositiveInteger(body.expected_run_version)) return this.contractFailure(this.latestImportVersion, "The server repair coordinate is missing or incomplete.", importRunId, generation);
    if (!canUseCapability(this.session.access, "catalog.import.repair")) return this.protectedHandoff("catalog_import_repair", generation);
    const proof = await this.obtainProof("catalog_import_repair", "catalog_import_run", importRunId, body.expected_run_version, generation);
    if (!this.isActive(generation)) return;
    if (!proof) return this.protectedHandoff("catalog_import_repair", generation);
    try {
      const result = await this.extendedPort.repairImportRun({ importRunId, failedApplyLedgerId: body.apply_ledger_id, command, body, expectedVersion: body.expected_run_version, idempotencyKey: newIdempotencyKey(), stepUpProof: proof, signal: this.signal });
      if (!this.isActive(generation)) return;
      this.clearSensitiveState(generation);
      if (!result.ok) return this.publish(problemProjection(result, importRunId), false, generation);
      await this.refreshImport(++this.refreshGeneration);
    } finally {
      this.clearProof(proof);
    }
  }

  private async obtainProof(actionKey: ProtectedImportAction, targetType: string, targetId: string, expectedVersion: number, generation: number): Promise<ServerIssuedStepUpProof | undefined> {
    if (!this.stepUpCoordinator || !this.isActive(generation)) return undefined;
    const proof = await this.stepUpCoordinator({ actionKey, targetType, targetId, expectedVersion, signal: this.signal });
    if (!this.isActive(generation)) return undefined;
    if (!proof || proof.action !== actionKey || proof.expectedVersion !== expectedVersion || !isIssuedProof(proof)) return undefined;
    return proof;
  }

  private clearProof(proof: ServerIssuedStepUpProof | undefined) {
    // The proof is held only in the active call closure.  Dropping the local
    // reference here is the strongest disposal available to JavaScript.
    proof = undefined;
  }

  private clearSensitiveState(generation?: number) {
    if (generation !== undefined && !this.isActive(generation)) return;
    this.preview = undefined;
    this.actionCoordinates = undefined;
    this.stagedRows = undefined;
    this.mappingSuggestions = undefined;
  }

  private ownerHandoff(action: string, generation: number) {
    this.publish(this.model.projection, false, { action, title: "An owner must complete this protected action with a fresh step-up proof." }, generation);
  }

  private protectedHandoff(action: string, generation: number) {
    this.publish(this.model.projection, false, { action, title: "An authorized operator must complete this protected action with a fresh step-up proof." }, generation);
  }

  private contractFailure(serverVersion: number, title: string, importRunId: string | undefined, generation: number) {
    this.clearSensitiveState(generation);
    this.publish(quarantine(serverVersion, "contract.incompatible", title, false, importRunId), false, generation);
  }

  private publish(
    projection: ImportControlRoomProjection,
    busy: boolean,
    protectedHandoffOrGeneration: Readonly<{ action: string; title: string }> | number | undefined,
    generation?: number
  ) {
    const protectedHandoff = typeof protectedHandoffOrGeneration === "number" ? undefined : protectedHandoffOrGeneration;
    const effectiveGeneration = typeof protectedHandoffOrGeneration === "number" ? protectedHandoffOrGeneration : generation;
    if (effectiveGeneration === undefined || !this.isActive(effectiveGeneration)) return;
    this.model = this.buildModel(projection, busy, protectedHandoff);
    for (const listener of this.listeners) listener();
  }

  private isActive(generation: number): boolean {
    return !this.disposed && !this.signal?.aborted && generation === this.refreshGeneration;
  }

  private completeStaleRefresh(generation: number): void {
    if (!this.isActive(generation)) return;
    this.publish(this.model.projection, false, generation);
  }

  private isLifecycleActive(epoch: number): boolean {
    return !this.disposed && !this.signal?.aborted && epoch === this.lifecycleEpoch;
  }

  private buildModel(projection: ImportControlRoomProjection, busy: boolean, protectedHandoff?: Readonly<{ action: string; title: string }>): SafeImportControlRoomModel {
    const actions: ImportControlRoomAction[] = [];
    const capabilities = this.session.access;
    const isOwnerSession = isOwner(this.session);
    if (!busy && projection.kind === "empty" && canUseCapability(capabilities, "upload.request")) actions.push("upload");
    if (!busy && (this.resources.uploadId || this.resources.parseRunId || this.resources.mappingRunId || this.resources.importRunId) && canUseCapability(capabilities, "upload.metadata_read")) actions.push("refresh");
    if (!busy && projection.kind === "scanning") actions.push("refresh");
    if (!busy && projection.kind === "uploaded" && this.uploadReady && !this.resources.parseRunId && canUseCapability(capabilities, "import.parser.parse.start")) actions.push("start_parse");
    if (!busy && projection.kind === "staged" && this.resources.parseRunId && canUseCapability(capabilities, "mapping.run.create")) actions.push("start_mapping");
    if (!busy && projection.kind === "mapping" && this.resources.mappingRunId) {
      actions.push("refresh");
      if (this.mappingSuggestions?.some((suggestion) => suggestion.status === "suggested") && canUseCapability(capabilities, "mapping.suggestion.review")) actions.push("review_mapping_suggestion");
      if (projection.mappingState === "review_ready" &&
        this.mappingSuggestions !== undefined &&
        this.mappingSuggestions.every(reviewedMappingSuggestion) &&
        canUseCapability(capabilities, "mapping.profile.create") &&
        !this.profile) actions.push("create_mapping_profile");
    }
    if (!busy && (this.profile?.state === "candidate" || this.profile?.state === "approved") && canUseCapability(capabilities, "mapping.profile.activate") && isOwnerSession && this.stepUpCoordinator) actions.push("activate_mapping_profile");
    if (!busy && this.profile?.state === "active" && canUseCapability(capabilities, "mapping.profile.revoke") && isOwnerSession && this.stepUpCoordinator) actions.push("revoke_mapping_profile");
    if (!busy && (projection.kind === "staged" || projection.kind === "mapping" || projection.kind === "quarantined") && this.resources.parseRunId && isPositiveInteger(this.resources.parseRunVersion) && canUseCapability(capabilities, "catalog.import.run.create") && (!this.profile || this.profile.state === "active")) actions.push("create_import_run");
    if (!busy && projection.kind === "quarantined" && (projection.problem.code === "import.created" || projection.problem.code === "import.validating" || projection.problem.code === "import.validation_failed") && canUseCapability(capabilities, "catalog.import.validate")) actions.push("validate_import_run");
    if (!busy && projection.kind === "partial_acceptance" && this.preview && canUseCapability(capabilities, "catalog.import.decision.write")) actions.push("record_row_decision");
    if (!busy && projection.kind === "partial_acceptance" && this.approvalInputSource && this.stepUpCoordinator && canUseCapability(capabilities, "catalog.import.approve")) actions.push("approve_import_run");
    if (!busy && (projection.kind === "awaiting_approval" || projection.kind === "applying") && this.actionCoordinates?.apply && this.stepUpCoordinator && canUseCapability(capabilities, "catalog.import.apply")) actions.push("apply_import_run");
    if (!busy && projection.kind === "repair_required" && this.actionCoordinates?.repair && this.stepUpCoordinator && canUseCapability(capabilities, "catalog.import.repair")) actions.push("repair_import_run");
    if (!busy && projection.kind === "quarantined" && projection.problem.code === "state.restore_required") actions.push("refresh");
    if (!busy && projection.kind === "retryable_failure" && projection.problem.retryable) actions.push("refresh");
    const derivedHandoff = protectedHandoff ?? unavailableProtectedHandoff({
      projection,
      profile: this.profile,
      isOwnerSession,
      hasCoordinator: Boolean(this.stepUpCoordinator),
      hasApprovalInput: Boolean(this.approvalInputSource),
      applyReady: Boolean(this.actionCoordinates?.apply),
      canApprove: canUseCapability(capabilities, "catalog.import.approve"),
      canApply: canUseCapability(capabilities, "catalog.import.apply"),
      canRepair: canUseCapability(capabilities, "catalog.import.repair")
    });
    return {
      projection,
      tenantLabel: safeLabel(this.session.facts.tenantId),
      storeLabel: safeLabel(this.scope.storeId),
      outletLabel: safeLabel(this.scope.outletId),
      deviceEpoch: this.deviceEpoch,
      ...this.resources,
      profile: this.profile ? safeProfile(this.profile) : undefined,
      suggestions: this.mappingSuggestions?.map(safeMappingSuggestion) ?? [],
      rows: this.preview?.items.map(safeRow) ?? [],
      ...(derivedHandoff ? { protectedHandoff: derivedHandoff } : {}),
      actions,
      busy
    };
  }
}

function unavailableProtectedHandoff(input: Readonly<{ projection: ImportControlRoomProjection; profile?: PrivateProfile; isOwnerSession: boolean; hasCoordinator: boolean; hasApprovalInput: boolean; applyReady: boolean; canApprove: boolean; canApply: boolean; canRepair: boolean }>): Readonly<{ action: string; title: string }> | undefined {
  if ((input.profile?.state === "candidate" || input.profile?.state === "approved") && (!input.isOwnerSession || !input.hasCoordinator)) return { action: "mapping_profile_activate", title: "An owner must complete mapping-profile activation with the approved step-up coordinator." };
  if (input.profile?.state === "active" && (!input.isOwnerSession || !input.hasCoordinator) && input.projection.kind === "mapping") return { action: "mapping_profile_revoke", title: "An owner must complete mapping-profile revocation with the approved step-up coordinator." };
  if (input.projection.kind === "partial_acceptance" && (!input.canApprove || !input.hasCoordinator || !input.hasApprovalInput)) return { action: "catalog_import_approve", title: "An authorized operator must complete approval with the approved step-up coordinator." };
  if ((input.projection.kind === "awaiting_approval" || input.projection.kind === "applying") && input.applyReady && (!input.canApply || !input.hasCoordinator)) return { action: "catalog_import_apply", title: "An authorized operator must complete apply with the approved step-up coordinator." };
  if (input.projection.kind === "repair_required" && (!input.canRepair || !input.hasCoordinator)) return { action: "catalog_import_repair", title: "An authorized operator must complete repair with the approved step-up coordinator." };
  return undefined;
}

function isControllerOptions(value: ControllerResources | ImportControlRoomControllerOptions): value is ImportControlRoomControllerOptions {
  return Object.prototype.hasOwnProperty.call(value, "stepUpCoordinator") || Object.prototype.hasOwnProperty.call(value, "approvalInputSource") || Object.prototype.hasOwnProperty.call(value, "initial") || Object.prototype.hasOwnProperty.call(value, "signal");
}

function isOwner(session: OperatorSession): boolean {
  return session.access.allowed && session.access.role === "owner";
}

function safeProfile(profile: PrivateProfile): SafeMappingProfile {
  return { importKind: profile.importKind, state: profile.state, profileVersion: profile.profileVersion, stateVersion: profile.stateVersion };
}

const editableMappingSuggestionTypes = new Set<MappingSuggestion["suggestionType"]>(["display_name", "category", "pack_uom"]);
const mappingSuggestionTypes = new Set<MappingSuggestion["suggestionType"]>(["column_mapping", "row_warning", "display_name", "category", "pack_uom"]);
const mappingSuggestionStatuses = new Set<MappingSuggestion["status"]>(["suggested", "accepted", "edited", "rejected", "expired"]);
const mappingSuggestionProviders = new Set<NonNullable<MappingSuggestion["provider"]>>(["none", "fake", "gemini"]);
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

function validPrivateMappingSuggestion(suggestion: MappingSuggestion, expectedMappingRunId: string): boolean {
  if (!isUUID(suggestion.mappingRunId) ||
    suggestion.mappingRunId !== expectedMappingRunId ||
    !isUUID(suggestion.suggestionId) ||
    !isPositiveInteger(suggestion.version) ||
    !mappingSuggestionTypes.has(suggestion.suggestionType) ||
    !mappingSuggestionStatuses.has(suggestion.status) ||
    (suggestion.provider !== undefined && !mappingSuggestionProviders.has(suggestion.provider)) ||
    !mappingSuggestionReasons.has(suggestion.reasonCode) ||
    !Number.isSafeInteger(suggestion.confidence) ||
    suggestion.confidence < 0 ||
    suggestion.confidence > 100 ||
    (suggestion.targetField !== undefined && !mappingTargetFields.has(suggestion.targetField))) {
    return false;
  }
  const columnSource = /^column:[1-9][0-9]*$/.test(suggestion.sourceRef);
  const rowSource = /^row:[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(suggestion.sourceRef);
  const normalizedValue = typeof suggestion.suggestedValue === "string" &&
    suggestion.suggestedValue.trim() !== "" &&
    suggestion.suggestedValue.length <= 512;
  return (suggestion.suggestionType === "column_mapping" && columnSource && suggestion.targetField !== undefined && suggestion.suggestedValue === undefined) ||
    (suggestion.suggestionType === "row_warning" && rowSource && suggestion.targetField === undefined && suggestion.suggestedValue === undefined) ||
    (suggestion.suggestionType === "display_name" && rowSource && suggestion.targetField === "display_name" && normalizedValue) ||
    (suggestion.suggestionType === "category" && rowSource && suggestion.targetField === "category" && normalizedValue) ||
    (suggestion.suggestionType === "pack_uom" && rowSource && (suggestion.targetField === "pack_size" || suggestion.targetField === "unit") && normalizedValue);
}

function reviewedMappingSuggestion(suggestion: MappingSuggestion): boolean {
  return suggestion.status === "accepted" || suggestion.status === "edited" || suggestion.status === "rejected";
}

function safeMappingSuggestion(suggestion: MappingSuggestion, index: number): SafeMappingSuggestion {
  return {
    ordinal: index + 1,
    suggestionType: suggestion.suggestionType,
    ...(suggestion.targetField ? { targetField: suggestion.targetField } : {}),
    confidence: suggestion.confidence,
    reasonCode: suggestion.reasonCode,
    status: suggestion.status,
    ...(suggestion.provider ? { provider: suggestion.provider } : {}),
    editable: suggestion.status === "suggested" && editableMappingSuggestionTypes.has(suggestion.suggestionType)
  };
}

function safeRow(row: ImportPreviewRow): SafeImportRow {
  return { rowNumber: row.rowNumber, decision: row.decision, issueCodes: [...row.issueCodes] };
}

function countRows(rows: readonly ImportPreviewRow[]) {
  let acceptedCount = 0;
  let rejectedCount = 0;
  let heldCount = 0;
  for (const row of rows) {
    if (row.decision === "accept" || row.decision === "edit_accept") acceptedCount += 1;
    else if (row.decision === "reject") rejectedCount += 1;
    else heldCount += 1;
  }
  return { acceptedCount, rejectedCount, heldCount };
}

function normalizedRowFields(row: NonNullable<ImportPreviewRow["normalizedRow"]>): Record<string, string> {
  return {
    catalog_kind: row.catalogKind,
    item_code: row.itemCode,
    display_name: row.productName,
    pack_size: row.fixedPack,
    unit: row.unitOfMeasure,
    category: row.category,
    selling_price_paise: String(row.sellingPricePaise),
    stock_quantity: String(row.integerPackStock),
    ...(row.mrpPaise === undefined ? {} : { mrp_paise: String(row.mrpPaise) }),
    ...(row.barcodeOrPlu === undefined ? {} : { barcode: row.barcodeOrPlu }),
    ...(row.brand === undefined ? {} : { brand: row.brand })
  };
}

function hasPreviewState(state: string): boolean {
  return state === "preview_ready" || state === "review_in_progress" || state === "approved" || state === "approval_revoked";
}

function validProfileResult(result: MappingProfileMutationResult, expectedProfileId?: string, expectedParseRunId?: string, expectedImportKind?: ImportKind): boolean {
  const profile = result.profile;
  return profile.mappingProfileId.trim() !== "" &&
    (!expectedProfileId || profile.mappingProfileId === expectedProfileId) &&
    (!expectedParseRunId || profile.parseRunId === expectedParseRunId) &&
    (!expectedImportKind || profile.importKind === expectedImportKind) &&
    isPositiveInteger(profile.profileVersion) &&
    isPositiveInteger(profile.stateVersion) &&
    Object.keys(profile.fieldMap).length > 0;
}

function validPreviewForRun(preview: ImportPreviewPage, summary: { importRunId: string; version: number; previewHash?: string }): boolean {
  return preview.importRunId === summary.importRunId &&
    (!summary.previewHash || preview.previewHash === summary.previewHash) &&
    preview.items.every((row) => row.stagedRowId.trim() !== "" && isPositiveInteger(row.runVersion) && row.runVersion === summary.version && isPositiveInteger(row.decisionVersion));
}

function validateActionCoordinates(state: string, value: components["schemas"]["CatalogImportActionCoordinates"] | undefined): PrivateCoordinates | "invalid" | undefined {
  if (value === undefined) {
    return state === "approved" || state === "applying" || state === "apply_failed" || state === "repair_required" ? "invalid" : undefined;
  }
  if (!isRecord(value)) return "invalid";
  const hasApply = Object.prototype.hasOwnProperty.call(value, "apply");
  const hasRepair = Object.prototype.hasOwnProperty.call(value, "repair");
  if (hasApply === hasRepair) return "invalid";
  if (hasApply && (state !== "approved" && state !== "applying")) return "invalid";
  if (hasRepair && state !== "apply_failed" && state !== "repair_required") return "invalid";
  if (hasApply && validApplyBody(value.apply)) return { apply: value.apply };
  if (hasRepair && validRepairBody(value.repair)) return { repair: value.repair };
  return "invalid";
}

function validApplyBody(value: unknown): value is components["schemas"]["CatalogImportApplyRequest"] {
  if (!isRecord(value) || !isUUID(value.apply_ledger_id) || !isHash(value.approval_evidence_hash) || !isHash(value.approved_decision_set_hash) || !isHash(value.approved_rows_hash) || !isHash(value.catalog_publish_rows_hash) || !isHash(value.identity_binding_set_hash) || !isHash(value.preview_hash) || !isHash(value.provenance_hash) || !isPositiveInteger(value.expected_apply_version) || !isPositiveInteger(value.expected_run_version)) return false;
  return value.expected_attempt_fence_digest === undefined || isHash(value.expected_attempt_fence_digest);
}

function validRepairBody(value: unknown): value is components["schemas"]["CatalogImportRepairRequest"] {
  if (!isRecord(value) || !isHash(value.after_hash) || !isRecord(value.agreement) || !isUUID(value.apply_ledger_id) || !isHash(value.before_hash) || !isHash(value.catalog_publish_rows_hash) || !isHash(value.recovery_fact_digest) || !isUUID(value.recovery_evidence_id) || !isPositiveInteger(value.expected_apply_version) || !isPositiveInteger(value.expected_run_version) || !["confirmed_rollback", "confirmed_committed", "ambiguous_or_mismatch"].includes(value.classification as string)) return false;
  const agreement = value.agreement;
  return isUUID(agreement.apply_ledger_id) && isHash(agreement.catalog_publish_input_hash) && isUUID(agreement.catalog_publish_ledger_id) && isHash(agreement.identity_binding_set_hash) && isHash(agreement.stored_response_hash);
}

function buildValidationBody(rows: readonly SafeStagedRow[], expected: Readonly<{
  importRunId: string;
  parseRunId: string;
  parseRunVersion: number;
  expectedRunVersion: number;
  stockMutationMode: "apply_stock" | "catalog_only";
  profile?: PrivateProfile;
}>): ValidateRequest | undefined {
  if (!expected.profile) return undefined;
  const bodyRows: components["schemas"]["CatalogImportPreviewInputRow"][] = [];
  for (const row of rows) {
    const fields: Record<string, string> = {};
    for (const [targetField, sourceRef] of Object.entries(expected.profile.fieldMap)) {
      if (typeof sourceRef !== "string" || !/^column:[1-9][0-9]*$/.test(sourceRef)) return undefined;
      const value = row.normalizedValues[sourceRef];
      if (typeof value !== "string") return undefined;
      fields[targetField] = value;
    }
    const issues: components["schemas"]["CatalogImportPreviewInputRow"]["issues"] = [];
    for (const issue of row.issueCodes) {
      if (!catalogIssueCodes.has(issue as CatalogIssueCode)) return undefined;
      issues.push(issue as CatalogIssueCode);
    }
    bodyRows.push({
      coordinate: {
        staged_row_id: row.stagedRowId,
        source_row_number: row.rowNumber,
        source_sheet_name: row.sourceSheetName,
        row_sha256: row.rowHash
      },
      candidate: { fields },
      decision: "hold",
      decision_version: 1,
      issues
    });
  }
  return {
    expected_run_version: expected.expectedRunVersion,
    parse_run_id: expected.parseRunId,
    parse_run_version: expected.parseRunVersion,
    rows: bodyRows,
    stock_mutation_mode: expected.stockMutationMode,
    mapping_profile: { profile_id: expected.profile.mappingProfileId, version: expected.profile.profileVersion }
  };
}

type CatalogIssueCode =
  | "catalog_import.missing_required_field"
  | "catalog_import.duplicate_identity"
  | "catalog_import.missing_price"
  | "catalog_import.missing_stock"
  | "catalog_import.suspicious_unit"
  | "catalog_import.price_above_mrp"
  | "catalog_import.unsafe_image"
  | "catalog_import.inactive_row"
  | "catalog_import.stock_observation_failure";

const catalogIssueCodes = new Set<CatalogIssueCode>([
  "catalog_import.missing_required_field",
  "catalog_import.duplicate_identity",
  "catalog_import.missing_price",
  "catalog_import.missing_stock",
  "catalog_import.suspicious_unit",
  "catalog_import.price_above_mrp",
  "catalog_import.unsafe_image",
  "catalog_import.inactive_row",
  "catalog_import.stock_observation_failure"
]);

function uploadProjection(uploadId: string, state: string): ImportControlRoomProjection {
  if (state === "ready") return { kind: "uploaded", serverVersion: 0, uploadId };
  if (["quarantined", "failed_validation", "failed_processing", "cancelled", "deleted"].includes(state)) return quarantine(0, `upload.${state}`, "The upload cannot advance without operator review.", false);
  return { kind: "scanning", serverVersion: 0, uploadId };
}

function parseProjection(summary: { parseRunId: string; uploadId: string; version: number; state: string; stagedRowCount?: number }): ImportControlRoomProjection {
  if (summary.state === "staged" && summary.stagedRowCount !== undefined) return { kind: "staged", serverVersion: summary.version, uploadId: summary.uploadId, parseRunId: summary.parseRunId, rowCount: summary.stagedRowCount, parseRunVersion: summary.version };
  if (["created", "upload_verified", "parsing"].includes(summary.state)) return { kind: "scanning", serverVersion: summary.version, uploadId: summary.uploadId };
  return quarantine(summary.version, `parse.${summary.state}`, "The parse run cannot advance from its current backend state.", false);
}

function problemProjection<T>(result: Extract<PortResult<T>, { ok: false }>, importRunId?: string): ImportControlRoomProjection {
  if (result.problem.code === "contract.incompatible") return quarantine(result.serverVersion ?? 0, result.problem.code, result.problem.title, false, importRunId);
  return { kind: "retryable_failure", serverVersion: result.serverVersion ?? 0, problem: result.problem };
}

function quarantine(serverVersion: number, code: string, title: string, retryable: boolean, importRunId?: string): ImportControlRoomProjection {
  const problem: ImportControlRoomProblem = { code, title, retryable };
  return { kind: "quarantined", serverVersion, problem, ...(importRunId ? { importRunId } : {}) };
}

function safeLabel(value: string): string {
  return value.length > 18 ? `${value.slice(0, 8)}…${value.slice(-6)}` : value;
}

function isPositiveInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}

function isUUID(value: unknown): value is string {
  return typeof value === "string" && /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(value);
}

function isHash(value: unknown): value is string {
  return typeof value === "string" && /^sha256:[0-9a-f]{64}$/.test(value);
}

function isIssuedProof(value: ServerIssuedStepUpProof): boolean {
  if (value.opaqueProof.trim() === "" || value.actorReference.trim() === "" || value.scopeReference.trim() === "" || value.targetHash.trim() === "") return false;
  const expiresAt = Date.parse(value.expiresAt);
  return Number.isFinite(expiresAt) && expiresAt > Date.now();
}

function isOpaqueApprovalEvidenceRef(value: unknown): value is string {
  return typeof value === "string" && value.trim() !== "" && value.length <= 256;
}

function isRecord(value: unknown): value is Record<string, any> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}

async function sha256(file: Blob): Promise<string> {
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer());
  return `sha256:${Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}
