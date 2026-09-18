"use client";

import React, { useState } from "react";
import { AnimatedSelect } from "../components/catalog-setup-ui";
import {
  MAPPING_TARGET_FIELDS,
  type HumanConfirmedMappingProfile,
  type MappingDecision,
  type MappingProfileProposal,
  type MappingReviewRow,
  type MappingTargetField
} from "./mapping-profile-review";

export type MappingProfileReviewViewState = Readonly<{
  proposal?: MappingProfileProposal;
  confirmed?: HumanConfirmedMappingProfile;
  savingDraft?: boolean;
  draftSaveFailed?: boolean;
  busy?: boolean;
  problem?: Readonly<{ code: string; title: string; retryable: boolean }>;
}>;

export function MappingProfileReviewPanel(props: Readonly<{
  enabled: boolean;
  state: MappingProfileReviewViewState;
  onReview(aiSampleDisclosureAcknowledged: boolean): void;
  onRetryDraft?(): void;
  onConfirm(mappings: readonly MappingDecision[]): void;
}>) {
  if (props.state.confirmed) return <SavedProfile profile={props.state.confirmed} />;
  if (props.state.proposal) return <ProposalReview key={props.state.proposal.proposalId} proposal={props.state.proposal} enabled={props.enabled} busy={Boolean(props.state.busy)} problem={props.state.problem} onConfirm={props.onConfirm} />;
  if (props.state.savingDraft) return <section aria-live="polite"><p className="section-label">Catalog setup</p><h4>Saving your table choice</h4><p className="muted-copy">Zapna is saving the detected table and product identifier so you can safely continue this setup after a refresh.</p></section>;
  return <Disclosure enabled={props.enabled && !props.state.draftSaveFailed} busy={Boolean(props.state.busy)} problem={props.state.problem} draftSaveFailed={Boolean(props.state.draftSaveFailed)} onRetryDraft={props.onRetryDraft} onReview={props.onReview} />;
}

function Disclosure(props: Readonly<{
  enabled: boolean;
  busy: boolean;
  problem?: Readonly<{ title: string; retryable: boolean }>;
  draftSaveFailed: boolean;
  onRetryDraft?(): void;
  onReview(aiSampleDisclosureAcknowledged: boolean): void;
}>) {
  const [acknowledged, setAcknowledged] = useState(false);
  return <section aria-labelledby="ai-sample-disclosure-title">
    <p className="section-label">AI-assisted review</p>
    <h4 id="ai-sample-disclosure-title">Review the sample-data disclosure</h4>
    <p className="muted-copy">Only the selected sheet headers and a small sample of rows are sent to the AI provider to independently review Zapna&apos;s deterministic mapping proposal. Store, outlet, account, and unrelated workbook data are not included.</p>
    <p className="muted-copy">Source Product Identity, item code, barcode / GTIN, price, MRP, stock, tax or regulatory hints, and other source facts remain source-controlled. AI cannot create or repair those facts.</p>
    <label><input type="checkbox" checked={acknowledged} onChange={(event) => setAcknowledged(event.target.checked)} /> I understand what sample data will be sent</label>
    {props.problem ? <p className="error-note" role="alert">{props.problem.title}{props.problem.retryable ? (props.draftSaveFailed ? " Retry saving this table choice before continuing." : " You can try the review again.") : ""}</p> : null}
    {props.draftSaveFailed && props.onRetryDraft ? <div className="action-row"><button type="button" className="secondary-button" disabled={props.busy} onClick={props.onRetryDraft}>Retry saving table choice</button></div> : null}
    <div className="action-row"><button type="button" className="action-button" disabled={!props.enabled || !acknowledged || props.busy} onClick={() => props.onReview(true)}>{props.busy ? "Reviewing mapping…" : "Review mapping with AI"}</button></div>
  </section>;
}

