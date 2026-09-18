import type { OperatorAuthMode } from "../config/operator-runtime-config";

export type SourceSkuPreviewIssue = Readonly<{
  code: string;
  field: string;
  message: string;
}>;

export type SourceSkuPreviewRow = Readonly<{
  sourceRowNumber: number;
  status: "ready" | "error";
  sourceFacts: Readonly<{
    sourceProductIdentity: string | null;
    itemCode: string | null;
    barcode: string | null;
    rawName: string | null;
    mrp: string | null;
    sellingPrice: string | null;
    stock: string | null;
  }>;
  normalized: Readonly<{
    itemCode: string | null;
    barcode: string | null;
    rawName: string | null;
    mrpPaise: number | null;
    sellingPricePaise: number | null;
    stockQuantity: number | null;
    onlineStockQuantity: number | null;
  }>;
  errors: readonly SourceSkuPreviewIssue[];
  warnings: readonly SourceSkuPreviewIssue[];
}>;

type SourceSkuPreviewBody = Readonly<{
  mappingProfileId: string;
  summary: Readonly<{
    total: number;
    ready: number;
    errors: number;
    warnings: number;
  }>;
  rows: readonly SourceSkuPreviewRow[];
  page: Readonly<{
    pageSize: number;
    nextCursor?: string;
  }>;
}>;

type StagedSourceSkuCoordinates = Readonly<{
  parseRunId: string;
  parseRunVersion: number;
}>;

type ImportSnapshotSourceSkuCoordinates = Readonly<{
  importSnapshotId: string;
  importSnapshotVersion: number;
  sourceShapeHash: string;
  mappingProfileVersion: number;
  reconciliation: Readonly<{
    detected: number;
    parseValid: number;
    parserError: number;
    materialized: number;
    ready: number;
    errors: number;
  }>;
}>;

export type SourceSkuPreviewResponse = Readonly<
  SourceSkuPreviewBody & (StagedSourceSkuCoordinates | ImportSnapshotSourceSkuCoordinates)
>;

export type SourceSkuPreviewProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
  mappingReviewRequired?: true;
}>;

export type SourceSkuPreviewViewState = Readonly<{
  data?: SourceSkuPreviewResponse;
  busy?: boolean;
  problem?: SourceSkuPreviewProblem;
}>;

export type SourceSkuPreviewResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: SourceSkuPreviewProblem }>;

export type SourceSkuPreviewPort = Readonly<{
  preview(input: Readonly<{
    scope: Readonly<{ storeId: string; outletId: string }>;
    mappingProfileId: string;
    parseRunId: string;
    parseRunVersion: number;
    pageSize?: number;
    cursor?: string;
    signal?: AbortSignal;
  }>): Promise<SourceSkuPreviewResult<SourceSkuPreviewResponse>>;
}>;

export function createSourceSkuPreviewClient(options: Readonly<{
  authMode: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof: (signal?: AbortSignal) => Promise<string>;
  fetch?: typeof globalThis.fetch;
}>): SourceSkuPreviewPort {
  const fetchImpl = options.fetch ?? globalThis.fetch;

  async function request(
    path: string,
    body: unknown,
    signal?: AbortSignal,
  ): Promise<SourceSkuPreviewResult<SourceSkuPreviewResponse>> {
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
      const parsed = parseSourceSkuPreviewResponse(payload);
      if (!parsed) return { ok: false, problem: { code: "contract.incompatible", title: "The Source SKU preview response is not usable.", retryable: false } };
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The Source SKU preview service is unavailable.", retryable: true } };
    }
  }

  return {
    preview: async (input) => {
      const result = await request(
        `/api/v1/stores/${encodeURIComponent(input.scope.storeId)}/outlets/${encodeURIComponent(input.scope.outletId)}/operator/source-sku-previews`,
        {
          mappingProfileId: input.mappingProfileId,
          parseRunId: input.parseRunId,
          parseRunVersion: input.parseRunVersion,
          pageSize: input.pageSize ?? 100,
          ...(input.cursor ? { cursor: input.cursor } : {})
        },
        input.signal,
      );
      if (!result.ok) return result;
      if (
        result.data.mappingProfileId !== input.mappingProfileId ||
        !("parseRunId" in result.data) ||
        result.data.parseRunId !== input.parseRunId ||
        result.data.parseRunVersion !== input.parseRunVersion
      ) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The Source SKU preview belongs to a different staged import.", retryable: false } };
      }
      return result;
    }
  };
}

