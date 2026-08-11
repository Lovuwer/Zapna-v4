import { useCallback, useEffect, useRef } from 'react';
import { StyleSheet, View } from 'react-native';
import {
  cancelAnimation,
  Easing,
  runOnJS,
  useAnimatedStyle,
  useSharedValue,
  withDelay,
  withSequence,
  withTiming,
} from 'react-native-reanimated';

import { CART_PILL_MOTION } from './cartPillMotion';
import { ZapnaBasket } from './ZapnaBasket';

interface CartBasketEntranceProps {
  productName: string;
  generation: number;
  active: boolean;
  reducedMotion: boolean;
  onFinished: (generation: number) => void;
}

const BASKET_ENTRY_OFFSET_Y = 65;

export function CartBasketEntrance({
  productName,
  generation,
  active,
  reducedMotion,
  onFinished,
}: CartBasketEntranceProps) {
  const basketRise = useSharedValue(0);
  const basketScale = useSharedValue(0);
  const productMotion = useSharedValue(0);
  const productVisibility = useSharedValue(0);
  const basketReceive = useSharedValue(0);
  const handoff = useSharedValue(0);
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
    cancelAnimation(basketRise);
    cancelAnimation(basketScale);
    cancelAnimation(productMotion);
    cancelAnimation(productVisibility);
    cancelAnimation(basketReceive);
    cancelAnimation(handoff);

    if (!active) {
      basketRise.value = 0;
      basketScale.value = 0;
      productMotion.value = 0;
      productVisibility.value = 0;
      basketReceive.value = 0;
      handoff.value = 0;
      return;
    }

    basketRise.value = 0;
    basketScale.value = 0;
    productMotion.value = 0;
    productVisibility.value = 0;
    basketReceive.value = 0;
    handoff.value = 0;

    if (reducedMotion) {
      basketRise.value = 1;
      basketScale.value = 1;
      productMotion.value = 1;
      productVisibility.value = 1;
      finish(generation);
      return;
    }

    basketRise.value = withTiming(1, {
      duration: CART_PILL_MOTION.basketAppearMs,
      easing: Easing.out(Easing.cubic),
    });
    basketScale.value = withTiming(1, {
      duration: CART_PILL_MOTION.basketAppearMs,
      easing: Easing.out(Easing.back(1.2)),
    });
    const productHoldMs =
      CART_PILL_MOTION.firstAddShellDelayMs -
      CART_PILL_MOTION.basketAppearMs -
      CART_PILL_MOTION.basketItemMs;
    productMotion.value = withDelay(
      CART_PILL_MOTION.basketAppearMs,
      withTiming(1, {
        duration: CART_PILL_MOTION.basketItemMs,
        easing: Easing.out(Easing.cubic),
      })
    );
    productVisibility.value = withDelay(
      CART_PILL_MOTION.basketAppearMs,
      withSequence(
        withTiming(1, { duration: 1 }),
        withDelay(
          CART_PILL_MOTION.basketItemMs,
          withDelay(productHoldMs, withTiming(0, { duration: 1 }))
        )
      )
    );
    basketReceive.value = withDelay(
      CART_PILL_MOTION.basketAppearMs +
        CART_PILL_MOTION.basketReceiveDelayMs,
      withSequence(
        withTiming(5, {
          duration: CART_PILL_MOTION.basketReceiveMs / 2,
          easing: Easing.out(Easing.cubic),
        }),
        withTiming(0, {
          duration: CART_PILL_MOTION.basketReceiveMs / 2,
          easing: Easing.inOut(Easing.cubic),
        })
      )
    );
    handoff.value = withDelay(
      CART_PILL_MOTION.firstAddEntryMs,
      withTiming(
        1,
        { duration: 1 },
        (finished) => {
          if (finished) runOnJS(finish)(generation);
        }
      )
    );

    return () => {
      cancelAnimation(basketRise);
      cancelAnimation(basketScale);
      cancelAnimation(productMotion);
      cancelAnimation(productVisibility);
      cancelAnimation(basketReceive);
      cancelAnimation(handoff);
    };
  }, [
    active,
    basketReceive,
    basketRise,
    basketScale,
    finish,
    generation,
    handoff,
    productMotion,
    productVisibility,
    reducedMotion,
  ]);

  const backStyle = useAnimatedStyle(() => ({
    opacity: 0.5 + basketRise.value * 0.5,
    transform: [
      {
        translateY:
          (1 - basketRise.value) * BASKET_ENTRY_OFFSET_Y +
          basketReceive.value,
      },
      { scale: basketScale.value },
    ],
  }));

  const productStyle = useAnimatedStyle(() => ({
    opacity: productVisibility.value,
    transform: [
      { translateY: (1 - productMotion.value) * -18 },
      { rotate: `${(1 - productMotion.value) * -10}deg` },
      { scale: productMotion.value },
    ],
  }));

  const frontStyle = useAnimatedStyle(() => ({
    opacity: 0.5 + basketRise.value * 0.5,
    transform: [
      {
        translateY:
          (1 - basketRise.value) * BASKET_ENTRY_OFFSET_Y +
          basketReceive.value,
      },
      { scale: basketScale.value },
    ],
  }));

  if (!active) return null;

  return (
    <View
      accessibilityElementsHidden
      importantForAccessibility="no-hide-descendants"
      pointerEvents="none"
      style={styles.root}
    >
      <ZapnaBasket
        productName={productName}
        backStyle={backStyle}
        productStyle={productStyle}
        frontStyle={frontStyle}
      />
    </View>
  );
}

const styles = StyleSheet.create({
  root: {
    width: 66,
    height: 53,
  },
});
