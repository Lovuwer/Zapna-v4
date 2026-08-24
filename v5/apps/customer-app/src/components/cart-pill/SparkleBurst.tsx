import { useCallback, useEffect, useRef } from 'react';
import { StyleSheet, View } from 'react-native';
import Svg, { Circle, Path } from 'react-native-svg';
import Animated, {
  cancelAnimation,
  Extrapolation,
  interpolate,
  runOnJS,
  type SharedValue,
  useAnimatedStyle,
  useSharedValue,
  withDelay,
  withTiming,
} from 'react-native-reanimated';

import { CART_PILL_MOTION } from './cartPillMotion';

interface SparkleBurstProps {
  generation: number;
  active: boolean;
  reducedMotion: boolean;
  onFinished: (generation: number) => void;
}

type ParticleKind = 'bolt' | 'dot';

interface ParticleConfig {
  angle: number;
  distance: number;
  size: number;
  start: number;
  color: '#FFC400' | '#FFFFFF';
  kind: ParticleKind;
}

const PARTICLES: readonly ParticleConfig[] = [
  { angle: -2.75, distance: 74, size: 13, start: 0, color: '#FFC400', kind: 'bolt' },
  { angle: -2.05, distance: 58, size: 7, start: 0.12, color: '#FFFFFF', kind: 'dot' },
  { angle: -1.4, distance: 66, size: 11, start: 0.04, color: '#FFC400', kind: 'bolt' },
  { angle: -0.65, distance: 82, size: 6, start: 0.18, color: '#FFFFFF', kind: 'dot' },
  { angle: -0.08, distance: 70, size: 12, start: 0.08, color: '#FFC400', kind: 'bolt' },
  { angle: 0.58, distance: 56, size: 7, start: 0.22, color: '#FFFFFF', kind: 'dot' },
  { angle: 1.18, distance: 72, size: 11, start: 0.1, color: '#FFC400', kind: 'bolt' },
  { angle: 1.82, distance: 62, size: 6, start: 0.2, color: '#FFFFFF', kind: 'dot' },
  { angle: 2.48, distance: 80, size: 12, start: 0.06, color: '#FFC400', kind: 'bolt' },
] as const;

function Particle({
  burst,
  config,
}: {
  burst: SharedValue<number>;
  config: ParticleConfig;
}) {
  const dx = Math.cos(config.angle) * config.distance;
  const dy = Math.sin(config.angle) * config.distance;
  const animatedStyle = useAnimatedStyle(() => {
    const local = interpolate(
      burst.value,
      [config.start, 1],
      [0, 1],
      Extrapolation.CLAMP
    );
    return {
      opacity: interpolate(local, [0, 0.16, 0.72, 1], [0, 1, 0.9, 0]),
      transform: [
        { translateX: dx * local },
        { translateY: dy * local },
        { rotate: `${local * 70}deg` },
        { scale: interpolate(local, [0, 0.3, 1], [0.35, 1.1, 0.7]) },
      ],
    };
  });

  return (
    <Animated.View
      style={[
        styles.particle,
        { width: config.size, height: config.size },
        animatedStyle,
      ]}
    >
      <Svg width="100%" height="100%" viewBox="0 0 12 12">
        {config.kind === 'bolt' ? (
          <Path
            d="M7.1 0.4 2.3 6.5h3.1L3.8 11.6l6-7.1H6.7L7.1.4Z"
            fill={config.color}
          />
        ) : (
          <Circle cx="6" cy="6" r="4.2" fill={config.color} />
        )}
      </Svg>
    </Animated.View>
  );
}

export function SparkleBurst({
  generation,
  active,
  reducedMotion,
  onFinished,
}: SparkleBurstProps) {
  const burst = useSharedValue(0);
  const completedGenerationRef = useRef<number | undefined>(undefined);

  const finish = useCallback(
    (finishedGeneration: number) => {
      if (completedGenerationRef.current === finishedGeneration) return;
      completedGenerationRef.current = finishedGeneration;
      onFinished(finishedGeneration);
    },
    [onFinished]
  );

  useEffect(() => {
    cancelAnimation(burst);
    burst.value = 0;
    if (!active) return;

    burst.value = withDelay(
      CART_PILL_MOTION.postNudgeDelayMs,
      withTiming(
        1,
        { duration: reducedMotion ? 0 : CART_PILL_MOTION.bounceMs },
        (finished) => {
          if (finished) runOnJS(finish)(generation);
        }
      )
    );

    return () => cancelAnimation(burst);
  }, [active, burst, finish, generation, reducedMotion]);

  if (!active || reducedMotion) return null;

  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      pointerEvents="none"
      style={styles.root}
    >
      {PARTICLES.map((config, index) => (
        <Particle key={`${config.kind}:${index}`} burst={burst} config={config} />
      ))}
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    position: 'absolute',
    alignSelf: 'center',
    bottom: -42,
    width: 280,
    height: 150,
    alignItems: 'center',
    justifyContent: 'center',
    zIndex: 2,
  },
  particle: {
    position: 'absolute',
  },
});
