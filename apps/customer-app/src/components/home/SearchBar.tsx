import { useEffect, useState } from 'react';
import { Pressable, View } from 'react-native';
import Animated, { Keyframe } from 'react-native-reanimated';
import { Ionicons } from '@expo/vector-icons';
import { useRouter } from 'expo-router';
import { platformDefaultViewEasing } from '../../lib/motion';
import { tokens } from '../../theme/tokens';
import { hapticTap } from '../../lib/haptics';
import { openProductSearch } from '../../lib/search-navigation';
import { PLACEHOLDERS } from './placeholders';

// One text line; the roll travels exactly one line-height. home.md §F.2 measures the source
// travel at 53 native px but search-results.md §F says to derive it from the real hint slot
// rather than replay that number, and this slot's line-height IS that slot.
const LINE = 24;
// 400 ms per half, measured (`tokens.motion.homeHintHalf`, home.md §F.2, `[E-MOTION-RAW]`).
// Was an invented 330 ms on an invented ease-in-out cubic.
const ROLL_IN = new Keyframe({
  0: { opacity: 0, transform: [{ translateY: LINE }] },
  100: {
    opacity: 1,
    transform: [{ translateY: 0 }],
    easing: platformDefaultViewEasing,
  },
}).duration(tokens.motion.homeHintHalf);
const ROLL_OUT = new Keyframe({
  0: { opacity: 1, transform: [{ translateY: 0 }] },
  100: {
    opacity: 0,
    transform: [{ translateY: -LINE }],
    easing: platformDefaultViewEasing,
  },
}).duration(tokens.motion.homeHintHalf);

/**
 * Display-only search entry that opens the focused full-screen Search route.
 * The placeholder cycles every ~2 s with a vertical odometer roll: the outgoing
 * string rolls up one line-height while fading out and the incoming string rolls
 * up from one line below while fading in (concurrent, measured 400 ms half, clipped).
 * Each string owns its keyed Text while it enters or exits, so React never replaces
 * the content of a visible Text. Home owns the index so its full and compact bars
 * always show the same transition.
 */
export function SearchBar({ placeholderIndex }: { placeholderIndex: number }) {
  const [armed, setArmed] = useState(false);
  const router = useRouter();
  const openSearch = () => openProductSearch(router);

  useEffect(() => {
    setArmed(true);
  }, []);

  return (
    <View className="flex-row items-center" style={{ gap: 10 }}>
      <Pressable
        accessibilityRole="search"
        accessibilityLabel="Search products"
        onPress={() => {
          hapticTap();
          openSearch();
        }}
        // No outline: the field sits ON the header's colour, which is its own edge.
        className="flex-1 flex-row items-center bg-surface px-4"
        style={{ height: 46, borderRadius: 14 }}
      >
        <View style={{ flex: 1, height: LINE, overflow: 'hidden' }}>
          <Animated.Text
            key={placeholderIndex}
            numberOfLines={1}
            entering={armed ? ROLL_IN : undefined}
            exiting={armed ? ROLL_OUT : undefined}
            style={[rollTextStyle, { position: 'absolute', top: 0, left: 0, right: 0 }]}
          >
            {PLACEHOLDERS[placeholderIndex]}
          </Animated.Text>
        </View>
        <Ionicons name="search-outline" size={20} color={tokens.color.ink} />
        <View className="mx-3" style={{ width: 1, height: 20, backgroundColor: tokens.color.border }} />
        <Ionicons name="reader-outline" size={20} color={tokens.color.ink} />
      </Pressable>

      {/* Saved-items button returns when a saved-items destination exists. */}
    </View>
  );
}

const rollTextStyle = {
  fontFamily: 'Figtree_400Regular',
  fontSize: 16,
  lineHeight: LINE,
  color: tokens.color.strike,
} as const;
