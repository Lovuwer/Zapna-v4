"use client";

import React, { useRef, useState, type RefObject } from "react";
import type { ImportControlRoomProjection } from "./import-control-room-model";
import type {
  ImportControlRoomIntent,
  SafeImportControlRoomModel
} from "./import-control-room-controller";
import {
  dataRowBounds,
  detectInventoryTable,
  type InventoryTableDetection,
  type InventoryTableSheet
} from "./inventory-table-detector";
import type { MappingDecision, MappingSample } from "./mapping-profile-review";
import {
  MappingProfileReviewPanel,
  type MappingProfileReviewViewState
} from "./mapping-profile-review-panel";
import {
  SourceSkuPreviewPanel
} from "./source-sku-preview-panel";
import type {
  SourceSkuPreviewViewState
} from "./source-sku-preview";

export type ImportControlRoomViewProps = Readonly<{
  model: SafeImportControlRoomModel;
  onIntent(intent: ImportControlRoomIntent): void;
  setupStage?: "validation" | "approval" | "publish";
  mappingProfileReview?: Readonly<{
    state: MappingProfileReviewViewState;
    onSample(sample: MappingSample): void;
    onReview(aiSampleDisclosureAcknowledged: boolean): void;
    onConfirm(sourceProductIdentity: string, mappings: readonly MappingDecision[]): void;
  }>;
  sourceSkuPreview?: Readonly<{
    enabled: boolean;
    state: SourceSkuPreviewViewState;
    onPreview(): void;
  }>;
}>;

type TableReviewState = Readonly<{
  file: File;
  detection: InventoryTableDetection;
  selectedSheetIndex: number | null;
  headerRowIndex: number;
}>;

const TABLE_PREVIEW_ROW_LIMIT = 12;
const TABLE_PREVIEW_COLUMN_LIMIT = 20;
const MAPPING_SAMPLE_ROW_LIMIT = 100;

const stages = [
  ["01", "Upload inventory", "upload"],
  ["02", "Confirm table", "staged"],
  ["03", "Review mapping", "mapping"],
  ["04", "Prepare products", "validation"],
  ["05", "Review catalog", "approval"],
  ["06", "Preview & publish", "publish"]
] as const;

