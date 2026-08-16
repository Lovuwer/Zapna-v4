import { createServer } from "node:http";
import { safeProblemMeta } from "./http.mjs";

const requestBodyLimit = 20 * 1024 * 1024;
const responseBodyLimit = 20 * 1024 * 1024;
const hopByHopHeaders = new Set([
  "connection",
  // The bridge buffers the incoming body, so Undici must calculate the length
  // for the replacement Buffer. Forwarding the caller value is rejected when
  // Node fetch uses the repository's Undici dispatcher.
  "content-length",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailer",
  "transfer-encoding",
  "upgrade",
]);

export class AndroidHTTPBridge {
  constructor({ origin, dispatcher, secretStore, host = "127.0.0.1", port = 18080 }) {
    this.origin = new URL(origin);
    this.dispatcher = dispatcher;
    this.secretStore = secretStore;
    this.host = host;
    this.port = port;
    this.server = undefined;
    this.safeFailures = [];
    this.safeExchanges = [];
    this.captureActor = undefined;
  }

  async start() {
    if (this.server) return;
    const server = createServer((request, response) => {
      this.proxy(request, response).catch((error) => {
        this.recordProxyFailure(request, error);
        if (!response.headersSent) {
          response.writeHead(502, {
            "Cache-Control": "no-store",
            "Content-Type": "application/json",
          });
        }
        response.end('{"code":"android.bridge_unavailable"}\n');
      });
    });
    server.requestTimeout = 120_000;
    server.headersTimeout = 30_000;
    await new Promise((resolve, reject) => {
      server.once("error", reject);
      server.listen(this.port, this.host, () => {
        server.off("error", reject);
        resolve();
      });
    });
    this.server = server;
  }

  recordProxyFailure(request, error) {
    let pathname = "/unknown";
    try {
      pathname = new URL(request.url ?? "/", "http://android-bridge.invalid").pathname;
    } catch {
      // Keep the fixed fallback; request targets are never copied into diagnostics.
    }
    const failure = {
      ...safeBridgeExchange(request.method, pathname, 502),
      code: "android.bridge_unavailable",
      meta: {
        field: "bridge",
        reason_code: safeBridgeFailureStage(error),
      },
    };
    this.safeExchanges.push(failure);
    this.safeExchanges = this.safeExchanges.slice(-20);
    this.safeFailures.push(failure);
    this.safeFailures = this.safeFailures.slice(-20);
  }

  async close() {
    if (!this.server) return;
    const server = this.server;
    this.server = undefined;
    await new Promise((resolve, reject) => {
      server.close((error) => (error ? reject(error) : resolve()));
    });
  }

  clearSafeFailures() {
    this.safeFailures = [];
    this.safeExchanges = [];
  }

  latestSafeFailure() {
    return this.safeFailures.at(-1);
  }

  latestSafeExchange() {
    return this.safeExchanges.at(-1);
  }

  latestSafeExchangeFor(method, pathname) {
    return this.safeExchanges.findLast(
      (exchange) => exchange.method === method && exchange.pathname === pathname,
    );
  }

  safeExchangeSummary() {
    return this.safeExchanges.map(({ method, pathname, status }) => ({
      method,
      pathname,
      status,
    }));
  }

  beginSessionCapture(actor) {
    if (!["customer", "picker", "rider"].includes(actor)) {
      throw new Error("Android bridge session capture actor is invalid");
    }
    this.captureActor = actor;
  }

  endSessionCapture(actor) {
    if (this.captureActor === actor) this.captureActor = undefined;
  }

