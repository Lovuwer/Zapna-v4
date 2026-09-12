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
  busy?: boolean;
  problem?: Readonly<{ code: string; title: string; retryable: boolean }>;
}>;

export function MappingProfileReviewPanel(props: Readonly<{
  enabled: boolean;
  state: MappingProfileReviewViewState;
  onReview(aiSampleDisclosureAcknowledged: boolean): void;
  onConfirm(sourceProductIdentity: string, mappings: readonly MappingDecision[]): void;
}>) {
  if (props.state.confirmed) return <SavedProfile profile={props.state.confirmed} />;
  if (props.state.proposal) return <ProposalReview key={props.state.proposal.proposalId} proposal={props.state.proposal} busy={Boolean(props.state.busy)} problem={props.state.problem} onConfirm={props.onConfirm} />;
  return <Disclosure enabled={props.enabled} busy={Boolean(props.state.busy)} problem={props.state.problem} onReview={props.onReview} />;
}

function Disclosure(props: Readonly<{
  enabled: boolean;
  busy: boolean;
  problem?: Readonly<{ title: string; retryable: boolean }>;
  onReview(aiSampleDisclosureAcknowledged: boolean): void;
}>) {
  const [acknowledged, setAcknowledged] = useState(false);
  return <section aria-labelledby="ai-sample-disclosure-title">
    <p className="section-label">AI-assisted review</p>
    <h4 id="ai-sample-disclosure-title">Review the sample-data disclosure</h4>
    <p className="muted-copy">Only the selected sheet headers and a small sample of rows are sent to the AI provider to independently review Zapna&apos;s deterministic mapping proposal. Store, outlet, account, and unrelated workbook data are not included.</p>
    <label><input type="checkbox" checked={acknowledged} onChange={(event) => setAcknowledged(event.target.checked)} /> I understand what sample data will be sent</label>
    {props.problem ? <p className="error-note" role="alert">{props.problem.title}{props.problem.retryable ? " You can try the review again." : ""}</p> : null}
    <div className="action-row"><button type="button" className="action-button" disabled={!props.enabled || !acknowledged || props.busy} onClick={() => props.onReview(true)}>{props.busy ? "Reviewing mapping…" : "Review mapping with AI"}</button></div>
  </section>;
}

function ProposalReview(props: Readonly<{
  proposal: MappingProfileProposal;
  busy: boolean;
  problem?: Readonly<{ title: string; retryable: boolean }>;
  onConfirm(sourceProductIdentity: string, mappings: readonly MappingDecision[]): void;
}>) {
  const [identity, setIdentity] = useState(props.proposal.sourceProductIdentity.recommendedSourceHeader ?? "");
  const [showAllColumns, setShowAllColumns] = useState(false);
  const [decisions, setDecisions] = useState<Readonly<Record<string, MappingTargetField | null | undefined>>>(() => Object.fromEntries(
    props.proposal.mappingRows.map((row) => [row.sourceHeader, row.suggestedField ?? undefined])
  ));
  const complete = identity.length > 0 && props.proposal.mappingRows.every((row) => decisions[row.sourceHeader] !== undefined);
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

  function selectIdentity(sourceHeader: string) {
    setIdentity(sourceHeader);
    if (sourceHeader) {
      setDecisions((current) => current[sourceHeader] === undefined
        ? { ...current, [sourceHeader]: null }
        : current);
    }
  }

  function confirm() {
    if (!complete) return;
    props.onConfirm(identity, props.proposal.mappingRows.map((row) => ({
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
        <td><AnimatedSelect ariaLabel={`${row.sourceHeader} meaning`} disabled={props.busy} value={decisionValue(decisions[row.sourceHeader], row.sourceHeader === identity)} onValueChange={(value) => setDecision(row.sourceHeader, value)} options={[
          { value: "", label: "Choose meaning" },
          ...MAPPING_TARGET_FIELDS.map((field) => ({ value: field, label: fieldLabel(field) })),
          ...(row.sourceHeader === identity ? [{ value: "__identity_only__", label: "Product identifier only" }] : []),
          ...(row.canIgnore && row.sourceHeader !== identity ? [{ value: "__ignore__", label: "Ignore this column" }] : []),
        ]} /></td>
        <td>{humanReason(row)}</td>
      </tr>)}</tbody>
    </table></div> : null}
    {safeRows.length > 0 ? <button type="button" className="secondary-button mapping-inspect-all" aria-expanded={showAllColumns} onClick={() => setShowAllColumns((current) => !current)}>{showAllColumns ? "Show only columns needing attention" : "Review all columns"}</button> : null}

    <fieldset>
      <legend>Which column uniquely identifies a product in your software?</legend>
      <p>{props.proposal.sourceProductIdentity.explanation}</p>
      <p>{props.proposal.sourceProductIdentity.example}</p>
      <p><strong>{props.proposal.sourceProductIdentity.recommendation}</strong></p>
      <div className="catalog-field">Source Product Identity <AnimatedSelect ariaLabel="Source Product Identity" disabled={props.busy} value={identity} onValueChange={selectIdentity} options={[
        { value: "", label: "Choose a stable product identifier" },
        ...props.proposal.mappingRows.map((row) => ({ value: row.sourceHeader, label: `${row.sourceHeader}${row.sourceHeader === props.proposal.sourceProductIdentity.recommendedSourceHeader ? " — recommended" : ""}` })),
      ]} /></div>
    </fieldset>

    {props.problem ? <p className="error-note" role="alert">{props.problem.title}{props.problem.retryable ? " You can try saving again." : ""}</p> : null}
    <div className="action-row"><button type="button" className="action-button" disabled={!complete || props.busy} onClick={confirm}>{props.busy ? "Saving mapping…" : "Confirm mapping"}</button></div>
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