export function ImportControlRoomView({ model, onIntent, setupStage, mappingProfileReview, sourceSkuPreview }: ImportControlRoomViewProps) {
  const { projection } = model;
  const [importKind, setImportKind] = useState<"stock_sheet" | "fresh_produce_sheet">("fresh_produce_sheet");
  const [transferError, setTransferError] = useState<string | null>(null);
  const [tableReview, setTableReview] = useState<TableReviewState | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const inspectionSequenceRef = useRef(0);
  const mappingFlowActive = Boolean(mappingProfileReview && projection.kind === "staged" && !setupStage);
  const activeStage = setupStage ?? (mappingFlowActive ? "mapping" : stageForProjection(projection.kind));
  const canUpload = model.actions.includes("upload");

  async function inspectSelected(file: File) {
    const inspectionSequence = inspectionSequenceRef.current + 1;
    inspectionSequenceRef.current = inspectionSequence;
    setTransferError(null);
    setTableReview(null);
    try {
      const detection = await detectInventoryTable(file);
      if (inspectionSequence !== inspectionSequenceRef.current) return;
      const selectedSheetIndex = detection.selectedSheetIndex;
      const selectedSheet = selectedSheetIndex === null ? null : detection.sheets[selectedSheetIndex];
      setTableReview({
        file,
        detection,
        selectedSheetIndex,
        headerRowIndex: selectedSheet?.detectedHeaderRowIndex ?? 0
      });
    } catch {
      if (inspectionSequence !== inspectionSequenceRef.current) return;
      setTableReview(null);
      setTransferError("Zapna could not inspect this CSV/XLSX table. Choose another export.");
    }
  }

  async function uploadSelected(file: File, sample: MappingSample) {
    setTransferError(null);
    try {
      mappingProfileReview?.onSample(sample);
      onIntent({ type: "upload", file, importKind, tableSelection: { sourceSheetName: sample.sheetName, headerRowNumber: sample.headerRowNumber } });
      setTableReview(null);
    } catch {
      setTransferError("The file could not be prepared for secure transfer.");
    } finally {
      if (fileRef.current) fileRef.current.value = "";
    }
  }

  return <div className="imports-page">
    <header className="page-header">
      <div><div className="eyebrow">Catalog setup</div><h1>Set up your customer catalog</h1><p>Upload inventory, confirm what Zapna understood, review products, preview the customer store, then publish.</p></div>
      <div className="header-meta"><div>Store <strong>{model.storeLabel}</strong></div><div>Outlet <strong>{model.outletLabel}</strong></div></div>
    </header>
    <div className="control-room">
      <aside className="rail" aria-label="Catalog setup"><div className="rail-heading"><h2>Setup</h2><span className="mono">{stages.find(([, , key]) => key === activeStage)?.[0] ?? "01"}/06</span></div><ol className="stage-list" aria-label="Catalog setup progress" tabIndex={0}>{stages.map(([index, label, key]) => <li key={key} data-active={key === activeStage}><span className="stage-index">{index}</span><span>{label}</span><span className="stage-state">{key === activeStage ? "current" : "—"}</span></li>)}</ol></aside>
      <section className="workspace" aria-labelledby="workspace-title">
        <div className="workspace-top"><div><div className="eyebrow">Catalog setup</div><h2 id="workspace-title">{setupStage ? stageDisplayLabel(activeStage) : mappingFlowActive ? "Review mapping" : projectionTitle(projection)}</h2></div><span className="row-tag" data-tone={toneForProjection(projection)}>{stageDisplayLabel(activeStage)}</span></div>
        <div className="workspace-body">
          {!mappingFlowActive ? <ProjectionBanner projection={projection} protectedHandoff={model.protectedHandoff} onRetry={model.actions.includes("refresh") ? () => onIntent({ type: "refresh" }) : undefined} /> : null}
          {projection.kind === "empty"
            ? <EmptyImportWorkspace canUpload={canUpload} importKind={importKind} setImportKind={setImportKind} fileRef={fileRef} uploading={model.busy} inspectSelected={inspectSelected} uploadSelected={uploadSelected} tableReview={tableReview} setTableReview={setTableReview} transferError={transferError} />
            : <ProjectionDetails projection={projection} model={model} onIntent={onIntent} mappingProfileReview={mappingProfileReview} sourceSkuPreview={sourceSkuPreview} />}
        </div>
      </section>
    </div>
    <details className="technical-details catalog-technical-details"><summary>Technical details</summary><dl className="evidence-list"><div><dt>State version</dt><dd>{projection.serverVersion}</dd></div><div><dt>Import run</dt><dd>{"importRunId" in projection && projection.importRunId ? shortId(projection.importRunId) : "not started"}</dd></div>{"previewHash" in projection && projection.previewHash ? <div><dt>Preview hash</dt><dd>{shortId(projection.previewHash)}</dd></div> : null}{"approvedDecisionSetHash" in projection && projection.approvedDecisionSetHash ? <div><dt>Decision set</dt><dd>{shortId(projection.approvedDecisionSetHash)}</dd></div> : null}<div><dt>Authority</dt><dd>V2-004 / V2-026 / V2-025</dd></div><div><dt>Source evidence</dt><dd>{tableReview ? "bounded local preview" : "not displayed"}</dd></div><div><dt>Provider material</dt><dd>{mappingProfileReview?.state.proposal ? "bounded reviewed sample" : "metadata only"}</dd></div></dl></details>
  </div>;
}

function ProjectionBanner({ projection, protectedHandoff, onRetry }: { projection: ImportControlRoomProjection; protectedHandoff?: { action: string; title: string }; onRetry?: () => void }) {
  if (protectedHandoff) return <div className="state-banner" data-tone="warning" role="status"><div><strong>Confirm this action</strong><span>{protectedHandoff.title}</span></div></div>;
  if (projection.kind === "retryable_failure" || projection.kind === "quarantined") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>{projection.problem.title}</strong><span>{projection.problem.retryable ? "You can try this step again safely." : "Nothing was changed."}</span></div>{projection.problem.retryable && onRetry ? <button type="button" onClick={onRetry}>Try again</button> : null}</div>;
  if (projection.kind === "validation_blocked") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Some products need attention</strong><span>{projection.blockingIssueCount} issue{projection.blockingIssueCount === 1 ? "" : "s"} must be corrected before those products can publish.</span></div><button type="button" disabled>Review products</button></div>;
  if (projection.kind === "repair_required") return <div className="state-banner" data-tone="failure" role="alert"><div><strong>Publication needs attention</strong><span>Zapna kept the previous live catalog unchanged while this step is recovered.</span></div><button type="button" disabled>Review recovery</button></div>;
  if (projection.kind === "published") return <div className="state-banner" data-tone="success" role="status"><div><strong>Catalog published</strong><span>{projection.publishedListingCount} customer listings are live with {projection.stockConfirmationCount} confirmed stock observations.</span></div></div>;
  if (projection.kind === "applying") return <div className="state-banner" data-tone="warning" role="status"><div><strong>Publishing products</strong><span>Zapna is saving the reviewed catalog. Refreshing this page is safe.</span></div></div>;
  return <div className="state-banner" role="status"><div><strong>{projection.kind === "empty" ? "Ready to add inventory" : projectionTitle(projection)}</strong><span>{projectionMessage(projection)}</span></div></div>;
}

