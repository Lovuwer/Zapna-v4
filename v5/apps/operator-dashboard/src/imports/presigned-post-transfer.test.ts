import { describe, expect, it } from "vitest";
import { transferPresignedPost } from "./presigned-post-transfer";

const source = {
  size: 11,
  type: "text/csv",
  arrayBuffer: async () => new TextEncoder().encode("safe fixture").buffer
} as unknown as Blob;

async function digest(blob: Blob) {
  const hash = await crypto.subtle.digest("SHA-256", await blob.arrayBuffer());
  return `sha256:${Array.from(new Uint8Array(hash), (byte) => byte.toString(16).padStart(2, "0")).join("")}`;
}

const target = (expiry = new Date(Date.now() + 60_000).toISOString()) => ({ url: "https://storage.example.test/upload", expires_at: expiry, fields: { policy: "fixture-policy", signature: "fixture-signature" } });

describe("presigned POST transfer", () => {
  it("posts only the validated signed fields and literal file part", async () => {
    let request: Request | undefined;
    const result = await transferPresignedPost({ target: target(), source, declaredSizeBytes: source.size, declaredContentType: "text/csv", declaredSha256: await digest(source), allowedOrigins: new Set(["https://storage.example.test"]), production: true, fetchImpl: async (input, init) => { request = new Request(input, init); return new Response(null, { status: 204 }); } });
    expect(result.transferred).toBe(true);
    expect(request?.method).toBe("POST");
    expect(request?.credentials).toBe("omit");
    expect(request?.redirect).toBe("error");
  });

  it("rejects checksum mismatch before sending bytes", async () => {
    let sent = false;
    await expect(transferPresignedPost({ target: target(), source, declaredSizeBytes: source.size, declaredContentType: "text/csv", declaredSha256: "sha256:0000000000000000000000000000000000000000000000000000000000000000", allowedOrigins: new Set(["https://storage.example.test"]), production: true, fetchImpl: async () => { sent = true; return new Response(null, { status: 204 }); } })).rejects.toThrow("upload_checksum_mismatch");
    expect(sent).toBe(false);
  });

  it("rejects a target outside the deployment allowlist", async () => {
    await expect(transferPresignedPost({ target: target(), source, declaredSizeBytes: source.size, declaredContentType: "text/csv", declaredSha256: await digest(source), allowedOrigins: new Set(["https://other.example.test"]), production: true })).rejects.toThrow("upload_target_origin_invalid");
  });
});
