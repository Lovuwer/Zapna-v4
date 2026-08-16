import { describe, expect, it, vi } from "vitest";
import { createOperatorTotpApi } from "./operator-totp-api";

describe("operator TOTP Core facade", () => {
  it("uses cookie, device-binding, idempotency, and the exact enrollment and proof routes", async () => {
    const requests: Request[] = [];
    const responses = [
      {
        status: 201,
        body: {
          data: {
            enrollment_id: "enrollment-1",
            provisioning_uri: "otpauth://totp/Zapna%3Aowner?secret=JBSWY3DPEHPK3PXP&issuer=Zapna",
            expires_in_seconds: 300
          }
        }
      },
      { status: 200, body: { data: { state: "enrolled" } } },
      {
        status: 200,
        body: {
          data: {
            proof_method: "totp",
            proof_evidence_ref: "opaque-evidence-1"
          }
        }
      }
    ];
    const api = createOperatorTotpApi({
      apiOrigin: "https://api.example.test",
      deviceBindingProof: vi.fn(async () => "v1:device:secret"),
      fetch: async (request) => {
        requests.push(request);
        const response = responses.shift()!;
        return new Response(JSON.stringify(response.body), {
          status: response.status,
          headers: { "content-type": "application/json" }
        });
      }
    });

    await expect(api.beginEnrollment({
      idempotencyKey: "totp-enrollment-start"
    })).resolves.toMatchObject({
      ok: true,
      data: { enrollmentId: "enrollment-1", expiresInSeconds: 300 }
    });
    await expect(api.confirmEnrollment({
      enrollmentId: "enrollment-1",
      totpCode: "123456",
      idempotencyKey: "totp-enrollment-confirm"
    })).resolves.toEqual({
      ok: true,
      data: { state: "enrolled" },
      status: 200
    });
    await expect(api.createChallengeEvidence({
      challengeId: "challenge-1",
      challengeNonce: "nonce-1",
      totpCode: "654321",
      idempotencyKey: "totp-challenge-evidence"
    })).resolves.toEqual({
      ok: true,
      data: {
        proofMethod: "totp",
        proofEvidenceRef: "opaque-evidence-1"
      },
      status: 200
    });

    expect(requests.map((request) => ({
      credentials: request.credentials,
      clientSurface: request.headers.get("X-Zapna-Client-Surface"),
      deviceProof: request.headers.get("X-Device-Binding-Proof"),
      idempotencyKey: request.headers.get("Idempotency-Key"),
      method: request.method,
      path: new URL(request.url).pathname
    }))).toEqual([
      {
        credentials: "include",
        clientSurface: "operator_web",
        deviceProof: "v1:device:secret",
        idempotencyKey: "totp-enrollment-start",
        method: "POST",
        path: "/v1/auth/step-up/totp/enrollments"
      },
      {
        credentials: "include",
        clientSurface: "operator_web",
        deviceProof: "v1:device:secret",
        idempotencyKey: "totp-enrollment-confirm",
        method: "POST",
        path: "/v1/auth/step-up/totp/enrollments/enrollment-1/confirm"
      },
      {
        credentials: "include",
        clientSurface: "operator_web",
        deviceProof: "v1:device:secret",
        idempotencyKey: "totp-challenge-evidence",
        method: "POST",
        path: "/v1/auth/step-up/challenges/challenge-1/totp-evidence"
      }
    ]);
    expect(await requests[0].clone().json()).toEqual({});
    expect(await requests[1].clone().json()).toEqual({ totp_code: "123456" });
    expect(await requests[2].clone().json()).toEqual({
      challenge_nonce: "nonce-1",
      totp_code: "654321"
    });
  });

  it("rejects malformed codes before they reach Core", async () => {
    const fetch = vi.fn();
    const api = createOperatorTotpApi({
      apiOrigin: "https://api.example.test",
      deviceBindingProof: async () => "v1:device:secret",
      fetch
    });

    const result = await api.createChallengeEvidence({
      challengeId: "challenge-1",
      challengeNonce: "nonce-1",
      totpCode: "12345a",
      idempotencyKey: "totp-challenge-evidence"
    });

    expect(result).toMatchObject({
      ok: false,
      error: { code: "request.validation_failed", retryable: false }
    });
    expect(fetch).not.toHaveBeenCalled();
  });
});
