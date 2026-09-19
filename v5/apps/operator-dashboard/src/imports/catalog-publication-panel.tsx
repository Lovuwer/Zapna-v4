"use client";

import React, { useState } from "react";
import { PreviewFrame } from "../components/catalog-setup-ui";
import type {
  CatalogPublicationCustomerProduct,
  CatalogPublicationPreviewRow,
  CatalogPublicationViewState,
} from "./catalog-publication";

const MAX_DIFF_ROWS = 20;
const MAX_PREVIEW_PRODUCTS = 12;

export function CatalogPublicationPanel({
  enabled,
  state,
  onPreview,
  onApply,
  onRollback,
  showRollback = true,
}: Readonly<{
  enabled: boolean;
  state: CatalogPublicationViewState;
  onPreview(): void;
  onApply(): void;
  onRollback(): void;
  showRollback?: boolean;
}>) {
  const [viewport, setViewport] = useState<"desktop" | "mobile">("desktop");
  if (!state.preview) {
    return <section aria-labelledby="catalog-publication-title">
      <p className="section-label">Customer preview</p>
      <h2 id="catalog-publication-title">Preview your customer store</h2>
      <p className="muted-copy">See the customer-facing products, prices and availability Zapna will publish. Previewing does not change the live store.</p>
      {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
      <div className="action-row">
        <button type="button" className="action-button" disabled={!enabled || state.busy} onClick={onPreview}>
          {state.busy ? "Preparing preview…" : "Preview customer catalog"}
        </button>
      </div>
    </section>;
  }

  const preview = state.preview;
  const summary = preview.summary;
  const readyCount = preview.customerPreview.readyListingCount;
  const attentionCount = summary.enrichmentExceptions + summary.quarantinedConflicts;
  const excludedCount = summary.validationFailures;
  const massDisappearance = preview.disappearance?.suspiciousMassDisappearance === true;
  const anomalyRows = preview.rows.filter((row) =>
    row.anomalies.some((anomaly) => anomaly.code !== "catalog_import.mass_disappearance"));
  const visibleAnomalyRows = anomalyRows.slice(0, MAX_DIFF_ROWS);
  const diffRows = preview.rows.filter((row) => !(massDisappearance && row.kind === "newly_unavailable"));
  const visibleDiffRows = diffRows.slice(0, MAX_DIFF_ROWS);
  const disappearanceExamples = massDisappearance
    ? preview.rows.filter((row) => row.kind === "newly_unavailable").slice(0, 3)
    : [];
  const rollbackComplete = state.rollback !== undefined;
  const visibleProducts = preview.customerPreview.products.slice(0, MAX_PREVIEW_PRODUCTS);
  const categoryGroups = groupCustomerPreviewProducts(visibleProducts);

  return <section aria-labelledby="catalog-publication-title">
    <p className="section-label">Customer preview</p>
    <h2 id="catalog-publication-title">Preview your customer store</h2>
    <p className="muted-copy">These cards use the server-authored Product and Variant facts that drive the Customer app. Products still needing attention or source correction stay out of this preview and remain unpublished.</p>

    <div className="catalog-review-summary" aria-label="Catalog review summary">
      <div><span>Ready</span><strong>{readyCount.toLocaleString()}</strong><small>can publish now</small></div>
      <div><span>Needs attention</span><strong>{attentionCount.toLocaleString()}</strong><small>stays hidden</small></div>
      <div><span>Excluded</span><strong>{excludedCount.toLocaleString()}</strong><small>fix source data</small></div>
    </div>

    <div className="customer-preview-toolbar" aria-label="Customer preview viewport">
      <span>Customer view</span>
      <div role="group" aria-label="Preview device">
        <button type="button" aria-pressed={viewport === "desktop"} onClick={() => setViewport("desktop")}>Desktop</button>
        <button type="button" aria-pressed={viewport === "mobile"} onClick={() => setViewport("mobile")}>Mobile</button>
      </div>
    </div>
    <PreviewFrame device={viewport}>
      <div className="customer-preview-storefront">
        <div className="customer-preview-storefront-header"><strong>Your store</strong><span>{readyCount.toLocaleString()} products ready</span></div>
        {categoryGroups.length > 0 ? <nav className="customer-preview-categories" aria-label="Preview categories">
          {categoryGroups.map((group) => <span key={group.key}>{group.label}</span>)}
        </nav> : null}
        {visibleProducts.length > 0
          ? <div className="customer-preview-category-groups">{categoryGroups.map((group) => <section key={group.key} aria-labelledby={`preview-category-${group.key}`}>
            <p className="customer-preview-category-parent">{group.parentLabel}</p>
            <h3 id={`preview-category-${group.key}`}>{group.label}</h3>
            <div className="customer-preview-products">{group.products.map((product) => <CustomerPreviewProduct key={product.id} product={product} />)}</div>
          </section>)}</div>
          : <p className="customer-preview-empty">No products are Ready to publish yet.</p>}
        {preview.customerPreview.products.length > MAX_PREVIEW_PRODUCTS
          ? <p className="customer-preview-more">Showing {MAX_PREVIEW_PRODUCTS} representative products from the real {preview.customerPreview.products.length.toLocaleString()}-Product preview.</p>
          : null}
      </div>
    </PreviewFrame>

    {massDisappearance ? <div className="publication-warning" role="alert">
      <strong>Many current products would become unavailable</strong>
      <p>{countLabel(preview.disappearance!.count, "current listing")} are missing from this complete snapshot. Review this batch-level change before publishing.</p>
      {disappearanceExamples.length > 0 ? <p>Examples: {disappearanceExamples.map(friendlyIdentity).join(", ")}.</p> : null}
    </div> : null}

    {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
    {state.applied && !rollbackComplete ? <div className="publication-success" role="status">
      <strong>{countLabel(readyCount, "product").replace(/^([\d,]+) products?$/, (_, count) => `${count} product${Number(count.replace(/,/g, "")) === 1 ? " is" : "s are"} live`)}</strong>
      <p>Customers now see the reviewed catalog. Products that still need attention or source correction remain hidden.</p>
    </div> : null}
    {rollbackComplete ? <div role="status"><strong>Import undone</strong><p>The previous store listing facts were restored. The record that this import happened is retained.</p></div> : null}

    <details className="technical-details">
      <summary>Import change details</summary>
      <p className="muted-copy">Technical before/after evidence is kept here so the primary task stays focused on what customers will see.</p>
      <ul aria-label="Import change counts">
        <li>{countLabel(summary.createdListings, "new listing")}</li>
        <li>{countLabel(summary.priceMrpChanges, "price / MRP change")}</li>
        <li>{countLabel(summary.stockChanges, "stock change")}</li>
        <li>{countLabel(summary.newlyUnavailable, "newly unavailable listing")}</li>
        <li>{countLabel(summary.enrichmentExceptions, "product still needing enrichment")}</li>
        <li>{countLabel(summary.validationFailures, "validation failure")}</li>
        <li>{countLabel(summary.quarantinedConflicts, "quarantined conflict")}</li>
      </ul>
      {visibleDiffRows.length > 0 ? <div aria-labelledby="catalog-publication-diff">
        <p className="section-label" id="catalog-publication-diff">Before / after details</p>
        <ul>{visibleDiffRows.map((row, index) => <li key={`${row.sourceProductIdentity ?? "missing"}-${row.sourceRowNumber ?? index}`}>
          <strong>{friendlyIdentity(row)}</strong>{friendlyDiff(row) ? <span>: {friendlyDiff(row)}</span> : null}
        </li>)}</ul>
        {diffRows.length > visibleDiffRows.length ? <p className="muted-copy">Showing {visibleDiffRows.length} of {diffRows.length} changed rows. Use the counts above for the full batch.</p> : null}
      </div> : null}
      {anomalyRows.length > 0 ? <div aria-labelledby="catalog-publication-anomalies">
        <p className="section-label" id="catalog-publication-anomalies">Check these unusual changes</p>
        <ul>{visibleAnomalyRows.map((row, index) => <li key={`${row.sourceProductIdentity ?? "missing"}-${row.sourceRowNumber ?? index}`}>
          <strong>{friendlyIdentity(row)}</strong>: {row.anomalies.map((anomaly) => friendlyAnomaly(anomaly.code, anomaly.message)).join(" · ")}
          {row.before && row.after ? <span> {friendlyBeforeAfter(row)}</span> : null}
        </li>)}</ul>
        {anomalyRows.length > visibleAnomalyRows.length ? <p className="muted-copy">Showing {visibleAnomalyRows.length} of {anomalyRows.length} unusual changes.</p> : null}
      </div> : <p role="status">No unusual commercial changes were detected.</p>}
    </details>

    <div className="action-row publication-actions">
      {!state.applied ? <>
        <button type="button" disabled={state.busy} onClick={onPreview}>Refresh preview</button>
        <button type="button" className="action-button" disabled={!enabled || state.busy || readyCount === 0} onClick={onApply}>
          {state.busy ? "Publishing…" : `Publish ${countLabel(readyCount, "product")}`}
        </button>
      </> : null}
      {showRollback && state.applied && !rollbackComplete ? <button type="button" disabled={state.busy} onClick={onRollback}>
        {state.busy ? "Undoing…" : "Undo this import"}
      </button> : null}
    </div>
  </section>;
}

function CustomerPreviewProduct({ product }: Readonly<{ product: CatalogPublicationCustomerProduct }>) {
  return <article className="customer-preview-product">
    <div className="customer-preview-image">
      {product.images[0] ? <img src={product.images[0]} alt="" /> : <span aria-hidden="true">Product image</span>}
    </div>
    <div className="customer-preview-product-copy">
      {product.brand ? <span>{product.brand}</span> : null}
      <strong>{product.name}</strong>
      {product.variants.length > 0 ? <div className="customer-preview-variants">{product.variants.map((variant) => <div className="customer-preview-variant" key={variant.id}>
        <small>{variant.label}</small>
        <div className="customer-preview-price"><b>{variant.displayPrice}</b>{variant.displayOriginalPrice ? <s>{variant.displayOriginalPrice}</s> : null}{variant.displayDiscount ? <em>{variant.displayDiscount}</em> : null}</div>
        <span className="customer-preview-stock" data-in-stock={variant.inStock}>{variant.inStock ? "In stock" : "Out of stock"}</span>
      </div>)}</div> : <span className="customer-preview-stock" data-in-stock="false">Unavailable</span>}
    </div>
  </article>;
}

function groupCustomerPreviewProducts(products: readonly CatalogPublicationCustomerProduct[]) {
  const groups = new Map<string, { key: string; label: string; parentLabel: string; products: CatalogPublicationCustomerProduct[] }>();
  for (const product of products) {
    const key = product.subcategoryId ?? product.categoryId;
    const existing = groups.get(key);
    if (existing) {
      existing.products.push(product);
      continue;
    }
    groups.set(key, {
      key,
      label: humanizeTaxonomyId(key),
      parentLabel: product.subcategoryId ? humanizeTaxonomyId(product.categoryId) : "Category",
      products: [product],
    });
  }
  return [...groups.values()];
}

function humanizeTaxonomyId(value: string): string {
  return value
    .split("-")
    .filter(Boolean)
    .map((part) => part[0] ? `${part[0].toUpperCase()}${part.slice(1)}` : part)
    .join(" ");
}

function countLabel(count: number, singular: string): string {
  return `${count.toLocaleString("en-IN")} ${singular}${count === 1 ? "" : "s"}`;
}

function friendlyIdentity(row: CatalogPublicationPreviewRow): string {
  if (row.sourceProductIdentity) return `Product ${row.sourceProductIdentity}`;
  return row.sourceRowNumber ? `Source row ${row.sourceRowNumber}` : "Affected listing";
}

function friendlyAnomaly(code: string, fallback: string): string {
  switch (code) {
    case "catalog_import.extreme_price_change": return "Large price change";
    case "catalog_import.invalid_price": return "Invalid zero or negative price";
    case "catalog_import.mrp_contradiction": return "MRP is below the selling price";
    case "catalog_import.impossible_packaged_quantity": return "Packaged stock is not a whole quantity";
    case "catalog_import.mass_disappearance": return "Many current products would become unavailable";
    default: return fallback;
  }
}

function friendlyBeforeAfter(row: CatalogPublicationPreviewRow): string {
  const before = row.before!;
  const after = row.after!;
  const parts: string[] = [];
  if (row.changes.includes("price_mrp")) parts.push(`price ${money(before.sellingPricePaise)} → ${money(after.sellingPricePaise)}`);
  if (row.changes.includes("stock")) parts.push(`stock ${before.stockQuantity} → ${after.stockQuantity}`);
  if (row.changes.includes("availability")) parts.push(`${before.available ? "available" : "unavailable"} → ${after.available ? "available" : "unavailable"}`);
  return parts.length > 0 ? `(${parts.join(", ")})` : "";
}

function friendlyDiff(row: CatalogPublicationPreviewRow): string {
  if (row.before && row.after) return friendlyBeforeAfter(row);
  if (row.kind === "created_listing" && row.after) return `new listing at ${money(row.after.sellingPricePaise)}, stock ${row.after.stockQuantity}, ${row.after.available ? "available" : "unavailable"}`;
  if (row.kind === "validation_failure") return "row has validation errors and will not be published";
  if (row.kind === "enrichment_exception") return "product still needs enrichment before publication";
  if (row.kind === "quarantined_conflict") return "GTIN conflict remains quarantined";
  return "";
}

function money(paise: number): string {
  return `₹${(paise / 100).toLocaleString("en-IN", { maximumFractionDigits: 2 })}`;
}
