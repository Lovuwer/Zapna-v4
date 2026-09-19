import type { OperatorAuthMode } from "../config/operator-runtime-config";

export type CatalogPublicationProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
  mappingReviewRequired?: true;
}>;

export type CatalogPublicationListingFacts = Readonly<{
  sellingPricePaise: number;
  mrpPaise: number | null;
  stockQuantity: number;
  onlineStockQuantity: number;
  available: boolean;
}>;

export type CatalogPublicationAnomaly = Readonly<{
  code: string;
  message: string;
}>;

export type CatalogPublicationPreviewRow = Readonly<{
  sourceRowNumber: number | null;
  sourceProductIdentity: string | null;
  kind: "created_listing" | "listing_change" | "newly_unavailable" | "enrichment_exception" | "validation_failure" | "quarantined_conflict";
  before: CatalogPublicationListingFacts | null;
  after: CatalogPublicationListingFacts | null;
  changes: readonly ("price_mrp" | "stock" | "availability")[];
  anomalies: readonly CatalogPublicationAnomaly[];
}>;

export type CatalogPublicationCustomerVariant = Readonly<{
  id: string;
  label: string;
  price: number;
  mrp: number;
  displayPrice: string;
  displayOriginalPrice?: string;
  displayDiscount?: string;
  unitLabel: string;
  inStock: boolean;
}>;

export type CatalogPublicationCustomerProduct = Readonly<{
  id: string;
  name: string;
  images: readonly string[];
  categoryId: string;
  subcategoryId?: string;
  etaMins: number;
  brand?: string;
  isVeg?: boolean;
  tagline?: string;
  soldOut: boolean;
  variants: readonly CatalogPublicationCustomerVariant[];
}>;

export type CatalogPublicationPreview = Readonly<{
  importId: string;
  previewToken: string;
  mappingProfileId: string;
  parseRunId: string;
  parseRunVersion: number;
  summary: Readonly<{
    createdListings: number;
    priceMrpChanges: number;
    stockChanges: number;
    newlyUnavailable: number;
    enrichmentExceptions: number;
    validationFailures: number;
    quarantinedConflicts: number;
    anomalies: number;
  }>;
  customerPreview: Readonly<{
    readyListingCount: number;
    products: readonly CatalogPublicationCustomerProduct[];
  }>;
  rows: readonly CatalogPublicationPreviewRow[];
  disappearance?: Readonly<{
    count: number;
    suspiciousMassDisappearance: boolean;
    confirmationToken: string;
    massDisappearanceConfirmationToken?: string;
  }>;
}>;

export type CatalogPublicationApplied = Readonly<{
  importId: string;
}>;

export type CatalogPublicationRollback = Readonly<{
  importId: string;
  state: "rolled_back" | "already_rolled_back";
}>;

export type CatalogPublicationViewState = Readonly<{
  preview?: CatalogPublicationPreview;
  applied?: CatalogPublicationApplied;
  rollback?: CatalogPublicationRollback;
  busy?: boolean;
  problem?: CatalogPublicationProblem;
}>;

export type CatalogPublicationResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: CatalogPublicationProblem }>;

