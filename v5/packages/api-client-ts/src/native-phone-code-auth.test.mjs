import assert from "node:assert/strict";
import { test } from "node:test";

import {
  ZapnaNativePhoneCodeError,
  completeZapnaBrowserPhoneCode,
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode,
} from "./native-phone-code-auth.ts";

const phone = "+919876543210";
const nowMs = Date.parse("2027-08-11T14:30:00Z");
const deviceBindingID = "11111111-1111-4111-8111-111111111111";

test("native phone code uses the Core OTP contract and returns the exact device proof for storage", async () => {
  const calls = [];
  const client = {
    async POST(path, request) {
      calls.push({ path, request });
      if (path === "/v1/auth/otp/send") {
        return {
          data: {
            data: {
              delivery_hint: "sent",
              expires_in_seconds: 300,
              proof_flow_ref: "core-proof-flow-1",
              retry_after_seconds: 30,
            },
          },
        };
      }
      return {
        data: {
          data: {
            identity_context: {
              actor_id: "22222222-2222-4222-8222-222222222222",
              actor_type: "customer",
              tenant_id: "33333333-3333-4333-8333-333333333333",
              device_binding_id: deviceBindingID,
              expires_at: "2027-08-11T15:30:00Z",
              capabilities: ["auth.session.context"],
            },
          },
        },
        response: new Response(null, {
          status: 200,
          headers: { "X-Zapna-Native-Session": "core-native-session-token-1234" },
        }),
      };
    },
  };

  const flow = await startZapnaNativePhoneCode({
    client,
    clientSurface: "customer_app",
    phoneE164: "98765 43210",
    nowMs,
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(42),
  });
  const proof = `v1:${deviceBindingID}:${"KioqKioqKioqKioqKioqKioqKioqKioqKioqKioqKio"}`;
  assert.deepEqual(flow, {
    flowId: "core-proof-flow-1",
    kind: "registration",
    phoneE164: phone,
    expiresAt: "2027-08-11T14:35:00.000Z",
    verificationIdempotencyKey: deviceBindingID,
    deviceBindingProof: proof,
  });
  assert.deepEqual(calls[0], {
    path: "/v1/auth/otp/send",
    request: {
      body: {
        client_surface: "customer_app",
        phone_e164: phone,
        purpose: "login",
        register_if_missing: true,
      },
      params: { header: { "Idempotency-Key": deviceBindingID } },
      signal: undefined,
    },
  });

  const verified = await completeZapnaNativePhoneCode({
    client,
    clientSurface: "customer_app",
    appVersion: "1.2.3",
    runtimeVersion: "customer-1.2.3",
    flow,
    code: "246810",
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(42),
  });
  assert.equal(verified.sessionToken, "core-native-session-token-1234");
  assert.equal(verified.deviceBindingProof, proof);
  assert.deepEqual(calls[1], {
    path: "/v1/auth/otp/verify",
    request: {
      body: {
        proof_flow_ref: "core-proof-flow-1",
        phone_e164: phone,
        otp_code: "246810",
        device_binding_proof: proof,
        client_surface: "customer_app",
        app_version: "1.2.3",
        runtime_version: "customer-1.2.3",
      },
      params: { header: { "Idempotency-Key": deviceBindingID } },
      signal: undefined,
    },
  });
  assert.equal(verified.identityContext.device_binding_id, deviceBindingID);
});

test("native phone code encodes device proof without a browser btoa global", async () => {
  const originalBtoa = globalThis.btoa;
  globalThis.btoa = undefined;
  try {
    const flow = await startZapnaNativePhoneCode({
      client: {
        async POST() {
          return {
            data: {
              data: {
                expires_in_seconds: 300,
                proof_flow_ref: "core-proof-flow-no-btoa",
              },
            },
          };
        },
      },
      clientSurface: "customer_app",
      phoneE164: phone,
      randomUUID: () => deviceBindingID,
      randomBytes: (size) => new Uint8Array(size).fill(42),
    });
    assert.equal(
      flow.deviceBindingProof,
      `v1:${deviceBindingID}:KioqKioqKioqKioqKioqKioqKioqKioqKioqKioqKio`,
    );
  } finally {
    globalThis.btoa = originalBtoa;
  }
});

