"use client";

import React, { useEffect, useMemo, useState } from "react";
import type { components } from "@zapna/api-client-ts";
import {
  createOperatorDashboardApiClient,
  type OperatorDashboardApiClient,
  type OperatorScope
} from "../api-client";
import { ensureOperatorDeviceBindingProof } from "../auth/operator-device-binding";
import { readOperatorAuthToken } from "../auth/operator-auth-token";
import {
  bootstrapOperatorSession,
  newIdempotencyKey,
  type DeviceBindingProofSource
} from "../auth/operator-session-bootstrap";
import {
  parseOperatorRuntimeConfig,
  type OperatorRuntimeConfig
} from "../config/operator-runtime-config";
import {
  sha256Blob,
  transferPresignedPost
} from "../imports/presigned-post-transfer";

type CatalogListing = components["schemas"]["OperatorCatalogListing"];
type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
  uploadStorageOrigins?: unknown;
  production?: unknown;
}>;

type CatalogState =
  | Readonly<{ kind: "loading" }>
  | Readonly<{ kind: "error"; message: string; retryable: boolean }>
  | Readonly<{ kind: "ready"; listings: readonly CatalogListing[]; scope: OperatorScope }>;

export type OperatorCatalogImageHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
}>;

export function OperatorCatalogImageRoute({
  runtimeInput,
  hostCallbacks: injectedHostCallbacks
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
    [injectedHostCallbacks]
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
      deviceBindingProof: proofSource
    });
    return { api, proofSource };
  }, [hostCallbacks.deviceBindingProofSource, runtime]);

  useEffect(() => {
    if (!runtime || !transport) return;
    const lifecycle = new AbortController();
    setState({ kind: "loading" });
    void loadCatalogWorkspace(transport.api, transport.proofSource, lifecycle.signal)
      .then((result) => {
        if (!lifecycle.signal.aborted) setState(result);
      })
      .catch((error) => {
        if (!lifecycle.signal.aborted && !isAbortError(error)) {
          setState({ kind: "error", message: "The operator catalogue is unavailable.", retryable: true });
        }
      });
    return () => lifecycle.abort();
  }, [attempt, runtime, transport]);

  if (!runtime) {
    return <CatalogBoundary
      heading="Catalogue configuration is unavailable."
      copy="The deployment must provide the operator API and approved upload-storage origins."
    />;
  }
  if (state.kind === "loading") {
    return <CatalogBoundary
      heading="Loading the protected catalogue"
      copy="Zapna is confirming the operator session and reading canonical imported listings."
      loading
    />;
  }
  if (state.kind === "error") {
    return <CatalogBoundary
      heading="Catalogue could not be loaded."
      copy={state.message}
      onRetry={state.retryable ? () => setAttempt((value) => value + 1) : undefined}
    />;
  }
  if (!transport) {
    return <CatalogBoundary heading="Catalogue transport is unavailable." copy="The generated client could not be composed." />;
  }
  return <OperatorCatalogImageView
    api={transport.api}
    initialListings={state.listings}
    scope={state.scope}
    storageOrigins={runtime.uploadStorageOrigins}
    production={runtime.production}
  />;
}

