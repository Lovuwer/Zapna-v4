import { Pressable, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { hapticTap } from '../../../lib/haptics';
import { tokens } from '../../../theme/tokens';
import { BackArrow } from '../icons';

interface LocationHeaderProps {
  title: string;
  /** False only when there is nothing to go back to (a cold entry straight onto the route). */
  backable?: boolean;
  onBack?: () => void;
}

/**
 * The 56 dp title row. Headerless (onboarding) starts the title's text box at 20 dp;
 * with the arrow the title sits at 56 dp (16 gutter + 30 glyph + 10 gap) — the header
 * keeps a reserved leading slot either way, so the title never jumps left.
 */
export function LocationHeader({ title, backable = false, onBack }: LocationHeaderProps) {
  const insets = useSafeAreaInsets();

  return (
    <View style={{ marginTop: insets.top, paddingTop: 12 }}>
      <View
        className="flex-row items-center"
        style={{ height: 56, paddingLeft: backable ? 16 : 20 }}
      >
        {backable ? (
          <Pressable
            accessibilityRole="button"
            accessibilityLabel="Go back"
            hitSlop={7} // 30 dp glyph + 7 all round = the 44 dp target
            onPress={() => {
              hapticTap();
              onBack?.();
            }}
            style={{ marginRight: 10 }}
          >
            <BackArrow size={30} />
          </Pressable>
        ) : null}

        <Text
          className="font-figBold"
          numberOfLines={1}
          style={{
            fontSize: tokens.type.body1.size,
            lineHeight: 22,
            color: tokens.color.inkMax,
            includeFontPadding: false,
          }}
        >
          {title}
        </Text>
      </View>
    </View>
  );
}