function EmptyImportWorkspace(props: {
  canUpload: boolean;
  importKind: "stock_sheet" | "fresh_produce_sheet";
  setImportKind: (value: "stock_sheet" | "fresh_produce_sheet") => void;
  fileRef: RefObject<HTMLInputElement | null>;
  uploading: boolean;
  inspectSelected: (file: File) => Promise<void>;
  uploadSelected: (file: File, sample: MappingSample) => Promise<void>;
  tableReview: TableReviewState | null;
  setTableReview: React.Dispatch<React.SetStateAction<TableReviewState | null>>;
  transferError: string | null;
}) {
  return <div className="empty-workspace"><div>
    <div className="eyebrow">Inventory file</div>
    <h3>Upload your inventory</h3>
    <p>Choose the CSV or XLSX export that contains the products you want customers to see. Zapna will show the detected table before anything is uploaded.</p>
    <div className="upload-controls">
      <label><span>Choose file</span><input ref={props.fileRef} type="file" accept=".csv,.xlsx,text/csv,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" disabled={!props.canUpload || props.uploading} onChange={(event) => { const file = event.target.files?.[0]; if (file) void props.inspectSelected(file); }} /></label>
      <label><span><input type="radio" name="import-kind" checked={props.importKind === "fresh_produce_sheet"} onChange={() => props.setImportKind("fresh_produce_sheet")} /> Fresh produce</span></label>
      <label><span><input type="radio" name="import-kind" checked={props.importKind === "stock_sheet"} onChange={() => props.setImportKind("stock_sheet")} /> Ordinary stock</span></label>
    </div>
    {props.tableReview ? <DetectedTableReview review={props.tableReview} setReview={props.setTableReview} confirm={(sample) => props.uploadSelected(props.tableReview!.file, sample)} /> : null}
    {props.uploading ? <p className="eyebrow" aria-live="polite">Uploading inventory…</p> : null}
    {props.transferError ? <p className="error-note" role="alert">{props.transferError}</p> : null}
  </div></div>;
}

function DetectedTableReview({ review, setReview, confirm }: {
  review: TableReviewState;
  setReview: React.Dispatch<React.SetStateAction<TableReviewState | null>>;
  confirm: (sample: MappingSample) => Promise<void>;
}) {
  const sheet = review.selectedSheetIndex === null ? null : review.detection.sheets[review.selectedSheetIndex];
  const bounds = sheet ? dataRowBounds(sheet, review.headerRowIndex) : null;
  const preview = sheet ? boundedPreviewWindow(sheet, review.headerRowIndex) : { startIndex: 0, rows: [] };
  const maxColumns = Math.max(0, ...preview.rows.map((row) => row.length));
  const showSheetSelector = review.detection.sourceType === "xlsx" && review.detection.sheets.length > 1;

  return <section aria-labelledby="detected-table-title">
    <p className="section-label">Review before upload</p>
    <h3 id="detected-table-title">Detected inventory table</h3>
    {showSheetSelector ? <label>Product sheet <select aria-label="Product sheet" value={review.selectedSheetIndex ?? ""} onChange={(event) => {
      const selectedSheetIndex = event.target.value === "" ? null : Number(event.target.value);
      setReview((current) => {
        if (!current) return current;
        const selectedSheet = selectedSheetIndex === null ? null : current.detection.sheets[selectedSheetIndex];
        return { ...current, selectedSheetIndex, headerRowIndex: selectedSheet?.detectedHeaderRowIndex ?? 0 };
      });
    }}><option value="">Choose a product sheet</option>{review.detection.sheets.map((candidate, index) => <option key={index} value={index}>{candidate.name}</option>)}</select></label> : null}
    {!sheet ? <p>Choose which sheet contains products before continuing.</p> : <>
      <p>{review.detection.sourceType === "csv" ? "CSV table" : `Sheet ${sheet.name}`}</p>
      <p>Header row {review.headerRowIndex + 1}</p>
      <p>Data rows {bounds!.start + 1}–{bounds!.end + 1}</p>
      <label>Header row <select aria-label="Header row" value={review.headerRowIndex} onChange={(event) => setReview((current) => current ? { ...current, headerRowIndex: Number(event.target.value) } : current)}>{sheet.rows.slice(0, 25).map((row, index) => <option key={index} value={index}>Row {index + 1}{row.some((cell) => cell.trim()) ? ` — ${row.filter(Boolean).slice(0, 3).join(" | ")}` : " — blank"}</option>)}</select></label>
      <div className="table-wrap"><table><caption className="sr-only">Selected inventory table preview</caption><tbody>{preview.rows.map((row, rowIndex) => {
        const sourceRowIndex = preview.startIndex + rowIndex;
        return <tr key={sourceRowIndex} data-header-row={sourceRowIndex === review.headerRowIndex}><th scope="row" className="mono">{sourceRowIndex + 1}</th>{Array.from({ length: maxColumns }, (_, cellIndex) => <td key={cellIndex}>{row[cellIndex] ?? ""}</td>)}</tr>;
      })}</tbody></table></div>
    </>}
    <div className="action-row"><button type="button" className="action-button" disabled={!sheet} onClick={() => { if (sheet) void confirm(mappingSample(sheet, review.headerRowIndex)); }}>Use this table and upload</button></div>
  </section>;
}

