import { useEffect, useState } from 'react';
import { Modal, Pressable, ScrollView, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { useOrders } from '../src/store/orders';
import { useCart } from '../src/store/cart';
import { useProfile } from '../src/store/profile';
import { getProductsByIds } from '../src/api/catalog';
import type { Order } from '../src/lib/orderBook';
import {
  ACCOUNT_MENU_ROWS,
  ACCOUNT_POPOVER_ROW_LAYOUT,
  ACCOUNT_POPOVER_ROWS,
  ORDER_LINES_SHOWN,
  ORDER_STATUS_TOP_ROW_PROPS,
  moreItemsLabel,
  orderStatusPresentation,
  quantityChip,
} from '../src/lib/accountView';
import { nextJourneyEndAt } from '../src/lib/orderTracking';
import { hapticConfirm, hapticTap } from '../src/lib/haptics';
import { tokens } from '../src/theme/tokens';
import { AccountKebabIcon } from '../src/components/account/account-icons';
import { AccountHeader, ACCOUNT_HEADER_HEIGHT } from '../src/components/account/account-header';
import { AccountSectionHeader } from '../src/components/account/account-section-header';
import { MembershipCard } from '../src/components/account/membership-card';
import { EmptyOrdersArt } from '../src/components/illustrations';

const APP_VERSION_LINE = 'App version 1.0.0 (54)';
const CONTROL = tokens.size.accountHeaderControl;
// [M] the reference's past-orders page shows 3 cards, then VIEW MORE ORDERS.
const ORDERS_PAGE = 3;

function formatPlacedAt(iso: string): string {
  const d = new Date(iso);
  const day = d.toLocaleDateString([], { day: 'numeric', month: 'short' });
  const time = d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' });
  return `Ordered on ${day}, ${time}`;
}

/** account.md §3.7: store, location, `Order status: …`, `N X` line items, `& N more`, date + total. */
function OrderCard({ order, onReorder }: { order: Order; onReorder: (o: Order) => void }) {
  const router = useRouter();
  // §3.7 renders order.status; the elapsed-time derivation stays in /order/[id].
  const status = orderStatusPresentation(order.status);
  const shown = order.lines.slice(0, ORDER_LINES_SHOWN);
  const more = moreItemsLabel(order.lines.length);
  // Pressable collapses its subtree into one a11y node, so the card's own label has to
  // carry what §6.A.4 reads off it: store, status and per-line quantity text.
  const label = [
    `Order from ${order.storeName}, ${order.address.area}`,
    `Order status: ${status.label}`,
    [...shown.map((l) => `${l.name}, quantity ${l.qty}`), more].filter(Boolean).join(', '),
    // The stored bill's own total, verbatim. An order whose bill stated none says so.
    `${formatPlacedAt(order.placedAt)}, total ${order.bill.displayTotal ?? 'unavailable'}`,
  ].join('. ');

  return (
    <Pressable
      onPress={() => {
        hapticTap();
        router.push(`/order/${order.id}`);
      }}
      accessibilityRole="button"
      accessibilityLabel={label}
      className="bg-surface rounded-card"
      style={{ borderWidth: 1, borderColor: tokens.color.hairline, padding: 14, marginTop: 12 }}
    >
      <View className={ORDER_STATUS_TOP_ROW_PROPS.topRowClassName}>
        <View className={ORDER_STATUS_TOP_ROW_PROPS.leadingContentClassName}>
          <Text className="font-figBold" style={{ fontSize: 15, color: tokens.color.inkMax }} numberOfLines={1}>
            {order.storeName}
          </Text>
          <Text className="font-fig mt-0.5" style={{ fontSize: 13, color: tokens.color.inkMuted }} numberOfLines={1}>
            {order.address.area}
          </Text>
        </View>
        <View
          className={ORDER_STATUS_TOP_ROW_PROPS.statusClassName}
          style={ORDER_STATUS_TOP_ROW_PROPS.statusStyle}
        >
          <Text
            className="font-figMed"
            style={{ fontSize: 12, color: tokens.color[status.colorRole] }}
          >
            Order status: {status.label}
          </Text>
          {status.showCheckGlyph ? (
            <Ionicons name="checkmark-circle" size={14} color={tokens.color[status.colorRole]} />
          ) : null}
        </View>
      </View>

      <View style={{ marginTop: 10 }}>
        {shown.map((line) => (
          <View
            key={`${line.productId}:${line.variantId}`}
            className="flex-row items-center"
            accessibilityLabel={`${line.name}, quantity ${line.qty}`}
            style={{ marginTop: 2 }}
          >
            <Text
              className="font-figBold bg-grouped rounded-full text-center"
              style={{
                minWidth: 30,
                paddingHorizontal: 6,
                paddingVertical: 2,
                fontSize: 11,
                color: tokens.color.ink,
              }}
            >
              {quantityChip(line.qty)}
            </Text>
            <Text
              className="font-fig text-ink flex-1"
              numberOfLines={1}
              style={{ marginLeft: 10, fontSize: 14 }}
            >
              {line.name}
            </Text>
          </View>
        ))}
        {more ? (
          <Text className="font-figMed text-accentInk" style={{ marginTop: 6, fontSize: 13 }}>
            {more}
          </Text>
        ) : null}
      </View>

      <View
        className="flex-row items-center justify-between mt-3 pt-3"
        style={{ borderTopWidth: 1, borderColor: tokens.color.divider }}
      >
        <Text className="font-fig" style={{ fontSize: 13, color: tokens.color.inkMuted }}>
          {formatPlacedAt(order.placedAt)}
          {order.bill.displayTotal ? ` · ${order.bill.displayTotal}` : ''}
        </Text>
        <Pressable
          onPress={() => onReorder(order)}
          hitSlop={tokens.hitSlop.compactText}
          accessibilityRole="button"
          accessibilityLabel="Reorder"
        >
          <Text className="font-figBold text-accentInk" style={{ fontSize: 13, letterSpacing: 0.6 }}>
            REORDER
          </Text>
        </Pressable>
      </View>
    </Pressable>
  );
}

export default function AccountScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const orders = useOrders((s) => s.orders);
  const name = useProfile((s) => s.name);
  const phone = useProfile((s) => s.mobile);
  const email = useProfile((s) => s.email);
  const [menuOpen, setMenuOpen] = useState(false);
  const [visibleOrders, setVisibleOrders] = useState(ORDERS_PAGE);

  // This list is the only surface that renders the stored `status`, so it owns the one timer that
  // keeps the record honest: fire exactly when the soonest journey ends (or straight away if it
  // already has, which covers arriving here after the tracker ran). `settleElapsed` only writes
  // when something moved, so the effect re-runs at most once per settled order and then stops.
  const nextSettleAt = nextJourneyEndAt(orders);
  useEffect(() => {
    if (nextSettleAt === null) return;
    const delay = nextSettleAt - Date.now();
    // Already over — settle in this commit rather than a timer tick later, so arriving from the
    // tracker never shows a frame of "On the way" for an order it just called Delivered.
    if (delay <= 0) {
      useOrders.getState().settleElapsed();
      return;
    }
    const timer = setTimeout(() => useOrders.getState().settleElapsed(), delay);
    return () => clearTimeout(timer);
  }, [nextSettleAt]);

  const reorder = async (order: Order) => {
    hapticConfirm();
    const products = await getProductsByIds(order.lines.map((l) => l.productId));
    const cart = useCart.getState();
    for (const line of order.lines) {
      const product = products.find((p) => p.id === line.productId);
      const variant = product?.variants.find((v) => v.id === line.variantId);
      if (!product || !variant) continue;
      for (let i = 0; i < line.qty; i++) cart.add(product, variant);
    }
    router.push('/cart');
  };
  const accountMenuButton = (
    <Pressable
      onPress={() => {
        hapticTap();
        setMenuOpen(true);
      }}
      accessibilityRole="button"
      accessibilityLabel="More options"
      accessibilityState={{ expanded: menuOpen }}
      className="items-center justify-center"
      style={{ width: CONTROL, height: CONTROL }}
    >
      <AccountKebabIcon color={tokens.color.inkMax} />
    </Pressable>
  );

  return (
    <View className="flex-1 bg-surface">
      <AccountHeader
        title="My account"
        rightAction={accountMenuButton}
      />
      <ScrollView
        showsVerticalScrollIndicator={false}
        contentContainerStyle={{ flexGrow: 1 }}
      >
        {/* This hero follows the safe-area header in normal flow, so their text cannot collide. */}
        <View
          style={{
            backgroundColor: tokens.color.tileBg,
            paddingTop: 20,
            paddingHorizontal: 16,
            paddingBottom: 28,
            borderBottomLeftRadius: 24,
            borderBottomRightRadius: 24,
          }}
        >
          <Text className="font-figBold" style={{ fontSize: 26, color: tokens.color.inkMax }}>
            {name}
          </Text>
          {phone ? (
            <Text className="font-fig mt-1.5" style={{ fontSize: 16, color: tokens.color.inkMuted }}>
              +91 – {phone}
            </Text>
          ) : null}
          {email ? (
            <Text
              className="font-fig"
              numberOfLines={1}
              style={{
                marginTop: tokens.space.stateGap,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                color: tokens.color.ink2,
              }}
            >
              {email}
            </Text>
          ) : null}
        </View>

        <MembershipCard />

        {/* Menu list — §0 leaves exactly one live row; the quick-tile grid is gone. */}
        <View
          className="bg-surface rounded-card overflow-hidden"
          style={{
            marginHorizontal: tokens.space.feedEdge,
            marginTop: tokens.space.accountBlockGap,
            borderWidth: 1,
            borderColor: tokens.color.hairline,
          }}
        >
          {ACCOUNT_MENU_ROWS.map((row, i) => (
            <View key={row.key}>
              {i > 0 && (
                <View style={{ height: 1, backgroundColor: tokens.color.divider, marginLeft: 52 }} />
              )}
              <Pressable
                onPress={() => {
                  hapticTap();
                  router.push({ pathname: row.route, params: row.params });
                }}
                accessibilityRole="button"
                accessibilityLabel={row.label}
                android_ripple={tokens.ripple.onLight}
                className="flex-row items-center"
                style={{
                  height: tokens.size.accountMenuRow,
                  paddingLeft: tokens.space.feedEdge,
                  paddingRight: 14,
                }}
              >
                <Ionicons name={row.icon} size={22} color={tokens.color.ink} />
                <Text className="font-figMed text-ink flex-1" style={{ fontSize: 16, marginLeft: 16 }}>
                  {row.label}
                </Text>
                <Ionicons name="chevron-forward" size={16} color={tokens.color.ink2} />
              </Pressable>
            </View>
          ))}
        </View>

        {/* F-089 — was the third of three section-header styles in the account cluster (13 px caps
            on white); now the one survivor, keeping account.md's measured [M] 32 gap. */}
        <AccountSectionHeader title="PAST ORDERS" topGap={tokens.space.accountSectionGap} />

        {orders.length === 0 ? (
          // flexGrow: the grey panel fills to the screen bottom like the reference.
          <View
            className="bg-grouped items-center"
            style={{
              paddingTop: tokens.space.stateGap,
              paddingHorizontal: tokens.space.screenHorizontal,
              flexGrow: 1,
              paddingBottom: insets.bottom + tokens.space.feedEdge,
            }}
          >
            <EmptyOrdersArt />
            <Text
              className="font-figBold"
              style={{
                marginTop: tokens.space.stateGap,
                fontSize: tokens.type.emptyStateTitle.size,
                lineHeight: tokens.type.emptyStateTitle.lh,
                color: tokens.color.inkMax,
              }}
            >
              No orders yet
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
              {/* Was a slogan — "From groceries to everyday essentials—all in one place!" —
                  answering a question nobody asked, in the only shouting copy in the app. Every
                  other empty state says what the screen holds and what will fill it. */}
              Orders you place will appear here.
            </Text>
            <Pressable
              onPress={() => router.replace('/')}
              accessibilityRole="button"
              accessibilityLabel="Browse the store"
              className="bg-primary rounded-btn items-center justify-center px-7"
              style={{ height: tokens.size.cta, marginTop: tokens.space.feedEdge }}
            >
              <Text
                className="font-figBold text-onPrimary"
                style={{
                  fontSize: tokens.type.cta.size,
                  lineHeight: tokens.type.cta.lh,
                }}
              >
                {/* Names the task, not the brand — and the same words Wishlist uses for the
                    same destination. */}
                Browse the store
              </Text>
            </Pressable>
            <Text
              className="font-fig"
              style={{
                marginTop: tokens.space.feedEdge,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                color: tokens.color.inkMuted,
              }}
            >
              {APP_VERSION_LINE}
            </Text>
          </View>
        ) : (
          <View className="mx-4" style={{ paddingBottom: insets.bottom + 24 }}>
            {orders.slice(0, visibleOrders).map((order) => (
              <OrderCard key={order.id} order={order} onReorder={reorder} />
            ))}
            {/* Rendered only while orders are hidden — a control that leads nowhere is removed, not shown. */}
            {orders.length > visibleOrders ? (
              <Pressable
                onPress={() => {
                  hapticTap();
                  setVisibleOrders((shown) => shown + ORDERS_PAGE);
                }}
                accessibilityRole="button"
                accessibilityLabel="View more orders"
                className="items-center justify-center"
                style={{ height: tokens.size.control, marginTop: 12 }}
              >
                <Text
                  className="font-figBold text-accentInk"
                  style={{ fontSize: 13, letterSpacing: 1.4 }}
                >
                  VIEW MORE ORDERS
                </Text>
              </Pressable>
            ) : null}
            <Text
              className="font-fig text-center mt-6"
              style={{ fontSize: 14, color: tokens.color.inkMuted }}
            >
              {APP_VERSION_LINE}
            </Text>
          </View>
        )}
      </ScrollView>

      <Modal
        animationType="fade"
        transparent
        statusBarTranslucent
        // F-082 — see account-dialog: the nav bar goes solid black without this.
        navigationBarTranslucent
        visible={menuOpen}
        onRequestClose={() => setMenuOpen(false)}
      >
        <View style={{ flex: 1 }}>
          <Pressable
            accessible={false}
            importantForAccessibility="no"
            onPress={() => setMenuOpen(false)}
            style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 }}
          />
          <View
            accessibilityViewIsModal
            style={{
              position: 'absolute',
              top: insets.top + ACCOUNT_HEADER_HEIGHT - 4,
              right: 16,
              minWidth: 160,
              borderRadius: 16,
              overflow: 'hidden',
              backgroundColor: tokens.color.darkPopover,
              elevation: 12,
              shadowColor: tokens.color.darkPopover,
              shadowOpacity: 0.22,
              shadowRadius: 18,
              shadowOffset: { width: 0, height: 8 },
            }}
          >
            {ACCOUNT_POPOVER_ROWS.map((item, index) => (
              <View
                key={item.label}
                style={{
                  borderTopWidth: index === 0 ? 0 : 1,
                  borderTopColor: tokens.color.darkPopoverDivider,
                }}
              >
                <Pressable
                  accessibilityRole="menuitem"
                  accessibilityLabel={item.label}
                  android_ripple={tokens.ripple.onDark}
                  onPress={() => {
                    hapticTap();
                    setMenuOpen(false);
                    router.push(item.route);
                  }}
                  style={{
                    minHeight: ACCOUNT_POPOVER_ROW_LAYOUT.minHeight,
                    justifyContent: 'center',
                    paddingVertical: ACCOUNT_POPOVER_ROW_LAYOUT.paddingVertical,
                    paddingHorizontal: ACCOUNT_POPOVER_ROW_LAYOUT.paddingHorizontal,
                  }}
                >
                  <Text
                    style={{
                      color: tokens.color.surface,
                      fontFamily: 'GilroyRegular',
                      fontSize: 14,
                      lineHeight: 18,
                      includeFontPadding: false,
                    }}
                  >
                    {item.label}
                  </Text>
                </Pressable>
              </View>
            ))}
          </View>
        </View>
      </Modal>
    </View>
  );
}
