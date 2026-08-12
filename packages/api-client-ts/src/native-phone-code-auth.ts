const MAXIMUM_KRATOS_RESPONSE_CHARACTERS = 256 * 1024;

export type ZapnaNativePhoneCodeFlow = Readonly<{
  flowId: string;
  kind: "login" | "registration";
  phoneE164: string;
  expiresAt: string;
}>;

export type ZapnaNativePhoneCodeSession = Readonly<{
  sessionToken: string;
}>;

export type ZapnaNativePhoneCodeErrorCode =
  | "invalid_input"
  | "invalid_code"
  | "expired"
  | "provider_unavailable";

export class ZapnaNativePhoneCodeError extends Error {
  readonly code: ZapnaNativePhoneCodeErrorCode;
  readonly retryable: boolean;

  constructor(code: ZapnaNativePhoneCodeErrorCode, retryable: boolean) {
    super(code);
    this.name = "ZapnaNativePhoneCodeError";
    this.code = code;
    this.retryable = retryable;
  }
}

export async function startZapnaNativePhoneCode(input: {
  kratosPublicOrigin: string;
  phoneE164: string;
  fetch?: typeof globalThis.fetch;
  signal?: AbortSignal;
}): Promise<ZapnaNativePhoneCodeFlow> {
  const phoneE164 = normalizeIndiaPhone(input.phoneE164);
  const origin = exactKratosOrigin(input.kratosPublicOrigin);
  const fetchImpl = input.fetch ?? globalThis.fetch;

  const initial = await requestJSON(
    fetchImpl,
    new Request(`${origin}/self-service/registration/api`, {
      method: "GET",
      headers: { Accept: "application/json" },
      credentials: "omit",
      redirect: "error",
      signal: input.signal
    }),
    [200]
  );
  const flowId = parseFlowID(initial);
  const pending = await requestJSON(
    fetchImpl,
    new Request(`${origin}/self-service/registration?flow=${encodeURIComponent(flowId)}`, {
      method: "POST",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json"
      },
      credentials: "omit",
      redirect: "error",
      signal: input.signal,
      body: JSON.stringify({
        method: "code",
        traits: { phone: phoneE164 }
      })
    }),
    [400]
  );
  const registration = tryParsePendingFlow(
    pending,
    "registration",
    phoneE164
  );
  if (registration !== null) return registration;

  const loginInitial = await requestJSON(
    fetchImpl,
    new Request(`${origin}/self-service/login/api`, {
      method: "GET",
      headers: { Accept: "application/json" },
      credentials: "omit",
      redirect: "error",
      signal: input.signal
    }),
    [200]
  );
  const loginFlowId = parseFlowID(loginInitial);
  const loginPending = await requestJSON(
    fetchImpl,
    new Request(`${origin}/self-service/login?flow=${encodeURIComponent(loginFlowId)}`, {
      method: "POST",
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json"
      },
      credentials: "omit",
      redirect: "error",
      signal: input.signal,
      body: JSON.stringify({
        method: "code",
        identifier: phoneE164
      })
    }),
    [400]
  );
  return parsePendingFlow(loginPending, "login", phoneE164);
}

export async function completeZapnaNativePhoneCode(input: {
  kratosPublicOrigin: string;
  flow: ZapnaNativePhoneCodeFlow;
  code: string;
  fetch?: typeof globalThis.fetch;
  signal?: AbortSignal;
}): Promise<ZapnaNativePhoneCodeSession> {
  const origin = exactKratosOrigin(input.kratosPublicOrigin);
  const flow = validateFlow(input.flow);
  const code = input.code.trim();
  if (!/^\d{6}$/.test(code)) {
    throw new ZapnaNativePhoneCodeError("invalid_input", false);
  }
  const body = flow.kind === "registration"
    ? { method: "code", code, traits: { phone: flow.phoneE164 } }
    : { method: "code", code, identifier: flow.phoneE164 };
  const path = flow.kind === "registration"
    ? "/self-service/registration"
    : "/self-service/login";
  let result: unknown;
  try {
    result = await requestJSON(
      input.fetch ?? globalThis.fetch,
      new Request(`${origin}${path}?flow=${encodeURIComponent(flow.flowId)}`, {
        method: "POST",
        headers: {
          Accept: "application/json",
          "Content-Type": "application/json"
        },
        credentials: "omit",
        redirect: "error",
        signal: input.signal,
        body: JSON.stringify(body)
      }),
      [200]
    );
  } catch (error) {
    if (error instanceof KratosStatusError && error.status === 400) {
      throw new ZapnaNativePhoneCodeError("invalid_code", false);
    }
    if (error instanceof KratosStatusError && error.status === 410) {
      throw new ZapnaNativePhoneCodeError("expired", false);
    }
    throw publicProviderError(error);
  }
  if (
    !isRecord(result) ||
    !safeSessionToken(result.session_token) ||
    !isRecord(result.session) ||
    result.session.active !== true
  ) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  return { sessionToken: result.session_token };
}

