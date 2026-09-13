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
import { createSourceSkuPreviewClient, type SourceSkuPreviewPort, type SourceSkuPreviewViewState } from "./source-sku-preview";
import {
  createCatalogEnrichmentClient,
  type CatalogEnrichmentAttentionReview,
  type CatalogEnrichmentViewState,
} from "./catalog-enrichment";
import { CatalogEnrichmentPanel } from "./catalog-enrichment-panel";
import { createCatalogPublicationClient, type CatalogPublicationViewState } from "./catalog-publication";
import { CatalogPublicationPanel } from "./catalog-publication-panel";

type RuntimeInput = Readonly<{ apiOrigin?: unknown; authMode?: unknown; uploadStorageOrigins?: unknown; production?: unknown }>;
export type OperatorImportHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
  stepUpProofEvidenceSource?: StepUpProofEvidenceSource;
  approvalInputSource?: ApprovalInputSource;
}>;

export function ImportControlRoomRoute({ runtimeInput, hostCallbacks: injectedHostCallbacks }: { runtimeInput: RuntimeInput; hostCallbacks?: OperatorImportHostCallbacks }) {
  const search = useSearchParams();
  const importRunId = search.get("import_run_id") ?? undefined;
  const parseRunId = search.get("parse_run_id") ?? undefined;
  const parseRunVersionValue = search.get("parse_run_version");
  const parseRunVersion = parseRunVersionValue && /^\d+$/.test(parseRunVersionValue) && Number(parseRunVersionValue) > 0
    ? Number(parseRunVersionValue)
    : undefined;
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
  const catalogEnrichmentPort = useMemo(() => runtime && sessionTransport ? createCatalogEnrichmentClient({
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
    deviceBindingProof: sessionTransport.proofSource
  }) : null, [runtime, sessionTransport]);
  const catalogPublicationPort = useMemo(() => runtime && sessionTransport ? createCatalogPublicationClient({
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
  if (!adapter || !scope || !mappingProfileReviewPort || !sourceSkuPreviewPort || !catalogEnrichmentPort || !catalogPublicationPort) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Import transport is unavailable.</h1><p>The protected clients could not be composed. No import state was changed.</p></section>;
  return <ConnectedImportControlRoom adapter={adapter} mappingProfileReviewPort={mappingProfileReviewPort} sourceSkuPreviewPort={sourceSkuPreviewPort} catalogEnrichmentPort={catalogEnrichmentPort} catalogPublicationPort={catalogPublicationPort} session={bootstrap.session} scope={scope} importRunId={importRunId} parseRunId={parseRunId} parseRunVersion={parseRunVersion} hostCallbacks={hostCallbacks} />;
}

function ConnectedImportControlRoom(props: {
  adapter: ImportControlRoomPort;
  mappingProfileReviewPort: MappingProfileReviewPort;
  sourceSkuPreviewPort: SourceSkuPreviewPort;
  catalogEnrichmentPort: ReturnType<typeof createCatalogEnrichmentClient>;
  catalogPublicationPort: ReturnType<typeof createCatalogPublicationClient>;
  session: OperatorSession;
  scope: Readonly<{ storeId: string; outletId: string }>;
  importRunId?: string;
  parseRunId?: string;
  parseRunVersion?: number;
  hostCallbacks: OperatorImportHostCallbacks;
}) {
  const lifecycle = useMemo(() => new AbortController(), [props.adapter, props.mappingProfileReviewPort, props.sourceSkuPreviewPort, props.catalogEnrichmentPort, props.catalogPublicationPort, props.session, props.scope.storeId, props.scope.outletId, props.importRunId, props.parseRunId, props.parseRunVersion]);
  const [mappingSample, setMappingSample] = useState<MappingSample | null>(null);
  const [savedMappingDraftKey, setSavedMappingDraftKey] = useState<string | null>(null);
  const [draftSaveAttempt, setDraftSaveAttempt] = useState(0);
  const [mappingReviewState, setMappingReviewState] = useState<MappingProfileReviewViewState>({});
  const [resumeAttempt, setResumeAttempt] = useState(0);
  const [sourceSkuPreviewState, setSourceSkuPreviewState] = useState<SourceSkuPreviewViewState>({});
  const [catalogEnrichmentState, setCatalogEnrichmentState] = useState<CatalogEnrichmentViewState>({});
  const [catalogPublicationState, setCatalogPublicationState] = useState<CatalogPublicationViewState>({});
  const [reviewingAttention, setReviewingAttention] = useState(false);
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
      ...((props.importRunId || (props.parseRunId && props.parseRunVersion)) ? {
        initial: {
          ...(props.importRunId ? { importRunId: props.importRunId } : {}),
          ...(props.parseRunId && props.parseRunVersion ? { parseRunId: props.parseRunId, parseRunVersion: props.parseRunVersion } : {}),
        },
      } : {}),
      ...(stepUpCoordinator ? { stepUpCoordinator } : {}),
      ...(props.hostCallbacks.approvalInputSource ? { approvalInputSource: props.hostCallbacks.approvalInputSource } : {}),
      signal: lifecycle.signal
    }
  ), [lifecycle, props.adapter, props.session, props.scope.storeId, props.scope.outletId, props.importRunId, props.parseRunId, props.parseRunVersion, props.hostCallbacks.approvalInputSource, stepUpCoordinator]);
  const model = useSyncExternalStore(controller.subscribe, controller.snapshot, controller.snapshot);

  useEffect(() => {
    void controller.dispatch({ type: "refresh" });
    return () => { controller.dispose(); lifecycle.abort(); };
  }, [controller, lifecycle]);

  useEffect(() => {
    if (typeof window === "undefined" || !model.parseRunId || !model.parseRunVersion) return;
    const current = new URL(window.location.href);
    let changed = false;
    const setCoordinate = (name: string, value: string) => {
      if (current.searchParams.get(name) === value) return;
      current.searchParams.set(name, value);
      changed = true;
    };
    setCoordinate("parse_run_id", model.parseRunId);
    setCoordinate("parse_run_version", String(model.parseRunVersion));
    if (model.importRunId) setCoordinate("import_run_id", model.importRunId);
    if (changed) window.history.replaceState(window.history.state, "", `${current.pathname}${current.search}${current.hash}`);
  }, [model.importRunId, model.parseRunId, model.parseRunVersion]);

  useEffect(() => {
    if (!model.parseRunId || !model.parseRunVersion || lifecycle.signal.aborted) return;
    let active = true;
    void (async () => {
      const resumed = await props.mappingProfileReviewPort.resume({
        scope: props.scope,
        parseRunId: model.parseRunId!,
        parseRunVersion: model.parseRunVersion!,
        signal: lifecycle.signal,
      });
      if (!active || lifecycle.signal.aborted) return;
      if (!resumed.ok) {
        setMappingReviewState((current) => ({ ...current, problem: resumed.problem }));
        return;
      }
      if (!resumed.data) return;

      const restored = resumed.data;
      if (restored.mappingDraft && !restored.mappingProposal && !restored.mappingProfile) {
        setMappingSample(restored.mappingDraft);
        setSavedMappingDraftKey(`${restored.parseRunId}:${restored.parseRunVersion}`);
      }
      const restoredEnrichmentNeedsRetry = Boolean(
        !restored.enrichmentProposal &&
        restored.enrichmentProgress &&
        restored.enrichmentProgress.failedBatches > 0
      );
      setMappingReviewState({
        ...(restored.mappingProposal ? { proposal: restored.mappingProposal } : {}),
        ...(restored.mappingProfile ? { confirmed: restored.mappingProfile } : {}),
      });
      setCatalogEnrichmentState({
        ...(restored.enrichmentProposal ? { proposal: restored.enrichmentProposal } : {}),
        ...(restored.enrichmentReview ? { accepted: restored.enrichmentReview } : {}),
        ...(restored.enrichmentProgress ? { progress: restored.enrichmentProgress } : {}),
        ...(restoredEnrichmentNeedsRetry && restored.enrichmentProgress ? {
          problem: {
            code: "catalog.enrichment_retry_required",
            title: "Some catalog preparation work needs another try.",
            retryable: true,
            progress: restored.enrichmentProgress,
          },
        } : {}),
      });
      resetPublicationReview();

      if (!restored.mappingProfile) {
        setSourceSkuPreviewState({});
        return;
      }
      const preview = await props.sourceSkuPreviewPort.preview({
        scope: props.scope,
        mappingProfileId: restored.mappingProfile.mappingProfileId,
        parseRunId: restored.parseRunId,
        parseRunVersion: restored.parseRunVersion,
        pageSize: 100,
        signal: lifecycle.signal,
      });
      if (!active || lifecycle.signal.aborted) return;
      setSourceSkuPreviewState(preview.ok ? { data: preview.data } : { problem: preview.problem });

      if (restored.currentPublication && restored.mappingProfile && restored.enrichmentReview) {
        const publication = await props.catalogPublicationPort.preview({
          scope: props.scope,
          mappingProfileId: restored.mappingProfile.mappingProfileId,
          parseRunId: restored.parseRunId,
          parseRunVersion: restored.parseRunVersion,
          enrichmentReviewId: restored.enrichmentReview.enrichmentReviewId,
          signal: lifecycle.signal,
        });
        if (!active || lifecycle.signal.aborted) return;
        if (!publication.ok) {
          setCatalogPublicationState({ problem: publication.problem });
        } else {
          setCatalogPublicationState({
            preview: publication.data,
            ...(publication.data.importId === restored.currentPublication.importId
              ? { applied: { importId: restored.currentPublication.importId } }
              : {}),
          });
        }
      }

      if (
        preview.ok &&
        !restored.enrichmentProposal &&
        restored.enrichmentProgress &&
        restored.enrichmentProgress.failedBatches === 0
      ) {
        setCatalogEnrichmentState({ progress: restored.enrichmentProgress, busy: true });
        const continued = await props.catalogEnrichmentPort.propose({
          scope: props.scope,
          mappingProfileId: restored.mappingProfile.mappingProfileId,
          parseRunId: restored.parseRunId,
          parseRunVersion: restored.parseRunVersion,
          onProgress: (progress) => {
            if (!active || lifecycle.signal.aborted) return;
            setCatalogEnrichmentState({ progress, busy: true });
          },
          signal: lifecycle.signal,
        });
        if (!active || lifecycle.signal.aborted) return;
        if (!continued.ok) {
          setCatalogEnrichmentState({
            progress: continued.problem.progress ?? restored.enrichmentProgress,
            problem: continued.problem,
          });
        } else {
          setCatalogEnrichmentState({
            proposal: continued.data,
            ...(continued.data.progress ? { progress: continued.data.progress } : {}),
          });
        }
      }
    })();
    return () => { active = false; };
  }, [lifecycle, model.parseRunId, model.parseRunVersion, props.catalogEnrichmentPort, props.catalogPublicationPort, props.mappingProfileReviewPort, props.scope, props.sourceSkuPreviewPort, resumeAttempt]);

  useEffect(() => {
    if (!mappingSample || !model.parseRunId || !model.parseRunVersion || mappingReviewState.proposal || mappingReviewState.confirmed || lifecycle.signal.aborted) return;
    const draftKey = `${model.parseRunId}:${model.parseRunVersion}`;
    if (savedMappingDraftKey === draftKey) return;
    let active = true;
    setMappingReviewState((current) => ({ ...current, savingDraft: true, draftSaveFailed: false, busy: true, problem: undefined }));
    void props.mappingProfileReviewPort.saveDraft({
      scope: props.scope,
      sample: mappingSample,
      parseRunId: model.parseRunId,
      parseRunVersion: model.parseRunVersion,
      signal: lifecycle.signal,
    }).then((result) => {
      if (!active || lifecycle.signal.aborted) return;
      if (!result.ok) {
        setMappingReviewState((current) => ({ ...current, savingDraft: false, draftSaveFailed: true, busy: false, problem: result.problem }));
        return;
      }
      setSavedMappingDraftKey(draftKey);
      setMappingReviewState((current) => ({ ...current, savingDraft: false, draftSaveFailed: false, busy: false, problem: undefined }));
    }).catch((error) => {
      if (!active || lifecycle.signal.aborted || isAbortError(error)) return;
      setMappingReviewState((current) => ({ ...current, savingDraft: false, draftSaveFailed: true, busy: false, problem: { code: "system.dependency_unready", title: "The detected table choice could not be saved yet.", retryable: true } }));
    });
    return () => { active = false; };
  }, [draftSaveAttempt, lifecycle, mappingReviewState.confirmed, mappingReviewState.proposal, mappingSample, model.parseRunId, model.parseRunVersion, props.mappingProfileReviewPort, props.scope, savedMappingDraftKey]);

  function resetPublicationReview() {
    setCatalogPublicationState({});
  }

  function rememberMappingSample(sample: MappingSample) {
    setMappingSample(sample);
    setSavedMappingDraftKey(null);
    setDraftSaveAttempt(0);
    setMappingReviewState({});
    setSourceSkuPreviewState({});
    setCatalogEnrichmentState({});
    resetPublicationReview();
  }

  async function reviewMapping(aiSampleDisclosureAcknowledged: boolean) {
    const draftKey = model.parseRunId && model.parseRunVersion ? `${model.parseRunId}:${model.parseRunVersion}` : null;
    if (!mappingSample || !model.parseRunId || !model.parseRunVersion || draftKey !== savedMappingDraftKey || lifecycle.signal.aborted) {
      setMappingReviewState({ problem: { code: "mapping.sample_unavailable", title: "Choose and upload the detected inventory table before reviewing its mapping.", retryable: false } });
      return;
    }
    setMappingReviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.mappingProfileReviewPort.propose({
      scope: props.scope,
      sample: mappingSample,
      parseRunId: model.parseRunId,
      parseRunVersion: model.parseRunVersion,
      aiSampleDisclosureAcknowledged,
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setMappingReviewState({ problem: result.problem });
      return;
    }
    setSourceSkuPreviewState({});
    setCatalogEnrichmentState({});
    resetPublicationReview();
    if (result.data.kind === "reused_profile") {
      setMappingSample(null);
      setMappingReviewState({ confirmed: result.data.profile });
      return;
    }
    setMappingSample(null);
    setMappingReviewState({ proposal: result.data.proposal });
  }

  async function confirmMapping(mappings: readonly MappingDecision[]) {
    const proposal = mappingReviewState.proposal;
    if (!proposal || lifecycle.signal.aborted) return;
    setMappingReviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.mappingProfileReviewPort.confirm({
      scope: props.scope,
      proposalId: proposal.proposalId,
      humanConfirmed: true,
      mappings,
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setMappingReviewState({ proposal, problem: result.problem });
      return;
    }
    setSourceSkuPreviewState({});
    setCatalogEnrichmentState({});
    resetPublicationReview();
    setMappingReviewState({ proposal, confirmed: result.data });
  }

  async function previewSourceSkus(cursor?: string) {
    const profile = mappingReviewState.confirmed;
    if (!profile || !model.parseRunId || !model.parseRunVersion || lifecycle.signal.aborted) {
      setSourceSkuPreviewState({ problem: { code: "source_sku.parse_run_unavailable", title: "Refresh the staged inventory before previewing Source SKUs.", retryable: true } });
      return;
    }
    setSourceSkuPreviewState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.sourceSkuPreviewPort.preview({
      scope: props.scope,
      mappingProfileId: profile.mappingProfileId,
      parseRunId: model.parseRunId,
      parseRunVersion: model.parseRunVersion,
      pageSize: 100,
      ...(cursor ? { cursor } : {}),
      signal: lifecycle.signal
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setSourceSkuPreviewState({ problem: result.problem });
      return;
    }
    if (!cursor) {
      setCatalogEnrichmentState({});
      resetPublicationReview();
    }
    setSourceSkuPreviewState({ data: result.data });
  }

  async function reviewCatalogEnrichment() {
    const profile = mappingReviewState.confirmed;
    if (!profile || !sourceSkuPreviewState.data || !model.parseRunId || !model.parseRunVersion || lifecycle.signal.aborted) {
      setCatalogEnrichmentState({ problem: { code: "catalog.enrichment_source_unavailable", title: "Preview the validated Source SKUs before reviewing customer names and categories.", retryable: true } });
      return;
    }
    setCatalogEnrichmentState((current) => ({ ...current, busy: true, problem: undefined }));
    resetPublicationReview();
    const result = await props.catalogEnrichmentPort.propose({
      scope: props.scope,
      mappingProfileId: profile.mappingProfileId,
      parseRunId: model.parseRunId,
      parseRunVersion: model.parseRunVersion,
      onProgress: (progress) => {
        if (lifecycle.signal.aborted) return;
        setCatalogEnrichmentState((current) => ({ ...current, busy: true, problem: undefined, progress }));
      },
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      if (result.problem.mappingReviewRequired) {
        setMappingReviewState({ problem: result.problem });
        setSourceSkuPreviewState({});
        setCatalogEnrichmentState({});
        return;
      }
      setCatalogEnrichmentState({
        problem: result.problem,
        ...(result.problem.progress ? { progress: result.problem.progress } : {}),
      });
      return;
    }
    setCatalogEnrichmentState({
      proposal: result.data,
      ...(result.data.progress ? { progress: result.data.progress } : {}),
    });
  }

  async function acceptCatalogEnrichment() {
    const proposal = catalogEnrichmentState.proposal;
    if (!proposal || lifecycle.signal.aborted) return;
    setCatalogEnrichmentState((current) => ({ ...current, busy: true, problem: undefined }));
    resetPublicationReview();
    const result = await props.catalogEnrichmentPort.acceptReady({
      scope: props.scope,
      proposalId: proposal.proposalId,
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setCatalogEnrichmentState({ proposal, problem: result.problem });
      return;
    }
    setCatalogEnrichmentState({ proposal, accepted: result.data });
    setReviewingAttention(false);
  }

  async function reviewCatalogEnrichmentAttention(review: CatalogEnrichmentAttentionReview) {
    const proposal = catalogEnrichmentState.proposal;
    if (!proposal || lifecycle.signal.aborted) return;
    setCatalogEnrichmentState((current) => ({ ...current, busy: true, problem: undefined, accepted: undefined }));
    resetPublicationReview();
    const result = await props.catalogEnrichmentPort.reviewAttention({
      scope: props.scope,
      proposalId: proposal.proposalId,
      review,
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setCatalogEnrichmentState({ proposal, problem: result.problem });
      return;
    }
    setCatalogEnrichmentState({ proposal: result.data });
  }

  async function previewCatalogPublication() {
    const profile = mappingReviewState.confirmed;
    const accepted = catalogEnrichmentState.accepted;
    if (!profile || !accepted || !model.parseRunId || !model.parseRunVersion || lifecycle.signal.aborted) {
      setCatalogPublicationState({ problem: { code: "catalog.preview_source_unavailable", title: "Finish the catalog review before previewing import changes.", retryable: true } });
      return;
    }
    setCatalogPublicationState((current) => ({ ...current, busy: true, problem: undefined, applied: undefined, rollback: undefined }));
    const result = await props.catalogPublicationPort.preview({
      scope: props.scope,
      mappingProfileId: profile.mappingProfileId,
      parseRunId: model.parseRunId,
      parseRunVersion: model.parseRunVersion,
      enrichmentReviewId: accepted.enrichmentReviewId,
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      if (result.problem.mappingReviewRequired) {
        setMappingReviewState({ problem: result.problem });
        setSourceSkuPreviewState({});
        setCatalogEnrichmentState({});
        setCatalogPublicationState({});
        return;
      }
      setCatalogPublicationState({ problem: result.problem });
      return;
    }
    setCatalogPublicationState({ preview: result.data });
  }

  async function applyCatalogPublication() {
    const preview = catalogPublicationState.preview;
    const accepted = catalogEnrichmentState.accepted;
    if (!preview || !accepted || lifecycle.signal.aborted) return;
    setCatalogPublicationState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.catalogPublicationPort.apply({
      scope: props.scope,
      preview,
      enrichmentReviewId: accepted.enrichmentReviewId,
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setCatalogPublicationState({ preview, problem: result.problem });
      return;
    }
    setCatalogPublicationState({ preview, applied: result.data });
  }

  async function rollbackCatalogPublication() {
    const preview = catalogPublicationState.preview;
    const applied = catalogPublicationState.applied;
    if (!preview || !applied || lifecycle.signal.aborted) return;
    setCatalogPublicationState((current) => ({ ...current, busy: true, problem: undefined }));
    const result = await props.catalogPublicationPort.rollback({
      scope: props.scope,
      importId: applied.importId,
      signal: lifecycle.signal,
    });
    if (lifecycle.signal.aborted) return;
    if (!result.ok) {
      setCatalogPublicationState({ preview, applied, problem: result.problem });
      return;
    }
    setCatalogPublicationState({ preview, applied, rollback: result.data });
  }

  return <>
    <ImportControlRoomView
      model={model}
      setupStage={reviewingAttention ? "approval" : catalogEnrichmentState.accepted ? "publish" : catalogEnrichmentState.proposal ? "approval" : mappingReviewState.confirmed ? "validation" : undefined}
      onIntent={(intent) => {
        if (intent.type === "refresh") setResumeAttempt((attempt) => attempt + 1);
        void controller.dispatch(intent);
      }}
      mappingProfileReview={{
        state: mappingReviewState,
        onSample: rememberMappingSample,
        onReview: (acknowledged) => { void reviewMapping(acknowledged); },
        onRetryDraft: () => setDraftSaveAttempt((attempt) => attempt + 1),
        onConfirm: (mappings) => { void confirmMapping(mappings); }
      }}
      sourceSkuPreview={{
        enabled: Boolean(model.parseRunId && model.parseRunVersion),
        state: sourceSkuPreviewState,
        onPreview: (cursor?: string) => { void previewSourceSkus(cursor); }
      }}
    >
    {mappingReviewState.confirmed && sourceSkuPreviewState.data ? <>
      {!catalogEnrichmentState.accepted || reviewingAttention ? <CatalogEnrichmentPanel
        enabled={Boolean(model.parseRunId && model.parseRunVersion)}
        state={catalogEnrichmentState}
        onReview={() => { void reviewCatalogEnrichment(); }}
        onAcceptReady={() => { void acceptCatalogEnrichment(); }}
        onReviewAttention={(review) => { void reviewCatalogEnrichmentAttention(review); }}
      /> : null}
      {catalogEnrichmentState.accepted && !reviewingAttention ? <><CatalogPublicationPanel
        enabled={Boolean(model.parseRunId && model.parseRunVersion)}
        state={catalogPublicationState}
        onPreview={() => { void previewCatalogPublication(); }}
        onApply={() => { void applyCatalogPublication(); }}
        onRollback={() => { void rollbackCatalogPublication(); }}
      /><button type="button" className="secondary-button" disabled={catalogPublicationState.busy} onClick={() => setReviewingAttention(true)}>{catalogPublicationState.applied ? "Review remaining products" : "Back to product review"}</button></> : null}
      {reviewingAttention && catalogEnrichmentState.accepted ? <button type="button" className="secondary-button" onClick={() => setReviewingAttention(false)}>Return to customer preview</button> : null}
    </> : null}
    </ImportControlRoomView>
  </>;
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
