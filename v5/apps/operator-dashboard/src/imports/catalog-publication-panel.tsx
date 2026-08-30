"use client";

import React from "react";
import type { CatalogPublicationPreviewRow, CatalogPublicationViewState } from "./catalog-publication";

const MAX_DIFF_ROWS = 20;

export function CatalogPublicationPanel({
  enabled,
  state,
  onPreview,
  onApply,
  onRollback,
}: Readonly<{
  enabled: boolean;
  state: CatalogPublicationViewState;
  onPreview(): void;
  onApply(): void;
  onRollback(): void;
}>) {
  if (!state.preview) {
    return <section aria-labelledby="catalog-publication-title">
      <p className="section-label">Import review</p>
      <h4 id="catalog-publication-title">Review changes before applying</h4>
      <p className="muted-copy">See the store listings, prices and stock this import would change. Ordinary updates stay simple; unusual commercial changes are called out for attention.</p>
      {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
      <div className="action-row">
        <button type="button" className="action-button" disabled={!enabled || state.busy} onClick={onPreview}>
          {state.busy ? "Reviewing…" : "Review import changes"}
        </button>
      </div>
    </section>;
  }

  const preview = state.preview;
  const summary = preview.summary;
  const massDisappearance = preview.disappearance?.suspiciousMassDisappearance === true;
  const anomalyRows = preview.rows.filter((row) =>
    row.anomalies.some((anomaly) => anomaly.code !== "catalog_import.mass_disappearance"));
  const visibleAnomalyRows = anomalyRows.slice(0, MAX_DIFF_ROWS);
  const diffRows = preview.rows.filter((row) =>
    !(massDisappearance && row.kind === "newly_unavailable"));
  const visibleDiffRows = diffRows.slice(0, MAX_DIFF_ROWS);
  const disappearanceExamples = massDisappearance
    ? preview.rows.filter((row) => row.kind === "newly_unavailable").slice(0, 3)
    : [];
  const rollbackComplete = state.rollback !== undefined;

  return <section aria-labelledby="catalog-publication-title">
    <p className="section-label">Import review</p>
    <h4 id="catalog-publication-title">Changes in this import</h4>
    <p className="muted-copy">This is one batch. Small day-to-day price and stock changes do not need separate approval for every row.</p>

    <ul aria-label="Import change counts">
      <li>{countLabel(summary.createdListings, "new listing")}</li>
      <li>{countLabel(summary.priceMrpChanges, "price / MRP change")}</li>
      <li>{countLabel(summary.stockChanges, "stock change")}</li>
      <li>{countLabel(summary.newlyUnavailable, "newly unavailable listing")}</li>
      <li>{countLabel(summary.enrichmentExceptions, "product still needing enrichment")}</li>
      <li>{countLabel(summary.validationFailures, "validation failure")}</li>
      <li>{countLabel(summary.quarantinedConflicts, "quarantined conflict")}</li>
    </ul>

    {massDisappearance ? <div role="alert">
      <strong>Many current products would become unavailable</strong>
      <p>{countLabel(preview.disappearance!.count, "current listing")} are missing from this complete snapshot. Review this batch-level change before applying.</p>
      {disappearanceExamples.length > 0 ? <p>Examples: {disappearanceExamples.map(friendlyIdentity).join(", ")}.</p> : null}
    </div> : null}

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

    {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
    {state.applied && !rollbackComplete ? <div role="status">
      <strong>Import applied</strong>
      <p>The reviewed batch is live. Undo restores only the store listing price, stock and availability facts changed by this import; other products and shared catalog records are left alone.</p>
    </div> : null}
    {rollbackComplete ? <div role="status"><strong>Import undone</strong><p>The previous store listing facts were restored. The record that this import happened is retained.</p></div> : null}

    <div className="action-row">
      {!state.applied ? <>
        <button type="button" disabled={state.busy} onClick={onPreview}>Review again</button>
        <button type="button" className="action-button" disabled={!enabled || state.busy} onClick={onApply}>
          {state.busy ? "Applying…" : "Apply import"}
        </button>
      </> : null}
      {state.applied && !rollbackComplete ? <button type="button" className="action-button" disabled={state.busy} onClick={onRollback}>
        {state.busy ? "Undoing…" : "Undo this import"}
      </button> : null}
    </div>
  </section>;
}

function countLabel(count: number, singular: string): string {
  return `${count} ${singular}${count === 1 ? "" : "s"}`;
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
  if (row.kind === "created_listing" && row.after) {
    return `new listing at ${money(row.after.sellingPricePaise)}, stock ${row.after.stockQuantity}, ${row.after.available ? "available" : "unavailable"}`;
  }
  if (row.kind === "validation_failure") return "row has validation errors and will not be published";
  if (row.kind === "enrichment_exception") return "product still needs enrichment before publication";
  if (row.kind === "quarantined_conflict") return "GTIN conflict remains quarantined";
  return "";
}

function money(paise: number): string {
  return `₹${(paise / 100).toLocaleString("en-IN", { maximumFractionDigits: 2 })}`;
}
