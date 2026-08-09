import { describe, expect, it, vi } from "vitest";
import {
  completeKratosCodeLogin,
  KratosCodeLoginError,
  normalizeIndiaOperatorPhone,
  startKratosCodeLogin
} from "./kratos-code-login";

const flow = {
  id: "flow-owner-login-123",
  ui: {
    nodes: [{
      attributes: {
        name: "csrf_token",
        value: "csrf-owner-login-123"
      }
    }]
  }
};
const browserOrigin = globalThis.location.origin;

describe("Kratos phone-code login", () => {
  it("starts a browser-cookie code flow without persisting or logging the phone", async () => {
    const requests: Request[] = [];
    const fetchMock = vi.fn(async (input: URL | RequestInfo) => {
      const request = input instanceof Request ? input : new Request(input);
      requests.push(request);
      return requests.length === 1
        ? json(flow, 200)
        : json(flow, 400);
    });
    const result = await startKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      ownerPhone: "98765 43210",
      fetch: fetchMock as typeof globalThis.fetch
    });
    expect(result).toEqual({
      flowId: flow.id,
      csrfToken: "csrf-owner-login-123",
      identifier: "+919876543210"
    });
    expect(requests.map((request) => [
      request.method,
      new URL(request.url).pathname,
      new URL(request.url).search
    ])).toEqual([
      ["GET", "/self-service/login/browser", ""],
      ["POST", "/self-service/login", `?flow=${flow.id}`]
    ]);
    expect(await requests[1].clone().json()).toEqual({
      method: "code",
      identifier: "+919876543210",
      csrf_token: "csrf-owner-login-123"
    });
    expect(requests.every((request) => request.redirect === "error")).toBe(true);
    expect(requests.every((request) => request.credentials === "include")).toBe(true);
  });

  it("completes the same browser flow without exposing a bearer token", async () => {
    const requests: Request[] = [];
    const fetchMock = vi.fn(async (input: URL | RequestInfo) => {
      requests.push(input instanceof Request ? input : new Request(input));
      return json({
        session: { id: "session-safe-shape" }
      }, 200);
    });
    await expect(completeKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      flow: {
        flowId: flow.id,
        csrfToken: "csrf-owner-login-123",
        identifier: "+919876543210"
      },
      code: "123456",
      fetch: fetchMock as typeof globalThis.fetch
    })).resolves.toEqual({ authenticated: true });
    expect(await requests[0].clone().json()).toEqual({
      method: "code",
      code: "123456",
      identifier: "+919876543210",
      csrf_token: "csrf-owner-login-123"
    });
    expect(requests[0].credentials).toBe("include");
  });

  it("maps a rejected code to one safe error", async () => {
    await expect(completeKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      flow: {
        flowId: flow.id,
        csrfToken: "csrf-owner-login-123",
        identifier: "+919876543210"
      },
      code: "123456",
      fetch: async () => json(flow, 400)
    })).rejects.toMatchObject({
      code: "invalid_code",
      retryable: false
    } satisfies Partial<KratosCodeLoginError>);
  });

  it("fails closed on redirects, cross-origin configuration, and malformed success", async () => {
    await expect(startKratosCodeLogin({
      kratosPublicOrigin: `${browserOrigin}/path`,
      ownerPhone: "9876543210",
      fetch: vi.fn()
    })).rejects.toMatchObject({ code: "provider_unavailable" });
    await expect(startKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      ownerPhone: "9876543210",
      fetch: async () => Response.redirect("https://evil.example.test")
    })).rejects.toMatchObject({ code: "provider_unavailable" });
    await expect(completeKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      flow: {
        flowId: flow.id,
        csrfToken: "csrf-owner-login-123",
        identifier: "+919876543210"
      },
      code: "123456",
      fetch: async () => json({ session: {} }, 200)
    })).rejects.toMatchObject({ code: "provider_unavailable" });
    await expect(completeKratosCodeLogin({
      kratosPublicOrigin: browserOrigin,
      flow: {
        flowId: flow.id,
        csrfToken: "csrf-owner-login-123",
        identifier: "+919876543210"
      },
      code: "123456",
      fetch: async () => json({ session: {}, session_token: "must-not-reach-js" }, 200)
    })).rejects.toMatchObject({ code: "provider_unavailable" });
  });

  it("normalizes only valid Indian mobile numbers", () => {
    expect(normalizeIndiaOperatorPhone("+91 98765-43210")).toBe("+919876543210");
    expect(normalizeIndiaOperatorPhone("9876543210")).toBe("+919876543210");
    expect(() => normalizeIndiaOperatorPhone("1234567890")).toThrow("invalid_input");
    expect(() => normalizeIndiaOperatorPhone("+1 9876543210")).toThrow("invalid_input");
  });
});

function json(value: unknown, status: number): Response {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "content-type": "application/json" }
  });
}
