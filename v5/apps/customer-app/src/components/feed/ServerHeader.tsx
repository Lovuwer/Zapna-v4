import { useRouter } from 'expo-router';
import { Pressable, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import type { HeaderValue } from '../../api/envelope';
import { semanticFonts, tokens } from '../../theme/tokens';
import { AccountBackIcon } from '../account/account-icons';

export interface HeaderView {
  visible: boolean;
  showBack: boolean;
  title: string;
  subtitle: string | undefined;
}

/**
 * A Header carried in page configuration owns the status-bar clearance. An embedded Header (for
 * example, `StackedWidget.header_`) is an ordinary document-flow row inside a screen that already
 * owns its safe area, so it must not reserve that inset again.
 */
export type HeaderPlacement = 'page' | 'inline';

export interface HeaderFrame {
  height: number;
  paddingTop: number;
}

export function resolveHeaderFrame(
  placement: HeaderPlacement,
  topInset: number
): HeaderFrame {
  const safeAreaTop = placement === 'page' ? topInset : 0;
  return {
    height: safeAreaTop + tokens.size.homeCompactHeader,
    paddingTop: safeAreaTop,
  };
}

/**
 * Present-by-default: the shell shows the header unless the server explicitly suppresses it with
 * `hide_header:true` or `visibility:false`. Title/subtitle are server-authored display strings
 * (SYS-20) — rendered verbatim, never formatted.
 */
export function resolveHeaderView(value: HeaderValue): HeaderView {
  return {
    visible: value.hide_header !== true && value.visibility !== false,
    showBack: value.is_back_navigation === true,
    title: value.title ?? '',
    subtitle: value.subtitle,
  };
}

export function ServerHeader({
  value,
  onBack,
  placement = 'page',
}: {
  value: HeaderValue;
  onBack?: () => void;
  placement?: HeaderPlacement;
}): React.ReactElement | null {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const view = resolveHeaderView(value);
  const frame = resolveHeaderFrame(placement, insets.top);

  if (!view.visible) return null;

  return (
    <View
      style={{
        height: frame.height,
        paddingTop: frame.paddingTop,
        backgroundColor: tokens.color.surface,
        borderBottomWidth: tokens.size.hairline,
        borderBottomColor: tokens.color.hairline,
      }}
    >
      <View style={{ flex: 1, flexDirection: 'row', alignItems: 'center', paddingHorizontal: 16 }}>
        {view.showBack ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Back"
            hitSlop={tokens.hitSlop.icon20}
            onPress={onBack ?? router.back}
            style={{ width: 40, height: 40, justifyContent: 'center' }}
          >
            <AccountBackIcon color={tokens.color.inkMax} />
          </Pressable>
        ) : null}
        <View style={{ flex: 1 }}>
          <Text
            numberOfLines={1}
            accessibilityRole="header"
            style={{
              // No `flex: 1` here. In this column the Text would stretch to the full row height and
              // draw its glyphs at the top of that box, leaving the title floating above the back
              // arrow instead of on its baseline.
              color: tokens.color.inkMax,
              fontFamily: semanticFonts.bold,
              fontSize: tokens.type.subheading.size,
              lineHeight: tokens.type.subheading.lh,
              letterSpacing: tokens.type.subheading.ls,
              includeFontPadding: false,
            }}
          >
            {view.title}
          </Text>
          {view.subtitle ? (
            <Text
              numberOfLines={1}
              style={{
                color: tokens.color.inkMuted,
                fontFamily: semanticFonts.medium,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                letterSpacing: tokens.type.body2.ls,
                includeFontPadding: false,
              }}
            >
              {view.subtitle}
            </Text>
          ) : null}
        </View>
      </View>
    </View>
  );
}
