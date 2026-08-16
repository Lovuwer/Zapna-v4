import assert from "node:assert/strict";
import test from "node:test";

import {
  establishPickerSession,
  restorePickerSession,
} from "./picker-session-bootstrap.ts";

const UUIDS = [
  "10000000-0000-4000-8000-000000000001",
  "10000000-0000-4000-8000-000000000002",
  "10000000-0000-4000-8000-000000000003",
];
const CONTEXT = {
  actor_id: "20000000-0000-4000-8000-000000000001",
  actor_type: "tenant_member",
  tenant_id: "30000000-0000-4000-8000-000000000001",
  assurance_level: "aal1",
  capabilities: [
    "picker.task.read",
    "picker.task.claim",
    "picker.task.update",
    "picker.task.pack",
  ],
  device_binding_id: UUIDS[0],
  expires_at: "2026-08-13T00:00:00.000Z",
};

test("enrolls a picker device and validates the exact picker session leaves", async () => {
  const calls = [];
  let storedProof = null;
  const client = {
    async POST(path, input) {
      calls.push({ path, input });
      if (path === "/v1/auth/session/device-bind") {
        return {
          data: {
            data: {
              client_surface: "picker_app",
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
  const session = await establishPickerSession({
    client,
    storage: {
      async storeZapnaDeviceBindingProof(value) {
        storedProof = value;
      },
    },
    appVersion: "1.0.0",
    runtimeVersion: "1.0.0",
    randomUUID: () => UUIDS[nextUUID++],
    randomBytes: () => new Uint8Array(32).fill(7),
    nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
  });

  assert.equal(session.actorId, CONTEXT.actor_id);
  assert.equal(session.tenantId, CONTEXT.tenant_id);
  assert.equal(session.deviceBindingId, UUIDS[0]);
  assert.match(storedProof, new RegExp(`^v1:${UUIDS[0]}:[A-Za-z0-9_-]{43}$`));
  assert.deepEqual(calls.map((call) => call.path), [
    "/v1/auth/session/device-bind",
    "/v1/auth/session/context",
  ]);
  assert.equal(calls[0].input.body.client_surface, "picker_app");
  assert.equal(calls[1].input.body.device_binding_proof, storedProof);
});

test("restores only a current picker context with every required capability", async () => {
  const proof = `v1:${UUIDS[0]}:abcdefghijklmnop`;
  const client = {
    async POST(path, input) {
      assert.equal(path, "/v1/auth/session/context");
      assert.equal(input.body.device_binding_proof, proof);
      return { data: { data: CONTEXT } };
    },
  };
  const session = await restorePickerSession({
    client,
    deviceBindingProof: proof,
    randomUUID: () => UUIDS[2],
    nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
  });
  assert.equal(session?.actorId, CONTEXT.actor_id);
});

test("rejects a context missing a picker capability", async () => {
  const client = {
    async POST() {
      return {
        data: {
          data: {
            ...CONTEXT,
            capabilities: CONTEXT.capabilities.filter(
              (capability) => capability !== "picker.task.pack",
            ),
          },
        },
      };
    },
  };
  await assert.rejects(
    establishPickerSession({
      client,
      storage: { async storeZapnaDeviceBindingProof() {} },
      appVersion: "1.0.0",
      runtimeVersion: "1.0.0",
      randomUUID: (() => {
        let index = 0;
        return () => UUIDS[index++];
      })(),
      randomBytes: () => new Uint8Array(32).fill(7),
      nowMs: Date.parse("2026-08-12T00:00:00.000Z"),
    }),
    /picker_session_unavailable/,
  );
});

test("resolves the verified picker session without enrolling a second device", async () => {
  const calls = [];
  let stored = 0;
  const proof = `v1:${UUIDS[0]}:abcdefghijklmnop`;
  const session = await establishPickerSession({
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
