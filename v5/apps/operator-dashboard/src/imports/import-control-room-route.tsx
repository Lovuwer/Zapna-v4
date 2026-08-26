"use client";

import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { useSearchParams } from "next/navigation";
import { createOperatorDashboardApiClient } from "../api-client";
import { parseOperatorRuntimeConfig, type OperatorRuntimeConfig } from "../config/operator-runtime-config";
import { type BootstrapResult, type DeviceBindingProofSource, type OperatorSession } from "../auth/operator-session-bootstrap";
import { ensureOperatorDeviceBindingProof } from "../auth/operator-device-binding";
import { createOperatorStepUpCoordinator, type StepUpProofEvidenceSource } from "../auth/operator-step-up-coordinator";
import { readOperatorAuthToken } from "../auth/operator-auth-token";
import { createImportControlRoomAdapter } from "./import-control-room-adapter";
import { bootstrapOwnerImport } from "./owner-import-bootstrap";
import { transferPresignedPost } from "./presigned-post-transfer";
import { ImportControlRoomController, type ApprovalInputSource } from "./import-control-room-controller";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomPort } from "./import-control-room-port";
import { createMappingProfileReviewClient } from "./mapping-profile-review-client";
import type { MappingDecision, MappingProfileReviewPort, MappingSample } from "./mapping-profile-review";
import type { MappingProfileReviewViewState } from "./mapping-profile-review-panel";
import { createSourceSkuPreviewClient, type SourceSkuPreviewInputRow, type SourceSkuPreviewPort, type SourceSkuPreviewViewState } from "./source-sku-preview";

type RuntimeInput = Readonly<{ apiOrigin?: unknown; authMode?: unknown; uploadStorageOrigins?: unknown; production?: unknown }>;
export type OperatorImportHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
  stepUpProofEvidenceSource?: StepUpProofEvidenceSource;
  approvalInputSource?: ApprovalInputSource;
}>;

export function ImportControlRoomRoute({ runtimeInput, hostCallbacks: injectedHostCallbacks }: { runtimeInput: RuntimeInput; hostCallbacks?: OperatorImportHostCallbacks }) {
  const search = useSearchParams();
  const importRunId = search.get("import_run_id") ?? undefined;
  const [attempt, setAttempt] = useState(0);
  const [runtime] = useState<OperatorRuntimeConfig | null>(() => {
    try { return parseOperatorRuntimeConfig(runtimeInput); } catch { return null; }
  });
  const [bootstrap, setBootstrap] = useState<BootstrapResult | null>(null);
  const [scope, setScope] = useState<{ storeId: string; outletId: string } | null>(null);
  const hostCallbacks = useMemo(() => injectedHostCallbacks ?? readHostCallbacks(), [injectedHostCallbacks]);
  const sessionTransport = useMemo(() => {
    if (!runtime) return null;
    let client: ReturnType<typeof createOperatorDashboardApiClient>;
    const proofSource = hostCallbacks.deviceBindingProofSource ?? (
      runtime.authMode === "cookie"
        ? (signal?: AbortSignal) => ensureOperatorDeviceBindingProof(client, runtime.apiOrigin, signal)
        : missingDeviceBindingProofSource
    );
    client = createOperatorDashboardApiClient({
      baseUrl: runtime.apiOrigin,
      authMode: runtime.authMode,
      authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
      deviceBindingProof: proofSource
    });
    return { api: client, proofSource };
  }, [hostCallbacks.deviceBindingProofSource, runtime]);
  const mappingProfileReviewPort = useMemo(() => runtime && sessionTransport ? createMappingProfileReviewClient({
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
    deviceBindingProof: sessionTransport.proofSource
  }) : null, [runtime, sessionTransport]);
  const sourceSkuPreviewPort = useMemo(() => runtime && sessionTransport ? createSourceSkuPreviewClient({
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
    deviceBindingProof: sessionTransport.proofSource
  }) : null, [runtime, sessionTransport]);
  const api = sessionTransport?.api ?? null;
  const adapter = useMemo(() => api && scope && runtime ? createImportControlRoomAdapter(api, { scope, uploadStorageOrigins: runtime.uploadStorageOrigins, production: runtime.production, sourceTransfer: async (target, source, input) => { await transferPresignedPost({ target, source, declaredSizeBytes: input.sizeBytes, declaredContentType: input.contentType, declaredSha256: input.sha256, allowedOrigins: runtime.uploadStorageOrigins, production: runtime.production, signal: input.signal }); } }) : undefined, [api, runtime, scope]);

  useEffect(() => {
    if (!runtime || !api || !sessionTransport) return;
    setBootstrap(null);
    setScope(null);
    const lifecycle = new AbortController();
    void bootstrapOwnerImport(api, sessionTransport.proofSource, lifecycle.signal)
      .then((value) => {
        if (lifecycle.signal.aborted) return;
        setBootstrap(value.bootstrap);
        setScope("scope" in value ? value.scope : null);
      })
      .catch((error) => { if (!isAbortError(error) && !lifecycle.signal.aborted) setBootstrap({ ok: false, failure: { code: "dependency_unready", retryable: true } }); });
    return () => { lifecycle.abort(); };
  }, [api, runtime, sessionTransport, attempt]);

  if (!runtime) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Workspace configuration is unavailable.</h1><p>The deployment has not provided a valid API and upload-storage origin allowlist. No protected call was made.</p></section>;
  if (!bootstrap) return <section className="boundary-message" aria-live="polite"><p className="eyebrow">Operator imports</p><h1>Confirming protected session</h1><p>Device binding and tenant membership are checked before import state is requested.</p><div className="loading-line" /></section>;
  if (!bootstrap.ok) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Operator access is unavailable.</h1><p>{bootstrap.failure.code === "capability_denied" ? "This identity does not have the import-control-room capability." : "The protected session could not be confirmed."}</p><button type="button" onClick={() => setAttempt((value) => value + 1)}>Retry session</button></section>;
  if (!adapter || !scope || !mappingProfileReviewPort || !sourceSkuPreviewPort) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Import transport is unavailable.</h1><p>The protected clients could not be composed. No import state was changed.</p></section>;
  return <ConnectedImportControlRoom adapter={adapter} mappingProfileReviewPort={mappingProfileReviewPort} sourceSkuPreviewPort={sourceSkuPreviewPort} session={bootstrap.session} scope={scope} importRunId={importRunId} hostCallbacks={hostCallbacks} />;
}

