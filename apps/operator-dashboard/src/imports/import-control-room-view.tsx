"use client";

import React, { useRef, useState, type RefObject } from "react";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type {
  ImportControlRoomIntent,
  SafeImportControlRoomModel
} from "./import-control-room-controller";

export type ImportControlRoomViewProps = Readonly<{
  model: SafeImportControlRoomModel;
  onIntent(intent: ImportControlRoomIntent): void;
}>;

const stages = [
  ["01", "Upload", "upload"],
  ["02", "Scan & stage", "staged"],
  ["03", "Mapping", "mapping"],
  ["04", "Validate", "validation"],
  ["05", "Approve", "approval"],
  ["06", "Apply & publish", "publish"]
] as const;

export function ImportControlRoomView({ model, onIntent }: ImportControlRoomViewProps) {
  const { projection } = model;
  const [importKind, setImportKind] = useState<"stock_sheet" | "fresh_produce_sheet">("fresh_produce_sheet");
  const [transferError, setTransferError] = useState<string | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const activeStage = stageForProjection(projection.kind);
  const canUpload = model.actions.includes("upload");

  async function uploadSelected(file: File) {
    setTransferError(null);
    try {
      onIntent({ type: "upload", file, importKind });
    } catch {
      setTransferError("The file could not be prepared for secure transfer.");
    } finally {
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  return <div className="imports-page">
    <header className="page-header">
      <div><div className="eyebrow">Operator / Imports</div><h1>Import control room</h1><p>Move a supplier sheet through scan, mapping, validation, approval, and publication with the server as the source of truth.</p></div>
      <div className="header-meta"><div>OUTLET <strong>{model.outletLabel}</strong></div><div>SESSION <strong>verified</strong></div><div>VERSION <strong className="mono">{projection.serverVersion}</strong></div></div>
    </header>
    <div className="control-room">
      <aside className="rail" aria-label="Import stages"><div className="rail-heading"><h2>Run stages</h2><span className="mono">{activeStage}/06</span></div><ol className="stage-list" aria-label="Import run progress" tabIndex={0}>{stages.map(([index, label, key]) => <li key={key} data-active={key === activeStage}><span className="stage-index">{index}</span><span>{label}</span><span className="stage-state">{key === activeStage ? "current" : "—"}</span></li>)}</ol></aside>
      <section className="workspace" aria-labelledby="workspace-title"><div className="workspace-top"><div><div className="eyebrow">Backend-owned state</div><h2 id="workspace-title">{projectionTitle(projection)}</h2></div><span className="row-tag" data-tone={toneForProjection(projection)}>{projection.kind.replaceAll("_", " ")}</span></div><div className="workspace-body"><ProjectionBanner projection={projection} protectedHandoff={model.protectedHandoff} onRetry={model.actions.includes("refresh") ? () => onIntent({ type: "refresh" }) : undefined} />{projection.kind === "empty" ? <EmptyImportWorkspace canUpload={canUpload} importKind={importKind} setImportKind={setImportKind} fileRef={fileRef} uploading={model.busy} uploadSelected={uploadSelected} transferError={transferError} /> : <ProjectionDetails projection={projection} model={model} onIntent={onIntent} />}</div></section>
      <aside className="audit-rail" aria-label="Provenance and audit"><div className="rail-heading"><h2>Evidence</h2><span className="mono">safe view</span></div><dl className="evidence-list"><div><dt>Import run</dt><dd>{"importRunId" in projection && projection.importRunId ? shortId(projection.importRunId) : "not started"}</dd></div>{"previewHash" in projection && projection.previewHash ? <div><dt>Preview hash</dt><dd>{shortId(projection.previewHash)}</dd></div> : null}{"approvedDecisionSetHash" in projection && projection.approvedDecisionSetHash ? <div><dt>Decision set</dt><dd>{shortId(projection.approvedDecisionSetHash)}</dd></div> : null}<div><dt>Authority</dt><dd>V2-004 / V2-026 / V2-025</dd></div><div><dt>Raw source</dt><dd>never rendered</dd></div><div><dt>Provider material</dt><dd>metadata only</dd></div></dl></aside>
    </div>
  </div>;
}

function ProjectionBanner({ projection, protectedHandoff, onRetry }: { projection: ImportControlRoomProjection; protectedHandoff?: { action: string; title: string }; onRetry?: () => void }) {
  if (protectedHandoff) return <div className="state-banner" data-tone="warning" role="status"><div><strong>Protected action handoff</strong><span>{protectedHandoff.title}</span></div></div>;
  if (projection.kind === "retryable_failure" || projection.kind === "quarantined") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>{projection.problem.title}</strong><span>{projection.problem.retryable ? "The server marked this request retryable." : "No state was changed."}</span></div>{projection.problem.retryable && onRetry ? <button type="button" onClick={onRetry}>Retry</button> : null}</div>;
  if (projection.kind === "validation_blocked") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Validation blocked publication</strong><span>{projection.blockingIssueCount} blocking issue{projection.blockingIssueCount === 1 ? "" : "s"} need a server-confirmed correction.</span></div><button type="button" disabled>Review rows</button></div>;
  if (projection.kind === "repair_required") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>Repair required</strong><span>Apply ledger {shortId(projection.applyLedgerId)} remains under backend recovery control.</span></div><button type="button" disabled>Open repair flow</button></div>;
  if (projection.kind === "published") return <div className="state-banner" data-tone="success" role="status"><div><strong>Published confirmation received</strong><span>{projection.publishedListingCount} listings and {projection.stockConfirmationCount} stock observations are confirmed by V2-024.</span></div></div>;
  if (projection.kind === "applying") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Applying approved import</strong><span>The server is completing the atomic catalog and stock transaction. Refreshing is safe.</span></div></div>;
  return <div className="state-banner" role="status"><div><strong>{projection.kind === "empty" ? "Ready for a new import" : projectionTitle(projection)}</strong><span>{projectionMessage(projection)}</span></div></div>;
}

function EmptyImportWorkspace(props: { canUpload: boolean; importKind: "stock_sheet" | "fresh_produce_sheet"; setImportKind: (value: "stock_sheet" | "fresh_produce_sheet") => void; fileRef: RefObject<HTMLInputElement | null>; uploading: boolean; uploadSelected: (file: File) => Promise<void>; transferError: string | null }) {
  return <div className="empty-workspace"><div><div className="eyebrow">No active import run</div><h3>Start with a supplier sheet</h3><p>Choose the server-recognized import kind, then upload a CSV or XLSX. Scan and parse state will appear here after the API confirms each transition.</p><div className="upload-controls"><label><span>Choose file</span><input ref={props.fileRef} type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" disabled={!props.canUpload || props.uploading} onChange={(event) => { const file = event.target.files?.[0]; if (file) void props.uploadSelected(file); }} /></label><label><span><input type="radio" name="import-kind" checked={props.importKind === "fresh_produce_sheet"} onChange={() => props.setImportKind("fresh_produce_sheet")} /> Fresh produce</span></label><label><span><input type="radio" name="import-kind" checked={props.importKind === "stock_sheet"} onChange={() => props.setImportKind("stock_sheet")} /> Ordinary stock</span></label></div>{props.uploading ? <p className="eyebrow" aria-live="polite">Preparing secure transfer…</p> : null}{props.transferError ? <p className="error-note" role="alert">{props.transferError}</p> : null}</div></div>;
}

function ProjectionDetails({ projection, model, onIntent }: { projection: ImportControlRoomProjection; model: SafeImportControlRoomModel; onIntent(intent: ImportControlRoomIntent): void }) {
  if (projection.kind === "uploaded") return <section aria-labelledby="upload-ready-title"><p className="section-label">Upload ready</p><h3 id="upload-ready-title">Security scan completed</h3><p className="muted-copy">V2-029 marked this upload ready. Start parsing to create the server-owned staging run.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "scanning") return <section aria-labelledby="scan-title"><p className="section-label">Scan & parse</p><h3 id="scan-title">Security scan in progress</h3><p className="muted-copy">The browser never decides scan success. This view will update when V2-029 publishes the next upload projection.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "staged") return <section aria-labelledby="staged-title"><p className="section-label">Parse result</p><h3 id="staged-title">{projection.rowCount} rows staged for review</h3><p className="muted-copy">Import kind and row safety came from V2-033. The persisted parse version is {projection.parseRunVersion ?? "unavailable"}.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "mapping") return <section aria-labelledby="mapping-title"><p className="section-label">Mapping suggestions</p><h3 id="mapping-title">{projection.reviewedCount} reviewed / {projection.suggestionCount} suggestions</h3><p className="muted-copy">Deterministic suggestions lead. Optional provider metadata is advisory and has no publish authority.</p><MappingSuggestionReview model={model} onIntent={onIntent} />{model.profile ? <p className="muted-copy">Profile {model.profile.state}; profile version {model.profile.profileVersion}; state version {model.profile.stateVersion}.</p> : null}<ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "partial_acceptance") return <section aria-labelledby="partial-title"><p className="section-label">Row decisions</p><h3 id="partial-title">Partial acceptance is ready for review</h3><div className="table-wrap"><table><caption className="sr-only">Import row decision summary</caption><thead><tr><th scope="col">Row</th><th scope="col">Decision</th><th scope="col">Issues</th><th scope="col">Operator action</th></tr></thead><tbody>{(model.rows ?? []).map((row) => <tr key={row.rowNumber}><th scope="row" className="mono">{row.rowNumber}</th><td>{row.decision}</td><td>{row.issueCodes.length ? row.issueCodes.join(", ") : "none"}</td><td><button type="button" disabled={!model.actions.includes("record_row_decision")} onClick={() => onIntent({ type: "record_row_decision", rowNumber: row.rowNumber, decision: "accept" })}>Accept</button><button type="button" disabled={!model.actions.includes("record_row_decision")} onClick={() => onIntent({ type: "record_row_decision", rowNumber: row.rowNumber, decision: "reject" })}>Reject</button></td></tr>)}</tbody></table></div><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "awaiting_approval") {
    const applyReady = model.actions.includes("apply_import_run");
    return <section aria-labelledby="approval-title"><p className="section-label">{applyReady ? "Protected apply" : "Protected approval"}</p><h3 id="approval-title">{projection.approvedRowCount} rows are {applyReady ? "approved and ready to apply" : "frozen for approval"}</h3><p className="muted-copy">The next protected mutation requires a V2-026 challenge and a fresh one-use proof bound to this server version and preview hash.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  }
  if (projection.kind === "applying") return <section aria-labelledby="applying-title"><p className="section-label">Apply</p><h3 id="applying-title">Atomic publish is in progress</h3><p className="muted-copy">The server owns the apply ledger and attempt fence. Refreshing is safe.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "repair_required") return <section aria-labelledby="repair-title"><p className="section-label">Recovery</p><h3 id="repair-title">Repair is controlled by the server ledger</h3><p className="muted-copy">No recovery evidence or raw response is rendered.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  return <section className="workspace-grid"><div><p className="section-label">Server projection</p><p className="muted-copy">Every transition remains backend-owned. Refresh or retry reads the latest durable state.</p><ActionButtons model={model} onIntent={onIntent} /></div><div><p className="section-label">Version</p><p className="mono">{projection.serverVersion}</p></div></section>;
}

