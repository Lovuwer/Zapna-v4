import type { ReactNode } from 'react';
import { View, type StyleProp, type ViewStyle } from 'react-native';
import { tokens } from '../../theme/tokens';

interface FloatingCardProps {
  children: ReactNode;
  style?: StyleProp<ViewStyle>;
}

/**
 * The map's bottom card — the only elevated surface in onboarding (every other floating
 * control is flat with a 1 dp hairline). `overflow: hidden` clips the grey strip to the
 * top radius.
 */
export function FloatingCard({ children, style }: FloatingCardProps) {
  return (
    <View
      style={[
        {
          backgroundColor: tokens.color.surface,
          borderRadius: tokens.radius.card,
          overflow: 'hidden',
          elevation: 9,
          shadowColor: '#101828',
          shadowOpacity: 0.1,
          shadowRadius: 16,
          shadowOffset: { width: 0, height: -2 },
        },
        style,
      ]}
    >
      {children}
    </View>
  );
}
