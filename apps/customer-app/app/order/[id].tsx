import { useEffect, useState } from 'react';
import { ActivityIndicator, Pressable, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { FlashList } from '@shopify/flash-list';
import Animated, {
  Easing,
  FadeIn,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { useOrders } from '../../src/store/orders';
import { ProductArtwork } from '../../src/components/product/ProductArtwork';
import {
  orderTrackingPresentation,
  TRACKING_STEPS,
} from '../../src/lib/orderTracking';
import { OrderSuccessOverlay } from '../../src/components/order/OrderSuccessOverlay';
import { EmptyOrdersArt } from '../../src/components/illustrations';
import { tokens, withAlpha } from '../../src/theme/tokens';

const NODE = 24;
const TRACK_H = 3;
/** The active node's inner dot. Diameter, not a radius token — it rounds to a circle like `NODE`. */
const DOT = 10;
const LAST = TRACKING_STEPS.length - 1;

/** Pulsing halo behind the active stepper node. */
function NodePulse() {
  const reduce = useReducedMotion();
  const pulse = useSharedValue(0);

  useEffect(() => {
    if (reduce) return;
    pulse.value = withRepeat(
      withSequence(
        withTiming(1, { duration: 750, easing: Easing.out(Easing.quad) }),
        withTiming(0, { duration: 750, easing: Easing.in(Easing.quad) })
      ),
      -1
    );
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [reduce]);

  const style = useAnimatedStyle(() => ({
    opacity: 0.35 * pulse.value,
    transform: [{ scale: 1 + 0.55 * pulse.value }],
  }));

  return (
    <Animated.View
      pointerEvents="none"
      style={[
        {
          position: 'absolute',
          width: NODE,
          height: NODE,
          borderRadius: NODE / 2,
          backgroundColor: tokens.color.savings,
        },
        style,
      ]}
    />
  );
}

function StepNode({ state }: { state: 'done' | 'active' | 'todo' }) {
  if (state === 'done') {
    return (
      <View
        className="items-center justify-center"
        style={{ width: NODE, height: NODE, borderRadius: NODE / 2, backgroundColor: tokens.color.savings }}
      >
        <Ionicons name="checkmark" size={15} color={tokens.color.surface} />
      </View>
    );
  }
  return (
    <View
      className="items-center justify-center bg-surface"
      style={{
        width: NODE,
        height: NODE,
        borderRadius: NODE / 2,
        borderWidth: 2,
        borderColor: state === 'active' ? tokens.color.savings : tokens.color.disabled,
      }}
    >
      {state === 'active' && (
        <View style={{ width: DOT, height: DOT, borderRadius: DOT / 2, backgroundColor: tokens.color.savings }} />
      )}
    </View>
  );
}

/** Amazon-style horizontal 4-step tracker, on Zapna tokens. */
function TrackingStepper({ stage, progress }: { stage: number; progress: number }) {
  const [trackW, setTrackW] = useState(0);
  const fill = useSharedValue(0);

  useEffect(() => {
    fill.value = withTiming(progress / LAST, { duration: 850, easing: Easing.out(Easing.cubic) });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [progress]);

  const fillStyle = useAnimatedStyle(() => ({ width: trackW * fill.value }), [trackW]);
  const columnPct = 100 / TRACKING_STEPS.length;

  return (
    <View>
      <View>
        {/* Connector track between the first and last node centers. */}
        <View
          onLayout={(e) => setTrackW(e.nativeEvent.layout.width)}
          style={{
            position: 'absolute',
            left: `${columnPct / 2}%`,
            right: `${columnPct / 2}%`,
            top: NODE / 2 - TRACK_H / 2,
            height: TRACK_H,
            borderRadius: TRACK_H / 2,
            backgroundColor: tokens.color.border,
            overflow: 'hidden',
          }}
        >
          <Animated.View
            style={[{ height: TRACK_H, borderRadius: TRACK_H / 2, backgroundColor: tokens.color.savings }, fillStyle]}
          />
        </View>
        <View className="flex-row">
          {TRACKING_STEPS.map((step, i) => (
            <View key={step.key} className="items-center" style={{ width: `${columnPct}%` }}>
              <View className="items-center justify-center">
                {i === stage && stage < LAST && <NodePulse />}
                <StepNode state={i < stage || stage === LAST ? 'done' : i === stage ? 'active' : 'todo'} />
              </View>
              <Text
                className={i <= stage ? 'font-figSemi text-ink' : 'font-figSemi text-ink2'}
                style={{ fontSize: 11, marginTop: 6, textAlign: 'center' }}
              >
                {step.label}
              </Text>
            </View>
          ))}
        </View>
      </View>
    </View>
  );
}

export default function OrderTrackingScreen() {
  const { id, celebrate } = useLocalSearchParams<{ id: string; celebrate?: string }>();
  const order = useOrders((s) => s.orders.find((o) => o.id === id));
  const orderLoadState = useOrders((s) => s.loadState);
  const router = useRouter();
  const insets = useSafeAreaInsets();

  const [celebrating, setCelebrating] = useState(celebrate === '1');
  const polledTracking = order ? orderTrackingPresentation(order.status) : null;
  const delivered = order?.status === 'delivered';

  // Poll the same persisted order projection used by operator, picker, and rider surfaces.
  useEffect(() => {
    void useOrders.getState().refresh();
    if (polledTracking?.terminal) return;
    const timer = setInterval(() => {
      void useOrders.getState().refresh();
    }, 5_000);
    return () => clearInterval(timer);
  }, [id, polledTracking?.terminal]);

  if (!order) {
    // F-109. Was a bare grey `Order not found.` on a blank screen with a 37.3 dp text link and
    // no `accessibilityRole` — a developer's error string, the only control on the screen, and
    // TalkBack could not announce it as actionable. Now the app's own empty-state template
    // (illustration · headline · supporting line · CTA), and the same header chrome the loaded
    // branch has, so a stale SMS link is not a dead end.
    return (
      <View className="flex-1 bg-grouped">
        <View className="bg-surface" style={{ paddingTop: insets.top + 6 }}>
          <View className="flex-row items-center px-4 pb-3" style={{ gap: 12 }}>
            <Pressable
              onPress={() => router.replace('/')}
              accessibilityRole="button"
              accessibilityLabel="Back to home"
              hitSlop={tokens.hitSlop.icon20}
            >
              <Ionicons name="arrow-back" size={24} color={tokens.color.ink} />
            </Pressable>
            <Text className="font-figBold text-ink" style={{ fontSize: 19 }}>
              Your order
            </Text>
          </View>
        </View>

        <View
          className="flex-1 items-center justify-center"
          style={{ paddingHorizontal: tokens.space.screenHorizontal }}
        >
          {orderLoadState === 'idle' || orderLoadState === 'loading' ? (
            <ActivityIndicator color={tokens.color.primary} size="large" />
          ) : (
            <EmptyOrdersArt />
          )}
          <Text
            className="font-figBold text-center"
            style={{
              marginTop: tokens.space.stateGap,
              fontSize: tokens.type.emptyStateTitle.size,
              lineHeight: tokens.type.emptyStateTitle.lh,
              color: tokens.color.inkMax,
            }}
          >
            {orderLoadState === 'error'
              ? 'Order status unavailable'
              : orderLoadState === 'ready'
                ? 'We can’t find that order'
                : 'Loading your order'}
          </Text>
          <Text
            className="font-fig text-center"
            style={{
              marginTop: tokens.space.stateGap,
              fontSize: tokens.type.subtitle.size,
              lineHeight: tokens.type.subtitle.lh,
              color: tokens.color.inkMuted,
            }}
          >
            {orderLoadState === 'error'
              ? 'We couldn’t refresh this order. Try again.'
              : orderLoadState === 'ready'
                ? 'It may have been placed on another account, or the link has expired.'
                : 'Checking the latest status from the store.'}
          </Text>
          <Pressable
            onPress={() => {
              if (orderLoadState === 'error') {
                void useOrders.getState().refresh();
                return;
              }
              router.replace('/');
            }}
            accessibilityRole="button"
            accessibilityLabel={
              orderLoadState === 'error' ? 'Retry order status' : 'Browse the store'
            }
            className="bg-primary rounded-btn items-center justify-center px-7"
            style={{ height: tokens.size.cta, marginTop: tokens.space.feedEdge }}
          >
            <Text
              className="font-figBold text-onPrimary"
              style={{ fontSize: tokens.type.cta.size, lineHeight: tokens.type.cta.lh }}
            >
              {orderLoadState === 'error' ? 'Retry' : 'Browse the store'}
            </Text>
          </Pressable>
        </View>
      </View>
    );
  }

  const tracking = orderTrackingPresentation(order.status);
  const deliveredAt = new Date(order.updatedAt);

  return (
    <View className="flex-1 bg-grouped" testID={`golden-order-status-${order.id}`}>
      {/* Header */}
      <View className="bg-surface" style={{ paddingTop: insets.top + 6 }}>
        <View className="flex-row items-center px-4 pb-3" style={{ gap: 12 }}>
          <Pressable onPress={() => router.replace('/')} hitSlop={8} accessibilityLabel="Back to home">
            <Ionicons name="arrow-back" size={24} color={tokens.color.ink} />
          </Pressable>
          <View className="flex-1">
            <Text className="font-figBold text-ink" style={{ fontSize: 19 }}>
              Your order
            </Text>
            <Text className="font-fig text-ink2" style={{ fontSize: 13 }}>
              {order.storeName} • {order.lines.length} {order.lines.length === 1 ? 'item' : 'items'}
            </Text>
          </View>
        </View>
      </View>

      <FlashList
        data={order.lines}
        keyExtractor={(line) => `${line.productId}:${line.variantId}`}
        renderItem={({ item: line }) => (
          <View className="bg-surface px-4 py-2.5" style={{ borderTopWidth: 1, borderColor: tokens.color.divider }}>
            <View className="flex-row items-center" style={{ gap: 12 }}>
              <ProductArtwork
                name={line.name}
                source={line.image}
                size={40}
                borderRadius={tokens.radius.thumbTile}
              />
              <View className="flex-1">
                <Text className="font-figSemi text-ink text-sm" numberOfLines={1}>{line.name}</Text>
                <Text className="font-fig text-ink2 text-xs mt-0.5">
                  {line.label} × {line.qty}
                  {line.state === 'unavailable' ? ' · Unavailable' : ''}
                </Text>
              </View>
              <Text className="font-figSemi text-ink text-sm">{line.displayLineTotal ?? '—'}</Text>
            </View>
          </View>
        )}
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ padding: 12, paddingBottom: 28 }}
        ListHeaderComponent={
          <>
        {/* Status hero + stepper.
            order-details.md §F.2 measured the tracking module's entry off `[E-TRACK-CSS]`:
            opacity 0 → 1, 500 ms, CSS `ease-in`. It is the only motion in this batch whose
            duration, curve AND target were all captured, so it ships whole — the duration as
            `motion.orderTrackingEnterMs`, the curve as its Reanimated equivalent
            `Easing.in(Easing.ease)`, and nothing else. No slide, no scale: none was measured.
            Reanimated layout animations default to `ReduceMotion.System`, so an OS reduce-motion
            request renders the card at its end state instead. */}
        <Animated.View
          entering={FadeIn.duration(tokens.motion.orderTrackingEnterMs).easing(
            Easing.in(Easing.ease)
          )}
        >
          <View className="bg-surface rounded-card px-4 pt-5 pb-4">
          <Text className="font-figBold text-ink" style={{ fontSize: tokens.type.title.size }}>
            {tracking.title}
          </Text>
          <Text className="font-fig text-ink2 text-sm mt-1 mb-5">{tracking.sub}</Text>

          <TrackingStepper stage={tracking.stage} progress={tracking.progress} />

          <View
            className="flex-row items-center rounded-btn px-3 py-2.5 mt-5"
            style={{ gap: 8, backgroundColor: delivered ? tokens.color.selectedBg : withAlpha(tokens.color.tileBg, 0.6) }}
          >
            <Ionicons
              name={
                delivered
                  ? 'checkmark-circle'
                  : tracking.exception
                    ? 'alert-circle-outline'
                    : 'time-outline'
              }
              size={16}
              color={delivered ? tokens.color.savings : tokens.color.accentInk}
            />
            <Text
              className="font-figSemi flex-1"
              style={{ fontSize: 13, color: delivered ? tokens.color.savings : tokens.color.ink }}
            >
              {delivered
                ? `Delivered at ${deliveredAt.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}`
                : tracking.exception
                  ? tracking.title
                  : `Arriving in your ${order.deliverySlot.label} slot`}
            </Text>
          </View>
          </View>
        </Animated.View>

        <View
          className="bg-surface px-4 pt-4"
          style={{ borderTopLeftRadius: tokens.radius.card, borderTopRightRadius: tokens.radius.card, marginTop: 12 }}
        >
          <Text className="font-figBold text-ink text-base pb-2">Your items</Text>
        </View>
          </>
        }
        ListFooterComponent={
          <>
        {/* Total, and the bottom of the items card the header opened */}
        <View
          className="bg-surface px-4 pb-2"
          style={{ borderBottomLeftRadius: tokens.radius.card, borderBottomRightRadius: tokens.radius.card }}
        >
          <View
            className="flex-row items-center justify-between py-3"
            style={{ borderTopWidth: 1, borderColor: tokens.color.divider }}
          >
            <Text className="font-figBold text-ink text-sm">Order total</Text>
            <Text className="font-figBold text-ink text-sm">{order.bill.displayTotal}</Text>
          </View>
        </View>

        {/* Address */}
        <View className="bg-surface rounded-card px-4 py-4 mt-3">
          <Text className="font-figSemi text-ink2 text-xs mb-2" style={{ letterSpacing: 1.5 }}>
            DELIVERING TO
          </Text>
          <View className="flex-row" style={{ gap: 10 }}>
            <Ionicons name="location-outline" size={20} color={tokens.color.accentInk} />
            <View className="flex-1">
              <Text className="font-figSemi text-ink text-sm">{order.address.saveAs}</Text>
              <Text className="font-fig text-ink2 text-xs mt-0.5">
                {[order.address.building, order.address.street, order.address.area].filter(Boolean).join(', ')}
              </Text>
            </View>
          </View>
        </View>

          </>
        }
      />

      {/* Footer */}
      <View
        className="bg-surface border-t border-border px-4 pt-3"
        style={{ paddingBottom: insets.bottom + 12 }}
      >
        <Pressable
          onPress={() => router.replace('/')}
          accessibilityRole="button"
          className="bg-primary rounded-btn items-center justify-center"
          style={{ height: 52 }}
        >
          <Text className="font-figBold text-onPrimary text-base">Continue shopping</Text>
        </Pressable>
      </View>

      {celebrating && <OrderSuccessOverlay onDone={() => setCelebrating(false)} />}
    </View>
  );
}
