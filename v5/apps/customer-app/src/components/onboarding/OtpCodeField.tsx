import { forwardRef, useEffect, useImperativeHandle, useRef, useState } from 'react';
import { TextInput, View, type StyleProp, type ViewStyle } from 'react-native';
import Animated, {
  type AnimatedStyle,
  cancelAnimation,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withRepeat,
  withSpring,
  withTiming,
} from 'react-native-reanimated';

import { tokens } from '../../theme/tokens';

export const OTP_CODE_LENGTH = 6;
const BOX_WIDTH = 50;

interface OtpCodeFieldProps {
  value: string;
  onChangeText: (value: string) => void;
  error?: boolean;
  autoFocus?: boolean;
  digitFontFamily?: 'Figtree_500Medium' | 'GilroyMedium';
  style?: StyleProp<AnimatedStyle<ViewStyle>>;
}

function OtpCaret() {
  const blink = useSharedValue(1);

  useEffect(() => {
    blink.value = withRepeat(withTiming(0.18, { duration: 520 }), -1, true);
    return () => cancelAnimation(blink);
  }, [blink]);

  const style = useAnimatedStyle(() => ({ opacity: blink.value }));
  return <Animated.View style={[{ width: 2, height: 22, backgroundColor: tokens.color.accentInk }, style]} />;
}

function OtpBox({
  digit,
  active,
  error,
  showCaret,
  fontFamily,
}: {
  digit?: string;
  active: boolean;
  error: boolean;
  showCaret: boolean;
  fontFamily: OtpCodeFieldProps['digitFontFamily'];
}) {
  const reduceMotion = useReducedMotion();
  const scale = useSharedValue(digit ? 1 : 0);

  useEffect(() => {
    scale.value = digit
      ? withSpring(1, { damping: 11, stiffness: 240, mass: 0.55 })
      : withTiming(0, { duration: reduceMotion ? 0 : 100 });
  }, [digit, reduceMotion, scale]);

  const digitStyle = useAnimatedStyle(() => ({
    opacity: scale.value,
    transform: [{ scale: reduceMotion ? 1 : 0.72 + scale.value * 0.28 }],
  }));
  const borderColor = error
    ? tokens.color.alert
    : active
      ? tokens.color.accentInk
      : tokens.color.authOtpOutline;

  return (
    <View
      style={{
        width: BOX_WIDTH,
        height: tokens.size.otp,
        alignItems: 'center',
        justifyContent: 'center',
        borderWidth: 2,
        borderColor,
        borderRadius: tokens.radius.btn,
        backgroundColor: tokens.color.surface,
      }}
    >
      {digit ? (
        <Animated.Text
          style={[
            {
              color: error ? tokens.color.alert : tokens.color.inkMax,
              fontFamily,
              fontSize: tokens.type.otpDigit.size,
              lineHeight: tokens.type.otpDigit.lh,
              includeFontPadding: false,
            },
            digitStyle,
          ]}
        >
          {digit}
        </Animated.Text>
      ) : showCaret ? (
        <OtpCaret />
      ) : null}
    </View>
  );
}

export const OtpCodeField = forwardRef<TextInput, OtpCodeFieldProps>(function OtpCodeField(
  {
    value,
    onChangeText,
    error = false,
    autoFocus = false,
    digitFontFamily = 'Figtree_500Medium',
    style,
  },
  forwardedRef
) {
  const inputRef = useRef<TextInput>(null);
  const [focused, setFocused] = useState(false);
  const activeIndex = value.length < OTP_CODE_LENGTH ? value.length : -1;
  useImperativeHandle(forwardedRef, () => inputRef.current!);

  return (
    <Animated.View style={style} onTouchEnd={() => inputRef.current?.focus()}>
      <View
        pointerEvents="none"
        accessibilityElementsHidden
        importantForAccessibility="no-hide-descendants"
        style={{ flexDirection: 'row', justifyContent: 'space-between' }}
      >
        {Array.from({ length: OTP_CODE_LENGTH }, (_, index) => (
          <OtpBox
            key={index}
            digit={value[index]}
            active={index === activeIndex}
            error={error}
            showCaret={focused && index === activeIndex}
            fontFamily={digitFontFamily}
          />
        ))}
      </View>
      <TextInput
        ref={inputRef}
        accessibilityLabel="Six digit verification code"
        testID="golden-customer-otp-input"
        accessibilityHint={error ? 'Code rejected. Try again.' : undefined}
        accessibilityValue={{
          text: `${value.length} of ${OTP_CODE_LENGTH} digits entered`,
        }}
        value={value}
        onChangeText={onChangeText}
        onFocus={() => setFocused(true)}
        onBlur={() => setFocused(false)}
        autoFocus={autoFocus}
        keyboardType="number-pad"
        textContentType="oneTimeCode"
        autoComplete="sms-otp"
        maxLength={OTP_CODE_LENGTH}
        caretHidden
        /**
         * F-096. This input used to be hidden with `opacity: 0`, which on Android prunes the
         * view — and every label above it — out of the accessibility tree. The six boxes are
         * decorative and hide themselves on purpose, so the screen offered TalkBack no text
         * input at all and a blind user could not sign in.
         *
         * Invisible, not absent: the glyphs, the caret and the selection highlight are the only
         * things made transparent. The view itself keeps its size and stays focusable, so
         * `uiautomator` still reports one EditText carrying the label and the digit count.
         */
        selectionColor="transparent"
        underlineColorAndroid="transparent"
        style={{
          position: 'absolute',
          top: 0,
          right: 0,
          bottom: 0,
          left: 0,
          padding: 0,
          borderWidth: 0,
          opacity: 0.001,
          color: 'transparent',
          backgroundColor: 'transparent',
        }}
      />
    </Animated.View>
  );
});
