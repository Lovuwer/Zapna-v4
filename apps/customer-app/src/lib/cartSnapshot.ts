import type { CartLine as DesiredCartLine } from '../api/types';
import type { CartLine, CartSnapshot } from '../api/cart-contract';
import type { OrderLine } from './orderBook';

/** The coordinates an address resolves to. Kept local so no cart module re-exports a location. */
export interface CartCoordinates {
  lat: number;
  lng: number;
}

/** The item generation and coordinates a cart reconciliation was sent for. */
export interface CartSnapshotIdentity {
  generation: number;
  lat: number;
  lng: number;
}

export function cartSnapshotIdentity(
  generation: number,
  location: CartCoordinates
): CartSnapshotIdentity {
  return { generation, lat: location.lat, lng: location.lng };
}

export function sameCartSnapshotIdentity(
  left: CartSnapshotIdentity | undefined,
  right: CartSnapshotIdentity | undefined
): boolean {
  return Boolean(
    left &&
      right &&
      left.generation === right.generation &&
      left.lat === right.lat &&
      left.lng === right.lng
  );
}

export function cartLocationsMatch(
  left: CartCoordinates | undefined,
  right: CartCoordinates | undefined
): boolean {
  return Boolean(left && right && left.lat === right.lat && left.lng === right.lng);
}

/**
 * The opaque fulfillment partition a cart is scoped to.
 *
 * Coordinates are hashed rather than sent: `locationKey` travels in a query string, and a pin
 * in a URL is the user's home address in a log file. A 4dp round first keeps the same address
 * mapping to the same partition across GPS jitter.
 */
export function cartLocationKey({ lat, lng }: CartCoordinates): string {
  const source = `${lat.toFixed(4)},${lng.toFixed(4)}`;
  let hash = 0x811c9dc5;
  for (let index = 0; index < source.length; index += 1) {
    hash ^= source.charCodeAt(index);
    hash = Math.imul(hash, 0x01000193) >>> 0;
  }
  return `loc_${hash.toString(16).padStart(8, '0')}`;
}

/** A snapshot may only be placed against the exact partition it was reconciled for. */
export function cartSnapshotMatchesLocation(
  snapshot: CartSnapshot | undefined,
  snapshotLocation: CartCoordinates | undefined,
  location: CartCoordinates | undefined
): boolean {
  return Boolean(snapshot && cartLocationsMatch(snapshotLocation, location));
}

/**
 * A cart row after the server has reconciled the desired cart. Every money value on it is a
 * finished server string: there is no amount here the device could add, round or format.
 */
export interface CartSnapshotRow {
  lineId: string;
  productId: string;
  variantId: string;
  name: string;
  image: string;
  label: string;
  qty: number;
  outOfStock?: boolean;
  stockLimited?: boolean;
  /** Server-authored line amount; absent when this snapshot supplied none. */
  displayPrice?: string;
  displayOriginalPrice?: string;
  /** Server-authored reason text for a line that cannot be ordered. */
  availabilityDisplay?: string;
}

const localLineFor = (
  line: CartLine,
  desired: readonly DesiredCartLine[]
): DesiredCartLine | undefined => {
  const exact = desired.find((candidate) => candidate.lineId === line.lineId);
  if (exact !== undefined) return exact;
  return desired.find(
    (candidate) =>
      candidate.lineId === undefined &&
      candidate.productId === line.productId &&
      (line.variantId === undefined || candidate.variantId === line.variantId)
  );
};

const rowFromLine = (line: CartLine, desired: readonly DesiredCartLine[]): CartSnapshotRow => {
  const local = localLineFor(line, desired);
  return {
    lineId: line.lineId,
    productId: line.productId,
    variantId: line.variantId ?? local?.variantId ?? '',
    // The server names the line; the desired line only supplies artwork the snapshot omits.
    name: line.displayName,
    image: local?.image ?? line.imageRef ?? '',
    label: line.displayVariant ?? local?.label ?? '',
    qty: line.reconciledQuantity,
    outOfStock: line.availability === 'out_of_stock',
    stockLimited: line.availability === 'unserviceable' || line.availability === 'unknown',
    ...(line.displayPrice === undefined ? {} : { displayPrice: line.displayPrice }),
    ...(line.displayOriginalPrice === undefined
      ? {}
      : { displayOriginalPrice: line.displayOriginalPrice }),
    ...(line.availabilityDisplay === undefined
      ? {}
      : { availabilityDisplay: line.availabilityDisplay }),
  };
};

/**
 * Project the reconciled shipments into rows. A desired line the server dropped cannot appear
 * here, because this iterates only what came back.
 */
export function cartSnapshotRows(
  snapshot: CartSnapshot,
  desired: readonly DesiredCartLine[]
): CartSnapshotRow[] {
  return snapshot.shipments.flatMap((shipment) =>
    shipment.lines.map((line) => rowFromLine(line, desired))
  );
}

/** Unit count from the reconciled line set; this is a count, not money arithmetic. */
export function cartSnapshotItemCount(snapshot: CartSnapshot): number {
  return cartSnapshotRows(snapshot, []).reduce((count, row) => count + row.qty, 0);
}

/**
 * Build the immutable line records stored with an order. Quantities and amounts come from the
 * snapshot; a line the snapshot priced without a string is stored without one.
 */
export function orderLinesFromSnapshot(
  snapshot: CartSnapshot,
  desired: readonly DesiredCartLine[]
): OrderLine[] {
  return cartSnapshotRows(snapshot, desired).map((row) => ({
    productId: row.productId,
    variantId: row.variantId,
    name: row.name,
    image: row.image,
    label: row.label,
    qty: row.qty,
    ...(row.outOfStock ? { outOfStock: true } : {}),
    ...(row.stockLimited ? { stockLimited: true } : {}),
    ...(row.displayPrice === undefined ? {} : { displayLineTotal: row.displayPrice }),
  }));
}

/** The complete order input money/items pair from one reconciled snapshot. */
export function orderPayloadFromSnapshot(
  snapshot: CartSnapshot,
  desired: readonly DesiredCartLine[]
): { lines: OrderLine[]; bill: CartSnapshot['bill'] } {
  return { lines: orderLinesFromSnapshot(snapshot, desired), bill: snapshot.bill };
}
