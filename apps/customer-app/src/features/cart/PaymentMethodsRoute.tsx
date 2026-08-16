import { useEffect, useMemo, useRef, useState, type ReactNode } from 'react';
import {
  ActivityIndicator,
  Pressable,
  Text,
  View,
} from 'react-native';
import Animated, { FadeInDown } from 'react-native-reanimated';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { FlashList } from '@shopify/flash-list';

import { cartItemCount, useCart } from '../../store/cart';
import {
  useAddresses,
  useSelectedAddress,
  useSelectedAddressDisplay,
} from '../../store/addresses';
import { STORE } from '../../api/store';
import { hapticSelect, hapticSuccess } from '../../lib/haptics';
import type { CheckoutPaymentMethod } from '../../api/payment-methods';
import {
  checkoutAttemptFingerprint,
  createCustomerCheckoutAttempt,
  shouldRotateCustomerCheckoutAttempt,
  submitCustomerCODOrder,
  type CustomerCheckoutAttempt,
  type CustomerCODCheckoutScope,
} from '../../api/checkout';
import { canEnterPayment } from '../../lib/checkoutGate';
import { cartSnapshotItemCount } from '../../lib/cartSnapshot';
import { useServiceabilityVerdict } from '../../hooks/useServiceabilityVerdict';
import { useOrders } from '../../store/orders';
import { tokens } from '../../theme/tokens';
import {
  PaymentBackIcon,
  PaymentRoleIcon,
} from '../../components/payment/PaymentIcons';
import { useCartQueryState } from './cartQuery';

const phase1PaymentMethods: readonly CheckoutPaymentMethod[] = [
  {
    id: 'cod',
    kind: 'cod',
    displayName: 'Cash on delivery',
    supportingText: 'Pay when your order arrives',
    payUsingDisplay: 'Cash on delivery',
    actionDisplay: 'Place order',
    enabled: true,
  },
];

const phase1PaymentGroups = [
  {
    groupId: 'phase1-cod',
    displayTitle: 'Pay on delivery',
    methods: phase1PaymentMethods,
  },
];

const dashedTop = {
  borderTopWidth: 1,
  borderStyle: 'dashed' as const,
  borderColor: tokens.color.divider,
};

function IconTile({ children }: { children: ReactNode }) {
  return (
    <View
      className="items-center justify-center bg-surface"
      style={{ width: 44, height: 44, borderRadius: 12, borderWidth: 1, borderColor: tokens.color.hairline }}
    >
      {children}
    </View>
  );
}

function Radio({ selected }: { selected: boolean }) {
  return (
    <View
      className="items-center justify-center"
      style={{
        width: 22,
        height: 22,
        borderRadius: 11,
        borderWidth: selected ? 6.5 : 1.5,
        borderColor: selected ? tokens.color.accentInk : tokens.color.hint,
      }}
    />
  );
}

function SectionTitle({ children }: { children: string }) {
  return (
    <Text
      accessibilityRole="header"
      className="font-figBold text-ink"
      style={{ fontSize: 18, marginTop: 22, marginBottom: 12 }}
    >
      {children}
    </Text>
  );
}

/** Timeline dot with an optional connector tail below it (store → doorstep). */
function TimelineDot({ tail }: { tail?: boolean }) {
  return (
    <View className="items-center" style={{ width: 14 }}>
      <View
        style={{
          width: 12,
          height: 12,
          borderRadius: 6,
          borderWidth: 3,
          borderColor: tokens.color.accentInk,
        }}
      />
      {tail && <View style={{ flex: 1, width: 2.5, backgroundColor: tokens.color.accentInk }} />}
    </View>
  );
}

