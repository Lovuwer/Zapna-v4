const DIGITS_ONLY = /\D/g;

/** Keeps a local Indian number field constrained to its ten subscriber digits. */
export function normalisePhoneDigits(value: string): string {
  return value.replace(DIGITS_ONLY, '').slice(-10);
}

/** Indian mobile subscriber numbers are ten digits and start with 6, 7, 8 or 9. */
export function isValidIndianMobileNumber(value: string): boolean {
  return /^[6-9]\d{9}$/.test(value);
}

/** Keeps the segmented OTP field constrained to its six visible slots. */
export function normaliseOtpDigits(value: string): string {
  return value.replace(DIGITS_ONLY, '').slice(0, 6);
}

export function otpSubmissionDecision(
  submittedCode: string | null,
  nextCode: string
): { submittedCode: string | null; shouldVerify: boolean } {
  if (nextCode.length < 6) {
    return { submittedCode: null, shouldVerify: false };
  }
  if (nextCode === submittedCode) {
    return { submittedCode, shouldVerify: false };
  }
  return { submittedCode: nextCode, shouldVerify: true };
}

/** Formats the resend clock without letting the value spill into a non-zero-padded state. */
export function formatOtpCountdown(totalSeconds: number): string {
  const remaining = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(remaining / 60);
  const seconds = remaining % 60;
  return `${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
}
