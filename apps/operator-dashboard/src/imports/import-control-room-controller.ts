import { newIdempotencyKey, type OperatorSession } from "../auth/operator-session-bootstrap";
import { canUseCapability } from "../auth/operator-access";
import type {
  ImportControlRoomPort,
  ImportKind,
  MappingProviderMode,
  PortResult
} from "./import-control-room-port";
import type {
  ImportControlRoomProblem,
  ImportControlRoomProjection
} from "./import-control-room-model";

export type ImportControlRoomAction =
  | "upload"
  | "refresh"
  | "start_parse"
  | "start_mapping";

export type ImportControlRoomIntent =
  | Readonly<{ type: "upload"; file: File; importKind: ImportKind }>
  | Readonly<{ type: "refresh" }>
  | Readonly<{ type: "start_parse" }>
  | Readonly<{ type: "start_mapping"; providerMode: MappingProviderMode }>;

export type SafeImportControlRoomModel = Readonly<{
  projection: ImportControlRoomProjection;
  tenantLabel: string;
  storeLabel: string;
  outletLabel: string;
  deviceEpoch: string;
  uploadId?: string;
  parseRunId?: string;
  mappingRunId?: string;
  importRunId?: string;
  actions: readonly ImportControlRoomAction[];
  busy: boolean;
}>;

type ControllerResources = {
  uploadId?: string;
  parseRunId?: string;
  mappingRunId?: string;
  importRunId?: string;
  importKind?: ImportKind;
};

export class ImportControlRoomController {
  private readonly listeners = new Set<() => void>();
  private readonly resources: ControllerResources;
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
  private model: SafeImportControlRoomModel;

