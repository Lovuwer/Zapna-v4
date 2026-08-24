import { useEffect } from 'react';
import { View } from 'react-native';
import { useRouter } from 'expo-router';

import { AccountHeader } from '../src/components/account/account-header';
import { OtpVerification } from '../src/components/onboarding/OtpVerification';
import { useProfile } from '../src/store/profile';
import { tokens } from '../src/theme/tokens';

/**
 * F-097 / F-098 — the account stack's OTP step. Everything below the header bar is now the same
 * component sign-up uses, so the countdown, both resend buttons, the pencil back to the number,
 * the shake-and-clear on a wrong code and the per-digit cascade all arrive here for free.
 * The header bar stays: this is a step inside Edit Account, not a sign-in, so the branded
 * `LoginShell` (Zapna lockup over the charcoal grocery world) would be the wrong frame — and it
 * carries no back arrow of its own here. It titles the screen, so the body's heading is suppressed
 * rather than repeated.
 */
export default function ProfileOtpScreen() {
  const router = useRouter();
  const pendingMobile = useProfile((state) => state.pendingMobile);
  const confirmMobileUpdate = useProfile((state) => state.confirmMobileUpdate);
  const cancelMobileUpdate = useProfile((state) => state.cancelMobileUpdate);

  useEffect(() => {
    if (!pendingMobile) router.replace('/edit-account');
  }, [pendingMobile, router]);

  // Leaving used to drop the user on Edit Account showing the old number with no explanation.
  const abandon = () => {
    cancelMobileUpdate();
    router.replace({ pathname: '/edit-account', params: { updated: 'mobile-cancelled' } });
  };

  return (
    <View style={{ flex: 1, backgroundColor: tokens.color.surface }}>
      <AccountHeader title="Enter verification code" onBack={abandon} />
      <OtpVerification
        phone={pendingMobile ?? ''}
        showHeading={false}
        onEditNumber={abandon}
        verifyCode={async () => ({
          status: 'error',
          message: 'Verification is unavailable. Try again.',
        })}
        resendCode={async () => {
          throw new Error('profile_phone_change_not_connected');
        }}
        onVerified={() => {
          confirmMobileUpdate();
          router.replace({ pathname: '/edit-account', params: { updated: 'mobile' } });
        }}
      />
    </View>
  );
}
