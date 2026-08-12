import assert from "node:assert/strict";
import { test } from "node:test";

import {
  completeZapnaNativePhoneCode,
  startZapnaNativePhoneCode
} from "./native-phone-code-auth.ts";

const origin = "https://identity.zapna.test";
const phone = "+919876543210";
const registrationFlow = {
  id: "11111111-1111-4111-8111-111111111111",
  type: "api",
  active: "code",
  expires_at: "2027-08-11T14:30:00Z",
  ui: {
    nodes: [{
      attributes: { name: "code", type: "text" }
    }]
  }
};
const loginFlow = {
  ...registrationFlow,
  id: "44444444-4444-4444-8444-444444444444"
};

test("native customer registration sends one Kratos code and returns only a native session token", async () => {
  const requests = [];
  const fetch = async (input) => {
    const request = input instanceof Request ? input : new Request(input);
    requests.push(request);
    if (requests.length === 1) {
      return json({ ...registrationFlow, active: undefined }, 200);
    }
    if (requests.length === 2) {
      return json(registrationFlow, 400);
    }
    return json({
      identity: { id: "22222222-2222-4222-8222-222222222222" },
      session: { id: "33333333-3333-4333-8333-333333333333", active: true },
      session_token: "ory-native-session-token"
    }, 200);
  };

  const flow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: origin,
    phoneE164: "98765 43210",
    fetch
  });
  assert.deepEqual(flow, {
    flowId: registrationFlow.id,
    kind: "registration",
    phoneE164: phone,
    expiresAt: registrationFlow.expires_at
  });
  assert.equal(new URL(requests[0].url).pathname, "/self-service/registration/api");
  assert.equal(new URL(requests[1].url).pathname, "/self-service/registration");
  assert.equal(new URL(requests[1].url).search, `?flow=${registrationFlow.id}`);
  assert.deepEqual(await requests[1].clone().json(), {
    method: "code",
    traits: { phone }
  });

  const verified = await completeZapnaNativePhoneCode({
    kratosPublicOrigin: origin,
    flow,
    code: "246810",
    fetch
  });
  assert.deepEqual(verified, { sessionToken: "ory-native-session-token" });
  assert.deepEqual(await requests[2].clone().json(), {
    method: "code",
    code: "246810",
    traits: { phone }
  });
  assert.ok(requests.every((request) => request.redirect === "error"));
  assert.ok(requests.every((request) => request.credentials === "omit"));
});

test("native customer start falls back to code login without exposing account existence", async () => {
  const requests = [];
  const fetch = async (input) => {
    const request = input instanceof Request ? input : new Request(input);
    requests.push(request);
    switch (requests.length) {
      case 1:
        return json({ ...registrationFlow, active: undefined }, 200);
      case 2:
        return json({
          ...registrationFlow,
          active: "profile",
          ui: { nodes: [], messages: [{ id: 4000007, type: "error" }] }
        }, 400);
      case 3:
        return json({ ...loginFlow, active: undefined }, 200);
      default:
        return json(loginFlow, 400);
    }
  };

  const flow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: origin,
    phoneE164: phone,
    fetch
  });
  assert.deepEqual(flow, {
    flowId: loginFlow.id,
    kind: "login",
    phoneE164: phone,
    expiresAt: loginFlow.expires_at
  });
  assert.deepEqual(requests.map((request) => new URL(request.url).pathname), [
    "/self-service/registration/api",
    "/self-service/registration",
    "/self-service/login/api",
    "/self-service/login"
  ]);
  assert.deepEqual(await requests[3].clone().json(), {
    method: "code",
    identifier: phone
  });
});

test("native phone code permits only the Android emulator loopback alias over HTTP", async () => {
  const requests = [];
  const fetch = async (input) => {
    const request = input instanceof Request ? input : new Request(input);
    requests.push(request);
    return requests.length === 1
      ? json({ ...registrationFlow, active: undefined }, 200)
      : json(registrationFlow, 400);
  };

  const flow = await startZapnaNativePhoneCode({
    kratosPublicOrigin: "http://10.0.2.2:4433",
    phoneE164: phone,
    fetch
  });

  assert.equal(flow.flowId, registrationFlow.id);
  assert.ok(requests.every((request) => new URL(request.url).origin === "http://10.0.2.2:4433"));

  await assert.rejects(
    startZapnaNativePhoneCode({
      kratosPublicOrigin: "http://192.168.1.20:4433",
      phoneE164: phone,
      fetch
    }),
    (error) => error?.code === "provider_unavailable"
  );
});

function json(value, status) {
  return new Response(JSON.stringify(value), {
    status,
    headers: { "content-type": "application/json" }
  });
}