export function normalizeIndiaPhone(input: string): string {
  const compact = input.trim().replace(/[\s().-]/g, "");
  const digits = compact.startsWith("+91") ? compact.slice(3) : compact;
  if (
    !/^[6-9]\d{9}$/.test(digits) ||
    (!compact.startsWith("+91") && compact !== digits)
  ) {
    throw new ZapnaNativePhoneCodeError("invalid_input", false);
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
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  if (!acceptedStatuses.includes(response.status)) {
    throw new KratosStatusError(response.status);
  }
  const declaredLength = Number(response.headers.get("content-length"));
  if (
    Number.isFinite(declaredLength) &&
    declaredLength > MAXIMUM_KRATOS_RESPONSE_CHARACTERS
  ) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  const text = await response.text();
  if (text.length > MAXIMUM_KRATOS_RESPONSE_CHARACTERS) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  try {
    return JSON.parse(text);
  } catch {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
}

function parsePendingFlow(
  input: unknown,
  kind: ZapnaNativePhoneCodeFlow["kind"],
  phoneE164: string
): ZapnaNativePhoneCodeFlow {
  if (
    !isRecord(input) ||
    input.type !== "api" ||
    input.active !== "code" ||
    !safeFlowID(input.id) ||
    !validFutureTimestamp(input.expires_at) ||
    !flowHasCodeInput(input)
  ) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  return {
    flowId: input.id,
    kind,
    phoneE164,
    expiresAt: input.expires_at
  };
}

function tryParsePendingFlow(
  input: unknown,
  kind: ZapnaNativePhoneCodeFlow["kind"],
  phoneE164: string
): ZapnaNativePhoneCodeFlow | null {
  try {
    return parsePendingFlow(input, kind, phoneE164);
  } catch (error) {
    if (error instanceof ZapnaNativePhoneCodeError) return null;
    throw error;
  }
}

function parseFlowID(input: unknown): string {
  if (!isRecord(input) || input.type !== "api" || !safeFlowID(input.id)) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", true);
  }
  return input.id;
}

function validateFlow(input: ZapnaNativePhoneCodeFlow): ZapnaNativePhoneCodeFlow {
  const phoneE164 = normalizeIndiaPhone(input.phoneE164);
  if (
    !safeFlowID(input.flowId) ||
    (input.kind !== "login" && input.kind !== "registration") ||
    !validFutureTimestamp(input.expiresAt)
  ) {
    throw new ZapnaNativePhoneCodeError("invalid_input", false);
  }
  return { ...input, phoneE164 };
}

function flowHasCodeInput(input: Record<string, unknown>): boolean {
  if (!isRecord(input.ui) || !Array.isArray(input.ui.nodes)) return false;
  return input.ui.nodes.some((node) =>
    isRecord(node) &&
    isRecord(node.attributes) &&
    node.attributes.name === "code"
  );
}

function exactKratosOrigin(value: string): string {
  let parsed: URL;
  try {
    parsed = new URL(value);
  } catch {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", false);
  }
  const localHTTP =
    parsed.protocol === "http:" &&
    (
      parsed.hostname === "127.0.0.1" ||
      parsed.hostname === "localhost" ||
      parsed.hostname === "10.0.2.2"
    ) &&
    parsed.port !== "";
  if (
    parsed.origin === "null" ||
    parsed.username ||
    parsed.password ||
    parsed.pathname !== "/" ||
    parsed.search ||
    parsed.hash ||
    (parsed.protocol !== "https:" && !localHTTP)
  ) {
    throw new ZapnaNativePhoneCodeError("provider_unavailable", false);
  }
  return parsed.origin;
}

function safeFlowID(value: unknown): value is string {
  return (
    typeof value === "string" &&
    /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(value)
  );
}

function safeSessionToken(value: unknown): value is string {
  return (
    typeof value === "string" &&
    value.length >= 16 &&
    value.length <= 4096 &&
    !/[\u0000-\u0020\u007f]/.test(value)
  );
}

function validFutureTimestamp(value: unknown): value is string {
  return (
    typeof value === "string" &&
    Number.isFinite(Date.parse(value)) &&
    Date.parse(value) > Date.now()
  );
}

function publicProviderError(error: unknown): Error {
  if (isAbortError(error)) return error as Error;
  if (error instanceof ZapnaNativePhoneCodeError) return error;
  return new ZapnaNativePhoneCodeError("provider_unavailable", true);
}

function isAbortError(error: unknown): boolean {
  return error instanceof DOMException && error.name === "AbortError";
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

class KratosStatusError extends Error {
  readonly status: number;

  constructor(status: number) {
    super("kratos_response_status");
    this.status = status;
  }
}
