import { useCallback, useEffect, useRef, useState } from 'react';
import { KeyboardAvoidingView, Platform, Pressable, Text, TextInput, View } from 'react-native';
import {
  cancelAnimation,
  runOnJS,
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withSequence,
  withTiming,
} from 'react-native-reanimated';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { OtpCodeField, OTP_CODE_LENGTH } from './OtpCodeField';
import { PrimaryButton } from './PrimaryButton';
import { EditSquare } from './icons';
import {
  formatOtpCountdown,
  normaliseOtpDigits,
  otpSubmissionDecision,
} from './login/authInput';
import { hapticSuccess, hapticTick } from '../../lib/haptics';
import { tokens } from '../../theme/tokens';

export const RESEND_SECONDS = 25;
export const AUTO_FILL_CASCADE_MS = 70;

interface OtpVerificationProps {
  /** The subscriber number the code went to. Rendered as given — never re-formatted here. */
  phone: string;
  /** Suppressed when the shell already titles the screen (the account stack's header bar). */
  showHeading?: boolean;
  /** Back to wherever the number was entered. Reached by the pencil beside it. */
  onEditNumber: () => void;
  verifyCode: (code: string) => Promise<
    | { status: 'success' }
    | { status: 'error'; message: string; failureStage?: string }
  >;
  resendCode: () => Promise<void>;
  onVerified: () => void;
}

/**
 * The one OTP body in the app (F-097 / F-098).
 *
 * Sign-up and "change my mobile number" had grown two screens that agreed on nothing but the six
 * boxes: only one had a countdown, a resend, a way to correct the number, a shake, or a per-digit
 * cascade. Sharing the body is the fix — a second copy is what let the account screen fall behind.
 * The shells still differ (branded `LoginShell` vs the account stack's `AccountHeader`), which is
 * the only difference either screen is allowed to keep.
 */
