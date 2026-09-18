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
  };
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

function isSha256(input: string): boolean {
  return /^sha256:[0-9a-f]{64}$/.test(input);
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
