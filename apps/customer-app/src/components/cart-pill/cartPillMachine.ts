import type {
  CartPillMode,
  CartPillSurfaceMode,
  DerivedCartPillSnapshot,
} from './cartPillTypes';

export type CartPillActiveMode = CartPillSurfaceMode;
export type CartPillSnapshot = DerivedCartPillSnapshot;
export type { CartPillMode } from './cartPillTypes';

export interface CartPillState {
  mode: CartPillMode;
  snapshot: CartPillSnapshot;
  pathname: string;
  shouldEnter: boolean;
  resumeFromExit: boolean;
  entryGeneration: number;
  celebrationGeneration: number;
  lastConsumedMutationId: number;
  offerMovCrossed: boolean;
  exitSnapshot?: CartPillSnapshot;
  exitSurface?: CartPillSurfaceMode;
}

export type CartPillEvent =
  | { type: 'CART_CHANGED'; snapshot: CartPillSnapshot }
  | { type: 'ROUTE_CHANGED'; pathname: string }
  | { type: 'SURFACE_RESTORED' }
  | { type: 'ENTRY_FINISHED'; generation: number }
  | { type: 'CELEBRATION_FINISHED'; generation: number }
  | { type: 'OFFER_CHANGED'; movCrossed: boolean }
  | { type: 'HOLD_EXPIRED' }
  | { type: 'EXIT_FINISHED' };

const mutationId = (snapshot: CartPillSnapshot): number =>
  snapshot.mutation?.id ?? 0;

const isExpandedMode = (mode: CartPillMode): boolean =>
  mode === 'firstEntering' ||
  mode === 'progressExpanded' ||
  mode === 'unlockCelebrating' ||
  mode === 'unlockHolding';

export function initializeCartPill(
  snapshot: CartPillSnapshot,
  pathname: string
): CartPillState {
  return {
    mode: snapshot.itemCount === 0 ? 'hidden' : 'compact',
    snapshot,
    pathname,
    shouldEnter: false,
    resumeFromExit: false,
    entryGeneration: 0,
    celebrationGeneration: 0,
    lastConsumedMutationId: mutationId(snapshot),
    offerMovCrossed: false,
  };
}

export function cartPillSurfaceMode(
  state: CartPillState
): CartPillSurfaceMode {
  if (state.mode === 'exiting') return state.exitSurface ?? 'compact';
  return isExpandedMode(state.mode) ? 'expanded' : 'compact';
}

export function cartPillDisplaySnapshot(
  state: CartPillState
): CartPillSnapshot {
  return state.mode === 'exiting' && state.exitSnapshot
    ? state.exitSnapshot
    : state.snapshot;
}

function beginFirstEntry(
  state: CartPillState,
  snapshot: CartPillSnapshot
): CartPillState {
  return {
    ...state,
    mode: 'firstEntering',
    snapshot,
    shouldEnter: true,
    resumeFromExit: state.mode === 'exiting',
    entryGeneration: state.entryGeneration + 1,
    lastConsumedMutationId: mutationId(snapshot),
    exitSnapshot: undefined,
    exitSurface: undefined,
  };
}

function cartChanged(
  state: CartPillState,
  snapshot: CartPillSnapshot
): CartPillState {
  if (snapshot.itemCount === 0) {
    if (state.mode === 'hidden' || state.mode === 'exiting') {
      return {
        ...state,
        snapshot,
        shouldEnter: false,
        resumeFromExit: false,
        lastConsumedMutationId: mutationId(snapshot),
      };
    }

    return {
      ...state,
      mode: 'exiting',
      snapshot,
      shouldEnter: false,
      resumeFromExit: false,
      lastConsumedMutationId: mutationId(snapshot),
      exitSnapshot: state.snapshot,
      exitSurface: cartPillSurfaceMode(state),
    };
  }

  if (state.mode === 'hidden' || state.mode === 'exiting') {
    return beginFirstEntry(state, snapshot);
  }

  // Crossing a reward tier is decided by the server offer (via OFFER_CHANGED, or ENTRY_FINISHED
  // reading offerMovCrossed) — never by a local threshold compare. A plain cart change only
  // updates the snapshot and consumes its mutation id (for the increment bounce).
  return {
    ...state,
    snapshot,
    lastConsumedMutationId: Math.max(
      state.lastConsumedMutationId,
      mutationId(snapshot)
    ),
    exitSnapshot: undefined,
    exitSurface: undefined,
  };
}

