import { useEffect } from 'react';
import { StyleSheet, View } from 'react-native';
import Animated, {
  useAnimatedStyle,
  useSharedValue,
  withTiming,
} from 'react-native-reanimated';
import type { ImOfferData } from '../../api/offer';
import { CART_PILL_MOTION, CART_PILL_PROGRESS } from './cartPillMotion';
import { offerSegments, type Segment } from './offerSegments';

function SegmentBar({ segment, reducedMotion }: { segment: Segment; reducedMotion: boolean }) {
  const fill = useSharedValue(segment.fill);
  useEffect(() => {
    fill.value = withTiming(segment.fill, {
      duration: reducedMotion ? 0 : CART_PILL_MOTION.progressMs,
    });
  }, [fill, reducedMotion, segment.fill]);
  const fillStyle = useAnimatedStyle(() => ({ width: `${fill.value * 100}%` }));
  return (
    <View style={[styles.segment, { flexGrow: segment.weight, backgroundColor: segment.trackColor }]}>
      <Animated.View style={[styles.fill, { backgroundColor: segment.fillColor }, fillStyle]} />
    </View>
  );
}

export function MultiSegmentProgress({
  offer,
  expanded,
  reducedMotion,
}: {
  offer: ImOfferData;
  expanded: boolean;
  reducedMotion: boolean;
}) {
  const segments = offerSegments(offer);
  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      pointerEvents="none"
      style={[styles.slot, { opacity: expanded ? 1 : 0.9 }]}
    >
      <View style={styles.row}>
        {segments.map((segment, i) => (
          <SegmentBar key={i} segment={segment} reducedMotion={reducedMotion} />
        ))}
      </View>
    </View>
  );
}

const styles = StyleSheet.create({
  slot: {
    height: CART_PILL_PROGRESS.slotHeight,
    paddingHorizontal: CART_PILL_PROGRESS.horizontalInset,
    paddingBottom: CART_PILL_PROGRESS.bottomInset,
    justifyContent: 'center',
  },
  row: { flexDirection: 'row', columnGap: 4, height: CART_PILL_PROGRESS.trackHeight },
  segment: { height: '100%', borderRadius: CART_PILL_PROGRESS.radius, overflow: 'hidden' },
  fill: { position: 'absolute', left: 0, top: 0, bottom: 0, borderRadius: CART_PILL_PROGRESS.radius },
});