function mappingSample(sheet: InventoryTableSheet, headerRowIndex: number): MappingSample {
  const headerRow = sheet.rows[headerRowIndex] ?? [];
  let lastHeaderIndex = headerRow.length - 1;
  while (lastHeaderIndex >= 0 && !(headerRow[lastHeaderIndex] ?? "").trim()) lastHeaderIndex -= 1;
  const headers = headerRow.slice(0, lastHeaderIndex + 1).map((value) => value.trim());
  const bounds = dataRowBounds(sheet, headerRowIndex);
  const rows = sheet.rows
    .slice(bounds.start, bounds.end + 1)
    .slice(0, MAPPING_SAMPLE_ROW_LIMIT)
    .map((row) => headers.map((_, index) => (row[index] ?? "").trim()));
  return { sheetName: sheet.name || "Inventory", headerRowNumber: headerRowIndex + 1, headers, rows };
}

function boundedPreviewWindow(sheet: InventoryTableSheet, headerRowIndex: number): Readonly<{ startIndex: number; rows: readonly (readonly string[])[] }> {
  const maximumStartIndex = Math.max(0, sheet.rows.length - TABLE_PREVIEW_ROW_LIMIT);
  const startIndex = Math.min(Math.max(0, headerRowIndex - 2), maximumStartIndex);
  return {
    startIndex,
    rows: sheet.rows.slice(startIndex, startIndex + TABLE_PREVIEW_ROW_LIMIT).map((row) => row.slice(0, TABLE_PREVIEW_COLUMN_LIMIT))
  };
}