test("native staff OTPs never ask Core to register an account and preserve invalid-code failures", async () => {
  const calls = [];
  const client = {
    async POST(path, request) {
      calls.push({ path, request });
      if (path === "/v1/auth/otp/send") {
        return {
          data: {
            data: {
              expires_in_seconds: 300,
              proof_flow_ref: "core-proof-flow-2",
            },
          },
        };
      }
      return {
        error: { code: "auth.otp_invalid" },
        response: new Response(null, { status: 400 }),
      };
    },
  };
  const flow = await startZapnaNativePhoneCode({
    client,
    clientSurface: "picker_app",
    phoneE164: phone,
    nowMs,
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(7),
  });
  assert.equal(calls[0].request.body.register_if_missing, false);

  await assert.rejects(
    completeZapnaNativePhoneCode({
      client,
      clientSurface: "picker_app",
      appVersion: "1.2.3",
      runtimeVersion: "picker-1.2.3",
      flow,
      code: "246810",
      randomUUID: () => deviceBindingID,
      randomBytes: (size) => new Uint8Array(size).fill(7),
    }),
    (error) => error instanceof ZapnaNativePhoneCodeError && error.code === "invalid_code",
  );
});

test("native phone code rejects a verify response without the bearer header", async () => {
  const client = {
    async POST(path) {
      if (path === "/v1/auth/otp/send") {
        return { data: { data: { expires_in_seconds: 300, proof_flow_ref: "core-proof-flow-3" } } };
      }
      return {
        data: { data: { identity_context: { actor_id: "actor" } } },
        response: new Response(null, { status: 200 }),
      };
    },
  };
  const flow = await startZapnaNativePhoneCode({
    client,
    clientSurface: "rider_app",
    phoneE164: phone,
    nowMs,
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(7),
  });
  await assert.rejects(
    completeZapnaNativePhoneCode({
      client,
      clientSurface: "rider_app",
      appVersion: "1.2.3",
      runtimeVersion: "rider-1.2.3",
      flow,
      code: "246810",
      randomUUID: () => deviceBindingID,
      randomBytes: (size) => new Uint8Array(size).fill(7),
    }),
    (error) => error instanceof ZapnaNativePhoneCodeError && error.code === "provider_unavailable",
  );
});

test("browser phone code relies on the HttpOnly cookie and returns only the enrolled proof", async () => {
  const client = {
    async POST(path) {
      if (path === "/v1/auth/otp/send") {
        return { data: { data: { expires_in_seconds: 300, proof_flow_ref: "core-proof-flow-browser" } } };
      }
      return {
        data: { data: { identity_context: { actor_type: "tenant_member" } } },
        response: new Response(null, { status: 200 }),
      };
    },
  };
  const flow = await startZapnaNativePhoneCode({
    client,
    clientSurface: "operator_web",
    phoneE164: phone,
    nowMs,
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(9),
  });
  const verified = await completeZapnaBrowserPhoneCode({
    client,
    clientSurface: "operator_web",
    appVersion: "operator-dashboard-0.0.0",
    runtimeVersion: "browser",
    flow,
    code: "246810",
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(9),
  });
  assert.match(verified.deviceBindingProof, /^v1:/);
  assert.deepEqual(verified.identityContext, { actor_type: "tenant_member" });
  assert.equal("sessionToken" in verified, false);
});

test("lost verify responses retry with the exact same phone proof and idempotency key", async () => {
  const verifyRequests = [];
  const client = {
    async POST(path, request) {
      if (path === "/v1/auth/otp/send") {
        return { data: { data: { expires_in_seconds: 300, proof_flow_ref: "core-proof-flow-retry" } } };
      }
      verifyRequests.push(request);
      if (verifyRequests.length === 1) {
        throw new TypeError("simulated response loss");
      }
      return {
        data: { data: { identity_context: { actor_type: "customer" } } },
        response: new Response(null, {
          status: 200,
          headers: { "X-Zapna-Native-Session": "replacement-session-token-1234" },
        }),
      };
    },
  };
  const flow = await startZapnaNativePhoneCode({
    client,
    clientSurface: "customer_app",
    phoneE164: phone,
    nowMs,
    randomUUID: () => deviceBindingID,
    randomBytes: (size) => new Uint8Array(size).fill(5),
  });
  const completion = {
    client,
    clientSurface: "customer_app",
    appVersion: "1.2.3",
    runtimeVersion: "customer-1.2.3",
    flow,
    code: "246810",
  };
  await assert.rejects(completeZapnaNativePhoneCode(completion), TypeError);
  const recovered = await completeZapnaNativePhoneCode(completion);

  assert.equal(recovered.sessionToken, "replacement-session-token-1234");
  assert.equal(verifyRequests.length, 2);
  assert.deepEqual(verifyRequests[1], verifyRequests[0]);
});
