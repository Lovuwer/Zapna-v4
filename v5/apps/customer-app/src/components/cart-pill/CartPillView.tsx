import { useEffect, useRef } from 'react';
import { Pressable, View } from 'react-native';
import Animated, {
  cancelAnimation,
  Easing,
  runOnJS,
  useAnimatedStyle,
  useSharedValue,
  withDelay,
  withSequence,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import {
  cartPillDisplaySnapshot,
  cartPillSurfaceMode,
  type CartPillState,
} from './cartPillMachine';
import { cartPillCopy } from './cartPillPresentation';
import type { ImOfferData } from '../../api/offer';
import {
  CART_PILL_LAYOUT,
  CART_PILL_MOTION,
  cartPillDimensions,
  cartPillVisibilityIntent,
  shouldBounceForIncrement,
} from './cartPillMotion';
import { CompactCartPill } from './CompactCartPill';
import { ExpandedCartPill } from './ExpandedCartPill';
import { CartBasketEntrance } from './CartBasketEntrance';
import { SparkleBurst } from './SparkleBurst';
import { hapticCartPillWidthTransition } from './cartPillHaptics';
import { tokens } from '../../theme/tokens';

const AnimatedPressable = Animated.createAnimatedComponent(Pressable);
const EASE_IN = Easing.in(Easing.cubic);

interface CartPillViewProps {
  state: CartPillState;
  width: number;
  fontScale: number;
  bottom: number;
  reducedMotion: boolean;
  offer?: ImOfferData | null;
  /** The desired list has failed to reconcile — the pill is showing the last settled cart. */
  pending: boolean;
  onPress: () => void;
  onEntryFinished: (generation: number) => void;
  onCelebrationFinished: (generation: number) => void;
  onExitFinished: () => void;
}

export function CartPillView({
  state,
  width,
  fontScale,
  bottom,
  reducedMotion,
  offer,
  pending,
  onPress,
  onEntryFinished,
  onCelebrationFinished,
  onExitFinished,
}: CartPillViewProps) {
  const visualMode = cartPillSurfaceMode(state);
  const displaySnapshot = cartPillDisplaySnapshot(state);
  const initiallyCollapsed = visualMode === 'compact';
  const { fullWidth, compactWidth, fullHeight, compactHeight, compactRadius } =
    cartPillDimensions(width, fontScale);

  const slide = useSharedValue(state.shouldEnter ? 0 : 1);
  const contentOpacity = useSharedValue(state.shouldEnter ? 0 : 1);
  const shellReveal = useSharedValue(state.shouldEnter ? 0 : 1);
  const collapse = useSharedValue(initiallyCollapsed ? 1 : 0);
  const pressScale = useSharedValue(1);
  const shellDip = useSharedValue(0);
  const consumedIncrementMutationIdRef = useRef(
    displaySnapshot.mutation?.type === 'increment'
      ? displaySnapshot.mutation.id
      : undefined
  );
  const initializedEntryGenerationRef = useRef(state.entryGeneration);
  const previousVisualModeRef = useRef(visualMode);
  const visibilityIntent = cartPillVisibilityIntent(
    state.mode,
    state.shouldEnter,
    state.resumeFromExit
  );
  const isFirstEntry = state.mode === 'firstEntering';

  useEffect(() => {
    cancelAnimation(slide);
    cancelAnimation(contentOpacity);
    cancelAnimation(shellReveal);

    if (visibilityIntent === 'enter' || visibilityIntent === 'resume') {
      if (reducedMotion) {
        slide.value = 1;
        contentOpacity.value = 1;
        shellReveal.value = 1;
      } else if (isFirstEntry) {
        slide.value = 1;
        contentOpacity.value = 0;
        shellReveal.value = 0;
        shellReveal.value = withDelay(
          CART_PILL_MOTION.firstAddShellDelayMs,
          withTiming(1, {
            duration: CART_PILL_MOTION.shellAppearMs,
            easing: Easing.out(Easing.back(1.2)),
          })
        );
        contentOpacity.value = withDelay(
          CART_PILL_MOTION.firstAddContentDelayMs,
          withTiming(1, {
            duration: CART_PILL_MOTION.firstAddContentFadeMs,
          })
        );
      } else if (visibilityIntent === 'resume') {
        // Exits and surface suppression only ever translate the shell — geometry and
        // content were never scaled or faded — so the return is a pure slide-up.
        contentOpacity.value = 1;
        shellReveal.value = 1;
        slide.value = withSpring(1, CART_PILL_MOTION.entrySpring);
      } else {
        slide.value = 0;
        contentOpacity.value = 0;
        shellReveal.value = 0;
        slide.value = withSpring(1, CART_PILL_MOTION.entrySpring);
        shellReveal.value = withTiming(1, {
          duration: CART_PILL_MOTION.shellAppearMs,
        });
        contentOpacity.value = withDelay(
          CART_PILL_MOTION.contentDelayMs,
          withTiming(1, { duration: CART_PILL_MOTION.contentFadeMs })
        );
      }
    } else if (visibilityIntent === 'exit') {
      shellReveal.value = 1;
      if (reducedMotion) {
        slide.value = 0;
        onExitFinished();
      } else {
        slide.value = withTiming(
          0,
          { duration: CART_PILL_MOTION.exitMs, easing: EASE_IN },
          (finished) => {
            if (finished) runOnJS(onExitFinished)();
          }
        );
      }
    } else {
      slide.value = 1;
      contentOpacity.value = 1;
      shellReveal.value = 1;
    }

    return () => {
      cancelAnimation(slide);
      cancelAnimation(contentOpacity);
      cancelAnimation(shellReveal);
    };
  }, [
    contentOpacity,
    isFirstEntry,
    onExitFinished,
    reducedMotion,
    shellReveal,
    slide,
    visibilityIntent,
  ]);

  useEffect(() => {
    const target = visualMode === 'compact' ? 1 : 0;
    collapse.value = reducedMotion
      ? target
      : withSpring(target, CART_PILL_MOTION.collapseSpring);
  }, [collapse, reducedMotion, visualMode]);

  useEffect(() => {
    if (previousVisualModeRef.current !== visualMode) {
      hapticCartPillWidthTransition();
      previousVisualModeRef.current = visualMode;
    }
  }, [visualMode]);

  useEffect(() => {
    const mutation = displaySnapshot.mutation;
    const initializingEntry =
      initializedEntryGenerationRef.current !== state.entryGeneration;
    if (initializingEntry) {
      initializedEntryGenerationRef.current = state.entryGeneration;
    }

    if (
      !mutation ||
      !shouldBounceForIncrement(
        mutation,
        consumedIncrementMutationIdRef.current,
        initializingEntry
      )
    ) {
      if (initializingEntry && mutation?.type === 'increment') {
        consumedIncrementMutationIdRef.current = mutation.id;
        cancelAnimation(shellDip);
        shellDip.value = 0;
      }
      return;
    }

    consumedIncrementMutationIdRef.current = mutation.id;
    cancelAnimation(shellDip);
    shellDip.value = 0;
    if (reducedMotion) return;

    const dipDownMs = Math.round(CART_PILL_MOTION.bounceMs * 0.3);
    shellDip.value = withDelay(
      CART_PILL_MOTION.bounceDelayMs,
      withSequence(
        withTiming(5, { duration: dipDownMs }),
        withTiming(0, {
          duration: CART_PILL_MOTION.bounceMs - dipDownMs,
        })
      )
    );

    return () => cancelAnimation(shellDip);
  }, [
    displaySnapshot.mutation,
    reducedMotion,
    shellDip,
    state.entryGeneration,
  ]);

  useEffect(
    () => () => {
      cancelAnimation(collapse);
      cancelAnimation(pressScale);
      cancelAnimation(shellDip);
    },
    [collapse, pressScale, shellDip]
  );

  const containerStyle = useAnimatedStyle(
    () => ({
      transform: [
        {
          translateY:
            (1 - slide.value) * (fullHeight + bottom + 12) -
            CART_PILL_LAYOUT.compactLift * collapse.value +
            shellDip.value,
        },
      ],
    }),
    [bottom, fullHeight]
  );
  const geometryStyle = useAnimatedStyle(
    () => ({
      width: fullWidth - (fullWidth - compactWidth) * collapse.value,
      height: fullHeight - (fullHeight - compactHeight) * collapse.value,
      borderRadius:
        CART_PILL_LAYOUT.shellRadius +
        (compactRadius - CART_PILL_LAYOUT.shellRadius) * collapse.value,
      transform: [
        { scaleX: shellReveal.value },
        { scale: pressScale.value },
      ],
    }),
    [compactHeight, compactRadius, compactWidth, fullHeight, fullWidth]
  );
  const expandedLayerStyle = useAnimatedStyle(() => ({
    opacity: (1 - collapse.value) * contentOpacity.value,
  }));
  const compactLayerStyle = useAnimatedStyle(() => ({
    opacity: collapse.value * contentOpacity.value,
  }));

  const visibleCopy = cartPillCopy(visualMode, displaySnapshot, offer, pending);
  const expandedCopy = cartPillCopy('expanded', displaySnapshot, offer, pending);
  const compactCopy = cartPillCopy('compact', displaySnapshot, offer, pending);
  // The basket receives artwork, so the entrance needs the incoming product's NAME. The
  // mutation only identifies the product; the reconciled lines are what carry the name.
  const entranceProductId =
    displaySnapshot.mutation?.type === 'increment'
      ? displaySnapshot.mutation.productId
      : displaySnapshot.stackItems.at(-1)?.productId ?? '';
  const entranceProductName =
    displaySnapshot.lines.find((line) => line.productId === entranceProductId)?.name ?? '';

  return (
    <Animated.View
      style={[
        {
          position: 'absolute',
          left: 0,
          right: 0,
          bottom,
          alignItems: 'center',
          zIndex: 100,
          elevation: 12,
        },
        containerStyle,
      ]}
    >
      <View
        pointerEvents="none"
        style={{
          position: 'absolute',
          bottom: 0,
          zIndex: 1,
          elevation: 4,
        }}
      >
        <CartBasketEntrance
          productName={entranceProductName}
          generation={state.entryGeneration}
          active={state.mode === 'firstEntering'}
          reducedMotion={reducedMotion}
          onFinished={onEntryFinished}
        />
      </View>

      <SparkleBurst
        generation={state.celebrationGeneration}
        active={state.mode === 'unlockCelebrating'}
        reducedMotion={reducedMotion}
        onFinished={onCelebrationFinished}
      />

      <Animated.View
        style={[
          {
            overflow: 'hidden',
            zIndex: 2,
            backgroundColor: tokens.color.primary,
            shadowColor: '#000000',
            shadowOpacity: 0.16,
            shadowRadius: 8,
            shadowOffset: { width: 0, height: 4 },
            elevation: 6,
          },
          geometryStyle,
        ]}
      >
        <AnimatedPressable
          accessibilityRole="button"
          accessibilityLabel={visibleCopy.accessibilityLabel}
          testID="golden-open-cart"
          // The pill's fill is `primary` — a light colour — so the wash is the on-light one, and
          // bounded, because the parent's `overflow: hidden` is what shapes it to the pill. It is
          // also what stops Android drawing its own square grey focus rect over a rounded pill;
          // see `tokens.ripple`.
          android_ripple={tokens.ripple.onLight}
          onPress={onPress}
          onPressIn={() => {
            pressScale.value = withTiming(0.95, {
              duration: CART_PILL_MOTION.pressMs,
            });
          }}
          onPressOut={() => {
            pressScale.value = withTiming(1, {
              duration: CART_PILL_MOTION.pressMs,
            });
          }}
          style={{ flex: 1, width: '100%' }}
        >
          <Animated.View
            pointerEvents="none"
            style={[
              { position: 'absolute', inset: 0 },
              expandedLayerStyle,
            ]}
          >
            <ExpandedCartPill
              copy={expandedCopy}
              snapshot={displaySnapshot}
              offer={offer}
              mutation={displaySnapshot.mutation}
              reducedMotion={reducedMotion}
              showStack={state.mode !== 'firstEntering'}
              pending={pending}
            />
          </Animated.View>
          <Animated.View
            pointerEvents="none"
            style={[
              { position: 'absolute', inset: 0 },
              compactLayerStyle,
            ]}
          >
            <CompactCartPill
              copy={compactCopy}
              snapshot={displaySnapshot}
              mutation={displaySnapshot.mutation}
              reducedMotion={reducedMotion}
              fontScale={fontScale}
              showStack={state.mode !== 'firstEntering'}
              pending={pending}
            />
          </Animated.View>
        </AnimatedPressable>
      </Animated.View>
    </Animated.View>
  );
}
