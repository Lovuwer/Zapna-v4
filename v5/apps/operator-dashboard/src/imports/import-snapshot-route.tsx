"use client";

import React, { useEffect, useMemo, useRef, useState } from "react";
import { AnimatedSelect, CatalogSetupShell, FileUpload } from "../components/catalog-setup-ui";
import { parseCanonicalOrigin } from "../config/operator-runtime-config";
import {
  createImportSnapshotClient,
  type ImportSnapshot,
  type ImportSnapshotClient,
  type ImportSnapshotMappingState,
  type ImportSnapshotPreparationState,
  type ImportSnapshotProblem,
  type ImportSnapshotTable,
  type ImportSnapshotTablePreview,
} from "./import-snapshot-client";
import type { MappingDecision } from "./mapping-profile-review";
import {
  MappingProfileReviewPanel,
  type MappingProfileReviewViewState,
} from "./mapping-profile-review-panel";
import { SourceSkuPreviewPanel } from "./source-sku-preview-panel";
import type { SourceSkuPreviewViewState } from "./source-sku-preview";
import { CatalogEnrichmentPanel, CatalogPreparationPanel } from "./catalog-enrichment-panel";
import type { CatalogEnrichmentAttentionReview, CatalogEnrichmentViewState } from "./catalog-enrichment";
import { CatalogPublicationPanel } from "./catalog-publication-panel";
import type { CatalogPublicationViewState } from "./catalog-publication";

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  production?: unknown;
}>;

const setupStages = ["Products", "Review", "Go live"] as const;
const TABLE_PREVIEW_DEBOUNCE_MS = 200;

