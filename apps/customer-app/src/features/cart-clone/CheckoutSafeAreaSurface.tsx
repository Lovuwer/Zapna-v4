import type { ReactNode } from 'react';
import { View } from 'react-native';
import { StatusBar } from 'expo-status-bar';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { tokens } from '../../theme/tokens';

interface CheckoutSafeAreaSurfaceProps {
  children: ReactNode;
  contentBackgroundColor: string;
  testID: string;
}

/**
 * Owns the native system-bar inset for captured checkout documents.
 *
 * Android edge-to-edge is enabled for the app, so a StatusBar declaration does not move content.
 * The captured WebViews also cannot know the current device cutout. Keep their fixed inset at zero
 * and reserve the real native inset here instead.
 */
export function CheckoutSafeAreaSurface({
  children,
  contentBackgroundColor,
  testID,
}: CheckoutSafeAreaSurfaceProps) {
  const insets = useSafeAreaInsets();

  return (
    <View
      style={{ flex: 1, backgroundColor: tokens.color.surface }}
      testID={testID}
    >
      <StatusBar style="dark" />
      <View
        pointerEvents="none"
        style={{
          height: insets.top,
          backgroundColor: tokens.color.surface,
        }}
        testID={`${testID}-top-inset`}
      />
      <View
        style={{ flex: 1, backgroundColor: contentBackgroundColor }}
      >
        {children}
      </View>
    </View>
  );
}
