const MAXIMUM_KRATOS_RESPONSE_BYTES = 256 * 1024;

export type KratosCodeLoginFlow = Readonly<{
  flowId: string;
  csrfToken: string;
  identifier: string;
}>;

export type KratosBrowserSession = Readonly<{ authenticated: true }>;

export class KratosCodeLoginError extends Error {
  readonly code: "invalid_input" | "invalid_code" | "provider_unavailable";
  readonly retryable: boolean;

  constructor(
    code: KratosCodeLoginError["code"],
    retryable: boolean
  ) {
    super(code);
    this.name = "KratosCodeLoginError";
    this.code = code;
    this.retryable = retryable;
  }
}

export async function startKratosCodeLogin(input: {
  kratosPublicOrigin: string;
  ownerPhone: string;
  fetch?: typeof globalThis.fetch;
  signal?: AbortSignal;
}): Promise<KratosCodeLoginFlow> {
  try {
    const phone = normalizeIndiaOperatorPhone(input.ownerPhone);
    const fetchImpl = input.fetch ?? globalThis.fetch;
    const origin = exactOrigin(input.kratosPublicOrigin);
    const flow = await requestJSON(fetchImpl, new Request(
      `${origin}/self-service/login/browser`,
      {
        method: "GET",
        headers: { Accept: "application/json" },
        credentials: "include",
        redirect: "error",
        signal: input.signal
      }
    ), [200]);
    const parsed = parseLoginFlow(flow);
    const response = await requestJSON(fetchImpl, new Request(
      `${origin}/self-service/login?flow=${encodeURIComponent(parsed.flowId)}`,
      {
        method: "POST",
        headers: {
          Accept: "application/json",
          "Content-Type": "application/json"
        },
        credentials: "include",
        body: JSON.stringify({
          method: "code",
          identifier: phone,
          csrf_token: parsed.csrfToken
        }),
        redirect: "error",
        signal: input.signal
      }
    ), [400]);
    const pending = parseLoginFlow(response);
    if (pending.flowId !== parsed.flowId) {
      throw new KratosCodeLoginError("provider_unavailable", true);
    }
    return {
      ...pending,
      identifier: phone
    };
  } catch (error) {
    throw publicProviderError(error);
  }
}

export async function completeKratosCodeLogin(input: {
  kratosPublicOrigin: string;
  flow: KratosCodeLoginFlow;
  code: string;
  fetch?: typeof globalThis.fetch;
  signal?: AbortSignal;
}): Promise<KratosBrowserSession> {
  const code = input.code.trim();
  const identifier = normalizeIndiaOperatorPhone(input.flow.identifier);
  if (!/^\d{6}$/.test(code) || !safeOpaqueFlowID(input.flow.flowId)) {
    throw new KratosCodeLoginError("invalid_input", false);
  }
  const fetchImpl = input.fetch ?? globalThis.fetch;
  const origin = exactOrigin(input.kratosPublicOrigin);
  let result: unknown;
  try {
    result = await requestJSON(fetchImpl, new Request(
      `${origin}/self-service/login?flow=${encodeURIComponent(input.flow.flowId)}`,
      {
        method: "POST",
        headers: {
          Accept: "application/json",
          "Content-Type": "application/json"
        },
        credentials: "include",
        body: JSON.stringify({
          method: "code",
          code,
          identifier,
          csrf_token: input.flow.csrfToken
        }),
        redirect: "error",
        signal: input.signal
      }
    ), [200]);
  } catch (error) {
    if (error instanceof KratosResponseStatusError && error.status === 400) {
      throw new KratosCodeLoginError("invalid_code", false);
    }
    throw publicProviderError(error);
  }
  if (!isRecord(result) ||
      "session_token" in result ||
      !isRecord(result.session) ||
      typeof result.session.id !== "string" ||
      result.session.id.trim() === "") {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  return { authenticated: true };
}

export function normalizeIndiaOperatorPhone(input: string): string {
  const compact = input.trim().replace(/[\s().-]/g, "");
  const digits = compact.startsWith("+91") ? compact.slice(3) : compact;
  if (!/^[6-9]\d{9}$/.test(digits) ||
      (!compact.startsWith("+91") && compact !== digits)) {
    throw new KratosCodeLoginError("invalid_input", false);
  }
  return `+91${digits}`;
}

async function requestJSON(
  fetchImpl: typeof globalThis.fetch,
  request: Request,
  acceptedStatuses: readonly number[]
): Promise<unknown> {
  let response: Response;
  try {
    response = await fetchImpl(request);
  } catch (error) {
    if (isAbortError(error)) throw error;
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  if (!acceptedStatuses.includes(response.status)) {
    throw new KratosResponseStatusError(response.status);
  }
  const declaredLength = Number(response.headers.get("content-length"));
  if (Number.isFinite(declaredLength) &&
      declaredLength > MAXIMUM_KRATOS_RESPONSE_BYTES) {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  const text = await response.text();
  if (new TextEncoder().encode(text).byteLength > MAXIMUM_KRATOS_RESPONSE_BYTES) {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  try {
    return JSON.parse(text);
  } catch {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
}

function parseLoginFlow(input: unknown): Omit<KratosCodeLoginFlow, "identifier"> {
  if (!isRecord(input) || !safeOpaqueFlowID(input.id) || !isRecord(input.ui) ||
      !Array.isArray(input.ui.nodes)) {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  let csrfToken = "";
  for (const node of input.ui.nodes) {
    if (!isRecord(node) || !isRecord(node.attributes)) continue;
    if (node.attributes.name === "csrf_token" &&
        typeof node.attributes.value === "string") {
      csrfToken = node.attributes.value;
      break;
    }
  }
  if (!safeCSRFToken(csrfToken)) {
    throw new KratosCodeLoginError("provider_unavailable", true);
  }
  return { flowId: input.id, csrfToken };
}

function exactOrigin(value: string): string {
  let parsed: URL;
  try {
    parsed = new URL(value);
  } catch {
    throw new KratosCodeLoginError("provider_unavailable", false);
  }
  if (parsed.origin === "null" || parsed.username || parsed.password ||
      parsed.pathname !== "/" || parsed.search || parsed.hash ||
      (parsed.protocol !== "https:" &&
        !(parsed.protocol === "http:" &&
          (parsed.hostname === "localhost" || parsed.hostname === "127.0.0.1") &&
          parsed.port !== ""))) {
    throw new KratosCodeLoginError("provider_unavailable", false);
  }
  if (typeof globalThis.location !== "undefined" &&
      globalThis.location.origin !== "null" &&
      parsed.origin !== globalThis.location.origin) {
    throw new KratosCodeLoginError("provider_unavailable", false);
  }
  return parsed.origin;
}

function safeCSRFToken(value: string): boolean {
  return value.length >= 8 &&
    value.length <= 4096 &&
    !/[\u0000-\u001f\u007f]/.test(value);
}

function safeOpaqueFlowID(value: unknown): value is string {
  return typeof value === "string" &&
    value.length >= 8 &&
    value.length <= 256 &&
    /^[A-Za-z0-9._~-]+$/.test(value);
}

function publicProviderError(error: unknown): Error {
  if (isAbortError(error)) return error as Error;
  if (error instanceof KratosCodeLoginError) return error;
  return new KratosCodeLoginError("provider_unavailable", true);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

class KratosResponseStatusError extends Error {
  readonly status: number;

  constructor(status: number) {
    super("kratos_response_status");
    this.status = status;
  }
}
