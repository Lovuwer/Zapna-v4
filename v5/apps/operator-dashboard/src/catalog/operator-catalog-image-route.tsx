"use client";

import React, { useEffect, useMemo, useState } from "react";
import {
  createOperatorDashboardApiClient,
  type OperatorScope,
} from "../api-client";
import { ensureOperatorDeviceBindingProof } from "../auth/operator-device-binding";
import { readOperatorAuthToken } from "../auth/operator-auth-token";
import {
  bootstrapOperatorSession,
  type DeviceBindingProofSource,
} from "../auth/operator-session-bootstrap";
import {
  parseOperatorRuntimeConfig,
  type OperatorRuntimeConfig,
} from "../config/operator-runtime-config";
import {
  createProductImageryClient,
  type ProductImageryProduct,
  type ProductImageryProposal,
} from "./product-imagery-client";

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
  uploadStorageOrigins?: unknown;
  production?: unknown;
}>;

type ProductImageryClient = ReturnType<typeof createProductImageryClient>;

type CatalogState =
  | Readonly<{ kind: "loading" }>
  | Readonly<{ kind: "error"; message: string; retryable: boolean }>
  | Readonly<{
      kind: "ready";
      products: readonly ProductImageryProduct[];
      scope: OperatorScope;
    }>;

type ReviewState = Readonly<{
  proposal: ProductImageryProposal;
  originalPreviewUrl: string;
}>;

export type OperatorCatalogImageHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
}>;

export function OperatorCatalogImageRoute({
  runtimeInput,
  hostCallbacks: injectedHostCallbacks,
}: {
  runtimeInput: RuntimeInput;
  hostCallbacks?: OperatorCatalogImageHostCallbacks;
}) {
  const [attempt, setAttempt] = useState(0);
  const [runtime] = useState<OperatorRuntimeConfig | null>(() => {
    try {
      return parseOperatorRuntimeConfig(runtimeInput);
    } catch {
      return null;
    }
  });
  const [state, setState] = useState<CatalogState>({ kind: "loading" });
  const hostCallbacks = useMemo(
    () => injectedHostCallbacks ?? readHostCallbacks(),
    [injectedHostCallbacks],
  );
  const transport = useMemo(() => {
    if (!runtime) return null;
    let api: ReturnType<typeof createOperatorDashboardApiClient>;
    const proofSource = hostCallbacks.deviceBindingProofSource ?? (
      runtime.authMode === "cookie"
        ? (signal?: AbortSignal) => ensureOperatorDeviceBindingProof(api, runtime.apiOrigin, signal)
        : missingDeviceBindingProofSource
    );
    api = createOperatorDashboardApiClient({
      baseUrl: runtime.apiOrigin,
      authMode: runtime.authMode,
      authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
      deviceBindingProof: proofSource,
    });
    const imagery = createProductImageryClient({
      authMode: runtime.authMode,
      authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
      deviceBindingProof: proofSource,
    });
    return { api, imagery, proofSource };
  }, [hostCallbacks.deviceBindingProofSource, runtime]);

  useEffect(() => {
    if (!runtime || !transport) return;
    const lifecycle = new AbortController();
    setState({ kind: "loading" });
    void loadCatalogWorkspace(
      transport.api,
      transport.imagery,
      transport.proofSource,
      lifecycle.signal,
    )
      .then((result) => {
        if (!lifecycle.signal.aborted) setState(result);
      })
      .catch((error) => {
        if (!lifecycle.signal.aborted && !isAbortError(error)) {
          setState({
            kind: "error",
            message: "The product image workspace is unavailable.",
            retryable: true,
          });
        }
      });
    return () => lifecycle.abort();
  }, [attempt, runtime, transport]);

  if (!runtime) {
    return <CatalogBoundary
      heading="Catalogue configuration is unavailable."
      copy="The deployment must provide the operator API configuration."
    />;
  }
  if (state.kind === "loading") {
    return <CatalogBoundary
      heading="Loading product images"
      copy="Zapna is confirming the operator session and reading the imported catalogue."
      loading
    />;
  }
  if (state.kind === "error") {
    return <CatalogBoundary
      heading="Product images could not be loaded."
      copy={state.message}
      onRetry={state.retryable ? () => setAttempt((value) => value + 1) : undefined}
    />;
  }
  if (!transport) {
    return <CatalogBoundary
      heading="Catalogue transport is unavailable."
      copy="The protected operator transport could not be composed."
    />;
  }
  return <OperatorCatalogImageView
    client={transport.imagery}
    initialProducts={state.products}
    scope={state.scope}
  />;
}

