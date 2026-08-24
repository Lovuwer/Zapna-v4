import { Pressable, Text, View } from 'react-native';
import { hapticTap } from '../../lib/haptics';
import { EmptyCartArt } from '../illustrations';
import { tokens } from '../../theme/tokens';

interface EmptyCartProps {
  onShop(): void;
}

/** Empty Cart is app-owned artwork and copy; no payable footer or fabricated zero is shown. */
export function EmptyCart({ onShop }: EmptyCartProps) {
  return (
    <View className="flex-1 items-center justify-center px-8">
      <EmptyCartArt />

      <Text
        accessibilityRole="header"
        className="font-figBold text-ink mt-6"
        style={{
          fontSize: tokens.type.emptyStateTitle.size,
          lineHeight: tokens.type.emptyStateTitle.lh,
        }}
      >
        Your cart is getting lonely
      </Text>
      <Text
        className="font-fig text-ink2 mt-2"
        style={{
          fontSize: tokens.type.body2.size,
          lineHeight: tokens.type.body2.lh,
          textAlign: 'center',
        }}
      >
        Add something you love and it will wait here.
      </Text>

      <Pressable
        accessibilityRole="button"
        onPress={() => {
          hapticTap();
          onShop();
        }}
        className="rounded-btn items-center justify-center mt-7 px-10"
        style={{
          minHeight: tokens.size.cartFooterCtaHeight,
          backgroundColor: tokens.color.tileSelected,
        }}
      >
        <Text
          className="font-figBold text-accentInk"
          style={{
            fontSize: tokens.type.body1.size,
            lineHeight: tokens.type.body1.lh,
          }}
        >
          Start Shopping
        </Text>
      </Pressable>
    </View>
  );
}