  constructor(
    private readonly port: ImportControlRoomPort,
    private readonly session: OperatorSession,
    private readonly scope: Readonly<{ storeId: string; outletId: string }>,
    private readonly deviceEpoch: string,
    initial: ControllerResources = {}
  ) {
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

  async dispatch(intent: ImportControlRoomIntent): Promise<void> {
    if (!this.model.actions.includes(intent.type as ImportControlRoomAction)) return;
    this.publish(this.model.projection, true);
    try {
      if (intent.type === "upload") await this.upload(intent.file, intent.importKind);
      if (intent.type === "refresh") await this.refresh();
      if (intent.type === "start_parse") await this.startParse();
      if (intent.type === "start_mapping") await this.startMapping(intent.providerMode);
    } catch (error) {
      if (error instanceof DOMException && error.name === "AbortError") return;
      this.publish(quarantine(
        this.model.projection.serverVersion,
        "system.dependency_unready",
        "The import workspace could not complete the requested read.",
        true,
        this.resources.importRunId
      ), false);
    }
  }

  async refresh(): Promise<void> {
    if (this.resources.importRunId) return this.refreshImport();
    if (this.resources.mappingRunId) return this.refreshMapping();
    if (this.resources.parseRunId) return this.refreshParse();
    if (this.resources.uploadId) return this.refreshUpload();
    this.publish({ kind: "empty", serverVersion: 0 }, false);
  }

  private async upload(file: File, importKind: ImportKind) {
    if (!this.uploadReplay || this.uploadReplay.file !== file || this.uploadReplay.importKind !== importKind) {
      this.uploadReplay = {
        idempotencyKey: newIdempotencyKey(),
        file,
        importKind,
        filename: file.name,
        contentType: file.type || "text/csv",
        sizeBytes: file.size,
        contentSha256: await sha256(file)
      };
    }
    const result = await this.port.createUpload({ ...this.uploadReplay, source: file });
    if (!result.ok) return this.publish(problemProjection(result), false);
    this.resources.uploadId = result.data.uploadId;
    this.resources.importKind = importKind;
    this.uploadReplay = undefined;
    this.publish(uploadProjection(result.data.uploadId, result.data.state), false);
    await this.refreshUpload();
  }

  private async refreshUpload() {
    const uploadId = this.resources.uploadId;
    if (!uploadId) return;
    const result = await this.port.readUploadMetadata({ uploadId });
    if (!result.ok) return this.publish(problemProjection(result, uploadId), false);
    this.uploadReady = result.data.state === "ready";
    this.publish(uploadProjection(uploadId, result.data.state), false);
  }

  private async startParse() {
    if (!this.resources.uploadId || !this.resources.importKind) return;
    const result = await this.port.createParseRun({
      uploadId: this.resources.uploadId,
      importKind: this.resources.importKind,
      idempotencyKey: newIdempotencyKey()
    });
    if (!result.ok) return this.publish(problemProjection(result), false);
    this.resources.parseRunId = result.data.parseRunId;
    this.publish(parseProjection(result.data), false);
  }

  private async refreshParse() {
    const parseRunId = this.resources.parseRunId;
    if (!parseRunId) return;
    const result = await this.port.readParseRunSummary({ parseRunId });
    if (!result.ok) return this.publish(problemProjection(result), false);
    this.publish(parseProjection(result.data), false);
  }

  private async startMapping(providerMode: MappingProviderMode) {
    if (!this.resources.parseRunId) return;
    const result = await this.port.createMappingRun({
      parseRunId: this.resources.parseRunId,
      providerMode,
      idempotencyKey: newIdempotencyKey()
    });
    if (!result.ok) return this.publish(problemProjection(result), false);
    this.resources.mappingRunId = result.data.mappingRunId;
    await this.refreshMapping();
  }

  private async refreshMapping() {
    const mappingRunId = this.resources.mappingRunId;
    if (!mappingRunId) return;
    const [run, suggestions] = await Promise.all([
      this.port.readMappingRun({ mappingRunId }),
      this.port.listMappingSuggestions({ mappingRunId, pageSize: 100 })
    ]);
    if (!run.ok) return this.publish(problemProjection(run), false);
    if (!suggestions.ok) return this.publish(problemProjection(suggestions), false);
    if (["failed_schema", "failed_provider", "rejected_suspicious", "cancelled", "expired"].includes(run.data.state)) {
      return this.publish(quarantine(
        0,
        `mapping.${run.data.state}`,
        "The mapping run cannot advance from its current backend state.",
        false
      ), false);
    }
    const reviewedCount = suggestions.data.items.filter((item) => item.status !== "suggested").length;
    this.publish({
      kind: "mapping",
      serverVersion: 0,
      parseRunId: run.data.parseRunId,
      mappingRunId,
      reviewedCount,
      suggestionCount: suggestions.data.items.length
    }, false);
  }

  private async refreshImport() {
    const importRunId = this.resources.importRunId;
    if (!importRunId) return;
    const result = await this.port.readImportRun({ importRunId });
    if (!result.ok) return this.publish(problemProjection(result, importRunId), false);
    this.publish(quarantine(
      result.data.version,
      "contract.owner_coordinates_unavailable",
      "The generated owner contract does not expose the exact action coordinates for this state.",
      false,
      importRunId
    ), false);
  }

  private publish(projection: ImportControlRoomProjection, busy: boolean) {
    this.model = this.buildModel(projection, busy);
    for (const listener of this.listeners) listener();
  }

  private buildModel(projection: ImportControlRoomProjection, busy: boolean): SafeImportControlRoomModel {
    const actions: ImportControlRoomAction[] = [];
    const capabilities = this.session.access;
    if (!busy && projection.kind === "empty" && canUseCapability(capabilities, "upload.request")) actions.push("upload");
    if (!busy && this.resources.uploadId && canUseCapability(capabilities, "upload.metadata_read")) actions.push("refresh");
    if (!busy && projection.kind === "scanning") actions.push("refresh");
    if (!busy && projection.kind === "uploaded" && this.uploadReady && !this.resources.parseRunId && canUseCapability(capabilities, "import.parser.parse.start")) actions.push("start_parse");
    if (!busy && projection.kind === "staged" && this.resources.parseRunId && canUseCapability(capabilities, "mapping.run.create")) actions.push("start_mapping");
    if (!busy && projection.kind === "mapping" && canUseCapability(capabilities, "mapping.run.read")) actions.push("refresh");
    if (!busy && projection.kind === "quarantined" && projection.problem.code === "state.restore_required") actions.push("refresh");
    if (!busy && projection.kind === "retryable_failure" && projection.problem.retryable) actions.push("refresh");
    return {
      projection,
      tenantLabel: safeLabel(this.session.facts.tenantId),
      storeLabel: safeLabel(this.scope.storeId),
      outletLabel: safeLabel(this.scope.outletId),
      deviceEpoch: this.deviceEpoch,
      ...this.resources,
      actions,
      busy
    };
  }
}

function uploadProjection(uploadId: string, state: string): ImportControlRoomProjection {
  if (state === "ready") {
    return { kind: "uploaded", serverVersion: 0, uploadId };
  }
  if (["quarantined", "failed_validation", "failed_processing", "cancelled", "deleted"].includes(state)) {
    return quarantine(0, `upload.${state}`, "The upload cannot advance without operator review.", false);
  }
  return { kind: "scanning", serverVersion: 0, uploadId };
}

function parseProjection(summary: {
  parseRunId: string;
  uploadId: string;
  state: string;
  stagedRowCount?: number;
}): ImportControlRoomProjection {
  if (summary.state === "staged" && summary.stagedRowCount !== undefined) {
    return {
      kind: "staged",
      serverVersion: 0,
      uploadId: summary.uploadId,
      parseRunId: summary.parseRunId,
      rowCount: summary.stagedRowCount
    };
  }
  if (["created", "upload_verified", "parsing"].includes(summary.state)) {
    return { kind: "scanning", serverVersion: 0, uploadId: summary.uploadId };
  }
  return quarantine(0, `parse.${summary.state}`, "The parse run cannot advance from its current backend state.", false);
}

function problemProjection<T>(result: Extract<PortResult<T>, { ok: false }>, importRunId?: string): ImportControlRoomProjection {
  if (result.problem.code === "contract.incompatible") {
    return quarantine(result.serverVersion ?? 0, result.problem.code, result.problem.title, false, importRunId);
  }
  return {
    kind: "retryable_failure",
    serverVersion: result.serverVersion ?? 0,
    problem: result.problem
  };
}

function quarantine(
  serverVersion: number,
  code: string,
  title: string,
  retryable: boolean,
  importRunId?: string
): ImportControlRoomProjection {
  const problem: ImportControlRoomProblem = { code, title, retryable };
  return {
    kind: "quarantined",
    serverVersion,
    problem,
    ...(importRunId ? { importRunId } : {})
  };
}

function safeLabel(value: string): string {
  return value.length > 18 ? `${value.slice(0, 8)}…${value.slice(-6)}` : value;
}

async function sha256(file: Blob): Promise<string> {
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer());
  return `sha256:${Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}
