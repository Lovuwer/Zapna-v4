import { randomUUID } from "node:crypto";
import type { IncomingHttpHeaders } from "node:http";
import type {
  MappingProfileAuthorizationInput,
  MappingProfileAuthorizationResult,
} from "./app.js";
import type {
  SourceSkuPreviewBackend,
  SourceSkuPreviewBackendProblem,
} from "./source-sku-preview.js";

type ProtectedOperatorRuntimeBridgeOptions = Readonly<{
  origin: string;
  fetch?: typeof globalThis.fetch;
  now?: () => number;
}>;

export type ProtectedOperatorRuntimeBridge = Readonly<{
  authorizeMappingProfile(input: MappingProfileAuthorizationInput): Promise<MappingProfileAuthorizationResult>;
  sourceSkuPreviewBackend: SourceSkuPreviewBackend;
}>;

export function createProtectedOperatorRuntimeBridge(
  options: ProtectedOperatorRuntimeBridgeOptions,
): ProtectedOperatorRuntimeBridge {
  const origin = canonicalOrigin(options.origin);
  const fetchImpl = options.fetch ?? globalThis.fetch;
  const now = options.now ?? Date.now;

  async function authorizeMappingProfile(
    input: MappingProfileAuthorizationInput,
  ): Promise<MappingProfileAuthorizationResult> {
    const proof = headerValue(input.headers["x-device-binding-proof"]);
    if (!proof || !hasOperatorCredential(input.headers)) return unauthorized();

    const sessionResponse = await protectedRequest(fetchImpl, origin, "/v1/auth/session/context", {
      method: "POST",
      incomingHeaders: input.headers,
      body: {
        client_surface: "operator_web",
        device_binding_proof: proof,
      },
      idempotencyKey: randomUUID(),
    });
    if (!sessionResponse.ok) return authorizationFailure(sessionResponse);
    const session = safeSessionContext(sessionResponse.data, now());
    if (!session) return unauthorized();
    if (input.requiredCapabilities.some((capability) => !session.capabilities.includes(capability))) {
      return {
        ok: false,
        statusCode: 403,
        code: "auth.capability_denied",
        title: "This operator cannot perform the requested catalog action.",
      };
    }

    const workspaceResponse = await protectedRequest(fetchImpl, origin, "/v1/operator/workspace", {
      method: "GET",
      incomingHeaders: input.headers,
      deviceBindingProof: proof,
    });
    if (!workspaceResponse.ok) return authorizationFailure(workspaceResponse);
    const workspace = safeWorkspace(workspaceResponse.data);
    if (!workspace) return unavailableAuthorization();
    if (
      workspace.actorId !== session.actorId ||
      workspace.tenantId !== session.tenantId ||
      workspace.storeId !== input.storeId ||
      workspace.outletId !== input.outletId
    ) {
      return {
        ok: false,
        statusCode: 403,
        code: "auth.scope_denied",
        title: "The requested store and outlet are outside this operator workspace.",
      };
    }
    return { ok: true };
  }

  const sourceSkuPreviewBackend: SourceSkuPreviewBackend = {
    async readParseRunSummary(input) {
      const proof = headerValue(input.headers["x-device-binding-proof"]);
      if (!proof || !hasOperatorCredential(input.headers)) {
        return { ok: false, problem: backendUnauthorized() };
      }
      const response = await protectedRequest(
        fetchImpl,
        origin,
        `/v1/imports/parse-runs/${encodeURIComponent(input.parseRunId)}`,
        {
          method: "GET",
          incomingHeaders: input.headers,
          deviceBindingProof: proof,
          scope: { storeId: input.storeId, outletId: input.outletId },
        },
      );
      if (!response.ok) return { ok: false, problem: backendFailure(response) };
      const data = parseRunSummary(response.data);
      return data
        ? { ok: true, data }
        : { ok: false, problem: backendContractFailure() };
    },

    async listParseRows(input) {
      const proof = headerValue(input.headers["x-device-binding-proof"]);
      if (!proof || !hasOperatorCredential(input.headers)) {
        return { ok: false, problem: backendUnauthorized() };
      }
      const query = new URLSearchParams({ limit: String(input.pageSize) });
      if (input.cursor) query.set("cursor", input.cursor);
      if (input.includeRaw === true) query.set("include_raw", "true");
      const response = await protectedRequest(
        fetchImpl,
        origin,
        `/v1/imports/parse-runs/${encodeURIComponent(input.parseRunId)}/rows?${query.toString()}`,
        {
          method: "GET",
          incomingHeaders: input.headers,
          deviceBindingProof: proof,
          scope: { storeId: input.storeId, outletId: input.outletId },
        },
      );
      if (!response.ok) return { ok: false, problem: backendFailure(response) };
      const data = parseRows(response.data);
      return data
        ? { ok: true, data }
        : { ok: false, problem: backendContractFailure() };
    },
  };

  return { authorizeMappingProfile, sourceSkuPreviewBackend };
}

