"use client";

import React from "react";
import type { HumanConfirmedMappingProfile } from "./mapping-profile-review";
import type { SourceSkuPreviewViewState } from "./source-sku-preview";

export function SourceSkuPreviewPanel(props: Readonly<{
  enabled: boolean;
  profile: HumanConfirmedMappingProfile;
  state: SourceSkuPreviewViewState;
  onPreview(cursor?: string): void;
}>): React.ReactElement {
  const preview = props.state.data;
  if (!preview) {
    return <section aria-labelledby="source-sku-preview-title">
      <p className="section-label">Source SKU validation</p>
      <h3 id="source-sku-preview-title">Preview validated Source SKUs</h3>
      <p className="muted-copy">Check the confirmed source facts and deterministic commerce values before any later catalog action. The selected identity column is {props.profile.sourceProductIdentity.sourceHeader}.</p>
      {props.state.problem ? <p className="error-note" role="alert">{props.state.problem.title}</p> : null}
      <div className="action-row"><button type="button" className="action-button" disabled={!props.enabled || props.state.busy} onClick={() => props.onPreview()}>{props.state.busy ? "Validating Source SKUs…" : "Preview validated Source SKUs"}</button></div>
    </section>;
  }

  return <section aria-labelledby="source-sku-preview-title">
    <p className="section-label">Source SKU validation</p>
    <h3 id="source-sku-preview-title">Preview validated Source SKUs</h3>
    <p className="muted-copy">{preview.summary.total} rows · {preview.summary.ready} ready · {preview.summary.errors} needs attention · {preview.summary.warnings} warning{preview.summary.warnings === 1 ? "" : "s"}</p>
    <p className="muted-copy">Raw source facts are shown alongside deterministic values. AI does not create or change item identity, price, MRP, or stock.</p>
    {props.state.problem ? <p className="error-note" role="alert">{props.state.problem.title}</p> : null}
    <div className="table-wrap" tabIndex={0} aria-label="Validated Source SKU table"><table>
      <caption className="sr-only">Validated Source SKU preview</caption>
      <thead><tr><th scope="col">Source row</th><th scope="col">Source identity</th><th scope="col">Item Code</th><th scope="col">Barcode / GTIN</th><th scope="col">Raw name</th><th scope="col">MRP</th><th scope="col">Selling price</th><th scope="col">Stock</th><th scope="col">Review</th></tr></thead>
      <tbody>{preview.rows.map((row) => <tr key={row.sourceRowNumber}>
        <th scope="row" className="mono">{row.sourceRowNumber}</th>
        <td>{row.sourceFacts.sourceProductIdentity ?? "—"}</td>
        <td>{row.sourceFacts.itemCode ?? "—"}</td>
        <td>{row.sourceFacts.barcode ?? "—"}</td>
        <td>{row.sourceFacts.rawName ?? "—"}</td>
        <td><MoneyValue raw={row.sourceFacts.mrp} paise={row.normalized.mrpPaise} /></td>
        <td><MoneyValue raw={row.sourceFacts.sellingPrice} paise={row.normalized.sellingPricePaise} /></td>
        <td><StockValue raw={row.sourceFacts.stock} quantity={row.normalized.stockQuantity} onlineQuantity={row.normalized.onlineStockQuantity} /></td>
        <td><strong>{row.status === "ready" ? "Ready" : "Needs attention"}</strong>{row.errors.length || row.warnings.length ? <ul>{[...row.errors, ...row.warnings].map((issue, index) => <li key={`${issue.code}-${index}`}>{issue.message}</li>)}</ul> : null}</td>
      </tr>)}</tbody>
    </table></div>
    <div className="action-row">
      <button type="button" disabled={!props.enabled || props.state.busy} onClick={() => props.onPreview()}>{props.state.busy ? "Validating Source SKUs…" : "Start over"}</button>
      {preview.page.nextCursor ? <button type="button" className="action-button" disabled={!props.enabled || props.state.busy} onClick={() => props.onPreview(preview.page.nextCursor)}>Next page</button> : null}
    </div>
  </section>;
}

function MoneyValue(props: Readonly<{ raw: string | null; paise: number | null }>) {
  if (props.raw === null) return <>—</>;
  if (props.paise === null) return <>{props.raw}</>;
  return <>{props.raw} ({props.paise.toLocaleString("en-IN")} paise)</>;
}

function StockValue(props: Readonly<{ raw: string | null; quantity: number | null; onlineQuantity: number | null }>) {
  if (props.raw === null) return <>—</>;
  if (props.quantity === null) return <>{props.raw}</>;
  if (props.quantity < 0) return <>{props.raw} (online {props.onlineQuantity ?? 0})</>;
  return <>{props.raw} ({props.quantity})</>;
}