export function OperatorCatalogImageView({
  api,
  initialListings,
  scope,
  storageOrigins,
  production
}: {
  api: OperatorDashboardApiClient;
  initialListings: readonly CatalogListing[];
  scope: OperatorScope;
  storageOrigins: ReadonlySet<string>;
  production: boolean;
}) {
  const [listings, setListings] = useState(initialListings);
  const [busyListingID, setBusyListingID] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [failure, setFailure] = useState<string | null>(null);

  async function submitImage(event: React.FormEvent<HTMLFormElement>, listing: CatalogListing) {
    event.preventDefault();
    if (busyListingID) return;
    if (!canAttachPrimaryImage(listing)) {
      setFailure("This listing state does not accept a primary image.");
      return;
    }
    const formElement = event.currentTarget;
    const form = new FormData(formElement);
    const file = form.get("image");
    if (!(file instanceof File) || !acceptedProductImage(file)) {
      setFailure("Choose one JPEG, PNG, or WebP product image.");
      return;
    }
    setBusyListingID(listing.listing_id);
    setNotice(null);
    setFailure(null);
    const result = await attachProductImage({
      api, file, listing, scope, storageOrigins, production
    }).catch((error) => ({
      ok: false as const,
      message: error instanceof Error ? error.message : "The image could not be attached."
    }));
    setBusyListingID(null);
    if (!result.ok) {
      setFailure(result.message);
      return;
    }
    setListings((current) => current.map((candidate) => candidate.listing_id === listing.listing_id
      ? {
          ...candidate,
          image_upload_id: result.listing.image_upload_id,
          primary_image_state: result.listing.primary_image_state,
          status: result.listing.status,
          is_orderable: result.listing.is_orderable,
          version: result.listing.version
        }
      : candidate));
    setNotice(`${listing.display_name} now has a server-approved primary image.`);
    formElement.reset();
  }

  return <section className="catalog-page">
    <header className="page-header">
      <div>
        <p className="eyebrow">V2-024 catalogue</p>
        <h1>Product images</h1>
        <p>Attach one real product image. Zapna scans and transforms it before the listing can become customer-visible.</p>
      </div>
      <div className="header-meta"><strong>{listings.length}</strong><br />catalogue listings</div>
    </header>
    {(notice || failure) && <div className="state-banner" data-tone={failure ? "failure" : "success"} role={failure ? "alert" : "status"}>
      <div><strong>{failure ? "Image not attached" : "Server confirmed"}</strong><span>{failure ?? notice}</span></div>
    </div>}
    {listings.length === 0
      ? <section className="orders-state"><h2>No catalogue rows yet</h2><p>Publish a stock import before attaching product images.</p></section>
      : <div className="catalog-list" aria-label="Imported catalogue listings">
          {listings.map((listing) => <article className="catalog-card" key={listing.listing_id}>
            <div className="catalog-card-copy">
              <p className="eyebrow">{listing.local_sku || listing.listing_id}</p>
              <h2>{listing.display_name}</h2>
              <p>{[listing.brand, `${listing.pack_size} ${listing.unit_of_measure}`].filter(Boolean).join(" · ")}</p>
              <dl className="evidence-list">
                <div><dt>Image</dt><dd>{humanize(listing.primary_image_state)}</dd></div>
                <div><dt>Customer listing</dt><dd>{listing.is_orderable ? "Visible and orderable" : "Hidden until ready"}</dd></div>
                <div><dt>Stock</dt><dd>{listing.available_stock || "Not observed"} {listing.stock_state ? `(${humanize(listing.stock_state)})` : ""}</dd></div>
                <div><dt>Version</dt><dd>{listing.version}</dd></div>
              </dl>
            </div>
            {canAttachPrimaryImage(listing)
              ? <form className="catalog-image-form" onSubmit={(event) => void submitImage(event, listing)}>
                  <label>Primary image<input name="image" type="file" accept="image/jpeg,image/png,image/webp" required /></label>
                  <button className="action-button" type="submit" disabled={busyListingID !== null}>
                    {busyListingID === listing.listing_id
                      ? "Scanning and attaching…"
                      : listing.primary_image_state === "ready"
                        ? "Replace approved image"
                        : "Upload and approve image"}
                  </button>
                </form>
              : <p className="catalog-image-unavailable">Restore this listing to published or hidden before attaching an image.</p>}
          </article>)}
        </div>}
  </section>;
}

export async function attachProductImage({
  api,
  file,
  listing,
  scope,
  storageOrigins,
  production,
  wait = defaultWait
}: {
  api: OperatorDashboardApiClient;
  file: File;
  listing: CatalogListing;
  scope: OperatorScope;
  storageOrigins: ReadonlySet<string>;
  production: boolean;
  wait?: (milliseconds: number, signal?: AbortSignal) => Promise<void>;
}) {
  if (!acceptedProductImage(file)) return { ok: false as const, message: "The selected image type is not supported." };
  const digest = await sha256Blob(file);
  const create = await api.createUpload({
    kind: "product_image", filename: file.name, contentType: file.type,
    sizeBytes: file.size, sha256: digest, idempotencyKey: newIdempotencyKey(), scope
  });
  if (!create.ok) return { ok: false as const, message: create.error.title };
  await transferPresignedPost({
    target: create.data.transfer, source: file, declaredSizeBytes: file.size,
    declaredContentType: file.type, declaredSha256: digest,
    allowedOrigins: storageOrigins, production
  });
  const finalized = await api.finalizeUpload({
    uploadId: create.data.upload_id, scope, idempotencyKey: newIdempotencyKey()
  });
  if (!finalized.ok) return { ok: false as const, message: finalized.error.title };
  const ready = await waitForReadyProductImage(api, create.data.upload_id, scope, wait);
  if (!ready.ok) return ready;
  const attached = await api.attachCatalogPrimaryImage({
    listingId: listing.listing_id, imageUploadId: create.data.upload_id,
    expectedListingVersion: listing.version, scope, idempotencyKey: newIdempotencyKey()
  });
  return attached.ok
    ? { ok: true as const, listing: attached.data.listing }
    : { ok: false as const, message: attached.error.title };
}