function ProjectionDetails({ projection, model, onIntent, mappingProfileReview, sourceSkuPreview }: {
  projection: ImportControlRoomProjection;
  model: SafeImportControlRoomModel;
  onIntent(intent: ImportControlRoomIntent): void;
  mappingProfileReview?: ImportControlRoomViewProps["mappingProfileReview"];
  sourceSkuPreview?: ImportControlRoomViewProps["sourceSkuPreview"];
}) {
  if (projection.kind === "uploaded") return <section aria-labelledby="upload-ready-title"><p className="section-label">Inventory uploaded</p><h3 id="upload-ready-title">File ready</h3><p className="muted-copy">Zapna has your selected product table. Prepare the products to continue to mapping.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "scanning") return <section aria-labelledby="scan-title"><p className="section-label">Preparing products</p><h3 id="scan-title">Preparing your inventory</h3><p className="muted-copy">Zapna is checking the selected table and preparing its product rows. You can safely return to this page while it finishes.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "staged" && mappingProfileReview) {
    const mappingDrift = !mappingProfileReview.state.proposal && sourceSkuPreview?.state.problem?.mappingReviewRequired === true
      ? sourceSkuPreview.state.problem
      : undefined;
    const mappingState = mappingDrift
      ? { problem: mappingDrift }
      : mappingProfileReview.state;
    return <section aria-labelledby="staged-title"><p className="section-label">Inventory mapping</p><h3 id="staged-title">{projection.rowCount} products are ready for mapping</h3><p className="muted-copy">Review how each source column should be used, then save this export format only when the mapping is correct.</p><MappingProfileReviewPanel enabled={model.actions.includes("start_mapping")} state={mappingState} onReview={mappingProfileReview.onReview} onConfirm={mappingProfileReview.onConfirm} />{mappingProfileReview.state.confirmed && !mappingDrift && sourceSkuPreview ? <SourceSkuPreviewPanel enabled={sourceSkuPreview.enabled} profile={mappingProfileReview.state.confirmed} state={sourceSkuPreview.state} onPreview={sourceSkuPreview.onPreview} /> : null}{model.actions.includes("refresh") ? <div className="action-row"><button type="button" onClick={() => onIntent({ type: "refresh" })}>Refresh</button></div> : null}</section>;
  }
  if (projection.kind === "staged") return <section aria-labelledby="staged-title"><p className="section-label">Products ready</p><h3 id="staged-title">{projection.rowCount} products are ready for mapping</h3><p className="muted-copy">Review how each product column should be used before continuing.</p><LegacyMappingDisclosure enabled={model.actions.includes("start_mapping")} onReview={() => onIntent({ type: "start_mapping", providerMode: "provider_if_available" })} /><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "mapping") return <section aria-labelledby="mapping-title"><p className="section-label">Review mapping</p><h3 id="mapping-title">{projection.reviewedCount} of {projection.suggestionCount} column decisions reviewed</h3><p className="muted-copy">Review only the decisions that need attention before saving the mapping.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "partial_acceptance") return <section aria-labelledby="partial-title"><p className="section-label">Product exceptions</p><h3 id="partial-title">Review products that need a decision</h3><div className="table-wrap"><table><caption className="sr-only">Product decision summary</caption><thead><tr><th scope="col">Row</th><th scope="col">Decision</th><th scope="col">Issues</th><th scope="col">Action</th></tr></thead><tbody>{(model.rows ?? []).map((row) => <tr key={row.rowNumber}><th scope="row" className="mono">{row.rowNumber}</th><td>{row.decision}</td><td>{row.issueCodes.length ? row.issueCodes.join(", ") : "none"}</td><td><button type="button" disabled={!model.actions.includes("record_row_decision")} onClick={() => onIntent({ type: "record_row_decision", rowNumber: row.rowNumber, decision: "accept" })}>Keep</button><button type="button" disabled={!model.actions.includes("record_row_decision")} onClick={() => onIntent({ type: "record_row_decision", rowNumber: row.rowNumber, decision: "reject" })}>Exclude</button></td></tr>)}</tbody></table></div><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "awaiting_approval") {
    const applyReady = model.actions.includes("apply_import_run");
    return <section aria-labelledby="approval-title"><p className="section-label">Review complete</p><h3 id="approval-title">{projection.approvedRowCount} products are {applyReady ? "ready to publish" : "ready for confirmation"}</h3><p className="muted-copy">Confirm this reviewed set before changing the customer catalog.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  }
  if (projection.kind === "applying") return <section aria-labelledby="applying-title"><p className="section-label">Publishing</p><h3 id="applying-title">Saving the reviewed catalog</h3><p className="muted-copy">This page can be refreshed safely while Zapna finishes.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  if (projection.kind === "repair_required") return <section aria-labelledby="repair-title"><p className="section-label">Recovery</p><h3 id="repair-title">Publication needs attention</h3><p className="muted-copy">Zapna kept the previous customer catalog unchanged. Try the safe recovery action below.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
  return <section><p className="section-label">Catalog setup</p><p className="muted-copy">Zapna saved the latest progress for this step.</p><ActionButtons model={model} onIntent={onIntent} /></section>;
}

function LegacyMappingDisclosure({ enabled, onReview }: { enabled: boolean; onReview: () => void }) {
  const [acknowledged, setAcknowledged] = useState(false);
  return <section aria-labelledby="ai-sample-disclosure-title">
    <p className="section-label">AI-assisted review</p>
    <h4 id="ai-sample-disclosure-title">Review the sample-data disclosure</h4>
    <p className="muted-copy">Only the selected sheet headers and a small sample of rows are sent to the AI provider to independently review Zapna&apos;s deterministic mapping proposal. Store, outlet, account, and unrelated workbook data are not included.</p>
    <label><input type="checkbox" checked={acknowledged} onChange={(event) => setAcknowledged(event.target.checked)} /> I understand what sample data will be sent</label>
    <div className="action-row"><button type="button" className="action-button" disabled={!enabled || !acknowledged} onClick={onReview}>Review mapping with AI</button></div>
  </section>;
}