export function cartPillReducer(
  state: CartPillState,
  event: CartPillEvent
): CartPillState {
  switch (event.type) {
    case 'CART_CHANGED':
      return cartChanged(state, event.snapshot);
    case 'ROUTE_CHANGED':
      if (event.pathname === state.pathname) return state;
      return {
        ...state,
        pathname: event.pathname,
        mode: isExpandedMode(state.mode) ? 'compact' : state.mode,
        shouldEnter: false,
        resumeFromExit: false,
        exitSnapshot: isExpandedMode(state.mode)
          ? undefined
          : state.exitSnapshot,
        exitSurface: isExpandedMode(state.mode)
          ? undefined
          : state.exitSurface,
      };
    // The pill's surface was unmounted (product sheet open, hidden route) and is back:
    // re-enter with the resume intent so the view slides it up from the bottom edge.
    case 'SURFACE_RESTORED':
      if (state.mode === 'hidden' || state.mode === 'exiting') return state;
      return { ...state, shouldEnter: true, resumeFromExit: true };
    case 'ENTRY_FINISHED':
      if (
        state.mode !== 'firstEntering' ||
        event.generation !== state.entryGeneration
      ) {
        return state;
      }
      if (state.offerMovCrossed) {
        return {
          ...state,
          mode: 'unlockCelebrating',
          shouldEnter: false,
          resumeFromExit: false,
          celebrationGeneration: state.celebrationGeneration + 1,
        };
      }
      return {
        ...state,
        mode: 'progressExpanded',
        shouldEnter: false,
        resumeFromExit: false,
      };
    case 'CELEBRATION_FINISHED':
      return state.mode === 'unlockCelebrating' &&
        event.generation === state.celebrationGeneration
        ? { ...state, mode: 'unlockHolding' }
        : state;
    case 'OFFER_CHANGED': {
      // Celebrate only on the false→true transition, and only from a settled visible mode —
      // never mid-entry, mid-celebration, or while hidden/exiting. An entry-time crossing is
      // handled by ENTRY_FINISHED reading offerMovCrossed.
      const justCrossed = event.movCrossed && !state.offerMovCrossed;
      if (
        justCrossed &&
        (state.mode === 'progressExpanded' || state.mode === 'compact')
      ) {
        return {
          ...state,
          offerMovCrossed: true,
          mode: 'unlockCelebrating',
          shouldEnter: false,
          resumeFromExit: false,
          celebrationGeneration: state.celebrationGeneration + 1,
        };
      }
      // The host re-dispatches on every offer fetch; keep identity when the flag is unchanged
      // so an unchanged offer never forces a re-render.
      if (event.movCrossed === state.offerMovCrossed) return state;
      return { ...state, offerMovCrossed: event.movCrossed };
    }
    case 'HOLD_EXPIRED':
      return state.mode === 'progressExpanded' || state.mode === 'unlockHolding'
        ? {
            ...state,
            mode: 'compact',
            shouldEnter: false,
            resumeFromExit: false,
          }
        : state;
    case 'EXIT_FINISHED':
      return state.mode === 'exiting' && state.snapshot.itemCount === 0
        ? {
            ...state,
            mode: 'hidden',
            shouldEnter: false,
            resumeFromExit: false,
            exitSnapshot: undefined,
            exitSurface: undefined,
          }
        : state;
  }
}
