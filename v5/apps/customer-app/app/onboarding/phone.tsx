import { useRef, useState } from 'react';
import { Pressable, Text, TextInput, View } from 'react-native';
import { useRouter } from 'expo-router';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { PrimaryButton } from '../../src/components/onboarding/PrimaryButton';
import { LoginShell } from '../../src/components/onboarding/login/LoginShell';
import { LegalFooter } from '../../src/components/onboarding/login/LegalFooter';
import {
  PolicySheet,
  type PolicySheetHandle,
} from '../../src/components/onboarding/login/PolicySheet';
import {
  isValidIndianMobileNumber,
  normalisePhoneDigits,
} from '../../src/components/onboarding/login/authInput';
import {
  clearCustomerPhoneCodeFlow,
  customerPhoneCodeStartErrorCode,
  startCustomerPhoneCode,
} from '../../src/auth/customer-phone-code';
import { hapticTick } from '../../src/lib/haptics';
import { useOnboarding } from '../../src/store/onboarding';
import { tokens } from '../../src/theme/tokens';

const PHONE_DIGITS = 10;
/** Reference: 46 dp tall, 1 dp outline, notch label centred on the top edge. */
const FIELD_HEIGHT = 46;
const LABEL_LINE = 18;
/** The legal sentence is 347 dp on one line; this is the box that folds it into two. */
const LEGAL_WIDTH = 320;
/**
 * F-008. One field had three names: the notch read `Mobile Number`, the accessible name read
 * `Mobile number`, and the heading calls it "your number". One constant now feeds the notch and
 * the accessible name, in the sentence case the rest of the app settled on.
 */
const FIELD_LABEL = 'Mobile number';