function ConnectedImportControlRoom(props: {
  adapter: ImportControlRoomPort;
  mappingProfileReviewPort: MappingProfileReviewPort;
  sourceSkuPreviewPort: SourceSkuPreviewPort;
  session: OperatorSession;
  scope: Readonly<{ storeId: string; outletId: string }>;
  importRunId?: string;
  hostCallbacks: OperatorImportHostCallbacks;
}) {
  const lifecycle = useMemo(() => new AbortController(), [props.adapter, props.mappingProfileReviewPort, props.sourceSkuPreviewPort, props.session, props.scope.storeId, props.scope.outletId, props.importRunId]);
  const [mappingSample, setMappingSample] = useState<MappingSample | null>(null);
  const [sourceSkuRows, setSourceSkuRows] = useState<readonly SourceSkuPreviewInputRow[]>([]);
  const [mappingReviewState, setMappingReviewState] = useState<MappingProfileReviewViewState>({});
  const [sourceSkuPreviewState, setSourceSkuPreviewState] = useState<SourceSkuPreviewViewState>({});
  const stepUpCoordinator = useMemo(
    () => props.hostCallbacks.stepUpProofEvidenceSource
      ? createOperatorStepUpCoordinator(props.session, props.hostCallbacks.stepUpProofEvidenceSource)
      : undefined,
    [props.hostCallbacks.stepUpProofEvidenceSource, props.session]
  );
  const controller = useMemo(() => new ImportControlRoomController(
    props.adapter,
    props.session,
    props.scope,
    props.session.facts.deviceBindingId,
    {
      ...(props.importRunId ? { initial: { importRunId: props.importRunId } } : {}),
      ...(stepUpCoordinator ? { stepUpCoordinator } : {}),
      ...(props.hostCallbacks.approvalInputSource ? { approvalInputSource: props.hostCallbacks.approvalInputSource } : {}),
      signal: lifecycle.signal
    }
  ), [lifecycle, props.adapter, props.session, props.scope.storeId, props.scope.outletId, props.importRunId, props.hostCallbacks.approvalInputSource, stepUpCoordinator]);
  const model = useSyncExternalStore(controller.subscribe, controller.snapshot, controller.snapshot);

  useEffect(() => {
    void controller.dispatch({ type: "refresh" });
    return () => { controller.dispose(); lifecycle.abort(); };
  }, [controller, lifecycle]);

  function rememberMappingSample(sample: MappingSample, rows: readonly SourceSkuPreviewInputRow[] = []) {
    setMappingSample(sample);
    setSourceSkuRows(rows);
    setMappingReviewState({});
    setSourceSkuPreviewState({});
  }

  async function reviewMapping(aiSampleDisclosureAcknowledged: boolean) {
    if (!mappingSample || lifecycle.signal.aborted) {
      setMappingReviewState({ problem: { code: "mapping.sample_unavailable", title: "Choose and upload the detected inventory table before reviewing its mapping.", retryable: false } });
      return;
    }
    setMappingReviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.mappingProfileReviewPort.propose({
      scope: props.scope,
      sample: mappingSample,
      aiSampleDisclosureAcknowledged,
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setMappingReviewState({ problem: result.problem });
      return;
    }
    setMappingReviewState({ proposal: result.data });
  }

  async function confirmMapping(sourceProductIdentity: string, mappings: readonly MappingDecision[]) {
    const proposal = mappingReviewState.proposal;
    if (!proposal || lifecycle.signal.aborted) return;
    setMappingReviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.mappingProfileReviewPort.confirm({
      scope: props.scope,
      proposalId: proposal.proposalId,
      humanConfirmed: true,
      sourceProductIdentity,
      mappings,
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setMappingReviewState({ proposal, problem: result.problem });
      return;
    }
    setMappingReviewState({ proposal, confirmed: result.data });
  }

  async function previewSourceSkus() {
    const profile = mappingReviewState.confirmed;
    if (!profile || sourceSkuRows.length === 0 || lifecycle.signal.aborted) {
      setSourceSkuPreviewState({ problem: { code: "source_sku.rows_unavailable", title: "Choose and upload the detected inventory table before previewing Source SKUs.", retryable: false } });
      return;
    }
    setSourceSkuPreviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.sourceSkuPreviewPort.preview({
      scope: props.scope,
      mappingProfileId: profile.mappingProfileId,
      rows: sourceSkuRows,
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setSourceSkuPreviewState({ problem: result.problem });
      return;
    }
    setSourceSkuPreviewState({ data: result.data });
  }

  return <ImportControlRoomView
    model={model}
    onIntent={(intent) => { void controller.dispatch(intent); }}
    mappingProfileReview={{
      state: mappingReviewState,
      onSample: (sample) => rememberMappingSample(sample),
      onRows: setSourceSkuRows,
      onReview: (acknowledged) => { void reviewMapping(acknowledged); },
      onConfirm: (sourceProductIdentity, mappings) => { void confirmMapping(sourceProductIdentity, mappings); }
    }}
    sourceSkuPreview={{
      enabled: sourceSkuRows.length > 0,
      state: sourceSkuPreviewState,
      onPreview: () => { void previewSourceSkus(); }
    }}
  />;
}

function readHostCallbacks(): OperatorImportHostCallbacks {
  const host = (globalThis as { __ZAPNA_OPERATOR_IMPORT_HOST__?: unknown }).__ZAPNA_OPERATOR_IMPORT_HOST__;
  if (!isRecord(host)) return {};
  return {
    ...(typeof host.deviceBindingProofSource === "function" ? { deviceBindingProofSource: host.deviceBindingProofSource as DeviceBindingProofSource } : {}),
    ...(typeof host.stepUpProofEvidenceSource === "function" ? { stepUpProofEvidenceSource: host.stepUpProofEvidenceSource as StepUpProofEvidenceSource } : {}),
    ...(typeof host.approvalInputSource === "function" ? { approvalInputSource: host.approvalInputSource as ApprovalInputSource } : {})
  };
}

async function missingDeviceBindingProofSource(): Promise<string> {
  throw new Error("device_binding_proof_source_missing");
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}
