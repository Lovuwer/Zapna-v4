import { describe, expect, it } from "vitest";
import { createOperatorDashboardApiClient } from "./api-client";

describe("operator generated client boundary", () => {
  it("rejects bearer mode without a transient provider", () => {
    expect(() => createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "bearer" })).toThrow("bearer_auth_token_provider_required");
  });

  it("rejects ambiguous cookie plus bearer configuration", () => {
    expect(() => createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "cookie", authToken: async () => "sentinel" })).toThrow("cookie_bearer_ambiguity");
  });

  it("constructs cookie mode without persisting a credential", () => {
    const client = createOperatorDashboardApiClient({ baseUrl: "https://api.example.test", authMode: "cookie", fetch: async () => new Response(null, { status: 503 }) });
    expect(client.generated).toBeTruthy();
  });

  it("unwraps generated response envelopes before exposing backend facts", async () => {
    const client = createOperatorDashboardApiClient({
      baseUrl: "https://api.example.test",
      authMode: "cookie",
      fetch: async () => new Response(JSON.stringify({ data: { upload_id: "upload-1", transfer: { url: "https://storage.example.test/post", expires_at: new Date(Date.now() + 30_000).toISOString(), fields: { policy: "p", signature: "s" } } }, meta: { api_version: "v1", request_id: "request-1", served_at: new Date().toISOString() } }), { status: 201, headers: { "content-type": "application/json" } })
    });
    const result = await client.createUpload({ kind: "fresh_produce_sheet", filename: "fixture.csv", contentType: "text/csv", sizeBytes: 12, sha256: "sha256:fixture", idempotencyKey: "idem-1", scope: { storeId: "store-1", outletId: "outlet-1" } });
    expect(result.ok).toBe(true);
    if (result.ok) expect(result.data.upload_id).toBe("upload-1");
  });
});
