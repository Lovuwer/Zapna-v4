import type {
  ZapnaApiClient,
  components,
} from "@zapna/api-client-ts";

type PickerWorkflowClient = Pick<ZapnaApiClient, "GET" | "POST">;
export type PickerTask =
  components["schemas"]["OrderProjectionResponse"];
export type PickerAction =
  components["schemas"]["FulfilmentActionRequest"]["action"];
export type PickerActionResult =
  components["schemas"]["FulfilmentActionResponse"];

export async function listPickerTasks(
  client: PickerWorkflowClient,
): Promise<readonly PickerTask[]> {
  const result = await client.GET("/v1/picker/tasks");
  if (result.error !== undefined || !Array.isArray(result.data?.data)) {
    throw new Error("picker_tasks_unavailable");
  }
  return Object.freeze(result.data.data.map((task) => Object.freeze(task)));
}

export async function applyPickerAction(
  client: PickerWorkflowClient,
  input: Readonly<{
    orderId: string;
    action: PickerAction;
    idempotencyKey: string;
    orderLineId?: string;
  }>,
): Promise<PickerActionResult> {
  if (!safeIdentifier(input.orderId) || !safeIdempotencyKey(input.idempotencyKey)) {
    throw new Error("picker_action_invalid");
  }
  const lineAction =
    input.action === "line_picked" || input.action === "line_unavailable";
  if (lineAction !== Boolean(input.orderLineId && safeIdentifier(input.orderLineId))) {
    throw new Error("picker_action_invalid");
  }
  const result = await client.POST("/v1/picker/orders/{order_id}/actions", {
    params: {
      path: { order_id: input.orderId },
      header: { "Idempotency-Key": input.idempotencyKey },
    },
    body: {
      action: input.action,
      ...(input.orderLineId ? { order_line_id: input.orderLineId } : {}),
    },
  });
  const response = result.data?.data;
  if (
    result.error !== undefined ||
    !response ||
    response.order_id !== input.orderId ||
    !Number.isSafeInteger(response.version) ||
    response.version < 1
  ) {
    throw new Error("picker_action_unavailable");
  }
  return Object.freeze(response);
}

function safeIdentifier(value: string): boolean {
  return value.trim() !== "" && value.length <= 128;
}

function safeIdempotencyKey(value: string): boolean {
  return /^[A-Za-z0-9._:-]{16,128}$/.test(value);
}
