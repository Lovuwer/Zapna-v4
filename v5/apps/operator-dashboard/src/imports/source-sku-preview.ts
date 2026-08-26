import type { OperatorAuthMode } from "../config/operator-runtime-config";

export type SourceSkuPreviewInputRow = Readonly<{
  sourceRowNumber: number;
  values: readonly string[];
}>;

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

export type SourceSkuPreviewResponse = Readonly<{
  mappingProfileId: string;
  summary: Readonly<{
    total: number;
    ready: number;
    errors: number;
    warnings: number;
  }>;
  rows: readonly SourceSkuPreviewRow[];
}>;

export type SourceSkuPreviewProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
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
    rows: readonly SourceSkuPreviewInputRow[];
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
      const parsed = parsePreview(payload);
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
        { mappingProfileId: input.mappingProfileId, rows: input.rows },
        input.signal,
      );
      if (!result.ok || result.data.mappingProfileId === input.mappingProfileId) return result;
      return { ok: false, problem: { code: "contract.incompatible", title: "The Source SKU preview belongs to a different mapping profile.", retryable: false } };
    }
  };
}

function parsePreview(input: unknown): SourceSkuPreviewResponse | null {
  if (!isRecord(input) || typeof input.mappingProfileId !== "string" || !isRecord(input.summary) || !Array.isArray(input.rows)) return null;
  const summary = input.summary;
  if (!nonNegativeInteger(summary.total) || !nonNegativeInteger(summary.ready) || !nonNegativeInteger(summary.errors) || !nonNegativeInteger(summary.warnings)) return null;

  const rows: SourceSkuPreviewRow[] = [];
  for (const rawRow of input.rows) {
    const row = parsePreviewRow(rawRow);
    if (!row) return null;
    rows.push(row);
  }
  const ready = rows.filter((row) => row.status === "ready").length;
  const errors = rows.length - ready;
  const warnings = rows.reduce((total, row) => total + row.warnings.length, 0);
  if (summary.total !== rows.length || summary.ready !== ready || summary.errors !== errors || summary.warnings !== warnings) return null;
  return {
    mappingProfileId: input.mappingProfileId,
    summary: {
      total: summary.total,
      ready: summary.ready,
      errors: summary.errors,
      warnings: summary.warnings
    },
    rows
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
    return { ok: false, problem: { code: payload.code, title: payload.title, retryable: status >= 500 } };
  }
  return { ok: false, problem: { code: "system.dependency_unready", title: "The Source SKU preview request failed.", retryable: status >= 500 } };
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
