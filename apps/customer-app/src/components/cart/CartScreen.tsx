import {
  useCallback,
  useEffect,
  useRef,
  useState,
  type ReactNode,
  type RefObject,
} from 'react';
import {
  BackHandler,
  InteractionManager,
  Modal,
  Pressable,
  Text,
  View,
} from 'react-native';
import { FlashList, type ListRenderItem } from '@shopify/flash-list';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { CartAction } from '../../api/cart-contract';
import type {
  CartListItem,
  CartPresentation,
} from '../../features/cart/cartPresentation';
import { isSupportedCartAction } from '../../features/cart/cartPresentation';
import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { CartBillSheet, type CartBillSheetHandle } from './CartBillSheet';
import {
  CartBackIcon,
  CartMoreIcon,
  CartPlusIcon,
  CartTrashIcon,
} from './CartIcons';
import { CartItemRow } from './CartItemRow';
import { CartSkeleton } from './CartSkeleton';
import { EmptyCart } from './EmptyCart';

interface CartScreenProps {
  presentation: CartPresentation;
  addressTitle?: string;
  addressLine?: string;
  onBack(): void;
  onShop(): void;
  onAddress(): void;
  onRetry(): void;
  onClear(): void;
  onCheckout(): void;
  onDecrement(productId: string, variantId: string, lineId: string): void;
  onIncrement(productId: string, variantId: string, lineId: string): void;
  onRemove(productId: string, variantId: string, lineId: string): void;
  onRetainedAction(action: CartAction): void;
}

function IconButton({
  label,
  onPress,
  children,
}: {
  label: string;
  onPress(): void;
  children: ReactNode;
}) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={label}
      android_ripple={tokens.ripple.iconOnLight}
      onPress={onPress}
      style={{
        width: tokens.size.cartStepperTarget,
        height: tokens.size.cartStepperTarget,
        alignItems: 'center',
        justifyContent: 'center',
        borderRadius: tokens.radius.pill,
      }}
    >
      {children}
    </Pressable>
  );
}

function CartHeader({
  addressTitle,
  addressLine,
  onBack,
  onAddress,
  onMenu,
  showMenu,
}: {
  addressTitle?: string;
  addressLine?: string;
  onBack(): void;
  onAddress(): void;
  onMenu(): void;
  showMenu: boolean;
}) {
  const insets = useSafeAreaInsets();
  return (
    <View
      style={{
        paddingTop: insets.top,
        backgroundColor: tokens.color.surface,
        borderBottomWidth: tokens.size.hairline,
        borderBottomColor: tokens.color.divider,
      }}
    >
      <Text
        accessibilityRole="header"
        accessibilityLabel="Zapna Cart"
        style={{
          position: 'absolute',
          width: tokens.size.hairline,
          height: tokens.size.hairline,
          opacity: tokens.opacity.hidden,
        }}
      >
        Zapna Cart
      </Text>
      <View
        style={{
          height: tokens.size.cartHeader,
          paddingHorizontal: tokens.space.cartRowGap,
          flexDirection: 'row',
          alignItems: 'center',
        }}
      >
        <IconButton label="Go back" onPress={onBack}>
          <CartBackIcon color={tokens.color.ink} size={tokens.size.iconLg} />
        </IconButton>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={
            addressLine === undefined
              ? 'Choose delivery address'
              : `${addressTitle ?? 'Delivery address'}. ${addressLine}. Change address`
          }
          onPress={onAddress}
          style={{
            flex: 1,
            minWidth: 0,
            minHeight: tokens.size.control,
            justifyContent: 'center',
          }}
        >
          <Text
            className="font-figBold"
            numberOfLines={1}
            style={{
              color: tokens.color.ink,
              fontSize: tokens.type.body1.size,
              lineHeight: tokens.type.body1.lh,
            }}
          >
            {addressTitle ?? 'Choose delivery address'}
          </Text>
          <Text
            className="font-fig"
            numberOfLines={1}
            style={{
              color: addressLine ? tokens.color.ink2 : tokens.color.accentInk,
              fontSize: tokens.type.caption.size,
              lineHeight: tokens.type.caption.lh,
            }}
          >
            {addressLine ?? 'Select an address to continue'}
          </Text>
        </Pressable>
        {showMenu ? (
          <IconButton label="Open cart options" onPress={onMenu}>
            <CartMoreIcon color={tokens.color.ink} size={tokens.size.iconLg} />
          </IconButton>
        ) : (
          <View style={{ width: tokens.size.cartStepperTarget }} />
        )}
      </View>
    </View>
  );
}

