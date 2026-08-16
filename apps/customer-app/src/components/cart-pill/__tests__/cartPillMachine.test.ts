import { describe, expect, test } from 'bun:test';
import type { CartSnapshotRow } from '../../../lib/cartSnapshot';
import {
  cartPillDisplaySnapshot,
  cartPillReducer,
  cartPillSurfaceMode,
  initializeCartPill,
  type CartPillEvent,
  type CartPillSnapshot,
  type CartPillState,
} from '../cartPillMachine';

const line = (qty: number): CartSnapshotRow => ({
  lineId: 'p:v',
  productId: 'p',
  variantId: 'v',
  name: 'Product',
  image: 'product.webp',
  label: '1 pack',
  qty,
});

const snapshot = (
  itemCount: number,
  mutationId?: number,
  mutationType: 'increment' | 'decrement' = 'increment'
): CartPillSnapshot => ({
  itemCount,
  lines: itemCount > 0 ? [line(itemCount)] : [],
  stackItems:
    itemCount > 0
      ? Array.from({ length: itemCount }, (_, unit) => ({
          key: `p:v:${unit}`,
          productId: 'p',
          variantId: 'v',
          name: 'Product',
        }))
      : [],
  mutation:
    mutationId === undefined
      ? undefined
      : mutationType === 'increment'
        ? {
            id: mutationId,
            type: 'increment',
            productId: 'p',
            variantId: 'v',
            image: 'product.webp',
          }
        : {
            id: mutationId,
            type: 'decrement',
            productId: 'p',
            variantId: 'v',
          },
});

const send = (state: CartPillState, event: CartPillEvent): CartPillState =>
  cartPillReducer(state, event);

describe('cart pill lifecycle', () => {
  test('empty starts hidden and a pre-existing cart starts compact', () => {
    expect(initializeCartPill(snapshot(0), '/').mode).toBe('hidden');
    expect(initializeCartPill(snapshot(2), '/').mode).toBe('compact');
    expect(initializeCartPill(snapshot(2), '/').mode).toBe('compact');
  });

  test('first add enters before beginning the progress hold', () => {
    let state = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });

    expect(state.mode).toBe('firstEntering');
    expect(cartPillSurfaceMode(state)).toBe('expanded');

    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration,
    });
    expect(state.mode).toBe('progressExpanded');
  });

  test('ordinary later quantity changes stay compact', () => {
    let state = initializeCartPill(snapshot(1, 1), '/');
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(2, 2),
    });

    expect(state.mode).toBe('compact');
    expect(state.snapshot.itemCount).toBe(2);
  });

  test('crossing Free Delivery reopens the unlock post-nudge', () => {
    let state = initializeCartPill(snapshot(2, 2), '/');
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(3, 3),
    });
    // A cart change alone no longer celebrates — the server decides the crossing.
    expect(state.mode).toBe('compact');

    state = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(state.mode).toBe('unlockCelebrating');
    const generation = state.celebrationGeneration;
    state = send(state, { type: 'CELEBRATION_FINISHED', generation });
    expect(state.mode).toBe('unlockHolding');
    state = send(state, { type: 'HOLD_EXPIRED' });
    expect(state.mode).toBe('compact');
  });

  test('above-threshold first add finishes entry before celebrating', () => {
    let state = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });

    expect(state.mode).toBe('firstEntering');
    // The server offer reports the threshold crossed mid-entry; recorded, not yet celebrated.
    state = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(state.mode).toBe('firstEntering');
    expect(state.offerMovCrossed).toBe(true);

    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration,
    });
    expect(state.mode).toBe('unlockCelebrating');
  });

  test('OFFER_CHANGED to crossed from progressExpanded starts a celebration', () => {
    let state = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });
    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration,
    });
    expect(state.mode).toBe('progressExpanded');

    const next = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(next.mode).toBe('unlockCelebrating');
    expect(next.offerMovCrossed).toBe(true);
    expect(next.celebrationGeneration).toBe(state.celebrationGeneration + 1);
  });

  test('OFFER_CHANGED does not re-celebrate when already crossed', () => {
    let state = initializeCartPill(snapshot(3, 2), '/');
    state = { ...state, offerMovCrossed: true };
    const next = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(next).toBe(state); // unchanged flag keeps referential identity
  });

  test('first-add hold expiry collapses the expanded cart', () => {
    let state = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });
    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration,
    });
    state = send(state, { type: 'HOLD_EXPIRED' });
    expect(state.mode).toBe('compact');
  });

  test('every route change collapses entry and unlock states immediately', () => {
    const entering = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });
    expect(
      send(entering, {
        type: 'ROUTE_CHANGED',
        pathname: '/categories',
      }).mode
    ).toBe('compact');

    const unlocking = send(
      send(initializeCartPill(snapshot(2, 2), '/'), {
        type: 'CART_CHANGED',
        snapshot: snapshot(3, 3),
      }),
      { type: 'OFFER_CHANGED', movCrossed: true }
    );
    expect(unlocking.mode).toBe('unlockCelebrating');
    expect(
      send(unlocking, {
        type: 'ROUTE_CHANGED',
        pathname: '/category/fresh',
      }).mode
    ).toBe('compact');
  });

  test('falling below and recrossing can celebrate again', () => {
    // Already crossed and settled compact (a prior celebration long done).
    let state = { ...initializeCartPill(snapshot(3, 3), '/'), offerMovCrossed: true };
    // Drop below the threshold: the server now reports not-crossed, resetting the flag.
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(2, 4, 'decrement'),
    });
    state = send(state, { type: 'OFFER_CHANGED', movCrossed: false });
    expect(state.mode).toBe('compact');
    expect(state.offerMovCrossed).toBe(false);

    // Re-add above the threshold: crossing again re-celebrates.
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(3, 5),
    });
    state = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(state.mode).toBe('unlockCelebrating');
  });

  test('stale entry and celebration callbacks are ignored', () => {
    let state = send(initializeCartPill(snapshot(0), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 1),
    });
    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration - 1,
    });
    expect(state.mode).toBe('firstEntering');

    state = send(state, {
      type: 'ENTRY_FINISHED',
      generation: state.entryGeneration,
    });
    state = send(state, { type: 'HOLD_EXPIRED' });
    state = send(state, {
      type: 'CELEBRATION_FINISHED',
      generation: state.celebrationGeneration - 1,
    });
    expect(state.mode).toBe('compact');
  });

  test('callbacks delivered after compact cannot reopen the cart', () => {
    let state = initializeCartPill(snapshot(2, 2), '/');
    state = send(state, { type: 'ENTRY_FINISHED', generation: 0 });
    state = send(state, { type: 'CELEBRATION_FINISHED', generation: 0 });
    expect(state.mode).toBe('compact');
  });

  test('route change wins over unlock holding and its stale expiry', () => {
    let state = send(initializeCartPill(snapshot(2, 2), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(3, 3),
    });
    state = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(state.mode).toBe('unlockCelebrating');
    state = send(state, {
      type: 'CELEBRATION_FINISHED',
      generation: state.celebrationGeneration,
    });
    expect(state.mode).toBe('unlockHolding');

    state = send(state, {
      type: 'ROUTE_CHANGED',
      pathname: '/category/fresh',
    });
    state = send(state, { type: 'HOLD_EXPIRED' });
    expect(state.mode).toBe('compact');
  });
});

