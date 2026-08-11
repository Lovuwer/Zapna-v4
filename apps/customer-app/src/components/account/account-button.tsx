import { Pressable, Text, type StyleProp, type ViewStyle } from 'react-native';

import { hapticTap } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

interface AccountButtonProps {
  label: string;
  accessibilityLabel?: string;
  accessibilityHint?: string;
  onPress: () => void;
  disabled?: boolean;
  variant?: 'primary' | 'secondary' | 'destructive';
  style?: StyleProp<ViewStyle>;
}

export function AccountButton({
  label,
  accessibilityLabel,
  accessibilityHint,
  onPress,
  disabled = false,
  variant = 'primary',
  style,
}: AccountButtonProps) {
  const primary = variant === 'primary';
  const destructive = variant === 'destructive';

  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={accessibilityLabel ?? label}
      accessibilityHint={accessibilityHint}
      accessibilityState={{ disabled }}
      disabled={disabled}
      onPress={() => {
        hapticTap();
        onPress();
      }}
      android_ripple={primary ? tokens.ripple.onDark : tokens.ripple.onLight}
      style={[
        {
          minHeight: tokens.size.control,
          alignItems: 'center',
          justifyContent: 'center',
          borderRadius: tokens.radius.btn,
          overflow: 'hidden',
          paddingHorizontal: tokens.space.feedEdge,
          backgroundColor: primary ? tokens.color.primary : tokens.color.surface,
          borderWidth: primary ? 0 : 1,
          borderColor: destructive ? tokens.color.alert : tokens.color.accentInk,
          opacity: disabled ? tokens.opacity.disabled : 1,
        },
        style,
      ]}
    >
      <Text
        style={{
          color: primary
            ? tokens.color.onPrimary
            : destructive
              ? tokens.color.alert
              : tokens.color.accentInk,
          fontFamily: 'GilroyBold',
          fontSize: 14,
          lineHeight: 18,
          includeFontPadding: false,
        }}
      >
        {label}
      </Text>
    </Pressable>
  );
}
