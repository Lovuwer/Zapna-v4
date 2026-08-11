import type { Order, OrderLine } from '../lib/orderBook';

/**
 * Order-history adapter (F-001 half B).
 *
 * Route and validator only. The records live in `server/orders-demo.ts`, which nothing under `src/`
 * imports — the same split `server/address.ts` / `server/address-demo.ts` uses, and for the same
 * reason: the client may share the contract, but it must not be able to reach the data except
 * through a real fetch. That is what makes the surfaces' empty state reachable by stopping the
 * server rather than a state no one can ever see.
 */

/** The device-facing route. First-party, so it answers in the `{ request_id, success }` envelope. */
export const ORDER_SEED_ROUTE = '/orders';

const ORDER_STATUSES: readonly string[] = ['placed', 'delivered', 'cancelled'];

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function isFilled(value: unknown): value is string {
  return typeof value === 'string' && value.length > 0;
}

function isOrderLine(value: unknown): value is OrderLine {
  return (
    isRecord(value) &&
    isFilled(value.productId) &&
    isFilled(value.variantId) &&
    isFilled(value.name) &&
    typeof value.image === 'string' &&
    typeof value.label === 'string' &&
    typeof value.qty === 'number' &&
    Number.isFinite(value.qty) &&
    value.qty > 0 &&
    (value.displayLineTotal === undefined || typeof value.displayLineTotal === 'string')
  );
}

/**
 * Validates one served order to the depth the screens actually dereference. They index straight
 * into `bill`, `address.saveAs`, `deliverySlot.label` and every line, with no optional chaining, so
 * a half-formed record does not render badly — it throws inside a screen. Unusable rows are
 * dropped rather than repaired, exactly as `normalizeAddressList` drops an id-less address.
 */
function isSeedOrder(value: unknown): value is Order {
  if (!isRecord(value)) return false;
  const { address, bill, deliverySlot, lines } = value;
  return (
    isFilled(value.id) &&
    isFilled(value.placedAt) &&
    !Number.isNaN(Date.parse(value.placedAt)) &&
    typeof value.status === 'string' &&
    ORDER_STATUSES.includes(value.status) &&
    isFilled(value.storeName) &&
    Array.isArray(lines) &&
    lines.length > 0 &&
    lines.every(isOrderLine) &&
    isRecord(bill) &&
    Array.isArray(bill.lines) &&
    isRecord(address) &&
    isFilled(address.saveAs) &&
    isFilled(address.area) &&
    isRecord(deliverySlot) &&
    isFilled(deliverySlot.label)
  );
}

/**
 * Validates a served history. The single implementation, shared by the route's tests and by
 * `src/api/orders.ts`, so the client cannot drift from what the server promises
 * (precedent: `normalizeAddressList` in `server/address.ts`).
 */
export function normalizeOrderSeed(body: unknown): Order[] {
  if (!isRecord(body) || !Array.isArray(body.orders)) return [];
  return body.orders.filter(isSeedOrder);
}