function ActionButtons({ model, onIntent }: { model: SafeImportControlRoomModel; onIntent(intent: ImportControlRoomIntent): void }) {
  return <div className="action-row">
    {model.actions.includes("refresh") ? <button type="button" onClick={() => onIntent({ type: "refresh" })}>Refresh</button> : null}
    {model.actions.includes("start_parse") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "start_parse" })}>Prepare products</button> : null}
    {model.actions.includes("create_mapping_profile") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "create_mapping_profile" })}>Save mapping</button> : null}
    {model.actions.includes("activate_mapping_profile") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "activate_mapping_profile" })}>Use this mapping</button> : null}
    {model.actions.includes("revoke_mapping_profile") ? <button type="button" onClick={() => onIntent({ type: "revoke_mapping_profile" })}>Replace mapping</button> : null}
    {model.actions.includes("create_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "create_import_run", stockMutationMode: "apply_stock" })}>Continue with products</button> : null}
    {model.actions.includes("validate_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "validate_import_run" })}>Check products</button> : null}
    {model.actions.includes("approve_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "approve_import_run" })}>Confirm ready products</button> : null}
    {model.actions.includes("apply_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "apply_import_run" })}>Publish approved products</button> : null}
    {model.actions.includes("repair_import_run") ? <button type="button" className="action-button" onClick={() => onIntent({ type: "repair_import_run", command: "retry_apply" })}>Try again</button> : null}
  </div>;
}

function stageForProjection(kind: ImportControlRoomProjection["kind"]): string {
  if (kind === "uploaded" || kind === "scanning" || kind === "staged") return "staged";
  if (kind === "mapping") return "mapping";
  if (kind === "validation_blocked" || kind === "partial_acceptance") return "validation";
  if (kind === "awaiting_approval") return "approval";
  if (kind === "applying" || kind === "repair_required" || kind === "published") return "publish";
  return "upload";
}

function projectionTitle(projection: ImportControlRoomProjection): string {
  const titles: Record<ImportControlRoomProjection["kind"], string> = { loading: "Checking saved progress", empty: "Upload inventory", retryable_failure: "This step needs attention", quarantined: "This import needs review", uploaded: "File ready", scanning: "Preparing products", staged: "Products ready for mapping", mapping: "Review mapping", validation_blocked: "Some products need attention", partial_acceptance: "Review product exceptions", awaiting_approval: "Confirm ready products", applying: "Publishing products", repair_required: "Repair required", published: "Catalog published" };
  return titles[projection.kind];
}

function projectionMessage(projection: ImportControlRoomProjection): string {
  if (projection.kind === "loading") return "Checking the latest saved catalog setup progress.";
  if (projection.kind === "empty") return "Upload a current inventory export to begin.";
  if (projection.kind === "uploaded") return "The uploaded file is ready to prepare.";
  if (projection.kind === "staged") return `${projection.rowCount} products are ready for mapping.`;
  if (projection.kind === "mapping") return "Review the remaining mapping exceptions before continuing.";
  return "Zapna saved the latest progress for this step.";
}

function projectionTag(projection: ImportControlRoomProjection): string {
  if (projection.kind === "uploaded") return "file ready";
  if (projection.kind === "scanning") return "preparing";
  if (projection.kind === "staged") return "mapping next";
  return projection.kind.replaceAll("_", " ");
}

function stageDisplayLabel(stage: string): string {
  return stages.find(([, , key]) => key === stage)?.[1] ?? "Catalog setup";
}

function toneForProjection(projection: ImportControlRoomProjection): "warning" | "failure" | "success" | "info" {
  if (projection.kind === "repair_required" || projection.kind === "retryable_failure" || projection.kind === "quarantined" || projection.kind === "validation_blocked") return "failure";
  if (projection.kind === "applying" || projection.kind === "awaiting_approval" || projection.kind === "partial_acceptance") return "warning";
  if (projection.kind === "published") return "success";
  return "info";
}

function shortId(value: string): string { return value.length > 18 ? `${value.slice(0, 8)}…${value.slice(-6)}` : value; }
