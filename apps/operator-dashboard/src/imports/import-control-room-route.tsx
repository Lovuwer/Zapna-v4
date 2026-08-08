"use client";

import React from "react";
import { useEffect, useMemo, useRef, useState, useSyncExternalStore } from "react";
import { useSearchParams } from "next/navigation";
import { createOperatorDashboardApiClient } from "../api-client";
import { parseOperatorRuntimeConfig, type OperatorRuntimeConfig } from "../config/operator-runtime-config";
import { bootstrapOperatorSession, type BootstrapResult, type DeviceBindingProofSource, type OperatorSession } from "../auth/operator-session-bootstrap";
import { createOperatorStepUpCoordinator, type StepUpProofEvidenceSource } from "../auth/operator-step-up-coordinator";
import { createImportControlRoomAdapter } from "./import-control-room-adapter";
import { transferPresignedPost } from "./presigned-post-transfer";
import { ImportControlRoomController, type ApprovalInputSource } from "./import-control-room-controller";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomPort } from "./import-control-room-port";

type RuntimeInput = Readonly<{ apiOrigin?: unknown; authMode?: unknown; uploadStorageOrigins?: unknown; production?: unknown; storeId?: unknown; outletId?: unknown }>;
export type OperatorImportHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
  stepUpProofEvidenceSource?: StepUpProofEvidenceSource;
  approvalInputSource?: ApprovalInputSource;
}>;

export function ImportControlRoomRoute({ runtimeInput, hostCallbacks: injectedHostCallbacks }: { runtimeInput: RuntimeInput; hostCallbacks?: OperatorImportHostCallbacks }) {
  const search = useSearchParams();
  const importRunId = search.get("import_run_id") ?? undefined;
  const [attempt, setAttempt] = useState(0);
  const [runtime, setRuntime] = useState<OperatorRuntimeConfig | null>(() => {
    try { return parseOperatorRuntimeConfig(runtimeInput); } catch { return null; }
  });
  const [bootstrap, setBootstrap] = useState<BootstrapResult | null>(null);
  const [scope, setScope] = useState<{ storeId: string; outletId: string } | null>(null);
  const hostCallbacks = useMemo(() => injectedHostCallbacks ?? readHostCallbacks(), [injectedHostCallbacks]);
  const api = useMemo(() => runtime ? createOperatorDashboardApiClient({
    baseUrl: runtime.apiOrigin,
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? readHostAuthToken : undefined,
    deviceBindingProof: hostCallbacks.deviceBindingProofSource
  }) : null, [hostCallbacks.deviceBindingProofSource, runtime]);
  const adapter = useMemo(() => api && scope && runtime ? createImportControlRoomAdapter(api, { scope, uploadStorageOrigins: runtime.uploadStorageOrigins, production: runtime.production, sourceTransfer: async (target, source, input) => { await transferPresignedPost({ target, source, declaredSizeBytes: input.sizeBytes, declaredContentType: input.contentType, declaredSha256: input.sha256, allowedOrigins: runtime.uploadStorageOrigins, production: runtime.production, signal: input.signal }); } }) : undefined, [api, runtime, scope]);

  useEffect(() => {
    if (!runtime || !api) return;
    const configuredStore = typeof runtimeInput.storeId === "string" ? runtimeInput.storeId : undefined;
    const configuredOutlet = typeof runtimeInput.outletId === "string" ? runtimeInput.outletId : undefined;
    if (!configuredStore || !configuredOutlet) { setBootstrap({ ok: false, failure: { code: "dependency_unready", retryable: false } }); return; }
    setBootstrap(null);
    setScope({ storeId: configuredStore, outletId: configuredOutlet });
    const lifecycle = new AbortController();
    const proofSource = hostCallbacks.deviceBindingProofSource ?? missingDeviceBindingProofSource;
    void bootstrapOperatorSession(api, proofSource, { signal: lifecycle.signal })
      .then((value) => { if (!lifecycle.signal.aborted) setBootstrap(value); })
      .catch((error) => { if (!isAbortError(error) && !lifecycle.signal.aborted) setBootstrap({ ok: false, failure: { code: "dependency_unready", retryable: true } }); });
    return () => { lifecycle.abort(); };
  }, [api, runtime, attempt, hostCallbacks, runtimeInput.outletId, runtimeInput.storeId]);

  if (!runtime) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Workspace configuration is unavailable.</h1><p>The deployment has not provided a valid API and upload-storage origin allowlist. No protected call was made.</p></section>;
  if (!bootstrap) return <section className="boundary-message" aria-live="polite"><p className="eyebrow">Operator imports</p><h1>Confirming protected session</h1><p>Device binding and tenant membership are checked before import state is requested.</p><div className="loading-line" /></section>;
  if (!bootstrap.ok) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Operator access is unavailable.</h1><p>{bootstrap.failure.code === "capability_denied" ? "This identity does not have the import-control-room capability." : "The protected session could not be confirmed."}</p><button type="button" onClick={() => setAttempt((value) => value + 1)}>Retry session</button></section>;
  if (!adapter || !scope) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Import transport is unavailable.</h1><p>The protected generated client could not be composed. No import state was changed.</p></section>;
  return <ConnectedImportControlRoom adapter={adapter} session={bootstrap.session} scope={scope} importRunId={importRunId} hostCallbacks={hostCallbacks} />;
}

async function readHostAuthToken(): Promise<string | null> {
  const source = (globalThis as {
    __ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__?: () => Promise<unknown>;
  }).__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__;
  if (typeof source !== "function") return null;
  const token = await source();
  return typeof token === "string" && token.trim() !== "" ? token : null;
}

export function ConnectedImportControlRoom(props: {
  adapter: ImportControlRoomPort;
  session: OperatorSession;
  scope: Readonly<{ storeId: string; outletId: string }>;
  importRunId?: string;
  hostCallbacks: OperatorImportHostCallbacks;
}) {
  const lifecycle = useMemo(
    () => new AbortController(),
    [
      props.adapter,
      props.session,
      props.scope.storeId,
      props.scope.outletId,
      props.importRunId,
      props.hostCallbacks.stepUpProofEvidenceSource,
      props.hostCallbacks.approvalInputSource
    ]
  );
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
    if (!model.importRunId) return;
    const nextURL = bindImportRunURL(window.location.href, model.importRunId);
    if (nextURL) window.history.replaceState(window.history.state, "", nextURL);
  }, [model.importRunId]);
  const activeLease = useRef<{
    controller: ImportControlRoomController;
    lifecycle: AbortController;
    generation: symbol;
  } | null>(null);
  useEffect(() => {
    const generation = Symbol("operator-import-controller-lease");
    const previous = activeLease.current;
    if (previous && previous.controller !== controller) {
      previous.controller.dispose();
      previous.lifecycle.abort();
    }
    activeLease.current = { controller, lifecycle, generation };
    void controller.dispatch({ type: "refresh" });
    return () => {
      queueMicrotask(() => {
        if (activeLease.current?.generation !== generation) return;
        controller.dispose();
        lifecycle.abort();
        activeLease.current = null;
      });
    };
  }, [controller, lifecycle]);
  return <ImportControlRoomView model={model} onIntent={(intent) => controller.dispatch(intent)} />;
}

export function bindImportRunURL(currentURL: string, importRunId: string): string | undefined {
  if (!importRunId) return undefined;
  const target = new URL(currentURL);
  if (target.searchParams.get("import_run_id") === importRunId) return undefined;
  target.searchParams.set("import_run_id", importRunId);
  return `${target.pathname}${target.search}${target.hash}`;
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
