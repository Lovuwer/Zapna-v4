"use client";

import { useEffect, useMemo, useState, useSyncExternalStore } from "react";
import { useSearchParams } from "next/navigation";
import { createOperatorDashboardApiClient } from "../api-client";
import { parseOperatorRuntimeConfig, type OperatorRuntimeConfig } from "../config/operator-runtime-config";
import { bootstrapOperatorSession, type BootstrapResult } from "../auth/operator-session-bootstrap";
import { createImportControlRoomAdapter } from "./import-control-room-adapter";
import { transferPresignedPost } from "./presigned-post-transfer";
import { ImportControlRoomController } from "./import-control-room-controller";
import { ImportControlRoomView } from "./import-control-room-view";
import type { ImportControlRoomPort } from "./import-control-room-port";
import type { OperatorSession } from "../auth/operator-session-bootstrap";

type RuntimeInput = Readonly<{ apiOrigin?: unknown; authMode?: unknown; uploadStorageOrigins?: unknown; production?: unknown; storeId?: unknown; outletId?: unknown }>;

export function ImportControlRoomRoute({ runtimeInput }: { runtimeInput: RuntimeInput }) {
  const search = useSearchParams();
  const importRunId = search.get("import_run_id") ?? undefined;
  const [attempt, setAttempt] = useState(0);
  const [runtime, setRuntime] = useState<OperatorRuntimeConfig | null>(() => {
    try { return parseOperatorRuntimeConfig(runtimeInput); } catch { return null; }
  });
  const [bootstrap, setBootstrap] = useState<BootstrapResult | null>(null);
  const [scope, setScope] = useState<{ storeId: string; outletId: string } | null>(null);
  const api = useMemo(() => runtime ? createOperatorDashboardApiClient({
    baseUrl: runtime.apiOrigin,
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? readHostAuthToken : undefined
  }) : null, [runtime]);
  const adapter = useMemo(() => api && scope && runtime ? createImportControlRoomAdapter(api, { scope, uploadStorageOrigins: runtime.uploadStorageOrigins, production: runtime.production, sourceTransfer: async (target, source, input) => { await transferPresignedPost({ target, source, declaredSizeBytes: input.sizeBytes, declaredContentType: input.contentType, declaredSha256: input.sha256, allowedOrigins: runtime.uploadStorageOrigins, production: runtime.production, signal: input.signal }); } }) : undefined, [api, runtime, scope]);

  useEffect(() => {
    if (!runtime || !api) return;
    const configuredStore = typeof runtimeInput.storeId === "string" ? runtimeInput.storeId : undefined;
    const configuredOutlet = typeof runtimeInput.outletId === "string" ? runtimeInput.outletId : undefined;
    if (!configuredStore || !configuredOutlet) { setBootstrap({ ok: false, failure: { code: "dependency_unready", retryable: false } }); return; }
    setScope({ storeId: configuredStore, outletId: configuredOutlet });
    let cancelled = false;
    const proofSource = async () => {
      const proof = (globalThis as { __ZAPNA_DEVICE_BINDING_PROOF__?: unknown }).__ZAPNA_DEVICE_BINDING_PROOF__;
      if (typeof proof !== "string") throw new Error("device_binding_proof_missing");
      return proof;
    };
    void bootstrapOperatorSession(api, proofSource).then((value) => { if (!cancelled) setBootstrap(value); });
    return () => { cancelled = true; };
  }, [api, runtime, attempt]);

  if (!runtime) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Workspace configuration is unavailable.</h1><p>The deployment has not provided a valid API and upload-storage origin allowlist. No protected call was made.</p></section>;
  if (!bootstrap) return <section className="boundary-message" aria-live="polite"><p className="eyebrow">Operator imports</p><h1>Confirming protected session</h1><p>Device binding and tenant membership are checked before import state is requested.</p><div className="loading-line" /></section>;
  if (!bootstrap.ok) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Operator access is unavailable.</h1><p>{bootstrap.failure.code === "capability_denied" ? "This identity does not have the import-control-room capability." : "The protected session could not be confirmed."}</p><button type="button" onClick={() => setAttempt((value) => value + 1)}>Retry session</button></section>;
  if (!adapter || !scope) return <section className="boundary-message" role="alert"><p className="eyebrow">Operator imports</p><h1>Import transport is unavailable.</h1><p>The protected generated client could not be composed. No import state was changed.</p></section>;
  return <ConnectedImportControlRoom adapter={adapter} session={bootstrap.session} scope={scope} importRunId={importRunId} />;
}

async function readHostAuthToken(): Promise<string | null> {
  const source = (globalThis as {
    __ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__?: () => Promise<unknown>;
  }).__ZAPNA_OPERATOR_AUTH_TOKEN_SOURCE__;
  if (typeof source !== "function") return null;
  const token = await source();
  return typeof token === "string" && token.trim() !== "" ? token : null;
}

function ConnectedImportControlRoom(props: {
  adapter: ImportControlRoomPort;
  session: OperatorSession;
  scope: Readonly<{ storeId: string; outletId: string }>;
  importRunId?: string;
}) {
  const controller = useMemo(() => new ImportControlRoomController(
    props.adapter,
    props.session,
    props.scope,
    props.session.facts.deviceBindingId,
    props.importRunId ? { importRunId: props.importRunId } : {}
  ), [props.adapter, props.session, props.scope.storeId, props.scope.outletId, props.importRunId]);
  const model = useSyncExternalStore(controller.subscribe, controller.snapshot, controller.snapshot);
  useEffect(() => { void controller.dispatch({ type: "refresh" }); }, [controller]);
  return <ImportControlRoomView model={model} onIntent={(intent) => { void controller.dispatch(intent); }} />;
}
