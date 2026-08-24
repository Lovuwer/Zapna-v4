import type { ReactNode } from 'react';
import { useRouter } from 'expo-router';
import { Pressable, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { tokens } from '../../theme/tokens';
import { AccountBackIcon } from './account-icons';

interface AccountHeaderProps {
  title: string;
  onBack?: () => void;
  rightAction?: ReactNode;
}

export const ACCOUNT_HEADER_HEIGHT = 56;

export function AccountHeader({ title, onBack, rightAction }: AccountHeaderProps) {
  const router = useRouter();
  const insets = useSafeAreaInsets();

  return (
    <View
      style={{
        height: insets.top + ACCOUNT_HEADER_HEIGHT,
        paddingTop: insets.top,
        backgroundColor: tokens.color.surface,
        borderBottomWidth: 1,
        borderBottomColor: 'rgba(2, 6, 12, 0.15)',
      }}
    >
      <View style={{ flex: 1, flexDirection: 'row', alignItems: 'center', paddingHorizontal: 16 }}>
        <Pressable
          accessibilityRole="button"
          accessibilityLabel="Back"
          hitSlop={tokens.hitSlop.icon20}
          onPress={onBack ?? router.back}
          style={{ width: 40, height: 40, justifyContent: 'center' }}
        >
          <AccountBackIcon color={tokens.color.inkMax} />
        </Pressable>
        <Text
          numberOfLines={1}
          style={{
            flex: 1,
            color: tokens.color.inkMax,
            fontFamily: 'GilroyBold',
            fontSize: 18,
            lineHeight: 22,
            letterSpacing: -0.3,
            includeFontPadding: false,
          }}
        >
          {title}
        </Text>
        {rightAction}
      </View>
    </View>
  );
}