export function OperatorCatalogImageView({
  client,
  initialProducts,
  scope,
}: {
  client: ProductImageryClient;
  initialProducts: readonly ProductImageryProduct[];
  scope: OperatorScope;
}) {
  const [products, setProducts] = useState(initialProducts);
  const [busyProductId, setBusyProductId] = useState<string | null>(null);
  const [review, setReview] = useState<ReviewState | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  useEffect(() => () => {
    if (review) URL.revokeObjectURL(review.originalPreviewUrl);
  }, [review]);

  async function stageImage(event: React.FormEvent<HTMLFormElement>, product: ProductImageryProduct) {
    event.preventDefault();
    if (busyProductId || product.image.source !== "placeholder" || !product.listingId) return;
    const imageInput = event.currentTarget.elements.namedItem("image");
    const file = imageInput instanceof HTMLInputElement ? imageInput.files?.[0] : undefined;
    if (!(file instanceof File) || !acceptedProductImage(file)) {
      setFailure("Choose one genuine JPEG, PNG, or WebP product photo up to 10 MB.");
      return;
    }
    setBusyProductId(product.productId);
    setFailure(null);
    setNotice(null);
    const result = await client.propose({
      scope,
      productId: product.productId,
      listingId: product.listingId,
      file,
    });
    setBusyProductId(null);
    if (!result.ok) {
      setFailure(result.problem.title);
      return;
    }
    if (review) URL.revokeObjectURL(review.originalPreviewUrl);
    setReview({ proposal: result.data, originalPreviewUrl: URL.createObjectURL(file) });
  }

  function retake() {
    if (review) URL.revokeObjectURL(review.originalPreviewUrl);
    setReview(null);
    setFailure(null);
    setNotice("Photo discarded. Choose another genuine photo for this product.");
  }

  async function acceptProcessedImage() {
    if (!review || busyProductId) return;
    setBusyProductId(review.proposal.productId);
    setFailure(null);
    setNotice(null);
    const result = await client.accept({
      scope,
      proposalId: review.proposal.proposalId,
    });
    setBusyProductId(null);
    if (!result.ok) {
      setFailure(result.problem.title);
      return;
    }
    const acceptedRef = result.data.image.ref;
    setProducts((current) => current.map((product) => product.productId === result.data.productId
      ? {
          ...product,
          image: {
            source: "operator_photo" as const,
            ref: acceptedRef,
            provenance: result.data.image.provenance,
          },
        }
      : product));
    URL.revokeObjectURL(review.originalPreviewUrl);
    setReview(null);
    setNotice("Processed photo accepted. Customers can now see the genuine product image.");
  }

  return <section className="catalog-page">
    <header className="page-header">
      <div>
        <p className="eyebrow">Catalogue imagery</p>
        <h1>Product images</h1>
        <p>Photograph the exact product being sold. Zapna may clean the presentation, but never changes the package, logo, printed text, flavour, size or claims.</p>
      </div>
      <div className="header-meta"><strong>{products.length}</strong><br />catalogue products</div>
    </header>

    {(notice || failure) && <div
      className="state-banner"
      data-tone={failure ? "failure" : "success"}
      role={failure ? "alert" : "status"}
    >
      <div>
        <strong>{failure ? "Photo not accepted" : "Product image updated"}</strong>
        <span>{failure ?? notice}</span>
      </div>
    </div>}

    {review && <section className="catalog-image-review" aria-labelledby="processed-image-review-title">
      <div>
        <p className="eyebrow">Review before customers see it</p>
        <h2 id="processed-image-review-title">{review.proposal.displayName}</h2>
        <p>Confirm the processed result is still the same genuine product. Retake it if packaging, text, logo, flavour, size or container looks changed.</p>
      </div>
      <div className="catalog-image-review-grid">
        <figure>
          <img src={review.originalPreviewUrl} alt={`Original ${review.proposal.displayName}`} />
          <figcaption>Original operator photo</figcaption>
        </figure>
        <figure>
          <img src={review.proposal.processed.previewDataUrl} alt={`Processed ${review.proposal.displayName}`} />
          <figcaption>Processed customer image</figcaption>
        </figure>
      </div>
      <div className="catalog-image-review-actions">
        <button type="button" onClick={retake} disabled={busyProductId !== null}>Retake</button>
        <button className="action-button" type="button" onClick={() => void acceptProcessedImage()} disabled={busyProductId !== null}>
          {busyProductId === review.proposal.productId ? "Accepting…" : "Accept processed image"}
        </button>
      </div>
    </section>}

    {products.length === 0
      ? <section className="orders-state">
          <h2>No catalogue products yet</h2>
          <p>Import products first, then return here to add genuine photos where images are missing.</p>
        </section>
      : <div className="catalog-list" aria-label="Imported catalogue products">
          {products.map((product) => <article className="catalog-card" key={product.productId}>
            <div className="catalog-card-copy">
              <p className="eyebrow">{product.sourceProductIdentity ?? product.productId}</p>
              <h2>{product.displayName}</h2>
              <p>{[product.brand, product.variantLabel].filter(Boolean).join(" · ")}</p>
              <dl className="evidence-list">
                <div><dt>Image source</dt><dd>{imageSourceLabel(product.image.source)}</dd></div>
                <div><dt>Product identity</dt><dd>{product.sourceProductIdentity ?? "Imported product"}</dd></div>
              </dl>
            </div>
            <div className="catalog-image-workflow">
              {product.image.ref
                ? <img className="catalog-product-image" src={product.image.ref} alt={product.displayName} />
                : <div className="catalog-product-placeholder" aria-label={`${product.displayName} has no accepted image`}>No product image yet</div>}
              {product.image.source === "placeholder" && product.listingId
                ? <form className="catalog-image-form" onSubmit={(event) => void stageImage(event, product)}>
                    <label>
                      Genuine product photo
                      <input
                        name="image"
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        aria-label={`Photo for ${product.displayName}`}
                        required
                      />
                    </label>
                    <button className="action-button" type="submit" disabled={busyProductId !== null}>
                      {busyProductId === product.productId ? "Preparing review…" : "Process photo for review"}
                    </button>
                  </form>
                : <p className="catalog-image-unavailable">
                    {product.image.source === "operator_photo"
                      ? "Accepted operator photo in use."
                      : "A higher-precedence Verified or validated OFF image is already in use."}
                  </p>}
            </div>
          </article>)}
        </div>}
  </section>;
}

