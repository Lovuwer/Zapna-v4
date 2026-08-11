"use client";

import React, { useEffect, useMemo, useState } from "react";
import type { components } from "@zapna/api-client-ts";
import { createOperatorDashboardApiClient } from "../api-client";
import {
  bootstrapOperatorSession,
  type BootstrapResult,
  type DeviceBindingProofSource
} from "../auth/operator-session-bootstrap";
import { ensureOperatorDeviceBindingProof } from "../auth/operator-device-binding";
import { readOperatorAuthToken } from "../auth/operator-auth-token";
import {
  parseOperatorApiRuntimeConfig,
  type OperatorApiRuntimeConfig
} from "../config/operator-runtime-config";

type RuntimeInput = Readonly<{
  apiOrigin?: unknown;
  authMode?: unknown;
  production?: unknown;
}>;
type OperatorOrder = components["schemas"]["OrderProjectionResponse"];

export type OperatorOrderBoardHostCallbacks = Readonly<{
  deviceBindingProofSource?: DeviceBindingProofSource;
}>;

export type OperatorOrderBoardState =
  | Readonly<{ kind: "loading" }>
  | Readonly<{ kind: "empty" }>
  | Readonly<{ kind: "error"; message: string }>
  | Readonly<{ kind: "ready"; orders: readonly OperatorOrder[] }>;

export function OperatorOrderBoardRoute({
  runtimeInput,
  hostCallbacks: injectedHostCallbacks
}: {
  runtimeInput: RuntimeInput;
  hostCallbacks?: OperatorOrderBoardHostCallbacks;
}) {
  const [attempt, setAttempt] = useState(0);
  const [runtime] = useState<OperatorApiRuntimeConfig | null>(() => {
    try {
      return parseOperatorApiRuntimeConfig(runtimeInput);
    } catch {
      return null;
    }
  });
  const [bootstrap, setBootstrap] = useState<BootstrapResult | null>(null);
  const hostCallbacks = useMemo(
    () => injectedHostCallbacks ?? readHostCallbacks(),
    [injectedHostCallbacks]
  );
  const transport = useMemo(() => {
    if (!runtime) return null;
    let api: ReturnType<typeof createOperatorDashboardApiClient>;
    const proofSource = hostCallbacks.deviceBindingProofSource ?? (
      runtime.authMode === "cookie"
        ? (signal?: AbortSignal) => ensureOperatorDeviceBindingProof(api, runtime.apiOrigin, signal)
        : missingDeviceBindingProofSource
    );
    api = createOperatorDashboardApiClient({
      baseUrl: runtime.apiOrigin,
      authMode: runtime.authMode,
      authToken: runtime.authMode === "bearer" ? readOperatorAuthToken : undefined,
      deviceBindingProof: proofSource
    });
    return { api, proofSource };
  }, [hostCallbacks.deviceBindingProofSource, runtime]);

  useEffect(() => {
    if (!transport) return;
    const lifecycle = new AbortController();
    setBootstrap(null);
    void bootstrapOperatorSession(transport.api, transport.proofSource, {
      requiredCapabilities: ["operator.order.read"],
      signal: lifecycle.signal
    }).then((result) => {
      if (!lifecycle.signal.aborted) setBootstrap(result);
    }).catch((error) => {
      if (!lifecycle.signal.aborted && !isAbortError(error)) {
        setBootstrap({
          ok: false,
          failure: { code: "dependency_unready", retryable: true }
        });
      }
    });
    return () => lifecycle.abort();
  }, [attempt, transport]);

  if (!runtime) {
    return <Boundary
      heading="Order workspace configuration is unavailable."
      copy="The deployment has not provided a valid operator API origin and authentication mode. No order request was made."
    />;
  }
  if (!bootstrap) {
    return <Boundary
      heading="Confirming protected session"
      copy="Device binding, tenant membership, and order-read capability are checked before persisted orders are requested."
      loading
    />;
  }
  if (!bootstrap.ok) {
    return <Boundary
      heading="Operator order access is unavailable."
      copy={bootstrap.failure.code === "capability_denied"
        ? "This identity does not have permission to read supermarket orders."
        : "The protected operator session could not be confirmed."}
      onRetry={bootstrap.failure.retryable ? () => setAttempt((value) => value + 1) : undefined}
    />;
  }
  if (!transport) {
    return <Boundary
      heading="Order transport is unavailable."
      copy="The protected generated client could not be composed. No order state was inferred."
    />;
  }
  return <ConnectedOperatorOrderBoard api={transport.api} />;
}

function ConnectedOperatorOrderBoard({
  api
}: {
  api: ReturnType<typeof createOperatorDashboardApiClient>;
}) {
  const [attempt, setAttempt] = useState(0);
  const [state, setState] = useState<OperatorOrderBoardState>({ kind: "loading" });

  useEffect(() => {
    const lifecycle = new AbortController();
    setState({ kind: "loading" });
    void api.listOperatorOrders({ signal: lifecycle.signal }).then((result) => {
      if (lifecycle.signal.aborted) return;
      if (!result.ok) {
        setState({
          kind: "error",
          message: result.error.title || "The order service is unavailable."
        });
        return;
      }
      setState(result.data.length === 0
        ? { kind: "empty" }
        : { kind: "ready", orders: result.data });
    }).catch((error) => {
      if (!lifecycle.signal.aborted && !isAbortError(error)) {
        setState({ kind: "error", message: "The order service is unavailable." });
      }
    });
    return () => lifecycle.abort();
  }, [api, attempt]);

  return <OperatorOrderBoardView
    state={state}
    onRetry={() => setAttempt((value) => value + 1)}
  />;
}