function ProposalReview(props: Readonly<{
  proposal: MappingProfileProposal;
  enabled: boolean;
  busy: boolean;
  problem?: Readonly<{ title: string; retryable: boolean }>;
  onConfirm(mappings: readonly MappingDecision[]): void;
}>) {
  const identity = props.proposal.sourceProductIdentity.sourceHeader;
  const [showAllColumns, setShowAllColumns] = useState(false);
  const [decisions, setDecisions] = useState<Readonly<Record<string, MappingTargetField | null | undefined>>>(() => Object.fromEntries(
    props.proposal.mappingRows.map((row) => [row.sourceHeader, row.suggestedField ?? (row.sourceHeader === identity ? null : undefined)])
  ));
  const complete = props.proposal.mappingRows.every((row) => decisions[row.sourceHeader] !== undefined);
  const attentionRows = props.proposal.mappingRows.filter((row) => row.needsReview || row.suggestedField === null);
  const safeRows = props.proposal.mappingRows.filter((row) => !row.needsReview && row.suggestedField !== null);
  const visibleRows = showAllColumns ? props.proposal.mappingRows : attentionRows;

  function setDecision(sourceHeader: string, value: string) {
    setDecisions((current) => ({
      ...current,
      [sourceHeader]: value === "__ignore__" || value === "__identity_only__"
        ? null
        : value === ""
          ? undefined
          : value as MappingTargetField
    }));
  }

  function confirm() {
    if (!props.enabled || props.busy || !complete) return;
    props.onConfirm(props.proposal.mappingRows.map((row) => ({
      sourceHeader: row.sourceHeader,
      targetField: decisions[row.sourceHeader] ?? null
    })));
  }

  return <section aria-labelledby="mapping-review-title">
    <p className="section-label">Review mapping</p>
    <h3 id="mapping-review-title">We think we understood your inventory file</h3>
    <p className="muted-copy">Zapna matched {safeRows.length} of {props.proposal.mappingRows.length} columns confidently. Review only the {attentionRows.length} column{attentionRows.length === 1 ? "" : "s"} that still need your input.</p>
    <div className="mapping-summary" role="status"><strong>Matched {safeRows.length} of {props.proposal.mappingRows.length} columns</strong><span>{attentionRows.length === 0 ? "No column exceptions." : `${attentionRows.length} need${attentionRows.length === 1 ? "s" : ""} attention.`}</span></div>
    {visibleRows.length > 0 ? <div className="table-wrap"><table>
      <caption className="sr-only">Inventory column mapping review</caption>
      <thead><tr><th scope="col">Source column</th><th scope="col">Examples</th><th scope="col">Use as</th><th scope="col">Why</th></tr></thead>
      <tbody>{visibleRows.map((row) => <tr key={row.sourceHeader}>
        <th scope="row">{row.sourceHeader}</th>
        <td>{row.examples.length ? row.examples.join(", ") : "No populated examples"}</td>
        <td><AnimatedSelect ariaLabel={`${row.sourceHeader} meaning`} disabled={!props.enabled || props.busy} value={decisionValue(decisions[row.sourceHeader], row.sourceHeader === identity)} onValueChange={(value) => setDecision(row.sourceHeader, value)} options={[
          { value: "", label: "Choose meaning" },
          ...MAPPING_TARGET_FIELDS.map((field) => ({ value: field, label: fieldLabel(field) })),
          ...(row.sourceHeader === identity ? [{ value: "__identity_only__", label: "Product identifier only" }] : []),
          ...(row.canIgnore && row.sourceHeader !== identity ? [{ value: "__ignore__", label: "Ignore this column" }] : []),
        ]} /></td>
        <td>{humanReason(row)}</td>
      </tr>)}</tbody>
    </table></div> : null}
    {safeRows.length > 0 ? <button type="button" className="secondary-button mapping-inspect-all" disabled={!props.enabled || props.busy} aria-expanded={showAllColumns} onClick={() => setShowAllColumns((current) => !current)}>{showAllColumns ? "Show only columns needing attention" : "Review all columns"}</button> : null}

    <div className="mapping-identity-confirmed" role="status"><strong>Product identifier confirmed</strong><span>{identity}</span><small>{props.proposal.sourceProductIdentity.explanation}</small></div>

    {props.problem ? <p className="error-note" role="alert">{props.problem.title}{props.problem.retryable ? " You can try saving again." : ""}</p> : null}
    <div className="action-row"><button type="button" className="action-button" disabled={!props.enabled || !complete || props.busy} onClick={confirm}>{props.busy ? "Saving mapping…" : "Confirm mapping"}</button></div>
  </section>;
}

function SavedProfile({ profile }: { profile: HumanConfirmedMappingProfile }) {
  return <section aria-labelledby="mapping-saved-title">
    <p className="section-label">Mapping saved</p>
    <h3 id="mapping-saved-title">This export format is confirmed</h3>
    <p className="muted-copy">Zapna saved this mapping for {profile.sourceShape.sheetName}. Source Product Identity: {profile.sourceProductIdentity.sourceHeader}.</p>
  </section>;
}

function humanReason(row: MappingReviewRow): string {
  if (row.needsReview && row.providerSuggestedField) return `Zapna could not safely decide this column. AI review suggests ${fieldLabel(row.providerSuggestedField)}; confirm or change it.`;
  if (row.needsReview) return "Zapna could not safely decide this column. Choose a meaning, use it only as the product identifier, or ignore it.";
  if (row.suggestedField) return `The column name and sample values match ${fieldLabel(row.suggestedField)}.`;
  return "Review this column before saving the mapping.";
}

function decisionValue(value: MappingTargetField | null | undefined, identityOnly: boolean): string {
  if (value === null) return identityOnly ? "__identity_only__" : "__ignore__";
  return value ?? "";
}

export function fieldLabel(field: MappingTargetField): string {
  const labels: Record<MappingTargetField, string> = {
    display_name: "Product name",
    item_code: "Item Code",
    barcode: "Barcode / GTIN",
    brand: "Brand",
    category: "Category",
    pack_size: "Pack size",
    unit: "Unit",
    mrp_paise: "MRP",
    selling_price_paise: "Selling price",
    stock_quantity: "Current stock",
    tax_hints: "Tax hint",
    active_marker: "Active / available marker",
    image_reference: "Image reference"
  };
  return labels[field];
}