export function ImportSnapshotRoute({
  runtimeInput,
  client: injectedClient,
}: {
  runtimeInput: RuntimeInput;
  client?: ImportSnapshotClient;
}) {
  const [runtime] = useState(() => parseRuntime(runtimeInput));
  const client = useMemo(
    () => injectedClient ?? (runtime ? createImportSnapshotClient({ baseUrl: runtime.apiOrigin }) : null),
    [injectedClient, runtime],
  );
  const [snapshot, setSnapshot] = useState<ImportSnapshot | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [problem, setProblem] = useState<ImportSnapshotProblem | null>(null);
  const [selectedSheetName, setSelectedSheetName] = useState("");
  const [headerRowNumber, setHeaderRowNumber] = useState(1);
  const [tablePreview, setTablePreview] = useState<ImportSnapshotTablePreview | null>(null);
  const [previewLoading, setPreviewLoading] = useState(false);
  const [sourceProductIdentity, setSourceProductIdentity] = useState("");
  const [identityRecommendation, setIdentityRecommendation] = useState<ImportSnapshotMappingState["sourceProductIdentityRecommendation"] | null>(null);
  const [mappingReview, setMappingReview] = useState<MappingProfileReviewViewState>({});
  const [sourceSkuPreview, setSourceSkuPreview] = useState<SourceSkuPreviewViewState>({});
  const [preparation, setPreparation] = useState<ImportSnapshotPreparationState | null>(null);
  const [catalogReview, setCatalogReview] = useState<CatalogEnrichmentViewState>({});
  const [publication, setPublication] = useState<CatalogPublicationViewState>({});
  const previewGeneration = useRef(0);
  const previewQueue = useRef<Promise<void>>(Promise.resolve());
  const previewMounted = useRef(false);
  const uploadAttempt = useRef<{
    fingerprint: string;
    contextSnapshotId: string | null;
    key: string;
  } | null>(null);

  const activeTablePreview = selectedTablePreview(
    snapshot,
    selectedSheetName,
    headerRowNumber,
    tablePreview,
  );

  useEffect(() => {
    if (!client) {
      setLoading(false);
      return;
    }
    const lifecycle = new AbortController();
    setLoading(true);
    setProblem(null);
    void client.readCurrent({ signal: lifecycle.signal })
      .then((result) => {
        if (lifecycle.signal.aborted) return;
        if (!result.ok) {
          setProblem(result.problem);
          return;
        }
        setSourceProductIdentity("");
        setMappingReview({});
        setSourceSkuPreview({});
        setPreparation(null);
        setCatalogReview({});
        setPublication({});
        applySnapshot(result.data, setSnapshot, setSelectedSheetName, setHeaderRowNumber);
      })
      .catch((error) => {
        if (!isAbortError(error) && !lifecycle.signal.aborted) {
          setProblem({ code: "system.dependency_unready", title: "The inventory import service is unavailable.", retryable: true });
        }
      })
      .finally(() => { if (!lifecycle.signal.aborted) setLoading(false); });
    return () => lifecycle.abort();
  }, [client]);

  useEffect(() => {
    previewMounted.current = true;
    return () => {
      previewMounted.current = false;
      previewGeneration.current += 1;
    };
  }, []);

  useEffect(() => {
    const generation = previewGeneration.current + 1;
    previewGeneration.current = generation;
    if (
      !client ||
      !snapshot ||
      snapshot.state !== "awaiting_table_selection" ||
      !selectedSheetName ||
      !positiveInteger(headerRowNumber)
    ) {
      setTablePreview(null);
      setPreviewLoading(false);
      return;
    }
    const table = snapshot.detection.tables.find((candidate) => candidate.sheetName === selectedSheetName);
    if (!table || headerRowNumber === table.suggestedHeaderRowNumber) {
      setTablePreview(null);
      setPreviewLoading(false);
      return;
    }

    setTablePreview(null);
    setPreviewLoading(true);
    setProblem(null);
    const timeout = window.setTimeout(() => {
      previewQueue.current = previewQueue.current.then(async () => {
        if (!previewMounted.current || generation !== previewGeneration.current) return;
        try {
          const result = await client.readTablePreview({
            snapshotId: snapshot.snapshotId,
            expectedVersion: snapshot.version,
            sheetName: selectedSheetName,
            headerRowNumber,
          });
          if (!previewMounted.current || generation !== previewGeneration.current) return;
          if (!result.ok) {
            setProblem(result.problem);
            return;
          }
          setTablePreview(result.data);
        } catch (error) {
          if (
            !isAbortError(error) &&
            previewMounted.current &&
            generation === previewGeneration.current
          ) {
            setProblem({ code: "system.dependency_unready", title: "The inventory import service is unavailable.", retryable: true });
          }
        } finally {
          if (previewMounted.current && generation === previewGeneration.current) {
            setPreviewLoading(false);
          }
        }
      });
    }, TABLE_PREVIEW_DEBOUNCE_MS);
    return () => window.clearTimeout(timeout);
  }, [client, snapshot, selectedSheetName, headerRowNumber]);

  useEffect(() => {
    if (!client || !snapshot || snapshot.state !== "ready_for_mapping" || !snapshot.selection) {
      setSourceProductIdentity("");
      setIdentityRecommendation(null);
      setMappingReview({});
      setSourceSkuPreview({});
      setPreparation(null);
      setCatalogReview({});
      setPublication({});
      return;
    }
    const lifecycle = new AbortController();
    setSourceProductIdentity("");
    setIdentityRecommendation(null);
    setMappingReview((current) => ({ ...current, busy: true, problem: undefined }));
    setSourceSkuPreview({});
    setPreparation(null);
    void client.readMappingState({ snapshot, signal: lifecycle.signal })
      .then(async (result) => {
        if (lifecycle.signal.aborted) return;
        if (!result.ok) {
          setMappingReview({ problem: result.problem });
          return;
        }
        setIdentityRecommendation(result.data.sourceProductIdentityRecommendation);
        setSourceProductIdentity(
          result.data.mappingProfile?.sourceProductIdentity.sourceHeader ??
          result.data.mappingProposal?.sourceProductIdentity.sourceHeader ??
          result.data.sourceProductIdentityRecommendation.sourceHeader ??
          "",
        );
        const nextReview: MappingProfileReviewViewState = {
          ...(result.data.mappingProposal ? { proposal: result.data.mappingProposal } : {}),
          ...(result.data.mappingProfile ? { confirmed: result.data.mappingProfile } : {}),
        };
        setMappingReview(nextReview);
        if (result.data.mappingProfile) {
          const materialized = await materializeSourceSkusForSnapshot(
            client,
            snapshot,
            result.data.mappingProfile.mappingProfileId,
            setSourceSkuPreview,
            lifecycle.signal,
          );
          if (materialized) {
            await restorePreparationForSnapshot(
              client,
              snapshot,
              result.data.mappingProfile.mappingProfileId,
              setPreparation,
              lifecycle.signal,
            );
          }
        }
      })
      .catch((error) => {
        if (!isAbortError(error) && !lifecycle.signal.aborted) {
          setMappingReview({
            problem: {
              code: "system.dependency_unready",
              title: "The saved mapping setup is unavailable.",
              retryable: true,
            },
          });
        }
      });
    return () => lifecycle.abort();
  }, [client, snapshot]);

  useEffect(() => {
    if (!preparation?.proposal) {
      if (preparation?.state !== "complete") {
        setCatalogReview({});
        setPublication({});
      }
      return;
    }
    setCatalogReview((current) => {
      if (
        current.proposal?.proposalId === preparation.proposal!.proposalId &&
        current.accepted &&
        !preparation.accepted
      ) return current;
      return {
        proposal: preparation.proposal!,
        ...(preparation.accepted ? { accepted: preparation.accepted } : {}),
      };
    });
  }, [preparation]);

  useEffect(() => {
    if (
      !client ||
      !snapshot ||
      !mappingReview.confirmed ||
      !preparation?.accepted ||
      !preparation.currentPublication
    ) return;
    const lifecycle = new AbortController();
    void client.previewCatalogPublication({
      snapshot,
      mappingProfileId: mappingReview.confirmed.mappingProfileId,
      enrichmentReviewId: preparation.accepted.enrichmentReviewId,
      signal: lifecycle.signal,
    }).then((result) => {
      if (lifecycle.signal.aborted) return;
      if (!result.ok) {
        setPublication({ problem: result.problem });
        return;
      }
      setPublication({
        preview: result.data,
        ...(result.data.importId === preparation.currentPublication!.importId
          ? { applied: preparation.currentPublication! }
          : {}),
      });
    });
    return () => lifecycle.abort();
  }, [client, snapshot, mappingReview.confirmed, preparation?.accepted, preparation?.currentPublication]);

  if (!runtime && !injectedClient) {
    return <BoundaryMessage
      title="Workspace configuration is unavailable."
      detail="The deployment has not provided a valid Operator API origin."
    />;
  }
  if (!client) {
    return <BoundaryMessage
      title="Inventory import is unavailable."
      detail="The inventory snapshot client could not be composed."
    />;
  }

  async function upload(file: File) {
    setBusy(true);
    setProblem(null);
    const fingerprint = `${file.name}\u0000${file.size}\u0000${file.lastModified}`;
    const contextSnapshotId = snapshot?.snapshotId ?? null;
    const idempotencyKey = uploadAttempt.current?.fingerprint === fingerprint &&
        uploadAttempt.current.contextSnapshotId === contextSnapshotId
      ? uploadAttempt.current.key
      : newUploadKey();
    uploadAttempt.current = { fingerprint, contextSnapshotId, key: idempotencyKey };
    try {
      const result = await client!.upload({ file, idempotencyKey });
      if (!result.ok) {
        setProblem(result.problem);
        return;
      }
      setSourceProductIdentity("");
      setIdentityRecommendation(null);
        setMappingReview({});
        setSourceSkuPreview({});
        setPreparation(null);
        setCatalogReview({});
        setPublication({});
      applySnapshot(result.data, setSnapshot, setSelectedSheetName, setHeaderRowNumber);
    } catch (error) {
      if (!isAbortError(error)) {
        setProblem({ code: "system.dependency_unready", title: "The inventory import service is unavailable.", retryable: true });
      }
    } finally {
      setBusy(false);
    }
  }

  async function saveSelection() {
    if (
      !snapshot ||
      snapshot.state !== "awaiting_table_selection" ||
      !selectedSheetName ||
      !positiveInteger(headerRowNumber) ||
      !activeTablePreview
    ) return;
    setBusy(true);
    setProblem(null);
    try {
      const result = await client!.selectTable({
        snapshotId: snapshot.snapshotId,
        expectedVersion: snapshot.version,
        sheetName: selectedSheetName,
        headerRowNumber,
      });
      if (!result.ok) {
        setProblem(result.problem);
        return;
      }
      applySnapshot(result.data, setSnapshot, setSelectedSheetName, setHeaderRowNumber);
    } catch (error) {
      if (!isAbortError(error)) {
        setProblem({ code: "system.dependency_unready", title: "The inventory import service is unavailable.", retryable: true });
      }
    } finally {
      setBusy(false);
    }
  }

  async function reviewMapping(aiSampleDisclosureAcknowledged: boolean) {
    if (
      !snapshot ||
      snapshot.state !== "ready_for_mapping" ||
      !snapshot.selection ||
      !sourceProductIdentity
    ) return;
    setMappingReview((current) => ({ ...current, busy: true, problem: undefined }));
    try {
      const result = await client!.proposeMapping({
        snapshot,
        sourceProductIdentity,
        aiSampleDisclosureAcknowledged,
      });
      if (!result.ok) {
        setMappingReview((current) => ({ ...current, busy: false, problem: result.problem }));
        return;
      }
      if (result.data.kind === "reused_profile") {
        setMappingReview({ confirmed: result.data.profile });
        const materialized = await materializeSourceSkusForSnapshot(
          client!,
          snapshot,
          result.data.profile.mappingProfileId,
          setSourceSkuPreview,
        );
        if (materialized) {
          await restorePreparationForSnapshot(
            client!,
            snapshot,
            result.data.profile.mappingProfileId,
            setPreparation,
          );
        }
        return;
      }
      setPreparation(null);
      setCatalogReview({});
      setPublication({});
      setMappingReview({ proposal: result.data.proposal });
    } catch (error) {
      if (!isAbortError(error)) {
        setMappingReview((current) => ({
          ...current,
          busy: false,
          problem: {
            code: "system.dependency_unready",
            title: "The mapping review service is unavailable.",
            retryable: true,
          },
        }));
      }
    }
  }

  async function confirmMapping(mappings: readonly MappingDecision[]) {
    if (!snapshot || snapshot.state !== "ready_for_mapping" || !mappingReview.proposal) return;
    setMappingReview((current) => ({ ...current, busy: true, problem: undefined }));
    try {
      const result = await client!.confirmMapping({
        snapshot,
        proposalId: mappingReview.proposal.proposalId,
        mappings,
      });
      if (!result.ok) {
        setMappingReview((current) => ({ ...current, busy: false, problem: result.problem }));
        return;
      }
      setMappingReview({ confirmed: result.data });
      const materialized = await materializeSourceSkusForSnapshot(
        client!,
        snapshot,
        result.data.mappingProfileId,
        setSourceSkuPreview,
      );
      if (materialized) {
        await restorePreparationForSnapshot(
          client!,
          snapshot,
          result.data.mappingProfileId,
          setPreparation,
        );
      }
    } catch (error) {
      if (!isAbortError(error)) {
        setMappingReview((current) => ({
          ...current,
          busy: false,
          problem: {
            code: "system.dependency_unready",
            title: "The confirmed mapping could not be saved.",
            retryable: true,
          },
        }));
      }
    }
  }

  async function materializeSourceSkus(cursor?: string) {
    if (!snapshot || snapshot.state !== "ready_for_mapping" || !mappingReview.confirmed) return;
    await materializeSourceSkusForSnapshot(
      client!,
      snapshot,
      mappingReview.confirmed.mappingProfileId,
      setSourceSkuPreview,
      undefined,
      cursor,
    );
  }

  async function prepareCatalog() {
    if (!snapshot || snapshot.state !== "ready_for_mapping" || !mappingReview.confirmed || !sourceSkuPreview.data) return;
    await prepareCatalogForSnapshot(
      client!,
      snapshot,
      mappingReview.confirmed.mappingProfileId,
      setPreparation,
    );
  }

  async function reviewCatalogAttention(review: CatalogEnrichmentAttentionReview) {
    if (!snapshot || !catalogReview.proposal) return;
    setCatalogReview((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await client!.reviewCatalogAttention({
      snapshot,
      proposalId: catalogReview.proposal.proposalId,
      review,
    });
    if (!result.ok) {
      setCatalogReview((current) => ({ ...current, busy: false, problem: result.problem }));
      return;
    }
    setCatalogReview({ proposal: result.data });
    setPublication({});
  }

  async function acceptCatalogReady() {
    if (!snapshot || !catalogReview.proposal) return;
    setCatalogReview((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await client!.acceptCatalogReady({
      snapshot,
      proposalId: catalogReview.proposal.proposalId,
    });
    if (!result.ok) {
      setCatalogReview((current) => ({ ...current, busy: false, problem: result.problem }));
      return;
    }
    setCatalogReview((current) => ({
      ...(current.proposal ? { proposal: current.proposal } : {}),
      accepted: result.data,
    }));
    setPublication({});
  }

  async function previewCatalogPublication() {
    if (!snapshot || !mappingReview.confirmed || !catalogReview.accepted) return;
    setPublication((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await client!.previewCatalogPublication({
      snapshot,
      mappingProfileId: mappingReview.confirmed.mappingProfileId,
      enrichmentReviewId: catalogReview.accepted.enrichmentReviewId,
    });
    if (!result.ok) {
      setPublication((current) => ({ ...current, busy: false, problem: result.problem }));
      return;
    }
    setPublication({ preview: result.data });
  }

  async function publishCatalogPublication() {
    if (!snapshot || !catalogReview.accepted || !publication.preview) return;
    setPublication((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await client!.publishCatalogPublication({
      snapshot,
      preview: publication.preview,
      enrichmentReviewId: catalogReview.accepted.enrichmentReviewId,
    });
    if (!result.ok) {
      setPublication((current) => ({ ...current, busy: false, problem: result.problem }));
      return;
    }
    setPublication((current) => ({
      ...(current.preview ? { preview: current.preview } : {}),
      applied: result.data,
    }));
  }

  const stageKey = loading
    ? "snapshot-loading"
    : snapshot?.state === "ready_for_mapping"
      ? `${snapshot.state}:${publication.applied ? "live" : catalogReview.accepted ? "preview" : preparation?.state ?? "mapping"}`
      : snapshot?.state ?? "snapshot-upload";
  const title = loading
    ? "Loading inventory setup"
    : snapshot?.state === "awaiting_table_selection"
      ? "Confirm your inventory table"
      : snapshot?.state === "ready_for_mapping"
        ? mappingReview.confirmed && sourceSkuPreview.data
          ? preparation?.state === "processing"
            ? "Preparing your catalog"
            : preparation?.state === "retry_required"
              ? "Catalog preparation needs another try"
              : preparation?.state === "complete"
                ? preparation.proposal
                  ? publication.applied
                    ? "Your catalog is live"
                    : catalogReview.accepted
                      ? "Preview and publish"
                      : "Review products"
                  : "Catalog preparation complete"
                : "Source SKUs ready for preparation"
          : mappingReview.proposal
            ? "Review mapping"
            : "Inventory ready for mapping"
        : "Upload your inventory";

  return <CatalogSetupShell
    stageKey={stageKey}
    currentStage={publication.applied || catalogReview.accepted ? 2 : preparation?.state === "complete" && preparation.proposal ? 1 : 0}
    stages={setupStages}
    title={title}
    storeLabel={snapshot?.scope.storeId ?? "Catalog setup"}
    outletLabel={snapshot?.scope.outletId ?? "Inventory"}
    technicalDetails={snapshot ? <SnapshotTechnicalDetails snapshot={snapshot} /> : undefined}
  >
    {loading
      ? <LoadingSnapshot />
      : snapshot?.state === "awaiting_table_selection"
        ? <DetectedTableStep
            snapshot={snapshot}
            selectedSheetName={selectedSheetName}
            headerRowNumber={headerRowNumber}
            preview={activeTablePreview}
            previewLoading={previewLoading}
            busy={busy}
            problem={problem}
            onSheetChange={(sheetName) => {
              setSelectedSheetName(sheetName);
              const table = snapshot.detection.tables.find((candidate) => candidate.sheetName === sheetName);
              if (table) setHeaderRowNumber(table.suggestedHeaderRowNumber);
            }}
            onHeaderRowChange={setHeaderRowNumber}
            onConfirm={() => { void saveSelection(); }}
            onReplace={(file) => { void upload(file); }}
          />
        : snapshot?.state === "ready_for_mapping"
          ? <ReadyForMappingStep
              snapshot={snapshot}
              busy={busy}
              problem={problem}
              sourceProductIdentity={sourceProductIdentity}
              identityRecommendation={identityRecommendation}
              mappingReview={mappingReview}
              sourceSkuPreview={sourceSkuPreview}
              preparation={preparation}
              catalogReview={catalogReview}
              publication={publication}
              onSourceProductIdentity={setSourceProductIdentity}
              onReview={(acknowledged) => { void reviewMapping(acknowledged); }}
              onConfirm={(mappings) => { void confirmMapping(mappings); }}
              onMaterialize={(cursor) => { void materializeSourceSkus(cursor); }}
              onPrepare={() => { void prepareCatalog(); }}
              onReviewCatalogAttention={(review) => { void reviewCatalogAttention(review); }}
              onAcceptCatalogReady={() => { void acceptCatalogReady(); }}
              onPreviewCatalog={() => { void previewCatalogPublication(); }}
              onPublishCatalog={() => { void publishCatalogPublication(); }}
              onReplace={(file) => { void upload(file); }}
            />
          : <UploadStep busy={busy} problem={problem} onFile={(file) => { void upload(file); }} />}
  </CatalogSetupShell>;
}

function UploadStep({ busy, problem, onFile }: { busy: boolean; problem: ImportSnapshotProblem | null; onFile(file: File): void }) {
  return <div className="empty-workspace"><div>
    <div className="eyebrow">Inventory file</div>
    <p>Choose the CSV or XLSX export that contains the products you want customers to see. Zapna uploads the complete file and detects its inventory table on the server.</p>
    <FileUpload disabled={busy} onFile={onFile} />
    {busy ? <p className="eyebrow" aria-live="polite">Uploading inventory…</p> : null}
    {problem ? <ProblemNote problem={problem} /> : null}
  </div></div>;
}

function DetectedTableStep({
  snapshot,
  selectedSheetName,
  headerRowNumber,
  preview,
  previewLoading,
  busy,
  problem,
  onSheetChange,
  onHeaderRowChange,
  onConfirm,
  onReplace,
}: {
  snapshot: ImportSnapshot;
  selectedSheetName: string;
  headerRowNumber: number;
  preview: ImportSnapshotTablePreview | null;
  previewLoading: boolean;
  busy: boolean;
  problem: ImportSnapshotProblem | null;
  onSheetChange(value: string): void;
  onHeaderRowChange(value: number): void;
  onConfirm(): void;
  onReplace(file: File): void;
}) {
  const table = snapshot.detection.tables.find((candidate) => candidate.sheetName === selectedSheetName) ?? null;
  const multipleTables = snapshot.detection.tables.length > 1;
  return <section aria-labelledby="detected-table-title">
    <p className="section-label">Review uploaded inventory</p>
    <h3 id="detected-table-title">Detected inventory table</h3>
    <p className="muted-copy">Zapna detected this table from the complete uploaded file. Confirm the sheet and header row before mapping begins.</p>
    <p><strong>{snapshot.file.name}</strong></p>
    {multipleTables ? <div className="catalog-field">Product sheet <AnimatedSelect
      ariaLabel="Product sheet"
      value={selectedSheetName}
      onValueChange={onSheetChange}
      disabled={busy}
      options={[
        { value: "", label: "Choose a product sheet" },
        ...snapshot.detection.tables.map((candidate) => ({ value: candidate.sheetName, label: candidate.sheetName })),
      ]}
    /></div> : table ? <p>Sheet {table.sheetName}</p> : null}
    {table && preview
      ? <TableDetectionPreview preview={preview} />
      : table && previewLoading
        ? <p role="status">Checking selected header row…</p>
        : table
          ? <p role="status">Choose a valid header row to preview it.</p>
          : <p role="status">Choose which sheet contains products.</p>}
    <label className="catalog-field">Header row
      <input
        className="catalog-number-input"
        aria-label="Header row"
        type="number"
        min={1}
        step={1}
        value={Number.isFinite(headerRowNumber) ? headerRowNumber : ""}
        disabled={busy || !table}
        onChange={(event) => onHeaderRowChange(Number(event.currentTarget.value))}
      />
    </label>
    <p className="muted-copy">Server suggestion: row {table?.suggestedHeaderRowNumber ?? "—"}</p>
    {problem ? <ProblemNote problem={problem} /> : null}
    <div className="action-row">
      <button type="button" className="action-button" disabled={busy || !table || !positiveInteger(headerRowNumber) || !preview} onClick={onConfirm}>Use this table</button>
    </div>
    <details className="technical-details"><summary>Choose another inventory file</summary><FileUpload disabled={busy} fileName={snapshot.file.name} onFile={onReplace} /></details>
  </section>;
}

function TableDetectionPreview({ preview }: { preview: ImportSnapshotTablePreview }) {
  return <>
    <p>{productCount(preview.detectedRowCount, "detected")}</p>
    <div className="table-wrap" tabIndex={0} aria-label="Detected inventory columns">
      <table>
        <caption className="sr-only">Server detected inventory headers</caption>
        <thead><tr>{preview.headers.map((header, index) => <th scope="col" key={`${index}:${header}`}>{header || `Column ${index + 1}`}</th>)}</tr></thead>
      </table>
    </div>
  </>;
}

function ReadyForMappingStep({
  snapshot,
  busy,
  problem,
  sourceProductIdentity,
  identityRecommendation,
  mappingReview,
  sourceSkuPreview,
  preparation,
  catalogReview,
  publication,
  onSourceProductIdentity,
  onReview,
  onConfirm,
  onMaterialize,
  onPrepare,
  onReviewCatalogAttention,
  onAcceptCatalogReady,
  onPreviewCatalog,
  onPublishCatalog,
  onReplace,
}: {
  snapshot: ImportSnapshot;
  busy: boolean;
  problem: ImportSnapshotProblem | null;
  sourceProductIdentity: string;
  identityRecommendation: ImportSnapshotMappingState["sourceProductIdentityRecommendation"] | null;
  mappingReview: MappingProfileReviewViewState;
  sourceSkuPreview: SourceSkuPreviewViewState;
  preparation: ImportSnapshotPreparationState | null;
  catalogReview: CatalogEnrichmentViewState;
  publication: CatalogPublicationViewState;
  onSourceProductIdentity(value: string): void;
  onReview(acknowledged: boolean): void;
  onConfirm(mappings: readonly MappingDecision[]): void;
  onMaterialize(cursor?: string): void;
  onPrepare(): void;
  onReviewCatalogAttention(review: CatalogEnrichmentAttentionReview): void;
  onAcceptCatalogReady(): void;
  onPreviewCatalog(): void;
  onPublishCatalog(): void;
  onReplace(file: File): void;
}) {
  const selection = snapshot.selection;
  if (!selection) return <ProblemNote problem={{ code: "contract.incompatible", title: "The selected inventory table is unavailable.", retryable: false }} />;
  const mappingStarted = Boolean(mappingReview.proposal || mappingReview.confirmed);
  return <section aria-labelledby="ready-for-mapping-title">
    <p className="section-label">Inventory table saved</p>
    <h3 id="ready-for-mapping-title">Table selection saved</h3>
    <p className="muted-copy">Your inventory table is saved durably. Confirm how Zapna should identify products and understand these source columns before any Source SKU is materialized.</p>
    <p><strong>{snapshot.file.name}</strong> · Sheet {selection.sheetName} · Header row {selection.headerRowNumber}</p>
    <dl className="evidence-list">
      <div><dt>Detected</dt><dd>{selection.counts.detected}</dd></div>
      <div><dt>Parsed cleanly</dt><dd>{selection.counts.parseValid}</dd></div>
      <div><dt>Parser issues</dt><dd>{selection.counts.parserError}</dd></div>
    </dl>
    <p>{productCount(selection.counts.parseValid, "parsed cleanly")}</p>
    <p>{issueCount(selection.counts.parserError)}</p>
    {!mappingStarted ? <fieldset className="source-identity-review">
      <legend>Which code stays the same for this product in future inventory files?</legend>
      <p className="muted-copy">This is the Source Product Identity. Item Code and barcode remain separate source facts; choose the field your store keeps stable for the same sellable product.</p>
      {identityRecommendation ? <div className="mapping-identity-confirmed" role="status">
        <strong>{identityRecommendation.recommendation}</strong>
        {identityRecommendation.sourceHeader ? <span>{identityRecommendation.sourceHeader}</span> : null}
        <small>{identityRecommendation.example}</small>
        <small>{identityRecommendation.explanation}</small>
      </div> : null}
      <div className="catalog-field">Source Product Identity <AnimatedSelect
        ariaLabel="Source Product Identity"
        value={sourceProductIdentity}
        onValueChange={onSourceProductIdentity}
        disabled={busy || Boolean(mappingReview.busy)}
        options={[
          { value: "", label: "Choose a stable product identifier" },
          ...selection.headers.map((header) => ({
            value: header,
            label: `${header}${header === identityRecommendation?.sourceHeader ? " — recommended" : ""}`,
          })),
        ]}
      /></div>
    </fieldset> : null}
    <MappingProfileReviewPanel
      enabled={Boolean(sourceProductIdentity) && !busy}
      state={mappingReview}
      onReview={onReview}
      onConfirm={onConfirm}
    />
    {mappingReview.confirmed ? <SourceSkuPreviewPanel
      enabled={!busy}
      profile={mappingReview.confirmed}
      state={sourceSkuPreview}
      onPreview={onMaterialize}
    /> : null}
    {mappingReview.confirmed && sourceSkuPreview.data
      ? preparation?.state === "complete" && preparation.proposal
        ? <>
          <CatalogEnrichmentPanel
            enabled={!busy}
            state={catalogReview}
            onReview={onPrepare}
            onReviewAttention={onReviewCatalogAttention}
            onAcceptReady={onAcceptCatalogReady}
          />
          {catalogReview.accepted ? <CatalogPublicationPanel
            enabled={!busy}
            state={publication}
            onPreview={onPreviewCatalog}
            onApply={onPublishCatalog}
            onRollback={() => {}}
            showRollback={false}
          /> : null}
        </>
        : <CatalogPreparationPanel
            enabled={!busy}
            state={preparationViewState(preparation)}
            onReview={onPrepare}
          />
      : null}
    {problem ? <ProblemNote problem={problem} /> : null}
    <details className="technical-details">
      <summary>Choose another inventory file</summary>
      <FileUpload
        disabled={busy || Boolean(mappingReview.busy) || Boolean(sourceSkuPreview.busy) || preparation?.state === "processing"}
        fileName={snapshot.file.name}
        onFile={onReplace}
      />
    </details>
  </section>;
}

function LoadingSnapshot() {
  return <section aria-live="polite"><p className="section-label">Inventory file</p><h3>Checking saved inventory</h3><p className="muted-copy">Zapna is loading the latest saved inventory setup.</p><div className="loading-line" /></section>;
}

function ProblemNote({ problem }: { problem: ImportSnapshotProblem }) {
  return <p className="error-note" role="alert">{problem.title}{problem.retryable ? " Try the action again." : ""}</p>;
}

function SnapshotTechnicalDetails({ snapshot }: { snapshot: ImportSnapshot }) {
  return <details className="technical-details catalog-technical-details"><summary>Technical details</summary><dl className="evidence-list">
    <div><dt>Snapshot</dt><dd>{shortId(snapshot.snapshotId)}</dd></div>
    <div><dt>Version</dt><dd>{snapshot.version}</dd></div>
    <div><dt>Authority</dt><dd>Server-owned pilot context</dd></div>
    <div><dt>Source evidence</dt><dd>{snapshot.state === "ready_for_mapping" ? "durably prepared" : "uploaded file"}</dd></div>
  </dl></details>;
}

function BoundaryMessage({ title, detail }: { title: string; detail: string }) {
  return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>{title}</h1><p>{detail}</p></section>;
}

async function materializeSourceSkusForSnapshot(
  client: ImportSnapshotClient,
  snapshot: ImportSnapshot,
  mappingProfileId: string,
  setState: React.Dispatch<React.SetStateAction<SourceSkuPreviewViewState>>,
  signal?: AbortSignal,
  cursor?: string,
): Promise<boolean> {
  setState((current) => ({ ...current, busy: true, problem: undefined }));
  try {
    const result = await client.materializeSourceSkus({
      snapshot,
      mappingProfileId,
      pageSize: 100,
      ...(cursor ? { cursor } : {}),
      ...(signal ? { signal } : {}),
    });
    if (!result.ok) {
      if (!signal?.aborted) setState({ problem: result.problem });
      return false;
    }
    if (!signal?.aborted) setState({ data: result.data });
    return !signal?.aborted;
  } catch (error) {
    if (!isAbortError(error) && !signal?.aborted) {
      setState({
        problem: {
          code: "system.dependency_unready",
          title: "Source SKU materialization is unavailable.",
          retryable: true,
        },
      });
    }
    return false;
  }
}

async function restorePreparationForSnapshot(
  client: ImportSnapshotClient,
  snapshot: ImportSnapshot,
  mappingProfileId: string,
  setState: React.Dispatch<React.SetStateAction<ImportSnapshotPreparationState | null>>,
  signal?: AbortSignal,
): Promise<void> {
  const restored = await client.readPreparation({ snapshot, mappingProfileId, ...(signal ? { signal } : {}) });
  if (!restored.ok) {
    if (!signal?.aborted) {
      setState({
        state: "not_started",
        mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        progress: null,
        problem: restored.problem,
      });
    }
    return;
  }
  if (signal?.aborted) return;
  setState(restored.data);
  if (restored.data.state !== "processing") return;
  await prepareCatalogForSnapshot(client, snapshot, mappingProfileId, setState, signal);
}

async function prepareCatalogForSnapshot(
  client: ImportSnapshotClient,
  snapshot: ImportSnapshot,
  mappingProfileId: string,
  setState: React.Dispatch<React.SetStateAction<ImportSnapshotPreparationState | null>>,
  signal?: AbortSignal,
): Promise<void> {
  setState((current) => ({
    state: "processing",
    mappingProfileId,
    importSnapshotId: snapshot.snapshotId,
    importSnapshotVersion: snapshot.version,
    progress: current?.progress ?? null,
  }));
  const result = await client.prepareCatalog({
    snapshot,
    mappingProfileId,
    onProgress: (progress) => {
      if (signal?.aborted) return;
      setState({
        state: "processing",
        mappingProfileId,
        importSnapshotId: snapshot.snapshotId,
        importSnapshotVersion: snapshot.version,
        progress,
      });
    },
    ...(signal ? { signal } : {}),
  });
  if (signal?.aborted) return;
  if (!result.ok) {
    setState((current) => ({
      state: current?.progress?.failedBatches ? "retry_required" : "not_started",
      mappingProfileId,
      importSnapshotId: snapshot.snapshotId,
      importSnapshotVersion: snapshot.version,
      progress: current?.progress ?? null,
      problem: result.problem,
    }));
    return;
  }
  setState(result.data);
}

function preparationViewState(
  preparation: ImportSnapshotPreparationState | null,
): CatalogEnrichmentViewState {
  if (!preparation) return {};
  return {
    ...(preparation.progress ? { progress: preparation.progress } : {}),
    ...(preparation.state === "processing" ? { busy: true } : {}),
    ...(preparation.problem
      ? {
          problem: {
            ...preparation.problem,
            ...(preparation.progress ? { progress: preparation.progress } : {}),
          },
        }
      : {}),
  };
}

function applySnapshot(
  next: ImportSnapshot | null,
  setSnapshot: (value: ImportSnapshot | null) => void,
  setSelectedSheetName: (value: string) => void,
  setHeaderRowNumber: (value: number) => void,
) {
  setSnapshot(next);
  if (!next || next.state !== "awaiting_table_selection") return;
  const suggested = next.detection.suggestedSheetName
    ? next.detection.tables.find((table) => table.sheetName === next.detection.suggestedSheetName)
    : undefined;
  setSelectedSheetName(next.detection.ambiguous ? "" : suggested?.sheetName ?? "");
  setHeaderRowNumber(suggested?.suggestedHeaderRowNumber ?? next.detection.tables[0]?.suggestedHeaderRowNumber ?? 1);
}

function selectedTablePreview(
  snapshot: ImportSnapshot | null,
  selectedSheetName: string,
  headerRowNumber: number,
  remotePreview: ImportSnapshotTablePreview | null,
): ImportSnapshotTablePreview | null {
  if (!snapshot || snapshot.state !== "awaiting_table_selection") return null;
  const table = snapshot.detection.tables.find((candidate) => candidate.sheetName === selectedSheetName);
  if (!table || !positiveInteger(headerRowNumber)) return null;
  if (headerRowNumber === table.suggestedHeaderRowNumber) {
    return {
      sheetName: table.sheetName,
      headerRowNumber,
      headers: table.headers,
      detectedRowCount: table.detectedRowCount,
    };
  }
  if (
    remotePreview?.sheetName === table.sheetName &&
    remotePreview.headerRowNumber === headerRowNumber
  ) return remotePreview;
  return null;
}

function parseRuntime(input: RuntimeInput): { apiOrigin: string } | null {
  try {
    const production = input.production === true || input.production === "true";
    return { apiOrigin: parseCanonicalOrigin(input.apiOrigin, { production, field: "api_origin" }) };
  } catch {
    return null;
  }
}

function newUploadKey(): string {
  const uuid = globalThis.crypto?.randomUUID?.();
  return `operator-import-${uuid ?? `${Date.now().toString(36)}-${Math.random().toString(36).slice(2)}`}`;
}

function positiveInteger(value: number): boolean {
  return Number.isSafeInteger(value) && value > 0;
}

function productCount(value: number, suffix: string): string {
  return `${value} product${value === 1 ? "" : "s"} ${suffix}`;
}

function issueCount(value: number): string {
  return `${value} product${value === 1 ? "" : "s"} ${value === 1 ? "has" : "have"} a parser issue`;
}

function shortId(value: string): string {
  return value.length <= 14 ? value : `${value.slice(0, 8)}…${value.slice(-4)}`;
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