export function createProtectedOperatorRuntimeBridgeFromEnvironment(
  env: NodeJS.ProcessEnv = process.env,
): ProtectedOperatorRuntimeBridge {
  const origin = env.ZAPNA_V5_PROTECTED_OPERATOR_ORIGIN?.trim();
  if (!origin) throw new Error("ZAPNA_V5_PROTECTED_OPERATOR_ORIGIN is required");
  return createProtectedOperatorRuntimeBridge({ origin });
}

type ProtectedResponse =
  | Readonly<{ ok: true; data: unknown }>
  | Readonly<{ ok: false; status: number; code: string; title: string }>;

async function protectedRequest(
  fetchImpl: typeof globalThis.fetch,
  origin: string,
  path: string,
  options: Readonly<{
    method: "GET" | "POST";
    incomingHeaders: IncomingHttpHeaders;
    body?: Readonly<Record<string, unknown>>;
    idempotencyKey?: string;
    deviceBindingProof?: string;
    scope?: Readonly<{ storeId: string; outletId: string }>;
  }>,
): Promise<ProtectedResponse> {
  const headers = new Headers({ "x-zapna-client-surface": "operator_web" });
  const cookie = headerValue(options.incomingHeaders.cookie);
  const authorization = headerValue(options.incomingHeaders.authorization);
  if (cookie) headers.set("cookie", cookie);
  if (authorization) headers.set("authorization", authorization);
  if (options.idempotencyKey) headers.set("idempotency-key", options.idempotencyKey);
  if (options.deviceBindingProof) headers.set("x-device-binding-proof", options.deviceBindingProof);
  if (options.scope) {
    headers.set("x-zapna-store-id", options.scope.storeId);
    headers.set("x-zapna-outlet-id", options.scope.outletId);
  }
  if (options.body) headers.set("content-type", "application/json");

  let response: Response;
  try {
    response = await fetchImpl(new Request(new URL(path, origin), {
      method: options.method,
      headers,
      ...(options.body ? { body: JSON.stringify(options.body) } : {}),
      redirect: "manual",
    }));
  } catch {
    return {
      ok: false,
      status: 503,
      code: "system.dependency_unready",
      title: "The protected operator service is unavailable.",
    };
  }

  let payload: unknown = null;
  try {
    payload = await response.json() as unknown;
  } catch {
    if (response.ok) {
      return {
        ok: false,
        status: 503,
        code: "system.dependency_unready",
        title: "The protected operator service returned an invalid response.",
      };
    }
  }
  if (!response.ok) {
    const problem = isRecord(payload) ? payload : {};
    return {
      ok: false,
      status: response.status,
      code: typeof problem.code === "string" ? problem.code : "system.dependency_unready",
      title: typeof problem.title === "string" ? problem.title : "The protected operator service is unavailable.",
    };
  }
  const data = isRecord(payload) && "data" in payload ? payload.data : payload;
  return { ok: true, data };
}

