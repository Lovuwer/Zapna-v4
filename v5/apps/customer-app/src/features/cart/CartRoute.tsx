import { useCallback, useMemo } from 'react';
import { Alert } from 'react-native';
import { useRouter, type Href } from 'expo-router';

import type { CartAction } from '../../api/cart-contract';
import { CartScreen } from '../../components/cart/CartScreen';
import {
  useSelectedAddress,
  useSelectedAddressDisplay,
} from '../../store/addresses';
import { useCart } from '../../store/cart';
import { useCartQueryState } from './cartQuery';
import { deriveCartPresentation } from './cartPresentation';

const HOME_ROUTE = '/' as Href;
const ADDRESS_ROUTE = '/cart-address' as Href;
const PAYMENT_ROUTE = '/payment' as Href;

/**
 * Navigation and store adapter. CartScreen receives one complete presentation and never reaches
 * into transport or global state.
 */
export function CartRoute() {
  const router = useRouter();
  const address = useSelectedAddress();
  const addressDisplay = useSelectedAddressDisplay();

  const desiredLines = useCart((state) => state.lines);
  const mutation = useCart((state) => state.mutation);
  const increment = useCart((state) => state.increment);
  const decrement = useCart((state) => state.decrement);
  const removeLine = useCart((state) => state.removeLine);
  const clear = useCart((state) => state.clear);

  const coordinates = useMemo(
    () =>
      address &&
      Number.isFinite(address.lat) &&
      Number.isFinite(address.lng)
        ? { lat: address.lat, lng: address.lng }
        : undefined,
    [address]
  );

  const {
    snapshot,
    billState,
    syncing,
    syncFailed,
    retry: retryCart,
  } = useCartQueryState(coordinates);

  const presentation = useMemo(
    () =>
      deriveCartPresentation({
        desiredLines,
        snapshot,
        billState,
        mutation,
        syncing,
        syncFailed,
        hasLocation: coordinates !== undefined,
      }),
    [
      billState,
      coordinates,
      desiredLines,
      mutation,
      snapshot,
      syncFailed,
      syncing,
    ]
  );

  const goBack = useCallback(() => {
    if (router.canGoBack()) router.back();
    else router.replace(HOME_ROUTE);
  }, [router]);

  const openAddressSelector = useCallback(
    () => router.push(ADDRESS_ROUTE),
    [router]
  );

  const retry = useCallback(() => {
    if (coordinates) retryCart();
    else openAddressSelector();
  }, [coordinates, openAddressSelector, retryCart]);

  const checkout = useCallback(() => {
    if (presentation.phase !== 'content' || !presentation.canCheckout) return;
    router.push(PAYMENT_ROUTE);
  }, [presentation, router]);

  const confirmClear = useCallback(() => {
    Alert.alert(
      'Clear your cart?',
      'This removes every item from this cart.',
      [
        { text: 'Keep items', style: 'cancel' },
        { text: 'Clear cart', style: 'destructive', onPress: clear },
      ]
    );
  }, [clear]);

  const confirmRemove = useCallback(
    (lineId: string, remove: () => void) => {
      const displayName =
        desiredLines.find((line) => line.lineId === lineId)?.name ?? 'this item';
      Alert.alert(
        `Remove ${displayName}?`,
        'This item will be removed from your cart.',
        [
          { text: 'Keep item', style: 'cancel' },
          { text: 'Remove', style: 'destructive', onPress: remove },
        ]
      );
    },
    [desiredLines]
  );

  const decrementLine = useCallback(
    (productId: string, variantId: string, lineId: string) => {
      const line = desiredLines.find((candidate) => candidate.lineId === lineId);
      if (!line) return;
      if (line.qty > 1) {
        decrement(productId, variantId, lineId);
        return;
      }
      confirmRemove(lineId, () => decrement(productId, variantId, lineId));
    },
    [confirmRemove, decrement, desiredLines]
  );

  const remove = useCallback(
    (productId: string, variantId: string, lineId: string) =>
      confirmRemove(lineId, () =>
        removeLine(productId, variantId, lineId)
      ),
    [confirmRemove, removeLine]
  );

  const handleAction = useCallback(
    (action: CartAction) => {
      switch (action.kind) {
        case 'retry':
          retry();
          return;
        case 'select_address':
          openAddressSelector();
          return;
        case 'clear_cart':
          confirmClear();
          return;
        case 'checkout_handoff':
          checkout();
          return;
        case 'open_product':
        case 'open_policy':
        case 'set_desired_quantity':
        case 'remove_line':
          // Typed destinations for these server actions are not implemented yet. Feature-gate
          // them instead of routing to a fixture product or inventing policy UI.
          return;
      }
    },
    [checkout, confirmClear, openAddressSelector, retry]
  );

  return (
    <CartScreen
      presentation={presentation}
      addressTitle={coordinates ? addressDisplay.label : undefined}
      addressLine={coordinates ? addressDisplay.line : undefined}
      onBack={goBack}
      onShop={() => router.replace(HOME_ROUTE)}
      onAddress={openAddressSelector}
      onRetry={retry}
      onClear={confirmClear}
      onCheckout={checkout}
      onDecrement={decrementLine}
      onIncrement={increment}
      onRemove={remove}
      onRetainedAction={handleAction}
    />
  );
}
