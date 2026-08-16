import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

import {
  applyRiderAction,
  deliveryAddressLabel,
  listRiderTasks,
} from "./rider-workflow.ts";

const ORDER = {
  order_id: "41000000-0000-4000-8000-000000000001",
  order_number: "ZP-201",
  status: "packed",
  payment_method: "cod",
  subtotal_paise: 12500,
  delivery_fee_paise: 2500,
  total_paise: 15000,
  cod_due_paise: 15000,
  cod_collected_paise: 0,
  delivery_task_id: "51000000-0000-4000-8000-000000000001",
  delivery_task_state: "available",
  lines: [],
  updated_at: "2026-08-12T00:00:00.000Z",
  version: 1,
  window_snapshot: {},
};

test("reads the server-owned rider delivery queue", async () => {
  const tasks = await listRiderTasks({
    async GET(path) {
      assert.equal(path, "/v1/rider/delivery-tasks");
      return { data: { data: [ORDER] } };
    },
  });
  assert.equal(tasks[0].order_id, ORDER.order_id);
});

test("records exact COD through the generated rider action boundary", async () => {
  const calls = [];
  const result = await applyRiderAction(
    {
      async POST(path, input) {
        calls.push({ path, input });
        return {
          data: {
            data: {
              order_id: ORDER.order_id,
              order_number: ORDER.order_number,
              status: "out_for_delivery",
              task_state: "out_for_delivery",
              version: 4,
              cod_due_paise: ORDER.cod_due_paise,
              cod_collected_paise: ORDER.cod_due_paise,
            },
          },
        };
      },
    },
    {
      orderId: ORDER.order_id,
      action: "cod_collected",
      codPaise: ORDER.cod_due_paise,
      idempotencyKey: "rider-action-000000000001",
    },
  );
  assert.equal(result.cod_collected_paise, ORDER.cod_due_paise);
  assert.equal(
    calls[0].input.params.header["Idempotency-Key"],
    "rider-action-000000000001",
  );
  assert.equal(calls[0].input.body.cod_paise, ORDER.cod_due_paise);
});

test("requires an allowlisted reason only for failed delivery", async () => {
  const client = { async POST() { throw new Error("must not call"); } };
  await assert.rejects(
    applyRiderAction(client, {
      orderId: ORDER.order_id,
      action: "delivery_failed",
      idempotencyKey: "rider-action-000000000002",
    }),
    /rider_action_invalid/,
  );
  await assert.rejects(
    applyRiderAction(client, {
      orderId: ORDER.order_id,
      action: "delivered",
      failureReason: "customer_refused",
      idempotencyKey: "rider-action-000000000003",
    }),
    /rider_action_invalid/,
  );
});

test("rider mutations use Expo secure randomness on React Native", async () => {
  const source = await readFile(
    new URL("../../app/index.tsx", import.meta.url),
    "utf8",
  );
  assert.match(source, /import \* as ExpoCrypto from "expo-crypto"/);
  assert.match(source, /ExpoCrypto\.getRandomValues\(new Uint8Array\(16\)\)/);
  assert.doesNotMatch(source, /globalThis\.crypto\?\.randomUUID/);
});

test("uses only safe server address fields for the navigation label", () => {
  assert.equal(
    deliveryAddressLabel({
      address_line_1: "12 Market Road",
      locality: "Kochi",
      postal_code: "682001",
      receiver_phone: "+919999999999",
    }),
    "12 Market Road, Kochi, 682001",
  );
  assert.equal(deliveryAddressLabel({ receiver_phone: "+919999999999" }), null);
});