export function OperatorOrderBoardView({
  state,
  onRetry
}: {
  state: OperatorOrderBoardState;
  onRetry: () => void;
}) {
  return <section className="orders-page">
    <header className="page-header">
      <div>
        <p className="eyebrow">Persisted fulfillment state</p>
        <h1>Orders</h1>
        <p>Observe the same server-owned order seen by the customer, picker, and rider. Fulfillment actions remain in their owning apps.</p>
      </div>
    </header>
    {state.kind === "loading" && <section className="orders-state" aria-live="polite">
      <h2>Loading persisted orders</h2>
      <p>No local progress is inferred while the protected server request is pending.</p>
      <div className="loading-line" />
    </section>}
    {state.kind === "empty" && <section className="orders-state">
      <h2>No orders yet</h2>
      <p>The server returned an empty order projection for this supermarket.</p>
    </section>}
    {state.kind === "error" && <section className="orders-state" role="alert">
      <h2>Orders could not be loaded</h2>
      <p>{state.message}</p>
      <button type="button" onClick={onRetry}>Retry orders</button>
    </section>}
    {state.kind === "ready" && <div className="order-list" aria-label="Supermarket orders">
      {state.orders.map((order) => <article className="order-card" key={order.order_id}>
        <header className="order-card-header">
          <div>
            <p className="eyebrow">{order.order_id}</p>
            <h2>{order.order_number}</h2>
          </div>
          <span className="order-status">{humanize(order.status)}</span>
        </header>
        <dl className="order-facts">
          <div><dt>Payment</dt><dd>Cash on delivery</dd></div>
          <div><dt>Total</dt><dd>{formatPaise(order.total_paise)}</dd></div>
          <div><dt>COD collected</dt><dd>{formatPaise(order.cod_collected_paise)}</dd></div>
          <div><dt>Fulfillment</dt><dd>{fulfillmentLabel(order)}</dd></div>
          <div><dt>Server version</dt><dd>{order.version}</dd></div>
          <div><dt>Updated</dt><dd>{formatTimestamp(order.updated_at)}</dd></div>
        </dl>
        <div className="table-wrap">
          <table>
            <thead><tr><th>Product</th><th>Quantity</th><th>Line state</th><th>Line total</th></tr></thead>
            <tbody>{order.lines.map((line) => <tr key={line.order_line_id}>
              <td>{line.approved_name}</td>
              <td>{line.quantity}</td>
              <td><span className="row-tag">{humanize(line.state)}</span></td>
              <td>{formatPaise(line.line_total_paise)}</td>
            </tr>)}</tbody>
          </table>
        </div>
      </article>)}
    </div>}
  </section>;
}

function Boundary({
  heading,
  copy,
  loading = false,
  onRetry
}: {
  heading: string;
  copy: string;
  loading?: boolean;
  onRetry?: () => void;
}) {
  return <section className="boundary-message" role={loading ? undefined : "alert"} aria-live={loading ? "polite" : undefined}>
    <p className="eyebrow">Operator orders</p>
    <h1>{heading}</h1>
    <p>{copy}</p>
    {loading && <div className="loading-line" />}
    {onRetry && <button type="button" onClick={onRetry}>Retry session</button>}
  </section>;
}

function fulfillmentLabel(order: OperatorOrder): string {
  if (order.delivery_task_state === "available") return "Awaiting rider claim";
  if (order.delivery_task_state) return humanize(order.delivery_task_state);
  if (order.picker_task_state === "available") return "Awaiting picker claim";
  if (order.picker_task_state) return `Picker ${humanize(order.picker_task_state).toLowerCase()}`;
  return humanize(order.status);
}

function humanize(value: string): string {
  const normalized = value.replaceAll("_", " ");
  return normalized.charAt(0).toUpperCase() + normalized.slice(1);
}

function formatPaise(value: number): string {
  return new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: "INR"
  }).format(value / 100);
}

function formatTimestamp(value: string): string {
  const parsed = new Date(value);
  return Number.isNaN(parsed.valueOf())
    ? value
    : new Intl.DateTimeFormat("en-IN", { dateStyle: "medium", timeStyle: "short" }).format(parsed);
}

function readHostCallbacks(): OperatorOrderBoardHostCallbacks {
  const host = (globalThis as { __ZAPNA_OPERATOR_ORDER_HOST__?: unknown }).__ZAPNA_OPERATOR_ORDER_HOST__;
  if (!isRecord(host) || typeof host.deviceBindingProofSource !== "function") return {};
  return { deviceBindingProofSource: host.deviceBindingProofSource as DeviceBindingProofSource };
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
