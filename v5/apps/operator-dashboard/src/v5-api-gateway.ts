import { parseCanonicalOrigin } from "./config/operator-runtime-config";

type GatewayFetch = (request: Request) => Promise<Response>;

export type V5ApiGatewayOptions = Readonly<{
  apiOrigin?: string;
  fetch?: GatewayFetch;
}>;

export function createV5ApiGateway(options: V5ApiGatewayOptions = {}) {
  return async (request: Request): Promise<Response> => {
    let apiOrigin: string;
    try {
      const configuredOrigin = options.apiOrigin ?? process.env.ZAPNA_V5_API_ORIGIN;
      apiOrigin = parseCanonicalOrigin(
        configuredOrigin,
        {
          // The V5 API is a server-to-server hop. Production deployments still
          // require HTTPS, but the local Owner-Run harness deliberately binds
          // both processes to loopback and must not require fake local TLS.
          production: process.env.NODE_ENV === "production" && !isExplicitLoopbackHttp(configuredOrigin),
          field: "v5_api_origin",
        },
      );
    } catch {
      return dependencyUnavailable();
    }

    const incoming = new URL(request.url);
    const upstream = new URL(incoming.pathname + incoming.search, apiOrigin);
    const headers = new Headers(request.headers);
    for (const name of ["host", "connection", "content-length", "transfer-encoding"]) {
      headers.delete(name);
    }

    const hasBody = request.method !== "GET" && request.method !== "HEAD";
    const body = hasBody ? new Uint8Array(await request.arrayBuffer()) : undefined;

    let response: Response;
    try {
      const fetchImpl = options.fetch ?? globalThis.fetch;
      response = await fetchImpl(new Request(upstream, {
        method: request.method,
        headers,
        ...(body ? { body } : {}),
        redirect: "manual",
      }));
    } catch {
      return dependencyUnavailable();
    }

    const responseBody = response.status === 204 || response.status === 304
      ? null
      : new Uint8Array(await response.arrayBuffer());
    const responseHeaders = forwardedResponseHeaders(response.headers);
    return new Response(responseBody, {
      status: response.status,
      headers: responseHeaders,
    });
  };
}

function isExplicitLoopbackHttp(value: unknown): boolean {
  if (typeof value !== "string" || value.trim() === "") return false;
  try {
    const url = new URL(value);
    return url.protocol === "http:" &&
      (url.hostname === "127.0.0.1" || url.hostname === "localhost") &&
      url.port !== "" &&
      url.username === "" &&
      url.password === "" &&
      url.pathname === "/" &&
      url.search === "" &&
      url.hash === "";
  } catch {
    return false;
  }
}

function forwardedResponseHeaders(source: Headers): Headers {
  const headers = new Headers(source);
  for (const name of ["connection", "content-length", "transfer-encoding"]) {
    headers.delete(name);
  }

  const getSetCookie = (source as Headers & { getSetCookie?: () => string[] }).getSetCookie;
  if (typeof getSetCookie === "function") {
    headers.delete("set-cookie");
    for (const cookie of getSetCookie.call(source)) headers.append("set-cookie", cookie);
  }

  return headers;
}

function dependencyUnavailable(): Response {
  return Response.json({
    code: "system.dependency_unready",
    title: "The V5 API is unavailable.",
    retryable: true,
  }, { status: 503 });
}
