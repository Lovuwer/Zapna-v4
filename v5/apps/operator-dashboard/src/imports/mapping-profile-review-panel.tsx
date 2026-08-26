"use client";

import React, { useState } from "react";
import {
  MAPPING_TARGET_FIELDS,
  type HumanConfirmedMappingProfile,
  type MappingDecision,
  type MappingProfileProposal,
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
  if (props.state.proposal) return <ProposalReview key={props.state.proposal.proposalId} proposal={props.state.proposal} busy={Boolean(props.state.busy)} onConfirm={props.onConfirm} />;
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
  onConfirm(sourceProductIdentity: string, mappings: readonly MappingDecision[]): void;
}>) {
  const [identity, setIdentity] = useState(props.proposal.sourceProductIdentity.recommendedSourceHeader ?? "");
  const [decisions, setDecisions] = useState<Readonly<Record<string, MappingTargetField | null | undefined>>>(() => Object.fromEntries(
    props.proposal.mappingRows.map((row) => [row.sourceHeader, row.suggestedField ?? undefined])
  ));
  const complete = identity.length > 0 && props.proposal.mappingRows.every((row) => decisions[row.sourceHeader] !== undefined);

  function setDecision(sourceHeader: string, value: string) {
    setDecisions((current) => ({
      ...current,
      [sourceHeader]: value === "__ignore__" ? null : value === "" ? undefined : value as MappingTargetField
    }));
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
    <p className="muted-copy">Check each source column using the examples below. Change anything that is wrong, or explicitly ignore a column Zapna does not need.</p>
    <div className="table-wrap"><table>
      <caption className="sr-only">Inventory column mapping review</caption>
      <thead><tr><th scope="col">Source column</th><th scope="col">Examples</th><th scope="col">Use as</th><th scope="col">Why</th></tr></thead>
      <tbody>{props.proposal.mappingRows.map((row) => <tr key={row.sourceHeader}>
        <th scope="row">{row.sourceHeader}</th>
        <td>{row.examples.length ? row.examples.join(", ") : "No populated examples"}</td>
        <td><select aria-label={`${row.sourceHeader} meaning`} value={decisionValue(decisions[row.sourceHeader])} onChange={(event) => setDecision(row.sourceHeader, event.target.value)}>
          <option value="">Choose meaning</option>
          {MAPPING_TARGET_FIELDS.map((field) => <option key={field} value={field}>{fieldLabel(field)}</option>)}
          {row.canIgnore ? <option value="__ignore__">Ignore this column</option> : null}
        </select></td>
        <td>{row.explanation}{row.needsReview && row.providerSuggestedField ? ` AI review suggests ${fieldLabel(row.providerSuggestedField)}; confirm or change it.` : ""}</td>
      </tr>)}</tbody>
    </table></div>

    <fieldset>
      <legend>Which column uniquely identifies a product in your software?</legend>
      <p>{props.proposal.sourceProductIdentity.explanation}</p>
      <p>{props.proposal.sourceProductIdentity.example}</p>
      <p><strong>{props.proposal.sourceProductIdentity.recommendation}</strong></p>
      <label>Source Product Identity <select aria-label="Source Product Identity" value={identity} onChange={(event) => setIdentity(event.target.value)}>
        <option value="">Choose a stable product identifier</option>
        {props.proposal.mappingRows.map((row) => <option key={row.sourceHeader} value={row.sourceHeader}>{row.sourceHeader}{row.sourceHeader === props.proposal.sourceProductIdentity.recommendedSourceHeader ? " — recommended" : ""}</option>)}
      </select></label>
    </fieldset>

    <div className="action-row"><button type="button" className="action-button" disabled={!complete || props.busy} onClick={confirm}>{props.busy ? "Saving mapping…" : "Confirm mapping"}</button></div>
  </section>;
}

function SavedProfile({ profile }: { profile: HumanConfirmedMappingProfile }) {
  return <section aria-labelledby="mapping-saved-title">
    <p className="section-label">Mapping saved</p>
    <h3 id="mapping-saved-title">This export shape is confirmed</h3>
    <p className="muted-copy">Zapna saved mapping profile version {profile.profileVersion}. Source Product Identity is {profile.sourceProductIdentity.sourceHeader}. Later tickets can reuse this confirmed profile; no later import behavior is started here.</p>
  </section>;
}

function decisionValue(value: MappingTargetField | null | undefined): string {
  if (value === null) return "__ignore__";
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