async function loadCatalogWorkspace(
  api: OperatorDashboardApiClient,
  proofSource: DeviceBindingProofSource,
  signal: AbortSignal
): Promise<CatalogState> {
  const bootstrap = await bootstrapOperatorSession(api, proofSource, {
    requiredCapabilities: [
      "catalog.import.run.read",
      "catalog.import.apply",
      "upload.request",
      "upload.finalize.request",
      "upload.metadata_read"
    ],
    signal
  });
  if (!bootstrap.ok) {
    return {
      kind: "error",
      message: bootstrap.failure.code === "capability_denied"
        ? "This identity cannot manage pilot catalogue images."
        : "The protected operator session could not be confirmed.",
      retryable: bootstrap.failure.retryable
    };
  }
  const workspace = await api.readOperatorWorkspace({ signal });
  if (!workspace.ok ||
    workspace.data.actor_id !== bootstrap.session.facts.actorId ||
    workspace.data.tenant_id !== bootstrap.session.facts.tenantId) {
    return { kind: "error", message: "The authenticated catalogue workspace is unavailable.", retryable: !workspace.ok && workspace.error.retryable };
  }
  const listings: CatalogListing[] = [];
  let cursor: string | undefined;
  for (let page = 0; page < 100; page += 1) {
    const response = await api.listOperatorCatalog({ pageSize: 200, ...(cursor ? { cursor } : {}), signal });
    if (!response.ok) return { kind: "error", message: response.error.title, retryable: response.error.retryable };
    listings.push(...response.data.listings);
    if (!response.data.has_more) {
      return {
        kind: "ready",
        listings,
        scope: { storeId: workspace.data.store_id, outletId: workspace.data.outlet_id }
      };
    }
    if (!response.data.next_cursor || response.data.next_cursor === cursor) {
      return { kind: "error", message: "The catalogue page cursor is invalid.", retryable: false };
    }
    cursor = response.data.next_cursor;
  }
  return { kind: "error", message: "The pilot catalogue exceeds the supported page limit.", retryable: false };
}

async function waitForReadyProductImage(
  api: OperatorDashboardApiClient,
  uploadId: string,
  scope: OperatorScope,
  wait: (milliseconds: number, signal?: AbortSignal) => Promise<void>
) {
  for (let attempt = 0; attempt < 60; attempt += 1) {
    const metadata = await api.readUploadMetadata({ uploadId, scope });
    if (!metadata.ok) return { ok: false as const, message: metadata.error.title };
    if (metadata.data.state === "ready" &&
      metadata.data.scan_state === "clean" &&
      metadata.data.processing_state === "complete") {
      return { ok: true as const };
    }
    if (["quarantined", "failed_validation", "failed_processing", "cancelled", "deleted"].includes(metadata.data.state)) {
      return { ok: false as const, message: "The image failed Zapna's safety processing and was not attached." };
    }
    await wait(2_000);
  }
  return { ok: false as const, message: "Image processing did not finish within two minutes." };
}

function acceptedProductImage(file: File): boolean {
  return file.size > 0 && ["image/jpeg", "image/png", "image/webp"].includes(file.type);
}

function canAttachPrimaryImage(listing: CatalogListing): boolean {
  return listing.status === "published" || listing.status === "hidden";
}

function defaultWait(milliseconds: number, signal?: AbortSignal): Promise<void> {
  return new Promise((resolve, reject) => {
    const timer = setTimeout(resolve, milliseconds);
    signal?.addEventListener("abort", () => {
      clearTimeout(timer);
      reject(signal.reason ?? new DOMException("The request was aborted.", "AbortError"));
    }, { once: true });
  });
}

function CatalogBoundary({
  heading,
  copy,
  loading = false,
  onRetry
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

function humanize(value: string): string {
  const normalized = value.replaceAll("_", " ");
  return normalized.charAt(0).toUpperCase() + normalized.slice(1);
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
