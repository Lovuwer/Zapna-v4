"use client";

import React, { useEffect, useMemo, useState } from "react";
import type { OperatorDashboardApiClient, OperatorScope } from "../api-client";
import type { ImportControlRoomIntent, SafeImportControlRoomModel } from "./import-control-room-controller";
import { ImportControlRoomView } from "./import-control-room-view";

const TARGET_OPTIONS = [
  ["display_name", "Product name"],
  ["item_code", "Item Code"],
  ["barcode", "Barcode / GTIN"],
  ["brand", "Brand"],
  ["category", "Category"],
  ["pack_size", "Pack size"],
  ["unit", "Unit"],
  ["mrp_paise", "MRP"],
  ["selling_price_paise", "Selling price"],
  ["stock_quantity", "Stock quantity"],
  ["tax_hints", "Tax hint"],
  ["active_marker", "Active marker"],
  ["image_reference", "Image reference"]
] as const;

type TargetField = typeof TARGET_OPTIONS[number][0];
type ReviewStatus = "suggested" | "accepted" | "edited" | "rejected" | "expired";

export type SafeMappingReviewSuggestion = Readonly<{
  index: number;
  sourceColumn: string;
  targetField: TargetField;
  targetLabel: string;
  examples: readonly string[];
  status: ReviewStatus;
  provider: "none" | "fake" | "gemini";
  needsClarification: boolean;
}>;

type PrivateReviewSuggestion = SafeMappingReviewSuggestion & Readonly<{
  suggestionId: string;
}>;

type MappingReviewState = Readonly<{
  stateVersion: number;
  suggestions: readonly PrivateReviewSuggestion[];
}>;

export function MappingProfileWorkflow({
  model,
  onIntent,
  api,
  scope
}: Readonly<{
  model: SafeImportControlRoomModel;
  onIntent(intent: ImportControlRoomIntent): void;
  api: OperatorDashboardApiClient;
  scope: OperatorScope;
}>) {
  const mappingRunId = model.mappingRunId;
  const parseRunId = model.parseRunId;
  const [review, setReview] = useState<MappingReviewState | null>(null);
  const [reviewError, setReviewError] = useState<string | null>(null);
  const [busyIndex, setBusyIndex] = useState<number | null>(null);
  const [profileConfirmed, setProfileConfirmed] = useState(false);

  useEffect(() => {
    setProfileConfirmed(false);
    if (!mappingRunId || !parseRunId || model.projection.kind !== "mapping") {
      setReview(null);
      setReviewError(null);
      return;
    }
    const lifecycle = new AbortController();
    void loadReview(api, scope, mappingRunId, parseRunId, lifecycle.signal)
      .then((value) => { if (!lifecycle.signal.aborted) { setReview(value); setReviewError(null); } })
      .catch(() => { if (!lifecycle.signal.aborted) { setReview(null); setReviewError("Mapping review could not be loaded safely. Refresh before making a decision."); } });
    return () => lifecycle.abort();
  }, [api, mappingRunId, model.projection.kind, parseRunId, scope.outletId, scope.storeId]);

  const filteredModel = useMemo(() => ({
    ...model,
    actions: model.actions.filter((action) => action !== "start_mapping" && action !== "create_mapping_profile")
  }), [model]);

  async function decide(index: number, decision: "accept" | "reject" | "edit", editedValue?: TargetField) {
    if (!mappingRunId || !review || busyIndex !== null) return;
    const suggestion = review.suggestions[index];
    if (!suggestion) return;
    setBusyIndex(index);
    try {
      const result = await api.reviewMappingSuggestion({
        suggestionId: suggestion.suggestionId,
        expectedVersion: review.stateVersion,
        scope,
        idempotencyKey: crypto.randomUUID(),
        ...(decision === "edit" && editedValue ? { decision, editedValue } : { decision }),
      });
      if (!result.ok) throw new Error(result.error.code);
      const next = await loadReview(api, scope, mappingRunId, parseRunId!, undefined);
      setReview(next);
      setReviewError(null);
      setProfileConfirmed(false);
    } catch {
      setReviewError("That mapping decision was not saved. Refresh and review it again.");
    } finally {
      setBusyIndex(null);
    }
  }

  const allReviewed = review !== null && review.suggestions.length > 0 && review.suggestions.every((item) => item.status !== "suggested" && item.status !== "expired" && !item.needsClarification);

  return <>
    <ImportControlRoomView model={filteredModel} onIntent={onIntent} />
    {model.projection.kind === "staged" && model.actions.includes("start_mapping") ? <MappingDisclosureAction onStart={() => onIntent({ type: "start_mapping", providerMode: "provider_if_available" })} /> : null}
    {model.projection.kind === "mapping" ? <MappingProfileReviewPanel
      suggestions={review?.suggestions ?? []}
      loading={!review && !reviewError}
      error={reviewError}
      busyIndex={busyIndex}
      profileConfirmed={profileConfirmed}
      canSave={allReviewed && model.actions.includes("create_mapping_profile")}
      onConfirm={(index) => void decide(index, "accept")}
      onIgnore={(index) => void decide(index, "reject")}
      onEdit={(index, targetField) => void decide(index, "edit", targetField)}
      onProfileConfirmation={setProfileConfirmed}
      onSave={() => {
        if (allReviewed && profileConfirmed) onIntent({ type: "create_mapping_profile" });
      }}
    /> : null}
  </>;
}

