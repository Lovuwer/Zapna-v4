import type { OperatorAuthMode } from "../config/operator-runtime-config";

export type ProductImageryScope = Readonly<{ storeId: string; outletId: string }>;

export type ProductImageryProblem = Readonly<{
  code: string;
  title: string;
  retryable: boolean;
}>;

export type ProductImageryProduct = Readonly<{
  productId: string;
  listingId: string | null;
  sourceProductIdentity: string | null;
  displayName: string;
  brand: string | null;
  variantLabel: string | null;
  image: Readonly<{
    source: "canonical_or_off" | "operator_photo" | "placeholder";
    ref: string | null;
    provenance: unknown | null;
  }>;
}>;

export type ProductImageryProposal = Readonly<{
  proposalId: string;
  state: "ready_for_review";
  productId: string;
  listingId: string;
  displayName: string;
  original: Readonly<{
    ref: string;
    sha256: string;
    filename: string;
    contentType: "image/jpeg" | "image/png" | "image/webp";
  }>;
  processed: Readonly<{
    ref: string;
    sha256: string;
    contentType: "image/jpeg" | "image/png" | "image/webp";
    previewDataUrl: string;
  }>;
  policy: Readonly<{
    version: string;
    allowedEdits: readonly string[];
    prohibitedEdits: readonly string[];
  }>;
}>;

export type ProductImageryAccepted = Readonly<{
  state: "accepted";
  productId: string;
  listingId: string;
  image: Readonly<{
    source: "operator_photo";
    ref: string;
    provenance: unknown;
  }>;
}>;

export type ProductImageryResult<T> =
  | Readonly<{ ok: true; data: T }>
  | Readonly<{ ok: false; problem: ProductImageryProblem }>;

export function createProductImageryClient(options: Readonly<{
  authMode: OperatorAuthMode;
  authToken?: () => Promise<string | null>;
  deviceBindingProof: (signal?: AbortSignal) => Promise<string>;
  fetch?: typeof globalThis.fetch;
}>) {
  const fetchImpl = options.fetch ?? globalThis.fetch;

  async function request<T>(
    path: string,
    method: "GET" | "POST",
    body: unknown,
    parse: (input: unknown) => T | null,
    signal?: AbortSignal,
  ): Promise<ProductImageryResult<T>> {
    try {
      const proof = await options.deviceBindingProof(signal);
      if (!proof.trim()) {
        return { ok: false, problem: { code: "auth.device_binding_failed", title: "Device verification is unavailable.", retryable: true } };
      }
      const headers = new Headers({
        "X-Zapna-Client-Surface": "operator_web",
        "X-Device-Binding-Proof": proof.trim(),
      });
      if (method === "POST") headers.set("content-type", "application/json");
      if (options.authMode === "bearer") {
        if (!options.authToken) throw new Error("bearer_auth_token_provider_required");
        const token = await options.authToken();
        if (!token) {
          return { ok: false, problem: { code: "auth.session_required", title: "The operator session is unavailable.", retryable: false } };
        }
        headers.set("authorization", `Bearer ${token}`);
      }
      const response = await fetchImpl(path, {
        method,
        headers,
        ...(method === "POST" ? { body: JSON.stringify(body) } : {}),
        credentials: options.authMode === "cookie" ? "include" : "omit",
        signal,
      });
      const payload = await response.json().catch(() => null) as unknown;
      if (!response.ok) return problem(payload, response.status);
      const parsed = parse(payload);
      if (!parsed) {
        return { ok: false, problem: { code: "contract.incompatible", title: "The product image response is not usable.", retryable: false } };
      }
      return { ok: true, data: parsed };
    } catch (error) {
      if (isAbortError(error)) throw error;
      return { ok: false, problem: { code: "system.dependency_unready", title: "The product image service is unavailable.", retryable: true } };
    }
  }

  return {
    list: (input: Readonly<{ scope: ProductImageryScope; signal?: AbortSignal }>) => request(
      scopePath(input.scope, "product-images"),
      "GET",
      undefined,
      parseProductList,
      input.signal,
    ),
    propose: async (input: Readonly<{
      scope: ProductImageryScope;
      productId: string;
      listingId: string;
      file: File;
      signal?: AbortSignal;
    }>) => request(
      scopePath(input.scope, "product-image-proposals"),
      "POST",
      {
        productId: input.productId,
        listingId: input.listingId,
        originalFilename: input.file.name,
        contentType: input.file.type,
        imageBase64: await fileToBase64(input.file),
      },
      parseProposal,
      input.signal,
    ),
    accept: (input: Readonly<{
      scope: ProductImageryScope;
      proposalId: string;
      signal?: AbortSignal;
    }>) => request(
      `${scopePath(input.scope, "product-image-proposals")}/${encodeURIComponent(input.proposalId)}/accept`,
      "POST",
      { acceptProcessedImage: true },
      parseAccepted,
      input.signal,
    ),
  };
}

