import { StyleSheet, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';

import type { CartMutation } from '../../store/cartMutation';
import { tokens } from '../../theme/tokens';
import type { CartPillCopy } from './cartPillPresentation';
import type { DerivedCartPillSnapshot } from './cartPillTypes';
import { CartThumbStack } from './CartThumbStack';
import {
  COMPACT_CART_CONTENT,
  compactCartTextBlockHeight,
} from './compactCartLayout';

/**
 * F-065 — no progress bar here, deliberately.
 *
 * The compact pill used to render `MultiSegmentProgress` while the only text that ever said
 * what the bar measures (the server's nudge, "Add ₹58 more to unlock FREE DELIVERY") lived
 * exclusively in `ExpandedCartPill`. The pill settles to compact within a second or two of the
 * first add and never re-expands, so for almost its whole life it showed a white bar filling
 * a little more on each add and never said what it was filling towards. A meter with no legend
 * is decoration.
 *
 * Carrying the sentence in is not available: the compact shell is a locked 160 dp and the text
 * zone between `paddingLeft` and the thumbnail rail is ~58 dp, against a 36-character nudge.
 * Widening it, or computing a shorter "₹58 to go" on device, are both out — the first breaks
 * recovered geometry, the second is exactly the on-device money math SYS-20 forbids.
 *
 * So the bar goes, which also puts this surface back on its own measured reference: the compact
 * capture spec (`docs/superpowers/plans/2026-07-11-instamart-compact-cart.md`, "No compact
 * progress/decorative line is introduced or reserved") had no bottom line and centred the three
 * zones over the full shell. The offer survives in the expanded pill, where it has its
 * sentence, and — new — in the compact accessibility label.
 */
interface CompactCartPillProps {
  copy: CartPillCopy;
  snapshot: DerivedCartPillSnapshot;
  mutation?: CartMutation;
  reducedMotion: boolean;
  fontScale: number;
  showStack: boolean;
  /** Desired list unreconciled: the count is the server's, not the user's latest (F-073). */
  pending: boolean;
}

export function CompactCartPill({
  copy,
  snapshot,
  mutation,
  reducedMotion,
  fontScale,
  showStack,
  pending,
}: CompactCartPillProps) {
  const textBlockHeight = compactCartTextBlockHeight(fontScale);

  return (
    <View pointerEvents="none" style={styles.root}>
      <View style={styles.contentRow}>
        <View
          style={[
            styles.textBlock,
            {
              height: textBlockHeight,
              transform: [
                { translateY: -textBlockHeight / 2 },
                { translateY: COMPACT_CART_CONTENT.textOpticalOffsetY },
              ],
            },
          ]}
        >
          <Text numberOfLines={1} className="font-figBold" style={styles.title}>
            CART
          </Text>
          <Text
            numberOfLines={1}
            className="font-figMed"
            style={[
              styles.itemLabel,
              pending ? { opacity: tokens.opacity.disabled } : null,
            ]}
          >
            {copy.itemLabel}
          </Text>
        </View>

        <View style={styles.thumbnailRail}>
          {showStack && (
            <CartThumbStack
              stackItems={snapshot.stackItems}
              mutation={mutation}
              reducedMotion={reducedMotion}
              railWidth={COMPACT_CART_CONTENT.thumbnailRailWidth}
            />
          )}
        </View>

        <View style={styles.chevronZone}>
          <Ionicons
            name="chevron-forward"
            size={COMPACT_CART_CONTENT.chevronSize}
            color={tokens.color.onPrimary}
            style={{ opacity: COMPACT_CART_CONTENT.chevronOpacity }}
          />
        </View>
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    position: 'relative',
  },
  // Full shell, not `bottom: slotHeight` — with the bar gone the three zones centre over the
  // whole 53 dp pill again, which is where the compact capture put them.
  contentRow: {
    position: 'absolute',
    left: 0,
    right: 0,
    top: 0,
    bottom: 0,
  },
  textBlock: {
    position: 'absolute',
    left: COMPACT_CART_CONTENT.paddingLeft,
    top: '50%',
    justifyContent: 'center',
  },
  title: {
    color: tokens.color.onPrimary,
    fontSize: COMPACT_CART_CONTENT.titleFontSize,
    lineHeight: COMPACT_CART_CONTENT.titleLineHeight,
    letterSpacing: COMPACT_CART_CONTENT.titleLetterSpacing,
    includeFontPadding: false,
    textAlign: 'left',
  },
  itemLabel: {
    color: tokens.color.onPrimary,
    opacity: COMPACT_CART_CONTENT.itemOpacity,
    fontSize: COMPACT_CART_CONTENT.itemFontSize,
    lineHeight: COMPACT_CART_CONTENT.itemLineHeight,
    includeFontPadding: false,
    textAlign: 'left',
  },
  thumbnailRail: {
    position: 'absolute',
    right:
      COMPACT_CART_CONTENT.paddingRight +
      COMPACT_CART_CONTENT.chevronSize +
      COMPACT_CART_CONTENT.thumbnailChevronGap,
    top: '50%',
    height: COMPACT_CART_CONTENT.thumbnailFrameSize,
    transform: [{ translateY: -COMPACT_CART_CONTENT.thumbnailFrameSize / 2 }],
  },
  chevronZone: {
    position: 'absolute',
    right: COMPACT_CART_CONTENT.paddingRight,
    top: 0,
    bottom: 0,
    width: COMPACT_CART_CONTENT.chevronSize,
    alignItems: 'center',
    justifyContent: 'center',
  },
});
