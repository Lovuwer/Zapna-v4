import { useCallback, useEffect, useRef, useState } from 'react';
import { View } from 'react-native';
import Animated, {
  cancelAnimation,
  runOnJS,
  useAnimatedStyle,
  useSharedValue,
  withDelay,
  withTiming,
} from 'react-native-reanimated';

import { ProductArtwork } from '../product/ProductArtwork';
import { tokens } from '../../theme/tokens';
import type { CartMutation } from '../../store/cartMutation';
import { CART_PILL_MOTION } from './cartPillMotion';
import {
  cartStackLayout,
  findDecrementIndex,
  type CartStackLayoutFrame,
} from './cartStackLayout';
import type { CartStackItem } from './cartPillTypes';

interface CartThumbStackProps {
  stackItems: readonly CartStackItem[];
  mutation?: CartMutation;
  reducedMotion?: boolean;
  railWidth?: number;
}

type FrameMotion = 'settled' | 'incoming' | 'departing';

interface CartStackFrameProps {
  item: CartStackItem;
  layout: CartStackLayoutFrame;
  motion: FrameMotion;
  generation: number;
  railWidth: number;
  onAnimationFinished: (generation: number) => void;
}

const FRAME_SIZE = 28.5;
const IMAGE_SIZE = 26.5;
const MAX_VISIBLE_FRAMES = 3;
const MUTATION_TRAVEL_Y = 14;

const visibleStackItems = (items: readonly CartStackItem[]) =>
  items.slice(-MAX_VISIBLE_FRAMES);

function newestIncrement(
  previous: readonly CartStackItem[],
  latest: readonly CartStackItem[],
  mutation: CartMutation
): CartStackItem | undefined {
  const previousKeys = new Set(previous.map((item) => item.key));
  for (let index = latest.length - 1; index >= 0; index -= 1) {
    const item = latest[index];
    if (
      item.productId === mutation.productId &&
      item.variantId === mutation.variantId &&
      !previousKeys.has(item.key)
    ) {
      return item;
    }
  }
  return undefined;
}

function CartStackFrame({
  item,
  layout,
  motion,
  generation,
  railWidth,
  onAnimationFinished,
}: CartStackFrameProps) {
  const travel = Math.max(0, railWidth - FRAME_SIZE);
  const targetX = travel * layout.bias;
  const x = useSharedValue(targetX);
  const y = useSharedValue(motion === 'incoming' ? MUTATION_TRAVEL_Y : 0);
  const scale = useSharedValue(motion === 'incoming' ? 0 : layout.scale);
  const opacity = useSharedValue(1);

  useEffect(() => {
    cancelAnimation(x);
    cancelAnimation(y);
    cancelAnimation(scale);
    cancelAnimation(opacity);

    x.value = withTiming(targetX, {
      duration: CART_PILL_MOTION.stackRepositionMs,
    });

    if (motion === 'incoming') {
      opacity.value = 1;
      scale.value = withTiming(layout.scale, {
        duration: CART_PILL_MOTION.incomingScaleMs,
      });
      y.value = withDelay(
        CART_PILL_MOTION.incomingDropDelayMs,
        withTiming(
          0,
          { duration: CART_PILL_MOTION.incomingDropMs },
          (finished) => {
            if (finished) runOnJS(onAnimationFinished)(generation);
          }
        )
      );
    } else if (motion === 'departing') {
      scale.value = withTiming(0, {
        duration: CART_PILL_MOTION.basketItemMs,
      });
      opacity.value = withTiming(0, {
        duration: CART_PILL_MOTION.basketItemMs,
      });
      y.value = withTiming(
        MUTATION_TRAVEL_Y,
        { duration: CART_PILL_MOTION.basketItemMs },
        (finished) => {
          if (finished) runOnJS(onAnimationFinished)(generation);
        }
      );
    } else {
      y.value = withTiming(0, {
        duration: CART_PILL_MOTION.stackRepositionMs,
      });
      scale.value = withTiming(layout.scale, {
        duration: CART_PILL_MOTION.stackRepositionMs,
      });
      opacity.value = withTiming(1, {
        duration: CART_PILL_MOTION.stackRepositionMs,
      });
    }

    return () => {
      cancelAnimation(x);
      cancelAnimation(y);
      cancelAnimation(scale);
      cancelAnimation(opacity);
    };
  }, [
    generation,
    layout.scale,
    motion,
    onAnimationFinished,
    opacity,
    scale,
    targetX,
    x,
    y,
  ]);

  const animatedStyle = useAnimatedStyle(() => ({
    opacity: opacity.value,
    transform: [
      { translateX: x.value },
      { translateY: y.value },
      { scale: scale.value },
    ],
  }));

  return (
    <Animated.View
      style={[
        {
          position: 'absolute',
          left: 0,
          top: 0,
          width: FRAME_SIZE,
          height: FRAME_SIZE,
          borderRadius: tokens.radius.thumbFrame,
          borderWidth: 1,
          borderColor: tokens.color.primary,
          backgroundColor: tokens.color.surface,
          alignItems: 'center',
          justifyContent: 'center',
          zIndex: layout.zIndex,
        },
        animatedStyle,
      ]}
    >
      <ProductArtwork
        name={item.name}
        size={IMAGE_SIZE}
        borderRadius={tokens.radius.thumbArt}
      />
    </Animated.View>
  );
}