export function OtpVerification({
  phone,
  showHeading = true,
  onEditNumber,
  verifyCode,
  resendCode,
  onVerified,
}: OtpVerificationProps) {
  const insets = useSafeAreaInsets();
  const inputRef = useRef<TextInput>(null);
  const mounted = useRef(true);
  const verifying = useRef(false);
  const submittedCode = useRef<string | null>(null);
  const [code, setCode] = useState('');
  const [remaining, setRemaining] = useState(RESEND_SECONDS);
  const [error, setError] = useState<string | null>(null);
  const [errorStage, setErrorStage] = useState<string | null>(null);
  const [isVerifying, setIsVerifying] = useState(false);
  const reduceMotion = useReducedMotion();
  const shake = useSharedValue(0);

  /* `verify` feeds `startAutoFill`, which feeds the mount effect. A caller's inline arrow would
     therefore re-run that effect — re-arming the simulated SMS — on every render. */
  const onVerifiedRef = useRef(onVerified);
  useEffect(() => {
    onVerifiedRef.current = onVerified;
  }, [onVerified]);

  const shakeStyle = useAnimatedStyle(() => ({
    transform: [{ translateX: reduceMotion ? 0 : shake.value }],
  }));

  /** A rejected code empties the slots once the shake lands, so the caret is back at
   *  slot 1 and the next keystroke re-enters instead of fighting `maxLength`. */
  const reject = useCallback(
    (message: string, failureStage?: string) => {
      setError(message);
      setErrorStage(failureStage ?? null);
      hapticTick();
      if (reduceMotion) {
        setCode('');
        return;
      }
      const done = (finished?: boolean) => {
        'worklet';
        if (finished) runOnJS(setCode)('');
      };
      shake.value = withSequence(
        withTiming(-8, { duration: 55 }),
        withTiming(8, { duration: 55 }),
        withTiming(-6, { duration: 55 }),
        withTiming(6, { duration: 55 }),
        withTiming(0, { duration: 55 }, done)
      );
    },
    [reduceMotion, shake]
  );

  const verify = useCallback(
    async (candidate: string) => {
      if (verifying.current) return;
      verifying.current = true;
      setIsVerifying(true);
      const result = await verifyCode(candidate);
      if (!mounted.current) return;

      verifying.current = false;
      setIsVerifying(false);
      if (result.status === 'success') {
        hapticSuccess();
        onVerifiedRef.current();
        return;
      }

      reject(result.message, result.failureStage);
    },
    [reject, verifyCode]
  );

  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
      cancelAnimation(shake);
    };
  }, [shake]);

  useEffect(() => {
    const timer = setInterval(() => {
      setRemaining((current) => (current > 0 ? current - 1 : current));
    }, 1000);
    return () => clearInterval(timer);
  }, []);

  const updateCode = (rawCode: string) => {
    const next = normaliseOtpDigits(rawCode);
    if (next === code || isVerifying) return;
    if (next.length > code.length) {
      for (let index = code.length; index < next.length; index += 1) hapticTick();
    }
    setError(null);
    setErrorStage(null);
    setCode(next);
    const submission = otpSubmissionDecision(submittedCode.current, next);
    submittedCode.current = submission.submittedCode;
    if (submission.shouldVerify) void verify(next);
  };

  const resend = async () => {
    if (remaining !== 0) return;
    setCode('');
    setError(null);
    setErrorStage(null);
    inputRef.current?.focus();
    try {
      await resendCode();
      if (mounted.current) setRemaining(RESEND_SECONDS);
    } catch {
      if (mounted.current) setError('Verification is unavailable. Try again.');
    }
  };

  return (
    /* KAV shrinks only the empty middle: the heading, subtitle and six slots hold their
       reference positions while the resend block docks 16 dp above the numeric keypad,
       exactly as it does in the reference. */
    <KeyboardAvoidingView
      behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
      keyboardVerticalOffset={-insets.bottom}
      style={{ flex: 1 }}
    >
      <View
        style={{
          flex: 1,
          justifyContent: 'space-between',
          paddingTop: 24,
          paddingHorizontal: 16,
          paddingBottom: 16 + insets.bottom,
        }}
      >
        <View>
          {showHeading ? (
            <Text
              className="font-figBold"
              accessibilityRole="header"
              style={{
                color: tokens.color.inkMax,
                fontSize: tokens.type.title.size,
                lineHeight: tokens.type.title.lh,
                letterSpacing: tokens.type.title.ls,
                includeFontPadding: false,
              }}
            >
              Enter verification code
            </Text>
          ) : null}

          <View
            style={{
              flexDirection: 'row',
              alignItems: 'center',
              marginTop: showHeading ? 6 : 0,
            }}
          >
            <Text
              className="font-fig"
              style={{
                color: tokens.color.ink,
                fontSize: tokens.type.subtitle.size,
                lineHeight: tokens.type.subtitle.lh,
                letterSpacing: tokens.type.subtitle.ls,
                includeFontPadding: false,
              }}
            >
              Sent to +91 {phone}
            </Text>
            <Pressable
              accessibilityRole="button"
              accessibilityLabel="Edit mobile number"
              hitSlop={10}
              onPress={onEditNumber}
              style={{ marginLeft: 10, padding: 2 }}
            >
              <EditSquare size={20} />
            </Pressable>
          </View>

          <OtpCodeField
            ref={inputRef}
            value={code}
            onChangeText={updateCode}
            error={error !== null}
            autoFocus
            style={[{ marginTop: 24 }, shakeStyle]}
          />

          {error ? (
            <Text
              testID={errorStage ? `golden-customer-verify-error-${errorStage}` : undefined}
              className="font-fig"
              accessibilityLiveRegion="polite"
              style={{
                marginTop: 10,
                color: tokens.color.alert,
                fontSize: tokens.type.body2.size,
                lineHeight: tokens.type.body2.lh,
                includeFontPadding: false,
              }}
            >
              {error}
            </Text>
          ) : null}
        </View>

        <View>
          <Text
            className="font-fig"
            style={{
              color: tokens.color.ink,
              fontSize: tokens.type.subtitle.size,
              lineHeight: tokens.type.subtitle.lh,
              letterSpacing: tokens.type.subtitle.ls,
              includeFontPadding: false,
            }}
          >
            Get verification code again in{' '}
            <Text className="font-figBold" style={{ color: tokens.color.accentInk }}>
              {formatOtpCountdown(remaining)}
            </Text>
          </Text>

          <View style={{ flexDirection: 'row', gap: 16, marginTop: 6 }}>
            <PrimaryButton
              label="Get via SMS"
              disabled={remaining > 0}
              disabledBackgroundColor={tokens.color.authDisabled}
              disabledLabelColor={tokens.color.authResendDisabledLabel}
              onPress={() => {
                void resend();
              }}
              style={{ flex: 1 }}
            />
            <PrimaryButton
              label="Get via Call"
              disabled
              disabledBackgroundColor={tokens.color.authDisabled}
              disabledLabelColor={tokens.color.authResendDisabledLabel}
              onPress={() => {}}
              style={{ flex: 1 }}
            />
          </View>
        </View>
      </View>
    </KeyboardAvoidingView>
  );
}
