import type {
  ZapnaApiClient,
  components,
} from "@zapna/api-client-ts";

type RiderWorkflowClient = Pick<ZapnaApiClient, "GET" | "POST">;
export type RiderTask = components["schemas"]["OrderProjectionResponse"];
type AllFulfilmentActions =
  components["schemas"]["FulfilmentActionRequest"]["action"];
export type RiderAction = Extract<
  AllFulfilmentActions,
  | "rider_claim"
  | "rider_pickup"
  | "out_for_delivery"
  | "cod_collected"
  | "delivered"
  | "delivery_failed"
>;
export type RiderFailureReason = NonNullable<
  components["schemas"]["FulfilmentActionRequest"]["failure_reason"]
>;
export type RiderActionResult =
  components["schemas"]["FulfilmentActionResponse"];

const FAILURE_REASONS = new Set<RiderFailureReason>([
  "customer_unavailable",
  "address_unreachable",
  "customer_refused",
]);

export async function listRiderTasks(
  client: RiderWorkflowClient,
): Promise<readonly RiderTask[]> {
  const result = await client.GET("/v1/rider/delivery-tasks");
  if (result.error !== undefined || !Array.isArray(result.data?.data)) {
    throw new Error("rider_tasks_unavailable");
  }
  return Object.freeze(result.data.data.map((task) => Object.freeze(task)));
}

export async function applyRiderAction(
  client: RiderWorkflowClient,
  input: Readonly<{
    orderId: string;
    action: RiderAction;
    idempotencyKey: string;
    codPaise?: number;
    failureReason?: RiderFailureReason;
  }>,
): Promise<RiderActionResult> {
  if (
    !safeIdentifier(input.orderId) ||
    !safeIdempotencyKey(input.idempotencyKey)
  ) {
    throw new Error("rider_action_invalid");
  }
  const isCOD = input.action === "cod_collected";
  if (
    isCOD !==
    (Number.isSafeInteger(input.codPaise) && (input.codPaise ?? -1) >= 0)
  ) {
    throw new Error("rider_action_invalid");
  }
  const isFailure = input.action === "delivery_failed";
  if (
    isFailure !==
    Boolean(input.failureReason && FAILURE_REASONS.has(input.failureReason))
  ) {
    throw new Error("rider_action_invalid");
  }
  const result = await client.POST("/v1/rider/orders/{order_id}/actions", {
    params: {
      path: { order_id: input.orderId },
      header: { "Idempotency-Key": input.idempotencyKey },
    },
    body: {
      action: input.action,
      ...(isCOD ? { cod_paise: input.codPaise } : {}),
      ...(isFailure ? { failure_reason: input.failureReason } : {}),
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
    throw new Error("rider_action_unavailable");
  }
  return Object.freeze(response);
}

export function deliveryAddressLabel(
  snapshot: Record<string, unknown> | undefined,
): string | null {
  if (!snapshot) return null;
  const fields = [
    "address_line_1",
    "address_line_2",
    "locality",
    "city",
    "landmark",
    "postal_code",
    "pincode",
  ] as const;
  const parts: string[] = [];
  for (const field of fields) {
    const value = snapshot[field];
    if (
      typeof value === "string" &&
      value.trim() !== "" &&
      value.length <= 200 &&
      !parts.includes(value.trim())
    ) {
      parts.push(value.trim());
    }
  }
  return parts.length === 0 ? null : parts.join(", ");
}

function safeIdentifier(value: string): boolean {
  return value.trim() !== "" && value.length <= 128;
}

function safeIdempotencyKey(value: string): boolean {
  return /^[A-Za-z0-9._:-]{16,128}$/.test(value);
}
