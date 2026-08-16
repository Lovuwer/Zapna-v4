import assert from "node:assert/strict";
import test from "node:test";

import {
  establishRiderSession,
  restoreRiderSession,
} from "./rider-session-bootstrap.ts";

const UUIDS = [
  "11000000-0000-4000-8000-000000000001",
  "11000000-0000-4000-8000-000000000002",
  "11000000-0000-4000-8000-000000000003",
];
const CONTEXT = {
  actor_id: "21000000-0000-4000-8000-000000000001",
  actor_type: "tenant_member",
  tenant_id: "31000000-0000-4000-8000-000000000001",
  assurance_level: "aal1",
  capabilities: [
    "rider.delivery.read",
    "rider.delivery.claim",
    "rider.delivery.update",
    "rider.delivery.pickup",
    "rider.delivery.cod.collect",
    "rider.delivery.deliver",
    "rider.delivery.fail",
  ],
  device_binding_id: UUIDS[0],
  expires_at: "2026-08-13T00:00:00.000Z",
};

test("enrolls a rider device and accepts only the exact rider capability leaves", async () => {
  const calls = [];
  let storedProof = null;
  const client = {
    async POST(path, input) {
      calls.push({ path, input });
      if (path === "/v1/auth/session/device-bind") {
        return {
          data: {
            data: {
              client_surface: "rider_app",
              device_binding_id: UUIDS[0],
              created_at: "2026-08-12T00:00:00.000Z",
            },
          },
        };
      }
      return { data: { data: CONTEXT } };
    },
  };
  let nextUUID = 0;
  const session = await establishRiderSession({
    client,
    storage: {
      async storeZapnaDeviceBindingProof(value) {
        storedProof = value;
      },
    },
    appVersion: "1.0.0",
    runtimeVersion: "1.0.0",
    randomUUID: () => UUIDS[nextUUID++],
    randomBytes: () => new Uint8Array(32).fill(9),
    nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
  });

  assert.equal(session.actorId, CONTEXT.actor_id);
  assert.equal(session.tenantId, CONTEXT.tenant_id);
  assert.match(storedProof, new RegExp(`^v1:${UUIDS[0]}:[A-Za-z0-9_-]{43}$`));
  assert.deepEqual(calls.map((call) => call.path), [
    "/v1/auth/session/device-bind",
    "/v1/auth/session/context",
  ]);
  assert.equal(calls[0].input.body.client_surface, "rider_app");
  assert.equal(calls[1].input.body.device_binding_proof, storedProof);
});

test("restores only a current rider context for the same device binding", async () => {
  const proof = `v1:${UUIDS[0]}:abcdefghijklmnop`;
  const session = await restoreRiderSession({
    client: {
      async POST(path, input) {
        assert.equal(path, "/v1/auth/session/context");
        assert.equal(input.body.device_binding_proof, proof);
        return { data: { data: CONTEXT } };
      },
    },
    deviceBindingProof: proof,
    randomUUID: () => UUIDS[2],
    nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
  });
  assert.equal(session?.deviceBindingId, UUIDS[0]);
});

test("rejects a context missing one rider leaf", async () => {
  const client = {
    async POST(path) {
      if (path === "/v1/auth/session/device-bind") {
        return {
          data: {
            data: {
              client_surface: "rider_app",
              device_binding_id: UUIDS[0],
            },
          },
        };
      }
      return {
        data: {
          data: {
            ...CONTEXT,
            capabilities: CONTEXT.capabilities.filter(
              (capability) => capability !== "rider.delivery.cod.collect",
            ),
          },
        },
      };
    },
  };
  await assert.rejects(
    establishRiderSession({
      client,
      storage: { async storeZapnaDeviceBindingProof() {} },
      appVersion: "1.0.0",
      runtimeVersion: "1.0.0",
      randomUUID: (() => {
        let index = 0;
        return () => UUIDS[index++];
      })(),
      randomBytes: () => new Uint8Array(32).fill(9),
      nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
    }),
    /rider_session_unavailable/,
  );
});

test("resolves the verified rider session without enrolling a second device", async () => {
  const calls = [];
  let stored = 0;
  const proof = `v1:${UUIDS[0]}:abcdefghijklmnop`;
  const session = await establishRiderSession({
    client: {
      async POST(path, request) {
        calls.push({ path, request });
        return { data: { data: CONTEXT } };
      },
    },
    storage: {
      async storeZapnaDeviceBindingProof() {
        stored += 1;
      },
    },
    appVersion: "1.0.0",
    runtimeVersion: "1.0.0",
    preEnrolledDeviceBindingProof: proof,
    identityContext: {
      actor_id: CONTEXT.actor_id,
      actor_type: CONTEXT.actor_type,
      expires_at: CONTEXT.expires_at,
    },
    randomUUID: () => UUIDS[1],
    nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
  });
  assert.equal(session.deviceBindingId, UUIDS[0]);
  assert.equal(calls.length, 1);
  assert.equal(calls[0].path, "/v1/auth/session/context");
  assert.equal(calls[0].request.body.device_binding_proof, proof);
  assert.equal(stored, 0);
});
