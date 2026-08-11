import { API_BASE_URL } from './config';
import { normalizeOrderSeed, ORDER_SEED_ROUTE } from './order-contract';
import type { Order } from '../lib/orderBook';

/**
 * Order-history transport.
 *
 * Global `fetch`, never `expo/fetch` — that import pulls react-native in and Bun rejects the Flow
 * syntax when a test file loads this module (same reason as `src/api/address.ts:12`).
 *
 * Validation is not duplicated here. `normalizeOrderSeed` is the single implementation and lives
 * with the contract in `server/orders.ts`, so the client cannot drift from what the server
 * promises. Nothing in this file reads, sums or formats an amount: the orders arrive carrying
 * finished display strings and are handed to the store untouched (SYS-20).
 */

/**
 * `AbortSignal.timeout` is not in React Native's AbortController polyfill (`src/api/landing.ts:61`),
 * so the timeout is hand-rolled. It matters even for a fire-and-forget seed: a hung connect would
 * otherwise leave the request pending for the life of the app.
 */
const SEED_TIMEOUT_MS = 8_000;

/**
 * Reads the server's order history. Throws on any transport or HTTP failure — the caller decides
 * what an unreachable control plane means, and for the seed that is "leave whatever is persisted
 * alone", never "invent orders on the device".
 */
export async function getOrderSeed(): Promise<Order[]> {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), SEED_TIMEOUT_MS);
  try {
    const response = await fetch(`${API_BASE_URL}${ORDER_SEED_ROUTE}`, {
      signal: controller.signal,
    });
    if (!response.ok) throw new Error(`order seed unavailable (${response.status})`);
    const body: unknown = await response.json();
    const success =
      typeof body === 'object' && body !== null
        ? (body as { success?: unknown }).success
        : undefined;
    return normalizeOrderSeed(success);
  } finally {
    clearTimeout(timer);
  }
}
