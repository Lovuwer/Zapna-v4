import { useEffect } from 'react';
import { useRouter } from 'expo-router';

import { LoginShell } from '../../src/components/onboarding/login/LoginShell';
import { OtpVerification } from '../../src/components/onboarding/OtpVerification';
import {
  clearCustomerPhoneCodeFlow,
  resendCustomerPhoneCode,
  verifyCustomerPhoneCode,
} from '../../src/auth/customer-phone-code';
import { useOnboarding } from '../../src/store/onboarding';
import { useProfile } from '../../src/store/profile';

export default function OtpScreen() {
  const router = useRouter();
  const signIn = useOnboarding((state) => state.signIn);
  const phone = useOnboarding((state) => state.phone);

  // There is no code without a number: a cold entry (deep link, dev reload) goes back.
  useEffect(() => {
    if (!phone) router.replace('/onboarding/phone');
  }, [phone, router]);

  return (
    <LoginShell variant="expanded">
      <OtpVerification
        phone={phone}
        onEditNumber={() => {
          clearCustomerPhoneCodeFlow();
          router.back();
        }}
        verifyCode={verifyCustomerPhoneCode}
        resendCode={() => resendCustomerPhoneCode(phone)}
        onVerified={() => {
          useProfile.getState().updateField('mobile', phone);
          signIn();
          router.push('/onboarding/location');
        }}
      />
    </LoginShell>
  );
}
