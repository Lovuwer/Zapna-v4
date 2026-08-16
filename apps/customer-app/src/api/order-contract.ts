import type { components } from '@zapna/api-client-ts';

import type { CartBill } from './cart-contract';
import type { Order, OrderLine, OrderStatus } from '../lib/orderBook';
import type { Address } from '../lib/addressBook';
import type { DeliverySlot } from '../lib/deliverySlots';

export type OrderProjectionWire =
  components['schemas']['OrderProjectionResponse'];

const ORDER_STATUSES: readonly OrderStatus[] = [
  'confirmed',
  'scheduled',
  'picking',
  'packed',
  'rider_claimed',
  'out_for_delivery',
  'delivered',
  'cancelled',
  'delivery_failed',
];

export class OrderSchemaError extends Error {
  override name = 'OrderSchemaError';
}

function record(value: unknown): Record<string, unknown> {
  if (typeof value !== 'object' || value === null || Array.isArray(value)) {
    throw new OrderSchemaError('malformed order snapshot');
  }
  return value as Record<string, unknown>;
}

function requiredString(value: unknown, field: string): string {
  if (typeof value !== 'string' || !value.trim()) {
    throw new OrderSchemaError(`missing ${field}`);
  }
  return value;
}

function optionalString(value: unknown): string | undefined {
  return typeof value === 'string' && value.trim() ? value : undefined;
}

function snapshotInteger(value: unknown): number {
  return typeof value === 'number' && Number.isSafeInteger(value) ? value : 0;
}

function adaptAddress(orderId: string, value: unknown): Address {
  const snapshot = record(value);
  const label = requiredString(snapshot.label, 'address label');
  const line1 = requiredString(snapshot.address_line_1, 'address line');
  const city = requiredString(snapshot.city, 'address city');
  return {
    id: `order:${orderId}:address`,
    type: 'other',
    receiverName: '',
    receiverPhone: '',
    building: line1,
    ...(optionalString(snapshot.address_line_2)
      ? { street: optionalString(snapshot.address_line_2) }
      : {}),
    area: [
      city,
      optionalString(snapshot.state_name),
      optionalString(snapshot.postal_code),
    ]
      .filter(Boolean)
      .join(', '),
    saveAs: label,
    lat: snapshotInteger(snapshot.latitude_e7) / 10_000_000,
    lng: snapshotInteger(snapshot.longitude_e7) / 10_000_000,
  };
}

function adaptWindow(value: unknown): DeliverySlot {
  const snapshot = record(value);
  const id = requiredString(snapshot.slot_id, 'window slot');
  const startsAt = requiredString(snapshot.starts_at, 'window start');
  const endsAt = requiredString(snapshot.ends_at, 'window end');
  const version = snapshotInteger(snapshot.version);
  const start = new Date(startsAt);
  const end = new Date(endsAt);
  if (Number.isNaN(start.getTime()) || Number.isNaN(end.getTime()) || version < 1) {
    throw new OrderSchemaError('malformed window time');
  }
  const dayLabel = start.toLocaleDateString([], {
    day: 'numeric',
    month: 'short',
  });
  const timeLabel = `${start.toLocaleTimeString([], {
    hour: 'numeric',
    minute: '2-digit',
  })} – ${end.toLocaleTimeString([], {
    hour: 'numeric',
    minute: '2-digit',
  })}`;
  return {
    id,
    version,
    date: startsAt.slice(0, 10),
    startsAt,
    endsAt,
    startHour: start.getHours(),
    endHour: end.getHours(),
    dayLabel,
    timeLabel,
    label: `${dayLabel}, ${timeLabel}`,
  };
}

function adaptLine(line: OrderProjectionWire['lines'][number]): OrderLine {
  const pack = record(line.pack_snapshot);
  return {
    orderLineId: line.order_line_id,
    // The donor cart/PDP APIs accept listing IDs. Do not substitute product identity here.
    productId: line.listing_id,
    variantId: line.listing_id,
    name: line.approved_name,
    image: '',
    label: requiredString(pack.pack_size, 'pack size'),
    qty: line.quantity,
    state: line.state,
    displayLineTotal: line.display_line_total,
  };
}

function adaptBill(row: OrderProjectionWire): CartBill {
  return {
    lines: [
      {
        lineId: 'subtotal',
        label: 'Item subtotal',
        displayValue: row.display_subtotal,
        emphasisRole: 'standard',
      },
      {
        lineId: 'delivery',
        label: 'Delivery fee',
        displayValue: row.display_delivery_fee,
        emphasisRole: 'standard',
      },
      {
        lineId: 'total',
        label: 'Order total',
        displayValue: row.display_total,
        emphasisRole: 'total',
      },
    ],
    displayTotal: row.display_total,
  };
}

export function adaptOrderProjection(row: OrderProjectionWire): Order {
  if (
    !ORDER_STATUSES.includes(row.status) ||
    row.payment_method !== 'cod' ||
    !row.order_id.trim() ||
    !row.order_number.trim() ||
    !row.store_name.trim() ||
    !row.display_total.trim() ||
    !row.display_cod_due.trim() ||
    !row.display_cod_collected.trim() ||
    Number.isNaN(Date.parse(row.admitted_at)) ||
    Number.isNaN(Date.parse(row.updated_at)) ||
    row.lines.length === 0
  ) {
    throw new OrderSchemaError('malformed order projection');
  }
  return {
    id: row.order_id,
    orderNumber: row.order_number,
    placedAt: row.admitted_at,
    updatedAt: row.updated_at,
    status: row.status,
    lines: row.lines.map(adaptLine),
    bill: adaptBill(row),
    address: adaptAddress(row.order_id, row.address_snapshot),
    deliverySlot: adaptWindow(row.window_snapshot),
    storeName: row.store_name,
    paymentMethod: row.payment_method,
    displayCODDue: row.display_cod_due,
    displayCODCollected: row.display_cod_collected,
  };
}

export function adaptOrderList(rows: readonly OrderProjectionWire[]): Order[] {
  return rows.map(adaptOrderProjection);
}