  async proxy(request, response) {
    const upstream = new URL(request.url ?? "/", this.origin);
    if (upstream.origin !== this.origin.origin) throw new Error("Android bridge request escaped its origin");
    const headers = new Headers();
    for (const [name, value] of Object.entries(request.headers)) {
      if (value === undefined || hopByHopHeaders.has(name.toLowerCase()) || name.toLowerCase() === "host") continue;
      headers.set(name, Array.isArray(value) ? value.join(", ") : value);
    }
    const body = ["GET", "HEAD"].includes(request.method ?? "")
      ? undefined
      : await bridgeStep("request_body", () => boundedIncomingBody(request, requestBodyLimit));
    const upstreamResponse = await bridgeStep("upstream_fetch", () => fetch(upstream, {
        method: request.method,
        headers,
        body,
        redirect: "error",
        dispatcher: this.dispatcher,
      }));
    const responseBody = Buffer.from(await bridgeStep(
      "response_body",
      () => upstreamResponse.arrayBuffer(),
    ));
    if (responseBody.length > responseBodyLimit) throw new Error("Android bridge response exceeded its limit");
    await bridgeStep(
      "session_capture",
      () => this.captureNativeSession(upstream, request.method, body, upstreamResponse),
    );
    this.safeExchanges.push(safeBridgeExchange(
      request.method,
      upstream.pathname,
      upstreamResponse.status,
    ));
    this.safeExchanges = this.safeExchanges.slice(-20);
    if (!upstreamResponse.ok) {
      this.safeFailures.push(safeBridgeFailure(
        request.method,
        upstream.pathname,
        upstreamResponse.status,
        responseBody,
      ));
      this.safeFailures = this.safeFailures.slice(-20);
    }
    const responseHeaders = {};
    for (const [name, value] of upstreamResponse.headers) {
      if (!hopByHopHeaders.has(name.toLowerCase()) && name.toLowerCase() !== "set-cookie") {
        responseHeaders[name] = value;
      }
    }
    const cookies = typeof upstreamResponse.headers.getSetCookie === "function"
      ? upstreamResponse.headers.getSetCookie()
      : [upstreamResponse.headers.get("set-cookie")].filter(Boolean);
    if (cookies.length > 0) responseHeaders["set-cookie"] = cookies;
    responseHeaders["cache-control"] = responseHeaders["cache-control"] ?? "no-store";
    await bridgeStep("response_write", async () => {
      response.writeHead(upstreamResponse.status, responseHeaders);
      response.end(responseBody);
    });
  }

  async captureNativeSession(upstream, method, body, upstreamResponse) {
    const actor = this.captureActor;
    if (
      !actor
      || !this.secretStore
      || method !== "POST"
      || upstream.pathname !== "/v1/auth/otp/verify"
      || !upstreamResponse.ok
    ) {
      return;
    }
    const token = upstreamResponse.headers.get("x-zapna-native-session");
    if (
      typeof token !== "string"
      || token.length < 16
      || token.length > 4096
      || /[\u0000-\u0020\u007f]/.test(token)
    ) {
      return;
    }
    let requestBody;
    try {
      requestBody = JSON.parse(Buffer.from(body ?? "").toString("utf8"));
    } catch {
      return;
    }
    const expectedSurface = {
      customer: "customer_app",
      picker: "picker_app",
      rider: "rider_app",
    }[actor];
    const proof = requestBody?.device_binding_proof;
    if (
      requestBody?.client_surface !== expectedSurface
      || typeof proof !== "string"
      || !/^v1:[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}:[A-Za-z0-9_-]{43}$/i.test(proof)
    ) {
      return;
    }
    await this.secretStore.write(`${actor}.device-proof`, proof);
    await this.secretStore.write(`${actor}.bearer`, token);
  }
}

class AndroidBridgeError extends Error {
  constructor(stage, cause) {
    super("Android bridge request failed", { cause });
    this.name = "AndroidBridgeError";
    this.stage = stage;
  }
}

async function bridgeStep(stage, action) {
  try {
    return await action();
  } catch (error) {
    throw new AndroidBridgeError(stage, error);
  }
}

function safeBridgeFailureStage(error) {
  return error instanceof AndroidBridgeError
    && /^(?:request_body|upstream_fetch|response_body|session_capture|response_write)$/.test(error.stage)
    ? error.stage
    : "proxy";
}

export function safeBridgeExchange(method, pathname, status) {
  return {
    method: /^(?:GET|POST|PUT|PATCH|DELETE|HEAD)$/.test(method ?? "") ? method : "UNKNOWN",
    pathname: /^\/[a-zA-Z0-9_./{}-]{1,240}$/.test(pathname ?? "") ? pathname : "/unknown",
    status: Number.isInteger(status) && status >= 100 && status <= 599 ? status : 500,
  };
}

export function safeBridgeFailure(method, pathname, status, responseBody) {
  let problem;
  try {
    problem = JSON.parse(Buffer.from(responseBody).toString("utf8"));
  } catch {
    problem = undefined;
  }
  const code = typeof problem?.code === "string"
    && /^[a-z][a-z0-9_.-]{0,127}$/.test(problem.code)
    ? problem.code
    : undefined;
  const safeMeta = safeProblemMeta(problem);
  return {
    ...safeBridgeExchange(method, pathname, status),
    ...(code ? { code } : {}),
    ...(safeMeta ? { meta: safeMeta } : {}),
  };
}

async function boundedIncomingBody(request, maximumBytes) {
  const chunks = [];
  let total = 0;
  for await (const chunk of request) {
    total += chunk.length;
    if (total > maximumBytes) throw new Error("Android bridge request exceeded its limit");
    chunks.push(chunk);
  }
  return Buffer.concat(chunks);
}
