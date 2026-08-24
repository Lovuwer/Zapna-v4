import { useEffect, useRef } from 'react';
import { Pressable, Text, View } from 'react-native';
import Animated, {
  cancelAnimation,
  interpolateColor,
  useAnimatedStyle,
  useSharedValue,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { tokens } from '../../../theme/tokens';
import { Kebab } from '../icons';
import { AddressTile, type TileKind } from './AddressTile';
import { SelectedBadge } from './SelectedBadge';

interface AddressRowProps {
  kind: TileKind;
  /** Already formatted — "10 m", "4.4 km". */
  distance: string;
  /** Bold first line: "Home", or the recent's place name. */
  label: string;
  /** Grey body: the composed address, or the recent's one-line subtitle. */
  address: string;
  selected?: boolean;
  /** Position inside the card — it drives the asymmetric vertical padding. */
  first?: boolean;
  last?: boolean;
  onPress: () => void;
  /** Omitted on recents: they have no overflow menu. */
  onKebab?: () => void;
}

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);

/** The row's pressed wash. A list row tints; it does not scale. */
const PRESS_BG = '#F5F5F7';

/** The label line's box — the kebab top-aligns to it, not to the row. */
const LABEL_LH = 22;

export function AddressRow({
  kind,
  distance,
  label,
  address,
  selected = false,
  first = false,
  last = false,
  onPress,
  onKebab,
}: AddressRowProps) {
  const press = useSharedValue(0);
  const bump = useSharedValue(0);
  const wasSelected = useRef(selected);

  // The newly selected row's label gives a small nod as the badge lands on it.
  useEffect(() => {
    if (selected && !wasSelected.current) {
      bump.value = withSequence(
        withTiming(1, { duration: 70 }),
        withTiming(0, { duration: 110 })
      );
    }
    wasSelected.current = selected;
  }, [selected, bump]);

  useEffect(
    () => () => {
      cancelAnimation(press);
      cancelAnimation(bump);
    },
    [press, bump]
  );

  const rowStyle = useAnimatedStyle(() => ({
    backgroundColor: interpolateColor(
      press.value,
      [0, 1],
      [tokens.color.surface, PRESS_BG]
    ),
  }));

  const labelStyle = useAnimatedStyle(() => ({
    transform: [{ scale: 1 + bump.value * 0.02 }], // → 1.02
  }));

  return (
    <AnimatedPressable
      accessibilityRole="button"
      accessibilityLabel={`${label}. ${address}`}
      accessibilityState={{ selected }}
      onPressIn={() => {
        press.value = withTiming(1, { duration: 120 });
      }}
      onPressOut={() => {
        press.value = withTiming(0, { duration: 180 });
      }}
      onPress={onPress}
      className="flex-row"
      style={[
        {
          alignItems: 'flex-start',
          paddingStart: 12,
          paddingEnd: 14,
          paddingTop: first ? 16 : 12,
          paddingBottom: last ? 20 : 16,
        },
        rowStyle,
      ]}
    >
      <AddressTile kind={kind} distance={distance} />

      <View style={{ flex: 1, marginLeft: 12 }}>
        <View className="flex-row items-center">
          <Animated.Text
            className="font-figBold"
            numberOfLines={1}
            style={[
              {
                flexShrink: 1,
                fontSize: tokens.type.body1.size,
                lineHeight: LABEL_LH,
                color: tokens.color.inkMax,
                includeFontPadding: false,
              },
              labelStyle,
            ]}
          >
            {label}
          </Animated.Text>
          {selected ? <SelectedBadge /> : null}
        </View>

        {/* F-019: two lines clamped inside the pincode — the least redundant part of an
            Indian address — while the near-identical leading text rendered in full. Three
            lines fit the longest seeded address whole; the recents are shorter and still
            render on two, so nothing else moves. */}
        <Text
          className="font-fig"
          numberOfLines={3}
          ellipsizeMode="tail"
          style={{
            marginTop: 4,
            fontSize: tokens.type.body2.size,
            lineHeight: tokens.type.body2.lh,
            color: tokens.color.inkMuted,
            includeFontPadding: false,
          }}
        >
          {address}
        </Text>
      </View>

      {onKebab ? (
        <Pressable
          accessibilityRole="button"
          accessibilityLabel={`More options for ${label}`}
          hitSlop={14} // 16 dp glyph + 14 all round = the 44 dp target
          onPress={onKebab}
          style={{ marginLeft: 8, height: LABEL_LH, justifyContent: 'center' }}
        >
          <Kebab size={16} />
        </Pressable>
      ) : null}
    </AnimatedPressable>
  );
}