export function parseSourceSkuPreviewResponse(input: unknown): SourceSkuPreviewResponse | null {
  if (
    !isRecord(input) ||
    typeof input.mappingProfileId !== "string" ||
    !isRecord(input.summary) ||
    !Array.isArray(input.rows) ||
    !isRecord(input.page)
  ) return null;

  const hasParseRun = typeof input.parseRunId === "string" && positiveInteger(input.parseRunVersion);
  const hasImportSnapshot =
    typeof input.importSnapshotId === "string" &&
    positiveInteger(input.importSnapshotVersion) &&
    typeof input.sourceShapeHash === "string" &&
    /^sha256:[0-9a-f]{64}$/.test(input.sourceShapeHash) &&
    positiveInteger(input.mappingProfileVersion) &&
    isRecord(input.reconciliation);
  if (hasParseRun === hasImportSnapshot) return null;

  const summary = input.summary;
  if (
    !nonNegativeInteger(summary.total) ||
    !nonNegativeInteger(summary.ready) ||
    !nonNegativeInteger(summary.errors) ||
    !nonNegativeInteger(summary.warnings) ||
    summary.ready + summary.errors !== summary.total
  ) return null;

  const pageSize = input.page.pageSize;
  const nextCursor = input.page.nextCursor;
  if (!positiveInteger(pageSize) || pageSize > 100) return null;
  if (nextCursor !== undefined && (typeof nextCursor !== "string" || nextCursor.length === 0)) return null;
  if (input.rows.length > pageSize) return null;

  const rows: SourceSkuPreviewRow[] = [];
  for (const rawRow of input.rows) {
    const row = parsePreviewRow(rawRow);
    if (!row) return null;
    rows.push(row);
  }
  const visibleReady = rows.filter((row) => row.status === "ready").length;
  const visibleErrors = rows.length - visibleReady;
  const visibleWarnings = rows.reduce((total, row) => total + row.warnings.length, 0);
  if (visibleReady > summary.ready || visibleErrors > summary.errors || visibleWarnings > summary.warnings) return null;

  const body: SourceSkuPreviewBody = {
    mappingProfileId: input.mappingProfileId,
    summary: {
      total: summary.total,
      ready: summary.ready,
      errors: summary.errors,
      warnings: summary.warnings
    },
    rows,
    page: {
      pageSize,
      ...(typeof nextCursor === "string" ? { nextCursor } : {})
    }
  };

  if (hasParseRun) {
    return {
      ...body,
      parseRunId: input.parseRunId as string,
      parseRunVersion: input.parseRunVersion as number,
    };
  }

  const reconciliation = input.reconciliation as Record<string, unknown>;
  if (
    !nonNegativeInteger(reconciliation.detected) ||
    !nonNegativeInteger(reconciliation.parseValid) ||
    !nonNegativeInteger(reconciliation.parserError) ||
    !nonNegativeInteger(reconciliation.materialized) ||
    !nonNegativeInteger(reconciliation.ready) ||
    !nonNegativeInteger(reconciliation.errors) ||
    reconciliation.parseValid + reconciliation.parserError !== reconciliation.detected ||
    reconciliation.materialized !== reconciliation.detected ||
    reconciliation.ready + reconciliation.errors !== reconciliation.materialized ||
    summary.total !== reconciliation.materialized ||
    summary.ready !== reconciliation.ready ||
    summary.errors !== reconciliation.errors
  ) return null;

  return {
    ...body,
    importSnapshotId: input.importSnapshotId as string,
    importSnapshotVersion: input.importSnapshotVersion as number,
    sourceShapeHash: input.sourceShapeHash as string,
    mappingProfileVersion: input.mappingProfileVersion as number,
    reconciliation: {
      detected: reconciliation.detected,
      parseValid: reconciliation.parseValid,
      parserError: reconciliation.parserError,
      materialized: reconciliation.materialized,
      ready: reconciliation.ready,
      errors: reconciliation.errors,
    },
  };
}

