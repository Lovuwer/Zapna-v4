"use client";

import React from "react";
import { AnimatedSelect } from "../components/catalog-setup-ui";
import type {
  CatalogEnrichmentAttentionReview,
  CatalogEnrichmentTaxonomyCategory,
  CatalogEnrichmentViewState,
} from "./catalog-enrichment";

export function CatalogEnrichmentPanel({
  enabled,
  state,
  onReview,
  onAcceptReady,
  onReviewAttention,
}: Readonly<{
  enabled: boolean;
  state: CatalogEnrichmentViewState;
  onReview(): void;
  onAcceptReady(): void;
  onReviewAttention(review: CatalogEnrichmentAttentionReview): void;
}>) {
  const proposal = state.proposal;
  const progress = state.progress ?? proposal?.progress;
  const readyNames = proposal?.names.summary.ready ?? 0;
  const readyCategories = proposal?.categories.summary.ready ?? 0;
  const readyFamilies = proposal?.families.summary.confidentFamilies ?? 0;

  if (!proposal) {
    const failedProducts = progress?.failedProducts ?? 0;
    const stageCopy = progress
      ? progress.stage === "preparing_products"
        ? "Preparing product details"
        : progress.stage === "final_checks"
          ? "Final catalog checks"
          : "Catalog preparation complete"
      : null;
    const hasDurablePreparationFailure = Boolean(state.problem && progress && failedProducts > 0);
    const problemCopy = hasDurablePreparationFailure
      ? `We couldn't finish preparing ${failedProducts.toLocaleString()} product${failedProducts === 1 ? "" : "s"}. Everything already completed is saved. Try again to continue from the saved progress.`
      : state.problem?.title;
    const actionLabel = state.busy
      ? "Preparing products…"
      : state.problem
        ? hasDurablePreparationFailure
          ? "Try preparation again"
          : state.problem.retryable
            ? "Try again"
            : "Preparation unavailable"
        : progress
          ? "Continue preparation"
          : "Prepare catalog";
    return <section aria-labelledby="catalog-enrichment-title">
      <p className="section-label">Catalog preparation</p>
      <h2 id="catalog-enrichment-title">Preparing your catalog</h2>
      <p className="muted-copy">Zapna prepares customer-facing names, categories and pack families from trusted product evidence. Item Code, GTIN, price, MRP, stock, and regulatory facts stay unchanged.</p>
      {progress ? <div className="workspace-grid" aria-live="polite" aria-label="Catalog preparation progress">
        {stageCopy ? <div><p><strong>{stageCopy}</strong></p></div> : null}
        <div><p><strong>{progress.completedProducts.toLocaleString()}</strong> of <strong>{progress.totalProducts.toLocaleString()}</strong> products prepared and saved</p></div>
        {progress.totalBatches > 0 ? <div><p><strong>{progress.completedBatches.toLocaleString()}</strong> of <strong>{progress.totalBatches.toLocaleString()}</strong> preparation groups saved</p></div> : null}
        {failedProducts > 0 ? <div><p><strong>{failedProducts.toLocaleString()}</strong> product{failedProducts === 1 ? "" : "s"} need another try. Everything already prepared is saved.</p></div> : null}
      </div> : null}
      {!state.problem && (state.busy || progress) ? <p className="muted-copy">You can leave or close this page. Zapna will keep preparing your catalog, and saved progress will be here when you return.</p> : null}
      {state.problem && problemCopy ? <p className="error-note" role="alert">{problemCopy}</p> : null}
      <div className="action-row">
        <button type="button" className="action-button" disabled={!enabled || state.busy || Boolean(state.problem && !state.problem.retryable)} onClick={onReview}>
          {actionLabel}
        </button>
      </div>
    </section>;
  }

  const verifiedReuseMembers = proposal.families.examples.flatMap((family) =>
    family.members
      .filter((member) => !member.canSeparate)
      .map((member) => ({ familyName: family.displayName, member })),
  );

  return <section aria-labelledby="catalog-enrichment-title">
    <p className="section-label">Customer presentation</p>
    <h2 id="catalog-enrichment-title">Review names, categories and Product families</h2>
    <p className="muted-copy">Ready proposals can be accepted together. Uncertain names, categories and Product families stay out of bulk acceptance and remain visible for individual review.</p>
    {progress ? <p className="muted-copy" aria-live="polite">Catalog preparation complete. Prepared and saved {progress.completedProducts.toLocaleString()} of {progress.totalProducts.toLocaleString()} products{progress.totalBatches > 0 ? ` across ${progress.completedBatches.toLocaleString()} preparation groups` : ""}.</p> : null}

    <div className="workspace-grid">
      <div><p className="section-label">Names</p><p><strong>{proposal.names.summary.ready}</strong> ready · <strong>{proposal.names.summary.attention}</strong> attention</p></div>
      <div><p className="section-label">Categories</p><p><strong>{proposal.categories.summary.ready}</strong> ready · <strong>{proposal.categories.summary.attention}</strong> attention</p></div>
    </div>

    <div className="workspace-grid" aria-label="Product family summary">
      <div><p><strong>{proposal.families.summary.sourceSkus}</strong> Source SKUs</p></div>
      <div><p><strong>{proposal.families.summary.proposedProducts}</strong> proposed Products</p></div>
      <div><p><strong>{proposal.families.summary.additionalVariants}</strong> additional Variant{proposal.families.summary.additionalVariants === 1 ? "" : "s"}</p></div>
      <div><p><strong>{proposal.families.summary.confidentFamilies}</strong> confident famil{proposal.families.summary.confidentFamilies === 1 ? "y" : "ies"}</p></div>
      <div><p><strong>{proposal.families.summary.attentionFamilies}</strong> famil{proposal.families.summary.attentionFamilies === 1 ? "y" : "ies"} needing attention</p></div>
    </div>

    {verifiedReuseMembers.length > 0 ? <div>
      <p className="section-label">Known GTIN reuse</p>
      <p className="muted-copy">These source products are already tied to a confirmed Verified catalog Product. Their exact GTIN evidence remains visible in the preceding source-product review.</p>
      <ul>{verifiedReuseMembers.map(({ familyName, member }) => <li key={`${familyName}:${member.sourceProductIdentity}`}>
        <strong>{member.sourceName}</strong> · {member.variantLabel} · Confirmed Verified catalog Product
      </li>)}</ul>
    </div> : null}

    {proposal.references.examples.length > 0 ? <div>
      <p className="section-label">Matching Open Food Facts evidence</p>
      <p className="muted-copy"><strong>{proposal.references.summary.matching}</strong> matching external reference{proposal.references.summary.matching === 1 ? "" : "s"}. These candidates support presentation review but do not become canonical authority.</p>
      <ul>{proposal.references.examples.map((reference) => {
        const candidate = [reference.metadata.brand, reference.metadata.name, reference.metadata.quantity]
          .filter((value): value is string => Boolean(value))
          .join(" · ");
        return <li key={`${reference.sourceProductIdentity}:${reference.gtin}`}>
          <strong>{reference.sourceProductIdentity}</strong> · GTIN {reference.gtin}{candidate ? <> · {candidate}</> : null}{reference.reason ? <>. {reference.reason}</> : null}
        </li>;
      })}</ul>
    </div> : null}

    {proposal.references.conflicts.length > 0 ? <div>
      <p className="section-label">Open Food Facts conflicts</p>
      <p className="muted-copy">These external candidates conflicted with trusted store or Verified Zapna evidence, so Zapna kept the trusted evidence instead of applying them automatically.</p>
      <ul>{proposal.references.conflicts.map((reference) => {
        const candidate = [reference.metadata.brand, reference.metadata.name, reference.metadata.quantity]
          .filter((value): value is string => Boolean(value))
          .join(" · ");
        return <li key={`${reference.sourceProductIdentity}:${reference.gtin}`}>
          <strong>{reference.sourceProductIdentity}</strong> · GTIN {reference.gtin}{candidate ? <> · OFF candidate: {candidate}</> : null}. {reference.reason ?? "The OFF candidate needs review before it can be reused."}
        </li>;
      })}</ul>
    </div> : null}

    {proposal.families.examples.length > 0 ? <div className="table-wrap">
      <table>
        <caption>Representative proposed Product families</caption>
        <thead><tr><th scope="col">Product</th><th scope="col">Variants</th><th scope="col">Review</th></tr></thead>
        <tbody>{proposal.families.examples.map((family) => <tr key={family.familyRef}>
          <td>{family.displayName}</td>
          <td>{family.members.map((member) => member.variantLabel).join(" · ")}</td>
          <td>{family.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
    </div> : null}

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
        <tbody>{proposal.categories.sourceCategoryMappings.slice(0, 5).map((item) => <tr key={item.sourceCategory}>
          <td>{item.sourceCategory}</td><td>{item.categoryId ?? "Uncategorized"}</td><td>{item.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
      {proposal.categories.sourceCategoryMappings.length > 5 ? <p>Showing 5 of {proposal.categories.sourceCategoryMappings.length.toLocaleString()} source category matches. All matches are included in the review; exceptions remain below.</p> : null}
    </div> : null}

    {proposal.categories.individualMappings.length > 0 ? <div className="table-wrap">
      <table>
        <caption>Products without a usable source category</caption>
        <thead><tr><th scope="col">Source name</th><th scope="col">Zapna category</th><th scope="col">Review</th></tr></thead>
        <tbody>{proposal.categories.individualMappings.slice(0, 5).map((item) => <tr key={item.sourceProductIdentity}>
          <td>{item.sourceName}</td><td>{item.categoryId ?? "Uncategorized"}</td><td>{item.status === "ready" ? "Ready" : "Attention"}</td>
        </tr>)}</tbody>
      </table>
      {proposal.categories.individualMappings.length > 5 ? <p>Showing 5 of {proposal.categories.individualMappings.length.toLocaleString()} product category matches. All matches are included in the review; exceptions remain below.</p> : null}
    </div> : null}

    {proposal.names.attention.length > 0 ? <div>
      <p className="section-label">Name exceptions</p>
      <ul>{proposal.names.attention.map((item) => <li key={item.sourceProductIdentity}>
        <strong>{item.sourceName}</strong> → {item.displayName}: {item.reason ?? "Needs review."}
        <div className="action-row">
          <button
            type="button"
            disabled={state.busy || !item.canAcceptProposal}
            aria-label={`Use proposed name for ${item.sourceName}`}
            onClick={() => onReviewAttention({ kind: "name", sourceProductIdentity: item.sourceProductIdentity, decision: "accept_proposal" })}
          >Use proposed name</button>
          <button
            type="button"
            disabled={state.busy}
            aria-label={`Keep source name for ${item.sourceName}`}
            onClick={() => onReviewAttention({ kind: "name", sourceProductIdentity: item.sourceProductIdentity, decision: "keep_source" })}
          >Keep source name</button>
        </div>
      </li>)}</ul>
    </div> : null}

    {proposal.categories.attention.length > 0 ? <div>
      <p className="section-label">Category exceptions</p>
      <ul>{proposal.categories.attention.map((item) => {
        const key = "sourceCategory" in item ? item.sourceCategory : item.sourceProductIdentity;
        const label = "sourceCategory" in item ? item.sourceCategory : item.sourceName;
        return <li key={key}>
          <strong>{label}</strong>: {item.reason ?? "Needs review."}
          <CategoryReviewControl
            disabled={Boolean(state.busy)}
            label={label}
            taxonomy={proposal.taxonomy}
            onApply={(categoryId) => onReviewAttention(
              "sourceCategory" in item
                ? { kind: "source_category", sourceCategory: item.sourceCategory, categoryId }
                : { kind: "category", sourceProductIdentity: item.sourceProductIdentity, categoryId },
            )}
          />
        </li>;
      })}</ul>
    </div> : null}

    {proposal.families.attention.length > 0 ? <div>
      <p className="section-label">Family exceptions</p>
      <ul>{proposal.families.attention.map((family) => <li key={family.familyRef}>
        <strong>{family.displayName}</strong>: {family.members.map((member) => member.variantLabel).join(" · ")}. {family.reason ?? "Needs review."}
        {family.members.length > 1 ? <ul>{family.members.map((member) => <li key={member.sourceProductIdentity}>
          <span>{member.sourceName}</span>
          {member.canSeparate ? <button
            type="button"
            disabled={state.busy}
            aria-label={`Keep ${member.sourceName} separate from ${family.displayName}`}
            onClick={() => onReviewAttention({
              kind: "family_member",
              familyRef: family.familyRef,
              sourceProductIdentity: member.sourceProductIdentity,
              decision: "keep_separate",
            })}
          >Keep this SKU separate</button> : <span>Confirmed canonical family member</span>}
        </li>)}</ul> : null}
        <div className="action-row">
          <button
            type="button"
            disabled={state.busy || !family.canAcceptProposal}
            aria-label={`Use proposed grouping for ${family.displayName}`}
            onClick={() => onReviewAttention({ kind: "family", familyRef: family.familyRef, decision: "accept_proposal" })}
          >Use proposed grouping</button>
          <button
            type="button"
            disabled={state.busy}
            aria-label={`Keep ${family.displayName} separate`}
            onClick={() => onReviewAttention({ kind: "family", familyRef: family.familyRef, decision: "keep_separate" })}
          >Keep separate</button>
        </div>
      </li>)}</ul>
    </div> : null}

    {state.problem ? <p className="error-note" role="alert">{state.problem.title}</p> : null}
    {state.accepted ? <p role="status">Accepted {state.accepted.accepted.names} ready names, {state.accepted.accepted.categories} ready category decisions, and {state.accepted.accepted.families} confident Product families. {state.accepted.attention.names + state.accepted.attention.categories + state.accepted.attention.families} exceptions remain for review.</p> : null}

    <div className="action-row">
      <button type="button" disabled={state.busy} onClick={onReview}>{state.busy ? "Working…" : "Review again"}</button>
      <button type="button" className="action-button" disabled={state.busy || state.accepted !== undefined || (readyNames === 0 && readyCategories === 0 && readyFamilies === 0)} onClick={onAcceptReady}>
        Accept {readyNames} ready names, {readyCategories} ready category decisions, and {readyFamilies} confident families
      </button>
    </div>
  </section>;
}

function CategoryReviewControl({
  disabled,
  label,
  taxonomy,
  onApply,
}: Readonly<{
  disabled: boolean;
  label: string;
  taxonomy: readonly CatalogEnrichmentTaxonomyCategory[];
  onApply(categoryId: string): void;
}>) {
  const [categoryId, setCategoryId] = React.useState("");

  return <div className="action-row">
    <AnimatedSelect
      ariaLabel={`Category for ${label}`}
      disabled={disabled}
      value={categoryId}
      onValueChange={setCategoryId}
      options={[{ value: "", label: "Choose Zapna category" }, ...taxonomy.map((category) => ({ value: category.categoryId, label: category.displayName }))]}
    />
    <button
      type="button"
      disabled={disabled || categoryId === ""}
      aria-label={`Apply category for ${label}`}
      onClick={() => onApply(categoryId)}
    >Apply category</button>
  </div>;
}
