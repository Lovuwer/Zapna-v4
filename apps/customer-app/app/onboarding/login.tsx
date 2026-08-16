import { useEffect, useRef } from 'react';
import { View } from 'react-native';
import { useRouter } from 'expo-router';
import {
  Easing,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withDelay,
  withSpring,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { PrimaryButton } from '../../src/components/onboarding/PrimaryButton';
import { LoginShell } from '../../src/components/onboarding/login/LoginShell';
import { LegalFooter } from '../../src/components/onboarding/login/LegalFooter';
import {
  PolicySheet,
  type PolicySheetHandle,
} from '../../src/components/onboarding/login/PolicySheet';

/** 24 pad + 54 phone CTA + 40 gap + 19 legal (one line) + 16 pad. */
const SHEET_CONTENT_HEIGHT = 153;

/**
 * The compact first-run entry remains visually identical to the original implementation;
 * `LoginShell` now owns its backdrop so phone and OTP share the exact same charcoal world.
 */
export default function LoginScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const reduce = useReducedMotion();
  const policyRef = useRef<PolicySheetHandle>(null);
  const sheetHeight = SHEET_CONTENT_HEIGHT + insets.bottom;

  const tileScale = useSharedValue(0);
  const tileFade = useSharedValue(0);
  const word = useSharedValue(0);
  const sheet = useSharedValue(0);
  const contents = useSharedValue(0);

  useEffect(() => {
    if (reduce) {
      const fade = withTiming(1, { duration: 180 });
      tileScale.value = 1;
      tileFade.value = fade;
      word.value = fade;
      sheet.value = fade;
      contents.value = fade;
      return;
    }

    tileScale.value = withDelay(80, withSpring(1, { damping: 16, stiffness: 220, mass: 0.9 }));
    tileFade.value = withDelay(80, withTiming(1, { duration: 220 }));
    word.value = withDelay(150, withTiming(1, { duration: 320, easing: Easing.out(Easing.cubic) }));
    sheet.value = withDelay(340, withSpring(1, { damping: 22, stiffness: 190, mass: 1 }));
    contents.value = withDelay(420, withTiming(1, { duration: 240 }));
  }, [contents, reduce, sheet, tileFade, tileScale, word]);

  const markStyle = useAnimatedStyle(() => ({
    opacity: tileFade.value,
    transform: [{ scale: reduce ? 1 : 0.86 + tileScale.value * 0.14 }],
  }));
  const wordmarkStyle = useAnimatedStyle(() => ({
    opacity: word.value,
    transform: [{ translateY: reduce ? 0 : (1 - word.value) * 15 }],
  }));
  const sheetStyle = useAnimatedStyle(() => ({
    opacity: reduce ? sheet.value : 1,
    transform: [
      { translateY: reduce ? 0 : (1 - sheet.value) * sheetHeight },
    ],
  }));
  const contentStyle = useAnimatedStyle(() => ({ opacity: contents.value }));

  return (
    <>
      <LoginShell
        sheetHeight={sheetHeight}
        markStyle={markStyle}
        wordmarkStyle={wordmarkStyle}
        sheetStyle={sheetStyle}
        contentStyle={contentStyle}
      >
        {/* The single Phase 1 entry keeps the donor control and legal typography intact. */}
        <View style={{ paddingHorizontal: 16, paddingTop: 24, paddingBottom: 16 + insets.bottom }}>
          <PrimaryButton
            testID="login-primary"
            label="Log in with phone number"
            style={{ marginHorizontal: 2 }}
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
