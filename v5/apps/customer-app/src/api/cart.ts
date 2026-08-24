import { getCustomerAppApiClient } from '../api-client';
import type {
  CartAction,
  CartBillLine,
  CartDesiredListMutation,
  CartLine,
  CartShipment,
  CartSnapshot,
  CartSnapshotPartition,
} from './cart-contract';

export * from './cart-contract';

export type CartApiErrorCode =
  | 'network_error'
  | 'http_error'
  | 'schema_error'
  | 'revision_conflict'
  | 'idempotency_conflict';

export class CartApiError extends Error {
  constructor(
    public readonly code: CartApiErrorCode,
    public readonly status: number,
    message: string
  ) {
    super(message);
    this.name = 'CartApiError';
  }
}

export interface CartRequestOptions {
  signal?: AbortSignal;
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isAction(value: unknown): value is CartAction {
  return (
    isRecord(value) &&
    typeof value.actionId === 'string' &&
    typeof value.kind === 'string'
  );
}

function isBillLine(value: unknown): value is CartBillLine {
  return (
    isRecord(value) &&
    typeof value.lineId === 'string' &&
    typeof value.label === 'string' &&
    typeof value.displayValue === 'string' &&
    typeof value.emphasisRole === 'string' &&
    (value.action === undefined || isAction(value.action))
  );
}

function isLine(value: unknown): value is CartLine {
  return (
    isRecord(value) &&
    typeof value.lineId === 'string' &&
    typeof value.productId === 'string' &&
    typeof value.shipmentId === 'string' &&
    typeof value.displayName === 'string' &&
    Number.isSafeInteger(value.reconciledQuantity) &&
    typeof value.availability === 'string' &&
    Array.isArray(value.allowedActions) &&
    value.allowedActions.every(isAction) &&
    (value.displayPrice === undefined || typeof value.displayPrice === 'string') &&
    (value.displayOriginalPrice === undefined ||
      typeof value.displayOriginalPrice === 'string')
  );
}

function isShipment(value: unknown): value is CartShipment {
  return (
    isRecord(value) &&
    typeof value.shipmentId === 'string' &&
    typeof value.serviceability === 'string' &&
    Array.isArray(value.lines) &&
    value.lines.every(isLine)
  );
}

export function parseCartSnapshot(value: unknown): CartSnapshot {
  if (
    !isRecord(value) ||
    (value.cartId !== undefined && typeof value.cartId !== 'string') ||
    typeof value.revision !== 'string' ||
    !isRecord(value.fulfillment) ||
    typeof value.fulfillment.mode !== 'string' ||
    !Array.isArray(value.shipments) ||
    !value.shipments.every(isShipment) ||
    !Array.isArray(value.retainedModules) ||
    !isRecord(value.bill) ||
    !Array.isArray(value.bill.lines) ||
    !value.bill.lines.every(isBillLine) ||
    (value.bill.displayTotal !== undefined && typeof value.bill.displayTotal !== 'string') ||
    (value.bill.displayOriginalTotal !== undefined &&
      typeof value.bill.displayOriginalTotal !== 'string') ||
    !Array.isArray(value.availableActions) ||
    !value.availableActions.every(isAction)
  ) {
    throw new CartApiError('schema_error', 0, 'malformed cart snapshot');
  }
  return value as unknown as CartSnapshot;
}

function responseError(response: Response, body: unknown): CartApiError {
  const serverCode = isRecord(body) ? body.code : undefined;
  const serverMessage = isRecord(body) ? body.detail : undefined;
  const code: CartApiErrorCode =
    response.status === 409 && serverCode === 'cart.version_conflict'
      ? 'revision_conflict'
      : response.status === 409 && serverCode === 'idempotency.key_reuse'
        ? 'idempotency_conflict'
        : 'http_error';
  return new CartApiError(
    code,
    response.status,
    typeof serverMessage === 'string' ? serverMessage : `cart request failed (${response.status})`
  );
}

function cartScopeHeaders(partition: CartSnapshotPartition): {
  'X-Zapna-Store-ID': string;
  'X-Zapna-Outlet-ID': string;
} {
  if (!partition.storeId.trim() || !partition.outletId.trim()) {
    throw new CartApiError('schema_error', 0, 'cart scope is unavailable');
  }
  return {
    'X-Zapna-Store-ID': partition.storeId,
    'X-Zapna-Outlet-ID': partition.outletId,
  };
}

export function adaptCustomerCart(
  value: unknown,
  partition: CartSnapshotPartition
): CartSnapshot {
  const envelope = isRecord(value) ? value : undefined;
  const data = envelope && isRecord(envelope.data) ? envelope.data : undefined;
  if (
    !data ||
    (data.state !== 'empty' && data.state !== 'active') ||
    !Number.isSafeInteger(data.version) ||
    (data.state === 'active' && typeof data.cart_id !== 'string') ||
    !Array.isArray(data.lines) ||
    !Number.isSafeInteger(data.subtotal_paise) ||
    typeof data.display_subtotal !== 'string'
  ) {
    throw new CartApiError('schema_error', 0, 'malformed customer cart envelope');
  }

  const lines: CartLine[] = data.lines.map((raw): CartLine => {
    if (
      !isRecord(raw) ||
      typeof raw.listing_id !== 'string' ||
      typeof raw.display_name !== 'string' ||
      typeof raw.pack_size !== 'string' ||
      typeof raw.quantity !== 'number' ||
      !Number.isSafeInteger(raw.quantity) ||
      typeof raw.available_to_sell !== 'number' ||
      !Number.isSafeInteger(raw.available_to_sell) ||
      typeof raw.display_unit_price !== 'string'
    ) {
      throw new CartApiError('schema_error', 0, 'malformed customer cart line');
    }
    const listingId = raw.listing_id;
    return {
      lineId: listingId,
      productId: listingId,
      variantId: listingId,
      storeId: partition.storeId,
      shipmentId: partition.outletId,
      displayName: raw.display_name,
      displayVariant: raw.pack_size,
      displayPrice: raw.display_unit_price,
      reconciledQuantity: raw.quantity,
      availability:
        raw.available_to_sell >= raw.quantity ? 'available' : 'out_of_stock',
      allowedActions: [
        {
          actionId: `set:${listingId}`,
          kind: 'set_desired_quantity',
          lineId: listingId,
        },
        {
          actionId: `remove:${listingId}`,
          kind: 'remove_line',
          lineId: listingId,
        },
      ],
    };
  });

  const availableActions: CartAction[] =
    lines.length === 0
      ? []
      : [
          { actionId: 'clear:cart', kind: 'clear_cart' },
          { actionId: 'checkout:cod', kind: 'checkout_handoff' },
        ];
  const snapshot: CartSnapshot = {
    ...(typeof data.cart_id === 'string' ? { cartId: data.cart_id } : {}),
    revision: String(data.version),
    header: {
      displayTitle: 'Your cart',
      displayItemCount: `${lines.reduce(
        (total, line) => total + line.reconciledQuantity,
        0
      )} items`,
    },
    fulfillment: { mode: 'single' },
    shipments:
      lines.length === 0
        ? []
        : [
            {
              shipmentId: partition.outletId,
              storeId: partition.storeId,
              serviceability: 'serviceable',
              lines,
            },
          ],
    retainedModules: [],
    bill: {
      lines: [
        {
          lineId: 'subtotal',
          label: 'Item subtotal',
          displayValue: data.display_subtotal,
          emphasisRole: 'standard',
        },
        {
          lineId: 'total',
          label: 'Total',
          displayValue: data.display_subtotal,
          emphasisRole: 'total',
        },
      ],
      displayTotal: data.display_subtotal,
    },
    footer: {
      displayTotal: data.display_subtotal,
      allowedActions: availableActions,
    },
    availableActions,
  };
  return parseCartSnapshot(snapshot);
}

export function getCartSnapshot(
  partition: CartSnapshotPartition,
  options: CartRequestOptions = {}
): Promise<CartSnapshot> {
  return customerCartRead(partition, options);
}

async function customerCartRead(
  partition: CartSnapshotPartition,
  options: CartRequestOptions
): Promise<CartSnapshot> {
  try {
    const result = await getCustomerAppApiClient().GET('/v1/customer/cart', {
      params: { header: cartScopeHeaders(partition) },
      signal: options.signal,
    });
    if (result.error !== undefined) {
      throw responseError(result.response, result.error);
    }
    return adaptCustomerCart(result.data, partition);
  } catch (error) {
    if (error instanceof CartApiError) throw error;
    if (error instanceof Error && error.name === 'AbortError') throw error;
    throw new CartApiError('network_error', 0, 'cart network request failed');
  }
}

export async function replaceCartDesiredList(
  request: CartDesiredListMutation,
  options: CartRequestOptions = {}
): Promise<CartSnapshot> {
  const expectedVersion = Number(request.baseRevision);
  if (!Number.isSafeInteger(expectedVersion) || expectedVersion < 0) {
    throw new CartApiError('schema_error', 0, 'cart revision is invalid');
  }
  const partition: CartSnapshotPartition = request;
  try {
    const result = await getCustomerAppApiClient().PUT('/v1/customer/cart', {
      params: {
        header: {
          ...cartScopeHeaders(partition),
          'Idempotency-Key': request.idempotencyKey,
        },
      },
      body: {
        expected_version: expectedVersion,
        lines: request.items.map((item) => ({
          listing_id: item.variantId || item.productId,
          quantity: item.desiredQuantity,
        })),
      },
      signal: options.signal,
    });
    if (result.error !== undefined) {
      throw responseError(result.response, result.error);
    }
    return adaptCustomerCart(result.data, partition);
  } catch (error) {
    if (error instanceof CartApiError) throw error;
    if (error instanceof Error && error.name === 'AbortError') throw error;
    throw new CartApiError('network_error', 0, 'cart network request failed');
  }
}
