import { describe, expect, it, vi } from "vitest";
import { createV5ApiGateway } from "./v5-api-gateway";

describe("V5 API gateway", () => {
  it("forwards same-origin auth, scope and JSON requests to the standalone API", async () => {
    let seen: Request | undefined;
    const gateway = createV5ApiGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: async (request) => {
        seen = request;
        return Response.json({ ok: true }, { status: 201 });
      },
    });

    const body = JSON.stringify({ upload_id: "upload-1" });
    const response = await gateway(new Request(
      "https://operator.example.test/v1/imports/parse-runs?proof=1",
      {
        method: "POST",
        headers: {
          cookie: "zapna_session=opaque-session",
          "content-type": "application/json",
          "idempotency-key": "idem-1",
          "x-device-binding-proof": "opaque-device-proof",
          "x-zapna-store-id": "store-1",
          "x-zapna-outlet-id": "outlet-1",
        },
        body,
      },
    ));

    expect(response.status).toBe(201);
    expect(seen?.url).toBe("https://v5-api.example.test/v1/imports/parse-runs?proof=1");
    expect(seen?.headers.get("cookie")).toBe("zapna_session=opaque-session");
    expect(seen?.headers.get("content-type")).toBe("application/json");
    expect(seen?.headers.get("idempotency-key")).toBe("idem-1");
    expect(seen?.headers.get("x-device-binding-proof")).toBe("opaque-device-proof");
    expect(seen?.headers.get("x-zapna-store-id")).toBe("store-1");
    expect(seen?.headers.get("x-zapna-outlet-id")).toBe("outlet-1");
    expect(await seen!.text()).toBe(body);
  });

  it("forwards multipart payload bytes without text conversion", async () => {
    const bytes = Uint8Array.from([0x00, 0xff, 0x41, 0x0d, 0x0a, 0x80]);
    let seen: Request | undefined;
    const gateway = createV5ApiGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: async (request) => {
        seen = request;
        return new Response(null, { status: 204 });
      },
    });

    const response = await gateway(new Request(
      "https://operator.example.test/v1/uploads/transfer/upload-1",
      {
        method: "POST",
        headers: { "content-type": "multipart/form-data; boundary=zapna-boundary" },
        body: bytes,
      },
    ));

    expect(response.status).toBe(204);
    expect(seen?.headers.get("content-type")).toBe("multipart/form-data; boundary=zapna-boundary");
    expect(new Uint8Array(await seen!.arrayBuffer())).toEqual(bytes);
  });

  it("preserves upstream status, response bytes and Set-Cookie headers", async () => {
    const responseHeaders = new Headers({ "content-type": "application/octet-stream" });
    responseHeaders.append("set-cookie", "zapna_session=first; Path=/; HttpOnly; Secure; SameSite=Lax");
    responseHeaders.append("set-cookie", "zapna_device=second; Path=/; HttpOnly; Secure; SameSite=Lax");
    const bytes = Uint8Array.from([0xde, 0xad, 0xbe, 0xef]);
    const gateway = createV5ApiGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: async () => new Response(bytes, { status: 207, headers: responseHeaders }),
    });

    const response = await gateway(new Request("https://operator.example.test/v1/auth/otp/verify", {
      method: "POST",
      body: "{}",
      headers: { "content-type": "application/json" },
    }));

    expect(response.status).toBe(207);
    expect(response.headers.get("content-type")).toBe("application/octet-stream");
    expect(new Uint8Array(await response.arrayBuffer())).toEqual(bytes);
    const getSetCookie = (response.headers as Headers & { getSetCookie?: () => string[] }).getSetCookie;
    const cookies = typeof getSetCookie === "function"
      ? getSetCookie.call(response.headers)
      : [response.headers.get("set-cookie") ?? ""];
    expect(cookies.join("\n")).toContain("zapna_session=first");
    expect(cookies.join("\n")).toContain("zapna_device=second");
  });

  it("fails closed when the server-only V5 API origin is missing or unreachable", async () => {
    const missing = createV5ApiGateway({ apiOrigin: "" });
    const missingResponse = await missing(new Request("https://operator.example.test/v1/auth/session/context", { method: "POST" }));
    expect(missingResponse.status).toBe(503);
    expect(await missingResponse.json()).toMatchObject({ code: "system.dependency_unready" });

    const unreachable = createV5ApiGateway({
      apiOrigin: "https://v5-api.example.test",
      fetch: async () => {
        throw new Error("unreachable");
      },
    });
    const unreachableResponse = await unreachable(new Request("https://operator.example.test/v1/operator/workspace"));
    expect(unreachableResponse.status).toBe(503);
    expect(await unreachableResponse.json()).toMatchObject({ code: "system.dependency_unready" });
  });

  it("allows only explicit loopback HTTP for the production local Owner-Run hop", async () => {
    vi.stubEnv("NODE_ENV", "production");
    try {
      let loopbackUrl = "";
      const loopback = createV5ApiGateway({
        apiOrigin: "http://127.0.0.1:3108",
        fetch: async (request) => {
          loopbackUrl = request.url;
          return Response.json({ ok: true });
        },
      });
      const allowed = await loopback(new Request("https://operator.example.test/api/v1/test"));
      expect(allowed.status).toBe(200);
      expect(loopbackUrl).toBe("http://127.0.0.1:3108/api/v1/test");

      const remoteHttp = createV5ApiGateway({
        apiOrigin: "http://v5-api.example.test:3108",
        fetch: async () => Response.json({ ok: true }),
      });
      const rejected = await remoteHttp(new Request("https://operator.example.test/api/v1/test"));
      expect(rejected.status).toBe(503);
      expect(await rejected.json()).toMatchObject({ code: "system.dependency_unready" });
    } finally {
      vi.unstubAllEnvs();
    }
  });
});