export function createCatalogPublicationClient(options: Readonly<{
  authMode: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof: (signal?: AbortSignal) => Promise<string>;
  fetch?: typeof globalThis.fetch;
}>) {
  const fetchImpl = options.fetch ?? globalThis.fetch;

  async function request(
    path: string,
    body: unknown,
    signal?: AbortSignal,
  ): Promise<CatalogPublicationResult<unknown>> {
    try {
      const proof = await options.deviceBindingProof(signal);
      if (typeof proof !== "string" || proof.trim() === "") {
        return { ok: false, problem: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const headers = new Headers({
        "content-type": "application/json",
        "X-Zapna-Client-Surface": "operator_web",
        "X-Device-Binding-Proof": proof.trim(),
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
        signal,
      });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return problem(payload, response.status);
      return { ok: true, data: payload };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The catalog import service is unavailable.", retryable: true } };
    }
  }

  return {
    preview: async (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      mappingProfileId: string;
      parseRunId: string;
      parseRunVersion: number;
      enrichmentReviewId: string;
      signal?: AbortSignal;
    }>): Promise<CatalogPublicationResult<CatalogPublicationPreview>> => {
      const result = await request(
        scopePath(input.scope, "catalog-publication-previews"),
        {
          mappingProfileId: input.mappingProfileId,
          parseRunId: input.parseRunId,
          parseRunVersion: input.parseRunVersion,
          enrichmentReviewId: input.enrichmentReviewId,
        },
        input.signal,
      );
      if (!result.ok) return result;
      const preview = parseCatalogPublicationPreview(result.data);
      if (!preview || preview.mappingProfileId !== input.mappingProfileId || preview.parseRunId !== input.parseRunId || preview.parseRunVersion !== input.parseRunVersion) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The import preview does not match the current staged import.", retryable: false } };
      }
      return { ok: true, data: preview };
    },
    apply: async (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      preview: CatalogPublicationPreview;
      enrichmentReviewId: string;
      signal?: AbortSignal;
    }>): Promise<CatalogPublicationResult<CatalogPublicationApplied>> => {
      const result = await request(
        scopePath(input.scope, "catalog-publications"),
        {
          mappingProfileId: input.preview.mappingProfileId,
          parseRunId: input.preview.parseRunId,
          parseRunVersion: input.preview.parseRunVersion,
          enrichmentReviewId: input.enrichmentReviewId,
          previewToken: input.preview.previewToken,
          ...(input.preview.disappearance ? { disappearanceConfirmationToken: input.preview.disappearance.confirmationToken } : {}),
          ...(input.preview.disappearance?.massDisappearanceConfirmationToken ? { massDisappearanceConfirmationToken: input.preview.disappearance.massDisappearanceConfirmationToken } : {}),
        },
        input.signal,
      );
      if (!result.ok) return result;
      if (!isPublicationResult(result.data)) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The applied import response is not usable.", retryable: false } };
      }
      return { ok: true, data: { importId: input.preview.importId } };
    },
    rollback: async (input: Readonly<{
      scope: Readonly<{ storeId: string; outletId: string }>;
      importId: string;
      signal?: AbortSignal;
    }>): Promise<CatalogPublicationResult<CatalogPublicationRollback>> => {
      const result = await request(
        `${scopePath(input.scope, "catalog-publications")}/${encodeURIComponent(input.importId)}/rollback`,
        {},
        input.signal,
      );
      if (!result.ok) return result;
      const rollback = parseRollback(result.data);
      if (!rollback || rollback.importId !== input.importId) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The import undo response is not usable.", retryable: false } };
      }
      return { ok: true, data: rollback };
    },
  };
}

function scopePath(scope: Readonly<{ storeId: string; outletId: string }>, resource: string): string {
  return `/api/v1/stores/${encodeURIComponent(scope.storeId)}/outlets/${encodeURIComponent(scope.outletId)}/operator/${resource}`;
}