export default function PhoneScreen() {
  const router = useRouter();
  const insets = useSafeAreaInsets();
  const setPhone = useOnboarding((s) => s.setPhone);
  const policyRef = useRef<PolicySheetHandle>(null);
  const inputRef = useRef<TextInput>(null);
  const [phone, setLocalPhone] = useState('');
  const [focused, setFocused] = useState(false);
  const [sending, setSending] = useState(false);
  const [sendError, setSendError] = useState<string | null>(null);
  const [sendErrorCode, setSendErrorCode] = useState<string | null>(null);

  const ready = isValidIndianMobileNumber(phone);
  const invalid = phone.length === PHONE_DIGITS && !ready;
  // Focused is the state the reference ships in (the field auto-focuses); blurred falls
  // back to the same hairline every other outlined control in onboarding uses.
  const accent = focused ? tokens.color.accentInk : tokens.color.hairline;

  const updatePhone = (next: string) => {
    const digits = normalisePhoneDigits(next);
    if (digits.length > phone.length) {
      for (let index = phone.length; index < digits.length; index += 1) hapticTick();
    }
    setLocalPhone(digits);
  };

  const continueToOtp = async () => {
    if (!ready || sending) return;
    setSending(true);
    setSendError(null);
    setSendErrorCode(null);
    setPhone(phone);
    try {
      await startCustomerPhoneCode(phone);
      router.push('/onboarding/otp');
    } catch (error) {
      setSendErrorCode(customerPhoneCodeStartErrorCode(error));
      setSendError('Unable to send a verification code. Try again.');
    } finally {
      // The push does not unmount this screen — it stays in the stack, and OTP's "Edit
      // mobile number" comes straight back to it. Leaving the latch set parks the CTA
      // at `busy` forever: amber, but `disabled`, with no way out of the flow.
      setSending(false);
    }
  };

  return (
    <>
      <LoginShell
        variant="expanded"
        showBack
        onBack={() => {
          clearCustomerPhoneCodeFlow();
          router.back();
        }}
      >
        {/* F-005 / F-006. The sheet used to hold its two controls apart with
            `justifyContent: 'space-between'`, which left ~1000 px of white in the middle and
            pinned Continue to the bottom of a 687 dp sheet — i.e. into the exact band the
            keyboard occupies. The field autofocuses, so the keyboard is up the moment you
            arrive and Continue was not merely covered but clipped out of the tree entirely:
            there was no visible way to submit. Nothing needed that gap, so the form is simply
            a form now — heading, field, Continue, legal, top-aligned. That also retires the
            keyboard-avoiding view: with the CTA 300 dp down a 914 dp screen there is nothing
            left for the IME to cover, and the app runs edge-to-edge, where the window does not
            resize and a KAV that assumes it does subtracts the keyboard a second time. */}
        <View
          style={{
            flex: 1,
            paddingTop: 24,
            paddingHorizontal: 16,
            paddingBottom: 16 + insets.bottom,
          }}
        >
          <View
            testID={
              sending
                ? 'golden-customer-send-pending'
                : ready
                  ? 'golden-customer-phone-ready'
                  : 'golden-customer-phone-not-ready'
            }
          >
            <Text
              className="font-figBold"
              style={{
                color: tokens.color.inkMax,
                fontSize: tokens.type.title.size,
                lineHeight: tokens.type.title.lh,
                letterSpacing: tokens.type.title.ls,
                includeFontPadding: false,
              }}
            >
              Enter your number
            </Text>

            <Pressable
              accessible={false}
              onPress={() => inputRef.current?.focus()}
              style={{
                height: FIELD_HEIGHT,
                marginTop: 22,
                borderWidth: 1,
                borderColor: accent,
                borderRadius: tokens.radius.btn,
                flexDirection: 'row',
                alignItems: 'center',
                paddingHorizontal: 15,
              }}
            >
              {/* The Material notch: an opaque cap over the top rule, sitting clear of the
                  corner radius and flush with the chip below it (both start at 16 dp). */}
              <Text
                className="font-figMed"
                style={{
                  position: 'absolute',
                  top: -LABEL_LINE / 2,
                  left: 11,
                  paddingHorizontal: 4,
                  backgroundColor: tokens.color.surface,
                  color: accent,
                  fontSize: tokens.type.body2.size,
                  lineHeight: LABEL_LINE,
                  includeFontPadding: false,
                }}
              >
                {FIELD_LABEL}
              </Text>

              <View
                accessible
                accessibilityLabel="India country code, plus 91"
                style={{ flexDirection: 'row', alignItems: 'center', gap: 5 }}
              >
                <Text style={{ fontSize: 18, lineHeight: 22, includeFontPadding: false }}>🇮🇳</Text>
                <Text
                  className="font-figBold"
                  style={{
                    color: tokens.color.inkMax,
                    fontSize: tokens.type.body1.size,
                    lineHeight: 22,
                    includeFontPadding: false,
                  }}
                >
                  +91
                </Text>
              </View>

              <View
                style={{
                  width: 2,
                  height: 20,
                  marginLeft: 6,
                  marginRight: 12,
                  backgroundColor: tokens.color.hairline,
                }}
              />

              <TextInput
                ref={inputRef}
                accessibilityLabel={FIELD_LABEL}
                testID="golden-customer-phone-input"
                accessibilityHint={
                  invalid ? 'Enter a number starting with 6, 7, 8 or 9.' : undefined
                }
                value={phone}
                onChangeText={updatePhone}
                onFocus={() => setFocused(true)}
                onBlur={() => setFocused(false)}
                autoFocus
                keyboardType="phone-pad"
                textContentType="telephoneNumber"
                autoComplete="tel"
                maxLength={PHONE_DIGITS}
                returnKeyType="done"
                onSubmitEditing={() => {
                  void continueToOtp();
                }}
                className="font-figMed flex-1"
                style={{
                  minWidth: 0,
                  padding: 0,
                  color: tokens.color.inkMax,
                  fontSize: tokens.type.body1.size,
                  lineHeight: 22,
                  includeFontPadding: false,
                }}
              />
            </Pressable>

            {invalid ? (
              <Text
                accessibilityLiveRegion="polite"
                className="font-fig"
                style={{
                  marginTop: tokens.space.stateGap,
                  color: tokens.color.alert,
                  fontSize: tokens.type.body2.size,
                  lineHeight: tokens.type.body2.lh,
                  includeFontPadding: false,
                }}
              >
                Enter a valid mobile number starting with 6, 7, 8 or 9.
              </Text>
            ) : null}
            {sendError ? (
              <Text
                accessibilityLiveRegion="polite"
                className="font-fig"
                testID={sendErrorCode ? `golden-customer-send-error-${sendErrorCode}` : undefined}
                style={{
                  marginTop: tokens.space.stateGap,
                  color: tokens.color.alert,
                  fontSize: tokens.type.body2.size,
                  lineHeight: tokens.type.body2.lh,
                  includeFontPadding: false,
                }}
              >
                {sendError}
              </Text>
            ) : null}
          </View>

          {/* 28 dp under the field — the same air the heading gets above it. */}
          <View style={{ marginTop: 28 }}>
            <PrimaryButton
              label="Continue"
              testID="golden-customer-send-code"
              disabled={!ready}
              busy={sending}
              disabledBackgroundColor={tokens.color.authDisabled}
              disabledLabelColor={tokens.color.authDisabledLabel}
              onPress={() => {
                void continueToOtp();
              }}
            />
            {/* 320 dp, not the CTA's 352: the reference breaks this screen's copy before
                "terms of use" and centres both lines. */}
            <LegalFooter
              marginTop={20}
              maxWidth={LEGAL_WIDTH}
              onOpenPrivacy={() => policyRef.current?.present('privacy')}
              onOpenTerms={() => policyRef.current?.present('terms')}
            />
          </View>
        </View>
      </LoginShell>
      <PolicySheet ref={policyRef} />
    </>
  );
}
