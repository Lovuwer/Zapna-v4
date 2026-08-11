import { useCallback, useEffect, useRef } from 'react';
import { View } from 'react-native';
import { useRouter } from 'expo-router';
import {
  Easing,
  runOnJS,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { BRAND } from '../../src/brand';
import { PrimaryButton } from '../../src/components/onboarding/PrimaryButton';
import { TextButton } from '../../src/components/onboarding/TextButton';
import { LoginShell } from '../../src/components/onboarding/login/LoginShell';
import { LegalFooter } from '../../src/components/onboarding/login/LegalFooter';
import {
  PolicySheet,
  type PolicySheetHandle,
} from '../../src/components/onboarding/login/PolicySheet';
import { useOnboarding } from '../../src/store/onboarding';

/** 24 pad + 54 CTA + 12 gap + 35 link + 40 gap + 19 legal (one line) + 16 pad. Puts the
 *  sheet's top edge at 615 dp, where the reference has it. */
const SHEET_CONTENT_HEIGHT = 200;

/**
 * The compact first-run entry remains visually identical to the original implementation;
 * `LoginShell` now owns its backdrop so phone and OTP share the exact same charcoal world.
 */
export default function LoginScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reduce = useReducedMotion();
  const signIn = useOnboarding((state) => state.signIn);
  const skip = useOnboarding((state) => state.skip);
  const policyRef = useRef<PolicySheetHandle>(null);
  const leaving = useRef(false);
  const sheetHeight = SHEET_CONTENT_HEIGHT + insets.bottom;

  const tileScale = useSharedValue(0);
  const tileFade = useSharedValue(0);
  const word = useSharedValue(0);
  const sheet = useSharedValue(0);
  const contents = useSharedValue(0);
  const pill = useSharedValue(0);
  const exitFade = useSharedValue(1);
  const exitDrop = useSharedValue(0);

  useEffect(() => {
    if (reduce) {
      const fade = withTiming(1, { duration: 180 });
      tileScale.value = 1;
      tileFade.value = fade;
      word.value = fade;
      sheet.value = fade;
      contents.value = fade;
      pill.value = fade;
      return;
    }

    tileScale.value = withDelay(80, withSpring(1, { damping: 16, stiffness: 220, mass: 0.9 }));
    tileFade.value = withDelay(80, withTiming(1, { duration: 220 }));
    word.value = withDelay(150, withTiming(1, { duration: 320, easing: Easing.out(Easing.cubic) }));
    sheet.value = withDelay(340, withSpring(1, { damping: 22, stiffness: 190, mass: 1 }));
    contents.value = withDelay(420, withTiming(1, { duration: 240 }));
    pill.value = withDelay(520, withTiming(1, { duration: 200, easing: Easing.out(Easing.quad) }));
  }, [contents, pill, reduce, sheet, tileFade, tileScale, word]);

  const toLocation = useCallback(() => router.push('/onboarding/location'), [router]);

  const leave = useCallback(
    (commit: () => void) => {
      if (leaving.current) return;
      leaving.current = true;
      commit();
      const done = (finished?: boolean) => {
        'worklet';
        if (finished) runOnJS(toLocation)();
      };
      if (reduce) {
        exitFade.value = withTiming(0, { duration: 180 }, done);
        return;
      }
      exitFade.value = withTiming(0, { duration: 160 });
      exitDrop.value = withTiming(
        1,
        { duration: 180, easing: Easing.in(Easing.cubic) },
        done
      );
    },
    [exitDrop, exitFade, reduce, toLocation]
  );

  const fadeStyle = useAnimatedStyle(() => ({ opacity: exitFade.value }));
  const markStyle = useAnimatedStyle(() => ({
    opacity: tileFade.value,
    transform: [{ scale: reduce ? 1 : 0.86 + tileScale.value * 0.14 }],
  }));
  const wordmarkStyle = useAnimatedStyle(() => ({
    opacity: word.value,
    transform: [{ translateY: reduce ? 0 : (1 - word.value) * 15 }],
  }));
  const skipStyle = useAnimatedStyle(() => ({
    opacity: pill.value * exitFade.value,
    transform: [{ scale: reduce ? 1 : 0.9 + pill.value * 0.1 }],
  }));
  const sheetStyle = useAnimatedStyle(() => ({
    opacity: reduce ? sheet.value * exitFade.value : 1,
    transform: [
      { translateY: reduce ? 0 : (1 - sheet.value) * sheetHeight + exitDrop.value * sheetHeight },
    ],
  }));
  const contentStyle = useAnimatedStyle(() => ({ opacity: contents.value }));

  return (
    <>
      <LoginShell
        sheetHeight={sheetHeight}
        showSkip
        onSkip={() => leave(skip)}
        foodStyle={fadeStyle}
        headerStyle={fadeStyle}
        markStyle={markStyle}
        wordmarkStyle={wordmarkStyle}
        skipStyle={skipStyle}
        sheetStyle={sheetStyle}
        contentStyle={contentStyle}
      >
        {/* The sheet is padded 16 and the two controls sit 2 dp further in (measured: they
            are 348 dp wide, the legal sentence 350). That last 4 dp is what keeps the
            sentence on the one line the reference gives it. */}
        <View style={{ paddingHorizontal: 16, paddingTop: 24, paddingBottom: 16 + insets.bottom }}>
          <PrimaryButton
            testID="login-primary"
            label={`Log in with ${BRAND.appName}`}
            style={{ marginHorizontal: 2 }}
            onPress={() => leave(signIn)}
          />
          <TextButton
            label="Log in with phone number"
            style={{ marginTop: 12, marginHorizontal: 2 }}
            onPress={() => router.push('/onboarding/phone')}
          />
          <LegalFooter
            onOpenPrivacy={() => policyRef.current?.present('privacy')}
            onOpenTerms={() => policyRef.current?.present('terms')}
          />
        </View>
      </LoginShell>
      <PolicySheet ref={policyRef} />
    </>
  );
}