export function parseCatalogPublicationPreview(input: unknown): CatalogPublicationPreview | null {
  if (!isRecord(input) || !hexHash(input.importId) || !hexHash(input.previewToken) || typeof input.mappingProfileId !== "string" || typeof input.parseRunId !== "string" || !positiveInteger(input.parseRunVersion) || !isRecord(input.summary) || !isRecord(input.customerPreview) || !Array.isArray(input.rows)) return null;
  const summary = input.summary;
  const countKeys = ["createdListings", "priceMrpChanges", "stockChanges", "newlyUnavailable", "enrichmentExceptions", "validationFailures", "quarantinedConflicts", "anomalies"] as const;
  if (countKeys.some((key) => !nonNegativeInteger(summary[key]))) return null;
  const rows: CatalogPublicationPreviewRow[] = [];
  for (const raw of input.rows) {
    const row = parsePreviewRow(raw);
    if (!row) return null;
    rows.push(row);
  }
  const customerPreview = parseCustomerPreview(input.customerPreview);
  if (!customerPreview) return null;
  let disappearance: CatalogPublicationPreview["disappearance"];
  if (input.disappearance !== undefined) {
    if (!isRecord(input.disappearance) || !nonNegativeInteger(input.disappearance.count) || typeof input.disappearance.suspiciousMassDisappearance !== "boolean" || !hexHash(input.disappearance.confirmationToken) || (input.disappearance.massDisappearanceConfirmationToken !== undefined && !hexHash(input.disappearance.massDisappearanceConfirmationToken))) return null;
    disappearance = {
      count: input.disappearance.count,
      suspiciousMassDisappearance: input.disappearance.suspiciousMassDisappearance,
      confirmationToken: input.disappearance.confirmationToken,
      ...(typeof input.disappearance.massDisappearanceConfirmationToken === "string" ? { massDisappearanceConfirmationToken: input.disappearance.massDisappearanceConfirmationToken } : {}),
    };
  }
  return {
    importId: input.importId,
    previewToken: input.previewToken,
    mappingProfileId: input.mappingProfileId,
    parseRunId: input.parseRunId,
    parseRunVersion: input.parseRunVersion,
    summary: {
      createdListings: summary.createdListings as number,
      priceMrpChanges: summary.priceMrpChanges as number,
      stockChanges: summary.stockChanges as number,
      newlyUnavailable: summary.newlyUnavailable as number,
      enrichmentExceptions: summary.enrichmentExceptions as number,
      validationFailures: summary.validationFailures as number,
      quarantinedConflicts: summary.quarantinedConflicts as number,
      anomalies: summary.anomalies as number,
    },
    customerPreview,
    rows,
    ...(disappearance ? { disappearance } : {}),
  };
}

function parseCustomerPreview(input: Record<string, unknown>): CatalogPublicationPreview["customerPreview"] | null {
  if (!nonNegativeInteger(input.readyListingCount) || !Array.isArray(input.products)) return null;
  const products: CatalogPublicationCustomerProduct[] = [];
  for (const raw of input.products) {
    const product = parseCustomerProduct(raw);
    if (!product) return null;
    products.push(product);
  }
  return { readyListingCount: input.readyListingCount, products };
}

function parseCustomerProduct(input: unknown): CatalogPublicationCustomerProduct | null {
  if (!isRecord(input) || typeof input.id !== "string" || !input.id || typeof input.name !== "string" || !input.name || !Array.isArray(input.images) || input.images.some((image) => typeof image !== "string") || typeof input.categoryId !== "string" || !input.categoryId || (input.subcategoryId !== undefined && typeof input.subcategoryId !== "string") || !nonNegativeInteger(input.etaMins) || (input.brand !== undefined && typeof input.brand !== "string") || (input.isVeg !== undefined && typeof input.isVeg !== "boolean") || (input.tagline !== undefined && typeof input.tagline !== "string") || typeof input.soldOut !== "boolean" || !Array.isArray(input.variants)) return null;
  const variants: CatalogPublicationCustomerVariant[] = [];
  for (const raw of input.variants) {
    const variant = parseCustomerVariant(raw);
    if (!variant) return null;
    variants.push(variant);
  }
  return {
    id: input.id,
    name: input.name,
    images: input.images as string[],
    categoryId: input.categoryId,
    ...(typeof input.subcategoryId === "string" ? { subcategoryId: input.subcategoryId } : {}),
    etaMins: input.etaMins,
    ...(typeof input.brand === "string" ? { brand: input.brand } : {}),
    ...(typeof input.isVeg === "boolean" ? { isVeg: input.isVeg } : {}),
    ...(typeof input.tagline === "string" ? { tagline: input.tagline } : {}),
    soldOut: input.soldOut,
    variants,
  };
}

function parseCustomerVariant(input: unknown): CatalogPublicationCustomerVariant | null {
  if (!isRecord(input) || typeof input.id !== "string" || !input.id || typeof input.label !== "string" || !input.label || !safeInteger(input.price) || !safeInteger(input.mrp) || typeof input.displayPrice !== "string" || (input.displayOriginalPrice !== undefined && typeof input.displayOriginalPrice !== "string") || (input.displayDiscount !== undefined && typeof input.displayDiscount !== "string") || typeof input.unitLabel !== "string" || typeof input.inStock !== "boolean") return null;
  return {
    id: input.id,
    label: input.label,
    price: input.price,
    mrp: input.mrp,
    displayPrice: input.displayPrice,
    ...(typeof input.displayOriginalPrice === "string" ? { displayOriginalPrice: input.displayOriginalPrice } : {}),
    ...(typeof input.displayDiscount === "string" ? { displayDiscount: input.displayDiscount } : {}),
    unitLabel: input.unitLabel,
    inStock: input.inStock,
  };
}

