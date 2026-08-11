// src/lib/orderTracking.ts
// Demo order journey: Ordered → Packing → Out for Delivery → Delivered.
// The stage is derived purely from time elapsed since `placedAt`, so it survives
// navigation/restarts with no timers or writes in the order store.

import type { Order } from './orderBook';

export interface TrackingStep {
  key: 'ordered' | 'packing' | 'out' | 'delivered';
  /** Short label under the stepper node. */
  label: string;
  /** Hero title while this stage is active. */
  title: string;
  /** Hero sub-copy while this stage is active. */
  sub: string;
}

export const TRACKING_STEPS: readonly TrackingStep[] = [
  {
    key: 'ordered',
    label: 'Ordered',
    title: 'Order placed',
    sub: 'The store has received your order.',
  },
  {
    key: 'packing',
    label: 'Packing',
    title: 'Packing your order',
    sub: 'Your items are being picked and packed.',
  },
  {
    key: 'out',
    label: 'Out for Delivery',
    title: 'Out for delivery',
    sub: 'Your order is on its way to you.',
  },
  {
    key: 'delivered',
    label: 'Delivered',
    title: 'Delivered',
    sub: 'Enjoy! See you again soon.',
  },
] as const;

// ponytail: fixed demo clock (15s/20s/20s per stage) so the whole journey is watchable
// in under a minute; swap for real order events when a backend exists.
export const STAGE_DURATIONS_MS = [15_000, 20_000, 20_000] as const;

/** Discrete stage index (0..3) at `elapsedMs` since the order was placed. */
export function stageIndexAt(elapsedMs: number): number {
  let boundary = 0;
  for (let i = 0; i < STAGE_DURATIONS_MS.length; i++) {
    boundary += STAGE_DURATIONS_MS[i];
    if (elapsedMs < boundary) return i;
  }
  return TRACKING_STEPS.length - 1;
}

/** Total demo journey — placed → delivered. */
export const JOURNEY_MS = STAGE_DURATIONS_MS.reduce((total, stage) => total + stage, 0);

/**
 * When this order's journey reaches `delivered`, or null if it is not running one.
 *
 * The account list renders the stored `status` verbatim (`accountView.ts` §3.7) while this screen
 * derives its stage from elapsed time. Those two only agree if the record itself advances when the
 * journey ends, so this is the one place that says when that is.
 */
export function journeyEndsAt(order: Pick<Order, 'status' | 'placedAt'>): number | null {
  return order.status === 'placed' ? Date.parse(order.placedAt) + JOURNEY_MS : null;
}

/** The soonest journey end across a list, or null when nothing is in flight. */
export function nextJourneyEndAt(orders: Pick<Order, 'status' | 'placedAt'>[]): number | null {
  const ends = orders.flatMap((order) => {
    const end = journeyEndsAt(order);
    return end === null || Number.isNaN(end) ? [] : [end];
  });
  return ends.length > 0 ? Math.min(...ends) : null;
}

/**
 * Continuous progress (0..3) for the stepper's connector fill: whole part = completed
 * stages, fraction = how far through the current stage. Pins to 3 once delivered.
 */
export function stageProgressAt(elapsedMs: number): number {
  let start = 0;
  for (let i = 0; i < STAGE_DURATIONS_MS.length; i++) {
    const duration = STAGE_DURATIONS_MS[i];
    if (elapsedMs < start + duration) {
      return i + Math.max(0, elapsedMs - start) / duration;
    }
    start += duration;
  }
  return TRACKING_STEPS.length - 1;
}
