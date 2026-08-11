import { memo } from 'react';
import { Pressable, Text, useWindowDimensions, View } from 'react-native';
import Animated, { FadeIn, useReducedMotion } from 'react-native-reanimated';

import type { CartLinePresentation } from '../../features/cart/cartPresentation';
import { hapticTick } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';
import { ProductArtwork } from '../product/ProductArtwork';
import { CartMinusIcon, CartPlusIcon, CartTrashIcon } from './CartIcons';

interface CartItemRowProps {
  line: CartLinePresentation;
  onDecrement(productId: string, variantId: string, lineId: string): void;
  onIncrement(productId: string, variantId: string, lineId: string): void;
  onRemove(productId: string, variantId: string, lineId: string): void;
}

function Stepper({
  line,
  onDecrement,
  onIncrement,
}: Pick<CartItemRowProps, 'line' | 'onDecrement' | 'onIncrement'>) {
  const reduceMotion = useReducedMotion();
  const minusColor = line.canDecrement ? tokens.color.accentInk : tokens.color.disabled;
  const plusColor = line.canIncrement ? tokens.color.accentInk : tokens.color.disabled;

  return (
    <View
      style={{
        width: tokens.size.cartStepperSemanticWidth,
        height: tokens.size.cartStepperTarget,
        alignItems: 'center',
        justifyContent: 'center',
      }}
    >
      <View
        pointerEvents="none"
        style={{
          position: 'absolute',
          width: tokens.size.cartStepperWidth,
          height: tokens.size.cartStepperHeight,
          borderWidth: tokens.size.hairline,
          borderColor: tokens.color.border,
          borderRadius: tokens.radius.btn,
          backgroundColor: tokens.color.surface,
        }}
      />
      <View style={{ flexDirection: 'row', alignItems: 'center' }}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Decrease ${line.displayName} quantity`}
          accessibilityState={{ disabled: !line.canDecrement }}
          disabled={!line.canDecrement}
          android_ripple={tokens.ripple.iconOnLight}
          onPress={() => {
            hapticTick();
            onDecrement(line.productId, line.variantId, line.lineId);
          }}
          style={{
            width: tokens.size.cartStepperTarget,
            height: tokens.size.cartStepperTarget,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <CartMinusIcon color={minusColor} size={tokens.size.iconMd} />
        </Pressable>
        <View
          accessible
          accessibilityLiveRegion="polite"
          accessibilityLabel={`${line.displayName}, quantity ${line.displayedQuantity}${
            line.pending ? ', updating' : ''
          }`}
          style={{
            width:
              tokens.size.cartStepperSemanticWidth -
              tokens.size.cartStepperTarget * 2,
            alignItems: 'center',
          }}
        >
          <Animated.Text
            entering={
              reduceMotion
                ? undefined
                : FadeIn.duration(tokens.motion.cartStepperReveal)
            }
            className="font-figBold"
            style={{
              color: line.pending ? tokens.color.ink2 : tokens.color.accentInk,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
              fontVariant: ['tabular-nums'],
            }}
          >
            {line.displayedQuantity}
          </Animated.Text>
        </View>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`Increase ${line.displayName} quantity`}
          accessibilityState={{ disabled: !line.canIncrement }}
          disabled={!line.canIncrement}
          android_ripple={tokens.ripple.iconOnLight}
          onPress={() => {
            hapticTick();
            onIncrement(line.productId, line.variantId, line.lineId);
          }}
          style={{
            width: tokens.size.cartStepperTarget,
            height: tokens.size.cartStepperTarget,
            alignItems: 'center',
            justifyContent: 'center',
          }}
        >
          <CartPlusIcon color={plusColor} size={tokens.size.iconMd} />
        </Pressable>
      </View>
    </View>
  );
}

function RemoveButton({
  line,
  onRemove,
}: Pick<CartItemRowProps, 'line' | 'onRemove'>) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`Remove ${line.displayName} from cart`}
      onPress={() => {
        hapticTick();
        onRemove(line.productId, line.variantId, line.lineId);
      }}
      android_ripple={tokens.ripple.onLight}
      style={{
        minWidth: tokens.size.cartStepperSemanticWidth,
        minHeight: tokens.size.cartStepperTarget,
        paddingHorizontal: tokens.space.cartRowGap,
        borderWidth: tokens.size.hairline,
        borderColor: tokens.color.border,
        borderRadius: tokens.radius.btn,
        flexDirection: 'row',
        alignItems: 'center',
        justifyContent: 'center',
        gap: tokens.space.cartTextGap,
      }}
    >
      <CartTrashIcon
        color={tokens.color.accentInk}
        size={tokens.size.iconMd}
      />
      <Text
        className="font-figBold"
        style={{
          color: tokens.color.accentInk,
          fontSize: tokens.type.caption.size,
          lineHeight: tokens.type.caption.lh,
        }}
      >
        Remove
      </Text>
    </Pressable>
  );
}

/**
 * One reconciled server line. Quantities may show pending intent, but every money string remains
 * byte-for-byte server-authored and never changes until a complete replacement snapshot arrives.
 */
function CartItemRowView({
  line,
  onDecrement,
  onIncrement,
  onRemove,
}: CartItemRowProps) {
  const { width } = useWindowDimensions();
  const compact = width < 360;

  const productCopy = (
    <View style={{ flex: 1, minWidth: 0, gap: tokens.space.cartTextGap }}>
      <Text
        className="font-figSemi"
        numberOfLines={2}
        style={{
          color: line.disabled ? tokens.color.ink2 : tokens.color.ink,
          fontSize: tokens.type.body3.size,
          lineHeight: tokens.type.body3.lh,
        }}
      >
        {line.displayName}
      </Text>
      {line.displayVariant !== undefined && (
        <Text
          className="font-fig"
          numberOfLines={1}
          style={{
            color: tokens.color.ink2,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
          }}
        >
          {line.displayVariant}
        </Text>
      )}
      {(line.availabilityDisplay ?? line.quantityConstraintDisplay) !== undefined && (
        <Text
          accessibilityLiveRegion="polite"
          className="font-figSemi"
          style={{
            color: line.disabled ? tokens.color.alert : tokens.color.ink2,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
          }}
        >
          {line.availabilityDisplay ?? line.quantityConstraintDisplay}
        </Text>
      )}
      {line.pending && (
        <Text
          accessibilityLiveRegion="polite"
          className="font-figSemi"
          style={{
            color: tokens.color.accentInk,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
          }}
        >
          Updating
        </Text>
      )}
    </View>
  );

  const price = (
    <View
      accessible
      accessibilityLabel={[
        line.displayPrice,
        line.displayOriginalPrice === undefined
          ? undefined
          : `original price ${line.displayOriginalPrice}`,
      ]
        .filter(Boolean)
        .join(', ')}
      style={{ alignItems: 'flex-end', minWidth: tokens.size.cartItemImage }}
    >
      {line.displayPrice !== undefined && (
        <Text
          className="font-figBold"
          style={{
            color: line.disabled ? tokens.color.ink2 : tokens.color.ink,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
          }}
        >
          {line.displayPrice}
        </Text>
      )}
      {line.displayOriginalPrice !== undefined && (
        <Text
          className="font-fig"
          style={{
            color: tokens.color.strike,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
            textDecorationLine: 'line-through',
          }}
        >
          {line.displayOriginalPrice}
        </Text>
      )}
    </View>
  );

  const productIdentity = (
    <View
      accessible
      accessibilityLabel={[
        line.displayName,
        line.displayVariant,
        line.displayPrice,
        line.disabled ? line.availabilityDisplay : undefined,
      ]
        .filter(Boolean)
        .join(', ')}
      style={{
        flex: 1,
        minWidth: 0,
        flexDirection: 'row',
        alignItems: 'flex-start',
        gap: tokens.space.cartRowGap,
      }}
    >
      <View
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
      >
        <ProductArtwork
          name={line.displayName}
          size={tokens.size.cartItemImage}
          borderRadius={tokens.radius.cartItemImage}
        />
      </View>
      {productCopy}
    </View>
  );

  const quantityControl =
    line.canRemove && !line.canDecrement ? (
      <RemoveButton line={line} onRemove={onRemove} />
    ) : (
      <Stepper
        line={line}
        onDecrement={onDecrement}
        onIncrement={onIncrement}
      />
    );

  return (
    <View
      style={{
        opacity: line.disabled ? tokens.opacity.cartUnserviceable : 1,
        gap: tokens.space.cartRowGap,
      }}
    >
      <View
        style={{
          flexDirection: 'row',
          alignItems: 'flex-start',
          gap: tokens.space.cartRowGap,
        }}
      >
        {productIdentity}
        {!compact && (
          <>
            {quantityControl}
            {price}
          </>
        )}
      </View>

      {compact && (
        <View
          style={{
            flexDirection: 'row',
            alignItems: 'center',
            justifyContent: 'flex-end',
            gap: tokens.space.cartRowGap,
          }}
        >
          {quantityControl}
          {price}
        </View>
      )}
    </View>
  );
}

function sameLine(
  previous: CartLinePresentation,
  next: CartLinePresentation
): boolean {
  return (
    previous.lineId === next.lineId &&
    previous.productId === next.productId &&
    previous.variantId === next.variantId &&
    previous.displayName === next.displayName &&
    previous.displayVariant === next.displayVariant &&
    previous.imageRef === next.imageRef &&
    previous.displayPrice === next.displayPrice &&
    previous.displayOriginalPrice === next.displayOriginalPrice &&
    previous.availabilityDisplay === next.availabilityDisplay &&
    previous.quantityConstraintDisplay === next.quantityConstraintDisplay &&
    previous.reconciledQuantity === next.reconciledQuantity &&
    previous.displayedQuantity === next.displayedQuantity &&
    previous.pending === next.pending &&
    previous.canIncrement === next.canIncrement &&
    previous.canDecrement === next.canDecrement &&
    previous.canRemove === next.canRemove &&
    previous.disabled === next.disabled
  );
}

/** FlashList may rebuild its mixed presentation array; unchanged rows still skip React work. */
export const CartItemRow = memo(
  CartItemRowView,
  (previous, next) =>
    previous.onDecrement === next.onDecrement &&
    previous.onIncrement === next.onIncrement &&
    previous.onRemove === next.onRemove &&
    sameLine(previous.line, next.line)
);
