"use client";

import type { CatalogEnrichmentViewState } from "./catalog-enrichment";

export function CatalogEnrichmentPanel({
  enabled,
  state,
  onReview,
  onAcceptReady,
}: Readonly<{
  enabled: boolean;
  state: CatalogEnrichmentViewState;
  onReview(): void;
  onAcceptReady(): void;
}>) {
  const proposal = state.proposal;
  const readyNames = proposal?.names.summary.ready ?? 0;
  const readyCategories = proposal?.categories.summary.ready ?? 0;

  if (!proposal) {
    return <section aria-labelledby="catalog-enrichment-title">
      <p className="section-label">Customer presentation</p>
      <h4 id="catalog-enrichment-title">Organize names and categories</h4>
      <p className="muted-copy">Gemini reviews only trusted product names and source categories. Item Code, GTIN, price, MRP, stock, and regulatory facts stay server-owned and are not part of this review.</p>
      {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
      <div className="action-row">
        <button type="button" className="action-button" disabled={!enabled || state.busy} onClick={onReview}>
          {state.busy ? "Reviewing…" : "Review names and categories"}
        </button>
      </div>
    </section>;
  }

  return <section aria-labelledby="catalog-enrichment-title">
    <p className="section-label">Customer presentation</p>
    <h4 id="catalog-enrichment-title">Review names and categories</h4>
    <p className="muted-copy">Ready proposals can be accepted together. Uncertain names and categories stay out of bulk acceptance and remain visible for individual review.</p>

    <div className="workspace-grid">
      <div><p className="section-label">Names</p><p><strong>{proposal.names.summary.ready}</strong> ready · <strong>{proposal.names.summary.attention}</strong> attention</p></div>
      <div><p className="section-label">Categories</p><p><strong>{proposal.categories.summary.ready}</strong> ready · <strong>{proposal.categories.summary.attention}</strong> attention</p></div>
    </div>

    {proposal.names.examples.length > 0 ? <div className="table-wrap">
      <table>
        <caption>Representative before and after customer names</caption>
        <thead><tr><th scope="col">Source name</th><th scope="col">Customer name</th><th scope="col">Review</th></tr></thead>
        <tbody>{proposal.names.examples.map((item) => <tr key={item.sourceProductIdentity}>
          <td>{item.sourceName}</td><td>{item.displayName}</td><td>{item.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
    </div> : null}

    {proposal.categories.sourceCategoryMappings.length > 0 ? <div className="table-wrap">
      <table>
        <caption>Source category mappings</caption>
        <thead><tr><th scope="col">Source category</th><th scope="col">Zapna category</th><th scope="col">Review</th></tr></thead>
        <tbody>{proposal.categories.sourceCategoryMappings.map((item) => <tr key={item.sourceCategory}>
          <td>{item.sourceCategory}</td><td>{item.categoryId ?? "Uncategorized"}</td><td>{item.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
    </div> : null}

    {proposal.categories.individualMappings.length > 0 ? <div className="table-wrap">
      <table>
        <caption>Products without a usable source category</caption>
        <thead><tr><th scope="col">Source name</th><th scope="col">Zapna category</th><th scope="col">Review</th></tr></thead>
        <tbody>{proposal.categories.individualMappings.map((item) => <tr key={item.sourceProductIdentity}>
          <td>{item.sourceName}</td><td>{item.categoryId ?? "Uncategorized"}</td><td>{item.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
    </div> : null}

    {proposal.names.attention.length > 0 ? <div>
      <p className="section-label">Name exceptions</p>
      <ul>{proposal.names.attention.map((item) => <li key={item.sourceProductIdentity}><strong>{item.sourceName}</strong> → {item.displayName}: {item.reason ?? "Needs review."}</li>)}</ul>
    </div> : null}

    {proposal.categories.attention.length > 0 ? <div>
      <p className="section-label">Category exceptions</p>
      <ul>{proposal.categories.attention.map((item) => {
        const key = "sourceCategory" in item ? item.sourceCategory : item.sourceProductIdentity;
        const label = "sourceCategory" in item ? item.sourceCategory : item.sourceName;
        return <li key={key}><strong>{label}</strong>: {item.reason ?? "Needs review."}</li>;
      })}</ul>
    </div> : null}

    {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
    {state.accepted ? <p role="status">Accepted {state.accepted.accepted.names} ready names and {state.accepted.accepted.categories} ready category decisions. {state.accepted.attention.names + state.accepted.attention.categories} exceptions remain for review.</p> : null}

    <div className="action-row">
      <button type="button" disabled={state.busy} onClick={onReview}>{state.busy ? "Working…" : "Review again"}</button>
      <button type="button" className="action-button" disabled={state.busy || state.accepted !== undefined || readyNames === 0 || readyCategories === 0} onClick={onAcceptReady}>
        Accept {readyNames} ready names
      </button>
    </div>
  </section>;
}