function scopePath(scope: ProductImageryScope, resource: string): string {
  return `/api/v1/stores/${encodeURIComponent(scope.storeId)}/outlets/${encodeURIComponent(scope.outletId)}/operator/${resource}`;
}

async function fileToBase64(file: File): Promise<string> {
  const bytes = new Uint8Array(await file.arrayBuffer());
  let binary = "";
  const chunkSize = 0x8000;
  for (let offset = 0; offset < bytes.length; offset += chunkSize) {
    binary += String.fromCharCode(...bytes.subarray(offset, offset + chunkSize));
  }
  return btoa(binary);
}

function parseProductList(input: unknown): Readonly<{ products: readonly ProductImageryProduct[] }> | null {
  if (!isRecord(input) || !Array.isArray(input.products)) return null;
  const products = input.products.map(parseProduct);
  return products.some((product) => product === null)
    ? null
    : { products: products as ProductImageryProduct[] };
}

function parseProduct(input: unknown): ProductImageryProduct | null {
  if (!isRecord(input) || typeof input.productId !== "string" ||
    (input.listingId !== null && typeof input.listingId !== "string") ||
    (input.sourceProductIdentity !== null && typeof input.sourceProductIdentity !== "string") ||
    typeof input.displayName !== "string" ||
    (input.brand !== null && typeof input.brand !== "string") ||
    (input.variantLabel !== null && typeof input.variantLabel !== "string") ||
    !isRecord(input.image) ||
    !imageSource(input.image.source) ||
    (input.image.ref !== null && typeof input.image.ref !== "string")) return null;
  return {
    productId: input.productId,
    listingId: input.listingId as string | null,
    sourceProductIdentity: input.sourceProductIdentity as string | null,
    displayName: input.displayName,
    brand: input.brand as string | null,
    variantLabel: input.variantLabel as string | null,
    image: {
      source: input.image.source,
      ref: input.image.ref as string | null,
      provenance: input.image.provenance ?? null,
    },
  };
}

function parseProposal(input: unknown): ProductImageryProposal | null {
  if (!isRecord(input) || typeof input.proposalId !== "string" || input.state !== "ready_for_review" ||
    typeof input.productId !== "string" || typeof input.listingId !== "string" || typeof input.displayName !== "string" ||
    !isImageRecord(input.original, true) || !isImageRecord(input.processed, false) || !isRecord(input.policy) ||
    typeof input.policy.version !== "string" || !stringArray(input.policy.allowedEdits) || !stringArray(input.policy.prohibitedEdits)) return null;
  return input as ProductImageryProposal;
}

function parseAccepted(input: unknown): ProductImageryAccepted | null {
  if (!isRecord(input) || input.state !== "accepted" || typeof input.productId !== "string" ||
    typeof input.listingId !== "string" || !isRecord(input.image) || input.image.source !== "operator_photo" ||
    typeof input.image.ref !== "string") return null;
  return input as ProductImageryAccepted;
}

function isImageRecord(input: unknown, original: boolean): boolean {
  if (!isRecord(input) || typeof input.ref !== "string" || typeof input.sha256 !== "string" || !imageContentType(input.contentType)) return false;
  if (original) return typeof input.filename === "string" && input.filename.length > 0;
  return typeof input.previewDataUrl === "string" &&
    input.previewDataUrl.startsWith(`data:${input.contentType};base64,`) &&
    input.previewDataUrl.length > 32;
}

function imageSource(input: unknown): input is ProductImageryProduct["image"]["source"] {
  return input === "canonical_or_off" || input === "operator_photo" || input === "placeholder";
}

function imageContentType(input: unknown): input is "image/jpeg" | "image/png" | "image/webp" {
  return input === "image/jpeg" || input === "image/png" || input === "image/webp";
}

function stringArray(input: unknown): input is string[] {
  return Array.isArray(input) && input.every((value) => typeof value === "string");
}

function problem(input: unknown, status: number): ProductImageryResult<never> {
  const value = isRecord(input) ? input : {};
  return {
    ok: false,
    problem: {
      code: typeof value.code === "string" ? value.code : "system.dependency_unready",
      title: typeof value.title === "string" ? value.title : "The product image request failed.",
      retryable: status === 429 || status === 502 || status === 503,
    },
  };
}

function isRecord(input: unknown): input is Record<string, any> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}

function isAbortError(input: unknown): boolean {
  return isRecord(input) && input.name === "AbortError";
}