function safeSessionContext(input: unknown, nowMs: number): Readonly<{
  actorId: string;
  tenantId: string;
  capabilities: readonly string[];
}> | null {
  if (!isRecord(input)) return null;
  if (
    typeof input.actor_id !== "string" || input.actor_id.trim() === "" ||
    typeof input.actor_type !== "string" || !SUPPORTED_OPERATOR_ACTOR_TYPES.has(input.actor_type) ||
    typeof input.assurance_level !== "string" || input.assurance_level.trim() === "" ||
    typeof input.device_binding_id !== "string" || input.device_binding_id.trim() === "" ||
    typeof input.tenant_id !== "string" || input.tenant_id.trim() === "" ||
    typeof input.expires_at !== "string" || !Number.isFinite(Date.parse(input.expires_at)) ||
    Date.parse(input.expires_at) <= nowMs ||
    !Array.isArray(input.capabilities) ||
    !input.capabilities.every((value) => typeof value === "string" && value.trim() !== "")
  ) return null;
  return {
    actorId: input.actor_id,
    tenantId: input.tenant_id,
    capabilities: input.capabilities as string[],
  };
}

function safeWorkspace(input: unknown): Readonly<{
  actorId: string;
  tenantId: string;
  storeId: string;
  outletId: string;
}> | null {
  if (!isRecord(input)) return null;
  const fields = ["actor_id", "tenant_id", "store_id", "outlet_id"] as const;
  if (fields.some((field) => typeof input[field] !== "string" || (input[field] as string).trim() === "")) return null;
  return {
    actorId: input.actor_id as string,
    tenantId: input.tenant_id as string,
    storeId: input.store_id as string,
    outletId: input.outlet_id as string,
  };
}

function parseRunSummary(input: unknown) {
  if (!isRecord(input)) return null;
  if (
    typeof input.parse_run_id !== "string" ||
    typeof input.version !== "number" || !Number.isSafeInteger(input.version) || input.version < 1 ||
    typeof input.state !== "string" ||
    typeof input.created_at !== "string" || !Number.isFinite(Date.parse(input.created_at))
  ) return null;
  const staged = input.row_count_staged;
  if (staged !== undefined && (typeof staged !== "number" || !Number.isSafeInteger(staged) || staged < 0)) return null;
  return {
    parseRunId: input.parse_run_id,
    version: input.version,
    state: input.state,
    ...(typeof staged === "number" ? { stagedRowCount: staged } : {}),
    createdAt: input.created_at,
  };
}

function parseRows(input: unknown) {
  if (!isRecord(input) || !Array.isArray(input.rows) || !isRecord(input.page)) return null;
  const items = [];
  for (const row of input.rows) {
    if (!isRecord(row)) return null;
    const normalizedValues = projectNullableStringRecord(row.normalized_values);
    let rawValues: Readonly<Record<string, string>> | undefined;
    if (row.raw_values !== undefined) {
      const projectedRawValues = projectStringRecord(row.raw_values);
      if (projectedRawValues === null) return null;
      rawValues = projectedRawValues;
    }
    if (
      typeof row.staged_row_id !== "string" ||
      typeof row.source_sheet_name !== "string" ||
      !Array.isArray(row.source_columns) || !row.source_columns.every((value) => typeof value === "string") ||
      typeof row.source_row_number !== "number" || !Number.isSafeInteger(row.source_row_number) ||
      typeof row.row_hash !== "string" ||
      normalizedValues === null ||
      !Array.isArray(row.parser_errors)
    ) return null;
    const issueCodes: string[] = [];
    for (const error of row.parser_errors) {
      if (!isRecord(error) || typeof error.code !== "string") return null;
      issueCodes.push(error.code);
    }
    items.push({
      stagedRowId: row.staged_row_id,
      sourceSheetName: row.source_sheet_name,
      sourceColumns: row.source_columns as string[],
      rowNumber: row.source_row_number,
      rowHash: row.row_hash,
      normalizedValues,
      ...(rawValues !== undefined ? { rawValues } : {}),
      issueCodes,
    });
  }
  const nextCursor = input.page.next_cursor;
  if (nextCursor !== undefined && typeof nextCursor !== "string") return null;
  return {
    items,
    ...(typeof nextCursor === "string" && nextCursor !== "" ? { nextCursor } : {}),
  };
}