export function PaymentMethodsRoute() {
  const lines = useCart((s) => s.lines);
  const slot = useCart((s) => s.slot);
  const clearCart = useCart((s) => s.clear);
  const selectedAddress = useSelectedAddress();
  const coordinates = useMemo(
    () =>
      selectedAddress &&
      Number.isFinite(selectedAddress.lat) &&
      Number.isFinite(selectedAddress.lng)
        ? { lat: selectedAddress.lat, lng: selectedAddress.lng }
        : undefined,
    [selectedAddress]
  );
  const { billState } = useCartQueryState(coordinates);
  const serviceability = useServiceabilityVerdict(selectedAddress?.lat, selectedAddress?.lng);
  const bill = billState.kind === 'ready' ? billState.bill : undefined;
  const billLocation = billState.kind === 'ready' ? coordinates : undefined;
  // A bill the server priced without a total cannot be paid: there is no amount to put on the
  // button, and composing one here is exactly what SYS-20 forbids.
  const displayTotal = bill?.displayTotal;
  const orderLocation = selectedAddress
    ? { lat: selectedAddress.lat, lng: selectedAddress.lng }
    : undefined;
  const itemCount =
    billState.kind === 'ready' ? cartSnapshotItemCount(billState.cart) : cartItemCount(lines);
  const display = useSelectedAddressDisplay();
  const receiver = useAddresses(
    (s) => (s.addresses.find((a) => a.id === s.selectedId) ?? s.addresses[0])?.receiverName
  );

  const router = useRouter();
  const insets = useSafeAreaInsets();
  const methods = phase1PaymentMethods;
  const [selected, setSelected] = useState<string | null>('cod');
  const [submissionState, setSubmissionState] = useState<
    'idle' | 'submitting' | 'failed'
  >('idle');
  const attemptRef = useRef<CustomerCheckoutAttempt | undefined>(undefined);
  const requestControllerRef = useRef<AbortController | undefined>(undefined);
  useEffect(
    () => () => {
      requestControllerRef.current?.abort();
    },
    [],
  );
  const method = methods.find((candidate) => candidate.id === selected);
  const canPayNow = canEnterPayment({
    itemCount,
    bill: displayTotal === undefined ? undefined : bill,
    snapshotLocation: billLocation,
    orderLocation,
    serviceabilityStatus: serviceability?.serviceabilityStatus,
  });

  const goBack = () => {
    if (router.canGoBack()) router.back();
    else router.replace(itemCount === 0 ? '/' : '/cart');
  };

  // Deep-link / stale-stack guard: nothing to pay for. Payment is unreachable without a
  // fresh authoritative bill too (cart.md §2). (Skipped once paid — the cart is cleared
  // while this screen is still mounted behind the tracking transition.)
  if (!canPayNow) {
    const empty = itemCount === 0;
    return (
      <View className="flex-1 bg-grouped items-center justify-center" style={{ padding: 32 }}>
        <Text className="font-figSemi text-ink2 text-base text-center">
          {empty
            ? 'Your cart is empty.'
            : !bill
              ? 'Your bill is not ready yet.'
              : 'Ordering is unavailable right now.'}
        </Text>
        <Pressable
          onPress={() => (empty ? router.replace('/') : goBack())}
          hitSlop={8}
        >
          <Text className="font-figBold text-accentInk text-base mt-3">
            {empty ? 'Back to shopping' : 'Back to cart'}
          </Text>
        </Pressable>
      </View>
    );
  }

  const select = (id: string) => {
    hapticSelect();
    setSelected(id);
  };

  const submitOrder = async () => {
    if (submissionState === 'submitting' || method?.kind !== 'cod') return;
    if (
      !selectedAddress?.serverAddressId ||
      !selectedAddress.addressVersion ||
      !selectedAddress.storeId ||
      !selectedAddress.outletId ||
      !slot?.id ||
      !slot.version
    ) {
      setSubmissionState('failed');
      return;
    }
    const scope: CustomerCODCheckoutScope = {
      addressId: selectedAddress.serverAddressId,
      addressVersion: selectedAddress.addressVersion,
      storeId: selectedAddress.storeId,
      outletId: selectedAddress.outletId,
      windowSlotId: slot.id,
      windowSlotVersion: slot.version,
      paymentMethod: 'cod',
    };
    const fingerprint = checkoutAttemptFingerprint(scope);
    if (attemptRef.current?.fingerprint !== fingerprint) {
      attemptRef.current = createCustomerCheckoutAttempt(scope);
    }
    const attempt = attemptRef.current;
    const controller = new AbortController();
    requestControllerRef.current?.abort();
    requestControllerRef.current = controller;
    setSubmissionState('submitting');
    try {
      const order = await submitCustomerCODOrder(scope, {
        previewIdempotencyKey: attempt.previewIdempotencyKey,
        admissionIdempotencyKey: attempt.admissionIdempotencyKey,
        signal: controller.signal,
      });
      attemptRef.current = undefined;
      clearCart();
      await useOrders.getState().refresh();
      hapticSuccess();
      router.replace(`/order/${order.orderId}?celebrate=1`);
    } catch (error) {
      if (error instanceof Error && error.name === 'AbortError') return;
      if (shouldRotateCustomerCheckoutAttempt(error)) {
        attemptRef.current = undefined;
      }
      setSubmissionState('failed');
    } finally {
      if (requestControllerRef.current === controller) {
        requestControllerRef.current = undefined;
      }
    }
  };

  const methodRow = (m: CheckoutPaymentMethod) => {
    const available = m.enabled;
    return (
      <Pressable
        key={m.id}
        accessibilityRole="radio"
        accessibilityState={{ disabled: !available, selected: selected === m.id }}
        accessibilityLabel={
          available
            ? `Pay using ${m.displayName}`
            : `${m.displayName} unavailable`
        }
        disabled={!available}
        onPress={available ? () => select(m.id) : undefined}
        className="flex-row items-center px-4"
        style={{
          paddingVertical: tokens.space.paymentRowInset,
          gap: tokens.space.paymentRowInset,
          opacity: available ? undefined : tokens.opacity.disabled,
        }}
      >
        <IconTile>
          <PaymentRoleIcon
            kind={m.kind}
            color={available ? tokens.color.ink : tokens.color.ink2}
            size={tokens.size.iconLg}
          />
        </IconTile>
        <View className="flex-1">
          <Text
            className={available ? 'font-figSemi text-ink' : 'font-figSemi text-ink2'}
            style={{ fontSize: tokens.type.body1.size }}
          >
            {m.displayName}
          </Text>
          {m.supportingText && (
            <Text
              className="font-fig text-ink2"
              style={{
                fontSize: tokens.type.overline.size,
                marginTop: tokens.space.paymentSubGap,
              }}
              numberOfLines={1}
            >
              {m.supportingText}
            </Text>
          )}
        </View>
        {available ? (
          <Radio selected={selected === m.id} />
        ) : (
          <Text className="font-figSemi text-ink2 text-xs">Unavailable</Text>
        )}
      </Pressable>
    );
  };

  return (
    <View className="flex-1 bg-grouped">
      {/* Header + delivery route block (white, rounded bottom like the reference) */}
      <View
        className="bg-surface"
        style={{
          paddingTop: insets.top + 6,
          borderBottomLeftRadius: tokens.radius.card,
          borderBottomRightRadius: tokens.radius.card,
        }}
      >
        <View className="flex-row items-center px-4" style={{ gap: 12 }}>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Back"
            onPress={goBack}
            hitSlop={8}
          >
            <PaymentBackIcon
              color={tokens.color.ink}
              size={tokens.size.iconLg}
            />
          </Pressable>
          <View>
            <Text
              accessibilityRole="header"
              className="font-figBold text-ink"
              style={{ fontSize: 19 }}
            >
              Payment Options
            </Text>
            <Text className="font-fig text-ink2" style={{ fontSize: 13 }}>
              {itemCount} {itemCount === 1 ? 'item' : 'items'}
              {displayTotal ? `. Total: ${displayTotal}` : ''}
            </Text>
          </View>
        </View>

        <View className="px-4 pt-5 pb-4">
          <View className="flex-row" style={{ gap: 10 }}>
            <TimelineDot tail />
            <Text className="font-fig flex-1" style={{ fontSize: 14, marginBottom: 14 }} numberOfLines={1}>
              <Text className="font-figSemi text-ink">{STORE.name}</Text>
              <Text className="text-ink2">  |  Your local supermarket</Text>
            </Text>
          </View>
          <View className="flex-row" style={{ gap: 10 }}>
            <TimelineDot />
            <Text className="font-fig flex-1" style={{ fontSize: 14 }} numberOfLines={1}>
              <Text className="font-figSemi text-ink">{receiver ?? display.label}</Text>
              <Text className="text-ink2">  |  {display.line}</Text>
            </Text>
          </View>
          <Text className="font-fig text-ink2 mt-3" style={{ fontSize: 14 }}>
            {slot ? (
              <>
                Delivery Slot: <Text className="font-figBold text-ink">{slot.label}</Text>
              </>
            ) : (
              'A delivery slot is required before order placement.'
            )}
          </Text>
        </View>
      </View>

      <FlashList
        accessibilityRole="list"
        showsVerticalScrollIndicator={false}
        data={phase1PaymentGroups}
        keyExtractor={(group) => group.groupId}
        getItemType={() => 'payment-method-group'}
        contentContainerStyle={{ paddingHorizontal: 16, paddingBottom: 32 }}
        renderItem={({ item: group }) => (
          <View>
            <SectionTitle>{group.displayTitle}</SectionTitle>
            <View className="bg-surface rounded-card" style={{ paddingVertical: 2 }}>
              {group.methods.map((m, i) => (
                <View key={m.id}>
                  {i > 0 && <View style={{ ...dashedTop, marginLeft: 74 }} />}
                  {methodRow(m)}
                </View>
              ))}
            </View>
          </View>
        )}
      />

      {/* Pay bar appears once a method is chosen — same idiom as the cart footer. */}
      {method?.enabled && displayTotal && (
        <Animated.View
          entering={FadeInDown.duration(220)}
          className="bg-surface border-t border-border flex-row items-center px-4 pt-3"
          style={{
            paddingBottom: insets.bottom + tokens.space.sheetBottom,
            gap: tokens.space.sheetTitleGap,
          }}
        >
          <View className="flex-1">
            <Text className="font-fig text-ink2 text-[10px]" style={{ letterSpacing: 1 }}>
              PAY USING
            </Text>
            <Text className="font-figSemi text-ink text-base" numberOfLines={1}>
              {method.payUsingDisplay}
            </Text>
          </View>
          <Pressable
            accessibilityRole="button"
            accessibilityLabel={
              submissionState === 'submitting'
                ? 'Placing order'
                : `${method.payUsingDisplay} selected. Place order`
            }
            accessibilityState={{ disabled: submissionState === 'submitting' }}
            disabled={submissionState === 'submitting'}
            onPress={() => void submitOrder()}
            className="items-end justify-center"
          >
            {submissionState === 'submitting' ? (
              <ActivityIndicator color={tokens.color.accentInk} />
            ) : method.actionDisplay !== undefined ? (
              <Text className="font-figBold text-accentInk text-sm">
                {method.actionDisplay}
              </Text>
            ) : null}
            {submissionState === 'failed' && (
              <Text
                accessibilityLiveRegion="assertive"
                className="font-fig text-alert text-xs"
              >
                Couldn&apos;t place order. Try again.
              </Text>
            )}
          </Pressable>
        </Animated.View>
      )}
    </View>
  );
}
