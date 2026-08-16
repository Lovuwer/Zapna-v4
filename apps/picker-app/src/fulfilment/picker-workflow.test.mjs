import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";

import {
  applyPickerAction,
  listPickerTasks,
} from "./picker-workflow.ts";

const ORDER = {
  order_id: "40000000-0000-4000-8000-000000000001",
  order_number: "ZP-101",
  status: "confirmed",
  payment_method: "cod",
  subtotal_paise: 12500,
  delivery_fee_paise: 2500,
  total_paise: 15000,
  cod_due_paise: 15000,
  cod_collected_paise: 0,
  picker_task_id: "50000000-0000-4000-8000-000000000001",
  picker_task_state: "available",
  lines: [
    {
      order_line_id: "60000000-0000-4000-8000-000000000001",
      listing_id: "70000000-0000-4000-8000-000000000001",
      product_id: "80000000-0000-4000-8000-000000000001",
      approved_name: "Pilot rice",
      quantity: 2,
      unit_price_paise: 6250,
      line_total_paise: 12500,
      pack_snapshot: {},
      state: "reserved",
    },
  ],
  updated_at: "2026-08-12T00:00:00.000Z",
  version: 1,
  window_snapshot: {},
};

test("reads the real picker task projection through the generated path", async () => {
  const client = {
    async GET(path) {
      assert.equal(path, "/v1/picker/tasks");
      return { data: { data: [ORDER] } };
    },
  };
  const tasks = await listPickerTasks(client);
  assert.equal(tasks[0].order_id, ORDER.order_id);
  assert.equal(tasks[0].lines[0].approved_name, "Pilot rice");
});

test("applies a picker line action with the caller-owned stable idempotency key", async () => {
  const calls = [];
  const client = {
    async POST(path, input) {
      calls.push({ path, input });
      return {
        data: {
          data: {
            order_id: ORDER.order_id,
            order_number: ORDER.order_number,
            status: "picking",
            task_state: "claimed",
            version: 2,
            cod_due_paise: ORDER.cod_due_paise,
            cod_collected_paise: 0,
          },
        },
      };
    },
  };
  const result = await applyPickerAction(client, {
    orderId: ORDER.order_id,
    action: "line_picked",
    orderLineId: ORDER.lines[0].order_line_id,
    idempotencyKey: "picker-action-000000000001",
  });
  assert.equal(result.version, 2);
  assert.equal(
    calls[0].input.params.header["Idempotency-Key"],
    "picker-action-000000000001",
  );
  assert.equal(calls[0].input.body.order_line_id, ORDER.lines[0].order_line_id);
});

test("does not manufacture a task when the server read fails", async () => {
  const client = {
    async GET() {
      return { error: { code: "system.dependency_unready" } };
    },
  };
  await assert.rejects(listPickerTasks(client), /picker_tasks_unavailable/);
});

test("picker mutations use Expo secure randomness on React Native", async () => {
  const source = await readFile(
    new URL("../../app/index.tsx", import.meta.url),
    "utf8",
  );
  assert.match(source, /import \* as ExpoCrypto from "expo-crypto"/);
  assert.match(source, /ExpoCrypto\.getRandomValues\(new Uint8Array\(16\)\)/);
  assert.doesNotMatch(source, /globalThis\.crypto\?\.randomUUID/);
});