function authorizationFailure(input: Extract<ProtectedResponse, { ok: false }>): MappingProfileAuthorizationResult {
  if (input.status === 401) return unauthorized();
  if (input.status === 403) {
    return { ok: false, statusCode: 403, code: input.code, title: input.title };
  }
  return unavailableAuthorization();
}

function unauthorized(): MappingProfileAuthorizationResult {
  return {
    ok: false,
    statusCode: 401,
    code: "auth.operator_required",
    title: "An authenticated operator session is required.",
  };
}

function unavailableAuthorization(): MappingProfileAuthorizationResult {
  return {
    ok: false,
    statusCode: 503,
    code: "system.dependency_unready",
    title: "The protected operator service is unavailable.",
  };
}

function backendFailure(input: Extract<ProtectedResponse, { ok: false }>): SourceSkuPreviewBackendProblem {
  const statusCode = input.status === 401 || input.status === 403 || input.status === 404 || input.status === 409
    ? input.status
    : 503;
  return { statusCode, code: input.code, title: input.title };
}

function backendUnauthorized(): SourceSkuPreviewBackendProblem {
  return { statusCode: 401, code: "auth.operator_required", title: "An authenticated operator session is required." };
}

function backendContractFailure(): SourceSkuPreviewBackendProblem {
  return {
    statusCode: 503,
    code: "system.dependency_unready",
    title: "The protected import parser returned an invalid response.",
  };
}

function hasOperatorCredential(headers: IncomingHttpHeaders): boolean {
  return headerValue(headers.cookie) !== null || headerValue(headers.authorization) !== null;
}

function headerValue(value: string | string[] | undefined): string | null {
  if (typeof value === "string" && value.trim() !== "") return value.trim();
  if (Array.isArray(value)) {
    const first = value.find((item) => item.trim() !== "");
    return first?.trim() ?? null;
  }
  return null;
}

function canonicalOrigin(input: string): string {
  let parsed: URL;
  try {
    parsed = new URL(input);
  } catch {
    throw new Error("protected_operator_origin_invalid");
  }
  if (
    parsed.origin === "null" || parsed.username || parsed.password ||
    parsed.pathname !== "/" || parsed.search || parsed.hash ||
    (parsed.protocol !== "https:" && !isLoopbackHttp(parsed))
  ) throw new Error("protected_operator_origin_invalid");
  return parsed.origin;
}

function isLoopbackHttp(url: URL): boolean {
  return url.protocol === "http:" &&
    (url.hostname === "127.0.0.1" || url.hostname === "localhost") &&
    url.port !== "";
}

const SUPPORTED_OPERATOR_ACTOR_TYPES: ReadonlySet<string> = new Set([
  "owner",
  "operator",
  "tenant_owner",
  "tenant_operator",
  "tenant_member",
] as const);

function projectNullableStringRecord(input: unknown): Readonly<Record<string, string>> | null {
  if (!isRecord(input)) return null;
  const projected: Record<string, string> = {};
  for (const [key, value] of Object.entries(input)) {
    if (value === null) continue;
    if (typeof value !== "string") return null;
    projected[key] = value;
  }
  return projected;
}

function projectStringRecord(input: unknown): Readonly<Record<string, string>> | null {
  if (!isRecord(input)) return null;
  const projected: Record<string, string> = {};
  for (const [key, value] of Object.entries(input)) {
    if (typeof value !== "string") return null;
    projected[key] = value;
  }
  return projected;
}

function isRecord(input: unknown): input is Record<string, unknown> {
  return typeof input === "object" && input !== null && !Array.isArray(input);
}