export function MappingDisclosureAction({ onStart }: Readonly<{ onStart(): void }>) {
  return <section className="mapping-review-panel" aria-labelledby="mapping-ai-title">
    <p className="section-label">Mapping review</p>
    <h2 id="mapping-ai-title">Review a new export shape</h2>
    <p>Zapna first builds a deterministic proposal from column headers, representative values, population/uniqueness evidence, and value shapes.</p>
    <div className="state-banner" data-tone="warning" role="note">
      <div><strong>AI sample-data disclosure</strong><span>Gemini will receive only a bounded sample of the selected inventory table: source headers, representative rows, per-column statistics, the deterministic proposal, and Zapna&apos;s allowed mapping fields. Gemini can review suggestions but cannot publish catalog or stock data.</span></div>
    </div>
    <button type="button" className="action-button" onClick={onStart}>Review mapping with Gemini</button>
  </section>;
}

export function MappingProfileReviewPanel(props: Readonly<{
  suggestions: readonly SafeMappingReviewSuggestion[];
  loading: boolean;
  error: string | null;
  busyIndex: number | null;
  profileConfirmed: boolean;
  canSave: boolean;
  onConfirm(index: number): void;
  onIgnore(index: number): void;
  onEdit(index: number, targetField: TargetField): void;
  onProfileConfirmation(value: boolean): void;
  onSave(): void;
}>) {
  return <section className="mapping-review-panel" aria-labelledby="mapping-review-title">
    <p className="section-label">Human confirmation</p>
    <h2 id="mapping-review-title">Confirm the reusable mapping</h2>
    <div className="identity-choice">
      <h3>Which column uniquely identifies a product in your software?</h3>
      <p>Zapna uses this to recognize the same product the next time you upload inventory.</p>
      <p>Example: if Coca-Cola has item code <code>100482</code> every time your software exports it, choose Item Code.</p>
      <p><strong>Item Code — recommended</strong>. Keep Barcode / GTIN as a separate source fact.</p>
    </div>
    {props.loading ? <p aria-live="polite">Loading mapping evidence…</p> : null}
    {props.error ? <p role="alert">{props.error}</p> : null}
    {props.suggestions.length ? <div className="table-wrap"><table>
      <caption>Proposed source-column mappings</caption>
      <thead><tr><th scope="col">Source column</th><th scope="col">Examples</th><th scope="col">Use as</th><th scope="col">Review</th></tr></thead>
      <tbody>{props.suggestions.map((suggestion) => <MappingSuggestionRow key={suggestion.index} suggestion={suggestion} busy={props.busyIndex === suggestion.index} onConfirm={props.onConfirm} onIgnore={props.onIgnore} onEdit={props.onEdit} />)}</tbody>
    </table></div> : null}
    <label className="confirmation-row"><input type="checkbox" checked={props.profileConfirmed} disabled={!props.canSave} onChange={(event) => props.onProfileConfirmation(event.target.checked)} /> I confirm this mapping should be reused for matching future exports.</label>
    <button type="button" className="action-button" disabled={!props.canSave || !props.profileConfirmed} onClick={props.onSave}>Save confirmed mapping</button>
  </section>;
}