async function loadCatalogWorkspace(
  api: ReturnType<typeof createOperatorDashboardApiClient>,
  imagery: ProductImageryClient,
  proofSource: DeviceBindingProofSource,
  signal: AbortSignal,
): Promise<CatalogState> {
  const bootstrap = await bootstrapOperatorSession(api, proofSource, {
    requiredCapabilities: ["catalog.import.validate", "catalog.import.apply"],
    signal,
  });
  if (!bootstrap.ok) {
    return {
      kind: "error",
      message: bootstrap.failure.code === "capability_denied"
        ? "This identity cannot manage catalogue images."
        : "The protected operator session could not be confirmed.",
      retryable: bootstrap.failure.retryable,
    };
  }
  const workspace = await api.readOperatorWorkspace({ signal });
  if (!workspace.ok ||
    workspace.data.actor_id !== bootstrap.session.facts.actorId ||
    workspace.data.tenant_id !== bootstrap.session.facts.tenantId) {
    return {
      kind: "error",
      message: "The authenticated catalogue workspace is unavailable.",
      retryable: !workspace.ok && workspace.error.retryable,
    };
  }
  const scope = { storeId: workspace.data.store_id, outletId: workspace.data.outlet_id };
  const images = await imagery.list({ scope, signal });
  if (!images.ok) {
    return {
      kind: "error",
      message: images.problem.title,
      retryable: images.problem.retryable,
    };
  }
  return { kind: "ready", products: images.data.products, scope };
}

function acceptedProductImage(file: File): boolean {
  return file.size > 0 && file.size <= 10 * 1024 * 1024 &&
    ["image/jpeg", "image/png", "image/webp"].includes(file.type);
}

function imageSourceLabel(source: ProductImageryProduct["image"]["source"]): string {
  if (source === "canonical_or_off") return "Verified / Open Food Facts";
  if (source === "operator_photo") return "Accepted operator photo";
  return "Safe placeholder";
}

function CatalogBoundary({
  heading,
  copy,
  loading = false,
  onRetry,
}: {
  heading: string;
  copy: string;
  loading?: boolean;
  onRetry?: () => void;
}) {
  return <section className="boundary-message" role={loading ? undefined : "alert"}>
    <p className="eyebrow">Operator catalogue</p>
    <h1>{heading}</h1>
    <p>{copy}</p>
    {loading && <div className="loading-line" />}
    {onRetry && <button type="button" onClick={onRetry}>Retry catalogue</button>}
  </section>;
}

function readHostCallbacks(): OperatorCatalogImageHostCallbacks {
  const host = (globalThis as { __ZAPNA_OPERATOR_CATALOG_HOST__?: unknown }).__ZAPNA_OPERATOR_CATALOG_HOST__;
  if (!isRecord(host) || typeof host.deviceBindingProofSource !== "function") return {};
  return { deviceBindingProofSource: host.deviceBindingProofSource as DeviceBindingProofSource };
}

async function missingDeviceBindingProofSource(): Promise<string> {
  throw new Error("device_binding_proof_source_missing");
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
