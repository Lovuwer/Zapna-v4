import {
  buildApp,
  type MappingProfileAuthorizationInput,
  type MappingProfileAuthorizationResult,
} from "@zapna/v5-api";
import { createOperatorDashboardApiClient } from "../api-client";
import { bootstrapOperatorSession } from "../auth/operator-session-bootstrap";
import { parseOperatorApiRuntimeConfig } from "../config/operator-runtime-config";

const mappingApp = buildApp({ authorizeMappingProfile });
const mappingAppReady = mappingApp.ready();

export async function handleMappingProfileGateway(request: Request): Promise<Response> {
  if (request.method !== "GET" && request.method !== "POST") {
    return new Response(null, { status: 405 });
  }

  await mappingAppReady;
  const url = new URL(request.url);
  const headers: Record<string, string> = {};
  for (const name of [
    "authorization",
    "cookie",
    "content-type",
    "x-device-binding-proof",
    "x-zapna-client-surface",
  ]) {
    const value = request.headers.get(name);
    if (value) headers[name] = value;
  }

  const injected = await mappingApp.inject({
    method: request.method,
    url: `${url.pathname}${url.search}`,
    headers,
    ...(request.method === "POST" ? { payload: await request.text() } : {}),
  });

  return new Response(injected.body, {
    status: injected.statusCode,
    headers: {
      "content-type": injected.headers["content-type"] ?? "application/json; charset=utf-8",
    },
  });
}

async function authorizeMappingProfile(
  input: MappingProfileAuthorizationInput,
): Promise<MappingProfileAuthorizationResult> {
  const deviceBindingProof = headerValue(input.headers["x-device-binding-proof"]);
  if (!deviceBindingProof) return unauthorized();

  let runtime: ReturnType<typeof parseOperatorApiRuntimeConfig>;
  try {
    runtime = parseOperatorApiRuntimeConfig();
  } catch {
    return {
      ok: false,
      statusCode: 503,
      code: "system.dependency_unready",
      title: "The protected operator service is unavailable.",
    };
  }

  const cookie = headerValue(input.headers.cookie);
  const bearerToken = bearerTokenFromHeader(headerValue(input.headers.authorization));
  if (runtime.authMode === "cookie" && !cookie) return unauthorized();
  if (runtime.authMode === "bearer" && !bearerToken) return unauthorized();

  const api = createOperatorDashboardApiClient({
    baseUrl: runtime.apiOrigin,
    authMode: runtime.authMode,
    authToken: runtime.authMode === "bearer" ? async () => bearerToken : undefined,
    deviceBindingProof: async () => deviceBindingProof,
    fetch: async (outgoing) => {
      const outgoingHeaders = new Headers(outgoing.headers);
      if (runtime.authMode === "cookie" && cookie) outgoingHeaders.set("cookie", cookie);
      return globalThis.fetch(new Request(outgoing, { headers: outgoingHeaders }));
    },
  });

  const bootstrap = await bootstrapOperatorSession(
    api,
    async () => deviceBindingProof,
    { requiredCapabilities: input.requiredCapabilities },
  );
  if (!bootstrap.ok) {
    if (bootstrap.failure.code === "capability_denied") {
      return {
        ok: false,
        statusCode: 403,
        code: "auth.capability_denied",
        title: "This operator cannot perform the requested mapping action.",
      };
    }
    if (bootstrap.failure.code === "dependency_unready") {
      return {
        ok: false,
        statusCode: 503,
        code: "system.dependency_unready",
        title: "The protected operator service is unavailable.",
      };
    }
    return unauthorized();
  }

  const workspace = await api.readOperatorWorkspace({});
  if (!workspace.ok) {
    if (workspace.error.code.startsWith("auth.")) return unauthorized();
    return {
      ok: false,
      statusCode: 503,
      code: "system.dependency_unready",
      title: "The protected operator workspace is unavailable.",
    };
  }

  if (
    workspace.data.tenant_id !== bootstrap.session.facts.tenantId ||
    workspace.data.actor_id !== bootstrap.session.facts.actorId ||
    workspace.data.store_id !== input.storeId ||
    workspace.data.outlet_id !== input.outletId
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

function unauthorized(): MappingProfileAuthorizationResult {
  return {
    ok: false,
    statusCode: 401,
    code: "auth.operator_required",
    title: "An authenticated operator session is required.",
  };
}

function headerValue(value: string | string[] | undefined): string | null {
  if (typeof value === "string" && value.trim() !== "") return value.trim();
  if (Array.isArray(value)) {
    const first = value.find((item) => item.trim() !== "");
    return first?.trim() ?? null;
  }
  return null;
}

function bearerTokenFromHeader(value: string | null): string | null {
  if (!value) return null;
  const match = /^Bearer\s+(.+)$/i.exec(value);
  return match?.[1]?.trim() || null;
}