function MappingSuggestionRow({ suggestion, busy, onConfirm, onIgnore, onEdit }: Readonly<{
  suggestion: SafeMappingReviewSuggestion;
  busy: boolean;
  onConfirm(index: number): void;
  onIgnore(index: number): void;
  onEdit(index: number, targetField: TargetField): void;
}>) {
  const [target, setTarget] = useState<TargetField>(suggestion.targetField);
  const needsChoice = suggestion.needsClarification;
  return <tr>
    <th scope="row">{suggestion.sourceColumn}{needsChoice ? <span> — needs your choice</span> : null}</th>
    <td>{suggestion.examples.length ? suggestion.examples.join(" · ") : "No sample value"}</td>
    <td><label><span className="sr-only">Mapping for {suggestion.sourceColumn}</span><select value={target} disabled={busy || suggestion.status !== "suggested"} onChange={(event) => setTarget(event.target.value as TargetField)}>{TARGET_OPTIONS.map(([value, label]) => <option key={value} value={value}>{label}</option>)}</select></label>{suggestion.targetField === "item_code" ? <div>Item Code — recommended</div> : null}{suggestion.targetField === "barcode" ? <div>Barcode / GTIN</div> : null}</td>
    <td>{suggestion.status === "suggested" ? <>
      <button type="button" disabled={busy || needsChoice && target === suggestion.targetField} onClick={() => target === suggestion.targetField ? onConfirm(suggestion.index) : onEdit(suggestion.index, target)}>{target === suggestion.targetField ? "Confirm" : "Save edit"}</button>
      <button type="button" disabled={busy} onClick={() => onIgnore(suggestion.index)}>Ignore</button>
    </> : <span>{humanStatus(suggestion.status)}</span>}</td>
  </tr>;
}

async function loadReview(api: OperatorDashboardApiClient, scope: OperatorScope, mappingRunId: string, parseRunId: string, signal?: AbortSignal): Promise<MappingReviewState> {
  const [run, suggestions, rows] = await Promise.all([
    api.readMappingRun({ mappingRunId, scope, signal }),
    api.listMappingSuggestions({ mappingRunId, scope, pageSize: 100, signal }),
    api.listParseRows({ parseRunId, scope, pageSize: 100, signal })
  ]);
  if (!run.ok || !suggestions.ok || !rows.ok) throw new Error("mapping_review_unavailable");
  if (!Number.isSafeInteger(run.data.state_version) || run.data.state_version < 1) throw new Error("mapping_version_unavailable");
  const safeSuggestions = suggestions.data.suggestions.map((suggestion, index): PrivateReviewSuggestion => {
    const sourceRef = suggestion.source_ref;
    if (!/^column:[1-9][0-9]*$/.test(sourceRef)) throw new Error("unsafe_source_reference");
    const targetField = suggestion.target_field ?? "display_name";
    if (!TARGET_OPTIONS.some(([value]) => value === targetField)) throw new Error("unsupported_target");
    const examples = rows.data.rows
      .map((row) => row.normalized_values[sourceRef])
      .filter((value): value is string => typeof value === "string" && value.trim().length > 0)
      .filter((value, valueIndex, values) => values.indexOf(value) === valueIndex)
      .slice(0, 3);
    return {
      index,
      suggestionId: suggestion.suggestion_id,
      sourceColumn: humanColumn(sourceRef),
      targetField,
      targetLabel: targetLabel(targetField),
      examples,
      status: suggestion.review_state,
      provider: suggestion.provider_key,
      needsClarification: /ambiguous|collision|conflict|clarif/i.test(suggestion.reason_code)
    };
  });
  return { stateVersion: run.data.state_version, suggestions: safeSuggestions };
}

function humanColumn(sourceRef: string): string {
  return `Column ${sourceRef.slice("column:".length)}`;
}

function targetLabel(field: TargetField): string {
  return TARGET_OPTIONS.find(([value]) => value === field)?.[1] ?? field;
}

function humanStatus(status: ReviewStatus): string {
  if (status === "accepted") return "Confirmed";
  if (status === "edited") return "Edited and confirmed";
  if (status === "rejected") return "Ignored";
  return "Needs review";
}
