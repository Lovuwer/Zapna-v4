import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useReducer,
  useRef,
} from 'react';
import { useWindowDimensions } from 'react-native';
import { usePathname, useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { useReducedMotion } from 'react-native-reanimated';
import { useCart } from '../../store/cart';
import { useSelectedAddress } from '../../store/addresses';
import { useCartQueryState } from '../../features/cart/cartQuery';
import {
  cartSnapshotItemCount,
  cartSnapshotRows,
} from '../../lib/cartSnapshot';
import { useCartCroutonPresence } from '../../store/cartCroutonPresence';
import { useSearchSurface } from '../../store/searchSurface';
import { useSheetPresence } from '../../store/sheetPresence';
import {
  cartPillReducer,
  initializeCartPill,
  type CartPillSnapshot,
} from './cartPillMachine';
import {
  cartPillBottomOffset,
  cartPillBillInputs,
  buildCartPillSnapshot,
  freeDeliveryStripBottomOffset,
  isPillHiddenRoute,
  shouldShowFreeDeliveryNudge,
  shouldFinishHiddenExit,
} from './cartPillPresentation';
import {
  performCartPillPress,
  startCartPillHoldTimer,
} from './cartPillOrchestration';
import { hapticCartPillTap } from './cartPillHaptics';
import { useCartOffer } from './useCartOffer';
import { CartPillView } from './CartPillView';
import { FreeDeliveryStrip } from './FreeDeliveryStrip';

export function CartPillHost() {
  const pathname = usePathname() ?? '';
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const { width, fontScale } = useWindowDimensions();
  const reducedMotion = useReducedMotion();
  const searchMode = useSearchSurface((search) => search.mode);

  const sheetOpen = useSheetPresence((s) => s.count > 0);
  const setCroutonVisible = useCartCroutonPresence((s) => s.setVisible);
  const desiredLines = useCart((state) => state.lines);
  const latestMutation = useCart((state) => state.mutation);
  const selectedAddress = useSelectedAddress();
  const lat = selectedAddress?.lat;
  const lng = selectedAddress?.lng;
  const coordinates = useMemo(
    () =>
      lat === undefined || lng === undefined
        ? undefined
        : { lat, lng },
    [lat, lng]
  );
  const { snapshot: reconciledCart, billState, syncFailed } =
    useCartQueryState(coordinates);
  const rows = useMemo(
    () =>
      reconciledCart
        ? cartSnapshotRows(reconciledCart, desiredLines)
        : [],
    [desiredLines, reconciledCart]
  );
  // While a reconciliation is pending, keep the settled server presentation without replaying
  // the local mutation as a pill item. A first load with no snapshot stays hidden.
  const mutation = billState.kind === 'ready' ? latestMutation : undefined;
  const itemCount = reconciledCart ? cartSnapshotItemCount(reconciledCart) : 0;
  // The pill addresses the reconciled cart; it holds no amount of its own (cart.md §5).
  const { cartId } = cartPillBillInputs(billState);
  const snapshot = useMemo<CartPillSnapshot>(
    () => buildCartPillSnapshot(rows, itemCount, mutation),
    [itemCount, rows, mutation]
  );

  // Server-driven offer (debounced + cancel-in-flight). Degrades to null on any failure.
  // Addressed by the reconciled cart's id so the offer reads the same bill the cart does;
  // with no ready bill there is no offer to show.
  const offer = useCartOffer(cartId, itemCount);

  const [state, dispatch] = useReducer(
    cartPillReducer,
    initializeCartPill(snapshot, pathname)
  );

  // Layout effects update the reducer before a changed cart count/route can paint stale copy.
  useLayoutEffect(() => {
    dispatch({ type: 'CART_CHANGED', snapshot });
  }, [snapshot]);

  useLayoutEffect(() => {
    dispatch({ type: 'ROUTE_CHANGED', pathname });
  }, [pathname]);

  // When the surface comes back after being unmounted (sheet closed, hidden route
  // left), re-enter from the bottom edge. Declared after ROUTE_CHANGED so the resume
  // flags it sets win over the route reset in the same commit.
  const suppressed = isPillHiddenRoute(pathname) || sheetOpen;
  const wasSuppressedRef = useRef(suppressed);
  useLayoutEffect(() => {
    if (wasSuppressedRef.current && !suppressed) {
      dispatch({ type: 'SURFACE_RESTORED' });
    }
    wasSuppressedRef.current = suppressed;
  }, [suppressed]);

  // Layer-2 arbiter: publish whether the pill is floating so the tab bar can raise its shadow.
  const pillVisible = !suppressed && state.mode !== 'hidden';
  useEffect(() => {
    setCroutonVisible(pillVisible);
    return () => setCroutonVisible(false);
  }, [pillVisible, setCroutonVisible]);

  // Drive the unlock celebration off the server's crossing flag. Guarded on `offer` presence
  // so a degraded (null) fetch never forces movCrossed:false and cancels a crossed state.
  useEffect(() => {
    if (offer) dispatch({ type: 'OFFER_CHANGED', movCrossed: offer.movCrossed });
  }, [offer]);

  useEffect(() => {
    if (shouldFinishHiddenExit(pathname, state.mode)) {
      dispatch({ type: 'EXIT_FINISHED' });
    }
  }, [pathname, state.mode]);

  // This is the only idle timer in the feature. The unlock hold starts only after
  // celebration completion moves the reducer into `unlockHolding`.
  useEffect(
    () =>
      startCartPillHoldTimer(state.mode, () =>
        dispatch({ type: 'HOLD_EXPIRED' })
      ),
    [state.mode]
  );

  const openCart = useCallback(() => {
    performCartPillPress(hapticCartPillTap, () => router.push('/cart'));
  }, [router]);
  const finishEntry = useCallback(
    (generation: number) => dispatch({ type: 'ENTRY_FINISHED', generation }),
    []
  );
  const finishCelebration = useCallback(
    (generation: number) =>
      dispatch({ type: 'CELEBRATION_FINISHED', generation }),
    []
  );
  const finishExit = useCallback(() => dispatch({ type: 'EXIT_FINISHED' }), []);

  // Keep every hook and reducer effect alive on hidden routes; hide only the rendered
  // surface. A product/variant sheet owns the bottom edge while open.
  if (suppressed) return null;

  if (state.mode === 'hidden') {
    return shouldShowFreeDeliveryNudge(pathname, state.mode, searchMode) && offer?.emptyCartTitle ? (
      <FreeDeliveryStrip
        bottom={freeDeliveryStripBottomOffset(pathname, insets.bottom)}
        reducedMotion={reducedMotion}
        title={offer.emptyCartTitle}
      />
    ) : null;
  }

  const bottom = cartPillBottomOffset(pathname, insets.bottom);

  return (
    <CartPillView
      state={state}
      width={width}
      fontScale={fontScale}
      bottom={bottom}
      reducedMotion={reducedMotion}
      offer={offer}
      // F-073. Offline, `+` on a card morphs the stepper and fires the haptic, but the pill
      // reads the *reconciled* cart, so it sits there disagreeing with three cards and never
      // says why. `syncFailed` — not `syncing`, which is true for a beat on every normal add —
      // is exactly the window where the two are out of step.
      pending={syncFailed}
      onPress={openCart}
      onEntryFinished={finishEntry}
      onCelebrationFinished={finishCelebration}
      onExitFinished={finishExit}
    />
  );
}