interface PendingReconciliation {
  generation: number;
  latest: readonly CartStackItem[];
}

export function CartThumbStack({
  stackItems,
  mutation,
  reducedMotion = false,
  railWidth = 64,
}: CartThumbStackProps) {
  const authoritativeItems = stackItems;
  const previousItemsRef = useRef<readonly CartStackItem[]>(authoritativeItems);
  const lastMutationIdRef = useRef(mutation?.id);
  const generationRef = useRef(0);
  const pendingRef = useRef<PendingReconciliation | null>(null);
  const [displayItems, setDisplayItems] = useState<readonly CartStackItem[]>(() =>
    visibleStackItems(authoritativeItems)
  );
  const [animatedKey, setAnimatedKey] = useState<string>();
  const [frameMotion, setFrameMotion] = useState<FrameMotion>('settled');

  const settleReconciliation = useCallback((generation: number) => {
    const pending = pendingRef.current;
    if (!pending || pending.generation !== generation) return;

    previousItemsRef.current = pending.latest;
    pendingRef.current = null;
    setDisplayItems(visibleStackItems(pending.latest));
    setAnimatedKey(undefined);
    setFrameMotion('settled');
  }, []);

  useEffect(() => {
    generationRef.current += 1;
    const generation = generationRef.current;
    const latest = [...authoritativeItems];
    const previous = previousItemsRef.current;
    pendingRef.current = null;

    const settleImmediately = () => {
      previousItemsRef.current = latest;
      setDisplayItems(visibleStackItems(latest));
      setAnimatedKey(undefined);
      setFrameMotion('settled');
    };

    if (
      reducedMotion ||
      !mutation ||
      mutation.id === lastMutationIdRef.current
    ) {
      lastMutationIdRef.current = mutation?.id;
      settleImmediately();
      return;
    }

    lastMutationIdRef.current = mutation.id;
    pendingRef.current = { generation, latest };

    if (mutation.type === 'increment') {
      const incoming = newestIncrement(previous, latest, mutation);
      const visibleLatest = visibleStackItems(latest);
      if (!incoming || !visibleLatest.some((item) => item.key === incoming.key)) {
        settleImmediately();
        pendingRef.current = null;
        return;
      }

      setDisplayItems(visibleLatest);
      setAnimatedKey(incoming.key);
      setFrameMotion('incoming');
      return;
    }

    const decrementIndex = findDecrementIndex(
      previous,
      mutation.productId,
      mutation.variantId
    );
    const previousVisible = visibleStackItems(previous);
    const departing = decrementIndex >= 0 ? previous[decrementIndex] : undefined;
    if (
      !departing ||
      !previousVisible.some((item) => item.key === departing.key)
    ) {
      settleImmediately();
      pendingRef.current = null;
      return;
    }

    setDisplayItems(previousVisible);
    setAnimatedKey(departing.key);
    setFrameMotion('departing');
  }, [authoritativeItems, mutation, reducedMotion]);

  const layout = cartStackLayout(displayItems.length);

  return (
    <View
      pointerEvents="none"
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      style={{ width: railWidth, height: FRAME_SIZE }}
    >
      {displayItems.map((item, index) => (
        <CartStackFrame
          key={item.key}
          item={item}
          layout={layout[index]}
          motion={item.key === animatedKey ? frameMotion : 'settled'}
          generation={generationRef.current}
          railWidth={railWidth}
          onAnimationFinished={settleReconciliation}
        />
      ))}
    </View>
  );
}