describe('clear and re-add races', () => {
  test('clear during celebration exits and ignores its stale callback', () => {
    let state = send(initializeCartPill(snapshot(2, 2), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(3, 3),
    });
    state = send(state, { type: 'OFFER_CHANGED', movCrossed: true });
    expect(state.mode).toBe('unlockCelebrating');
    const staleGeneration = state.celebrationGeneration;
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(0),
    });
    expect(state.mode).toBe('exiting');

    state = send(state, {
      type: 'CELEBRATION_FINISHED',
      generation: staleGeneration,
    });
    expect(state.mode).toBe('exiting');
  });

  test('clear preserves the visible snapshot and surface until exit finishes', () => {
    const beforeClear = snapshot(2, 2);
    const exiting = send(initializeCartPill(beforeClear, '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(0),
    });

    expect(exiting.mode).toBe('exiting');
    expect(cartPillDisplaySnapshot(exiting)).toEqual(beforeClear);
    expect(cartPillSurfaceMode(exiting)).toBe('compact');
  });

  test('re-add during exit starts a fresh first-entry generation', () => {
    let state = initializeCartPill(snapshot(1, 1), '/');
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(0),
    });
    const staleGeneration = state.entryGeneration;
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(1, 2),
    });

    expect(state.mode).toBe('firstEntering');
    expect(state.entryGeneration).toBeGreaterThan(staleGeneration);
    state = send(state, { type: 'EXIT_FINISHED' });
    expect(state.mode).toBe('firstEntering');
  });

  test('exit completion returns to hidden state', () => {
    let state = initializeCartPill(snapshot(1, 1), '/');
    state = send(state, {
      type: 'CART_CHANGED',
      snapshot: snapshot(0),
    });
    state = send(state, { type: 'EXIT_FINISHED' });
    expect(state.mode).toBe('hidden');
  });
});

describe('surface restoration (sheet closed / hidden route left)', () => {
  test('an active pill re-enters with the resume intent (slide up from bottom)', () => {
    const compact = initializeCartPill(snapshot(2, 1), '/');
    expect(compact.mode).toBe('compact');

    const restored = send(compact, { type: 'SURFACE_RESTORED' });
    expect(restored.mode).toBe('compact');
    expect(restored.shouldEnter).toBe(true);
    expect(restored.resumeFromExit).toBe(true);
  });

  test('is a no-op while hidden or exiting', () => {
    const hidden = initializeCartPill(snapshot(0), '/');
    expect(send(hidden, { type: 'SURFACE_RESTORED' })).toBe(hidden);

    const exiting = send(initializeCartPill(snapshot(1, 1), '/'), {
      type: 'CART_CHANGED',
      snapshot: snapshot(0),
    });
    expect(exiting.mode).toBe('exiting');
    expect(send(exiting, { type: 'SURFACE_RESTORED' })).toBe(exiting);
  });

  test('a later route change clears the resume flags', () => {
    let state = send(initializeCartPill(snapshot(2, 1), '/'), {
      type: 'SURFACE_RESTORED',
    });
    state = send(state, { type: 'ROUTE_CHANGED', pathname: '/categories' });
    expect(state.shouldEnter).toBe(false);
    expect(state.resumeFromExit).toBe(false);
  });
});
