"use client";

import React, { useRef, useState, type RefObject } from "react";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type { ImportControlRoomPort } from "./import-control-room-port";
import type { OperatorSession } from "../auth/operator-session-bootstrap";

export type ImportControlRoomViewProps = Readonly<{
  projection: ImportControlRoomProjection;
  session?: OperatorSession;
  adapter?: ImportControlRoomPort;
  onRetry?: () => void;
}>;

const stages = [
  ["01", "Upload", "upload"],
  ["02", "Scan & stage", "staged"],
  ["03", "Mapping", "mapping"],
  ["04", "Validate", "validation"],
  ["05", "Approve", "approval"],
  ["06", "Apply & publish", "publish"]
] as const;

export function ImportControlRoomView({ projection, session, adapter, onRetry }: ImportControlRoomViewProps) {
  const [importKind, setImportKind] = useState<"stock_sheet" | "fresh_produce_sheet">("fresh_produce_sheet");
  const [transferError, setTransferError] = useState<string | null>(null);
  const [uploading, setUploading] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);
  const activeStage = stageForProjection(projection.kind);
  const canUpload = Boolean(session && adapter && (projection.kind === "empty" || projection.kind === "retryable_failure"));

  async function uploadSelected(file: File) {
    if (!adapter || !session) return;
    setUploading(true);
    setTransferError(null);
    try {
      const hash = await sha256(file);
      const result = await adapter.createUpload({
        importKind,
        filename: file.name,
        contentType: file.type || "text/csv",
        sizeBytes: file.size,
        contentSha256: hash,
        source: file,
        expectedVersion: 0,
        idempotencyKey: crypto.randomUUID()
      });
      if (!result.ok) setTransferError(result.problem.title);
    } catch {
      setTransferError("The file could not be prepared for secure transfer.");
    } finally {
      setUploading(false);
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  return <div className="imports-page">
    <header className="page-header">
      <div><div className="eyebrow">Operator / Imports</div><h1>Import control room</h1><p>Move a supplier sheet through scan, mapping, validation, approval, and publication with the server as the source of truth.</p></div>
      <div className="header-meta"><div>OUTLET <strong>pilot / current</strong></div><div>SESSION <strong>{session ? "verified" : "unavailable"}</strong></div><div>VERSION <strong className="mono">{projection.serverVersion}</strong></div></div>
    </header>
    <div className="control-room">
      <aside className="rail" aria-label="Import stages"><div className="rail-heading"><h2>Run stages</h2><span className="mono">{activeStage}/06</span></div><ol className="stage-list">{stages.map(([index, label, key]) => <li key={key} data-active={key === activeStage}><span className="stage-index">{index}</span><span>{label}</span><span className="stage-state">{key === activeStage ? "current" : "—"}</span></li>)}</ol></aside>
      <section className="workspace" aria-labelledby="workspace-title"><div className="workspace-top"><div><div className="eyebrow">Backend-owned state</div><h2 id="workspace-title">{projectionTitle(projection)}</h2></div><span className="row-tag" data-tone={toneForProjection(projection)}>{projection.kind.replaceAll("_", " ")}</span></div><div className="workspace-body"><ProjectionBanner projection={projection} onRetry={onRetry} />{projection.kind === "empty" ? <EmptyImportWorkspace canUpload={canUpload} importKind={importKind} setImportKind={setImportKind} fileRef={fileRef} uploading={uploading} uploadSelected={uploadSelected} transferError={transferError} /> : <ProjectionDetails projection={projection} />}</div></section>
      <aside className="audit-rail" aria-label="Provenance and audit"><div className="rail-heading"><h2>Evidence</h2><span className="mono">safe view</span></div><dl className="evidence-list"><div><dt>Import run</dt><dd>{"importRunId" in projection ? shortId(projection.importRunId) : "not started"}</dd></div>{"previewHash" in projection && projection.previewHash ? <div><dt>Preview hash</dt><dd>{shortId(projection.previewHash)}</dd></div> : null}{"approvedDecisionSetHash" in projection && projection.approvedDecisionSetHash ? <div><dt>Decision set</dt><dd>{shortId(projection.approvedDecisionSetHash)}</dd></div> : null}<div><dt>Authority</dt><dd>V2-004 / V2-026 / V2-025</dd></div><div><dt>Raw source</dt><dd>never rendered</dd></div><div><dt>Provider material</dt><dd>metadata only</dd></div></dl></aside>
    </div>
  </div>;
}

function ProjectionBanner({ projection, onRetry }: { projection: ImportControlRoomProjection; onRetry?: () => void }) {
  if (projection.kind === "retryable_failure") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>{projection.problem.title}</strong><span>{projection.problem.retryable ? "The server marked this request retryable." : "No state was changed."}</span></div>{projection.problem.retryable && onRetry ? <button type="button" onClick={onRetry}>Retry</button> : null}</div>;
  if (projection.kind === "validation_blocked") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Validation blocked publication</strong><span>{projection.blockingIssueCount} blocking issue{projection.blockingIssueCount === 1 ? "" : "s"} need a server-confirmed correction.</span></div><button type="button" disabled>Review rows</button></div>;
  if (projection.kind === "repair_required") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>Repair required</strong><span>Apply ledger {shortId(projection.applyLedgerId)} remains under backend recovery control.</span></div><button type="button" disabled>Open repair flow</button></div>;
  if (projection.kind === "published") return <div className="state-banner" data-tone="success" role="status"><div><strong>Published confirmation received</strong><span>{projection.publishedListingCount} listings and {projection.stockConfirmationCount} stock observations are confirmed by V2-024.</span></div></div>;
  if (projection.kind === "applying") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Applying approved import</strong><span>The server is completing the atomic catalog and stock transaction. Refreshing is safe.</span></div></div>;
  return <div className="state-banner" role="status"><div><strong>{projection.kind === "empty" ? "Ready for a new import" : projectionTitle(projection)}</strong><span>{projectionMessage(projection)}</span></div></div>;
}

function EmptyImportWorkspace(props: { canUpload: boolean; importKind: "stock_sheet" | "fresh_produce_sheet"; setImportKind: (value: "stock_sheet" | "fresh_produce_sheet") => void; fileRef: RefObject<HTMLInputElement | null>; uploading: boolean; uploadSelected: (file: File) => Promise<void>; transferError: string | null }) {
  return <div className="empty-workspace"><div><div className="eyebrow">No active import run</div><h3>Start with a supplier sheet</h3><p>Choose the server-recognized import kind, then upload a CSV or XLSX. Scan and parse state will appear here after the API confirms each transition.</p><div className="upload-controls"><label><span>Choose file</span><input ref={props.fileRef} type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" disabled={!props.canUpload || props.uploading} onChange={(event) => { const file = event.target.files?.[0]; if (file) void props.uploadSelected(file); }} /></label><label><span><input type="radio" name="import-kind" checked={props.importKind === "fresh_produce_sheet"} onChange={() => props.setImportKind("fresh_produce_sheet")} /> Fresh produce</span></label><label><span><input type="radio" name="import-kind" checked={props.importKind === "stock_sheet"} onChange={() => props.setImportKind("stock_sheet")} /> Ordinary stock</span></label></div>{props.uploading ? <p className="eyebrow" aria-live="polite">Preparing secure transfer…</p> : null}{props.transferError ? <p className="error-note" role="alert">{props.transferError}</p> : null}</div></div>;
}

function ProjectionDetails({ projection }: { projection: ImportControlRoomProjection }) {
  if (projection.kind === "scanning") return <section aria-labelledby="scan-title"><p className="section-label">Scan & parse</p><h3 id="scan-title">Security scan in progress</h3><p className="muted-copy">The browser never decides scan success. This view will update when V2-029 publishes the next upload projection.</p></section>;
  if (projection.kind === "staged") return <section aria-labelledby="staged-title"><p className="section-label">Parse result</p><h3 id="staged-title">{projection.rowCount} rows staged for review</h3><p className="muted-copy">Import kind and row safety came from V2-033. Start mapping only after the staging read is current.</p></section>;
  if (projection.kind === "mapping") return <section aria-labelledby="mapping-title"><p className="section-label">Mapping suggestions</p><h3 id="mapping-title">{projection.reviewedCount} reviewed / {projection.suggestionCount} suggestions</h3><p className="muted-copy">Deterministic suggestions lead. Optional provider metadata is advisory and has no publish authority.</p></section>;
  if (projection.kind === "partial_acceptance") return <section aria-labelledby="partial-title"><p className="section-label">Row decisions</p><h3 id="partial-title">Partial acceptance is ready for review</h3><div className="table-wrap"><table><caption className="sr-only">Import row decision summary</caption><thead><tr><th scope="col">Decision</th><th scope="col">Rows</th><th scope="col">Operator action</th></tr></thead><tbody><tr><td><span className="row-tag" data-tone="success">accepted</span></td><td>{projection.acceptedCount}</td><td>Included in preview</td></tr><tr><td><span className="row-tag" data-tone="failure">rejected</span></td><td>{projection.rejectedCount}</td><td>Excluded from apply</td></tr><tr><td><span className="row-tag" data-tone="warning">held</span></td><td>{projection.heldCount}</td><td>Requires correction</td></tr></tbody></table></div></section>;
  if (projection.kind === "awaiting_approval") return <section aria-labelledby="approval-title"><p className="section-label">Protected approval</p><h3 id="approval-title">{projection.approvedRowCount} rows are frozen for approval</h3><p className="muted-copy">Approval requires the V2-026 challenge and a fresh one-use proof bound to this server version and preview hash.</p><button type="button" className="action-button" disabled>Request protected approval</button></section>;
  return <section className="workspace-grid"><div><p className="section-label">Server projection</p><p className="muted-copy">Every transition remains backend-owned. Refresh or retry reads the latest durable state.</p></div><aside><p className="section-label">Version</p><p className="mono">{projection.serverVersion}</p></aside></section>;
}

function stageForProjection(kind: ImportControlRoomProjection["kind"]): string {
  if (kind === "scanning") return "staged";
  if (kind === "staged") return "staged";
  if (kind === "mapping") return "mapping";
  if (kind === "validation_blocked" || kind === "partial_acceptance") return "validation";
  if (kind === "awaiting_approval") return "approval";
  if (kind === "applying" || kind === "repair_required" || kind === "published") return "publish";
  return "upload";
}

function projectionTitle(projection: ImportControlRoomProjection): string {
  const titles: Record<ImportControlRoomProjection["kind"], string> = { loading: "Confirming protected state", empty: "No active import", retryable_failure: "Import state needs attention", scanning: "Checking the uploaded file", staged: "Rows are staged", mapping: "Review mapping suggestions", validation_blocked: "Validation needs correction", partial_acceptance: "Review accepted and held rows", awaiting_approval: "Awaiting protected approval", applying: "Applying import", repair_required: "Repair required", published: "Catalog and stock published" };
  return titles[projection.kind];
}

function projectionMessage(projection: ImportControlRoomProjection): string {
  if (projection.kind === "loading") return "Reading the current backend projection.";
  if (projection.kind === "staged") return `${projection.rowCount} rows are staged.`;
  if (projection.kind === "mapping") return "Suggestions are advisory until an operator decision is recorded.";
  return "No local state has been inferred.";
}

function toneForProjection(projection: ImportControlRoomProjection): "warning" | "failure" | "success" | "info" {
  if (projection.kind === "repair_required" || projection.kind === "retryable_failure" || projection.kind === "validation_blocked") return "failure";
  if (projection.kind === "applying" || projection.kind === "awaiting_approval" || projection.kind === "partial_acceptance") return "warning";
  if (projection.kind === "published") return "success";
  return "info";
}

function shortId(value: string): string { return value.length > 18 ? `${value.slice(0, 8)}…${value.slice(-6)}` : value; }

async function sha256(file: Blob): Promise<string> {
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer());
  return `sha256:${Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}