function MappingSuggestionReview({ model, onIntent }: { model: SafeImportControlRoomModel; onIntent(intent: ImportControlRoomIntent): void }) {
  const [edits, setEdits] = useState<Readonly<Record<number, string>>>({});
  const suggestions = model.suggestions ?? [];
  const canReview = model.actions.includes("review_mapping_suggestion");
  if (suggestions.length === 0) return <p className="muted-copy">No operator decisions are required for this mapping run.</p>;
  return <div className="table-wrap"><table aria-label="Mapping suggestion review"><thead><tr><th scope="col">Suggestion</th><th scope="col">Type</th><th scope="col">Target</th><th scope="col">Confidence</th><th scope="col">Reason</th><th scope="col">Provider</th><th scope="col">Status</th><th scope="col">Decision</th></tr></thead><tbody>{suggestions.map((suggestion, index) => {
    const editableValue = edits[suggestion.ordinal] ?? "";
    const pending = suggestion.status === "suggested";
    return <tr key={suggestion.ordinal}><th scope="row" className="mono">{suggestion.ordinal}</th><td>{suggestion.suggestionType.replaceAll("_", " ")}</td><td>{suggestion.targetField?.replaceAll("_", " ") ?? "none"}</td><td>{suggestion.confidence}%</td><td className="mono">{suggestion.reasonCode}</td><td>{suggestion.provider ?? "none"}</td><td>{suggestion.status}</td><td>{pending ? <div className="action-row"><button type="button" disabled={!canReview} aria-label={`Accept suggestion ${suggestion.ordinal}`} onClick={() => onIntent({ type: "review_mapping_suggestion", suggestionIndex: index, decision: "accept" })}>Accept</button><button type="button" disabled={!canReview} aria-label={`Reject suggestion ${suggestion.ordinal}`} onClick={() => onIntent({ type: "review_mapping_suggestion", suggestionIndex: index, decision: "reject" })}>Reject</button>{suggestion.editable ? <><label className="sr-only" htmlFor={`mapping-edit-${suggestion.ordinal}`}>Edit suggestion {suggestion.ordinal}</label><input id={`mapping-edit-${suggestion.ordinal}`} aria-label={`Edit suggestion ${suggestion.ordinal}`} value={editableValue} maxLength={512} onChange={(event) => setEdits((current) => ({ ...current, [suggestion.ordinal]: event.target.value }))} /><button type="button" disabled={!canReview || editableValue.trim() === ""} aria-label={`Save edit for suggestion ${suggestion.ordinal}`} onClick={() => onIntent({ type: "review_mapping_suggestion", suggestionIndex: index, decision: "edit", editedValue: editableValue })}>Save edit</button></> : null}</div> : <span className="muted-copy">Recorded</span>}</td></tr>;
  })}</tbody></table></div>;
}

