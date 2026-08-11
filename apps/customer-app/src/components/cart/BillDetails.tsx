import { memo, type Ref } from 'react';
import { Pressable, Text, View } from 'react-native';

import type { CartAction, CartBill, CartBillLine } from '../../api/cart-contract';
import { isSupportedCartAction } from '../../features/cart/cartPresentation';
import { tokens } from '../../theme/tokens';

interface BillDetailsProps {
  bill: CartBill;
  headingRef?: Ref<Text>;
  onAction?(action: CartAction): void;
}

const dashed = {
  borderBottomWidth: tokens.size.hairline,
  borderStyle: 'dashed' as const,
  borderColor: tokens.color.border,
};

/**
 * Ordered server receipt. Values are rendered byte-for-byte; this component has no numeric money
 * and therefore cannot sum, round, format, discount, or manufacture a fallback total.
 */
function BillLine({
  line,
  onAction,
}: {
  line: CartBillLine;
  onAction?(action: CartAction): void;
}) {
  const accessibilityLabel = [
    line.label,
    line.displayOriginalValue === undefined
      ? undefined
      : `original ${line.displayOriginalValue}`,
    line.displayValue,
    line.displayDescription,
  ]
    .filter(Boolean)
    .join(', ');

  const content = (
    <>
      <View className="flex-row items-center justify-between">
        <View
          style={
            line.displayDescription
              ? { ...dashed, alignSelf: 'flex-start' }
              : undefined
          }
        >
          <Text
            className="font-fig"
            style={{
              color:
                line.emphasisRole === 'muted'
                  ? tokens.color.ink2
                  : tokens.color.ink,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
            }}
          >
            {line.label}
          </Text>
        </View>
        <View className="flex-row items-baseline">
          {line.displayOriginalValue !== undefined && (
            <Text
              className="font-fig"
              style={{
                color: tokens.color.strike,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                marginRight: tokens.space.cartRowGap,
                textDecorationLine: 'line-through',
              }}
            >
              {line.displayOriginalValue}
            </Text>
          )}
          <Text
            className="font-figSemi"
            style={{
              color:
                line.emphasisRole === 'savings'
                  ? tokens.color.positive
                  : line.emphasisRole === 'muted'
                    ? tokens.color.ink2
                    : tokens.color.ink,
              fontSize: tokens.type.body2.size,
              lineHeight: tokens.type.body2.lh,
            }}
          >
            {line.displayValue}
          </Text>
        </View>
      </View>
      {line.displayDescription !== undefined && (
        <Text
          className="font-fig"
          style={{
            color: tokens.color.ink2,
            fontSize: tokens.type.caption.size,
            lineHeight: tokens.type.caption.lh,
            marginTop: tokens.space.cartTextGap,
          }}
        >
          {line.displayDescription}
        </Text>
      )}
    </>
  );

  return line.action && isSupportedCartAction(line.action) && onAction ? (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel}
      onPress={() => onAction(line.action!)}
      style={{ minHeight: tokens.size.control, justifyContent: 'center' }}
    >
      {content}
    </Pressable>
  ) : (
    <View
      accessible
      accessibilityLabel={accessibilityLabel}
      style={{ paddingVertical: tokens.space.cartRowGap }}
    >
      {content}
    </View>
  );
}

export const BillDetails = memo(function BillDetails({
  bill,
  headingRef,
  onAction,
}: BillDetailsProps) {
  return (
    <View>
      <Text
        ref={headingRef}
        accessibilityRole="header"
        className="font-figBold"
        style={{
          color: tokens.color.ink,
          fontSize: tokens.type.title.size,
          lineHeight: tokens.type.title.lh,
          marginBottom: tokens.space.cartStoreHeaderBottom,
        }}
      >
        Detailed bill
      </Text>

      {bill.lines.map((line) => (
        <BillLine key={line.lineId} line={line} onAction={onAction} />
      ))}

      <View
        style={{
          ...dashed,
          marginVertical: tokens.space.cartStoreHeaderBottom,
        }}
      />

      <View
        accessible
        accessibilityLabel={[
          'To pay',
          bill.displayOriginalTotal === undefined
            ? undefined
            : `original ${bill.displayOriginalTotal}`,
          bill.displayTotal,
        ]
          .filter(Boolean)
          .join(', ')}
        className="flex-row items-center justify-between"
      >
        <Text
          className="font-figBold"
          style={{
            color: tokens.color.ink,
            fontSize: tokens.type.body1.size,
            lineHeight: tokens.type.body1.lh,
          }}
        >
          To Pay
        </Text>
        <View className="flex-row items-baseline">
          {bill.displayOriginalTotal !== undefined && (
            <Text
              className="font-fig"
              style={{
                color: tokens.color.strike,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                marginRight: tokens.space.cartRowGap,
                textDecorationLine: 'line-through',
              }}
            >
              {bill.displayOriginalTotal}
            </Text>
          )}
          {bill.displayTotal !== undefined && (
            <Text
              className="font-figBold"
              style={{
                color: tokens.color.ink,
                fontSize: tokens.type.body1.size,
                lineHeight: tokens.type.body1.lh,
              }}
            >
              {bill.displayTotal}
            </Text>
          )}
        </View>
      </View>
    </View>
  );
});