function CartErrorState({
  message,
  retryable,
  onRetry,
  onAddress,
}: {
  message: string;
  retryable: boolean;
  onRetry(): void;
  onAddress(): void;
}) {
  return (
    <View
      accessibilityRole="alert"
      style={{
        flex: 1,
        alignItems: 'center',
        justifyContent: 'center',
        paddingHorizontal: tokens.space.screenHorizontal,
        gap: tokens.space.cartStoreHeaderBottom,
      }}
    >
      <Text
        accessibilityRole="header"
        className="font-figBold"
        style={{
          color: tokens.color.ink,
          fontSize: tokens.type.title.size,
          lineHeight: tokens.type.title.lh,
          textAlign: 'center',
        }}
      >
        Cart needs your attention
      </Text>
      <Text
        className="font-fig"
        style={{
          color: tokens.color.ink2,
          fontSize: tokens.type.body2.size,
          lineHeight: tokens.type.body2.lh,
          textAlign: 'center',
        }}
      >
        {message}
      </Text>
      <Pressable
        accessibilityRole="button"
        onPress={retryable ? onRetry : onAddress}
        android_ripple={tokens.ripple.onLight}
        style={{
          minHeight: tokens.size.cartFooterCtaHeight,
          paddingHorizontal: tokens.space.cartSectionGap,
          borderRadius: tokens.radius.btn,
          backgroundColor: tokens.color.primary,
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        <Text
          className="font-figBold"
          style={{
            color: tokens.color.onPrimary,
            fontSize: tokens.type.body1.size,
            lineHeight: tokens.type.body1.lh,
          }}
        >
          {retryable ? 'Try again' : 'Choose address'}
        </Text>
      </Pressable>
    </View>
  );
}

function RefreshFailure({ onRetry }: { onRetry(): void }) {
  return (
    <View
      accessibilityRole="alert"
      accessibilityLiveRegion="assertive"
      style={{
        marginBottom: tokens.space.cartSectionGap,
        padding: tokens.space.cartStoreHeaderBottom,
        borderRadius: tokens.radius.card,
        backgroundColor: tokens.color.alertSub,
        flexDirection: 'row',
        alignItems: 'center',
        gap: tokens.space.cartRowGap,
      }}
    >
      <Text
        className="font-figSemi"
        style={{
          flex: 1,
          color: tokens.color.alert,
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
        }}
      >
        We could not update this cart. Your last confirmed items are still shown.
      </Text>
      <Pressable
        accessibilityRole="button"
        onPress={onRetry}
        style={{
          minHeight: tokens.size.control,
          justifyContent: 'center',
          paddingHorizontal: tokens.space.cartRowGap,
        }}
      >
        <Text
          className="font-figBold"
          style={{
            color: tokens.color.alert,
            fontSize: tokens.type.body3.size,
            lineHeight: tokens.type.body3.lh,
          }}
        >
          Retry
        </Text>
      </Pressable>
    </View>
  );
}

function CartRetainedModule({
  item,
  onAction,
}: {
  item: Extract<CartListItem, { type: 'module' }>;
  onAction(action: CartAction): void;
}) {
  const action = item.module.action;
  return (
    <View
      style={{
        marginTop: tokens.space.cartSectionGap,
        padding: tokens.space.cartEdge,
        backgroundColor: tokens.color.surface,
        borderRadius: tokens.radius.card,
        gap: tokens.space.cartTextGap,
      }}
    >
      {item.module.displayTitle !== undefined && (
        <Text
          className="font-figSemi"
          style={{
            color: tokens.color.ink,
            fontSize: tokens.type.body1.size,
            lineHeight: tokens.type.body1.lh,
          }}
        >
          {item.module.displayTitle}
        </Text>
      )}
      {item.module.displayBody !== undefined && (
        <Text
          className="font-fig"
          style={{
            color: tokens.color.ink2,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
          }}
        >
          {item.module.displayBody}
        </Text>
      )}
      {action !== undefined && isSupportedCartAction(action) && (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={item.module.displayTitle ?? 'Open cart option'}
          onPress={() => onAction(action)}
          style={{
            alignSelf: 'flex-start',
            minHeight: tokens.size.control,
            justifyContent: 'center',
          }}
        >
          <Text
            className="font-figBold"
            style={{
              color: tokens.color.accentInk,
              fontSize: tokens.type.body3.size,
              lineHeight: tokens.type.body3.lh,
            }}
          >
            View details
          </Text>
        </Pressable>
      )}
    </View>
  );
}

function CartFooter({
  presentation,
  billButtonRef,
  onBill,
  onCheckout,
}: {
  presentation: Extract<CartPresentation, { phase: 'content' }>;
  billButtonRef: RefObject<View | null>;
  onBill(): void;
  onCheckout(): void;
}) {
  const insets = useSafeAreaInsets();
  return (
    <View
      style={{
        backgroundColor: tokens.color.surface,
        borderTopWidth: tokens.size.hairline,
        borderTopColor: tokens.color.border,
        paddingBottom: insets.bottom,
      }}
    >
      <View
        style={{
          minHeight: tokens.size.cartFooterSummary,
          paddingHorizontal: tokens.space.cartEdge,
          paddingVertical: tokens.space.cartRowGap,
          backgroundColor: tokens.color.freeDeliveryEdge,
          flexDirection: 'row',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: tokens.space.cartRowGap,
        }}
      >
        <View
          accessible
          accessibilityLiveRegion="polite"
          accessibilityLabel={
            presentation.displayTotal === undefined
              ? 'Total unavailable while cart updates'
              : `To pay ${presentation.displayTotal}`
          }
          style={{ flex: 1 }}
        >
          <View style={{ flexDirection: 'row', alignItems: 'baseline' }}>
            <Text
              className="font-figBold"
              style={{
                color: presentation.displayTotal
                  ? tokens.color.ink
                  : tokens.color.ink2,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
              }}
            >
              {presentation.displayTotal === undefined
                ? 'Updating total'
                : `To Pay: ${presentation.displayTotal}`}
            </Text>
            {presentation.displayOriginalTotal !== undefined && (
              <Text
                className="font-fig"
                style={{
                  color: tokens.color.strike,
                  fontSize: tokens.type.caption.size,
                  lineHeight: tokens.type.caption.lh,
                  marginLeft: tokens.space.cartRowGap,
                  textDecorationLine: 'line-through',
                }}
              >
                {presentation.displayOriginalTotal}
              </Text>
            )}
          </View>
          {presentation.footerStatus !== undefined && (
            <Text
              className="font-fig"
              numberOfLines={1}
              style={{
                color: tokens.color.ink2,
                fontSize: tokens.type.caption.size,
                lineHeight: tokens.type.caption.lh,
              }}
            >
              {presentation.footerStatus}
            </Text>
          )}
        </View>
        {presentation.bill !== undefined && (
          <Pressable
            ref={billButtonRef}
            accessibilityRole="button"
            accessibilityLabel="View detailed bill"
            onPress={onBill}
            style={{
              minHeight: tokens.size.control,
              justifyContent: 'center',
            }}
          >
            <Text
              className="font-figBold"
              style={{
                color: tokens.color.accentInk,
                fontSize: tokens.type.body3.size,
                lineHeight: tokens.type.body3.lh,
              }}
            >
              View Detailed Bill
            </Text>
          </Pressable>
        )}
      </View>

      <View
        style={{
          paddingHorizontal: tokens.space.cartEdge,
          paddingTop: tokens.space.cartFooterGap,
          paddingBottom: tokens.space.cartFooterGap,
        }}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={
            presentation.canCheckout
              ? 'Proceed to payment methods'
              : 'Proceed to payment methods unavailable'
          }
          accessibilityState={{ disabled: !presentation.canCheckout }}
          disabled={!presentation.canCheckout}
          testID="golden-proceed-to-checkout"
          android_ripple={tokens.ripple.onLight}
          onPress={() => {
            hapticTap();
            onCheckout();
          }}
          style={{
            minHeight: tokens.size.cartFooterCtaHeight,
            borderRadius: tokens.radius.btn,
            alignItems: 'center',
            justifyContent: 'center',
            backgroundColor: tokens.color.primary,
            opacity: presentation.canCheckout ? 1 : tokens.opacity.disabled,
          }}
        >
          <Text
            className="font-figBold"
            style={{
              color: tokens.color.onPrimary,
              fontSize: tokens.type.cta.size,
              lineHeight: tokens.type.cta.lh,
            }}
          >
            Proceed to Pay
          </Text>
        </Pressable>
      </View>
    </View>
  );
}

export function CartScreen({
  presentation,
  addressTitle,
  addressLine,
  onBack,
  onShop,
  onAddress,
  onRetry,
  onClear,
  onCheckout,
  onDecrement,
  onIncrement,
  onRemove,
  onRetainedAction,
}: CartScreenProps) {
  const insets = useSafeAreaInsets();
  const [menuOpen, setMenuOpen] = useState(false);
  const [billOpen, setBillOpen] = useState(false);
  const billSheetRef = useRef<CartBillSheetHandle>(null);
  const billButtonRef = useRef<View>(null);

  useEffect(() => {
    const subscription = BackHandler.addEventListener('hardwareBackPress', () => {
      if (billOpen) {
        billSheetRef.current?.dismiss();
        return true;
      }
      if (menuOpen) {
        setMenuOpen(false);
        return true;
      }
      return false;
    });
    return () => subscription.remove();
  }, [billOpen, menuOpen]);

  const renderItem = useCallback<ListRenderItem<CartListItem>>(
    ({ item }) => {
      switch (item.type) {
        case 'shipment-header':
          return (
            <View
              style={{
                marginTop: item.topSpacing ? tokens.space.cartSectionGap : 0,
                paddingTop: tokens.space.cartEdge,
                paddingHorizontal: tokens.space.cartEdge,
                paddingBottom: tokens.space.cartStoreHeaderBottom,
                backgroundColor: tokens.color.surface,
                borderTopLeftRadius: tokens.radius.card,
                borderTopRightRadius: tokens.radius.card,
                borderBottomWidth: tokens.size.hairline,
                borderBottomColor: tokens.color.divider,
                opacity:
                  item.serviceability === 'serviceable'
                    ? 1
                    : tokens.opacity.cartUnserviceable,
              }}
            >
              <View
                style={{
                  flexDirection: 'row',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: tokens.space.cartRowGap,
                }}
              >
                {item.title !== undefined && (
                  <Text
                    accessibilityRole="header"
                    className="font-figBold"
                    style={{
                      flex: 1,
                      color: tokens.color.ink,
                      fontSize: tokens.type.body1.size,
                      lineHeight: tokens.type.body1.lh,
                    }}
                  >
                    {item.title}
                  </Text>
                )}
                {(item.etaText !== undefined ||
                  item.itemCountText !== undefined) && (
                  <View style={{ alignItems: 'flex-end' }}>
                    {item.etaText !== undefined && (
                      <Text
                        className="font-fig"
                        style={{
                          color: tokens.color.ink2,
                          fontSize: tokens.type.body2.size,
                          lineHeight: tokens.type.body2.lh,
                        }}
                      >
                        {item.etaText}
                      </Text>
                    )}
                    {item.itemCountText !== undefined && (
                      <Text
                        className="font-fig"
                        style={{
                          color: tokens.color.ink2,
                          fontSize: tokens.type.caption.size,
                          lineHeight: tokens.type.caption.lh,
                        }}
                      >
                        {item.itemCountText}
                      </Text>
                    )}
                  </View>
                )}
              </View>
              {item.serviceability !== 'serviceable' &&
                item.serviceabilityDisplay !== undefined && (
                <Text
                  accessibilityLiveRegion="assertive"
                  className="font-figSemi"
                  style={{
                    marginTop: tokens.space.cartRowGap,
                    color: tokens.color.alert,
                    fontSize: tokens.type.body3.size,
                    lineHeight: tokens.type.body3.lh,
                  }}
                >
                  {item.serviceabilityDisplay}
                </Text>
              )}
            </View>
          );
        case 'line':
          return (
            <View
              style={{
                paddingHorizontal: tokens.space.cartEdge,
                paddingVertical: tokens.space.cartStoreHeaderBottom,
                backgroundColor: tokens.color.surface,
                borderBottomWidth: tokens.size.hairline,
                borderBottomColor: tokens.color.divider,
              }}
            >
              <CartItemRow
                line={item.line}
                onDecrement={onDecrement}
                onIncrement={onIncrement}
                onRemove={onRemove}
              />
            </View>
          );
        case 'shipment-footer':
          return (
            <View
              style={{
                minHeight: tokens.space.cartEdge,
                paddingHorizontal: tokens.space.cartEdge,
                paddingBottom: item.showShoppingExit
                  ? tokens.space.cartStoreHeaderBottom
                  : tokens.space.cartRowGap,
                backgroundColor: tokens.color.surface,
                borderBottomLeftRadius: tokens.radius.card,
                borderBottomRightRadius: tokens.radius.card,
              }}
            >
              {item.showShoppingExit && (
                <Pressable
                  accessibilityRole="button"
                  accessibilityLabel="Add more items"
                  onPress={onShop}
                  style={{
                    alignSelf: 'flex-start',
                    minHeight: tokens.size.control,
                    paddingHorizontal: tokens.space.cartStoreHeaderBottom,
                    borderWidth: tokens.size.hairline,
                    borderColor: tokens.color.border,
                    borderRadius: tokens.radius.btn,
                    flexDirection: 'row',
                    alignItems: 'center',
                    gap: tokens.space.cartTextGap,
                  }}
                >
                  <CartPlusIcon
                    color={tokens.color.ink}
                    size={tokens.size.iconMd}
                  />
                  <Text
                    className="font-figSemi"
                    style={{
                      color: tokens.color.ink,
                      fontSize: tokens.type.body2.size,
                      lineHeight: tokens.type.body2.lh,
                    }}
                  >
                    Add more items
                  </Text>
                </Pressable>
              )}
            </View>
          );
        case 'module':
          return <CartRetainedModule item={item} onAction={onRetainedAction} />;
      }
    },
    [onDecrement, onIncrement, onRemove, onRetainedAction, onShop]
  );

  const requestClear = () => {
    setMenuOpen(false);
    InteractionManager.runAfterInteractions(onClear);
  };

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.grouped }}>
      <CartHeader
        addressTitle={addressTitle}
        addressLine={addressLine}
        onBack={onBack}
        onAddress={onAddress}
        onMenu={() => setMenuOpen(true)}
        showMenu={
          presentation.phase === 'content' && presentation.canClear
        }
      />

      {presentation.phase === 'empty' && <EmptyCart onShop={onShop} />}
      {presentation.phase === 'loading' && <CartSkeleton />}
      {presentation.phase === 'error' && (
        <CartErrorState
          message={presentation.message}
          retryable={presentation.retryable}
          onRetry={onRetry}
          onAddress={onAddress}
        />
      )}
      {presentation.phase === 'content' && (
        <>
          <FlashList
            style={{ flex: 1 }}
            data={presentation.listItems}
            keyExtractor={(item) => item.key}
            getItemType={(item) => item.type}
            renderItem={renderItem}
            showsVerticalScrollIndicator={false}
            contentInsetAdjustmentBehavior="never"
            contentContainerStyle={{
              paddingHorizontal: tokens.space.cartEdge,
              paddingTop: tokens.space.cartSectionGap,
              paddingBottom: tokens.space.cartSectionGap,
            }}
            ListHeaderComponent={
              presentation.refreshFailed ? (
                <RefreshFailure onRetry={onRetry} />
              ) : presentation.refreshing ? (
                <Text
                  accessibilityRole="progressbar"
                  accessibilityLabel="Updating your cart"
                  className="font-figSemi"
                  style={{
                    marginBottom: tokens.space.cartSectionGap,
                    color: tokens.color.accentInk,
                    fontSize: tokens.type.body3.size,
                    lineHeight: tokens.type.body3.lh,
                  }}
                >
                  Updating your cart…
                </Text>
              ) : null
            }
          />
          <CartFooter
            presentation={presentation}
            billButtonRef={billButtonRef}
            onBill={() => billSheetRef.current?.present()}
            onCheckout={onCheckout}
          />
          {presentation.bill !== undefined && (
            <CartBillSheet
              ref={billSheetRef}
              bill={presentation.bill}
              returnFocusRef={billButtonRef}
              onOpenChange={setBillOpen}
              onAction={onRetainedAction}
            />
          )}
        </>
      )}

      <Modal
        visible={menuOpen}
        transparent
        statusBarTranslucent
        navigationBarTranslucent
        animationType="fade"
        onRequestClose={() => setMenuOpen(false)}
      >
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Close cart options"
          onPress={() => setMenuOpen(false)}
          style={{
            flex: 1,
            backgroundColor: tokens.color.cartScrim,
          }}
        >
          <View
            accessibilityViewIsModal
            style={{
              position: 'absolute',
              top: insets.top + tokens.size.cartHeader,
              right: tokens.space.cartEdge,
              minWidth: tokens.size.cartStepperSemanticWidth * 1.5,
              paddingVertical: tokens.space.cartTextGap,
              backgroundColor: tokens.color.surface,
              borderRadius: tokens.radius.card,
              borderWidth: tokens.size.hairline,
              borderColor: tokens.color.border,
            }}
          >
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Clear cart"
              onPress={requestClear}
              style={{
                minHeight: tokens.size.cartMenuRow,
                paddingHorizontal: tokens.space.cartStoreHeaderBottom,
                flexDirection: 'row',
                alignItems: 'center',
                gap: tokens.space.cartRowGap,
              }}
            >
              <CartTrashIcon
                color={tokens.color.alert}
                size={tokens.size.iconMd}
              />
              <Text
                className="font-figSemi"
                style={{
                  color: tokens.color.ink,
                  fontSize: tokens.type.body2.size,
                  lineHeight: tokens.type.body2.lh,
                }}
              >
                Clear Cart
              </Text>
            </Pressable>
          </View>
        </Pressable>
      </Modal>
    </View>
  );
}