function parsePreviewRow(input: unknown): CatalogPublicationPreviewRow | null {
  if (!isRecord(input) || (input.sourceRowNumber !== null && !positiveInteger(input.sourceRowNumber)) || (input.sourceProductIdentity !== null && typeof input.sourceProductIdentity !== "string") || !previewKind(input.kind) || !Array.isArray(input.changes) || input.changes.some((change) => change !== "price_mrp" && change !== "stock" && change !== "availability") || !Array.isArray(input.anomalies)) return null;
  const before = input.before === null ? null : parseFacts(input.before);
  const after = input.after === null ? null : parseFacts(input.after);
  if (input.before !== null && !before) return null;
  if (input.after !== null && !after) return null;
  const anomalies: CatalogPublicationAnomaly[] = [];
  for (const raw of input.anomalies) {
    if (!isRecord(raw) || typeof raw.code !== "string" || typeof raw.message !== "string") return null;
    anomalies.push({ code: raw.code, message: raw.message });
  }
  return {
    sourceRowNumber: input.sourceRowNumber as number | null,
    sourceProductIdentity: input.sourceProductIdentity as string | null,
    kind: input.kind,
    before,
    after,
    changes: input.changes as CatalogPublicationPreviewRow["changes"],
    anomalies,
  };
}

function parseFacts(input: unknown): CatalogPublicationListingFacts | null {
  if (!isRecord(input) || !safeInteger(input.sellingPricePaise) || (input.mrpPaise !== null && !safeInteger(input.mrpPaise)) || !safeInteger(input.stockQuantity) || !safeInteger(input.onlineStockQuantity) || typeof input.available !== "boolean") return null;
  return {
    sellingPricePaise: input.sellingPricePaise,
    mrpPaise: input.mrpPaise as number | null,
    stockQuantity: input.stockQuantity,
    onlineStockQuantity: input.onlineStockQuantity,
    available: input.available,
  };
}

function parseRollback(input: unknown): CatalogPublicationRollback | null {
  if (!isRecord(input) || !hexHash(input.importId) || (input.state !== "rolled_back" && input.state !== "already_rolled_back")) return null;
  return { importId: input.importId, state: input.state };
}

function isPublicationResult(input: unknown): boolean {
  return isRecord(input) && isRecord(input.summary) && Array.isArray(input.rows) && nonNegativeInteger(input.summary.total) && nonNegativeInteger(input.summary.published) && nonNegativeInteger(input.summary.unpublished);
}

function problem(payload: unknown, status: number): CatalogPublicationResult<never> {
  if (isRecord(payload) && typeof payload.code === "string" && typeof payload.title === "string") {
    return { ok: false, problem: { code: payload.code, title: payload.title, retryable: status >= 500, ...(payload.mappingReviewRequired === true ? { mappingReviewRequired: true as const } : {}) } };
  }
  return { ok: false, problem: { code: "system.dependency_unready", title: "The catalog import request failed.", retryable: status >= 500 } };
}

function previewKind(value: unknown): value is CatalogPublicationPreviewRow["kind"] {
  return value === "created_listing" || value === "listing_change" || value === "newly_unavailable" || value === "enrichment_exception" || value === "validation_failure" || value === "quarantined_conflict";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function hexHash(value: unknown): value is string {
  return typeof value === "string" && /^[0-9a-f]{64}$/i.test(value);
}

function safeInteger(value: unknown): value is number {
  return typeof value === "number" && Number.isSafeInteger(value);
}

function positiveInteger(value: unknown): value is number {
  return safeInteger(value) && value > 0;
}

function nonNegativeInteger(value: unknown): value is number {
  return safeInteger(value) && value >= 0;
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
