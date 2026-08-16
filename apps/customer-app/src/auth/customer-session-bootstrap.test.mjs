import assert from "node:assert/strict";
import { test } from "node:test";

import { establishCustomerSession } from "./customer-session-bootstrap.ts";

test("customer session bootstrap binds the verified token without client-owned actor or tenant ids", async () => {
  const calls = [];
  const storedProofs = [];
  const client = {
    async POST(path, request) {
      calls.push({ path, request });
      if (path === "/v1/auth/session/device-bind") {
        return {
          data: {
            data: {
              client_surface: "customer_app",
              created_at: "2026-08-11T15:00:00Z",
              device_binding_id: "10000000-0000-4000-8000-000000000001"
            },
            meta: {}
          },
          response: new Response(null, { status: 201 })
        };
      }
      return {
        data: {
          data: {
            actor_id: "10000000-0000-4000-8000-000000000002",
            actor_type: "customer",
            assurance_level: "aal1",
            capabilities: ["auth.session.context"],
            device_binding_id: "10000000-0000-4000-8000-000000000001",
            expires_at: "2027-08-11T15:00:00Z",
            tenant_id: "10000000-0000-4000-8000-000000000003"
          },
          meta: {}
        },
        response: new Response(null, { status: 200 })
      };
    }
  };

  const session = await establishCustomerSession({
    client,
    storage: {
      async storeZapnaDeviceBindingProof(proof) {
        storedProofs.push(proof);
      }
    },
    appVersion: "0.0.0",
    runtimeVersion: "expo-android",
    randomUUID: (() => {
      const ids = [
        "10000000-0000-4000-8000-000000000001",
        "10000000-0000-4000-8000-000000000004",
        "10000000-0000-4000-8000-000000000005"
      ];
      return () => ids.shift();
    })(),
    randomBytes: (size) => new Uint8Array(size).fill(42),
    nowMs: Date.parse("2026-08-11T15:00:00Z")
  });

  assert.equal(session.actorId, "10000000-0000-4000-8000-000000000002");
  assert.equal(session.tenantId, "10000000-0000-4000-8000-000000000003");
  assert.equal(calls.length, 2);
  assert.equal(calls[0].path, "/v1/auth/session/device-bind");
  assert.deepEqual(Object.keys(calls[0].request.body).sort(), [
    "app_version",
    "client_surface",
    "device_binding_id",
    "device_binding_secret",
    "runtime_version"
  ]);
  assert.equal(calls[0].request.body.client_surface, "customer_app");
  assert.equal(calls[0].request.body.device_binding_secret.length, 43);
  assert.ok(!("actor_id" in calls[0].request.body));
  assert.ok(!("tenant_id" in calls[0].request.body));
  assert.equal(calls[1].path, "/v1/auth/session/context");
  assert.equal(storedProofs.length, 1);
  assert.equal(calls[1].request.body.device_binding_proof, storedProofs[0]);
  assert.match(storedProofs[0], /^v1:10000000-0000-4000-8000-000000000001:[A-Za-z0-9_-]{43}$/);
});

test("customer session bootstrap never stores a proof when context validation fails", async () => {
  let stored = false;
  const client = {
    async POST(path) {
      if (path === "/v1/auth/session/device-bind") {
        return {
          data: {
            data: {
              client_surface: "customer_app",
              created_at: "2026-08-11T15:00:00Z",
              device_binding_id: "10000000-0000-4000-8000-000000000011"
            },
            meta: {}
          },
          response: new Response(null, { status: 201 })
        };
      }
      return {
        error: {
          code: "auth.device_binding_invalid",
          title: "Device binding invalid",
          retryable: false
        },
        response: new Response(null, { status: 401 })
      };
    }
  };

  await assert.rejects(establishCustomerSession({
    client,
    storage: {
      async storeZapnaDeviceBindingProof() {
        stored = true;
      }
    },
    appVersion: "0.0.0",
    runtimeVersion: "expo-android",
    randomUUID: (() => {
      const ids = [
        "10000000-0000-4000-8000-000000000011",
        "10000000-0000-4000-8000-000000000012",
        "10000000-0000-4000-8000-000000000013"
      ];
      return () => ids.shift();
    })(),
    randomBytes: (size) => new Uint8Array(size).fill(7),
    nowMs: Date.parse("2026-08-11T15:00:00Z")
  }), /customer_session_unavailable/);
  assert.equal(stored, false);
});

test("customer session bootstrap resolves the full context without another device-bind call", async () => {
  const calls = [];
  let stored = 0;
  const deviceBindingID = "10000000-0000-4000-8000-000000000021";
  const actorID = "10000000-0000-4000-8000-000000000022";
  const proof = `v1:${deviceBindingID}:abcdefghijklmnop`;
  const session = await establishCustomerSession({
    client: {
      async POST(path, request) {
        calls.push({ path, request });
        return {
          data: {
            data: {
              actor_id: actorID,
              actor_type: "customer",
              tenant_id: "10000000-0000-4000-8000-000000000023",
              device_binding_id: deviceBindingID,
              expires_at: "2027-08-11T15:00:00Z",
              capabilities: ["auth.session.context"],
            },
          },
        };
      },
    },
    storage: {
      async storeZapnaDeviceBindingProof() {
        stored += 1;
      },
    },
    appVersion: "0.0.0",
    runtimeVersion: "expo-android",
    preEnrolledDeviceBindingProof: proof,
    identityContext: {
      actor_id: actorID,
      actor_type: "customer",
      expires_at: "2027-08-11T15:00:00Z",
    },
    randomUUID: () => "10000000-0000-4000-8000-000000000024",
    nowMs: Date.parse("2027-08-11T14:00:00Z"),
  });
  assert.equal(session.deviceBindingId, deviceBindingID);
  assert.equal(calls.length, 1);
  assert.equal(calls[0].path, "/v1/auth/session/context");
  assert.equal(calls[0].request.body.device_binding_proof, proof);
  assert.equal(stored, 0);
});