function parsePreviewRow(input: unknown): SourceSkuPreviewRow | null {
  if (!isRecord(input) || !positiveInteger(input.sourceRowNumber) || (input.status !== "ready" && input.status !== "error") || !isRecord(input.sourceFacts) || !isRecord(input.normalized) || !Array.isArray(input.errors) || !Array.isArray(input.warnings)) return null;
  const sourceFacts = input.sourceFacts;
  if (!nullableString(sourceFacts.sourceProductIdentity) || !nullableString(sourceFacts.itemCode) || !nullableString(sourceFacts.barcode) || !nullableString(sourceFacts.rawName) || !nullableString(sourceFacts.mrp) || !nullableString(sourceFacts.sellingPrice) || !nullableString(sourceFacts.stock)) return null;
  const normalized = input.normalized;
  if (!nullableString(normalized.itemCode) || !nullableString(normalized.barcode) || !nullableString(normalized.rawName) || !nullableNumber(normalized.mrpPaise) || !nullableNumber(normalized.sellingPricePaise) || !nullableNumber(normalized.stockQuantity) || !nullableNumber(normalized.onlineStockQuantity)) return null;

  const errors = parseIssues(input.errors);
  const warnings = parseIssues(input.warnings);
  if (!errors || !warnings) return null;
  return {
    sourceRowNumber: input.sourceRowNumber,
    status: input.status,
    sourceFacts: {
      sourceProductIdentity: sourceFacts.sourceProductIdentity,
      itemCode: sourceFacts.itemCode,
      barcode: sourceFacts.barcode,
      rawName: sourceFacts.rawName,
      mrp: sourceFacts.mrp,
      sellingPrice: sourceFacts.sellingPrice,
      stock: sourceFacts.stock
    },
    normalized: {
      itemCode: normalized.itemCode,
      barcode: normalized.barcode,
      rawName: normalized.rawName,
      mrpPaise: normalized.mrpPaise,
      sellingPricePaise: normalized.sellingPricePaise,
      stockQuantity: normalized.stockQuantity,
      onlineStockQuantity: normalized.onlineStockQuantity
    },
    errors,
    warnings
  };
}

function parseIssues(input: unknown): SourceSkuPreviewIssue[] | null {
  if (!Array.isArray(input)) return null;
  const issues: SourceSkuPreviewIssue[] = [];
  for (const rawIssue of input) {
    if (!isRecord(rawIssue) || typeof rawIssue.code !== "string" || typeof rawIssue.field !== "string" || typeof rawIssue.message !== "string") return null;
    issues.push({ code: rawIssue.code, field: rawIssue.field, message: rawIssue.message });
  }
  return issues;
}

function nullableString(value: unknown): value is string | null {
  return value === null || typeof value === "string";
}

function nullableNumber(value: unknown): value is number | null {
  return value === null || (typeof value === "number" && Number.isSafeInteger(value));
}

function positiveInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value > 0;
}

function nonNegativeInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value) && value >= 0;
}

function problem(payload: unknown, status: number): SourceSkuPreviewResult<never> {
  if (isRecord(payload) && typeof payload.code === "string" && typeof payload.title === "string") {
    return {
      ok: false,
      problem: {
        code: payload.code,
        title: payload.title,
        retryable: status >= 500,
        ...(payload.mappingReviewRequired === true ? { mappingReviewRequired: true as const } : {}),
      },
    };
  }
  return { ok: false, problem: { code: "system.dependency_unready", title: "The Source SKU preview request failed.", retryable: status >= 500 } };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
