import { StyleSheet, Text, View } from 'react-native';
import { Ionicons } from '@expo/vector-icons';

import type { CartMutation } from '../../store/cartMutation';
import type { ImOfferData } from '../../api/offer';
import { tokens } from '../../theme/tokens';
import type { CartPillCopy } from './cartPillPresentation';
import type { DerivedCartPillSnapshot } from './cartPillTypes';
import { CART_PILL_PROGRESS } from './cartPillMotion';
import { CartThumbStack } from './CartThumbStack';
import { COMPACT_CART_CONTENT } from './compactCartLayout';
import { MultiSegmentProgress } from './MultiSegmentProgress';

interface ExpandedCartPillProps {
  copy: CartPillCopy;
  snapshot: DerivedCartPillSnapshot;
  offer?: ImOfferData | null;
  mutation?: CartMutation;
  reducedMotion: boolean;
  showStack: boolean;
  /** Desired list unreconciled: the count and the bar are the server's last word (F-073). */
  pending: boolean;
}

export function ExpandedCartPill({
  copy,
  snapshot,
  offer,
  mutation,
  reducedMotion,
  showStack,
  pending,
}: ExpandedCartPillProps) {
  return (
    <View pointerEvents="none" style={styles.root}>
      <View style={styles.contentRow}>
        <Text numberOfLines={2} className="font-figBold" style={styles.headline}>
          {copy.headline}
        </Text>
        <View style={styles.cartText}>
          <Text numberOfLines={1} className="font-figBold" style={styles.cartTitle}>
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
        {showStack && (
          <CartThumbStack
            stackItems={snapshot.stackItems}
            mutation={mutation}
            reducedMotion={reducedMotion}
            railWidth={40}
          />
        )}
        <View style={styles.chevronZone}>
          <Ionicons
            name="chevron-forward"
            size={COMPACT_CART_CONTENT.chevronSize}
            color={tokens.color.onPrimary}
            style={{ opacity: COMPACT_CART_CONTENT.chevronOpacity }}
          />
        </View>
      </View>

      {/* F-073: an unreconciled desired list means this bar is drawn from the server's last
          settled bill, not from what the cards are showing. Subdue it rather than advance it —
          the fill is derived from money (`offerSegments`), and moving it on device is the
          on-device bill math SYS-20 forbids. */}
      <View
        style={[
          styles.progressSlot,
          pending ? { opacity: tokens.opacity.disabled } : null,
        ]}
      >
        {offer ? (
          <MultiSegmentProgress offer={offer} expanded reducedMotion={reducedMotion} />
        ) : null}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    flex: 1,
    position: 'relative',
  },
  contentRow: {
    position: 'absolute',
    left: 0,
    right: 0,
    top: 0,
    bottom: CART_PILL_PROGRESS.slotHeight,
    flexDirection: 'row',
    alignItems: 'center',
    paddingLeft: 12,
    paddingRight: 10,
    columnGap: 6,
  },
  headline: {
    flex: 1,
    minWidth: 0,
    color: tokens.color.onPrimary,
    fontSize: 13,
    lineHeight: 16,
    letterSpacing: -0.18,
    includeFontPadding: false,
  },
  cartText: {
    flexShrink: 0,
    alignItems: 'flex-end',
    justifyContent: 'center',
  },
  cartTitle: {
    color: tokens.color.onPrimary,
    fontSize: 13,
    lineHeight: 16,
    letterSpacing: -0.18,
    includeFontPadding: false,
  },
  itemLabel: {
    color: tokens.color.onPrimary,
    opacity: 0.75,
    fontSize: 10,
    lineHeight: 12,
    includeFontPadding: false,
  },
  chevronZone: {
    width: COMPACT_CART_CONTENT.chevronSize,
    alignItems: 'center',
    justifyContent: 'center',
  },
  progressSlot: {
    position: 'absolute',
    left: 0,
    right: 0,
    bottom: 0,
    height: CART_PILL_PROGRESS.slotHeight,
  },
});