function ActionButtons({ model, onIntent }: { model: SafeImportControlRoomModel; onIntent(intent: ImportControlRoomIntent): void }) {
  return <div className="action-row">
    {model.actions.includes("refresh") ? <button type="button" onClick={() => onIntent({ type: "refresh" })}>Refresh</button> : null}
    {model.actions.includes("start_parse") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "start_parse" })}>Start parsing</button> : null}
    {model.actions.includes("start_mapping") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "start_mapping", providerMode: "provider_if_available" })}>Generate mapping suggestions</button> : null}
    {model.actions.includes("create_mapping_profile") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "create_mapping_profile" })}>Create mapping profile</button> : null}
    {model.actions.includes("activate_mapping_profile") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "activate_mapping_profile" })}>Activate profile</button> : null}
    {model.actions.includes("revoke_mapping_profile") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "revoke_mapping_profile" })}>Revoke profile</button> : null}
    {model.actions.includes("create_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "create_import_run", stockMutationMode: "apply_stock" })}>Create import run</button> : null}
    {model.actions.includes("validate_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "validate_import_run" })}>Validate import</button> : null}
    {model.actions.includes("approve_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "approve_import_run" })}>Approve import</button> : null}
    {model.actions.includes("apply_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "apply_import_run" })}>Apply import</button> : null}
    {model.actions.includes("repair_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "repair_import_run", command: "retry_apply" })}>Retry apply</button> : null}
  </div>;
}

function stageForProjection(kind: ImportControlRoomProjection["kind"]): string {
  if (kind === "uploaded") return "staged";
  if (kind === "scanning") return "staged";
  if (kind === "staged") return "staged";
  if (kind === "mapping") return "mapping";
  if (kind === "validation_blocked" || kind === "partial_acceptance") return "validation";
  if (kind === "awaiting_approval") return "approval";
  if (kind === "applying" || kind === "repair_required" || kind === "published") return "publish";
  return "upload";
}

function projectionTitle(projection: ImportControlRoomProjection): string {
  const titles: Record<ImportControlRoomProjection["kind"], string> = { loading: "Confirming protected state", empty: "No active import", retryable_failure: "Import state needs attention", quarantined: "Import state is quarantined", uploaded: "Ready to parse", scanning: "Checking the uploaded file", staged: "Rows are staged", mapping: "Review mapping suggestions", validation_blocked: "Validation needs correction", partial_acceptance: "Review accepted and held rows", awaiting_approval: "Awaiting protected approval", applying: "Applying import", repair_required: "Repair required", published: "Catalog and stock published" };
  return titles[projection.kind];
}

function projectionMessage(projection: ImportControlRoomProjection): string {
  if (projection.kind === "loading") return "Reading the current backend projection.";
  if (projection.kind === "uploaded") return "The backend marked the upload safe and ready for parsing.";
  if (projection.kind === "staged") return `${projection.rowCount} rows are staged.`;
  if (projection.kind === "mapping") return "Suggestions are advisory until an operator decision is recorded.";
  return "No local state has been inferred.";
}

function toneForProjection(projection: ImportControlRoomProjection): "warning" | "failure" | "success" | "info" {
  if (projection.kind === "repair_required" || projection.kind === "retryable_failure" || projection.kind === "quarantined" || projection.kind === "validation_blocked") return "failure";
  if (projection.kind === "applying" || projection.kind === "awaiting_approval" || projection.kind === "partial_acceptance") return "warning";
  if (projection.kind === "published") return "success";
  return "info";
}

function shortId(value: string): string { return value.length > 18 ? `${value.slice(0, 8)}…${value.slice(-6)}` : value; }
